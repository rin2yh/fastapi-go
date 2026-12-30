//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p7"
	"unsafe"
)

func Fn1344(m *base.Module, l0 int32) int32 {
	a := m.M
	var DX, c, DY, ja, DZ, D0, D1, jb, jc, gb, g8, jd, je, jf, jg, jh int32
	var ji, g9, D2, D3, D4, D5, ha, hb, jj, D6, jk, hc, D7, jl, D8, jm int32
	var jn, jo, jp, jq, jr, js, hd, ae, ek, jt, ju, he, D9, Ea, dd, gc int32
	var bZ, Eb, Ec, jv, jw, Ed, jx, jy, hf, el, Ee, Ef, hg, gd, hh, hi int32
	var ge, gf, hj, hk, gg, hl, Eg, Eh, jz, jA, gh, Ei, gi, jB, jC, Ej int32
	var jD, jE, hm, gj, jF, Ek, jG, jH, hn, ho, jI, jJ, jK, jL, jM, hp int32
	var hq, El, Em, En, jN, av, Eo, jO, Ep, jP, de, Eq, jQ, Er, jR, Es int32
	var jS, Et, jT, Eu, jU, Ev, jV, Ew, em, en, jW, jX, jY, jZ, j0, Ex int32
	var j1, Ey, Ez, EA, j2, eo, j3, j4, j5, j6, EB, EC, j7, ED, EE, hr int32
	var EF, j8, EG, EH, EI, hs, EJ, EK, EL, EM, ht, EN, EO, j9, EP, EQ int32
	var ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, ag, E3, E4, E5 int32
	var df, ka, kb, E6, E7, E8, kc, kd, E9, Fa, dg, ke, kf, Fb, Fc, Fd int32
	var kg, kh, Fe, Ff, dh, ki, kj, Fg, Fh, Fi, kk, kl, Fj, Fk, di, km int32
	var kn, Fl, Fm, Fn, ko, kp, Fo, Fp, dj, kq, kr, Fq, Fr, Fs, ks, kt int32
	var Ft, Fu, dk, ku, kv, Fv, Fw, Fx, kw, kx, ep, Fy, Fz, dl, hu, ky int32
	var FA, FB, FC, kz, kA, FD, FE, aK, FF, kB, FG, kC, FH, FI, b0, kD int32
	var kE, Y, kF, kG, kH, kI, gk, Z, kJ, kK, af, hv, kL, kM, FJ, D int32
	var kN, FK, FL, kO, kP, FM, FN, kQ, kR, kS, FO, FP, kT, kU, FQ, FR int32
	var kV, kW, kX, FS, FT, kY, kZ, FU, FV, k0, k1, k2, FW, FX, k3, k4 int32
	var FY, FZ, k5, k6, k7, F0, F1, k8, hw, F2, F3, b1, F4, k9, la, F5 int32
	var F6, F7, lb, lc, ld, le, lf, lg, lh, li, F8, F9, dm, lj, lk, Ga int32
	var Gb, Gc, ll, lm, hx, Gd, Ge, Gf, Gg, hy, Gh, Gi, Gj, Gk, ln, gl int32
	var Gl, lo, Gm, Gn, d, Go, Gp, b2, Gq, Gr, Gs, lp, Gt, Gu, lq, lr int32
	var ls, lt, al, lu, lv, Gv, Gw, Gx, Gy, lw, Gz, GA, GB, GC, lx, GD int32
	var GE, GF, GG, ly, GH, GI, GJ, GK, gm, eq, GL, GM, GN, GO, aw, GP int32
	var er, GQ, GR, GS, lz, GT, GU, lA, lB, lC, lD, gn, lE, es, GV, GW int32
	var GX, GY, b3, GZ, b4, hz, lF, lG, G4, Ha, Hb, lH, Hc, Hd, lI, lJ int32
	var lK, lL, hA, et, He, Hf, Hg, Hh, am, Hi, gp, Hj, Hk, lM, Hl, Hm int32
	var aL, Hn, lN, Ho, lO, Hp, Hq, hB, lP, lQ, Hr, Hs, Ht, Hu, Hv, lR int32
	var Hw, Hx, lS, lT, lU, lV, hC, eu, Hy, Hz, HA, HB, aq, HC, gq, HD int32
	var HE, lW, HF, HG, lX, HH, HI, HJ, HK, HL, lY, HM, HN, lZ, l1, l2 int32
	var l3, gr, l4, ev, HO, HP, HQ, HR, dn, HS, l5, HT, HU, b5, l6, l7 int32
	var HV, HW, HX, l8, HY, HZ, l9, ma, mb, mc, gs, md, ew, H0, H1, H2 int32
	var H3, do, H4, me, H5, H6, b6, mf, mg, H7, H8, H9, mh, Ia, Ib, mi int32
	var mj, mk, ml, gt, mm, ex, Ic, Id, Ie, If, dp, Ig, mn, Ih, Ii, b7 int32
	var mo, mp, Ij, Ik, Il, mq, Im, In, mr, ms, mt, mu, hD, ey, Io, Ip int32
	var Iq, Ir, aM, Is, It, Iu, Iv, mv, Iw, Ix, mw, mx, my, mz, hE, ez int32
	var Iy, Iz, IA, IB, aN, IC, ID, IE, IF, mA, IG, IH, mB, mC, mD, mE int32
	var hF, eA, II, IJ, IK, IL, aO, IM, IN, IO, IP, mF, IQ, IR, mG, mH int32
	var mI, mJ, hG, eB, IS, IT, IU, IV, aP, IW, IX, IY, IZ, mK, I0, I1 int32
	var mL, mM, mN, mO, hH, eC, I2, I3, I4, I5, aQ, I6, I7, I8, I9, mP int32
	var Ja, Jb, mQ, mR, mS, mT, mU, Jc, Jd, Je, b8, Jf, mV, mW, Jg, Jh int32
	var Ji, mX, mY, mZ, m0, m1, Jj, Jk, dq, m2, m3, Jl, Jm, Jn, Jo, m4 int32
	var m5, hI, hJ, Jp, m6, Jq, b, Jr, Js, b9, Jt, Ju, Jv, m7, Jw, Jx int32
	var m8, m9, na, nb, aR, nc, Jy, Jz, JA, JB, gu, eD, JC, JD, JE, JF int32
	var as, JG, JH, hK, nd, eE, JI, JJ, JK, ne, JL, JM, nf, ng, nh, ni int32
	var gv, nj, eF, JN, JO, JP, JQ, aS, JR, JS, JT, JU, nk, JV, JW, nl int32
	var nm, hL, nn, no, gw, np, eG, JX, JY, JZ, J0, aT, J1, J2, J3, J4 int32
	var nq, J5, J6, nr, ns, hM, nt, nu, gx, nv, eH, J7, J8, J9, Ka, aU int32
	var Kb, Kc, Kd, Ke, nw, Kf, Kg, nx, ny, hN, nz, nA, gy, nB, eI, Kh int32
	var Ki, Kj, Kk, ax, Kl, Km, hO, nC, Kn, Ko, Kp, nD, Kq, Kr, nE, nF int32
	var hP, nG, nH, gz, nI, eJ, Ks, Kt, Ku, Kv, aV, Kw, Kx, Ky, Kz, nJ int32
	var KA, KB, nK, nL, hQ, nM, nN, gA, nO, eK, KC, KD, KE, KF, aW, KG int32
	var KH, KI, KJ, nP, KK, KL, nQ, nR, hR, nS, nT, gB, nU, eL, KM, KN int32
	var KO, KP, aX, KQ, KR, KS, KT, nV, KU, KV, nW, nX, hS, nY, nZ, gC int32
	var n0, eM, KW, KX, KY, KZ, aY, K0, K1, K2, K3, n1, K4, K5, n2, n3 int32
	var hT, n4, n5, gD, n6, eN, K6, K7, K8, K9, aZ, La, Lb, Lc, Ld, n7 int32
	var Le, Lf, n8, n9, hU, oa, ob, gE, oc, eO, Lg, Lh, Li, Lj, a0, Lk int32
	var Ll, Lm, Ln, od, Lo, Lp, oe, of, hV, og, oh, gF, oi, eP, Lq, Lr int32
	var Ls, Lt, a1, Lu, Lv, Lw, Lx, oj, Ly, Lz, ok, ol, hW, om, on, hX int32
	var ay, oo, op, LA, LB, LC, hY, hZ, eQ, LD, LE, LF, LG, az, h0, LH int32
	var eR, LI, LJ, LK, oq, LL, LM, or, os, ot, ou, LN, LO, ov, LP, LQ int32
	var ow, a2, h1, gG, LR, LS, a3, LT, ox, LU, oy, LV, LW, dr, oz, oA int32
	var oB, eS, oC, oD, ca, oE, oF, oG, oH, LX, LY, LZ, oI, L0, L3, oJ int32
	var oK, oL, oM, L5, L7, oN, Ma, Mb, oO, cb, h2, Mc, Md, a4, Me, oP int32
	var Mf, oQ, Mg, Mh, ds, h3, oR, oS, eT, oT, oU, cc, oV, oW, oX, oY int32
	var Mi, Mj, Mk, oZ, Ml, Mm, o0, o1, o2, o3, Mn, Mo, o4, Mp, Mq, o5 int32
	var dt, o6, o7, Mr, Ms, a5, Mt, o8, Mu, o9, Mv, Mw, du, pa, pb, eU int32
	var pc, pd, cd, pe, pf, pg, ph, Mx, My, Mz, pi, MA, MB, pj, pk, pl int32
	var pm, MC, MD, pn, ME, MF, po, a6, h4, gH, MG, MH, a7, MI, pp, MJ int32
	var pq, MK, ML, dv, pr, ps, pt, eV, pu, pv, ce, pw, px, py, pz, MM int32
	var MN, MO, pA, MP, MQ, pB, pC, pD, pE, MR, MS, pF, MT, MU, pG, cf int32
	var h5, MV, MW, a8, MX, pH, MY, pI, MZ, M0, dw, h6, pJ, pK, eW, pL int32
	var pM, cg, pN, pO, pP, pQ, M1, M2, M3, pR, M4, M5, pS, pT, pU, pV int32
	var M6, M7, pW, M8, M9, pX, dx, pY, pZ, Na, Nb, a9, Nc, p0, Nd, p1 int32
	var Ne, Nf, dy, p2, p3, eX, p4, p5, ch, p6, p7, p8, p9, Ng, Nh, Ni int32
	var qa, Nj, Nk, qb, qc, qd, qe, Nl, Nm, qf, Nn, No, qg, ba, h7, gI int32
	var Np, Nq, bb, Nr, qh, Ns, qi, Nt, Nu, dz, qj, qk, ql, eY, qm, qn int32
	var ci, qo, qp, qq, qr, Nv, Nw, Nx, qs, Ny, Nz, qt, qu, qv, qw, NA int32
	var NB, qx, NC, ND, qy, cj, h8, NE, NF, bc, NG, qz, NH, qA, NI, NJ int32
	var dA, h9, qB, qC, eZ, qD, qE, ck, qF, qG, qH, qI, NK, NL, NM, qJ int32
	var NN, NO, qK, qL, qM, qN, NP, NQ, qO, NR, NS, qP, dB, qQ, qR, NT int32
	var NU, bd, NV, qS, NW, qT, NX, NY, dC, qU, qV, e0, qW, qX, cl, qY int32
	var qZ, q0, q1, NZ, N0, N1, q2, N2, N3, q3, q4, q5, q6, N4, N5, q7 int32
	var N6, N7, q8, be, ia, gJ, N8, N9, bf, Oa, q9, Ob, ra, Oc, Od, dD int32
	var rb, rc, rd, e1, re, rf, cm, rg, rh, ri, rj, Oe, Of, Og, rk, Oh int32
	var Oi, rl, rm, rn, ro, Oj, Ok, rp, Ol, Om, rq, cn, ib, On, Oo, bg int32
	var Op, rr, Oq, rs, Or, Os, dE, ic, rt, ru, e2, rv, rw, co, rx, ry int32
	var rz, rA, Ot, Ou, Ov, rB, Ow, Ox, rC, rD, rE, rF, Oy, Oz, rG, OA int32
	var OB, rH, dF, rI, rJ, OC, OD, bh, OE, rK, OF, rL, OG, OH, dG, rM int32
	var rN, e3, rO, rP, cp, rQ, rR, rS, rT, OI, OJ, OK, rU, OL, OM, rV int32
	var rW, rX, rY, ON, OO, rZ, OP, OQ, r0, bi, id, gK, OR, OS, bj, OT int32
	var r1, OU, r2, OV, OW, dH, r3, r4, r5, e4, r6, r7, cq, r8, r9, sa int32
	var sb, OX, OY, OZ, sc, O0, O1, sd, se, sf, sg, O2, O3, O4, O5, sh int32
	var O6, O7, O8, bk, si, sj, O9, Pa, Pb, gL, e5, Pc, Pd, Pe, Pf, aA int32
	var Pg, e6, Ph, Pi, Pj, sk, Pk, Pl, sl, sm, sn, so, Pm, Pn, sp, Po int32
	var Pp, sq, dI, sr, Pq, Pr, bl, Ps, ss, Pt, st, Pu, Pv, dJ, su, sv int32
	var sw, e7, sx, sy, cr, sz, sA, sB, sC, Pw, Px, Py, sD, Pz, PA, sE int32
	var sF, sG, sH, PB, PC, sI, PD, PE, sJ, dK, sK, sL, PF, PG, bm, PH int32
	var sM, PI, sN, PJ, PK, dL, sO, sP, e8, sQ, sR, cs, sS, sT, sU, sV int32
	var PL, PM, PN, sW, PO, PP, sX, sY, sZ, s0, PQ, PR, s1, PS, PT, s2 int32
	var ct, s3, ie, PU, PV, bn, PW, s4, PX, s5, PY, PZ, dM, s6, s7, e9 int32
	var s8, s9, cu, ta, tb, tc, td, P0, P1, P2, te, P3, P4, tf, tg, th int32
	var ti, P5, P6, tj, P7, P8, tk, tl, dN, tm, P9, Qa, bo, Qb, tn, Qc int32
	var to, Qd, Qe, dO, tp, tq, tr, fa, ts, tt, cv, tu, tv, tw, tx, Qf int32
	var Qg, Qh, ty, Qi, Qj, tz, tA, tB, tC, Qk, Ql, tD, Qm, Qn, tE, tF int32
	var dP, tG, tH, Qo, Qp, bp, Qq, tI, Qr, tJ, Qs, Qt, dQ, tK, tL, fb int32
	var tM, tN, cw, tO, tP, tQ, tR, Qu, Qv, Qw, tS, Qx, Qy, tT, tU, tV int32
	var tW, Qz, QA, tX, QB, QC, tY, cx, tZ, ig, QD, QE, bq, QF, t0, QG int32
	var t1, QH, QI, dR, t2, t3, fc, t4, t5, cy, t6, t7, t8, t9, QJ, QK int32
	var QL, ua, QM, QN, ub, uc, ud, ue, QO, QP, uf, QQ, QR, ug, uh, dS int32
	var ui, QS, QT, br, QU, uj, QV, uk, QW, QX, dT, ul, um, un, fd, uo int32
	var up, cz, uq, ur, us, ut, QY, QZ, Q0, uu, Q1, Q2, uv, uw, ux, uy int32
	var Q3, Q4, uz, Q5, Q6, uA, uB, dU, uC, uD, Q7, Q8, bs, Q9, uE, Ra int32
	var uF, Rb, Rc, dV, uG, uH, fe, uI, uJ, cA, uK, uL, uM, uN, Rd, Re int32
	var Rf, uO, Rg, Rh, uP, uQ, uR, uS, Ri, Rj, uT, Rk, Rl, uU, cB, uV int32
	var ih, Rm, Rn, bt, Ro, uW, Rp, uX, Rq, Rr, dW, uY, uZ, ff, u0, u1 int32
	var cC, u2, u3, u4, u5, Rs, Rt, Ru, u6, Rv, Rw, u7, u8, u9, va, Rx int32
	var Ry, vb, Rz, RA, vc, vd, dX, ve, RB, RC, bu, RD, vf, RE, vg, RF int32
	var RG, dY, vh, vi, vj, fg, vk, vl, cD, vm, vn, vo, vp, RH, RI, RJ int32
	var vq, RK, RL, vr, vs, vt, vu, RM, RN, vv, RO, RP, vw, vx, dZ, vy int32
	var vz, RQ, RR, bv, RS, vA, RT, vB, RU, RV, d0, vC, vD, fh, vE, vF int32
	var cE, vG, vH, vI, vJ, RW, RX, RY, vK, RZ, R0, vL, vM, vN, vO, R1 int32
	var R2, vP, R3, R4, vQ, cF, vR, ii, R5, R6, bw, R7, vS, R8, vT, R9 int32
	var Sa, d1, vU, vV, fi, vW, vX, cG, vY, vZ, v0, v1, Sb, Sc, Sd, v2 int32
	var Se, Sf, v3, v4, v5, v6, Sg, Sh, v7, Si, Sj, v8, v9, d2, wa, Sk int32
	var Sl, bx, Sm, wb, Sn, wc, So, Sp, d3, wd, we, wf, fj, wg, wh, cH int32
	var wi, wj, wk, wl, Sq, Sr, Ss, wm, St, Su, wn, wo, wp, wq, Sv, Sw int32
	var Sx, Sy, wr, Sz, SA, SB, ij, fk, SC, SD, SE, SF, by, SG, SH, SI int32
	var SJ, ws, SK, SL, wt, wu, wv, ww, SM, SN, wx, SO, SP, wy, wz, d4 int32
	var wA, wB, SQ, SR, bz, SS, wC, ST, wD, SU, SV, d5, wE, wF, fl, wG int32
	var wH, cI, wI, wJ, wK, wL, SW, SX, SY, wM, SZ, S0, wN, wO, wP, wQ int32
	var S1, S2, wR, S3, S4, wS, cJ, wT, S5, S6, bA, S7, wU, S8, wV, S9 int32
	var Ta, d6, wW, wX, wY, fm, wZ, w0, cK, w1, w2, w3, w4, Tb, Tc, Td int32
	var w5, Te, Tf, w6, w7, w8, w9, Tg, Th, xa, Ti, Tj, xb, xc, d7, xd int32
	var Tk, Tl, bB, Tm, xe, Tn, xf, To, Tp, d8, xg, xh, xi, fn, xj, xk int32
	var cL, xl, xm, xn, xo, Tq, Tr, Ts, xp, Tt, Tu, xq, xr, xs, xt, Tv int32
	var Tw, xu, Tx, Ty, xv, xw, d9, xx, xy, Tz, TA, bC, TB, xz, TC, xA int32
	var TD, TE, ea, xB, xC, fo, xD, xE, cM, xF, xG, xH, xI, TF, TG, TH int32
	var xJ, TI, TJ, xK, xL, xM, xN, TK, TL, xO, TM, TN, xP, xQ, cN, xR int32
	var TO, TP, bD, TQ, xS, TR, xT, TS, TT, eb, xU, xV, xW, fp, xX, xY int32
	var cO, xZ, x0, x1, x2, TU, TV, TW, x3, TX, TY, x4, x5, x6, x7, TZ int32
	var T1, x8, T2, T3, x9, ec, ya, T4, T5, bE, T6, yb, T7, yc, T8, T9 int32
	var ed, yd, ye, yf, fq, yg, yh, cP, yi, yj, yk, yl, Ua, Ub, Uc, ym int32
	var Ud, Ue, yn, yo, yp, yq, Uf, Ug, Uh, Ui, yr, Uj, Uk, Ul, ik, fr int32
	var Um, Un, Uo, Up, bF, Uq, Ur, Us, Ut, ys, Uu, Uv, yt, yu, yv, yw int32
	var Uw, Ux, yx, Uy, Uz, yy, ee, yz, yA, UA, UB, bG, UC, yB, UD, yC int32
	var UE, UF, ef, yD, yE, fs, yF, yG, cQ, yH, yI, yJ, yK, UG, UH, UI int32
	var yL, UJ, UK, yM, yN, yO, yP, UL, UM, yQ, UN, UO, yR, cR, yS, UP int32
	var UQ, bH, UR, yT, US, yU, UT, UU, eg, yV, yW, yX, ft, yY, yZ, cS int32
	var y0, y1, y2, y3, UV, UW, UX, y4, UY, UZ, y5, y6, y7, y8, U0, U1 int32
	var y9, U2, U3, za, eh, zb, U4, U5, bI, U6, zc, U7, zd, U8, U9, ei int32
	var ze, zf, zg, fu, zh, zi, cT, zj, zk, zl, zm, Va, Vb, Vc, zn, Vd int32
	var Ve, zo, zp, zq, zr, Vf, Vg, Vh, Vi, zs, Vj, Vk, Vl, zt, Vm, Vn int32
	var Vo, cU, Vp, zu, zv, Vq, Vr, Vs, zw, zx, zy, zz, il, fv, Vt, Vu int32
	var Vv, Vw, cV, Vx, zA, Vy, Vz, VA, zB, zC, im, fw, VB, VC, VD, VE int32
	var cW, VF, zD, VG, VH, VI, zE, zF, in, fx, VJ, VK, VL, VM, cX, VN int32
	var zG, VO, VP, VQ, zH, zI, VR, aa, zJ, E, zK, zL, N, gM, fy, io int32
	var zM, zN, VS, z, zO, VT, VU, zP, zQ, ip, ad, at, VV, VW, VX, VY int32
	var VZ, V0, V1, V2, V3, V4, V5, V6, fz, iq, V7, V8, V9, Wa, au, Wb int32
	var Wc, fA, Wd, We, Wf, zR, Wg, Wh, zS, zT, zU, zV, ir, fB, Wi, Wj int32
	var Wk, Wl, bJ, Wm, Wn, Wo, Wp, zW, Wq, Wr, zX, zY, zZ, z0, is, fC int32
	var Ws, Wt, Wu, Wv, bK, Ww, Wx, Wy, Wz, z1, WA, WB, z2, z3, z4, z5 int32
	var it, fD, WC, WD, WE, WF, bL, WG, WH, WI, WJ, z6, WK, WL, z7, z8 int32
	var z9, Aa, WM, WN, bM, WO, Ab, Ac, Ad, Ae, WP, WQ, WR, Af, Ag, Ah int32
	var Ai, Aj, Ak, Al, Am, bN, An, WS, WT, WU, WV, gN, fE, WW, WX, WY int32
	var WZ, bO, W0, fF, Ao, Ap, W1, W2, W3, Aq, Ar, aB, As, W4, W5, W6 int32
	var W7, At, W8, W9, Xa, Xb, gO, fG, Xc, Xd, Xe, Xf, bP, Xg, fH, Au int32
	var Av, Xh, Xi, Xj, Aw, Ax, iu, fI, Xk, Xl, Xm, Xn, cY, Xo, Ay, Xp int32
	var Xq, Xr, Az, AA, iv, fJ, Xs, Xt, Xu, Xv, cZ, Xw, AB, Xx, Xy, Xz int32
	var AC, AD, iw, fK, XA, XB, XC, XD, c0, XE, AE, XF, XG, XH, AF, AG int32
	var gP, fL, XI, XJ, XK, XL, an, XM, XN, XO, AH, AI, XP, XQ, bQ, XR int32
	var AJ, XS, AK, XT, XU, ix, iy, AL, AM, XV, XW, AN, AO, XX, XY, XZ int32
	var AP, AQ, iz, fM, X0, X1, X2, X3, c1, X4, AR, X5, X6, X7, AS, AT int32
	var iA, fN, X8, X9, Ya, Yb, c2, Yc, AU, Yd, Ye, Yf, AV, AW, iB, fO int32
	var Yg, Yh, Yi, Yj, c3, Yk, AX, Yl, Ym, Yn, AY, AZ, gQ, fP, Yo, Yp int32
	var Yq, Yr, c4, Ys, A0, Yt, Yu, Yv, A1, A2, Yw, A3, Yx, Yy, A4, Yz int32
	var YA, YB, YC, aC, A5, YD, YE, A6, YF, YG, YH, aD, A7, A8, YI, A9 int32
	var YJ, Ba, YK, YL, c5, Bb, Bc, Bd, Be, Bf, YM, YN, YO, Bg, Bh, gR int32
	var fQ, YP, YQ, YR, YS, c6, YT, Bi, YU, YV, YW, Bj, Bk, YX, YY, bR int32
	var YZ, Bl, Y0, Bm, Y1, Y2, c7, Bn, Bo, Bp, Bq, ab, Br, Bs, Bt, ah int32
	var iC, iD, iE, iF, Bu, Bv, Bw, ar, Bx, iG, By, Y3, Y4, ac, Bz, BA int32
	var BB, Y5, Y6, BC, BD, BE, iH, fR, Y7, Y8, Y9, Za, bS, Zb, Zc, Zd int32
	var Ze, BF, Zf, Zg, BG, BH, BI, BJ, gS, aE, BK, BL, BM, Zh, Zi, Zj int32
	var gT, fS, Zk, Zl, Zm, Zn, aF, Zo, fT, Zp, Zq, Zr, BN, Zs, Zt, BO int32
	var BP, BQ, BR, Zu, Zv, c8, iI, Zw, BS, BT, Zx, Zy, Zz, BU, BV, BW int32
	var BX, BY, BZ, B0, B1, ej, B2, B3, ZA, ZB, ZC, B4, B5, iJ, iK, iL int32
	var B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, ai, aj, ak, Ch, iM int32
	var Ci, Cj, Ck, iN, Cl, Cm, Cn, Co, Cp, fU, iO, Cq, Cr, Cs, Ct, Cu int32
	var iP, Cv, Cw, Cx, Cy, Cz, CA, iQ, CB, CC, CD, CE, CF, CG, iR, CH int32
	var CI, CJ, CK, CL, CM, iS, CN, CO, CP, CQ, CR, CS, iT, CT, CU, CV int32
	var CW, ao, CX, CY, CZ, iU, C0, C1, C2, C3, gU, gV, ZD, ZE, ZF, ZG int32
	var ap, C4, C5, gW, C6, C7, gX, C8, C9, gY, Da, Db, gZ, g, h, i int32
	var j, Dc, s, t, u, O, P, Q, R, Dd, iV, iW, g0, iX, De, Df int32
	var A, B, C, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, iY, Dr int32
	var aG, aH, aI, aJ, Ds, iZ, v, w, x, y, Dt, Du, Dv, Dw, Dx, Dy int32
	var bT, bU, bV, bW, bX, bY, G, F, H, I, J, K, L, Dz, DA, S int32
	var T, U, V, W, X, DB, DC, fV, fW, fX, fY, fZ, f0, l, n, o int32
	var p, q, k, r, DD, DE, i0, i1, i2, i3, i4, i5, g1, g2, g3, g4 int32
	var g5, g6, DF, DG, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, DH, DI int32
	var c9, da, db, dc, DJ, DK, DL, DM, DN, DO, DP, ZH, ZI, ZJ, i6, i7 int32
	var DQ, DR, e, f, ZK, DS, ZL, ZM, i8, DT, g7, ZN, DU, DV, ZO, ZP int32
	var ZQ, ZR, ZS, ZT, DW, i9 int32
	var ZU, ZV, ZW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D6, F4, GP, GZ, Hi, HC, HS, H4, Ig, Is, IC, IM, IW, I6, Jf, JG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JR, J1, Kb, Kl, Kw, KG, KQ, K0, La, Lk, Lu, LH, Pg, SG, Uq, Vp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vx, VF, VN, Wb, Wc, Wm, Ww, WG, WO, W0, Xg, Xo, Xw, XE, XM, X4
	_, _, _, _, _, _, _, _ = Yc, Yk, Ys, YT, Zb, Zo, Zw, ZG
	DX = m.G0
	c = DX - 272
	m.G0 = c
	DY = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[0])))
	if ja == 0 {
		goto fP
	}
	if ja != l0 {
		goto fQ
	}
	i9 = 0
M:
	m.G0 = c + 272
	return i9
fP:
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jb {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jb + 1
fR:
	jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[0]))) = l0
	gb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1]))) = gb
	g8 = 0
	if gb != 0 {
		goto fS
	}
	e = g8
	f = 1
a:
	ZK = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[0])))
	if DS == 0 {
		goto fT
	}
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[1])))
	if e^1|base.B2i32(ZM == 0) != 0 {
		g7 = DS
		goto fU
	}
	i8 = m.G1
	Fn1374(m, i8+93816, f, i8+2848)
	a = m.M
	DT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[0])))
	if DT == 0 {
		goto o
	}
	g7 = DT
fU:
	ZN = m.G1
	*(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[0]))) = 0
	DU = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < DU {
		goto o
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = DV
	if DV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
o:
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[0])))
	if ZT != 0 {
		goto fV
	}
	DW = -1
fW:
	i9 = DW
	goto M
fQ:
	DZ = m.G1
	D0 = m.G6
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	m.Env.PyErr_SetString(m, D1, DZ+124441)
	a = m.M
	i9 = -1
	goto M
fS:
	jd = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < jd {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = jd + 1
fX:
	je = m.G1
	jf = m.Env.PyImport_AddModuleRef(m, je+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[2]))) = jf
	if jf == 0 {
		e = g8
		f = 1
		goto a
	}
	jg = m.G1
	jh = m.Env.PyImport_AddModuleRef(m, jg+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[3]))) = jh
	if jh == 0 {
		e = g8
		f = 1
		goto a
	}
	ji = 0
	g9 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[0])))
	D3 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[2])))
	D4 = m.Env.PyObject_SetAttrString(m, D2, g9+106005, D3)
	a = m.M
	if !(ji <= D4) {
		e = ji
		f = 1
		goto a
	}
	D5 = m.G7
	ha = *(*int32)(unsafe.Add(a, uint32(D5)))
	if ha&-65536 == 51314688 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = int32(uint32(ha) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+52))) = int32(uint32(ha)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 64424509443
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hb + 93821
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hb + 61814
	jj = c + 64
	D6 = m.Env.PyOS_snprintf(m, jj, int32(200), hb+92658, c+32)
	a = m.M
	jk = 1
	hc = 0
	D7 = m.Env.PyErr_WarnEx(m, hc, jj, jk)
	a = m.M
	if D7 < hc {
		e = hc
		f = jk
		goto a
	}
fY:
	jl = 0
	D8 = m.G1
	jm = m.Env.PyTuple_New(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[4]))) = jm
	if jm == 0 {
		e = jl
		f = 1
		goto a
	}
	jn = 0
	jo = m.G1
	jp = m.Env.PyBytes_FromStringAndSize(m, jo+125401, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[5]))) = jp
	if jp == 0 {
		e = jn
		f = 1
		goto a
	}
	jq = 0
	jr = m.G1
	js = m.Env.PyUnicode_FromStringAndSize(m, jr+125401, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[6]))) = js
	if js == 0 {
		e = jq
		f = 1
		goto a
	}
	hd = 0
	ae = m.Env.PyBytes_FromStringAndSize(m, hd, int32(11786))
	a = m.M
	if ae == hd {
		e = hd
		f = 1
		goto a
	}
	ek = ae + 16
	jt = 0
	ju = jt
	he = jt
fZ:
	D9 = m.G1
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(D9+264848+he))))
	dd = ju
	gc = Ea | 65280
	bZ = he + 1
f0:
	if gc&1 == 0 {
		goto f1
	}
	Eb = m.G1
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Eb+264848+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(ek+dd))) = uint8(Ec)
	jv = 1
	ge = dd + jv
	gf = bZ + jv
f2:
	if 11786 <= uint32(ge) {
		goto f3
	}
	if gc&512 == 0 {
		ju = ge
		he = gf
		goto fZ
	}
	dd = ge
	gc = int32(uint32(gc) >> 1)
	bZ = gf
	goto f0
f3:
	if gf != 7776 {
		goto f4
	}
	hj = 0
	hk = hj
	gg = hj
	hl = hj
f5:
	Eg = m.G1
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(Eg+262896+gg))))
	jz = Eh & 511
	jA = 0
	gh = m.Env.PyUnicode_DecodeUTF8(m, ek+hk, jz, jA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gh
	if gh == jA {
		gi = gh
		goto N
	}
	if uint32(hl) < 39 {
		gi = gh
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, c+64)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gi = Ei
N:
	if gi != 0 {
		goto f6
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	e = 0
	f = 1
	goto a
f1:
	jw = bZ + 2
	Ed = m.G1
	jx = Ed + 264848 + bZ
	jy = int32(*(*int8)(unsafe.Add(a, uint32(jx))))
	hf = jy & 255
	el = int32(*(*uint8)(unsafe.Add(a, uint32(jx+1))))
	if jy <= -1 {
		goto f7
	}
	hg = jw
	gd = el
	hh = hf
P:
	hi = gd + 3
	if hi == 0 {
		goto f8
	}
	base.MemoryCopy(m, ek+dd, ek+(dd-(hh+gd))+-3, hi)
f8:
	ge = hi + dd
	gf = hg
	goto f2
f7:
	if !(base.I32_extend8_s(el) < 0) {
		hg = jw
		gd = el & 31
		hh = el<<2&384 + hf
		goto P
	}
	Ee = m.G1
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(Ee+264848+bZ+2))))
	hg = bZ + 3
	gd = Ef
	hh = el<<7&16256 + hf
	goto P
f4:
	ZH = m.G1
	ZI = m.G6
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)))
	m.Env.PyErr_SetString(m, ZJ, ZH+90949)
	a = m.M
	i6 = 0
	i7 = 1
	DQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < DQ {
		e = i6
		f = i7
		goto a
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = DR
	if DR != 0 {
		e = i6
		f = i7
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = i6
	f = i7
	goto a
f9:
	hm = jD
	gj = -216
ga:
	jF = m.G1
	Ek = int32(*(*uint16)(unsafe.Add(a, uint32(jF+264624+gj+216))))
	jG = Ek & 1023
	jH = m.Env.PyBytes_FromStringAndSize(m, ek+hm, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF+926532+gj+2456))) = jH
	if jH != 0 {
		goto gb
	}
	hn = 0
	ho = 1
	jI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jI {
		e = hn
		f = ho
		goto a
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jJ
	if jJ != 0 {
		e = hn
		f = ho
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = hn
	f = ho
	goto a
f6:
	Ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ej+926532+gg+516))) = gi
	jD = hk + jz
	jE = hl + 1
	if jE != 431 {
		hk = jD
		gg = gg + 4
		hl = jE
		goto f5
	}
	goto f9
gc:
	jL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	hp = 516
gd:
	hq = 1
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El+926532+hp)))
	En = m.Env.PyObject_Hash(m, Em)
	a = m.M
	if En == -1 {
		goto ge
	}
	jN = hp + 4
	if jN != 2456 {
		hp = jN
		goto gd
	}
	av = 0
	Eo = m.G1
	jO = m.Env.PyLong_FromLong(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[7]))) = jO
	if jO == av {
		e = av
		f = hq
		goto a
	}
	Ep = m.G1
	jP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[8]))) = jP
	if jP == 0 {
		e = av
		f = hq
		goto a
	}
	de = 1
	Eq = m.G1
	jQ = m.Env.PyLong_FromLong(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[9]))) = jQ
	if jQ == 0 {
		e = av
		f = de
		goto a
	}
	Er = m.G1
	jR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[10]))) = jR
	if jR == 0 {
		e = av
		f = de
		goto a
	}
	Es = m.G1
	jS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[11]))) = jS
	if jS == 0 {
		e = av
		f = de
		goto a
	}
	Et = m.G1
	jT = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[12]))) = jT
	if jT == 0 {
		e = av
		f = de
		goto a
	}
	Eu = m.G1
	jU = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[13]))) = jU
	if jU == 0 {
		e = av
		f = de
		goto a
	}
	Ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ev != 0 {
		goto g
	}
	jV = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jV == 0 {
		goto r
	}
	Ew = m.G1
	em = m.Env.PyUnicode_FromStringAndSize(m, Ew+114226, int32(9))
	a = m.M
	if em == 0 {
		goto r
	}
	en = m.Env.PyObject_GetItem(m, jV, em)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jW {
		goto R
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jX
	if jX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
R:
	if en == 0 {
		goto r
	}
	jY = m.Env.PyObject_IsTrue(m, en)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jZ {
		goto S
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = j0
	if j0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
S:
	if jY == -1 {
		goto r
	}
	Ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[14]))) = jY
