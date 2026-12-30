//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p16"
	"unsafe"
)

func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn1473(m *base.Module, l0 int32) int32 {
	a := m.M
	var Fz, b, FA, k0, FB, FC, FD, k1, k2, g3, iq, k3, k4, k5, k6, k7 int32
	var k8, ir, FE, FF, FG, FH, is, k9, it, la, FI, lb, iu, FJ, lc, FK int32
	var ld, le, lf, lg, lh, li, lj, iv, aU, fx, lk, ll, iw, FL, FM, eu int32
	var g4, dr, FN, FO, lm, ln, FP, lo, lp, ix, fy, FQ, FR, iy, g5, iz int32
	var iA, g6, g7, iB, iC, g8, iD, FS, lq, lr, g9, FT, ha, ls, lt, FU int32
	var lu, lv, iE, hb, lw, lx, ly, iF, iG, lz, lA, lB, lC, lD, iH, FV int32
	var FW, FX, lE, FY, FZ, lF, fz, lG, lH, lI, lJ, F0, F1, lK, F2, F3 int32
	var F4, F5, iI, F6, F7, F8, F9, iJ, Ga, Gb, lL, Gc, Gd, Ge, Gf, Gg int32
	var Gh, r, Gi, Gj, Gk, lM, ev, iK, lN, Gl, Gm, Gn, lO, lP, lQ, Go int32
	var Gp, ds, lR, Gq, lS, ew, lT, Gr, Gs, Gt, lU, lV, lW, lX, lY, Gu int32
	var Gv, dt, lZ, Gw, l1, ex, l2, Gx, Gy, Gz, l3, l4, l5, l6, l7, GA int32
	var GB, du, l8, GC, l9, ey, ma, GD, GE, GF, mb, mc, md, me, mf, GG int32
	var GH, dv, mg, GI, mh, ez, mi, GJ, GK, GL, mj, mk, ml, mm, mn, GM int32
	var GN, dw, mo, GO, mp, eA, mq, GP, GQ, GR, mr, ms, mt, mu, mv, GS int32
	var GT, dx, mw, GU, mx, eB, my, GV, GW, GX, mz, mA, mB, mC, mD, GY int32
	var GZ, dy, mE, G2, mF, eC, mG, G4, G9, Ha, mH, mI, mJ, mK, mL, Hb int32
	var Hc, dz, mM, Hd, mN, eD, mO, He, Hf, Hg, mP, mQ, mR, mS, mT, Hh int32
	var Hi, dA, mU, Hj, mV, eE, mW, Hk, Hl, Hm, mX, mY, mZ, m0, ac, Hn int32
	var Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw, eF, ae, Hx, Hy, Hz, HA, HB int32
	var HC, HD, HE, HF, iL, m1, eG, HG, HH, HI, m2, m3, m4, m5, m6, m7 int32
	var HJ, HK, dB, m8, HL, m9, eH, na, HM, HN, HO, nb, nc, nd, ne, nf int32
	var HP, HQ, dC, ng, HR, nh, eI, ni, HS, HT, HU, nj, nk, nl, nm, nn int32
	var HV, HW, dD, no, HX, np, eJ, nq, HY, HZ, H0, nr, ns, nt, nu, nv int32
	var H1, H2, dE, nw, H3, nx, eK, ny, H4, H5, H6, nz, nA, nB, nC, nD int32
	var H7, H8, dF, nE, H9, nF, eL, nG, Ia, Ib, Ic, nH, nI, nJ, nK, Id int32
	var Ie, eM, If, Ig, fA, nL, eN, nM, nN, nO, nP, hc, nQ, Ih, Ii, Ij int32
	var nR, nS, Ik, Il, dG, nT, Im, In, eO, dH, nU, nV, nW, nX, Io, Ip int32
	var eP, dI, nY, nZ, n0, n1, iM, n2, Iq, Ir, eQ, dJ, n3, n4, n5, n6 int32
	var Is, It, eR, dK, n7, n8, n9, oa, iN, ob, Iu, Iv, eS, dL, oc, od int32
	var oe, of, Iw, Ix, eT, eU, og, oh, oi, oj, hd, ok, Iy, Iz, IA, ol int32
	var om, IB, IC, eV, on, af, oo, op, oq, ag, fB, or, os, aV, he, iO int32
	var ot, ID, IE, am, fC, ou, IF, IG, ov, ow, ox, IH, II, dM, bc, oy int32
	var oz, oA, IJ, IK, IL, oB, oC, IM, IN, IO, oD, oE, IP, IQ, IR, oF int32
	var oG, IS, IT, IU, oH, oI, IV, IW, IX, oJ, oK, IY, IZ, I0, hf, fD int32
	var I1, I2, I3, I4, c8, I5, I6, iP, oL, fE, oM, dN, oN, oO, oP, oQ int32
	var I7, I8, I9, oR, Ja, Jb, oS, oT, oU, oV, Jc, Jd, dO, oW, oX, Je int32
	var oY, oZ, Jf, Jg, Jh, o0, o1, o2, o3, o4, o5, o6, o7, Ji, Jj, eW int32
	var ah, o8, o9, pa, hg, u, hh, pb, pc, pd, R, iQ, pe, Jk, Jl, E int32
	var pf, Jm, Jn, pg, ph, S, pi, dP, pj, Jo, Jp, Jq, pk, pl, Jr, Js int32
	var Jt, pm, pn, Ju, Jv, Jw, po, pp, Jx, Jy, Jz, pq, pr, JA, JB, JC int32
	var ps, pt, JD, JE, JF, hi, fF, JG, JH, JI, JJ, cs, JK, JL, iR, pu int32
	var fG, JM, JN, JO, pv, JP, JQ, pw, px, py, pz, pA, JR, JS, dQ, JT int32
	var pB, pC, JU, JV, JW, pD, pE, pF, pG, pH, pI, pJ, pK, JX, JY, eX int32
	var pL, pM, ai, iS, pN, pO, pP, F, pQ, pR, pS, ad, pT, pU, pV, pW int32
	var JZ, s, pX, pY, J0, J1, pZ, p0, iT, cI, p1, p2, J2, J3, J4, hj int32
	var fH, J5, J6, J7, J8, cJ, J9, fI, Ka, Kb, Kc, p3, Kd, Ke, p4, p5 int32
	var p6, p7, bd, p8, p9, qa, Kf, Kg, Kh, qb, qc, Ki, Kj, Kk, qd, qe int32
	var Kl, Km, Kn, qf, qg, Ko, Kp, Kq, qh, qi, Kr, Ks, Kt, qj, qk, Ku int32
	var Kv, Kw, hk, fJ, Kx, Ky, Kz, KA, ct, KB, KC, iU, ql, fK, KD, KE int32
	var KF, qm, KG, KH, qn, qo, qp, qq, hl, bz, qr, qs, KI, KJ, KK, qt int32
	var qu, KL, KM, KN, hm, fL, KO, KP, KQ, KR, cK, KS, fM, KT, KU, KV int32
	var qv, KW, KX, qw, qx, qy, qz, KY, KZ, dR, eY, K0, qA, qB, K1, K2 int32
	var K3, qC, qD, qE, qF, qG, qH, qI, qJ, iV, iW, K4, qK, K5, aj, ay int32
	var qL, fN, qM, K6, K7, K8, qN, qO, K9, La, Lb, qP, qQ, Lc, Ld, Le int32
	var qR, qS, Lf, Lg, Lh, Li, Lj, Lk, qT, Ll, Lm, qU, qV, qW, qX, qY int32
	var Ln, Lo, Lp, cL, Lq, qZ, Lr, Ls, fO, iX, eZ, q0, q1, q2, q3, Lt int32
	var Lu, Lv, q4, q5, q6, q7, q8, q9, Lw, Lx, e0, an, ra, rb, rc, iY int32
	var e, rd, re, f, iZ, rf, Ly, Lz, c, rg, rh, ri, LA, LB, rj, rk int32
	var rl, h, az, rm, fP, rn, LC, LD, LE, ro, rp, LF, LG, LH, rq, rr int32
	var LI, LJ, LK, rs, rt, LL, LM, LN, hn, fQ, LO, LP, LQ, LR, bA, LS int32
	var LT, LU, i0, ru, fR, LV, LW, LX, rv, LY, LZ, rw, rx, ry, rz, ho int32
	var c9, rA, rB, L0, L3, L5, hp, fS, L7, Ma, Mb, Mc, dS, Md, fT, i1 int32
	var Me, Mf, dT, rC, rD, Mg, Mh, Mi, rE, Mj, Mk, rF, rG, i2, rH, rI int32
	var cM, rJ, rK, rL, Ml, Mm, Mn, hq, fU, Mo, Mp, Mq, Mr, dU, Ms, fV int32
	var i3, Mt, Mu, dV, rM, rN, rO, Mv, Mw, Mx, rP, My, Mz, rQ, rR, i4 int32
	var rS, rT, hr, da, rU, rV, MA, MB, MC, hs, fW, MD, ME, MF, MG, dW int32
	var MH, fX, i5, MI, MJ, dX, rW, rX, MK, ML, MM, rY, MN, MO, rZ, r0 int32
	var i6, r1, r2, db, T, r3, r4, MP, MQ, MR, r5, r6, MS, MT, MU, r7 int32
	var r8, MV, MW, MX, r9, sa, MY, MZ, M0, sb, sc, M1, M2, M3, sd, se int32
	var M4, M5, M6, ht, fY, M7, M8, M9, Na, cu, Nb, Nc, i7, sf, fZ, Nd int32
	var Ne, Nf, sg, Ng, Nh, sh, si, sj, sk, i8, be, sl, sm, Ni, Nj, Nk int32
	var sn, so, Nl, Nm, Nn, sp, sq, No, Np, Nq, sr, ss, Nr, Ns, Nt, st int32
	var su, Nu, Nv, Nw, sv, sw, Nx, Ny, Nz, i9, f0, NA, NB, NC, ND, dY int32
	var NE, f1, ja, NF, NG, dZ, sx, sy, NH, NI, NJ, sz, NK, NL, sA, sB int32
	var sC, sD, f2, sE, NM, NN, dc, hu, cv, sF, NO, NP, NQ, NR, aW, sG int32
	var sH, NS, NT, NU, sI, sJ, NV, NW, NX, sK, sL, NY, NZ, N0, sM, sN int32
	var N1, N2, N3, sO, sP, N4, N5, N6, sQ, sR, N7, N8, N9, hv, f3, Oa int32
	var Ob, Oc, Od, cN, Oe, Of, jb, sS, sT, sU, sV, sW, sX, sY, sZ, d0 int32
	var s0, s1, s2, s3, Og, Oh, Oi, s4, Oj, Ok, s5, s6, s7, s8, f4, jc int32
	var Ol, Om, dd, cw, s9, On, Oo, Op, Oq, aX, ta, tb, Or, Os, Ot, tc int32
	var td, Ou, Ov, Ow, te, tf, Ox, Oy, Oz, tg, th, OA, OB, OC, ti, tj int32
	var OD, OE, OF, tk, tl, OG, OH, OI, hw, f5, OJ, OK, OL, OM, cO, ON int32
	var OO, jd, tm, tn, to, tp, tq, tr, ts, tt, d1, tu, tv, tw, tx, OP int32
	var OQ, OR, ty, OS, OT, tz, tA, tB, tC, f6, je, OU, OV, de, cx, tD int32
	var OW, OX, OY, OZ, aA, tE, tF, O0, O1, O2, tG, tH, O3, O4, O5, tI int32
	var tJ, O6, O7, O8, tK, tL, O9, Pa, Pb, tM, tN, Pc, Pd, Pe, tO, tP int32
	var Pf, Pg, Ph, tQ, tR, Pi, Pj, Pk, hx, f7, Pl, Pm, Pn, Po, cP, Pp int32
	var Pq, jf, tS, tT, tU, tV, tW, tX, tY, tZ, d2, t0, t1, t2, t3, Pr int32
	var Ps, Pt, t4, Pu, Pv, t5, t6, t7, t8, f8, jg, Pw, Px, df, bB, t9 int32
	var Py, Pz, PA, PB, jh, PC, PD, PE, PF, aB, ua, ub, PG, PH, PI, uc int32
	var ud, PJ, PK, PL, ue, uf, PM, PN, PO, ug, uh, PP, PQ, PR, ui, uj int32
	var PS, PT, PU, uk, ul, PV, PW, PX, um, un, PY, PZ, P0, hy, f9, P1 int32
	var P2, P3, P4, cQ, P5, P6, ji, uo, up, uq, ur, us, ut, uu, uv, d3 int32
	var uw, ux, uy, uz, P7, P8, P9, uA, Qa, Qb, uB, uC, uD, uE, bC, jj int32
	var jk, Qc, Qd, Qe, Qf, aY, uF, Qg, Qh, Qi, uG, Qj, Qk, Ql, uH, Qm int32
	var Qn, Qo, uI, Qp, Qq, Qr, uJ, Qs, Qt, Qu, uK, Qv, Qw, Qx, ga, jl int32
	var Qy, Qz, QA, QB, bD, QC, QD, jm, uL, uM, uN, uO, uP, uQ, uR, QE int32
	var QF, QG, uS, QH, QI, uT, uU, uV, uW, QJ, QK, dg, jn, cy, uX, QL int32
	var QM, QN, QO, aC, uY, uZ, QP, QQ, QR, u0, u1, QS, QT, QU, u2, u3 int32
	var QV, QW, QX, u4, u5, QY, QZ, Q0, u6, u7, Q1, Q2, Q3, u8, u9, Q4 int32
	var Q5, Q6, va, vb, Q7, Q8, Q9, hz, gb, Ra, Rb, Rc, Rd, cR, Re, Rf int32
	var jo, vc, vd, ve, vf, vg, vh, vi, vj, d4, vk, vl, vm, vn, vo, Rg int32
	var Rh, Ri, vp, Rj, Rk, vq, vr, vs, vt, e1, jp, Rl, Rm, dh, cz, vu int32
	var Rn, Ro, Rp, Rq, aD, vv, vw, Rr, Rs, Rt, vx, vy, Ru, Rv, Rw, vz int32
	var vA, Rx, Ry, Rz, vB, vC, RA, RB, RC, vD, vE, RD, RE, RF, vF, vG int32
	var RG, RH, RI, vH, vI, RJ, RK, RL, hA, gc, RM, RN, RO, RP, cS, RQ int32
	var RR, jq, vJ, vK, vL, vM, vN, vO, vP, vQ, d5, vR, vS, vT, vU, RS int32
	var RT, RU, vV, RV, RW, vW, vX, vY, vZ, RX, RY, di, RZ, v0, v1, v2 int32
	var v3, R0, R1, R2, v4, v5, v6, v7, v8, v9, wa, wb, R3, R4, e2, ak int32
	var wc, wd, we, wf, hB, l, hC, wg, wh, n, e3, e4, e5, e6, gd, wi int32
	var wj, wk, R5, d, wl, wm, wn, wo, wp, wq, wr, R6, R7, ws, wt, wu int32
	var o, aE, wv, ww, ge, wx, R8, R9, Sa, wy, wz, Sb, Sc, Sd, wA, wB int32
	var Se, Sf, Sg, wC, wD, Sh, Si, Sj, hD, gf, Sk, Sl, Sm, Sn, bE, So int32
	var Sp, Sq, jr, wE, gg, Sr, Ss, St, wF, Su, Sv, wG, wH, wI, wJ, hE int32
	var bF, wK, Sw, Sx, Sy, wL, Sz, SA, SB, gh, js, SC, SD, SE, SF, cT int32
	var SG, gi, SH, SI, SJ, wM, SK, SL, wN, wO, wP, wQ, bq, wR, jt, hF int32
	var SM, SN, SO, SP, aF, wS, SQ, SR, SS, wT, ST, SU, SV, wU, SW, SX int32
	var SY, wV, SZ, S0, S1, wW, S2, S3, S4, wX, S5, S6, S7, gj, ju, S8 int32
	var S9, Ta, Tb, bG, Tc, Td, jv, wY, wZ, w0, w1, w2, w3, w4, Te, Tf int32
	var Tg, w5, Th, Ti, w6, w7, w8, w9, xa, cU, jw, Tj, Tk, Tl, Tm, aZ int32
	var xb, Tn, To, Tp, xc, Tq, Tr, Ts, xd, Tt, Tu, Tv, xe, Tw, Tx, Ty int32
	var xf, Tz, TA, TB, xg, TC, TD, TE, gk, jx, TF, TG, TH, TI, bH, TJ int32
	var TK, jy, xh, xi, xj, xk, xl, xm, xn, TL, TM, TN, xo, TO, TP, xp int32
	var xq, xr, xs, bI, xt, jz, jA, TQ, TR, TS, TT, aG, xu, TU, TV, TW int32
	var xv, TX, TY, TZ, xw, T0, T1, T2, xx, T3, T4, T5, xy, T6, T7, T8 int32
	var xz, T9, Ua, Ub, xA, Uc, Ud, Ue, gl, jB, Uf, Ug, Uh, Ui, bJ, Uj int32
	var Uk, jC, xB, xC, xD, xE, xF, xG, xH, Ul, Um, Un, xI, Uo, Up, xJ int32
	var xK, xL, xM, xN, cA, xO, Uq, Ur, Us, Ut, jD, Uu, Uv, Uw, Ux, aH int32
	var xP, Uy, Uz, UA, xQ, UB, UC, UD, xR, UE, UF, UG, xS, UH, UI, UJ int32
	var xT, UK, UL, UM, xU, UN, UO, UP, xV, UQ, UR, US, gm, jE, UT, UU int32
	var UV, UW, bK, UX, UY, jF, xW, xX, xY, xZ, x0, x1, x2, UZ, U0, U1 int32
	var x3, U2, U3, x4, x5, x6, x7, bL, x8, jG, jH, U4, U5, U6, U7, a0 int32
	var x9, U8, U9, Va, ya, Vb, Vc, Vd, yb, Ve, Vf, Vg, yc, Vh, Vi, Vj int32
	var yd, Vk, Vl, Vm, ye, Vn, Vo, Vp, gn, jI, Vq, Vr, Vs, Vt, bM, Vu int32
	var Vv, jJ, yf, yg, yh, yi, yj, yk, yl, Vw, Vx, Vy, ym, Vz, VA, yn int32
	var yo, yp, yq, yr, cV, jK, VB, VC, VD, VE, aI, ys, VF, VG, VH, yt int32
	var VI, VJ, VK, yu, VL, VM, VN, yv, VO, VP, VQ, yw, VR, VS, VT, yx int32
	var VU, VV, VW, yy, VX, VY, VZ, gp, jL, V0, V1, V2, V3, bN, V4, V5 int32
	var jM, yz, yA, yB, yC, yD, yE, yF, V6, V7, V8, yG, V9, Wa, yH, yI int32
	var yJ, yK, bO, yL, jN, jO, Wb, Wc, Wd, We, aJ, yM, Wf, Wg, Wh, yN int32
	var Wi, Wj, Wk, yO, Wl, Wm, Wn, yP, Wo, Wp, Wq, yQ, Wr, Ws, Wt, yR int32
	var Wu, Wv, Ww, yS, Wx, Wy, Wz, gq, jP, WA, WB, WC, WD, bP, WE, WF int32
	var jQ, yT, yU, yV, yW, yX, yY, yZ, WG, WH, WI, y0, WJ, WK, y1, y2 int32
	var y3, y4, WL, WM, dj, y5, WN, y6, y7, y8, y9, WO, WP, WQ, za, zb int32
	var zc, zd, ze, zf, zg, zh, zi, WR, WS, e7, al, zj, zk, zl, zm, p int32
	var zn, zo, q, zp, zq, zr, zs, zt, hG, jR, zu, WT, WU, i, zv, WV int32
	var WW, zw, zx, bQ, hH, zy, WX, WY, WZ, W0, aK, zz, zA, W1, W2, W3 int32
	var zB, zC, W4, W5, W6, zD, zE, W7, W8, W9, zF, zG, Xa, Xb, Xc, zH int32
	var zI, Xd, Xe, Xf, zJ, zK, Xg, Xh, Xi, gr, zL, Xj, Xk, Xl, Xm, bR int32
	var Xn, Xo, jS, zM, zN, zO, zP, zQ, zR, zS, Xp, Xq, Xr, zT, Xs, Xt int32
	var zU, zV, zW, zX, bS, hI, zY, Xu, Xv, Xw, Xx, aL, zZ, z0, Xy, Xz int32
	var XA, z1, z2, XB, XC, XD, z3, z4, XE, XF, XG, z5, z6, XH, XI, XJ int32
	var z7, z8, XK, XL, XM, z9, Aa, XN, XO, XP, gs, Ab, XQ, XR, XS, XT int32
	var bT, XU, XV, jT, Ac, Ad, Ae, Af, Ag, Ah, Ai, XW, XX, XY, Aj, XZ int32
	var X0, Ak, Al, Am, An, bU, hJ, Ao, X1, X2, X3, X4, aM, Ap, Aq, X5 int32
	var X6, X7, Ar, As, X8, X9, Ya, At, Au, Yb, Yc, Yd, Av, Aw, Ye, Yf int32
	var Yg, Ax, Ay, Yh, Yi, Yj, Az, AA, Yk, Yl, Ym, gt, AB, Yn, Yo, Yp int32
	var Yq, bV, Yr, Ys, jU, AC, AD, AE, AF, AG, AH, AI, Yt, Yu, Yv, AJ int32
	var Yw, Yx, AK, AL, AM, AN, bW, hK, AO, Yy, Yz, YA, YB, ao, AP, AQ int32
	var YC, YD, YE, AR, AS, YF, YG, YH, AT, AU, YI, YJ, YK, AV, AW, YL int32
	var YM, YN, AX, AY, YO, YP, YQ, AZ, A0, YR, YS, YT, A1, A2, YU, YV int32
	var YW, gu, A3, YX, YY, YZ, Y0, bX, Y1, Y2, jV, A4, A5, A6, A7, A8 int32
	var A9, Ba, Y3, Y4, Y5, Bb, Y6, Y7, Bc, Bd, Be, Bf, br, hL, Bg, Y8 int32
	var Y9, Za, Zb, jW, Zc, Zd, Ze, Zf, ap, Bh, Bi, Zg, Zh, Zi, Bj, Bk int32
	var Zj, Zk, Zl, Bl, Bm, Zm, Zn, Zo, Bn, Bo, Zp, Zq, Zr, Bp, Bq, Zs int32
	var Zt, Zu, Br, Bs, Zv, Zw, Zx, Bt, Bu, Zy, Zz, ZA, gv, Bv, ZB, ZC int32
	var ZD, ZE, bY, ZF, ZG, jX, Bw, Bx, By, Bz, BA, BB, BC, ZH, ZI, ZJ int32
	var BD, ZK, ZL, BE, BF, BG, BH, bZ, hM, BI, ZM, ZN, ZO, ZP, aq, BJ int32
	var BK, ZQ, ZR, ZS, BL, BM, ZT, ZU, ZV, BN, BO, ZW, ZX, ZY, BP, BQ int32
	var ZZ, Z0, Z1, BR, BS, Z2, Z3, Z4, BT, BU, Z5, Z6, Z7, BV, BW, Z8 int32
	var Z9, aaa, gw, BX, aab, aac, aad, aae, b0, aaf, aag, jY, BY, BZ, B0, B1 int32
	var B2, B3, B4, aah, aai, aaj, B5, aak, aal, B6, B7, B8, B9, b1, hN, Ca int32
	var aam, aan, aao, aap, ar, Cb, Cc, aaq, aar, aas, Cd, Ce, aat, aau, aav, Cf int32
	var Cg, aaw, aax, aay, Ch, Ci, aaz, aaA, aaB, Cj, Ck, aaC, aaD, aaE, Cl, Cm int32
	var aaF, aaG, aaH, Cn, Co, aaI, aaJ, aaK, gx, Cp, aaL, aaM, aaN, aaO, b2, aaP int32
	var aaQ, jZ, Cq, Cr, Cs, Ct, Cu, Cv, Cw, aaR, aaS, aaT, Cx, aaU, aaV, Cy int32
	var Cz, CA, CB, aaW, aaX, d6, aaY, CC, CD, aaZ, aa0, aa1, CE, CF, CG, CH int32
	var CI, CJ, CK, CL, CM, aa2, aa3, gy, e8, CN, CO, CP, CQ, aa4, aa5, aa6 int32
	var CR, CS, CT, aa7, aa8, aa9, aba, CU, abb, abc, gz, e9, CV, CW, CX, CY int32
	var abd, abe, abf, CZ, C0, U, d7, C1, abg, abh, abi, C2, abj, abk, abl, C3 int32
	var abm, abn, abo, C4, abp, abq, abr, C5, abs, abt, abu, C6, abv, abw, abx, gA int32
	var j0, aby, abz, abA, abB, cW, abC, abD, j1, C7, gB, C8, C9, abE, abF, abG int32
	var Da, Db, bf, Dc, hO, Dd, abH, abI, abJ, De, Df, abK, abL, abM, Dg, Dh int32
	var abN, abO, abP, hP, gC, abQ, abR, abS, abT, dk, abU, gD, Di, Dj, abV, abW int32
	var abX, Dk, Dl, b3, j2, Dm, abY, abZ, ab0, Dn, ab1, ab2, ab3, gE, j3, ab4 int32
	var ab5, ab6, ab7, dl, ab8, gF, Do, Dp, ab9, aca, acb, Dq, Dr, cX, Ds, Dt int32
	var Du, acc, acd, ace, hQ, gG, acf, acg, ach, aci, dm, acj, gH, Dv, Dw, ack int32
	var acl, acm, Dx, Dy, fa, Dz, DA, acn, aco, acp, DB, DC, DD, DE, DF, DG int32
	var DH, DI, fb, fc, fd, cB, cC, DJ, d8, DK, d9, DL, ea, j4, DM, eb int32
	var DN, fe, DO, j5, j6, j7, j8, ff, DP, fg, DQ, fh, fi, fj, DR, DS int32
	var DT, DU, j9, ka, kb, DV, kc, hR, DW, kd, fk, fl, fm, ke, DX, aN int32
	var aO, aP, aQ, aR, aS, aT, DY, kf, kg, hS, hT, hU, hV, DZ, b4, b5 int32
	var b6, b7, b8, b9, ca, D0, kh, ki, kj, kk, kl, dn, D1, do, D2, dp int32
	var km, D3, dq, D4, ec, D5, ed, ee, ef, eg, eh, D6, V, W, X, Y int32
	var Z, aa, ab, kn, ko, kp, kq, kr, ks, kt, ku, D7, D8, D9, cD, cY int32
	var cZ, c0, Ea, Eb, kv, kw, kx, hW, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej int32
	var ei, ky, kz, kA, Ek, El, Em, En, Eo, Ep, Eq, as, at, au, av, aw int32
	var ax, bs, bt, bu, bv, bw, bx, by, cE, cF, cG, cH, Er, a1, a2, a3 int32
	var a4, a5, a6, Es, hX, hY, hZ, h0, h1, h2, h3, h4, Et, kB, kC, kD int32
	var kE, kF, kG, Eu, ej, cb, cc, cd, ce, cf, cg, kH, Ev, Ew, Ex, Ey int32
	var Ez, EA, EB, h5, h6, kI, kJ, kK, EC, ED, EE, EF, EG, gI, gJ, gK int32
	var gL, gM, gN, EH, EI, EJ, EK, EL, EM, h7, bg, bh, a7, a8, a9, ba int32
	var EN, EO, EP, EQ, ER, ES, ET, EU, h8, h9, ia, ib, ic, id, ie, ig int32
	var ek, el, em, EV, EW, EX, EY, kL, EZ, E0, E1, E2, E3, E4, E5, E6 int32
	var bi, bb, bj, bk, bl, bm, bn, bo, bp, E7, E8, gO, v, w, t, x int32
	var y, z, A, B, C, D, E9, Fa, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, Fb, Fc, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, G, H, I, J, K, L, N, O int32
	var P, Q, Fd, Fe, gP, gQ, gR, gS, gT, gU, gV, en, gW, Ff, Fg, ih int32
	var ii, ij, ik, il, im, in, io, Fh, Fi, gX, gY, gZ, g0, eo, g1, g2 int32
	var Fj, Fk, c1, c2, c3, c4, c5, c6, Fl, Fm, ep, eq, er, es, et, Fn int32
	var Fo, Fp, Fq, Fr, acq, acr, acs, kV, kW, Fs, Ft, j, g, k, act, Fu int32
	var acu, acv, kX, Fv, ip, acw, Fw, Fx, acx, acy, acz, acA, c7, acB, acC, Fy int32
	var kY, kZ int32
	var acD, acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FI, I5, Je, JK, JT, J9, KB, KS, K0, Lq, LS, LT, Md, Ms, MH, Nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NE, Oe, ON, Pp, P5, QC, Re, RQ, RZ, So, Sp, SG, Tc, TJ, Uj, UX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vu, V4, WE, WN, Xn, XU, Yr, Y1, ZF, aaf, aaP, aaY, abC, abU, ab8, acj
	Fz = m.G0
	b = Fz - 256
	m.G0 = b
	FA = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[0])))
	if k0 == 0 {
		goto eC
	}
	if k0 != l0 {
		goto eD
	}
	kY = 0
	kZ = b
