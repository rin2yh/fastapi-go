//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p12"
	"unsafe"
)

func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	b = 0
a:
	return b
}
func Fn5953(m *base.Module, l0 int32) int32 {
	a := m.M
	var Bo, p, Bp, gK, Bq, Br, Bs, gL, gM, eF, fm, gN, gO, gP, gQ, gR int32
	var gS, fn, Bt, Bu, Bv, Bw, fo, gT, fp, gU, Bx, gV, fq, By, gW, Bz int32
	var gX, gY, gZ, g0, g1, g2, g3, fr, bd, dH, g4, g5, fs, BA, BB, cF int32
	var eG, cb, BC, BD, g6, g7, BE, g8, g9, ft, dI, BF, BG, fu, eH, fv int32
	var fw, eI, eJ, fx, eK, fy, fz, BH, ha, hb, eL, BI, eM, hc, hd, BJ int32
	var he, hf, BK, bD, hg, BL, hh, BM, hi, BN, hj, BO, hk, BP, hl, BQ int32
	var hm, BR, hn, ho, hp, fA, fB, BS, BT, BU, hq, fC, BV, hr, BW, hs int32
	var BX, ht, BY, dJ, dK, hu, hv, hw, hx, hy, BZ, hz, B0, B1, B2, hA int32
	var dL, hB, hC, hD, hE, B3, B4, hF, B5, B6, B7, B8, fD, B9, Ca, Cb int32
	var Cc, fE, Cd, Ce, hG, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, cG, Cn, Co int32
	var cH, hH, Cp, Cq, Cr, hI, hJ, fF, dM, Cs, Ct, cI, hK, Cu, Cv, Cw int32
	var hL, hM, fG, Cx, Cy, fH, Cz, bt, hN, hO, eN, hP, cJ, hQ, CA, CB int32
	var CC, hR, hS, cK, hT, CD, CE, CF, hU, hV, hW, hX, fI, CG, CH, fJ int32
	var CI, bu, hY, hZ, eO, h0, cL, h1, CJ, CK, CL, h2, h3, cM, h4, CM int32
	var CN, CO, h5, h6, h7, h8, h9, CP, fK, fL, CQ, cc, ia, CR, ib, cN int32
	var ic, CS, CT, CU, id, ie, ig, ih, eP, CV, CW, fM, CX, aW, eQ, ii int32
	var ij, ik, bE, il, cO, im, CY, CZ, C0, in, io, cP, ip, C1, C2, C3 int32
	var iq, ir, cQ, is, C4, C5, C6, it, iu, cR, iv, C7, C8, C9, iw, ix int32
	var iy, iz, iA, Da, fN, iB, Db, cd, iC, Dc, iD, cS, iE, Dd, De, Df int32
	var iF, iG, iH, iI, iJ, Dg, fO, iK, Dh, ce, iL, Di, iM, cT, iN, Dj int32
	var Dk, Dl, iO, iP, iQ, iR, iS, Dm, fP, fQ, Dn, cf, Do, iT, cU, iU int32
	var Dp, Dq, Dr, iV, iW, iX, iY, fR, Ds, fS, Dt, bf, fT, iZ, i0, cV int32
	var i1, cW, i2, Du, Dv, Dw, i3, i4, cX, i5, Dx, Dy, Dz, i6, i7, cY int32
	var i8, DA, DB, DC, i9, ja, jb, jc, jd, DD, fU, fV, DE, cg, DF, je int32
	var cZ, jf, DG, DH, DI, jg, jh, ji, jj, fW, DJ, DK, fX, DL, bv, jk int32
	var jl, eR, jm, c0, jn, DM, DN, DO, jo, jp, c1, jq, DP, DQ, DR, jr int32
	var js, jt, ju, fY, DS, fZ, DT, DU, ch, jv, DV, jw, c2, jx, DW, DX int32
	var DY, jy, jz, jA, jB, f0, DZ, eS, D0, D1, ci, jC, D2, jD, c3, jE int32
	var D3, D4, D5, jF, jG, jH, jI, D6, D7, c4, jJ, aQ, jK, jL, jM, be int32
	var eT, jN, jO, bo, jP, eU, jQ, jR, D8, aM, eV, jS, D9, Ea, jT, jU int32
	var jV, Eb, Ec, Ed, eW, Ee, Ef, jW, jX, Eg, Eh, Ei, eX, Ej, Ek, jY int32
	var jZ, El, Em, En, eY, Eo, Ep, j0, j1, Eq, Er, Es, eZ, Et, Eu, j2 int32
	var f1, Ev, Ew, cj, j3, Ex, j4, j5, Ey, Ez, EA, j6, j7, j8, j9, ka int32
	var kb, kc, kd, EB, EC, c5, aX, ke, kf, kg, e0, ac, kh, ki, kj, af int32
	var kk, kl, km, ED, Z, kn, ko, EE, EF, kp, kq, kr, ap, e1, bz, ks int32
	var kt, EG, EH, EI, EJ, EK, EL, ku, EM, EN, kv, kw, kx, ky, H, kz int32
	var kA, EO, EP, EQ, kB, kC, ER, ES, ET, kD, kE, EU, EV, EW, kF, kG int32
	var EX, EY, EZ, kH, kI, E0, E1, E2, kJ, kK, E3, E4, E5, kL, kM, E6 int32
	var E7, E8, kN, kO, E9, Fa, Fb, kP, kQ, Fc, Fd, Fe, kR, kS, Ff, Fg int32
	var Fh, kT, kU, Fi, Fj, Fk, kV, kW, Fl, Fm, Fn, kX, kY, Fo, Fp, Fq int32
	var kZ, k0, Fr, Fs, Ft, k1, k2, Fu, Fv, Fw, k3, k4, Fx, Fy, Fz, k5 int32
	var k6, FA, FB, FC, k7, k8, FD, FE, FF, k9, la, FG, FH, FI, lb, lc int32
	var FJ, FK, FL, ld, le, FM, FN, FO, lf, lg, FP, FQ, FR, lh, li, FS int32
	var FT, FU, lj, lk, FV, FW, FX, ll, lm, FY, FZ, F0, ln, lo, F1, F2 int32
	var F3, lp, lq, F4, F5, F6, lr, ls, F7, F8, F9, lt, lu, Ga, Gb, Gc int32
	var lv, lw, Gd, Ge, Gf, lx, Gg, Gh, Gi, ly, Gj, Gk, Gl, dN, Gm, Gn int32
	var Go, Gp, J, Gq, Gr, aI, Gs, Gt, lz, Gu, Gv, lA, Gw, Gx, Gy, lB int32
	var Gz, GA, GB, lC, GC, GD, GE, lD, GF, GG, GH, lE, GI, GJ, GK, lF int32
	var GL, GM, GN, lG, GO, GP, GQ, lH, GR, GS, GT, lI, GU, GV, GW, lJ int32
	var GX, GY, GZ, lK, G4, Ha, Hb, lL, Hc, Hd, He, lM, Hf, Hg, Hh, lN int32
	var Hi, Hj, Hk, lO, Hl, Hm, Hn, lP, Ho, Hp, Hq, lQ, Hr, Hs, Ht, lR int32
	var Hu, Hv, Hw, lS, Hx, Hy, Hz, lT, HA, HB, HC, lU, HD, HE, dO, HF int32
	var HG, HH, lV, HI, HJ, lW, lX, lY, lZ, bF, l1, l2, HK, HL, HM, dP int32
	var HN, HO, HP, HQ, bA, HR, dQ, HS, HT, HU, l3, HV, HW, l4, l5, l6 int32
	var l7, HX, HY, bG, HZ, l8, l9, ma, mb, H0, H1, H2, mc, md, me, mf int32
	var mg, mh, mi, mj, H3, H4, c6, aY, mk, ml, mm, mn, B, mo, mp, y int32
	var mq, mr, ms, H5, s, H6, H7, mt, mu, f2, D, H8, H9, bH, Ia, mv int32
	var Ib, mw, Ic, Id, bI, mx, my, mz, Ie, If, Ig, mA, Ih, Ii, mB, mC int32
	var mD, mE, aA, n, mF, Ij, Ik, Il, mG, Im, In, Io, mH, Ip, Iq, Ir int32
	var mI, Is, It, Iu, mJ, Iv, Iw, Ix, mK, Iy, Iz, IA, mL, IB, IC, ID int32
	var mM, IE, IF, IG, mN, IH, II, IJ, mO, IK, IL, IM, mP, IN, IO, IP int32
	var mQ, IQ, IR, IS, mR, IT, IU, IV, mS, IW, IX, IY, mT, IZ, I0, I1 int32
	var mU, I2, I3, I4, mV, I5, I6, I7, mW, I8, I9, Ja, mX, Jb, Jc, Jd int32
	var mY, Je, Jf, Jg, mZ, Jh, Ji, Jj, m0, Jk, Jl, Jm, m1, Jn, Jo, Jp int32
	var m2, Jq, Jr, Js, m3, Jt, Ju, Jv, m4, Jw, Jx, Jy, m5, Jz, JA, JB int32
	var m6, JC, JD, JE, m7, JF, JG, JH, m8, JI, JJ, JK, m9, JL, JM, JN int32
	var na, JO, JP, JQ, dR, JR, JS, JT, JU, Y, JV, JW, aN, JX, JY, nb int32
	var JZ, J0, nc, J1, J2, J3, nd, J4, J5, J6, ne, J7, J8, J9, nf, Ka int32
	var Kb, Kc, ng, Kd, Ke, Kf, nh, Kg, Kh, Ki, ni, Kj, Kk, Kl, nj, Km int32
	var Kn, Ko, nk, Kp, Kq, Kr, nl, Ks, Kt, Ku, nm, Kv, Kw, Kx, nn, Ky int32
	var Kz, KA, no, KB, KC, KD, np, KE, KF, KG, nq, KH, KI, KJ, nr, KK int32
	var KL, KM, ns, KN, KO, KP, nt, KQ, KR, KS, nu, KT, KU, KV, nv, KW int32
	var KX, dS, KY, KZ, K0, nw, K1, K2, nx, ny, nz, K3, K4, bJ, e2, e3 int32
	var e4, nA, nB, nC, nD, K5, nE, nF, nG, nH, K6, K7, K8, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, K9, La, c7, aR, nQ, nR, nS, v, nT, nU, z int32
	var nV, nW, Lb, t, nX, Lc, Ld, nY, nZ, f3, E, f4, Le, Lf, bK, Lg int32
	var n0, Lh, n1, Li, Lj, bL, n2, n3, n4, Lk, Ll, Lm, n5, Ln, Lo, n6 int32
	var n7, n8, n9, ax, o, oa, ob, Lp, Lq, Lr, oc, od, Ls, Lt, Lu, oe int32
	var of, Lv, Lw, Lx, og, oh, Ly, Lz, LA, oi, oj, LB, LC, LD, ok, ol int32
	var LE, LF, LG, om, on, LH, LI, LJ, oo, op, LK, LL, LM, oq, or, LN int32
	var LO, LP, os, ot, LQ, LR, LS, ou, ov, LT, LU, LV, ow, ox, LW, LX int32
	var LY, oy, oz, LZ, L0, L3, oA, oB, L5, L7, Ma, oC, oD, Mb, Mc, Md int32
	var oE, oF, Me, Mf, Mg, oG, oH, Mh, Mi, Mj, oI, oJ, Mk, Ml, Mm, oK int32
	var oL, Mn, Mo, Mp, oM, oN, Mq, Mr, Ms, oO, oP, Mt, Mu, Mv, oQ, oR int32
	var Mw, Mx, My, oS, oT, Mz, MA, MB, oU, oV, MC, MD, ME, oW, oX, MF int32
	var MG, MH, oY, oZ, MI, MJ, MK, o0, o1, ML, MM, MN, o2, o3, MO, MP int32
	var MQ, o4, o5, MR, MS, MT, o6, o7, MU, MV, MW, o8, o9, MX, MY, MZ int32
	var pa, M0, M1, M2, dT, M3, M4, M5, M6, K, M7, M8, aF, M9, Na, pb int32
	var Nb, Nc, pc, Nd, Ne, Nf, pd, Ng, Nh, Ni, pe, Nj, Nk, Nl, pf, Nm int32
	var Nn, No, pg, Np, Nq, Nr, ph, Ns, Nt, Nu, pi, Nv, Nw, Nx, pj, Ny int32
	var Nz, NA, pk, NB, NC, ND, pl, NE, NF, NG, pm, NH, NI, NJ, pn, NK int32
	var NL, NM, po, NN, NO, NP, pp, NQ, NR, NS, pq, NT, NU, NV, pr, NW int32
	var NX, NY, ps, NZ, N0, N1, pt, N2, N3, N4, pu, N5, N6, N7, pv, N8 int32
	var N9, Oa, pw, Ob, Oc, dU, Od, Oe, Of, px, Og, Oh, py, pz, pA, Oi int32
	var Oj, bM, Ok, pB, pC, pD, pE, Ol, Om, On, pF, pG, pH, pI, pJ, pK int32
	var pL, pM, Oo, Op, c8, aS, pN, pO, pP, w, pQ, pR, pS, pT, A, e5 int32
	var pU, pV, Oq, u, f5, pW, Or, Os, pX, pY, f6, F, Ot, Ou, bN, Ov int32
	var pZ, Ow, p0, Ox, Oy, bO, p1, p2, p3, Oz, OA, OB, p4, OC, OD, p5 int32
	var p6, p7, p8, av, l, p9, qa, OE, OF, OG, qb, qc, OH, OI, OJ, qd int32
	var qe, OK, OL, OM, qf, qg, ON, OO, OP, qh, qi, OQ, OR, OS, qj, qk int32
	var OT, OU, OV, ql, qm, OW, OX, OY, qn, qo, OZ, O0, O1, qp, qq, O2 int32
	var O3, O4, qr, qs, O5, O6, O7, qt, qu, O8, O9, Pa, qv, qw, Pb, Pc int32
	var Pd, qx, qy, Pe, Pf, Pg, qz, qA, Ph, Pi, Pj, qB, qC, Pk, Pl, Pm int32
	var qD, qE, Pn, Po, Pp, qF, qG, Pq, Pr, Ps, qH, qI, Pt, Pu, Pv, qJ int32
	var qK, Pw, Px, Py, qL, qM, Pz, PA, PB, qN, qO, PC, PD, PE, qP, qQ int32
	var PF, PG, PH, qR, qS, PI, PJ, PK, qT, qU, PL, PM, PN, qV, qW, PO int32
	var PP, PQ, qX, qY, PR, PS, PT, qZ, q0, PU, PV, PW, q1, q2, PX, PY int32
	var PZ, q3, q4, P0, P1, P2, q5, q6, P3, P4, P5, q7, q8, P6, P7, P8 int32
	var q9, ra, P9, Qa, Qb, rb, Qc, Qd, Qe, dV, Qf, Qg, Qh, Qi, L, Qj int32
	var Qk, aG, Ql, Qm, rc, Qn, Qo, rd, Qp, Qq, Qr, re, Qs, Qt, Qu, rf int32
	var Qv, Qw, Qx, rg, Qy, Qz, QA, rh, QB, QC, QD, ri, QE, QF, QG, rj int32
	var QH, QI, QJ, rk, QK, QL, QM, rl, QN, QO, QP, rm, QQ, QR, QS, rn int32
	var QT, QU, QV, ro, QW, QX, QY, rp, QZ, Q0, Q1, rq, Q2, Q3, Q4, rr int32
	var Q5, Q6, Q7, rs, Q8, Q9, Ra, rt, Rb, Rc, Rd, ru, Re, Rf, Rg, rv int32
	var Rh, Ri, Rj, rw, Rk, Rl, Rm, rx, Rn, Ro, dW, Rp, Rq, Rr, ry, Rs int32
	var Rt, rz, rA, rB, Ru, Rv, bP, Rw, rC, rD, rE, rF, Rx, Ry, Rz, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, RA, RB, c9, rO, aT, f7, rP, rQ, rR int32
	var ag, e6, rS, rT, ah, f8, dX, rU, rV, RC, ae, f9, rW, RD, RE, rX int32
	var rY, ga, aw, gb, RF, RG, bQ, RH, rZ, RI, r0, RJ, RK, bR, r1, r2 int32
	var r3, RL, RM, RN, r4, RO, RP, r5, r6, r7, r8, I, r9, sa, sb, RQ int32
	var RR, RS, sc, sd, RT, RU, RV, se, sf, RW, RX, RY, sg, sh, RZ, R0 int32
	var R1, si, sj, R2, R3, R4, sk, sl, R5, R6, R7, sm, sn, R8, R9, Sa int32
	var so, sp, Sb, Sc, Sd, sq, sr, Se, Sf, Sg, ss, st, Sh, Si, Sj, su int32
	var sv, Sk, Sl, Sm, sw, sx, Sn, So, Sp, sy, sz, Sq, Sr, Ss, sA, sB int32
	var St, Su, Sv, sC, sD, Sw, Sx, Sy, sE, sF, Sz, SA, SB, sG, sH, SC int32
	var SD, SE, sI, sJ, SF, SG, SH, sK, sL, SI, SJ, SK, sM, sN, SL, SM int32
	var SN, sO, sP, SO, SP, SQ, sQ, sR, SR, SS, ST, sS, sT, SU, SV, SW int32
	var sU, sV, SX, SY, SZ, sW, sX, S0, S1, S2, sY, sZ, S3, S4, S5, s0 int32
	var s1, S6, S7, S8, s2, s3, S9, Ta, Tb, s4, s5, Tc, Td, Te, s6, s7 int32
	var Tf, Tg, Th, s8, s9, Ti, Tj, Tk, ta, Tl, Tm, Tn, dY, To, Tp, Tq int32
	var Tr, N, Ts, Tt, aJ, Tu, Tv, tb, Tw, Tx, tc, Ty, Tz, TA, td, TB int32
	var TC, TD, te, TE, TF, TG, tf, TH, TI, TJ, tg, TK, TL, TM, th, TN int32
	var TO, TP, ti, TQ, TR, TS, tj, TT, TU, TV, tk, TW, TX, TY, tl, TZ int32
	var T1, T2, tm, T3, T4, T5, tn, T6, T7, T8, to, T9, Ua, Ub, tp, Uc int32
	var Ud, Ue, tq, Uf, Ug, Uh, tr, Ui, Uj, Uk, ts, Ul, Um, Un, tt, Uo int32
	var Up, Uq, tu, Ur, Us, Ut, tv, Uu, Uv, Uw, tw, Ux, Uy, dZ, Uz, UA int32
	var UB, tx, UC, UD, ty, tz, tA, UE, UF, bS, tB, UG, tC, tD, tE, tF int32
	var UH, UI, UJ, tG, tH, tI, tJ, tK, tL, tM, tN, UK, UL, da, aZ, tO int32
	var tP, tQ, e7, r, tR, tS, tT, x, tU, tV, tW, UM, q, tX, tY, tZ int32
	var t0, t1, gc, t2, UN, UO, t3, t4, t5, C, ar, j, t6, UP, UQ, UR int32
	var t7, US, UT, UU, t8, UV, UW, UX, t9, UY, UZ, U0, ua, U1, U2, U3 int32
	var ub, U4, U5, U6, uc, U7, U8, U9, ud, Va, Vb, Vc, ue, Vd, Ve, Vf int32
	var uf, Vg, Vh, Vi, ug, Vj, Vk, Vl, uh, Vm, Vn, Vo, ui, Vp, Vq, Vr int32
	var uj, Vs, Vt, Vu, uk, Vv, Vw, Vx, ul, Vy, Vz, VA, um, VB, VC, VD int32
	var un, VE, VF, VG, uo, VH, VI, VJ, up, VK, VL, VM, uq, VN, VO, VP int32
	var ur, VQ, VR, VS, us, VT, VU, VV, ut, VW, VX, VY, uu, VZ, V0, V1 int32
	var uv, V2, V3, V4, uw, V5, V6, V7, ux, V8, V9, Wa, uy, Wb, Wc, Wd int32
	var uz, We, Wf, Wg, uA, Wh, Wi, Wj, uB, Wk, Wl, Wm, uC, Wn, Wo, Wp int32
	var uD, Wq, Wr, Ws, d0, Wt, Wu, Wv, Ww, O, Wx, Wy, aH, Wz, WA, uE int32
	var WB, WC, uF, WD, WE, WF, uG, WG, WH, WI, uH, WJ, WK, WL, uI, WM int32
	var WN, WO, uJ, WP, WQ, WR, uK, WS, WT, WU, uL, WV, WW, WX, uM, WY int32
	var WZ, W0, uN, W1, W2, W3, uO, W4, W5, W6, uP, W7, W8, W9, uQ, Xa int32
	var Xb, Xc, uR, Xd, Xe, Xf, uS, Xg, Xh, Xi, uT, Xj, Xk, Xl, uU, Xm int32
	var Xn, Xo, uV, Xp, Xq, Xr, uW, Xs, Xt, Xu, uX, Xv, Xw, Xx, uY, Xy int32
	var Xz, XA, uZ, XB, XC, d1, XD, XE, XF, u0, XG, XH, u1, u2, u3, u4 int32
	var gd, bT, u5, u6, XI, XJ, XK, d2, XL, XM, XN, XO, bB, XP, d3, XQ int32
	var XR, XS, u7, XT, XU, u8, u9, va, vb, XV, XW, bU, XX, vc, vd, ve int32
	var vf, XY, XZ, X0, vg, vh, vi, vj, vk, vl, vm, vn, X1, X2, db, a0 int32
	var vo, vp, vq, vr, ai, vs, vt, dc, at, vu, vv, vw, X3, aq, X4, X5 int32
	var vx, vy, e8, aB, G, vz, X6, X7, X8, vA, X9, Ya, Yb, vB, Yc, Yd int32
	var Ye, vC, Yf, Yg, Yh, vD, Yi, Yj, Yk, vE, Yl, Ym, Yn, vF, Yo, Yp int32
	var Yq, vG, Yr, Ys, Yt, vH, Yu, Yv, Yw, vI, Yx, Yy, Yz, vJ, YA, YB int32
	var YC, vK, YD, YE, YF, vL, YG, YH, YI, vM, YJ, YK, YL, vN, YM, YN int32
	var YO, vO, YP, YQ, YR, vP, YS, YT, YU, vQ, YV, YW, YX, vR, YY, YZ int32
	var Y0, vS, Y1, Y2, Y3, vT, Y4, Y5, Y6, vU, Y7, Y8, Y9, vV, Za, Zb int32
	var Zc, vW, Zd, Ze, Zf, vX, Zg, Zh, Zi, vY, Zj, Zk, Zl, vZ, Zm, Zn int32
	var Zo, v0, Zp, Zq, Zr, v1, Zs, Zt, Zu, v2, Zv, Zw, Zx, v3, Zy, Zz int32
	var ZA, v4, ZB, ZC, ZD, v5, ZE, ZF, ZG, d4, ZH, ZI, ZJ, ZK, P, ZL int32
	var ZM, aK, ZN, ZO, v6, ZP, ZQ, v7, ZR, ZS, ZT, v8, ZU, ZV, ZW, v9 int32
	var ZX, ZY, ZZ, wa, Z0, Z1, Z2, wb, Z3, Z4, Z5, wc, Z6, Z7, Z8, wd int32
	var Z9, aaa, aab, we, aac, aad, aae, wf, aaf, aag, aah, wg, aai, aaj, aak, wh int32
	var aal, aam, aan, wi, aao, aap, aaq, wj, aar, aas, aat, wk, aau, aav, aaw, wl int32
	var aax, aay, aaz, wm, aaA, aaB, aaC, wn, aaD, aaE, aaF, wo, aaG, aaH, aaI, wp int32
	var aaJ, aaK, aaL, wq, aaM, aaN, aaO, wr, aaP, aaQ, d5, aaR, aaS, aaT, ws, aaU int32
	var aaV, wt, wu, wv, ww, aaW, aaX, bV, aaY, wx, wy, wz, wA, aaZ, aa0, aa1 int32
	var wB, wC, wD, wE, wF, wG, wH, wI, aa2, aa3, dd, aU, wJ, wK, wL, as int32
	var wM, wN, ay, e9, wO, wP, aa4, au, wQ, aa5, aa6, wR, wS, aC, ge, k int32
	var wT, aa7, aa8, aa9, wU, aba, abb, abc, wV, abd, abe, abf, wW, abg, abh, abi int32
	var wX, abj, abk, abl, wY, abm, abn, abo, wZ, abp, abq, abr, w0, abs, abt, abu int32
	var w1, abv, abw, abx, w2, aby, abz, abA, w3, abB, abC, abD, w4, abE, abF, abG int32
	var w5, abH, abI, abJ, w6, abK, abL, abM, w7, abN, abO, abP, w8, abQ, abR, abS int32
	var w9, abT, abU, abV, xa, abW, abX, abY, xb, abZ, ab0, ab1, xc, ab2, ab3, ab4 int32
	var xd, ab5, ab6, ab7, xe, ab8, ab9, aca, xf, acb, acc, acd, xg, ace, acf, acg int32
	var xh, ach, aci, acj, xi, ack, acl, acm, xj, acn, aco, acp, xk, acq, acr, acs int32
	var xl, act, acu, acv, xm, acw, acx, acy, xn, acz, acA, acB, xo, acC, acD, acE int32
	var xp, acF, acG, acH, d6, acI, acJ, acK, acL, Q, acM, acN, aL, acO, acP, xq int32
	var acQ, acR, xr, acS, acT, acU, xs, acV, acW, acX, xt, acY, acZ, ac0, xu, ac1 int32
	var ac2, ac3, xv, ac4, ac5, ac6, xw, ac7, ac8, ac9, xx, ada, adb, adc, xy, add int32
	var ade, adf, xz, adg, adh, adi, xA, adj, adk, adl, xB, adm, adn, ado, xC, adp int32
	var adq, adr, xD, ads, adt, adu, xE, adv, adw, adx, xF, ady, adz, adA, xG, adB int32
	var adC, adD, xH, adE, adF, adG, xI, adH, adI, adJ, xJ, adK, adL, adM, xK, adN int32
	var adO, adP, xL, adQ, adR, d7, adS, adT, adU, xM, adV, adW, xN, xO, xP, xQ int32
	var adX, adY, bW, xR, xS, xT, xU, xV, xW, adZ, xX, xY, xZ, x0, ad0, ad1 int32
	var ad2, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, gf, ad3, yb, ad4, ad int32
	var bj, yc, yd, ad5, ad6, ad7, ye, yf, ad8, ad9, aea, yg, yh, aeb, aec, aed int32
	var yi, yj, aee, aef, aeg, yk, yl, aeh, aei, aej, aek, ael, aem, ym, aen, aeo int32
	var yn, yo, yp, yq, aep, aeq, aer, yr, aes, aet, aeu, aev, ys, yt, aew, aex int32
	var aey, yu, aez, aeA, aeB, aeC, yv, yw, aeD, aeE, aeF, yx, aeG, aeH, aeI, aeJ int32
	var yy, gg, yz, aeK, aeL, de, aeM, aeN, gh, aeO, ck, yA, cl, yB, yC, yD int32
	var yE, aeP, aeQ, aeR, yF, aeS, aeT, yG, yH, yI, yJ, aeU, aeV, df, aeW, aeX int32
	var aeY, gi, aeZ, cm, yK, cn, yL, yM, yN, yO, yP, ae0, ae1, ae2, yQ, ae3 int32
	var ae4, yR, yS, yT, yU, bX, yV, yW, ae5, ae6, ae7, d8, ae8, ae9, afa, afb int32
	var bC, afc, d9, afd, afe, aff, yX, afg, afh, yY, yZ, y0, y1, y2, afi, afj int32
	var afk, bw, afl, gj, afm, afn, dg, afo, gk, afp, co, y3, ea, y4, y5, y6 int32
	var y7, y8, y9, dh, za, zb, zc, zd, ze, afq, afr, afs, zf, zg, zh, zi int32
	var zj, zk, aft, afu, di, a1, zl, zm, zn, aP, zo, zp, aV, zq, zr, afv int32
	var aO, zs, zt, zu, afw, afx, zv, zw, zx, bY, zy, zz, zA, afy, afz, afA int32
	var afB, afC, afD, zB, afE, afF, zC, zD, zE, zF, afG, afH, afI, zG, afJ, afK int32
	var afL, afM, zH, fa, afN, afO, bp, afP, fb, afQ, afR, dj, afS, gl, afT, cp int32
	var zI, eb, zJ, zK, zL, zM, zN, zO, dk, zP, zQ, zR, zS, afU, afV, afW int32
	var zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, afX, afY, bZ, afZ, af0, cq int32
	var z3, af1, af2, dl, z4, z5, z6, dm, z7, z8, z9, Aa, Ab, dn, Ac, Ad int32
	var Ae, Af, Ag, Ah, Ai, af3, af4, af5, Aj, Ak, do, Al, Am, af6, af7, af8 int32
	var An, Ao, Ap, cr, cs, ct, cu, Aq, gm, bq, br, bs, Ar, dp, gn, az int32
	var As, At, gp, Au, aD, aj, ak, al, am, an, ao, Av, Aw, Ax, Ay, Az int32
	var AA, AB, AC, gq, ec, ed, ee, ef, eg, eh, AD, a2, a3, a4, a5, a6 int32
	var AE, AF, gr, AG, AH, aE, gs, gt, gu, gv, gw, ei, ej, ek, el, em int32
	var en, AI, AJ, gx, fc, AK, AL, AM, gy, a7, a8, a9, ba, bb, bc, AN int32
	var fd, fe, AO, bk, bl, bm, bn, AP, bx, by, b0, b1, b2, b3, AQ, cv int32
	var cw, cx, cy, cz, cA, AR, bg, bh, bi, gz, gA, gB, gC, AS, AT, AU int32
	var AV, AW, AX, eo, ep, eq, er, es, et, b4, b5, b6, b7, b8, b9, ca int32
	var c, b, d, e, f, g, h, i, AY, AZ, R, S, T, U, V, W int32
	var X, A0, A1, eu, ev, ew, ex, ey, ez, dq, dr, ds, dt, du, dv, A2 int32
	var A3, dw, dx, dy, dz, dA, gD, dB, dC, dD, dE, dF, dG, A4, A5, eA int32
	var eB, eC, eD, eE, ff, fg, fh, fi, fj, A6, A7, cB, cC, cD, cE, A8 int32
	var A9, Ba, Bb, fk, Bc, Bd, Be, gE, gF, Bf, Bg, af9, aga, agb, gG, gH int32
	var Bh, Bi, aa, ab, agc, Bj, agd, age, gI, Bk, fl, agf, Bl, Bm, agg, agh int32
	var agi, agj, agk, agl, Bn, gJ int32
	var agm, agn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bx, Ex, Gq, Gr, HR, HZ, JV, JW, K5, M7, M8, Ok, Qj, Qk, Rw, Ts
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Tt, UG, Wx, Wy, XP, XX, ZL, ZM, aaY, acM, acN, adZ, afc, afl, afP
	Bo = m.G0
	p = Bo - 256
	m.G0 = p
	Bp = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[0])))
	if gK == 0 {
		goto c2
	}
	if gK != l0 {
		goto c3
	}
	gJ = 0
Y:
	m.G0 = p + 256
	return gJ
c2:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gL + 1
c4:
	gM = m.G1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[0]))) = l0
	eF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[1]))) = eF
	fm = 0
	if eF != 0 {
		goto c5
	}
	aa = 1
	ab = fm
c:
	agc = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[0])))
	if Bj == 0 {
		goto c6
	}
	agd = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[1])))
	if ab^1|base.B2i32(age == 0) != 0 {
		fl = Bj
		goto c7
	}
	gI = m.G1
	Fn5981(m, gI+21533, aa, gI+1665)
	a = m.M
	Bk = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[0])))
	if Bk == 0 {
		goto q
	}
	fl = Bk
c7:
	agf = m.G1
	*(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[0]))) = 0
	Bl = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Bl {
		goto q
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Bm
	if Bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
q:
	agk = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[0])))
	if agl != 0 {
		goto c8
	}
	Bn = -1
c9:
	gJ = Bn
	goto Y
c3:
	Bq = m.G1
	Br = m.G6
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	m.Env.PyErr_SetString(m, Bs, Bq+101456)
	a = m.M
	gJ = -1
	goto Y
c5:
	gN = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < gN {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = gN + 1
da:
	gO = m.G1
	gP = m.Env.PyImport_AddModuleRef(m, gO+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[2]))) = gP
	if gP == 0 {
		aa = 1
		ab = fm
		goto c
	}
	gQ = m.G1
	gR = m.Env.PyImport_AddModuleRef(m, gQ+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[3]))) = gR
	if gR == 0 {
		aa = 1
		ab = fm
		goto c
	}
	gS = 0
	fn = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[0])))
	Bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[2])))
	Bv = m.Env.PyObject_SetAttrString(m, Bt, fn+87812, Bu)
	a = m.M
	if !(gS <= Bv) {
		aa = 1
		ab = gS
		goto c
	}
	Bw = m.G7
	fo = *(*int32)(unsafe.Add(a, uint32(Bw)))
	if fo&-65536 == 51314688 {
		goto db
	}
	gT = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(fo) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(fo)>>(uint(gT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	fp = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = fp + 21538
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fp + 57452
	gU = p + 48
	Bx = m.Env.PyOS_snprintf(m, gU, int32(200), fp+78831, p+gT)
	a = m.M
	gV = 1
	fq = 0
	By = m.Env.PyErr_WarnEx(m, fq, gU, gV)
	a = m.M
	if By < fq {
		aa = gV
		ab = fq
		goto c
	}
db:
	gW = 0
	Bz = m.G1
	gX = m.Env.PyTuple_New(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[4]))) = gX
	if gX == 0 {
		aa = 1
		ab = gW
		goto c
	}
	gY = 0
	gZ = m.G1
	g0 = m.Env.PyBytes_FromStringAndSize(m, gZ+106664, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[5]))) = g0
	if g0 == 0 {
		aa = 1
		ab = gY
		goto c
	}
	g1 = 0
	g2 = m.G1
	g3 = m.Env.PyUnicode_FromStringAndSize(m, g2+106664, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[6]))) = g3
	if g3 == 0 {
		aa = 1
		ab = g1
		goto c
	}
	fr = 0
	bd = m.Env.PyBytes_FromStringAndSize(m, fr, int32(5126))
	a = m.M
	if bd == fr {
		aa = 1
		ab = fr
		goto c
	}
	dH = bd + 16
	g4 = 0
	g5 = g4
	fs = g4
dc:
	BA = m.G1
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(BA+374432+fs))))
	cF = g5
	eG = BB | 65280
	cb = fs + 1
dd:
	if eG&1 == 0 {
		goto de
	}
	BC = m.G1
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(BC+374432+cb))))
	*(*uint8)(unsafe.Add(a, uint32(dH+cF))) = uint8(BD)
	g6 = 1
	eI = cF + g6
	eJ = cb + g6
df:
	if 5126 <= uint32(eI) {
		goto dg
	}
	if eG&512 == 0 {
		g5 = eI
		fs = eJ
		goto dc
	}
	cF = eI
	eG = int32(uint32(eG) >> 1)
	cb = eJ
	goto dd
dg:
	if eJ != 2440 {
		goto dh
	}
	fx = 0
	eK = fx
	fy = fx
	fz = fx
di:
	BH = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(BH+373680+eK))))
	hb = 0
	eL = m.Env.PyUnicode_DecodeUTF8(m, dH+fy, ha, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = eL
	if eL == hb {
		eM = eL
		goto Z
	}
	if uint32(fz) < 39 {
		eM = eL
		goto Z
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	BI = *(*int32)(unsafe.Add(a, uint32(p)+48))
	eM = BI
Z:
	if eM != 0 {
		goto dj
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hc {
		goto aa
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hd
	if hd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	aa = 1
	ab = 0
	goto c
de:
	g7 = cb + 2
	BE = m.G1
	g8 = BE + 374432 + cb
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(g8))))
	ft = g9 & 255
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g8+1))))
	if g9 <= -1 {
		goto dk
	}
	fu = g7
	eH = dI
	fv = ft
ab:
	fw = eH + 3
	if fw == 0 {
		goto dl
	}
	base.MemoryCopy(m, dH+cF, dH+(cF-(fv+eH))+-3, fw)
dl:
	eI = fw + cF
	eJ = fu
	goto df
dk:
	if !(base.I32_extend8_s(dI) < 0) {
		fu = g7
		eH = dI & 31
		fv = dI<<2&384 + ft
		goto ab
	}
	BF = m.G1
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(BF+374432+cb+2))))
	fu = cb + 3
	eH = BG
	fv = dI<<7&16256 + ft
	goto ab
