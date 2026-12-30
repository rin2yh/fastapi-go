//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p17"
	"unsafe"
)

func Fn1667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, d, s, f, t, u, g, v, w, x, h, i, y, j, k int32
	var z, l, A, n, B, o, C, D, E, F, G, H, I, J, K, c int32
	var p, e, q float64
	_ = K
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G25
	if d != s {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = base.F64_convert_i32_s(t * (1 - f&3))
d:
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(q, float64(0)) != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	c = l0
a:
	m.G0 = b + 16
	return c
e:
	c = 0
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if w&1 == 0 {
		goto c
	}
	x = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto c
	}
	y = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = y
	goto a
g:
	p = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		e = p
		goto d
	}
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u != 0 {
		goto e
	}
	e = float64(-1)
	goto d
h:
	v = m.Env.PyFloat_FromDouble(m, base.F64_mul(e, q))
	a = m.M
	c = v
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	c = l0
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto b
	}
	z = m.G42
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if z != l {
		c = l
		goto a
	}
	A = m.G42
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < n {
		goto b
	}
	B = m.G42
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	if o != 0 {
		goto b
	}
	C = m.G42
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102789, b)
	a = m.M
	goto e
}
func Fn1695(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, CR, b, CS, lS, CT, CU, CV, lT, lU, cM, Q, lV, lW, lX, lY int32
	var lZ, l1, d4, CW, CX, CY, CZ, d5, d6, l2, C0, d7, C1, d8, C2, l3 int32
	var d9, l4, l5, ea, l6, l7, eb, w, a8, l8, l9, ec, C3, C4, ay, cN int32
	var ae, C5, C6, ma, mb, C7, mc, md, ed, a9, C8, C9, ee, cO, ef, eg int32
	var cP, cQ, eh, ei, cR, ej, Da, Db, me, mf, cS, Dc, cT, mg, mh, Dd int32
	var mi, mj, ek, cU, mk, ml, mm, el, mn, mo, mp, mq, mr, ms, em, mt int32
	var De, Df, Dg, mu, Dh, mv, A, Di, mw, Dj, mx, Dk, my, Dl, mz, Dm int32
	var mA, Dn, mB, Do, mC, Dp, mD, Dq, mE, Dr, mF, en, Ds, Dt, mG, ba int32
	var mH, mI, mJ, mK, Du, Dv, mL, Dw, Dx, eo, mM, Dy, mN, Dz, DA, DB int32
	var mO, ep, DC, DD, DE, DF, eq, DG, DH, mP, mQ, DI, DJ, mR, DK, mS int32
	var DL, mT, DM, mU, DN, mV, DO, mW, DP, mX, DQ, cV, DR, DS, cW, mY int32
	var af, mZ, DT, DU, DV, er, m0, m1, cX, DW, DX, cY, m2, m3, DY, DZ int32
	var D0, es, m4, m5, cZ, D1, D2, c0, m6, m7, D3, D4, D5, et, m8, m9 int32
	var c1, D6, D7, c2, na, eu, nb, D8, D9, Ea, ev, nc, nd, ew, ne, Eb int32
	var c3, Ec, c4, ex, Ed, nf, ey, ez, Ee, Ef, Eg, eA, ng, nh, eB, eC int32
	var ni, nj, nk, Eh, G, Ei, c5, eD, Ej, nl, eE, Ek, El, Em, eF, nm int32
	var nn, no, eG, np, nq, r, En, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew int32
	var Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, eH, s, EG, EH, EI, EJ, EK int32
	var EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX, c6, EY, nr int32
	var c7, ns, EZ, nt, E0, E1, E2, E3, eI, nu, nv, nw, eJ, nx, ny, nz int32
	var az, E4, E5, E6, E7, E8, E9, eK, bb, Fa, Fb, Fc, Fd, Fe, eL, eM int32
	var Ff, nA, bc, nB, Fg, eN, Fh, Fi, Fj, Fk, Fl, Fm, Fn, eO, nC, nD int32
	var nE, eP, nF, nG, c8, bd, nH, Fo, Fp, eQ, Fq, Fr, eR, nI, Fs, Ft int32
	var Fu, eS, nJ, nK, eT, nL, nM, c9, Fv, Fw, Fx, Fy, nN, Fz, FA, FB int32
	var FC, da, FD, eU, FE, ag, FF, FG, aA, nO, FH, FI, FJ, nP, nQ, nR int32
	var nS, FK, eV, FL, FM, FN, FO, FP, be, nT, FQ, FR, eW, FS, FT, eX int32
	var nU, FU, FV, FW, eY, nV, nW, eZ, nX, nY, db, FX, FY, FZ, aB, F0 int32
	var F1, F2, F3, F4, F5, bf, F6, F7, F8, F9, nZ, Ga, Gb, Gc, Gd, e0 int32
	var Ge, Gf, Gg, Gh, Gi, bg, n0, Gj, Gk, e1, Gl, Gm, e2, n1, Gn, Go int32
	var Gp, e3, n2, n3, e4, n4, n5, dc, Gq, Gr, Gs, aC, Gt, Gu, Gv, Gw int32
	var Gx, Gy, bh, Gz, GA, GB, GC, n6, GD, GE, GF, GG, e5, GH, GI, GJ int32
	var GK, GL, GM, GN, bi, h, e6, n7, GO, n8, GP, n9, GQ, GR, e7, e8 int32
	var oa, ob, e9, GS, GT, GU, GV, oc, fa, od, oe, bj, fb, ah, of, og int32
	var GW, GX, GY, oh, oi, GZ, G2, G4, G9, oj, ok, Ha, Hb, Hc, Hd, ol int32
	var fc, He, Hf, Hg, Hh, bk, Hi, Hj, Hk, Hl, fd, Hm, Hn, fe, om, ff int32
	var on, oo, op, oq, Ho, Hp, Hq, Hr, fg, or, os, ot, Hs, Ht, bl, fh int32
	var Hu, ou, Hv, ov, Hw, Hx, fi, fj, ow, ox, fk, Hy, Hz, HA, HB, oy int32
	var fl, oz, oA, bm, fm, ai, oB, oC, HC, HD, HE, oD, oE, HF, HG, HH int32
	var HI, oF, oG, HJ, HK, HL, HM, oH, fn, HN, HO, HP, HQ, bn, HR, HS int32
	var HT, HU, fo, HV, HW, fp, oI, fq, oJ, oK, oL, oM, HX, HY, HZ, H0 int32
	var fr, oN, oO, oP, H1, H2, bo, fs, H3, oQ, H4, oR, H5, H6, ft, fu int32
	var oS, oT, fv, H7, H8, H9, Ia, oU, fw, oV, oW, dd, aD, aj, oX, oY int32
	var Ib, Ic, Id, oZ, o0, Ie, If, Ig, Ih, o1, o2, Ii, Ij, Ik, Il, o3 int32
	var fx, Im, In, Io, Ip, bp, Iq, Ir, Is, It, fy, Iu, Iv, fz, o4, fA int32
	var o5, o6, o7, o8, Iw, Ix, Iy, Iz, fB, o9, pa, pb, ak, pc, pd, IA int32
	var IB, IC, pe, pf, ID, IE, IF, IG, pg, ph, IH, II, IJ, IK, pi, fC int32
	var IL, IM, IN, IO, bq, IP, IQ, IR, IS, fD, IT, IU, fE, pj, fF, pk int32
	var pl, pm, pn, IV, IW, IX, IY, fG, po, pp, pq, de, df, H, fH, IZ int32
	var I0, br, fI, I1, pr, I2, ps, I3, I4, fJ, fK, pt, pu, fL, I5, I6 int32
	var I7, I8, pv, fM, pw, px, dg, I9, Ja, fN, py, fO, pz, Jb, Jc, Jd int32
	var fP, pA, pB, fQ, al, pC, pD, Je, Jf, Jg, pE, pF, Jh, Ji, Jj, Jk int32
	var pG, pH, Jl, Jm, Jn, Jo, pI, fR, Jp, Jq, Jr, Js, bs, Jt, Ju, Jv int32
	var Jw, fS, Jx, Jy, pJ, fT, pK, Jz, pL, fU, pM, fV, pN, pO, dh, pP int32
	var JA, JB, JC, JD, fW, pQ, pR, pS, JE, JF, fX, JG, JH, JI, JJ, JK int32
	var pT, fY, pU, pV, pW, pX, pY, pZ, JL, JM, JN, fZ, p0, p1, f0, JO int32
	var JP, p2, JQ, JR, f1, JS, p3, f2, p4, p5, p6, JT, JU, p7, f3, p8 int32
	var p9, qa, f4, qb, qc, qd, qe, JV, JW, JX, JY, f5, qf, qg, qh, JZ int32
	var J0, qi, di, qj, am, bt, J1, J2, f6, J3, aE, f7, qk, ql, f8, qm int32
	var qn, J4, qo, f9, qp, qq, qr, qs, qt, J5, J6, J7, J8, ga, qu, qv int32
	var gb, J9, Ka, qw, qx, qy, Kb, Kc, aF, Kd, qz, qA, qB, aG, qC, Ke int32
	var Kf, aH, gc, qD, qE, gd, qF, qG, qH, qI, Kg, Kh, Ki, qJ, qK, ge int32
	var qL, I, Kj, Kk, Kl, Km, Kn, Ko, qM, Kp, Kq, Kr, qN, qO, Ks, Kt int32
	var an, qP, gf, qQ, qR, Ku, qS, qT, gg, qU, Kv, Kw, Kx, Ky, gh, qV int32
	var qW, qX, Kz, KA, gi, bu, KB, KC, qY, gj, qZ, q0, dj, KD, KE, bv int32
	var dk, KF, q1, KG, q2, KH, KI, gk, gl, q3, q4, gm, KJ, KK, bw, KL int32
	var q5, KM, q6, KN, KO, aI, q7, gn, q8, q9, ra, KP, KQ, rb, rc, gp int32
	var rd, re, rf, dl, rg, rh, KR, KS, bx, KT, ri, KU, rj, KV, KW, gq int32
	var dm, rk, gr, rl, rm, gs, KX, KY, KZ, K0, rn, gt, ro, rp, by, gu int32
	var gv, rq, rr, K1, K2, K3, rs, K4, K5, K6, K7, bz, K8, K9, La, Lb int32
	var gw, Lc, Ld, gx, rt, gy, ru, rv, gz, rw, Le, Lf, Lg, Lh, gA, rx int32
	var ry, rz, rA, Li, dn, Lj, do, gB, Lk, Ll, gC, gD, rB, Lm, Ln, Lo int32
	var gE, rC, rD, rE, gF, rF, rG, gG, rH, dp, dq, rI, Lp, Lq, Lr, rJ int32
	var gH, Ls, Lt, Lu, Lv, bA, Lw, Lx, Ly, Lz, gI, LA, LB, gJ, rK, gK int32
	var rL, rM, dr, rN, LC, LD, LE, LF, gL, rO, rP, rQ, rR, rS, bB, gM int32
	var LG, LH, bC, LI, rT, LJ, rU, LK, LL, gN, gO, rV, rW, ds, LM, LN int32
	var LO, LP, rX, gP, rY, rZ, bD, r0, LQ, dt, LR, du, gQ, LS, r1, gR int32
	var gS, LT, LU, LV, gT, r2, r3, r4, gU, r5, r6, gV, r7, dv, dw, r8 int32
	var LW, LX, LY, r9, gW, LZ, L0, L3, L4, bE, L6, Ma, Mb, Mc, gX, Md int32
	var Me, gY, sa, gZ, sb, sc, dx, sd, Mf, Mg, Mh, Mi, g0, se, sf, sg int32
	var Mj, sh, Mk, dy, Ml, Mm, g1, si, dz, sj, Mn, Mo, Mp, g2, sk, sl int32
	var sm, g3, sn, so, g4, g5, sp, sq, Mq, Mr, Ms, sr, g6, Mt, Mu, Mv int32
	var Mw, bF, Mx, My, Mz, MA, g7, MB, MC, g8, ss, g9, st, su, ha, sv int32
	var MD, ME, MF, MG, hb, sw, sx, sy, hc, sz, dA, dB, sA, MH, MI, MJ int32
	var sB, hd, MK, ML, MM, MN, bG, MO, MP, MQ, MR, he, MS, MT, hf, sC int32
	var hg, sD, sE, dC, sF, MU, MV, MW, MX, hh, sG, sH, sI, sJ, MY, MZ int32
	var bH, M0, sK, M1, sL, M2, M3, hi, hj, sM, sN, dD, M4, dE, M5, M6 int32
	var M7, sO, hk, sP, sQ, hl, aJ, sR, dF, dG, sS, M8, M9, Na, sT, hm int32
	var Nb, Nc, Nd, Ne, bI, Nf, Ng, Nh, Ni, hn, Nj, Nk, ho, sU, hp, sV int32
	var sW, dH, sX, Nl, Nm, Nn, No, hq, sY, sZ, s0, hr, s1, s2, Np, Nq int32
	var Nr, s3, hs, Ns, Nt, Nu, Nv, bJ, Nw, Nx, Ny, Nz, ht, NA, NB, hu int32
	var s4, hv, s5, s6, hw, s7, NC, ND, NE, NF, hx, s8, s9, ta, tb, tc int32
	var bK, td, NG, NH, bL, NI, te, NJ, tf, NK, NL, hy, z, tg, hz, th int32
	var ti, hA, NM, NN, NO, NP, tj, hB, tk, tl, hC, hD, hE, tm, tn, NQ int32
	var NR, NS, to, hF, NT, NU, NV, NW, bM, NX, NY, NZ, N0, hG, N1, N2 int32
	var hH, tp, hI, tq, tr, hJ, ts, N3, N4, N5, N6, hK, tt, tu, tv, N7 int32
	var N8, hL, hM, tw, tx, hN, ty, tz, dI, tA, N9, Oa, Ob, Oc, hO, tB int32
	var tC, tD, hP, Od, Oe, dJ, tE, tF, Of, Og, Oh, hQ, tG, tH, dK, Oi int32
	var Oj, dL, tI, tJ, Ok, Ol, Om, hR, tK, tL, tM, hS, hT, tN, tO, On int32
	var Oo, Op, tP, hU, Oq, Or, Os, Ot, bN, Ou, Ov, Ow, Ox, hV, Oy, Oz int32
	var hW, tQ, hX, tR, tS, hY, tT, OA, OB, OC, OD, hZ, tU, tV, h0, OE int32
	var OF, bO, OG, tW, OH, tX, OI, OJ, h1, h2, tY, tZ, h3, OK, OL, bP int32
	var OM, t0, ON, t1, OO, OP, R, h4, t2, t3, h5, OQ, OR, bQ, OS, t4 int32
	var OT, t5, OU, OV, ao, h6, t6, t7, t8, OW, t9, h7, ua, ub, uc, ud int32
	var ue, uf, ug, uh, OX, OY, OZ, O0, h8, ui, uj, uk, ul, um, bR, un int32
	var O1, O2, uo, dM, h9, O3, O4, aK, O5, aL, up, uq, O6, aM, ia, ur int32
	var us, ut, uu, uv, O7, O8, O9, uw, ux, uy, ib, Pa, Pb, F, Pc, Pd int32
	var Pe, Pf, uz, uA, uB, uC, uD, Pg, aN, Ph, S, ic, Pi, uE, aO, Pj int32
	var Pk, Pl, uF, uG, uH, uI, uJ, Pm, Pn, T, Po, Pp, U, Pq, Pr, id int32
	var Ps, uK, ie, uL, uM, uN, Pt, uO, uP, uQ, ig, uR, uS, ih, uT, Pu int32
	var uU, ii, uV, uW, ij, Pv, uX, uY, uZ, ik, u0, u1, il, u2, Pw, Px int32
	var Py, Pz, im, u3, u4, u5, PA, PB, u6, PC, PD, in, aP, dN, u7, PE int32
	var aQ, io, u8, u9, PF, va, ip, vb, vc, vd, ve, vf, PG, PH, PI, PJ int32
	var iq, vg, vh, ir, PK, PL, vi, vj, vk, PM, PN, ap, PO, PP, is, aR int32
	var vl, vm, it, vn, vo, vp, PQ, vq, iu, vr, vs, vt, vu, vv, vw, PR int32
	var PS, PT, PU, iv, vx, vy, vz, PV, PW, iw, ix, vA, PX, aS, iy, vB int32
	var vC, iz, vD, PY, PZ, P0, vE, vF, P1, P2, aT, P3, vG, vH, vI, vJ int32
	var vK, P4, P5, P6, P7, iA, vL, vM, vN, P8, P9, vO, Qa, bS, iB, vP int32
	var aU, Qb, vQ, iC, vR, vS, vT, vU, vV, Qc, Qd, Qe, Qf, iD, vW, vX int32
	var iE, Qg, Qh, vY, vZ, v0, Qi, Qj, aV, Qk, v1, iF, v2, v3, v4, v5 int32
	var v6, v7, Ql, Qm, Qn, Qo, iG, v8, v9, wa, Qp, Qq, wb, aq, bT, iH int32
	var Qr, Qs, ar, Qt, Qu, iI, aW, wc, wd, iJ, we, wf, Qv, wg, iK, wh int32
	var wi, wj, wk, wl, Qw, Qx, Qy, Qz, iL, wm, wn, iM, QA, QB, wo, wp int32
	var wq, QC, QD, as, QE, QF, iN, aX, wr, ws, iO, wt, wu, wv, QG, ww int32
	var iP, wx, wy, wz, wA, wB, wC, QH, QI, QJ, QK, iQ, wD, wE, wF, QL int32
	var QM, wG, aY, dO, iR, QN, QO, aZ, wH, wI, wJ, wK, QP, QQ, a0, iS int32
	var wL, wM, wN, iT, wO, wP, wQ, wR, QR, QS, QT, wS, wT, wU, wV, QU int32
	var QV, B, QW, QX, wW, QY, QZ, iU, Q0, at, iV, wX, wY, wZ, Q1, Q2 int32
	var iW, w0, w1, w2, iX, w3, w4, iY, Q3, Q4, w5, iZ, w6, w7, w8, i0 int32
	var w9, xa, xb, Q5, xc, a1, xd, xe, xf, i1, xg, xh, xi, xj, Q6, Q7 int32
	var Q8, Q9, i2, xk, xl, dP, xm, Ra, Rb, Rc, Rd, Re, Rf, V, xn, Rg int32
	var Rh, Ri, Rj, xo, Rk, dQ, xp, xq, xr, xs, Rl, Rm, bU, Rn, Ro, xt int32
	var i3, xu, xv, i4, xw, Rp, Rq, Rr, Rs, i5, xx, xy, Rt, Ru, xz, bV int32
	var bW, i6, Rv, Rw, a2, Rx, Ry, xA, i7, xB, xC, i8, xD, xE, xF, xG int32
	var Rz, RA, RB, a3, i9, xH, xI, ja, xJ, RC, RD, RE, xK, xL, jb, jc int32
	var RF, RG, RH, RI, RJ, xM, RK, RL, xN, RM, RN, RO, RP, au, xO, xP int32
	var xQ, RQ, RR, RS, xR, xS, jd, dR, RT, RU, a4, RV, RW, je, RX, xT int32
	var jf, xU, xV, jg, RY, RZ, xW, xX, xY, jh, xZ, x0, x1, x2, R0, R1 int32
	var R2, R3, ji, x3, x4, dS, R4, R5, bX, jj, R6, x5, R7, x6, R8, R9 int32
	var jk, jl, x7, x8, jm, Sa, Sb, Sc, Sd, x9, jn, ya, yb, bY, jo, bZ int32
	var yc, yd, Se, Sf, Sg, ye, jp, Sh, Si, Sj, Sk, b0, Sl, Sm, Sn, So int32
	var jq, Sp, Sq, jr, yf, js, yg, yh, yi, yj, Sr, Ss, St, Su, jt, yk int32
	var yl, ym, Sv, Sw, b1, b2, Sx, yn, Sy, yo, Sz, SA, ju, jv, yp, yq int32
	var jw, yr, ys, yt, yu, SB, SC, SD, SE, SF, SG, SH, yv, jx, yw, yx int32
	var yy, SI, SJ, SK, SL, yz, jy, yA, yB, dT, a5, b3, yC, yD, SM, SN int32
	var SO, yE, jz, SP, SQ, SR, SS, b4, ST, SU, SV, SW, jA, SX, SY, jB int32
	var yF, jC, yG, yH, yI, yJ, SZ, S0, S1, S2, jD, yK, yL, yM, b5, yN int32
	var yO, S3, S4, S5, yP, jE, S6, S7, S8, S9, b6, Ta, Tb, Tc, Td, jF int32
	var Te, Tf, jG, yQ, jH, yR, yS, yT, yU, Tg, Th, Ti, Tj, jI, yV, yW int32
	var yX, jJ, jK, av, jL, jM, b7, yY, yZ, Tk, Tl, Tm, y0, jN, Tn, To int32
	var Tp, Tq, b8, Tr, Ts, Tt, Tu, jO, Tv, Tw, jP, y1, jQ, y2, y3, y4 int32
	var y5, Tx, Ty, Tz, TA, jR, y6, y7, jS, jT, a6, y8, y9, TB, TC, TD int32
	var za, zb, TE, TF, TG, TH, zc, jU, TI, TJ, TK, TL, b9, TM, TN, TO int32
	var TP, jV, TQ, TR, jW, zd, jX, ze, zf, zg, zh, TS, TT, TU, TV, jY int32
	var zi, zj, jZ, j0, ca, zk, TW, TX, TY, zl, j1, TZ, T1, T2, T3, cb int32
	var T4, T5, T6, T7, j2, T8, T9, j3, zm, j4, zn, zo, zp, zq, Ua, Ub int32
	var Uc, Ud, j5, zr, zs, zt, j6, cc, zu, Ue, Uf, Ug, zv, j7, Uh, Ui int32
	var Uj, Uk, cd, Ul, Um, Un, Uo, j8, Up, Uq, j9, zw, ka, zx, zy, zz int32
	var zA, Ur, Us, Ut, Uu, kb, zB, zC, zD, kc, ce, zE, Uv, Uw, Ux, zF int32
	var kd, Uy, Uz, UA, UB, cf, UC, UD, UE, UF, ke, UG, UH, kf, zG, kg int32
	var zH, zI, zJ, zK, UI, UJ, UK, UL, kh, zL, zM, zN, ki, cg, zO, UM int32
	var UN, UO, zP, kj, UP, UQ, UR, US, ch, UT, UU, UV, UW, kk, UX, UY int32
	var kl, zQ, km, zR, zS, zT, zU, UZ, U0, U1, U2, kn, zV, zW, zX, ko int32
	var ci, zY, U3, U4, U5, zZ, kp, U6, U7, U8, U9, cj, Va, Vb, Vc, Vd int32
	var kq, Ve, Vf, kr, z0, ks, z1, z2, z3, z4, Vg, Vh, Vi, Vj, kt, z5 int32
	var z6, z7, ku, ck, z8, Vk, Vl, Vm, z9, kv, Vn, Vo, Vp, Vq, cl, Vr int32
	var Vs, Vt, Vu, kw, Vv, Vw, kx, Aa, ky, Ab, Ac, Ad, Ae, Vx, Vy, Vz int32
	var VA, kz, Af, Ag, Ah, kA, cm, Ai, VB, VC, VD, Aj, kB, VE, VF, VG int32
	var VH, cn, VI, VJ, VK, VL, kC, VM, VN, kD, Ak, kE, Al, Am, An, Ao int32
	var VO, VP, VQ, VR, kF, Ap, Aq, Ar, kG, co, As, VS, VT, VU, At, kH int32
	var VV, VW, VX, VY, cp, VZ, V0, V1, V2, kI, V3, V4, kJ, Au, kK, Av int32
	var Aw, Ax, Ay, V5, V6, V7, V8, kL, Az, AA, kM, kN, V9, Wa, cq, Wb int32
	var Wc, Wd, We, Wf, Wg, AB, AC, AD, AE, Wh, Wi, Wj, kO, AF, AG, AH int32
	var kP, cr, AI, Wk, Wl, Wm, AJ, kQ, Wn, Wo, Wp, Wq, cs, Wr, Ws, Wt int32
	var Wu, W, Wv, kR, AK, kS, AL, AM, kT, AN, Ww, Wx, Wy, AO, AP, kU int32
	var J, AQ, AR, Wz, WA, WB, kV, AS, WC, WD, WE, ct, WF, WG, WH, WI int32
	var kW, WJ, WK, cu, AT, WL, WM, WN, WO, kX, AU, AV, AW, kY, cv, AX int32
	var WP, WQ, WR, AY, kZ, WS, WT, WU, WV, cw, WW, WX, WY, WZ, X, W0 int32
	var k0, AZ, k1, A0, A1, k2, A2, W1, W2, W3, A3, A4, k3, K, A5, A6 int32
	var W4, W5, W6, k4, A7, W7, W8, W9, cx, Xa, Xb, Xc, Xd, k5, Xe, Xf int32
	var cy, A8, Xg, Xh, Xi, Xj, k6, A9, Ba, Bb, k7, cz, Bc, Xk, Xl, Xm int32
	var Bd, k8, Xn, Xo, Xp, Xq, cA, Xr, Xs, Xt, Xu, Y, Xv, k9, Be, la int32
	var Bf, Bg, lb, Bh, Xw, Xx, Xy, Bi, Bj, lc, L, Bk, Bl, Xz, XA, XB int32
	var ld, Bm, XC, XD, XE, cB, XF, XG, XH, XI, le, XJ, XK, cC, Bn, XL int32
	var XM, XN, XO, lf, Bo, Bp, Bq, lg, aw, Br, XP, XQ, XR, Bs, XS, XT int32
	var XU, XV, Bt, XW, XX, XY, XZ, Bu, lh, X0, X1, X2, X3, cD, X4, X5 int32
	var X6, X7, Z, X8, li, Bv, lj, Bw, Bx, lk, By, X9, Ya, Yb, Bz, BA int32
	var ll, x, BB, BC, Yc, Yd, Ye, BD, BE, Yf, Yg, Yh, BF, BG, Yi, Yj int32
	var Yk, BH, BI, Yl, Ym, Yn, BJ, BK, Yo, Yp, Yq, lm, BL, Yr, Ys, Yt int32
	var cE, Yu, Yv, Yw, Yx, ln, Yy, Yz, BM, lo, BN, YA, BO, cF, BP, YB int32
	var YC, YD, YE, lp, BQ, BR, BS, lq, cG, BT, YF, YG, YH, BU, lr, YI int32
	var YJ, YK, YL, cH, YM, YN, YO, YP, aa, YQ, ls, BV, lt, BW, BX, lu int32
	var BY, YR, YS, YT, BZ, B0, lv, N, B1, B2, YU, YV, YW, lw, B3, YX int32
	var YY, YZ, cI, Y0, Y1, Y2, Y3, lx, Y4, Y5, cJ, ly, B4, Y6, Y7, Y8 int32
	var Y9, lz, B5, B6, lA, lB, B7, B8, Za, Zb, Zc, lC, B9, Ca, Cb, lD int32
	var ax, lE, lF, lG, p, q, a7, g, Cc, lH, i, j, Cd, Ce, Cf, Cg int32
	var lI, lJ, lK, lL, dU, dV, Ch, Ci, Cj, Ck, Cl, C, D, E, Cm, Cn int32
	var k, l, Co, Cp, Cq, lM, lN, lO, Zd, Ze, Zf, lP, t, u, Cr, y int32
	var ab, ac, n, o, Cs, Zg, Zh, Zi, Ct, Cu, Cv, Cw, Cx, Cy, v, O int32
	var P, Cz, c, d, e, f, dW, CA, CB, dX, dY, dZ, d0, d1, CC, CD int32
	var cK, CE, cL, CF, d2, CG, CH, CI, CJ, CK, CL, Zj, CM, Zk, Zl, lQ int32
	var CN, d3, Zm, CO, CP, Zn, Zo, Zp, Zq, Zr, Zs, CQ, lR int32
	var Zt, Zu, Zv, Zw, Zx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C0, Hm, HV, Iu, IT, Jx, Lc, LA, Md, MB, MS, Nj, NA, N1, Oy, Sp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SF, SX, Te, Tv, TQ, T8, Up, UG, UX, Ve, Vv, VM, V3, Wv, WJ, W0
	_, _, _, _, _, _, _ = Xe, Xv, XJ, X8, Yy, YQ, Y4
	ad = 0
	CR = m.G0
	b = CR - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	CS = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[0])))
	if lS == ad {
		goto dU
	}
	if lS == l0 {
		lR = ad
		goto aD
	}
	CT = m.G1
	CU = m.G6
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	m.Env.PyErr_SetString(m, CV, CT+100939)
	a = m.M
	lR = -1
aD:
	m.G0 = b + 288
	return lR
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	lT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lT {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lT + 1
dV:
	lU = m.G1
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[0]))) = l0
	cM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[1]))) = cM
	Q = 1
	if cM == 0 {
		v = Q
		goto g
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lV {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lV + 1
dW:
	lW = m.G1
	lX = m.Env.PyImport_AddModuleRef(m, lW+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[2]))) = lX
	if lX == 0 {
		v = Q
		goto g
	}
	lY = m.G1
	lZ = m.Env.PyImport_AddModuleRef(m, lY+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[3]))) = lZ
	if lZ == 0 {
		v = Q
		goto g
	}
	l1 = 0
	d4 = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[0])))
	CX = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	CY = m.Env.PyObject_SetAttrString(m, CW, d4+82552, CX)
	a = m.M
	if CY < l1 {
		O = l1
		P = Q
		goto l
	}
	CZ = m.G7
	d5 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	if d5&-65536 == 51314688 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(d5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(d5)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	d6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6 + 45995
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6 + 45249
	l2 = b + 80
	C0 = m.Env.PyOS_snprintf(m, l2, int32(200), d6+66868, b+32)
	a = m.M
	d7 = 0
	C1 = m.Env.PyErr_WarnEx(m, d7, l2, int32(1))
	a = m.M
	if d7 <= C1 {
		goto aE
	}
	O = d7
	P = 1
l:
	Cz = 0
	c = O
	d = P
	e = Cz
	f = Cz
a:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dW == 0 {
		goto z
	}
	CA = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < CA {
		goto z
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = CB
	if CB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
z:
	dX = c
	dY = d
	dZ = e
	d0 = f
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d1 == 0 {
		goto B
	}
	CC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < CC {
		goto B
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = CD
	if CD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
B:
	cK = dX
	CE = dY
	cL = dZ
	CF = d0
dX:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d2 == 0 {
		goto C
	}
	CG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < CG {
		goto C
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = CH
	if CH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
C:
	if cL == 0 {
		goto D
	}
	CI = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < CI {
		goto D
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = CJ
	if CJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
D:
	if cK == 0 {
		goto E
	}
	CK = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < CK {
		goto E
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = CL
	if CL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
E:
	Zj = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[0])))
	if CM == 0 {
		goto dY
	}
	Zk = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[1])))
	if CF^1|base.B2i32(Zl == 0) != 0 {
		d3 = CM
		goto dZ
	}
	lQ = m.G1
	Fn1708(m, lQ+45990, CE, lQ+2326)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[0])))
	if CN == 0 {
		goto m
	}
	d3 = CN
dZ:
	Zm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[0]))) = 0
	CO = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CO {
		goto m
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CP
	if CP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
m:
	Zr = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[0])))
	if Zs != 0 {
		goto d0
	}
	CQ = -1
d1:
	lR = CQ
	goto aD
g:
	O = 0
	P = v
	goto l
aE:
	d8 = 0
	C2 = m.G1
	l3 = m.Env.PyTuple_New(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[4]))) = l3
	if l3 == d8 {
		O = d8
		P = Q
		goto l
	}
	d9 = 0
	l4 = m.G1
	l5 = m.Env.PyBytes_FromStringAndSize(m, l4+102944, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[5]))) = l5
	if l5 == d9 {
		O = d9
		P = Q
		goto l
	}
	ea = 0
	l6 = m.G1
	l7 = m.Env.PyUnicode_FromStringAndSize(m, l6+102944, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[6]))) = l7
	if l7 == ea {
		O = ea
		P = Q
		goto l
	}
	eb = 0
	w = m.Env.PyBytes_FromStringAndSize(m, eb, int32(4753))
	a = m.M
	if w == eb {
		O = eb
		P = Q
		goto l
	}
	a8 = w + 16
	l8 = 0
	l9 = l8
	ec = l8
d2:
	C3 = m.G1
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(C3+161168+ec))))
	ay = l9
	cN = C4 | 65280
	ae = ec + 1
d3:
	if cN&1 == 0 {
		goto d4
	}
	C5 = m.G1
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(C5+161168+ae))))
	*(*uint8)(unsafe.Add(a, uint32(a8+ay))) = uint8(C6)
	ma = 1
	cP = ay + ma
	cQ = ae + ma
d5:
	if 4753 <= uint32(cP) {
		goto d6
	}
	if cN&512 == 0 {
		l9 = cP
		ec = cQ
		goto d2
	}
	ay = cP
	cN = int32(uint32(cN) >> 1)
	ae = cQ
	goto d3
d6:
	if cQ != 3466 {
		goto d7
	}
	eh = 0
	ei = eh
	cR = eh
	ej = eh
d8:
	Da = m.G1
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(Da+160080+cR))))
	me = Db & 63
	mf = 0
	cS = m.Env.PyUnicode_DecodeUTF8(m, a8+ei, me, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	if cS == mf {
		cT = cS
		goto aF
	}
	if uint32(ej) < 25 {
		cT = cS
		goto aF
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cT = Dc
aF:
	if cT != 0 {
		goto d9
	}
	mg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mg {
		goto aG
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mh
	if mh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	O = 0
	P = 1
	goto l
d4:
	mb = ae + 2
	C7 = m.G1
	mc = C7 + 161168 + ae
	md = int32(*(*int8)(unsafe.Add(a, uint32(mc))))
	ed = md & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(mc+1))))
	if md <= -1 {
		goto ea
	}
	ee = mb
	cO = a9
	ef = ed
aH:
	eg = cO + 3
	if eg == 0 {
		goto eb
	}
	base.MemoryCopy(m, a8+ay, a8+(ay-(ef+cO))+-3, eg)
eb:
	cP = eg + ay
	cQ = ee
	goto d5
ea:
	if !(base.I32_extend8_s(a9) < 0) {
		ee = mb
		cO = a9 & 31
		ef = a9<<2&384 + ed
		goto aH
	}
	C8 = m.G1
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(C8+161168+ae+2))))
	ee = ae + 3
	cO = C9
	ef = a9<<7&16256 + ed
	goto aH
aI:
	Cy = 0
	c = Cy
	d = Ct
	e = Cx
	f = Cy
	goto a
aJ:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	O = 0
	P = Cw
	goto l
d7:
	Zg = m.G1
	Zh = m.G6
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)))
	m.Env.PyErr_SetString(m, Zi, Zg+66037)
	a = m.M
	Ct = 1
	Cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Cu {
		Cx = 0
		goto aI
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Cv
	if Cv != 0 {
		Cx = 0
		goto aI
	}
	Cw = Ct
	goto aJ
ec:
	ek = mi
	cU = -152
ed:
	mk = m.G1
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(mk+161008+cU+152))))
	mm = m.Env.PyBytes_FromStringAndSize(m, a8+ek, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mk+874388+cU+1432))) = mm
	if mm != 0 {
		goto ee
	}
	el = 1
	mn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mn {
		n = el
		o = 0
		goto e
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mo
	mp = 0
	if mo == mp {
		Cw = el
		goto aJ
	}
	n = el
	o = mp
e:
	Cs = 0
	c = Cs
	d = n
	e = Cs
	f = o
	goto a
d9:
	Dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dd+874388+cR+360))) = cT
	mi = ei + me
	mj = ej + 1
	if mj != 230 {
		ei = mi
		cR = cR + 4
		ej = mj
		goto d8
	}
	goto ec