gf:
	EA = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = EA
	j2 = 1
	eo = m.Env.PyTuple_Pack(m, j2, c+16)
	a = m.M
	if eo == 0 {
		goto gg
	}
	j3 = m.G1
	j4 = Fn1345(m, 0, j3+671888, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[15]))) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < j5 {
		j7 = j4
		goto gh
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = j6
	if j6 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
gi:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[15])))
	j7 = EC
gh:
	if j7 != 0 {
		goto T
	}
gg:
	ED = m.Env.PyErr_Occurred(m)
	a = m.M
	if ED == 0 {
		goto T
	}
	e = 1
	f = j2
	goto a
gb:
	jK = gj + 4
	if jK != 0 {
		hm = hm + jG
		gj = jK
		goto ga
	}
	goto gc
g:
	DP = 1
	e = DP
	f = DP
	goto a
ge:
	e = 0
	f = hq
	goto a
r:
	j1 = 1
	Ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[14]))) = j1
	Ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ez == 0 {
		goto gf
	}
	e = 1
	f = j1
	goto a
T:
	EE = m.Env.PyErr_Occurred(m)
	a = m.M
	if EE != 0 {
		goto g
	}
	hr = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	j8 = Fn1345(m, EF, hr+671976, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[16]))) = j8
	if j8 != 0 {
		goto gj
	}
	EG = m.Env.PyErr_Occurred(m)
	a = m.M
	if EG != 0 {
		goto g
	}
gj:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[17])))
	if EI == 0 {
		goto gk
	}
	hs = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[0])))
	EK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[18])))
	EL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[19])))
	EM = m.Env.PyObject_SetAttr(m, EJ, EK, EL)
	a = m.M
	if EM < 0 {
		goto g
	}
gk:
	ht = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ht == 0 {
		goto g
	}
	EN = m.G1
	EO = m.Env.PyDict_GetItemString(m, ht, EN+93821)
	a = m.M
	if EO != 0 {
		goto gl
	}
	j9 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[0])))
	EQ = m.Env.PyDict_SetItemString(m, ht, j9+93821, EP)
	a = m.M
	if EQ < 0 {
		goto g
	}
gl:
	ER = Fn1346(m)
	a = m.M
	if ER < 0 {
		goto g
	}
	ES = Fn1347(m)
	a = m.M
	if ES < 0 {
		goto g
	}
	ET = Fn1348(m)
	a = m.M
	if ET < 0 {
		goto g
	}
	EU = Fn1349(m)
	a = m.M
	if EU < 0 {
		goto g
	}
	EV = Fn1350(m)
	a = m.M
	if EV < 0 {
		goto g
	}
	EW = Fn1351(m)
	a = m.M
	if EW < 0 {
		goto g
	}
	EX = Fn1352(m)
	a = m.M
	if EX < 0 {
		goto g
	}
	EY = Fn1353(m)
	a = m.M
	if EY < 0 {
		goto g
	}
	EZ = Fn1354(m)
	a = m.M
	if EZ < 0 {
		goto g
	}
	E0 = Fn1355(m)
	a = m.M
	if E0 < 0 {
		goto g
	}
	E1 = Fn1356(m)
	a = m.M
	if E1 < 0 {
		goto g
	}
	E2 = Fn1357(m)
	a = m.M
	if E2 < 0 {
		goto g
	}
	ag = 1
	E3 = Fn1358(m)
	a = m.M
	if !(0 <= E3) {
		e = ag
		f = 1
		goto a
	}
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[20])))
	df = Fn1359(m, E5)
	a = m.M
	if df == 0 {
		e = ag
		f = 3
		goto a
	}
	ka = 0
	kb = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	E7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[20])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, df)
	a = m.M
	if ka <= E8 {
		goto gm
	}
	g = 3
	h = df
	i = ka
	j = 0
b:
	Dc = 0
	bT = g
	bU = h
	bV = i
	bW = Dc
	bX = j
	bY = Dc
p:
	G = bT
	F = bU
	H = bV
	I = 0
	J = bW
	K = bX
	L = bY
h:
	Dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Dz {
		goto U
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = DA
	if DA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if H == 0 {
		fV = G
		fW = I
		fX = J
		fY = K
		fZ = L
		goto t
	}
	S = G
	T = H
	U = I
	V = J
	W = K
	X = L
j:
	DB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < DB {
		fV = S
		fW = U
		fX = V
		fY = W
		fZ = X
		goto t
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = DC
	if DC != 0 {
		fV = S
		fW = U
		fX = V
		fY = W
		fZ = X
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	fV = S
	fW = U
	fX = V
	fY = W
	fZ = X
t:
	f0 = 0
	if fY == f0 {
		i0 = fV
		i1 = f0
		i2 = f0
		i3 = fW
		i4 = fX
		i5 = fZ
		goto gn
	}
	l = fV
	n = f0
	o = f0
	p = fW
	q = fX
	k = fY
	r = fZ
c:
	DD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < DD {
		goto V
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = DE
	if DE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	i0 = l
	i1 = n
	i2 = o
	i3 = p
	i4 = q
	i5 = r
gn:
	if i4 == 0 {
		f1 = i0
		f2 = i1
		f3 = i2
		f4 = i3
		f5 = i5
		goto u
	}
	g1 = i0
	g2 = i1
	g3 = i2
	g4 = i3
	g5 = i4
	g6 = i5
gp:
	DF = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < DF {
		f1 = g1
		f2 = g2
		f3 = g3
		f4 = g4
		f5 = g6
		goto u
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = DG
	if DG != 0 {
		f1 = g1
		f2 = g2
		f3 = g3
		f4 = g4
		f5 = g6
		goto u
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	f1 = g1
	f2 = g2
	f3 = g3
	f4 = g4
	f5 = g6
u:
	if f5 == 0 {
		c9 = f1
		da = f2
		db = f3
		dc = f4
		goto v
	}
	f6 = f1
	f7 = f2
	f8 = f3
	f9 = f4
	ga = f5
W:
	DH = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < DH {
		c9 = f6
		da = f7
		db = f8
		dc = f9
		goto v
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = DI
	if DI != 0 {
		c9 = f6
		da = f7
		db = f8
		dc = f9
		goto v
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	c9 = f6
	da = f7
	db = f8
	dc = f9
v:
	if db == 0 {
		goto w
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < DJ {
		goto w
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = DK
	if DK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
w:
	if dc == 0 {
		goto x
	}
	DL = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < DL {
		goto x
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = DM
	if DM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	if da == 0 {
		e = ag
		f = c9
		goto a
	}
	DN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < DN {
		e = ag
		f = c9
		goto a
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = DO
	if DO != 0 {
		e = ag
		f = c9
		goto a
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	e = ag
	f = c9
	goto a
X:
	bT = Du
	bU = Dv
	bV = Dw
	bW = 0
	bX = Dx
	bY = Dy
	goto p
d:
	Dt = 0
	S = v
	T = w
	U = Dt
	V = x
	W = y
	X = Dt
	goto j
y:
	v = lv
	w = al
	x = iZ
	y = d
	goto d
n:
	Ds = 0
	S = aG
	T = aH
	U = Ds
	V = Ds
	W = aI
	X = aJ
	goto j
Y:
	aG = lv
	aH = al
	aI = d
	aJ = Dr
	goto n
Z:
	iY = 0
	l = Dn
	n = Do
	o = iY
	p = iY
	q = Dp
	k = Dq
	r = iY
	goto c
aa:
	Dm = 0
	l = Dh
	n = Di
	o = Dj
	p = Dk
	q = Dm
	k = Dl
	r = Dm
	goto c
f:
	Dg = 0
	Dh = A
	Di = Dg
	Dj = B
	Dk = Dg
	Dl = C
	goto aa
ab:
	aG = 103
	aH = am
	aI = d
	aJ = Df
	goto n
ac:
	S = 110
	T = am
	U = 0
	V = De
	W = d
	X = gp
	goto j
z:
	aG = 244
	aH = aq
	aI = d
	aJ = iX
	goto n
A:
	g0 = 0
	l = iV
	n = g0
	o = iW
	p = g0
	q = g0
	k = d
	r = g0
	goto c
ad:
	aG = 370
	aH = aR
	aI = b
	aJ = Dd
	goto n
i:
	Dh = O
	Di = P
	Dj = 0
	Dk = Q
	Dl = R
	goto aa
e:
	O = s
	P = t
	Q = 0
	R = u
	goto i
ae:
	s = 546
	t = 0
	u = b
	goto e
gm:
	kc = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kc {
		goto af
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kd
	if kd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
af:
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[21])))
	dg = Fn1359(m, Fa)
	a = m.M
	if dg == 0 {
		e = ag
		f = 4
		goto a
	}
	ke = 0
	kf = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[21])))
	Fd = m.Env.PyDict_SetItem(m, Fb, Fc, dg)
	a = m.M
	if !(ke <= Fd) {
		g = 4
		h = dg
		i = ke
		j = 0
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kg {
		goto ag
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kh
	if kh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ag:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[22])))
	dh = Fn1359(m, Ff)
	a = m.M
	if dh == 0 {
		e = ag
		f = 5
		goto a
	}
	ki = 0
	kj = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	Fh = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[22])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, dh)
	a = m.M
	if !(ki <= Fi) {
		g = 5
		h = dh
		i = ki
		j = 0
		goto b
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kk {
		goto ah
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kl
	if kl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ah:
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[23])))
	di = Fn1359(m, Fk)
	a = m.M
	if di == 0 {
		e = ag
		f = 6
		goto a
	}
	km = 0
	kn = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[23])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, di)
	a = m.M
	if !(km <= Fn) {
		g = 6
		h = di
		i = km
		j = 0
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ko {
		goto ai
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kp
	if kp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ai:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[24])))
	dj = Fn1359(m, Fp)
	a = m.M
	if dj == 0 {
		e = ag
		f = 7
		goto a
	}
	kq = 0
	kr = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	Fr = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[24])))
	Fs = m.Env.PyDict_SetItem(m, Fq, Fr, dj)
	a = m.M
	if !(kq <= Fs) {
		g = 7
		h = dj
		i = kq
		j = 0
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ks {
		goto aj
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kt
	if kt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[25])))
	dk = Fn1359(m, Fu)
	a = m.M
	if dk == 0 {
		e = ag
		f = 8
		goto a
	}
	ku = 0
	kv = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[25])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, dk)
	a = m.M
	if !(ku <= Fx) {
		g = 8
		h = dk
		i = ku
		j = 0
		goto b
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kw {
		goto ak
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = kx
	if kx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	ep = m.G1
	ZU = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(ep)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ZW
	Fy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Fy
	Fz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Fz
	dl = Fn1360(m, c+64)
	a = m.M
	if dl == 0 {
		e = ag
		f = 10
		goto a
	}
	hu = 0
	ky = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	FB = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[31])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, dl)
	a = m.M
	if !(hu <= FC) {
		g = 10
		h = dl
		i = hu
		j = 0
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kz {
		goto al
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kA
	if kA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
al:
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[22])))
	aK = Fn1361(m, FE)
	a = m.M
	if aK == 0 {
		e = ag
		f = 22
		goto a
	}
	FF = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[32])))
	FG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(FG)+72))
	if kC == 0 {
		goto gq
	}
	FH = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aK, kB)
	a = m.M
	b0 = FH
gr:
	if b0 != 0 {
		goto gs
	}
	g = 22
	h = aK
	i = hu
	j = 0
	goto b
gq:
	FI = m.Env.PyObject_GetAttr(m, aK, kB)
	a = m.M
	b0 = FI
	goto gr
gs:
	kD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kD {
		goto am
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kE
	if kE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b0
	Y = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if Y == 0 {
		kF = 0
		v = 22
		w = b0
		x = kF
		y = kF
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kG {
		goto an
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kH
	if kH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
an:
	kI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kI {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kI + 1
gt:
	gk = 22
	Z = Fn1362(m, Y)
	a = m.M
	if Z == 0 {
		g = gk
		h = Y
		i = Y
		j = 0
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kJ {
		goto ao
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kK
	if kK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	af = Fn1363(m, Z)
	a = m.M
	if af == 0 {
		g = gk
		h = Y
		i = 0
		j = Z
		goto b
	}
	hv = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[26])))
	FJ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[33])))
	D = Fn1364(m, af, Z, kM, kM, FJ, hv)
	a = m.M
	if D == hv {
		Du = gk
		Dv = Y
		Dw = af
		Dx = Z
		Dy = hv
		goto X
	}
	if Z == Y {
		goto gu
	}
	kN = 0
	FK = m.G1
	FL = m.Env.PyDict_SetItemString(m, D, FK+106098, Y)
	a = m.M
	if FL < kN {
		bT = gk
		bU = Y
		bV = af
		bW = D
		bX = Z
		bY = kN
		goto p
	}
gu:
	kO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	FM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FN = m.G9
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[9])))
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[34])))
	if FM != FN {
		goto gv
	}
	FO = m.Env.PyDict_SetItem(m, D, kS, kR)
	a = m.M
	kT = FO
gw:
	kU = 0
	if kU <= kT {
		goto gx
	}
	S = 23
	T = af
	U = 0
	V = D
	W = Z
	X = kU
	goto j
gv:
	FP = m.Env.PyObject_SetItem(m, D, kS, kR)
	a = m.M
	kT = FP
	goto gw
gx:
	FQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FR = m.G9
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[10])))
	kX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[35])))
	if FQ != FR {
		goto gy
	}
	FS = m.Env.PyDict_SetItem(m, D, kX, kW)
	a = m.M
	kY = FS
gz:
	kZ = 0
	if kZ <= kY {
		goto gA
	}
	S = 24
	T = af
	U = 0
	V = D
	W = Z
	X = kZ
	goto j
gy:
	FT = m.Env.PyObject_SetItem(m, D, kX, kW)
	a = m.M
	kY = FT
	goto gz
gA:
	FU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FV = m.G9
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[11])))
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[36])))
	if FU != FV {
		goto gB
	}
	FW = m.Env.PyDict_SetItem(m, D, k2, k1)
	a = m.M
	k3 = FW
gC:
	k4 = 0
	if k4 <= k3 {
		goto gD
	}
	S = 25
	T = af
	U = 0
	V = D
	W = Z
	X = k4
	goto j
gB:
	FX = m.Env.PyObject_SetItem(m, D, k2, k1)
	a = m.M
	k3 = FX
	goto gC
gD:
	FY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	FZ = m.G9
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[12])))
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[37])))
	if FY != FZ {
		goto gE
	}
	F0 = m.Env.PyDict_SetItem(m, D, k7, k6)
	a = m.M
	k8 = F0
gF:
	hw = 0
	if hw <= k8 {
		goto gG
	}
	S = 26
	T = af
	U = 0
	V = D
	W = Z
	X = hw
	goto j
gE:
	F1 = m.Env.PyObject_SetItem(m, D, k7, k6)
	a = m.M
	k8 = F1
	goto gF
gG:
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[26])))
	b1 = Fn1365(m, af, F3, Z, D)
	a = m.M
	if b1 == 0 {
		S = 22
		T = af
		U = 0
		V = D
		W = Z
		X = hw
		goto j
	}
	F4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	k9 = 0
	la = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	F6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[26])))
	F7 = m.Env.PyDict_SetItem(m, F5, F6, b1)
	a = m.M
	if !(k9 <= F7) {
		bT = 22
		bU = b1
		bV = af
		bW = D
		bX = Z
		bY = k9
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lb {
		goto aq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lc
	if lc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aq:
	ld = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ld {
		goto ar
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = le
	if le != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	lf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lf {
		goto as
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lg
	if lg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	lh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lh {
		goto at
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = li
	if li != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[38])))
	dm = Fn1366(m, F9, c+68, -2147483648)
	a = m.M
	if dm == 0 {
		e = 1
		f = 29
		goto a
	}
	lj = 0
	lk = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	Gb = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[39])))
	Gc = m.Env.PyDict_SetItem(m, Ga, Gb, dm)
	a = m.M
	if !(lj <= Gc) {
		s = 29
		t = lj
		u = dm
		goto e
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ll {
		goto au
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lm
	if lm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
au:
	hx = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[1])))
	Ge = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[40])))
	Gf = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[41])))
	Gg = m.Env.PyDict_SetItem(m, Gd, Ge, Gf)
	a = m.M
	if !(0 <= Gg) {
		e = 1
		f = 31
		goto a
	}
	hy = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	Gi = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[42])))
	Gj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[43])))
	Gk = m.Env.PyDict_SetItem(m, Gh, Gi, Gj)
	a = m.M
	if !(0 <= Gk) {
		e = 1
		f = 37
		goto a
	}
	ln = 0
	gl = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	lo = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[44])))
	Gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[33])))
	Gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[45])))
	d = Fn1364(m, ln, Gl, lo, lo, Gm, Gn)
	a = m.M
	if d == 0 {
		e = 1
		f = 54
		goto a
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[42])))
	b2 = Fn1361(m, Gp)
	a = m.M
	if b2 == 0 {
		s = 67
		t = ln
		u = d
		goto e
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gr = m.G9
	Gs = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[46])))
	if Gq != Gr {
		goto gH
	}
	Gt = m.Env.PyDict_SetItem(m, d, lp, b2)
	a = m.M
	lq = Gt
gI:
	lr = 0
	if lr <= lq {
		goto gJ
	}
	v = 67
	w = b2
	x = lr
	y = d
	goto d
gH:
	Gu = m.Env.PyObject_SetItem(m, d, lp, b2)
	a = m.M
	lq = Gu
	goto gI
gJ:
	ls = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ls {
		goto av
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lt
	if lt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
av:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		s = 69
		t = 0
		u = d
		goto e
	}
	lu = 0
	lv = 69
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[47])))
	Gx = m.G5
	Gy = m.Env.PyDict_SetItem(m, al, Gw, Gx)
	a = m.M
	if Gy < lu {
		iZ = lu
		goto y
	}
	lw = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[48])))
	GB = m.G5
	GC = m.Env.PyDict_SetItem(m, al, GA, GB)
	a = m.M
	if GC < lw {
		iZ = lw
		goto y
	}
	lx = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[49])))
	GF = m.G31
	GG = m.Env.PyDict_SetItem(m, al, GE, GF)
	a = m.M
	if GG < lx {
		iZ = lx
		goto y
	}
	ly = 0
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[50])))
	GJ = m.G30
	GK = m.Env.PyDict_SetItem(m, al, GI, GJ)
	a = m.M
	if GK < ly {
		Dr = ly
		goto Y
	}
	gm = 0
	eq = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[51])))
	GM = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	GN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[52])))
	aw = Fn1367(m, eq+671120, gm, GL, gm, GM, GN, GO)
	a = m.M
	if aw == gm {
		Dr = gm
		goto Y
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+68)) = al
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er + 1
	if er == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	GQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GR = m.G9
	GS = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[53])))
	if GQ != GR {
		goto gK
	}
	GT = m.Env.PyDict_SetItem(m, d, lz, aw)
	a = m.M
	lA = GT
gL:
	lB = 0
	if lB <= lA {
		goto gM
	}
	Dn = 69
	Do = lB
	Dp = aw
	Dq = d
	goto Z
gK:
	GU = m.Env.PyObject_SetItem(m, d, lz, aw)
	a = m.M
	lA = GU
	goto gL
gM:
	lC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lC {
		goto aw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lD
	if lD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	gn = 0
	lE = 100
	es = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[54])))
	GW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[33])))
	GX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	GY = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[55])))
	b3 = Fn1367(m, es+671136, 2, GV, gn, GW, GX, GY)
	a = m.M
	if b3 == gn {
		A = lE
		B = gn
		C = d
		goto f
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	b4 = Fn1368(m, b3)
	a = m.M
	if b4 == 0 {
		hz = 0
		l = lE
		n = hz
		o = gn
		p = hz
		q = b3
		k = d
		r = hz
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lF {
		goto ax
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lG
	if lG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	G4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ha = m.G9
	Hb = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[56])))
	if G4 != Ha {
		goto gN
	}
	Hc = m.Env.PyDict_SetItem(m, d, lH, b4)
	a = m.M
	lI = Hc
gO:
	lJ = 0
	if lJ <= lI {
		goto gP
	}
	v = 100
	w = b4
	x = lJ
	y = d
	goto d
gN:
	Hd = m.Env.PyObject_SetItem(m, d, lH, b4)
	a = m.M
	lI = Hd
	goto gO
gP:
	lK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lK {
		goto ay
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lL
	if lL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ay:
	hA = 0
	et = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[57])))
	Hf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[33])))
	Hg = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[58])))
	am = Fn1367(m, et+671152, hA, He, hA, Hf, Hg, Hh)
	a = m.M
	if am == 0 {
		s = 103
		t = hA
		u = d
		goto e
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gp = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[59])))
	lM = m.Env.PyObject_CallObject(m, Hk, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+56)) = lM
	if lM == gp {
		Df = gp
		goto ab
	}
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[26])))
	aL = Fn1361(m, Hm)
	a = m.M
	if aL == 0 {
		De = 0
		goto ac
	}
	Hn = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[34])))
	Ho = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(Ho)+72))
	if lO == 0 {
		goto gQ
	}
	Hp = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, aL, lN)
	a = m.M
	hB = Hp
gR:
	if hB != 0 {
		goto gS
	}
	De = aL
	goto ac
gQ:
	Hq = m.Env.PyObject_GetAttr(m, aL, lN)
	a = m.M
	hB = Hq
	goto gR
gS:
	lP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lP {
		goto az
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lQ
	if lQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	Hr = *(*int32)(unsafe.Add(a, uint32(am)+56))
	*(*int32)(unsafe.Add(a, uint32(Hr)+8)) = hB
	Hs = m.G2
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = Hs + 658
	Ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hu = m.G9
	Hv = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[60])))
	if Ht != Hu {
		goto gT
	}
	Hw = m.Env.PyDict_SetItem(m, d, lR, am)
	a = m.M
	lS = Hw
gU:
	lT = 0
	if lS < lT {
		Df = lT
		goto ab
	}
	lU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lU {
		goto aA
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lV
	if lV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	hC = 0
	eu = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[61])))
	Hz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[33])))
	HA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	HB = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[62])))
	aq = Fn1367(m, eu+671168, hC, Hy, hC, Hz, HA, HB)
	a = m.M
	if aq != 0 {
		goto gV
	}
	s = 244
	t = hC
	u = d
	goto e
gT:
	Hx = m.Env.PyObject_SetItem(m, d, lR, am)
	a = m.M
	lS = Hx
	goto gU
gV:
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gq = 0
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[59])))
	lW = m.Env.PyObject_CallObject(m, HE, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = lW
	if lW == gq {
		iX = gq
		goto z
	}
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[39])))
	lX = Fn1361(m, HG)
	a = m.M
	if lX == 0 {
		iX = gq
		goto z
	}
	HH = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	*(*int32)(unsafe.Add(a, uint32(HH)+8)) = lX
	HI = m.G2
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = HI + 659
	HJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HK = m.G9
	HL = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[63])))
	if HJ != HK {
		goto gW
	}
	HM = m.Env.PyDict_SetItem(m, d, lY, aq)
	a = m.M
	lZ = HM
gX:
	l1 = 0
	if lZ < l1 {
		iX = l1
		goto z
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l2 {
		goto aB
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = l3
	if l3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	gr = 0
	l4 = 267
	ev = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[64])))
	HP = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[33])))
	HQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	HR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[65])))
	dn = Fn1367(m, ev+671184, gr, HO, gr, HP, HQ, HR)
	a = m.M
	if dn == gr {
		A = l4
		B = gr
		C = d
		goto f
	}
	HS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dn
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[66])))
	b5 = Fn1366(m, HU, c+68, -2147483647)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < l6 {
		goto aC
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = l7
	if l7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aC:
	if b5 == 0 {
		iV = l4
		iW = l5
		goto A
	}
	HV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HW = m.G9
	HX = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[67])))
	if HV != HW {
		goto gY
	}
	HY = m.Env.PyDict_SetItem(m, d, l8, b5)
	a = m.M
	l9 = HY
gZ:
	ma = 0
	if ma <= l9 {
		goto g0
	}
	v = 267
	w = b5
	x = ma
	y = d
	goto d
gW:
	HN = m.Env.PyObject_SetItem(m, d, lY, aq)
	a = m.M
	lZ = HN
	goto gX
gY:
	HZ = m.Env.PyObject_SetItem(m, d, l8, b5)
	a = m.M
	l9 = HZ
	goto gZ
g0:
	mb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mb {
		goto aD
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = mc
	if mc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aD:
	gs = 0
	md = 278
	ew = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[68])))
	H1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[33])))
	H2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[69])))
	do = Fn1367(m, ew+671200, gs, H0, gs, H1, H2, H3)
	a = m.M
	if do == gs {
		A = md
		B = gs
		C = d
		goto f
	}
	H4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = do
	me = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = me
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[66])))
	b6 = Fn1366(m, H6, c+68, -2147483647)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mf {
		goto aE
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mg
	if mg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aE:
	if b6 == 0 {
		iV = md
		iW = me
		goto A
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H8 = m.G9
	H9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[70])))
	if H7 != H8 {
		goto g1
	}
	Ia = m.Env.PyDict_SetItem(m, d, mh, b6)
	a = m.M
	mi = Ia
g2:
	mj = 0
	if mj <= mi {
		goto g3
	}
	v = 278
	w = b6
	x = mj
	y = d
	goto d
g1:
	Ib = m.Env.PyObject_SetItem(m, d, mh, b6)
	a = m.M
	mi = Ib
	goto g2
g3:
	mk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mk {
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ml
	if ml != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aF:
	gt = 0
	mm = 296
	ex = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[71])))
	Id = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	Ie = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[72])))
	dp = Fn1367(m, ex+671216, gt, Ic, gt, Id, Ie, If)
	a = m.M
	if dp == gt {
		A = mm
		B = gt
		C = d
		goto f
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dp
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mn
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[66])))
	b7 = Fn1366(m, Ii, c+68, -2147483647)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mo {
		goto aG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mp
	if mp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aG:
	if b7 == 0 {
		iV = mm
		iW = mn
		goto A
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ik = m.G9
	Il = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[73])))
	if Ij != Ik {
		goto g4
	}
	Im = m.Env.PyDict_SetItem(m, d, mq, b7)
	a = m.M
	mr = Im
g5:
	ms = 0
	if ms <= mr {
		goto g6
	}
	v = 296
	w = b7
	x = ms
	y = d
	goto d
g4:
	In = m.Env.PyObject_SetItem(m, d, mq, b7)
	a = m.M
	mr = In
	goto g5
g6:
	mt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mt {
		goto aH
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mu
	if mu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	hD = 0
	ey = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[74])))
	Ip = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[33])))
	Iq = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	aM = Fn1367(m, ey+671232, hD, Io, hD, Ip, Iq, Ir)
	a = m.M
	if aM == 0 {
		s = 307
		t = hD
		u = d
		goto e
	}
	Is = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	It = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Iu = m.G9
	Iv = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[76])))
	if It != Iu {
		goto g7
	}
	Iw = m.Env.PyDict_SetItem(m, d, mv, aM)
	a = m.M
	mw = Iw
g8:
	mx = 0
	if mx <= mw {
		goto g9
	}
	v = 307
	w = aM
	x = mx
	y = d
	goto d
g7:
	Ix = m.Env.PyObject_SetItem(m, d, mv, aM)
	a = m.M
	mw = Ix
	goto g8
g9:
	my = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < my {
		goto aI
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mz
	if mz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	hE = 0
	ez = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[77])))
	Iz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[33])))
	IA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[78])))
	aN = Fn1367(m, ez+671248, hE, Iy, hE, Iz, IA, IB)
	a = m.M
	if aN == 0 {
		s = 331
		t = hE
		u = d
		goto e
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	ID = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IE = m.G9
	IF = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[79])))
	if ID != IE {
		goto ha
	}
	IG = m.Env.PyDict_SetItem(m, d, mA, aN)
	a = m.M
	mB = IG
hb:
	mC = 0
	if mC <= mB {
		goto hc
	}
	v = 331
	w = aN
	x = mC
	y = d
	goto d
ha:
	IH = m.Env.PyObject_SetItem(m, d, mA, aN)
	a = m.M
	mB = IH
	goto hb
hc:
	mD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mD {
		goto aJ
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mE
	if mE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aJ:
	hF = 0
	eA = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[80])))
	IJ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[33])))
	IK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	IL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[81])))
	aO = Fn1367(m, eA+671264, hF, II, hF, IJ, IK, IL)
	a = m.M
	if aO == 0 {
		s = 345
		t = hF
		u = d
		goto e
	}
	IM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	IN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IO = m.G9
	IP = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[82])))
	if IN != IO {
		goto hd
	}
	IQ = m.Env.PyDict_SetItem(m, d, mF, aO)
	a = m.M
	mG = IQ
he:
	mH = 0
	if mH <= mG {
		goto hf
	}
	v = 345
	w = aO
	x = mH
	y = d
	goto d
hd:
	IR = m.Env.PyObject_SetItem(m, d, mF, aO)
	a = m.M
	mG = IR
	goto he
hf:
	mI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mI {
		goto aK
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mJ
	if mJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	hG = 0
	eB = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	IT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[33])))
	IU = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	IV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[84])))
	aP = Fn1367(m, eB+671280, hG, IS, hG, IT, IU, IV)
	a = m.M
	if aP == 0 {
		s = 348
		t = hG
		u = d
		goto e
	}
	IW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	IX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IY = m.G9
	IZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[85])))
	if IX != IY {
		goto hg
	}
	I0 = m.Env.PyDict_SetItem(m, d, mK, aP)
	a = m.M
	mL = I0
hh:
	mM = 0
	if mM <= mL {
		goto hi
	}
	v = 348
	w = aP
	x = mM
	y = d
	goto d
hg:
	I1 = m.Env.PyObject_SetItem(m, d, mK, aP)
	a = m.M
	mL = I1
	goto hh
hi:
	mN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mN {
		goto aL
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mO
	if mO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	hH = 0
	eC = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[86])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[33])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	I5 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[87])))
	aQ = Fn1367(m, eC+671296, hH, I2, hH, I3, I4, I5)
	a = m.M
	if aQ == 0 {
		s = 351
		t = hH
		u = d
		goto e
	}
	I6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I8 = m.G9
	I9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[88])))
	if I7 != I8 {
		goto hj
	}
	Ja = m.Env.PyDict_SetItem(m, d, mP, aQ)
	a = m.M
	mQ = Ja
hk:
	mR = 0
	if mR <= mQ {
		goto hl
	}
	v = 351
	w = aQ
	x = mR
	y = d
	goto d
hj:
	Jb = m.Env.PyObject_SetItem(m, d, mP, aQ)
	a = m.M
	mQ = Jb
	goto hk
hl:
	mS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mS {
		goto aM
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mT
	if mT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aM:
	mU = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[4])))
	Jd = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[44])))
	Je = m.G8
	b8 = Fn1365(m, Je, Jd, Jc, d)
	a = m.M
	if b8 == 0 {
		s = 54
		t = 0
		u = d
		goto e
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	mV = 0
	mW = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	Jh = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[44])))
	Ji = m.Env.PyDict_SetItem(m, Jg, Jh, b8)
	a = m.M
	if !(mV <= Ji) {
		v = 54
		w = b8
		x = mV
		y = d
		goto d
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mX {
		goto aN
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mY
	if mY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aN:
	mZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mZ {
		goto aO
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m0
	if m0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	m1 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[89])))
	Jk = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[4])))
	dq = m.Env.X_PyTemplate_Build(m, Jj, Jk)
	a = m.M
	if dq == 0 {
		e = 1
		f = 362
		goto a
	}
	m2 = 0
	m3 = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	Jm = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[90])))
	Jn = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	Jo = m.Env.PyDict_SetItem(m, Jl, Jm, Jn)
	a = m.M
	if !(m2 <= Jo) {
		s = 362
		t = m2
		u = dq
		goto e
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m4 {
		goto aP
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m5
	if m5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	hI = 0
	hJ = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[4])))
	m6 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[91])))
	Jq = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[33])))
	b = Fn1364(m, hI, Jp, m6, m6, Jq, hI)
	a = m.M
	if b == 0 {
		e = 1
		f = 365
		goto a
	}
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[42])))
	b9 = Fn1361(m, Js)
	a = m.M
	if b9 == 0 {
		s = 368
		t = hI
		u = b
		goto e
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ju = m.G9
	Jv = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[46])))
	if Jt != Ju {
		goto hm
	}
	Jw = m.Env.PyDict_SetItem(m, b, m7, b9)
	a = m.M
	m8 = Jw
hn:
	m9 = 0
	if m9 <= m8 {
		goto ho
	}
	v = 368
	w = b9
	x = m9
	y = b
	goto d
hm:
	Jx = m.Env.PyObject_SetItem(m, b, m7, b9)
	a = m.M
	m8 = Jx
	goto hn
ho:
	na = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < na {
		goto aQ
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nb
	if nb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		s = 370
		t = 0
		u = b
		goto e
	}
	nc = 0
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[92])))
	JA = m.G5
	JB = m.Env.PyDict_SetItem(m, aR, Jz, JA)
	a = m.M
	if JB < nc {
		Dd = nc
		goto ad
	}
	gu = 0
	eD = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[93])))
	JD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[33])))
	JE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	JF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[94])))
	as = Fn1367(m, eD+671312, gu, JC, gu, JD, JE, JF)
	a = m.M
	if as == gu {
		Dd = gu
		goto ad
	}
	JG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	JH = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = hK
	nd = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nd {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = nd + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
	if eE == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	JI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JJ = m.G9
	JK = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[53])))
	if JI != JJ {
		goto hq
	}
	JL = m.Env.PyDict_SetItem(m, b, ne, as)
	a = m.M
	nf = JL
hr:
	ng = 0
	if ng <= nf {
		goto hs
	}
	Dn = 370
	Do = ng
	Dp = as
	Dq = b
	goto Z
hq:
	JM = m.Env.PyObject_SetItem(m, b, ne, as)
	a = m.M
	nf = JM
	goto hr
hs:
	nh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nh {
		goto aR
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ni
	if ni != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	gv = 0
	nj = 397
	eF = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[96])))
	JO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[33])))
	JP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	JQ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[97])))
	aS = Fn1367(m, eF+671328, gv, JN, gv, JO, JP, JQ)
	a = m.M
	if aS == gv {
		A = nj
		B = gv
		C = b
		goto f
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JT = m.G9
	JU = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[98])))
	if JS != JT {
		goto ht
	}
	JV = m.Env.PyDict_SetItem(m, b, nk, aS)
	a = m.M
	nl = JV