dh:
	af9 = m.G1
	aga = m.G6
	agb = *(*int32)(unsafe.Add(a, uint32(aga)))
	m.Env.PyErr_SetString(m, agb, af9+77335)
	a = m.M
	gG = 0
	gH = 1
	Bh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Bh {
		aa = gH
		ab = gG
		goto c
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Bi
	if Bi != 0 {
		aa = gH
		ab = gG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aa = gH
	ab = gG
	goto c
dm:
	BK = m.G1
	bD = dH + he
	hg = m.Env.PyBytes_FromStringAndSize(m, bD, int32(357))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[7]))) = hg
	if hg == 0 {
		goto r
	}
	BL = m.G1
	hh = m.Env.PyBytes_FromStringAndSize(m, bD+357, int32(522))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[8]))) = hh
	if hh == 0 {
		goto r
	}
	BM = m.G1
	hi = m.Env.PyBytes_FromStringAndSize(m, bD+879, int32(347))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[9]))) = hi
	if hi == 0 {
		goto r
	}
	BN = m.G1
	hj = m.Env.PyBytes_FromStringAndSize(m, bD+1226, int32(350))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[10]))) = hj
	if hj == 0 {
		goto r
	}
	BO = m.G1
	hk = m.Env.PyBytes_FromStringAndSize(m, bD+1576, int32(498))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[11]))) = hk
	if hk == 0 {
		goto r
	}
	BP = m.G1
	hl = m.Env.PyBytes_FromStringAndSize(m, bD+2074, int32(337))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[12]))) = hl
	if hl == 0 {
		goto r
	}
	BQ = m.G1
	hm = m.Env.PyBytes_FromStringAndSize(m, bD+2411, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[13]))) = hm
	if hm == 0 {
		goto r
	}
	BR = m.G1
	hn = m.Env.PyBytes_FromStringAndSize(m, bD+2435, int32(148))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[14]))) = hn
	if hn == 0 {
		goto r
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	fA = 192
dn:
	fB = 0
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS+955620+fA)))
	BU = m.Env.PyObject_Hash(m, BT)
	a = m.M
	if BU == -1 {
		goto do
	}
	hq = fA + 4
	if hq != 972 {
		fA = hq
		goto dn
	}
	fC = 1
	BV = m.G1
	hr = m.Env.PyLong_FromLong(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[15]))) = hr
	if hr == 0 {
		aa = fC
		ab = fB
		goto c
	}
	BW = m.G1
	hs = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[16]))) = hs
	if hs == 0 {
		aa = fC
		ab = fB
		goto c
	}
	BX = m.Env.PyErr_Occurred(m)
	a = m.M
	if BX != 0 {
		goto k
	}
	ht = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ht == 0 {
		goto z
	}
	BY = m.G1
	dJ = m.Env.PyUnicode_FromStringAndSize(m, BY+94613, int32(9))
	a = m.M
	if dJ == 0 {
		goto z
	}
	dK = m.Env.PyObject_GetItem(m, ht, dJ)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hu {
		goto ad
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hv
	if hv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ad:
	if dK == 0 {
		goto z
	}
	hw = m.Env.PyObject_IsTrue(m, dK)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hx {
		goto ae
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = hy
	if hy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
ae:
	if hw == -1 {
		goto z
	}
	BZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[17]))) = hw
dp:
	B2 = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = B2
	hA = 1
	dL = m.Env.PyTuple_Pack(m, hA, p)
	a = m.M
	if dL == 0 {
		goto dq
	}
	hB = m.G1
	hC = Fn5954(m, 0, hB+794960, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[18]))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < hD {
		hF = hC
		goto dr
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = hE
	if hE != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ds:
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[18])))
	hF = B4
dr:
	if hF != 0 {
		goto af
	}
dq:
	B5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B5 == 0 {
		goto af
	}
	aa = hA
	ab = 1
	goto c
dj:
	BJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(BJ+955620+eK+192))) = eM
	he = fy + ha
	hf = fz + 1
	if hf != 187 {
		eK = eK + 4
		fy = he
		fz = hf
		goto di
	}
	goto dm
r:
	gE = 0
	gF = 1
	Bf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Bf {
		aa = gF
		ab = gE
		goto c
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Bg
	if Bg != 0 {
		aa = gF
		ab = gE
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aa = gF
	ab = gE
	goto c
k:
	Be = 1
	aa = Be
	ab = Be
	goto c
do:
	aa = 1
	ab = fB
	goto c
z:
	hz = 1
	B0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[17]))) = hz
	B1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B1 == 0 {
		goto dp
	}
	aa = hz
	ab = 1
	goto c
af:
	B6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B6 != 0 {
		goto k
	}
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[19])))
	if B8 == 0 {
		goto dt
	}
	fD = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[0])))
	Ca = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[20])))
	Cb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[21])))
	Cc = m.Env.PyObject_SetAttr(m, B9, Ca, Cb)
	a = m.M
	if Cc < 0 {
		goto k
	}
dt:
	fE = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fE == 0 {
		goto k
	}
	Cd = m.G1
	Ce = m.Env.PyDict_GetItemString(m, fE, Cd+21538)
	a = m.M
	if Ce != 0 {
		goto du
	}
	hG = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[0])))
	Cg = m.Env.PyDict_SetItemString(m, fE, hG+21538, Cf)
	a = m.M
	if Cg < 0 {
		goto k
	}
du:
	Ch = Fn5955(m)
	a = m.M
	if Ch < 0 {
		goto k
	}
	Ci = Fn5956(m)
	a = m.M
	if Ci < 0 {
		goto k
	}
	Cj = Fn5957(m)
	a = m.M
	if Cj < 0 {
		goto k
	}
	Ck = Fn5958(m)
	a = m.M
	if Ck < 0 {
		goto k
	}
	Cl = Fn5959(m)
	a = m.M
	if Cl < 0 {
		goto k
	}
	Cm = Fn5960(m)
	a = m.M
	if Cm < 0 {
		goto k
	}
	cG = 0
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[22])))
	cH = Fn5961(m, Co, cG, cG, cG, cG)
	a = m.M
	if cH == cG {
		goto k
	}
	hH = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	Cq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[22])))
	Cr = m.Env.PyDict_SetItem(m, Cp, Cq, cH)
	a = m.M
	if 0 <= Cr {
		goto dv
	}
	gA = 1
	gB = cH
	gC = cG
ag:
	AS = 0
	AT = gA
	AU = gB
	AV = gC
	AW = AS
	AX = AS
dw:
	eo = AT
	ep = AU
	eq = AV
	er = 0
	es = AW
	et = AX
A:
	b4 = eo
	b5 = ep
	b6 = 0
	b7 = eq
	b8 = er
	b9 = es
	ca = et
t:
	c = b4
	b = b5
	d = b6
	e = b7
	f = b8
	g = 0
	h = b9
	i = ca
a:
	AY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < AY {
		goto ah
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = AZ
	if AZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	if g == 0 {
		eu = c
		ev = d
		ew = e
		ex = f
		ey = h
		ez = i
		goto D
	}
	R = c
	S = d
	T = e
	U = f
	V = g
	W = h
	X = i
b:
	A0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < A0 {
		eu = R
		ev = S
		ew = T
		ex = U
		ey = W
		ez = X
		goto D
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = A1
	if A1 != 0 {
		eu = R
		ev = S
		ew = T
		ex = U
		ey = W
		ez = X
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	eu = R
	ev = S
	ew = T
	ex = U
	ey = W
	ez = X
D:
	if ev == 0 {
		dw = eu
		dx = ew
		dy = ex
		dz = ey
		dA = ez
		goto B
	}
	dq = eu
	dr = ev
	ds = ew
	dt = ex
	du = ey
	dv = ez
E:
	A2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < A2 {
		dw = dq
		dx = ds
		dy = dt
		dz = du
		dA = dv
		goto B
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = A3
	if A3 != 0 {
		dw = dq
		dx = ds
		dy = dt
		dz = du
		dA = dv
		goto B
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	dw = dq
	dx = ds
	dy = dt
	dz = du
	dA = dv
B:
	gD = 0
	if dy == gD {
		eA = dw
		eB = gD
		eC = dx
		eD = dz
		eE = dA
		goto F
	}
	dB = dw
	dC = gD
	dD = dx
	dE = dy
	dF = dz
	dG = dA
G:
	A4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < A4 {
		eA = dB
		eB = dC
		eC = dD
		eD = dF
		eE = dG
		goto F
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = A5
	if A5 != 0 {
		eA = dB
		eB = dC
		eC = dD
		eD = dF
		eE = dG
		goto F
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	eA = dB
	eB = dC
	eC = dD
	eD = dF
	eE = dG
F:
	if eE == 0 {
		cB = eA
		cC = eB
		cD = eC
		cE = eD
		goto H
	}
	ff = eA
	fg = eB
	fh = eC
	fi = eD
	fj = eE
dx:
	A6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < A6 {
		cB = ff
		cC = fg
		cD = fh
		cE = fi
		goto H
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = A7
	if A7 != 0 {
		cB = ff
		cC = fg
		cD = fh
		cE = fi
		goto H
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	cB = ff
	cC = fg
	cD = fh
	cE = fi
H:
	if cE == 0 {
		goto I
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < A8 {
		goto I
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = A9
	if A9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
I:
	if cC == 0 {
		goto J
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Ba {
		goto J
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Bb
	if Bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
J:
	fk = 1
	if cD == 0 {
		aa = cB
		ab = fk
		goto c
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < Bc {
		aa = cB
		ab = fk
		goto c
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = Bd
	if Bd != 0 {
		aa = cB
		ab = fk
		goto c
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aa = cB
	ab = fk
	goto c
dv:
	hI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hI {
		goto ai
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = hJ
	if hJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ai:
	fF = 1
	dM = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[23])))
	cI = Fn5961(m, Ct, dM, dM, dM, dM)
	a = m.M
	if cI == 0 {
		aa = 2
		ab = fF
		goto c
	}
	hK = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	Cv = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[23])))
	Cw = m.Env.PyDict_SetItem(m, Cu, Cv, cI)
	a = m.M
	if !(0 <= Cw) {
		gA = 2
		gB = cI
		gC = dM
		goto ag
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aj:
	fG = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = Cx
	Cy = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = Cy
	fH = 0
	Cz = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[26])))
	bt = Fn5961(m, Cz, p+48, 2, fH, fH)
	a = m.M
	if bt == 0 {
		aa = 3
		ab = fF
		goto c
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[25])))
	eN = 3
	hP = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[24])))
	cJ = Fn5962(m, bt, hP)
	a = m.M
	if cJ == 0 {
		bg = eN
		bh = bt
		bi = fH
		goto l
	}
	hQ = 0
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[1])))
	CC = m.Env.PyDict_SetItem(m, CB, hP, cJ)
	a = m.M
	if CC < hQ {
		b0 = eN
		b1 = bt
		b2 = cJ
		b3 = hQ
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hR {
		goto ak
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hS
	if hS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ak:
	cK = Fn5962(m, bt, hO)
	a = m.M
	if cK == 0 {
		bx = eN
		by = bt
		goto p
	}
	hT = 0
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[1])))
	CF = m.Env.PyDict_SetItem(m, CE, hO, cK)
	a = m.M
	if CF < hT {
		bk = eN
		bl = bt
		bm = cK
		bn = hT
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hU {
		goto al
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = hV
	if hV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
al:
	hW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hW {
		goto am
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX
	if hX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
am:
	fI = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = CG
	CH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = CH
	fJ = 0
	CI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[29])))
	bu = Fn5961(m, CI, p+48, 2, fJ, fJ)
	a = m.M
	if bu != 0 {
		goto dy
	}
	aa = 4
	ab = fF
	goto c
l:
	gz = 0
	eo = bg
	ep = bh
	eq = gz
	er = gz
	es = bi
	et = gz
	goto A
u:
	AR = 0
	c = cv
	b = cw
	d = AR
	e = cx
	f = AR
	g = cy
	h = cz
	i = cA
	goto a
s:
	AQ = 0
	cv = b0
	cw = b1
	cx = AQ
	cy = b2
	cz = b3
	cA = AQ
	goto u
p:
	gA = bx
	gB = by
	gC = 0
	goto ag
m:
	AP = 0
	cv = bk
	cw = bl
	cx = AP
	cy = bm
	cz = AP
	cA = bn
	goto u
dy:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[28])))
	eO = 4
	h0 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[27])))
	cL = Fn5962(m, bu, h0)
	a = m.M
	if cL == 0 {
		bg = eO
		bh = bu
		bi = fJ
		goto l
	}
	h1 = 0
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[1])))
	CL = m.Env.PyDict_SetItem(m, CK, h0, cL)
	a = m.M
	if CL < h1 {
		b0 = eO
		b1 = bu
		b2 = cL
		b3 = h1
		goto s
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < h2 {
		goto an
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = h3
	if h3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
an:
	cM = Fn5962(m, bu, hZ)
	a = m.M
	if cM == 0 {
		bx = eO
		by = bu
		goto p
	}
	h4 = 0
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[1])))
	CO = m.Env.PyDict_SetItem(m, CN, hZ, cM)
	a = m.M
	if CO < h4 {
		bk = eO
		bl = bu
		bm = cM
		bn = h4
		goto m
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < h5 {
		goto ao
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = h6
	if h6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ao:
	h7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h7 {
		goto ap
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h8
	if h8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ap:
	h9 = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = CP
	fK = 0
	fL = 1
	CQ = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[31])))
	cc = Fn5961(m, CQ, p+48, fL, fK, fK)
	a = m.M
	if cc == 0 {
		aa = 5
		ab = fL
		goto c
	}
	ia = 5
	CR = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[30])))
	cN = Fn5962(m, cc, ib)
	a = m.M
	if cN == 0 {
		bg = ia
		bh = cc
		bi = fK
		goto l
	}
	ic = 0
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[1])))
	CU = m.Env.PyDict_SetItem(m, CT, ib, cN)
	a = m.M
	if CU < ic {
		bk = ia
		bl = cc
		bm = cN
		bn = ic
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < id {
		goto aq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ie
	if ie != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aq:
	ig = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ig {
		goto ar
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ih
	if ih != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ar:
	eP = m.G1
	agm = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = agm
	CV = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = CV
	CW = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = CW
	fM = 0
	CX = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[35])))
	aW = Fn5961(m, CX, p+48, 4, fM, fM)
	a = m.M
	if aW == 0 {
		aa = 6
		ab = fL
		goto c
	}
	eQ = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[34])))
	ij = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[33])))
	ik = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[36])))
	bE = 6
	il = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[32])))
	cO = Fn5962(m, aW, il)
	a = m.M
	if cO == 0 {
		bg = bE
		bh = aW
		bi = fM
		goto l
	}
	im = 0
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[1])))
	C0 = m.Env.PyDict_SetItem(m, CZ, il, cO)
	a = m.M
	if C0 < im {
		b0 = bE
		b1 = aW
		b2 = cO
		b3 = im
		goto s
	}
	in = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < in {
		goto as
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = io
	if io != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
as:
	cP = Fn5962(m, aW, ik)
	a = m.M
	if cP == 0 {
		bx = bE
		by = aW
		goto p
	}
	ip = 0
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[1])))
	C3 = m.Env.PyDict_SetItem(m, C2, ik, cP)
	a = m.M
	if C3 < ip {
		b0 = bE
		b1 = aW
		b2 = cP
		b3 = ip
		goto s
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iq {
		goto at
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ir
	if ir != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
at:
	cQ = Fn5962(m, aW, ij)
	a = m.M
	if cQ == 0 {
		bx = bE
		by = aW
		goto p
	}
	is = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[1])))
	C6 = m.Env.PyDict_SetItem(m, C5, ij, cQ)
	a = m.M
	if C6 < is {
		b0 = bE
		b1 = aW
		b2 = cQ
		b3 = is
		goto s
	}
	it = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < it {
		goto au
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = iu
	if iu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
au:
	cR = Fn5962(m, aW, ii)
	a = m.M
	if cR == 0 {
		bx = bE
		by = aW
		goto p
	}
	iv = 0
	C7 = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[1])))
	C9 = m.Env.PyDict_SetItem(m, C8, ii, cR)
	a = m.M
	if C9 < iv {
		bk = bE
		bl = aW
		bm = cR
		bn = iv
		goto m
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < iw {
		goto av
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ix
	if ix != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
av:
	iy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iy {
		goto aw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iz
	if iz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aw:
	iA = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = Da
	fN = 0
	iB = 1
	Db = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[38])))
	cd = Fn5961(m, Db, p+48, iB, fN, fN)
	a = m.M
	if cd == 0 {
		aa = 8
		ab = iB
		goto c
	}
	iC = 8
	Dc = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[37])))
	cS = Fn5962(m, cd, iD)
	a = m.M
	if cS == 0 {
		bg = iC
		bh = cd
		bi = fN
		goto l
	}
	iE = 0
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[1])))
	Df = m.Env.PyDict_SetItem(m, De, iD, cS)
	a = m.M
	if Df < iE {
		bk = iC
		bl = cd
		bm = cS
		bn = iE
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iF {
		goto ax
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = iG
	if iG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ax:
	iH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iH {
		goto ay
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iI
	if iI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ay:
	iJ = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = Dg
	fO = 0
	iK = 1
	Dh = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[40])))
	ce = Fn5961(m, Dh, p+48, iK, fO, fO)
	a = m.M
	if ce == 0 {
		aa = 9
		ab = iK
		goto c
	}
	iL = 9
	Di = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[39])))
	cT = Fn5962(m, ce, iM)
	a = m.M
	if cT == 0 {
		bg = iL
		bh = ce
		bi = fO
		goto l
	}
	iN = 0
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[1])))
	Dl = m.Env.PyDict_SetItem(m, Dk, iM, cT)
	a = m.M
	if Dl < iN {
		bk = iL
		bl = ce
		bm = cT
		bn = iN
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iO {
		goto az
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iP
	if iP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
az:
	iQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iQ {
		goto aA
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iR
	if iR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aA:
	iS = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = Dm
	fP = 0
	fQ = 1
	Dn = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[42])))
	cf = Fn5961(m, Dn, p+48, fQ, fP, fP)
	a = m.M
	if cf == 0 {
		aa = 10
		ab = fQ
		goto c
	}
	Do = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[41])))
	cU = Fn5962(m, cf, iT)
	a = m.M
	if cU == 0 {
		bg = 10
		bh = cf
		bi = fP
		goto l
	}
	iU = 0
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[1])))
	Dr = m.Env.PyDict_SetItem(m, Dq, iT, cU)
	a = m.M
	if !(iU <= Dr) {
		bk = 10
		bl = cf
		bm = cU
		bn = iU
		goto m
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iV {
		goto aB
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = iW
	if iW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aB:
	iX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iX {
		goto aC
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iY
	if iY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aC:
	fR = m.G1
	agn = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = agn
	Ds = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = Ds
	fS = 0
	Dt = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[45])))
	bf = Fn5961(m, Dt, p+48, 3, fS, fS)
	a = m.M
	if bf == 0 {
		aa = 11
		ab = fQ
		goto c
	}
	fT = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[44])))
	i0 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[46])))
	cV = 11
	i1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[43])))
	cW = Fn5962(m, bf, i1)
	a = m.M
	if cW == 0 {
		bg = cV
		bh = bf
		bi = fS
		goto l
	}
	i2 = 0
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[1])))
	Dw = m.Env.PyDict_SetItem(m, Dv, i1, cW)
	a = m.M
	if Dw < i2 {
		b0 = cV
		b1 = bf
		b2 = cW
		b3 = i2
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < i3 {
		goto aD
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = i4
	if i4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aD:
	cX = Fn5962(m, bf, i0)
	a = m.M
	if cX == 0 {
		bx = cV
		by = bf
		goto p
	}
	i5 = 0
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[1])))
	Dz = m.Env.PyDict_SetItem(m, Dy, i0, cX)
	a = m.M
	if Dz < i5 {
		b0 = cV
		b1 = bf
		b2 = cX
		b3 = i5
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i6 {
		goto aE
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = i7
	if i7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aE:
	cY = Fn5962(m, bf, iZ)
	a = m.M
	if cY == 0 {
		bx = cV
		by = bf
		goto p
	}
	i8 = 0
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[1])))
	DC = m.Env.PyDict_SetItem(m, DB, iZ, cY)
	a = m.M
	if DC < i8 {
		bk = cV
		bl = bf
		bm = cY
		bn = i8
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < i9 {
		goto aF
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ja
	if ja != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aF:
	jb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jb {
		goto aG
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jc
	if jc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aG:
	jd = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = DD
	fU = 0
	fV = 1
	DE = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[48])))
	cg = Fn5961(m, DE, p+48, fV, fU, fU)
	a = m.M
	if cg == 0 {
		aa = 12
		ab = fV
		goto c
	}
	DF = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[47])))
	cZ = Fn5962(m, cg, je)
	a = m.M
	if cZ == 0 {
		bg = 12
		bh = cg
		bi = fU
		goto l
	}
	jf = 0
	DG = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[1])))
	DI = m.Env.PyDict_SetItem(m, DH, je, cZ)
	a = m.M
	if !(jf <= DI) {
		bk = 12
		bl = cg
		bm = cZ
		bn = jf
		goto m
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jg {
		goto aH
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jh
	if jh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aH:
	ji = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ji {
		goto aI
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jj
	if jj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aI:
	fW = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = DJ
	DK = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = DK
	fX = 0
	DL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[51])))
	bv = Fn5961(m, DL, p+48, 2, fX, fX)
	a = m.M
	if bv == 0 {
		aa = 13
		ab = fV
		goto c
	}
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[50])))
	eR = 13
	jm = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[49])))
	c0 = Fn5962(m, bv, jm)
	a = m.M
	if c0 == 0 {
		bg = eR
		bh = bv
		bi = fX
		goto l
	}
	jn = 0
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[1])))
	DO = m.Env.PyDict_SetItem(m, DN, jm, c0)
	a = m.M
	if DO < jn {
		b0 = eR
		b1 = bv
		b2 = c0
		b3 = jn
		goto s
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < jo {
		goto aJ
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = jp
	if jp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aJ:
	c1 = Fn5962(m, bv, jl)
	a = m.M
	if c1 == 0 {
		bx = eR
		by = bv
		goto p
	}
	jq = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[1])))
	DR = m.Env.PyDict_SetItem(m, DQ, jl, c1)
	a = m.M
	if DR < jq {
		bk = eR
		bl = bv
		bm = c1
		bn = jq
		goto m
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jr {
		goto aK
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = js
	if js != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aK:
	jt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jt {
		goto aL
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ju
	if ju != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aL:
	fY = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = DS
	fZ = 1
	DT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[53])))
	DU = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[54])))
	ch = Fn5961(m, DT, p+48, fZ, DU, fZ)
	a = m.M
	if ch == 0 {
		aa = 15
		ab = fZ
		goto c
	}
	jv = 15
	DV = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[52])))
	c2 = Fn5962(m, ch, jw)
	a = m.M
	if c2 == 0 {
		bx = jv
		by = ch
		goto p
	}
	jx = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[1])))
	DY = m.Env.PyDict_SetItem(m, DX, jw, c2)
	a = m.M
	if DY < jx {
		bk = jv
		bl = ch
		bm = c2
		bn = jx
		goto m
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jy {
		goto aM
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jz
	if jz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aM:
	jA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jA {
		goto aN
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jB
	if jB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aN:
	f0 = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = DZ
	eS = 1
	D0 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[56])))
	D1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[57])))
	ci = Fn5961(m, D0, p+48, eS, D1, eS)
	a = m.M
	if ci == 0 {
		aa = 18
		ab = eS
		goto c
	}
	jC = 18
	D2 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[55])))
	c3 = Fn5962(m, ci, jD)
	a = m.M
	if c3 == 0 {
		bx = jC
		by = ci
		goto p
	}
	jE = 0
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[1])))
	D5 = m.Env.PyDict_SetItem(m, D4, jD, c3)
	a = m.M
	if D5 < jE {
		bk = jC
		bl = ci
		bm = c3
		bn = jE
		goto m
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jF {
		goto aO
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jG
	if jG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aO:
	jH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jH {
		goto aP
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jI
	if jI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aP:
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[30])))
	c4 = Fn5963(m, D7)
	a = m.M
	if c4 == 0 {
		aa = 21
		ab = eS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c4
	jJ = 0
	aQ = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aQ == 0 {
		bg = 21
		bh = c4
		bi = jJ
		goto l
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jK {
		goto aQ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jL
	if jL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aQ:
	jM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jM {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jM + 1
dz:
	be = Fn5964(m, aQ)
	a = m.M
	if be == 0 {
		eT = 0
		c = 21
		b = aQ
		d = eT
		e = eT
		f = eT
		g = aQ
		h = jJ
		i = eT
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto aR
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	bo = Fn5965(m, be)
	a = m.M
	if bo != 0 {
		goto dA
	}
	jP = 0
	a2 = 21
	a3 = be
	a4 = jP
	a5 = aQ
	a6 = jP
j:
	AE = 0
	R = a2
	S = a3
	T = AE
	U = a4
	V = a5
	W = AE
	X = a6
	goto b
C:
	AO = 0
	b4 = fd
	b5 = bo
	b6 = be
	b7 = fe
	b8 = aM
	b9 = AO
	ca = AO
	goto t
i:
	AN = 0
	c = a7
	b = a8
	d = a9
	e = AN
	f = ba
	g = bb
	h = AN
	i = bc
	goto a
aS:
	gy = 0
	dq = AK
	dr = AL
	ds = AM
	dt = gy
	du = gy
	dv = gy
	goto E
aT:
	fc = 0
	b4 = AJ
	b5 = gx
	b6 = gx
	b7 = fc
	b8 = fc
	b9 = fc
	ca = fc
	goto t
x:
	AI = 0
	c = ei
	b = ej
	d = ek
	e = el
	f = em
	g = en
	h = AI
	i = AI
	goto a
K:
	ei = gs
	ej = gt
	ek = gu
	el = 0
	em = gv
	en = gw
	goto x
g:
	c = 31
	b = ap
	d = af
	e = 0
	f = ac
	g = Z
	h = aE
	i = H
	goto a
L:
	a7 = 31
	a8 = ap
	a9 = af
	ba = ac
	bb = Z
	bc = H
	goto i
aU:
	c = 139
	b = ap
	d = af
	e = 0
	f = ac
	g = Z
	h = bF
	i = l1
	goto a
aV:
	AH = 0
	dq = AF
	dr = gr
	ds = AG
	dt = gr
	du = AH
	dv = AH
	goto E
dA:
	eU = 21
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[58])))
	D8 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[59])))
	aM = Fn5966(m, bo, be, jR, jR, D8)
	a = m.M
	if aM == 0 {
		eV = 0
		c = eU
		b = bo
		d = be
		e = eV
		f = eV
		g = aQ
		h = eV
		i = eV
		goto a
	}
	if be == aQ {
		goto dB
	}
	jS = 0
	D9 = m.G1
	Ea = m.Env.PyDict_SetItemString(m, aM, D9+88144, aQ)
	a = m.M
	if !(jS <= Ea) {
		jT = 0
		c = eU
		b = bo
		d = be
		e = jT
		f = aM
		g = aQ
		h = jS
		i = jT
		goto a
	}
dB:
	jU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jU {
		goto aW
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jV
	if jV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aW:
	Eb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Ec = m.G9
	Ed = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[60])))
	if Eb != Ec {
		goto dC
	}
	Ee = m.Env.PyDict_SetItem(m, aM, eW, eW)
	a = m.M
	jW = Ee
dD:
	jX = 0
	if jX <= jW {
		goto dE
	}
	fd = 22
	fe = jX
	goto C
dC:
	Ef = m.Env.PyObject_SetItem(m, aM, eW, eW)
	a = m.M
	jW = Ef
	goto dD
dE:
	Eg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Eh = m.G9
	Ei = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[61])))
	if Eg != Eh {
		goto dF
	}
	Ej = m.Env.PyDict_SetItem(m, aM, eX, eX)
	a = m.M
	jY = Ej
dG:
	jZ = 0
	if jZ <= jY {
		goto dH
	}
	fd = 23
	fe = jZ
	goto C
dF:
	Ek = m.Env.PyObject_SetItem(m, aM, eX, eX)
	a = m.M
	jY = Ek
	goto dG
dH:
	El = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Em = m.G9
	En = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[62])))
	if El != Em {
		goto dI
	}
	Eo = m.Env.PyDict_SetItem(m, aM, eY, eY)
	a = m.M
	j0 = Eo
dJ:
	j1 = 0
	if j1 <= j0 {
		goto dK
	}
	fd = 24
	fe = j1
	goto C
dI:
	Ep = m.Env.PyObject_SetItem(m, aM, eY, eY)
	a = m.M
	j0 = Ep
	goto dJ
dK:
	Eq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Er = m.G9
	Es = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[63])))
	if Eq != Er {
		goto dL
	}
	Et = m.Env.PyDict_SetItem(m, aM, eZ, eZ)
	a = m.M
	j2 = Et
dM:
	f1 = 0
	if f1 <= j2 {
		goto dN
	}
	fd = 25
	fe = f1
	goto C
dL:
	Eu = m.Env.PyObject_SetItem(m, aM, eZ, eZ)
	a = m.M
	j2 = Eu
	goto dM
dN:
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[58])))
	cj = Fn5967(m, bo, Ew, be, aM)
	a = m.M
	if cj == 0 {
		j3 = 0
		b4 = eU
		b5 = bo
		b6 = be
		b7 = f1
		b8 = aM
		b9 = j3
		ca = j3
		goto t
	}
	Ex = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	j4 = 0
	j5 = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	Ez = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[58])))
	EA = m.Env.PyDict_SetItem(m, Ey, Ez, cj)
	a = m.M
	if EA < j4 {
		a7 = eU
		a8 = bo
		a9 = be
		ba = aM
		bb = cj
		bc = j4
		goto i
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j6 {
		goto aX
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j7
	if j7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aX:
	j8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j8 {
		goto aY
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j9
	if j9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aY:
	ka = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ka {
		goto aZ
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kb
	if kb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aZ:
	kc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kc {
		goto a0
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kd
	if kd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[47])))
	c5 = Fn5963(m, EC)
	a = m.M
	if c5 == 0 {
		aa = 28
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c5
	aX = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aX == 0 {
		AK = 28
		AL = c5
		AM = 0
		goto aS
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ke {
		goto a1
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kf
	if kf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a1:
	kg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kg {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kg + 1
dO:
	e0 = 28
	ac = Fn5964(m, aX)
	a = m.M
	if ac == 0 {
		AJ = e0
		gx = aX
		goto aT
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kh {
		goto a2
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ki
	if ki != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a2:
	kj = 0
	af = Fn5965(m, ac)
	a = m.M
	if af == 0 {
		kk = 0
		eo = e0
		ep = aX
		eq = kk
		er = ac
		es = kj
		et = kk
		goto A
	}
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[64])))
	ED = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[59])))
	Z = Fn5966(m, af, ac, km, km, ED)
	a = m.M
	if Z == 0 {
		kn = 0
		b4 = e0
		b5 = aX
		b6 = af
		b7 = kn
		b8 = ac
		b9 = kj
		ca = kn
		goto t
	}
	if ac == aX {
		goto dP
	}
	ko = 0
	EE = m.G1
	EF = m.Env.PyDict_SetItemString(m, Z, EE+88144, aX)
	a = m.M
	if EF < ko {
		a7 = e0
		a8 = aX
		a9 = af
		ba = ac
		bb = Z
		bc = ko
		goto i
	}
dP:
	kp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kp {
		goto a3
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kq
	if kq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a3:
	kr = 0
	ap = m.Env.PyList_New(m, kr)
	a = m.M
	if ap == 0 {
		a2 = 28
		a3 = af
		a4 = ac
		a5 = Z
		a6 = kr
		goto j
	}
	e1 = 28
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		gs = e1
		gt = ap
		gu = af
		gv = ac
		gw = Z
		goto K
	}
	ks = 0
	kt = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[65])))
	EH = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[58])))
	EI = m.Env.PyDict_SetItem(m, bz, EG, EH)
	a = m.M
	if !(ks <= EI) {
		c = e1
		b = ap
		d = af
		e = 0
		f = ac
		g = Z
		h = ks
		i = bz
		goto a
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	EK = m.G9
	EL = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[66])))
	if EJ != EK {
		goto dQ
	}
	EM = m.Env.PyDict_SetItem(m, Z, ku, bz)
	a = m.M
	kv = EM
dR:
	kw = 0
	if kw <= kv {
		goto dS
	}
	c = e1
	b = ap
	d = af
	e = 0
	f = ac
	g = Z
	h = kw
	i = bz
	goto a
dQ:
	EN = m.Env.PyObject_SetItem(m, Z, ku, bz)
	a = m.M
	kv = EN
	goto dR
