//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p20"
	"unsafe"
)

func Fn773(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, c, D, e, E, F, f, g, h int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	k = m.G5
	l = m.Env.PyDict_SetItem(m, b, j, k)
	a = m.M
	if l < 0 {
		goto a
	}
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = m.G10
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	D = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e {
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	return c
b:
	h = m.G1
	Fn775(m, h+81036, 15, h+2437)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn4753(m *base.Module, l0 int32) int32 {
	a := m.M
	var aQ, xW, b, xX, h8, xY, xZ, x0, h9, ia, cQ, a8, ib, ic, id, ie int32
	var ig, ih, dT, x1, x2, x3, x4, dU, ii, dV, ij, x5, dW, x6, cR, dX int32
	var x7, ik, dY, il, im, dZ, in, io, d0, G, bs, ip, iq, d1, x8, x9 int32
	var a9, cS, aR, ya, yb, ir, is, yc, it, iu, d2, bt, yd, ye, d3, d4 int32
	var cT, d5, cU, cV, d6, d7, cW, d8, yf, yg, iv, iw, cX, yh, cY, ix int32
	var iy, yi, iz, iA, d9, cZ, iB, yj, iC, iD, ea, iE, iF, iG, iH, iI int32
	var iJ, eb, yk, yl, ym, iK, iL, c0, ec, ed, yn, yo, yp, iM, iN, iO int32
	var iP, yq, bu, bv, iQ, iR, iS, iT, iU, yr, iV, ys, yt, c1, yu, yv int32
	var iW, bw, iX, iY, iZ, i0, yw, yx, i1, yy, yz, yA, yB, i2, ee, yC int32
	var yD, yE, yF, ef, yG, yH, i3, i4, yI, yJ, i5, yK, i6, yL, i7, yM int32
	var i8, yN, i9, yO, ja, eg, yP, eh, c2, yQ, yR, c3, jb, bx, jc, yS int32
	var yT, yU, ei, jd, je, ej, jf, yV, D, yW, c4, jg, yX, ek, jh, ji int32
	var by, yY, yZ, c5, jj, jk, y0, y1, y2, el, jl, jm, bz, y3, y4, c6 int32
	var jn, jo, y5, y6, y7, em, jp, jq, bA, y8, y9, c7, jr, js, za, zb int32
	var zc, en, jt, ju, c8, jv, zd, c9, bB, jw, jx, jy, eo, jz, ze, zf int32
	var zg, ep, jA, jB, eq, zh, er, bC, zi, zj, zk, es, jC, jD, et, eu int32
	var jE, jF, jG, jH, zl, C, zm, da, ev, zn, jI, ew, zo, zp, zq, ex int32
	var jJ, jK, ey, jL, jM, db, bD, zr, zs, ez, jN, zt, zu, zv, eA, jO int32
	var jP, dc, zw, zx, zy, zz, eB, zA, zB, zC, zD, dd, zE, zF, zG, zH int32
	var jQ, zI, zJ, zK, zL, eC, zM, zN, zO, zP, zQ, zR, zS, eD, eE, eF int32
	var jR, zT, zU, jS, eG, jT, jU, jV, jW, zV, zW, zX, zY, eH, jX, jY int32
	var de, zZ, z0, eI, eJ, jZ, z1, z2, j0, eK, j1, j2, j3, j4, z3, z4 int32
	var z5, z6, eL, j5, j6, df, z7, z8, eM, eN, j7, z9, Aa, j8, eO, j9 int32
	var ka, kb, kc, Ab, Ac, Ad, Ae, eP, kd, ke, eQ, ba, Af, Ag, Ah, Ai int32
	var Aj, eR, kf, bE, kg, Ak, Al, Am, eS, kh, ki, eT, An, Ao, bF, Ap int32
	var kj, Aq, kk, Ar, As, I, dg, dh, eU, kl, km, bG, At, Au, ad, Av int32
	var kn, Aw, ko, Ax, Ay, aS, kp, kq, Az, AA, bH, AB, kr, ks, kt, ku int32
	var kv, AC, AD, AE, eV, kw, kx, ky, kz, di, kA, kB, kC, kD, AF, AG int32
	var bI, AH, kE, AI, kF, AJ, AK, eW, kG, kH, eX, kI, kJ, kK, AL, AM int32
	var kL, eY, bJ, AN, AO, AP, AQ, bb, kM, AR, AS, AT, AU, AV, AW, eZ int32
	var kN, kO, kP, kQ, e0, kR, kS, kT, dj, kU, kV, e1, AX, AY, ae, AZ int32
	var kW, A0, kX, A1, A2, e2, kY, kZ, k0, k1, A3, A4, bc, bK, A5, A6 int32
	var A7, A8, bd, k2, A9, Ba, Bb, Bc, Bd, Be, Bf, k3, k4, k5, k6, e3 int32
	var k7, k8, k9, dk, la, lb, aT, af, e4, Bg, Bh, ag, Bi, lc, Bj, ld int32
	var Bk, Bl, ah, le, lf, Bm, Bn, be, lg, bL, Bo, Bp, Bq, Br, e5, Bs int32
	var Bt, Bu, Bv, Bw, Bx, By, lh, li, e6, lj, lk, ll, lm, dl, ln, lo int32
	var dm, Bz, BA, bM, e7, BB, lp, BC, lq, BD, BE, ai, e8, lr, ls, lt int32
	var BF, BG, lu, bN, BH, BI, BJ, BK, e9, BL, BM, BN, BO, BP, BQ, fa int32
	var lv, lw, fb, lx, ly, lz, lA, aU, dn, lB, lC, fc, fd, BR, BS, BT int32
	var BU, fe, ff, BV, BW, BX, BY, bO, BZ, B0, B1, B2, fg, lD, B3, lE int32
	var B4, B5, B6, B7, fh, lF, lG, do, lH, B8, B9, aj, Ca, lI, Cb, lJ int32
	var Cc, Cd, K, lK, lL, lM, lN, Ce, lO, dp, Cf, Cg, Ch, Ci, lP, lQ int32
	var bP, lR, lS, Cj, lT, Ck, Cl, fi, lU, lV, aV, Cm, Cn, Co, Cp, lW int32
	var lX, Cq, lY, dq, lZ, l1, fj, i, j, l2, l3, Cr, Cs, Ct, l4, l5 int32
	var Cu, Cv, Cw, Cx, l6, l7, Cy, Cz, CA, CB, l8, l9, CC, CD, CE, CF int32
	var ma, mb, CG, CH, CI, CJ, mc, md, CK, CL, CM, CN, me, mf, CO, CP int32
	var CQ, CR, mg, mh, CS, CT, CU, CV, mi, mj, CW, CX, CY, CZ, mk, ml int32
	var C0, C1, C2, C3, mm, mn, C4, C5, C6, C7, mo, mp, C8, C9, Da, Db int32
	var mq, mr, Dc, Dd, De, Df, ms, mt, Dg, Dh, Di, Dj, mu, mv, Dk, Dl int32
	var Dm, Dn, mw, mx, Do, Dp, Dq, Dr, my, mz, Ds, Dt, Du, Dv, mA, mB int32
	var Dw, Dx, Dy, Dz, mC, mD, DA, DB, DC, DD, mE, mF, DE, DF, DG, DH int32
	var mG, mH, DI, DJ, DK, DL, mI, mJ, DM, DN, DO, DP, mK, mL, DQ, DR int32
	var DS, DT, mM, mN, DU, DV, DW, DX, mO, mP, DY, DZ, D0, D1, mQ, mR int32
	var D2, D3, D4, D5, mS, mT, D6, D7, D8, D9, mU, mV, Ea, Eb, Ec, Ed int32
	var mW, mX, Ee, Ef, Eg, Eh, mY, mZ, Ei, Ej, Ek, El, m0, m1, Em, En int32
	var Eo, Ep, m2, m3, Eq, Er, Es, Et, m4, m5, Eu, Ev, Ew, Ex, m6, m7 int32
	var Ey, Ez, EA, EB, m8, m9, EC, ED, EE, EF, na, nb, EG, EH, EI, EJ int32
	var nc, nd, EK, EL, EM, EN, ne, nf, EO, EP, EQ, ER, ng, nh, ES, ET int32
	var EU, EV, ni, nj, EW, EX, EY, EZ, nk, nl, E0, E1, E2, E3, nm, nn int32
	var E4, E5, E6, E7, no, np, E8, E9, Fa, Fb, nq, nr, Fc, Fd, Fe, Ff int32
	var ns, nt, Fg, Fh, Fi, Fj, nu, nv, Fk, Fl, Fm, Fn, nw, nx, Fo, Fp int32
	var Fq, Fr, ny, nz, Fs, Ft, Fu, Fv, nA, nB, Fw, Fx, Fy, Fz, nC, nD int32
	var FA, FB, FC, FD, nE, nF, FE, FF, FG, FH, nG, nH, FI, FJ, FK, FL int32
	var nI, nJ, FM, FN, FO, FP, nK, nL, FQ, FR, FS, FT, nM, nN, FU, FV int32
	var FW, FX, nO, nP, FY, FZ, F0, F1, nQ, nR, F2, F3, F4, F5, nS, nT int32
	var F6, F7, F8, F9, nU, nV, Ga, Gb, Gc, Gd, nW, nX, Ge, Gf, Gg, Gh int32
	var nY, nZ, Gi, Gj, Gk, Gl, n0, n1, Gm, Gn, Go, Gp, n2, n3, Gq, Gr int32
	var Gs, Gt, n4, n5, Gu, Gv, Gw, Gx, n6, n7, Gy, Gz, GA, GB, n8, n9 int32
	var GC, GD, GE, GF, oa, ob, GG, GH, GI, GJ, oc, GK, GL, GM, GN, od int32
	var GO, GP, GQ, GR, oe, GS, GT, GU, GV, of, GW, GX, GY, GZ, og, G4 int32
	var Ha, Hb, Hc, oh, Hd, He, Hf, Hg, oi, Hh, Hi, Hj, Hk, oj, Hl, Hm int32
	var Hn, Ho, ok, Hp, Hq, Hr, Hs, ol, Ht, Hu, Hv, Hw, om, Hx, Hy, Hz int32
	var HA, on, HB, HC, HD, HE, oo, HF, HG, HH, HI, op, HJ, HK, HL, HM int32
	var oq, HN, HO, HP, HQ, or, HR, HS, HT, HU, os, HV, HW, HX, HY, ot int32
	var HZ, H0, H1, H2, ou, H3, H4, H5, H6, ov, H7, H8, H9, Ia, ow, Ib int32
	var Ic, Id, Ie, ox, If, Ig, Ih, Ii, oy, Ij, Ik, Il, Im, oz, In, Io int32
	var Ip, Iq, oA, Ir, Is, It, Iu, oB, Iv, Iw, Ix, Iy, oC, Iz, IA, IB int32
	var IC, oD, ID, IE, IF, IG, oE, oF, IH, II, IJ, IK, fk, oG, oH, fl int32
	var IL, IM, fm, oI, fn, IN, IO, IP, fo, oJ, oK, IQ, IR, fp, bf, oL int32
	var oM, IS, oN, bQ, H, fq, oO, oP, oQ, fr, oR, fs, oS, oT, oU, oV int32
	var IT, aW, ft, oW, IU, IV, IW, dr, oX, oY, fu, IX, IY, IZ, fv, I0 int32
	var oZ, o0, I1, I2, I3, I4, fw, o1, o2, o3, o4, fx, o5, o6, o7, o8 int32
	var o9, I5, I6, ak, I7, pa, I8, pb, I9, Ja, fy, fz, pc, pd, Jb, fA int32
	var pe, fB, E, fC, pf, pg, ph, Jc, pi, o, fD, pj, pk, pl, fE, pm int32
	var fF, Jd, fG, q, bR, pn, Je, Jf, po, pp, fH, p, pq, fI, Jg, Jh int32
	var Ji, ds, fJ, Jj, Jk, Jl, pr, Jm, Jn, ps, pt, fK, pu, pv, fL, bS int32
	var Jo, Jp, Jq, Jr, fM, Js, Jt, Ju, fN, pw, fO, Jv, Jw, Jx, px, py int32
	var Jy, Jz, pz, pA, fP, pB, pC, fQ, bT, JA, JB, JC, JD, fR, JE, fS int32
	var JF, JG, JH, pD, pE, JI, JJ, pF, pG, fT, pH, pI, fU, bU, JK, JL int32
	var JM, JN, fV, JO, fW, JP, JQ, JR, pJ, pK, JS, JT, pL, pM, fX, pN int32
	var pO, fY, bV, JU, JV, JW, JX, fZ, JY, f0, JZ, J0, J1, pP, pQ, J2 int32
	var J3, pR, pS, f1, pT, pU, f2, bW, J4, J5, J6, J7, f3, J8, f4, J9 int32
	var Ka, Kb, pV, pW, Kc, Kd, pX, pY, f5, pZ, p0, f6, bX, Ke, Kf, Kg int32
	var Kh, f7, Ki, f8, Kj, Kk, Kl, p1, p2, Km, Kn, p3, p4, f9, p5, p6 int32
	var ga, bY, Ko, Kp, Kq, Kr, gb, Ks, gc, Kt, Ku, Kv, p7, p8, Kw, Kx int32
	var p9, qa, gd, qb, qc, ge, gf, qd, Ky, Kz, KA, KB, KC, qe, KD, KE int32
	var KF, KG, KH, gg, KI, KJ, KK, KL, bZ, KM, KN, KO, KP, J, KQ, KR int32
	var gh, qf, gi, qg, gj, qh, qi, gk, KS, KT, KU, qj, KV, KW, qk, ql int32
	var qm, qn, b0, KX, KY, KZ, K0, L, qo, K1, K2, gl, qp, gm, K3, K4 int32
	var K5, qq, K6, K7, qr, qs, qt, qu, b1, K8, K9, bg, La, Lb, qv, qw int32
	var qx, gn, qy, qz, qA, qB, Lc, N, Ld, Le, gp, qC, gq, Lf, Lg, Lh int32
	var qD, Li, Lj, qE, qF, qG, qH, Lk, O, Ll, Lm, gr, qI, gs, Ln, Lo int32
	var Lp, qJ, Lq, Lr, qK, qL, qM, qN, b2, Ls, Lt, Lu, Lv, P, Lw, Lx int32
	var gt, qO, gu, Ly, Lz, LA, qP, LB, LC, qQ, qR, qS, qT, b3, LD, LE int32
	var LF, LG, al, qU, LH, gv, LI, LJ, LK, qV, LL, LM, qW, qX, qY, qZ int32
	var b4, LN, LO, LP, LQ, Q, q0, LR, LS, gw, q1, gx, LT, LU, LV, q2 int32
	var LW, LX, q3, q4, q5, q6, b5, LY, LZ, L0, L3, am, q7, L4, gy, L6 int32
	var Ma, Mb, q8, Mc, Md, q9, ra, rb, rc, b6, Me, Mf, Mg, Mh, F, rd int32
	var Mi, dt, Mj, Mk, re, Ml, Mm, b7, Mn, rf, Mo, rg, Mp, Mq, gz, gA int32
	var rh, ri, Mr, Ms, gB, Mt, Mu, Mv, rj, Mw, Mx, rk, rl, rm, rn, b8 int32
	var My, Mz, MA, MB, an, ro, MC, gC, MD, ME, MF, rp, MG, MH, rq, rr int32
	var rs, rt, b9, MI, MJ, MK, ML, R, ru, MM, MN, gD, MO, MP, MQ, rv int32
	var MR, MS, rw, rx, ry, rz, ca, MT, MU, MV, MW, gE, rA, MX, MY, MZ int32
	var rB, M0, M1, M2, aX, gF, rC, rD, gG, M3, M4, M5, rE, M6, M7, rF int32
	var rG, rH, rI, gH, cb, M8, M9, Na, Nb, aY, Nc, Nd, Ne, Nf, Ng, aZ int32
	var Nh, rJ, rK, rL, gI, Ni, Nj, Nk, rM, Nl, Nm, rN, rO, rP, Nn, No int32
	var ao, Np, rQ, Nq, rR, Nr, Ns, a0, rS, rT, rU, Nt, Nu, rV, rW, rX int32
	var gJ, rY, rZ, r0, r1, Nv, ap, r2, Nw, gK, Nx, Ny, Nz, r3, NA, NB int32
	var r4, r5, r6, r7, cc, NC, ND, NE, NF, aq, r8, NG, gL, NH, NI, NJ int32
	var r9, NK, NL, sa, sb, sc, sd, se, NM, ar, sf, NN, gM, NO, NP, NQ int32
	var sg, NR, NS, sh, si, sj, sk, cd, NT, NU, NV, NW, as, sl, NX, gN int32
	var NY, NZ, N0, sm, N1, N2, sn, so, sp, sq, sr, N3, N4, N5, ss, N6 int32
	var N7, st, at, su, sv, sw, N8, sx, N9, Oa, sy, sz, sA, sB, Ob, Oc int32
	var Od, sC, Oe, Of, sD, au, sE, sF, sG, Og, sH, Oh, Oi, sI, sJ, sK int32
	var sL, Oj, Ok, Ol, Om, av, On, sM, sN, sO, sP, Oo, Op, Oq, sQ, sR int32
	var gO, sS, sT, gP, sU, sV, sW, sX, sY, ce, Or, Os, Ot, Ou, aw, Ov int32
	var Ow, gQ, sZ, s0, s1, Ox, Oy, Oz, s2, s3, OA, OB, ax, OC, s4, OD int32
	var s5, OE, OF, gR, s6, s7, OG, OH, OI, s8, gS, s9, ta, du, cf, OJ int32
	var OK, OL, OM, gT, ON, OO, tb, gU, tc, OP, td, te, tf, OQ, OR, OS int32
	var gV, tg, th, ti, OT, OU, gW, OV, OW, OX, tj, gX, tk, tl, OY, OZ int32
	var cg, O0, tm, O1, tn, O2, O3, a1, a2, to, gY, tp, tq, tr, O4, O5 int32
	var ts, tt, tu, tv, ch, O6, O7, O8, O9, ay, Pa, Pb, gZ, tw, tx, ty int32
	var Pc, Pd, Pe, tz, tA, tB, tC, Pf, Pg, bh, g0, Ph, Pi, Pj, tD, tE int32
	var Pk, Pl, az, Pm, tF, Pn, tG, Po, Pp, g1, tH, tI, Pq, Pr, Ps, tJ int32
	var g2, tK, tL, dv, ci, Pt, Pu, Pv, Pw, g3, Px, tM, tN, Py, Pz, PA int32
	var PB, g4, tO, tP, tQ, PC, PD, g5, PE, PF, PG, g6, tR, tS, cj, PH int32
	var PI, PJ, PK, g7, PL, PM, ck, PN, PO, tT, dw, dx, PP, PQ, tU, PR int32
	var PS, PT, PU, tV, g8, PV, PW, cl, tW, PX, PY, PZ, g9, tX, tY, tZ int32
	var P0, P1, ha, P2, P3, t0, hb, t1, t2, dy, cm, P4, P5, P6, P7, hc int32
	var P8, P9, dz, Qa, Qb, t3, hd, he, Qc, Qd, t4, hf, Qe, Qf, cn, t5 int32
	var Qg, Qh, Qi, hg, t6, t7, Qj, Qk, hh, t8, t9, Ql, Qm, Qn, hi, ua int32
	var ub, uc, Qo, Qp, hj, Qq, Qr, Qs, hk, ud, ue, uf, ug, Qt, Qu, co int32
	var uh, ui, uj, Qv, uk, Qw, Qx, ul, um, hl, un, uo, up, Qy, Qz, uq int32
	var a3, cp, QA, QB, aA, dA, dB, ur, hm, hn, us, QC, QD, ho, ut, uu int32
	var hp, QE, QF, uv, uw, ux, QG, QH, QI, QJ, hq, uy, uz, dC, QK, QL int32
	var cq, hr, QM, uA, QN, uB, QO, QP, a4, hs, uC, uD, uE, uF, uG, uH int32
	var uI, uJ, a5, uK, uL, uM, uN, z, uO, uP, QQ, y, ht, hu, QR, uQ int32
	var QS, QT, r, QU, hv, uR, QV, QW, QX, dD, uS, uT, dE, uU, uV, cr int32
	var QY, QZ, Q0, Q1, aB, Q2, Q3, Q4, Q5, uW, Q6, Q7, uX, uY, uZ, u0 int32
	var u1, cs, Q8, Q9, Ra, Rb, aC, Rc, Rd, Re, Rf, u2, Rg, Rh, u3, u4 int32
	var u5, u6, u7, ct, Ri, Rj, Rk, Rl, aD, Rm, Rn, Ro, Rp, u8, Rq, Rr int32
	var u9, va, vb, vc, vd, cu, Rs, Rt, Ru, Rv, aE, Rw, Rx, Ry, Rz, ve int32
	var RA, RB, vf, vg, vh, vi, vj, cv, RC, RD, RE, RF, aF, RG, RH, RI int32
	var RJ, vk, RK, RL, vl, vm, vn, vo, vp, cw, RM, RN, RO, RP, S, RQ int32
	var RR, RS, RT, RU, RV, vq, RW, RX, vr, vs, vt, vu, vv, cx, RY, RZ int32
	var R0, R1, aG, R2, R3, R4, R5, vw, R6, R7, vx, vy, vz, vA, cy, R8 int32
	var R9, Sa, Sb, hw, hx, Sc, vB, Sd, Se, Sf, a6, hy, vC, vD, Sg, Sh int32
	var Si, vE, Sj, Sk, vF, vG, vH, vI, vJ, hz, cz, Sl, Sm, Sn, So, bi int32
	var Sp, Sq, Sr, Ss, a7, St, vK, vL, vM, Su, Sv, Sw, vN, Sx, Sy, vO int32
	var vP, vQ, vR, vS, cA, Sz, SA, SB, SC, aH, SD, SE, SF, SG, vT, SH int32
	var SI, vU, vV, vW, vX, SJ, SK, SL, aI, vY, SM, SN, hA, vZ, v0, hB int32
	var v1, SO, SP, SQ, v2, v3, v4, v5, v6, v7, hC, v8, v9, wa, cB, SR int32
	var SS, ST, SU, hD, SV, SW, wb, hE, wc, SX, wd, we, wf, SY, SZ, S0 int32
	var hF, wg, wh, wi, S1, S2, hG, wj, wk, S3, S4, S5, hH, wl, wm, wn int32
	var cC, S6, S7, S8, S9, hI, Ta, Tb, dF, Tc, Td, wo, hJ, hK, Te, Tf int32
	var wp, hL, Tg, Th, cD, wq, Ti, Tj, Tk, hM, wr, ws, wt, cE, Tl, Tm int32
	var Tn, To, hN, Tp, wu, wv, Tq, Tr, Ts, Tt, hO, ww, wx, wy, cF, Tu int32
	var Tv, Tw, Tx, hP, Ty, Tz, dG, TA, TB, wz, hQ, hR, TC, TD, wA, hS int32
	var TE, TF, cG, wB, TG, TH, TI, hT, wC, wD, wE, cH, TJ, TK, TL, TM int32
	var hU, TN, TO, wF, hV, wG, TP, wH, wI, wJ, TQ, TR, TS, hW, wK, wL int32
	var wM, hX, wN, wO, wP, TT, TU, TV, wQ, wR, TW, TX, TY, TZ, hY, wS int32
	var wT, aJ, wU, cI, cJ, cK, hZ, wV, wW, wX, wY, wZ, w0, aK, aL, aM int32
	var aN, w1, w2, cL, w3, w4, w5, w6, w7, w8, w9, xa, dH, dI, xb, h0 int32
	var xc, xd, xe, xf, h1, xg, xh, xi, xj, bj, bk, xk, A, B, xl, xm int32
	var xn, bl, bm, bn, bo, xo, bp, bq, br, T, U, V, u, v, w, x int32
	var xp, k, l, n, h2, h3, W, h4, h5, xq, xr, xs, xt, s, t, xu int32
	var dJ, dK, dL, dM, xv, T1, T2, T3, xw, xx, xy, xz, xA, dN, aO, aP int32
	var dO, c, d, e, f, g, h, dP, xB, xC, X, Y, Z, aa, ab, ac int32
	var dQ, xD, xE, cM, cN, cO, xF, cP, xG, dR, xH, xI, xJ, xK, xL, xM int32
	var xN, xO, xP, xQ, T4, xR, T5, T6, h6, xS, dS, T7, xT, xU, T8, T9 int32
	var Ua, Ub, Uc, Ud, xV, h7 int32
	var Ue, Uf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x5, AR, A9, Bs, BL, B3, I0, Js, JE, JO, JY, J8, Ki, Ks, KQ, K1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ld, Ll, Lw, LH, LR, L4, Mi, MC, MM, MN, MX, MZ, Nc, Nd, Nw, NG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NN, NX, On, Ov, ON, Pa, Px, PL, P8, Q2, Rc, Rm, Rw, RG, RQ, RS
	_, _, _, _, _, _, _, _, _, _ = R2, Sc, Sp, SD, SM, SV, Ta, Tp, Ty, TN
	aQ = 0
	xW = m.G0
	b = xW - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	xX = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[6])))
	if h8 == aQ {
		goto cM
	}
	if h8 == l0 {
		h7 = aQ
		goto M
	}
	xY = m.G1
	xZ = m.G6
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	m.Env.PyErr_SetString(m, x0, xY+99028)
	a = m.M
	h7 = -1
M:
	m.G0 = b + 272
	return h7
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h9 + 1
cN:
	ia = m.G1
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[6]))) = l0
	cQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[7]))) = cQ
	a8 = 1
	if cQ == 0 {
		goto A
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ib {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ib + 1
cO:
	ic = m.G1
	id = m.Env.PyImport_AddModuleRef(m, ic+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[8]))) = id
	if id == 0 {
		goto A
	}
	ie = m.G1
	ig = m.Env.PyImport_AddModuleRef(m, ie+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[9]))) = ig
	if ig == 0 {
		goto A
	}
	ih = 0
	dT = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[6])))
	x2 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[8])))
	x3 = m.Env.PyObject_SetAttrString(m, x1, dT+84169, x2)
	a = m.M
	if x3 < ih {
		aO = ih
		aP = a8
		goto h
	}
	x4 = m.G7
	dU = *(*int32)(unsafe.Add(a, uint32(x4)))
	if dU&-65536 == 51314688 {
		goto N
	}
	ii = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dU)>>(uint(ii)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dV + 9856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dV + 46433
	ij = b + 64
	x5 = m.Env.PyOS_snprintf(m, ij, int32(200), dV+68343, b+ii)
	a = m.M
	dW = 0
	x6 = m.Env.PyErr_WarnEx(m, dW, ij, int32(1))
	a = m.M
	if dW <= x6 {
		goto N
	}
	cR = 0
	c = dW
	d = cR
	e = cR
	f = 1
	g = cR
	h = cR
a:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dP == 0 {
		X = c
		Y = d
		Z = e
		aa = f
		ab = g
		ac = h
		goto i
	}
	xB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < xB {
		X = c
		Y = d
		Z = e
		aa = f
		ab = g
		ac = h
		goto i
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = xC
	if xC != 0 {
		X = c
		Y = d
		Z = e
		aa = f
		ab = g
		ac = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	X = c
	Y = d
	Z = e
	aa = f
	ab = g
	ac = h
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dQ == 0 {
		goto B
	}
	xD = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < xD {
		goto B
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = xE
	if xE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
B:
	cM = X
	cN = Y
	cO = Z
	xF = aa
	cP = ab
	xG = ac
cP:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dR == 0 {
		goto C
	}
	xH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < xH {
		goto C
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = xI
	if xI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
C:
	if cM == 0 {
		goto D
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < xJ {
		goto D
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = xK
	if xK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
D:
	if cN == 0 {
		goto E
	}
	xL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xL {
		goto E
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xM
	if xM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
E:
	if cO == 0 {
		goto F
	}
	xN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < xN {
		goto F
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = xO
	if xO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
F:
	if cP == 0 {
		goto G
	}
	xP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < xP {
		goto G
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = xQ
	if xQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	T4 = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[6])))
	if xR == 0 {
		goto cQ
	}
	T5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[7])))
	if xG^1|base.B2i32(T6 == 0) != 0 {
		dS = xR
		goto cR
	}
	h6 = m.G1
	Fn4766(m, h6+9851, xF, h6+922)
	a = m.M
	xS = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[6])))
	if xS == 0 {
		goto j
	}
	dS = xS
cR:
	T7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[6]))) = 0
	xT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < xT {
		goto j
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = xU
	if xU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
j:
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[6])))
	if Ud != 0 {
		goto cS
	}
	xV = -1
cT:
	h7 = xV
	goto M
h:
	dO = 0
	c = aO
	d = dO
	e = dO
	f = aP
	g = dO
	h = dO
	goto a
A:
	aO = 0
	aP = a8
	goto h
N:
	dX = 0
	x7 = m.G1
	ik = m.Env.PyTuple_New(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[10]))) = ik
	if ik == dX {
		aO = dX
		aP = a8
		goto h
	}
	dY = 0
	il = m.G1
	im = m.Env.PyBytes_FromStringAndSize(m, il+104833, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[11]))) = im
	if im == dY {
		aO = dY
		aP = a8
		goto h
	}
	dZ = 0
	in = m.G1
	io = m.Env.PyUnicode_FromStringAndSize(m, in+104833, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[12]))) = io
	if io == dZ {
		aO = dZ
		aP = a8
		goto h
	}
	d0 = 0
	G = m.Env.PyBytes_FromStringAndSize(m, d0, int32(11280))
	a = m.M
	if G == d0 {
		aO = d0
		aP = a8
		goto h
	}
	bs = G + 16
	ip = 0
	iq = ip
	d1 = ip
cU:
	x8 = m.G1
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(x8+400400+d1))))
	a9 = iq
	cS = x9 | 65280
	aR = d1 + 1
cV:
	if cS&1 == 0 {
		goto cW
	}
	ya = m.G1
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(ya+400400+aR))))
	*(*uint8)(unsafe.Add(a, uint32(bs+a9))) = uint8(yb)
	ir = 1
	cU = a9 + ir
	cV = aR + ir
cX:
	if 11280 <= uint32(cU) {
		goto cY
	}
	if cS&512 == 0 {
		iq = cU
		d1 = cV
		goto cU
	}
	a9 = cU
	cS = int32(uint32(cS) >> 1)
	aR = cV
	goto cV
cY:
	if cV != 7600 {
		goto cZ
	}
	d6 = 0
	d7 = d6
	cW = d6
	d8 = d6
c0:
	yf = m.G1
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(yf+398432+cW))))
	iv = yg & 1023
	iw = 0
	cX = m.Env.PyUnicode_DecodeUTF8(m, bs+d7, iv, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	if cX == iw {
		cY = cX
		goto O
	}
	if uint32(d8) < 143 {
		cY = cX
		goto O
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	yh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cY = yh
O:
	if cY != 0 {
		goto c1
	}
	ix = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ix {
		goto u
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iy
	if iy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	aO = 0
	aP = 1
	goto h
cW:
	is = aR + 2
	yc = m.G1
	it = yc + 400400 + aR
	iu = int32(*(*int8)(unsafe.Add(a, uint32(it))))
	d2 = iu & 255
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(it+1))))
	if iu <= -1 {
		goto c2
	}
	d3 = is
	d4 = d2
	cT = bt
P:
	d5 = cT + 3
	if d5 == 0 {
		goto c3
	}
	base.MemoryCopy(m, bs+a9, bs+(a9-(d4+cT))+-3, d5)
c3:
	cU = d5 + a9
	cV = d3
	goto cX
c2:
	if !(base.I32_extend8_s(bt) < 0) {
		d3 = is
		d4 = bt<<2&384 + d2
		cT = bt & 31
		goto P
	}
	yd = m.G1
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(yd+400400+aR+2))))
	d3 = aR + 3
	d4 = bt<<7&16256 + d2
	cT = ye
	goto P
Q:
	dN = 0
	c = dN
	d = dN
	e = xA
	f = xw
	g = dN
	h = dN
	goto a
R:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aO = 0
	aP = xz
	goto h
cZ:
	T1 = m.G1
	T2 = m.G6
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)))
	m.Env.PyErr_SetString(m, T3, T1+67512)
	a = m.M
	xw = 1
	xx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < xx {
		xA = 0
		goto Q
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = xy
	if xy != 0 {
		xA = 0
		goto Q
	}
	xz = xw
	goto R
c4:
	d9 = iz
	cZ = -184
c5:
	iB = m.G1
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(iB+400208+cZ+184))))
	iC = yj & 511
	iD = m.Env.PyBytes_FromStringAndSize(m, bs+d9, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iB+916820+cZ+2312))) = iD
	if iD != 0 {
		goto c6
	}
	ea = 1
	iE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iE {
		s = ea
		t = 0
		goto c
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iF
	iG = 0
	if iF == iG {
		xz = ea
		goto R
	}
	s = ea
	t = iG
c:
	xu = 0
	dJ = xu
	dK = xu
	dL = s
	dM = t
H:
	xv = 0
	c = dJ
	d = dK
	e = xv
	f = dL
	g = xv
	h = dM
	goto a
c1:
	yi = m.G1
	*(*int32)(unsafe.Add(a, uint32(yi+916820+cW+356))) = cY
	iz = d7 + iv
	iA = d8 + 1
	if iA != 443 {
		d7 = iz
		cW = cW + 4
		d8 = iA
		goto c0
	}
	goto c4
c7:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		goto S
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	eb = 356
c8:
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk+916820+eb)))
	ym = m.Env.PyObject_Hash(m, yl)
	a = m.M
	if ym == -1 {
		goto u
	}
	iK = eb + 4
	if iK != 2312 {
		eb = iK
		goto c8
	}
	iL = m.G1
	c0 = 0
	ec = iL + 919132
	ed = iL + 407998
c9:
	if 8 < uint32(c0) {
		goto da
	}
	yn = m.G1
	yo = int32(*(*int8)(unsafe.Add(a, uint32(yn+408001+c0))))
	iM = yo
db:
	iN = m.Env.PyLong_FromLong(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec))) = iN
	if iN == 0 {
		goto u
	}
	iO = c0 + 1
	if iO != 102 {
		c0 = iO
		ec = ec + 4
		ed = ed + 2
		goto c9
	}
	iP = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if iP == 0 {
		goto v
	}
	yq = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, yq+94257, int32(9))
	a = m.M
	if bu == 0 {
		goto v
	}
	bv = m.Env.PyObject_GetItem(m, iP, bu)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iQ {
		goto T
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iR
	if iR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
T:
	if bv == 0 {
		goto v
	}
	iS = m.Env.PyObject_IsTrue(m, bv)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iT {
		goto U
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iU
	if iU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
U:
	if iS == -1 {
		goto v
	}
	yr = m.G1
	*(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[13]))) = iS
dc:
	c1 = 0
	yu = m.Env.PyErr_Occurred(m)
	a = m.M
	if yu != 0 {
		W = c1
		goto f
	}
	yv = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yv
	iW = 1
	bw = m.Env.PyTuple_Pack(m, iW, b)
	a = m.M
	if bw == 0 {
		goto dd
	}
	iX = m.G1
	iY = Fn4754(m, 0, iX+746912, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[14]))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iZ {
		i1 = iY
		goto de
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = i0
	if i0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
df:
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[14])))
	i1 = yx