hu:
	nm = 0
	if nm <= nl {
		goto hv
	}
	hL = 0
	l = nj
	n = hL
	o = nm
	p = hL
	q = aS
	k = b
	r = hL
	goto c
ht:
	JW = m.Env.PyObject_SetItem(m, b, nk, aS)
	a = m.M
	nl = JW
	goto hu
hv:
	nn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nn {
		goto aS
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = no
	if no != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	gw = 0
	np = 440
	eG = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[99])))
	JY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[33])))
	JZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	J0 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[100])))
	aT = Fn1367(m, eG+671344, gw, JX, gw, JY, JZ, J0)
	a = m.M
	if aT == gw {
		A = np
		B = gw
		C = b
		goto f
	}
	J1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J3 = m.G9
	J4 = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[101])))
	if J2 != J3 {
		goto hw
	}
	J5 = m.Env.PyDict_SetItem(m, b, nq, aT)
	a = m.M
	nr = J5
hx:
	ns = 0
	if ns <= nr {
		goto hy
	}
	hM = 0
	l = np
	n = hM
	o = ns
	p = hM
	q = aT
	k = b
	r = hM
	goto c
hw:
	J6 = m.Env.PyObject_SetItem(m, b, nq, aT)
	a = m.M
	nr = J6
	goto hx
hy:
	nt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nt {
		goto aT
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nu
	if nu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aT:
	gx = 0
	nv = 460
	eH = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[102])))
	J8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[33])))
	J9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	Ka = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[103])))
	aU = Fn1367(m, eH+671360, gx, J7, gx, J8, J9, Ka)
	a = m.M
	if aU == gx {
		A = nv
		B = gx
		C = b
		goto f
	}
	Kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kd = m.G9
	Ke = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[104])))
	if Kc != Kd {
		goto hz
	}
	Kf = m.Env.PyDict_SetItem(m, b, nw, aU)
	a = m.M
	nx = Kf
hA:
	ny = 0
	if ny <= nx {
		goto hB
	}
	hN = 0
	l = nv
	n = hN
	o = ny
	p = hN
	q = aU
	k = b
	r = hN
	goto c
hz:
	Kg = m.Env.PyObject_SetItem(m, b, nw, aU)
	a = m.M
	nx = Kg
	goto hA
hB:
	nz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nz {
		goto aU
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nA
	if nA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aU:
	gy = 0
	nB = 466
	eI = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[105])))
	Ki = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[33])))
	Kj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	Kk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[106])))
	ax = Fn1367(m, eI+671376, gy, Kh, gy, Ki, Kj, Kk)
	a = m.M
	if ax == gy {
		A = nB
		B = gy
		C = b
		goto f
	}
	Kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	Km = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(ax)+64)) = hO
	nC = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < nC {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = nC + 1
hC:
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ko = m.G9
	Kp = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[108])))
	if Kn != Ko {
		goto hD
	}
	Kq = m.Env.PyDict_SetItem(m, b, nD, ax)
	a = m.M
	nE = Kq
hE:
	nF = 0
	if nF <= nE {
		goto hF
	}
	hP = 0
	l = nB
	n = hP
	o = nF
	p = hP
	q = ax
	k = b
	r = hP
	goto c
hD:
	Kr = m.Env.PyObject_SetItem(m, b, nD, ax)
	a = m.M
	nE = Kr
	goto hE
hF:
	nG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < nG {
		goto aV
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nH
	if nH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	gz = 0
	nI = 485
	eJ = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[109])))
	Kt = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	Ku = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	Kv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	aV = Fn1367(m, eJ+671392, gz, Ks, gz, Kt, Ku, Kv)
	a = m.M
	if aV == gz {
		A = nI
		B = gz
		C = b
		goto f
	}
	Kw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ky = m.G9
	Kz = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[79])))
	if Kx != Ky {
		goto hG
	}
	KA = m.Env.PyDict_SetItem(m, b, nJ, aV)
	a = m.M
	nK = KA
hH:
	nL = 0
	if nL <= nK {
		goto hI
	}
	hQ = 0
	l = nI
	n = hQ
	o = nL
	p = hQ
	q = aV
	k = b
	r = hQ
	goto c
hG:
	KB = m.Env.PyObject_SetItem(m, b, nJ, aV)
	a = m.M
	nK = KB
	goto hH
hI:
	nM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nM {
		goto aW
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nN
	if nN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aW:
	gA = 0
	nO = 488
	eK = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[111])))
	KD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[33])))
	KE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	KF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[112])))
	aW = Fn1367(m, eK+671408, gA, KC, gA, KD, KE, KF)
	a = m.M
	if aW == gA {
		A = nO
		B = gA
		C = b
		goto f
	}
	KG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KI = m.G9
	KJ = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[113])))
	if KH != KI {
		goto hJ
	}
	KK = m.Env.PyDict_SetItem(m, b, nP, aW)
	a = m.M
	nQ = KK
hK:
	nR = 0
	if nR <= nQ {
		goto hL
	}
	hR = 0
	l = nO
	n = hR
	o = nR
	p = hR
	q = aW
	k = b
	r = hR
	goto c
hJ:
	KL = m.Env.PyObject_SetItem(m, b, nP, aW)
	a = m.M
	nQ = KL
	goto hK
hL:
	nS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nS {
		goto aX
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nT
	if nT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	gB = 0
	nU = 507
	eL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[114])))
	KN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[33])))
	KO = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	KP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[115])))
	aX = Fn1367(m, eL+671424, gB, KM, gB, KN, KO, KP)
	a = m.M
	if aX == gB {
		A = nU
		B = gB
		C = b
		goto f
	}
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KS = m.G9
	KT = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[116])))
	if KR != KS {
		goto hM
	}
	KU = m.Env.PyDict_SetItem(m, b, nV, aX)
	a = m.M
	nW = KU
hN:
	nX = 0
	if nX <= nW {
		goto hO
	}
	hS = 0
	l = nU
	n = hS
	o = nX
	p = hS
	q = aX
	k = b
	r = hS
	goto c
hM:
	KV = m.Env.PyObject_SetItem(m, b, nV, aX)
	a = m.M
	nW = KV
	goto hN
hO:
	nY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nY {
		goto aY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nZ
	if nZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aY:
	gC = 0
	n0 = 510
	eM = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[117])))
	KX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[33])))
	KY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	KZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[118])))
	aY = Fn1367(m, eM+671440, gC, KW, gC, KX, KY, KZ)
	a = m.M
	if aY == gC {
		A = n0
		B = gC
		C = b
		goto f
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K2 = m.G9
	K3 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[119])))
	if K1 != K2 {
		goto hP
	}
	K4 = m.Env.PyDict_SetItem(m, b, n1, aY)
	a = m.M
	n2 = K4
hQ:
	n3 = 0
	if n3 <= n2 {
		goto hR
	}
	hT = 0
	l = n0
	n = hT
	o = n3
	p = hT
	q = aY
	k = b
	r = hT
	goto c
hP:
	K5 = m.Env.PyObject_SetItem(m, b, n1, aY)
	a = m.M
	n2 = K5
	goto hQ
hR:
	n4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < n4 {
		goto aZ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = n5
	if n5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	gD = 0
	n6 = 526
	eN = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[120])))
	K7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	K8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	K9 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[121])))
	aZ = Fn1367(m, eN+671456, gD, K6, gD, K7, K8, K9)
	a = m.M
	if aZ == gD {
		A = n6
		B = gD
		C = b
		goto f
	}
	La = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lc = m.G9
	Ld = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[122])))
	if Lb != Lc {
		goto hS
	}
	Le = m.Env.PyDict_SetItem(m, b, n7, aZ)
	a = m.M
	n8 = Le
hT:
	n9 = 0
	if n9 <= n8 {
		goto hU
	}
	hU = 0
	l = n6
	n = hU
	o = n9
	p = hU
	q = aZ
	k = b
	r = hU
	goto c
hS:
	Lf = m.Env.PyObject_SetItem(m, b, n7, aZ)
	a = m.M
	n8 = Lf
	goto hT
hU:
	oa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < oa {
		goto a0
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ob
	if ob != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a0:
	gE = 0
	oc = 529
	eO = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	Lh = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[33])))
	Li = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	Lj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124])))
	a0 = Fn1367(m, eO+671472, gE, Lg, gE, Lh, Li, Lj)
	a = m.M
	if a0 == gE {
		A = oc
		B = gE
		C = b
		goto f
	}
	Lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lm = m.G9
	Ln = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[88])))
	if Ll != Lm {
		goto hV
	}
	Lo = m.Env.PyDict_SetItem(m, b, od, a0)
	a = m.M
	oe = Lo
hW:
	of = 0
	if of <= oe {
		goto hX
	}
	hV = 0
	l = oc
	n = hV
	o = of
	p = hV
	q = a0
	k = b
	r = hV
	goto c
hV:
	Lp = m.Env.PyObject_SetItem(m, b, od, a0)
	a = m.M
	oe = Lp
	goto hW
hX:
	og = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < og {
		goto a1
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = oh
	if oh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a1:
	gF = 0
	oi = 534
	eP = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[125])))
	Lr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
	Ls = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Lt = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[126])))
	a1 = Fn1367(m, eP+671488, gF, Lq, gF, Lr, Ls, Lt)
	a = m.M
	if a1 == gF {
		A = oi
		B = gF
		C = b
		goto f
	}
	Lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lw = m.G9
	Lx = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[127])))
	if Lv != Lw {
		goto hY
	}
	Ly = m.Env.PyDict_SetItem(m, b, oj, a1)
	a = m.M
	ok = Ly
hZ:
	ol = 0
	if ol <= ok {
		goto h0
	}
	hW = 0
	l = oi
	n = hW
	o = ol
	p = hW
	q = a1
	k = b
	r = hW
	goto c
hY:
	Lz = m.Env.PyObject_SetItem(m, b, oj, a1)
	a = m.M
	ok = Lz
	goto hZ
h0:
	om = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < om {
		goto a2
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = on
	if on != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a2:
	hX = 537
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		ap = hX
		goto k
	}
	oo = 0
	op = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[128])))
	LB = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[129])))
	LC = m.Env.PyDict_SetItem(m, ay, LA, LB)
	a = m.M
	if oo <= LC {
		goto h1
	}
	hY = 0
	l = hX
	n = hY
	o = oo
	p = hY
	q = ay
	k = b
	r = hY
	goto c
a3:
	gZ = 0
	l = h2
	n = gZ
	o = gZ
	p = gZ
	q = gZ
	k = b
	r = cb
	goto c
a4:
	Db = 0
	l = o7
	n = Da
	o = o6
	p = Db
	q = dt
	k = b
	r = Db
	goto c
a5:
	Da = 0
	goto a4
a6:
	s = 549
	t = 0
	u = b
	goto e
a7:
	gY = 0
	l = h5
	n = gY
	o = gY
	p = gY
	q = gY
	k = b
	r = cf
	goto c
a8:
	C9 = 0
	l = pZ
	n = C8
	o = pY
	p = C9
	q = dx
	k = b
	r = C9
	goto c
a9:
	C8 = 0
	goto a8
ba:
	s = 552
	t = 0
	u = b
	goto e
bb:
	gX = 0
	l = h8
	n = gX
	o = gX
	p = gX
	q = gX
	k = b
	r = cj
	goto c
bc:
	C7 = 0
	l = qR
	n = C6
	o = qQ
	p = C7
	q = dB
	k = b
	r = C7
	goto c
bd:
	C6 = 0
	goto bc
be:
	s = 555
	t = 0
	u = b
	goto e
bf:
	gW = 0
	l = ib
	n = gW
	o = gW
	p = gW
	q = gW
	k = b
	r = cn
	goto c
bg:
	C5 = 0
	l = rJ
	n = C4
	o = rI
	p = C5
	q = dF
	k = b
	r = C5
	goto c
bh:
	C4 = 0
	goto bg
bi:
	s = 558
	t = 0
	u = b
	goto e
k:
	s = ap
	t = 0
	u = b
	goto e
h1:
	hZ = 0
	eQ = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[130])))
	LE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[33])))
	LF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	LG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[131])))
	az = Fn1367(m, eQ+671504, hZ, LD, hZ, LE, LF, LG)
	a = m.M
	if az == 0 {
		h0 = 0
		l = hX
		n = h0
		o = hZ
		p = h0
		q = ay
		k = b
		r = h0
		goto c
	}
	LH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	eR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eR + 1
	if eR == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	LI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LJ = m.G9
	LK = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[132])))
	if LI != LJ {
		goto h2
	}
	LL = m.Env.PyDict_SetItem(m, b, oq, az)
	a = m.M
	or = LL
h3:
	os = 0
	if os <= or {
		goto h4
	}
	v = 537
	w = az
	x = os
	y = b
	goto d
h2:
	LM = m.Env.PyObject_SetItem(m, b, oq, az)
	a = m.M
	or = LM
	goto h3
h4:
	ot = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ot {
		goto bj
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ou
	if ou != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bj:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[132])))
	ov = m.Env.PyObject_GetItem(m, b, LO)
	a = m.M
	if ov != 0 {
		a2 = ov
		goto h5
	}
	LP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[132])))
	ow = Fn1361(m, LQ)
	a = m.M
	if ow == 0 {
		goto ae
	}
	a2 = ow
h5:
	h1 = 546
	gG = 0
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[20])))
	a3 = Fn1361(m, LS)
	a = m.M
	if a3 == gG {
		g = h1
		h = a2
		i = gG
		j = b
		goto b
	}
	LT = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[133])))
	LU = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(LU)+72))
	if oy == 0 {
		goto h6
	}
	LV = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, a3, ox)
	a = m.M
	dr = LV
h7:
	if dr != 0 {
		goto h8
	}
	oz = 0
	G = h1
	F = a2
	H = gG
	I = a3
	J = oz
	K = b
	L = oz
	goto h
h6:
	LW = m.Env.PyObject_GetAttr(m, a3, ox)
	a = m.M
	dr = LW
	goto h7
h8:
	oA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oA {
		goto bk
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oB
	if oB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eS = Fn1366(m, dr, c+68, -2147483648)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oC {
		goto bl
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oD
	if oD != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bl:
	if eS == 0 {
		g = h1
		h = a2
		i = gG
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eS
	ca = Fn1366(m, a2, c+68, -2147483647)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oE {
		goto bm
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oF
	if oF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bm:
	oG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oG {
		goto bn
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oH
	if oH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bn:
	if ca == 0 {
		goto ae
	}
	LX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LY = m.G9
	LZ = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[134])))
	if LX != LY {
		goto h9
	}
	L0 = m.Env.PyDict_SetItem(m, b, oI, ca)
	a = m.M
	oJ = L0
ia:
	oK = 0
	if oK <= oJ {
		goto ib
	}
	v = 546
	w = ca
	x = oK
	y = b
	goto d
h9:
	L3 = m.Env.PyObject_SetItem(m, b, oI, ca)
	a = m.M
	oJ = L3
	goto ia
ib:
	oL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < oL {
		goto bo
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oM
	if oM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bo:
	L5 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[132])))
	oN = m.Env.PyObject_GetItem(m, b, L7)
	a = m.M
	if oN != 0 {
		cb = oN
		goto bp
	}
	Ma = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[132])))
	oO = Fn1361(m, Mb)
	a = m.M
	if oO != 0 {
		cb = oO
		goto bp
	}
	s = 547
	t = 0
	u = b
	goto e
bp:
	h2 = 547
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[20])))
	a4 = Fn1361(m, Md)
	a = m.M
	if a4 == 0 {
		goto a3
	}
	Me = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[135])))
	Mf = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(Mf)+72))
	if oQ == 0 {
		goto ic
	}
	Mg = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, a4, oP)
	a = m.M
	ds = Mg
id:
	if ds != 0 {
		goto ie
	}
	h3 = 0
	l = h2
	n = h3
	o = a4
	p = h3
	q = h3
	k = b
	r = cb
	goto c
ic:
	Mh = m.Env.PyObject_GetAttr(m, a4, oP)
	a = m.M
	ds = Mh
	goto id
ie:
	oR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oR {
		goto bq
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oS
	if oS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eT = Fn1366(m, ds, c+68, -2147483648)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oT {
		goto br
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oU
	if oU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
br:
	if eT == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eT
	cc = Fn1366(m, cb, c+68, -2147483647)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oV {
		goto bs
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oW
	if oW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bs:
	oX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < oX {
		goto bt
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = oY
	if oY != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bt:
	if cc == 0 {
		ap = h2
		goto k
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mj = m.G9
	Mk = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[136])))
	if Mi != Mj {
		goto ig
	}
	Ml = m.Env.PyDict_SetItem(m, b, oZ, cc)
	a = m.M
	o0 = Ml
ih:
	o1 = 0
	if o1 <= o0 {
		goto ii
	}
	v = 547
	w = cc
	x = o1
	y = b
	goto d
ig:
	Mm = m.Env.PyObject_SetItem(m, b, oZ, cc)
	a = m.M
	o0 = Mm
	goto ih
ii:
	o2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < o2 {
		goto bu
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = o3
	if o3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bu:
	Mn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[132])))
	o4 = m.Env.PyObject_GetItem(m, b, Mo)
	a = m.M
	if o4 != 0 {
		dt = o4
		goto bv
	}
	Mp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[132])))
	o5 = Fn1361(m, Mq)
	a = m.M
	if o5 != 0 {
		dt = o5
		goto bv
	}
	s = 548
	t = 0
	u = b
	goto e
bv:
	o6 = 0
	o7 = 548
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[20])))
	a5 = Fn1361(m, Ms)
	a = m.M
	if a5 == o6 {
		goto a5
	}
	Mt = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[137])))
	Mu = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if o9 == 0 {
		goto ij
	}
	Mv = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, a5, o8)
	a = m.M
	du = Mv
ik:
	if du != 0 {
		goto il
	}
	Da = a5
	goto a4
ij:
	Mw = m.Env.PyObject_GetAttr(m, a5, o8)
	a = m.M
	du = Mw
	goto ik
il:
	pa = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pa {
		goto bw
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pb
	if pb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bw:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eU = Fn1366(m, du, c+68, -2147483648)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pc {
		goto bx
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pd
	if pd != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bx:
	if eU == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU
	cd = Fn1366(m, dt, c+68, -2147483647)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < pe {
		goto by
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = pf
	if pf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
by:
	pg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pg {
		goto bz
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ph
	if ph != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bz:
	if cd == 0 {
		ap = o7
		goto k
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	My = m.G9
	Mz = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[138])))
	if Mx != My {
		goto im
	}
	MA = m.Env.PyDict_SetItem(m, b, pi, cd)
	a = m.M
	pj = MA
in:
	pk = 0
	if pk <= pj {
		goto io
	}
	v = 548
	w = cd
	x = pk
	y = b
	goto d
im:
	MB = m.Env.PyObject_SetItem(m, b, pi, cd)
	a = m.M
	pj = MB
	goto in
io:
	pl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < pl {
		goto bA
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = pm
	if pm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bA:
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[132])))
	pn = m.Env.PyObject_GetItem(m, b, MD)
	a = m.M
	if pn != 0 {
		a6 = pn
		goto ip
	}
	ME = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[132])))
	po = Fn1361(m, MF)
	a = m.M
	if po == 0 {
		goto a6
	}
	a6 = po
ip:
	h4 = 549
	gH = 0
	MG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[20])))
	a7 = Fn1361(m, MH)
	a = m.M
	if a7 == gH {
		g = h4
		h = a6
		i = gH
		j = b
		goto b
	}
	MI = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[139])))
	MJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(MJ)+72))
	if pq == 0 {
		goto iq
	}
	MK = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, a7, pp)
	a = m.M
	dv = MK
ir:
	if dv != 0 {
		goto is
	}
	pr = 0
	G = h4
	F = a6
	H = gH
	I = a7
	J = pr
	K = b
	L = pr
	goto h
iq:
	ML = m.Env.PyObject_GetAttr(m, a7, pp)
	a = m.M
	dv = ML
	goto ir
is:
	ps = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ps {
		goto bB
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pt
	if pt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bB:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eV = Fn1366(m, dv, c+68, -2147483648)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto bC
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bC:
	if eV == 0 {
		g = h4
		h = a6
		i = gH
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eV
	ce = Fn1366(m, a6, c+68, -2147483647)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pw {
		goto bD
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = px
	if px != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bD:
	py = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < py {
		goto bE
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pz
	if pz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bE:
	if ce == 0 {
		goto a6
	}
	MM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MN = m.G9
	MO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[140])))
	if MM != MN {
		goto it
	}
	MP = m.Env.PyDict_SetItem(m, b, pA, ce)
	a = m.M
	pB = MP
iu:
	pC = 0
	if pC <= pB {
		goto iv
	}
	v = 549
	w = ce
	x = pC
	y = b
	goto d
it:
	MQ = m.Env.PyObject_SetItem(m, b, pA, ce)
	a = m.M
	pB = MQ
	goto iu
iv:
	pD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < pD {
		goto bF
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = pE
	if pE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bF:
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[132])))
	pF = m.Env.PyObject_GetItem(m, b, MS)
	a = m.M
	if pF != 0 {
		cf = pF
		goto bG
	}
	MT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	MU = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[132])))
	pG = Fn1361(m, MU)
	a = m.M
	if pG != 0 {
		cf = pG
		goto bG
	}
	s = 550
	t = 0
	u = b
	goto e
bG:
	h5 = 550
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[20])))
	a8 = Fn1361(m, MW)
	a = m.M
	if a8 == 0 {
		goto a7
	}
	MX = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[141])))
	MY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(MY)+72))
	if pI == 0 {
		goto iw
	}
	MZ = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, a8, pH)
	a = m.M
	dw = MZ
ix:
	if dw != 0 {
		goto iy
	}
	h6 = 0
	l = h5
	n = h6
	o = a8
	p = h6
	q = h6
	k = b
	r = cf
	goto c
iw:
	M0 = m.Env.PyObject_GetAttr(m, a8, pH)
	a = m.M
	dw = M0
	goto ix
iy:
	pJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pJ {
		goto bH
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pK
	if pK != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bH:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eW = Fn1366(m, dw, c+68, -2147483648)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pL {
		goto bI
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pM
	if pM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bI:
	if eW == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eW
	cg = Fn1366(m, cf, c+68, -2147483647)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < pN {
		goto bJ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = pO
	if pO != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bJ:
	pP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < pP {
		goto bK
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = pQ
	if pQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bK:
	if cg == 0 {
		ap = h5
		goto k
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	M2 = m.G9
	M3 = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[142])))
	if M1 != M2 {
		goto iz
	}
	M4 = m.Env.PyDict_SetItem(m, b, pR, cg)
	a = m.M
	pS = M4
iA:
	pT = 0
	if pT <= pS {
		goto iB
	}
	v = 550
	w = cg
	x = pT
	y = b
	goto d
iz:
	M5 = m.Env.PyObject_SetItem(m, b, pR, cg)
	a = m.M
	pS = M5
	goto iA
iB:
	pU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pU {
		goto bL
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pV
	if pV != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bL:
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[132])))
	pW = m.Env.PyObject_GetItem(m, b, M7)
	a = m.M
	if pW != 0 {
		dx = pW
		goto bM
	}
	M8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[132])))
	pX = Fn1361(m, M9)
	a = m.M
	if pX != 0 {
		dx = pX
		goto bM
	}
	s = 551
	t = 0
	u = b
	goto e
bM:
	pY = 0
	pZ = 551
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[20])))
	a9 = Fn1361(m, Nb)
	a = m.M
	if a9 == pY {
		goto a9
	}
	Nc = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[143])))
	Nd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(Nd)+72))
	if p1 == 0 {
		goto iC
	}
	Ne = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, a9, p0)
	a = m.M
	dy = Ne
iD:
	if dy != 0 {
		goto iE
	}
	C8 = a9
	goto a8
iC:
	Nf = m.Env.PyObject_GetAttr(m, a9, p0)
	a = m.M
	dy = Nf
	goto iD
iE:
	p2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < p2 {
		goto bN
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = p3
	if p3 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bN:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eX = Fn1366(m, dy, c+68, -2147483648)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < p4 {
		goto bO
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = p5
	if p5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bO:
	if eX == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eX
	ch = Fn1366(m, dx, c+68, -2147483647)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < p6 {
		goto bP
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = p7
	if p7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bP:
	p8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < p8 {
		goto bQ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = p9
	if p9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bQ:
	if ch == 0 {
		ap = pZ
		goto k
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nh = m.G9
	Ni = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[144])))
	if Ng != Nh {
		goto iF
	}
	Nj = m.Env.PyDict_SetItem(m, b, qa, ch)
	a = m.M
	qb = Nj
iG:
	qc = 0
	if qc <= qb {
		goto iH
	}
	v = 551
	w = ch
	x = qc
	y = b
	goto d
iF:
	Nk = m.Env.PyObject_SetItem(m, b, qa, ch)
	a = m.M
	qb = Nk
	goto iG
iH:
	qd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qd {
		goto bR
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qe
	if qe != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bR:
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[132])))
	qf = m.Env.PyObject_GetItem(m, b, Nm)
	a = m.M
	if qf != 0 {
		ba = qf
		goto iI
	}
	Nn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[132])))
	qg = Fn1361(m, No)
	a = m.M
	if qg == 0 {
		goto ba
	}
	ba = qg
iI:
	h7 = 552
	gI = 0
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[20])))
	bb = Fn1361(m, Nq)
	a = m.M
	if bb == gI {
		g = h7
		h = ba
		i = gI
		j = b
		goto b
	}
	Nr = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[145])))
	Ns = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(Ns)+72))
	if qi == 0 {
		goto iJ
	}
	Nt = m.T0[qi].(func(*base.Module, int32, int32) int32)(m, bb, qh)
	a = m.M
	dz = Nt
iK:
	if dz != 0 {
		goto iL
	}
	qj = 0
	G = h7
	F = ba
	H = gI
	I = bb
	J = qj
	K = b
	L = qj
	goto h
iJ:
	Nu = m.Env.PyObject_GetAttr(m, bb, qh)
	a = m.M
	dz = Nu
	goto iK
iL:
	qk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qk {
		goto bS
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ql
	if ql != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bS:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eY = Fn1366(m, dz, c+68, -2147483648)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qm {
		goto bT
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qn
	if qn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bT:
	if eY == 0 {
		g = h7
		h = ba
		i = gI
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eY
	ci = Fn1366(m, ba, c+68, -2147483647)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < qo {
		goto bU
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = qp
	if qp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bU:
	qq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qq {
		goto bV
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qr
	if qr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bV:
	if ci == 0 {
		goto ba
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nw = m.G9
	Nx = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[146])))
	if Nv != Nw {
		goto iM
	}
	Ny = m.Env.PyDict_SetItem(m, b, qs, ci)
	a = m.M
	qt = Ny
iN:
	qu = 0
	if qu <= qt {
		goto iO
	}
	v = 552
	w = ci
	x = qu
	y = b
	goto d
iM:
	Nz = m.Env.PyObject_SetItem(m, b, qs, ci)
	a = m.M
	qt = Nz
	goto iN
iO:
	qv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < qv {
		goto bW
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = qw
	if qw != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bW:
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[132])))
	qx = m.Env.PyObject_GetItem(m, b, NB)
	a = m.M
	if qx != 0 {
		cj = qx
		goto bX
	}
	NC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[132])))
	qy = Fn1361(m, ND)
	a = m.M
	if qy != 0 {
		cj = qy
		goto bX
	}
	s = 553
	t = 0
	u = b
	goto e
bX:
	h8 = 553
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[20])))
	bc = Fn1361(m, NF)
	a = m.M
	if bc == 0 {
		goto bb
	}
	NG = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[147])))
	NH = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(NH)+72))
	if qA == 0 {
		goto iP
	}
	NI = m.T0[qA].(func(*base.Module, int32, int32) int32)(m, bc, qz)
	a = m.M
	dA = NI
iQ:
	if dA != 0 {
		goto iR
	}
	h9 = 0
	l = h8
	n = h9
	o = bc
	p = h9
	q = h9
	k = b
	r = cj
	goto c
iP:
	NJ = m.Env.PyObject_GetAttr(m, bc, qz)
	a = m.M
	dA = NJ
	goto iQ
iR:
	qB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < qB {
		goto bY
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = qC
	if qC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bY:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eZ = Fn1366(m, dA, c+68, -2147483648)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qD {
		goto bZ
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = qE
	if qE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bZ:
	if eZ == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eZ
	ck = Fn1366(m, cj, c+68, -2147483647)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < qF {
		goto b0
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = qG
	if qG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
b0:
	qH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < qH {
		goto b1
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = qI
	if qI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b1:
	if ck == 0 {
		ap = h8
		goto k
	}
	NK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	NL = m.G9
	NM = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[148])))
	if NK != NL {
		goto iS
	}
	NN = m.Env.PyDict_SetItem(m, b, qJ, ck)
	a = m.M
	qK = NN
iT:
	qL = 0
	if qL <= qK {
		goto iU
	}
	v = 553
	w = ck
	x = qL
	y = b
	goto d
iS:
	NO = m.Env.PyObject_SetItem(m, b, qJ, ck)
	a = m.M
	qK = NO
	goto iT
iU:
	qM = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < qM {
		goto b2
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = qN
	if qN != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b2:
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[132])))
	qO = m.Env.PyObject_GetItem(m, b, NQ)
	a = m.M
	if qO != 0 {
		dB = qO
		goto b3
	}
	NR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	NS = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[132])))
	qP = Fn1361(m, NS)
	a = m.M
	if qP != 0 {
		dB = qP
		goto b3
	}
	s = 554
	t = 0
	u = b
	goto e
b3:
	qQ = 0
	qR = 554
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[20])))
	bd = Fn1361(m, NU)
	a = m.M
	if bd == qQ {
		goto bd
	}
	NV = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[149])))
	NW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(NW)+72))
	if qT == 0 {
		goto iV
	}
	NX = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, bd, qS)
	a = m.M
	dC = NX
iW:
	if dC != 0 {
		goto iX
	}
	C6 = bd
	goto bc
iV:
	NY = m.Env.PyObject_GetAttr(m, bd, qS)
	a = m.M
	dC = NY
	goto iW
iX:
	qU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qU {
		goto b4
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qV
	if qV != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b4:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e0 = Fn1366(m, dC, c+68, -2147483648)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qW {
		goto b5
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = qX
	if qX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
b5:
	if e0 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e0
	cl = Fn1366(m, dB, c+68, -2147483647)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < qY {
		goto b6
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = qZ
	if qZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
b6:
	q0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < q0 {
		goto b7
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q1
	if q1 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
b7:
	if cl == 0 {
		ap = qR
		goto k
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N0 = m.G9
	N1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[82])))
	if NZ != N0 {
		goto iY
	}
	N2 = m.Env.PyDict_SetItem(m, b, q2, cl)
	a = m.M
	q3 = N2
iZ:
	q4 = 0
	if q4 <= q3 {
		goto i0
	}
	v = 554
	w = cl
	x = q4
	y = b
	goto d
iY:
	N3 = m.Env.PyObject_SetItem(m, b, q2, cl)
	a = m.M
	q3 = N3
	goto iZ
i0:
	q5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < q5 {
		goto b8
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = q6
	if q6 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
b8:
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[132])))
	q7 = m.Env.PyObject_GetItem(m, b, N5)
	a = m.M
	if q7 != 0 {
		be = q7
		goto i1
	}
	N6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[132])))
	q8 = Fn1361(m, N7)
	a = m.M
	if q8 == 0 {
		goto be
	}
	be = q8
i1:
	ia = 555
	gJ = 0
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[20])))
	bf = Fn1361(m, N9)
	a = m.M
	if bf == gJ {
		g = ia
		h = be
		i = gJ
		j = b
		goto b
	}
	Oa = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[150])))
	Ob = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ob)+72))
	if ra == 0 {
		goto i2
	}
	Oc = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, bf, q9)
	a = m.M
	dD = Oc
i3:
	if dD != 0 {
		goto i4
	}
	rb = 0
	G = ia
	F = be
	H = gJ
	I = bf
	J = rb
	K = b
	L = rb
	goto h
i2:
	Od = m.Env.PyObject_GetAttr(m, bf, q9)
	a = m.M
	dD = Od
	goto i3
i4:
	rc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rc {
		goto b9
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rd
	if rd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b9:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e1 = Fn1366(m, dD, c+68, -2147483648)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < re {
		goto ca
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rf
	if rf != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ca:
	if e1 == 0 {
		g = ia
		h = be
		i = gJ
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e1
	cm = Fn1366(m, be, c+68, -2147483647)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rg {
		goto cb
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = rh
	if rh != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cb:
	ri = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ri {
		goto cc
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rj
	if rj != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cc:
	if cm == 0 {
		goto be
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Of = m.G9
	Og = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[151])))
	if Oe != Of {
		goto i5
	}
	Oh = m.Env.PyDict_SetItem(m, b, rk, cm)
	a = m.M
	rl = Oh
i6:
	rm = 0
	if rm <= rl {
		goto i7
	}
	v = 555
	w = cm
	x = rm
	y = b
	goto d
i5:
	Oi = m.Env.PyObject_SetItem(m, b, rk, cm)
	a = m.M
	rl = Oi
	goto i6
i7:
	rn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < rn {
		goto cd
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ro
	if ro != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cd:
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[132])))
	rp = m.Env.PyObject_GetItem(m, b, Ok)
	a = m.M
	if rp != 0 {
		cn = rp
		goto ce
	}
	Ol = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[132])))
	rq = Fn1361(m, Om)
	a = m.M
	if rq != 0 {
		cn = rq
		goto ce
	}
	s = 556
	t = 0
	u = b
	goto e
ce:
	ib = 556
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[20])))
	bg = Fn1361(m, Oo)
	a = m.M
	if bg == 0 {
		goto bf
	}
	Op = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[152])))
	Oq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(Oq)+72))
	if rs == 0 {
		goto i8
	}
	Or = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, bg, rr)
	a = m.M
	dE = Or
i9:
	if dE != 0 {
		goto ja
	}
	ic = 0
	l = ib
	n = ic
	o = bg
	p = ic
	q = ic
	k = b
	r = cn
	goto c
i8:
	Os = m.Env.PyObject_GetAttr(m, bg, rr)
	a = m.M
	dE = Os
	goto i9
ja:
	rt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rt {
		goto cf
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ru
	if ru != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cf:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e2 = Fn1366(m, dE, c+68, -2147483648)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rv {
		goto cg
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rw
	if rw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cg:
	if e2 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e2
	co = Fn1366(m, cn, c+68, -2147483647)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rx {
		goto ch
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ry
	if ry != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ch:
	rz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < rz {
		goto ci
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = rA
	if rA != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ci:
	if co == 0 {
		ap = ib
		goto k
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ou = m.G9
	Ov = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[153])))
	if Ot != Ou {
		goto jb
	}
	Ow = m.Env.PyDict_SetItem(m, b, rB, co)
	a = m.M
	rC = Ow
jc:
	rD = 0
	if rD <= rC {
		goto jd
	}
	v = 556
	w = co
	x = rD
	y = b
	goto d
jb:
	Ox = m.Env.PyObject_SetItem(m, b, rB, co)
	a = m.M
	rC = Ox
	goto jc
jd:
	rE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rE {
		goto cj
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = rF
	if rF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cj:
	Oy = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[132])))
	rG = m.Env.PyObject_GetItem(m, b, Oz)
	a = m.M
	if rG != 0 {
		dF = rG
		goto ck
	}
	OA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[132])))
	rH = Fn1361(m, OB)
	a = m.M
	if rH != 0 {
		dF = rH
		goto ck
	}
	s = 557
	t = 0
	u = b
	goto e