dS:
	kx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kx {
		goto a4
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ky
	if ky != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a4:
	H = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if H == 0 {
		ei = 31
		ej = ap
		ek = af
		el = 0
		em = ac
		en = Z
		goto x
	}
	kz = 0
	kA = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[67])))
	EP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[36])))
	EQ = m.Env.PyDict_SetItem(m, H, EO, EP)
	a = m.M
	if EQ < kz {
		aE = kz
		goto g
	}
	kB = 0
	kC = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[68])))
	ES = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[69])))
	ET = m.Env.PyDict_SetItem(m, H, ER, ES)
	a = m.M
	if ET < kB {
		aE = kB
		goto g
	}
	kD = 0
	kE = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[70])))
	EV = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[71])))
	EW = m.Env.PyDict_SetItem(m, H, EU, EV)
	a = m.M
	if EW < kD {
		aE = kD
		goto g
	}
	kF = 0
	kG = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[72])))
	EY = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[73])))
	EZ = m.Env.PyDict_SetItem(m, H, EX, EY)
	a = m.M
	if EZ < kF {
		aE = kF
		goto g
	}
	kH = 0
	kI = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[74])))
	E1 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[75])))
	E2 = m.Env.PyDict_SetItem(m, H, E0, E1)
	a = m.M
	if E2 < kH {
		aE = kH
		goto g
	}
	kJ = 0
	kK = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[76])))
	E4 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[77])))
	E5 = m.Env.PyDict_SetItem(m, H, E3, E4)
	a = m.M
	if E5 < kJ {
		aE = kJ
		goto g
	}
	kL = 0
	kM = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[78])))
	E7 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[73])))
	E8 = m.Env.PyDict_SetItem(m, H, E6, E7)
	a = m.M
	if E8 < kL {
		aE = kL
		goto g
	}
	kN = 0
	kO = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[79])))
	Fa = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[73])))
	Fb = m.Env.PyDict_SetItem(m, H, E9, Fa)
	a = m.M
	if Fb < kN {
		aE = kN
		goto g
	}
	kP = 0
	kQ = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[80])))
	Fd = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[73])))
	Fe = m.Env.PyDict_SetItem(m, H, Fc, Fd)
	a = m.M
	if Fe < kP {
		aE = kP
		goto g
	}
	kR = 0
	kS = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[81])))
	Fg = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[82])))
	Fh = m.Env.PyDict_SetItem(m, H, Ff, Fg)
	a = m.M
	if Fh < kR {
		aE = kR
		goto g
	}
	kT = 0
	kU = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[83])))
	Fj = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[82])))
	Fk = m.Env.PyDict_SetItem(m, H, Fi, Fj)
	a = m.M
	if Fk < kT {
		aE = kT
		goto g
	}
	kV = 0
	kW = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[84])))
	Fm = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[82])))
	Fn = m.Env.PyDict_SetItem(m, H, Fl, Fm)
	a = m.M
	if Fn < kV {
		aE = kV
		goto g
	}
	kX = 0
	kY = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[85])))
	Fp = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[82])))
	Fq = m.Env.PyDict_SetItem(m, H, Fo, Fp)
	a = m.M
	if Fq < kX {
		aE = kX
		goto g
	}
	kZ = 0
	k0 = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[86])))
	Fs = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[75])))
	Ft = m.Env.PyDict_SetItem(m, H, Fr, Fs)
	a = m.M
	if Ft < kZ {
		aE = kZ
		goto g
	}
	k1 = 0
	k2 = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[87])))
	Fv = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[75])))
	Fw = m.Env.PyDict_SetItem(m, H, Fu, Fv)
	a = m.M
	if Fw < k1 {
		aE = k1
		goto g
	}
	k3 = 0
	k4 = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[88])))
	Fy = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[89])))
	Fz = m.Env.PyDict_SetItem(m, H, Fx, Fy)
	a = m.M
	if Fz < k3 {
		aE = k3
		goto g
	}
	k5 = 0
	k6 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[90])))
	FB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[91])))
	FC = m.Env.PyDict_SetItem(m, H, FA, FB)
	a = m.M
	if FC < k5 {
		aE = k5
		goto g
	}
	k7 = 0
	k8 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[92])))
	FE = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[93])))
	FF = m.Env.PyDict_SetItem(m, H, FD, FE)
	a = m.M
	if FF < k7 {
		aE = k7
		goto g
	}
	k9 = 0
	la = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[94])))
	FH = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[95])))
	FI = m.Env.PyDict_SetItem(m, H, FG, FH)
	a = m.M
	if FI < k9 {
		aE = k9
		goto g
	}
	lb = 0
	lc = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[96])))
	FK = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[95])))
	FL = m.Env.PyDict_SetItem(m, H, FJ, FK)
	a = m.M
	if FL < lb {
		aE = lb
		goto g
	}
	ld = 0
	le = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[97])))
	FN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[98])))
	FO = m.Env.PyDict_SetItem(m, H, FM, FN)
	a = m.M
	if FO < ld {
		aE = ld
		goto g
	}
	lf = 0
	lg = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[99])))
	FQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[95])))
	FR = m.Env.PyDict_SetItem(m, H, FP, FQ)
	a = m.M
	if FR < lf {
		aE = lf
		goto g
	}
	lh = 0
	li = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[100])))
	FT = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[82])))
	FU = m.Env.PyDict_SetItem(m, H, FS, FT)
	a = m.M
	if FU < lh {
		aE = lh
		goto g
	}
	lj = 0
	lk = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[101])))
	FW = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[95])))
	FX = m.Env.PyDict_SetItem(m, H, FV, FW)
	a = m.M
	if FX < lj {
		aE = lj
		goto g
	}
	ll = 0
	lm = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[102])))
	FZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[75])))
	F0 = m.Env.PyDict_SetItem(m, H, FY, FZ)
	a = m.M
	if F0 < ll {
		aE = ll
		goto g
	}
	ln = 0
	lo = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[103])))
	F2 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[75])))
	F3 = m.Env.PyDict_SetItem(m, H, F1, F2)
	a = m.M
	if F3 < ln {
		aE = ln
		goto g
	}
	lp = 0
	lq = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[104])))
	F5 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[105])))
	F6 = m.Env.PyDict_SetItem(m, H, F4, F5)
	a = m.M
	if F6 < lp {
		aE = lp
		goto g
	}
	lr = 0
	ls = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[106])))
	F8 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[107])))
	F9 = m.Env.PyDict_SetItem(m, H, F7, F8)
	a = m.M
	if F9 < lr {
		aE = lr
		goto g
	}
	lt = 0
	lu = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[108])))
	Gb = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[109])))
	Gc = m.Env.PyDict_SetItem(m, H, Ga, Gb)
	a = m.M
	if Gc < lt {
		aE = lt
		goto g
	}
	lv = 0
	lw = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[50])))
	Ge = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[110])))
	Gf = m.Env.PyDict_SetItem(m, H, Gd, Ge)
	a = m.M
	if Gf < lv {
		aE = lv
		goto g
	}
	lx = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[111])))
	Gh = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[112])))
	Gi = m.Env.PyDict_SetItem(m, H, Gg, Gh)
	a = m.M
	if Gi < 0 {
		goto L
	}
	ly = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[113])))
	Gk = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[114])))
	Gl = m.Env.PyDict_SetItem(m, H, Gj, Gk)
	a = m.M
	if Gl < 0 {
		goto L
	}
	dN = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[115])))
	Gn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[59])))
	Go = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	Gp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[116])))
	J = Fn5968(m, dN+794784, Gm, Gn, Go, Gp)
	a = m.M
	if J == 0 {
		goto L
	}
	Gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	Gr = m.Env.PyList_Append(m, ap, J)
	a = m.M
	aI = 0
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[117])))
	lz = m.Env.PyObject_CallObject(m, Gt, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = lz
	if lz == 0 {
		c = 31
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[52])))
	lA = Fn5963(m, Gv)
	a = m.M
	if lA == 0 {
		c = 33
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Gw)+8)) = lA
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[55])))
	lB = Fn5963(m, Gy)
	a = m.M
	if lB == 0 {
		c = 35
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Gz)+12)) = lB
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[55])))
	lC = Fn5963(m, GB)
	a = m.M
	if lC == 0 {
		c = 37
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GC = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GC)+16)) = lC
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[55])))
	lD = Fn5963(m, GE)
	a = m.M
	if lD == 0 {
		c = 38
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GF = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GF)+20)) = lD
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[55])))
	lE = Fn5963(m, GH)
	a = m.M
	if lE == 0 {
		c = 39
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GI = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GI)+24)) = lE
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[55])))
	lF = Fn5963(m, GK)
	a = m.M
	if lF == 0 {
		c = 40
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GL = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GL)+28)) = lF
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[55])))
	lG = Fn5963(m, GN)
	a = m.M
	if lG == 0 {
		c = 41
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GO = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GO)+32)) = lG
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[55])))
	lH = Fn5963(m, GQ)
	a = m.M
	if lH == 0 {
		c = 42
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GR = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GR)+36)) = lH
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[55])))
	lI = Fn5963(m, GT)
	a = m.M
	if lI == 0 {
		c = 56
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GU = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GU)+40)) = lI
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[55])))
	lJ = Fn5963(m, GW)
	a = m.M
	if lJ == 0 {
		c = 57
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	GX = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(GX)+44)) = lJ
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[55])))
	lK = Fn5963(m, GZ)
	a = m.M
	if lK == 0 {
		c = 58
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(G4)+48)) = lK
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[55])))
	lL = Fn5963(m, Hb)
	a = m.M
	if lL == 0 {
		c = 59
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hc)+52)) = lL
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[55])))
	lM = Fn5963(m, He)
	a = m.M
	if lM == 0 {
		c = 60
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hf)+56)) = lM
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[55])))
	lN = Fn5963(m, Hh)
	a = m.M
	if lN == 0 {
		c = 61
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hi)+60)) = lN
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[55])))
	lO = Fn5963(m, Hk)
	a = m.M
	if lO == 0 {
		c = 62
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hl)+64)) = lO
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[55])))
	lP = Fn5963(m, Hn)
	a = m.M
	if lP == 0 {
		c = 63
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Ho)+68)) = lP
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[55])))
	lQ = Fn5963(m, Hq)
	a = m.M
	if lQ == 0 {
		c = 64
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hr)+72)) = lQ
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[55])))
	lR = Fn5963(m, Ht)
	a = m.M
	if lR == 0 {
		c = 65
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hu)+76)) = lR
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[55])))
	lS = Fn5963(m, Hw)
	a = m.M
	if lS == 0 {
		c = 72
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(Hx)+80)) = lS
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[55])))
	lT = Fn5963(m, Hz)
	a = m.M
	if lT == 0 {
		c = 74
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	HA = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(HA)+84)) = lT
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[55])))
	lU = Fn5963(m, HC)
	a = m.M
	if lU == 0 {
		c = 78
		b = ap
		d = af
		e = aI
		f = ac
		g = Z
		h = J
		i = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = H
	HD = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(HD)+88)) = lU
	HE = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = HE + 3266
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dO + 1
	if dO == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	HF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	HG = m.G9
	HH = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[118])))
	if HF != HG {
		goto dT
	}
	HI = m.Env.PyDict_SetItem(m, Z, lV, J)
	a = m.M
	lW = HI
dU:
	lX = 0
	if lX <= lW {
		goto dV
	}
	c = 31
	b = ap
	d = af
	e = 0
	f = ac
	g = Z
	h = J
	i = lX
	goto a
dT:
	HJ = m.Env.PyObject_SetItem(m, Z, lV, J)
	a = m.M
	lW = HJ
	goto dU
dV:
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto a5
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lZ
	if lZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		ei = 139
		ej = ap
		ek = af
		el = 0
		em = ac
		en = Z
		goto x
	}
	l1 = 0
	l2 = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	HL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[120])))
	HM = m.Env.PyDict_SetItem(m, bF, HK, HL)
	a = m.M
	if HM < l1 {
		goto aU
	}
	dP = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[121])))
	HO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[59])))
	HP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	HQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[122])))
	bA = Fn5968(m, dP+794800, HN, HO, HP, HQ)
	a = m.M
	if bA == 0 {
		goto aU
	}
	HR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = bF
	dQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dQ + 1
	if dQ == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	HS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	HT = m.G9
	HU = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[123])))
	if HS != HT {
		goto dW
	}
	HV = m.Env.PyDict_SetItem(m, Z, l3, bA)
	a = m.M
	l4 = HV
dX:
	if 0 <= l4 {
		goto dY
	}
	l5 = 0
	c = 139
	b = ap
	d = af
	e = l5
	f = ac
	g = Z
	h = l5
	i = bA
	goto a
dW:
	HW = m.Env.PyObject_SetItem(m, Z, l3, bA)
	a = m.M
	l4 = HW
	goto dX
dY:
	l6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < l6 {
		goto a6
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = l7
	if l7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[64])))
	bG = Fn5967(m, af, HY, ac, Z)
	a = m.M
	if bG == 0 {
		gs = e1
		gt = ap
		gu = af
		gv = ac
		gw = Z
		goto K
	}
	HZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Fn5970(m, ap, bG)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < l8 {
		goto a7
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l9
	if l9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a7:
	ma = 0
	mb = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	H1 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[64])))
	H2 = m.Env.PyDict_SetItem(m, H0, H1, bG)
	a = m.M
	if !(ma <= H2) {
		R = 28
		S = af
		T = 0
		U = ac
		V = Z
		W = ma
		X = bG
		goto b
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto a8
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a8:
	me = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < me {
		goto a9
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mf
	if mf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	mg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mg {
		goto ba
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mh
	if mh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	mi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mi {
		goto bb
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mj
	if mj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[64])))
	c6 = Fn5963(m, H4)
	a = m.M
	if c6 == 0 {
		aa = 143
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c6
	aY = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aY != 0 {
		goto dZ
	}
	mk = 0
	cr = 143
	cs = c6
	ct = mk
	cu = mk
v:
	Aq = 0
	dB = cr
	dC = Aq
	dD = Aq
	dE = cs
	dF = ct
	dG = cu
	goto G
y:
	AD = 0
	c = ec
	b = ed
	d = AD
	e = ee
	f = ef
	g = eg
	h = AD
	i = eh
	goto a
bc:
	gq = 0
	R = 233
	S = 0
	T = gq
	U = AB
	V = AC
	W = gq
	X = gq
	goto b
bd:
	AA = 0
	c = ax
	b = t
	d = AA
	e = AA
	f = E
	g = z
	h = o
	i = v
	goto a
be:
	Az = 0
	c = Ax
	b = w
	d = u
	e = Ay
	f = Az
	g = F
	h = Az
	i = A
	goto a
bf:
	Aw = 0
	c = av
	b = w
	d = u
	e = Aw
	f = Aw
	g = F
	h = l
	i = A
	goto a
d:
	Av = 0
	c = aj
	b = ak
	d = al
	e = Av
	f = am
	g = an
	h = Av
	i = ao
	goto a
f:
	c = 414
	b = ah
	d = ag
	e = 0
	f = ae
	g = aD
	h = I
	i = aw
	goto a
bg:
	Au = 0
	c = 414
	b = ah
	d = ag
	e = Au
	f = ae
	g = Au
	h = I
	i = aw
	goto a
bh:
	c = gd
	b = C
	d = x
	e = 0
	f = r
	g = q
	h = bT
	i = u5
	goto a
h:
	aj = 616
	ak = G
	al = aB
	am = at
	an = ai
	ao = aq
	goto d
n:
	a7 = 616
	a8 = G
	a9 = aB
	ba = at
	bb = ai
	bc = aq
	goto i
bi:
	gp = 0
	R = 703
	S = 0
	T = gp
	U = As
	V = At
	W = gp
	X = gp
	goto b
e:
	R = 704
	S = az
	T = 0
	U = aC
	V = ay
	W = au
	X = as
	goto b
w:
	gn = 0
	R = 792
	S = dp
	T = gn
	U = gn
	V = bj
	W = gn
	X = ad
	goto b
o:
	Ar = 0
	ff = bq
	fg = Ar
	fh = br
	fi = Ar
	fj = bs
	goto dx
bj:
	gm = 0
	R = 804
	S = yV
	T = gm
	U = gm
	V = bX
	W = gm
	X = ad
	goto b
dZ:
	ml = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ml {
		goto bk
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mm
	if mm != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bk:
	mn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mn {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = mn + 1
d0:
	B = Fn5964(m, aY)
	a = m.M
	if B == 0 {
		AF = 143
		gr = aY
		AG = 0
		goto aV
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mo {
		goto bl
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mp
	if mp != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bl:
	y = Fn5965(m, B)
	a = m.M
	if y != 0 {
		goto d1
	}
	mq = 0
	e2 = aY
	e3 = mq
	e4 = mq
O:
	nA = e2
	nB = e3
	nC = 0
	nD = e4
d2:
	R = 143
	S = nA
	T = 0
	U = nB
	V = B
	W = nC
	X = nD
	goto b
d3:
	K5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Fn5970(m, D, bJ)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nE {
		goto bm
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nF
	if nF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bm:
	nG = 0
	nH = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	K7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[124])))
	K8 = m.Env.PyDict_SetItem(m, K6, K7, bJ)
	a = m.M
	if nG <= K8 {
		goto d4
	}
	ec = 143
	ed = bJ
	ee = nG
	ef = y
	eg = B
	eh = s
	goto y
d1:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[124])))
	H5 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[59])))
	s = Fn5966(m, y, B, ms, ms, H5)
	a = m.M
	if s == 0 {
		e2 = aY
		e3 = y
		e4 = 0
		goto O
	}
	if B == aY {
		goto d5
	}
	H6 = m.G1
	H7 = m.Env.PyDict_SetItemString(m, s, H6+88144, aY)
	a = m.M
	if H7 < 0 {
		e2 = aY
		e3 = y
		e4 = s
		goto O
	}
d5:
	mt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mt {
		goto bn
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mu
	if mu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	f2 = 0
	D = m.Env.PyList_New(m, f2)
	a = m.M
	if D == 0 {
		nA = 0
		nB = y
		nC = f2
		nD = s
		goto d2
	}
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[58])))
	bH = Fn5963(m, H9)
	a = m.M
	if bH == 0 {
		R = 144
		S = D
		T = 0
		U = y
		V = B
		W = f2
		X = s
		goto b
	}
	Ia = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[62])))
	Ib = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(Ib)+72))
	if mw == 0 {
		goto d6
	}
	Ic = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, bH, mv)
	a = m.M
	bI = Ic
d7:
	if bI != 0 {
		goto d8
	}
	mx = 0
	c = 144
	b = bH
	d = D
	e = mx
	f = y
	g = B
	h = mx
	i = s
	goto a
d6:
	Id = m.Env.PyObject_GetAttr(m, bH, mv)
	a = m.M
	bI = Id
	goto d7
d8:
	my = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < my {
		goto bo
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mz
	if mz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bo:
	Ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	If = m.G9
	Ig = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[65])))
	if Ie != If {
		goto d9
	}
	Ih = m.Env.PyDict_SetItem(m, s, mA, bI)
	a = m.M
	mB = Ih
ea:
	mC = 0
	if mC <= mB {
		goto eb
	}
	R = 144
	S = D
	T = mC
	U = y
	V = B
	W = bI
	X = s
	goto b
d9:
	Ii = m.Env.PyObject_SetItem(m, s, mA, bI)
	a = m.M
	mB = Ii
	goto ea
eb:
	mD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mD {
		goto bp
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mE
	if mE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bp:
	aA = 146
	n = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if n == 0 {
		a2 = aA
		a3 = D
		a4 = y
		a5 = B
		a6 = s
		goto j
	}
	mF = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[67])))
	Ik = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[36])))
	Il = m.Env.PyDict_SetItem(m, n, Ij, Ik)
	a = m.M
	if !(0 <= Il) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mG = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[68])))
	In = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[69])))
	Io = m.Env.PyDict_SetItem(m, n, Im, In)
	a = m.M
	if !(0 <= Io) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mH = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[70])))
	Iq = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[71])))
	Ir = m.Env.PyDict_SetItem(m, n, Ip, Iq)
	a = m.M
	if !(0 <= Ir) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mI = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[72])))
	It = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[73])))
	Iu = m.Env.PyDict_SetItem(m, n, Is, It)
	a = m.M
	if !(0 <= Iu) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mJ = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[74])))
	Iw = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[75])))
	Ix = m.Env.PyDict_SetItem(m, n, Iv, Iw)
	a = m.M
	if !(0 <= Ix) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mK = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[76])))
	Iz = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[77])))
	IA = m.Env.PyDict_SetItem(m, n, Iy, Iz)
	a = m.M
	if !(0 <= IA) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mL = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[78])))
	IC = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[73])))
	ID = m.Env.PyDict_SetItem(m, n, IB, IC)
	a = m.M
	if !(0 <= ID) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mM = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[79])))
	IF = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[73])))
	IG = m.Env.PyDict_SetItem(m, n, IE, IF)
	a = m.M
	if !(0 <= IG) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mN = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[80])))
	II = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[73])))
	IJ = m.Env.PyDict_SetItem(m, n, IH, II)
	a = m.M
	if !(0 <= IJ) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mO = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[81])))
	IL = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[82])))
	IM = m.Env.PyDict_SetItem(m, n, IK, IL)
	a = m.M
	if !(0 <= IM) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mP = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[83])))
	IO = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[82])))
	IP = m.Env.PyDict_SetItem(m, n, IN, IO)
	a = m.M
	if !(0 <= IP) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mQ = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[84])))
	IR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[82])))
	IS = m.Env.PyDict_SetItem(m, n, IQ, IR)
	a = m.M
	if !(0 <= IS) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mR = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[85])))
	IU = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[82])))
	IV = m.Env.PyDict_SetItem(m, n, IT, IU)
	a = m.M
	if !(0 <= IV) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mS = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[86])))
	IX = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[75])))
	IY = m.Env.PyDict_SetItem(m, n, IW, IX)
	a = m.M
	if !(0 <= IY) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mT = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[87])))
	I0 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[75])))
	I1 = m.Env.PyDict_SetItem(m, n, IZ, I0)
	a = m.M
	if !(0 <= I1) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mU = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[88])))
	I3 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[89])))
	I4 = m.Env.PyDict_SetItem(m, n, I2, I3)
	a = m.M
	if !(0 <= I4) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mV = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[90])))
	I6 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[91])))
	I7 = m.Env.PyDict_SetItem(m, n, I5, I6)
	a = m.M
	if !(0 <= I7) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mW = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[92])))
	I9 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[93])))
	Ja = m.Env.PyDict_SetItem(m, n, I8, I9)
	a = m.M
	if !(0 <= Ja) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mX = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[94])))
	Jc = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[95])))
	Jd = m.Env.PyDict_SetItem(m, n, Jb, Jc)
	a = m.M
	if !(0 <= Jd) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mY = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[96])))
	Jf = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[95])))
	Jg = m.Env.PyDict_SetItem(m, n, Je, Jf)
	a = m.M
	if !(0 <= Jg) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	mZ = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[97])))
	Ji = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[98])))
	Jj = m.Env.PyDict_SetItem(m, n, Jh, Ji)
	a = m.M
	if !(0 <= Jj) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m0 = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[99])))
	Jl = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[95])))
	Jm = m.Env.PyDict_SetItem(m, n, Jk, Jl)
	a = m.M
	if !(0 <= Jm) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m1 = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[100])))
	Jo = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[82])))
	Jp = m.Env.PyDict_SetItem(m, n, Jn, Jo)
	a = m.M
	if !(0 <= Jp) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m2 = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[101])))
	Jr = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[95])))
	Js = m.Env.PyDict_SetItem(m, n, Jq, Jr)
	a = m.M
	if !(0 <= Js) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m3 = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[102])))
	Ju = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[75])))
	Jv = m.Env.PyDict_SetItem(m, n, Jt, Ju)
	a = m.M
	if !(0 <= Jv) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m4 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[103])))
	Jx = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[75])))
	Jy = m.Env.PyDict_SetItem(m, n, Jw, Jx)
	a = m.M
	if !(0 <= Jy) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m5 = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[104])))
	JA = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[105])))
	JB = m.Env.PyDict_SetItem(m, n, Jz, JA)
	a = m.M
	if !(0 <= JB) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m6 = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[106])))
	JD = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[107])))
	JE = m.Env.PyDict_SetItem(m, n, JC, JD)
	a = m.M
	if !(0 <= JE) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m7 = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[108])))
	JG = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[109])))
	JH = m.Env.PyDict_SetItem(m, n, JF, JG)
	a = m.M
	if !(0 <= JH) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m8 = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[50])))
	JJ = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[110])))
	JK = m.Env.PyDict_SetItem(m, n, JI, JJ)
	a = m.M
	if !(0 <= JK) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	m9 = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[111])))
	JM = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[112])))
	JN = m.Env.PyDict_SetItem(m, n, JL, JM)
	a = m.M
	if !(0 <= JN) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	na = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[113])))
	JP = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[114])))
	JQ = m.Env.PyDict_SetItem(m, n, JO, JP)
	a = m.M
	if !(0 <= JQ) {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	dR = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[125])))
	JS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[59])))
	JT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	JU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[126])))
	Y = Fn5968(m, dR+794816, JR, JS, JT, JU)
	a = m.M
	if Y == 0 {
		R = aA
		S = D
		T = 0
		U = y
		V = B
		W = n
		X = s
		goto b
	}
	JV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	JW = m.Env.PyList_Append(m, D, Y)
	a = m.M
	aN = 0
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[127])))
	nb = m.Env.PyObject_CallObject(m, JY, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = nb
	if nb == 0 {
		c = 146
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	JZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[55])))
	nc = Fn5963(m, J0)
	a = m.M
	if nc == 0 {
		c = 150
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(J1)+8)) = nc
	J2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[55])))
	nd = Fn5963(m, J3)
	a = m.M
	if nd == 0 {
		c = 152
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(J4)+12)) = nd
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[55])))
	ne = Fn5963(m, J6)
	a = m.M
	if ne == 0 {
		c = 153
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(J7)+16)) = ne
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[55])))
	nf = Fn5963(m, J9)
	a = m.M
	if nf == 0 {
		c = 154
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Ka)+20)) = nf
	Kb = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[55])))
	ng = Fn5963(m, Kc)
	a = m.M
	if ng == 0 {
		c = 155
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Kd)+24)) = ng
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[55])))
	nh = Fn5963(m, Kf)
	a = m.M
	if nh == 0 {
		c = 156
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Kg)+28)) = nh
	Kh = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[55])))
	ni = Fn5963(m, Ki)
	a = m.M
	if ni == 0 {
		c = 157
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Kj)+32)) = ni
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[55])))
	nj = Fn5963(m, Kl)
	a = m.M
	if nj == 0 {
		c = 171
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Km = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Km)+36)) = nj
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[55])))
	nk = Fn5963(m, Ko)
	a = m.M
	if nk == 0 {
		c = 172
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Kp)+40)) = nk
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[55])))
	nl = Fn5963(m, Kr)
	a = m.M
	if nl == 0 {
		c = 173
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Ks)+44)) = nl
	Kt = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[55])))
	nm = Fn5963(m, Ku)
	a = m.M
	if nm == 0 {
		c = 174
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Kv)+48)) = nm
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[55])))
	nn = Fn5963(m, Kx)
	a = m.M
	if nn == 0 {
		c = 175
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Ky)+52)) = nn
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[55])))
	no = Fn5963(m, KA)
	a = m.M
	if no == 0 {
		c = 176
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KB = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KB)+56)) = no
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[55])))
	np = Fn5963(m, KD)
	a = m.M
	if np == 0 {
		c = 177
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KE = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KE)+60)) = np
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[55])))
	nq = Fn5963(m, KG)
	a = m.M
	if nq == 0 {
		c = 178
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KH = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KH)+64)) = nq
	KI = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[55])))
	nr = Fn5963(m, KJ)
	a = m.M
	if nr == 0 {
		c = 179
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KK = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KK)+68)) = nr
	KL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[55])))
	ns = Fn5963(m, KM)
	a = m.M
	if ns == 0 {
		c = 180
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KN = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KN)+72)) = ns
	KO = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[55])))
	nt = Fn5963(m, KP)
	a = m.M
	if nt == 0 {
		c = 187
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KQ)+76)) = nt
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[55])))
	nu = Fn5963(m, KS)
	a = m.M
	if nu == 0 {
		c = 189
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	KT = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KT)+80)) = nu
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[55])))
	nv = Fn5963(m, KV)
	a = m.M
	if nv == 0 {
		c = 193
		b = Y
		d = D
		e = aN
		f = y
		g = B
		h = n
		i = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = n
	KW = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(KW)+84)) = nv
	KX = m.G2
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = KX + 3267
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dS + 1
	if dS == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	KY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	KZ = m.G9
	K0 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[118])))
	if KY != KZ {
		goto ec
	}
	K1 = m.Env.PyDict_SetItem(m, s, nw, Y)
	a = m.M
	nx = K1
ed:
	if 0 <= nx {
		goto ee
	}
	a7 = 146
	a8 = Y
	a9 = D
	ba = y
	bb = B
	bc = s
	goto i
ec:
	K2 = m.Env.PyObject_SetItem(m, s, nw, Y)
	a = m.M
	nx = K2
	goto ed
ee:
	ny = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ny {
		goto bq
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nz
	if nz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bq:
	K3 = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[124])))
	bJ = Fn5967(m, y, K4, B, s)
	a = m.M
	if bJ != 0 {
		goto d3
	}
	e2 = D
	e3 = y
	e4 = s
	goto O
d4:
	nI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nI {
		goto br
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nJ
	if nJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
br:
	nK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nK {
		goto bs
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nL
	if nL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bs:
	nM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nM {
		goto bt
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nN
	if nN != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bt:
	nO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nO {
		goto bu
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nP
	if nP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bu:
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[64])))
	c7 = Fn5963(m, La)
	a = m.M
	if c7 == 0 {
		aa = 233
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c7
	aR = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aR == 0 {
		AB = 0
		AC = c7
		goto bc
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nQ {
		goto bv
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nR
	if nR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bv:
	nS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nS {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = nS + 1
ef:
	v = Fn5964(m, aR)
	a = m.M
	if v == 0 {
		AB = aR
		AC = aR
		goto bc
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nT {
		goto bw
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nU
	if nU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bw:
	z = Fn5965(m, v)
	a = m.M
	if z == 0 {
		cr = 233
		cs = aR
		ct = 0
		cu = v
		goto v
	}
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[128])))
	Lb = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[59])))
	t = Fn5966(m, z, v, nW, nW, Lb)
	a = m.M
	if t == 0 {
		a2 = 233
		a3 = 0
		a4 = aR
		a5 = z
		a6 = v
		goto j
	}
	if v == aR {
		goto eg
	}
	nX = 0
	Lc = m.G1
	Ld = m.Env.PyDict_SetItemString(m, t, Lc+88144, aR)
	a = m.M
	if !(nX <= Ld) {
		ec = 233
		ed = t
		ee = nX
		ef = aR
		eg = z
		eh = v
		goto y
	}
eg:
	nY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nY {
		goto bx
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nZ
	if nZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bx:
	f3 = 0
	E = m.Env.PyList_New(m, f3)
	a = m.M
	if E == 0 {
		f4 = 0
		c = 233
		b = t
		d = f3
		e = f4
		f = f4
		g = z
		h = f4
		i = v
		goto a
	}
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[58])))
	bK = Fn5963(m, Lf)
	a = m.M
	if bK == 0 {
		a7 = 234
		a8 = t
		a9 = f3
		ba = E
		bb = z
		bc = v
		goto i
	}
	Lg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[60])))
	Lh = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(Lh)+72))
	if n1 == 0 {
		goto eh
	}
	Li = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, bK, n0)
	a = m.M
	bL = Li
ei:
	if bL != 0 {
		goto ej
	}
	n2 = 0
	c = 234
	b = t
	d = bK
	e = n2
	f = E
	g = z
	h = n2
	i = v
	goto a
eh:
	Lj = m.Env.PyObject_GetAttr(m, bK, n0)
	a = m.M
	bL = Lj
	goto ei
ej:
	n3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < n3 {
		goto by
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = n4
	if n4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
by:
	Lk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Ll = m.G9
	Lm = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[65])))
	if Lk != Ll {
		goto ek
	}
	Ln = m.Env.PyDict_SetItem(m, t, n5, bL)
	a = m.M
	n6 = Ln
el:
	n7 = 0
	if n7 <= n6 {
		goto em
	}
	c = 234
	b = t
	d = n7
	e = 0
	f = E
	g = z
	h = bL
	i = v
	goto a
ek:
	Lo = m.Env.PyObject_SetItem(m, t, n5, bL)
	a = m.M
	n6 = Lo
	goto el
em:
	n8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < n8 {
		goto bz
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = n9
	if n9 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bz:
	ax = 236
	o = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if o == 0 {
		ec = ax
		ed = t
		ee = 0
		ef = E
		eg = z
		eh = v
		goto y
	}
	oa = 0
	ob = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[67])))
	Lq = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[36])))
	Lr = m.Env.PyDict_SetItem(m, o, Lp, Lq)
	a = m.M
	if !(oa <= Lr) {
		c = ax
		b = t
		d = oa
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oc = 0
	od = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[68])))
	Lt = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[69])))
	Lu = m.Env.PyDict_SetItem(m, o, Ls, Lt)
	a = m.M
	if !(oc <= Lu) {
		c = ax
		b = t
		d = oc
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oe = 0
	of = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[70])))
	Lw = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[71])))
	Lx = m.Env.PyDict_SetItem(m, o, Lv, Lw)
	a = m.M
	if !(oe <= Lx) {
		c = ax
		b = t
		d = oe
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	og = 0
	oh = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[72])))
	Lz = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[73])))
	LA = m.Env.PyDict_SetItem(m, o, Ly, Lz)
	a = m.M
	if !(og <= LA) {
		c = ax
		b = t
		d = og
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oi = 0
	oj = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[74])))
	LC = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[75])))
	LD = m.Env.PyDict_SetItem(m, o, LB, LC)
	a = m.M
	if !(oi <= LD) {
		c = ax
		b = t
		d = oi
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	ok = 0
	ol = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[76])))
	LF = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[77])))
	LG = m.Env.PyDict_SetItem(m, o, LE, LF)
	a = m.M
	if !(ok <= LG) {
		c = ax
		b = t
		d = ok
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	om = 0
	on = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[78])))
	LI = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[73])))
	LJ = m.Env.PyDict_SetItem(m, o, LH, LI)
	a = m.M
	if !(om <= LJ) {
		c = ax
		b = t
		d = om
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oo = 0
	op = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[79])))
	LL = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[73])))
	LM = m.Env.PyDict_SetItem(m, o, LK, LL)
	a = m.M
	if !(oo <= LM) {
		c = ax
		b = t
		d = oo
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oq = 0
	or = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[80])))
	LO = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[73])))
	LP = m.Env.PyDict_SetItem(m, o, LN, LO)
	a = m.M
	if !(oq <= LP) {
		c = ax
		b = t
		d = oq
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	os = 0
	ot = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[81])))
	LR = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[82])))
	LS = m.Env.PyDict_SetItem(m, o, LQ, LR)
	a = m.M
	if !(os <= LS) {
		c = ax
		b = t
		d = os
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	ou = 0
	ov = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[83])))
	LU = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[82])))
	LV = m.Env.PyDict_SetItem(m, o, LT, LU)
	a = m.M
	if !(ou <= LV) {
		c = ax
		b = t
		d = ou
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	ow = 0
	ox = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[84])))
	LX = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[82])))
	LY = m.Env.PyDict_SetItem(m, o, LW, LX)
	a = m.M
	if !(ow <= LY) {
		c = ax
		b = t
		d = ow
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oy = 0
	oz = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[85])))
	L0 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[82])))
	L3 = m.Env.PyDict_SetItem(m, o, LZ, L0)
	a = m.M
	if !(oy <= L3) {
		c = ax
		b = t
		d = oy
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oA = 0
	oB = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[86])))
	L7 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[75])))
	Ma = m.Env.PyDict_SetItem(m, o, L5, L7)
	a = m.M
	if !(oA <= Ma) {
		c = ax
		b = t
		d = oA
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oC = 0
	oD = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[87])))
	Mc = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[75])))
	Md = m.Env.PyDict_SetItem(m, o, Mb, Mc)
	a = m.M
	if !(oC <= Md) {
		c = ax
		b = t
		d = oC
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oE = 0
	oF = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[88])))
	Mf = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[89])))
	Mg = m.Env.PyDict_SetItem(m, o, Me, Mf)
	a = m.M
	if !(oE <= Mg) {
		c = ax
		b = t
		d = oE
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oG = 0
	oH = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[90])))
	Mi = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[91])))
	Mj = m.Env.PyDict_SetItem(m, o, Mh, Mi)
	a = m.M
	if !(oG <= Mj) {
		c = ax
		b = t
		d = oG
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oI = 0
	oJ = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[92])))
	Ml = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[93])))
	Mm = m.Env.PyDict_SetItem(m, o, Mk, Ml)
	a = m.M
	if !(oI <= Mm) {
		c = ax
		b = t
		d = oI
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oK = 0
	oL = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[94])))
	Mo = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[95])))
	Mp = m.Env.PyDict_SetItem(m, o, Mn, Mo)
	a = m.M
	if !(oK <= Mp) {
		c = ax
		b = t
		d = oK
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oM = 0
	oN = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[96])))
	Mr = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[95])))
	Ms = m.Env.PyDict_SetItem(m, o, Mq, Mr)
	a = m.M
	if !(oM <= Ms) {
		c = ax
		b = t
		d = oM
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oO = 0
	oP = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[97])))
	Mu = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[98])))
	Mv = m.Env.PyDict_SetItem(m, o, Mt, Mu)
	a = m.M
	if !(oO <= Mv) {
		c = ax
		b = t
		d = oO
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oQ = 0
	oR = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[99])))
	Mx = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[95])))
	My = m.Env.PyDict_SetItem(m, o, Mw, Mx)
	a = m.M
	if !(oQ <= My) {
		c = ax
		b = t
		d = oQ
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oS = 0
	oT = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[100])))
	MA = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[82])))
	MB = m.Env.PyDict_SetItem(m, o, Mz, MA)
	a = m.M
	if !(oS <= MB) {
		c = ax
		b = t
		d = oS
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oU = 0
	oV = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[101])))
	MD = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[95])))
	ME = m.Env.PyDict_SetItem(m, o, MC, MD)
	a = m.M
	if !(oU <= ME) {
		c = ax
		b = t
		d = oU
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oW = 0
	oX = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[102])))
	MG = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[75])))
	MH = m.Env.PyDict_SetItem(m, o, MF, MG)
	a = m.M
	if !(oW <= MH) {
		c = ax
		b = t
		d = oW
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	oY = 0
	oZ = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[103])))
	MJ = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[75])))
	MK = m.Env.PyDict_SetItem(m, o, MI, MJ)
	a = m.M
	if !(oY <= MK) {
		c = ax
		b = t
		d = oY
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	o0 = 0
	o1 = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[104])))
	MM = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[105])))
	MN = m.Env.PyDict_SetItem(m, o, ML, MM)
	a = m.M
	if !(o0 <= MN) {
		c = ax
		b = t
		d = o0
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	o2 = 0
	o3 = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[106])))
	MP = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[107])))
	MQ = m.Env.PyDict_SetItem(m, o, MO, MP)
	a = m.M
	if !(o2 <= MQ) {
		c = ax
		b = t
		d = o2
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	o4 = 0
	o5 = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[108])))
	MS = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[109])))
	MT = m.Env.PyDict_SetItem(m, o, MR, MS)
	a = m.M
	if !(o4 <= MT) {
		c = ax
		b = t
		d = o4
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	o6 = 0
	o7 = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[50])))
	MV = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[110])))
	MW = m.Env.PyDict_SetItem(m, o, MU, MV)
	a = m.M
	if !(o6 <= MW) {
		c = ax
		b = t
		d = o6
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	o8 = 0
	o9 = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[111])))
	MY = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[112])))
	MZ = m.Env.PyDict_SetItem(m, o, MX, MY)
	a = m.M
	if !(o8 <= MZ) {
		c = ax
		b = t
		d = o8
		e = 0
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	pa = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[113])))
	M1 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[114])))
	M2 = m.Env.PyDict_SetItem(m, o, M0, M1)
	a = m.M
	if M2 < 0 {
		goto bd
	}
	dT = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[129])))
	M4 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[59])))
	M5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	M6 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[130])))
	K = Fn5968(m, dT+794832, M3, M4, M5, M6)
	a = m.M
	if K == 0 {
		goto bd
	}
	M7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	M8 = m.Env.PyList_Append(m, E, K)
	a = m.M
	aF = 0
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[117])))
	pb = m.Env.PyObject_CallObject(m, Na, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = pb
	if pb == aF {
		c = ax
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[52])))
	pc = Fn5963(m, Nc)
	a = m.M
	if pc == 0 {
		c = 238
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Nd)+8)) = pc
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[55])))
	pd = Fn5963(m, Nf)
	a = m.M
	if pd == 0 {
		c = 240
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Ng)+12)) = pd
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[55])))
	pe = Fn5963(m, Ni)
	a = m.M
	if pe == 0 {
		c = 242
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Nj)+16)) = pe
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[55])))
	pf = Fn5963(m, Nl)
	a = m.M
	if pf == 0 {
		c = 243
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Nm = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Nm)+20)) = pf
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[55])))
	pg = Fn5963(m, No)
	a = m.M
	if pg == 0 {
		c = 244
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Np = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Np)+24)) = pg
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[55])))
	ph = Fn5963(m, Nr)
	a = m.M
	if ph == 0 {
		c = 245
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Ns)+28)) = ph
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[55])))
	pi = Fn5963(m, Nu)
	a = m.M
	if pi == 0 {
		c = 246
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Nv)+32)) = pi
	Nw = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[55])))
	pj = Fn5963(m, Nx)
	a = m.M
	if pj == 0 {
		c = 247
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Ny)+36)) = pj
	Nz = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[55])))
	pk = Fn5963(m, NA)
	a = m.M
	if pk == 0 {
		c = 261
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NB = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NB)+40)) = pk
	NC = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[55])))
	pl = Fn5963(m, ND)
	a = m.M
	if pl == 0 {
		c = 262
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NE = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NE)+44)) = pl
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[55])))
	pm = Fn5963(m, NG)
	a = m.M
	if pm == 0 {
		c = 263
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NH = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NH)+48)) = pm
	NI = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[55])))
	pn = Fn5963(m, NJ)
	a = m.M
	if pn == 0 {
		c = 264
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NK = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NK)+52)) = pn
	NL = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[55])))
	po = Fn5963(m, NM)
	a = m.M
	if po == 0 {
		c = 265
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NN = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NN)+56)) = po
	NO = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[55])))
	pp = Fn5963(m, NP)
	a = m.M
	if pp == 0 {
		c = 266
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NQ)+60)) = pp
	NR = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[55])))
	pq = Fn5963(m, NS)
	a = m.M
	if pq == 0 {
		c = 267
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NT = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NT)+64)) = pq
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[55])))
	pr = Fn5963(m, NV)
	a = m.M
	if pr == 0 {
		c = 268
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NW = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NW)+68)) = pr
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[55])))
	ps = Fn5963(m, NY)
	a = m.M
	if ps == 0 {
		c = 269
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(NZ)+72)) = ps
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[55])))
	pt = Fn5963(m, N1)
	a = m.M
	if pt == 0 {
		c = 270
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(N2)+76)) = pt
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[55])))
	pu = Fn5963(m, N4)
	a = m.M
	if pu == 0 {
		c = 277
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(N5)+80)) = pu
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[55])))
	pv = Fn5963(m, N7)
	a = m.M
	if pv == 0 {
		c = 279
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(N8)+84)) = pv
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[55])))
	pw = Fn5963(m, Oa)
	a = m.M
	if pw == 0 {
		c = 283
		b = t
		d = K
		e = aF
		f = E
		g = z
		h = o
		i = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = o
	Ob = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(Ob)+88)) = pw
	Oc = m.G2
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = Oc + 3268
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dU {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
	if dU == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	Od = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Oe = m.G9
	Of = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[118])))
	if Od != Oe {
		goto en
	}
	Og = m.Env.PyDict_SetItem(m, t, px, K)
	a = m.M
	py = Og
