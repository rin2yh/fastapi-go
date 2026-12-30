//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p13"
	"unsafe"
)

func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, F, b, G, k, l, o, H, I, d, f, J, K, L, g, p int32
	var c, q, r, N, O, h, s, t, u, v, w, x, y, i, P, Q int32
	var R, z, A, B, e, C, D, E, j int32
	var S int64
	_, _ = L, R
	n = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+99579, b)
	a = m.M
a:
	E = m.G1
	Fn2794(m, E+45787, 790, E+779)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = e
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	goto c
k:
	B = m.G1
	Fn2794(m, B+45787, 794, B+779)
	a = m.M
	e = 0
	goto d
l:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
m:
	r = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		e = w
		goto d
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	e = y
	goto d
e:
	if l2 != 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
f:
	H = m.G1
	I = Fn2901(m, l3, l1+l2<<2, b+56, b+52, l2, k, H+46123)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+99579, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn4039(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, Ea, b, Eb, kU, Ec, Ed, Ee, kV, kW, ez, cd, kX, kY, kZ, k0 int32
	var k1, k2, fU, Ef, Eg, Eh, Ei, fV, k3, fW, k4, Ej, fX, Ek, fY, El int32
	var k5, fZ, k6, k7, f0, k8, k9, f1, Q, cG, la, lb, f2, Em, En, ce int32
	var eA, bh, Eo, Ep, lc, ld, Eq, le, lf, f3, cH, Er, Es, f4, eB, f5 int32
	var f6, eC, eD, f7, f8, eE, f9, Et, Eu, lg, lh, eF, Ev, eG, li, lj int32
	var Ew, lk, ll, ga, eH, lm, Ex, ln, lo, gb, lp, lq, lr, ls, lt, gc int32
	var Ey, Ez, EA, lu, cI, eI, EB, EC, ED, lv, lw, EE, lx, cJ, ly, lz int32
	var lA, lB, EF, EG, lC, EH, gd, EI, EJ, lD, EK, cK, cL, lE, lF, lG int32
	var lH, lI, EL, lJ, EM, EN, ge, lK, EO, lL, EP, EQ, ER, lM, gf, ES int32
	var ET, EU, EV, gg, EW, EX, lN, lO, EY, EZ, lP, E0, lQ, E1, lR, E2 int32
	var lS, E3, lT, E4, lU, E5, lV, E6, lW, E7, lX, E8, lY, E9, lZ, Fa int32
	var l1, F, Fb, eJ, Fc, Fd, eK, l2, l3, Fe, Ff, Fg, gh, l4, l5, cM int32
	var Fh, Fi, eL, l6, l7, Fj, Fk, Fl, gi, l8, l9, cN, Fm, Fn, eM, ma int32
	var mb, Fo, Fp, Fq, gj, mc, md, cO, Fr, Fs, eN, me, mf, Ft, Fu, Fv int32
	var gk, mg, mh, eO, Fw, Fx, eP, mi, mj, Fy, Fz, FA, gl, mk, ml, eQ int32
	var FB, FC, eR, mm, mn, FD, FE, FF, gm, mo, mp, eS, cP, mq, FG, FH int32
	var gn, mr, FI, FJ, FK, gp, ms, mt, mu, mv, mw, gq, FL, mx, FM, FN int32
	var my, mz, FO, FP, FQ, FR, cQ, FS, mA, FT, FU, FV, eT, FW, FX, FY int32
	var FZ, mB, F0, F1, F2, F3, gr, F4, F5, F6, mC, F7, F8, F9, Ga, Gb int32
	var cR, mD, Gc, Gd, mE, cf, mF, Ge, Gf, Gg, mG, mH, mI, mJ, mK, gs int32
	var Gh, mL, Gi, Gj, mM, mN, mO, mP, Gk, Gl, Gm, Gn, eU, cS, Go, eV int32
	var Gp, Gq, Gr, Gs, eW, Gt, Gu, Gv, Gw, mQ, Gx, Gy, Gz, GA, gt, GB int32
	var GC, GD, gu, GE, GF, GG, GH, GI, cT, mR, GJ, GK, gv, gw, mS, GL int32
	var GM, GN, gx, mT, mU, mV, mW, mX, gy, GO, mY, GP, GQ, mZ, m0, GR int32
	var GS, GT, GU, cU, GV, cV, GW, GX, GY, GZ, eX, G4, Ha, Hb, Hc, m1 int32
	var Hd, He, Hf, Hg, gz, Hh, Hi, Hj, gA, Hk, Hl, Hm, Hn, Ho, cW, m2 int32
	var Hp, gB, Hq, bi, Hr, m3, gC, Hs, Ht, Hu, gD, m4, m5, m6, m7, m8 int32
	var m9, na, gE, Hv, nb, Hw, Hx, nc, nd, ne, nf, Hy, Hz, HA, HB, cX int32
	var cg, HC, eY, HD, HE, HF, HG, eZ, HH, HI, HJ, HK, ng, HL, HM, HN int32
	var HO, gF, HP, HQ, HR, gG, HS, HT, HU, HV, HW, HX, HY, cY, HZ, nh int32
	var H0, ni, H1, H2, gH, gI, nj, nk, nl, H3, H4, H5, nm, gJ, nn, no int32
	var gK, gL, np, H6, H7, H8, H9, gM, nq, nr, ns, nt, nu, Ia, Ib, Ic int32
	var Id, e0, nv, Ie, If, Ig, Ih, Ii, Ij, cZ, Ik, nw, Il, nx, Im, In int32
	var gN, am, ny, gO, nz, nA, nB, Io, Ip, Iq, nC, gP, nD, nE, c0, Ir int32
	var Is, gQ, e1, nF, nG, It, Iu, Iv, gR, nH, nI, Iw, Ix, aK, nJ, Iy int32
	var Iz, IA, IB, nK, IC, e2, nL, nM, nN, ID, IE, gS, e3, nO, nP, IF int32
	var IG, IH, gT, nQ, nR, nS, II, IJ, c1, IK, nT, IL, nU, IM, IN, gU int32
	var gV, nV, nW, gW, IO, R, IP, IQ, nX, gX, nY, nZ, e4, IR, IS, gY int32
	var e5, n0, n1, IT, IU, IV, gZ, n2, n3, n4, n5, IW, IX, IY, IZ, I0 int32
	var I1, aL, g0, I2, I3, I4, I5, n6, I6, e6, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, g1, ol, om, I7, I8, I9, g2, on int32
	var oo, e7, Ja, Jb, g3, g4, Jc, Jd, op, g5, oq, or, g6, Je, os, Jf int32
	var Jg, Jh, Ji, aM, ot, Jj, ou, Jk, ov, Jl, Jm, an, ow, ox, oy, oz int32
	var Jn, Jo, oA, Jp, oB, oC, e8, oD, Jq, c2, oE, oF, c3, oG, Jr, Js int32
	var Jt, Ju, g7, oH, oI, oJ, Jv, Jw, g8, aN, oK, Jx, Jy, oL, g9, oM int32
	var oN, Jz, JA, c4, oO, oP, JB, JC, JD, ha, oQ, oR, oS, JE, JF, bj int32
	var c5, JG, JH, JI, JJ, oT, oU, c6, e9, oV, fa, JK, JL, hb, JM, JN int32
	var oW, hc, oX, oY, JO, JP, fb, oZ, JQ, c7, o0, o1, o2, o3, JR, JS int32
	var JT, JU, hd, o4, o5, he, hf, JV, JW, JX, JY, x, JZ, J0, J1, J2 int32
	var J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki int32
	var Kj, Kk, hg, o6, o7, Kl, Km, Kn, hh, o8, o9, pa, Ko, Kp, pb, ch int32
	var pc, Kq, pd, fc, fd, S, hi, pe, pf, pg, hj, ph, pi, Kr, pj, bk int32
	var hk, Ks, Kt, Ku, fe, pk, pl, pm, Kv, Kw, Kx, hl, Ky, pn, po, pp int32
	var Kz, KA, KB, KC, hm, pq, pr, ps, pt, hn, pu, pv, c8, pw, px, ff int32
	var KD, KE, ci, fg, py, pz, pA, bl, pB, ao, pC, pD, ho, ap, hp, pE int32
	var KF, KG, hq, hr, pF, KH, KI, KJ, fh, pG, pH, pI, KK, KL, KM, hs int32
	var KN, pJ, KO, KP, KQ, KR, ht, pK, pL, hu, pM, pN, pO, pP, pQ, pR int32
	var KS, KT, pS, K, pT, pU, pV, pW, fi, fj, fk, KU, aq, hv, KV, pX int32
	var KW, KX, hw, KY, KZ, K0, pY, pZ, K1, K2, K3, K4, bm, K5, p0, K6 int32
	var K7, K8, p1, p2, hx, p3, p4, p5, p6, hy, p7, p8, p9, K9, La, qa int32
	var ar, qb, qc, fl, fm, qd, qe, hz, Lb, ad, hA, Lc, qf, Ld, Le, bn int32
	var Lf, hB, Lg, Lh, Li, fn, qg, qh, qi, Lj, Lk, Ll, hC, Lm, qj, qk int32
	var Ln, Lo, Lp, Lq, hD, ql, qm, qn, qo, qp, qq, hE, qr, qs, c9, Lr int32
	var Ls, fo, as, hF, qt, at, qu, qv, hG, au, hH, qw, Lt, Lu, hI, hJ int32
	var qx, Lv, Lw, Lx, fp, qy, qz, qA, Ly, Lz, LA, hK, LB, qB, LC, LD int32
	var LE, LF, hL, qC, qD, hM, qE, qF, qG, qH, qI, qJ, LG, LH, qK, L int32
	var qL, qM, qN, qO, hN, hO, hP, LI, aO, hQ, LJ, qP, LK, LL, hR, LM int32
	var LN, LO, qQ, qR, LP, LQ, LR, LS, bo, LT, qS, LU, LV, LW, qT, qU int32
	var hS, qV, qW, qX, qY, hT, qZ, q0, hU, da, LX, LY, LZ, L0, hV, L3 int32
	var q1, q2, L4, L6, Ma, Mb, hW, q3, q4, hX, db, Mc, Md, Me, Mf, hY int32
	var Mg, q5, q6, Mh, Mi, Mj, Mk, hZ, q7, q8, h0, dc, Ml, Mm, Mn, Mo int32
	var h1, Mp, q9, ra, Mq, Mr, Ms, Mt, h2, rb, rc, h3, dd, Mu, Mv, Mw int32
	var Mx, h4, My, rd, re, Mz, MA, MB, MC, h5, rf, rg, h6, de, MD, ME int32
	var MF, MG, h7, MH, MI, fq, MJ, MK, rh, h8, h9, ML, MM, ri, ia, MN int32
	var MO, fr, rj, MP, MQ, MR, ib, rk, rl, ic, df, MS, MT, MU, MV, id int32
	var MW, MX, rm, ie, rn, MY, ro, rp, rq, MZ, M0, M1, ig, rr, rs, ih int32
	var dg, M2, M3, M4, M5, ii, M6, rt, ru, M7, M8, M9, Na, ij, rv, rw int32
	var ik, dh, Nb, Nc, Nd, Ne, il, Nf, rx, ry, Ng, Nh, Ni, Nj, im, rz int32
	var rA, in, di, Nk, Nl, Nm, Nn, io, No, rB, rC, Np, Nq, Nr, Ns, ip int32
	var rD, rE, rF, iq, dj, ir, Nt, Nu, Nv, Nw, dk, Nx, rG, Ny, Nz, NA int32
	var aP, NB, is, rH, it, rI, rJ, rK, rL, NC, ND, NE, rM, rN, rO, rP int32
	var av, NF, NG, NH, NI, rQ, dl, NJ, NK, NL, NM, iu, NN, NO, dm, rR int32
	var rS, NP, NQ, NR, NS, iv, rT, rU, rV, NT, NU, iw, dn, NV, NW, rW int32
	var ix, rX, rY, iy, iz, iA, NX, NY, NZ, N0, do, N1, rZ, N2, N3, N4 int32
	var aQ, N5, iB, r0, iC, r1, r2, r3, r4, N6, N7, N8, r5, r6, r7, dp int32
	var N9, r8, Oa, Ob, Oc, bp, Od, r9, Oe, Of, Og, sa, sb, sc, sd, se int32
	var aw, Oh, Oi, Oj, Ok, sf, dq, Ol, Om, On, Oo, iD, Op, Oq, dr, sg int32
	var sh, Or, Os, Ot, Ou, iE, si, sj, sk, iF, ds, iG, Ov, Ow, Ox, Oy int32
	var dt, Oz, sl, OA, OB, OC, aR, OD, iH, sm, iI, sn, so, sp, sq, OE int32
	var OF, OG, sr, ss, st, su, ax, OH, OI, OJ, OK, sv, du, OL, OM, ON int32
	var OO, iJ, OP, OQ, dv, sw, sx, OR, OS, OT, OU, iK, sy, sz, iL, dw int32
	var OV, OW, OX, OY, iM, OZ, sA, sB, O0, O1, O2, O3, iN, sC, sD, iO int32
	var dx, O4, O5, O6, O7, iP, O8, O9, sE, iQ, sF, Pa, sG, sH, sI, Pb int32
	var Pc, Pd, iR, sJ, sK, iS, dy, Pe, Pf, Pg, Ph, iT, Pi, Pj, fs, Pk int32
	var Pl, sL, iU, iV, Pm, Pn, sM, iW, Po, Pp, ft, sN, Pq, Pr, Ps, iX int32
	var sO, sP, sQ, Pt, Pu, dz, Pv, sR, Pw, sS, Px, Py, bq, Z, sT, iY int32
	var sU, sV, Pz, PA, sW, sX, sY, sZ, iZ, s0, s1, s2, s3, s4, s5, PB int32
	var br, PC, s6, PD, PE, PF, s7, s8, s9, ta, tb, PG, bs, PH, tc, PI int32
	var PJ, PK, td, te, tf, tg, dA, PL, th, PM, PN, PO, bt, PP, ti, PQ int32
	var PR, PS, tj, tk, tl, tm, dB, PT, tn, PU, PV, PW, bu, PX, to, PY int32
	var PZ, P0, tp, tq, tr, ts, dC, P1, tt, P2, P3, P4, bv, P5, tu, P6 int32
	var P7, P8, tv, tw, tx, P9, Qa, dD, Qb, ty, Qc, tz, Qd, Qe, i0, i1 int32
	var tA, tB, i2, Qf, Qg, dE, Qh, tC, Qi, tD, Qj, Qk, bw, i3, tE, tF int32
	var i4, Ql, Qm, dF, Qn, tG, Qo, tH, Qp, Qq, T, i5, tI, tJ, tK, Qr int32
	var Qs, dG, Qt, tL, Qu, tM, Qv, Qw, aS, i6, tN, tO, i7, i8, i9, Qx int32
	var Qy, ja, tP, tQ, tR, Qz, QA, tS, tT, tU, QB, QC, tV, tW, tX, QD int32
	var QE, tY, tZ, t0, jb, QF, QG, aT, QH, t1, QI, t2, QJ, QK, bx, t3 int32
	var t4, t5, QL, E, t6, jc, t7, t8, t9, ua, QM, QN, QO, QP, ub, uc int32
	var ud, by, ue, jd, QQ, QR, aU, QS, uf, QT, ug, QU, QV, ay, uh, ui int32
	var QW, QX, aV, QY, uj, QZ, uk, Q0, Q1, je, ul, um, un, Q2, uo, up int32
	var uq, jf, ur, us, ut, uu, Q3, uv, Q4, Q5, Q6, Q7, dH, Q8, uw, Q9 int32
	var ux, Ra, Rb, az, jg, uy, uz, uA, Rc, Rd, dI, Re, uB, Rf, uC, Rg int32
	var Rh, bz, uD, uE, jh, uF, uG, uH, uI, uJ, uK, uL, uM, Ri, Rj, dJ int32
	var uN, aa, uO, Rk, Rl, Rm, uP, uQ, dK, fu, Rn, Ro, ae, Rp, Rq, Rr int32
	var Rs, uR, uS, uT, uU, Rt, Ru, uV, Rv, Rw, uW, cj, uX, Rx, Ry, Rz int32
	var uY, uZ, ji, af, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, RL int32
	var dL, RM, u0, RN, RO, RP, aA, RQ, RR, jj, u1, dM, u2, u3, RS, RT int32
	var RU, u4, u5, jk, jl, RV, RW, aW, RX, RY, aX, RZ, u6, R0, u7, R1 int32
	var R2, u8, u9, va, vb, vc, vd, ve, dN, R3, vf, R4, R5, R6, bA, R7 int32
	var vg, R8, R9, Sa, vh, vi, jm, dO, Sb, vj, Sc, Sd, Se, ab, Sf, jn int32
	var Sg, Sh, vk, Si, Sj, vl, Sk, Sl, vm, Sm, Sn, So, vn, vo, vp, dP int32
	var Sp, vq, Sq, Sr, Ss, bB, St, vr, Su, Sv, Sw, vs, vt, vu, dQ, Sx int32
	var vv, Sy, Sz, SA, bC, SB, vw, SC, SD, SE, vx, vy, vz, dR, SF, vA int32
	var SG, SH, SI, bD, SJ, vB, SK, SL, SM, vC, vD, vE, dS, SN, vF, SO int32
	var SP, SQ, bE, SR, vG, SS, ST, SU, vH, vI, vJ, dT, SV, vK, SW, SX int32
	var SY, aY, SZ, S0, jo, vL, vM, S1, S2, S3, vN, vO, vP, dU, S4, vQ int32
	var S5, S6, S7, aZ, S8, S9, jp, vR, vS, Ta, Tb, Tc, vT, vU, vV, Td int32
	var Te, a0, Tf, vW, Tg, vX, Th, Ti, Tj, Tk, vY, vZ, v0, v1, Tl, Tm int32
	var a1, Tn, v2, To, v3, Tp, Tq, Tr, Ts, v4, v5, v6, jq, ac, Tt, Tu int32
	var bF, Tv, Tw, v7, ck, Tx, Ty, v8, v9, wa, wb, wc, wd, j, Tz, TA int32
	var TB, TC, jr, we, wf, js, wg, TD, TE, TF, wh, wi, wj, aB, TG, TH int32
	var ag, TI, TJ, TK, TL, wk, wl, wm, wn, wo, TM, TN, bG, TO, TP, wp int32
	var jt, TQ, TR, bH, wq, wr, ws, ju, wt, wu, wv, TS, TT, jv, TU, TV int32
	var TW, ww, jw, wx, wy, wz, wA, TX, TY, bI, wB, jx, TZ, T1, bJ, wC int32
	var wD, jy, wE, wF, wG, T2, T3, jz, wH, T4, T5, T6, jA, wI, wJ, wK int32
	var wL, wM, T7, T8, ah, T9, Ua, Ub, Uc, wN, wO, wP, wQ, wR, Ud, Ue int32
	var bK, Uf, Ug, wS, jB, Uh, Ui, bL, wT, wU, wV, jC, wW, wX, wY, Uj int32
	var Uk, jD, Ul, Um, Un, jE, wZ, w0, w1, w2, w3, Uo, Up, ai, Uq, Ur int32
	var Us, Ut, w4, w5, w6, w7, w8, Uu, Uv, bM, Uw, Ux, w9, jF, Uy, Uz int32
	var bN, xa, xb, jG, xc, xd, xe, UA, UB, jH, xf, UC, UD, UE, jI, xg int32
	var xh, xi, xj, xk, UF, UG, aj, UH, UI, UJ, UK, xl, xm, xn, xo, xp int32
	var UL, UM, bO, UN, UO, xq, jJ, UP, UQ, bP, xr, xs, xt, jK, xu, xv int32
	var xw, UR, US, jL, xx, UT, UU, UV, jM, xy, xz, xA, xB, xC, dV, UW int32
	var xD, UX, UY, UZ, bQ, U0, xE, U1, U2, U3, xF, xG, xH, xI, dW, U4 int32
	var xJ, U5, U6, U7, a2, U8, U9, jN, xK, xL, Va, Vb, Vc, xM, xN, xO int32
	var xP, dX, Vd, xQ, Ve, Vf, Vg, bR, Vh, xR, Vi, Vj, Vk, xS, xT, xU int32
	var xV, dY, Vl, xW, Vm, Vn, Vo, a3, Vp, Vq, jO, xX, xY, Vr, Vs, Vt int32
	var xZ, x0, x1, x2, dZ, Vu, x3, Vv, Vw, Vx, bS, Vy, x4, Vz, VA, VB int32
	var x5, x6, x7, x8, d0, VC, x9, VD, VE, VF, bT, VG, ya, VH, VI, VJ int32
	var yb, yc, yd, ye, d1, VK, yf, VL, VM, VN, a4, VO, VP, jP, yg, yh int32
	var VQ, VR, VS, yi, yj, yk, yl, d2, VT, ym, VU, VV, VW, bU, VX, yn int32
	var VY, VZ, V0, yo, yp, yq, yr, d3, V1, ys, V2, V3, V4, bV, V5, yt int32
	var V6, V7, V8, yu, yv, yw, yx, d4, V9, yy, Wa, Wb, Wc, bW, Wd, yz int32
	var We, Wf, Wg, yA, yB, yC, yD, aC, Wh, Wi, Wj, Wk, yE, d5, Wl, Wm int32
	var Wn, Wo, jQ, Wp, Wq, d6, yF, yG, Wr, Ws, Wt, Wu, jR, yH, yI, yJ int32
	var yK, Wv, Ww, d7, d8, yL, bX, Wx, Wy, cl, yM, cm, Wz, WA, cn, yN int32
	var yO, yP, yQ, yR, yS, WB, jS, WC, WD, WE, yT, yU, WF, WG, d9, co int32
	var WH, WI, bY, jT, cp, WJ, WK, cq, yV, yW, yX, yY, yZ, y0, WL, WM int32
	var WN, WO, y1, y2, y3, y4, y5, WP, WQ, WR, WS, jU, y6, y7, y8, WT int32
	var WU, a5, y9, WV, WW, WX, WY, za, zb, WZ, fv, zc, zd, ze, zf, zg int32
	var W0, W1, zh, ea, eb, W2, W3, bZ, zi, cr, W4, W5, W6, b0, jV, zj int32
	var zk, zl, zm, zn, zo, W7, W8, cs, zp, zq, W9, Xa, Xb, zr, zs, zt int32
	var zu, ec, zv, fw, Xc, Xd, ak, Xe, Xf, Xg, Xh, zw, zx, zy, zz, zA int32
	var Xi, Xj, jW, a6, Xk, Xl, b1, zB, ct, Xm, Xn, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, Xo, Xp, cu, Xq, Xr, Xs, Xt, zL, zM, zN, jX, zO int32
	var zP, Xu, Xv, a7, zQ, Xw, Xx, Xy, Xz, zR, zS, XA, fx, zT, zU, zV int32
	var zW, zX, XB, XC, zY, ed, ee, XD, XE, b2, zZ, cv, XF, XG, XH, b3 int32
	var jY, z0, z1, z2, z3, z4, z5, XI, XJ, cw, z6, z7, XK, XL, XM, z8 int32
	var z9, Aa, Ab, ef, Ac, fy, XN, XO, al, XP, XQ, XR, XS, Ad, Ae, Af int32
	var Ag, Ah, XT, XU, jZ, a8, XV, XW, b4, Ai, cx, XX, XY, Aj, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, XZ, X0, cy, X1, X2, X3, X4, As, At, Au int32
	var j0, Av, Aw, Ax, eg, X5, X6, X7, X8, j1, X9, Ay, Az, Ya, Yb, Yc int32
	var Yd, j2, AA, AB, AC, j3, a9, j4, Ye, Yf, Yg, Yh, eh, Yi, AD, Yj int32
	var Yk, Yl, aD, Ym, Yn, j5, AE, j6, AF, j7, AG, AH, AI, AJ, Yo, Yp int32
	var Yq, AK, AL, AM, AN, cz, Yr, Ys, cA, Yt, Yu, AO, AP, AQ, AR, Yv int32
	var Yw, cB, Yx, Yy, Yz, AS, AT, YA, YB, ba, YC, AU, YD, AV, YE, YF int32
	var j8, AW, AX, YG, j9, AY, YH, YI, AZ, cC, ka, A0, A1, A2, A3, YJ int32
	var YK, YL, A4, A5, A6, YM, YN, bb, YO, A7, YP, A8, YQ, YR, kb, A9 int32
	var Ba, Bb, Bc, Bd, kc, YS, Be, YT, YU, Bf, Bg, kd, Bh, Bi, Bj, YV int32
	var YW, ei, YX, Bk, YY, Bl, YZ, Y0, aE, ke, Bm, kf, Bn, Bo, Bp, Bq int32
	var Br, Bs, Y1, Bt, Y2, Y3, Bu, Bv, Bw, Bx, Y4, Y5, bc, Y6, By, Y7 int32
	var Bz, Y8, Y9, kg, BA, BB, BC, BD, BE, kh, Za, BF, Zb, Zc, BG, BH int32
	var ki, BI, BJ, kj, ej, Zd, Ze, Zf, Zg, kk, Zh, BK, BL, Zi, Zj, Zk int32
	var Zl, kl, BM, BN, Zm, Zn, bd, BO, Zo, Zp, Zq, Zr, BP, BQ, Zs, fz int32
	var BR, BS, BT, BU, Zt, Zu, km, Zv, Zw, Zx, kn, BV, BW, BX, Zy, Zz int32
	var ek, ZA, BY, ZB, BZ, ZC, ZD, b5, ko, B0, B1, kp, ZE, ZF, B2, B3 int32
	var B4, B5, B6, ZG, ZH, ZI, ZJ, kq, B7, B8, kr, el, ZK, ZL, ZM, ZN int32
	var ks, ZO, B9, Ca, ZP, ZQ, ZR, ZS, kt, Cb, Cc, Cd, ku, U, fA, ZT int32
	var ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1, em, Z2, Ce, Z3, Z4, Z5, aF, Z6 int32
	var Z7, kv, Cf, kw, Cg, kx, Ch, Ci, Cj, Ck, Z8, Z9, aaa, Cl, Cm, Cn int32
	var Co, en, aab, Cp, aac, aad, aae, be, aaf, aag, ky, Cq, Cr, aah, aai, aaj int32
	var Cs, Ct, Cu, Cv, eo, aak, Cw, aal, aam, aan, b6, aao, Cx, aap, aaq, aar int32
	var Cy, Cz, CA, CB, ep, aas, CC, aat, aau, aav, b7, aaw, CD, aax, aay, aaz int32
	var CE, CF, CG, CH, eq, aaA, CI, aaB, aaC, aaD, N, aaE, aaF, aaG, CJ, CK int32
	var aaH, aaI, er, aaJ, CL, aaK, CM, aaL, aaM, bf, kz, CN, CO, kA, aaN, aaO int32
	var es, aaP, CP, aaQ, CQ, aaR, aaS, b8, kB, CR, CS, kC, CT, CU, CV, CW int32
	var CX, aaT, aaU, aaV, kD, kE, CY, aaW, aaX, aaY, CZ, C0, C1, C2, C3, et int32
	var aaZ, C4, aa0, aa1, aa2, b9, aa3, C5, aa4, aa5, aa6, C6, C7, C8, ca, C9 int32
	var Da, aa7, aa8, aa9, Db, Dc, aba, abb, abc, Dd, De, Df, Dg, Dh, fB, fC int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, cD, cE, kF, kG, kH, kI int32
	var kJ, kK, kL, fD, Ds, fE, fF, fG, fH, fI, fJ, fK, fL, Dt, kM, kN int32
	var kO, Du, fM, Dv, Dw, Dx, Dy, V, Dz, DA, DB, u, v, w, DC, DD int32
	var fN, fO, fP, DE, DF, DG, DH, G, H, I, DI, DJ, DK, cb, cc, k int32
	var l, n, DL, cF, s, t, o, p, q, r, O, P, B, C, D, DM int32
	var J, eu, ev, y, z, A, h, i, ew, ex, ey, DN, abd, abe, abf, DO int32
	var DP, DQ, DR, DS, kP, aG, aH, kQ, c, d, e, f, g, fQ, DT, DU int32
	var W, X, Y, aI, aJ, fR, DV, DW, fS, DX, DY, DZ, D0, D1, D2, D3 int32
	var D4, abg, D5, abh, abi, kR, D6, fT, abj, D7, D8, abk, abl, abm, abn, abo int32
	var abp, D9, kS int32
	var abq, abr, kT, abs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ej, Ky, KN, K5, Lm, LB, LT, L3, Mg, Mp, My, MH, MW, M6, Nf, No
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NB, NN, N5, Od, Op, OD, OP, OZ, O8, Pi, PC, PH, PP, PX, P5, RQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R7, Sf, St, SB, SJ, SR, SZ, S8, U0, U8, Vh, Vp, Vy, VG, VO, VX
	_, _, _, _, _, _, _, _, _, _, _, _, _ = V5, Wd, Wp, X9, Ym, Zh, ZO, Z6, aaf, aao, aaw, aaE, aa3
	bg = 0
	Ea = m.G0
	b = Ea - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	Eb = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[3])))
	if kU == bg {
		goto eS
	}
	if kU == l0 {
		kS = bg
		goto aq
	}
	Ec = m.G1
	Ed = m.G6
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	m.Env.PyErr_SetString(m, Ee, Ec+97566)
	a = m.M
	kS = -1
aq:
	m.G0 = b + 272
	return kS
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kV {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV + 1
eT:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[3]))) = l0
	ez = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[4]))) = ez
	cd = 1
	if ez == 0 {
		goto Q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kX + 1
eU:
	kY = m.G1
	kZ = m.Env.PyImport_AddModuleRef(m, kY+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[5]))) = kZ
	if kZ == 0 {
		goto Q
	}
	k0 = m.G1
	k1 = m.Env.PyImport_AddModuleRef(m, k0+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[6]))) = k1
	if k1 == 0 {
		goto Q
	}
	k2 = 0
	fU = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[3])))
	Eg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[5])))
	Eh = m.Env.PyObject_SetAttrString(m, Ef, fU+80526, Eg)
	a = m.M
	if Eh < k2 {
		aG = k2
		aH = cd
		goto m
	}
	Ei = m.G7
	fV = *(*int32)(unsafe.Add(a, uint32(Ei)))
	if fV&-65536 == 51314688 {
		goto ar
	}
	k3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fV)>>(uint(k3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + 41334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fW + 43845
	k4 = b + 64
	Ej = m.Env.PyOS_snprintf(m, k4, int32(200), fW+65154, b+k3)
	a = m.M
	fX = 0
	Ek = m.Env.PyErr_WarnEx(m, fX, k4, int32(1))
	a = m.M
	if fX <= Ek {
		goto ar
	}
	aG = fX
	aH = 1
m:
	kQ = 0
	c = aG
	d = kQ
	e = kQ
	f = aH
	g = kQ
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fQ == 0 {
		goto R
	}
	DT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < DT {
		goto R
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = DU
	if DU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
R:
	W = c
	X = d
	Y = e
	aI = f
	aJ = g
n:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fR == 0 {
		goto S
	}
	DV = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < DV {
		goto S
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = DW
	if DW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
S:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fS == 0 {
		goto T
	}
	DX = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < DX {
		goto T
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = DY
	if DY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
T:
	if X == 0 {
		goto U
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < DZ {
		goto U
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = D0
	if D0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < D1 {
		goto V
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = D2
	if D2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if W == 0 {
		goto W
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < D3 {
		goto W
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = D4
	if D4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	abg = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[3])))
	if D5 == 0 {
		goto eV
	}
	abh = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[4])))
	if aJ^1|base.B2i32(abi == 0) != 0 {
		fT = D5
		goto eW
	}
	kR = m.G1
	Fn4056(m, kR+41329, aI, kR+2134)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[3])))
	if D6 == 0 {
		goto o
	}
	fT = D6
eW:
	abj = m.G1
	*(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[3]))) = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < D7 {
		goto o
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = D8
	if D8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
o:
	abo = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[3])))
	if abp != 0 {
		goto eX
	}
	D9 = -1
eY:
	kS = D9
	goto aq
Q:
	aG = 0
	aH = cd
	goto m
ar:
	fY = 0
	El = m.G1
	k5 = m.Env.PyTuple_New(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[7]))) = k5
	if k5 == fY {
		aG = fY
		aH = cd
		goto m
	}
	fZ = 0
	k6 = m.G1
	k7 = m.Env.PyBytes_FromStringAndSize(m, k6+100125, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[8]))) = k7
	if k7 == fZ {
		aG = fZ
		aH = cd
		goto m
	}
	f0 = 0
	k8 = m.G1
	k9 = m.Env.PyUnicode_FromStringAndSize(m, k8+100125, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[9]))) = k9
	if k9 == f0 {
		aG = f0
		aH = cd
		goto m
	}
	f1 = 0
	Q = m.Env.PyBytes_FromStringAndSize(m, f1, int32(14225))
	a = m.M
	if Q == f1 {
		aG = f1
		aH = cd
		goto m
	}
	cG = Q + 16
	la = 0
	lb = la
	f2 = la