de:
	if i1 != 0 {
		goto dg
	}
dd:
	yy = m.Env.PyErr_Occurred(m)
	a = m.M
	if yy != 0 {
		h4 = c1
		h5 = iW
		goto I
	}
dg:
	yz = m.Env.PyErr_Occurred(m)
	a = m.M
	if yz != 0 {
		W = c1
		goto f
	}
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[15])))
	if yB == 0 {
		goto dh
	}
	i2 = 0
	ee = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[6])))
	yD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[16])))
	yE = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	yF = m.Env.PyObject_SetAttr(m, yC, yD, yE)
	a = m.M
	if yF < i2 {
		h3 = i2
		goto J
	}
dh:
	ef = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ef == 0 {
		W = c1
		goto f
	}
	yG = m.G1
	yH = m.Env.PyDict_GetItemString(m, ef, yG+9856)
	a = m.M
	if yH != 0 {
		goto di
	}
	i3 = 0
	i4 = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[6])))
	yJ = m.Env.PyDict_SetItemString(m, ef, i4+9856, yI)
	a = m.M
	if yJ < i3 {
		W = i3
		goto f
	}
di:
	i5 = 0
	yK = Fn4755(m)
	a = m.M
	if yK < i5 {
		W = i5
		goto f
	}
	i6 = 0
	yL = Fn4756(m)
	a = m.M
	if yL < i6 {
		W = i6
		goto f
	}
	i7 = 0
	yM = Fn4757(m)
	a = m.M
	if yM < i7 {
		W = i7
		goto f
	}
	i8 = 0
	yN = Fn4758(m)
	a = m.M
	if yN < i8 {
		W = i8
		goto f
	}
	i9 = 0
	yO = Fn4759(m)
	a = m.M
	if yO < i9 {
		W = i9
		goto f
	}
	ja = 0
	eg = 1
	yP = Fn4760(m)
	a = m.M
	if ja <= yP {
		goto dj
	}
	eh = 0
	c = ja
	d = eh
	e = eh
	f = 1
	g = eh
	h = eg
	goto a
c6:
	iH = cZ + 4
	if iH != 0 {
		d9 = d9 + iC
		cZ = iH
		goto c5
	}
	goto c7
da:
	yp = int32(*(*int16)(unsafe.Add(a, uint32(ed))))
	iM = yp
	goto db
V:
	xt = 0
	c = xq
	d = xr
	e = xt
	f = xs
	g = xt
	h = 1
	goto a
I:
	xq = h4
	xr = 0
	xs = h5
	goto V
v:
	iV = 1
	ys = m.G1
	*(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[13]))) = iV
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt == 0 {
		goto dc
	}
	h4 = 0
	h5 = iV
	goto I
f:
	h4 = W
	h5 = 1
	goto I
J:
	xq = 0
	xr = h3
	xs = 1
	goto V
dj:
	c2 = 0
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[18])))
	c3 = Fn4761(m, yR, c2, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	jb = 52
	if c3 == c2 {
		k = c2
		l = jb
		n = eg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	bx = 0
	jc = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[7])))
	yT = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[18])))
	yU = m.Env.PyDict_SetItem(m, yS, yT, c3)
	a = m.M
	if yU < bx {
		c = bx
		d = bx
		e = bx
		f = jb
		g = bx
		h = eg
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jd = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jd {
		goto W
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = je
	if je != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
W:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	jf = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yV
	D = 1
	yW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[18])))
	c4 = Fn4761(m, yW, b+64, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	jg = 53
	if c4 == ej {
		k = ej
		l = jg
		n = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	yX = Fn4762(m, c4)
	a = m.M
	if yX < 0 {
		s = jg
		t = D
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jh {
		goto X
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ji
	if ji != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
X:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[20])))
	c5 = Fn4761(m, yZ, by, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	jj = 55
	if c5 == by {
		k = by
		l = jj
		n = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	jk = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[7])))
	y1 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[20])))
	y2 = m.Env.PyDict_SetItem(m, y0, y1, c5)
	a = m.M
	if y2 < 0 {
		s = jj
		t = D
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jl = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jl {
		goto Y
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jm
	if jm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
Y:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[21])))
	c6 = Fn4761(m, y4, bz, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	jn = 56
	if c6 == bz {
		k = bz
		l = jn
		n = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	jo = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[7])))
	y6 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[21])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, c6)
	a = m.M
	if y7 < 0 {
		s = jn
		t = D
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jp {
		goto Z
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jq
	if jq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[22])))
	c7 = Fn4761(m, y9, bA, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	jr = 57
	if c7 == bA {
		k = bA
		l = jr
		n = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	js = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[7])))
	zb = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[22])))
	zc = m.Env.PyDict_SetItem(m, za, zb, c7)
	a = m.M
	if zc < 0 {
		s = jr
		t = D
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jt = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ju
	if ju != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aa:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	jv = m.G1
	Ue = *(*int64)(unsafe.Add(a, uint32(jv)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ue
	zd = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[24])))
	c9 = Fn4761(m, zd, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	bB = 58
	if c9 == c8 {
		T = c8
		U = bB
		V = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c9
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[25])))
	jy = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[23])))
	eo = Fn4763(m, c9, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	if eo == 0 {
		bp = c8
		bq = bB
		br = D
		goto m
	}
	jz = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[7])))
	zg = m.Env.PyDict_SetItem(m, zf, jy, eo)
	a = m.M
	if zg < jz {
		k = jz
		l = bB
		n = D
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jA {
		goto ab
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jB
	if jB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ab:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	zh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	er = Fn4763(m, zh, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	if er == eq {
		k = eq
		l = bB
		n = D
		goto b
	}
	bC = 0
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[7])))
	zk = m.Env.PyDict_SetItem(m, zj, jx, er)
	a = m.M
	if zk < bC {
		c = bC
		d = bC
		e = bC
		f = bB
		g = bC
		h = D
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jC = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jC {
		goto ac
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = jD
	if jD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
ac:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jE = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jE {
		goto ad
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = jF
	if jF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ad:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jG
	jH = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zl
	C = 1
	zm = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[27])))
	da = Fn4761(m, zm, b+64, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	ev = 59
	if da == jG {
		T = et
		U = ev
		V = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = da
	zn = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[26])))
	ew = Fn4763(m, da, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	if ew == 0 {
		bp = et
		bq = ev
		br = C
		goto m
	}
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[7])))
	zq = m.Env.PyDict_SetItem(m, zp, jI, ew)
	a = m.M
	if zq < 0 {
		s = ev
		t = C
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jJ {
		goto ae
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = jK
	if jK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jL = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jL {
		goto af
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jM
	if jM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
af:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	bD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4764(m, bD, b+60, b+48, b+44)
	a = m.M
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[28])))
	ez = Fn4761(m, zs, db, db)
	a = m.M
	if ez == db {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	jN = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[7])))
	zu = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[28])))
	zv = m.Env.PyDict_SetItem(m, zt, zu, ez)
	a = m.M
	if zv < 0 {
		goto ag
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jO = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jO {
		goto ah
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = jP
	if jP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ah:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	zw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4752(m, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	zx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4752(m, zx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dc
	zy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4752(m, zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
dk:
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[28])))
	eD = Fn4769(m, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = 65
	eF = 0
	if eD == eF {
		T = eF
		U = eE
		V = C
		goto g
	}
	jR = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[29])))
	zU = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[30])))
	jS = Fn4770(m, eD, zT, zU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jS
	if jS == 0 {
		bp = eF
		bq = eE
		br = C
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jT = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jT {
		goto ai
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = jU
	if jU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ai:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jV
	jW = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[7])))
	zW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[29])))
	zX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zY = m.Env.PyDict_SetItem(m, zV, zW, zX)
	a = m.M
	if zY < jV {
		s = eE
		t = C
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jX = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jX {
		goto aj
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = jY
	if jY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
aj:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[28])))
	eI = Fn4769(m, z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eI
	eJ = 66
	if eI == de {
		T = de
		U = eJ
		V = C
		goto g
	}
	jZ = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[31])))
	z2 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[32])))
	j0 = Fn4770(m, eI, z1, z2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j0
	if j0 == 0 {
		bp = de
		bq = eJ
		br = C
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j1 {
		goto ak
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = j2
	if j2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ak:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j3
	j4 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[7])))
	z4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[31])))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z6 = m.Env.PyDict_SetItem(m, z3, z4, z5)
	a = m.M
	if z6 < j3 {
		s = eJ
		t = C
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j5 {
		goto al
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = j6
	if j6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
al:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[28])))
	eM = Fn4769(m, z8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eM
	eN = 67
	if eM == df {
		T = df
		U = eN
		V = C
		goto g
	}
	j7 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[33])))
	Aa = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[32])))
	j8 = Fn4770(m, eM, z9, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j8
	if j8 == 0 {
		bp = df
		bq = eN
		br = C
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < j9 {
		goto am
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ka
	if ka != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
am:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kb
	kc = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[7])))
	Ac = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[33])))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ae = m.Env.PyDict_SetItem(m, Ab, Ac, Ad)
	a = m.M
	if Ae < kb {
		s = eN
		t = C
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kd = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kd {
		goto an
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ke
	if ke != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
an:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eQ
	ba = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ag
	Uf = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Uf
	Ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ai
	Aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Aj
	eR = Fn4771(m, b+64, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	kf = 69
	if eR == eQ {
		k = eQ
		l = kf
		n = C
		goto b
	}
	bE = 0
	kg = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[7])))
	Al = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[40])))
	Am = m.Env.PyDict_SetItem(m, Ak, Al, eR)
	a = m.M
	if Am < bE {
		c = bE
		d = bE
		e = bE
		f = kf
		g = bE
		h = C
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kh = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kh {
		goto ao
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = ki
	if ki != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ao:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[40])))
	bF = Fn4769(m, Ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	if bF != 0 {
		goto dl
	}
	A = 71
	B = eT
e:
	xl = A
	xm = B
	xn = 1
dm:
	bl = 0
	bm = xl
	bn = xm
	bo = xn
o:
	xo = 0
	X = xo
	Y = xo
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	goto i
b:
	h2 = 0
	c = h2
	d = h2
	e = k
	f = l
	g = h2
	h = n
	goto a
d:
	xp = 0
	c = u
	d = v
	e = xp
	f = w
	g = xp
	h = x
	goto a
g:
	u = 0
	v = T
	w = U
	x = V
	goto d
m:
	dJ = 0
	dK = bp
	dL = bq
	dM = br
	goto H
ag:
	zz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4752(m, zz)
	a = m.M
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	zA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4752(m, zA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	zB = m.G3
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = Fn4765(m, bD, zC)
	a = m.M
	if zD != 0 {
		goto dn
	}
	jQ = 62
do:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	zK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4768(m, bD, zI, zJ, zK)
	a = m.M
	u = eB
	v = 0
	w = jQ
	x = C
	goto d
dp:
	zL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4752(m, zL)
	a = m.M
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eC
	zM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4752(m, zM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	zN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, zN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eC
	zO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	zP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4768(m, bD, zO, zP, zQ)
	a = m.M
	goto dk
dn:
	dd = m.G1
	Fn4766(m, dd+9856, 62, dd+922)
	a = m.M
	Fn4767(m, bD, b+56, b+52, b+40)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[7])))
	zF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[28])))
	zG = m.G5
	zH = m.Env.PyDict_SetItem(m, zE, zF, zG)
	a = m.M
	if 0 <= zH {
		goto dp
	}
	jQ = 64
	goto do
dl:
	Ap = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[41])))
	Aq = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(Aq)+72))
	if kk == 0 {
		goto dq
	}
	Ar = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, bF, kj)
	a = m.M
	I = Ar
dr:
	dg = 1
	dh = 71
	if I == 0 {
		bj = dh
		bk = dg
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kl {
		goto ap
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = km
	if km != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
ap:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[21])))
	ad = Fn4769(m, Au)
	a = m.M
	if ad == bG {
		u = I
		v = bG
		w = dh
		x = dg
		goto d
	}
	Av = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[42])))
	Aw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(Aw)+72))
	if ko == 0 {
		goto ds
	}
	Ax = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, ad, kn)
	a = m.M
	aS = Ax
dt:
	if aS != 0 {
		goto du
	}
	c = I
	d = bG
	e = ad
	f = dh
	g = 0
	h = dg
	goto a
dq:
	As = m.Env.PyObject_GetAttr(m, bF, kj)
	a = m.M
	I = As
	goto dr
n:
	xk = 0
	u = xk
	v = xk
	w = bj
	x = bk
	goto d
ds:
	Ay = m.Env.PyObject_GetAttr(m, ad, kn)
	a = m.M
	aS = Ay
	goto dt
du:
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto aq
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aq:
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[18])))
	bH = Fn4769(m, AA)
	a = m.M
	if bH == 0 {
		c = I
		d = bG
		e = 0
		f = dh
		g = aS
		h = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	AB = Fn4772(m, aS, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AB
	kr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kr {
		goto ar
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ks
	if ks != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ar:
	kt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kt {
		goto as
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ku
	if ku != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
as:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if kv != 0 {
		goto dv
	}
	xg = I
	xh = 71
	xi = 0
dw:
	xj = 0
	X = xg
	Y = xj
	Z = xj
	aa = xh
	ab = xi
	ac = 1
	goto i
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	AC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AC
	AD = Fn4772(m, I, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AD
	AE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, AE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kw = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kw {
		goto at
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kx
	if kx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ky {
		goto au
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kz
	if kz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di == 0 {
		kA = 0
		u = kA
		v = kA
		w = 71
		x = 1
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kB {
		goto av
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kC
	if kC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
av:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kD
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[23])))
	bI = Fn4769(m, AG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	if bI == 0 {
		A = 79
		B = kD
		goto e
	}
	AH = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[43])))
	AI = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if kF == 0 {
		goto dx
	}
	AJ = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, bI, kE)
	a = m.M
	eW = AJ
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	kG = 79
	if eW != 0 {
		goto dz
	}
	kH = 0
	u = kH
	v = kH
	w = kG
	x = 1
	goto d
dx:
	AK = m.Env.PyObject_GetAttr(m, bI, kE)
	a = m.M
	eW = AK
	goto dy
dz:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kI {
		goto aw
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = kJ
	if kJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aw:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kK
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[16])))
	kL = Fn4769(m, AM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kL
	if kL == 0 {
		A = 81
		B = kK
		goto e
	}
	eY = 1
	bJ = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[44])))
	AO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45])))
	AP = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7])))
	AQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	bb = Fn4773(m, bJ+746112, AN, AO, AP, AQ)
	a = m.M
	if bb == 0 {
		kM = 0
		u = kM
		v = kM
		w = 82
		x = eY
		goto d
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	AU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	AW = Fn4772(m, AV, b+64|4, -2147483645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AW
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kN {
		goto ax
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kO
	if kO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kP {
		goto ay
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kQ
	if kQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kR = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
az:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kT
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dj == kT {
		s = kG
		t = eY
		goto c
	}
	kU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kU {
		goto aA
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kV
	if kV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aA:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[23])))
	ae = Fn4769(m, AY)
	a = m.M
	if ae == 0 {
		u = e1
		v = 0
		w = 84
		x = eY
		goto d
	}
	AZ = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[43])))
	A0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(A0)+72))
	if kX == 0 {
		goto dA
	}
	A1 = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, ae, kW)
	a = m.M
	e2 = A1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	if e2 != 0 {
		goto dC
	}
	bl = 0
	bm = 84
	bn = ae
	bo = 1
	goto o
dA:
	A2 = m.Env.PyObject_GetAttr(m, ae, kW)
	a = m.M
	e2 = A2
	goto dB
dC:
	kY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kY {
		goto aB
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kZ
	if kZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	k0 = 1
	k1 = 0
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[16])))
	bc = Fn4769(m, A4)
	a = m.M
	if bc == 0 {
		u = k1
		v = 0
		w = 86
		x = k0
		goto d
	}
	bK = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[44])))
	A6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[45])))
	A7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	A8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
	bd = Fn4773(m, bK+746128, A5, A6, A7, A8)
	a = m.M
	if bd == 0 {
		k2 = 0
		c = k1
		d = k2
		e = k2
		f = 87
		g = bc
		h = k0
		goto a
	}
	A9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Be = Fn4772(m, Bd, b+64|4, -2147483645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, Bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k3 {
		goto aC
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k4
	if k4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aC:
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto aD
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < k7 {
		goto aE
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = k8
	if k8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
aE:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k9
	dk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dk != 0 {
		goto dD
	}
	xd = k9
	xe = 84
	xf = 1
dE:
	h1 = 0
	cM = xd
	cN = h1
	cO = h1
	xF = xe
	cP = h1
	xG = xf
	goto cP
dD:
	la = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < la {
		goto aF
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lb
	if lb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aF:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	af = 1
	e4 = 89
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[25])))
	ag = Fn4769(m, Bh)
	a = m.M
	if ag == aT {
		T = aT
		U = e4
		V = af
		goto g
	}
	Bi = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[43])))
	Bj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(Bj)+72))
	if ld == 0 {
		goto dF
	}
	Bk = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, ag, lc)
	a = m.M
	ah = Bk
dG:
	if ah != 0 {
		goto dH
	}
	u = ag
	v = aT
	w = e4
	x = af
	goto d
dF:
	Bl = m.Env.PyObject_GetAttr(m, ag, lc)
	a = m.M
	ah = Bl
	goto dG
dH:
	le = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < le {
		goto aG
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lf
	if lf != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	Bm = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[16])))
	be = Fn4769(m, Bn)
	a = m.M
	if be == 0 {
		lg = 0
		c = lg
		d = aT
		e = lg
		f = 91
		g = ah
		h = af
		goto a
	}
	bL = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	Bp = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45])))
	Bq = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	Br = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48])))
	e5 = Fn4773(m, bL+746144, Bo, Bp, Bq, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e5
	if e5 == 0 {
		c = be
		d = aT
		e = 0
		f = 92
		g = ah
		h = af
		goto a
	}
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bt
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	Bx = Fn4772(m, ah, b+64|4, -2147483645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4752(m, By)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lh {
		goto aH
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = li
	if li != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aH:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lj = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lj {
		goto aI
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lk
	if lk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ll {
		goto aJ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lm
	if lm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dl == 0 {
		s = e4
		t = af
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ln {
		goto aK
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lo
	if lo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aK:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[25])))
	bM = Fn4769(m, BA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	e7 = 94
	if bM == dm {
		T = dm
		U = e7
		V = af
		goto g
	}
	BB = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[43])))
	BC = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(BC)+72))
	if lq == 0 {
		goto dI
	}
	BD = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, bM, lp)
	a = m.M
	ai = BD
dJ:
	if ai == 0 {
		bp = dm
		bq = e7
		br = af
		goto m
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lr = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lr {
		goto aL
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ls
	if ls != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
aL:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lt
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[16])))
	lu = Fn4769(m, BG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lu
	if lu != 0 {
		goto dK
	}
	u = ai
	v = lt
	w = 96
	x = af
	goto d
dI:
	BE = m.Env.PyObject_GetAttr(m, bM, lp)
	a = m.M
	ai = BE
	goto dJ
dK:
	bN = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[44])))
	BI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[45])))
	BJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[7])))
	BK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	e9 = Fn4773(m, bN+746160, BH, BI, BJ, BK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	if e9 == 0 {
		xg = ai
		xh = 97
		xi = 0
		goto dw
	}
	BL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	BM = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BN
	BO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BO
	BP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = BP
	BQ = Fn4772(m, ai, b+64|4, -2147483645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BQ
	fa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lv = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lv {
		goto aM
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lw
	if lw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lx = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lx {
		goto aN
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = ly
	if ly != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lz {
		goto aO
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lA
	if lA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	aU = 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dn == 0 {
		s = e7
		t = aU
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lB {
		goto aP
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lC
	if lC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aP:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	fd = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[7])))
	BS = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[52])))
	BT = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[53])))
	BU = m.Env.PyDict_SetItem(m, BR, BS, BT)
	a = m.M
	if !(fc <= BU) {
		u = fc
		v = 0
		w = 99
		x = aU
		goto d
	}
	fe = 0
	ff = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[7])))
	BW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[54])))
	BX = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[55])))
	BY = m.Env.PyDict_SetItem(m, BV, BW, BX)
	a = m.M
	if !(fe <= BY) {
		u = fe
		v = 0
		w = 100
		x = aU
		goto d
	}
	bO = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[56])))
	B0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[45])))
	B1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[7])))
	B2 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57])))
	fg = Fn4773(m, bO+746176, BZ, B0, B1, B2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fg
	lD = 103
	if fg == 0 {
		dJ = fe
		dK = 0
		dL = lD
		dM = aU
		goto H
	}
	B3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	lE = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[7])))
	B5 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[56])))
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B7 = m.Env.PyDict_SetItem(m, B4, B5, B6)
	a = m.M
	if B7 < 0 {
		s = lD
		t = aU
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lF {
		goto aQ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = lG
	if lG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aQ:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	lH = 115
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[22])))
	aj = Fn4769(m, B9)
	a = m.M
	if aj == do {
		T = do
		U = lH
		V = aU
		goto g
	}
	Ca = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[58])))
	Cb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(Cb)+72))
	if lJ == 0 {
		goto dL
	}
	Cc = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, aj, lI)
	a = m.M
	K = Cc
dM:
	if K != 0 {
		goto dN
	}
	lK = 0
	c = lK
	d = do
	e = lK
	f = lH
	g = aj
	h = aU
	goto a
dL:
	Cd = m.Env.PyObject_GetAttr(m, aj, lI)
	a = m.M
	K = Cd
	goto dM
dN:
	lL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lL {
		goto aR
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lM
	if lM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	lN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lN {
		lO = K
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = lN + 1
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lO = Ce
dO:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lO
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[59])))
	Ch = m.Env.PyObject_VectorcallMethod(m, Cg, b+64, int32(-2147483647), dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, Ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	lP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lP {
		goto aS
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lQ
	if lQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP == 0 {
		A = 115
		B = dp
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lR {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = lR + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	lS = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cj
	lT = 0
	Ck = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[61])))
	Cl = m.Env.PyObject_VectorcallMethod(m, Ck, b+64, int32(-2147483646), lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cl
	Fn4752(m, bP)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lU = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lU {
		goto aT
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lV
	if lV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV == 0 {
		xd = lT
		xe = 115
		xf = 1
		goto dE
	}
	Cm = m.G9
	if aV == Cm {
		goto aU
	}
	Cn = m.G10
	if aV == Cn {
		goto aU
	}
	Co = m.G5
	if aV != Co {
		goto dQ
	}
aU:
	Cp = m.G9
	lY = base.B2i32(aV != Cp)
	dq = aV
dR:
	lZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lZ {
		goto aV
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = l1
	if l1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if lY != 0 {
		goto aW
	}
	fj = m.Env.X_PyDict_NewPresized(m, int32(95))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fj
	i = 1
	j = 117
	if fj == 0 {
		bj = j
		bk = i
		goto n
	}
	l2 = 0
	l3 = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[62])))
	Cs = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[63])))
	Ct = m.Env.PyDict_SetItem(m, fj, Cr, Cs)
	a = m.M
	if Ct < l2 {
		k = l2
		l = j
		n = i
		goto b
	}
	l4 = m.G1
	l5 = 0
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Cv = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[64])))
	Cw = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[65])))
	Cx = m.Env.PyDict_SetItem(m, Cu, Cv, Cw)
	a = m.M
	if Cx < l5 {
		k = l5
		l = j
		n = i
		goto b
	}
	l6 = m.G1
	l7 = 0
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Cz = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[66])))
	CA = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[67])))
	CB = m.Env.PyDict_SetItem(m, Cy, Cz, CA)
	a = m.M
	if CB < l7 {
		k = l7
		l = j
		n = i
		goto b
	}
	l8 = m.G1
	l9 = 0
	CC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CD = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[68])))
	CE = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[69])))
	CF = m.Env.PyDict_SetItem(m, CC, CD, CE)
	a = m.M
	if CF < l9 {
		k = l9
		l = j
		n = i
		goto b
	}
	ma = m.G1
	mb = 0
	CG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CH = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[70])))
	CI = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[71])))
	CJ = m.Env.PyDict_SetItem(m, CG, CH, CI)
	a = m.M
	if CJ < mb {
		k = mb
		l = j
		n = i
		goto b
	}
	mc = m.G1
	md = 0
	CK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CL = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[72])))
	CM = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[73])))
	CN = m.Env.PyDict_SetItem(m, CK, CL, CM)
	a = m.M
	if CN < md {
		k = md
		l = j
		n = i
		goto b
	}
	me = m.G1
	mf = 0
	CO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CP = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[74])))
	CQ = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[75])))
	CR = m.Env.PyDict_SetItem(m, CO, CP, CQ)
	a = m.M
	if CR < mf {
		k = mf
		l = j
		n = i
		goto b
	}
	mg = m.G1
	mh = 0
	CS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CT = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[76])))
	CU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[77])))
	CV = m.Env.PyDict_SetItem(m, CS, CT, CU)
	a = m.M
	if CV < mh {
		k = mh
		l = j
		n = i
		goto b
	}
	mi = m.G1
	mj = 0
	CW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CX = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[78])))
	CY = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[79])))
	CZ = m.Env.PyDict_SetItem(m, CW, CX, CY)
	a = m.M
	if CZ < mj {
		k = mj
		l = j
		n = i
		goto b
	}
	mk = m.G1
	ml = 0
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C1 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[80])))
	C2 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[81])))
	C3 = m.Env.PyDict_SetItem(m, C0, C1, C2)
	a = m.M
	if C3 < ml {
		k = ml
		l = j
		n = i
		goto b
	}
	mm = m.G1
	mn = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C5 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[82])))
	C6 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[83])))
	C7 = m.Env.PyDict_SetItem(m, C4, C5, C6)
	a = m.M
	if C7 < mn {
		k = mn
		l = j
		n = i
		goto b
	}
	mo = m.G1
	mp = 0
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C9 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[84])))
	Da = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[85])))
	Db = m.Env.PyDict_SetItem(m, C8, C9, Da)
	a = m.M
	if Db < mp {
		k = mp
		l = j
		n = i
		goto b
	}
	mq = m.G1
	mr = 0
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dd = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[86])))
	De = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[87])))
	Df = m.Env.PyDict_SetItem(m, Dc, Dd, De)
	a = m.M
	if Df < mr {
		k = mr
		l = j
		n = i
		goto b
	}
	ms = m.G1
	mt = 0
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dh = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[88])))
	Di = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[89])))
	Dj = m.Env.PyDict_SetItem(m, Dg, Dh, Di)
	a = m.M
	if Dj < mt {
		k = mt
		l = j
		n = i
		goto b
	}
	mu = m.G1
	mv = 0
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dl = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[90])))
	Dm = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[91])))
	Dn = m.Env.PyDict_SetItem(m, Dk, Dl, Dm)
	a = m.M
	if Dn < mv {
		k = mv
		l = j
		n = i
		goto b
	}
	mw = m.G1
	mx = 0
	Do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dp = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[92])))
	Dq = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[93])))
	Dr = m.Env.PyDict_SetItem(m, Do, Dp, Dq)
	a = m.M
	if Dr < mx {
		k = mx
		l = j
		n = i
		goto b
	}
	my = m.G1
	mz = 0
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dt = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[94])))
	Du = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[95])))
	Dv = m.Env.PyDict_SetItem(m, Ds, Dt, Du)
	a = m.M
	if Dv < mz {
		k = mz
		l = j
		n = i
		goto b
	}
	mA = m.G1
	mB = 0
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dx = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[96])))
	Dy = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[97])))
	Dz = m.Env.PyDict_SetItem(m, Dw, Dx, Dy)
	a = m.M
	if Dz < mB {
		k = mB
		l = j
		n = i
		goto b
	}
	mC = m.G1
	mD = 0
	DA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DB = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[98])))
	DC = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[99])))
	DD = m.Env.PyDict_SetItem(m, DA, DB, DC)
	a = m.M
	if DD < mD {
		k = mD
		l = j
		n = i
		goto b
	}
	mE = m.G1
	mF = 0
	DE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[100])))
	DG = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[101])))
	DH = m.Env.PyDict_SetItem(m, DE, DF, DG)
	a = m.M
	if DH < mF {
		k = mF
		l = j
		n = i
		goto b
	}
	mG = m.G1
	mH = 0
	DI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DJ = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[102])))
	DK = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[103])))
	DL = m.Env.PyDict_SetItem(m, DI, DJ, DK)
	a = m.M
	if DL < mH {
		k = mH
		l = j
		n = i
		goto b
	}
	mI = m.G1
	mJ = 0
	DM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DN = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[104])))
	DO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[105])))
	DP = m.Env.PyDict_SetItem(m, DM, DN, DO)
	a = m.M
	if DP < mJ {
		k = mJ
		l = j
		n = i
		goto b
	}
	mK = m.G1
	mL = 0
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DR = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[106])))
	DS = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[107])))
	DT = m.Env.PyDict_SetItem(m, DQ, DR, DS)
	a = m.M
	if DT < mL {
		k = mL
		l = j
		n = i
		goto b
	}
	mM = m.G1
	mN = 0
	DU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DV = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[108])))
	DW = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[109])))
	DX = m.Env.PyDict_SetItem(m, DU, DV, DW)
	a = m.M
	if DX < mN {
		k = mN
		l = j
		n = i
		goto b
	}
	mO = m.G1
	mP = 0
	DY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DZ = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[110])))
	D0 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[111])))
	D1 = m.Env.PyDict_SetItem(m, DY, DZ, D0)
	a = m.M
	if D1 < mP {
		k = mP
		l = j
		n = i
		goto b
	}
	mQ = m.G1
	mR = 0
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D3 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[112])))
	D4 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[113])))
	D5 = m.Env.PyDict_SetItem(m, D2, D3, D4)
	a = m.M
	if D5 < mR {
		k = mR
		l = j
		n = i
		goto b
	}
	mS = m.G1
	mT = 0
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D7 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[114])))
	D8 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[115])))
	D9 = m.Env.PyDict_SetItem(m, D6, D7, D8)
	a = m.M
	if D9 < mT {
		k = mT
		l = j
		n = i
		goto b
	}
	mU = m.G1
	mV = 0
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Eb = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[116])))
	Ec = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[117])))
	Ed = m.Env.PyDict_SetItem(m, Ea, Eb, Ec)
	a = m.M
	if Ed < mV {
		k = mV
		l = j
		n = i
		goto b
	}
	mW = m.G1
	mX = 0
	Ee = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ef = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[118])))
	Eg = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[119])))
	Eh = m.Env.PyDict_SetItem(m, Ee, Ef, Eg)
	a = m.M
	if Eh < mX {
		k = mX
		l = j
		n = i
		goto b
	}
	mY = m.G1
	mZ = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ej = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[120])))
	Ek = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[121])))
	El = m.Env.PyDict_SetItem(m, Ei, Ej, Ek)
	a = m.M
	if El < mZ {
		k = mZ
		l = j
		n = i
		goto b
	}
	m0 = m.G1
	m1 = 0
	Em = *(*int32)(unsafe.Add(a, uint32(b)+52))
	En = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[122])))
	Eo = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[123])))
	Ep = m.Env.PyDict_SetItem(m, Em, En, Eo)
	a = m.M
	if Ep < m1 {
		k = m1
		l = j
		n = i
		goto b
	}
	m2 = m.G1
	m3 = 0
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Er = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[124])))
	Es = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[125])))
	Et = m.Env.PyDict_SetItem(m, Eq, Er, Es)
	a = m.M
	if Et < m3 {
		k = m3
		l = j
		n = i
		goto b
	}
	m4 = m.G1
	m5 = 0
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ev = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[126])))
	Ew = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[127])))
	Ex = m.Env.PyDict_SetItem(m, Eu, Ev, Ew)
	a = m.M
	if Ex < m5 {
		k = m5
		l = j
		n = i
		goto b
	}
	m6 = m.G1
	m7 = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ez = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[128])))
	EA = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[129])))
	EB = m.Env.PyDict_SetItem(m, Ey, Ez, EA)
	a = m.M
	if EB < m7 {
		k = m7
		l = j
		n = i
		goto b
	}
	m8 = m.G1
	m9 = 0
	EC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ED = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[130])))
	EE = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[131])))
	EF = m.Env.PyDict_SetItem(m, EC, ED, EE)
	a = m.M
	if EF < m9 {
		k = m9
		l = j
		n = i
		goto b
	}
	na = m.G1
	nb = 0
	EG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EH = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[132])))
	EI = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[133])))
	EJ = m.Env.PyDict_SetItem(m, EG, EH, EI)
	a = m.M
	if EJ < nb {
		k = nb
		l = j
		n = i
		goto b
	}
	nc = m.G1
	nd = 0
	EK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EL = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[134])))
	EM = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[135])))
	EN = m.Env.PyDict_SetItem(m, EK, EL, EM)
	a = m.M
	if EN < nd {
		k = nd
		l = j
		n = i
		goto b
	}
	ne = m.G1
	nf = 0
	EO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EP = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[136])))
	EQ = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[137])))
	ER = m.Env.PyDict_SetItem(m, EO, EP, EQ)
	a = m.M
	if ER < nf {
		k = nf
		l = j
		n = i
		goto b
	}
	ng = m.G1
	nh = 0
	ES = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ET = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[138])))
	EU = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[139])))
	EV = m.Env.PyDict_SetItem(m, ES, ET, EU)
	a = m.M
	if EV < nh {
		k = nh
		l = j
		n = i
		goto b
	}
	ni = m.G1
	nj = 0
	EW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EX = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[140])))
	EY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[141])))
	EZ = m.Env.PyDict_SetItem(m, EW, EX, EY)
	a = m.M
	if EZ < nj {
		k = nj
		l = j
		n = i
		goto b
	}
	nk = m.G1
	nl = 0
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E1 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[142])))
	E2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[143])))
	E3 = m.Env.PyDict_SetItem(m, E0, E1, E2)
	a = m.M
	if E3 < nl {
		k = nl
		l = j
		n = i
		goto b
	}
	nm = m.G1
	nn = 0
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E5 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[144])))
	E6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[145])))
	E7 = m.Env.PyDict_SetItem(m, E4, E5, E6)
	a = m.M
	if E7 < nn {
		k = nn
		l = j
		n = i
		goto b
	}
	no = m.G1
	np = 0
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E9 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[146])))
	Fa = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[147])))
	Fb = m.Env.PyDict_SetItem(m, E8, E9, Fa)
	a = m.M
	if Fb < np {
		k = np
		l = j
		n = i
		goto b
	}
	nq = m.G1
	nr = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fd = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[148])))
	Fe = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[149])))
	Ff = m.Env.PyDict_SetItem(m, Fc, Fd, Fe)
	a = m.M
	if Ff < nr {
		k = nr
		l = j
		n = i
		goto b
	}
	ns = m.G1
	nt = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fh = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[150])))
	Fi = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[151])))
	Fj = m.Env.PyDict_SetItem(m, Fg, Fh, Fi)
	a = m.M
	if Fj < nt {
		k = nt
		l = j
		n = i
		goto b
	}
	nu = m.G1
	nv = 0
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fl = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[152])))
	Fm = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[153])))
	Fn = m.Env.PyDict_SetItem(m, Fk, Fl, Fm)
	a = m.M
	if Fn < nv {
		k = nv
		l = j
		n = i
		goto b
	}
	nw = m.G1
	nx = 0
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fp = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[154])))
	Fq = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[155])))
	Fr = m.Env.PyDict_SetItem(m, Fo, Fp, Fq)
	a = m.M
	if Fr < nx {
		k = nx
		l = j
		n = i
		goto b
	}
	ny = m.G1
	nz = 0
	Fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ft = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[156])))
	Fu = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[157])))
	Fv = m.Env.PyDict_SetItem(m, Fs, Ft, Fu)
	a = m.M
	if Fv < nz {
		k = nz
		l = j
		n = i
		goto b
	}
	nA = m.G1
	nB = 0
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fx = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[158])))
	Fy = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[159])))
	Fz = m.Env.PyDict_SetItem(m, Fw, Fx, Fy)
	a = m.M
	if Fz < nB {
		k = nB
		l = j
		n = i
		goto b
	}
	nC = m.G1
	nD = 0
	FA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FB = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[160])))
	FC = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[161])))
	FD = m.Env.PyDict_SetItem(m, FA, FB, FC)
	a = m.M
	if FD < nD {
		k = nD
		l = j
		n = i
		goto b
	}
	nE = m.G1
	nF = 0
	FE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[162])))
	FG = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[163])))
	FH = m.Env.PyDict_SetItem(m, FE, FF, FG)
	a = m.M
	if FH < nF {
		k = nF
		l = j
		n = i
		goto b
	}
	nG = m.G1
	nH = 0
	FI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FJ = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[164])))
	FK = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[165])))
	FL = m.Env.PyDict_SetItem(m, FI, FJ, FK)
	a = m.M
	if FL < nH {
		k = nH
		l = j
		n = i
		goto b
	}
	nI = m.G1
	nJ = 0
	FM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FN = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[166])))
	FO = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[167])))
	FP = m.Env.PyDict_SetItem(m, FM, FN, FO)
	a = m.M
	if FP < nJ {
		k = nJ
		l = j
		n = i
		goto b
	}
	nK = m.G1
	nL = 0
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FR = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[168])))
	FS = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[169])))
	FT = m.Env.PyDict_SetItem(m, FQ, FR, FS)
	a = m.M
	if FT < nL {
		k = nL
		l = j
		n = i
		goto b
	}
	nM = m.G1
	nN = 0
	FU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FV = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[170])))
	FW = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[171])))
	FX = m.Env.PyDict_SetItem(m, FU, FV, FW)
	a = m.M
	if FX < nN {
		k = nN
		l = j
		n = i
		goto b
	}
	nO = m.G1
	nP = 0
	FY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FZ = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[172])))
	F0 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[173])))
	F1 = m.Env.PyDict_SetItem(m, FY, FZ, F0)
	a = m.M
	if F1 < nP {
		k = nP
		l = j
		n = i
		goto b
	}
	nQ = m.G1
	nR = 0
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F3 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[174])))
	F4 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[175])))
	F5 = m.Env.PyDict_SetItem(m, F2, F3, F4)
	a = m.M
	if F5 < nR {
		k = nR
		l = j
		n = i
		goto b
	}
	nS = m.G1
	nT = 0
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F7 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[176])))
	F8 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[177])))
	F9 = m.Env.PyDict_SetItem(m, F6, F7, F8)
	a = m.M
	if F9 < nT {
		k = nT
		l = j
		n = i
		goto b
	}
	nU = m.G1
	nV = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[178])))
	Gc = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[179])))
	Gd = m.Env.PyDict_SetItem(m, Ga, Gb, Gc)
	a = m.M
	if Gd < nV {
		k = nV
		l = j
		n = i
		goto b
	}
	nW = m.G1
	nX = 0
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gf = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[180])))
	Gg = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[181])))
	Gh = m.Env.PyDict_SetItem(m, Ge, Gf, Gg)
	a = m.M
	if Gh < nX {
		k = nX
		l = j
		n = i
		goto b
	}
	nY = m.G1
	nZ = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gj = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[182])))
	Gk = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[183])))
	Gl = m.Env.PyDict_SetItem(m, Gi, Gj, Gk)
	a = m.M
	if Gl < nZ {
		k = nZ
		l = j
		n = i
		goto b
	}
	n0 = m.G1
	n1 = 0
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gn = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[184])))
	Go = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[169])))
	Gp = m.Env.PyDict_SetItem(m, Gm, Gn, Go)
	a = m.M
	if Gp < n1 {
		k = n1
		l = j
		n = i
		goto b
	}
	n2 = m.G1
	n3 = 0
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gr = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[185])))
	Gs = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[186])))
	Gt = m.Env.PyDict_SetItem(m, Gq, Gr, Gs)
	a = m.M
	if Gt < n3 {
		k = n3
		l = j
		n = i
		goto b
	}
	n4 = m.G1
	n5 = 0
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gv = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[187])))
	Gw = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[188])))
	Gx = m.Env.PyDict_SetItem(m, Gu, Gv, Gw)
	a = m.M
	if Gx < n5 {
		k = n5
		l = j
		n = i
		goto b
	}
	n6 = m.G1
	n7 = 0
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[189])))
	GA = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[190])))
	GB = m.Env.PyDict_SetItem(m, Gy, Gz, GA)
	a = m.M
	if GB < n7 {
		k = n7
		l = j
		n = i
		goto b
	}
	n8 = m.G1
	n9 = 0
	GC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GD = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[191])))
	GE = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[192])))
	GF = m.Env.PyDict_SetItem(m, GC, GD, GE)
	a = m.M
	if GF < n9 {
		k = n9
		l = j
		n = i
		goto b
	}
	oa = m.G1
	ob = 0
	GG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[193])))
	GI = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[194])))
	GJ = m.Env.PyDict_SetItem(m, GG, GH, GI)
	a = m.M
	if GJ < ob {
		k = ob
		l = j
		n = i
		goto b
	}
	oc = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GL = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[195])))
	GM = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[196])))
	GN = m.Env.PyDict_SetItem(m, GK, GL, GM)
	a = m.M
	if GN < 0 {
		goto w
	}
	od = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GP = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[197])))
	GQ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[198])))
	GR = m.Env.PyDict_SetItem(m, GO, GP, GQ)
	a = m.M
	if GR < 0 {
		goto w
	}
	oe = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GT = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[199])))
	GU = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[200])))
	GV = m.Env.PyDict_SetItem(m, GS, GT, GU)
	a = m.M
	if GV < 0 {
		goto w
	}
	of = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GX = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[201])))
	GY = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[202])))
	GZ = m.Env.PyDict_SetItem(m, GW, GX, GY)
	a = m.M
	if GZ < 0 {
		goto w
	}
	og = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ha = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[203])))
	Hb = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[204])))
	Hc = m.Env.PyDict_SetItem(m, G4, Ha, Hb)
	a = m.M
	if Hc < 0 {
		s = j
		t = i
		goto c
	}
	oh = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	He = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[205])))
	Hf = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[206])))
	Hg = m.Env.PyDict_SetItem(m, Hd, He, Hf)
	a = m.M
	if Hg < 0 {
		s = j
		t = i
		goto c
	}
	oi = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hi = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[207])))
	Hj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[208])))
	Hk = m.Env.PyDict_SetItem(m, Hh, Hi, Hj)
	a = m.M
	if Hk < 0 {
		s = j
		t = i
		goto c
	}
	oj = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hm = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[209])))
	Hn = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[210])))
	Ho = m.Env.PyDict_SetItem(m, Hl, Hm, Hn)
	a = m.M
	if Ho < 0 {
		s = j
		t = i
		goto c
	}
	ok = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hq = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[211])))
	Hr = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[212])))
	Hs = m.Env.PyDict_SetItem(m, Hp, Hq, Hr)
	a = m.M
	if Hs < 0 {
		s = j
		t = i
		goto c
	}
	ol = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hu = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[213])))
	Hv = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[214])))
	Hw = m.Env.PyDict_SetItem(m, Ht, Hu, Hv)
	a = m.M
	if Hw < 0 {
		s = j
		t = i
		goto c
	}
	om = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hy = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[215])))
	Hz = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[216])))
	HA = m.Env.PyDict_SetItem(m, Hx, Hy, Hz)
	a = m.M
	if HA < 0 {
		s = j
		t = i
		goto c
	}
	on = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HC = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[217])))
	HD = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[218])))
	HE = m.Env.PyDict_SetItem(m, HB, HC, HD)
	a = m.M
	if HE < 0 {
		s = j
		t = i
		goto c
	}
	oo = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HG = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[219])))
	HH = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[220])))
	HI = m.Env.PyDict_SetItem(m, HF, HG, HH)
	a = m.M
	if HI < 0 {
		s = j
		t = i
		goto c
	}
	op = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HK = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[221])))
	HL = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[222])))
	HM = m.Env.PyDict_SetItem(m, HJ, HK, HL)
	a = m.M
	if HM < 0 {
		s = j
		t = i
		goto c
	}
	oq = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HO = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[223])))
	HP = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[224])))
	HQ = m.Env.PyDict_SetItem(m, HN, HO, HP)
	a = m.M
	if HQ < 0 {
		s = j
		t = i
		goto c
	}
	or = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[225])))
	HT = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[226])))
	HU = m.Env.PyDict_SetItem(m, HR, HS, HT)
	a = m.M
	if HU < 0 {
		s = j
		t = i
		goto c
	}
	os = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HW = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[227])))
	HX = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[228])))
	HY = m.Env.PyDict_SetItem(m, HV, HW, HX)
	a = m.M
	if HY < 0 {
		s = j
		t = i
		goto c
	}
	ot = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H0 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[229])))
	H1 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[230])))
	H2 = m.Env.PyDict_SetItem(m, HZ, H0, H1)
	a = m.M
	if H2 < 0 {
		s = j
		t = i
		goto c
	}
	ou = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H4 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[231])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[232])))
	H6 = m.Env.PyDict_SetItem(m, H3, H4, H5)
	a = m.M
	if H6 < 0 {
		s = j
		t = i
		goto c
	}
	ov = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H8 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[233])))
	H9 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[234])))
	Ia = m.Env.PyDict_SetItem(m, H7, H8, H9)
	a = m.M
	if Ia < 0 {
		s = j
		t = i
		goto c
	}
	ow = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ic = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[235])))
	Id = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[236])))
	Ie = m.Env.PyDict_SetItem(m, Ib, Ic, Id)
	a = m.M
	if Ie < 0 {
		s = j
		t = i
		goto c
	}
	ox = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ig = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[237])))
	Ih = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[238])))
	Ii = m.Env.PyDict_SetItem(m, If, Ig, Ih)
	a = m.M
	if Ii < 0 {
		s = j
		t = i
		goto c
	}
	oy = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ik = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[239])))
	Il = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[240])))
	Im = m.Env.PyDict_SetItem(m, Ij, Ik, Il)
	a = m.M
	if Im < 0 {
		s = j
		t = i
		goto c
	}
	oz = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Io = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[241])))
	Ip = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[242])))
	Iq = m.Env.PyDict_SetItem(m, In, Io, Ip)
	a = m.M
	if Iq < 0 {
		s = j
		t = i
		goto c
	}
	oA = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Is = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[243])))
	It = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[244])))
	Iu = m.Env.PyDict_SetItem(m, Ir, Is, It)
	a = m.M
	if Iu < 0 {
		s = j
		t = i
		goto c
	}
	oB = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Iw = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[245])))
	Ix = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[246])))
	Iy = m.Env.PyDict_SetItem(m, Iv, Iw, Ix)
	a = m.M
	if Iy < 0 {
		s = j
		t = i
		goto c
	}
	oC = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IA = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[247])))
	IB = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[248])))
	IC = m.Env.PyDict_SetItem(m, Iz, IA, IB)
	a = m.M
	if IC < 0 {
		s = j
		t = i
		goto c
	}
	oD = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[249])))
	IF = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[250])))
	IG = m.Env.PyDict_SetItem(m, ID, IE, IF)
	a = m.M
	if IG < 0 {
		s = j
		t = i
		goto c
	}
	oE = 0
	oF = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[7])))
	II = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[251])))
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IK = m.Env.PyDict_SetItem(m, IH, II, IJ)
	a = m.M
	if oE <= IK {
		goto dS
	}
	u = oE
	v = 0
	w = 116
	x = i
	goto d