eo:
	if py < 0 {
		a7 = ax
		a8 = t
		a9 = K
		ba = E
		bb = z
		bc = v
		goto i
	}
	pz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pz {
		goto bA
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pA
	if pA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bA:
	Oi = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[128])))
	bM = Fn5967(m, z, Oj, v, t)
	a = m.M
	if bM != 0 {
		goto ep
	}
	ec = 233
	ed = t
	ee = 0
	ef = E
	eg = z
	eh = v
	goto y
en:
	Oh = m.Env.PyObject_SetItem(m, t, px, K)
	a = m.M
	py = Oh
	goto eo
ep:
	Ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Fn5970(m, E, bM)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pB {
		goto bB
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pC
	if pC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bB:
	pD = 0
	pE = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	Om = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[128])))
	On = m.Env.PyDict_SetItem(m, Ol, Om, bM)
	a = m.M
	if !(pD <= On) {
		a7 = 233
		a8 = t
		a9 = bM
		ba = pD
		bb = z
		bc = v
		goto i
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pF {
		goto bC
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = pG
	if pG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bC:
	pH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pH {
		goto bD
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pI
	if pI != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bD:
	pJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pJ {
		goto bE
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pK
	if pK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	pL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pL {
		goto bF
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pM
	if pM != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bF:
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[64])))
	c8 = Fn5963(m, Op)
	a = m.M
	if c8 == 0 {
		aa = 321
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c8
	aS = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aS == 0 {
		bq = 321
		br = 0
		bs = c8
		goto o
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pN {
		goto bG
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = pO
	if pO != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bG:
	pP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pP {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = pP + 1
eq:
	w = Fn5964(m, aS)
	a = m.M
	if w == 0 {
		pQ = 0
		a2 = 321
		a3 = pQ
		a4 = pQ
		a5 = aS
		a6 = aS
		goto j
	}
	pR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pR {
		goto bH
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pS
	if pS != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bH:
	pT = 0
	A = Fn5965(m, w)
	a = m.M
	if A == 0 {
		e5 = 0
		c = 321
		b = w
		d = e5
		e = e5
		f = pT
		g = aS
		h = e5
		i = e5
		goto a
	}
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[131])))
	Oq = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[59])))
	u = Fn5966(m, A, w, pV, pV, Oq)
	a = m.M
	if u == 0 {
		f5 = 0
		c = 321
		b = w
		d = f5
		e = f5
		f = pT
		g = aS
		h = f5
		i = A
		goto a
	}
	if w == aS {
		goto er
	}
	pW = 0
	Or = m.G1
	Os = m.Env.PyDict_SetItemString(m, u, Or+88144, aS)
	a = m.M
	if !(pW <= Os) {
		aj = 321
		ak = w
		al = u
		am = pW
		an = aS
		ao = A
		goto d
	}
er:
	pX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pX {
		goto bI
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pY
	if pY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	f6 = 0
	F = m.Env.PyList_New(m, f6)
	a = m.M
	if F != 0 {
		goto es
	}
	tX = 321
	tY = w
	tZ = u
	t0 = f6
	t1 = A
et:
	gc = 0
	c = tX
	b = tY
	d = tZ
	e = gc
	f = t0
	g = gc
	h = gc
	i = t1
	goto a
eu:
	if r == aZ {
		goto ev
	}
	t2 = 0
	UN = m.G1
	UO = m.Env.PyDict_SetItemString(m, q, UN+88144, aZ)
	a = m.M
	if UO < t2 {
		a7 = e7
		a8 = aZ
		a9 = x
		ba = r
		bb = q
		bc = t2
		goto i
	}
ev:
	t3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < t3 {
		goto bJ
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = t4
	if t4 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bJ:
	t5 = 0
	C = m.Env.PyList_New(m, t5)
	a = m.M
	if C != 0 {
		goto ew
	}
	a2 = 499
	a3 = x
	a4 = r
	a5 = q
	a6 = t5
	goto j
es:
	Ot = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[58])))
	bN = Fn5963(m, Ou)
	a = m.M
	if bN == 0 {
		aj = 322
		ak = w
		al = u
		am = f6
		an = F
		ao = A
		goto d
	}
	Ov = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[61])))
	Ow = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(Ow)+72))
	if p0 == 0 {
		goto ex
	}
	Ox = m.T0[p0].(func(*base.Module, int32, int32) int32)(m, bN, pZ)
	a = m.M
	bO = Ox
ey:
	if bO != 0 {
		goto ez
	}
	p1 = 0
	c = 322
	b = w
	d = u
	e = p1
	f = bN
	g = F
	h = p1
	i = A
	goto a
ex:
	Oy = m.Env.PyObject_GetAttr(m, bN, pZ)
	a = m.M
	bO = Oy
	goto ey
ez:
	p2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p2 {
		goto bK
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = p3
	if p3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bK:
	Oz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	OA = m.G9
	OB = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[65])))
	if Oz != OA {
		goto eA
	}
	OC = m.Env.PyDict_SetItem(m, u, p4, bO)
	a = m.M
	p5 = OC
eB:
	p6 = 0
	if p6 <= p5 {
		goto eC
	}
	c = 322
	b = w
	d = u
	e = 0
	f = p6
	g = F
	h = bO
	i = A
	goto a
eA:
	OD = m.Env.PyObject_SetItem(m, u, p4, bO)
	a = m.M
	p5 = OD
	goto eB
eC:
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p7 {
		goto bL
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p8
	if p8 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bL:
	av = 324
	l = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if l == 0 {
		Ax = av
		Ay = 0
		goto be
	}
	p9 = 0
	qa = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[67])))
	OF = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[36])))
	OG = m.Env.PyDict_SetItem(m, l, OE, OF)
	a = m.M
	if !(p9 <= OG) {
		c = av
		b = w
		d = u
		e = 0
		f = p9
		g = F
		h = l
		i = A
		goto a
	}
	qb = 0
	qc = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[68])))
	OI = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[69])))
	OJ = m.Env.PyDict_SetItem(m, l, OH, OI)
	a = m.M
	if !(qb <= OJ) {
		c = av
		b = w
		d = u
		e = 0
		f = qb
		g = F
		h = l
		i = A
		goto a
	}
	qd = 0
	qe = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[70])))
	OL = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[71])))
	OM = m.Env.PyDict_SetItem(m, l, OK, OL)
	a = m.M
	if !(qd <= OM) {
		c = av
		b = w
		d = u
		e = 0
		f = qd
		g = F
		h = l
		i = A
		goto a
	}
	qf = 0
	qg = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[72])))
	OO = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[73])))
	OP = m.Env.PyDict_SetItem(m, l, ON, OO)
	a = m.M
	if !(qf <= OP) {
		c = av
		b = w
		d = u
		e = 0
		f = qf
		g = F
		h = l
		i = A
		goto a
	}
	qh = 0
	qi = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[74])))
	OR = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[75])))
	OS = m.Env.PyDict_SetItem(m, l, OQ, OR)
	a = m.M
	if !(qh <= OS) {
		c = av
		b = w
		d = u
		e = 0
		f = qh
		g = F
		h = l
		i = A
		goto a
	}
	qj = 0
	qk = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[76])))
	OU = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[77])))
	OV = m.Env.PyDict_SetItem(m, l, OT, OU)
	a = m.M
	if !(qj <= OV) {
		c = av
		b = w
		d = u
		e = 0
		f = qj
		g = F
		h = l
		i = A
		goto a
	}
	ql = 0
	qm = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[78])))
	OX = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[73])))
	OY = m.Env.PyDict_SetItem(m, l, OW, OX)
	a = m.M
	if !(ql <= OY) {
		c = av
		b = w
		d = u
		e = 0
		f = ql
		g = F
		h = l
		i = A
		goto a
	}
	qn = 0
	qo = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[132])))
	O0 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[112])))
	O1 = m.Env.PyDict_SetItem(m, l, OZ, O0)
	a = m.M
	if !(qn <= O1) {
		c = av
		b = w
		d = u
		e = 0
		f = qn
		g = F
		h = l
		i = A
		goto a
	}
	qp = 0
	qq = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[79])))
	O3 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[73])))
	O4 = m.Env.PyDict_SetItem(m, l, O2, O3)
	a = m.M
	if !(qp <= O4) {
		c = av
		b = w
		d = u
		e = 0
		f = qp
		g = F
		h = l
		i = A
		goto a
	}
	qr = 0
	qs = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[80])))
	O6 = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[73])))
	O7 = m.Env.PyDict_SetItem(m, l, O5, O6)
	a = m.M
	if !(qr <= O7) {
		c = av
		b = w
		d = u
		e = 0
		f = qr
		g = F
		h = l
		i = A
		goto a
	}
	qt = 0
	qu = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[81])))
	O9 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[82])))
	Pa = m.Env.PyDict_SetItem(m, l, O8, O9)
	a = m.M
	if !(qt <= Pa) {
		c = av
		b = w
		d = u
		e = 0
		f = qt
		g = F
		h = l
		i = A
		goto a
	}
	qv = 0
	qw = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[83])))
	Pc = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[82])))
	Pd = m.Env.PyDict_SetItem(m, l, Pb, Pc)
	a = m.M
	if !(qv <= Pd) {
		c = av
		b = w
		d = u
		e = 0
		f = qv
		g = F
		h = l
		i = A
		goto a
	}
	qx = 0
	qy = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[84])))
	Pf = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[82])))
	Pg = m.Env.PyDict_SetItem(m, l, Pe, Pf)
	a = m.M
	if !(qx <= Pg) {
		c = av
		b = w
		d = u
		e = 0
		f = qx
		g = F
		h = l
		i = A
		goto a
	}
	qz = 0
	qA = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[85])))
	Pi = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[82])))
	Pj = m.Env.PyDict_SetItem(m, l, Ph, Pi)
	a = m.M
	if !(qz <= Pj) {
		c = av
		b = w
		d = u
		e = 0
		f = qz
		g = F
		h = l
		i = A
		goto a
	}
	qB = 0
	qC = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[86])))
	Pl = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[75])))
	Pm = m.Env.PyDict_SetItem(m, l, Pk, Pl)
	a = m.M
	if !(qB <= Pm) {
		c = av
		b = w
		d = u
		e = 0
		f = qB
		g = F
		h = l
		i = A
		goto a
	}
	qD = 0
	qE = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[87])))
	Po = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[75])))
	Pp = m.Env.PyDict_SetItem(m, l, Pn, Po)
	a = m.M
	if !(qD <= Pp) {
		c = av
		b = w
		d = u
		e = 0
		f = qD
		g = F
		h = l
		i = A
		goto a
	}
	qF = 0
	qG = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[88])))
	Pr = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[89])))
	Ps = m.Env.PyDict_SetItem(m, l, Pq, Pr)
	a = m.M
	if !(qF <= Ps) {
		c = av
		b = w
		d = u
		e = 0
		f = qF
		g = F
		h = l
		i = A
		goto a
	}
	qH = 0
	qI = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[90])))
	Pu = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[91])))
	Pv = m.Env.PyDict_SetItem(m, l, Pt, Pu)
	a = m.M
	if !(qH <= Pv) {
		c = av
		b = w
		d = u
		e = 0
		f = qH
		g = F
		h = l
		i = A
		goto a
	}
	qJ = 0
	qK = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[92])))
	Px = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[93])))
	Py = m.Env.PyDict_SetItem(m, l, Pw, Px)
	a = m.M
	if !(qJ <= Py) {
		c = av
		b = w
		d = u
		e = 0
		f = qJ
		g = F
		h = l
		i = A
		goto a
	}
	qL = 0
	qM = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[94])))
	PA = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[95])))
	PB = m.Env.PyDict_SetItem(m, l, Pz, PA)
	a = m.M
	if !(qL <= PB) {
		c = av
		b = w
		d = u
		e = 0
		f = qL
		g = F
		h = l
		i = A
		goto a
	}
	qN = 0
	qO = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[96])))
	PD = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[95])))
	PE = m.Env.PyDict_SetItem(m, l, PC, PD)
	a = m.M
	if !(qN <= PE) {
		c = av
		b = w
		d = u
		e = 0
		f = qN
		g = F
		h = l
		i = A
		goto a
	}
	qP = 0
	qQ = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[97])))
	PG = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[98])))
	PH = m.Env.PyDict_SetItem(m, l, PF, PG)
	a = m.M
	if !(qP <= PH) {
		c = av
		b = w
		d = u
		e = 0
		f = qP
		g = F
		h = l
		i = A
		goto a
	}
	qR = 0
	qS = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[99])))
	PJ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[95])))
	PK = m.Env.PyDict_SetItem(m, l, PI, PJ)
	a = m.M
	if !(qR <= PK) {
		c = av
		b = w
		d = u
		e = 0
		f = qR
		g = F
		h = l
		i = A
		goto a
	}
	qT = 0
	qU = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[100])))
	PM = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[82])))
	PN = m.Env.PyDict_SetItem(m, l, PL, PM)
	a = m.M
	if !(qT <= PN) {
		c = av
		b = w
		d = u
		e = 0
		f = qT
		g = F
		h = l
		i = A
		goto a
	}
	qV = 0
	qW = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[101])))
	PP = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[95])))
	PQ = m.Env.PyDict_SetItem(m, l, PO, PP)
	a = m.M
	if !(qV <= PQ) {
		c = av
		b = w
		d = u
		e = 0
		f = qV
		g = F
		h = l
		i = A
		goto a
	}
	qX = 0
	qY = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[102])))
	PS = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[75])))
	PT = m.Env.PyDict_SetItem(m, l, PR, PS)
	a = m.M
	if !(qX <= PT) {
		c = av
		b = w
		d = u
		e = 0
		f = qX
		g = F
		h = l
		i = A
		goto a
	}
	qZ = 0
	q0 = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[103])))
	PV = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[75])))
	PW = m.Env.PyDict_SetItem(m, l, PU, PV)
	a = m.M
	if !(qZ <= PW) {
		c = av
		b = w
		d = u
		e = 0
		f = qZ
		g = F
		h = l
		i = A
		goto a
	}
	q1 = 0
	q2 = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[104])))
	PY = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[105])))
	PZ = m.Env.PyDict_SetItem(m, l, PX, PY)
	a = m.M
	if !(q1 <= PZ) {
		c = av
		b = w
		d = u
		e = 0
		f = q1
		g = F
		h = l
		i = A
		goto a
	}
	q3 = 0
	q4 = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[106])))
	P1 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[107])))
	P2 = m.Env.PyDict_SetItem(m, l, P0, P1)
	a = m.M
	if !(q3 <= P2) {
		c = av
		b = w
		d = u
		e = 0
		f = q3
		g = F
		h = l
		i = A
		goto a
	}
	q5 = 0
	q6 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[108])))
	P4 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[109])))
	P5 = m.Env.PyDict_SetItem(m, l, P3, P4)
	a = m.M
	if !(q5 <= P5) {
		c = av
		b = w
		d = u
		e = 0
		f = q5
		g = F
		h = l
		i = A
		goto a
	}
	q7 = 0
	q8 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[50])))
	P7 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[110])))
	P8 = m.Env.PyDict_SetItem(m, l, P6, P7)
	a = m.M
	if !(q7 <= P8) {
		c = av
		b = w
		d = u
		e = 0
		f = q7
		g = F
		h = l
		i = A
		goto a
	}
	q9 = 0
	ra = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[111])))
	Qa = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[112])))
	Qb = m.Env.PyDict_SetItem(m, l, P9, Qa)
	a = m.M
	if !(q9 <= Qb) {
		c = av
		b = w
		d = u
		e = 0
		f = q9
		g = F
		h = l
		i = A
		goto a
	}
	rb = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[113])))
	Qd = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[114])))
	Qe = m.Env.PyDict_SetItem(m, l, Qc, Qd)
	a = m.M
	if Qe < 0 {
		goto bf
	}
	dV = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[133])))
	Qg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[59])))
	Qh = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	Qi = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[134])))
	L = Fn5968(m, dV+794848, Qf, Qg, Qh, Qi)
	a = m.M
	if L == 0 {
		goto bf
	}
	Qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	Qk = m.Env.PyList_Append(m, F, L)
	a = m.M
	aG = 0
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[117])))
	rc = m.Env.PyObject_CallObject(m, Qm, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = rc
	if rc == aG {
		c = av
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Qn = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[52])))
	rd = Fn5963(m, Qo)
	a = m.M
	if rd == 0 {
		c = 326
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Qp)+8)) = rd
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[55])))
	re = Fn5963(m, Qr)
	a = m.M
	if re == 0 {
		c = 328
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Qs)+12)) = re
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[55])))
	rf = Fn5963(m, Qu)
	a = m.M
	if rf == 0 {
		c = 330
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Qv)+16)) = rf
	Qw = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[55])))
	rg = Fn5963(m, Qx)
	a = m.M
	if rg == 0 {
		c = 331
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Qy)+20)) = rg
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[55])))
	rh = Fn5963(m, QA)
	a = m.M
	if rh == 0 {
		c = 332
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QB = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QB)+24)) = rh
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[55])))
	ri = Fn5963(m, QD)
	a = m.M
	if ri == 0 {
		c = 333
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QE = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QE)+28)) = ri
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[55])))
	rj = Fn5963(m, QG)
	a = m.M
	if rj == 0 {
		c = 335
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QH = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QH)+32)) = rj
	QI = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[55])))
	rk = Fn5963(m, QJ)
	a = m.M
	if rk == 0 {
		c = 336
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QK = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QK)+36)) = rk
	QL = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[55])))
	rl = Fn5963(m, QM)
	a = m.M
	if rl == 0 {
		c = 350
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QN = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QN)+40)) = rl
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[55])))
	rm = Fn5963(m, QP)
	a = m.M
	if rm == 0 {
		c = 351
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QQ)+44)) = rm
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[55])))
	rn = Fn5963(m, QS)
	a = m.M
	if rn == 0 {
		c = 352
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QT = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QT)+48)) = rn
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[55])))
	ro = Fn5963(m, QV)
	a = m.M
	if ro == 0 {
		c = 353
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QW = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QW)+52)) = ro
	QX = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[55])))
	rp = Fn5963(m, QY)
	a = m.M
	if rp == 0 {
		c = 354
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(QZ)+56)) = rp
	Q0 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[55])))
	rq = Fn5963(m, Q1)
	a = m.M
	if rq == 0 {
		c = 355
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Q2)+60)) = rq
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[55])))
	rr = Fn5963(m, Q4)
	a = m.M
	if rr == 0 {
		c = 356
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Q5)+64)) = rr
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[55])))
	rs = Fn5963(m, Q7)
	a = m.M
	if rs == 0 {
		c = 357
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Q8)+68)) = rs
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[55])))
	rt = Fn5963(m, Ra)
	a = m.M
	if rt == 0 {
		c = 358
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Rb)+72)) = rt
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[55])))
	ru = Fn5963(m, Rd)
	a = m.M
	if ru == 0 {
		c = 359
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Re = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Re)+76)) = ru
	Rf = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[55])))
	rv = Fn5963(m, Rg)
	a = m.M
	if rv == 0 {
		c = 366
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Rh)+80)) = rv
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[55])))
	rw = Fn5963(m, Rj)
	a = m.M
	if rw == 0 {
		c = 368
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Rk)+84)) = rw
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[55])))
	rx = Fn5963(m, Rm)
	a = m.M
	if rx == 0 {
		c = 372
		b = w
		d = u
		e = aG
		f = L
		g = F
		h = l
		i = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = l
	Rn = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(Rn)+88)) = rx
	Ro = m.G2
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = Ro + 3269
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dW + 1
	if dW == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	Rp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Rq = m.G9
	Rr = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[118])))
	if Rp != Rq {
		goto eD
	}
	Rs = m.Env.PyDict_SetItem(m, u, ry, L)
	a = m.M
	rz = Rs
eE:
	if rz < 0 {
		a7 = av
		a8 = w
		a9 = u
		ba = L
		bb = F
		bc = A
		goto i
	}
	rA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rA {
		goto bM
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rB
	if rB != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bM:
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[131])))
	bP = Fn5967(m, A, Rv, w, u)
	a = m.M
	if bP != 0 {
		goto eF
	}
	Ax = 321
	Ay = 0
	goto be
eD:
	Rt = m.Env.PyObject_SetItem(m, u, ry, L)
	a = m.M
	rz = Rt
	goto eE
eF:
	Rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Fn5970(m, F, bP)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rC {
		goto bN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rD
	if rD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	rE = 0
	rF = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[1])))
	Ry = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[131])))
	Rz = m.Env.PyDict_SetItem(m, Rx, Ry, bP)
	a = m.M
	if !(rE <= Rz) {
		a7 = 321
		a8 = w
		a9 = u
		ba = bP
		bb = rE
		bc = A
		goto i
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rG {
		goto bO
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rH
	if rH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bO:
	rI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rI {
		goto bP
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = rJ
	if rJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bP:
	rK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rK {
		goto bQ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rL
	if rL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bQ:
	rM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rM {
		goto bR
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rN
	if rN != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bR:
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[64])))
	c9 = Fn5963(m, RB)
	a = m.M
	if c9 == 0 {
		aa = 411
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c9
	rO = 0
	aT = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aT == 0 {
		f7 = 0
		eo = 411
		ep = c9
		eq = f7
		er = rO
		es = f7
		et = f7
		goto A
	}
	rP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rP {
		goto bS
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rQ
	if rQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bS:
	rR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rR {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = rR + 1
eG:
	ag = Fn5964(m, aT)
	a = m.M
	if ag == 0 {
		e6 = 0
		c = 411
		b = aT
		d = e6
		e = e6
		f = rO
		g = e6
		h = e6
		i = aT
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rS {
		goto bT
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rT
	if rT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bT:
	ah = Fn5965(m, ag)
	a = m.M
	if ah == 0 {
		f8 = 0
		dq = 411
		dr = ag
		ds = f8
		dt = f8
		du = f8
		dv = aT
		goto E
	}
	dX = 411
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[135])))
	RC = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[59])))
	ae = Fn5966(m, ah, ag, rV, rV, RC)
	a = m.M
	if ae == 0 {
		f9 = 0
		b4 = dX
		b5 = ah
		b6 = ag
		b7 = f9
		b8 = f9
		b9 = f9
		ca = aT
		goto t
	}
	if ag == aT {
		goto eH
	}
	rW = 0
	RD = m.G1
	RE = m.Env.PyDict_SetItemString(m, ae, RD+88144, aT)
	a = m.M
	if RE < rW {
		aj = dX
		ak = ah
		al = ag
		am = ae
		an = rW
		ao = aT
		goto d
	}
eH:
	rX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rX {
		goto bU
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rY
	if rY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bU:
	ga = 0
	aw = m.Env.PyList_New(m, ga)
	a = m.M
	if aw == 0 {
		gb = 0
		c = dX
		b = ah
		d = ag
		e = gb
		f = ae
		g = ga
		h = gb
		i = gb
		goto a
	}
	RF = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[58])))
	bQ = Fn5963(m, RG)
	a = m.M
	if bQ == 0 {
		aj = 412
		ak = ah
		al = ag
		am = ae
		an = ga
		ao = aw
		goto d
	}
	RH = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[63])))
	RI = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(RI)+72))
	if r0 == 0 {
		goto eI
	}
	RJ = m.T0[r0].(func(*base.Module, int32, int32) int32)(m, bQ, rZ)
	a = m.M
	bR = RJ
eJ:
	if bR != 0 {
		goto eK
	}
	r1 = 0
	c = 412
	b = ah
	d = ag
	e = r1
	f = ae
	g = bQ
	h = r1
	i = aw
	goto a
eI:
	RK = m.Env.PyObject_GetAttr(m, bQ, rZ)
	a = m.M
	bR = RK
	goto eJ
eK:
	r2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < r2 {
		goto bV
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = r3
	if r3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bV:
	RL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	RM = m.G9
	RN = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[65])))
	if RL != RM {
		goto eL
	}
	RO = m.Env.PyDict_SetItem(m, ae, r4, bR)
	a = m.M
	r5 = RO
eM:
	r6 = 0
	if r6 <= r5 {
		goto eN
	}
	c = 412
	b = ah
	d = ag
	e = 0
	f = ae
	g = r6
	h = bR
	i = aw
	goto a
eL:
	RP = m.Env.PyObject_SetItem(m, ae, r4, bR)
	a = m.M
	r5 = RP
	goto eM
eN:
	r7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < r7 {
		goto bW
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = r8
	if r8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bW:
	I = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if I == 0 {
		r9 = 0
		b4 = 414
		b5 = ah
		b6 = ag
		b7 = r9
		b8 = ae
		b9 = r9
		ca = aw
		goto t
	}
	sa = 0
	sb = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[67])))
	RR = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[36])))
	RS = m.Env.PyDict_SetItem(m, I, RQ, RR)
	a = m.M
	if RS < sa {
		aD = sa
		goto f
	}
	sc = 0
	sd = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[68])))
	RU = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[69])))
	RV = m.Env.PyDict_SetItem(m, I, RT, RU)
	a = m.M
	if RV < sc {
		aD = sc
		goto f
	}
	se = 0
	sf = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[70])))
	RX = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[71])))
	RY = m.Env.PyDict_SetItem(m, I, RW, RX)
	a = m.M
	if RY < se {
		aD = se
		goto f
	}
	sg = 0
	sh = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[72])))
	R0 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[73])))
	R1 = m.Env.PyDict_SetItem(m, I, RZ, R0)
	a = m.M
	if R1 < sg {
		aD = sg
		goto f
	}
	si = 0
	sj = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[74])))
	R3 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[75])))
	R4 = m.Env.PyDict_SetItem(m, I, R2, R3)
	a = m.M
	if R4 < si {
		aD = si
		goto f
	}
	sk = 0
	sl = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[76])))
	R6 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[77])))
	R7 = m.Env.PyDict_SetItem(m, I, R5, R6)
	a = m.M
	if R7 < sk {
		aD = sk
		goto f
	}
	sm = 0
	sn = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[78])))
	R9 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[73])))
	Sa = m.Env.PyDict_SetItem(m, I, R8, R9)
	a = m.M
	if Sa < sm {
		aD = sm
		goto f
	}
	so = 0
	sp = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[79])))
	Sc = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[73])))
	Sd = m.Env.PyDict_SetItem(m, I, Sb, Sc)
	a = m.M
	if Sd < so {
		aD = so
		goto f
	}
	sq = 0
	sr = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[80])))
	Sf = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[73])))
	Sg = m.Env.PyDict_SetItem(m, I, Se, Sf)
	a = m.M
	if Sg < sq {
		aD = sq
		goto f
	}
	ss = 0
	st = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[81])))
	Si = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[82])))
	Sj = m.Env.PyDict_SetItem(m, I, Sh, Si)
	a = m.M
	if Sj < ss {
		aD = ss
		goto f
	}
	su = 0
	sv = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[83])))
	Sl = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[82])))
	Sm = m.Env.PyDict_SetItem(m, I, Sk, Sl)
	a = m.M
	if Sm < su {
		aD = su
		goto f
	}
	sw = 0
	sx = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[84])))
	So = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[82])))
	Sp = m.Env.PyDict_SetItem(m, I, Sn, So)
	a = m.M
	if Sp < sw {
		aD = sw
		goto f
	}
	sy = 0
	sz = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[85])))
	Sr = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[82])))
	Ss = m.Env.PyDict_SetItem(m, I, Sq, Sr)
	a = m.M
	if Ss < sy {
		aD = sy
		goto f
	}
	sA = 0
	sB = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[86])))
	Su = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[75])))
	Sv = m.Env.PyDict_SetItem(m, I, St, Su)
	a = m.M
	if Sv < sA {
		aD = sA
		goto f
	}
	sC = 0
	sD = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[87])))
	Sx = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[75])))
	Sy = m.Env.PyDict_SetItem(m, I, Sw, Sx)
	a = m.M
	if Sy < sC {
		aD = sC
		goto f
	}
	sE = 0
	sF = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[88])))
	SA = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[89])))
	SB = m.Env.PyDict_SetItem(m, I, Sz, SA)
	a = m.M
	if SB < sE {
		aD = sE
		goto f
	}
	sG = 0
	sH = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[90])))
	SD = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[91])))
	SE = m.Env.PyDict_SetItem(m, I, SC, SD)
	a = m.M
	if SE < sG {
		aD = sG
		goto f
	}
	sI = 0
	sJ = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[92])))
	SG = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[93])))
	SH = m.Env.PyDict_SetItem(m, I, SF, SG)
	a = m.M
	if SH < sI {
		aD = sI
		goto f
	}
	sK = 0
	sL = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[94])))
	SJ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[95])))
	SK = m.Env.PyDict_SetItem(m, I, SI, SJ)
	a = m.M
	if SK < sK {
		aD = sK
		goto f
	}
	sM = 0
	sN = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[96])))
	SM = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[95])))
	SN = m.Env.PyDict_SetItem(m, I, SL, SM)
	a = m.M
	if SN < sM {
		aD = sM
		goto f
	}
	sO = 0
	sP = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[97])))
	SP = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[98])))
	SQ = m.Env.PyDict_SetItem(m, I, SO, SP)
	a = m.M
	if SQ < sO {
		aD = sO
		goto f
	}
	sQ = 0
	sR = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[99])))
	SS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[95])))
	ST = m.Env.PyDict_SetItem(m, I, SR, SS)
	a = m.M
	if ST < sQ {
		aD = sQ
		goto f
	}
	sS = 0
	sT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[100])))
	SV = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[82])))
	SW = m.Env.PyDict_SetItem(m, I, SU, SV)
	a = m.M
	if SW < sS {
		aD = sS
		goto f
	}
	sU = 0
	sV = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[101])))
	SY = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[95])))
	SZ = m.Env.PyDict_SetItem(m, I, SX, SY)
	a = m.M
	if SZ < sU {
		aD = sU
		goto f
	}
	sW = 0
	sX = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[102])))
	S1 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[75])))
	S2 = m.Env.PyDict_SetItem(m, I, S0, S1)
	a = m.M
	if S2 < sW {
		aD = sW
		goto f
	}
	sY = 0
	sZ = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[103])))
	S4 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[75])))
	S5 = m.Env.PyDict_SetItem(m, I, S3, S4)
	a = m.M
	if S5 < sY {
		aD = sY
		goto f
	}
	s0 = 0
	s1 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[104])))
	S7 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[105])))
	S8 = m.Env.PyDict_SetItem(m, I, S6, S7)
	a = m.M
	if S8 < s0 {
		aD = s0
		goto f
	}
	s2 = 0
	s3 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[106])))
	Ta = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[107])))
	Tb = m.Env.PyDict_SetItem(m, I, S9, Ta)
	a = m.M
	if Tb < s2 {
		aD = s2
		goto f
	}
	s4 = 0
	s5 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[108])))
	Td = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[109])))
	Te = m.Env.PyDict_SetItem(m, I, Tc, Td)
	a = m.M
	if Te < s4 {
		aD = s4
		goto f
	}
	s6 = 0
	s7 = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[50])))
	Tg = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[110])))
	Th = m.Env.PyDict_SetItem(m, I, Tf, Tg)
	a = m.M
	if Th < s6 {
		aD = s6
		goto f
	}
	s8 = 0
	s9 = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[111])))
	Tj = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[112])))
	Tk = m.Env.PyDict_SetItem(m, I, Ti, Tj)
	a = m.M
	if Tk < s8 {
		aD = s8
		goto f
	}
	ta = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[113])))
	Tm = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[114])))
	Tn = m.Env.PyDict_SetItem(m, I, Tl, Tm)
	a = m.M
	if Tn < 0 {
		goto bg
	}
	dY = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[136])))
	Tp = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[59])))
	Tq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	Tr = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[137])))
	N = Fn5968(m, dY+794864, To, Tp, Tq, Tr)
	a = m.M
	if N == 0 {
		goto bg
	}
	Ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Tt = m.Env.PyList_Append(m, aw, N)
	a = m.M
	aJ = 0
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[117])))
	tb = m.Env.PyObject_CallObject(m, Tv, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = tb
	if tb == 0 {
		c = 414
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[52])))
	tc = Fn5963(m, Tx)
	a = m.M
	if tc == 0 {
		c = 416
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Ty)+8)) = tc
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[55])))
	td = Fn5963(m, TA)
	a = m.M
	if td == 0 {
		c = 418
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TB = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TB)+12)) = td
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[55])))
	te = Fn5963(m, TD)
	a = m.M
	if te == 0 {
		c = 420
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TE = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TE)+16)) = te
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[55])))
	tf = Fn5963(m, TG)
	a = m.M
	if tf == 0 {
		c = 421
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TH = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TH)+20)) = tf
	TI = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[55])))
	tg = Fn5963(m, TJ)
	a = m.M
	if tg == 0 {
		c = 422
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TK = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TK)+24)) = tg
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[55])))
	th = Fn5963(m, TM)
	a = m.M
	if th == 0 {
		c = 423
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TN = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TN)+28)) = th
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[55])))
	ti = Fn5963(m, TP)
	a = m.M
	if ti == 0 {
		c = 424
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TQ = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TQ)+32)) = ti
	TR = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[55])))
	tj = Fn5963(m, TS)
	a = m.M
	if tj == 0 {
		c = 425
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TT = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TT)+36)) = tj
	TU = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[55])))
	tk = Fn5963(m, TV)
	a = m.M
	if tk == 0 {
		c = 439
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TW = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TW)+40)) = tk
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[55])))
	tl = Fn5963(m, TY)
	a = m.M
	if tl == 0 {
		c = 440
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(TZ)+44)) = tl
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[55])))
	tm = Fn5963(m, T2)
	a = m.M
	if tm == 0 {
		c = 441
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(T3)+48)) = tm
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[55])))
	tn = Fn5963(m, T5)
	a = m.M
	if tn == 0 {
		c = 442
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(T6)+52)) = tn
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[55])))
	to = Fn5963(m, T8)
	a = m.M
	if to == 0 {
		c = 443
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	T9 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(T9)+56)) = to
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[55])))
	tp = Fn5963(m, Ub)
	a = m.M
	if tp == 0 {
		c = 444
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Uc)+60)) = tp
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[55])))
	tq = Fn5963(m, Ue)
	a = m.M
	if tq == 0 {
		c = 445
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Uf)+64)) = tq
	Ug = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[55])))
	tr = Fn5963(m, Uh)
	a = m.M
	if tr == 0 {
		c = 446
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Ui)+68)) = tr
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[55])))
	ts = Fn5963(m, Uk)
	a = m.M
	if ts == 0 {
		c = 447
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Ul)+72)) = ts
	Um = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[55])))
	tt = Fn5963(m, Un)
	a = m.M
	if tt == 0 {
		c = 448
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Uo = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Uo)+76)) = tt
	Up = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[55])))
	tu = Fn5963(m, Uq)
	a = m.M
	if tu == 0 {
		c = 455
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Ur)+80)) = tu
	Us = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[55])))
	tv = Fn5963(m, Ut)
	a = m.M
	if tv == 0 {
		c = 457
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Uu)+84)) = tv
	Uv = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[55])))
	tw = Fn5963(m, Uw)
	a = m.M
	if tw == 0 {
		c = 461
		b = ah
		d = ag
		e = aJ
		f = ae
		g = N
		h = I
		i = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = I
	Ux = *(*int32)(unsafe.Add(a, uint32(N)+56))
	*(*int32)(unsafe.Add(a, uint32(Ux)+88)) = tw
	Uy = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = Uy + 3270
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dZ + 1
	if dZ == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	Uz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	UA = m.G9
	UB = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[118])))
	if Uz != UA {
		goto eO
	}
	UC = m.Env.PyDict_SetItem(m, ae, tx, N)
	a = m.M
	ty = UC