ck:
	rI = 0
	rJ = 557
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[20])))
	bh = Fn1361(m, OD)
	a = m.M
	if bh == rI {
		goto bh
	}
	OE = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[154])))
	OF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(OF)+72))
	if rL == 0 {
		goto je
	}
	OG = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bh, rK)
	a = m.M
	dG = OG
jf:
	if dG != 0 {
		goto jg
	}
	C4 = bh
	goto bg
je:
	OH = m.Env.PyObject_GetAttr(m, bh, rK)
	a = m.M
	dG = OH
	goto jf
jg:
	rM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rM {
		goto cl
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rN
	if rN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cl:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e3 = Fn1366(m, dG, c+68, -2147483648)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < rO {
		goto cm
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = rP
	if rP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cm:
	if e3 == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e3
	cp = Fn1366(m, dF, c+68, -2147483647)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rQ {
		goto cn
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = rR
	if rR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cn:
	rS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rS {
		goto co
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rT
	if rT != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
co:
	if cp == 0 {
		ap = rJ
		goto k
	}
	OI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OJ = m.G9
	OK = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[155])))
	if OI != OJ {
		goto jh
	}
	OL = m.Env.PyDict_SetItem(m, b, rU, cp)
	a = m.M
	rV = OL
ji:
	rW = 0
	if rW <= rV {
		goto jj
	}
	v = 557
	w = cp
	x = rW
	y = b
	goto d
jh:
	OM = m.Env.PyObject_SetItem(m, b, rU, cp)
	a = m.M
	rV = OM
	goto ji
jj:
	rX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rX {
		goto cp
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rY
	if rY != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cp:
	ON = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[132])))
	rZ = m.Env.PyObject_GetItem(m, b, OO)
	a = m.M
	if rZ != 0 {
		bi = rZ
		goto jk
	}
	OP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[132])))
	r0 = Fn1361(m, OQ)
	a = m.M
	if r0 == 0 {
		goto bi
	}
	bi = r0
jk:
	id = 558
	gK = 0
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[20])))
	bj = Fn1361(m, OS)
	a = m.M
	if bj == gK {
		g = id
		h = bi
		i = gK
		j = b
		goto b
	}
	OT = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[156])))
	OU = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(OU)+72))
	if r2 == 0 {
		goto jl
	}
	OV = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, bj, r1)
	a = m.M
	dH = OV
jm:
	if dH != 0 {
		goto jn
	}
	r3 = 0
	G = id
	F = bi
	H = gK
	I = bj
	J = r3
	K = b
	L = r3
	goto h
jl:
	OW = m.Env.PyObject_GetAttr(m, bj, r1)
	a = m.M
	dH = OW
	goto jm
jn:
	r4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < r4 {
		goto cq
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = r5
	if r5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e4 = Fn1366(m, dH, c+68, -2147483648)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < r6 {
		goto cr
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = r7
	if r7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cr:
	if e4 == 0 {
		g = id
		h = bi
		i = gK
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e4
	cq = Fn1366(m, bi, c+68, -2147483647)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < r8 {
		goto cs
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = r9
	if r9 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cs:
	sa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sa {
		goto ct
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sb
	if sb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ct:
	if cq == 0 {
		goto bi
	}
	OX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OY = m.G9
	OZ = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[157])))
	if OX != OY {
		goto jo
	}
	O0 = m.Env.PyDict_SetItem(m, b, sc, cq)
	a = m.M
	sd = O0
jp:
	se = 0
	if se <= sd {
		goto jq
	}
	v = 558
	w = cq
	x = se
	y = b
	goto d
jo:
	O1 = m.Env.PyObject_SetItem(m, b, sc, cq)
	a = m.M
	sd = O1
	goto jp
jq:
	sf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sf {
		goto cu
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sg
	if sg != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cu:
	O2 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[132])))
	O4 = m.Env.PyObject_DelItem(m, b, O3)
	a = m.M
	if -1 < O4 {
		goto jr
	}
	O5 = m.G1
	sh = 560
	O6 = m.G54
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	O8 = m.Env.PyErr_ExceptionMatches(m, O7)
	a = m.M
	if O8 == 0 {
		ap = sh
		goto k
	}
	gU = sh
	gV = O5 + 43994
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = gV
	ZD = m.G1
	ZE = m.G15
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)))
	ZG = m.Env.PyErr_Format(m, ZF, ZD+90137, c)
	a = m.M
	ap = gU
	goto k
jr:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		s = 562
		t = 0
		u = b
		goto e
	}
	si = 0
	sj = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[128])))
	Pa = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[129])))
	Pb = m.Env.PyDict_SetItem(m, bk, O9, Pa)
	a = m.M
	if Pb < si {
		C3 = si
		goto cv
	}
	gL = 0
	e5 = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[158])))
	Pd = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[33])))
	Pe = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	Pf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[159])))
	aA = Fn1367(m, e5+671520, gL, Pc, gL, Pd, Pe, Pf)
	a = m.M
	if aA == gL {
		C3 = gL
		goto cv
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = bk
	e6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6 + 1
	if e6 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
F:
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Pi = m.G9
	Pj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[160])))
	if Ph != Pi {
		goto js
	}
	Pk = m.Env.PyDict_SetItem(m, b, sk, aA)
	a = m.M
	sl = Pk
jt:
	sm = 0
	if sm <= sl {
		goto ju
	}
	g = 562
	h = aA
	i = sm
	j = b
	goto b
cv:
	aG = 562
	aH = bk
	aI = b
	aJ = C3
	goto n
js:
	Pl = m.Env.PyObject_SetItem(m, b, sk, aA)
	a = m.M
	sl = Pl
	goto jt
ju:
	sn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sn {
		goto cw
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = so
	if so != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cw:
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[160])))
	sp = m.Env.PyObject_GetItem(m, b, Pn)
	a = m.M
	if sp != 0 {
		dI = sp
		goto cx
	}
	Po = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[160])))
	sq = Fn1361(m, Pp)
	a = m.M
	if sq != 0 {
		dI = sq
		goto cx
	}
	s = 571
	t = 0
	u = b
	goto e
cx:
	sr = 571
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[20])))
	bl = Fn1361(m, Pr)
	a = m.M
	if bl == 0 {
		goto cy
	}
	Ps = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[133])))
	Pt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	st = *(*int32)(unsafe.Add(a, uint32(Pt)+72))
	if st == 0 {
		goto jv
	}
	Pu = m.T0[st].(func(*base.Module, int32, int32) int32)(m, bl, ss)
	a = m.M
	dJ = Pu
jw:
	if dJ != 0 {
		goto jx
	}
	su = 0
	C0 = su
	C1 = bl
	C2 = su
jy:
	l = sr
	n = C0
	o = C1
	p = C2
	q = 0
	k = b
	r = dI
	goto c
cy:
	iU = 0
	C0 = iU
	C1 = iU
	C2 = iU
	goto jy
jv:
	Pv = m.Env.PyObject_GetAttr(m, bl, ss)
	a = m.M
	dJ = Pv
	goto jw
jx:
	sv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sv {
		goto cz
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sw
	if sw != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cz:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e7 = Fn1366(m, dJ, c+68, -2147483648)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sx {
		goto cA
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sy
	if sy != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cA:
	if e7 == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e7
	cr = Fn1366(m, dI, c+68, -2147483647)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < sz {
		goto cB
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = sA
	if sA != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cB:
	sB = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sB {
		goto cC
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sC
	if sC != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cC:
	if cr == 0 {
		ap = sr
		goto k
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Px = m.G9
	Py = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[161])))
	if Pw != Px {
		goto jz
	}
	Pz = m.Env.PyDict_SetItem(m, b, sD, cr)
	a = m.M
	sE = Pz
jA:
	sF = 0
	if sF <= sE {
		goto jB
	}
	g = 571
	h = cr
	i = sF
	j = b
	goto b
jz:
	PA = m.Env.PyObject_SetItem(m, b, sD, cr)
	a = m.M
	sE = PA
	goto jA
jB:
	sG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sG {
		goto cD
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sH
	if sH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cD:
	PB = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[160])))
	sI = m.Env.PyObject_GetItem(m, b, PC)
	a = m.M
	if sI != 0 {
		dK = sI
		goto cE
	}
	PD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[160])))
	sJ = Fn1361(m, PE)
	a = m.M
	if sJ != 0 {
		dK = sJ
		goto cE
	}
	s = 572
	t = 0
	u = b
	goto e
cE:
	sK = 0
	sL = 572
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[20])))
	bm = Fn1361(m, PG)
	a = m.M
	if bm == sK {
		goto cF
	}
	PH = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[135])))
	PI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(PI)+72))
	if sN == 0 {
		goto jC
	}
	PJ = m.T0[sN].(func(*base.Module, int32, int32) int32)(m, bm, sM)
	a = m.M
	dL = PJ
jD:
	if dL != 0 {
		goto jE
	}
	CY = bm
jF:
	CZ = 0
	l = sL
	n = CY
	o = sK
	p = CZ
	q = dK
	k = b
	r = CZ
	goto c
cF:
	CY = 0
	goto jF
jC:
	PK = m.Env.PyObject_GetAttr(m, bm, sM)
	a = m.M
	dL = PK
	goto jD
jE:
	sO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < sO {
		goto cG
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = sP
	if sP != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cG:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e8 = Fn1366(m, dL, c+68, -2147483648)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < sQ {
		goto cH
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = sR
	if sR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cH:
	if e8 == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e8
	cs = Fn1366(m, dK, c+68, -2147483647)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < sS {
		goto cI
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = sT
	if sT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cI:
	sU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sU {
		goto cJ
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sV
	if sV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cJ:
	if cs == 0 {
		ao = sL
		goto l
	}
	PL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	PM = m.G9
	PN = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[162])))
	if PL != PM {
		goto jG
	}
	PO = m.Env.PyDict_SetItem(m, b, sW, cs)
	a = m.M
	sX = PO
jH:
	sY = 0
	if sY <= sX {
		goto jI
	}
	g = 572
	h = cs
	i = sY
	j = b
	goto b
l:
	CX = 0
	O = ao
	P = CX
	Q = CX
	R = b
	goto i
jG:
	PP = m.Env.PyObject_SetItem(m, b, sW, cs)
	a = m.M
	sX = PP
	goto jH
jI:
	sZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < sZ {
		goto cK
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = s0
	if s0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cK:
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[160])))
	s1 = m.Env.PyObject_GetItem(m, b, PR)
	a = m.M
	if s1 != 0 {
		ct = s1
		goto jJ
	}
	PS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[160])))
	s2 = Fn1361(m, PT)
	a = m.M
	if s2 == 0 {
		goto cL
	}
	ct = s2
jJ:
	s3 = 573
	ie = 0
	PU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[20])))
	bn = Fn1361(m, PV)
	a = m.M
	if bn == ie {
		goto cM
	}
	PW = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[137])))
	PX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(PX)+72))
	if s5 == 0 {
		goto jK
	}
	PY = m.T0[s5].(func(*base.Module, int32, int32) int32)(m, bn, s4)
	a = m.M
	dM = PY
jL:
	if dM != 0 {
		goto jM
	}
	S = s3
	T = ct
	U = bn
	V = 0
	W = b
	X = ie
	goto j
cL:
	CW = 0
	O = 573
	P = CW
	Q = CW
	R = b
	goto i
cM:
	aG = s3
	aH = ct
	aI = b
	aJ = ie
	goto n
jK:
	PZ = m.Env.PyObject_GetAttr(m, bn, s4)
	a = m.M
	dM = PZ
	goto jL
jM:
	s6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < s6 {
		goto cN
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = s7
	if s7 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cN:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	e9 = Fn1366(m, dM, c+68, -2147483648)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < s8 {
		goto cO
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = s9
	if s9 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
cO:
	if e9 == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e9
	cu = Fn1366(m, ct, c+68, -2147483647)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ta {
		goto cP
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = tb
	if tb != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cP:
	tc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < tc {
		goto cQ
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = td
	if td != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cQ:
	if cu == 0 {
		goto cL
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P1 = m.G9
	P2 = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[163])))
	if P0 != P1 {
		goto jN
	}
	P3 = m.Env.PyDict_SetItem(m, b, te, cu)
	a = m.M
	tf = P3
jO:
	tg = 0
	if tg <= tf {
		goto jP
	}
	g = 573
	h = cu
	i = tg
	j = b
	goto b
jN:
	P4 = m.Env.PyObject_SetItem(m, b, te, cu)
	a = m.M
	tf = P4
	goto jO
jP:
	th = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < th {
		goto cR
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ti
	if ti != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cR:
	P5 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[160])))
	tj = m.Env.PyObject_GetItem(m, b, P6)
	a = m.M
	if tj != 0 {
		dN = tj
		goto cS
	}
	P7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[160])))
	tk = Fn1361(m, P8)
	a = m.M
	if tk != 0 {
		dN = tk
		goto cS
	}
	tl = 0
	O = 574
	P = tl
	Q = tl
	R = b
	goto i
cS:
	tm = 574
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[20])))
	bo = Fn1361(m, Qa)
	a = m.M
	if bo == 0 {
		goto cT
	}
	Qb = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[139])))
	Qc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	to = *(*int32)(unsafe.Add(a, uint32(Qc)+72))
	if to == 0 {
		goto jQ
	}
	Qd = m.T0[to].(func(*base.Module, int32, int32) int32)(m, bo, tn)
	a = m.M
	dO = Qd
jR:
	if dO != 0 {
		goto jS
	}
	tp = 0
	CT = tp
	CU = bo
	CV = tp
jT:
	l = tm
	n = CT
	o = CU
	p = CV
	q = 0
	k = b
	r = dN
	goto c
cT:
	iT = 0
	CT = iT
	CU = iT
	CV = iT
	goto jT
jQ:
	Qe = m.Env.PyObject_GetAttr(m, bo, tn)
	a = m.M
	dO = Qe
	goto jR
jS:
	tq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tq {
		goto cU
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tr
	if tr != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cU:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fa = Fn1366(m, dO, c+68, -2147483648)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ts {
		goto cV
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = tt
	if tt != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cV:
	if fa == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fa
	cv = Fn1366(m, dN, c+68, -2147483647)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < tu {
		goto cW
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = tv
	if tv != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
cW:
	tw = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < tw {
		goto cX
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = tx
	if tx != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cX:
	if cv == 0 {
		ao = tm
		goto l
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qg = m.G9
	Qh = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[164])))
	if Qf != Qg {
		goto jU
	}
	Qi = m.Env.PyDict_SetItem(m, b, ty, cv)
	a = m.M
	tz = Qi
jV:
	tA = 0
	if tA <= tz {
		goto jW
	}
	g = 574
	h = cv
	i = tA
	j = b
	goto b
jU:
	Qj = m.Env.PyObject_SetItem(m, b, ty, cv)
	a = m.M
	tz = Qj
	goto jV
jW:
	tB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tB {
		goto cY
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tC
	if tC != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cY:
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[160])))
	tD = m.Env.PyObject_GetItem(m, b, Ql)
	a = m.M
	if tD != 0 {
		dP = tD
		goto cZ
	}
	Qm = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[160])))
	tE = Fn1361(m, Qn)
	a = m.M
	if tE != 0 {
		dP = tE
		goto cZ
	}
	tF = 0
	O = 575
	P = tF
	Q = tF
	R = b
	goto i
cZ:
	tG = 0
	tH = 575
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[20])))
	bp = Fn1361(m, Qp)
	a = m.M
	if bp == tG {
		goto c0
	}
	Qq = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[141])))
	Qr = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(Qr)+72))
	if tJ == 0 {
		goto jX
	}
	Qs = m.T0[tJ].(func(*base.Module, int32, int32) int32)(m, bp, tI)
	a = m.M
	dQ = Qs
jY:
	if dQ != 0 {
		goto jZ
	}
	CR = bp
j0:
	CS = 0
	l = tH
	n = CR
	o = tG
	p = CS
	q = dP
	k = b
	r = CS
	goto c
c0:
	CR = 0
	goto j0
jX:
	Qt = m.Env.PyObject_GetAttr(m, bp, tI)
	a = m.M
	dQ = Qt
	goto jY
jZ:
	tK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tK {
		goto c1
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tL
	if tL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c1:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fb = Fn1366(m, dQ, c+68, -2147483648)
	a = m.M
	tM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < tM {
		goto c2
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = tN
	if tN != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
c2:
	if fb == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fb
	cw = Fn1366(m, dP, c+68, -2147483647)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < tO {
		goto c3
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = tP
	if tP != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
c3:
	tQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tQ {
		goto c4
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tR
	if tR != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
c4:
	if cw == 0 {
		ao = tH
		goto l
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Qv = m.G9
	Qw = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[165])))
	if Qu != Qv {
		goto j1
	}
	Qx = m.Env.PyDict_SetItem(m, b, tS, cw)
	a = m.M
	tT = Qx
j2:
	tU = 0
	if tU <= tT {
		goto j3
	}
	g = 575
	h = cw
	i = tU
	j = b
	goto b
j1:
	Qy = m.Env.PyObject_SetItem(m, b, tS, cw)
	a = m.M
	tT = Qy
	goto j2
j3:
	tV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tV {
		goto c5
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tW
	if tW != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c5:
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[160])))
	tX = m.Env.PyObject_GetItem(m, b, QA)
	a = m.M
	if tX != 0 {
		cx = tX
		goto j4
	}
	QB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[160])))
	tY = Fn1361(m, QC)
	a = m.M
	if tY == 0 {
		goto c6
	}
	cx = tY
j4:
	tZ = 576
	ig = 0
	QD = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[20])))
	bq = Fn1361(m, QE)
	a = m.M
	if bq == ig {
		goto c7
	}
	QF = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[143])))
	QG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	t1 = *(*int32)(unsafe.Add(a, uint32(QG)+72))
	if t1 == 0 {
		goto j5
	}
	QH = m.T0[t1].(func(*base.Module, int32, int32) int32)(m, bq, t0)
	a = m.M
	dR = QH
j6:
	if dR != 0 {
		goto j7
	}
	S = tZ
	T = cx
	U = bq
	V = 0
	W = b
	X = ig
	goto j
c6:
	CQ = 0
	O = 576
	P = CQ
	Q = CQ
	R = b
	goto i
c7:
	aG = tZ
	aH = cx
	aI = b
	aJ = ig
	goto n
j5:
	QI = m.Env.PyObject_GetAttr(m, bq, t0)
	a = m.M
	dR = QI
	goto j6
j7:
	t2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < t2 {
		goto c8
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = t3
	if t3 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
c8:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fc = Fn1366(m, dR, c+68, -2147483648)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < t4 {
		goto c9
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = t5
	if t5 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
c9:
	if fc == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fc
	cy = Fn1366(m, cx, c+68, -2147483647)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < t6 {
		goto da
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = t7
	if t7 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
da:
	t8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < t8 {
		goto db
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = t9
	if t9 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
db:
	if cy == 0 {
		goto c6
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	QK = m.G9
	QL = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[166])))
	if QJ != QK {
		goto j8
	}
	QM = m.Env.PyDict_SetItem(m, b, ua, cy)
	a = m.M
	ub = QM
j9:
	uc = 0
	if uc <= ub {
		goto ka
	}
	g = 576
	h = cy
	i = uc
	j = b
	goto b
j8:
	QN = m.Env.PyObject_SetItem(m, b, ua, cy)
	a = m.M
	ub = QN
	goto j9
ka:
	ud = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ud {
		goto dc
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ue
	if ue != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dc:
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[160])))
	uf = m.Env.PyObject_GetItem(m, b, QP)
	a = m.M
	if uf != 0 {
		dS = uf
		goto dd
	}
	QQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[160])))
	ug = Fn1361(m, QR)
	a = m.M
	if ug != 0 {
		dS = ug
		goto dd
	}
	uh = 0
	O = 577
	P = uh
	Q = uh
	R = b
	goto i
dd:
	ui = 577
	QS = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[20])))
	br = Fn1361(m, QT)
	a = m.M
	if br == 0 {
		goto de
	}
	QU = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[145])))
	QV = *(*int32)(unsafe.Add(a, uint32(br)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QV)+72))
	if uk == 0 {
		goto kb
	}
	QW = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, br, uj)
	a = m.M
	dT = QW
kc:
	if dT != 0 {
		goto kd
	}
	ul = 0
	CN = ul
	CO = br
	CP = ul
ke:
	l = ui
	n = CN
	o = CO
	p = CP
	q = 0
	k = b
	r = dS
	goto c
de:
	iS = 0
	CN = iS
	CO = iS
	CP = iS
	goto ke
kb:
	QX = m.Env.PyObject_GetAttr(m, br, uj)
	a = m.M
	dT = QX
	goto kc
kd:
	um = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < um {
		goto df
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = un
	if un != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
df:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fd = Fn1366(m, dT, c+68, -2147483648)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < uo {
		goto dg
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = up
	if up != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dg:
	if fd == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fd
	cz = Fn1366(m, dS, c+68, -2147483647)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < uq {
		goto dh
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = ur
	if ur != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dh:
	us = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < us {
		goto di
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ut
	if ut != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
di:
	if cz == 0 {
		ao = ui
		goto l
	}
	QY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	QZ = m.G9
	Q0 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[167])))
	if QY != QZ {
		goto kf
	}
	Q1 = m.Env.PyDict_SetItem(m, b, uu, cz)
	a = m.M
	uv = Q1
kg:
	uw = 0
	if uw <= uv {
		goto kh
	}
	g = 577
	h = cz
	i = uw
	j = b
	goto b
kf:
	Q2 = m.Env.PyObject_SetItem(m, b, uu, cz)
	a = m.M
	uv = Q2
	goto kg
kh:
	ux = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ux {
		goto dj
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uy
	if uy != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dj:
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[160])))
	uz = m.Env.PyObject_GetItem(m, b, Q4)
	a = m.M
	if uz != 0 {
		dU = uz
		goto dk
	}
	Q5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[160])))
	uA = Fn1361(m, Q6)
	a = m.M
	if uA != 0 {
		dU = uA
		goto dk
	}
	uB = 0
	O = 578
	P = uB
	Q = uB
	R = b
	goto i
dk:
	uC = 0
	uD = 578
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[20])))
	bs = Fn1361(m, Q8)
	a = m.M
	if bs == uC {
		goto dl
	}
	Q9 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[147])))
	Ra = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(Ra)+72))
	if uF == 0 {
		goto ki
	}
	Rb = m.T0[uF].(func(*base.Module, int32, int32) int32)(m, bs, uE)
	a = m.M
	dV = Rb
kj:
	if dV != 0 {
		goto kk
	}
	CL = bs
kl:
	CM = 0
	l = uD
	n = CL
	o = uC
	p = CM
	q = dU
	k = b
	r = CM
	goto c
dl:
	CL = 0
	goto kl
ki:
	Rc = m.Env.PyObject_GetAttr(m, bs, uE)
	a = m.M
	dV = Rc
	goto kj
kk:
	uG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < uG {
		goto dm
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = uH
	if uH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dm:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fe = Fn1366(m, dV, c+68, -2147483648)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uI {
		goto dn
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = uJ
	if uJ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dn:
	if fe == 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fe
	cA = Fn1366(m, dU, c+68, -2147483647)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < uK {
		goto do
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = uL
	if uL != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
do:
	uM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < uM {
		goto dp
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = uN
	if uN != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dp:
	if cA == 0 {
		ao = uD
		goto l
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Re = m.G9
	Rf = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[168])))
	if Rd != Re {
		goto km
	}
	Rg = m.Env.PyDict_SetItem(m, b, uO, cA)
	a = m.M
	uP = Rg
kn:
	uQ = 0
	if uQ <= uP {
		goto ko
	}
	g = 578
	h = cA
	i = uQ
	j = b
	goto b
km:
	Rh = m.Env.PyObject_SetItem(m, b, uO, cA)
	a = m.M
	uP = Rh
	goto kn
ko:
	uR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uR {
		goto dq
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = uS
	if uS != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dq:
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[160])))
	uT = m.Env.PyObject_GetItem(m, b, Rj)
	a = m.M
	if uT != 0 {
		cB = uT
		goto kp
	}
	Rk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[160])))
	uU = Fn1361(m, Rl)
	a = m.M
	if uU == 0 {
		goto dr
	}
	cB = uU
kp:
	uV = 579
	ih = 0
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[20])))
	bt = Fn1361(m, Rn)
	a = m.M
	if bt == ih {
		goto ds
	}
	Ro = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[149])))
	Rp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(Rp)+72))
	if uX == 0 {
		goto kq
	}
	Rq = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, bt, uW)
	a = m.M
	dW = Rq
kr:
	if dW != 0 {
		goto ks
	}
	S = uV
	T = cB
	U = bt
	V = 0
	W = b
	X = ih
	goto j
dr:
	CK = 0
	O = 579
	P = CK
	Q = CK
	R = b
	goto i
ds:
	aG = uV
	aH = cB
	aI = b
	aJ = ih
	goto n
kq:
	Rr = m.Env.PyObject_GetAttr(m, bt, uW)
	a = m.M
	dW = Rr
	goto kr
ks:
	uY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < uY {
		goto dt
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = uZ
	if uZ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dt:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	ff = Fn1366(m, dW, c+68, -2147483648)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < u0 {
		goto du
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = u1
	if u1 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
du:
	if ff == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ff
	cC = Fn1366(m, cB, c+68, -2147483647)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < u2 {
		goto dv
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = u3
	if u3 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dv:
	u4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < u4 {
		goto dw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = u5
	if u5 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dw:
	if cC == 0 {
		goto dr
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Rt = m.G9
	Ru = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[85])))
	if Rs != Rt {
		goto kt
	}
	Rv = m.Env.PyDict_SetItem(m, b, u6, cC)
	a = m.M
	u7 = Rv
ku:
	u8 = 0
	if u8 <= u7 {
		goto kv
	}
	g = 579
	h = cC
	i = u8
	j = b
	goto b
kt:
	Rw = m.Env.PyObject_SetItem(m, b, u6, cC)
	a = m.M
	u7 = Rw
	goto ku
kv:
	u9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < u9 {
		goto dx
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = va
	if va != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dx:
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[160])))
	vb = m.Env.PyObject_GetItem(m, b, Ry)
	a = m.M
	if vb != 0 {
		dX = vb
		goto dy
	}
	Rz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[160])))
	vc = Fn1361(m, RA)
	a = m.M
	if vc != 0 {
		dX = vc
		goto dy
	}
	vd = 0
	O = 580
	P = vd
	Q = vd
	R = b
	goto i
dy:
	ve = 580
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[20])))
	bu = Fn1361(m, RC)
	a = m.M
	if bu == 0 {
		goto dz
	}
	RD = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[150])))
	RE = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	vg = *(*int32)(unsafe.Add(a, uint32(RE)+72))
	if vg == 0 {
		goto kw
	}
	RF = m.T0[vg].(func(*base.Module, int32, int32) int32)(m, bu, vf)
	a = m.M
	dY = RF
kx:
	if dY != 0 {
		goto ky
	}
	vh = 0
	CH = vh
	CI = bu
	CJ = vh
kz:
	l = ve
	n = CH
	o = CI
	p = CJ
	q = 0
	k = b
	r = dX
	goto c
dz:
	iR = 0
	CH = iR
	CI = iR
	CJ = iR
	goto kz
kw:
	RG = m.Env.PyObject_GetAttr(m, bu, vf)
	a = m.M
	dY = RG
	goto kx
ky:
	vi = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < vi {
		goto dA
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = vj
	if vj != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fg = Fn1366(m, dY, c+68, -2147483648)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < vk {
		goto dB
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = vl
	if vl != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dB:
	if fg == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fg
	cD = Fn1366(m, dX, c+68, -2147483647)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vm {
		goto dC
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = vn
	if vn != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
dC:
	vo = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < vo {
		goto dD
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = vp
	if vp != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dD:
	if cD == 0 {
		ao = ve
		goto l
	}
	RH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	RI = m.G9
	RJ = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[169])))
	if RH != RI {
		goto kA
	}
	RK = m.Env.PyDict_SetItem(m, b, vq, cD)
	a = m.M
	vr = RK
kB:
	vs = 0
	if vs <= vr {
		goto kC
	}
	g = 580
	h = cD
	i = vs
	j = b
	goto b
kA:
	RL = m.Env.PyObject_SetItem(m, b, vq, cD)
	a = m.M
	vr = RL
	goto kB
kC:
	vt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vt {
		goto dE
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vu
	if vu != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dE:
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[160])))
	vv = m.Env.PyObject_GetItem(m, b, RN)
	a = m.M
	if vv != 0 {
		dZ = vv
		goto dF
	}
	RO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[160])))
	vw = Fn1361(m, RP)
	a = m.M
	if vw != 0 {
		dZ = vw
		goto dF
	}
	vx = 0
	O = 581
	P = vx
	Q = vx
	R = b
	goto i
dF:
	vy = 0
	vz = 581
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[20])))
	bv = Fn1361(m, RR)
	a = m.M
	if bv == vy {
		goto dG
	}
	RS = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[152])))
	RT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(RT)+72))
	if vB == 0 {
		goto kD
	}
	RU = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, bv, vA)
	a = m.M
	d0 = RU
kE:
	if d0 != 0 {
		goto kF
	}
	CF = bv
kG:
	CG = 0
	l = vz
	n = CF
	o = vy
	p = CG
	q = dZ
	k = b
	r = CG
	goto c
dG:
	CF = 0
	goto kG
kD:
	RV = m.Env.PyObject_GetAttr(m, bv, vA)
	a = m.M
	d0 = RV
	goto kE
kF:
	vC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < vC {
		goto dH
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = vD
	if vD != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dH:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fh = Fn1366(m, d0, c+68, -2147483648)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < vE {
		goto dI
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = vF
	if vF != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dI:
	if fh == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fh
	cE = Fn1366(m, dZ, c+68, -2147483647)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < vG {
		goto dJ
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = vH
	if vH != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dJ:
	vI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < vI {
		goto dK
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = vJ
	if vJ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dK:
	if cE == 0 {
		ao = vz
		goto l
	}
	RW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	RX = m.G9
	RY = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[170])))
	if RW != RX {
		goto kH
	}
	RZ = m.Env.PyDict_SetItem(m, b, vK, cE)
	a = m.M
	vL = RZ
kI:
	vM = 0
	if vM <= vL {
		goto kJ
	}
	g = 581
	h = cE
	i = vM
	j = b
	goto b
kH:
	R0 = m.Env.PyObject_SetItem(m, b, vK, cE)
	a = m.M
	vL = R0
	goto kI
kJ:
	vN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < vN {
		goto dL
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = vO
	if vO != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dL:
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[160])))
	vP = m.Env.PyObject_GetItem(m, b, R2)
	a = m.M
	if vP != 0 {
		cF = vP
		goto kK
	}
	R3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[160])))
	vQ = Fn1361(m, R4)
	a = m.M
	if vQ == 0 {
		goto dM
	}
	cF = vQ
kK:
	vR = 582
	ii = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[20])))
	bw = Fn1361(m, R6)
	a = m.M
	if bw == ii {
		goto dN
	}
	R7 = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[154])))
	R8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	vT = *(*int32)(unsafe.Add(a, uint32(R8)+72))
	if vT == 0 {
		goto kL
	}
	R9 = m.T0[vT].(func(*base.Module, int32, int32) int32)(m, bw, vS)
	a = m.M
	d1 = R9
kM:
	if d1 != 0 {
		goto kN
	}
	S = vR
	T = cF
	U = bw
	V = 0
	W = b
	X = ii
	goto j
dM:
	CE = 0
	O = 582
	P = CE
	Q = CE
	R = b
	goto i
dN:
	aG = vR
	aH = cF
	aI = b
	aJ = ii
	goto n
kL:
	Sa = m.Env.PyObject_GetAttr(m, bw, vS)
	a = m.M
	d1 = Sa
	goto kM
kN:
	vU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < vU {
		goto dO
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = vV
	if vV != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dO:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fi = Fn1366(m, d1, c+68, -2147483648)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < vW {
		goto dP
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = vX
	if vX != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dP:
	if fi == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fi
	cG = Fn1366(m, cF, c+68, -2147483647)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < vY {
		goto dQ
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = vZ
	if vZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dQ:
	v0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < v0 {
		goto dR
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = v1
	if v1 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dR:
	if cG == 0 {
		goto dM
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Sc = m.G9
	Sd = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[171])))
	if Sb != Sc {
		goto kO
	}
	Se = m.Env.PyDict_SetItem(m, b, v2, cG)
	a = m.M
	v3 = Se
kP:
	v4 = 0
	if v4 <= v3 {
		goto kQ
	}
	g = 582
	h = cG
	i = v4
	j = b
	goto b
kO:
	Sf = m.Env.PyObject_SetItem(m, b, v2, cG)
	a = m.M
	v3 = Sf
	goto kP
kQ:
	v5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < v5 {
		goto dS
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = v6
	if v6 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dS:
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[160])))
	v7 = m.Env.PyObject_GetItem(m, b, Sh)
	a = m.M
	if v7 != 0 {
		d2 = v7
		goto dT
	}
	Si = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[160])))
	v8 = Fn1361(m, Sj)
	a = m.M
	if v8 != 0 {
		d2 = v8
		goto dT
	}
	v9 = 0
	O = 583
	P = v9
	Q = v9
	R = b
	goto i
dT:
	wa = 583
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[20])))
	bx = Fn1361(m, Sl)
	a = m.M
	if bx == 0 {
		goto dU
	}
	Sm = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[156])))
	Sn = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(Sn)+72))
	if wc == 0 {
		goto kR
	}
	So = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, bx, wb)
	a = m.M
	d3 = So
kS:
	if d3 != 0 {
		goto kT
	}
	wd = 0
	CB = wd
	CC = bx
	CD = wd
kU:
	l = wa
	n = CB
	o = CC
	p = CD
	q = 0
	k = b
	r = d2
	goto c
dU:
	iQ = 0
	CB = iQ
	CC = iQ
	CD = iQ
	goto kU
kR:
	Sp = m.Env.PyObject_GetAttr(m, bx, wb)
	a = m.M
	d3 = Sp
	goto kS
kT:
	we = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < we {
		goto dV
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = wf
	if wf != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dV:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fj = Fn1366(m, d3, c+68, -2147483648)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < wg {
		goto dW
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = wh
	if wh != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dW:
	if fj == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fj
	cH = Fn1366(m, d2, c+68, -2147483647)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < wi {
		goto dX
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = wj
	if wj != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dX:
	wk = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < wk {
		goto dY
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = wl
	if wl != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dY:
	if cH == 0 {
		ao = wa
		goto l
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Sr = m.G9
	Ss = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[172])))
	if Sq != Sr {
		goto kV
	}
	St = m.Env.PyDict_SetItem(m, b, wm, cH)
	a = m.M
	wn = St
kW:
	wo = 0
	if wo <= wn {
		goto kX
	}
	g = 583
	h = cH
	i = wo
	j = b
	goto b
kV:
	Su = m.Env.PyObject_SetItem(m, b, wm, cH)
	a = m.M
	wn = Su
	goto kW
kX:
	wp = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < wp {
		goto dZ
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = wq
	if wq != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dZ:
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[160])))
	Sx = m.Env.PyObject_DelItem(m, b, Sw)
	a = m.M
	if -1 < Sx {
		goto kY
	}
	Sy = m.G1
	wr = 585
	Sz = m.G54
	SA = *(*int32)(unsafe.Add(a, uint32(Sz)))
	SB = m.Env.PyErr_ExceptionMatches(m, SA)
	a = m.M
	if SB == 0 {
		ao = wr
		goto l
	}
	gU = wr
	gV = Sy + 43860
	goto E