dQ:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if !(lW <= lX) {
		u = lW
		v = 0
		w = 115
		x = 1
		goto d
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lY = base.B2i32(lX == 0)
	dq = Cq
	goto dR
w:
	xc = 0
	dJ = xc
	dK = xc
	dL = j
	dM = i
	goto H
aW:
	IQ = m.G16
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = IR
	fp = 1
	bf = m.Env.PyTuple_FromArray(m, b+64, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	oL = 216
	if bf == 0 {
		bj = oL
		bk = fp
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	oM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oM {
		oN = bf
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = oM + 1
	IS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oN = IS
dT:
	bQ = 0
	H = Fn4775(m, oN)
	a = m.M
	if H == bQ {
		c = bQ
		d = bQ
		e = bQ
		f = oL
		g = bQ
		h = fp
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oO = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < oO {
		goto aX
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = oP
	if oP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
aX:
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oQ
	fr = Fn4776(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	if fr != 0 {
		goto dU
	}
	oR = 0
	X = H
	Y = oR
	Z = oR
	aa = 216
	ab = oQ
	ac = 1
	goto i
dS:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oG = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < oG {
		goto aY
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = oH
	if oH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
aY:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[40])))
	fm = Fn4769(m, IM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	oI = 213
	if fm == 0 {
		u = fl
		v = 0
		w = oI
		x = i
		goto d
	}
	fn = 0
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[251])))
	IP = Fn4774(m, fm, IO)
	a = m.M
	if IP == -1 {
		c = fl
		d = fn
		e = fn
		f = oI
		g = fn
		h = i
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < oJ {
		goto aZ
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = oK
	if oK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto aW
dU:
	fs = 1
	oS = 216
	oT = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[252])))
	IT = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[45])))
	aW = Fn4777(m, fr, H, oV, oV, IT, oT)
	a = m.M
	if aW == 0 {
		u = H
		v = oT
		w = oS
		x = fs
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == ft {
		dr = ft
		goto dV
	}
	oW = 0
	IU = m.G1
	IV = m.Env.PyDict_SetItemString(m, aW, IU+84701, ft)
	a = m.M
	if IV < oW {
		h0 = oW
		goto K
	}
	IW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dr = IW
dV:
	oX = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oX {
		goto a0
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oY
	if oY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
a0:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IZ = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[252])))
	fv = Fn4778(m, IY, IZ, H, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	if fv == fu {
		h0 = fu
		goto K
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	oZ = 0
	o0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[7])))
	I2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[252])))
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I4 = m.Env.PyDict_SetItem(m, I1, I2, I3)
	a = m.M
	if I4 < oZ {
		h0 = oZ
		goto K
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o1 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < o1 {
		goto a1
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = o2
	if o2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < o3 {
		goto a2
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = o4
	if o4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < o5 {
		goto a3
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = o6
	if o6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
a3:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o8 {
		goto a4
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o9
	if o9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a4:
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[18])))
	ak = Fn4769(m, I6)
	a = m.M
	if ak != 0 {
		goto dW
	}
	u = o7
	v = 0
	w = 219
	x = fs
	goto d
K:
	c = H
	d = h0
	e = aW
	f = oS
	g = 0
	h = fs
	goto a
dW:
	I7 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[45])))
	I8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(I8)+72))
	if pb == 0 {
		goto dX
	}
	I9 = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, ak, pa)
	a = m.M
	fy = I9
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fy
	if fy != 0 {
		goto dZ
	}
	fz = 0
	X = ak
	Y = fz
	Z = fz
	aa = 219
	ab = fz
	ac = 1
	goto i
dX:
	Ja = m.Env.PyObject_GetAttr(m, ak, pa)
	a = m.M
	fy = Ja
	goto dY
dZ:
	pc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pc {
		goto a5
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pd
	if pd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a5:
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Jb
	fA = 1
	pe = 219
	fB = 0
	E = m.Env.PyTuple_FromArray(m, b+64, fA)
	a = m.M
	if E == fB {
		T = fB
		U = pe
		V = fA
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pf = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < pf {
		goto a6
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = pg
	if pg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	ph = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ph {
		pi = E
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ph + 1
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pi = Jc
d0:
	o = Fn4775(m, pi)
	a = m.M
	if o == 0 {
		u = E
		v = fB
		w = pe
		x = fA
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pj = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < pj {
		goto a7
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = pk
	if pk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
a7:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pl
	fE = Fn4776(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fE
	if fE == 0 {
		X = E
		Y = 0
		Z = o
		aa = 219
		ab = pl
		ac = 1
		goto i
	}
	pm = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[45])))
	Jd = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[253])))
	fG = Fn4777(m, fE, o, fF, fF, fF, Jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG
	q = 1
	bR = 219
	if fG == 0 {
		dH = E
		dI = bR
		goto x
	}
	if o == E {
		goto a8
	}
	pn = 0
	Je = m.G1
	Jf = m.Env.PyDict_SetItemString(m, fG, Je+84701, E)
	a = m.M
	if pn <= Jf {
		goto a8
	}
	c = E
	d = pn
	e = o
	f = bR
	g = 0
	h = q
	goto a
x:
	xb = 0
	c = dH
	d = xb
	e = o
	f = dI
	g = xb
	h = q
	goto a
a8:
	po = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < po {
		goto a9
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pp
	if pp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a9:
	fH = 0
	p = m.Env.PyList_New(m, fH)
	a = m.M
	if p == 0 {
		pq = 0
		c = pq
		d = fH
		e = o
		f = bR
		g = pq
		h = q
		goto a
	}
	fI = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ji
	ds = Fn4771(m, b+64, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	if ds == 0 {
		xa = fH
		goto ba
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jj = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Jk = m.G11
	Jl = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[257])))
	if Jj != Jk {
		goto d1
	}
	Jm = m.Env.PyDict_SetItem(m, fJ, pr, ds)
	a = m.M
	ps = Jm
d2:
	pt = 0
	if ps < pt {
		xa = pt
		goto ba
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pu = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pu {
		goto bb
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = pv
	if pv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bb:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fL
	bS = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[258])))
	Jp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[45])))
	Jq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	Jr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[259])))
	fM = Fn4773(m, bS+746192, Jo, Jp, Jq, Jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fM
	if fM == fL {
		w9 = fL
		goto bc
	}
	Js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(Ju)+64)) = fN
	pw = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pw {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = pw + 1
d3:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jv = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	Jw = m.G11
	Jx = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[261])))
	py = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Jv != Jw {
		goto d4
	}
	Jy = m.Env.PyDict_SetItem(m, fO, px, py)
	a = m.M
	pz = Jy
d5:
	pA = 0
	if pz < pA {
		w9 = pA
		goto bc
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < pB {
		goto bd
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = pC
	if pC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bd:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fQ
	bT = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[262])))
	JB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[45])))
	JC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	JD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[263])))
	fR = Fn4773(m, bT+746208, JA, JB, JC, JD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fR
	if fR == fQ {
		w8 = fQ
		goto be
	}
	JE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JF = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	JG = m.G11
	JH = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[264])))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if JF != JG {
		goto d6
	}
	JI = m.Env.PyDict_SetItem(m, fS, pD, pE)
	a = m.M
	pF = JI
d7:
	pG = 0
	if pF < pG {
		w8 = pG
		goto be
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pH = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < pH {
		goto bf
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = pI
	if pI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bf:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fU
	bU = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[265])))
	JL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	JM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	JN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[266])))
	fV = Fn4773(m, bU+746224, JK, JL, JM, JN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fV
	if fV == fU {
		w7 = fU
		goto bg
	}
	JO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JP = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	JQ = m.G11
	JR = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[267])))
	pK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if JP != JQ {
		goto d8
	}
	JS = m.Env.PyDict_SetItem(m, fW, pJ, pK)
	a = m.M
	pL = JS
d9:
	pM = 0
	if pL < pM {
		w7 = pM
		goto bg
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pN = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < pN {
		goto bh
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = pO
	if pO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bh:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fY
	bV = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[268])))
	JV = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[45])))
	JW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7])))
	JX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[269])))
	fZ = Fn4773(m, bV+746240, JU, JV, JW, JX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fZ
	if fZ == fY {
		w6 = fY
		goto bi
	}
	JY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JZ = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	J0 = m.G11
	J1 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[270])))
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if JZ != J0 {
		goto ea
	}
	J2 = m.Env.PyDict_SetItem(m, f0, pP, pQ)
	a = m.M
	pR = J2
eb:
	pS = 0
	if pR < pS {
		w6 = pS
		goto bi
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pT = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < pT {
		goto bj
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = pU
	if pU != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
bj:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f2
	bW = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[271])))
	J5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	J6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7])))
	J7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[272])))
	f3 = Fn4773(m, bW+746256, J4, J5, J6, J7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f3
	if f3 == f2 {
		w5 = f2
		goto bk
	}
	J8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J9 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	Ka = m.G11
	Kb = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[273])))
	pW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J9 != Ka {
		goto ec
	}
	Kc = m.Env.PyDict_SetItem(m, f4, pV, pW)
	a = m.M
	pX = Kc
ed:
	pY = 0
	if pX < pY {
		w5 = pY
		goto bk
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pZ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pZ {
		goto bl
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = p0
	if p0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bl:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f6
	bX = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[274])))
	Kf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[45])))
	Kg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	Kh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[275])))
	f7 = Fn4773(m, bX+746272, Ke, Kf, Kg, Kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f7
	if f7 == f6 {
		w4 = f6
		goto bm
	}
	Ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f7)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kj = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	Kk = m.G11
	Kl = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[276])))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Kj != Kk {
		goto ee
	}
	Km = m.Env.PyDict_SetItem(m, f8, p1, p2)
	a = m.M
	p3 = Km
ef:
	p4 = 0
	if p3 < p4 {
		w4 = p4
		goto bm
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p5 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < p5 {
		goto bn
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = p6
	if p6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bn:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ga
	bY = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[277])))
	Kp = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[45])))
	Kq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[7])))
	Kr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[278])))
	gb = Fn4773(m, bY+746288, Ko, Kp, Kq, Kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	if gb == ga {
		w3 = ga
		goto bo
	}
	Ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kt = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	Ku = m.G11
	Kv = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[279])))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Kt != Ku {
		goto eg
	}
	Kw = m.Env.PyDict_SetItem(m, gc, p7, p8)
	a = m.M
	p9 = Kw
eh:
	qa = 0
	if p9 < qa {
		w3 = qa
		goto bo
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < qb {
		goto bp
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = qc
	if qc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bp:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ge
	gf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gf
	if gf == ge {
		cL = ge
		goto p
	}
	qd = 0
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[280])))
	KA = m.G5
	KB = m.Env.PyDict_SetItem(m, gf, Kz, KA)
	a = m.M
	if KB < qd {
		cL = qd
		goto p
	}
	KC = m.G1
	qe = 0
	KD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	KE = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[281])))
	KF = m.G5
	KG = m.Env.PyDict_SetItem(m, KD, KE, KF)
	a = m.M
	if KG < qe {
		cL = qe
		goto p
	}
	KH = m.G1
	gg = 0
	KI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	KJ = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[282])))
	KK = m.G5
	KL = m.Env.PyDict_SetItem(m, KI, KJ, KK)
	a = m.M
	if KL < gg {
		cL = gg
		goto p
	}
	bZ = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[283])))
	KN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[45])))
	KO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[7])))
	KP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[284])))
	J = Fn4773(m, bZ+746304, KM, KN, KO, KP)
	a = m.M
	if J == 0 {
		cL = gg
		goto p
	}
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	KR = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = gh
	qf = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qf {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = qf + 1
ei:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = gi
	qg = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < qg {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = qg + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qh = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qh {
		goto L
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qi
	if qi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KS = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	KT = m.G11
	KU = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[286])))
	if KS != KT {
		goto ej
	}
	KV = m.Env.PyDict_SetItem(m, gk, qj, J)
	a = m.M
	qk = KV
ek:
	ql = 0
	if ql <= qk {
		goto el
	}
	c = p
	d = ql
	e = o
	f = 308
	g = J
	h = q
	goto a
ba:
	c = p
	d = xa
	e = o
	f = 223
	g = 0
	h = q
	goto a
d1:
	Jn = m.Env.PyObject_SetItem(m, fJ, pr, ds)
	a = m.M
	ps = Jn
	goto d2
bc:
	c = p
	d = w9
	e = o
	f = 225
	g = 0
	h = q
	goto a
d4:
	Jz = m.Env.PyObject_SetItem(m, fO, px, py)
	a = m.M
	pz = Jz
	goto d5
be:
	c = p
	d = w8
	e = o
	f = 241
	g = 0
	h = q
	goto a
d6:
	JJ = m.Env.PyObject_SetItem(m, fS, pD, pE)
	a = m.M
	pF = JJ
	goto d7
bg:
	c = p
	d = w7
	e = o
	f = 244
	g = 0
	h = q
	goto a
d8:
	JT = m.Env.PyObject_SetItem(m, fW, pJ, pK)
	a = m.M
	pL = JT
	goto d9
bi:
	c = p
	d = w6
	e = o
	f = 248
	g = 0
	h = q
	goto a
ea:
	J3 = m.Env.PyObject_SetItem(m, f0, pP, pQ)
	a = m.M
	pR = J3
	goto eb
bk:
	c = p
	d = w5
	e = o
	f = 278
	g = 0
	h = q
	goto a
ec:
	Kd = m.Env.PyObject_SetItem(m, f4, pV, pW)
	a = m.M
	pX = Kd
	goto ed
bm:
	c = p
	d = w4
	e = o
	f = 281
	g = 0
	h = q
	goto a
ee:
	Kn = m.Env.PyObject_SetItem(m, f8, p1, p2)
	a = m.M
	p3 = Kn
	goto ef
bo:
	c = p
	d = w3
	e = o
	f = 292
	g = 0
	h = q
	goto a
eg:
	Kx = m.Env.PyObject_SetItem(m, gc, p7, p8)
	a = m.M
	p9 = Kx
	goto eh
p:
	c = p
	d = cL
	e = o
	f = 308
	g = 0
	h = q
	goto a
ej:
	KW = m.Env.PyObject_SetItem(m, gk, qj, J)
	a = m.M
	qk = KW
	goto ek
el:
	qm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qm {
		goto bq
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qn
	if qn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	b0 = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[287])))
	KY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45])))
	KZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[7])))
	K0 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[288])))
	L = Fn4773(m, b0+746320, KX, KY, KZ, K0)
	a = m.M
	if L == 0 {
		qo = 0
		c = p
		d = qo
		e = o
		f = 352
		g = qo
		h = q
		goto a
	}
	K1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	K2 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = gl
	qp = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < qp {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = qp + 1
em:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K3 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	K4 = m.G11
	K5 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[290])))
	if K3 != K4 {
		goto en
	}
	K6 = m.Env.PyDict_SetItem(m, gm, qq, L)
	a = m.M
	qr = K6
eo:
	qs = 0
	if qs <= qr {
		goto ep
	}
	c = p
	d = qs
	e = o
	f = 352
	g = L
	h = q
	goto a
en:
	K7 = m.Env.PyObject_SetItem(m, gm, qq, L)
	a = m.M
	qr = K7
	goto eo
ep:
	qt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qt {
		goto br
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qu
	if qu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	b1 = 0
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[21])))
	bg = Fn4769(m, K9)
	a = m.M
	if bg == 0 {
		c = p
		d = b1
		e = o
		f = 422
		g = 0
		h = q
		goto a
	}
	La = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[291])))
	qv = m.Env.PyObject_HasAttrWithError(m, bg, Lb)
	a = m.M
	if qv == -1 {
		c = p
		d = b1
		e = o
		f = 422
		g = bg
		h = q
		goto a
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qw {
		goto bs
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qx
	if qx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bs:
	gn = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[7])))
	qz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[45])))
	qA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[292])))
	if qv == 0 {
		goto eq
	}
	qB = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[293])))
	N = Fn4773(m, qB+746336, qA, qz, qy, Lc)
	a = m.M
	if N != 0 {
		goto er
	}
	c = p
	d = b1
	e = o
	f = 423
	g = 0
	h = q
	goto a
q:
	b2 = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[294])))
	Lt = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	Lu = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[7])))
	Lv = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[295])))
	P = Fn4773(m, b2+746368, Ls, Lt, Lu, Lv)
	a = m.M
	if P != 0 {
		goto es
	}
	c = p
	d = b1
	e = o
	f = 434
	g = 0
	h = q
	goto a
bt:
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
	goto q
eq:
	qH = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[296])))
	O = Fn4773(m, qH+746352, qA, qz, qy, Lk)
	a = m.M
	if O != 0 {
		goto et
	}
	c = p
	d = b1
	e = o
	f = 430
	g = 0
	h = q
	goto a
er:
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Le = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = gp
	qC = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < qC {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = qC + 1
eu:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Lf = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	Lg = m.G11
	Lh = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[297])))
	if Lf != Lg {
		goto ev
	}
	Li = m.Env.PyDict_SetItem(m, gq, qD, N)
	a = m.M
	qE = Li
ew:
	if 0 <= qE {
		goto ex
	}
	c = p
	d = 0
	e = o
	f = 423
	g = N
	h = q
	goto a
ev:
	Lj = m.Env.PyObject_SetItem(m, gq, qD, N)
	a = m.M
	qE = Lj
	goto ew
ex:
	qF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qF {
		goto q
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = qG
	if qG == 0 {
		qN = N
		goto bt
	}
	goto q
et:
	Ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	Lm = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = gr
	qI = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < qI {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = qI + 1
ey:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ln = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Lo = m.G11
	Lp = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[297])))
	if Ln != Lo {
		goto ez
	}
	Lq = m.Env.PyDict_SetItem(m, gs, qJ, O)
	a = m.M
	qK = Lq
eA:
	if 0 <= qK {
		goto eB
	}
	c = p
	d = 0
	e = o
	f = 430
	g = O
	h = q
	goto a
ez:
	Lr = m.Env.PyObject_SetItem(m, gs, qJ, O)
	a = m.M
	qK = Lr
	goto eA
eB:
	qL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qL {
		goto q
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qM
	if qM != 0 {
		goto q
	}
	qN = O
	goto bt
es:
	Lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	Lx = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = gt
	qO = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < qO {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = qO + 1
eC:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ly = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	Lz = m.G11
	LA = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[298])))
	if Ly != Lz {
		goto eD
	}
	LB = m.Env.PyDict_SetItem(m, gu, qP, P)
	a = m.M
	qQ = LB
eE:
	qR = 0
	if qR <= qQ {
		goto eF
	}
	c = p
	d = qR
	e = o
	f = 434
	g = P
	h = q
	goto a
eD:
	LC = m.Env.PyObject_SetItem(m, gu, qP, P)
	a = m.M
	qQ = LC
	goto eE
eF:
	qS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qS {
		goto bu
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qT
	if qT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bu:
	b3 = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[299])))
	LE = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[45])))
	LF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[7])))
	LG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[300])))
	al = Fn4773(m, b3+746384, LD, LE, LF, LG)
	a = m.M
	if al == 0 {
		qU = 0
		c = p
		d = qU
		e = o
		f = 470
		g = qU
		h = q
		goto a
	}
	LH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LI = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	LJ = m.G11
	LK = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[301])))
	if LI != LJ {
		goto eG
	}
	LL = m.Env.PyDict_SetItem(m, gv, qV, al)
	a = m.M
	qW = LL
eH:
	qX = 0
	if qX <= qW {
		goto eI
	}
	c = p
	d = qX
	e = o
	f = 470
	g = al
	h = q
	goto a
eG:
	LM = m.Env.PyObject_SetItem(m, gv, qV, al)
	a = m.M
	qW = LM
	goto eH
eI:
	qY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qY {
		goto bv
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qZ
	if qZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bv:
	b4 = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[302])))
	LO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[45])))
	LP = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[7])))
	LQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[303])))
	Q = Fn4773(m, b4+746400, LN, LO, LP, LQ)
	a = m.M
	if Q == 0 {
		q0 = 0
		c = p
		d = q0
		e = o
		f = 483
		g = q0
		h = q
		goto a
	}
	LR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	LS = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = gw
	q1 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < q1 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = q1 + 1
eJ:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LT = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	LU = m.G11
	LV = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[291])))
	if LT != LU {
		goto eK
	}
	LW = m.Env.PyDict_SetItem(m, gx, q2, Q)
	a = m.M
	q3 = LW
eL:
	q4 = 0
	if q4 <= q3 {
		goto eM
	}
	c = p
	d = q4
	e = o
	f = 483
	g = Q
	h = q
	goto a
eK:
	LX = m.Env.PyObject_SetItem(m, gx, q2, Q)
	a = m.M
	q3 = LX
	goto eL
eM:
	q5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < q5 {
		goto bw
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = q6
	if q6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	b5 = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[304])))
	LZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	L0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[7])))
	L3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[305])))
	am = Fn4773(m, b5+746416, LY, LZ, L0, L3)
	a = m.M
	if am == 0 {
		q7 = 0
		c = p
		d = q7
		e = o
		f = 506
		g = q7
		h = q
		goto a
	}
	L4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L6 = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	Ma = m.G11
	Mb = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[306])))
	if L6 != Ma {
		goto eN
	}
	Mc = m.Env.PyDict_SetItem(m, gy, q8, am)
	a = m.M
	q9 = Mc
eO:
	ra = 0
	if ra <= q9 {
		goto eP
	}
	c = p
	d = ra
	e = o
	f = 506
	g = am
	h = q
	goto a
eN:
	Md = m.Env.PyObject_SetItem(m, gy, q8, am)
	a = m.M
	q9 = Md
	goto eO
eP:
	rb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rb {
		goto bx
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rc
	if rc != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bx:
	b6 = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[307])))
	Mf = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[45])))
	Mg = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[7])))
	Mh = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[308])))
	F = Fn4773(m, b6+746432, Me, Mf, Mg, Mh)
	a = m.M
	if F == 0 {
		rd = 0
		c = p
		d = rd
		e = o
		f = 512
		g = rd
		h = q
		goto a
	}
	Mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	dt = 0
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[309])))
	re = m.Env.PyObject_CallObject(m, Mk, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = re
	if re == 0 {
		c = p
		d = dt
		e = o
		f = 512
		g = F
		h = q
		goto a
	}
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[18])))
	b7 = Fn4769(m, Mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b7
	if b7 == 0 {
		c = p
		d = dt
		e = o
		f = 512
		g = F
		h = q
		goto a
	}
	Mn = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[45])))
	Mo = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(Mo)+72))
	if rg == 0 {
		goto eQ
	}
	Mp = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, b7, rf)
	a = m.M
	gz = Mp
eR:
	if gz != 0 {
		goto eS
	}
	c = p
	d = dt
	e = o
	f = 512
	g = F
	h = q
	goto a
eQ:
	Mq = m.Env.PyObject_GetAttr(m, b7, rf)
	a = m.M
	gz = Mq
	goto eR
eS:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rh = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < rh {
		goto by
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = ri
	if ri != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
by:
	Mr = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(Mr)+8)) = gz
	Ms = m.G2
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = Ms + 2536
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Mt = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	Mu = m.G11
	Mv = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[310])))
	if Mt != Mu {
		goto eT
	}
	Mw = m.Env.PyDict_SetItem(m, gB, rj, F)
	a = m.M
	rk = Mw