ef:
	mr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mr {
		goto aK
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ms
	if ms != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	em = 360
eg:
	mt = 1
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De+874388+em)))
	Dg = m.Env.PyObject_Hash(m, Df)
	a = m.M
	if Dg == -1 {
		v = mt
		goto g
	}
	mu = em + 4
	if mu != 1432 {
		em = mu
		goto eg
	}
	Dh = m.G1
	mv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[7]))) = mv
	if mv == 0 {
		v = mt
		goto g
	}
	A = 1
	Di = m.G1
	mw = m.Env.PyLong_FromLong(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[8]))) = mw
	if mw == 0 {
		v = A
		goto g
	}
	Dj = m.G1
	mx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[9]))) = mx
	if mx == 0 {
		v = A
		goto g
	}
	Dk = m.G1
	my = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[10]))) = my
	if my == 0 {
		v = A
		goto g
	}
	Dl = m.G1
	mz = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[11]))) = mz
	if mz == 0 {
		v = A
		goto g
	}
	Dm = m.G1
	mA = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[12]))) = mA
	if mA == 0 {
		v = A
		goto g
	}
	Dn = m.G1
	mB = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[13]))) = mB
	if mB == 0 {
		v = A
		goto g
	}
	Do = m.G1
	mC = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[14]))) = mC
	if mC == 0 {
		v = A
		goto g
	}
	Dp = m.G1
	mD = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[15]))) = mD
	if mD == 0 {
		v = A
		goto g
	}
	Dq = m.G1
	mE = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[16]))) = mE
	if mE == 0 {
		v = A
		goto g
	}
	Dr = m.G1
	mF = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[17]))) = mF
	if mF == 0 {
		v = A
		goto g
	}
	en = 0
	Ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ds != 0 {
		y = en
		goto i
	}
	Dt = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Dt
	mG = 1
	ba = m.Env.PyTuple_Pack(m, mG, b+16)
	a = m.M
	if ba == 0 {
		goto eh
	}
	mH = m.G1
	mI = Fn1696(m, 0, mH+697256, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[18]))) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mJ {
		mL = mI
		goto ei
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mK
	if mK != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ej:
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[18])))
	mL = Dv
ei:
	if mL != 0 {
		goto ek
	}
eh:
	Dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dw != 0 {
		ab = en
		ac = mG
		goto n
	}
ek:
	Dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dx != 0 {
		y = en
		goto i
	}
	eo = m.G1
	mM = 0
	Dy = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[18])))
	mN = Fn1696(m, Dy, eo+697336, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[19]))) = mN
	if mN != 0 {
		goto el
	}
	Dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dz != 0 {
		y = mM
		goto i
	}
el:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[20])))
	if DB == 0 {
		goto em
	}
	mO = 0
	ep = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[0])))
	DD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[21])))
	DE = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[22])))
	DF = m.Env.PyObject_SetAttr(m, DC, DD, DE)
	a = m.M
	if DF < mO {
		y = mO
		goto i
	}
em:
	eq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eq != 0 {
		goto en
	}
	ab = 0
	ac = 1
n:
	c = ab
	d = ac
	e = 0
	f = 1
	goto a
ee:
	mq = cU + 4
	if mq != 0 {
		ek = ek + ml
		cU = mq
		goto ed
	}
	goto ef
i:
	ab = y
	ac = 1
	goto n
en:
	DG = m.G1
	DH = m.Env.PyDict_GetItemString(m, eq, DG+45995)
	a = m.M
	if DH != 0 {
		goto eo
	}
	mP = 0
	mQ = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[0])))
	DJ = m.Env.PyDict_SetItemString(m, eq, mQ+45995, DI)
	a = m.M
	if DJ < mP {
		y = mP
		goto i
	}
eo:
	mR = 0
	DK = Fn1697(m)
	a = m.M
	if DK < mR {
		y = mR
		goto i
	}
	mS = 0
	DL = Fn1698(m)
	a = m.M
	if DL < mS {
		y = mS
		goto i
	}
	mT = 0
	DM = Fn1699(m)
	a = m.M
	if DM < mT {
		y = mT
		goto i
	}
	mU = 0
	DN = Fn1700(m)
	a = m.M
	if DN < mU {
		y = mU
		goto i
	}
	mV = 0
	DO = Fn1701(m)
	a = m.M
	if DO < mV {
		y = mV
		goto i
	}
	mW = 0
	DP = Fn1702(m)
	a = m.M
	if DP < mW {
		y = mW
		goto i
	}
	mX = 0
	DQ = Fn1703(m)
	a = m.M
	if DQ < mX {
		y = mX
		goto i
	}
	cV = 0
	DR = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[23])))
	cW = Fn1704(m, DS, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	if cW == cV {
		y = cV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	mY = 0
	af = 1
	mZ = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[23])))
	DV = m.Env.PyDict_SetItem(m, DT, DU, cW)
	a = m.M
	if !(mY <= DV) {
		c = mY
		d = 1
		e = 0
		f = af
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < m0 {
		goto aL
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = m1
	if m1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aL:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[24])))
	cY = Fn1704(m, DX, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	m2 = 2
	if cY == 0 {
		c = 0
		d = m2
		e = cX
		f = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	m3 = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	DZ = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[24])))
	D0 = m.Env.PyDict_SetItem(m, DY, DZ, cY)
	a = m.M
	if D0 < 0 {
		n = m2
		o = af
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m4 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < m4 {
		goto aM
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = m5
	if m5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aM:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[25])))
	c0 = Fn1704(m, D2, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c0
	m6 = 3
	if c0 == 0 {
		c = 0
		d = m6
		e = cZ
		f = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c0
	m7 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	D4 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[25])))
	D5 = m.Env.PyDict_SetItem(m, D3, D4, c0)
	a = m.M
	if D5 < 0 {
		n = m6
		o = af
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m8 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < m8 {
		goto aN
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = m9
	if m9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[26])))
	c2 = Fn1704(m, D7, c1, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	na = 4
	if c2 == 0 {
		c = 0
		d = na
		e = c1
		f = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	eu = 0
	nb = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	D9 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[26])))
	Ea = m.Env.PyDict_SetItem(m, D8, D9, c2)
	a = m.M
	if Ea < eu {
		c = eu
		d = na
		e = eu
		f = af
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nc = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nc {
		goto aO
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = nd
	if nd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aO:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ew
	ne = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Eb
	c3 = 1
	Ec = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[28])))
	c4 = Fn1704(m, Ec, b+80, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c4
	ex = 5
	if c4 == 0 {
		c = 0
		d = ex
		e = ew
		f = c3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	Ed = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[27])))
	ey = Fn1705(m, c4, nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	if ey == 0 {
		c = 0
		d = ex
		e = ew
		f = c3
		goto a
	}
	ez = 0
	Ee = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[1])))
	Eg = m.Env.PyDict_SetItem(m, Ef, nf, ey)
	a = m.M
	if Eg < ez {
		c = ez
		d = ex
		e = ez
		f = c3
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ng = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < ng {
		goto aP
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = nh
	if nh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aP:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ni = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ni {
		goto aQ
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = nj
	if nj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nk = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Eh
	G = 1
	Ei = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[30])))
	c5 = Fn1704(m, Ei, b+80, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5
	eD = 6
	if c5 == 0 {
		c = 0
		d = eD
		e = eB
		f = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	Ej = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[29])))
	eE = Fn1705(m, c5, nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	if eE == 0 {
		c = 0
		d = eD
		e = eB
		f = G
		goto a
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[1])))
	Em = m.Env.PyDict_SetItem(m, El, nl, eE)
	a = m.M
	if Em < 0 {
		n = eD
		o = G
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nm = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < nm {
		goto aR
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = nn
	if nn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
aR:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = no
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	np = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < np {
		goto aS
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = nq
	if nq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = En
	Eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Eo
	Ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Eq
	Zt = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Zu
	Er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Er
	Es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Es
	Et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Et
	Eu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ev
	Ew = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ey
	Ez = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Ez
	EA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = EA
	EB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = EB
	EC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = EC
	ED = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ED
	EE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = EE
	EF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	eH = Fn1704(m, EF, b+80, 22)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	if eH == 0 {
		c = no
		d = 7
		e = 0
		f = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eH
	s = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EH
	EI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EI
	EJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = EJ
	Zv = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Zw
	EK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = EK
	EL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = EL
	EM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = EM
	EN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = EN
	EO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = EO
	EP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = EP
	EQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = EQ
	ER = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ER
	ES = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ES
	ET = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ET
	EU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = EU
	EV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = EW
	EX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = EX
	c6 = 0
ep:
	EY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nr = *(*int32)(unsafe.Add(a, uint32(b+80+c6)))
	c7 = Fn1705(m, EY, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	ns = 7
	if c7 == 0 {
		t = ns
		u = G
		goto h
	}
	EZ = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[1])))
	if c6 != 12 {
		goto eq
	}
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[50])))
	E2 = m.Env.PyDict_SetItem(m, nt, E1, c7)
	a = m.M
	if 0 <= E2 {
		goto aT
	}
	t = 11
	u = G
h:
	Cr = 0
	c = Cr
	d = t
	e = Cr
	f = u
	goto a
er:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nx = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nx {
		goto aU
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ny
	if ny != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
aU:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nz
	az = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E5
	E6 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E6
	E7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E7
	E8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
	eK = Fn1704(m, E9, b+80, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eK
	if eK != 0 {
		goto es
	}
	c = nz
	d = 32
	e = 0
	f = G
	goto a
aT:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nu = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < nu {
		goto aV
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = nv
	if nv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nw = c6 + 4
	if nw != 88 {
		c6 = nw
		goto ep
	}
	goto er
eq:
	E3 = m.Env.PyDict_SetItem(m, nt, nr, c7)
	a = m.M
	if E3 < 0 {
		t = ns
		u = G
		goto h
	}
	goto aT
es:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eK
	bb = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Fa
	Fb = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fb
	Fc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Fc
	Fd = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Fe
	eL = b + 80
	eM = 0
et:
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nA = *(*int32)(unsafe.Add(a, uint32(eL)))
	bc = Fn1705(m, Ff, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	nB = 32
	if bc == 0 {
		lP = nB
		goto F
	}
	Fg = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[1])))
	switch eM + -3 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	Fn = m.Env.PyDict_SetItem(m, eN, nA, bc)
	a = m.M
	if Fn < 0 {
		lP = nB
		goto F
	}
aW:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nC = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nC {
		goto aX
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = nD
	if nD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nE = eM + 1
	if nE != 5 {
		eL = eL + 4
		eM = nE
		goto et
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nF = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < nF {
		goto aY
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = nG
	if nG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
aY:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1706(m, bd, b+76, b+64, b+60)
	a = m.M
	nH = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Fo
	Fp = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[26])))
	eQ = Fn1704(m, Fp, b+80, 1)
	a = m.M
	if eQ == c8 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[57])))
	eR = Fn1705(m, eQ, Fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	if eR == 0 {
		goto G
	}
	nI = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	Ft = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[58])))
	Fu = m.Env.PyDict_SetItem(m, Fs, Ft, eR)
	a = m.M
	if Fu < 0 {
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nJ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < nJ {
		goto aZ
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nK
	if nK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nL = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < nL {
		goto a0
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = nM
	if nM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
a0:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1694(m, Fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1694(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c9
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1694(m, Fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
ew:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1706(m, be, b+60, b+64, b+76)
	a = m.M
	nT = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = FQ
	FR = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[26])))
	eW = Fn1704(m, FR, b+80, 1)
	a = m.M
	if eW == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[59])))
	eX = Fn1705(m, eW, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	if eX == 0 {
		goto H
	}
	nU = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	FV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[60])))
	FW = m.Env.PyDict_SetItem(m, FU, FV, eX)
	a = m.M
	if FW < 0 {
		goto H
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nV = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < nV {
		goto a1
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = nW
	if nW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nX = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < nX {
		goto a2
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = nY
	if nY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
a2:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	FX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1694(m, FX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	FY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1694(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1694(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
ex:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1706(m, bg, b+76, b+64, b+60)
	a = m.M
	n0 = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Gj
	Gk = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[62])))
	e1 = Fn1704(m, Gk, b+80, 1)
	a = m.M
	if e1 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e1
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[61])))
	e2 = Fn1705(m, e1, Gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	if e2 == 0 {
		goto I
	}
	n1 = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	Go = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[63])))
	Gp = m.Env.PyDict_SetItem(m, Gn, Go, e2)
	a = m.M
	if Gp < 0 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n2 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < n2 {
		goto a3
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = n3
	if n3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n4 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < n4 {
		goto a4
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = n5
	if n5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
a4:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1694(m, Gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1694(m, Gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1694(m, Gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
ey:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[25])))
	bi = Fn1711(m, GN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	h = 1
	e6 = 58
	n7 = 0
	if bi != 0 {
		goto ez
	}
	c = 0
	d = e6
	e = n7
	f = h
	goto a
F:
	t = lP
	u = 1
	goto h
ev:
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[64])))
	Fm = m.Env.PyDict_SetItem(m, eN, Fl, bc)
	a = m.M
	if 0 <= Fm {
		goto aW
	}
	t = 37
	u = 1
	goto h
eu:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[65])))
	Fj = m.Env.PyDict_SetItem(m, eN, Fi, bc)
	a = m.M
	if 0 <= Fj {
		goto aW
	}
	lP = 36
	goto F
J:
	Zd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ze = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1710(m, bd, Zd, Ze, Zf)
	a = m.M
	c = lM
	d = lN
	e = lO
	f = 1
	goto a
a5:
	lM = c8
	lN = Cq
	lO = 0
	goto J
G:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, Fy)
	a = m.M
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nN
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nN
	FA = m.G3
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	FC = Fn1707(m, bd, FB)
	a = m.M
	if FC == 0 {
		Cq = 41
		goto a5
	}
	da = m.G1
	Fn1708(m, da+45995, 41, da+2326)
	a = m.M
	Fn1709(m, bd, b+72, b+68, b+56)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = FD
	eU = 43
	FE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[26])))
	ag = Fn1704(m, FE, b+80, 1)
	a = m.M
	if ag == 0 {
		Cq = eU
		goto a5
	}
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[66])))
	aA = Fn1705(m, ag, FG)
	a = m.M
	if aA == 0 {
		lM = c8
		lN = eU
		lO = ag
		goto J
	}
	nO = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	FI = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[58])))
	FJ = m.Env.PyDict_SetItem(m, FH, FI, aA)
	a = m.M
	if !(0 <= FJ) {
		lM = aA
		lN = eU
		lO = ag
		goto J
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nP {
		goto a6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nQ
	if nQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a6:
	nR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nR {
		goto a7
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nS
	if nS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, FK)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	FL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, FL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV
	FM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, FM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	FN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	FO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1710(m, bd, FN, FO, FP)
	a = m.M
	goto ew
a8:
	c = Co
	d = Cp
	e = 0
	f = 1
	goto a
H:
	aB = 0
	Fn1694(m, aB)
	a = m.M
	Fn1694(m, aB)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, F2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	F3 = m.G3
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	F5 = Fn1707(m, be, F4)
	a = m.M
	if F5 != 0 {
		goto eA
	}
	nZ = 46
eB:
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1710(m, be, Ga, Gb, Gc)
	a = m.M
	Co = aB
	Cp = nZ
	goto a8
eC:
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, Gd)
	a = m.M
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e0
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, Ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, Gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e0
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1710(m, be, Gg, Gh, Gi)
	a = m.M
	goto ex
eA:
	bf = m.G1
	Fn1708(m, bf+45995, 46, bf+2326)
	a = m.M
	Fn1709(m, be, b+56, b+68, b+72)
	a = m.M
	F6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	F7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[60])))
	F8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	F9 = m.Env.PyDict_SetItem(m, F6, F7, F8)
	a = m.M
	if 0 <= F9 {
		goto eC
	}
	nZ = 49
	goto eB
I:
	aC = 0
	Fn1694(m, aC)
	a = m.M
	Fn1694(m, aC)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, Gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, Gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, Gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	Gw = m.G3
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	Gy = Fn1707(m, bg, Gx)
	a = m.M
	if Gy != 0 {
		goto eD
	}
	n6 = 52
eE:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	GE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	GF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1710(m, bg, GD, GE, GF)
	a = m.M
	Co = aC
	Cp = n6
	goto a8
eF:
	GG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1694(m, GG)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	GH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e5
	GI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, GI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	GK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	GL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1710(m, bg, GJ, GK, GL)
	a = m.M
	goto ey
eD:
	bh = m.G1
	Fn1708(m, bh+45995, 52, bh+2326)
	a = m.M
	Fn1709(m, bg, b+72, b+68, b+56)
	a = m.M
	Gz = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	GA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	GB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	GC = m.Env.PyDict_SetItem(m, Gz, GA, GB)
	a = m.M
	if 0 <= GC {
		goto eF
	}
	n6 = 55
	goto eE
ez:
	GO = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[67])))
	GP = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(GP)+72))
	if n9 == 0 {
		goto eG
	}
	GQ = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, bi, n8)
	a = m.M
	e7 = GQ
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	if e7 != 0 {
		goto eI
	}
	c = 0
	d = e6
	e = n7
	f = h
	goto a
eG:
	GR = m.Env.PyObject_GetAttr(m, bi, n8)
	a = m.M
	e7 = GR
	goto eH
eI:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oa = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oa {
		goto a9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ob
	if ob != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
a9:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	GU = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[68])))
	GV = m.Env.PyObject_RichCompare(m, GT, GU, e9)
	a = m.M
	oc = Fn1712(m, GV)
	a = m.M
	if oc < e9 {
		n = e6
		o = h
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	od = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < od {
		goto ba
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = oe
	if oe != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
ba:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if oc == bj {
		goto eJ
	}
	fb = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	ah = 60
	if fb != 0 {
		goto eK
	}
	c = 0
	d = ah
	e = bj
	f = h
	goto a
k:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[25])))
	br = Fn1711(m, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	fI = 93
	if br != 0 {
		goto eL
	}
	c = 0
	d = fI
	e = fH
	f = h
	goto a
w:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	H = de
	goto k
eJ:
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[25])))
	bl = Fn1711(m, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	fh = 63
	if bl != 0 {
		goto eM
	}
	c = 0
	d = fh
	e = bj
	f = h
	goto a
eK:
	of = 0
	og = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[69])))
	GX = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[35])))
	GY = m.Env.PyDict_SetItem(m, fb, GW, GX)
	a = m.M
	if !(of <= GY) {
		c = 0
		d = ah
		e = of
		f = h
		goto a
	}
	oh = m.G1
	oi = 0
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G2 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[70])))
	G4 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[33])))
	G9 = m.Env.PyDict_SetItem(m, GZ, G2, G4)
	a = m.M
	if !(oi <= G9) {
		c = 0
		d = ah
		e = oi
		f = h
		goto a
	}
	oj = m.G1
	ok = 0
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Hb = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[71])))
	Hc = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[33])))
	Hd = m.Env.PyDict_SetItem(m, Ha, Hb, Hc)
	a = m.M
	if !(ok <= Hd) {
		c = 0
		d = ah
		e = ok
		f = h
		goto a
	}
	ol = m.G1
	fc = 0
	He = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Hf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[72])))
	Hg = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[33])))
	Hh = m.Env.PyDict_SetItem(m, He, Hf, Hg)
	a = m.M
	if !(fc <= Hh) {
		c = 0
		d = ah
		e = fc
		f = h
		goto a
	}
	bk = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[73])))
	Hj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[74])))
	Hk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	Hl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[75])))
	fd = Fn1713(m, bk+696656, Hi, Hj, Hk, Hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fd
	if fd == 0 {
		c = 0
		d = ah
		e = fc
		f = h
		goto a
	}
	Hm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Hn)+76)) = fe
	om = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < om {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = om + 1
	ff = *(*int32)(unsafe.Add(a, uint32(b)+68))
	on = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < on {
		goto K
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = oo
	if oo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
K:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = op
	oq = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	Hp = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[73])))
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hr = m.Env.PyDict_SetItem(m, Ho, Hp, Hq)
	a = m.M
	if Hr < op {
		n = ah
		o = h
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	or = *(*int32)(unsafe.Add(a, uint32(fg)))
	if !(or <= 1073741823) {
		H = b + 56
		goto k
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = os
	ot = b + 56
	if os == 0 {
		de = ot
		df = fg
		goto w
	}
	H = ot
	goto k
eM:
	Hu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[67])))
	Hv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if ov == 0 {
		goto eN
	}
	Hw = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, bl, ou)
	a = m.M
	fi = Hw
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	if fi != 0 {
		goto eP
	}
	c = 0
	d = fh
	e = bj
	f = h
	goto a
eN:
	Hx = m.Env.PyObject_GetAttr(m, bl, ou)
	a = m.M
	fi = Hx
	goto eO
eP:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ow = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ow {
		goto bb
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = ox
	if ox != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bb:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	HA = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[76])))
	HB = m.Env.PyObject_RichCompare(m, Hz, HA, fk)
	a = m.M
	oy = Fn1712(m, HB)
	a = m.M
	if oy < fk {
		n = fh
		o = h
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oz = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < oz {
		goto bc
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = oA
	if oA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bc:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if oy == bm {
		goto eQ
	}
	fm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	ai = 65
	if fm != 0 {
		goto eR
	}
	c = 0
	d = ai
	e = bm
	f = h
	goto a
eQ:
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[25])))
	bo = Fn1711(m, H2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	fs = 72
	if bo != 0 {
		goto eS
	}
	c = 0
	d = fs
	e = bm
	f = h
	goto a
eR:
	oB = 0
	oC = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[69])))
	HD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[35])))
	HE = m.Env.PyDict_SetItem(m, fm, HC, HD)
	a = m.M
	if !(oB <= HE) {
		c = 0
		d = ai
		e = oB
		f = h
		goto a
	}
	oD = m.G1
	oE = 0
	HF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	HG = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[70])))
	HH = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[33])))
	HI = m.Env.PyDict_SetItem(m, HF, HG, HH)
	a = m.M
	if !(oE <= HI) {
		c = 0
		d = ai
		e = oE
		f = h
		goto a
	}
	oF = m.G1
	oG = 0
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	HK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[71])))
	HL = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[33])))
	HM = m.Env.PyDict_SetItem(m, HJ, HK, HL)
	a = m.M
	if !(oG <= HM) {
		c = 0
		d = ai
		e = oG
		f = h
		goto a
	}
	oH = m.G1
	fn = 0
	HN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	HO = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[72])))
	HP = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[33])))
	HQ = m.Env.PyDict_SetItem(m, HN, HO, HP)
	a = m.M
	if !(fn <= HQ) {
		c = 0
		d = ai
		e = fn
		f = h
		goto a
	}
	bn = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	HS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[74])))
	HT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	HU = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[77])))
	fo = Fn1713(m, bn+696672, HR, HS, HT, HU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fo
	if fo == 0 {
		c = 0
		d = ai
		e = fn
		f = h
		goto a
	}
	HV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(HW)+76)) = fp
	oI = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < oI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = oI + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oJ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < oJ {
		goto L
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = oK
	if oK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
L:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oL
	oM = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[1])))
	HY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[73])))
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H0 = m.Env.PyDict_SetItem(m, HX, HY, HZ)
	a = m.M
	if H0 < oL {
		n = ai
		o = h
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oN = *(*int32)(unsafe.Add(a, uint32(fr)))
	if !(oN <= 1073741823) {
		H = b + 56
		goto k
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = oO
	oP = b + 56
	if oO == 0 {
		de = oP
		df = fr
		goto w
	}
	H = oP
	goto k
eS:
	H3 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[67])))
	H4 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(H4)+72))
	if oR == 0 {
		goto eT
	}
	H5 = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, bo, oQ)
	a = m.M
	ft = H5
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ft
	if ft != 0 {
		goto eV
	}
	c = 0
	d = fs
	e = bm
	f = h
	goto a
eT:
	H6 = m.Env.PyObject_GetAttr(m, bo, oQ)
	a = m.M
	ft = H6
	goto eU
eV:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oS = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < oS {
		goto bd
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = oT
	if oT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bd:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H9 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[78])))
	Ia = m.Env.PyObject_RichCompare(m, H8, H9, fv)
	a = m.M
	oU = Fn1712(m, Ia)
	a = m.M
	if oU < fv {
		n = fs
		o = h
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oV = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < oV {
		goto be
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = oW
	if oW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
be:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	aD = m.Env.PyDict_New(m)
	a = m.M
	if oU == dd {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aj = 74
	if aD != 0 {
		goto eX
	}
	c = 0
	d = aj
	e = dd
	f = h
	goto a
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	ak = 81
	if aD != 0 {
		goto eY
	}
	c = 0
	d = ak
	e = dd
	f = h
	goto a
eX:
	oX = 0
	oY = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[69])))
	Ic = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[35])))
	Id = m.Env.PyDict_SetItem(m, aD, Ib, Ic)
	a = m.M
	if !(oX <= Id) {
		c = 0
		d = aj
		e = oX
		f = h
		goto a
	}
	oZ = m.G1
	o0 = 0
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+68))
	If = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[70])))
	Ig = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[33])))
	Ih = m.Env.PyDict_SetItem(m, Ie, If, Ig)
	a = m.M
	if !(o0 <= Ih) {
		c = 0
		d = aj
		e = o0
		f = h
		goto a
	}
	o1 = m.G1
	o2 = 0
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ij = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[71])))
	Ik = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[33])))
	Il = m.Env.PyDict_SetItem(m, Ii, Ij, Ik)
	a = m.M
	if !(o2 <= Il) {
		c = 0
		d = aj
		e = o2
		f = h
		goto a
	}
	o3 = m.G1
	fx = 0
	Im = *(*int32)(unsafe.Add(a, uint32(b)+68))
	In = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[72])))
	Io = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[33])))
	Ip = m.Env.PyDict_SetItem(m, Im, In, Io)
	a = m.M
	if !(fx <= Ip) {
		c = 0
		d = aj
		e = fx
		f = h
		goto a
	}
	bp = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	Ir = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[74])))
	Is = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[79])))
	fy = Fn1713(m, bp+696688, Iq, Ir, Is, It)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fy
	if fy == 0 {
		c = 0
		d = aj
		e = fx
		f = h
		goto a
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Iv)+76)) = fz
	o4 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < o4 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = o4 + 1
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	o5 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < o5 {
		goto M
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = o6
	if o6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
M:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o7
	o8 = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	Ix = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[73])))
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Iz = m.Env.PyDict_SetItem(m, Iw, Ix, Iy)
	a = m.M
	if Iz < o7 {
		n = aj
		o = h
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o9 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if !(o9 <= 1073741823) {
		H = b + 56
		goto k
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pa
	pb = b + 56
	if pa == 0 {
		de = pb
		df = fB
		goto w
	}
	H = pb
	goto k
eY:
	pc = 0
	pd = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[69])))
	IB = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[35])))
	IC = m.Env.PyDict_SetItem(m, aD, IA, IB)
	a = m.M
	if !(pc <= IC) {
		c = 0
		d = ak
		e = pc
		f = h
		goto a
	}
	pe = m.G1
	pf = 0
	ID = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IE = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[70])))
	IF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[33])))
	IG = m.Env.PyDict_SetItem(m, ID, IE, IF)
	a = m.M
	if !(pf <= IG) {
		c = 0
		d = ak
		e = pf
		f = h
		goto a
	}
	pg = m.G1
	ph = 0
	IH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	II = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[71])))
	IJ = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[33])))
	IK = m.Env.PyDict_SetItem(m, IH, II, IJ)
	a = m.M
	if !(ph <= IK) {
		c = 0
		d = ak
		e = ph
		f = h
		goto a
	}
	pi = m.G1
	fC = 0
	IL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IM = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[72])))
	IN = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[33])))
	IO = m.Env.PyDict_SetItem(m, IL, IM, IN)
	a = m.M
	if !(fC <= IO) {
		c = 0
		d = ak
		e = fC
		f = h
		goto a
	}
	bq = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[73])))
	IQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[74])))
	IR = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	IS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[80])))
	fD = Fn1713(m, bq+696704, IP, IQ, IR, IS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	if fD == 0 {
		c = 0
		d = ak
		e = fC
		f = h
		goto a
	}
	IT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	IU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(IU)+76)) = fE
	pj = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < pj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = pj + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pk = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < pk {
		goto N
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = pl
	if pl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
N:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	pn = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	IW = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[73])))
	IX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IY = m.Env.PyDict_SetItem(m, IV, IW, IX)
	a = m.M
	if IY < pm {
		n = ak
		o = h
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	po = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(po <= 1073741823) {
		H = b + 68
		goto k
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = pp
	pq = b + 68
	if pp != 0 {
		H = pq
		goto k
	}
	de = pq
	df = fG
	goto w
eL:
	I1 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[67])))
	I2 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(I2)+72))
	if ps == 0 {
		goto eZ
	}
	I3 = m.T0[ps].(func(*base.Module, int32, int32) int32)(m, br, pr)
	a = m.M
	fJ = I3
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if fJ != 0 {
		goto e1
	}
	c = 0
	d = fI
	e = fH
	f = h
	goto a
eZ:
	I4 = m.Env.PyObject_GetAttr(m, br, pr)
	a = m.M
	fJ = I4
	goto e0
e1:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pt {
		goto bf
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = pu
	if pu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bf:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fL
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I7 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[68])))
	I8 = m.Env.PyObject_RichCompare(m, I6, I7, fL)
	a = m.M
	pv = Fn1712(m, I8)
	a = m.M
	if pv < fL {
		n = fI
		o = h
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pw = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pw {
		goto bg
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = px
	if px != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bg:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	if pv == dg {
		goto e2
	}
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[49])))
	fN = Fn1711(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fN
	py = 97
	if fN != 0 {
		goto e3
	}
	c = 0
	d = py
	e = dg
	f = h
	goto a
x:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pS
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[45])))
	fX = Fn1711(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	if fX != 0 {
		goto e4
	}
	k = 105
	l = pS
d:
	dX = 0
	dY = k
	dZ = l
	d0 = 1
	goto A
e2:
	fQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	al = 101
	if fQ != 0 {
		goto e5
	}
	c = 0
	d = al
	e = dg
	f = h
	goto a
e3:
	fO = 0
	pz = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[1])))
	Jc = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[81])))
	Jd = m.Env.PyDict_SetItem(m, Jb, Jc, fN)
	a = m.M
	if Jd < fO {
		c = fO
		d = py
		e = fO
		f = h
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < pA {
		goto x
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = pB
	if pB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	goto x
e5:
	pC = 0
	pD = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[82])))
	Jf = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[33])))
	Jg = m.Env.PyDict_SetItem(m, fQ, Je, Jf)
	a = m.M
	if !(pC <= Jg) {
		c = 0
		d = al
		e = pC
		f = h
		goto a
	}
	pE = m.G1
	pF = 0
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ji = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[70])))
	Jj = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[33])))
	Jk = m.Env.PyDict_SetItem(m, Jh, Ji, Jj)
	a = m.M
	if !(pF <= Jk) {
		c = 0
		d = al
		e = pF
		f = h
		goto a
	}
	pG = m.G1
	pH = 0
	Jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jm = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[71])))
	Jn = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[33])))
	Jo = m.Env.PyDict_SetItem(m, Jl, Jm, Jn)
	a = m.M
	if !(pH <= Jo) {
		c = 0
		d = al
		e = pH
		f = h
		goto a
	}
	pI = m.G1
	fR = 0
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jq = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[72])))
	Jr = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[33])))
	Js = m.Env.PyDict_SetItem(m, Jp, Jq, Jr)
	a = m.M
	if !(fR <= Js) {
		c = 0
		d = al
		e = fR
		f = h
		goto a
	}
	bs = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[81])))
	Ju = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[74])))
	Jv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	Jw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	fS = Fn1713(m, bs+696720, Jt, Ju, Jv, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	if fS == 0 {
		c = 0
		d = al
		e = fR
		f = h
		goto a
	}
	Jx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	Jy = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fT = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(pJ)+64)) = fT
	pK = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < pK {
		pL = pJ
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = pK + 1
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pL = Jz
e6:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(pL)+76)) = fU
	pM = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < pM {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = pM + 1
	fV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pN = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < pN {
		goto O
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = pO
	if pO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
O:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	pP = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[1])))
	JB = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[81])))
	JC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	JD = m.Env.PyDict_SetItem(m, JA, JB, JC)
	a = m.M
	if JD < dh {
		c = dh
		d = al
		e = dh
		f = h
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pQ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < pQ {
		goto bh
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = pR
	if pR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto x
e4:
	JG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = JG
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = JI
	JJ = Fn1714(m, fX, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JJ
	JK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1694(m, JK)
	a = m.M
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pT
	fY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pU = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < pU {
		goto bi
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = pV
	if pV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	pW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if pW == 0 {
		cK = pT
		CE = 105
		cL = 0
		CF = 1
		goto dX
	}
	pX = 0
	pY = 1
	pZ = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	JM = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[85])))
	JN = m.Env.PyDict_SetItem(m, JL, JM, pW)
	a = m.M
	if !(pX <= JN) {
		c = pX
		d = 105
		e = 0
		f = pY
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < p0 {
		goto bj
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = p1
	if p1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bj:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f0
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[50])))
	p2 = Fn1711(m, JP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p2
	if p2 == f0 {
		Cm = f0
		Cn = pY
		goto bk
	}
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[33])))
	f1 = Fn1711(m, JR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f1
	if f1 != 0 {
		goto e7
	}
	k = 107
	l = 0
	goto d
bk:
	c = Cm
	d = 107
	e = 0
	f = Cn
	goto a
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f1
	JS = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = JS
	p3 = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p3
	if p3 == 0 {
		t = 107
		u = 1
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p4 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < p4 {
		goto bl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = p5
	if p5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bl:
	p6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p6
	JT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	JU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = Fn1715(m, JT, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p7
	if p7 == 0 {
		k = 107
		l = p6
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p8 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < p8 {
		goto bm
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = p9
	if p9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bm:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qa
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qb = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < qb {
		goto bn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = qc
	if qc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bn:
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qd
	qe = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	JW = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[86])))
	JX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JY = m.Env.PyDict_SetItem(m, JV, JW, JX)
	a = m.M
	if !(qd <= JY) {
		Cm = qa
		Cn = 1
		goto bk
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < qf {
		goto bo
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = qg
	if qg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bo:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qh
	JZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[50])))
	qi = Fn1711(m, J0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qi
	if qi == 0 {
		k = 108
		l = qh
		goto d
	}
	di = 0
	qj = m.Env.PyList_New(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qj
	am = 1
	bt = 108
	if qj == 0 {
		c = 0
		d = bt
		e = di
		f = am
		goto a
	}
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[33])))
	f6 = Fn1711(m, J2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f6
	if f6 == 0 {
		c = 0
		d = bt
		e = di
		f = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J3
	aE = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aE == 0 {
		c = 0
		d = bt
		e = di
		f = am
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qk = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < qk {
		goto bp
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = ql
	if ql != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qm = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < qm {
		goto bq
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = qn
	if qn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qo = Fn1715(m, J4, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qo
	if qo == 0 {
		c = 0
		d = bt
		e = aE
		f = am
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qp = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < qp {
		goto br
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = qq
	if qq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bs:
	qt = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[1])))
	J6 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[87])))
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J8 = m.Env.PyDict_SetItem(m, J5, J6, J7)
	a = m.M
	if J8 < 0 {
		n = bt
		o = am
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qu = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < qu {
		goto bt
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = qv
	if qv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bt:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	J9 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[50])))
	qw = Fn1711(m, Ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qw
	qx = 111
	if qw == 0 {
		c = gb
		d = qx
		e = 0
		f = am
		goto a
	}
	qy = 0
	Kb = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[85])))
	aF = Fn1711(m, Kc)
	a = m.M
	if aF == qy {
		c = gb
		d = qx
		e = qy
		f = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	Kd = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Kd
	qz = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qz
	if qz != 0 {
		goto e8
	}
	C = 0
	D = 111
	E = aF
j:
	dX = C
	dY = D
	dZ = E
	d0 = 1
	goto A
e8:
	qA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qA {
		goto bu
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qB
	if qB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bu:
	aG = 1
	qC = 111
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = Fn1715(m, Ke, Kf)
	a = m.M
	if aH == 0 {
		t = qC
		u = aG
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qD = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < qD {
		goto bv
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = qE
	if qE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < qF {
		goto bw
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = qG
	if qG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bw:
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qH
	qI = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[1])))
	Kh = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[88])))
	Ki = m.Env.PyDict_SetItem(m, Kg, Kh, aH)
	a = m.M
	if !(qH <= Ki) {
		c = 0
		d = qC
		e = aH
		f = aG
		goto a
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qJ {
		goto bx
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qK
	if qK != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bx:
	ge = 116
	qL = 0
	I = m.Env.PySet_New(m, qL)
	a = m.M
	if I == 0 {
		c = 0
		d = ge
		e = qL
		f = aG
		goto a
	}
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[89])))
	Kl = m.Env.PySet_Add(m, I, Kk)
	a = m.M
	if Kl < 0 {
		goto by
	}
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[90])))
	Ko = m.Env.PySet_Add(m, I, Kn)
	a = m.M
	if Ko < 0 {
		goto by
	}
	qM = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	Kq = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[91])))
	Kr = m.Env.PyDict_SetItem(m, Kp, Kq, I)
	a = m.M
	if 0 <= Kr {
		goto e9
	}
	c = 0
	d = ge
	e = I
	f = aG
	goto a