aQ:
	m.G0 = kZ + 256
	return kY
eC:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k1 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k1 + 1
eE:
	k2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[0]))) = l0
	g3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1]))) = g3
	iq = 0
	if g3 != 0 {
		goto eF
	}
	j = iq
	g = b
	k = 1
a:
	act = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[0])))
	if Fu == 0 {
		goto eG
	}
	acu = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[1])))
	if j^1|base.B2i32(acv == 0) != 0 {
		ip = Fu
		goto eH
	}
	kX = m.G1
	Fn1491(m, kX+52108, k, kX+4270)
	a = m.M
	Fv = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[0])))
	if Fv == 0 {
		c7 = g
		goto s
	}
	ip = Fv
eH:
	acw = m.G1
	*(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[0]))) = 0
	Fw = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Fw {
		c7 = g
		goto s
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Fx
	if Fx != 0 {
		c7 = g
		goto s
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	c7 = g
s:
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[0])))
	if acC != 0 {
		goto eI
	}
	Fy = -1
eJ:
	kY = Fy
	kZ = c7
	goto aQ
eD:
	FB = m.G1
	FC = m.G6
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	m.Env.PyErr_SetString(m, FD, FB+122903)
	a = m.M
	kY = -1
	kZ = b
	goto aQ
eF:
	k3 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < k3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = k3 + 1
eK:
	k4 = m.G1
	k5 = m.Env.PyImport_AddModuleRef(m, k4+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[2]))) = k5
	if k5 == 0 {
		j = iq
		g = b
		k = 1
		goto a
	}
	k6 = m.G1
	k7 = m.Env.PyImport_AddModuleRef(m, k6+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[3]))) = k7
	if k7 == 0 {
		j = iq
		g = b
		k = 1
		goto a
	}
	k8 = 0
	ir = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[0])))
	FF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[2])))
	FG = m.Env.PyObject_SetAttrString(m, FE, ir+95811, FF)
	a = m.M
	if !(k8 <= FG) {
		j = k8
		g = b
		k = 1
		goto a
	}
	FH = m.G7
	is = *(*int32)(unsafe.Add(a, uint32(FH)))
	if is&-65536 == 51314688 {
		goto eL
	}
	k9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(is) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(is)>>(uint(k9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	it = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = it + 52113
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = it + 54375
	la = b + 48
	FI = m.Env.PyOS_snprintf(m, la, int32(200), it+72655, b+k9)
	a = m.M
	lb = 1
	iu = 0
	FJ = m.Env.PyErr_WarnEx(m, iu, la, lb)
	a = m.M
	if FJ < iu {
		j = iu
		g = b
		k = lb
		goto a
	}
eL:
	lc = 0
	FK = m.G1
	ld = m.Env.PyTuple_New(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[4]))) = ld
	if ld == 0 {
		j = lc
		g = b
		k = 1
		goto a
	}
	le = 0
	lf = m.G1
	lg = m.Env.PyBytes_FromStringAndSize(m, lf+125320, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[5]))) = lg
	if lg == 0 {
		j = le
		g = b
		k = 1
		goto a
	}
	lh = 0
	li = m.G1
	lj = m.Env.PyUnicode_FromStringAndSize(m, li+125320, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[6]))) = lj
	if lj == 0 {
		j = lh
		g = b
		k = 1
		goto a
	}
	iv = 0
	aU = m.Env.PyBytes_FromStringAndSize(m, iv, int32(6469))
	a = m.M
	if aU == iv {
		j = iv
		g = b
		k = 1
		goto a
	}
	fx = aU + 16
	lk = 0
	ll = lk
	iw = lk
eM:
	FL = m.G1
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(FL+197696+iw))))
	eu = ll
	g4 = FM | 65280
	dr = iw + 1
eN:
	if g4&1 == 0 {
		goto eO
	}
	FN = m.G1
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(FN+197696+dr))))
	*(*uint8)(unsafe.Add(a, uint32(fx+eu))) = uint8(FO)
	lm = 1
	g6 = eu + lm
	g7 = dr + lm
eP:
	if 6469 <= uint32(g6) {
		goto eQ
	}
	if g4&512 == 0 {
		ll = g6
		iw = g7
		goto eM
	}
	eu = g6
	g4 = int32(uint32(g4) >> 1)
	dr = g7
	goto eN
eQ:
	if g7 != 3074 {
		goto eR
	}
	iB = 0
	iC = iB
	g8 = iB
	iD = iB
eS:
	FS = m.G1
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(FS+196688+g8))))
	lr = 0
	g9 = m.Env.PyUnicode_DecodeUTF8(m, fx+iC, lq, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	if g9 == lr {
		ha = g9
		goto aR
	}
	if uint32(iD) < 22 {
		ha = g9
		goto aR
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ha = FT
aR:
	if ha != 0 {
		goto eT
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ls {
		goto ah
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lt
	if lt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	j = 0
	g = b
	k = 1
	goto a
eO:
	ln = dr + 2
	FP = m.G1
	lo = FP + 197696 + dr
	lp = int32(*(*int8)(unsafe.Add(a, uint32(lo))))
	ix = lp & 255
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(lo+1))))
	if lp <= -1 {
		goto eU
	}
	iy = ln
	g5 = fy
	iz = ix
aS:
	iA = g5 + 3
	if iA == 0 {
		goto eV
	}
	base.MemoryCopy(m, fx+eu, fx+(eu-(iz+g5))+-3, iA)
eV:
	g6 = iA + eu
	g7 = iy
	goto eP
eU:
	if !(base.I32_extend8_s(fy) < 0) {
		iy = ln
		g5 = fy & 31
		iz = fy<<2&384 + ix
		goto aS
	}
	FQ = m.G1
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(FQ+197696+dr+2))))
	iy = dr + 3
	g5 = FR
	iz = fy<<7&16256 + ix
	goto aS
eR:
	acq = m.G1
	acr = m.G6
	acs = *(*int32)(unsafe.Add(a, uint32(acr)))
	m.Env.PyErr_SetString(m, acs, acq+71636)
	a = m.M
	kV = 0
	kW = 1
	Fs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Fs {
		j = kV
		g = b
		k = kW
		goto a
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Ft
	if Ft != 0 {
		j = kV
		g = b
		k = kW
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	j = kV
	g = b
	k = kW
	goto a
eW:
	iE = lu
	hb = -144
eX:
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw+197552+hb+144))))
	ly = m.Env.PyBytes_FromStringAndSize(m, fx+iE, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lw+963492+hb+1304))) = ly
	if ly != 0 {
		goto eY
	}
	iF = 0
	iG = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lz {
		j = iF
		g = b
		k = iG
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lA
	if lA != 0 {
		j = iF
		g = b
		k = iG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	j = iF
	g = b
	k = iG
	goto a
eT:
	FU = m.G1
	*(*int32)(unsafe.Add(a, uint32(FU+963492+g8+304))) = ha
	lu = iC + lq
	lv = iD + 1
	if lv != 214 {
		iC = lu
		g8 = g8 + 4
		iD = lv
		goto eS
	}
	goto eW
eZ:
	lC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lC {
		goto aT
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lD
	if lD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	iH = 304
e0:
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV+963492+iH)))
	FX = m.Env.PyObject_Hash(m, FW)
	a = m.M
	if FX == -1 {
		goto ah
	}
	lE = iH + 4
	if lE != 1304 {
		iH = lE
		goto e0
	}
	FY = m.Env.PyErr_Occurred(m)
	a = m.M
	if FY != 0 {
		goto n
	}
	FZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = FZ
	lF = 1
	fz = m.Env.PyTuple_Pack(m, lF, b)
	a = m.M
	if fz == 0 {
		goto e1
	}
	lG = m.G1
	lH = Fn1474(m, 0, lG+789968, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[7]))) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lI {
		lK = lH
		goto e2
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = lJ
	if lJ != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
e3:
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[7])))
	lK = F1
e2:
	if lK != 0 {
		goto aU
	}
e1:
	F2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F2 == 0 {
		goto aU
	}
	j = 1
	g = b
	k = lF
	goto a
eY:
	lB = hb + 4
	if lB != 0 {
		iE = iE + lx
		hb = lB
		goto eX
	}
	goto eZ
n:
	Fr = 1
	j = Fr
	g = b
	k = Fr
	goto a
aU:
	F3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F3 != 0 {
		goto n
	}
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[8])))
	if F5 == 0 {
		goto e4
	}
	iI = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[0])))
	F7 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[9])))
	F8 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[10])))
	F9 = m.Env.PyObject_SetAttr(m, F6, F7, F8)
	a = m.M
	if F9 < 0 {
		goto n
	}
e4:
	iJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iJ == 0 {
		goto n
	}
	Ga = m.G1
	Gb = m.Env.PyDict_GetItemString(m, iJ, Ga+52113)
	a = m.M
	if Gb != 0 {
		goto e5
	}
	lL = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[0])))
	Gd = m.Env.PyDict_SetItemString(m, iJ, lL+52113, Gc)
	a = m.M
	if Gd < 0 {
		goto n
	}
e5:
	Ge = Fn1475(m)
	a = m.M
	if Ge < 0 {
		goto n
	}
	Gf = Fn1476(m)
	a = m.M
	if Gf < 0 {
		goto n
	}
	Gg = Fn1477(m)
	a = m.M
	if Gg < 0 {
		goto n
	}
	Gh = Fn1478(m)
	a = m.M
	if Gh < 0 {
		goto n
	}
	r = 1
	Gi = Fn1479(m)
	a = m.M
	if !(0 <= Gi) {
		j = r
		g = b
		k = 1
		goto a
	}
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[11])))
	lM = 0
	ev = Fn1480(m, Gk, lM, lM)
	a = m.M
	if ev == 0 {
		j = r
		g = b
		k = 34
		goto a
	}
	iK = 0
	lN = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[1])))
	Gm = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[11])))
	Gn = m.Env.PyDict_SetItem(m, Gl, Gm, ev)
	a = m.M
	if iK <= Gn {
		goto e6
	}
	ek = 34
	el = ev
	em = iK
P:
	EV = ek
	EW = el
	EX = 0
	EY = em
e7:
	kL = 0
	EZ = EV
	E0 = EW
	E1 = EX
	E2 = kL
	E3 = EY
	E4 = kL
	E5 = kL
e8:
	E6 = 0
	bi = EZ
	bb = E0
	bj = E1
	bk = E6
	bl = E2
	bm = E3
	bn = E4
	bo = E6
	bp = E5
k:
	E7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < E7 {
		goto aV
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = E8
	if E8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aV:
	gO = 0
	if bk == gO {
		kM = bi
		kN = gO
		kO = bj
		kP = bl
		kQ = bm
		kR = bn
		kS = bo
		kT = bp
		kU = gO
		goto e9
	}
	v = bi
	w = bj
	t = bk
	x = bl
	y = bm
	z = bn
	A = bo
	B = bp
	C = gO
	D = gO
b:
	E9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E9 {
		goto aW
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Fa
	if Fa != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	kM = v
	kN = D
	kO = w
	kP = x
	kQ = y
	kR = z
	kS = A
	kT = B
	kU = C
e9:
	if kS == 0 {
		fn = r
		fo = b
		fp = kM
		fq = kN
		fr = kO
		fs = kP
		ft = kQ
		fu = kR
		fv = kT
		fw = kU
		goto aa
	}
	ch = r
	ci = b
	cj = kM
	ck = kN
	cl = kO
	cm = kP
	cn = kQ
	co = kR
	cp = kS
	cq = kT
	cr = kU
t:
	Fb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < Fb {
		fn = ch
		fo = ci
		fp = cj
		fq = ck
		fr = cl
		fs = cm
		ft = cn
		fu = co
		fv = cq
		fw = cr
		goto aa
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = Fc
	if Fc != 0 {
		fn = ch
		fo = ci
		fp = cj
		fq = ck
		fr = cl
		fs = cm
		ft = cn
		fu = co
		fv = cq
		fw = cr
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = cm
	ft = cn
	fu = co
	fv = cq
	fw = cr
aa:
	if fs == 0 {
		gP = fn
		gQ = fo
		gR = fp
		gS = fq
		gT = fr
		gU = ft
		gV = fu
		en = fv
		gW = fw
		goto ai
	}
	G = fn
	H = fo
	I = fp
	J = fq
	K = fr
	L = fs
	N = ft
	O = fu
	P = fv
	Q = fw
d:
	Fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Fd {
		gP = G
		gQ = H
		gR = I
		gS = J
		gT = K
		gU = N
		gV = O
		en = P
		gW = Q
		goto ai
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Fe
	if Fe != 0 {
		gP = G
		gQ = H
		gR = I
		gS = J
		gT = K
		gU = N
		gV = O
		en = P
		gW = Q
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	gP = G
	gQ = H
	gR = I
	gS = J
	gT = K
	gU = N
	gV = O
	en = P
	gW = Q
ai:
	if en == 0 {
		goto aj
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < Ff {
		goto aj
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = Fg
	if Fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aj:
	if gV == 0 {
		gX = gP
		gY = gQ
		gZ = gR
		g0 = gS
		eo = gT
		g1 = gU
		g2 = gW
		goto ak
	}
	ih = gP
	ii = gQ
	ij = gR
	ik = gS
	il = gT
	im = gU
	in = gV
	io = gW
fa:
	Fh = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Fh {
		gX = ih
		gY = ii
		gZ = ij
		g0 = ik
		eo = il
		g1 = im
		g2 = io
		goto ak
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = Fi
	if Fi != 0 {
		gX = ih
		gY = ii
		gZ = ij
		g0 = ik
		eo = il
		g1 = im
		g2 = io
		goto ak
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
	gX = ih
	gY = ii
	gZ = ij
	g0 = ik
	eo = il
	g1 = im
	g2 = io
ak:
	if eo == 0 {
		goto al
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Fj {
		goto al
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Fk
	if Fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
al:
	if g2 == 0 {
		ep = gX
		eq = gY
		er = gZ
		es = g0
		et = g1
		goto am
	}
	c1 = gX
	c2 = gY
	c3 = gZ
	c4 = g0
	c5 = g1
	c6 = g2
Q:
	Fl = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Fl {
		ep = c1
		eq = c2
		er = c3
		es = c4
		et = c5
		goto am
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Fm
	if Fm != 0 {
		ep = c1
		eq = c2
		er = c3
		es = c4
		et = c5
		goto am
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	ep = c1
	eq = c2
	er = c3
	es = c4
	et = c5
am:
	if et == 0 {
		goto an
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Fn {
		goto an
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Fo
	if Fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
an:
	if es == 0 {
		j = ep
		g = eq
		k = er
		goto a
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Fp {
		j = ep
		g = eq
		k = er
		goto a
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Fq
	if Fq != 0 {
		j = ep
		g = eq
		k = er
		goto a
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	j = ep
	g = eq
	k = er
	goto a
e6:
	lO = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < lO {
		goto aX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = lP
	if lP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aX:
	lQ = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Go
	Gp = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[13])))
	ds = Fn1480(m, Gp, b+48, 1)
	a = m.M
	if ds == 0 {
		j = 1
		g = b
		k = 35
		goto a
	}
	lR = 35
	Gq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[12])))
	ew = Fn1481(m, ds, lS)
	a = m.M
	if ew == 0 {
		ek = lR
		el = ds
		em = iK
		goto P
	}
	lT = 0
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[1])))
	Gt = m.Env.PyDict_SetItem(m, Gs, lS, ew)
	a = m.M
	if Gt < lT {
		a7 = lR
		a8 = ds
		a9 = ew
		ba = lT
		goto g
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < lU {
		goto aY
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = lV
	if lV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aY:
	lW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lW {
		goto aZ
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lX
	if lX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aZ:
	lY = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[15])))
	dt = Fn1480(m, Gv, b+48, 1)
	a = m.M
	if dt != 0 {
		goto fb
	}
	j = 1
	g = b
	k = 36
	goto a
ab:
	bi = h8
	bb = h9
	bj = ia
	bk = ib
	bl = ic
	bm = id
	bn = ie
	bo = 0
	bp = ig
	goto k
a0:
	EU = 0
	h8 = EO
	h9 = EP
	ia = EQ
	ib = ER
	ic = EU
	id = ES
	ie = ET
	ig = EU
	goto ab
g:
	EN = 0
	EO = a7
	EP = a8
	EQ = EN
	ER = a9
	ES = EN
	ET = ba
	goto a0
fb:
	lZ = 36
	Gw = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[14])))
	ex = Fn1481(m, dt, l1)
	a = m.M
	if ex == 0 {
		bg = lZ
		bh = dt
		goto i
	}
	l2 = 0
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[1])))
	Gz = m.Env.PyDict_SetItem(m, Gy, l1, ex)
	a = m.M
	if Gz < l2 {
		a7 = lZ
		a8 = dt
		a9 = ex
		ba = l2
		goto g
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < l3 {
		goto a1
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = l4
	if l4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
a1:
	l5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < l5 {
		goto a2
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = l6
	if l6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
a2:
	l7 = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GA
	GB = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[17])))
	du = Fn1480(m, GB, b+48, 1)
	a = m.M
	if du != 0 {
		goto fc
	}
	j = 1
	g = b
	k = 37
	goto a
i:
	ek = bg
	el = bh
	em = 0
	goto P
fc:
	l8 = 37
	GC = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[16])))
	ey = Fn1481(m, du, l9)
	a = m.M
	if ey == 0 {
		bg = l8
		bh = du
		goto i
	}
	ma = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[1])))
	GF = m.Env.PyDict_SetItem(m, GE, l9, ey)
	a = m.M
	if GF < ma {
		a7 = l8
		a8 = du
		a9 = ey
		ba = ma
		goto g
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < mb {
		goto a3
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = mc
	if mc != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
a3:
	md = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < md {
		goto a4
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = me
	if me != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a4:
	mf = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GG
	GH = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[19])))
	dv = Fn1480(m, GH, b+48, 1)
	a = m.M
	if dv == 0 {
		j = 1
		g = b
		k = 38
		goto a
	}
	mg = 38
	GI = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[18])))
	ez = Fn1481(m, dv, mh)
	a = m.M
	if ez == 0 {
		bg = mg
		bh = dv
		goto i
	}
	mi = 0
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[1])))
	GL = m.Env.PyDict_SetItem(m, GK, mh, ez)
	a = m.M
	if GL < mi {
		a7 = mg
		a8 = dv
		a9 = ez
		ba = mi
		goto g
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < mj {
		goto a5
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = mk
	if mk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a5:
	ml = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ml {
		goto a6
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mm
	if mm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
a6:
	mn = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[21])))
	dw = Fn1480(m, GN, b+48, 1)
	a = m.M
	if dw == 0 {
		j = 1
		g = b
		k = 39
		goto a
	}
	mo = 39
	GO = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[20])))
	eA = Fn1481(m, dw, mp)
	a = m.M
	if eA == 0 {
		bg = mo
		bh = dw
		goto i
	}
	mq = 0
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[1])))
	GR = m.Env.PyDict_SetItem(m, GQ, mp, eA)
	a = m.M
	if GR < mq {
		a7 = mo
		a8 = dw
		a9 = eA
		ba = mq
		goto g
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < mr {
		goto a7
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ms
	if ms != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
a7:
	mt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mt {
		goto a8
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mu
	if mu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
a8:
	mv = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[23])))
	dx = Fn1480(m, GT, b+48, 1)
	a = m.M
	if dx == 0 {
		j = 1
		g = b
		k = 40
		goto a
	}
	mw = 40
	GU = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[22])))
	eB = Fn1481(m, dx, mx)
	a = m.M
	if eB == 0 {
		bg = mw
		bh = dx
		goto i
	}
	my = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[1])))
	GX = m.Env.PyDict_SetItem(m, GW, mx, eB)
	a = m.M
	if GX < my {
		a7 = mw
		a8 = dx
		a9 = eB
		ba = my
		goto g
	}
	mz = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mz {
		goto a9
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = mA
	if mA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
a9:
	mB = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mB {
		goto ba
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mC
	if mC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ba:
	mD = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[25])))
	dy = Fn1480(m, GZ, b+48, 1)
	a = m.M
	if dy == 0 {
		j = 1
		g = b
		k = 41
		goto a
	}
	mE = 41
	G2 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[24])))
	eC = Fn1481(m, dy, mF)
	a = m.M
	if eC == 0 {
		bg = mE
		bh = dy
		goto i
	}
	mG = 0
	G4 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[1])))
	Ha = m.Env.PyDict_SetItem(m, G9, mF, eC)
	a = m.M
	if Ha < mG {
		a7 = mE
		a8 = dy
		a9 = eC
		ba = mG
		goto g
	}
	mH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mH {
		goto bb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mI
	if mI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bb:
	mJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mJ {
		goto bc
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mK
	if mK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bc:
	mL = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[27])))
	dz = Fn1480(m, Hc, b+48, 1)
	a = m.M
	if dz == 0 {
		j = 1
		g = b
		k = 43
		goto a
	}
	mM = 43
	Hd = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[26])))
	eD = Fn1481(m, dz, mN)
	a = m.M
	if eD == 0 {
		bg = mM
		bh = dz
		goto i
	}
	mO = 0
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[1])))
	Hg = m.Env.PyDict_SetItem(m, Hf, mN, eD)
	a = m.M
	if Hg < mO {
		a7 = mM
		a8 = dz
		a9 = eD
		ba = mO
		goto g
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mP {
		goto bd
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mQ
	if mQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bd:
	mR = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mR {
		goto be
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mS
	if mS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
be:
	mT = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hh
	Hi = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[29])))
	dA = Fn1480(m, Hi, b+48, 1)
	a = m.M
	if dA == 0 {
		j = 1
		g = b
		k = 45
		goto a
	}
	mU = 45
	Hj = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[28])))
	eE = Fn1481(m, dA, mV)
	a = m.M
	if eE == 0 {
		bg = mU
		bh = dA
		goto i
	}
	mW = 0
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[1])))
	Hm = m.Env.PyDict_SetItem(m, Hl, mV, eE)
	a = m.M
	if Hm < mW {
		a7 = mU
		a8 = dA
		a9 = eE
		ba = mW
		goto g
	}
	mX = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mX {
		goto bf
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mY
	if mY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bf:
	mZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mZ {
		goto bg
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = m0
	if m0 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bg:
	ac = m.G1
	acD = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = acE
	Hn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hn
	acF = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = acI
	Ho = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Ht
	acJ = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = acJ
	Hu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Hu
	acK = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = acK
	Hv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	eF = Fn1480(m, Hw, b+48, 25)
	a = m.M
	if eF == 0 {
		j = 1
		g = b
		k = 46
		goto a
	}
	ae = m.G1
	acL = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = acM
	Hx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hx
	acN = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = acQ
	Hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = HD
	acR = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = acR
	HE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = HE
	acS = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = acS
	HF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = HF
	iL = 0
fd:
	m1 = *(*int32)(unsafe.Add(a, uint32(b+48+iL)))
	eG = Fn1481(m, eF, m1)
	a = m.M
	if eG == 0 {
		goto bh
	}
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[1])))
	HI = m.Env.PyDict_SetItem(m, HH, m1, eG)
	a = m.M
	if HI < 0 {
		goto bh
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < m2 {
		goto bi
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = m3
	if m3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bi:
	m4 = iL + 4
	if m4 != 100 {
		iL = m4
		goto fd
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < m5 {
		goto bj
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = m6
	if m6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bj:
	m7 = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HJ
	HK = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[49])))
	dB = Fn1480(m, HK, b+48, 1)
	a = m.M
	if dB != 0 {
		goto fe
	}
	j = 1
	g = b
	k = 73
	goto a
bk:
	j = 1
	g = b
	k = 81
	goto a
bl:
	h7 = 0
	bi = EI
	bb = EJ
	bj = EK
	bk = h7
	bl = h7
	bm = EL
	bn = h7
	bo = EM
	bp = h7
	goto k
X:
	EH = 0
	G = r
	H = b
	I = gI
	J = EH
	K = gJ
	L = gK
	N = EH
	O = gL
	P = gM
	Q = gN
	goto d
bm:
	EG = 0
	gI = EC
	gJ = EG
	gK = ED
	gL = EE
	gM = EF
	gN = EG
	goto X
ao:
	EC = kI
	ED = kJ
	EE = 0
	EF = kK
	goto bm
ac:
	kI = h5
	kJ = h6
	kK = 0
	goto ao
bn:
	EV = Ez
	EW = EA
	EX = EB
	EY = 0
	goto e7
bo:
	EI = Ev
	EJ = Ew
	EK = Ex
	EL = 0
	EM = Ey
	goto bl
l:
	kH = 0
	bi = cb
	bb = cc
	bj = cd
	bk = ce
	bl = cf
	bm = kH
	bn = kH
	bo = cg
	bp = kH
	goto k
C:
	h8 = 101
	h9 = aV
	ia = bc
	ib = am
	ic = ag
	id = 0
	ie = dM
	ig = ej
	goto ab
ap:
	Eu = 0
	h8 = kB
	h9 = kC
	ia = kD
	ib = kE
	ic = kF
	id = kG
	ie = Eu
	ig = Eu
	goto ab
ad:
	Et = 0
	v = hX
	w = hY
	t = hZ
	x = h0
	y = Et
	z = h1
	A = h2
	B = h3
	C = h4
	D = Et
	goto b
h:
	Es = 0
	hX = a1
	hY = Es
	hZ = a2
	h0 = a3
	h1 = a4
	h2 = a5
	h3 = a6
	h4 = Es
	goto ad
o:
	Er = 0
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = Er
	a5 = cH
	a6 = Er
	goto h
j:
	hX = bs
	hY = 0
	hZ = bt
	h0 = bu
	h1 = bv
	h2 = bw
	h3 = bx
	h4 = by
	goto ad
e:
	bs = as
	bt = at
	bu = au
	bv = av
	bw = aw
	bx = 0
	by = ax
	goto j
bp:
	Eq = 0
	a1 = Ep
	a2 = ad
	a3 = Eq
	a4 = s
	a5 = F
	a6 = Eq
	goto h
bq:
	Eo = 0
	bi = Ek
	bb = El
	bj = Em
	bk = ad
	bl = Eo
	bm = En
	bn = s
	bo = F
	bp = Eo
	goto k
aq:
	Ek = ky
	El = kz
	Em = 0
	En = kA
	goto bq
D:
	Ek = 160
	El = bd
	Em = ei
	En = 0
	goto bq
br:
	Ej = 0
	ch = r
	ci = b
	cj = Ec
	ck = Ed
	cl = Ee
	cm = Ej
	cn = Ef
	co = Eg
	cp = Eh
	cq = Ej
	cr = Ei
	goto t
ar:
	hW = 0
	Ec = kv
	Ed = kw
	Ee = hW
	Ef = hW
	Eg = hW
	Eh = kx
	Ei = hW
	goto br
bs:
	kv = 184
	kw = Eb
	kx = aj
	goto ar
r:
	Ea = 0
	bi = cY
	bb = cZ
	bj = c0
	bk = h
	bl = c
	bm = Ea
	bn = e
	bo = f
	bp = Ea
	goto k
p:
	a1 = cD
	a2 = h
	a3 = c
	a4 = e
	a5 = f
	a6 = 0
	goto h
bt:
	bs = ho
	bt = h
	bu = c
	bv = e
	bw = f
	bx = c9
	by = D9
	goto j
bu:
	hX = hr
	hY = da
	hZ = h
	h0 = c
	h1 = e
	h2 = f
	h3 = 0
	h4 = D8
	goto ad
as:
	D7 = 0
	v = kn
	w = D7
	t = ko
	x = kp
	y = D7
	z = kq
	A = kr
	B = ks
	C = kt
	D = ku
	goto b
c:
	kn = V
	ko = W
	kp = X
	kq = Y
	kr = Z
	ks = 0
	kt = aa
	ku = ab
	goto as
E:
	D6 = 0
	bi = ef
	bb = eg
	bj = D6
	bk = h
	bl = c
	bm = eh
	bn = e
	bo = f
	bp = D6
	goto k
F:
	bs = i8
	bt = h
	bu = c
	bv = e
	bw = f
	bx = be
	by = ee
	goto j
bv:
	kn = f2
	ko = h
	kp = c
	kq = e
	kr = f
	ks = cv
	kt = dc
	ku = sF
	goto as
G:
	v = f2
	w = 0
	t = h
	x = c
	y = aW
	z = e
	A = f
	B = cv
	C = dc
	D = ed
	goto b
bw:
	D5 = 0
	v = f4
	w = cw
	t = h
	x = c
	y = D5
	z = e
	A = f
	B = D5
	C = s9
	D = dd
	goto b
H:
	v = f4
	w = cw
	t = h
	x = c
	y = aX
	z = e
	A = f
	B = 0
	C = ec
	D = dd
	goto b
bx:
	D4 = 0
	v = f6
	w = D4
	t = h
	x = c
	y = D4
	z = e
	A = f
	B = de
	C = cx
	D = tD
	goto b
u:
	v = f6
	w = 0
	t = h
	x = c
	y = aA
	z = e
	A = f
	B = de
	C = cx
	D = dq
	goto b
at:
	D3 = 0
	v = f8
	w = df
	t = h
	x = c
	y = D3
	z = e
	A = f
	B = D3
	C = km
	D = bB
	goto b
v:
	v = f8
	w = df
	t = h
	x = c
	y = aB
	z = e
	A = f
	B = 0
	C = dp
	D = bB
	goto b
I:
	D2 = 0
	bi = jk
	bb = bC
	bj = aY
	bk = h
	bl = c
	bm = D2
	bn = e
	bo = f
	bp = D2
	goto k
by:
	bi = jn
	bb = dg
	bj = uX
	bk = h
	bl = c
	bm = 0
	bn = e
	bo = f
	bp = cy
	goto k
w:
	bi = jn
	bb = dg
	bj = do
	bk = h
	bl = c
	bm = aC
	bn = e
	bo = f
	bp = cy
	goto k
bz:
	D1 = 0
	v = e1
	w = cz
	t = h
	x = c
	y = D1
	z = e
	A = f
	B = D1
	C = vu
	D = dh
	goto b
x:
	v = e1
	w = cz
	t = h
	x = c
	y = aD
	z = e
	A = f
	B = 0
	C = dn
	D = dh
	goto b
au:
	gI = kh
	gJ = 0
	gK = ki
	gL = kj
	gM = kk
	gN = kl
	goto X
m:
	D0 = 0
	ch = r
	ci = b
	cj = b4
	ck = b5
	cl = D0
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = D0
	cr = ca
	goto t
ae:
	DZ = 0
	b4 = hV
	b5 = DZ
	b6 = l
	b7 = DZ
	b8 = n
	b9 = o
	ca = d
	goto m
af:
	b4 = hS
	b5 = hT
	b6 = l
	b7 = 0
	b8 = n
	b9 = hU
	ca = d
	goto m
Y:
	kg = 0
	v = hF
	w = kg
	t = bq
	x = l
	y = kg
	z = n
	A = o
	B = kg
	C = d
	D = aF
	goto b
bA:
	kf = 0
	v = hF
	w = kf
	t = bq
	x = l
	y = kf
	z = n
	A = o
	B = kf
	C = d
	D = aF
	goto b
f:
	DY = 0
	ch = r
	ci = b
	cj = aN
	ck = aO
	cl = DY
	cm = aP
	cn = DY
	co = aQ
	cp = aR
	cq = aS
	cr = aT
	goto t
av:
	DX = 0
	ch = r
	ci = b
	cj = xa
	ck = ke
	cl = DX
	cm = l
	cn = DX
	co = n
	cp = o
	cq = cU
	cr = d
	goto t
J:
	ke = aZ
	goto av
R:
	kn = fk
	ko = fl
	kp = l
	kq = n
	kr = o
	ks = 0
	kt = d
	ku = fm
	goto as
y:
	kd = 0
	v = jA
	w = kd
	t = bI
	x = l
	y = kd
	z = n
	A = o
	B = kd
	C = d
	D = aG
	goto b
ag:
	DW = 0
	ch = r
	ci = b
	cj = xN
	ck = hR
	cl = DW
	cm = l
	cn = DW
	co = n
	cp = o
	cq = cA
	cr = d
	goto t
z:
	hR = aH
	goto ag
K:
	kc = 0
	v = jH
	w = kc
	t = bL
	x = l
	y = kc
	z = n
	A = o
	B = kc
	C = d
	D = a0
	goto b
aw:
	DV = 0
	ch = r
	ci = b
	cj = yr
	ck = kb
	cl = DV
	cm = l
	cn = DV
	co = n
	cp = o
	cq = cV
	cr = d
	goto t
A:
	kb = aI
	goto aw
B:
	ka = 0
	v = jO
	w = ka
	t = bO
	x = l
	y = ka
	z = n
	A = o
	B = ka
	C = d
	D = aJ
	goto b
bB:
	j9 = 0
	G = r
	H = b
	I = 757
	J = 0
	K = j9
	L = DS
	N = j9
	O = DT
	P = DU
	Q = j9
	goto d
S:
	DR = 0
	G = r
	H = b
	I = fh
	J = fi
	K = DR
	L = q
	N = DR
	O = fj
	P = i
	Q = p
	goto d
bC:
	DQ = 0
	G = r
	H = b
	I = 763
	J = zy
	K = DQ
	L = q
	N = DQ
	O = bQ
	P = i
	Q = p
	goto d
T:
	aN = 763
	aO = fg
	aP = q
	aQ = bQ
	aR = aK
	aS = i
	aT = p
	goto f
bD:
	DP = 0
	G = r
	H = b
	I = 791
	J = bS
	K = DP
	L = q
	N = DP
	O = zY
	P = i
	Q = p
	goto d
U:
	aN = 791
	aO = bS
	aP = q
	aQ = ff
	aR = aL
	aS = i
	aT = p
	goto f
ax:
	j8 = 0
	ch = r
	ci = b
	cj = j5
	ck = j6
	cl = j8
	cm = q
	cn = j8
	co = j8
	cp = j7
	cq = i
	cr = p
	goto t
bE:
	DO = 0
	G = r
	H = b
	I = 818
	J = Ao
	K = DO
	L = q
	N = DO
	O = bU
	P = i
	Q = p
	goto d
V:
	aN = 818
	aO = fe
	aP = q
	aQ = bU
	aR = aM
	aS = i
	aT = p
	goto f
bF:
	DN = 0
	G = r
	H = b
	I = 845
	J = bW
	K = DN
	L = q
	N = DN
	O = AO
	P = i
	Q = p
	goto d
L:
	aN = 845
	aO = bW
	aP = q
	aQ = eb
	aR = ao
	aS = i
	aT = p
	goto f
ay:
	DM = 0
	G = r
	H = b
	I = 878
	J = j4
	K = DM
	L = q
	N = DM
	O = br
	P = i
	Q = p
	goto d
M:
	aN = 878
	aO = ea
	aP = q
	aQ = br
	aR = ap
	aS = i
	aT = p
	goto f
bG:
	DL = 0
	G = r
	H = b
	I = 911
	J = bZ
	K = DL
	L = q
	N = DL
	O = BI
	P = i
	Q = p
	goto d
N:
	aN = 911
	aO = bZ
	aP = q
	aQ = d9
	aR = aq
	aS = i
	aT = p
	goto f
bH:
	DK = 0
	G = r
	H = b
	I = 944
	J = Ca
	K = DK
	L = q
	N = DK
	O = b1
	P = i
	Q = p
	goto d
O:
	aN = 944
	aO = d8
	aP = q
	aQ = b1
	aR = ar
	aS = i
	aT = p
	goto f
q:
	DJ = 0
	c1 = r
	c2 = b
	c3 = cB
	c4 = DJ
	c5 = DJ
	c6 = cC
	goto Q
W:
	EC = fb
	ED = fc
	EE = fd
	EF = 0
	goto bm
bI:
	EO = DE
	EP = DF
	EQ = DG
	ER = DH
	ES = DI
	ET = 0
	goto a0
bh:
	DD = 0
	DE = 46
	DF = eF
	DG = DD
	DH = eG
	DI = DD
	goto bI
fe:
	m8 = 73
	HL = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[48])))
	eH = Fn1481(m, dB, m9)
	a = m.M
	if eH == 0 {
		bg = m8
		bh = dB
		goto i
	}
	na = 0
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[1])))
	HO = m.Env.PyDict_SetItem(m, HN, m9, eH)
	a = m.M
	if HO < na {
		a7 = m8
		a8 = dB
		a9 = eH
		ba = na
		goto g
	}
	nb = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < nb {
		goto bJ
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = nc
	if nc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bJ:
	nd = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nd {
		goto bK
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ne
	if ne != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bK:
	nf = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HP
	HQ = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[51])))
	dC = Fn1480(m, HQ, b+48, 1)
	a = m.M
	if dC == 0 {
		j = 1
		g = b
		k = 74
		goto a
	}
	ng = 74
	HR = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[50])))
	eI = Fn1481(m, dC, nh)
	a = m.M
	if eI == 0 {
		bg = ng
		bh = dC
		goto i
	}
	ni = 0
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[1])))
	HU = m.Env.PyDict_SetItem(m, HT, nh, eI)
	a = m.M
	if HU < ni {
		a7 = ng
		a8 = dC
		a9 = eI
		ba = ni
		goto g
	}
	nj = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < nj {
		goto bL
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = nk
	if nk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bL:
	nl = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bM:
	nn = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HV
	HW = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[53])))
	dD = Fn1480(m, HW, b+48, 1)
	a = m.M
	if dD == 0 {
		j = 1
		g = b
		k = 75
		goto a
	}
	no = 75
	HX = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[52])))
	eJ = Fn1481(m, dD, np)
	a = m.M
	if eJ == 0 {
		bg = no
		bh = dD
		goto i
	}
	nq = 0
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[1])))
	H0 = m.Env.PyDict_SetItem(m, HZ, np, eJ)
	a = m.M
	if H0 < nq {
		a7 = no
		a8 = dD
		a9 = eJ
		ba = nq
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nr {
		goto bN
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ns
	if ns != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bN:
	nt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nt {
		goto bO
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nu
	if nu != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bO:
	nv = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H1
	H2 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[55])))
	dE = Fn1480(m, H2, b+48, 1)
	a = m.M
	if dE == 0 {
		j = 1
		g = b
		k = 76
		goto a
	}
	nw = 76
	H3 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[54])))
	eK = Fn1481(m, dE, nx)
	a = m.M
	if eK == 0 {
		bg = nw
		bh = dE
		goto i
	}
	ny = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[1])))
	H6 = m.Env.PyDict_SetItem(m, H5, nx, eK)
	a = m.M
	if H6 < ny {
		a7 = nw
		a8 = dE
		a9 = eK
		ba = ny
		goto g
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nz {
		goto bP
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = nA
	if nA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bP:
	nB = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nB {
		goto bQ
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nC
	if nC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bQ:
	nD = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H7
	H8 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[57])))
	dF = Fn1480(m, H8, b+48, 1)
	a = m.M
	if dF == 0 {
		j = 1
		g = b
		k = 77
		goto a
	}
	nE = 77
	H9 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[56])))
	eL = Fn1481(m, dF, nF)
	a = m.M
	if eL == 0 {
		bg = nE
		bh = dF
		goto i
	}
	nG = 0
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[1])))
	Ic = m.Env.PyDict_SetItem(m, Ib, nF, eL)
	a = m.M
	if Ic < nG {
		a7 = nE
		a8 = dF
		a9 = eL
		ba = nG
		goto g
	}
	nH = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nH {
		goto bR
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = nI
	if nI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bR:
	nJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nJ {
		goto bS
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nK
	if nK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bS:
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[18])))
	eM = Fn1482(m, Ie)
	a = m.M
	if eM == 0 {
		goto bk
	}
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[9])))
	fA = Fn1482(m, Ig)
	a = m.M
	if fA == 0 {
		kv = 81
		kw = 0
		kx = eM
		goto ar
	}
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fA
	eN = Fn1483(m, eM, b+52, -2147483647, nL)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < nM {
		goto bT
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = nN
	if nN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bT:
	nO = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < nO {
		goto bU
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = nP
	if nP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bU:
	if eN == 0 {
		goto bk
	}
	hc = 0
	nQ = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	Ii = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[58])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, eN)
	a = m.M
	if !(hc <= Ij) {
		ek = 81
		el = eN
		em = hc
		goto P
	}
	nR = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nR {
		goto bV
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = nS
	if nS != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bV:
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[42])))
	dG = Fn1482(m, Il)
	a = m.M
	if dG == 0 {
		j = 1
		g = b
		k = 86
		goto a
	}
	nT = 87
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[59])))
	eO = Fn1482(m, In)
	a = m.M
	if eO == 0 {
		ek = nT
		el = dG
		em = hc
		goto P
	}
	dH = Fn1484(m, dG, eO)
	a = m.M
	if dH == 0 {
		EI = nT
		EJ = dG
		EK = 0
		EL = hc
		EM = eO
		goto bl
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nU {
		goto bW
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nV
	if nV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bW:
	nW = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nW {
		goto bX
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = nX
	if nX != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bX:
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[43])))
	eP = Fn1482(m, Ip)
	a = m.M
	if eP == 0 {
		h5 = 88
		h6 = dH
		goto ac
	}
	dI = Fn1484(m, dH, eP)
	a = m.M
	if dI != 0 {
		goto ff
	}
	e3 = 88
	e4 = 0
	e5 = dH
	e6 = eP