kY:
	ij = 0
	fk = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[173])))
	SD = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[33])))
	SE = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	SF = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[174])))
	by = Fn1367(m, fk+671536, ij, SC, ij, SD, SE, SF)
	a = m.M
	if by == 0 {
		O = 587
		P = 0
		Q = ij
		R = b
		goto i
	}
	SG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	SH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SI = m.G9
	SJ = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[175])))
	if SH != SI {
		goto kZ
	}
	SK = m.Env.PyDict_SetItem(m, b, ws, by)
	a = m.M
	wt = SK
k0:
	wu = 0
	if wu <= wt {
		goto k1
	}
	g = 587
	h = by
	i = wu
	j = b
	goto b
kZ:
	SL = m.Env.PyObject_SetItem(m, b, ws, by)
	a = m.M
	wt = SL
	goto k0
k1:
	wv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wv {
		goto d0
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ww
	if ww != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
d0:
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[175])))
	wx = m.Env.PyObject_GetItem(m, b, SN)
	a = m.M
	if wx != 0 {
		d4 = wx
		goto d1
	}
	SO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[175])))
	wy = Fn1361(m, SP)
	a = m.M
	if wy != 0 {
		d4 = wy
		goto d1
	}
	wz = 0
	O = 601
	P = wz
	Q = wz
	R = b
	goto i
d1:
	wA = 0
	wB = 601
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[20])))
	bz = Fn1361(m, SR)
	a = m.M
	if bz == wA {
		goto d2
	}
	SS = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[176])))
	ST = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	wD = *(*int32)(unsafe.Add(a, uint32(ST)+72))
	if wD == 0 {
		goto k2
	}
	SU = m.T0[wD].(func(*base.Module, int32, int32) int32)(m, bz, wC)
	a = m.M
	d5 = SU
k3:
	if d5 != 0 {
		goto k4
	}
	Cz = bz
k5:
	CA = 0
	l = wB
	n = Cz
	o = wA
	p = CA
	q = d4
	k = b
	r = CA
	goto c
d2:
	Cz = 0
	goto k5
k2:
	SV = m.Env.PyObject_GetAttr(m, bz, wC)
	a = m.M
	d5 = SV
	goto k3
k4:
	wE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < wE {
		goto d3
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = wF
	if wF != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d3:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fl = Fn1366(m, d5, c+68, -2147483648)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < wG {
		goto d4
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = wH
	if wH != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
d4:
	if fl == 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fl
	cI = Fn1366(m, d4, c+68, -2147483647)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < wI {
		goto d5
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = wJ
	if wJ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
d5:
	wK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < wK {
		goto d6
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = wL
	if wL != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
d6:
	if cI == 0 {
		ao = wB
		goto l
	}
	SW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	SX = m.G9
	SY = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[177])))
	if SW != SX {
		goto k6
	}
	SZ = m.Env.PyDict_SetItem(m, b, wM, cI)
	a = m.M
	wN = SZ
k7:
	wO = 0
	if wO <= wN {
		goto k8
	}
	g = 601
	h = cI
	i = wO
	j = b
	goto b
k6:
	S0 = m.Env.PyObject_SetItem(m, b, wM, cI)
	a = m.M
	wN = S0
	goto k7
k8:
	wP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < wP {
		goto d7
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = wQ
	if wQ != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
d7:
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[175])))
	wR = m.Env.PyObject_GetItem(m, b, S2)
	a = m.M
	if wR != 0 {
		cJ = wR
		goto k9
	}
	S3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[175])))
	wS = Fn1361(m, S4)
	a = m.M
	if wS == 0 {
		goto d8
	}
	cJ = wS
k9:
	wT = 602
	S5 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[20])))
	bA = Fn1361(m, S6)
	a = m.M
	if bA == 0 {
		goto d9
	}
	S7 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[178])))
	S8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(S8)+72))
	if wV == 0 {
		goto la
	}
	S9 = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, bA, wU)
	a = m.M
	d6 = S9
lb:
	if d6 != 0 {
		goto lc
	}
	wW = 0
	S = wT
	T = cJ
	U = bA
	V = wW
	W = b
	X = wW
	goto j
d8:
	Cy = 0
	O = 602
	P = Cy
	Q = Cy
	R = b
	goto i
d9:
	v = wT
	w = cJ
	x = 0
	y = b
	goto d
la:
	Ta = m.Env.PyObject_GetAttr(m, bA, wU)
	a = m.M
	d6 = Ta
	goto lb
lc:
	wX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < wX {
		goto ea
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = wY
	if wY != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ea:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fm = Fn1366(m, d6, c+68, -2147483648)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < wZ {
		goto eb
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = w0
	if w0 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
eb:
	if fm == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fm
	cK = Fn1366(m, cJ, c+68, -2147483647)
	a = m.M
	w1 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < w1 {
		goto ec
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = w2
	if w2 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ec:
	w3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < w3 {
		goto ed
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = w4
	if w4 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ed:
	if cK == 0 {
		goto d8
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tc = m.G9
	Td = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[179])))
	if Tb != Tc {
		goto ld
	}
	Te = m.Env.PyDict_SetItem(m, b, w5, cK)
	a = m.M
	w6 = Te
le:
	w7 = 0
	if w7 <= w6 {
		goto lf
	}
	g = 602
	h = cK
	i = w7
	j = b
	goto b
ld:
	Tf = m.Env.PyObject_SetItem(m, b, w5, cK)
	a = m.M
	w6 = Tf
	goto le
lf:
	w8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < w8 {
		goto ee
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = w9
	if w9 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ee:
	Tg = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[175])))
	xa = m.Env.PyObject_GetItem(m, b, Th)
	a = m.M
	if xa != 0 {
		d7 = xa
		goto ef
	}
	Ti = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[175])))
	xb = Fn1361(m, Tj)
	a = m.M
	if xb != 0 {
		d7 = xb
		goto ef
	}
	xc = 0
	O = 603
	P = xc
	Q = xc
	R = b
	goto i
ef:
	xd = 603
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[20])))
	bB = Fn1361(m, Tl)
	a = m.M
	if bB == 0 {
		goto eg
	}
	Tm = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[180])))
	Tn = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(Tn)+72))
	if xf == 0 {
		goto lg
	}
	To = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, bB, xe)
	a = m.M
	d8 = To
lh:
	if d8 != 0 {
		goto li
	}
	xg = 0
	Cv = xg
	Cw = bB
	Cx = xg
lj:
	l = xd
	n = Cv
	o = Cw
	p = Cx
	q = 0
	k = b
	r = d7
	goto c
eg:
	iP = 0
	Cv = iP
	Cw = iP
	Cx = iP
	goto lj
lg:
	Tp = m.Env.PyObject_GetAttr(m, bB, xe)
	a = m.M
	d8 = Tp
	goto lh
li:
	xh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < xh {
		goto eh
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = xi
	if xi != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
eh:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fn = Fn1366(m, d8, c+68, -2147483648)
	a = m.M
	xj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < xj {
		goto ei
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = xk
	if xk != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ei:
	if fn == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fn
	cL = Fn1366(m, d7, c+68, -2147483647)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < xl {
		goto ej
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = xm
	if xm != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ej:
	xn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < xn {
		goto ek
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = xo
	if xo != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ek:
	if cL == 0 {
		ao = xd
		goto l
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Tr = m.G9
	Ts = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[76])))
	if Tq != Tr {
		goto lk
	}
	Tt = m.Env.PyDict_SetItem(m, b, xp, cL)
	a = m.M
	xq = Tt
ll:
	xr = 0
	if xr <= xq {
		goto lm
	}
	g = 603
	h = cL
	i = xr
	j = b
	goto b
lk:
	Tu = m.Env.PyObject_SetItem(m, b, xp, cL)
	a = m.M
	xq = Tu
	goto ll
lm:
	xs = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < xs {
		goto el
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = xt
	if xt != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
el:
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[175])))
	xu = m.Env.PyObject_GetItem(m, b, Tw)
	a = m.M
	if xu != 0 {
		d9 = xu
		goto em
	}
	Tx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[175])))
	xv = Fn1361(m, Ty)
	a = m.M
	if xv != 0 {
		d9 = xv
		goto em
	}
	xw = 0
	O = 604
	P = xw
	Q = xw
	R = b
	goto i
em:
	xx = 0
	xy = 604
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[20])))
	bC = Fn1361(m, TA)
	a = m.M
	if bC == xx {
		goto en
	}
	TB = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[181])))
	TC = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(TC)+72))
	if xA == 0 {
		goto ln
	}
	TD = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, bC, xz)
	a = m.M
	ea = TD
lo:
	if ea != 0 {
		goto lp
	}
	Ct = bC
lq:
	Cu = 0
	l = xy
	n = Ct
	o = xx
	p = Cu
	q = d9
	k = b
	r = Cu
	goto c
en:
	Ct = 0
	goto lq
ln:
	TE = m.Env.PyObject_GetAttr(m, bC, xz)
	a = m.M
	ea = TE
	goto lo
lp:
	xB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < xB {
		goto eo
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = xC
	if xC != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
eo:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fo = Fn1366(m, ea, c+68, -2147483648)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xD {
		goto ep
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xE
	if xE != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ep:
	if fo == 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fo
	cM = Fn1366(m, d9, c+68, -2147483647)
	a = m.M
	xF = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < xF {
		goto eq
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = xG
	if xG != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
eq:
	xH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < xH {
		goto er
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = xI
	if xI != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
er:
	if cM == 0 {
		ao = xy
		goto l
	}
	TF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	TG = m.G9
	TH = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[182])))
	if TF != TG {
		goto lr
	}
	TI = m.Env.PyDict_SetItem(m, b, xJ, cM)
	a = m.M
	xK = TI
ls:
	xL = 0
	if xL <= xK {
		goto lt
	}
	g = 604
	h = cM
	i = xL
	j = b
	goto b
lr:
	TJ = m.Env.PyObject_SetItem(m, b, xJ, cM)
	a = m.M
	xK = TJ
	goto ls
lt:
	xM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < xM {
		goto es
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = xN
	if xN != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
es:
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[175])))
	xO = m.Env.PyObject_GetItem(m, b, TL)
	a = m.M
	if xO != 0 {
		cN = xO
		goto et
	}
	TM = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[175])))
	xP = Fn1361(m, TN)
	a = m.M
	if xP != 0 {
		cN = xP
		goto et
	}
	xQ = 0
	O = 605
	P = xQ
	Q = xQ
	R = b
	goto i
et:
	xR = 605
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[20])))
	bD = Fn1361(m, TP)
	a = m.M
	if bD == 0 {
		goto eu
	}
	TQ = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[183])))
	TR = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	xT = *(*int32)(unsafe.Add(a, uint32(TR)+72))
	if xT == 0 {
		goto lu
	}
	TS = m.T0[xT].(func(*base.Module, int32, int32) int32)(m, bD, xS)
	a = m.M
	eb = TS
lv:
	if eb != 0 {
		goto lw
	}
	xU = 0
	S = xR
	T = cN
	U = bD
	V = xU
	W = b
	X = xU
	goto j
eu:
	v = xR
	w = cN
	x = 0
	y = b
	goto d
lu:
	TT = m.Env.PyObject_GetAttr(m, bD, xS)
	a = m.M
	eb = TT
	goto lv
lw:
	xV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < xV {
		goto ev
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = xW
	if xW != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ev:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fp = Fn1366(m, eb, c+68, -2147483648)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < xX {
		goto ew
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = xY
	if xY != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ew:
	if fp == 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fp
	cO = Fn1366(m, cN, c+68, -2147483647)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < xZ {
		goto ex
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = x0
	if x0 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ex:
	x1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < x1 {
		goto ey
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = x2
	if x2 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ey:
	if cO == 0 {
		A = 605
		B = 0
		C = b
		goto f
	}
	TU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	TV = m.G9
	TW = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[184])))
	if TU != TV {
		goto lx
	}
	TX = m.Env.PyDict_SetItem(m, b, x3, cO)
	a = m.M
	x4 = TX
ly:
	x5 = 0
	if x5 <= x4 {
		goto lz
	}
	g = 605
	h = cO
	i = x5
	j = b
	goto b
lx:
	TY = m.Env.PyObject_SetItem(m, b, x3, cO)
	a = m.M
	x4 = TY
	goto ly
lz:
	x6 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < x6 {
		goto ez
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = x7
	if x7 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ez:
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[175])))
	x8 = m.Env.PyObject_GetItem(m, b, T1)
	a = m.M
	if x8 != 0 {
		ec = x8
		goto eA
	}
	T2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[175])))
	x9 = Fn1361(m, T3)
	a = m.M
	if x9 != 0 {
		ec = x9
		goto eA
	}
	A = 606
	B = 0
	C = b
	goto f
eA:
	ya = 606
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[20])))
	bE = Fn1361(m, T5)
	a = m.M
	if bE == 0 {
		goto eB
	}
	T6 = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[185])))
	T7 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	if yc == 0 {
		goto lA
	}
	T8 = m.T0[yc].(func(*base.Module, int32, int32) int32)(m, bE, yb)
	a = m.M
	ed = T8
lB:
	if ed != 0 {
		goto lC
	}
	yd = 0
	Cq = yd
	Cr = bE
	Cs = yd
lD:
	l = ya
	n = Cq
	o = Cr
	p = Cs
	q = 0
	k = b
	r = ec
	goto c
eB:
	iO = 0
	Cq = iO
	Cr = iO
	Cs = iO
	goto lD
lA:
	T9 = m.Env.PyObject_GetAttr(m, bE, yb)
	a = m.M
	ed = T9
	goto lB
lC:
	ye = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ye {
		goto eC
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = yf
	if yf != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
eC:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fq = Fn1366(m, ed, c+68, -2147483648)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < yg {
		goto eD
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = yh
	if yh != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
eD:
	if fq == 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fq
	cP = Fn1366(m, ec, c+68, -2147483647)
	a = m.M
	yi = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < yi {
		goto eE
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = yj
	if yj != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
eE:
	yk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < yk {
		goto eF
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = yl
	if yl != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
eF:
	if cP == 0 {
		fU = ya
		goto q
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ub = m.G9
	Uc = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[186])))
	if Ua != Ub {
		goto lE
	}
	Ud = m.Env.PyDict_SetItem(m, b, ym, cP)
	a = m.M
	yn = Ud
lF:
	yo = 0
	if yo <= yn {
		goto lG
	}
	g = 606
	h = cP
	i = yo
	j = b
	goto b
q:
	A = fU
	B = 0
	C = b
	goto f
lE:
	Ue = m.Env.PyObject_SetItem(m, b, ym, cP)
	a = m.M
	yn = Ue
	goto lF
lG:
	yp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < yp {
		goto eG
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = yq
	if yq != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
eG:
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[175])))
	Uh = m.Env.PyObject_DelItem(m, b, Ug)
	a = m.M
	if -1 < Uh {
		goto lH
	}
	Ui = m.G1
	yr = 608
	Uj = m.G54
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)))
	Ul = m.Env.PyErr_ExceptionMatches(m, Uk)
	a = m.M
	if Ul == 0 {
		fU = yr
		goto q
	}
	gU = yr
	gV = Ui + 77248
	goto E
lH:
	ik = 0
	fr = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[187])))
	Un = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[33])))
	Uo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	Up = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[188])))
	bF = Fn1367(m, fr+671552, ik, Um, ik, Un, Uo, Up)
	a = m.M
	if bF == 0 {
		A = 610
		B = ik
		C = b
		goto f
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Us = m.G9
	Ut = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[189])))
	if Ur != Us {
		goto lI
	}
	Uu = m.Env.PyDict_SetItem(m, b, ys, bF)
	a = m.M
	yt = Uu
lJ:
	yu = 0
	if yu <= yt {
		goto lK
	}
	g = 610
	h = bF
	i = yu
	j = b
	goto b
lI:
	Uv = m.Env.PyObject_SetItem(m, b, ys, bF)
	a = m.M
	yt = Uv
	goto lJ
lK:
	yv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < yv {
		goto eH
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yw
	if yw != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
eH:
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[189])))
	yx = m.Env.PyObject_GetItem(m, b, Ux)
	a = m.M
	if yx != 0 {
		ee = yx
		goto eI
	}
	Uy = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[189])))
	yy = Fn1361(m, Uz)
	a = m.M
	if yy != 0 {
		ee = yy
		goto eI
	}
	A = 616
	B = 0
	C = b
	goto f
eI:
	yz = 0
	yA = 616
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[20])))
	bG = Fn1361(m, UB)
	a = m.M
	if bG == yz {
		goto eJ
	}
	UC = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[190])))
	UD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	yC = *(*int32)(unsafe.Add(a, uint32(UD)+72))
	if yC == 0 {
		goto lL
	}
	UE = m.T0[yC].(func(*base.Module, int32, int32) int32)(m, bG, yB)
	a = m.M
	ef = UE
lM:
	if ef != 0 {
		goto lN
	}
	Co = bG
lO:
	Cp = 0
	l = yA
	n = Co
	o = yz
	p = Cp
	q = ee
	k = b
	r = Cp
	goto c
eJ:
	Co = 0
	goto lO
lL:
	UF = m.Env.PyObject_GetAttr(m, bG, yB)
	a = m.M
	ef = UF
	goto lM
lN:
	yD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yD {
		goto eK
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yE
	if yE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eK:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fs = Fn1366(m, ef, c+68, -2147483648)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < yF {
		goto eL
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = yG
	if yG != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
eL:
	if fs == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fs
	cQ = Fn1366(m, ee, c+68, -2147483647)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < yH {
		goto eM
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = yI
	if yI != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
eM:
	yJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < yJ {
		goto eN
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = yK
	if yK != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
eN:
	if cQ == 0 {
		fU = yA
		goto q
	}
	UG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	UH = m.G9
	UI = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[191])))
	if UG != UH {
		goto lP
	}
	UJ = m.Env.PyDict_SetItem(m, b, yL, cQ)
	a = m.M
	yM = UJ
lQ:
	yN = 0
	if yN <= yM {
		goto lR
	}
	g = 616
	h = cQ
	i = yN
	j = b
	goto b
lP:
	UK = m.Env.PyObject_SetItem(m, b, yL, cQ)
	a = m.M
	yM = UK
	goto lQ
lR:
	yO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yO {
		goto eO
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yP
	if yP != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
eO:
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[189])))
	yQ = m.Env.PyObject_GetItem(m, b, UM)
	a = m.M
	if yQ != 0 {
		cR = yQ
		goto lS
	}
	UN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[189])))
	yR = Fn1361(m, UO)
	a = m.M
	if yR == 0 {
		goto eP
	}
	cR = yR
lS:
	yS = 617
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[20])))
	bH = Fn1361(m, UQ)
	a = m.M
	if bH == 0 {
		goto eQ
	}
	UR = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[192])))
	US = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(US)+72))
	if yU == 0 {
		goto lT
	}
	UT = m.T0[yU].(func(*base.Module, int32, int32) int32)(m, bH, yT)
	a = m.M
	eg = UT
lU:
	if eg != 0 {
		goto lV
	}
	yV = 0
	S = yS
	T = cR
	U = bH
	V = yV
	W = b
	X = yV
	goto j
eP:
	A = 617
	B = 0
	C = b
	goto f
eQ:
	v = yS
	w = cR
	x = 0
	y = b
	goto d
lT:
	UU = m.Env.PyObject_GetAttr(m, bH, yT)
	a = m.M
	eg = UU
	goto lU
lV:
	yW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yW {
		goto eR
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yX
	if yX != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eR:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	ft = Fn1366(m, eg, c+68, -2147483648)
	a = m.M
	yY = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < yY {
		goto eS
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = yZ
	if yZ != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
eS:
	if ft == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ft
	cS = Fn1366(m, cR, c+68, -2147483647)
	a = m.M
	y0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < y0 {
		goto eT
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = y1
	if y1 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
eT:
	y2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < y2 {
		goto eU
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = y3
	if y3 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eU:
	if cS == 0 {
		goto eP
	}
	UV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	UW = m.G9
	UX = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[193])))
	if UV != UW {
		goto lW
	}
	UY = m.Env.PyDict_SetItem(m, b, y4, cS)
	a = m.M
	y5 = UY
lX:
	y6 = 0
	if y6 <= y5 {
		goto lY
	}
	g = 617
	h = cS
	i = y6
	j = b
	goto b
lW:
	UZ = m.Env.PyObject_SetItem(m, b, y4, cS)
	a = m.M
	y5 = UZ
	goto lX
lY:
	y7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < y7 {
		goto eV
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = y8
	if y8 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eV:
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[189])))
	y9 = m.Env.PyObject_GetItem(m, b, U1)
	a = m.M
	if y9 != 0 {
		eh = y9
		goto eW
	}
	U2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[189])))
	za = Fn1361(m, U3)
	a = m.M
	if za != 0 {
		eh = za
		goto eW
	}
	A = 618
	B = 0
	C = b
	goto f
eW:
	zb = 618
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[20])))
	bI = Fn1361(m, U5)
	a = m.M
	if bI == 0 {
		goto eX
	}
	U6 = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[194])))
	U7 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(U7)+72))
	if zd == 0 {
		goto lZ
	}
	U8 = m.T0[zd].(func(*base.Module, int32, int32) int32)(m, bI, zc)
	a = m.M
	ei = U8
l0:
	if ei != 0 {
		goto l1
	}
	ze = 0
	Cl = ze
	Cm = bI
	Cn = ze
l2:
	l = zb
	n = Cl
	o = Cm
	p = Cn
	q = 0
	k = b
	r = eh
	goto c
eX:
	iN = 0
	Cl = iN
	Cm = iN
	Cn = iN
	goto l2
lZ:
	U9 = m.Env.PyObject_GetAttr(m, bI, zc)
	a = m.M
	ei = U9
	goto l0
l1:
	zf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zf {
		goto eY
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zg
	if zg != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eY:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fu = Fn1366(m, ei, c+68, -2147483648)
	a = m.M
	zh = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < zh {
		goto eZ
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = zi
	if zi != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
eZ:
	if fu == 0 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fu
	cT = Fn1366(m, eh, c+68, -2147483647)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < zj {
		goto e0
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = zk
	if zk != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
e0:
	zl = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < zl {
		goto e1
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = zm
	if zm != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
e1:
	if cT == 0 {
		fU = zb
		goto q
	}
	Va = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Vb = m.G9
	Vc = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[195])))
	if Va != Vb {
		goto l3
	}
	Vd = m.Env.PyDict_SetItem(m, b, zn, cT)
	a = m.M
	zo = Vd
l4:
	zp = 0
	if zp <= zo {
		goto l5
	}
	g = 618
	h = cT
	i = zp
	j = b
	goto b
l3:
	Ve = m.Env.PyObject_SetItem(m, b, zn, cT)
	a = m.M
	zo = Ve
	goto l4
l5:
	zq = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < zq {
		goto e2
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = zr
	if zr != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
e2:
	Vf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[189])))
	Vh = m.Env.PyObject_DelItem(m, b, Vg)
	a = m.M
	if -1 < Vh {
		goto l6
	}
	Vi = m.G1
	zs = 620
	Vj = m.G54
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)))
	Vl = m.Env.PyErr_ExceptionMatches(m, Vk)
	a = m.M
	if Vl == 0 {
		fU = zs
		goto q
	}
	gU = zs
	gV = Vi + 44140
	goto E
l6:
	zt = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[4])))
	Vn = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[91])))
	Vo = m.G8
	cU = Fn1365(m, Vo, Vn, Vm, b)
	a = m.M
	if cU == 0 {
		A = 365
		B = 0
		C = b
		goto f
	}
	Vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	zu = 0
	zv = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	Vr = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[91])))
	Vs = m.Env.PyDict_SetItem(m, Vq, Vr, cU)
	a = m.M
	if !(zu <= Vs) {
		g = 365
		h = cU
		i = zu
		j = b
		goto b
	}
	zw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < zw {
		goto e3
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = zx
	if zx != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
e3:
	zy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < zy {
		goto e4
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = zz
	if zz != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e4:
	il = 0
	fv = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[196])))
	Vu = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[33])))
	Vv = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	Vw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[197])))
	cV = Fn1367(m, fv+671568, il, Vt, il, Vu, Vv, Vw)
	a = m.M
	if cV == 0 {
		e = 1
		f = 623
		goto a
	}
	Vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	zA = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[1])))
	Vz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[196])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, cV)
	a = m.M
	if !(0 <= VA) {
		A = 623
		B = il
		C = cV
		goto f
	}
	zB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < zB {
		goto e5
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = zC
	if zC != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
e5:
	im = 0
	fw = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[198])))
	VC = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[33])))
	VD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	VE = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[199])))
	cW = Fn1367(m, fw+671584, im, VB, im, VC, VD, VE)
	a = m.M
	if cW == 0 {
		e = 1
		f = 644
		goto a
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	zD = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[1])))
	VH = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[198])))
	VI = m.Env.PyDict_SetItem(m, VG, VH, cW)
	a = m.M
	if !(0 <= VI) {
		A = 644
		B = im
		C = cW
		goto f
	}
	zE = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < zE {
		goto e6
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = zF
	if zF != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
e6:
	in = 0
	fx = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[200])))
	VK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[33])))
	VL = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	VM = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[201])))
	cX = Fn1367(m, fx+671600, in, VJ, in, VK, VL, VM)
	a = m.M
	if cX == 0 {
		e = 1
		f = 666
		goto a
	}
	VN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	zG = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[1])))
	VP = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[200])))
	VQ = m.Env.PyDict_SetItem(m, VO, VP, cX)
	a = m.M
	if !(0 <= VQ) {
		A = 666
		B = in
		C = cX
		goto f
	}
	zH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < zH {
		goto e7
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = zI
	if zI != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
e7:
	VR = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = VR
	aa = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if aa == 0 {
		e = 1
		f = 687
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zJ {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = zJ + 1
l7:
	E = Fn1362(m, aa)
	a = m.M
	if E == 0 {
		g = 687
		h = aa
		i = 0
		j = aa
		goto b
	}
	zK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zK {
		goto e8
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zL
	if zL != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
e8:
	N = Fn1363(m, E)
	a = m.M
	if N == 0 {
		gM = 0
		l = 687
		n = gM
		o = gM
		p = gM
		q = gM
		k = aa
		r = E
		goto c
	}
	fy = 687
	io = 0
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[202])))
	VS = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[33])))
	z = Fn1364(m, N, E, zN, zN, VS, io)
	a = m.M
	if z == io {
		Du = fy
		Dv = N
		Dw = io
		Dx = aa
		Dy = E
		goto X
	}
	if E == aa {
		goto l8
	}
	zO = 0
	VT = m.G1
	VU = m.Env.PyDict_SetItemString(m, z, VT+106098, aa)
	a = m.M
	if VU < zO {
		bT = fy
		bU = N
		bV = zO
		bW = z
		bX = aa
		bY = E
		goto p
	}
l8:
	zP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < zP {
		goto e9
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = zQ
	if zQ != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
e9:
	ip = 0
	ad = m.Env.PyList_New(m, ip)
	a = m.M
	if ad == 0 {
		bT = fy
		bU = N
		bV = ip
		bW = z
		bX = 0
		bY = E
		goto p
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		Ck = ip
		goto fa
	}
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[203])))
	VX = m.G5
	VY = m.Env.PyDict_SetItem(m, at, VW, VX)
	a = m.M
	if VY < 0 {
		goto s
	}
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[48])))
	V1 = m.G5
	V2 = m.Env.PyDict_SetItem(m, at, V0, V1)
	a = m.M
	if V2 < 0 {
		goto s
	}
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[50])))
	V5 = m.G30
	V6 = m.Env.PyDict_SetItem(m, at, V4, V5)
	a = m.M
	if V6 < 0 {
		goto s
	}
	fz = m.G1
	iq = 0
	V7 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[204])))
	V8 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[33])))
	V9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	Wa = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[205])))
	au = Fn1367(m, fz+671616, iq, V7, iq, V8, V9, Wa)
	a = m.M
	if au == iq {
		goto s
	}
	Wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	Wc = m.Env.PyList_Append(m, ad, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+68)) = at
	fA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fA {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fA + 1
	if fA == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fA
	if fA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	Wd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	We = m.G9
	Wf = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[53])))
	if Wd != We {
		goto l9
	}
	Wg = m.Env.PyDict_SetItem(m, z, zR, au)
	a = m.M
	zS = Wg
ma:
	zT = 0
	if zT <= zS {
		goto mb
	}
	G = 688
	F = N
	H = zT
	I = au
	J = z
	K = ad
	L = E
	goto h
fa:
	G = 688
	F = N
	H = Ck
	I = 0
	J = z
	K = ad
	L = E
	goto h
s:
	Ck = at
	goto fa
l9:
	Wh = m.Env.PyObject_SetItem(m, z, zR, au)
	a = m.M
	zS = Wh
	goto ma
mb:
	zU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zU {
		goto fb
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zV
	if zV != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fb:
	ir = 0
	fB = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[206])))
	Wj = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[33])))
	Wk = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	Wl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[207])))
	bJ = Fn1367(m, fB+671632, ir, Wi, ir, Wj, Wk, Wl)
	a = m.M
	if bJ == 0 {
		G = 698
		F = N
		H = ir
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	Wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Wn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Wo = m.G9
	Wp = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[208])))
	if Wn != Wo {
		goto mc
	}
	Wq = m.Env.PyDict_SetItem(m, z, zW, bJ)
	a = m.M
	zX = Wq
md:
	zY = 0
	if zY <= zX {
		goto me
	}
	G = 698
	F = N
	H = zY
	I = bJ
	J = z
	K = ad
	L = E
	goto h
mc:
	Wr = m.Env.PyObject_SetItem(m, z, zW, bJ)
	a = m.M
	zX = Wr
	goto md
me:
	zZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zZ {
		goto fc
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = z0
	if z0 != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fc:
	is = 0
	fC = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[209])))
	Wt = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[33])))
	Wu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	Wv = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[210])))
	bK = Fn1367(m, fC+671648, is, Ws, is, Wt, Wu, Wv)
	a = m.M
	if bK == 0 {
		G = 709
		F = N
		H = is
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	Ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	Wx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Wy = m.G9
	Wz = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[211])))
	if Wx != Wy {
		goto mf
	}
	WA = m.Env.PyDict_SetItem(m, z, z1, bK)
	a = m.M
	z2 = WA
mg:
	z3 = 0
	if z3 <= z2 {
		goto mh
	}
	G = 709
	F = N
	H = z3
	I = bK
	J = z
	K = ad
	L = E
	goto h
mf:
	WB = m.Env.PyObject_SetItem(m, z, z1, bK)
	a = m.M
	z2 = WB
	goto mg
mh:
	z4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < z4 {
		goto fd
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = z5
	if z5 != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fd:
	it = 0
	fD = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[212])))
	WD = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[33])))
	WE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	WF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[213])))
	bL = Fn1367(m, fD+671664, it, WC, it, WD, WE, WF)
	a = m.M
	if bL == 0 {
		G = 719
		F = N
		H = it
		I = 0
		J = z
		K = ad
		L = E
		goto h
	}
	WG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	WH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	WI = m.G9
	WJ = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[214])))
	if WH != WI {
		goto mi
	}
	WK = m.Env.PyDict_SetItem(m, z, z6, bL)
	a = m.M
	z7 = WK
mj:
	z8 = 0
	if z8 <= z7 {
		goto mk
	}
	G = 719
	F = N
	H = z8
	I = bL
	J = z
	K = ad
	L = E
	goto h
mi:
	WL = m.Env.PyObject_SetItem(m, z, z6, bL)
	a = m.M
	z7 = WL
	goto mj
mk:
	z9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < z9 {
		goto fe
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Aa
	if Aa != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
fe:
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[202])))
	bM = Fn1365(m, N, WN, E, z)
	a = m.M
	if bM == 0 {
		bT = fy
		bU = N
		bV = 0
		bW = z
		bX = ad
		bY = E
		goto p
	}
	WO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Fn1371(m, ad, bM)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Ab {
		goto ff
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Ac
	if Ac != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ff:
	Ad = 0
	Ae = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[1])))
	WQ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[202])))
	WR = m.Env.PyDict_SetItem(m, WP, WQ, bM)
	a = m.M
	if !(Ad <= WR) {
		G = fy
		F = N
		H = Ad
		I = bM
		J = z
		K = 0
		L = E
		goto h
	}
	Af = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Af {
		goto fg
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Ag
	if Ag != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
fg:
	Ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Ah {
		goto fh
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Ai
	if Ai != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fh:
	Aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Aj {
		goto fi
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Ak
	if Ak != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
fi:
	Al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Al {
		goto fj
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Am
	if Am != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
fj:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		e = 1
		f = 725
		goto a
	}
	An = 0
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[48])))
	WU = m.G5
	WV = m.Env.PyDict_SetItem(m, bN, WT, WU)
	a = m.M
	if WV < An {
		Ci = An
		goto fk
	}
	gN = 0
	fE = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[215])))
	WX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[33])))
	WY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	WZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[216])))
	bO = Fn1367(m, fE+671680, gN, WW, gN, WX, WY, WZ)
	a = m.M
	if bO == gN {
		Ci = gN
		goto fk
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = bN
	fF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fF + 1
	if fF == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fF
	if fF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
H:
	Ao = 0
	Ap = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[1])))
	W2 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[215])))
	W3 = m.Env.PyDict_SetItem(m, W1, W2, bO)
	a = m.M
	if Ao <= W3 {
		goto ml
	}
	g = 725
	h = bO
	i = Ao
	j = 0
	goto b
fk:
	Cj = 0
	f6 = 725
	f7 = Cj
	f8 = Ci
	f9 = Cj
	ga = bN
	goto W
ml:
	Aq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Aq {
		goto fl
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Ar
	if Ar != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
fl:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		e = 1
		f = 733
		goto a
	}
	As = 0
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[48])))
	W6 = m.G5
	W7 = m.Env.PyDict_SetItem(m, aB, W5, W6)
	a = m.M
	if W7 < As {
		iM = As
		goto I
	}
	At = 0
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[217])))
	Xa = m.G30
	Xb = m.Env.PyDict_SetItem(m, aB, W9, Xa)
	a = m.M
	if Xb < At {
		iM = At
		goto I
	}
	gO = 0
	fG = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[27])))
	Xd = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[33])))
	Xe = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[218])))
	bP = Fn1367(m, fG+671696, gO, Xc, gO, Xd, Xe, Xf)
	a = m.M
	if bP == gO {
		iM = gO
		goto I
	}
	Xg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = aB
	fH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fH {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH + 1
	if fH == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	Au = 0
	Av = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[1])))
	Xi = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[27])))
	Xj = m.Env.PyDict_SetItem(m, Xh, Xi, bP)
	a = m.M
	if Au <= Xj {
		goto mm
	}
	ai = 733
	aj = Au
	ak = bP