by:
	c = 0
	d = ge
	e = I
	f = aG
	goto a
e9:
	qN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qN {
		goto bz
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qO
	if qO != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bz:
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[53])))
	an = Fn1711(m, Kt)
	a = m.M
	if an == 0 {
		t = 119
		u = aG
		goto h
	}
	qP = 0
	gf = m.Env.PySet_New(m, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	if gf == 0 {
		C = qP
		D = 119
		E = an
		goto j
	}
	qQ = 1
	qR = 119
	Ku = m.Env.PySet_Add(m, gf, an)
	a = m.M
	if !(0 <= Ku) {
		c = 0
		d = qR
		e = an
		f = qQ
		goto a
	}
	qS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qS {
		goto bA
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qT
	if qT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bA:
	gg = 0
	qU = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[1])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[92])))
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ky = m.Env.PyDict_SetItem(m, Kv, Kw, Kx)
	a = m.M
	if Ky < gg {
		c = gg
		d = qR
		e = gg
		f = qQ
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qV = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qV {
		goto bB
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = qW
	if qW != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bB:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qX
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[26])))
	gi = Fn1711(m, KA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gi
	if gi == 0 {
		k = 120
		l = qX
		goto d
	}
	bu = 1
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[53])))
	qY = m.Env.PyObject_HasAttrWithError(m, gi, KC)
	a = m.M
	if qY == -1 {
		t = 120
		u = bu
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qZ = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qZ {
		goto bC
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = q0
	if q0 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bC:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	if qY == dj {
		goto bD
	}
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[92])))
	bv = Fn1711(m, KE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	dk = 121
	if bv != 0 {
		goto fa
	}
	c = 0
	d = dk
	e = dj
	f = bu
	goto a
bD:
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[25])))
	bx = Fn1711(m, KS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	if bx != 0 {
		goto fb
	}
	k = 124
	l = 0
	goto d
fa:
	KF = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[93])))
	KG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(KG)+72))
	if q2 == 0 {
		goto fc
	}
	KH = m.T0[q2].(func(*base.Module, int32, int32) int32)(m, bv, q1)
	a = m.M
	gk = KH
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	if gk != 0 {
		goto fe
	}
	c = 0
	d = dk
	e = dj
	f = bu
	goto a
fc:
	KI = m.Env.PyObject_GetAttr(m, bv, q1)
	a = m.M
	gk = KI
	goto fd
fe:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q3 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < q3 {
		goto bE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = q4
	if q4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bE:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[26])))
	bw = Fn1711(m, KK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	if bw == 0 {
		c = gm
		d = dk
		e = 0
		f = bu
		goto a
	}
	KL = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[53])))
	KM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(KM)+72))
	if q6 == 0 {
		goto ff
	}
	KN = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, bw, q5)
	a = m.M
	aI = KN
fg:
	q7 = 0
	if aI == q7 {
		c = gm
		d = dk
		e = q7
		f = bu
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q8 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < q8 {
		goto bF
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = q9
	if q9 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bF:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	KP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KQ = Fn1714(m, KP, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KQ
	rb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < rb {
		goto bG
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = rc
	if rc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bG:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < rd {
		goto bH
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = re
	if re != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
bH:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rf
	dl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dl != 0 {
		goto fh
	}
	k = 121
	l = rf
	goto d
ff:
	KO = m.Env.PyObject_GetAttr(m, bw, q5)
	a = m.M
	aI = KO
	goto fg
fh:
	rg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < rg {
		goto bI
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rh
	if rh != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto bD
fb:
	KT = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[67])))
	KU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(KU)+72))
	if rj == 0 {
		goto fi
	}
	KV = m.T0[rj].(func(*base.Module, int32, int32) int32)(m, bx, ri)
	a = m.M
	gq = KV
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gq
	dm = 1
	rk = 124
	if gq != 0 {
		goto fk
	}
	ab = 0
	ac = rk
	goto n
fi:
	KW = m.Env.PyObject_GetAttr(m, bx, ri)
	a = m.M
	gq = KW
	goto fj
fk:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rl = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < rl {
		goto bJ
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = rm
	if rm != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
bJ:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gs
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KZ = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[94])))
	K0 = m.Env.PyObject_RichCompare(m, KY, KZ, gs)
	a = m.M
	rn = Fn1712(m, K0)
	a = m.M
	if rn < gs {
		n = rk
		o = dm
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < ro {
		goto bK
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rp
	if rp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bK:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if rn == by {
		goto fl
	}
	gu = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	gv = 126
	if gu != 0 {
		goto fm
	}
	c = 0
	d = gv
	e = by
	f = dm
	goto a
r:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[25])))
	bC = Fn1711(m, LH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	if bC == gM {
		Cl = gM
		goto bL
	}
	LI = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[67])))
	LJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(LJ)+72))
	if rU == 0 {
		goto fn
	}
	LK = m.T0[rU].(func(*base.Module, int32, int32) int32)(m, bC, rT)
	a = m.M
	gN = LK
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	if gN != 0 {
		goto fp
	}
	k = 147
	l = 0
	goto d
bM:
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
	bB = rS
	goto r
fl:
	rA = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Li
	dn = 1
	Lj = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[26])))
	do = Fn1704(m, Lj, b+80, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	gB = 133
	if do != 0 {
		goto fq
	}
	c = 0
	d = gB
	e = by
	f = dn
	goto a
fm:
	rq = 0
	rr = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[96])))
	K2 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[97])))
	K3 = m.Env.PyDict_SetItem(m, gu, K1, K2)
	a = m.M
	if !(rq <= K3) {
		c = 0
		d = gv
		e = rq
		f = dm
		goto a
	}
	rs = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K5 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[72])))
	K6 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[98])))
	K7 = m.Env.PyDict_SetItem(m, K4, K5, K6)
	a = m.M
	if K7 < 0 {
		n = gv
		o = dm
		goto e
	}
	bz = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	K9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[74])))
	La = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	Lb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99])))
	gw = Fn1713(m, bz+696736, K8, K9, La, Lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gw
	if gw == 0 {
		k = 126
		l = 0
		goto d
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gw)
	a = m.M
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Ld)+76)) = gx
	rt = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < rt {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = rt + 1
	gy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ru = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ru {
		goto P
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = rv
	if rv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
P:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gz
	rw = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[1])))
	Lf = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[95])))
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Lh = m.Env.PyDict_SetItem(m, Le, Lf, Lg)
	a = m.M
	if !(gz <= Lh) {
		c = gz
		d = 126
		e = 0
		f = 1
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if !(rx <= 1073741823) {
		bB = b + 72
		goto r
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = ry
	rz = b + 72
	if ry == 0 {
		rR = gA
		rS = rz
		goto bM
	}
	bB = rz
	goto r
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[95])))
	gC = Fn1705(m, do, Ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	if gC == 0 {
		c = 0
		d = gB
		e = by
		f = dn
		goto a
	}
	gD = 0
	rB = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[1])))
	Ln = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[100])))
	Lo = m.Env.PyDict_SetItem(m, Lm, Ln, gC)
	a = m.M
	if Lo < gD {
		c = gD
		d = gB
		e = gD
		f = dn
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rC = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < rC {
		goto bN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = rD
	if rD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
bN:
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rE
	gF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rF = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < rF {
		goto bO
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = rG
	if rG != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	if gG == 0 {
		k = 135
		l = rE
		goto d
	}
	rH = 0
	dp = 1
	dq = 135
	rI = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[101])))
	Lq = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[97])))
	Lr = m.Env.PyDict_SetItem(m, gG, Lp, Lq)
	a = m.M
	if !(rH <= Lr) {
		c = 0
		d = dq
		e = rH
		f = dp
		goto a
	}
	rJ = m.G1
	gH = 0
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Lt = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[72])))
	Lu = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[98])))
	Lv = m.Env.PyDict_SetItem(m, Ls, Lt, Lu)
	a = m.M
	if !(gH <= Lv) {
		c = 0
		d = dq
		e = gH
		f = dp
		goto a
	}
	bA = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	Lx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[74])))
	Ly = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	Lz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[102])))
	gI = Fn1713(m, bA+696752, Lw, Lx, Ly, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gI
	if gI == 0 {
		c = 0
		d = dq
		e = gH
		f = dp
		goto a
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(LB)+76)) = gJ
	rK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < rK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = rK + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < rL {
		goto Q
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = rM
	if rM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
Q:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	rN = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[1])))
	LD = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[95])))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LF = m.Env.PyDict_SetItem(m, LC, LD, LE)
	a = m.M
	if LF < dr {
		c = dr
		d = dq
		e = dr
		f = dp
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(gL)))
	if !(rO <= 1073741823) {
		bB = b + 56
		goto r
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = rP
	rQ = b + 56
	if rP != 0 {
		bB = rQ
		goto r
	}
	rR = gL
	rS = rQ
	goto bM
bL:
	ab = Cl
	ac = 147
	goto n
fn:
	LL = m.Env.PyObject_GetAttr(m, bC, rT)
	a = m.M
	gN = LL
	goto fo
fp:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rV = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < rV {
		goto bP
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = rW
	if rW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bP:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	LM = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LO = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[94])))
	LP = m.Env.PyObject_RichCompare(m, LN, LO, ds)
	a = m.M
	rX = Fn1712(m, LP)
	a = m.M
	if rX < ds {
		Cl = ds
		goto bL
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rY = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < rY {
		goto bQ
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = rZ
	if rZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
bQ:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	if rX == bD {
		goto fr
	}
	r0 = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = LQ
	dt = 1
	LR = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[26])))
	du = Fn1704(m, LR, b+80, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	gQ = 148
	if du != 0 {
		goto fs
	}
	c = bD
	d = gQ
	e = 0
	f = dt
	goto a
bR:
	c = Cj
	d = 166
	e = 0
	f = Ck
	goto a
s:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sJ
	MY = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[25])))
	bH = Fn1711(m, MZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	if bH != 0 {
		goto ft
	}
	ab = sJ
	ac = 205
	goto n
bS:
	m.Env.X_Py_Dealloc(m, sI)
	a = m.M
	goto s
fr:
	sg = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mj
	sh = 1
	Mk = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[26])))
	dy = Fn1704(m, Mk, b+80, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	if dy == 0 {
		Cj = bD
		Ck = sh
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dy
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[104])))
	g1 = Fn1705(m, dy, Mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g1
	if g1 != 0 {
		goto fu
	}
	k = 166
	l = 0
	goto d
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	LS = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[103])))
	gR = Fn1705(m, du, r1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gR
	if gR == 0 {
		c = bD
		d = gQ
		e = 0
		f = dt
		goto a
	}
	gS = 0
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[1])))
	LV = m.Env.PyDict_SetItem(m, LU, r1, gR)
	a = m.M
	if LV < gS {
		c = gS
		d = gQ
		e = gS
		f = dt
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < r2 {
		goto bT
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = r3
	if r3 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bT:
	r4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r4
	gU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r5 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < r5 {
		goto bU
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = r6
	if r6 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	if gV == 0 {
		k = 150
		l = r4
		goto d
	}
	r7 = 0
	dv = 1
	dw = 150
	r8 = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[96])))
	LX = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[97])))
	LY = m.Env.PyDict_SetItem(m, gV, LW, LX)
	a = m.M
	if !(r7 <= LY) {
		c = 0
		d = dw
		e = r7
		f = dv
		goto a
	}
	r9 = m.G1
	gW = 0
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L0 = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[72])))
	L3 = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[105])))
	L4 = m.Env.PyDict_SetItem(m, LZ, L0, L3)
	a = m.M
	if !(gW <= L4) {
		c = 0
		d = dw
		e = gW
		f = dv
		goto a
	}
	bE = m.G1
	L6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[104])))
	Ma = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[74])))
	Mb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Mc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[106])))
	gX = Fn1713(m, bE+696768, L6, Ma, Mb, Mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gX
	if gX == 0 {
		c = 0
		d = dw
		e = gW
		f = dv
		goto a
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	Me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Me)+76)) = gY
	sa = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < sa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = sa + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sb = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < sb {
		goto R
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = sc
	if sc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
R:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	sd = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[1])))
	Mg = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[104])))
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mi = m.Env.PyDict_SetItem(m, Mf, Mg, Mh)
	a = m.M
	if Mi < dx {
		c = dx
		d = dw
		e = dx
		f = dv
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < se {
		goto s
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = sf
	if sf == 0 {
		sI = g0
		goto bS
	}
	goto s
fu:
	si = 0
	dz = 1
	sj = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[1])))
	Mo = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[107])))
	Mp = m.Env.PyDict_SetItem(m, Mn, Mo, g1)
	a = m.M
	if Mp < si {
		Cj = si
		Ck = dz
		goto bR
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sk = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < sk {
		goto bV
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = sl
	if sl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bV:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sm
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sn = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < sn {
		goto bW
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = so
	if so != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g4
	g5 = 168
	if g4 == 0 {
		c = 0
		d = g5
		e = sm
		f = dz
		goto a
	}
	sp = 0
	sq = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[101])))
	Mr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[97])))
	Ms = m.Env.PyDict_SetItem(m, g4, Mq, Mr)
	a = m.M
	if !(sp <= Ms) {
		c = 0
		d = g5
		e = sp
		f = dz
		goto a
	}
	sr = m.G1
	g6 = 0
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mu = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[72])))
	Mv = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[105])))
	Mw = m.Env.PyDict_SetItem(m, Mt, Mu, Mv)
	a = m.M
	if Mw < g6 {
		c = g6
		d = g5
		e = g6
		f = dz
		goto a
	}
	bF = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	My = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[74])))
	Mz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	MA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[109])))
	g7 = Fn1713(m, bF+696784, Mx, My, Mz, MA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g7
	if g7 == 0 {
		k = 168
		l = 0
		goto d
	}
	MB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	MC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(MC)+76)) = g8
	ss = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < ss {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = ss + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	st = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < st {
		goto S
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = su
	if su != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
S:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ha
	sv = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[1])))
	ME = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[108])))
	MF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MG = m.Env.PyDict_SetItem(m, MD, ME, MF)
	a = m.M
	if !(ha <= MG) {
		c = ha
		d = 168
		e = 0
		f = 1
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sw = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < sw {
		goto bX
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = sx
	if sx != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
bX:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sy
	hc = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hc
	if hc == 0 {
		k = 188
		l = sy
		goto d
	}
	sz = 0
	dA = 1
	dB = 188
	sA = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[101])))
	MI = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[97])))
	MJ = m.Env.PyDict_SetItem(m, hc, MH, MI)
	a = m.M
	if !(sz <= MJ) {
		c = 0
		d = dB
		e = sz
		f = dA
		goto a
	}
	sB = m.G1
	hd = 0
	MK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ML = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[72])))
	MM = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[105])))
	MN = m.Env.PyDict_SetItem(m, MK, ML, MM)
	a = m.M
	if !(hd <= MN) {
		c = 0
		d = dB
		e = hd
		f = dA
		goto a
	}
	bG = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[104])))
	MP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[74])))
	MQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	MR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[110])))
	he = Fn1713(m, bG+696800, MO, MP, MQ, MR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	if he == 0 {
		c = 0
		d = dB
		e = hd
		f = dA
		goto a
	}
	MS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, he)
	a = m.M
	MT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(MT)+76)) = hf
	sC = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < sC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = sC + 1
	hg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sD = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < sD {
		goto T
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = sE
	if sE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
T:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	sF = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	MV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[104])))
	MW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MX = m.Env.PyDict_SetItem(m, MU, MV, MW)
	a = m.M
	if MX < dC {
		c = dC
		d = dB
		e = dC
		f = dA
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sG = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < sG {
		goto s
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = sH
	if sH != 0 {
		goto s
	}
	sI = hh
	goto bS
ft:
	M0 = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[67])))
	M1 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(M1)+72))
	if sL == 0 {
		goto fv
	}
	M2 = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, bH, sK)
	a = m.M
	hi = M2
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hi
	if hi != 0 {
		goto fx
	}
	k = 205
	l = 0
	goto d
fv:
	M3 = m.Env.PyObject_GetAttr(m, bH, sK)
	a = m.M
	hi = M3
	goto fw
fx:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sM = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < sM {
		goto bY
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = sN
	if sN != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bY:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	M4 = m.G1
	dE = 1
	M5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	M6 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[68])))
	M7 = m.Env.PyObject_RichCompare(m, M5, M6, dD)
	a = m.M
	sO = Fn1712(m, M7)
	a = m.M
	if !(dD <= sO) {
		c = dD
		d = 205
		e = 0
		f = dE
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sP = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < sP {
		goto bZ
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = sQ
	if sQ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bZ:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hl
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if sO == hl {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ != 0 {
		goto fz
	}
	k = 207
	l = hl
	goto d
t:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = td
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[25])))
	bL = Fn1711(m, NH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if bL != 0 {
		goto fA
	}
	k = 259
	l = td
	goto d
b0:
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
	bK = tb
	goto t
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	hr = 218
	if aJ == 0 {
		t = hr
		u = dE
		goto h
	}
	s1 = 0
	s2 = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[101])))
	Nq = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[97])))
	Nr = m.Env.PyDict_SetItem(m, aJ, Np, Nq)
	a = m.M
	if s1 <= Nr {
		goto fB
	}
	c = 0
	d = hr
	e = s1
	f = dE
	goto a
fz:
	sR = 0
	dF = 1
	dG = 207
	sS = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[101])))
	M9 = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[97])))
	Na = m.Env.PyDict_SetItem(m, aJ, M8, M9)
	a = m.M
	if !(sR <= Na) {
		c = 0
		d = dG
		e = sR
		f = dF
		goto a
	}
	sT = m.G1
	hm = 0
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nc = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[72])))
	Nd = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[97])))
	Ne = m.Env.PyDict_SetItem(m, Nb, Nc, Nd)
	a = m.M
	if !(hm <= Ne) {
		c = 0
		d = dG
		e = hm
		f = dF
		goto a
	}
	bI = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[111])))
	Ng = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[74])))
	Nh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	Ni = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[112])))
	hn = Fn1713(m, bI+696816, Nf, Ng, Nh, Ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hn
	if hn == 0 {
		c = 0
		d = dG
		e = hm
		f = dF
		goto a
	}
	Nj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Nk)+76)) = ho
	sU = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < sU {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = sU + 1
	hp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sV = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < sV {
		goto U
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = sW
	if sW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
U:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	sX = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[1])))
	Nm = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[111])))
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	No = m.Env.PyDict_SetItem(m, Nl, Nm, Nn)
	a = m.M
	if No < dH {
		c = dH
		d = dG
		e = dH
		f = dF
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sY = *(*int32)(unsafe.Add(a, uint32(hq)))
	if !(sY <= 1073741823) {
		bK = b + 56
		goto t
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = sZ
	s0 = b + 56
	if sZ == 0 {
		tb = s0
		tc = hq
		goto b0
	}
	bK = s0
	goto t
fB:
	s3 = m.G1
	hs = 0
	Ns = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nt = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[72])))
	Nu = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[97])))
	Nv = m.Env.PyDict_SetItem(m, Ns, Nt, Nu)
	a = m.M
	if Nv < hs {
		c = hs
		d = hr
		e = hs
		f = dE
		goto a
	}
	bJ = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	Nx = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[74])))
	Ny = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	Nz = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[113])))
	ht = Fn1713(m, bJ+696832, Nw, Nx, Ny, Nz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ht
	if ht == 0 {
		k = 218
		l = 0
		goto d
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(NB)+76)) = hu
	s4 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < s4 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = s4 + 1
	hv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < s5 {
		goto V
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = s6
	if s6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
V:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hw
	s7 = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	ND = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[111])))
	NE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NF = m.Env.PyDict_SetItem(m, NC, ND, NE)
	a = m.M
	if !(hw <= NF) {
		c = hw
		d = 218
		e = 0
		f = 1
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s8 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if !(s8 <= 1073741823) {
		bK = b + 72
		goto t
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = s9
	ta = b + 72
	if s9 != 0 {
		bK = ta
		goto t
	}
	tb = ta
	tc = hx
	goto b0
fA:
	NI = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[67])))
	NJ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(NJ)+72))
	if tf == 0 {
		goto fC
	}
	NK = m.T0[tf].(func(*base.Module, int32, int32) int32)(m, bL, te)
	a = m.M
	hy = NK
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	z = 1
	tg = 259
	if hy == 0 {
		t = tg
		u = z
		goto h
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	th = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < th {
		goto b1
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ti
	if ti != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
b1:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hA
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NO = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[114])))
	NP = m.Env.PyObject_RichCompare(m, NN, NO, hA)
	a = m.M
	tj = Fn1712(m, NP)
	a = m.M
	if tj < hA {
		n = tg
		o = z
		goto e
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tk = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < tk {
		goto b2
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = tl
	if tl != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
b2:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if tj == hC {
		goto fE
	}
	hD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	hE = 261
	if hD != 0 {
		goto fF
	}
	c = 0
	d = hE
	e = hC
	f = z
	goto a
fC:
	NL = m.Env.PyObject_GetAttr(m, bL, te)
	a = m.M
	hy = NL
	goto fD
b3:
	k = 273
	l = Ci
	goto d
b4:
	t = 273
	u = 1
	goto h
b5:
	C = R
	D = 273
	E = Ch
	goto j
u:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = un
	O1 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[46])))
	uo = Fn1711(m, O2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uo
	if uo != 0 {
		goto fG
	}
	k = 276
	l = un
	goto d
b6:
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
	bR = ul
	goto u
fE:
	hP = 0
	Od = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[62])))
	dJ = Fn1704(m, Oe, hP, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	tE = 267
	if dJ != 0 {
		goto fH
	}
	c = 0
	d = tE
	e = hP
	f = z
	goto a
fF:
	tm = 0
	tn = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[101])))
	NR = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[98])))
	NS = m.Env.PyDict_SetItem(m, hD, NQ, NR)
	a = m.M
	if !(tm <= NS) {
		c = 0
		d = hE
		e = tm
		f = z
		goto a
	}
	to = m.G1
	hF = 0
	NT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NU = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[72])))
	NV = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[115])))
	NW = m.Env.PyDict_SetItem(m, NT, NU, NV)
	a = m.M
	if NW < hF {
		c = hF
		d = hE
		e = hF
		f = z
		goto a
	}
	bM = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	NY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
	NZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	N0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[117])))
	hG = Fn1713(m, bM+696848, NX, NY, NZ, N0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hG
	if hG == 0 {
		k = 261
		l = 0
		goto d
	}
	N1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(N2)+76)) = hH
	tp = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < tp {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = tp + 1
	hI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tq = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < tq {
		goto W
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = tr
	if tr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
W:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hJ
	ts = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[1])))
	N4 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[116])))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N6 = m.Env.PyDict_SetItem(m, N3, N4, N5)
	a = m.M
	if !(hJ <= N6) {
		c = hJ
		d = 261
		e = 0
		f = 1
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tt = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < tt {
		goto b7
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = tu
	if tu != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
b7:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tv
	N7 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[60])))
	hL = Fn1711(m, N8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	if hL == 0 {
		k = 264
		l = tv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hL
	hM = 1
	tw = m.Env.PyTuple_FromArray(m, b+80, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tw
	tx = 264
	if tw == 0 {
		t = tx
		u = hM
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ty = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < ty {
		goto b8
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = tz
	if tz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
b8:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	tA = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	Oa = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[118])))
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Oc = m.Env.PyDict_SetItem(m, N9, Oa, Ob)
	a = m.M
	if Oc < dI {
		c = dI
		d = tx
		e = dI
		f = hM
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tB = *(*int32)(unsafe.Add(a, uint32(hO)))
	if !(tB <= 1073741823) {
		bR = b + 56
		goto u
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = tC
	tD = b + 56
	if tC == 0 {
		ul = tD
		um = hO
		goto b6
	}
	bR = tD
	goto u
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dJ
	tF = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	Og = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[62])))
	Oh = m.Env.PyDict_SetItem(m, Of, Og, dJ)
	a = m.M
	if Oh < 0 {
		n = tE
		o = z
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < tG {
		goto b9
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = tH
	if tH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
b9:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK
	Oi = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[26])))
	dL = Fn1704(m, Oj, dK, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	tI = 268
	if dL == 0 {
		c = 0
		d = tI
		e = dK
		f = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	tJ = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[1])))
	Ol = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[26])))
	Om = m.Env.PyDict_SetItem(m, Ok, Ol, dL)
	a = m.M
	if Om < 0 {
		n = tI
		o = z
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tK = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < tK {
		goto ca
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = tL
	if tL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
ca:
	tM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tM
	hS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hS
	hT = 270
	if hS == 0 {
		c = 0
		d = hT
		e = tM
		f = z
		goto a
	}
	tN = 0
	tO = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[101])))
	Oo = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[98])))
	Op = m.Env.PyDict_SetItem(m, hS, On, Oo)
	a = m.M
	if !(tN <= Op) {
		c = 0
		d = hT
		e = tN
		f = z
		goto a
	}
	tP = m.G1
	hU = 0
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Or = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[72])))
	Os = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[115])))
	Ot = m.Env.PyDict_SetItem(m, Oq, Or, Os)
	a = m.M
	if Ot < hU {
		c = hU
		d = hT
		e = hU
		f = z
		goto a
	}
	bN = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[116])))
	Ov = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[74])))
	Ow = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	Ox = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[119])))
	hV = Fn1713(m, bN+696864, Ou, Ov, Ow, Ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hV
	if hV == 0 {
		k = 270
		l = 0
		goto d
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	Oz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Oz)+76)) = hW
	tQ = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < tQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = tQ + 1
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tR = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < tR {
		goto X
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = tS
	if tS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	tT = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[1])))
	OB = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[116])))
	OC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OD = m.Env.PyDict_SetItem(m, OA, OB, OC)
	a = m.M
	if !(hY <= OD) {
		c = hY
		d = 270
		e = 0
		f = 1
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tU = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < tU {
		goto cb
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = tV
	if tV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
cb:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h0
	OE = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[26])))
	bO = Fn1711(m, OF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	if bO == h0 {
		Ci = h0
		goto b3
	}
	OG = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[103])))
	OH = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(OH)+72))
	if tX == 0 {
		goto fI
	}
	OI = m.T0[tX].(func(*base.Module, int32, int32) int32)(m, bO, tW)
	a = m.M
	h1 = OI
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		goto b4
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tY = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < tY {
		goto cc
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = tZ
	if tZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cc:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h3
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[62])))
	bP = Fn1711(m, OL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if bP == h3 {
		Ci = h3
		goto b3
	}
	OM = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[59])))
	ON = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	t1 = *(*int32)(unsafe.Add(a, uint32(ON)+72))
	if t1 == 0 {
		goto fK
	}
	OO = m.T0[t1].(func(*base.Module, int32, int32) int32)(m, bP, t0)
	a = m.M
	R = OO
fL:
	if R == 0 {
		goto b4
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t2 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < t2 {
		goto cd
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = t3
	if t3 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
cd:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h5
	OQ = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[62])))
	bQ = Fn1711(m, OR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	if bQ == h5 {
		Ch = h5
		goto b5
	}
	OS = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[61])))
	OT = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(OT)+72))
	if t5 == 0 {
		goto fM
	}
	OU = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, bQ, t4)
	a = m.M
	ao = OU
fN:
	if ao != 0 {
		goto fO
	}
	c = R
	d = 273
	e = 0
	f = 1
	goto a
fI:
	OJ = m.Env.PyObject_GetAttr(m, bO, tW)
	a = m.M
	h1 = OJ
	goto fJ
fK:
	OP = m.Env.PyObject_GetAttr(m, bP, t0)
	a = m.M
	R = OP
	goto fL
fM:
	OV = m.Env.PyObject_GetAttr(m, bQ, t4)
	a = m.M
	ao = OV
	goto fN
fO:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t6 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < t6 {
		goto ce
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = t7
	if t7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
ce:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	OW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = OW
	t9 = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t9
	if t9 == t8 {
		Ch = ao
		goto b5
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ua = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < ua {
		goto cf
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = ub
	if ub != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uc {
		goto cg
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ud
	if ud != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cg:
	ue = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ue {
		goto ch
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = uf
	if uf != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ch:
	ug = 0
	uh = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	OY = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[118])))
	OZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O0 = m.Env.PyDict_SetItem(m, OX, OY, OZ)
	a = m.M
	if !(ug <= O0) {
		c = ug
		d = 273
		e = 0
		f = 1
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ui = *(*int32)(unsafe.Add(a, uint32(h8)))
	if !(ui <= 1073741823) {
		bR = b + 72
		goto u
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = uj
	uk = b + 72
	if uj != 0 {
		bR = uk
		goto u
	}
	ul = uk
	um = h8
	goto b6
fG:
	dM = 276
	h9 = 0
	O3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[29])))
	aK = Fn1711(m, O4)
	a = m.M
	if aK == h9 {
		dU = dM
		dV = h9
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	O5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O5
	aL = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aL != 0 {
		goto fP
	}
	c = 0
	d = dM
	e = aK
	f = 1
	goto a
y:
	c = 0
	d = dU
	e = dV
	f = 1
	goto a
fP:
	up = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < up {
		goto ci
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = uq
	if uq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ci:
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = Fn1715(m, O6, aL)
	a = m.M
	if aM == 0 {
		c = aL
		d = dM
		e = h9
		f = 1
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ur = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < ur {
		goto cj
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = us
	if us != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ut = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ut {
		goto ck
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = uu
	if uu != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ck:
	uv = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	O8 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[120])))
	O9 = m.Env.PyDict_SetItem(m, O7, O8, aM)
	a = m.M
	if !(0 <= O9) {
		c = 0
		d = dM
		e = aM
		f = 1
		goto a
	}
	uw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < uw {
		goto cl
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ux
	if ux != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cl:
	uy = 279
	ib = 0
	Pa = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[31])))
	F = Fn1711(m, Pb)
	a = m.M
	if F == ib {
		dU = uy
		dV = ib
		goto y
	}
	Pc = m.G23
	if F == Pc {
		goto cm
	}
	Pd = m.G24
	if F == Pd {
		goto cm
	}
	Pe = m.G5
	if F != Pe {
		goto fQ
	}
cm:
	Pf = m.G23
	uA = base.B2i32(F == Pf)
fR:
	uB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < uB {
		goto cn
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = uC
	if uC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cn:
	if uA == 0 {
		goto v
	}
	uD = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pg
	aN = 1
	Ph = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[122])))
	S = Fn1704(m, Ph, b+80, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	ic = 280
	if S != 0 {
		goto fS
	}
	c = 0
	d = ic
	e = ib
	f = aN
	goto a
fQ:
	uz = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= uz {
		uA = uz
		goto fR
	}
	c = 0
	d = uy
	e = F
	f = 1
	goto a
Y:
	c = 0
	d = lJ
	e = lK
	f = lL
	goto a
Z:
	C = lI
	D = 282
	E = T
	goto j
co:
	c = Cg
	d = 282
	e = T
	f = 1
	goto a
cp:
	C = B
	D = 292
	E = Cf
	goto j
cq:
	c = Cd
	d = 296
	e = 0
	f = Ce
	goto a
v:
	jb = 0
	jc = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	RG = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[123])))
	RH = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[124])))
	RI = m.Env.PyDict_SetItem(m, RF, RG, RH)
	a = m.M
	if jb <= RI {
		goto fT
	}
	ab = jb
	ac = 301
	goto n