eP:
	if 0 <= ty {
		goto eQ
	}
	a7 = 414
	a8 = ah
	a9 = ag
	ba = ae
	bb = N
	bc = aw
	goto i
eO:
	UD = m.Env.PyObject_SetItem(m, ae, tx, N)
	a = m.M
	ty = UD
	goto eP
eQ:
	tz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < tz {
		goto bX
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = tA
	if tA != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bX:
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[135])))
	bS = Fn5967(m, ah, UF, ag, ae)
	a = m.M
	if bS == 0 {
		tB = 0
		b4 = dX
		b5 = ah
		b6 = ag
		b7 = tB
		b8 = ae
		b9 = tB
		ca = aw
		goto t
	}
	UG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	Fn5970(m, aw, bS)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tC {
		goto bY
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = tD
	if tD != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bY:
	tE = 0
	tF = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	UI = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[135])))
	UJ = m.Env.PyDict_SetItem(m, UH, UI, bS)
	a = m.M
	if UJ < tE {
		a7 = dX
		a8 = ah
		a9 = ag
		ba = ae
		bb = bS
		bc = tE
		goto i
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tG {
		goto bZ
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tH
	if tH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bZ:
	tI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tI {
		goto b0
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = tJ
	if tJ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b0:
	tK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < tK {
		goto b1
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = tL
	if tL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b1:
	tM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < tM {
		goto b2
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = tN
	if tN != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b2:
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[47])))
	da = Fn5963(m, UL)
	a = m.M
	if da == 0 {
		aa = 499
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = da
	aZ = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aZ == 0 {
		AK = 499
		AL = da
		AM = 0
		goto aS
	}
	tO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < tO {
		goto b3
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = tP
	if tP != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b3:
	tQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tQ {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tQ + 1
eR:
	e7 = 499
	r = Fn5964(m, aZ)
	a = m.M
	if r == 0 {
		AJ = e7
		gx = aZ
		goto aT
	}
	tR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tR {
		goto b4
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tS
	if tS != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b4:
	tT = 0
	x = Fn5965(m, r)
	a = m.M
	if x == 0 {
		tU = 0
		eo = e7
		ep = aZ
		eq = tU
		er = r
		es = tU
		et = tT
		goto A
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[138])))
	UM = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[59])))
	q = Fn5966(m, x, r, tW, tW, UM)
	a = m.M
	if q != 0 {
		goto eu
	}
	tX = e7
	tY = aZ
	tZ = x
	t0 = r
	t1 = tT
	goto et
ew:
	ar = 500
	j = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if j == 0 {
		gs = ar
		gt = C
		gu = x
		gv = r
		gw = q
		goto K
	}
	t6 = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[67])))
	UQ = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[36])))
	UR = m.Env.PyDict_SetItem(m, j, UP, UQ)
	a = m.M
	if UR < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	t7 = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[68])))
	UT = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[69])))
	UU = m.Env.PyDict_SetItem(m, j, US, UT)
	a = m.M
	if UU < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	t8 = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[70])))
	UW = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[71])))
	UX = m.Env.PyDict_SetItem(m, j, UV, UW)
	a = m.M
	if UX < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	t9 = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[139])))
	UZ = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[95])))
	U0 = m.Env.PyDict_SetItem(m, j, UY, UZ)
	a = m.M
	if U0 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ua = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[140])))
	U2 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[120])))
	U3 = m.Env.PyDict_SetItem(m, j, U1, U2)
	a = m.M
	if U3 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ub = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[72])))
	U5 = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[73])))
	U6 = m.Env.PyDict_SetItem(m, j, U4, U5)
	a = m.M
	if U6 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uc = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[74])))
	U8 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[75])))
	U9 = m.Env.PyDict_SetItem(m, j, U7, U8)
	a = m.M
	if U9 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ud = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[76])))
	Vb = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[77])))
	Vc = m.Env.PyDict_SetItem(m, j, Va, Vb)
	a = m.M
	if Vc < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ue = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[78])))
	Ve = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[73])))
	Vf = m.Env.PyDict_SetItem(m, j, Vd, Ve)
	a = m.M
	if Vf < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[79])))
	Vh = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[73])))
	Vi = m.Env.PyDict_SetItem(m, j, Vg, Vh)
	a = m.M
	if Vi < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ug = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[80])))
	Vk = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[73])))
	Vl = m.Env.PyDict_SetItem(m, j, Vj, Vk)
	a = m.M
	if Vl < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uh = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[81])))
	Vn = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[82])))
	Vo = m.Env.PyDict_SetItem(m, j, Vm, Vn)
	a = m.M
	if Vo < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ui = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[83])))
	Vq = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[82])))
	Vr = m.Env.PyDict_SetItem(m, j, Vp, Vq)
	a = m.M
	if Vr < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uj = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[84])))
	Vt = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[82])))
	Vu = m.Env.PyDict_SetItem(m, j, Vs, Vt)
	a = m.M
	if Vu < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uk = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[85])))
	Vw = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[82])))
	Vx = m.Env.PyDict_SetItem(m, j, Vv, Vw)
	a = m.M
	if Vx < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ul = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[86])))
	Vz = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[75])))
	VA = m.Env.PyDict_SetItem(m, j, Vy, Vz)
	a = m.M
	if VA < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	um = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[87])))
	VC = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[75])))
	VD = m.Env.PyDict_SetItem(m, j, VB, VC)
	a = m.M
	if VD < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	un = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[88])))
	VF = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[89])))
	VG = m.Env.PyDict_SetItem(m, j, VE, VF)
	a = m.M
	if VG < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uo = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[90])))
	VI = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[91])))
	VJ = m.Env.PyDict_SetItem(m, j, VH, VI)
	a = m.M
	if VJ < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	up = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[92])))
	VL = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[93])))
	VM = m.Env.PyDict_SetItem(m, j, VK, VL)
	a = m.M
	if VM < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uq = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[94])))
	VO = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[95])))
	VP = m.Env.PyDict_SetItem(m, j, VN, VO)
	a = m.M
	if VP < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ur = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[96])))
	VR = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[95])))
	VS = m.Env.PyDict_SetItem(m, j, VQ, VR)
	a = m.M
	if VS < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	us = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[97])))
	VU = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[98])))
	VV = m.Env.PyDict_SetItem(m, j, VT, VU)
	a = m.M
	if VV < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ut = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[99])))
	VX = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[95])))
	VY = m.Env.PyDict_SetItem(m, j, VW, VX)
	a = m.M
	if VY < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uu = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[100])))
	V0 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[82])))
	V1 = m.Env.PyDict_SetItem(m, j, VZ, V0)
	a = m.M
	if V1 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uv = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[101])))
	V3 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[95])))
	V4 = m.Env.PyDict_SetItem(m, j, V2, V3)
	a = m.M
	if V4 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uw = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[102])))
	V6 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[75])))
	V7 = m.Env.PyDict_SetItem(m, j, V5, V6)
	a = m.M
	if V7 < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	ux = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[103])))
	V9 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[75])))
	Wa = m.Env.PyDict_SetItem(m, j, V8, V9)
	a = m.M
	if Wa < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uy = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[104])))
	Wc = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[105])))
	Wd = m.Env.PyDict_SetItem(m, j, Wb, Wc)
	a = m.M
	if Wd < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uz = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[106])))
	Wf = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[107])))
	Wg = m.Env.PyDict_SetItem(m, j, We, Wf)
	a = m.M
	if Wg < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uA = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[108])))
	Wi = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[109])))
	Wj = m.Env.PyDict_SetItem(m, j, Wh, Wi)
	a = m.M
	if Wj < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uB = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[50])))
	Wl = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[110])))
	Wm = m.Env.PyDict_SetItem(m, j, Wk, Wl)
	a = m.M
	if Wm < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uC = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[111])))
	Wo = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[112])))
	Wp = m.Env.PyDict_SetItem(m, j, Wn, Wo)
	a = m.M
	if Wp < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	uD = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[113])))
	Wr = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[114])))
	Ws = m.Env.PyDict_SetItem(m, j, Wq, Wr)
	a = m.M
	if Ws < 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	d0 = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[141])))
	Wu = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[59])))
	Wv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	Ww = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[142])))
	O = Fn5968(m, d0+794880, Wt, Wu, Wv, Ww)
	a = m.M
	if O == 0 {
		aj = ar
		ak = C
		al = x
		am = r
		an = q
		ao = j
		goto d
	}
	Wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	Wy = m.Env.PyList_Append(m, C, O)
	a = m.M
	aH = 0
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[117])))
	uE = m.Env.PyObject_CallObject(m, WA, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = uE
	if uE == aH {
		c = ar
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WB = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[52])))
	uF = Fn5963(m, WC)
	a = m.M
	if uF == 0 {
		c = 502
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WD = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WD)+8)) = uF
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[55])))
	uG = Fn5963(m, WF)
	a = m.M
	if uG == 0 {
		c = 504
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WG = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WG)+12)) = uG
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[55])))
	uH = Fn5963(m, WI)
	a = m.M
	if uH == 0 {
		c = 508
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WJ)+16)) = uH
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[55])))
	uI = Fn5963(m, WL)
	a = m.M
	if uI == 0 {
		c = 509
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WM = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WM)+20)) = uI
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[55])))
	uJ = Fn5963(m, WO)
	a = m.M
	if uJ == 0 {
		c = 510
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WP = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WP)+24)) = uJ
	WQ = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[55])))
	uK = Fn5963(m, WR)
	a = m.M
	if uK == 0 {
		c = 511
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WS = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WS)+28)) = uK
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[55])))
	uL = Fn5963(m, WU)
	a = m.M
	if uL == 0 {
		c = 512
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WV = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WV)+32)) = uL
	WW = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[55])))
	uM = Fn5963(m, WX)
	a = m.M
	if uM == 0 {
		c = 513
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	WY = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(WY)+36)) = uM
	WZ = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[55])))
	uN = Fn5963(m, W0)
	a = m.M
	if uN == 0 {
		c = 527
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	W1 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(W1)+40)) = uN
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[55])))
	uO = Fn5963(m, W3)
	a = m.M
	if uO == 0 {
		c = 528
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(W4)+44)) = uO
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[55])))
	uP = Fn5963(m, W6)
	a = m.M
	if uP == 0 {
		c = 529
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	W7 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(W7)+48)) = uP
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[55])))
	uQ = Fn5963(m, W9)
	a = m.M
	if uQ == 0 {
		c = 530
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xa)+52)) = uQ
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[55])))
	uR = Fn5963(m, Xc)
	a = m.M
	if uR == 0 {
		c = 531
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xd)+56)) = uR
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[55])))
	uS = Fn5963(m, Xf)
	a = m.M
	if uS == 0 {
		c = 532
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xg = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xg)+60)) = uS
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[55])))
	uT = Fn5963(m, Xi)
	a = m.M
	if uT == 0 {
		c = 533
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xj)+64)) = uT
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[55])))
	uU = Fn5963(m, Xl)
	a = m.M
	if uU == 0 {
		c = 534
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xm = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xm)+68)) = uU
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[55])))
	uV = Fn5963(m, Xo)
	a = m.M
	if uV == 0 {
		c = 535
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xp = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xp)+72)) = uV
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[55])))
	uW = Fn5963(m, Xr)
	a = m.M
	if uW == 0 {
		c = 536
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xs = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xs)+76)) = uW
	Xt = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[55])))
	uX = Fn5963(m, Xu)
	a = m.M
	if uX == 0 {
		c = 543
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xv)+80)) = uX
	Xw = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[55])))
	uY = Fn5963(m, Xx)
	a = m.M
	if uY == 0 {
		c = 545
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	Xy = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(Xy)+84)) = uY
	Xz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[55])))
	uZ = Fn5963(m, XA)
	a = m.M
	if uZ == 0 {
		c = 549
		b = C
		d = x
		e = aH
		f = r
		g = q
		h = O
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = j
	XB = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(XB)+88)) = uZ
	XC = m.G2
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = XC + 3271
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
	if d1 == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	XD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	XE = m.G9
	XF = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[118])))
	if XD != XE {
		goto eS
	}
	XG = m.Env.PyDict_SetItem(m, q, u0, O)
	a = m.M
	u1 = XG
eT:
	u2 = 0
	if u2 <= u1 {
		goto eU
	}
	c = ar
	b = C
	d = x
	e = 0
	f = r
	g = q
	h = O
	i = u2
	goto a
eS:
	XH = m.Env.PyObject_SetItem(m, q, u0, O)
	a = m.M
	u1 = XH
	goto eT
eU:
	u3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < u3 {
		goto b5
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = u4
	if u4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b5:
	gd = 611
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		ei = gd
		ej = C
		ek = x
		el = 0
		em = r
		en = q
		goto x
	}
	u5 = 0
	u6 = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[119])))
	XJ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[120])))
	XK = m.Env.PyDict_SetItem(m, bT, XI, XJ)
	a = m.M
	if XK < u5 {
		goto bh
	}
	d2 = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[143])))
	XM = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[59])))
	XN = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	XO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[144])))
	bB = Fn5968(m, d2+794896, XL, XM, XN, XO)
	a = m.M
	if bB == 0 {
		goto bh
	}
	XP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = bT
	d3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d3 + 1
	if d3 == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
U:
	XQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	XR = m.G9
	XS = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[123])))
	if XQ != XR {
		goto eV
	}
	XT = m.Env.PyDict_SetItem(m, q, u7, bB)
	a = m.M
	u8 = XT
eW:
	if 0 <= u8 {
		goto eX
	}
	u9 = 0
	c = gd
	b = C
	d = x
	e = u9
	f = r
	g = q
	h = u9
	i = bB
	goto a
eV:
	XU = m.Env.PyObject_SetItem(m, q, u7, bB)
	a = m.M
	u8 = XU
	goto eW
eX:
	va = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < va {
		goto b6
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vb
	if vb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b6:
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[138])))
	bU = Fn5967(m, x, XW, r, q)
	a = m.M
	if bU == 0 {
		ei = 499
		ej = C
		ek = x
		el = 0
		em = r
		en = q
		goto x
	}
	XX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	Fn5970(m, C, bU)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < vc {
		goto b7
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = vd
	if vd != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b7:
	ve = 0
	vf = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[1])))
	XZ = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[138])))
	X0 = m.Env.PyDict_SetItem(m, XY, XZ, bU)
	a = m.M
	if !(ve <= X0) {
		R = 499
		S = x
		T = 0
		U = r
		V = q
		W = ve
		X = bU
		goto b
	}
	vg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vg {
		goto b8
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = vh
	if vh != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b8:
	vi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < vi {
		goto b9
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = vj
	if vj != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b9:
	vk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < vk {
		goto ca
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = vl
	if vl != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ca:
	vm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < vm {
		goto cb
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = vn
	if vn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cb:
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[138])))
	db = Fn5963(m, X2)
	a = m.M
	if db == 0 {
		aa = 615
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = db
	a0 = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if a0 == 0 {
		vo = 0
		cr = 615
		cs = db
		ct = vo
		cu = vo
		goto v
	}
	vp = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vp {
		goto cc
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = vq
	if vq != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cc:
	vr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vr {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = vr + 1
eY:
	ai = Fn5964(m, a0)
	a = m.M
	if ai == 0 {
		AF = 615
		gr = a0
		AG = 0
		goto aV
	}
	vs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vs {
		goto cd
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vt
	if vt != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cd:
	dc = 615
	at = Fn5965(m, ai)
	a = m.M
	if at == 0 {
		vu = 0
		a2 = dc
		a3 = a0
		a4 = vu
		a5 = ai
		a6 = vu
		goto j
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[145])))
	X3 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[59])))
	aq = Fn5966(m, at, ai, vw, vw, X3)
	a = m.M
	if aq == 0 {
		a2 = dc
		a3 = a0
		a4 = at
		a5 = ai
		a6 = 0
		goto j
	}
	if ai == a0 {
		goto eZ
	}
	X4 = m.G1
	X5 = m.Env.PyDict_SetItemString(m, aq, X4+88144, a0)
	a = m.M
	if X5 < 0 {
		a2 = dc
		a3 = a0
		a4 = at
		a5 = ai
		a6 = aq
		goto j
	}
eZ:
	vx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vx {
		goto ce
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vy
	if vy != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ce:
	e8 = 0
	aB = m.Env.PyList_New(m, e8)
	a = m.M
	if aB == e8 {
		xR = dc
		xS = at
		xT = ai
		xU = e8
		xV = aq
		goto cf
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if G != 0 {
		goto e0
	}
	R = 616
	S = aB
	T = 0
	U = at
	V = ai
	W = e8
	X = aq
	goto b
e1:
	adZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	Fn5970(m, aC, bW)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < xX {
		goto cg
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = xY
	if xY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cg:
	xZ = 0
	x0 = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[1])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[146])))
	ad2 = m.Env.PyDict_SetItem(m, ad0, ad1, bW)
	a = m.M
	if xZ <= ad2 {
		goto e2
	}
	cv = 703
	cw = bW
	cx = xZ
	cy = ay
	cz = au
	cA = as
	goto u
cf:
	xW = 0
	R = xR
	S = xW
	T = xW
	U = xS
	V = xT
	W = xU
	X = xV
	goto b
e0:
	vz = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[67])))
	X7 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[36])))
	X8 = m.Env.PyDict_SetItem(m, G, X6, X7)
	a = m.M
	if X8 < 0 {
		goto h
	}
	vA = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[68])))
	Ya = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[69])))
	Yb = m.Env.PyDict_SetItem(m, G, X9, Ya)
	a = m.M
	if Yb < 0 {
		goto h
	}
	vB = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[70])))
	Yd = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[71])))
	Ye = m.Env.PyDict_SetItem(m, G, Yc, Yd)
	a = m.M
	if Ye < 0 {
		goto h
	}
	vC = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[140])))
	Yg = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[120])))
	Yh = m.Env.PyDict_SetItem(m, G, Yf, Yg)
	a = m.M
	if Yh < 0 {
		goto h
	}
	vD = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[72])))
	Yj = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[73])))
	Yk = m.Env.PyDict_SetItem(m, G, Yi, Yj)
	a = m.M
	if Yk < 0 {
		goto h
	}
	vE = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[74])))
	Ym = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[75])))
	Yn = m.Env.PyDict_SetItem(m, G, Yl, Ym)
	a = m.M
	if Yn < 0 {
		goto h
	}
	vF = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[76])))
	Yp = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[77])))
	Yq = m.Env.PyDict_SetItem(m, G, Yo, Yp)
	a = m.M
	if Yq < 0 {
		goto h
	}
	vG = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[78])))
	Ys = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[73])))
	Yt = m.Env.PyDict_SetItem(m, G, Yr, Ys)
	a = m.M
	if Yt < 0 {
		goto h
	}
	vH = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[79])))
	Yv = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[73])))
	Yw = m.Env.PyDict_SetItem(m, G, Yu, Yv)
	a = m.M
	if Yw < 0 {
		goto h
	}
	vI = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[80])))
	Yy = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[73])))
	Yz = m.Env.PyDict_SetItem(m, G, Yx, Yy)
	a = m.M
	if Yz < 0 {
		goto h
	}
	vJ = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[81])))
	YB = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[82])))
	YC = m.Env.PyDict_SetItem(m, G, YA, YB)
	a = m.M
	if YC < 0 {
		goto h
	}
	vK = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[83])))
	YE = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[82])))
	YF = m.Env.PyDict_SetItem(m, G, YD, YE)
	a = m.M
	if YF < 0 {
		goto h
	}
	vL = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[84])))
	YH = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[82])))
	YI = m.Env.PyDict_SetItem(m, G, YG, YH)
	a = m.M
	if YI < 0 {
		goto h
	}
	vM = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[85])))
	YK = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[82])))
	YL = m.Env.PyDict_SetItem(m, G, YJ, YK)
	a = m.M
	if YL < 0 {
		goto h
	}
	vN = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[86])))
	YN = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[75])))
	YO = m.Env.PyDict_SetItem(m, G, YM, YN)
	a = m.M
	if YO < 0 {
		goto h
	}
	vO = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[87])))
	YQ = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[75])))
	YR = m.Env.PyDict_SetItem(m, G, YP, YQ)
	a = m.M
	if YR < 0 {
		goto h
	}
	vP = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[88])))
	YT = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[89])))
	YU = m.Env.PyDict_SetItem(m, G, YS, YT)
	a = m.M
	if YU < 0 {
		goto h
	}
	vQ = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[90])))
	YW = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[91])))
	YX = m.Env.PyDict_SetItem(m, G, YV, YW)
	a = m.M
	if YX < 0 {
		goto h
	}
	vR = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[92])))
	YZ = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[93])))
	Y0 = m.Env.PyDict_SetItem(m, G, YY, YZ)
	a = m.M
	if Y0 < 0 {
		goto h
	}
	vS = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[94])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[95])))
	Y3 = m.Env.PyDict_SetItem(m, G, Y1, Y2)
	a = m.M
	if Y3 < 0 {
		goto h
	}
	vT = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[96])))
	Y5 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[95])))
	Y6 = m.Env.PyDict_SetItem(m, G, Y4, Y5)
	a = m.M
	if Y6 < 0 {
		goto h
	}
	vU = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[97])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[98])))
	Y9 = m.Env.PyDict_SetItem(m, G, Y7, Y8)
	a = m.M
	if Y9 < 0 {
		goto h
	}
	vV = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[99])))
	Zb = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[95])))
	Zc = m.Env.PyDict_SetItem(m, G, Za, Zb)
	a = m.M
	if Zc < 0 {
		goto n
	}
	vW = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[100])))
	Ze = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[82])))
	Zf = m.Env.PyDict_SetItem(m, G, Zd, Ze)
	a = m.M
	if Zf < 0 {
		goto n
	}
	vX = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[101])))
	Zh = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[95])))
	Zi = m.Env.PyDict_SetItem(m, G, Zg, Zh)
	a = m.M
	if Zi < 0 {
		goto n
	}
	vY = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[102])))
	Zk = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[75])))
	Zl = m.Env.PyDict_SetItem(m, G, Zj, Zk)
	a = m.M
	if Zl < 0 {
		goto n
	}
	vZ = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[103])))
	Zn = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[75])))
	Zo = m.Env.PyDict_SetItem(m, G, Zm, Zn)
	a = m.M
	if Zo < 0 {
		goto n
	}
	v0 = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[104])))
	Zq = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[105])))
	Zr = m.Env.PyDict_SetItem(m, G, Zp, Zq)
	a = m.M
	if Zr < 0 {
		goto n
	}
	v1 = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[106])))
	Zt = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[107])))
	Zu = m.Env.PyDict_SetItem(m, G, Zs, Zt)
	a = m.M
	if Zu < 0 {
		goto n
	}
	v2 = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[108])))
	Zw = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[109])))
	Zx = m.Env.PyDict_SetItem(m, G, Zv, Zw)
	a = m.M
	if Zx < 0 {
		goto n
	}
	v3 = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[50])))
	Zz = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[110])))
	ZA = m.Env.PyDict_SetItem(m, G, Zy, Zz)
	a = m.M
	if ZA < 0 {
		goto n
	}
	v4 = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[111])))
	ZC = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[112])))
	ZD = m.Env.PyDict_SetItem(m, G, ZB, ZC)
	a = m.M
	if ZD < 0 {
		goto n
	}
	v5 = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[113])))
	ZF = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[114])))
	ZG = m.Env.PyDict_SetItem(m, G, ZE, ZF)
	a = m.M
	if ZG < 0 {
		goto n
	}
	d4 = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[147])))
	ZI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[59])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	ZK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[148])))
	P = Fn5968(m, d4+794912, ZH, ZI, ZJ, ZK)
	a = m.M
	if P == 0 {
		goto n
	}
	ZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ZM = m.Env.PyList_Append(m, aB, P)
	a = m.M
	aK = 0
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[117])))
	v6 = m.Env.PyObject_CallObject(m, ZO, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = v6
	if v6 == 0 {
		c = 616
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	ZP = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[52])))
	v7 = Fn5963(m, ZQ)
	a = m.M
	if v7 == 0 {
		c = 618
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(ZR)+8)) = v7
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[55])))
	v8 = Fn5963(m, ZT)
	a = m.M
	if v8 == 0 {
		c = 620
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	ZU = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(ZU)+12)) = v8
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[55])))
	v9 = Fn5963(m, ZW)
	a = m.M
	if v9 == 0 {
		c = 623
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(ZX)+16)) = v9
	ZY = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[55])))
	wa = Fn5963(m, ZZ)
	a = m.M
	if wa == 0 {
		c = 624
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(Z0)+20)) = wa
	Z1 = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[55])))
	wb = Fn5963(m, Z2)
	a = m.M
	if wb == 0 {
		c = 625
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	Z3 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(Z3)+24)) = wb
	Z4 = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[55])))
	wc = Fn5963(m, Z5)
	a = m.M
	if wc == 0 {
		c = 626
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(Z6)+28)) = wc
	Z7 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[55])))
	wd = Fn5963(m, Z8)
	a = m.M
	if wd == 0 {
		c = 627
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(Z9)+32)) = wd
	aaa = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[55])))
	we = Fn5963(m, aab)
	a = m.M
	if we == 0 {
		c = 628
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aac = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aac)+36)) = we
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[55])))
	wf = Fn5963(m, aae)
	a = m.M
	if wf == 0 {
		c = 642
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaf)+40)) = wf
	aag = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[55])))
	wg = Fn5963(m, aah)
	a = m.M
	if wg == 0 {
		c = 643
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aai = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aai)+44)) = wg
	aaj = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[55])))
	wh = Fn5963(m, aak)
	a = m.M
	if wh == 0 {
		c = 644
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aal = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aal)+48)) = wh
	aam = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[55])))
	wi = Fn5963(m, aan)
	a = m.M
	if wi == 0 {
		c = 645
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aao = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aao)+52)) = wi
	aap = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[55])))
	wj = Fn5963(m, aaq)
	a = m.M
	if wj == 0 {
		c = 646
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aar = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aar)+56)) = wj
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[55])))
	wk = Fn5963(m, aat)
	a = m.M
	if wk == 0 {
		c = 647
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aau = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aau)+60)) = wk
	aav = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[55])))
	wl = Fn5963(m, aaw)
	a = m.M
	if wl == 0 {
		c = 648
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aax = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aax)+64)) = wl
	aay = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[55])))
	wm = Fn5963(m, aaz)
	a = m.M
	if wm == 0 {
		c = 649
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaA = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaA)+68)) = wm
	aaB = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[55])))
	wn = Fn5963(m, aaC)
	a = m.M
	if wn == 0 {
		c = 650
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaD = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaD)+72)) = wn
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[55])))
	wo = Fn5963(m, aaF)
	a = m.M
	if wo == 0 {
		c = 651
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaG = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaG)+76)) = wo
	aaH = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[55])))
	wp = Fn5963(m, aaI)
	a = m.M
	if wp == 0 {
		c = 658
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaJ)+80)) = wp
	aaK = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[55])))
	wq = Fn5963(m, aaL)
	a = m.M
	if wq == 0 {
		c = 660
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaM)+84)) = wq
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[55])))
	wr = Fn5963(m, aaO)
	a = m.M
	if wr == 0 {
		c = 664
		b = G
		d = aB
		e = aK
		f = at
		g = ai
		h = P
		i = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = G
	aaP = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(aaP)+88)) = wr
	aaQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = aaQ + 3272
	d5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d5 + 1
	if d5 == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	if d5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	aaR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aaS = m.G9
	aaT = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[118])))
	if aaR != aaS {
		goto e3
	}
	aaU = m.Env.PyDict_SetItem(m, aq, ws, P)
	a = m.M
	wt = aaU
e4:
	wu = 0
	if wu <= wt {
		goto e5
	}
	R = 616
	S = aB
	T = wu
	U = at
	V = ai
	W = P
	X = aq
	goto b
e3:
	aaV = m.Env.PyObject_SetItem(m, aq, ws, P)
	a = m.M
	wt = aaV
	goto e4
e5:
	wv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < wv {
		goto ch
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ww
	if ww != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ch:
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[145])))
	bV = Fn5967(m, at, aaX, ai, aq)
	a = m.M
	if bV == 0 {
		a2 = dc
		a3 = aB
		a4 = at
		a5 = ai
		a6 = aq
		goto j
	}
	aaY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	Fn5970(m, aB, bV)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wx {
		goto ci
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wy
	if wy != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ci:
	wz = 0
	wA = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[1])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[145])))
	aa1 = m.Env.PyDict_SetItem(m, aaZ, aa0, bV)
	a = m.M
	if !(wz <= aa1) {
		R = dc
		S = wz
		T = 0
		U = at
		V = ai
		W = bV
		X = aq
		goto b
	}
	wB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < wB {
		goto cj
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = wC
	if wC != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cj:
	wD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < wD {
		goto ck
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = wE
	if wE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ck:
	wF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < wF {
		goto cl
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = wG
	if wG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cl:
	wH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wH {
		goto cm
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wI
	if wI != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cm:
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[145])))
	dd = Fn5963(m, aa3)
	a = m.M
	if dd == 0 {
		aa = 703
		ab = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = dd
	aU = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if aU == 0 {
		As = 0
		At = dd
		goto bi
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < wJ {
		goto cn
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = wK
	if wK != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cn:
	wL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wL {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = wL + 1
e6:
	as = Fn5964(m, aU)
	a = m.M
	if as == 0 {
		As = aU
		At = aU
		goto bi
	}
	wM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wM {
		goto co
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = wN
	if wN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
co:
	ay = Fn5965(m, as)
	a = m.M
	if ay == 0 {
		cr = 703
		cs = aU
		ct = 0
		cu = as
		goto v
	}
	e9 = 703
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[146])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[59])))
	au = Fn5966(m, ay, as, wP, wP, aa4)
	a = m.M
	if au == 0 {
		a2 = e9
		a3 = 0
		a4 = aU
		a5 = ay
		a6 = as
		goto j
	}
	if as == aU {
		goto e7
	}
	wQ = 0
	aa5 = m.G1
	aa6 = m.Env.PyDict_SetItemString(m, au, aa5+88144, aU)
	a = m.M
	if !(wQ <= aa6) {
		R = e9
		S = wQ
		T = 0
		U = aU
		V = ay
		W = au
		X = as
		goto b
	}
e7:
	wR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wR {
		goto cp
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = wS
	if wS != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cp:
	aC = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aC == 0 {
		ge = 0
		R = e9
		S = ge
		T = ge
		U = ge
		V = ay
		W = au
		X = as
		goto b
	}
	k = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if k == 0 {
		az = 0
		goto e
	}
	wT = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[67])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[36])))
	aa9 = m.Env.PyDict_SetItem(m, k, aa7, aa8)
	a = m.M
	if aa9 < 0 {
		az = k
		goto e
	}
	wU = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[68])))
	abb = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[69])))
	abc = m.Env.PyDict_SetItem(m, k, aba, abb)
	a = m.M
	if abc < 0 {
		az = k
		goto e
	}
	wV = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[70])))
	abe = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[71])))
	abf = m.Env.PyDict_SetItem(m, k, abd, abe)
	a = m.M
	if abf < 0 {
		az = k
		goto e
	}
	wW = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[140])))
	abh = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[120])))
	abi = m.Env.PyDict_SetItem(m, k, abg, abh)
	a = m.M
	if abi < 0 {
		az = k
		goto e
	}
	wX = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[72])))
	abk = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[73])))
	abl = m.Env.PyDict_SetItem(m, k, abj, abk)
	a = m.M
	if abl < 0 {
		az = k
		goto e
	}
	wY = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[74])))
	abn = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[75])))
	abo = m.Env.PyDict_SetItem(m, k, abm, abn)
	a = m.M
	if abo < 0 {
		az = k
		goto e
	}
	wZ = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[76])))
	abq = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[77])))
	abr = m.Env.PyDict_SetItem(m, k, abp, abq)
	a = m.M
	if abr < 0 {
		az = k
		goto e
	}
	w0 = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[78])))
	abt = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[73])))
	abu = m.Env.PyDict_SetItem(m, k, abs, abt)
	a = m.M
	if abu < 0 {
		az = k
		goto e
	}
	w1 = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[79])))
	abw = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[73])))
	abx = m.Env.PyDict_SetItem(m, k, abv, abw)
	a = m.M
	if abx < 0 {
		az = k
		goto e
	}
	w2 = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[80])))
	abz = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[73])))
	abA = m.Env.PyDict_SetItem(m, k, aby, abz)
	a = m.M
	if abA < 0 {
		az = k
		goto e
	}
	w3 = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[81])))
	abC = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[82])))
	abD = m.Env.PyDict_SetItem(m, k, abB, abC)
	a = m.M
	if abD < 0 {
		az = k
		goto e
	}
	w4 = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[83])))
	abF = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[82])))
	abG = m.Env.PyDict_SetItem(m, k, abE, abF)
	a = m.M
	if abG < 0 {
		az = k
		goto e
	}
	w5 = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[84])))
	abI = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[82])))
	abJ = m.Env.PyDict_SetItem(m, k, abH, abI)
	a = m.M
	if abJ < 0 {
		az = k
		goto e
	}
	w6 = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[85])))
	abL = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[82])))
	abM = m.Env.PyDict_SetItem(m, k, abK, abL)
	a = m.M
	if abM < 0 {
		az = k
		goto e
	}
	w7 = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[86])))
	abO = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[75])))
	abP = m.Env.PyDict_SetItem(m, k, abN, abO)
	a = m.M
	if abP < 0 {
		az = k
		goto e
	}
	w8 = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[87])))
	abR = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[75])))
	abS = m.Env.PyDict_SetItem(m, k, abQ, abR)
	a = m.M
	if abS < 0 {
		az = k
		goto e
	}
	w9 = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[88])))
	abU = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[89])))
	abV = m.Env.PyDict_SetItem(m, k, abT, abU)
	a = m.M
	if abV < 0 {
		az = k
		goto e
	}
	xa = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[90])))
	abX = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[91])))
	abY = m.Env.PyDict_SetItem(m, k, abW, abX)
	a = m.M
	if abY < 0 {
		az = k
		goto e
	}
	xb = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[92])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[93])))
	ab1 = m.Env.PyDict_SetItem(m, k, abZ, ab0)
	a = m.M
	if ab1 < 0 {
		az = k
		goto e
	}
	xc = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[94])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[95])))
	ab4 = m.Env.PyDict_SetItem(m, k, ab2, ab3)
	a = m.M
	if ab4 < 0 {
		az = k
		goto e
	}
	xd = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[96])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[95])))
	ab7 = m.Env.PyDict_SetItem(m, k, ab5, ab6)
	a = m.M
	if ab7 < 0 {
		az = k
		goto e
	}
	xe = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[97])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[98])))
	aca = m.Env.PyDict_SetItem(m, k, ab8, ab9)
	a = m.M
	if aca < 0 {
		az = k
		goto e
	}
	xf = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[99])))
	acc = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[95])))
	acd = m.Env.PyDict_SetItem(m, k, acb, acc)
	a = m.M
	if acd < 0 {
		az = k
		goto e
	}
	xg = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[100])))
	acf = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[82])))
	acg = m.Env.PyDict_SetItem(m, k, ace, acf)
	a = m.M
	if acg < 0 {
		az = k
		goto e
	}
	xh = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[101])))
	aci = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[95])))
	acj = m.Env.PyDict_SetItem(m, k, ach, aci)
	a = m.M
	if acj < 0 {
		az = k
		goto e
	}
	xi = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[102])))
	acl = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[75])))
	acm = m.Env.PyDict_SetItem(m, k, ack, acl)
	a = m.M
	if acm < 0 {
		az = k
		goto e
	}
	xj = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[103])))
	aco = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[75])))
	acp = m.Env.PyDict_SetItem(m, k, acn, aco)
	a = m.M
	if acp < 0 {
		az = k
		goto e
	}
	xk = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[104])))
	acr = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[105])))
	acs = m.Env.PyDict_SetItem(m, k, acq, acr)
	a = m.M
	if acs < 0 {
		az = k
		goto e
	}
	xl = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[106])))
	acu = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[107])))
	acv = m.Env.PyDict_SetItem(m, k, act, acu)
	a = m.M
	if acv < 0 {
		az = k
		goto e
	}
	xm = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[108])))
	acx = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[109])))
	acy = m.Env.PyDict_SetItem(m, k, acw, acx)
	a = m.M
	if acy < 0 {
		az = k
		goto e
	}
	xn = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[50])))
	acA = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[110])))
	acB = m.Env.PyDict_SetItem(m, k, acz, acA)
	a = m.M
	if acB < 0 {
		az = k
		goto e
	}
	xo = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[111])))
	acD = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[112])))
	acE = m.Env.PyDict_SetItem(m, k, acC, acD)
	a = m.M
	if acE < 0 {
		az = k
		goto e
	}
	xp = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[113])))
	acG = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[114])))
	acH = m.Env.PyDict_SetItem(m, k, acF, acG)
	a = m.M
	if acH < 0 {
		az = k
		goto e
	}
	d6 = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[149])))
	acJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[59])))
	acK = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	acL = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[150])))
	Q = Fn5968(m, d6+794928, acI, acJ, acK, acL)
	a = m.M
	if Q == 0 {
		az = k
		goto e
	}
	acM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	acN = m.Env.PyList_Append(m, aC, Q)
	a = m.M
	aL = 0
	acO = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[117])))
	xq = m.Env.PyObject_CallObject(m, acP, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = xq
	if xq == 0 {
		c = 704
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	acQ = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[52])))
	xr = Fn5963(m, acR)
	a = m.M
	if xr == 0 {
		c = 706
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	acS = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(acS)+8)) = xr
	acT = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[55])))
	xs = Fn5963(m, acU)
	a = m.M
	if xs == 0 {
		c = 708
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	acV = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(acV)+12)) = xs
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[55])))
	xt = Fn5963(m, acX)
	a = m.M
	if xt == 0 {
		c = 711
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	acY = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(acY)+16)) = xt
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[55])))
	xu = Fn5963(m, ac0)
	a = m.M
	if xu == 0 {
		c = 712
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ac1 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ac1)+20)) = xu
	ac2 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[55])))
	xv = Fn5963(m, ac3)
	a = m.M
	if xv == 0 {
		c = 713
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ac4 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ac4)+24)) = xv
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[55])))
	xw = Fn5963(m, ac6)
	a = m.M
	if xw == 0 {
		c = 714
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ac7 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ac7)+28)) = xw
	ac8 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[55])))
	xx = Fn5963(m, ac9)
	a = m.M
	if xx == 0 {
		c = 715
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ada = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ada)+32)) = xx
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[55])))
	xy = Fn5963(m, adc)
	a = m.M
	if xy == 0 {
		c = 716
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	add = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(add)+36)) = xy
	ade = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[55])))
	xz = Fn5963(m, adf)
	a = m.M
	if xz == 0 {
		c = 730
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adg = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adg)+40)) = xz
	adh = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[55])))
	xA = Fn5963(m, adi)
	a = m.M
	if xA == 0 {
		c = 731
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adj = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adj)+44)) = xA
	adk = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[55])))
	xB = Fn5963(m, adl)
	a = m.M
	if xB == 0 {
		c = 732
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adm = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adm)+48)) = xB
	adn = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[55])))
	xC = Fn5963(m, ado)
	a = m.M
	if xC == 0 {
		c = 733
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adp = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adp)+52)) = xC
	adq = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[55])))
	xD = Fn5963(m, adr)
	a = m.M
	if xD == 0 {
		c = 734
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ads = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ads)+56)) = xD
	adt = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[55])))
	xE = Fn5963(m, adu)
	a = m.M
	if xE == 0 {
		c = 735
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adv = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adv)+60)) = xE
	adw = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[55])))
	xF = Fn5963(m, adx)
	a = m.M
	if xF == 0 {
		c = 736
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	ady = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(ady)+64)) = xF
	adz = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[55])))
	xG = Fn5963(m, adA)
	a = m.M
	if xG == 0 {
		c = 737
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adB = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adB)+68)) = xG
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[55])))
	xH = Fn5963(m, adD)
	a = m.M
	if xH == 0 {
		c = 738
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adE = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adE)+72)) = xH
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[55])))
	xI = Fn5963(m, adG)
	a = m.M
	if xI == 0 {
		c = 739
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adH = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adH)+76)) = xI
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[55])))
	xJ = Fn5963(m, adJ)
	a = m.M
	if xJ == 0 {
		c = 746
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adK = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adK)+80)) = xJ
	adL = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[55])))
	xK = Fn5963(m, adM)
	a = m.M
	if xK == 0 {
		c = 748
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	adN = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adN)+84)) = xK
	adO = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[55])))
	xL = Fn5963(m, adP)
	a = m.M
	if xL == 0 {
		c = 752
		b = Q
		d = k
		e = aL
		f = aC
		g = ay
		h = au
		i = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = k
	adQ = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(adQ)+88)) = xL
	adR = m.G2
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = adR + 3273
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d7 + 1
	if d7 == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	adS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	adT = m.G9
	adU = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[118])))
	if adS != adT {
		goto e8
	}
	adV = m.Env.PyDict_SetItem(m, au, xM, Q)
	a = m.M
	xN = adV