eZ:
	Em = m.G1
	En = int32(*(*uint8)(unsafe.Add(a, uint32(Em+350848+f2))))
	ce = lb
	eA = En | 65280
	bh = f2 + 1
e0:
	if eA&1 == 0 {
		goto e1
	}
	Eo = m.G1
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(Eo+350848+bh))))
	*(*uint8)(unsafe.Add(a, uint32(cG+ce))) = uint8(Ep)
	lc = 1
	eC = ce + lc
	eD = bh + lc
e2:
	if 14225 <= uint32(eC) {
		goto e3
	}
	if eA&512 == 0 {
		lb = eC
		f2 = eD
		goto eZ
	}
	ce = eC
	eA = int32(uint32(eA) >> 1)
	bh = eD
	goto e0
e3:
	if eD != 10300 {
		goto e4
	}
	f7 = 0
	f8 = f7
	eE = f7
	f9 = f7
e5:
	Et = m.G1
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et+348432+eE))))
	lg = Eu & 511
	lh = 0
	eF = m.Env.PyUnicode_DecodeUTF8(m, cG+f8, lg, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	if eF == lh {
		eG = eF
		goto as
	}
	if uint32(f9) < 82 {
		eG = eF
		goto as
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eG = Ev
as:
	if eG != 0 {
		goto e6
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto w
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	aG = 0
	aH = 1
	goto m
e1:
	ld = bh + 2
	Eq = m.G1
	le = Eq + 350848 + bh
	lf = int32(*(*int8)(unsafe.Add(a, uint32(le))))
	f3 = lf & 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(le+1))))
	if lf <= -1 {
		goto e7
	}
	f4 = ld
	eB = cH
	f5 = f3
at:
	f6 = eB + 3
	if f6 == 0 {
		goto e8
	}
	base.MemoryCopy(m, cG+ce, cG+(ce-(f5+eB))+-3, f6)
e8:
	eC = f6 + ce
	eD = f4
	goto e2
e7:
	if !(base.I32_extend8_s(cH) < 0) {
		f4 = ld
		eB = cH & 31
		f5 = cH<<2&384 + f3
		goto at
	}
	Er = m.G1
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(Er+350848+bh+2))))
	f4 = bh + 3
	eB = Es
	f5 = cH<<7&16256 + f3
	goto at
au:
	kP = 0
	c = kP
	d = DS
	e = kP
	f = DO
	g = kP
	goto a
av:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aG = 0
	aH = DR
	goto m
e4:
	abd = m.G1
	abe = m.G6
	abf = *(*int32)(unsafe.Add(a, uint32(abe)))
	m.Env.PyErr_SetString(m, abf, abd+64376)
	a = m.M
	DO = 1
	DP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < DP {
		DS = 0
		goto au
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = DQ
	if DQ != 0 {
		DS = 0
		goto au
	}
	DR = DO
	goto av
e9:
	ga = lk
	eH = -264
fa:
	lm = m.G1
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(lm+350576+eH+264))))
	ln = Ex & 511
	lo = m.Env.PyBytes_FromStringAndSize(m, cG+ga, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lm+871764+eH+2984))) = lo
	if lo != 0 {
		goto fb
	}
	gb = 1
	lp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lp {
		h = gb
		i = 0
		goto b
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lq
	if lq != 0 {
		h = gb
		i = 0
		goto b
	}
	DR = gb
	goto av
e6:
	Ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ew+871764+eE+588))) = eG
	lk = f8 + lg
	ll = f9 + 1
	if ll != 533 {
		f8 = lk
		eE = eE + 4
		f9 = ll
		goto e5
	}
	goto e9
t:
	DN = 0
	c = ew
	d = DN
	e = DN
	f = ex
	g = ey
	goto a
b:
	ew = 0
	ex = h
	ey = i
	goto t
fc:
	ls = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ls {
		goto aw
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lt
	if lt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	gc = 588
fd:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey+871764+gc)))
	EA = m.Env.PyObject_Hash(m, Ez)
	a = m.M
	if EA == -1 {
		goto w
	}
	lu = gc + 4
	if lu != 2984 {
		gc = lu
		goto fd
	}
	cI = -44
	eI = 0
fe:
	if 6 < uint32(eI) {
		goto ff
	}
	EB = m.G1
	abq = int64(*(*int8)(unsafe.Add(a, uint32(EB+361149+eI))))
	kT = abq
ax:
	ED = m.G1
	lv = m.Env.PyLong_FromLongLong(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ED+871764+cI+3028))) = lv
	if lv == 0 {
		goto w
	}
	lw = cI + 4
	if lw != 0 {
		cI = lw
		eI = eI + 1
		goto fe
	}
	EE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = EE
	lx = 1
	cJ = m.Env.PyTuple_Pack(m, lx, b)
	a = m.M
	if cJ == 0 {
		goto fg
	}
	ly = m.G1
	lz = Fn4040(m, 0, ly+710864, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[10]))) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		lC = lz
		goto fh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fi:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[10])))
	lC = EG
fh:
	if lC != 0 {
		goto ay
	}
fg:
	EH = m.Env.PyErr_Occurred(m)
	a = m.M
	if EH == 0 {
		goto ay
	}
	eu = 0
	ev = lx
x:
	y = eu
	z = 0
	A = ev
g:
	c = y
	d = 0
	e = z
	f = A
	g = 1
	goto a
fb:
	lr = eH + 4
	if lr != 0 {
		ga = ga + ln
		eH = lr
		goto fa
	}
	goto fc
ff:
	if cI == -4 {
		kT = 4294967296
		goto ax
	}
	EC = m.G1
	abr = int64(*(*int32)(unsafe.Add(a, uint32(EC+361156+cI+16))))
	kT = abr
	goto ax
ay:
	gd = 0
	EI = m.Env.PyErr_Occurred(m)
	a = m.M
	if EI != 0 {
		J = gd
		goto i
	}
	EJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if EJ != 0 {
		J = gd
		goto i
	}
	lD = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if lD == 0 {
		goto y
	}
	EK = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, EK+90092, int32(9))
	a = m.M
	if cK == 0 {
		goto y
	}
	cL = m.Env.PyObject_GetItem(m, lD, cK)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lE {
		goto az
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lF
	if lF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
az:
	if cL == 0 {
		goto y
	}
	lG = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto aA
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	if lG == -1 {
		goto y
	}
	EL = m.G1
	*(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[11]))) = lG
fj:
	ge = m.G1
	lK = 0
	EO = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[10])))
	lL = Fn4040(m, EO, ge+710952, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[12]))) = lL
	if lL != 0 {
		goto fk
	}
	EP = m.Env.PyErr_Occurred(m)
	a = m.M
	if EP != 0 {
		J = lK
		goto i
	}
fk:
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[13])))
	if ER == 0 {
		goto fl
	}
	lM = 0
	gf = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3])))
	ET = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[14])))
	EU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	EV = m.Env.PyObject_SetAttr(m, ES, ET, EU)
	a = m.M
	if EV < lM {
		J = lM
		goto i
	}
fl:
	gg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gg != 0 {
		goto fm
	}
	eu = 0
	ev = 1
	goto x
i:
	eu = J
	ev = 1
	goto x
y:
	lJ = 1
	EM = m.G1
	*(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[11]))) = lJ
	EN = m.Env.PyErr_Occurred(m)
	a = m.M
	if EN != 0 {
		eu = gd
		ev = lJ
		goto x
	}
	goto fj
fm:
	EW = m.G1
	EX = m.Env.PyDict_GetItemString(m, gg, EW+41334)
	a = m.M
	if EX != 0 {
		goto fn
	}
	lN = 0
	lO = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[3])))
	EZ = m.Env.PyDict_SetItemString(m, gg, lO+41334, EY)
	a = m.M
	if EZ < lN {
		J = lN
		goto i
	}
fn:
	lP = 0
	E0 = Fn4041(m)
	a = m.M
	if E0 < lP {
		J = lP
		goto i
	}
	lQ = 0
	E1 = Fn4042(m)
	a = m.M
	if E1 < lQ {
		J = lQ
		goto i
	}
	lR = 0
	E2 = Fn4043(m)
	a = m.M
	if E2 < lR {
		J = lR
		goto i
	}
	lS = 0
	E3 = Fn4044(m)
	a = m.M
	if E3 < lS {
		J = lS
		goto i
	}
	lT = 0
	E4 = Fn4045(m)
	a = m.M
	if E4 < lT {
		J = lT
		goto i
	}
	lU = 0
	E5 = Fn4046(m)
	a = m.M
	if E5 < lU {
		J = lU
		goto i
	}
	lV = 0
	E6 = Fn4047(m)
	a = m.M
	if E6 < lV {
		J = lV
		goto i
	}
	lW = 0
	E7 = Fn4048(m)
	a = m.M
	if E7 < lW {
		J = lW
		goto i
	}
	lX = 0
	E8 = Fn4049(m)
	a = m.M
	if E8 < lX {
		J = lX
		goto i
	}
	lY = 0
	E9 = Fn4050(m)
	a = m.M
	if E9 < lY {
		J = lY
		goto i
	}
	lZ = 0
	Fa = Fn4051(m)
	a = m.M
	if Fa < lZ {
		J = lZ
		goto i
	}
	l1 = 0
	F = 1
	Fb = Fn4052(m)
	a = m.M
	if l1 <= Fb {
		goto fo
	}
	k = l1
	l = 1
	n = F
c:
	DL = 0
	c = k
	d = DL
	e = DL
	f = l
	g = n
	goto a
h:
	DM = 0
	c = DM
	d = B
	e = DM
	f = C
	g = D
	goto a
k:
	ew = 0
	ex = O
	ey = P
	goto t
d:
	W = 0
	X = o
	Y = p
	aI = q
	aJ = r
	goto n
e:
	o = s
	p = 0
	q = t
	r = 1
	goto d
r:
	s = 0
	t = cF
	goto e
fo:
	eJ = 0
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[16])))
	eK = Fn4053(m, Fd, eJ, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	l2 = 7
	if eK == eJ {
		B = eJ
		C = l2
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	l3 = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[4])))
	Ff = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[16])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, eK)
	a = m.M
	if Fg < 0 {
		O = l2
		P = F
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < l4 {
		goto aB
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = l5
	if l5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aB:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[17])))
	eL = Fn4053(m, Fi, cM, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eL
	l6 = 8
	if eL == cM {
		B = cM
		C = l6
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eL
	l7 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[4])))
	Fk = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[17])))
	Fl = m.Env.PyDict_SetItem(m, Fj, Fk, eL)
	a = m.M
	if Fl < 0 {
		O = l6
		P = F
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < l8 {
		goto aC
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = l9
	if l9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aC:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[18])))
	eM = Fn4053(m, Fn, cN, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	ma = 9
	if eM == cN {
		B = cN
		C = ma
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	mb = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[4])))
	Fp = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[18])))
	Fq = m.Env.PyDict_SetItem(m, Fo, Fp, eM)
	a = m.M
	if Fq < 0 {
		O = ma
		P = F
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mc {
		goto aD
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = md
	if md != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
aD:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[19])))
	eN = Fn4053(m, Fs, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eN
	me = 10
	if eN == cO {
		B = cO
		C = me
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	mf = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[4])))
	Fu = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[19])))
	Fv = m.Env.PyDict_SetItem(m, Ft, Fu, eN)
	a = m.M
	if Fv < 0 {
		O = me
		P = F
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mg = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mg {
		goto aE
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mh
	if mh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
aE:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[20])))
	eP = Fn4053(m, Fx, eO, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	mi = 11
	if eP == eO {
		h = mi
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	mj = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[4])))
	Fz = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[20])))
	FA = m.Env.PyDict_SetItem(m, Fy, Fz, eP)
	a = m.M
	if FA < 0 {
		O = mi
		P = F
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mk = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mk {
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = ml
	if ml != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[21])))
	eR = Fn4053(m, FC, eQ, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	mm = 12
	if eR == eQ {
		h = mm
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	mn = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[4])))
	FE = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[21])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, eR)
	a = m.M
	if FF < 0 {
		O = mm
		P = F
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mo {
		goto aG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = mp
	if mp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
aG:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eS
	cP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4054(m, cP, b+60, b+52, b+48)
	a = m.M
	mq = 15
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[22])))
	gn = Fn4053(m, FH, eS, eS)
	a = m.M
	if gn == eS {
		cQ = mq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	mr = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[4])))
	FJ = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[22])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, gn)
	a = m.M
	if FK < 0 {
		cQ = mq
		goto X
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ms = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ms {
		goto aH
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mt
	if mt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
aH:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[22])))
	gq = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[3])))
	FL = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(FL)+76))
	if mx == mu {
		goto fp
	}
	FM = m.T0[mx].(func(*base.Module, int32, int32, int32) int32)(m, gq, mw, 0)
	a = m.M
	my = FM
fq:
	if 0 <= my {
		goto fr
	}
	cQ = 16
X:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, FS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mA
	FT = m.G3
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	FV = Fn4055(m, cP, FU)
	a = m.M
	if FV == mA {
		mB = cQ
		goto fs
	}
	eT = m.G1
	Fn4056(m, eT+41334, cQ, eT+2134)
	a = m.M
	Fn4057(m, cP, b+56, b+44, b+40)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	FX = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[23])))
	FY = m.G10
	FZ = m.Env.PyDict_SetItem(m, FW, FX, FY)
	a = m.M
	if 0 <= FZ {
		goto ft
	}
	mB = 19
fs:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4058(m, cP, F0, F1, F2)
	a = m.M
	k = 0
	l = mB
	n = F
	goto c
aI:
	cR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4054(m, cR, b+48, b+52, b+60)
	a = m.M
	mD = 22
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[24])))
	mE = 0
	cf = Fn4053(m, Gd, mE, mE)
	a = m.M
	if cf != 0 {
		goto fu
	}
	eU = 0
	cS = mD
Y:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, Go)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	Fn4038(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	Gq = m.G3
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = Fn4055(m, cR, Gr)
	a = m.M
	if Gs == eV {
		mQ = cS
		goto fv
	}
	eW = m.G1
	Fn4056(m, eW+41334, cS, eW+2134)
	a = m.M
	Fn4057(m, cR, b+40, b+44, b+56)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[4])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[25])))
	Gv = m.G10
	Gw = m.Env.PyDict_SetItem(m, Gt, Gu, Gv)
	a = m.M
	if 0 <= Gw {
		goto fw
	}
	mQ = 26
fv:
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4058(m, cR, Gx, Gy, Gz)
	a = m.M
	k = 0
	l = mQ
	n = F
	goto c
ft:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, F6)
	a = m.M
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, F7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mC
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4038(m, F8)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4058(m, cP, F9, Ga, Gb)
	a = m.M
	goto aI
fx:
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4038(m, F3)
	a = m.M
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4038(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4038(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gr
	goto aI
fp:
	FN = m.Env.PyObject_SetAttr(m, gq, mw, int32(0))
	a = m.M
	my = FN
	goto fq
fr:
	mz = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[4])))
	FP = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[23])))
	FQ = m.G9
	FR = m.Env.PyDict_SetItem(m, FO, FP, FQ)
	a = m.M
	if 0 <= FR {
		goto fx
	}
	cQ = 17
	goto X
aJ:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4054(m, cT, b+60, b+52, b+48)
	a = m.M
	mR = 29
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[26])))
	gv = 0
	gw = Fn4053(m, GK, gv, gv)
	a = m.M
	if gw == gv {
		cU = mR
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	mS = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[4])))
	GM = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[26])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, gw)
	a = m.M
	if GN < 0 {
		cU = mR
		goto Z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mT = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mT {
		goto aK
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mU
	if mU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
aK:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mV
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[26])))
	gy = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[3])))
	GO = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if mY == mV {
		goto fy
	}
	GP = m.T0[mY].(func(*base.Module, int32, int32, int32) int32)(m, gy, mX, 0)
	a = m.M
	mZ = GP
fz:
	if 0 <= mZ {
		goto fA
	}
	cU = 30
Z:
	GV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, GV)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	Fn4038(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	GX = m.G3
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = Fn4055(m, cT, GY)
	a = m.M
	if GZ == cV {
		m1 = cU
		goto fB
	}
	eX = m.G1
	Fn4056(m, eX+41334, cU, eX+2134)
	a = m.M
	Fn4057(m, cT, b+56, b+44, b+40)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[4])))
	Ha = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	Hb = m.G10
	Hc = m.Env.PyDict_SetItem(m, G4, Ha, Hb)
	a = m.M
	if 0 <= Hc {
		goto fC
	}
	m1 = 33
fB:
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	He = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4058(m, cT, Hd, He, Hf)
	a = m.M
	k = 0
	l = m1
	n = F
	goto c
fw:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4038(m, GD)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gu
	GE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gu
	GF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	GG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4058(m, cR, GG, GH, GI)
	a = m.M
	goto aJ
fD:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4038(m, GA)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	GB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4038(m, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	GC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4038(m, GC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	goto aJ
fu:
	mF = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[4])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[24])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, cf)
	a = m.M
	if Gg < 0 {
		eU = cf
		cS = mD
		goto Y
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mG {
		goto aL
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mH
	if mH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mI
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[24])))
	gs = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[3])))
	Gh = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(Gh)+76))
	if mL == mI {
		goto fE
	}
	Gi = m.T0[mL].(func(*base.Module, int32, int32, int32) int32)(m, gs, mK, 0)
	a = m.M
	mM = Gi
fF:
	mN = 0
	if mN <= mM {
		goto fG
	}
	eU = mN
	cS = 23
	goto Y
fE:
	Gj = m.Env.PyObject_SetAttr(m, gs, mK, int32(0))
	a = m.M
	mM = Gj
	goto fF
fG:
	mO = 0
	mP = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[4])))
	Gl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[25])))
	Gm = m.G9
	Gn = m.Env.PyDict_SetItem(m, Gk, Gl, Gm)
	a = m.M
	if mO <= Gn {
		goto fD
	}
	eU = mO
	cS = 24
	goto Y
aM:
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4054(m, cW, b+48, b+52, b+60)
	a = m.M
	m2 = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hp
	gB = 36
	Hq = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[29])))
	bi = Fn4053(m, Hq, b+64, 1)
	a = m.M
	if bi != 0 {
		goto fH
	}
	cX = 0
	cg = gB
z:
	HC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, HC)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	HD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	Fn4038(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	HE = m.G3
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	HG = Fn4055(m, cW, HF)
	a = m.M
	if HG == eY {
		ng = cg
		goto fI
	}
	eZ = m.G1
	Fn4056(m, eZ+41334, cg, eZ+2134)
	a = m.M
	Fn4057(m, cW, b+40, b+44, b+56)
	a = m.M
	HH = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[4])))
	HI = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[30])))
	HJ = m.G10
	HK = m.Env.PyDict_SetItem(m, HH, HI, HJ)
	a = m.M
	if 0 <= HK {
		goto fJ
	}
	ng = 40
fI:
	HL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4058(m, cW, HL, HM, HN)
	a = m.M
	k = 0
	l = ng
	n = 1
	goto c
fC:
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, Hj)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, Hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4038(m, Hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gA
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4058(m, cT, Hm, Hn, Ho)
	a = m.M
	goto aM
fK:
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4038(m, Hg)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4038(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4038(m, Hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	goto aM
fy:
	GQ = m.Env.PyObject_SetAttr(m, gy, mX, int32(0))
	a = m.M
	mZ = GQ
	goto fz
fA:
	m0 = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[4])))
	GS = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[27])))
	GT = m.G9
	GU = m.Env.PyDict_SetItem(m, GR, GS, GT)
	a = m.M
	if 0 <= GU {
		goto fK
	}
	cU = 31
	goto Z
aN:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[16])))
	cY = Fn4060(m, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cY != 0 {
		goto fL
	}
	cF = 42
	goto r
fJ:
	HR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4038(m, HR)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	HS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4038(m, HS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	HT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, HT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	HU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4058(m, cW, HU, HV, HW)
	a = m.M
	goto aN
fM:
	HO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4038(m, HO)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	HP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4038(m, HP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4038(m, HQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gF
	goto aN
fH:
	Hr = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[28])))
	gC = Fn4059(m, bi, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	if gC == 0 {
		cX = bi
		cg = gB
		goto z
	}
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[4])))
	Hu = m.Env.PyDict_SetItem(m, Ht, m3, gC)
	a = m.M
	if Hu < 0 {
		cX = bi
		cg = gB
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < m4 {
		goto aO
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = m5
	if m5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < m6 {
		goto aP
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = m7
	if m7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aP:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[28])))
	gE = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[3])))
	Hv = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Hv)+76))
	if nb == m8 {
		goto fN
	}
	Hw = m.T0[nb].(func(*base.Module, int32, int32, int32) int32)(m, gE, na, 0)
	a = m.M
	nc = Hw
fO:
	nd = 0
	if nd <= nc {
		goto fP
	}
	cX = nd
	cg = 37
	goto z
fN:
	Hx = m.Env.PyObject_SetAttr(m, gE, na, int32(0))
	a = m.M
	nc = Hx
	goto fO
fP:
	ne = 0
	nf = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[4])))
	Hz = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[30])))
	HA = m.G9
	HB = m.Env.PyDict_SetItem(m, Hy, Hz, HA)
	a = m.M
	if ne <= HB {
		goto fM
	}
	cX = ne
	cg = 38
	goto z
fL:
	HZ = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[31])))
	H0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(H0)+72))
	if ni == 0 {
		goto fQ
	}
	H1 = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cY, nh)
	a = m.M
	gH = H1
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gH
	if gH != 0 {
		goto fS
	}
	k = 0
	l = 42
	n = 1
	goto c
fQ:
	H2 = m.Env.PyObject_GetAttr(m, cY, nh)
	a = m.M
	gH = H2
	goto fR
fS:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < nj {
		goto aQ
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = nk
	if nk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
aQ:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H5 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[32])))
	nm = Fn4061(m, H4, H5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	if nm == 0 {
		s = nl
		t = 42
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nn = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nn {
		goto aR
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = no
	if no != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
aR:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 1
	np = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[4])))
	H7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[33])))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H9 = m.Env.PyDict_SetItem(m, H6, H7, H8)
	a = m.M
	if !(gK <= H9) {
		k = gK
		l = 42
		n = gL
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nq = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nq {
		goto aS
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nr
	if nr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
aS:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	nt = 43
	nu = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[4])))
	Ib = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[34])))
	Ic = m.G5
	Id = m.Env.PyDict_SetItem(m, Ia, Ib, Ic)
	a = m.M
	if Id < ns {
		h = nt
		i = gL
		goto b
	}
	e0 = 0
	nv = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[4])))
	If = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[32])))
	Ig = m.G5
	Ih = m.Env.PyDict_SetItem(m, Ie, If, Ig)
	a = m.M
	if Ih < e0 {
		c = e0
		d = e0
		e = e0
		f = nt
		g = gL
		goto a
	}
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[16])))
	cZ = Fn4060(m, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	if cZ == 0 {
		cF = 44
		goto r
	}
	Ik = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[31])))
	Il = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Il)+72))
	if nx == 0 {
		goto fT
	}
	Im = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, cZ, nw)
	a = m.M
	gN = Im
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	am = 1
	ny = 44
	if gN == 0 {
		cb = ny
		cc = am
		goto p
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nz {
		goto aT
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nA
	if nA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
aT:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Iq = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[34])))
	nC = Fn4062(m, Ip, Iq)
	a = m.M
	if nC < nB {
		O = ny
		P = am
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nD {
		goto aU
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = nE
	if nE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
aU:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	if nC == c0 {
		goto fV
	}
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[34])))
	gQ = 0
	e1 = Fn4053(m, Is, gQ, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e1
	nF = 45
	if e1 == gQ {
		k = c0
		l = nF
		n = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e1
	nG = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[4])))
	Iu = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[34])))
	Iv = m.Env.PyDict_SetItem(m, It, Iu, e1)
	a = m.M
	if Iv < 0 {
		O = nF
		P = am
		goto k
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nH {
		goto A
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = nI
	if nI == 0 {
		nS = gR
		goto aV
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
fW:
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[17])))
	c1 = Fn4060(m, IJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	if c1 == 0 {
		DJ = c0
		DK = am
		goto aW
	}
	IK = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[35])))
	IL = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(IL)+72))
	if nU == 0 {
		goto fX
	}
	IM = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c1, nT)
	a = m.M
	gU = IM
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gU
	if gU != 0 {
		goto fZ
	}
	cF = 49
	goto r
fT:
	In = m.Env.PyObject_GetAttr(m, cZ, nw)
	a = m.M
	gN = In
	goto fU
p:
	k = 0
	l = cb
	n = cc
	goto c
aV:
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
	goto A
fV:
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[33])))
	aK = Fn4060(m, Ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	nJ = 46
	if aK == 0 {
		k = c0
		l = nJ
		n = am
		goto c
	}
	Iy = m.G9
	if aK == Iy {
		goto aX
	}
	Iz = m.G10
	if aK == Iz {
		goto aX
	}
	IA = m.G5
	if aK != IA {
		goto f0
	}
aX:
	IB = m.G9
	e2 = aK
	nL = base.B2i32(aK != IB)
f1:
	nM = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nM {
		goto aY
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = nN
	if nN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if nL != 0 {
		goto fW
	}
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[32])))
	gS = 0
	e3 = Fn4053(m, IE, gS, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	nO = 47
	if e3 == gS {
		h = nO
		i = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	nP = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[4])))
	IG = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[32])))
	IH = m.Env.PyDict_SetItem(m, IF, IG, e3)
	a = m.M
	if IH < 0 {
		O = nO
		P = am
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nQ {
		goto A
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = nR
	if nR != 0 {
		goto A
	}
	nS = gT
	goto aV
f0:
	nK = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if nK < 0 {
		O = nJ
		P = am
		goto k
	}
	IC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e2 = IC
	nL = base.B2i32(nK == 0)
	goto f1
aW:
	k = DJ
	l = 49
	n = DK
	goto c
fX:
	IN = m.Env.PyObject_GetAttr(m, c1, nT)
	a = m.M
	gU = IN
	goto fY
fZ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nV {
		goto aZ
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nW
	if nW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aZ:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	IO = m.G1
	R = 1
	IP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IQ = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[36])))
	nX = Fn4062(m, IP, IQ)
	a = m.M
	if nX < gW {
		DJ = gW
		DK = R
		goto aW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nY {
		goto a0
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nZ
	if nZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
a0:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	if nX == e4 {
		goto f2
	}
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[37])))
	gY = 0
	e5 = Fn4053(m, IS, gY, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	n0 = 50
	if e5 == gY {
		u = e4
		v = n0
		w = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	n1 = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[4])))
	IU = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[37])))
	IV = m.Env.PyDict_SetItem(m, IT, IU, e5)
	a = m.M
	if IV < 0 {
		O = n0
		P = R
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n2 {
		goto a1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n3
	if n3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
f3:
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[33])))
	aL = Fn4060(m, I1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	g0 = 54
	if aL == 0 {
		G = e4
		H = g0
		I = R
		goto j
	}
	I2 = m.G9
	if aL == I2 {
		goto a2
	}
	I3 = m.G10
	if aL == I3 {
		goto a2
	}
	I4 = m.G5
	if aL != I4 {
		goto f4
	}
a2:
	I5 = m.G9
	e6 = aL
	n7 = base.B2i32(aL != I5)
f5:
	n8 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < n8 {
		goto a3
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n9
	if n9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if n7 != 0 {
		goto f6
	}
	oa = m.G1
	ob = oa + 874780
	oc = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[38])))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od < 1073741824 {
		oi = ob
		oj = oc
		ok = od
		goto a4
	}
	g1 = ob
a5:
	ol = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ol
	om = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[4])))
	I8 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[39])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, ol)
	a = m.M
	if I9 < 0 {
		O = g0
		P = R
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	on = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < on {
		goto a6
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = oo
	if oo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
a6:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[16])))
	g3 = Fn4060(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = 57
	if g3 == e7 {
		u = e7
		v = g4
		w = R
		goto f
	}
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[40])))
	op = m.Env.PyObject_HasAttrWithError(m, g3, Jd)
	a = m.M
	if op == -1 {
		G = e7
		H = g4
		I = R
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oq = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < oq {
		goto a7
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = or
	if or != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
a7:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	if op != 0 {
		goto f7
	}
	Je = m.G10
	os = *(*int32)(unsafe.Add(a, uint32(Je)))
	if 1073741823 < os {
		goto f8
	}
	Jf = m.G10
	*(*int32)(unsafe.Add(a, uint32(Jf))) = os + 1
f8:
	Jg = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jg
aa:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c3
	oG = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[4])))
	Js = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[41])))
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ju = m.Env.PyDict_SetItem(m, Jr, Js, Jt)
	a = m.M
	if Ju < c3 {
		c = c3
		d = c3
		e = c3
		f = g4
		g = R
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oH {
		goto a8
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = oI
	if oI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
a8:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oJ
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[16])))
	g8 = Fn4060(m, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if g8 != 0 {
		goto f9
	}
	s = oJ
	t = 59
	goto e
j:
	DI = 0
	c = DI
	d = DI
	e = G
	f = H
	g = I
	goto a
a9:
	DH = 0
	c = DH
	d = DH
	e = ap
	f = 78
	g = 1
	goto a
ba:
	o = 0
	p = DF
	q = DG
	r = 1
	goto d
B:
	DE = 0
	c = DE
	d = fN
	e = DE
	f = fO
	g = fP
	goto a
bb:
	DD = 0
	c = DD
	d = DD
	e = aq
	f = fj
	g = fi
	goto a
f:
	DC = 0
	c = DC
	d = DC
	e = u
	f = v
	g = w
	goto a
f2:
	n4 = 0
	n5 = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[4])))
	IX = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[37])))
	IY = m.G5
	IZ = m.Env.PyDict_SetItem(m, IW, IX, IY)
	a = m.M
	if n4 <= IZ {
		goto f3
	}
	k = n4
	l = 52
	n = R
	goto c
f4:
	n6 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if n6 < 0 {
		h = g0
		i = R
		goto b
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = I6
	n7 = base.B2i32(n6 == 0)
	goto f5
a4:
	*(*int32)(unsafe.Add(a, uint32(oj))) = ok + 1
	g1 = oi
	goto a5
f6:
	oe = m.G1
	of = oe + 874776
	og = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[42])))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < oh {
		g1 = of
		goto a5
	}
	oi = of
	oj = og
	ok = oh
	goto a4
f7:
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[17])))
	aM = Fn4060(m, Ji)
	a = m.M
	if aM == 0 {
		ot = 0
		c = ot
		d = ot
		e = g6
		f = 58
		g = R
		goto a
	}
	Jj = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[35])))
	Jk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(Jk)+72))
	if ov == 0 {
		goto ga
	}
	Jl = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aM, ou)
	a = m.M
	an = Jl
gb:
	if an != 0 {
		goto gc
	}
	c = 0
	d = aM
	e = g6
	f = 58
	g = R
	goto a
ga:
	Jm = m.Env.PyObject_GetAttr(m, aM, ou)
	a = m.M
	an = Jm
	goto gb
gc:
	ow = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ow {
		goto bc
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ox
	if ox != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bc:
	oy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oy {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = oy + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	oz = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jn
	Jo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[44])))
	oA = 0
	Jp = m.Env.PyObject_VectorcallMethod(m, Jo, b+64, int32(-2147483646), oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jp
	Fn4038(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oB {
		goto bd
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oC
	if oC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e8 == 0 {
		ew = 0
		ex = 58
		ey = R
		goto t
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oD {
		c2 = e8
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = oD + 1
	Jq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = Jq
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c2
	oE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < oE {
		goto aa
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oF
	if oF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto aa
f9:
	aN = 1
	oK = 59
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[45])))
	oL = m.Env.PyObject_HasAttrWithError(m, g8, Jy)
	a = m.M
	if oL == -1 {
		cb = oK
		cc = aN
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oM = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oM {
		goto be
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oN
	if oN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
be:
	Jz = m.G10
	JA = m.G9
	if oL != 0 {
		goto gf
	}
	c4 = Jz
gg:
	oO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oO {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = oO + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	oP = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[4])))
	JC = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[46])))
	JD = m.Env.PyDict_SetItem(m, JB, JC, c4)
	a = m.M
	if JD < 0 {
		O = oK
		P = aN
		goto k
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < oQ {
		goto bf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = oR
	if oR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
bf:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oS
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[34])))
	bj = Fn4060(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	c5 = 60
	if bj == oS {
		h = c5
		i = aN
		goto b
	}
	JG = m.G9
	if bj == JG {
		goto bg
	}
	JH = m.G10
	if bj == JH {
		goto bg
	}
	JI = m.G5
	if bj != JI {
		goto gi
	}
bg:
	JJ = m.G9
	oU = base.B2i32(bj == JJ)
gj:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oU == 0 {
		goto gk
	}
	if 1073741823 < e9 {
		goto bh
	}
	oV = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oV
	if oV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bh:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[34])))
	hb = Fn4060(m, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == fa {
		u = fa
		v = c5
		w = aN
		goto f
	}
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[47])))
	oW = m.Env.PyObject_HasAttrWithError(m, hb, JN)
	a = m.M
	if oW == -1 {
		G = fa
		H = c5
		I = aN
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oX = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < oX {
		goto bi
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = oY
	if oY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bi:
	JO = m.G10
	JP = m.G9
	if oW != 0 {
		goto gl
	}
	fb = JO
gm:
	oZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < oZ {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = oZ + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
ab:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o2
	o3 = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[4])))
	JS = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[48])))
	JT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JU = m.Env.PyDict_SetItem(m, JR, JS, JT)
	a = m.M
	if JU < o2 {
		O = c5
		P = aN
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o4 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < o4 {
		goto bj
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = o5
	if o5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bj:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	hf = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[4])))
	JW = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[49])))
	JX = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[50])))
	JY = m.Env.PyDict_SetItem(m, JV, JW, JX)
	a = m.M
	if he <= JY {
		goto gp
	}
	k = he
	l = 63
	n = aN
	goto c