fS:
	Pi = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[121])))
	aO = Fn1705(m, S, uE)
	a = m.M
	if aO == 0 {
		c = 0
		d = ic
		e = S
		f = aN
		goto a
	}
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[1])))
	Pl = m.Env.PyDict_SetItem(m, Pk, uE, aO)
	a = m.M
	if !(0 <= Pl) {
		c = aO
		d = ic
		e = S
		f = aN
		goto a
	}
	uF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < uF {
		goto cr
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = uG
	if uG != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cr:
	uH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < uH {
		goto cs
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = uI
	if uI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cs:
	uJ = 282
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[125])))
	T = Fn1711(m, Pn)
	a = m.M
	if T == 0 {
		c = 0
		d = uJ
		e = 0
		f = aN
		goto a
	}
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[43])))
	U = Fn1711(m, Pp)
	a = m.M
	if U == 0 {
		lJ = uJ
		lK = T
		lL = aN
		goto Y
	}
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[33])))
	id = Fn1711(m, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	if id == 0 {
		lI = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = id
	Ps = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ps
	uK = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uK
	if uK == 0 {
		Cg = U
		goto co
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uL = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < uL {
		goto ct
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = uM
	if uM != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
ct:
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uN
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uO = Fn1715(m, U, Pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uO
	if uO == uN {
		lI = U
		goto Z
	}
	uP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < uP {
		goto cu
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = uQ
	if uQ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cu:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uR = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < uR {
		goto cv
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = uS
	if uS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
cv:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	uT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uT
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pu
	uU = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	if uU == ih {
		Cg = ih
		goto co
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uV = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < uV {
		goto cw
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = uW
	if uW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
cw:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uX = Fn1715(m, T, Pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uX
	if uX == ij {
		lI = ij
		goto Z
	}
	uY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < uY {
		goto cx
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = uZ
	if uZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cx:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u0 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < u0 {
		goto cy
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = u1
	if u1 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
cy:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = il
	u2 = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	Px = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[126])))
	Py = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pz = m.Env.PyDict_SetItem(m, Pw, Px, Py)
	a = m.M
	if !(il <= Pz) {
		c = il
		d = 282
		e = 0
		f = 1
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u3 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < u3 {
		goto cz
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = u4
	if u4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cz:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u5
	PA = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[127])))
	u6 = Fn1711(m, PB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u6
	if u6 == 0 {
		k = 283
		l = u5
		goto d
	}
	PC = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[33])))
	in = Fn1711(m, PD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	aP = 1
	dN = 283
	u7 = 0
	if in == 0 {
		c = 0
		d = dN
		e = u7
		f = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = in
	PE = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = PE
	aQ = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aQ == 0 {
		c = 0
		d = dN
		e = u7
		f = aP
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u8 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < u8 {
		goto cA
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = u9
	if u9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	PF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	va = Fn1715(m, PF, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = va
	if va == 0 {
		c = 0
		d = dN
		e = aQ
		f = aP
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vb = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < vb {
		goto cB
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = vc
	if vc != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < vd {
		goto cC
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ve
	if ve != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cC:
	vf = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[1])))
	PH = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[128])))
	PI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PJ = m.Env.PyDict_SetItem(m, PG, PH, PI)
	a = m.M
	if PJ < 0 {
		n = dN
		o = aP
		goto e
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vg = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < vg {
		goto cD
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = vh
	if vh != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cD:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	PK = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[127])))
	vi = Fn1711(m, PL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vi
	vj = 284
	if vi == 0 {
		c = ir
		d = vj
		e = 0
		f = aP
		goto a
	}
	vk = 0
	PM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[33])))
	ap = Fn1711(m, PN)
	a = m.M
	if ap == vk {
		c = ir
		d = vj
		e = vk
		f = aP
		goto a
	}
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[33])))
	is = Fn1711(m, PP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = is
	if is == 0 {
		C = 0
		D = 284
		E = ap
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aR = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aR == 0 {
		lJ = 284
		lK = ap
		lL = 1
		goto Y
	}
	vl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < vl {
		goto cE
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = vm
	if vm != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cE:
	it = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vn = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < vn {
		goto cF
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = vo
	if vo != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
cF:
	vp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vp
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vq = Fn1715(m, PQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vq
	if vq == 0 {
		C = aR
		D = 284
		E = vp
		goto j
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vr = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < vr {
		goto cG
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = vs
	if vs != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cG:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vt
	vu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vu {
		goto cH
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = vv
	if vv != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cH:
	vw = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[1])))
	PS = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[129])))
	PT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PU = m.Env.PyDict_SetItem(m, PR, PS, PT)
	a = m.M
	if !(0 <= PU) {
		c = 0
		d = 284
		e = vt
		f = 1
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vx = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < vx {
		goto cI
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = vy
	if vy != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cI:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vz
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[42])))
	iw = Fn1711(m, PW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iw
	if iw == 0 {
		k = 285
		l = vz
		goto d
	}
	ix = 1
	vA = 285
	PX = m.G11
	aS = Fn1715(m, iw, PX)
	a = m.M
	if aS == 0 {
		t = vA
		u = ix
		goto h
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vB = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < vB {
		goto cJ
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = vC
	if vC != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cJ:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iz
	vD = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[1])))
	PZ = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[130])))
	P0 = m.Env.PyDict_SetItem(m, PY, PZ, aS)
	a = m.M
	if !(iz <= P0) {
		c = aS
		d = vA
		e = iz
		f = ix
		goto a
	}
	vE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vE {
		goto cK
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vF
	if vF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cK:
	P1 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[37])))
	aT = Fn1711(m, P2)
	a = m.M
	if aT == 0 {
		t = 286
		u = ix
		goto h
	}
	P3 = m.G11
	vG = Fn1715(m, aT, P3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vG
	if vG == 0 {
		C = aT
		D = 286
		E = 0
		goto j
	}
	vH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < vH {
		goto cL
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = vI
	if vI != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cL:
	vJ = 0
	vK = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[1])))
	P5 = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[131])))
	P6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P7 = m.Env.PyDict_SetItem(m, P4, P5, P6)
	a = m.M
	if !(vJ <= P7) {
		c = vJ
		d = 286
		e = 0
		f = 1
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vL = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < vL {
		goto cM
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = vM
	if vM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
cM:
	vN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vN
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[46])))
	vO = Fn1711(m, P9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vO
	if vO == 0 {
		k = 287
		l = vN
		goto d
	}
	Qa = m.G1
	Zx = *(*int64)(unsafe.Add(a, uint32(Qa)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Zx
	bS = 1
	iB = 287
	vP = 0
	aU = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aU == 0 {
		c = 0
		d = iB
		e = vP
		f = bS
		goto a
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vQ = Fn1715(m, Qb, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vQ
	if vQ == 0 {
		c = aU
		d = iB
		e = vP
		f = bS
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	vR = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < vR {
		goto cN
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = vS
	if vS != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	vT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < vT {
		goto cO
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = vU
	if vU != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cO:
	vV = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	Qd = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[133])))
	Qe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qf = m.Env.PyDict_SetItem(m, Qc, Qd, Qe)
	a = m.M
	if Qf < 0 {
		n = iB
		o = bS
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vW = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < vW {
		goto cP
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = vX
	if vX != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
cP:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iE
	Qg = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[32])))
	vY = Fn1711(m, Qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vY
	vZ = 288
	if vY == 0 {
		c = iE
		d = vZ
		e = 0
		f = bS
		goto a
	}
	v0 = 0
	Qi = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)+uint32(_consts[133])))
	aV = Fn1711(m, Qj)
	a = m.M
	if aV == v0 {
		c = iE
		d = vZ
		e = v0
		f = bS
		goto a
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v1 = Fn1715(m, Qk, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v1
	if v1 == 0 {
		dX = aV
		dY = 288
		dZ = 0
		d0 = 1
		goto A
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v2 = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < v2 {
		goto cQ
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = v3
	if v3 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
cQ:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v4
	v5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < v5 {
		goto cR
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = v6
	if v6 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cR:
	v7 = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[1])))
	Qm = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[134])))
	Qn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Qo = m.Env.PyDict_SetItem(m, Ql, Qm, Qn)
	a = m.M
	if !(0 <= Qo) {
		c = v4
		d = 288
		e = 0
		f = 1
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v8 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < v8 {
		goto cS
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = v9
	if v9 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
cS:
	wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wa
	Qp = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[127])))
	wb = Fn1711(m, Qq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wb
	if wb == 0 {
		k = 289
		l = wa
		goto d
	}
	aq = 1
	bT = 289
	iH = 0
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[133])))
	ar = Fn1711(m, Qs)
	a = m.M
	if ar == 0 {
		c = 0
		d = bT
		e = iH
		f = aq
		goto a
	}
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[33])))
	iI = Fn1711(m, Qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	if iI == 0 {
		c = ar
		d = bT
		e = iH
		f = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aW = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aW == 0 {
		c = ar
		d = bT
		e = iH
		f = aq
		goto a
	}
	wc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < wc {
		goto cT
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = wd
	if wd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cT:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	we = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < we {
		goto cU
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = wf
	if wf != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wg = Fn1715(m, Qv, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wg
	if wg == 0 {
		c = 0
		d = bT
		e = aW
		f = aq
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wh = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < wh {
		goto cV
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = wi
	if wi != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	wj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wj {
		goto cW
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wk
	if wk != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cW:
	wl = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1])))
	Qx = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[135])))
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qz = m.Env.PyDict_SetItem(m, Qw, Qx, Qy)
	a = m.M
	if Qz < 0 {
		n = bT
		o = aq
		goto e
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wm = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < wm {
		goto cX
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = wn
	if wn != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cX:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[38])))
	wo = Fn1711(m, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wo
	wp = 290
	if wo == 0 {
		c = iM
		d = wp
		e = 0
		f = aq
		goto a
	}
	wq = 0
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[133])))
	as = Fn1711(m, QD)
	a = m.M
	if as == wq {
		c = iM
		d = wp
		e = wq
		f = aq
		goto a
	}
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[33])))
	iN = Fn1711(m, QF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iN
	if iN == 0 {
		C = 0
		D = 290
		E = as
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	aX = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if aX == 0 {
		lJ = 290
		lK = as
		lL = 1
		goto Y
	}
	wr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wr {
		goto cY
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ws
	if ws != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cY:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wt = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < wt {
		goto cZ
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = wu
	if wu != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
cZ:
	wv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wv
	QG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ww = Fn1715(m, QG, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ww
	if ww == 0 {
		C = aX
		D = 290
		E = wv
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wx = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < wx {
		goto c0
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = wy
	if wy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
c0:
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < wA {
		goto c1
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = wB
	if wB != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
c1:
	wC = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[1])))
	QI = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[136])))
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QK = m.Env.PyDict_SetItem(m, QH, QI, QJ)
	a = m.M
	if !(0 <= QK) {
		c = 0
		d = 290
		e = wz
		f = 1
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wD = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < wD {
		goto c2
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = wE
	if wE != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
c2:
	wF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wF
	QL = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[125])))
	wG = Fn1711(m, QM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wG
	if wG == 0 {
		k = 291
		l = wF
		goto d
	}
	aY = 1
	dO = 291
	iR = 0
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[86])))
	aZ = Fn1711(m, QO)
	a = m.M
	if aZ == 0 {
		c = 0
		d = dO
		e = iR
		f = aY
		goto a
	}
	wH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	wI = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wI
	if wI == 0 {
		c = aZ
		d = dO
		e = iR
		f = aY
		goto a
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < wJ {
		goto c3
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = wK
	if wK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c3:
	QP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = Fn1715(m, QP, QQ)
	a = m.M
	if a0 == 0 {
		c = 0
		d = dO
		e = iR
		f = aY
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wL = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < wL {
		goto c4
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = wM
	if wM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
c4:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wN
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wO = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < wO {
		goto c5
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = wP
	if wP != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
c5:
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wQ
	wR = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[1])))
	QS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[137])))
	QT = m.Env.PyDict_SetItem(m, QR, QS, a0)
	a = m.M
	if !(wQ <= QT) {
		c = a0
		d = dO
		e = wN
		f = aY
		goto a
	}
	wS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wS {
		goto c6
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wT
	if wT != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c6:
	wU = 292
	wV = 0
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[41])))
	B = Fn1711(m, QV)
	a = m.M
	if B == 0 {
		c = 0
		d = wU
		e = wV
		f = aY
		goto a
	}
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[43])))
	wW = Fn1711(m, QX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wW
	if wW == 0 {
		c = B
		d = wU
		e = wV
		f = aY
		goto a
	}
	QY = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[40])))
	iU = Fn1711(m, QZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iU
	if iU == 0 {
		C = B
		D = 292
		E = 0
		goto j
	}
	Q0 = m.G11
	at = Fn1715(m, iU, Q0)
	a = m.M
	if at == 0 {
		c = B
		d = 292
		e = 0
		f = 1
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wX = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < wX {
		goto c7
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = wY
	if wY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
c7:
	wZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wZ
	Q1 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[33])))
	iW = Fn1711(m, Q2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iW
	if iW == wZ {
		Cf = at
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	w0 = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w0
	if w0 == 0 {
		c = B
		d = 292
		e = at
		f = 1
		goto a
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < w1 {
		goto c8
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = w2
	if w2 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
c8:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w3 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < w3 {
		goto c9
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = w4
	if w4 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
c9:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iY
	Q3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w5 = Fn1715(m, Q3, Q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w5
	if w5 == iY {
		Cf = iY
		goto cp
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w6 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < w6 {
		goto da
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = w7
	if w7 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
da:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w8
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w9 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < w9 {
		goto db
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = xa
	if xa != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
db:
	xb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xb
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xc = Fn1715(m, B, Q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xc
	a1 = 1
	xd = 292
	if xc == xb {
		c = B
		d = xd
		e = w8
		f = a1
		goto a
	}
	xe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < xe {
		goto dc
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = xf
	if xf != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dc:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xg = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < xg {
		goto dd
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = xh
	if xh != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
dd:
	xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xi
	xj = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[1])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[138])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q9 = m.Env.PyDict_SetItem(m, Q6, Q7, Q8)
	a = m.M
	if Q9 < xi {
		n = xd
		o = a1
		goto e
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xk = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < xk {
		goto de
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = xl
	if xl != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
de:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	xm = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[1])))
	Rb = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[139])))
	Rc = m.G24
	Rd = m.Env.PyDict_SetItem(m, Ra, Rb, Rc)
	a = m.M
	if !(dP <= Rd) {
		c = dP
		d = 294
		e = 0
		f = a1
		goto a
	}
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[139])))
	V = Fn1711(m, Rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	xn = 295
	if V == 0 {
		c = dP
		d = xn
		e = 0
		f = a1
		goto a
	}
	Rg = m.G23
	if V == Rg {
		goto df
	}
	Rh = m.G24
	if V == Rh {
		goto df
	}
	Ri = m.G5
	if V != Ri {
		goto fU
	}
df:
	Rj = m.G23
	dQ = V
	xp = base.B2i32(V != Rj)
fV:
	xq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < xq {
		goto dg
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = xr
	if xr != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
dg:
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xs
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[33])))
	bU = Fn1711(m, Rm)
	a = m.M
	if xp != 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	if bU == 0 {
		Cd = xs
		Ce = a1
		goto cq
	}
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[140])))
	xt = Fn1715(m, Ro, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xt
	if xt != 0 {
		goto fX
	}
	k = 296
	l = 0
	goto d
fU:
	xo = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if xo < 0 {
		n = xn
		o = a1
		goto e
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dQ = Rk
	xp = base.B2i32(xo == 0)
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	if bU != 0 {
		goto fY
	}
	k = 299
	l = 0
	goto d
fX:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xu = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < xu {
		goto dh
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = xv
	if xv != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
dh:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i4
	xw = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[1])))
	Rq = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[141])))
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Rs = m.Env.PyDict_SetItem(m, Rp, Rq, Rr)
	a = m.M
	if !(i4 <= Rs) {
		Cd = i4
		Ce = 1
		goto cq
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xx = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < xx {
		goto di
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = xy
	if xy != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto v
fY:
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[33])))
	xz = Fn1711(m, Ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xz
	bV = 1
	bW = 299
	i6 = 0
	if xz == 0 {
		c = 0
		d = bW
		e = i6
		f = bV
		goto a
	}
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[33])))
	a2 = Fn1711(m, Rw)
	a = m.M
	if a2 == 0 {
		c = 0
		d = bW
		e = i6
		f = bV
		goto a
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Rx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ry
	xA = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xA
	if xA == 0 {
		c = a2
		d = bW
		e = i6
		f = bV
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xB = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < xB {
		goto dj
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = xC
	if xC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xD = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < xD {
		goto dk
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = xE
	if xE != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	xF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < xF {
		goto dl
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = xG
	if xG != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dl:
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[140])))
	RB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3 = Fn1715(m, RA, RB)
	a = m.M
	if a3 == 0 {
		t = bW
		u = bV
		goto h
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xH = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < xH {
		goto dm
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = xI
	if xI != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
dm:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja
	xJ = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[1])))
	RD = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[141])))
	RE = m.Env.PyDict_SetItem(m, RC, RD, a3)
	a = m.M
	if !(ja <= RE) {
		c = a3
		d = bW
		e = ja
		f = bV
		goto a
	}
	xK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < xK {
		goto v
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = xL
	if xL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto v
fT:
	RJ = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[142])))
	RK = m.G5
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(RL)+72))
	if xN == 0 {
		goto fZ
	}
	RM = m.G5
	RN = m.T0[xN].(func(*base.Module, int32, int32) int32)(m, RM, xM)
	a = m.M
	au = RN
f0:
	xO = 344
	if au != 0 {
		goto f1
	}
	c = jb
	d = xO
	e = 0
	f = 1
	goto a
fZ:
	RO = m.G5
	RP = m.Env.PyObject_GetAttr(m, RO, xM)
	a = m.M
	au = RP
	goto f0
f1:
	xP = 0
	xQ = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	RR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[143])))
	RS = m.Env.PyDict_SetItem(m, RQ, RR, au)
	a = m.M
	if !(xP <= RS) {
		c = au
		d = xO
		e = xP
		f = 1
		goto a
	}
	xR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < xR {
		goto dn
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = xS
	if xS != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dn:
	jd = 347
	dR = 0
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[143])))
	a4 = Fn1711(m, RU)
	a = m.M
	if a4 == dR {
		i = jd
		j = dR
		goto c
	}
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[53])))
	je = Fn1711(m, RW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je == 0 {
		lH = dR
		goto aa
	}
	RX = m.G5
	xT = Fn1715(m, je, RX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xT
	if xT == 0 {
		lH = dR
		goto aa
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xU = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < xU {
		goto do
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = xV
	if xV != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
do:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	RY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RY
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = RZ
	xW = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xW
	if xW == jg {
		lH = jg
		goto aa
	}
	xX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < xX {
		goto dp
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = xY
	if xY != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dp:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < xZ {
		goto dq
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = x0
	if x0 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
dq:
	x1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x1
	x2 = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[1])))
	R1 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[144])))
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R3 = m.Env.PyDict_SetItem(m, R0, R1, R2)
	a = m.M
	if R3 < x1 {
		g = jd
		goto b
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x3 = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < x3 {
		goto dr
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = x4
	if x4 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
dr:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[25])))
	bX = Fn1711(m, R5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	jj = 350
	if bX == dS {
		i = jj
		j = dS
		goto c
	}
	R6 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[67])))
	R7 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(R7)+72))
	if x6 == 0 {
		goto f2
	}
	R8 = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, bX, x5)
	a = m.M
	jk = R8
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	if jk == 0 {
		i = jj
		j = dS
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x7 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < x7 {
		goto ds
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = x8
	if x8 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
ds:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Sc = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[94])))
	Sd = m.Env.PyObject_RichCompare(m, Sb, Sc, jm)
	a = m.M
	x9 = Fn1712(m, Sd)
	a = m.M
	if x9 < jm {
		g = jj
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ya = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < ya {
		goto dt
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = yb
	if yb != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
dt:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	if x9 == bY {
		goto f4
	}
	jo = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo
	bZ = 357
	if jo == 0 {
		i = bZ
		j = bY
		goto c
	}
	yc = 0
	yd = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[69])))
	Sf = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[33])))
	Sg = m.Env.PyDict_SetItem(m, jo, Se, Sf)
	a = m.M
	if Sg < yc {
		i = bZ
		j = yc
		goto c
	}
	ye = m.G1
	jp = 0
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Si = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[72])))
	Sj = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[115])))
	Sk = m.Env.PyDict_SetItem(m, Sh, Si, Sj)
	a = m.M
	if Sk < jp {
		i = bZ
		j = jp
		goto c
	}
	b0 = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	Sm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[74])))
	Sn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	So = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[146])))
	jq = Fn1713(m, b0+696888, Sl, Sm, Sn, So)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jq
	if jq == 0 {
		i = bZ
		j = jp
		goto c
	}
	Sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Sq)+76)) = jr
	yf = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < yf {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = yf + 1
	js = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yg = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < yg {
		goto ab
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = yh
	if yh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
ab:
	yi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yi
	yj = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1])))
	Ss = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[145])))
	St = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Su = m.Env.PyDict_SetItem(m, Sr, Ss, St)
	a = m.M
	if Su < yi {
		g = bZ
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yk = *(*int32)(unsafe.Add(a, uint32(jt)))
	if yk <= 1073741823 {
		goto f5
	}
	av = b + 56
p:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = jL
	jM = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jM
	b7 = 379
	if jM == jL {
		p = b7
		q = jL
		goto f
	}
	yY = 0
	yZ = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[147])))
	Tl = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[97])))
	Tm = m.Env.PyDict_SetItem(m, jM, Tk, Tl)
	a = m.M
	if Tm < yY {
		p = b7
		q = yY
		goto f
	}
	y0 = m.G1
	jN = 0
	Tn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	To = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[72])))
	Tp = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[148])))
	Tq = m.Env.PyDict_SetItem(m, Tn, To, Tp)
	a = m.M
	if Tq < jN {
		i = b7
		j = jN
		goto c
	}
	b8 = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[149])))
	Ts = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	Tt = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	Tu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[150])))
	jO = Fn1713(m, b8+696936, Tr, Ts, Tt, Tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	if jO == 0 {
		p = b7
		q = jN
		goto f
	}
	Tv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jO)
	a = m.M
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Tw)+76)) = jP
	y1 = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < y1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = y1 + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y2 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < y2 {
		goto ac
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = y3
	if y3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
ac:
	y4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y4
	y5 = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[1])))
	Ty = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[149])))
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TA = m.Env.PyDict_SetItem(m, Tx, Ty, Tz)
	a = m.M
	if TA < y4 {
		g = b7
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y6 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < y6 {
		goto du
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = y7
	if y7 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
du:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jS
	jT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jT
	a6 = 397
	if jT == jS {
		p = a6
		q = jS
		goto f
	}
	y8 = 0
	y9 = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[151])))
	TC = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[152])))
	TD = m.Env.PyDict_SetItem(m, jT, TB, TC)
	a = m.M
	if TD < y8 {
		p = a6
		q = y8
		goto f
	}
	za = m.G1
	zb = 0
	TE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TF = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[153])))
	TG = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[154])))
	TH = m.Env.PyDict_SetItem(m, TE, TF, TG)
	a = m.M
	if TH < zb {
		p = a6
		q = zb
		goto f
	}
	zc = m.G1
	jU = 0
	TI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TJ = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[72])))
	TK = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[152])))
	TL = m.Env.PyDict_SetItem(m, TI, TJ, TK)
	a = m.M
	if TL < jU {
		i = a6
		j = jU
		goto c
	}
	b9 = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[155])))
	TN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74])))
	TO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	TP = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[156])))
	jV = Fn1713(m, b9+696952, TM, TN, TO, TP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	if jV == 0 {
		p = a6
		q = jU
		goto f
	}
	TQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jV)
	a = m.M
	TR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(TR)+76)) = jW
	zd = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < zd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(jW))) = zd + 1
	jX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ze = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < ze {
		goto ad
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = zf
	if zf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
ad:
	zg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zg
	zh = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[1])))
	TT = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[155])))
	TU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TV = m.Env.PyDict_SetItem(m, TS, TT, TU)
	a = m.M
	if TV < zg {
		g = a6
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zi = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < zi {
		goto dv
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = zj
	if zj != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
dv:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jZ
	j0 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j0
	ca = 432
	if j0 == jZ {
		p = ca
		q = jZ
		goto f
	}
	zk = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[69])))
	TX = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[97])))
	TY = m.Env.PyDict_SetItem(m, j0, TW, TX)
	a = m.M
	if TY < 0 {
		g = ca
		goto b
	}
	zl = m.G1
	j1 = 0
	TZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T1 = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[72])))
	T2 = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[115])))
	T3 = m.Env.PyDict_SetItem(m, TZ, T1, T2)
	a = m.M
	if T3 < j1 {
		i = ca
		j = j1
		goto c
	}
	cb = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[157])))
	T5 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[74])))
	T6 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	T7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[158])))
	j2 = Fn1713(m, cb+696968, T4, T5, T6, T7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	if j2 == 0 {
		p = ca
		q = j1
		goto f
	}
	T8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j2)
	a = m.M
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(T9)+76)) = j3
	zm = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < zm {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = zm + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zn = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < zn {
		goto ae
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = zo
	if zo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
ae:
	zp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zp
	zq = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[1])))
	Ub = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[157])))
	Uc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ud = m.Env.PyDict_SetItem(m, Ua, Ub, Uc)
	a = m.M
	if Ud < zp {
		g = ca
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zr = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < zr {
		goto dw
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = zs
	if zs != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
dw:
	zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zt
	j6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j6
	cc = 436
	if j6 == zt {
		g = cc
		goto b
	}
	zu = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[69])))
	Uf = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[97])))
	Ug = m.Env.PyDict_SetItem(m, j6, Ue, Uf)
	a = m.M
	if Ug < 0 {
		g = cc
		goto b
	}
	zv = m.G1
	j7 = 0
	Uh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ui = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[72])))
	Uj = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[115])))
	Uk = m.Env.PyDict_SetItem(m, Uh, Ui, Uj)
	a = m.M
	if Uk < j7 {
		i = cc
		j = j7
		goto c
	}
	cd = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[159])))
	Um = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	Un = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	Uo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[160])))
	j8 = Fn1713(m, cd+696984, Ul, Um, Un, Uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 == 0 {
		p = cc
		q = j7
		goto f
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j8)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Uq)+76)) = j9
	zw = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < zw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = zw + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zx = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < zx {
		goto af
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = zy
	if zy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
af:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zz
	zA = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[1])))
	Us = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[159])))
	Ut = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Uu = m.Env.PyDict_SetItem(m, Ur, Us, Ut)
	a = m.M
	if Uu < zz {
		g = cc
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zB = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < zB {
		goto dx
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = zC
	if zC != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
dx:
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zD
	kc = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kc
	ce = 440
	if kc == zD {
		g = ce
		goto b
	}
	zE = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[69])))
	Uw = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[97])))
	Ux = m.Env.PyDict_SetItem(m, kc, Uv, Uw)
	a = m.M
	if Ux < 0 {
		g = ce
		goto b
	}
	zF = m.G1
	kd = 0
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Uz = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[72])))
	UA = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[105])))
	UB = m.Env.PyDict_SetItem(m, Uy, Uz, UA)
	a = m.M
	if UB < kd {
		i = ce
		j = kd
		goto c
	}
	cf = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[161])))
	UD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[74])))
	UE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	UF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[162])))
	ke = Fn1713(m, cf+697000, UC, UD, UE, UF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ke
	if ke == 0 {
		p = ce
		q = kd
		goto f
	}
	UG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ke)
	a = m.M
	UH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(UH)+76)) = kf
	zG = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < zG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = zG + 1
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zH = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < zH {
		goto ag
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = zI
	if zI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
ag:
	zJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zJ
	zK = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[1])))
	UJ = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[161])))
	UK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UL = m.Env.PyDict_SetItem(m, UI, UJ, UK)
	a = m.M
	if UL < zJ {
		g = ce
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zL = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < zL {
		goto dy
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = zM
	if zM != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
dy:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zN
	ki = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ki
	cg = 444
	if ki == zN {
		g = cg
		goto b
	}
	zO = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[69])))
	UN = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[97])))
	UO = m.Env.PyDict_SetItem(m, ki, UM, UN)
	a = m.M
	if UO < 0 {
		g = cg
		goto b
	}
	zP = m.G1
	kj = 0
	UP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[72])))
	UR = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[105])))
	US = m.Env.PyDict_SetItem(m, UP, UQ, UR)
	a = m.M
	if US < kj {
		i = cg
		j = kj
		goto c
	}
	ch = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[163])))
	UU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[74])))
	UV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	UW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[164])))
	kk = Fn1713(m, ch+697016, UT, UU, UV, UW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		p = cg
		q = kj
		goto f
	}
	UX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kk)
	a = m.M
	UY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(UY)+76)) = kl
	zQ = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < zQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = zQ + 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zR = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < zR {
		goto ah
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = zS
	if zS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
ah:
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zT
	zU = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[1])))
	U0 = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[163])))
	U1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U2 = m.Env.PyDict_SetItem(m, UZ, U0, U1)
	a = m.M
	if U2 < zT {
		g = cg
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zV = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < zV {
		goto dz
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = zW
	if zW != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
dz:
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zX
	ko = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko
	ci = 457
	if ko == zX {
		g = ci
		goto b
	}
	zY = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[69])))
	U4 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[97])))
	U5 = m.Env.PyDict_SetItem(m, ko, U3, U4)
	a = m.M
	if U5 < 0 {
		g = ci
		goto b
	}
	zZ = m.G1
	kp = 0
	U6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U7 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[72])))
	U8 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[115])))
	U9 = m.Env.PyDict_SetItem(m, U6, U7, U8)
	a = m.M
	if U9 < kp {
		i = ci
		j = kp
		goto c
	}
	cj = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[165])))
	Vb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	Vc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	Vd = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[166])))
	kq = Fn1713(m, cj+697032, Va, Vb, Vc, Vd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kq
	if kq == 0 {
		p = ci
		q = kp
		goto f
	}
	Ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kq)
	a = m.M
	Vf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Vf)+76)) = kr
	z0 = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < z0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = z0 + 1
	ks = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z1 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < z1 {
		goto ai
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = z2
	if z2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
ai:
	z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z3
	z4 = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[1])))
	Vh = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[165])))
	Vi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Vj = m.Env.PyDict_SetItem(m, Vg, Vh, Vi)
	a = m.M
	if Vj < z3 {
		g = ci
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z5 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < z5 {
		goto dA
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = z6
	if z6 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dA:
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z7
	ku = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ku
	ck = 467
	if ku == z7 {
		g = ck
		goto b
	}
	z8 = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[69])))
	Vl = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[97])))
	Vm = m.Env.PyDict_SetItem(m, ku, Vk, Vl)
	a = m.M
	if Vm < 0 {
		g = ck
		goto b
	}
	z9 = m.G1
	kv = 0
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Vo = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[72])))
	Vp = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[115])))
	Vq = m.Env.PyDict_SetItem(m, Vn, Vo, Vp)
	a = m.M
	if Vq < kv {
		i = ck
		j = kv
		goto c
	}
	cl = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[167])))
	Vs = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	Vt = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	Vu = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[168])))
	kw = Fn1713(m, cl+697048, Vr, Vs, Vt, Vu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kw
	if kw == 0 {
		p = ck
		q = kv
		goto f
	}
	Vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kw)
	a = m.M
	Vw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Vw)+76)) = kx
	Aa = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Aa {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = Aa + 1
	ky = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ab = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Ab {
		goto aj
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = Ac
	if Ac != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
aj:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ad
	Ae = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[1])))
	Vy = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[167])))
	Vz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VA = m.Env.PyDict_SetItem(m, Vx, Vy, Vz)
	a = m.M
	if VA < Ad {
		g = ck
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Af = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < Af {
		goto dB
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = Ag
	if Ag != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
dB:
	Ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ah
	kA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kA
	cm = 477
	if kA == Ah {
		g = cm
		goto b
	}
	Ai = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[69])))
	VC = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[33])))
	VD = m.Env.PyDict_SetItem(m, kA, VB, VC)
	a = m.M
	if VD < 0 {
		g = cm
		goto b
	}
	Aj = m.G1
	kB = 0
	VE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VF = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[72])))
	VG = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[115])))
	VH = m.Env.PyDict_SetItem(m, VE, VF, VG)
	a = m.M
	if VH < kB {
		i = cm
		j = kB
		goto c
	}
	cn = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[169])))
	VJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[74])))
	VK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	VL = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[170])))
	kC = Fn1713(m, cn+697064, VI, VJ, VK, VL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kC
	if kC == 0 {
		p = cm
		q = kB
		goto f
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	VN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(VN)+76)) = kD
	Ak = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < Ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = Ak + 1
	kE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Al = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < Al {
		goto ak
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = Am
	if Am != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
ak:
	An = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = An
	Ao = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[1])))
	VP = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[169])))
	VQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VR = m.Env.PyDict_SetItem(m, VO, VP, VQ)
	a = m.M
	if VR < An {
		g = cm
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ap = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < Ap {
		goto dC
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = Aq
	if Aq != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
dC:
	Ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ar
	kG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	co = 481
	if kG == Ar {
		g = co
		goto b
	}
	As = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[69])))
	VT = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[33])))
	VU = m.Env.PyDict_SetItem(m, kG, VS, VT)
	a = m.M
	if VU < 0 {
		g = co
		goto b
	}
	At = m.G1
	kH = 0
	VV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VW = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[72])))
	VX = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[115])))
	VY = m.Env.PyDict_SetItem(m, VV, VW, VX)
	a = m.M
	if VY < kH {
		i = co
		j = kH
		goto c
	}
	cp = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[171])))
	V0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74])))
	V1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	V2 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[172])))
	kI = Fn1713(m, cp+697080, VZ, V0, V1, V2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kI
	if kI == 0 {
		p = co
		q = kH
		goto f
	}
	V3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kI)
	a = m.M
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(V4)+76)) = kJ
	Au = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < Au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(kJ))) = Au + 1
	kK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Av = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Av {
		goto al
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Aw
	if Aw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
al:
	Ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ax
	Ay = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[1])))
	V6 = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[171])))
	V7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V8 = m.Env.PyDict_SetItem(m, V5, V6, V7)
	a = m.M
	if V8 < Ax {
		g = co
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Az = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < Az {
		goto dD
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = AA
	if AA != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
dD:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kM
	kN = 488
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[39])))
	cq = Fn1711(m, Wa)
	a = m.M
	if cq == kM {
		g = kN
		goto b
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Wb
	Wc = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Wc
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = We
	Wf = Fn1714(m, cq, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wf
	Wg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1694(m, Wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	AB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < AB {
		goto dE
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = AC
	if AC != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dE:
	AD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if AD == 0 {
		g = kN
		goto b
	}
	AE = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	Wi = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[173])))
	Wj = m.Env.PyDict_SetItem(m, Wh, Wi, AD)
	a = m.M
	if Wj < 0 {
		g = kN
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AF = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < AF {
		goto dF
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = AG
	if AG != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
dF:
	AH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AH
	kP = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kP
	cr = 491
	if kP == AH {
		g = cr
		goto b
	}
	AI = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[69])))
	Wl = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[97])))
	Wm = m.Env.PyDict_SetItem(m, kP, Wk, Wl)
	a = m.M
	if Wm < 0 {
		g = cr
		goto b
	}
	AJ = m.G1
	kQ = 0
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wo = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[72])))
	Wp = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[115])))
	Wq = m.Env.PyDict_SetItem(m, Wn, Wo, Wp)
	a = m.M
	if Wq < kQ {
		i = cr
		j = kQ
		goto c
	}
	cs = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[174])))
	Ws = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[74])))
	Wt = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	Wu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[175])))
	W = Fn1713(m, cs+697096, Wr, Ws, Wt, Wu)
	a = m.M
	if W == 0 {
		p = cr
		q = kQ
		goto f
	}
	Wv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = kR
	AK = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < AK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = AK + 1
	kS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AL = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < AL {
		goto am
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = AM
	if AM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
am:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kT
	AN = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[1])))
	Wx = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[174])))
	Wy = m.Env.PyDict_SetItem(m, Ww, Wx, W)
	a = m.M
	if kT <= Wy {
		goto f6
	}
	c = W
	d = cr
	e = kT
	f = 1
	goto a
c:
	c = 0
	d = i
	e = j
	f = 1
	goto a
aa:
	c = a4
	d = jd
	e = lH
	f = 1
	goto a
b:
	Cc = 0
	c = Cc
	d = g
	e = Cc
	f = 1
	goto a
f2:
	R9 = m.Env.PyObject_GetAttr(m, bX, x5)
	a = m.M
	jk = R9
	goto f3
q:
	dU = a7
	dV = 0
	goto y
f:
	c = 0
	d = p
	e = q
	f = 1
	goto a
an:
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
	av = jK
	goto p
f4:
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[25])))
	b1 = Fn1711(m, Sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = 360
	if b1 == 0 {
		i = b2
		j = bY
		goto c
	}
	Sx = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[67])))
	Sy = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(Sy)+72))
	if yo == 0 {
		goto f7
	}
	Sz = m.T0[yo].(func(*base.Module, int32, int32) int32)(m, b1, yn)
	a = m.M
	ju = Sz
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	if ju == 0 {
		i = b2
		j = bY
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yp = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < yp {
		goto dG
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = yq
	if yq != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
dG:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	yr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+4))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+56))
	if yt == jw {
		goto f9
	}
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+4))
	if yu != 0 {
		goto ga
	}