Z:
	gd = 0
	ch = r
	ci = b
	cj = e3
	ck = e4
	cl = gd
	cm = e5
	cn = gd
	co = gd
	cp = e6
	cq = gd
	cr = gd
	goto t
fg:
	hG = 757
	jR = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[60])))
	WT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[61])))
	WU = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[62])))
	i = Fn1487(m, q, p, zu, zu, WT, WU)
	a = m.M
	if i != 0 {
		goto fh
	}
	kh = hG
	ki = q
	kj = al
	kk = 0
	kl = p
	goto au
bY:
	zt = 0
	ih = r
	ii = b
	ij = zp
	ik = zt
	il = zq
	im = zt
	in = zr
	io = zs
	goto fa
fi:
	if l == ak {
		goto fj
	}
	wr = 0
	R6 = m.G1
	R7 = m.Env.PyDict_SetItemString(m, d, R6+96764, ak)
	a = m.M
	if R7 < wr {
		hS = hB
		hT = wr
		hU = ak
		goto af
	}
fj:
	ws = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ws {
		goto bZ
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wt
	if wt != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bZ:
	wu = 0
	o = m.Env.PyList_New(m, wu)
	a = m.M
	if o != 0 {
		goto fk
	}
	kh = 564
	ki = l
	kj = n
	kk = wu
	kl = d
	goto au
b0:
	wq = 0
	b4 = wl
	b5 = wm
	b6 = wn
	b7 = wq
	b8 = wo
	b9 = wp
	ca = wq
	goto m
fl:
	wi = 0
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[63])))
	R5 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[61])))
	d = Fn1487(m, n, l, wk, wk, R5, wi)
	a = m.M
	if d != 0 {
		goto fi
	}
	wl = hB
	wm = wi
	wn = l
	wo = n
	wp = ak
	goto b0
ff:
	nY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nY {
		goto b1
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nZ
	if nZ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b1:
	n0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < n0 {
		goto b2
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = n1
	if n1 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b2:
	iM = 0
	n2 = 89
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[44])))
	eQ = Fn1482(m, Ir)
	a = m.M
	if eQ == iM {
		Ez = n2
		EA = dI
		EB = iM
		goto bn
	}
	dJ = Fn1484(m, dI, eQ)
	a = m.M
	if dJ == 0 {
		Ev = n2
		Ew = dI
		Ex = iM
		Ey = eQ
		goto bo
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < n3 {
		goto b3
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = n4
	if n4 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
b3:
	n5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < n5 {
		goto b4
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = n6
	if n6 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b4:
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[45])))
	eR = Fn1482(m, It)
	a = m.M
	if eR == 0 {
		h5 = 90
		h6 = dJ
		goto ac
	}
	dK = Fn1484(m, dJ, eR)
	a = m.M
	if dK == 0 {
		e3 = 90
		e4 = 0
		e5 = dJ
		e6 = eR
		goto Z
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < n7 {
		goto b5
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = n8
	if n8 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b5:
	n9 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < n9 {
		goto b6
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = oa
	if oa != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
b6:
	iN = 0
	ob = 91
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[64])))
	eS = Fn1482(m, Iv)
	a = m.M
	if eS == iN {
		Ez = ob
		EA = dK
		EB = iN
		goto bn
	}
	dL = Fn1484(m, dK, eS)
	a = m.M
	if dL == 0 {
		Ev = ob
		Ew = dK
		Ex = iN
		Ey = eS
		goto bo
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oc {
		goto b7
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = od
	if od != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
b7:
	oe = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oe {
		goto b8
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = of
	if of != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b8:
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[46])))
	eT = Fn1482(m, Ix)
	a = m.M
	if eT == 0 {
		h5 = 92
		h6 = dL
		goto ac
	}
	eU = Fn1484(m, dL, eT)
	a = m.M
	if eU == 0 {
		e3 = 92
		e4 = 0
		e5 = dL
		e6 = eT
		goto Z
	}
	og = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < og {
		goto b9
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = oh
	if oh != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
b9:
	oi = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oi {
		goto ca
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oj
	if oj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ca:
	hd = 0
	ok = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	Iz = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[65])))
	IA = m.Env.PyDict_SetItem(m, Iy, Iz, eU)
	a = m.M
	if !(hd <= IA) {
		ek = 85
		el = eU
		em = hd
		goto P
	}
	ol = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ol {
		goto cb
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = om
	if om != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cb:
	IB = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[48])))
	eV = Fn1482(m, IC)
	a = m.M
	if eV == 0 {
		j = 1
		g = b
		k = 96
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	on = 96
	af = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if af == 0 {
		ek = on
		el = eV
		em = hd
		goto P
	}
	oo = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < oo {
		goto cc
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = op
	if op != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cc:
	oq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oq {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = oq + 1
fm:
	ag = Fn1485(m, af)
	a = m.M
	if ag == 0 {
		fB = 0
		bi = on
		bb = af
		bj = fB
		bk = fB
		bl = fB
		bm = hd
		bn = fB
		bo = af
		bp = fB
		goto k
	}
	or = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < or {
		goto cd
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = os
	if os != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cd:
	aV = Fn1486(m, ag)
	a = m.M
	if aV == 0 {
		e3 = 96
		e4 = 0
		e5 = ag
		e6 = af
		goto Z
	}
	he = 96
	iO = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[66])))
	ID = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[61])))
	IE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[67])))
	am = Fn1487(m, aV, ag, ot, ot, ID, IE)
	a = m.M
	if am == 0 {
		fC = 0
		bi = he
		bb = aV
		bj = fC
		bk = fC
		bl = ag
		bm = fC
		bn = fC
		bo = af
		bp = fC
		goto k
	}
	if ag == af {
		goto fn
	}
	ou = 0
	IF = m.G1
	IG = m.Env.PyDict_SetItemString(m, am, IF+96764, af)
	a = m.M
	if IG < ou {
		cb = he
		cc = aV
		cd = ou
		ce = am
		cf = ag
		cg = af
		goto l
	}
fn:
	ov = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ov {
		goto ce
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ow
	if ow != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ce:
	ox = 0
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[12])))
	dM = Fn1482(m, II)
	a = m.M
	if dM == 0 {
		kB = 101
		kC = aV
		kD = ox
		kE = am
		kF = ag
		kG = 0
		goto ap
	}
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		oy = 0
		h8 = 101
		h9 = aV
		ia = ox
		ib = am
		ic = ag
		id = oy
		ie = dM
		ig = oy
		goto ab
	}
	oz = 0
	oA = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[68])))
	IK = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[69])))
	IL = m.Env.PyDict_SetItem(m, bc, IJ, IK)
	a = m.M
	if IL < oz {
		ej = oz
		goto C
	}
	oB = 0
	oC = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[70])))
	IN = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[71])))
	IO = m.Env.PyDict_SetItem(m, bc, IM, IN)
	a = m.M
	if IO < oB {
		ej = oB
		goto C
	}
	oD = 0
	oE = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[72])))
	IQ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[71])))
	IR = m.Env.PyDict_SetItem(m, bc, IP, IQ)
	a = m.M
	if IR < oD {
		ej = oD
		goto C
	}
	oF = 0
	oG = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[73])))
	IT = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[56])))
	IU = m.Env.PyDict_SetItem(m, bc, IS, IT)
	a = m.M
	if IU < oF {
		ej = oF
		goto C
	}
	oH = 0
	oI = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[74])))
	IW = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[26])))
	IX = m.Env.PyDict_SetItem(m, bc, IV, IW)
	a = m.M
	if IX < oH {
		ej = oH
		goto C
	}
	oJ = 0
	oK = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[75])))
	IZ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[76])))
	I0 = m.Env.PyDict_SetItem(m, bc, IY, IZ)
	a = m.M
	if I0 < oJ {
		ej = oJ
		goto C
	}
	hf = 0
	fD = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[77])))
	I2 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[61])))
	I3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[78])))
	c8 = Fn1488(m, fD+789360, hf, I1, hf, I2, I3, I4)
	a = m.M
	if c8 == hf {
		ej = hf
		goto C
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	I6 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c8)+64)) = iP
	oL = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < oL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = oL + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = bc
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
	if fE == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE
	if fE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
az:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	dN = Fn1483(m, dM, b+52, -2147483647, oM)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oN {
		goto cf
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = oO
	if oO != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cf:
	oP = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < oP {
		goto cg
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = oQ
	if oQ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
cg:
	if dN != 0 {
		goto fp
	}
	oW = 101
	oX = 0
fq:
	kB = oW
	kC = aV
	kD = 0
	kE = am
	kF = ag
	kG = oX
	goto ap
fr:
	Je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	oY = 0
	oZ = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	Jg = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[66])))
	Jh = m.Env.PyDict_SetItem(m, Jf, Jg, dO)
	a = m.M
	if Jh < oY {
		cb = he
		cc = aV
		cd = oY
		ce = am
		cf = ag
		cg = dO
		goto l
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < o0 {
		goto ch
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = o1
	if o1 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ch:
	o2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o2 {
		goto ci
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o3
	if o3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ci:
	o4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o4 {
		goto cj
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o5
	if o5 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cj:
	o6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < o6 {
		goto ck
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = o7
	if o7 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ck:
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[66])))
	eW = Fn1482(m, Jj)
	a = m.M
	if eW != 0 {
		goto fs
	}
	j = 1
	g = b
	k = 139
	goto a
fp:
	I7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	I8 = m.G16
	I9 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[80])))
	if I7 != I8 {
		goto ft
	}
	Ja = m.Env.PyDict_SetItem(m, am, oR, dN)
	a = m.M
	oS = Ja
fu:
	oT = 0
	if oT <= oS {
		goto fv
	}
	cb = 101
	cc = aV
	cd = oT
	ce = am
	cf = ag
	cg = dN
	goto l
ft:
	Jb = m.Env.PyObject_SetItem(m, am, oR, dN)
	a = m.M
	oS = Jb
	goto fu
fv:
	oU = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oU {
		goto cl
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oV
	if oV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cl:
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[66])))
	dO = Fn1489(m, aV, Jd, ag, am)
	a = m.M
	if dO != 0 {
		goto fr
	}
	oW = he
	oX = 0
	goto fq
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	ah = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ah == 0 {
		h5 = 139
		h6 = eW
		goto ac
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < o8 {
		goto cm
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = o9
	if o9 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cm:
	pa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pa {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = pa + 1
fw:
	hg = 139
	u = Fn1485(m, ah)
	a = m.M
	if u == 0 {
		hh = 0
		EZ = hg
		E0 = ah
		E1 = hh
		E2 = ah
		E3 = hh
		E4 = hh
		E5 = hh
		goto e8
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pb {
		goto cn
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pc
	if pc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cn:
	pd = 0
	R = Fn1486(m, u)
	a = m.M
	if R == 0 {
		DE = hg
		DF = ah
		DG = pd
		DH = u
		DI = 0
		goto bI
	}
	iQ = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[81])))
	Jk = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[61])))
	Jl = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[82])))
	E = Fn1487(m, R, u, pe, pe, Jk, Jl)
	a = m.M
	if E == 0 {
		kB = hg
		kC = ah
		kD = pd
		kE = u
		kF = R
		kG = 0
		goto ap
	}
	if u == ah {
		goto fx
	}
	pf = 0
	Jm = m.G1
	Jn = m.Env.PyDict_SetItemString(m, E, Jm+96764, ah)
	a = m.M
	if Jn < pf {
		cb = hg
		cc = ah
		cd = pf
		ce = u
		cf = R
		cg = E
		goto l
	}
fx:
	pg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pg {
		goto co
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ph
	if ph != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
co:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		cE = 142
		cF = u
		cG = R
		cH = E
		goto o
	}
	pi = 0
	dP = 142
	pj = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[68])))
	Jp = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[69])))
	Jq = m.Env.PyDict_SetItem(m, S, Jo, Jp)
	a = m.M
	if Jq < pi {
		cb = dP
		cc = S
		cd = pi
		ce = u
		cf = R
		cg = E
		goto l
	}
	pk = 0
	pl = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[70])))
	Js = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[71])))
	Jt = m.Env.PyDict_SetItem(m, S, Jr, Js)
	a = m.M
	if Jt < pk {
		cb = dP
		cc = S
		cd = pk
		ce = u
		cf = R
		cg = E
		goto l
	}
	pm = 0
	pn = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[72])))
	Jv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[71])))
	Jw = m.Env.PyDict_SetItem(m, S, Ju, Jv)
	a = m.M
	if Jw < pm {
		cb = dP
		cc = S
		cd = pm
		ce = u
		cf = R
		cg = E
		goto l
	}
	po = 0
	pp = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[73])))
	Jy = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[56])))
	Jz = m.Env.PyDict_SetItem(m, S, Jx, Jy)
	a = m.M
	if Jz < po {
		cb = dP
		cc = S
		cd = po
		ce = u
		cf = R
		cg = E
		goto l
	}
	pq = 0
	pr = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[74])))
	JB = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[26])))
	JC = m.Env.PyDict_SetItem(m, S, JA, JB)
	a = m.M
	if JC < pq {
		cb = dP
		cc = S
		cd = pq
		ce = u
		cf = R
		cg = E
		goto l
	}
	ps = 0
	pt = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[75])))
	JE = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[76])))
	JF = m.Env.PyDict_SetItem(m, S, JD, JE)
	a = m.M
	if JF < ps {
		cb = dP
		cc = S
		cd = ps
		ce = u
		cf = R
		cg = E
		goto l
	}
	hi = 0
	fF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[83])))
	JH = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[61])))
	JI = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	JJ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[84])))
	cs = Fn1488(m, fF+789376, hi, JG, hi, JH, JI, JJ)
	a = m.M
	if cs == hi {
		cb = dP
		cc = S
		cd = hi
		ce = u
		cf = R
		cg = E
		goto l
	}
	JK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	JL = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(cs)+64)) = iR
	pu = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pu {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = pu + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = S
	fG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fG + 1
	if fG == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	if fG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	JM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	JN = m.G16
	JO = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[80])))
	if JM != JN {
		goto fz
	}
	JP = m.Env.PyDict_SetItem(m, E, pv, cs)
	a = m.M
	pw = JP
fA:
	px = 0
	if px <= pw {
		goto fB
	}
	a1 = 142
	a2 = u
	a3 = R
	a4 = cs
	a5 = E
	a6 = px
	goto h
fz:
	JQ = m.Env.PyObject_SetItem(m, E, pv, cs)
	a = m.M
	pw = JQ
	goto fA
fB:
	py = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < py {
		goto cp
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = pz
	if pz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cp:
	pA = 139
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[81])))
	dQ = Fn1489(m, R, JS, u, E)
	a = m.M
	if dQ == 0 {
		cE = pA
		cF = u
		cG = R
		cH = E
		goto o
	}
	JT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	pB = 0
	pC = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[1])))
	JV = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[81])))
	JW = m.Env.PyDict_SetItem(m, JU, JV, dQ)
	a = m.M
	if JW < pB {
		as = pA
		at = u
		au = R
		av = dQ
		aw = E
		ax = pB
		goto e
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pD {
		goto cq
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pE
	if pE != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cq:
	pF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pF {
		goto cr
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pG
	if pG != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cr:
	pH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pH {
		goto cs
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pI
	if pI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cs:
	pJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < pJ {
		goto ct
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = pK
	if pK != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ct:
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[66])))
	eX = Fn1482(m, JY)
	a = m.M
	if eX == 0 {
		j = 1
		g = b
		k = 154
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eX
	pL = 154
	pM = 0
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		iS = 0
		a1 = pL
		a2 = eX
		a3 = iS
		a4 = pM
		a5 = iS
		a6 = iS
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < pN {
		goto cu
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = pO
	if pO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cu:
	pP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pP {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = pP + 1
fC:
	F = Fn1485(m, ai)
	a = m.M
	if F == 0 {
		pQ = 0
		a1 = pL
		a2 = ai
		a3 = ai
		a4 = pM
		a5 = pQ
		a6 = pQ
		goto h
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pR {
		goto cv
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pS
	if pS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cv:
	ad = Fn1486(m, F)
	a = m.M
	if ad == 0 {
		e3 = 154
		e4 = 0
		e5 = ai
		e6 = F
		goto Z
	}
	pT = 154
	pU = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[85])))
	JZ = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[61])))
	s = Fn1487(m, ad, F, pW, pW, JZ, pU)
	a = m.M
	if s == 0 {
		pX = 0
		bs = pT
		bt = ad
		bu = ai
		bv = pX
		bw = F
		bx = pX
		by = pU
		goto j
	}
	if F == ai {
		goto fD
	}
	pY = 0
	J0 = m.G1
	J1 = m.Env.PyDict_SetItemString(m, s, J0+96764, ai)
	a = m.M
	if J1 < pY {
		as = pT
		at = ad
		au = ai
		av = s
		aw = F
		ax = pY
		goto e
	}
fD:
	pZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pZ {
		goto cw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = p0
	if p0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cw:
	iT = 155
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Ep = iT
		goto bp
	}
	p1 = 0
	p2 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[75])))
	J3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[86])))
	J4 = m.Env.PyDict_SetItem(m, cI, J2, J3)
	a = m.M
	if J4 < p1 {
		as = iT
		at = ad
		au = cI
		av = s
		aw = F
		ax = p1
		goto e
	}
	hj = 0
	fH = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[87])))
	J6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[61])))
	J7 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	J8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[88])))
	cJ = Fn1488(m, fH+789392, hj, J5, hj, J6, J7, J8)
	a = m.M
	if cJ == hj {
		as = iT
		at = ad
		au = cI
		av = s
		aw = F
		ax = hj
		goto e
	}
	J9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	fI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fI + 1
	if fI == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fI
	if fI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aB:
	Ka = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Kb = m.G16
	Kc = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[89])))
	if Ka != Kb {
		goto fE
	}
	Kd = m.Env.PyDict_SetItem(m, s, p3, cJ)
	a = m.M
	p4 = Kd