gf:
	c4 = JA
	goto gg
gi:
	oT = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if oT < 0 {
		h = c5
		i = aN
		goto b
	}
	oU = oT
	goto gj
gk:
	if 1073741823 < e9 {
		c7 = c6
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e9 + 1
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c7 = JQ
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	o0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < o0 {
		goto ab
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = o1
	if o1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	goto ab
gl:
	fb = JP
	goto gm
gp:
	x = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = JZ
	J0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J1
	J2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J2
	abs = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abs
	J3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Kh
	Ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Kj
	Kk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Kk
	hg = Fn4063(m, b+64, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	if hg == 0 {
		cF = 65
		goto r
	}
	o6 = 0
	o7 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[4])))
	Km = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[74])))
	Kn = m.Env.PyDict_SetItem(m, Kl, Km, hg)
	a = m.M
	if !(o6 <= Kn) {
		k = o6
		l = 65
		n = 1
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < o8 {
		goto bk
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = o9
	if o9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bk:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pa
	Ko = m.G54
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kp
	pb = 1
	ch = m.Env.PyTuple_FromArray(m, b+64, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	if ch == 0 {
		o = pa
		p = 0
		q = 75
		r = pb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	pc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pc {
		pd = ch
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = pc + 1
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pd = Kq
gr:
	fc = 1
	fd = 75
	S = Fn4064(m, pd)
	a = m.M
	if S == 0 {
		cb = fd
		cc = fc
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pe = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pe {
		goto bl
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = pf
	if pf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bl:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pg
	hj = Fn4065(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	if hj == pg {
		G = S
		H = fd
		I = fc
		goto j
	}
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[59])))
	Kr = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[75])))
	pj = 0
	bk = Fn4066(m, hj, S, pi, pi, Kr, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	if bk == pj {
		G = S
		H = fd
		I = fc
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == hk {
		fe = hk
		goto gs
	}
	Ks = m.G1
	Kt = m.Env.PyDict_SetItemString(m, bk, Ks+80962, hk)
	a = m.M
	if Kt < 0 {
		G = S
		H = fd
		I = fc
		goto j
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = Ku
gs:
	pk = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < pk {
		goto bm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = pl
	if pl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
bm:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kx = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[59])))
	hl = Fn4067(m, Kw, Kx, S, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	if hl == 0 {
		o = pm
		p = S
		q = 75
		r = 1
		goto d
	}
	Ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	pn = 0
	po = 1
	pp = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[4])))
	KA = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[59])))
	KB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KC = m.Env.PyDict_SetItem(m, Kz, KA, KB)
	a = m.M
	if !(pn <= KC) {
		c = pn
		d = 0
		e = S
		f = 75
		g = po
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pq {
		goto bn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pr
	if pr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ps = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ps {
		goto bo
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pt
	if pt != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pu = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pu {
		goto bp
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = pv
	if pv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bp:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c8
	pw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pw {
		goto bq
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = px
	if px != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	ff = 78
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[59])))
	ci = Fn4060(m, KE)
	a = m.M
	if ci == 0 {
		k = c8
		l = ff
		n = po
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	fg = 1
	py = m.Env.PyTuple_FromArray(m, b+64, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = py
	if py == 0 {
		c = c8
		d = 0
		e = ci
		f = ff
		g = fg
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pz {
		goto br
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pA
	if pA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
br:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pB {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pB + 1
gt:
	ao = Fn4064(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	if ao == 0 {
		c = c8
		d = 0
		e = bl
		f = ff
		g = fg
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pC {
		goto bs
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pD
	if pD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bs:
	ho = 0
	ap = Fn4065(m, ao)
	a = m.M
	if ap == ho {
		c = c8
		d = ho
		e = ho
		f = ff
		g = fg
		goto a
	}
	hp = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[73])))
	KF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[75])))
	KG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[76])))
	hq = Fn4066(m, ap, ao, pE, pE, KF, KG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	if hq == 0 {
		o = 0
		p = ap
		q = 78
		r = 1
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao == hr {
		fh = hr
		goto bt
	}
	pF = 0
	KH = m.G1
	KI = m.Env.PyDict_SetItemString(m, hq, KH+80962, hr)
	a = m.M
	if pF <= KI {
		goto gu
	}
	c = pF
	d = 0
	e = ap
	f = 78
	g = 1
	goto a
bt:
	pG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < pG {
		goto bu
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pH
	if pH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bu:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pI
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[73])))
	KM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hs = Fn4067(m, ap, KL, ao, KM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	if hs == pI {
		goto a9
	}
	KN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	pJ = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[4])))
	KP = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[73])))
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KR = m.Env.PyDict_SetItem(m, KO, KP, KQ)
	a = m.M
	if KR < 0 {
		goto a9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pK = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < pK {
		goto bv
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = pL
	if pL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pM = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < pM {
		goto bw
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pN
	if pN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pO {
		goto bx
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pP
	if pP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bx:
	pQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pQ {
		goto by
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pR
	if pR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
by:
	KS = m.G54
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KT
	pS = 1
	K = m.Env.PyTuple_FromArray(m, b+64, pS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K != 0 {
		goto gv
	}
	k = 0
	l = 81
	n = pS
	goto c
gu:
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = KJ
	goto bt
gv:
	pT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pT {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = pT + 1
gw:
	pU = Fn4064(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pU
	if pU == 0 {
		DF = K
		DG = 81
		goto ba
	}
	pV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pV {
		goto bz
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pW
	if pW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bz:
	fi = 1
	fj = 81
	fk = 0
	KU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn4065(m, KU)
	a = m.M
	if aq == fk {
		fN = fk
		fO = fj
		fP = fi
		goto B
	}
	hv = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[60])))
	KW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[75])))
	KX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[77])))
	hw = Fn4066(m, aq, KV, pX, pX, KW, KX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	if hw == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	KY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KY == K {
		goto gx
	}
	KZ = m.G1
	K0 = m.Env.PyDict_SetItemString(m, hw, KZ+80962, K)
	a = m.M
	if K0 < 0 {
		goto bb
	}
gx:
	pY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pY {
		goto bA
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pZ
	if pZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bA:
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[60])))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = Fn4067(m, aq, K2, K3, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if bm == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	K5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	p0 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[4])))
	K7 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[60])))
	K8 = m.Env.PyDict_SetItem(m, K6, K7, bm)
	a = m.M
	if K8 < 0 {
		goto bb
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p1 {
		goto bB
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p2
	if p2 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p3 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < p3 {
		goto bC
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = p4
	if p4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p5 {
		goto bD
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p6
	if p6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < p7 {
		goto bE
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = p8
	if p8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bE:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p9
	K9 = m.G54
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = La
	qa = 1
	ar = m.Env.PyTuple_FromArray(m, b+64, qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	if ar == 0 {
		o = p9
		p = 0
		q = 86
		r = qa
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qb {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qb + 1
gy:
	qc = Fn4064(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qc
	fl = 1
	fm = 86
	if qc == 0 {
		u = ar
		v = fm
		w = fl
		goto f
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qd {
		goto bF
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qe
	if qe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	hz = 0
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn4065(m, Lb)
	a = m.M
	if ad == hz {
		fN = hz
		fO = fm
		fP = fl
		goto B
	}
	hA = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[78])))
	Ld = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[75])))
	Le = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[79])))
	bn = Fn4066(m, ad, Lc, qf, qf, Ld, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	if bn == 0 {
		c = 0
		d = hz
		e = ad
		f = fm
		g = fl
		goto a
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Lf == hB {
		fn = hB
		goto gz
	}
	Lg = m.G1
	Lh = m.Env.PyDict_SetItemString(m, bn, Lg+80962, hB)
	a = m.M
	if Lh < 0 {
		G = ad
		H = fm
		I = fl
		goto j
	}
	Li = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = Li
gz:
	qg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < qg {
		goto bG
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = qh
	if qh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bG:
	qi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qi
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[78])))
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hC = Fn4067(m, ad, Lk, Ll, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		o = qi
		p = ad
		q = 86
		r = 1
		goto d
	}
	Lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	qj = 0
	qk = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[4])))
	Lo = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[78])))
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lq = m.Env.PyDict_SetItem(m, Ln, Lo, Lp)
	a = m.M
	if !(qj <= Lq) {
		c = qj
		d = 0
		e = ad
		f = 86
		g = 1
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ql = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ql {
		goto bH
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qm
	if qm != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qn {
		goto bI
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qo
	if qo != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qp {
		goto bJ
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qq
	if qq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bJ:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qr {
		goto bK
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qs
	if qs != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bK:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	Lr = m.G18
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ls
	fo = 1
	as = m.Env.PyTuple_FromArray(m, b+64, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	hF = 89
	if as == c9 {
		k = c9
		l = hF
		n = fo
		goto c
	}
	qt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qt {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = qt + 1
gA:
	at = Fn4064(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if at == 0 {
		c = c9
		d = 0
		e = as
		f = hF
		g = fo
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qu {
		goto bL
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qv
	if qv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bL:
	hG = 0
	au = Fn4065(m, at)
	a = m.M
	if au == hG {
		c = c9
		d = hG
		e = hG
		f = hF
		g = fo
		goto a
	}
	hH = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[80])))
	Lt = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[75])))
	Lu = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[81])))
	hI = Fn4066(m, au, at, qw, qw, Lt, Lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		o = 0
		p = au
		q = 89
		r = 1
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == hJ {
		fp = hJ
		goto bM
	}
	qx = 0
	Lv = m.G1
	Lw = m.Env.PyDict_SetItemString(m, hI, Lv+80962, hJ)
	a = m.M
	if qx <= Lw {
		goto gB
	}
	c = qx
	d = 0
	e = au
	f = 89
	g = 1
	goto a
bM:
	qy = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < qy {
		goto bN
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = qz
	if qz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bN:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qA
	Ly = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[80])))
	LA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = Fn4067(m, au, Lz, at, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	if hK == qA {
		goto bO
	}
	LB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hK)
	a = m.M
	qB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[4])))
	LD = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[80])))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LF = m.Env.PyDict_SetItem(m, LC, LD, LE)
	a = m.M
	if LF < 0 {
		goto bO
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qC = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qC {
		goto bP
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qD
	if qD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qE = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < qE {
		goto bQ
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = qF
	if qF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qG {
		goto bR
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qH
	if qH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bR:
	qI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qI {
		goto bS
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qJ
	if qJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bS:
	LG = m.G18
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LH
	qK = 1
	L = m.Env.PyTuple_FromArray(m, b+64, qK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L != 0 {
		goto gC
	}
	k = 0
	l = 93
	n = qK
	goto c
gB:
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = Lx
	goto bM
bO:
	DB = 0
	c = DB
	d = DB
	e = au
	f = 89
	g = 1
	goto a
gC:
	qL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qL {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = qL + 1
gD:
	qM = Fn4064(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qM
	if qM == 0 {
		DF = L
		DG = 93
		goto ba
	}
	qN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qN {
		goto bT
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qO
	if qO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bT:
	hN = 1
	hO = 93
	hP = 0
	LI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = Fn4065(m, LI)
	a = m.M
	if aO == hP {
		B = hP
		C = hO
		D = hN
		goto h
	}
	hQ = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[82])))
	LK = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[75])))
	LL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[83])))
	hR = Fn4066(m, aO, LJ, qP, qP, LK, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	if hR == 0 {
		goto bU
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if LM == L {
		goto gE
	}
	LN = m.G1
	LO = m.Env.PyDict_SetItemString(m, hR, LN+80962, L)
	a = m.M
	if LO < 0 {
		goto bV
	}
gE:
	qQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qQ {
		goto bW
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qR
	if qR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bW:
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[82])))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn4067(m, aO, LQ, LR, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bo == 0 {
		goto bU
	}
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qS = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[4])))
	LV = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[82])))
	LW = m.Env.PyDict_SetItem(m, LU, LV, bo)
	a = m.M
	if LW < 0 {
		goto bV
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qT {
		goto bX
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qU
	if qU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qV = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < qV {
		goto bY
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = qW
	if qW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qX {
		goto bZ
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qY
	if qY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bZ:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qZ {
		goto b0
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q0
	if q0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b0:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	da = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[84])))
	LY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[75])))
	LZ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	L0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	hV = Fn4068(m, da+710000, LX, hU, LY, LZ, L0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	if hV != 0 {
		goto gF
	}
	s = hU
	t = 98
	goto e
bU:
	c = 0
	d = hP
	e = aO
	f = hO
	g = hN
	goto a
bV:
	DA = 0
	c = DA
	d = DA
	e = aO
	f = hO
	g = hN
	goto a
gF:
	L3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	q1 = 0
	q2 = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[4])))
	L6 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[84])))
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mb = m.Env.PyDict_SetItem(m, L4, L6, Ma)
	a = m.M
	if !(q1 <= Mb) {
		k = q1
		l = 98
		n = 1
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q3 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q3 {
		goto b1
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = q4
	if q4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
b1:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	db = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[86])))
	Md = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[75])))
	Me = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	Mf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[87])))
	hY = Fn4068(m, db+710016, Mc, hX, Md, Me, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	if hY == 0 {
		s = hX
		t = 118
		goto e
	}
	Mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	q5 = 0
	q6 = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[4])))
	Mi = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[86])))
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mk = m.Env.PyDict_SetItem(m, Mh, Mi, Mj)
	a = m.M
	if !(q5 <= Mk) {
		k = q5
		l = 118
		n = 1
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < q7 {
		goto b2
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = q8
	if q8 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b2:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	dc = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[88])))
	Mm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	Mn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[4])))
	Mo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[89])))
	h1 = Fn4068(m, dc+710032, Ml, h0, Mm, Mn, Mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		s = h0
		t = 137
		goto e
	}
	Mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	q9 = 0
	ra = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[4])))
	Mr = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[88])))
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mt = m.Env.PyDict_SetItem(m, Mq, Mr, Ms)
	a = m.M
	if !(q9 <= Mt) {
		k = q9
		l = 137
		n = 1
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rb = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < rb {
		goto b3
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = rc
	if rc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
b3:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h3
	dd = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[90])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[75])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[4])))
	Mx = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	h4 = Fn4068(m, dd+710048, Mu, h3, Mv, Mw, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if h4 == 0 {
		s = h3
		t = 178
		goto e
	}
	My = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h4)
	a = m.M
	rd = 0
	re = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[4])))
	MA = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[90])))
	MB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MC = m.Env.PyDict_SetItem(m, Mz, MA, MB)
	a = m.M
	if !(rd <= MC) {
		k = rd
		l = 178
		n = 1
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rf = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < rf {
		goto b4
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = rg
	if rg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
b4:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	de = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[92])))
	ME = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[75])))
	MF = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[4])))
	MG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[93])))
	h7 = Fn4068(m, de+710064, MD, h6, ME, MF, MG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		s = h6
		t = 229
		goto e
	}
	MH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	MI = m.G1
	fq = 0
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MK = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[94])))
	rh = m.Env.PyObject_CallObject(m, MK, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MJ)+56)) = rh
	h8 = 1
	h9 = 229
	if rh == fq {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[39])))
	ri = Fn4060(m, MM)
	a = m.M
	if ri == 0 {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MN = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	*(*int32)(unsafe.Add(a, uint32(MN)+8)) = ri
	MO = m.G2
	*(*int32)(unsafe.Add(a, uint32(ia)+72)) = MO + 2129
	fr = 0
	rj = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[4])))
	MQ = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[92])))
	MR = m.Env.PyDict_SetItem(m, MP, MQ, ia)
	a = m.M
	if MR < fr {
		c = fr
		d = fr
		e = fr
		f = h9
		g = h8
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rk = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rk {
		goto b5
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rl
	if rl != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
b5:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	df = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[51])))
	MT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[75])))
	MU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[4])))
	MV = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[95])))
	id = Fn4068(m, df+710080, MS, ic, MT, MU, MV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		s = ic
		t = 249
		goto e
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	MX = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(rm)+64)) = ie
	rn = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rn {
		ro = rm
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = rn + 1
	MY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = MY
gG:
	rp = 0
	rq = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[4])))
	M0 = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[51])))
	M1 = m.Env.PyDict_SetItem(m, MZ, M0, ro)
	a = m.M
	if !(rp <= M1) {
		k = rp
		l = 249
		n = 1
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rr = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rr {
		goto b6
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = rs
	if rs != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
b6:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	dg = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[97])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[75])))
	M4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[4])))
	M5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[98])))
	ii = Fn4068(m, dg+710096, M2, ih, M3, M4, M5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	if ii == 0 {
		s = ih
		t = 259
		goto e
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	rt = 0
	ru = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[4])))
	M8 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[97])))
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Na = m.Env.PyDict_SetItem(m, M7, M8, M9)
	a = m.M
	if !(rt <= Na) {
		k = rt
		l = 259
		n = 1
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < rv {
		goto b7
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = rw
	if rw != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
b7:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	dh = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[99])))
	Nc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[75])))
	Nd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[4])))
	Ne = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[100])))
	il = Fn4068(m, dh+710112, Nb, ik, Nc, Nd, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = il
	if il == 0 {
		s = ik
		t = 277
		goto e
	}
	Nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	rx = 0
	ry = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[4])))
	Nh = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[99])))
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nj = m.Env.PyDict_SetItem(m, Ng, Nh, Ni)
	a = m.M
	if !(rx <= Nj) {
		k = rx
		l = 277
		n = 1
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rz = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < rz {
		goto b8
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rA
	if rA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
b8:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	di = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[101])))
	Nl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[75])))
	Nm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[4])))
	Nn = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[102])))
	io = Fn4068(m, di+710128, Nk, in, Nl, Nm, Nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io == 0 {
		s = in
		t = 280
		goto e
	}
	No = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	rB = 0
	rC = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[4])))
	Nq = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[101])))
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ns = m.Env.PyDict_SetItem(m, Np, Nq, Nr)
	a = m.M
	if !(rB <= Ns) {
		k = rB
		l = 280
		n = 1
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < rD {
		goto b9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = rE
	if rE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
b9:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rF
	iq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq == 0 {
		s = rF
		t = 283
		goto e
	}
	dj = 1
	ir = 283
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[103])))
	Nv = m.G9
	Nw = m.Env.PyDict_SetItem(m, iq, Nu, Nv)
	a = m.M
	if Nw < 0 {
		h = ir
		i = dj
		goto b
	}
	dk = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[52])))
	rG = 0
	Ny = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[75])))
	Nz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[4])))
	NA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	aP = Fn4068(m, dk+710144, Nx, rG, Ny, Nz, NA)
	a = m.M
	if aP == rG {
		h = ir
		i = dj
		goto b
	}
	NB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aP)+68)) = is
	rH = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < rH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = rH + 1
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rI = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < rI {
		goto ac
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = rJ
	if rJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ac:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rK
	rL = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[4])))
	ND = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[52])))
	NE = m.Env.PyDict_SetItem(m, NC, ND, aP)
	a = m.M
	if !(rK <= NE) {
		rM = 0
		c = rM
		d = rM
		e = aP
		f = ir
		g = dj
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < rN {
		goto ca
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rO
	if rO != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ca:
	rP = 355
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		cb = rP
		cc = dj
		goto p
	}
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[103])))
	NH = m.G9
	NI = m.Env.PyDict_SetItem(m, av, NG, NH)
	a = m.M
	if NI < 0 {
		G = av
		H = rP
		I = dj
		goto j
	}
	rQ = 0
	dl = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[53])))
	NK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[75])))
	NL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[4])))
	NM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[105])))
	iu = Fn4068(m, dl+710160, NJ, rQ, NK, NL, NM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	if iu == 0 {
		o = rQ
		p = av
		q = 355
		r = 1
		goto d
	}
	NN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(NO)+68)) = av
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
	if dm == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	rR = 0
	rS = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[4])))
	NQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[53])))
	NR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NS = m.Env.PyDict_SetItem(m, NP, NQ, NR)
	a = m.M
	if !(rR <= NS) {
		k = rR
		l = 355
		n = 1
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < rT {
		goto cb
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rU
	if rU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cb:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[16])))
	iw = Fn4060(m, NU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iw
	if iw == 0 {
		s = rV
		t = 381
		goto e
	}
	dn = 1
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[106])))
	rW = m.Env.PyObject_HasAttrWithError(m, iw, NW)
	a = m.M
	if rW == -1 {
		k = 0
		l = 381
		n = dn
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rX {
		goto cc
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rY
	if rY != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cc:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iy
	if rW == iy {
		goto gH
	}
	iz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	if iz != 0 {
		goto gI
	}
	s = iy
	t = 382
	goto e
l:
	Dz = 0
	y = Dz
	z = Dz
	A = V
	goto g
u:
	se = 409
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		cb = se
		cc = dn
		goto p
	}
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[103])))
	Oj = m.G9
	Ok = m.Env.PyDict_SetItem(m, aw, Oi, Oj)
	a = m.M
	if Ok < 0 {
		G = aw
		H = se
		I = dn
		goto j
	}
	sf = 0
	dq = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[54])))
	Om = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[75])))
	On = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	Oo = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[107])))
	iD = Fn4068(m, dq+710208, Ol, sf, Om, On, Oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	if iD != 0 {
		goto gJ
	}
	o = sf
	p = aw
	q = 409
	r = 1
	goto d
cd:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	goto u
gH:
	r7 = 406
	dp = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[108])))
	r8 = 0
	Oa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[75])))
	Ob = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[4])))
	Oc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[109])))
	bp = Fn4068(m, dp+710192, N9, r8, Oa, Ob, Oc)
	a = m.M
	if bp == r8 {
		h = r7
		i = dn
		goto b
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	r9 = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[4])))
	Of = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[108])))
	Og = m.Env.PyDict_SetItem(m, Oe, Of, bp)
	a = m.M
	if 0 <= Og {
		goto gK
	}
	sa = 0
	c = sa
	d = sa
	e = bp
	f = r7
	g = dn
	goto a
gI:
	iA = 382
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[103])))
	NZ = m.G9
	N0 = m.Env.PyDict_SetItem(m, iz, NY, NZ)
	a = m.M
	if N0 < 0 {
		V = iA
		goto l
	}
	do = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[108])))
	rZ = 0
	N2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[75])))
	N3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[4])))
	N4 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[110])))
	aQ = Fn4068(m, do+710176, N1, rZ, N2, N3, N4)
	a = m.M
	if aQ == rZ {
		V = iA
		goto l
	}
	N5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = iB
	r0 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < r0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = r0 + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < r1 {
		goto ae
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = r2
	if r2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
ae:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r3
	r4 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[4])))
	N7 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[108])))
	N8 = m.Env.PyDict_SetItem(m, N6, N7, aQ)
	a = m.M
	if !(r3 <= N8) {
		y = 0
		z = aQ
		A = iA
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < r5 {
		goto u
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r6
	if r6 == 0 {
		sd = aQ
		goto cd
	}
	goto u
gK:
	sb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sb {
		goto u
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sc
	if sc != 0 {
		goto u
	}
	sd = bp
	goto cd
gJ:
	Op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Oq)+68)) = aw
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	if dr == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	sg = 0
	sh = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[4])))
	Os = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[54])))
	Ot = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ou = m.Env.PyDict_SetItem(m, Or, Os, Ot)
	a = m.M
	if !(sg <= Ou) {
		k = sg
		l = 409
		n = 1
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	si = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < si {
		goto ce
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = sj
	if sj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
ce:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sk
	iF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	if iF == 0 {
		s = sk
		t = 475
		goto e
	}
	ds = 1
	iG = 475
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[103])))
	Ox = m.G9
	Oy = m.Env.PyDict_SetItem(m, iF, Ow, Ox)
	a = m.M
	if Oy < 0 {
		h = iG
		i = ds
		goto b
	}
	dt = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[55])))
	sl = 0
	OA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
	OB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[4])))
	OC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[111])))
	aR = Fn4068(m, dt+710224, Oz, sl, OA, OB, OC)
	a = m.M
	if aR == sl {
		h = iG
		i = ds
		goto b
	}
	OD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = iH
	sm = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < sm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = sm + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sn = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < sn {
		goto ag
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = so
	if so != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ag:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sp
	sq = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[4])))
	OF = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[55])))
	OG = m.Env.PyDict_SetItem(m, OE, OF, aR)
	a = m.M
	if !(sp <= OG) {
		sr = 0
		c = sr
		d = sr
		e = aR
		f = iG
		g = ds
		goto a
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ss {
		goto cf
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = st
	if st != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	su = 493
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		cb = su
		cc = ds
		goto p
	}
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[103])))
	OJ = m.G9
	OK = m.Env.PyDict_SetItem(m, ax, OI, OJ)
	a = m.M
	if OK < 0 {
		G = ax
		H = su
		I = ds
		goto j
	}
	sv = 0
	du = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[112])))
	OM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[75])))
	ON = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[4])))
	OO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[113])))
	iJ = Fn4068(m, du+710240, OL, sv, OM, ON, OO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		o = sv
		p = ax
		q = 493
		r = 1
		goto d
	}
	OP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iJ)
	a = m.M
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(OQ)+68)) = ax
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dv {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv + 1
	if dv == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	sw = 0
	sx = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[4])))
	OS = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[112])))
	OT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OU = m.Env.PyDict_SetItem(m, OR, OS, OT)
	a = m.M
	if !(sw <= OU) {
		k = sw
		l = 493
		n = 1
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sy = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < sy {
		goto cg
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = sz
	if sz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cg:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	dw = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[69])))
	OW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[75])))
	OX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[4])))
	OY = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	iM = Fn4068(m, dw+710256, OV, iL, OW, OX, OY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	if iM == 0 {
		s = iL
		t = 533
		goto e
	}
	OZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	sA = 0
	sB = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[4])))
	O1 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[69])))
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O3 = m.Env.PyDict_SetItem(m, O0, O1, O2)
	a = m.M
	if !(sA <= O3) {
		k = sA
		l = 533
		n = 1
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < sC {
		goto ch
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = sD
	if sD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ch:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	dx = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[115])))
	O5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[75])))
	O6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[4])))
	O7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[116])))
	iP = Fn4068(m, dx+710272, O4, iO, O5, O6, O7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	if iP == 0 {
		s = iO
		t = 545
		goto e
	}
	O8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	O9 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(sE)+64)) = iQ
	sF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < sF {
		sG = sE
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = sF + 1
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sG = Pa
gL:
	sH = 0
	sI = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[4])))
	Pc = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[115])))
	Pd = m.Env.PyDict_SetItem(m, Pb, Pc, sG)
	a = m.M
	if !(sH <= Pd) {
		k = sH
		l = 545
		n = 1
		goto c
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sJ {
		goto ci
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = sK
	if sK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ci:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iS
	dy = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[56])))
	Pf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	Pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[4])))
	Ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[118])))
	iT = Fn4068(m, dy+710288, Pe, iS, Pf, Pg, Ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == 0 {
		s = iS
		t = 611
		goto e
	}
	Pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Pj = m.G1
	fs = 0
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pl = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[94])))
	sL = m.Env.PyObject_CallObject(m, Pl, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Pk)+56)) = sL
	iU = 1
	iV = 611
	if sL == fs {
		B = fs
		C = iV
		D = iU
		goto h
	}
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[112])))
	sM = Fn4060(m, Pn)
	a = m.M
	if sM == 0 {
		B = fs
		C = iV
		D = iU
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Po = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	*(*int32)(unsafe.Add(a, uint32(Po)+8)) = sM
	Pp = m.G2
	*(*int32)(unsafe.Add(a, uint32(iW)+72)) = Pp + 2130
	ft = 0
	sN = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[4])))
	Pr = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[56])))
	Ps = m.Env.PyDict_SetItem(m, Pq, Pr, iW)
	a = m.M
	if Ps < ft {
		c = ft
		d = ft
		e = ft
		f = iV
		g = iU
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sO = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < sO {
		goto cj
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = sP
	if sP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cj:
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sQ
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[16])))
	dz = Fn4060(m, Pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dz
	if dz == 0 {
		s = sQ
		t = 659
		goto e
	}
	Pv = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[119])))
	Pw = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Pw)+72))
	if sS == 0 {
		goto gM
	}
	Px = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, dz, sR)
	a = m.M
	bq = Px
gN:
	Z = 1
	sT = 659
	if bq == 0 {
		cb = sT
		cc = Z
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sU = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < sU {
		goto ck
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = sV
	if sV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[120])))
	sW = m.Env.PyObject_HasAttrWithError(m, bq, PA)
	a = m.M
	if sW != -1 {
		goto gO
	}
	sX = 0
	c = sX
	d = sX
	e = bq
	f = sT
	g = Z
	goto a
gM:
	Py = m.Env.PyObject_GetAttr(m, dz, sR)
	a = m.M
	bq = Py
	goto gN
gO:
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cl
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cl:
	iZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[4])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[75])))
	s2 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[121])))
	if sW == 0 {
		goto gP
	}
	s3 = 660
	s4 = m.G1
	s5 = 0
	PB = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[122])))
	br = Fn4068(m, s4+710304, s2, s5, s1, s0, PB)
	a = m.M
	if br == s5 {
		h = s3
		i = Z
		goto b
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	s6 = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[4])))
	PE = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[121])))
	PF = m.Env.PyDict_SetItem(m, PD, PE, br)
	a = m.M
	if PF < 0 {
		Dw = br
		Dx = s3
		goto cm
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s7 {
		goto C
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = s8
	if s8 == 0 {
		tf = br
		goto cn
	}
C:
	tg = 669
	dA = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[123])))
	th = 0
	PM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[75])))
	PN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[4])))
	PO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[124])))
	bt = Fn4068(m, dA+710336, PL, th, PM, PN, PO)
	a = m.M
	if bt == th {
		h = tg
		i = Z
		goto b
	}
	PP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	ti = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[4])))
	PR = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[123])))
	PS = m.Env.PyDict_SetItem(m, PQ, PR, bt)
	a = m.M
	if 0 <= PS {
		goto gQ
	}
	tj = 0
	c = tj
	d = tj
	e = bt
	f = tg
	g = Z
	goto a
cm:
	Dy = 0
	c = Dy
	d = Dy
	e = Dw
	f = Dx
	g = Z
	goto a
cn:
	m.Env.X_Py_Dealloc(m, tf)
	a = m.M
	goto C