f9:
	SB = *(*int32)(unsafe.Add(a, uint32(ys)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = SB
	SC = m.G1
	SD = m.G15
	SE = *(*int32)(unsafe.Add(a, uint32(SD)))
	SF = m.Env.PyErr_Format(m, SE, SC+60018, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = jw
	ac = b2
	goto n
f5:
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = yl
	ym = b + 56
	if yl == 0 {
		jJ = jt
		jK = ym
		goto an
	}
	av = ym
	goto p
f7:
	SA = m.Env.PyObject_GetAttr(m, b1, yn)
	a = m.M
	ju = SA
	goto f8
ga:
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[176])))
	yv = m.T0[yu].(func(*base.Module, int32, int32) int32)(m, yr, SH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yv
	if yv == 0 {
		a7 = b2
		goto q
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yw = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < yw {
		goto dH
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = yx
	if yx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
dH:
	yy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yy
	SI = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SK = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[94])))
	SL = m.Env.PyObject_RichCompare(m, SJ, SK, int32(2))
	a = m.M
	yz = Fn1712(m, SL)
	a = m.M
	if yz < yy {
		g = b2
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yA = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < yA {
		goto dI
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = yB
	if yB != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
dI:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if yz == dT {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	b3 = 362
	if a5 == 0 {
		i = b3
		j = dT
		goto c
	}
	yC = 0
	yD = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[69])))
	SN = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[33])))
	SO = m.Env.PyDict_SetItem(m, a5, SM, SN)
	a = m.M
	if SO < yC {
		i = b3
		j = yC
		goto c
	}
	yE = m.G1
	jz = 0
	SP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SQ = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[72])))
	SR = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[115])))
	SS = m.Env.PyDict_SetItem(m, SP, SQ, SR)
	a = m.M
	if SS < jz {
		i = b3
		j = jz
		goto c
	}
	b4 = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[145])))
	SU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	SV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	SW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[177])))
	jA = Fn1713(m, b4+696904, ST, SU, SV, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jA
	if jA == 0 {
		i = b3
		j = jz
		goto c
	}
	SX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(SY)+76)) = jB
	yF = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < yF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = yF + 1
	jC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yG = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < yG {
		goto ao
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = yH
	if yH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ao:
	yI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yI
	yJ = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[1])))
	S0 = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[145])))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S2 = m.Env.PyDict_SetItem(m, SZ, S0, S1)
	a = m.M
	if S2 < yI {
		g = b3
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yK = *(*int32)(unsafe.Add(a, uint32(jD)))
	if yK <= 1073741823 {
		goto gc
	}
	av = b + 68
	goto p
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	b5 = 375
	if a5 == 0 {
		i = b5
		j = dT
		goto c
	}
	yN = 0
	yO = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[69])))
	S4 = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[33])))
	S5 = m.Env.PyDict_SetItem(m, a5, S3, S4)
	a = m.M
	if S5 < yN {
		i = b5
		j = yN
		goto c
	}
	yP = m.G1
	jE = 0
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S7 = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[72])))
	S8 = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[115])))
	S9 = m.Env.PyDict_SetItem(m, S6, S7, S8)
	a = m.M
	if S9 < jE {
		i = b5
		j = jE
		goto c
	}
	b6 = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[145])))
	Tb = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[74])))
	Tc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	Td = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[178])))
	jF = Fn1713(m, b6+696920, Ta, Tb, Tc, Td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jF
	if jF == 0 {
		p = b5
		q = jE
		goto f
	}
	Te = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Tf)+76)) = jG
	yQ = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < yQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = yQ + 1
	jH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yR = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < yR {
		goto ap
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = yS
	if yS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
ap:
	yT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yT
	yU = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[1])))
	Th = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[145])))
	Ti = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tj = m.Env.PyDict_SetItem(m, Tg, Th, Ti)
	a = m.M
	if Tj < yT {
		g = b5
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yV = *(*int32)(unsafe.Add(a, uint32(jI)))
	if yV <= 1073741823 {
		goto gd
	}
	av = b + 56
	goto p
gc:
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = yL
	yM = b + 68
	if yL == 0 {
		jJ = jD
		jK = yM
		goto an
	}
	av = yM
	goto p
gd:
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = yW
	yX = b + 56
	if yW != 0 {
		av = yX
		goto p
	}
	jJ = jI
	jK = yX
	goto an
f6:
	AO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < AO {
		goto dJ
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = AP
	if AP != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dJ:
	kU = 498
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		a7 = kU
		goto q
	}
	AQ = 0
	AR = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[69])))
	WA = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[97])))
	WB = m.Env.PyDict_SetItem(m, J, Wz, WA)
	a = m.M
	if WB < AQ {
		lG = AQ
		goto aq
	}
	kV = 0
	AS = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[72])))
	WD = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[97])))
	WE = m.Env.PyDict_SetItem(m, J, WC, WD)
	a = m.M
	if WE < kV {
		lG = kV
		goto aq
	}
	ct = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[179])))
	WG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[74])))
	WH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	WI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[180])))
	kW = Fn1713(m, ct+697112, WF, WG, WH, WI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kW
	if kW == 0 {
		lG = kV
		goto aq
	}
	WJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kW)
	a = m.M
	WK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(WK)+76)) = J
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cu + 1
	if cu == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	AT = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[1])))
	WM = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[179])))
	WN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WO = m.Env.PyDict_SetItem(m, WL, WM, WN)
	a = m.M
	if WO < 0 {
		g = kU
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AU = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < AU {
		goto dK
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = AV
	if AV != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
dK:
	AW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AW
	kY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kY
	cv = 504
	if kY == AW {
		g = cv
		goto b
	}
	AX = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[147])))
	WQ = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[98])))
	WR = m.Env.PyDict_SetItem(m, kY, WP, WQ)
	a = m.M
	if WR < 0 {
		g = cv
		goto b
	}
	AY = m.G1
	kZ = 0
	WS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WT = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[72])))
	WU = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[115])))
	WV = m.Env.PyDict_SetItem(m, WS, WT, WU)
	a = m.M
	if WV < kZ {
		i = cv
		j = kZ
		goto c
	}
	cw = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[181])))
	WX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	WY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	WZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[182])))
	X = Fn1713(m, cw+697128, WW, WX, WY, WZ)
	a = m.M
	if X == 0 {
		p = cv
		q = kZ
		goto f
	}
	W0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = k0
	AZ = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < AZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = AZ + 1
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A0 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < A0 {
		goto as
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = A1
	if A1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
as:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k2
	A2 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[1])))
	W2 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[181])))
	W3 = m.Env.PyDict_SetItem(m, W1, W2, X)
	a = m.M
	if k2 <= W3 {
		goto ge
	}
	c = X
	d = cv
	e = k2
	f = 1
	goto a
aq:
	c = J
	d = kU
	e = lG
	f = 1
	goto a
ge:
	A3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < A3 {
		goto dL
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = A4
	if A4 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dL:
	k3 = 511
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		a7 = k3
		goto q
	}
	A5 = 0
	A6 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[147])))
	W5 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[98])))
	W6 = m.Env.PyDict_SetItem(m, K, W4, W5)
	a = m.M
	if W6 < A5 {
		lF = A5
		goto at
	}
	k4 = 0
	A7 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[72])))
	W8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[115])))
	W9 = m.Env.PyDict_SetItem(m, K, W7, W8)
	a = m.M
	if W9 < k4 {
		lF = k4
		goto at
	}
	cx = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[183])))
	Xb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[74])))
	Xc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	Xd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[184])))
	k5 = Fn1713(m, cx+697144, Xa, Xb, Xc, Xd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k5
	if k5 == 0 {
		lF = k4
		goto at
	}
	Xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k5)
	a = m.M
	Xf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Xf)+76)) = K
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cy {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cy + 1
	if cy == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	A8 = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[1])))
	Xh = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[183])))
	Xi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xj = m.Env.PyDict_SetItem(m, Xg, Xh, Xi)
	a = m.M
	if Xj < 0 {
		g = k3
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A9 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < A9 {
		goto dM
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Ba
	if Ba != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dM:
	Bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bb
	k7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k7
	cz = 521
	if k7 == Bb {
		g = cz
		goto b
	}
	Bc = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[185])))
	Xl = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[97])))
	Xm = m.Env.PyDict_SetItem(m, k7, Xk, Xl)
	a = m.M
	if Xm < 0 {
		g = cz
		goto b
	}
	Bd = m.G1
	k8 = 0
	Xn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xo = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[72])))
	Xp = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[115])))
	Xq = m.Env.PyDict_SetItem(m, Xn, Xo, Xp)
	a = m.M
	if Xq < k8 {
		i = cz
		j = k8
		goto c
	}
	cA = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[186])))
	Xs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[74])))
	Xt = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
	Xu = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[187])))
	Y = Fn1713(m, cA+697160, Xr, Xs, Xt, Xu)
	a = m.M
	if Y == 0 {
		p = cz
		q = k8
		goto f
	}
	Xv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = k9
	Be = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < Be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = Be + 1
	la = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bf = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < Bf {
		goto av
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = Bg
	if Bg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
av:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lb
	Bh = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[1])))
	Xx = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[186])))
	Xy = m.Env.PyDict_SetItem(m, Xw, Xx, Y)
	a = m.M
	if lb <= Xy {
		goto gf
	}
	c = Y
	d = cz
	e = lb
	f = 1
	goto a
at:
	c = K
	d = k3
	e = lF
	f = 1
	goto a
gf:
	Bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Bi {
		goto dN
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Bj
	if Bj != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
dN:
	lc = 533
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		a7 = lc
		goto q
	}
	Bk = 0
	Bl = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[185])))
	XA = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[97])))
	XB = m.Env.PyDict_SetItem(m, L, Xz, XA)
	a = m.M
	if XB < Bk {
		lE = Bk
		goto aw
	}
	ld = 0
	Bm = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[72])))
	XD = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[115])))
	XE = m.Env.PyDict_SetItem(m, L, XC, XD)
	a = m.M
	if XE < ld {
		lE = ld
		goto aw
	}
	cB = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[188])))
	XG = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[74])))
	XH = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	XI = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[189])))
	le = Fn1713(m, cB+697176, XF, XG, XH, XI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = le
	if le == 0 {
		lE = ld
		goto aw
	}
	XJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	XK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(XK)+76)) = L
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cC + 1
	if cC == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	Bn = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[1])))
	XM = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[188])))
	XN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XO = m.Env.PyDict_SetItem(m, XL, XM, XN)
	a = m.M
	if XO < 0 {
		g = lc
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bo = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Bo {
		goto dO
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Bp
	if Bp != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
dO:
	Bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bq
	lg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lg
	aw = 537
	if lg == Bq {
		g = aw
		goto b
	}
	Br = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[190])))
	XQ = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[191])))
	XR = m.Env.PyDict_SetItem(m, lg, XP, XQ)
	a = m.M
	if XR < 0 {
		g = aw
		goto b
	}
	Bs = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XT = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[70])))
	XU = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[33])))
	XV = m.Env.PyDict_SetItem(m, XS, XT, XU)
	a = m.M
	if XV < 0 {
		g = aw
		goto b
	}
	Bt = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XX = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[71])))
	XY = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[33])))
	XZ = m.Env.PyDict_SetItem(m, XW, XX, XY)
	a = m.M
	if XZ < 0 {
		g = aw
		goto b
	}
	Bu = m.G1
	lh = 0
	X0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X1 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[72])))
	X2 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[192])))
	X3 = m.Env.PyDict_SetItem(m, X0, X1, X2)
	a = m.M
	if X3 < lh {
		i = aw
		j = lh
		goto c
	}
	cD = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[193])))
	X5 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[74])))
	X6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	X7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[194])))
	Z = Fn1713(m, cD+697192, X4, X5, X6, X7)
	a = m.M
	if Z == 0 {
		p = aw
		q = lh
		goto f
	}
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = li
	Bv = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = Bv + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bw = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < Bw {
		goto ay
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = Bx
	if Bx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
ay:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lk
	By = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[1])))
	Ya = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[193])))
	Yb = m.Env.PyDict_SetItem(m, X9, Ya, Z)
	a = m.M
	if lk <= Yb {
		goto gg
	}
	c = Z
	d = aw
	e = lk
	f = 1
	goto a
aw:
	c = L
	d = lc
	e = lE
	f = 1
	goto a
gg:
	Bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < Bz {
		goto dP
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = BA
	if BA != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dP:
	ll = 559
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		a7 = ll
		goto q
	}
	BB = 0
	BC = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[195])))
	Yd = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[97])))
	Ye = m.Env.PyDict_SetItem(m, x, Yc, Yd)
	a = m.M
	if Ye < BB {
		ax = BB
		goto o
	}
	BD = 0
	BE = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[196])))
	Yg = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[197])))
	Yh = m.Env.PyDict_SetItem(m, x, Yf, Yg)
	a = m.M
	if Yh < BD {
		ax = BD
		goto o
	}
	BF = 0
	BG = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[198])))
	Yj = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[199])))
	Yk = m.Env.PyDict_SetItem(m, x, Yi, Yj)
	a = m.M
	if Yk < BF {
		ax = BF
		goto o
	}
	BH = 0
	BI = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[71])))
	Ym = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[200])))
	Yn = m.Env.PyDict_SetItem(m, x, Yl, Ym)
	a = m.M
	if Yn < BH {
		ax = BH
		goto o
	}
	BJ = 0
	BK = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[201])))
	Yp = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[202])))
	Yq = m.Env.PyDict_SetItem(m, x, Yo, Yp)
	a = m.M
	if Yq < BJ {
		ax = BJ
		goto o
	}
	lm = 0
	BL = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[72])))
	Ys = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[192])))
	Yt = m.Env.PyDict_SetItem(m, x, Yr, Ys)
	a = m.M
	if Yt < lm {
		ax = lm
		goto o
	}
	cE = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[203])))
	Yv = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[74])))
	Yw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	Yx = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[204])))
	ln = Fn1713(m, cE+697208, Yu, Yv, Yw, Yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ln
	if ln == 0 {
		ax = lm
		goto o
	}
	Yy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ln)
	a = m.M
	Yz = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lo = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(BM)+64)) = lo
	BN = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < BN {
		BO = BM
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = BN + 1
	YA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BO = YA
gh:
	*(*int32)(unsafe.Add(a, uint32(BO)+76)) = x
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cF + 1
	if cF == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	BP = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[1])))
	YC = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[203])))
	YD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YE = m.Env.PyDict_SetItem(m, YB, YC, YD)
	a = m.M
	if YE < 0 {
		g = ll
		goto b
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BQ = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < BQ {
		goto dQ
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = BR
	if BR != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
dQ:
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BS
	lq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lq
	cG = 598
	if lq == BS {
		g = cG
		goto b
	}
	BT = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[69])))
	YG = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[97])))
	YH = m.Env.PyDict_SetItem(m, lq, YF, YG)
	a = m.M
	if YH < 0 {
		g = cG
		goto b
	}
	BU = m.G1
	lr = 0
	YI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YJ = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[72])))
	YK = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[206])))
	YL = m.Env.PyDict_SetItem(m, YI, YJ, YK)
	a = m.M
	if YL < lr {
		i = cG
		j = lr
		goto c
	}
	cH = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[207])))
	YN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	YO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	YP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[208])))
	aa = Fn1713(m, cH+697224, YM, YN, YO, YP)
	a = m.M
	if aa == 0 {
		p = cG
		q = lr
		goto f
	}
	YQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = ls
	BV = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < BV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = BV + 1
	lt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BW = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < BW {
		goto aA
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = BX
	if BX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
aA:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lu
	BY = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[1])))
	YS = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[207])))
	YT = m.Env.PyDict_SetItem(m, YR, YS, aa)
	a = m.M
	if lu <= YT {
		goto gi
	}
	c = aa
	d = cG
	e = lu
	f = 1
	goto a
o:
	c = x
	d = ll
	e = ax
	f = 1
	goto a
gi:
	BZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < BZ {
		goto dR
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = B0
	if B0 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dR:
	lv = 616
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		a7 = lv
		goto q
	}
	B1 = 0
	B2 = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[101])))
	YV = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[33])))
	YW = m.Env.PyDict_SetItem(m, N, YU, YV)
	a = m.M
	if YW < B1 {
		lD = B1
		goto aB
	}
	lw = 0
	B3 = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[72])))
	YY = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[209])))
	YZ = m.Env.PyDict_SetItem(m, N, YX, YY)
	a = m.M
	if YZ < lw {
		lD = lw
		goto aB
	}
	cI = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[210])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[74])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[211])))
	lx = Fn1713(m, cI+697240, Y0, Y1, Y2, Y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lx
	if lx == 0 {
		lD = lw
		goto aB
	}
	Y4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	Y5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Y5)+76)) = N
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ + 1
	if cJ == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ
	if cJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	ly = 0
	B4 = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[1])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[210])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y9 = m.Env.PyDict_SetItem(m, Y6, Y7, Y8)
	a = m.M
	if Y9 < ly {
		c = ly
		d = lv
		e = ly
		f = 1
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B5 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < B5 {
		goto dS
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = B6
	if B6 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
dS:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lA
	lB = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lB
	if lB == lA {
		Cb = lA
		goto dT
	}
	B7 = 0
	B8 = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[1])))
	Zb = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[212])))
	Zc = m.Env.PyDict_SetItem(m, Za, Zb, lB)
	a = m.M
	if Zc < B7 {
		Cb = B7
		goto dT
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B9 = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < B9 {
		goto m
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = Ca
	if Ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	goto m
aB:
	c = N
	d = lv
	e = lD
	f = 1
	goto a
dT:
	dU = 1
	dV = Cb
	goto y
dY:
	Zn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Zn != 0 {
		goto m
	}
	Zo = m.G1
	Zp = m.G3
	Zq = *(*int32)(unsafe.Add(a, uint32(Zp)))
	m.Env.PyErr_SetString(m, Zq, Zo+45990)
	a = m.M
	goto m
d0:
	CQ = 0
	goto d1
}
func Fn11622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var AH, b, l7, l8, l9, AI, iR, AJ, d6, ma, mb, AK, AL, AM, mc, aI int32
	var AN, md, AO, me, AP, AQ, aJ, ar, mf, mg, AR, AS, iS, iT, mh, mi int32
	var mj, mk, cN, d7, ml, mm, g, mn, mo, mp, mq, f0, mr, ms, AT, AU int32
	var AV, iU, AW, mt, mu, mv, mw, AX, AY, d8, d9, mx, my, iV, iW, mz int32
	var mA, bE, f1, a4, f2, as, mB, mC, mD, mE, iX, AZ, A0, A1, A2, mF int32
	var mG, mH, mI, mJ, A3, mK, A4, mL, A5, A6, P, A7, A8, A9, Ba, mM int32
	var mN, mO, Bb, iY, Bc, ea, mP, mQ, Bd, Be, Bf, mR, aK, Bg, mS, Bh int32
	var mT, Bi, Bj, Q, f3, mU, mV, mW, Bk, Bl, f4, q, mX, iZ, mY, mZ int32
	var m0, m1, Bm, Bn, m2, m3, f5, m4, Bo, m5, i0, m6, m7, eb, Bp, Bq int32
	var Br, Bs, i1, m8, m9, na, Bt, Bu, Bv, f6, nb, i2, nc, nd, i3, ne int32
	var ec, ed, nf, ng, E, nh, ni, Bw, i4, bF, ee, nj, Bx, By, nk, nl int32
	var nm, nn, no, np, at, nq, nr, ns, nt, nu, c, e, nv, Bz, i5, BA int32
	var ef, nw, nx, BB, BC, BD, ny, aL, BE, nz, BF, nA, BG, BH, R, S int32
	var nB, nC, nD, BI, BJ, cO, au, nE, i6, nF, nG, nH, BK, BL, BM, BN int32
	var nI, nJ, a5, nK, nL, nM, nN, BO, i7, BP, eg, nO, nP, BQ, BR, BS int32
	var nQ, aM, BT, nR, BU, nS, BV, BW, T, a6, nT, nU, nV, nW, BX, BY int32
	var i8, d, nX, i9, nY, nZ, n0, BZ, B0, a7, B1, n1, B2, n2, B3, B4 int32
	var U, f7, n3, n4, n5, B5, B6, cP, av, n6, ja, n7, n8, n9, B7, B8 int32
	var B9, Ca, oa, ob, bG, oc, od, oe, Cb, Cc, Cd, Ce, Cf, Cg, Ch, cQ int32
	var of, Ci, Cj, og, oh, oi, jb, Ck, Cl, f8, Cm, Cn, eh, cR, oj, ok int32
	var ol, om, on, oo, Co, Cp, Cq, Cr, Cs, Ct, Cu, ei, a8, Cv, Cw, jc int32
	var p, op, oq, or, Cx, Cy, os, ot, f9, ou, Cz, ov, jd, ow, ox, ej int32
	var CA, CB, CC, CD, je, oy, oz, oA, CE, CF, CG, ga, oB, jf, oC, oD int32
	var oE, jg, ek, el, oF, oG, F, oH, oI, CH, jh, bH, em, oJ, CI, CJ int32
	var aN, oK, oL, oM, oN, oO, V, aw, CK, oP, CL, oQ, CM, CN, W, CO int32
	var CP, CQ, CR, oR, oS, oT, oU, oV, oW, oX, CS, CT, gb, oY, oZ, o0 int32
	var o1, CU, CV, gc, o2, en, o3, G, ji, jj, gd, o4, o5, o6, CW, o7 int32
	var o8, CX, CY, CZ, ax, ge, gf, gg, X, o9, pa, pb, C0, C1, C2, C3 int32
	var pc, pd, C4, pe, C5, pf, C6, C7, Y, C8, C9, Da, Db, pg, ph, pi int32
	var pj, pk, pl, pm, Dc, Dd, gh, pn, po, De, Df, a9, Dg, pp, Dh, pq int32
	var Di, Dj, aO, pr, ps, Dk, Dl, jk, jl, pt, pu, pv, pw, px, eo, jm int32
	var py, cS, pz, pA, l, gi, pB, pC, pD, Dm, cT, ep, bI, Dn, jn, Do int32
	var ba, H, jo, I, pE, jp, eq, er, pF, Dp, B, pG, gj, Dq, Dr, bb int32
	var Ds, pH, Dt, pI, Du, Dv, Z, pJ, pK, pL, Dw, Dx, n, pM, jq, pN int32
	var pO, pP, pQ, Dy, Dz, bc, DA, pR, DB, pS, DC, DD, aa, pT, pU, pV int32
	var DE, DF, r, pW, jr, pX, pY, pZ, p0, DG, DH, p1, p2, gk, p3, DI int32
	var p4, js, p5, p6, es, DJ, DK, DL, DM, jt, p7, p8, p9, DN, DO, DP int32
	var gl, qa, ju, qb, qc, jv, qd, et, eu, qe, qf, J, qg, qh, DQ, jw int32
	var bd, ev, qi, DR, DS, qj, qk, ql, qm, qn, y, w, gm, DT, DU, qo int32
	var qp, qq, qr, qs, DV, DW, ew, ex, qt, qu, jx, jy, qv, qw, gn, ey int32
	var gp, bJ, ay, qx, qy, gq, DX, DY, DZ, D0, qz, qA, qB, qC, qD, qE int32
	var qF, qG, qH, D1, D2, D3, D4, D5, D6, qI, D7, qJ, D8, D9, ab, Ea int32
	var Eb, Ec, Ed, qK, qL, qM, Ee, Ef, ez, qN, qO, Eg, Eh, s, qP, qQ int32
	var qR, Ei, Ej, qS, qT, gr, qU, Ek, qV, jz, qW, qX, eA, El, Em, En int32
	var Eo, jA, qY, qZ, q0, Ep, Eq, Er, gs, q1, jB, q2, q3, q4, jC, eB int32
	var eC, q5, q6, K, q7, q8, Es, jD, be, eD, q9, Et, Eu, ra, rb, rc int32
	var rd, re, ac, az, Ev, rf, Ew, rg, Ex, Ey, ad, Ez, EA, EB, EC, rh int32
	var ri, rj, rk, rl, rm, rn, ED, EE, gt, ro, rp, rq, rr, EF, EG, gu int32
	var rs, rt, jE, jF, ru, rv, rw, rx, ry, EH, rz, rA, EI, EJ, EK, jG int32
	var jH, rB, rC, rD, EL, jI, EM, rE, EN, EO, EP, EQ, cU, ER, ES, gv int32
	var rF, rG, rH, rI, rJ, rK, rL, bf, bg, rM, ET, gw, gx, gy, gz, gA int32
	var gB, rN, rO, jJ, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, rP int32
	var bK, bL, bM, rQ, rR, rS, rT, jK, rU, EU, rV, rW, EV, EW, EX, jL int32
	var jM, jN, jO, jP, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, r8, r9, sa, sb, EY, gC, EZ, E0, E1 int32
	var sc, aP, E2, sd, jQ, gD, E3, E4, E5, se, bh, E6, E7, sf, E8, E9 int32
	var sg, sh, si, sj, sk, gE, bN, sl, sm, sn, so, sp, sq, sr, ss, st int32
	var su, h, Fa, sv, Fb, sw, Fc, Fd, ae, Fe, Ff, Fg, Fh, sx, sy, sz int32
	var sA, sB, sC, sD, jR, Fi, Fj, Fk, gF, sE, sF, sG, sH, sI, sJ, Fl int32
	var Fm, Fn, Fo, Fp, Fq, Fr, eX, Fs, Ft, jS, t, sK, sL, sM, Fu, Fv int32
	var sN, sO, gG, sP, Fw, sQ, jT, sR, sS, eY, Fx, Fy, Fz, FA, jU, sT int32
	var sU, sV, FB, FC, FD, gH, sW, jV, sX, sY, sZ, jW, eZ, e0, s0, s1 int32
	var L, s2, s3, FE, jX, bO, e1, s4, FF, FG, cV, s5, s6, s7, s8, s9 int32
	var z, C, FH, ta, FI, tb, FJ, FK, af, FL, FM, FN, FO, tc, td, te int32
	var tf, tg, th, ti, FP, FQ, gI, tj, tk, tl, jY, FR, FS, gJ, tm, tn int32
	var FT, FU, bi, FV, to, FW, tp, FX, FY, aQ, e2, tq, tr, FZ, F0, jZ int32
	var j0, ts, tt, tu, tv, j1, e3, tw, tx, cW, ty, tz, f, bP, tA, tB int32
	var tC, F1, bj, F2, F3, gK, gL, tD, tE, j2, tF, tG, F4, gM, j3, F5 int32
	var cX, j, bk, k, j4, tH, gN, bl, tI, F6, u, tJ, F7, F8, bm, F9 int32
	var tK, Ga, tL, Gb, Gc, ag, tM, tN, tO, Gd, Ge, i, tP, j5, tQ, tR int32
	var tS, cY, tT, j6, tU, Gf, Gg, bn, Gh, tV, Gi, tW, Gj, Gk, ah, tX int32
	var tY, tZ, t0, Gl, Gm, v, t1, j7, t2, t3, t4, t5, Gn, Go, t6, t7 int32
	var gO, t8, Gp, t9, j8, ua, ub, e4, Gq, Gr, Gs, Gt, j9, uc, ud, Gu int32
	var Gv, Gw, gP, ue, ka, uf, ug, uh, kb, e5, e6, ui, uj, N, uk, ul int32
	var Gx, kc, bQ, e7, um, Gy, Gz, un, uo, up, uq, ur, D, A, GA, GB int32
	var bo, us, GC, ut, GD, uu, GE, GF, ai, uv, uw, ux, GG, GH, aA, uy int32
	var kd, uz, uA, uB, gQ, uC, GI, GJ, GK, GL, uD, uE, uF, uG, uH, uI int32
	var GM, GN, bp, GO, uJ, GP, uK, GQ, GR, x, uL, uM, uN, uO, uP, GS int32
	var GT, bq, GU, uQ, GV, uR, GW, GX, aj, uS, uT, uU, uV, GY, GZ, e8 int32
	var uW, ke, uX, uY, uZ, G2, G3, aB, u0, u1, u2, u3, u4, u5, u6, kf int32
	var G4, G7, G8, G9, u7, u8, u9, va, vb, vc, Ha, bR, vd, Hb, Hc, gR int32
	var ve, vf, vg, vh, bS, Hd, He, vi, vj, vk, vl, vm, vn, Hf, Hg, e9 int32
	var fa, vo, vp, kg, kh, vq, vr, bT, gS, fb, gT, aC, vs, vt, fc, vu int32
	var Hh, Hi, Hj, Hk, vv, vw, vx, vy, vz, vA, vB, vC, Hl, Hm, Hn, Ho int32
	var Hp, Hq, vD, Hr, vE, Hs, Ht, ak, vF, Hu, Hv, Hw, Hx, vG, vH, vI int32
	var vJ, vK, Hy, ki, Hz, vL, HA, HB, HC, HD, cZ, vM, HE, HF, gU, vN int32
	var vO, vP, vQ, c0, HG, HH, fd, vR, HI, HJ, o, vS, vT, vU, HK, HL int32
	var vV, vW, gV, vX, HM, vY, kj, vZ, v0, fe, HN, HO, HP, HQ, kk, v1 int32
	var v2, HR, HS, HT, gW, v3, kl, v4, v5, v6, km, ff, fg, v7, v8, O int32
	var v9, wa, HU, kn, br, fh, wb, HV, HW, wc, wd, we, wf, wg, aD, aR int32
	var wh, wi, wj, wk, HX, wl, HY, wm, HZ, H0, al, wn, H1, H2, H3, H4 int32
	var wo, wp, wq, wr, ws, wt, wu, H5, H6, gX, wv, ww, wx, wy, H7, H8 int32
	var gY, wz, wA, ko, kp, kq, am, an, wB, H9, Ia, gZ, g0, g1, g2, g3 int32
	var g4, kr, wC, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, wD, wE, wF, kC, kD, wG, wH, wI, wJ, wK int32
	var wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0 int32
	var Ib, w1, w2, Ic, Id, Ie, g5, g6, bU, bV, bW, fi, fj, w3, kE, kF int32
	var w4, aS, aT, aU, aV, w5, w6, w7, If, w8, w9, Ig, Ih, Ii, g7, xa int32
	var xb, xc, xd, g8, g9, ha, hb, hc, hd, he, hf, fk, fl, hg, xe, xf int32
	var xg, Ij, xh, xi, Ik, Il, Im, bX, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, bB, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, hh, kS, kT, c1, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, xz, xA, xB, xC, xD, xE, bY, k2, k3, k4, k5, k6, k7, k8, k9 int32
	var la, lb, lc, ld, le, lf, xF, fm, fn, fo, c2, lg, lh, aW, aX, c3 int32
	var xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, In, xS, xT, Io int32
	var Ip, Iq, aY, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6 int32
	var x7, li, lj, lk, x8, x9, ya, yb, yc, yd, c4, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, ye, lz, yf, yg, yh, lA, yi, Ir, lB, Is, fE int32
	var yj, yk, It, Iu, Iv, yl, aZ, Iw, ym, Ix, yn, Iy, Iz, ao, hv, yo int32
	var yp, yq, IA, IB, yr, aE, ys, lC, yt, yu, yv, IC, ID, IE, IF, yw int32
	var yx, lD, yy, yz, yA, yB, yC, yD, yE, c5, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, yF, yG, yH, yI, yJ, yK, yL int32
	var yM, yN, yO, yP, yQ, yR, fF, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int32
	var y1, y2, y3, lT, y4, y5, y6, y7, lU, y8, y9, lV, za, zb, zc, zd int32
	var IG, aF, IH, II, IJ, ap, ze, IK, zf, hw, IL, IM, IN, zg, bC, zh int32
	var IO, IP, zi, IQ, IR, zj, zk, zl, zm, zn, fG, aq, zo, zp, zq, zr int32
	var zs, IS, IT, hx, zt, zu, a0, zv, zw, hy, zx, zy, zz, zA, a1, zB int32
	var zC, zD, zE, zF, zG, zH, bD, zI, zJ, zK, zL, aG, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, bZ, b0, b1, a2, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, zM, zN, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, lW, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var zO, zP, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, zQ, zR, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, lX, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, zS, zT, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, zU, zV, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, cx, zW int32
	var zX, zY, zZ, z0, lY, lZ, l4, a3, z1, aH, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, z2, z3, fY, z4, z5, z6, z7 int32
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, dV, l5, dW, fZ, dX int32
	var dY, dZ, d0, d1, d2, d3, l6, d4, d5, Aj, Ak, Al, Am, An, Ao, Ap int32
	var Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF int32
	var AG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bs, Bv, Cf, Cs, CD, CG, CZ, DM, DP, D5, Eo, Er, EK, EX, Fp, FA
	_, _, _, _, _, _, _, _, _, _ = FD, Gt, Gw, Hp, HQ, HT, Ie, Ii, Im, Iq
	AH = m.G0
	b = AH - 448
	m.G0 = b
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l7 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l7 + 1
dX:
	l8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l8 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l8 + 1
dY:
	l9 = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[213])))
	iR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[214])))
	AJ = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, AI, iR, AJ)
	a = m.M
	if d6 == 0 {
		goto dZ
	}
	ma = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ma {
		aI = d6
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = ma + 1
	aI = d6
aN:
	AN = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[215])))
	AO = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	me = *(*int32)(unsafe.Add(a, uint32(AO)+72))
	if me == 0 {
		goto d0
	}
	AP = m.T0[me].(func(*base.Module, int32, int32) int32)(m, aI, md)
	a = m.M
	aJ = AP
d1:
	if aJ != 0 {
		goto d2
	}
	ar = 0
	lE = aI
	lF = ar
	lG = l1
	lH = 2262
	lI = ar
	lJ = l2
	lK = ar
	lL = ar
	lM = ar
	lN = ar
	lO = ar
	lP = ar
	lQ = ar
	lR = ar
aO:
	lS = 0
	h3 = lE
	h4 = lF
	h5 = lG
	h6 = lH
	h7 = lI
	h8 = lJ
	h9 = lK
	ia = lL
	ib = lM
	ic = lN
	id = lO
	ie = lP
	ig = lQ
	ih = lR
	ii = lS
	ij = lS
	ik = lS