m:
	Ch = 0
	f6 = ai
	f7 = Ch
	f8 = aj
	f9 = Ch
	ga = ak
	goto W
I:
	g = 733
	h = aB
	i = iM
	j = 0
	goto b
mm:
	Aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Aw {
		goto fm
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Ax
	if Ax != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
fm:
	iu = 0
	fI = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[219])))
	Xl = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[33])))
	Xm = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	Xn = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[220])))
	cY = Fn1367(m, fI+671712, iu, Xk, iu, Xl, Xm, Xn)
	a = m.M
	if cY == 0 {
		e = 1
		f = 889
		goto a
	}
	Xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	Ay = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[1])))
	Xq = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[219])))
	Xr = m.Env.PyDict_SetItem(m, Xp, Xq, cY)
	a = m.M
	if !(0 <= Xr) {
		ai = 889
		aj = iu
		ak = cY
		goto m
	}
	Az = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Az {
		goto fn
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = AA
	if AA != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
fn:
	iv = 0
	fJ = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[221])))
	Xt = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[33])))
	Xu = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Xv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[222])))
	cZ = Fn1367(m, fJ+671728, iv, Xs, iv, Xt, Xu, Xv)
	a = m.M
	if cZ == 0 {
		e = 1
		f = 919
		goto a
	}
	Xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	AB = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	Xy = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[221])))
	Xz = m.Env.PyDict_SetItem(m, Xx, Xy, cZ)
	a = m.M
	if !(0 <= Xz) {
		ai = 919
		aj = iv
		ak = cZ
		goto m
	}
	AC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < AC {
		goto fo
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = AD
	if AD != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
fo:
	iw = 0
	fK = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[28])))
	XB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[33])))
	XC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	XD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[223])))
	c0 = Fn1367(m, fK+671744, iw, XA, iw, XB, XC, XD)
	a = m.M
	if c0 == 0 {
		e = 1
		f = 931
		goto a
	}
	XE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	AE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	XG = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[28])))
	XH = m.Env.PyDict_SetItem(m, XF, XG, c0)
	a = m.M
	if !(0 <= XH) {
		ai = 931
		aj = iw
		ak = c0
		goto m
	}
	AF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < AF {
		goto fp
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = AG
	if AG != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
fp:
	gP = 0
	fL = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[224])))
	XJ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[33])))
	XK = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[225])))
	an = Fn1367(m, fL+671760, gP, XI, gP, XJ, XK, XL)
	a = m.M
	if an == 0 {
		e = 1
		f = 943
		goto a
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[59])))
	AH = 0
	AI = m.Env.PyObject_CallObject(m, XO, AH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = AI
	if AI == AH {
		Cg = gP
		goto fq
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[26])))
	bQ = Fn1361(m, XQ)
	a = m.M
	if bQ != 0 {
		goto mn
	}
	ai = 944
	aj = gP
	ak = an
	goto m
fq:
	ai = 943
	aj = Cg
	ak = an
	goto m
mn:
	XR = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[34])))
	XS = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	AK = *(*int32)(unsafe.Add(a, uint32(XS)+72))
	if AK == 0 {
		goto mo
	}
	XT = m.T0[AK].(func(*base.Module, int32, int32) int32)(m, bQ, AJ)
	a = m.M
	ix = XT
mp:
	if ix != 0 {
		goto mq
	}
	iy = 0
	bT = 944
	bU = bQ
	bV = iy
	bW = iy
	bX = iy
	bY = an
	goto p
mo:
	XU = m.Env.PyObject_GetAttr(m, bQ, AJ)
	a = m.M
	ix = XU
	goto mp
mq:
	AL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < AL {
		goto fr
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = AM
	if AM != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fr:
	XV = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, uint32(XV)+8)) = ix
	XW = m.G2
	*(*int32)(unsafe.Add(a, uint32(an)+72)) = XW + 660
	AN = 0
	AO = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[1])))
	XY = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[224])))
	XZ = m.Env.PyDict_SetItem(m, XX, XY, an)
	a = m.M
	if XZ < AN {
		Cg = AN
		goto fq
	}
	AP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < AP {
		goto fs
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = AQ
	if AQ != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
fs:
	iz = 0
	fM = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[30])))
	X1 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[33])))
	X2 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	X3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[226])))
	c1 = Fn1367(m, fM+671776, iz, X0, iz, X1, X2, X3)
	a = m.M
	if c1 == 0 {
		e = 1
		f = 1122
		goto a
	}
	X4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	AR = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	X6 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[30])))
	X7 = m.Env.PyDict_SetItem(m, X5, X6, c1)
	a = m.M
	if !(0 <= X7) {
		ai = 1122
		aj = iz
		ak = c1
		goto m
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < AS {
		goto ft
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = AT
	if AT != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ft:
	iA = 0
	fN = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[29])))
	X9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[33])))
	Ya = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[1])))
	Yb = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[227])))
	c2 = Fn1367(m, fN+671792, iA, X8, iA, X9, Ya, Yb)
	a = m.M
	if c2 == 0 {
		e = 1
		f = 1150
		goto a
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	AU = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	Ye = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[29])))
	Yf = m.Env.PyDict_SetItem(m, Yd, Ye, c2)
	a = m.M
	if !(0 <= Yf) {
		ai = 1150
		aj = iA
		ak = c2
		goto m
	}
	AV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < AV {
		goto fu
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = AW
	if AW != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fu:
	iB = 0
	fO = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[228])))
	Yh = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[33])))
	Yi = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[229])))
	c3 = Fn1367(m, fO+671808, iB, Yg, iB, Yh, Yi, Yj)
	a = m.M
	if c3 == 0 {
		e = 1
		f = 1161
		goto a
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	AX = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[1])))
	Ym = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[228])))
	Yn = m.Env.PyDict_SetItem(m, Yl, Ym, c3)
	a = m.M
	if !(0 <= Yn) {
		ai = 1161
		aj = iB
		ak = c3
		goto m
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < AY {
		goto fv
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = AZ
	if AZ != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fv:
	gQ = 0
	fP = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[230])))
	Yp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	Yq = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[231])))
	c4 = Fn1367(m, fP+671824, gQ, Yo, gQ, Yp, Yq, Yr)
	a = m.M
	if c4 == 0 {
		e = 1
		f = 1171
		goto a
	}
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	A0 = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[1])))
	Yu = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[230])))
	Yv = m.Env.PyDict_SetItem(m, Yt, Yu, c4)
	a = m.M
	if !(0 <= Yv) {
		ai = 1171
		aj = gQ
		ak = c4
		goto m
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < A1 {
		goto fw
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = A2
	if A2 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fw:
	Yw = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[232])))
	Yx = m.G8
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+4))
	A4 = *(*int32)(unsafe.Add(a, uint32(Yy)+72))
	if A4 == 0 {
		goto mr
	}
	Yz = m.G8
	YA = m.T0[A4].(func(*base.Module, int32, int32) int32)(m, Yz, A3)
	a = m.M
	aC = YA
ms:
	if aC != 0 {
		goto mt
	}
	e = 1
	f = 1185
	goto a
mr:
	YB = m.G8
	YC = m.Env.PyObject_GetAttr(m, YB, A3)
	a = m.M
	aC = YC
	goto ms
mt:
	A5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	YD = m.G9
	YE = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[233])))
	if A5 == YD {
		goto mu
	}
	YF = m.G28
	if A5 != YF {
		goto mv
	}
mu:
	YG = Fn1373(m, aC, A6)
	a = m.M
	aD = YG
mw:
	if aD == 0 {
		Ce = gQ
		Cf = aC
		goto fx
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < A7 {
		goto fy
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = A8
	if A8 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
fy:
	YI = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[234])))
	YJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(YJ)+72))
	if Ba == 0 {
		goto mx
	}
	YK = m.T0[Ba].(func(*base.Module, int32, int32) int32)(m, aD, A9)
	a = m.M
	c5 = YK
my:
	if c5 != 0 {
		goto mz
	}
	Bb = 0
	iC = 1185
	iD = Bb
	iE = aD
	iF = Bb
fz:
	Bu = 0
	g1 = iC
	g2 = Bu
	g3 = iD
	g4 = Bu
	g5 = iE
	g6 = iF
	goto gp
mv:
	YH = m.Env.PyObject_GetItem(m, aC, A6)
	a = m.M
	aD = YH
	goto mw
fx:
	ai = 1185
	aj = Ce
	ak = Cf
	goto m
mx:
	YL = m.Env.PyObject_GetAttr(m, aD, A9)
	a = m.M
	c5 = YL
	goto my
mA:
	Bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Bv {
		goto fA
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Bw
	if Bw != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fA:
	ar = Fn1363(m, ah)
	a = m.M
	if ar != 0 {
		goto mB
	}
	Bx = 0
	Bz = Bx
	BA = Bx
mC:
	G = 1212
	F = ah
	H = 0
	I = 0
	J = Bz
	K = BA
	L = ab
	goto h
mz:
	Bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bc {
		goto fB
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Bd
	if Bd != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
fB:
	Be = 0
	Bf = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[235])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, c5)
	a = m.M
	if YO < Be {
		Ce = Be
		Cf = c5
		goto fx
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Bg {
		goto fC
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bh
	if Bh != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fC:
	gR = 0
	fQ = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[236])))
	YQ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33])))
	YR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	YS = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[237])))
	c6 = Fn1367(m, fQ+671840, gR, YP, gR, YQ, YR, YS)
	a = m.M
	if c6 == 0 {
		e = 1
		f = 1188
		goto a
	}
	YT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	Bi = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[1])))
	YV = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[236])))
	YW = m.Env.PyDict_SetItem(m, YU, YV, c6)
	a = m.M
	if !(0 <= YW) {
		ai = 1188
		aj = gR
		ak = c6
		goto m
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Bj {
		goto fD
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Bk
	if Bk != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fD:
	YX = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[20])))
	bR = Fn1361(m, YY)
	a = m.M
	if bR == 0 {
		e = 1
		f = 1212
		goto a
	}
	YZ = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[238])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	Bm = *(*int32)(unsafe.Add(a, uint32(Y0)+72))
	if Bm == 0 {
		goto mD
	}
	Y1 = m.T0[Bm].(func(*base.Module, int32, int32) int32)(m, bR, Bl)
	a = m.M
	c7 = Y1
mE:
	if c7 != 0 {
		goto mF
	}
	ai = 1212
	aj = gR
	ak = bR
	goto m
mD:
	Y2 = m.Env.PyObject_GetAttr(m, bR, Bl)
	a = m.M
	c7 = Y2
	goto mE
mF:
	Bn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Bn {
		goto fE
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Bo
	if Bo != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c7
	Bp = 1212
	Bq = 0
	ab = m.Env.PyTuple_FromArray(m, c+64, int32(1))
	a = m.M
	if ab == 0 {
		iC = Bp
		iD = Bq
		iE = c7
		iF = 0
		goto fz
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Br {
		goto fF
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Bs
	if Bs != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
fF:
	Bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Bt {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = Bt + 1
mG:
	ah = Fn1362(m, ab)
	a = m.M
	if ah != 0 {
		goto mA
	}
	iC = Bp
	iD = Bq
	iE = ab
	iF = ab
	goto fz
mH:
	if ah == ab {
		goto mI
	}
	BB = 0
	Y5 = m.G1
	Y6 = m.Env.PyDict_SetItemString(m, ac, Y5+106098, ab)
	a = m.M
	if Y6 < BB {
		B9 = BB
		Ca = ab
		goto fG
	}
mI:
	BC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < BC {
		goto fH
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = BD
	if BD != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fH:
	BE = 1214
	iH = 0
	fR = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[239])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[33])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[1])))
	Za = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[240])))
	bS = Fn1367(m, fR+671856, iH, Y7, iH, Y8, Y9, Za)
	a = m.M
	if bS != 0 {
		goto mJ
	}
	B6 = BE
	B7 = 0
	B8 = iH
mK:
	G = B6
	F = ah
	H = B7
	I = ac
	J = ar
	K = B8
	L = 0
	goto h
mB:
	iG = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[241])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[33])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[242])))
	ac = Fn1364(m, ar, ah, By, By, Y3, Y4)
	a = m.M
	if ac != 0 {
		goto mH
	}
	Bz = ar
	BA = 0
	goto mC
fI:
	G = 1212
	F = ah
	H = Cb
	I = ac
	J = ar
	K = Cc
	L = Cd
	goto h
fG:
	Cb = 0
	Cc = B9
	Cd = Ca
	goto fI
mJ:
	Zb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	Zc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Zd = m.G9
	Ze = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[53])))
	if Zc != Zd {
		goto mL
	}
	Zf = m.Env.PyDict_SetItem(m, ac, BF, bS)
	a = m.M
	BG = Zf
mM:
	BH = 0
	if BG < BH {
		iJ = BE
		iK = BH
		iL = bS
		goto K
	}
	BI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < BI {
		goto fJ
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = BJ
	if BJ != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
fJ:
	gS = 1217
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto mN
	}
	BK = 0
	B6 = gS
	B7 = BK
	B8 = BK
	goto mK
mL:
	Zg = m.Env.PyObject_SetItem(m, ac, BF, bS)
	a = m.M
	BG = Zg
	goto mM
K:
	G = iJ
	F = ah
	H = 0
	I = ac
	J = ar
	K = iK
	L = iL
	goto h
mN:
	BL = 0
	BM = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[243])))
	Zi = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[244])))
	Zj = m.Env.PyDict_SetItem(m, aE, Zh, Zi)
	a = m.M
	if Zj < BL {
		iJ = gS
		iK = BL
		iL = aE
		goto K
	}
	gT = 0
	fS = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[245])))
	Zl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[33])))
	Zm = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Zn = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[246])))
	aF = Fn1367(m, fS+671872, gT, Zk, gT, Zl, Zm, Zn)
	a = m.M
	if aF == gT {
		iJ = gS
		iK = gT
		iL = aE
		goto K
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fT {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT + 1
	if fT == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT
	if fT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
L:
	Zp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Zq = m.G9
	Zr = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[247])))
	if Zp != Zq {
		goto mO
	}
	Zs = m.Env.PyDict_SetItem(m, ac, BN, aF)
	a = m.M
	BO = Zs
mP:
	BP = 0
	if BP <= BO {
		goto mQ
	}
	G = gS
	F = ah
	H = 0
	I = ac
	J = ar
	K = aF
	L = BP
	goto h
mO:
	Zt = m.Env.PyObject_SetItem(m, ac, BN, aF)
	a = m.M
	BO = Zt
	goto mP
mQ:
	BQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < BQ {
		goto fK
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = BR
	if BR != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
fK:
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[241])))
	c8 = Fn1365(m, ar, Zv, ah, ac)
	a = m.M
	if c8 == 0 {
		iI = 0
		Cb = iI
		Cc = iI
		Cd = iI
		goto fI
	}
	Zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	BS = 0
	BT = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	Zy = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[241])))
	Zz = m.Env.PyDict_SetItem(m, Zx, Zy, c8)
	a = m.M
	if Zz < BS {
		B9 = c8
		Ca = BS
		goto fG
	}
	BU = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < BU {
		goto fL
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = BV
	if BV != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fL:
	BW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < BW {
		goto fM
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = BX
	if BX != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
fM:
	BY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < BY {
		goto fN
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = BZ
	if BZ != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fN:
	B0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B0 {
		goto fO
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = B1
	if B1 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fO:
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		goto g
	}
	B2 = 0
	B3 = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[1])))
	ZB = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[248])))
	ZC = m.Env.PyDict_SetItem(m, ZA, ZB, ej)
	a = m.M
	if !(B2 <= ZC) {
		g = 1
		h = ej
		i = B2
		j = 0
		goto b
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < B4 {
		goto o
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = B5
	if B5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	goto o
fT:
	ZO = m.Env.PyErr_Occurred(m)
	a = m.M
	if ZO != 0 {
		goto o
	}
	ZP = m.G1
	ZQ = m.G3
	ZR = *(*int32)(unsafe.Add(a, uint32(ZQ)))
	m.Env.PyErr_SetString(m, ZR, ZP+93816)
	a = m.M
	goto o
fV:
	DW = 0
	goto fW
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, r, s, v, t, W, X, d, k, Y, Z, aa, l int32
	var w, f, x, n, y, ab, z, A, g, ac, o, ad, ae, af, B, C int32
	var ag, D, E, F, G, H, e, I, ah, h, ai, aj, ak, al, am, p int32
	var J, K, i, L, N, O, P, Q, R, c, q, S, T, j int32
	var an int64
	_, _, _ = aa, ac, af
	u = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	V = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111905
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125401
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+124823, b)
	a = m.M
a:
	H = m.G1
	Fn1374(m, H+111774, 526, H+2848)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		j = c
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
h:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = Q
	goto b
d:
	L = m.G1
	Fn1374(m, L+111774, 526, L+2848)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = 0
	if O != 0 {
		c = P
		goto b
	}
	Q = P
	R = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
m:
	ah = m.G2
	h = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	p = Fn1568(m, ai, ah+684, aj, e, ak, al, am)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		c = p
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K == 0 {
		Q = p
		R = e
		goto h
	}
	c = p
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		e = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	if y < 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab != 12 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+926532+A<<2)+2528))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ac = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	W = m.G1
	X = Fn1500(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+111905, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 111905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124823, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn10237(m *base.Module, l0 int32) int32 {
	a := m.M
	var m6, k, m7, ed, m8, m9, na, ee, ef, cD, cX, eg, eh, ei, ej, ek int32
	var el, cY, nb, nc, nd, ne, cZ, em, c0, en, nf, eo, c1, ng, ep, nh int32
	var eq, er, es, et, eu, ev, ew, c2, ai, bI, ex, ey, c3, ni, nj, bv int32
	var cE, bg, nk, nl, ez, eA, nm, eB, eC, c4, bJ, nn, no, c5, cF, c6 int32
	var c7, cG, cH, c8, c9, cI, da, np, nq, eD, eE, cJ, nr, cK, eF, eG int32
	var ns, eH, eI, db, cL, eJ, nt, eK, eL, dc, dd, eM, eN, eO, eP, eQ int32
	var de, df, nu, nv, nw, eR, bK, nx, eS, ny, eT, eU, nz, eV, nA, eW int32
	var bL, eX, eY, eZ, e0, nB, nC, dg, nD, nE, nF, e1, e2, e3, e4, e5 int32
	var e6, e7, nG, nH, nI, dh, nJ, e8, nK, nL, nM, di, nN, nO, nP, nQ int32
	var dj, nR, nS, e9, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, bh, dk, og, oh, oi int32
	var oj, bM, ok, ol, bw, fa, om, on, oo, fb, fc, fd, bx, op, oq, by int32
	var fe, or, os, ot, ff, fg, fh, dl, ou, ov, fi, ow, bi, fj, ox, fk int32
	var bz, fl, oy, oz, oA, fm, fn, fo, fp, dm, oB, oC, fq, oD, bj, fr int32
	var oE, fs, bA, ft, oF, oG, oH, fu, fv, fw, fx, dn, do, oI, fy, oJ int32
	var X, fz, bN, oK, fA, oL, oM, oN, ax, oO, oP, oQ, oR, fB, oS, oT int32
	var fC, fD, fE, fF, fG, dp, bO, oU, oV, oW, oX, ay, oY, oZ, o0, o1 int32
	var fH, o2, o3, fI, fJ, fK, fL, fM, o4, o5, fN, o6, bk, o7, fO, fP int32
	var o8, o9, pa, fQ, fR, fS, fT, pb, pc, az, dq, dr, pd, pe, aA, fU int32
	var pf, fV, pg, fW, ph, pi, bl, fX, fY, Y, fZ, f0, f1, f2, f3, u int32
	var f4, f5, f6, bB, ds, z, dt, f7, pj, pk, n, f8, pl, pm, f9, ga int32
	var gb, E, du, bP, pn, po, pp, pq, aB, pr, ps, pt, pu, gc, pv, pw int32
	var gd, ge, gf, dv, bQ, px, py, pz, pA, ao, pB, pC, pD, pE, pF, gg int32
	var pG, pH, gh, gi, gj, dw, bR, pI, pJ, pK, pL, aC, pM, pN, pO, pP int32
	var gk, pQ, pR, gl, gm, gn, gp, bS, pS, pT, pU, pV, aD, pW, pX, pY int32
	var pZ, gq, p0, p1, gr, gs, gt, dx, bT, p2, p3, p4, p5, aE, p6, p7 int32
	var p8, p9, gu, qa, qb, gv, gw, gx, dy, bU, qc, qd, qe, qf, aF, qg int32
	var qh, qi, qj, gy, qk, ql, gz, gA, gB, qm, qn, aG, qo, gC, gD, gE int32
	var gF, qp, qq, qr, gG, gH, gI, gJ, gK, gL, gM, gN, qs, qt, aH, qu int32
	var gO, qv, gP, qw, qx, bm, gQ, gR, Z, gS, gT, gU, gV, cM, v, gW int32
	var gX, gY, dz, A, dA, gZ, qy, qz, o, g0, qA, qB, g1, g2, g3, F int32
	var g4, bV, dB, qC, qD, qE, qF, aI, qG, qH, qI, qJ, g5, qK, qL, g6 int32
	var g7, g8, g9, cN, bW, qM, qN, qO, qP, ap, qQ, qR, qS, qT, qU, ha int32
	var qV, qW, hb, hc, hd, he, cO, bX, qX, qY, qZ, q0, aJ, q1, q2, q3 int32
	var q4, hf, q5, q6, hg, hh, hi, hj, cP, bY, q7, q8, q9, ra, aK, rb int32
	var rc, rd, re, hk, rf, rg, hl, hm, hn, ho, cQ, bZ, rh, ri, rj, rk int32
	var aL, rl, rm, rn, ro, hp, rp, rq, hq, hr, hs, ht, dC, b0, rr, rs int32
	var rt, ru, aM, rv, rw, rx, ry, hu, rz, rA, hv, hw, hx, rB, rC, aN int32
	var rD, hy, hz, hA, rE, rF, rG, hB, hC, hD, hE, hF, hG, hH, hI, rH int32
	var rI, aO, rJ, rK, aP, rL, hJ, rM, hK, rN, rO, bn, hL, hM, aa, hN int32
	var hO, hP, hQ, hR, dD, t, hS, hT, x, dE, hU, rP, rQ, i, rR, rS int32
	var hV, hW, hX, C, b1, hY, rT, rU, rV, rW, aq, rX, rY, dF, hZ, rZ int32
	var r0, r1, h0, r2, r3, h1, h2, h3, b2, h4, r4, r5, r6, r7, ar, r8 int32
	var r9, sa, sb, sc, h5, sd, se, h6, h7, h8, b3, sf, sg, sh, si, aQ int32
	var sj, sk, sl, sm, h9, sn, so, ia, ib, ic, b4, sp, sq, sr, ss, aR int32
	var st, su, sv, sw, id, sx, sy, ie, ig, ih, b5, ii, sz, sA, sB, sC int32
	var as, sD, sE, dG, ij, sF, sG, sH, ik, sI, sJ, il, im, in, b6, io int32
	var sK, sL, sM, sN, aS, sO, sP, sQ, sR, ip, sS, sT, iq, ir, is, b7 int32
	var it, sU, sV, sW, sX, aT, sY, sZ, s0, s1, iu, s2, s3, iv, iw, ix int32
	var s4, s5, aU, s6, iy, iz, iA, iB, s7, s8, s9, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, ta, tb, aV, iK, tc, td, aW, te, iL, tf, iM, tg, th int32
	var bo, iN, iO, iP, ab, iQ, iR, iS, iT, iU, iV, iW, w, iX, iY, B int32
	var dH, iZ, ti, tj, p, i0, tk, tl, i1, i2, dI, dJ, G, dK, b8, tm int32
	var tn, to, tp, at, tq, tr, dL, i3, ts, tt, tu, i4, tv, tw, i5, i6 int32
	var i7, dM, b9, tx, ty, tz, tA, au, tB, tC, tD, tE, tF, i8, tG, tH int32
	var i9, ja, jb, dN, ca, tI, tJ, tK, tL, aX, tM, tN, tO, tP, jc, tQ int32
	var tR, jd, je, jf, jg, cb, tS, tT, tU, tV, aY, tW, tX, tY, tZ, jh int32
	var t0, t1, ji, jj, jk, dO, cc, t2, t3, t4, t5, aZ, t6, t7, t8, t9 int32
	var jl, ua, ub, jm, jn, jo, dP, cd, uc, ud, ue, uf, a0, ug, uh, ui int32
	var uj, jp, uk, ul, jq, jr, js, um, un, a1, uo, jt, ju, jv, jw, up int32
	var uq, ur, jx, jy, jz, jA, jB, jC, jD, jE, us, ut, bC, ac, jF, jG int32
	var jH, S, jI, jJ, jK, bD, dQ, ag, dR, jL, uu, uv, D, jM, uw, ux int32
	var jN, jO, jP, aj, dS, ce, uy, uz, uA, uB, an, uC, uD, uE, dT, jQ int32
	var uF, uG, uH, jR, uI, uJ, jS, jT, jU, dU, cf, uK, uL, uM, uN, av int32
	var uO, uP, uQ, uR, uS, jV, uT, uU, jW, jX, jY, uV, uW, a2, uX, jZ int32
	var j0, j1, j2, uY, uZ, u0, j3, j4, j5, j6, j7, j8, j9, ka, u1, u2 int32
	var a3, u3, kb, u4, kc, u5, u6, bp, kd, ke, ad, kf, kg, kh, cR, ae int32
	var ki, kj, kk, ah, kl, dV, km, kn, u7, y, ko, u8, u9, kp, kq, va int32
	var vb, kr, ks, kt, vc, vd, ku, ve, vf, kv, kw, kx, vg, vh, ky, vi int32
	var vj, kz, kA, kB, vk, vl, kC, vm, vn, kD, kE, kF, vo, vp, kG, vq int32
	var vr, bq, vs, kH, kI, vt, vu, vv, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var vw, vx, a4, vy, kR, vz, kS, vA, vB, br, kT, kU, kV, af, kW, kX int32
	var kY, dW, j, kZ, k0, l, dX, k1, vC, vD, h, k2, vE, vF, k3, k4 int32
	var dY, k5, q, dZ, cg, vG, vH, vI, vJ, a5, vK, vL, vM, vN, k6, vO int32
	var vP, k7, k8, k9, d0, ch, vQ, vR, vS, vT, aw, vU, vV, vW, vX, vY int32
	var la, vZ, v0, lb, lc, ld, le, ci, v1, v2, v3, v4, a6, v5, v6, v7 int32
	var v8, lf, v9, wa, lg, lh, li, lj, cj, wb, wc, wd, we, a7, wf, wg int32
	var wh, wi, lk, wj, wk, ll, lm, ln, lo, ck, wl, wm, wn, wo, a8, wp int32
	var wq, wr, ws, lp, wt, wu, lq, lr, ls, lt, cl, wv, ww, wx, wy, a9 int32
	var wz, wA, wB, wC, lu, wD, wE, lv, lw, lx, ly, cm, wF, wG, wH, wI int32
	var ba, wJ, wK, wL, wM, lz, wN, wO, lA, lB, lC, lD, cn, wP, wQ, wR int32
	var wS, bb, wT, wU, wV, wW, lE, wX, wY, lF, lG, lH, d1, co, wZ, w0 int32
	var w1, w2, bc, w3, w4, w5, w6, lI, w7, w8, lJ, lK, lL, lM, cp, w9 int32
	var xa, xb, xc, bd, xd, xe, xf, xg, lN, xh, xi, lO, lP, lQ, lR, cq int32
	var xj, xk, xl, xm, be, xn, xo, xp, xq, lS, xr, xs, lT, lU, lV, d2 int32
	var cr, xt, xu, xv, xw, bE, xx, lW, xy, xz, bs, lX, lY, xA, xB, xC int32
	var lZ, xD, xE, l1, l2, l3, d3, cs, xF, xG, xH, xI, bF, xJ, l4, xK int32
	var xL, bt, l5, l6, xM, xN, xO, l7, xP, xQ, l8, l9, ma, d4, ct, xR int32
	var xS, xT, xU, bG, xV, mb, xW, xX, bu, mc, md, xY, xZ, x0, me, x1 int32
	var x2, mf, mg, mh, x3, x4, bf, x5, mi, mj, mk, ml, x6, x7, x8, mm int32
	var mn, mo, mp, mq, mr, ms, mt, bH, mu, x9, ya, yb, mv, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, cS, cT, d5, d6, d7 int32
	var d8, mK, H, I, J, K, L, c, b, d, e, f, g, mL, mM, N int32
	var O, P, Q, R, mN, mO, cu, cv, cw, cx, T, U, V, W, mP, mQ int32
	var cy, cz, cA, ak, al, am, mR, mS, cB, cC, cU, cV, mT, mU, mV, yc int32
	var yd, ye, d9, ea, mW, mX, mY, mZ, m0, r, s, yf, m1, yg, yh, eb int32
	var m2, cW, yi, m3, m4, yj, yk, yl, ym, yn, yo, m5, ec int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nf, oO, oY, o7, pr, pB, pC, pM, pW, p6, qg, qo, qG, qQ, qR, q1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rb, rl, rv, rD, rX, r8, r9, sj, st, sD, sO, sY, s6, tq, tB, tC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tM, tW, t6, ug, uo, uC, uD, uO, uP, uX, vs, vK, vU, vV, v5, wf
	_, _, _, _, _, _, _, _, _, _, _ = wp, wz, wJ, wT, w3, xd, xn, xx, xJ, xV, x5
	m6 = m.G0
	k = m6 - 256
	m.G0 = k
	m7 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[252])))
	if ed == 0 {
		goto bC
	}
	if ed != l0 {
		goto bD
	}
	ec = 0
n:
	m.G0 = k + 256
	return ec
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ee + 1
bE:
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[252]))) = l0
	cD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[253]))) = cD
	cX = 0
	if cD != 0 {
		goto bF
	}
	r = cX
	s = 1
b:
	yf = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[252])))
	if m1 == 0 {
		goto bG
	}
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[253])))
	if r^1|base.B2i32(yh == 0) != 0 {
		cW = m1
		goto bH
	}
	eb = m.G1
	Fn10270(m, eb+26593, s, eb+1767)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[252])))
	if m2 == 0 {
		goto g
	}
	cW = m2
bH:
	yi = m.G1
	*(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[252]))) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < m3 {
		goto g
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = m4
	if m4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
g:
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[252])))
	if yo != 0 {
		goto bI
	}
	m5 = -1
bJ:
	ec = m5
	goto n
bD:
	m8 = m.G1
	m9 = m.G6
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	m.Env.PyErr_SetString(m, na, m8+121490)
	a = m.M
	ec = -1
	goto n
bF:
	eg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eg {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eg + 1
bK:
	eh = m.G1
	ei = m.Env.PyImport_AddModuleRef(m, eh+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[254]))) = ei
	if ei == 0 {
		r = cX
		s = 1
		goto b
	}
	ej = m.G1
	ek = m.Env.PyImport_AddModuleRef(m, ej+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[255]))) = ek
	if ek == 0 {
		r = cX
		s = 1
		goto b
	}
	el = 0
	cY = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[252])))
	nc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[254])))
	nd = m.Env.PyObject_SetAttrString(m, nb, cY+106005, nc)
	a = m.M
	if !(el <= nd) {
		r = el
		s = 1
		goto b
	}
	ne = m.G7
	cZ = *(*int32)(unsafe.Add(a, uint32(ne)))
	if cZ&-65536 == 51314688 {
		goto bL
	}
	em = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(cZ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(cZ)>>(uint(em)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c0 + 26598
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c0 + 61814
	en = k + 48
	nf = m.Env.PyOS_snprintf(m, en, int32(200), c0+92658, k+em)
	a = m.M
	eo = 1
	c1 = 0
	ng = m.Env.PyErr_WarnEx(m, c1, en, eo)
	a = m.M
	if ng < c1 {
		r = c1
		s = eo
		goto b
	}
bL:
	ep = 0
	nh = m.G1
	eq = m.Env.PyTuple_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[256]))) = eq
	if eq == 0 {
		r = ep
		s = 1
		goto b
	}
	er = 0
	es = m.G1
	et = m.Env.PyBytes_FromStringAndSize(m, es+125401, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[257]))) = et
	if et == 0 {
		r = er
		s = 1
		goto b
	}
	eu = 0
	ev = m.G1
	ew = m.Env.PyUnicode_FromStringAndSize(m, ev+125401, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[258]))) = ew
	if ew == 0 {
		r = eu
		s = 1
		goto b
	}
	c2 = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, c2, int32(6248))
	a = m.M
	if ai == c2 {
		r = c2
		s = 1
		goto b
	}
	bI = ai + 16
	ex = 0
	ey = ex
	c3 = ex
bM:
	ni = m.G1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni+491424+c3))))
	bv = ey
	cE = nj | 65280
	bg = c3 + 1
bN:
	if cE&1 == 0 {
		goto bO
	}
	nk = m.G1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk+491424+bg))))
	*(*uint8)(unsafe.Add(a, uint32(bI+bv))) = uint8(nl)
	ez = 1
	cG = bv + ez
	cH = bg + ez
bP:
	if 6248 <= uint32(cG) {
		goto bQ
	}
	if cE&512 == 0 {
		ey = cG
		c3 = cH
		goto bM
	}
	bv = cG
	cE = int32(uint32(cE) >> 1)
	bg = cH
	goto bN
bQ:
	if cH != 3557 {
		goto bR
	}
	c8 = 0
	c9 = c8
	cI = c8
	da = c8
bS:
	np = m.G1
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(np+490512+cI))))
	eD = nq & 2047
	eE = 0
	cJ = m.Env.PyUnicode_DecodeUTF8(m, bI+c9, eD, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = cJ
	if cJ == eE {
		cK = cJ
		goto o
	}
	if uint32(da) < 29 {
		cK = cJ
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(k)+48))
	cK = nr
o:
	if cK != 0 {
		goto bT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto p
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	m0 = 1
bU:
	r = 0
	s = m0
	goto b
bO:
	eA = bg + 2
	nm = m.G1
	eB = nm + 491424 + bg
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	c4 = eC & 255
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(eB+1))))
	if eC <= -1 {
		goto bV
	}
	c5 = eA
	cF = bJ
	c6 = c4
q:
	c7 = cF + 3
	if c7 == 0 {
		goto bW
	}
	base.MemoryCopy(m, bI+bv, bI+(bv-(c6+cF))+-3, c7)
bW:
	cG = c7 + bv
	cH = c5
	goto bP
bV:
	if !(base.I32_extend8_s(bJ) < 0) {
		c5 = eA
		cF = bJ & 31
		c6 = bJ<<2&384 + c4
		goto q
	}
	nn = m.G1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn+491424+bg+2))))
	c5 = bg + 3
	cF = no
	c6 = bJ<<7&16256 + c4
	goto q
r:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	r = mY
	s = mZ
	goto b
bR:
	yc = m.G1
	yd = m.G6
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	m.Env.PyErr_SetString(m, ye, yc+90949)
	a = m.M
	d9 = 1
	ea = 0
	mW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mW {
		r = ea
		s = d9
		goto b
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mX
	if mX != 0 {
		r = ea
		s = d9
		goto b
	}
	mY = ea
	mZ = d9
	goto r
bX:
	db = eH
	cL = -128
bY:
	eJ = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+491296+cL+128))))
	eK = nt & 127
	eL = m.Env.PyBytes_FromStringAndSize(m, bI+db, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ+990932+cL+1328))) = eL
	if eL != 0 {
		goto bZ
	}
	dc = 1
	dd = 0
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		r = dd
		s = dc
		goto b
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eN
	if eN == 0 {
		mY = dd
		mZ = dc
		goto r
	}
	r = dd
	s = dc
	goto b