eU:
	rl = 0
	if rl <= rk {
		goto eV
	}
	c = p
	d = rl
	e = o
	f = 512
	g = F
	h = q
	goto a
eT:
	Mx = m.Env.PyObject_SetItem(m, gB, rj, F)
	a = m.M
	rk = Mx
	goto eU
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rm {
		goto bz
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rn
	if rn != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	b8 = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[311])))
	Mz = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[45])))
	MA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	MB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[312])))
	an = Fn4773(m, b8+746448, My, Mz, MA, MB)
	a = m.M
	if an == 0 {
		ro = 0
		c = p
		d = ro
		e = o
		f = 516
		g = ro
		h = q
		goto a
	}
	MC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	MD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	ME = m.G11
	MF = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[313])))
	if MD != ME {
		goto eW
	}
	MG = m.Env.PyDict_SetItem(m, gC, rp, an)
	a = m.M
	rq = MG
eX:
	rr = 0
	if rr <= rq {
		goto eY
	}
	c = p
	d = rr
	e = o
	f = 516
	g = an
	h = q
	goto a
eW:
	MH = m.Env.PyObject_SetItem(m, gC, rp, an)
	a = m.M
	rq = MH
	goto eX
eY:
	rs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rs {
		goto bA
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rt
	if rt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bA:
	b9 = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[314])))
	MJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[45])))
	MK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[7])))
	ML = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[315])))
	R = Fn4773(m, b9+746464, MI, MJ, MK, ML)
	a = m.M
	if R == 0 {
		ru = 0
		c = p
		d = ru
		e = o
		f = 522
		g = ru
		h = q
		goto a
	}
	MM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	MN = m.Env.PyList_Append(m, p, R)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	MO = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	MP = m.G11
	MQ = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[316])))
	if MO != MP {
		goto eZ
	}
	MR = m.Env.PyDict_SetItem(m, gD, rv, R)
	a = m.M
	rw = MR
e0:
	rx = 0
	if rx <= rw {
		goto e1
	}
	c = p
	d = rx
	e = o
	f = 522
	g = R
	h = q
	goto a
eZ:
	MS = m.Env.PyObject_SetItem(m, gD, rv, R)
	a = m.M
	rw = MS
	goto e0
e1:
	ry = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ry {
		goto bB
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rz
	if rz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bB:
	ca = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[317])))
	MU = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[45])))
	MV = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[7])))
	MW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[318])))
	gE = Fn4773(m, ca+746480, MT, MU, MV, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gE
	if gE == 0 {
		rA = 0
		c = p
		d = rA
		e = o
		f = 532
		g = rA
		h = q
		goto a
	}
	MX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gE)
	a = m.M
	MY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MZ = m.Env.PyList_Append(m, p, MY)
	a = m.M
	rB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rB
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = M0
	M1 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[319])))
	aX = Fn4772(m, M2, b+68, -2147483647)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rC = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < rC {
		goto bC
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = rD
	if rD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aX == 0 {
		c = p
		d = rB
		e = o
		f = 532
		g = 0
		h = q
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	M3 = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	M4 = m.G11
	M5 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[320])))
	if M3 != M4 {
		goto e2
	}
	M6 = m.Env.PyDict_SetItem(m, gG, rE, aX)
	a = m.M
	rF = M6
e3:
	rG = 0
	if rG <= rF {
		goto e4
	}
	c = p
	d = rG
	e = o
	f = 532
	g = aX
	h = q
	goto a
e2:
	M7 = m.Env.PyObject_SetItem(m, gG, rE, aX)
	a = m.M
	rF = M7
	goto e3
e4:
	rH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rH {
		goto bD
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rI
	if rI != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bD:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	cb = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[321])))
	M9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[45])))
	Na = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[7])))
	Nb = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[322])))
	aY = Fn4773(m, cb+746496, M8, M9, Na, Nb)
	a = m.M
	if aY == gH {
		w2 = gH
		goto bE
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	Nd = m.Env.PyList_Append(m, p, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ne
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[319])))
	aZ = Fn4772(m, Ng, b+68, -2147483647)
	a = m.M
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, Nh)
	a = m.M
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rK {
		goto bF
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rL
	if rL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bF:
	if aZ == 0 {
		w2 = rJ
		goto bE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ni = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	Nj = m.G11
	Nk = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[323])))
	if Ni != Nj {
		goto e5
	}
	Nl = m.Env.PyDict_SetItem(m, gI, rM, aZ)
	a = m.M
	rN = Nl
e6:
	if 0 <= rN {
		goto e7
	}
	c = p
	d = 0
	e = o
	f = 538
	g = aZ
	h = q
	goto a
bE:
	c = p
	d = w2
	e = o
	f = 538
	g = 0
	h = q
	goto a
e5:
	Nm = m.Env.PyObject_SetItem(m, gI, rM, aZ)
	a = m.M
	rN = Nm
	goto e6
e7:
	rO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rO {
		goto bG
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rP
	if rP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bG:
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[21])))
	ao = Fn4769(m, No)
	a = m.M
	if ao == 0 {
		c = p
		d = 0
		e = o
		f = 544
		g = 0
		h = q
		goto a
	}
	Np = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[324])))
	Nq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(Nq)+72))
	if rR == 0 {
		goto e8
	}
	Nr = m.T0[rR].(func(*base.Module, int32, int32) int32)(m, ao, rQ)
	a = m.M
	a0 = Nr
e9:
	if a0 != 0 {
		goto fa
	}
	c = p
	d = 0
	e = o
	f = 544
	g = ao
	h = q
	goto a
e8:
	Ns = m.Env.PyObject_GetAttr(m, ao, rQ)
	a = m.M
	a0 = Ns
	goto e9
fa:
	rS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rS {
		goto bH
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rT
	if rT != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bH:
	rU = 0
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[325])))
	rV = Fn4780(m, a0, Nu)
	a = m.M
	if !(rU <= rV) {
		c = p
		d = a0
		e = o
		f = 544
		g = rU
		h = q
		goto a
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rW {
		goto bI
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = rX
	if rX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bI:
	gJ = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[7])))
	rZ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[45])))
	r0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[326])))
	if rV == 0 {
		goto fb
	}
	r1 = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[327])))
	ap = Fn4773(m, r1+746512, r0, rZ, rY, Nv)
	a = m.M
	if ap != 0 {
		goto fc
	}
	r2 = 0
	c = p
	d = r2
	e = o
	f = 545
	g = r2
	h = q
	goto a
r:
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	N5 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[328])))
	ss = m.Env.PyObject_GetItem(m, N4, N5)
	a = m.M
	if ss != 0 {
		at = ss
		goto bJ
	}
	N6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[328])))
	st = Fn4769(m, N7)
	a = m.M
	if st != 0 {
		at = st
		goto bJ
	}
	dH = p
	dI = 554
	goto x
bK:
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
	goto r
fb:
	se = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[329])))
	ar = Fn4773(m, se+746544, r0, rZ, rY, NM)
	a = m.M
	if ar != 0 {
		goto fd
	}
	sf = 0
	c = p
	d = sf
	e = o
	f = 550
	g = sf
	h = q
	goto a
fc:
	Nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Nx = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	Ny = m.G11
	Nz = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[328])))
	if Nx != Ny {
		goto fe
	}
	NA = m.Env.PyDict_SetItem(m, gK, r3, ap)
	a = m.M
	r4 = NA
ff:
	r5 = 0
	if r5 <= r4 {
		goto fg
	}
	c = p
	d = ap
	e = o
	f = 545
	g = r5
	h = q
	goto a
fe:
	NB = m.Env.PyObject_SetItem(m, gK, r3, ap)
	a = m.M
	r4 = NB
	goto ff
fg:
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < r6 {
		goto bL
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = r7
	if r7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bL:
	cc = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[330])))
	ND = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[45])))
	NE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[7])))
	NF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[331])))
	aq = Fn4773(m, cc+746528, NC, ND, NE, NF)
	a = m.M
	if aq == 0 {
		r8 = 0
		c = p
		d = r8
		e = o
		f = 547
		g = r8
		h = q
		goto a
	}
	NG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	NH = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	NI = m.G11
	NJ = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[332])))
	if NH != NI {
		goto fh
	}
	NK = m.Env.PyDict_SetItem(m, gL, r9, aq)
	a = m.M
	sa = NK
fi:
	sb = 0
	if sb <= sa {
		goto fj
	}
	c = p
	d = aq
	e = o
	f = 547
	g = sb
	h = q
	goto a
fh:
	NL = m.Env.PyObject_SetItem(m, gL, r9, aq)
	a = m.M
	sa = NL
	goto fi
fj:
	sc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sc {
		goto r
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sd
	if sd == 0 {
		sr = aq
		goto bK
	}
	goto r
fd:
	NN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	NO = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	NP = m.G11
	NQ = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[328])))
	if NO != NP {
		goto fk
	}
	NR = m.Env.PyDict_SetItem(m, gM, sg, ar)
	a = m.M
	sh = NR
fl:
	si = 0
	if si <= sh {
		goto fm
	}
	c = p
	d = ar
	e = o
	f = 550
	g = si
	h = q
	goto a
fk:
	NS = m.Env.PyObject_SetItem(m, gM, sg, ar)
	a = m.M
	sh = NS
	goto fl
fm:
	sj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < sj {
		goto bM
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = sk
	if sk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bM:
	cd = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[330])))
	NU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[45])))
	NV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7])))
	NW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[333])))
	as = Fn4773(m, cd+746560, NT, NU, NV, NW)
	a = m.M
	if as == 0 {
		sl = 0
		c = p
		d = sl
		e = o
		f = 552
		g = sl
		h = q
		goto a
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	NY = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	NZ = m.G11
	N0 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[332])))
	if NY != NZ {
		goto fn
	}
	N1 = m.Env.PyDict_SetItem(m, gN, sm, as)
	a = m.M
	sn = N1
fo:
	so = 0
	if so <= sn {
		goto fp
	}
	c = p
	d = as
	e = o
	f = 552
	g = so
	h = q
	goto a
fn:
	N2 = m.Env.PyObject_SetItem(m, gN, sm, as)
	a = m.M
	sn = N2
	goto fo
fp:
	sp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sp {
		goto r
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sq
	if sq != 0 {
		goto r
	}
	sr = as
	goto bK
bJ:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[334])))
	sw = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[335])))
	N8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(N8)+76))
	if sx == 0 {
		goto fq
	}
	N9 = m.T0[sx].(func(*base.Module, int32, int32, int32) int32)(m, at, sw, sv)
	a = m.M
	sy = N9
fr:
	sz = 0
	if sz <= sy {
		goto fs
	}
	c = p
	d = at
	e = o
	f = 554
	g = sz
	h = q
	goto a
fq:
	Oa = m.Env.PyObject_SetAttr(m, at, sw, sv)
	a = m.M
	sy = Oa
	goto fr
fs:
	sA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < sA {
		goto bN
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = sB
	if sB != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bN:
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Od = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[332])))
	sC = m.Env.PyObject_GetItem(m, Oc, Od)
	a = m.M
	if sC != 0 {
		au = sC
		goto bO
	}
	Oe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[332])))
	sD = Fn4769(m, Of)
	a = m.M
	if sD != 0 {
		au = sD
		goto bO
	}
	dH = p
	dI = 555
	goto x
bO:
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[336])))
	sG = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[335])))
	Og = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(Og)+76))
	if sH == 0 {
		goto ft
	}
	Oh = m.T0[sH].(func(*base.Module, int32, int32, int32) int32)(m, au, sG, sF)
	a = m.M
	sI = Oh
fu:
	sJ = 0
	if sJ <= sI {
		goto fv
	}
	c = p
	d = au
	e = o
	f = 555
	g = sJ
	h = q
	goto a
ft:
	Oi = m.Env.PyObject_SetAttr(m, au, sG, sF)
	a = m.M
	sI = Oi
	goto fu
fv:
	sK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < sK {
		goto bP
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sL
	if sL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bP:
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ol = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[45])))
	Om = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = Fn4778(m, Ok, Ol, o, Om)
	a = m.M
	if av == 0 {
		dH = p
		dI = bR
		goto x
	}
	On = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn4781(m, p, av)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < sM {
		goto bQ
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = sN
	if sN != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bQ:
	sO = 0
	sP = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[7])))
	Op = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[45])))
	Oq = m.Env.PyDict_SetItem(m, Oo, Op, av)
	a = m.M
	if !(sO <= Oq) {
		c = 0
		d = av
		e = o
		f = bR
		g = sO
		h = q
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < sQ {
		goto bR
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = sR
	if sR != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bR:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sS = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < sS {
		goto bS
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = sT
	if sT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sU = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < sU {
		goto bT
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = sV
	if sV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sW {
		goto bU
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sX
	if sX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bU:
	sY = 557
	ce = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[34])))
	Os = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[45])))
	Ot = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	Ou = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[337])))
	aw = Fn4773(m, ce+746576, Or, Os, Ot, Ou)
	a = m.M
	if aw == 0 {
		bj = sY
		bk = q
		goto n
	}
	Ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	Ow = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(aw)+64)) = gQ
	sZ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < sZ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = sZ + 1
fw:
	s0 = 0
	s1 = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[7])))
	Oy = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[34])))
	Oz = m.Env.PyDict_SetItem(m, Ox, Oy, aw)
	a = m.M
	if Oz < s0 {
		aK = aw
		aL = sY
		aM = s0
		aN = q
		goto k
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < s2 {
		goto bV
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = s3
	if s3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bV:
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[18])))
	ax = Fn4769(m, OB)
	a = m.M
	if ax == 0 {
		wZ = q
		goto bW
	}
	OC = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[45])))
	OD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	s5 = *(*int32)(unsafe.Add(a, uint32(OD)+72))
	if s5 == 0 {
		goto fx
	}
	OE = m.T0[s5].(func(*base.Module, int32, int32) int32)(m, ax, s4)
	a = m.M
	gR = OE
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gR
	if gR != 0 {
		goto fz
	}
	bl = ax
	bm = 566
	bn = 0
	bo = 1
	goto o
k:
	w1 = 0
	c = w1
	d = w1
	e = aK
	f = aL
	g = aM
	h = aN
	goto a
bW:
	w0 = 0
	u = w0
	v = w0
	w = 566
	x = wZ
	goto d
fx:
	OF = m.Env.PyObject_GetAttr(m, ax, s4)
	a = m.M
	gR = OF
	goto fy
fz:
	s6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < s6 {
		goto bX
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = s7
	if s7 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bX:
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OI = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[339])))
	s8 = m.Env.PyObject_HasAttrWithError(m, OH, OI)
	a = m.M
	if s8 == -1 {
		wZ = 1
		goto bW
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s9 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < s9 {
		goto bY
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = ta
	if ta != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bY:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	if s8 == du {
		goto bZ
	}
	cf = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[340])))
	OK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[45])))
	OL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[7])))
	OM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[341])))
	gT = Fn4773(m, cf+746592, OJ, OK, OL, OM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gT
	if gT != 0 {
		goto fA
	}
	A = 567
	B = du
	goto e
b0:
	bl = wX
	bm = wY
	bn = 0
	bo = 1
	goto o
bZ:
	OY = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[18])))
	cg = Fn4769(m, OZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	if cg != 0 {
		goto fB
	}
	A = 578
	B = du
	goto e
fA:
	ON = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gT)
	a = m.M
	OO = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gU = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(tb)+64)) = gU
	tc = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < tc {
		td = tb
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = tc + 1
	OP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	td = OP
fC:
	te = 0
	tf = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[7])))
	OR = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[340])))
	OS = m.Env.PyDict_SetItem(m, OQ, OR, td)
	a = m.M
	if !(te <= OS) {
		u = te
		v = 0
		w = 567
		x = 1
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tg = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < tg {
		goto b1
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = th
	if th != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
b1:
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ti
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[40])))
	gW = Fn4769(m, OU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gW
	if gW == 0 {
		wX = ti
		wY = 576
		goto b0
	}
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[340])))
	OX = Fn4774(m, gW, OW)
	a = m.M
	if OX == -1 {
		tj = 0
		u = tj
		v = tj
		w = 576
		x = 1
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tk = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < tk {
		goto b2
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = tl
	if tl != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto bZ
fB:
	O0 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[45])))
	O1 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(O1)+72))
	if tn == 0 {
		goto fD
	}
	O2 = m.T0[tn].(func(*base.Module, int32, int32) int32)(m, cg, tm)
	a = m.M
	a1 = O2
fE:
	a2 = 1
	to = 578
	if a1 == 0 {
		bj = to
		bk = a2
		goto n
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tp = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < tp {
		goto b3
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = tq
	if tq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
b3:
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tr
	O4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[342])))
	ts = m.Env.PyObject_HasAttrWithError(m, a1, O5)
	a = m.M
	if ts == -1 {
		aK = a1
		aL = to
		aM = tr
		aN = a2
		goto k
	}
	tt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < tt {
		goto b4
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = tu
	if tu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b4:
	if ts == 0 {
		goto y
	}
	tv = 579
	ch = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[343])))
	O7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[45])))
	O8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[7])))
	O9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[344])))
	ay = Fn4773(m, ch+746608, O6, O7, O8, O9)
	a = m.M
	if ay == 0 {
		bj = tv
		bk = a2
		goto n
	}
	Pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Pb = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = gZ
	tw = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tw {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tw + 1
fF:
	tx = 0
	ty = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[7])))
	Pd = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[343])))
	Pe = m.Env.PyDict_SetItem(m, Pc, Pd, ay)
	a = m.M
	if Pe < tx {
		aK = ay
		aL = tv
		aM = tx
		aN = a2
		goto k
	}
	tz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < tz {
		goto b5
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = tA
	if tA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b5:
	tB = 598
	tC = 0
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[40])))
	bh = Fn4769(m, Pg)
	a = m.M
	if bh != 0 {
		goto fG
	}
	g0 = 0
	c = g0
	d = g0
	e = g0
	f = tB
	g = tC
	h = a2
	goto a
fD:
	O3 = m.Env.PyObject_GetAttr(m, cg, tm)
	a = m.M
	a1 = O3
	goto fE
y:
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[18])))
	az = Fn4769(m, Pl)
	a = m.M
	if az == 0 {
		wV = a2
		goto b6
	}
	Pm = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[45])))
	Pn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(Pn)+72))
	if tG == 0 {
		goto fH
	}
	Po = m.T0[tG].(func(*base.Module, int32, int32) int32)(m, az, tF)
	a = m.M
	g1 = Po
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g1
	if g1 != 0 {
		goto fJ
	}
	bl = az
	bm = 600
	bn = 0
	bo = 1
	goto o
fG:
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[343])))
	Pj = Fn4774(m, bh, Pi)
	a = m.M
	if Pj == -1 {
		aK = bh
		aL = tB
		aM = tC
		aN = a2
		goto k
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < tD {
		goto y
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = tE
	if tE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto y
b6:
	wW = 0
	u = wW
	v = wW
	w = 600
	x = wV
	goto d
fH:
	Pp = m.Env.PyObject_GetAttr(m, az, tF)
	a = m.M
	g1 = Pp
	goto fI
fJ:
	tH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < tH {
		goto b7
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = tI
	if tI != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b7:
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ps = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[345])))
	tJ = m.Env.PyObject_HasAttrWithError(m, Pr, Ps)
	a = m.M
	if tJ == -1 {
		wV = 1
		goto b6
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tK = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < tK {
		goto b8
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = tL
	if tL != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b8:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	if tJ == dv {
		goto b9
	}
	ci = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[346])))
	Pu = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[45])))
	Pv = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[7])))
	Pw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[347])))
	g3 = Fn4773(m, ci+746624, Pt, Pu, Pv, Pw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g3
	if g3 != 0 {
		goto fK
	}
	A = 601
	B = dv
	goto e
s:
	hZ = 0
	c = hZ
	d = hZ
	e = cI
	f = cJ
	g = hZ
	h = cK
	goto a
fL:
	hm = 0
	hn = m.Env.PySet_New(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	if hn == hm {
		aK = aA
		aL = cp
		aM = hm
		aN = a3
		goto k
	}
	us = 0
	QC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QD = m.Env.PySet_Add(m, hn, QC)
	a = m.M
	if QD < us {
		aK = aA
		aL = cp
		aM = us
		aN = a3
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ut = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < ut {
		goto ca
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = uu
	if uu != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
ca:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	QE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	QF = m.Env.PySet_Add(m, QE, aA)
	a = m.M
	if QF < hp {
		aK = aA
		aL = cp
		aM = hp
		aN = a3
		goto k
	}
	uv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < uv {
		goto cb
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = uw
	if uw != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cb:
	ux = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[7])))
	QH = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[348])))
	QI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	QJ = m.Env.PyDict_SetItem(m, QG, QH, QI)
	a = m.M
	if QJ < 0 {
		s = cp
		t = a3
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uy = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < uy {
		goto cc
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = uz
	if uz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cc:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	QK = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[20])))
	cq = Fn4769(m, QL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	hr = 696
	if cq == dC {
		k = dC
		l = hr
		n = a3
		goto b
	}
	QM = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[349])))
	QN = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(QN)+72))
	if uB == 0 {
		goto fM
	}
	QO = m.T0[uB].(func(*base.Module, int32, int32) int32)(m, cq, uA)
	a = m.M
	a4 = QO
fN:
	if a4 == 0 {
		cI = dC
		cJ = hr
		cK = a3
		goto s
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uC = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < uC {
		goto cd
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = uD
	if uD != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
cd:
	uE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	uF = 1
	uG = m.Env.PyTuple_FromArray(m, b+64, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uG
	if uG != 0 {
		goto fO
	}
	uH = 0
	c = uH
	d = uH
	e = a4
	f = hr
	g = uE
	h = uF
	goto a
z:
	ur = 0
	u = ur
	v = ur
	w = dA
	x = dB
	goto d
b9:
	cj = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[350])))
	PI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	PJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	PK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[351])))
	g7 = Fn4773(m, cj+746640, PH, PI, PJ, PK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g7
	if g7 != 0 {
		goto fP
	}
	A = 613
	B = dv
	goto e
fK:
	Px = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	tM = 0
	tN = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[7])))
	Pz = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[346])))
	PA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PB = m.Env.PyDict_SetItem(m, Py, Pz, PA)
	a = m.M
	if !(tM <= PB) {
		u = tM
		v = 0
		w = 601
		x = 1
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tO = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < tO {
		goto ce
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = tP
	if tP != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
ce:
	tQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tQ
	PC = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[40])))
	g5 = Fn4769(m, PD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	if g5 == 0 {
		wX = tQ
		wY = 608
		goto b0
	}
	PE = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[346])))
	PG = Fn4774(m, g5, PF)
	a = m.M
	if PG == -1 {
		dA = 608
		dB = 1
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tR = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < tR {
		goto cf
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = tS
	if tS != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto b9
fP:
	PL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	PM = m.G1
	ck = 0
	PN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PO = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[352])))
	tT = m.Env.PyObject_CallObject(m, PO, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(PN)+56)) = tT
	dw = 1
	dx = 613
	if tT == ck {
		k = ck
		l = dx
		n = dw
		goto b
	}
	PP = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[353])))
	tU = Fn4769(m, PQ)
	a = m.M
	if tU == 0 {
		k = ck
		l = dx
		n = dw
		goto b
	}
	PR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PS = *(*int32)(unsafe.Add(a, uint32(PR)+56))
	*(*int32)(unsafe.Add(a, uint32(PS)+8)) = tU
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[354])))
	tV = Fn4769(m, PU)
	a = m.M
	if tV == 0 {
		cI = ck
		cJ = dx
		cK = dw
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PV = *(*int32)(unsafe.Add(a, uint32(g8)+56))
	*(*int32)(unsafe.Add(a, uint32(PV)+12)) = tV
	PW = m.G2
	*(*int32)(unsafe.Add(a, uint32(g8)+72)) = PW + 2537
	cl = 0
	tW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[7])))
	PY = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[350])))
	PZ = m.Env.PyDict_SetItem(m, PX, PY, g8)
	a = m.M
	if PZ < cl {
		c = cl
		d = cl
		e = cl
		f = dx
		g = cl
		h = dw
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tX = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < tX {
		goto cg
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = tY
	if tY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cg:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tZ
	P0 = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[18])))
	ha = Fn4769(m, P1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ha
	if ha == 0 {
		A = 671
		B = tZ
		goto e
	}
	P2 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[355])))
	t0 = m.Env.PyObject_HasAttrWithError(m, ha, P3)
	a = m.M
	if t0 == -1 {
		dA = 671
		dB = 1
		goto z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t1 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < t1 {
		goto ch
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = t2
	if t2 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ch:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dy
	if t0 == dy {
		goto fQ
	}
	cm = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[355])))
	P5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[45])))
	P6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[7])))
	P7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[356])))
	hc = Fn4773(m, cm+746656, P4, P5, P6, P7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	if hc != 0 {
		goto fR
	}
	A = 672
	B = dy
	goto e
t:
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ug
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[355])))
	co = Fn4769(m, Qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	if co != 0 {
		goto fS
	}
	A = 687
	B = ug
	goto e
ci:
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
	goto t
fQ:
	Qj = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[350])))
	hh = Fn4769(m, Qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hh
	if hh != 0 {
		goto fT
	}
	A = 684
	B = dy
	goto e
fR:
	P8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hc)
	a = m.M
	P9 = m.G1
	dz = 0
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qb = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[309])))
	t3 = m.Env.PyObject_CallObject(m, Qb, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Qa)+56)) = t3
	hd = 1
	he = 672
	if t3 == dz {
		k = dz
		l = he
		n = hd
		goto b
	}
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[354])))
	t4 = Fn4769(m, Qd)
	a = m.M
	if t4 == 0 {
		cI = dz
		cJ = he
		cK = hd
		goto s
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qe = *(*int32)(unsafe.Add(a, uint32(hf)+56))
	*(*int32)(unsafe.Add(a, uint32(Qe)+8)) = t4
	Qf = m.G2
	*(*int32)(unsafe.Add(a, uint32(hf)+72)) = Qf + 2538
	cn = 0
	t5 = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[7])))
	Qh = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[355])))
	Qi = m.Env.PyDict_SetItem(m, Qg, Qh, hf)
	a = m.M
	if Qi < cn {
		c = cn
		d = cn
		e = cn
		f = he
		g = cn
		h = hd
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t6 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < t6 {
		goto t
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = t7
	if t7 == 0 {
		uf = hg
		goto ci
	}
	goto t
fT:
	t8 = 0
	t9 = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[7])))
	Qm = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[355])))
	Qn = m.Env.PyDict_SetItem(m, Ql, Qm, hh)
	a = m.M
	if !(t8 <= Qn) {
		u = 0
		v = t8
		w = 684
		x = 1
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ua = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ua {
		goto cj
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = ub
	if ub != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
cj:
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uc
	Qo = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[40])))
	hj = Fn4769(m, Qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hj
	if hj == 0 {
		A = 685
		B = uc
		goto e
	}
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[355])))
	Qs = Fn4774(m, hj, Qr)
	a = m.M
	if Qs == -1 {
		dA = 685
		dB = 1
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ud = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < ud {
		goto t
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = ue
	if ue != 0 {
		goto t
	}
	uf = hk
	goto ci
fS:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[357])))
	uj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[335])))
	Qv = *(*int32)(unsafe.Add(a, uint32(co)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(Qv)+76))
	if uk == 0 {
		goto fU
	}
	Qw = m.T0[uk].(func(*base.Module, int32, int32, int32) int32)(m, co, uj, ui)
	a = m.M
	ul = Qw
fV:
	um = 0
	if um <= ul {
		goto fW
	}
	u = 0
	v = um
	w = 687
	x = 1
	goto d
fU:
	Qx = m.Env.PyObject_SetAttr(m, co, uj, ui)
	a = m.M
	ul = Qx
	goto fV
fW:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	un = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < un {
		goto ck
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = uo
	if uo != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
ck:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[31])))
	uq = Fn4769(m, Qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uq
	if uq == 0 {
		A = 694
		B = up
		goto e
	}
	a3 = 1
	cp = 694
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[33])))
	aA = Fn4769(m, QB)
	a = m.M
	if aA != 0 {
		goto fL
	}
	dA = cp
	dB = a3
	goto z
fM:
	QP = m.Env.PyObject_GetAttr(m, cq, uA)
	a = m.M
	a4 = QP
	goto fN
fO:
	uI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < uI {
		goto cl
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = uJ
	if uJ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cl:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uK {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = uK + 1
fX:
	uL = Fn4775(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uL
	if uL == 0 {
		bl = a5
		bm = 696
		bn = 0
		bo = 1
		goto o
	}
	uM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uM {
		goto cm
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uN
	if uN != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cm:
	z = 1
	uO = 696
	uP = 0
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = Fn4776(m, QQ)
	a = m.M
	if y == 0 {
		ht = 0
		c = ht
		d = ht
		e = ht
		f = 696
		g = uP
		h = z
		goto a
	}
	hu = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uQ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[358])))
	QS = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[45])))
	QT = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[359])))
	r = Fn4777(m, y, QR, uQ, uQ, QS, QT)
	a = m.M
	if r == 0 {
		aK = y
		aL = uO
		aM = uP
		aN = z
		goto k
	}
	QU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if QU == hv {
		dD = hv
		goto cn
	}
	uR = 0
	QV = m.G1
	QW = m.Env.PyDict_SetItemString(m, r, QV+84701, hv)
	a = m.M
	if uR <= QW {
		goto fY
	}
	c = 0
	d = r
	e = y
	f = uO
	g = uR
	h = z
	goto a
cn:
	uS = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < uS {
		goto co
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = uT
	if uT != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
co:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	uU = m.Env.PyList_New(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uU
	if uU != 0 {
		goto fZ
	}
	c = 0
	d = r
	e = y
	f = 696
	g = dE
	h = z
	goto a
fY:
	QX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dD = QX
	goto cn
fZ:
	uV = 713
	cr = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[360])))
	QZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[45])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[7])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[361])))
	aB = Fn4773(m, cr+746672, QY, QZ, Q0, Q1)
	a = m.M
	if aB == 0 {
		c = 0
		d = r
		e = y
		f = uV
		g = dE
		h = z
		goto a
	}
	Q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Q3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q4 = m.G11
	Q5 = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[261])))
	if Q3 != Q4 {
		goto f0
	}
	Q6 = m.Env.PyDict_SetItem(m, r, uW, aB)
	a = m.M
	uX = Q6
f1:
	uY = 0
	if uY <= uX {
		goto f2
	}
	c = aB
	d = r
	e = y
	f = uV
	g = uY
	h = z
	goto a
f0:
	Q7 = m.Env.PyObject_SetItem(m, r, uW, aB)
	a = m.M
	uX = Q7
	goto f1
f2:
	uZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uZ {
		goto cp
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = u0
	if u0 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cp:
	u1 = 725
	cs = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[362])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[45])))
	Ra = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[7])))
	Rb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[363])))
	aC = Fn4773(m, cs+746688, Q8, Q9, Ra, Rb)
	a = m.M
	if aC == 0 {
		aJ = u1
		goto l
	}
	Rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Rd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Re = m.G11
	Rf = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[364])))
	if Rd != Re {
		goto f3
	}
	Rg = m.Env.PyDict_SetItem(m, r, u2, aC)
	a = m.M
	u3 = Rg
f4:
	u4 = 0
	if u4 <= u3 {
		goto f5
	}
	c = aC
	d = r
	e = y
	f = u1
	g = u4
	h = z
	goto a
l:
	wU = 0
	c = wU
	d = r
	e = y
	f = aJ
	g = wU
	h = z
	goto a
f3:
	Rh = m.Env.PyObject_SetItem(m, r, u2, aC)
	a = m.M
	u3 = Rh
	goto f4
f5:
	u5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < u5 {
		goto cq
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = u6
	if u6 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cq:
	u7 = 747
	ct = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[365])))
	Rj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[45])))
	Rk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[7])))
	Rl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[366])))
	aD = Fn4773(m, ct+746704, Ri, Rj, Rk, Rl)
	a = m.M
	if aD == 0 {
		aJ = u7
		goto l
	}
	Rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Rn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ro = m.G11
	Rp = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[367])))
	if Rn != Ro {
		goto f6
	}
	Rq = m.Env.PyDict_SetItem(m, r, u8, aD)
	a = m.M
	u9 = Rq
f7:
	va = 0
	if va <= u9 {
		goto f8
	}
	c = aD
	d = r
	e = y
	f = u7
	g = va
	h = z
	goto a
f6:
	Rr = m.Env.PyObject_SetItem(m, r, u8, aD)
	a = m.M
	u9 = Rr
	goto f7
f8:
	vb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vb {
		goto cr
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vc
	if vc != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cr:
	vd = 763
	cu = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[368])))
	Rt = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[45])))
	Ru = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[7])))
	Rv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[369])))
	aE = Fn4773(m, cu+746720, Rs, Rt, Ru, Rv)
	a = m.M
	if aE == 0 {
		aJ = vd
		goto l
	}
	Rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	Rx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ry = m.G11
	Rz = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[370])))
	if Rx != Ry {
		goto f9
	}
	RA = m.Env.PyDict_SetItem(m, r, ve, aE)
	a = m.M
	vf = RA
ga:
	vg = 0
	if vg <= vf {
		goto gb
	}
	c = aE
	d = r
	e = y
	f = vd
	g = vg
	h = z
	goto a
f9:
	RB = m.Env.PyObject_SetItem(m, r, ve, aE)
	a = m.M
	vf = RB
	goto ga
gb:
	vh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vh {
		goto cs
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = vi
	if vi != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cs:
	vj = 770
	cv = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[371])))
	RD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[45])))
	RE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[7])))
	RF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[372])))
	aF = Fn4773(m, cv+746736, RC, RD, RE, RF)
	a = m.M
	if aF == 0 {
		aJ = vj
		goto l
	}
	RG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	RI = m.G11
	RJ = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[373])))
	if RH != RI {
		goto gc
	}
	RK = m.Env.PyDict_SetItem(m, r, vk, aF)
	a = m.M
	vl = RK
gd:
	vm = 0
	if vm <= vl {
		goto ge
	}
	c = aF
	d = r
	e = y
	f = vj
	g = vm
	h = z
	goto a
gc:
	RL = m.Env.PyObject_SetItem(m, r, vk, aF)
	a = m.M
	vl = RL
	goto gd
ge:
	vn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vn {
		goto ct
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vo
	if vo != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ct:
	vp = 777
	cw = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[374])))
	RN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[45])))
	RO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	RP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[375])))
	S = Fn4773(m, cw+746752, RM, RN, RO, RP)
	a = m.M
	if S == 0 {
		aJ = vp
		goto l
	}
	RQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	RR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	RS = m.Env.PyList_Append(m, RR, S)
	a = m.M
	RT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	RU = m.G11
	RV = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[376])))
	if RT != RU {
		goto gf
	}
	RW = m.Env.PyDict_SetItem(m, r, vq, S)
	a = m.M
	vr = RW
gg:
	vs = 0
	if vs <= vr {
		goto gh
	}
	c = S
	d = r
	e = y
	f = vp
	g = vs
	h = z
	goto a
gf:
	RX = m.Env.PyObject_SetItem(m, r, vq, S)
	a = m.M
	vr = RX
	goto gg