d3:
	zQ = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < zQ {
		dm = h4
		dn = b
		do = h5
		dp = h6
		dq = h7
		dr = h8
		ds = h9
		dt = ia
		du = ib
		dv = ic
		dw = id
		dx = ie
		dy = ig
		dz = ih
		dA = ii
		dB = ij
		dC = ik
		goto t
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = zR
	if zR != 0 {
		dm = h4
		dn = b
		do = h5
		dp = h6
		dq = h7
		dr = h8
		ds = h9
		dt = ia
		du = ib
		dv = ic
		dw = id
		dx = ie
		dy = ig
		dz = ih
		dA = ii
		dB = ij
		dC = ik
		goto t
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	dm = h4
	dn = b
	do = h5
	dp = h6
	dq = h7
	dr = h8
	ds = h9
	dt = ia
	du = ib
	dv = ic
	dw = id
	dx = ie
	dy = ig
	dz = ih
	dA = ii
	dB = ij
	dC = ik
t:
	lX = 0
	if dC == lX {
		fH = dm
		fI = lX
		fJ = dn
		fK = do
		fL = dp
		fM = dq
		fN = dr
		fO = ds
		fP = dt
		fQ = du
		fR = dv
		fS = dw
		fT = dx
		fU = dy
		fV = dz
		fW = dA
		fX = dB
		goto L
	}
	dD = dm
	dE = lX
	dF = dn
	dG = do
	dH = dp
	dI = dq
	dJ = dr
	dK = ds
	dL = dt
	dM = du
	dN = dv
	dO = dw
	dP = dx
	dQ = dy
	dR = dz
	dS = dA
	dT = dB
	dU = dC
M:
	zS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < zS {
		fH = dD
		fI = dE
		fJ = dF
		fK = dG
		fL = dH
		fM = dI
		fN = dJ
		fO = dK
		fP = dL
		fQ = dM
		fR = dN
		fS = dO
		fT = dP
		fU = dQ
		fV = dR
		fW = dS
		fX = dT
		goto L
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = zT
	if zT != 0 {
		fH = dD
		fI = dE
		fJ = dF
		fK = dG
		fL = dH
		fM = dI
		fN = dJ
		fO = dK
		fP = dL
		fQ = dM
		fR = dN
		fS = dO
		fT = dP
		fU = dQ
		fV = dR
		fW = dS
		fX = dT
		goto L
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	fH = dD
	fI = dE
	fJ = dF
	fK = dG
	fL = dH
	fM = dI
	fN = dJ
	fO = dK
	fP = dL
	fQ = dM
	fR = dN
	fS = dO
	fT = dP
	fU = dQ
	fV = dR
	fW = dS
	fX = dT
L:
	if fX == 0 {
		iC = fH
		iD = fI
		iE = fJ
		iF = fK
		iG = fL
		iH = fM
		iI = fN
		iJ = fO
		iK = fP
		iL = fQ
		iM = fR
		iN = fS
		iO = fT
		iP = fU
		iQ = fV
		cx = fW
		goto N
	}
	il = fH
	im = fI
	in = fJ
	io = fK
	ip = fL
	iq = fM
	ir = fN
	is = fO
	it = fP
	iu = fQ
	iv = fR
	iw = fS
	ix = fT
	iy = fU
	iz = fV
	iA = fW
	iB = fX
d4:
	zU = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < zU {
		iC = il
		iD = im
		iE = in
		iF = io
		iG = ip
		iH = iq
		iI = ir
		iJ = is
		iK = it
		iL = iu
		iM = iv
		iN = iw
		iO = ix
		iP = iy
		iQ = iz
		cx = iA
		goto N
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = zV
	if zV != 0 {
		iC = il
		iD = im
		iE = in
		iF = io
		iG = ip
		iH = iq
		iI = ir
		iJ = is
		iK = it
		iL = iu
		iM = iv
		iN = iw
		iO = ix
		iP = iy
		iQ = iz
		cx = iA
		goto N
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	iC = il
	iD = im
	iE = in
	iF = io
	iG = ip
	iH = iq
	iI = ir
	iJ = is
	iK = it
	iL = iu
	iM = iv
	iN = iw
	iO = ix
	iP = iy
	iQ = iz
	cx = iA
N:
	if cx == 0 {
		goto O
	}
	zW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < zW {
		goto O
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = zX
	if zX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
O:
	cy = iI
	cz = iD
	cA = iE
	cB = iC
	cC = iM
	cD = iF
	cE = iG
	cF = iJ
	cG = iK
	cH = iN
	cI = iO
	cJ = iP
	cK = iQ
	cL = iH
	cM = iL
i:
	z2 = m.G1
	Fn11252(m, z2+726, cE, z2+2891)
	a = m.M
	z3 = cy
	fY = cz
	z4 = cA
	z5 = cB
	z6 = cC
	z7 = cD
	z8 = cF
	z9 = cG
	Aa = cH
	Ab = cI
	Ac = cJ
	Ad = cK
	Ae = 0
	Af = cL
	Ag = cM
d5:
	if fY == 0 {
		goto P
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Ah {
		goto P
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Ai
	if Ai != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
P:
	dV = z5
	l5 = z4
	dW = z7
	fZ = z3
	dX = z8
	dY = z9
	dZ = Ag
	d0 = Aa
	d1 = Ab
	d2 = Ac
	d3 = Ad
	l6 = Ae
	d4 = Af
	d5 = z6
aP:
	if d4 == 0 {
		goto Q
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Aj {
		goto Q
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Ak
	if Ak != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Q:
	if dX == 0 {
		goto R
	}
	Al = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Al {
		goto R
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Am
	if Am != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
R:
	if dY == 0 {
		goto S
	}
	An = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < An {
		goto S
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Ao
	if Ao != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
S:
	if dV == 0 {
		goto T
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Ap {
		goto T
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Aq
	if Aq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
T:
	if dZ == 0 {
		goto U
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Ar {
		goto U
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = As
	if As != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
U:
	if d5 == 0 {
		goto V
	}
	At = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < At {
		goto V
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Au
	if Au != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
V:
	if d0 == 0 {
		goto W
	}
	Av = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Av {
		goto W
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Aw
	if Aw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
W:
	if d1 == 0 {
		goto X
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Ax {
		goto X
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Ay
	if Ay != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
X:
	if d2 == 0 {
		goto Y
	}
	Az = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Az {
		goto Y
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = AA
	if AA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
Y:
	if d3 == 0 {
		goto Z
	}
	AB = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < AB {
		goto Z
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = AC
	if AC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Z:
	if dW == 0 {
		goto aa
	}
	AD = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < AD {
		goto aa
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = AE
	if AE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aa:
	AF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < AF {
		goto aQ
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = AG
	if AG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aQ:
	m.G0 = l5 + 448
	return l6
aR:
	aH = 0
	cy = l2
	cz = aH
	cA = b
	cB = aH
	cC = aH
	cD = l1
	cE = 2262
	cF = aH
	cG = aH
	cH = aH
	cI = aH
	cJ = aH
	cK = z1
	cL = aH
	cM = aH
	goto i
aS:
	z1 = 0
	goto aR
dZ:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto d6
	}
	AK = m.G17
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	AM = m.Env.PyErr_GivenExceptionMatches(m, mb, AL)
	a = m.M
	if AM == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	mc = Fn11271(m, iR)
	a = m.M
	if mc == 0 {
		goto aS
	}
	aI = mc
	goto aN
d0:
	AQ = m.Env.PyObject_GetAttr(m, aI, md)
	a = m.M
	aJ = AQ
	goto d1
ab:
	a3 = 0
	cy = l2
	cz = a3
	cA = b
	cB = a3
	cC = a3
	cD = g
	cE = lY
	cF = a3
	cG = a3
	cH = a3
	cI = a3
	cJ = lZ
	cK = l4
	cL = a3
	cM = a3
	goto i
aT:
	lY = zZ
	lZ = z0
	l4 = 0
	goto ab
aU:
	zZ = 2263
	z0 = zY
	goto aT
j:
	if c6 == 0 {
		dm = c7
		dn = b
		do = g
		dp = c8
		dq = c9
		dr = da
		ds = db
		dt = dc
		du = dd
		dv = de
		dw = df
		dx = dg
		dy = dh
		dz = di
		dA = dj
		dB = dk
		dC = dl
		goto t
	}
	h3 = c6
	h4 = c7
	h5 = g
	h6 = c8
	h7 = c9
	h8 = da
	h9 = db
	ia = dc
	ib = dd
	ic = de
	id = df
	ie = dg
	ig = dh
	ih = di
	ii = dj
	ij = dk
	ik = dl
	goto d3
k:
	zO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < zO {
		c6 = cg
		c7 = ch
		c8 = cj
		c9 = ck
		da = cl
		db = cm
		dc = cn
		dd = co
		de = cp
		df = cq
		dg = cr
		dh = cs
		di = ct
		dj = cu
		dk = cv
		dl = cw
		goto j
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = zP
	if zP != 0 {
		c6 = cg
		c7 = ch
		c8 = cj
		c9 = ck
		da = cl
		db = cm
		dc = cn
		dd = co
		de = cp
		df = cq
		dg = cr
		dh = cs
		di = ct
		dj = cu
		dk = cv
		dl = cw
		goto j
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	c6 = cg
	c7 = ch
	c8 = cj
	c9 = ck
	da = cl
	db = cm
	dc = cn
	dd = co
	de = cp
	df = cq
	dg = cr
	dh = cs
	di = ct
	dj = cu
	dk = cv
	dl = cw
	goto j
ac:
	lW = 0
	if hP == lW {
		c6 = hN
		c7 = hO
		c8 = hQ
		c9 = hR
		da = hS
		db = hT
		dc = hU
		dd = hV
		de = hW
		df = hX
		dg = hY
		dh = hZ
		di = h0
		dj = h1
		dk = h2
		dl = lW
		goto j
	}
	cg = hN
	ch = hO
	ci = hP
	cj = hQ
	ck = hR
	cl = hS
	cm = hT
	cn = hU
	co = hV
	cp = hW
	cq = hX
	cr = hY
	cs = hZ
	ct = h0
	cu = h1
	cv = h2
	cw = lW
	goto k
d:
	zM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < zM {
		goto aV
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = zN
	if zN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aV:
	hN = b0
	hO = b1
	hP = b2
	hQ = b3
	hR = b4
	hS = b5
	hT = b6
	hU = b7
	hV = b8
	hW = b9
	hX = ca
	hY = cb
	hZ = cc
	h0 = cd
	h1 = cf
	h2 = ce
	goto ac
ad:
	bZ = 0
	if hA == bZ {
		hN = bZ
		hO = hz
		hP = hB
		hQ = hC
		hR = hD
		hS = hE
		hT = hF
		hU = hG
		hV = hH
		hW = hI
		hX = hJ
		hY = hK
		hZ = hL
		h0 = hM
		h1 = bZ
		h2 = bZ
		goto ac
	}
	b0 = bZ
	b1 = hz
	a2 = hA
	b2 = hB
	b3 = hC
	b4 = hD
	b5 = hE
	b6 = hF
	b7 = hG
	b8 = hH
	b9 = hI
	ca = hJ
	cb = hK
	cc = hL
	cd = hM
	ce = bZ
	cf = bZ
	goto d
aW:
	aG = 0
	hz = aG
	hA = zJ
	hB = zK
	hC = zL
	hD = aG
	hE = l2
	hF = aG
	hG = aG
	hH = aG
	hI = aG
	hJ = aG
	hK = aG
	hL = aG
	hM = aG
	goto ad
aX:
	lY = 2265
	lZ = 0
	l4 = zI
	goto ab
aY:
	zI = 0
	goto aX
aZ:
	bD = 0
	il = bD
	im = zC
	in = b
	io = g
	ip = zD
	iq = zE
	ir = l2
	is = zF
	it = zG
	iu = bD
	iv = bD
	iw = bD
	ix = bD
	iy = bD
	iz = bD
	iA = bD
	iB = zH
	goto d4
a0:
	zB = 0
	zC = aF
	zD = 2266
	zE = zf
	zF = zB
	zG = zB
	zH = ap
	goto aZ
u:
	zx = m.G5
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	if 1073741823 < zy {
		zA = zx
		goto d7
	}
	zz = m.G5
	*(*int32)(unsafe.Add(a, uint32(zz))) = zy + 1
	zA = zz
d7:
	a1 = 0
	z3 = l2
	fY = hy
	z4 = b
	z5 = a1
	z6 = a1
	z7 = g
	z8 = a1
	z9 = a1
	Aa = a1
	Ab = a1
	Ac = lA
	Ad = a1
	Ae = zA
	Af = a1
	Ag = a1
	goto d5
a1:
	y5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y5 {
		goto a2
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = y6
	if y6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	if y4 == 0 {
		goto d8
	}
	y7 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[216])))
	y8 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741824 <= y8 {
		aF = lU
		goto a3
	}
	zb = lU
	zc = y8
	zd = y7 + 964564
d9:
	*(*int32)(unsafe.Add(a, uint32(zb))) = zc + 1
	IG = *(*int32)(unsafe.Add(a, uint32(zd)))
	aF = IG
a3:
	IH = m.G5
	if aF != IH {
		ap = aF
		goto ea
	}
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[217])))
	ap = IJ
ea:
	ze = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ze {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ze + 1
eb:
	IK = m.G1
	zf = 0
	hw = m.Env.PyObject_Repr(m, g)
	a = m.M
	if hw == zf {
		goto a0
	}
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[218])))
	IM = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	IN = m.G11
	if IM == IN {
		bC = hw
		goto ec
	}
	zg = Fn11487(m, hw, IL)
	a = m.M
	if zg == 0 {
		goto a0
	}
	bC = zg
ec:
	zh = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = IP
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ap
	zi = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	IQ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	IR = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	zj = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	zk = 25
	zl = 31
	zm = 2
	zn = 7
	fG = Fn11488(m, b+416, 4, IQ+IR+23, zj<<(uint(zk)%32)>>(uint(zl)%32)+int32(uint32(zj)>>(uint(zm)%32))&zn|(zi<<(uint(zk)%32)>>(uint(zl)%32)+int32(uint32(zi)>>(uint(zm)%32))&zn))
	a = m.M
	if fG != 0 {
		goto ed
	}
	aq = 0
	dD = aq
	dE = aF
	dF = b
	dG = g
	dH = 2266
	dI = aq
	dJ = l2
	dK = aq
	dL = aq
	dM = aq
	dN = aq
	dO = aq
	dP = aq
	dQ = aq
	dR = aq
	dS = aq
	dT = ap
	dU = bC
	goto M
a4:
	lT = 0
	hN = lT
	hO = yS
	hP = yT
	hQ = yU
	hR = yV
	hS = l2
	hT = yW
	hU = yX
	hV = yY
	hW = yZ
	hX = y0
	hY = y1
	hZ = y2
	h0 = y3
	h1 = lT
	h2 = lT
	goto ac
a5:
	fF = 0
	yS = yL
	yT = yM
	yU = yN
	yV = yO
	yW = yP
	yX = yQ
	yY = yR
	yZ = fF
	y0 = fF
	y1 = fF
	y2 = fF
	y3 = fF
	goto a4
a6:
	yL = yF
	yM = yG
	yN = yH
	yO = yI
	yP = yJ
	yQ = yK
	yR = 0
	goto a5
d2:
	mf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mf {
		goto a7
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mg
	if mg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	AR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	AS = m.G28
	if AR == AS {
		goto ee
	}
	cN = 0
	d7 = aJ
	ml = b + 420
	mm = -2147483647
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cN
	g = Fn11261(m, d7, ml, mm)
	a = m.M
	if cN == 0 {
		goto ae
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mn {
		goto ae
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mo
	if mo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ae:
	mp = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mp {
		goto a8
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = mq
	if mq != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a8:
	f0 = 0
	if g == f0 {
		z1 = f0
		goto aR
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < mr {
		goto a9
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ms
	if ms != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a9:
	AT = m.G5
	AU = m.G24
	AV = m.G23
	iU = base.B2i32(l3 == AV) | (base.B2i32(l3 == AU) | base.B2i32(l3 == AT))
	if iU != 1 {
		goto eg
	}
	AW = m.G23
	mv = base.B2i32(l3 == AW)
eh:
	if mv == 0 {
		goto ba
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < mw {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mw + 1
ei:
	AX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	AY = m.G28
	if AX == AY {
		goto ej
	}
	bE = l3
	f1 = b + 420
	a4 = 0
	f2 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = a4
	as = Fn11261(m, bE, f1, f2)
	a = m.M
	if a4 == 0 {
		goto ag
	}
	mB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mB {
		goto ag
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mC
	if mC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	mD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mD {
		goto bb
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mE
	if mE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bb:
	iX = 0
	if as == iX {
		zY = iX
		goto aU
	}
	AZ = m.G23
	if as == AZ {
		goto bc
	}
	A0 = m.G24
	if as == A0 {
		goto bc
	}
	A1 = m.G5
	if as != A1 {
		goto ek
	}
bc:
	A2 = m.G23
	mH = base.B2i32(as == A2)
el:
	mI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mI {
		goto bd
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mJ
	if mJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bd:
	if mH != 0 {
		goto ba
	}
	A3 = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[221])))
	A4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(A4)+72))
	if mL == 0 {
		goto em
	}
	A5 = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, l0, mK)
	a = m.M
	P = A5
en:
	if P != 0 {
		goto eo
	}
	zZ = 2264
	z0 = iX
	goto aT
ee:
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < mh {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = mh + 1
ep:
	mi = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < mi {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = mi + 1
eq:
	mj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mj {
		goto be
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mk
	if mk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	cN = iT
	d7 = iS
	ml = b + 416
	mm = 2
	goto ef
eg:
	mt = 0
	mu = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if mu < mt {
		zY = mt
		goto aU
	}
	mv = mu
	goto eh
bf:
	c5 = 0
	lE = yy
	lF = yz
	lG = g
	lH = yA
	lI = yB
	lJ = yC
	lK = yD
	lL = yE
	lM = c5
	lN = c5
	lO = c5
	lP = c5
	lQ = c5
	lR = c5
	goto aO
bg:
	yg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < yg {
		goto bh
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = yh
	if yh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bh:
	lA = 0
	if yf == lA {
		hy = lA
		goto u
	}
	yi = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[213])))
	lB = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[214])))
	Is = *(*int32)(unsafe.Add(a, uint32(lB)+12))
	fE = m.Env.X_PyDict_GetItem_KnownHash(m, Ir, lB, Is)
	a = m.M
	if fE == 0 {
		goto er
	}
	yj = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < yj {
		aZ = fE
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = yj + 1
	aZ = fE
bi:
	Iw = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[216])))
	Ix = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(Ix)+72))
	if yn == 0 {
		goto es
	}
	Iy = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, aZ, ym)
	a = m.M
	ao = Iy
et:
	if ao != 0 {
		goto eu
	}
	hv = 0
	yy = aZ
	yz = hv
	yA = 2265
	yB = hv
	yC = l2
	yD = hv
	yE = hv
	goto bf
ba:
	mO = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[213])))
	iY = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[214])))
	Bc = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	ea = m.Env.X_PyDict_GetItem_KnownHash(m, Bb, iY, Bc)
	a = m.M
	if ea == 0 {
		goto ev
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mP {
		aK = ea
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = mP + 1
	aK = ea
bj:
	Bg = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[216])))
	Bh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(Bh)+72))
	if mT == 0 {
		goto ew
	}
	Bi = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, aK, mS)
	a = m.M
	Q = Bi
ex:
	if Q != 0 {
		goto ey
	}
	f3 = 0
	nk = f3
	nl = aK
	nm = 2268
	nn = f3
	no = f3
	np = f3
ez:
	at = 0
	cg = nk
	ch = at
	ci = nl
	cj = nm
	ck = at
	cl = l2
	cm = at
	cn = at
	co = at
	cp = at
	cq = at
	cr = at
	cs = at
	ct = at
	cu = nn
	cv = no
	cw = np
	goto k
ej:
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mx {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mx + 1
eA:
	my = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < my {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = my + 1
eB:
	iV = 2
	iW = b + 416
	mz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < mz {
		bE = d8
		f1 = iW
		a4 = d9
		f2 = iV
		goto af
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = mA
	if mA != 0 {
		bE = d8
		f1 = iW
		a4 = d9
		f2 = iV
		goto af
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	bE = d8
	f1 = iW
	a4 = d9
	f2 = iV
	goto af
ek:
	mF = 0
	mG = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if mF <= mG {
		mH = mG
		goto el
	}
	zJ = as
	zK = mF
	zL = 2263
	goto aW
em:
	A6 = m.Env.PyObject_GetAttr(m, l0, mK)
	a = m.M
	P = A6
	goto en
eo:
	A7 = m.G23
	if P == A7 {
		goto bk
	}
	A8 = m.G24
	if P == A8 {
		goto bk
	}
	A9 = m.G5
	if P != A9 {
		goto eC
	}
bk:
	Ba = m.G23
	yf = base.B2i32(P == Ba)
	goto bg
eC:
	mM = 0
	mN = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if mM <= mN {
		yf = mN
		goto bg
	}
	zJ = P
	zK = mM
	zL = 2264
	goto aW
ah:
	lY = 2268
	lZ = 0
	l4 = lz
	goto ab
ev:
	mQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mQ == 0 {
		goto eD
	}
	Bd = m.G17
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	Bf = m.Env.PyErr_GivenExceptionMatches(m, mQ, Be)
	a = m.M
	if Bf == 0 {
		lz = f0
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	mR = Fn11271(m, iY)
	a = m.M
	if mR == 0 {
		lz = f0
		goto ah
	}
	aK = mR
	goto bj
ew:
	Bj = m.Env.PyObject_GetAttr(m, aK, mS)
	a = m.M
	Q = Bj
	goto ex
l:
	ye = 0
	b0 = fp
	b1 = fq
	a2 = fr
	b2 = fs
	b3 = ft
	b4 = fu
	b5 = fv
	b6 = fw
	b7 = fx
	b8 = fy
	b9 = fz
	ca = fA
	cb = fB
	cc = fC
	cd = fD
	ce = ye
	cf = ye
	goto d
ai:
	fp = 0
	fq = ll
	fr = lm
	fs = ln
	ft = lo
	fu = lp
	fv = lq
	fw = lr
	fx = ls
	fy = lt
	fz = lu
	fA = lv
	fB = lw
	fC = lx
	fD = ly
	goto l
v:
	ll = hi
	lm = hj
	ln = 0
	lo = hk
	lp = hl
	lq = hm
	lr = hn
	ls = ho
	lt = hp
	lu = hq
	lv = hr
	lw = hs
	lx = ht
	ly = hu
	goto ai
bl:
	c4 = 0
	hi = x8
	hj = x9
	hk = ya
	hl = yb
	hm = l2
	hn = yc
	ho = yd
	hp = c4
	hq = c4
	hr = c4
	hs = c4
	ht = c4
	hu = c4
	goto v
aj:
	lk = 0
	x8 = lk
	x9 = q
	ya = li
	yb = lj
	yc = lk
	yd = lk
	goto bl
bm:
	x7 = 0
	dm = xU
	dn = b
	do = g
	dp = xV
	dq = xW
	dr = xX
	ds = xY
	dt = xZ
	du = x0
	dv = x1
	dw = x2
	dx = x3
	dy = x4
	dz = x5
	dA = x7
	dB = x7
	dC = x6
	goto t
bn:
	xQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < xQ {
		goto bo
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = xR
	if xR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bo:
	In = Fn11413(m)
	a = m.M
	if In != 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = xP
	xS = m.G1
	if bF != 0 {
		goto eF
	}
	xT = 21592
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = xS + xT
	Io = m.G35
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	Iq = m.Env.PyErr_Format(m, Ip, xS+44210, b+400)
	a = m.M
eE:
	aY = 0
	xU = aY
	xV = 2268
	xW = 0
	xX = l2
	xY = aY
	xZ = aY
	x0 = aY
	x1 = aY
	x2 = aY
	x3 = aY
	x4 = aY
	x5 = aY
	x6 = bF
	goto bm
m:
	nv = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[213])))
	i5 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[214])))
	BA = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	ef = m.Env.X_PyDict_GetItem_KnownHash(m, Bz, i5, BA)
	a = m.M
	if ef == 0 {
		goto eH
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nw {
		aL = ef
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nw + 1
	aL = ef
bp:
	BE = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[216])))
	BF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(BF)+72))
	if nA == 0 {
		goto eI
	}
	BG = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, aL, nz)
	a = m.M
	R = BG
eJ:
	if R != 0 {
		goto eK
	}
	S = 0
	dD = S
	dE = S
	dF = b
	dG = g
	dH = 2269
	dI = e
	dJ = l2
	dK = c
	dL = S
	dM = S
	dN = S
	dO = S
	dP = S
	dQ = S
	dR = S
	dS = S
	dT = S
	dU = aL
	goto M
bq:
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
	c = nt
	e = nu
	goto m
eL:
	nq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nq {
		c = ee
		e = bF
		goto m
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nr
	if nr != 0 {
		c = ee
		e = bF
		goto m
	}
	ns = E
	nt = ee
	nu = bF
	goto bq
ey:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mU {
		goto br
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mV
	if mV != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
br:
	mW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mW {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mW + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Q
	f4 = 0
	q = m.Env.PyObject_VectorcallMethod(m, Bl, b+416, int32(-2147483646), f4)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mX {
		goto ak
	}
	iZ = mX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iZ
	if iZ != 0 {
		mZ = iZ
		goto eN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mY {
		goto ak
	}
	mZ = mY
eN:
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m0
	if m0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if q == 0 {
		lz = f4
		goto ah
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Bm = m.G29
	if m1 == Bm {
		goto eO
	}
	Bn = m.G12
	if m1 != Bn {
		goto eP
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if m2 != 2 {
		eb = m2
		goto bs
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < m4 {
		m5 = m3
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = m4 + 1
	Bo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m5 = Bo
eQ:
	i0 = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if m6 <= 1073741823 {
		nd = m6
		i3 = i0
		ne = f5
		goto bt
	}
	ec = i0
	ed = f5
bu:
	nf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nf {
		c = ec
		e = ed
		goto m
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ng
	if ng == 0 {
		ns = q
		nt = ec
		nu = ed
		goto bq
	}
	c = ec
	e = ed
	goto m
eR:
	nh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nh {
		goto bv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ni
	if ni != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bv:
	Bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(Bw)+112))
	bF = m.T0[i4].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bF != 0 {
		goto eS
	}
	xP = 0
	goto bn
bw:
	li = 2268
	lj = 0
	goto aj
eP:
	E = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if E != 0 {
		goto eR
	}
	goto bw
bt:
	*(*int32)(unsafe.Add(a, uint32(i3))) = nd + 1
	ec = i3
	ed = ne
	goto bu
eT:
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nb {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = nb + 1
eU:
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	nc = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741824 <= nc {
		ec = i2
		ed = f6
		goto bu
	}
	nd = nc
	i3 = i2
	ne = f6
	goto bt
bs:
	if eb < 3 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 2
	Bp = m.G1
	Bq = m.G35
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = m.Env.PyErr_Format(m, Br, Bp+102482, b+368)
	a = m.M
	goto bw
eO:
	m7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if m7 == 2 {
		goto eT
	}
	eb = m7
	goto bs
eV:
	i1 = 0
	m8 = 2268
	if eb < i1 {
		li = m8
		lj = i1
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eb
	m9 = m.G1
	if eb == 1 {
		goto eW
	}
	na = 21592
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m9 + na
	Bt = m.G35
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = m.Env.PyErr_Format(m, Bu, m9+44210, b+384)
	a = m.M
	li = m8
	lj = i1
	goto aj
eW:
	na = 102944
	goto eX
eS:
	ee = m.T0[i4].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ee == 0 {
		xP = 1
		goto bn
	}
	nj = 0
	Bx = m.T0[i4].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	By = Fn11412(m, Bx, 2)
	a = m.M
	if nj <= By {
		goto eL
	}
	nk = ee
	nl = E
	nm = 2268
	nn = nj
	no = 0
	np = bF
	goto ez
bx:
	xO = 0
	cy = l2
	cz = xO
	cA = b
	cB = xG
	cC = xH
	cD = g
	cE = xI
	cF = c
	cG = xO
	cH = xJ
	cI = xK
	cJ = xL
	cK = xM
	cL = e
	cM = xN
	goto i
b:
	c3 = 0
	xG = c3
	xH = c3
	xI = aW
	xJ = c3
	xK = c3
	xL = c3
	xM = aX
	xN = c3
	goto bx
al:
	aW = 2269
	aX = lh
	goto b
eH:
	nx = m.Env.PyErr_Occurred(m)
	a = m.M
	if nx == 0 {
		goto eY
	}
	BB = m.G17
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	BD = m.Env.PyErr_GivenExceptionMatches(m, nx, BC)
	a = m.M
	if BD == 0 {
		lh = f4
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	ny = Fn11271(m, i5)
	a = m.M
	if ny == 0 {
		lh = f4
		goto al
	}
	aL = ny
	goto bp
eI:
	BH = m.Env.PyObject_GetAttr(m, aL, nz)
	a = m.M
	R = BH
	goto eJ
eK:
	nB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nB {
		goto by
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nC
	if nC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
by:
	nD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nD {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nD + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = R
	cO = 0
	au = m.Env.PyObject_VectorcallMethod(m, BJ, b+416, int32(-2147483646), cO)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nE {
		goto am
	}
	i6 = nE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i6
	if i6 != 0 {
		nG = i6
		goto e0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nF {
		goto am
	}
	nG = nF
e0:
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nH
	if nH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	if au == 0 {
		lh = cO
		goto al
	}
	BK = m.G23
	if au == BK {
		goto bz
	}
	BL = m.G24
	if au == BL {
		goto bz
	}
	BM = m.G5
	if au != BM {
		goto e1
	}
bz:
	BN = m.G23
	nK = base.B2i32(au == BN)
e2:
	nL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nL {
		goto bA
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nM
	if nM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bA:
	if nK == 0 {
		goto e3
	}
	nN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[213])))
	i7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[214])))
	BP = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, BO, i7, BP)
	a = m.M
	if eg == 0 {
		goto e4
	}
	nO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nO {
		aM = eg
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = nO + 1
	aM = eg
bB:
	BT = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[216])))
	BU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(BU)+72))
	if nS == 0 {
		goto e5
	}
	BV = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, aM, nR)
	a = m.M
	T = BV
e6:
	if T != 0 {
		goto e7
	}
	a6 = 0
	lE = aM
	lF = a6
	lG = g
	lH = 2270
	lI = e
	lJ = l2
	lK = c
	lL = a6
	lM = a6
	lN = a6
	lO = a6
	lP = a6
	lQ = a6
	lR = a6
	goto aO
an:
	aW = 2270
	aX = lg
	goto b
n:
	c2 = 0
	cy = l2
	cz = c2
	cA = b
	cB = c2
	cC = c2
	cD = g
	cE = fm
	cF = c
	cG = d
	cH = c2
	cI = c2
	cJ = fn
	cK = fo
	cL = e
	cM = c2
	goto i
bC:
	fm = 2271
	fn = 0
	fo = xF
	goto n
ao:
	cg = k2
	ch = k3
	ci = k4
	cj = k5
	ck = e
	cl = l2
	cm = c
	cn = k6
	co = k7
	cp = k8
	cq = k9
	cr = la
	cs = lb
	ct = lc
	cu = ld
	cv = le
	cw = lf
	goto k
bD:
	bY = 0
	k2 = xz
	k3 = bY
	k4 = xA
	k5 = xB
	k6 = d
	k7 = bY
	k8 = bY
	k9 = bY
	la = bY
	lb = bY
	lc = bY
	ld = xC
	le = xD
	lf = xE
	goto ao
bE:
	fm = 2274
	fn = 0
	fo = cP
	goto n
bF:
	x8 = jQ
	x9 = aP
	ya = sd
	yb = e
	yc = c
	yd = d
	goto bl
ap:
	cy = h
	cz = 0
	cA = b
	cB = kU
	cC = kV
	cD = g
	cE = kW
	cF = c
	cG = d
	cH = kX
	cI = kY
	cJ = kZ
	cK = k0
	cL = e
	cM = k1
	goto i
aq:
	c1 = 0
	kU = c1
	kV = c1
	kW = kS
	kX = c1
	kY = c1
	kZ = c1
	k0 = kT
	k1 = c1
	goto ap
bG:
	hh = 0
	xU = xu
	xV = xv
	xW = e
	xX = h
	xY = c
	xZ = d
	x0 = xw
	x1 = xx
	x2 = hh
	x3 = hh
	x4 = hh
	x5 = hh
	x6 = xy
	goto bm
bH:
	dD = xj
	dE = 0
	dF = b
	dG = g
	dH = xk
	dI = e
	dJ = h
	dK = c
	dL = d
	dM = xl
	dN = xm
	dO = xn
	dP = xo
	dQ = xp
	dR = xq
	dS = xr
	dT = xs
	dU = xt
	goto M
ar:
	bB = 0
	xj = bB
	xk = kQ
	xl = bB
	xm = bB
	xn = bB
	xo = bB
	xp = bB
	xq = bB
	xr = kR
	xs = bB
	xt = t
	goto bH
as:
	hz = kG
	hA = kH
	hB = kI
	hC = kJ
	hD = e
	hE = h
	hF = c
	hG = d
	hH = kK
	hI = kL
	hJ = kM
	hK = kN
	hL = kO
	hM = kP
	goto ad
bI:
	xf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < xf {
		goto bJ
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = xg
	if xg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bJ:
	Ij = Fn11413(m)
	a = m.M
	if Ij != 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = xe
	xh = m.G1
	if bO != 0 {
		goto e9
	}
	xi = 21592
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = xh + xi
	Ik = m.G35
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	Im = m.Env.PyErr_Format(m, Il, xh+44210, b+352)
	a = m.M
e8:
	bX = 0
	kG = bX
	kH = bO
	kI = 0
	kJ = 2279
	kK = bX
	kL = bX
	kM = bX
	kN = bX
	kO = bX
	kP = bX
	goto as
o:
	hg = 0
	kU = z
	kV = hg
	kW = fk
	kX = hg
	kY = hg
	kZ = hg
	k0 = fl
	k1 = C
	goto ap
w:
	cg = g8
	ch = j
	ci = f
	cj = g9
	ck = e
	cl = h
	cm = c
	cn = d
	co = k
	cp = f
	cq = u
	cr = ha
	cs = hb
	ct = hc
	cu = hd
	cv = he
	cw = hf
	goto k
bK:
	g8 = 0
	g9 = tU
	ha = i
	hb = bk
	hc = bl
	hd = xb
	he = xc
	hf = xd
	goto w
bL:
	xa = 0
	xb = cY
	xc = xa
	xd = xa
	goto bK
x:
	xb = g7
	xc = 0
	xd = v
	goto bK
bM:
	w6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < w6 {
		goto bN
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = w7
	if w7 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bN:
	If = Fn11413(m)
	a = m.M
	if If != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = w5
	w8 = m.G1
	if bQ != 0 {
		goto fc
	}
	w9 = 21592
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = w8 + w9
	Ig = m.G35
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	Ii = m.Env.PyErr_Format(m, Ih, w8+44210, b+304)
	a = m.M
fb:
	kG = j
	kH = bQ
	kI = f
	kJ = 2288
	kK = k
	kL = f
	kM = u
	kN = i
	kO = bk
	kP = bl
	goto as
c:
	g8 = 0
	g9 = aS
	ha = i
	hb = D
	hc = A
	hd = aT
	he = aU
	hf = aV
	goto w
at:
	w4 = 0
	aS = kE
	aT = kF
	aU = w4
	aV = w4
	goto c
bO:
	b0 = x
	b1 = j
	a2 = x
	b2 = f
	b3 = uO
	b4 = e
	b5 = h
	b6 = c
	b7 = d
	b8 = k
	b9 = f
	ca = u
	cb = i
	cc = D
	cd = A
	ce = 0
	cf = uP
	goto d
p:
	w3 = 0
	aS = fi
	aT = w3
	aU = fj
	aV = w3
	goto c
e:
	aS = bU
	aT = bV
	aU = 0
	aV = bW
	goto c
y:
	kG = j
	kH = g5
	kI = f
	kJ = g6
	kK = k
	kL = f
	kM = u
	kN = i
	kO = D
	kP = A
	goto as
bP:
	wY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < wY {
		goto bQ
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = wZ
	if wZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bQ:
	w0 = 2299
	Ib = Fn11413(m)
	a = m.M
	if Ib != 0 {
		g5 = br
		g6 = w0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wX
	w1 = m.G1
	if br != 0 {
		goto fe
	}
	w2 = 21592
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w1 + w2
	Ic = m.G35
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	Ie = m.Env.PyErr_Format(m, Id, w1+44210, b+256)
	a = m.M
	g5 = br
	g6 = w0
	goto y
bR:
	cg = wL
	ch = wM
	ci = f
	cj = wN
	ck = e
	cl = h
	cm = c
	cn = d
	co = wO
	cp = wP
	cq = wQ
	cr = wR
	cs = wS
	ct = wT
	cu = wU
	cv = wV
	cw = wW
	goto k
bS:
	wL = 0
	wM = aD
	wN = wH
	wO = aR
	wP = f
	wQ = u
	wR = i
	wS = D
	wT = A
	wU = wI
	wV = wJ
	wW = wK
	goto bR
au:
	wG = 0
	wH = kC
	wI = kD
	wJ = wG
	wK = wG
	goto bS
f:
	wD = m.G5
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < wE {
		dV = bs
		l5 = b
		dW = g
		fZ = bt
		dX = c
		dY = bu
		dZ = bv
		d0 = bw
		d1 = bx
		d2 = by
		d3 = bz
		l6 = wD
		d4 = e
		d5 = bA
		goto aP
	}
	wF = m.G5
	*(*int32)(unsafe.Add(a, uint32(wF))) = wE + 1
	dV = bs
	l5 = b
	dW = g
	fZ = bt
	dX = c
	dY = bu
	dZ = bv
	d0 = bw
	d1 = bx
	d2 = by
	d3 = bz
	l6 = wF
	d4 = e
	d5 = bA
	goto aP
av:
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
	bs = ks
	bt = ku
	bu = kv
	bv = kw
	bw = kx
	bx = ky
	by = kz
	bz = kA
	bA = kB
	goto f
bT:
	if sb == 0 {
		goto fg
	}
	EY = m.G1
	gC = m.Env.PyObject_Str(m, l2)
	a = m.M
	if gC == 0 {
		goto bE
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[218])))
	E0 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	E1 = m.G11
	if E0 == E1 {
		aP = gC
		goto fh
	}
	sc = Fn11487(m, gC, EZ)
	a = m.M
	if sc == 0 {
		goto bE
	}
	aP = sc
fh:
	E2 = m.G1
	sd = 2274
	jQ = 0
	gD = m.Env.PyObject_Str(m, c)
	a = m.M
	if gD == jQ {
		goto bF
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[218])))
	E4 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	E5 = m.G11
	if E4 == E5 {
		bh = gD
		goto fi
	}
	se = Fn11487(m, gD, E3)
	a = m.M
	if se == 0 {
		goto bF
	}
	bh = se
fi:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = E7
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aP
	sf = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bh
	E8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	E9 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	sh = 25
	si = 31
	sj = 2
	sk = 7
	gE = Fn11488(m, b+436, 3, E8+E9+1, sg<<(uint(sh)%32)>>(uint(si)%32)+int32(uint32(sg)>>(uint(sj)%32))&sk|(sf<<(uint(sh)%32)>>(uint(si)%32)+int32(uint32(sf)>>(uint(sj)%32))&sk))
	a = m.M
	if gE != 0 {
		goto fj
	}
	bN = 0
	fp = bh
	fq = jQ
	fr = aP
	fs = bN
	ft = sd
	fu = e
	fv = l2
	fw = c
	fx = d
	fy = bN
	fz = bN
	fA = bN
	fB = bN
	fC = bN
	fD = bN
	goto l
bU:
	fm = r9
	fn = sa
	fo = 0
	goto n
bV:
	fm = 2307
	fn = 0
	fo = r8
	goto n
q:
	k2 = eP
	k3 = H
	k4 = l
	k5 = eQ
	k6 = d
	k7 = I
	k8 = 0
	k9 = B
	la = eR
	lb = eS
	lc = eT
	ld = eU
	le = eV
	lf = eW
	goto ao
bW:
	r7 = 0
	eP = r7
	eQ = 2308
	eR = jp
	eS = eq
	eT = er
	eU = gj
	eV = r6
	eW = r7
	goto q
bX:
	r6 = 0
	goto bW
bY:
	eP = r1
	eQ = r2
	eR = n
	eS = eq
	eT = er
	eU = r3
	eV = r4
	eW = r5
	goto q
bZ:
	r1 = 0
	r2 = rX
	r3 = rY
	r4 = rZ
	r5 = r0
	goto bY
aw:
	rX = jN
	rY = jO
	rZ = jP
	r0 = 0
	goto bZ
b0:
	jN = pQ
	jO = gj
	jP = 0
	goto aw
ax:
	ll = H
	lm = r
	ln = l
	lo = jL
	lp = e
	lq = l2
	lr = c
	ls = d
	lt = I
	lu = jM
	lv = B
	lw = n
	lx = eq
	ly = er
	goto ai
b1:
	rS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rS {
		goto b2
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rT
	if rT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b2:
	jK = 0
	rU = 2309
	EU = Fn11413(m)
	a = m.M
	if EU == jK {
		goto fk
	}
	jN = rU
	jO = jK
	jP = bd
	goto aw
g:
	rQ = 0
	eP = rQ
	eQ = bK
	eR = n
	eS = y
	eT = w
	eU = bL
	eV = bM
	eW = rQ
	goto q
b3:
	bK = 2311
	bL = 0
	bM = rP
	goto g
r:
	hz = eE
	hA = eF
	hB = eG
	hC = eH
	hD = e
	hE = l2
	hF = c
	hG = eI
	hH = eJ
	hI = eK
	hJ = eL
	hK = eM
	hL = eN
	hM = eO
	goto ad
e1:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if nI <= nJ {
		nK = nJ
		goto e2
	}
	a5 = 0
	eE = a5
	eF = au
	eG = nI
	eH = 2269
	eI = a5
	eJ = a5
	eK = a5
	eL = a5
	eM = a5
	eN = a5
	eO = a5
	goto r
b4:
	pa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pa {
		goto b5
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pb
	if pb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b5:
	if o9 == 0 {
		goto fl
	}
	C0 = m.G23
	if l2 == C0 {
		goto b6
	}
	C1 = m.G24
	if l2 == C1 {
		goto b6
	}
	C2 = m.G5
	if l2 != C2 {
		goto fm
	}
b6:
	C3 = m.G23
	sb = base.B2i32(l2 == C3)
	goto bT
e3:
	oc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == 0 {
		goto fn
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	if oe != 0 {
		goto fo
	}
fn:
	Cb = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Cb
	Cc = m.G1
	Cd = m.G15
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Cf = m.Env.PyErr_Format(m, Ce, Cc+60018, b)
	a = m.M
	aW = 2320
	aX = cO
	goto b
e4:
	nP = m.Env.PyErr_Occurred(m)
	a = m.M
	if nP == 0 {
		goto fp
	}
	BQ = m.G17
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	BS = m.Env.PyErr_GivenExceptionMatches(m, nP, BR)
	a = m.M
	if BS == 0 {
		lg = cO
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	nQ = Fn11271(m, i7)
	a = m.M
	if nQ == 0 {
		lg = cO
		goto an
	}
	aM = nQ
	goto bB
e5:
	BW = m.Env.PyObject_GetAttr(m, aM, nR)
	a = m.M
	T = BW
	goto e6
e7:
	nT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nT {
		goto b7
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nU
	if nU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b7:
	nV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nV {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = nV + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	nW = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = BX
	BY = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = T
	i8 = 0
	d = m.Env.PyObject_VectorcallMethod(m, BY, b+416, int32(-2147483645), i8)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nX {
		goto ay
	}
	i9 = nX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = i9
	if i9 != 0 {
		nZ = i9
		goto fr
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nY {
		goto ay
	}
	nZ = nY
fr:
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = n0
	if n0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	if d == 0 {
		lg = i8
		goto an
	}
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[214])))
	a7 = Fn11250(m, B0)
	a = m.M
	if a7 == 0 {
		xF = i8
		goto bC
	}
	B1 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[216])))
	B2 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(B2)+72))
	if n2 == 0 {
		goto fs
	}
	B3 = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, a7, n1)
	a = m.M
	U = B3
ft:
	if U != 0 {
		goto fu
	}
	f7 = 0
	xz = f7
	xA = a7
	xB = 2271
	xC = f7
	xD = f7
	xE = f7
	goto bD
fs:
	B4 = m.Env.PyObject_GetAttr(m, a7, n1)
	a = m.M
	U = B4
	goto ft
fu:
	n3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < n3 {
		goto b8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = n4
	if n4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b8:
	n5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < n5 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = n5 + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = U
	cP = 0
	av = m.Env.PyObject_VectorcallMethod(m, B6, b+416, int32(-2147483646), cP)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < n6 {
		goto az
	}
	ja = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ja
	if ja != 0 {
		n8 = ja
		goto fw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < n7 {
		goto az
	}
	n8 = n7
fw:
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = n9
	if n9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	if av == 0 {
		xF = cP
		goto bC
	}
	B7 = m.G23
	if av == B7 {
		goto b9
	}
	B8 = m.G24
	if av == B8 {
		goto b9
	}
	B9 = m.G5
	if av != B9 {
		goto fx
	}
b9:
	Ca = m.G23
	o9 = base.B2i32(av == Ca)
	goto b4
fx:
	oa = 0
	ob = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if oa <= ob {
		o9 = ob
		goto b4
	}
	bG = 0
	eE = bG
	eF = av
	eG = oa
	eH = 2271
	eI = d
	eJ = bG
	eK = bG
	eL = bG
	eM = bG
	eN = bG
	eO = bG
	goto r
fo:
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[228])))
	cQ = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, g, Ch)
	a = m.M
	if cQ == 0 {
		aW = 2320
		aX = cO
		goto b
	}
	of = 0
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[229])))
	og = Fn11623(m, cQ, Cj)
	a = m.M
	if of <= og {
		goto fy
	}
	ge = cQ
	gf = 2320
	gg = of