bT:
	ns = m.G1
	*(*int32)(unsafe.Add(a, uint32(ns+990932+cI+428))) = cK
	eH = c9 + eD
	eI = da + 1
	if eI != 193 {
		c9 = eH
		cI = cI + 4
		da = eI
		goto bS
	}
	goto bX
b0:
	eP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eP {
		goto s
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ
	if eQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	de = 428
b1:
	df = 1
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu+990932+de)))
	nw = m.Env.PyObject_Hash(m, nv)
	a = m.M
	if nw == -1 {
		m0 = df
		goto bU
	}
	eR = de + 4
	if eR != 1328 {
		de = eR
		goto b1
	}
	bK = 0
	nx = m.G1
	eS = m.Env.PyLong_FromLong(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[259]))) = eS
	if eS == bK {
		r = bK
		s = df
		goto b
	}
	ny = m.G1
	eT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[260]))) = eT
	if eT == 0 {
		r = bK
		s = df
		goto b
	}
	eU = 1
	nz = m.G1
	eV = m.Env.PyLong_FromLong(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[261]))) = eV
	if eV == 0 {
		r = bK
		s = eU
		goto b
	}
	nA = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = nA
	eW = 1
	bL = m.Env.PyTuple_Pack(m, eW, k)
	a = m.M
	if bL == 0 {
		goto b2
	}
	eX = m.G1
	eY = Fn10238(m, 0, eX+841264, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[262]))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eZ {
		dg = eY
		goto b3
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e0
	if e0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b4:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[262])))
	dg = nC
b3:
	if dg != 0 {
		e1 = dg
		goto t
	}
b2:
	nD = m.Env.PyErr_Occurred(m)
	a = m.M
	if nD == 0 {
		goto b5
	}
	r = eW
	s = 1
	goto b
bZ:
	eO = cL + 4
	if eO != 0 {
		db = db + eK
		cL = eO
		goto bY
	}
	goto b0
t:
	e2 = m.G1
	e3 = 0
	e4 = Fn10238(m, e1, e2+841352, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[263]))) = e4
	if e4 == e3 {
		goto b6
	}
	e5 = m.G1
	e6 = 0
	e7 = Fn10238(m, e6, e5+841372, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[264]))) = e7
	if e7 != 0 {
		goto b7
	}
b6:
	nG = m.Env.PyErr_Occurred(m)
	a = m.M
	if nG != 0 {
		goto c
	}
b7:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		goto c
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto c
	}
	dh = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[262])))
	e8 = Fn10238(m, nJ, dh+841952, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[265]))) = e8
	if e8 != 0 {
		goto b8
	}
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK != 0 {
		goto c
	}
b8:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[266])))
	if nM == 0 {
		goto b9
	}
	di = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[252])))
	nO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[267])))
	nP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[268])))
	nQ = m.Env.PyObject_SetAttr(m, nN, nO, nP)
	a = m.M
	if nQ < 0 {
		goto c
	}
b9:
	dj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dj == 0 {
		goto c
	}
	nR = m.G1
	nS = m.Env.PyDict_GetItemString(m, dj, nR+26598)
	a = m.M
	if nS != 0 {
		goto ca
	}
	e9 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[252])))
	nU = m.Env.PyDict_SetItemString(m, dj, e9+26598, nT)
	a = m.M
	if nU < 0 {
		goto c
	}
ca:
	nV = Fn10239(m)
	a = m.M
	if nV < 0 {
		goto c
	}
	nW = Fn10240(m)
	a = m.M
	if nW < 0 {
		goto c
	}
	nX = Fn10241(m)
	a = m.M
	if nX < 0 {
		goto c
	}
	nY = Fn10242(m)
	a = m.M
	if nY < 0 {
		goto c
	}
	nZ = Fn10243(m)
	a = m.M
	if nZ < 0 {
		goto c
	}
	n0 = Fn10244(m)
	a = m.M
	if n0 < 0 {
		goto c
	}
	n1 = Fn10245(m)
	a = m.M
	if n1 < 0 {
		goto c
	}
	n2 = Fn10246(m)
	a = m.M
	if n2 < 0 {
		goto c
	}
	n3 = Fn10247(m)
	a = m.M
	if n3 < 0 {
		goto c
	}
	n4 = Fn10248(m)
	a = m.M
	if n4 < 0 {
		goto c
	}
	n5 = Fn10249(m)
	a = m.M
	if n5 < 0 {
		goto c
	}
	n6 = Fn10250(m)
	a = m.M
	if n6 < 0 {
		goto c
	}
	n7 = Fn10251(m)
	a = m.M
	if n7 < 0 {
		goto c
	}
	n8 = Fn10252(m)
	a = m.M
	if n8 < 0 {
		goto c
	}
	n9 = Fn10253(m)
	a = m.M
	if n9 < 0 {
		goto c
	}
	oa = Fn10254(m)
	a = m.M
	if oa < 0 {
		goto c
	}
	ob = Fn10255(m)
	a = m.M
	if ob < 0 {
		goto c
	}
	oc = Fn10256(m)
	a = m.M
	if oc < 0 {
		goto c
	}
	od = Fn10257(m)
	a = m.M
	if od < 0 {
		goto c
	}
	oe = Fn10258(m)
	a = m.M
	if oe < 0 {
		goto c
	}
	of = Fn10259(m)
	a = m.M
	if of < 0 {
		goto c
	}
	bh = 1
	dk = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[253])))
	oh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[269])))
	oi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[270])))
	oj = m.Env.PyDict_SetItem(m, og, oh, oi)
	a = m.M
	if 0 <= oj {
		goto cb
	}
	r = bh
	s = 3
	goto b
b5:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[262])))
	e1 = nF
	goto t
c:
	mV = 1
	r = mV
	s = mV
	goto b
cb:
	bM = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[271])))
	bw = Fn10260(m, ol, bM, bM, bM, bM)
	a = m.M
	if bw == 0 {
		r = bh
		s = 6
		goto b
	}
	fa = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[253])))
	on = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[271])))
	oo = m.Env.PyDict_SetItem(m, om, on, bw)
	a = m.M
	if 0 <= oo {
		goto cc
	}
	fb = 0
	H = 6
	I = bw
	J = bM
	K = fb
	L = fb
d:
	c = H
	b = I
	d = J
	e = K
	f = L
	g = 0
a:
	mL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mL {
		goto u
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mM
	if mM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if d == 0 {
		cu = c
		cv = e
		cw = f
		cx = g
		goto j
	}
	N = c
	O = d
	P = e
	Q = f
	R = g
e:
	mN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mN {
		cu = N
		cv = P
		cw = Q
		cx = R
		goto j
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mO
	if mO != 0 {
		cu = N
		cv = P
		cw = Q
		cx = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cu = N
	cv = P
	cw = Q
	cx = R
j:
	if cv == 0 {
		cy = cu
		cz = cw
		cA = cx
		goto k
	}
	T = cu
	U = cv
	V = cw
	W = cx
f:
	mP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mP {
		cy = T
		cz = V
		cA = W
		goto k
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mQ
	if mQ != 0 {
		cy = T
		cz = V
		cA = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cy = T
	cz = V
	cA = W
k:
	if cz == 0 {
		cB = cy
		cC = cA
		goto l
	}
	ak = cy
	al = cz
	am = cA
h:
	mR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mR {
		cB = ak
		cC = am
		goto l
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mS
	if mS != 0 {
		cB = ak
		cC = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	cB = ak
	cC = am
l:
	if cC == 0 {
		r = bh
		s = cB
		goto b
	}
	cU = cB
	cV = cC
cd:
	mT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mT {
		r = bh
		s = cU
		goto b
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mU
	if mU != 0 {
		r = bh
		s = cU
		goto b
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	r = bh
	s = cU
	goto b
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[272])))
	by = Fn10260(m, oq, bx, bx, bx, bx)
	a = m.M
	if by == 0 {
		r = bh
		s = 7
		goto b
	}
	fe = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[253])))
	os = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[272])))
	ot = m.Env.PyDict_SetItem(m, or, os, by)
	a = m.M
	if !(0 <= ot) {
		ff = 0
		H = 7
		I = by
		J = bx
		K = ff
		L = ff
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	dl = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[274])))
	fi = 1
	ow = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[275])))
	bi = Fn10260(m, ov, k+48, fi, ow, fi)
	a = m.M
	if bi == 0 {
		r = 1
		s = 9
		goto b
	}
	fj = 9
	ox = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[273])))
	bz = Fn10261(m, bi, fk)
	a = m.M
	if bz == 0 {
		d6 = fj
		d7 = bi
		d8 = bx
		goto m
	}
	fl = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[253])))
	oA = m.Env.PyDict_SetItem(m, oz, fk, bz)
	a = m.M
	if fl <= oA {
		goto ce
	}
	H = fj
	I = bi
	J = bz
	K = fl
	L = 0
	goto d
m:
	mK = 0
	H = d6
	I = d7
	J = d8
	K = mK
	L = mK
	goto d
ce:
	fm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
x:
	fo = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
y:
	dm = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[274])))
	fq = 1
	oD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[275])))
	bj = Fn10260(m, oC, k+48, fq, oD, fq)
	a = m.M
	if bj == 0 {
		r = 1
		s = 10
		goto b
	}
	fr = 10
	oE = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[276])))
	bA = Fn10261(m, bj, fs)
	a = m.M
	if bA == 0 {
		cS = fr
		cT = bj
		goto i
	}
	ft = 0
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[253])))
	oH = m.Env.PyDict_SetItem(m, oG, fs, bA)
	a = m.M
	if oH < ft {
		mG = fr
		mH = bj
		mI = bA
		mJ = ft
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fu {
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fv
	if fv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
A:
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	dn = 0
	do = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[256])))
	fy = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[277])))
	oJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[278])))
	X = Fn10262(m, dn, oI, fy, fy, oJ, dn)
	a = m.M
	if X != 0 {
		goto cf
	}
	r = 1
	s = 12
	goto b
i:
	d5 = 0
	H = cS
	I = cT
	J = d5
	K = d5
	L = d5
	goto d
z:
	H = mG
	I = mH
	J = mI
	K = mJ
	L = 0
	goto d
cf:
	fz = 13
	bN = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[279])))
	fA = 0
	oL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[278])))
	oM = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[253])))
	oN = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[280])))
	ax = Fn10263(m, bN+840576, 8, oK, fA, oL, oM, oN)
	a = m.M
	if ax == fA {
		d6 = fz
		d7 = X
		d8 = dn
		goto m
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oQ = m.G9
	oR = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[281])))
	if oP != oQ {
		goto cg
	}
	oS = m.Env.PyDict_SetItem(m, X, fB, ax)
	a = m.M
	fC = oS
ch:
	fD = 0
	if fD <= fC {
		goto ci
	}
	H = fz
	I = X
	J = ax
	K = fD
	L = 0
	goto d
cg:
	oT = m.Env.PyObject_SetItem(m, X, fB, ax)
	a = m.M
	fC = oT
	goto ch
ci:
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		goto C
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	fG = 19
	dp = 0
	bO = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[282])))
	oV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[278])))
	oW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[253])))
	oX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[283])))
	ay = Fn10263(m, bO+840592, 8, oU, dp, oV, oW, oX)
	a = m.M
	if ay == dp {
		d6 = fG
		d7 = X
		d8 = dp
		goto m
	}
	oY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	o0 = m.G9
	o1 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[284])))
	if oZ != o0 {
		goto cj
	}
	o2 = m.Env.PyDict_SetItem(m, X, fH, ay)
	a = m.M
	fI = o2
ck:
	fJ = 0
	if fJ <= fI {
		goto cl
	}
	H = fG
	I = X
	J = ay
	K = fJ
	L = 0
	goto d
cj:
	o3 = m.Env.PyObject_SetItem(m, X, fH, ay)
	a = m.M
	fI = o3
	goto ck
cl:
	fK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fK {
		goto D
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fL
	if fL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	fM = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[256])))
	o5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[277])))
	fN = 12
	o6 = m.G8
	bk = Fn10264(m, o6, o5, o4, X)
	a = m.M
	if bk == 0 {
		cS = fN
		cT = X
		goto i
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	fO = 0
	fP = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[253])))
	o9 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[277])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, bk)
	a = m.M
	if pa < fO {
		mG = fN
		mH = X
		mI = bk
		mJ = fO
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto F
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[277])))
	az = Fn10265(m, pc)
	a = m.M
	if az == 0 {
		r = 1
		s = 23
		goto b
	}
	dq = 23
	dr = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[276])))
	aA = Fn10265(m, pe)
	a = m.M
	if aA == 0 {
		fU = 0
		H = dq
		I = az
		J = fU
		K = fU
		L = dr
		goto d
	}
	pf = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[285])))
	pg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if fW == 0 {
		goto cm
	}
	ph = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, aA, fV)
	a = m.M
	bl = ph
cn:
	if bl == 0 {
		mC = dq
		mD = az
		mE = aA
		mF = dr
		goto G
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = az
	Y = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if Y != 0 {
		goto co
	}
	H = dq
	I = az
	J = 0
	K = bl
	L = dr
	goto d
cm:
	pi = m.Env.PyObject_GetAttr(m, aA, fV)
	a = m.M
	bl = pi
	goto cn
G:
	H = mC
	I = mD
	J = mE
	K = 0
	L = mF
	goto d
co:
	fZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fZ {
		goto I
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f0
	if f0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	f1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f1 {
		goto J
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2
	if f2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = f3 + 1
cp:
	u = Fn10266(m, Y)
	a = m.M
	if u == 0 {
		f4 = 0
		N = 23
		O = Y
		P = Y
		Q = f4
		R = f4
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f5 {
		goto K
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f6
	if f6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	bB = 23
	ds = 0
	z = Fn10267(m, u)
	a = m.M
	if z == ds {
		mx = bB
		my = u
		mz = Y
		mA = ds
		goto L
	}
	dt = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[286])))
	pj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[278])))
	pk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[287])))
	n = Fn10262(m, z, u, f7, f7, pj, pk)
	a = m.M
	if n != 0 {
		goto cq
	}
	c = bB
	b = u
	d = Y
	e = z
	f = 0
	g = ds
	goto a
L:
	mB = 0
	c = mx
	b = my
	d = mz
	e = mB
	f = mB
	g = mA
	goto a
cq:
	if u == Y {
		goto cr
	}
	f8 = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, n, pl+106098, Y)
	a = m.M
	if pm < f8 {
		c = bB
		b = u
		d = Y
		e = z
		f = n
		g = f8
		goto a
	}
cr:
	f9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f9 {
		goto M
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ga
	if ga != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	gb = 0
	E = m.Env.PyList_New(m, gb)
	a = m.M
	if E == 0 {
		c = bB
		b = u
		d = 0
		e = z
		f = n
		g = gb
		goto a
	}
	du = 0
	bP = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[288])))
	po = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[278])))
	pp = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[253])))
	pq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[289])))
	aB = Fn10263(m, bP+840608, du, pn, du, po, pp, pq)
	a = m.M
	if aB == 0 {
		c = 75
		b = u
		d = E
		e = z
		f = n
		g = du
		goto a
	}
	pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pt = m.G9
	pu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[290])))
	if ps != pt {
		goto cs
	}
	pv = m.Env.PyDict_SetItem(m, n, gc, aB)
	a = m.M
	gd = pv
ct:
	if 0 <= gd {
		goto cu
	}
	c = 75
	b = u
	d = E
	e = z
	f = n
	g = aB
	goto a
cs:
	pw = m.Env.PyObject_SetItem(m, n, gc, aB)
	a = m.M
	gd = pw
	goto ct
cu:
	ge = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ge {
		goto N
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gf
	if gf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	dv = 0
	bQ = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[291])))
	py = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[278])))
	pz = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[253])))
	pA = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[292])))
	ao = Fn10263(m, bQ+840624, dv, px, dv, py, pz, pA)
	a = m.M
	if ao == 0 {
		c = 79
		b = u
		d = E
		e = z
		f = n
		g = dv
		goto a
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pC = m.Env.PyList_Append(m, E, ao)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pE = m.G9
	pF = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[293])))
	if pD != pE {
		goto cv
	}
	pG = m.Env.PyDict_SetItem(m, n, gg, ao)
	a = m.M
	gh = pG
cw:
	if 0 <= gh {
		goto cx
	}
	c = 79
	b = u
	d = E
	e = z
	f = n
	g = ao
	goto a
cv:
	pH = m.Env.PyObject_SetItem(m, n, gg, ao)
	a = m.M
	gh = pH
	goto cw
cx:
	gi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gi {
		goto O
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gj
	if gj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	dw = 0
	bR = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[294])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[278])))
	pK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[253])))
	pL = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[295])))
	aC = Fn10263(m, bR+840640, dw, pI, dw, pJ, pK, pL)
	a = m.M
	if aC == 0 {
		c = 86
		b = u
		d = E
		e = z
		f = n
		g = dw
		goto a
	}
	pM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pO = m.G9
	pP = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[296])))
	if pN != pO {
		goto cy
	}
	pQ = m.Env.PyDict_SetItem(m, n, gk, aC)
	a = m.M
	gl = pQ
cz:
	if 0 <= gl {
		goto cA
	}
	c = 86
	b = u
	d = E
	e = z
	f = n
	g = aC
	goto a
cy:
	pR = m.Env.PyObject_SetItem(m, n, gk, aC)
	a = m.M
	gl = pR
	goto cz
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gm {
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gn
	if gn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	gp = 0
	bS = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[297])))
	pT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[278])))
	pU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[253])))
	pV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[298])))
	aD = Fn10263(m, bS+840656, 8, pS, gp, pT, pU, pV)
	a = m.M
	if aD == 0 {
		c = 90
		b = u
		d = E
		e = z
		f = n
		g = gp
		goto a
	}
	pW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pY = m.G9
	pZ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[299])))
	if pX != pY {
		goto cB
	}
	p0 = m.Env.PyDict_SetItem(m, n, gq, aD)
	a = m.M
	gr = p0
cC:
	if 0 <= gr {
		goto cD
	}
	c = 90
	b = u
	d = E
	e = z
	f = n
	g = aD
	goto a
cB:
	p1 = m.Env.PyObject_SetItem(m, n, gq, aD)
	a = m.M
	gr = p1
	goto cC
cD:
	gs = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gs {
		goto Q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gt
	if gt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	dx = 0
	bT = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[300])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[278])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[253])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[301])))
	aE = Fn10263(m, bT+840672, dx, p2, dx, p3, p4, p5)
	a = m.M
	if aE == 0 {
		c = 127
		b = u
		d = E
		e = z
		f = n
		g = dx
		goto a
	}
	p6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p8 = m.G9
	p9 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[302])))
	if p7 != p8 {
		goto cE
	}
	qa = m.Env.PyDict_SetItem(m, n, gu, aE)
	a = m.M
	gv = qa
cF:
	if 0 <= gv {
		goto cG
	}
	c = 127
	b = u
	d = E
	e = z
	f = n
	g = aE
	goto a
cE:
	qb = m.Env.PyObject_SetItem(m, n, gu, aE)
	a = m.M
	gv = qb
	goto cF
cG:
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto R
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	dy = 0
	bU = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[303])))
	qd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[278])))
	qe = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[253])))
	qf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[304])))
	aF = Fn10263(m, bU+840688, dy, qc, dy, qd, qe, qf)
	a = m.M
	if aF == 0 {
		c = 144
		b = u
		d = E
		e = z
		f = n
		g = dy
		goto a
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qi = m.G9
	qj = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[305])))
	if qh != qi {
		goto cH
	}
	qk = m.Env.PyDict_SetItem(m, n, gy, aF)
	a = m.M
	gz = qk
cI:
	if 0 <= gz {
		goto cJ
	}
	c = 144
	b = u
	d = E
	e = z
	f = n
	g = aF
	goto a
cH:
	ql = m.Env.PyObject_SetItem(m, n, gy, aF)
	a = m.M
	gz = ql
	goto cI
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gA {
		goto S
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gB
	if gB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
S:
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[286])))
	aG = Fn10264(m, z, qn, u, n)
	a = m.M
	if aG == 0 {
		H = bB
		I = u
		J = E
		K = z
		L = n
		goto d
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn10268(m, E, aG)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gC {
		goto T
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gD
	if gD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	gE = 0
	gF = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[253])))
	qq = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[286])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, aG)
	a = m.M
	if qr < gE {
		c = bB
		b = u
		d = gE
		e = z
		f = n
		g = aG
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gG {
		goto U
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gH
	if gH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	gI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gI {
		goto V
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gJ
	if gJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto W
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gL
	if gL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gM {
		goto X
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gN
	if gN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[276])))
	aH = Fn10265(m, qt)
	a = m.M
	if aH == 0 {
		r = 1
		s = 158
		goto b
	}
	qu = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[285])))
	qv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if gP == 0 {
		goto cK
	}
	qw = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, aH, gO)
	a = m.M
	bm = qw
cL:
	if bm != 0 {
		goto cM
	}
	cS = 158
	cT = aH
	goto i
cK:
	qx = m.Env.PyObject_GetAttr(m, aH, gO)
	a = m.M
	bm = qx
	goto cL
cM:
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gQ {
		goto Y
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gR
	if gR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bm
	Z = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if Z == 0 {
		gS = 0
		T = 158
		U = bm
		V = gS
		W = gS
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	gV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gV {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gV + 1
cN:
	cM = 158
	v = Fn10266(m, Z)
	a = m.M
	if v == 0 {
		gW = 0
		H = cM
		I = Z
		J = gW
		K = Z
		L = gW
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gX {
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gY
	if gY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	dz = 0
	A = Fn10267(m, v)
	a = m.M
	if A == dz {
		mC = cM
		mD = Z
		mE = dz
		mF = v
		goto G
	}
	dA = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[306])))
	qy = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[278])))
	qz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[307])))
	o = Fn10262(m, A, v, gZ, gZ, qy, qz)
	a = m.M
	if o == 0 {
		H = cM
		I = Z
		J = dz
		K = A
		L = v
		goto d
	}
	if v == Z {
		goto cO
	}
	g0 = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, o, qA+106098, Z)
	a = m.M
	if qB < g0 {
		c = cM
		b = Z
		d = g0
		e = A
		f = v
		g = o
		goto a
	}
cO:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	g3 = 0
	F = m.Env.PyList_New(m, g3)
	a = m.M
	if F == 0 {
		T = 158
		U = A
		V = v
		W = o
		goto f
	}
	g4 = 167
	bV = m.G1
	dB = 0
	qC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[308])))
	qD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[278])))
	qE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[253])))
	qF = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[309])))
	aI = Fn10263(m, bV+840704, dB, qC, dB, qD, qE, qF)
	a = m.M
	if aI == dB {
		c = g4
		b = F
		d = g3
		e = A
		f = v
		g = o
		goto a
	}
	qG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qI = m.G9
	qJ = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[290])))
	if qH != qI {
		goto cP
	}
	qK = m.Env.PyDict_SetItem(m, o, g5, aI)
	a = m.M
	g6 = qK
cQ:
	if 0 <= g6 {
		goto cR
	}
	c = g4
	b = F
	d = aI
	e = A
	f = v
	g = o
	goto a
cP:
	qL = m.Env.PyObject_SetItem(m, o, g5, aI)
	a = m.M
	g6 = qL
	goto cQ
cR:
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto ac
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ac:
	g9 = 171
	cN = 0
	bW = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[310])))
	qN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[278])))
	qO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[253])))
	qP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[311])))
	ap = Fn10263(m, bW+840720, cN, qM, cN, qN, qO, qP)
	a = m.M
	if ap == cN {
		c = g9
		b = F
		d = cN
		e = A
		f = v
		g = o
		goto a
	}
	qQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	qR = m.Env.PyList_Append(m, F, ap)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qT = m.G9
	qU = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[293])))
	if qS != qT {
		goto cS
	}
	qV = m.Env.PyDict_SetItem(m, o, ha, ap)
	a = m.M
	hb = qV
cT:
	if 0 <= hb {
		goto cU
	}
	c = g9
	b = F
	d = ap
	e = A
	f = v
	g = o
	goto a
cS:
	qW = m.Env.PyObject_SetItem(m, o, ha, ap)
	a = m.M
	hb = qW
	goto cT
cU:
	hc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hc {
		goto ad
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hd
	if hd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	he = 178
	cO = 0
	bX = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[312])))
	qY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[278])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[253])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[313])))
	aJ = Fn10263(m, bX+840736, cO, qX, cO, qY, qZ, q0)
	a = m.M
	if aJ == cO {
		c = he
		b = F
		d = cO
		e = A
		f = v
		g = o
		goto a
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q3 = m.G9
	q4 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[314])))
	if q2 != q3 {
		goto cV
	}
	q5 = m.Env.PyDict_SetItem(m, o, hf, aJ)
	a = m.M
	hg = q5
cW:
	if 0 <= hg {
		goto cX
	}
	c = he
	b = F
	d = aJ
	e = A
	f = v
	g = o
	goto a
cV:
	q6 = m.Env.PyObject_SetItem(m, o, hf, aJ)
	a = m.M
	hg = q6
	goto cW
cX:
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto ae
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ae:
	hj = 182
	cP = 0
	bY = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[315])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[278])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[253])))
	ra = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[316])))
	aK = Fn10263(m, bY+840752, cP, q7, cP, q8, q9, ra)
	a = m.M
	if aK == cP {
		c = hj
		b = F
		d = cP
		e = A
		f = v
		g = o
		goto a
	}
	rb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rd = m.G9
	re = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[317])))
	if rc != rd {
		goto cY
	}
	rf = m.Env.PyDict_SetItem(m, o, hk, aK)
	a = m.M
	hl = rf
cZ:
	if 0 <= hl {
		goto c0
	}
	c = hj
	b = F
	d = aK
	e = A
	f = v
	g = o
	goto a
cY:
	rg = m.Env.PyObject_SetItem(m, o, hk, aK)
	a = m.M
	hl = rg
	goto cZ
c0:
	hm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hm {
		goto af
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hn
	if hn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	ho = 194
	cQ = 0
	bZ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[318])))
	ri = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[278])))
	rj = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[253])))
	rk = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[319])))
	aL = Fn10263(m, bZ+840768, cQ, rh, cQ, ri, rj, rk)
	a = m.M
	if aL == cQ {
		c = ho
		b = F
		d = cQ
		e = A
		f = v
		g = o
		goto a
	}
	rl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	rm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rn = m.G9
	ro = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[320])))
	if rm != rn {
		goto c1
	}
	rp = m.Env.PyDict_SetItem(m, o, hp, aL)
	a = m.M
	hq = rp
c2:
	if 0 <= hq {
		goto c3
	}
	c = ho
	b = F
	d = aL
	e = A
	f = v
	g = o
	goto a
c1:
	rq = m.Env.PyObject_SetItem(m, o, hp, aL)
	a = m.M
	hq = rq
	goto c2
c3:
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	ht = 200
	dC = 0
	b0 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[321])))
	rs = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[278])))
	rt = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[253])))
	ru = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[322])))
	aM = Fn10263(m, b0+840784, 8, rr, dC, rs, rt, ru)
	a = m.M
	if aM == dC {
		c = ht
		b = F
		d = dC
		e = A
		f = v
		g = o
		goto a
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	rx = m.G9
	ry = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[323])))
	if rw != rx {
		goto c4
	}
	rz = m.Env.PyDict_SetItem(m, o, hu, aM)
	a = m.M
	hv = rz
c5:
	if 0 <= hv {
		goto c6
	}
	c = ht
	b = F
	d = aM
	e = A
	f = v
	g = o
	goto a
c4:
	rA = m.Env.PyObject_SetItem(m, o, hu, aM)
	a = m.M
	hv = rA
	goto c5
c6:
	hw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hw {
		goto ah
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hx
	if hx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[306])))
	aN = Fn10264(m, A, rC, v, o)
	a = m.M
	if aN == 0 {
		c = 158
		b = F
		d = 0
		e = A
		f = v
		g = o
		goto a
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Fn10268(m, F, aN)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hy {
		goto ai
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hz
	if hz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	hA = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[253])))
	rF = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[306])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, aN)
	a = m.M
	if !(0 <= rG) {
		N = 158
		O = aN
		P = A
		Q = v
		R = o
		goto e
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hB {
		goto aj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	hD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hD {
		goto ak
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	if hE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hF {
		goto al
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hG
	if hG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	hH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hH {
		goto am
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hI
	if hI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[277])))
	aO = Fn10265(m, rI)
	a = m.M
	if aO == 0 {
		r = 1
		s = 219
		goto b
	}
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[276])))
	aP = Fn10265(m, rK)
	a = m.M
	if aP == 0 {
		ak = 219
		al = aO
		am = 0
		goto h
	}
	rL = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[285])))
	rM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(rM)+72))
	if hK == 0 {
		goto c7
	}
	rN = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, aP, hJ)
	a = m.M
	bn = rN
c8:
	if bn != 0 {
		goto c9
	}
	T = 219
	U = aP
	V = aO
	W = 0
	goto f
c7:
	rO = m.Env.PyObject_GetAttr(m, aP, hJ)
	a = m.M
	bn = rO
	goto c8
c9:
	hL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hL {
		goto an
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hM
	if hM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aO
	aa = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if aa == 0 {
		ak = 219
		al = aO
		am = bn
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hN {
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hO
	if hO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto ap
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ap:
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hR + 1
da:
	dD = 219
	t = Fn10266(m, aa)
	a = m.M
	if t == 0 {
		T = dD
		U = aa
		V = 0
		W = aa
		goto f
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hS {
		goto aq
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hT
	if hT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	x = Fn10267(m, t)
	a = m.M
	if x == 0 {
		T = dD
		U = aa
		V = t
		W = 0
		goto f
	}
	dE = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[324])))
	rP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[278])))
	rQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[325])))
	i = Fn10262(m, x, t, hU, hU, rP, rQ)
	a = m.M
	if i == 0 {
		T = dD
		U = aa
		V = t
		W = x
		goto f
	}
	if t == aa {
		goto db
	}
	rR = m.G1
	rS = m.Env.PyDict_SetItemString(m, i, rR+106098, aa)
	a = m.M
	if !(0 <= rS) {
		N = 219
		O = i
		P = aa
		Q = t
		R = x
		goto e
	}
db:
	hV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hV {
		goto ar
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hW
	if hW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	hX = 219
	C = m.Env.PyList_New(m, int32(0))
	a = m.M
	if C == 0 {
		N = hX
		O = i
		P = 0
		Q = t
		R = x
		goto e
	}
	b1 = m.G1
	hY = 0
	rT = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[326])))
	rU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[278])))
	rV = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[253])))
	rW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[327])))
	aq = Fn10263(m, b1+840800, hY, rT, hY, rU, rV, rW)
	a = m.M
	if aq == 0 {
		N = 229
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	rY = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = dF
	hZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < hZ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = hZ + 1
dc:
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r0 = m.G9
	r1 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[290])))
	if rZ != r0 {
		goto dd
	}
	r2 = m.Env.PyDict_SetItem(m, i, h0, aq)
	a = m.M
	h1 = r2
de:
	if 0 <= h1 {
		goto df
	}
	c = 229
	b = aq
	d = i
	e = C
	f = t
	g = x
	goto a
dd:
	r3 = m.Env.PyObject_SetItem(m, i, h0, aq)
	a = m.M
	h1 = r3
	goto de
df:
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h2 {
		goto as
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h3
	if h3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	b2 = m.G1
	h4 = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[329])))
	r5 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[278])))
	r6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[253])))
	r7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[330])))
	ar = Fn10263(m, b2+840816, h4, r4, h4, r5, r6, r7)
	a = m.M
	if ar == 0 {
		N = 241
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	r9 = m.Env.PyList_Append(m, C, ar)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sb = m.G9
	sc = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[293])))
	if sa != sb {
		goto dg
	}
	sd = m.Env.PyDict_SetItem(m, i, h5, ar)
	a = m.M
	h6 = sd
dh:
	if 0 <= h6 {
		goto di
	}
	c = 241
	b = ar
	d = i
	e = C
	f = t
	g = x
	goto a
dg:
	se = m.Env.PyObject_SetItem(m, i, h5, ar)
	a = m.M
	h6 = se
	goto dh
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h7 {
		goto at
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h8
	if h8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	b3 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[331])))
	sg = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[278])))
	sh = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[253])))
	si = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[332])))
	aQ = Fn10263(m, b3+840832, 8, sf, 0, sg, sh, si)
	a = m.M
	if aQ == 0 {
		N = 248
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sl = m.G9
	sm = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[323])))
	if sk != sl {
		goto dj
	}
	sn = m.Env.PyDict_SetItem(m, i, h9, aQ)
	a = m.M
	ia = sn
dk:
	if 0 <= ia {
		goto dl
	}
	c = 248
	b = aQ
	d = i
	e = C
	f = t
	g = x
	goto a
dj:
	so = m.Env.PyObject_SetItem(m, i, h9, aQ)
	a = m.M
	ia = so
	goto dk
dl:
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ib {
		goto au
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ic
	if ic != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
au:
	b4 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[333])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[278])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[253])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[334])))
	aR = Fn10263(m, b4+840848, 8, sp, 0, sq, sr, ss)
	a = m.M
	if aR == 0 {
		N = 303
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sv = m.G9
	sw = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[335])))
	if su != sv {
		goto dm
	}
	sx = m.Env.PyDict_SetItem(m, i, id, aR)
	a = m.M
	ie = sx
dn:
	if 0 <= ie {
		goto do
	}
	c = 303
	b = aR
	d = i
	e = C
	f = t
	g = x
	goto a
dm:
	sy = m.Env.PyObject_SetItem(m, i, id, aR)
	a = m.M
	ie = sy
	goto dn
do:
	ig = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ig {
		goto av
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ih
	if ih != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	b5 = m.G1
	ii = 0
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[336])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[278])))
	sB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[253])))
	sC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[337])))
	as = Fn10263(m, b5+840864, ii, sz, ii, sA, sB, sC)
	a = m.M
	if as == 0 {
		N = 317
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	sE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = dG
	ij = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ij {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ij + 1
dp:
	sF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sG = m.G9
	sH = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[339])))
	if sF != sG {
		goto dq
	}
	sI = m.Env.PyDict_SetItem(m, i, ik, as)
	a = m.M
	il = sI
dr:
	if 0 <= il {
		goto ds
	}
	c = 317
	b = as
	d = i
	e = C
	f = t
	g = x
	goto a
dq:
	sJ = m.Env.PyObject_SetItem(m, i, ik, as)
	a = m.M
	il = sJ
	goto dr
ds:
	im = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	b6 = m.G1
	io = 0
	sK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[340])))
	sL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[278])))
	sM = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[253])))
	sN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[341])))
	aS = Fn10263(m, b6+840880, io, sK, io, sL, sM, sN)
	a = m.M
	if aS == 0 {
		N = 333
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sQ = m.G9
	sR = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[342])))
	if sP != sQ {
		goto dt
	}
	sS = m.Env.PyDict_SetItem(m, i, ip, aS)
	a = m.M
	iq = sS
du:
	if 0 <= iq {
		goto dv
	}
	c = 333
	b = aS
	d = i
	e = C
	f = t
	g = x
	goto a