e9:
	xO = 0
	if xO <= xN {
		goto fa
	}
	c = 704
	b = Q
	d = xO
	e = 0
	f = aC
	g = ay
	h = au
	i = as
	goto a
e8:
	adW = m.Env.PyObject_SetItem(m, au, xM, Q)
	a = m.M
	xN = adW
	goto e9
fa:
	xP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < xP {
		goto cq
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = xQ
	if xQ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cq:
	adX = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[146])))
	bW = Fn5967(m, ay, adY, as, au)
	a = m.M
	if bW != 0 {
		goto e1
	}
	xR = e9
	xS = aC
	xT = ay
	xU = au
	xV = as
	goto cf
e2:
	x1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < x1 {
		goto cr
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = x2
	if x2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cr:
	x3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < x3 {
		goto cs
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = x4
	if x4 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cs:
	x5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < x5 {
		goto ct
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = x6
	if x6 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ct:
	x7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < x7 {
		goto cu
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = x8
	if x8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cu:
	x9 = 1
	ya = 0
	gf = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[4])))
	yb = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[151])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[59])))
	ad = Fn5966(m, ya, ad3, yb, yb, ad4)
	a = m.M
	if ad == 0 {
		aa = 792
		ab = x9
		goto c
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		bq = 792
		br = ya
		bs = ad
		goto o
	}
	yc = 0
	yd = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[152])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[153])))
	ad7 = m.Env.PyDict_SetItem(m, bj, ad5, ad6)
	a = m.M
	if ad7 < yc {
		dp = yc
		goto w
	}
	ye = 0
	yf = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[154])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[112])))
	aea = m.Env.PyDict_SetItem(m, bj, ad8, ad9)
	a = m.M
	if aea < ye {
		dp = ye
		goto w
	}
	yg = 0
	yh = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[155])))
	aec = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[156])))
	aed = m.Env.PyDict_SetItem(m, bj, aeb, aec)
	a = m.M
	if aed < yg {
		dp = yg
		goto w
	}
	yi = 0
	yj = m.G1
	aee = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[157])))
	aef = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[75])))
	aeg = m.Env.PyDict_SetItem(m, bj, aee, aef)
	a = m.M
	if aeg < yi {
		dp = yi
		goto w
	}
	yk = 0
	yl = m.G1
	aeh = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[158])))
	aei = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[159])))
	aej = m.Env.PyDict_SetItem(m, bj, aeh, aei)
	a = m.M
	if aej < yk {
		dp = yk
		goto w
	}
	aek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ael = m.G9
	aem = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[66])))
	if aek != ael {
		goto fb
	}
	aen = m.Env.PyDict_SetItem(m, ad, ym, bj)
	a = m.M
	yn = aen
fc:
	yo = 0
	if yn < yo {
		dp = yo
		goto w
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < yp {
		goto cv
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = yq
	if yq != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cv:
	aep = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aeq = m.G9
	aer = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[152])))
	if aep != aeq {
		goto fd
	}
	aes = m.G5
	aet = m.Env.PyDict_SetItem(m, ad, yr, aes)
	a = m.M
	ys = aet
fe:
	yt = 0
	if yt <= ys {
		goto ff
	}
	bq = 793
	br = yt
	bs = ad
	goto o
fb:
	aeo = m.Env.PyObject_SetItem(m, ad, ym, bj)
	a = m.M
	yn = aeo
	goto fc
fd:
	aeu = m.G5
	aev = m.Env.PyObject_SetItem(m, ad, yr, aeu)
	a = m.M
	ys = aev
	goto fe
ff:
	aew = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aex = m.G9
	aey = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(aey)+uint32(_consts[154])))
	if aew != aex {
		goto fg
	}
	aez = m.G26
	aeA = m.Env.PyDict_SetItem(m, ad, yu, aez)
	a = m.M
	yv = aeA
fh:
	yw = 0
	if yw <= yv {
		goto fi
	}
	bq = 794
	br = yw
	bs = ad
	goto o
fg:
	aeB = m.G26
	aeC = m.Env.PyObject_SetItem(m, ad, yu, aeB)
	a = m.M
	yv = aeC
	goto fh
fi:
	aeD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aeE = m.G9
	aeF = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[155])))
	if aeD != aeE {
		goto fj
	}
	aeG = m.G5
	aeH = m.Env.PyDict_SetItem(m, ad, yx, aeG)
	a = m.M
	yy = aeH
fk:
	gg = 0
	if gg <= yy {
		goto fl
	}
	bq = 795
	br = gg
	bs = ad
	goto o
fj:
	aeI = m.G5
	aeJ = m.Env.PyObject_SetItem(m, ad, yx, aeI)
	a = m.M
	yy = aeJ
	goto fk
fl:
	yz = 796
	aeK = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[28])))
	de = Fn5963(m, aeL)
	a = m.M
	if de == 0 {
		bq = yz
		br = gg
		bs = ad
		goto o
	}
	aeM = m.G26
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = aeM
	aeN = m.G5
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = aeN
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gh
	aeO = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[160])))
	if ck == gh {
		goto fm
	}
	yA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < yA {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = yA + 1
fn:
	cl = m.Env.PyObject_Vectorcall(m, de, p+52, int32(-2147483648), ck)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < yB {
		goto cw
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = yC
	if yC != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cw:
	yD = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < yD {
		goto cx
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = yE
	if yE != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cx:
	if cl != 0 {
		goto fo
	}
	bq = yz
	br = 0
	bs = ad
	goto o
cy:
	a7 = 823
	a8 = aO
	a9 = Ap
	ba = bY
	bb = aP
	bc = aV
	goto i
fm:
	AT = 796
	AU = de
	AV = 0
	AW = gh
	AX = ad
	goto dw
fo:
	aeP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aeQ = m.G9
	aeR = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[157])))
	if aeP != aeQ {
		goto fp
	}
	aeS = m.Env.PyDict_SetItem(m, ad, yF, cl)
	a = m.M
	yG = aeS
fq:
	yH = 0
	if yH <= yG {
		goto fr
	}
	a2 = 796
	a3 = yH
	a4 = 0
	a5 = cl
	a6 = ad
	goto j
fp:
	aeT = m.Env.PyObject_SetItem(m, ad, yF, cl)
	a = m.M
	yG = aeT
	goto fq
fr:
	yI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < yI {
		goto cz
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yJ
	if yJ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cz:
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[28])))
	df = Fn5963(m, aeV)
	a = m.M
	if df == 0 {
		bq = 800
		br = 0
		bs = ad
		goto o
	}
	aeW = m.G26
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = aeW
	aeX = m.G14
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = aeX
	aeY = m.G5
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = aeY
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gi
	aeZ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[161])))
	if cm == gi {
		yP = df
		goto fs
	}
	yK = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yK {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = yK + 1
ft:
	cn = m.Env.PyObject_Vectorcall(m, df, p+48|4, int32(-2147483648), cm)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yL {
		goto cA
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yM
	if yM != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cA:
	yN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < yN {
		goto cB
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = yO
	if yO != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cB:
	if cn != 0 {
		goto fu
	}
	yP = 0
fs:
	dw = 800
	dx = gi
	dy = yP
	dz = 0
	dA = ad
	goto B
fu:
	ae0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae1 = m.G9
	ae2 = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[158])))
	if ae0 != ae1 {
		goto fv
	}
	ae3 = m.Env.PyDict_SetItem(m, ad, yQ, cn)
	a = m.M
	yR = ae3
fw:
	yS = 0
	if yS <= yR {
		goto fx
	}
	a2 = 800
	a3 = yS
	a4 = 0
	a5 = cn
	a6 = ad
	goto j
fv:
	ae4 = m.Env.PyObject_SetItem(m, ad, yQ, cn)
	a = m.M
	yR = ae4
	goto fw
fx:
	yT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yT {
		goto cC
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yU
	if yU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cC:
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		bq = 804
		br = 0
		bs = ad
		goto o
	}
	yV = 0
	yW = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[119])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[162])))
	ae7 = m.Env.PyDict_SetItem(m, bX, ae5, ae6)
	a = m.M
	if ae7 < yV {
		goto bj
	}
	d8 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[163])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[59])))
	afa = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	afb = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[164])))
	bC = Fn5968(m, d8+794944, ae8, ae9, afa, afb)
	a = m.M
	if bC == 0 {
		goto bj
	}
	afc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = bX
	d9 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d9 + 1
	if d9 == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d9
	if d9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
X:
	afd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	afe = m.G9
	aff = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[165])))
	if afd != afe {
		goto fy
	}
	afg = m.Env.PyDict_SetItem(m, ad, yX, bC)
	a = m.M
	yY = afg
fz:
	yZ = 0
	if yZ <= yY {
		goto fA
	}
	cr = 804
	cs = bC
	ct = yZ
	cu = ad
	goto v
fy:
	afh = m.Env.PyObject_SetItem(m, ad, yX, bC)
	a = m.M
	yY = afh
	goto fz
fA:
	y0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < y0 {
		goto cD
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = y1
	if y1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cD:
	y2 = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[4])))
	afj = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[151])))
	afk = m.G8
	bw = Fn5967(m, afk, afj, afi, ad)
	a = m.M
	if bw == 0 {
		bq = 792
		br = 0
		bs = ad
		goto o
	}
	afl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	gj = 791
	afm = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[27])))
	dg = Fn5963(m, afn)
	a = m.M
	if dg == 0 {
		cr = gj
		cs = bw
		ct = 0
		cu = ad
		goto v
	}
	afo = m.G26
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = afo
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gk
	afp = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[166])))
	if co == gk {
		y8 = dg
		goto fB
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < y3 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = y3 + 1
fC:
	ea = m.Env.PyObject_Vectorcall(m, dg, p+52, int32(-2147483648), co)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < y4 {
		goto cE
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = y5
	if y5 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cE:
	y6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < y6 {
		goto cF
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = y7
	if y7 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cF:
	if ea != 0 {
		goto fD
	}
	y8 = 0
fB:
	dB = gj
	dC = y8
	dD = 0
	dE = bw
	dF = gk
	dG = ad
	goto G
fD:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bw
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = y9
	dh = Fn5978(m, ea, p+52, -2147483647)
	a = m.M
	za = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < za {
		goto cG
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = zb
	if zb != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cG:
	if dh == 0 {
		zc = 0
		dB = gj
		dC = y9
		dD = zc
		dE = bw
		dF = zc
		dG = ad
		goto G
	}
	zd = 0
	ze = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[1])))
	afr = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[151])))
	afs = m.Env.PyDict_SetItem(m, afq, afr, dh)
	a = m.M
	if !(zd <= afs) {
		a2 = 792
		a3 = zd
		a4 = bw
		a5 = dh
		a6 = ad
		goto j
	}
	zf = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < zf {
		goto cH
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = zg
	if zg != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cH:
	zh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < zh {
		goto cI
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = zi
	if zi != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cI:
	zj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zj {
		goto cJ
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zk
	if zk != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cJ:
	aft = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[151])))
	di = Fn5963(m, afu)
	a = m.M
	if di == 0 {
		aa = 823
		ab = x9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = di
	a1 = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if a1 == 0 {
		bq = 823
		br = 0
		bs = di
		goto o
	}
	zl = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < zl {
		goto cK
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = zm
	if zm != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cK:
	zn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zn {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = zn + 1
fE:
	aP = Fn5964(m, a1)
	a = m.M
	if aP == 0 {
		cr = 823
		cs = a1
		ct = 0
		cu = a1
		goto v
	}
	zo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zo {
		goto cL
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zp
	if zp != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cL:
	aV = Fn5965(m, aP)
	a = m.M
	if aV != 0 {
		goto fF
	}
	zs = 0
fG:
	zt = 0
	R = 823
	S = 0
	T = zt
	U = a1
	V = aP
	W = zt
	X = zs
	goto b
fH:
	if aP == a1 {
		goto cM
	}
	zu = 0
	afw = m.G1
	afx = m.Env.PyDict_SetItemString(m, aO, afw+88144, a1)
	a = m.M
	if zu <= afx {
		goto cM
	}
	zv = 0
	c = 823
	b = aO
	d = zv
	e = zu
	f = a1
	g = aP
	h = zv
	i = aV
	goto a
fF:
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[167])))
	afv = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[59])))
	aO = Fn5966(m, aV, aP, zr, zr, afv)
	a = m.M
	if aO != 0 {
		goto fH
	}
	zs = aV
	goto fG
cM:
	zw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zw {
		goto cN
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zx
	if zx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cN:
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY == 0 {
		zy = 0
		cv = 823
		cw = aO
		cx = zy
		cy = aP
		cz = zy
		cA = aV
		goto u
	}
	zz = 0
	zA = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[168])))
	afz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[169])))
	afA = m.Env.PyDict_SetItem(m, bY, afy, afz)
	a = m.M
	if afA < zz {
		Ap = zz
		goto cy
	}
	afB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	afC = m.G9
	afD = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[66])))
	if afB != afC {
		goto fI
	}
	afE = m.Env.PyDict_SetItem(m, aO, zB, bY)
	a = m.M
	zC = afE
fJ:
	zD = 0
	if zC < zD {
		Ap = zD
		goto cy
	}
	zE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zE {
		goto cO
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = zF
	if zF != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cO:
	afG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	afH = m.G9
	afI = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[168])))
	if afG != afH {
		goto fK
	}
	afJ = m.G5
	afK = m.Env.PyDict_SetItem(m, aO, zG, afJ)
	a = m.M
	zH = afK
fL:
	fa = 0
	if fa <= zH {
		goto fM
	}
	cv = 824
	cw = aO
	cx = fa
	cy = aP
	cz = 0
	cA = aV
	goto u
fI:
	afF = m.Env.PyObject_SetItem(m, aO, zB, bY)
	a = m.M
	zC = afF
	goto fJ
fK:
	afL = m.G5
	afM = m.Env.PyObject_SetItem(m, aO, zG, afL)
	a = m.M
	zH = afM
	goto fL
fM:
	afN = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[167])))
	bp = Fn5967(m, aV, afO, aP, aO)
	a = m.M
	if bp == 0 {
		cv = 823
		cw = aO
		cx = fa
		cy = aP
		cz = 0
		cA = aV
		goto u
	}
	afP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	fb = 822
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[27])))
	dj = Fn5963(m, afR)
	a = m.M
	if dj == 0 {
		ec = fb
		ed = aO
		ee = fa
		ef = bp
		eg = aP
		eh = aV
		goto y
	}
	afS = m.G26
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = afS
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gl
	afT = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[166])))
	if cp == 0 {
		c = fb
		b = aO
		d = 0
		e = dj
		f = bp
		g = aP
		h = gl
		i = aV
		goto a
	}
	zI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < zI {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = zI + 1
fN:
	eb = m.Env.PyObject_Vectorcall(m, dj, p+52, int32(-2147483648), cp)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < zJ {
		goto cP
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = zK
	if zK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cP:
	zL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < zL {
		goto cQ
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = zM
	if zM != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cQ:
	if eb == 0 {
		zN = 0
		c = fb
		b = aO
		d = zN
		e = zN
		f = bp
		g = aP
		h = gl
		i = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bp
	zO = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = zO
	dk = Fn5978(m, eb, p+52, -2147483647)
	a = m.M
	zP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < zP {
		goto cR
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = zQ
	if zQ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cR:
	if dk == 0 {
		a7 = fb
		a8 = aO
		a9 = zO
		ba = bp
		bb = aP
		bc = aV
		goto i
	}
	zR = 0
	zS = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[1])))
	afV = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[167])))
	afW = m.Env.PyDict_SetItem(m, afU, afV, dk)
	a = m.M
	if !(zR <= afW) {
		c = 823
		b = aO
		d = zR
		e = 0
		f = bp
		g = aP
		h = dk
		i = aV
		goto a
	}
	zT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < zT {
		goto cS
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = zU
	if zU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cS:
	zV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < zV {
		goto cT
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = zW
	if zW != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cT:
	zX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < zX {
		goto cU
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = zY
	if zY != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cU:
	zZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zZ {
		goto cV
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = z0
	if z0 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cV:
	z1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < z1 {
		goto cW
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = z2
	if z2 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cW:
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[151])))
	bZ = Fn5963(m, afY)
	a = m.M
	if bZ == 0 {
		aa = 827
		ab = 1
		goto c
	}
	afZ = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[49])))
	cq = Fn5963(m, af0)
	a = m.M
	if cq != 0 {
		goto fO
	}
	z3 = 0
	z4 = z3
	z5 = z3
fP:
	z6 = 0
	R = 827
	S = 0
	T = z6
	U = z4
	V = bZ
	W = z6
	X = z5
	goto b
fQ:
	dm = Fn5979(m, cq, dl)
	a = m.M
	if dm != 0 {
		goto fR
	}
	z7 = 0
	cv = 827
	cw = dl
	cx = z7
	cy = bZ
	cz = z7
	cA = cq
	goto u
fO:
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[36])))
	dl = Fn5963(m, af2)
	a = m.M
	if dl != 0 {
		goto fQ
	}
	z4 = 0
	z5 = cq
	goto fP
fR:
	z8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < z8 {
		goto cX
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = z9
	if z9 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cX:
	Aa = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Aa {
		goto cY
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Ab
	if Ab != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cY:
	dn = Fn5980(m, bZ, dm)
	a = m.M
	if dn == 0 {
		Ac = 0
		a2 = 827
		a3 = Ac
		a4 = dm
		a5 = bZ
		a6 = Ac
		goto j
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Ad {
		goto cZ
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Ae
	if Ae != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cZ:
	Af = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Af {
		goto c0
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Ag
	if Ag != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
c0:
	Ah = 0
	Ai = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	af4 = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[170])))
	af5 = m.Env.PyDict_SetItem(m, af3, af4, dn)
	a = m.M
	if !(Ah <= af5) {
		bg = 827
		bh = dn
		bi = Ah
		goto l
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Aj {
		goto c1
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Ak
	if Ak != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
c1:
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		goto k
	}
	Al = 0
	Am = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[1])))
	af7 = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[171])))
	af8 = m.Env.PyDict_SetItem(m, af6, af7, do)
	a = m.M
	if !(Al <= af8) {
		bg = 1
		bh = do
		bi = Al
		goto l
	}
	An = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < An {
		goto q
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Ao
	if Ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto q
c6:
	agg = m.Env.PyErr_Occurred(m)
	a = m.M
	if agg != 0 {
		goto q
	}
	agh = m.G1
	agi = m.G3
	agj = *(*int32)(unsafe.Add(a, uint32(agi)))
	m.Env.PyErr_SetString(m, agj, agh+21533)
	a = m.M
	goto q
c8:
	Bn = 0
	goto c9
}
func Fn10572(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, rP, b, rQ, g0, rR, rS, rT, g1, g2, cM, ao, g3, g4, g5, g6 int32
	var g7, g8, dQ, rU, rV, rW, rX, dR, g9, dS, ha, rY, dT, rZ, cN, dU int32
	var r0, hb, dV, hc, hd, dW, he, hf, dX, D, bM, hg, hh, dY, r1, r2 int32
	var bo, cO, aT, r3, r4, hi, hj, r5, hk, hl, dZ, bN, r6, r7, d0, cP int32
	var d1, d2, cQ, cR, d3, d4, cS, d5, r8, r9, hm, hn, cT, sa, cU, ho int32
	var hp, sb, hq, hr, d6, cV, hs, sc, ht, hu, d7, hv, hw, hx, hy, hz int32
	var d8, hA, sd, se, sf, hB, sg, hC, cW, sh, si, hD, bO, hE, hF, hG int32
	var hH, sj, sk, hI, sl, sm, sn, so, hJ, d9, sp, sq, sr, ss, ea, st int32
	var su, hK, hL, sv, sw, hM, sx, hN, sy, hO, sz, cX, sA, eb, sB, bP int32
	var sC, sD, cY, ec, sE, hP, ed, aU, sF, sG, sH, ee, hQ, hR, ef, eg int32
	var hS, hT, hU, eh, sI, aV, sJ, sK, cZ, ei, sL, hV, ej, hW, sM, sN int32
	var sO, ek, hX, hY, el, hZ, h0, bp, bQ, sP, sQ, c0, h1, sR, sS, sT int32
	var em, h2, h3, c1, sU, sV, sW, sX, en, sY, sZ, s0, s1, c2, h4, s2 int32
	var s3, s4, s5, s6, s7, ap, s8, h5, s9, h6, ta, tb, aW, h7, h8, h9 int32
	var tc, td, ia, ib, ic, te, tf, tg, th, c3, id, ie, ti, tj, tk, tl int32
	var ig, ih, eo, tm, ii, tn, to, ij, tp, tq, tr, ts, ik, tt, tu, tv int32
	var tw, tx, ep, eq, er, es, et, bR, aX, il, im, eu, ty, in, tz, tA int32
	var io, tB, tC, tD, tE, tF, tG, tH, tI, tJ, ip, tK, tL, tM, tN, iq int32
	var tO, tP, ir, c4, c5, tQ, tR, tS, ev, bS, aY, tT, tU, aZ, is, tV int32
	var tW, tX, it, iu, ew, tY, tZ, t0, t1, ex, t2, t3, t4, t5, ey, iv int32
	var t6, bq, iw, t7, t8, t9, ix, iy, ua, ez, ub, uc, ud, ue, uf, eA int32
	var ug, w, uh, ui, c6, eB, eC, uj, iz, eD, iA, uk, ul, um, eE, iB int32
	var iC, iD, eF, iE, iF, br, un, uo, c7, iG, iH, iI, up, uq, ur, eG int32
	var iJ, iK, eH, a0, us, ut, uu, uv, uw, ux, eI, iL, iM, iN, uy, uz int32
	var uA, eJ, iO, iP, c8, bT, uB, uC, uD, uE, eK, iQ, uF, iR, iS, uG int32
	var uH, uI, uJ, eL, iT, iU, bU, iV, bs, uK, uL, bV, uM, iW, uN, iX int32
	var uO, uP, aq, eM, iY, iZ, eN, c9, uQ, i0, uR, uS, uT, i1, i2, bW int32
	var uU, uV, uW, uX, ar, bX, uY, eO, uZ, u0, u1, i3, u2, u3, i4, i5 int32
	var da, i6, i7, i8, bY, u4, u5, u6, u7, aa, bZ, u8, u9, eP, i9, eQ int32
	var va, vb, vc, ja, vd, ve, jb, jc, db, jd, je, x, jf, vf, vg, vh int32
	var vi, a1, dc, vj, jg, jh, vk, vl, vm, ji, jj, jk, eR, jl, jm, jn int32
	var jo, eS, jp, jq, L, vn, vo, jr, bt, vp, vq, N, vr, vs, as, vt int32
	var js, vu, jt, vv, vw, O, ju, jv, vx, vy, at, vz, jw, vA, jx, vB int32
	var vC, ab, jy, jz, jA, jB, jC, vD, vE, au, vF, jD, vG, jE, vH, vI int32
	var av, jF, jG, vJ, vK, aw, jH, vL, jI, vM, jJ, vN, vO, bu, jK, jL int32
	var dd, vP, vQ, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, eT, jW, jX int32
	var eU, de, jY, jZ, b0, j0, bv, vR, vS, b1, vT, j1, vU, j2, vV, vW int32
	var E, eV, j3, j4, eW, df, vX, j5, vY, vZ, v0, j6, j7, b2, v1, v2 int32
	var v3, v4, ax, eX, v5, eY, v6, v7, v8, j8, v9, wa, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, ki, b3, wb, wc, wd, we, ac, dg, wf, wg, eZ int32
	var kj, e0, wh, wi, wj, kk, wk, wl, kl, km, e1, kn, ko, ad, kp, wm int32
	var wn, wo, wp, a2, e2, e3, e4, kq, wq, kr, ks, wr, ws, wt, kt, ku int32
	var e5, kv, kw, kx, ky, e6, kz, kA, bw, wu, wv, kB, b4, ww, wx, a3 int32
	var wy, wz, ay, wA, kC, wB, kD, wC, wD, bx, kE, kF, kG, wE, wF, kH int32
	var kI, kJ, kK, e7, kL, kM, e8, dh, kN, kO, di, wG, wH, e9, P, kP int32
	var fa, kQ, kR, dj, kS, wI, kT, A, fb, fc, kU, kV, dk, fd, fe, ff int32
	var kW, wJ, wK, B, fg, kX, wL, wM, wN, dl, kY, kZ, dm, b5, wO, wP int32
	var az, wQ, k0, wR, k1, wS, wT, a4, k2, k3, k4, b6, wU, wV, wW, wX int32
	var by, wY, k5, wZ, k6, k7, k8, k9, fh, w0, w1, w2, la, w3, w4, lb int32
	var lc, fi, ld, le, b7, w5, w6, w7, fj, w8, lf, lg, w9, xa, xb, xc int32
	var fk, lh, li, lj, lk, fl, ll, lm, ln, lo, lp, xd, xe, bz, lq, F int32
	var lr, ls, lt, a5, lu, l, lv, lw, fm, t, fn, fo, lx, xf, xg, fp int32
	var fq, ly, xh, xi, xj, dn, lz, lA, do, b8, xk, xl, xm, xn, fr, lB int32
	var xo, fs, xp, xq, xr, lC, lD, xs, xt, lE, lF, ft, lG, lH, dp, b9 int32
	var xu, xv, xw, xx, fu, lI, xy, fv, xz, xA, xB, lJ, lK, xC, xD, lL int32
	var lM, fw, lN, lO, dq, ca, xE, xF, aA, xG, lP, xH, lQ, xI, xJ, a6 int32
	var lR, lS, lT, cb, xK, xL, xM, xN, bA, lU, xO, lV, xP, lW, lX, lY int32
	var lZ, fx, fy, xQ, xR, xS, l1, xT, xU, l2, l3, fz, l4, l5, fA, u int32
	var fB, cc, xV, xW, xX, xY, a7, xZ, x0, fC, l6, fD, x1, x2, l7, l8 int32
	var l9, x3, dr, fE, x4, x5, x6, ma, x7, x8, mb, mc, fF, md, me, ds int32
	var x9, ya, cd, dt, yb, mf, yc, mg, yd, ye, ae, fG, mh, mi, mj, yf int32
	var mk, yg, ml, yh, yi, fH, Q, R, S, T, U, mm, mn, fI, yj, yk int32
	var yl, mo, mp, ym, yn, mq, mr, fJ, ms, mt, du, yo, yp, yq, fK, mu int32
	var yr, mv, mw, ys, yt, yu, yv, mx, fL, my, mz, fM, mA, mB, mC, mD int32
	var mE, mF, yw, yx, mG, af, ag, yy, yz, mH, yA, yB, aB, yC, mI, yD int32
	var mJ, yE, yF, V, mK, mL, mM, yG, yH, aC, yI, mN, yJ, mO, yK, yL int32
	var aD, mP, mQ, yM, yN, aE, yO, mR, yP, mS, yQ, yR, a8, mT, mU, mV int32
	var yS, yT, dv, fN, mW, mX, mY, mZ, m0, m1, m2, m3, ce, fO, m4, m5 int32
	var m6, m7, m8, m9, yU, yV, bB, fP, c, na, nb, nc, a9, nd, ah, ne int32
	var nf, ng, G, fQ, fR, fS, nh, yW, yX, y, fT, ni, yY, yZ, y0, dw int32
	var nj, nk, dx, y1, y2, cf, cg, y3, nl, y4, nm, y5, y6, ba, fU, nn int32
	var no, fV, ch, y7, y8, y9, za, fW, zb, np, zc, zd, fX, nq, nr, ns int32
	var nt, fY, nu, nv, nw, nx, ny, ze, zf, zg, nz, zh, zi, nA, nB, fZ int32
	var nC, nD, dy, ci, zj, zk, zl, zm, f0, nE, zn, zo, zp, zq, nF, nG int32
	var zr, zs, nH, nI, f1, nJ, nK, cj, zt, zu, f2, zv, nL, nM, zw, zx int32
	var zy, zz, f3, nN, nO, nP, nQ, nR, nS, nT, nU, bC, nV, zA, zB, aF int32
	var zC, zD, nW, zE, zF, aG, zG, nX, zH, nY, zI, zJ, f4, nZ, f5, n0 int32
	var n1, zK, zL, aH, zM, n2, zN, n3, zO, zP, bD, n4, f6, n5, n6, n7 int32
	var zQ, zR, ck, f7, n8, n9, f8, oa, ob, oc, od, oe, of, bb, og, oh int32
	var zS, zT, aI, aJ, zU, oi, zV, oj, zW, zX, aK, ok, ol, zY, zZ, bE int32
	var z0, z1, bF, om, on, oo, op, oq, or, os, bc, ot, ai, ou, ov, f9 int32
	var aL, ga, gb, ow, z2, z3, bd, gc, ox, z4, z5, z6, dz, oy, oz, cl int32
	var z7, z8, gd, z9, oA, oB, Aa, Ab, Ac, Ad, ge, oC, oD, oE, oF, oG int32
	var oH, oI, oJ, dA, gf, Ae, Af, be, Ag, Ah, oK, Ai, Aj, cm, Ak, oL int32
	var Al, oM, Am, An, bf, gg, oN, oO, gh, Ao, Ap, cn, Aq, oP, Ar, oQ int32
	var As, At, bG, gi, oR, oS, gj, Au, co, gk, oT, oU, oV, oW, oX, oY int32
	var oZ, o0, bg, o1, o2, Av, Aw, aM, aj, Ax, o3, Ay, o4, Az, AA, aN int32
	var o5, o6, AB, AC, bH, AD, AE, bI, z, o7, o8, o9, pa, pb, pc, pd int32
	var ak, pe, pf, gl, H, gm, gn, pg, AF, AG, v, ph, AH, AI, pi, pj int32
	var pk, cp, AJ, AK, AL, AM, aO, AN, AO, AP, AQ, pl, AR, AS, pm, pn int32
	var po, pp, pq, pr, ps, pt, cq, AT, AU, AV, AW, aP, AX, AY, AZ, A0 int32
	var pu, A1, A2, pv, pw, px, py, pz, pA, pB, pC, cr, A3, A4, A5, A6 int32
	var aQ, A7, A8, A9, Ba, pD, Bb, Bc, pE, pF, pG, pH, pI, pJ, pK, gp int32
	var Bd, Be, bh, Bf, pL, pM, Bg, Bh, Bi, pN, pO, pP, pQ, pR, pS, pT int32
	var pU, cs, dB, Bj, Bk, bi, Bl, Bm, bJ, pV, Bn, Bo, ct, Bp, pW, Bq int32
	var pX, Br, Bs, bK, gq, pY, pZ, gr, cu, p0, p1, p2, p3, p4, p5, gs int32
	var p6, p7, bL, p8, p9, Bt, Bu, Bv, qa, qb, qc, qd, gt, qe, gu, qf int32
	var dC, dD, gv, gw, gx, qg, cv, cw, dE, dF, dG, qh, qi, qj, qk, ql int32
	var qm, qn, qo, qp, al, am, an, gy, qq, gz, gA, gB, gC, qr, qs, qt int32
	var qu, qv, qw, qx, qy, qz, qA, gD, gE, gF, gG, gH, gI, qB, qC, qD int32
	var qE, qF, qG, qH, qI, qJ, qK, qL, qM, cx, cy, cz, cA, cB, gJ, gK int32
	var qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, bj, bk int32
	var bl, bm, bn, cC, cD, cE, cF, cG, cH, rh, gL, gM, Bw, Bx, By, gN int32
	var I, J, K, gO, cI, cJ, cK, gP, W, X, Y, gQ, n, o, p, q int32
	var r, s, ri, Z, rj, rk, rl, rm, rn, dH, Bz, BA, BB, gR, ro, rp int32
	var rq, dI, dJ, dK, cL, aR, aS, dL, gS, gT, gU, gV, gW, gX, rr, d int32
	var j, e, f, g, h, k, i, dM, rs, rt, dN, ru, rv, dO, rw, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, BC, rK, BD, BE int32
	var gY, rL, dP, BF, rM, rN, BG, BH, BI, BJ, BK, BL, rO, gZ int32
	var BM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rY, uF, uY, u8, vj, v5, wf, wq, wY, w8, xo, xy, xO, xZ, yr, zb
	_, _, _, _, _, _, _ = zn, zv, z9, AN, AX, A7, Bf
	C = 0
	rP = m.G0
	b = rP - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	rQ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[172])))
	if g0 == C {
		goto cE
	}
	if g0 == l0 {
		gZ = C
		goto J
	}
	rR = m.G1
	rS = m.G6
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	m.Env.PyErr_SetString(m, rT, rR+105251)
	a = m.M
	gZ = -1