gh:
	vt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vt {
		goto cu
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vu
	if vu != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cu:
	vv = 784
	cx = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[377])))
	RZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[45])))
	R0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[7])))
	R1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[378])))
	aG = Fn4773(m, cx+746768, RY, RZ, R0, R1)
	a = m.M
	if aG == 0 {
		aJ = vv
		goto l
	}
	R2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	R3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R4 = m.G11
	R5 = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[379])))
	if R3 != R4 {
		goto gi
	}
	R6 = m.Env.PyDict_SetItem(m, r, vw, aG)
	a = m.M
	vx = R6
gj:
	vy = 0
	if vy <= vx {
		goto gk
	}
	c = aG
	d = r
	e = y
	f = vv
	g = vy
	h = z
	goto a
gi:
	R7 = m.Env.PyObject_SetItem(m, r, vw, aG)
	a = m.M
	vx = R7
	goto gj
gk:
	vz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < vz {
		goto cv
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = vA
	if vA != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cv:
	cy = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[380])))
	R9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[45])))
	Sa = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[7])))
	Sb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[381])))
	hw = Fn4773(m, cy+746784, R8, R9, Sa, Sb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hw
	hx = 790
	if hw == 0 {
		aJ = hx
		goto l
	}
	Sc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hw)
	a = m.M
	vB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vB
	Sd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Sd
	Se = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[319])))
	a6 = Fn4772(m, Sf, b+68, -2147483647)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vC = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < vC {
		goto cw
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = vD
	if vD != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if a6 == 0 {
		c = 0
		d = r
		e = y
		f = hx
		g = vB
		h = z
		goto a
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Sh = m.G11
	Si = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[324])))
	if Sg != Sh {
		goto gl
	}
	Sj = m.Env.PyDict_SetItem(m, r, vE, a6)
	a = m.M
	vF = Sj
gm:
	vG = 0
	if vG <= vF {
		goto gn
	}
	c = a6
	d = r
	e = y
	f = hx
	g = vG
	h = z
	goto a
gl:
	Sk = m.Env.PyObject_SetItem(m, r, vE, a6)
	a = m.M
	vF = Sk
	goto gm
gn:
	vH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vH {
		goto cx
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vI
	if vI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cx:
	vJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vJ
	hz = 797
	cz = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[382])))
	Sm = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[45])))
	Sn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[7])))
	So = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[383])))
	bi = Fn4773(m, cz+746800, Sl, Sm, Sn, So)
	a = m.M
	if bi == 0 {
		c = 0
		d = r
		e = y
		f = hz
		g = vJ
		h = z
		goto a
	}
	Sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Sq
	Sr = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[319])))
	a7 = Fn4772(m, Ss, b+68, -2147483647)
	a = m.M
	St = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4752(m, St)
	a = m.M
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vK
	vL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < vL {
		goto cy
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = vM
	if vM != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cy:
	if a7 == 0 {
		c = 0
		d = r
		e = y
		f = hz
		g = vK
		h = z
		goto a
	}
	Su = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Sv = m.G11
	Sw = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[384])))
	if Su != Sv {
		goto gp
	}
	Sx = m.Env.PyDict_SetItem(m, r, vN, a7)
	a = m.M
	vO = Sx
gq:
	vP = 0
	if vP <= vO {
		goto gr
	}
	c = a7
	d = r
	e = y
	f = hz
	g = vP
	h = z
	goto a
gp:
	Sy = m.Env.PyObject_SetItem(m, r, vN, a7)
	a = m.M
	vO = Sy
	goto gq
gr:
	vQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vQ {
		goto cz
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vR
	if vR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cz:
	vS = 801
	cA = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[385])))
	SA = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[45])))
	SB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	SC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[386])))
	aH = Fn4773(m, cA+746816, Sz, SA, SB, SC)
	a = m.M
	if aH == 0 {
		aJ = vS
		goto l
	}
	SD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	SF = m.G11
	SG = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[313])))
	if SE != SF {
		goto gs
	}
	SH = m.Env.PyDict_SetItem(m, r, vT, aH)
	a = m.M
	vU = SH
gt:
	vV = 0
	if vV <= vU {
		goto gu
	}
	c = aH
	d = r
	e = y
	f = vS
	g = vV
	h = z
	goto a
gs:
	SI = m.Env.PyObject_SetItem(m, r, vT, aH)
	a = m.M
	vU = SI
	goto gt
gu:
	vW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < vW {
		goto cA
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = vX
	if vX != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cA:
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[358])))
	SL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = Fn4778(m, y, SK, SL, r)
	a = m.M
	if aI == 0 {
		vY = 0
		c = vY
		d = r
		e = y
		f = 696
		g = vY
		h = z
		goto a
	}
	SM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	SN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4781(m, SN, aI)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vZ = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < vZ {
		goto cB
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = v0
	if v0 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cB:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	v1 = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[7])))
	SP = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[358])))
	SQ = m.Env.PyDict_SetItem(m, SO, SP, aI)
	a = m.M
	if !(hB <= SQ) {
		c = aI
		d = r
		e = y
		f = 696
		g = hB
		h = z
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < v2 {
		goto cC
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = v3
	if v3 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cC:
	v4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v4 {
		goto cD
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = v5
	if v5 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cD:
	v6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < v6 {
		goto cE
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = v7
	if v7 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cE:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v8 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < v8 {
		goto cF
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = v9
	if v9 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
cF:
	wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wa
	cB = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[35])))
	SS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	ST = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[7])))
	SU = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[387])))
	hD = Fn4773(m, cB+746832, SR, SS, ST, SU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	if hD == 0 {
		A = 812
		B = wa
		goto e
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hD)
	a = m.M
	SW = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hE = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(wb)+64)) = hE
	wc = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < wc {
		wd = wb
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = wc + 1
	SX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wd = SX
gv:
	we = 0
	wf = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[7])))
	SZ = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[35])))
	S0 = m.Env.PyDict_SetItem(m, SY, SZ, wd)
	a = m.M
	if !(we <= S0) {
		u = 0
		v = we
		w = 812
		x = 1
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < wg {
		goto cG
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = wh
	if wh != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cG:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[389])))
	hG = Fn4772(m, S2, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	if hG == 0 {
		A = 839
		B = wi
		goto e
	}
	wj = 0
	wk = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[7])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[390])))
	S5 = m.Env.PyDict_SetItem(m, S3, S4, hG)
	a = m.M
	if !(wj <= S5) {
		u = 0
		v = wj
		w = 839
		x = 1
		goto d
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wl = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < wl {
		goto cH
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = wm
	if wm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
cH:
	wn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wn
	cC = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	S7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	S8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[7])))
	S9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[391])))
	hI = Fn4773(m, cC+746848, S6, S7, S8, S9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		A = 841
		B = wn
		goto e
	}
	Ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hI)
	a = m.M
	Tb = m.G1
	dF = 0
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Td = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[309])))
	wo = m.Env.PyObject_CallObject(m, Td, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Tc)+56)) = wo
	hJ = 1
	hK = 841
	if wo == dF {
		k = dF
		l = hK
		n = hJ
		goto b
	}
	Te = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[390])))
	wp = Fn4769(m, Tf)
	a = m.M
	if wp == 0 {
		cI = dF
		cJ = hK
		cK = hJ
		goto s
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tg = *(*int32)(unsafe.Add(a, uint32(hL)+56))
	*(*int32)(unsafe.Add(a, uint32(Tg)+8)) = wp
	Th = m.G2
	*(*int32)(unsafe.Add(a, uint32(hL)+72)) = Th + 2539
	cD = 0
	wq = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[7])))
	Tj = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[36])))
	Tk = m.Env.PyDict_SetItem(m, Ti, Tj, hL)
	a = m.M
	if Tk < cD {
		c = cD
		d = cD
		e = cD
		f = hK
		g = cD
		h = hJ
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wr = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < wr {
		goto cI
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = ws
	if ws != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
cI:
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wt
	cE = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[37])))
	Tm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[45])))
	Tn = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7])))
	To = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[392])))
	hN = Fn4773(m, cE+746864, Tl, Tm, Tn, To)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	if hN == 0 {
		A = 892
		B = wt
		goto e
	}
	Tp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hN)
	a = m.M
	wu = 0
	wv = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[7])))
	Tr = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[37])))
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tt = m.Env.PyDict_SetItem(m, Tq, Tr, Ts)
	a = m.M
	if !(wu <= Tt) {
		u = 0
		v = wu
		w = 892
		x = 1
		goto d
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ww = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < ww {
		goto cJ
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = wx
	if wx != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
cJ:
	wy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wy
	cF = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[393])))
	Tv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[45])))
	Tw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[7])))
	Tx = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[394])))
	hP = Fn4773(m, cF+746880, Tu, Tv, Tw, Tx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hP
	if hP == 0 {
		A = 910
		B = wy
		goto e
	}
	Ty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	Tz = m.G1
	dG = 0
	TA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TB = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[309])))
	wz = m.Env.PyObject_CallObject(m, TB, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(TA)+56)) = wz
	hQ = 1
	hR = 910
	if wz == dG {
		k = dG
		l = hR
		n = hQ
		goto b
	}
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[353])))
	wA = Fn4769(m, TD)
	a = m.M
	if wA == 0 {
		cI = dG
		cJ = hR
		cK = hQ
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TE = *(*int32)(unsafe.Add(a, uint32(hS)+56))
	*(*int32)(unsafe.Add(a, uint32(TE)+8)) = wA
	TF = m.G2
	*(*int32)(unsafe.Add(a, uint32(hS)+72)) = TF + 2540
	cG = 0
	wB = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[7])))
	TH = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[393])))
	TI = m.Env.PyDict_SetItem(m, TG, TH, hS)
	a = m.M
	if TI < cG {
		c = cG
		d = cG
		e = cG
		f = hR
		g = cG
		h = hQ
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wC = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < wC {
		goto cK
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = wD
	if wD != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cK:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wE
	cH = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[395])))
	TK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[45])))
	TL = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[7])))
	TM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[396])))
	hU = Fn4773(m, cH+746896, TJ, TK, TL, TM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	if hU == 0 {
		A = 981
		B = wE
		goto e
	}
	TN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hU)
	a = m.M
	TO = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hV = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(wF)+64)) = hV
	wG = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < wG {
		wH = wF
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = wG + 1
	TP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wH = TP
gw:
	wI = 0
	wJ = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[7])))
	TR = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[395])))
	TS = m.Env.PyDict_SetItem(m, TQ, TR, wH)
	a = m.M
	if !(wI <= TS) {
		u = 0
		v = wI
		w = 981
		x = 1
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wK = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < wK {
		goto cL
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = wL
	if wL != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
cL:
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wM
	hX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	if hX == 0 {
		wN = 1
		xl = wN
		xm = wM
		xn = wN
		goto dm
	}
	wO = 0
	wP = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[398])))
	TU = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[399])))
	TV = m.Env.PyDict_SetItem(m, hX, TT, TU)
	a = m.M
	if TV < wO {
		h3 = wO
		goto J
	}
	wQ = 0
	wR = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[7])))
	TX = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[400])))
	TY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TZ = m.Env.PyDict_SetItem(m, TW, TX, TY)
	a = m.M
	if TZ < wQ {
		h3 = wQ
		goto J
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wS = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < wS {
		goto j
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = wT
	if wT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
	goto j
cQ:
	T8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if T8 != 0 {
		goto j
	}
	T9 = m.G1
	Ua = m.G3
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)))
	m.Env.PyErr_SetString(m, Ub, T9+9851)
	a = m.M
	goto j
cS:
	xV = 0
	goto cT
}
func Fn10993(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, xE, b, xF, jm, xG, xH, xI, jn, jo, cJ, V, jp, jq, jr, js int32
	var jt, ju, d7, xJ, xK, xL, xM, d8, jv, d9, jw, xN, ea, xO, eb, xP int32
	var jx, ec, jy, jz, ed, jA, jB, ee, F, ba, jC, jD, ef, xQ, xR, aC int32
	var cK, am, xS, xT, jE, jF, xU, jG, jH, eg, bb, xV, xW, eh, cL, ei int32
	var ej, cM, cN, ek, el, cO, em, xX, xY, jI, jJ, cP, xZ, cQ, jK, jL int32
	var x0, jM, jN, en, cR, jO, x1, jP, jQ, jR, jS, jT, jU, jV, jW, eo int32
	var x2, x3, x4, jX, jY, aD, cS, ep, eq, x5, x6, x7, jZ, j0, j1, j2 int32
	var j3, x8, j4, x9, j5, ya, j6, yb, j7, yc, j8, yd, j9, ye, ka, yf int32
	var kb, yg, kc, yh, kd, yi, ke, yj, kf, yk, kg, yl, kh, ym, ki, yn int32
	var kj, yo, kk, yp, kl, km, yq, bc, bd, kn, ko, kp, kq, kr, yr, ks int32
	var ys, yt, er, yu, yv, kt, be, ku, kv, kw, kx, yw, yx, ky, yy, yz int32
	var es, kz, yA, kA, yB, yC, yD, kB, et, yE, yF, yG, yH, eu, yI, yJ int32
	var kC, kD, yK, yL, kE, yM, kF, yN, kG, yO, kH, yP, kI, yQ, kJ, yR int32
	var kK, yS, kL, W, yT, kM, cT, yU, yV, cU, kN, kO, kP, yW, yX, yY int32
	var ev, kQ, kR, bf, yZ, y0, cV, kS, kT, kU, y1, y2, y3, ew, kV, kW int32
	var bg, y4, y5, cW, kX, kY, kZ, y6, y7, y8, ex, k0, k1, cX, ey, y9 int32
	var za, zb, ez, eA, k2, zc, zd, cY, eB, k3, ze, an, zf, zg, zh, k4 int32
	var k5, eC, k6, k7, eD, eE, zi, zj, zk, zl, zm, zn, bh, zo, k8, zp int32
	var k9, zq, zr, C, bi, eF, la, lb, eG, zs, zt, lc, ld, zu, zv, le int32
	var lf, zw, zx, lg, zy, zz, lh, li, lj, zA, zB, X, lk, ll, lm, ln int32
	var lo, zC, zD, zE, zF, lp, lq, zG, zH, zI, zJ, zK, lr, zL, ls, zM int32
	var zN, eH, lt, lu, lv, zO, lw, N, zP, zQ, lx, eI, ly, lz, eJ, lA int32
	var zR, zS, zT, zU, lB, lC, zV, zW, zX, zY, cZ, zZ, z0, c0, lD, lE int32
	var lF, z1, z2, z3, eK, lG, lH, c1, z4, z5, bj, c2, z6, lI, z7, lJ int32
	var z8, z9, aE, eL, lK, lL, lM, lN, lO, lP, Aa, eM, c3, lQ, Ab, Ac int32
	var Ad, eN, lR, lS, lT, Ae, Af, eO, c4, lU, Ag, Ah, aF, eP, lV, lW int32
	var eQ, lX, Ai, Aj, Ak, lY, lZ, eR, Al, Am, ao, l1, An, Ao, eS, l2 int32
	var Ap, Aq, l3, l4, l5, l6, Ar, As, Y, l7, l8, l9, At, Au, Av, ma int32
	var mb, mc, eT, Aw, Ax, Ay, Az, eU, md, AA, AB, AC, AD, me, AE, AF int32
	var L, AG, AH, AI, AJ, mf, mg, mh, mi, mj, mk, eV, AK, AL, AM, AN int32
	var ml, mm, AO, AP, AQ, AR, AS, ap, mn, AT, eW, mo, AU, O, mp, AV int32
	var eX, mq, mr, c5, ms, AW, AX, AY, mt, mu, mv, AZ, A0, A1, A2, eY int32
	var mw, mx, my, mz, A3, A4, A5, mA, mB, mC, mD, A6, A7, A8, A9, eZ int32
	var mE, mF, e0, mG, Ba, Bb, Bc, Bd, mH, mI, Be, Bf, Bg, Bh, e1, mJ int32
	var Bi, Bj, bk, Bk, Bl, mK, mL, mM, Bm, Bn, mN, mO, e2, Bo, Bp, mP int32
	var mQ, mR, Bq, Br, mS, mT, e3, Bs, Bt, Bu, mU, Bv, Bw, Bx, By, mV int32
	var c6, mW, Bz, BA, BB, K, BC, c7, BD, BE, aG, BF, BG, bl, BH, mX int32
	var mY, mZ, m0, m1, m2, e4, m3, m4, BI, e5, m5, m6, BJ, BK, BL, e6 int32
	var m7, m8, m9, na, e7, nb, nc, c8, e8, BM, BN, BO, BP, BQ, BR, e9 int32
	var nd, ne, nf, BS, BT, BU, fa, ng, nh, fb, fc, BV, BW, BX, BY, ni int32
	var fd, BZ, B0, B1, B2, nj, fe, B3, B4, B5, B6, nk, ff, B7, B8, B9 int32
	var Ca, nl, fg, Cb, Cc, Cd, Ce, nm, fh, Cf, Cg, Ch, Ci, fi, fj, Cj int32
	var Ck, Cl, Cm, fk, Cn, Co, Cp, bm, Cq, Cr, nn, no, np, Cs, Ct, nq int32
	var nr, fl, bn, Cu, Cv, Cw, Cx, D, ns, Cy, Cz, CA, nt, nu, CB, CC int32
	var bo, CD, nv, CE, nw, CF, CG, fm, k, nx, fn, ny, nz, CH, CI, CJ int32
	var nA, fo, CK, CL, CM, nB, CN, CO, nC, nD, nE, fp, fq, bp, CP, CQ int32
	var CR, CS, aq, CT, nF, nG, nH, fr, CU, CV, CW, nI, nJ, CX, CY, nK int32
	var nL, fs, nM, nN, c9, bq, CZ, C0, C1, C2, ft, nO, C3, fu, C4, C5 int32
	var C6, nP, nQ, C7, C8, nR, nS, fv, nT, nU, da, br, C9, Da, Db, Dc int32
	var fw, nV, Dd, fx, De, Df, Dg, nW, nX, Dh, Di, nY, nZ, fy, n0, n1 int32
	var db, bs, Dj, Dk, Dl, Dm, fz, n2, Dn, fA, Do, Dp, Dq, n3, n4, Dr int32
	var Ds, n5, n6, fB, n7, n8, dc, bt, Dt, Du, Dv, Dw, fC, n9, Dx, fD int32
	var Dy, Dz, DA, oa, ob, DB, DC, oc, od, fE, oe, of, dd, bu, DD, DE int32
	var DF, DG, fF, og, DH, fG, DI, DJ, DK, oh, oi, DL, DM, oj, ok, fH int32
	var ol, om, de, bv, DN, DO, DP, DQ, fI, on, DR, fJ, DS, DT, DU, oo int32
	var op, DV, DW, oq, or, fK, os, ot, df, bw, DX, DY, DZ, D0, fL, ou int32
	var D1, fM, D2, D3, D4, ov, ow, D5, D6, ox, oy, fN, oz, oA, dg, bx int32
	var D7, D8, D9, Ea, fO, oB, Eb, fP, Ec, Ed, Ee, oC, oD, Ef, Eg, oE int32
	var oF, fQ, oG, oH, dh, by, Eh, Ei, Ej, Ek, fR, oI, El, fS, Em, En int32
	var Eo, oJ, oK, Ep, Eq, oL, oM, fT, oN, oO, di, bz, Er, Es, Et, Eu int32
	var fU, oP, Ev, fV, Ew, Ex, Ey, oQ, oR, Ez, EA, oS, oT, fW, oU, oV int32
	var dj, bA, EB, EC, ED, EE, fX, oW, EF, fY, EG, EH, EI, oX, oY, EJ int32
	var EK, oZ, o0, fZ, o1, o2, dk, bB, EL, EM, EN, EO, f0, o3, EP, f1 int32
	var EQ, ER, ES, o4, o5, ET, EU, o6, dl, f2, o7, o8, f3, bC, EV, EW int32
	var EX, EY, f4, o9, pa, EZ, pb, E0, E1, E2, pc, f5, pd, pe, E3, dm int32
	var f6, f7, E4, E5, E6, pf, E7, E8, pg, ph, dn, f8, pi, pj, bD, f9 int32
	var bE, E9, Fa, Fb, Fc, aH, Fd, Fe, Ff, Fg, Fh, Fi, pk, pl, pm, ga int32
	var gb, Fj, Fk, Fl, pn, Fm, Fn, po, do, gc, pp, pq, gd, bF, Fo, Fp int32
	var Fq, Fr, ge, pr, ps, Fs, pt, Ft, Fu, Fv, pu, gf, pv, pw, Fw, dp int32
	var gg, gh, Fx, Fy, Fz, px, FA, FB, py, pz, dq, gi, pA, pB, bG, gj int32
	var bH, FC, FD, FE, FF, aI, FG, FH, FI, FJ, FK, FL, pC, pD, pE, gk int32
	var gl, FM, FN, FO, pF, FP, FQ, pG, dr, gm, pH, pI, gn, bI, FR, FS int32
	var FT, FU, gp, pJ, pK, FV, pL, FW, FX, FY, pM, gq, pN, pO, FZ, ds int32
	var gr, gs, F0, F1, F2, pP, F3, F4, pQ, pR, dt, gt, pS, pT, bJ, gu int32
	var bK, F5, F6, F7, F8, aJ, F9, Ga, Gb, Gc, Gd, Ge, pU, pV, pW, gv int32
	var gw, Gf, Gg, Gh, pX, Gi, Gj, pY, du, gx, pZ, p0, gy, bL, Gk, Gl int32
	var Gm, Gn, gz, p1, p2, Go, p3, Gp, Gq, Gr, p4, gA, p5, p6, Gs, dv int32
	var gB, gC, Gt, Gu, Gv, p7, Gw, Gx, p8, p9, dw, gD, qa, qb, bM, gE int32
	var bN, Gy, Gz, GA, GB, aK, GC, GD, GE, GF, GG, GH, qc, qd, qe, gF int32
	var gG, GI, GJ, GK, qf, GL, GM, qg, dx, gH, qh, qi, gI, bO, GN, GO int32
	var GP, GQ, gJ, qj, qk, GR, ql, GS, GT, GU, qm, gK, qn, qo, GV, dy int32
	var gL, gM, GW, GX, GY, qp, GZ, G4, qq, qr, dz, gN, qs, qt, bP, gO int32
	var bQ, Ha, Hb, Hc, Hd, aL, He, Hf, Hg, Hh, Hi, Hj, qu, qv, qw, gP int32
	var gQ, Hk, Hl, Hm, qx, Hn, Ho, qy, dA, gR, qz, qA, gS, bR, Hp, Hq int32
	var Hr, Hs, gT, qB, qC, Ht, qD, Hu, Hv, Hw, qE, gU, qF, qG, Hx, dB int32
	var gV, gW, Hy, Hz, HA, qH, HB, HC, qI, qJ, dC, gX, qK, qL, bS, gY int32
	var bT, HD, HE, HF, HG, aM, HH, HI, HJ, HK, HL, HM, qM, qN, qO, gZ int32
	var g0, HN, HO, HP, qP, HQ, HR, qQ, dD, g1, qR, qS, g2, bU, HS, HT int32
	var HU, HV, g3, qT, qU, HW, qV, HX, HY, HZ, qW, g4, qX, qY, H0, dE int32
	var g5, g6, H1, H2, H3, qZ, H4, H5, q0, q1, dF, g7, q2, q3, bV, g8 int32
	var bW, H6, H7, H8, H9, aN, Ia, Ib, Ic, Id, Ie, If, q4, q5, q6, g9 int32
	var ha, Ig, Ih, Ii, q7, Ij, Ik, q8, dG, hb, q9, ra, hc, bX, Il, Im int32
	var In, Io, hd, rb, rc, Ip, rd, Iq, Ir, Is, re, he, rf, rg, It, dH int32
	var hf, hg, Iu, Iv, Iw, rh, Ix, Iy, ri, rj, t, hh, rk, rl, hi, rm int32
	var Iz, IA, IB, hj, IC, rn, ro, ID, IE, IF, IG, hk, rp, rq, rr, hl int32
	var rs, rt, hm, bY, IH, II, IJ, IK, hn, ru, IL, rv, rw, IM, IN, IO int32
	var IP, ho, rx, ry, dI, bZ, IQ, IR, IS, IT, hp, rz, IU, rA, rB, IV int32
	var IW, IX, IY, hq, rC, rD, dJ, b0, IZ, I0, I1, I2, hr, rE, I3, rF int32
	var I4, I5, I6, I7, hs, rG, rH, dK, b1, I8, I9, Ja, Jb, ht, rI, Jc int32
	var rJ, Jd, Je, Jf, Jg, hu, rK, rL, dL, b2, Jh, Ji, Jj, Jk, hv, rM int32
	var Jl, rN, Jm, Jn, Jo, Jp, hw, rO, rP, dM, b3, Jq, Jr, Js, Jt, hx int32
	var rQ, Ju, rR, Jv, Jw, Jx, Jy, hy, rS, rT, dN, b4, Jz, JA, JB, JC int32
	var hz, rU, JD, rV, JE, JF, JG, JH, hA, rW, rX, dO, b5, JI, JJ, JK int32
	var JL, hB, rY, JM, rZ, JN, JO, JP, JQ, hC, r0, r1, dP, b6, JR, JS int32
	var JT, JU, hD, r2, JV, r3, JW, JX, JY, JZ, hE, r4, r5, dQ, b7, J0 int32
	var J1, J2, J3, hF, r6, J4, r7, J5, J6, J7, J8, hG, r8, r9, dR, b8 int32
	var sa, J9, Ka, hH, sb, Kb, Kc, Kd, hI, sc, sd, se, Ke, Kf, hJ, hK int32
	var Kg, Kh, sf, hL, sg, sh, si, Ki, Kj, sj, Kk, Kl, hM, sk, sl, sm int32
	var Km, Kn, b9, hN, Ko, sn, Kp, so, Kq, Kr, hO, hP, sp, sq, sr, Ks int32
	var Kt, ss, Ku, Kv, hQ, st, su, sv, Kw, Kx, hR, hS, Ky, Kz, sw, hT int32
	var sx, sy, sz, KA, KB, sA, KC, KD, hU, sB, sC, dS, KE, KF, KG, I int32
	var KH, dT, KI, KJ, KK, KL, KM, dU, KN, KO, KP, KQ, sD, KR, KS, KT int32
	var KU, sE, KV, KW, KX, KY, sF, KZ, K0, K1, K2, ca, K3, K4, K5, K6 int32
	var hV, K7, K8, K9, La, Lb, sG, cb, Lc, Ld, Le, Lf, hW, Lg, sH, sI int32
	var Lh, Li, Lj, Lk, hX, sJ, sK, hY, cc, Ll, Lm, Ln, Lo, hZ, Lp, sL int32
	var sM, Lq, Lr, Ls, Lt, h0, sN, sO, h1, cd, Lu, Lv, Lw, Lx, h2, Ly int32
	var sP, sQ, Lz, LA, LB, LC, h3, sR, sS, sT, LD, LE, Z, sU, LF, LG int32
	var LH, LI, sV, sW, LJ, dV, sX, sY, sZ, s0, LK, LL, s1, LM, LN, h4 int32
	var h5, h6, h7, LO, s2, h8, s3, s4, s5, h9, s6, s7, dW, s8, LP, LQ int32
	var LR, LS, ia, s9, ta, LT, LU, ce, aO, ib, ic, LV, tb, LW, tc, LX int32
	var LY, id, ie, td, te, tf, LZ, L0, L3, tg, ig, th, ti, cf, L4, L6 int32
	var tj, tk, Ma, Mb, tl, ih, Mc, Md, ii, tm, Me, Mf, tn, to, aP, ij int32
	var tp, tq, ik, tr, ts, il, tt, tu, tv, tw, Mg, Mh, Mi, tx, ty, Mj int32
	var Mk, aa, Ml, tz, Mm, tA, Mn, Mo, im, tB, tC, Mp, tD, Mq, Mr, tE int32
	var in, tF, tG, dX, io, tH, tI, Ms, Mt, Mu, ip, tJ, tK, Mv, Mw, ab int32
	var tL, Mx, My, Mz, MA, tM, tN, MB, dY, tO, tP, tQ, tR, MC, MD, iq int32
	var ir, tS, aQ, is, tT, tU, tV, tW, ME, MF, MG, tX, tY, MH, MI, P int32
	var MJ, MK, tZ, ML, MM, t0, dZ, it, iu, MN, MO, t1, MP, MQ, aR, MR int32
	var MS, MT, aS, t2, t3, iv, t4, t5, iw, t6, t7, ix, t8, t9, ua, ub int32
	var uc, ud, MU, MV, MW, ue, uf, iy, iz, MX, MY, ac, MZ, ug, M0, uh int32
	var M1, M2, ar, ui, uj, uk, M3, M4, ul, um, un, cg, ch, M5, M6, aT int32
	var ci, as, uo, up, M7, M8, aU, uq, ur, us, ut, uu, d0, uv, M9, Na int32
	var Nb, Nc, iA, uw, ux, Nd, Ne, cj, iB, iC, Nf, uy, Ng, uz, Nh, Ni int32
	var at, iD, uA, uB, iE, Nj, Nk, uC, uD, uE, ck, cl, Nl, Nm, aV, cm int32
	var uF, uG, uH, Nn, No, aW, Np, aX, iF, uI, uJ, uK, uL, uM, uN, Nq int32
	var Nr, Ns, uO, uP, uQ, Nt, Nu, aY, uR, uS, Nv, Nw, Nx, uT, uU, uV int32
	var uW, Ny, Nz, NA, NB, uX, iG, cn, NC, ND, NE, NF, au, NG, uY, uZ int32
	var NH, NI, NJ, u0, u1, u2, u3, NK, NL, NM, NN, u4, iH, co, NO, NP int32
	var NQ, NR, ad, NS, NT, iI, u5, u6, u7, NU, NV, NW, u8, u9, va, iJ int32
	var cp, NX, NY, NZ, N0, av, N1, vb, vc, N2, N3, N4, vd, ve, vf, iK int32
	var cq, N5, N6, N7, N8, aw, N9, vg, vh, Oa, Ob, Oc, vi, vj, vk, iL int32
	var cr, Od, Oe, Of, Og, ax, Oh, vl, vm, Oi, Oj, Ok, vn, vo, vp, vq int32
	var Ol, Om, On, Oo, vr, iM, cs, Op, Oq, Or, Os, ae, Ot, Ou, iN, vs int32
	var vt, vu, Ov, Ow, Ox, vv, vw, vx, vy, Oy, Oz, OA, OB, vz, iO, OC int32
	var OD, OE, OF, vA, iP, ct, OG, OH, OI, OJ, ay, OK, vB, vC, OL, OM int32
	var ON, vD, vE, vF, iQ, cu, OO, OP, OQ, OR, az, OS, vG, vH, OT, OU int32
	var OV, vI, vJ, vK, iR, cv, OW, OX, OY, OZ, af, O0, O1, iS, vL, vM int32
	var vN, O2, O3, O4, vO, vP, vQ, iT, cw, O5, O6, O7, O8, aA, O9, vR int32
	var vS, Pa, Pb, Pc, vT, vU, Pd, Pe, iU, iV, vV, Pf, Pg, aZ, iW, vW int32
	var vX, vY, vZ, v0, Ph, Pi, Pj, v1, v2, iX, iY, Pk, Pl, cx, Pm, Pn int32
	var Po, a0, Pp, v3, v4, v5, v6, v7, Pq, Pr, Ps, v8, v9, Pt, Pu, iZ int32
	var i0, wa, Pv, Pw, a1, i1, wb, wc, wd, we, wf, Px, Py, Pz, wg, wh int32
	var i2, i3, PA, PB, cy, PC, PD, PE, a2, PF, wi, wj, wk, wl, wm, PG int32
	var PH, PI, wn, wo, PJ, PK, i4, i5, wp, PL, PM, a3, i6, wq, wr, ws int32
	var wt, wu, PN, PO, PP, wv, ww, i7, i8, PQ, PR, cz, PS, PT, PU, a4 int32
	var PV, wx, wy, wz, wA, wB, PW, PX, PY, wC, wD, wE, PZ, P0, a5, wF int32
	var P1, P2, wG, wH, wI, P3, P4, i9, wJ, d1, ja, wK, wL, cA, wM, wN int32
	var a6, wO, wP, P5, P6, P7, wQ, wR, aB, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, Q, R, jb, w0, w1, S, T, w2, jc, jd, je, w3, w4, w5, cB int32
	var cC, cD, w6, w7, w8, w9, ag, ah, ai, xa, l, n, xb, z, A, B int32
	var u, v, w, xc, c, d, e, xd, a7, a8, a9, xe, xf, J, G, H int32
	var o, p, q, xg, jf, P8, P9, Qa, xh, xi, xj, xk, xl, E, aj, ak int32
	var jg, jh, ji, xm, f, g, h, i, j, d2, xn, xo, cE, cF, cG, cH int32
	var cI, xp, xq, r, s, x, y, d3, xr, xs, xt, xu, d4, xv, xw, xx int32
	var xy, Qb, xz, Qc, Qd, jj, xA, d5, Qe, xB, xC, Qf, Qg, Qh, Qi, U int32
	var Qj, Qk, xD, jk, jl int32
	var Ql, Qm, Qn, Qo, d6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xN, BC, Cy, CT, C3, Dd, Dn, Dx, DH, DR, D1, Eb, El, Ev, EF, EP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EZ, Fd, Fs, FG, FV, F9, Go, GC, GR, He, Ht, HH, HW, Ia, Ip, IC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = IL, IU, I3, Jc, Jl, Ju, JD, JM, JV, J4, Lg, Lp, Ly, NG, NS, N1
	_, _, _, _, _, _, _ = N9, Oh, Ot, OK, OS, O0, O9
	al = 0
	xE = m.G0
	b = xE - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	xF = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[401])))
	if jm == al {
		goto cz
	}
	if jm == l0 {
		jk = b
		jl = al
		goto J
	}
	xG = m.G1
	xH = m.G6
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	m.Env.PyErr_SetString(m, xI, xG+103802)
	a = m.M
	jk = b
	jl = -1