fF:
	p5 = 0
	if p5 <= p4 {
		goto fG
	}
	ky = 155
	kz = cJ
	kA = p5
	goto aq
fE:
	Ke = m.Env.PyObject_SetItem(m, s, p3, cJ)
	a = m.M
	p4 = Ke
	goto fF
fG:
	p6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < p6 {
		goto cx
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = p7
	if p7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cx:
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		p8 = 0
		a1 = 160
		a2 = ad
		a3 = p8
		a4 = s
		a5 = F
		a6 = p8
		goto h
	}
	p9 = 0
	qa = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[68])))
	Kg = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[69])))
	Kh = m.Env.PyDict_SetItem(m, bd, Kf, Kg)
	a = m.M
	if Kh < p9 {
		ei = p9
		goto D
	}
	qb = 0
	qc = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[70])))
	Kj = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[71])))
	Kk = m.Env.PyDict_SetItem(m, bd, Ki, Kj)
	a = m.M
	if Kk < qb {
		ei = qb
		goto D
	}
	qd = 0
	qe = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[72])))
	Km = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[71])))
	Kn = m.Env.PyDict_SetItem(m, bd, Kl, Km)
	a = m.M
	if Kn < qd {
		ei = qd
		goto D
	}
	qf = 0
	qg = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[73])))
	Kp = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[56])))
	Kq = m.Env.PyDict_SetItem(m, bd, Ko, Kp)
	a = m.M
	if Kq < qf {
		ei = qf
		goto D
	}
	qh = 0
	qi = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[74])))
	Ks = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[26])))
	Kt = m.Env.PyDict_SetItem(m, bd, Kr, Ks)
	a = m.M
	if Kt < qh {
		ei = qh
		goto D
	}
	qj = 0
	qk = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[75])))
	Kv = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[76])))
	Kw = m.Env.PyDict_SetItem(m, bd, Ku, Kv)
	a = m.M
	if Kw < qj {
		ei = qj
		goto D
	}
	hk = 0
	fJ = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[90])))
	Ky = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[61])))
	Kz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	KA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[91])))
	ct = Fn1488(m, fJ+789408, hk, Kx, hk, Ky, Kz, KA)
	a = m.M
	if ct == hk {
		ei = hk
		goto D
	}
	KB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	KC = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(ct)+64)) = iU
	ql = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < ql {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = ql + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bd
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK + 1
	if fK == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aC:
	KD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	KE = m.G16
	KF = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[80])))
	if KD != KE {
		goto fI
	}
	KG = m.Env.PyDict_SetItem(m, s, qm, ct)
	a = m.M
	qn = KG
fJ:
	qo = 0
	if qo <= qn {
		goto fK
	}
	a1 = 160
	a2 = ad
	a3 = ct
	a4 = s
	a5 = F
	a6 = qo
	goto h
fI:
	KH = m.Env.PyObject_SetItem(m, s, qm, ct)
	a = m.M
	qn = KH
	goto fJ
fK:
	qp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qp {
		goto cy
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qq
	if qq != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cy:
	hl = 176
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		Ep = hl
		goto bp
	}
	qr = 0
	qs = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[92])))
	KJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[66])))
	KK = m.Env.PyDict_SetItem(m, bz, KI, KJ)
	a = m.M
	if KK < qr {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = qr
		goto e
	}
	qt = 0
	qu = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[75])))
	KM = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[86])))
	KN = m.Env.PyDict_SetItem(m, bz, KL, KM)
	a = m.M
	if KN < qt {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = qt
		goto e
	}
	hm = 0
	fL = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[93])))
	KP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[61])))
	KQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	KR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[94])))
	cK = Fn1488(m, fL+789424, hm, KO, hm, KP, KQ, KR)
	a = m.M
	if cK == hm {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = hm
		goto e
	}
	KS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = bz
	fM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fM + 1
	if fM == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	KT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	KU = m.G16
	KV = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[95])))
	if KT != KU {
		goto fL
	}
	KW = m.Env.PyDict_SetItem(m, s, qv, cK)
	a = m.M
	qw = KW
fM:
	qx = 0
	if qx <= qw {
		goto fN
	}
	ky = 176
	kz = cK
	kA = qx
	goto aq
fL:
	KX = m.Env.PyObject_SetItem(m, s, qv, cK)
	a = m.M
	qw = KX
	goto fM
fN:
	qy = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qy {
		goto cz
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qz
	if qz != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cz:
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[85])))
	dR = Fn1489(m, ad, KZ, F, s)
	a = m.M
	if dR == 0 {
		eY = 0
		v = 154
		w = eY
		t = ad
		x = eY
		y = eY
		z = s
		A = F
		B = eY
		C = eY
		D = eY
		goto b
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	qA = 0
	qB = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[1])))
	K2 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[85])))
	K3 = m.Env.PyDict_SetItem(m, K1, K2, dR)
	a = m.M
	if !(qA <= K3) {
		ky = 154
		kz = dR
		kA = qA
		goto aq
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < qC {
		goto cA
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = qD
	if qD != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cA:
	qE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qE {
		goto cB
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qF
	if qF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cB:
	qG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qG {
		goto cC
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qH
	if qH != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cC:
	qI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qI {
		goto cD
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qJ
	if qJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cD:
	iV = 0
	iW = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[4])))
	qK = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[96])))
	K5 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[61])))
	aj = Fn1487(m, iV, K4, qK, qK, K5, iV)
	a = m.M
	if aj == 0 {
		j = 1
		g = b
		k = 184
		goto a
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		Eb = iV
		goto bs
	}
	qL = 0
	fN = 184
	qM = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[97])))
	K7 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[69])))
	K8 = m.Env.PyDict_SetItem(m, ay, K6, K7)
	a = m.M
	if K8 < qL {
		cE = fN
		cF = ay
		cG = qL
		cH = aj
		goto o
	}
	qN = 0
	qO = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[98])))
	La = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[99])))
	Lb = m.Env.PyDict_SetItem(m, ay, K9, La)
	a = m.M
	if Lb < qN {
		cE = fN
		cF = ay
		cG = qN
		cH = aj
		goto o
	}
	qP = 0
	qQ = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[100])))
	Ld = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[99])))
	Le = m.Env.PyDict_SetItem(m, ay, Lc, Ld)
	a = m.M
	if Le < qP {
		cE = fN
		cF = ay
		cG = qP
		cH = aj
		goto o
	}
	qR = 0
	qS = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[101])))
	Lg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[102])))
	Lh = m.Env.PyDict_SetItem(m, ay, Lf, Lg)
	a = m.M
	if Lh < qR {
		cE = fN
		cF = ay
		cG = qR
		cH = aj
		goto o
	}
	Li = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Lj = m.G16
	Lk = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[103])))
	if Li != Lj {
		goto fO
	}
	Ll = m.Env.PyDict_SetItem(m, aj, qT, ay)
	a = m.M
	qU = Ll
fP:
	qV = 0
	if qU < qV {
		cE = fN
		cF = ay
		cG = qV
		cH = aj
		goto o
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qW {
		goto cE
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qX
	if qX != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cE:
	qY = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[4])))
	Lo = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[96])))
	Lp = m.G8
	cL = Fn1489(m, Lp, Lo, Ln, aj)
	a = m.M
	if cL != 0 {
		goto fQ
	}
	Eb = 0
	goto bs
fO:
	Lm = m.Env.PyObject_SetItem(m, aj, qT, ay)
	a = m.M
	qU = Lm
	goto fP
fQ:
	Lq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	qZ = 183
	Lr = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[16])))
	fO = Fn1482(m, Ls)
	a = m.M
	if fO == 0 {
		cE = qZ
		cF = cL
		cG = 0
		cH = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iX
	eZ = Fn1483(m, fO, b+52, -2147483647, iX)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < q0 {
		goto cF
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = q1
	if q1 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
cF:
	if eZ == 0 {
		cE = qZ
		cF = cL
		cG = iX
		cH = aj
		goto o
	}
	q2 = 0
	q3 = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[1])))
	Lu = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[96])))
	Lv = m.Env.PyDict_SetItem(m, Lt, Lu, eZ)
	a = m.M
	if !(q2 <= Lv) {
		a1 = 184
		a2 = cL
		a3 = q2
		a4 = eZ
		a5 = aj
		a6 = 0
		goto h
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < q4 {
		goto cG
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = q5
	if q5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cG:
	q6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < q6 {
		goto cH
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = q7
	if q7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cH:
	q8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < q8 {
		goto cI
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = q9
	if q9 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cI:
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[48])))
	e0 = Fn1482(m, Lx)
	a = m.M
	if e0 == 0 {
		j = 1
		g = b
		k = 191
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		kv = 191
		kw = 0
		kx = e0
		goto ar
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ra {
		goto cJ
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = rb
	if rb != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cJ:
	rc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rc {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rc + 1
fR:
	iY = 191
	e = Fn1485(m, an)
	a = m.M
	if e == 0 {
		cE = iY
		cF = an
		cG = 0
		cH = an
		goto o
	}
	rd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rd {
		goto cK
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = re
	if re != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cK:
	f = Fn1486(m, e)
	a = m.M
	if f != 0 {
		goto fS
	}
	rg = 0
fT:
	rh = 0
	bs = iY
	bt = an
	bu = rh
	bv = e
	bw = rg
	bx = rh
	by = 0
	goto j
fU:
	if e == an {
		goto fV
	}
	ri = 0
	LA = m.G1
	LB = m.Env.PyDict_SetItemString(m, c, LA+96764, an)
	a = m.M
	if LB < ri {
		as = iY
		at = an
		au = c
		av = e
		aw = f
		ax = ri
		goto e
	}
fV:
	rj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rj {
		goto cL
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rk
	if rk != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cL:
	rl = 0
	h = m.Env.PyList_New(m, rl)
	a = m.M
	if h != 0 {
		goto fW
	}
	wl = 191
	wm = rl
	wn = c
	wo = e
	wp = f
	goto b0
fS:
	iZ = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[76])))
	Ly = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[61])))
	Lz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[104])))
	c = Fn1487(m, f, e, rf, rf, Ly, Lz)
	a = m.M
	if c != 0 {
		goto fU
	}
	rg = f
	goto fT
fW:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		a1 = 198
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	rm = 0
	fP = 198
	rn = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[68])))
	LD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[69])))
	LE = m.Env.PyDict_SetItem(m, az, LC, LD)
	a = m.M
	if LE < rm {
		cY = fP
		cZ = az
		c0 = rm
		goto r
	}
	ro = 0
	rp = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[70])))
	LG = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[71])))
	LH = m.Env.PyDict_SetItem(m, az, LF, LG)
	a = m.M
	if LH < ro {
		cY = fP
		cZ = az
		c0 = ro
		goto r
	}
	rq = 0
	rr = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[72])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[71])))
	LK = m.Env.PyDict_SetItem(m, az, LI, LJ)
	a = m.M
	if LK < rq {
		cY = fP
		cZ = az
		c0 = rq
		goto r
	}
	rs = 0
	rt = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[75])))
	LM = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[86])))
	LN = m.Env.PyDict_SetItem(m, az, LL, LM)
	a = m.M
	if LN < rs {
		cY = fP
		cZ = az
		c0 = rs
		goto r
	}
	hn = 0
	fQ = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[105])))
	LP = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[61])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	LR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[106])))
	bA = Fn1488(m, fQ+789440, hn, LO, hn, LP, LQ, LR)
	a = m.M
	if bA == hn {
		cY = fP
		cZ = az
		c0 = hn
		goto r
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	LT = m.Env.PyList_Append(m, h, bA)
	a = m.M
	LU = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = i0
	ru = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ru {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = ru + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = az
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fR + 1
	if fR == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	LV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	LW = m.G16
	LX = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[89])))
	if LV != LW {
		goto fY
	}
	LY = m.Env.PyDict_SetItem(m, c, rv, bA)
	a = m.M
	rw = LY
fZ:
	rx = 0
	if rx <= rw {
		goto f0
	}
	bs = 198
	bt = h
	bu = c
	bv = e
	bw = f
	bx = rx
	by = bA
	goto j
fY:
	LZ = m.Env.PyObject_SetItem(m, c, rv, bA)
	a = m.M
	rw = LZ
	goto fZ
f0:
	ry = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ry {
		goto cM
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rz
	if rz != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cM:
	ho = 211
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		cD = ho
		goto p
	}
	rA = 0
	rB = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[75])))
	L3 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[69])))
	L5 = m.Env.PyDict_SetItem(m, c9, L0, L3)
	a = m.M
	if L5 < rA {
		D9 = rA
		goto bt
	}
	hp = 0
	fS = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[108])))
	Ma = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[61])))
	Mb = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Mc = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[109])))
	dS = Fn1488(m, fS+789456, hp, L7, hp, Ma, Mb, Mc)
	a = m.M
	if dS == hp {
		D9 = hp
		goto bt
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = c9
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT + 1
	if fT == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aF:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	Me = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = Fn1483(m, Mf, b+52, -2147483647, i1)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < rC {
		goto cN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = rD
	if rD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cN:
	if dT == 0 {
		as = ho
		at = h
		au = c
		av = e
		aw = f
		ax = i1
		goto e
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mh = m.G16
	Mi = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[68])))
	if Mg != Mh {
		goto f1
	}
	Mj = m.Env.PyDict_SetItem(m, c, rE, dT)
	a = m.M
	rF = Mj
f2:
	rG = 0
	if rG <= rF {
		goto f3
	}
	i2 = 0
	v = ho
	w = i2
	t = h
	x = c
	y = i2
	z = e
	A = f
	B = i2
	C = dT
	D = rG
	goto b
f1:
	Mk = m.Env.PyObject_SetItem(m, c, rE, dT)
	a = m.M
	rF = Mk
	goto f2
f3:
	rH = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < rH {
		goto cO
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = rI
	if rI != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cO:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		a1 = 218
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	rJ = 0
	rK = 218
	rL = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[75])))
	Mm = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[71])))
	Mn = m.Env.PyDict_SetItem(m, cM, Ml, Mm)
	a = m.M
	if Mn < rJ {
		cY = rK
		cZ = cM
		c0 = rJ
		goto r
	}
	hq = 0
	fU = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[111])))
	Mp = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[61])))
	Mq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	Mr = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[112])))
	dU = Fn1488(m, fU+789472, hq, Mo, hq, Mp, Mq, Mr)
	a = m.M
	if dU == hq {
		cY = rK
		cZ = cM
		c0 = hq
		goto r
	}
	Ms = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = cM
	fV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fV {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fV + 1
	if fV == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fV
	if fV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aG:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i3
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = Fn1483(m, Mu, b+52, -2147483647, i3)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < rM {
		goto cP
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rN
	if rN != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cP:
	rO = 218
	if dV == 0 {
		as = rO
		at = h
		au = c
		av = e
		aw = f
		ax = i3
		goto e
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mw = m.G16
	Mx = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[70])))
	if Mv != Mw {
		goto f4
	}
	My = m.Env.PyDict_SetItem(m, c, rP, dV)
	a = m.M
	rQ = My
f5:
	rR = 0
	if rR <= rQ {
		goto f6
	}
	i4 = 0
	v = rO
	w = i4
	t = h
	x = c
	y = i4
	z = e
	A = f
	B = i4
	C = dV
	D = rR
	goto b
f4:
	Mz = m.Env.PyObject_SetItem(m, c, rP, dV)
	a = m.M
	rQ = Mz
	goto f5
f6:
	rS = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < rS {
		goto cQ
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = rT
	if rT != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cQ:
	hr = 225
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		cD = hr
		goto p
	}
	rU = 0
	rV = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[75])))
	MB = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[71])))
	MC = m.Env.PyDict_SetItem(m, da, MA, MB)
	a = m.M
	if MC < rU {
		D8 = rU
		goto bu
	}
	hs = 0
	fW = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[113])))
	ME = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[61])))
	MF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	MG = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[114])))
	dW = Fn1488(m, fW+789488, hs, MD, hs, ME, MF, MG)
	a = m.M
	if dW == hs {
		D8 = hs
		goto bu
	}
	MH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = da
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	if fX == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX
	if fX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aH:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	dX = Fn1483(m, MJ, b+52, -2147483647, i5)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < rW {
		goto cR
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = rX
	if rX != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cR:
	if dX == 0 {
		as = hr
		at = h
		au = c
		av = e
		aw = f
		ax = i5
		goto e
	}
	MK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ML = m.G16
	MM = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[72])))
	if MK != ML {
		goto f7
	}
	MN = m.Env.PyDict_SetItem(m, c, rY, dX)
	a = m.M
	rZ = MN
f8:
	r0 = 0
	if r0 <= rZ {
		goto f9
	}
	i6 = 0
	v = hr
	w = i6
	t = h
	x = c
	y = i6
	z = e
	A = f
	B = i6
	C = dX
	D = r0
	goto b
f7:
	MO = m.Env.PyObject_SetItem(m, c, rY, dX)
	a = m.M
	rZ = MO
	goto f8
f9:
	r1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < r1 {
		goto cS
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = r2
	if r2 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cS:
	db = 232
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		cD = db
		goto p
	}
	r3 = 0
	r4 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[68])))
	MQ = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[69])))
	MR = m.Env.PyDict_SetItem(m, T, MP, MQ)
	a = m.M
	if MR < r3 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r3
		goto c
	}
	r5 = 0
	r6 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[115])))
	MT = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[116])))
	MU = m.Env.PyDict_SetItem(m, T, MS, MT)
	a = m.M
	if MU < r5 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r5
		goto c
	}
	r7 = 0
	r8 = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[117])))
	MW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[69])))
	MX = m.Env.PyDict_SetItem(m, T, MV, MW)
	a = m.M
	if MX < r7 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r7
		goto c
	}
	r9 = 0
	sa = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[118])))
	MZ = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[69])))
	M0 = m.Env.PyDict_SetItem(m, T, MY, MZ)
	a = m.M
	if M0 < r9 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r9
		goto c
	}
	sb = 0
	sc = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[119])))
	M2 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[102])))
	M3 = m.Env.PyDict_SetItem(m, T, M1, M2)
	a = m.M
	if M3 < sb {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = sb
		goto c
	}
	sd = 0
	se = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[75])))
	M5 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[96])))
	M6 = m.Env.PyDict_SetItem(m, T, M4, M5)
	a = m.M
	if M6 < sd {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = sd
		goto c
	}
	ht = 0
	fY = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[120])))
	M8 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[61])))
	M9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	Na = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[121])))
	cu = Fn1488(m, fY+789504, ht, M7, ht, M8, M9, Na)
	a = m.M
	if cu == ht {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = ht
		goto c
	}
	Nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	Nc = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(cu)+64)) = i7
	sf = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < sf {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = sf + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = T
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ + 1
	if fZ == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ
	if fZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ne = m.G16
	Nf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[123])))
	if Nd != Ne {
		goto gb
	}
	Ng = m.Env.PyDict_SetItem(m, c, sg, cu)
	a = m.M
	sh = Ng
gc:
	si = 0
	if si <= sh {
		goto gd
	}
	ef = 232
	eg = cu
	eh = si
	goto E
gb:
	Nh = m.Env.PyObject_SetItem(m, c, sg, cu)
	a = m.M
	sh = Nh
	goto gc
gd:
	sj = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < sj {
		goto cT
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = sk
	if sk != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cT:
	i8 = 274
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		cD = i8
		goto p
	}
	sl = 0
	sm = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[68])))
	Nj = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[69])))
	Nk = m.Env.PyDict_SetItem(m, be, Ni, Nj)
	a = m.M
	if Nk < sl {
		ee = sl
		goto F
	}
	sn = 0
	so = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[124])))
	Nm = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[69])))
	Nn = m.Env.PyDict_SetItem(m, be, Nl, Nm)
	a = m.M
	if Nn < sn {
		ee = sn
		goto F
	}
	sp = 0
	sq = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[117])))
	Np = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[69])))
	Nq = m.Env.PyDict_SetItem(m, be, No, Np)
	a = m.M
	if Nq < sp {
		ee = sp
		goto F
	}
	sr = 0
	ss = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[118])))
	Ns = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[69])))
	Nt = m.Env.PyDict_SetItem(m, be, Nr, Ns)
	a = m.M
	if Nt < sr {
		ee = sr
		goto F
	}
	st = 0
	su = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[125])))
	Nv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[96])))
	Nw = m.Env.PyDict_SetItem(m, be, Nu, Nv)
	a = m.M
	if Nw < st {
		ee = st
		goto F
	}
	sv = 0
	sw = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[75])))
	Ny = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[86])))
	Nz = m.Env.PyDict_SetItem(m, be, Nx, Ny)
	a = m.M
	if Nz < sv {
		ee = sv
		goto F
	}
	i9 = 0
	f0 = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[126])))
	NB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[61])))
	NC = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	ND = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[127])))
	dY = Fn1488(m, f0+789520, 1, NA, i9, NB, NC, ND)
	a = m.M
	if dY == i9 {
		ee = i9
		goto F
	}
	NE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = be
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f1 + 1
	if f1 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aJ:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	dZ = Fn1483(m, NG, b+52, -2147483647, ja)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < sx {
		goto cU
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = sy
	if sy != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cU:
	if dZ == 0 {
		as = i8
		at = h
		au = c
		av = e
		aw = f
		ax = ja
		goto e
	}
	NH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NI = m.G16
	NJ = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[129])))
	if NH != NI {
		goto ge
	}
	NK = m.Env.PyDict_SetItem(m, c, sz, dZ)
	a = m.M
	sA = NK
gf:
	sB = 0
	if sB <= sA {
		goto gg
	}
	ef = 274
	eg = dZ
	eh = sB
	goto E
ge:
	NL = m.Env.PyObject_SetItem(m, c, sz, dZ)
	a = m.M
	sA = NL
	goto gf