gP:
	s9 = 665
	ta = m.G1
	tb = 0
	PG = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[125])))
	bs = Fn4068(m, ta+710320, s2, tb, s1, s0, PG)
	a = m.M
	if bs == tb {
		h = s9
		i = Z
		goto b
	}
	PH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	tc = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[4])))
	PJ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[121])))
	PK = m.Env.PyDict_SetItem(m, PI, PJ, bs)
	a = m.M
	if PK < 0 {
		Dw = bs
		Dx = s9
		goto cm
	}
	td = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < td {
		goto C
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = te
	if te != 0 {
		goto C
	}
	tf = bs
	goto cn
gQ:
	tk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tk {
		goto co
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tl
	if tl != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
co:
	tm = 714
	dB = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[126])))
	tn = 0
	PU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[75])))
	PV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[4])))
	PW = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[127])))
	bu = Fn4068(m, dB+710352, PT, tn, PU, PV, PW)
	a = m.M
	if bu == tn {
		h = tm
		i = Z
		goto b
	}
	PX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	to = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[4])))
	PZ = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[126])))
	P0 = m.Env.PyDict_SetItem(m, PY, PZ, bu)
	a = m.M
	if !(0 <= P0) {
		tp = 0
		c = tp
		d = tp
		e = bu
		f = tm
		g = Z
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tq {
		goto cp
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tr
	if tr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cp:
	ts = 733
	dC = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[128])))
	tt = 0
	P2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[75])))
	P3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[4])))
	P4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[129])))
	bv = Fn4068(m, dC+710368, P1, tt, P2, P3, P4)
	a = m.M
	if bv == tt {
		h = ts
		i = Z
		goto b
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	tu = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[4])))
	P7 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[128])))
	P8 = m.Env.PyDict_SetItem(m, P6, P7, bv)
	a = m.M
	if !(0 <= P8) {
		tv = 0
		c = tv
		d = tv
		e = bv
		f = ts
		g = Z
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tw {
		goto cq
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tx
	if tx != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cq:
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[16])))
	dD = Fn4060(m, Qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	if dD == 0 {
		cF = 805
		goto r
	}
	Qb = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[130])))
	Qc = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Qc)+72))
	if tz == 0 {
		goto gR
	}
	Qd = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, dD, ty)
	a = m.M
	i0 = Qd
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i0
	if i0 == 0 {
		goto ai
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tA = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < tA {
		goto cr
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = tB
	if tB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cr:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[16])))
	dE = Fn4060(m, Qg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	if dE == i2 {
		Dv = i2
		goto cs
	}
	Qh = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[18])))
	Qi = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Qi)+72))
	if tD == 0 {
		goto gT
	}
	Qj = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, dE, tC)
	a = m.M
	bw = Qj
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	if bw == 0 {
		goto ai
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tE = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < tE {
		goto ct
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = tF
	if tF != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
ct:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[16])))
	dF = Fn4060(m, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF == i4 {
		Dv = i4
		goto cs
	}
	Qn = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[131])))
	Qo = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(Qo)+72))
	if tH == 0 {
		goto gV
	}
	Qp = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, dF, tG)
	a = m.M
	T = Qp
gW:
	if T == 0 {
		goto ai
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < tI {
		goto cu
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = tJ
	if tJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cu:
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tK
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[16])))
	dG = Fn4060(m, Qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	if dG != 0 {
		goto gX
	}
	o = T
	p = tK
	q = 805
	r = 1
	goto d
gR:
	Qe = m.Env.PyObject_GetAttr(m, dD, ty)
	a = m.M
	i0 = Qe
	goto gS
ai:
	k = 0
	l = 805
	n = 1
	goto c
cs:
	s = Dv
	t = 805
	goto e
gT:
	Qk = m.Env.PyObject_GetAttr(m, dE, tC)
	a = m.M
	bw = Qk
	goto gU
gV:
	Qq = m.Env.PyObject_GetAttr(m, dF, tG)
	a = m.M
	T = Qq
	goto gW
gX:
	Qt = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[132])))
	Qu = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Qu)+72))
	if tM == 0 {
		goto gY
	}
	Qv = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, dG, tL)
	a = m.M
	aS = Qv
gZ:
	if aS != 0 {
		goto g0
	}
	fN = T
	fO = 805
	fP = 1
	goto B
gY:
	Qw = m.Env.PyObject_GetAttr(m, dG, tL)
	a = m.M
	aS = Qw
	goto gZ
g0:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < tN {
		goto cv
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = tO
	if tO != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cv:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	i8 = m.Env.PySet_New(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8
	if i8 == 0 {
		W = aS
		X = T
		Y = i7
		aI = 805
		aJ = 1
		goto n
	}
	i9 = 1
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qy = m.Env.PySet_Add(m, i8, Qx)
	a = m.M
	if Qy < 0 {
		fM = T
		goto D
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tP = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < tP {
		goto cw
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = tQ
	if tQ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cw:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tR
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QA = m.Env.PySet_Add(m, Qz, bw)
	a = m.M
	if QA < tR {
		fM = T
		goto D
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tS {
		goto cx
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tT
	if tT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cx:
	tU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tU
	QB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QC = m.Env.PySet_Add(m, QB, T)
	a = m.M
	if QC < tU {
		fM = T
		goto D
	}
	tV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tV {
		goto cy
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = tW
	if tW != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cy:
	tX = 0
	QD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QE = m.Env.PySet_Add(m, QD, aS)
	a = m.M
	if QE < tX {
		fM = tX
		goto D
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < tY {
		goto cz
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = tZ
	if tZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cz:
	t0 = 806
	jb = 0
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[16])))
	aT = Fn4060(m, QG)
	a = m.M
	if aT == jb {
		B = jb
		C = t0
		D = i9
		goto h
	}
	QH = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[133])))
	QI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(QI)+72))
	if t2 == 0 {
		goto g1
	}
	QJ = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, aT, t1)
	a = m.M
	bx = QJ
g2:
	if bx != 0 {
		goto g3
	}
	c = aT
	d = jb
	e = 0
	f = t0
	g = i9
	goto a
D:
	c = aS
	d = fM
	e = 0
	f = 805
	g = i9
	goto a
g1:
	QK = m.Env.PyObject_GetAttr(m, aT, t1)
	a = m.M
	bx = QK
	goto g2
g3:
	t3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t3 {
		goto cA
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t4
	if t4 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cA:
	t5 = 1
	QL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = m.Env.PyObject_RichCompare(m, QL, bx, t5)
	a = m.M
	if E == 0 {
		t6 = 0
		c = t6
		d = bx
		e = t6
		f = 805
		g = 1
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t7 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < t7 {
		goto cB
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = t8
	if t8 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < t9 {
		goto cC
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ua
	if ua != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cC:
	QM = m.G9
	if E == QM {
		goto cD
	}
	QN = m.G10
	if E == QN {
		goto cD
	}
	QO = m.G5
	if E != QO {
		goto g4
	}
cD:
	QP = m.G9
	ud = base.B2i32(E == QP)
g5:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if ud == 0 {
		goto g6
	}
	if 1073741823 < by {
		goto cE
	}
	ue = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ue
	if ue != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cE:
	jd = 807
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[16])))
	aU = Fn4060(m, QR)
	a = m.M
	if aU == 0 {
		V = jd
		goto l
	}
	QS = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[134])))
	QT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(QT)+72))
	if ug == 0 {
		goto g7
	}
	QU = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, aU, uf)
	a = m.M
	ay = QU
g8:
	if ay != 0 {
		goto g9
	}
	y = aU
	z = 0
	A = jd
	goto g
aj:
	Du = 0
	c = Du
	d = kM
	e = Du
	f = kN
	g = kO
	goto a
E:
	Dt = 0
	c = Dt
	d = fJ
	e = Dt
	f = fK
	g = fL
	goto a
F:
	c = fG
	d = fH
	e = 0
	f = fI
	g = 1
	goto a
g4:
	ub = 0
	uc = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if ub <= uc {
		ud = uc
		goto g5
	}
	fG = E
	fH = ub
	fI = 805
	goto F
q:
	uO = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[4])))
	Rl = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[135])))
	Rm = m.Env.PyDict_SetItem(m, Rk, Rl, aa)
	a = m.M
	if 0 <= Rm {
		goto ha
	}
	y = 0
	z = aa
	A = 805
	goto g
g7:
	QV = m.Env.PyObject_GetAttr(m, aU, uf)
	a = m.M
	ay = QV
	goto g8
g6:
	if 1073741823 < by {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		aa = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aa = E
	goto q
g9:
	uh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uh {
		goto cF
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ui
	if ui != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cF:
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[16])))
	aV = Fn4060(m, QX)
	a = m.M
	if aV == 0 {
		kM = ay
		kN = jd
		kO = t5
		goto aj
	}
	QY = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[136])))
	QZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QZ)+72))
	if uk == 0 {
		goto hb
	}
	Q0 = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, aV, uj)
	a = m.M
	je = Q0
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je != 0 {
		goto hd
	}
	W = aV
	X = ay
	Y = 0
	aI = 807
	aJ = 1
	goto n
hb:
	Q1 = m.Env.PyObject_GetAttr(m, aV, uj)
	a = m.M
	je = Q1
	goto hc
hd:
	ul = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ul {
		goto cG
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = um
	if um != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cG:
	un = 0
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = m.Env.PySequence_Contains(m, Q2, ay)
	a = m.M
	if !(un <= uo) {
		c = 0
		d = ay
		e = un
		f = 807
		g = 1
		goto a
	}
	up = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < up {
		goto cH
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = uq
	if uq != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cH:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ur = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < ur {
		goto cI
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = us
	if us != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cI:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	uu = 1
	if uo == uu {
		goto he
	}
	Q3 = m.G10
	uv = *(*int32)(unsafe.Add(a, uint32(Q3)))
	if 1073741823 < uv {
		goto hf
	}
	Q4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(Q4))) = uv + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q5 = m.G10
	aa = Q5
	goto q
he:
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[16])))
	dH = Fn4060(m, Q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	if dH == 0 {
		o = ut
		p = 0
		q = 808
		r = uu
		goto d
	}
	Q8 = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[18])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(Q9)+72))
	if ux == 0 {
		goto hg
	}
	Ra = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, dH, uw)
	a = m.M
	az = Ra
hh:
	if az != 0 {
		goto hi
	}
	u = 0
	v = 808
	w = 1
	goto f
hg:
	Rb = m.Env.PyObject_GetAttr(m, dH, uw)
	a = m.M
	az = Rb
	goto hh
hi:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uy {
		goto cJ
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = uz
	if uz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cJ:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uA
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[16])))
	dI = Fn4060(m, Rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dI
	if dI == 0 {
		o = az
		p = uA
		q = 808
		r = 1
		goto d
	}
	Re = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[137])))
	Rf = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(Rf)+72))
	if uC == 0 {
		goto hj
	}
	Rg = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, dI, uB)
	a = m.M
	bz = Rg
hk:
	uD = 1
	uE = 808
	if bz == 0 {
		fJ = az
		fK = uE
		fL = uD
		goto E
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uF = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uF {
		goto cK
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = uG
	if uG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
cK:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uH
	uI = m.Env.PySequence_Contains(m, bz, az)
	a = m.M
	if uH <= uI {
		goto hl
	}
	c = bz
	d = az
	e = 0
	f = uE
	g = uD
	goto a
hj:
	Rh = m.Env.PyObject_GetAttr(m, dI, uB)
	a = m.M
	bz = Rh
	goto hk
hl:
	uJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uJ {
		goto cL
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uK
	if uK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cL:
	uL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uL {
		goto cM
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uM
	if uM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cM:
	Ri = m.G10
	Rj = m.G9
	if uI == 1 {
		goto hm
	}
	dJ = Ri
hn:
	uN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < uN {
		aa = dJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = uN + 1
	aa = dJ
	goto q
hm:
	dJ = Rj
	goto hn
ha:
	uP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uP {
		goto cN
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uQ
	if uQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cN:
	dK = 809
	fu = 0
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[135])))
	ae = Fn4060(m, Ro)
	a = m.M
	if ae == fu {
		fE = fu
		fF = dK
		goto G
	}
	Rp = m.G9
	if ae == Rp {
		goto cO
	}
	Rq = m.G10
	if ae == Rq {
		goto cO
	}
	Rr = m.G5
	if ae != Rr {
		goto ho
	}
cO:
	Rs = m.G9
	uS = base.B2i32(ae == Rs)
hp:
	uT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < uT {
		goto cP
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = uU
	if uU != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cP:
	if uS == 0 {
		goto hq
	}
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[126])))
	uV = Fn4060(m, Ru)
	a = m.M
	if uV == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uV
hr:
	uX = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[4])))
	Ry = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[138])))
	Rz = m.Env.PyDict_SetItem(m, Rx, Ry, cj)
	a = m.M
	if 0 <= Rz {
		goto hs
	}
	y = 0
	z = cj
	A = dK
	goto g
G:
	fG = 0
	fH = fE
	fI = fF
	goto F
ho:
	uR = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if 0 <= uR {
		uS = uR
		goto hp
	}
	y = ae
	z = 0
	A = dK
	goto g
hq:
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[123])))
	uW = Fn4060(m, Rw)
	a = m.M
	if uW == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uW
	goto hr
hs:
	uY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uY {
		goto cQ
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uZ
	if uZ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cQ:
	ji = 811
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		fD = ji
		goto H
	}
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[139])))
	RC = m.G5
	RD = m.Env.PyDict_SetItem(m, af, RB, RC)
	a = m.M
	if RD < 0 {
		goto I
	}
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[140])))
	RG = m.G5
	RH = m.Env.PyDict_SetItem(m, af, RF, RG)
	a = m.M
	if RH < 0 {
		goto I
	}
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[141])))
	RK = m.G10
	RL = m.Env.PyDict_SetItem(m, af, RJ, RK)
	a = m.M
	if RL < 0 {
		goto I
	}
	dL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	u0 = 0
	RN = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[75])))
	RO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[4])))
	RP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[142])))
	aA = Fn4068(m, dL+710384, RM, u0, RN, RO, RP)
	a = m.M
	if aA == u0 {
		goto I
	}
	RQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	RR = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = jj
	u1 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < u1 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = u1 + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = af
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	if dM == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	u2 = 0
	u3 = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[4])))
	RT = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[58])))
	RU = m.Env.PyDict_SetItem(m, RS, RT, aA)
	a = m.M
	if u2 <= RU {
		goto hu
	}
	fG = aA
	fH = u2
	fI = ji
	goto F
H:
	Ds = 0
	y = Ds
	z = Ds
	A = fD
	goto g
I:
	y = 0
	z = af
	A = ji
	goto g
hu:
	u4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < u4 {
		goto cR
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = u5
	if u5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	jk = 863
	jl = 0
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[135])))
	aW = Fn4060(m, RW)
	a = m.M
	if aW == jl {
		fE = jl
		fF = jk
		goto G
	}
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[58])))
	aX = Fn4060(m, RY)
	a = m.M
	if aX == 0 {
		fG = aW
		fH = jl
		fI = jk
		goto F
	}
	RZ = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[144])))
	R0 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(R0)+76))
	if u7 == 0 {
		goto hv
	}
	R1 = m.T0[u7].(func(*base.Module, int32, int32, int32) int32)(m, aX, u6, aW)
	a = m.M
	u8 = R1
hw:
	u9 = 0
	if u9 <= u8 {
		goto hx
	}
	c = aW
	d = u9
	e = aX
	f = jk
	g = 1
	goto a
hv:
	R2 = m.Env.PyObject_SetAttr(m, aX, u6, aW)
	a = m.M
	u8 = R2
	goto hw
hx:
	va = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < va {
		goto cS
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vb
	if vb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cS:
	vc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vc {
		goto cT
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vd
	if vd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cT:
	ve = 865
	dN = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[145])))
	vf = 0
	R4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	R5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[4])))
	R6 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[146])))
	bA = Fn4068(m, dN+710400, R3, vf, R4, R5, R6)
	a = m.M
	if bA == vf {
		V = ve
		goto l
	}
	R7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	vg = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[4])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[145])))
	Sa = m.Env.PyDict_SetItem(m, R8, R9, bA)
	a = m.M
	if !(0 <= Sa) {
		y = 0
		z = bA
		A = ve
		goto g
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vh {
		goto cU
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vi
	if vi != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cU:
	jm = 883
	dO = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[57])))
	vj = 0
	Sc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[75])))
	Sd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[4])))
	Se = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[147])))
	ab = Fn4068(m, dO+710416, Sb, vj, Sc, Sd, Se)
	a = m.M
	if ab == vj {
		V = jm
		goto l
	}
	Sf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	jn = 0
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[94])))
	vk = m.Env.PyObject_CallObject(m, Sh, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = vk
	if vk == jn {
		goto cV
	}
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[112])))
	vl = Fn4060(m, Sj)
	a = m.M
	if vl == 0 {
		goto cV
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Sk)+8)) = vl
	Sl = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Sl + 2131
	vm = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[4])))
	Sn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[57])))
	So = m.Env.PyDict_SetItem(m, Sm, Sn, ab)
	a = m.M
	if 0 <= So {
		goto hy
	}
	y = 0
	z = ab
	A = jm
	goto g
cV:
	c = 0
	d = jn
	e = ab
	f = jm
	g = 1
	goto a
hy:
	vn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vn {
		goto cW
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vo
	if vo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cW:
	vp = 953
	dP = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[148])))
	vq = 0
	Sq = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[75])))
	Sr = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[4])))
	Ss = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[149])))
	bB = Fn4068(m, dP+710432, Sp, vq, Sq, Sr, Ss)
	a = m.M
	if bB == vq {
		V = vp
		goto l
	}
	St = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	vr = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[4])))
	Sv = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[148])))
	Sw = m.Env.PyDict_SetItem(m, Su, Sv, bB)
	a = m.M
	if !(0 <= Sw) {
		y = 0
		z = bB
		A = vp
		goto g
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vs {
		goto cX
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vt
	if vt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cX:
	vu = 962
	dQ = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[150])))
	vv = 0
	Sy = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[75])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[4])))
	SA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[151])))
	bC = Fn4068(m, dQ+710448, Sx, vv, Sy, Sz, SA)
	a = m.M
	if bC == vv {
		V = vu
		goto l
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	vw = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[4])))
	SD = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[150])))
	SE = m.Env.PyDict_SetItem(m, SC, SD, bC)
	a = m.M
	if !(0 <= SE) {
		y = 0
		z = bC
		A = vu
		goto g
	}
	vx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vx {
		goto cY
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = vy
	if vy != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cY:
	vz = 967
	dR = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[152])))
	vA = 0
	SG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[75])))
	SH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[4])))
	SI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[153])))
	bD = Fn4068(m, dR+710464, SF, vA, SG, SH, SI)
	a = m.M
	if bD == vA {
		V = vz
		goto l
	}
	SJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	vB = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[4])))
	SL = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[152])))
	SM = m.Env.PyDict_SetItem(m, SK, SL, bD)
	a = m.M
	if !(0 <= SM) {
		y = 0
		z = bD
		A = vz
		goto g
	}
	vC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vC {
		goto cZ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = vD
	if vD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cZ:
	vE = 985
	dS = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[154])))
	vF = 0
	SO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[75])))
	SP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[4])))
	SQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[155])))
	bE = Fn4068(m, dS+710480, SN, vF, SO, SP, SQ)
	a = m.M
	if bE == vF {
		V = vE
		goto l
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	vG = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[4])))
	ST = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[154])))
	SU = m.Env.PyDict_SetItem(m, SS, ST, bE)
	a = m.M
	if !(0 <= SU) {
		y = 0
		z = bE
		A = vE
		goto g
	}
	vH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vH {
		goto c0
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vI
	if vI != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
c0:
	vJ = 1003
	dT = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[156])))
	vK = 0
	SW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[75])))
	SX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[4])))
	SY = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[157])))
	aY = Fn4068(m, dT+710496, SV, vK, SW, SX, SY)
	a = m.M
	if aY == vK {
		V = vJ
		goto l
	}
	SZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	S0 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jo
	vL = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vL {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vL + 1
hz:
	vM = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[4])))
	S2 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[156])))
	S3 = m.Env.PyDict_SetItem(m, S1, S2, aY)
	a = m.M
	if !(0 <= S3) {
		y = 0
		z = aY
		A = vJ
		goto g
	}
	vN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < vN {
		goto c1
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = vO
	if vO != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
c1:
	vP = 1075
	dU = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[159])))
	vQ = 0
	S5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[75])))
	S6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[4])))
	S7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[160])))
	aZ = Fn4068(m, dU+710512, S4, vQ, S5, S6, S7)
	a = m.M
	if aZ == vQ {
		V = vP
		goto l
	}
	S8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	S9 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = jp
	vR = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < vR {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = vR + 1
hA:
	vS = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[4])))
	Tb = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[159])))
	Tc = m.Env.PyDict_SetItem(m, Ta, Tb, aZ)
	a = m.M
	if !(0 <= Tc) {
		y = 0
		z = aZ
		A = vP
		goto g
	}
	vT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < vT {
		goto c2
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = vU
	if vU != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c2:
	vV = 1132
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[156])))
	a0 = Fn4060(m, Te)
	a = m.M
	if a0 == 0 {
		fD = vV
		goto H
	}
	Tf = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[162])))
	Tg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(Tg)+76))
	if vX == 0 {
		goto hB
	}
	Th = m.G9
	Ti = m.T0[vX].(func(*base.Module, int32, int32, int32) int32)(m, a0, vW, Th)
	a = m.M
	vY = Ti
hC:
	if 0 <= vY {
		goto hD
	}
	y = 0
	z = a0
	A = vV
	goto g
hB:
	Tj = m.G9
	Tk = m.Env.PyObject_SetAttr(m, a0, vW, Tj)
	a = m.M
	vY = Tk
	goto hC
hD:
	vZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vZ {
		goto c3
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = v0
	if v0 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c3:
	v1 = 1133
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[159])))
	a1 = Fn4060(m, Tm)
	a = m.M
	if a1 == 0 {
		fD = v1
		goto H
	}
	Tn = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[162])))
	To = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(To)+76))
	if v3 == 0 {
		goto hE
	}
	Tp = m.G9
	Tq = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, a1, v2, Tp)
	a = m.M
	v4 = Tq
hF:
	if 0 <= v4 {
		goto hG
	}
	y = 0
	z = a1
	A = v1
	goto g
hE:
	Tr = m.G9
	Ts = m.Env.PyObject_SetAttr(m, a1, v2, Tr)
	a = m.M
	v4 = Ts
	goto hF
hG:
	v5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < v5 {
		goto c4
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = v6
	if v6 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c4:
	jq = 1140
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		V = jq
		goto l
	}
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[156])))
	bF = Fn4060(m, Tu)
	a = m.M
	if bF == 0 {
		y = 0
		z = ac
		A = jq
		goto g
	}
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Tw
	v7 = 1
	ck = Fn4063(m, b+64, v7)
	a = m.M
	if ck == 0 {
		kI = bF
		kJ = ac
		kK = jq
		kL = v7
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ty
	v8 = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v8
	if v8 != 0 {
		goto hH
	}
	W = bF
	X = ck
	Y = ac
	aI = 1140
	aJ = 1
	goto n
al:
	c = kI
	d = 0
	e = kJ
	f = kK
	g = kL
	goto a
hH:
	v9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < v9 {
		goto c5
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wa
	if wa != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
c5:
	wb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wb {
		goto c6
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = wc
	if wc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
c6:
	wd = 0
	j = 1
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[165])))
	TB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TC = m.Env.PyDict_SetItem(m, ac, TA, TB)
	a = m.M
	if !(wd <= TC) {
		c = 0
		d = wd
		e = ac
		f = 1140
		g = j
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	we = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < we {
		goto c7
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = wf
	if wf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
c7:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js
	wg = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[4])))
	TE = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[166])))
	TF = m.Env.PyDict_SetItem(m, TD, TE, ac)
	a = m.M
	if !(js <= TF) {
		c = 0
		d = js
		e = ac
		f = 1139
		g = j
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wh {
		goto c8
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wi
	if wi != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c8:
	wj = 1144
	aB = 0
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[23])))
	ag = Fn4060(m, TH)
	a = m.M
	if ag == aB {
		G = aB
		H = wj
		I = j
		goto j
	}
	TI = m.G9
	if ag == TI {
		goto c9
	}
	TJ = m.G10
	if ag == TJ {
		goto c9
	}
	TK = m.G5
	if ag != TK {
		goto hI
	}
c9:
	TL = m.G9
	wm = base.B2i32(ag == TL)
hJ:
	wn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wn {
		goto da
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wo
	if wo != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	if wm == 0 {
		goto J
	}
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[156])))
	bG = Fn4060(m, TN)
	a = m.M
	if bG != 0 {
		goto hK
	}
	u = aB
	v = 1145
	w = j
	goto f
hI:
	wk = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if 0 <= wk {
		wm = wk
		goto hJ
	}
	wl = 0
	c = wl
	d = wl
	e = ag
	f = wj
	g = j
	goto a
am:
	W = kF
	X = kG
	Y = 0
	aI = kH
	aJ = 1
	goto n
J:
	wM = 1149
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[25])))
	ah = Fn4060(m, T8)
	a = m.M
	if ah == 0 {
		G = aB
		H = wM
		I = j
		goto j
	}
	T9 = m.G9
	if ah == T9 {
		goto db
	}
	Ua = m.G10
	if ah == Ua {
		goto db
	}
	Ub = m.G5
	if ah != Ub {
		goto hL
	}
db:
	Uc = m.G9
	wP = base.B2i32(ah == Uc)
hM:
	wQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < wQ {
		goto dc
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = wR
	if wR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dc:
	if wP == 0 {
		goto K
	}
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[156])))
	bK = Fn4060(m, Ue)
	a = m.M
	if bK != 0 {
		goto hN
	}
	u = aB
	v = 1150
	w = j
	goto f
hK:
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = TP
	wp = 1
	jt = Fn4063(m, b+64, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt
	if jt == 0 {
		o = 0
		p = bG
		q = 1145
		r = wp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TR
	bH = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bH == 0 {
		wq = 0
		c = wq
		d = wq
		e = bG
		f = 1145
		g = 1
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wr {
		goto dd
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ws
	if ws != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dd:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wt = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < wt {
		goto de
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = wu
	if wu != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
de:
	wv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wv
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[166])))
	jv = Fn4060(m, TT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv
	if jv == 0 {
		kF = wv
		kG = bH
		kH = 1145
		goto am
	}
	TU = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[169])))
	TW = m.Env.PyObject_SetItem(m, jv, TV, bH)
	a = m.M
	if !(0 <= TW) {
		ww = 0
		c = ww
		d = bH
		e = ww
		f = 1145
		g = 1
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wx = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < wx {
		goto df
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = wy
	if wy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wz {
		goto dg
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wA
	if wA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dg:
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[159])))
	bI = Fn4060(m, TY)
	a = m.M
	if bI == 0 {
		eu = 0
		ev = 1147
		goto x
	}
	wB = 0
	jx = m.Env.PyList_New(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	if jx == 0 {
		kF = wB
		kG = bI
		kH = 1147
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T1
	bJ = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bJ == 0 {
		fJ = bI
		fK = 1147
		fL = 1
		goto E
	}
	wC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wC {
		goto dh
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wD
	if wD != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dh:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < wE {
		goto di
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = wF
	if wF != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
di:
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wG
	T2 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[166])))
	jz = Fn4060(m, T3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz
	if jz == 0 {
		o = wG
		p = bJ
		q = 1147
		r = 1
		goto d
	}
	wH = 0
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[171])))
	T6 = m.Env.PyObject_SetItem(m, jz, T5, bJ)
	a = m.M
	if !(wH <= T6) {
		c = 0
		d = wH
		e = bJ
		f = 1147
		g = 1
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wI = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < wI {
		goto dj
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = wJ
	if wJ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wK {
		goto J
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wL
	if wL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto J
hL:
	wN = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if 0 <= wN {
		wP = wN
		goto hM
	}
	wO = 0
	c = wO
	d = wO
	e = ah
	f = wM
	g = j
	goto a
K:
	w3 = 1153
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[27])))
	ai = Fn4060(m, Up)
	a = m.M
	if ai == 0 {
		G = aB
		H = w3
		I = j
		goto j
	}
	Uq = m.G9
	if ai == Uq {
		goto dk
	}
	Ur = m.G10
	if ai == Ur {
		goto dk
	}
	Us = m.G5
	if ai != Us {
		goto hO
	}
dk:
	Ut = m.G9
	w6 = base.B2i32(ai == Ut)
hP:
	w7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w7 {
		goto dl
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = w8
	if w8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dl:
	if w6 == 0 {
		goto L
	}
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[156])))
	bM = Fn4060(m, Uv)
	a = m.M
	if bM != 0 {
		goto hQ
	}
	u = aB
	v = 1154
	w = j
	goto f
hN:
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ug
	wS = 1
	jB = Fn4063(m, b+64, wS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB
	if jB == 0 {
		o = 0
		p = bK
		q = 1150
		r = wS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ui
	bL = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bL == 0 {
		wT = 0
		c = wT
		d = wT
		e = bK
		f = 1150
		g = 1
		goto a
	}
	wU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wU {
		goto dm
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = wV
	if wV != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dm:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wW = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < wW {
		goto dn
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = wX
	if wX != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dn:
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wY
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[166])))
	jD = Fn4060(m, Uk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD
	if jD == 0 {
		kF = wY
		kG = bL
		kH = 1150
		goto am
	}
	Ul = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[174])))
	Un = m.Env.PyObject_SetItem(m, jD, Um, bL)
	a = m.M
	if !(0 <= Un) {
		fN = bL
		fO = 1150
		fP = 1
		goto B
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wZ = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < wZ {
		goto do
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = w0
	if w0 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < w1 {
		goto K
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = w2
	if w2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto K
hO:
	w4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if 0 <= w4 {
		w6 = w4
		goto hP
	}
	w5 = 0
	c = w5
	d = ai
	e = w5
	f = w3
	g = j
	goto a
L:
	xk = 1157
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[30])))
	aj = Fn4060(m, UG)
	a = m.M
	if aj == 0 {
		G = aB
		H = xk
		I = j
		goto j
	}
	UH = m.G9
	if aj == UH {
		goto dp
	}
	UI = m.G10
	if aj == UI {
		goto dp
	}
	UJ = m.G5
	if aj != UJ {
		goto hR
	}
dp:
	UK = m.G9
	xn = base.B2i32(aj == UK)
hS:
	xo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xo {
		goto dq
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xp
	if xp != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dq:
	if xn == 0 {
		goto M
	}
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[156])))
	bO = Fn4060(m, UM)
	a = m.M
	if bO != 0 {
		goto hT
	}
	u = aB
	v = 1158
	w = j
	goto f
hQ:
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ux
	w9 = 1
	jF = Fn4063(m, b+64, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jF
	if jF == 0 {
		o = bM
		p = 0
		q = 1154
		r = w9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uz
	bN = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bN == 0 {
		fJ = bM
		fK = 1154
		fL = 1
		goto E
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < xa {
		goto dr
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = xb
	if xb != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dr:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xc = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < xc {
		goto ds
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = xd
	if xd != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
ds:
	xe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xe
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[166])))
	jH = Fn4060(m, UB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	if jH == 0 {
		o = xe
		p = bN
		q = 1154
		r = 1
		goto d
	}
	xf = 0
	UC = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[177])))
	UE = m.Env.PyObject_SetItem(m, jH, UD, bN)
	a = m.M
	if !(xf <= UE) {
		c = 0
		d = xf
		e = bN
		f = 1154
		g = 1
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xg = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < xg {
		goto dt
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = xh
	if xh != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xi = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < xi {
		goto L
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = xj
	if xj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto L
hR:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if 0 <= xl {
		xn = xl
		goto hS
	}
	xm = 0
	c = xm
	d = xm
	e = aj
	f = xk
	g = j
	goto a
M:
	xC = 1161
	dV = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[62])))
	xD = 0
	UX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[75])))
	UY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4])))
	UZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[178])))
	bQ = Fn4068(m, dV+710528, UW, xD, UX, UY, UZ)
	a = m.M
	if bQ == xD {
		h = xC
		i = j
		goto b
	}
	U0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	xE = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[4])))
	U2 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[62])))
	U3 = m.Env.PyDict_SetItem(m, U1, U2, bQ)
	a = m.M
	if 0 <= U3 {
		goto hU
	}
	xF = 0
	c = xF
	d = bQ
	e = xF
	f = xC
	g = j
	goto a