J:
	m.G0 = jk + 272
	return jl
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	jn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jn {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jn + 1
cA:
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[401]))) = l0
	cJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[402]))) = cJ
	V = 1
	if cJ == 0 {
		E = V
		goto h
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jp + 1
cB:
	jq = m.G1
	jr = m.Env.PyImport_AddModuleRef(m, jq+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[403]))) = jr
	if jr == 0 {
		E = V
		goto h
	}
	js = m.G1
	jt = m.Env.PyImport_AddModuleRef(m, js+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[404]))) = jt
	if jt == 0 {
		E = V
		goto h
	}
	ju = 0
	d7 = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[401])))
	xK = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[403])))
	xL = m.Env.PyObject_SetAttrString(m, xJ, d7+84169, xK)
	a = m.M
	if xL < ju {
		aj = ju
		ak = V
		goto n
	}
	xM = m.G7
	d8 = *(*int32)(unsafe.Add(a, uint32(xM)))
	if d8&-65536 == 51314688 {
		goto K
	}
	jv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(d8) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(d8)>>(uint(jv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	d9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9 + 66537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d9 + 46433
	jw = b + 64
	xN = m.Env.PyOS_snprintf(m, jw, int32(200), d9+68343, b+jv)
	a = m.M
	ea = 0
	xO = m.Env.PyErr_WarnEx(m, ea, jw, int32(1))
	a = m.M
	if ea <= xO {
		goto K
	}
	jg = ea
	jh = 0
	ji = 1
L:
	xm = 0
	f = jg
	g = xm
	h = jh
	i = ji
	j = xm
b:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d2 == 0 {
		goto z
	}
	xn = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < xn {
		goto z
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = xo
	if xo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
z:
	if g == 0 {
		r = f
		s = h
		x = i
		y = j
		goto f
	}
	cE = f
	cF = g
	cG = h
	cH = i
	cI = j
M:
	xp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < xp {
		r = cE
		s = cG
		x = cH
		y = cI
		goto f
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = xq
	if xq != 0 {
		r = cE
		s = cG
		x = cH
		y = cI
		goto f
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	r = cE
	s = cG
	x = cH
	y = cI
f:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d3 == 0 {
		goto A
	}
	xr = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < xr {
		goto A
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = xs
	if xs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
A:
	if r == 0 {
		goto B
	}
	xt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < xt {
		goto B
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = xu
	if xu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d4 == 0 {
		goto C
	}
	xv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < xv {
		goto C
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = xw
	if xw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
C:
	if s == 0 {
		goto D
	}
	xx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < xx {
		goto D
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = xy
	if xy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	Qb = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[401])))
	if xz == 0 {
		goto cC
	}
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[402])))
	if y^1|base.B2i32(Qd == 0) != 0 {
		d5 = xz
		goto cD
	}
	jj = m.G1
	Fn11017(m, jj+66532, x, jj+2551)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[401])))
	if xA == 0 {
		U = b
		goto o
	}
	d5 = xA
cD:
	Qe = m.G1
	*(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[401]))) = 0
	xB = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < xB {
		U = b
		goto o
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = xC
	if xC != 0 {
		U = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	U = b
o:
	Qj = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[401])))
	if Qk != 0 {
		goto cE
	}
	xD = -1
cF:
	jk = U
	jl = xD
	goto J
n:
	jg = aj
	jh = 0
	ji = ak
	goto L
h:
	aj = 0
	ak = E
	goto n
K:
	eb = 0
	xP = m.G1
	jx = m.Env.PyTuple_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[405]))) = jx
	if jx == eb {
		aj = eb
		ak = V
		goto n
	}
	ec = 0
	jy = m.G1
	jz = m.Env.PyBytes_FromStringAndSize(m, jy+104833, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[406]))) = jz
	if jz == ec {
		aj = ec
		ak = V
		goto n
	}
	ed = 0
	jA = m.G1
	jB = m.Env.PyUnicode_FromStringAndSize(m, jA+104833, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[407]))) = jB
	if jB == ed {
		aj = ed
		ak = V
		goto n
	}
	ee = 0
	F = m.Env.PyBytes_FromStringAndSize(m, ee, int32(11583))
	a = m.M
	if F == ee {
		aj = ee
		ak = V
		goto n
	}
	ba = F + 16
	jC = 0
	jD = jC
	ef = jC
cG:
	xQ = m.G1
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(xQ+608960+ef))))
	aC = jD
	cK = xR | 65280
	am = ef + 1
cH:
	if cK&1 == 0 {
		goto cI
	}
	xS = m.G1
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(xS+608960+am))))
	*(*uint8)(unsafe.Add(a, uint32(ba+aC))) = uint8(xT)
	jE = 1
	cM = aC + jE
	cN = am + jE
cJ:
	if 11583 <= uint32(cM) {
		goto cK
	}
	if cK&512 == 0 {
		jD = cM
		ef = cN
		goto cG
	}
	aC = cM
	cK = int32(uint32(cK) >> 1)
	am = cN
	goto cH
cK:
	if cN != 7094 {
		goto cL
	}
	ek = 0
	el = ek
	cO = ek
	em = ek
cM:
	xX = m.G1
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(xX+607120+cO))))
	jI = xY & 4095
	jJ = 0
	cP = m.Env.PyUnicode_DecodeUTF8(m, ba+el, jI, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	if cP == jJ {
		cQ = cP
		goto N
	}
	if uint32(em) < 74 {
		cQ = cP
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cQ = xZ
N:
	if cQ != 0 {
		goto cN
	}
	jK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jK {
		goto E
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jL
	if jL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aj = 0
	ak = 1
	goto n
cI:
	jF = am + 2
	xU = m.G1
	jG = xU + 608960 + am
	jH = int32(*(*int8)(unsafe.Add(a, uint32(jG))))
	eg = jH & 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(jG+1))))
	if jH <= -1 {
		goto cO
	}
	eh = jF
	cL = bb
	ei = eg
O:
	ej = cL + 3
	if ej == 0 {
		goto cP
	}
	base.MemoryCopy(m, ba+aC, ba+(aC-(ei+cL))+-3, ej)
cP:
	cM = ej + aC
	cN = eh
	goto cJ
cO:
	if !(base.I32_extend8_s(bb) < 0) {
		eh = jF
		cL = bb & 31
		ei = bb<<2&384 + eg
		goto O
	}
	xV = m.G1
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV+608960+am+2))))
	eh = am + 3
	cL = xW
	ei = bb<<7&16256 + eg
	goto O
P:
	jg = 0
	jh = xl
	ji = xh
	goto L
Q:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = 0
	ak = xk
	goto n
cL:
	P8 = m.G1
	P9 = m.G6
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)))
	m.Env.PyErr_SetString(m, Qa, P8+67512)
	a = m.M
	xh = 1
	xi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xi {
		xl = 0
		goto P
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = xj
	if xj != 0 {
		xl = 0
		goto P
	}
	xk = xh
	goto Q
cQ:
	en = jM
	cR = -264
cR:
	jO = m.G1
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(jO+608688+cR+264))))
	jP = x1 & 1023
	jQ = m.Env.PyBytes_FromStringAndSize(m, ba+en, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO+970468+cR+2352))) = jQ
	if jQ != 0 {
		goto cS
	}
	jR = 1
	jS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jS {
		xg = 0
		goto R
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jT
	if jT != 0 {
		xg = 0
		goto R
	}
	xk = jR
	goto Q
cN:
	x0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(x0+970468+cO+520))) = cQ
	jM = el + jI
	jN = em + 1
	if jN != 392 {
		el = jM
		cO = cO + 4
		em = jN
		goto cM
	}
	goto cQ
R:
	jf = 0
	f = jf
	g = xg
	h = jf
	i = jR
	j = jf
	goto b
cT:
	jV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jV {
		goto S
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jW
	if jW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	eo = 520
cU:
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2+970468+eo)))
	x4 = m.Env.PyObject_Hash(m, x3)
	a = m.M
	if x4 == -1 {
		goto E
	}
	jX = eo + 4
	if jX != 2352 {
		eo = jX
		goto cU
	}
	jY = m.G1
	aD = 0
	cS = -192
	ep = jY + 616036
	eq = jY + 615840
cV:
	if 27 < uint32(aD) {
		goto cW
	}
	x5 = m.G1
	Ql = int64(*(*int8)(unsafe.Add(a, uint32(x5+616064+aD))))
	d6 = Ql
F:
	x7 = m.G1
	jZ = m.Env.PyLong_FromLongLong(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x7+970468+cS+2544))) = jZ
	j0 = 1
	if jZ == 0 {
		E = j0
		goto h
	}
	j1 = cS + 4
	if j1 != 0 {
		aD = aD + 1
		cS = j1
		ep = ep + 2
		eq = eq + 8
		goto cV
	}
	j2 = m.G1
	j3 = m.Env.PyLong_FromString(m, j2+616224, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[408]))) = j3
	if j3 == 0 {
		E = j0
		goto h
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j4 = 1
	x9 = m.G1
	j5 = m.Env.PyLong_FromString(m, x8+j4, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[409]))) = j5
	if j5 == 0 {
		E = j4
		goto h
	}
	ya = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j6 = 1
	yb = m.G1
	j7 = m.Env.PyLong_FromString(m, ya+j6, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[410]))) = j7
	if j7 == 0 {
		E = j6
		goto h
	}
	yc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j8 = 1
	yd = m.G1
	j9 = m.Env.PyLong_FromString(m, yc+j8, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[411]))) = j9
	if j9 == 0 {
		E = j8
		goto h
	}
	ye = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ka = 1
	yf = m.G1
	kb = m.Env.PyLong_FromString(m, ye+ka, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[412]))) = kb
	if kb == 0 {
		E = ka
		goto h
	}
	yg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kc = 1
	yh = m.G1
	kd = m.Env.PyLong_FromString(m, yg+kc, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[413]))) = kd
	if kd == 0 {
		E = kc
		goto h
	}
	yi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ke = 1
	yj = m.G1
	kf = m.Env.PyLong_FromString(m, yi+ke, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[414]))) = kf
	if kf == 0 {
		E = ke
		goto h
	}
	yk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kg = 1
	yl = m.G1
	kh = m.Env.PyLong_FromString(m, yk+kg, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[415]))) = kh
	if kh == 0 {
		E = kg
		goto h
	}
	ym = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ki = 1
	yn = m.G1
	kj = m.Env.PyLong_FromString(m, ym+ki, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[416]))) = kj
	if kj == 0 {
		E = ki
		goto h
	}
	yo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kk = 1
	yp = m.G1
	kl = m.Env.PyLong_FromString(m, yo+kk, b+64, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[417]))) = kl
	if kl == 0 {
		E = kk
		goto h
	}
	km = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if km == 0 {
		goto w
	}
	yq = m.G1
	bc = m.Env.PyUnicode_FromStringAndSize(m, yq+94257, int32(9))
	a = m.M
	if bc == 0 {
		goto w
	}
	bd = m.Env.PyObject_GetItem(m, km, bc)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kn {
		goto T
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ko
	if ko != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
T:
	if bd == 0 {
		goto w
	}
	kp = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kq {
		goto U
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kr
	if kr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
U:
	if kp == -1 {
		goto w
	}
	yr = m.G1
	*(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[418]))) = kp
cX:
	er = 0
	yu = m.Env.PyErr_Occurred(m)
	a = m.M
	if yu != 0 {
		J = er
		goto i
	}
	yv = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yv
	kt = 1
	be = m.Env.PyTuple_Pack(m, kt, b)
	a = m.M
	if be == 0 {
		goto cY
	}
	ku = m.G1
	kv = Fn10994(m, 0, ku+847872, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[419]))) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kw {
		ky = kv
		goto cZ
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kx
	if kx != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
c0:
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[419])))
	ky = yx
cZ:
	if ky != 0 {
		goto c1
	}
cY:
	yy = m.Env.PyErr_Occurred(m)
	a = m.M
	if yy != 0 {
		G = er
		H = kt
		goto j
	}
c1:
	yz = m.Env.PyErr_Occurred(m)
	a = m.M
	if yz != 0 {
		J = er
		goto i
	}
	es = m.G1
	kz = 0
	yA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[419])))
	kA = Fn10994(m, yA, es+847960, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[420]))) = kA
	if kA != 0 {
		goto c2
	}
	yB = m.Env.PyErr_Occurred(m)
	a = m.M
	if yB != 0 {
		J = kz
		goto i
	}
c2:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[421])))
	if yD == 0 {
		goto c3
	}
	kB = 0
	et = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[401])))
	yF = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[422])))
	yG = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[423])))
	yH = m.Env.PyObject_SetAttr(m, yE, yF, yG)
	a = m.M
	if yH < kB {
		J = kB
		goto i
	}
c3:
	eu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eu != 0 {
		goto c4
	}
	G = 0
	H = 1
j:
	o = G
	p = 0
	q = H
d:
	f = o
	g = 0
	h = p
	i = q
	j = 1
	goto b
cS:
	jU = cR + 4
	if jU != 0 {
		en = en + jP
		cR = jU
		goto cR
	}
	goto cT
cW:
	if !(31 < uint32(aD)) {
		Qm = int64(*(*int16)(unsafe.Add(a, uint32(ep))))
		d6 = Qm
		goto F
	}
	if !(35 < uint32(aD)) {
		x6 = m.G1
		Qn = int64(*(*int32)(unsafe.Add(a, uint32(x6+616112+cS+64))))
		d6 = Qn
		goto F
	}
	Qo = *(*int64)(unsafe.Add(a, uint32(eq)))
	d6 = Qo
	goto F
i:
	G = J
	H = 1
	goto j
V:
	G = 0
	H = xf
	goto j
w:
	ks = 1
	ys = m.G1
	*(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[418]))) = ks
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt != 0 {
		xf = ks
		goto V
	}
	goto cX
c4:
	yI = m.G1
	yJ = m.Env.PyDict_GetItemString(m, eu, yI+66537)
	a = m.M
	if yJ != 0 {
		goto c5
	}
	kC = 0
	kD = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[401])))
	yL = m.Env.PyDict_SetItemString(m, eu, kD+66537, yK)
	a = m.M
	if yL < kC {
		J = kC
		goto i
	}
c5:
	kE = 0
	yM = Fn10995(m)
	a = m.M
	if yM < kE {
		J = kE
		goto i
	}
	kF = 0
	yN = Fn10996(m)
	a = m.M
	if yN < kF {
		J = kF
		goto i
	}
	kG = 0
	yO = Fn10997(m)
	a = m.M
	if yO < kG {
		J = kG
		goto i
	}
	kH = 0
	yP = Fn10998(m)
	a = m.M
	if yP < kH {
		J = kH
		goto i
	}
	kI = 0
	yQ = Fn10999(m)
	a = m.M
	if yQ < kI {
		J = kI
		goto i
	}
	kJ = 0
	yR = Fn11000(m)
	a = m.M
	if yR < kJ {
		J = kJ
		goto i
	}
	kK = 0
	yS = Fn11001(m)
	a = m.M
	if yS < kK {
		J = kK
		goto i
	}
	kL = 0
	W = 1
	yT = Fn11002(m)
	a = m.M
	if !(kL <= yT) {
		kM = 0
		f = kL
		g = kM
		h = kM
		i = 1
		j = W
		goto b
	}
	cT = 0
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[424])))
	cU = Fn11003(m, yV, cT, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	kN = 59
	if cU == cT {
		a7 = cT
		a8 = kN
		a9 = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	kO = 0
	kP = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[402])))
	yX = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[424])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, cU)
	a = m.M
	if yY < kO {
		c = kO
		d = kN
		e = W
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < kQ {
		goto W
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = kR
	if kR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
W:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[425])))
	cV = Fn11003(m, y0, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	kS = 60
	if cV == bf {
		a7 = bf
		a8 = kS
		a9 = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	kT = 0
	kU = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[402])))
	y2 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[425])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, cV)
	a = m.M
	if y3 < kT {
		c = kT
		d = kS
		e = W
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kV = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kV {
		goto X
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = kW
	if kW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
X:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[426])))
	cW = Fn11003(m, y5, bg, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	kX = 61
	if cW == bg {
		a7 = bg
		a8 = kX
		a9 = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	kY = 0
	kZ = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[402])))
	y7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[426])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, cW)
	a = m.M
	if y8 < kY {
		c = kY
		d = kX
		e = W
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k0 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < k0 {
		goto Y
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = k1
	if k1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
Y:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	ey = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[429])))
	ez = Fn11003(m, zb, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ez
	eA = 63
	if ez == cX {
		u = cX
		v = eA
		w = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	k2 = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[428])))
	zd = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[427])))
	cY = 1
	eB = zd
	k3 = cY
c6:
	ze = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = Fn11004(m, ze, eB)
	a = m.M
	if an != 0 {
		goto c7
	}
	f = 0
	g = an
	h = cX
	i = eA
	j = cY
	goto b
t:
	xe = 0
	f = xe
	g = xe
	h = a7
	i = a8
	j = a9
	goto b
a:
	xd = 0
	f = xd
	g = c
	h = xd
	i = d
	j = e
	goto b
e:
	xc = 0
	f = xc
	g = xc
	h = u
	i = v
	j = w
	goto b
c8:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < k6 {
		goto Z
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = k7
	if k7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
Z:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[402])))
	zj = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[430])))
	zk = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[431])))
	zl = m.Env.PyDict_SetItem(m, zi, zj, zk)
	a = m.M
	if eD <= zl {
		goto c9
	}
	ag = eD
	ah = 66
	ai = cY
q:
	xa = 0
	f = ag
	g = xa
	h = xa
	i = ah
	j = ai
	goto b
c7:
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[402])))
	zh = m.Env.PyDict_SetItem(m, zg, eB, an)
	a = m.M
	if zh < 0 {
		c = an
		d = eA
		e = cY
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k4 {
		goto aa
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k5
	if k5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	if k3&1 != 0 {
		eB = zc
		k3 = 0
		goto c6
	}
	goto c8
g:
	f = 0
	g = z
	h = A
	i = B
	j = 1
	goto b
c:
	xb = 0
	f = xb
	g = l
	h = xb
	i = n
	j = 1
	goto b
c9:
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[425])))
	bh = Fn11005(m, zn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	if bh != 0 {
		goto da
	}
	S = 69
	T = 1
p:
	w2 = 0
	r = w2
	s = w2
	x = S
	y = T
	goto f
ab:
	ag = 0
	ah = w9
	ai = c4
	goto q
ac:
	f = ao
	g = 0
	h = w8
	i = eR
	j = c4
	goto b
ad:
	w7 = 0
	f = w7
	g = w6
	h = w7
	i = 95
	j = 1
	goto b
u:
	f = 0
	g = cB
	h = cC
	i = cD
	j = 1
	goto b
ae:
	o = 0
	p = w4
	q = w5
	goto d
G:
	w3 = 0
	cE = w3
	cF = jc
	cG = w3
	cH = jd
	cI = je
	goto M
da:
	zo = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[432])))
	zp = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(zp)+72))
	if k9 == 0 {
		goto db
	}
	zq = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, bh, k8)
	a = m.M
	C = zq
dc:
	bi = 69
	if C == 0 {
		xf = bi
		goto V
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	la = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < la {
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
af:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[433])))
	lc = Fn11006(m, C, zt)
	a = m.M
	if lc < eG {
		z = C
		A = eG
		B = bi
		goto g
	}
	if lc != 0 {
		goto H
	}
	ld = 0
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[434])))
	le = Fn11006(m, C, zv)
	a = m.M
	if le < ld {
		z = C
		A = ld
		B = bi
		goto g
	}
	if le != 0 {
		goto H
	}
	lf = 0
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[435])))
	lg = Fn11006(m, C, zx)
	a = m.M
	if lg < lf {
		z = C
		A = lf
		B = bi
		goto g
	}
	if lg != 0 {
		goto H
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[436])))
	lh = Fn11006(m, C, zz)
	a = m.M
	if lh < 0 {
		l = C
		n = bi
		goto c
	}
	li = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < li {
		goto ag
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lj
	if lj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if lh != 0 {
		goto x
	}
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[425])))
	X = Fn11005(m, zB)
	a = m.M
	if X != 0 {
		goto dd
	}
	G = 0
	H = 71
	goto j
db:
	zr = m.Env.PyObject_GetAttr(m, bh, k8)
	a = m.M
	C = zr
	goto dc
v:
	mc = 0
	eT = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[402])))
	Ax = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[437])))
	Ay = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[438])))
	Az = m.Env.PyDict_SetItem(m, Aw, Ax, Ay)
	a = m.M
	if mc <= Az {
		goto de
	}
	G = mc
	H = 80
	goto j
dd:
	zK = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[432])))
	zL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if ls == 0 {
		goto df
	}
	zM = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, X, lr)
	a = m.M
	eH = zM
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH != 0 {
		goto dh
	}
	lt = 0
	cE = lt
	cF = X
	cG = lt
	cH = 71
	cI = 1
	goto M
x:
	lm = 0
	ln = 70
	lo = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[402])))
	zD = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[439])))
	zE = m.G10
	zF = m.Env.PyDict_SetItem(m, zC, zD, zE)
	a = m.M
	if zF < lm {
		l = lm
		n = ln
		goto c
	}
	lp = 0
	lq = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[402])))
	zH = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[440])))
	zI = m.G10
	zJ = m.Env.PyDict_SetItem(m, zG, zH, zI)
	a = m.M
	if zJ < lp {
		l = lp
		n = ln
		goto c
	}
	goto v
H:
	lk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lk {
		goto x
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ll
	if ll != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto x
df:
	zN = m.Env.PyObject_GetAttr(m, X, lr)
	a = m.M
	eH = zN
	goto dg
dh:
	lu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lu {
		goto ah
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lv
	if lv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	zO = m.G1
	lw = 0
	N = 1
	zP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zQ = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[441])))
	lx = Fn11006(m, zP, zQ)
	a = m.M
	if !(lw <= lx) {
		ag = lw
		ah = 71
		ai = N
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ly = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ly {
		goto ai
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = lz
	if lz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ai:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	if lx == eJ {
		goto di
	}
	lA = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[402])))
	zS = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[440])))
	zT = m.G9
	zU = m.Env.PyDict_SetItem(m, zR, zS, zT)
	a = m.M
	if 0 <= zU {
		goto dj
	}
	ag = eJ
	ah = 72
	ai = N
	goto q
di:
	cZ = 0
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[432])))
	c0 = Fn11003(m, z0, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	lD = 75
	if c0 == cZ {
		c = cZ
		d = lD
		e = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	lE = 0
	lF = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[402])))
	z2 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[432])))
	z3 = m.Env.PyDict_SetItem(m, z1, z2, c0)
	a = m.M
	if z3 < lE {
		c = lE
		d = lD
		e = N
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lG = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < lG {
		goto aj
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = lH
	if lH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aj:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[432])))
	bj = Fn11005(m, z5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	c2 = 76
	if bj == c1 {
		u = c1
		v = c2
		w = N
		goto e
	}
	z6 = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[442])))
	z7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(z7)+72))
	if lJ == 0 {
		goto dk
	}
	z8 = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, bj, lI)
	a = m.M
	aE = z8
dl:
	if aE == 0 {
		a7 = c1
		a8 = c2
		a9 = N
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lK {
		goto ak
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = lL
	if lL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ak:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	lN = Fn11007(m, aE, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lO {
		eM = lN
		goto dm
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lP
	if lP != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
dn:
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = Aa
dm:
	if eM == 0 {
		c = lM
		d = c2
		e = N
		goto a
	}
	c3 = 0
	lQ = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[402])))
	Ac = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[443])))
	Ad = m.Env.PyDict_SetItem(m, Ab, Ac, eM)
	a = m.M
	if Ad < c3 {
		f = c3
		g = c3
		h = c3
		i = c2
		j = N
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lR = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
al:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lT
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[443])))
	eO = Fn11005(m, Af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	if eO != 0 {
		goto do
	}
	r = lT
	s = 0
	x = 77
	y = 1
	goto f
dj:
	lB = 0
	lC = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[402])))
	zW = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[439])))
	zX = m.G10
	zY = m.Env.PyDict_SetItem(m, zV, zW, zX)
	a = m.M
	if lB <= zY {
		goto v
	}
	ag = lB
	ah = 73
	ai = N
	goto q
dk:
	z9 = m.Env.PyObject_GetAttr(m, bj, lI)
	a = m.M
	aE = z9
	goto dl
do:
	c4 = 1
	lU = 77
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[444])))
	aF = Fn11008(m, eO, Ah)
	a = m.M
	if aF == 0 {
		w9 = lU
		goto ab
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lV = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < lV {
		goto am
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = lW
	if lW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
am:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	lX = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[402])))
	Aj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[439])))
	Ak = m.Env.PyDict_SetItem(m, Ai, Aj, aF)
	a = m.M
	if !(eQ <= Ak) {
		f = aF
		g = 0
		h = eQ
		i = lU
		j = c4
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lY {
		goto an
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lZ
	if lZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
an:
	eR = 78
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[443])))
	ao = Fn11005(m, Am)
	a = m.M
	if ao == 0 {
		w9 = eR
		goto ab
	}
	l1 = 0
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[445])))
	eS = Fn11006(m, ao, Ao)
	a = m.M
	if eS < l1 {
		w8 = l1
		goto ac
	}
	if eS != 0 {
		l4 = eS
		goto dp
	}
	l2 = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[446])))
	l3 = Fn11006(m, ao, Aq)
	a = m.M
	if l3 < l2 {
		w8 = l2
		goto ac
	}
	l4 = l3
dp:
	l5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < l5 {
		goto ao
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = l6
	if l6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	Ar = m.G10
	As = m.G9
	if l4 != 0 {
		goto dq
	}
	Y = Ar
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < l7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = l7 + 1
ds:
	l8 = 0
	l9 = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[402])))
	Au = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[440])))
	Av = m.Env.PyDict_SetItem(m, At, Au, Y)
	a = m.M
	if l8 <= Av {
		goto dt
	}
	f = Y
	g = 0
	h = l8
	i = eR
	j = c4
	goto b
dq:
	Y = As
	goto dr
dt:
	ma = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ma {
		goto v
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mb
	if mb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto v
de:
	eU = 0
	md = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[402])))
	AB = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[447])))
	AC = m.G10
	AD = m.Env.PyDict_SetItem(m, AA, AB, AC)
	a = m.M
	if !(eU <= AD) {
		G = eU
		H = 81
		goto j
	}
	me = 82
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[439])))
	L = Fn11005(m, AF)
	a = m.M
	if L == 0 {
		o = eU
		p = 0
		q = me
		goto d
	}
	AG = m.G9
	if L == AG {
		goto ap
	}
	AH = m.G10
	if L == AH {
		goto ap
	}
	AI = m.G5
	if L != AI {
		goto du
	}
ap:
	AJ = m.G9
	mh = base.B2i32(L == AJ)
dv:
	mi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mi {
		goto aq
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mj
	if mj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	if mh == 0 {
		goto ar
	}
	mk = 0
	eV = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[402])))
	AL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[437])))
	AM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[448])))
	AN = m.Env.PyDict_SetItem(m, AK, AL, AM)
	a = m.M
	if mk <= AN {
		goto dw
	}
	G = mk
	H = 83
	goto j
du:
	mf = 0
	mg = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if mf <= mg {
		mh = mg
		goto dv
	}
	o = L
	p = mf
	q = me
	goto d
ar:
	AS = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[449])))
	mn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mn {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = mn + 1
dx:
	AT = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	mo = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < mo {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = mo + 1
dy:
	AU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[451])))
	mp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mp {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = mp + 1
dz:
	AV = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	mq = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mq {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = mq + 1
dA:
	mr = 0
	c5 = 86
	ms = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[402])))
	AX = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[453])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, ap)
	a = m.M
	if mr <= AY {
		goto dB
	}
	f = ap
	g = O
	h = mr
	i = c5
	j = 1
	goto b
dw:
	ml = 0
	mm = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[402])))
	AP = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[447])))
	AQ = m.G9
	AR = m.Env.PyDict_SetItem(m, AO, AP, AQ)
	a = m.M
	if ml <= AR {
		goto ar
	}
	G = ml
	H = 84
	goto j
dB:
	mt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mt {
		goto as
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mu
	if mu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	mv = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[402])))
	A0 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[454])))
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A2 = m.Env.PyDict_SetItem(m, AZ, A0, A1)
	a = m.M
	if A2 < 0 {
		l = O
		n = c5
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mw = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < mw {
		goto at
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = mx
	if mx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
at:
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = my
	mz = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[402])))
	A4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[455])))
	A5 = m.Env.PyDict_SetItem(m, A3, A4, O)
	a = m.M
	if A5 < my {
		l = O
		n = c5
		goto c
	}
	mA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mA {
		goto au
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mB
	if mB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	mC = 0
	mD = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[402])))
	A7 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[456])))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A9 = m.Env.PyDict_SetItem(m, A6, A7, A8)
	a = m.M
	if A9 < mC {
		l = mC
		n = c5
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mE = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < mE {
		goto av
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mF
	if mF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
av:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e0
	mG = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[402])))
	Bb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[457])))
	Bc = m.G28
	Bd = m.Env.PyDict_SetItem(m, Ba, Bb, Bc)
	a = m.M
	if !(e0 <= Bd) {
		G = e0
		H = 90
		goto j
	}
	mH = 0
	mI = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[402])))
	Bf = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[458])))
	Bg = m.G35
	Bh = m.Env.PyDict_SetItem(m, Be, Bf, Bg)
	a = m.M
	if !(mH <= Bh) {
		G = mH
		H = 91
		goto j
	}
	e1 = 0
	mJ = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[459])))
	Bj = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[460])))
	bk = Fn11009(m, Bi, Bj, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	if bk == e1 {
		w6 = e1
		goto ad
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	Bl = m.G11
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[461])))
	mM = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[462])))
	if Bk != Bl {
		goto dC
	}
	Bm = m.Env.PyDict_SetItem(m, bk, mM, mL)
	a = m.M
	mN = Bm
dD:
	mO = 0
	if mO <= mN {
		goto dE
	}
	G = mO
	H = 96
	goto j
dC:
	Bn = m.Env.PyObject_SetItem(m, bk, mM, mL)
	a = m.M
	mN = Bn
	goto dD
dE:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bo = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	Bp = m.G11
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[463])))
	mR = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[464])))
	if Bo != Bp {
		goto dF
	}
	Bq = m.Env.PyDict_SetItem(m, e2, mR, mQ)
	a = m.M
	mS = Bq
dG:
	mT = 0
	if mT <= mS {
		goto dH
	}
	G = mT
	H = 97
	goto j
dF:
	Br = m.Env.PyObject_SetItem(m, e2, mR, mQ)
	a = m.M
	mS = Br
	goto dG
dH:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bs = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	Bt = m.G11
	Bu = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[465])))
	if Bs != Bt {
		goto dI
	}
	Bv = m.G5
	Bw = m.Env.PyDict_SetItem(m, e3, mU, Bv)
	a = m.M
	mV = Bw
dJ:
	c6 = 0
	if c6 <= mV {
		goto dK
	}
	o = 0
	p = c6
	q = 98
	goto d
dI:
	Bx = m.G5
	By = m.Env.PyObject_SetItem(m, e3, mU, Bx)
	a = m.M
	mV = By
	goto dJ
dK:
	mW = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[459])))
	BA = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[405])))
	BB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = Fn11010(m, Bz, BA, BB)
	a = m.M
	if K == 0 {
		o = 0
		p = c6
		q = 95
		goto d
	}
	BC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	c7 = 94
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[428])))
	aG = Fn11005(m, BE)
	a = m.M
	if aG == 0 {
		cB = K
		cC = c6
		cD = c7
		goto u
	}
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[427])))
	bl = Fn11005(m, BG)
	a = m.M
	if bl == 0 {
		f = 0
		g = K
		h = aG
		i = c7
		j = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	BH = Fn11007(m, aG, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BH
	mX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mX {
		goto aw
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mY
	if mY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aw:
	mZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < mZ {
		goto ax
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = m0
	if m0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if m1 == 0 {
		cB = K
		cC = 0
		cD = c7
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m2 = Fn11007(m, m1, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m2
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < m3 {
		e5 = m2
		goto dL
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = m4
	if m4 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dM:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e5 = BI
dL:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m5
	if e5 == m5 {
		l = K
		n = c7
		goto c
	}
	m6 = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[402])))
	BK = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[459])))
	BL = m.Env.PyDict_SetItem(m, BJ, BK, e5)
	a = m.M
	if BL < 0 {
		w6 = K
		goto ad
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < m7 {
		goto ay
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = m8
	if m8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < m9 {
		goto az
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = na
	if na != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nb = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nb {
		goto aA
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = nc
	if nc != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	e8 = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[402])))
	BN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[466])))
	BO = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[417])))
	BP = m.Env.PyDict_SetItem(m, BM, BN, BO)
	a = m.M
	if !(c8 <= BP) {
		o = 0
		p = c8
		q = 101
		goto d
	}
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[416])))
	e9 = m.Env.PyNumber_Invert(m, BR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	nd = 103
	if e9 == 0 {
		w4 = c8
		w5 = nd
		goto ae
	}
	ne = 0
	nf = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[402])))
	BT = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[467])))
	BU = m.Env.PyDict_SetItem(m, BS, BT, e9)
	a = m.M
	if BU < ne {
		l = ne
		n = nd
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ng = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ng {
		goto aB
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = nh
	if nh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aB:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	fc = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[402])))
	BW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[468])))
	BX = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[409])))
	BY = m.Env.PyDict_SetItem(m, BV, BW, BX)
	a = m.M
	if !(fb <= BY) {
		o = 0
		p = fb
		q = 105
		goto d
	}
	ni = 0
	fd = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[402])))
	B0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[469])))
	B1 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[410])))
	B2 = m.Env.PyDict_SetItem(m, BZ, B0, B1)
	a = m.M
	if !(ni <= B2) {
		o = 0
		p = ni
		q = 106
		goto d
	}
	nj = 0
	fe = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[402])))
	B4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[470])))
	B5 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[411])))
	B6 = m.Env.PyDict_SetItem(m, B3, B4, B5)
	a = m.M
	if !(nj <= B6) {
		o = 0
		p = nj
		q = 107
		goto d
	}
	nk = 0
	ff = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[402])))
	B8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[471])))
	B9 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[412])))
	Ca = m.Env.PyDict_SetItem(m, B7, B8, B9)
	a = m.M
	if !(nk <= Ca) {
		o = 0
		p = nk
		q = 108
		goto d
	}
	nl = 0
	fg = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[402])))
	Cc = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[472])))
	Cd = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[413])))
	Ce = m.Env.PyDict_SetItem(m, Cb, Cc, Cd)
	a = m.M
	if !(nl <= Ce) {
		o = 0
		p = nl
		q = 109
		goto d
	}
	nm = 0
	fh = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[402])))
	Cg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[473])))
	Ch = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[414])))
	Ci = m.Env.PyDict_SetItem(m, Cf, Cg, Ch)
	a = m.M
	if !(nm <= Ci) {
		o = 0
		p = nm
		q = 110
		goto d
	}
	fi = 0
	fj = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[402])))
	Ck = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[474])))
	Cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[415])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if !(fi <= Cm) {
		o = 0
		p = fi
		q = 111
		goto d
	}
	fk = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[475])))
	Co = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[460])))
	Cp = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[476])))
	bm = Fn11009(m, Cn, Co, Cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	if bm == 0 {
		o = 0
		p = fi
		q = 114
		goto d
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Cr = m.G11
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[477])))
	np = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[478])))
	if Cq != Cr {
		goto dN
	}
	Cs = m.Env.PyDict_SetItem(m, bm, np, no)
	a = m.M
	nq = Cs
dO:
	nr = 0
	if nr <= nq {
		goto dP
	}
	o = 0
	p = nr
	q = 176
	goto d
dN:
	Ct = m.Env.PyObject_SetItem(m, bm, np, no)
	a = m.M
	nq = Ct
	goto dO
dP:
	fl = 178
	bn = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[479])))
	Cv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[460])))
	Cw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[402])))
	Cx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[480])))
	D = Fn11011(m, bn+847040, 0, Cu, Cv, Cw, Cx)
	a = m.M
	if D == 0 {
		ns = 0
		o = ns
		p = ns
		q = fl
		goto d
	}
	Cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[481])))
	nt = 0
	nu = m.Env.PyObject_CallObject(m, CA, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = nu
	if nu == nt {
		l = D
		n = fl
		goto c
	}
	CB = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[459])))
	bo = Fn11005(m, CC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	if bo == 0 {
		jc = D
		jd = 180
		je = 1
		goto G
	}
	CD = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[465])))
	CE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(CE)+72))
	if nw == 0 {
		goto dQ
	}
	CF = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, bo, nv)
	a = m.M
	fm = CF
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	k = 1
	if fm != 0 {
		goto dS
	}
	nx = 0
	f = nx
	g = D
	h = nx
	i = 180
	j = k
	goto b