gg:
	sC = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < sC {
		goto cV
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sD
	if sD != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cV:
	f2 = 293
	sE = 0
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[12])))
	dc = Fn1482(m, NN)
	a = m.M
	if dc == 0 {
		hu = 0
		v = f2
		w = hu
		t = h
		x = c
		y = hu
		z = e
		A = f
		B = hu
		C = hu
		D = sE
		goto b
	}
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		V = f2
		W = h
		X = c
		Y = e
		Z = f
		aa = dc
		ab = sE
		goto c
	}
	sF = 0
	NO = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[130])))
	NQ = m.G5
	NR = m.Env.PyDict_SetItem(m, cv, NP, NQ)
	a = m.M
	if NR < sF {
		goto bv
	}
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto bv
	}
	sG = 0
	sH = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[68])))
	NT = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[69])))
	NU = m.Env.PyDict_SetItem(m, aW, NS, NT)
	a = m.M
	if NU < sG {
		ed = sG
		goto G
	}
	sI = 0
	sJ = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[117])))
	NW = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[69])))
	NX = m.Env.PyDict_SetItem(m, aW, NV, NW)
	a = m.M
	if NX < sI {
		ed = sI
		goto G
	}
	sK = 0
	sL = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[118])))
	NZ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[69])))
	N0 = m.Env.PyDict_SetItem(m, aW, NY, NZ)
	a = m.M
	if N0 < sK {
		ed = sK
		goto G
	}
	sM = 0
	sN = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[130])))
	N2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[131])))
	N3 = m.Env.PyDict_SetItem(m, aW, N1, N2)
	a = m.M
	if N3 < sM {
		ed = sM
		goto G
	}
	sO = 0
	sP = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[74])))
	N5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[26])))
	N6 = m.Env.PyDict_SetItem(m, aW, N4, N5)
	a = m.M
	if N6 < sO {
		ed = sO
		goto G
	}
	sQ = 0
	sR = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[75])))
	N8 = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[132])))
	N9 = m.Env.PyDict_SetItem(m, aW, N7, N8)
	a = m.M
	if N9 < sQ {
		ed = sQ
		goto G
	}
	hv = 0
	f3 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[133])))
	Ob = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[61])))
	Oc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	Od = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[134])))
	cN = Fn1488(m, f3+789536, hv, Oa, hv, Ob, Oc, Od)
	a = m.M
	if cN == hv {
		ed = hv
		goto G
	}
	Oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	Of = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(cN)+64)) = jb
	sS = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < sS {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = sS + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(cN)+68)) = cv
	sT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sT {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = sT + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = aW
	sU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sU {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = sU + 1
gj:
	sV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sV {
		goto cW
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sW
	if sW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cW:
	sX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sX {
		goto cX
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = sY
	if sY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cX:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	d0 = Fn1483(m, dc, b+52, -2147483647, sZ)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < s0 {
		goto cY
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = s1
	if s1 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cY:
	s2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < s2 {
		goto cZ
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = s3
	if s3 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cZ:
	if d0 == 0 {
		cD = f2
		goto p
	}
	Og = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Oh = m.G16
	Oi = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[136])))
	if Og != Oh {
		goto gk
	}
	Oj = m.Env.PyDict_SetItem(m, c, s4, d0)
	a = m.M
	s5 = Oj
gl:
	s6 = 0
	if s6 <= s5 {
		goto gm
	}
	ef = 293
	eg = d0
	eh = s6
	goto E
gk:
	Ok = m.Env.PyObject_SetItem(m, c, s4, d0)
	a = m.M
	s5 = Ok
	goto gl
gm:
	s7 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < s7 {
		goto c0
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = s8
	if s8 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
c0:
	f4 = 312
	jc = 0
	Ol = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[12])))
	dd = Fn1482(m, Om)
	a = m.M
	if dd == jc {
		as = f4
		at = h
		au = c
		av = e
		aw = f
		ax = jc
		goto e
	}
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		V = f4
		W = h
		X = c
		Y = e
		Z = f
		aa = jc
		ab = dd
		goto c
	}
	s9 = 0
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[130])))
	Op = m.G5
	Oq = m.Env.PyDict_SetItem(m, cw, Oo, Op)
	a = m.M
	if Oq < s9 {
		goto bw
	}
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		goto bw
	}
	ta = 0
	tb = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[68])))
	Os = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[69])))
	Ot = m.Env.PyDict_SetItem(m, aX, Or, Os)
	a = m.M
	if Ot < ta {
		ec = ta
		goto H
	}
	tc = 0
	td = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[117])))
	Ov = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[69])))
	Ow = m.Env.PyDict_SetItem(m, aX, Ou, Ov)
	a = m.M
	if Ow < tc {
		ec = tc
		goto H
	}
	te = 0
	tf = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[118])))
	Oy = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[69])))
	Oz = m.Env.PyDict_SetItem(m, aX, Ox, Oy)
	a = m.M
	if Oz < te {
		ec = te
		goto H
	}
	tg = 0
	th = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[130])))
	OB = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[131])))
	OC = m.Env.PyDict_SetItem(m, aX, OA, OB)
	a = m.M
	if OC < tg {
		ec = tg
		goto H
	}
	ti = 0
	tj = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[74])))
	OE = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[26])))
	OF = m.Env.PyDict_SetItem(m, aX, OD, OE)
	a = m.M
	if OF < ti {
		ec = ti
		goto H
	}
	tk = 0
	tl = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[75])))
	OH = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[38])))
	OI = m.Env.PyDict_SetItem(m, aX, OG, OH)
	a = m.M
	if OI < tk {
		ec = tk
		goto H
	}
	hw = 0
	f5 = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[137])))
	OK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[61])))
	OL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	OM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[138])))
	cO = Fn1488(m, f5+789552, hw, OJ, hw, OK, OL, OM)
	a = m.M
	if cO == hw {
		ec = hw
		goto H
	}
	ON = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	OO = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(cO)+64)) = jd
	tm = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < tm {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = tm + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(cO)+68)) = cw
	tn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tn {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = tn + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = aX
	to = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < to {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = to + 1
gq:
	tp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tp {
		goto c1
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tq
	if tq != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c1:
	tr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < tr {
		goto c2
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ts
	if ts != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
c2:
	tt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	d1 = Fn1483(m, dd, b+52, -2147483647, tt)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tu {
		goto c3
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tv
	if tv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
c3:
	tw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < tw {
		goto c4
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = tx
	if tx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
c4:
	if d1 == 0 {
		cD = f4
		goto p
	}
	OP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OQ = m.G16
	OR = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[139])))
	if OP != OQ {
		goto gr
	}
	OS = m.Env.PyDict_SetItem(m, c, ty, d1)
	a = m.M
	tz = OS
gs:
	tA = 0
	if tA <= tz {
		goto gt
	}
	ef = 312
	eg = d1
	eh = tA
	goto E
gr:
	OT = m.Env.PyObject_SetItem(m, c, ty, d1)
	a = m.M
	tz = OT
	goto gs
gt:
	tB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < tB {
		goto c5
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = tC
	if tC != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
c5:
	f6 = 331
	je = 0
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[12])))
	de = Fn1482(m, OV)
	a = m.M
	if de == je {
		as = f6
		at = h
		au = c
		av = e
		aw = f
		ax = je
		goto e
	}
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		bs = f6
		bt = h
		bu = c
		bv = e
		bw = f
		bx = de
		by = je
		goto j
	}
	tD = 0
	OW = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[130])))
	OY = m.G5
	OZ = m.Env.PyDict_SetItem(m, cx, OX, OY)
	a = m.M
	if OZ < tD {
		goto bx
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		goto bx
	}
	tE = 0
	tF = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[68])))
	O1 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[69])))
	O2 = m.Env.PyDict_SetItem(m, aA, O0, O1)
	a = m.M
	if O2 < tE {
		dq = tE
		goto u
	}
	tG = 0
	tH = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[140])))
	O4 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[141])))
	O5 = m.Env.PyDict_SetItem(m, aA, O3, O4)
	a = m.M
	if O5 < tG {
		dq = tG
		goto u
	}
	tI = 0
	tJ = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[117])))
	O7 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[69])))
	O8 = m.Env.PyDict_SetItem(m, aA, O6, O7)
	a = m.M
	if O8 < tI {
		dq = tI
		goto u
	}
	tK = 0
	tL = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[118])))
	Pa = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[69])))
	Pb = m.Env.PyDict_SetItem(m, aA, O9, Pa)
	a = m.M
	if Pb < tK {
		dq = tK
		goto u
	}
	tM = 0
	tN = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[130])))
	Pd = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[131])))
	Pe = m.Env.PyDict_SetItem(m, aA, Pc, Pd)
	a = m.M
	if Pe < tM {
		dq = tM
		goto u
	}
	tO = 0
	tP = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[74])))
	Pg = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[26])))
	Ph = m.Env.PyDict_SetItem(m, aA, Pf, Pg)
	a = m.M
	if Ph < tO {
		dq = tO
		goto u
	}
	tQ = 0
	tR = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[75])))
	Pj = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[36])))
	Pk = m.Env.PyDict_SetItem(m, aA, Pi, Pj)
	a = m.M
	if Pk < tQ {
		dq = tQ
		goto u
	}
	hx = 0
	f7 = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[142])))
	Pm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[61])))
	Pn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	Po = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[143])))
	cP = Fn1488(m, f7+789568, hx, Pl, hx, Pm, Pn, Po)
	a = m.M
	if cP == hx {
		dq = hx
		goto u
	}
	Pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	Pq = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(cP)+64)) = jf
	tS = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < tS {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = tS + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(cP)+68)) = cx
	tT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tT {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = tT + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = aA
	tU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tU {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = tU + 1
gw:
	tV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tV {
		goto c6
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tW
	if tW != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
c6:
	tX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tX {
		goto c7
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = tY
	if tY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c7:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	d2 = Fn1483(m, de, b+52, -2147483647, tZ)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < t0 {
		goto c8
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = t1
	if t1 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
c8:
	t2 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < t2 {
		goto c9
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = t3
	if t3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
c9:
	if d2 == 0 {
		cD = f6
		goto p
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ps = m.G16
	Pt = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[145])))
	if Pr != Ps {
		goto gx
	}
	Pu = m.Env.PyDict_SetItem(m, c, t4, d2)
	a = m.M
	t5 = Pu
gy:
	t6 = 0
	if t6 <= t5 {
		goto gz
	}
	ef = 331
	eg = d2
	eh = t6
	goto E
gx:
	Pv = m.Env.PyObject_SetItem(m, c, t4, d2)
	a = m.M
	t5 = Pv
	goto gy
gz:
	t7 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < t7 {
		goto da
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = t8
	if t8 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
da:
	f8 = 478
	jg = 0
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[12])))
	df = Fn1482(m, Px)
	a = m.M
	if df == jg {
		as = f8
		at = h
		au = c
		av = e
		aw = f
		ax = jg
		goto e
	}
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		hX = f8
		hY = df
		hZ = h
		h0 = c
		h1 = e
		h2 = f
		h3 = 0
		h4 = jg
		goto ad
	}
	t9 = 0
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[146])))
	PA = m.G5
	PB = m.Env.PyDict_SetItem(m, bB, Pz, PA)
	a = m.M
	if PB < t9 {
		km = t9
		goto at
	}
	jh = 0
	PC = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[130])))
	PE = m.G5
	PF = m.Env.PyDict_SetItem(m, bB, PD, PE)
	a = m.M
	if PF < jh {
		km = jh
		goto at
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		km = jh
		goto at
	}
	ua = 0
	ub = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[68])))
	PH = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[69])))
	PI = m.Env.PyDict_SetItem(m, aB, PG, PH)
	a = m.M
	if PI < ua {
		dp = ua
		goto v
	}
	uc = 0
	ud = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[117])))
	PK = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[69])))
	PL = m.Env.PyDict_SetItem(m, aB, PJ, PK)
	a = m.M
	if PL < uc {
		dp = uc
		goto v
	}
	ue = 0
	uf = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[118])))
	PN = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[69])))
	PO = m.Env.PyDict_SetItem(m, aB, PM, PN)
	a = m.M
	if PO < ue {
		dp = ue
		goto v
	}
	ug = 0
	uh = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[146])))
	PQ = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[147])))
	PR = m.Env.PyDict_SetItem(m, aB, PP, PQ)
	a = m.M
	if PR < ug {
		dp = ug
		goto v
	}
	ui = 0
	uj = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[130])))
	PT = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[131])))
	PU = m.Env.PyDict_SetItem(m, aB, PS, PT)
	a = m.M
	if PU < ui {
		dp = ui
		goto v
	}
	uk = 0
	ul = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[74])))
	PW = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[26])))
	PX = m.Env.PyDict_SetItem(m, aB, PV, PW)
	a = m.M
	if PX < uk {
		dp = uk
		goto v
	}
	um = 0
	un = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[75])))
	PZ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[148])))
	P0 = m.Env.PyDict_SetItem(m, aB, PY, PZ)
	a = m.M
	if P0 < um {
		dp = um
		goto v
	}
	hy = 0
	f9 = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[149])))
	P2 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[61])))
	P3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	P4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[150])))
	cQ = Fn1488(m, f9+789584, hy, P1, hy, P2, P3, P4)
	a = m.M
	if cQ == hy {
		dp = hy
		goto v
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	P6 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(cQ)+64)) = ji
	uo = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < uo {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = uo + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(cQ)+68)) = bB
	up = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < up {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = up + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = aB
	uq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uq {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = uq + 1
gC:
	ur = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ur {
		goto db
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = us
	if us != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
db:
	ut = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ut {
		goto dc
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = uu
	if uu != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dc:
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	d3 = Fn1483(m, df, b+52, -2147483647, uv)
	a = m.M
	uw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < uw {
		goto dd
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ux
	if ux != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dd:
	uy = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < uy {
		goto de
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = uz
	if uz != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
de:
	if d3 == 0 {
		cD = f8
		goto p
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P8 = m.G16
	P9 = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[151])))
	if P7 != P8 {
		goto gD
	}
	Qa = m.Env.PyDict_SetItem(m, c, uA, d3)
	a = m.M
	uB = Qa
gE:
	uC = 0
	if uC <= uB {
		goto gF
	}
	ef = 478
	eg = d3
	eh = uC
	goto E
gD:
	Qb = m.Env.PyObject_SetItem(m, c, uA, d3)
	a = m.M
	uB = Qb
	goto gE
gF:
	uD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uD {
		goto df
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = uE
	if uE != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
df:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		a1 = 498
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	jj = 0
	jk = 498
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[130])))
	Qe = m.G5
	Qf = m.Env.PyDict_SetItem(m, bC, Qd, Qe)
	a = m.M
	if Qf < jj {
		cY = jk
		cZ = bC
		c0 = jj
		goto r
	}
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		cY = jk
		cZ = bC
		c0 = jj
		goto r
	}
	uF = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[68])))
	Qh = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[69])))
	Qi = m.Env.PyDict_SetItem(m, aY, Qg, Qh)
	a = m.M
	if Qi < 0 {
		goto I
	}
	uG = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[117])))
	Qk = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[69])))
	Ql = m.Env.PyDict_SetItem(m, aY, Qj, Qk)
	a = m.M
	if Ql < 0 {
		goto I
	}
	uH = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[118])))
	Qn = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[69])))
	Qo = m.Env.PyDict_SetItem(m, aY, Qm, Qn)
	a = m.M
	if Qo < 0 {
		goto I
	}
	uI = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[130])))
	Qq = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[131])))
	Qr = m.Env.PyDict_SetItem(m, aY, Qp, Qq)
	a = m.M
	if Qr < 0 {
		goto I
	}
	uJ = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[74])))
	Qt = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[26])))
	Qu = m.Env.PyDict_SetItem(m, aY, Qs, Qt)
	a = m.M
	if Qu < 0 {
		goto I
	}
	uK = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[75])))
	Qw = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[31])))
	Qx = m.Env.PyDict_SetItem(m, aY, Qv, Qw)
	a = m.M
	if Qx < 0 {
		goto I
	}
	ga = m.G1
	jl = 0
	Qy = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[152])))
	Qz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[61])))
	QA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[1])))
	QB = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[153])))
	bD = Fn1488(m, ga+789600, jl, Qy, jl, Qz, QA, QB)
	a = m.M
	if bD == jl {
		goto I
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	QD = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = jm
	uL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < uL {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = uL + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(bD)+68)) = bC
	uM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uM {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = uM + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = aY
	uN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uN {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = uN + 1
gI:
	uO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uO {
		goto dg
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = uP
	if uP != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dg:
	uQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uQ {
		goto dh
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = uR
	if uR != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dh:
	QE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QF = m.G16
	QG = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[154])))
	if QE != QF {
		goto gJ
	}
	QH = m.Env.PyDict_SetItem(m, c, uS, bD)
	a = m.M
	uT = QH
gK:
	uU = 0
	if uU <= uT {
		goto gL
	}
	bs = 498
	bt = h
	bu = c
	bv = e
	bw = f
	bx = uU
	by = bD
	goto j
gJ:
	QI = m.Env.PyObject_SetItem(m, c, uS, bD)
	a = m.M
	uT = QI
	goto gK
gL:
	uV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uV {
		goto di
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uW
	if uW != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
di:
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[12])))
	dg = Fn1482(m, QK)
	a = m.M
	if dg == 0 {
		a1 = 517
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	jn = 517
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		ef = jn
		eg = dg
		eh = 0
		goto E
	}
	uX = 0
	QL = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[130])))
	QN = m.G5
	QO = m.Env.PyDict_SetItem(m, cy, QM, QN)
	a = m.M
	if QO < uX {
		goto by
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto by
	}
	uY = 0
	uZ = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[68])))
	QQ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[69])))
	QR = m.Env.PyDict_SetItem(m, aC, QP, QQ)
	a = m.M
	if QR < uY {
		do = uY
		goto w
	}
	u0 = 0
	u1 = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[140])))
	QT = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[141])))
	QU = m.Env.PyDict_SetItem(m, aC, QS, QT)
	a = m.M
	if QU < u0 {
		do = u0
		goto w
	}
	u2 = 0
	u3 = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[117])))
	QW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[69])))
	QX = m.Env.PyDict_SetItem(m, aC, QV, QW)
	a = m.M
	if QX < u2 {
		do = u2
		goto w
	}
	u4 = 0
	u5 = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[118])))
	QZ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[69])))
	Q0 = m.Env.PyDict_SetItem(m, aC, QY, QZ)
	a = m.M
	if Q0 < u4 {
		do = u4
		goto w
	}
	u6 = 0
	u7 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[130])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[131])))
	Q3 = m.Env.PyDict_SetItem(m, aC, Q1, Q2)
	a = m.M
	if Q3 < u6 {
		do = u6
		goto w
	}
	u8 = 0
	u9 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[74])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[26])))
	Q6 = m.Env.PyDict_SetItem(m, aC, Q4, Q5)
	a = m.M
	if Q6 < u8 {
		do = u8
		goto w
	}
	va = 0
	vb = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[75])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[155])))
	Q9 = m.Env.PyDict_SetItem(m, aC, Q7, Q8)
	a = m.M
	if Q9 < va {
		do = va
		goto w
	}
	hz = 0
	gb = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[156])))
	Rb = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[61])))
	Rc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	Rd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[157])))
	cR = Fn1488(m, gb+789616, hz, Ra, hz, Rb, Rc, Rd)
	a = m.M
	if cR == hz {
		do = hz
		goto w
	}
	Re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	Rf = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(cR)+64)) = jo
	vc = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vc {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vc + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(cR)+68)) = cy
	vd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vd {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = vd + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = aC
	ve = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ve {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ve + 1
gO:
	vf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vf {
		goto dj
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vg
	if vg != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dj:
	vh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vh {
		goto dk
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = vi
	if vi != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dk:
	vj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	d4 = Fn1483(m, dg, b+52, -2147483647, vj)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vk {
		goto dl
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vl
	if vl != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dl:
	vm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < vm {
		goto dm
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = vn
	if vn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dm:
	vo = 517
	if d4 == 0 {
		cD = vo
		goto p
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rh = m.G16
	Ri = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[158])))
	if Rg != Rh {
		goto gP
	}
	Rj = m.Env.PyDict_SetItem(m, c, vp, d4)
	a = m.M
	vq = Rj
gQ:
	vr = 0
	if vq < vr {
		V = vo
		W = h
		X = c
		Y = e
		Z = f
		aa = d4
		ab = vr
		goto c
	}
	vs = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < vs {
		goto dn
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = vt
	if vt != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
dn:
	e1 = 540
	jp = 0
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[12])))
	dh = Fn1482(m, Rm)
	a = m.M
	if dh == jp {
		as = e1
		at = h
		au = c
		av = e
		aw = f
		ax = jp
		goto e
	}
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		V = e1
		W = h
		X = c
		Y = e
		Z = f
		aa = jp
		ab = dh
		goto c
	}
	vu = 0
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[130])))
	Rp = m.G5
	Rq = m.Env.PyDict_SetItem(m, cz, Ro, Rp)
	a = m.M
	if Rq < vu {
		goto bz
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		goto bz
	}
	vv = 0
	vw = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[68])))
	Rs = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[69])))
	Rt = m.Env.PyDict_SetItem(m, aD, Rr, Rs)
	a = m.M
	if Rt < vv {
		dn = vv
		goto x
	}
	vx = 0
	vy = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[140])))
	Rv = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[141])))
	Rw = m.Env.PyDict_SetItem(m, aD, Ru, Rv)
	a = m.M
	if Rw < vx {
		dn = vx
		goto x
	}
	vz = 0
	vA = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[117])))
	Ry = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[69])))
	Rz = m.Env.PyDict_SetItem(m, aD, Rx, Ry)
	a = m.M
	if Rz < vz {
		dn = vz
		goto x
	}
	vB = 0
	vC = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[118])))
	RB = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[69])))
	RC = m.Env.PyDict_SetItem(m, aD, RA, RB)
	a = m.M
	if RC < vB {
		dn = vB
		goto x
	}
	vD = 0
	vE = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[130])))
	RE = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[131])))
	RF = m.Env.PyDict_SetItem(m, aD, RD, RE)
	a = m.M
	if RF < vD {
		dn = vD
		goto x
	}
	vF = 0
	vG = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[74])))
	RH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[26])))
	RI = m.Env.PyDict_SetItem(m, aD, RG, RH)
	a = m.M
	if RI < vF {
		dn = vF
		goto x
	}
	vH = 0
	vI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[75])))
	RK = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[37])))
	RL = m.Env.PyDict_SetItem(m, aD, RJ, RK)
	a = m.M
	if RL < vH {
		dn = vH
		goto x
	}
	hA = 0
	gc = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[159])))
	RN = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[61])))
	RO = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[1])))
	RP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[160])))
	cS = Fn1488(m, gc+789632, hA, RM, hA, RN, RO, RP)
	a = m.M
	if cS == hA {
		dn = hA
		goto x
	}
	RQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	RR = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(cS)+64)) = jq
	vJ = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < vJ {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = vJ + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(cS)+68)) = cz
	vK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vK {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = vK + 1
gS:
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = aD
	vL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vL {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = vL + 1
gT:
	vM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vM {
		goto do
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vN
	if vN != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
do:
	vO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vO {
		goto dp
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vP
	if vP != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dp:
	vQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	d5 = Fn1483(m, dh, b+52, -2147483647, vQ)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vR {
		goto dq
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vS
	if vS != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dq:
	vT = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < vT {
		goto dr
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = vU
	if vU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dr:
	if d5 == 0 {
		cD = e1
		goto p
	}
	RS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RT = m.G16
	RU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[161])))
	if RS != RT {
		goto gU
	}
	RV = m.Env.PyDict_SetItem(m, c, vV, d5)
	a = m.M
	vW = RV
gV:
	vX = 0
	if vW < vX {
		V = e1
		W = h
		X = c
		Y = e
		Z = f
		aa = d5
		ab = vX
		goto c
	}
	vY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vY {
		goto ds
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vZ
	if vZ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ds:
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[76])))
	di = Fn1489(m, f, RY, e, c)
	a = m.M
	if di != 0 {
		goto gW
	}
	a1 = 191
	a2 = h
	a3 = c
	a4 = e
	a5 = f
	a6 = 0
	goto h
gP:
	Rk = m.Env.PyObject_SetItem(m, c, vp, d4)
	a = m.M
	vq = Rk
	goto gQ
gU:
	RW = m.Env.PyObject_SetItem(m, c, vV, d5)
	a = m.M
	vW = RW
	goto gV
gW:
	RZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	Fn1490(m, h, di)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v0 {
		goto dt
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v1
	if v1 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
dt:
	v2 = 0
	v3 = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	R1 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[76])))
	R2 = m.Env.PyDict_SetItem(m, R0, R1, di)
	a = m.M
	if !(v2 <= R2) {
		b4 = 191
		b5 = v2
		b6 = c
		b7 = 0
		b8 = e
		b9 = f
		ca = di
		goto m
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < v4 {
		goto du
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = v5
	if v5 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
du:
	v6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v6 {
		goto dv
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v7
	if v7 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dv:
	v8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v8 {
		goto dw
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v9
	if v9 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dw:
	wa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wa {
		goto dx
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wb
	if wb != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dx:
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[76])))
	e2 = Fn1482(m, R4)
	a = m.M
	if e2 == 0 {
		j = 1
		g = b
		k = 564
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == 0 {
		wc = 0
		zp = 564
		zq = wc
		zr = e2
		zs = wc
		goto bY
	}
	wd = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < wd {
		goto dy
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = we
	if we != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dy:
	wf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wf {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = wf + 1
gX:
	hB = 564
	l = Fn1485(m, ak)
	a = m.M
	if l == 0 {
		hC = 0
		Ec = hB
		Ed = hC
		Ee = hC
		Ef = hC
		Eg = ak
		Eh = ak
		Ei = hC
		goto br
	}
	wg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wg {
		goto dz
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wh
	if wh != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dz:
	n = Fn1486(m, l)
	a = m.M
	if n != 0 {
		goto fl
	}
	e3 = hB
	e4 = 0
	e5 = l
	e6 = ak
	goto Z
fk:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		wv = 0
		b4 = 565
		b5 = wv
		b6 = l
		b7 = wv
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	ww = 0
	ge = 565
	wx = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[68])))
	R9 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[69])))
	Sa = m.Env.PyDict_SetItem(m, aE, R8, R9)
	a = m.M
	if Sa < ww {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = ww
		goto c
	}
	wy = 0
	wz = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[70])))
	Sc = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[71])))
	Sd = m.Env.PyDict_SetItem(m, aE, Sb, Sc)
	a = m.M
	if Sd < wy {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wy
		goto c
	}
	wA = 0
	wB = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[72])))
	Sf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[71])))
	Sg = m.Env.PyDict_SetItem(m, aE, Se, Sf)
	a = m.M
	if Sg < wA {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wA
		goto c
	}
	wC = 0
	wD = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[75])))
	Si = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[86])))
	Sj = m.Env.PyDict_SetItem(m, aE, Sh, Si)
	a = m.M
	if Sj < wC {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wC
		goto c
	}
	hD = 0
	gf = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[162])))
	Sl = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[61])))
	Sm = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	Sn = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[163])))
	bE = Fn1488(m, gf+789648, hD, Sk, hD, Sl, Sm, Sn)
	a = m.M
	if bE == hD {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = hD
		goto c
	}
	So = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	Sp = m.Env.PyList_Append(m, o, bE)
	a = m.M
	Sq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = jr
	wE = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < wE {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = wE + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aE
	gg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg + 1
	if gg == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	Sr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ss = m.G16
	St = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[89])))
	if Sr != Ss {
		goto gZ
	}
	Su = m.Env.PyDict_SetItem(m, d, wF, bE)
	a = m.M
	wG = Su
g0:
	wH = 0
	if wH <= wG {
		goto g1
	}
	b4 = 565
	b5 = bE
	b6 = l
	b7 = wH
	b8 = n
	b9 = o
	ca = d
	goto m
gZ:
	Sv = m.Env.PyObject_SetItem(m, d, wF, bE)
	a = m.M
	wG = Sv
	goto g0
g1:
	wI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < wI {
		goto dA
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = wJ
	if wJ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dA:
	hE = 576
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		hV = hE
		goto ae
	}
	wK = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[92])))
	Sx = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[66])))
	Sy = m.Env.PyDict_SetItem(m, bF, Sw, Sx)
	a = m.M
	if Sy < 0 {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	wL = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[75])))
	SA = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[86])))
	SB = m.Env.PyDict_SetItem(m, bF, Sz, SA)
	a = m.M
	if SB < 0 {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	gh = m.G1
	js = 0
	SC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[164])))
	SD = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[61])))
	SE = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	SF = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[165])))
	cT = Fn1488(m, gh+789664, js, SC, js, SD, SE, SF)
	a = m.M
	if cT == js {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	SG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bF
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi + 1
	if gi == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi
	if gi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aL:
	SH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	SI = m.G16
	SJ = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[95])))
	if SH != SI {
		goto g2
	}
	SK = m.Env.PyDict_SetItem(m, d, wM, cT)
	a = m.M
	wN = SK
g3:
	wO = 0
	if wO <= wN {
		goto g4
	}
	bs = 576
	bt = cT
	bu = l
	bv = n
	bw = o
	bx = wO
	by = d
	goto j
g2:
	SL = m.Env.PyObject_SetItem(m, d, wM, cT)
	a = m.M
	wN = SL
	goto g3
g4:
	wP = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wP {
		goto dB
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = wQ
	if wQ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dB:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		wR = 0
		b4 = 591
		b5 = wR
		b6 = l
		b7 = wR
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jt = 0
	hF = 591
	SM = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[130])))
	SO = m.G5
	SP = m.Env.PyDict_SetItem(m, bq, SN, SO)
	a = m.M
	if SP < jt {
		V = hF
		W = bq
		X = l
		Y = n
		Z = o
		aa = d
		ab = jt
		goto c
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		V = hF
		W = bq
		X = l
		Y = n
		Z = o
		aa = d
		ab = jt
		goto c
	}
	wS = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[68])))
	SR = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[69])))
	SS = m.Env.PyDict_SetItem(m, aF, SQ, SR)
	a = m.M
	if SS < 0 {
		goto Y
	}
	wT = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[117])))
	SU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[69])))
	SV = m.Env.PyDict_SetItem(m, aF, ST, SU)
	a = m.M
	if SV < 0 {
		goto Y
	}
	wU = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[118])))
	SX = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[69])))
	SY = m.Env.PyDict_SetItem(m, aF, SW, SX)
	a = m.M
	if SY < 0 {
		goto Y
	}
	wV = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[130])))
	S0 = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[131])))
	S1 = m.Env.PyDict_SetItem(m, aF, SZ, S0)
	a = m.M
	if S1 < 0 {
		goto Y
	}
	wW = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[74])))
	S3 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[26])))
	S4 = m.Env.PyDict_SetItem(m, aF, S2, S3)
	a = m.M
	if S4 < 0 {
		goto Y
	}
	wX = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[75])))
	S6 = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[132])))
	S7 = m.Env.PyDict_SetItem(m, aF, S5, S6)
	a = m.M
	if S7 < 0 {
		goto bA
	}
	gj = m.G1
	ju = 0
	S8 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[166])))
	S9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[61])))
	Ta = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	Tb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[167])))
	bG = Fn1488(m, gj+789680, ju, S8, ju, S9, Ta, Tb)
	a = m.M
	if bG == ju {
		goto bA
	}
	Tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Td = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bG)+64)) = jv
	wY = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < wY {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = wY + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = bq
	wZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < wZ {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = wZ + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aF
	w0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < w0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = w0 + 1
g7:
	w1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < w1 {
		goto dC
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = w2
	if w2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dC:
	w3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < w3 {
		goto dD
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = w4
	if w4 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dD:
	Te = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Tf = m.G16
	Tg = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[136])))
	if Te != Tf {
		goto g8
	}
	Th = m.Env.PyDict_SetItem(m, d, w5, bG)
	a = m.M
	w6 = Th
g9:
	w7 = 0
	if w7 <= w6 {
		goto ha
	}
	aN = 591
	aO = w7
	aP = l
	aQ = n
	aR = o
	aS = bG
	aT = d
	goto f
g8:
	Ti = m.Env.PyObject_SetItem(m, d, w5, bG)
	a = m.M
	w6 = Ti
	goto g9
ha:
	w8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < w8 {
		goto dE
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = w9
	if w9 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dE:
	xa = 612
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		hV = xa
		goto ae
	}
	jw = 0
	Tj = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[130])))
	Tl = m.G5
	Tm = m.Env.PyDict_SetItem(m, cU, Tk, Tl)
	a = m.M
	if Tm < jw {
		ke = jw
		goto av
	}
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		ke = jw
		goto av
	}
	xb = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[68])))
	To = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[69])))
	Tp = m.Env.PyDict_SetItem(m, aZ, Tn, To)
	a = m.M
	if Tp < 0 {
		goto J
	}
	xc = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[117])))
	Tr = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[69])))
	Ts = m.Env.PyDict_SetItem(m, aZ, Tq, Tr)
	a = m.M
	if Ts < 0 {
		goto J
	}
	xd = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[118])))
	Tu = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[69])))
	Tv = m.Env.PyDict_SetItem(m, aZ, Tt, Tu)
	a = m.M
	if Tv < 0 {
		goto J
	}
	xe = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[130])))
	Tx = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[131])))
	Ty = m.Env.PyDict_SetItem(m, aZ, Tw, Tx)
	a = m.M
	if Ty < 0 {
		goto J
	}
	xf = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[74])))
	TA = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[26])))
	TB = m.Env.PyDict_SetItem(m, aZ, Tz, TA)
	a = m.M
	if TB < 0 {
		goto J
	}
	xg = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[75])))
	TD = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[38])))
	TE = m.Env.PyDict_SetItem(m, aZ, TC, TD)
	a = m.M
	if TE < 0 {
		goto J
	}
	gk = m.G1
	jx = 0
	TF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[168])))
	TG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[61])))
	TH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	TI = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[169])))
	bH = Fn1488(m, gk+789696, jx, TF, jx, TG, TH, TI)
	a = m.M
	if bH == jx {
		goto J
	}
	TJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	TK = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bH)+64)) = jy
	xh = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < xh {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = xh + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = cU
	xi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xi {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = xi + 1
hc:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = aZ
	xj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < xj {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = xj + 1
hd:
	xk = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xk {
		goto dF
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = xl
	if xl != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dF:
	xm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < xm {
		goto dG
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = xn
	if xn != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dG:
	TL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TM = m.G16
	TN = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[139])))
	if TL != TM {
		goto he
	}
	TO = m.Env.PyDict_SetItem(m, d, xo, bH)
	a = m.M
	xp = TO
hf:
	xq = 0
	if xq <= xp {
		goto hg
	}
	bs = 612
	bt = bH
	bu = l
	bv = n
	bw = o
	bx = xq
	by = d
	goto j
he:
	TP = m.Env.PyObject_SetItem(m, d, xo, bH)
	a = m.M
	xp = TP
	goto hf
hg:
	xr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < xr {
		goto dH
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = xs
	if xs != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dH:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		xt = 0
		b4 = 633
		b5 = xt
		b6 = l
		b7 = xt
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jz = 0
	jA = 633
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[130])))
	TS = m.G5
	TT = m.Env.PyDict_SetItem(m, bI, TR, TS)
	a = m.M
	if TT < jz {
		fk = jA
		fl = bI
		fm = jz
		goto R
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		fk = jA
		fl = bI
		fm = jz
		goto R
	}
	xu = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[68])))
	TV = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[69])))
	TW = m.Env.PyDict_SetItem(m, aG, TU, TV)
	a = m.M
	if TW < 0 {
		goto y
	}
	xv = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[140])))
	TY = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[141])))
	TZ = m.Env.PyDict_SetItem(m, aG, TX, TY)
	a = m.M
	if TZ < 0 {
		goto y
	}
	xw = m.G1
	T0 = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[117])))
	T1 = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[69])))
	T2 = m.Env.PyDict_SetItem(m, aG, T0, T1)
	a = m.M
	if T2 < 0 {
		goto y
	}
	xx = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[118])))
	T4 = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[69])))
	T5 = m.Env.PyDict_SetItem(m, aG, T3, T4)
	a = m.M
	if T5 < 0 {
		goto y
	}
	xy = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[130])))
	T7 = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[131])))
	T8 = m.Env.PyDict_SetItem(m, aG, T6, T7)
	a = m.M
	if T8 < 0 {
		goto y
	}
	xz = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[74])))
	Ua = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[26])))
	Ub = m.Env.PyDict_SetItem(m, aG, T9, Ua)
	a = m.M
	if Ub < 0 {
		goto y
	}
	xA = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[75])))
	Ud = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[36])))
	Ue = m.Env.PyDict_SetItem(m, aG, Uc, Ud)
	a = m.M
	if Ue < 0 {
		goto y
	}
	gl = m.G1
	jB = 0
	Uf = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[170])))
	Ug = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[61])))
	Uh = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	Ui = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[171])))
	bJ = Fn1488(m, gl+789712, jB, Uf, jB, Ug, Uh, Ui)
	a = m.M
	if bJ == jB {
		goto y
	}
	Uj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Uk = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = jC
	xB = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < xB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = xB + 1