J:
	m.G0 = b + 304
	return gZ
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g1 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g1 + 1
cF:
	g2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[172]))) = l0
	cM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[173]))) = cM
	ao = 1
	if cM == 0 {
		cL = ao
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < g3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = g3 + 1
cG:
	g4 = m.G1
	g5 = m.Env.PyImport_AddModuleRef(m, g4+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[174]))) = g5
	if g5 == 0 {
		cL = ao
		goto k
	}
	g6 = m.G1
	g7 = m.Env.PyImport_AddModuleRef(m, g6+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[175]))) = g7
	if g7 == 0 {
		cL = ao
		goto k
	}
	g8 = 0
	dQ = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[172])))
	rV = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[174])))
	rW = m.Env.PyObject_SetAttrString(m, rU, dQ+87812, rV)
	a = m.M
	if rW < g8 {
		aR = g8
		aS = ao
		goto h
	}
	rX = m.G7
	dR = *(*int32)(unsafe.Add(a, uint32(rX)))
	if dR&-65536 == 51314688 {
		goto K
	}
	g9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dR) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dR)>>(uint(g9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dS + 79516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dS + 57452
	ha = b + 96
	rY = m.Env.PyOS_snprintf(m, ha, int32(200), dS+78831, b+g9)
	a = m.M
	dT = 0
	rZ = m.Env.PyErr_WarnEx(m, dT, ha, int32(1))
	a = m.M
	if dT <= rZ {
		goto K
	}
	cN = 0
	gS = dT
	gT = 1
	gU = cN
	gV = cN
	gW = cN
	gX = cN
L:
	rr = 0
	d = gS
	j = gT
	e = gU
	f = gV
	g = gW
	h = gX
	k = rr
	i = rr
a:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dM == 0 {
		goto s
	}
	rs = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rs {
		goto s
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rt
	if rt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
s:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dN == 0 {
		goto t
	}
	ru = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ru {
		goto t
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = rv
	if rv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
t:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dO == 0 {
		goto u
	}
	rw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < rw {
		goto u
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = rx
	if rx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	ry = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ry {
		goto v
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = rz
	if rz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	rA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rA {
		goto w
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rB
	if rB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	rC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rC {
		goto x
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rD
	if rD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	rE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < rE {
		goto y
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = rF
	if rF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	rG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rG {
		goto z
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rH
	if rH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	rI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rI {
		goto A
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = rJ
	if rJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	BC = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[172])))
	if rK == 0 {
		goto cH
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[173])))
	if k^1|base.B2i32(BE == 0) != 0 {
		dP = rK
		goto cI
	}
	gY = m.G1
	Fn10582(m, gY+79511, j, gY+3015)
	a = m.M
	rL = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[172])))
	if rL == 0 {
		goto i
	}
	dP = rL
cI:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[172]))) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < rM {
		goto i
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = rN
	if rN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
i:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[172])))
	if BL != 0 {
		goto cJ
	}
	rO = -1
cK:
	gZ = rO
	goto J
h:
	dL = 0
	gS = aR
	gT = aS
	gU = dL
	gV = dL
	gW = dL
	gX = dL
	goto L
k:
	aR = 0
	aS = cL
	goto h
K:
	dU = 0
	r0 = m.G1
	hb = m.Env.PyTuple_New(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[176]))) = hb
	if hb == dU {
		aR = dU
		aS = ao
		goto h
	}
	dV = 0
	hc = m.G1
	hd = m.Env.PyBytes_FromStringAndSize(m, hc+106664, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[177]))) = hd
	if hd == dV {
		aR = dV
		aS = ao
		goto h
	}
	dW = 0
	he = m.G1
	hf = m.Env.PyUnicode_FromStringAndSize(m, he+106664, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[178]))) = hf
	if hf == dW {
		aR = dW
		aS = ao
		goto h
	}
	dX = 0
	D = m.Env.PyBytes_FromStringAndSize(m, dX, int32(3138))
	a = m.M
	if D == dX {
		aR = dX
		aS = ao
		goto h
	}
	bM = D + 16
	hg = 0
	hh = hg
	dY = hg
cL:
	r1 = m.G1
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(r1+594688+dY))))
	bo = hh
	cO = r2 | 65280
	aT = dY + 1
cM:
	if cO&1 == 0 {
		goto cN
	}
	r3 = m.G1
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3+594688+aT))))
	*(*uint8)(unsafe.Add(a, uint32(bM+bo))) = uint8(r4)
	hi = 1
	cQ = bo + hi
	cR = aT + hi
cO:
	if 3138 <= uint32(cQ) {
		goto cP
	}
	if cO&512 == 0 {
		hh = cQ
		dY = cR
		goto cL
	}
	bo = cQ
	cO = int32(uint32(cO) >> 1)
	aT = cR
	goto cM
cP:
	if cR != 1821 {
		goto cQ
	}
	d3 = 0
	d4 = d3
	cS = d3
	d5 = d3
cR:
	r8 = m.G1
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(r8+594192+cS))))
	hm = r9 & 511
	hn = 0
	cT = m.Env.PyUnicode_DecodeUTF8(m, bM+d4, hm, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	if cT == hn {
		cU = cT
		goto M
	}
	if uint32(d5) < 14 {
		cU = cT
		goto M
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cU = sa
M:
	if cU != 0 {
		goto cS
	}
	ho = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ho {
		goto N
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hp
	if hp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	aR = 0
	aS = 1
	goto h
cN:
	hj = aT + 2
	r5 = m.G1
	hk = r5 + 594688 + aT
	hl = int32(*(*int8)(unsafe.Add(a, uint32(hk))))
	dZ = hl & 255
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(hk+1))))
	if hl <= -1 {
		goto cT
	}
	d0 = hj
	cP = bN
	d1 = dZ
O:
	d2 = cP + 3
	if d2 == 0 {
		goto cU
	}
	base.MemoryCopy(m, bM+bo, bM+(bo-(d1+cP))+-3, d2)
cU:
	cQ = d2 + bo
	cR = d0
	goto cO
cT:
	if !(base.I32_extend8_s(bN) < 0) {
		d0 = hj
		cP = bN & 31
		d1 = bN<<2&384 + dZ
		goto O
	}
	r6 = m.G1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(r6+594688+aT+2))))
	d0 = aT + 3
	cP = r7
	d1 = bN<<7&16256 + dZ
	goto O
o:
	dK = 0
	gS = dK
	gT = dI
	gU = dK
	gV = dK
	gW = dJ
	gX = dK
	goto L
P:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aR = 0
	aS = rq
	goto h
cQ:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+77335)
	a = m.M
	gR = 1
	ro = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ro {
		dI = gR
		dJ = 0
		goto o
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rp
	if rp != 0 {
		dI = gR
		dJ = 0
		goto o
	}
	rq = gR
	goto P
cV:
	d6 = hq
	cV = -44
cW:
	hs = m.G1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(hs+594640+cV+44))))
	ht = sc & 127
	hu = m.Env.PyBytes_FromStringAndSize(m, bM+d6, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hs+1013652+cV+652))) = hu
	if hu != 0 {
		goto cX
	}
	d7 = 1
	hv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hv {
		dI = d7
		dJ = 0
		goto o
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hw
	if hw != 0 {
		dI = d7
		dJ = 0
		goto o
	}
	rq = d7
	goto P
cS:
	sb = m.G1
	*(*int32)(unsafe.Add(a, uint32(sb+1013652+cS+160))) = cU
	hq = d4 + hm
	hr = d5 + 1
	if hr != 112 {
		d4 = hq
		cS = cS + 4
		d5 = hr
		goto cR
	}
	goto cV
cY:
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto Q
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	d8 = 160
cZ:
	hA = 1
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd+1013652+d8)))
	sf = m.Env.PyObject_Hash(m, se)
	a = m.M
	if sf == -1 {
		cL = hA
		goto k
	}
	hB = d8 + 4
	if hB != 652 {
		d8 = hB
		goto cZ
	}
	sg = m.G1
	hC = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[179]))) = hC
	if hC == 0 {
		cL = hA
		goto k
	}
	cW = 0
	sh = m.Env.PyErr_Occurred(m)
	a = m.M
	if sh != 0 {
		Z = cW
		goto d
	}
	si = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = si
	hD = 1
	bO = m.Env.PyTuple_Pack(m, hD, b)
	a = m.M
	if bO == 0 {
		goto c0
	}
	hE = m.G1
	hF = Fn10573(m, 0, hE+872816, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[180]))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hG {
		hI = hF
		goto c1
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hH
	if hH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
c2:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[180])))
	hI = sk
c1:
	if hI != 0 {
		goto c3
	}
c0:
	sl = m.Env.PyErr_Occurred(m)
	a = m.M
	if sl != 0 {
		rj = cW
		rk = hD
		goto R
	}
c3:
	sm = m.Env.PyErr_Occurred(m)
	a = m.M
	if sm != 0 {
		Z = cW
		goto d
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[181])))
	if so == 0 {
		goto S
	}
	hJ = 0
	d9 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[172])))
	sq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[182])))
	sr = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[183])))
	ss = m.Env.PyObject_SetAttr(m, sp, sq, sr)
	a = m.M
	if hJ <= ss {
		goto S
	}
	rl = 0
	rm = 1
	rn = hJ
c4:
	dH = 0
	d = rl
	j = rm
	e = rn
	f = dH
	g = dH
	h = dH
	k = 1
	i = dH
	goto a
cX:
	hx = cV + 4
	if hx != 0 {
		d6 = d6 + ht
		cV = hx
		goto cW
	}
	goto cY
R:
	rl = rj
	rm = rk
	rn = 0
	goto c4
d:
	rj = Z
	rk = 1
	goto R
S:
	ea = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ea == 0 {
		Z = cW
		goto d
	}
	st = m.G1
	su = m.Env.PyDict_GetItemString(m, ea, st+79516)
	a = m.M
	if su != 0 {
		goto c5
	}
	hK = 0
	hL = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[172])))
	sw = m.Env.PyDict_SetItemString(m, ea, hL+79516, sv)
	a = m.M
	if sw < hK {
		Z = hK
		goto d
	}
c5:
	hM = 0
	sx = Fn10574(m)
	a = m.M
	if sx < hM {
		Z = hM
		goto d
	}
	hN = 0
	sy = Fn10575(m)
	a = m.M
	if sy < hN {
		Z = hN
		goto d
	}
	hO = 0
	sz = Fn10576(m)
	a = m.M
	if sz < hO {
		Z = hO
		goto d
	}
	cX = 0
	sA = Fn10577(m)
	a = m.M
	if sA < cX {
		Z = cX
		goto d
	}
	eb = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sB
	bP = 1
	sC = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[185])))
	sD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[186])))
	cY = Fn10578(m, sC, b+96, bP, sD, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	ec = 2
	if cY == 0 {
		W = cX
		X = ec
		Y = bP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	sE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[184])))
	ed = Fn10579(m, cY, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ed
	if ed == 0 {
		cI = cX
		cJ = ec
		cK = bP
		goto l
	}
	aU = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[173])))
	sH = m.Env.PyDict_SetItem(m, sG, hP, ed)
	a = m.M
	if sH < aU {
		d = aU
		j = ec
		e = aU
		f = aU
		g = aU
		h = aU
		k = bP
		i = aU
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hQ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hQ {
		goto T
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = hR
	if hR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
T:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hS {
		goto U
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = hT
	if hT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
U:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hU
	eh = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sI
	aV = 1
	sJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[185])))
	sK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[186])))
	cZ = Fn10578(m, sJ, b+96, aV, sK, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	ei = 3
	if cZ == hU {
		W = ef
		X = ei
		Y = aV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	sL = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[187])))
	ej = Fn10579(m, cZ, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ej
	if ej == 0 {
		cI = ef
		cJ = ei
		cK = aV
		goto l
	}
	hW = 0
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[173])))
	sO = m.Env.PyDict_SetItem(m, sN, hV, ej)
	a = m.M
	if sO < hW {
		I = ei
		J = hW
		K = aV
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hX = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hX {
		goto V
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = hY
	if hY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hZ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hZ {
		goto W
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = h0
	if h0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
W:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10580(m, bQ, b+92, b+80, b+76)
	a = m.M
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[188])))
	c0 = Fn10578(m, sQ, bp, bp, bp, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c0
	if c0 == bp {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	h1 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[173])))
	sS = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[188])))
	sT = m.Env.PyDict_SetItem(m, sR, sS, c0)
	a = m.M
	if sT < 0 {
		goto X
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h2 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < h2 {
		goto Y
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = h3
	if h3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
Y:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	sU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10571(m, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c1
	sV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10571(m, sV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	sW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10571(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c1
c6:
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10580(m, bS, b+76, b+80, b+92)
	a = m.M
	aY = 0
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[189])))
	aZ = Fn10578(m, tU, aY, aY, aY, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	if aZ == aY {
		goto Z
	}
	is = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[173])))
	tW = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[189])))
	tX = m.Env.PyDict_SetItem(m, tV, tW, aZ)
	a = m.M
	if tX < 0 {
		goto Z
	}
	it = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < it {
		goto aa
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iu
	if iu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	tY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10571(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn10571(m, tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ew
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10571(m, t0)
	a = m.M
c7:
	eA = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ug
	w = 1
	uh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[191])))
	ui = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[192])))
	c6 = Fn10578(m, uh, b+96, w, ui, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	eB = 14
	eC = 0
	if c6 == eC {
		W = eC
		X = eB
		Y = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	uj = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[190])))
	eD = Fn10579(m, c6, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	if eD == 0 {
		cI = eC
		cJ = eB
		cK = w
		goto l
	}
	iA = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[173])))
	um = m.Env.PyDict_SetItem(m, ul, iz, eD)
	a = m.M
	if um < iA {
		I = eB
		J = iA
		K = w
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iB = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < iB {
		goto ab
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = iC
	if iC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ab:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iD
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iE = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iE {
		goto ac
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = iF
	if iF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ac:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[193])))
	c7 = Fn10578(m, uo, br, br, br, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	iG = 15
	if c7 == br {
		I = iG
		J = iD
		K = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	iH = 0
	iI = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[173])))
	uq = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[193])))
	ur = m.Env.PyDict_SetItem(m, up, uq, c7)
	a = m.M
	if ur < iH {
		I = iG
		J = iH
		K = w
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iJ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iJ {
		goto ad
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = iK
	if iK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ad:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	a0 = m.G1
	BM = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = BM
	us = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = us
	ut = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ux
	eI = Fn10589(m, b+96, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	iL = 18
	if eI == eH {
		I = iL
		J = eH
		K = w
		goto c
	}
	iM = 0
	iN = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[173])))
	uz = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[200])))
	uA = m.Env.PyDict_SetItem(m, uy, uz, eI)
	a = m.M
	if uA < iM {
		I = iL
		J = iM
		K = w
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iO {
		goto ae
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iP
	if iP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ae:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c8
	bT = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[201])))
	uC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[202])))
	uD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[173])))
	uE = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	eK = Fn10590(m, bT+872576, c8, uB, uC, uD, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eK
	iQ = 25
	if eK == c8 {
		I = iQ
		J = c8
		K = w
		goto c
	}
	uF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	iR = 0
	iS = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[173])))
	uH = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[201])))
	uI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uJ = m.Env.PyDict_SetItem(m, uG, uH, uI)
	a = m.M
	if uJ < iR {
		I = iQ
		J = iR
		K = w
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iT = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iT {
		goto af
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = iU
	if iU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
af:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	iV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iV
	bs = 36
	if iV == bU {
		W = bU
		X = bs
		Y = w
		goto e
	}
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[193])))
	bV = Fn10584(m, uL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	if bV == 0 {
		W = bU
		X = bs
		Y = w
		goto e
	}
	uM = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[204])))
	uN = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(uN)+72))
	if iX == 0 {
		goto c8
	}
	uO = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, bV, iW)
	a = m.M
	aq = uO
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq == 0 {
		cI = bU
		cJ = bs
		cK = w
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iY = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iY {
		goto ag
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = iZ
	if iZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ag:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eN
	c9 = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[176])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[205])))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[202])))
	uT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[206])))
	i1 = Fn10591(m, aq, uQ, i0, i0, uR, uS, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i1
	if i1 == eN {
		I = bs
		J = eN
		K = w
		goto c
	}
	i2 = 0
	bW = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[207])))
	uV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[202])))
	uW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[173])))
	uX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[208])))
	ar = Fn10590(m, bW+872592, i2, uU, uV, uW, uX)
	a = m.M
	if ar != 0 {
		goto da
	}
	bX = 0
	d = bX
	j = 43
	e = bX
	f = bX
	g = i2
	h = bX
	k = w
	i = bX
	goto a
b:
	ri = 0
	d = n
	j = o
	e = p
	f = q
	g = r
	h = ri
	k = s
	i = ri
	goto a
e:
	gQ = 0
	n = W
	o = X
	p = gQ
	q = gQ
	r = gQ
	s = Y
	goto b
l:
	gP = 0
	n = cI
	o = cJ
	p = gP
	q = gP
	r = gP
	s = cK
	goto b
c:
	gO = 0
	n = gO
	o = I
	p = gO
	q = gO
	r = J
	s = K
	goto b
X:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10571(m, sX)
	a = m.M
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = en
	sY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10571(m, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	sZ = m.G3
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = Fn10581(m, bQ, s0)
	a = m.M
	if s1 != 0 {
		goto db
	}
	c5 = 5
B:
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10587(m, bQ, tQ, tR, tS)
	a = m.M
	ev = 0
	n = en
	o = c5
	p = ev
	q = ev
	r = ev
	s = aV
	goto b
db:
	c2 = m.G1
	Fn10582(m, c2+79516, 5, c2+3015)
	a = m.M
	Fn10583(m, bQ, b+88, b+84, b+68)
	a = m.M
	h4 = 6
	s2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[173])))
	s3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[209])))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s5 = m.Env.PyDict_SetItem(m, s2, s3, s4)
	a = m.M
	if s5 < 0 {
		c5 = h4
		goto B
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[209])))
	ap = Fn10584(m, s7)
	a = m.M
	if ap != 0 {
		goto dc
	}
	ep = 7
	eq = 0
ah:
	er = ep
	es = 0
	et = eq
ai:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn10571(m, es)
	a = m.M
	Fn10571(m, et)
	a = m.M
	Fn10588(m, bR, b+56, b+52, b+48)
	a = m.M
	Fn10583(m, bR, b+72, b+64, b+60)
	a = m.M
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[209])))
	eu = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[172])))
	ty = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	in = *(*int32)(unsafe.Add(a, uint32(ty)+76))
	if in == aX {
		goto dd
	}
	tz = m.T0[in].(func(*base.Module, int32, int32, int32) int32)(m, eu, im, 0)
	a = m.M
	io = tz
de:
	if -1 < io {
		goto df
	}
	tB = m.G4
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_ExceptionMatches(m, tC)
	a = m.M
	if tD == 0 {
		goto dg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10587(m, bR, tE, tF, tG)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10586(m, bR, tH, tI, tJ)
	a = m.M
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ip
	ir = er
dh:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	c5 = ir
	goto B
dc:
	s8 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[210])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if h6 == 0 {
		goto di
	}
	ta = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ap, h5)
	a = m.M
	aW = ta
dj:
	if aW != 0 {
		goto dk
	}
	er = 7
	es = ap
	et = 0
	goto ai
di:
	tb = m.Env.PyObject_GetAttr(m, ap, h5)
	a = m.M
	aW = tb
	goto dj
dk:
	h7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h7 {
		goto aj
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h8
	if h8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aj:
	h9 = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[188])))
	ia = Fn10585(m, aW, td)
	a = m.M
	if !(h9 <= ia) {
		er = 7
		es = h9
		et = aW
		goto ai
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ib {
		goto ak
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ic
	if ic != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	if ia != 0 {
		te = m.Env.PyThreadState_Get(m)
		a = m.M
		tf = *(*int32)(unsafe.Add(a, uint32(b)+88))
		tg = *(*int32)(unsafe.Add(a, uint32(b)+84))
		th = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Fn10586(m, te, tf, tg, th)
		a = m.M
		c3 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
		ep = 8
		eq = c3
		goto ah
	}
	id = 0
	ie = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[173])))
	tj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[188])))
	tk = m.G5
	tl = m.Env.PyDict_SetItem(m, ti, tj, tk)
	a = m.M
	if !(id <= tl) {
		ep = 9
		eq = id
		goto ah
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[209])))
	eo = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[172])))
	tm = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tm)+76))
	if ii == 0 {
		goto dl
	}
	tn = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, eo, ih, 0)
	a = m.M
	ij = tn
dm:
	if -1 < ij {
		goto dn
	}
	tp = m.G4
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_ExceptionMatches(m, tq)
	a = m.M
	if tr == 0 {
		c5 = h4
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10571(m, ts)
	a = m.M
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ik
	tt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10571(m, tt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ik
	tu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10571(m, tu)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10587(m, bQ, tv, tw, tx)
	a = m.M
	goto c6
dl:
	to = m.Env.PyObject_SetAttr(m, eo, ih, int32(0))
	a = m.M
	ij = to
	goto dm
dd:
	tA = m.Env.PyObject_SetAttr(m, eu, im, int32(0))
	a = m.M
	io = tA
	goto de
dg:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10587(m, bR, tK, tL, tM)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10571(m, tN)
	a = m.M
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iq
	tO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10571(m, tO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iq
	tP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10571(m, tP)
	a = m.M
	ir = 6
	goto dh
C:
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	By = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10587(m, bS, Bw, Bx, By)
	a = m.M
	gN = 0
	n = gL
	o = gM
	p = gN
	q = gN
	r = gN
	s = aV
	goto b
Z:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10571(m, t1)
	a = m.M
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10571(m, t2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	Fn10571(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	t3 = m.G3
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = Fn10581(m, bS, t4)
	a = m.M
	if t5 == 0 {
		gL = aY
		gM = 11
		goto C
	}
	ey = m.G1
	Fn10582(m, ey+79516, 11, ey+3015)
	a = m.M
	Fn10583(m, bS, b+68, b+84, b+88)
	a = m.M
	iv = 13
	t6 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[184])))
	bq = Fn10584(m, t6)
	a = m.M
	if bq == 0 {
		gL = aY
		gM = iv
		goto C
	}
	iw = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[173])))
	t8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[189])))
	t9 = m.Env.PyDict_SetItem(m, t7, t8, bq)
	a = m.M
	if !(0 <= t9) {
		gL = bq
		gM = iv
		goto C
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ix {
		goto al
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iy
	if iy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
al:
	ua = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10571(m, ua)
	a = m.M
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez
	ub = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10571(m, ub)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ez
	uc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10571(m, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ez
	ud = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ue = *(*int32)(unsafe.Add(a, uint32(b)+80))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10587(m, bS, ud, ue, uf)
	a = m.M
	goto c7
c8:
	uP = m.Env.PyObject_GetAttr(m, bV, iW)
	a = m.M
	aq = uP
	goto c9
da:
	uY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	uZ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	u0 = m.G9
	u1 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[211])))
	if uZ != u0 {
		goto do
	}
	u2 = m.Env.PyDict_SetItem(m, eO, i3, ar)
	a = m.M
	i4 = u2
dp:
	i5 = 0
	if i5 <= i4 {
		goto dq
	}
	da = 0
	d = ar
	j = 43
	e = i5
	f = da
	g = da
	h = da
	k = w
	i = da
	goto a
do:
	u3 = m.Env.PyObject_SetItem(m, eO, i3, ar)
	a = m.M
	i4 = u3
	goto dp
dq:
	i6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i6 {
		goto am
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i7
	if i7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
am:
	i8 = 0
	bY = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[212])))
	u5 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[202])))
	u6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[173])))
	u7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[213])))
	aa = Fn10590(m, bY+872608, i8, u4, u5, u6, u7)
	a = m.M
	if aa == 0 {
		bZ = 0
		d = bZ
		j = 48
		e = bZ
		f = bZ
		g = i8
		h = bZ
		k = w
		i = bZ
		goto a
	}
	u8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	u9 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = eP
	i9 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i9 + 1
dr:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	va = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	vb = m.G9
	vc = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[215])))
	if va != vb {
		goto ds
	}
	vd = m.Env.PyDict_SetItem(m, eQ, ja, aa)
	a = m.M
	jb = vd
dt:
	jc = 0
	if jc <= jb {
		goto du
	}
	db = 0
	d = aa
	j = 48
	e = jc
	f = db
	g = db
	h = db
	k = w
	i = db
	goto a
ds:
	ve = m.Env.PyObject_SetItem(m, eQ, ja, aa)
	a = m.M
	jb = ve
	goto dt
du:
	jd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jd {
		goto an
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = je
	if je != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	x = 1
	jf = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[205])))
	vg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[176])))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a1 = Fn10592(m, aq, vf, vg, vh, vi, x)
	a = m.M
	if a1 == 0 {
		dc = 0
		n = dc
		o = bs
		p = dc
		q = dc
		r = dc
		s = x
		goto b
	}
	vj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	jg = 0
	jh = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[173])))
	vl = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[205])))
	vm = m.Env.PyDict_SetItem(m, vk, vl, a1)
	a = m.M
	if !(jg <= vm) {
		ji = 0
		n = a1
		o = bs
		p = jg
		q = ji
		r = ji
		s = x
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jj {
		goto ao
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jk
	if jk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jl = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jl {
		goto ap
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jm
	if jm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jn {
		goto aq
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jo
	if jo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jp = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jp {
		goto ar
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jq
	if jq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ar:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[201])))
	jr = Fn10584(m, vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	bt = 58
	if jr == L {
		e2 = bt
		e3 = L
		e4 = x
		goto D
	}
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[205])))
	N = Fn10584(m, vq)
	a = m.M
	if N == 0 {
		e2 = bt
		e3 = L
		e4 = x
		goto D
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[187])))
	as = Fn10584(m, vs)
	a = m.M
	if as != 0 {
		goto dv
	}
	bj = N
	bk = bt
	bl = 0
	bm = L
	bn = x
j:
	cC = bj
	cD = bk
	cE = bl
	cF = 0
	cG = bm
	cH = bn
p:
	rh = 0
	d = cC
	j = cD
	e = cE
	f = cF
	g = rh
	h = cG
	k = cH
	i = rh
	goto a
as:
	rg = 0
	cC = rg
	cD = rc
	cE = rd
	cF = rg
	cG = re
	cH = rf
	goto p
dw:
	wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	kr = 0
	ks = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[173])))
	ws = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[194])))
	wt = m.Env.PyDict_SetItem(m, wr, ws, a2)
	a = m.M
	if wt < kr {
		q0 = bv
		q1 = kr
		q2 = a2
		q3 = E
		q4 = ad
		goto at
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kt {
		goto au
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ku
	if ku != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
au:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kv = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kv {
		goto av
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = kw
	if kw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kx {
		goto aw
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ky
	if ky != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kz = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kz {
		goto ax
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = kA
	if kA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ax:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[201])))
	kB = Fn10584(m, wv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kB
	b4 = 80
	if kB == bw {
		W = bw
		X = b4
		Y = ad
		goto e
	}
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[194])))
	a3 = Fn10584(m, wx)
	a = m.M
	if a3 == 0 {
		W = bw
		X = b4
		Y = ad
		goto e
	}
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[187])))
	ay = Fn10584(m, wz)
	a = m.M
	if ay == 0 {
		nu = bw
		nv = b4
		nw = a3
		nx = ad
		goto ay
	}
	wA = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[216])))
	wB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(wB)+72))
	if kD == 0 {
		goto dx
	}
	wC = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, ay, kC)
	a = m.M
	bx = wC
dy:
	if bx != 0 {
		goto dz
	}
	n = bw
	o = b4
	p = 0
	q = ay
	r = a3
	s = ad
	goto b
D:
	kq = 0
	bj = kq
	bk = e2
	bl = kq
	bm = e3
	bn = e4
	goto j
dv:
	vt = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[217])))
	vu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if jt == 0 {
		goto dA
	}
	vv = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, as, js)
	a = m.M
	O = vv
dB:
	if O != 0 {
		goto dC
	}
	jy = 0
	jz = as
dD:
	jA = 0
	d = N
	j = bt
	e = jy
	f = jA
	g = jA
	h = L
	k = x
	i = jz
	goto a
dA:
	vw = m.Env.PyObject_GetAttr(m, as, js)
	a = m.M
	O = vw
	goto dB
dE:
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto az
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[187])))
	au = Fn10584(m, vE)
	a = m.M
	if au != 0 {
		goto dF
	}
	jH = 0
dG:
	d = N
	j = 59
	e = O
	f = ab
	g = jH
	h = L
	k = x
	i = 0
	goto a
dC:
	ju = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ju {
		goto aA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[187])))
	at = Fn10584(m, vy)
	a = m.M
	if at == 0 {
		bj = N
		bk = bt
		bl = O
		bm = L
		bn = x
		goto j
	}
	vz = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[218])))
	vA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if jx == 0 {
		goto dH
	}
	vB = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, at, jw)
	a = m.M
	ab = vB
dI:
	if ab != 0 {
		goto dE
	}
	jy = O
	jz = at
	goto dD
dH:
	vC = m.Env.PyObject_GetAttr(m, at, jw)
	a = m.M
	ab = vC
	goto dI
dJ:
	vL = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[219])))
	vM = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if jJ == 0 {
		goto dK
	}
	vN = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, aw, jI)
	a = m.M
	bu = vN
dL:
	if bu != 0 {
		goto dM
	}
	d = N
	j = 59
	e = O
	f = ab
	g = av
	h = L
	k = x
	i = aw
	goto a
dF:
	vF = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[220])))
	vG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(vG)+72))
	if jE == 0 {
		goto dN
	}
	vH = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, au, jD)
	a = m.M
	av = vH
dO:
	if av != 0 {
		goto dP
	}
	d = N
	j = 59
	e = O
	f = ab
	g = 0
	h = L
	k = x
	i = au
	goto a
dN:
	vI = m.Env.PyObject_GetAttr(m, au, jD)
	a = m.M
	av = vI
	goto dO
dP:
	jF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jF {
		goto aB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	if jG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[187])))
	aw = Fn10584(m, vK)
	a = m.M
	if aw != 0 {
		goto dJ
	}
	jH = av
	goto dG
dK:
	vO = m.Env.PyObject_GetAttr(m, aw, jI)
	a = m.M
	bu = vO
	goto dL
dM:
	jK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jK {
		goto aC
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jL
	if jL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	vP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	vQ = Fn10593(m, vP, b+96|4, -2147483643, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vQ
	Fn10571(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	jM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jM {
		goto aD
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jN
	if jN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	jO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jO {
		goto aE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jP
	if jP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	jQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jQ {
		goto aF
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jR
	if jR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	jS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jS {
		goto aG
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jT
	if jT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	jU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jU {
		goto aH
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jV
	if jV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aH:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jW = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jW {
		goto aI
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = jX
	if jX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
aI:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	de = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if de == eU {
		I = bt
		J = eU
		K = x
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jY {
		goto aJ
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jZ
	if jZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aJ:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	j0 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j0
	bv = 62
	if j0 == b0 {
		W = b0
		X = bv
		Y = x
		goto e
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[193])))
	b1 = Fn10584(m, vS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	if b1 == 0 {
		W = b0
		X = bv
		Y = x
		goto e
	}
	vT = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[204])))
	vU = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if j2 == 0 {
		goto dQ
	}
	vV = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, b1, j1)
	a = m.M
	E = vV
dR:
	if E == 0 {
		cI = b0
		cJ = bv
		cK = x
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < j3 {
		goto aK
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = j4
	if j4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aK:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	df = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[176])))
	j5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[194])))
	vY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	vZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[202])))
	v0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[221])))
	j6 = Fn10591(m, E, vX, j5, j5, vY, vZ, v0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j6
	if j6 == eW {
		rc = bv
		rd = eW
		re = E
		rf = x
		goto as
	}
	j7 = 0
	b2 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[222])))
	v2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[202])))
	v3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[173])))
	v4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[223])))
	ax = Fn10590(m, b2+872624, j7, v1, v2, v3, v4)
	a = m.M
	if ax != 0 {
		goto dS
	}
	eX = 0
	kc = eX
	kd = j7
	ke = eX
	kf = eX
dT:
	d = kc
	j = 66
	e = kd
	f = ke
	g = kf
	h = E
	k = x
	i = 0
	goto a
dQ:
	vW = m.Env.PyObject_GetAttr(m, b1, j1)
	a = m.M
	E = vW
	goto dR
dU:
	kg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kg {
		goto aL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kh
	if kh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	ki = 0
	b3 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[224])))
	wc = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[202])))
	wd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[173])))
	we = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[225])))
	ac = Fn10590(m, b3+872640, ki, wb, wc, wd, we)
	a = m.M
	if ac != 0 {
		goto dV
	}
	dg = 0
	d = dg
	j = 71
	e = dg
	f = dg
	g = dg
	h = E
	k = x
	i = ki
	goto a
dS:
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	v6 = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	v7 = m.G9
	v8 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[211])))
	if v6 != v7 {
		goto dW
	}
	v9 = m.Env.PyDict_SetItem(m, eY, j8, ax)
	a = m.M
	j9 = v9
dX:
	ka = 0
	if ka <= j9 {
		goto dU
	}
	kb = 0
	kc = kb
	kd = ka
	ke = kb
	kf = ax
	goto dT
dW:
	wa = m.Env.PyObject_SetItem(m, eY, j8, ax)
	a = m.M
	j9 = wa
	goto dX
dV:
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	wg = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = eZ
	kj = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kj {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kj + 1
dY:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wh = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	wi = m.G9
	wj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[215])))
	if wh != wi {
		goto dZ
	}
	wk = m.Env.PyDict_SetItem(m, e0, kk, ac)
	a = m.M
	kl = wk
d0:
	km = 0
	if km <= kl {
		goto d1
	}
	e1 = 0
	d = e1
	j = 71
	e = km
	f = e1
	g = ac
	h = E
	k = x
	i = e1
	goto a
dZ:
	wl = m.Env.PyObject_SetItem(m, e0, kk, ac)
	a = m.M
	kl = wl
	goto d0
d1:
	kn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kn {
		goto aM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ko
	if ko != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	ad = 1
	kp = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[194])))
	wn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[176])))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = Fn10592(m, E, wm, wn, wo, wp, ad)
	a = m.M
	if a2 != 0 {
		goto dw
	}
	e2 = bv
	e3 = E
	e4 = ad
	goto D
aN:
	rb = 0
	d = q5
	j = q6
	e = q7
	f = rb
	g = q8
	h = q9
	k = ra
	i = rb
	goto a
at:
	q5 = 0
	q6 = q0
	q7 = q1
	q8 = q2
	q9 = q3
	ra = q4
	goto aN
aO:
	qZ = 0
	d = qU
	j = 83
	e = qV
	f = qW
	g = qX
	h = qZ
	k = qY
	i = qZ
	goto a
aP:
	qU = qQ
	qV = qR
	qW = qS
	qX = 0
	qY = qT
	goto aO
aQ:
	qP = 0
	qQ = qP
	qR = qP
	qS = di
	qT = qO
	goto aP
aR:
	qQ = 0
	qR = A
	qS = qN
	qT = P
	goto aP
E:
	qU = 0
	qV = A
	qW = gK
	qX = B
	qY = P
	goto aO
m:
	gJ = 0
	d = gJ
	j = cx
	e = cy
	f = gJ
	g = cz
	h = cA
	k = cB
	i = gJ
	goto a
aS:
	qM = 0
	d = qM
	j = qG
	e = qH
	f = qI
	g = qJ
	h = qK
	k = qL
	i = qM
	goto a
aT:
	qF = 0
	n = qF
	o = qB
	p = qC
	q = qF
	r = qD
	s = qE
	goto b
F:
	d = gD
	j = 102
	e = gE
	f = gF
	g = gG
	h = gH
	k = gI
	i = 0
	goto a
aU:
	gD = qw
	gE = qx
	gF = qy
	gG = qz
	gH = 0
	gI = qA
	goto F
aV:
	qw = qt
	qx = qu
	qy = ln
	qz = 0
	qA = qv
	goto aU
aW:
	qt = 0
	qu = qs
	qv = F
	goto aV
G:
	qr = 0
	q5 = qr
	q6 = gz
	q7 = qr
	q8 = gA
	q9 = gB
	ra = gC
	goto aN
aX:
	qw = 0
	qx = t
	qy = qq
	qz = l
	qA = F
	goto aU
g:
	gy = 0
	n = gy
	o = al
	p = am
	q = gy
	r = gy
	s = an
	goto b
aY:
	qp = 0
	n = qp
	o = m9
	p = qn
	q = qp
	r = qo
	s = c
	goto b
aZ:
	qm = 0
	d = qh
	j = 154
	e = qi
	f = qj
	g = qk
	h = qm
	k = ql
	i = qm
	goto a