dQ:
	CG = m.Env.PyObject_GetAttr(m, bo, nv)
	a = m.M
	fm = CG
	goto dR
dS:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ny = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < ny {
		goto aC
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nz
	if nz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
aC:
	CH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	CI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(CH)+8)) = CI
	CJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = CJ + 6168
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	fo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CK = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	CL = m.G11
	CM = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[482])))
	if CK != CL {
		goto dT
	}
	CN = m.Env.PyDict_SetItem(m, fo, nB, D)
	a = m.M
	nC = CN
dU:
	if nC < 0 {
		c = D
		d = fl
		e = k
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nD {
		goto aD
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nE
	if nE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	fp = 267
	fq = 0
	bp = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[483])))
	CQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[460])))
	CR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[402])))
	CS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[484])))
	aq = Fn11011(m, bp+847056, 2, CP, CQ, CR, CS)
	a = m.M
	if aq == fq {
		u = fq
		v = fp
		w = k
		goto e
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	nF = Fn11013(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nF
	if nF != 0 {
		goto dV
	}
	f = 0
	g = aq
	h = fq
	i = fp
	j = k
	goto b
dT:
	CO = m.Env.PyObject_SetItem(m, fo, nB, D)
	a = m.M
	nC = CO
	goto dU
dV:
	nG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nG {
		goto aE
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nH
	if nH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CU = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	CV = m.G11
	CW = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[485])))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if CU != CV {
		goto dW
	}
	CX = m.Env.PyDict_SetItem(m, fr, nI, nJ)
	a = m.M
	nK = CX
dX:
	nL = 0
	if nK < nL {
		c = nL
		d = fp
		e = k
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nM {
		goto aF
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = nN
	if nN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aF:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	bq = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[486])))
	C0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[460])))
	C1 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[402])))
	C2 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[487])))
	ft = Fn11011(m, bq+847072, c9, CZ, C0, C1, C2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ft
	nO = 276
	if ft == c9 {
		c = c9
		d = nO
		e = k
		goto a
	}
	C3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C4 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	C5 = m.G11
	C6 = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[488])))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C4 != C5 {
		goto dY
	}
	C7 = m.Env.PyDict_SetItem(m, fu, nP, nQ)
	a = m.M
	nR = C7
dZ:
	nS = 0
	if nR < nS {
		c = nS
		d = nO
		e = k
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nT = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < nT {
		goto aG
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = nU
	if nU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
aG:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	br = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[489])))
	Da = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[460])))
	Db = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[402])))
	Dc = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[490])))
	fw = Fn11011(m, br+847088, da, C9, Da, Db, Dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fw
	nV = 284
	if fw == da {
		c = da
		d = nV
		e = k
		goto a
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	De = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	Df = m.G11
	Dg = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[491])))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if De != Df {
		goto d0
	}
	Dh = m.Env.PyDict_SetItem(m, fx, nW, nX)
	a = m.M
	nY = Dh
d1:
	nZ = 0
	if nY < nZ {
		c = nZ
		d = nV
		e = k
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n0 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < n0 {
		goto aH
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = n1
	if n1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
aH:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = db
	bs = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[492])))
	Dk = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[460])))
	Dl = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[402])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[493])))
	fz = Fn11011(m, bs+847104, db, Dj, Dk, Dl, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	n2 = 291
	if fz == db {
		c = db
		d = n2
		e = k
		goto a
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Do = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	Dp = m.G11
	Dq = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[494])))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Do != Dp {
		goto d2
	}
	Dr = m.Env.PyDict_SetItem(m, fA, n3, n4)
	a = m.M
	n5 = Dr
d3:
	n6 = 0
	if n5 < n6 {
		c = n6
		d = n2
		e = k
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n7 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < n7 {
		goto aI
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = n8
	if n8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
aI:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dc
	bt = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[495])))
	Du = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[460])))
	Dv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[402])))
	Dw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[496])))
	fC = Fn11011(m, bt+847120, dc, Dt, Du, Dv, Dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	n9 = 299
	if fC == dc {
		c = dc
		d = n9
		e = k
		goto a
	}
	Dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dy = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	Dz = m.G11
	DA = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[497])))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Dy != Dz {
		goto d4
	}
	DB = m.Env.PyDict_SetItem(m, fD, oa, ob)
	a = m.M
	oc = DB
d5:
	od = 0
	if oc < od {
		c = od
		d = n9
		e = k
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oe = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < oe {
		goto aJ
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = of
	if of != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
aJ:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dd
	bu = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[498])))
	DE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[460])))
	DF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[402])))
	DG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[499])))
	fF = Fn11011(m, bu+847136, dd, DD, DE, DF, DG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	og = 304
	if fF == dd {
		c = dd
		d = og
		e = k
		goto a
	}
	DH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DI = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	DJ = m.G11
	DK = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[500])))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if DI != DJ {
		goto d6
	}
	DL = m.Env.PyDict_SetItem(m, fG, oh, oi)
	a = m.M
	oj = DL
d7:
	ok = 0
	if oj < ok {
		c = ok
		d = og
		e = k
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ol = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ol {
		goto aK
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = om
	if om != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aK:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	bv = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[501])))
	DO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[460])))
	DP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[402])))
	DQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[502])))
	fI = Fn11011(m, bv+847152, de, DN, DO, DP, DQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	on = 309
	if fI == de {
		c = de
		d = on
		e = k
		goto a
	}
	DR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DS = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	DT = m.G11
	DU = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[503])))
	op = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if DS != DT {
		goto d8
	}
	DV = m.Env.PyDict_SetItem(m, fJ, oo, op)
	a = m.M
	oq = DV
d9:
	or = 0
	if oq < or {
		c = or
		d = on
		e = k
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	os = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < os {
		goto aL
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ot
	if ot != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
aL:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = df
	bw = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[504])))
	DY = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[460])))
	DZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[402])))
	D0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[505])))
	fL = Fn11011(m, bw+847168, df, DX, DY, DZ, D0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	ou = 314
	if fL == df {
		c = df
		d = ou
		e = k
		goto a
	}
	D1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D2 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	D3 = m.G11
	D4 = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[506])))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D2 != D3 {
		goto ea
	}
	D5 = m.Env.PyDict_SetItem(m, fM, ov, ow)
	a = m.M
	ox = D5
eb:
	oy = 0
	if ox < oy {
		c = oy
		d = ou
		e = k
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < oz {
		goto aM
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = oA
	if oA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
aM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	bx = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[507])))
	D8 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[460])))
	D9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[402])))
	Ea = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[508])))
	fO = Fn11011(m, bx+847184, dg, D7, D8, D9, Ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fO
	oB = 319
	if fO == dg {
		c = dg
		d = oB
		e = k
		goto a
	}
	Eb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ec = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	Ed = m.G11
	Ee = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[509])))
	oD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Ec != Ed {
		goto ec
	}
	Ef = m.Env.PyDict_SetItem(m, fP, oC, oD)
	a = m.M
	oE = Ef
ed:
	oF = 0
	if oE < oF {
		c = oF
		d = oB
		e = k
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < oG {
		goto aN
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = oH
	if oH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
aN:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	by = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[510])))
	Ei = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[460])))
	Ej = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[402])))
	Ek = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[511])))
	fR = Fn11011(m, by+847200, dh, Eh, Ei, Ej, Ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fR
	oI = 322
	if fR == dh {
		c = dh
		d = oI
		e = k
		goto a
	}
	El = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Em = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	En = m.G11
	Eo = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[512])))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Em != En {
		goto ee
	}
	Ep = m.Env.PyDict_SetItem(m, fS, oJ, oK)
	a = m.M
	oL = Ep
ef:
	oM = 0
	if oL < oM {
		c = oM
		d = oI
		e = k
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oN = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < oN {
		goto aO
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = oO
	if oO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
aO:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	bz = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[513])))
	Es = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[460])))
	Et = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[402])))
	Eu = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[514])))
	fU = Fn11011(m, bz+847216, di, Er, Es, Et, Eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fU
	oP = 325
	if fU == di {
		c = di
		d = oP
		e = k
		goto a
	}
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ew = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ex = m.G11
	Ey = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[515])))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Ew != Ex {
		goto eg
	}
	Ez = m.Env.PyDict_SetItem(m, fV, oQ, oR)
	a = m.M
	oS = Ez
eh:
	oT = 0
	if oS < oT {
		c = oT
		d = oP
		e = k
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oU = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < oU {
		goto aP
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = oV
	if oV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
aP:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	bA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[516])))
	EC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[460])))
	ED = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[402])))
	EE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[517])))
	fX = Fn11011(m, bA+847232, dj, EB, EC, ED, EE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fX
	oW = 328
	if fX == dj {
		c = dj
		d = oW
		e = k
		goto a
	}
	EF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fX)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EG = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	EH = m.G11
	EI = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[518])))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if EG != EH {
		goto ei
	}
	EJ = m.Env.PyDict_SetItem(m, fY, oX, oY)
	a = m.M
	oZ = EJ
ej:
	o0 = 0
	if oZ < o0 {
		c = o0
		d = oW
		e = k
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < o1 {
		goto aQ
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o2
	if o2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aQ:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dk
	bB = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[519])))
	EM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[460])))
	EN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[402])))
	EO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[520])))
	f0 = Fn11011(m, bB+847248, dk, EL, EM, EN, EO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f0
	o3 = 331
	if f0 == dk {
		c = dk
		d = o3
		e = k
		goto a
	}
	EP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EQ = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	ER = m.G11
	ES = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[521])))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if EQ != ER {
		goto ek
	}
	ET = m.Env.PyDict_SetItem(m, f1, o4, o5)
	a = m.M
	o6 = ET
el:
	dl = 0
	if o6 < dl {
		f = dl
		g = dl
		h = dl
		i = o3
		j = k
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < o7 {
		goto aR
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = o8
	if o8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
aR:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	bC = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[522])))
	EW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[460])))
	EX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[402])))
	EY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[523])))
	f4 = Fn11011(m, bC+847264, f3, EV, EW, EX, EY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	o9 = 1
	pa = 335
	if f4 == f3 {
		S = pa
		T = o9
		goto p
	}
	EZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f4)
	a = m.M
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pb
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[524])))
	pc = Fn11007(m, E2, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pc
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pd = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pd {
		dm = pc
		goto em
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = pe
	if pe != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
en:
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dm = E3
em:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	if dm == f6 {
		r = pb
		s = f6
		x = pa
		y = o9
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E4 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	E5 = m.G11
	E6 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[525])))
	if E4 != E5 {
		goto eo
	}
	E7 = m.Env.PyDict_SetItem(m, f7, pf, dm)
	a = m.M
	pg = E7
ep:
	ph = 0
	dn = 1
	if ph <= pg {
		goto eq
	}
	u = ph
	v = 335
	w = dn
	goto e
dW:
	CY = m.Env.PyObject_SetItem(m, fr, nI, nJ)
	a = m.M
	nK = CY
	goto dX
dY:
	C8 = m.Env.PyObject_SetItem(m, fu, nP, nQ)
	a = m.M
	nR = C8
	goto dZ
d0:
	Di = m.Env.PyObject_SetItem(m, fx, nW, nX)
	a = m.M
	nY = Di
	goto d1
d2:
	Ds = m.Env.PyObject_SetItem(m, fA, n3, n4)
	a = m.M
	n5 = Ds
	goto d3
d4:
	DC = m.Env.PyObject_SetItem(m, fD, oa, ob)
	a = m.M
	oc = DC
	goto d5
d6:
	DM = m.Env.PyObject_SetItem(m, fG, oh, oi)
	a = m.M
	oj = DM
	goto d7
d8:
	DW = m.Env.PyObject_SetItem(m, fJ, oo, op)
	a = m.M
	oq = DW
	goto d9
ea:
	D6 = m.Env.PyObject_SetItem(m, fM, ov, ow)
	a = m.M
	ox = D6
	goto eb
ec:
	Eg = m.Env.PyObject_SetItem(m, fP, oC, oD)
	a = m.M
	oE = Eg
	goto ed
ee:
	Eq = m.Env.PyObject_SetItem(m, fS, oJ, oK)
	a = m.M
	oL = Eq
	goto ef
eg:
	EA = m.Env.PyObject_SetItem(m, fV, oQ, oR)
	a = m.M
	oS = EA
	goto eh
ei:
	EK = m.Env.PyObject_SetItem(m, fY, oX, oY)
	a = m.M
	oZ = EK
	goto ej
ek:
	EU = m.Env.PyObject_SetItem(m, f1, o4, o5)
	a = m.M
	o6 = EU
	goto el
eo:
	E8 = m.Env.PyObject_SetItem(m, f7, pf, dm)
	a = m.M
	pg = E8
	goto ep
eq:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pi = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < pi {
		goto aS
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = pj
	if pj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aS:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	f9 = 339
	bE = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[526])))
	Fa = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[460])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[402])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[527])))
	aH = Fn11011(m, bE+847280, bD, E9, Fa, Fb, Fc)
	a = m.M
	if aH == bD {
		c = bD
		d = f9
		e = dn
		goto a
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Fe
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[524])))
	Fh = Fn11007(m, Fg, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fh
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, Fi)
	a = m.M
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pl {
		goto aT
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pm
	if pm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ga == 0 {
		c = pk
		d = f9
		e = dn
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fj = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fk = m.G11
	Fl = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[528])))
	if Fj != Fk {
		goto er
	}
	Fm = m.Env.PyDict_SetItem(m, gb, pn, ga)
	a = m.M
	po = Fm
es:
	do = 0
	if po < do {
		f = do
		g = do
		h = do
		i = f9
		j = dn
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pp = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pp {
		goto aU
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pq
	if pq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aU:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gd
	bF = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[529])))
	Fp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[460])))
	Fq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[402])))
	Fr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[530])))
	ge = Fn11011(m, bF+847296, gd, Fo, Fp, Fq, Fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	pr = 1
	ps = 345
	if ge == gd {
		S = ps
		T = pr
		goto p
	}
	Fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pt
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ft
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[524])))
	pu = Fn11007(m, Fv, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	gf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pv = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < pv {
		dp = pu
		goto et
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = pw
	if pw != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eu:
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dp = Fw
et:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	if dp == gg {
		r = pt
		s = gg
		x = ps
		y = pr
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fx = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fy = m.G11
	Fz = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[531])))
	if Fx != Fy {
		goto ev
	}
	FA = m.Env.PyDict_SetItem(m, gh, px, dp)
	a = m.M
	py = FA
ew:
	pz = 0
	dq = 1
	if pz <= py {
		goto ex
	}
	u = pz
	v = 345
	w = dq
	goto e
er:
	Fn = m.Env.PyObject_SetItem(m, gb, pn, ga)
	a = m.M
	po = Fn
	goto es
ev:
	FB = m.Env.PyObject_SetItem(m, gh, px, dp)
	a = m.M
	py = FB
	goto ew
ex:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pA = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < pA {
		goto aV
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = pB
	if pB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aV:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	gj = 350
	bH = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[532])))
	FD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[460])))
	FE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[402])))
	FF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[533])))
	aI = Fn11011(m, bH+847312, bG, FC, FD, FE, FF)
	a = m.M
	if aI == bG {
		c = bG
		d = gj
		e = dq
		goto a
	}
	FG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	FH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FH
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[524])))
	FK = Fn11007(m, FJ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FK
	FL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, FL)
	a = m.M
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pD {
		goto aW
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pE
	if pE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gk == 0 {
		c = pC
		d = gj
		e = dq
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FM = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	FN = m.G11
	FO = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[534])))
	if FM != FN {
		goto ey
	}
	FP = m.Env.PyDict_SetItem(m, gl, pF, gk)
	a = m.M
	pG = FP
ez:
	dr = 0
	if pG < dr {
		f = dr
		g = dr
		h = dr
		i = gj
		j = dq
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pH = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pH {
		goto aX
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pI
	if pI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
aX:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gn
	bI = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[535])))
	FS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[460])))
	FT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[402])))
	FU = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[536])))
	gp = Fn11011(m, bI+847328, gn, FR, FS, FT, FU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gp
	pJ = 1
	pK = 354
	if gp == gn {
		S = pK
		T = pJ
		goto p
	}
	FV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
	a = m.M
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	FW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = FW
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[524])))
	pM = Fn11007(m, FY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pM
	gq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pN = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pN {
		ds = pM
		goto eA
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = pO
	if pO != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
eB:
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ds = FZ
eA:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	if ds == gr {
		r = pL
		s = gr
		x = pK
		y = pJ
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F0 = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	F1 = m.G11
	F2 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[537])))
	if F0 != F1 {
		goto eC
	}
	F3 = m.Env.PyDict_SetItem(m, gs, pP, ds)
	a = m.M
	pQ = F3
eD:
	pR = 0
	dt = 1
	if pR <= pQ {
		goto eE
	}
	u = pR
	v = 354
	w = dt
	goto e
ey:
	FQ = m.Env.PyObject_SetItem(m, gl, pF, gk)
	a = m.M
	pG = FQ
	goto ez
eC:
	F4 = m.Env.PyObject_SetItem(m, gs, pP, ds)
	a = m.M
	pQ = F4
	goto eD
eE:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pS = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pS {
		goto aY
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pT
	if pT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
aY:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	gu = 358
	bK = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[538])))
	F6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[460])))
	F7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[402])))
	F8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[539])))
	aJ = Fn11011(m, bK+847344, bJ, F5, F6, F7, F8)
	a = m.M
	if aJ == bJ {
		c = bJ
		d = gu
		e = dt
		goto a
	}
	F9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ga
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[524])))
	Gd = Fn11007(m, Gc, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gd
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, Ge)
	a = m.M
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pV {
		goto aZ
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pW
	if pW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gv == 0 {
		c = pU
		d = gu
		e = dt
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gf = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	Gg = m.G11
	Gh = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[540])))
	if Gf != Gg {
		goto eF
	}
	Gi = m.Env.PyDict_SetItem(m, gw, pX, gv)
	a = m.M
	pY = Gi
eG:
	du = 0
	if pY < du {
		f = du
		g = du
		h = du
		i = gu
		j = dt
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pZ = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < pZ {
		goto a0
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = p0
	if p0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
a0:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gy
	bL = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[541])))
	Gl = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[460])))
	Gm = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[402])))
	Gn = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[542])))
	gz = Fn11011(m, bL+847360, gy, Gk, Gl, Gm, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gz
	p1 = 1
	p2 = 362
	if gz == gy {
		S = p2
		T = p1
		goto p
	}
	Go = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gz)
	a = m.M
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p3
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gp
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[524])))
	p4 = Fn11007(m, Gr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p4
	gA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p5 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < p5 {
		dv = p4
		goto eH
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = p6
	if p6 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
eI:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dv = Gs
eH:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gB
	if dv == gB {
		r = p3
		s = gB
		x = p2
		y = p1
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gt = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	Gu = m.G11
	Gv = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[543])))
	if Gt != Gu {
		goto eJ
	}
	Gw = m.Env.PyDict_SetItem(m, gC, p7, dv)
	a = m.M
	p8 = Gw
eK:
	p9 = 0
	dw = 1
	if p9 <= p8 {
		goto eL
	}
	u = p9
	v = 362
	w = dw
	goto e
eF:
	Gj = m.Env.PyObject_SetItem(m, gw, pX, gv)
	a = m.M
	pY = Gj
	goto eG
eJ:
	Gx = m.Env.PyObject_SetItem(m, gC, p7, dv)
	a = m.M
	p8 = Gx
	goto eK
eL:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qa = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < qa {
		goto a1
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = qb
	if qb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
a1:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	gE = 366
	bN = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[544])))
	Gz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[460])))
	GA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[402])))
	GB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[545])))
	aK = Fn11011(m, bN+847376, bM, Gy, Gz, GA, GB)
	a = m.M
	if aK == bM {
		c = bM
		d = gE
		e = dw
		goto a
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	GD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GD
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[524])))
	GG = Fn11007(m, GF, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GG
	GH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, GH)
	a = m.M
	qc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qc
	qd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qd {
		goto a2
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qe
	if qe != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gF == 0 {
		c = qc
		d = gE
		e = dw
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GI = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	GJ = m.G11
	GK = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[546])))
	if GI != GJ {
		goto eM
	}
	GL = m.Env.PyDict_SetItem(m, gG, qf, gF)
	a = m.M
	qg = GL
eN:
	dx = 0
	if qg < dx {
		f = dx
		g = dx
		h = dx
		i = gE
		j = dw
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qh {
		goto a3
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = qi
	if qi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
a3:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gI
	bO = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[547])))
	GO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[460])))
	GP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[402])))
	GQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[548])))
	gJ = Fn11011(m, bO+847392, gI, GN, GO, GP, GQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gJ
	qj = 1
	qk = 370
	if gJ == gI {
		S = qk
		T = qj
		goto p
	}
	GR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	ql = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ql
	GS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GS
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[524])))
	qm = Fn11007(m, GU, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qm
	gK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qn = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < qn {
		dy = qm
		goto eO
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = qo
	if qo != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
eP:
	GV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dy = GV
eO:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gL
	if dy == gL {
		r = ql
		s = gL
		x = qk
		y = qj
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GW = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	GX = m.G11
	GY = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[426])))
	if GW != GX {
		goto eQ
	}
	GZ = m.Env.PyDict_SetItem(m, gM, qp, dy)
	a = m.M
	qq = GZ
eR:
	qr = 0
	dz = 1
	if qr <= qq {
		goto eS
	}
	u = qr
	v = 370
	w = dz
	goto e
eM:
	GM = m.Env.PyObject_SetItem(m, gG, qf, gF)
	a = m.M
	qg = GM
	goto eN
eQ:
	G4 = m.Env.PyObject_SetItem(m, gM, qp, dy)
	a = m.M
	qq = G4
	goto eR
eS:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qs = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qs {
		goto a4
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qt
	if qt != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
a4:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	gO = 389
	bQ = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[549])))
	Hb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[460])))
	Hc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[402])))
	Hd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[550])))
	aL = Fn11011(m, bQ+847408, bP, Ha, Hb, Hc, Hd)
	a = m.M
	if aL == bP {
		c = bP
		d = gO
		e = dz
		goto a
	}
	He = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hf
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[524])))
	Hi = Fn11007(m, Hh, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hi
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, Hj)
	a = m.M
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qv {
		goto a5
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qw
	if qw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gP == 0 {
		c = qu
		d = gO
		e = dz
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hk = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	Hl = m.G11
	Hm = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[551])))
	if Hk != Hl {
		goto eT
	}
	Hn = m.Env.PyDict_SetItem(m, gQ, qx, gP)
	a = m.M
	qy = Hn
eU:
	dA = 0
	if qy < dA {
		f = dA
		g = dA
		h = dA
		i = gO
		j = dz
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qz {
		goto a6
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qA
	if qA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
a6:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	bR = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[552])))
	Hq = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[460])))
	Hr = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[402])))
	Hs = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[553])))
	gT = Fn11011(m, bR+847424, gS, Hp, Hq, Hr, Hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gT
	qB = 1
	qC = 394
	if gT == gS {
		S = qC
		T = qB
		goto p
	}
	Ht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gT)
	a = m.M
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qD
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hu
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[524])))
	qE = Fn11007(m, Hw, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qE
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qF = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qF {
		dB = qE
		goto eV
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = qG
	if qG != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
eW:
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dB = Hx
eV:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gV
	if dB == gV {
		r = qD
		s = gV
		x = qC
		y = qB
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hy = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	Hz = m.G11
	HA = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[554])))
	if Hy != Hz {
		goto eX
	}
	HB = m.Env.PyDict_SetItem(m, gW, qH, dB)
	a = m.M
	qI = HB
eY:
	qJ = 0
	dC = 1
	if qJ <= qI {
		goto eZ
	}
	u = qJ
	v = 394
	w = dC
	goto e
eT:
	Ho = m.Env.PyObject_SetItem(m, gQ, qx, gP)
	a = m.M
	qy = Ho
	goto eU
eX:
	HC = m.Env.PyObject_SetItem(m, gW, qH, dB)
	a = m.M
	qI = HC
	goto eY
eZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qK = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < qK {
		goto a7
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = qL
	if qL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
a7:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	gY = 398
	bT = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[555])))
	HE = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[460])))
	HF = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[402])))
	HG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[556])))
	aM = Fn11011(m, bT+847440, bS, HD, HE, HF, HG)
	a = m.M
	if aM == bS {
		c = bS
		d = gY
		e = dC
		goto a
	}
	HH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	HI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HI
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[524])))
	HL = Fn11007(m, HK, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, HM)
	a = m.M
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qN {
		goto a8
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qO
	if qO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a8:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gZ == 0 {
		c = qM
		d = gY
		e = dC
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HN = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	HO = m.G11
	HP = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[557])))
	if HN != HO {
		goto e0
	}
	HQ = m.Env.PyDict_SetItem(m, g0, qP, gZ)
	a = m.M
	qQ = HQ
e1:
	dD = 0
	if qQ < dD {
		f = dD
		g = dD
		h = dD
		i = gY
		j = dC
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qR = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < qR {
		goto a9
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = qS
	if qS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
a9:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g2
	bU = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[558])))
	HT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[460])))
	HU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[402])))
	HV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[559])))
	g3 = Fn11011(m, bU+847456, g2, HS, HT, HU, HV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g3
	qT = 1
	qU = 402
	if g3 == g2 {
		S = qU
		T = qT
		goto p
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	HX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HX
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[524])))
	qW = Fn11007(m, HZ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qW
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qX = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < qX {
		dE = qW
		goto e2
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = qY
	if qY != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
e3:
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dE = H0
e2:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	if dE == g5 {
		r = qV
		s = g5
		x = qU
		y = qT
		goto f
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H1 = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	H2 = m.G11
	H3 = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[560])))
	if H1 != H2 {
		goto e4
	}
	H4 = m.Env.PyDict_SetItem(m, g6, qZ, dE)
	a = m.M
	q0 = H4
e5:
	q1 = 0
	dF = 1
	if q1 <= q0 {
		goto e6
	}
	u = q1
	v = 402
	w = dF
	goto e
e0:
	HR = m.Env.PyObject_SetItem(m, g0, qP, gZ)
	a = m.M
	qQ = HR
	goto e1
e4:
	H5 = m.Env.PyObject_SetItem(m, g6, qZ, dE)
	a = m.M
	q0 = H5
	goto e5
e6:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q2 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < q2 {
		goto ba
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = q3
	if q3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ba:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	g8 = 406
	bW = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[561])))
	H7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[460])))
	H8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[402])))
	H9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[562])))
	aN = Fn11011(m, bW+847472, bV, H6, H7, H8, H9)
	a = m.M
	if aN == bV {
		c = bV
		d = g8
		e = dF
		goto a
	}
	Ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ib
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[524])))
	Ie = Fn11007(m, Id, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, If)
	a = m.M
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < q5 {
		goto bb
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = q6
	if q6 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g9 == 0 {
		c = q4
		d = g8
		e = dF
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ig = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	Ih = m.G11
	Ii = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[563])))
	if Ig != Ih {
		goto e7
	}
	Ij = m.Env.PyDict_SetItem(m, ha, q7, g9)
	a = m.M
	q8 = Ij
e8:
	dG = 0
	if q8 < dG {
		f = dG
		g = dG
		h = dG
		i = g8
		j = dF
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q9 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < q9 {
		goto bc
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = ra
	if ra != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
bc:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hc
	bX = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[564])))
	Im = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[460])))
	In = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[402])))
	Io = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[565])))
	hd = Fn11011(m, bX+847488, hc, Il, Im, In, Io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hd
	rb = 1
	rc = 417
	if hd == hc {
		S = rc
		T = rb
		goto p
	}
	Ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hd)
	a = m.M
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rd
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iq
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[524])))
	re = Fn11007(m, Is, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = re
	he = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rf = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < rf {
		dH = re
		goto e9
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = rg
	if rg != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
fa:
	It = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dH = It
e9:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hf
	if dH == hf {
		r = rd
		s = hf
		x = rc
		y = rb
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Iu = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	Iv = m.G11
	Iw = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[566])))
	if Iu != Iv {
		goto fb
	}
	Ix = m.Env.PyDict_SetItem(m, hg, rh, dH)
	a = m.M
	ri = Ix
fc:
	rj = 0
	t = 1
	if rj <= ri {
		goto fd
	}
	u = rj
	v = 417
	w = t
	goto e
e7:
	Ik = m.Env.PyObject_SetItem(m, ha, q7, g9)
	a = m.M
	q8 = Ik
	goto e8
fb:
	Iy = m.Env.PyObject_SetItem(m, hg, rh, dH)
	a = m.M
	ri = Iy
	goto fc
fd:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rk = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rk {
		goto bd
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = rl
	if rl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bd:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	rm = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[475])))
	IA = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[405])))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hj = Fn11010(m, Iz, IA, IB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hj
	if hj == hi {
		w0 = hi
		goto be
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	rn = 0
	ro = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[402])))
	IE = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[475])))
	IF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	IG = m.Env.PyDict_SetItem(m, ID, IE, IF)
	a = m.M
	if IG < rn {
		w0 = rn
		goto be
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rp = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < rp {
		goto bf
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = rq
	if rq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bf:
	rr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rr
	hl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rs = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < rs {
		goto bg
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = rt
	if rt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bg:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hm
	bY = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[567])))
	II = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[460])))
	IJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[402])))
	IK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[568])))
	hn = Fn11011(m, bY+847504, hm, IH, II, IJ, IK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ru = 424
	if hn == hm {
		c = rr
		d = ru
		e = t
		goto a
	}
	IL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	rv = 0
	rw = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[402])))
	IN = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[567])))
	IO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IP = m.Env.PyDict_SetItem(m, IM, IN, IO)
	a = m.M
	if IP < rv {
		c = rv
		d = ru
		e = t
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rx = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < rx {
		goto bh
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = ry
	if ry != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bh:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dI
	bZ = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[569])))
	IR = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[460])))
	IS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[402])))
	IT = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[570])))
	hp = Fn11011(m, bZ+847520, dI, IQ, IR, IS, IT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	rz = 470
	if hp == dI {
		c = dI
		d = rz
		e = t
		goto a
	}
	IU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	rA = 0
	rB = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[402])))
	IW = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[569])))
	IX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IY = m.Env.PyDict_SetItem(m, IV, IW, IX)
	a = m.M
	if IY < rA {
		c = rA
		d = rz
		e = t
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rC = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rC {
		goto bi
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rD
	if rD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
bi:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	b0 = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[571])))
	I0 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[460])))
	I1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[402])))
	I2 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[572])))
	hr = Fn11011(m, b0+847536, dJ, IZ, I0, I1, I2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hr
	rE = 474
	if hr == dJ {
		c = dJ
		d = rE
		e = t
		goto a
	}
	I3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hr)
	a = m.M
	rF = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[402])))
	I5 = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[571])))
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I7 = m.Env.PyDict_SetItem(m, I4, I5, I6)
	a = m.M
	if I7 < 0 {
		Q = rE
		R = t
		goto m
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rG = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < rG {
		goto bj
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = rH
	if rH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
bj:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	b1 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[573])))
	I9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[460])))
	Ja = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[402])))
	Jb = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[574])))
	ht = Fn11011(m, b1+847552, dK, I8, I9, Ja, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ht
	rI = 509
	if ht == dK {
		c = dK
		d = rI
		e = t
		goto a
	}
	Jc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	rJ = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[402])))
	Je = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[573])))
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jg = m.Env.PyDict_SetItem(m, Jd, Je, Jf)
	a = m.M
	if Jg < 0 {
		Q = rI
		R = t
		goto m
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < rK {
		goto bk
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = rL
	if rL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bk:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	b2 = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[575])))
	Ji = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[460])))
	Jj = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[402])))
	Jk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[576])))
	hv = Fn11011(m, b2+847568, dL, Jh, Ji, Jj, Jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hv
	rM = 537
	if hv == dL {
		c = dL
		d = rM
		e = t
		goto a
	}
	Jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
	a = m.M
	rN = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[402])))
	Jn = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[575])))
	Jo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jp = m.Env.PyDict_SetItem(m, Jm, Jn, Jo)
	a = m.M
	if Jp < 0 {
		Q = rM
		R = t
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rO = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < rO {
		goto bl
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = rP
	if rP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
bl:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	b3 = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[577])))
	Jr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[460])))
	Js = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[402])))
	Jt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[578])))
	hx = Fn11011(m, b3+847584, dM, Jq, Jr, Js, Jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hx
	rQ = 575
	if hx == dM {
		c = dM
		d = rQ
		e = t
		goto a
	}
	Ju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hx)
	a = m.M
	rR = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[402])))
	Jw = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[577])))
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jy = m.Env.PyDict_SetItem(m, Jv, Jw, Jx)
	a = m.M
	if Jy < 0 {
		Q = rQ
		R = t
		goto m
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rS = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < rS {
		goto bm
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = rT
	if rT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bm:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	b4 = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[579])))
	JA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[460])))
	JB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[402])))
	JC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[580])))
	hz = Fn11011(m, b4+847600, dN, Jz, JA, JB, JC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hz
	rU = 585
	if hz == dN {
		c = dN
		d = rU
		e = t
		goto a
	}
	JD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	rV = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[402])))
	JF = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[579])))
	JG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JH = m.Env.PyDict_SetItem(m, JE, JF, JG)
	a = m.M
	if JH < 0 {
		Q = rU
		R = t
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rW = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < rW {
		goto bn
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = rX
	if rX != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bn:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	b5 = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[581])))
	JJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[460])))
	JK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[402])))
	JL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[582])))
	hB = Fn11011(m, b5+847616, dO, JI, JJ, JK, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	rY = 593
	if hB == dO {
		c = dO
		d = rY
		e = t
		goto a
	}
	JM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	rZ = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[402])))
	JO = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[581])))
	JP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JQ = m.Env.PyDict_SetItem(m, JN, JO, JP)
	a = m.M
	if JQ < 0 {
		Q = rY
		R = t
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r0 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < r0 {
		goto bo
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = r1
	if r1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bo:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	b6 = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[583])))
	JS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[460])))
	JT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[402])))
	JU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[584])))
	hD = Fn11011(m, b6+847632, dP, JR, JS, JT, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hD
	r2 = 621
	if hD == dP {
		c = dP
		d = r2
		e = t
		goto a
	}
	JV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hD)
	a = m.M
	r3 = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[402])))
	JX = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[583])))
	JY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JZ = m.Env.PyDict_SetItem(m, JW, JX, JY)
	a = m.M
	if JZ < 0 {
		Q = r2
		R = t
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r4 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < r4 {
		goto bp
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = r5
	if r5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bp:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	b7 = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[585])))
	J1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[460])))
	J2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[402])))
	J3 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[586])))
	hF = Fn11011(m, b7+847648, dQ, J0, J1, J2, J3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hF
	r6 = 626
	if hF == dQ {
		c = dQ
		d = r6
		e = t
		goto a
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
	a = m.M
	r7 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[402])))
	J6 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[585])))
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J8 = m.Env.PyDict_SetItem(m, J5, J6, J7)
	a = m.M
	if J8 < 0 {
		Q = r6
		R = t
		goto m
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r8 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < r8 {
		goto bq
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = r9
	if r9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	b8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11014(m, b8, b+60, b+44, b+40)
	a = m.M
	sa = 634
	J9 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[587])))
	hH = Fn11003(m, Ka, dR, dR)
	a = m.M
	if hH == dR {
		I = sa
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH
	sb = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[402])))
	Kc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[587])))
	Kd = m.Env.PyDict_SetItem(m, Kb, Kc, hH)
	a = m.M
	if Kd < 0 {
		I = sa
		goto k
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sc = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < sc {
		goto br
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = sd
	if sd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
br:
	se = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = se
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[587])))
	hJ = Fn11005(m, Kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hJ
	hK = 635
	if hJ == se {
		I = hK
		goto k
	}
	Kg = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[588])))
	sf = Fn11015(m, hJ, Kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sf
	if sf == 0 {
		I = hK
		goto k
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sg = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < sg {
		goto bs
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = sh
	if sh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bs:
	si = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[402])))
	Kj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[589])))
	sj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sj
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Kl = m.Env.PyDict_SetItem(m, Ki, Kj, Kk)
	a = m.M
	if Kl < sj {
		I = hK
		goto k
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sk = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < sk {
		goto bt
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = sl
	if sl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
bt:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sm
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[587])))
	b9 = Fn11005(m, Kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	hN = 636
	if b9 == sm {
		I = hN
		goto k
	}
	Ko = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[590])))
	Kp = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if so == 0 {
		goto fe
	}
	Kq = m.T0[so].(func(*base.Module, int32, int32) int32)(m, b9, sn)
	a = m.M
	hO = Kq
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hO
	if hO == 0 {
		I = hN
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sp = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < sp {
		goto bu
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = sq
	if sq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
bu:
	sr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[402])))
	Kt = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[591])))
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ss
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kv = m.Env.PyDict_SetItem(m, Ks, Kt, Ku)
	a = m.M
	if Kv < ss {
		I = hN
		goto k
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	st = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < st {
		goto bv
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = su
	if su != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
bv:
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sv
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[587])))
	hR = Fn11005(m, Kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hR
	hS = 637
	if hR == sv {
		I = hS
		goto k
	}
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[592])))
	sw = Fn11015(m, hR, Kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	if sw == 0 {
		I = hS
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sx = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < sx {
		goto bw
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = sy
	if sy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
bw:
	sz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[402])))
	KB = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[593])))
	sA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sA
	KC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	KD = m.Env.PyDict_SetItem(m, KA, KB, KC)
	a = m.M
	if KD < sA {
		I = hS
		goto k
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sB = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < sB {
		goto bx
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = sC
	if sC != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
bx:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dS
	KE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10992(m, KE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dS
	KF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10992(m, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	KG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10992(m, KG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dS
fg:
	sG = 0
	cb = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[594])))
	Ld = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[460])))
	Le = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[402])))
	Lf = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[595])))
	hW = Fn11011(m, cb+847664, sG, Lc, Ld, Le, Lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	if hW != 0 {
		goto fh
	}
	r = 0
	s = sG
	x = 645
	y = 1
	goto f
be:
	w1 = 0
	f = w1
	g = w0
	h = w1
	i = 114
	j = t
	goto b
m:
	jb = 0
	f = jb
	g = jb
	h = jb
	i = Q
	j = R
	goto b
k:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10992(m, KH)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	KI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, KI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10992(m, KJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	KK = m.G3
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	KM = Fn11016(m, b8, KL)
	a = m.M
	if KM == dT {
		ca = I
		goto y
	}
	dU = m.G1
	Fn11017(m, dU+66537, I, dU+2551)
	a = m.M
	Fn11018(m, b8, b+48, b+52, b+56)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[402])))
	KO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[587])))
	KP = m.G5
	KQ = m.Env.PyDict_SetItem(m, KN, KO, KP)
	a = m.M
	if 0 <= KQ {
		goto fi
	}
	ca = 639