hh:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = bI
	xC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = xC + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aG
	xD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xD {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xD + 1
hj:
	xE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xE {
		goto dI
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = xF
	if xF != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dI:
	xG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xG {
		goto dJ
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xH
	if xH != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dJ:
	Ul = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Um = m.G16
	Un = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[145])))
	if Ul != Um {
		goto hk
	}
	Uo = m.Env.PyDict_SetItem(m, d, xI, bJ)
	a = m.M
	xJ = Uo
hl:
	xK = 0
	if xK <= xJ {
		goto hm
	}
	aN = 633
	aO = xK
	aP = l
	aQ = n
	aR = o
	aS = bJ
	aT = d
	goto f
hk:
	Up = m.Env.PyObject_SetItem(m, d, xI, bJ)
	a = m.M
	xJ = Up
	goto hl
hm:
	xL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < xL {
		goto dK
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = xM
	if xM != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dK:
	xN = 658
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		hV = xN
		goto ae
	}
	xO = 0
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[146])))
	Us = m.G5
	Ut = m.Env.PyDict_SetItem(m, cA, Ur, Us)
	a = m.M
	if Ut < xO {
		hR = xO
		goto ag
	}
	jD = 0
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[130])))
	Uw = m.G5
	Ux = m.Env.PyDict_SetItem(m, cA, Uv, Uw)
	a = m.M
	if Ux < jD {
		hR = jD
		goto ag
	}
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		hR = jD
		goto ag
	}
	xP = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[68])))
	Uz = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[69])))
	UA = m.Env.PyDict_SetItem(m, aH, Uy, Uz)
	a = m.M
	if UA < 0 {
		goto z
	}
	xQ = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[117])))
	UC = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[69])))
	UD = m.Env.PyDict_SetItem(m, aH, UB, UC)
	a = m.M
	if UD < 0 {
		goto z
	}
	xR = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[118])))
	UF = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[69])))
	UG = m.Env.PyDict_SetItem(m, aH, UE, UF)
	a = m.M
	if UG < 0 {
		goto z
	}
	xS = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[146])))
	UI = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[147])))
	UJ = m.Env.PyDict_SetItem(m, aH, UH, UI)
	a = m.M
	if UJ < 0 {
		goto z
	}
	xT = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[130])))
	UL = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[131])))
	UM = m.Env.PyDict_SetItem(m, aH, UK, UL)
	a = m.M
	if UM < 0 {
		goto z
	}
	xU = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[74])))
	UO = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[26])))
	UP = m.Env.PyDict_SetItem(m, aH, UN, UO)
	a = m.M
	if UP < 0 {
		goto z
	}
	xV = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[75])))
	UR = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[148])))
	US = m.Env.PyDict_SetItem(m, aH, UQ, UR)
	a = m.M
	if US < 0 {
		goto z
	}
	gm = m.G1
	jE = 0
	UT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[172])))
	UU = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[61])))
	UV = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	UW = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[173])))
	bK = Fn1488(m, gm+789728, jE, UT, jE, UU, UV, UW)
	a = m.M
	if bK == jE {
		goto z
	}
	UX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	UY = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bK)+64)) = jF
	xW = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < xW {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(jF))) = xW + 1
hn:
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = cA
	xX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < xX {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = xX + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aH
	xY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < xY {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = xY + 1
hp:
	xZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < xZ {
		goto dL
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = x0
	if x0 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dL:
	x1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < x1 {
		goto dM
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = x2
	if x2 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dM:
	UZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U0 = m.G16
	U1 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[151])))
	if UZ != U0 {
		goto hq
	}
	U2 = m.Env.PyDict_SetItem(m, d, x3, bK)
	a = m.M
	x4 = U2
hr:
	x5 = 0
	if x5 <= x4 {
		goto hs
	}
	bs = 658
	bt = bK
	bu = l
	bv = n
	bw = o
	bx = x5
	by = d
	goto j
hq:
	U3 = m.Env.PyObject_SetItem(m, d, x3, bK)
	a = m.M
	x4 = U3
	goto hr
hs:
	x6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < x6 {
		goto dN
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = x7
	if x7 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dN:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		x8 = 0
		b4 = 685
		b5 = x8
		b6 = l
		b7 = x8
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jG = 0
	jH = 685
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[130])))
	U6 = m.G5
	U7 = m.Env.PyDict_SetItem(m, bL, U5, U6)
	a = m.M
	if U7 < jG {
		fk = jH
		fl = bL
		fm = jG
		goto R
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		fk = jH
		fl = bL
		fm = jG
		goto R
	}
	x9 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[68])))
	U9 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[69])))
	Va = m.Env.PyDict_SetItem(m, a0, U8, U9)
	a = m.M
	if Va < 0 {
		goto K
	}
	ya = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[117])))
	Vc = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[69])))
	Vd = m.Env.PyDict_SetItem(m, a0, Vb, Vc)
	a = m.M
	if Vd < 0 {
		goto K
	}
	yb = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[118])))
	Vf = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[69])))
	Vg = m.Env.PyDict_SetItem(m, a0, Ve, Vf)
	a = m.M
	if Vg < 0 {
		goto K
	}
	yc = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[130])))
	Vi = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[131])))
	Vj = m.Env.PyDict_SetItem(m, a0, Vh, Vi)
	a = m.M
	if Vj < 0 {
		goto K
	}
	yd = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[74])))
	Vl = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[26])))
	Vm = m.Env.PyDict_SetItem(m, a0, Vk, Vl)
	a = m.M
	if Vm < 0 {
		goto K
	}
	ye = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[75])))
	Vo = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[31])))
	Vp = m.Env.PyDict_SetItem(m, a0, Vn, Vo)
	a = m.M
	if Vp < 0 {
		goto K
	}
	gn = m.G1
	jI = 0
	Vq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[174])))
	Vr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[61])))
	Vs = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	Vt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[175])))
	bM = Fn1488(m, gn+789744, jI, Vq, jI, Vr, Vs, Vt)
	a = m.M
	if bM == jI {
		goto K
	}
	Vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Vv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = jJ
	yf = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < yf {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = yf + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(bM)+68)) = bL
	yg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < yg {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = yg + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = a0
	yh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < yh {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = yh + 1
hv:
	yi = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < yi {
		goto dO
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = yj
	if yj != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dO:
	yk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < yk {
		goto dP
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = yl
	if yl != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dP:
	Vw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vx = m.G16
	Vy = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[154])))
	if Vw != Vx {
		goto hw
	}
	Vz = m.Env.PyDict_SetItem(m, d, ym, bM)
	a = m.M
	yn = Vz
hx:
	yo = 0
	if yo <= yn {
		goto hy
	}
	aN = 685
	aO = yo
	aP = l
	aQ = n
	aR = o
	aS = bM
	aT = d
	goto f
hw:
	VA = m.Env.PyObject_SetItem(m, d, ym, bM)
	a = m.M
	yn = VA
	goto hx
hy:
	yp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < yp {
		goto dQ
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = yq
	if yq != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dQ:
	yr = 706
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		hV = yr
		goto ae
	}
	jK = 0
	VB = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[130])))
	VD = m.G5
	VE = m.Env.PyDict_SetItem(m, cV, VC, VD)
	a = m.M
	if VE < jK {
		kb = jK
		goto aw
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		kb = jK
		goto aw
	}
	ys = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[68])))
	VG = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[69])))
	VH = m.Env.PyDict_SetItem(m, aI, VF, VG)
	a = m.M
	if VH < 0 {
		goto A
	}
	yt = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[140])))
	VJ = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[141])))
	VK = m.Env.PyDict_SetItem(m, aI, VI, VJ)
	a = m.M
	if VK < 0 {
		goto A
	}
	yu = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[117])))
	VM = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[69])))
	VN = m.Env.PyDict_SetItem(m, aI, VL, VM)
	a = m.M
	if VN < 0 {
		goto A
	}
	yv = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[118])))
	VP = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[69])))
	VQ = m.Env.PyDict_SetItem(m, aI, VO, VP)
	a = m.M
	if VQ < 0 {
		goto A
	}
	yw = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[130])))
	VS = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[131])))
	VT = m.Env.PyDict_SetItem(m, aI, VR, VS)
	a = m.M
	if VT < 0 {
		goto A
	}
	yx = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[74])))
	VV = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[26])))
	VW = m.Env.PyDict_SetItem(m, aI, VU, VV)
	a = m.M
	if VW < 0 {
		goto A
	}
	yy = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[75])))
	VY = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[155])))
	VZ = m.Env.PyDict_SetItem(m, aI, VX, VY)
	a = m.M
	if VZ < 0 {
		goto A
	}
	gp = m.G1
	jL = 0
	V0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[176])))
	V1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[61])))
	V2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	V3 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[177])))
	bN = Fn1488(m, gp+789760, jL, V0, jL, V1, V2, V3)
	a = m.M
	if bN == jL {
		goto A
	}
	V4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	V5 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(bN)+64)) = jM
	yz = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < yz {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = yz + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = cV
	yA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yA {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = yA + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = aI
	yB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < yB {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = yB + 1
hB:
	yC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yC {
		goto dR
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = yD
	if yD != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dR:
	yE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < yE {
		goto dS
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = yF
	if yF != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dS:
	V6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V7 = m.G16
	V8 = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[158])))
	if V6 != V7 {
		goto hC
	}
	V9 = m.Env.PyDict_SetItem(m, d, yG, bN)
	a = m.M
	yH = V9
hD:
	yI = 0
	if yI <= yH {
		goto hE
	}
	bs = 706
	bt = bN
	bu = l
	bv = n
	bw = o
	bx = yI
	by = d
	goto j
hC:
	Wa = m.Env.PyObject_SetItem(m, d, yG, bN)
	a = m.M
	yH = Wa
	goto hD
hE:
	yJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < yJ {
		goto dT
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = yK
	if yK != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dT:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		yL = 0
		b4 = 731
		b5 = yL
		b6 = l
		b7 = yL
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jN = 0
	jO = 731
	Wb = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[130])))
	Wd = m.G5
	We = m.Env.PyDict_SetItem(m, bO, Wc, Wd)
	a = m.M
	if We < jN {
		fk = jO
		fl = bO
		fm = jN
		goto R
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		fk = jO
		fl = bO
		fm = jN
		goto R
	}
	yM = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[68])))
	Wg = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[69])))
	Wh = m.Env.PyDict_SetItem(m, aJ, Wf, Wg)
	a = m.M
	if Wh < 0 {
		goto B
	}
	yN = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[140])))
	Wj = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[141])))
	Wk = m.Env.PyDict_SetItem(m, aJ, Wi, Wj)
	a = m.M
	if Wk < 0 {
		goto B
	}
	yO = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[117])))
	Wm = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[69])))
	Wn = m.Env.PyDict_SetItem(m, aJ, Wl, Wm)
	a = m.M
	if Wn < 0 {
		goto B
	}
	yP = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[118])))
	Wp = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[69])))
	Wq = m.Env.PyDict_SetItem(m, aJ, Wo, Wp)
	a = m.M
	if Wq < 0 {
		goto B
	}
	yQ = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[130])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[131])))
	Wt = m.Env.PyDict_SetItem(m, aJ, Wr, Ws)
	a = m.M
	if Wt < 0 {
		goto B
	}
	yR = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[74])))
	Wv = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[26])))
	Ww = m.Env.PyDict_SetItem(m, aJ, Wu, Wv)
	a = m.M
	if Ww < 0 {
		goto B
	}
	yS = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[75])))
	Wy = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[37])))
	Wz = m.Env.PyDict_SetItem(m, aJ, Wx, Wy)
	a = m.M
	if Wz < 0 {
		goto B
	}
	gq = m.G1
	jP = 0
	WA = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[178])))
	WB = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[61])))
	WC = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	WD = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[179])))
	bP = Fn1488(m, gq+789776, jP, WA, jP, WB, WC, WD)
	a = m.M
	if bP == jP {
		goto B
	}
	WE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	WF = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = jQ
	yT = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < yT {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = yT + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = bO
	yU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < yU {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = yU + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aJ
	yV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yV {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yV + 1
hH:
	yW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < yW {
		goto dU
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = yX
	if yX != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dU:
	yY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yY {
		goto dV
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yZ
	if yZ != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dV:
	WG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WH = m.G16
	WI = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[161])))
	if WG != WH {
		goto hI
	}
	WJ = m.Env.PyDict_SetItem(m, d, y0, bP)
	a = m.M
	y1 = WJ
hJ:
	y2 = 0
	if y2 <= y1 {
		goto hK
	}
	aN = 731
	aO = y2
	aP = l
	aQ = n
	aR = o
	aS = bP
	aT = d
	goto f
hI:
	WK = m.Env.PyObject_SetItem(m, d, y0, bP)
	a = m.M
	y1 = WK
	goto hJ
hK:
	y3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < y3 {
		goto dW
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = y4
	if y4 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dW:
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[63])))
	dj = Fn1489(m, n, WM, l, d)
	a = m.M
	if dj == 0 {
		y5 = 0
		b4 = 564
		b5 = y5
		b6 = l
		b7 = y5
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	WN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	Fn1490(m, o, dj)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y6 {
		goto dX
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y7
	if y7 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dX:
	y8 = 0
	y9 = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[1])))
	WP = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[63])))
	WQ = m.Env.PyDict_SetItem(m, WO, WP, dj)
	a = m.M
	if !(y8 <= WQ) {
		za = 0
		fn = r
		fo = b
		fp = 564
		fq = y8
		fr = za
		fs = l
		ft = za
		fu = n
		fv = dj
		fw = d
		goto aa
	}
	zb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < zb {
		goto dY
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = zc
	if zc != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
dY:
	zd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < zd {
		goto dZ
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ze
	if ze != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dZ:
	zf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < zf {
		goto d0
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = zg
	if zg != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d0:
	zh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < zh {
		goto d1
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = zi
	if zi != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d1:
	WR = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[76])))
	e7 = Fn1482(m, WS)
	a = m.M
	if e7 == 0 {
		j = 1
		g = b
		k = 757
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		zj = 0
		DS = e7
		DT = zj
		DU = zj
		goto bB
	}
	zk = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < zk {
		goto d2
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = zl
	if zl != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
d2:
	zm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zm {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = zm + 1
hL:
	p = Fn1485(m, al)
	a = m.M
	if p == 0 {
		DS = al
		DT = al
		DU = 0
		goto bB
	}
	zn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zn {
		goto d3
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zo
	if zo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d3:
	q = Fn1486(m, p)
	a = m.M
	if q != 0 {
		goto fg
	}
	zp = 757
	zq = 0
	zr = al
	zs = p
	goto bY
fh:
	if p == al {
		goto hM
	}
	zv = 0
	WV = m.G1
	WW = m.Env.PyDict_SetItemString(m, i, WV+96764, al)
	a = m.M
	if WW < zv {
		fh = hG
		fi = zv
		fj = al
		goto S
	}
hM:
	zw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zw {
		goto d4
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zx
	if zx != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d4:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		hH = 0
		G = r
		H = b
		I = 763
		J = hH
		K = hH
		L = q
		N = hH
		O = hH
		P = i
		Q = p
		goto d
	}
	zy = 0
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[130])))
	WZ = m.G5
	W0 = m.Env.PyDict_SetItem(m, bQ, WY, WZ)
	a = m.M
	if W0 < zy {
		goto bC
	}
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		goto bC
	}
	zz = 0
	zA = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[68])))
	W2 = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[69])))
	W3 = m.Env.PyDict_SetItem(m, aK, W1, W2)
	a = m.M
	if W3 < zz {
		fg = zz
		goto T
	}
	zB = 0
	zC = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[117])))
	W5 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[69])))
	W6 = m.Env.PyDict_SetItem(m, aK, W4, W5)
	a = m.M
	if W6 < zB {
		fg = zB
		goto T
	}
	zD = 0
	zE = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[118])))
	W8 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[69])))
	W9 = m.Env.PyDict_SetItem(m, aK, W7, W8)
	a = m.M
	if W9 < zD {
		fg = zD
		goto T
	}
	zF = 0
	zG = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[130])))
	Xb = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[131])))
	Xc = m.Env.PyDict_SetItem(m, aK, Xa, Xb)
	a = m.M
	if Xc < zF {
		fg = zF
		goto T
	}
	zH = 0
	zI = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[74])))
	Xe = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[26])))
	Xf = m.Env.PyDict_SetItem(m, aK, Xd, Xe)
	a = m.M
	if Xf < zH {
		fg = zH
		goto T
	}
	zJ = 0
	zK = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[75])))
	Xh = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[132])))
	Xi = m.Env.PyDict_SetItem(m, aK, Xg, Xh)
	a = m.M
	if Xi < zJ {
		fg = zJ
		goto T
	}
	gr = m.G1
	zL = 0
	Xj = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[180])))
	Xk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
	Xl = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[1])))
	Xm = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[181])))
	bR = Fn1488(m, gr+789792, zL, Xj, zL, Xk, Xl, Xm)
	a = m.M
	if bR == 0 {
		aN = 763
		aO = 0
		aP = q
		aQ = bQ
		aR = aK
		aS = i
		aT = p
		goto f
	}
	Xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Xo = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = jS
	zM = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < zM {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = zM + 1
hN:
	*(*int32)(unsafe.Add(a, uint32(bR)+68)) = bQ
	zN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < zN {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zN + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aK
	zO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < zO {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = zO + 1
hP:
	zP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < zP {
		goto d5
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zQ
	if zQ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
d5:
	zR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < zR {
		goto d6
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = zS
	if zS != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
d6:
	Xp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Xq = m.G16
	Xr = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[136])))
	if Xp != Xq {
		goto hQ
	}
	Xs = m.Env.PyDict_SetItem(m, i, zT, bR)
	a = m.M
	zU = Xs
hR:
	zV = 0
	if zV <= zU {
		goto hS
	}
	fh = 763
	fi = bR
	fj = zV
	goto S
hQ:
	Xt = m.Env.PyObject_SetItem(m, i, zT, bR)
	a = m.M
	zU = Xt
	goto hR
hS:
	zW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < zW {
		goto d7
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = zX
	if zX != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d7:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		hI = 0
		G = r
		H = b
		I = 791
		J = hI
		K = hI
		L = q
		N = hI
		O = hI
		P = i
		Q = p
		goto d
	}
	zY = 0
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[130])))
	Xw = m.G5
	Xx = m.Env.PyDict_SetItem(m, bS, Xv, Xw)
	a = m.M
	if Xx < zY {
		goto bD
	}
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		goto bD
	}
	zZ = 0
	z0 = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[68])))
	Xz = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[69])))
	XA = m.Env.PyDict_SetItem(m, aL, Xy, Xz)
	a = m.M
	if XA < zZ {
		ff = zZ
		goto U
	}
	z1 = 0
	z2 = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[117])))
	XC = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[69])))
	XD = m.Env.PyDict_SetItem(m, aL, XB, XC)
	a = m.M
	if XD < z1 {
		ff = z1
		goto U
	}
	z3 = 0
	z4 = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[118])))
	XF = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[69])))
	XG = m.Env.PyDict_SetItem(m, aL, XE, XF)
	a = m.M
	if XG < z3 {
		ff = z3
		goto U
	}
	z5 = 0
	z6 = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[130])))
	XI = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[131])))
	XJ = m.Env.PyDict_SetItem(m, aL, XH, XI)
	a = m.M
	if XJ < z5 {
		ff = z5
		goto U
	}
	z7 = 0
	z8 = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[74])))
	XL = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[26])))
	XM = m.Env.PyDict_SetItem(m, aL, XK, XL)
	a = m.M
	if XM < z7 {
		ff = z7
		goto U
	}
	z9 = 0
	Aa = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[75])))
	XO = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[31])))
	XP = m.Env.PyDict_SetItem(m, aL, XN, XO)
	a = m.M
	if XP < z9 {
		ff = z9
		goto U
	}
	gs = m.G1
	Ab = 0
	XQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[182])))
	XR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[61])))
	XS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	XT = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[183])))
	bT = Fn1488(m, gs+789808, Ab, XQ, Ab, XR, XS, XT)
	a = m.M
	if bT == 0 {
		j5 = 791
		j6 = bS
		j7 = aL
		goto ax
	}
	XU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	XV = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bT)+64)) = jT
	Ac = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < Ac {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(jT))) = Ac + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(bT)+68)) = bS
	Ad = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Ad {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = Ad + 1
hU:
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aL
	Ae = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ae {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ae + 1
hV:
	Af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Af {
		goto d8
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Ag
	if Ag != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
d8:
	Ah = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ah {
		goto d9
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ai
	if Ai != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
d9:
	XW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	XX = m.G16
	XY = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[154])))
	if XW != XX {
		goto hW
	}
	XZ = m.Env.PyDict_SetItem(m, i, Aj, bT)
	a = m.M
	Ak = XZ
hX:
	Al = 0
	if Al <= Ak {
		goto hY
	}
	gI = 791
	gJ = Al
	gK = q
	gL = bT
	gM = i
	gN = p
	goto X
hW:
	X0 = m.Env.PyObject_SetItem(m, i, Aj, bT)
	a = m.M
	Ak = X0
	goto hX
hY:
	Am = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Am {
		goto ea
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = An
	if An != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ea:
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		hJ = 0
		G = r
		H = b
		I = 818
		J = hJ
		K = hJ
		L = q
		N = hJ
		O = hJ
		P = i
		Q = p
		goto d
	}
	Ao = 0
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[130])))
	X3 = m.G5
	X4 = m.Env.PyDict_SetItem(m, bU, X2, X3)
	a = m.M
	if X4 < Ao {
		goto bE
	}
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		goto bE
	}
	Ap = 0
	Aq = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[68])))
	X6 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[69])))
	X7 = m.Env.PyDict_SetItem(m, aM, X5, X6)
	a = m.M
	if X7 < Ap {
		fe = Ap
		goto V
	}
	Ar = 0
	As = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[117])))
	X9 = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[69])))
	Ya = m.Env.PyDict_SetItem(m, aM, X8, X9)
	a = m.M
	if Ya < Ar {
		fe = Ar
		goto V
	}
	At = 0
	Au = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[118])))
	Yc = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[69])))
	Yd = m.Env.PyDict_SetItem(m, aM, Yb, Yc)
	a = m.M
	if Yd < At {
		fe = At
		goto V
	}
	Av = 0
	Aw = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[130])))
	Yf = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[131])))
	Yg = m.Env.PyDict_SetItem(m, aM, Ye, Yf)
	a = m.M
	if Yg < Av {
		fe = Av
		goto V
	}
	Ax = 0
	Ay = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[74])))
	Yi = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[26])))
	Yj = m.Env.PyDict_SetItem(m, aM, Yh, Yi)
	a = m.M
	if Yj < Ax {
		fe = Ax
		goto V
	}
	Az = 0
	AA = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[75])))
	Yl = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[38])))
	Ym = m.Env.PyDict_SetItem(m, aM, Yk, Yl)
	a = m.M
	if Ym < Az {
		fe = Az
		goto V
	}
	gt = m.G1
	AB = 0
	Yn = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[184])))
	Yo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[61])))
	Yp = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[1])))
	Yq = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[185])))
	bV = Fn1488(m, gt+789824, AB, Yn, AB, Yo, Yp, Yq)
	a = m.M
	if bV == 0 {
		aN = 818
		aO = 0
		aP = q
		aQ = bU
		aR = aM
		aS = i
		aT = p
		goto f
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	Ys = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = jU
	AC = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < AC {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = AC + 1
hZ:
	*(*int32)(unsafe.Add(a, uint32(bV)+68)) = bU
	AD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < AD {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = AD + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = aM
	AE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < AE {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = AE + 1
h1:
	AF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < AF {
		goto eb
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = AG
	if AG != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
eb:
	AH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < AH {
		goto ec
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = AI
	if AI != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ec:
	Yt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Yu = m.G16
	Yv = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[139])))
	if Yt != Yu {
		goto h2
	}
	Yw = m.Env.PyDict_SetItem(m, i, AJ, bV)
	a = m.M
	AK = Yw
h3:
	AL = 0
	if AL <= AK {
		goto h4
	}
	fh = 818
	fi = bV
	fj = AL
	goto S
h2:
	Yx = m.Env.PyObject_SetItem(m, i, AJ, bV)
	a = m.M
	AK = Yx
	goto h3
h4:
	AM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < AM {
		goto ed
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = AN
	if AN != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ed:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		hK = 0
		G = r
		H = b
		I = 845
		J = hK
		K = hK
		L = q
		N = hK
		O = hK
		P = i
		Q = p
		goto d
	}
	AO = 0
	Yy = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[130])))
	YA = m.G5
	YB = m.Env.PyDict_SetItem(m, bW, Yz, YA)
	a = m.M
	if YB < AO {
		goto bF
	}
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		goto bF
	}
	AP = 0
	AQ = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[68])))
	YD = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[69])))
	YE = m.Env.PyDict_SetItem(m, ao, YC, YD)
	a = m.M
	if YE < AP {
		eb = AP
		goto L
	}
	AR = 0
	AS = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[140])))
	YG = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[141])))
	YH = m.Env.PyDict_SetItem(m, ao, YF, YG)
	a = m.M
	if YH < AR {
		eb = AR
		goto L
	}
	AT = 0
	AU = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[117])))
	YJ = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[69])))
	YK = m.Env.PyDict_SetItem(m, ao, YI, YJ)
	a = m.M
	if YK < AT {
		eb = AT
		goto L
	}
	AV = 0
	AW = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[118])))
	YM = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[69])))
	YN = m.Env.PyDict_SetItem(m, ao, YL, YM)
	a = m.M
	if YN < AV {
		eb = AV
		goto L
	}
	AX = 0
	AY = m.G1
	YO = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[130])))
	YP = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[131])))
	YQ = m.Env.PyDict_SetItem(m, ao, YO, YP)
	a = m.M
	if YQ < AX {
		eb = AX
		goto L
	}
	AZ = 0
	A0 = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[74])))
	YS = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[26])))
	YT = m.Env.PyDict_SetItem(m, ao, YR, YS)
	a = m.M
	if YT < AZ {
		eb = AZ
		goto L
	}
	A1 = 0
	A2 = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[75])))
	YV = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[36])))
	YW = m.Env.PyDict_SetItem(m, ao, YU, YV)
	a = m.M
	if YW < A1 {
		eb = A1
		goto L
	}
	gu = m.G1
	A3 = 0
	YX = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[186])))
	YY = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[61])))
	YZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[187])))
	bX = Fn1488(m, gu+789840, A3, YX, A3, YY, YZ, Y0)
	a = m.M
	if bX == 0 {
		j5 = 845
		j6 = bW
		j7 = ao
		goto ax
	}
	Y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Y2 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(bX)+64)) = jV
	A4 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < A4 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = A4 + 1