hT:
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UO
	xq = 1
	jJ = Fn4063(m, b+64, xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ
	if jJ == 0 {
		o = 0
		p = bO
		q = 1158
		r = xq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UQ
	bP = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bP == 0 {
		xr = 0
		c = xr
		d = xr
		e = bO
		f = 1158
		g = 1
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xs {
		goto du
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xt
	if xt != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
du:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < xu {
		goto dv
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = xv
	if xv != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
dv:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xw
	UR = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[166])))
	jL = Fn4060(m, US)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jL
	if jL == 0 {
		o = bP
		p = xw
		q = 1158
		r = 1
		goto d
	}
	xx = 0
	UT = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[181])))
	UV = m.Env.PyObject_SetItem(m, jL, UU, bP)
	a = m.M
	if !(xx <= UV) {
		c = 0
		d = bP
		e = xx
		f = 1158
		g = 1
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xy = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < xy {
		goto dw
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = xz
	if xz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xA {
		goto M
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xB
	if xB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto M
hU:
	xG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xG {
		goto dx
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xH
	if xH != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dx:
	xI = 1171
	dW = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[63])))
	xJ = 0
	U5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[75])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[4])))
	U7 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[182])))
	a2 = Fn4068(m, dW+710544, U4, xJ, U5, U6, U7)
	a = m.M
	if a2 == xJ {
		h = xI
		i = j
		goto b
	}
	U8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	U9 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = jN
	xK = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xK {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = xK + 1
hV:
	xL = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[4])))
	Vb = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[63])))
	Vc = m.Env.PyDict_SetItem(m, Va, Vb, a2)
	a = m.M
	if !(0 <= Vc) {
		xM = 0
		c = xM
		d = a2
		e = xM
		f = xI
		g = j
		goto a
	}
	xN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < xN {
		goto dy
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = xO
	if xO != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dy:
	xP = 1192
	dX = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[64])))
	xQ = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[75])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[4])))
	Vg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[184])))
	bR = Fn4068(m, dX+710560, Vd, xQ, Ve, Vf, Vg)
	a = m.M
	if bR == xQ {
		h = xP
		i = j
		goto b
	}
	Vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	xR = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[4])))
	Vj = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[64])))
	Vk = m.Env.PyDict_SetItem(m, Vi, Vj, bR)
	a = m.M
	if !(0 <= Vk) {
		xS = 0
		c = xS
		d = bR
		e = xS
		f = xP
		g = j
		goto a
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xT {
		goto dz
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xU
	if xU != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dz:
	xV = 1195
	dY = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[61])))
	xW = 0
	Vm = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[75])))
	Vn = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[4])))
	Vo = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[185])))
	a3 = Fn4068(m, dY+710576, Vl, xW, Vm, Vn, Vo)
	a = m.M
	if a3 == xW {
		h = xV
		i = j
		goto b
	}
	Vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Vq = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = jO
	xX = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < xX {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = xX + 1
hW:
	xY = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[4])))
	Vs = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[61])))
	Vt = m.Env.PyDict_SetItem(m, Vr, Vs, a3)
	a = m.M
	if !(0 <= Vt) {
		xZ = 0
		c = xZ
		d = a3
		e = xZ
		f = xV
		g = j
		goto a
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < x0 {
		goto dA
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = x1
	if x1 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dA:
	x2 = 1262
	dZ = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[65])))
	x3 = 0
	Vv = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[75])))
	Vw = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[4])))
	Vx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[187])))
	bS = Fn4068(m, dZ+710592, Vu, x3, Vv, Vw, Vx)
	a = m.M
	if bS == x3 {
		h = x2
		i = j
		goto b
	}
	Vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	x4 = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[4])))
	VA = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[65])))
	VB = m.Env.PyDict_SetItem(m, Vz, VA, bS)
	a = m.M
	if !(0 <= VB) {
		x5 = 0
		c = x5
		d = bS
		e = x5
		f = x2
		g = j
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < x6 {
		goto dB
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = x7
	if x7 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dB:
	x8 = 1273
	d0 = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[188])))
	x9 = 0
	VD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[75])))
	VE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[4])))
	VF = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[189])))
	bT = Fn4068(m, d0+710608, VC, x9, VD, VE, VF)
	a = m.M
	if bT == x9 {
		h = x8
		i = j
		goto b
	}
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ya = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[4])))
	VI = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[188])))
	VJ = m.Env.PyDict_SetItem(m, VH, VI, bT)
	a = m.M
	if !(0 <= VJ) {
		yb = 0
		c = yb
		d = bT
		e = yb
		f = x8
		g = j
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yc {
		goto dC
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yd
	if yd != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dC:
	ye = 1291
	d1 = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[66])))
	yf = 0
	VL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[75])))
	VM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[4])))
	VN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[190])))
	a4 = Fn4068(m, d1+710624, VK, yf, VL, VM, VN)
	a = m.M
	if a4 == yf {
		h = ye
		i = j
		goto b
	}
	VO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	VP = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = jP
	yg = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yg {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = yg + 1
hX:
	yh = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[4])))
	VR = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[66])))
	VS = m.Env.PyDict_SetItem(m, VQ, VR, a4)
	a = m.M
	if !(0 <= VS) {
		yi = 0
		c = yi
		d = a4
		e = yi
		f = ye
		g = j
		goto a
	}
	yj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < yj {
		goto dD
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = yk
	if yk != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dD:
	yl = 1313
	d2 = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[67])))
	ym = 0
	VU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[75])))
	VV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[4])))
	VW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[191])))
	bU = Fn4068(m, d2+710640, VT, ym, VU, VV, VW)
	a = m.M
	if bU == ym {
		h = yl
		i = j
		goto b
	}
	VX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	yn = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[4])))
	VZ = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[67])))
	V0 = m.Env.PyDict_SetItem(m, VY, VZ, bU)
	a = m.M
	if !(0 <= V0) {
		yo = 0
		c = yo
		d = bU
		e = yo
		f = yl
		g = j
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yp {
		goto dE
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yq
	if yq != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dE:
	yr = 1317
	d3 = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[192])))
	ys = 0
	V2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[75])))
	V3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[4])))
	V4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[193])))
	bV = Fn4068(m, d3+710656, V1, ys, V2, V3, V4)
	a = m.M
	if bV == ys {
		h = yr
		i = j
		goto b
	}
	V5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	yt = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[4])))
	V7 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[192])))
	V8 = m.Env.PyDict_SetItem(m, V6, V7, bV)
	a = m.M
	if !(0 <= V8) {
		yu = 0
		c = yu
		d = bV
		e = yu
		f = yr
		g = j
		goto a
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < yv {
		goto dF
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = yw
	if yw != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dF:
	yx = 1323
	d4 = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[194])))
	yy = 0
	Wa = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[75])))
	Wb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[4])))
	Wc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[195])))
	bW = Fn4068(m, d4+710672, V9, yy, Wa, Wb, Wc)
	a = m.M
	if bW == yy {
		h = yx
		i = j
		goto b
	}
	Wd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	yz = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[4])))
	Wf = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[194])))
	Wg = m.Env.PyDict_SetItem(m, We, Wf, bW)
	a = m.M
	if !(0 <= Wg) {
		yA = 0
		c = yA
		d = bW
		e = yA
		f = yx
		g = j
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < yB {
		goto dG
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = yC
	if yC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dG:
	yD = 1335
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cD = yD
		cE = j
		goto s
	}
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[196])))
	Wj = m.G5
	Wk = m.Env.PyDict_SetItem(m, aC, Wi, Wj)
	a = m.M
	if Wk < 0 {
		kM = aC
		kN = yD
		kO = j
		goto aj
	}
	yE = 0
	d5 = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[197])))
	Wm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[75])))
	Wn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[4])))
	Wo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[198])))
	jQ = Fn4068(m, d5+710688, Wl, yE, Wm, Wn, Wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jQ
	if jQ != 0 {
		goto hY
	}
	o = aC
	p = yE
	q = 1335
	r = 1
	goto d
s:
	u = 0
	v = cD
	w = cE
	goto f
hY:
	Wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Wq)+68)) = aC
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6 + 1
	if d6 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	yF = 0
	yG = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[4])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[197])))
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wu = m.Env.PyDict_SetItem(m, Wr, Ws, Wt)
	a = m.M
	if !(yF <= Wu) {
		u = yF
		v = 1335
		w = 1
		goto f
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yH = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < yH {
		goto dH
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = yI
	if yI != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
dH:
	yJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yJ
	yK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yK
	if yK == 0 {
		s = yJ
		t = 1355
		goto e
	}
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ww
	d7 = 1
	d8 = 1355
	yL = 0
	bX = Fn4063(m, b+64, d7)
	a = m.M
	if bX == yL {
		B = yL
		C = d8
		D = d7
		goto h
	}
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[197])))
	cl = Fn4060(m, Wy)
	a = m.M
	if cl == 0 {
		yM = 0
		c = yM
		d = bX
		e = yM
		f = d8
		g = d7
		goto a
	}
	cm = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cm != 0 {
		goto hZ
	}
	Dr = 0
h0:
	c = Dr
	d = bX
	e = cl
	f = d8
	g = d7
	goto a
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WA
	cn = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	if cn == 0 {
		Dr = cm
		goto h0
	}
	yN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < yN {
		goto dI
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = yO
	if yO != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dI:
	yP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < yP {
		goto dJ
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yQ
	if yQ != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dJ:
	yR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yR {
		goto dK
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yS
	if yS != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dK:
	WB = m.G1
	jS = 0
	WC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WD = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[165])))
	WE = m.Env.PyDict_SetItem(m, WC, WD, cn)
	a = m.M
	if WE < jS {
		B = jS
		C = d8
		D = d7
		goto h
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yT {
		goto dL
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yU
	if yU != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dL:
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WG
	d9 = 1
	co = Fn4063(m, b+64, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	if co == 0 {
		goto dM
	}
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[194])))
	bY = Fn4060(m, WI)
	a = m.M
	if bY == 0 {
		goto dM
	}
	jT = 0
	cp = m.Env.PyList_New(m, jT)
	a = m.M
	if cp != 0 {
		goto h1
	}
	Dp = bY
	Dq = jT
h2:
	c = Dp
	d = Dq
	e = 0
	f = 1356
	g = d9
	goto a
dM:
	Dp = 0
	Dq = jS
	goto h2
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	WJ = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WK
	cq = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if cq == 0 {
		c = bY
		d = jT
		e = cp
		f = 1356
		g = d9
		goto a
	}
	yV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yV {
		goto dN
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yW
	if yW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	yX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < yX {
		goto dO
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = yY
	if yY != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dO:
	yZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < yZ {
		goto dP
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = y0
	if y0 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dP:
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WN = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[171])))
	WO = m.Env.PyDict_SetItem(m, WM, WN, cq)
	a = m.M
	if !(0 <= WO) {
		y1 = 0
		c = y1
		d = cq
		e = y1
		f = d8
		g = d9
		goto a
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < y2 {
		goto dQ
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = y3
	if y3 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dQ:
	y4 = 0
	y5 = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[4])))
	WQ = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[201])))
	WR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WS = m.Env.PyDict_SetItem(m, WP, WQ, WR)
	a = m.M
	if !(y4 <= WS) {
		u = y4
		v = 1354
		w = d9
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y6 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < y6 {
		goto dR
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = y7
	if y7 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dR:
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y8
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[23])))
	a5 = Fn4060(m, WU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	y9 = 1
	if a5 == 0 {
		o = y8
		p = 0
		q = 1359
		r = y9
		goto d
	}
	WV = m.G9
	if a5 == WV {
		goto dS
	}
	WW = m.G10
	if a5 == WW {
		goto dS
	}
	WX = m.G5
	if a5 != WX {
		goto h3
	}
dS:
	WY = m.G9
	fv = a5
	zc = base.B2i32(a5 != WY)
h4:
	zd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < zd {
		goto dT
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ze
	if ze != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
dT:
	zf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zf
	if zc != 0 {
		goto N
	}
	zg = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W0
	W1 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W1
	zh = Fn4063(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zh
	if zh != 0 {
		goto h5
	}
	o = zf
	p = 0
	q = 1360
	r = y9
	goto d
h3:
	za = 0
	zb = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if !(za <= zb) {
		u = za
		v = 1359
		w = 1
		goto f
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = WZ
	zc = base.B2i32(zb == 0)
	goto h4
N:
	ec = 1
	zv = 1363
	fw = 0
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[25])))
	ak = Fn4060(m, Xd)
	a = m.M
	if ak == fw {
		B = fw
		C = zv
		D = ec
		goto h
	}
	Xe = m.G9
	if ak == Xe {
		goto dU
	}
	Xf = m.G10
	if ak == Xf {
		goto dU
	}
	Xg = m.G5
	if ak != Xg {
		goto h6
	}
dU:
	Xh = m.G9
	zx = base.B2i32(ak == Xh)
h7:
	zy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zy {
		goto dV
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zz
	if zz != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dV:
	if zx == 0 {
		goto dW
	}
	zA = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Xi
	Xj = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xj
	jW = 1364
	a6 = Fn4063(m, b+64, 2)
	a = m.M
	if a6 == 0 {
		B = fw
		C = jW
		D = ec
		goto h
	}
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[197])))
	b1 = Fn4060(m, Xl)
	a = m.M
	if b1 == 0 {
		Dl = a6
		Dm = fw
		Dn = jW
		Do = ec
		goto dX
	}
	zB = 0
	ct = m.Env.PyList_New(m, zB)
	a = m.M
	if ct == zB {
		kI = a6
		kJ = b1
		kK = jW
		kL = ec
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	Xm = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Xn
	zC = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zC
	if zC != 0 {
		goto h8
	}
	W = a6
	X = ct
	Y = b1
	aI = 1364
	aJ = 1
	goto n
h5:
	ea = 1
	eb = 1360
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[197])))
	bZ = Fn4060(m, W3)
	a = m.M
	if bZ == 0 {
		cD = eb
		cE = ea
		goto s
	}
	zi = 0
	cr = m.Env.PyList_New(m, zi)
	a = m.M
	if cr == zi {
		B = bZ
		C = eb
		D = ea
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W4
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W6
	b0 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b0 == 0 {
		c = 0
		d = bZ
		e = cr
		f = eb
		g = ea
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zj = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < zj {
		goto dY
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = zk
	if zk != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zl {
		goto dZ
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zm
	if zm != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dZ:
	zn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < zn {
		goto d0
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = zo
	if zo != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
d0:
	W7 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[201])))
	cs = Fn4060(m, W8)
	a = m.M
	if cs == 0 {
		zp = 0
		c = b0
		d = zp
		e = zp
		f = eb
		g = ea
		goto a
	}
	zq = 0
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[169])))
	Xb = m.Env.PyObject_SetItem(m, cs, Xa, b0)
	a = m.M
	if !(zq <= Xb) {
		c = b0
		d = zq
		e = cs
		f = eb
		g = ea
		goto a
	}
	zr = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < zr {
		goto d1
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = zs
	if zs != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
d1:
	zt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < zt {
		goto N
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = zu
	if zu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto N
h6:
	zw = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if 0 <= zw {
		zx = zw
		goto h7
	}
	ew = ak
	ex = zv
	ey = ec
	goto t
dX:
	c = Dl
	d = Dm
	e = 0
	f = Dn
	g = Do
	goto a
dW:
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[27])))
	a7 = Fn4060(m, Xv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	zQ = 1
	if a7 != 0 {
		goto h9
	}
	Di = 1367
	Dj = zQ
ia:
	Dk = 0
	o = Dk
	p = Dk
	q = Di
	r = Dj
	goto d
h8:
	zD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < zD {
		goto d2
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = zE
	if zE != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
d2:
	zF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < zF {
		goto d3
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = zG
	if zG != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
d3:
	zH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < zH {
		goto d4
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = zI
	if zI != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
d4:
	zJ = 1
	zK = 1364
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[201])))
	cu = Fn4060(m, Xp)
	a = m.M
	if cu == 0 {
		cD = zK
		cE = zJ
		goto s
	}
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[174])))
	Xs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xt = m.Env.PyObject_SetItem(m, cu, Xr, Xs)
	a = m.M
	if !(0 <= Xt) {
		zL = 0
		c = zL
		d = cu
		e = zL
		f = zK
		g = zJ
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < zM {
		goto d5
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = zN
	if zN != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
d5:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zO = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < zO {
		goto d6
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = zP
	if zP != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto dW
h9:
	Xw = m.G9
	if a7 == Xw {
		goto d7
	}
	Xx = m.G10
	if a7 == Xx {
		goto d7
	}
	Xy = m.G5
	if a7 != Xy {
		goto ib
	}
d7:
	Xz = m.G9
	fx = a7
	zT = base.B2i32(a7 != Xz)
ic:
	zU = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
d8:
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zW
	if zT != 0 {
		goto O
	}
	zX = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XB
	XC = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XC
	zY = Fn4063(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zY
	if zY != 0 {
		goto id
	}
	o = zW
	p = 0
	q = 1368
	r = zQ
	goto d
ib:
	zR = 0
	zS = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if !(zR <= zS) {
		u = zR
		v = 1367
		w = 1
		goto f
	}
	XA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fx = XA
	zT = base.B2i32(zS == 0)
	goto ic
O:
	ef = 1
	Ac = 1371
	fy = 0
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[30])))
	al = Fn4060(m, XO)
	a = m.M
	if al == fy {
		B = fy
		C = Ac
		D = ef
		goto h
	}
	XP = m.G9
	if al == XP {
		goto d9
	}
	XQ = m.G10
	if al == XQ {
		goto d9
	}
	XR = m.G5
	if al != XR {
		goto ie
	}
d9:
	XS = m.G9
	Ae = base.B2i32(al == XS)
ig:
	Af = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Af {
		goto ea
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Ag
	if Ag != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ea:
	if Ae == 0 {
		goto eb
	}
	Ah = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XT
	XU = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XU
	jZ = 1372
	a8 = Fn4063(m, b+64, 2)
	a = m.M
	if a8 == 0 {
		B = fy
		C = jZ
		D = ef
		goto h
	}
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[197])))
	b4 = Fn4060(m, XW)
	a = m.M
	if b4 == 0 {
		Dl = a8
		Dm = fy
		Dn = jZ
		Do = ef
		goto dX
	}
	Ai = 0
	cx = m.Env.PyList_New(m, Ai)
	a = m.M
	if cx == Ai {
		kI = a8
		kJ = b4
		kK = jZ
		kL = ef
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	XX = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XY
	Aj = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Aj
	if Aj != 0 {
		goto ih
	}
	W = a8
	X = cx
	Y = b4
	aI = 1372
	aJ = 1
	goto n
id:
	ed = 1
	ee = 1368
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[197])))
	b2 = Fn4060(m, XE)
	a = m.M
	if b2 == 0 {
		cD = ee
		cE = ed
		goto s
	}
	zZ = 0
	cv = m.Env.PyList_New(m, zZ)
	a = m.M
	if cv == zZ {
		B = b2
		C = ee
		D = ed
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	XF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XF
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XH
	b3 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b3 == 0 {
		c = 0
		d = b2
		e = cv
		f = ee
		g = ed
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z0 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < z0 {
		goto ec
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = z1
	if z1 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < z2 {
		goto ed
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = z3
	if z3 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ed:
	z4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < z4 {
		goto ee
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = z5
	if z5 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ee:
	XI = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[201])))
	cw = Fn4060(m, XJ)
	a = m.M
	if cw == 0 {
		z6 = 0
		c = b3
		d = z6
		e = z6
		f = ee
		g = ed
		goto a
	}
	z7 = 0
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[177])))
	XM = m.Env.PyObject_SetItem(m, cw, XL, b3)
	a = m.M
	if !(z7 <= XM) {
		c = b3
		d = z7
		e = cw
		f = ee
		g = ed
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < z8 {
		goto ef
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = z9
	if z9 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ef:
	Aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Aa {
		goto O
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = Ab
	if Ab != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto O
ie:
	Ad = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if 0 <= Ad {
		Ae = Ad
		goto ig
	}
	ew = al
	ex = Ac
	ey = ef
	goto t
eb:
	Ax = 0
	eg = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[210])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[75])))
	X7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[4])))
	X8 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[211])))
	j1 = Fn4068(m, eg+710704, X5, Ax, X6, X7, X8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j1
	if j1 != 0 {
		goto ii
	}
	s = Ax
	t = 1375
	goto e
ih:
	Ak = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ak {
		goto eg
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Al
	if Al != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
eg:
	Am = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Am {
		goto eh
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = An
	if An != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
eh:
	Ao = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Ao {
		goto ei
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Ap
	if Ap != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ei:
	Aq = 1
	Ar = 1372
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[201])))
	cy = Fn4060(m, X0)
	a = m.M
	if cy == 0 {
		cD = Ar
		cE = Aq
		goto s
	}
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[181])))
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X4 = m.Env.PyObject_SetItem(m, cy, X2, X3)
	a = m.M
	if !(0 <= X4) {
		As = 0
		c = As
		d = cy
		e = As
		f = Ar
		g = Aq
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < At {
		goto ej
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Au
	if Au != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ej:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Av = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Av {
		goto ek
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = Aw
	if Aw != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eb
ii:
	X9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	Ay = 0
	Az = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[4])))
	Yb = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[210])))
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yd = m.Env.PyDict_SetItem(m, Ya, Yb, Yc)
	a = m.M
	if !(Ay <= Yd) {
		u = Ay
		v = 1375
		w = 1
		goto f
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AA = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < AA {
		goto el
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = AB
	if AB != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
el:
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AC
	j3 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	if j3 == 0 {
		s = AC
		t = 1382
		goto e
	}
	a9 = 1
	j4 = 1382
	Ye = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[196])))
	Yg = m.G5
	Yh = m.Env.PyDict_SetItem(m, j3, Yf, Yg)
	a = m.M
	if Yh < 0 {
		h = j4
		i = a9
		goto b
	}
	eh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[68])))
	AD = 0
	Yj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[75])))
	Yk = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[4])))
	Yl = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[212])))
	aD = Fn4068(m, eh+710720, Yi, AD, Yj, Yk, Yl)
	a = m.M
	if aD == AD {
		h = j4
		i = a9
		goto b
	}
	Ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Yn = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = j5
	AE = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < AE {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = AE + 1
ij:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = j6
	AF = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < AF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = AF + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AG = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < AG {
		goto ao
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = AH
	if AH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
ao:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AI
	AJ = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[4])))
	Yp = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[68])))
	Yq = m.Env.PyDict_SetItem(m, Yo, Yp, aD)
	a = m.M
	if !(AI <= Yq) {
		AK = 0
		c = AK
		d = aD
		e = AK
		f = j4
		g = a9
		goto a
	}
	AL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < AL {
		goto em
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = AM
	if AM != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
em:
	AN = 1431
	cz = 0
	Yr = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[16])))
	cA = Fn4060(m, Ys)
	a = m.M
	if cA == cz {
		G = cz
		H = AN
		I = a9
		goto j
	}
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[214])))
	AO = m.Env.PyObject_HasAttrWithError(m, cA, Yu)
	a = m.M
	if AO == -1 {
		c = 0
		d = cA
		e = cz
		f = AN
		g = a9
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < AP {
		goto en
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = AQ
	if AQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
en:
	if AO == 0 {
		goto ik
	}
	AR = 1433
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[74])))
	cB = Fn4060(m, Yw)
	a = m.M
	if cB == 0 {
		G = cz
		H = AR
		I = a9
		goto j
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[215])))
	Yz = Fn4072(m, cB, Yy)
	a = m.M
	if Yz != -1 {
		goto il
	}
	c = 0
	d = cB
	e = cz
	f = AR
	g = a9
	goto a
P:
	o = fB
	p = 0
	q = fC
	r = 1
	goto d
eo:
	ku = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ku
	if ku != 0 {
		goto im
	}
	cF = 1467
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eo
ep:
	m.Env.X_Py_Dealloc(m, Cd)
	a = m.M
	goto v
ik:
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[33])))
	bd = Fn4060(m, Zn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	BO = 1
	if bd != 0 {
		goto in
	}
	Di = 1451
	Dj = BO
	goto ia
il:
	AS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < AS {
		goto eq
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = AT
	if AT != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
eq:
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[20])))
	ba = Fn4060(m, YB)
	a = m.M
	if ba == 0 {
		u = cz
		v = 1434
		w = a9
		goto f
	}
	YC = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[216])))
	YD = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(YD)+72))
	if AV == 0 {
		goto io
	}
	YE = m.T0[AV].(func(*base.Module, int32, int32) int32)(m, ba, AU)
	a = m.M
	j8 = YE
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 != 0 {
		goto iq
	}
	fB = ba
	fC = 1434
	goto P
io:
	YF = m.Env.PyObject_GetAttr(m, ba, AU)
	a = m.M
	j8 = YF
	goto ip
iq:
	AW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AW {
		goto er
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = AX
	if AX != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
er:
	YG = m.G1
	j9 = 1
	AY = 1434
	YH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YI = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[217])))
	AZ = 0
	cC = Fn4073(m, YH, YI, AZ)
	a = m.M
	if cC == AZ {
		h = AY
		i = j9
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A0 = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < A0 {
		goto es
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = A1
	if A1 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
es:
	A2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A2
	A3 = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[4])))
	YK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[218])))
	YL = m.Env.PyDict_SetItem(m, YJ, YK, cC)
	a = m.M
	if !(A2 <= YL) {
		A4 = 0
		c = A4
		d = cC
		e = A4
		f = AY
		g = j9
		goto a
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < A5 {
		goto et
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = A6
	if A6 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
et:
	YM = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[218])))
	bb = Fn4060(m, YN)
	a = m.M
	if bb == 0 {
		u = 0
		v = 1435
		w = j9
		goto f
	}
	YO = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[219])))
	YP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(YP)+72))
	if A8 == 0 {
		goto ir
	}
	YQ = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, bb, A7)
	a = m.M
	kb = YQ
is:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kb
	if kb != 0 {
		goto it
	}
	fB = bb
	fC = 1435
	goto P
ir:
	YR = m.Env.PyObject_GetAttr(m, bb, A7)
	a = m.M
	kb = YR
	goto is
it:
	A9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < A9 {
		goto eu
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ba
	if Ba != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eu:
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[220])))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[221])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YS = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(YS)+76))
	if Be == 0 {
		goto iu
	}
	YT = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, kc, Bd, Bc)
	a = m.M
	Bf = YT
iv:
	Bg = 0
	if Bg <= Bf {
		goto iw
	}
	u = Bg
	v = 1435
	w = 1
	goto f
iu:
	YU = m.Env.PyObject_SetAttr(m, kc, Bd, Bc)
	a = m.M
	Bf = YU
	goto iv
iw:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bh = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < Bh {
		goto ev
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = Bi
	if Bi != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
ev:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bj
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[218])))
	ei = Fn4060(m, YW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	if ei == 0 {
		s = Bj
		t = 1436
		goto e
	}
	YX = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[222])))
	YY = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(YY)+72))
	if Bl == 0 {
		goto ix
	}
	YZ = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, ei, Bk)
	a = m.M
	aE = YZ
iy:
	ke = 1
	Bm = 1436
	if aE == 0 {
		cD = Bm
		cE = ke
		goto s
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bn = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < Bn {
		goto ew
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = Bo
	if Bo != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
ew:
	Bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bp
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[223])))
	Bs = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[221])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(Y1)+76))
	if Bt == Bp {
		goto iz
	}
	Y2 = m.T0[Bt].(func(*base.Module, int32, int32, int32) int32)(m, aE, Bs, Br)
	a = m.M
	Bu = Y2
iA:
	if 0 <= Bu {
		goto iB
	}
	Bv = 0
	c = Bv
	d = aE
	e = Bv
	f = Bm
	g = ke
	goto a
ix:
	Y0 = m.Env.PyObject_GetAttr(m, ei, Bk)
	a = m.M
	aE = Y0
	goto iy
iz:
	Y3 = m.Env.PyObject_SetAttr(m, aE, Bs, Br)
	a = m.M
	Bu = Y3
	goto iA
iB:
	Bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bw {
		goto ex
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bx
	if Bx != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ex:
	Y4 = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[218])))
	bc = Fn4060(m, Y5)
	a = m.M
	if bc == 0 {
		u = 0
		v = 1437
		w = ke
		goto f
	}
	Y6 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[224])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(Y7)+72))
	if Bz == 0 {
		goto iC
	}
	Y8 = m.T0[Bz].(func(*base.Module, int32, int32) int32)(m, bc, By)
	a = m.M
	kg = Y8
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kg
	if kg != 0 {
		goto iE
	}
	fB = bc
	fC = 1437
	goto P
iC:
	Y9 = m.Env.PyObject_GetAttr(m, bc, By)
	a = m.M
	kg = Y9
	goto iD
iE:
	BA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < BA {
		goto ey
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = BB
	if BB != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ey:
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[225])))
	BE = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[221])))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Za = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(Za)+76))
	if BF == 0 {
		goto iF
	}
	Zb = m.T0[BF].(func(*base.Module, int32, int32, int32) int32)(m, kh, BE, BD)
	a = m.M
	BG = Zb
iG:
	BH = 0
	if BH <= BG {
		goto iH
	}
	u = BH
	v = 1437
	w = 1
	goto f
iF:
	Zc = m.Env.PyObject_SetAttr(m, kh, BE, BD)
	a = m.M
	BG = Zc
	goto iG
iH:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BI = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < BI {
		goto ez
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = BJ
	if BJ != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
ez:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kj
	ej = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[215])))
	Ze = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[75])))
	Zf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[4])))
	Zg = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[226])))
	kk = Fn4068(m, ej+710736, Zd, kj, Ze, Zf, Zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		s = kj
		t = 1439
		goto e
	}
	Zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kk)
	a = m.M
	BK = 0
	BL = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[4])))
	Zj = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[215])))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zl = m.Env.PyDict_SetItem(m, Zi, Zj, Zk)
	a = m.M
	if !(BK <= Zl) {
		u = BK
		v = 1439
		w = 1
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BM = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < BM {
		goto v
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = BN
	if BN == 0 {
		Cd = kl
		goto ep
	}
	goto v
in:
	Zo = m.G9
	if bd == Zo {
		goto eA
	}
	Zp = m.G10
	if bd == Zp {
		goto eA
	}
	Zq = m.G5
	if bd != Zq {
		goto iI
	}
eA:
	Zr = m.G9
	fz = bd
	BR = base.B2i32(bd != Zr)
iJ:
	BS = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < BS {
		goto eB
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = BT
	if BT != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
eB:
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BU
	if BR != 0 {
		goto eo
	}
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[74])))
	km = Fn4060(m, Zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = km
	if km != 0 {
		goto iK
	}
	o = BU
	p = 0
	q = 1453
	r = BO
	goto d
iI:
	BP = 0
	BQ = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if !(BP <= BQ) {
		u = BP
		v = 1451
		w = 1
		goto f
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = Zs
	BR = base.B2i32(BQ == 0)
	goto iJ
iK:
	Zv = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[215])))
	Zx = Fn4072(m, km, Zw)
	a = m.M
	if Zx == -1 {
		u = 0
		v = 1453
		w = 1
		goto f
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BV = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < BV {
		goto eC
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = BW
	if BW != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
eC:
	BX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BX
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[20])))
	ek = Fn4060(m, Zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek == 0 {
		s = BX
		t = 1454
		goto e
	}
	ZA = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[216])))
	ZB = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(ZB)+72))
	if BZ == 0 {
		goto iL
	}
	ZC = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, ek, BY)
	a = m.M
	b5 = ZC
iM:
	if b5 != 0 {
		goto iN
	}
	u = 0
	v = 1454
	w = 1
	goto f
iL:
	ZD = m.Env.PyObject_GetAttr(m, ek, BY)
	a = m.M
	b5 = ZD
	goto iM