dt:
	sT = m.Env.PyObject_SetItem(m, i, ip, aS)
	a = m.M
	iq = sT
	goto du
dv:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto ax
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	b7 = m.G1
	it = 0
	sU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[343])))
	sV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[278])))
	sW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[253])))
	sX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[344])))
	aT = Fn10263(m, b7+840896, it, sU, it, sV, sW, sX)
	a = m.M
	if aT == 0 {
		N = 343
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	sY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s0 = m.G9
	s1 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[345])))
	if sZ != s0 {
		goto dw
	}
	s2 = m.Env.PyDict_SetItem(m, i, iu, aT)
	a = m.M
	iv = s2
dx:
	if 0 <= iv {
		goto dy
	}
	c = 343
	b = aT
	d = i
	e = C
	f = t
	g = x
	goto a
dw:
	s3 = m.Env.PyObject_SetItem(m, i, iu, aT)
	a = m.M
	iv = s3
	goto dx
dy:
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[324])))
	aU = Fn10264(m, x, s5, t, i)
	a = m.M
	if aU == 0 {
		N = hX
		O = i
		P = C
		Q = t
		R = x
		goto e
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	Fn10268(m, C, aU)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iy {
		goto az
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iz
	if iz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	iA = 0
	iB = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[253])))
	s8 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[324])))
	s9 = m.Env.PyDict_SetItem(m, s7, s8, aU)
	a = m.M
	if !(iA <= s9) {
		c = 219
		b = aU
		d = i
		e = iA
		f = t
		g = x
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	iE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iE {
		goto aB
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iF
	if iF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto aC
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto aD
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iJ
	if iJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[277])))
	aV = Fn10265(m, tb)
	a = m.M
	if aV == 0 {
		r = 1
		s = 352
		goto b
	}
	iK = 352
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[276])))
	aW = Fn10265(m, td)
	a = m.M
	if aW == 0 {
		ak = iK
		al = aV
		am = 0
		goto h
	}
	te = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[285])))
	tf = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(tf)+72))
	if iM == 0 {
		goto dz
	}
	tg = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, aW, iL)
	a = m.M
	bo = tg
dA:
	if bo == 0 {
		ak = iK
		al = aV
		am = aW
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		goto aE
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iO
	if iO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aV
	iP = 352
	ab = m.Env.PyTuple_FromArray(m, k+48, int32(2))
	a = m.M
	if ab != 0 {
		goto dB
	}
	iQ = 0
	N = iP
	O = bo
	P = iQ
	Q = aV
	R = iQ
	goto e
dz:
	th = m.Env.PyObject_GetAttr(m, aW, iL)
	a = m.M
	bo = th
	goto dA
dB:
	iR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iR {
		goto aF
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iS
	if iS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		goto aG
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aG:
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iV + 1
dC:
	iW = 0
	w = Fn10266(m, ab)
	a = m.M
	if w == 0 {
		N = iP
		O = ab
		P = iW
		Q = 0
		R = ab
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iX {
		goto aH
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iY
	if iY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	B = Fn10267(m, w)
	a = m.M
	if B == 0 {
		ak = 352
		al = w
		am = ab
		goto h
	}
	dH = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[346])))
	ti = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[278])))
	tj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[347])))
	p = Fn10262(m, B, w, iZ, iZ, ti, tj)
	a = m.M
	if p == 0 {
		N = 352
		O = B
		P = iW
		Q = w
		R = ab
		goto e
	}
	if w == ab {
		goto dD
	}
	i0 = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, p, tk+106098, ab)
	a = m.M
	if !(i0 <= tl) {
		c = 352
		b = p
		d = B
		e = i0
		f = w
		g = ab
		goto a
	}
dD:
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i1 {
		goto aI
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i2
	if i2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	dI = 352
	dJ = 0
	G = m.Env.PyList_New(m, dJ)
	a = m.M
	if G == dJ {
		H = dI
		I = p
		J = B
		K = dJ
		L = w
		goto d
	}
	dK = 0
	b8 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[348])))
	tn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[278])))
	to = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[253])))
	tp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[349])))
	at = Fn10263(m, b8+840912, dK, tm, dK, tn, to, tp)
	a = m.M
	if at == 0 {
		c = 367
		b = p
		d = B
		e = dK
		f = w
		g = G
		goto a
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tr = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dL
	i3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i3 + 1
dE:
	ts = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tt = m.G9
	tu = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[290])))
	if ts != tt {
		goto dF
	}
	tv = m.Env.PyDict_SetItem(m, p, i4, at)
	a = m.M
	i5 = tv
dG:
	if 0 <= i5 {
		goto dH
	}
	c = 367
	b = p
	d = B
	e = at
	f = w
	g = G
	goto a
dF:
	tw = m.Env.PyObject_SetItem(m, p, i4, at)
	a = m.M
	i5 = tw
	goto dG
dH:
	i6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i6 {
		goto aJ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i7
	if i7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	dM = 0
	b9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[350])))
	ty = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[278])))
	tz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[253])))
	tA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[351])))
	au = Fn10263(m, b9+840928, dM, tx, dM, ty, tz, tA)
	a = m.M
	if au == 0 {
		c = 373
		b = p
		d = B
		e = dM
		f = w
		g = G
		goto a
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	tC = m.Env.PyList_Append(m, G, au)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tE = m.G9
	tF = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[293])))
	if tD != tE {
		goto dI
	}
	tG = m.Env.PyDict_SetItem(m, p, i8, au)
	a = m.M
	i9 = tG
dJ:
	if 0 <= i9 {
		goto dK
	}
	c = 373
	b = p
	d = B
	e = au
	f = w
	g = G
	goto a
dI:
	tH = m.Env.PyObject_SetItem(m, p, i8, au)
	a = m.M
	i9 = tH
	goto dJ
dK:
	ja = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ja {
		goto aK
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jb
	if jb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	dN = 0
	ca = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[352])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[278])))
	tK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[253])))
	tL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[353])))
	aX = Fn10263(m, ca+840944, dN, tI, dN, tJ, tK, tL)
	a = m.M
	if aX == 0 {
		c = 380
		b = p
		d = B
		e = dN
		f = w
		g = G
		goto a
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tO = m.G9
	tP = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[296])))
	if tN != tO {
		goto dL
	}
	tQ = m.Env.PyDict_SetItem(m, p, jc, aX)
	a = m.M
	jd = tQ
dM:
	if 0 <= jd {
		goto dN
	}
	c = 380
	b = p
	d = B
	e = aX
	f = w
	g = G
	goto a
dL:
	tR = m.Env.PyObject_SetItem(m, p, jc, aX)
	a = m.M
	jd = tR
	goto dM
dN:
	je = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	jg = 0
	cb = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[354])))
	tT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[278])))
	tU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[253])))
	tV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[355])))
	aY = Fn10263(m, cb+840960, 8, tS, jg, tT, tU, tV)
	a = m.M
	if aY == 0 {
		c = 386
		b = p
		d = B
		e = jg
		f = w
		g = G
		goto a
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tY = m.G9
	tZ = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[299])))
	if tX != tY {
		goto dO
	}
	t0 = m.Env.PyDict_SetItem(m, p, jh, aY)
	a = m.M
	ji = t0
dP:
	if 0 <= ji {
		goto dQ
	}
	c = 386
	b = p
	d = B
	e = aY
	f = w
	g = G
	goto a
dO:
	t1 = m.Env.PyObject_SetItem(m, p, jh, aY)
	a = m.M
	ji = t1
	goto dP
dQ:
	jj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jj {
		goto aM
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jk
	if jk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	dO = 0
	cc = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[356])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[278])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[253])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[357])))
	aZ = Fn10263(m, cc+840976, dO, t2, dO, t3, t4, t5)
	a = m.M
	if aZ == 0 {
		c = 428
		b = p
		d = B
		e = dO
		f = w
		g = G
		goto a
	}
	t6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t8 = m.G9
	t9 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[302])))
	if t7 != t8 {
		goto dR
	}
	ua = m.Env.PyDict_SetItem(m, p, jl, aZ)
	a = m.M
	jm = ua
dS:
	if 0 <= jm {
		goto dT
	}
	c = 428
	b = p
	d = B
	e = aZ
	f = w
	g = G
	goto a
dR:
	ub = m.Env.PyObject_SetItem(m, p, jl, aZ)
	a = m.M
	jm = ub
	goto dS
dT:
	jn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jn {
		goto aN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jo
	if jo != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	dP = 0
	cd = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[358])))
	ud = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[278])))
	ue = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[253])))
	uf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[359])))
	a0 = Fn10263(m, cd+840992, dP, uc, dP, ud, ue, uf)
	a = m.M
	if a0 == 0 {
		c = 437
		b = p
		d = B
		e = dP
		f = w
		g = G
		goto a
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ui = m.G9
	uj = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[360])))
	if uh != ui {
		goto dU
	}
	uk = m.Env.PyDict_SetItem(m, p, jp, a0)
	a = m.M
	jq = uk
dV:
	if 0 <= jq {
		goto dW
	}
	c = 437
	b = p
	d = B
	e = a0
	f = w
	g = G
	goto a
dU:
	ul = m.Env.PyObject_SetItem(m, p, jp, a0)
	a = m.M
	jq = ul
	goto dV
dW:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jr {
		goto aO
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = js
	if js != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[346])))
	a1 = Fn10264(m, B, un, w, p)
	a = m.M
	if a1 == 0 {
		c = dI
		b = p
		d = B
		e = 0
		f = w
		g = G
		goto a
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Fn10268(m, G, a1)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jt {
		goto aP
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ju
	if ju != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	jv = 0
	jw = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[253])))
	uq = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[346])))
	ur = m.Env.PyDict_SetItem(m, up, uq, a1)
	a = m.M
	if ur < jv {
		c = dI
		b = p
		d = B
		e = a1
		f = w
		g = jv
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jx {
		goto aQ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jy
	if jy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	jz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jz {
		goto aR
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jA
	if jA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	jB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jB {
		goto aS
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jC
	if jC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	jD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jD {
		goto aT
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jE
	if jE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[346])))
	bC = Fn10265(m, ut)
	a = m.M
	if bC == 0 {
		r = 1
		s = 451
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bC
	ac = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if ac == 0 {
		ak = 451
		al = bC
		am = 0
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jF {
		goto aU
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jG
	if jG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aU:
	jH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jH {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = jH + 1
dX:
	S = Fn10266(m, ac)
	a = m.M
	if S == 0 {
		jI = 0
		N = 451
		O = ac
		P = jI
		Q = ac
		R = jI
		goto e
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jJ {
		goto aV
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jK
	if jK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	bD = 451
	dQ = 0
	ag = Fn10267(m, S)
	a = m.M
	if ag == dQ {
		mx = bD
		my = S
		mz = ac
		mA = dQ
		goto L
	}
	dR = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[361])))
	uu = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[278])))
	uv = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[362])))
	D = Fn10262(m, ag, S, jL, jL, uu, uv)
	a = m.M
	if D == 0 {
		c = bD
		b = S
		d = ac
		e = 0
		f = ag
		g = dQ
		goto a
	}
	if S == ac {
		goto dY
	}
	jM = 0
	uw = m.G1
	ux = m.Env.PyDict_SetItemString(m, D, uw+106098, ac)
	a = m.M
	if ux < jM {
		c = bD
		b = S
		d = ac
		e = D
		f = ag
		g = jM
		goto a
	}
dY:
	jN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	jP = 0
	aj = m.Env.PyList_New(m, jP)
	a = m.M
	if aj == 0 {
		c = bD
		b = S
		d = 0
		e = D
		f = ag
		g = jP
		goto a
	}
	dS = 0
	ce = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[363])))
	uz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[278])))
	uA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[253])))
	uB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[364])))
	an = Fn10263(m, ce+841008, dS, uy, dS, uz, uA, uB)
	a = m.M
	if an == 0 {
		c = 458
		b = S
		d = aj
		e = D
		f = ag
		g = dS
		goto a
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	uD = m.Env.PyList_Append(m, aj, an)
	a = m.M
	uE = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = dT
	jQ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jQ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jQ + 1
dZ:
	uF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uG = m.G9
	uH = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[290])))
	if uF != uG {
		goto d0
	}
	uI = m.Env.PyDict_SetItem(m, D, jR, an)
	a = m.M
	jS = uI
d1:
	if 0 <= jS {
		goto d2
	}
	c = 458
	b = S
	d = aj
	e = D
	f = ag
	g = an
	goto a
d0:
	uJ = m.Env.PyObject_SetItem(m, D, jR, an)
	a = m.M
	jS = uJ
	goto d1
d2:
	jT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jT {
		goto aX
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jU
	if jU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	dU = 0
	cf = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[365])))
	uL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[278])))
	uM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[253])))
	uN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[366])))
	av = Fn10263(m, cf+841024, dU, uK, dU, uL, uM, uN)
	a = m.M
	if av == 0 {
		c = 462
		b = S
		d = aj
		e = D
		f = ag
		g = dU
		goto a
	}
	uO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	uP = m.Env.PyList_Append(m, aj, av)
	a = m.M
	uQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uR = m.G9
	uS = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[302])))
	if uQ != uR {
		goto d3
	}
	uT = m.Env.PyDict_SetItem(m, D, jV, av)
	a = m.M
	jW = uT
d4:
	if 0 <= jW {
		goto d5
	}
	c = 462
	b = S
	d = aj
	e = D
	f = ag
	g = av
	goto a
d3:
	uU = m.Env.PyObject_SetItem(m, D, jV, av)
	a = m.M
	jW = uU
	goto d4
d5:
	jX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jX {
		goto aY
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jY
	if jY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aY:
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[361])))
	a2 = Fn10264(m, ag, uW, S, D)
	a = m.M
	if a2 == 0 {
		H = bD
		I = S
		J = aj
		K = D
		L = ag
		goto d
	}
	uX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Fn10268(m, aj, a2)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto aZ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aZ:
	j1 = 0
	j2 = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[253])))
	uZ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[361])))
	u0 = m.Env.PyDict_SetItem(m, uY, uZ, a2)
	a = m.M
	if u0 < j1 {
		c = bD
		b = S
		d = j1
		e = D
		f = ag
		g = a2
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j3 {
		goto a0
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j4
	if j4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	j5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j5 {
		goto a1
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j6
	if j6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j7 {
		goto a2
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j8
	if j8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	j9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j9 {
		goto a3
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ka
	if ka != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[272])))
	a3 = Fn10265(m, u2)
	a = m.M
	if a3 == 0 {
		r = 1
		s = 469
		goto b
	}
	u3 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[367])))
	u4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if kc == 0 {
		goto d6
	}
	u5 = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, a3, kb)
	a = m.M
	bp = u5
d7:
	if bp != 0 {
		goto d8
	}
	cS = 469
	cT = a3
	goto i
d6:
	u6 = m.Env.PyObject_GetAttr(m, a3, kb)
	a = m.M
	bp = u6
	goto d7
d8:
	kd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kd {
		goto a4
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ke
	if ke != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bp
	ad = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if ad == 0 {
		ak = 469
		al = bp
		am = 0
		goto h
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kf {
		goto a5
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kg
	if kg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a5:
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kh {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kh + 1
d9:
	cR = 469
	ae = Fn10266(m, ad)
	a = m.M
	if ae == 0 {
		ki = 0
		H = cR
		I = ad
		J = ki
		K = ki
		L = ad
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kj {
		goto a6
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kk
	if kk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a6:
	ah = Fn10267(m, ae)
	a = m.M
	if ah == 0 {
		kl = 0
		H = cR
		I = ad
		J = kl
		K = ae
		L = kl
		goto d
	}
	dV = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[368])))
	u7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[278])))
	y = Fn10262(m, ah, ae, kn, kn, u7, dV)
	a = m.M
	if y == dV {
		H = cR
		I = ad
		J = dV
		K = ae
		L = ah
		goto d
	}
	if ae == ad {
		goto ea
	}
	ko = 0
	u8 = m.G1
	u9 = m.Env.PyDict_SetItemString(m, y, u8+106098, ad)
	a = m.M
	if u9 < ko {
		c = cR
		b = ad
		d = ko
		e = ae
		f = ah
		g = y
		goto a
	}
ea:
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto a7
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	va = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vb = m.G9
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[369])))
	kt = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[370])))
	if va != vb {
		goto eb
	}
	vc = m.Env.PyDict_SetItem(m, y, kt, ks)
	a = m.M
	ku = vc
ec:
	if 0 <= ku {
		goto ed
	}
	T = 470
	U = ae
	V = ah
	W = y
	goto f
eb:
	vd = m.Env.PyObject_SetItem(m, y, kt, ks)
	a = m.M
	ku = vd
	goto ec
ed:
	ve = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vf = m.G9
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[371])))
	kx = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[372])))
	if ve != vf {
		goto ee
	}
	vg = m.Env.PyDict_SetItem(m, y, kx, kw)
	a = m.M
	ky = vg
ef:
	if 0 <= ky {
		goto eg
	}
	T = 471
	U = ae
	V = ah
	W = y
	goto f
ee:
	vh = m.Env.PyObject_SetItem(m, y, kx, kw)
	a = m.M
	ky = vh
	goto ef
eg:
	vi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vj = m.G9
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[373])))
	kB = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[374])))
	if vi != vj {
		goto eh
	}
	vk = m.Env.PyDict_SetItem(m, y, kB, kA)
	a = m.M
	kC = vk
ei:
	if 0 <= kC {
		goto ej
	}
	T = 472
	U = ae
	V = ah
	W = y
	goto f
eh:
	vl = m.Env.PyObject_SetItem(m, y, kB, kA)
	a = m.M
	kC = vl
	goto ei
ej:
	vm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vn = m.G9
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[375])))
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[376])))
	if vm != vn {
		goto ek
	}
	vo = m.Env.PyDict_SetItem(m, y, kF, kE)
	a = m.M
	kG = vo
el:
	if 0 <= kG {
		goto em
	}
	T = 473
	U = ae
	V = ah
	W = y
	goto f
ek:
	vp = m.Env.PyObject_SetItem(m, y, kF, kE)
	a = m.M
	kG = vp
	goto el
em:
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[368])))
	bq = Fn10264(m, ah, vr, ae, y)
	a = m.M
	if bq == 0 {
		T = 469
		U = ae
		V = ah
		W = y
		goto f
	}
	vs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	kH = 0
	kI = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[253])))
	vu = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[368])))
	vv = m.Env.PyDict_SetItem(m, vt, vu, bq)
	a = m.M
	if !(kH <= vv) {
		c = 469
		b = bq
		d = kH
		e = ae
		f = ah
		g = y
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kJ {
		goto a8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kK
	if kK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a8:
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto a9
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kM
	if kM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	kN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kN {
		goto ba
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kO
	if kO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ba:
	kP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kP {
		goto bb
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kQ
	if kQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[276])))
	a4 = Fn10265(m, vx)
	a = m.M
	if a4 == 0 {
		r = 1
		s = 476
		goto b
	}
	vy = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[285])))
	vz = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(vz)+72))
	if kS == 0 {
		goto en
	}
	vA = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, a4, kR)
	a = m.M
	br = vA
eo:
	if br != 0 {
		goto ep
	}
	kT = 0
	T = 476
	U = a4
	V = kT
	W = kT
	goto f
en:
	vB = m.Env.PyObject_GetAttr(m, a4, kR)
	a = m.M
	br = vB
	goto eo
ep:
	kU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kU {
		goto bc
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kV
	if kV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = br
	af = m.Env.PyTuple_FromArray(m, k+48, int32(1))
	a = m.M
	if af == 0 {
		ak = 476
		al = br
		am = 0
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kW {
		goto bd
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kX
	if kX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bd:
	kY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kY {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = kY + 1
eq:
	dW = 476
	j = Fn10266(m, af)
	a = m.M
	if j == 0 {
		T = dW
		U = af
		V = af
		W = 0
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kZ {
		goto be
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k0
	if k0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
be:
	l = Fn10267(m, j)
	a = m.M
	if l == 0 {
		T = dW
		U = af
		V = 0
		W = j
		goto f
	}
	dX = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[377])))
	vC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[278])))
	vD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[378])))
	h = Fn10262(m, l, j, k1, k1, vC, vD)
	a = m.M
	if h == 0 {
		T = dW
		U = af
		V = l
		W = j
		goto f
	}
	if j == af {
		goto er
	}
	k2 = 0
	vE = m.G1
	vF = m.Env.PyDict_SetItemString(m, h, vE+106098, af)
	a = m.M
	if !(k2 <= vF) {
		c = 476
		b = h
		d = k2
		e = af
		f = l
		g = j
		goto a
	}
er:
	k3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < k3 {
		goto bf
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k4
	if k4 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bf:
	dY = 476
	k5 = 0
	q = m.Env.PyList_New(m, k5)
	a = m.M
	if q == 0 {
		c = dY
		b = h
		d = k5
		e = 0
		f = l
		g = j
		goto a
	}
	dZ = 0
	cg = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[379])))
	vH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[278])))
	vI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[253])))
	vJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[380])))
	a5 = Fn10263(m, cg+841040, dZ, vG, dZ, vH, vI, vJ)
	a = m.M
	if a5 == 0 {
		c = 485
		b = h
		d = dZ
		e = q
		f = l
		g = j
		goto a
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vM = m.G9
	vN = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[290])))
	if vL != vM {
		goto es
	}
	vO = m.Env.PyDict_SetItem(m, h, k6, a5)
	a = m.M
	k7 = vO
et:
	if 0 <= k7 {
		goto eu
	}
	c = 485
	b = h
	d = a5
	e = q
	f = l
	g = j
	goto a
es:
	vP = m.Env.PyObject_SetItem(m, h, k6, a5)
	a = m.M
	k7 = vP
	goto et
eu:
	k8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < k8 {
		goto bg
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = k9
	if k9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bg:
	d0 = 0
	ch = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[381])))
	vR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[278])))
	vS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[253])))
	vT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[382])))
	aw = Fn10263(m, ch+841056, d0, vQ, d0, vR, vS, vT)
	a = m.M
	if aw == 0 {
		c = 496
		b = h
		d = d0
		e = q
		f = l
		g = j
		goto a
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	vV = m.Env.PyList_Append(m, q, aw)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vX = m.G9
	vY = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[293])))
	if vW != vX {
		goto ev
	}
	vZ = m.Env.PyDict_SetItem(m, h, la, aw)
	a = m.M
	lb = vZ
ew:
	if 0 <= lb {
		goto ex
	}
	c = 496
	b = h
	d = aw
	e = q
	f = l
	g = j
	goto a
ev:
	v0 = m.Env.PyObject_SetItem(m, h, la, aw)
	a = m.M
	lb = v0
	goto ew
ex:
	lc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lc {
		goto bh
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ld
	if ld != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bh:
	le = 0
	ci = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[383])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[278])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[253])))
	v4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[384])))
	a6 = Fn10263(m, ci+841072, 8, v1, le, v2, v3, v4)
	a = m.M
	if a6 == 0 {
		c = 503
		b = h
		d = le
		e = q
		f = l
		g = j
		goto a
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v7 = m.G9
	v8 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[281])))
	if v6 != v7 {
		goto ey
	}
	v9 = m.Env.PyDict_SetItem(m, h, lf, a6)
	a = m.M
	lg = v9
ez:
	if 0 <= lg {
		goto eA
	}
	c = 503
	b = h
	d = a6
	e = q
	f = l
	g = j
	goto a
ey:
	wa = m.Env.PyObject_SetItem(m, h, lf, a6)
	a = m.M
	lg = wa
	goto ez
eA:
	lh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lh {
		goto bi
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = li
	if li != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	lj = 0
	cj = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[385])))
	wc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[278])))
	wd = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[253])))
	we = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[386])))
	a7 = Fn10263(m, cj+841088, 8, wb, lj, wc, wd, we)
	a = m.M
	if a7 == 0 {
		c = 508
		b = h
		d = lj
		e = q
		f = l
		g = j
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wh = m.G9
	wi = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[284])))
	if wg != wh {
		goto eB
	}
	wj = m.Env.PyDict_SetItem(m, h, lk, a7)
	a = m.M
	ll = wj
eC:
	if 0 <= ll {
		goto eD
	}
	c = 508
	b = h
	d = a7
	e = q
	f = l
	g = j
	goto a
eB:
	wk = m.Env.PyObject_SetItem(m, h, lk, a7)
	a = m.M
	ll = wk
	goto eC
eD:
	lm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lm {
		goto bj
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ln
	if ln != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bj:
	lo = 0
	ck = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[387])))
	wm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[278])))
	wn = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[253])))
	wo = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[388])))
	a8 = Fn10263(m, ck+841104, 8, wl, lo, wm, wn, wo)
	a = m.M
	if a8 == 0 {
		c = 511
		b = h
		d = lo
		e = q
		f = l
		g = j
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wr = m.G9
	ws = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[323])))
	if wq != wr {
		goto eE
	}
	wt = m.Env.PyDict_SetItem(m, h, lp, a8)
	a = m.M
	lq = wt
eF:
	if 0 <= lq {
		goto eG
	}
	c = 511
	b = h
	d = a8
	e = q
	f = l
	g = j
	goto a
eE:
	wu = m.Env.PyObject_SetItem(m, h, lp, a8)
	a = m.M
	lq = wu
	goto eF
eG:
	lr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lr {
		goto bk
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ls
	if ls != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bk:
	lt = 0
	cl = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[389])))
	ww = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[278])))
	wx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[253])))
	wy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[390])))
	a9 = Fn10263(m, cl+841120, 8, wv, lt, ww, wx, wy)
	a = m.M
	if a9 == 0 {
		c = 534
		b = h
		d = lt
		e = q
		f = l
		g = j
		goto a
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wB = m.G9
	wC = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[391])))
	if wA != wB {
		goto eH
	}
	wD = m.Env.PyDict_SetItem(m, h, lu, a9)
	a = m.M
	lv = wD
eI:
	if 0 <= lv {
		goto eJ
	}
	c = 534
	b = h
	d = a9
	e = q
	f = l
	g = j
	goto a
eH:
	wE = m.Env.PyObject_SetItem(m, h, lu, a9)
	a = m.M
	lv = wE
	goto eI
eJ:
	lw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lw {
		goto bl
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lx
	if lx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bl:
	ly = 0
	cm = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[392])))
	wG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[278])))
	wH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[253])))
	wI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[393])))
	ba = Fn10263(m, cm+841136, 8, wF, ly, wG, wH, wI)
	a = m.M
	if ba == 0 {
		c = 550
		b = h
		d = ly
		e = q
		f = l
		g = j
		goto a
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wL = m.G9
	wM = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[394])))
	if wK != wL {
		goto eK
	}
	wN = m.Env.PyDict_SetItem(m, h, lz, ba)
	a = m.M
	lA = wN
eL:
	if 0 <= lA {
		goto eM
	}
	c = 550
	b = h
	d = ba
	e = q
	f = l
	g = j
	goto a
eK:
	wO = m.Env.PyObject_SetItem(m, h, lz, ba)
	a = m.M
	lA = wO
	goto eL
eM:
	lB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lB {
		goto bm
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lC
	if lC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bm:
	lD = 0
	cn = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[395])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[278])))
	wR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[253])))
	wS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[396])))
	bb = Fn10263(m, cn+841152, 8, wP, lD, wQ, wR, wS)
	a = m.M
	if bb == 0 {
		c = 558
		b = h
		d = lD
		e = q
		f = l
		g = j
		goto a
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wV = m.G9
	wW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[397])))
	if wU != wV {
		goto eN
	}
	wX = m.Env.PyDict_SetItem(m, h, lE, bb)
	a = m.M
	lF = wX
eO:
	if 0 <= lF {
		goto eP
	}
	c = 558
	b = h
	d = bb
	e = q
	f = l
	g = j
	goto a
eN:
	wY = m.Env.PyObject_SetItem(m, h, lE, bb)
	a = m.M
	lF = wY
	goto eO
eP:
	lG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lG {
		goto bn
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lH
	if lH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bn:
	d1 = 0
	co = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[398])))
	w0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[278])))
	w1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[253])))
	w2 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[399])))
	bc = Fn10263(m, co+841168, d1, wZ, d1, w0, w1, w2)
	a = m.M
	if bc == 0 {
		c = 569
		b = h
		d = d1
		e = q
		f = l
		g = j
		goto a
	}
	w3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w5 = m.G9
	w6 = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[400])))
	if w4 != w5 {
		goto eQ
	}
	w7 = m.Env.PyDict_SetItem(m, h, lI, bc)
	a = m.M
	lJ = w7
eR:
	if 0 <= lJ {
		goto eS
	}
	c = 569
	b = h
	d = bc
	e = q
	f = l
	g = j
	goto a
eQ:
	w8 = m.Env.PyObject_SetItem(m, h, lI, bc)
	a = m.M
	lJ = w8
	goto eR
eS:
	lK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lK {
		goto bo
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lL
	if lL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bo:
	lM = 0
	cp = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[401])))
	xa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[278])))
	xb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[253])))
	xc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[402])))
	bd = Fn10263(m, cp+841184, 8, w9, lM, xa, xb, xc)
	a = m.M
	if bd == 0 {
		c = 577
		b = h
		d = lM
		e = q
		f = l
		g = j
		goto a
	}
	xd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	xe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xf = m.G9
	xg = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[403])))
	if xe != xf {
		goto eT
	}
	xh = m.Env.PyDict_SetItem(m, h, lN, bd)
	a = m.M
	lO = xh
eU:
	if 0 <= lO {
		goto eV
	}
	c = 577
	b = h
	d = bd
	e = q
	f = l
	g = j
	goto a
eT:
	xi = m.Env.PyObject_SetItem(m, h, lN, bd)
	a = m.M
	lO = xi
	goto eU
eV:
	lP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lP {
		goto bp
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lQ
	if lQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bp:
	lR = 0
	cq = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[404])))
	xk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[278])))
	xl = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[253])))
	xm = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[405])))
	be = Fn10263(m, cq+841200, 8, xj, lR, xk, xl, xm)
	a = m.M
	if be == 0 {
		c = 592
		b = h
		d = lR
		e = q
		f = l
		g = j
		goto a
	}
	xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	xo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xp = m.G9
	xq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[406])))
	if xo != xp {
		goto eW
	}
	xr = m.Env.PyDict_SetItem(m, h, lS, be)
	a = m.M
	lT = xr
eX:
	if 0 <= lT {
		goto eY
	}
	c = 592
	b = h
	d = be
	e = q
	f = l
	g = j
	goto a
eW:
	xs = m.Env.PyObject_SetItem(m, h, lS, be)
	a = m.M
	lT = xs
	goto eX
eY:
	lU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lU {
		goto bq
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lV
	if lV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bq:
	d2 = 0
	cr = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[407])))
	xu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[278])))
	xv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[253])))
	xw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[408])))
	bE = Fn10263(m, cr+841216, d2, xt, d2, xu, xv, xw)
	a = m.M
	if bE == 0 {
		c = 602
		b = h
		d = d2
		e = q
		f = l
		g = j
		goto a
	}
	xx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bE
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = lW
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[409])))
	bs = Fn10269(m, xz, k+52, -2147483647)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lX {
		goto br
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lY
	if lY != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
br:
	if bs == 0 {
		c = 602
		b = h
		d = lW
		e = q
		f = l
		g = j
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xB = m.G9
	xC = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[410])))
	if xA != xB {
		goto eZ
	}
	xD = m.Env.PyDict_SetItem(m, h, lZ, bs)
	a = m.M
	l1 = xD
e0:
	if 0 <= l1 {
		goto e1
	}
	c = 602
	b = h
	d = bs
	e = q
	f = l
	g = j
	goto a
eZ:
	xE = m.Env.PyObject_SetItem(m, h, lZ, bs)
	a = m.M
	l1 = xE
	goto e0
e1:
	l2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < l2 {
		goto bs
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l3
	if l3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bs:
	d3 = 0
	cs = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[411])))
	xG = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[278])))
	xH = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[253])))
	xI = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[412])))
	bF = Fn10263(m, cs+841232, d3, xF, d3, xG, xH, xI)
	a = m.M
	if bF == 0 {
		c = 607
		b = h
		d = d3
		e = q
		f = l
		g = j
		goto a
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bF
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = l4
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[409])))
	bt = Fn10269(m, xL, k+52, -2147483647)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l5 {
		goto bt
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l6
	if l6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if bt == 0 {
		c = 607
		b = h
		d = l4
		e = q
		f = l
		g = j
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xN = m.G9
	xO = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[413])))
	if xM != xN {
		goto e2
	}
	xP = m.Env.PyDict_SetItem(m, h, l7, bt)
	a = m.M
	l8 = xP
e3:
	if 0 <= l8 {
		goto e4
	}
	c = 607
	b = h
	d = bt
	e = q
	f = l
	g = j
	goto a
e2:
	xQ = m.Env.PyObject_SetItem(m, h, l7, bt)
	a = m.M
	l8 = xQ
	goto e3
e4:
	l9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l9 {
		goto bu
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ma
	if ma != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bu:
	d4 = 0
	ct = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[414])))
	xS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[278])))
	xT = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[253])))
	xU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[415])))
	bG = Fn10263(m, ct+841248, d4, xR, d4, xS, xT, xU)
	a = m.M
	if bG == 0 {
		c = 614
		b = h
		d = d4
		e = q
		f = l
		g = j
		goto a
	}
	xV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bG
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = mb
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[409])))
	bu = Fn10269(m, xX, k+52, -2147483647)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto bv
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bv:
	if bu == 0 {
		c = 614
		b = h
		d = mb
		e = q
		f = l
		g = j
		goto a
	}
	xY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xZ = m.G9
	x0 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[375])))
	if xY != xZ {
		goto e5
	}
	x1 = m.Env.PyDict_SetItem(m, h, me, bu)
	a = m.M
	mf = x1
e6:
	if 0 <= mf {
		goto e7
	}
	c = 614
	b = h
	d = bu
	e = q
	f = l
	g = j
	goto a
e5:
	x2 = m.Env.PyObject_SetItem(m, h, me, bu)
	a = m.M
	mf = x2
	goto e6
e7:
	mg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mg {
		goto bw
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mh
	if mh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bw:
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[377])))
	bf = Fn10264(m, l, x4, j, h)
	a = m.M
	if bf == 0 {
		c = dY
		b = h
		d = 0
		e = q
		f = l
		g = j
		goto a
	}
	x5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Fn10268(m, q, bf)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto bx
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	mk = 0
	ml = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[253])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[377])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, bf)
	a = m.M
	if x8 < mk {
		c = dY
		b = h
		d = bf
		e = mk
		f = l
		g = j
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto by
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
by:
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mo {
		goto bz
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mp
	if mp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bz:
	mq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mq {
		goto bA
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mr
	if mr != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bA:
	ms = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ms {
		goto bB
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mt
	if mt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bB:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		goto c
	}
	mu = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[253])))
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[416])))
	yb = m.Env.PyDict_SetItem(m, x9, ya, bH)
	a = m.M
	if !(0 <= yb) {
		cU = 1
		cV = bH
		goto cd
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mv {
		goto g
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mw
	if mw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto g
bG:
	yj = m.Env.PyErr_Occurred(m)
	a = m.M
	if yj != 0 {
		goto g
	}
	yk = m.G1
	yl = m.G3
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	m.Env.PyErr_SetString(m, ym, yk+26593)
	a = m.M
	goto g
bI:
	m5 = 0
	goto bJ
}