h5:
	*(*int32)(unsafe.Add(a, uint32(bX)+68)) = bW
	A5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < A5 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = A5 + 1
h6:
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = ao
	A6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < A6 {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = A6 + 1
h7:
	A7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < A7 {
		goto ee
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = A8
	if A8 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ee:
	A9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < A9 {
		goto ef
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Ba
	if Ba != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ef:
	Y3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y4 = m.G16
	Y5 = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[145])))
	if Y3 != Y4 {
		goto h8
	}
	Y6 = m.Env.PyDict_SetItem(m, i, Bb, bX)
	a = m.M
	Bc = Y6
h9:
	Bd = 0
	if Bd <= Bc {
		goto ia
	}
	gI = 845
	gJ = Bd
	gK = q
	gL = bX
	gM = i
	gN = p
	goto X
h8:
	Y7 = m.Env.PyObject_SetItem(m, i, Bb, bX)
	a = m.M
	Bc = Y7
	goto h9
ia:
	Be = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Be {
		goto eg
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Bf
	if Bf != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eg:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		hL = 0
		G = r
		H = b
		I = 878
		J = hL
		K = hL
		L = q
		N = hL
		O = hL
		P = i
		Q = p
		goto d
	}
	Bg = 0
	Y8 = m.G1
	Y9 = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[146])))
	Za = m.G5
	Zb = m.Env.PyDict_SetItem(m, br, Y9, Za)
	a = m.M
	if Zb < Bg {
		j4 = Bg
		goto ay
	}
	jW = 0
	Zc = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[130])))
	Ze = m.G5
	Zf = m.Env.PyDict_SetItem(m, br, Zd, Ze)
	a = m.M
	if Zf < jW {
		j4 = jW
		goto ay
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		j4 = jW
		goto ay
	}
	Bh = 0
	Bi = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[68])))
	Zh = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[69])))
	Zi = m.Env.PyDict_SetItem(m, ap, Zg, Zh)
	a = m.M
	if Zi < Bh {
		ea = Bh
		goto M
	}
	Bj = 0
	Bk = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[117])))
	Zk = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[69])))
	Zl = m.Env.PyDict_SetItem(m, ap, Zj, Zk)
	a = m.M
	if Zl < Bj {
		ea = Bj
		goto M
	}
	Bl = 0
	Bm = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[118])))
	Zn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[69])))
	Zo = m.Env.PyDict_SetItem(m, ap, Zm, Zn)
	a = m.M
	if Zo < Bl {
		ea = Bl
		goto M
	}
	Bn = 0
	Bo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[146])))
	Zq = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[147])))
	Zr = m.Env.PyDict_SetItem(m, ap, Zp, Zq)
	a = m.M
	if Zr < Bn {
		ea = Bn
		goto M
	}
	Bp = 0
	Bq = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[130])))
	Zt = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[131])))
	Zu = m.Env.PyDict_SetItem(m, ap, Zs, Zt)
	a = m.M
	if Zu < Bp {
		ea = Bp
		goto M
	}
	Br = 0
	Bs = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[74])))
	Zw = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[26])))
	Zx = m.Env.PyDict_SetItem(m, ap, Zv, Zw)
	a = m.M
	if Zx < Br {
		ea = Br
		goto M
	}
	Bt = 0
	Bu = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[75])))
	Zz = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[148])))
	ZA = m.Env.PyDict_SetItem(m, ap, Zy, Zz)
	a = m.M
	if ZA < Bt {
		ea = Bt
		goto M
	}
	gv = m.G1
	Bv = 0
	ZB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[188])))
	ZC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[61])))
	ZD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	ZE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[189])))
	bY = Fn1488(m, gv+789856, Bv, ZB, Bv, ZC, ZD, ZE)
	a = m.M
	if bY == 0 {
		aN = 878
		aO = 0
		aP = q
		aQ = br
		aR = ap
		aS = i
		aT = p
		goto f
	}
	ZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	ZG = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(bY)+64)) = jX
	Bw = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Bw {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = Bw + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = br
	Bx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bx {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = Bx + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ap
	By = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < By {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = By + 1
id:
	Bz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bz {
		goto eh
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = BA
	if BA != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
eh:
	BB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < BB {
		goto ei
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = BC
	if BC != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ei:
	ZH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ZI = m.G16
	ZJ = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[151])))
	if ZH != ZI {
		goto ie
	}
	ZK = m.Env.PyDict_SetItem(m, i, BD, bY)
	a = m.M
	BE = ZK
ig:
	BF = 0
	if BF <= BE {
		goto ih
	}
	fh = 878
	fi = bY
	fj = BF
	goto S
ie:
	ZL = m.Env.PyObject_SetItem(m, i, BD, bY)
	a = m.M
	BE = ZL
	goto ig
ih:
	BG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < BG {
		goto ej
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = BH
	if BH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ej:
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		hM = 0
		G = r
		H = b
		I = 911
		J = hM
		K = hM
		L = q
		N = hM
		O = hM
		P = i
		Q = p
		goto d
	}
	BI = 0
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)+uint32(_consts[130])))
	ZO = m.G5
	ZP = m.Env.PyDict_SetItem(m, bZ, ZN, ZO)
	a = m.M
	if ZP < BI {
		goto bG
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		goto bG
	}
	BJ = 0
	BK = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[68])))
	ZR = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[69])))
	ZS = m.Env.PyDict_SetItem(m, aq, ZQ, ZR)
	a = m.M
	if ZS < BJ {
		d9 = BJ
		goto N
	}
	BL = 0
	BM = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[140])))
	ZU = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[141])))
	ZV = m.Env.PyDict_SetItem(m, aq, ZT, ZU)
	a = m.M
	if ZV < BL {
		d9 = BL
		goto N
	}
	BN = 0
	BO = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[117])))
	ZX = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[69])))
	ZY = m.Env.PyDict_SetItem(m, aq, ZW, ZX)
	a = m.M
	if ZY < BN {
		d9 = BN
		goto N
	}
	BP = 0
	BQ = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[118])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[69])))
	Z1 = m.Env.PyDict_SetItem(m, aq, ZZ, Z0)
	a = m.M
	if Z1 < BP {
		d9 = BP
		goto N
	}
	BR = 0
	BS = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[130])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[131])))
	Z4 = m.Env.PyDict_SetItem(m, aq, Z2, Z3)
	a = m.M
	if Z4 < BR {
		d9 = BR
		goto N
	}
	BT = 0
	BU = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[74])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[26])))
	Z7 = m.Env.PyDict_SetItem(m, aq, Z5, Z6)
	a = m.M
	if Z7 < BT {
		d9 = BT
		goto N
	}
	BV = 0
	BW = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[75])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[155])))
	aaa = m.Env.PyDict_SetItem(m, aq, Z8, Z9)
	a = m.M
	if aaa < BV {
		d9 = BV
		goto N
	}
	gw = m.G1
	BX = 0
	aab = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[190])))
	aac = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[61])))
	aad = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[1])))
	aae = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[191])))
	b0 = Fn1488(m, gw+789872, BX, aab, BX, aac, aad, aae)
	a = m.M
	if b0 == 0 {
		j5 = 911
		j6 = bZ
		j7 = aq
		goto ax
	}
	aaf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	aag = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b0)+64)) = jY
	BY = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < BY {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = BY + 1
ii:
	*(*int32)(unsafe.Add(a, uint32(b0)+68)) = bZ
	BZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < BZ {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = BZ + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = aq
	B0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < B0 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = B0 + 1
ik:
	B1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < B1 {
		goto ek
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = B2
	if B2 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ek:
	B3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < B3 {
		goto el
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = B4
	if B4 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
el:
	aah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aai = m.G16
	aaj = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[158])))
	if aah != aai {
		goto il
	}
	aak = m.Env.PyDict_SetItem(m, i, B5, b0)
	a = m.M
	B6 = aak
im:
	B7 = 0
	if B7 <= B6 {
		goto in
	}
	gI = 911
	gJ = B7
	gK = q
	gL = b0
	gM = i
	gN = p
	goto X
il:
	aal = m.Env.PyObject_SetItem(m, i, B5, b0)
	a = m.M
	B6 = aal
	goto im
in:
	B8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < B8 {
		goto em
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = B9
	if B9 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
em:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		hN = 0
		G = r
		H = b
		I = 944
		J = hN
		K = hN
		L = q
		N = hN
		O = hN
		P = i
		Q = p
		goto d
	}
	Ca = 0
	aam = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[130])))
	aao = m.G5
	aap = m.Env.PyDict_SetItem(m, b1, aan, aao)
	a = m.M
	if aap < Ca {
		goto bH
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		goto bH
	}
	Cb = 0
	Cc = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[68])))
	aar = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[69])))
	aas = m.Env.PyDict_SetItem(m, ar, aaq, aar)
	a = m.M
	if aas < Cb {
		d8 = Cb
		goto O
	}
	Cd = 0
	Ce = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[140])))
	aau = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[141])))
	aav = m.Env.PyDict_SetItem(m, ar, aat, aau)
	a = m.M
	if aav < Cd {
		d8 = Cd
		goto O
	}
	Cf = 0
	Cg = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[117])))
	aax = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[69])))
	aay = m.Env.PyDict_SetItem(m, ar, aaw, aax)
	a = m.M
	if aay < Cf {
		d8 = Cf
		goto O
	}
	Ch = 0
	Ci = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[118])))
	aaA = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[69])))
	aaB = m.Env.PyDict_SetItem(m, ar, aaz, aaA)
	a = m.M
	if aaB < Ch {
		d8 = Ch
		goto O
	}
	Cj = 0
	Ck = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[130])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[131])))
	aaE = m.Env.PyDict_SetItem(m, ar, aaC, aaD)
	a = m.M
	if aaE < Cj {
		d8 = Cj
		goto O
	}
	Cl = 0
	Cm = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[74])))
	aaG = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[26])))
	aaH = m.Env.PyDict_SetItem(m, ar, aaF, aaG)
	a = m.M
	if aaH < Cl {
		d8 = Cl
		goto O
	}
	Cn = 0
	Co = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[75])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[37])))
	aaK = m.Env.PyDict_SetItem(m, ar, aaI, aaJ)
	a = m.M
	if aaK < Cn {
		d8 = Cn
		goto O
	}
	gx = m.G1
	Cp = 0
	aaL = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[192])))
	aaM = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[61])))
	aaN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[1])))
	aaO = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[193])))
	b2 = Fn1488(m, gx+789888, Cp, aaL, Cp, aaM, aaN, aaO)
	a = m.M
	if b2 == 0 {
		aN = 944
		aO = 0
		aP = q
		aQ = b1
		aR = ar
		aS = i
		aT = p
		goto f
	}
	aaP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	aaQ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aaQ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b2)+64)) = jZ
	Cq = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < Cq {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = Cq + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = b1
	Cr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Cr {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Cr + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = ar
	Cs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Cs {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = Cs + 1
iq:
	Ct = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Ct {
		goto en
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Cu
	if Cu != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
en:
	Cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Cv {
		goto eo
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Cw
	if Cw != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
eo:
	aaR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aaS = m.G16
	aaT = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[161])))
	if aaR != aaS {
		goto ir
	}
	aaU = m.Env.PyDict_SetItem(m, i, Cx, b2)
	a = m.M
	Cy = aaU
is:
	Cz = 0
	if Cz <= Cy {
		goto it
	}
	fh = 944
	fi = b2
	fj = Cz
	goto S
ir:
	aaV = m.Env.PyObject_SetItem(m, i, Cx, b2)
	a = m.M
	Cy = aaV
	goto is
it:
	CA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < CA {
		goto ep
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = CB
	if CB != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ep:
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[60])))
	d6 = Fn1489(m, q, aaX, p, i)
	a = m.M
	if d6 == 0 {
		kh = hG
		ki = q
		kj = 0
		kk = i
		kl = p
		goto au
	}
	aaY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	CC = 0
	CD = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[1])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[60])))
	aa1 = m.Env.PyDict_SetItem(m, aaZ, aa0, d6)
	a = m.M
	if aa1 < CC {
		fh = hG
		fi = d6
		fj = CC
		goto S
	}
	CE = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CE {
		goto eq
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CF
	if CF != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
eq:
	CG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < CG {
		goto er
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = CH
	if CH != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
er:
	CI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < CI {
		goto es
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = CJ
	if CJ != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
es:
	CK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < CK {
		goto et
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = CL
	if CL != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
et:
	CM = 978
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[52])))
	gy = Fn1482(m, aa3)
	a = m.M
	if gy == 0 {
		j = 1
		g = b
		k = CM
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	e8 = Fn1483(m, gy, b+52, -2147483648, 0)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < CN {
		goto eu
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = CO
	if CO != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
eu:
	if e8 == 0 {
		j = 1
		g = b
		k = CM
		goto a
	}
	CP = 0
	CQ = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[1])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[194])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, e8)
	a = m.M
	if !(CP <= aa6) {
		c1 = r
		c2 = b
		c3 = 978
		c4 = CP
		c5 = 0
		c6 = e8
		goto Q
	}
	CR = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < CR {
		goto ev
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = CS
	if CS != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ev:
	CT = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[1])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[195])))
	aa9 = m.G5
	aba = m.Env.PyDict_SetItem(m, aa7, aa8, aa9)
	a = m.M
	if !(0 <= aba) {
		j = 1
		g = b
		k = 979
		goto a
	}
	CU = 980
	abb = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[85])))
	gz = Fn1482(m, abc)
	a = m.M
	if gz == 0 {
		j = 1
		g = b
		k = CU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	e9 = Fn1483(m, gz, b+52, -2147483648, 0)
	a = m.M
	CV = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < CV {
		goto ew
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = CW
	if CW != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
ew:
	if e9 == 0 {
		j = 1
		g = b
		k = CU
		goto a
	}
	CX = 0
	CY = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[1])))
	abe = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[196])))
	abf = m.Env.PyDict_SetItem(m, abd, abe, e9)
	a = m.M
	if !(CX <= abf) {
		c1 = r
		c2 = b
		c3 = 980
		c4 = CX
		c5 = 0
		c6 = e9
		goto Q
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < CZ {
		goto ex
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = C0
	if C0 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ex:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		j = 1
		g = b
		k = 983
		goto a
	}
	d7 = 983
	C1 = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[68])))
	abh = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[69])))
	abi = m.Env.PyDict_SetItem(m, U, abg, abh)
	a = m.M
	if abi < 0 {
		cB = d7
		cC = U
		goto q
	}
	C2 = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[70])))
	abk = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[69])))
	abl = m.Env.PyDict_SetItem(m, U, abj, abk)
	a = m.M
	if abl < 0 {
		cB = d7
		cC = U
		goto q
	}
	C3 = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[92])))
	abn = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[197])))
	abo = m.Env.PyDict_SetItem(m, U, abm, abn)
	a = m.M
	if abo < 0 {
		cB = d7
		cC = U
		goto q
	}
	C4 = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[72])))
	abq = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[71])))
	abr = m.Env.PyDict_SetItem(m, U, abp, abq)
	a = m.M
	if abr < 0 {
		cB = d7
		cC = U
		goto q
	}
	C5 = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[73])))
	abt = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[56])))
	abu = m.Env.PyDict_SetItem(m, U, abs, abt)
	a = m.M
	if abu < 0 {
		cB = d7
		cC = U
		goto q
	}
	C6 = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[75])))
	abw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[76])))
	abx = m.Env.PyDict_SetItem(m, U, abv, abw)
	a = m.M
	if abx < 0 {
		cB = d7
		cC = U
		goto q
	}
	gA = m.G1
	j0 = 0
	aby = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[80])))
	abz = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[61])))
	abA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	abB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[198])))
	cW = Fn1488(m, gA+789904, j0, aby, j0, abz, abA, abB)
	a = m.M
	if cW == j0 {
		cB = d7
		cC = U
		goto q
	}
	abC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	abD = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(cW)+64)) = j1
	C7 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < C7 {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = C7 + 1
iu:
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = U
	gB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gB + 1
	if gB == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	C8 = 0
	C9 = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[1])))
	abF = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[80])))
	abG = m.Env.PyDict_SetItem(m, abE, abF, cW)
	a = m.M
	if !(C8 <= abG) {
		kI = 983
		kJ = cW
		kK = C8
		goto ao
	}
	Da = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Da {
		goto ey
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Db
	if Db != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ey:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf == 0 {
		j = 1
		g = b
		k = 1002
		goto a
	}
	Dc = 0
	hO = 1002
	Dd = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[92])))
	abI = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[66])))
	abJ = m.Env.PyDict_SetItem(m, bf, abH, abI)
	a = m.M
	if abJ < Dc {
		fb = hO
		fc = bf
		fd = Dc
		goto W
	}
	De = 0
	Df = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[200])))
	abL = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[99])))
	abM = m.Env.PyDict_SetItem(m, bf, abK, abL)
	a = m.M
	if abM < De {
		fb = hO
		fc = bf
		fd = De
		goto W
	}
	Dg = 0
	Dh = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[75])))
	abO = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[86])))
	abP = m.Env.PyDict_SetItem(m, bf, abN, abO)
	a = m.M
	if abP < Dg {
		fb = hO
		fc = bf
		fd = Dg
		goto W
	}
	hP = 0
	gC = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[201])))
	abR = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[61])))
	abS = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[1])))
	abT = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[202])))
	dk = Fn1488(m, gC+789920, hP, abQ, hP, abR, abS, abT)
	a = m.M
	if dk == hP {
		fb = hO
		fc = bf
		fd = hP
		goto W
	}
	abU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = bf
	gD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gD + 1
	if gD == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gD
	if gD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	Di = 0
	Dj = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[1])))
	abW = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[201])))
	abX = m.Env.PyDict_SetItem(m, abV, abW, dk)
	a = m.M
	if !(Di <= abX) {
		c1 = r
		c2 = b
		c3 = 1002
		c4 = Di
		c5 = 0
		c6 = dk
		goto Q
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Dk {
		goto ez
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Dl
	if Dl != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ez:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		j = 1
		g = b
		k = 1016
		goto a
	}
	j2 = 1016
	Dm = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[92])))
	abZ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[66])))
	ab0 = m.Env.PyDict_SetItem(m, b3, abY, abZ)
	a = m.M
	if ab0 < 0 {
		cB = j2
		cC = b3
		goto q
	}
	Dn = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[75])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[86])))
	ab3 = m.Env.PyDict_SetItem(m, b3, ab1, ab2)
	a = m.M
	if ab3 < 0 {
		cB = j2
		cC = b3
		goto q
	}
	gE = m.G1
	j3 = 0
	ab4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[203])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[61])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[1])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[204])))
	dl = Fn1488(m, gE+789936, j3, ab4, j3, ab5, ab6, ab7)
	a = m.M
	if dl == j3 {
		cB = j2
		cC = b3
		goto q
	}
	ab8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = b3
	gF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF + 1
	if gF == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aO:
	Do = 0
	Dp = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[1])))
	aca = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[203])))
	acb = m.Env.PyDict_SetItem(m, ab9, aca, dl)
	a = m.M
	if !(Do <= acb) {
		kI = 1016
		kJ = dl
		kK = Do
		goto ao
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Dq {
		goto eA
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Dr
	if Dr != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
eA:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		j = 1
		g = b
		k = 1025
		goto a
	}
	Ds = 0
	Dt = 1025
	Du = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[75])))
	acd = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[66])))
	ace = m.Env.PyDict_SetItem(m, cX, acc, acd)
	a = m.M
	if ace < Ds {
		fb = Dt
		fc = cX
		fd = Ds
		goto W
	}
	hQ = 0
	gG = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[205])))
	acg = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[61])))
	ach = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[206])))
	dm = Fn1488(m, gG+789952, hQ, acf, hQ, acg, ach, aci)
	a = m.M
	if dm == hQ {
		fb = Dt
		fc = cX
		fd = hQ
		goto W
	}
	acj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = cX
	gH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gH + 1
	if gH == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aP:
	Dv = 0
	Dw = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[1])))
	acl = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[205])))
	acm = m.Env.PyDict_SetItem(m, ack, acl, dm)
	a = m.M
	if !(Dv <= acm) {
		c1 = r
		c2 = b
		c3 = 1025
		c4 = Dv
		c5 = 0
		c6 = dm
		goto Q
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Dx {
		goto eB
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Dy
	if Dy != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
eB:
	fa = m.Env.PyDict_New(m)
	a = m.M
	if fa == 0 {
		goto n
	}
	Dz = 0
	DA = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[1])))
	aco = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[207])))
	acp = m.Env.PyDict_SetItem(m, acn, aco, fa)
	a = m.M
	if !(Dz <= acp) {
		c1 = r
		c2 = b
		c3 = 1
		c4 = Dz
		c5 = 0
		c6 = fa
		goto Q
	}
	DB = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < DB {
		c7 = b
		goto s
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = DC
	if DC != 0 {
		c7 = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	c7 = b
	goto s
eG:
	acx = m.Env.PyErr_Occurred(m)
	a = m.M
	if acx != 0 {
		c7 = g
		goto s
	}
	acy = m.G1
	acz = m.G3
	acA = *(*int32)(unsafe.Add(a, uint32(acz)))
	m.Env.PyErr_SetString(m, acA, acy+52108)
	a = m.M
	c7 = g
	goto s
eI:
	Fy = 0
	goto eJ
}
func Fn6354(m *base.Module, l0 int32, l1 int32) int32 {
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
	var G3, jg, jh, rr, ji, rs, rt, G7, eR, ru, rv, G8, Ha, Hb, rw, jj int32
	var Hc, Hd, He, Hf, c9, Hg, Hh, Hi, Hj, jk, jl, rx, jm, ry, rz, rA int32
	var Hk, cy, jn, Hl, Hm, da, Hn, rB, Ho, rC, Hp, Hq, aZ, jo, rD, rE int32
	var Hr, Hs, jp, db, rF, rG, jq, jr, rH, rI, bQ, eS, eT, Ht, rJ, Hu int32
	var Hv, rK, rL, eU, rM, rN, rO, rP, Hw, Hx, rQ, rR, rS, rT, rU, rV int32
	var rW, rX, rY, rZ, eV, eW, eX, eY, cz, js, r0, r1, jt, r2, r3, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, sc, eZ, e0, e1, e2, e3, e4, e5, sd int32
	var Hy, Hz, HA, ju, dc, jv, se, sf, e6, HB, HC, HD, HE, HF, sg, sh int32
	var si, HG, sj, jw, jx, sk, sl, sm, HH, v, w, x, sn, so, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, jy, sC, cA, jz, sD int32
	var HI, sE, sF, sG, sH, HJ, HK, sI, HL, sJ, HM, HN, sK, dd, sL, HO int32
	var HP, HQ, sM, HR, HS, jA, sN, de, X, sO, sP, HT, HU, HV, sQ, sR int32
	var HW, HX, HY, jB, sS, HZ, H0, H1, df, H2, H3, H4, H5, jC, dg, dh int32
	var e7, H6, H7, bB, H8, sT, H9, sU, Ia, Ib, jD, di, sV, sW, e8, Ic int32
	var Id, bC, sX, jE, Ie, sY, If, sZ, Ig, Ih, aT, jF, s0, s1, aU, s2 int32
	var s3, s4, s5, s6, jG, s7, Ii, s8, Ij, Ik, jH, jI, s9, ta, tb, tc int32
	var td, cB, e9, te, tf, Il, jJ, Im, In, Io, Ip, Iq, Ir, dj, tg, th int32
	var jK, ti, tj, tk, tl, jL, tm, tn, to, tp, jM, Is, It, jN, dk, tq int32
	var tr, jO, jP, jQ, ts, tt, dl, fa, fb, Iu, Iv, tu, tv, jR, tw, tx int32
	var ty, tz, Iw, tA, fc, jS, tB, jT, Ix, tC, Iy, Iz, jU, tD, a0, IA int32
	var tE, jV, tF, tG, tH, n, tI, IB, IC, tJ, ID, IE, IF, aV, bR, IG int32
	var dm, IH, tK, jW, II, IJ, IK, IL, a1, IM, IN, IO, IP, IQ, jX, tL int32
	var tM, tN, tO, a2, IR, dn, IS, tP, jY, IT, IU, IV, IW, a3, IX, IY int32
	var IZ, I0, I1, jZ, tQ, tR, tS, tT, bS, I2, do, I3, I4, j0, I5, I6 int32
	var I7, a4, I8, I9, Ja, Jb, Jc, j1, tU, tV, tW, Jd, dp, j2, tX, tY int32
	var tZ, Je, Jf, t0, Jg, Jh, Ji, bT, j3, Jj, Jk, t1, t2, t3, Jl, Jm int32
	var t4, t5, Jn, Jo, t6, Jp, Jq, Jr, cC, t7, Js, Jt, t8, Ju, Jv, Jw int32
	var j4, j5, t9, ua, j6, Jx, Jy, Jz, ub, fd, j7, uc, ud, ue, JA, uf int32
	var JB, JC, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, j8, JD int32
	var JE, us, JF, JG, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE int32
	var j9, JH, ka, uF, kb, kc, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var uQ, uR, cD, a5, uS, uT, uU, JI, JJ, uV, JK, JL, JM, fe, uW, uX int32
	var uY, uZ, JN, ff, JO, JP, u0, JQ, JR, JS, JT, bD, kd, JU, u1, JV int32
	var u2, JW, JX, ke, JY, fg, u3, u4, kf, JZ, J0, kg, dq, u5, u6, kh int32
	var ki, kj, u7, u8, dr, fh, fi, J1, J2, kk, u9, va, vb, fj, J3, kl int32
	var vc, vd, ve, bU, km, J4, vf, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd int32
	var Ke, Kf, Kg, ds, vg, a6, bV, kn, Kh, vh, Ki, Kj, Kk, Kl, Km, Kn int32
	var Ko, Kp, Kq, Kr, Ks, Kt, dt, cE, bE, ko, Ku, Kv, Kw, vi, Kx, Ky int32
	var vj, vk, vl, vm, vn, vo, kp, du, vp, vq, vr, vs, Kz, KA, kq, KB int32
	var KC, KD, KE, kr, vt, vu, vv, vw, ks, kt, vx, vy, vz, vA, vB, vC int32
	var vD, vE, vF, ku, kv, kw, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP int32
	var vQ, vR, vS, dv, kx, vT, KF, vU, fk, fl, cF, ky, fm, vV, KG, KH int32
	var fn, dw, kz, KI, vW, KJ, KK, vX, kA, vY, KL, vZ, v0, KM, dx, KN int32
	var KO, KP, dy, v1, v2, KQ, v3, KR, KS, v4, KT, KU, KV, fo, v5, v6 int32
	var KW, KX, KY, kB, v7, v8, dz, kC, KZ, K0, bF, v9, wa, fp, K1, wb int32
	var K2, wc, K3, K4, aa, dA, wd, we, K5, K6, wf, K7, cG, dB, kD, kE int32
	var K8, K9, kF, dC, wg, wh, kG, kH, kI, wi, wj, fq, fr, dD, La, dE int32
	var wk, wl, wm, wn, kJ, wo, wp, wq, fs, Lb, Lc, kK, dF, wr, ws, kL int32
	var kM, wt, wu, bW, ft, fu, Ld, wv, Le, Lf, ww, wx, wy, wz, kN, a7 int32
	var wA, wB, wC, dG, fv, wD, Lg, Lh, Li, wE, wF, aW, dH, wG, wH, Lj int32
	var dI, Lk, Ll, fw, wI, Lm, bX, fx, wJ, wK, Ln, Lo, Lp, Lq, Lr, Ls int32
	var Lt, Lu, wL, kO, Lv, wM, Lw, Lx, dJ, kP, Ly, Lz, kQ, dK, wN, wO int32
	var kR, kS, kT, wP, wQ, dL, fy, fz, LA, cH, kU, wR, wS, kV, wT, LB int32
	var LC, wU, wV, wW, LD, LE, LF, LG, kW, wX, wY, wZ, dM, fA, LH, LI int32
	var bG, LJ, LK, kX, dN, w0, w1, kY, kZ, w2, w3, bY, fB, fC, LL, w4 int32
	var cI, LM, w5, w6, w7, LN, LO, w8, w9, xa, dO, xb, xc, xd, LP, LQ int32
	var LR, LS, fD, k0, xe, xf, xg, k1, LT, LU, LV, k2, k3, k4, dP, dQ int32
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
	var U, zV, zW, zX, zY, zZ, LW, z0, z1, LX, LY, LZ, lM, lN, z2, z3 int32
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
	_, _, _, _, _ = CO, Dk, Dn, DR, LZ
	hs = 0
	CM = m.G0
	b = CM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	mQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[208])))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[209])))
	if mR < 1 {
		goto aL
	}
	CN = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if CN != 24 {
		goto aL
	}
	mS = m.G1
	mT = mR + -1
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[209]))) = mT
	cm = *(*int32)(unsafe.Add(a, uint32(mS+1008372+mT<<2)+1348))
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
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[210])))
	f = Fn6234(m, CR, cn, cn, cn, cn)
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
	Fn6245(m, B3+74349, bb, B3+3732)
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
	CS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CS
	CT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CT
	CU = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[213])))
	CV = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[214])))
	co = Fn6234(m, CU, b+64, 2, CV, 1)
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
	CW = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CX
	m3 = ek
	cQ = ek
	cR = ek