iN:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B0 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < B0 {
		goto eD
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = B1
	if B1 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
eD:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	ZE = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[217])))
	B2 = Fn4073(m, b5, ZF, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B2
	if B2 == 0 {
		o = b5
		p = kp
		q = 1454
		r = 1
		goto d
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < B3 {
		goto eE
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = B4
	if B4 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eE:
	B5 = 0
	B6 = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[4])))
	ZH = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[218])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZJ = m.Env.PyDict_SetItem(m, ZG, ZH, ZI)
	a = m.M
	if !(B5 <= ZJ) {
		u = B5
		v = 1454
		w = 1
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B7 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < B7 {
		goto eF
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = B8
	if B8 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
eF:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kr
	el = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[215])))
	ZL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	ZM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[4])))
	ZN = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[227])))
	ks = Fn4068(m, el+710752, ZK, kr, ZL, ZM, ZN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		s = kr
		t = 1456
		goto e
	}
	ZO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	B9 = 0
	Ca = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[4])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[215])))
	ZR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZS = m.Env.PyDict_SetItem(m, ZP, ZQ, ZR)
	a = m.M
	if !(B9 <= ZS) {
		u = B9
		v = 1456
		w = 1
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cb = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < Cb {
		goto v
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = Cc
	if Cc != 0 {
		goto v
	}
	Cd = kt
	goto ep
im:
	U = 1
	fA = 1467
	ZT = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[140])))
	ZV = m.G5
	ZW = m.Env.PyDict_SetItem(m, ku, ZU, ZV)
	a = m.M
	if ZW < 0 {
		h = fA
		i = U
		goto b
	}
	ZX = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[103])))
	Z0 = m.G9
	Z1 = m.Env.PyDict_SetItem(m, ZY, ZZ, Z0)
	a = m.M
	if Z1 < 0 {
		h = fA
		i = U
		goto b
	}
	em = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[70])))
	Ce = 0
	Z3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[75])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[4])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[228])))
	aF = Fn4068(m, em+710768, Z2, Ce, Z3, Z4, Z5)
	a = m.M
	if aF == Ce {
		h = fA
		i = U
		goto b
	}
	Z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Z7 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = kv
	Cf = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Cf {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = Cf + 1
iO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = kw
	Cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < Cg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = Cg + 1
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ch = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Ch {
		goto ap
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Ci
	if Ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
ap:
	Cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cj
	Ck = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[4])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[70])))
	aaa = m.Env.PyDict_SetItem(m, Z8, Z9, aF)
	a = m.M
	if !(Cj <= aaa) {
		Cl = 0
		c = Cl
		d = aF
		e = Cl
		f = fA
		g = U
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Cm {
		goto eG
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Cn
	if Cn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eG:
	Co = 1507
	en = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[72])))
	Cp = 0
	aac = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[75])))
	aad = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[4])))
	aae = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[229])))
	be = Fn4068(m, en+710784, aab, Cp, aac, aad, aae)
	a = m.M
	if be == Cp {
		h = Co
		i = U
		goto b
	}
	aaf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	aag = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = ky
	Cq = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Cq {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = Cq + 1
iP:
	Cr = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[4])))
	aai = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[72])))
	aaj = m.Env.PyDict_SetItem(m, aah, aai, be)
	a = m.M
	if !(0 <= aaj) {
		Cs = 0
		c = Cs
		d = be
		e = Cs
		f = Co
		g = U
		goto a
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ct {
		goto eH
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Cu
	if Cu != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eH:
	Cv = 1556
	eo = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[231])))
	Cw = 0
	aal = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[75])))
	aam = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[4])))
	aan = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[232])))
	b6 = Fn4068(m, eo+710800, aak, Cw, aal, aam, aan)
	a = m.M
	if b6 == Cw {
		h = Cv
		i = U
		goto b
	}
	aao = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Cx = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[4])))
	aaq = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[231])))
	aar = m.Env.PyDict_SetItem(m, aap, aaq, b6)
	a = m.M
	if !(0 <= aar) {
		Cy = 0
		c = Cy
		d = b6
		e = Cy
		f = Cv
		g = U
		goto a
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Cz {
		goto eI
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = CA
	if CA != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
eI:
	CB = 1561
	ep = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[233])))
	CC = 0
	aat = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[75])))
	aau = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[4])))
	aav = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[234])))
	b7 = Fn4068(m, ep+710816, aas, CC, aat, aau, aav)
	a = m.M
	if b7 == CC {
		h = CB
		i = U
		goto b
	}
	aaw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	CD = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[4])))
	aay = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[233])))
	aaz = m.Env.PyDict_SetItem(m, aax, aay, b7)
	a = m.M
	if !(0 <= aaz) {
		CE = 0
		c = CE
		d = b7
		e = CE
		f = CB
		g = U
		goto a
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CF {
		goto eJ
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CG
	if CG != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eJ:
	CH = 1571
	eq = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[71])))
	CI = 0
	aaB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[75])))
	aaC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[4])))
	aaD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[235])))
	N = Fn4068(m, eq+710832, aaA, CI, aaB, aaC, aaD)
	a = m.M
	if N == CI {
		h = CH
		i = U
		goto b
	}
	aaE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aaF = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[94])))
	CJ = 0
	CK = m.Env.PyObject_CallObject(m, aaG, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = CK
	if CK == CJ {
		kM = N
		kN = CH
		kO = U
		goto aj
	}
	aaH = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[16])))
	er = Fn4060(m, aaI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		fB = N
		fC = 1571
		goto P
	}
	aaJ = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[236])))
	aaK = *(*int32)(unsafe.Add(a, uint32(er)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(aaK)+72))
	if CM == 0 {
		goto iQ
	}
	aaL = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, er, CL)
	a = m.M
	bf = aaL
iR:
	if bf != 0 {
		goto iS
	}
	fJ = N
	fK = 1571
	fL = 1
	goto E
iQ:
	aaM = m.Env.PyObject_GetAttr(m, er, CL)
	a = m.M
	bf = aaM
	goto iR
iS:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CN = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < CN {
		goto eK
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = CO
	if CO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
eK:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kA
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[16])))
	es = Fn4060(m, aaO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	if es == kA {
		Dh = kA
		goto eL
	}
	aaP = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[237])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(es)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(aaQ)+72))
	if CQ == 0 {
		goto iT
	}
	aaR = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, es, CP)
	a = m.M
	b8 = aaR
iU:
	if b8 != 0 {
		goto iV
	}
	CZ = bf
	C0 = 1
iW:
	c = 0
	d = N
	e = CZ
	f = 1571
	g = C0
	goto a
eL:
	W = Dh
	X = N
	Y = bf
	aI = 1571
	aJ = 1
	goto n
iT:
	aaS = m.Env.PyObject_GetAttr(m, es, CP)
	a = m.M
	b8 = aaS
	goto iU
iX:
	C1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < C1 {
		goto eM
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = C2
	if C2 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
eM:
	C3 = 1653
	et = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[238])))
	C4 = 0
	aa0 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[75])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[239])))
	b9 = Fn4068(m, et+710848, aaZ, C4, aa0, aa1, aa2)
	a = m.M
	if b9 == C4 {
		h = C3
		i = kE
		goto b
	}
	aa3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	C5 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[4])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[238])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, b9)
	a = m.M
	if 0 <= aa6 {
		goto iY
	}
	C6 = 0
	c = C6
	d = b9
	e = C6
	f = C3
	g = kE
	goto a
iV:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CR = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < CR {
		goto eN
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = CS
	if CS != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
eN:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	CT = Fn4074(m, bf, b8, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CT
	if CT == kC {
		Dh = b8
		goto eL
	}
	CU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < CU {
		goto eO
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = CV
	if CV != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eO:
	CW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < CW {
		goto eP
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = CX
	if CX != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
eP:
	aaT = *(*int32)(unsafe.Add(a, uint32(N)+56))
	aaU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aaT)+8)) = aaU
	aaV = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = aaV + 2132
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	kE = 1
	CY = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[4])))
	aaX = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[71])))
	aaY = m.Env.PyDict_SetItem(m, aaW, aaX, N)
	a = m.M
	if kD <= aaY {
		goto iX
	}
	CZ = kD
	C0 = kE
	goto iW
iY:
	C7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < C7 {
		goto eQ
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = C8
	if C8 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eQ:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		fD = 1
		goto H
	}
	C9 = 0
	Da = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[240])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[241])))
	aa9 = m.Env.PyDict_SetItem(m, ca, aa7, aa8)
	a = m.M
	if aa9 < C9 {
		Df = C9
		goto eR
	}
	Db = 0
	Dc = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[4])))
	abb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[242])))
	abc = m.Env.PyDict_SetItem(m, aba, abb, ca)
	a = m.M
	if abc < Db {
		Df = Db
		goto eR
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Dd {
		goto o
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = De
	if De != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto o
eR:
	Dg = 1
	c = 0
	d = ca
	e = Df
	f = Dg
	g = Dg
	goto a
eV:
	abk = m.Env.PyErr_Occurred(m)
	a = m.M
	if abk != 0 {
		goto o
	}
	abl = m.G1
	abm = m.G3
	abn = *(*int32)(unsafe.Add(a, uint32(abm)))
	m.Env.PyErr_SetString(m, abn, abl+41329)
	a = m.M
	goto o
eX:
	D9 = 0
	goto eY
}
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eA, sV, b, ht, c9, hu, sW, hv, hw, bT, sX, sY, hx, hy, hz, hA int32
	var hB, hC, d, hD, hE, eB, hF, hG, sZ, hH, s0, s1, s2, s3, bU, eC int32
	var hI, hJ, s4, hK, s5, s6, s7, s8, s9, hL, ta, hM, tb, bV, hN, tc int32
	var hO, td, te, tf, tg, hP, th, hQ, ti, tj, tk, bW, eD, hR, hS, tl int32
	var hT, tm, tn, to, tp, tq, hU, tr, hV, ts, bX, hW, tt, hX, hY, bY int32
	var hZ, h0, bZ, tu, tv, tw, tx, b0, ty, da, a7, h1, h2, eE, h3, tz int32
	var tA, tB, h4, tC, h5, h6, h7, tD, h8, tE, tF, tG, tH, b1, eF, h9 int32
	var ia, tI, ib, tJ, tK, tL, tM, tN, ic, tO, id, tP, b2, ie, tQ, ig int32
	var b3, tR, tS, tT, tU, b4, tV, db, a8, ih, ii, tW, ij, eG, tX, ik int32
	var tY, tZ, K, il, t0, t1, t2, t3, im, in, io, ip, iq, b5, t4, t5 int32
	var t6, t7, b6, t8, dc, a9, ir, is, it, t9, eH, ua, b7, iu, iv, ub int32
	var uc, ud, iw, ax, ix, iy, iz, iA, ue, iB, uf, ug, uh, ui, b8, eI int32
	var iC, iD, uj, iE, uk, ul, um, un, uo, iF, up, iG, uq, b9, iH, ur int32
	var iI, iJ, iK, us, eJ, ut, ca, iL, iM, uu, uv, uw, iN, aa, ux, uy int32
	var eK, eL, iO, iP, iQ, iR, iS, cb, iT, uz, z, dd, iU, iV, eM, iW int32
	var iX, uA, iY, eN, uB, iZ, uC, uD, ag, uE, i0, uF, i1, uG, uH, i2 int32
	var i3, i4, uI, i5, eO, uJ, i6, uK, uL, ah, uM, i7, uN, i8, uO, uP int32
	var i9, ja, jb, jc, ba, jd, uQ, uR, je, jf, jg, jh, c, uS, ji, uT int32
	var uU, uV, uW, cc, eP, jj, jk, uX, jl, uY, uZ, u0, u1, u2, jm, u3 int32
	var jn, u4, cd, jo, u5, jp, ay, jq, u6, ce, jr, u7, js, u8, u9, jt int32
	var ju, jv, eQ, jw, jx, jy, jz, bb, va, jA, eR, vb, jB, vc, vd, L int32
	var jC, ve, vf, vg, vh, jD, jE, jF, jG, cf, vi, vj, vk, vl, cg, vm int32
	var de, bc, jH, jI, vn, jJ, eS, vo, jK, vp, vq, A, jL, jM, vr, vs int32
	var ch, eT, jN, jO, jP, vt, vu, vv, vw, vx, vy, vz, vA, jQ, jR, vB int32
	var bd, jS, jT, vC, jU, jV, eU, vD, jW, vE, vF, jX, jY, eV, jZ, j0 int32
	var j1, j2, vG, eW, vH, ci, j3, j4, vI, vJ, vK, j5, E, vL, j6, eX int32
	var vM, j7, vN, vO, ai, eY, df, j8, j9, ka, cj, vP, kb, vQ, kc, vR int32
	var vS, dg, be, vT, kd, eZ, vU, ke, vV, vW, az, bf, vX, kf, e0, vY int32
	var kg, vZ, v0, e1, e2, ck, v1, v2, v3, v4, cl, v5, v6, e3, e4, kh int32
	var ki, kj, kk, cm, bg, kl, km, v7, v8, kn, ko, kp, kq, e5, kr, ks int32
	var kt, ku, e6, kv, kw, kx, ky, kz, kA, e, N, O, P, dh, di, v9 int32
	var e7, aA, wa, kB, e8, kC, e9, kD, wb, fa, bh, bi, kE, kF, wc, fb int32
	var wd, cn, kG, kH, we, wf, wg, kI, bj, wh, wi, wj, kJ, kK, kL, kM int32
	var aB, dj, co, cp, kN, kO, kP, wk, fc, wl, cq, kQ, kR, wm, wn, wo int32
	var kS, B, wp, C, kT, kU, kV, wq, dk, fd, kW, kX, kY, kZ, k0, wr int32
	var ws, wt, wu, fe, k1, wv, cr, k2, ff, fg, fh, ww, wx, k3, k4, wy int32
	var wz, aj, R, k5, k6, k7, k8, fi, cs, wA, wB, ak, wC, wD, fj, ct int32
	var k9, la, fk, fl, lb, lc, aC, dl, dm, wE, wF, wG, cu, wH, ld, le int32
	var lf, bk, lg, lh, li, wI, fm, wJ, cv, lj, lk, wK, wL, wM, ll, fn int32
	var dn, wN, lm, wO, ln, wP, wQ, fo, fp, fq, lo, lp, lq, lr, wR, fr int32
	var wS, do, ls, lt, wT, wU, wV, lu, lv, fs, wW, wX, ft, cw, lw, lx int32
	var fu, fv, fw, ly, lz, dp, al, dq, wY, wZ, f, lA, lB, fx, lC, lD int32
	var bl, fy, lE, lF, lG, lH, lI, lJ, w0, fz, w1, cx, lK, lL, w2, w3 int32
	var w4, lM, ab, lN, lO, lP, lQ, w5, w6, w7, w8, dr, ds, lR, lS, lT int32
	var w9, fA, xa, cy, lU, lV, xb, xc, xd, lW, aD, lX, xe, lY, fB, lZ int32
	var l5, l6, l7, fC, xf, xg, cz, dt, xh, xi, fD, fE, l8, l9, fF, fG int32
	var fH, ma, mb, du, dv, xj, xk, xl, xm, cA, xn, mc, fI, md, me, mf int32
	var cB, mg, mh, mi, mj, xo, fJ, xp, cC, mk, ml, xq, xr, xs, mm, fK int32
	var mn, dw, mo, mp, mq, mr, xt, xu, xv, xw, aE, ms, mt, fL, mu, mv int32
	var fM, xx, xy, xz, k, dx, mw, mx, my, mz, S, mA, xA, fN, xB, cD int32
	var mB, mC, xC, xD, xE, mD, ac, mE, mF, mG, mH, xF, xG, xH, xI, F int32
	var mI, mJ, mK, xJ, xK, xL, xM, mL, mM, mN, mO, mP, mQ, mR, xN, xO int32
	var fO, fP, mS, fQ, mT, mU, xP, mV, xQ, cE, mW, xR, mX, xS, xT, dy int32
	var fR, mY, mZ, m0, fS, m1, m2, m3, m4, m5, xU, m6, xV, m7, xW, xX int32
	var am, dz, xY, xZ, fT, m8, m9, na, fU, nb, nc, x0, bm, x1, x2, x3 int32
	var nd, ne, x4, dA, nf, ng, nh, cF, dB, x5, x6, x7, x8, x9, ya, ni int32
	var nj, dC, fV, nk, nl, nm, yb, nn, yc, no, yd, ye, fW, dD, yf, yg int32
	var fX, yh, T, fY, np, nq, fZ, nr, ns, yi, yj, yk, yl, nt, nu, nv int32
	var nw, nx, cG, ym, yn, yo, yp, cH, yq, f0, cI, ny, nz, cJ, cK, yr int32
	var ys, bn, nA, nB, nC, yt, yu, bo, yv, nD, f1, nE, nF, nG, nH, yw int32
	var bp, yx, yy, yz, nI, nJ, yA, dE, nK, nL, nM, dF, nN, yB, nO, yC int32
	var yD, nP, yE, nQ, f2, yF, nR, yG, yH, n, nS, nT, yI, yJ, yK, yL int32
	var nU, nV, nW, nX, nY, dG, nZ, yM, f3, n0, yN, yO, n1, n2, n3, yP int32
	var n4, yQ, yR, yS, f4, n5, n6, n7, n8, Q, n9, yT, oa, yU, ob, yV int32
	var yW, dH, oc, od, oe, f5, of, og, aF, oh, f6, yX, yY, G, yZ, oi int32
	var y0, oj, y1, y2, aG, ok, y3, dI, y4, y5, y6, ol, ad, om, on, y7 int32
	var dJ, y8, y9, za, oo, an, f7, zb, zc, zd, op, ze, zf, oq, or, os int32
	var ot, ou, bq, ov, ow, ox, oy, zg, zh, f8, cL, oz, oA, f9, ga, oB int32
	var oC, aH, dK, dL, zi, zj, zk, oD, oE, oF, oG, oH, dM, gb, oI, oJ int32
	var zl, oK, zm, oL, zn, zo, aI, oM, oN, oO, zp, oP, cM, zq, zr, zs int32
	var cN, zt, zu, oQ, zv, oR, zw, zx, aJ, gc, zy, br, gd, oS, oT, oU int32
	var oV, zz, oW, zA, oX, zB, zC, aK, oY, oZ, o0, o1, o2, o3, o4, zD int32
	var o5, zE, o6, zF, zG, ao, ge, gf, zH, o7, zI, o8, zJ, zK, aL, o9 int32
	var pa, pb, pc, pd, pe, gg, zL, zM, dN, o, pf, zN, pg, zO, ph, zP int32
	var zQ, dO, gh, pi, zR, dP, gi, zS, zT, zU, pj, gj, pk, pl, gk, gl int32
	var pm, zV, zW, pn, zX, po, pp, gm, pq, pr, gn, gp, zY, zZ, ap, ps int32
	var z0, pt, z1, pu, z2, z3, D, pv, pw, px, py, pz, z4, z5, cO, z6 int32
	var z7, z8, pA, pB, pC, pD, pE, pF, gq, z9, aM, Aa, Ab, Ac, cP, pG int32
	var Ad, pH, Ae, Af, cQ, gr, pI, pJ, pK, pL, gs, pM, pN, gt, pO, pP int32
	var pQ, pR, pS, aq, Ag, pT, Ah, pU, Ai, dQ, gu, Aj, Ak, U, Al, pV int32
	var Am, pW, An, Ao, dR, Ap, dS, Aq, Ar, As, pX, ar, gv, pY, pZ, p0 int32
	var p1, At, Au, p2, Av, p3, p4, p5, p6, Aw, Ax, gw, cR, p7, p8, gx int32
	var gy, p9, qa, aN, dT, dU, Ay, Az, bs, AA, gz, qb, qc, qd, qe, dV int32
	var qf, qg, AB, aO, qh, AC, AD, bt, qi, qj, qk, ql, qm, as, AE, AF int32
	var AG, AH, qn, qo, qp, AI, qq, qr, AJ, qs, AK, qt, AL, qu, AM, AN int32
	var qv, AO, qw, gA, AP, qx, AQ, AR, dW, qy, qz, l, AS, AT, AU, qA int32
	var AV, qB, qC, qD, dX, AW, AX, qE, AY, qF, AZ, A0, ae, gB, bu, A1 int32
	var gC, A2, qG, A3, A4, A5, A6, gD, qH, qI, gE, A7, A8, A9, qJ, gF int32
	var qK, qL, Ba, gG, qM, bv, gH, qN, qO, Bb, qP, qQ, qR, Bc, gI, Bd int32
	var qS, Be, Bf, Bg, Bh, bw, qT, Bi, Bj, Bk, Bl, Bm, qU, qV, qW, dY int32
	var qX, bx, gJ, qY, qZ, at, Bn, Bo, q0, gK, gL, Bp, Bq, by, gM, Br int32
	var Bs, gN, cS, q1, q2, gO, gP, gQ, q3, q4, cT, dZ, d0, Bt, Bu, Bv int32
	var q5, q6, q7, gR, q8, q9, ra, aP, aQ, aR, bz, aS, cU, cV, cW, cX int32
	var rb, gS, gT, gU, rc, rd, re, rf, gV, gW, gX, gY, rg, d1, d2, d3 int32
	var rh, cY, cZ, ri, rj, d4, d5, d6, rk, rl, rm, gZ, g0, g1, g2, aT int32
	var aU, aV, aW, aX, rn, c0, c1, c2, ro, V, W, X, Y, Z, rp, rq int32
	var rr, rs, d7, d8, d9, ea, eb, g3, c3, c4, au, av, aw, bA, rt, ru int32
	var H, I, g4, g5, g6, bB, g7, rv, rw, rx, ry, rz, c5, p, q, r int32
	var J, s, t, u, v, w, x, y, ec, rA, rB, rC, rD, rE, ed, rF int32
	var rG, rH, rI, rJ, rK, rL, ee, rM, rN, rO, rP, rQ, rR, rS, rT, Bw int32
	var Bx, ef, rU, rV, rW, rX, rY, bC, eg, eh, By, Bz, ei, rZ, r0, r1 int32
	var r2, r3, r4, g8, c6, r5, ej, r6, r7, r8, r9, c7, sa, sb, sc, c8 int32
	var sd, se, sf, sg, sh, si, sj, sk, af, aY, aZ, sl, sm, g, h, i int32
	var j, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, sn, g9, ha int32
	var hb, hc, bP, hd, he, hf, bQ, hg, hh, hi, bR, ek, so, sp, sq, sr int32
	var ss, st, el, su, sv, sw, sx, em, sy, sz, sA, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var sB, sC, ey, a0, a1, ez, bS, a2, a3, a4, a5, a6, sD, sE, sF, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS int32
	var BA, BB, sT, sU int64
	var BC float64
	_, _ = sX, Bz
	eA = 0
	sV = m.G0
	b = sV - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	ht = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[243])))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[244])))
	if hu < 1 {
		goto aD
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if sW != 12 {
		goto aD
	}
	hv = m.G1
	hw = hu + -1
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[244]))) = hw
	bT = *(*int32)(unsafe.Add(a, uint32(hv+931188+hw<<2)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	sX = m.Env.PyObject_Init(m, bT, c9)
	a = m.M
	m.Env.PyObject_GC_Track(m, bT)
	a = m.M
	d = bT
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hD + 1
c7:
	hE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hE {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hE + 1
c8:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eB {
		hG = eB
		goto c9
	}
	hF = eB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hF
	hG = hF
c9:
	sZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[246])))
	if l2 == hH {
		eE = hG
		goto aE
	}
	s0 = m.G5
	if l2 == s0 {
		goto da
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s2 = m.G14
	if s1 != s2 {
		goto db
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s3 != 1 {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eC = bU & 32
	hI = int32(uint32(bU)>>2) & 7
	if hI == 1 {
		goto dc
	}
	if hI != 2 {
		goto dd
	}
	if eC == 0 {
		goto de
	}
	if bU&64 != 0 {
		goto df
	}
	hJ = 28
dg:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hJ))))
	bV = s4
t:
	if bV == 114 {
		goto aG
	}
aF:
	hP = 0
	th = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[247])))
	if l2 == hQ {
		bY = hP
		goto u
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tj = m.G14
	if ti != tj {
		goto dh
	}
	tk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tk != 1 {
		goto di
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eD = bW & 32
	hR = int32(uint32(bW)>>2) & 7
	if hR == 1 {
		goto dj
	}
	if hR != 2 {
		goto dk
	}
	if eD == 0 {
		goto dl
	}
	if bW&64 != 0 {
		goto dm
	}
	hS = 28
dn:
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hS))))
	bX = tl
v:
	if bX == 119 {
		bY = hP
		goto u
	}
di:
	bY = 1
u:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hZ {
		goto aH
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h0
	if h0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	if bY == 0 {
		goto w
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G26
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	b0 = Fn10894(m, tx, b+20, -2147483647)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, ty)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	da = 1735
	if b0 == bZ {
		N = bZ
		O = d
		P = da
		goto b
	}
	a7 = 0
	Fn10935(m, b0, a7, a7, a7)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		N = a7
		O = d
		P = da
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		N = a7
		O = d
		P = da
		goto b
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = a7
	h = d
	i = 0
	j = da
a:
	bD = 0
	bE = g
	bF = l3
	bG = bD
	bH = h
	bI = bD
	bJ = i
	bK = j
	bL = bD
	bM = bD
	bN = bD
	bO = bD
l:
	sn = 0
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	bP = bI
	hd = bJ
	he = bK
	hf = bL
	bQ = sn
	hg = bM
	hh = bN
	hi = bO
	bR = sn
aI:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ek == 0 {
		goto G
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto G
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
G:
	if bP == 0 {
		goto H
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sq {
		goto H
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = sr
	if sr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
H:
	if bQ == 0 {
		goto I
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ss {
		goto I
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = st
	if st != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
I:
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if el == 0 {
		goto J
	}
	su = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < su {
		goto J
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sv
	if sv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sw {
		goto K
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sx
	if sx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	em = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if em == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sy {
		goto L
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sz
	if sz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
L:
	sA = m.G1
	Fn10885(m, sA+39363, he, sA+2805)
	a = m.M
	hj = g9
	hk = 0
	hl = ha
	hm = hb
	hn = hc
	ho = hd
	hp = hf
	hq = hg
	hr = hh
	hs = hi
do:
	if hj == 0 {
		ey = hk
		a0 = hl
		a1 = hm
		ez = b
		bS = hn
		a2 = ho
		a3 = hp
		a4 = hq
		a5 = hr
		a6 = hs
		goto M
	}
	en = hj
	eo = hk
	ep = hl
	eq = hm
	er = b
	es = hn
	et = ho
	eu = hp
	ev = hq
	ew = hr
	ex = hs
dp:
	sB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sB {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sC
	if sC != 0 {
		ey = eo
		a0 = ep
		a1 = eq
		ez = er
		bS = es
		a2 = et
		a3 = eu
		a4 = ev
		a5 = ew
		a6 = ex
		goto M
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	ey = eo
	a0 = ep
	a1 = eq
	ez = er
	bS = es
	a2 = et
	a3 = eu
	a4 = ev
	a5 = ew
	a6 = ex
M:
	if a2 == 0 {
		goto N
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sD {
		goto N
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sE
	if sE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	sF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < sF {
		goto O
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sG
	if sG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if a3 == 0 {
		goto P
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < sH {
		goto P
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = sI
	if sI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	if a4 == 0 {
		goto Q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sJ {
		goto Q
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = sK
	if sK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	if a5 == 0 {
		goto R
	}
	sL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < sL {
		goto R
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sM
	if sM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
R:
	if a6 == 0 {
		goto S
	}
	sN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sN {
		goto S
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sO
	if sO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
S:
	if a0 == 0 {
		goto T
	}
	sP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sP {
		goto T
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sQ
	if sQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	sR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sR {
		goto aJ
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sS
	if sS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aJ:
	m.G0 = ez + 64
	return ey
g:
	sl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sl {
		goto aK
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sm
	if sm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	g = aZ
	h = d
	i = 0
	j = aY
	goto a
aL:
	g = sk
	h = d
	i = 0
	j = 1736
	goto a
aM:
	g = il
	h = d
	i = 0
	j = 1743
	goto a
aN:
	g = c
	h = d
	i = 0
	j = 1764
	goto a
aO:
	g9 = c
	ha = l3
	hb = sd
	hc = d
	bP = E
	hd = se
	he = 1765
	hf = sf
	bQ = ai
	hg = sg
	hh = sh
	hi = si
	bR = sj
	goto aI
aP:
	c8 = 0
	sd = c8
	se = sc
	sf = c8
	sg = c8
	sh = c8
	si = c8
	sj = az
	goto aO
dq:
	dh = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	di = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	e7 = v9
dr:
	aA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if aA == 0 {
		goto ds
	}
	wa = m.G5
	if aA != wa {
		goto dt
	}
ds:
	kB = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if kB != 0 {
		e7 = kB
		goto dr
	}
	e8 = 0
	fa = e8
	bh = e8
	bi = e8
du:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
dv:
	kF = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[249])))
	fb = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[250])))
	wd = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, wc, fb, wd)
	a = m.M
	if cn == 0 {
		goto dw
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kG {
		bj = cn
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = kG + 1
	bj = cn
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	wj = m.Env.PyObject_VectorcallMethod(m, wi, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wj
	kJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kJ {
		goto aR
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kK
	if kK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	kL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB != 0 {
		goto dx
	}
	dj = 0
	rv = dj
	rw = 1768
	rx = dj
	ry = dj
	rz = dj
dy:
	c5 = 0
	p = l3
	q = c5
	r = rv
	J = rw
	s = c5
	t = c5
	u = c5
	v = c5
	w = rx
	x = ry
	y = rz
c:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ec == 0 {
		goto U
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rA {
		goto U
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rB
	if rB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
U:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rC
	if x == rC {
		goto V
	}
	rD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rD {
		goto V
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rE
	if rE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ed == 0 {
		goto W
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rF {
		goto W
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rG
	if rG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
W:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rH
	if r == rH {
		goto X
	}
	rI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rI {
		goto X
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rJ
	if rJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if y == 0 {
		goto Y
	}
	rK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < rK {
		goto Y
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = rL
	if rL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ee == 0 {
		goto Z
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rM {
		goto Z
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rN
	if rN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Z:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rO
	if w == rO {
		goto aa
	}
	rP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rP {
		goto aa
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rQ
	if rQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	rR = m.G1
	Fn10885(m, rR+39363, J, rR+2805)
	a = m.M
	Fn10886(m, di, b+52, b+60, b+56)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rS {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = rS + 1
dz:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rT
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ef = m.Env.PyObject_VectorcallMethod(m, Bx, b+8, int32(-2147483647), rT)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rU {
		goto aT
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rV
	if rV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	if ef != 0 {
		goto dA
	}
	c6 = 1826
dB:
	r5 = *(*int32)(unsafe.Add(a, uint32(di)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = fa
	if ej == 0 {
		goto ab
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < r6 {
		goto ab
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = r7
	if r7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ab:
	if bh == 0 {
		goto ac
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < r8 {
		goto ac
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = r9
	if r9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ac:
	c7 = 0
	if bi == c7 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sa {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sb
	if sb != 0 {
		bE = c
		bF = p
		bG = q
		bH = d
		bI = c7
		bJ = e
		bK = c6
		bL = s
		bM = t
		bN = u
		bO = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bE = c
	bF = p
	bG = q
	bH = d
	bI = c7
	bJ = e
	bK = c6
	bL = s
	bM = t
	bN = u
	bO = v
	goto l
b:
	g = N
	h = O
	i = 0
	j = P
	goto a
aD:
	sY = *(*int32)(unsafe.Add(a, uint32(c9)+152))
	hx = m.T0[sY].(func(*base.Module, int32, int32) int32)(m, c9, 0)
	a = m.M
	if hx != 0 {
		d = hx
		goto c6
	}
	hy = 1718
	hz = 0
	hA = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < hB {
		N = hz
		O = hA
		P = hy
		goto b
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = hB + 1
	g = hz
	h = hC
	i = 0
	j = hy
	goto a
w:
	tz = m.G5
	tA = m.G10
	tB = m.G9
	h4 = base.B2i32(l3 == tB) | (base.B2i32(l3 == tA) | base.B2i32(l3 == tz))
	if h4 != 1 {
		goto dC
	}
	tC = m.G9
	h7 = base.B2i32(l3 == tC)
dD:
	if h7 == 0 {
		goto x
	}
	tD = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[247])))
	if l2 == h8 {
		goto ad
	}
	tE = m.G5
	if l2 == tE {
		goto x
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G14
	if tF != tG {
		goto dE
	}
	tH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tH != 1 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eF = b1 & 32
	h9 = int32(uint32(b1)>>2) & 7
	if h9 == 1 {
		goto dF
	}
	if h9 != 2 {
		goto dG
	}
	if eF == 0 {
		goto dH
	}
	if b1&64 != 0 {
		goto dI
	}
	ia = 28
dJ:
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ia))))
	b2 = tI
y:
	if b2 == 119 {
		goto ad
	}
x:
	tW = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[253])))
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if ik == 0 {
		goto dK
	}
	tY = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, eG, ij)
	a = m.M
	K = tY
dL:
	il = 0
	if K != 0 {
		goto dM
	}
	g = il
	h = d
	i = 0
	j = 1738
	goto a
aE:
	if 1073741823 < eE {
		goto w
	}
	h3 = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h3
	if h3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto w
aU:
	af = l2
	aY = 1734
	aZ = hY
	goto g
da:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[247])))
	tg = m.G5
	bY = base.B2i32(tf != tg)
	goto u
aG:
	td = *(*int32)(unsafe.Add(a, uint32(l2)))
	eE = td
	goto aE
db:
	hN = 0
	tc = m.Env.PyObject_RichCompare(m, l2, hH, int32(3))
	a = m.M
	hO = Fn11058(m, tc)
	a = m.M
	if hO < hN {
		hY = hN
		goto aU
	}
	if hO != 0 {
		goto aF
	}
	goto aG
dd:
	if eC == 0 {
		goto dN
	}
	if bU&64 != 0 {
		goto dO
	}
	hL = 28
dP:
	hM = l2 + hL
dQ:
	tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	bV = tb
	goto t
de:
	s8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(s8))))
	bV = s9
	goto t
dc:
	if eC == 0 {
		goto dR
	}
	if bU&64 != 0 {
		goto dS
	}
	hK = 28
dT:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hK))))
	bV = s5
	goto t
df:
	hJ = 20
	goto dg
dR:
	s6 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(s6))))
	bV = s7
	goto t
dS:
	hK = 20
	goto dT
dN:
	ta = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hM = ta
	goto dQ
dO:
	hL = 20
	goto dP
dh:
	hW = 0
	tt = m.Env.PyObject_RichCompare(m, l2, hQ, int32(3))
	a = m.M
	hX = Fn11058(m, tt)
	a = m.M
	if hW <= hX {
		bY = hX
		goto u
	}
	hY = hW
	goto aU
dk:
	if eD == 0 {
		goto dU
	}
	if bW&64 != 0 {
		goto dV
	}
	hU = 28
dW:
	hV = l2 + hU
dX:
	ts = *(*int32)(unsafe.Add(a, uint32(hV)))
	bX = ts
	goto v
dl:
	tp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(tp))))
	bX = tq
	goto v
dj:
	if eD == 0 {
		goto dY
	}
	if bW&64 != 0 {
		goto dZ
	}
	hT = 28
d0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hT))))
	bX = tm
	goto v
dm:
	hS = 20
	goto dn
dY:
	tn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn))))
	bX = to
	goto v
dZ:
	hT = 20
	goto d0
dU:
	tr = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hV = tr
	goto dX
dV:
	hU = 20
	goto dW
dC:
	h5 = 0
	h6 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if h6 < h5 {
		sk = h5
		goto aL
	}
	h7 = h6
	goto dD
ad:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tS
	tT = m.G26
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	b4 = Fn10894(m, tU, b+20, -2147483647)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, tV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	db = 1737
	if b4 == b3 {
		N = b3
		O = d
		P = db
		goto b
	}
	a8 = 0
	Fn10935(m, b4, a8, a8, a8)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ih {
		N = a8
		O = d
		P = db
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ii
	if ii != 0 {
		N = a8
		O = d
		P = db
		goto b
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	g = a8
	h = d
	i = 0
	j = db
	goto a
dE:
	ie = 0
	tQ = m.Env.PyObject_RichCompare(m, l2, h8, int32(2))
	a = m.M
	ig = Fn11058(m, tQ)
	a = m.M
	if ig < ie {
		sk = ie
		goto aL
	}
	if ig == 0 {
		goto x
	}
	goto ad
dG:
	if eF == 0 {
		goto d1
	}
	if b1&64 != 0 {
		goto d2
	}
	ic = 28
d3:
	id = l2 + ic
d4:
	tP = *(*int32)(unsafe.Add(a, uint32(id)))
	b2 = tP
	goto y
dH:
	tM = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(tM))))
	b2 = tN
	goto y
dF:
	if eF == 0 {
		goto d5
	}
	if b1&64 != 0 {
		goto d6
	}
	ib = 28
d7:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ib))))
	b2 = tJ
	goto y
dI:
	ia = 20
	goto dJ
d5:
	tK = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(tK))))
	b2 = tL
	goto y