q:
	qh = dE
	qi = dF
	qj = 0
	qk = dG
	ql = c
	goto aZ
n:
	n = y
	o = cv
	p = cw
	q = 0
	r = G
	s = c
	goto b
d2:
	ze = *(*int32)(unsafe.Add(a, uint32(y)+4))
	zf = m.G9
	zg = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[226])))
	if ze != zf {
		goto d3
	}
	zh = m.Env.PyDict_SetItem(m, y, nz, fY)
	a = m.M
	nA = zh
d4:
	nB = 0
	if nA < nB {
		cv = cg
		cw = nB
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nC = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nC {
		goto a0
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nD
	if nD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
a0:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	ci = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[227])))
	zk = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[202])))
	zl = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[173])))
	zm = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[228])))
	f0 = Fn10590(m, ci+872752, dy, zj, zk, zl, zm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	nE = 172
	if f0 == dy {
		cv = nE
		cw = dy
		goto n
	}
	zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
	a = m.M
	zo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	zp = m.G9
	zq = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[229])))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if zo != zp {
		goto d5
	}
	zr = m.Env.PyDict_SetItem(m, y, nF, nG)
	a = m.M
	nH = zr
d6:
	nI = 0
	if nH < nI {
		cv = nE
		cw = nI
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nJ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nJ {
		goto a1
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nK
	if nK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
a1:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[197])))
	f2 = Fn10592(m, G, zu, ah, y, cj, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f2
	if f2 == cj {
		dE = y
		dF = cj
		dG = G
		goto q
	}
	zv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	nL = 0
	nM = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[173])))
	zx = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[197])))
	zy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zz = m.Env.PyDict_SetItem(m, zw, zx, zy)
	a = m.M
	if zz < nL {
		dE = y
		dF = nL
		dG = G
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nN = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < nN {
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = nO
	if nO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nP {
		goto a3
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nQ
	if nQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	nR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nR {
		goto a4
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nS
	if nS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	nT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nT {
		goto a5
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nU
	if nU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a5:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	nV = 187
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[201])))
	aF = Fn10584(m, zB)
	a = m.M
	if aF == bC {
		dC = nV
		dD = bC
		goto r
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[197])))
	nW = Fn10584(m, zD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	if nW != 0 {
		goto d7
	}
	gv = aF
	gw = 188
	gx = bC
a6:
	qg = 0
	n = gv
	o = gw
	p = qg
	q = gx
	r = qg
	s = c
	goto b
ay:
	ny = 0
	n = nu
	o = nv
	p = ny
	q = ny
	r = nw
	s = nx
	goto b
dx:
	wD = m.Env.PyObject_GetAttr(m, ay, kC)
	a = m.M
	bx = wD
	goto dy
dz:
	kE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kE {
		goto a7
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kF
	if kF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	wE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wF = Fn10593(m, wE, b+100, -2147483646, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wF
	kH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kH {
		goto a8
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kI
	if kI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a8:
	kJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kJ {
		goto a9
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kK
	if kK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kL = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < kL {
		goto ba
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kM
	if kM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
ba:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	dh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dh == e8 {
		I = b4
		J = e8
		K = ad
		goto c
	}
	kN = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kN {
		goto bb
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kO
	if kO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bb:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[190])))
	e9 = Fn10584(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	if e9 == di {
		qO = ad
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e9
	P = 1
	kP = m.Env.PyTuple_FromArray(m, b+96, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP
	if kP == 0 {
		qO = P
		goto aQ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kQ {
		goto bc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kR
	if kR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	kS = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kS {
		kT = dj
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = kS + 1
	wI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kT = wI
d8:
	A = Fn10594(m, kT)
	a = m.M
	if A == 0 {
		fb = 0
		n = fb
		o = 83
		p = fb
		q = di
		r = fb
		s = P
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kU = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kU {
		goto bd
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = kV
	if kV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bd:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	fd = Fn10595(m, dk, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fd
	if fd == dk {
		qN = dk
		goto aR
	}
	fe = 0
	ff = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[195])))
	wJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[202])))
	wK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[230])))
	B = Fn10591(m, fd, A, kW, kW, fe, wJ, wK)
	a = m.M
	if B == fe {
		qN = fe
		goto aR
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == fg {
		dl = fg
		goto d9
	}
	kX = 0
	wL = m.G1
	wM = m.Env.PyDict_SetItemString(m, B, wL+88144, fg)
	a = m.M
	if wM < kX {
		gK = kX
		goto E
	}
	wN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dl = wN
d9:
	kY = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kY {
		goto be
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kZ
	if kZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
be:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
	b5 = 95
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[193])))
	az = Fn10584(m, wP)
	a = m.M
	if az == dm {
		cx = b5
		cy = A
		cz = B
		cA = dm
		cB = P
		goto m
	}
	wQ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[231])))
	wR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(wR)+72))
	if k1 == 0 {
		goto ea
	}
	wS = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, az, k0)
	a = m.M
	a4 = wS
eb:
	if a4 == 0 {
		qG = b5
		qH = A
		qI = az
		qJ = B
		qK = dm
		qL = P
		goto aS
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < k2 {
		goto bf
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = k3
	if k3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bf:
	k4 = 0
	b6 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[232])))
	wV = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[202])))
	wW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[173])))
	wX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[233])))
	by = Fn10590(m, b6+872656, k4, wU, wV, wW, wX)
	a = m.M
	if by != 0 {
		goto ec
	}
	n = a4
	o = b5
	p = A
	q = k4
	r = B
	s = P
	goto b
ea:
	wT = m.Env.PyObject_GetAttr(m, az, k0)
	a = m.M
	a4 = wT
	goto eb
ec:
	wY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k5
	wZ = Fn10593(m, a4, b+100, -2147483647, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wZ
	k6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < k6 {
		goto bg
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = k7
	if k7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	k8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < k8 {
		goto bh
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = k9
	if k9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fh == 0 {
		qB = b5
		qC = A
		qD = B
		qE = P
		goto aT
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w1 = m.G9
	w2 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[234])))
	if w0 != w1 {
		goto ed
	}
	w3 = m.Env.PyDict_SetItem(m, B, la, fh)
	a = m.M
	lb = w3
ee:
	lc = 0
	if lb < lc {
		Q = b5
		R = A
		S = lc
		T = B
		U = P
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ld = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ld {
		goto bi
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = le
	if le != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bi:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	w5 = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w7 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[195])))
	fj = Fn10592(m, w6, w7, A, B, b7, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fj
	if fj == b7 {
		gK = b7
		goto E
	}
	w8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	lf = 0
	lg = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[173])))
	xa = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[195])))
	xb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xc = m.Env.PyDict_SetItem(m, w9, xa, xb)
	a = m.M
	if xc < lf {
		gK = lf
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lh = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lh {
		goto bj
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = li
	if li != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lj {
		goto bk
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lk
	if lk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ll = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < ll {
		goto bl
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lm
	if lm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bl:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lo {
		goto bm
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lp
	if lp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bm:
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[190])))
	bz = Fn10584(m, xe)
	a = m.M
	if bz != 0 {
		goto ef
	}
	lq = 0
	qt = lq
	qu = lq
	qv = P
	goto aV
ed:
	w4 = m.Env.PyObject_SetItem(m, B, la, fh)
	a = m.M
	lb = w4
	goto ee
eg:
	mm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mm {
		goto bn
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mn
	if mn != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bn:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yj = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	yk = m.G9
	yl = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[235])))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if yj != yk {
		goto eh
	}
	ym = m.Env.PyDict_SetItem(m, fI, mo, mp)
	a = m.M
	mq = ym
ei:
	mr = 0
	if mq < mr {
		cx = dt
		cy = t
		cz = l
		cA = mr
		cB = u
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ms = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ms {
		goto bo
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mt
	if mt != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
bo:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[196])))
	yq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fK = Fn10592(m, t, yp, l, yq, du, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fK
	if fK != 0 {
		goto ej
	}
	mu = 0
	gD = mu
	gE = t
	gF = mu
	gG = l
	gH = du
	gI = u
	goto F
f:
	n = 0
	o = Q
	p = R
	q = S
	r = T
	s = U
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	F = 1
	lr = m.Env.PyTuple_FromArray(m, b+96, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lr
	if lr == 0 {
		qs = bz
		goto aW
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ls {
		goto bp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lt
	if lt != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lu {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = lu + 1
ek:
	l = Fn10594(m, a5)
	a = m.M
	if l == 0 {
		qs = a5
		goto aW
	}
	lv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lv {
		goto bq
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lw
	if lw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bq:
	fm = 0
	t = Fn10595(m, fm, l)
	a = m.M
	if t == fm {
		gz = 102
		gA = l
		gB = fm
		gC = F
		goto G
	}
	fn = 0
	fo = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[196])))
	xf = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[202])))
	xg = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[236])))
	fp = Fn10591(m, t, l, lx, lx, fn, xf, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fp
	if fp == fn {
		qq = fn
		goto aX
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == fq {
		dn = fq
		goto el
	}
	ly = 0
	xh = m.G1
	xi = m.Env.PyDict_SetItemString(m, fp, xh+88144, fq)
	a = m.M
	if xi < ly {
		qq = ly
		goto aX
	}
	xj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dn = xj
el:
	lz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lz {
		goto br
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lA
	if lA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
br:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	b8 = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[237])))
	xl = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[202])))
	xm = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[173])))
	xn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[238])))
	fr = Fn10590(m, b8+872672, do, xk, xl, xm, xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fr
	lB = 111
	if fr == do {
		Q = lB
		R = t
		S = do
		T = l
		U = F
		goto f
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xp = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	xq = m.G9
	xr = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[239])))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if xp != xq {
		goto em
	}
	xs = m.Env.PyDict_SetItem(m, fs, lC, lD)
	a = m.M
	lE = xs
en:
	lF = 0
	if lE < lF {
		Q = lB
		R = t
		S = lF
		T = l
		U = F
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lG = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lG {
		goto bs
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = lH
	if lH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bs:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	b9 = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[240])))
	xv = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[202])))
	xw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[173])))
	xx = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[241])))
	fu = Fn10590(m, b9+872688, dp, xu, xv, xw, xx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fu
	lI = 119
	if fu == dp {
		Q = lI
		R = t
		S = dp
		T = l
		U = F
		goto f
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xz = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	xA = m.G9
	xB = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[229])))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if xz != xA {
		goto eo
	}
	xC = m.Env.PyDict_SetItem(m, fv, lJ, lK)
	a = m.M
	lL = xC
ep:
	lM = 0
	if lL < lM {
		Q = lI
		R = t
		S = lM
		T = l
		U = F
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lN = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lN {
		goto bt
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = lO
	if lO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bt:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dq
	ca = 132
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[193])))
	aA = Fn10584(m, xF)
	a = m.M
	if aA == dq {
		cx = ca
		cy = t
		cz = l
		cA = dq
		cB = F
		goto m
	}
	xG = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[231])))
	xH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(xH)+72))
	if lQ == 0 {
		goto eq
	}
	xI = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, aA, lP)
	a = m.M
	a6 = xI
er:
	if a6 == 0 {
		qG = ca
		qH = t
		qI = aA
		qJ = l
		qK = dq
		qL = F
		goto aS
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lR {
		goto bu
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lS
	if lS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bu:
	lT = 0
	cb = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[242])))
	xL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[202])))
	xM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[173])))
	xN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[243])))
	bA = Fn10590(m, cb+872704, lT, xK, xL, xM, xN)
	a = m.M
	if bA != 0 {
		goto es
	}
	lU = 0
	d = lU
	j = ca
	e = t
	f = lT
	g = l
	h = a6
	k = F
	i = lU
	goto a
em:
	xt = m.Env.PyObject_SetItem(m, fs, lC, lD)
	a = m.M
	lE = xt
	goto en
eo:
	xD = m.Env.PyObject_SetItem(m, fv, lJ, lK)
	a = m.M
	lL = xD
	goto ep
eq:
	xJ = m.Env.PyObject_GetAttr(m, aA, lP)
	a = m.M
	a6 = xJ
	goto er
es:
	xO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lV
	xP = Fn10593(m, a6, b+100, -2147483647, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = xP
	lW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lW {
		goto bv
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lX
	if lX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bv:
	lY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lY {
		goto bw
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lZ
	if lZ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fx == 0 {
		qB = ca
		qC = t
		qD = l
		qE = F
		goto aT
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xQ = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	xR = m.G9
	xS = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[244])))
	if xQ != xR {
		goto et
	}
	xT = m.Env.PyDict_SetItem(m, fy, l1, fx)
	a = m.M
	l2 = xT
eu:
	l3 = 0
	if l2 < l3 {
		Q = ca
		R = t
		S = l3
		T = l
		U = F
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l4 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < l4 {
		goto bx
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = l5
	if l5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bx:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fA
	u = 1
	fB = 141
	cc = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[245])))
	xW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[202])))
	xX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[173])))
	xY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[246])))
	a7 = Fn10590(m, cc+872720, u, xV, xW, xX, xY)
	a = m.M
	if a7 == fA {
		Q = fB
		R = t
		S = fA
		T = l
		U = u
		goto f
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	x0 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = fC
	l6 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < l6 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = l6 + 1
ev:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	l7 = Fn10593(m, x2, b+100, -2147483647, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < l8 {
		dr = l7
		goto ew
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = l9
	if l9 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ex:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dr = x3
ew:
	if dr == 0 {
		Q = fB
		R = t
		S = fD
		T = l
		U = u
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x4 = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	x5 = m.G9
	x6 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[249])))
	if x4 != x5 {
		goto ey
	}
	x7 = m.Env.PyDict_SetItem(m, fE, ma, dr)
	a = m.M
	mb = x7
ez:
	mc = 0
	if mb < mc {
		Q = fB
		R = t
		S = mc
		T = l
		U = u
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	md = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < md {
		goto by
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = me
	if me != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
by:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[184])))
	cd = Fn10584(m, ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	dt = 149
	if cd == ds {
		cx = dt
		cy = t
		cz = l
		cA = ds
		cB = u
		goto m
	}
	yb = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[250])))
	yc = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if mg == 0 {
		goto eA
	}
	yd = m.T0[mg].(func(*base.Module, int32, int32) int32)(m, cd, mf)
	a = m.M
	ae = yd
eB:
	if ae == 0 {
		cx = dt
		cy = t
		cz = l
		cA = ds
		cB = u
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mh = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < mh {
		goto bz
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mi
	if mi != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bz:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mj
	yf = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[235])))
	yg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if ml == mj {
		goto eC
	}
	yh = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, ae, mk)
	a = m.M
	fH = yh
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	if fH != 0 {
		goto eg
	}
	Q = dt
	R = t
	S = ae
	T = l
	U = u
	goto f
et:
	xU = m.Env.PyObject_SetItem(m, fy, l1, fx)
	a = m.M
	l2 = xU
	goto eu
ey:
	x8 = m.Env.PyObject_SetItem(m, fE, ma, dr)
	a = m.M
	mb = x8
	goto ez
eA:
	ye = m.Env.PyObject_GetAttr(m, cd, mf)
	a = m.M
	ae = ye
	goto eB
eC:
	yi = m.Env.PyObject_GetAttr(m, ae, mk)
	a = m.M
	fH = yi
	goto eD
eh:
	yn = m.Env.PyObject_SetItem(m, fI, mo, mp)
	a = m.M
	mq = yn
	goto ei
ej:
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	mv = 0
	mw = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[173])))
	yt = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[196])))
	yu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	yv = m.Env.PyDict_SetItem(m, ys, yt, yu)
	a = m.M
	if !(mv <= yv) {
		mx = 0
		gD = mx
		gE = t
		gF = mx
		gG = l
		gH = mv
		gI = u
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	my = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < my {
		goto bA
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = mz
	if mz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mA = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mA {
		goto bB
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mB
	if mB != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	mC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mC {
		goto bC
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mD
	if mD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	mE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mE {
		goto bD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mF
	if mF != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bD:
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[201])))
	mG = Fn10584(m, yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mG
	af = 151
	ag = 0
	if mG == ag {
		al = af
		am = ag
		an = u
		goto g
	}
	yy = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[196])))
	mH = Fn10584(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mH
	if mH == 0 {
		al = af
		am = ag
		an = u
		goto g
	}
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[187])))
	aB = Fn10584(m, yB)
	a = m.M
	if aB == 0 {
		al = af
		am = ag
		an = u
		goto g
	}
	yC = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[217])))
	yD = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if mJ == 0 {
		goto eE
	}
	yE = m.T0[mJ].(func(*base.Module, int32, int32) int32)(m, aB, mI)
	a = m.M
	V = yE
eF:
	if V != 0 {
		goto eG
	}
	mK = 0
	n = mK
	o = af
	p = ag
	q = aB
	r = mK
	s = u
	goto b
eE:
	yF = m.Env.PyObject_GetAttr(m, aB, mI)
	a = m.M
	V = yF
	goto eF
eG:
	mL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mL {
		goto bE
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mM
	if mM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bE:
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[187])))
	aC = Fn10584(m, yH)
	a = m.M
	if aC == 0 {
		bj = 0
		bk = af
		bl = ag
		bm = V
		bn = u
		goto j
	}
	yI = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[218])))
	yJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(yJ)+72))
	if mO == 0 {
		goto eH
	}
	yK = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, aC, mN)
	a = m.M
	aD = yK
eI:
	if aD != 0 {
		goto eJ
	}
	cC = 0
	cD = af
	cE = ag
	cF = aC
	cG = V
	cH = u
	goto p
eH:
	yL = m.Env.PyObject_GetAttr(m, aC, mN)
	a = m.M
	aD = yL
	goto eI
eJ:
	mP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mP {
		goto bF
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mQ
	if mQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bF:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[187])))
	aE = Fn10584(m, yN)
	a = m.M
	if aE == 0 {
		bj = aD
		bk = af
		bl = ag
		bm = V
		bn = u
		goto j
	}
	yO = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[251])))
	yP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(yP)+72))
	if mS == 0 {
		goto eK
	}
	yQ = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, aE, mR)
	a = m.M
	a8 = yQ
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	if a8 != 0 {
		goto eM
	}
	cC = aD
	cD = af
	cE = ag
	cF = aE
	cG = V
	cH = u
	goto p
eK:
	yR = m.Env.PyObject_GetAttr(m, aE, mR)
	a = m.M
	a8 = yR
	goto eL
eM:
	mT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mT {
		goto bG
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mU
	if mU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bG:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	yS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = yS
	yT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dv = Fn10593(m, yT, b+96|4, -2147483644, mV)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mW {
		goto bH
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = mX
	if mX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mY {
		goto bI
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mZ
	if mZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bI:
	m0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < m0 {
		goto bJ
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = m1
	if m1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bJ:
	m2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < m2 {
		goto bK
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = m3
	if m3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bK:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m4 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < m4 {
		goto bL
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = m5
	if m5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bL:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m6
	if dv == m6 {
		al = af
		am = ce
		an = u
		goto g
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < m7 {
		goto bM
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = m8
	if m8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bM:
	m9 = 154
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[196])))
	bB = Fn10584(m, yV)
	a = m.M
	if bB == 0 {
		fP = 0
		qh = fP
		qi = ce
		qj = fP
		qk = fP
		ql = u
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	c = 1
	na = m.Env.PyTuple_FromArray(m, b+96, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = na
	if na == 0 {
		dE = 0
		dF = ce
		dG = bB
		goto q
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < nb {
		goto bN
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nc
	if nc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bN:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nd {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = nd + 1
eN:
	ah = Fn10594(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if ah == 0 {
		qn = ce
		qo = a9
		goto aY
	}
	ne = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ne {
		goto bO
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nf
	if nf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bO:
	ng = 0
	G = Fn10595(m, ng, ah)
	a = m.M
	if G == 0 {
		fQ = 0
		cC = fQ
		cD = m9
		cE = fQ
		cF = fQ
		cG = ng
		cH = c
		goto p
	}
	fR = 0
	fS = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[197])))
	yW = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[202])))
	yX = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[252])))
	y = Fn10591(m, G, ah, nh, nh, fR, yW, yX)
	a = m.M
	if y == fR {
		qn = fR
		qo = G
		goto aY
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == fT {
		dw = fT
		goto eO
	}
	ni = 0
	yY = m.G1
	yZ = m.Env.PyDict_SetItemString(m, y, yY+88144, fT)
	a = m.M
	if yZ < ni {
		dE = y
		dF = ni
		dG = G
		goto q
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dw = y0
eO:
	nj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < nj {
		goto bP
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = nk
	if nk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bP:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[193])))
	cf = Fn10584(m, y2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = 163
	if cf == dx {
		cv = cg
		cw = dx
		goto n
	}
	y3 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[231])))
	y4 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(y4)+72))
	if nm == 0 {
		goto eP
	}
	y5 = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, cf, nl)
	a = m.M
	ba = y5
eQ:
	if ba == 0 {
		cv = cg
		cw = dx
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nn = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nn {
		goto bQ
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = no
	if no != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bQ:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fV
	ch = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[253])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[202])))
	y9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[173])))
	za = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[254])))
	fW = Fn10590(m, ch+872736, fV, y7, y8, y9, za)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fW
	if fW != 0 {
		goto eR
	}
	n = y
	o = cg
	p = ba
	q = fV
	r = G
	s = c
	goto b
eP:
	y6 = m.Env.PyObject_GetAttr(m, cf, nl)
	a = m.M
	ba = y6
	goto eQ
eR:
	zb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = np
	zc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zc
	zd = Fn10593(m, ba, b+100, -2147483647, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zd
	fX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nq = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < nq {
		goto bR
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = nr
	if nr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ns {
		goto bS
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nt
	if nt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fY != 0 {
		goto d2
	}
	nu = y
	nv = cg
	nw = G
	nx = c
	goto ay
d3:
	zi = m.Env.PyObject_SetItem(m, y, nz, fY)
	a = m.M
	nA = zi
	goto d4
d5:
	zs = m.Env.PyObject_SetItem(m, y, nF, nG)
	a = m.M
	nH = zs
	goto d6
r:
	gv = 0
	gw = dC
	gx = dD
	goto a6
d7:
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[187])))
	aG = Fn10584(m, zF)
	a = m.M
	if aG != 0 {
		goto eS
	}
	nZ = 0
eT:
	f5 = 0
	d = aF
	j = 189
	e = nZ
	f = bC
	g = f5
	h = f5
	k = c
	i = f5
	goto a
eU:
	n0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n0 {
		goto bT
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n1
	if n1 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bT:
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[187])))
	aH = Fn10584(m, zL)
	a = m.M
	if aH != 0 {
		goto eV
	}
	n4 = 0
eW:
	f6 = 0
	d = aF
	j = 190
	e = n4
	f = bC
	g = f6
	h = f6
	k = c
	i = f6
	goto a
eS:
	zG = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[255])))
	zH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(zH)+72))
	if nY == 0 {
		goto eX
	}
	zI = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, aG, nX)
	a = m.M
	f4 = zI
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f4
	if f4 != 0 {
		goto eU
	}
	nZ = aG
	goto eT
eX:
	zJ = m.Env.PyObject_GetAttr(m, aG, nX)
	a = m.M
	f4 = zJ
	goto eY
eZ:
	n5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < n5 {
		goto bU
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = n6
	if n6 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n7
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	zR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = zR
	ck = Fn10593(m, aF, b+96|4, -2147483645, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < n8 {
		goto bV
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = n9
	if n9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oa = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	oc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oc {
		goto bX
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = od
	if od != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bX:
	oe = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bY:
	bb = 0
	if ck == bb {
		al = nV
		am = bb
		an = c
		goto g
	}
	og = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < og {
		goto bZ
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = oh
	if oh != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bZ:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[184])))
	aI = Fn10584(m, zT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = 194
	if aI == 0 {
		al = aJ
		am = bb
		an = c
		goto g
	}
	zU = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[198])))
	zV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(zV)+72))
	if oj == 0 {
		goto e0
	}
	zW = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, aI, oi)
	a = m.M
	aK = zW
e1:
	if aK == 0 {
		al = aJ
		am = bb
		an = c
		goto g
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ok {
		goto b0
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ol
	if ol != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b0:
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[195])))
	bE = Fn10584(m, zZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	if bE == 0 {
		goto b1
	}
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[197])))
	bF = Fn10584(m, z1)
	a = m.M
	if bF == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	om = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = om
	if om != 0 {
		goto e2
	}
	bj = aK
	bk = aJ
	bl = bb
	bm = bF
	bn = c
	goto j
eV:
	zM = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[256])))
	zN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(zN)+72))
	if n3 == 0 {
		goto e3
	}
	zO = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, aH, n2)
	a = m.M
	bD = zO
e4:
	if bD != 0 {
		goto eZ
	}
	n4 = aH
	goto eW
e3:
	zP = m.Env.PyObject_GetAttr(m, aH, n2)
	a = m.M
	bD = zP
	goto e4
e0:
	zX = m.Env.PyObject_GetAttr(m, aI, oi)
	a = m.M
	aK = zX
	goto e1
b1:
	qf = 0
	n = aK
	o = aJ
	p = bb
	q = qf
	r = qf
	s = c
	goto b
e2:
	on = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < on {
		goto b2
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oo
	if oo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b2:
	op = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < op {
		goto b3
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oq
	if oq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b3:
	or = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < or {
		goto b4
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = os
	if os != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b4:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ot = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ot {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ot + 1
e5:
	ai = Fn10594(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai == 0 {
		rc = aJ
		rd = bb
		re = bc
		rf = c
		goto as
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ou {
		goto b5
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ov
	if ov != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b5:
	f9 = 0
	aL = Fn10595(m, f9, ai)
	a = m.M
	if aL == f9 {
		I = aJ
		J = f9
		K = c
		goto c
	}
	ga = 0
	gb = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[198])))
	z2 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[202])))
	z3 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[257])))
	bd = Fn10591(m, aL, ai, ow, ow, ga, z2, z3)
	a = m.M
	if bd == ga {
		gz = aJ
		gA = ga
		gB = aL
		gC = c
		goto G
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == gc {
		dz = gc
		goto e6
	}
	ox = 0
	z4 = m.G1
	z5 = m.Env.PyDict_SetItemString(m, bd, z4+88144, gc)
	a = m.M
	if z5 < ox {
		gu = ox
		goto H
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dz = z6
e6:
	oy = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oy {
		goto b6
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oz
	if oz != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b6:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[198])))
	gd = Fn10592(m, aL, z8, ai, bd, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gd
	if gd == cl {
		gu = cl
		goto H
	}
	z9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
	a = m.M
	oA = 0
	oB = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[173])))
	Ab = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[198])))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Ad = m.Env.PyDict_SetItem(m, Aa, Ab, Ac)
	a = m.M
	if Ad < oA {
		gu = oA
		goto H
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oC = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oC {
		goto b7
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = oD
	if oD != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oE {
		goto b8
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oF
	if oF != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b8:
	oG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < oG {
		goto b9
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = oH
	if oH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b9:
	oI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oI {
		goto ca
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oJ
	if oJ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ca:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	gf = 199
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[201])))
	be = Fn10584(m, Af)
	a = m.M
	if be == dA {
		al = gf
		am = dA
		an = c
		goto g
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[198])))
	oK = Fn10584(m, Ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oK
	if oK == 0 {
		goto I
	}
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[187])))
	cm = Fn10584(m, Aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	if cm == 0 {
		goto I
	}
	Ak = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[258])))
	Al = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(Al)+72))
	if oM == 0 {
		goto e7
	}
	Am = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, cm, oL)
	a = m.M
	bf = Am
e8:
	if bf == 0 {
		goto I
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oN = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < oN {
		goto cb
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oO
	if oO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cb:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gh
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[187])))
	cn = Fn10584(m, Ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	if cn == gh {
		goto cc
	}
	Aq = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[259])))
	Ar = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(Ar)+72))
	if oQ == 0 {
		goto e9
	}
	As = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, cn, oP)
	a = m.M
	bG = As
fa:
	if bG == 0 {
		goto cc
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oR = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oR {
		goto cd
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = oS
	if oS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
cd:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	Au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Au
	co = Fn10593(m, be, b+96|4, -2147483645, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	gk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oT = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oT {
		goto ce
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oU
	if oU != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oV {
		goto cf
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oW
	if oW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cf:
	oX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < oX {
		goto cg
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = oY
	if oY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cg:
	oZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < oZ {
		goto ch
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = o0
	if o0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ch:
	bg = 0
	if co == bg {
		dC = gf
		dD = bg
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < o1 {
		goto ci
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = o2
	if o2 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ci:
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[184])))
	aM = Fn10584(m, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aj = 203
	if aM == 0 {
		dC = aj
		dD = bg
		goto r
	}
	Ax = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[199])))
	Ay = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(Ay)+72))
	if o4 == 0 {
		goto fb
	}
	Az = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, aM, o3)
	a = m.M
	aN = Az
fc:
	if aN == 0 {
		dC = aj
		dD = bg
		goto r
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < o5 {
		goto cj
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = o6
	if o6 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[195])))
	bH = Fn10584(m, AC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	if bH == 0 {
		goto ck
	}
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[197])))
	bI = Fn10584(m, AE)
	a = m.M
	if bI == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	z = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if z != 0 {
		goto fd
	}
	n = aN
	o = aj
	p = bI
	q = bg
	r = 0
	s = c
	goto b
H:
	bj = bd
	bk = aJ
	bl = gu
	bm = aL
	bn = c
	goto j
I:
	qe = 0
	n = be
	o = gf
	p = dA
	q = qe
	r = qe
	s = c
	goto b
e7:
	An = m.Env.PyObject_GetAttr(m, cm, oL)
	a = m.M
	bf = An
	goto e8
cc:
	gt = 0
	d = be
	j = 200
	e = gh
	f = gt
	g = bf
	h = gt
	k = c
	i = gt
	goto a
e9:
	At = m.Env.PyObject_GetAttr(m, cn, oP)
	a = m.M
	bG = At
	goto fa
fb:
	AA = m.Env.PyObject_GetAttr(m, aM, o3)
	a = m.M
	aN = AA
	goto fc
ck:
	gv = aN
	gw = aj
	gx = bg
	goto a6
fd:
	o7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < o7 {
		goto cl
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = o8
	if o8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cl:
	o9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < o9 {
		goto cm
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pa
	if pa != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cm:
	pb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pb {
		goto cn
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pc
	if pc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cn:
	pd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pd {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = pd + 1
fe:
	ak = Fn10594(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if ak == 0 {
		n = 0
		o = aj
		p = z
		q = bg
		r = z
		s = c
		goto b
	}
	pe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pe {
		goto co
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pf
	if pf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
co:
	gl = 0
	H = Fn10595(m, gl, ak)
	a = m.M
	if H == gl {
		gz = aj
		gA = z
		gB = gl
		gC = c
		goto G
	}
	gm = 0
	gn = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[199])))
	AF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[202])))
	AG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[260])))
	v = Fn10591(m, H, ak, pg, pg, gm, AF, AG)
	a = m.M
	if v == gm {
		q0 = aj
		q1 = H
		q2 = z
		q3 = gm
		q4 = c
		goto at
	}
	if ak == z {
		goto ff
	}
	ph = 0
	AH = m.G1
	AI = m.Env.PyDict_SetItemString(m, v, AH+88144, z)
	a = m.M
	if AI < ph {
		qc = ph
		qd = z
		goto cp
	}
ff:
	pi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pi {
		goto cq
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pj
	if pj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cq:
	pk = 0
	cp = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[261])))
	AK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[202])))
	AL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[173])))
	AM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[262])))
	aO = Fn10590(m, cp+872768, pk, AJ, AK, AL, AM)
	a = m.M
	if aO != 0 {
		goto fg
	}
	po = pk
	pp = 0
fh:
	pq = 0
	d = v
	j = 220
	e = H
	f = po
	g = pp
	h = pq
	k = c
	i = pq
	goto a
cp:
	n = v
	o = aj
	p = H
	q = qc
	r = qd
	s = c
	goto b
fi:
	pr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pr {
		goto cr
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ps
	if ps != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cr:
	pt = 0
	cq = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[263])))
	AU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[202])))
	AV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[173])))
	AW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[264])))
	aP = Fn10590(m, cq+872784, pt, AT, AU, AV, AW)
	a = m.M
	if aP != 0 {
		goto fj
	}
	px = pt
	py = 0
fk:
	pz = 0
	d = v
	j = 230
	e = H
	f = px
	g = py
	h = pz
	k = c
	i = pz
	goto a
fg:
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	AO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AP = m.G9
	AQ = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[265])))
	if AO != AP {
		goto fl
	}
	AR = m.Env.PyDict_SetItem(m, v, pl, aO)
	a = m.M
	pm = AR
fm:
	pn = 0
	if pn <= pm {
		goto fi
	}
	po = pn
	pp = aO
	goto fh
fl:
	AS = m.Env.PyObject_SetItem(m, v, pl, aO)
	a = m.M
	pm = AS
	goto fm
fn:
	pA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pA {
		goto cs
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pB
	if pB != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cs:
	pC = 0
	cr = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[266])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[202])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[173])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[267])))
	aQ = Fn10590(m, cr+872800, pC, A3, A4, A5, A6)
	a = m.M
	if aQ != 0 {
		goto fo
	}
	pG = pC
	pH = 0
fp:
	pI = 0
	d = v
	j = 241
	e = H
	f = pG
	g = pH
	h = pI
	k = c
	i = pI
	goto a
fj:
	AX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	AY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AZ = m.G9
	A0 = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[268])))
	if AY != AZ {
		goto fq
	}
	A1 = m.Env.PyDict_SetItem(m, v, pu, aP)
	a = m.M
	pv = A1
fr:
	pw = 0
	if pw <= pv {
		goto fn
	}
	px = pw
	py = aP
	goto fk
fq:
	A2 = m.Env.PyObject_SetItem(m, v, pu, aP)
	a = m.M
	pv = A2
	goto fr
fs:
	pJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pJ {
		goto ct
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pK
	if pK != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ct:
	gp = 0
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[199])))
	bh = Fn10592(m, H, Be, ak, v, gp, gp)
	a = m.M
	if bh != 0 {
		goto ft
	}
	n = v
	o = aj
	p = H
	q = gp
	r = 0
	s = c
	goto b
fo:
	A7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	A9 = m.G9
	Ba = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[269])))
	if A8 != A9 {
		goto fu
	}
	Bb = m.Env.PyDict_SetItem(m, v, pD, aQ)
	a = m.M
	pE = Bb
fv:
	pF = 0
	if pF <= pE {
		goto fs
	}
	pG = pF
	pH = aQ
	goto fp
fu:
	Bc = m.Env.PyObject_SetItem(m, v, pD, aQ)
	a = m.M
	pE = Bc
	goto fv
ft:
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	pL = 0
	pM = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[173])))
	Bh = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[199])))
	Bi = m.Env.PyDict_SetItem(m, Bg, Bh, bh)
	a = m.M
	if Bi < pL {
		qc = pL
		qd = bh
		goto cp
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pN {
		goto cu
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pO
	if pO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cu:
	pP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pP {
		goto cv
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pQ
	if pQ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cv:
	pR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pR {
		goto cw
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pS
	if pS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cw:
	pT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pT {
		goto cx
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pU
	if pU != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cx:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	dB = 251
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[201])))
	bi = Fn10584(m, Bk)
	a = m.M
	if bi == cs {
		al = dB
		am = cs
		an = c
		goto g
	}
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[199])))
	bJ = Fn10584(m, Bm)
	a = m.M
	if bJ == 0 {
		pV = 0
		n = bi
		o = dB
		p = cs
		q = pV
		r = pV
		s = c
		goto b
	}
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[187])))
	ct = Fn10584(m, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	if ct == 0 {
		goto cy
	}
	Bp = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[258])))
	Bq = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(Bq)+72))
	if pX == 0 {
		goto fw
	}
	Br = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, ct, pW)
	a = m.M
	bK = Br
fx:
	if bK == 0 {
		goto cy
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pY = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pY {
		goto cz
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = pZ
	if pZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cz:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cu = Fn10593(m, bi, b+100, -2147483646, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	p0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < p0 {
		goto cA
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = p1
	if p1 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cA:
	p2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p2 {
		goto cB
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p3
	if p3 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cB:
	p4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < p4 {
		goto cC
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = p5
	if p5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cC:
	gs = 0
	if cu == gs {
		W = gs
		X = dB
		Y = c
		goto e
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < p6 {
		goto cD
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = p7
	if p7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cD:
	bL = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	if bL == 0 {
		Z = gs
		goto d
	}
	p8 = 0
	p9 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[173])))
	Bu = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[270])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, bL)
	a = m.M
	if Bv < p8 {
		Z = p8
		goto d
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qa {
		goto i
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qb
	if qb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto i
cy:
	n = bi
	o = dB
	p = cs
	q = 0
	r = bJ
	s = c
	goto b
fw:
	Bs = m.Env.PyObject_GetAttr(m, ct, pW)
	a = m.M
	bK = Bs
	goto fx
cH:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto i
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+79511)
	a = m.M
	goto i
cJ:
	rO = 0
	goto cK
}