aA:
	X = 0
	k2 = X
	k3 = X
	k4 = ge
	k5 = gf
	k6 = X
	k7 = X
	k8 = X
	k9 = X
	la = X
	lb = X
	lc = X
	ld = gg
	le = X
	lf = X
	goto ao
fy:
	oh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oh {
		goto ca
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oi
	if oi != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ca:
	if og == 0 {
		goto fz
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jb
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Cl
	f8 = 2321
	Cm = m.G6
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	eh = Fn11261(m, Cn, b+420, -2147483647)
	a = m.M
	if eh == jb {
		aW = f8
		aX = jb
		goto b
	}
	cR = 0
	Fn11302(m, eh, cR, cR, cR)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < oj {
		aW = f8
		aX = cR
		goto b
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ok
	if ok != 0 {
		aW = f8
		aX = cR
		goto b
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	aW = f8
	aX = cR
	goto b
fz:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ol {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ol + 1
fA:
	om = *(*int32)(unsafe.Add(a, uint32(g)+4))
	on = *(*int32)(unsafe.Add(a, uint32(om)+56))
	if on == 0 {
		goto fB
	}
	oo = *(*int32)(unsafe.Add(a, uint32(on)+4))
	if oo != 0 {
		goto fC
	}
fB:
	Co = *(*int32)(unsafe.Add(a, uint32(om)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Co
	Cp = m.G1
	Cq = m.G15
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cs = m.Env.PyErr_Format(m, Cr, Cp+60018, b+16)
	a = m.M
fD:
	a8 = 0
	hi = a8
	hj = l0
	hk = 2323
	hl = e
	hm = l2
	hn = c
	ho = a8
	hp = a8
	hq = a8
	hr = a8
	hs = a8
	ht = a8
	hu = a8
	goto v
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	Cv = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ei
	jc = 0
	p = m.Env.PyObject_VectorcallMethod(m, Cw, b+416, int32(-2147483645), jc)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < op {
		goto cb
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = oq
	if oq != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cb:
	if p != 0 {
		goto fF
	}
	aW = 2323
	aX = jc
	goto b
fC:
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[232])))
	ei = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, g, Cu)
	a = m.M
	if ei != 0 {
		goto fE
	}
	goto fD
fF:
	or = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Cx = m.G29
	if or == Cx {
		goto fG
	}
	Cy = m.G12
	if or != Cy {
		goto fH
	}
	os = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if os != 2 {
		ej = os
		goto cc
	}
	ot = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < ou {
		ov = ot
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = ou + 1
	Cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ov = Cz
fI:
	jd = *(*int32)(unsafe.Add(a, uint32(ov)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(jd)))
	if ow <= 1073741823 {
		oD = ow
		oE = f9
		jg = jd
		goto cd
	}
	ek = f9
	el = jd
ce:
	oF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oF {
		V = ek
		aw = el
		goto z
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oG
	if oG == 0 {
		oM = ek
		oN = el
		oO = p
		goto cf
	}
	V = ek
	aw = el
z:
	CK = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[221])))
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(CL)+72))
	if oQ == 0 {
		goto fJ
	}
	CM = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, l0, oP)
	a = m.M
	W = CM
fK:
	if W != 0 {
		goto fL
	}
	ji = 2324
	jj = jc
cg:
	gd = 0
	xG = V
	xH = gd
	xI = ji
	xJ = gd
	xK = gd
	xL = gd
	xM = jj
	xN = aw
	goto bx
ch:
	o5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < o5 {
		goto ci
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = o6
	if o6 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ci:
	CW = Fn11413(m)
	a = m.M
	if CW != 0 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o4
	o7 = m.G1
	if bH != 0 {
		goto fN
	}
	o8 = 21592
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o7 + o8
	CX = m.G35
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	CZ = m.Env.PyErr_Format(m, CY, o7+44210, b+64)
	a = m.M
fM:
	ax = 0
	c6 = bH
	c7 = ax
	c8 = 2323
	c9 = e
	da = l2
	db = c
	dc = ax
	dd = ax
	de = ax
	df = ax
	dg = ax
	dh = ax
	di = ax
	dj = 0
	dk = ax
	dl = ax
	goto j
cf:
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
	V = oM
	aw = oN
	goto z
fP:
	oH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oH {
		goto cj
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oI
	if oI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cj:
	CH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(CH)+112))
	bH = m.T0[jh].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bH != 0 {
		goto fQ
	}
	o4 = 0
	goto ch
ck:
	ge = p
	gf = 2323
	gg = 0
	goto aA
fH:
	F = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if F != 0 {
		goto fP
	}
	goto ck
cd:
	*(*int32)(unsafe.Add(a, uint32(jg))) = oD + 1
	ek = oE
	el = jg
	goto ce
fR:
	ga = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oB {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oB + 1
fS:
	jf = *(*int32)(unsafe.Add(a, uint32(p)+20))
	oC = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741824 <= oC {
		ek = ga
		el = jf
		goto ce
	}
	oD = oC
	oE = ga
	jg = jf
	goto cd
cc:
	if ej < 3 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	CA = m.G1
	CB = m.G35
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	CD = m.Env.PyErr_Format(m, CC, CA+102482, b+32)
	a = m.M
	goto ck
fG:
	ox = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ox == 2 {
		goto fR
	}
	ej = ox
	goto cc
fT:
	je = 0
	oy = 2323
	if ej < je {
		ge = p
		gf = oy
		gg = je
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	oz = m.G1
	if ej == 1 {
		goto fU
	}
	oA = 21592
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oz + oA
	CE = m.G35
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	CG = m.Env.PyErr_Format(m, CF, oz+44210, b+48)
	a = m.M
	ge = p
	gf = oy
	gg = je
	goto aA
fU:
	oA = 102944
	goto fV
fQ:
	em = m.T0[jh].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if em == 0 {
		o4 = 1
		goto ch
	}
	oJ = 0
	CI = m.T0[jh].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	CJ = Fn11412(m, CI, 2)
	a = m.M
	if !(oJ <= CJ) {
		aN = 0
		b0 = bH
		b1 = aN
		a2 = em
		b2 = aN
		b3 = 2323
		b4 = e
		b5 = l2
		b6 = c
		b7 = oJ
		b8 = aN
		b9 = aN
		ca = aN
		cb = aN
		cc = aN
		cd = aN
		ce = F
		cf = aN
		goto d
	}
	oK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oK {
		V = bH
		aw = em
		goto z
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oL
	if oL != 0 {
		V = bH
		aw = em
		goto z
	}
	oM = bH
	oN = em
	oO = F
	goto cf
fJ:
	CN = m.Env.PyObject_GetAttr(m, l0, oP)
	a = m.M
	W = CN
	goto fK
fL:
	CO = m.G23
	if W == CO {
		goto cl
	}
	CP = m.G24
	if W == CP {
		goto cl
	}
	CQ = m.G5
	if W != CQ {
		goto fW
	}
cl:
	CR = m.G23
	oT = base.B2i32(W == CR)
fX:
	oU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oU {
		goto cm
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oV
	if oV != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cm:
	if oT == 0 {
		goto A
	}
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = V
	oX = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = CS
	CT = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[234])))
	gb = Fn11261(m, CT, b+420, -2147483646)
	a = m.M
	if gb != 0 {
		goto fY
	}
	ji = 2325
	jj = oW
	goto cg
fW:
	oR = 0
	oS = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if oR <= oS {
		oT = oS
		goto fX
	}
	yL = V
	yM = W
	yN = 2324
	yO = e
	yP = c
	yQ = oR
	yR = aw
	goto a5
A:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o0 + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	o1 = 0
	CU = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[235])))
	gc = m.Env.PyObject_VectorcallMethod(m, CV, b+416, int32(-2147483645), o1)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gc != 0 {
		goto f0
	}
	ji = 2326
	jj = o1
	goto cg
fY:
	oY = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < oY {
		goto A
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = oZ
	if oZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
	goto A
f0:
	o2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if !(o2 <= 1073741823) {
		en = 0
		bs = V
		bt = l2
		bu = en
		bv = aw
		bw = en
		bx = en
		by = en
		bz = 0
		bA = en
		goto f
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = o3
	G = 0
	if o3 != 0 {
		bs = V
		bt = l2
		bu = G
		bv = aw
		bw = G
		bx = G
		by = G
		bz = G
		bA = G
		goto f
	}
	ks = V
	kt = gc
	ku = l2
	kv = G
	kw = aw
	kx = G
	ky = G
	kz = G
	kA = G
	kB = G
	goto av
fN:
	o8 = 102944
	goto fO
fl:
	C4 = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[221])))
	C5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(C5)+72))
	if pf == 0 {
		goto f1
	}
	C6 = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, l0, pe)
	a = m.M
	Y = C6
f2:
	if Y != 0 {
		goto f3
	}
	fm = 2305
	fn = 0
	fo = cP
	goto n
fm:
	pc = 0
	pd = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if pc <= pd {
		sb = pd
		goto bT
	}
	r9 = 2273
	sa = pc
	goto bU
f1:
	C7 = m.Env.PyObject_GetAttr(m, l0, pe)
	a = m.M
	Y = C7
	goto f2
f3:
	C8 = m.G23
	if Y == C8 {
		goto cn
	}
	C9 = m.G24
	if Y == C9 {
		goto cn
	}
	Da = m.G5
	if Y != Da {
		goto f4
	}
cn:
	Db = m.G23
	pi = base.B2i32(Y == Db)
f5:
	pj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pj {
		goto co
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pk
	if pk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
co:
	if pi == 0 {
		goto B
	}
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = pl
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g
	pm = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[234])))
	gh = Fn11261(m, Dd, b+420, -2147483646)
	a = m.M
	if gh != 0 {
		goto f6
	}
	r9 = 2306
	sa = pl
	goto bU
f4:
	pg = 0
	ph = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if pg <= ph {
		pi = ph
		goto f5
	}
	yF = pg
	yG = Y
	yH = 2305
	yI = e
	yJ = c
	yK = d
	goto a6
B:
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[214])))
	a9 = Fn11250(m, Df)
	a = m.M
	if a9 == 0 {
		r8 = cP
		goto bV
	}
	Dg = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[237])))
	Dh = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(Dh)+72))
	if pq == 0 {
		goto f7
	}
	Di = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, a9, pp)
	a = m.M
	aO = Di
f8:
	if aO != 0 {
		goto f9
	}
	zC = 0
	zD = 2307
	zE = e
	zF = c
	zG = d
	zH = a9
	goto aZ
f6:
	pn = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pn {
		goto B
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = po
	if po != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	goto B
f7:
	Dj = m.Env.PyObject_GetAttr(m, a9, pp)
	a = m.M
	aO = Dj
	goto f8
f9:
	pr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pr {
		goto cp
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ps
	if ps != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cp:
	Dk = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Dl = m.G28
	if Dk == Dl {
		goto ga
	}
	px = b + 420
	eo = aO
	jm = 0
	py = -2147483647
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jm
	cS = Fn11261(m, eo, px, py)
	a = m.M
	Fn11230(m, jm)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < pz {
		goto cq
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = pA
	if pA != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cq:
	if cS != 0 {
		goto gc
	}
	r8 = 0
	goto bV
ga:
	jk = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < pt {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = pt + 1
gd:
	pu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < pu {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = pu + 1
ge:
	pv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pv {
		goto cr
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pw
	if pw != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cr:
	px = b + 416
	eo = jk
	jm = jl
	py = 2
	goto gb
gc:
	l = m.Env.PySequence_List(m, cS)
	a = m.M
	if l == 0 {
		gi = 0
		xz = gi
		xA = cS
		xB = 2307
		xC = gi
		xD = gi
		xE = gi
		goto bD
	}
	pB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < pB {
		goto cs
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = pC
	if pC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cs:
	pD = 0
	Dm = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(pD <= Dm) {
		cT = 0
		hi = pD
		hj = l
		hk = 2307
		hl = e
		hm = l2
		hn = c
		ho = d
		hp = cT
		hq = cT
		hr = cT
		hs = cT
		ht = cT
		hu = cT
		goto v
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ep {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ep + 1
	if ep == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	bI = 0
	Dn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Dn < 1 {
		gw = bI
		gx = bI
		gy = bI
		gz = bI
		gA = bI
		gB = bI
		goto ct
	}
	jn = b + 420
	Do = m.G23
	ba = 0
	H = ba
	jo = ba
	I = ba
	pE = ba
	jp = ba
	eq = ba
	er = ba
	pF = ba
gf:
	Dp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = *(*int32)(unsafe.Add(a, uint32(Dp+jo)))
	pG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pG {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = pG + 1
gg:
	Fn11230(m, pE)
	a = m.M
	gj = 0
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[214])))
	bb = Fn11250(m, Dr)
	a = m.M
	if bb == gj {
		goto bX
	}
	Ds = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[216])))
	Dt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(Dt)+72))
	if pI == 0 {
		goto gh
	}
	Du = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, bb, pH)
	a = m.M
	Z = Du
gi:
	if Z == 0 {
		r6 = bb
		goto bW
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pJ {
		goto cu
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pK
	if pK != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cu:
	pL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pL {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = pL + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Z
	n = m.Env.PyObject_VectorcallMethod(m, Dx, b+416, int32(-2147483645), int32(0))
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pM {
		goto aC
	}
	jq = pM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		pO = jq
		goto gk
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pN {
		goto aC
	}
	pO = pN
gk:
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pP
	if pP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	if n == 0 {
		goto bX
	}
	Fn11230(m, jp)
	a = m.M
	pQ = 2309
	Dy = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[214])))
	bc = Fn11250(m, Dz)
	a = m.M
	if bc == 0 {
		goto b0
	}
	DA = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[216])))
	DB = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(DB)+72))
	if pS == 0 {
		goto gl
	}
	DC = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, bc, pR)
	a = m.M
	aa = DC
gm:
	if aa != 0 {
		goto gn
	}
	rX = pQ
	rY = gj
	rZ = 0
	r0 = bc
	goto bZ
cv:
	bK = 2313
	bL = 0
	bM = gq
	goto g
ct:
	rN = *(*int32)(unsafe.Add(a, uint32(l)))
	if rN <= 1073741823 {
		goto gp
	}
	bs = gw
	bt = l2
	bu = d
	bv = gx
	bw = gy
	bx = gz
	by = gA
	bz = gB
	bA = bI
	goto f
gq:
	gw = bf
	gx = bg
	gy = B
	gz = n
	gA = y
	gB = w
	goto ct
gh:
	Dv = m.Env.PyObject_GetAttr(m, bb, pH)
	a = m.M
	Z = Dv
	goto gi
gl:
	DD = m.Env.PyObject_GetAttr(m, bc, pR)
	a = m.M
	aa = DD
	goto gm
gn:
	pT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pT {
		goto cw
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pU
	if pU != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cw:
	pV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pV {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = pV + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = B
	DE = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aa
	r = m.Env.PyObject_VectorcallMethod(m, DF, b+416, int32(-2147483646), int32(0))
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pW {
		goto aD
	}
	jr = pW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jr
	if jr != 0 {
		pY = jr
		goto gs
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pX {
		goto aD
	}
	pY = pX
gs:
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pZ
	if pZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	if r == 0 {
		goto b0
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	DG = m.G29
	if p0 == DG {
		goto gt
	}
	DH = m.G12
	if p0 != DH {
		goto gu
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if p1 != 2 {
		es = p1
		goto cx
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(p2)))
	p3 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < p3 {
		p4 = p2
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = p3 + 1
	DI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	p4 = DI
gv:
	js = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(js)))
	if p5 <= 1073741823 {
		qc = gk
		jv = js
		qd = p5
		goto cy
	}
	et = gk
	eu = js
cz:
	qe = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qe {
		y = et
		w = eu
		goto C
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qf
	if qf == 0 {
		ql = r
		qm = et
		qn = eu
		goto cA
	}
	y = et
	w = eu
C:
	Fn11230(m, eq)
	a = m.M
	Fn11230(m, er)
	a = m.M
	gm = 0
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[229])))
	qo = Fn11483(m, w, DU)
	a = m.M
	if gm <= qo {
		goto gw
	}
	bK = 2310
	bL = gm
	bM = 0
	goto g
cA:
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
	y = qm
	w = qn
	goto C
gx:
	qg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qg {
		goto cB
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qh
	if qh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cB:
	DQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(DQ)+112))
	bd = m.T0[jw].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bd != 0 {
		goto gy
	}
	rR = 0
	goto b1
cC:
	jL = 2309
	jM = 0
	goto ax
gu:
	J = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if J != 0 {
		goto gx
	}
	goto cC
cy:
	*(*int32)(unsafe.Add(a, uint32(jv))) = qd + 1
	et = qc
	eu = jv
	goto cz
gz:
	gl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	qa = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < qa {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = qa + 1
gA:
	ju = *(*int32)(unsafe.Add(a, uint32(r)+20))
	qb = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741824 <= qb {
		et = gl
		eu = ju
		goto cz
	}
	qc = gl
	jv = ju
	qd = qb
	goto cy
cx:
	if es < 3 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	DJ = m.G1
	DK = m.G35
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	DM = m.Env.PyErr_Format(m, DL, DJ+102482, b+144)
	a = m.M
	goto cC
gt:
	p6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if p6 == 2 {
		goto gz
	}
	es = p6
	goto cx
gB:
	jt = 0
	p7 = 2309
	if es < jt {
		jL = p7
		jM = jt
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	p8 = m.G1
	if es == 1 {
		goto gC
	}
	p9 = 21592
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p8 + p9
	DN = m.G35
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	DP = m.Env.PyErr_Format(m, DO, p8+44210, b+160)
	a = m.M
	jL = p7
	jM = jt
	goto ax
gC:
	p9 = 102944
	goto gD
gy:
	ev = m.T0[jw].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ev == 0 {
		rR = 1
		goto b1
	}
	qi = 0
	DR = m.T0[jw].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	DS = Fn11412(m, DR, 2)
	a = m.M
	if !(qi <= DS) {
		r1 = ev
		r2 = 2309
		r3 = qi
		r4 = bd
		r5 = J
		goto bY
	}
	qj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qj {
		y = bd
		w = ev
		goto C
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qk
	if qk != 0 {
		y = bd
		w = ev
		goto C
	}
	ql = J
	qm = bd
	qn = ev
	goto cA
gw:
	if qo == 0 {
		bf = H
		bg = I
		goto h
	}
	if iU != 0 {
		qr = base.B2i32(l3 == Do)
		goto gE
	}
	qp = 0
	qq = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if qq < qp {
		rP = qp
		goto b3
	}
	qr = qq
gE:
	if qr == 0 {
		goto gF
	}
	qs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < qs {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = qs + 1
gG:
	DV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	DW = m.G28
	if DV == DW {
		goto gH
	}
	gn = -2147483647
	ey = 0
	gp = jn
	bJ = l3
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ey
	ay = Fn11261(m, bJ, gp, gn)
	a = m.M
	Fn11230(m, ey)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qx {
		goto cD
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qy
	if qy != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cD:
	gq = 0
	if ay == gq {
		rP = gq
		goto b3
	}
	DX = m.G23
	if ay == DX {
		goto cE
	}
	DY = m.G24
	if ay == DY {
		goto cE
	}
	DZ = m.G5
	if ay != DZ {
		goto gI
	}
cE:
	D0 = m.G23
	qB = base.B2i32(ay == D0)
gJ:
	qC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qC {
		goto cF
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qD
	if qD != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cF:
	if qB == 0 {
		goto gK
	}
gF:
	qE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qE {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qE + 1
gL:
	qF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+56))
	if qG == 0 {
		goto gM
	}
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	if qH != 0 {
		goto gN
	}
gM:
	D1 = *(*int32)(unsafe.Add(a, uint32(qF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D1
	D2 = m.G1
	D3 = m.G15
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, D2+60018, b+80)
	a = m.M
	qN = 2315
gO:
	qO = 0
	eP = l0
	eQ = qN
	eR = n
	eS = y
	eT = w
	eU = gm
	eV = qO
	eW = qO
	goto q
h:
	rM = pF + 1
	ET = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if rM < ET {
		H = bf
		jo = jo + 4
		I = bg
		pE = B
		jp = n
		eq = y
		er = w
		pF = rM
		goto gf
	}
	goto gq
cG:
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
	bf = rJ
	bg = rL
	goto h
cH:
	rC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < rC {
		goto cI
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = rD
	if rD != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cI:
	if rB == 0 {
		bf = H
		bg = I
		goto h
	}
	EL = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[239])))
	EM = m.G5
	if jI == EM {
		goto gP
	}
	rE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	EN = *(*int32)(unsafe.Add(a, uint32(rE)+84))
	EO = m.G11
	if rE == EO {
		goto cJ
	}
	if EN&268435456 == 0 {
		goto cJ
	}
gP:
	EP = m.Env.PyNumber_Remainder(m, jI, n)
	a = m.M
	cU = EP
gQ:
	if cU == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cU
	gv = Fn11261(m, ES, jn, -2147483647)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < rF {
		goto cK
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = rG
	if rG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cK:
	if gv == 0 {
		goto cv
	}
	rH = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < rH {
		bf = H
		bg = I
		goto h
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rI
	if rI != 0 {
		bf = H
		bg = I
		goto h
	}
	rJ = H
	rK = gv
	rL = I
	goto cG
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ez
	s = m.Env.PyObject_VectorcallMethod(m, Eh, b+416, int32(-2147483645), int32(0))
	a = m.M
	Fn11230(m, l0)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qP {
		goto cL
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qQ
	if qQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cL:
	if s != 0 {
		goto gS
	}
	bK = qM
	bL = gm
	bM = 0
	goto g
gN:
	qM = 2315
	Ee = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[232])))
	ez = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, n, Ef)
	a = m.M
	if ez != 0 {
		goto gR
	}
	qN = qM
	goto gO
gK:
	D6 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[221])))
	D7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(D7)+72))
	if qJ == 0 {
		goto gT
	}
	D8 = m.T0[qJ].(func(*base.Module, int32, int32) int32)(m, l0, qI)
	a = m.M
	ab = D8
gU:
	if ab != 0 {
		goto gV
	}
	bK = 2312
	bL = 0
	bM = gq
	goto g
gH:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	qt = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qt {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = qt + 1
gW:
	qu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qu {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = qu + 1
gX:
	jx = 2
	jy = b + 416
	qv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < qv {
		gn = jx
		ey = ex
		gp = jy
		bJ = ew
		goto aE
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = qw
	if qw != 0 {
		gn = jx
		ey = ex
		gp = jy
		bJ = ew
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	gn = jx
	ey = ex
	gp = jy
	bJ = ew
	goto aE
gI:
	qz = 0
	qA = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if qz <= qA {
		qB = qA
		goto gJ
	}
	eE = H
	eF = ay
	eG = l
	eH = 2311
	eI = d
	eJ = I
	eK = qz
	eL = B
	eM = n
	eN = y
	eO = w
	goto r
gT:
	D9 = m.Env.PyObject_GetAttr(m, l0, qI)
	a = m.M
	ab = D9
	goto gU
gV:
	Ea = m.G23
	if ab == Ea {
		goto cM
	}
	Eb = m.G24
	if ab == Eb {
		goto cM
	}
	Ec = m.G5
	if ab != Ec {
		goto gY
	}
cM:
	Ed = m.G23
	rB = base.B2i32(ab == Ed)
	goto cH
gY:
	qK = 0
	qL = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if qK <= qL {
		rB = qL
		goto cH
	}
	eE = H
	eF = ab
	eG = l
	eH = 2312
	eI = d
	eJ = I
	eK = qK
	eL = B
	eM = n
	eN = y
	eO = w
	goto r
gS:
	qR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ei = m.G29
	if qR == Ei {
		goto gZ
	}
	Ej = m.G12
	if qR != Ej {
		goto g0
	}
	qS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if qS != 2 {
		eA = qS
		goto cN
	}
	qT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(qT)))
	qU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < qU {
		qV = qT
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = qU + 1
	Ek = *(*int32)(unsafe.Add(a, uint32(s)+12))
	qV = Ek
g1:
	jz = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(jz)))
	if qW <= 1073741823 {
		q3 = gr
		q4 = qW
		jC = jz
		goto cO
	}
	eB = gr
	eC = jz
cP:
	q5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < q5 {
		ac = eB
		az = eC
		goto D
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = q6
	if q6 == 0 {
		rc = s
		rd = eB
		re = eC
		goto cQ
	}
	ac = eB
	az = eC
D:
	Fn11230(m, H)
	a = m.M
	Fn11230(m, I)
	a = m.M
	Ev = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[221])))
	Ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(Ew)+72))
	if rg == 0 {
		goto g2
	}
	Ex = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, l0, rf)
	a = m.M
	ad = Ex
g3:
	if ad != 0 {
		goto g4
	}
	jE = 2316
	jF = 0
cR:
	yS = ac
	yT = l
	yU = jE
	yV = e
	yW = c
	yX = d
	yY = az
	yZ = jF
	y0 = B
	y1 = n
	y2 = y
	y3 = w
	goto a4
aF:
	ll = H
	lm = s
	ln = l
	lo = jG
	lp = e
	lq = l2
	lr = c
	ls = d
	lt = I
	lu = jH
	lv = B
	lw = n
	lx = y
	ly = w
	goto ai
cS:
	rv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rv {
		goto cT
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rw
	if rw != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cT:
	rx = 0
	ry = 2315
	EH = Fn11413(m)
	a = m.M
	if EH != 0 {
		bK = ry
		bL = rx
		bM = be
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ru
	rz = m.G1
	if be != 0 {
		goto g5
	}
	rA = 21592
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rz + rA
	EI = m.G35
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	EK = m.Env.PyErr_Format(m, EJ, rz+44210, b+128)
	a = m.M
	bK = ry
	bL = rx
	bM = be
	goto g
cQ:
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
	ac = rd
	az = re
	goto D
g7:
	q7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < q7 {
		goto cU
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = q8
	if q8 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cU:
	Es = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(Es)+112))
	be = m.T0[jD].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if be != 0 {
		goto g8
	}
	ru = 0
	goto cS
cV:
	jG = 2315
	jH = 0
	goto aF
g0:
	K = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if K != 0 {
		goto g7
	}
	goto cV
cO:
	*(*int32)(unsafe.Add(a, uint32(jC))) = q4 + 1
	eB = q3
	eC = jC
	goto cP
g9:
	gs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	q1 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < q1 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = q1 + 1
ha:
	jB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	q2 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741824 <= q2 {
		eB = gs
		eC = jB
		goto cP
	}
	q3 = gs
	q4 = q2
	jC = jB
	goto cO
cN:
	if eA < 3 {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	El = m.G1
	Em = m.G35
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = m.Env.PyErr_Format(m, En, El+102482, b+96)
	a = m.M
	goto cV
gZ:
	qX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if qX == 2 {
		goto g9
	}
	eA = qX
	goto cN
hb:
	jA = 0
	qY = 2315
	if eA < jA {
		jG = qY
		jH = jA
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eA
	qZ = m.G1
	if eA == 1 {
		goto hc
	}
	q0 = 21592
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qZ + q0
	Ep = m.G35
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	Er = m.Env.PyErr_Format(m, Eq, qZ+44210, b+112)
	a = m.M
	jG = qY
	jH = jA
	goto aF
hc:
	q0 = 102944
	goto hd
g8:
	eD = m.T0[jD].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if eD == 0 {
		ru = 1
		goto cS
	}
	q9 = 0
	Et = m.T0[jD].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	Eu = Fn11412(m, Et, 2)
	a = m.M
	if !(q9 <= Eu) {
		eP = eD
		eQ = 2315
		eR = n
		eS = y
		eT = w
		eU = q9
		eV = be
		eW = K
		goto q
	}
	ra = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ra {
		ac = be
		az = eD
		goto D
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rb
	if rb != 0 {
		ac = be
		az = eD
		goto D
	}
	rc = K
	rd = be
	re = eD
	goto cQ
g2:
	Ey = m.Env.PyObject_GetAttr(m, l0, rf)
	a = m.M
	ad = Ey
	goto g3
g4:
	Ez = m.G23
	if ad == Ez {
		goto cW
	}
	EA = m.G24
	if ad == EA {
		goto cW
	}
	EB = m.G5
	if ad != EB {
		goto he
	}
cW:
	EC = m.G23
	rj = base.B2i32(ad == EC)
hf:
	rk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < rk {
		goto cX
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = rl
	if rl != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cX:
	if rj == 0 {
		goto E
	}
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ac
	rn = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ED
	EE = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[234])))
	gt = Fn11261(m, EE, jn, -2147483646)
	a = m.M
	if gt != 0 {
		goto hg
	}
	jE = 2317
	jF = rm
	goto cR
he:
	rh = 0
	ri = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if rh <= ri {
		rj = ri
		goto hf
	}
	eE = ac
	eF = ad
	eG = l
	eH = 2316
	eI = d
	eJ = az
	eK = rh
	eL = B
	eM = n
	eN = y
	eO = w
	goto r
E:
	rq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rq {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rq + 1
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	rr = 0
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[235])))
	gu = m.Env.PyObject_VectorcallMethod(m, EG, b+416, int32(-2147483645), rr)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gu != 0 {
		goto hi
	}
	jE = 2318
	jF = rr
	goto cR
hg:
	ro = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < ro {
		goto E
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rp
	if rp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	goto E
hi:
	rs = *(*int32)(unsafe.Add(a, uint32(gu)))
	if !(rs <= 1073741823) {
		bf = ac
		bg = az
		goto h
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = rt
	if rt != 0 {
		bf = ac
		bg = az
		goto h
	}
	rJ = ac
	rK = gu
	rL = az
	goto cG
g5:
	rA = 102944
	goto g6
cJ:
	EQ = m.Env.PyUnicode_Format(m, jI, n)
	a = m.M
	cU = EQ
	goto gQ
gp:
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rO
	jJ = 0
	if rO == jJ {
		ks = gw
		kt = l
		ku = l2
		kv = d
		kw = gx
		kx = gy
		ky = gz
		kz = gA
		kA = gB
		kB = jJ
		goto av
	}
	bs = gw
	bt = l2
	bu = d
	bv = gx
	bw = gy
	bx = gz
	by = gA
	bz = gB
	bA = jJ
	goto f
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = rR
	rV = m.G1
	if bd != 0 {
		goto hj
	}
	rW = 21592
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rV + rW
	EV = m.G35
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	EX = m.Env.PyErr_Format(m, EW, rV+44210, b+176)
	a = m.M
	jN = rU
	jO = jK
	jP = bd
	goto aw
hj:
	rW = 102944
	goto hk
s:
	Fa = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[221])))
	Fb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(Fb)+72))
	if sw == 0 {
		goto hl
	}
	Fc = m.T0[sw].(func(*base.Module, int32, int32) int32)(m, l0, sv)
	a = m.M
	ae = Fc
hm:
	if ae != 0 {
		goto hn
	}
	kS = 2277
	kT = cP
	goto aq
cY:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	h = su
	goto s
