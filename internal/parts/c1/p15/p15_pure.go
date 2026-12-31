//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p14"
	"unsafe"
)

func Fn4154(m *base.Module) int32 {
	a := m.M
	var j, b, d, k, e, f, l, g, c, n, h, i int32
	var o int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	e = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = h
	if h != 0 {
		i = 0
		goto b
	}
a:
	i = -1
b:
	m.G0 = b + 16
	return i
}
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, Id, b, c, Ie, If, ho, no, Ig, Ih, Ii, Ij, np, hp, Ik, nq int32
	var Il, Im, b3, nr, ns, In, Io, nt, Ip, Iq, Ir, b4, nu, nv, Is, hq int32
	var nw, It, Iu, nx, Iv, Iw, Ix, b5, ny, Iy, Iz, hr, cD, nz, nA, hs int32
	var ht, hu, nB, nC, eG, aD, eH, IA, IB, aa, nD, nE, hv, nF, nG, hw int32
	var IC, ID, IE, IF, nH, nI, nJ, nK, IG, IH, II, IJ, IK, IL, nL, nM int32
	var nN, nO, IM, nP, IN, IO, IP, IQ, nQ, nR, IR, hx, IS, cE, nS, nT int32
	var IT, IU, IV, nU, aq, IW, nV, IX, nW, IY, IZ, F, nX, nY, nZ, I0 int32
	var hy, I1, cF, n0, n1, I2, I3, I4, n2, ar, I5, n3, I6, n4, I7, I8 int32
	var hz, eI, n5, n6, n7, I9, hA, Ja, cG, n8, n9, Jb, Jc, Jd, oa, b6 int32
	var hB, Je, Jf, hC, cH, ob, oc, hD, hE, hF, od, oe, aE, eJ, eK, Jg int32
	var Jh, cI, of, og, oh, oi, hG, oj, ok, hH, Ji, Jj, hI, hJ, ol, om int32
	var on, oo, op, oq, cJ, Jk, or, eL, os, ot, ou, ov, ow, ox, hK, oy int32
	var Jl, aF, Jm, Jn, hL, hM, oz, oA, oB, oC, b7, cK, oD, oE, Jo, Jp int32
	var Jq, cL, oF, oG, oH, oI, oJ, oK, oL, hN, oM, oN, oO, Jr, hO, Js int32
	var cM, oP, oQ, Jt, Ju, Jv, oR, as, Jw, oS, Jx, oT, Jy, Jz, hP, oU int32
	var oV, hQ, JA, JB, hR, cN, oW, oX, hS, hT, hU, oY, oZ, eM, aG, eN int32
	var JC, JD, eO, o0, o1, hV, o2, o3, o4, o5, o6, JE, o7, hW, JF, o8 int32
	var JG, JH, at, JI, o9, JJ, pa, JK, JL, pb, pc, JM, JN, JO, JP, pd int32
	var pe, pf, pg, bm, bn, JQ, JR, ph, JS, JT, aH, JU, pi, JV, pj, JW int32
	var JX, au, pk, pl, JY, JZ, hX, hY, pm, pn, po, pp, hZ, cO, pq, pr int32
	var J0, J1, ps, pt, eP, pu, pv, pw, J2, px, h0, J3, py, J4, J5, eQ int32
	var pz, h1, J6, J7, eR, h2, pA, pB, pC, pD, pE, J8, J9, Ka, Kb, Kc int32
	var Kd, b8, h3, pF, Ke, Kf, pG, Kg, Kh, Ki, aI, Kj, Kk, Kl, Km, pH int32
	var pI, pJ, cP, eS, pK, cQ, Kn, Ko, Kp, Kq, pL, pM, pN, Kr, Ks, cR int32
	var pO, b9, pP, pQ, ca, Kt, pR, Ku, Kv, h4, pS, Kw, Kx, pT, Ky, Kz int32
	var KA, T, cb, h5, KB, KC, KD, KE, pU, pV, pW, pX, pY, cS, KF, KG int32
	var KH, KI, pZ, p0, p1, h6, p2, KJ, KK, p3, KL, KM, KN, eT, h7, p4 int32
	var p5, KO, p6, KP, h8, p7, KQ, KR, aJ, KS, KT, h9, ia, p8, p9, qa int32
	var qb, qc, cT, qd, ib, KU, qe, KV, qf, qg, ic, qh, qi, KW, KX, cU int32
	var qj, KY, KZ, id, cV, qk, ql, ie, ig, ih, qm, qn, eU, cW, eV, K0 int32
	var K1, ab, ii, qo, qp, ij, K2, K3, K4, K5, qq, qr, qs, qt, qu, K6 int32
	var qv, K7, ik, K8, qw, qx, qy, K9, La, cc, Lb, qz, qA, qB, Lc, qC int32
	var Ld, il, Le, qD, qE, im, qF, Lf, Lg, qG, Lh, Li, Lj, Q, Lk, cX int32
	var Ll, Lm, Ln, in, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, qH, eW, qI, qJ int32
	var qK, Lw, io, qL, Lx, Ly, qM, Lz, LA, LB, B, eX, LC, LD, LE, LF int32
	var qN, qO, qP, eY, qQ, cY, LG, LH, LI, LJ, qR, qS, qT, qU, qV, LK int32
	var qW, LL, LM, cZ, LN, LO, LP, LQ, qX, qY, qZ, LR, LS, eZ, q0, LT int32
	var c0, LU, LV, LW, LX, q1, q2, q3, ip, q4, LY, LZ, q5, L0, Ma, Mb int32
	var C, iq, ir, Mc, Md, Me, Mf, q6, q7, q8, e0, q9, Mg, Mh, aK, Mi int32
	var ra, Mj, rb, Mk, rc, rd, Ml, is, re, rf, it, Mm, Mn, iu, c1, rg int32
	var rh, iv, iw, ix, ri, rj, e1, c2, e2, Mo, bo, iy, rk, rl, rm, rn int32
	var ro, rp, rq, Mp, iz, rr, Mq, Mr, rs, Ms, Mt, Mu, bp, rt, ru, rv int32
	var Mv, Mw, Mx, c3, My, Mz, iA, c4, rw, rx, iB, iC, iD, ry, rz, e3 int32
	var c5, e4, MA, MB, MC, iE, rA, rB, rC, bq, MD, ME, MF, MG, rD, rE int32
	var MH, rF, e5, rG, rH, rI, MI, rJ, MJ, iF, MK, c6, rK, rL, ML, MM int32
	var MN, rM, iG, rN, e6, MO, rO, MP, rP, MQ, MR, iH, rQ, iI, rR, rS int32
	var rT, MS, MT, rU, iJ, rV, rW, MU, MV, rX, c7, rY, iK, rZ, r0, c8 int32
	var MW, MX, MY, MZ, r1, r2, r3, iL, r4, M0, M1, r5, M2, M3, M4, aL int32
	var M5, M6, M7, M8, r6, r7, r8, c9, e7, r9, iM, M9, Na, aM, Nb, sa int32
	var Nc, sb, Nd, sc, Ne, da, sd, se, Nf, av, sf, sg, Ng, Nh, iN, iO int32
	var sh, si, sj, sk, iP, db, sl, sm, Ni, sn, so, e8, sp, Nj, dc, sq int32
	var sr, ss, Nk, st, iQ, su, Nl, Nm, sv, Nn, No, Np, br, e9, sw, sx int32
	var sy, Nq, sz, Nr, Ns, aN, Nt, Nu, iR, iS, sA, sB, sC, sD, dd, sE int32
	var sF, Nv, Nw, Nx, Ny, sG, sH, sI, bs, Nz, NA, NB, NC, sJ, sK, ND int32
	var sL, fa, sM, sN, sO, NE, sP, NF, iT, NG, de, sQ, sR, NH, NI, NJ int32
	var sS, iU, fb, NK, sT, NL, sU, NM, NN, bt, iV, sV, sW, sX, NO, sY int32
	var sZ, s0, NP, NQ, s1, fc, s2, iW, s3, s4, df, NR, NS, NT, NU, s5 int32
	var s6, s7, dg, NV, NW, NX, NY, s8, s9, ta, NZ, N0, iX, tb, N1, dh int32
	var N2, N3, iY, iZ, tc, td, i0, i1, i2, te, tf, fd, fe, N4, N5, N6 int32
	var N7, N8, di, N9, tg, i3, th, ti, tj, tk, tl, i4, tm, tn, to, tp int32
	var Oa, Ob, tq, i5, Oc, tr, Od, Oe, ac, Of, ts, Og, tt, Oh, Oi, tu int32
	var tv, Oj, Ok, Ol, Om, tw, tx, ty, tz, tA, On, tB, Oo, tC, i6, Op int32
	var tD, Oq, Or, bu, tE, dj, Os, tF, tG, tH, tI, tJ, tK, tL, tM, tN int32
	var tO, tP, tQ, i7, Ot, dk, Ou, Ov, Ow, Ox, tR, tS, tT, cd, Oy, i8 int32
	var tU, Oz, OA, OB, tV, OC, OD, tW, tX, tY, tZ, t0, t1, t2, t3, t4 int32
	var t5, i9, OE, ja, t6, t7, jb, t8, dl, OF, OG, OH, OI, t9, ua, ub int32
	var uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, jc, ff, OJ, un, OK int32
	var OL, uo, ce, fg, up, uq, ur, us, OM, ut, ON, OO, OP, uu, uv, OQ int32
	var dm, OR, OS, OT, OU, uw, ux, uy, uz, uA, uB, OV, OW, OX, uC, OY int32
	var OZ, O0, O1, fh, uD, uE, O2, uF, O3, O4, bv, O5, O6, O7, O8, uG int32
	var uH, O9, uI, fi, uJ, uK, jd, uL, Pa, Pb, uM, Pc, Pd, Pe, fj, Pf int32
	var uN, Pg, Ph, Pi, je, uO, uP, dn, Pj, Pk, Pl, Pm, uQ, uR, uS, fk int32
	var uT, jf, Pn, Po, uU, uV, Pp, jg, uW, Pq, Pr, U, uX, Ps, Pt, uY int32
	var uZ, fl, u0, Pu, u1, jh, u2, u3, do, Pv, Pw, Px, Py, ji, u4, u5 int32
	var u6, Pz, PA, PB, fm, u7, jj, u8, u9, jk, va, dp, dq, jl, vb, vc int32
	var vd, jm, ve, vf, jn, vg, PC, jo, aO, PD, dr, vh, jp, vi, vj, fn int32
	var vk, PE, vl, PF, PG, PH, jq, vm, vn, vo, vp, vq, PI, PJ, PK, vr int32
	var vs, vt, vu, vv, vw, ds, dt, du, vx, vy, H, vz, vA, PL, V, jr int32
	var PM, js, vB, PN, vC, jt, vD, PO, vE, fo, vF, vG, fp, PP, vH, vI int32
	var PQ, dv, PR, cf, PS, ju, PT, PU, PV, PW, vJ, vK, vL, vM, dw, PX int32
	var vN, PY, vO, vP, PZ, vQ, P0, P1, fq, vR, vS, P2, P3, dx, P4, P5 int32
	var jv, dy, vT, vU, jw, jx, jy, vV, vW, dz, fr, fs, P6, P7, jz, vX int32
	var vY, vZ, v0, P8, cg, P9, v1, jA, v2, Qa, v3, v4, Qb, dA, bw, Qc int32
	var dB, Qd, Qe, Qf, Qg, v5, v6, v7, ft, v8, Qh, Qi, aP, Qj, v9, Qk int32
	var wa, Ql, Qm, R, wb, wc, wd, Qn, Qo, aQ, we, Qp, Qq, jB, jC, wf int32
	var wg, wh, wi, wj, fu, wk, ch, Qr, Qs, bx, wl, by, wm, wn, wo, wp int32
	var wq, wr, ws, Qt, Qu, ci, Qv, Qw, jD, dC, wt, wu, jE, jF, wv, ww int32
	var aR, fv, fw, Qx, Qy, bz, wx, Qz, QA, wy, wz, wA, wB, wC, wD, wE int32
	var wF, wG, jG, wH, wI, wJ, fx, wK, QB, QC, aS, QD, wL, QE, wM, QF int32
	var QG, aw, wN, wO, QH, QI, jH, jI, wP, wQ, wR, wS, wT, jJ, dD, wU int32
	var QJ, QK, wV, wW, wX, jK, wY, wZ, cj, w0, w1, w2, QL, QM, QN, QO int32
	var bA, w3, QP, QQ, QR, w4, w5, w6, w7, jL, w8, w9, xa, QS, xb, xc int32
	var QT, QU, aT, QV, QW, jM, jN, xd, xe, xf, xg, jO, dE, xh, xi, QX int32
	var ax, xj, xk, QY, QZ, Q0, Q1, Q2, xl, Q3, Q4, xm, jP, Q5, Q6, Q7 int32
	var Q8, Q9, Ra, Rb, Rc, Rd, xn, xo, Re, dF, Rf, Rg, Rh, Ri, xp, xq int32
	var xr, jQ, xs, Rj, Rk, xt, Rl, Rm, Rn, fy, Ro, xu, Rp, Rq, Rr, jR int32
	var xv, xw, xx, fz, xy, xz, Rs, Rt, Ru, bB, Rv, Rw, Rx, Ry, xA, xB int32
	var Rz, xC, fA, xD, xE, xF, RA, RB, x, xG, D, jS, RC, RD, ad, jT int32
	var xH, RE, RF, xI, RG, RH, RI, W, xJ, xK, xL, RJ, RK, xM, xN, xO int32
	var jU, xP, xQ, xR, RL, xS, RM, RN, jV, dG, xT, xU, jW, jX, xV, xW int32
	var fB, aU, fC, RO, RP, RQ, RR, bC, xX, S, RS, jY, xY, xZ, x0, x1 int32
	var x2, x3, x4, x5, RT, RU, x6, x7, x8, fD, x9, RV, ya, RW, jZ, fE int32
	var fF, fG, yb, fH, l, dH, j0, bD, RX, RY, yc, RZ, j1, yd, j2, ye int32
	var yf, j3, j4, yg, yh, R0, R1, R2, yi, yj, R3, R4, j5, j6, yk, yl int32
	var ym, yn, dI, j7, yo, yp, R5, yq, yr, ys, yt, yu, R6, yv, R7, R8 int32
	var R9, j8, yw, yx, yy, y, yz, Sa, Sb, yA, yB, j9, yC, Sc, yD, ka int32
	var yE, yF, dJ, Sd, Se, Sf, Sg, yG, yH, yI, Sh, Si, Sj, fI, yJ, kb int32
	var yK, dK, yL, yM, yN, fJ, yO, yP, yQ, Sk, kc, ck, Sl, yR, yS, Sm int32
	var Sn, So, kd, yT, yU, fK, Sp, Sq, Sr, ke, Ss, St, kf, yV, fL, Su int32
	var yW, kg, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, kh, y8, ki int32
	var kj, y9, Sv, Sw, fM, za, Sx, zb, Sy, Sz, zc, SA, zd, SB, SC, SD int32
	var SE, bE, ze, kk, zf, SF, SG, aV, SH, zg, SI, zh, SJ, SK, bF, zi int32
	var zj, SL, SM, SN, SO, bG, zk, SP, SQ, SR, zl, zm, zn, zo, zp, zq int32
	var zr, zs, zt, kl, zu, zv, SS, ST, z, zw, km, zx, SU, SV, zy, SW int32
	var SX, SY, X, fN, SZ, S0, S1, S2, zz, zA, zB, zC, zD, kn, zE, S3 int32
	var zF, zG, zH, E, aW, S4, zI, zJ, S5, S6, bH, S7, S8, ko, zK, S9 int32
	var bI, zL, Ta, Tb, Tc, zM, zN, kp, zO, zP, zQ, zR, zS, zT, zU, zV int32
	var zW, zX, zY, Y, bJ, zZ, Td, fO, Te, z0, Tf, z1, Tg, Th, bK, fP int32
	var kq, Ti, Tj, dL, z2, z3, z4, Tk, Tl, z5, Tm, z6, z7, dM, z8, z9 int32
	var Tn, Aa, To, Tp, kr, Ab, Ac, Ad, Tq, Tr, Ts, ks, kt, Ae, Af, Ag int32
	var Ah, Ai, cl, fQ, Aj, Tt, Tu, Tv, Tw, dN, Ak, Tx, Al, Ty, Am, An int32
	var Ao, Ap, ku, Aq, Ar, kv, As, At, Au, Av, kw, fR, Aw, Ax, Ay, Az int32
	var dO, Tz, TA, TB, TC, TD, TE, dP, AA, TF, AB, TG, AC, TH, TI, kx int32
	var ky, AD, AE, dQ, fS, TJ, TK, aX, TL, AF, TM, AG, TN, TO, ae, AH int32
	var AI, TP, TQ, dR, TR, TS, kz, kA, AJ, AK, AL, AM, dS, kB, AN, AO int32
	var TT, TU, AP, AQ, AR, AS, TV, kC, TW, TX, kD, dT, AT, AU, kE, kF int32
	var kG, AV, AW, fT, dU, fU, TY, TZ, T1, kH, AX, AY, AZ, kI, A0, A1 int32
	var A2, kJ, T2, A3, T3, T4, kK, A4, kL, A5, T5, T6, T7, A6, A7, T8 int32
	var T9, Ua, Ub, kM, dV, Uc, Ud, Ue, Uf, fV, Ug, kN, A8, Uh, A9, kO int32
	var Ba, kP, Bb, Bc, Ui, fW, kQ, kR, Bd, Be, Uj, Uk, Ul, Bf, Bg, Um int32
	var Un, Uo, Up, dW, Uq, Ur, Us, Ut, kS, kT, Bh, kU, Bi, Bj, Uu, kV int32
	var kW, kX, Bk, Bl, Uv, Uw, Ux, dX, Uy, Uz, UA, UB, kY, kZ, Bm, k0 int32
	var Bn, Bo, UC, fX, UD, UE, UF, UG, aY, UH, Bp, UI, Bq, UJ, UK, ay int32
	var Br, Bs, Bt, UL, UM, k1, dY, Bu, Bv, k2, k3, Bw, Bx, aZ, fY, fZ int32
	var UN, UO, k4, UP, bL, By, UQ, UR, Bz, BA, BB, BC, BD, BE, US, UT int32
	var a0, UU, UV, dZ, d0, BF, BG, k5, k6, BH, BI, bM, d1, f0, f1, UW int32
	var BJ, BK, BL, k7, k8, UX, UY, cm, BM, UZ, U0, U1, a1, U2, U3, k9 int32
	var la, BN, BO, BP, BQ, d2, BR, BS, BT, U4, U5, U6, BU, BV, f2, BW int32
	var BX, lb, BY, U7, BZ, d3, U8, U9, Va, Vb, B0, B1, B2, B3, B4, B5 int32
	var B6, B7, lc, B8, B9, Ca, Cb, Cc, ld, d4, Vc, d5, Vd, Ve, Vf, Cd int32
	var Ce, Cf, Cg, Ch, le, Ci, Cj, Ck, Cl, Cm, lf, Vg, lg, Vh, Vi, lh int32
	var d6, Cn, Co, li, lj, lk, Cp, Cq, f3, d7, f4, Vj, Vk, Vl, Vm, Cr int32
	var Cs, ll, Ct, Cu, Cv, lm, Cw, Cx, Cy, Cz, CA, CB, ln, CC, CD, CE int32
	var lo, CF, CG, Vn, Vo, Vp, Vq, Vr, Vs, Vt, cn, co, cp, CH, CI, lp int32
	var CJ, CK, lq, Vu, CL, CM, Vv, Vw, Vx, f5, f6, f7, f8, f9, ga, lr int32
	var ls, lt, CN, CO, lu, lv, lw, CP, CQ, az, Vy, Vz, VA, VB, VC, lx int32
	var CR, CS, CT, CU, VD, VE, VF, VG, VH, VI, VJ, VK, cq, d8, VL, d9 int32
	var VM, VN, VO, VP, VQ, CV, ly, CW, VR, CX, CY, VS, VT, a2, VU, VV int32
	var lz, lA, CZ, C0, C1, C2, cr, C3, C4, gb, VW, VX, VY, bN, C5, gc int32
	var C6, C7, C8, C9, Da, Db, Dc, Dd, De, ea, VZ, V0, V1, V2, Df, Dg int32
	var Dh, lB, V3, V4, a3, V5, V6, lC, lD, Di, Dj, Dk, Dl, Dm, Dn, eb int32
	var lE, V7, af, Do, Dp, V8, V9, Wa, Wb, Dq, Dr, Ds, Dt, Du, Dv, Dw int32
	var Dx, lF, Dy, Wc, a4, Wd, gd, Dz, DA, DB, DC, We, Wf, Wg, Wh, ge int32
	var lG, lH, lI, DD, DE, DF, lJ, lK, lL, lM, ec, bO, lN, DG, DH, gf int32
	var Wi, Wj, Wk, Wl, Wm, Wn, DI, DJ, Wo, Wp, Wq, bP, ed, Wr, Ws, Wt int32
	var Wu, ee, Wv, Ww, Wx, Wy, DK, DL, Wz, DM, WA, DN, WB, WC, WD, WE int32
	var WF, gg, gh, WG, gi, DO, lO, DP, DQ, lP, DR, WH, DS, lQ, DT, WI int32
	var ef, DU, WJ, WK, WL, WM, gj, gk, WN, gl, DV, lR, DW, DX, lS, DY int32
	var WO, DZ, lT, D0, WP, eg, D1, lU, D2, D3, WQ, D4, lV, D5, D6, lW int32
	var D7, D8, WR, WS, WT, WU, WV, WW, cs, D9, Ea, Eb, WX, WY, WZ, W0 int32
	var eh, W1, W2, W3, W4, ei, W5, W6, ej, Ec, Ed, Ee, gm, Ef, Eg, Eh int32
	var gn, Ei, Ej, W7, ek, W8, W9, Xa, Xb, Ek, El, Xc, Em, Xd, En, Xe int32
	var Eo, Xf, Xg, Xh, Xi, gp, Ep, gq, Xj, gr, Eq, lX, Er, Es, lY, Et int32
	var Xk, Eu, lZ, Ev, Xl, el, Ew, Ex, Xm, Xn, Xo, Xp, Ey, Xq, Xr, Xs int32
	var Xt, gs, Ez, gt, Xu, gu, EA, l3, EB, EC, l4, ED, Xv, EE, l5, EF int32
	var Xw, em, EG, EH, Xx, Xy, Xz, XA, l6, EI, EJ, XB, EK, l7, EL, EM int32
	var l8, EN, EO, gv, EP, EQ, ER, gw, ES, ET, EU, gx, EV, EW, EX, bQ int32
	var XC, EY, XD, EZ, XE, Z, a5, XF, en, XG, XH, E0, XI, XJ, XK, eo int32
	var gy, ag, E1, E2, E3, E4, XL, XM, XN, XO, XP, l9, E5, E6, E7, XQ int32
	var XR, XS, XT, ma, XU, XV, XW, XX, XY, E8, XZ, X0, X1, X2, bR, E9 int32
	var Fa, Fb, Fc, Fd, X3, mb, X4, X5, X6, X7, X8, A, X9, Fe, mc, Ya int32
	var Ff, Yb, Yc, Yd, Ye, Fg, md, Yf, Fh, me, Yg, Fi, Yh, Yi, bS, Fj int32
	var Fk, Yj, Fl, mf, Yk, Yl, Ym, gz, Fm, Fn, mg, Fo, Fp, mh, gA, Fq int32
	var Fr, mi, Fs, Yn, mj, Yo, ep, Ft, Fu, Yp, Yq, Yr, Fv, mk, gB, Ys int32
	var Fw, Yt, Fx, Yu, Yv, aA, Fy, ml, Fz, FA, Yw, Yx, mm, mn, FB, FC int32
	var FD, FE, FF, eq, FG, Yy, Yz, YA, gC, FH, FI, FJ, FK, FL, gD, FM int32
	var FN, FO, YB, FP, mo, YC, FQ, YD, YE, ct, mp, er, YF, FR, YG, FS int32
	var YH, YI, mq, FT, YJ, YK, YL, YM, mr, FU, gE, ms, FV, FW, FX, FY int32
	var YN, YO, FZ, F0, YP, mt, YQ, es, F1, F2, YR, YS, YT, F3, mu, F4 int32
	var gF, YU, F5, YV, F6, YW, YX, mv, F7, mw, F8, F9, mx, YY, YZ, my int32
	var mz, Ga, Gb, mA, mB, mC, Gc, Gd, gG, gH, Y0, Y1, Y2, gI, gJ, Ge int32
	var Gf, Gg, mD, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Y3, bT, a6, Y4, Y5, Y6 int32
	var Y7, Go, mE, Y8, Gp, Y9, Za, Zb, Zc, Gq, Gr, Zd, Gs, mF, Ze, Gt int32
	var Zf, Zg, bU, Gu, Gv, Zh, Gw, gK, Zi, Zj, gL, Zk, mG, Gx, Gy, Gz int32
	var GA, GB, gM, Zl, Zm, et, mH, Zn, GC, Zo, GD, Zp, Zq, mI, mJ, GE int32
	var GF, mK, Zr, Zs, mL, mM, GG, GH, mN, mO, mP, GI, GJ, gN, gO, Zt int32
	var Zu, Zv, gP, Zw, mQ, GK, GL, gQ, GM, GN, Zx, GO, mR, Zy, GP, Zz int32
	var ZA, bV, GQ, ZB, ZC, GR, GS, GT, mS, GU, GV, mT, ZD, ZE, ZF, ZG int32
	var eu, mU, ZH, GW, ZI, GX, ZJ, ZK, mV, mW, GY, GZ, G2, mX, ZL, ZM int32
	var mY, ev, G3, G7, mZ, m0, m1, G8, Ha, gR, ew, gS, ZN, ZO, ZP, m2 int32
	var Hb, Hc, m3, gT, Hd, He, ZQ, ZR, ZS, ZT, ZU, ZV, bW, Hf, ah, ai int32
	var ZW, ZX, ZY, ZZ, cu, Z0, Z1, cv, cw, cx, cy, cz, m4, gU, gV, Hg int32
	var Hh, Hi, Hj, Hk, Hl, Hm, Hn, bX, bY, bZ, ex, ey, ez, eA, Ho, Hp int32
	var m5, m6, m7, Hq, m8, t, u, v, aj, ak, al, Hr, Hs, Ht, Hu, Hv int32
	var Hw, Hx, Hy, gW, gX, Z2, Z3, Z4, Z5, cA, Z6, Z7, eB, eC, eD, eE int32
	var Hz, m9, na, nb, nc, nd, ne, HA, HB, HC, HD, nf, ng, nh, ni, nj int32
	var HE, a7, a8, a9, ba, am, bb, bc, HF, HG, gY, gZ, g0, g1, g2, g3 int32
	var g4, bd, be, bf, bg, bh, bi, bj, HH, HI, HJ, HK, nk, HL, HM, HN int32
	var HO, Z8, HP, HQ, HR, HS, nl, nm, an, ao, ap, HT, g5, g6, g7, HU int32
	var d, e, f, n, o, p, q, r, s, HV, I, J, K, G, L, N int32
	var O, P, g8, HW, HX, g9, ha, hb, hc, hd, he, hf, hg, HY, HZ, hh int32
	var hi, b0, hj, b1, hk, hl, H0, H1, H2, H3, h, i, j, g, k, hm int32
	var H4, H5, b2, cB, aB, bk, cC, hn, H6, H7, H8, H9, Z9, Ia, aC, bl int32
	var eF, aaa, Ib, Ic int32
	var nn int64
	_, _, _, _, _, _, _, _, _, _, _ = Py, PB, PK, QN, Rd, Sg, Sj, Vx, W0, Xp, XA
	w = 0
	Id = m.G0
	b = Id - 288
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	Ie = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Ie {
	case 0:
		goto fS
	case 1:
		goto fT
	case 2:
		goto fU
	case 3:
		goto fV
	default:
		Ib = b
		Ic = w
	}
fW:
	m.G0 = Ib + 288
	return Ic
D:
	aaa = *(*int32)(unsafe.Add(a, uint32(eF)+280))
	Ib = eF
	Ic = aaa
	goto fW
i:
	*(*int32)(unsafe.Add(a, uint32(aC)+56)) = -1
	Fn7843(m, aC)
	a = m.M
	eF = bl
	goto D
m:
	hn = *(*int32)(unsafe.Add(a, uint32(bk)+240))
	if hn == 0 {
		goto U
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < H6 {
		goto U
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = H7
	if H7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
U:
	if aB == 0 {
		goto V
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < H8 {
		goto V
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = H9
	if H9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	Z9 = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	if Z9 == 0 {
		aC = b2
		bl = bk
		goto i
	}
	Ia = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, Ia+95317, cC, Ia+2662)
	a = m.M
	aC = b2
	bl = bk
	goto i
b:
	hm = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if hm == 0 {
		b2 = h
		cB = i
		aB = j
		bk = g
		cC = k
		goto m
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < H4 {
		b2 = h
		cB = i
		aB = j
		bk = g
		cC = k
		goto m
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = H5
	if H5 != 0 {
		b2 = h
		cB = i
		aB = j
		bk = g
		cC = k
		goto m
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	b2 = h
	cB = i
	aB = j
	bk = g
	cC = k
	goto m
E:
	if b0 == 0 {
		goto W
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < H0 {
		goto W
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = H1
	if H1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if b1 == 0 {
		goto X
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < H2 {
		goto X
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = H3
	if H3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
X:
	h = hh
	i = hi
	j = hk
	g = hj
	k = hl
	goto b
ba:
	HY = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < HY {
		hh = g9
		hi = ha
		b0 = hb
		hj = hc
		b1 = hd
		hk = he
		hl = hf
		goto E
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = HZ
	if HZ != 0 {
		hh = g9
		hi = ha
		b0 = hb
		hj = hc
		b1 = hd
		hk = he
		hl = hf
		goto E
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
	hh = g9
	hi = ha
	b0 = hb
	hj = hc
	b1 = hd
	hk = he
	hl = hf
	goto E
e:
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+276))
	if g8 == 0 {
		goto Y
	}
	HW = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < HW {
		goto Y
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = HX
	if HX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
Y:
	if P == 0 {
		hh = I
		hi = J
		b0 = K
		hj = G
		b1 = L
		hk = N
		hl = O
		goto E
	}
	g9 = I
	ha = J
	hb = K
	hc = G
	hd = L
	he = N
	hf = O
	hg = P
	goto ba
c:
	HV = 0
	I = n
	J = o
	K = HV
	G = p
	L = q
	N = r
	O = s
	P = HV
	goto e
a:
	n = l0
	o = d
	p = b
	q = 0
	r = e
	s = f
	goto c
Z:
	d = l1
	e = 0
	f = 255
	goto a
F:
	HU = 0
	I = l0
	J = l1
	K = HU
	G = b
	L = HU
	N = g5
	O = g6
	P = g7
	goto e
bb:
	g5 = 0
	g6 = 256
	g7 = F
	goto F
f:
	HT = 0
	I = l0
	J = l1
	K = HT
	G = b
	L = an
	N = HT
	O = ao
	P = ap
	goto e
aa:
	g5 = 0
	g6 = nl
	g7 = nm
	goto F
bc:
	d = l1
	e = 0
	f = 261
	goto a
bd:
	HS = 0
	g9 = l0
	ha = l1
	hb = HS
	hc = b
	hd = HS
	he = HP
	hf = HQ
	hg = HR
	goto ba
be:
	HJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < HJ {
		goto bf
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = HK
	if HK != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bf:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	HL = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < HL {
		goto bg
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = HM
	if HM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	HN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = HN
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	if 1073741823 < HO {
		aC = l0
		bl = b
		goto i
	}
	Z8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z8))) = HO + 1
	aC = l0
	bl = b
	goto i
n:
	HH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < HH {
		I = l0
		J = bd
		K = be
		G = b
		L = bf
		N = bg
		O = bh
		P = bi
		goto e
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = HI
	if HI != 0 {
		I = l0
		J = bd
		K = be
		G = b
		L = bf
		N = bg
		O = bh
		P = bi
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	I = l0
	J = bd
	K = be
	G = b
	L = bf
	N = bg
	O = bh
	P = bi
	goto e
ab:
	if g4 == 0 {
		I = l0
		J = gY
		K = gZ
		G = b
		L = g0
		N = g1
		O = g2
		P = g3
		goto e
	}
	bd = gY
	be = gZ
	bf = g0
	bg = g1
	bh = g2
	bi = g3
	bj = g4
	goto n
j:
	HF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < HF {
		goto bh
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = HG
	if HG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bh:
	gY = l1
	gZ = a7
	g0 = bc
	g1 = a8
	g2 = bb
	g3 = a9
	g4 = ba
	goto ab
ac:
	HE = 0
	a7 = nf
	a8 = HE
	a9 = ng
	ba = nh
	am = ni
	bb = nj
	bc = HE
	goto j
bi:
	HD = 0
	nf = HD
	ng = HD
	nh = HA
	ni = HB
	nj = HC
	goto ac
ad:
	gY = m9
	gZ = na
	g0 = nb
	g1 = 0
	g2 = nc
	g3 = nd
	g4 = ne
	goto ab
r:
	Hz = 0
	m9 = eB
	na = Hz
	nb = Hz
	nc = eC
	nd = eD
	ne = eE
	goto ad
G:
	Z2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Z3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn7985(m, bn, Z2, Z3, Z4)
	a = m.M
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn7806(m, Z5)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cA
	Z6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn7806(m, Z6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cA
	Z7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7806(m, Z7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cA
	eB = bn
	eC = gW
	eD = bm
	eE = gX
	goto r
bj:
	d = l1
	e = Hy
	f = 264
	goto a
bk:
	Hx = 0
	I = Hr
	J = Hs
	K = Ht
	G = Hu
	L = Hx
	N = Hv
	O = Hw
	P = Hx
	goto e
g:
	Hr = l0
	Hs = aj
	Ht = ak
	Hu = b
	Hv = 0
	Hw = al
	goto bk
d:
	n = l0
	o = t
	p = b
	q = u
	r = 0
	s = v
	goto c
ae:
	d = l1
	e = 0
	f = m8
	goto a
af:
	Hq = 0
	I = l0
	J = l1
	K = m5
	G = b
	L = Hq
	N = Hq
	O = m6
	P = m7
	goto e
bl:
	d = l1
	e = Hp
	f = 279
	goto a
bm:
	h = l0
	i = l1
	j = 0
	g = b
	k = 283
	goto b
bn:
	d = l1
	e = 0
	f = 286
	goto a
s:
	Ho = 0
	bd = l1
	be = Ho
	bf = ex
	bg = ey
	bh = ez
	bi = Ho
	bj = eA
	goto n
l:
	ex = 0
	ey = bX
	ez = bY
	eA = bZ
	goto s
bo:
	d = l1
	e = Hn
	f = 288
	goto a
bp:
	d = l1
	e = Hm
	f = 293
	goto a
bq:
	Hl = 0
	bd = l1
	be = Hl
	bf = Hh
	bg = Hl
	bh = Hi
	bi = Hj
	bj = Hk
	goto n
H:
	Hg = 0
	n = l0
	o = gU
	p = b
	q = Hg
	r = Hg
	s = gV
	goto c
t:
	m4 = 0
	if cx != 0 {
		a7 = cv
		a8 = m4
		a9 = m4
		ba = cw
		am = cx
		bb = cy
		bc = cz
		goto j
	}
	gY = l1
	gZ = cv
	g0 = cz
	g1 = 0
	g2 = cy
	g3 = m4
	g4 = cw
	goto ab
o:
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a6
	Y4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, Y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a6
	Y5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, Y5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn7806(m, a6)
	a = m.M
	Y6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, Y6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	Fn7806(m, a6)
	a = m.M
	Fn7806(m, a6)
	a = m.M
	Fn7991(m, bT, b+252, b+220, b+216)
	a = m.M
	Fn7977(m, bT, b+248, b+260, b+256)
	a = m.M
	Y7 = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[7])))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Y8 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	Gp = *(*int32)(unsafe.Add(a, uint32(Y8)+76))
	if Gp == a6 {
		goto fX
	}
	Y9 = m.G5
	Za = m.T0[Gp].(func(*base.Module, int32, int32, int32) int32)(m, mE, Go, Y9)
	a = m.M
	Gq = Za
fY:
	Gr = 0
	if Gr <= Gq {
		goto fZ
	}
	Hf = 464
f0:
	ah = 0
	ai = Hf
h:
	ZW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ZY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn7985(m, bT, ZW, ZX, ZY)
	a = m.M
	ZZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn7806(m, ZZ)
	a = m.M
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cu
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7806(m, Z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cu
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn7806(m, Z1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cu
	Hr = l0
	Hs = bT
	Ht = ah
	Hu = b
	Hv = Gr
	Hw = ai
	goto bk
ag:
	X9 = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[7])))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Ya = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(Ya)+76))
	if Ff == 0 {
		goto f1
	}
	Yb = m.G5
	Yc = m.T0[Ff].(func(*base.Module, int32, int32, int32) int32)(m, mc, Fe, Yb)
	a = m.M
	Fg = Yc
f2:
	md = 0
	if md <= Fg {
		goto f3
	}
	n = l0
	o = A
	p = b
	q = md
	r = 0
	s = 464
	goto c
f4:
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, X3)
	a = m.M
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mb
	X4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, X4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mb
	X5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, X5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mb
	X6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	X7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	X8 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7985(m, Z, X6, X7, X8)
	a = m.M
	A = Z
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bR
	E9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < E9 {
		goto br
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Fa
	if Fa != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
br:
	Fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Fb
	if bR == Fb {
		goto o
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Fc {
		goto bs
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Fd
	if Fd != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	A = l1
	goto ag
f5:
	XX = m.G1
	XY = m.Env.Py_EnterRecursiveCall(m, XX+14230)
	a = m.M
	if XY != 0 {
		goto bt
	}
	E8 = m.T0[EZ].(func(*base.Module, int32, int32, int32) int32)(m, bQ, EY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E8 != 0 {
		bR = E8
		goto ah
	}
	XZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if XZ != 0 {
		goto bt
	}
	X0 = m.G1
	X1 = m.G24
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)))
	m.Env.PyErr_SetString(m, X2, X0+53462)
	a = m.M
bt:
	bR = 0
	goto ah
k:
	XF = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, XF)
	a = m.M
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = en
	XG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, XG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = en
	Fn7806(m, en)
	a = m.M
	XH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, XH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = en
	E0 = m.G1
	Fn7830(m, E0+94318, a5, E0+2662)
	a = m.M
	Fn7977(m, Z, b+272, b+276, b+240)
	a = m.M
	XI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = XI
	XJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = XJ
	XK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = XK
	eo = m.Env.PyTuple_FromArray(m, b+176, int32(3))
	a = m.M
	if eo == en {
		goto ai
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ag = Fn7867(m, gy, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ag
	E1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < E1 {
		goto bu
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = E2
	if E2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	E3 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < E3 {
		goto bv
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = E4
	if E4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bv:
	if ag == 0 {
		goto ai
	}
	XL = m.G26
	if ag == XL {
		goto bw
	}
	XM = m.G14
	if ag == XM {
		goto bw
	}
	XN = m.G5
	if ag != XN {
		goto f6
	}
bw:
	XO = m.G26
	l9 = base.B2i32(ag == XO)
f7:
	E5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E5 {
		goto bx
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = E6
	if E6 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bx:
	E7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E7
	if l9 < E7 {
		goto ai
	}
	if l9 != 0 {
		goto f4
	}
	XQ = m.Env.PyThreadState_Get(m)
	a = m.M
	XR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	XS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	XT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7860(m, XQ, XR, XS, XT)
	a = m.M
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ma
ai:
	XU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	XV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	XW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7985(m, Z, XU, XV, XW)
	a = m.M
	goto o
by:
	if ej == 0 {
		goto aj
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Ec {
		goto aj
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Ed
	if Ed != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aj:
	Ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Ee
	gm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if gm == Ee {
		goto ak
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ef {
		goto ak
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Eg
	if Eg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
ak:
	Eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Eh
	gn = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if gn == Eh {
		goto al
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Ei {
		goto al
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Ej
	if Ej != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	W7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if W7 != 0 {
		goto bz
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W8 = m.G26
	if ek == W8 {
		goto bA
	}
	W9 = m.G14
	if ek == W9 {
		goto bA
	}
	Xa = m.G5
	if ek != Xa {
		goto f8
	}
bA:
	Xb = m.G26
	El = base.B2i32(ek == Xb)
f9:
	if El == 0 {
		goto ga
	}
	Xc = m.G5
	Em = *(*int32)(unsafe.Add(a, uint32(Xc)))
	if 1073741823 < Em {
		goto gb
	}
	Xd = m.G5
	*(*int32)(unsafe.Add(a, uint32(Xd))) = Em + 1
gb:
	En = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = En
	EJ = En
gc:
	XB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	EK = Fn8002(m, XB, EJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = EK
	if EK != 0 {
		goto gd
	}
	Z = l1
	a5 = 456
	goto k
u:
	VL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, VL)
	a = m.M
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d9
	VM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, VM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d9
	Fn7806(m, d9)
	a = m.M
	VN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, VN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d9
	Fn7806(m, d8)
	a = m.M
	VO = m.G64
	VP = *(*int32)(unsafe.Add(a, uint32(VO)))
	VQ = Fn7984(m, l1, VP)
	a = m.M
	if VQ == d9 {
		DI = l1
		DJ = cq
		goto ge
	}
	CV = m.G1
	Fn7830(m, CV+94318, cq, CV+2662)
	a = m.M
	Fn7977(m, l1, b+240, b+276, b+272)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+276))
	CW = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < CW {
		CX = ly
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ly))) = CW + 1
	VR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	CX = VR
gf:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = CX
	CY = 447
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[8])))
	a2 = Fn7822(m, VT)
	a = m.M
	if a2 == 0 {
		lG = CY
		goto am
	}
	VU = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	VV = m.G32
	if VU == VV {
		goto gg
	}
	cr = a2
	C3 = b + 180
	C4 = -2147483648
	gb = 0
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gb
	VW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = VW
	VX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = VX
	VY = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[9])))
	if bN == 0 {
		Db = cr
		Dc = gb
		goto gi
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < C5 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = C5 + 1
gj:
	gc = m.Env.PyObject_Vectorcall(m, cr, C3, C4, bN)
	a = m.M
	Fn7806(m, gb)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < C6 {
		goto bB
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = C7
	if C7 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bB:
	C8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < C8 {
		goto bC
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = C9
	if C9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bC:
	if gc != 0 {
		goto gk
	}
	Da = 0
	Db = Da
	Dc = Da
gi:
	lJ = CY
	lK = Db
	lL = Dc
	lM = 0
bD:
	ec = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	Fn7806(m, bO)
	a = m.M
	Fn7806(m, lL)
	a = m.M
	Fn7806(m, lK)
	a = m.M
	Fn7806(m, lM)
	a = m.M
	Fn7991(m, ec, b+220, b+216, b+212)
	a = m.M
	Fn7977(m, ec, b+232, b+228, b+224)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	DG = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < DG {
		goto bE
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = DH
	if DH != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
bE:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gf
	Wi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Wj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn7985(m, ec, Wi, Wj, Wk)
	a = m.M
	Wl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn7860(m, ec, Wl, Wm, Wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gf
	DI = ec
	DJ = lJ
ge:
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn7985(m, DI, Wo, Wp, Wq)
	a = m.M
	bP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ed
	Wr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ed
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, Ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ed
	Fn7806(m, ed)
	a = m.M
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, Wt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ed
	Fn7991(m, bP, b+212, b+216, b+220)
	a = m.M
	Fn7977(m, bP, b+236, b+268, b+264)
	a = m.M
	Wu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Wu != 0 {
		goto bF
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Wv = m.G26
	if ee == Wv {
		goto bG
	}
	Ww = m.G14
	if ee == Ww {
		goto bG
	}
	Wx = m.G5
	if ee != Wx {
		goto gl
	}
bG:
	Wy = m.G26
	DL = base.B2i32(ee == Wy)
gm:
	if DL == 0 {
		goto gn
	}
	Wz = m.G5
	DM = *(*int32)(unsafe.Add(a, uint32(Wz)))
	if 1073741823 < DM {
		goto gp
	}
	WA = m.G5
	*(*int32)(unsafe.Add(a, uint32(WA))) = DM + 1
gp:
	DN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = DN
	D3 = DN
gq:
	WQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D4 = Fn8002(m, WQ, D3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D4
	if D4 != 0 {
		goto gr
	}
	eh = 456
I:
	W1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	W2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn7985(m, bP, W1, W2, W3)
	a = m.M
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn7806(m, W4)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ei
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn7806(m, W5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ei
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn7806(m, W6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ei
	Z = bP
	a5 = eh
	goto k
an:
	Ob = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[10])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Oc = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(Oc)+72))
	if tr == 0 {
		goto gs
	}
	Od = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, i5, tq)
	a = m.M
	ac = Od
gt:
	if ac != 0 {
		goto gu
	}
	d = l1
	e = 0
	f = 291
	goto a
J:
	to = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < tp {
		aC = l0
		bl = b
		goto i
	}
	Oa = m.G5
	*(*int32)(unsafe.Add(a, uint32(Oa))) = tp + 1
	aC = l0
	bl = b
	goto i
gv:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	tm = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < tm {
		goto J
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = tn
	if tn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
	goto J
gw:
	Fn7853(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	eF = b
	goto D
bH:
	d = l1
	e = 0
	f = 289
	goto a
bI:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if pJ == 0 {
		goto gx
	}
	if 1073741823 < eS {
		goto bJ
	}
	pK = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pK
	if pK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Kn = m.G26
	if cQ == Kn {
		goto bK
	}
	Ko = m.G14
	if cQ == Ko {
		goto bK
	}
	Kp = m.G5
	if cQ != Kp {
		goto gy
	}
bK:
	Kq = m.G26
	pN = base.B2i32(cQ == Kq)
gz:
	Kr = m.G26
	Ks = m.G14
	if pN != 0 {
		goto gA
	}
	cR = Kr
gB:
	pO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pO {
		ca = cR
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = pO + 1
	ca = cR
v:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	Kt = m.G5
	pR = *(*int32)(unsafe.Add(a, uint32(Kt)))
	if 1073741823 < pR {
		goto gC
	}
	Ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ku))) = pR + 1
gC:
	Kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Kv
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pS = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	Kw = m.G9
	Kx = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[11])))
	if pS == Kw {
		goto gD
	}
	Ky = m.G10
	if pS != Ky {
		goto gE
	}
gD:
	Kz = Fn7973(m, h4, pT)
	a = m.M
	T = Kz
gF:
	cb = 0
	h5 = 266
	if T == cb {
		d = l1
		e = cb
		f = h5
		goto a
	}
	KB = m.G26
	if T == KB {
		goto bL
	}
	KC = m.G14
	if T == KC {
		goto bL
	}
	KD = m.G5
	if T != KD {
		goto gG
	}
bL:
	KE = m.G26
	pW = base.B2i32(T == KE)
gH:
	pX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pX {
		goto bM
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = pY
	if pY != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bM:
	if pW == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	KF = m.G26
	if cS == KF {
		goto bN
	}
	KG = m.G14
	if cS == KG {
		goto bN
	}
	KH = m.G5
	if cS != KH {
		goto gI
	}
bN:
	KI = m.G26
	p1 = base.B2i32(cS == KI)
gJ:
	if p1 != 0 {
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p2 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	KJ = m.G9
	KK = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[12])))
	if p2 == KJ {
		goto gK
	}
	KL = m.G10
	if p2 != KL {
		goto gL
	}
gK:
	KM = Fn7973(m, h6, p3)
	a = m.M
	eT = KM
gM:
	if eT != 0 {
		goto gN
	}
	d = l1
	e = cb
	f = 267
	goto a
gO:
	Fn7853(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	eF = b
	goto D
bO:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pF = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	Ke = m.G9
	Kf = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[13])))
	if pF == Ke {
		goto gP
	}
	Kg = m.G10
	if pF != Kg {
		goto gQ
	}
gP:
	Kh = Fn7973(m, h3, pG)
	a = m.M
	aI = Kh
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aI
	if aI != 0 {
		goto gS
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 264
	goto b
ao:
	bm = 0
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bm
	Fn7806(m, bm)
	a = m.M
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, JQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bm
	Fn7806(m, bm)
	a = m.M
	JR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, JR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bm
	Fn7991(m, bn, b+256, b+252, b+248)
	a = m.M
	Fn7977(m, bn, b+268, b+264, b+260)
	a = m.M
	ph = 261
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[14])))
	aH = Fn7822(m, JT)
	a = m.M
	if aH == bm {
		goto gT
	}
	JU = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[15])))
	JV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(JV)+72))
	if pj == 0 {
		goto gU
	}
	JW = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, aH, pi)
	a = m.M
	au = JW
gV:
	if au == 0 {
		gW = ph
		gX = aH
		goto G
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pk {
		goto bP
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pl
	if pl != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bP:
	JY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	JZ = m.G32
	if JY == JZ {
		goto gW
	}
	hZ = 0
	cO = au
	pq = -2147483647
	pr = b + 180
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hZ
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J0
	J1 = Fn7829(m, cO, pr, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = J1
	Fn7806(m, hZ)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ps {
		goto bQ
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pt
	if pt != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bQ:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if eP != 0 {
		goto gY
	}
gT:
	gW = ph
	gX = 0
	goto G
bR:
	oO = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[16])))
	hO = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[14])))
	Js = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, Jr, hO, Js)
	a = m.M
	if cM == 0 {
		goto gZ
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oP {
		as = cM
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = oP + 1
	as = cM
bS:
	Jw = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[15])))
	Jx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oT = *(*int32)(unsafe.Add(a, uint32(Jx)+72))
	if oT == 0 {
		goto g0
	}
	Jy = m.T0[oT].(func(*base.Module, int32, int32) int32)(m, as, oS)
	a = m.M
	hP = Jy
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hP
	if hP != 0 {
		goto g2
	}
	HP = 0
	HQ = 261
	HR = as
	goto bd
bT:
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		goto bU
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bU:
	if nM == 0 {
		goto bO
	}
	IM = m.G1
	nP = 0
	IN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	IO = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[17])))
	IP = m.G5
	IQ = m.Env.PyObject_SetItem(m, IN, IO, IP)
	a = m.M
	if nP <= IQ {
		goto g3
	}
	d = l1
	e = nP
	f = 253
	goto a
fV:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+172))
	IG = *(*int32)(unsafe.Add(a, uint32(c)+168))
	nn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nn
	IH = *(*int32)(unsafe.Add(a, uint32(c)+180))
	II = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nn
	IJ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	IK = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = nn
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = IG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = II
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = IH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = IK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = IJ
	IL = *(*int32)(unsafe.Add(a, uint32(c)+192))
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = nL
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = IL
	if l2 != 0 {
		ej = nK
		goto by
	}
	cq = 441
	d8 = nL
	goto u
fU:
	if l2 == 0 {
		goto bH
	}
	goto J
fT:
	if l2 != 0 {
		goto bR
	}
	goto ao
fS:
	If = m.G5
	if l2 == If {
		goto g4
	}
	ho = 0
	no = 241
	if l2 == ho {
		d = l1
		e = ho
		f = no
		goto a
	}
	Ig = m.G1
	Ih = m.G16
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	m.Env.PyErr_SetString(m, Ii, Ig+68759)
	a = m.M
	d = l1
	e = ho
	f = no
	goto a
g4:
	Ij = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[18])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Ik = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if nq == 0 {
		goto g5
	}
	Il = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, hp, np)
	a = m.M
	b3 = Il
g6:
	nr = 0
	if b3 != 0 {
		goto g7
	}
	d = l1
	e = nr
	f = 250
	goto a
g5:
	Im = m.Env.PyObject_GetAttr(m, hp, np)
	a = m.M
	b3 = Im
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	ns = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	In = m.G9
	Io = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[19])))
	if ns == In {
		goto g8
	}
	Ip = m.G10
	if ns != Ip {
		goto g9
	}
g8:
	Iq = Fn7973(m, b3, nt)
	a = m.M
	b4 = Iq
ha:
	if b4 != 0 {
		goto hb
	}
	d = l1
	e = nr
	f = 251
	goto a
g9:
	Ir = m.Env.PyObject_GetItem(m, b3, nt)
	a = m.M
	b4 = Ir
	goto ha
hb:
	nu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nu {
		goto bV
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nv
	if nv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bV:
	Is = m.G5
	if b4 == Is {
		goto bO
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nw = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	It = m.G9
	Iu = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[19])))
	if nw == It {
		goto hc
	}
	Iv = m.G10
	if nw != Iv {
		goto hd
	}
hc:
	Iw = Fn7973(m, hq, nx)
	a = m.M
	b5 = Iw
he:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b5
	ny = 251
	if b5 != 0 {
		goto hf
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = ny
	goto b
hd:
	Ix = m.Env.PyObject_GetItem(m, hq, nx)
	a = m.M
	b5 = Ix
	goto he
hf:
	Iy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	Iz = m.G32
	if Iy == Iz {
		goto hg
	}
	eG = b + 180
	aD = 0
	eH = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aD
	IA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aa = Fn7829(m, IB, eG, eH)
	a = m.M
	if aD == 0 {
		goto aq
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nD {
		goto aq
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nE
	if nE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aq:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	nF = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < nF {
		goto bW
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = nG
	if nG != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
bW:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hw
	if aa == hw {
		h = l0
		i = l1
		j = hw
		g = b
		k = ny
		goto b
	}
	IC = m.G26
	if aa == IC {
		goto bX
	}
	ID = m.G14
	if aa == ID {
		goto bX
	}
	IE = m.G5
	if aa != IE {
		goto hh
	}
bX:
	IF = m.G26
	nM = base.B2i32(aa == IF)
	goto bT
hg:
	hr = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	nz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nz {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = nz + 1
hi:
	nA = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < nA {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = nA + 1
hj:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hr
	ht = 2
	hu = b + 176
	nB = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < nB {
		eG = hu
		aD = cD
		eH = ht
		goto ap
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = nC
	if nC != 0 {
		eG = hu
		aD = cD
		eH = ht
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	eG = hu
	aD = cD
	eH = ht
	goto ap
hh:
	nH = 0
	nI = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if nH <= nI {
		nM = nI
		goto bT
	}
	nJ = 0
	cv = nJ
	cw = nH
	cx = aa
	cy = 251
	cz = nJ
	goto t
g3:
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nQ
	nR = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[16])))
	hx = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[14])))
	IS = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, IR, hx, IS)
	a = m.M
	if cE == nQ {
		goto hk
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nS {
		aq = cE
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nS + 1
	aq = cE
bY:
	IW = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[20])))
	IX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(IX)+72))
	if nW == 0 {
		goto hl
	}
	IY = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, aq, nV)
	a = m.M
	F = IY
hm:
	if F != 0 {
		goto hn
	}
	bX = 0
	bY = 255
	bZ = aq
	goto l
hk:
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT == 0 {
		goto ho
	}
	IT = m.G20
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	IV = m.Env.PyErr_GivenExceptionMatches(m, nT, IU)
	a = m.M
	if IV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ho:
	nU = Fn7833(m, hx)
	a = m.M
	if nU == 0 {
		goto Z
	}
	aq = nU
	goto bY
hl:
	IZ = m.Env.PyObject_GetAttr(m, aq, nV)
	a = m.M
	F = IZ
	goto hm
hn:
	nX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nX {
		goto bZ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nY
	if nY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bZ:
	nZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[16])))
	hy = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[14])))
	I1 = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, I0, hy, I1)
	a = m.M
	if cF == 0 {
		goto hp
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n0 {
		ar = cF
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n0 + 1
	ar = cF
b0:
	I5 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[21])))
	I6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(I6)+72))
	if n4 == 0 {
		goto hq
	}
	I7 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, ar, n3)
	a = m.M
	hz = I7
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hz
	eI = 256
	if hz == 0 {
		an = ar
		ao = eI
		ap = F
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n5 {
		goto b1
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = n6
	if n6 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b1:
	n7 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[16])))
	hA = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[22])))
	Ja = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, I9, hA, Ja)
	a = m.M
	if cG == 0 {
		goto hs
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n8 {
		b6 = cG
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = n8 + 1
	b6 = cG
b2:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Je = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Jf = m.G32
	if Je == Jf {
		goto ht
	}
	aE = 0
	eJ = -2147483646
	eK = b + 180
ar:
	Jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Jg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aE
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cI = Fn7829(m, Jh, eK, eJ)
	a = m.M
	if aE == 0 {
		goto as
	}
	of = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < of {
		goto as
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = og
	if og != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	oh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < oh {
		goto b3
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = oi
	if oi != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b3:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+272))
	oj = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < oj {
		goto b4
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ok
	if ok != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
b4:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hH
	if cI == hH {
		an = hH
		ao = eI
		ap = F
		goto f
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Jj = m.G32
	if Ji == Jj {
		goto hu
	}
	op = -2147483647
	oq = b + 180
	cJ = F
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Jk
	or = Fn7829(m, cJ, oq, op)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if eL == 0 {
		goto at
	}
	os = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < os {
		goto at
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = ot
	if ot != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ou = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ou {
		goto b5
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ov
	if ov != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b5:
	ow = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ow {
		goto b6
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ox
	if ox != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b6:
	if or == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = or
	hK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < oy {
		aF = hK
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = oy + 1
	Jl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = Jl
hw:
	Jm = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Jn = m.G32
	if Jm == Jn {
		goto hx
	}
	b7 = 0
	cK = aF
	oD = b + 176 | 4
	oE = -2147483645
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	Jo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Jq
	cL = Fn7829(m, cK, oD, oE)
	a = m.M
	if b7 == 0 {
		goto au
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < oF {
		goto au
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = oG
	if oG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
au:
	oH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oH {
		goto b7
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = oI
	if oI != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
b7:
	if cL == 0 {
		goto ao
	}
	oJ = Fn7989(m, l0, cL, b+280)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oK {
		goto b8
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = oL
	if oL != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
b8:
	if oJ == 1 {
		goto gO
	}
	if oJ != 0 {
		goto ao
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+280))
	oM = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < oM {
		goto b9
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = oN
	if oN != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	goto bR
hp:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto hz
	}
	I2 = m.G20
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	I4 = m.Env.PyErr_GivenExceptionMatches(m, n1, I3)
	a = m.M
	if I4 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hz:
	n2 = Fn7833(m, hy)
	a = m.M
	if n2 == 0 {
		goto bb
	}
	ar = n2
	goto b0
hq:
	I8 = m.Env.PyObject_GetAttr(m, ar, n3)
	a = m.M
	hz = I8
	goto hr
hs:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto hA
	}
	Jb = m.G20
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	Jd = m.Env.PyErr_GivenExceptionMatches(m, n9, Jc)
	a = m.M
	if Jd == 0 {
		nl = eI
		nm = F
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hA:
	oa = Fn7833(m, hA)
	a = m.M
	if oa == 0 {
		nl = eI
		nm = F
		goto aa
	}
	b6 = oa
	goto b2
ht:
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ob {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ob + 1
hB:
	oc = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oc {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = oc + 1
hC:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hC
	hE = 3
	hF = b + 176
	od = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < od {
		aE = cH
		eJ = hE
		eK = hF
		goto ar
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = oe
	if oe != 0 {
		aE = cH
		eJ = hE
		eK = hF
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
	aE = cH
	eJ = hE
	eK = hF
	goto ar
hu:
	hI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ol = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < ol {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = ol + 1
hD:
	om = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < om {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = om + 1
hE:
	on = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < on {
		goto ca
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oo
	if oo != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ca:
	op = 2
	oq = b + 176
	cJ = hJ
	goto hv
hx:
	hL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < oz {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = oz + 1
hF:
	oA = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < oA {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = oA + 1
hG:
	oB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oB {
		goto cb
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oC
	if oC != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cb:
	b7 = hM
	cK = hL
	oD = b + 176
	oE = 4
	goto hy
gZ:
	oQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oQ == 0 {
		goto hH
	}
	Jt = m.G20
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	Jv = m.Env.PyErr_GivenExceptionMatches(m, oQ, Ju)
	a = m.M
	if Jv == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hH:
	oR = Fn7833(m, hO)
	a = m.M
	if oR == 0 {
		goto bc
	}
	as = oR
	goto bS
g0:
	Jz = m.Env.PyObject_GetAttr(m, as, oS)
	a = m.M
	hP = Jz
	goto g1
g2:
	oU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oU {
		goto cc
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oV
	if oV != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cc:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	JA = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	JB = m.G32
	if JA == JB {
		goto hI
	}
	eM = b + 180
	aG = 0
	eN = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	JC = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = JC
	JD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eO = Fn7829(m, JD, eM, eN)
	a = m.M
	if aG == 0 {
		goto aw
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < o0 {
		goto aw
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = o1
	if o1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	o2 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < o2 {
		goto cd
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = o3
	if o3 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
cd:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = o4
	if eO != 0 {
		goto hJ
	}
	h = l0
	i = l1
	j = o4
	g = b
	k = 261
	goto b
hI:
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oW {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = oW + 1
hK:
	oX = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < oX {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = oX + 1
hL:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hR
	hT = 2
	hU = b + 176
	oY = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oY {
		eM = hU
		aG = cN
		eN = hT
		goto av
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = oZ
	if oZ != 0 {
		eM = hU
		aG = cN
		eN = hT
		goto av
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
	eM = hU
	aG = cN
	eN = hT
	goto av
hJ:
	o5 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < o5 {
		goto ce
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = o6
	if o6 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ce:
	JE = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[23])))
	hW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	JF = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(JF)+72))
	if o8 == 0 {
		goto hM
	}
	JG = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, hW, o7)
	a = m.M
	at = JG
hN:
	if at != 0 {
		goto hO
	}
	d = l1
	e = 0
	f = 262
	goto a
hM:
	JH = m.Env.PyObject_GetAttr(m, hW, o7)
	a = m.M
	at = JH
	goto hN
hO:
	JI = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[24])))
	JJ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(JJ)+64))
	if pa == 0 {
		goto hP
	}
	JK = m.G1
	JL = m.Env.Py_EnterRecursiveCall(m, JK+14230)
	a = m.M
	if JL != 0 {
		goto ax
	}
	pb = 0
	pc = m.T0[pa].(func(*base.Module, int32, int32, int32) int32)(m, at, o9, pb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pc == pb {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pc
	goto be
cf:
	HA = pg
	HB = at
	HC = 262
	goto bi
hP:
	pe = 0
	pf = m.Env.PyObject_Call(m, at, o9, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pf
	if pf != 0 {
		goto be
	}
	pg = pe
	goto cf
ax:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pd
	pg = pd
	goto cf
hQ:
	JM = m.Env.PyErr_Occurred(m)
	a = m.M
	if JM != 0 {
		goto ax
	}
	JN = m.G1
	JO = m.G24
	JP = *(*int32)(unsafe.Add(a, uint32(JO)))
	m.Env.PyErr_SetString(m, JP, JN+53462)
	a = m.M
	goto ax
gY:
	pu = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < pu {
		goto cg
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = pv
	if pv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cg:
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pw
	J2 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[23])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	J3 = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	py = *(*int32)(unsafe.Add(a, uint32(J3)+72))
	if py == pw {
		goto hR
	}
	J4 = m.T0[py].(func(*base.Module, int32, int32) int32)(m, h0, px)
	a = m.M
	eQ = J4
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eQ
	pz = 262
	h1 = 0
	if eQ == h1 {
		gW = pz
		gX = h1
		goto G
	}
	J6 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[24])))
	eR = Fn7867(m, eQ, J7)
	a = m.M
	if eR == 0 {
		gW = pz
		gX = h1
		goto G
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	pA = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < pA {
		goto ch
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = pB
	if pB != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
ch:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < pD {
		goto ci
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = pE
	if pE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ci:
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn7985(m, bn, J8, J9, Ka)
	a = m.M
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7860(m, bn, Kb, Kc, Kd)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b8
	d = bn
	e = pC
	f = 259
	goto a
gU:
	JX = m.Env.PyObject_GetAttr(m, aH, pi)
	a = m.M
	au = JX
	goto gV
gW:
	hX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pm {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = pm + 1
hT:
	pn = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pn {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = pn + 1
hU:
	po = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < po {
		goto cj
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = pp
	if pp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cj:
	hZ = hY
	cO = hX
	pq = 2
	pr = b + 176
	goto gX
hR:
	J5 = m.Env.PyObject_GetAttr(m, h0, px)
	a = m.M
	eQ = J5
	goto hS
gQ:
	Ki = m.Env.PyObject_GetItem(m, h3, pG)
	a = m.M
	aI = Ki
	goto gR
gS:
	Kj = m.G26
	if aI == Kj {
		goto ck
	}
	Kk = m.G14
	if aI == Kk {
		goto ck
	}
	Kl = m.G5
	if aI != Kl {
		goto hV
	}
ck:
	Km = m.G26
	pJ = base.B2i32(aI == Km)
	goto bI
hV:
	pH = 0
	pI = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if pH <= pI {
		pJ = pI
		goto bI
	}
	Hy = pH
	goto bj
gx:
	if 1073741823 < eS {
		ca = cP
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eS + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	pP = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < pP {
		ca = b9
		goto v
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = pQ
	if pQ != 0 {
		ca = b9
		goto v
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	ca = b9
	goto v
gy:
	pL = 0
	pM = m.Env.PyObject_IsTrue(m, cQ)
	a = m.M
	if pM < pL {
		Hy = pL
		goto bj
	}
	pN = pM
	goto gz
gA:
	cR = Ks
	goto gB
gE:
	KA = m.Env.PyObject_GetItem(m, h4, pT)
	a = m.M
	T = KA
	goto gF
gG:
	pU = 0
	pV = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if pV < pU {
		an = pU
		ao = h5
		ap = T
		goto f
	}
	pW = pV
	goto gH
p:
	im = *(*int32)(unsafe.Add(a, uint32(c)+108))
	qF = *(*int32)(unsafe.Add(a, uint32(im)+4))
	Lf = m.G9
	Lg = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[25])))
	if qF == Lf {
		goto hW
	}
	Lh = m.G10
	if qF != Lh {
		goto hX
	}
hW:
	Li = Fn7973(m, im, qG)
	a = m.M
	Q = Li
hY:
	if Q != 0 {
		goto hZ
	}
	d = l1
	e = cb
	f = 274
	goto a
gI:
	pZ = 0
	p0 = m.Env.PyObject_IsTrue(m, cS)
	a = m.M
	if p0 < pZ {
		aj = l1
		ak = pZ
		al = h5
		goto g
	}
	p1 = p0
	goto gJ
gL:
	KN = m.Env.PyObject_GetItem(m, h6, p3)
	a = m.M
	eT = KN
	goto gM
gN:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eT
	p4 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < p4 {
		p6 = eT
		goto h0
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = p5
	if p5 != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
h1:
	KO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	p6 = KO
h0:
	KP = m.G5
	if p6 != KP {
		goto w
	}
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	p7 = 269
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[26])))
	aJ = Fn7822(m, KR)
	a = m.M
	if aJ == h8 {
		t = l1
		u = h8
		v = p7
		goto d
	}
	KS = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	KT = m.G32
	if KS == KT {
		goto h2
	}
	qc = b + 180
	cT = aJ
	qd = -2147483648
h3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ib
	KU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = KU
	qe = Fn7829(m, cT, qc, qd)
	a = m.M
	KV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, KV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ib
	qf = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < qf {
		goto cl
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = qg
	if qg != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cl:
	if qe == 0 {
		aj = l1
		ak = ib
		al = p7
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = qe
	qh = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < qh {
		goto cm
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = qi
	if qi != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cm:
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[27])))
	cU = Fn7822(m, KX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cU
	qj = 270
	if cU != 0 {
		goto h4
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = qj
	goto b
w:
	qy = 272
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[28])))
	cc = Fn7822(m, La)
	a = m.M
	if cc == 0 {
		d = l1
		e = cb
		f = qy
		goto a
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	qz = m.Env.PyObject_IsInstance(m, Lb, cc)
	a = m.M
	if qz == -1 {
		g5 = cb
		g6 = qy
		g7 = cc
		goto F
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qA {
		goto cn
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = qB
	if qB != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cn:
	if qz == 0 {
		goto p
	}
	Lc = m.G5
	qC = *(*int32)(unsafe.Add(a, uint32(Lc)))
	if 1073741823 < qC {
		goto h5
	}
	Ld = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ld))) = qC + 1
h5:
	il = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Le = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Le
	qD = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < qD {
		goto p
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = qE
	if qE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	goto p
h2:
	h9 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < p8 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = p8 + 1
h6:
	p9 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < p9 {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = p9 + 1
h7:
	qa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qa {
		goto co
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qb
	if qb != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
co:
	qc = b + 176
	cT = ia
	qd = 1
	goto h3
h4:
	KY = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	KZ = m.G32
	if KY == KZ {
		goto h8
	}
	eU = b + 180
	cW = 0
	eV = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K0
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ab = Fn7829(m, K1, eU, eV)
	a = m.M
	Fn7806(m, cW)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(b)+276))
	qo = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < qo {
		goto cp
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = qp
	if qp != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
cp:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ij
	if ab == ij {
		h = l0
		i = l1
		j = ij
		g = b
		k = qj
		goto b
	}
	K2 = m.G26
	if ab == K2 {
		goto cq
	}
	K3 = m.G14
	if ab == K3 {
		goto cq
	}
	K4 = m.G5
	if ab != K4 {
		goto h9
	}
cq:
	K5 = m.G26
	qs = base.B2i32(ab == K5)
ia:
	qt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qt {
		goto cr
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qu
	if qu != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cr:
	if qs == 0 {
		goto w
	}
	K6 = m.G5
	qv = *(*int32)(unsafe.Add(a, uint32(K6)))
	if 1073741823 < qv {
		goto ib
	}
	K7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(K7))) = qv + 1
ib:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+68))
	K8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K8
	qw = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < qw {
		goto w
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = qx
	if qx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	goto w
h8:
	id = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qk {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = qk + 1
ic:
	ql = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < ql {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = ql + 1
id:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = id
	ig = 2
	ih = b + 176
	qm = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < qm {
		eU = ih
		cW = cV
		eV = ig
		goto ay
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = qn
	if qn != 0 {
		eU = ih
		cW = cV
		eV = ig
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
	eU = ih
	cW = cV
	eV = ig
	goto ay
h9:
	qq = 0
	qr = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if qq <= qr {
		qs = qr
		goto ia
	}
	an = qq
	ao = 270
	ap = ab
	goto f
hX:
	Lj = m.Env.PyObject_GetItem(m, im, qG)
	a = m.M
	Q = Lj
	goto hY
hZ:
	Lk = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[29])))
	Ll = m.G5
	if cX != Ll {
		goto ie
	}
	Lm = m.G5
	Ln = m.G26
	if Q != Lm {
		goto K
	}
	eW = Ln
az:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eW
ig:
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qJ {
		goto cs
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qK
	if qK != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cs:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Lw
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qL = *(*int32)(unsafe.Add(a, uint32(io)+4))
	Lx = m.G9
	Ly = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[30])))
	if qL == Lx {
		goto ih
	}
	Lz = m.G10
	if qL != Lz {
		goto ii
	}
ih:
	LA = Fn7973(m, io, qM)
	a = m.M
	B = LA
ij:
	eX = 275
	if B == 0 {
		m8 = eX
		goto ae
	}
	LC = m.G26
	if B == LC {
		goto ct
	}
	LD = m.G14
	if B == LD {
		goto ct
	}
	LE = m.G5
	if B != LE {
		goto ik
	}
ct:
	LF = m.G26
	qP = base.B2i32(B == LF)
il:
	eY = *(*int32)(unsafe.Add(a, uint32(B)))
	if qP == 0 {
		goto im
	}
	if 1073741823 < eY {
		goto cu
	}
	qQ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qQ
	if qQ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cu:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	LG = m.G26
	if cY == LG {
		goto cv
	}
	LH = m.G14
	if cY == LH {
		goto cv
	}
	LI = m.G5
	if cY != LI {
		goto in
	}
cv:
	LJ = m.G26
	qV = base.B2i32(cY == LJ)
io:
	if qV == 0 {
		goto ip
	}
	LK = m.G14
	qW = *(*int32)(unsafe.Add(a, uint32(LK)))
	if 1073741823 < qW {
		goto iq
	}
	LL = m.G14
	*(*int32)(unsafe.Add(a, uint32(LL))) = qW + 1
iq:
	LM = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = LM
L:
	LT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = LT
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	LU = m.G26
	if c0 == LU {
		goto cw
	}
	LV = m.G14
	if c0 == LV {
		goto cw
	}
	LW = m.G5
	if c0 != LW {
		goto ir
	}
cw:
	LX = m.G26
	q3 = base.B2i32(c0 == LX)
is:
	if q3 == 0 {
		goto cx
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q4 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	LY = m.G9
	LZ = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[31])))
	if q4 == LY {
		goto it
	}
	L0 = m.G10
	if q4 != L0 {
		goto iu
	}
it:
	Ma = Fn7973(m, ip, q5)
	a = m.M
	C = Ma
iv:
	iq = 0
	ir = 277
	if C == iq {
		t = l1
		u = iq
		v = ir
		goto d
	}
	Mc = m.G26
	if C == Mc {
		goto cy
	}
	Md = m.G14
	if C == Md {
		goto cy
	}
	Me = m.G5
	if C != Me {
		goto iw
	}
cy:
	Mf = m.G26
	q8 = base.B2i32(C == Mf)
ix:
	e0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if q8 != 0 {
		goto iy
	}
	if 1073741823 < e0 {
		goto cz
	}
	q9 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = q9
	if q9 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cz:
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[32])))
	aK = Fn7822(m, Mh)
	a = m.M
	if aK == 0 {
		t = l1
		u = iq
		v = ir
		goto d
	}
	Mi = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[33])))
	Mj = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(Mj)+72))
	if rb == 0 {
		goto iz
	}
	Mk = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, aK, ra)
	a = m.M
	is = Mk
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = is
	if is != 0 {
		goto iB
	}
	bX = 0
	bY = 277
	bZ = aK
	goto l
K:
	qI = m.Env.PyObject_RichCompare(m, Q, cX, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qI
	if qI != 0 {
		goto ig
	}
	HP = 0
	HQ = 274
	HR = Q
	goto bd
ie:
	in = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	Lo = m.G25
	if in == Lo {
		goto K
	}
	Lp = m.G27
	if in != Lp {
		goto iC
	}
	Lq = m.G26
	if Q == cX {
		eW = Lq
		goto az
	}
	goto K
iC:
	Lr = m.G33
	if in != Lr {
		goto K
	}
	Ls = m.G26
	if Q == cX {
		eW = Ls
		goto az
	}
	Lt = m.G14
	Lu = m.G26
	Lv = m.Env.PyUnicode_Equal(m, Q, cX)
	a = m.M
	if Lv != 0 {
		goto iD
	}
	qH = Lt
iE:
	eW = qH
	goto az
iD:
	qH = Lu
	goto iE
ii:
	LB = m.Env.PyObject_GetItem(m, io, qM)
	a = m.M
	B = LB
	goto ij
ik:
	qN = 0
	qO = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if qO < qN {
		an = qN
		ao = eX
		ap = B
		goto f
	}
	qP = qO
	goto il
in:
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, cY)
	a = m.M
	if qU < qT {
		t = l1
		u = qT
		v = eX
		goto d
	}
	qV = qU
	goto io
im:
	if 1073741823 < eY {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eY + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	qR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qR {
		goto L
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qS
	if qS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto L
ip:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	LN = m.G26
	if cZ == LN {
		goto cA
	}
	LO = m.G14
	if cZ == LO {
		goto cA
	}
	LP = m.G5
	if cZ != LP {
		goto iG
	}
cA:
	LQ = m.G26
	qZ = base.B2i32(cZ == LQ)
iH:
	LR = m.G26
	LS = m.G14
	if qZ != 0 {
		goto iI
	}
	eZ = LR
iJ:
	q0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < q0 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = q0 + 1
iK:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eZ
	goto L
iG:
	qX = 0
	qY = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	if qY < qX {
		aj = l1
		ak = qX
		al = eX
		goto g
	}
	qZ = qY
	goto iH
iI:
	eZ = LS
	goto iJ
ir:
	q1 = 0
	q2 = m.Env.PyObject_IsTrue(m, c0)
	a = m.M
	if q1 <= q2 {
		q3 = q2
		goto is
	}
	d = l1
	e = q1
	f = 276
	goto a
cx:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	MW = m.G26
	if c8 == MW {
		goto cB
	}
	MX = m.G14
	if c8 == MX {
		goto cB
	}
	MY = m.G5
	if c8 != MY {
		goto iL
	}
cB:
	MZ = m.G26
	r3 = base.B2i32(c8 == MZ)
iM:
	if r3 == 0 {
		goto M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r4 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	M0 = m.G9
	M1 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[34])))
	if r4 == M0 {
		goto iN
	}
	M2 = m.G10
	if r4 != M2 {
		goto iO
	}
iN:
	M3 = Fn7973(m, iL, r5)
	a = m.M
	aL = M3
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aL
	if aL == 0 {
		goto bm
	}
	M5 = m.G26
	if aL == M5 {
		goto cC
	}
	M6 = m.G14
	if aL == M6 {
		goto cC
	}
	M7 = m.G5
	if aL != M7 {
		goto iQ
	}
cC:
	M8 = m.G26
	r8 = base.B2i32(aL == M8)
iR:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	e7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if r8 != 0 {
		goto iS
	}
	if 1073741823 < e7 {
		goto cD
	}
	r9 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = r9
	if r9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cD:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iM
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[30])))
	aM = Fn7822(m, Na)
	a = m.M
	if aM == iM {
		sc = iM
		goto cE
	}
	Nb = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[35])))
	Nc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(Nc)+72))
	if sb == 0 {
		goto iT
	}
	Nd = m.T0[sb].(func(*base.Module, int32, int32) int32)(m, aM, sa)
	a = m.M
	av = Nd
iU:
	if av != 0 {
		goto iV
	}
	HA = 0
	HB = aM
	HC = 283
	goto bi
iu:
	Mb = m.Env.PyObject_GetItem(m, ip, q5)
	a = m.M
	C = Mb
	goto iv
iw:
	q6 = 0
	q7 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if q7 < q6 {
		m5 = q6
		m6 = ir
		m7 = C
		goto af
	}
	q8 = q7
	goto ix
x:
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Mp
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rr = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	Mq = m.G9
	Mr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[31])))
	if rr == Mq {
		goto iW
	}
	Ms = m.G10
	if rr != Ms {
		goto iX
	}
iW:
	Mt = Fn7973(m, iz, rs)
	a = m.M
	bp = Mt
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bp
	if bp != 0 {
		goto iZ
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 279
	goto b
cF:
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
	goto x
iz:
	Ml = m.Env.PyObject_GetAttr(m, aK, ra)
	a = m.M
	is = Ml
	goto iA
iy:
	if 1073741823 < e0 {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e0 + 1
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C
	rc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rc {
		goto x
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = rd
	if rd == 0 {
		rq = C
		goto cF
	}
	goto x
iB:
	re = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < re {
		goto cG
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = rf
	if rf != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cG:
	it = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Mm = *(*int32)(unsafe.Add(a, uint32(it)+4))
	Mn = m.G32
	if Mm == Mn {
		goto i1
	}
	e1 = b + 180
	c2 = 0
	e2 = -2147483648
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c2
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bo = Fn7829(m, Mo, e1, e2)
	a = m.M
	Fn7806(m, c2)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	rk = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < rk {
		goto cH
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = rl
	if rl != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cH:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rm
	if bo != 0 {
		goto i2
	}
	d = l1
	e = rm
	f = 277
	goto a
i1:
	iu = *(*int32)(unsafe.Add(a, uint32(it)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(it)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rg {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = rg + 1
i3:
	rh = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rh {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = rh + 1
i4:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iu
	iw = 1
	ix = b + 176
	ri = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < ri {
		e1 = ix
		c2 = c1
		e2 = iw
		goto aA
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rj
	if rj != 0 {
		e1 = ix
		c2 = c1
		e2 = iw
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	e1 = ix
	c2 = c1
	e2 = iw
	goto aA
i2:
	rn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < rn {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = rn + 1
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bo
	ro = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ro {
		goto x
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = rp
	if rp != 0 {
		goto x
	}
	rq = bo
	goto cF
iX:
	Mu = m.Env.PyObject_GetItem(m, iz, rs)
	a = m.M
	bp = Mu
	goto iY
iZ:
	rt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < rt {
		goto cI
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ru
	if ru != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cI:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rv
	Mv = m.G5
	if bp != Mv {
		goto cJ
	}
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[27])))
	c3 = Fn7822(m, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c3
	if c3 == 0 {
		Hp = rv
		goto bl
	}
	My = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Mz = m.G32
	if My == Mz {
		goto i6
	}
	e3 = b + 180
	c5 = 0
	e4 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	MA = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = MA
	MB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	MC = Fn7829(m, MB, e3, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = MC
	Fn7806(m, c5)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	rA = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < rA {
		goto cK
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = rB
	if rB != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
cK:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rC
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bq != 0 {
		goto i7
	}
	b2 = l0
	cB = l1
	aB = rC
	bk = b
	cC = 279
	goto m
cL:
	rY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rY {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = rY + 1
i8:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	rZ = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < rZ {
		goto cM
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = r0
	if r0 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	goto cx
cJ:
	rJ = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[16])))
	iF = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[32])))
	MK = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	c6 = m.Env.X_PyDict_GetItem_KnownHash(m, MJ, iF, MK)
	a = m.M
	if c6 == 0 {
		goto i9
	}
	rK = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rK {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = rK + 1
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c6
	e6 = c6
jb:
	MO = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[36])))
	MP = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(MP)+72))
	if rP == 0 {
		goto jc
	}
	MQ = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, e6, rO)
	a = m.M
	iH = MQ
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iH
	rQ = 280
	if iH == 0 {
		m8 = rQ
		goto ae
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	rR = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < rR {
		goto cN
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = rS
	if rS != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
cN:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rT
	MS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	MT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	rU = m.Env.PyObject_IsInstance(m, MS, MT)
	a = m.M
	if rU == -1 {
		aj = l1
		ak = rT
		al = rQ
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	rV = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < rV {
		goto cO
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = rW
	if rW != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cO:
	MU = m.G26
	MV = m.G14
	if rU != 0 {
		goto je
	}
	rX = MU
jf:
	c7 = rX
	goto cL
i6:
	iA = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < rw {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = rw + 1
jg:
	rx = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < rx {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = rx + 1
jh:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iA
	iC = 2
	iD = b + 176
	ry = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < ry {
		e3 = iD
		c5 = c4
		e4 = iC
		goto aB
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = rz
	if rz != 0 {
		e3 = iD
		c5 = c4
		e4 = iC
		goto aB
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	e3 = iD
	c5 = c4
	e4 = iC
	goto aB
i7:
	MD = m.G26
	if bq == MD {
		goto cP
	}
	ME = m.G14
	if bq == ME {
		goto cP
	}
	MF = m.G5
	if bq != MF {
		goto ji
	}
cP:
	MG = m.G26
	rF = base.B2i32(bq != MG)
	e5 = bq
jj:
	rG = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < rG {
		goto cQ
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = rH
	if rH != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
cQ:
	rI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rI
	MI = m.G14
	if rF == rI {
		c7 = MI
		goto cL
	}
	goto cJ
ji:
	rD = 0
	rE = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if rE < rD {
		Hp = rD
		goto bl
	}
	MH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	rF = base.B2i32(rE == 0)
	e5 = MH
	goto jj
i9:
	rL = m.Env.PyErr_Occurred(m)
	a = m.M
	if rL == 0 {
		goto cR
	}
	ML = m.G20
	MM = *(*int32)(unsafe.Add(a, uint32(ML)))
	MN = m.Env.PyErr_GivenExceptionMatches(m, rL, MM)
	a = m.M
	if MN != 0 {
		goto jk
	}
	rM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rM
	rN = rM
jl:
	h = l0
	i = l1
	j = rN
	g = b
	k = 280
	goto b
cR:
	iG = Fn7833(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iG
	if iG != 0 {
		e6 = iG
		goto jb
	}
	rN = 0
	goto jl
jk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
jc:
	MR = m.Env.PyObject_GetAttr(m, e6, rO)
	a = m.M
	iH = MR
	goto jd
je:
	rX = MV
	goto jf
iL:
	r1 = 0
	r2 = m.Env.PyObject_IsTrue(m, c8)
	a = m.M
	if r1 <= r2 {
		r3 = r2
		goto iM
	}
	d = l1
	e = r1
	f = 282
	goto a
M:
	df = *(*int32)(unsafe.Add(a, uint32(c)+144))
	NR = m.G26
	if df == NR {
		goto cS
	}
	NS = m.G14
	if df == NS {
		goto cS
	}
	NT = m.G5
	if df != NT {
		goto jm
	}
cS:
	NU = m.G26
	s7 = base.B2i32(df == NU)
jn:
	if s7 != 0 {
		goto an
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	NV = m.G26
	if dg == NV {
		goto cT
	}
	NW = m.G14
	if dg == NW {
		goto cT
	}
	NX = m.G5
	if dg != NX {
		goto jo
	}
cT:
	NY = m.G26
	ta = base.B2i32(dg == NY)
jp:
	if ta != 0 {
		goto an
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N0 = m.G5
	if NZ != N0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tb = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < tb {
		dh = iX
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = tb + 1
	N1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dh = N1
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dh
	N2 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	N3 = m.G32
	if N2 == N3 {
		goto jr
	}
	fd = -2147483645
	fe = b + 176 | 4
aC:
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N4
	N5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = N6
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N7
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	di = Fn7829(m, N8, fe, fd)
	a = m.M
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, N9)
	a = m.M
	tg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tg
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	th = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < th {
		goto cU
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = ti
	if ti != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if di != 0 {
		goto js
	}
	h = l0
	i = l1
	j = tg
	g = b
	k = 289
	goto b
iO:
	M4 = m.Env.PyObject_GetItem(m, iL, r5)
	a = m.M
	aL = M4
	goto iP
y:
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Nk
	st = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = st
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = st
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	su = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Nl = m.G9
	Nm = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[34])))
	if su == Nl {
		goto jt
	}
	Nn = m.G10
	if su != Nn {
		goto ju
	}
jt:
	No = Fn7973(m, iQ, sv)
	a = m.M
	br = No
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br
	e9 = 285
	if br == 0 {
		m8 = e9
		goto ae
	}
	sw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < sw {
		goto cV
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = sx
	if sx != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cV:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sy
	Nq = m.G5
	if br != Nq {
		goto jw
	}
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sz
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[27])))
	aN = Fn7822(m, Ns)
	a = m.M
	if aN == sz {
		t = l1
		u = sy
		v = e9
		goto d
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Nu = m.G32
	if Nt == Nu {
		goto jx
	}
	dd = aN
	sE = b + 180
	sF = -2147483647
jy:
	Nv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Nv
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Nw
	Nx = Fn7829(m, dd, sE, sF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Nx
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, Ny)
	a = m.M
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sH {
		goto cW
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sI
	if sI != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cW:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bs == 0 {
		t = l1
		u = sG
		v = e9
		goto d
	}
	Nz = m.G26
	if bs == Nz {
		goto cX
	}
	NA = m.G14
	if bs == NA {
		goto cX
	}
	NB = m.G5
	if bs != NB {
		goto jz
	}
cX:
	NC = m.G26
	sL = base.B2i32(bs != NC)
	fa = bs
jA:
	sM = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < sM {
		goto cY
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = sN
	if sN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
cY:
	sO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sO
	NE = m.G14
	if sL == sO {
		fc = NE
		goto cZ
	}
jw:
	sP = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[16])))
	iT = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[30])))
	NG = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, NF, iT, NG)
	a = m.M
	if de == 0 {
		goto jB
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < sQ {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = sQ + 1
jC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = de
	fb = de
jD:
	NK = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[37])))
	NL = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(NL)+72))
	if sU == 0 {
		goto jE
	}
	NM = m.T0[sU].(func(*base.Module, int32, int32) int32)(m, fb, sT)
	a = m.M
	bt = NM
jF:
	if bt == 0 {
		goto bn
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	sV = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < sV {
		goto c0
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = sW
	if sW != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
c0:
	sX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sX
	NO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sY = m.Env.PyObject_IsInstance(m, NO, bt)
	a = m.M
	if sY != -1 {
		goto jG
	}
	bX = sX
	bY = 286
	bZ = bt
	goto l
c1:
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
	goto y
iT:
	Nf = m.Env.PyObject_GetAttr(m, aM, sa)
	a = m.M
	av = Nf
	goto iU
iS:
	if 1073741823 < e7 {
		da = c9
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e7 + 1
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+276))
	da = Ne
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = da
	sd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < sd {
		goto y
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = se
	if se == 0 {
		ss = da
		goto c1
	}
	goto y
cE:
	d = l1
	e = sc
	f = 283
	goto a
iQ:
	r6 = 0
	r7 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if r7 < r6 {
		sc = r6
		goto cE
	}
	r8 = r7
	goto iR
iV:
	sf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < sf {
		goto c2
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = sg
	if sg != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c2:
	Ng = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Nh = m.G32
	if Ng == Nh {
		goto jI
	}
	iP = 0
	db = av
	sl = b + 180
	sm = -2147483648
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iP
	Ni = Fn7829(m, db, sl, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Ni
	Fn7806(m, iP)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < sn {
		goto c3
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = so
	if so != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
c3:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if e8 == 0 {
		goto bm
	}
	sp = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < sp {
		dc = e8
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = sp + 1
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dc = Nj
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dc
	sq = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < sq {
		goto y
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = sr
	if sr != 0 {
		goto y
	}
	ss = dc
	goto c1
jI:
	iN = *(*int32)(unsafe.Add(a, uint32(av)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(av)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < sh {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = sh + 1
jL:
	si = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < si {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = si + 1
jM:
	sj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < sj {
		goto c4
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = sk
	if sk != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c4:
	iP = iO
	db = iN
	sl = b + 176
	sm = 1
	goto jJ
ju:
	Np = m.Env.PyObject_GetItem(m, iQ, sv)
	a = m.M
	br = Np
	goto jv
cZ:
	s2 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < s2 {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = s2 + 1
jN:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fc
	s3 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < s3 {
		goto M
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = s4
	if s4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	goto M
jx:
	iR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sA {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = sA + 1
jO:
	sB = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < sB {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = sB + 1
jP:
	sC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sC {
		goto c5
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sD
	if sD != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
c5:
	dd = iS
	sE = b + 176
	sF = 2
	goto jy
jz:
	sJ = 0
	sK = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if sK < sJ {
		aj = l1
		ak = sJ
		al = e9
		goto g
	}
	ND = *(*int32)(unsafe.Add(a, uint32(b)+272))
	sL = base.B2i32(sK == 0)
	fa = ND
	goto jA
jB:
	sR = m.Env.PyErr_Occurred(m)
	a = m.M
	if sR == 0 {
		goto c6
	}
	NH = m.G20
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	NJ = m.Env.PyErr_GivenExceptionMatches(m, sR, NI)
	a = m.M
	if NJ != 0 {
		goto jQ
	}
	sS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sS
	d = l1
	e = sS
	f = 286
	goto a
c6:
	iU = Fn7833(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iU
	if iU == 0 {
		goto bn
	}
	fb = iU
	goto jD
jQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c6
jE:
	NN = m.Env.PyObject_GetAttr(m, fb, sT)
	a = m.M
	bt = NN
	goto jF
jG:
	sZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < sZ {
		goto c7
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = s0
	if s0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c7:
	NP = m.G26
	NQ = m.G14
	if sY != 0 {
		goto jR
	}
	s1 = NP
jS:
	fc = s1
	goto cZ
jR:
	s1 = NQ
	goto jS
jm:
	s5 = 0
	s6 = m.Env.PyObject_IsTrue(m, df)
	a = m.M
	if s6 < s5 {
		Hn = s5
		goto bo
	}
	s7 = s6
	goto jn
jo:
	s8 = 0
	s9 = m.Env.PyObject_IsTrue(m, dg)
	a = m.M
	if s9 < s8 {
		Hn = s8
		goto bo
	}
	ta = s9
	goto jp
jr:
	iY = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < tc {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = tc + 1
jT:
	td = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < td {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = td + 1
jU:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iZ
	i1 = 4
	i2 = b + 176
	te = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < te {
		fd = i1
		fe = i2
		goto aC
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = tf
	if tf != 0 {
		fd = i1
		fe = i2
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	fd = i1
	fe = i2
	goto aC
js:
	tj = Fn7989(m, l0, di, b+280)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < tk {
		goto c8
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = tl
	if tl != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
c8:
	if tj == 1 {
		goto gw
	}
	if tj == 0 {
		goto gv
	}
	goto bH
gs:
	Oe = m.Env.PyObject_GetAttr(m, i5, tq)
	a = m.M
	ac = Oe
	goto gt
gu:
	Of = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[38])))
	Og = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(Og)+64))
	if tt == 0 {
		goto jV
	}
	Oh = m.G1
	Oi = m.Env.Py_EnterRecursiveCall(m, Oh+14230)
	a = m.M
	if Oi != 0 {
		goto aD
	}
	tu = 0
	tv = m.T0[tt].(func(*base.Module, int32, int32, int32) int32)(m, ac, ts, tu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if tv == tu {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tv
jX:
	tz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tz {
		goto c9
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = tA
	if tA != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c9:
	On = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = On
	tB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tB
	Oo = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[39])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Op = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Op)+72))
	if tD == tB {
		goto jY
	}
	Oq = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, i6, tC)
	a = m.M
	bu = Oq
jZ:
	if bu != 0 {
		goto j0
	}
	d = l1
	e = 0
	f = 292
	goto a
jV:
	tx = 0
	ty = m.Env.PyObject_Call(m, ac, ts, tx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ty
	if ty != 0 {
		goto jX
	}
	bX = tx
	bY = 291
	bZ = ac
	goto l
aD:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tw
	bX = tw
	bY = 291
	bZ = ac
	goto l
jW:
	Oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Oj != 0 {
		goto aD
	}
	Ok = m.G1
	Ol = m.G24
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	m.Env.PyErr_SetString(m, Om, Ok+53462)
	a = m.M
	goto aD
jY:
	Or = m.Env.PyObject_GetAttr(m, i6, tC)
	a = m.M
	bu = Or
	goto jZ
j0:
	tE = 0
	dj = c + 84
	Os = *(*int32)(unsafe.Add(a, uint32(dj)))
	tF = m.Env.PySequence_Contains(m, bu, Os)
	a = m.M
	if !(tE <= tF) {
		bX = tE
		bY = 292
		bZ = bu
		goto l
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tG {
		goto da
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tH
	if tH != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
da:
	if tF != 1 {
		goto j1
	}
	tI = *(*int32)(unsafe.Add(a, uint32(dj)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	if tJ < 1073741824 {
		tO = tI
		tP = dj
		tQ = tJ
		goto db
	}
	i7 = dj
dc:
	Ot = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Ot
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Ou = m.G26
	if dk == Ou {
		goto dd
	}
	Ov = m.G14
	if dk == Ov {
		goto dd
	}
	Ow = m.G5
	if dk != Ow {
		goto j2
	}
dd:
	Ox = m.G26
	tT = base.B2i32(dk == Ox)
j3:
	cd = c + 80
	if tT == 0 {
		goto j4
	}
	Oy = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[40])))
	tU = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < tU {
		ja = i8
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = tU + 1
	Oz = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[40])))
	ja = OA
de:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ja
	t6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = t6
	t7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = t7
	if t7 != 0 {
		goto j5
	}
	h = l0
	i = l1
	j = t6
	g = b
	k = 295
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 1
	i7 = tP
	goto dc
j1:
	tK = m.G1
	tL = tK + 979584
	tM = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[41])))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	if 1073741823 < tN {
		i7 = tL
		goto dc
	}
	tO = tM
	tP = tL
	tQ = tN
	goto db
j2:
	tR = 0
	tS = m.Env.PyObject_IsTrue(m, dk)
	a = m.M
	if tS < tR {
		Hm = tR
		goto bp
	}
	tT = tS
	goto j3
j4:
	OB = m.G1
	tV = 0
	OC = *(*int32)(unsafe.Add(a, uint32(cd)))
	OD = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[41])))
	tW = Fn7967(m, OC, OD)
	a = m.M
	if tW < tV {
		Hm = tV
		goto bp
	}
	if tW == 0 {
		goto j6
	}
	tX = m.G1
	tY = tX + 979432
	tZ = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[42])))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if t0 < 1073741824 {
		t3 = tZ
		t4 = tY
		t5 = t0
		goto df
	}
	i9 = tY
dg:
	OE = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = OE
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 1
	i9 = t4
	goto dg
j6:
	t1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < t2 {
		i9 = cd
		goto dg
	}
	t3 = t1
	t4 = cd
	t5 = t2
	goto df
j5:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jb
	t8 = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < t8 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = t8 + 1
j7:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	OF = m.G26
	if dl == OF {
		goto dh
	}
	OG = m.G14
	if dl == OG {
		goto dh
	}
	OH = m.G5
	if dl != OH {
		goto j8
	}
dh:
	OI = m.G26
	ub = base.B2i32(dl == OI)
j9:
	if ub == 0 {
		goto ka
	}
	uc = m.G1
	ud = uc + 980456
	ue = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[43])))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	if uf < 1073741824 {
		uk = ue
		ul = ud
		um = uf
		goto di
	}
	jc = ud
dj:
	ff = *(*int32)(unsafe.Add(a, uint32(jc)))
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	un = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[10])))
	uo = 0
	ce = m.Env.PyObject_VectorcallMethod(m, OL, b+176, int32(-2147483645), uo)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if fg == uo {
		goto aE
	}
	up = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < up {
		goto aE
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = uq
	if uq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ur = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ur {
		goto dk
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = us
	if us != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dk:
	if ce != 0 {
		goto kb
	}
	d = l1
	e = 0
	f = 295
	goto a
j8:
	t9 = 0
	ua = m.Env.PyObject_IsTrue(m, dl)
	a = m.M
	if t9 <= ua {
		ub = ua
		goto j9
	}
	d = l1
	e = t9
	f = 295
	goto a
di:
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 1
	jc = ul
	goto dj
ka:
	ug = m.G1
	uh = ug + 980004
	ui = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[45])))
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < uj {
		jc = uh
		goto dj
	}
	uk = ui
	ul = uh
	um = uj
	goto di
kb:
	OM = m.G1
	ut = 0
	ON = *(*int32)(unsafe.Add(a, uint32(b)+276))
	OO = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[46])))
	OP = m.Env.PyDict_SetItem(m, ON, OO, ce)
	a = m.M
	if !(ut <= OP) {
		bX = ut
		bY = 295
		bZ = ce
		goto l
	}
	uu = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < uu {
		goto dl
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = uv
	if uv != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dl:
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = OQ
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	OR = m.G26
	if dm == OR {
		goto dm
	}
	OS = m.G14
	if dm == OS {
		goto dm
	}
	OT = m.G5
	if dm != OT {
		goto kc
	}
dm:
	OU = m.G26
	uy = base.B2i32(dm == OU)
kd:
	uz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uy == 0 {
		goto ke
	}
	uA = 0
	uB = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[47])))
	OW = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[29])))
	OX = m.Env.PyDict_SetItem(m, uz, OV, OW)
	a = m.M
	if uA <= OX {
		goto aF
	}
	d = l1
	e = uA
	f = 298
	goto a
kc:
	uw = 0
	ux = m.Env.PyObject_IsTrue(m, dm)
	a = m.M
	if uw <= ux {
		uy = ux
		goto kd
	}
	d = l1
	e = uw
	f = 297
	goto a
aF:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Pj = m.G26
	if dn == Pj {
		goto dn
	}
	Pk = m.G14
	if dn == Pk {
		goto dn
	}
	Pl = m.G5
	if dn != Pl {
		goto kf
	}
dn:
	Pm = m.G26
	uS = base.B2i32(dn == Pm)
kg:
	if uS == 0 {
		goto kh
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	uT = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < uT {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = uT + 1
ki:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	Pn = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[48])))
	uU = m.Env.PyObject_VectorcallMethod(m, Po, b+176, int32(-2147483647), jf)
	a = m.M
	Fn7806(m, fk)
	a = m.M
	if uU != 0 {
		U = uU
		goto aG
	}
	uV = jf
kj:
	d = l1
	e = uV
	f = 303
	goto a
ke:
	uC = 0
	OY = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[49])))
	O0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	O1 = m.Env.PyDict_SetItem(m, uz, OZ, O0)
	a = m.M
	if !(uC <= O1) {
		d = l1
		e = uC
		f = 300
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	uD = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < uD {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = uD + 1
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fh
	uE = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O2
	uF = 0
	O3 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[10])))
	O4 = m.Env.PyObject_VectorcallMethod(m, O3, b+176, int32(-2147483646), uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = O4
	Fn7806(m, fh)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bv == 0 {
		h = l0
		i = l1
		j = uF
		g = b
		k = 301
		goto b
	}
	O5 = m.G26
	if bv == O5 {
		goto do
	}
	O6 = m.G14
	if bv == O6 {
		goto do
	}
	O7 = m.G5
	if bv != O7 {
		goto kl
	}
do:
	O8 = m.G26
	uI = base.B2i32(bv != O8)
	fi = bv
km:
	uJ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < uJ {
		goto dp
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = uK
	if uK != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if uI != 0 {
		goto aF
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	uL = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	Pa = m.G9
	Pb = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[50])))
	if uL == Pa {
		goto kn
	}
	Pc = m.G10
	if uL != Pc {
		goto ko
	}
kn:
	Pd = Fn7973(m, jd, uM)
	a = m.M
	fj = Pd
kp:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fj
	if fj != 0 {
		goto kq
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 302
	goto b
kl:
	uG = 0
	uH = m.Env.PyObject_IsTrue(m, bv)
	a = m.M
	if !(uG <= uH) {
		d = l1
		e = uG
		f = 301
		goto a
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uI = base.B2i32(uH == 0)
	fi = O9
	goto km
ko:
	Pe = m.Env.PyObject_GetItem(m, jd, uM)
	a = m.M
	fj = Pe
	goto kp
kq:
	Pf = m.G1
	uN = 0
	Pg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ph = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[51])))
	Pi = m.Env.PyDict_SetItem(m, Pg, Ph, fj)
	a = m.M
	if !(uN <= Pi) {
		d = l1
		e = uN
		f = 302
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uO = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < uO {
		goto dq
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = uP
	if uP != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = U
	uX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Ps = m.G13
	if uX == Ps {
		goto kr
	}
	Pt = m.G11
	if uX != Pt {
		goto ks
	}
	uY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uY != 2 {
		do = uY
		goto dr
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u0 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < u0 {
		u1 = uZ
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = u0 + 1
	Pu = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u1 = Pu
kt:
	jh = *(*int32)(unsafe.Add(a, uint32(u1)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if u2 <= 1073741823 {
		u9 = u2
		jk = jh
		va = fl
		goto ds
	}
	dp = jh
	dq = fl
dt:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+276))
	vb = *(*int32)(unsafe.Add(a, uint32(jl)))
	if vb <= 1073741823 {
		goto ku
	}
	ds = b + 276
	dt = dp
	du = dq
N:
	vx = 0
	*(*int32)(unsafe.Add(a, uint32(ds))) = vx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = du
	vy = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vy
	if vy != 0 {
		goto kv
	}
	h = l0
	i = l1
	j = vx
	g = b
	k = 304
	goto b
kh:
	Pp = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[52])))
	uW = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uW {
		U = jg
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = uW + 1
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[52])))
	U = Pr
	goto aG
kf:
	uQ = 0
	uR = m.Env.PyObject_IsTrue(m, dn)
	a = m.M
	if uR < uQ {
		uV = uQ
		goto kj
	}
	uS = uR
	goto kg
du:
	m.Env.X_Py_Dealloc(m, vt)
	a = m.M
	ds = vu
	dt = vv
	du = vw
	goto N
ku:
	vr = vb + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = vr
	vs = b + 276
	if vr != 0 {
		ds = vs
		dt = dp
		du = dq
		goto N
	}
	vt = jl
	vu = vs
	vv = dp
	vw = dq
	goto du
ks:
	vc = m.Env.PyObject_GetIter(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vc
	if vc != 0 {
		goto kw
	}
	vd = 0
	n = l0
	o = l1
	p = b
	q = vd
	r = vd
	s = 303
	goto c
ds:
	*(*int32)(unsafe.Add(a, uint32(jk))) = u9 + 1
	dp = jk
	dq = va
	goto dt
kx:
	fm = *(*int32)(unsafe.Add(a, uint32(U)+16))
	u7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < u7 {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = u7 + 1
ky:
	jj = *(*int32)(unsafe.Add(a, uint32(U)+20))
	u8 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741824 <= u8 {
		dp = jj
		dq = fm
		goto dt
	}
	u9 = u8
	jk = jj
	va = fm
	goto ds
dr:
	if do < 3 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	Pv = m.G1
	Pw = m.G34
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)))
	Py = m.Env.PyErr_Format(m, Px, Pv+107293, b+128)
	a = m.M
	d = l1
	e = 0
	f = 303
	goto a
kr:
	u3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if u3 == 2 {
		goto kx
	}
	do = u3
	goto dr
kz:
	ji = 0
	u4 = 303
	if do < ji {
		t = l1
		u = ji
		v = u4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	u5 = m.G1
	if do == 1 {
		goto kA
	}
	u6 = 29282
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u5 + u6
	Pz = m.G34
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)))
	PB = m.Env.PyErr_Format(m, PA, u5+56032, b+144)
	a = m.M
	n = l0
	o = l1
	p = b
	q = ji
	r = 0
	s = u4
	goto c
kA:
	u6 = 107829
	goto kB
kw:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ve = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < ve {
		goto dv
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = vf
	if vf != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
dv:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jn
	vg = *(*int32)(unsafe.Add(a, uint32(b)+272))
	PC = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(PC)+112))
	aO = m.T0[jo].(func(*base.Module, int32) int32)(m, vg)
	a = m.M
	if aO == jn {
		vh = jn
		goto kC
	}
	PD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dr = m.T0[jo].(func(*base.Module, int32) int32)(m, PD)
	a = m.M
	if dr != 0 {
		goto kD
	}
	vh = 1
kC:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vi = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < vi {
		goto dw
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = vj
	if vj != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
dw:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fn
	vk = 303
	PE = Fn7979(m)
	a = m.M
	if PE != fn {
		eB = l1
		eC = vk
		eD = fn
		eE = aO
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = vh
	vp = m.G1
	if aO != 0 {
		goto kE
	}
	vq = 29282
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vp + vq
	PI = m.G34
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	PK = m.Env.PyErr_Format(m, PJ, vp+56032, b+160)
	a = m.M
	eB = l1
	eC = vk
	eD = fn
	eE = aO
	goto r
kD:
	vl = 0
	PF = *(*int32)(unsafe.Add(a, uint32(b)+272))
	PG = m.T0[jo].(func(*base.Module, int32) int32)(m, PF)
	a = m.M
	PH = Fn7980(m, PG)
	a = m.M
	if !(vl <= PH) {
		Hh = vl
		Hi = 303
		Hj = dr
		Hk = aO
		goto bq
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vm = *(*int32)(unsafe.Add(a, uint32(jq)))
	if !(vm <= 1073741823) {
		ds = b + 272
		dt = dr
		du = aO
		goto N
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = vn
	vo = b + 272
	if vn == 0 {
		vt = jq
		vu = vo
		vv = dr
		vw = aO
		goto du
	}
	ds = vo
	dt = dr
	du = aO
	goto N
kE:
	vq = 107829
	goto kF
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vz = m.Env.PyDict_Size(m, H)
	a = m.M
	vA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < vA {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = vA + 1
kG:
	PL = m.Env.PyDict_Size(m, H)
	a = m.M
	if vz != PL {
		goto kH
	}
	V = b + 180
	jr = b + 176 | 4
kI:
	PM = m.Env.PyDict_Next(m, H, b+244, b+176, b+284)
	a = m.M
	if PM == 0 {
		goto kJ
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vB = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < vB {
		vC = js
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = vB + 1
	PN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vC = PN
kK:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	vD = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < vD {
		vE = jt
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = vD + 1
	PO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	vE = PO
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vE
	fo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = vC
	if fo == 0 {
		goto aH
	}
	vF = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < vF {
		goto aH
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = vG
	if vG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aH:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+152))
	PP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = PP
	if fp == 0 {
		goto aI
	}
	vH = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < vH {
		goto aI
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = vI
	if vI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	PQ = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[51])))
	PR = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dv != PR {
		goto kM
	}
	PS = m.G5
	if cf != PS {
		goto O
	}
P:
	VH = m.Env.PyDict_Size(m, H)
	a = m.M
	if vz == VH {
		goto kI
	}
kH:
	VI = m.G1
	VJ = m.G6
	VK = *(*int32)(unsafe.Add(a, uint32(VJ)))
	m.Env.PyErr_SetString(m, VK, VI+49440)
	a = m.M
	g5 = 0
	g6 = 305
	g7 = H
	goto F
dx:
	if CU == 0 {
		goto P
	}
	VD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	VE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	VF = *(*int32)(unsafe.Add(a, uint32(c)+152))
	VG = m.Env.PyDict_SetItem(m, VD, VE, VF)
	a = m.M
	if VG == 0 {
		goto P
	}
	an = 0
	ao = 305
	ap = H
	goto f
O:
	CQ = 305
	az = m.Env.PyObject_RichCompare(m, cf, dv, int32(3))
	a = m.M
	if az != 0 {
		goto kN
	}
	an = 0
	ao = CQ
	ap = H
	goto f
kJ:
	vJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < vJ {
		goto dy
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = vK
	if vK != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dy:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = vL
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vM
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	PX = m.G5
	if dw == PX {
		goto dz
	}
	vN = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < vN {
		vO = vL
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = vN + 1
	PY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vO = PY
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = vO
	vP = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = PZ
	vQ = 0
	P0 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[54])))
	P1 = m.Env.PyObject_VectorcallMethod(m, P0, b+176, int32(-2147483645), vQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P1
	Fn7806(m, dw)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if fq != 0 {
		goto kP
	}
	h = l0
	i = l1
	j = vQ
	g = b
	k = 308
	goto b
kM:
	ju = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	PT = m.G25
	if ju == PT {
		goto O
	}
	PU = m.G27
	if ju != PU {
		goto kQ
	}
	if cf == dv {
		goto P
	}
	goto O
kQ:
	PV = m.G33
	if ju != PV {
		goto O
	}
	if cf == dv {
		goto P
	}
	PW = m.Env.PyUnicode_Equal(m, cf, dv)
	a = m.M
	CU = base.B2i32(PW == 0)
	goto dx
dz:
	P2 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[55])))
	dx = Fn7822(m, P3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	if dx != 0 {
		goto kR
	}
	n = l0
	o = l1
	p = b
	q = vM
	r = 0
	s = 309
	goto c
kP:
	vR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < vR {
		goto dA
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = vS
	if vS != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	goto dz
kR:
	P4 = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	P5 = m.G32
	if P4 != P5 {
		dz = 0
		fr = -2147483648
		fs = V
		goto aJ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	vT = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vT {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = vT + 1
kS:
	vU = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < vU {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = vU + 1
kT:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jv
	jx = 1
	jy = b + 176
	vV = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < vV {
		dz = dy
		fr = jx
		fs = jy
		goto aJ
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = vW
	if vW != 0 {
		dz = dy
		fr = jx
		fs = jy
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
	dz = dy
	fr = jx
	fs = jy
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dz
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	P7 = Fn7829(m, P6, fs, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P7
	Fn7806(m, dz)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	vX = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < vX {
		goto dB
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = vY
	if vY != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
dB:
	vZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vZ
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if v0 == 0 {
		b2 = l0
		cB = l1
		aB = vZ
		bk = b
		cC = 309
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = v0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	P8 = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(P8)))
	if cg < 1073741824 {
		goto kU
	}
	P9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = P9
	v2 = c + 120
kV:
	Qa = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Qa
	dA = v2
	bw = c + 140
dC:
	Qc = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Qc
	dB = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Qd = m.G26
	if dB == Qd {
		goto dD
	}
	Qe = m.G14
	if dB == Qe {
		goto dD
	}
	Qf = m.G5
	if dB != Qf {
		goto kW
	}
dD:
	Qg = m.G26
	v7 = base.B2i32(dB == Qg)
kX:
	if v7 == 0 {
		goto dE
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ft
	v8 = 314
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[56])))
	aP = Fn7822(m, Qi)
	a = m.M
	if aP == ft {
		t = l1
		u = ft
		v = v8
		goto d
	}
	Qj = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[57])))
	Qk = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	wa = *(*int32)(unsafe.Add(a, uint32(Qk)+72))
	if wa == 0 {
		goto kY
	}
	Ql = m.T0[wa].(func(*base.Module, int32, int32) int32)(m, aP, v9)
	a = m.M
	R = Ql
kZ:
	if R == 0 {
		an = ft
		ao = v8
		ap = aP
		goto f
	}
	wb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < wb {
		goto dF
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = wc
	if wc != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dF:
	wd = 314
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[58])))
	aQ = Fn7822(m, Qo)
	a = m.M
	if aQ != 0 {
		goto k0
	}
	we = 0
	ex = we
	ey = we
	ez = wd
	eA = R
	goto s
k1:
	v3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v3
	*(*int32)(unsafe.Add(a, uint32(v3))) = cg + 2
	v4 = c + 140
	if 1073741821 < cg {
		dA = jA
		bw = v4
		goto dC
	}
	Qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(Qb))) = cg + 3
	dA = jA
	bw = v4
	goto dC
kU:
	v1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = v1
	*(*int32)(unsafe.Add(a, uint32(v1))) = cg + 1
	jA = c + 120
	if cg != 1073741823 {
		goto k1
	}
	v2 = jA
	goto kV
kW:
	v5 = 0
	v6 = m.Env.PyObject_IsTrue(m, dB)
	a = m.M
	if v5 <= v6 {
		v7 = v6
		goto kX
	}
	n = l0
	o = l1
	p = b
	q = v5
	r = 0
	s = 313
	goto c
aK:
	CP = 0
	I = l0
	J = l1
	K = lu
	G = b
	L = lv
	N = CP
	O = lw
	P = CP
	goto e
dG:
	n = l0
	o = l1
	p = b
	q = CO
	r = 0
	s = 321
	goto c
aL:
	CN = 0
	a7 = x
	a8 = CN
	a9 = lr
	ba = CN
	am = ls
	bb = lt
	bc = D
	goto j
Q:
	a7 = f5
	a8 = f6
	a9 = 0
	ba = f7
	am = f8
	bb = f9
	bc = ga
	goto j
dH:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+272))
	CJ = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < CJ {
		goto dI
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = CK
	if CK != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
dI:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lq
	Vu = Fn7979(m)
	a = m.M
	if Vu != 0 {
		f5 = x
		f6 = ck
		f7 = lq
		f8 = l
		f9 = fJ
		ga = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CI
	CL = m.G1
	if ck != 0 {
		goto k2
	}
	CM = 29282
k3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CL + CM
	Vv = m.G34
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)))
	Vx = m.Env.PyErr_Format(m, Vw, CL+56032, b+112)
	a = m.M
	f5 = x
	f6 = ck
	f7 = lq
	f8 = l
	f9 = fJ
	ga = D
	goto Q
q:
	CH = 0
	a7 = x
	a8 = CH
	a9 = CH
	ba = cn
	am = co
	bb = cp
	bc = D
	goto j
dE:
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[59])))
	z = Fn7822(m, ST)
	a = m.M
	if z != 0 {
		goto k4
	}
	zw = 0
	n = l0
	o = l1
	p = b
	q = zw
	r = zw
	s = 343
	goto c
kY:
	Qm = m.Env.PyObject_GetAttr(m, aP, v9)
	a = m.M
	R = Qm
	goto kZ
k0:
	Qp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Qq = m.G32
	if Qp == Qq {
		goto k5
	}
	wj = -2147483648
	fu = 0
	wk = V
	ch = aQ
k6:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fu
	Qr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Qr
	Qs = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[60])))
	if bx == 0 {
		wr = fu
		ws = ch
		goto k7
	}
	wl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < wl {
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = wl + 1
k8:
	by = m.Env.PyObject_Vectorcall(m, ch, wk, wj, bx)
	a = m.M
	Fn7806(m, fu)
	a = m.M
	wm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < wm {
		goto dJ
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = wn
	if wn != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dJ:
	wo = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < wo {
		goto dK
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = wp
	if wp != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dK:
	if by != 0 {
		goto k9
	}
	wq = 0
	wr = wq
	ws = wq
k7:
	cv = 0
	cw = R
	cx = wr
	cy = 314
	cz = ws
	goto t
k5:
	jB = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	wf = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < wf {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = wf + 1
la:
	wg = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < wg {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = wg + 1
lb:
	wh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < wh {
		goto dL
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = wi
	if wi != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dL:
	wj = 1
	fu = jC
	wk = b + 176
	ch = jB
	goto k6
k9:
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[61])))
	ci = Fn7822(m, Qu)
	a = m.M
	if ci == 0 {
		Hh = 0
		Hi = wd
		Hj = by
		Hk = R
		goto bq
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Qw = m.G32
	if Qv == Qw {
		goto lc
	}
	aR = R
	fv = -2147483647
	fw = V
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = by
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Qx
	Qy = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[62])))
	if bz != 0 {
		goto ld
	}
	wH = ci
	wI = by
	wJ = aR
le:
	m9 = l1
	na = 0
	nb = wH
	nc = 314
	nd = wI
	ne = wJ
	goto ad
lc:
	jD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jD
	dC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < wt {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = wt + 1
lf:
	wu = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < wu {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = wu + 1
lg:
	jE = 2
	jF = b + 176
	wv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < wv {
		aR = dC
		fv = jE
		fw = jF
		goto aM
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ww
	if ww != 0 {
		aR = dC
		fv = jE
		fw = jF
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aR = dC
	fv = jE
	fw = jF
	goto aM
lh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = wG
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fx
	wK = 315
	QB = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[14])))
	aS = Fn7822(m, QC)
	a = m.M
	if aS == fx {
		t = l1
		u = fx
		v = wK
		goto d
	}
	QD = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[20])))
	QE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(QE)+72))
	if wM == 0 {
		goto li
	}
	QF = m.T0[wM].(func(*base.Module, int32, int32) int32)(m, aS, wL)
	a = m.M
	aw = QF
lj:
	if aw == 0 {
		lu = aS
		lv = fx
		lw = wK
		goto aK
	}
	wN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < wN {
		goto dM
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = wO
	if wO != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dM:
	QH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	QI = m.G32
	if QH == QI {
		goto lk
	}
	wT = -2147483647
	jJ = 0
	dD = aw
	wU = V
ll:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jJ
	QJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = QJ
	QK = Fn7829(m, dD, wU, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = QK
	Fn7806(m, jJ)
	a = m.M
	wV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < wV {
		goto dN
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = wW
	if wW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
dN:
	wX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if wX != 0 {
		goto lm
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 315
	goto b
ld:
	wx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < wx {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = wx + 1
ln:
	Qz = m.Env.PyObject_Vectorcall(m, aR, fw, fv, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Qz
	QA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, QA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wy {
		goto dO
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = wz
	if wz != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dO:
	wA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < wA {
		goto dP
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = wB
	if wB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
dP:
	wC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < wC {
		goto dQ
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = wD
	if wD != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dQ:
	wE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < wE {
		goto dR
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = wF
	if wF != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dR:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if wG != 0 {
		goto lh
	}
	jG = 0
	wH = jG
	wI = jG
	wJ = jG
	goto le
li:
	QG = m.Env.PyObject_GetAttr(m, aS, wL)
	a = m.M
	aw = QG
	goto lj
lk:
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	wP = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < wP {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = wP + 1
lo:
	wQ = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < wQ {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = wQ + 1
lp:
	wR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < wR {
		goto dS
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = wS
	if wS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dS:
	wT = 2
	jJ = jI
	dD = jH
	wU = b + 176
	goto ll
lm:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = wX
	wY = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < wY {
		goto dT
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = wZ
	if wZ != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	w0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < w0 {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = w0 + 1
lq:
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if w1 == 0 {
		w2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = w2 + 43961
		QL = m.G43
		QM = *(*int32)(unsafe.Add(a, uint32(QL)))
		QN = m.Env.PyErr_Format(m, QM, w2+10711, b+48)
		a = m.M
		lu = 0
		lv = cj
		lw = 316
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cj
	QO = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[63])))
	if bA == 0 {
		w7 = cj
		goto lr
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < w3 {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = w3 + 1
ls:
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[64])))
	QR = m.Env.PyObject_VectorcallMethod(m, QQ, b+176, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = QR
	Fn7806(m, cj)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < w4 {
		goto dU
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = w5
	if w5 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dU:
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if w6 != 0 {
		goto lt
	}
	w7 = 0
lr:
	n = l0
	o = l1
	p = b
	q = w7
	r = 0
	s = 316
	goto c
lt:
	jL = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = w6
	w8 = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < w8 {
		goto dV
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = w9
	if w9 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
dV:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xa
	QS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	xb = m.Env.PyDict_Copy(m, QS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xb
	if xb == 0 {
		h = l0
		i = l1
		j = xa
		g = b
		k = 317
		goto b
	}
	xc = 317
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[65])))
	aT = Fn7822(m, QU)
	a = m.M
	if aT == 0 {
		gU = l1
		gV = xc
		goto H
	}
	QV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	QW = m.G32
	if QV == QW {
		goto lu
	}
	jO = 0
	dE = aT
	xh = -2147483647
	xi = V
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
	QX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = QX
	ax = Fn7829(m, dE, xi, xh)
	a = m.M
	Fn7806(m, jO)
	a = m.M
	xj = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xj {
		goto dW
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xk
	if xk != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dW:
	if ax == 0 {
		gU = l1
		gV = xc
		goto H
	}
	QY = m.G5
	if ax != QY {
		goto lw
	}
	QZ = m.G1
	Q0 = m.G16
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)))
	m.Env.PyErr_SetString(m, Q1, QZ+67885)
	a = m.M
	Q2 = m.G5
	xl = 0
	ex = xl
	ey = xl
	ez = 317
	eA = Q2
	goto s
lu:
	jM = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	xd = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xd {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = xd + 1
lx:
	xe = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < xe {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = xe + 1
ly:
	xf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xf {
		goto dX
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xg
	if xg != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dX:
	jO = jN
	dE = jM
	xh = 2
	xi = b + 176
	goto lv
lw:
	Q3 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Q4 = m.Env.PyDict_Update(m, Q3, ax)
	a = m.M
	if -1 < Q4 {
		goto lz
	}
	xm = 317
	jP = 0
	Q5 = m.G4
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)))
	Q7 = m.Env.PyErr_ExceptionMatches(m, Q6)
	a = m.M
	if Q7 == jP {
		eB = l1
		eC = xm
		eD = jP
		eE = ax
		goto r
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q9
	Ra = m.G1
	Rb = m.G16
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)))
	Rd = m.Env.PyErr_Format(m, Rc, Ra+59481, b+64)
	a = m.M
	eB = l1
	eC = xm
	eD = jP
	eE = ax
	goto r
lz:
	xn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < xn {
		goto dY
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = xo
	if xo != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dY:
	Re = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Re
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Rf = m.G26
	if dF == Rf {
		goto dZ
	}
	Rg = m.G14
	if dF == Rg {
		goto dZ
	}
	Rh = m.G5
	if dF != Rh {
		goto lA
	}
dZ:
	Ri = m.G26
	xr = base.B2i32(dF == Ri)
lB:
	if xr != 0 {
		goto aN
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xs = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	Rj = m.G9
	Rk = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[66])))
	if xs == Rj {
		goto lC
	}
	Rl = m.G10
	if xs != Rl {
		goto lD
	}
lC:
	Rm = Fn7973(m, jQ, xt)
	a = m.M
	fy = Rm
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fy
	if fy != 0 {
		goto lF
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 319
	goto b
lA:
	xp = 0
	xq = m.Env.PyObject_IsTrue(m, dF)
	a = m.M
	if xp <= xq {
		xr = xq
		goto lB
	}
	n = l0
	o = l1
	p = b
	q = xp
	r = 0
	s = 318
	goto c
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(bw)))
	ze = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ze {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ze + 1
lG:
	kk = 0
	zf = 340
	SF = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[67])))
	aV = Fn7822(m, SG)
	a = m.M
	if aV == kk {
		m5 = bE
		m6 = zf
		m7 = kk
		goto af
	}
	SH = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[68])))
	SI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	zh = *(*int32)(unsafe.Add(a, uint32(SI)+72))
	if zh == 0 {
		goto lH
	}
	SJ = m.T0[zh].(func(*base.Module, int32, int32) int32)(m, aV, zg)
	a = m.M
	bF = SJ
lI:
	if bF != 0 {
		goto lJ
	}
	I = l0
	J = l1
	K = bE
	G = b
	L = aV
	N = 0
	O = zf
	P = kk
	goto e
lD:
	Rn = m.Env.PyObject_GetItem(m, jQ, xt)
	a = m.M
	fy = Rn
	goto lE
lF:
	Ro = m.G1
	xu = 0
	Rp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Rq = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[69])))
	Rr = m.Env.PyDict_SetItem(m, Rp, Rq, fy)
	a = m.M
	if !(xu <= Rr) {
		n = l0
		o = l1
		p = b
		q = xu
		r = 0
		s = 319
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	xv = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < xv {
		goto d0
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = xw
	if xw != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
d0:
	xx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xx
	fz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < xy {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = xy + 1
lK:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fz
	xz = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Rs
	Rt = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[10])))
	Ru = m.Env.PyObject_VectorcallMethod(m, Rt, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Ru
	Fn7806(m, fz)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bB == 0 {
		h = l0
		i = l1
		j = xx
		g = b
		k = 320
		goto b
	}
	Rv = m.G26
	if bB == Rv {
		goto d1
	}
	Rw = m.G14
	if bB == Rw {
		goto d1
	}
	Rx = m.G5
	if bB != Rx {
		goto lL
	}
d1:
	Ry = m.G26
	xC = base.B2i32(bB != Ry)
	fA = bB
lM:
	xD = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < xD {
		goto d2
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = xE
	if xE != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
d2:
	xF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xF
	if xC != 0 {
		goto d3
	}
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[71])))
	x = Fn7822(m, RB)
	a = m.M
	if x == 0 {
		CO = xF
		goto dG
	}
	xG = 0
	D = m.Env.PyList_New(m, xG)
	a = m.M
	if D != 0 {
		goto lN
	}
	lu = x
	lv = xG
	lw = 322
	goto aK
lL:
	xA = 0
	xB = m.Env.PyObject_IsTrue(m, bB)
	a = m.M
	if !(xA <= xB) {
		n = l0
		o = l1
		p = b
		q = xA
		r = 0
		s = 320
		goto c
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	xC = base.B2i32(xB == 0)
	fA = Rz
	goto lM
d3:
	zb = 0
	Sy = *(*int32)(unsafe.Add(a, uint32(dj)))
	Sz = *(*int32)(unsafe.Add(a, uint32(cd)))
	zc = Fn8000(m, Sy, Sz)
	a = m.M
	if zb <= zc {
		goto lO
	}
	n = l0
	o = l1
	p = b
	q = zb
	r = 0
	s = 335
	goto c
lN:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jS
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[72])))
	ad = Fn7822(m, RD)
	a = m.M
	if ad == jS {
		x9 = jS
		goto d4
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	xH = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	RE = m.G9
	RF = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[70])))
	if xH == RE {
		goto lP
	}
	RG = m.G10
	if xH != RG {
		goto lQ
	}
lP:
	RH = Fn7973(m, jT, xI)
	a = m.M
	W = RH
lR:
	xJ = 330
	if W != 0 {
		goto lS
	}
	cn = 0
	co = ad
	cp = xJ
	goto q
R:
	j0 = c + 156
	bD = fH
lT:
	if dH != 0 {
		goto lU
	}
	RX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	RY = m.G11
	yc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if RX != RY {
		goto lV
	}
	if yc <= bD {
		goto S
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(RZ+bD<<2)))
	yd = *(*int32)(unsafe.Add(a, uint32(j1)))
	if yd < 1073741824 {
		yf = yd
		j3 = j1
		goto d5
	}
	j4 = j1
d6:
	yy = bD + 1
	y = j4
lW:
	yz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Sa = m.G13
	if yz == Sa {
		goto lX
	}
	Sb = m.G11
	if yz != Sb {
		goto lY
	}
	yA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if yA != 2 {
		dJ = yA
		goto d7
	}
	yB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(yB)))
	yC = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < yC {
		yD = yB
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = yC + 1
	Sc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	yD = Sc
lZ:
	ka = *(*int32)(unsafe.Add(a, uint32(yD)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < yE {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = yE + 1
l0:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ka
	dK = j9
d8:
	yL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < yL {
		fK = dK
		goto aO
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = yM
	if yM != 0 {
		fK = dK
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	fK = dK
aO:
	Sp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fK
	Fn7806(m, Sp)
	a = m.M
	Sq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = Sr
	Fn7806(m, Sq)
	a = m.M
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ke
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[73])))
	kf = Fn7822(m, St)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kf
	yV = 326
	if kf == ke {
		cn = ke
		co = l
		cp = yV
		goto q
	}
	fL = 0
	Su = *(*int32)(unsafe.Add(a, uint32(c)+60))
	yW = m.Env.PySequence_Contains(m, kf, Su)
	a = m.M
	if yW < fL {
		cn = fL
		co = l
		cp = yV
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	yX = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < yX {
		goto d9
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = yY
	if yY != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	if yW != 1 {
		goto l1
	}
	yZ = m.G1
	y0 = yZ + 979512
	y1 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[74])))
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	if y2 < 1073741824 {
		y5 = y0
		y6 = y2
		y7 = y1
		goto ea
	}
	kh = y0
eb:
	y8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ki
	if ki != 0 {
		goto l2
	}
	a7 = x
	a8 = 0
	a9 = y8
	ba = fL
	am = l
	bb = 324
	bc = D
	goto j
ec:
	if 1073741823 < jZ {
		fH = fE
		l = fF
		dH = fG
		goto R
	}
	yb = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = yb
	if yb != 0 {
		fH = fE
		l = fF
		dH = fG
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	fH = fE
	l = fF
	dH = fG
	goto R
l3:
	RV = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	ya = *(*int32)(unsafe.Add(a, uint32(RV)+112))
	if ya != 0 {
		goto l4
	}
	lr = S
	ls = fD
	lt = 329
	goto aL
d4:
	I = l0
	J = l1
	K = x
	G = b
	L = D
	N = 0
	O = 329
	P = x9
	goto e
lQ:
	RI = m.Env.PyObject_GetItem(m, jT, xI)
	a = m.M
	W = RI
	goto lR
lS:
	xK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xK {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = xK + 1
l5:
	xL = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = RJ
	RK = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	xM = 0
	xN = m.Env.PyObject_VectorcallMethod(m, RK, b+176, int32(-2147483646), xM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xO {
		xS = xN
		goto l6
	}
	jU = xO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jU
	if jU != 0 {
		xQ = jU
		goto l7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	xP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xP {
		goto ed
	}
	xQ = xP
l7:
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = xR
	if xR != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ed:
	RL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xS = RL
l6:
	if xS == 0 {
		cn = xM
		co = ad
		cp = xJ
		goto q
	}
	RM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	RN = m.G32
	if RM == RN {
		goto l8
	}
	fB = -2147483647
	aU = ad
	fC = V
aP:
	RO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RO
	RP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = RP
	RQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = RQ
	RR = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[77])))
	if bC != 0 {
		goto l9
	}
	x4 = aU
ma:
	cv = x
	cw = 0
	cx = x4
	cy = 329
	cz = D
	goto t
l8:
	jV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jV
	dG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	xT = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < xT {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = xT + 1
mb:
	xU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xU {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = xU + 1
mc:
	jW = 2
	jX = b + 176
	xV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xV {
		fB = jW
		aU = dG
		fC = jX
		goto aP
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xW
	if xW != 0 {
		fB = jW
		aU = dG
		fC = jX
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	fB = jW
	aU = dG
	fC = jX
	goto aP
md:
	x5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	RT = m.G11
	if x5 == RT {
		goto me
	}
	RU = m.G13
	if x5 != RU {
		goto mf
	}
me:
	x6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if x6 <= 1073741823 {
		goto mg
	}
	fH = 0
	l = S
	dH = 0
	goto R
l9:
	xX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < xX {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = xX + 1
mh:
	S = m.Env.PyObject_Vectorcall(m, aU, fC, fB, bC)
	a = m.M
	RS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, RS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xY = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < xY {
		goto ee
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = xZ
	if xZ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	x0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < x0 {
		goto ef
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = x1
	if x1 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ef:
	x2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < x2 {
		goto eg
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = x3
	if x3 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
eg:
	if S != 0 {
		goto md
	}
	x4 = 0
	goto ma
mf:
	fD = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if fD != 0 {
		goto l3
	}
	x9 = S
	goto d4
mg:
	x7 = x6 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = x7
	x8 = 0
	jZ = x7
	fE = x8
	fF = S
	fG = x8
	goto ec
l4:
	RW = *(*int32)(unsafe.Add(a, uint32(S)))
	jZ = RW
	fE = -1
	fF = fD
	fG = ya
	goto ec
S:
	yi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < yi {
		goto eh
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = yj
	if yj != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
eh:
	R3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R4 = m.G32
	if R3 == R4 {
		goto mi
	}
	dI = x
	j7 = 0
	yo = -2147483647
	yp = V
mj:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	R5 = Fn7829(m, dI, yp, yo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = R5
	Fn7806(m, j7)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < yq {
		goto ei
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = yr
	if yr != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ei:
	ys = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < ys {
		goto ej
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = yt
	if yt != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ej:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if yu != 0 {
		goto mk
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 321
	goto b
lU:
	yg = m.T0[dH].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if yg != 0 {
		yy = bD
		y = yg
		goto lW
	}
	yh = m.Env.PyErr_Occurred(m)
	a = m.M
	if yh == 0 {
		goto S
	}
	R0 = m.G15
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)))
	R2 = Fn7866(m, yh, R1)
	a = m.M
	if R2 != 0 {
		goto ml
	}
	cn = 0
	co = l
	cp = 329
	goto q
d5:
	*(*int32)(unsafe.Add(a, uint32(j3))) = yf + 1
	j4 = j3
	goto d6
lV:
	if yc <= bD {
		goto S
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l+16+bD<<2)))
	ye = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < ye {
		j4 = j2
		goto d6
	}
	yf = ye
	j3 = j2
	goto d5
ml:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
mi:
	j5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	yk = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < yk {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = yk + 1
mm:
	yl = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < yl {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = yl + 1
mn:
	ym = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ym {
		goto ek
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = yn
	if yn != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ek:
	dI = j5
	j7 = j6
	yo = 2
	yp = b + 176
	goto mj
mk:
	R6 = m.G1
	yv = 0
	R7 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	R8 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[78])))
	R9 = m.Env.PyDict_SetItem(m, R7, R8, yu)
	a = m.M
	if R9 < yv {
		CO = yv
		goto dG
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	yw = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < yw {
		goto el
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = yx
	if yx != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	goto d3
lY:
	yN = m.Env.PyObject_GetIter(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = yN
	fJ = 329
	if yN == 0 {
		lr = y
		ls = l
		lt = fJ
		goto aL
	}
	yO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < yO {
		goto em
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = yP
	if yP != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
em:
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Sk = *(*int32)(unsafe.Add(a, uint32(yQ)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(Sk)+112))
	ck = m.T0[kc].(func(*base.Module, int32) int32)(m, yQ)
	a = m.M
	if ck != 0 {
		goto mo
	}
	CI = 0
	goto dH
mp:
	fI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	yJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < yJ {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = yJ + 1
mq:
	kb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kb
	yK = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < yK {
		dK = fI
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(kb))) = yK + 1
	dK = fI
	goto d8
d7:
	if dJ < 3 {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Sd = m.G1
	Se = m.G34
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	Sg = m.Env.PyErr_Format(m, Sf, Sd+107293, b+80)
	a = m.M
	lr = y
	ls = l
	lt = 329
	goto aL
lX:
	yF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if yF == 2 {
		goto mp
	}
	dJ = yF
	goto d7
mr:
	yG = 0
	if dJ < yG {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	yH = m.G1
	if dJ == 1 {
		goto mt
	}
	yI = 29282
mu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = yH + yI
	Sh = m.G34
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)))
	Sj = m.Env.PyErr_Format(m, Si, yH+56032, b+96)
	a = m.M
ms:
	a7 = x
	a8 = 0
	a9 = y
	ba = yG
	am = l
	bb = 329
	bc = D
	goto j
mt:
	yI = 107829
	goto mu
mo:
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+272))
	yR = m.T0[kc].(func(*base.Module, int32) int32)(m, Sl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yR
	if yR == 0 {
		CI = 1
		goto dH
	}
	yS = 0
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Sn = m.T0[kc].(func(*base.Module, int32) int32)(m, Sm)
	a = m.M
	So = Fn7980(m, Sn)
	a = m.M
	if So < yS {
		f5 = x
		f6 = ck
		f7 = yS
		f8 = l
		f9 = fJ
		ga = D
		goto Q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+272))
	yT = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < yT {
		goto en
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = yU
	if yU != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	fK = ck
	goto aO
ea:
	*(*int32)(unsafe.Add(a, uint32(y7))) = y6 + 1
	kh = y5
	goto eb
l1:
	y3 = *(*int32)(unsafe.Add(a, uint32(j0)))
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	if 1073741823 < y4 {
		kh = j0
		goto eb
	}
	y5 = j0
	y6 = y4
	y7 = y3
	goto ea
l2:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y9 = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < y9 {
		fM = ki
		za = kj
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = y9 + 1
	Sv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fM = Sw
	za = Sv
mv:
	*(*int32)(unsafe.Add(a, uint32(fM)+20)) = y8
	*(*int32)(unsafe.Add(a, uint32(fM)+16)) = za
	Sx = Fn7999(m, D, fM)
	a = m.M
	if Sx != 0 {
		cn = fL
		co = l
		cp = 322
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bD = yy
	goto lT
lO:
	if zc == 0 {
		goto aN
	}
	SA = m.G1
	zd = 0
	SB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	SC = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[79])))
	SD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	SE = m.Env.PyDict_SetItem(m, SB, SC, SD)
	a = m.M
	if zd <= SE {
		goto aN
	}
	n = l0
	o = l1
	p = b
	q = zd
	r = 0
	s = 336
	goto c
lH:
	SK = m.Env.PyObject_GetAttr(m, aV, zg)
	a = m.M
	bF = SK
	goto lI
lJ:
	zi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zi {
		goto eo
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zj
	if zj != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bF
	SL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = SL
	SM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = SM
	SN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = SN
	SO = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[80])))
	if bG == 0 {
		zr = bE
		zs = bF
		goto mw
	}
	zk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < zk {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = zk + 1
mx:
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[81])))
	SR = m.Env.PyObject_VectorcallMethod(m, SQ, b+176, int32(-2147483646), bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = SR
	Fn7806(m, bE)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < zl {
		goto ep
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = zm
	if zm != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ep:
	zn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < zn {
		goto eq
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = zo
	if zo != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eq:
	zp = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if zp != 0 {
		goto my
	}
	zq = 0
	zr = zq
	zs = zq
mw:
	zt = 0
	m9 = l1
	na = zr
	nb = zt
	nc = 337
	nd = zt
	ne = zs
	goto ad
my:
	kl = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = zp
	zu = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < zu {
		goto er
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = zv
	if zv != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	goto dE
k4:
	km = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zx = *(*int32)(unsafe.Add(a, uint32(km)+4))
	SU = m.G9
	SV = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[82])))
	if zx == SU {
		goto mz
	}
	SW = m.G10
	if zx != SW {
		goto mA
	}
mz:
	SX = Fn7973(m, km, zy)
	a = m.M
	X = SX
mB:
	fN = 0
	if X != 0 {
		goto mC
	}
	ex = fN
	ey = 0
	ez = 346
	eA = z
	goto s
mA:
	SY = m.Env.PyObject_GetItem(m, km, zy)
	a = m.M
	X = SY
	goto mB
mC:
	SZ = m.G26
	if X == SZ {
		goto es
	}
	S0 = m.G14
	if X == S0 {
		goto es
	}
	S1 = m.G5
	if X != S1 {
		goto mD
	}
es:
	S2 = m.G26
	zB = base.B2i32(X == S2)
mE:
	zC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < zC {
		goto et
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = zD
	if zD != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
et:
	if zB == 0 {
		goto mF
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bw)))
	zE = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < zE {
		E = kn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(kn))) = zE + 1
	S3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	E = S3
aQ:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S4 = m.G5
	if aW == S4 {
		goto mG
	}
	zI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < zI {
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = zI + 1
mH:
	zJ = 348
	S5 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[83])))
	bH = Fn7822(m, S6)
	a = m.M
	if bH != 0 {
		goto mI
	}
	bd = l1
	be = E
	bf = fN
	bg = 0
	bh = zJ
	bi = aW
	bj = z
	goto n
mD:
	zz = 0
	zA = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if zz <= zA {
		zB = zA
		goto mE
	}
	cv = 0
	cw = z
	cx = X
	cy = 346
	cz = zz
	goto t
mF:
	zF = m.G5
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	if 1073741823 < zG {
		E = zF
		goto aQ
	}
	zH = m.G5
	*(*int32)(unsafe.Add(a, uint32(zH))) = zG + 1
	E = zH
	goto aQ
aR:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	zZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zZ {
		fO = bJ
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = zZ + 1
	Td = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fO = Td
mJ:
	Te = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[10])))
	Tf = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(Tf)+72))
	if z1 == 0 {
		goto mK
	}
	Tg = m.T0[z1].(func(*base.Module, int32, int32) int32)(m, fO, z0)
	a = m.M
	bK = Tg
mL:
	fP = 352
	kq = 0
	if bK == kq {
		f5 = E
		f6 = bJ
		f7 = z
		f8 = Y
		f9 = fP
		ga = kq
		goto Q
	}
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[84])))
	dL = Fn7867(m, bK, Tj)
	a = m.M
	if dL == 0 {
		a7 = E
		a8 = bJ
		a9 = bK
		ba = z
		am = Y
		bb = fP
		bc = kq
		goto j
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < z2 {
		goto eu
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = z3
	if z3 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	z4 = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Tk
	Tl = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dL
	z5 = 0
	Tm = m.Env.PyObject_VectorcallMethod(m, Tl, b+176, int32(-2147483645), z5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Tm
	Fn7806(m, bJ)
	a = m.M
	z6 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < z6 {
		goto ev
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = z7
	if z7 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ev:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dM == 0 {
		nf = E
		ng = z5
		nh = z
		ni = Y
		nj = fP
		goto ac
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < z8 {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = z8 + 1
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dM
	z9 = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Tn
	Aa = 0
	To = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[87])))
	Tp = m.Env.PyObject_VectorcallMethod(m, To, b+176, int32(-2147483646), Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Tp
	Fn7806(m, dM)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Ab = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < Ab {
		goto ew
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = Ac
	if Ac != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
ew:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Ad
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Tq == Ad {
		nf = E
		ng = Aa
		nh = z
		ni = Y
		nj = fP
		goto ac
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Ts = m.G32
	if Tr == Ts {
		goto mN
	}
	Ai = -2147483648
	cl = z
	fQ = 0
	Aj = jr
mO:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Tt
	Tu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Tu
	Tv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Tv
	Tw = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dN
	if dN == 0 {
		Aw = E
		Ax = cl
		Ay = Y
		Az = fQ
		goto mP
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Ak {
		Al = dN
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = Ak + 1
	Tx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Al = Tx
mQ:
	Ty = m.Env.PyObject_Vectorcall(m, cl, Aj, Ai, Al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Ty
	Fn7806(m, fQ)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Am {
		goto ex
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = An
	if An != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ex:
	Ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Ao {
		goto ey
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Ap
	if Ap != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ey:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Aq = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < Aq {
		goto ez
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = Ar
	if Ar != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	As = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < As {
		goto eA
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = At
	if At != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	Au = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Au {
		goto eB
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Av
	if Av != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eB:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if kw != 0 {
		goto mR
	}
	fR = 0
	Aw = fR
	Ax = fR
	Ay = fR
	Az = fR
mP:
	cv = Aw
	cw = Ax
	cx = Ay
	cy = 343
	cz = Az
	goto t
mG:
	zW = m.G5
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	if 1073741823 < zX {
		Y = zW
		goto aR
	}
	zY = m.G5
	*(*int32)(unsafe.Add(a, uint32(zY))) = zX + 1
	Y = zY
	goto aR
mI:
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[89])))
	ko = Fn7822(m, S8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ko
	if ko == 0 {
		bd = l1
		be = E
		bf = fN
		bg = bH
		bh = zJ
		bi = aW
		bj = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ko
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	zK = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S9
	bI = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[91])))
	if bI != 0 {
		goto mS
	}
	zU = bH
	zV = aW
mT:
	bd = l1
	be = E
	bf = fN
	bg = zU
	bh = 347
	bi = zV
	bj = z
	goto n
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	Y = zT
	goto aR
mS:
	zL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zL {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = zL + 1
mV:
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[92])))
	Tc = m.Env.PyObject_VectorcallMethod(m, Tb, b+176, int32(-2147483646), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Tc
	Fn7806(m, aW)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zM {
		goto eC
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zN
	if zN != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eC:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+272))
	zO = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < zO {
		goto eD
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = zP
	if zP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
eD:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = zQ
	zR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zR {
		goto eE
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zS
	if zS != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eE:
	zT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if zT != 0 {
		goto mU
	}
	zU = zQ
	zV = 0
	goto mT
mK:
	Th = m.Env.PyObject_GetAttr(m, fO, z0)
	a = m.M
	bK = Th
	goto mL
mN:
	ks = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Ae = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < Ae {
		goto mW
	}
	*(*int32)(unsafe.Add(a, uint32(kt))) = Ae + 1
mW:
	Af = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < Af {
		goto mX
	}
	*(*int32)(unsafe.Add(a, uint32(ks))) = Af + 1
mX:
	Ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Ag {
		goto eF
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Ah
	if Ah != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
eF:
	Ai = 1
	cl = ks
	fQ = kt
	Aj = b + 176
	goto mO
mR:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kw
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dO
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	TB = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[17])))
	TC = m.Env.PyObject_SetItem(m, TA, TB, kw)
	a = m.M
	if !(dO <= TC) {
		n = l0
		o = l1
		p = b
		q = dO
		r = 0
		s = 356
		goto c
	}
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[14])))
	dP = Fn7822(m, TE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dP
	AA = 357
	if dP == 0 {
		t = l1
		u = dO
		v = AA
		goto d
	}
	TF = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[20])))
	TG = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	AC = *(*int32)(unsafe.Add(a, uint32(TG)+72))
	if AC == 0 {
		goto mY
	}
	TH = m.T0[AC].(func(*base.Module, int32, int32) int32)(m, dP, AB)
	a = m.M
	kx = TH
mZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kx
	if kx == 0 {
		t = l1
		u = dO
		v = AA
		goto d
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AD = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < AD {
		goto eG
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = AE
	if AE != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
eG:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	fS = 358
	TJ = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[14])))
	aX = Fn7822(m, TK)
	a = m.M
	if aX == dQ {
		nl = fS
		nm = dQ
		goto aa
	}
	TL = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[21])))
	TM = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	AG = *(*int32)(unsafe.Add(a, uint32(TM)+72))
	if AG == 0 {
		goto m0
	}
	TN = m.T0[AG].(func(*base.Module, int32, int32) int32)(m, aX, AF)
	a = m.M
	ae = TN
m1:
	if ae == 0 {
		m5 = aX
		m6 = fS
		m7 = dQ
		goto af
	}
	AH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < AH {
		goto eH
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = AI
	if AI != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
eH:
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[22])))
	dR = Fn7822(m, TQ)
	a = m.M
	if dR == 0 {
		an = ae
		ao = fS
		ap = dQ
		goto f
	}
	TR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	TS = m.G32
	if TR == TS {
		goto m2
	}
	dS = ae
	kB = 0
	AN = -2147483646
	AO = V
m3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kB
	TT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = TT
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dR
	TU = Fn7829(m, dS, AO, AN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = TU
	Fn7806(m, kB)
	a = m.M
	AP = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < AP {
		goto eI
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = AQ
	if AQ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eI:
	AR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < AR {
		goto eJ
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = AS
	if AS != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eJ:
	TV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if TV == 0 {
		gU = l1
		gV = fS
		goto H
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	TW = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	TX = m.G32
	if TW == TX {
		goto m4
	}
	fT = -2147483647
	dU = 0
	fU = V
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dU
	TY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = TY
	TZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	T1 = Fn7829(m, TZ, fU, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = T1
	Fn7806(m, dU)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AX = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < AX {
		goto eK
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = AY
	if AY != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
eK:
	AZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = AZ
	kI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	A0 = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < A0 {
		goto eL
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = A1
	if A1 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if A2 != 0 {
		goto m5
	}
	h = l0
	i = l1
	j = AZ
	g = b
	k = 357
	goto b
mY:
	TI = m.Env.PyObject_GetAttr(m, dP, AB)
	a = m.M
	kx = TI
	goto mZ
m0:
	TO = m.Env.PyObject_GetAttr(m, aX, AF)
	a = m.M
	ae = TO
	goto m1
m2:
	kz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	AJ = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < AJ {
		goto m6
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = AJ + 1
m6:
	AK = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < AK {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = AK + 1
m7:
	AL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < AL {
		goto eM
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = AM
	if AM != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
eM:
	dS = kz
	kB = kA
	AN = 3
	AO = b + 176
	goto m3
m4:
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	AT = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < AT {
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = AT + 1
m8:
	AU = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < AU {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = AU + 1
m9:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kD
	kF = 2
	kG = b + 176
	AV = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < AV {
		fT = kF
		dU = dT
		fU = kG
		goto aS
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = AW
	if AW != 0 {
		fT = kF
		dU = dT
		fU = kG
		goto aS
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	fT = kF
	dU = dT
	fU = kG
	goto aS
m5:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A2
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kJ
	T2 = m.G14
	A3 = *(*int32)(unsafe.Add(a, uint32(T2)))
	if 1073741823 < A3 {
		goto na
	}
	T3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(T3))) = A3 + 1
na:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	T4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = T4
	kK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kK
	if kK == 0 {
		h = l0
		i = l1
		j = kJ
		g = b
		k = 364
		goto b
	}
	A4 = 0
	kL = 364
	A5 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[93])))
	T6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[94])))
	T7 = m.Env.PyDict_SetItem(m, kK, T5, T6)
	a = m.M
	if T7 < A4 {
		t = l1
		u = A4
		v = kL
		goto d
	}
	A6 = m.G1
	A7 = 0
	T8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	T9 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[95])))
	Ua = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[96])))
	Ub = m.Env.PyDict_SetItem(m, T8, T9, Ua)
	a = m.M
	if Ub < A7 {
		t = l1
		u = A7
		v = kL
		goto d
	}
	kM = 0
	dV = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[97])))
	Ud = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[98])))
	Ue = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[16])))
	Uf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[99])))
	fV = Fn7827(m, dV+838060, kM, Uc, c, Ud, Ue, Uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fV
	if fV == kM {
		aj = l1
		ak = kM
		al = kL
		goto g
	}
	Ug = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(fV)+64)) = kN
	A8 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < A8 {
		A9 = fV
		goto nb
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = A8 + 1
	Uh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	A9 = Uh
nb:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(A9)+76)) = kO
	Ba = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = Ba + 1
	kP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Bb = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Bb {
		goto aT
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Bc
	if Bc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
aT:
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Ui
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fW
	kQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kQ
	kR = 401
	if kQ == fW {
		t = l1
		u = fW
		v = kR
		goto d
	}
	Bd = 0
	Be = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[101])))
	Uk = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[102])))
	Ul = m.Env.PyDict_SetItem(m, kQ, Uj, Uk)
	a = m.M
	if Ul < Bd {
		t = l1
		u = Bd
		v = kR
		goto d
	}
	Bf = m.G1
	Bg = 0
	Um = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Un = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[95])))
	Uo = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[96])))
	Up = m.Env.PyDict_SetItem(m, Um, Un, Uo)
	a = m.M
	if Up < Bg {
		aj = l1
		ak = Bg
		al = kR
		goto g
	}
	dW = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[103])))
	Ur = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[98])))
	Us = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	Ut = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[104])))
	kS = Fn7827(m, dW+838076, 8, Uq, c, Ur, Us, Ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kS
	if kS == 0 {
		h = l0
		i = l1
		j = 0
		g = b
		k = 401
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(kS)+76)) = kT
	Bh = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Bh {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = Bh + 1
	kU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Bi = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Bi {
		goto aU
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = Bj
	if Bj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
aU:
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Uu
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kV
	kW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kW
	if kW == 0 {
		h = l0
		i = l1
		j = kV
		g = b
		k = 421
		goto b
	}
	kX = 0
	Bk = 421
	Bl = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[95])))
	Uw = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[102])))
	Ux = m.Env.PyDict_SetItem(m, kW, Uv, Uw)
	a = m.M
	if Ux < kX {
		t = l1
		u = kX
		v = Bk
		goto d
	}
	dX = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[105])))
	Uz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[98])))
	UA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	UB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[106])))
	kY = Fn7827(m, dX+838092, 8, Uy, c, Uz, UA, UB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kY
	if kY == 0 {
		t = l1
		u = kX
		v = Bk
		goto d
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(kY)+76)) = kZ
	Bm = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Bm {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Bm + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Bn = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < Bn {
		goto aV
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = Bo
	if Bo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
aV:
	UC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = UC
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fX
	UD = *(*int32)(unsafe.Add(a, uint32(c)+120))
	UE = m.G5
	if UD == UE {
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[32])))
	aY = Fn7822(m, UG)
	a = m.M
	if aY != 0 {
		goto nd
	}
	n = l0
	o = l1
	p = b
	q = fX
	r = 0
	s = 429
	goto c
eN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k7
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k8
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[107])))
	cm = Fn8001(m, k7, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cm
	if cm == k8 {
		goto o
	}
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BM
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U1 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[108])))
	a1 = Fn8001(m, U0, U1)
	a = m.M
	if a1 == BM {
		goto eO
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	U3 = m.G32
	if U2 == U3 {
		goto ne
	}
	d2 = a1
	BR = -2147483648
	BS = V
nf:
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = BT
	U4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U4
	U5 = Fn7829(m, d2, BS, BR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = U5
	U6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, U6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BT
	BU = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < BU {
		goto eP
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = BV
	if BV != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
eP:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if f2 == 0 {
		goto eO
	}
	BW = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < BW {
		goto eQ
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = BX
	if BX != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	Fn7983(m, l1, b+252, b+256, b+260)
	a = m.M
	Fn7983(m, l1, b+264, b+268, b+236)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	BY = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < BY {
		BZ = lb
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = BY + 1
	U7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	BZ = U7
ng:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BZ
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	U8 = m.G26
	if d3 == U8 {
		goto eR
	}
	U9 = m.G14
	if d3 == U9 {
		goto eR
	}
	Va = m.G5
	if d3 != Va {
		goto nh
	}
eR:
	Vb = m.G26
	B4 = base.B2i32(d3 == Vb)
ni:
	if B4 == 0 {
		goto nj
	}
	B5 = c + 100
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	if B7 < 1073741824 {
		Ca = B7
		Cb = B6
		Cc = B5
		goto eS
	}
	ld = B5
eT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Vc = m.G26
	d5 = *(*int32)(unsafe.Add(a, uint32(ld)))
	if d4 == Vc {
		goto eU
	}
	Vd = m.G14
	if d4 == Vd {
		goto eU
	}
	Ve = m.G5
	if d4 != Ve {
		goto nk
	}
eU:
	Vf = m.G26
	Ce = base.B2i32(d4 == Vf)
nl:
	if Ce == 0 {
		goto nm
	}
	Cf = c + 116
	Cg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	if Ch < 1073741824 {
		Ck = Cg
		Cl = Cf
		Cm = Ch
		goto eV
	}
	lf = Cf
eW:
	Vg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Vg
	lg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Vh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	Vi = m.G32
	if Vh == Vi {
		goto nn
	}
	f3 = -2147483645
	d7 = 0
	f4 = jr
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	Vj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Vj
	Vk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Vk
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d5
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Vm = Fn7829(m, Vl, f4, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Vm
	Fn7806(m, d7)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Cr {
		goto eX
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Cs
	if Cs != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
eX:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Ct = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < Ct {
		goto eY
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = Cu
	if Cu != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
eY:
	Cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Cv
	lm = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Cw = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Cw {
		goto eZ
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Cx
	if Cx != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eZ:
	Cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Cy
	Cz = 441
	CA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if CA == Cy {
		cq = Cz
		d8 = Cv
		goto u
	}
	CB = Fn7989(m, l0, CA, b+280)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(b)+240))
	CC = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < CC {
		goto e0
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = CD
	if CD != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
e0:
	CE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = CE
	if CB == 1 {
		goto no
	}
	if CB != 0 {
		cq = Cz
		d8 = CE
		goto u
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+280))
	CF = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < CF {
		goto e1
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = CG
	if CG != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ej = Vn
	goto by
nc:
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[109])))
	a0 = Fn7822(m, UT)
	a = m.M
	if a0 != 0 {
		goto np
	}
	n = l0
	o = l1
	p = b
	q = fX
	r = 0
	s = 436
	goto c
nd:
	UH = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[110])))
	UI = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(UI)+72))
	if Bq == 0 {
		goto nq
	}
	UJ = m.T0[Bq].(func(*base.Module, int32, int32) int32)(m, aY, Bp)
	a = m.M
	ay = UJ
nr:
	if ay != 0 {
		goto ns
	}
	Br = 0
	ex = Br
	ey = Br
	ez = 429
	eA = aY
	goto s
nq:
	UK = m.Env.PyObject_GetAttr(m, aY, Bp)
	a = m.M
	ay = UK
	goto nr
ns:
	Bs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Bs {
		goto e2
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Bt
	if Bt != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
e2:
	UL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	UM = m.G32
	if UL == UM {
		goto nt
	}
	aZ = ay
	fY = -2147483647
	fZ = jr
aX:
	UN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = UN
	UO = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = UO
	k4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k4
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k4
	UP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[111])))
	if bL == 0 {
		BE = aZ
		goto nu
	}
	By = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < By {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = By + 1
nv:
	UQ = m.Env.PyObject_Vectorcall(m, aZ, fZ, fY, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = UQ
	UR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7806(m, UR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	Bz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Bz {
		goto e3
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = BA
	if BA != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e3:
	BB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < BB {
		goto e4
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = BC
	if BC != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
e4:
	BD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if BD != 0 {
		k7 = BD
		goto eN
	}
	BE = 0
nu:
	n = l0
	o = l1
	p = b
	q = BE
	r = 0
	s = 429
	goto c
nt:
	k1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = k1
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	Bu = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < Bu {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = Bu + 1
nw:
	Bv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Bv {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = Bv + 1
nx:
	k2 = 2
	k3 = b + 176
	Bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Bw {
		aZ = dY
		fY = k2
		fZ = k3
		goto aX
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Bx
	if Bx != 0 {
		aZ = dY
		fY = k2
		fZ = k3
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aZ = dY
	fY = k2
	fZ = k3
	goto aX
np:
	UU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	UV = m.G32
	if UU == UV {
		goto ny
	}
	bM = a0
	d1 = 0
	f0 = -2147483648
	f1 = V
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	UW = Fn7829(m, bM, f1, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = UW
	Fn7806(m, d1)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < BJ {
		goto e5
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = BK
	if BK != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
e5:
	BL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if BL != 0 {
		k7 = BL
		goto eN
	}
	h = l0
	i = l1
	j = 0
	g = b
	k = 436
	goto b
ny:
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	BF = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < BF {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = BF + 1
nz:
	BG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < BG {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = BG + 1
nA:
	k5 = 1
	k6 = b + 176
	BH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < BH {
		bM = dZ
		d1 = d0
		f0 = k5
		f1 = k6
		goto aY
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = BI
	if BI != 0 {
		bM = dZ
		d1 = d0
		f0 = k5
		f1 = k6
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bM = dZ
	d1 = d0
	f0 = k5
	f1 = k6
	goto aY
eO:
	B2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < B2 {
		goto o
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = B3
	if B3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto o
ne:
	k9 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	BN = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < BN {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = BN + 1
nB:
	BO = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < BO {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = BO + 1
nC:
	BP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < BP {
		goto e6
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = BQ
	if BQ != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
e6:
	d2 = la
	BR = 1
	BS = b + 176
	goto nf
nh:
	B0 = 0
	B1 = m.Env.PyObject_IsTrue(m, d3)
	a = m.M
	if B0 <= B1 {
		B4 = B1
		goto ni
	}
	cq = 443
	d8 = B0
	goto u
eS:
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Ca + 1
	ld = Cc
	goto eT
nj:
	lc = c + 160
	B8 = *(*int32)(unsafe.Add(a, uint32(lc)))
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	if 1073741823 < B9 {
		ld = lc
		goto eT
	}
	Ca = B9
	Cb = B8
	Cc = lc
	goto eS
nk:
	Cd = m.Env.PyObject_IsTrue(m, d4)
	a = m.M
	if 0 <= Cd {
		Ce = Cd
		goto nl
	}
	cq = 444
	d8 = d5
	goto u
eV:
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm + 1
	lf = Cl
	goto eW
nm:
	le = c + 164
	Ci = *(*int32)(unsafe.Add(a, uint32(le)))
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	if 1073741823 < Cj {
		lf = le
		goto eW
	}
	Ck = Ci
	Cl = le
	Cm = Cj
	goto eV
nn:
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	Cn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Cn {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = Cn + 1
nD:
	Co = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < Co {
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = Co + 1
nE:
	li = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lh
	lj = 4
	lk = b + 176
	Cp = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Cp {
		f3 = lj
		d7 = d6
		f4 = lk
		goto aW
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Cq
	if Cq != 0 {
		f3 = lj
		d7 = d6
		f4 = lk
		goto aW
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
	f3 = lj
	d7 = d6
	f4 = lk
	goto aW
no:
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Vo
	Vp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Vp
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = Vq
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = Vr
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cm
	Vs = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Vs
	Vt = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Vt
	Fn7853(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	eF = b
	goto D
k2:
	CM = 107829
	goto k3
kN:
	Vy = m.G26
	if az == Vy {
		goto e7
	}
	Vz = m.G14
	if az == Vz {
		goto e7
	}
	VA = m.G5
	if az != VA {
		goto nF
	}
e7:
	VB = m.G26
	lx = base.B2i32(az == VB)
nG:
	CR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < CR {
		goto e8
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = CS
	if CS != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
e8:
	CT = 0
	if lx < CT {
		an = CT
		ao = CQ
		ap = H
		goto f
	}
	CU = lx
	goto dx
nF:
	VC = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	lx = VC
	goto nG
e9:
	lJ = DD
	lK = 0
	lL = DE
	lM = DF
	goto bD
aZ:
	DD = lH
	DE = lI
	DF = 0
	goto e9
am:
	lH = lG
	lI = 0
	goto aZ
gg:
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	CZ = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < CZ {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(lA))) = CZ + 1
nH:
	C0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < C0 {
		goto nI
	}
	*(*int32)(unsafe.Add(a, uint32(lz))) = C0 + 1
nI:
	C1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < C1 {
		goto fa
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = C2
	if C2 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
fa:
	cr = lz
	C3 = b + 176
	C4 = 1
	gb = lA
	goto gh
gk:
	Dd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Dd {
		goto fb
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = De
	if De != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
fb:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+52))
	VZ = m.G26
	if ea == VZ {
		goto fc
	}
	V0 = m.G14
	if ea == V0 {
		goto fc
	}
	V1 = m.G5
	if ea != V1 {
		goto nJ
	}
fc:
	V2 = m.G26
	Dh = base.B2i32(ea == V2)
nK:
	if Dh == 0 {
		goto fd
	}
	lB = 450
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[112])))
	a3 = Fn7822(m, V4)
	a = m.M
	if a3 == 0 {
		lG = lB
		goto am
	}
	V5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	V6 = m.G32
	if V5 == V6 {
		goto nL
	}
	Dm = b + 180
	Dn = -2147483647
	eb = a3
	lE = 0
nM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lE
	V7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V7
	af = Fn7829(m, eb, Dm, Dn)
	a = m.M
	Fn7806(m, lE)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < Do {
		goto fe
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = Dp
	if Dp != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
fe:
	if af == 0 {
		lG = lB
		goto am
	}
	V8 = m.G26
	if af == V8 {
		goto ff
	}
	V9 = m.G14
	if af == V9 {
		goto ff
	}
	Wa = m.G5
	if af != Wa {
		goto nN
	}
ff:
	Wb = m.G26
	Ds = base.B2i32(af == Wb)
nO:
	Dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Dt {
		goto fg
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Du
	if Du != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
fg:
	if Ds == 0 {
		goto fd
	}
	Dv = m.G5
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	if 1073741823 < Dw {
		a4 = Dv
		goto a0
	}
	Dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dx))) = Dw + 1
	a4 = Dx
a0:
	Wd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gd = Fn8002(m, Wd, a4)
	a = m.M
	if gd != 0 {
		goto nP
	}
	DD = 448
	DE = 0
	DF = a4
	goto e9
nJ:
	Df = 0
	Dg = m.Env.PyObject_IsTrue(m, ea)
	a = m.M
	if Df <= Dg {
		Dh = Dg
		goto nK
	}
	lH = 450
	lI = Df
	goto aZ
fd:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Dy = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Dy {
		a4 = lF
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = Dy + 1
	Wc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = Wc
	goto a0
nL:
	lC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Di = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Di {
		goto nQ
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = Di + 1
nQ:
	Dj = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Dj {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = Dj + 1
nR:
	Dk = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Dk {
		goto fh
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Dl
	if Dl != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fh:
	Dm = b + 176
	Dn = 2
	eb = lC
	lE = lD
	goto nM
nN:
	Dq = 0
	Dr = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if Dq <= Dr {
		Ds = Dr
		goto nO
	}
	lJ = lB
	lK = af
	lL = Dq
	lM = 0
	goto bD
nP:
	Dz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Dz {
		goto fi
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = DA
	if DA != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
fi:
	DB = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < DB {
		goto fj
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = DC
	if DC != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
fj:
	We = m.Env.PyThreadState_Get(m)
	a = m.M
	Wf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Wg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Wh = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn7860(m, We, Wf, Wg, Wh)
	a = m.M
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	lH = 453
	lI = ge
	goto aZ
fk:
	Eb = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(Ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Eb + 48346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = WX
	WY = m.G16
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)))
	W0 = m.Env.PyErr_Format(m, WZ, Eb+29047, b)
	a = m.M
	eh = D9
	goto I
bF:
	WR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	WS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	WT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn7985(m, bP, WR, WS, WT)
	a = m.M
	WU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	WV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	WW = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn7860(m, bP, WU, WV, WW)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	Z = bP
	a5 = DJ
	goto k
gl:
	DK = m.Env.PyObject_IsTrue(m, ee)
	a = m.M
	if 0 <= DK {
		DL = DK
		goto gm
	}
	eh = 458
	goto I
gn:
	WB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if WB == 0 {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	WC = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = WD
	WE = m.G72
	WF = *(*int32)(unsafe.Add(a, uint32(WE)))
	gg = Fn7829(m, WF, b+180, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gg
	if gg != 0 {
		goto nT
	}
	eh = 459
	goto I
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lU
	D2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D2
	D3 = lU
	goto gq
nS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	WJ = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = WK
	WL = m.G6
	WM = *(*int32)(unsafe.Add(a, uint32(WL)))
	gj = Fn7829(m, WM, b+180, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gj
	if gj != 0 {
		goto nU
	}
	eh = 461
	goto I
nT:
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	WG = m.G20
	gi = *(*int32)(unsafe.Add(a, uint32(WG)))
	DO = 1
	if gh == gi {
		ef = DO
		goto z
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gh)+172))
	if lO == 0 {
		goto nV
	}
	DP = 0
	DQ = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	if DQ < 1 {
		ef = DP
		goto z
	}
	lP = lO + 16
	DR = DQ
nW:
	WH = *(*int32)(unsafe.Add(a, uint32(lP)))
	if WH == gi {
		goto nX
	}
	DS = DR + -1
	if DS == 0 {
		ef = DP
		goto z
	}
	lP = lP + 4
	DR = DS
	goto nW
fm:
	if DU != 0 {
		lU = gg
		goto fl
	}
	D9 = 459
	Ea = gh
	goto fk
z:
	DU = ef
	goto fm
nV:
	lQ = gh
nY:
	if lQ == 0 {
		goto nZ
	}
	DT = *(*int32)(unsafe.Add(a, uint32(lQ)+128))
	if DT != gi {
		lQ = DT
		goto nY
	}
	ef = DO
	goto z
nX:
	DU = 1
	goto fm
nZ:
	WI = m.G23
	ef = base.B2i32(gi == WI)
	goto z
nU:
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	WN = m.G20
	gl = *(*int32)(unsafe.Add(a, uint32(WN)))
	DV = 1
	if gk == gl {
		eg = DV
		goto A
	}
	lR = *(*int32)(unsafe.Add(a, uint32(gk)+172))
	if lR == 0 {
		goto n0
	}
	DW = 0
	DX = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if DX < 1 {
		eg = DW
		goto A
	}
	lS = lR + 16
	DY = DX
n1:
	WO = *(*int32)(unsafe.Add(a, uint32(lS)))
	if WO == gl {
		goto n2
	}
	DZ = DY + -1
	if DZ == 0 {
		eg = DW
		goto A
	}
	lS = lS + 4
	DY = DZ
	goto n1
fn:
	if D1 != 0 {
		lU = gj
		goto fl
	}
	D9 = 461
	Ea = gk
	goto fk
A:
	D1 = eg
	goto fn
n0:
	lT = gk
n3:
	if lT == 0 {
		goto n4
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(lT)+128))
	if D0 != gl {
		lT = D0
		goto n3
	}
	eg = DV
	goto A
n2:
	D1 = 1
	goto fn
n4:
	WP = m.G23
	eg = base.B2i32(gl == WP)
	goto A
gr:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	D5 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < D5 {
		goto fo
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = D6
	if D6 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	D7 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < D7 {
		goto fp
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = D8
	if D8 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	goto bF
bz:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gv == 0 {
		goto a1
	}
	EP = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < EP {
		goto a1
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = EQ
	if EQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
a1:
	ER = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ER
	gw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if gw == ER {
		goto a2
	}
	ES = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < ES {
		goto a2
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ET
	if ET != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
a2:
	EU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = EU
	gx = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if gx == EU {
		goto a3
	}
	EV = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < EV {
		goto a3
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = EW
	if EW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
a3:
	EX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = EX
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bQ == EX {
		A = l1
		goto ag
	}
	XC = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[115])))
	XD = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	EZ = *(*int32)(unsafe.Add(a, uint32(XD)+64))
	if EZ != 0 {
		goto f5
	}
	XE = m.Env.PyObject_Call(m, bQ, EY, int32(0))
	a = m.M
	bR = XE
	goto ah
f8:
	Ek = m.Env.PyObject_IsTrue(m, ek)
	a = m.M
	if 0 <= Ek {
		El = Ek
		goto f9
	}
	Z = l1
	a5 = 458
	goto k
ga:
	Xe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Xe == 0 {
		goto n5
	}
	Eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Eo
	Xf = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Xg
	Xh = m.G72
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)))
	gp = Fn7829(m, Xi, b+180, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gp
	Ep = 459
	if gp == Eo {
		Z = l1
		a5 = Ep
		goto k
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	Xj = m.G20
	gr = *(*int32)(unsafe.Add(a, uint32(Xj)))
	Eq = 1
	if gq == gr {
		el = Eq
		goto B
	}
	lX = *(*int32)(unsafe.Add(a, uint32(gq)+172))
	if lX == 0 {
		goto n6
	}
	Er = 0
	Es = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	if Es < 1 {
		el = Er
		goto B
	}
	lY = lX + 16
	Et = Es
n7:
	Xk = *(*int32)(unsafe.Add(a, uint32(lY)))
	if Xk == gr {
		goto n8
	}
	Eu = Et + -1
	if Eu == 0 {
		el = Er
		goto B
	}
	lY = lY + 4
	Et = Eu
	goto n7
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l6
	EI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = EI
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = EI
	EJ = l6
	goto gc
n5:
	Ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ey
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Xr
	Xs = m.G6
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)))
	gs = Fn7829(m, Xt, b+180, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gs
	Ez = 461
	if gs == Ey {
		Z = l1
		a5 = Ez
		goto k
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Xu = m.G20
	gu = *(*int32)(unsafe.Add(a, uint32(Xu)))
	EA = 1
	if gt == gu {
		em = EA
		goto C
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(gt)+172))
	if l3 == 0 {
		goto n9
	}
	EB = 0
	EC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if EC < 1 {
		em = EB
		goto C
	}
	l4 = l3 + 16
	ED = EC
oa:
	Xv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Xv == gu {
		goto ob
	}
	EE = ED + -1
	if EE == 0 {
		em = EB
		goto C
	}
	l4 = l4 + 4
	ED = EE
	goto oa
fr:
	if Ew != 0 {
		l6 = gp
		goto fq
	}
	Ex = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Ex + 48346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Xm
	Xn = m.G16
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)))
	Xp = m.Env.PyErr_Format(m, Xo, Ex+29047, b+32)
	a = m.M
	Z = l1
	a5 = Ep
	goto k
B:
	Ew = el
	goto fr
n6:
	lZ = gq
oc:
	if lZ == 0 {
		goto od
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(lZ)+128))
	if Ev != gr {
		lZ = Ev
		goto oc
	}
	el = Eq
	goto B
n8:
	Ew = 1
	goto fr
od:
	Xl = m.G23
	el = base.B2i32(gr == Xl)
	goto B
fs:
	if EG != 0 {
		l6 = gs
		goto fq
	}
	EH = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = EH + 48346
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Xx
	Xy = m.G16
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)))
	XA = m.Env.PyErr_Format(m, Xz, EH+29047, b+16)
	a = m.M
	Z = l1
	a5 = Ez
	goto k
C:
	EG = em
	goto fs
n9:
	l5 = gt
oe:
	if l5 == 0 {
		goto of
	}
	EF = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	if EF != gu {
		l5 = EF
		goto oe
	}
	em = EA
	goto C
ob:
	EG = 1
	goto fs
of:
	Xw = m.G23
	em = base.B2i32(gu == Xw)
	goto C
gd:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	EL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < EL {
		goto ft
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = EM
	if EM != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	EN = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < EN {
		goto fu
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = EO
	if EO != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	goto bz
f6:
	XP = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	l9 = XP
	goto f7
f1:
	Yd = m.G5
	Ye = m.Env.PyObject_SetAttr(m, mc, Fe, Yd)
	a = m.M
	Fg = Ye
	goto f2
f3:
	Yf = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[116])))
	me = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Yg = *(*int32)(unsafe.Add(a, uint32(me)+4))
	Fi = *(*int32)(unsafe.Add(a, uint32(Yg)+72))
	if Fi == 0 {
		goto og
	}
	Yh = m.T0[Fi].(func(*base.Module, int32, int32) int32)(m, me, Fh)
	a = m.M
	bS = Yh
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	Fj = 465
	if bS == 0 {
		t = A
		u = md
		v = Fj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bS
	Fk = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Fk {
		Fl = bS
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = Fk + 1
	Yj = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fl = Yj
oi:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Fl
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[117])))
	Ym = m.Env.PyObject_VectorcallMethod(m, Yl, b+176, int32(-2147483647), mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Ym
	gz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if gz == mf {
		goto a4
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Fm {
		goto a4
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Fn
	if Fn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fo = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Fo {
		goto fv
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Fp
	if Fp != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
fv:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mh
	gA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gA == mh {
		aj = A
		ak = mh
		al = Fj
		goto g
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < Fq {
		goto fw
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = Fr
	if Fr != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
fw:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mi
	Fs = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[16])))
	mj = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[14])))
	Yo = *(*int32)(unsafe.Add(a, uint32(mj)+12))
	ep = m.Env.X_PyDict_GetItem_KnownHash(m, Yn, mj, Yo)
	a = m.M
	if ep == mi {
		goto oj
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < Ft {
		goto ok
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = Ft + 1
ok:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	gB = ep
ol:
	Ys = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[15])))
	Yt = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	Fx = *(*int32)(unsafe.Add(a, uint32(Yt)+72))
	if Fx == 0 {
		goto om
	}
	Yu = m.T0[Fx].(func(*base.Module, int32, int32) int32)(m, gB, Fw)
	a = m.M
	aA = Yu
on:
	Fy = 466
	if aA == 0 {
		gU = A
		gV = Fy
		goto H
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fz = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < Fz {
		goto fx
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = FA
	if FA != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	Yw = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Yx = m.G32
	if Yw == Yx {
		goto oo
	}
	FF = b + 180
	eq = aA
	FG = -2147483647
op:
	Yy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Yy
	Yz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Yz
	YA = Fn7829(m, eq, FF, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = YA
	gC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if gC == 0 {
		goto a5
	}
	FH = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < FH {
		goto a5
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = FI
	if FI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
a5:
	FJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = FJ
	FK = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < FK {
		goto fy
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = FL
	if FL != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
fy:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gD == 0 {
		aj = A
		ak = FJ
		al = Fy
		goto g
	}
	FM = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < FM {
		goto fz
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = FN
	if FN != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
fz:
	FO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = FO
	YB = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[23])))
	mo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	YC = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	FQ = *(*int32)(unsafe.Add(a, uint32(YC)+72))
	if FQ == FO {
		goto oq
	}
	YD = m.T0[FQ].(func(*base.Module, int32, int32) int32)(m, mo, FP)
	a = m.M
	ct = YD
or:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ct
	mp = 0
	er = 467
	if ct == mp {
		t = A
		u = mp
		v = er
		goto d
	}
	YF = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[24])))
	YG = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	FS = *(*int32)(unsafe.Add(a, uint32(YG)+64))
	if FS == 0 {
		goto os
	}
	YH = m.G1
	YI = m.Env.Py_EnterRecursiveCall(m, YH+14230)
	a = m.M
	if YI != 0 {
		t = A
		u = mp
		v = er
		goto d
	}
	mq = 0
	FT = m.T0[FS].(func(*base.Module, int32, int32, int32) int32)(m, ct, FR, mq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if FT != 0 {
		gE = FT
		goto fA
	}
	YJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if YJ != 0 {
		t = A
		u = mq
		v = er
		goto d
	}
	YK = m.G1
	YL = m.G24
	YM = *(*int32)(unsafe.Add(a, uint32(YL)))
	m.Env.PyErr_SetString(m, YM, YK+53462)
	a = m.M
	n = l0
	o = A
	p = b
	q = mq
	r = 0
	s = er
	goto c
og:
	Yi = m.Env.PyObject_GetAttr(m, me, Fh)
	a = m.M
	bS = Yi
	goto oh
oj:
	Fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fu == 0 {
		goto fB
	}
	Yp = m.G20
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)))
	Yr = m.Env.PyErr_GivenExceptionMatches(m, Fu, Yq)
	a = m.M
	if Yr != 0 {
		goto ot
	}
	Fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Fv
	h = l0
	i = A
	j = Fv
	g = b
	k = 466
	goto b
fB:
	mk = Fn7833(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mk
	if mk != 0 {
		gB = mk
		goto ol
	}
	h = l0
	i = A
	j = 0
	g = b
	k = 466
	goto b
ot:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fB
om:
	Yv = m.Env.PyObject_GetAttr(m, gB, Fw)
	a = m.M
	aA = Yv
	goto on
oo:
	mm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	FB = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < FB {
		goto ou
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = FB + 1
ou:
	FC = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < FC {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(mn))) = FC + 1
ov:
	FD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < FD {
		goto fC
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = FE
	if FE != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fC:
	FF = b + 176
	eq = mn
	FG = 2
	goto op
oq:
	YE = m.Env.PyObject_GetAttr(m, mo, FP)
	a = m.M
	ct = YE
	goto or
fA:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+240))
	FV = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < FV {
		goto fD
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = FW
	if FW != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	FX = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < FX {
		goto fE
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = FY
	if FY != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
fE:
	YN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	YO = m.G5
	if YN == YO {
		goto T
	}
	FZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = FZ
	F0 = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[16])))
	mt = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[14])))
	YQ = *(*int32)(unsafe.Add(a, uint32(mt)+12))
	es = m.Env.X_PyDict_GetItem_KnownHash(m, YP, mt, YQ)
	a = m.M
	if es == FZ {
		goto ow
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < F1 {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = F1 + 1
ox:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = es
	gF = es
oy:
	YU = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[15])))
	YV = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	F6 = *(*int32)(unsafe.Add(a, uint32(YV)+72))
	if F6 == 0 {
		goto oz
	}
	YW = m.T0[F6].(func(*base.Module, int32, int32) int32)(m, gF, F5)
	a = m.M
	mv = YW
oA:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mv
	F7 = 469
	if mv != 0 {
		goto oB
	}
	h = l0
	i = A
	j = 0
	g = b
	k = F7
	goto b
os:
	mr = 0
	FU = m.Env.PyObject_Call(m, ct, FR, mr)
	a = m.M
	if FU == mr {
		aj = A
		ak = mr
		al = er
		goto g
	}
	gE = FU
	goto fA
T:
	Gm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Gm
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	if 1073741823 < Gn {
		aC = l0
		bl = b
		goto i
	}
	Y3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y3))) = Gn + 1
	aC = l0
	bl = b
	goto i
ow:
	F2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F2 == 0 {
		goto fF
	}
	YR = m.G20
	YS = *(*int32)(unsafe.Add(a, uint32(YR)))
	YT = m.Env.PyErr_GivenExceptionMatches(m, F2, YS)
	a = m.M
	if YT != 0 {
		goto oC
	}
	F3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = F3
	F4 = F3
oD:
	n = l0
	o = A
	p = b
	q = F4
	r = 0
	s = 469
	goto c
fF:
	mu = Fn7833(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mu
	if mu != 0 {
		gF = mu
		goto oy
	}
	F4 = 0
	goto oD
oC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fF
oz:
	YX = m.Env.PyObject_GetAttr(m, gF, F5)
	a = m.M
	mv = YX
	goto oA
oB:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	F8 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < F8 {
		goto fG
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = F9
	if F9 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	YY = *(*int32)(unsafe.Add(a, uint32(mx)+4))
	YZ = m.G32
	if YY == YZ {
		goto oE
	}
	gG = -2147483647
	gH = b + 180
a6:
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y0
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y1
	Y2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gI = Fn7829(m, Y2, gH, gG)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gJ == 0 {
		goto a7
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Ge {
		goto a7
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Gf
	if Gf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
a7:
	Gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Gg
	mD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Gh = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Gh {
		goto fH
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = Gi
	if Gi != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
fH:
	Gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Gj
	if gI == Gj {
		h = l0
		i = A
		j = Gg
		g = b
		k = F7
		goto b
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Gk {
		goto T
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Gl
	if Gl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	goto T
oE:
	my = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(mx)+8))
	Ga = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < Ga {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = Ga + 1
oF:
	Gb = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Gb {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(mz))) = Gb + 1
oG:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mz
	mB = 2
	mC = b + 176
	Gc = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Gc {
		gG = mB
		gH = mC
		goto a6
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = Gd
	if Gd != 0 {
		gG = mB
		gH = mC
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
	gG = mB
	gH = mC
	goto a6
fX:
	Zb = m.G5
	Zc = m.Env.PyObject_SetAttr(m, mE, Go, Zb)
	a = m.M
	Gq = Zc
	goto fY
fZ:
	Zd = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[116])))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Ze = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	Gt = *(*int32)(unsafe.Add(a, uint32(Ze)+72))
	if Gt == 0 {
		goto oH
	}
	Zf = m.T0[Gt].(func(*base.Module, int32, int32) int32)(m, mF, Gs)
	a = m.M
	bU = Zf
oI:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bU
	Gu = 465
	if bU == 0 {
		Hf = Gu
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bU
	Gv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Gv {
		Gw = bU
		goto oJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = Gv + 1
	Zh = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Gw = Zh
oJ:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Gw
	Zi = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(Zi)+uint32(_consts[117])))
	gL = m.Env.PyObject_VectorcallMethod(m, Zj, b+176, int32(-2147483647), gK)
	a = m.M
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn7806(m, Zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gK
	mG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Gx = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < Gx {
		goto fI
	}
	Gy = Gx + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = Gy
	if Gy != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
fI:
	Gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Gz
	if gL == Gz {
		ah = gK
		ai = Gu
		goto h
	}
	GA = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < GA {
		goto fJ
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = GB
	if GB != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
fJ:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gM
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[14])))
	et = Fn7822(m, Zm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = et
	mH = 466
	if et == gM {
		ah = gM
		ai = mH
		goto h
	}
	Zn = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[15])))
	Zo = *(*int32)(unsafe.Add(a, uint32(et)+4))
	GD = *(*int32)(unsafe.Add(a, uint32(Zo)+72))
	if GD == 0 {
		goto oK
	}
	Zp = m.T0[GD].(func(*base.Module, int32, int32) int32)(m, et, GC)
	a = m.M
	mI = Zp
oL:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mI
	if mI == 0 {
		ah = gM
		ai = mH
		goto h
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	GE = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < GE {
		goto fK
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = GF
	if GF != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	mK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Zr = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	Zs = m.G32
	if Zr == Zs {
		goto oM
	}
	gN = -2147483647
	gO = b + 180
a8:
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Zt
	Zu = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Zu
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gP = Fn7829(m, Zv, gO, gN)
	a = m.M
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn7806(m, Zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	GK = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < GK {
		goto fL
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = GL
	if GL != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
fL:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gQ
	if gP == gQ {
		ah = gQ
		ai = mH
		goto h
	}
	GM = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < GM {
		goto fM
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = GN
	if GN != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
fM:
	Zx = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[23])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Zy = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	GP = *(*int32)(unsafe.Add(a, uint32(Zy)+72))
	if GP == 0 {
		goto oN
	}
	Zz = m.T0[GP].(func(*base.Module, int32, int32) int32)(m, mR, GO)
	a = m.M
	bV = Zz
oO:
	GQ = 467
	if bV == 0 {
		ah = gQ
		ai = GQ
		goto h
	}
	ZB = m.G1
	ZC = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[24])))
	GR = Fn7867(m, bV, ZC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = GR
	if GR != 0 {
		goto oP
	}
	ah = bV
	ai = GQ
	goto h
oH:
	Zg = m.Env.PyObject_GetAttr(m, mF, Gs)
	a = m.M
	bU = Zg
	goto oI
oK:
	Zq = m.Env.PyObject_GetAttr(m, et, GC)
	a = m.M
	mI = Zq
	goto oL
oM:
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	GG = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < GG {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(mL))) = GG + 1
oQ:
	GH = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < GH {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(mM))) = GH + 1
oR:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mM
	mO = 2
	mP = b + 176
	GI = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < GI {
		gN = mO
		gO = mP
		goto a8
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = GJ
	if GJ != 0 {
		gN = mO
		gO = mP
		goto a8
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
	gN = mO
	gO = mP
	goto a8
oN:
	ZA = m.Env.PyObject_GetAttr(m, mR, GO)
	a = m.M
	bV = ZA
	goto oO
oP:
	GS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < GS {
		goto fN
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = GT
	if GT != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
fN:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	GU = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < GU {
		goto fO
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = GV
	if GV != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
fO:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mT
	ZD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ZE = m.G5
	if ZD == ZE {
		goto oS
	}
	ZF = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[14])))
	eu = Fn7822(m, ZG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eu
	mU = 469
	if eu == 0 {
		ah = mT
		ai = mU
		goto h
	}
	ZH = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[15])))
	ZI = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(ZI)+72))
	if GX == 0 {
		goto oT
	}
	ZJ = m.T0[GX].(func(*base.Module, int32, int32) int32)(m, eu, GW)
	a = m.M
	mV = ZJ
oU:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mV
	if mV == 0 {
		ah = mT
		ai = mU
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	GY = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < GY {
		goto fP
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = GZ
	if GZ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
fP:
	G2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = G2
	mX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ZL = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	ZM = m.G32
	if ZL == ZM {
		goto oV
	}
	gR = b + 180
	ew = G2
	gS = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ZN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ZN
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ZP = Fn7829(m, ZO, gR, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ZP
	Fn7806(m, ew)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Hb = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Hb {
		goto fQ
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = Hc
	if Hc != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
fQ:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = m3
	gT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if gT == m3 {
		ah = m3
		ai = mU
		goto h
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Hd {
		goto fR
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = He
	if He != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
oS:
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ZR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn7985(m, bT, ZQ, ZR, ZS)
	a = m.M
	ZT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ZV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn7860(m, bT, ZT, ZU, ZV)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	d = bT
	e = bW
	f = 439
	goto a
oT:
	ZK = m.Env.PyObject_GetAttr(m, eu, GW)
	a = m.M
	mV = ZK
	goto oU
oV:
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(mX)+12))
	G3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < G3 {
		goto oW
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = G3 + 1
oW:
	G7 = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < G7 {
		goto oX
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = G7 + 1
oX:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mY
	m0 = 2
	m1 = b + 176
	G8 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < G8 {
		gR = m1
		ew = ev
		gS = m0
		goto a9
	}
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Ha
	if Ha != 0 {
		gR = m1
		ew = ev
		gS = m0
		goto a9
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
	gR = m1
	ew = ev
	gS = m0
	goto a9
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h1, uc, bN, bO, h2, ud, h3, ue, h4, uf, ug, cH, h5, h6, eM, h7 int32
	var h8, cB, uh, dF, h9, fV, bi, ia, cI, ib, cJ, q, as, at, b, ak int32
	var c, U, g, cK, f, J, l, j, n, r, bm, ah, aM, aN, aL, ic int32
	var id, ie, ig, ih, ii, ij, ui, uj, uk, ul, d, ik, il, im, um, un int32
	var cL, fW, in, io, ip, uo, up, uq, ur, us, ut, uu, uv, uw, ux, cM int32
	var iq, ir, is, it, uy, uz, iu, eN, iv, iw, ix, iy, uA, cN, h, iz int32
	var iA, uB, iB, uC, uD, uE, uF, dG, fX, iC, iD, uG, iE, uH, uI, uJ int32
	var uK, uL, iF, uM, iG, uN, dH, uO, iH, iI, iJ, bn, iK, eO, iL, uP int32
	var uQ, uR, uS, uT, uU, uV, uW, iM, iN, iO, eP, iP, uX, uY, iQ, cO int32
	var ai, iR, iS, iT, iU, iV, iW, iX, iY, uZ, u0, u1, u2, al, iZ, u3 int32
	var i0, u4, u5, u6, u7, dI, fY, i1, i2, u8, i3, u9, va, vb, vc, vd int32
	var i4, ve, i5, vf, dJ, i6, bo, vg, vh, vi, vj, vk, fZ, i7, i8, i9 int32
	var f0, f1, f2, eQ, ja, jb, jc, vl, vm, cP, f3, jd, je, jf, vn, vo int32
	var vp, vq, vr, vs, vt, vu, jg, jh, vv, cQ, eR, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, vw, jr, vx, vy, vz, dK, f4, js, jt, vA, ju, vB int32
	var vC, vD, vE, vF, jv, vG, jw, vH, dL, vI, jx, jy, eS, jz, vJ, vK int32
	var vL, jA, vM, vN, vO, dM, f5, jB, jC, vP, jD, vQ, vR, vS, vT, vU int32
	var jE, vV, jF, vW, dN, vX, jG, jH, jI, jJ, jK, bb, vY, vZ, f6, dO int32
	var f7, jL, f8, jM, jN, jO, jP, dP, jQ, jR, f9, ga, gb, v0, v1, gc int32
	var jS, gd, v2, jT, v3, v4, dQ, jU, eT, dR, jV, jW, jX, jY, jZ, j0 int32
	var v5, v6, v7, v8, am, j1, v9, j2, wa, wb, wc, wd, dS, ge, j3, j4 int32
	var we, j5, wf, wg, wh, wi, wj, j6, wk, j7, wl, dT, j8, wm, j9, dU int32
	var ka, kb, kc, wn, wo, cR, gf, kd, ke, kf, wp, wq, wr, ws, wt, wu int32
	var wv, ww, kg, kh, wx, cS, dV, ki, kj, N, kk, bc, wy, wz, gg, dW int32
	var gh, kl, gi, km, kn, ko, kp, dX, kq, kr, gj, gk, gl, wA, wB, gm int32
	var ks, gn, wC, kt, wD, wE, dY, ku, eU, dZ, kv, kw, kx, ky, kz, kA int32
	var wF, wG, wH, wI, an, kB, wJ, kC, wK, wL, wM, wN, d0, gp, kD, kE int32
	var wO, kF, wP, wQ, wR, wS, wT, kG, wU, kH, wV, d1, kI, wW, kJ, d2 int32
	var kK, kL, kM, wX, wY, cT, gq, kN, kO, kP, wZ, w0, w1, w2, w3, w4 int32
	var w5, w6, kQ, kR, w7, cU, d3, kS, kT, cV, gr, kU, bd, e, w8, w9 int32
	var gs, d4, gt, kV, gu, kW, kX, kY, kZ, d5, k0, k1, gv, gw, gx, xa int32
	var xb, gy, k2, gz, xc, k3, xd, xe, d6, k4, eV, d7, k5, k6, k7, k8 int32
	var k9, la, xf, xg, xh, xi, ao, lb, xj, lc, xk, xl, xm, xn, d8, gA int32
	var ld, le, xo, lf, xp, xq, xr, xs, xt, lg, xu, lh, xv, d9, li, xw int32
	var lj, ea, lk, ll, lm, xx, xy, cW, gB, ln, lo, lp, xz, xA, xB, xC int32
	var xD, xE, xF, xG, be, xH, xI, gC, eb, gD, lq, gE, lr, ls, lt, lu int32
	var ec, lv, lw, gF, gG, gH, xJ, xK, gI, lx, ly, xL, lz, lA, lB, xM int32
	var xN, xO, ed, lC, eW, ee, lD, lE, lF, eX, xP, eY, lG, xQ, xR, lH int32
	var gJ, xS, lI, xT, ef, xU, k, lJ, lK, lL, lM, xV, xW, lN, xX, lO int32
	var xY, lP, xZ, x0, a3, x1, lQ, x2, lR, gK, x3, x4, lS, x5, x6, x7 int32
	var x8, lT, lU, eZ, lV, lW, lX, lY, i, lZ, l3, l4, l5, l6, l7, x9 int32
	var ya, yb, yc, ap, cC, l8, yd, l9, ye, yf, yg, yh, eg, gL, ma, mb int32
	var yi, mc, yj, yk, yl, ym, yn, md, yo, me, yp, eh, mf, yq, mg, yr int32
	var ys, yt, yu, yv, e0, mh, mi, e1, yw, yx, ei, gM, mj, mk, ml, mm int32
	var yy, yz, yA, mn, yB, mo, mp, yC, yD, ej, gN, mq, mr, ms, yE, yF int32
	var yG, yH, yI, yJ, yK, yL, mt, mu, mv, mw, mx, yM, cX, gO, my, bp int32
	var mz, mA, bP, p, mB, mC, yN, yO, t, mD, mE, mF, mG, yP, yQ, mH int32
	var gP, cY, yR, mI, yS, ek, yT, bq, mJ, mK, mL, e2, mM, yU, yV, mN int32
	var yW, mO, yX, el, yY, s, mP, mQ, mR, mS, yZ, y0, y1, y2, mT, y3 int32
	var y4, y5, y6, y7, y8, y9, za, zb, zc, mU, cZ, mV, mW, mX, zd, ze int32
	var zf, e3, mY, mZ, cD, zg, zh, aO, m0, m1, m2, c0, zi, m3, m4, zj int32
	var m5, gQ, m6, m7, zk, zl, zm, zn, em, gR, m8, m9, zo, na, nb, nc int32
	var en, gS, nd, ne, e4, zp, nf, ng, nh, zq, zr, zs, gT, zt, zu, ni int32
	var nj, zv, eo, gU, nk, nl, bf, nm, nn, no, zw, gV, gW, ep, np, zx int32
	var zy, gX, zz, zA, nq, zB, nr, zC, zD, zE, zF, bQ, ns, nt, nu, O int32
	var zG, gY, nv, nw, nx, e5, gZ, o, g0, ny, nz, nA, zH, zI, nB, g1 int32
	var zJ, nC, nD, zK, zL, zM, zN, zO, zP, zQ, zR, nE, nF, zS, aP, nG int32
	var nH, nI, nJ, zT, zU, zV, zW, bR, nK, nL, H, nM, nN, nO, nP, nQ int32
	var nR, zX, zY, zZ, z0, bS, cE, nS, u, nT, nU, eq, z1, nV, z2, z3 int32
	var g2, nW, z4, nX, nY, z5, nZ, z6, er, g3, n0, g4, n1, n2, n3, n4 int32
	var es, g5, n5, n6, g6, g7, g8, z7, z8, g9, n7, z9, ha, n8, Aa, n9 int32
	var br, Ab, Ac, Ad, Ae, Af, e6, oa, ob, Ag, Ah, Ai, oc, Aj, Ak, od int32
	var Al, e7, hb, e8, Am, An, hc, oe, Ao, e9, of, Ap, fa, hd, fb, Aq int32
	var og, Ar, he, As, fc, oh, At, oi, Au, fd, hf, fe, oj, Av, ok, Aw int32
	var hg, Ax, ff, ol, Ay, fg, hh, fh, om, Az, AA, hi, AB, fi, on, bs int32
	var AC, AD, AE, AF, AG, fj, oo, op, AH, AI, et, oq, or, bt, AJ, AK int32
	var AL, AM, AN, fk, os, ot, hj, hk, bT, ou, Q, ov, ow, ox, oy, oz int32
	var AO, AP, oA, hl, AQ, oB, oC, AR, AS, AT, AU, AV, AW, AX, AY, oD int32
	var oE, AZ, aQ, oF, oG, oH, oI, oJ, A0, A1, A2, A3, bj, oK, oL, oM int32
	var oN, oO, A4, A5, A6, A7, A8, fl, A9, Ba, K, oP, oQ, oR, oS, oT int32
	var oU, Bb, Bc, Bd, Be, bk, oV, oW, oX, Bf, Bg, Bh, Bi, Bj, hm, Bk int32
	var Bl, P, oY, oZ, o0, Bm, fm, Bn, o1, Bo, o2, Bp, o3, o4, Bq, o5 int32
	var Br, Bs, o6, o7, o8, o9, pa, Bt, pb, Bu, pc, Bv, pd, Bw, Bx, By int32
	var Bz, BA, BB, BC, BD, BE, BF, hn, BG, pe, BH, pf, pg, ph, BI, pi int32
	var pj, pk, BJ, pl, BK, pm, pn, po, BL, pp, BM, pq, pr, ps, BN, pt int32
	var pu, pv, BO, pw, BP, px, BQ, py, BR, BS, BT, BU, BV, BW, BX, BY int32
	var BZ, B0, fn, bl, B1, fo, fp, ho, pz, bg, pA, pB, pC, B2, B3, pD int32
	var hp, B4, pE, pF, B5, B6, B7, B8, B9, Ca, Cb, Cc, pG, pH, Cd, bh int32
	var pI, Ce, pJ, pK, pL, pM, pN, Cf, pO, hq, hr, pP, cF, pQ, Cg, Ch int32
	var Ci, pR, pS, c1, c2, pT, pU, Cj, Ck, fq, pV, pW, pX, pY, pZ, p0 int32
	var fr, p1, p2, p3, Cl, Cm, c3, hs, p4, p5, p6, Cn, Co, Cp, Cq, Cr int32
	var Cs, Ct, Cu, p7, p8, Cv, c4, c5, p9, qa, qb, Cw, Cx, c6, ht, qc int32
	var qd, qe, Cy, Cz, CA, CB, CC, CD, CE, CF, qf, qg, CG, c7, eu, qh int32
	var qi, qj, qk, ql, qm, qn, bU, R, S, T, I, qo, CH, CI, c8, hu int32
	var qp, qq, qr, CJ, CK, CL, CM, CN, CO, CP, CQ, qs, qt, CR, c9, aj int32
	var qu, qv, CS, CT, CU, CV, qw, qx, qy, fs, CW, ft, qz, CX, CY, CZ int32
	var qA, C0, C1, C2, C3, ev, hv, qB, qC, C4, qD, C5, C6, C7, C8, C9 int32
	var qE, Da, qF, Db, ew, Dc, qG, qH, fu, Dd, fv, qI, De, Df, qJ, Dg int32
	var hw, Dh, ex, qK, qL, Di, Dj, Dk, qM, bu, Dl, Dm, hx, hy, qN, qO int32
	var qP, qQ, ey, qR, da, qS, Dn, Do, av, qT, qU, qV, qW, qX, qY, qZ int32
	var au, q0, Dp, q1, Dq, Dr, Ds, Dt, ez, hz, q2, q3, Du, q4, Dv, Dw int32
	var Dx, Dy, Dz, q5, DA, q6, DB, eA, q7, DC, q8, fw, q9, ra, rb, rc int32
	var rd, DD, DE, DF, DG, DH, DI, DJ, db, DK, DL, fx, re, rf, rg, rh int32
	var ri, L, DM, rj, DN, DO, DP, DQ, eB, hA, rk, rl, DR, rm, DS, DT int32
	var DU, DV, DW, rn, DX, ro, DY, eC, rp, rq, DZ, rr, D0, D1, D2, rs int32
	var D3, rt, D4, D5, D6, eD, hB, ru, rv, D7, rw, D8, D9, Ea, Eb, Ec int32
	var rx, Ed, ry, Ee, eE, rz, rA, Ef, rB, fy, rC, rD, rE, rF, Eg, Eh int32
	var fz, rG, rH, rI, aq, hC, Ei, rJ, Ej, Ek, El, Em, En, Eo, Ep, Eq int32
	var Er, Es, Et, fA, bv, rK, Eu, Ev, Ew, rL, rM, bw, rN, rO, rP, rQ int32
	var fB, rR, Ex, Ey, rS, rT, rU, eF, dc, fC, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg int32
	var sh, si, sj, sk, sl, sm, sn, so, sp, fD, fE, fF, fG, sq, sr, ss int32
	var st, hD, hE, hF, hG, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var sX, Ez, hH, EA, eG, sY, sZ, EB, EC, ED, s0, bx, EE, EF, hI, hJ int32
	var s1, s2, s3, s4, eH, dr, s5, s6, by, s7, s8, s9, ta, tb, fH, tc int32
	var EG, EH, td, te, eI, a4, a5, a6, aR, a7, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a8, a9, ba, tf, aw, ax, ar, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, tg, th, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ti, tj, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, tk, tl, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, cG, fT, tm, tn, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, to, fU, v, w, x, y, z, A, B, C, D, E, F, G, tp int32
	var ds, dt, eJ, du, dv, dw, dx, dy, dz, dA, dB, dC, tq, tr, ts, tt int32
	var tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ int32
	var eK, eL int32
	var EI, EJ, tK, tL, EK, EL, tM, tN, EM, EN, tO, tP, EO, EP, tQ, tR int64
	var EQ, ER, tS, tT, ES, ET, tU, tV, EU, EV, tW, tX, EW, EX, EY, tY int64
	var tZ, EZ, E0, t0, t1, E1, E2, t2, t3, E3, E4, t4, t5, E5, E6, t6 int64
	var t7, E7, E8, t8, t9 int64
	var E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, dD, dE, Fj, Fk, Fl, ua float64
	var hZ, Fm, ub, h0, Fn, Fo, Fp, Fq, Fr float64
	_, _, _, _, _, _, _, _ = yv, y7, zc, A8, Bj, BE, BZ, DH
	h1 = 0
	uc = m.G0
	bN = uc - 160
	m.G0 = bN
	bO = m.Env.PyList_New(m, h1)
	a = m.M
	if bO != 0 {
		goto dD
	}
	h2 = m.G1
	Fn8499(m, h2+63973, 110, h2+2696)
	a = m.M
	eK = bN
	eL = h1
J:
	m.G0 = eK + 160
	return eL
dD:
	ud = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[118])))
	ue = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if h4 == 0 {
		goto dE
	}
	uf = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, bO, h3)
	a = m.M
	cH = uf
dF:
	h5 = 0
	if cH != 0 {
		goto dG
	}
	h7 = 111
	h8 = 0
dH:
	cB = 0
	co = bN
	cp = h5
	cq = bO
	cr = cH
	cs = h7
	ct = h8
	cu = cB
	cv = cB
	cw = cB
	cx = cB
	cy = cB
	cz = cB
	cA = cB
k:
	to = m.G1
	Fn8499(m, to+63973, cs, to+2696)
	a = m.M
	ds = co
	dt = cp
	eJ = cq
	du = cr
	dv = ct
	dw = cu
	dx = cv
	dy = cw
	dz = cx
	dA = cy
	dB = cz
	dC = cA
bb:
	tq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < tq {
		goto bc
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = tr
	if tr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bc:
	if du == 0 {
		goto as
	}
	ts = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ts {
		goto as
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = tt
	if tt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
as:
	if dw == 0 {
		goto at
	}
	tu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < tu {
		goto at
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = tv
	if tv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
at:
	if dv == 0 {
		goto au
	}
	tw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < tw {
		goto au
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tx
	if tx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
au:
	if dC == 0 {
		goto av
	}
	ty = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ty {
		goto av
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tz
	if tz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
av:
	if dx == 0 {
		goto aw
	}
	tA = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tA {
		goto aw
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tB
	if tB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aw:
	if dB == 0 {
		goto ax
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < tC {
		goto ax
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = tD
	if tD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ax:
	if dA == 0 {
		goto ay
	}
	tE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < tE {
		goto ay
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = tF
	if tF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ay:
	if dy == 0 {
		goto az
	}
	tG = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < tG {
		goto az
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = tH
	if tH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
az:
	if dz == 0 {
		eK = ds
		eL = dt
		goto J
	}
	tI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < tI {
		eK = ds
		eL = dt
		goto J
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = tJ
	if tJ != 0 {
		eK = ds
		eL = dt
		goto J
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	eK = ds
	eL = dt
	goto J
dE:
	ug = m.Env.PyObject_GetAttr(m, bO, h3)
	a = m.M
	cH = ug
	goto dF
a:
	tp = m.G1
	Fn8499(m, tp+63973, G, tp+2696)
	a = m.M
	ds = v
	dt = 0
	eJ = w
	du = x
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
	dA = D
	dB = E
	dC = F
	goto bb
K:
	v = b
	w = c
	x = g
	y = U
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = bm
	G = fU
	goto a
dI:
	uh = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[119])))
	h9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < h9 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = h9 + 1
dJ:
	fV = m.Env.PyObject_Size(m, l0)
	a = m.M
	if fV != -1 {
		goto dK
	}
	bi = 0
	aw = bN
	ax = bO
	ar = dF
	ay = cH
	az = bi
	aA = bi
	aB = eM
	aC = bi
	aD = bi
	aE = 114
	aF = bi
	aG = bi
	aH = bi
	aI = bi
	aJ = bi
	aK = bi
e:
	tg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tg {
		goto bd
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = th
	if th != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	hK = aw
	hL = ax
	hM = ay
	hN = aA
	hO = aB
	hP = aC
	hQ = aD
	hR = aE
	hS = aF
	hT = aG
	hU = aH
	hV = aI
	hW = aJ
	hX = aK
	hY = az
dL:
	if hY == 0 {
		ca = hK
		cb = hL
		cc = hM
		cd = hN
		ce = hO
		cf = hP
		cg = hQ
		ch = hR
		ci = hS
		cj = hT
		ck = hU
		cl = hV
		cm = hW
		cn = hX
		goto m
	}
	bV = hK
	bW = hL
	bX = hM
	bY = hN
	bZ = hO
	b0 = hP
	b1 = hQ
	b2 = hR
	b3 = hS
	b4 = hT
	b5 = hU
	b6 = hV
	b7 = hW
	b8 = hX
	b9 = hY
s:
	ti = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ti {
		ca = bV
		cb = bW
		cc = bX
		cd = bY
		ce = bZ
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		cl = b6
		cm = b7
		cn = b8
		goto m
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tj
	if tj != 0 {
		ca = bV
		cb = bW
		cc = bX
		cd = bY
		ce = bZ
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		cl = b6
		cm = b7
		cn = b8
		goto m
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	ca = bV
	cb = bW
	cc = bX
	cd = bY
	ce = bZ
	cf = b0
	cg = b1
	ch = b2
	ci = b3
	cj = b4
	ck = b5
	cl = b6
	cm = b7
	cn = b8
m:
	if cl == 0 {
		fI = ca
		fJ = cb
		fK = cc
		fL = cd
		fM = ce
		fN = cf
		fO = cg
		fP = ch
		fQ = ci
		fR = cj
		fS = ck
		cG = cm
		fT = cn
		goto aA
	}
	bz = ca
	bA = cb
	bB = cc
	bC = cd
	bD = ce
	bE = cf
	bF = cg
	bG = ch
	bH = ci
	bI = cj
	bJ = ck
	bK = cl
	bL = cm
	bM = cn
n:
	tk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tk {
		fI = bz
		fJ = bA
		fK = bB
		fL = bC
		fM = bD
		fN = bE
		fO = bF
		fP = bG
		fQ = bH
		fR = bI
		fS = bJ
		cG = bL
		fT = bM
		goto aA
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = tl
	if tl != 0 {
		fI = bz
		fJ = bA
		fK = bB
		fL = bC
		fM = bD
		fN = bE
		fO = bF
		fP = bG
		fQ = bH
		fR = bI
		fS = bJ
		cG = bL
		fT = bM
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	fI = bz
	fJ = bA
	fK = bB
	fL = bC
	fM = bD
	fN = bE
	fO = bF
	fP = bG
	fQ = bH
	fR = bI
	fS = bJ
	cG = bL
	fT = bM
aA:
	if cG == 0 {
		goto aB
	}
	tm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tm {
		goto aB
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tn
	if tn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aB:
	V = fI
	W = fJ
	X = fK
	Y = fL
	Z = fM
	aa = fN
	ab = fT
	ac = fS
	ad = fO
	ae = fP
	af = fQ
	ag = fR
c:
	v = V
	w = W
	x = X
	y = Y
	z = Z
	A = aa
	B = ab
	C = ac
	D = ag
	E = af
	F = ad
	G = ae
	goto a
dG:
	h6 = 0
	eM = m.Env.PyList_New(m, h6)
	a = m.M
	if eM != 0 {
		goto dI
	}
	h7 = 112
	h8 = h6
	goto dH
dK:
	ia = m.Env.PyLong_FromSsize_t(m, fV)
	a = m.M
	if ia == 0 {
		cI = 0
		v = bN
		w = bO
		x = cH
		y = dF
		z = eM
		A = cI
		B = cI
		C = cI
		D = cI
		E = cI
		F = cI
		G = 115
		goto a
	}
	ib = bN + 132
	cJ = 0
	q = l0
	as = l1
	at = l2
	b = bN
	ak = h5
	c = bO
	U = dF
	g = cH
	cK = ia
	f = eM
	J = cJ
	l = cJ
	j = cJ
	n = cJ
	r = cJ
	bm = cJ
	ah = fV
	aM = ib
	aN = ib
	aL = bN + 128 | 4
dM:
	ic = Fn8589(m, U, cK)
	a = m.M
	if 0 <= ic {
		goto dN
	}
	jl = cK
	jm = U
	jn = 0
	jo = bm
	jp = 115
dO:
	jq = 0
	aw = b
	ax = c
	ar = jl
	ay = g
	az = jn
	aA = jm
	aB = f
	aC = J
	aD = jo
	aE = jp
	aF = r
	aG = n
	aH = j
	aI = jq
	aJ = jq
	aK = l
	goto e
dP:
	v = aR
	w = aS
	x = aU
	y = aT
	z = aV
	A = aW
	B = aX
	C = aY
	D = aZ
	E = a0
	F = a1
	G = 115
	goto a
f:
	tf = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if tf != 0 {
		q = a4
		as = a5
		at = a6
		b = aR
		ak = a7
		c = aS
		U = aT
		g = aU
		cK = tf
		f = aV
		J = aW
		l = aX
		j = aY
		n = aZ
		r = a0
		bm = a1
		ah = a2
		aM = a8
		aN = a9
		aL = ba
		goto dM
	}
	goto dP
t:
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = h
	aU = g
	aV = f
	aW = eI
	aX = l
	aY = j
	aZ = n
	a0 = r
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
L:
	sX = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[120])))
	hH = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[121])))
	EA = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	eG = m.Env.X_PyDict_GetItem_KnownHash(m, Ez, hH, EA)
	a = m.M
	if eG == 0 {
		goto dQ
	}
	sY = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sY {
		bx = eG
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = sY + 1
	bx = eG
be:
	EE = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	EF = m.G32
	if EE == EF {
		goto dR
	}
	eH = bx
	dr = 0
	s5 = -2147483647
	s6 = aN
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr
	by = Fn8498(m, eH, s6, s5)
	a = m.M
	if dr == 0 {
		goto aC
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < s7 {
		goto aC
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = s8
	if s8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aC:
	s9 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < s9 {
		goto bf
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = ta
	if ta != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bf:
	if by != 0 {
		goto dT
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 181
	goto a
bg:
	sW = 0
	aw = b
	ax = c
	ar = sU
	ay = g
	az = sV
	aA = h
	aB = f
	aC = h
	aD = d
	aE = 129
	aF = r
	aG = n
	aH = j
	aI = sW
	aJ = sW
	aK = l
	goto e
bh:
	aw = sF
	ax = sG
	ar = sH
	ay = sI
	az = sJ
	aA = sK
	aB = sL
	aC = sM
	aD = sO
	aE = sP
	aF = sQ
	aG = sR
	aH = sS
	aI = sT
	aJ = 0
	aK = sN
	goto e
o:
	sF = dd
	sG = de
	sH = df
	sI = dg
	sJ = dh
	sK = di
	sL = dj
	sM = dk
	sN = dl
	sO = dm
	sP = dn
	sQ = do
	sR = dp
	sS = dq
	sT = 0
	goto bh
bi:
	dd = b
	de = c
	df = sz
	dg = g
	dh = sA
	di = h
	dj = f
	dk = sB
	dl = l
	dm = d
	dn = sC
	do = sD
	dp = sE
	dq = j
	goto o
bj:
	sz = su
	sA = sv
	sB = sw
	sC = sx
	sD = sy
	sE = n
	goto bi
aD:
	su = hD
	sv = hE
	sw = hF
	sx = hG
	sy = r
	goto bj
bk:
	hD = ss
	hE = st
	hF = N
	hG = 131
	goto aD
bl:
	hD = sq
	hE = sr
	hF = e
	hG = 133
	goto aD
M:
	dd = b
	de = c
	df = fD
	dg = g
	dh = 0
	di = h
	dj = f
	dk = fE
	dl = l
	dm = d
	dn = fF
	do = fG
	dp = n
	dq = j
	goto o
bm:
	bz = sc
	bA = sd
	bB = sf
	bC = se
	bD = sg
	bE = sh
	bF = sl
	bG = sm
	bH = sn
	bI = sk
	bJ = sj
	bK = so
	bL = sp
	bM = si
	goto n
bn:
	sc = rY
	sd = rZ
	se = r0
	sf = r1
	sg = r2
	sh = r3
	si = r4
	sj = r5
	sk = r6
	sl = r8
	sm = r9
	sn = r7
	so = sa
	sp = sb
	goto bm
N:
	jH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jH {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jH + 1
dU:
	if J == 0 {
		goto aE
	}
	jI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jI {
		goto aE
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jJ
	if jJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	jK = 129
	bb = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if bb != 0 {
		goto dV
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = h
	B = l
	C = j
	D = n
	E = r
	F = d
	G = jK
	goto a
aF:
	vL = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[122])))
	if d == jA {
		goto N
	}
	vM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vN = m.G33
	if vM != vN {
		goto dW
	}
	vO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if vO != 1 {
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f5 = dM & 32
	jB = int32(uint32(dM)>>2) & 7
	if jB == 1 {
		goto dX
	}
	if jB != 2 {
		goto dY
	}
	if f5 == 0 {
		goto dZ
	}
	if dM&64 != 0 {
		goto d0
	}
	jC = 28
d1:
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(d+jC))))
	dN = vP
O:
	if dN == 91 {
		goto N
	}
	goto L
P:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jy <= eS {
		goto bo
	}
	if eS <= jy>>1 {
		goto bo
	}
	jz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jz {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = jz + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eS + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(vJ+eS<<2))) = at
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = h
	aU = g
	aV = f
	aW = J
	aX = l
	aY = j
	aZ = n
	a0 = r
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
aG:
	vw = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[123])))
	if d == jr {
		goto P
	}
	vx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vy = m.G33
	if vx != vy {
		goto d3
	}
	vz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if vz != 1 {
		goto aF
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f4 = dK & 32
	js = int32(uint32(dK)>>2) & 7
	if js == 1 {
		goto d4
	}
	if js != 2 {
		goto d5
	}
	if f4 == 0 {
		goto d6
	}
	if dK&64 != 0 {
		goto d7
	}
	jt = 28
d8:
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(d+jt))))
	dL = vA
Q:
	if dL == 63 {
		goto P
	}
	goto aF
dN:
	id = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < id {
		goto bp
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ie
	if ie != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bp:
	if ic == 0 {
		goto d9
	}
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+52))
	ii = *(*int32)(unsafe.Add(a, uint32(ig)+56))
	if ii == 0 {
		goto bq
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if ij == 0 {
		goto bq
	}
	ui = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, q, U)
	a = m.M
	d = ui
br:
	if d != 0 {
		goto ea
	}
	fU = 116
	goto K
aH:
	iz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iz {
		goto bs
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iA
	if iA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bs:
	uB = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[124])))
	if d == iB {
		goto aI
	}
	uC = m.G5
	if d == uC {
		goto eb
	}
	uD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uE = m.G33
	if uD != uE {
		goto ec
	}
	uF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uF != 1 {
		goto aG
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fX = dG & 32
	iC = int32(uint32(dG)>>2) & 7
	if iC == 1 {
		goto ed
	}
	if iC != 2 {
		goto ee
	}
	if fX == 0 {
		goto ef
	}
	if dG&64 != 0 {
		goto eg
	}
	iD = 28
eh:
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(d+iD))))
	dH = uG
R:
	if dH == 42 {
		goto aI
	}
	goto aG
u:
	if cN != 0 {
		h = cN
		goto aH
	}
	v = b
	w = c
	x = g
	y = U
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 117
	goto a
ei:
	ix = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if io != 0 {
		goto ej
	}
	iy = ix
ek:
	uA = m.Env.PyLong_FromLong(m, iy+1)
	a = m.M
	cN = uA
	goto u
d9:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[125])))
	if ux == 0 {
		goto bt
	}
	cM = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if cM != 0 {
		goto el
	}
	fU = 182
	goto K
bq:
	if ih == 0 {
		goto em
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	if uj != 0 {
		uk = Fn8590(m, q, U)
		a = m.M
		d = uk
		goto br
	}
em:
	ul = Fn8591(m, q, U)
	a = m.M
	d = ul
	goto br
ea:
	if bm == 0 {
		goto aJ
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ik {
		goto aJ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = il
	if il != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aJ:
	im = *(*int32)(unsafe.Add(a, uint32(U)+4))
	um = m.G27
	un = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[126])))
	if im != um {
		goto en
	}
	fW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fW&1 == 0 {
		goto eo
	}
	in = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < in {
		h = cL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = in + 1
	h = cL
	goto aH
en:
	ut = m.G25
	if im != ut {
		goto ep
	}
	E9 = *(*float64)(unsafe.Add(a, uint32(U)+8))
	uu = m.Env.PyFloat_FromDouble(m, base.F64_add(E9, float64(1)))
	a = m.M
	cN = uu
	goto u
eo:
	io = fW & 2
	ip = int32(uint32(fW) >> 3)
	if ip == 1 {
		goto ei
	}
	if ip != 2 {
		goto eq
	}
	EI = int64(*(*uint32)(unsafe.Add(a, uint32(U)+16)))
	EJ = int64(*(*uint32)(unsafe.Add(a, uint32(U)+12)))
	tK = EI<<30 | EJ
	if io != 0 {
		goto er
	}
	tL = tK
es:
	uo = m.Env.PyLong_FromLongLong(m, tL+1)
	a = m.M
	cN = uo
	goto u
eq:
	up = m.G27
	uq = *(*int32)(unsafe.Add(a, uint32(up)+48))
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, U, cL)
	a = m.M
	cN = us
	goto u
er:
	tL = 0 - tK
	goto es
ep:
	uv = m.Env.PyNumber_Add(m, U, cL)
	a = m.M
	cN = uv
	goto u
bt:
	eN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eN != 0 {
		goto et
	}
	fU = 183
	goto K
el:
	iq = 0
	ir = Fn8592(m, U, cM)
	a = m.M
	if !(iq <= ir) {
		rY = b
		rZ = c
		r0 = U
		r1 = g
		r2 = f
		r3 = J
		r4 = l
		r5 = j
		r6 = n
		r7 = r
		r8 = bm
		r9 = 182
		sa = cM
		sb = iq
		goto bn
	}
	is = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < is {
		goto bu
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = it
	if it != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bu:
	if ir != 0 {
		goto bt
	}
	uy = m.G12
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	iu = 0
	Fn8531(m, uz, iu, iu)
	a = m.M
	fU = 182
	goto K
et:
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iv {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iv + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(eN)+16)) = c
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iw + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(eN)+20)) = f
	ds = b
	dt = eN
	eJ = c
	du = g
	dv = U
	dw = f
	dx = J
	dy = l
	dz = j
	dA = n
	dB = r
	dC = bm
	goto bb
ej:
	iy = 0 - ix
	goto ek
bv:
	iM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iM {
		goto bw
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iN
	if iN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iO <= eP {
		goto bx
	}
	if eP <= iO>>1 {
		goto bx
	}
	iP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iP {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = iP + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eP + 1
	uX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(uX+eP<<2))) = as
ex:
	iQ = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if iQ != 0 {
		goto ey
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 123
	goto a
eb:
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[123])))
	uT = m.G5
	if uS == uT {
		goto P
	}
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[122])))
	uW = m.G5
	if uV != uW {
		goto L
	}
	goto N
aI:
	iI = 120
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iJ == -1 {
		co = b
		cp = ak
		cq = c
		cr = g
		cs = iI
		ct = h
		cu = f
		cv = J
		cw = l
		cx = j
		cy = n
		cz = r
		cA = d
		goto k
	}
	bn = m.Env.PyLong_FromSsize_t(m, iJ)
	a = m.M
	if bn == 0 {
		co = b
		cp = ak
		cq = c
		cr = g
		cs = iI
		ct = h
		cu = f
		cv = J
		cw = l
		cx = j
		cy = n
		cz = r
		cA = d
		goto k
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iK <= eO {
		goto by
	}
	if eO <= iK>>1 {
		goto by
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iL {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iL + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eO + 1
	uP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(uP+eO<<2))) = bn
	goto bv
ec:
	uO = m.Env.PyObject_RichCompare(m, d, iB, int32(2))
	a = m.M
	iH = Fn8593(m, uO)
	a = m.M
	if 0 <= iH {
		goto eA
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 118
	goto a
ee:
	if fX == 0 {
		goto eB
	}
	if dG&64 != 0 {
		goto eC
	}
	iF = 28
eD:
	iG = d + iF
eE:
	uN = *(*int32)(unsafe.Add(a, uint32(iG)))
	dH = uN
	goto R
ef:
	uK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(uK))))
	dH = uL
	goto R
ed:
	if fX == 0 {
		goto eF
	}
	if dG&64 != 0 {
		goto eG
	}
	iE = 28
eH:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(d+iE))))
	dH = uH
	goto R
eg:
	iD = 20
	goto eh
eF:
	uI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(uI))))
	dH = uJ
	goto R
eG:
	iE = 20
	goto eH
eB:
	uM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iG = uM
	goto eE
eC:
	iF = 20
	goto eD
eA:
	if iH == 0 {
		goto aG
	}
	goto aI
by:
	uQ = m.Env.PyList_Append(m, f, bn)
	a = m.M
	if uQ != -1 {
		goto bv
	}
	fD = bn
	fE = J
	fF = 120
	fG = r
	goto M
bx:
	uY = m.Env.PyList_Append(m, c, as)
	a = m.M
	if uY != -1 {
		goto ex
	}
	co = b
	cp = ak
	cq = c
	cr = g
	cs = 121
	ct = h
	cu = f
	cv = J
	cw = l
	cx = j
	cy = n
	cz = r
	cA = d
	goto k
ey:
	cO = iQ
	ai = h
eI:
	iR = 0
	iS = Fn8589(m, ai, cO)
	a = m.M
	if iR <= iS {
		goto eJ
	}
	f0 = cO
	f1 = iR
	f2 = 123
bz:
	jl = f0
	jm = ai
	jn = f1
	jo = d
	jp = f2
	goto dO
eK:
	v = b
	w = c
	x = g
	y = eR
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 123
	goto a
S:
	ja = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ja {
		goto bA
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jb
	if jb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bA:
	if eQ == 0 {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = ai
		aU = g
		aV = f
		aW = J
		aX = l
		aY = j
		aZ = n
		a0 = r
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	vl = m.G27
	vm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[126])))
	if jc != vl {
		goto eL
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if f3&1 == 0 {
		goto eM
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jd {
		eR = cP
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = jd + 1
	eR = cP
bB:
	ji = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ji {
		goto bC
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jj
	if jj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	jk = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if jk != 0 {
		cO = jk
		ai = eR
		goto eI
	}
	goto eK
eJ:
	iT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < iT {
		goto bD
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = iU
	if iU != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bD:
	if iS == 0 {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = ai
		aU = g
		aV = f
		aW = J
		aX = l
		aY = j
		aZ = n
		a0 = r
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	iV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+52))
	iX = *(*int32)(unsafe.Add(a, uint32(iV)+56))
	if iX == 0 {
		goto bE
	}
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	if iY == 0 {
		goto bE
	}
	uZ = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, q, ai)
	a = m.M
	al = uZ
bF:
	if al != 0 {
		goto eN
	}
	v = b
	w = c
	x = g
	y = ai
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 123
	goto a
bE:
	if iW == 0 {
		goto eO
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(iW)+12))
	if u0 != 0 {
		u1 = Fn8590(m, q, ai)
		a = m.M
		al = u1
		goto bF
	}
eO:
	u2 = Fn8591(m, q, ai)
	a = m.M
	al = u2
	goto bF
eN:
	iZ = 1
	u3 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[124])))
	if al == i0 {
		eQ = iZ
		goto S
	}
	u4 = m.G5
	if al == u4 {
		goto bG
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u6 = m.G33
	if u5 != u6 {
		goto eP
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if u7 != 1 {
		goto bG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fY = dI & 32
	i1 = int32(uint32(dI)>>2) & 7
	if i1 == 1 {
		goto eQ
	}
	if i1 != 2 {
		goto eR
	}
	if fY == 0 {
		goto eS
	}
	if dI&64 != 0 {
		goto eT
	}
	i2 = 28
eU:
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(al+i2))))
	dJ = u8
T:
	if dJ == 42 {
		eQ = iZ
		goto S
	}
bG:
	eQ = 0
	goto S
eP:
	i6 = 123
	bo = m.Env.PyObject_RichCompare(m, al, i0, int32(2))
	a = m.M
	if bo != 0 {
		goto eV
	}
	f0 = al
	f1 = 0
	f2 = i6
	goto bz
eR:
	if fY == 0 {
		goto eW
	}
	if dI&64 != 0 {
		goto eX
	}
	i4 = 28
eY:
	i5 = al + i4
eZ:
	vf = *(*int32)(unsafe.Add(a, uint32(i5)))
	dJ = vf
	goto T
eS:
	vc = *(*int32)(unsafe.Add(a, uint32(al)+28))
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(vc))))
	dJ = vd
	goto T
eQ:
	if fY == 0 {
		goto e0
	}
	if dI&64 != 0 {
		goto e1
	}
	i3 = 28
e2:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(al+i3))))
	dJ = u9
	goto T
eT:
	i2 = 20
	goto eU
e0:
	va = *(*int32)(unsafe.Add(a, uint32(al)+28))
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(va))))
	dJ = vb
	goto T
e1:
	i3 = 20
	goto e2
eW:
	ve = *(*int32)(unsafe.Add(a, uint32(al)+28))
	i5 = ve
	goto eZ
eX:
	i4 = 20
	goto eY
eV:
	vg = m.G26
	if bo == vg {
		goto bH
	}
	vh = m.G14
	if bo == vh {
		goto bH
	}
	vi = m.G5
	if bo != vi {
		goto e3
	}
bH:
	vj = m.G26
	fZ = base.B2i32(bo == vj)
e4:
	i7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < i7 {
		goto bI
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i8
	if i8 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bI:
	i9 = 0
	if i9 <= fZ {
		eQ = fZ
		goto S
	}
	f0 = al
	f1 = i9
	f2 = i6
	goto bz
e3:
	vk = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	fZ = vk
	goto e4
v:
	if cQ != 0 {
		eR = cQ
		goto bB
	}
	v = b
	w = c
	x = g
	y = ai
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 124
	goto a
e5:
	jg = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if je != 0 {
		goto e6
	}
	jh = jg
e7:
	vv = m.Env.PyLong_FromLong(m, jh+1)
	a = m.M
	cQ = vv
	goto v
eL:
	vs = m.G25
	if jc != vs {
		goto e8
	}
	Fa = *(*float64)(unsafe.Add(a, uint32(ai)+8))
	vt = m.Env.PyFloat_FromDouble(m, base.F64_add(Fa, float64(1)))
	a = m.M
	cQ = vt
	goto v
eM:
	je = f3 & 2
	jf = int32(uint32(f3) >> 3)
	if jf == 1 {
		goto e5
	}
	if jf != 2 {
		goto e9
	}
	EK = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+16)))
	EL = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+12)))
	tM = EK<<30 | EL
	if je != 0 {
		goto fa
	}
	tN = tM
fb:
	vn = m.Env.PyLong_FromLongLong(m, tN+1)
	a = m.M
	cQ = vn
	goto v
e9:
	vo = m.G27
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+48))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = m.T0[vq].(func(*base.Module, int32, int32) int32)(m, ai, cP)
	a = m.M
	cQ = vr
	goto v
fa:
	tN = 0 - tM
	goto fb
e8:
	vu = m.Env.PyNumber_InPlaceAdd(m, ai, cP)
	a = m.M
	cQ = vu
	goto v
e6:
	jh = 0 - jg
	goto e7
d3:
	vI = m.Env.PyObject_RichCompare(m, d, jr, int32(2))
	a = m.M
	jx = Fn8593(m, vI)
	a = m.M
	if 0 <= jx {
		goto fc
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 125
	goto a
d5:
	if f4 == 0 {
		goto fd
	}
	if dK&64 != 0 {
		goto fe
	}
	jv = 28
ff:
	jw = d + jv
fg:
	vH = *(*int32)(unsafe.Add(a, uint32(jw)))
	dL = vH
	goto Q
d6:
	vE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(vE))))
	dL = vF
	goto Q
d4:
	if f4 == 0 {
		goto fh
	}
	if dK&64 != 0 {
		goto fi
	}
	ju = 28
fj:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(d+ju))))
	dL = vB
	goto Q
d7:
	jt = 20
	goto d8
fh:
	vC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(vC))))
	dL = vD
	goto Q
fi:
	ju = 20
	goto fj
fd:
	vG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jw = vG
	goto fg
fe:
	jv = 20
	goto ff
fc:
	if jx == 0 {
		goto aF
	}
	goto P
bo:
	vK = m.Env.PyList_Append(m, c, at)
	a = m.M
	if vK != -1 {
		eI = J
		goto t
	}
	co = b
	cp = ak
	cq = c
	cr = g
	cs = 126
	ct = h
	cu = f
	cv = J
	cw = l
	cx = j
	cy = n
	cz = r
	cA = d
	goto k
dW:
	vX = m.Env.PyObject_RichCompare(m, d, jA, int32(2))
	a = m.M
	jG = Fn8593(m, vX)
	a = m.M
	if 0 <= jG {
		goto fk
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 127
	goto a
dY:
	if f5 == 0 {
		goto fl
	}
	if dM&64 != 0 {
		goto fm
	}
	jE = 28
fn:
	jF = d + jE
fo:
	vW = *(*int32)(unsafe.Add(a, uint32(jF)))
	dN = vW
	goto O
dZ:
	vT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(vT))))
	dN = vU
	goto O
dX:
	if f5 == 0 {
		goto fp
	}
	if dM&64 != 0 {
		goto fq
	}
	jD = 28
fr:
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+jD))))
	dN = vQ
	goto O
d0:
	jC = 20
	goto d1
fp:
	vR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(vR))))
	dN = vS
	goto O
fq:
	jD = 20
	goto fr
fl:
	vV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jF = vV
	goto fo
fm:
	jE = 20
	goto fn
fk:
	if jG == 0 {
		goto L
	}
	goto N
dV:
	vY = m.G5
	if h == vY {
		goto bJ
	}
	vZ = m.G5
	if bb == vZ {
		goto bJ
	}
	f6 = 0
	if h == bb {
		dR = f6
		goto U
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if dO != f7 {
		goto fs
	}
	dP = int32(uint32(dO) >> 3)
ft:
	if dP == 0 {
		dR = f6
		goto U
	}
	if dP == 1 {
		goto fu
	}
	jQ = dP << 2
	jR = 8
	f9 = dP
	ga = h + jQ + jR
	gb = bb + jQ + jR
fv:
	v0 = *(*int32)(unsafe.Add(a, uint32(ga)))
	v1 = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = v0 - v1
	if uint32(f9) < 2 {
		dQ = gc
		goto bK
	}
	jS = -4
	if gc == 0 {
		f9 = f9 + -1
		ga = ga + jS
		gb = gb + jS
		goto fv
	}
	dQ = gc
bK:
	if dQ == 0 {
		dR = f6
		goto U
	}
	if dO&2 != 0 {
		goto fw
	}
	jU = dQ
fx:
	eT = jU
aK:
	dR = int32(uint32(eT) >> 31)
U:
	jV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jV {
		goto bL
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jW
	if jW != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bL:
	if dR == 0 {
		N = h
		goto w
	}
	jX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+52))
	jZ = *(*int32)(unsafe.Add(a, uint32(jX)+56))
	if jZ == 0 {
		goto bM
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	if j0 == 0 {
		goto bM
	}
	v5 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, q, h)
	a = m.M
	am = v5
bN:
	if am != 0 {
		goto fy
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = h
	B = l
	C = j
	D = n
	E = r
	F = d
	G = jK
	goto a
fu:
	v3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v4 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	dQ = v3 - v4
	goto bK
bJ:
	gd = 0
	v2 = m.Env.PyObject_RichCompare(m, h, bb, gd)
	a = m.M
	jT = Fn8593(m, v2)
	a = m.M
	if gd <= jT {
		dR = jT
		goto U
	}
	sU = bb
	sV = gd
	goto bg
fs:
	jL = 3
	f8 = dO & jL
	jM = f7 & jL
	if !(uint32(f8) <= uint32(jM)) {
		eT = -1
		goto aK
	}
	if !(uint32(jM) <= uint32(f8)) {
		eT = 1
		goto aK
	}
	jN = 3
	jO = int32(uint32(dO) >> (uint(jN) % 32))
	jP = (jO - int32(uint32(f7)>>(uint(jN)%32))) * (1 - f8)
	if jP != 0 {
		eT = jP
		goto aK
	}
	dP = jO
	goto ft
fw:
	jU = 0 - dQ
	goto fx
w:
	kk = 131
	bc = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if bc == 0 {
		v = b
		w = c
		x = g
		y = h
		z = f
		A = N
		B = l
		C = j
		D = n
		E = r
		F = d
		G = kk
		goto a
	}
	wy = m.G5
	if N == wy {
		goto bO
	}
	wz = m.G5
	if bc == wz {
		goto bO
	}
	gg = 0
	if N == bc {
		dZ = gg
		goto V
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if dW != gh {
		goto fz
	}
	dX = int32(uint32(dW) >> 3)
fA:
	if dX == 0 {
		dZ = gg
		goto V
	}
	if dX == 1 {
		goto fB
	}
	kq = dX << 2
	kr = 8
	gj = dX
	gk = N + kq + kr
	gl = bc + kq + kr
fC:
	wA = *(*int32)(unsafe.Add(a, uint32(gk)))
	wB = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = wA - wB
	if uint32(gj) < 2 {
		dY = gm
		goto bP
	}
	ks = -4
	if gm == 0 {
		gj = gj + -1
		gk = gk + ks
		gl = gl + ks
		goto fC
	}
	dY = gm
bP:
	if dY == 0 {
		dZ = gg
		goto V
	}
	if dW&2 != 0 {
		goto fD
	}
	ku = dY
fE:
	eU = ku
aL:
	dZ = int32(uint32(eU) >> 31)
V:
	kv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kv {
		goto bQ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kw
	if kw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bQ:
	if dZ != 0 {
		goto fF
	}
	cV = N
W:
	gr = 133
	kU = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if kU != 0 {
		goto fG
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = cV
	B = l
	C = j
	D = n
	E = r
	F = d
	G = gr
	goto a
bM:
	if jY == 0 {
		goto fH
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	if v6 != 0 {
		v7 = Fn8590(m, q, h)
		a = m.M
		am = v7
		goto bN
	}
fH:
	v8 = Fn8591(m, q, h)
	a = m.M
	am = v8
	goto bN
fy:
	j1 = 1
	v9 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[127])))
	if am == j2 {
		dU = j1
		goto X
	}
	wa = m.G5
	if am != wa {
		goto fI
	}
	dU = 0
X:
	ka = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ka {
		goto bR
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kb
	if kb != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bR:
	if dU == 0 {
		N = h
		goto w
	}
	kc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wn = m.G27
	wo = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[126])))
	if kc != wn {
		goto fJ
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gf&1 == 0 {
		goto fK
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kd {
		dV = cR
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = kd + 1
	dV = cR
bS:
	ki = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ki {
		N = dV
		goto w
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kj
	if kj != 0 {
		N = dV
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	N = dV
	goto w
fI:
	wb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	wc = m.G33
	if wb != wc {
		goto fL
	}
	wd = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if wd != 1 {
		goto fM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ge = dS & 32
	j3 = int32(uint32(dS)>>2) & 7
	if j3 == 1 {
		goto fN
	}
	if j3 != 2 {
		goto fO
	}
	if ge == 0 {
		goto fP
	}
	if dS&64 != 0 {
		goto fQ
	}
	j4 = 28
fR:
	we = int32(*(*uint16)(unsafe.Add(a, uint32(am+j4))))
	dT = we
Y:
	if dT == 33 {
		dU = j1
		goto X
	}
fM:
	dU = 0
	goto X
fL:
	j8 = 0
	wm = m.Env.PyObject_RichCompare(m, am, j2, int32(2))
	a = m.M
	j9 = Fn8593(m, wm)
	a = m.M
	if j9 < j8 {
		sU = am
		sV = j8
		goto bg
	}
	dU = j9
	goto X
fO:
	if ge == 0 {
		goto fS
	}
	if dS&64 != 0 {
		goto fT
	}
	j6 = 28
fU:
	j7 = am + j6
fV:
	wl = *(*int32)(unsafe.Add(a, uint32(j7)))
	dT = wl
	goto Y
fP:
	wi = *(*int32)(unsafe.Add(a, uint32(am)+28))
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(wi))))
	dT = wj
	goto Y
fN:
	if ge == 0 {
		goto fW
	}
	if dS&64 != 0 {
		goto fX
	}
	j5 = 28
fY:
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(am+j5))))
	dT = wf
	goto Y
fQ:
	j4 = 20
	goto fR
fW:
	wg = *(*int32)(unsafe.Add(a, uint32(am)+28))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(wg))))
	dT = wh
	goto Y
fX:
	j5 = 20
	goto fY
fS:
	wk = *(*int32)(unsafe.Add(a, uint32(am)+28))
	j7 = wk
	goto fV
fT:
	j6 = 20
	goto fU
x:
	if cS != 0 {
		dV = cS
		goto bS
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = h
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 130
	goto a
fZ:
	kg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ke != 0 {
		goto f0
	}
	kh = kg
f1:
	wx = m.Env.PyLong_FromLong(m, kh+1)
	a = m.M
	cS = wx
	goto x
fJ:
	wu = m.G25
	if kc != wu {
		goto f2
	}
	Fb = *(*float64)(unsafe.Add(a, uint32(h)+8))
	wv = m.Env.PyFloat_FromDouble(m, base.F64_add(Fb, float64(1)))
	a = m.M
	cS = wv
	goto x
fK:
	ke = gf & 2
	kf = int32(uint32(gf) >> 3)
	if kf == 1 {
		goto fZ
	}
	if kf != 2 {
		goto f3
	}
	EM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	EN = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	tO = EM<<30 | EN
	if ke != 0 {
		goto f4
	}
	tP = tO
f5:
	wp = m.Env.PyLong_FromLongLong(m, tP+1)
	a = m.M
	cS = wp
	goto x
f3:
	wq = m.G27
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+48))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = m.T0[ws].(func(*base.Module, int32, int32) int32)(m, h, cR)
	a = m.M
	cS = wt
	goto x
f4:
	tP = 0 - tO
	goto f5
f2:
	ww = m.Env.PyNumber_Add(m, h, cR)
	a = m.M
	cS = ww
	goto x
f0:
	kh = 0 - kg
	goto f1
fB:
	wD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	wE = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	dY = wD - wE
	goto bP
bO:
	gn = 0
	wC = m.Env.PyObject_RichCompare(m, N, bc, gn)
	a = m.M
	kt = Fn8593(m, wC)
	a = m.M
	if gn <= kt {
		dZ = kt
		goto V
	}
	ss = bc
	st = gn
	goto bk
fz:
	kl = 3
	gi = dW & kl
	km = gh & kl
	if !(uint32(gi) <= uint32(km)) {
		eU = -1
		goto aL
	}
	if !(uint32(km) <= uint32(gi)) {
		eU = 1
		goto aL
	}
	kn = 3
	ko = int32(uint32(dW) >> (uint(kn) % 32))
	kp = (ko - int32(uint32(gh)>>(uint(kn)%32))) * (1 - gi)
	if kp != 0 {
		eU = kp
		goto aL
	}
	dX = ko
	goto fA
fD:
	ku = 0 - dY
	goto fE
fF:
	kx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(kx)+56))
	if kz == 0 {
		goto bT
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if kA == 0 {
		goto bT
	}
	wF = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	an = wF
bU:
	if an == 0 {
		v = b
		w = c
		x = g
		y = h
		z = f
		A = N
		B = l
		C = j
		D = n
		E = r
		F = d
		G = kk
		goto a
	}
	kB = 1
	wJ = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[128])))
	if an == kC {
		d2 = kB
		goto Z
	}
	wK = m.G5
	if an != wK {
		goto f6
	}
	d2 = 0
Z:
	kK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kK {
		goto bV
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kL
	if kL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bV:
	if d2 != 0 {
		goto f7
	}
	cV = N
	goto W
bT:
	if ky == 0 {
		goto f8
	}
	wG = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	if wG != 0 {
		wH = Fn8590(m, q, N)
		a = m.M
		an = wH
		goto bU
	}
f8:
	wI = Fn8591(m, q, N)
	a = m.M
	an = wI
	goto bU
f6:
	wL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	wM = m.G33
	if wL != wM {
		goto f9
	}
	wN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if wN != 1 {
		goto ga
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	gp = d0 & 32
	kD = int32(uint32(d0)>>2) & 7
	if kD == 1 {
		goto gb
	}
	if kD != 2 {
		goto gc
	}
	if gp == 0 {
		goto gd
	}
	if d0&64 != 0 {
		goto ge
	}
	kE = 28
gf:
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(an+kE))))
	d1 = wO
aa:
	if d1 == 93 {
		d2 = kB
		goto Z
	}
ga:
	d2 = 0
	goto Z
f9:
	kI = 0
	wW = m.Env.PyObject_RichCompare(m, an, kC, int32(2))
	a = m.M
	kJ = Fn8593(m, wW)
	a = m.M
	if kJ < kI {
		ss = an
		st = kI
		goto bk
	}
	d2 = kJ
	goto Z
gc:
	if gp == 0 {
		goto gg
	}
	if d0&64 != 0 {
		goto gh
	}
	kG = 28
gi:
	kH = an + kG
gj:
	wV = *(*int32)(unsafe.Add(a, uint32(kH)))
	d1 = wV
	goto aa
gd:
	wS = *(*int32)(unsafe.Add(a, uint32(an)+28))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(wS))))
	d1 = wT
	goto aa
gb:
	if gp == 0 {
		goto gk
	}
	if d0&64 != 0 {
		goto gl
	}
	kF = 28
gm:
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(an+kF))))
	d1 = wP
	goto aa
ge:
	kE = 20
	goto gf
gk:
	wQ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(wQ))))
	d1 = wR
	goto aa
gl:
	kF = 20
	goto gm
gg:
	wU = *(*int32)(unsafe.Add(a, uint32(an)+28))
	kH = wU
	goto gj
gh:
	kG = 20
	goto gi
f7:
	kM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wX = m.G27
	wY = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[126])))
	if kM != wX {
		goto gn
	}
	gq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if gq&1 == 0 {
		goto gp
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kN {
		d3 = cT
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = kN + 1
	d3 = cT
bW:
	kS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kS {
		cV = d3
		goto W
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kT
	if kT != 0 {
		cV = d3
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cV = d3
	goto W
y:
	if cU != 0 {
		d3 = cU
		goto bW
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = N
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 132
	goto a
gq:
	kQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if kO != 0 {
		goto gr
	}
	kR = kQ
gs:
	w7 = m.Env.PyLong_FromLong(m, kR+1)
	a = m.M
	cU = w7
	goto y
gn:
	w4 = m.G25
	if kM != w4 {
		goto gt
	}
	Fc = *(*float64)(unsafe.Add(a, uint32(N)+8))
	w5 = m.Env.PyFloat_FromDouble(m, base.F64_add(Fc, float64(1)))
	a = m.M
	cU = w5
	goto y
gp:
	kO = gq & 2
	kP = int32(uint32(gq) >> 3)
	if kP == 1 {
		goto gq
	}
	if kP != 2 {
		goto gu
	}
	EO = int64(*(*uint32)(unsafe.Add(a, uint32(N)+16)))
	EP = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	tQ = EO<<30 | EP
	if kO != 0 {
		goto gv
	}
	tR = tQ
gw:
	wZ = m.Env.PyLong_FromLongLong(m, tR+1)
	a = m.M
	cU = wZ
	goto y
gu:
	w0 = m.G27
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+48))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.T0[w2].(func(*base.Module, int32, int32) int32)(m, N, cT)
	a = m.M
	cU = w3
	goto y
gv:
	tR = 0 - tQ
	goto gw
gt:
	w6 = m.Env.PyNumber_Add(m, N, cT)
	a = m.M
	cU = w6
	goto y
gr:
	kR = 0 - kQ
	goto gs
fG:
	bd = kU
	e = cV
gx:
	w8 = m.G5
	if e == w8 {
		goto bX
	}
	w9 = m.G5
	if bd == w9 {
		goto bX
	}
	gs = 0
	if e == bd {
		d7 = gs
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if d4 != gt {
		goto gy
	}
	d5 = int32(uint32(d4) >> 3)
gz:
	if d5 == 0 {
		d7 = gs
		goto ab
	}
	if d5 == 1 {
		goto gA
	}
	k0 = d5 << 2
	k1 = 8
	gv = d5
	gw = e + k0 + k1
	gx = bd + k0 + k1
gB:
	xa = *(*int32)(unsafe.Add(a, uint32(gw)))
	xb = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = xa - xb
	if uint32(gv) < 2 {
		d6 = gy
		goto bY
	}
	k2 = -4
	if gy == 0 {
		gv = gv + -1
		gw = gw + k2
		gx = gx + k2
		goto gB
	}
	d6 = gy
bY:
	if d6 == 0 {
		d7 = gs
		goto ab
	}
	if d4&2 != 0 {
		goto gC
	}
	k4 = d6
gD:
	eV = k4
aM:
	d7 = int32(uint32(eV) >> 31)
ab:
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto bZ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bZ:
	if d7 == 0 {
		goto b0
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+52))
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+56))
	if k9 == 0 {
		goto b1
	}
	la = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	if la == 0 {
		goto b1
	}
	xf = m.T0[la].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	ao = xf
b2:
	if ao == 0 {
		v = b
		w = c
		x = g
		y = h
		z = f
		A = e
		B = l
		C = j
		D = n
		E = r
		F = d
		G = gr
		goto a
	}
	lb = 0
	xj = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[128])))
	if ao == lc {
		ea = lb
		goto ac
	}
	xk = m.G5
	if ao != xk {
		goto gE
	}
	ea = 1
ac:
	lk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lk {
		goto b3
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ll
	if ll != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b3:
	if ea == 0 {
		goto b0
	}
	lm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xx = m.G27
	xy = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[126])))
	if lm != xx {
		goto gF
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gB&1 == 0 {
		goto gG
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ln {
		fC = cW
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ln + 1
	fC = cW
b4:
	rV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rV {
		goto b5
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rW
	if rW != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b5:
	rX = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if rX != 0 {
		bd = rX
		e = fC
		goto gx
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = fC
	B = l
	C = j
	D = n
	E = r
	F = d
	G = gr
	goto a
gA:
	xd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	xe = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	d6 = xd - xe
	goto bY
bX:
	gz = 0
	xc = m.Env.PyObject_RichCompare(m, e, bd, gz)
	a = m.M
	k3 = Fn8593(m, xc)
	a = m.M
	if gz <= k3 {
		d7 = k3
		goto ab
	}
	sq = bd
	sr = gz
	goto bl
gy:
	kV = 3
	gu = d4 & kV
	kW = gt & kV
	if !(uint32(gu) <= uint32(kW)) {
		eV = -1
		goto aM
	}
	if !(uint32(kW) <= uint32(gu)) {
		eV = 1
		goto aM
	}
	kX = 3
	kY = int32(uint32(d4) >> (uint(kX) % 32))
	kZ = (kY - int32(uint32(gt)>>(uint(kX)%32))) * (1 - gu)
	if kZ != 0 {
		eV = kZ
		goto aM
	}
	d5 = kY
	goto gz
gC:
	k4 = 0 - d6
	goto gD
z:
	if dc != 0 {
		fC = dc
		goto b4
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 134
	goto a
A:
	lD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lD {
		goto b6
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lE
	if lE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
b6:
	if ee == 0 {
		goto gH
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xP = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[129])))
	if lF <= eX {
		goto b7
	}
	if eX <= lF>>1 {
		goto b7
	}
	lG = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lG {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = lG + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eX + 1
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(xQ+eX<<2))) = eY
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = h
	aU = g
	aV = f
	aW = e
	aX = l
	aY = j
	aZ = n
	a0 = r
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
ad:
	ee = int32(uint32(eW^-1) >> 31)
	goto A
aN:
	if ed == 0 {
		ee = gC
		goto A
	}
	if eb&2 != 0 {
		goto gJ
	}
	lC = ed
gK:
	eW = lC
	goto ad
gL:
	xN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	xO = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ed = xN - xO
	goto aN
gM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lo != 0 {
		goto gN
	}
	lB = lA
gO:
	xM = m.Env.PyLong_FromLong(m, lB+1)
	a = m.M
	dc = xM
	goto z
b0:
	be = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if be != 0 {
		goto gP
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 135
	goto a
b1:
	if k8 == 0 {
		goto gQ
	}
	xg = *(*int32)(unsafe.Add(a, uint32(k8)+12))
	if xg != 0 {
		xh = Fn8590(m, q, e)
		a = m.M
		ao = xh
		goto b2
	}
gQ:
	xi = Fn8591(m, q, e)
	a = m.M
	ao = xi
	goto b2
gE:
	xl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xm = m.G33
	if xl != xm {
		goto gR
	}
	xn = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if xn != 1 {
		goto gS
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gA = d8 & 32
	ld = int32(uint32(d8)>>2) & 7
	if ld == 1 {
		goto gT
	}
	if ld != 2 {
		goto gU
	}
	if gA == 0 {
		goto gV
	}
	if d8&64 != 0 {
		goto gW
	}
	le = 28
gX:
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(ao+le))))
	d9 = xo
ae:
	if d9 == 93 {
		ea = lb
		goto ac
	}
gS:
	ea = 1
	goto ac
gR:
	li = 0
	xw = m.Env.PyObject_RichCompare(m, ao, lc, int32(3))
	a = m.M
	lj = Fn8593(m, xw)
	a = m.M
	if lj < li {
		sq = ao
		sr = li
		goto bl
	}
	ea = lj
	goto ac
gU:
	if gA == 0 {
		goto gY
	}
	if d8&64 != 0 {
		goto gZ
	}
	lg = 28
g0:
	lh = ao + lg
g1:
	xv = *(*int32)(unsafe.Add(a, uint32(lh)))
	d9 = xv
	goto ae
gV:
	xs = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(xs))))
	d9 = xt
	goto ae
gT:
	if gA == 0 {
		goto g2
	}
	if d8&64 != 0 {
		goto g3
	}
	lf = 28
g4:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(ao+lf))))
	d9 = xp
	goto ae
gW:
	le = 20
	goto gX
g2:
	xq = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(xq))))
	d9 = xr
	goto ae
g3:
	lf = 20
	goto g4
gY:
	xu = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	lh = xu
	goto g1
gZ:
	lg = 20
	goto g0
gF:
	xE = m.G25
	if lm != xE {
		goto g5
	}
	Fd = *(*float64)(unsafe.Add(a, uint32(e)+8))
	xF = m.Env.PyFloat_FromDouble(m, base.F64_add(Fd, float64(1)))
	a = m.M
	dc = xF
	goto z
gG:
	lo = gB & 2
	lp = int32(uint32(gB) >> 3)
	if lp == 1 {
		goto gM
	}
	if lp != 2 {
		goto g6
	}
	EQ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ER = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	tS = EQ<<30 | ER
	if lo != 0 {
		goto g7
	}
	tT = tS
g8:
	xz = m.Env.PyLong_FromLongLong(m, tT+1)
	a = m.M
	dc = xz
	goto z
g6:
	xA = m.G27
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+48))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	dc = xD
	goto z
g7:
	tT = 0 - tS
	goto g8
g5:
	xG = m.Env.PyNumber_Add(m, e, cW)
	a = m.M
	dc = xG
	goto z
gP:
	xH = m.G5
	if e == xH {
		goto b8
	}
	xI = m.G5
	if be == xI {
		goto b8
	}
	gC = 1
	if e == be {
		ee = gC
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if eb != gD {
		goto g9
	}
	ec = int32(uint32(eb) >> 3)
ha:
	if ec == 0 {
		ee = gC
		goto A
	}
	if ec == 1 {
		goto gL
	}
	lv = ec << 2
	lw = 8
	gF = ec
	gG = e + lv + lw
	gH = be + lv + lw
hb:
	xJ = *(*int32)(unsafe.Add(a, uint32(gG)))
	xK = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = xJ - xK
	if uint32(gF) < 2 {
		ed = gI
		goto aN
	}
	lx = -4
	if gI == 0 {
		gF = gF + -1
		gG = gG + lx
		gH = gH + lx
		goto hb
	}
	ed = gI
	goto aN
b8:
	ly = 0
	xL = m.Env.PyObject_RichCompare(m, e, be, int32(5))
	a = m.M
	lz = Fn8593(m, xL)
	a = m.M
	if ly <= lz {
		ee = lz
		goto A
	}
	hD = be
	hE = ly
	hF = e
	hG = 135
	goto aD
g9:
	lq = 3
	gE = eb & lq
	lr = gD & lq
	if !(uint32(gE) <= uint32(lr)) {
		eW = -1
		goto ad
	}
	if !(uint32(lr) <= uint32(gE)) {
		eW = 1
		goto ad
	}
	ls = 3
	lt = int32(uint32(eb) >> (uint(ls) % 32))
	lu = (lt - int32(uint32(gD)>>(uint(ls)%32))) * (1 - gE)
	if lu != 0 {
		eW = lu
		goto ad
	}
	ec = lt
	goto ha
gN:
	lB = 0 - lA
	goto gO
gJ:
	lC = 0 - ed
	goto gK
gH:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(lH)+56))
	if gJ == 0 {
		goto b9
	}
	xS = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if xS == 0 {
		goto b9
	}
	lI = 138
	xT = m.G5
	ef = m.Env.PySlice_New(m, h, e, xT)
	a = m.M
	if ef == 0 {
		v = b
		w = c
		x = g
		y = h
		z = f
		A = e
		B = l
		C = j
		D = n
		E = r
		F = d
		G = lI
		goto a
	}
	xU = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	k = m.T0[xU].(func(*base.Module, int32, int32) int32)(m, q, ef)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < lJ {
		goto ca
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = lK
	if lK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ca:
	if k == 0 {
		v = b
		w = c
		x = g
		y = h
		z = f
		A = e
		B = l
		C = j
		D = n
		E = r
		F = d
		G = lI
		goto a
	}
	if r == 0 {
		goto aO
	}
	lL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lL {
		goto aO
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lM
	if lM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[130])))
	lN = m.Env.PySequence_Contains(m, k, xW)
	a = m.M
	if 0 <= lN {
		goto hc
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = k
	F = d
	G = 139
	goto a
b7:
	xR = m.Env.PyList_Append(m, c, eY)
	a = m.M
	if xR != -1 {
		eI = e
		goto t
	}
	co = b
	cp = ak
	cq = c
	cr = g
	cs = 136
	ct = h
	cu = f
	cv = e
	cw = l
	cx = j
	cy = n
	cz = r
	cA = d
	goto k
B:
	qo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CH = m.G27
	CI = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[126])))
	if qo != CH {
		goto hd
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hu&1 == 0 {
		goto he
	}
	qp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < qp {
		aj = c8
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = qp + 1
	aj = c8
cb:
	qu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qu {
		goto cc
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qv
	if qv != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cc:
	CS = m.G26
	if I == CS {
		goto cd
	}
	CT = m.G14
	if I == CT {
		goto cd
	}
	CU = m.G5
	if I != CU {
		goto hf
	}
cd:
	CV = m.G26
	qx = base.B2i32(I == CV)
hg:
	if qx != 0 {
		goto hh
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	CW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[131])))
	if qy <= fs {
		goto ce
	}
	if fs <= qy>>1 {
		goto ce
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < qz {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = qz + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fs + 1
	CX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(CX+fs<<2))) = ft
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = aj
	aU = g
	aV = f
	aW = e
	aX = R
	aY = S
	aZ = T
	a0 = I
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
cf:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bU = qj
	R = qk
	S = ql
	T = qm
	I = qn
	goto B
af:
	mh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mh {
		goto cg
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mi
	if mi != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cg:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e0 == 0 {
		goto hj
	}
	yw = m.G27
	yx = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[132])))
	if e1 != yw {
		goto hk
	}
	gM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gM&1 == 0 {
		goto hl
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741824 <= mj {
		bp = ei
		goto j
	}
	gO = ei
	my = mj
hm:
	*(*int32)(unsafe.Add(a, uint32(gO))) = my + 1
	bp = gO
j:
	if l == 0 {
		goto aP
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mz {
		goto aP
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mA
	if mA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aP:
	bP = bp
	p = h
aQ:
	mB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mB {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = mB + 1
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	mC = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	t = m.Env.PyObject_VectorcallMethod(m, yO, b+128, int32(-2147483644), int32(0))
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mD {
		goto ch
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mE
	if mE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ch:
	if t != 0 {
		goto ho
	}
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = bP
	ac = j
	ad = d
	ae = 145
	af = k
	ag = i
	goto c
b9:
	yr = *(*int32)(unsafe.Add(a, uint32(lH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = yr
	ys = m.G1
	yt = m.G16
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = m.Env.PyErr_Format(m, yu, ys+72129, b)
	a = m.M
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 138
	goto a
hc:
	if lN != 0 {
		goto hp
	}
	xX = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[134])))
	xY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(xY)+72))
	if lP == 0 {
		goto hq
	}
	xZ = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, k, lO)
	a = m.M
	a3 = xZ
hr:
	if a3 != 0 {
		goto hs
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = k
	F = d
	G = 140
	goto a
hp:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto ht
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = e
	B = l
	C = j
	D = n
	E = k
	F = d
	G = 142
	goto a
hq:
	x0 = m.Env.PyObject_GetAttr(m, k, lO)
	a = m.M
	a3 = x0
	goto hr
hs:
	x1 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[135])))
	x2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(x2)+64))
	if lR == 0 {
		goto hu
	}
	gK = 140
	x3 = m.G1
	x4 = m.Env.Py_EnterRecursiveCall(m, x3+14230)
	a = m.M
	if x4 != 0 {
		fD = a3
		fE = e
		fF = gK
		fG = k
		goto M
	}
	lS = m.T0[lR].(func(*base.Module, int32, int32, int32) int32)(m, a3, lQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lS != 0 {
		eZ = lS
		goto ci
	}
	x5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x5 != 0 {
		fD = a3
		fE = e
		fF = gK
		fG = k
		goto M
	}
	x6 = m.G1
	x7 = m.G24
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	m.Env.PyErr_SetString(m, x8, x6+53462)
	a = m.M
	fD = a3
	fE = e
	fF = gK
	fG = k
	goto M
ci:
	lV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lV {
		goto cj
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lW
	if lW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cj:
	lX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lX {
		bU = h
		R = l
		S = j
		T = n
		I = eZ
		goto B
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lY
	if lY == 0 {
		qj = h
		qk = l
		ql = j
		qm = n
		qn = eZ
		goto cf
	}
	bU = h
	R = l
	S = j
	T = n
	I = eZ
	goto B
hu:
	lT = 0
	lU = m.Env.PyObject_Call(m, a3, lQ, lT)
	a = m.M
	if lU != 0 {
		eZ = lU
		goto ci
	}
	su = a3
	sv = lT
	sw = e
	sx = 140
	sy = k
	goto bj
ht:
	if n == 0 {
		goto aR
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lZ {
		goto aR
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = l3
	if l3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	l4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+52))
	l6 = *(*int32)(unsafe.Add(a, uint32(l4)+56))
	if l6 == 0 {
		goto ck
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if l7 == 0 {
		goto ck
	}
	x9 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, q, h)
	a = m.M
	ap = x9
cl:
	cC = 143
	if ap == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	l8 = 1
	yd = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[127])))
	if ap == l9 {
		e0 = l8
		goto af
	}
	ye = m.G5
	if ap == ye {
		goto cm
	}
	yf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	yg = m.G33
	if yf != yg {
		goto hv
	}
	yh = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if yh != 1 {
		goto cm
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	gL = eg & 32
	ma = int32(uint32(eg)>>2) & 7
	if ma == 1 {
		goto hw
	}
	if ma != 2 {
		goto hx
	}
	if gL == 0 {
		goto hy
	}
	if eg&64 != 0 {
		goto hz
	}
	mb = 28
hA:
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(ap+mb))))
	eh = yi
ag:
	if eh == 33 {
		e0 = l8
		goto af
	}
cm:
	e0 = 0
	goto af
ck:
	if l5 == 0 {
		goto hB
	}
	ya = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if ya != 0 {
		yb = Fn8590(m, q, h)
		a = m.M
		ap = yb
		goto cl
	}
hB:
	yc = Fn8591(m, q, h)
	a = m.M
	ap = yc
	goto cl
hv:
	mf = 0
	yq = m.Env.PyObject_RichCompare(m, ap, l9, int32(2))
	a = m.M
	mg = Fn8593(m, yq)
	a = m.M
	if mf <= mg {
		e0 = mg
		goto af
	}
	sz = ap
	sA = mf
	sB = e
	sC = 143
	sD = k
	sE = i
	goto bi
hx:
	if gL == 0 {
		goto hC
	}
	if eg&64 != 0 {
		goto hD
	}
	md = 28
hE:
	me = ap + md
hF:
	yp = *(*int32)(unsafe.Add(a, uint32(me)))
	eh = yp
	goto ag
hy:
	ym = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(ym))))
	eh = yn
	goto ag
hw:
	if gL == 0 {
		goto hG
	}
	if eg&64 != 0 {
		goto hH
	}
	mc = 28
hI:
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(ap+mc))))
	eh = yj
	goto ag
hz:
	mb = 20
	goto hA
hG:
	yk = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	eh = yl
	goto ag
hH:
	mc = 20
	goto hI
hC:
	yo = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	me = yo
	goto hF
hD:
	md = 20
	goto hE
C:
	if cX == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = cX
	goto j
hJ:
	mw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if mr != 0 {
		goto hK
	}
	mx = mw
hL:
	yM = m.Env.PyLong_FromLong(m, mx+1)
	a = m.M
	cX = yM
	goto C
hM:
	mt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if mk != 0 {
		goto hN
	}
	mu = mt
hO:
	mv = m.Env.PyLong_FromLong(m, mu+2)
	a = m.M
	if mv == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = mv
	goto j
hj:
	yC = m.G27
	yD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[126])))
	if e1 != yC {
		goto hP
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gN&1 == 0 {
		goto hQ
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ej)))
	if mq < 1073741824 {
		gO = ej
		my = mq
		goto hm
	}
	bp = ej
	goto j
hk:
	yB = m.G25
	if e1 != yB {
		goto hR
	}
	Fe = *(*float64)(unsafe.Add(a, uint32(h)+8))
	mo = m.Env.PyFloat_FromDouble(m, base.F64_add(Fe, float64(2)))
	a = m.M
	if mo == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = mo
	goto j
hl:
	mk = gM & 2
	ml = int32(uint32(gM) >> 3)
	if ml == 1 {
		goto hM
	}
	if ml != 2 {
		goto hS
	}
	ES = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	ET = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	tU = ES<<30 | ET
	if mk != 0 {
		goto hT
	}
	tV = tU
hU:
	mm = m.Env.PyLong_FromLongLong(m, tV+2)
	a = m.M
	if mm == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = mm
	goto j
hS:
	yy = m.G27
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+48))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	mn = m.T0[yA].(func(*base.Module, int32, int32) int32)(m, h, ei)
	a = m.M
	if mn == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = mn
	goto j
hT:
	tV = 0 - tU
	goto hU
hR:
	mp = m.Env.PyNumber_Add(m, h, ei)
	a = m.M
	if mp == 0 {
		V = b
		W = c
		X = g
		Y = h
		Z = f
		aa = e
		ab = l
		ac = j
		ad = d
		ae = cC
		af = k
		ag = i
		goto c
	}
	bp = mp
	goto j
hP:
	yJ = m.G25
	if e1 != yJ {
		goto hV
	}
	Ff = *(*float64)(unsafe.Add(a, uint32(h)+8))
	yK = m.Env.PyFloat_FromDouble(m, base.F64_add(Ff, float64(1)))
	a = m.M
	cX = yK
	goto C
hQ:
	mr = gN & 2
	ms = int32(uint32(gN) >> 3)
	if ms == 1 {
		goto hJ
	}
	if ms != 2 {
		goto hW
	}
	EU = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	EV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	tW = EU<<30 | EV
	if mr != 0 {
		goto hX
	}
	tX = tW
hY:
	yE = m.Env.PyLong_FromLongLong(m, tX+1)
	a = m.M
	cX = yE
	goto C
hW:
	yF = m.G27
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+48))
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = m.T0[yH].(func(*base.Module, int32, int32) int32)(m, h, ej)
	a = m.M
	cX = yI
	goto C
hX:
	tX = 0 - tW
	goto hY
hV:
	yL = m.Env.PyNumber_Add(m, h, ej)
	a = m.M
	cX = yL
	goto C
hN:
	mu = 0 - mt
	goto hO
hK:
	mx = 0 - mw
	goto hL
ho:
	mF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mF {
		goto cn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mG
	if mG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cn:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[119])))
	mH = Fn8589(m, t, yQ)
	a = m.M
	if !(0 <= mH) {
		V = b
		W = c
		X = g
		Y = p
		Z = f
		aa = e
		ab = t
		ac = j
		ad = d
		ae = 146
		af = k
		ag = i
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gP)+56))
	if mH != 0 {
		goto hZ
	}
	if cY == 0 {
		goto co
	}
	yR = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if yR == 0 {
		goto co
	}
	mI = 148
	yS = m.G5
	ek = m.Env.PySlice_New(m, p, t, yS)
	a = m.M
	if ek == 0 {
		V = b
		W = c
		X = g
		Y = p
		Z = f
		aa = e
		ab = t
		ac = j
		ad = d
		ae = mI
		af = k
		ag = i
		goto c
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	bq = m.T0[yT].(func(*base.Module, int32, int32) int32)(m, q, ek)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < mJ {
		goto cp
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = mK
	if mK != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cp:
	if bq == 0 {
		V = b
		W = c
		X = g
		Y = p
		Z = f
		aa = e
		ab = t
		ac = j
		ad = d
		ae = mI
		af = k
		ag = i
		goto c
	}
	mL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mL <= e2 {
		goto cq
	}
	if e2 <= mL>>1 {
		goto cq
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mM {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = mM + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e2 + 1
	yU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(yU+e2<<2))) = bq
h1:
	p1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < p1 {
		goto cr
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = p2
	if p2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cr:
	p3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Cl = m.G27
	Cm = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[126])))
	if p3 != Cl {
		goto h2
	}
	hs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hs&1 == 0 {
		goto h3
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < p4 {
		c5 = c3
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = p4 + 1
	c5 = c3
cs:
	p9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < p9 {
		goto ct
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = qa
	if qa != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ct:
	qb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Cw = m.G27
	Cx = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[136])))
	if qb != Cw {
		goto h4
	}
	ht = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ht&1 == 0 {
		goto h5
	}
	qc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < qc {
		eu = c6
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = qc + 1
	eu = c6
cu:
	qh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qh {
		bP = eu
		p = c5
		goto aQ
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qi
	if qi != 0 {
		bP = eu
		p = c5
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bP = eu
	p = c5
	goto aQ
ah:
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = s
	ad = d
	ae = fr
	af = k
	ag = i
	goto c
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mU == 0 {
		goto h6
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if mV <= cZ {
		goto cw
	}
	if cZ <= mV>>1 {
		goto cw
	}
	mW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mW {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = mW + 1
h7:
	mX = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = mX
	zd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(zd+cZ<<2))) = s
	gV = mX
h8:
	gW = 157
	if gV == -1 {
		fr = gW
		goto ah
	}
	ep = m.Env.PyLong_FromSsize_t(m, gV+-1)
	a = m.M
	if ep == 0 {
		fr = gW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	np = m.G1
	EW = *(*int64)(unsafe.Add(a, uint32(np)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = EW
	zx = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[137])))
	zy = m.G41
	gX = *(*int32)(unsafe.Add(a, uint32(zy)+4))
	if zx != gX {
		goto h9
	}
	nq = 24
ia:
	zB = m.G41
	nr = *(*int32)(unsafe.Add(a, uint32(zB+nq)))
	if nr == 0 {
		goto cx
	}
	zC = m.G41
	zD = m.T0[nr].(func(*base.Module, int32, int32, int32, int32) int32)(m, zC, aL, -2147483645, 0)
	a = m.M
	bQ = zD
ib:
	ns = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ns {
		goto cy
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nt
	if nt != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cy:
	if bQ == 0 {
		fr = gW
		goto ah
	}
	nu = 157
	O = m.Env.PyObject_GetIter(m, bQ)
	a = m.M
	if O != 0 {
		goto ic
	}
	dd = b
	de = c
	df = bQ
	dg = g
	dh = 0
	di = p
	dj = f
	dk = e
	dl = t
	dm = d
	dn = nu
	do = k
	dp = i
	dq = s
	goto o
cz:
	y8 = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y8
	y9 = m.G1
	za = m.G16
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = m.Env.PyErr_Format(m, zb, y9+72129, b+48)
	a = m.M
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = j
	ad = d
	ae = 151
	af = k
	ag = i
	goto c
co:
	y3 = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y3
	y4 = m.G1
	y5 = m.G16
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+72129, b+32)
	a = m.M
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = j
	ad = d
	ae = 148
	af = k
	ag = i
	goto c
hZ:
	if cY == 0 {
		goto cz
	}
	yW = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if yW == 0 {
		goto cz
	}
	mO = 151
	yX = m.G5
	el = m.Env.PySlice_New(m, p, e, yX)
	a = m.M
	if el == 0 {
		V = b
		W = c
		X = g
		Y = p
		Z = f
		aa = e
		ab = t
		ac = j
		ad = d
		ae = mO
		af = k
		ag = i
		goto c
	}
	yY = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	s = m.T0[yY].(func(*base.Module, int32, int32) int32)(m, q, el)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mP {
		goto cA
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mQ
	if mQ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cA:
	if s == 0 {
		V = b
		W = c
		X = g
		Y = p
		Z = f
		aa = e
		ab = t
		ac = j
		ad = d
		ae = mO
		af = k
		ag = i
		goto c
	}
	if j == 0 {
		goto aS
	}
	mR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mR {
		goto aS
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mS
	if mS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	yZ = m.G26
	if s == yZ {
		goto cB
	}
	y0 = m.G14
	if s == y0 {
		goto cB
	}
	y1 = m.G5
	if s != y1 {
		goto id
	}
cB:
	y2 = m.G26
	mU = base.B2i32(s == y2)
	goto cv
cq:
	yV = m.Env.PyList_Append(m, i, bq)
	a = m.M
	if yV != -1 {
		goto h1
	}
	mN = 0
	bV = b
	bW = c
	bX = g
	bY = p
	bZ = f
	b0 = e
	b1 = d
	b2 = 148
	b3 = k
	b4 = i
	b5 = j
	b6 = mN
	b7 = mN
	b8 = t
	b9 = bq
	goto s
id:
	mT = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= mT {
		mU = mT
		goto cv
	}
	fr = 152
	goto ah
ai:
	zw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gV = zw
	goto h8
h6:
	if cZ == 0 {
		goto ie
	}
	zf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(zf+cZ<<2+-4)))
	mY = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mY {
		cD = e3
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mY + 1
	cD = e3
cC:
	zg = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[130])))
	aO = m.Env.PyNumber_InPlaceAdd(m, cD, zh)
	a = m.M
	if aO != 0 {
		goto ig
	}
	m0 = 0
	bV = b
	bW = c
	bX = g
	bY = p
	bZ = f
	b0 = e
	b1 = d
	b2 = 155
	b3 = k
	b4 = i
	b5 = s
	b6 = m0
	b7 = m0
	b8 = t
	b9 = cD
	goto s
cw:
	ze = m.Env.PyList_Append(m, i, s)
	a = m.M
	if ze != -1 {
		goto ai
	}
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = s
	ad = d
	ae = 153
	af = k
	ag = i
	goto c
ie:
	mZ = Fn8594(m, i, -1)
	a = m.M
	if mZ != 0 {
		cD = mZ
		goto cC
	}
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = s
	ad = d
	ae = 155
	af = k
	ag = i
	goto c
ig:
	m1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < m1 {
		goto cD
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = m2
	if m2 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cD:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zi = m.G11
	if c0 != zi {
		goto ih
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if m3 == 0 {
		goto aj
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < m4 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = m4 + 1
ii:
	zj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m5 = zj + m3<<2 + -4
	gQ = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = aO
	m6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m6 {
		goto aT
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m7
	if m7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
aT:
	nn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nn {
		goto ai
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = no
	if no != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto ai
ak:
	dd = b
	de = c
	df = aO
	dg = g
	dh = 0
	di = p
	dj = f
	dk = e
	dl = t
	dm = d
	dn = 155
	do = k
	dp = i
	dq = s
	goto o
g:
	nm = 0
	if nm <= bf {
		goto aT
	}
	dd = b
	de = c
	df = aO
	dg = g
	dh = nm
	di = p
	dj = f
	dk = e
	dl = t
	dm = d
	dn = 155
	do = k
	dp = i
	dq = s
	goto o
aj:
	eo = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if eo == 0 {
		goto ak
	}
	gU = m.Env.PyObject_SetItem(m, i, eo, aO)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nk {
		bf = gU
		goto g
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nl
	if nl != 0 {
		bf = gU
		goto g
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	bf = gU
	goto g
ih:
	zk = m.G9
	if c0 != zk {
		goto ij
	}
	zl = m.G9
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+56))
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+8))
	em = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if em == 0 {
		goto ak
	}
	gR = m.T0[zn].(func(*base.Module, int32, int32, int32) int32)(m, i, em, aO)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m8 {
		bf = gR
		goto g
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m9
	if m9 != 0 {
		bf = gR
		goto g
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	bf = gR
	goto g
ij:
	zo = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	na = zo & 96
	if na == 32 {
		goto aU
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if nb == 0 {
		goto aU
	}
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	if nc == 0 {
		goto aU
	}
	en = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if en == 0 {
		goto ak
	}
	gS = m.T0[nc].(func(*base.Module, int32, int32, int32) int32)(m, i, en, aO)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nd {
		bf = gS
		goto g
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ne
	if ne != 0 {
		bf = gS
		goto g
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	bf = gS
	goto g
aU:
	e4 = *(*int32)(unsafe.Add(a, uint32(c0)+52))
	if e4 == 0 {
		goto cE
	}
	zp = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	if zp == 0 {
		goto cE
	}
	nf = -1
	ng = *(*int32)(unsafe.Add(a, uint32(e4)))
	if ng == 0 {
		gT = nf
		goto cF
	}
	nh = m.T0[ng].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if nh < 0 {
		goto ik
	}
	gT = nh + -1
cF:
	zt = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	zu = m.T0[zt].(func(*base.Module, int32, int32, int32) int32)(m, i, gT, aO)
	a = m.M
	bf = zu
	goto g
cE:
	if na != 32 {
		goto aj
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if ni == 0 {
		goto aj
	}
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+8))
	if nj == 0 {
		goto aj
	}
	zv = Fn8595(m, i, nj, -1, aO)
	a = m.M
	bf = zv
	goto g
ik:
	zq = m.G40
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = m.Env.PyErr_ExceptionMatches(m, zr)
	a = m.M
	if zs == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	gT = nf
	goto cF
cx:
	zE = m.G41
	zF = m.Env.PyObject_VectorcallDict(m, zE, aL, int32(-2147483645), int32(0))
	a = m.M
	bQ = zF
	goto ib
h9:
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+85)))
	if zz&8 == 0 {
		goto cx
	}
	zA = *(*int32)(unsafe.Add(a, uint32(gX)+28))
	nq = zA
	goto ia
ic:
	zG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(zG)+112))
	if gY == 0 {
		sF = b
		sG = c
		sH = bQ
		sI = g
		sJ = 0
		sK = p
		sL = f
		sM = e
		sN = t
		sO = d
		sP = nu
		sQ = k
		sR = i
		sS = s
		sT = O
		goto bh
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nv {
		goto cG
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nw
	if nw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cG:
	nx = m.T0[gY].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if nx == 0 {
		cF = t
		goto cH
	}
	gZ = t
	g0 = nx
	e5 = gZ
	o = g0
il:
	ny = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ny {
		goto cI
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = nz
	if nz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
cI:
	nA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zH = m.G27
	zI = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[126])))
	if nA != zH {
		goto im
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g1&1 == 0 {
		goto in
	}
	zJ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aP = zJ
D:
	if aP != 0 {
		goto io
	}
	bz = b
	bA = c
	bB = g
	bC = p
	bD = f
	bE = e
	bF = d
	bG = 158
	bH = k
	bI = i
	bJ = s
	bK = O
	bL = 0
	bM = o
	goto n
cH:
	pQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pQ == 0 {
		goto cJ
	}
	Cg = m.G15
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	Ci = Fn8520(m, pQ, Ch)
	a = m.M
	if Ci != 0 {
		goto ip
	}
	pZ = 157
	p0 = O
iq:
	bz = b
	bA = c
	bB = g
	bC = p
	bD = f
	bE = e
	bF = d
	bG = pZ
	bH = k
	bI = i
	bJ = s
	bK = p0
	bL = 0
	bM = cF
	goto n
aV:
	pP = 0
	aw = b
	ax = c
	ar = hq
	ay = g
	az = pP
	aA = p
	aB = f
	aC = e
	aD = d
	aE = hr
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = pP
	aK = o
	goto e
ir:
	ca = b
	cb = c
	cc = g
	cd = p
	ce = f
	cf = e
	cg = d
	ch = 160
	ci = k
	cj = i
	ck = s
	cl = O
	cm = pN
	cn = o
	goto m
is:
	nE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if nC != 0 {
		goto it
	}
	nF = nE
iu:
	zS = m.Env.PyLong_FromLong(m, nF+-1)
	a = m.M
	aP = zS
	goto D
im:
	zP = m.G25
	if nA != zP {
		goto iv
	}
	Fg = *(*float64)(unsafe.Add(a, uint32(o)+8))
	zQ = m.Env.PyFloat_FromDouble(m, base.F64_add(Fg, float64(-1)))
	a = m.M
	aP = zQ
	goto D
in:
	nC = g1 & 2
	nD = int32(uint32(g1) >> 3)
	if nD == 1 {
		goto is
	}
	if nD != 2 {
		goto iw
	}
	EX = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	EY = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	tY = EX<<30 | EY
	if nC != 0 {
		goto ix
	}
	tZ = tY
iy:
	zK = m.Env.PyLong_FromLongLong(m, tZ+-1)
	a = m.M
	aP = zK
	goto D
iw:
	zL = m.G27
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+48))
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+4))
	zO = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, o, nB)
	a = m.M
	aP = zO
	goto D
ix:
	tZ = 0 - tY
	goto iy
iv:
	zR = m.Env.PyNumber_Subtract(m, o, nB)
	a = m.M
	aP = zR
	goto D
it:
	nF = 0 - nE
	goto iu
io:
	nG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+52))
	nI = *(*int32)(unsafe.Add(a, uint32(nG)+56))
	if nI == 0 {
		goto cK
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	if nJ == 0 {
		goto cK
	}
	zT = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	bR = zT
cL:
	if bR != 0 {
		goto iz
	}
	hq = aP
	hr = 158
	goto aV
cK:
	if nH == 0 {
		goto iA
	}
	zU = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	if zU != 0 {
		zV = Fn8590(m, i, aP)
		a = m.M
		bR = zV
		goto cL
	}
iA:
	zW = Fn8591(m, i, aP)
	a = m.M
	bR = zW
	goto cL
iz:
	nK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nK {
		goto cM
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nL
	if nL != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cM:
	H = Fn8596(m, bR, -1, 1)
	a = m.M
	if H == 0 {
		bV = b
		bW = c
		bX = g
		bY = p
		bZ = f
		b0 = e
		b1 = d
		b2 = 158
		b3 = k
		b4 = i
		b5 = s
		b6 = O
		b7 = 0
		b8 = o
		b9 = bR
		goto s
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nM {
		goto cN
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nN
	if nN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cN:
	nO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+52))
	nQ = *(*int32)(unsafe.Add(a, uint32(nO)+56))
	if nQ == 0 {
		goto cO
	}
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	if nR == 0 {
		goto cO
	}
	zX = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, i, o)
	a = m.M
	bS = zX
cP:
	cE = 158
	if bS == 0 {
		hq = H
		hr = cE
		goto aV
	}
	nS = 0
	u = Fn8596(m, bS, nS, nS)
	a = m.M
	if u != 0 {
		goto iB
	}
	aw = b
	ax = c
	ar = H
	ay = g
	az = bS
	aA = p
	aB = f
	aC = e
	aD = d
	aE = cE
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = 0
	aK = o
	goto e
cO:
	if nP == 0 {
		goto iC
	}
	zY = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	if zY != 0 {
		zZ = Fn8590(m, i, o)
		a = m.M
		bS = zZ
		goto cP
	}
iC:
	z0 = Fn8591(m, i, o)
	a = m.M
	bS = z0
	goto cP
iB:
	nT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nT {
		goto cQ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nU
	if nU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cQ:
	eq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	z1 = m.G25
	if eq != z1 {
		goto iD
	}
	nV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	z2 = m.G25
	if nV != z2 {
		goto iE
	}
	Fh = *(*float64)(unsafe.Add(a, uint32(H)+8))
	Fi = *(*float64)(unsafe.Add(a, uint32(u)+8))
	if base.F64_gt(Fh, Fi) == 0 {
		goto d
	}
	Q = 1
b:
	ov = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ov {
		goto cR
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ow
	if ow != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cR:
	ox = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ox {
		goto cS
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oy
	if oy != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cS:
	if Q == 0 {
		goto cT
	}
	oz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	AO = m.G27
	AP = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[126])))
	if oz != AO {
		goto iF
	}
	hl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hl&1 == 0 {
		goto iG
	}
	AQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aQ = AQ
E:
	oF = 159
	if aQ != 0 {
		goto iH
	}
	bz = b
	bA = c
	bB = g
	bC = p
	bD = f
	bE = e
	bF = d
	bG = oF
	bH = k
	bI = i
	bJ = s
	bK = O
	bL = 0
	bM = o
	goto n
l:
	ou = 0
	if bT < ou {
		aw = b
		ax = c
		ar = H
		ay = g
		az = ou
		aA = p
		aB = f
		aC = e
		aD = d
		aE = cE
		aF = k
		aG = i
		aH = s
		aI = O
		aJ = u
		aK = o
		goto e
	}
	Q = bT
	goto b
aW:
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	bT = hk
	goto l
cU:
	bt = m.Env.PyObject_RichCompare(m, H, u, int32(4))
	a = m.M
	if bt != 0 {
		goto iI
	}
	aw = b
	ax = c
	ar = H
	ay = g
	az = 0
	aA = p
	aB = f
	aC = e
	aD = d
	aE = cE
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = u
	aK = o
	goto e
cV:
	Q = base.B2i32(0 < or)
	goto b
aX:
	if et == 0 {
		Q = g5
		goto b
	}
	if er&2 != 0 {
		goto iJ
	}
	oq = et
iK:
	or = oq
	goto cV
d:
	Q = 0
	goto b
iL:
	AH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	AI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	et = AH - AI
	goto aX
cW:
	Q = base.B2i32(0 < oc)
	goto b
p:
	bs = m.Env.PyObject_RichCompare(m, H, u, int32(4))
	a = m.M
	if bs != 0 {
		goto iM
	}
	aw = b
	ax = c
	ar = H
	ay = g
	az = 0
	aA = p
	aB = f
	aC = e
	aD = d
	aE = cE
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = u
	aK = o
	goto e
iD:
	z5 = m.G27
	if eq != z5 {
		goto iN
	}
	if H == u {
		goto d
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	z6 = m.G27
	if nZ != z6 {
		goto iO
	}
	er = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if er != g3 {
		goto iP
	}
	es = int32(uint32(er) >> 3)
iQ:
	g5 = 0
	if es == g5 {
		Q = g5
		goto b
	}
	if es == 1 {
		goto iL
	}
	n5 = es << 2
	n6 = 8
	g6 = es
	g7 = H + n5 + n6
	g8 = u + n5 + n6
iR:
	z7 = *(*int32)(unsafe.Add(a, uint32(g7)))
	z8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = z7 - z8
	if uint32(g6) < 2 {
		et = g9
		goto aX
	}
	n7 = -4
	if g9 == 0 {
		g6 = g6 + -1
		g7 = g7 + n7
		g8 = g8 + n7
		goto iR
	}
	et = g9
	goto aX
iE:
	z3 = m.G27
	if nV != z3 {
		goto p
	}
	dD = *(*float64)(unsafe.Add(a, uint32(H)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(g2) {
		goto iS
	}
	nW = 1
	z4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_gt(dD, base.F64_convert_i32_s(z4*(nW-g2&3))) == 0 {
		goto d
	}
	Q = nW
	goto b
iS:
	if uint64(base.I64_reinterpret_f64(dD)<<1) < 18437736874454810624 {
		goto iT
	}
	if base.F64_gt(dD, float64(0)) == 0 {
		goto d
	}
	Q = 1
	goto b
iT:
	nX = g2 & 3
	if base.F64_ge(dD, float64(0)) == 0 {
		goto iU
	}
	nY = 1
	if uint32(nY) < uint32(nX) {
		Q = nY
		goto b
	}
	if base.F64_lt(dD, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto cU
iU:
	if nX == 0 {
		goto d
	}
	if base.F64_gt(dD, float64(-1.073741824e+09)) == 0 {
		goto cU
	}
	Q = 1
	goto b
iN:
	Ag = m.G33
	if eq != Ag {
		goto iV
	}
	if H == u {
		goto d
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Ai = m.G33
	if Ah != Ai {
		goto p
	}
	oc = m.Env.PyUnicode_Compare(m, H, u)
	a = m.M
	if oc != -1 {
		goto cW
	}
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj == 0 {
		goto cW
	}
	aw = b
	ax = c
	ar = H
	ay = g
	az = 0
	aA = p
	aB = f
	aC = e
	aD = d
	aE = cE
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = u
	aK = o
	goto e
iO:
	z9 = m.G25
	if nZ != z9 {
		goto p
	}
	dE = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 15 < uint32(ha) {
		goto iW
	}
	n8 = 1
	Aa = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if base.F64_lt(dE, base.F64_convert_i32_s(Aa*(n8-ha&3))) != 0 {
		Q = n8
		goto b
	}
	goto d
iP:
	n0 = 3
	g4 = er & n0
	n1 = g3 & n0
	if !(uint32(g4) <= uint32(n1)) {
		Q = 0
		goto b
	}
	if !(uint32(n1) <= uint32(g4)) {
		Q = 1
		goto b
	}
	n2 = 3
	n3 = int32(uint32(er) >> (uint(n2) % 32))
	n4 = (n3 - int32(uint32(g3)>>(uint(n2)%32))) * (1 - g4)
	if n4 != 0 {
		or = n4
		goto cV
	}
	es = n3
	goto iQ
iW:
	if uint64(base.I64_reinterpret_f64(dE)<<1) < 18437736874454810624 {
		goto iX
	}
	if base.F64_lt(dE, float64(0)) == 0 {
		goto d
	}
	Q = 1
	goto b
iX:
	n9 = ha & 3
	if base.F64_ge(dE, float64(0)) == 0 {
		goto iY
	}
	if 1 < uint32(n9) {
		goto d
	}
	if base.F64_lt(dE, float64(1.073741824e+09)) != 0 {
		Q = 1
		goto b
	}
iZ:
	br = m.Env.PyObject_RichCompare(m, H, u, int32(4))
	a = m.M
	if br != 0 {
		goto i0
	}
	aw = b
	ax = c
	ar = H
	ay = g
	az = 0
	aA = p
	aB = f
	aC = e
	aD = d
	aE = cE
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = u
	aK = o
	goto e
iY:
	if n9 == 0 {
		Q = 1
		goto b
	}
	if base.F64_gt(dE, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto iZ
i0:
	Ab = m.G26
	if br == Ab {
		goto cX
	}
	Ac = m.G14
	if br == Ac {
		goto cX
	}
	Ad = m.G5
	if br != Ad {
		goto i1
	}
cX:
	Ae = m.G26
	e6 = base.B2i32(br == Ae)
i2:
	oa = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oa {
		bT = e6
		goto l
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ob
	if ob == 0 {
		hj = br
		hk = e6
		goto aW
	}
	bT = e6
	goto l
i1:
	Af = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	e6 = Af
	goto i2
iV:
	Ak = m.G42
	if eq != Ak {
		goto i3
	}
	if H == u {
		goto d
	}
	od = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Al = m.G42
	if od != Al {
		goto i4
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e7 < hb {
		goto i5
	}
	e8 = hb
i6:
	if e8 != 0 {
		goto i7
	}
	if e7 == 0 {
		goto d
	}
	Q = 1
	goto b
i3:
	At = m.G38
	if eq != At {
		goto p
	}
	if H == u {
		goto d
	}
	oi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Au = m.G38
	if oi != Au {
		goto i8
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fd < hf {
		goto i9
	}
	fe = hf
ja:
	if fe != 0 {
		goto jb
	}
	if fd == 0 {
		goto d
	}
	Q = 1
	goto b
i4:
	Ap = m.G38
	if od != Ap {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fa < hd {
		goto jc
	}
	fb = hd
jd:
	if fb != 0 {
		goto je
	}
	if fa == 0 {
		goto d
	}
	Q = 1
	goto b
i7:
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	An = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	hc = Am - An
	if e8 < 2 {
		e9 = hc
		goto cY
	}
	if hc != 0 {
		e9 = hc
		goto cY
	}
	oe = 16
	Ao = m.Env.Memcmp(m, H+oe, u+oe, e8)
	a = m.M
	e9 = Ao
cY:
	if e9 != 0 {
		goto jf
	}
	of = e7 - hb
jg:
	if of <= 0 {
		goto d
	}
	Q = 1
	goto b
i5:
	e8 = e7
	goto i6
jf:
	of = e9
	goto jg
je:
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	og = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	he = Aq - Ar
	if fb < 2 {
		fc = he
		goto cZ
	}
	if he != 0 {
		fc = he
		goto cZ
	}
	As = m.Env.Memcmp(m, H+16, og, fb)
	a = m.M
	fc = As
cZ:
	if fc != 0 {
		goto jh
	}
	oh = fa - hd
ji:
	if oh <= 0 {
		goto d
	}
	Q = 1
	goto b
jc:
	fb = fa
	goto jd
jh:
	oh = fc
	goto ji
i8:
	Ay = m.G42
	if oi != Ay {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fg < hh {
		goto jj
	}
	fh = hh
jk:
	if fh != 0 {
		goto jl
	}
	if fg == 0 {
		goto d
	}
	Q = 1
	goto b
jb:
	oj = *(*int32)(unsafe.Add(a, uint32(H)+20))
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(oj))))
	ok = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	hg = Av - Aw
	if fe < 2 {
		ff = hg
		goto c0
	}
	if hg != 0 {
		ff = hg
		goto c0
	}
	Ax = m.Env.Memcmp(m, oj, ok, fe)
	a = m.M
	ff = Ax
c0:
	if ff != 0 {
		goto jm
	}
	ol = fd - hf
jn:
	if ol <= 0 {
		goto d
	}
	Q = 1
	goto b
i9:
	fe = fd
	goto ja
jm:
	ol = ff
	goto jn
jl:
	om = *(*int32)(unsafe.Add(a, uint32(H)+20))
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	hi = Az - AA
	if fh < 2 {
		fi = hi
		goto c1
	}
	if hi != 0 {
		fi = hi
		goto c1
	}
	AB = m.Env.Memcmp(m, om, u+16, fh)
	a = m.M
	fi = AB
c1:
	if fi != 0 {
		goto jo
	}
	on = fg - hh
jp:
	if on <= 0 {
		goto d
	}
	Q = 1
	goto b
jj:
	fh = fg
	goto jk
jo:
	on = fi
	goto jp
iM:
	AC = m.G26
	if bs == AC {
		goto c2
	}
	AD = m.G14
	if bs == AD {
		goto c2
	}
	AE = m.G5
	if bs != AE {
		goto jq
	}
c2:
	AF = m.G26
	fj = base.B2i32(bs == AF)
jr:
	oo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oo {
		bT = fj
		goto l
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = op
	if op != 0 {
		bT = fj
		goto l
	}
	hj = bs
	hk = fj
	goto aW
jq:
	AG = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	fj = AG
	goto jr
iJ:
	oq = 0 - et
	goto iK
iI:
	AJ = m.G26
	if bt == AJ {
		goto c3
	}
	AK = m.G14
	if bt == AK {
		goto c3
	}
	AL = m.G5
	if bt != AL {
		goto js
	}
c3:
	AM = m.G26
	fk = base.B2i32(bt == AM)
jt:
	os = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < os {
		bT = fk
		goto l
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ot
	if ot != 0 {
		bT = fk
		goto l
	}
	hj = bt
	hk = fk
	goto aW
js:
	AN = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	fk = AN
	goto jt
cT:
	pO = m.T0[gY].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if pO == 0 {
		cF = o
		goto cH
	}
	gZ = o
	g0 = pO
	e5 = gZ
	o = g0
	goto il
ju:
	oD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if oB != 0 {
		goto jv
	}
	oE = oD
jw:
	AZ = m.Env.PyLong_FromLong(m, oE+-1)
	a = m.M
	aQ = AZ
	goto E
iF:
	AW = m.G25
	if oz != AW {
		goto jx
	}
	Fj = *(*float64)(unsafe.Add(a, uint32(o)+8))
	AX = m.Env.PyFloat_FromDouble(m, base.F64_add(Fj, float64(-1)))
	a = m.M
	aQ = AX
	goto E
iG:
	oB = hl & 2
	oC = int32(uint32(hl) >> 3)
	if oC == 1 {
		goto ju
	}
	if oC != 2 {
		goto jy
	}
	EZ = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	E0 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	t0 = EZ<<30 | E0
	if oB != 0 {
		goto jz
	}
	t1 = t0
jA:
	AR = m.Env.PyLong_FromLongLong(m, t1+-1)
	a = m.M
	aQ = AR
	goto E
jy:
	AS = m.G27
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+48))
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+4))
	AV = m.T0[AU].(func(*base.Module, int32, int32) int32)(m, o, oA)
	a = m.M
	aQ = AV
	goto E
jz:
	t1 = 0 - t0
	goto jA
jx:
	AY = m.Env.PyNumber_Subtract(m, o, oA)
	a = m.M
	aQ = AY
	goto E
jv:
	oE = 0 - oD
	goto jw
iH:
	oG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(oG)+56))
	if oI == 0 {
		goto c4
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	if oJ == 0 {
		goto c4
	}
	A0 = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, i, aQ)
	a = m.M
	bj = A0
c5:
	if bj == 0 {
		bz = b
		bA = c
		bB = g
		bC = p
		bD = f
		bE = e
		bF = d
		bG = oF
		bH = k
		bI = i
		bJ = s
		bK = O
		bL = aQ
		bM = o
		goto n
	}
	oK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oK {
		goto c6
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oL
	if oL != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c6:
	oM = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+56))
	if oN == 0 {
		goto jB
	}
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	if oO != 0 {
		goto jC
	}
jB:
	A4 = *(*int32)(unsafe.Add(a, uint32(oM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A4
	A5 = m.G1
	A6 = m.G16
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = m.Env.PyErr_Format(m, A7, A5+72129, b+64)
	a = m.M
	hq = bj
	hr = 159
	goto aV
c4:
	if oH == 0 {
		goto jD
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(oH)+12))
	if A1 != 0 {
		A2 = Fn8590(m, i, aQ)
		a = m.M
		bj = A2
		goto c5
	}
jD:
	A3 = Fn8591(m, i, aQ)
	a = m.M
	bj = A3
	goto c5
jC:
	fl = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[138])))
	K = m.T0[oO].(func(*base.Module, int32, int32) int32)(m, bj, Ba)
	a = m.M
	if K == 0 {
		aw = b
		ax = c
		ar = bj
		ay = g
		az = fl
		aA = p
		aB = f
		aC = e
		aD = d
		aE = 159
		aF = k
		aG = i
		aH = s
		aI = O
		aJ = 0
		aK = o
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oP {
		goto c7
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oQ
	if oQ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
c7:
	oR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+52))
	oT = *(*int32)(unsafe.Add(a, uint32(oR)+56))
	if oT == 0 {
		goto c8
	}
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	if oU == 0 {
		goto c8
	}
	Bb = m.T0[oU].(func(*base.Module, int32, int32) int32)(m, i, o)
	a = m.M
	bk = Bb
c9:
	if bk != 0 {
		goto jE
	}
	ca = b
	cb = c
	cc = g
	cd = p
	ce = f
	cf = e
	cg = d
	ch = 159
	ci = k
	cj = i
	ck = s
	cl = O
	cm = K
	cn = o
	goto m
c8:
	if oS == 0 {
		goto jF
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(oS)+12))
	if Bc != 0 {
		Bd = Fn8590(m, i, o)
		a = m.M
		bk = Bd
		goto c9
	}
jF:
	Be = Fn8591(m, i, o)
	a = m.M
	bk = Be
	goto c9
jE:
	oV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+56))
	if oW == 0 {
		goto jG
	}
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	if oX != 0 {
		goto jH
	}
jG:
	Bf = *(*int32)(unsafe.Add(a, uint32(oV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Bf
	Bg = m.G1
	Bh = m.G16
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, Bg+72129, b+80)
	a = m.M
	aw = b
	ax = c
	ar = bk
	ay = g
	az = fl
	aA = p
	aB = f
	aC = e
	aD = d
	aE = 159
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = K
	aK = o
	goto e
jH:
	hm = 159
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[139])))
	P = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, bk, Bl)
	a = m.M
	if P == 0 {
		aw = b
		ax = c
		ar = bk
		ay = g
		az = fl
		aA = p
		aB = f
		aC = e
		aD = d
		aE = hm
		aF = k
		aG = i
		aH = s
		aI = O
		aJ = K
		aK = o
		goto e
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oY {
		goto da
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oZ
	if oZ != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
da:
	o0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Bm = m.G25
	if o0 != Bm {
		goto jI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Bn = m.G25
	if fm != Bn {
		goto jJ
	}
	Fk = *(*float64)(unsafe.Add(a, uint32(P)+8))
	Fl = *(*float64)(unsafe.Add(a, uint32(K)+8))
	o1 = m.Env.PyFloat_FromDouble(m, base.F64_add(Fk, Fl))
	a = m.M
	if o1 != 0 {
		bl = o1
		goto h
	}
i:
	bV = b
	bW = c
	bX = g
	bY = p
	bZ = f
	b0 = e
	b1 = d
	b2 = 159
	b3 = k
	b4 = i
	b5 = s
	b6 = O
	b7 = K
	b8 = o
	b9 = P
	goto s
q:
	pA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pA {
		goto db
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pB
	if pB != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
db:
	pC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B2 = m.G27
	B3 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[126])))
	if pC != B2 {
		goto jK
	}
	hp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hp&1 == 0 {
		goto jL
	}
	B4 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	bh = B4
F:
	if bh != 0 {
		goto jM
	}
	aw = b
	ax = c
	ar = bg
	ay = g
	az = fl
	aA = p
	aB = f
	aC = e
	aD = d
	aE = hm
	aF = k
	aG = i
	aH = s
	aI = O
	aJ = 0
	aK = o
	goto e
dc:
	if 1073741823 < ho {
		bg = fp
		goto q
	}
	pz = ho + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pz
	if pz != 0 {
		bg = fp
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bg = fp
	goto q
aY:
	*(*int32)(unsafe.Add(a, uint32(K))) = fo
	fp = K
	ho = fo
	goto dc
h:
	B1 = *(*int32)(unsafe.Add(a, uint32(K)))
	fp = bl
	ho = B1
	goto dc
aZ:
	if fn != 0 {
		bl = fn
		goto h
	}
	goto i
jI:
	BF = m.G27
	if o0 != BF {
		goto jN
	}
	hn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	BG = m.G27
	if hn != BG {
		goto jO
	}
	pe = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 15 < uint32(pe) {
		goto jP
	}
	BH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	pf = BH * (1 - pe&3)
	if pf != 0 {
		goto jQ
	}
	pg = *(*int32)(unsafe.Add(a, uint32(P)))
	if pg < 1073741824 {
		ps = pg
		goto dd
	}
	bl = P
	goto h
jJ:
	Bo = m.G27
	if fm != Bo {
		goto jR
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 15 < uint32(o2) {
		goto jS
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o3 = Bp * (1 - o2&3)
	if o3 != 0 {
		goto jT
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if o4 <= 1073741823 {
		goto jU
	}
	bg = K
	goto q
jR:
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+87)))
	if Br&1 == 0 {
		goto a0
	}
	Bs = m.G25
	o6 = *(*int32)(unsafe.Add(a, uint32(Bs)+48))
	if o6 == 0 {
		goto a0
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if o7 == 0 {
		goto a0
	}
	o8 = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, K, P)
	a = m.M
	if o8 != 0 {
		bl = o8
		goto h
	}
	goto i
a1:
	Fm = *(*float64)(unsafe.Add(a, uint32(K)+8))
	o5 = m.Env.PyFloat_FromDouble(m, base.F64_add(hZ, Fm))
	a = m.M
	if o5 != 0 {
		bl = o5
		goto h
	}
	goto i
jT:
	hZ = base.F64_convert_i32_s(o3)
	goto a1
jS:
	ua = m.Env.PyLong_AsDouble(m, P)
	a = m.M
	if base.F64_ne(ua, float64(-1)) != 0 {
		hZ = ua
		goto a1
	}
	Bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bq == 0 {
		hZ = float64(-1)
		goto a1
	}
	goto i
jU:
	fo = o4 + 1
	goto aY
a0:
	o9 = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	if o9 == 0 {
		goto al
	}
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	if pa == 0 {
		goto al
	}
	Bt = m.G39
	pb = m.T0[pa].(func(*base.Module, int32, int32) int32)(m, K, P)
	a = m.M
	if Bt != pb {
		fn = pb
		goto aZ
	}
	Bu = m.G39
	pc = *(*int32)(unsafe.Add(a, uint32(Bu)))
	if 1073741823 < pc {
		goto al
	}
	Bv = m.G39
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(Bv))) = pd
	if pd != 0 {
		goto al
	}
	Bw = m.G39
	m.Env.X_Py_Dealloc(m, Bw)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	Bx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+12))
	Bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = BA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = By
	BB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 128
	BC = m.G16
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	BE = m.Env.PyErr_Format(m, BD, BB+107609, b+96)
	a = m.M
	goto i
jN:
	B0 = m.Env.PyNumber_Add(m, K, P)
	a = m.M
	fn = B0
	goto aZ
a2:
	pu = *(*int32)(unsafe.Add(a, uint32(hn)+48))
	if pu == 0 {
		goto am
	}
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	if pv == 0 {
		goto am
	}
	BO = m.G39
	pw = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, K, P)
	a = m.M
	if BO != pw {
		fn = pw
		goto aZ
	}
	BP = m.G39
	px = *(*int32)(unsafe.Add(a, uint32(BP)))
	if 1073741823 < px {
		goto am
	}
	BQ = m.G39
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(BQ))) = py
	if py != 0 {
		goto am
	}
	BR = m.G39
	m.Env.X_Py_Dealloc(m, BR)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	BS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+12))
	BU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = BT
	BW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 128
	BX = m.G16
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = m.Env.PyErr_Format(m, BY, BW+107609, b+112)
	a = m.M
	goto i
a3:
	Fn = *(*float64)(unsafe.Add(a, uint32(P)+8))
	pt = m.Env.PyFloat_FromDouble(m, base.F64_add(h0, Fn))
	a = m.M
	if pt != 0 {
		bl = pt
		goto h
	}
	goto i
jV:
	h0 = base.F64_convert_i32_s(pq)
	goto a3
jW:
	ub = m.Env.PyLong_AsDouble(m, K)
	a = m.M
	if base.F64_ne(ub, float64(-1)) != 0 {
		h0 = ub
		goto a3
	}
	BN = m.Env.PyErr_Occurred(m)
	a = m.M
	if BN == 0 {
		h0 = float64(-1)
		goto a3
	}
	goto i
dd:
	*(*int32)(unsafe.Add(a, uint32(P))) = ps + 1
	bl = P
	goto h
jO:
	BL = m.G25
	if hn != BL {
		goto a2
	}
	pp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if 15 < uint32(pp) {
		goto jW
	}
	BM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	pq = BM * (1 - pp&3)
	if pq != 0 {
		goto jV
	}
	pr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741824 <= pr {
		bl = P
		goto h
	}
	ps = pr
	goto dd
de:
	BK = m.G27
	pm = *(*int32)(unsafe.Add(a, uint32(BK)+48))
	if pm == 0 {
		goto a2
	}
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	if pn == 0 {
		goto a2
	}
	po = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, K, P)
	a = m.M
	if po != 0 {
		bl = po
		goto h
	}
	goto i
jP:
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if BJ&1 == 0 {
		goto de
	}
	pl = *(*int32)(unsafe.Add(a, uint32(K)))
	if pl <= 1073741823 {
		goto jX
	}
	bg = K
	goto q
jQ:
	ph = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 15 < uint32(ph) {
		goto de
	}
	BI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pi = BI * (1 - ph&3)
	if pi != 0 {
		goto jY
	}
	pj = *(*int32)(unsafe.Add(a, uint32(K)))
	if pj <= 1073741823 {
		goto jZ
	}
	bg = K
	goto q
jY:
	pk = m.Env.PyLong_FromSsize_t(m, pi+pf)
	a = m.M
	if pk != 0 {
		bl = pk
		goto h
	}
	goto i
jZ:
	fo = pj + 1
	goto aY
jX:
	fo = pl + 1
	goto aY
j0:
	pG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if pE != 0 {
		goto j1
	}
	pH = pG
j2:
	Cd = m.Env.PyLong_FromLong(m, pH+-1)
	a = m.M
	bh = Cd
	goto F
jK:
	Ca = m.G25
	if pC != Ca {
		goto j3
	}
	Fo = *(*float64)(unsafe.Add(a, uint32(o)+8))
	Cb = m.Env.PyFloat_FromDouble(m, base.F64_add(Fo, float64(-1)))
	a = m.M
	bh = Cb
	goto F
jL:
	pE = hp & 2
	pF = int32(uint32(hp) >> 3)
	if pF == 1 {
		goto j0
	}
	if pF != 2 {
		goto j4
	}
	E1 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	E2 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	t2 = E1<<30 | E2
	if pE != 0 {
		goto j5
	}
	t3 = t2
j6:
	B5 = m.Env.PyLong_FromLongLong(m, t3+-1)
	a = m.M
	bh = B5
	goto F
j4:
	B6 = m.G27
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+48))
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+4))
	B9 = m.T0[B8].(func(*base.Module, int32, int32) int32)(m, o, pD)
	a = m.M
	bh = B9
	goto F
j5:
	t3 = 0 - t2
	goto j6
j3:
	Cc = m.Env.PyNumber_Subtract(m, o, pD)
	a = m.M
	bh = Cc
	goto F
j1:
	pH = 0 - pG
	goto j2
jM:
	pI = 0
	Ce = m.Env.PyObject_SetItem(m, i, bh, bg)
	a = m.M
	if !(pI <= Ce) {
		aw = b
		ax = c
		ar = bg
		ay = g
		az = bh
		aA = p
		aB = f
		aC = e
		aD = d
		aE = hm
		aF = k
		aG = i
		aH = s
		aI = O
		aJ = pI
		aK = o
		goto e
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pJ {
		goto df
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pK
	if pK != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
df:
	pL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pL {
		goto dg
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pM
	if pM != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dg:
	pN = 0
	Cf = m.Env.PyObject_DelItem(m, i, o)
	a = m.M
	if Cf < pN {
		goto ir
	}
	goto cT
cJ:
	pR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pR {
		goto dh
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pS
	if pS != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dh:
	c1 = Fn8597(m, i)
	a = m.M
	if c1 != 0 {
		goto j7
	}
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = cF
	ac = s
	ad = d
	ae = 163
	af = k
	ag = i
	goto c
ip:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
j7:
	c2 = Fn8598(m, c1)
	a = m.M
	if c2 == 0 {
		pZ = 163
		p0 = c1
		goto iq
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < pT {
		goto di
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = pU
	if pU != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
di:
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[130])))
	fq = m.Env.PyUnicode_Join(m, Ck, c2)
	a = m.M
	if fq == 0 {
		dd = b
		de = c
		df = c2
		dg = g
		dh = 0
		di = p
		dj = f
		dk = e
		dl = cF
		dm = d
		dn = 163
		do = k
		dp = i
		dq = s
		goto o
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pV {
		goto dj
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pW
	if pW != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dj:
	pX = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(pX <= 1073741823) {
		bU = p
		R = cF
		S = s
		T = i
		I = fq
		goto B
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pY
	if pY != 0 {
		bU = p
		R = cF
		S = s
		T = i
		I = fq
		goto B
	}
	qj = p
	qk = cF
	ql = s
	qm = i
	qn = fq
	goto cf
G:
	if c4 != 0 {
		c5 = c4
		goto cs
	}
	V = b
	W = c
	X = g
	Y = p
	Z = f
	aa = e
	ab = t
	ac = j
	ad = d
	ae = 149
	af = k
	ag = i
	goto c
j8:
	p7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if p5 != 0 {
		goto j9
	}
	p8 = p7
ka:
	Cv = m.Env.PyLong_FromLong(m, p8+1)
	a = m.M
	c4 = Cv
	goto G
h2:
	Cs = m.G25
	if p3 != Cs {
		goto kb
	}
	Fp = *(*float64)(unsafe.Add(a, uint32(t)+8))
	Ct = m.Env.PyFloat_FromDouble(m, base.F64_add(Fp, float64(1)))
	a = m.M
	c4 = Ct
	goto G
h3:
	p5 = hs & 2
	p6 = int32(uint32(hs) >> 3)
	if p6 == 1 {
		goto j8
	}
	if p6 != 2 {
		goto kc
	}
	E3 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	E4 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	t4 = E3<<30 | E4
	if p5 != 0 {
		goto kd
	}
	t5 = t4
ke:
	Cn = m.Env.PyLong_FromLongLong(m, t5+1)
	a = m.M
	c4 = Cn
	goto G
kc:
	Co = m.G27
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+48))
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = m.T0[Cq].(func(*base.Module, int32, int32) int32)(m, t, c3)
	a = m.M
	c4 = Cr
	goto G
kd:
	t5 = 0 - t4
	goto ke
kb:
	Cu = m.Env.PyNumber_Add(m, t, c3)
	a = m.M
	c4 = Cu
	goto G
j9:
	p8 = 0 - p7
	goto ka
H:
	if c7 != 0 {
		eu = c7
		goto cu
	}
	V = b
	W = c
	X = g
	Y = c5
	Z = f
	aa = e
	ab = t
	ac = j
	ad = d
	ae = 150
	af = k
	ag = i
	goto c
kf:
	qf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qd != 0 {
		goto kg
	}
	qg = qf
kh:
	CG = m.Env.PyLong_FromLong(m, qg+3)
	a = m.M
	c7 = CG
	goto H
h4:
	CD = m.G25
	if qb != CD {
		goto ki
	}
	Fq = *(*float64)(unsafe.Add(a, uint32(t)+8))
	CE = m.Env.PyFloat_FromDouble(m, base.F64_add(Fq, float64(3)))
	a = m.M
	c7 = CE
	goto H
h5:
	qd = ht & 2
	qe = int32(uint32(ht) >> 3)
	if qe == 1 {
		goto kf
	}
	if qe != 2 {
		goto kj
	}
	E5 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	E6 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	t6 = E5<<30 | E6
	if qd != 0 {
		goto kk
	}
	t7 = t6
kl:
	Cy = m.Env.PyLong_FromLongLong(m, t7+3)
	a = m.M
	c7 = Cy
	goto H
kj:
	Cz = m.G27
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+48))
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	CC = m.T0[CB].(func(*base.Module, int32, int32) int32)(m, t, c6)
	a = m.M
	c7 = CC
	goto H
kk:
	t7 = 0 - t6
	goto kl
ki:
	CF = m.Env.PyNumber_Add(m, t, c6)
	a = m.M
	c7 = CF
	goto H
kg:
	qg = 0 - qf
	goto kh
I:
	if c9 != 0 {
		aj = c9
		goto cb
	}
	v = b
	w = c
	x = g
	y = bU
	z = f
	A = e
	B = R
	C = S
	D = T
	E = I
	F = d
	G = 165
	goto a
km:
	qs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if qq != 0 {
		goto kn
	}
	qt = qs
ko:
	CR = m.Env.PyLong_FromLong(m, qt+1)
	a = m.M
	c9 = CR
	goto I
hd:
	CO = m.G25
	if qo != CO {
		goto kp
	}
	Fr = *(*float64)(unsafe.Add(a, uint32(e)+8))
	CP = m.Env.PyFloat_FromDouble(m, base.F64_add(Fr, float64(1)))
	a = m.M
	c9 = CP
	goto I
he:
	qq = hu & 2
	qr = int32(uint32(hu) >> 3)
	if qr == 1 {
		goto km
	}
	if qr != 2 {
		goto kq
	}
	E7 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	t8 = E7<<30 | E8
	if qq != 0 {
		goto kr
	}
	t9 = t8
ks:
	CJ = m.Env.PyLong_FromLongLong(m, t9+1)
	a = m.M
	c9 = CJ
	goto I
kq:
	CK = m.G27
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+48))
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	CN = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, e, c8)
	a = m.M
	c9 = CN
	goto I
kr:
	t9 = 0 - t8
	goto ks
kp:
	CQ = m.Env.PyNumber_Add(m, e, c8)
	a = m.M
	c9 = CQ
	goto I
kn:
	qt = 0 - qs
	goto ko
hf:
	qw = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= qw {
		qx = qw
		goto hg
	}
	v = b
	w = c
	x = g
	y = aj
	z = f
	A = e
	B = R
	C = S
	D = T
	E = I
	F = d
	G = 166
	goto a
hh:
	CZ = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[127])))
	if I == qA {
		goto a4
	}
	C0 = m.G5
	if I == C0 {
		goto a5
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	C2 = m.G33
	if C1 != C2 {
		goto kt
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if C3 != 1 {
		goto a5
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hv = ev & 32
	qB = int32(uint32(ev)>>2) & 7
	if qB == 1 {
		goto ku
	}
	if qB != 2 {
		goto kv
	}
	if hv == 0 {
		goto kw
	}
	if ev&64 != 0 {
		goto kx
	}
	qC = 28
ky:
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(I+qC))))
	ew = C4
an:
	if ew == 33 {
		goto a4
	}
a5:
	qJ = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[120])))
	hw = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[140])))
	Dh = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	ex = m.Env.X_PyDict_GetItem_KnownHash(m, Dg, hw, Dh)
	a = m.M
	if ex == 0 {
		goto kz
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qK {
		bu = ex
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = qK + 1
	bu = ex
dk:
	Dl = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Dm = m.G32
	if Dl == Dm {
		goto kA
	}
	ey = bu
	qR = -2147483646
	da = 0
	qS = aM
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Do
	av = Fn8498(m, ey, qS, qR)
	a = m.M
	if da == 0 {
		goto a6
	}
	qT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qT {
		goto a6
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qU
	if qU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
a6:
	qV = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qV {
		goto dl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qW
	if qW != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dl:
	if av == 0 {
		goto a7
	}
	qX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qX {
		goto dm
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qY
	if qY != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dm:
	qZ = 0
	au = Fn8596(m, av, qZ, qZ)
	a = m.M
	if au != 0 {
		goto kC
	}
	eF = 175
ao:
	v = b
	w = c
	x = g
	y = aj
	z = f
	A = e
	B = R
	C = S
	D = T
	E = av
	F = d
	G = eF
	goto a
ce:
	CY = m.Env.PyList_Append(m, c, ft)
	a = m.M
	if CY != -1 {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = aj
		aU = g
		aV = f
		aW = e
		aX = R
		aY = S
		aZ = T
		a0 = I
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	co = b
	cp = ak
	cq = c
	cr = g
	cs = 168
	ct = aj
	cu = f
	cv = e
	cw = R
	cx = S
	cy = T
	cz = I
	cA = d
	goto k
a4:
	qH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Dd = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[142])))
	if qH <= fu {
		goto dn
	}
	if fu <= qH>>1 {
		goto dn
	}
	qI = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < qI {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = qI + 1
kD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fu + 1
	De = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(De+fu<<2))) = fv
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = aj
	aU = g
	aV = f
	aW = e
	aX = R
	aY = S
	aZ = T
	a0 = I
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
kt:
	Dc = m.Env.PyObject_RichCompare(m, I, qA, int32(2))
	a = m.M
	qG = Fn8593(m, Dc)
	a = m.M
	if 0 <= qG {
		goto kE
	}
	v = b
	w = c
	x = g
	y = aj
	z = f
	A = e
	B = R
	C = S
	D = T
	E = I
	F = d
	G = 169
	goto a
kv:
	if hv == 0 {
		goto kF
	}
	if ev&64 != 0 {
		goto kG
	}
	qE = 28
kH:
	qF = I + qE
kI:
	Db = *(*int32)(unsafe.Add(a, uint32(qF)))
	ew = Db
	goto an
kw:
	C8 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(C8))))
	ew = C9
	goto an
ku:
	if hv == 0 {
		goto kJ
	}
	if ev&64 != 0 {
		goto kK
	}
	qD = 28
kL:
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(I+qD))))
	ew = C5
	goto an
kx:
	qC = 20
	goto ky
kJ:
	C6 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6))))
	ew = C7
	goto an
kK:
	qD = 20
	goto kL
kF:
	Da = *(*int32)(unsafe.Add(a, uint32(I)+28))
	qF = Da
	goto kI
kG:
	qE = 20
	goto kH
kE:
	if qG == 0 {
		goto a5
	}
	goto a4
dn:
	Df = m.Env.PyList_Append(m, c, fv)
	a = m.M
	if Df != -1 {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = aj
		aU = g
		aV = f
		aW = e
		aX = R
		aY = S
		aZ = T
		a0 = I
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	co = b
	cp = ak
	cq = c
	cr = g
	cs = 171
	ct = aj
	cu = f
	cv = e
	cw = R
	cx = S
	cy = T
	cz = I
	cA = d
	goto k
a7:
	v = b
	w = c
	x = g
	y = aj
	z = f
	A = e
	B = R
	C = S
	D = T
	E = I
	F = d
	G = 174
	goto a
kz:
	qL = m.Env.PyErr_Occurred(m)
	a = m.M
	if qL == 0 {
		goto kM
	}
	Di = m.G20
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = m.Env.PyErr_GivenExceptionMatches(m, qL, Dj)
	a = m.M
	if Dk == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kM:
	qM = Fn8505(m, hw)
	a = m.M
	if qM == 0 {
		goto a7
	}
	bu = qM
	goto dk
kA:
	hx = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	qN = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qN {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = qN + 1
kN:
	qO = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qO {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = qO + 1
kO:
	qP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qP {
		goto do
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qQ
	if qQ != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
do:
	ey = hx
	qR = 3
	da = hy
	qS = b + 128
	goto kB
kC:
	q0 = 1
	Dp = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[127])))
	if au == q1 {
		fw = q0
		goto a8
	}
	Dq = m.G5
	if au == Dq {
		goto dp
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Ds = m.G33
	if Dr != Ds {
		goto kP
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if Dt != 1 {
		goto dp
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)+16))
	hz = ez & 32
	q2 = int32(uint32(ez)>>2) & 7
	if q2 == 1 {
		goto kQ
	}
	if q2 != 2 {
		goto kR
	}
	if hz == 0 {
		goto kS
	}
	if ez&64 != 0 {
		goto kT
	}
	q3 = 28
kU:
	Du = int32(*(*uint16)(unsafe.Add(a, uint32(au+q3))))
	eA = Du
ap:
	if eA == 33 {
		fw = q0
		goto a8
	}
dp:
	fw = 0
a8:
	q9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q9 {
		goto dq
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ra
	if ra != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dq:
	if fw == 0 {
		goto kV
	}
	rb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+56))
	if rc == 0 {
		goto kW
	}
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	if rd != 0 {
		goto kX
	}
kW:
	DD = *(*int32)(unsafe.Add(a, uint32(rb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = DD
	DE = m.G1
	DF = m.G16
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = m.Env.PyErr_Format(m, DG, DE+72129, b+16)
	a = m.M
	eF = 176
	goto ao
kP:
	q7 = 0
	DC = m.Env.PyObject_RichCompare(m, au, q1, int32(2))
	a = m.M
	q8 = Fn8593(m, DC)
	a = m.M
	if q7 <= q8 {
		fw = q8
		goto a8
	}
	ca = b
	cb = c
	cc = g
	cd = aj
	ce = f
	cf = e
	cg = d
	ch = 175
	ci = av
	cj = T
	ck = S
	cl = au
	cm = q7
	cn = R
	goto m
kR:
	if hz == 0 {
		goto kY
	}
	if ez&64 != 0 {
		goto kZ
	}
	q5 = 28
k0:
	q6 = au + q5
k1:
	DB = *(*int32)(unsafe.Add(a, uint32(q6)))
	eA = DB
	goto ap
kS:
	Dy = *(*int32)(unsafe.Add(a, uint32(au)+28))
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(Dy))))
	eA = Dz
	goto ap
kQ:
	if hz == 0 {
		goto k2
	}
	if ez&64 != 0 {
		goto k3
	}
	q4 = 28
k4:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(au+q4))))
	eA = Dv
	goto ap
kT:
	q3 = 20
	goto kU
k2:
	Dw = *(*int32)(unsafe.Add(a, uint32(au)+28))
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(Dw))))
	eA = Dx
	goto ap
k3:
	q4 = 20
	goto k4
kY:
	DA = *(*int32)(unsafe.Add(a, uint32(au)+28))
	q6 = DA
	goto k1
kZ:
	q5 = 20
	goto k0
dr:
	hK = b
	hL = c
	hM = g
	hN = aj
	hO = f
	hP = e
	hQ = d
	hR = 177
	hS = av
	hT = T
	hU = S
	hV = rU
	hW = 0
	hX = R
	hY = L
	goto dL
r:
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Ei = m.G33
	if hC != Ei {
		goto k5
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rJ {
		bv = aq
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = rJ + 1
	bv = aq
ds:
	rK = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ev
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	Ew = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	rL = 2
	rM = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bw = Fn8600(m, b+148, Ew+rL, rM<<25>>31+int32(uint32(rM)>>(uint(rL)%32))&7)
	a = m.M
	if bw != 0 {
		goto k6
	}
	rN = 0
	bV = b
	bW = c
	bX = g
	bY = aj
	bZ = f
	b0 = e
	b1 = d
	b2 = 179
	b3 = aq
	b4 = T
	b5 = S
	b6 = rN
	b7 = rN
	b8 = R
	b9 = bv
	goto s
dt:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aq = rI
	goto r
kV:
	ri = 0
	L = Fn8596(m, av, ri, ri)
	a = m.M
	if L != 0 {
		goto k7
	}
	eF = 177
	goto ao
kX:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[139])))
	db = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, av, DJ)
	a = m.M
	if db == 0 {
		eF = 176
		goto ao
	}
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[143])))
	fx = m.Env.PyNumber_Add(m, DL, db)
	a = m.M
	if fx == 0 {
		sc = b
		sd = c
		se = aj
		sf = g
		sg = f
		sh = e
		si = R
		sj = S
		sk = T
		sl = d
		sm = 176
		sn = av
		so = db
		sp = 0
		goto bm
	}
	re = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < re {
		goto du
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rf
	if rf != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
du:
	rg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rg {
		aq = fx
		goto r
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rh
	if rh == 0 {
		rI = fx
		goto dt
	}
	aq = fx
	goto r
k7:
	DM = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[143])))
	if L == rj {
		goto dv
	}
	DN = m.G5
	if L == DN {
		goto k8
	}
	DO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	DP = m.G33
	if DO != DP {
		goto k9
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if DQ != 1 {
		goto la
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hA = eB & 32
	rk = int32(uint32(eB)>>2) & 7
	if rk == 1 {
		goto lb
	}
	if rk != 2 {
		goto lc
	}
	if hA == 0 {
		goto ld
	}
	if eB&64 != 0 {
		goto le
	}
	rl = 28
lf:
	DR = int32(*(*uint16)(unsafe.Add(a, uint32(L+rl))))
	eC = DR
aq:
	if eC == 94 {
		rp = 2
		goto lg
	}
la:
	rp = 3
lg:
	rs = base.B2i32(2 == rp)
lh:
	if rs != 0 {
		goto dv
	}
	D3 = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[122])))
	if L != rt {
		goto li
	}
	fy = 1
a9:
	rC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rC {
		goto dw
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rD
	if rD != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dw:
	if fy == 0 {
		aq = av
		goto r
	}
ba:
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[144])))
	fz = m.Env.PyNumber_Add(m, Eh, av)
	a = m.M
	if fz != 0 {
		goto lj
	}
	eF = 178
	goto ao
dv:
	rE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rE {
		goto ba
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rF
	if rF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto ba
k8:
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[122])))
	D2 = m.G5
	fy = base.B2i32(D1 == D2)
	goto a9
k9:
	rq = 0
	DZ = m.Env.PyObject_RichCompare(m, L, rj, int32(2))
	a = m.M
	rr = Fn8593(m, DZ)
	a = m.M
	if rq <= rr {
		rs = rr
		goto lh
	}
	rU = rq
	goto dr
lc:
	if hA == 0 {
		goto lk
	}
	if eB&64 != 0 {
		goto ll
	}
	rn = 28
lm:
	ro = L + rn
ln:
	DY = *(*int32)(unsafe.Add(a, uint32(ro)))
	eC = DY
	goto aq
ld:
	DV = *(*int32)(unsafe.Add(a, uint32(L)+28))
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(DV))))
	eC = DW
	goto aq
lb:
	if hA == 0 {
		goto lo
	}
	if eB&64 != 0 {
		goto lp
	}
	rm = 28
lq:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(L+rm))))
	eC = DS
	goto aq
le:
	rl = 20
	goto lf
lo:
	DT = *(*int32)(unsafe.Add(a, uint32(L)+28))
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(DT))))
	eC = DU
	goto aq
lp:
	rm = 20
	goto lq
lk:
	DX = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ro = DX
	goto ln
ll:
	rn = 20
	goto lm
li:
	D4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	D5 = m.G33
	if D4 != D5 {
		goto lr
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if D6 != 1 {
		goto ls
	}
	eD = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hB = eD & 32
	ru = int32(uint32(eD)>>2) & 7
	if ru == 1 {
		goto lt
	}
	if ru != 2 {
		goto lu
	}
	if hB == 0 {
		goto lv
	}
	if eD&64 != 0 {
		goto lw
	}
	rv = 28
lx:
	D7 = int32(*(*uint16)(unsafe.Add(a, uint32(L+rv))))
	eE = D7
ar:
	if eE == 91 {
		rz = 2
		goto ly
	}
ls:
	rz = 3
ly:
	fy = base.B2i32(2 == rz)
	goto a9
lr:
	rA = 0
	Ef = m.Env.PyObject_RichCompare(m, L, rt, int32(2))
	a = m.M
	rB = Fn8593(m, Ef)
	a = m.M
	if rB < rA {
		rU = rA
		goto dr
	}
	fy = rB
	goto a9
lu:
	if hB == 0 {
		goto lz
	}
	if eD&64 != 0 {
		goto lA
	}
	rx = 28
lB:
	ry = L + rx
lC:
	Ee = *(*int32)(unsafe.Add(a, uint32(ry)))
	eE = Ee
	goto ar
lv:
	Eb = *(*int32)(unsafe.Add(a, uint32(L)+28))
	Ec = int32(*(*uint16)(unsafe.Add(a, uint32(Eb))))
	eE = Ec
	goto ar
lt:
	if hB == 0 {
		goto lD
	}
	if eD&64 != 0 {
		goto lE
	}
	rw = 28
lF:
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(L+rw))))
	eE = D8
	goto ar
lw:
	rv = 20
	goto lx
lD:
	D9 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(D9))))
	eE = Ea
	goto ar
lE:
	rw = 20
	goto lF
lz:
	Ed = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ry = Ed
	goto lC
lA:
	rx = 20
	goto lB
lj:
	rG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rG {
		aq = fz
		goto r
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rH
	if rH != 0 {
		aq = fz
		goto r
	}
	rI = fz
	goto dt
k5:
	Ej = m.G27
	if hC != Ej {
		goto lG
	}
	Ek = m.G27
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+44))
	Em = m.T0[El].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	fA = Em
dx:
	if fA != 0 {
		bv = fA
		goto ds
	}
	v = b
	w = c
	x = g
	y = aj
	z = f
	A = e
	B = R
	C = S
	D = T
	E = aq
	F = d
	G = 179
	goto a
lG:
	En = m.G25
	if hC == En {
		Eo = m.G25
		Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+44))
		Eq = m.T0[Ep].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		fA = Eq
		goto dx
	}
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[145])))
	Et = m.Env.PyObject_Format(m, aq, Es)
	a = m.M
	fA = Et
	goto dx
k6:
	rO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rO {
		goto dy
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rP
	if rP != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dy:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rQ <= fB {
		goto dz
	}
	if fB <= rQ>>1 {
		goto dz
	}
	rR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rR {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = rR + 1
lH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fB + 1
	Ex = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(Ex+fB<<2))) = bw
lI:
	rS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rS {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = aj
		aU = g
		aV = f
		aW = e
		aX = R
		aY = S
		aZ = T
		a0 = aq
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rT
	if rT != 0 {
		a4 = q
		a5 = as
		a6 = at
		aR = b
		a7 = ak
		aS = c
		aT = aj
		aU = g
		aV = f
		aW = e
		aX = R
		aY = S
		aZ = T
		a0 = aq
		a1 = d
		a2 = ah
		a8 = aM
		a9 = aN
		ba = aL
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a4 = q
	a5 = as
	a6 = at
	aR = b
	a7 = ak
	aS = c
	aT = aj
	aU = g
	aV = f
	aW = e
	aX = R
	aY = S
	aZ = T
	a0 = aq
	a1 = d
	a2 = ah
	a8 = aM
	a9 = aN
	ba = aL
	goto f
dz:
	Ey = m.Env.PyList_Append(m, c, bw)
	a = m.M
	if Ey != -1 {
		goto lI
	}
	rY = b
	rZ = c
	r0 = aj
	r1 = g
	r2 = f
	r3 = e
	r4 = R
	r5 = S
	r6 = T
	r7 = aq
	r8 = d
	r9 = 179
	sa = bw
	sb = 0
	goto bn
dQ:
	sZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if sZ == 0 {
		goto dA
	}
	EB = m.G20
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	ED = m.Env.PyErr_GivenExceptionMatches(m, sZ, EC)
	a = m.M
	if ED != 0 {
		goto lJ
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 181
	goto a
dA:
	s0 = Fn8505(m, hH)
	a = m.M
	if s0 != 0 {
		bx = s0
		goto be
	}
	v = b
	w = c
	x = g
	y = h
	z = f
	A = J
	B = l
	C = j
	D = n
	E = r
	F = d
	G = 181
	goto a
lJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dA
dR:
	hI = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	s1 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < s1 {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = s1 + 1
lK:
	s2 = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < s2 {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = s2 + 1
lL:
	s3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < s3 {
		goto dB
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = s4
	if s4 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dB:
	eH = hI
	dr = hJ
	s5 = 2
	s6 = b + 128
	goto dS
dT:
	tb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tb <= fH {
		goto dC
	}
	if fH <= tb>>1 {
		goto dC
	}
	tc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < tc {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = tc + 1
lM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fH + 1
	EG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(EG+fH<<2))) = by
lN:
	td = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < td {
		eI = J
		goto t
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = te
	if te != 0 {
		eI = J
		goto t
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	eI = J
	goto t
dC:
	EH = m.Env.PyList_Append(m, c, by)
	a = m.M
	if EH != -1 {
		goto lN
	}
	bz = b
	bA = c
	bB = g
	bC = h
	bD = f
	bE = J
	bF = d
	bG = 181
	bH = r
	bI = n
	bJ = j
	bK = by
	bL = 0
	bM = l
	goto n
}