dA:
	CY = *(*int32)(unsafe.Add(a, uint32(b+64+m3<<2)))
	aX = Fn6235(m, co, CY)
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
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[215])))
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
	C2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[216])))
	hA = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[217])))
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
	Db = m.G12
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
	K = Fn6238(m, Dd, eo, en, ny)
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
	De = m.G13
	if nH == De {
		goto dQ
	}
	Df = m.G14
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
	Dr = m.G16
	Ds = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[218])))
	if n3 == Dr {
		goto dU
	}
	Dt = m.G35
	if n3 != Dt {
		goto dV
	}
dU:
	Du = Fn6355(m, Y, n4)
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
	C4 = m.G22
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
	no = Fn6248(m, hA)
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
	LW = Fn6244(m)
	a = m.M
	if LW != 0 {
		dS = zY
		dT = zZ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zV
	z0 = m.G1
	if hQ != 0 {
		goto d1
	}
	z1 = 27635
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z0 + z1
	LX = m.G9
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = m.Env.PyErr_Format(m, LY, z0+53039, b+48)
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
	Di = m.G9
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = m.Env.PyErr_Format(m, Dj, Dh+124945, b+16)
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
	nQ = 27635
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nP + nQ
	Dl = m.G9
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_Format(m, Dm, nP+53039, b+32)
	a = m.M
	lM = nO
	lN = hM
	goto af
d8:
	nQ = 125320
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
	Dq = Fn6242(m, Dp)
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
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[219])))
	Dy = m.Env.PySet_Add(m, j, Dx)
	a = m.M
	if Dy < n8 {
		cN = n8
		goto f
	}
	n9 = 0
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[220])))
	DB = m.Env.PySet_Add(m, j, DA)
	a = m.M
	if DB < n9 {
		cN = n9
		goto f
	}
	oa = 0
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[221])))
	DE = m.Env.PySet_Add(m, j, DD)
	a = m.M
	if DE < oa {
		cN = oa
		goto f
	}
	ob = 0
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[222])))
	DH = m.Env.PySet_Add(m, j, DG)
	a = m.M
	if DH < ob {
		cN = ob
		goto f
	}
	oc = 0
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[223])))
	DK = m.Env.PySet_Add(m, j, DJ)
	a = m.M
	if DK < oc {
		cN = oc
		goto f
	}
	od = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[224])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 20102
	DP = m.G4
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = m.Env.PyErr_Format(m, DQ, og+125025, b)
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
	DX = Fn6357(m, S, DV, b+108, b+100, b+104, DW)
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
	Fn6225(m, DY)
	a = m.M
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6225(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[225])))
	hU = Fn6236(m, D1)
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
	D3 = m.G27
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
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[226])))
	S = Fn6356(m, i, 0, DU, b+96, b+92)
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
	KF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vU = KF
eq:
	Fn6225(m, t)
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
	sN = Fn6362(m, sF, j)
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
	HI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sE = m.Env.PySequence_Contains(m, aj, HI)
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
	EQ = m.G14
	if o8 == EQ {
		goto ew
	}
	ER = m.G13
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
	EU = m.G14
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
	Fn6225(m, bw)
	a = m.M
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iv
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[227])))
	c1 = Fn6236(m, Ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	pN = 301
	if c1 == iv {
		sC = iv
		goto bG
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	Fh = m.G12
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
	Fk = Fn6238(m, Fj, eE, eD, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Fk
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6225(m, Fl)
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
	Fn6225(m, aY)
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
	iF = Fn6243(m, bL, by)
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
	Eo = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[225])))
	h2 = Fn6236(m, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h2
	oy = 215
	if h2 == 0 {
		fV = oy
		fW = eq
		goto n
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn6243(m, h2, Ep)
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
	Fn6225(m, H)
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
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[228])))
	oD = Fn6358(m, W, Es)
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
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[229])))
	oF = Fn6358(m, W, Eu)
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
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[230])))
	oH = Fn6358(m, W, Ew)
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
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[231])))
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
	D5 = m.G26
	if hW == D5 {
		D6 = m.G26
		D7 = *(*int32)(unsafe.Add(a, uint32(D6)+44))
		D8 = m.T0[D7].(func(*base.Module, int32) int32)(m, bI)
		a = m.M
		cV = D8
		goto ag
	}
	D9 = m.G10
	if hW == D9 {
		Ea = m.G10
		Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+44))
		Ec = m.T0[Eb].(func(*base.Module, int32) int32)(m, bI)
		a = m.M
		cV = Ec
		goto ag
	}
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[232])))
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
	Ej = m.G9
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	El = Fn6238(m, Ek, b+68, -2147483647, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = El
	Em = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, Em)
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
	Fn6282(m, ov, h0, h0)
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
	Ez = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[233])))
	oN = Fn6358(m, Ey, Ez)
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
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[234])))
	oO = Fn6236(m, EB)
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
	EC = m.G16
	ED = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[235])))
	if oP == EC {
		goto eP
	}
	EE = m.G35
	if oP != EE {
		goto eQ
	}
eP:
	EF = Fn6355(m, h, oQ)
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
	EI = m.G12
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
	cs = Fn6238(m, EL, ev, eu, oV)
	a = m.M
	EM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6225(m, EM)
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
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[235])))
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
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[231])))
	HA = m.G5
	ju = 305
	dc = m.Env.PyUnicode_Concat(m, Hz, sd)
	a = m.M
	if dc != 0 {
		goto eW
	}
	v = 0
	w = ju
	x = HA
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
	EW = m.G25
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	EY = Fn6240(m, ph, EX)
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
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[236])))
	bx = Fn6236(m, E2)
	a = m.M
	if bx == ez {
		pC = ez
		goto bZ
	}
	E3 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[237])))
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
	E8 = m.G12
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
	Fa = Fn6238(m, E9, eC, eB, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Fa
	Fn6225(m, cZ)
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
	qz = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[238])))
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
	qC = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[239])))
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
	Fn6225(m, Fq)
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
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[240])))
	Fv = m.Env.PyObject_VectorcallMethod(m, Fu, b+64, int32(-2147483646), eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		v = eG
		w = 303
		x = e
		goto a
	}
	Fn6225(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fx = m.G5
	if bM != Fx {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Fy = m.G27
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
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[236])))
	c2 = Fn6236(m, FN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	if c2 == 0 {
		goto bW
	}
	FO = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[241])))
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
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[242])))
	ak = Fn6236(m, FT)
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
	FA = m.G26
	if iG != FA {
		goto fo
	}
	FB = m.G26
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
	FE = m.G10
	if iG == FE {
		FF = m.G10
		FG = *(*int32)(unsafe.Add(a, uint32(FF)+44))
		FH = m.T0[FG].(func(*base.Module, int32) int32)(m, bz)
		a = m.M
		cu = FH
		goto u
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[232])))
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
	cv = Fn6359(m, bN, bO)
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
	FX = m.G12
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
	FY = Fn6238(m, c5, qj, qi, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = FY
	Fn6225(m, iL)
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
	F1 = m.G12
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
	F4 = Fn6238(m, F3, eK, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F4
	Fn6225(m, c7)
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
	Hw = m.G5
	if rP != 0 {
		js = Hw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Hx = m.G5
	js = Hx
	goto aq
b9:
	Gm = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[243])))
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
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[244])))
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
	qY = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[243])))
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
	q0 = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[244])))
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
	Fn6225(m, GL)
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
	rf = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[238])))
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
	GR = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[245])))
	GS = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[246])))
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
	GV = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[247])))
	GW = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[246])))
	GX = m.Env.PyDict_SetItem(m, GU, GV, GW)
	a = m.M
	if GX < jf {
		v = jf
		w = eQ
		x = e
		goto a
	}
	c8 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[248])))
	GZ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[249])))
	G2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[216])))
	G3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[250])))
	jg = Fn6241(m, c8+861540, GY, c, GZ, G2, G3)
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
	Fn6225(m, N)
	a = m.M
	cy = G7
fM:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jn
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[236])))
	da = Fn6236(m, Hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	if da == jn {
		goto as
	}
	Hn = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[241])))
	Ho = *(*int32)(unsafe.Add(a, uint32(da)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Ho)+72))
	if rC == 0 {
		goto fN
	}
	Hp = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, da, rB)
	a = m.M
	aZ = Hp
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
	Hr = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Hs = m.G12
	if Hr == Hs {
		goto fP
	}
	bQ = aZ
	eS = -2147483646
	eT = R
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ht
	rJ = 0
	Hu = Fn6238(m, bQ, eT, eS, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6225(m, Hv)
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
	jb = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[251])))
	rd = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < rd {
		eO = jb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = rd + 1
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[251])))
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
	GC = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[232])))
	GD = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	GE = m.G27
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
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[252])))
	q9 = Fn6361(m, b+88, GG)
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
	q5 = Fn6360(m, eN, GC)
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
	G8 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[245])))
	Ha = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[246])))
	Hb = m.Env.PyDict_SetItem(m, cx, G8, Ha)
	a = m.M
	if Hb < ru {
		v = ru
		w = eR
		x = e
		goto a
	}
	rw = m.G1
	jj = 0
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Hd = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[247])))
	He = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[246])))
	Hf = m.Env.PyDict_SetItem(m, Hc, Hd, He)
	a = m.M
	if Hf < jj {
		v = jj
		w = eR
		x = e
		goto a
	}
	c9 = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[248])))
	Hh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[249])))
	Hi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[216])))
	Hj = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[253])))
	jk = Fn6241(m, c9+861556, Hg, c, Hh, Hi, Hj)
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
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rA
	cy = Hk
	goto fM
fN:
	Hq = m.Env.PyObject_GetAttr(m, da, rB)
	a = m.M
	aZ = Hq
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
	HB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dc
	HC = m.G9
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	HE = Fn6238(m, HD, b+68, -2147483647, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = HE
	HF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, HF)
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
	HG = m.G5
	if si == 0 {
		sj = 0
		sr = sj
		ss = ju
		st = e6
		su = HG
		sv = sj
		goto eL
	}
	jw = 0
	Fn6282(m, si, jw, jw)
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
	HH = m.G5
	sn = sm
	so = ju
	sp = HH
	sq = jw
	goto eK
ev:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if sE != 1 {
		goto es
	}
	sG = 0
	sH = 227
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[254])))
	sI = Fn6358(m, sF, HK)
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
	HL = m.G1
	sJ = 0
	HM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HN = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[255])))
	sK = Fn6358(m, HM, HN)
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
	HR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	HS = m.Env.PyObject_SetItem(m, h, HR, L)
	a = m.M
	if sM <= HS {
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
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[256])))
	HQ = m.Env.PyObject_SetItem(m, h, HP, L)
	a = m.M
	if sL <= HQ {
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
	HT = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[257])))
	HU = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[246])))
	HV = m.Env.PyDict_SetItem(m, X, HT, HU)
	a = m.M
	if HV < sO {
		bZ = de
		b0 = sO
		b1 = X
		goto e
	}
	sQ = 0
	sR = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[258])))
	HX = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[259])))
	HY = m.Env.PyDict_SetItem(m, X, HW, HX)
	a = m.M
	if HY < sQ {
		bZ = de
		b0 = sQ
		b1 = X
		goto e
	}
	jB = 0
	sS = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[247])))
	H0 = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[246])))
	H1 = m.Env.PyDict_SetItem(m, X, HZ, H0)
	a = m.M
	if H1 < jB {
		bZ = de
		b0 = jB
		b1 = X
		goto e
	}
	df = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[260])))
	H3 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[249])))
	H4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[216])))
	H5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[261])))
	jC = Fn6241(m, df+861524, H2, c, H3, H4, H5)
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
	Fn6225(m, q)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[236])))
	bB = Fn6236(m, H7)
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
	JN = m.G1
	ff = 0
	JO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JP = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[262])))
	u0 = Fn6358(m, JO, JP)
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
	Ix = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tC = m.Env.PySequence_Contains(m, g, Ix)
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
	Ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s8 = Ii
f6:
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = s8
	Ij = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Ik = m.G12
	if Ij == Ik {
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
	Il = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jJ = Il
f9:
	Im = *(*int32)(unsafe.Add(a, uint32(jJ)+16))
	In = *(*int32)(unsafe.Add(a, uint32(Im)+4))
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(In)+87)))
	if Io&16 != 0 {
		goto ga
	}
	Ip = m.G1
	Iq = m.G15
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	m.Env.PyErr_SetString(m, Ir, Ip+22081)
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
	Ie = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[263])))
	If = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(If)+72))
	if sZ == 0 {
		goto gd
	}
	Ig = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, bC, sY)
	a = m.M
	aT = Ig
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
	H8 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[264])))
	H9 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(H9)+72))
	if sU == 0 {
		goto gg
	}
	Ia = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, bB, sT)
	a = m.M
	jD = Ia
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
	Ib = m.Env.PyObject_GetAttr(m, bB, sT)
	a = m.M
	jD = Ib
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
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[236])))
	bC = Fn6236(m, Id)
	a = m.M
	if bC != 0 {
		goto gc
	}
	sX = e8
	goto fZ
gd:
	Ih = m.Env.PyObject_GetAttr(m, bC, sY)
	a = m.M
	aT = Ih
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
	Is = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	It = m.G12
	if Is == It {
		goto gm
	}
	dl = 0
	fa = R
	fb = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Iv = Fn6238(m, Iu, fa, fb, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Iv
	Fn6225(m, dl)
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
	Fn6225(m, e9)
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
	Iw = Fn6363(m, p, tz)
	a = m.M
	if Iw != -1 {
		goto gs
	}
	tA = 254
	goto gp
f4:
	if tC != 1 {
		goto f1
	}
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[265])))
	jU = Fn6236(m, Iz)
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
	IA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tE = m.Env.PySequence_Contains(m, jU, IA)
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
	Fn6225(m, d)
	a = m.M
	n = h
gu:
	tI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	IB = m.G16
	IC = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[218])))
	if tI == IB {
		goto gv
	}
	ID = m.G35
	if tI != ID {
		goto gw
	}
gv:
	IE = Fn6355(m, n, tJ)
	a = m.M
	aV = IE
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	bR = 262
	if aV == 0 {
		O = bR
		P = n
		Q = a0
		goto b
	}
	IG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[228])))
	IH = m.G5
	if dm != IH {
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
	IM = m.G18
	if a1 == IM {
		goto cK
	}
	IN = m.G17
	if a1 == IN {
		goto cK
	}
	IO = m.G5
	if a1 != IO {
		goto gz
	}
cK:
	IP = m.G18
	jX = base.B2i32(a1 == IP)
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
	JI = m.G16
	JJ = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[235])))
	if uU == JI {
		goto gE
	}
	JK = m.G35
	if uU != JK {
		goto gF
	}
gE:
	JL = Fn6355(m, n, uV)
	a = m.M
	fe = JL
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
	IF = m.Env.PyObject_GetItem(m, n, tJ)
	a = m.M
	aV = IF
	goto gx
gy:
	jW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	II = m.G10
	if jW == II {
		goto aB
	}
	IJ = m.G26
	if jW != IJ {
		goto gI
	}
	if aV != dm {
		goto aB
	}
gJ:
	a5 = aV
	goto h
gK:
	IL = m.Env.PyUnicode_Equal(m, aV, dm)
	a = m.M
	tO = base.B2i32(IL != 0)
	goto gB
gI:
	IK = m.G27
	if jW != IK {
		goto aB
	}
	if aV != dm {
		goto gK
	}
	goto gJ
gz:
	IQ = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	jX = IQ
	goto gA
gC:
	IR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[229])))
	IS = m.G5
	if dn != IS {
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
	IX = m.G18
	if a3 == IX {
		goto cN
	}
	IY = m.G17
	if a3 == IY {
		goto cN
	}
	IZ = m.G5
	if a3 != IZ {
		goto gM
	}
cN:
	I0 = m.G18
	jZ = base.B2i32(a3 == I0)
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
	I2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[230])))
	I3 = m.G5
	if do != I3 {
		goto gP
	}
	I4 = m.G5
	if bS != I4 {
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
	Je = m.G16
	Jf = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[218])))
	if tZ == Je {
		goto gQ
	}
	Jg = m.G35
	if tZ != Jg {
		goto gR
	}
gQ:
	Jh = Fn6355(m, n, t0)
	a = m.M
	bT = Jh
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
	IT = m.G10
	if jY == IT {
		goto aC
	}
	IU = m.G26
	if jY != IU {
		goto gU
	}
	if a2 != dn {
		goto aC
	}
	a5 = a2
	goto h
gU:
	IV = m.G27
	if jY != IV {
		goto aC
	}
	if a2 == dn {
		a5 = a2
		goto h
	}
	IW = m.Env.PyUnicode_Equal(m, a2, dn)
	a = m.M
	tT = base.B2i32(IW != 0)
	goto gO
gM:
	I1 = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	jZ = I1
	goto gN
gV:
	Jd = m.Env.PyUnicode_Equal(m, bS, do)
	a = m.M
	dp = base.B2i32(Jd != 0)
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
	I8 = m.G18
	if a4 == I8 {
		goto cQ
	}
	I9 = m.G17
	if a4 == I9 {
		goto cQ
	}
	Ja = m.G5
	if a4 != Ja {
		goto gW
	}
cQ:
	Jb = m.G18
	j1 = base.B2i32(a4 == Jb)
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
	I5 = m.G10
	if j0 == I5 {
		goto v
	}
	I6 = m.G26
	if j0 != I6 {
		goto gY
	}
	if bS != do {
		goto v
	}
	dp = 1
	goto w
gY:
	I7 = m.G27
	if j0 != I7 {
		goto v
	}
	if bS != do {
		goto gV
	}
	dp = 1
	goto w
gW:
	Jc = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	j1 = Jc
	goto gX
gR:
	Ji = m.Env.PyObject_GetItem(m, n, t0)
	a = m.M
	bT = Ji
	goto gS
gT:
	Fn6225(m, B)
	a = m.M
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j3
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[266])))
	t1 = Fn6358(m, bT, Jk)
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
	Jl = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[267])))
	t4 = Fn6358(m, bT, Jm)
	a = m.M
	if t4 < t2 {
		goto aD
	}
	if t4 == 0 {
		goto cU
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Jn = m.G16
	Jo = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[268])))
	if t5 == Jn {
		goto g2
	}
	Jp = m.G35
	if t5 != Jp {
		goto g3
	}
g2:
	Jq = Fn6355(m, n, t6)
	a = m.M
	cC = Jq
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	if cC == 0 {
		goto aD
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	Js = m.G16
	Jt = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[218])))
	if t7 == Js {
		goto g5
	}
	Ju = m.G35
	if t7 != Ju {
		goto g6
	}
g5:
	Jv = Fn6355(m, cC, t8)
	a = m.M
	j4 = Jv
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
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Jz = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[266])))
	ub = Fn6358(m, Jy, Jz)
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
	Fn6225(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fk = n
	fl = bT
	cF = ka
	goto bz
cU:
	JE = m.G1
	us = 0
	JF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JG = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[269])))
	ut = Fn6358(m, JF, JG)
	a = m.M
	if us <= ut {
		goto g9
	}
	kb = us
	kc = 270
	goto cS
cT:
	JA = m.G1
	uf = 0
	JB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JC = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[269])))
	ug = Fn6358(m, JB, JC)
	a = m.M
	if uf <= ug {
		goto ha
	}
	kb = uf
	kc = 268
	goto cS
g3:
	Jr = m.Env.PyObject_GetItem(m, n, t6)
	a = m.M
	cC = Jr
	goto g4
g6:
	Jw = m.Env.PyObject_GetItem(m, cC, t8)
	a = m.M
	j4 = Jw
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
	ui = uh + 1009392
	uj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[270])))
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	if uk < 1073741824 {
		up = ui
		uq = uj
		ur = uk
		goto cY
	}
	j8 = ui
cZ:
	JD = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = JD
	goto cW
cY:
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur + 1
	j8 = up
	goto cZ
hb:
	ul = m.G1
	um = ul + 1009372
	un = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[271])))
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
	uv = uu + 1009396
	uw = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[272])))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	if ux < 1073741824 {
		uC = uv
		uD = uw
		uE = ux
		goto c0
	}
	j9 = uv
c1:
	JH = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = JH
	goto cW
c0:
	*(*int32)(unsafe.Add(a, uint32(uD))) = uE + 1
	j9 = uC
	goto c1
hc:
	uy = m.G1
	uz = uy + 1009376
	uA = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[273])))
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
	JM = m.Env.PyObject_GetItem(m, n, uV)
	a = m.M
	fe = JM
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
	JQ = m.G17
	if L != JQ {
		goto c3
	}
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[236])))
	JT = m.G17
	bD = Fn6236(m, JS)
	a = m.M
	if bD != 0 {
		goto hd
	}
	kd = 0
	vG = kd
	vH = kd
	vI = kd
	vJ = ff
	vK = JT
	goto cy
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	km = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	J4 = m.G27
	if km != J4 {
		goto he
	}
	vf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vf {
		a6 = bU
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = vf + 1
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = J5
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
	JU = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[241])))
	JV = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(JV)+72))
	if u2 == 0 {
		goto hf
	}
	JW = m.T0[u2].(func(*base.Module, int32, int32) int32)(m, bD, u1)
	a = m.M
	ke = JW
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ke
	JY = m.G17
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
	vS = JY
	goto bA
hf:
	JX = m.Env.PyObject_GetAttr(m, bD, u1)
	a = m.M
	ke = JX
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
	JZ = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	J0 = m.G12
	if JZ == J0 {
		goto hi
	}
	dr = 0
	fh = -2147483646
	fi = R
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J2 = Fn6238(m, J1, fi, fh, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J2
	Fn6225(m, dr)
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
	J3 = m.G17
	if fj != 0 {
		goto hj
	}
	kl = 0
	vG = kl
	vH = kl
	vI = vb
	vJ = kl
	vK = J3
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
	Kh = m.G27
	if kn != Kh {
		goto hm
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < vh {
		bE = bV
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = vh + 1
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dt = Ki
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
	J6 = m.G26
	if km == J6 {
		J7 = m.G26
		J8 = *(*int32)(unsafe.Add(a, uint32(J7)+44))
		J9 = m.T0[J8].(func(*base.Module, int32) int32)(m, bU)
		a = m.M
		ds = J9
		goto aE
	}
	Ka = m.G10
	if km == Ka {
		Kb = m.G10
		Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+44))
		Kd = m.T0[Kc].(func(*base.Module, int32) int32)(m, bU)
		a = m.M
		ds = Kd
		goto aE
	}
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[232])))
	Kg = m.Env.PyObject_Format(m, bU, Kf)
	a = m.M
	ds = Kg
	goto aE
c7:
	ko = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ku
	Kv = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kv
	Kw = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	vi = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	Kx = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	Ky = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	vk = 25
	vl = 31
	vm = 2
	vn = 7
	vo = Fn6364(m, b+64, 5, Kx+Ky+50, vj<<(uint(vk)%32)>>(uint(vl)%32)+int32(uint32(vj)>>(uint(vm)%32))&vn|(vi<<(uint(vk)%32)>>(uint(vl)%32)+int32(uint32(vi)>>(uint(vm)%32))&vn))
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
	Kj = m.G26
	if kn == Kj {
		Kk = m.G26
		Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+44))
		Km = m.T0[Kl].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dt = Km
		goto aG
	}
	Kn = m.G10
	if kn == Kn {
		Ko = m.G10
		Kp = *(*int32)(unsafe.Add(a, uint32(Ko)+44))
		Kq = m.T0[Kp].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dt = Kq
		goto aG
	}
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[232])))
	Kt = m.Env.PyObject_Format(m, bV, Ks)
	a = m.M
	dt = Kt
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
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Kz
	KA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KA
	kq = 0
	KB = m.G6
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	KD = Fn6238(m, KC, b+60, -2147483647, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, KE)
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
	Fn6282(m, vw, ks, ks)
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
	KG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KH = m.Env.PyDict_SetItem(m, ky, KG, L)
	a = m.M
	if !(vV <= KH) {
		fn = 0
		yw = fn
		yx = fn
		yy = fn
		yz = vV
		yA = fn
		goto bm
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6225(m, u)
	a = m.M
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kz
	KI = m.G1
	vW = 275
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	KK = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[277])))
	vX = Fn6358(m, KJ, KK)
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
	KL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	vZ = KL
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vZ
	v0 = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KM
	dx = 0
	KN = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[240])))
	KO = m.Env.PyObject_VectorcallMethod(m, KN, b+64, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = KO
	KP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, KP)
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
	KQ = m.G5
	if dy == KQ {
		goto dc
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KR = m.G16
	KS = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[278])))
	if v3 == KR {
		goto hp
	}
	KT = m.G35
	if v3 != KT {
		goto hq
	}
hp:
	KU = Fn6355(m, i, v4)
	a = m.M
	fo = KU
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fo
	v5 = 277
	if fo == 0 {
		k5 = v5
		k6 = dx
		goto al
	}
	v6 = 0
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[278])))
	KY = m.Env.PyDict_SetItem(m, dw, KX, fo)
	a = m.M
	if KY < v6 {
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
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[236])))
	bF = Fn6236(m, K0)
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
	K1 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[241])))
	K2 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(K2)+72))
	if wc == 0 {
		goto hu
	}
	K3 = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, bF, wb)
	a = m.M
	aa = K3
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
	KV = m.Env.PyObject_GetItem(m, i, v4)
	a = m.M
	fo = KV
	goto hr
hu:
	K4 = m.Env.PyObject_GetAttr(m, bF, wb)
	a = m.M
	aa = K4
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
	K5 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[242])))
	wf = Fn6236(m, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wf
	if wf == 0 {
		goto bq
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = Fn6243(m, g, K7)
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
	K8 = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	K9 = m.G12
	if K8 == K9 {
		goto hx
	}
	fq = -2147483647
	fr = R
	dD = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	La = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dE = Fn6238(m, La, fr, fq, dB)
	a = m.M
	Fn6225(m, dD)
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
	Lb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Lc = m.G12
	if Lb == Lc {
		goto hB
	}
	bW = aa
	ft = R
	fu = -2147483646
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ld
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	wv = 0
	Le = Fn6238(m, bW, ft, fu, wv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Le
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, Lf)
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
	Lg = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Lg
	Lh = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	Li = m.Env.PyObject_VectorcallMethod(m, Lh, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Li
	Fn6225(m, a7)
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
	Fn6225(m, D)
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
	Lj = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Lj
	dI = 0
	Lk = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[240])))
	Ll = m.Env.PyObject_VectorcallMethod(m, Lk, b+64, int32(-2147483646), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ll
	Fn6225(m, aW)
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
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = Lm
hH:
	Fn6225(m, A)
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
	Ln = m.G5
	if fx == Ln {
		goto hI
	}
	Lo = m.G5
	if bX != Lo {
		goto hJ
	}
	Lp = m.G1
	Lq = m.G15
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	m.Env.PyErr_SetString(m, Lr, Lp+62604)
	a = m.M
	Ls = m.G5
	xG = 284
	xH = Ls
	goto bu
k:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[279])))
	LV = m.Env.PyObject_SetItem(m, a7, LU, aW)
	a = m.M
	if k1 <= LV {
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
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[280])))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LS = m.Env.PyObject_SetItem(m, aW, LQ, LR)
	a = m.M
	if xd <= LS {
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
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[281])))
	bG = Fn6236(m, LI)
	a = m.M
	if bG == fA {
		k2 = dM
		k3 = fA
		goto am
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	LK = m.G12
	if LJ == LK {
		goto hM
	}
	bY = bG
	fB = -2147483647
	fC = R
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	LL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LL
	w4 = 0
	cI = Fn6238(m, bY, fC, fB, w4)
	a = m.M
	LM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6225(m, LM)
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
	LN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LO = m.Env.PyDict_SetItem(m, LN, cF, cI)
	a = m.M
	if w7 <= LO {
		goto hK
	}
	w8 = dM
	w9 = w7
	xa = cI
	goto dq
hJ:
	Lt = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Lu = m.G16
	if Lt != Lu {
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
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[281])))
	dJ = Fn6236(m, Lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	kP = 285
	if dJ == 0 {
		dP = kP
		dQ = dI
		goto j
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	Lz = m.G12
	if Ly == Lz {
		goto hP
	}
	dL = 0
	fy = R
	fz = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	LA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cH = Fn6238(m, LA, fy, fz, 0)
	a = m.M
	Fn6225(m, dL)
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
	LB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LC = m.Env.PyDict_SetItem(m, LB, cF, cH)
	a = m.M
	if LC < wT {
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
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[280])))
	LF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	LG = m.Env.PyObject_SetItem(m, aW, LE, LF)
	a = m.M
	if wW <= LG {
		goto hQ
	}
	dP = 283
	dQ = wW
	goto j
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kO
	Lv = m.G16
	wM = Fn6238(m, Lv, b+68, -2147483647, kO)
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
	z1 = 125320
	goto d2
}