d6:
	ib = 20
	goto d7
d1:
	tO = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	id = tO
	goto d4
d2:
	ic = 20
	goto d3
dK:
	tZ = m.Env.PyObject_GetAttr(m, eG, ij)
	a = m.M
	K = tZ
	goto dL
dM:
	t0 = m.G9
	if K == t0 {
		goto aV
	}
	t1 = m.G10
	if K == t1 {
		goto aV
	}
	t2 = m.G5
	if K != t2 {
		goto d8
	}
aV:
	t3 = m.G9
	io = base.B2i32(K == t3)
d9:
	ip = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ip {
		goto aW
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iq
	if iq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	if io != 0 {
		goto ea
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t5
	t6 = m.G26
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	b6 = Fn10894(m, t7, b+20, -2147483647)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	dc = 1739
	if b6 == b5 {
		N = b5
		O = d
		P = dc
		goto b
	}
	a9 = 0
	Fn10935(m, b6, a9, a9, a9)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ir {
		N = a9
		O = d
		P = dc
		goto b
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = is
	if is != 0 {
		N = a9
		O = d
		P = dc
		goto b
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	g = a9
	h = d
	i = 0
	j = dc
	goto a
d8:
	im = 0
	in = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if im <= in {
		io = in
		goto d9
	}
	af = K
	aY = 1738
	aZ = im
	goto g
ea:
	it = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[249])))
	eH = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[256])))
	ua = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, t9, eH, ua)
	a = m.M
	if b7 == 0 {
		goto eb
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iu {
		ax = b7
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = iu + 1
	ax = b7
aX:
	ix = m.Env.PyObject_IsInstance(m, l1, ax)
	a = m.M
	if ix != -1 {
		goto ec
	}
	af = ax
	aY = 1743
	aZ = 0
	goto g
eb:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto ed
	}
	ub = m.G18
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_GivenExceptionMatches(m, iv, uc)
	a = m.M
	if ud == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	iw = Fn10904(m, eH)
	a = m.M
	if iw == 0 {
		goto aM
	}
	ax = iw
	goto aX
ec:
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iy {
		goto aY
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iz
	if iz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aY:
	if ix == 0 {
		goto ee
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iA {
		c = l1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iA + 1
	c = l1
m:
	uS = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[247])))
	if l2 == ji {
		goto ae
	}
	uT = m.G5
	if l2 == uT {
		goto af
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uV = m.G14
	if uU != uV {
		goto ef
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uW != 1 {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eP = cc & 32
	jj = int32(uint32(cc)>>2) & 7
	if jj == 1 {
		goto eg
	}
	if jj != 2 {
		goto eh
	}
	if eP == 0 {
		goto ei
	}
	if cc&64 != 0 {
		goto ej
	}
	jk = 28
ek:
	uX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+jk))))
	cd = uX
z:
	if cd == 119 {
		goto ae
	}
af:
	va = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[257])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if jB == 0 {
		goto el
	}
	vc = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, eR, jA)
	a = m.M
	L = vc
em:
	jC = 0
	if L != 0 {
		goto en
	}
	g = c
	h = d
	i = jC
	j = 1757
	goto a
ee:
	ue = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[247])))
	if l2 == iB {
		goto ag
	}
	uf = m.G5
	if l2 == uf {
		goto ah
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uh = m.G14
	if ug != uh {
		goto eo
	}
	ui = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ui != 1 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eI = b8 & 32
	iC = int32(uint32(b8)>>2) & 7
	if iC == 1 {
		goto ep
	}
	if iC != 2 {
		goto eq
	}
	if eI == 0 {
		goto er
	}
	if b8&64 != 0 {
		goto es
	}
	iD = 28
et:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iD))))
	b9 = uj
A:
	if b9 == 119 {
		goto ag
	}
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = jd + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	je = 0
	jf = m.Env.PyObject_VectorcallMethod(m, uR, b+16, int32(-2147483646), je)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jg {
		goto aZ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jh
	if jh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	if jf != 0 {
		c = jf
		goto m
	}
	g = 0
	h = d
	i = je
	j = 1752
	goto a
ag:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iJ
	iK = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[249])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[256])))
	ut = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, us, eJ, ut)
	a = m.M
	if ca == iJ {
		goto ev
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iL {
		aa = ca
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iL + 1
	aa = ca
a0:
	ux = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	uy = m.G23
	if ux == uy {
		goto ew
	}
	iS = b + 20
	cb = aa
	iT = -2147483647
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uz
	z = Fn10894(m, cb, iS, iT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dd == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ai:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iW {
		goto a1
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iX
	if iX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a1:
	if z != 0 {
		goto ey
	}
	g = 0
	h = d
	i = eM
	j = 1747
	goto a
eo:
	iH = 0
	ur = m.Env.PyObject_RichCompare(m, l2, iB, int32(2))
	a = m.M
	iI = Fn11058(m, ur)
	a = m.M
	if iH <= iI {
		goto ez
	}
	g = iH
	h = d
	i = 0
	j = 1746
	goto a
eq:
	if eI == 0 {
		goto eA
	}
	if b8&64 != 0 {
		goto eB
	}
	iF = 28
eC:
	iG = l2 + iF
eD:
	uq = *(*int32)(unsafe.Add(a, uint32(iG)))
	b9 = uq
	goto A
er:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(un))))
	b9 = uo
	goto A
ep:
	if eI == 0 {
		goto eE
	}
	if b8&64 != 0 {
		goto eF
	}
	iE = 28
eG:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iE))))
	b9 = uk
	goto A
es:
	iD = 20
	goto et
eE:
	ul = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	b9 = um
	goto A
eF:
	iE = 20
	goto eG
eA:
	up = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iG = up
	goto eD
eB:
	iF = 20
	goto eC
ez:
	if iI == 0 {
		goto ah
	}
	goto ag
a2:
	jc = 0
	g = jc
	h = d
	i = jc
	j = 1747
	goto a
ev:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto eH
	}
	uu = m.G18
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = m.Env.PyErr_GivenExceptionMatches(m, iM, uv)
	a = m.M
	if uw == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eH:
	iN = Fn10904(m, eJ)
	a = m.M
	if iN == 0 {
		goto a2
	}
	aa = iN
	goto a0
ew:
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < iO {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = iO + 1
eI:
	iP = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iP {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iP + 1
eJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iQ {
		goto a3
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iR
	if iR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	iS = b + 16
	cb = eL
	iT = 2
	goto ex
ey:
	uA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[259])))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uB = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if iZ == 0 {
		goto eK
	}
	uC = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, eN, iY)
	a = m.M
	ag = uC
eL:
	if ag != 0 {
		goto eM
	}
	g = z
	h = d
	i = eM
	j = 1748
	goto a
eK:
	uD = m.Env.PyObject_GetAttr(m, eN, iY)
	a = m.M
	ag = uD
	goto eL
eM:
	uE = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[260])))
	uF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if i1 == 0 {
		goto eN
	}
	uG = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, z, i0, ag)
	a = m.M
	i2 = uG
eO:
	if 0 <= i2 {
		goto eP
	}
	af = ag
	aY = 1748
	aZ = z
	goto g
eN:
	uH = m.Env.PyObject_SetAttr(m, z, i0, ag)
	a = m.M
	i2 = uH
	goto eO
eP:
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	uI = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[261])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if i6 == 0 {
		goto eQ
	}
	uK = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, eO, i5)
	a = m.M
	ah = uK
eR:
	if ah != 0 {
		goto eS
	}
	g = z
	h = d
	i = 0
	j = 1749
	goto a
eQ:
	uL = m.Env.PyObject_GetAttr(m, eO, i5)
	a = m.M
	ah = uL
	goto eR
eS:
	uM = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[262])))
	uN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(uN)+76))
	if i8 == 0 {
		goto eT
	}
	uO = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, z, i7, ah)
	a = m.M
	i9 = uO
eU:
	if 0 <= i9 {
		goto eV
	}
	af = ah
	aY = 1749
	aZ = z
	goto g
eT:
	uP = m.Env.PyObject_SetAttr(m, z, i7, ah)
	a = m.M
	i9 = uP
	goto eU
eV:
	ja = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ja {
		c = z
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jb
	if jb != 0 {
		c = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = z
	goto m
eW:
	vP = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[263])))
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if kc == 0 {
		goto eX
	}
	vR = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, c, kb)
	a = m.M
	dg = vR
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	if dg != 0 {
		goto eZ
	}
	be = 0
	g9 = c
	ha = l3
	hb = be
	hc = d
	bP = E
	hd = df
	he = eY
	hf = be
	bQ = ai
	hg = be
	hh = be
	hi = be
	bR = be
	goto aI
a5:
	cj = 0
	bE = c
	bF = l3
	bG = cj
	bH = d
	bI = j8
	bJ = j9
	bK = ka
	bL = cj
	bM = cj
	bN = cj
	bO = cj
	goto l
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jq {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jq + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	u6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	if ce == 0 {
		jz = ay
		goto e1
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jr {
		js = ce
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jr + 1
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	js = u7
e2:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[265])))
	jt = m.Env.PyObject_VectorcallMethod(m, u9, b+16, int32(-2147483646), js)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ju {
		goto a6
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jv
	if jv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jw {
		goto a7
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jx
	if jx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a7:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jt != 0 {
		goto e3
	}
	jz = jy
e1:
	j8 = jz
	j9 = 0
	ka = 1755
	goto a5
ef:
	jo = 0
	u5 = m.Env.PyObject_RichCompare(m, l2, ji, int32(2))
	a = m.M
	jp = Fn11058(m, u5)
	a = m.M
	if jo <= jp {
		goto e4
	}
	g = c
	h = d
	i = jo
	j = 1754
	goto a
eh:
	if eP == 0 {
		goto e5
	}
	if cc&64 != 0 {
		goto e6
	}
	jm = 28
e7:
	jn = l2 + jm
e8:
	u4 = *(*int32)(unsafe.Add(a, uint32(jn)))
	cd = u4
	goto z
ei:
	u1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(u1))))
	cd = u2
	goto z
eg:
	if eP == 0 {
		goto e9
	}
	if cc&64 != 0 {
		goto fa
	}
	jl = 28
fb:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+jl))))
	cd = uY
	goto z
ej:
	jk = 20
	goto ek
e9:
	uZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(uZ))))
	cd = u0
	goto z
fa:
	jl = 20
	goto fb
e5:
	u3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	jn = u3
	goto e8
e6:
	jm = 20
	goto e7
e4:
	if jp == 0 {
		goto af
	}
	goto ae
e3:
	bb = 0
	en = c
	eo = jt
	ep = l3
	eq = bb
	er = b
	es = d
	et = bb
	eu = bb
	ev = bb
	ew = bb
	ex = bb
	goto dp
el:
	vd = m.Env.PyObject_GetAttr(m, eR, jA)
	a = m.M
	L = vd
	goto em
en:
	ve = m.G9
	if L == ve {
		goto a8
	}
	vf = m.G10
	if L == vf {
		goto a8
	}
	vg = m.G5
	if L != vg {
		goto fc
	}
a8:
	vh = m.G9
	jE = base.B2i32(L == vh)
fd:
	jF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jF {
		goto a9
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jG
	if jG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	if jE == 0 {
		goto fe
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vj
	vk = m.G26
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	cg = Fn10894(m, vl, b+20, -2147483647)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	de = 1758
	if cg == cf {
		g = c
		h = d
		i = cf
		j = de
		goto a
	}
	bc = 0
	Fn10935(m, cg, bc, bc, bc)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		g = c
		h = d
		i = bc
		j = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	g = c
	h = d
	i = bc
	j = de
	goto a
fc:
	jD = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= jD {
		jE = jD
		goto fd
	}
	af = L
	aY = 1757
	aZ = c
	goto g
fe:
	vn = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[267])))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(vo)+72))
	if jK == 0 {
		goto ff
	}
	vp = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, eS, jJ)
	a = m.M
	A = vp
fg:
	jL = 1763
	if A == 0 {
		g = c
		h = d
		i = jC
		j = jL
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vr = m.G12
	vs = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[268])))
	if jM != vr {
		goto fh
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if eT&1 == 0 {
		goto fi
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jN {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jN + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
fk:
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ba
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jT
	if jT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vC = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[267])))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(vD)+76))
	if jW == 0 {
		goto fl
	}
	vE = m.T0[jW].(func(*base.Module, int32, int32, int32) int32)(m, eU, jU, jV)
	a = m.M
	jX = vE
fm:
	jY = 0
	if jX < jY {
		g = c
		h = d
		i = jY
		j = jL
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jZ {
		goto bb
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = j0
	if j0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bb:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j1
	j2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[249])))
	eW = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[269])))
	vH = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vG, eW, vH)
	a = m.M
	if ci == j1 {
		goto fn
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		E = ci
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = j3 + 1
	E = ci
bc:
	vL = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[253])))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if j7 == 0 {
		goto fo
	}
	vN = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, eX, j6)
	a = m.M
	ai = vN
fp:
	eY = 1764
	df = 0
	if ai != 0 {
		goto eW
	}
	j8 = E
	j9 = df
	ka = eY
	goto a5
ff:
	vq = m.Env.PyObject_GetAttr(m, eS, jJ)
	a = m.M
	A = vq
	goto fg
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	if bd != 0 {
		goto fk
	}
	af = A
	aY = 1763
	aZ = c
	goto g
fq:
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jO != 0 {
		goto fr
	}
	jR = jQ
fs:
	vB = m.Env.PyLong_FromLong(m, jR+1)
	a = m.M
	bd = vB
	goto n
fh:
	vy = m.G34
	if jM != vy {
		goto ft
	}
	BC = *(*float64)(unsafe.Add(a, uint32(A)+8))
	vz = m.Env.PyFloat_FromDouble(m, base.F64_add(BC, float64(1)))
	a = m.M
	bd = vz
	goto n
fi:
	jO = eT & 2
	jP = int32(uint32(eT) >> 3)
	if jP == 1 {
		goto fq
	}
	if jP != 2 {
		goto fu
	}
	BA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+16)))
	BB = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	sT = BA<<30 | BB
	if jO != 0 {
		goto fv
	}
	sU = sT
fw:
	vt = m.Env.PyLong_FromLongLong(m, sU+1)
	a = m.M
	bd = vt
	goto n
fu:
	vu = m.G12
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+48))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = m.T0[vw].(func(*base.Module, int32, int32) int32)(m, A, ch)
	a = m.M
	bd = vx
	goto n
fv:
	sU = 0 - sT
	goto fw
ft:
	vA = m.Env.PyNumber_InPlaceAdd(m, A, ch)
	a = m.M
	bd = vA
	goto n
fr:
	jR = 0 - jQ
	goto fs
fl:
	vF = m.Env.PyObject_SetAttr(m, eU, jU, jV)
	a = m.M
	jX = vF
	goto fm
fn:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		goto fx
	}
	vI = m.G18
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_GivenExceptionMatches(m, j4, vJ)
	a = m.M
	if vK == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	j5 = Fn10904(m, eW)
	a = m.M
	if j5 == 0 {
		goto aN
	}
	E = j5
	goto bc
fo:
	vO = m.Env.PyObject_GetAttr(m, eX, j6)
	a = m.M
	ai = vO
	goto fp
eX:
	vS = m.Env.PyObject_GetAttr(m, c, kb)
	a = m.M
	dg = vS
	goto eY
eZ:
	vT = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[270])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vU = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if ke == 0 {
		goto fy
	}
	vV = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, eZ, kd)
	a = m.M
	az = vV
fz:
	if az != 0 {
		goto fA
	}
	bf = 0
	sd = bf
	se = df
	sf = bf
	sg = bf
	sh = bf
	si = bf
	sj = bf
	goto aO
fy:
	vW = m.Env.PyObject_GetAttr(m, eZ, kd)
	a = m.M
	az = vW
	goto fz
fA:
	vX = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[271])))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vY = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if kg == 0 {
		goto fB
	}
	vZ = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, e0, kf)
	a = m.M
	e1 = vZ
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		sc = df
		goto aP
	}
	e2 = 0
	ck = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[272])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[273])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[249])))
	v4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[274])))
	cl = Fn10895(m, ck+823752, e2, v1, d, v2, v3, v4)
	a = m.M
	if cl == e2 {
		sc = e2
		goto aP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v6 = m.G23
	if v5 == v6 {
		goto fD
	}
	cm = E
	bg = 0
	kl = -2147483643
	km = b + 16 | 4
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v7
	v8 = Fn10894(m, cm, km, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v8
	if bg == 0 {
		goto aj
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kn {
		goto aj
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ko
	if ko != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aj:
	kp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kp {
		goto bd
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kq
	if kq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kr {
		goto be
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ks
	if ks != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kt {
		goto bf
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ku
	if ku != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bf:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kv {
		goto bg
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = kw
	if kw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kx {
		goto bh
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ky
	if ky != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bh:
	kz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kz {
		goto bi
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kA
	if kA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bi:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto dq
	}
	N = c
	O = d
	P = eY
	goto b
fB:
	v0 = m.Env.PyObject_GetAttr(m, e0, kf)
	a = m.M
	e1 = v0
	goto fC
fD:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kh {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kh + 1
fF:
	ki = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ki {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ki + 1
fG:
	kj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kj {
		goto bj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kk
	if kk != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bj:
	cm = e3
	bg = e4
	kl = 6
	km = b + 16
	goto fE
dt:
	kC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kC {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kC + 1
fH:
	e9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kD + 1
fI:
	wb = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	fa = aA
	bh = e9
	bi = wb
	goto du
bk:
	g7 = 0
	rv = e
	rw = 1768
	rx = g7
	ry = g7
	rz = g7
	goto dy
dw:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto fJ
	}
	we = m.G18
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_GivenExceptionMatches(m, kH, wf)
	a = m.M
	if wg == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fJ:
	kI = Fn10904(m, fb)
	a = m.M
	if kI == 0 {
		goto bk
	}
	bj = kI
	goto aQ
dx:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	cp = 1769
	kN = m.Env.PyObject_Size(m, aB)
	a = m.M
	if kN == -1 {
		H = cp
		I = co
		goto d
	}
	kO = m.Env.PyLong_FromSsize_t(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kO
	if kO == 0 {
		H = cp
		I = co
		goto d
	}
	kP = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[249])))
	fc = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[250])))
	wl = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, wk, fc, wl)
	a = m.M
	if cq == 0 {
		goto fK
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kQ {
		B = cq
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kQ + 1
	B = cq
bl:
	wp = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if wp != C {
		goto fL
	}
	kT = m.G5
	if B != kT {
		goto bm
	}
	aj = 1
	R = kT
h:
	k5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k5 {
		goto bn
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k6
	if k6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	if aj != 0 {
		goto fM
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	cs = 1770
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[275])))
	ak = Fn10883(m, wB)
	a = m.M
	if ak == fi {
		H = cs
		I = fi
		goto d
	}
	wC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	wD = m.G23
	if wC == wD {
		goto fN
	}
	aC = ak
	dl = -2147483647
	dm = dh
ak:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wG
	cu = Fn10894(m, aC, dm, dl)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, wH)
	a = m.M
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto bp
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bp:
	if cu == 0 {
		rt = cs
		ru = ld
		goto bq
	}
	bk = 0
	Fn10935(m, cu, bk, bk, bk)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lg {
		H = cs
		I = bk
		goto d
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lh
	if lh != 0 {
		H = cs
		I = bk
		goto d
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	H = cs
	I = bk
d:
	g4 = H
	g5 = 0
	g6 = I
br:
	bB = 0
	p = l3
	q = aB
	r = bB
	J = g4
	s = bB
	t = bB
	u = bB
	v = bB
	w = g5
	x = g6
	y = bB
	goto c
fK:
	kR = m.Env.PyErr_Occurred(m)
	a = m.M
	if kR == 0 {
		goto fO
	}
	wm = m.G18
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_GivenExceptionMatches(m, kR, wn)
	a = m.M
	if wo == 0 {
		H = cp
		I = co
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fO:
	kS = Fn10904(m, fc)
	a = m.M
	if kS == 0 {
		H = cp
		I = co
		goto d
	}
	B = kS
	goto bl
bs:
	if cr == 0 {
		aj = kU
		R = C
		goto h
	}
	if cr == 1 {
		goto fP
	}
	k2 = cr<<2 + 8
	ff = C + k2
	fg = cr
	fh = B + k2
fQ:
	ww = *(*int32)(unsafe.Add(a, uint32(ff)))
	wx = *(*int32)(unsafe.Add(a, uint32(fh)))
	k3 = ww - wx
	if uint32(fg) < 2 {
		goto fR
	}
	k4 = -4
	if k3 == 0 {
		ff = ff + k4
		fg = fg + -1
		fh = fh + k4
		goto fQ
	}
fR:
	aj = base.B2i32(k3 == 0)
	R = C
	goto h
bt:
	k1 = 0
	if k1 <= fe {
		goto fS
	}
	g4 = cp
	g5 = k1
	g6 = B
	goto br
bm:
	wt = m.Env.PyObject_RichCompare(m, C, B, int32(3))
	a = m.M
	wu = Fn11058(m, wt)
	a = m.M
	fe = wu
	goto bt
fL:
	kU = 1
	if C == B {
		aj = kU
		R = C
		goto h
	}
	kV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	wq = m.G12
	if kV != wq {
		goto fT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dk != fd {
		goto fU
	}
	cr = int32(uint32(dk) >> 3)
	goto bs
fT:
	wr = m.G34
	if kV != wr {
		goto bm
	}
	ws = Fn11092(m, C, B)
	a = m.M
	fe = ws
	goto bt
fU:
	kW = 3
	kX = dk & kW
	if kX != fd&kW {
		aj = 0
		R = C
		goto h
	}
	kY = 3
	kZ = int32(uint32(dk) >> (uint(kY) % 32))
	k0 = 0
	if base.B2i32(kZ-int32(uint32(fd)>>(uint(kY)%32)) != k0)&base.B2i32(kX != 1) == k0 {
		cr = kZ
		goto bs
	}
	aj = 0
	R = C
	goto h
fS:
	wv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = base.B2i32(fe == 0)
	R = wv
	goto h
fP:
	wy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	wz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aj = base.B2i32(wy-wz == 0)
	R = C
	goto h
bq:
	g4 = rt
	g5 = ru
	g6 = 0
	goto br
fM:
	li = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[249])))
	fm = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[277])))
	wJ = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, wI, fm, wJ)
	a = m.M
	if cv == 0 {
		goto fV
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lj {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lj + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	dn = cv
fX:
	wN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[278])))
	wO = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	if ln == 0 {
		goto fY
	}
	wP = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, dn, lm)
	a = m.M
	fo = wP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = 1771
	if fo == 0 {
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lo = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lo {
		goto bv
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lp
	if lp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[249])))
	fr = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[279])))
	wS = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, wR, fr, wS)
	a = m.M
	if do == lq {
		goto f0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ls {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ls + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
f2:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wW = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	wX = m.G23
	if wW == wX {
		goto f3
	}
	dp = -2147483646
	al = 0
	dq = dh
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	wY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = Fn10894(m, wZ, dq, dp)
	a = m.M
	if al == 0 {
		goto am
	}
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto am
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lC = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lC {
		goto bw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = lD
	if lD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	fy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < lE {
		goto bx
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lF
	if lF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bx:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	if f == lG {
		rt = fp
		ru = bl
		goto bq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lH {
		goto by
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lI
	if lI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
by:
	lJ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[249])))
	fz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[280])))
	w1 = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, w0, fz, w1)
	a = m.M
	if cx == 0 {
		goto f4
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lK {
		ab = cx
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lK + 1
	ab = cx
bz:
	lN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+52))
	lP = *(*int32)(unsafe.Add(a, uint32(lN)+56))
	if lP == 0 {
		goto bA
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	if lQ == 0 {
		goto bA
	}
	w5 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	dr = w5
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	ds = 1772
	if dr != 0 {
		goto f5
	}
	au = ds
	av = bl
	aw = ab
i:
	bA = 0
	p = l3
	q = f
	r = bA
	J = au
	s = bA
	t = bA
	u = bA
	v = bA
	w = av
	x = aw
	y = bA
	goto c
fN:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < k9 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = k9 + 1
f6:
	la = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < la {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = la + 1
f7:
	fk = 2
	fl = b + 16
	lb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lb {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lc
	if lc != 0 {
		aC = ct
		dl = fk
		dm = fl
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ct
	dl = fk
	dm = fl
	goto ak
fV:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk == 0 {
		goto bC
	}
	wK = m.G18
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, lk, wL)
	a = m.M
	if wM != 0 {
		goto f8
	}
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ll
	H = 1771
	I = ll
	goto d
bC:
	fn = Fn10904(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	if fn != 0 {
		dn = fn
		goto fX
	}
	H = 1771
	I = 0
	goto d
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fY:
	wQ = m.Env.PyObject_GetAttr(m, dn, lm)
	a = m.M
	fo = wQ
	goto fZ
bu:
	H = fp
	I = 0
	goto d
f0:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto bD
	}
	wT = m.G18
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, lt, wU)
	a = m.M
	if wV != 0 {
		goto f9
	}
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lu
	H = fp
	I = lu
	goto d
bD:
	lv = Fn10904(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lv
	if lv == 0 {
		goto bu
	}
	goto f2
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
f3:
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lw {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lw + 1
ga:
	lx = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lx {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lx + 1
gb:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	fv = 3
	fw = b + 16
	ly = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ly {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = lz
	if lz != 0 {
		dp = fv
		al = cw
		dq = fw
		goto al
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	dp = fv
	al = cw
	dq = fw
	goto al
bE:
	au = 1772
	av = bl
	aw = 0
	goto i
f4:
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == 0 {
		goto gc
	}
	w2 = m.G18
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, lL, w3)
	a = m.M
	if w4 == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	lM = Fn10904(m, fz)
	a = m.M
	if lM == 0 {
		goto bE
	}
	ab = lM
	goto bz
bA:
	if lO == 0 {
		goto gd
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if w6 != 0 {
		w7 = Fn11056(m, f, ab)
		a = m.M
		dr = w7
		goto bB
	}
gd:
	w8 = Fn11057(m, f, ab)
	a = m.M
	dr = w8
	goto bB
f5:
	lR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lR {
		goto bF
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lS
	if lS != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bF:
	lT = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[249])))
	fA = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[281])))
	xa = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, w9, fA, xa)
	a = m.M
	if cy == 0 {
		goto ge
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lU {
		aD = cy
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU + 1
	aD = cy
bG:
	lX = 0
	xe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lY = Fn11093(m, xe, aD)
	a = m.M
	if lX <= lY {
		goto gf
	}
	au = ds
	av = lX
	aw = aD
	goto i
o:
	au = c3
	av = c4
	aw = 0
	goto i
ge:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV == 0 {
		goto gg
	}
	xb = m.G18
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, lV, xc)
	a = m.M
	if xd == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	lW = Fn10904(m, fA)
	a = m.M
	if lW == 0 {
		c3 = ds
		c4 = bl
		goto o
	}
	aD = lW
	goto bG
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lZ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lZ {
		goto bH
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = l5
	if l5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < l6 {
		goto bI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = l7
	if l7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bI:
	if lY == 0 {
		goto gh
	}
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fC
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[275])))
	cz = Fn10883(m, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	dt = 1773
	if cz == fC {
		c3 = dt
		c4 = fC
		goto o
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	xi = m.G23
	if xh != xi {
		du = -2147483647
		dv = dh
		goto an
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < l8 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = l8 + 1
gi:
	l9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < l9 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = l9 + 1
gj:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fE
	fG = 2
	fH = b + 16
	ma = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ma {
		du = fG
		dv = fH
		goto an
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mb
	if mb != 0 {
		du = fG
		dv = fH
		goto an
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	du = fG
	dv = fH
an:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xj
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cA = Fn10894(m, xm, dv, du)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10863(m, xn)
	a = m.M
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mc
	fI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	md = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < md {
		goto bJ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = me
	if me != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bJ:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mf
	if cA == mf {
		c3 = dt
		c4 = mc
		goto o
	}
	cB = 0
	Fn10935(m, cA, cB, cB, cB)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto gk
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh == 0 {
		m.Env.X_Py_Dealloc(m, cA)
		a = m.M
		au = dt
		av = 0
		aw = cB
		goto i
	}
gk:
	au = dt
	av = 0
	aw = cB
	goto i
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	mi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mi {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mi + 1
gl:
	mj = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[249])))
	fJ = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[283])))
	xp = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fJ, xp)
	a = m.M
	if cC == 0 {
		goto gm
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mk {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mk + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	dw = cC
gp:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+52))
	mq = *(*int32)(unsafe.Add(a, uint32(mo)+56))
	if mq == 0 {
		goto bK
	}
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	if mr == 0 {
		goto bK
	}
	xt = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, f, dw)
	a = m.M
	aE = xt
bL:
	ms = 1775
	if aE != 0 {
		goto gq
	}
	mt = 0
	au = ms
	av = mt
	aw = mt
	goto i
gm:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto bM
	}
	xq = m.G18
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ml, xr)
	a = m.M
	if xs != 0 {
		goto gr
	}
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	mn = mm
gs:
	au = 1775
	av = 0
	aw = mn
	goto i
bM:
	fK = Fn10904(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK
	if fK != 0 {
		dw = fK
		goto gp
	}
	mn = 0
	goto gs
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bK:
	if mp == 0 {
		goto gt
	}
	xu = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	if xu != 0 {
		xv = Fn11056(m, f, dw)
		a = m.M
		aE = xv
		goto bL
	}
gt:
	xw = Fn11057(m, f, dw)
	a = m.M
	aE = xw
	goto bL
gq:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mu = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mu {
		goto bN
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = mv
	if mv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bN:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	xx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xx
	xy = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[251])))
	k = m.Env.PyObject_VectorcallMethod(m, xz, b+16, int32(-2147483646), fM)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dx == fM {
		goto ao
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mw {
		goto ao
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mx
	if mx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < my {
		goto bO
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mz
	if mz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	S = 0
	if k == S {
		c3 = ms
		c4 = S
		goto o
	}
	mA = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[249])))
	fN = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[284])))
	xB = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, xA, fN, xB)
	a = m.M
	if cD == 0 {
		goto gu
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mB {
		ac = cD
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mB + 1
	ac = cD
bP:
	mE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+52))
	mG = *(*int32)(unsafe.Add(a, uint32(mE)+56))
	if mG == 0 {
		goto bQ
	}
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if mH == 0 {
		goto bQ
	}
	xF = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	F = xF
bR:
	mI = 1776
	if F != 0 {
		goto gv
	}
	X = mI
	Y = S
	Z = ac
f:
	rp = X
	rq = Y
	rr = Z
	rs = 0
gw:
	d7 = 0
	d8 = rp
	d9 = rq
	ea = rr
	eb = rs
ap:
	g3 = 0
	p = l3
	q = f
	r = d7
	J = d8
	s = k
	t = g3
	u = g3
	v = g3
	w = d9
	x = ea
	y = eb
	goto c
bS:
	X = 1776
	Y = S
	Z = 0
	goto f