fg:
	sr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sr {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sr + 1
ho:
	ss = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ss {
		h = c
		goto s
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = st
	if st != 0 {
		h = c
		goto s
	}
	su = c
	goto cY
fj:
	sl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sl {
		goto cZ
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sm
	if sm != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cZ:
	sn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < sn {
		goto c0
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = so
	if so != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
c0:
	sp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sp {
		h = gE
		goto s
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = sq
	if sq == 0 {
		su = gE
		goto cY
	}
	h = gE
	goto s
hl:
	Fd = m.Env.PyObject_GetAttr(m, l0, sv)
	a = m.M
	ae = Fd
	goto hm
hn:
	Fe = m.G23
	if ae == Fe {
		goto c1
	}
	Ff = m.G24
	if ae == Ff {
		goto c1
	}
	Fg = m.G5
	if ae != Fg {
		goto hp
	}
c1:
	Fh = m.G23
	sA = base.B2i32(ae == Fh)
hq:
	sB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sB {
		goto c2
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sC
	if sC != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c2:
	if sA == 0 {
		goto F
	}
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = h
	jR = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Fi
	Fj = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Fj
	Fk = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[234])))
	gF = Fn11261(m, Fk, b+416|4, -2147483644)
	a = m.M
	if gF != 0 {
		goto hr
	}
	kS = 2278
	kT = sD
	goto aq
hp:
	sx = 0
	sy = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if sx <= sy {
		sA = sy
		goto hq
	}
	sz = 0
	xu = sx
	xv = 2277
	xw = sz
	xx = sz
	xy = ae
	goto bG
F:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sG {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sG + 1
hs:
	sH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+56))
	if sI == 0 {
		goto ht
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+4))
	if sJ != 0 {
		goto hu
	}
ht:
	Fl = *(*int32)(unsafe.Add(a, uint32(sH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Fl
	Fm = m.G1
	Fn = m.G15
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	Fp = m.Env.PyErr_Format(m, Fo, Fm+60018, b+192)
	a = m.M
hv:
	yy = l0
	yz = 0
	yA = 2279
	yB = e
	yC = h
	yD = c
	yE = d
	goto bf
hr:
	sE = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sE {
		goto F
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = sF
	if sF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
	goto F
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eX
	jS = 0
	t = m.Env.PyObject_VectorcallMethod(m, Ft, b+416, int32(-2147483645), jS)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < sK {
		goto c3
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = sL
	if sL != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
c3:
	if t != 0 {
		goto hx
	}
	kS = 2279
	kT = jS
	goto aq
hu:
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[232])))
	eX = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, d, Fr)
	a = m.M
	if eX != 0 {
		goto hw
	}
	goto hv
hx:
	sM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fu = m.G29
	if sM == Fu {
		goto hy
	}
	Fv = m.G12
	if sM != Fv {
		goto hz
	}
	sN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sN != 2 {
		eY = sN
		goto c4
	}
	sO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(sO)))
	sP = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < sP {
		sQ = sO
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = sP + 1
	Fw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sQ = Fw
hA:
	jT = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(jT)))
	if sR <= 1073741823 {
		sY = gG
		sZ = sR
		jW = jT
		goto c5
	}
	eZ = gG
	e0 = jT
c6:
	s0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < s0 {
		z = eZ
		C = e0
		goto G
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = s1
	if s1 == 0 {
		s7 = eZ
		s8 = t
		s9 = e0
		goto c7
	}
	z = eZ
	C = e0
G:
	FH = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[221])))
	FI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(FI)+72))
	if tb == 0 {
		goto hB
	}
	FJ = m.T0[tb].(func(*base.Module, int32, int32) int32)(m, l0, ta)
	a = m.M
	af = FJ
hC:
	if af != 0 {
		goto hD
	}
	fk = 2280
	fl = jS
	goto o
c7:
	m.Env.X_Py_Dealloc(m, s8)
	a = m.M
	z = s7
	C = s9
	goto G
hE:
	s2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < s2 {
		goto c8
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = s3
	if s3 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
c8:
	FE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(FE)+112))
	bO = m.T0[jX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bO != 0 {
		goto hF
	}
	xe = 0
	goto bI
c9:
	kQ = 2279
	kR = 0
	goto ar
hz:
	L = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if L != 0 {
		goto hE
	}
	goto c9
c5:
	*(*int32)(unsafe.Add(a, uint32(jW))) = sZ + 1
	eZ = sY
	e0 = jW
	goto c6
hG:
	gH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	sW = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < sW {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = sW + 1
hH:
	jV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	sX = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741824 <= sX {
		eZ = gH
		e0 = jV
		goto c6
	}
	sY = gH
	sZ = sX
	jW = jV
	goto c5
c4:
	if eY < 3 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 2
	Fx = m.G1
	Fy = m.G35
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	FA = m.Env.PyErr_Format(m, Fz, Fx+102482, b+320)
	a = m.M
	goto c9
hy:
	sS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sS == 2 {
		goto hG
	}
	eY = sS
	goto c4
hI:
	jU = 0
	sT = 2279
	if eY < jU {
		kQ = sT
		kR = jU
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eY
	sU = m.G1
	if eY == 1 {
		goto hJ
	}
	sV = 21592
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = sU + sV
	FB = m.G35
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = m.Env.PyErr_Format(m, FC, sU+44210, b+336)
	a = m.M
	kQ = sT
	kR = jU
	goto ar
hJ:
	sV = 102944
	goto hK
hF:
	e1 = m.T0[jX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if e1 == 0 {
		xe = 1
		goto bI
	}
	s4 = 0
	FF = m.T0[jX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	FG = Fn11412(m, FF, 2)
	a = m.M
	if !(s4 <= FG) {
		cV = 0
		fp = e1
		fq = s4
		fr = bO
		fs = L
		ft = 2279
		fu = e
		fv = h
		fw = c
		fx = d
		fy = cV
		fz = cV
		fA = cV
		fB = cV
		fC = cV
		fD = cV
		goto l
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s5 {
		z = bO
		C = e1
		goto G
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = s6
	if s6 != 0 {
		z = bO
		C = e1
		goto G
	}
	s7 = bO
	s8 = L
	s9 = e1
	goto c7
hB:
	FK = m.Env.PyObject_GetAttr(m, l0, ta)
	a = m.M
	af = FK
	goto hC
hD:
	FL = m.G23
	if af == FL {
		goto da
	}
	FM = m.G24
	if af == FM {
		goto da
	}
	FN = m.G5
	if af != FN {
		goto hL
	}
da:
	FO = m.G23
	te = base.B2i32(af == FO)
hM:
	tf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < tf {
		goto db
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = tg
	if tg != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
db:
	if te == 0 {
		goto H
	}
	th = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = th
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = z
	ti = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = FP
	FQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[234])))
	gI = Fn11261(m, FQ, b+420, -2147483646)
	a = m.M
	if gI != 0 {
		goto hN
	}
	fk = 2281
	fl = th
	goto o
hL:
	tc = 0
	td = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if tc <= td {
		te = td
		goto hM
	}
	xu = z
	xv = 2280
	xw = C
	xx = tc
	xy = af
	goto bG
H:
	tl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < tl {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = tl + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	jY = 0
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[235])))
	gJ = m.Env.PyObject_VectorcallMethod(m, FS, b+416, int32(-2147483645), jY)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gJ != 0 {
		goto hP
	}
	fk = 2282
	fl = jY
	goto o
hN:
	tj = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < tj {
		goto H
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = tk
	if tk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	goto H
hP:
	tm = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < tm {
		goto dc
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = tn
	if tn != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
dc:
	FT = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[214])))
	bi = Fn11250(m, FU)
	a = m.M
	if bi == 0 {
		fk = 2283
		fl = jY
		goto o
	}
	FV = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[237])))
	FW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(FW)+72))
	if tp == 0 {
		goto hQ
	}
	FX = m.T0[tp].(func(*base.Module, int32, int32) int32)(m, bi, to)
	a = m.M
	aQ = FX
hR:
	if aQ != 0 {
		goto hS
	}
	e2 = 0
	hi = z
	hj = bi
	hk = 2283
	hl = e
	hm = h
	hn = c
	ho = d
	hp = C
	hq = e2
	hr = e2
	hs = e2
	ht = e2
	hu = e2
	goto v
hQ:
	FY = m.Env.PyObject_GetAttr(m, bi, to)
	a = m.M
	aQ = FY
	goto hR
hS:
	tq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tq {
		goto dd
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tr
	if tr != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dd:
	FZ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	F0 = m.G28
	if FZ == F0 {
		goto hT
	}
	j1 = 0
	e3 = aQ
	tw = -2147483647
	tx = b + 420
hU:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j1
	cW = Fn11261(m, e3, tx, tw)
	a = m.M
	Fn11230(m, j1)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ty {
		goto de
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = tz
	if tz != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
de:
	if cW != 0 {
		goto hV
	}
	fk = 2283
	fl = 0
	goto o
hT:
	jZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < ts {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = ts + 1
hW:
	tt = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < tt {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = tt + 1
hX:
	tu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tu {
		goto df
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tv
	if tv != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
df:
	j1 = j0
	e3 = jZ
	tw = 2
	tx = b + 416
	goto hU
hV:
	f = m.Env.PySequence_List(m, cW)
	a = m.M
	if f == 0 {
		bP = 0
		xj = z
		xk = 2283
		xl = C
		xm = bP
		xn = bP
		xo = bP
		xp = bP
		xq = bP
		xr = bP
		xs = bP
		xt = cW
		goto bH
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < tA {
		goto dg
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = tB
	if tB != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dg:
	tC = 0
	F1 = m.Env.PyList_Sort(m, f)
	a = m.M
	if !(tC <= F1) {
		bj = 0
		wL = bj
		wM = z
		wN = 2283
		wO = C
		wP = bj
		wQ = bj
		wR = bj
		wS = bj
		wT = bj
		wU = tC
		wV = bj
		wW = bj
		goto bR
	}
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[225])))
	gK = Fn11624(m, f, F3)
	a = m.M
	if gK == 0 {
		gL = 0
		kU = z
		kV = f
		kW = 2284
		kX = gL
		kY = gL
		kZ = gL
		k0 = gL
		k1 = C
		goto ap
	}
	tD = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < tD {
		goto dh
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = tE
	if tE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
dh:
	j2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j2 {
		tG = j2
		goto hY
	}
	tF = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = tF
	tG = tF
hY:
	F4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= F4 {
		goto hZ
	}
	gM = 0
	gZ = z
	g0 = C
	g1 = gM
	g2 = gM
	g3 = gM
	g4 = gM
	kr = tG
h0:
	if kr <= 1073741823 {
		goto h1
	}
	bs = gZ
	bt = h
	bu = d
	bv = g0
	bw = g1
	bx = g2
	by = g3
	bz = g4
	bA = f
	goto f
hZ:
	j3 = b + 420
	F5 = m.G23
	cX = 0
	j = z
	bk = cX
	k = C
	j4 = cX
	tH = cX
	gN = cX
	bl = cX
	tI = cX
h2:
	F6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, uint32(F6+j4)))
	tJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < tJ {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = tJ + 1
h3:
	Fn11230(m, tH)
	a = m.M
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[214])))
	bm = Fn11250(m, F8)
	a = m.M
	if bm != 0 {
		goto h4
	}
	tT = 0
h5:
	j6 = 0
	g8 = j6
	g9 = 2287
	ha = gN
	hb = bk
	hc = bl
	hd = tT
	he = j6
	hf = j6
	goto w
h6:
	Ia = *(*int32)(unsafe.Add(a, uint32(f)))
	gZ = am
	g0 = an
	g1 = u
	g2 = i
	g3 = D
	g4 = A
	kr = Ia
	goto h0
h7:
	Fn11230(m, gN)
	a = m.M
	tU = 2288
	Gf = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[214])))
	bn = Fn11250(m, Gg)
	a = m.M
	if bn == 0 {
		goto bL
	}
	Gh = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[216])))
	Gi = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(Gi)+72))
	if tW == 0 {
		goto h8
	}
	Gj = m.T0[tW].(func(*base.Module, int32, int32) int32)(m, bn, tV)
	a = m.M
	ah = Gj
h9:
	if ah != 0 {
		goto ia
	}
	tX = 0
	g8 = bn
	g9 = tU
	ha = i
	hb = bk
	hc = bl
	hd = cY
	he = tX
	hf = tX
	goto w
h4:
	F9 = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[216])))
	Ga = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(Ga)+72))
	if tL == 0 {
		goto ib
	}
	Gb = m.T0[tL].(func(*base.Module, int32, int32) int32)(m, bm, tK)
	a = m.M
	ag = Gb
ic:
	if ag != 0 {
		goto id
	}
	fp = 0
	fq = j
	fr = bm
	fs = f
	ft = 2287
	fu = e
	fv = h
	fw = c
	fx = d
	fy = k
	fz = f
	fA = u
	fB = gN
	fC = bk
	fD = bl
	goto l
ib:
	Gc = m.Env.PyObject_GetAttr(m, bm, tK)
	a = m.M
	ag = Gc
	goto ic
id:
	tM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tM {
		goto di
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tN
	if tN != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
di:
	tO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < tO {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = tO + 1
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ag
	i = m.Env.PyObject_VectorcallMethod(m, Ge, b+416, int32(-2147483645), int32(0))
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < tP {
		goto aG
	}
	j5 = tP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j5
	if j5 != 0 {
		tR = j5
		goto ig
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < tQ {
		goto aG
	}
	tR = tQ
ig:
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = tS
	if tS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	cY = 0
	if i != 0 {
		goto h7
	}
	tT = cY
	goto h5
h8:
	Gk = m.Env.PyObject_GetAttr(m, bn, tV)
	a = m.M
	ah = Gk
	goto h9
ia:
	tY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < tY {
		goto dj
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tZ
	if tZ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dj:
	t0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < t0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = t0 + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = u
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ah
	v = m.Env.PyObject_VectorcallMethod(m, Gm, b+416, int32(-2147483646), int32(0))
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < t1 {
		goto aH
	}
	j7 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j7
	if j7 != 0 {
		t3 = j7
		goto ii
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	t2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < t2 {
		goto aH
	}
	t3 = t2
ii:
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = t4
	if t4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	if v == 0 {
		goto bL
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Gn = m.G29
	if t5 == Gn {
		goto ij
	}
	Go = m.G12
	if t5 != Go {
		goto ik
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if t6 != 2 {
		e4 = t6
		goto dk
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(t7)))
	t8 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < t8 {
		t9 = t7
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = t8 + 1
	Gp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	t9 = Gp
il:
	j8 = *(*int32)(unsafe.Add(a, uint32(t9)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ua <= 1073741823 {
		ug = gO
		uh = ua
		kb = j8
		goto dl
	}
	e5 = gO
	e6 = j8
dm:
	ui = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ui {
		D = e5
		A = e6
		goto I
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = uj
	if uj == 0 {
		up = e5
		uq = v
		ur = e6
		goto dn
	}
	D = e5
	A = e6
I:
	Fn11230(m, bk)
	a = m.M
	Fn11230(m, bl)
	a = m.M
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[214])))
	bo = Fn11250(m, GB)
	a = m.M
	if bo != 0 {
		goto im
	}
	us = 0
	aS = 2289
	aT = cY
	aU = us
	aV = us
	goto c
dn:
	m.Env.X_Py_Dealloc(m, uq)
	a = m.M
	D = up
	A = ur
	goto I
ik:
	N = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if N == 0 {
		g7 = cY
		goto x
	}
	uk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < uk {
		goto do
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ul
	if ul != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
do:
	Gx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(Gx)+112))
	bQ = m.T0[kc].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if bQ != 0 {
		goto in
	}
	w5 = 0
	goto bM
dl:
	*(*int32)(unsafe.Add(a, uint32(kb))) = uh + 1
	e5 = ug
	e6 = kb
	goto dm
io:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ue = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ue {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = ue + 1
ip:
	ka = *(*int32)(unsafe.Add(a, uint32(v)+20))
	uf = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741824 <= uf {
		e5 = gP
		e6 = ka
		goto dm
	}
	ug = gP
	uh = uf
	kb = ka
	goto dl
dk:
	if e4 < 3 {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	Gq = m.G1
	Gr = m.G35
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	Gt = m.Env.PyErr_Format(m, Gs, Gq+102482, b+272)
	a = m.M
	g7 = cY
	goto x
ij:
	ub = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ub == 2 {
		goto io
	}
	e4 = ub
	goto dk
iq:
	j9 = 0
	if e4 < j9 {
		g7 = j9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	uc = m.G1
	if e4 == 1 {
		goto ir
	}
	ud = 21592
is:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uc + ud
	Gu = m.G35
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)))
	Gw = m.Env.PyErr_Format(m, Gv, uc+44210, b+288)
	a = m.M
	g7 = j9
	goto x
ir:
	ud = 102944
	goto is
in:
	e7 = m.T0[kc].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if e7 == 0 {
		w5 = 1
		goto bM
	}
	um = 0
	Gy = m.T0[kc].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	Gz = Fn11412(m, Gy, 2)
	a = m.M
	if !(um <= Gz) {
		b0 = N
		b1 = j
		a2 = bQ
		b2 = f
		b3 = 2288
		b4 = e
		b5 = h
		b6 = c
		b7 = d
		b8 = k
		b9 = f
		ca = u
		cb = i
		cc = bk
		cd = bl
		ce = e7
		cf = um
		goto d
	}
	un = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < un {
		D = bQ
		A = e7
		goto I
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = uo
	if uo != 0 {
		D = bQ
		A = e7
		goto I
	}
	up = bQ
	uq = N
	ur = e7
	goto dn
im:
	GC = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[216])))
	GD = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(GD)+72))
	if uu == 0 {
		goto it
	}
	GE = m.T0[uu].(func(*base.Module, int32, int32) int32)(m, bo, ut)
	a = m.M
	ai = GE
iu:
	if ai != 0 {
		goto iv
	}
	fp = 0
	fq = j
	fr = bo
	fs = f
	ft = 2289
	fu = e
	fv = h
	fw = c
	fx = d
	fy = k
	fz = f
	fA = u
	fB = i
	fC = D
	fD = A
	goto l
it:
	GF = m.Env.PyObject_GetAttr(m, bo, ut)
	a = m.M
	ai = GF
	goto iu
iv:
	uv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < uv {
		goto dp
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = uw
	if uw != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dp:
	ux = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ux {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ux + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ai
	aA = m.Env.PyObject_VectorcallMethod(m, GH, b+416, int32(-2147483646), int32(0))
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uy {
		goto aI
	}
	kd = uy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		uA = kd
		goto ix
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uz {
		goto aI
	}
	uA = uz
ix:
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = uB
	if uB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	gQ = 0
	uC = 2289
	if aA == gQ {
		kE = uC
		kF = gQ
		goto at
	}
	GI = m.G23
	if aA == GI {
		goto dq
	}
	GJ = m.G24
	if aA == GJ {
		goto dq
	}
	GK = m.G5
	if aA != GK {
		goto iy
	}
dq:
	GL = m.G23
	uF = base.B2i32(aA == GL)
iz:
	uG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < uG {
		goto dr
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = uH
	if uH != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dr:
	if uF == 0 {
		goto iA
	}
	uI = 2290
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[214])))
	bp = Fn11250(m, GN)
	a = m.M
	if bp == 0 {
		kE = uI
		kF = gQ
		goto at
	}
	GO = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[216])))
	GP = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(GP)+72))
	if uK == 0 {
		goto iB
	}
	GQ = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, bp, uJ)
	a = m.M
	x = GQ
iC:
	if x != 0 {
		goto iD
	}
	aS = uI
	aT = gQ
	aU = bp
	aV = 0
	goto c
iy:
	uD = 0
	uE = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if uD <= uE {
		uF = uE
		goto iz
	}
	aS = uC
	aT = 0
	aU = uD
	aV = aA
	goto c
a:
	wB = tI + 1
	H9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wB < H9 {
		j = am
		bk = D
		k = an
		j4 = j4 + 4
		tH = u
		gN = i
		bl = A
		tI = wB
		goto h2
	}
	goto h6
aJ:
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	am = ko
	an = kp
	goto a
iA:
	bS = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[229])))
	vi = Fn11483(m, A, He)
	a = m.M
	if bS <= vi {
		goto iE
	}
	vj = 0
	aS = 2294
	aT = bS
	aU = vj
	aV = vj
	goto c
iB:
	GR = m.Env.PyObject_GetAttr(m, bp, uJ)
	a = m.M
	x = GR
	goto iC
iD:
	uL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uL {
		goto ds
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = uM
	if uM != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ds:
	uN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < uN {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = uN + 1
iF:
	uO = 2290
	uP = 0
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[214])))
	bq = Fn11250(m, GT)
	a = m.M
	if bq == uP {
		goto bO
	}
	GU = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[216])))
	GV = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	uR = *(*int32)(unsafe.Add(a, uint32(GV)+72))
	if uR == 0 {
		goto iG
	}
	GW = m.T0[uR].(func(*base.Module, int32, int32) int32)(m, bq, uQ)
	a = m.M
	aj = GW
iH:
	if aj != 0 {
		goto iI
	}
	b0 = x
	b1 = j
	a2 = x
	b2 = f
	b3 = uO
	b4 = e
	b5 = h
	b6 = c
	b7 = d
	b8 = k
	b9 = f
	ca = u
	cb = i
	cc = D
	cd = A
	ce = 0
	cf = bq
	goto d
iG:
	GX = m.Env.PyObject_GetAttr(m, bq, uQ)
	a = m.M
	aj = GX
	goto iH
iI:
	uS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < uS {
		goto dt
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = uT
	if uT != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dt:
	uU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < uU {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = uU + 1
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	uV = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aj
	e8 = m.Env.PyObject_VectorcallMethod(m, GZ, b+416, int32(-2147483645), int32(0))
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < uW {
		goto aK
	}
	ke = uW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ke
	if ke != 0 {
		uY = ke
		goto iK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < uX {
		goto aK
	}
	uY = uX
iK:
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = uZ
	if uZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	if e8 == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e8
	G2 = m.G1
	G3 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = x
	aB = m.Env.PyObject_VectorcallMethod(m, G3, b+416, int32(-2147483646), int32(0))
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < u0 {
		goto du
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = u1
	if u1 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
du:
	u2 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < u2 {
		goto dv
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = u3
	if u3 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dv:
	u4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < u4 {
		goto dw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = u5
	if u5 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
dw:
	u6 = 2290
	if aB == 0 {
		kf = 0
		aS = u6
		aT = kf
		aU = kf
		aV = kf
		goto c
	}
	G4 = m.G23
	if aB == G4 {
		goto dx
	}
	G7 = m.G24
	if aB == G7 {
		goto dx
	}
	G8 = m.G5
	if aB != G8 {
		goto iL
	}
dx:
	G9 = m.G23
	u9 = base.B2i32(aB == G9)
iM:
	va = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < va {
		goto dy
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vb
	if vb != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dy:
	if u9 == 0 {
		am = j
		an = k
		goto a
	}
	vc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vc {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vc + 1
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	Ha = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[243])))
	if bR != 0 {
		goto iO
	}
	g5 = l0
	g6 = 2292
	goto y
iL:
	u7 = 0
	u8 = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if u8 < u7 {
		bU = u6
		bV = u7
		bW = aB
		goto e
	}
	u9 = u8
	goto iM
iO:
	vd = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < vd {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = vd + 1
iP:
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[244])))
	gR = m.Env.PyObject_VectorcallMethod(m, Hc, b+416, int32(-2147483645), bR)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ve {
		goto dz
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = vf
	if vf != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dz:
	if gR == 0 {
		g5 = 0
		g6 = 2292
		goto y
	}
	vg = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < vg {
		am = j
		an = k
		goto a
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = vh
	if vh == 0 {
		ko = j
		kp = k
		kq = gR
		goto aJ
	}
	am = j
	an = k
	goto a
iE:
	if vi == 0 {
		am = j
		an = k
		goto a
	}
	if iU != 0 {
		vm = base.B2i32(l3 == F5)
		goto dA
	}
	vk = 0
	vl = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if vk <= vl {
		vm = vl
		goto dA
	}
	fi = 2295
	fj = vk
	goto p
dA:
	if vm == 0 {
		goto iQ
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < vn {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = vn + 1
iR:
	Hf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Hg = m.G28
	if Hf == Hg {
		goto iS
	}
	bT = l3
	gS = -2147483647
	fb = 0
	gT = j3
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fb
	aC = Fn11261(m, bT, gT, gS)
	a = m.M
	Fn11230(m, fb)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < vs {
		goto dB
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = vt
	if vt != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dB:
	fc = 0
	vu = 2295
	if aC == fc {
		fi = vu
		fj = fc
		goto p
	}
	Hh = m.G23
	if aC == Hh {
		goto dC
	}
	Hi = m.G24
	if aC == Hi {
		goto dC
	}
	Hj = m.G5
	if aC != Hj {
		goto iT
	}
dC:
	Hk = m.G23
	vw = base.B2i32(aC == Hk)
iU:
	vx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vx {
		goto dD
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = vy
	if vy != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dD:
	if vw == 0 {
		goto iV
	}
iQ:
	vz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vz {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vz + 1
iW:
	vA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+56))
	if vB == 0 {
		goto iX
	}
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+4))
	if vC != 0 {
		goto iY
	}
iX:
	Hl = *(*int32)(unsafe.Add(a, uint32(vA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Hl
	Hm = m.G1
	Hn = m.G15
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)))
	Hp = m.Env.PyErr_Format(m, Ho, Hm+60018, b+208)
	a = m.M
	vR = 2299
iZ:
	aS = vR
	aT = bS
	aU = l0
	aV = 0
	goto c
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	o = m.Env.PyObject_VectorcallMethod(m, HJ, b+416, int32(-2147483645), int32(0))
	a = m.M
	Fn11230(m, l0)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < vS {
		goto dE
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = vT
	if vT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dE:
	if o == 0 {
		kE = c0
		kF = bS
		goto at
	}
	vU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	HK = m.G29
	if vU == HK {
		goto i1
	}
	HL = m.G12
	if vU != HL {
		goto i2
	}
	vV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if vV != 2 {
		fe = vV
		goto dF
	}
	vW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(vW)))
	vX = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < vX {
		vY = vW
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = vX + 1
	HM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	vY = HM
i3:
	kj = *(*int32)(unsafe.Add(a, uint32(vY)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(kj)))
	if vZ <= 1073741823 {
		v5 = gV
		v6 = vZ
		km = kj
		goto dG
	}
	ff = gV
	fg = kj
dH:
	v7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v7 {
		aD = ff
		aR = fg
		goto J
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v8
	if v8 == 0 {
		we = ff
		wf = o
		wg = fg
		goto dI
	}
	aD = ff
	aR = fg
J:
	wh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wh {
		goto dJ
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wi
	if wi != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dJ:
	wj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < wj {
		goto dK
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = wk
	if wk != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dK:
	HX = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[221])))
	HY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wm = *(*int32)(unsafe.Add(a, uint32(HY)+72))
	if wm == 0 {
		goto i4
	}
	HZ = m.T0[wm].(func(*base.Module, int32, int32) int32)(m, l0, wl)
	a = m.M
	al = HZ
i5:
	wn = 2300
	if al == 0 {
		kC = wn
		kD = bS
		goto au
	}
	H1 = m.G23
	if al == H1 {
		goto dL
	}
	H2 = m.G24
	if al == H2 {
		goto dL
	}
	H3 = m.G5
	if al != H3 {
		goto i6
	}
dL:
	H4 = m.G23
	wq = base.B2i32(al == H4)
i7:
	wr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wr {
		goto dM
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ws
	if ws != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dM:
	if wq == 0 {
		goto K
	}
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = wt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aD
	wu = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = H5
	H6 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[234])))
	gX = Fn11261(m, H6, j3, -2147483646)
	a = m.M
	if gX != 0 {
		goto i8
	}
	kC = 2301
	kD = wt
	goto au
iY:
	c0 = 2299
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[232])))
	fd = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, i, HH)
	a = m.M
	if fd != 0 {
		goto i0
	}
	vR = c0
	goto iZ
iV:
	Hq = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[221])))
	Hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vE = *(*int32)(unsafe.Add(a, uint32(Hr)+72))
	if vE == 0 {
		goto i9
	}
	Hs = m.T0[vE].(func(*base.Module, int32, int32) int32)(m, l0, vD)
	a = m.M
	ak = Hs
ja:
	vF = 2296
	if ak == 0 {
		fi = vF
		fj = fc
		goto p
	}
	Hu = m.G23
	if ak == Hu {
		goto dN
	}
	Hv = m.G24
	if ak == Hv {
		goto dN
	}
	Hw = m.G5
	if ak != Hw {
		goto jb
	}
dN:
	Hx = m.G23
	vI = base.B2i32(ak == Hx)
jc:
	vJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < vJ {
		goto dO
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = vK
	if vK != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dO:
	if vI == 0 {
		am = j
		an = k
		goto a
	}
	Hy = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[239])))
	Hz = m.G5
	if ki == Hz {
		goto jd
	}
	vL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	HA = *(*int32)(unsafe.Add(a, uint32(vL)+84))
	HB = m.G11
	if vL == HB {
		goto dP
	}
	if HA&268435456 == 0 {
		goto dP
	}
jd:
	HC = m.Env.PyNumber_Remainder(m, ki, i)
	a = m.M
	cZ = HC
je:
	vM = 2297
	if cZ == 0 {
		fi = vM
		fj = fc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cZ
	gU = Fn11261(m, HF, j3, -2147483647)
	a = m.M
	vN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < vN {
		goto dQ
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = vO
	if vO != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dQ:
	if gU == 0 {
		fi = vM
		fj = fc
		goto p
	}
	vP = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < vP {
		am = j
		an = k
		goto a
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = vQ
	if vQ == 0 {
		ko = j
		kp = k
		kq = gU
		goto aJ
	}
	am = j
	an = k
	goto a
iS:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	vo = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vo {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = vo + 1
jf:
	vp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < vp {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = vp + 1
jg:
	kg = 2
	kh = b + 416
	vq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < vq {
		bT = e9
		gS = kg
		fb = fa
		gT = kh
		goto aL
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = vr
	if vr != 0 {
		bT = e9
		gS = kg
		fb = fa
		gT = kh
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	bT = e9
	gS = kg
	fb = fa
	gT = kh
	goto aL
iT:
	vv = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	if 0 <= vv {
		vw = vv
		goto iU
	}
	bU = vu
	bV = 0
	bW = aC
	goto e
i9:
	Ht = m.Env.PyObject_GetAttr(m, l0, vD)
	a = m.M
	ak = Ht
	goto ja
jb:
	vG = 0
	vH = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if vH < vG {
		bU = vF
		bV = vG
		bW = ak
		goto e
	}
	vI = vH
	goto jc
dP:
	HD = m.Env.PyUnicode_Format(m, ki, i)
	a = m.M
	cZ = HD
	goto je
dI:
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
	aD = we
	aR = wg
	goto J
i2:
	O = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if O == 0 {
		bU = c0
		bV = bS
		bW = o
		goto e
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dR:
	HU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(HU)+112))
	br = m.T0[kn].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if br != 0 {
		goto jh
	}
	wX = 0
	goto bP
dG:
	*(*int32)(unsafe.Add(a, uint32(km))) = v6 + 1
	ff = v5
	fg = km
	goto dH
ji:
	gW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	v3 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < v3 {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = v3 + 1
jj:
	kl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	v4 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741824 <= v4 {
		ff = gW
		fg = kl
		goto dH
	}
	v5 = gW
	v6 = v4
	km = kl
	goto dG
dF:
	if fe < 3 {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	HN = m.G1
	HO = m.G35
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	HQ = m.Env.PyErr_Format(m, HP, HN+102482, b+224)
	a = m.M
	bU = c0
	bV = bS
	bW = o
	goto e
i1:
	v0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v0 == 2 {
		goto ji
	}
	fe = v0
	goto dF
jk:
	kk = 0
	if fe < kk {
		bU = c0
		bV = kk
		bW = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fe
	v1 = m.G1
	if fe == 1 {
		goto jl
	}
	v2 = 21592
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v1 + v2
	HR = m.G35
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	HT = m.Env.PyErr_Format(m, HS, v1+44210, b+240)
	a = m.M
	bU = c0
	bV = kk
	bW = o
	goto e
jl:
	v2 = 102944
	goto jm
jh:
	fh = m.T0[kn].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if fh == 0 {
		wX = 1
		goto bP
	}
	wb = 0
	HV = m.T0[kn].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	HW = Fn11412(m, HV, 2)
	a = m.M
	if !(wb <= HW) {
		b0 = O
		b1 = j
		a2 = br
		b2 = f
		b3 = 2299
		b4 = e
		b5 = h
		b6 = c
		b7 = d
		b8 = k
		b9 = f
		ca = u
		cb = i
		cc = D
		cd = A
		ce = fh
		cf = wb
		goto d
	}
	wc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < wc {
		aD = br
		aR = fh
		goto J
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = wd
	if wd != 0 {
		aD = br
		aR = fh
		goto J
	}
	we = br
	wf = O
	wg = fh
	goto dI
i4:
	H0 = m.Env.PyObject_GetAttr(m, l0, wl)
	a = m.M
	al = H0
	goto i5
i6:
	wo = 0
	wp = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if wo <= wp {
		wq = wp
		goto i7
	}
	wH = wn
	wI = wo
	wJ = 0
	wK = al
	goto bS
K:
	wx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < wx {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = wx + 1
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	wy = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[235])))
	gY = m.Env.PyObject_VectorcallMethod(m, H8, b+416, int32(-2147483645), wy)
	a = m.M
	Fn11230(m, l0)
	a = m.M
	if gY != 0 {
		goto jo
	}
	kC = 2302
	kD = wy
	goto au
i8:
	wv = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < wv {
		goto K
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = ww
	if ww != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	goto K
jo:
	wz = *(*int32)(unsafe.Add(a, uint32(gY)))
	if !(wz <= 1073741823) {
		am = aD
		an = aR
		goto a
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = wA
	if wA != 0 {
		am = aD
		an = aR
		goto a
	}
	ko = aD
	kp = aR
	kq = gY
	goto aJ
h1:
	wC = kr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = wC
	if wC != 0 {
		bs = gZ
		bt = h
		bu = d
		bv = g0
		bw = g1
		bx = g2
		by = g3
		bz = g4
		bA = f
		goto f
	}
	ks = gZ
	kt = f
	ku = h
	kv = d
	kw = g0
	kx = g1
	ky = g2
	kz = g3
	kA = g4
	kB = f
	goto av
fe:
	w2 = 102944
	goto ff
fc:
	w9 = 102944
	goto fd
e9:
	xi = 102944
	goto fa
eF:
	xT = 102944
	goto eG
er:
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk == 0 {
		goto jp
	}
	It = m.G17
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	Iv = m.Env.PyErr_GivenExceptionMatches(m, yk, Iu)
	a = m.M
	if Iv == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jp:
	yl = Fn11271(m, lB)
	a = m.M
	if yl == 0 {
		goto aY
	}
	aZ = yl
	goto bi
es:
	Iz = m.Env.PyObject_GetAttr(m, aZ, ym)
	a = m.M
	ao = Iz
	goto et
eu:
	yo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < yo {
		goto dS
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = yp
	if yp != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dS:
	yq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < yq {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = yq + 1
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = g
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ao
	yr = 0
	aE = m.Env.PyObject_VectorcallMethod(m, IB, b+416, int32(-2147483646), yr)
	a = m.M
	ys = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ys {
		goto aM
	}
	lC = ys + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lC
	if lC != 0 {
		yu = lC
		goto jr
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < yt {
		goto aM
	}
	yu = yt
jr:
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = yv
	if yv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aM:
	if aE == 0 {
		zI = yr
		goto aX
	}
	IC = m.G23
	if aE == IC {
		goto dT
	}
	ID = m.G24
	if aE == ID {
		goto dT
	}
	IE = m.G5
	if aE != IE {
		goto js
	}
dT:
	IF = m.G23
	y4 = base.B2i32(aE == IF)
	goto a1
js:
	yw = 0
	yx = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if yw <= yx {
		y4 = yx
		goto a1
	}
	lD = 0
	yF = lD
	yG = aE
	yH = 2265
	yI = yw
	yJ = lD
	yK = lD
	goto a6
d8:
	y9 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[245])))
	za = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < za {
		aF = lV
		goto a3
	}
	zb = lV
	zc = za
	zd = y9 + 964072
	goto d9
ed:
	zo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < zo {
		goto dU
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = zp
	if zp != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dU:
	zq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < zq {
		goto dV
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = zr
	if zr != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dV:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = zs
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = fG
	hx = Fn11261(m, IT, b+440, -2147483647)
	a = m.M
	zt = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < zt {
		goto dW
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = zu
	if zu != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
dW:
	if hx == 0 {
		a0 = 0
		cy = l2
		cz = aF
		cA = b
		cB = a0
		cC = a0
		cD = g
		cE = 2266
		cF = a0
		cG = a0
		cH = a0
		cI = a0
		cJ = a0
		cK = zs
		cL = a0
		cM = a0
		goto i
	}
	zv = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < zv {
		hy = aF
		goto u
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = zw
	if zw != 0 {
		hy = aF
		goto u
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	hy = aF
	goto u
}