y:
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11019(m, b8, K3, K4, K5)
	a = m.M
	ag = 0
	ah = ca
	ai = t
	goto q
fe:
	Kr = m.Env.PyObject_GetAttr(m, b9, sn)
	a = m.M
	hO = Kr
	goto ff
fj:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10992(m, K6)
	a = m.M
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hV
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10992(m, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hV
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10992(m, K8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	La = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11019(m, b8, K9, La, Lb)
	a = m.M
	goto fg
fi:
	sD = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[402])))
	KS = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[589])))
	KT = m.G5
	KU = m.Env.PyDict_SetItem(m, KR, KS, KT)
	a = m.M
	if !(0 <= KU) {
		ca = 640
		goto y
	}
	sE = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[402])))
	KW = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[591])))
	KX = m.G10
	KY = m.Env.PyDict_SetItem(m, KV, KW, KX)
	a = m.M
	if !(0 <= KY) {
		ca = 641
		goto y
	}
	sF = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[402])))
	K0 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[593])))
	K1 = m.G5
	K2 = m.Env.PyDict_SetItem(m, KZ, K0, K1)
	a = m.M
	if 0 <= K2 {
		goto fj
	}
	ca = 642
	goto y
fh:
	Lg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	sH = 0
	sI = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[402])))
	Li = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[594])))
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lk = m.Env.PyDict_SetItem(m, Lh, Li, Lj)
	a = m.M
	if !(sH <= Lk) {
		u = sH
		v = 645
		w = 1
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < sJ {
		goto by
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = sK
	if sK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
by:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	cc = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[596])))
	Lm = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[460])))
	Ln = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[402])))
	Lo = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[597])))
	hZ = Fn11011(m, cc+847680, hY, Ll, Lm, Ln, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	if hZ == 0 {
		r = 0
		s = hY
		x = 651
		y = 1
		goto f
	}
	Lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	sL = 0
	sM = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[402])))
	Lr = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[596])))
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lt = m.Env.PyDict_SetItem(m, Lq, Lr, Ls)
	a = m.M
	if !(sL <= Lt) {
		u = sL
		v = 651
		w = 1
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sN = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < sN {
		goto bz
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = sO
	if sO != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bz:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	cd = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[598])))
	Lv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[460])))
	Lw = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[402])))
	Lx = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[599])))
	h2 = Fn11011(m, cd+847696, h1, Lu, Lv, Lw, Lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h2
	if h2 == 0 {
		r = 0
		s = h1
		x = 657
		y = 1
		goto f
	}
	Ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h2)
	a = m.M
	sP = 0
	sQ = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[402])))
	LA = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[598])))
	LB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LC = m.Env.PyDict_SetItem(m, Lz, LA, LB)
	a = m.M
	if !(sP <= LC) {
		u = sP
		v = 657
		w = 1
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sR = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < sR {
		goto bA
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sS
	if sS != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
bA:
	sT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sT
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[440])))
	Z = Fn11005(m, LE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	sU = 1
	if Z == 0 {
		r = 0
		s = sT
		x = 681
		y = sU
		goto f
	}
	LF = m.G9
	if Z == LF {
		goto bB
	}
	LG = m.G10
	if Z == LG {
		goto bB
	}
	LH = m.G5
	if Z != LH {
		goto fk
	}
bB:
	LI = m.G9
	dV = Z
	sX = base.B2i32(Z != LI)
fl:
	sY = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < sY {
		goto bC
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = sZ
	if sZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bC:
	s0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	if sX != 0 {
		goto fm
	}
	LK = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[579])))
	s1 = Fn11005(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s1
	if s1 != 0 {
		goto fn
	}
	r = 0
	s = s0
	x = 682
	y = sU
	goto f
fk:
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if !(sV <= sW) {
		u = sV
		v = 681
		w = 1
		goto e
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dV = LJ
	sX = base.B2i32(sW == 0)
	goto fl
bD:
	u = 0
	v = wY
	w = wZ
	goto e
bE:
	f = 0
	g = P
	h = iu
	i = 692
	j = dZ
	goto b
l:
	iy = 693
	iz = 0
	MX = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[424])))
	ac = Fn11005(m, MY)
	a = m.M
	if ac == iz {
		wV = iz
		wW = iy
		goto bF
	}
	MZ = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[600])))
	M0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(M0)+72))
	if uh == 0 {
		goto fo
	}
	M1 = m.T0[uh].(func(*base.Module, int32, int32) int32)(m, ac, ug)
	a = m.M
	ar = M1
fp:
	if ar == 0 {
		cB = iz
		cC = ac
		cD = iy
		goto u
	}
	ui = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ui {
		goto bG
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = uj
	if uj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bG:
	uk = 0
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[601])))
	ul = Fn11006(m, ar, M4)
	a = m.M
	if uk <= ul {
		goto fq
	}
	o = ar
	p = uk
	q = iy
	goto d
fm:
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[425])))
	ce = Fn11005(m, LU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	aO = 1
	ib = 683
	ic = 0
	if ce == ic {
		u = ic
		v = ib
		w = aO
		goto e
	}
	LV = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[432])))
	LW = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(LW)+72))
	if tc == 0 {
		goto fr
	}
	LX = m.T0[tc].(func(*base.Module, int32, int32) int32)(m, ce, tb)
	a = m.M
	id = LX
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	if id == 0 {
		a7 = ic
		a8 = ib
		a9 = aO
		goto t
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+48))
	td = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < td {
		goto bH
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = te
	if te != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
bH:
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tf
	LZ = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L3 = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[434])))
	tg = Fn11006(m, L0, L3)
	a = m.M
	if tg < tf {
		Q = ib
		R = aO
		goto m
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+52))
	th = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < th {
		goto bI
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = ti
	if ti != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
bI:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	if tg == cf {
		goto ft
	}
	L4 = m.G1
	L6 = *(*int32)(unsafe.Add(a, uint32(L4)+uint32(_consts[577])))
	tj = Fn11005(m, L6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tj
	tk = 684
	if tj == 0 {
		ag = cf
		ah = tk
		ai = aO
		goto q
	}
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[581])))
	tl = Fn11005(m, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tl
	ih = 0
	if tl == ih {
		f = cf
		g = ih
		h = ih
		i = tk
		j = aO
		goto b
	}
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[585])))
	ii = Fn11005(m, Md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	if ii != 0 {
		goto fu
	}
	tm = 0
	r = tm
	s = tm
	x = 684
	y = 1
	goto f
fn:
	LM = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[577])))
	h4 = Fn11005(m, LN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	h5 = 1
	h6 = 682
	h7 = 0
	if h4 == h7 {
		u = h7
		v = h6
		w = h5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	LO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LO
	s2 = Fn11020(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s2
	if s2 == 0 {
		a7 = h7
		a8 = h6
		a9 = h5
		goto t
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s3 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < s3 {
		goto bJ
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = s4
	if s4 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
bJ:
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s5
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s6 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < s6 {
		goto bK
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = s7
	if s7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
bK:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	s8 = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[402])))
	LQ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[602])))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	LS = m.Env.PyDict_SetItem(m, LP, LQ, LR)
	a = m.M
	if LS < dW {
		f = s5
		g = dW
		h = dW
		i = h6
		j = h5
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s9 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < s9 {
		goto bL
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = ta
	if ta != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto l
fr:
	LY = m.Env.PyObject_GetAttr(m, ce, tb)
	a = m.M
	id = LY
	goto fs
ft:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[425])))
	aa = Fn11005(m, Mk)
	a = m.M
	if aa != 0 {
		goto fv
	}
	ag = cf
	ah = 685
	ai = aO
	goto q
fu:
	Me = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Me
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ii
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Mf
	tn = 1
	to = 684
	aP = Fn11020(m, b+64, 3)
	a = m.M
	if aP == 0 {
		wY = to
		wZ = tn
		goto bD
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tp = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < tp {
		goto bM
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = tq
	if tq != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b)+48))
	tr = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < tr {
		goto bN
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = ts
	if ts != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tt = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < tt {
		goto bO
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = tu
	if tu != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
bO:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tv
	tw = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[402])))
	Mh = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[602])))
	Mi = m.Env.PyDict_SetItem(m, Mg, Mh, aP)
	a = m.M
	if Mi < tv {
		c = aP
		d = to
		e = tn
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tx {
		goto l
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ty
	if ty != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto l
fv:
	Ml = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[432])))
	Mm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(Mm)+72))
	if tA == 0 {
		goto fw
	}
	Mn = m.T0[tA].(func(*base.Module, int32, int32) int32)(m, aa, tz)
	a = m.M
	im = Mn
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = im
	if im != 0 {
		goto fy
	}
	jc = aa
	jd = 685
	je = 1
	goto G
fw:
	Mo = m.Env.PyObject_GetAttr(m, aa, tz)
	a = m.M
	im = Mo
	goto fx
fy:
	tB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < tB {
		goto bP
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = tC
	if tC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bP:
	Mp = m.G1
	tD = 0
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mr = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[433])))
	tE = Fn11006(m, Mq, Mr)
	a = m.M
	if !(tD <= tE) {
		u = tD
		v = 685
		w = 1
		goto e
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tF = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < tF {
		goto bQ
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = tG
	if tG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
bQ:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	if tE == dX {
		goto fz
	}
	io = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io != 0 {
		goto fA
	}
	r = 0
	s = dX
	x = 687
	y = 1
	goto f
fz:
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[439])))
	ab = Fn11005(m, Mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	tL = 1
	if ab != 0 {
		goto fB
	}
	r = 0
	s = dX
	x = 688
	y = tL
	goto f
fA:
	tH = 0
	tI = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[402])))
	Mt = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[602])))
	Mu = m.Env.PyDict_SetItem(m, Ms, Mt, io)
	a = m.M
	if !(tH <= Mu) {
		u = tH
		v = 687
		w = 1
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tJ = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < tJ {
		goto bR
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = tK
	if tK != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto l
fB:
	Mx = m.G9
	if ab == Mx {
		goto bS
	}
	My = m.G10
	if ab == My {
		goto bS
	}
	Mz = m.G5
	if ab != Mz {
		goto fC
	}
bS:
	MA = m.G9
	dY = ab
	tO = base.B2i32(ab != MA)
fD:
	tP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < tP {
		goto bT
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = tQ
	if tQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bT:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tR
	if tO != 0 {
		goto fE
	}
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[585])))
	iq = Fn11005(m, MD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq != 0 {
		goto fF
	}
	r = 0
	s = tR
	x = 689
	y = tL
	goto f
fC:
	tM = 0
	tN = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if !(tM <= tN) {
		u = tM
		v = 688
		w = 1
		goto e
	}
	MB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dY = MB
	tO = base.B2i32(tN == 0)
	goto fD
fE:
	MH = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[577])))
	P = Fn11005(m, MI)
	a = m.M
	if P != 0 {
		goto fG
	}
	u = 0
	v = 691
	w = 1
	goto e
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iq
	ir = 1
	tS = 689
	aQ = Fn11020(m, b+64, ir)
	a = m.M
	if aQ == 0 {
		wY = tS
		wZ = ir
		goto bD
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tT = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tT {
		goto bU
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = tU
	if tU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bU:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tV
	tW = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[402])))
	MF = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[602])))
	MG = m.Env.PyDict_SetItem(m, ME, MF, aQ)
	a = m.M
	if MG < tV {
		c = aQ
		d = tS
		e = ir
		goto a
	}
	tX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tX {
		goto l
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tY
	if tY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
fG:
	MJ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[579])))
	tZ = Fn11005(m, MK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tZ
	if tZ == 0 {
		jc = P
		jd = 691
		je = 1
		goto G
	}
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[581])))
	t0 = Fn11005(m, MM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t0
	dZ = 1
	it = 691
	iu = 0
	if t0 == 0 {
		f = 0
		g = P
		h = iu
		i = it
		j = dZ
		goto b
	}
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[585])))
	t1 = Fn11005(m, MO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t1
	if t1 == 0 {
		goto bE
	}
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[583])))
	aR = Fn11005(m, MQ)
	a = m.M
	if aR == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	MR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = MR
	MS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	MT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = MT
	aS = Fn11020(m, b+64, 5)
	a = m.M
	if aS == 0 {
		f = aR
		g = P
		h = iu
		i = it
		j = dZ
		goto b
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < t2 {
		goto bV
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = t3
	if t3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bV:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t4 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < t4 {
		goto bW
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = t5
	if t5 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t6 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < t6 {
		goto bX
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = t7
	if t7 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t8 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < t8 {
		goto bY
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = t9
	if t9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
bY:
	ua = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ub {
		goto bZ
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uc
	if uc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bZ:
	ud = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[402])))
	MV = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[602])))
	MW = m.Env.PyDict_SetItem(m, MU, MV, aS)
	a = m.M
	if !(0 <= MW) {
		f = 0
		g = ua
		h = aS
		i = it
		j = dZ
		goto b
	}
	ue = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ue {
		goto l
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uf
	if uf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto l
bF:
	wX = 0
	f = wX
	g = wV
	h = wX
	i = wW
	j = 1
	goto b
fo:
	M2 = m.Env.PyObject_GetAttr(m, ac, ug)
	a = m.M
	ar = M2
	goto fp
fq:
	um = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < um {
		goto b0
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = un
	if un != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
b0:
	if ul == 0 {
		goto fH
	}
	cg = 694
	ch = 0
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[594])))
	aT = Fn11005(m, M6)
	a = m.M
	if aT == ch {
		wV = ch
		wW = cg
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	ci = 1
	as = Fn11020(m, b+64, ci)
	a = m.M
	if as != 0 {
		goto fI
	}
	f = aT
	g = ch
	h = 0
	i = cg
	j = ci
	goto b
b1:
	o = 0
	p = wT
	q = wU
	goto d
r:
	wS = 0
	o = wS
	p = wS
	q = aB
	goto d
s:
	uV = 0
	uW = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[402])))
	Nz = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[603])))
	NA = m.G5
	NB = m.Env.PyDict_SetItem(m, Ny, Nz, NA)
	a = m.M
	if uV <= NB {
		goto fJ
	}
	o = 0
	p = uV
	q = 700
	goto d
fH:
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[424])))
	cj = Fn11005(m, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	iB = 695
	iC = 0
	if cj == iC {
		wT = iC
		wU = iB
		goto b1
	}
	Nf = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[600])))
	Ng = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(Ng)+72))
	if uz == 0 {
		goto fK
	}
	Nh = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, cj, uy)
	a = m.M
	at = Nh
fL:
	if at == 0 {
		w4 = iC
		w5 = iB
		goto ae
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uA = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < uA {
		goto b2
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = uB
	if uB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
b2:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[604])))
	uC = Fn11006(m, at, Nk)
	a = m.M
	if iE <= uC {
		goto fM
	}
	o = at
	p = iE
	q = iB
	goto d
fI:
	uo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < uo {
		goto b3
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = up
	if up != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b3:
	M7 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[602])))
	aU = Fn11005(m, M8)
	a = m.M
	if aU == 0 {
		f = 0
		g = ch
		h = as
		i = cg
		j = ci
		goto b
	}
	uq = m.Env.PyNumber_Add(m, as, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uq
	if uq == 0 {
		f = aU
		g = ch
		h = as
		i = cg
		j = ci
		goto b
	}
	ur = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ur {
		goto b4
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = us
	if us != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b4:
	ut = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ut {
		goto b5
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uu
	if uu != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
b5:
	d0 = 0
	uv = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[402])))
	Na = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[605])))
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Nc = m.Env.PyDict_SetItem(m, M9, Na, Nb)
	a = m.M
	if Nc < d0 {
		f = d0
		g = d0
		h = d0
		i = cg
		j = ci
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uw = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < uw {
		goto b6
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = ux
	if ux != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto s
fK:
	Ni = m.Env.PyObject_GetAttr(m, cj, uy)
	a = m.M
	at = Ni
	goto fL
fM:
	uD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uD {
		goto b7
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uE
	if uE != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b7:
	if uC == 0 {
		goto fN
	}
	ck = 696
	cl = 0
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[596])))
	aV = Fn11005(m, Nm)
	a = m.M
	if aV == cl {
		wT = cl
		wU = ck
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cm = 1
	uF = Fn11020(m, b+64, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uF
	if uF != 0 {
		goto fO
	}
	f = aV
	g = 0
	h = cl
	i = ck
	j = cm
	goto b
fN:
	uQ = 698
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[602])))
	aY = Fn11005(m, Nu)
	a = m.M
	if aY == 0 {
		aB = uQ
		goto r
	}
	uR = 0
	uS = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[402])))
	Nw = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[605])))
	Nx = m.Env.PyDict_SetItem(m, Nv, Nw, aY)
	a = m.M
	if Nx < uR {
		cB = uR
		cC = aY
		cD = uQ
		goto u
	}
	uT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uT {
		goto s
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = uU
	if uU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto s
fO:
	uG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uG {
		goto b8
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uH
	if uH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b8:
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[602])))
	aW = Fn11005(m, No)
	a = m.M
	if aW == 0 {
		u = cl
		v = ck
		w = cm
		goto e
	}
	Np = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX = m.Env.PyNumber_Add(m, Np, aW)
	a = m.M
	if aX == 0 {
		f = aW
		g = 0
		h = cl
		i = ck
		j = cm
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uI = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < uI {
		goto b9
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = uJ
	if uJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
b9:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < uL {
		goto ca
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = uM
	if uM != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ca:
	uN = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[402])))
	Nr = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[605])))
	Ns = m.Env.PyDict_SetItem(m, Nq, Nr, aX)
	a = m.M
	if !(0 <= Ns) {
		f = 0
		g = uK
		h = aX
		i = ck
		j = cm
		goto b
	}
	uO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < uO {
		goto s
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = uP
	if uP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto s
fJ:
	uX = 702
	iG = 0
	cn = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[606])))
	ND = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[460])))
	NE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[402])))
	NF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[607])))
	au = Fn11011(m, cn+847712, iG, NC, ND, NE, NF)
	a = m.M
	if au == iG {
		l = iG
		n = uX
		goto c
	}
	NG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	uY = 0
	uZ = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[402])))
	NI = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[606])))
	NJ = m.Env.PyDict_SetItem(m, NH, NI, au)
	a = m.M
	if NJ < uY {
		z = uY
		A = au
		B = uX
		goto g
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < u0 {
		goto cb
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = u1
	if u1 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cb:
	u2 = 0
	u3 = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[402])))
	NL = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[608])))
	NM = m.G5
	NN = m.Env.PyDict_SetItem(m, NK, NL, NM)
	a = m.M
	if !(u2 <= NN) {
		o = 0
		p = u2
		q = 724
		goto d
	}
	u4 = 726
	iH = 0
	co = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[609])))
	NP = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[460])))
	NQ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[402])))
	NR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[610])))
	ad = Fn11011(m, co+847728, iH, NO, NP, NQ, NR)
	a = m.M
	if ad == iH {
		l = iH
		n = u4
		goto c
	}
	NS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	NT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = iI
	u5 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < u5 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = u5 + 1
fP:
	u6 = 0
	u7 = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[402])))
	NV = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[609])))
	NW = m.Env.PyDict_SetItem(m, NU, NV, ad)
	a = m.M
	if NW < u6 {
		z = u6
		A = ad
		B = u4
		goto g
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < u8 {
		goto cc
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = u9
	if u9 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cc:
	va = 764
	iJ = 0
	cp = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[612])))
	NY = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[460])))
	NZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[402])))
	N0 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[613])))
	av = Fn11011(m, cp+847744, iJ, NX, NY, NZ, N0)
	a = m.M
	if av == iJ {
		l = iJ
		n = va
		goto c
	}
	N1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	vb = 0
	vc = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[402])))
	N3 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[612])))
	N4 = m.Env.PyDict_SetItem(m, N2, N3, av)
	a = m.M
	if N4 < vb {
		z = vb
		A = av
		B = va
		goto g
	}
	vd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < vd {
		goto cd
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ve
	if ve != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cd:
	vf = 775
	iK = 0
	cq = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[614])))
	N6 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[460])))
	N7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[402])))
	N8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[615])))
	aw = Fn11011(m, cq+847760, iK, N5, N6, N7, N8)
	a = m.M
	if aw == iK {
		l = iK
		n = vf
		goto c
	}
	N9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	vg = 0
	vh = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[402])))
	Ob = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[614])))
	Oc = m.Env.PyDict_SetItem(m, Oa, Ob, aw)
	a = m.M
	if Oc < vg {
		z = vg
		A = aw
		B = vf
		goto g
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < vi {
		goto ce
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = vj
	if vj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ce:
	vk = 782
	iL = 0
	cr = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[616])))
	Oe = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[460])))
	Of = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[402])))
	Og = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[617])))
	ax = Fn11011(m, cr+847776, iL, Od, Oe, Of, Og)
	a = m.M
	if ax == iL {
		l = iL
		n = vk
		goto c
	}
	Oh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	vl = 0
	vm = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[402])))
	Oj = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[616])))
	Ok = m.Env.PyDict_SetItem(m, Oi, Oj, ax)
	a = m.M
	if Ok < vl {
		z = vl
		A = ax
		B = vk
		goto g
	}
	vn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < vn {
		goto cf
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = vo
	if vo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cf:
	vp = 0
	vq = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[402])))
	Om = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[618])))
	On = m.G5
	Oo = m.Env.PyDict_SetItem(m, Ol, Om, On)
	a = m.M
	if !(vp <= Oo) {
		o = 0
		p = vp
		q = 794
		goto d
	}
	vr = 796
	iM = 0
	cs = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[619])))
	Oq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[460])))
	Or = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[402])))
	Os = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[620])))
	ae = Fn11011(m, cs+847792, iM, Op, Oq, Or, Os)
	a = m.M
	if ae == iM {
		l = iM
		n = vr
		goto c
	}
	Ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	Ou = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = iN
	vs = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < vs {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = vs + 1
fQ:
	vt = 0
	vu = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[402])))
	Ow = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[619])))
	Ox = m.Env.PyDict_SetItem(m, Ov, Ow, ae)
	a = m.M
	if Ox < vt {
		z = vt
		A = ae
		B = vr
		goto g
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < vv {
		goto cg
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = vw
	if vw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cg:
	vx = 0
	vy = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[402])))
	Oz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[621])))
	OA = m.G5
	OB = m.Env.PyDict_SetItem(m, Oy, Oz, OA)
	a = m.M
	if !(vx <= OB) {
		o = 0
		p = vx
		q = 833
		goto d
	}
	vz = 0
	iO = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[402])))
	OD = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[622])))
	OE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[461])))
	OF = m.Env.PyDict_SetItem(m, OC, OD, OE)
	a = m.M
	if !(vz <= OF) {
		o = 0
		p = vz
		q = 834
		goto d
	}
	vA = 836
	iP = 0
	ct = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[623])))
	OH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[460])))
	OI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[402])))
	OJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[624])))
	ay = Fn11011(m, ct+847808, iP, OG, OH, OI, OJ)
	a = m.M
	if ay == iP {
		l = iP
		n = vA
		goto c
	}
	OK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	vB = 0
	vC = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[402])))
	OM = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[623])))
	ON = m.Env.PyDict_SetItem(m, OL, OM, ay)
	a = m.M
	if ON < vB {
		z = vB
		A = ay
		B = vA
		goto g
	}
	vD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vD {
		goto ch
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = vE
	if vE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ch:
	vF = 845
	iQ = 0
	cu = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[625])))
	OP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[460])))
	OQ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[402])))
	OR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[626])))
	az = Fn11011(m, cu+847824, iQ, OO, OP, OQ, OR)
	a = m.M
	if az == iQ {
		l = iQ
		n = vF
		goto c
	}
	OS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	vG = 0
	vH = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[402])))
	OU = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[625])))
	OV = m.Env.PyDict_SetItem(m, OT, OU, az)
	a = m.M
	if OV < vG {
		z = vG
		A = az
		B = vF
		goto g
	}
	vI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < vI {
		goto ci
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = vJ
	if vJ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ci:
	vK = 909
	iR = 0
	cv = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[627])))
	OX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[460])))
	OY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[402])))
	OZ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[628])))
	af = Fn11011(m, cv+847840, iR, OW, OX, OY, OZ)
	a = m.M
	if af == iR {
		l = iR
		n = vK
		goto c
	}
	O0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	O1 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = iS
	vL = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < vL {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = vL + 1
fR:
	vM = 0
	vN = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[402])))
	O3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[627])))
	O4 = m.Env.PyDict_SetItem(m, O2, O3, af)
	a = m.M
	if O4 < vM {
		z = vM
		A = af
		B = vK
		goto g
	}
	vO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < vO {
		goto cj
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = vP
	if vP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cj:
	vQ = 935
	iT = 0
	cw = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[630])))
	O6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[460])))
	O7 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[402])))
	O8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[631])))
	aA = Fn11011(m, cw+847856, iT, O5, O6, O7, O8)
	a = m.M
	if aA == iT {
		l = iT
		n = vQ
		goto c
	}
	O9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	vR = 0
	vS = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[402])))
	Pb = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[630])))
	Pc = m.Env.PyDict_SetItem(m, Pa, Pb, aA)
	a = m.M
	if Pc < vR {
		z = vR
		A = aA
		B = vQ
		goto g
	}
	vT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < vT {
		goto ck
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = vU
	if vU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ck:
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[475])))
	iU = Fn11005(m, Pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	iV = 1002
	if iU == 0 {
		aB = iV
		goto r
	}
	vV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vV
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Pg
	aZ = Fn11007(m, iU, b+68, -2147483647)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vW = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < vW {
		goto cl
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = vX
	if vX != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cl:
	vY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	if aZ == vY {
		l = vV
		n = iV
		goto c
	}
	vZ = 0
	v0 = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[402])))
	Pi = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[633])))
	Pj = m.Env.PyDict_SetItem(m, Ph, Pi, aZ)
	a = m.M
	if Pj < vZ {
		z = vZ
		A = aZ
		B = iV
		goto g
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < v1 {
		goto cm
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = v2
	if v2 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cm:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iX
	iY = 1003
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[475])))
	cx = Fn11005(m, Pl)
	a = m.M
	if cx == iX {
		l = iX
		n = iY
		goto c
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Pm
	Pn = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Po
	a0 = Fn11007(m, cx, b+68, -2147483647)
	a = m.M
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10992(m, Pp)
	a = m.M
	v3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v3
	v4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < v4 {
		goto cn
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = v5
	if v5 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cn:
	if a0 == 0 {
		l = v3
		n = iY
		goto c
	}
	v6 = 0
	v7 = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[402])))
	Pr = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[635])))
	Ps = m.Env.PyDict_SetItem(m, Pq, Pr, a0)
	a = m.M
	if Ps < v6 {
		z = v6
		A = a0
		B = iY
		goto g
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < v8 {
		goto co
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = v9
	if v9 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
co:
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[475])))
	iZ = Fn11005(m, Pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	i0 = 1004
	if iZ == 0 {
		aB = i0
		goto r
	}
	wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wa
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[636])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Pw
	a1 = Fn11007(m, iZ, b+68, -2147483647)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wb = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < wb {
		goto cp
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = wc
	if wc != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cp:
	wd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wd
	if a1 == wd {
		l = wa
		n = i0
		goto c
	}
	we = 0
	wf = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[402])))
	Py = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[637])))
	Pz = m.Env.PyDict_SetItem(m, Px, Py, a1)
	a = m.M
	if Pz < we {
		z = we
		A = a1
		B = i0
		goto g
	}
	wg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < wg {
		goto cq
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = wh
	if wh != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cq:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i2
	i3 = 1005
	PA = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[475])))
	cy = Fn11005(m, PB)
	a = m.M
	if cy == i2 {
		l = i2
		n = i3
		goto c
	}
	PC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = PC
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PE
	a2 = Fn11007(m, cy, b+68, -2147483647)
	a = m.M
	PF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10992(m, PF)
	a = m.M
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < wj {
		goto cr
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = wk
	if wk != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cr:
	if a2 == 0 {
		l = wi
		n = i3
		goto c
	}
	wl = 0
	wm = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[402])))
	PH = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[639])))
	PI = m.Env.PyDict_SetItem(m, PG, PH, a2)
	a = m.M
	if PI < wl {
		z = wl
		A = a2
		B = i3
		goto g
	}
	wn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < wn {
		goto cs
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = wo
	if wo != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cs:
	PJ = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[475])))
	i4 = Fn11005(m, PK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i4
	i5 = 1009
	if i4 == 0 {
		aB = i5
		goto r
	}
	wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wp
	PL = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PM
	a3 = Fn11007(m, i4, b+68, -2147483647)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wq = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < wq {
		goto ct
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = wr
	if wr != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
ct:
	ws = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ws
	if a3 == ws {
		l = wp
		n = i5
		goto c
	}
	wt = 0
	wu = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[402])))
	PO = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[641])))
	PP = m.Env.PyDict_SetItem(m, PN, PO, a3)
	a = m.M
	if PP < wt {
		z = wt
		A = a3
		B = i5
		goto g
	}
	wv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wv {
		goto cu
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ww
	if ww != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cu:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i7
	i8 = 1010
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[475])))
	cz = Fn11005(m, PR)
	a = m.M
	if cz == i7 {
		l = i7
		n = i8
		goto c
	}
	PS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = PS
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PU
	a4 = Fn11007(m, cz, b+68, -2147483647)
	a = m.M
	PV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10992(m, PV)
	a = m.M
	wx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < wy {
		goto cv
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = wz
	if wz != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	if a4 == 0 {
		l = wx
		n = i8
		goto c
	}
	wA = 0
	wB = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[402])))
	PX = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[643])))
	PY = m.Env.PyDict_SetItem(m, PW, PX, a4)
	a = m.M
	if PY < wA {
		z = wA
		A = a4
		B = i8
		goto g
	}
	wC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < wC {
		goto cw
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = wD
	if wD != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cw:
	wE = 1012
	PZ = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[422])))
	a5 = Fn11005(m, P0)
	a = m.M
	if a5 == 0 {
		aB = wE
		goto r
	}
	wF = 0
	P1 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[423])))
	wG = Fn11006(m, a5, P2)
	a = m.M
	if wG < wF {
		z = wF
		A = a5
		B = wE
		goto g
	}
	wH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < wH {
		goto cx
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = wI
	if wI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cx:
	if wG == 0 {
		goto I
	}
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[630])))
	i9 = Fn11005(m, P4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	wJ = 1013
	if i9 == 0 {
		aB = wJ
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d1 = Fn11007(m, i9, b+68, -2147483648)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wK = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < wK {
		goto cy
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = wL
	if wL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cy:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	if d1 == cA {
		f = cA
		g = cA
		h = cA
		i = wJ
		j = 1
		goto b
	}
	wM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < wM {
		goto I
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = wN
	if wN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
I:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		aB = 1
		goto r
	}
	wO = 0
	wP = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[402])))
	P6 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[644])))
	P7 = m.Env.PyDict_SetItem(m, P5, P6, a6)
	a = m.M
	if !(wO <= P7) {
		cB = wO
		cC = a6
		cD = 1
		goto u
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < wQ {
		U = b
		goto o
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = wR
	if wR != 0 {
		U = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	U = b
	goto o
cC:
	Qf = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qf != 0 {
		U = b
		goto o
	}
	Qg = m.G1
	Qh = m.G3
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)))
	m.Env.PyErr_SetString(m, Qi, Qg+66532)
	a = m.M
	U = b
	goto o
cE:
	xD = 0
	goto cF
}