gu:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto gx
	}
	xC = m.G18
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_GivenExceptionMatches(m, mC, xD)
	a = m.M
	if xE == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	mD = Fn10904(m, fN)
	a = m.M
	if mD == 0 {
		goto bS
	}
	ac = mD
	goto bP
bQ:
	if mF == 0 {
		goto gy
	}
	xG = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if xG != 0 {
		xH = Fn11056(m, f, ac)
		a = m.M
		F = xH
		goto bR
	}
gy:
	xI = Fn11057(m, f, ac)
	a = m.M
	F = xI
	goto bR
gv:
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mJ {
		goto bT
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mK
	if mK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bT:
	xJ = m.G9
	if F == xJ {
		goto bU
	}
	xK = m.G10
	if F == xK {
		goto bU
	}
	xL = m.G5
	if F != xL {
		goto gz
	}
bU:
	xM = m.G9
	mO = base.B2i32(F == xM)
gA:
	mP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mP {
		goto bV
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mQ
	if mQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bV:
	if mO == 0 {
		goto aq
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mR {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mR + 1
gB:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[284])))
	fO = Fn10883(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fO
	fP = 1777
	if fO == 0 {
		goto bW
	}
	mS = Fn11067(m, f, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mS
	if mS == 0 {
		goto bW
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mT {
		goto bX
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mU
	if mU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	xP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xP
	mV = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xQ
	cE = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	if cE == 0 {
		X = fP
		Y = S
		Z = e
		goto f
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mW {
		mX = cE
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = mW + 1
	xR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mX = xR
gC:
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[286])))
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+16, int32(-2147483646), mX)
	a = m.M
	Fn10863(m, e)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mY = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mY {
		goto bY
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = mZ
	if mZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
bY:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m1 {
		goto bZ
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = m2
	if m2 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
bZ:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m3
	if dy == m3 {
		X = fP
		Y = S
		Z = m0
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m4 {
		goto aq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = m5
	if m5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aq:
	xU = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[287])))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if m7 == 0 {
		goto gD
	}
	xW = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, c, m6)
	a = m.M
	am = xW
gE:
	dz = 1779
	if am == 0 {
		V = dz
		W = S
		goto e
	}
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[288])))
	fT = Fn10883(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fT
	if fT == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m8 = Fn11128(m, am, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m8
	if m8 == 0 {
		c0 = am
		c1 = dz
		c2 = S
		goto p
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto b0
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto b1
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nc
	if nc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	x0 = m.G9
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x0 == bm {
		goto b2
	}
	x1 = m.G10
	if bm == x1 {
		goto b2
	}
	x2 = m.G5
	if bm != x2 {
		goto gF
	}
b2:
	x3 = m.G9
	dA = bm
	nf = base.B2i32(bm != x3)
gG:
	ng = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ng {
		goto b3
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nh
	if nh != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b3:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	if nf != 0 {
		goto gH
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dB
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x6
	x7 = m.G59
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn10894(m, x8, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	ni = 1781
	nj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nj == dB {
		V = ni
		W = cF
		goto e
	}
	dC = 0
	Fn10935(m, nj, dC, dC, dC)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nk {
		goto b4
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nl
	if nl != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
b4:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nm
	X = ni
	Y = nm
	Z = dC
	goto f
gz:
	mL = 0
	mM = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if mL <= mM {
		mO = mM
		goto gA
	}
	mN = 0
	d7 = F
	d8 = mI
	d9 = mN
	ea = mN
	eb = mL
	goto ap
bW:
	X = fP
	Y = S
	Z = e
	goto f
gD:
	xX = m.Env.PyObject_GetAttr(m, c, m6)
	a = m.M
	am = xX
	goto gE
e:
	X = V
	Y = W
	Z = 0
	goto f
p:
	ro = 0
	d7 = c0
	d8 = c1
	d9 = c2
	ea = ro
	eb = ro
	goto ap
gF:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	if ne < nd {
		V = dz
		W = nd
		goto e
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dA = x4
	nf = base.B2i32(ne == 0)
	goto gG
gH:
	yb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[287])))
	yc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	no = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if no == 0 {
		goto gI
	}
	yd = m.T0[no].(func(*base.Module, int32, int32) int32)(m, c, nn)
	a = m.M
	fW = yd
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	dD = 1783
	if fW == 0 {
		V = dD
		W = cF
		goto e
	}
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[290])))
	fX = Fn10883(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	if fX == 0 {
		V = dD
		W = cF
		goto e
	}
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = Fn11128(m, yh, fX)
	a = m.M
	if T == 0 {
		V = dD
		W = cF
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	np = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < np {
		goto b5
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = nq
	if nq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nr = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nr {
		goto b6
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ns
	if ns != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	yi = m.G9
	if T == yi {
		goto b7
	}
	yj = m.G10
	if T == yj {
		goto b7
	}
	yk = m.G5
	if T != yk {
		goto gK
	}
b7:
	yl = m.G9
	nv = base.B2i32(T == yl)
gL:
	nw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nw {
		goto b8
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nx
	if nx != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b8:
	if nv == 0 {
		goto gM
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yn
	yo = m.G59
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	cH = Fn10894(m, yp, b+20, -2147483647)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	f0 = 1785
	if cH == cG {
		V = f0
		W = cG
		goto e
	}
	cI = 0
	Fn10935(m, cH, cI, cI, cI)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ny {
		goto b9
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nz
	if nz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	X = f0
	Y = 0
	Z = cI
	goto f
gI:
	ye = m.Env.PyObject_GetAttr(m, c, nn)
	a = m.M
	fW = ye
	goto gJ
gK:
	nt = 0
	nu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if nu < nt {
		c0 = T
		c1 = dD
		c2 = nt
		goto p
	}
	nv = nu
	goto gL
b9:
	X = f0
	Y = 0
	Z = cI
	goto f
gM:
	cJ = 0
	cK = 1787
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[292])))
	bn = Fn10883(m, ys)
	a = m.M
	if bn == cJ {
		V = cK
		W = cJ
		goto e
	}
	nA = Fn11067(m, f, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nA
	if nA == 0 {
		c0 = bn
		c1 = cK
		c2 = cJ
		goto p
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nB {
		goto ca
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nC
	if nC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ca:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[293])))
	bo = Fn10883(m, yu)
	a = m.M
	if bo == 0 {
		V = cK
		W = cJ
		goto e
	}
	yv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nD = Fn11128(m, yv, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD
	if nD == 0 {
		c0 = bo
		c1 = cK
		c2 = cJ
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nE = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nE {
		goto cb
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nF
	if nF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nG {
		goto cc
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nH
	if nH != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cc:
	yw = m.G9
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if yw == bp {
		goto cd
	}
	yx = m.G10
	if bp == yx {
		goto cd
	}
	yy = m.G5
	if bp != yy {
		goto gN
	}
cd:
	yz = m.G9
	dE = bp
	nK = base.B2i32(bp != yz)
gO:
	nL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nL {
		goto ce
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nM
	if nM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if nK != 0 {
		goto gP
	}
	if 1073741823 < dF {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	nN = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yB
	nO = 0
	yC = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[295])))
	yD = m.Env.PyObject_VectorcallMethod(m, yC, b+16, int32(-2147483646), nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yD
	Fn10863(m, k)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if nP != 0 {
		Q = nP
		goto cf
	}
	X = 1789
	Y = 0
	Z = nO
	goto f
gN:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if nJ < nI {
		V = cK
		W = nI
		goto e
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dE = yA
	nK = base.B2i32(nJ == 0)
	goto gO
cf:
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n9
	yT = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[296])))
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if ob == n9 {
		goto gR
	}
	yV = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, oa)
	a = m.M
	dH = yV
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	oc = 1793
	if dH == 0 {
		d4 = oc
		goto B
	}
	od = 0
	oe = Fn11093(m, Q, dH)
	a = m.M
	if oe < od {
		cY = oc
		cZ = od
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	of = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < of {
		goto cg
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = og
	if og != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cg:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	if oe == aF {
		goto gT
	}
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oh
	f6 = 1794
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[275])))
	G = Fn10883(m, yY)
	a = m.M
	if G == oh {
		ri = f6
		goto ch
	}
	yZ = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[296])))
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if oj == 0 {
		goto gU
	}
	y1 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, c, oi)
	a = m.M
	aG = y1
gV:
	if aG != 0 {
		goto gW
	}
	ok = 0
	aT = G
	aU = 1796
	aV = ok
	aW = ok
	aX = aF
k:
	rn = 0
	p = l3
	q = f
	r = aT
	J = aU
	s = k
	t = Q
	u = rn
	v = rn
	w = aV
	x = aW
	y = aX
	goto c
gP:
	if 1073741823 < dF {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF + 1
gX:
	yE = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[297])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yF)+72))
	if nR == 0 {
		goto gY
	}
	yG = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, f2, nQ)
	a = m.M
	n = yG
gZ:
	nS = 1791
	if n != 0 {
		goto g0
	}
	nT = 0
	nW = nT
	nX = nT
g1:
	d7 = k
	d8 = nS
	d9 = nW
	ea = nX
	eb = 0
	goto ap
gY:
	yH = m.Env.PyObject_GetAttr(m, f2, nQ)
	a = m.M
	n = yH
	goto gZ
ci:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if nY != 0 {
		goto g2
	}
	if 1073741823 < dG {
		goto cj
	}
	nZ = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nZ
	if nZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	yM = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[298])))
	n0 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n0 {
		n1 = f3
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = n0 + 1
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[298])))
	n1 = yO
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	yP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = yP
	n4 = 0
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[295])))
	yS = m.Env.PyObject_VectorcallMethod(m, yR, b+16, int32(-2147483646), n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yS
	Fn10863(m, k)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < n5 {
		goto ck
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = n6
	if n6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n7 != 0 {
		Q = n7
		goto cf
	}
	n8 = 0
	rp = nS
	rq = n8
	rr = n8
	rs = n4
	goto gw
g0:
	yI = m.G9
	if n == yI {
		goto cl
	}
	yJ = m.G10
	if n == yJ {
		goto cl
	}
	yK = m.G5
	if n != yK {
		goto g4
	}
cl:
	yL = m.G9
	nY = base.B2i32(n == yL)
	goto ci
g4:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if nU <= nV {
		nY = nV
		goto ci
	}
	nW = nU
	nX = n
	goto g1
g2:
	if 1073741823 < dG {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	n2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < n2 {
		goto ar
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = n3
	if n3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto ar
gR:
	yW = m.Env.PyObject_GetAttr(m, c, oa)
	a = m.M
	dH = yW
	goto gS
as:
	aT = 0
	aU = gZ
	aV = g0
	aW = g1
	aX = g2
	goto k
cm:
	gZ = rk
	g0 = rl
	g1 = rm
	g2 = 0
	goto as
C:
	rk = d5
	rl = 0
	rm = d6
	goto cm
B:
	d5 = d4
	d6 = 0
	goto C
ch:
	rj = 0
	gZ = ri
	g0 = rj
	g1 = rj
	g2 = aF
	goto as
cn:
	aT = G
	aU = 1796
	aV = 0
	aW = aG
	aX = aF
	goto k
co:
	aT = G
	aU = 1796
	aV = ad
	aW = 0
	aX = aF
	goto k
q:
	rk = cY
	rl = cZ
	rm = 0
	goto cm
gT:
	zl = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[299])))
	zm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if oL == 0 {
		goto g6
	}
	zn = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, c, oK)
	a = m.M
	aI = zn
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	if aI != 0 {
		goto g8
	}
	ri = 1798
	goto ch
gU:
	y2 = m.Env.PyObject_GetAttr(m, c, oi)
	a = m.M
	aG = y2
	goto gV
gW:
	y3 = m.G1
	dI = m.Env.PyObject_Repr(m, aG)
	a = m.M
	if dI == 0 {
		goto cn
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[300])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	y6 = m.G14
	if y5 == y6 {
		ad = dI
		goto g9
	}
	ol = Fn11120(m, dI, y4)
	a = m.M
	if ol == 0 {
		goto cn
	}
	ad = ol
g9:
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cp
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cp:
	y7 = m.G1
	dJ = m.Env.PyObject_Repr(m, k)
	a = m.M
	if dJ == 0 {
		goto co
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[300])))
	y9 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	za = m.G14
	if y9 == za {
		an = dJ
		goto ha
	}
	oo = Fn11120(m, dJ, y8)
	a = m.M
	if oo == 0 {
		goto co
	}
	an = oo
ha:
	f7 = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zc
	zd = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	op = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ze = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(an)+16))
	or = 25
	os = 31
	ot = 2
	ou = 7
	bq = Fn11121(m, b+16, 5, ze+zf+43, oq<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(oq)>>(uint(ot)%32))&ou|(op<<(uint(or)%32)>>(uint(os)%32)+int32(uint32(op)>>(uint(ot)%32))&ou))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	if bq == 0 {
		aT = G
		aU = 1795
		aV = ad
		aW = an
		aX = aF
		goto k
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ov {
		goto cq
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ow
	if ow != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cq:
	ox = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ox {
		goto cr
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oy
	if oy != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cr:
	zg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	zh = m.G23
	if zg == zh {
		goto hb
	}
	aH = G
	dK = -2147483647
	dL = b + 44
at:
	zi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zi
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	zj = Fn10894(m, aH, dL, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oD {
		goto cs
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oE
	if oE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oF {
		goto ct
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oG
	if oG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ct:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if oH == 0 {
		d4 = f6
		goto B
	}
	dM = 0
	Fn10935(m, oH, dM, dM, dM)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oI = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < oI {
		goto cu
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = oJ
	if oJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d5 = f6
	d6 = dM
	goto C
hb:
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	cL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = oz + 1
hc:
	oA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = oA + 1
hd:
	f9 = 2
	ga = b + 40
	oB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oB {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oC
	if oC != 0 {
		aH = cL
		dK = f9
		dL = ga
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aH = cL
	dK = f9
	dL = ga
	goto at
g6:
	zo = m.Env.PyObject_GetAttr(m, c, oK)
	a = m.M
	aI = zo
	goto g7
g8:
	oM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oM {
		goto cv
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oN
	if oN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	zp = m.G5
	if aI == zp {
		aq = oO
		goto r
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oP {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = oP + 1
he:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[304])))
	zs = m.Env.PyObject_VectorcallMethod(m, zr, b+16, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zs
	Fn10863(m, e)
	a = m.M
	cN = 1799
	zt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if zt == cM {
		cY = cN
		cZ = cM
		goto q
	}
	zu = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[305])))
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(zv)+72))
	if oR == 0 {
		goto hf
	}
	zw = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, c, oQ)
	a = m.M
	aJ = zw
hg:
	if aJ == 0 {
		cY = cN
		cZ = cM
		goto q
	}
	gc = 0
	zy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = Fn11085(m, zy, aJ, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	if br == gc {
		d1 = aJ
		d2 = cN
		d3 = gc
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oS = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oS {
		goto cw
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = oT
	if oT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oU {
		goto cx
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oV
	if oV != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cx:
	zz = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[299])))
	zA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(zA)+72))
	if oX == 0 {
		goto hh
	}
	zB = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, c, oW)
	a = m.M
	aK = zB
hi:
	if aK == 0 {
		d4 = cN
		goto B
	}
	oY = 0
	oZ = Fn11095(m, br, aK)
	a = m.M
	if oZ < oY {
		d1 = aK
		d2 = cN
		d3 = oY
		goto D
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o0 {
		goto cy
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = o1
	if o1 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cy:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < o3 {
		goto cz
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = o4
	if o4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cz:
	if oZ == 0 {
		aq = o2
		goto r
	}
	zD = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[299])))
	zE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if o6 == 0 {
		goto hj
	}
	zF = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, c, o5)
	a = m.M
	ao = zF
hk:
	ge = 0
	gf = 1800
	if ao == ge {
		cY = gf
		cZ = ge
		goto q
	}
	zH = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[263])))
	zI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if o8 == 0 {
		goto hl
	}
	zJ = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, c, o7)
	a = m.M
	aL = zJ
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL == 0 {
		d1 = ao
		d2 = gf
		d3 = ge
		goto D
	}
	o9 = 0
	pa = Fn11059(m, ao, aL)
	a = m.M
	if pa < o9 {
		d1 = ao
		d2 = gf
		d3 = o9
		goto D
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pb {
		goto cA
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pc
	if pc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cA:
	pd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pd {
		goto cB
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pe
	if pe != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	if pa == gg {
		goto hn
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[306])))
	dN = 0
	o = Fn10881(m, zM, dN, dN, dN, dN)
	a = m.M
	if o != 0 {
		goto ho
	}
	d5 = 1801
	d6 = gg
	goto C
D:
	rh = 0
	aT = d1
	aU = d2
	aV = d3
	aW = rh
	aX = rh
	goto k
au:
	rg = 0
	p = l3
	q = f
	r = o
	J = gW
	s = k
	t = Q
	u = o
	v = rg
	w = gX
	x = gY
	y = rg
	goto c
av:
	gW = pi
	gX = gV
	gY = 0
	goto au
cC:
	gW = gp
	gX = 0
	gY = gq
	goto au
aw:
	gZ = 1808
	g0 = dQ
	g1 = 0
	g2 = U
	goto as
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	qh = 0
	if aO == qh {
		goto cE
	}
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[307])))
	bt = Fn10883(m, AD)
	a = m.M
	if bt == 0 {
		goto cE
	}
	qi = Fn11128(m, aO, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qi
	if qi != 0 {
		goto hp
	}
	rd = 0
	re = bt
hq:
	rf = 0
	p = l3
	q = f
	r = rf
	J = 1812
	s = k
	t = Q
	u = aq
	v = rf
	w = qh
	x = rd
	y = re
	goto c
hr:
	AB = m.Env.PyObject_GetAttr(m, c, pT)
	a = m.M
	aO = AB
	goto cD
hn:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	gu = 1807
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[275])))
	U = Fn10883(m, Ak)
	a = m.M
	if U == dQ {
		cY = gu
		cZ = dQ
		goto q
	}
	Al = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[296])))
	Am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if pW == 0 {
		goto hs
	}
	An = m.T0[pW].(func(*base.Module, int32, int32) int32)(m, c, pV)
	a = m.M
	dR = An
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	if dR == 0 {
		goto aw
	}
	Ap = m.G1
	dS = m.Env.PyObject_Repr(m, dR)
	a = m.M
	if dS == 0 {
		goto aw
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[300])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	As = m.G14
	if Ar == As {
		ar = dS
		goto hu
	}
	pX = Fn11120(m, dS, Aq)
	a = m.M
	if pX == 0 {
		goto aw
	}
	ar = pX
hu:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pY = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pY {
		goto cF
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pZ
	if pZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cF:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p0
	p1 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = At
	Au = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	p2 = 40
	Av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	p4 = Fn11121(m, b+p2, 3, Av+p2, p3<<25>>31+int32(uint32(p3)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p4
	if p4 != 0 {
		goto hv
	}
	aT = ar
	aU = 1808
	aV = p0
	aW = 0
	aX = U
	goto k
r:
	Ag = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[287])))
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(Ah)+72))
	if pU == 0 {
		goto hr
	}
	Ai = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, c, pT)
	a = m.M
	aO = Ai
	goto cD
hf:
	zx = m.Env.PyObject_GetAttr(m, c, oQ)
	a = m.M
	aJ = zx
	goto hg
hh:
	zC = m.Env.PyObject_GetAttr(m, c, oW)
	a = m.M
	aK = zC
	goto hi
hj:
	zG = m.Env.PyObject_GetAttr(m, c, o5)
	a = m.M
	ao = zG
	goto hk
hl:
	zK = m.Env.PyObject_GetAttr(m, c, o7)
	a = m.M
	aL = zK
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pf {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pf + 1
hw:
	zN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[296])))
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if ph == 0 {
		goto hx
	}
	zP = m.T0[ph].(func(*base.Module, int32, int32) int32)(m, c, pg)
	a = m.M
	dO = zP
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	gh = 0
	pi = 1803
	if dO == gh {
		gV = gh
		goto av
	}
	zR = m.G1
	dP = m.Env.PyObject_Repr(m, dO)
	a = m.M
	if dP != 0 {
		goto hz
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	gW = pi
	gX = gi
	gY = gi
	goto au
hx:
	zQ = m.Env.PyObject_GetAttr(m, c, pg)
	a = m.M
	dO = zQ
	goto hy
hz:
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[300])))
	zT = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	zU = m.G14
	if zT != zU {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
hB:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < pk {
		goto cG
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = pl
	if pl != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cG:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	pm = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zW
	pn = 40
	zX = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gl)+16))
	pp = Fn11121(m, b+pn, 3, zX+pn, po<<25>>31+int32(uint32(po)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pp
	if pp == gk {
		gV = gk
		goto av
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pq = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pq {
		goto cH
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pr
	if pr != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cH:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	gp = 1805
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[310])))
	ap = Fn10883(m, zZ)
	a = m.M
	if ap != 0 {
		goto hC
	}
	ps = 0
	pv = ps
	pw = ps
hD:
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = pv
	x = pw
	y = 0
	goto c
hA:
	pj = Fn11120(m, dP, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pj
	if pj == 0 {
		gV = gh
		goto av
	}
	goto hB
hE:
	px = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < px {
		goto cI
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = py
	if py != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	pz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pz {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pz + 1
hF:
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[311])))
	cO = Fn10883(m, z5)
	a = m.M
	if cO != 0 {
		goto hG
	}
	p = l3
	q = f
	r = o
	J = gp
	s = k
	t = Q
	u = o
	v = gn
	w = 0
	x = D
	y = D
	goto c
hC:
	z0 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[312])))
	z1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(z1)+72))
	if pu == 0 {
		goto hH
	}
	z2 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, ap, pt)
	a = m.M
	D = z2
hI:
	if D != 0 {
		goto hE
	}
	pv = ap
	pw = 0
	goto hD
hH:
	z3 = m.Env.PyObject_GetAttr(m, ap, pt)
	a = m.M
	D = z3
	goto hI
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	z8 = m.Env.PyObject_VectorcallMethod(m, z7, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z8
	pA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pA {
		goto cJ
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pB
	if pB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cJ:
	pC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pC {
		goto cK
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pD
	if pD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cK:
	pE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pE {
		goto cL
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pF
	if pF != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cL:
	gq = 0
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z9 == gq {
		goto cC
	}
	aM = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aM == 0 {
		goto cC
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = Aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Ab
	Ac = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	if cP != 0 {
		goto hJ
	}
	pO = o
	pP = aM
hK:
	pQ = 0
	p = l3
	q = f
	r = pO
	J = 1802
	s = k
	t = Q
	u = o
	v = pQ
	w = pQ
	x = gq
	y = pP
	goto c
hL:
	pR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pR {
		aq = o
		goto r
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pS
	if pS != 0 {
		aq = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = o
	goto r
hJ:
	pG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pG {
		pH = cP
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pG + 1
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pH = Ad
hM:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[315])))
	cQ = m.Env.PyObject_VectorcallMethod(m, Af, b+16, int32(-2147483646), pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn10863(m, o)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pI {
		goto cM
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pJ
	if pJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	pK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pK {
		goto cN
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pL
	if pL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cN:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pM {
		goto cO
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pN
	if pN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cO:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	if cQ != 0 {
		goto hL
	}
	pO = gt
	pP = gt
	goto hK
hs:
	Ao = m.Env.PyObject_GetAttr(m, c, pV)
	a = m.M
	dR = Ao
	goto ht
hv:
	p5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < p5 {
		goto cP
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = p6
	if p6 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cP:
	Aw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Ax = m.G23
	if Aw == Ax {
		goto hN
	}
	aN = U
	dT = -2147483647
	dU = dh
ax:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Az
	bs = Fn10894(m, aN, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	AA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < qb {
		goto cQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = qc
	if qc != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qd {
		goto cR
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qe
	if qe != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cR:
	if bs == 0 {
		d4 = gu
		goto B
	}
	dV = 0
	Fn10935(m, bs, dV, dV, dV)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qf {
		goto cS
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qg
	if qg != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d5 = gu
	d6 = dV
	goto C
hN:
	gw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gw
	cR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < p7 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = p7 + 1
hO:
	p8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < p8 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = p8 + 1
hP:
	gx = 2
	gy = b + 16
	p9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < p9 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qa
	if qa != 0 {
		aN = cR
		dT = gx
		dU = gy
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aN = cR
	dT = gx
	dU = gy
	goto ax
cE:
	rc = 0
	rd = rc
	re = rc
	goto hq
hp:
	qj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qj {
		goto cT
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qk
	if qk != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ql {
		goto cU
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qm
	if qm != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cU:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	AE = m.G9
	if as == AE {
		goto cV
	}
	AF = m.G10
	if as == AF {
		goto cV
	}
	AG = m.G5
	if as != AG {
		goto hQ
	}
cV:
	AH = m.G9
	qp = base.B2i32(as == AH)
hR:
	if qp == 0 {
		goto hS
	}
	if h4 == 0 {
		goto hT
	}
	AI = m.G9
	qv = base.B2i32(l3 == AI)
hU:
	if qv == 0 {
		goto hV
	}
	l = l3
hW:
	AS = m.G5
	AT = m.G10
	AU = m.G9
	qA = base.B2i32(l == AU) | (base.B2i32(l == AT) | base.B2i32(l == AS))
	if qA != 1 {
		goto hX
	}
	AV = m.G9
	qD = base.B2i32(l == AV)
hY:
	if qD == 0 {
		goto cW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+87)))
	if AW&8 != 0 {
		goto cW
	}
	AX = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[316])))
	AY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(AY)+72))
	if qF == 0 {
		goto hZ
	}
	AZ = m.T0[qF].(func(*base.Module, int32, int32) int32)(m, dX, qE)
	a = m.M
	ae = AZ
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	gB = 0
	bu = 1817
	if ae == gB {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	A1 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[317])))
	A2 = m.G5
	if gC == A2 {
		goto h1
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	A3 = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	A4 = m.G14
	if qG == A4 {
		goto cX
	}
	if A3&268435456 == 0 {
		goto cX
	}
h1:
	A5 = m.Env.PyNumber_Remainder(m, gC, ae)
	a = m.M
	gD = A5
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gD
	if gD == 0 {
		aP = bu
		aQ = l
		aR = gB
		goto j
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qH {
		goto cY
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qI
	if qI != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cY:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A7
	A8 = m.G15
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	qJ = Fn10894(m, A9, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qJ
	gF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qK = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < qK {
		gG = qJ
		goto h3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = qL
	if qL != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
h4:
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gG = Ba
h3:
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qM
	if gG == qM {
		aP = bu
		aQ = l
		aR = gE
		goto j
	}
	bv = 0
	Fn10935(m, gG, bv, bv, bv)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qN {
		bz = bu
		aS = bv
		goto s
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = qO
	if qO != 0 {
		bz = bu
		aS = bv
		goto s
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	bz = bu
	aS = bv
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cU = bz
	cV = l
	cW = 0
	cX = aS
E:
	rb = 0
	p = cV
	q = f
	r = rb
	J = cU
	s = k
	t = Q
	u = aq
	v = as
	w = cW
	x = cX
	y = rb
	goto c
ay:
	gU = 0
	p = l3
	q = f
	r = gU
	J = gS
	s = k
	t = Q
	u = aq
	v = as
	w = gU
	x = gT
	y = gU
	goto c
hQ:
	qn = 0
	qo = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if qn <= qo {
		qp = qo
		goto hR
	}
	gS = 1813
	gT = qn
	goto ay
h5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn10887(m, di, bh, fa, bi)
	a = m.M
	hj = c
	hk = ra
	hl = at
	hm = f
	hn = d
	ho = e
	hp = k
	hq = Q
	hr = aq
	hs = as
	goto do
j:
	cU = aP
	cV = aQ
	cW = aR
	cX = 0
	goto E
F:
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[318])))
	q0 = Fn10883(m, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	gK = 0
	gL = 1824
	if q0 == gK {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[319])))
	by = m.Env.PyNumber_Add(m, l2, Bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if by == 0 {
		aP = gL
		aQ = at
		aR = gK
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Br = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	Bs = m.G23
	if Br == Bs {
		goto h6
	}
	cT = 0
	dZ = -2147483643
	d0 = b + 16 | 4
az:
	Bt = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Bv = Fn10894(m, Bu, d0, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bv
	Fn10863(m, cT)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < q5 {
		goto cZ
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = q6
	if q6 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cZ:
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q7
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < q8 {
		goto c0
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = q9
	if q9 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ra = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ra != 0 {
		goto h5
	}
	aP = gL
	aQ = at
	aR = q7
	goto j
hS:
	AJ = m.G5
	qs = *(*int32)(unsafe.Add(a, uint32(AJ)))
	if 1073741823 < qs {
		goto h7
	}
	AK = m.G5
	*(*int32)(unsafe.Add(a, uint32(AK))) = qs + 1
h7:
	qt = *(*int32)(unsafe.Add(a, uint32(l3)))
	AL = m.G5
	if 1073741823 < qt {
		at = AL
		goto F
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qu
	AM = m.G5
	if qu != 0 {
		at = AM
		goto F
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	AN = m.G5
	at = AN
	goto F
hT:
	qq = 0
	qr = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if qq <= qr {
		qv = qr
		goto hU
	}
	gS = 1814
	gT = qq
	goto ay
hV:
	AO = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[320])))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if qx == 0 {
		goto h8
	}
	AQ = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, gA, qw)
	a = m.M
	dW = AQ
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if dW != 0 {
		goto ia
	}
	gS = 1815
	gT = 0
	goto ay
h8:
	AR = m.Env.PyObject_GetAttr(m, gA, qw)
	a = m.M
	dW = AR
	goto h9
ia:
	qy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < qy {
		goto c1
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qz
	if qz != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = dW
	goto hW
hX:
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qB <= qC {
		qD = qC
		goto hY
	}
	cU = 1816
	cV = l
	cW = 0
	cX = qB
	goto E
cW:
	if qA == 0 {
		goto ib
	}
	Bb = m.G9
	qR = base.B2i32(l == Bb)
ic:
	if qR != 0 {
		at = l
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Bc = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[321])))
	Bd = m.G5
	if gI == Bd {
		goto id
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(qS)+84))
	Bf = m.G14
	if qS == Bf {
		goto c2
	}
	if Be&268435456 == 0 {
		goto c2
	}
id:
	Bg = m.Env.PyNumber_Remainder(m, gI, l1)
	a = m.M
	bw = Bg
ie:
	if bw != 0 {
		goto ig
	}
	qT = 0
	cU = 1820
	cV = l
	cW = qT
	cX = qT
	goto E
hZ:
	A0 = m.Env.PyObject_GetAttr(m, dX, qE)
	a = m.M
	ae = A0
	goto h0
cX:
	A6 = m.Env.PyUnicode_Format(m, gC, ae)
	a = m.M
	gD = A6
	goto h2
ib:
	qP = 0
	qQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if qP <= qQ {
		qR = qQ
		goto ic
	}
	cU = 1818
	cV = l
	cW = 0
	cX = qP
	goto E
c2:
	Bh = m.Env.PyUnicode_Format(m, gI, l1)
	a = m.M
	bw = Bh
	goto ie
ig:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	Bj = m.G6
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = Fn10894(m, Bk, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bl
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10863(m, Bm)
	a = m.M
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qV {
		goto c3
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qW
	if qW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c3:
	dY = 1819
	qX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if qX == 0 {
		aP = dY
		aQ = l
		aR = qU
		goto j
	}
	bx = 0
	Fn10935(m, qX, bx, bx, bx)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qY = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qY {
		bz = dY
		aS = bx
		goto s
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qZ
	if qZ != 0 {
		bz = dY
		aS = bx
		goto s
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	bz = dY
	aS = bx
	goto s
h6:
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q1 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q1 + 1
ih:
	q2 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < q2 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = q2 + 1
ii:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	gP = 6
	gQ = b + 16
	q3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < q3 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = q4
	if q4 != 0 {
		cT = cS
		dZ = gP
		d0 = gQ
		goto az
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	cT = cS
	dZ = gP
	d0 = gQ
	goto az
dA:
	rW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rW {
		goto c4
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rX
	if rX != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
c4:
	rY = m.Env.PyThreadState_Get(m)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eh == 0 {
		goto c5
	}
	By = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if By == bC {
		goto c5
	}
	Bz = m.Env.PyException_SetTraceback(m, eh, bC)
	a = m.M
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(rY)+88))
	*(*int32)(unsafe.Add(a, uint32(rY)+88)) = eh
	if ei == 0 {
		goto aA
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rZ {
		goto aA
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r0
	if r0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aA:
	if eg == 0 {
		goto aB
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < r1 {
		goto aB
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = r2
	if r2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aB:
	if bC == 0 {
		goto aC
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < r3 {
		goto aC
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = r4
	if r4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	c6 = 1827
	goto dB
}
