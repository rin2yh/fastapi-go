//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p13"
	"unsafe"
)

func Fn5719(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	s = m.G30
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	w = m.G30
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	l = m.G1
	Fn5725(m, l+105096, 32, l+1056)
	a = m.M
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn6523(m *base.Module, l0 int32) int32 {
	a := m.M
	var zF, c, zG, ja, zH, zI, zJ, jb, jc, fV, g6, jd, je, jf, jg, jh int32
	var ji, g7, zK, zL, zM, zN, g8, jj, g9, jk, zO, jl, ha, zP, jm, zQ int32
	var jn, jo, jp, jq, jr, js, jt, hb, ak, ec, ju, jv, hc, zR, zS, c5 int32
	var fW, cj, zT, zU, jw, jx, zV, jy, jz, hd, ed, zW, zX, he, fX, hf int32
	var hg, fY, fZ, hh, hi, f0, hj, zY, zZ, jA, jB, f1, z0, f2, jC, jD int32
	var z1, jE, jF, hk, f3, jG, z2, jH, jI, hl, hm, jJ, jK, jL, jM, jN int32
	var hn, jO, z3, z4, z5, jP, ck, z6, jQ, ee, z7, jR, z8, jS, z9, jT int32
	var Aa, jU, Ab, jV, ef, jW, jX, jY, jZ, Ac, Ad, ho, Ae, Af, Ag, j0 int32
	var j1, j2, j3, j4, j5, j6, Ah, Ai, Aj, Ak, j7, Al, eg, eh, j8, j9 int32
	var ka, kb, kc, Am, kd, An, Ao, hp, Ap, ke, Aq, Ar, As, hq, At, Au int32
	var Av, Aw, hr, Ax, Ay, kf, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI int32
	var AJ, AK, AL, AM, AN, AO, AP, AQ, AR, cl, hs, AS, AT, AU, AV, ei int32
	var AW, AX, c6, kg, AY, AZ, A0, kh, ki, ej, A1, A2, A3, A4, ht, A5 int32
	var K, f4, kj, kk, kl, bW, km, c7, kn, A6, A7, A8, ko, kp, c8, kq int32
	var A9, Ba, Bb, kr, ks, c9, kt, Bc, Bd, Be, ku, kv, da, kw, Bf, Bg int32
	var Bh, kx, ky, kz, kA, kB, Bi, hu, Bj, cm, kC, Bk, kD, db, kE, Bl int32
	var Bm, Bn, kF, kG, kH, kI, hv, Bo, hw, Bp, al, hx, kJ, kK, dc, kL int32
	var dd, kM, Bq, Br, Bs, kN, kO, de, kP, Bt, Bu, Bv, kQ, kR, df, kS int32
	var Bw, Bx, By, kT, kU, kV, kW, kX, Bz, hy, BA, cn, kY, BB, kZ, dg int32
	var k0, BC, BD, BE, k1, k2, k3, k4, hz, BF, BG, hA, BH, aV, k5, k6 int32
	var f5, k7, dh, k8, BI, BJ, BK, k9, la, di, lb, BL, BM, BN, lc, ld int32
	var le, lf, lg, BO, hB, BP, co, lh, BQ, li, dj, lj, BR, BS, BT, lk int32
	var ll, lm, ln, lo, BU, hC, BV, cp, lp, BW, lq, dk, lr, BX, BY, BZ int32
	var ls, lt, lu, lv, ek, B0, B1, B2, B3, hD, B4, L, f6, lw, lx, ly int32
	var bX, lz, dl, lA, B5, B6, B7, lB, lC, dm, lD, B8, B9, Ca, lE, lF int32
	var dn, lG, Cb, Cc, Cd, lH, lI, do, lJ, Ce, Cf, Cg, lK, lL, lM, lN int32
	var lO, Ch, hE, Ci, cq, lP, Cj, lQ, dp, lR, Ck, Cl, Cm, lS, lT, lU int32
	var lV, dq, Cn, Co, Cp, Cq, Cr, hF, Cs, A, el, lW, lX, lY, lZ, aW int32
	var l1, dr, l2, Ct, Cu, Cv, l3, l4, ds, l5, Cw, Cx, Cy, l6, l7, dt int32
	var l8, Cz, CA, CB, l9, ma, du, mb, CC, CD, CE, mc, md, dv, me, CF int32
	var CG, CH, mf, mg, mh, mi, f7, CI, CJ, CK, CL, aX, mj, mk, f8, ml int32
	var dw, mm, CM, CN, CO, mn, mo, dx, mp, CP, CQ, CR, mq, mr, ms, mt int32
	var hG, CS, CT, mu, CU, cr, mv, CV, CW, dy, mw, mx, CX, CY, CZ, my int32
	var mz, mA, mB, f9, C0, C1, C2, C3, aY, mC, mD, ga, mE, dz, mF, C4 int32
	var C5, C6, mG, mH, dA, mI, C7, C8, C9, mJ, mK, mL, mM, hH, Da, Db int32
	var mN, Dc, cs, mO, Dd, mP, dB, mQ, De, Df, Dg, mR, mS, mT, mU, gb int32
	var Dh, Di, Dj, Dk, aZ, mV, mW, gc, mX, dC, mY, Dl, Dm, Dn, mZ, m0 int32
	var dD, m1, Do, Dp, Dq, m2, m3, m4, m5, hI, Dr, Ds, m6, Dt, ct, m7 int32
	var Du, m8, dE, m9, Dv, Dw, Dx, na, nb, nc, nd, gd, Dy, Dz, DA, DB int32
	var a0, ne, nf, ge, ng, dF, nh, DC, DD, DE, ni, nj, dG, nk, DF, DG int32
	var DH, nl, nm, nn, no, DI, DJ, bY, DK, np, DL, nq, DM, DN, cu, nr int32
	var ns, nt, DO, DP, DQ, nu, nv, nw, hJ, DR, hK, DS, a1, hL, nx, ny int32
	var nz, dH, nA, DT, DU, DV, nB, nC, dI, nD, DW, DX, DY, nE, nF, dJ int32
	var nG, DZ, D0, D1, nH, nI, nJ, nK, hM, D2, hN, D3, a2, hO, nL, nM int32
	var nN, dK, nO, D4, D5, D6, nP, nQ, dL, nR, D7, D8, D9, nS, nT, dM int32
	var nU, Ea, Eb, Ec, nV, nW, nX, nY, nZ, n0, Ed, Ee, em, Ef, Eg, dN int32
	var n1, n2, n3, n4, Eh, Ei, Ej, n5, n6, Ek, El, dO, hP, Em, n7, En int32
	var cv, n8, dP, n9, oa, ob, oc, od, oe, of, Eo, Ep, Eq, og, oh, oi int32
	var Er, Es, en, Et, Eu, dQ, oj, ok, ol, om, Ev, Ew, Ex, on, oo, aO int32
	var op, hQ, oq, Ey, Ez, EA, or, os, EB, EC, ED, gf, eo, EE, EF, EG int32
	var EH, bZ, EI, ep, ot, ou, EJ, EK, EL, ov, ow, aa, ox, EM, EN, EO int32
	var EP, N, oy, eq, oz, EQ, ER, ES, oA, oB, ET, EU, EV, oC, oD, EW int32
	var EX, EY, oE, oF, EZ, E0, E1, gg, er, E2, E3, E4, E5, bk, E6, oG int32
	var oH, oI, oJ, oK, oL, oM, oN, E7, E8, E9, oO, oP, V, hR, cw, Fa int32
	var Fb, Fc, Fd, O, oQ, oR, Fe, Ff, Fg, oS, oT, Fh, Fi, Fj, oU, oV int32
	var Fk, Fl, Fm, oW, oX, Fn, Fo, Fp, gh, es, Fq, Fr, Fs, Ft, bl, Fu int32
	var oY, oZ, o0, o1, o2, o3, hS, o4, Fv, Fw, Fx, o5, o6, Fy, Fz, bm int32
	var FA, FB, cx, FC, FD, dR, dS, gi, o7, o8, o9, pa, G, hT, pb, pc int32
	var pd, pe, pf, gj, n, et, pg, ph, s, hU, pi, pj, pk, FE, g, hV int32
	var pl, FF, FG, pm, pn, W, po, eu, pp, FH, FI, FJ, pq, pr, FK, FL int32
	var FM, ps, pt, FN, FO, FP, pu, pv, FQ, FR, FS, FT, FU, FV, pw, FW int32
	var FX, px, py, pz, pA, FY, FZ, pB, pC, pD, F0, F1, pE, hW, aP, pF int32
	var hX, pG, F2, F3, F4, pH, pI, F5, F6, F7, gk, ev, F8, F9, Ga, Gb int32
	var bn, Gc, ew, Gd, Ge, Gf, pJ, Gg, Gh, pK, pL, pM, pN, hY, bo, pO int32
	var pP, Gi, Gj, Gk, hZ, ex, Gl, Gm, Gn, Go, bp, Gp, ey, Gq, Gr, Gs int32
	var pQ, Gt, Gu, pR, pS, pT, pU, bq, pV, pW, pX, Gv, Gw, Gx, gl, ez int32
	var Gy, Gz, GA, GB, br, GC, eA, GD, GE, GF, pY, GG, GH, pZ, p0, p1 int32
	var p2, dT, X, p3, p4, GI, GJ, GK, p5, p6, GL, GM, GN, p7, p8, GO int32
	var GP, GQ, p9, qa, GR, GS, GT, gm, eB, GU, GV, GW, GX, bs, GY, eC int32
	var GZ, G2, G4, qb, Ha, Hb, qc, qd, qe, qf, Hc, Hd, cy, He, qg, qh int32
	var Hf, Hg, Hh, qi, qj, qk, ql, qm, qn, qo, qp, Hi, Hj, dU, H, qq int32
	var qr, qs, I, h0, qt, qu, qv, ab, qw, qx, qy, Hk, B, qz, Hl, Hm int32
	var qA, qB, h1, b0, qC, qD, Hn, Ho, Hp, gn, eD, Hq, Hr, Hs, Ht, bt int32
	var Hu, eE, Hv, Hw, Hx, qE, Hy, Hz, qF, qG, qH, qI, h2, bu, qJ, qK int32
	var HA, HB, HC, qL, qM, HD, HE, HF, gp, eF, HG, HH, HI, HJ, a3, HK int32
	var HL, h3, qN, eG, HM, HN, HO, qO, HP, HQ, qP, qQ, qR, qS, qT, HR int32
	var HS, cz, HT, qU, qV, HU, HV, HW, qW, qX, qY, qZ, q0, q1, q2, q3 int32
	var q4, gq, HX, q5, HY, HZ, b, h4, bv, q6, q7, H0, H1, H2, gr, eH int32
	var H3, H4, H5, H6, bw, H7, eI, H8, H9, Ia, q8, Ib, Ic, q9, ra, rb int32
	var rc, bx, rd, re, rf, Id, Ie, If, h5, eJ, Ig, Ih, Ii, Ij, by, Ik int32
	var eK, Il, Im, In, rg, Io, Ip, rh, ri, rj, rk, dV, Y, rl, rm, Iq int32
	var Ir, Is, rn, ro, It, Iu, Iv, rp, rq, Iw, Ix, Iy, rr, rs, Iz, IA int32
	var IB, h6, eL, IC, ID, IE, IF, bz, IG, eM, IH, II, IJ, rt, IK, IL int32
	var ru, rv, rw, rx, bA, ry, rz, rA, IM, IN, IO, gs, eN, IP, IQ, IR int32
	var IS, bB, IT, eO, IU, IV, IW, rB, IX, IY, rC, rD, rE, rF, h7, bC int32
	var rG, rH, IZ, I0, I1, h8, eP, I2, I3, I4, I5, bD, I6, eQ, I7, I8 int32
	var I9, rI, Ja, Jb, rJ, rK, rL, rM, aQ, rN, h9, rO, Jc, Jd, Je, rP int32
	var rQ, Jf, Jg, Jh, ia, eR, Ji, Jj, Jk, Jl, a4, Jm, Jn, ib, rR, eS int32
	var Jo, Jp, Jq, rS, Jr, Js, rT, rU, rV, rW, cA, J, rX, rY, Jt, Ju int32
	var Jv, rZ, r0, Jw, Jx, Jy, r1, r2, Jz, JA, JB, r3, r4, JC, JD, JE int32
	var r5, r6, JF, JG, JH, ic, eT, JI, JJ, JK, JL, bE, JM, eU, JN, JO int32
	var JP, r7, JQ, JR, r8, r9, sa, sb, C, sc, cB, sd, JS, JT, JU, se int32
	var sf, JV, JW, JX, sg, sh, JY, JZ, J0, si, sj, J1, J2, J3, sk, sl int32
	var J4, J5, J6, sm, sn, J7, J8, J9, gt, eV, Ka, Kb, Kc, Kd, bF, Ke int32
	var eW, Kf, Kg, Kh, so, Ki, Kj, sp, sq, sr, ss, eX, id, Kk, Kl, cC int32
	var a5, st, su, Km, Kn, Ko, sv, sw, Kp, Kq, Kr, sx, sy, Ks, Kt, Ku int32
	var gu, eY, Kv, Kw, Kx, Ky, cD, Kz, eZ, cE, sz, sA, sB, sC, KA, KB int32
	var KC, sD, KD, KE, sE, sF, sG, sH, sI, ie, KF, KG, cF, a6, sJ, sK int32
	var KH, KI, KJ, sL, sM, KK, KL, KM, sN, sO, KN, KO, KP, gv, e0, KQ int32
	var KR, KS, KT, cG, KU, e1, cH, sP, sQ, sR, sS, sT, KV, KW, KX, sU int32
	var KY, KZ, sV, sW, sX, sY, dW, am, sZ, s0, K0, K1, K2, s1, s2, K3 int32
	var K4, K5, s3, s4, K6, K7, K8, gw, e2, K9, La, Lb, Lc, bG, Ld, e3 int32
	var Le, Lf, Lg, s5, Lh, Li, s6, s7, s8, s9, ig, ih, Lj, Lk, az, ac int32
	var ta, Ll, Lm, Ln, Lo, P, tb, e4, tc, Lp, Lq, Lr, td, te, Ls, Lt int32
	var Lu, tf, tg, Lv, Lw, Lx, th, ti, Ly, Lz, LA, ii, e5, LB, LC, LD int32
	var LE, b1, LF, tj, tk, tl, tm, tn, to, cI, tp, tq, tr, ts, tt, LG int32
	var LH, LI, tu, LJ, LK, tv, tw, tx, ty, tz, ij, LL, LM, cJ, a7, tA int32
	var tB, LN, LO, LP, LQ, aA, tC, tD, LR, LS, LT, tE, tF, LU, LV, LW int32
	var tG, tH, LX, LY, LZ, tI, tJ, L0, L3, L5, ik, e6, L7, Ma, Mb, Mc int32
	var b2, Md, tK, tL, tM, tN, tO, tP, cK, tQ, tR, tS, tT, tU, Me, Mf int32
	var Mg, tV, Mh, Mi, tW, tX, tY, tZ, e7, aR, il, Mj, Mk, Ml, Mm, aB int32
	var t0, t1, Mn, Mo, Mp, t2, t3, Mq, Mr, Ms, t4, t5, Mt, Mu, Mv, t6 int32
	var t7, Mw, Mx, My, im, e8, Mz, MA, MB, MC, a8, MD, t8, t9, ua, ub int32
	var uc, ud, ME, MF, MG, ue, MH, MI, uf, ug, uh, ui, in, io, MJ, MK int32
	var b3, a9, uj, ML, MM, MN, MO, aC, uk, ul, MP, MQ, MR, um, un, MS int32
	var MT, MU, uo, up, MV, MW, MX, uq, ur, MY, MZ, M0, gx, e9, M1, M2 int32
	var M3, M4, b4, M5, us, ut, uu, uv, uw, ux, cL, uy, uz, uA, uB, uC int32
	var M6, M7, M8, uD, M9, Na, uE, uF, uG, uH, ip, uI, Nb, Nc, b5, ba int32
	var uJ, Nd, Ne, Nf, Ng, aD, uK, uL, Nh, Ni, Nj, uM, uN, Nk, Nl, Nm int32
	var uO, uP, Nn, No, Np, uQ, uR, Nq, Nr, Ns, gy, fa, Nt, Nu, Nv, Nw int32
	var b6, Nx, uS, uT, uU, uV, uW, uX, cM, uY, uZ, u0, u1, u2, Ny, Nz int32
	var NA, u3, NB, NC, u4, u5, u6, u7, gz, bb, u8, ND, NE, NF, NG, aE int32
	var u9, va, NH, NI, NJ, vb, vc, NK, NL, NM, vd, ve, NN, NO, NP, vf int32
	var vg, NQ, NR, NS, gA, fb, NT, NU, NV, NW, bc, NX, vh, vi, vj, vk int32
	var vl, vm, NY, NZ, N0, vn, N1, N2, vo, vp, vq, vr, fc, aS, iq, N3 int32
	var N4, N5, N6, aF, vs, vt, N7, N8, N9, vu, vv, Oa, Ob, Oc, vw, vx int32
	var Od, Oe, Of, vy, vz, Og, Oh, Oi, gB, fd, Oj, Ok, Ol, Om, bd, On int32
	var vA, vB, vC, vD, vE, vF, Oo, Op, Oq, vG, Or, Os, vH, vI, vJ, vK int32
	var ir, bH, vL, vM, Ot, Ou, Ov, vN, vO, Ow, Ox, Oy, gC, fe, Oz, OA int32
	var OB, OC, bI, OD, ff, OE, OF, OG, vP, OH, OI, vQ, vR, vS, vT, vU int32
	var OJ, OK, vV, OL, cN, OM, vW, vX, ON, OO, OP, vY, vZ, v0, v1, v2 int32
	var gD, OQ, v3, OR, OS, f, an, v4, v5, v6, OT, OU, OV, v7, v8, OW int32
	var OX, OY, v9, wa, OZ, O0, O1, wb, wc, O2, O3, O4, wd, we, O5, O6 int32
	var O7, wf, wg, O8, O9, Pa, Pb, Pc, Pd, wh, Pe, Pf, wi, wj, wk, wl int32
	var Pg, Ph, wm, wn, wo, Pi, Pj, wp, wq, Pk, Pl, Pm, wr, Pn, Po, Pp int32
	var Pq, ws, gE, gF, Pr, Ps, cO, wt, Pt, Pu, dX, Pv, is, Pw, cP, wu int32
	var cQ, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, Px, Py, Pz, wF, PA int32
	var PB, wG, wH, wI, wJ, wK, PC, PD, dY, PE, wL, wM, PF, cR, wN, cS int32
	var wO, wP, wQ, wR, wS, it, iu, iv, aT, PG, PH, PI, wT, PJ, PK, wU int32
	var wV, wW, wX, iw, PL, PM, dZ, PN, ix, PO, cT, wY, cU, wZ, w0, w1 int32
	var w2, w3, PP, PQ, PR, w4, PS, PT, w5, w6, w7, w8, gG, PU, PV, d0 int32
	var PW, PX, gH, PY, cV, w9, cW, xa, xb, xc, xd, iy, iz, iA, iB, PZ int32
	var P0, P1, xe, P2, P3, xf, xg, xh, xi, gI, bJ, xj, xk, P4, P5, P6 int32
	var gJ, fg, P7, P8, P9, Qa, bK, Qb, fh, Qc, Qd, Qe, xl, Qf, Qg, xm int32
	var xn, xo, xp, cX, Z, xq, xr, Qh, Qi, Qj, xs, xt, Qk, Ql, Qm, xu int32
	var xv, Qn, Qo, Qp, xw, xx, Qq, Qr, Qs, gK, fi, Qt, Qu, Qv, Qw, bL int32
	var Qx, fj, Qy, Qz, QA, xy, QB, QC, xz, xA, xB, xC, xD, QD, QE, xE int32
	var QF, bM, xF, QG, xG, QH, QI, fk, xH, d1, xI, xJ, xK, xL, QJ, QK int32
	var QL, xM, xN, xO, xP, xQ, xR, QM, QN, bN, iC, aU, xS, QO, QP, QQ int32
	var QR, aG, xT, xU, QS, QT, QU, xV, xW, QV, QW, QX, xX, xY, QY, QZ int32
	var Q0, xZ, x0, Q1, Q2, Q3, gL, fl, Q4, Q5, Q6, Q7, bO, Q8, Q9, iD int32
	var x1, x2, x3, x4, x5, x6, x7, d2, x8, x9, ya, yb, yc, yd, Ra, Rb int32
	var Rc, ye, yf, b7, yg, yh, Rd, Re, Rf, gM, fm, Rg, Rh, Ri, Rj, b8 int32
	var Rk, fn, yi, yj, Rl, Rm, Rn, yk, yl, d3, ym, yn, Ro, Rp, Rq, yo int32
	var yp, yq, yr, fo, cY, iE, iF, iG, ys, yt, yu, yv, ao, ap, aq, ar int32
	var iH, fp, yw, fq, fr, yx, fs, yy, yz, ft, yA, fu, yB, yC, yD, yE int32
	var yF, yG, yH, yI, yJ, b9, ca, cb, cc, cd, ce, yK, gN, cZ, c0, c1 int32
	var iI, iJ, iK, iL, iM, yL, gO, d4, d5, d6, yM, Q, R, S, T, yN int32
	var D, E, F, y, z, iN, yO, yP, yQ, iO, gP, bP, bQ, bR, yR, be int32
	var bf, bg, bh, bi, bj, yS, yT, yU, yV, yW, yX, yY, gQ, gR, gS, yZ int32
	var bS, bT, bU, bV, y0, gT, gU, gV, y1, iP, iQ, v, w, x, y2, h int32
	var i, j, k, l, y3, iR, iS, y4, y5, y6, y7, aH, aI, aJ, aK, y8 int32
	var t, u, o, p, q, r, d7, d8, d9, ea, eb, gW, gX, gY, gZ, g0 int32
	var g1, y9, aL, aM, aN, g2, g3, g4, za, zb, zc, zd, ze, iT, iU, iV int32
	var iW, iX, iY, zf, ad, U, ae, af, ag, ah, ai, aj, zg, zh, iZ, i0 int32
	var i1, i2, i3, i4, i5, as, at, au, av, aw, ax, ay, zi, zj, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, zk, zl, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, zm, zn, fR, fS, fT, fU, cf, cg, ch, ci int32
	var zo, zp, c2, c3, c4, zq, zr, zs, zt, zu, Rr, Rs, Rt, i6, i7, zv int32
	var zw, zx, zy, zz, d, e, Ru, zA, Rv, Rw, i8, zB, g5, Rx, zC, zD int32
	var Ry, Rz, RA, RB, RC, RD, zE, i9 int32
	var RE, RF, RG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zO, EI, E6, Fu, Gc, Gp, GC, GY, He, Hu, HK, HT, H7, Ik, IG, IT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I6, Jm, JM, Ke, Kz, KU, Ld, LF, Md, MD, M5, Nx, NX, On, OD, OM
	_, _, _, _, _ = Qb, Qx, QG, Q8, Rk
	zF = m.G0
	c = zF - 256
	m.G0 = c
	zG = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[2])))
	if ja == 0 {
		goto dN
	}
	if ja != l0 {
		goto dO
	}
	i9 = 0
aw:
	m.G0 = c + 256
	return i9
dN:
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jb + 1
dP:
	jc = m.G1
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[2]))) = l0
	fV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[3]))) = fV
	g6 = 0
	if fV != 0 {
		goto dQ
	}
	d = g6
	e = 1
a:
	Ru = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[2])))
	if zA == 0 {
		goto dR
	}
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[3])))
	if d^1|base.B2i32(Rw == 0) != 0 {
		g5 = zA
		goto dS
	}
	i8 = m.G1
	Fn6553(m, i8+92265, e, i8+2799)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[2])))
	if zB == 0 {
		goto r
	}
	g5 = zB
dS:
	Rx = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[2]))) = 0
	zC = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < zC {
		goto r
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = zD
	if zD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
r:
	RC = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[2])))
	if RD != 0 {
		goto dT
	}
	zE = -1
dU:
	i9 = zE
	goto aw
dO:
	zH = m.G1
	zI = m.G6
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	m.Env.PyErr_SetString(m, zJ, zH+124188)
	a = m.M
	i9 = -1
	goto aw
dQ:
	jd = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < jd {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = jd + 1
dV:
	je = m.G1
	jf = m.Env.PyImport_AddModuleRef(m, je+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[4]))) = jf
	if jf == 0 {
		d = g6
		e = 1
		goto a
	}
	jg = m.G1
	jh = m.Env.PyImport_AddModuleRef(m, jg+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[5]))) = jh
	if jh == 0 {
		d = g6
		e = 1
		goto a
	}
	ji = 0
	g7 = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[2])))
	zL = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[4])))
	zM = m.Env.PyObject_SetAttrString(m, zK, g7+106005, zL)
	a = m.M
	if !(ji <= zM) {
		d = ji
		e = 1
		goto a
	}
	zN = m.G7
	g8 = *(*int32)(unsafe.Add(a, uint32(zN)))
	if g8&-65536 == 51314688 {
		goto dW
	}
	jj = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(g8) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(g8)>>(uint(jj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g9 + 92270
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g9 + 61814
	jk = c + 48
	zO = m.Env.PyOS_snprintf(m, jk, int32(200), g9+92658, c+jj)
	a = m.M
	jl = 1
	ha = 0
	zP = m.Env.PyErr_WarnEx(m, ha, jk, jl)
	a = m.M
	if zP < ha {
		d = ha
		e = jl
		goto a
	}
dW:
	jm = 0
	zQ = m.G1
	jn = m.Env.PyTuple_New(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[6]))) = jn
	if jn == 0 {
		d = jm
		e = 1
		goto a
	}
	jo = 0
	jp = m.G1
	jq = m.Env.PyBytes_FromStringAndSize(m, jp+125401, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[7]))) = jq
	if jq == 0 {
		d = jo
		e = 1
		goto a
	}
	jr = 0
	js = m.G1
	jt = m.Env.PyUnicode_FromStringAndSize(m, js+125401, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[8]))) = jt
	if jt == 0 {
		d = jr
		e = 1
		goto a
	}
	hb = 0
	ak = m.Env.PyBytes_FromStringAndSize(m, hb, int32(6581))
	a = m.M
	if ak == hb {
		d = hb
		e = 1
		goto a
	}
	ec = ak + 16
	ju = 0
	jv = ju
	hc = ju
dX:
	zR = m.G1
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(zR+391264+hc))))
	c5 = jv
	fW = zS | 65280
	cj = hc + 1
dY:
	if fW&1 == 0 {
		goto dZ
	}
	zT = m.G1
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(zT+391264+cj))))
	*(*uint8)(unsafe.Add(a, uint32(ec+c5))) = uint8(zU)
	jw = 1
	fY = c5 + jw
	fZ = cj + jw
d0:
	if 6581 <= uint32(fY) {
		goto d1
	}
	if fW&512 == 0 {
		jv = fY
		hc = fZ
		goto dX
	}
	c5 = fY
	fW = int32(uint32(fW) >> 1)
	cj = fZ
	goto dY
d1:
	if fZ != 3702 {
		goto d2
	}
	hh = 0
	hi = hh
	f0 = hh
	hj = hh
d3:
	zY = m.G1
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(zY+389952+f0))))
	jA = zZ & 1023
	jB = 0
	f1 = m.Env.PyUnicode_DecodeUTF8(m, ec+hi, jA, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f1
	if f1 == jB {
		f2 = f1
		goto ax
	}
	if uint32(hj) < 49 {
		f2 = f1
		goto ax
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f2 = z0
ax:
	if f2 != 0 {
		goto d4
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jC {
		goto ay
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jD
	if jD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ay:
	zz = 1
d5:
	d = 0
	e = zz
	goto a
dZ:
	jx = cj + 2
	zV = m.G1
	jy = zV + 391264 + cj
	jz = int32(*(*int8)(unsafe.Add(a, uint32(jy))))
	hd = jz & 255
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(jy+1))))
	if jz <= -1 {
		goto d6
	}
	he = jx
	fX = ed
	hf = hd
az:
	hg = fX + 3
	if hg == 0 {
		goto d7
	}
	base.MemoryCopy(m, ec+c5, ec+(c5-(hf+fX))+-3, hg)
d7:
	fY = hg + c5
	fZ = he
	goto d0
d6:
	if !(base.I32_extend8_s(ed) < 0) {
		he = jx
		fX = ed & 31
		hf = ed<<2&384 + hd
		goto az
	}
	zW = m.G1
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(zW+391264+cj+2))))
	he = cj + 3
	fX = zX
	hf = ed<<7&16256 + hd
	goto az
aA:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = zx
	e = zy
	goto a
d2:
	Rr = m.G1
	Rs = m.G6
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	m.Env.PyErr_SetString(m, Rt, Rr+90949)
	a = m.M
	i6 = 1
	i7 = 0
	zv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zv {
		d = i7
		e = i6
		goto a
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zw
	if zw != 0 {
		d = i7
		e = i6
		goto a
	}
	zx = i7
	zy = i6
	goto aA
d8:
	hk = jE
	f3 = -152
d9:
	jG = m.G1
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(jG+391104+f3+152))))
	jH = z2 & 127
	jI = m.Env.PyBytes_FromStringAndSize(m, ec+hk, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG+962772+f3+1716))) = jI
	if jI != 0 {
		goto ea
	}
	hl = 1
	hm = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jJ {
		d = hm
		e = hl
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jK
	if jK == 0 {
		zx = hm
		zy = hl
		goto aA
	}
	d = hm
	e = hl
	goto a
d4:
	z1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(z1+962772+f0+416))) = f2
	jE = hi + jA
	jF = hj + 1
	if jF != 287 {
		hi = jE
		f0 = f0 + 4
		hj = jF
		goto d3
	}
	goto d8
eb:
	jM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jM {
		goto aB
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jN
	if jN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	hn = 416
ec:
	jO = 1
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3+962772+hn)))
	z5 = m.Env.PyObject_Hash(m, z4)
	a = m.M
	if z5 == -1 {
		zz = jO
		goto d5
	}
	jP = hn + 4
	if jP != 1716 {
		hn = jP
		goto ec
	}
	ck = 0
	z6 = m.G1
	jQ = m.Env.PyLong_FromLong(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[9]))) = jQ
	if jQ == ck {
		d = ck
		e = jO
		goto a
	}
	ee = 1
	z7 = m.G1
	jR = m.Env.PyLong_FromLong(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[10]))) = jR
	if jR == 0 {
		d = ck
		e = ee
		goto a
	}
	z8 = m.G1
	jS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[11]))) = jS
	if jS == 0 {
		d = ck
		e = ee
		goto a
	}
	z9 = m.G1
	jT = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[12]))) = jT
	if jT == 0 {
		d = ck
		e = ee
		goto a
	}
	Aa = m.G1
	jU = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[13]))) = jU
	if jU == 0 {
		d = ck
		e = ee
		goto a
	}
	Ab = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = Ab
	jV = 1
	ef = m.Env.PyTuple_Pack(m, jV, c)
	a = m.M
	if ef == 0 {
		goto ed
	}
	jW = m.G1
	jX = Fn6524(m, 0, jW+774800, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[14]))) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jY {
		ho = jX
		goto ee
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jZ
	if jZ != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ef:
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[14])))
	ho = Ad
ee:
	if ho != 0 {
		j0 = ho
		goto aC
	}
ed:
	Ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ae == 0 {
		goto eg
	}
	d = jV
	e = 1
	goto a
ea:
	jL = f3 + 4
	if jL != 0 {
		hk = hk + jH
		f3 = jL
		goto d9
	}
	goto eb
aC:
	j1 = m.G1
	j2 = 0
	j3 = Fn6524(m, j0, j1+774888, j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[15]))) = j3
	if j3 == j2 {
		goto eh
	}
	j4 = m.G1
	j5 = 0
	j6 = Fn6524(m, j5, j4+774908, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[16]))) = j6
	if j6 != 0 {
		goto ei
	}
eh:
	Ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ah != 0 {
		goto c
	}
ei:
	Ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ai != 0 {
		goto c
	}
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj != 0 {
		goto c
	}
	Ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ak != 0 {
		goto c
	}
	j7 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if j7 == 0 {
		goto G
	}
	Al = m.G1
	eg = m.Env.PyUnicode_FromStringAndSize(m, Al+114226, int32(9))
	a = m.M
	if eg == 0 {
		goto G
	}
	eh = m.Env.PyObject_GetItem(m, j7, eg)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < j8 {
		goto aD
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = j9
	if j9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aD:
	if eh == 0 {
		goto G
	}
	ka = m.Env.PyObject_IsTrue(m, eh)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < kb {
		goto aE
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = kc
	if kc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aE:
	if ka == -1 {
		goto G
	}
	Am = m.G1
	*(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[17]))) = ka
ej:
	hp = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[14])))
	ke = Fn6524(m, Ap, hp+775488, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[18]))) = ke
	if ke != 0 {
		goto ek
	}
	Aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aq != 0 {
		goto c
	}
ek:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[19])))
	if As == 0 {
		goto el
	}
	hq = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[2])))
	Au = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[20])))
	Av = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[21])))
	Aw = m.Env.PyObject_SetAttr(m, At, Au, Av)
	a = m.M
	if Aw < 0 {
		goto c
	}
el:
	hr = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hr == 0 {
		goto c
	}
	Ax = m.G1
	Ay = m.Env.PyDict_GetItemString(m, hr, Ax+92270)
	a = m.M
	if Ay != 0 {
		goto em
	}
	kf = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[2])))
	AA = m.Env.PyDict_SetItemString(m, hr, kf+92270, Az)
	a = m.M
	if AA < 0 {
		goto c
	}
em:
	AB = Fn6525(m)
	a = m.M
	if AB < 0 {
		goto c
	}
	AC = Fn6526(m)
	a = m.M
	if AC < 0 {
		goto c
	}
	AD = Fn6527(m)
	a = m.M
	if AD < 0 {
		goto c
	}
	AE = Fn6528(m)
	a = m.M
	if AE < 0 {
		goto c
	}
	AF = Fn6529(m)
	a = m.M
	if AF < 0 {
		goto c
	}
	AG = Fn6530(m)
	a = m.M
	if AG < 0 {
		goto c
	}
	AH = Fn6531(m)
	a = m.M
	if AH < 0 {
		goto c
	}
	AI = Fn6532(m)
	a = m.M
	if AI < 0 {
		goto c
	}
	AJ = Fn6533(m)
	a = m.M
	if AJ < 0 {
		goto c
	}
	AK = Fn6534(m)
	a = m.M
	if AK < 0 {
		goto c
	}
	AL = Fn6535(m)
	a = m.M
	if AL < 0 {
		goto c
	}
	AM = Fn6536(m)
	a = m.M
	if AM < 0 {
		goto c
	}
	AN = Fn6537(m)
	a = m.M
	if AN < 0 {
		goto c
	}
	AO = Fn6538(m)
	a = m.M
	if AO < 0 {
		goto c
	}
	AP = Fn6539(m)
	a = m.M
	if AP < 0 {
		goto c
	}
	AQ = Fn6540(m)
	a = m.M
	if AQ < 0 {
		goto c
	}
	AR = Fn6541(m)
	a = m.M
	if AR < 0 {
		goto c
	}
	cl = 1
	hs = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[3])))
	AT = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[22])))
	AU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[23])))
	AV = m.Env.PyDict_SetItem(m, AS, AT, AU)
	a = m.M
	if 0 <= AV {
		goto en
	}
	d = cl
	e = 3
	goto a
eg:
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[14])))
	j0 = Ag
	goto aC
c:
	zu = 1
	d = zu
	e = zu
	goto a
G:
	kd = 1
	An = m.G1
	*(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[17]))) = kd
	Ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ao == 0 {
		goto ej
	}
	d = kd
	e = 1
	goto a
en:
	ei = 0
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[24])))
	c6 = Fn6542(m, AX, ei, ei, ei, ei)
	a = m.M
	if c6 == 0 {
		d = cl
		e = 12
		goto a
	}
	kg = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[3])))
	AZ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[24])))
	A0 = m.Env.PyDict_SetItem(m, AY, AZ, c6)
	a = m.M
	if 0 <= A0 {
		goto eo
	}
	g2 = 12
	g3 = c6
	g4 = ei
M:
	za = g2
	zb = g3
	zc = g4
	zd = 0
ep:
	ze = 0
	iT = za
	iU = zb
	iV = zc
	iW = zd
	iX = ze
	iY = ze
aF:
	zf = 0
	ad = iT
	U = iU
	ae = zf
	af = iV
	ag = iW
	ah = iX
	ai = iY
	aj = zf
j:
	zg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < zg {
		goto aG
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = zh
	if zh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	iZ = ad
	i0 = ah
	i1 = ae
	i2 = ai
	i3 = af
	i4 = aj
	i5 = ag
eq:
	if i1 == 0 {
		fv = iZ
		fw = i0
		fx = i2
		fy = i3
		fz = i4
		fA = i5
		goto N
	}
	as = iZ
	at = i0
	au = i1
	av = i2
	aw = i3
	ax = i4
	ay = i5
n:
	zi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zi {
		fv = as
		fw = at
		fx = av
		fy = aw
		fz = ax
		fA = ay
		goto N
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zj
	if zj != 0 {
		fv = as
		fw = at
		fx = av
		fy = aw
		fz = ax
		fA = ay
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	fv = as
	fw = at
	fx = av
	fy = aw
	fz = ax
	fA = ay
N:
	if fz == 0 {
		fH = fv
		fI = fw
		fJ = fx
		fK = fy
		fL = fA
		goto O
	}
	fB = fv
	fC = fw
	fD = fx
	fE = fy
	fF = fz
	fG = fA
aH:
	zk = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < zk {
		fH = fB
		fI = fC
		fJ = fD
		fK = fE
		fL = fG
		goto O
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = zl
	if zl != 0 {
		fH = fB
		fI = fC
		fJ = fD
		fK = fE
		fL = fG
		goto O
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	fH = fB
	fI = fC
	fJ = fD
	fK = fE
	fL = fG
O:
	if fJ == 0 {
		fR = fH
		fS = fI
		fT = fK
		fU = fL
		goto P
	}
	fM = fH
	fN = fI
	fO = fJ
	fP = fK
	fQ = fL
aI:
	zm = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < zm {
		fR = fM
		fS = fN
		fT = fP
		fU = fQ
		goto P
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = zn
	if zn != 0 {
		fR = fM
		fS = fN
		fT = fP
		fU = fQ
		goto P
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	fR = fM
	fS = fN
	fT = fP
	fU = fQ
P:
	if fS == 0 {
		c2 = fR
		c3 = fT
		c4 = fU
		goto Q
	}
	cf = fR
	cg = fS
	ch = fT
	ci = fU
x:
	zo = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < zo {
		c2 = cf
		c3 = ch
		c4 = ci
		goto Q
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = zp
	if zp != 0 {
		c2 = cf
		c3 = ch
		c4 = ci
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	c2 = cf
	c3 = ch
	c4 = ci
Q:
	if c4 == 0 {
		goto R
	}
	zq = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < zq {
		goto R
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = zr
	if zr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
R:
	if c3 == 0 {
		d = cl
		e = c2
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < zs {
		d = cl
		e = c2
		goto a
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = zt
	if zt != 0 {
		d = cl
		e = c2
		goto a
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	d = cl
	e = c2
	goto a
eo:
	kh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kh {
		goto aJ
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ki
	if ki != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aJ:
	ej = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A1
	A2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A2
	A3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A3
	A4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A4
	ht = 0
	A5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[29])))
	K = Fn6542(m, A5, c+48, 4, ht, ht)
	a = m.M
	if K == 0 {
		d = cl
		e = 13
		goto a
	}
	f4 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[28])))
	kk = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[27])))
	kl = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[26])))
	bW = 13
	km = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[25])))
	c7 = Fn6543(m, K, km)
	a = m.M
	if c7 == 0 {
		aL = bW
		aM = K
		aN = ht
		goto l
	}
	kn = 0
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[3])))
	A8 = m.Env.PyDict_SetItem(m, A7, km, c7)
	a = m.M
	if A8 < kn {
		o = bW
		p = K
		q = c7
		r = kn
		goto d
	}
	ko = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ko {
		goto aK
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kp
	if kp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aK:
	c8 = Fn6543(m, K, kl)
	a = m.M
	if c8 == 0 {
		t = bW
		u = K
		goto e
	}
	kq = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[3])))
	Bb = m.Env.PyDict_SetItem(m, Ba, kl, c8)
	a = m.M
	if Bb < kq {
		o = bW
		p = K
		q = c8
		r = kq
		goto d
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kr {
		goto aL
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ks
	if ks != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aL:
	c9 = Fn6543(m, K, kk)
	a = m.M
	if c9 == 0 {
		t = bW
		u = K
		goto e
	}
	kt = 0
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[3])))
	Be = m.Env.PyDict_SetItem(m, Bd, kk, c9)
	a = m.M
	if Be < kt {
		o = bW
		p = K
		q = c9
		r = kt
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ku {
		goto aM
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kv
	if kv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aM:
	da = Fn6543(m, K, kj)
	a = m.M
	if da == 0 {
		t = bW
		u = K
		goto e
	}
	kw = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[3])))
	Bh = m.Env.PyDict_SetItem(m, Bg, kj, da)
	a = m.M
	if Bh < kw {
		Q = bW
		R = K
		S = da
		T = kw
		goto i
	}
	kx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kx {
		goto aN
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ky
	if ky != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aN:
	kz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kz {
		goto aO
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kA
	if kA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	kB = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Bi
	hu = 0
	Bj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[31])))
	cm = Fn6542(m, Bj, c+48, 1, hu, hu)
	a = m.M
	if cm != 0 {
		goto er
	}
	d = 1
	e = 14
	goto a
l:
	za = aL
	zb = aM
	zc = 0
	zd = aN
	goto ep
H:
	y9 = 0
	ad = gW
	U = gX
	ae = gY
	af = gZ
	ag = g0
	ah = g1
	ai = y9
	aj = y9
	goto j
v:
	gW = d7
	gX = d8
	gY = d9
	gZ = ea
	g0 = eb
	g1 = 0
	goto H
d:
	d7 = o
	d8 = p
	d9 = q
	ea = 0
	eb = r
	goto v
e:
	g2 = t
	g3 = u
	g4 = 0
	goto M
m:
	y8 = 0
	gW = aH
	gX = aI
	gY = aJ
	gZ = y8
	g0 = y8
	g1 = aK
	goto H
aP:
	d7 = y4
	d8 = y5
	d9 = y6
	ea = y7
	eb = 0
	goto v
S:
	y4 = 46
	y5 = iR
	y6 = a1
	y7 = iS
	goto aP
b:
	y3 = 0
	as = h
	at = i
	au = j
	av = k
	aw = y3
	ax = l
	ay = y3
	goto n
f:
	y2 = 0
	h = v
	i = y2
	j = w
	k = y2
	l = x
	goto b
aQ:
	v = 46
	w = a1
	x = 0
	goto f
T:
	y4 = 48
	y5 = iP
	y6 = a2
	y7 = iQ
	goto aP
aR:
	v = 48
	w = a2
	x = 0
	goto f
I:
	y1 = 0
	fM = gT
	fN = gU
	fO = gV
	fP = y1
	fQ = y1
	goto aI
aS:
	y0 = 0
	fM = 68
	fN = y0
	fO = aa
	fP = y0
	fQ = ox
	goto aI
p:
	h = bS
	i = 0
	j = bT
	k = bU
	l = bV
	goto b
J:
	yZ = 0
	ad = gQ
	U = gR
	ae = g
	af = yZ
	ag = yZ
	ah = gS
	ai = n
	aj = s
	goto j
aT:
	h = 124
	i = 0
	j = g
	k = n
	l = s
	goto b
aU:
	ad = yS
	U = yT
	ae = yU
	af = yV
	ag = yW
	ah = 0
	ai = yY
	aj = yX
	goto j
o:
	yS = be
	yT = bf
	yU = bg
	yV = 0
	yW = bh
	yX = bi
	yY = bj
	goto aU
aV:
	h = yR
	i = 0
	j = g
	k = n
	l = s
	goto b
q:
	as = bP
	at = bQ
	au = g
	av = n
	aw = 0
	ax = s
	ay = bR
	goto n
U:
	gP = 0
	ad = iO
	U = B
	ae = I
	af = gP
	ag = gP
	ah = gP
	ai = ab
	aj = gP
	goto j
aW:
	yQ = 0
	ad = h1
	U = B
	ae = I
	af = yQ
	ag = yP
	ah = yQ
	ai = ab
	aj = b0
	goto j
V:
	yO = 0
	ad = h2
	U = B
	ae = I
	af = yO
	ag = iN
	ah = bu
	ai = ab
	aj = yO
	goto j
g:
	v = y
	w = z
	x = 0
	goto f
h:
	h = D
	i = E
	j = b
	k = F
	l = 0
	goto b
i:
	yN = 0
	gW = Q
	gX = R
	gY = S
	gZ = yN
	g0 = yN
	g1 = T
	goto H
er:
	kC = 14
	Bk = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[30])))
	db = Fn6543(m, cm, kD)
	a = m.M
	if db == 0 {
		aL = kC
		aM = cm
		aN = hu
		goto l
	}
	kE = 0
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[3])))
	Bn = m.Env.PyDict_SetItem(m, Bm, kD, db)
	a = m.M
	if Bn < kE {
		Q = kC
		R = cm
		S = db
		T = kE
		goto i
	}
	kF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kF {
		goto aX
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kG
	if kG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aX:
	kH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kH {
		goto aY
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kI
	if kI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aY:
	hv = m.G1
	RE = *(*int64)(unsafe.Add(a, uint32(hv)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = RE
	Bo = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Bo
	hw = 0
	Bp = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[34])))
	al = Fn6542(m, Bp, c+48, 3, hw, hw)
	a = m.M
	if al == 0 {
		d = 1
		e = 15
		goto a
	}
	hx = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[33])))
	kK = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[35])))
	dc = 15
	kL = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[32])))
	dd = Fn6543(m, al, kL)
	a = m.M
	if dd == 0 {
		aL = dc
		aM = al
		aN = hw
		goto l
	}
	kM = 0
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[3])))
	Bs = m.Env.PyDict_SetItem(m, Br, kL, dd)
	a = m.M
	if Bs < kM {
		o = dc
		p = al
		q = dd
		r = kM
		goto d
	}
	kN = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < kN {
		goto aZ
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kO
	if kO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aZ:
	de = Fn6543(m, al, kK)
	a = m.M
	if de == 0 {
		t = dc
		u = al
		goto e
	}
	kP = 0
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[3])))
	Bv = m.Env.PyDict_SetItem(m, Bu, kK, de)
	a = m.M
	if Bv < kP {
		o = dc
		p = al
		q = de
		r = kP
		goto d
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kQ {
		goto a0
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kR
	if kR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a0:
	df = Fn6543(m, al, kJ)
	a = m.M
	if df == 0 {
		t = dc
		u = al
		goto e
	}
	kS = 0
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[3])))
	By = m.Env.PyDict_SetItem(m, Bx, kJ, df)
	a = m.M
	if By < kS {
		Q = dc
		R = al
		S = df
		T = kS
		goto i
	}
	kT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kT {
		goto a1
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kU
	if kU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a1:
	kV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kV {
		goto a2
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kW
	if kW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	kX = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Bz
	hy = 0
	BA = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[37])))
	cn = Fn6542(m, BA, c+48, 1, hy, hy)
	a = m.M
	if cn == 0 {
		d = 1
		e = 20
		goto a
	}
	kY = 20
	BB = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[36])))
	dg = Fn6543(m, cn, kZ)
	a = m.M
	if dg == 0 {
		aL = kY
		aM = cn
		aN = hy
		goto l
	}
	k0 = 0
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[3])))
	BE = m.Env.PyDict_SetItem(m, BD, kZ, dg)
	a = m.M
	if BE < k0 {
		Q = kY
		R = cn
		S = dg
		T = k0
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k1 {
		goto a3
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k2
	if k2 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a3:
	k3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k3 {
		goto a4
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k4
	if k4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a4:
	hz = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = BG
	hA = 0
	BH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[40])))
	aV = Fn6542(m, BH, c+48, 2, hA, hA)
	a = m.M
	if aV == 0 {
		d = 1
		e = 21
		goto a
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[39])))
	f5 = 21
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[38])))
	dh = Fn6543(m, aV, k7)
	a = m.M
	if dh == 0 {
		aL = f5
		aM = aV
		aN = hA
		goto l
	}
	k8 = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[3])))
	BK = m.Env.PyDict_SetItem(m, BJ, k7, dh)
	a = m.M
	if BK < k8 {
		o = f5
		p = aV
		q = dh
		r = k8
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k9 {
		goto a5
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = la
	if la != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a5:
	di = Fn6543(m, aV, k6)
	a = m.M
	if di == 0 {
		t = f5
		u = aV
		goto e
	}
	lb = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[3])))
	BN = m.Env.PyDict_SetItem(m, BM, k6, di)
	a = m.M
	if BN < lb {
		Q = f5
		R = aV
		S = di
		T = lb
		goto i
	}
	lc = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lc {
		goto a6
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ld
	if ld != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a6:
	le = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < le {
		goto a7
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lf
	if lf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a7:
	lg = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = BO
	hB = 0
	BP = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[42])))
	co = Fn6542(m, BP, c+48, 1, hB, hB)
	a = m.M
	if co == 0 {
		d = 1
		e = 22
		goto a
	}
	lh = 22
	BQ = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[41])))
	dj = Fn6543(m, co, li)
	a = m.M
	if dj == 0 {
		aL = lh
		aM = co
		aN = hB
		goto l
	}
	lj = 0
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[3])))
	BT = m.Env.PyDict_SetItem(m, BS, li, dj)
	a = m.M
	if BT < lj {
		Q = lh
		R = co
		S = dj
		T = lj
		goto i
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lk {
		goto a8
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ll
	if ll != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a8:
	lm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lm {
		goto a9
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ln
	if ln != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a9:
	lo = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = BU
	hC = 0
	BV = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[44])))
	cp = Fn6542(m, BV, c+48, 1, hC, hC)
	a = m.M
	if cp == 0 {
		d = 1
		e = 23
		goto a
	}
	lp = 23
	BW = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[43])))
	dk = Fn6543(m, cp, lq)
	a = m.M
	if dk == 0 {
		aL = lp
		aM = cp
		aN = hC
		goto l
	}
	lr = 0
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[3])))
	BZ = m.Env.PyDict_SetItem(m, BY, lq, dk)
	a = m.M
	if BZ < lr {
		Q = lp
		R = cp
		S = dk
		T = lr
		goto i
	}
	ls = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ls {
		goto ba
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lt
	if lt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ba:
	lu = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lu {
		goto bb
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lv
	if lv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bb:
	ek = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B1
	B2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B3
	hD = 0
	B4 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[49])))
	L = Fn6542(m, B4, c+48, 4, hD, hD)
	a = m.M
	if L == 0 {
		d = 1
		e = 24
		goto a
	}
	f6 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[48])))
	lx = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[47])))
	ly = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[46])))
	bX = 24
	lz = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[45])))
	dl = Fn6543(m, L, lz)
	a = m.M
	if dl == 0 {
		aL = bX
		aM = L
		aN = hD
		goto l
	}
	lA = 0
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[3])))
	B7 = m.Env.PyDict_SetItem(m, B6, lz, dl)
	a = m.M
	if B7 < lA {
		o = bX
		p = L
		q = dl
		r = lA
		goto d
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lB {
		goto bc
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lC
	if lC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bc:
	dm = Fn6543(m, L, ly)
	a = m.M
	if dm == 0 {
		t = bX
		u = L
		goto e
	}
	lD = 0
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[3])))
	Ca = m.Env.PyDict_SetItem(m, B9, ly, dm)
	a = m.M
	if Ca < lD {
		o = bX
		p = L
		q = dm
		r = lD
		goto d
	}
	lE = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lE {
		goto bd
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lF
	if lF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bd:
	dn = Fn6543(m, L, lx)
	a = m.M
	if dn == 0 {
		t = bX
		u = L
		goto e
	}
	lG = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[3])))
	Cd = m.Env.PyDict_SetItem(m, Cc, lx, dn)
	a = m.M
	if Cd < lG {
		o = bX
		p = L
		q = dn
		r = lG
		goto d
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lH {
		goto be
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lI
	if lI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
be:
	do = Fn6543(m, L, lw)
	a = m.M
	if do == 0 {
		t = bX
		u = L
		goto e
	}
	lJ = 0
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[3])))
	Cg = m.Env.PyDict_SetItem(m, Cf, lw, do)
	a = m.M
	if Cg < lJ {
		Q = bX
		R = L
		S = do
		T = lJ
		goto i
	}
	lK = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lK {
		goto bf
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lL
	if lL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bf:
	lM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lM {
		goto bg
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lN
	if lN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bg:
	lO = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Ch
	hE = 0
	Ci = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[51])))
	cq = Fn6542(m, Ci, c+48, 1, hE, hE)
	a = m.M
	if cq == 0 {
		d = 1
		e = 25
		goto a
	}
	lP = 25
	Cj = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[50])))
	dp = Fn6543(m, cq, lQ)
	a = m.M
	if dp == 0 {
		aL = lP
		aM = cq
		aN = hE
		goto l
	}
	lR = 0
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[3])))
	Cm = m.Env.PyDict_SetItem(m, Cl, lQ, dp)
	a = m.M
	if Cm < lR {
		Q = lP
		R = cq
		S = dp
		T = lR
		goto i
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lS {
		goto bh
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lT
	if lT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bh:
	lU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lU {
		goto bi
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lV
	if lV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bi:
	dq = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Cn
	Co = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Co
	Cp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Cp
	Cq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Cq
	Cr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Cr
	hF = 0
	Cs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[57])))
	A = Fn6542(m, Cs, c+48, 5, hF, hF)
	a = m.M
	if A == 0 {
		d = 1
		e = 26
		goto a
	}
	el = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[56])))
	lX = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[55])))
	lY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[54])))
	lZ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
	aW = 26
	l1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[52])))
	dr = Fn6543(m, A, l1)
	a = m.M
	if dr == 0 {
		aL = aW
		aM = A
		aN = hF
		goto l
	}
	l2 = 0
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[3])))
	Cv = m.Env.PyDict_SetItem(m, Cu, l1, dr)
	a = m.M
	if Cv < l2 {
		o = aW
		p = A
		q = dr
		r = l2
		goto d
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < l3 {
		goto bj
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l4
	if l4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bj:
	ds = Fn6543(m, A, lZ)
	a = m.M
	if ds == 0 {
		t = aW
		u = A
		goto e
	}
	l5 = 0
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[3])))
	Cy = m.Env.PyDict_SetItem(m, Cx, lZ, ds)
	a = m.M
	if Cy < l5 {
		o = aW
		p = A
		q = ds
		r = l5
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < l6 {
		goto bk
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = l7
	if l7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bk:
	dt = Fn6543(m, A, lY)
	a = m.M
	if dt == 0 {
		t = aW
		u = A
		goto e
	}
	l8 = 0
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[3])))
	CB = m.Env.PyDict_SetItem(m, CA, lY, dt)
	a = m.M
	if CB < l8 {
		o = aW
		p = A
		q = dt
		r = l8
		goto d
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < l9 {
		goto bl
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ma
	if ma != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bl:
	du = Fn6543(m, A, lX)
	a = m.M
	if du == 0 {
		t = aW
		u = A
		goto e
	}
	mb = 0
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[3])))
	CE = m.Env.PyDict_SetItem(m, CD, lX, du)
	a = m.M
	if CE < mb {
		o = aW
		p = A
		q = du
		r = mb
		goto d
	}
	mc = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mc {
		goto bm
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = md
	if md != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bm:
	dv = Fn6543(m, A, lW)
	a = m.M
	if dv == 0 {
		t = aW
		u = A
		goto e
	}
	me = 0
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[3])))
	CH = m.Env.PyDict_SetItem(m, CG, lW, dv)
	a = m.M
	if CH < me {
		Q = aW
		R = A
		S = dv
		T = me
		goto i
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mf {
		goto bn
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mg
	if mg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bn:
	mh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mh {
		goto bo
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mi
	if mi != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bo:
	f7 = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = CJ
	CK = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[60])))
	CL = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[61])))
	aX = Fn6542(m, CK, c+48, 2, CL, 1)
	a = m.M
	if aX == 0 {
		d = 1
		e = 34
		goto a
	}
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[59])))
	f8 = 34
	ml = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[58])))
	dw = Fn6543(m, aX, ml)
	a = m.M
	if dw == 0 {
		t = f8
		u = aX
		goto e
	}
	mm = 0
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[3])))
	CO = m.Env.PyDict_SetItem(m, CN, ml, dw)
	a = m.M
	if CO < mm {
		o = f8
		p = aX
		q = dw
		r = mm
		goto d
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mn {
		goto bp
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mo
	if mo != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bp:
	dx = Fn6543(m, aX, mk)
	a = m.M
	if dx == 0 {
		t = f8
		u = aX
		goto e
	}
	mp = 0
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[3])))
	CR = m.Env.PyDict_SetItem(m, CQ, mk, dx)
	a = m.M
	if CR < mp {
		aH = f8
		aI = aX
		aJ = dx
		aK = mp
		goto m
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mq {
		goto bq
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mr
	if mr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bq:
	ms = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ms {
		goto br
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mt
	if mt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
br:
	hG = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = CS
	CT = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[60])))
	mu = 1
	CU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[61])))
	cr = Fn6542(m, CT, c+48, mu, CU, mu)
	a = m.M
	if cr == 0 {
		d = 1
		e = 38
		goto a
	}
	mv = 38
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[62])))
	dy = Fn6543(m, cr, CW)
	a = m.M
	if dy == 0 {
		t = mv
		u = cr
		goto e
	}
	mw = 0
	mx = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[3])))
	CY = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[63])))
	CZ = m.Env.PyDict_SetItem(m, CX, CY, dy)
	a = m.M
	if CZ < mw {
		aH = mv
		aI = cr
		aJ = dy
		aK = mw
		goto m
	}
	my = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < my {
		goto bs
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mz
	if mz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bs:
	mA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mA {
		goto bt
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mB
	if mB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bt:
	f9 = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C1
	C2 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[66])))
	C3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[67])))
	aY = Fn6542(m, C2, c+48, 2, C3, 1)
	a = m.M
	if aY == 0 {
		d = 1
		e = 39
		goto a
	}
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[65])))
	ga = 39
	mE = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[64])))
	dz = Fn6543(m, aY, mE)
	a = m.M
	if dz == 0 {
		t = ga
		u = aY
		goto e
	}
	mF = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[3])))
	C6 = m.Env.PyDict_SetItem(m, C5, mE, dz)
	a = m.M
	if C6 < mF {
		o = ga
		p = aY
		q = dz
		r = mF
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mG {
		goto bu
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mH
	if mH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bu:
	dA = Fn6543(m, aY, mD)
	a = m.M
	if dA == 0 {
		t = ga
		u = aY
		goto e
	}
	mI = 0
	C7 = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[3])))
	C9 = m.Env.PyDict_SetItem(m, C8, mD, dA)
	a = m.M
	if C9 < mI {
		aH = ga
		aI = aY
		aJ = dA
		aK = mI
		goto m
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mJ {
		goto bv
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = mK
	if mK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bv:
	mL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mL {
		goto bw
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mM
	if mM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bw:
	hH = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Da
	Db = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[69])))
	mN = 1
	Dc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[70])))
	cs = Fn6542(m, Db, c+48, mN, Dc, mN)
	a = m.M
	if cs == 0 {
		d = 1
		e = 40
		goto a
	}
	mO = 40
	Dd = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[68])))
	dB = Fn6543(m, cs, mP)
	a = m.M
	if dB == 0 {
		t = mO
		u = cs
		goto e
	}
	mQ = 0
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[3])))
	Dg = m.Env.PyDict_SetItem(m, Df, mP, dB)
	a = m.M
	if Dg < mQ {
		aH = mO
		aI = cs
		aJ = dB
		aK = mQ
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mR {
		goto bx
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mS
	if mS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bx:
	mT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mT {
		goto by
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mU
	if mU != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
by:
	gb = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Di
	Dj = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[73])))
	Dk = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[74])))
	aZ = Fn6542(m, Dj, c+48, 2, Dk, 1)
	a = m.M
	if aZ == 0 {
		d = 1
		e = 41
		goto a
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[72])))
	gc = 41
	mX = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[71])))
	dC = Fn6543(m, aZ, mX)
	a = m.M
	if dC == 0 {
		t = gc
		u = aZ
		goto e
	}
	mY = 0
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[3])))
	Dn = m.Env.PyDict_SetItem(m, Dm, mX, dC)
	a = m.M
	if Dn < mY {
		o = gc
		p = aZ
		q = dC
		r = mY
		goto d
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < mZ {
		goto bz
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = m0
	if m0 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bz:
	dD = Fn6543(m, aZ, mW)
	a = m.M
	if dD == 0 {
		t = gc
		u = aZ
		goto e
	}
	m1 = 0
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[3])))
	Dq = m.Env.PyDict_SetItem(m, Dp, mW, dD)
	a = m.M
	if Dq < m1 {
		aH = gc
		aI = aZ
		aJ = dD
		aK = m1
		goto m
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < m2 {
		goto bA
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = m3
	if m3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bA:
	m4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < m4 {
		goto bB
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = m5
	if m5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bB:
	hI = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Dr
	Ds = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[76])))
	m6 = 1
	Dt = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[77])))
	ct = Fn6542(m, Ds, c+48, m6, Dt, m6)
	a = m.M
	if ct == 0 {
		d = 1
		e = 42
		goto a
	}
	m7 = 42
	Du = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[75])))
	dE = Fn6543(m, ct, m8)
	a = m.M
	if dE == 0 {
		t = m7
		u = ct
		goto e
	}
	m9 = 0
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[3])))
	Dx = m.Env.PyDict_SetItem(m, Dw, m8, dE)
	a = m.M
	if Dx < m9 {
		aH = m7
		aI = ct
		aJ = dE
		aK = m9
		goto m
	}
	na = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < na {
		goto bC
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nb
	if nb != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bC:
	nc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nc {
		goto bD
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nd
	if nd != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bD:
	gd = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Dy
	Dz = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Dz
	DA = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[80])))
	DB = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[81])))
	a0 = Fn6542(m, DA, c+48, 2, DB, 1)
	a = m.M
	if a0 == 0 {
		d = 1
		e = 43
		goto a
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[79])))
	ge = 43
	ng = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[78])))
	dF = Fn6543(m, a0, ng)
	a = m.M
	if dF == 0 {
		t = ge
		u = a0
		goto e
	}
	nh = 0
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[3])))
	DE = m.Env.PyDict_SetItem(m, DD, ng, dF)
	a = m.M
	if DE < nh {
		o = ge
		p = a0
		q = dF
		r = nh
		goto d
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bE:
	dG = Fn6543(m, a0, nf)
	a = m.M
	if dG == 0 {
		t = ge
		u = a0
		goto e
	}
	nk = 0
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[3])))
	DH = m.Env.PyDict_SetItem(m, DG, nf, dG)
	a = m.M
	if DH < nk {
		aH = ge
		aI = a0
		aJ = dG
		aK = nk
		goto m
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nl {
		goto bF
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nm
	if nm != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bF:
	nn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nn {
		goto bG
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = no
	if no != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bG:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[24])))
	bY = Fn6544(m, DJ)
	a = m.M
	if bY == 0 {
		d = 1
		e = 45
		goto a
	}
	DK = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[82])))
	DL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(DL)+72))
	if nq == 0 {
		goto es
	}
	DM = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, bY, np)
	a = m.M
	cu = DM
et:
	if cu != 0 {
		goto eu
	}
	g2 = 45
	g3 = bY
	g4 = 0
	goto M
es:
	DN = m.Env.PyObject_GetAttr(m, bY, np)
	a = m.M
	cu = DN
	goto et
eu:
	nr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nr {
		goto bH
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ns
	if ns != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bH:
	nt = 0
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[83])))
	DQ = m.Env.PyObject_RichCompare(m, cu, DP, int32(5))
	a = m.M
	nu = Fn6545(m, DQ)
	a = m.M
	if !(nt <= nu) {
		v = 45
		w = cu
		x = nt
		goto f
	}
	nv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nv {
		goto bI
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nw
	if nw != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bI:
	if nu == 0 {
		goto ev
	}
	hJ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = DR
	RF = *(*int64)(unsafe.Add(a, uint32(hJ)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = RF
	hK = 0
	DS = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[57])))
	a1 = Fn6542(m, DS, c+48, 3, hK, hK)
	a = m.M
	if a1 != 0 {
		goto ew
	}
	d = 1
	e = 46
	goto a
y:
	n0 = 50
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[54])))
	em = Fn6544(m, Ee)
	a = m.M
	if em != 0 {
		goto ex
	}
	d = 1
	e = n0
	goto a
bJ:
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
	goto y
ev:
	hM = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D2
	RG = *(*int64)(unsafe.Add(a, uint32(hM)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = RG
	hN = 0
	D3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[86])))
	a2 = Fn6542(m, D3, c+48, 3, hN, hN)
	a = m.M
	if a2 != 0 {
		goto ey
	}
	d = 1
	e = 48
	goto a
ew:
	hL = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[87])))
	ny = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[85])))
	nz = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[84])))
	dH = Fn6543(m, a1, nz)
	a = m.M
	if dH == 0 {
		v = 46
		w = a1
		x = hK
		goto f
	}
	nA = 0
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[3])))
	DV = m.Env.PyDict_SetItem(m, DU, nz, dH)
	a = m.M
	if DV < nA {
		iR = dH
		iS = nA
		goto S
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nB {
		goto bK
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nC
	if nC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bK:
	dI = Fn6543(m, a1, ny)
	a = m.M
	if dI == 0 {
		goto aQ
	}
	nD = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[3])))
	DY = m.Env.PyDict_SetItem(m, DX, ny, dI)
	a = m.M
	if DY < nD {
		iR = dI
		iS = nD
		goto S
	}
	nE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nE {
		goto bL
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nF
	if nF != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bL:
	dJ = Fn6543(m, a1, nx)
	a = m.M
	if dJ == 0 {
		goto aQ
	}
	nG = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[3])))
	D1 = m.Env.PyDict_SetItem(m, D0, nx, dJ)
	a = m.M
	if D1 < nG {
		iR = dJ
		iS = nG
		goto S
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nH {
		goto bM
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nI
	if nI != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bM:
	nJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nJ {
		goto y
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nK
	if nK == 0 {
		nZ = a1
		goto bJ
	}
	goto y
ey:
	hO = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[87])))
	nM = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[85])))
	nN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[84])))
	dK = Fn6543(m, a2, nN)
	a = m.M
	if dK == 0 {
		v = 48
		w = a2
		x = hN
		goto f
	}
	nO = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[3])))
	D6 = m.Env.PyDict_SetItem(m, D5, nN, dK)
	a = m.M
	if D6 < nO {
		iP = dK
		iQ = nO
		goto T
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nP {
		goto bN
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nQ
	if nQ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bN:
	dL = Fn6543(m, a2, nM)
	a = m.M
	if dL == 0 {
		goto aR
	}
	nR = 0
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[3])))
	D9 = m.Env.PyDict_SetItem(m, D8, nM, dL)
	a = m.M
	if D9 < nR {
		iP = dL
		iQ = nR
		goto T
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nS {
		goto bO
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nT
	if nT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bO:
	dM = Fn6543(m, a2, nL)
	a = m.M
	if dM == 0 {
		goto aR
	}
	nU = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[3])))
	Ec = m.Env.PyDict_SetItem(m, Eb, nL, dM)
	a = m.M
	if Ec < nU {
		iP = dM
		iQ = nU
		goto T
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nV {
		goto bP
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nW
	if nW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bP:
	nX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nX {
		goto y
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nY
	if nY != 0 {
		goto y
	}
	nZ = a2
	goto bJ
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Eg
	dN = Fn6546(m, em, c+52, -2147483647)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < n1 {
		goto bQ
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = n2
	if n2 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bQ:
	if dN == 0 {
		d = 1
		e = n0
		goto a
	}
	n3 = 0
	n4 = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[3])))
	Ei = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[88])))
	Ej = m.Env.PyDict_SetItem(m, Eh, Ei, dN)
	a = m.M
	if !(n3 <= Ej) {
		v = 50
		w = dN
		x = n3
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < n5 {
		goto bR
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n6
	if n6 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bR:
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[54])))
	dO = Fn6544(m, El)
	a = m.M
	if dO == 0 {
		d = 1
		e = 51
		goto a
	}
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hP
	Em = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Em
	n7 = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = En
	cv = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[90])))
	if cv == hP {
		od = dO
		goto ez
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < n8 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = n8 + 1
eA:
	dP = m.Env.PyObject_Vectorcall(m, dO, c+52, int32(-2147483647), cv)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < n9 {
		goto bS
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = oa
	if oa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bS:
	ob = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ob {
		goto bT
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oc
	if oc != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bT:
	if dP != 0 {
		goto eB
	}
	od = 0
ez:
	it = 51
	iu = od
	iv = hP
eC:
	aT = 0
	if iu == aT {
		iZ = it
		i0 = aT
		i1 = iv
		i2 = aT
		i3 = aT
		i4 = aT
		i5 = aT
		goto eq
	}
	ad = it
	U = iu
	ae = iv
	af = aT
	ag = aT
	ah = aT
	ai = aT
	aj = aT
	goto j
w:
	yM = 0
	h = d4
	i = yM
	j = d5
	k = d6
	l = yM
	goto b
K:
	h = eX
	i = a5
	j = b
	k = gO
	l = cC
	goto b
W:
	yL = 0
	as = iI
	at = yL
	au = iJ
	av = iK
	aw = yL
	ax = iL
	ay = iM
	goto n
t:
	iI = cZ
	iJ = b
	iK = c0
	iL = 0
	iM = c1
	goto W
L:
	gW = 327
	gX = a6
	gY = b
	gZ = 0
	g0 = cF
	g1 = gN
	goto H
bU:
	h = ig
	i = az
	j = b
	k = ta
	l = ac
	goto b
s:
	yK = 0
	ad = b9
	U = ca
	ae = cb
	af = yK
	ag = yK
	ah = cc
	ai = cd
	aj = ce
	goto j
bV:
	as = tz
	at = yH
	au = b
	av = yI
	aw = cJ
	ax = yJ
	ay = 0
	goto n
bW:
	yH = tB
	yI = a7
	yJ = 0
	goto bV
bX:
	yG = 0
	ad = yB
	U = yC
	ae = b
	af = yD
	ag = yG
	ah = yE
	ai = yF
	aj = yG
	goto j
z:
	yB = 357
	yC = aA
	yD = cJ
	yE = fu
	yF = a7
	goto bX
A:
	yA = 0
	as = e7
	at = yA
	au = b
	av = ft
	aw = aB
	ax = yA
	ay = aR
	goto n
bY:
	yz = 0
	as = in
	at = a9
	au = b
	av = uj
	aw = yz
	ax = yz
	ay = b3
	goto n
B:
	yy = 0
	ad = 443
	U = aC
	ae = b
	af = yy
	ag = b3
	ah = a9
	ai = fs
	aj = yy
	goto j
bZ:
	yx = 0
	as = ip
	at = uJ
	au = b
	av = b5
	aw = ba
	ax = yx
	ay = yx
	goto n
C:
	yB = 451
	yC = aD
	yD = ba
	yE = fr
	yF = b5
	goto bX
b0:
	h = gz
	i = 0
	j = b
	k = u8
	l = bb
	goto b
D:
	h = gz
	i = fq
	j = b
	k = aE
	l = bb
	goto b
E:
	yw = 0
	as = fc
	at = aS
	au = b
	av = aF
	aw = yw
	ax = yw
	ay = fp
	goto n
X:
	h = ir
	i = 0
	j = b
	k = iH
	l = bH
	goto b
k:
	h = ao
	i = ap
	j = aq
	k = ar
	l = 0
	goto b
b1:
	as = 550
	at = ys
	au = f
	av = yt
	aw = 0
	ax = yu
	ay = yv
	goto n
Y:
	ys = iE
	yt = iF
	yu = iG
	yv = 0
	goto b1
u:
	iE = cY
	iF = an
	iG = 0
	goto Y
eD:
	PZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P0 = m.G9
	P1 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[91])))
	if PZ != P0 {
		goto eE
	}
	P2 = m.Env.PyDict_SetItem(m, f, xe, cW)
	a = m.M
	xf = P2
eF:
	xg = 0
	if xf < xg {
		ao = gG
		ap = xg
		aq = f
		ar = cW
		goto k
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < xh {
		goto b2
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = xi
	if xi != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b2:
	gI = 575
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		y = gI
		z = f
		goto g
	}
	xj = 0
	xk = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[92])))
	P5 = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[93])))
	P6 = m.Env.PyDict_SetItem(m, bJ, P4, P5)
	a = m.M
	if P6 < xj {
		ao = gI
		ap = xj
		aq = f
		ar = bJ
		goto k
	}
	gJ = 0
	fg = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[94])))
	P8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[95])))
	P9 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[3])))
	Qa = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[96])))
	bK = Fn6547(m, fg+774736, gJ, P7, gJ, P8, P9, Qa)
	a = m.M
	if bK == gJ {
		ao = gI
		ap = gJ
		aq = f
		ar = bJ
		goto k
	}
	Qb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = bJ
	fh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fh {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fh + 1
	if fh == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fh
	if fh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	Qc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qd = m.G9
	Qe = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[97])))
	if Qc != Qd {
		goto eG
	}
	Qf = m.Env.PyDict_SetItem(m, f, xl, bK)
	a = m.M
	xm = Qf
eH:
	xn = 0
	if xn <= xm {
		goto eI
	}
	h = gI
	i = bK
	j = f
	k = xn
	l = 0
	goto b
aa:
	h = iy
	i = iz
	j = iA
	k = 0
	l = iB
	goto b
eJ:
	PG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	PH = m.G9
	PI = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[98])))
	if PG != PH {
		goto eK
	}
	PJ = m.Env.PyDict_SetItem(m, f, wT, cS)
	a = m.M
	wU = PJ
eL:
	wV = 0
	if wU < wV {
		ao = wK
		ap = wV
		aq = f
		ar = cS
		goto k
	}
	wW = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wW {
		goto b3
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wX
	if wX != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
b3:
	iw = 570
	PL = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[39])))
	dZ = Fn6544(m, PM)
	a = m.M
	if dZ == 0 {
		y = iw
		z = f
		goto g
	}
	PN = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = PN
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ix
	PO = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[99])))
	if cT == ix {
		w3 = dZ
		goto eM
	}
	wY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wY {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = wY + 1
eN:
	cU = m.Env.PyObject_Vectorcall(m, dZ, c+52, int32(-2147483648), cT)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wZ {
		goto b4
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = w0
	if w0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b4:
	w1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < w1 {
		goto b5
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = w2
	if w2 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b5:
	if cU != 0 {
		goto eO
	}
	w3 = 0
eM:
	iI = iw
	iJ = f
	iK = 0
	iL = ix
	iM = w3
	goto W
eB:
	oe = 0
	of = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[3])))
	Ep = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[89])))
	Eq = m.Env.PyDict_SetItem(m, Eo, Ep, dP)
	a = m.M
	if !(oe <= Eq) {
		v = 51
		w = dP
		x = oe
		goto f
	}
	og = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < og {
		goto b6
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oh
	if oh != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
b6:
	oi = 52
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[85])))
	en = Fn6544(m, Es)
	a = m.M
	if en == 0 {
		d = 1
		e = oi
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Eu
	dQ = Fn6546(m, en, c+52, -2147483647)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < oj {
		goto b7
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ok
	if ok != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
b7:
	if dQ == 0 {
		d = 1
		e = oi
		goto a
	}
	ol = 0
	om = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[3])))
	Ew = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[100])))
	Ex = m.Env.PyDict_SetItem(m, Ev, Ew, dQ)
	a = m.M
	if !(ol <= Ex) {
		v = 52
		w = dQ
		x = ol
		goto f
	}
	on = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < on {
		goto b8
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oo
	if oo != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
b8:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = 1
		e = 55
		goto a
	}
	op = 0
	hQ = 55
	oq = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[101])))
	Ez = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[102])))
	EA = m.Env.PyDict_SetItem(m, aO, Ey, Ez)
	a = m.M
	if EA < op {
		v = hQ
		w = aO
		x = op
		goto f
	}
	or = 0
	os = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[92])))
	EC = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[78])))
	ED = m.Env.PyDict_SetItem(m, aO, EB, EC)
	a = m.M
	if ED < or {
		v = hQ
		w = aO
		x = or
		goto f
	}
	gf = 0
	eo = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[103])))
	EF = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[95])))
	EG = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[3])))
	EH = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[104])))
	bZ = Fn6547(m, eo+774288, gf, EE, gf, EF, EG, EH)
	a = m.M
	if bZ == gf {
		v = hQ
		w = aO
		x = gf
		goto f
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aO
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ep + 1
	if ep == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ab:
	ot = 0
	ou = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[3])))
	EK = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[103])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, bZ)
	a = m.M
	if !(ot <= EL) {
		gT = 55
		gU = ot
		gV = bZ
		goto I
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ov {
		goto b9
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ow
	if ow != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b9:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = 1
		e = 68
		goto a
	}
	ox = 0
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[101])))
	EO = m.G5
	EP = m.Env.PyDict_SetItem(m, aa, EN, EO)
	a = m.M
	if EP < ox {
		goto aS
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto aS
	}
	oy = 0
	eq = 68
	oz = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[105])))
	ER = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[106])))
	ES = m.Env.PyDict_SetItem(m, N, EQ, ER)
	a = m.M
	if ES < oy {
		bS = eq
		bT = N
		bU = aa
		bV = oy
		goto p
	}
	oA = 0
	oB = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[101])))
	EU = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[102])))
	EV = m.Env.PyDict_SetItem(m, N, ET, EU)
	a = m.M
	if EV < oA {
		bS = eq
		bT = N
		bU = aa
		bV = oA
		goto p
	}
	oC = 0
	oD = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[107])))
	EX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[108])))
	EY = m.Env.PyDict_SetItem(m, N, EW, EX)
	a = m.M
	if EY < oC {
		bS = eq
		bT = N
		bU = aa
		bV = oC
		goto p
	}
	oE = 0
	oF = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[92])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[89])))
	E1 = m.Env.PyDict_SetItem(m, N, EZ, E0)
	a = m.M
	if E1 < oE {
		bS = eq
		bT = N
		bU = aa
		bV = oE
		goto p
	}
	gg = 0
	er = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[62])))
	E3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[95])))
	E4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[3])))
	E5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[109])))
	bk = Fn6547(m, er+774304, gg, E2, gg, E3, E4, E5)
	a = m.M
	if bk == gg {
		bS = eq
		bT = N
		bU = aa
		bV = gg
		goto p
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+68)) = aa
	oG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oG {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = oG + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = N
	oH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oH {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = oH + 1
eQ:
	oI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oI {
		goto ca
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oJ
	if oJ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ca:
	oK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oK {
		goto cb
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oL
	if oL != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cb:
	oM = 0
	oN = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[3])))
	E8 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[62])))
	E9 = m.Env.PyDict_SetItem(m, E7, E8, bk)
	a = m.M
	if !(oM <= E9) {
		g2 = 68
		g3 = bk
		g4 = oM
		goto M
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oO {
		goto cc
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oP
	if oP != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cc:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = 1
		e = 96
		goto a
	}
	hR = 0
	cw = 96
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[101])))
	Fc = m.G5
	Fd = m.Env.PyDict_SetItem(m, V, Fb, Fc)
	a = m.M
	if Fd < hR {
		aL = cw
		aM = V
		aN = hR
		goto l
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		aL = cw
		aM = V
		aN = hR
		goto l
	}
	oQ = 0
	oR = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[105])))
	Ff = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[110])))
	Fg = m.Env.PyDict_SetItem(m, O, Fe, Ff)
	a = m.M
	if Fg < oQ {
		o = cw
		p = V
		q = O
		r = oQ
		goto d
	}
	oS = 0
	oT = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[101])))
	Fi = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[102])))
	Fj = m.Env.PyDict_SetItem(m, O, Fh, Fi)
	a = m.M
	if Fj < oS {
		o = cw
		p = V
		q = O
		r = oS
		goto d
	}
	oU = 0
	oV = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[107])))
	Fl = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[108])))
	Fm = m.Env.PyDict_SetItem(m, O, Fk, Fl)
	a = m.M
	if Fm < oU {
		o = cw
		p = V
		q = O
		r = oU
		goto d
	}
	oW = 0
	oX = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[92])))
	Fo = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[88])))
	Fp = m.Env.PyDict_SetItem(m, O, Fn, Fo)
	a = m.M
	if Fp < oW {
		o = cw
		p = V
		q = O
		r = oW
		goto d
	}
	gh = 0
	es = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[111])))
	Fr = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[95])))
	Fs = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[3])))
	Ft = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[112])))
	bl = Fn6547(m, es+774320, gh, Fq, gh, Fr, Fs, Ft)
	a = m.M
	if bl == gh {
		aH = cw
		aI = V
		aJ = O
		aK = gh
		goto m
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = V
	oY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oY {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = oY + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = O
	oZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < oZ {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = oZ + 1
eS:
	o0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < o0 {
		goto cd
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = o1
	if o1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cd:
	o2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < o2 {
		goto ce
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = o3
	if o3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ce:
	hS = 0
	o4 = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[3])))
	Fw = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[111])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, bl)
	a = m.M
	if !(hS <= Fx) {
		gT = 96
		gU = hS
		gV = bl
		goto I
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < o5 {
		goto cf
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = o6
	if o6 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cf:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[35])))
	bm = Fn6544(m, Fz)
	a = m.M
	if bm == 0 {
		d = 1
		e = 124
		goto a
	}
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[53])))
	cx = Fn6544(m, FB)
	a = m.M
	if cx == 0 {
		gT = 124
		gU = hS
		gV = bm
		goto I
	}
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[89])))
	dR = Fn6544(m, FD)
	a = m.M
	if dR == 0 {
		d4 = 124
		d5 = cx
		d6 = bm
		goto w
	}
	dS = Fn6548(m, cx, dR)
	a = m.M
	if dS == 0 {
		gi = 0
		ad = 124
		U = dR
		ae = cx
		af = gi
		ag = gi
		ah = gi
		ai = bm
		aj = gi
		goto j
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < o7 {
		goto cg
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = o8
	if o8 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cg:
	o9 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o9 {
		goto ch
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = pa
	if pa != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bm
	G = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if G == 0 {
		hT = 0
		fB = 124
		fC = hT
		fD = bm
		fE = hT
		fF = dS
		fG = hT
		goto aH
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pb {
		goto ci
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pc
	if pc != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ci:
	pd = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pd {
		goto cj
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = pe
	if pe != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cj:
	pf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pf {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = pf + 1
eT:
	gj = 124
	n = Fn6549(m, G)
	a = m.M
	if n == 0 {
		et = 0
		ad = gj
		U = G
		ae = et
		af = et
		ag = et
		ah = et
		ai = et
		aj = G
		goto j
	}
	pg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pg {
		goto ck
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ph
	if ph != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ck:
	s = Fn6550(m, n)
	a = m.M
	if s == 0 {
		hU = 0
		iT = gj
		iU = G
		iV = hU
		iW = hU
		iX = hU
		iY = n
		goto aF
	}
	pi = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[113])))
	FE = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[95])))
	g = Fn6551(m, s, n, pk, pk, FE, pi)
	a = m.M
	if g == 0 {
		hV = 0
		ad = gj
		U = G
		ae = hV
		af = hV
		ag = pi
		ah = hV
		ai = n
		aj = s
		goto j
	}
	if n == G {
		goto eU
	}
	pl = 0
	FF = m.G1
	FG = m.Env.PyDict_SetItemString(m, g, FF+106098, G)
	a = m.M
	if FG < pl {
		gQ = gj
		gR = G
		gS = pl
		goto J
	}
eU:
	pm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pm {
		goto cl
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pn
	if pn != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cl:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		goto aT
	}
	po = 0
	eu = 124
	pp = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[114])))
	FI = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[115])))
	FJ = m.Env.PyDict_SetItem(m, W, FH, FI)
	a = m.M
	if FJ < po {
		be = eu
		bf = W
		bg = g
		bh = po
		bi = s
		bj = n
		goto o
	}
	pq = 0
	pr = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[116])))
	FL = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[117])))
	FM = m.Env.PyDict_SetItem(m, W, FK, FL)
	a = m.M
	if FM < pq {
		be = eu
		bf = W
		bg = g
		bh = pq
		bi = s
		bj = n
		goto o
	}
	ps = 0
	pt = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[118])))
	FO = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[68])))
	FP = m.Env.PyDict_SetItem(m, W, FN, FO)
	a = m.M
	if FP < ps {
		be = eu
		bf = W
		bg = g
		bh = ps
		bi = s
		bj = n
		goto o
	}
	pu = 0
	pv = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[119])))
	FR = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[120])))
	FS = m.Env.PyDict_SetItem(m, W, FQ, FR)
	a = m.M
	if FS < pu {
		be = eu
		bf = W
		bg = g
		bh = pu
		bi = s
		bj = n
		goto o
	}
	FT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FU = m.G9
	FV = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[121])))
	if FT != FU {
		goto eV
	}
	FW = m.Env.PyDict_SetItem(m, g, pw, W)
	a = m.M
	px = FW
eW:
	py = 0
	if px < py {
		gQ = eu
		gR = W
		gS = py
		goto J
	}
	pz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pz {
		goto cm
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pA
	if pA != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cm:
	FY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FZ = m.G9
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[122])))
	pD = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[119])))
	if FY != FZ {
		goto eX
	}
	F0 = m.Env.PyDict_SetItem(m, g, pD, pC)
	a = m.M
	pE = F0
eY:
	hW = 0
	if hW <= pE {
		goto eZ
	}
	h = 128
	i = hW
	j = g
	k = n
	l = s
	goto b
eV:
	FX = m.Env.PyObject_SetItem(m, g, pw, W)
	a = m.M
	px = FX
	goto eW
eX:
	F1 = m.Env.PyObject_SetItem(m, g, pD, pC)
	a = m.M
	pE = F1
	goto eY
eZ:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		h = 132
		i = hW
		j = g
		k = n
		l = s
		goto b
	}
	pF = 0
	hX = 132
	pG = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[123])))
	F3 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[124])))
	F4 = m.Env.PyDict_SetItem(m, aP, F2, F3)
	a = m.M
	if F4 < pF {
		be = hX
		bf = aP
		bg = g
		bh = pF
		bi = s
		bj = n
		goto o
	}
	pH = 0
	pI = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[125])))
	F6 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[93])))
	F7 = m.Env.PyDict_SetItem(m, aP, F5, F6)
	a = m.M
	if F7 < pH {
		be = hX
		bf = aP
		bg = g
		bh = pH
		bi = s
		bj = n
		goto o
	}
	gk = 0
	ev = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[126])))
	F9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[95])))
	Ga = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[3])))
	Gb = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[127])))
	bn = Fn6547(m, ev+774336, gk, F8, gk, F9, Ga, Gb)
	a = m.M
	if bn == gk {
		gQ = hX
		gR = aP
		gS = gk
		goto J
	}
	Gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = aP
	ew = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ew {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ew + 1
	if ew == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ew
	if ew != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ac:
	Gd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ge = m.G9
	Gf = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[128])))
	if Gd != Ge {
		goto e0
	}
	Gg = m.Env.PyDict_SetItem(m, g, pJ, bn)
	a = m.M
	pK = Gg
e1:
	pL = 0
	if pL <= pK {
		goto e2
	}
	bP = 132
	bQ = bn
	bR = pL
	goto q
e0:
	Gh = m.Env.PyObject_SetItem(m, g, pJ, bn)
	a = m.M
	pK = Gh
	goto e1
e2:
	pM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pM {
		goto cn
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pN
	if pN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cn:
	hY = 138
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		yR = hY
		goto aV
	}
	pO = 0
	pP = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[92])))
	Gj = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[129])))
	Gk = m.Env.PyDict_SetItem(m, bo, Gi, Gj)
	a = m.M
	if Gk < pO {
		bP = hY
		bQ = bo
		bR = pO
		goto q
	}
	hZ = 0
	ex = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[130])))
	Gm = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[95])))
	Gn = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[3])))
	Go = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[131])))
	bp = Fn6547(m, ex+774352, 8, Gl, hZ, Gm, Gn, Go)
	a = m.M
	if bp == hZ {
		bP = hY
		bQ = bo
		bR = hZ
		goto q
	}
	Gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = bo
	ey = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ey {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ey + 1
	if ey == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ey
	if ey != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	Gq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Gr = m.G9
	Gs = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[132])))
	if Gq != Gr {
		goto e3
	}
	Gt = m.Env.PyDict_SetItem(m, g, pQ, bp)
	a = m.M
	pR = Gt
e4:
	pS = 0
	if pS <= pR {
		goto e5
	}
	yS = 138
	yT = bp
	yU = g
	yV = pS
	yW = 0
	yX = s
	yY = n
	goto aU
e3:
	Gu = m.Env.PyObject_SetItem(m, g, pQ, bp)
	a = m.M
	pR = Gu
	goto e4
e5:
	pT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pT {
		goto co
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pU
	if pU != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
co:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		h = 162
		i = 0
		j = g
		k = n
		l = s
		goto b
	}
	pV = 0
	pW = 162
	pX = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[92])))
	Gw = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[89])))
	Gx = m.Env.PyDict_SetItem(m, bq, Gv, Gw)
	a = m.M
	if Gx < pV {
		be = pW
		bf = bq
		bg = g
		bh = pV
		bi = s
		bj = n
		goto o
	}
	gl = 0
	ez = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[133])))
	Gz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[95])))
	GA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[3])))
	GB = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[134])))
	br = Fn6547(m, ez+774368, gl, Gy, gl, Gz, GA, GB)
	a = m.M
	if br == gl {
		gQ = pW
		gR = bq
		gS = gl
		goto J
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = bq
	eA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eA + 1
	if eA == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eA
	if eA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	GD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	GE = m.G9
	GF = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[97])))
	if GD != GE {
		goto e6
	}
	GG = m.Env.PyDict_SetItem(m, g, pY, br)
	a = m.M
	pZ = GG
e7:
	p0 = 0
	if p0 <= pZ {
		goto e8
	}
	bP = 162
	bQ = br
	bR = p0
	goto q
e6:
	GH = m.Env.PyObject_SetItem(m, g, pY, br)
	a = m.M
	pZ = GH
	goto e7
e8:
	p1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < p1 {
		goto cp
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = p2
	if p2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cp:
	dT = 167
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		yR = dT
		goto aV
	}
	p3 = 0
	p4 = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[135])))
	GJ = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[136])))
	GK = m.Env.PyDict_SetItem(m, X, GI, GJ)
	a = m.M
	if GK < p3 {
		bP = dT
		bQ = X
		bR = p3
		goto q
	}
	p5 = 0
	p6 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[137])))
	GM = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[138])))
	GN = m.Env.PyDict_SetItem(m, X, GL, GM)
	a = m.M
	if GN < p5 {
		bP = dT
		bQ = X
		bR = p5
		goto q
	}
	p7 = 0
	p8 = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[139])))
	GP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[140])))
	GQ = m.Env.PyDict_SetItem(m, X, GO, GP)
	a = m.M
	if GQ < p7 {
		bP = dT
		bQ = X
		bR = p7
		goto q
	}
	p9 = 0
	qa = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[92])))
	GS = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[129])))
	GT = m.Env.PyDict_SetItem(m, X, GR, GS)
	a = m.M
	if GT < p9 {
		bP = dT
		bQ = X
		bR = p9
		goto q
	}
	gm = 0
	eB = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[141])))
	GV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[95])))
	GW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	GX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[142])))
	bs = Fn6547(m, eB+774384, gm, GU, gm, GV, GW, GX)
	a = m.M
	if bs == gm {
		bP = dT
		bQ = X
		bR = gm
		goto q
	}
	GY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = X
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eC + 1
	if eC == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	GZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G2 = m.G9
	G4 = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[143])))
	if GZ != G2 {
		goto e9
	}
	Ha = m.Env.PyDict_SetItem(m, g, qb, bs)
	a = m.M
	qc = Ha
fa:
	qd = 0
	if qd <= qc {
		goto fb
	}
	be = 167
	bf = bs
	bg = g
	bh = qd
	bi = s
	bj = n
	goto o
e9:
	Hb = m.Env.PyObject_SetItem(m, g, qb, bs)
	a = m.M
	qc = Hb
	goto fa
fb:
	qe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qe {
		goto cq
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qf
	if qf != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cq:
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[113])))
	cy = Fn6552(m, s, Hd, n, g)
	a = m.M
	if cy == 0 {
		goto aT
	}
	He = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	qg = 0
	qh = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[3])))
	Hg = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[113])))
	Hh = m.Env.PyDict_SetItem(m, Hf, Hg, cy)
	a = m.M
	if !(qg <= Hh) {
		be = 124
		bf = cy
		bg = g
		bh = qg
		bi = s
		bj = n
		goto o
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qi {
		goto cr
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qj
	if qj != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cr:
	qk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qk {
		goto cs
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ql
	if ql != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cs:
	qm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qm {
		goto ct
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qn
	if qn != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ct:
	qo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qo {
		goto cu
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qp
	if qp != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cu:
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[75])))
	dU = Fn6544(m, Hj)
	a = m.M
	if dU == 0 {
		d = 1
		e = 179
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dU
	H = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if H == 0 {
		gT = 179
		gU = 0
		gV = dU
		goto I
	}
	qq = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < qq {
		goto cv
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = qr
	if qr != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cv:
	qs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qs {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qs + 1
fc:
	I = Fn6549(m, H)
	a = m.M
	if I == 0 {
		h0 = 0
		fB = 179
		fC = h0
		fD = H
		fE = h0
		fF = H
		fG = h0
		goto aH
	}
	qt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qt {
		goto cw
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qu
	if qu != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cw:
	qv = 179
	ab = Fn6550(m, I)
	a = m.M
	if ab == 0 {
		v = qv
		w = I
		x = H
		goto f
	}
	qw = 0
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[144])))
	Hk = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[95])))
	B = Fn6551(m, ab, I, qy, qy, Hk, qw)
	a = m.M
	if B == 0 {
		h = qv
		i = qw
		j = I
		k = ab
		l = H
		goto b
	}
	if I == H {
		goto fd
	}
	qz = 0
	Hl = m.G1
	Hm = m.Env.PyDict_SetItemString(m, B, Hl+106098, H)
	a = m.M
	if !(qz <= Hm) {
		be = 179
		bf = B
		bg = I
		bh = qz
		bi = H
		bj = ab
		goto o
	}
fd:
	qA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qA {
		goto cx
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qB
	if qB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cx:
	h1 = 180
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		iO = h1
		goto U
	}
	qC = 0
	qD = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[145])))
	Ho = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[30])))
	Hp = m.Env.PyDict_SetItem(m, b0, Hn, Ho)
	a = m.M
	if Hp < qC {
		yP = qC
		goto aW
	}
	gn = 0
	eD = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[146])))
	Hr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[95])))
	Hs = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[3])))
	Ht = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[147])))
	bt = Fn6547(m, eD+774400, gn, Hq, gn, Hr, Hs, Ht)
	a = m.M
	if bt == gn {
		yP = gn
		goto aW
	}
	Hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = b0
	eE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eE + 1
	if eE == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eE
	if eE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ag:
	Hv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Hw = m.G9
	Hx = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[128])))
	if Hv != Hw {
		goto fe
	}
	Hy = m.Env.PyDict_SetItem(m, B, qE, bt)
	a = m.M
	qF = Hy
ff:
	qG = 0
	if qF < qG {
		b9 = h1
		ca = B
		cb = I
		cc = bt
		cd = ab
		ce = qG
		goto s
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qH {
		goto cy
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qI
	if qI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cy:
	h2 = 183
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		iO = h2
		goto U
	}
	qJ = 0
	qK = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[148])))
	HB = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[149])))
	HC = m.Env.PyDict_SetItem(m, bu, HA, HB)
	a = m.M
	if HC < qJ {
		iN = qJ
		goto V
	}
	qL = 0
	qM = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[92])))
	HE = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[150])))
	HF = m.Env.PyDict_SetItem(m, bu, HD, HE)
	a = m.M
	if HF < qL {
		iN = qL
		goto V
	}
	gp = 0
	eF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[151])))
	HH = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
	HI = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[3])))
	HJ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[152])))
	a3 = Fn6547(m, eF+774416, gp, HG, gp, HH, HI, HJ)
	a = m.M
	if a3 == gp {
		iN = gp
		goto V
	}
	HK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	HL = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = h3
	qN = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qN {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qN + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = bu
	eG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eG + 1
	if eG == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eG
	if eG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ah:
	HM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	HN = m.G9
	HO = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[154])))
	if HM != HN {
		goto fh
	}
	HP = m.Env.PyDict_SetItem(m, B, qO, a3)
	a = m.M
	qP = HP
fi:
	qQ = 0
	if qP < qQ {
		b9 = h2
		ca = B
		cb = I
		cc = qQ
		cd = ab
		ce = a3
		goto s
	}
	qR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qR {
		goto cz
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qS
	if qS != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cz:
	qT = 179
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[144])))
	cz = Fn6552(m, ab, HS, I, B)
	a = m.M
	if cz == 0 {
		iO = qT
		goto U
	}
	HT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	qU = 0
	qV = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[3])))
	HV = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[144])))
	HW = m.Env.PyDict_SetItem(m, HU, HV, cz)
	a = m.M
	if HW < qU {
		b9 = qT
		ca = B
		cb = I
		cc = qU
		cd = ab
		ce = cz
		goto s
	}
	qW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qW {
		goto cA
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qX
	if qX != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cA:
	qY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qY {
		goto cB
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qZ
	if qZ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cB:
	q0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < q0 {
		goto cC
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = q1
	if q1 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cC:
	q2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < q2 {
		goto cD
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = q3
	if q3 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cD:
	q4 = 0
	gq = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[6])))
	q5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[93])))
	HY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[95])))
	HZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[155])))
	b = Fn6551(m, q4, HX, q5, q5, HY, HZ)
	a = m.M
	if b != 0 {
		goto fj
	}
	d = 1
	e = 187
	goto a
fe:
	Hz = m.Env.PyObject_SetItem(m, B, qE, bt)
	a = m.M
	qF = Hz
	goto ff
fh:
	HQ = m.Env.PyObject_SetItem(m, B, qO, a3)
	a = m.M
	qP = HQ
	goto fi
fj:
	h4 = 195
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		v = h4
		w = b
		x = q4
		goto f
	}
	q6 = 0
	q7 = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[92])))
	H1 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[150])))
	H2 = m.Env.PyDict_SetItem(m, bv, H0, H1)
	a = m.M
	if H2 < q6 {
		bS = h4
		bT = b
		bU = bv
		bV = q6
		goto p
	}
	gr = 0
	eH = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[156])))
	H4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[95])))
	H5 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[3])))
	H6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[157])))
	bw = Fn6547(m, eH+774432, gr, H3, gr, H4, H5, H6)
	a = m.M
	if bw == gr {
		bS = h4
		bT = b
		bU = bv
		bV = gr
		goto p
	}
	H7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = bv
	eI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eI + 1
	if eI == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ai:
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H9 = m.G9
	Ia = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[128])))
	if H8 != H9 {
		goto fk
	}
	Ib = m.Env.PyDict_SetItem(m, b, q8, bw)
	a = m.M
	q9 = Ib
fl:
	ra = 0
	if ra <= q9 {
		goto fm
	}
	d7 = 195
	d8 = bw
	d9 = b
	ea = 0
	eb = ra
	goto v
fk:
	Ic = m.Env.PyObject_SetItem(m, b, q8, bw)
	a = m.M
	q9 = Ic
	goto fl
fm:
	rb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rb {
		goto cE
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rc
	if rc != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cE:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		v = 201
		w = b
		x = 0
		goto f
	}
	rd = 0
	re = 201
	rf = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[92])))
	Ie = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[84])))
	If = m.Env.PyDict_SetItem(m, bx, Id, Ie)
	a = m.M
	if If < rd {
		o = re
		p = bx
		q = b
		r = rd
		goto d
	}
	h5 = 0
	eJ = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[158])))
	Ih = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[95])))
	Ii = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[3])))
	Ij = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[159])))
	by = Fn6547(m, eJ+774448, 8, Ig, h5, Ih, Ii, Ij)
	a = m.M
	if by == h5 {
		aH = re
		aI = bx
		aJ = b
		aK = h5
		goto m
	}
	Ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = bx
	eK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eK + 1
	if eK == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aj:
	Il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Im = m.G9
	In = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[160])))
	if Il != Im {
		goto fn
	}
	Io = m.Env.PyDict_SetItem(m, b, rg, by)
	a = m.M
	rh = Io
fo:
	ri = 0
	if ri <= rh {
		goto fp
	}
	h = 201
	i = 0
	j = b
	k = by
	l = ri
	goto b
fn:
	Ip = m.Env.PyObject_SetItem(m, b, rg, by)
	a = m.M
	rh = Ip
	goto fo
fp:
	rj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rj {
		goto cF
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rk
	if rk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cF:
	dV = 205
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		y = dV
		z = b
		goto g
	}
	rl = 0
	rm = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[135])))
	Ir = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[136])))
	Is = m.Env.PyDict_SetItem(m, Y, Iq, Ir)
	a = m.M
	if Is < rl {
		bS = dV
		bT = b
		bU = Y
		bV = rl
		goto p
	}
	rn = 0
	ro = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[161])))
	Iu = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[138])))
	Iv = m.Env.PyDict_SetItem(m, Y, It, Iu)
	a = m.M
	if Iv < rn {
		bS = dV
		bT = b
		bU = Y
		bV = rn
		goto p
	}
	rp = 0
	rq = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[162])))
	Ix = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[140])))
	Iy = m.Env.PyDict_SetItem(m, Y, Iw, Ix)
	a = m.M
	if Iy < rp {
		D = dV
		E = rp
		F = Y
		goto h
	}
	rr = 0
	rs = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[92])))
	IA = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[163])))
	IB = m.Env.PyDict_SetItem(m, Y, Iz, IA)
	a = m.M
	if IB < rr {
		D = dV
		E = rr
		F = Y
		goto h
	}
	h6 = 0
	eL = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[164])))
	ID = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[95])))
	IE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[3])))
	IF = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[165])))
	bz = Fn6547(m, eL+774464, 8, IC, h6, ID, IE, IF)
	a = m.M
	if bz == h6 {
		D = dV
		E = h6
		F = Y
		goto h
	}
	IG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = Y
	eM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM + 1
	if eM == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	IH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	II = m.G9
	IJ = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[166])))
	if IH != II {
		goto fq
	}
	IK = m.Env.PyDict_SetItem(m, b, rt, bz)
	a = m.M
	ru = IK
fr:
	rv = 0
	if rv <= ru {
		goto fs
	}
	d7 = 205
	d8 = bz
	d9 = b
	ea = 0
	eb = rv
	goto v
fq:
	IL = m.Env.PyObject_SetItem(m, b, rt, bz)
	a = m.M
	ru = IL
	goto fr
fs:
	rw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rw {
		goto cG
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rx
	if rx != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cG:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		v = 214
		w = b
		x = 0
		goto f
	}
	ry = 0
	rz = 214
	rA = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[92])))
	IN = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[150])))
	IO = m.Env.PyDict_SetItem(m, bA, IM, IN)
	a = m.M
	if IO < ry {
		o = rz
		p = bA
		q = b
		r = ry
		goto d
	}
	gs = 0
	eN = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[167])))
	IQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[95])))
	IR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[3])))
	IS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[168])))
	bB = Fn6547(m, eN+774480, gs, IP, gs, IQ, IR, IS)
	a = m.M
	if bB == gs {
		aH = rz
		aI = bA
		aJ = b
		aK = gs
		goto m
	}
	IT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = bA
	eO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eO + 1
	if eO == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
al:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IV = m.G9
	IW = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[169])))
	if IU != IV {
		goto ft
	}
	IX = m.Env.PyDict_SetItem(m, b, rB, bB)
	a = m.M
	rC = IX
fu:
	rD = 0
	if rD <= rC {
		goto fv
	}
	h = 214
	i = 0
	j = b
	k = bB
	l = rD
	goto b
ft:
	IY = m.Env.PyObject_SetItem(m, b, rB, bB)
	a = m.M
	rC = IY
	goto fu
fv:
	rE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rE {
		goto cH
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rF
	if rF != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cH:
	h7 = 222
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		y = h7
		z = b
		goto g
	}
	rG = 0
	rH = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[92])))
	I0 = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[150])))
	I1 = m.Env.PyDict_SetItem(m, bC, IZ, I0)
	a = m.M
	if I1 < rG {
		D = h7
		E = rG
		F = bC
		goto h
	}
	h8 = 0
	eP = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[170])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[95])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[3])))
	I5 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[171])))
	bD = Fn6547(m, eP+774496, 8, I2, h8, I3, I4, I5)
	a = m.M
	if bD == h8 {
		D = h7
		E = h8
		F = bC
		goto h
	}
	I6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = bC
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eQ + 1
	if eQ == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eQ
	if eQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
am:
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I8 = m.G9
	I9 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[172])))
	if I7 != I8 {
		goto fw
	}
	Ja = m.Env.PyDict_SetItem(m, b, rI, bD)
	a = m.M
	rJ = Ja
fx:
	rK = 0
	if rK <= rJ {
		goto fy
	}
	d7 = 222
	d8 = bD
	d9 = b
	ea = 0
	eb = rK
	goto v
fw:
	Jb = m.Env.PyObject_SetItem(m, b, rI, bD)
	a = m.M
	rJ = Jb
	goto fx
fy:
	rL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rL {
		goto cI
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rM
	if rM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cI:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		v = 226
		w = b
		x = 0
		goto f
	}
	rN = 0
	h9 = 226
	rO = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[173])))
	Jd = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[163])))
	Je = m.Env.PyDict_SetItem(m, aQ, Jc, Jd)
	a = m.M
	if Je < rN {
		o = h9
		p = aQ
		q = b
		r = rN
		goto d
	}
	rP = 0
	rQ = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[92])))
	Jg = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[150])))
	Jh = m.Env.PyDict_SetItem(m, aQ, Jf, Jg)
	a = m.M
	if Jh < rP {
		o = h9
		p = aQ
		q = b
		r = rP
		goto d
	}
	ia = 0
	eR = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[174])))
	Jj = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[95])))
	Jk = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[3])))
	Jl = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[175])))
	a4 = Fn6547(m, eR+774512, 8, Ji, ia, Jj, Jk, Jl)
	a = m.M
	if a4 == ia {
		aH = h9
		aI = aQ
		aJ = b
		aK = ia
		goto m
	}
	Jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Jn = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ib
	rR = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rR {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = rR + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aQ
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS + 1
	if eS == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	Jo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Jp = m.G9
	Jq = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[177])))
	if Jo != Jp {
		goto fA
	}
	Jr = m.Env.PyDict_SetItem(m, b, rS, a4)
	a = m.M
	rT = Jr
fB:
	rU = 0
	if rU <= rT {
		goto fC
	}
	h = 226
	i = 0
	j = b
	k = a4
	l = rU
	goto b
fA:
	Js = m.Env.PyObject_SetItem(m, b, rS, a4)
	a = m.M
	rT = Js
	goto fB
fC:
	rV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rV {
		goto cJ
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rW
	if rW != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cJ:
	cA = 242
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		y = cA
		z = b
		goto g
	}
	rX = 0
	rY = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[105])))
	Ju = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[178])))
	Jv = m.Env.PyDict_SetItem(m, J, Jt, Ju)
	a = m.M
	if Jv < rX {
		D = cA
		E = rX
		F = J
		goto h
	}
	rZ = 0
	r0 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[107])))
	Jx = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[179])))
	Jy = m.Env.PyDict_SetItem(m, J, Jw, Jx)
	a = m.M
	if Jy < rZ {
		D = cA
		E = rZ
		F = J
		goto h
	}
	r1 = 0
	r2 = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[180])))
	JA = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[181])))
	JB = m.Env.PyDict_SetItem(m, J, Jz, JA)
	a = m.M
	if JB < r1 {
		D = cA
		E = r1
		F = J
		goto h
	}
	r3 = 0
	r4 = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[145])))
	JD = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[182])))
	JE = m.Env.PyDict_SetItem(m, J, JC, JD)
	a = m.M
	if JE < r3 {
		D = cA
		E = r3
		F = J
		goto h
	}
	r5 = 0
	r6 = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[92])))
	JG = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[150])))
	JH = m.Env.PyDict_SetItem(m, J, JF, JG)
	a = m.M
	if JH < r5 {
		D = cA
		E = r5
		F = J
		goto h
	}
	ic = 0
	eT = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[183])))
	JJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[95])))
	JK = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	JL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[184])))
	bE = Fn6547(m, eT+774528, 8, JI, ic, JJ, JK, JL)
	a = m.M
	if bE == ic {
		D = cA
		E = ic
		F = J
		goto h
	}
	JM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = J
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eU + 1
	if eU == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	JN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JO = m.G9
	JP = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[185])))
	if JN != JO {
		goto fD
	}
	JQ = m.Env.PyDict_SetItem(m, b, r7, bE)
	a = m.M
	r8 = JQ
fE:
	r9 = 0
	if r9 <= r8 {
		goto fF
	}
	d7 = 242
	d8 = bE
	d9 = b
	ea = 0
	eb = r9
	goto v
fD:
	JR = m.Env.PyObject_SetItem(m, b, r7, bE)
	a = m.M
	r8 = JR
	goto fE
fF:
	sa = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < sa {
		goto cK
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = sb
	if sb != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cK:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		v = 291
		w = b
		x = 0
		goto f
	}
	sc = 0
	cB = 291
	sd = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[105])))
	JT = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[178])))
	JU = m.Env.PyDict_SetItem(m, C, JS, JT)
	a = m.M
	if JU < sc {
		Q = cB
		R = C
		S = b
		T = sc
		goto i
	}
	se = 0
	sf = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[107])))
	JW = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[179])))
	JX = m.Env.PyDict_SetItem(m, C, JV, JW)
	a = m.M
	if JX < se {
		Q = cB
		R = C
		S = b
		T = se
		goto i
	}
	sg = 0
	sh = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[180])))
	JZ = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[181])))
	J0 = m.Env.PyDict_SetItem(m, C, JY, JZ)
	a = m.M
	if J0 < sg {
		Q = cB
		R = C
		S = b
		T = sg
		goto i
	}
	si = 0
	sj = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[186])))
	J2 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[149])))
	J3 = m.Env.PyDict_SetItem(m, C, J1, J2)
	a = m.M
	if J3 < si {
		Q = cB
		R = C
		S = b
		T = si
		goto i
	}
	sk = 0
	sl = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[145])))
	J5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[182])))
	J6 = m.Env.PyDict_SetItem(m, C, J4, J5)
	a = m.M
	if J6 < sk {
		Q = cB
		R = C
		S = b
		T = sk
		goto i
	}
	sm = 0
	sn = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[92])))
	J8 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[150])))
	J9 = m.Env.PyDict_SetItem(m, C, J7, J8)
	a = m.M
	if J9 < sm {
		Q = cB
		R = C
		S = b
		T = sm
		goto i
	}
	gt = 0
	eV = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[187])))
	Kb = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[95])))
	Kc = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3])))
	Kd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[188])))
	bF = Fn6547(m, eV+774544, gt, Ka, gt, Kb, Kc, Kd)
	a = m.M
	if bF == gt {
		aH = cB
		aI = C
		aJ = b
		aK = gt
		goto m
	}
	Ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = C
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW + 1
	if eW == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW
	if eW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kg = m.G9
	Kh = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[189])))
	if Kf != Kg {
		goto fG
	}
	Ki = m.Env.PyDict_SetItem(m, b, so, bF)
	a = m.M
	sp = Ki
fH:
	sq = 0
	if sq <= sp {
		goto fI
	}
	h = 291
	i = 0
	j = b
	k = bF
	l = sq
	goto b
fG:
	Kj = m.Env.PyObject_SetItem(m, b, so, bF)
	a = m.M
	sp = Kj
	goto fH
fI:
	sr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sr {
		goto cL
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ss
	if ss != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cL:
	eX = 320
	id = 0
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[56])))
	cC = Fn6544(m, Kl)
	a = m.M
	if cC == id {
		d4 = eX
		d5 = b
		d6 = id
		goto w
	}
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		h = eX
		i = 0
		j = b
		k = id
		l = cC
		goto b
	}
	st = 0
	su = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[105])))
	Kn = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[190])))
	Ko = m.Env.PyDict_SetItem(m, a5, Km, Kn)
	a = m.M
	if Ko < st {
		gO = st
		goto K
	}
	sv = 0
	sw = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[107])))
	Kq = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[108])))
	Kr = m.Env.PyDict_SetItem(m, a5, Kp, Kq)
	a = m.M
	if Kr < sv {
		gO = sv
		goto K
	}
	sx = 0
	sy = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[92])))
	Kt = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[88])))
	Ku = m.Env.PyDict_SetItem(m, a5, Ks, Kt)
	a = m.M
	if Ku < sx {
		gO = sx
		goto K
	}
	gu = 0
	eY = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[191])))
	Kw = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[95])))
	Kx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[3])))
	Ky = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[192])))
	cD = Fn6547(m, eY+774560, gu, Kv, gu, Kw, Kx, Ky)
	a = m.M
	if cD == gu {
		gO = gu
		goto K
	}
	Kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = a5
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eZ + 1
	if eZ == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eZ
	if eZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	cE = Fn6546(m, cC, c+52, -2147483647)
	a = m.M
	sz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sz {
		goto cM
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sA
	if sA != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cM:
	sB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < sB {
		goto cN
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = sC
	if sC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cN:
	if cE == 0 {
		y = eX
		z = b
		goto g
	}
	KA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KB = m.G9
	KC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[193])))
	if KA != KB {
		goto fJ
	}
	KD = m.Env.PyDict_SetItem(m, b, sD, cE)
	a = m.M
	sE = KD
fK:
	sF = 0
	if sE < sF {
		D = eX
		E = sF
		F = cE
		goto h
	}
	sG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sG {
		goto cO
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = sH
	if sH != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cO:
	sI = 327
	ie = 0
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[56])))
	cF = Fn6544(m, KG)
	a = m.M
	if cF == ie {
		d4 = sI
		d5 = b
		d6 = ie
		goto w
	}
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		cZ = sI
		c0 = ie
		c1 = cF
		goto t
	}
	sJ = 0
	sK = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[105])))
	KI = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[110])))
	KJ = m.Env.PyDict_SetItem(m, a6, KH, KI)
	a = m.M
	if KJ < sJ {
		gN = sJ
		goto L
	}
	sL = 0
	sM = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[107])))
	KL = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[108])))
	KM = m.Env.PyDict_SetItem(m, a6, KK, KL)
	a = m.M
	if KM < sL {
		gN = sL
		goto L
	}
	sN = 0
	sO = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[92])))
	KO = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[88])))
	KP = m.Env.PyDict_SetItem(m, a6, KN, KO)
	a = m.M
	if KP < sN {
		gN = sN
		goto L
	}
	gv = 0
	e0 = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[191])))
	KR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[95])))
	KS = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[3])))
	KT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[194])))
	cG = Fn6547(m, e0+774576, gv, KQ, gv, KR, KS, KT)
	a = m.M
	if cG == gv {
		gN = gv
		goto L
	}
	KU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = a6
	e1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = e1 + 1
	if e1 == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = e1
	if e1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cG
	cH = Fn6546(m, cF, c+52, -2147483647)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < sP {
		goto cP
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = sQ
	if sQ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cP:
	sR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sR {
		goto cQ
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sS
	if sS != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cQ:
	sT = 327
	if cH == 0 {
		y = sT
		z = b
		goto g
	}
	KV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KW = m.G9
	KX = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[193])))
	if KV != KW {
		goto fL
	}
	KY = m.Env.PyDict_SetItem(m, b, sU, cH)
	a = m.M
	sV = KY
fM:
	sW = 0
	if sV < sW {
		D = sT
		E = sW
		F = cH
		goto h
	}
	sX = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < sX {
		goto cR
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = sY
	if sY != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cR:
	dW = 332
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		y = dW
		z = b
		goto g
	}
	sZ = 0
	s0 = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[105])))
	K1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[178])))
	K2 = m.Env.PyDict_SetItem(m, am, K0, K1)
	a = m.M
	if K2 < sZ {
		D = dW
		E = sZ
		F = am
		goto h
	}
	s1 = 0
	s2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[107])))
	K4 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[108])))
	K5 = m.Env.PyDict_SetItem(m, am, K3, K4)
	a = m.M
	if K5 < s1 {
		D = dW
		E = s1
		F = am
		goto h
	}
	s3 = 0
	s4 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[92])))
	K7 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[88])))
	K8 = m.Env.PyDict_SetItem(m, am, K6, K7)
	a = m.M
	if K8 < s3 {
		D = dW
		E = s3
		F = am
		goto h
	}
	gw = 0
	e2 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[191])))
	La = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[95])))
	Lb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[3])))
	Lc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[195])))
	bG = Fn6547(m, e2+774592, gw, K9, gw, La, Lb, Lc)
	a = m.M
	if bG == gw {
		D = dW
		E = gw
		F = am
		goto h
	}
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = am
	e3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e3 + 1
	if e3 == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e3
	if e3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	Le = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lf = m.G9
	Lg = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[193])))
	if Le != Lf {
		goto fN
	}
	Lh = m.Env.PyDict_SetItem(m, b, s5, bG)
	a = m.M
	s6 = Lh
fO:
	s7 = 0
	if s6 < s7 {
		cZ = dW
		c0 = s7
		c1 = bG
		goto t
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < s8 {
		goto cS
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = s9
	if s9 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cS:
	ig = 349
	ih = 0
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[56])))
	az = Fn6544(m, Lk)
	a = m.M
	if az == ih {
		d4 = ig
		d5 = b
		d6 = ih
		goto w
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto fP
	}
	h = ig
	i = az
	j = b
	k = ih
	l = 0
	goto b
fJ:
	KE = m.Env.PyObject_SetItem(m, b, sD, cE)
	a = m.M
	sE = KE
	goto fK
fL:
	KZ = m.Env.PyObject_SetItem(m, b, sU, cH)
	a = m.M
	sV = KZ
	goto fM
fN:
	Li = m.Env.PyObject_SetItem(m, b, s5, bG)
	a = m.M
	s6 = Li
	goto fO
fP:
	ta = 0
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[196])))
	Ln = m.G30
	Lo = m.Env.PyDict_SetItem(m, ac, Lm, Ln)
	a = m.M
	if Lo < ta {
		goto bU
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto bU
	}
	tb = 0
	e4 = 349
	tc = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[105])))
	Lq = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[190])))
	Lr = m.Env.PyDict_SetItem(m, P, Lp, Lq)
	a = m.M
	if Lr < tb {
		b9 = e4
		ca = P
		cb = b
		cc = az
		cd = tb
		ce = ac
		goto s
	}
	td = 0
	te = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[196])))
	Lt = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[163])))
	Lu = m.Env.PyDict_SetItem(m, P, Ls, Lt)
	a = m.M
	if Lu < td {
		b9 = e4
		ca = P
		cb = b
		cc = az
		cd = td
		ce = ac
		goto s
	}
	tf = 0
	tg = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[107])))
	Lw = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[108])))
	Lx = m.Env.PyDict_SetItem(m, P, Lv, Lw)
	a = m.M
	if Lx < tf {
		b9 = e4
		ca = P
		cb = b
		cc = az
		cd = tf
		ce = ac
		goto s
	}
	th = 0
	ti = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[92])))
	Lz = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[88])))
	LA = m.Env.PyDict_SetItem(m, P, Ly, Lz)
	a = m.M
	if LA < th {
		b9 = e4
		ca = P
		cb = b
		cc = az
		cd = th
		ce = ac
		goto s
	}
	ii = 0
	e5 = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[197])))
	LC = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[95])))
	LD = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[3])))
	LE = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[198])))
	b1 = Fn6547(m, e5+774608, 8, LB, ii, LC, LD, LE)
	a = m.M
	if b1 == ii {
		b9 = e4
		ca = P
		cb = b
		cc = az
		cd = ii
		ce = ac
		goto s
	}
	LF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+68)) = ac
	tj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tj {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = tj + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = P
	tk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < tk {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = tk + 1
fR:
	tl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tl {
		goto cT
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = tm
	if tm != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cT:
	tn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < tn {
		goto cU
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = to
	if to != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b1
	cI = Fn6546(m, az, c+52, -2147483647)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < tp {
		goto cV
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = tq
	if tq != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cV:
	tr = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < tr {
		goto cW
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ts
	if ts != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cW:
	tt = 349
	if cI == 0 {
		y = tt
		z = b
		goto g
	}
	LG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LH = m.G9
	LI = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[199])))
	if LG != LH {
		goto fS
	}
	LJ = m.Env.PyDict_SetItem(m, b, tu, cI)
	a = m.M
	tv = LJ
fT:
	tw = 0
	if tv < tw {
		cZ = tt
		c0 = tw
		c1 = cI
		goto t
	}
	tx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < tx {
		goto cX
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ty
	if ty != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cX:
	tz = 357
	ij = 0
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[56])))
	cJ = Fn6544(m, LM)
	a = m.M
	if cJ == ij {
		d4 = tz
		d5 = b
		d6 = ij
		goto w
	}
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto fU
	}
	tA = 0
	yH = tA
	yI = ij
	yJ = tA
	goto bV
fS:
	LK = m.Env.PyObject_SetItem(m, b, tu, cI)
	a = m.M
	tv = LK
	goto fT
fU:
	tB = 0
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[196])))
	LP = m.G30
	LQ = m.Env.PyDict_SetItem(m, a7, LO, LP)
	a = m.M
	if LQ < tB {
		goto bW
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		goto bW
	}
	tC = 0
	tD = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[105])))
	LS = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[110])))
	LT = m.Env.PyDict_SetItem(m, aA, LR, LS)
	a = m.M
	if LT < tC {
		fu = tC
		goto z
	}
	tE = 0
	tF = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[196])))
	LV = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[163])))
	LW = m.Env.PyDict_SetItem(m, aA, LU, LV)
	a = m.M
	if LW < tE {
		fu = tE
		goto z
	}
	tG = 0
	tH = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[107])))
	LY = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[108])))
	LZ = m.Env.PyDict_SetItem(m, aA, LX, LY)
	a = m.M
	if LZ < tG {
		fu = tG
		goto z
	}
	tI = 0
	tJ = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[92])))
	L3 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[88])))
	L5 = m.Env.PyDict_SetItem(m, aA, L0, L3)
	a = m.M
	if L5 < tI {
		fu = tI
		goto z
	}
	ik = 0
	e6 = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[197])))
	Ma = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[95])))
	Mb = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[3])))
	Mc = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[200])))
	b2 = Fn6547(m, e6+774624, 8, L7, ik, Ma, Mb, Mc)
	a = m.M
	if b2 == ik {
		fu = ik
		goto z
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = a7
	tK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < tK {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = tK + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = aA
	tL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tL {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = tL + 1
fW:
	tM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < tM {
		goto cY
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = tN
	if tN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cY:
	tO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tO {
		goto cZ
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = tP
	if tP != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	cK = Fn6546(m, cJ, c+52, -2147483647)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < tQ {
		goto c0
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = tR
	if tR != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c0:
	tS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < tS {
		goto c1
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tT
	if tT != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
c1:
	tU = 357
	if cK == 0 {
		y = tU
		z = b
		goto g
	}
	Me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mf = m.G9
	Mg = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[199])))
	if Me != Mf {
		goto fX
	}
	Mh = m.Env.PyDict_SetItem(m, b, tV, cK)
	a = m.M
	tW = Mh
fY:
	tX = 0
	if tW < tX {
		cZ = tU
		c0 = tX
		c1 = cK
		goto t
	}
	tY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < tY {
		goto c2
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tZ
	if tZ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c2:
	e7 = 365
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		y = e7
		z = b
		goto g
	}
	il = 0
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[196])))
	Ml = m.G30
	Mm = m.Env.PyDict_SetItem(m, aR, Mk, Ml)
	a = m.M
	if Mm < il {
		cZ = e7
		c0 = il
		c1 = aR
		goto t
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		cZ = e7
		c0 = il
		c1 = aR
		goto t
	}
	t0 = 0
	t1 = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[105])))
	Mo = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[178])))
	Mp = m.Env.PyDict_SetItem(m, aB, Mn, Mo)
	a = m.M
	if Mp < t0 {
		ft = t0
		goto A
	}
	t2 = 0
	t3 = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[196])))
	Mr = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[163])))
	Ms = m.Env.PyDict_SetItem(m, aB, Mq, Mr)
	a = m.M
	if Ms < t2 {
		ft = t2
		goto A
	}
	t4 = 0
	t5 = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[107])))
	Mu = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[108])))
	Mv = m.Env.PyDict_SetItem(m, aB, Mt, Mu)
	a = m.M
	if Mv < t4 {
		ft = t4
		goto A
	}
	t6 = 0
	t7 = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[92])))
	Mx = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[88])))
	My = m.Env.PyDict_SetItem(m, aB, Mw, Mx)
	a = m.M
	if My < t6 {
		ft = t6
		goto A
	}
	im = 0
	e8 = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[197])))
	MA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[95])))
	MB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	MC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[201])))
	a8 = Fn6547(m, e8+774640, 8, Mz, im, MA, MB, MC)
	a = m.M
	if a8 == im {
		ft = im
		goto A
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+68)) = aR
	t8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < t8 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = t8 + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = aB
	t9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < t9 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = t9 + 1
f0:
	ua = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ua {
		goto c3
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ub
	if ub != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c3:
	uc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uc {
		goto c4
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ud
	if ud != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c4:
	ME = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MF = m.G9
	MG = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[199])))
	if ME != MF {
		goto f1
	}
	MH = m.Env.PyDict_SetItem(m, b, ue, a8)
	a = m.M
	uf = MH
f2:
	ug = 0
	if ug <= uf {
		goto f3
	}
	h = e7
	i = 0
	j = b
	k = ug
	l = a8
	goto b
fX:
	Mi = m.Env.PyObject_SetItem(m, b, tV, cK)
	a = m.M
	tW = Mi
	goto fY
f1:
	MI = m.Env.PyObject_SetItem(m, b, ue, a8)
	a = m.M
	uf = MI
	goto f2
f3:
	uh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < uh {
		goto c5
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ui
	if ui != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
c5:
	in = 443
	io = 0
	MJ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[56])))
	b3 = Fn6544(m, MK)
	a = m.M
	if b3 == io {
		d4 = in
		d5 = b
		d6 = io
		goto w
	}
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		cZ = in
		c0 = io
		c1 = b3
		goto t
	}
	uj = 0
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[186])))
	MN = m.G5
	MO = m.Env.PyDict_SetItem(m, a9, MM, MN)
	a = m.M
	if MO < uj {
		goto bY
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto bY
	}
	uk = 0
	ul = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[105])))
	MQ = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[190])))
	MR = m.Env.PyDict_SetItem(m, aC, MP, MQ)
	a = m.M
	if MR < uk {
		fs = uk
		goto B
	}
	um = 0
	un = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[186])))
	MT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[149])))
	MU = m.Env.PyDict_SetItem(m, aC, MS, MT)
	a = m.M
	if MU < um {
		fs = um
		goto B
	}
	uo = 0
	up = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[107])))
	MW = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[108])))
	MX = m.Env.PyDict_SetItem(m, aC, MV, MW)
	a = m.M
	if MX < uo {
		fs = uo
		goto B
	}
	uq = 0
	ur = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[92])))
	MZ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[182])))
	M0 = m.Env.PyDict_SetItem(m, aC, MY, MZ)
	a = m.M
	if M0 < uq {
		fs = uq
		goto B
	}
	gx = 0
	e9 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[202])))
	M2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[95])))
	M3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	M4 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[203])))
	b4 = Fn6547(m, e9+774656, gx, M1, gx, M2, M3, M4)
	a = m.M
	if b4 == gx {
		fs = gx
		goto B
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+68)) = a9
	us = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < us {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = us + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = aC
	ut = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ut {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ut + 1
f5:
	uu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < uu {
		goto c6
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uv
	if uv != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c6:
	uw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < uw {
		goto c7
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ux
	if ux != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b4
	cL = Fn6546(m, b3, c+52, -2147483647)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < uy {
		goto c8
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uz
	if uz != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
c8:
	uA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uA {
		goto c9
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uB
	if uB != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
c9:
	uC = 443
	if cL == 0 {
		y = uC
		z = b
		goto g
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	M7 = m.G9
	M8 = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[204])))
	if M6 != M7 {
		goto f6
	}
	M9 = m.Env.PyDict_SetItem(m, b, uD, cL)
	a = m.M
	uE = M9
f7:
	uF = 0
	if uF <= uE {
		goto f8
	}
	h = uC
	i = 0
	j = b
	k = uF
	l = cL
	goto b
f6:
	Na = m.Env.PyObject_SetItem(m, b, uD, cL)
	a = m.M
	uE = Na
	goto f7
f8:
	uG = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < uG {
		goto da
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = uH
	if uH != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
da:
	ip = 451
	uI = 0
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[56])))
	b5 = Fn6544(m, Nc)
	a = m.M
	if b5 == 0 {
		iy = ip
		iz = uI
		iA = b
		iB = 0
		goto aa
	}
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		h = ip
		i = uI
		j = b
		k = b5
		l = 0
		goto b
	}
	uJ = 0
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[186])))
	Nf = m.G5
	Ng = m.Env.PyDict_SetItem(m, ba, Ne, Nf)
	a = m.M
	if Ng < uJ {
		goto bZ
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	uK = 0
	uL = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[105])))
	Ni = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[110])))
	Nj = m.Env.PyDict_SetItem(m, aD, Nh, Ni)
	a = m.M
	if Nj < uK {
		fr = uK
		goto C
	}
	uM = 0
	uN = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[186])))
	Nl = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[149])))
	Nm = m.Env.PyDict_SetItem(m, aD, Nk, Nl)
	a = m.M
	if Nm < uM {
		fr = uM
		goto C
	}
	uO = 0
	uP = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[107])))
	No = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[108])))
	Np = m.Env.PyDict_SetItem(m, aD, Nn, No)
	a = m.M
	if Np < uO {
		fr = uO
		goto C
	}
	uQ = 0
	uR = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[92])))
	Nr = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[182])))
	Ns = m.Env.PyDict_SetItem(m, aD, Nq, Nr)
	a = m.M
	if Ns < uQ {
		fr = uQ
		goto C
	}
	gy = 0
	fa = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[202])))
	Nu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[95])))
	Nv = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[3])))
	Nw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[205])))
	b6 = Fn6547(m, fa+774672, gy, Nt, gy, Nu, Nv, Nw)
	a = m.M
	if b6 == gy {
		fr = gy
		goto C
	}
	Nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+68)) = ba
	uS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < uS {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = uS + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = aD
	uT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uT {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = uT + 1
ga:
	uU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < uU {
		goto db
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = uV
	if uV != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
db:
	uW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uW {
		goto dc
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uX
	if uX != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b6
	cM = Fn6546(m, b5, c+52, -2147483647)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < uY {
		goto dd
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = uZ
	if uZ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dd:
	u0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < u0 {
		goto de
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = u1
	if u1 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
de:
	u2 = 451
	if cM == 0 {
		y = u2
		z = b
		goto g
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nz = m.G9
	NA = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[204])))
	if Ny != Nz {
		goto gb
	}
	NB = m.Env.PyDict_SetItem(m, b, u3, cM)
	a = m.M
	u4 = NB
gc:
	u5 = 0
	if u5 <= u4 {
		goto gd
	}
	h = u2
	i = 0
	j = b
	k = u5
	l = cM
	goto b
gb:
	NC = m.Env.PyObject_SetItem(m, b, u3, cM)
	a = m.M
	u4 = NC
	goto gc
gd:
	u6 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < u6 {
		goto df
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = u7
	if u7 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
df:
	gz = 459
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		y = gz
		z = b
		goto g
	}
	u8 = 0
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[186])))
	NF = m.G5
	NG = m.Env.PyDict_SetItem(m, bb, NE, NF)
	a = m.M
	if NG < u8 {
		goto b0
	}
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto b0
	}
	u9 = 0
	va = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[105])))
	NI = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[178])))
	NJ = m.Env.PyDict_SetItem(m, aE, NH, NI)
	a = m.M
	if NJ < u9 {
		fq = u9
		goto D
	}
	vb = 0
	vc = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[186])))
	NL = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[149])))
	NM = m.Env.PyDict_SetItem(m, aE, NK, NL)
	a = m.M
	if NM < vb {
		fq = vb
		goto D
	}
	vd = 0
	ve = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[107])))
	NO = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[108])))
	NP = m.Env.PyDict_SetItem(m, aE, NN, NO)
	a = m.M
	if NP < vd {
		fq = vd
		goto D
	}
	vf = 0
	vg = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[92])))
	NR = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[182])))
	NS = m.Env.PyDict_SetItem(m, aE, NQ, NR)
	a = m.M
	if NS < vf {
		fq = vf
		goto D
	}
	gA = 0
	fb = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[202])))
	NU = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[95])))
	NV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[3])))
	NW = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[206])))
	bc = Fn6547(m, fb+774688, gA, NT, gA, NU, NV, NW)
	a = m.M
	if bc == gA {
		fq = gA
		goto D
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+68)) = bb
	vh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < vh {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = vh + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aE
	vi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vi {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = vi + 1
gf:
	vj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < vj {
		goto dg
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = vk
	if vk != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dg:
	vl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vl {
		goto dh
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = vm
	if vm != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
dh:
	NY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	NZ = m.G9
	N0 = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[204])))
	if NY != NZ {
		goto gg
	}
	N1 = m.Env.PyDict_SetItem(m, b, vn, bc)
	a = m.M
	vo = N1
gh:
	vp = 0
	if vp <= vo {
		goto gi
	}
	h = gz
	i = bc
	j = b
	k = vp
	l = 0
	goto b
gg:
	N2 = m.Env.PyObject_SetItem(m, b, vn, bc)
	a = m.M
	vo = N2
	goto gh
gi:
	vq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < vq {
		goto di
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vr
	if vr != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
di:
	fc = 488
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		y = fc
		z = b
		goto g
	}
	iq = 0
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[186])))
	N5 = m.G5
	N6 = m.Env.PyDict_SetItem(m, aS, N4, N5)
	a = m.M
	if N6 < iq {
		D = fc
		E = aS
		F = iq
		goto h
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		D = fc
		E = aS
		F = iq
		goto h
	}
	vs = 0
	vt = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[105])))
	N8 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[207])))
	N9 = m.Env.PyDict_SetItem(m, aF, N7, N8)
	a = m.M
	if N9 < vs {
		fp = vs
		goto E
	}
	vu = 0
	vv = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[186])))
	Ob = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[149])))
	Oc = m.Env.PyDict_SetItem(m, aF, Oa, Ob)
	a = m.M
	if Oc < vu {
		fp = vu
		goto E
	}
	vw = 0
	vx = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[107])))
	Oe = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[149])))
	Of = m.Env.PyDict_SetItem(m, aF, Od, Oe)
	a = m.M
	if Of < vw {
		fp = vw
		goto E
	}
	vy = 0
	vz = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[92])))
	Oh = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[208])))
	Oi = m.Env.PyDict_SetItem(m, aF, Og, Oh)
	a = m.M
	if Oi < vy {
		fp = vy
		goto E
	}
	gB = 0
	fd = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[209])))
	Ok = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[95])))
	Ol = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[3])))
	Om = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[210])))
	bd = Fn6547(m, fd+774704, gB, Oj, gB, Ok, Ol, Om)
	a = m.M
	if bd == gB {
		fp = gB
		goto E
	}
	On = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+68)) = aS
	vA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vA {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = vA + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = aF
	vB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vB {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = vB + 1
gk:
	vC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vC {
		goto dj
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vD
	if vD != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dj:
	vE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vE {
		goto dk
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vF
	if vF != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dk:
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Op = m.G9
	Oq = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[211])))
	if Oo != Op {
		goto gl
	}
	Or = m.Env.PyDict_SetItem(m, b, vG, bd)
	a = m.M
	vH = Or
gm:
	vI = 0
	if vI <= vH {
		goto gn
	}
	h = fc
	i = 0
	j = b
	k = vI
	l = bd
	goto b
gl:
	Os = m.Env.PyObject_SetItem(m, b, vG, bd)
	a = m.M
	vH = Os
	goto gm
gn:
	vJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vJ {
		goto dl
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vK
	if vK != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dl:
	ir = 531
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		y = ir
		z = b
		goto g
	}
	vL = 0
	vM = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[212])))
	Ou = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[124])))
	Ov = m.Env.PyDict_SetItem(m, bH, Ot, Ou)
	a = m.M
	if Ov < vL {
		iH = vL
		goto X
	}
	vN = 0
	vO = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[92])))
	Ox = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[213])))
	Oy = m.Env.PyDict_SetItem(m, bH, Ow, Ox)
	a = m.M
	if Oy < vN {
		iH = vN
		goto X
	}
	gC = 0
	fe = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[214])))
	OA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[95])))
	OB = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	OC = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[215])))
	bI = Fn6547(m, fe+774720, gC, Oz, gC, OA, OB, OC)
	a = m.M
	if bI == gC {
		iH = gC
		goto X
	}
	OD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = bH
	ff = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ff {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ff + 1
	if ff == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ff
	if ff != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
at:
	OE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	OF = m.G9
	OG = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[216])))
	if OE != OF {
		goto gp
	}
	OH = m.Env.PyDict_SetItem(m, b, vP, bI)
	a = m.M
	vQ = OH
gq:
	vR = 0
	if vR <= vQ {
		goto gr
	}
	h = ir
	i = vR
	j = b
	k = bI
	l = 0
	goto b
gp:
	OI = m.Env.PyObject_SetItem(m, b, vP, bI)
	a = m.M
	vQ = OI
	goto gq
gr:
	vS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < vS {
		goto dm
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = vT
	if vT != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dm:
	vU = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[6])))
	OK = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[93])))
	vV = 187
	OL = m.G8
	cN = Fn6552(m, OL, OK, OJ, b)
	a = m.M
	if cN == 0 {
		y = vV
		z = b
		goto g
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	vW = 0
	vX = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[3])))
	OO = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[93])))
	OP = m.Env.PyDict_SetItem(m, ON, OO, cN)
	a = m.M
	if OP < vW {
		ao = vV
		ap = vW
		aq = b
		ar = cN
		goto k
	}
	vY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < vY {
		goto dn
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = vZ
	if vZ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dn:
	v0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v0 {
		goto do
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v1
	if v1 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
do:
	v2 = 0
	gD = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[6])))
	v3 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[217])))
	OR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
	OS = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[218])))
	f = Fn6551(m, v2, OQ, v3, v3, OR, OS)
	a = m.M
	if f == 0 {
		d = 1
		e = 550
		goto a
	}
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		v4 = 0
		iE = v4
		iF = v2
		iG = v4
		goto Y
	}
	v5 = 0
	v6 = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[219])))
	OU = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[220])))
	OV = m.Env.PyDict_SetItem(m, an, OT, OU)
	a = m.M
	if OV < v5 {
		cY = v5
		goto u
	}
	v7 = 0
	v8 = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[221])))
	OX = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[222])))
	OY = m.Env.PyDict_SetItem(m, an, OW, OX)
	a = m.M
	if OY < v7 {
		cY = v7
		goto u
	}
	v9 = 0
	wa = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[223])))
	O0 = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[45])))
	O1 = m.Env.PyDict_SetItem(m, an, OZ, O0)
	a = m.M
	if O1 < v9 {
		cY = v9
		goto u
	}
	wb = 0
	wc = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[98])))
	O3 = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[224])))
	O4 = m.Env.PyDict_SetItem(m, an, O2, O3)
	a = m.M
	if O4 < wb {
		cY = wb
		goto u
	}
	wd = 0
	we = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[225])))
	O6 = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[93])))
	O7 = m.Env.PyDict_SetItem(m, an, O5, O6)
	a = m.M
	if O7 < wd {
		cY = wd
		goto u
	}
	wf = 0
	wg = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[91])))
	O9 = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[226])))
	Pa = m.Env.PyDict_SetItem(m, an, O8, O9)
	a = m.M
	if Pa < wf {
		cY = wf
		goto u
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Pc = m.G9
	Pd = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[121])))
	if Pb != Pc {
		goto gs
	}
	Pe = m.Env.PyDict_SetItem(m, f, wh, an)
	a = m.M
	wi = Pe
gt:
	wj = 0
	if wi < wj {
		cY = wj
		goto u
	}
	wk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < wk {
		goto dp
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = wl
	if wl != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dp:
	Pg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ph = m.G9
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[227])))
	wo = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[219])))
	if Pg != Ph {
		goto gu
	}
	Pi = m.Env.PyDict_SetItem(m, f, wo, wn)
	a = m.M
	wp = Pi
gv:
	wq = 0
	if wq <= wp {
		goto gw
	}
	v = 566
	w = f
	x = wq
	goto f
gs:
	Pf = m.Env.PyObject_SetItem(m, f, wh, an)
	a = m.M
	wi = Pf
	goto gt
gu:
	Pj = m.Env.PyObject_SetItem(m, f, wo, wn)
	a = m.M
	wp = Pj
	goto gv
gw:
	Pk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Pl = m.G9
	Pm = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[221])))
	if Pk != Pl {
		goto gx
	}
	Pn = m.G5
	Po = m.Env.PyDict_SetItem(m, f, wr, Pn)
	a = m.M
	ws = Po
gy:
	gE = 0
	if gE <= ws {
		goto gz
	}
	v = 567
	w = f
	x = gE
	goto f
gx:
	Pp = m.G5
	Pq = m.Env.PyObject_SetItem(m, f, wr, Pp)
	a = m.M
	ws = Pq
	goto gy
gz:
	gF = 568
	Pr = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[39])))
	cO = Fn6544(m, Ps)
	a = m.M
	if cO == 0 {
		wt = 0
		h = gF
		i = wt
		j = f
		k = wt
		l = gE
		goto b
	}
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[45])))
	dX = Fn6544(m, Pu)
	a = m.M
	if dX == 0 {
		h = gF
		i = cO
		j = f
		k = 0
		l = gE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dX
	Pv = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Pv
	is = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = is
	Pw = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[228])))
	if cP == is {
		wC = cO
		wD = dX
		goto gA
	}
	wu = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < wu {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = wu + 1
gB:
	cQ = m.Env.PyObject_Vectorcall(m, cO, c+52, int32(-2147483648), cP)
	a = m.M
	wv = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < wv {
		goto dq
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ww
	if ww != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dq:
	wx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < wx {
		goto dr
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = wy
	if wy != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < wz {
		goto ds
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = wA
	if wA != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ds:
	if cQ != 0 {
		goto gC
	}
	wB = 0
	wC = wB
	wD = wB
gA:
	wE = 0
	as = gF
	at = wC
	au = f
	av = wE
	aw = wE
	ax = is
	ay = wD
	goto n
gC:
	Px = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Py = m.G9
	Pz = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[223])))
	if Px != Py {
		goto gD
	}
	PA = m.Env.PyDict_SetItem(m, f, wF, cQ)
	a = m.M
	wG = PA
gE:
	wH = 0
	if wG < wH {
		ao = gF
		ap = wH
		aq = f
		ar = cQ
		goto k
	}
	wI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wI {
		goto dt
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wJ
	if wJ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dt:
	wK = 569
	PC = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[39])))
	dY = Fn6544(m, PD)
	a = m.M
	if dY == 0 {
		y = wK
		z = f
		goto g
	}
	PE = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = PE
	wL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = wL
	wM = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = PF
	cR = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[229])))
	if cR == wL {
		wS = dY
		goto gF
	}
	wN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wN {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = wN + 1
gG:
	cS = m.Env.PyObject_Vectorcall(m, dY, c+52, int32(-2147483648), cR)
	a = m.M
	wO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wO {
		goto du
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wP
	if wP != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
du:
	wQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < wQ {
		goto dv
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = wR
	if wR != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dv:
	if cS != 0 {
		goto eJ
	}
	wS = 0
gF:
	it = 569
	iu = wS
	iv = f
	goto eC
gD:
	PB = m.Env.PyObject_SetItem(m, f, wF, cQ)
	a = m.M
	wG = PB
	goto gE
eK:
	PK = m.Env.PyObject_SetItem(m, f, wT, cS)
	a = m.M
	wU = PK
	goto eL
eO:
	PP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	PQ = m.G9
	PR = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[225])))
	if PP != PQ {
		goto gH
	}
	PS = m.Env.PyDict_SetItem(m, f, w4, cU)
	a = m.M
	w5 = PS
gI:
	w6 = 0
	if w5 < w6 {
		ao = iw
		ap = w6
		aq = f
		ar = cU
		goto k
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < w7 {
		goto dw
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = w8
	if w8 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dw:
	gG = 571
	PU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[39])))
	d0 = Fn6544(m, PV)
	a = m.M
	if d0 == 0 {
		y = gG
		z = f
		goto g
	}
	PW = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = PW
	PX = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = PX
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gH
	PY = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[229])))
	if cV == gH {
		iy = gG
		iz = d0
		iA = f
		iB = gH
		goto aa
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < w9 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = w9 + 1
gJ:
	cW = m.Env.PyObject_Vectorcall(m, d0, c+52, int32(-2147483648), cV)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < xa {
		goto dx
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = xb
	if xb != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dx:
	xc = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < xc {
		goto dy
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = xd
	if xd != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dy:
	if cW != 0 {
		goto eD
	}
	iy = gG
	iz = 0
	iA = f
	iB = gH
	goto aa
gH:
	PT = m.Env.PyObject_SetItem(m, f, w4, cU)
	a = m.M
	w5 = PT
	goto gI
eE:
	P3 = m.Env.PyObject_SetItem(m, f, xe, cW)
	a = m.M
	xf = P3
	goto eF
eG:
	Qg = m.Env.PyObject_SetItem(m, f, xl, bK)
	a = m.M
	xm = Qg
	goto eH
eI:
	xo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < xo {
		goto dz
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = xp
	if xp != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dz:
	cX = 586
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		y = cX
		z = f
		goto g
	}
	xq = 0
	xr = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[135])))
	Qi = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[136])))
	Qj = m.Env.PyDict_SetItem(m, Z, Qh, Qi)
	a = m.M
	if Qj < xq {
		ao = cX
		ap = Z
		aq = f
		ar = xq
		goto k
	}
	xs = 0
	xt = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[161])))
	Ql = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[138])))
	Qm = m.Env.PyDict_SetItem(m, Z, Qk, Ql)
	a = m.M
	if Qm < xs {
		ao = cX
		ap = Z
		aq = f
		ar = xs
		goto k
	}
	xu = 0
	xv = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[162])))
	Qo = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[140])))
	Qp = m.Env.PyDict_SetItem(m, Z, Qn, Qo)
	a = m.M
	if Qp < xu {
		ao = cX
		ap = Z
		aq = f
		ar = xu
		goto k
	}
	xw = 0
	xx = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[92])))
	Qr = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[150])))
	Qs = m.Env.PyDict_SetItem(m, Z, Qq, Qr)
	a = m.M
	if Qs < xw {
		ao = cX
		ap = Z
		aq = f
		ar = xw
		goto k
	}
	gK = 0
	fi = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[230])))
	Qu = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[95])))
	Qv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3])))
	Qw = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[231])))
	bL = Fn6547(m, fi+774752, gK, Qt, gK, Qu, Qv, Qw)
	a = m.M
	if bL == gK {
		ao = cX
		ap = Z
		aq = f
		ar = gK
		goto k
	}
	Qx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = Z
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj + 1
	if fj == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj
	if fj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	Qy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qz = m.G9
	QA = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[143])))
	if Qy != Qz {
		goto gK
	}
	QB = m.Env.PyDict_SetItem(m, f, xy, bL)
	a = m.M
	xz = QB
gL:
	xA = 0
	if xA <= xz {
		goto gM
	}
	h = cX
	i = xA
	j = f
	k = bL
	l = 0
	goto b
gK:
	QC = m.Env.PyObject_SetItem(m, f, xy, bL)
	a = m.M
	xz = QC
	goto gL
gM:
	xB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < xB {
		goto dA
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = xC
	if xC != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dA:
	xD = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[6])))
	QE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[217])))
	xE = 0
	QF = m.G8
	bM = Fn6552(m, QF, QE, QD, f)
	a = m.M
	if bM == 0 {
		xF = 0
		iE = xE
		iF = xF
		iG = xF
		goto Y
	}
	QG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	xG = 549
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[38])))
	fk = Fn6544(m, QI)
	a = m.M
	if fk == 0 {
		ao = xG
		ap = xE
		aq = f
		ar = bM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	xH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = xH
	d1 = Fn6546(m, fk, c+52, -2147483647)
	a = m.M
	xI = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < xI {
		goto dB
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = xJ
	if xJ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dB:
	if d1 == 0 {
		iI = xG
		iJ = f
		iK = bM
		iL = 0
		iM = xH
		goto W
	}
	xK = 0
	xL = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[3])))
	QK = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[217])))
	QL = m.Env.PyDict_SetItem(m, QJ, QK, d1)
	a = m.M
	if !(xK <= QL) {
		ys = d1
		yt = bM
		yu = 0
		yv = xK
		goto b1
	}
	xM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < xM {
		goto dC
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = xN
	if xN != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dC:
	xO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < xO {
		goto dD
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = xP
	if xP != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dD:
	xQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < xQ {
		goto dE
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = xR
	if xR != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dE:
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[33])))
	bN = Fn6544(m, QN)
	a = m.M
	if bN == 0 {
		goto dF
	}
	iC = 606
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU != 0 {
		goto gN
	}
	xS = 0
	cf = iC
	cg = bN
	ch = xS
	ci = xS
	goto x
dF:
	d = 1
	e = 606
	goto a
gN:
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[186])))
	QQ = m.G5
	QR = m.Env.PyDict_SetItem(m, aU, QP, QQ)
	a = m.M
	if !(0 <= QR) {
		cf = iC
		cg = bN
		ch = 0
		ci = aU
		goto x
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		cf = iC
		cg = bN
		ch = 0
		ci = aU
		goto x
	}
	xT = 0
	xU = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[219])))
	QT = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[220])))
	QU = m.Env.PyDict_SetItem(m, aG, QS, QT)
	a = m.M
	if QU < xT {
		fo = xT
		goto F
	}
	xV = 0
	xW = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[221])))
	QW = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[222])))
	QX = m.Env.PyDict_SetItem(m, aG, QV, QW)
	a = m.M
	if QX < xV {
		fo = xV
		goto F
	}
	xX = 0
	xY = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[186])))
	QZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[232])))
	Q0 = m.Env.PyDict_SetItem(m, aG, QY, QZ)
	a = m.M
	if Q0 < xX {
		fo = xX
		goto F
	}
	xZ = 0
	x0 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[92])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[233])))
	Q3 = m.Env.PyDict_SetItem(m, aG, Q1, Q2)
	a = m.M
	if Q3 < xZ {
		fo = xZ
		goto F
	}
	gL = 0
	fl = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[234])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[95])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[3])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[235])))
	bO = Fn6547(m, fl+774768, gL, Q4, gL, Q5, Q6, Q7)
	a = m.M
	if bO == gL {
		fo = gL
		goto F
	}
	Q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	Q9 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = iD
	x1 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < x1 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = x1 + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = aU
	x2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < x2 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = x2 + 1
gP:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aG
	x3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x3 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = x3 + 1
gQ:
	x4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < x4 {
		goto dG
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = x5
	if x5 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dG:
	x6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x6 {
		goto dH
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = x7
	if x7 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	d2 = Fn6546(m, bN, c+52, -2147483647)
	a = m.M
	x8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < x8 {
		goto dI
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = x9
	if x9 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dI:
	ya = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ya {
		goto dJ
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = yb
	if yb != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dJ:
	if d2 == 0 {
		goto dF
	}
	yc = 0
	yd = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[3])))
	Rb = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[234])))
	Rc = m.Env.PyDict_SetItem(m, Ra, Rb, d2)
	a = m.M
	if yc <= Rc {
		goto gR
	}
	v = 606
	w = d2
	x = yc
	goto f
F:
	iT = 606
	iU = aG
	iV = 0
	iW = aU
	iX = bN
	iY = fo
	goto aF
gR:
	ye = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ye {
		goto dK
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = yf
	if yf != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dK:
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		d = 1
		e = 670
		goto a
	}
	yg = 0
	yh = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[92])))
	Re = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[150])))
	Rf = m.Env.PyDict_SetItem(m, b7, Rd, Re)
	a = m.M
	if Rf < yg {
		yq = yg
		goto dL
	}
	gM = 0
	fm = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[237])))
	Rh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[95])))
	Ri = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[3])))
	Rj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[238])))
	b8 = Fn6547(m, fm+774784, gM, Rg, gM, Rh, Ri, Rj)
	a = m.M
	if b8 == gM {
		yq = gM
		goto dL
	}
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = b7
	fn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fn {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fn + 1
	if fn == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
av:
	yi = 0
	yj = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[3])))
	Rm = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[237])))
	Rn = m.Env.PyDict_SetItem(m, Rl, Rm, b8)
	a = m.M
	if yi <= Rn {
		goto gS
	}
	cf = 670
	cg = b8
	ch = 0
	ci = yi
	goto x
dL:
	yr = 0
	h = 670
	i = yr
	j = b7
	k = yq
	l = yr
	goto b
gS:
	yk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < yk {
		goto dM
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = yl
	if yl != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dM:
	d3 = m.Env.PyDict_New(m)
	a = m.M
	if d3 == 0 {
		goto c
	}
	ym = 0
	yn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[3])))
	Rp = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[239])))
	Rq = m.Env.PyDict_SetItem(m, Ro, Rp, d3)
	a = m.M
	if !(ym <= Rq) {
		cf = 1
		cg = d3
		ch = 0
		ci = ym
		goto x
	}
	yo = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < yo {
		goto r
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = yp
	if yp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	goto r
dR:
	Ry = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ry != 0 {
		goto r
	}
	Rz = m.G1
	RA = m.G3
	RB = *(*int32)(unsafe.Add(a, uint32(RA)))
	m.Env.PyErr_SetString(m, RB, Rz+92265)
	a = m.M
	goto r
dT:
	zE = 0
	goto dU
}
func Fn14021(m *base.Module, l0 int32) int32 {
	a := m.M
	var v0, h, v1, hI, v2, v3, v4, hJ, hK, eR, fw, hL, hM, hN, hO, hP int32
	var hQ, fx, v5, v6, v7, v8, fy, hR, fz, hS, v9, hT, fA, wa, hU, wb int32
	var hV, hW, hX, hY, hZ, h0, h1, fB, aP, ds, h2, h3, fC, wc, wd, cN int32
	var eS, b1, we, wf, h4, h5, wg, h6, h7, fD, dt, wh, wi, fE, eT, fF int32
	var fG, eU, eV, fH, fI, eW, fJ, wj, wk, h8, h9, eX, wl, eY, ia, ib int32
	var wm, ic, id, fK, eZ, ie, ig, ih, fL, fM, ii, ij, ik, il, im, fN int32
	var wn, wo, wp, in, wq, io, du, ip, iq, ir, is, wr, ws, fO, wt, wu int32
	var wv, it, iu, iv, iw, ix, iy, iz, ww, wx, fP, wy, iA, wz, wA, wB int32
	var iB, wC, dv, dw, iC, iD, iE, iF, iG, wD, iH, wE, wF, fQ, wG, iI int32
	var iJ, iK, fR, iL, iM, fS, iN, iO, iP, iQ, wH, wI, wJ, fT, wK, wL int32
	var wM, wN, fU, wO, wP, iR, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ int32
	var w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf int32
	var xg, xh, xi, xj, xk, xl, xm, a8, xn, xo, iS, cO, iT, iU, xp, xq int32
	var xr, iV, iW, fV, xs, xt, cP, iX, xu, xv, xw, iY, iZ, fW, xx, xy int32
	var cQ, i0, xz, xA, xB, i1, i2, e0, xC, xD, cR, i3, xE, xF, xG, i4 int32
	var i5, i6, xH, xI, b2, i7, xJ, i8, cS, i9, xK, xL, xM, ja, jb, jc int32
	var jd, je, xN, xO, b3, jf, xP, jg, cT, jh, xQ, xR, xS, ji, jj, jk int32
	var jl, fX, xT, xU, aQ, fY, xV, xW, fZ, xX, cU, jm, jn, xY, xZ, x0 int32
	var jo, jp, cV, jq, jr, x1, x2, x3, js, jt, cW, ju, jv, x4, x5, x6 int32
	var jw, jx, jy, jz, jA, x7, x8, b4, jB, x9, jC, cX, jD, ya, yb, yc int32
	var jE, jF, jG, jH, aB, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn int32
	var yo, yp, yq, cY, f0, jI, yr, ys, yt, jJ, jK, yu, yv, a9, yw, jL int32
	var yx, jM, yy, yz, b5, jN, jO, V, jP, jQ, jR, e1, q, f1, jS, jT int32
	var f2, s, f3, jU, yA, yB, l, yC, yD, jV, jW, yE, yF, cZ, b6, jX int32
	var jY, yG, yH, yI, jZ, yJ, yK, j0, j1, j2, j3, yL, yM, j4, j5, j6 int32
	var yN, yO, j7, j8, j9, e2, dx, yP, yQ, yR, yS, ba, yT, yU, yV, yW int32
	var ka, yX, yY, kb, kc, kd, ke, dy, f4, yZ, y0, bb, y1, kf, y2, kg int32
	var y3, y4, b7, kh, ki, f5, dz, y5, y6, y7, y8, c0, y9, b8, kj, kk int32
	var kl, km, za, zb, zc, kn, zd, ze, ko, kp, kq, kr, f6, f7, dA, zf int32
	var zg, zh, zi, b9, ks, zj, ca, kt, ku, zk, zl, zm, kv, zn, zo, kw int32
	var kx, ky, kz, kA, zp, zq, cb, zr, kB, kC, zs, zt, zu, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, zv, zw, bc, zx, kL, zy, kM, zz, zA, cc, e3 int32
	var kN, kO, kP, kQ, W, kR, kS, kT, kU, t, kV, kW, F, f8, f9, ga int32
	var kX, zB, zC, n, kY, zD, zE, kZ, k0, zF, zG, c1, cd, k1, k2, zH int32
	var zI, zJ, k3, zK, zL, k4, k5, k6, k7, zM, zN, k8, k9, la, zO, zP int32
	var lb, lc, ld, dB, zQ, zR, zS, zT, bd, le, zU, zV, zW, zX, lf, zY int32
	var zZ, lg, lh, li, lj, lk, z0, z1, be, z2, ll, z3, lm, z4, z5, ce int32
	var ln, lo, lp, dC, z6, z7, z8, z9, c2, Aa, cf, lq, lr, ls, lt, lu int32
	var Ab, Ac, Ad, lv, Ae, Af, lw, lx, ly, lz, gb, dD, Ag, Ah, Ai, Aj int32
	var cg, lA, Ak, ch, lB, lC, Al, Am, An, lD, Ao, Ap, lE, lF, lG, lH int32
	var Aq, Ar, ci, As, lI, lJ, At, Au, Av, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, Aw, Ax, X, aC, gc, gd, lS, Ay, Az, H, AA, lT, lU, AB, AC int32
	var ge, dE, AD, AE, AF, AG, bf, AH, AI, AJ, AK, lV, AL, AM, lW, lX int32
	var lY, lZ, gf, dF, AN, AO, AP, AQ, bg, AR, AS, AT, AU, l1, AV, AW int32
	var l2, l3, l4, l5, AX, AY, cj, AZ, l6, l7, A0, A1, A2, l8, l9, ma int32
	var mb, mc, md, me, mf, A3, A4, Y, aD, gg, gh, mg, A5, A6, I, A7 int32
	var mh, mi, A8, A9, gi, dG, Ba, Bb, Bc, Bd, bh, Be, Bf, Bg, Bh, mj int32
	var Bi, Bj, mk, ml, mm, mn, gj, dH, Bk, Bl, Bm, Bn, bi, Bo, Bp, Bq int32
	var Br, mo, Bs, Bt, mp, mq, mr, ms, Bu, Bv, ck, Bw, mt, mu, Bx, By int32
	var Bz, mv, mw, mx, my, mz, mA, mB, mC, mD, e4, BA, mE, BB, BC, Z int32
	var dI, mF, BD, BE, BF, BG, bj, BH, BI, BJ, BK, mG, BL, BM, mH, mI int32
	var mJ, mK, gk, dJ, BN, BO, BP, BQ, bk, BR, BS, BT, BU, mL, BV, BW int32
	var mM, mN, mO, mP, mQ, BX, BY, BZ, cl, B0, mR, mS, B1, B2, B3, mT int32
	var mU, mV, mW, B4, B5, bl, B6, B7, cm, mX, B8, B9, c3, aa, mY, mZ int32
	var m0, m1, m2, m3, m4, e5, ab, m5, m6, m7, aE, m8, gl, m9, Ca, Cb int32
	var J, na, Cc, Cd, nb, nc, gm, dK, Ce, Cf, Cg, Ch, bm, Ci, Cj, Ck int32
	var Cl, nd, Cm, Cn, ne, nf, ng, nh, gn, dL, Co, Cp, Cq, Cr, bn, Cs int32
	var Ct, Cu, Cv, ni, Cw, Cx, nj, nk, nl, nm, Cy, Cz, cn, CA, nn, no int32
	var CB, CC, CD, np, nq, nr, ns, nt, nu, nv, nw, CE, CF, bo, gp, CG int32
	var CH, co, nx, ny, nz, nA, CI, CJ, c4, af, nB, nC, nD, nE, nF, nG int32
	var nH, e6, ac, nI, nJ, gq, aF, gr, nK, CK, CL, K, nL, CM, CN, nM int32
	var nN, nO, dM, CO, CP, CQ, CR, bp, CS, CT, CU, CV, nP, CW, CX, nQ int32
	var nR, nS, nT, nU, dN, CY, CZ, C0, C1, bq, C2, C3, C4, C5, nV, C6 int32
	var C7, nW, nX, nY, nZ, C8, C9, cp, Da, n0, n1, Db, Dc, Dd, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, dO, oa, De, Df, Dg, Dh, cq, Di, ob, Dj int32
	var Dk, Dl, oc, od, dP, oe, Dm, Dn, Do, Dp, cr, Dq, of, Dr, Ds, Dt int32
	var og, oh, Du, Dv, c5, ag, oi, oj, ok, L, ol, om, on, gs, ah, gt int32
	var oo, Dw, Dx, u, op, Dy, Dz, oq, or, gu, os, dQ, DA, DB, DC, DD int32
	var br, DE, DF, DG, DH, ot, DI, DJ, ou, ov, ow, gv, ox, dR, DK, DL int32
	var DM, DN, bs, DO, DP, DQ, DR, oy, DS, DT, oz, oA, oB, gw, oC, dS int32
	var DU, DV, DW, DX, bt, DY, DZ, D0, D1, oD, D2, D3, oE, oF, oG, oH int32
	var D4, D5, cs, e7, e8, e9, fa, oI, D6, oJ, D7, D8, D9, oK, oL, oM int32
	var oN, oO, oP, oQ, oR, Ea, Eb, c6, oS, gx, ai, oT, oU, oV, N, oW int32
	var oX, gy, dT, aj, gz, oY, Ec, Ed, v, oZ, Ee, Ef, o0, o1, gA, dU int32
	var Eg, Eh, Ei, Ej, bu, Ek, El, Em, En, o2, Eo, Ep, o3, o4, o5, o6 int32
	var dV, Eq, Er, Es, Et, bv, Eu, Ev, Ew, Ex, o7, Ey, Ez, o8, o9, pa int32
	var pb, dW, EA, EB, EC, ED, bw, EE, EF, EG, EH, pc, EI, EJ, pd, pe int32
	var pf, EK, EL, ct, EM, pg, EN, EO, EP, ph, pi, pj, pk, pl, pm, pn int32
	var po, EQ, ER, c7, gB, pp, ak, pq, pr, ps, G, pt, pu, ad, pv, fb int32
	var pw, px, ES, p, py, ET, EU, pz, pA, EV, EW, EX, pB, EY, EZ, E0 int32
	var E1, pC, pD, gC, dX, E2, E3, E4, E5, bx, E6, E7, E8, E9, pE, Fa int32
	var Fb, pF, pG, pH, gD, dY, Fc, Fd, Fe, Ff, by, Fg, Fh, Fi, Fj, pI int32
	var Fk, Fl, pJ, pK, pL, gE, dZ, Fm, Fn, Fo, Fp, bz, Fq, Fr, Fs, Ft int32
	var pM, Fu, Fv, pN, pO, pP, Fw, Fx, cu, Fy, pQ, Fz, FA, FB, pR, pS int32
	var pT, pU, pV, pW, pX, pY, FC, FD, c8, al, pZ, p0, p1, fc, aG, p2 int32
	var p3, gF, aX, gG, p4, FE, FF, aR, FG, FH, p5, p6, FI, FJ, p7, p8 int32
	var p9, FK, FL, qa, gH, FM, FN, cv, FO, qb, qc, FP, FQ, FR, qd, qe int32
	var qf, qg, qh, qi, qj, qk, FS, FT, c9, am, ql, qm, qn, aH, qo, qp int32
	var qq, gI, aY, gJ, qr, FU, FV, aS, qs, FW, FX, qt, qu, FY, FZ, qv int32
	var qw, qx, F0, F1, qy, gK, qz, F2, F3, cw, F4, qA, F5, F6, F7, qB int32
	var qC, qD, qE, qF, qG, qH, qI, F8, F9, da, qJ, gL, an, qK, qL, qM int32
	var O, qN, qO, gM, d0, ao, gN, qP, Ga, Gb, w, qQ, Gc, Gd, qR, qS int32
	var gO, d1, Ge, Gf, Gg, Gh, bA, Gi, Gj, Gk, Gl, qT, Gm, Gn, qU, qV int32
	var qW, gP, d2, Go, Gp, Gq, Gr, bB, Gs, Gt, Gu, Gv, qX, Gw, Gx, qY int32
	var qZ, q0, gQ, d3, Gy, Gz, GA, GB, bC, GC, GD, GE, GF, q1, GG, GH int32
	var q2, q3, q4, GI, GJ, cx, GK, q5, GL, GM, GN, q6, q7, q8, q9, ra int32
	var rb, rc, rd, gR, d4, GO, GP, GQ, GR, cy, GS, re, GT, GU, GV, rf int32
	var rg, GW, GX, db, rh, ri, GY, GZ, G2, rj, rk, rl, fd, G4, rm, Ha int32
	var Hb, k, gS, d5, Hc, rn, Hd, He, Hf, dc, Hg, ro, Hh, Hi, cz, rp int32
	var rq, Hj, Hk, Hl, rr, Hm, Hn, rs, rt, ru, rv, fe, rw, d6, Ho, Hp int32
	var Hq, Hr, bD, Hs, Ht, Hu, Hv, rx, Hw, Hx, ry, rz, rA, rB, ff, rC int32
	var d7, Hy, Hz, HA, HB, bE, HC, HD, HE, HF, rD, HG, HH, rE, rF, rG int32
	var rH, fg, rI, d8, HI, HJ, HK, HL, bF, HM, HN, HO, HP, rJ, HQ, HR int32
	var rK, rL, rM, rN, fh, rO, d9, HS, HT, HU, HV, bG, HW, HX, HY, HZ int32
	var rP, H0, H1, rQ, rR, rS, rT, fi, rU, ea, H2, H3, H4, H5, bH, H6 int32
	var H7, H8, H9, rV, Ia, Ib, rW, rX, rY, rZ, fj, r0, eb, Ic, Id, Ie int32
	var If, a4, Ig, Ih, gT, r1, Ii, Ij, Ik, r2, Il, Im, r3, r4, r5, r6 int32
	var r7, In, Io, r8, Ip, cA, Iq, r9, sa, Ir, Is, It, sb, sc, sd, se int32
	var Iu, Iv, cB, gU, sf, Iw, Ix, dd, ap, sg, sh, si, sj, sk, sl, aT int32
	var sm, sn, gV, ec, a5, gW, so, Iy, Iz, ae, sp, IA, IB, sq, sr, gX int32
	var ed, IC, ID, IE, IF, bI, IG, IH, II, IJ, ss, IK, IL, st, su, sv int32
	var gY, ee, IM, IN, IO, IP, bJ, IQ, IR, IS, IT, sw, IU, IV, sx, sy int32
	var sz, gZ, ef, IW, IX, IY, IZ, bK, I0, I1, I2, I3, sA, I4, I5, sB int32
	var sC, sD, I6, I7, cC, I8, sE, I9, Ja, Jb, bL, bM, sF, sG, sH, sI int32
	var sJ, sK, sL, sM, Jc, Jd, cD, g0, sN, Je, Jf, de, aq, sO, sP, sQ int32
	var sR, sS, sT, aZ, sU, sV, sW, sX, fk, bN, sY, g1, sZ, Jg, Jh, o int32
	var s0, Ji, Jj, s1, s2, s3, s4, g2, eg, Jk, Jl, Jm, Jn, df, Jo, s5 int32
	var Jp, Jq, cE, s6, s7, Jr, Js, Jt, s8, Ju, Jv, s9, ta, tb, tc, eh int32
	var Jw, Jx, Jy, Jz, bO, JA, JB, JC, JD, td, JE, JF, te, tf, tg, g3 int32
	var ei, JG, JH, JI, JJ, bP, JK, JL, JM, JN, th, JO, JP, ti, tj, tk int32
	var g4, ej, JQ, JR, JS, JT, bQ, JU, JV, JW, JX, tl, JY, JZ, tm, tn int32
	var to, tp, ek, J0, J1, J2, J3, bR, J4, J5, J6, J7, tq, J8, J9, tr int32
	var ts, tt, tu, el, Ka, Kb, Kc, Kd, bS, Ke, Kf, Kg, Kh, tv, Ki, Kj int32
	var tw, tx, ty, tz, em, Kk, Kl, Km, Kn, bT, Ko, Kp, Kq, Kr, tA, Ks int32
	var Kt, tB, tC, tD, Ku, Kv, cF, Kw, tE, Kx, Ky, Kz, tF, tG, tH, tI int32
	var tJ, tK, tL, tM, KA, KB, cG, g5, tN, KC, KD, dg, ar, tO, tP, tQ int32
	var tR, tS, tT, aU, tU, tV, g6, en, a6, g7, tW, KE, KF, y, tX, KG int32
	var KH, tY, tZ, g8, eo, KI, KJ, KK, KL, a7, KM, KN, g9, t0, KO, KP int32
	var KQ, t1, KR, KS, t2, t3, t4, ha, ep, KT, KU, KV, KW, bU, KX, KY int32
	var KZ, K0, t5, K1, K2, t6, t7, t8, hb, eq, K3, K4, K5, K6, bV, K7 int32
	var K8, K9, La, t9, Lb, Lc, ua, ub, uc, ud, er, Ld, Le, Lf, Lg, bW int32
	var Lh, Li, Lj, Lk, ue, Ll, Lm, uf, ug, uh, ui, es, Ln, Lo, Lp, Lq int32
	var bX, Lr, Ls, Lt, Lu, uj, Lv, Lw, uk, ul, um, Lx, Ly, cH, Lz, un int32
	var LA, LB, LC, uo, up, uq, ur, us, ut, uu, uv, LD, LE, dh, hc, uw int32
	var as, ux, uy, uz, P, uA, uB, at, fl, hd, uC, LF, LG, x, uD, LH int32
	var LI, uE, uF, he, et, LJ, LK, LL, LM, bY, LN, LO, LP, LQ, uG, LR int32
	var LS, uH, uI, uJ, hf, eu, LT, LU, LV, LW, bZ, LX, LY, LZ, L0, uK int32
	var L3, L5, uL, uM, uN, hg, ev, L7, Ma, Mb, Mc, b0, Md, Me, Mf, Mg int32
	var uO, Mh, Mi, uP, uQ, uR, Mj, Mk, cI, Ml, uS, Mm, Mn, Mo, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, di, u1, u2, Mp, Mq, Mr, u3, u4, aV, aW int32
	var u5, au, av, u6, u7, u8, u9, va, hh, fm, vb, vc, hi, vd, hj, hk int32
	var hl, hm, ve, vf, hn, vg, vh, vi, vj, vk, vl, ho, vm, hp, vn, fn int32
	var fo, fp, fq, fr, vo, dj, dk, dl, vp, ew, ex, fs, ft, fu, vq, hq int32
	var hr, hs, ht, vr, vs, vt, vu, Q, R, S, T, U, vv, vw, hu, hv int32
	var hw, hx, aw, ax, ay, az, aA, vx, dm, dn, do, dp, vy, dq, dr, vz int32
	var a0, a1, a2, a3, vA, aI, aJ, aK, aL, aM, aN, aO, vB, b, c, d int32
	var e, f, g, vC, vD, ey, z, A, B, C, r, D, E, vE, vF, hy int32
	var hz, hA, hB, hC, hD, ez, eA, eB, eC, eD, eE, vG, vH, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, vI, vJ, cJ, eP, eQ, cK, vK, vL, vM int32
	var vN, cL, cM, vO, vP, vQ, Ms, Mt, Mu, hE, hF, vR, vS, vT, vU, i int32
	var j, Mv, vV, Mw, Mx, hG, vW, fv, My, vX, vY, Mz, MA, MB, MC, MD int32
	var ME, vZ, hH int32
	var MF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v9, yT, y9, zj, zr, zU, Aa, Ak, As, AH, AR, AZ, Be, Bo, Bw, BH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BR, B0, Ci, Cs, CA, CS, C2, Da, Di, Dq, DE, DO, DY, D6, Ek, Eu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EE, EM, E6, Fg, Fq, Fy, FO, F4, Gi, Gs, GC, GK, GS, Hg, Hs, HC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HM, HW, H6, Ig, Iq, IG, IQ, I0, I8, Jo, JA, JK, JU, J4, Ke, Ko
	_, _, _, _, _, _, _, _, _, _, _ = Kw, KM, KX, K7, Lh, Lr, Lz, LN, LX, Md, Ml
	v0 = m.G0
	h = v0 - 256
	m.G0 = h
	v1 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[240])))
	if hI == 0 {
		goto dv
	}
	if hI != l0 {
		goto dw
	}
	hH = 0
F:
	m.G0 = h + 256
	return hH
dv:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hJ + 1
dx:
	hK = m.G1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[240]))) = l0
	eR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[241]))) = eR
	fw = 0
	if eR != 0 {
		goto dy
	}
	i = fw
	j = 1
b:
	Mv = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[240])))
	if vV == 0 {
		goto dz
	}
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[241])))
	if i^1|base.B2i32(Mx == 0) != 0 {
		fv = vV
		goto dA
	}
	hG = m.G1
	Fn14065(m, hG+93800, j, hG+2827)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[240])))
	if vW == 0 {
		goto l
	}
	fv = vW
dA:
	My = m.G1
	*(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[240]))) = 0
	vX = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < vX {
		goto l
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = vY
	if vY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
l:
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[240])))
	if ME != 0 {
		goto dB
	}
	vZ = -1
dC:
	hH = vZ
	goto F
dw:
	v2 = m.G1
	v3 = m.G6
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	m.Env.PyErr_SetString(m, v4, v2+124358)
	a = m.M
	hH = -1
	goto F
dy:
	hL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < hL {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = hL + 1
dD:
	hM = m.G1
	hN = m.Env.PyImport_AddModuleRef(m, hM+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[242]))) = hN
	if hN == 0 {
		i = fw
		j = 1
		goto b
	}
	hO = m.G1
	hP = m.Env.PyImport_AddModuleRef(m, hO+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[243]))) = hP
	if hP == 0 {
		i = fw
		j = 1
		goto b
	}
	hQ = 0
	fx = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[240])))
	v6 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[242])))
	v7 = m.Env.PyObject_SetAttrString(m, v5, fx+106005, v6)
	a = m.M
	if !(hQ <= v7) {
		i = hQ
		j = 1
		goto b
	}
	v8 = m.G7
	fy = *(*int32)(unsafe.Add(a, uint32(v8)))
	if fy&-65536 == 51314688 {
		goto dE
	}
	hR = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(fy) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(fy)>>(uint(hR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = fz + 93805
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = fz + 61814
	hS = h + 48
	v9 = m.Env.PyOS_snprintf(m, hS, int32(200), fz+92658, h+hR)
	a = m.M
	hT = 1
	fA = 0
	wa = m.Env.PyErr_WarnEx(m, fA, hS, hT)
	a = m.M
	if wa < fA {
		i = fA
		j = hT
		goto b
	}
dE:
	hU = 0
	wb = m.G1
	hV = m.Env.PyTuple_New(m, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[244]))) = hV
	if hV == 0 {
		i = hU
		j = 1
		goto b
	}
	hW = 0
	hX = m.G1
	hY = m.Env.PyBytes_FromStringAndSize(m, hX+125401, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[245]))) = hY
	if hY == 0 {
		i = hW
		j = 1
		goto b
	}
	hZ = 0
	h0 = m.G1
	h1 = m.Env.PyUnicode_FromStringAndSize(m, h0+125401, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[246]))) = h1
	if h1 == 0 {
		i = hZ
		j = 1
		goto b
	}
	fB = 0
	aP = m.Env.PyBytes_FromStringAndSize(m, fB, int32(8949))
	a = m.M
	if aP == fB {
		i = fB
		j = 1
		goto b
	}
	ds = aP + 16
	h2 = 0
	h3 = h2
	fC = h2
dF:
	wc = m.G1
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(wc+637664+fC))))
	cN = h3
	eS = wd | 65280
	b1 = fC + 1
dG:
	if eS&1 == 0 {
		goto dH
	}
	we = m.G1
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(we+637664+b1))))
	*(*uint8)(unsafe.Add(a, uint32(ds+cN))) = uint8(wf)
	h4 = 1
	eU = cN + h4
	eV = b1 + h4
dI:
	if 8949 <= uint32(eU) {
		goto dJ
	}
	if eS&512 == 0 {
		h3 = eU
		fC = eV
		goto dF
	}
	cN = eU
	eS = int32(uint32(eS) >> 1)
	b1 = eV
	goto dG
dJ:
	if eV != 4414 {
		goto dK
	}
	fH = 0
	fI = fH
	eW = fH
	fJ = fH
dL:
	wj = m.G1
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(wj+636384+eW))))
	h8 = wk & 511
	h9 = 0
	eX = m.Env.PyUnicode_DecodeUTF8(m, ds+fI, h8, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eX
	if eX == h9 {
		eY = eX
		goto G
	}
	if uint32(fJ) < 31 {
		eY = eX
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	wl = *(*int32)(unsafe.Add(a, uint32(h)+48))
	eY = wl
G:
	if eY != 0 {
		goto dM
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ia {
		goto v
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ib
	if ib != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	i = 0
	j = 1
	goto b
dH:
	h5 = b1 + 2
	wg = m.G1
	h6 = wg + 637664 + b1
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(h6))))
	fD = h7 & 255
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h6+1))))
	if h7 <= -1 {
		goto dN
	}
	fE = h5
	eT = dt
	fF = fD
H:
	fG = eT + 3
	if fG == 0 {
		goto dO
	}
	base.MemoryCopy(m, ds+cN, ds+(cN-(fF+eT))+-3, fG)
dO:
	eU = fG + cN
	eV = fE
	goto dI
dN:
	if !(base.I32_extend8_s(dt) < 0) {
		fE = h5
		eT = dt & 31
		fF = dt<<2&384 + fD
		goto H
	}
	wh = m.G1
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(wh+637664+b1+2))))
	fE = b1 + 3
	eT = wi
	fF = dt<<7&16256 + fD
	goto H
I:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	i = vT
	j = vU
	goto b
dK:
	Ms = m.G1
	Mt = m.G6
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	m.Env.PyErr_SetString(m, Mu, Ms+90949)
	a = m.M
	hE = 1
	hF = 0
	vR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < vR {
		i = hF
		j = hE
		goto b
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = vS
	if vS != 0 {
		i = hF
		j = hE
		goto b
	}
	vT = hF
	vU = hE
	goto I
dP:
	fK = ic
	eZ = -192
dQ:
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+637472+eZ+192))))
	ih = m.Env.PyBytes_FromStringAndSize(m, ds+fK, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie+1019348+eZ+1904))) = ih
	if ih != 0 {
		goto dR
	}
	fL = 1
	fM = 0
	ii = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ii {
		i = fM
		j = fL
		goto b
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ij
	if ij == 0 {
		vT = fM
		vU = fL
		goto I
	}
	i = fM
	j = fL
	goto b
dM:
	wm = m.G1
	*(*int32)(unsafe.Add(a, uint32(wm+1019348+eW+628))) = eY
	ic = fI + h8
	id = fJ + 1
	if id != 271 {
		fI = ic
		eW = eW + 4
		fJ = id
		goto dL
	}
	goto dP
dS:
	il = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < il {
		goto J
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = im
	if im != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	fN = 628
dT:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn+1019348+fN)))
	wp = m.Env.PyObject_Hash(m, wo)
	a = m.M
	if wp == -1 {
		goto v
	}
	in = fN + 4
	if in != 1904 {
		fN = in
		goto dT
	}
	wq = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = wq
	io = 1
	du = m.Env.PyTuple_Pack(m, io, h)
	a = m.M
	if du == 0 {
		goto dU
	}
	ip = m.G1
	iq = Fn14022(m, 0, ip+900752, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[247]))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ir {
		fO = iq
		goto dV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = is
	if is != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dW:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[247])))
	fO = ws
dV:
	if fO != 0 {
		it = fO
		goto K
	}
dU:
	wt = m.Env.PyErr_Occurred(m)
	a = m.M
	if wt == 0 {
		goto dX
	}
	i = io
	j = 1
	goto b
dR:
	ik = eZ + 4
	if ik != 0 {
		fK = fK + ig
		eZ = ik
		goto dQ
	}
	goto dS
K:
	iu = m.G1
	iv = 0
	iw = Fn14022(m, it, iu+900840, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[248]))) = iw
	if iw == iv {
		goto dY
	}
	ix = m.G1
	iy = 0
	iz = Fn14022(m, iy, ix+900860, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[249]))) = iz
	if iz != 0 {
		goto dZ
	}
dY:
	ww = m.Env.PyErr_Occurred(m)
	a = m.M
	if ww != 0 {
		goto c
	}
dZ:
	wx = m.Env.PyErr_Occurred(m)
	a = m.M
	if wx != 0 {
		goto c
	}
	fP = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[247])))
	iA = Fn14022(m, wy, fP+901440, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[250]))) = iA
	if iA != 0 {
		goto d0
	}
	wz = m.Env.PyErr_Occurred(m)
	a = m.M
	if wz != 0 {
		goto c
	}
d0:
	wA = m.Env.PyErr_Occurred(m)
	a = m.M
	if wA != 0 {
		goto c
	}
	wB = m.Env.PyErr_Occurred(m)
	a = m.M
	if wB != 0 {
		goto c
	}
	iB = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if iB == 0 {
		goto r
	}
	wC = m.G1
	dv = m.Env.PyUnicode_FromStringAndSize(m, wC+114226, int32(9))
	a = m.M
	if dv == 0 {
		goto r
	}
	dw = m.Env.PyObject_GetItem(m, iB, dv)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iC {
		goto L
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iD
	if iD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
L:
	if dw == 0 {
		goto r
	}
	iE = m.Env.PyObject_IsTrue(m, dw)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iF {
		goto M
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iG
	if iG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
M:
	if iE == -1 {
		goto r
	}
	wD = m.G1
	*(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[251]))) = iE
d1:
	fQ = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[247])))
	iI = 0
	iJ = Fn14022(m, wG, fQ+901864, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[252]))) = iJ
	if iJ == iI {
		goto w
	}
	iK = m.G1
	fR = 0
	iL = Fn14022(m, fR, iK+901884, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[253]))) = iL
	if iL == fR {
		goto w
	}
	iM = m.G1
	fS = 0
	iN = Fn14022(m, fS, iM+901904, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[254]))) = iN
	if iN == fS {
		goto w
	}
	iO = m.G1
	iP = 0
	iQ = Fn14022(m, iP, iO+901924, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[255]))) = iQ
	if iQ != 0 {
		goto d2
	}
w:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		goto c
	}
d2:
	wI = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[256])))
	if wJ == 0 {
		goto d3
	}
	fT = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[240])))
	wL = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[257])))
	wM = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[258])))
	wN = m.Env.PyObject_SetAttr(m, wK, wL, wM)
	a = m.M
	if wN < 0 {
		goto c
	}
d3:
	fU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fU == 0 {
		goto c
	}
	wO = m.G1
	wP = m.Env.PyDict_GetItemString(m, fU, wO+93805)
	a = m.M
	if wP != 0 {
		goto d4
	}
	iR = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[240])))
	wR = m.Env.PyDict_SetItemString(m, fU, iR+93805, wQ)
	a = m.M
	if wR < 0 {
		goto c
	}
d4:
	wS = Fn14023(m)
	a = m.M
	if wS < 0 {
		goto c
	}
	wT = Fn14024(m)
	a = m.M
	if wT < 0 {
		goto c
	}
	wU = Fn14025(m)
	a = m.M
	if wU < 0 {
		goto c
	}
	wV = Fn14026(m)
	a = m.M
	if wV < 0 {
		goto c
	}
	wW = Fn14027(m)
	a = m.M
	if wW < 0 {
		goto c
	}
	wX = Fn14028(m)
	a = m.M
	if wX < 0 {
		goto c
	}
	wY = Fn14029(m)
	a = m.M
	if wY < 0 {
		goto c
	}
	wZ = Fn14030(m)
	a = m.M
	if wZ < 0 {
		goto c
	}
	w0 = Fn14031(m)
	a = m.M
	if w0 < 0 {
		goto c
	}
	w1 = Fn14032(m)
	a = m.M
	if w1 < 0 {
		goto c
	}
	w2 = Fn14033(m)
	a = m.M
	if w2 < 0 {
		goto c
	}
	w3 = Fn14034(m)
	a = m.M
	if w3 < 0 {
		goto c
	}
	w4 = Fn14035(m)
	a = m.M
	if w4 < 0 {
		goto c
	}
	w5 = Fn14036(m)
	a = m.M
	if w5 < 0 {
		goto c
	}
	w6 = Fn14037(m)
	a = m.M
	if w6 < 0 {
		goto c
	}
	w7 = Fn14038(m)
	a = m.M
	if w7 < 0 {
		goto c
	}
	w8 = Fn14039(m)
	a = m.M
	if w8 < 0 {
		goto c
	}
	w9 = Fn14040(m)
	a = m.M
	if w9 < 0 {
		goto c
	}
	xa = Fn14041(m)
	a = m.M
	if xa < 0 {
		goto c
	}
	xb = Fn14042(m)
	a = m.M
	if xb < 0 {
		goto c
	}
	xc = Fn14043(m)
	a = m.M
	if xc < 0 {
		goto c
	}
	xd = Fn14044(m)
	a = m.M
	if xd < 0 {
		goto c
	}
	xe = Fn14045(m)
	a = m.M
	if xe < 0 {
		goto c
	}
	xf = Fn14046(m)
	a = m.M
	if xf < 0 {
		goto c
	}
	xg = Fn14047(m)
	a = m.M
	if xg < 0 {
		goto c
	}
	xh = Fn14048(m)
	a = m.M
	if xh < 0 {
		goto c
	}
	xi = Fn14049(m)
	a = m.M
	if xi < 0 {
		goto c
	}
	xj = Fn14050(m)
	a = m.M
	if xj < 0 {
		goto c
	}
	xk = Fn14051(m)
	a = m.M
	if xk < 0 {
		goto c
	}
	xl = Fn14052(m)
	a = m.M
	if xl < 0 {
		goto c
	}
	xm = Fn14053(m)
	a = m.M
	if xm < 0 {
		goto c
	}
	a8 = 1
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[259])))
	iS = 0
	cO = Fn14054(m, xo, iS, iS)
	a = m.M
	if cO != 0 {
		goto d5
	}
	i = a8
	j = 3
	goto b
dX:
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[247])))
	it = wv
	goto K
c:
	vQ = 1
	i = vQ
	j = vQ
	goto b
r:
	iH = 1
	wE = m.G1
	*(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[251]))) = iH
	wF = m.Env.PyErr_Occurred(m)
	a = m.M
	if wF == 0 {
		goto d1
	}
	i = iH
	j = 1
	goto b
d5:
	iT = 0
	iU = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[241])))
	xq = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[259])))
	xr = m.Env.PyDict_SetItem(m, xp, xq, cO)
	a = m.M
	if iT <= xr {
		goto d6
	}
	aL = cO
	aM = 3
	aN = iT
	aO = 0
i:
	vB = 0
	b = aL
	c = aM
	d = aN
	e = vB
	f = vB
	g = aO
a:
	vC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < vC {
		goto N
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = vD
	if vD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	ey = 0
	if f == ey {
		hy = ey
		hz = c
		hA = d
		hB = e
		hC = g
		hD = ey
		goto d7
	}
	z = c
	A = ey
	B = d
	C = e
	r = f
	D = g
	E = ey
d:
	vE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < vE {
		goto O
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = vF
	if vF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	hy = A
	hz = z
	hA = B
	hB = C
	hC = D
	hD = E
d7:
	if hB == 0 {
		eF = hy
		eG = hz
		eH = hA
		eI = hC
		eJ = hD
		goto x
	}
	ez = hy
	eA = hz
	eB = hA
	eC = hB
	eD = hC
	eE = hD
P:
	vG = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < vG {
		eF = ez
		eG = eA
		eH = eB
		eI = eD
		eJ = eE
		goto x
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = vH
	if vH != 0 {
		eF = ez
		eG = eA
		eH = eB
		eI = eD
		eJ = eE
		goto x
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	eF = ez
	eG = eA
	eH = eB
	eI = eD
	eJ = eE
x:
	if eI == 0 {
		cJ = eF
		eP = eG
		eQ = eH
		cK = eJ
		goto y
	}
	eK = eF
	eL = eG
	eM = eH
	eN = eI
	eO = eJ
Q:
	vI = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < vI {
		cJ = eK
		eP = eL
		eQ = eM
		cK = eO
		goto y
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = vJ
	if vJ != 0 {
		cJ = eK
		eP = eL
		eQ = eM
		cK = eO
		goto y
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	cJ = eK
	eP = eL
	eQ = eM
	cK = eO
y:
	if cK == 0 {
		goto z
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vK {
		goto z
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vL
	if vL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
z:
	if cJ == 0 {
		goto A
	}
	vM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < vM {
		goto A
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = vN
	if vN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	if eQ == 0 {
		i = a8
		j = eP
		goto b
	}
	cL = eP
	cM = eQ
s:
	vO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < vO {
		i = a8
		j = cL
		goto b
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = vP
	if vP != 0 {
		i = a8
		j = cL
		goto b
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	i = a8
	j = cL
	goto b
d6:
	iV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < iV {
		goto R
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = iW
	if iW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
R:
	fV = 0
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[260])))
	cP = Fn14054(m, xt, fV, fV)
	a = m.M
	if cP == 0 {
		i = a8
		j = 4
		goto b
	}
	iX = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[241])))
	xv = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[260])))
	xw = m.Env.PyDict_SetItem(m, xu, xv, cP)
	a = m.M
	if !(0 <= xw) {
		aL = cP
		aM = 4
		aN = fV
		aO = 0
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto S
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
S:
	fW = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[261])))
	cQ = Fn14054(m, xy, fW, fW)
	a = m.M
	if cQ == 0 {
		i = a8
		j = 5
		goto b
	}
	i0 = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[241])))
	xA = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[261])))
	xB = m.Env.PyDict_SetItem(m, xz, xA, cQ)
	a = m.M
	if !(0 <= xB) {
		aL = cQ
		aM = 5
		aN = fW
		aO = 0
		goto i
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i1 {
		goto T
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i2
	if i2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
T:
	e0 = 0
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[262])))
	cR = Fn14054(m, xD, e0, e0)
	a = m.M
	if cR == 0 {
		i = a8
		j = 6
		goto b
	}
	i3 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[241])))
	xF = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[262])))
	xG = m.Env.PyDict_SetItem(m, xE, xF, cR)
	a = m.M
	if !(0 <= xG) {
		aL = cR
		aM = 6
		aN = e0
		aO = 0
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < i4 {
		goto U
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = i5
	if i5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	i6 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[264])))
	b2 = Fn14054(m, xI, h+48, 1)
	a = m.M
	if b2 == 0 {
		i = 1
		j = 7
		goto b
	}
	i7 = 7
	xJ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[263])))
	cS = Fn14055(m, b2, i8)
	a = m.M
	if cS == 0 {
		aI = b2
		aJ = i7
		aK = e0
		goto h
	}
	i9 = 0
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[241])))
	xM = m.Env.PyDict_SetItem(m, xL, i8, cS)
	a = m.M
	if xM < i9 {
		a0 = b2
		a1 = i7
		a2 = cS
		a3 = i9
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ja {
		goto V
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jb
	if jb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	jc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jc {
		goto W
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jd
	if jd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
W:
	je = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[266])))
	b3 = Fn14054(m, xO, h+48, 1)
	a = m.M
	if b3 != 0 {
		goto d8
	}
	i = 1
	j = 8
	goto b
h:
	aL = aI
	aM = aJ
	aN = aK
	aO = 0
	goto i
j:
	vA = 0
	b = a0
	c = a1
	d = vA
	e = vA
	f = a2
	g = a3
	goto a
d8:
	jf = 8
	xP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[265])))
	cT = Fn14055(m, b3, jg)
	a = m.M
	if cT == 0 {
		dq = b3
		dr = jf
		goto n
	}
	jh = 0
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[241])))
	xS = m.Env.PyDict_SetItem(m, xR, jg, cT)
	a = m.M
	if xS < jh {
		a0 = b3
		a1 = jf
		a2 = cT
		a3 = jh
		goto j
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
X:
	jk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Y:
	fX = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = xT
	MF = *(*int64)(unsafe.Add(a, uint32(fX)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = MF
	xU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[269])))
	aQ = Fn14054(m, xU, h+48, 3)
	a = m.M
	if aQ != 0 {
		goto d9
	}
	i = 1
	j = 9
	goto b
n:
	vz = 0
	aL = dq
	aM = dr
	aN = vz
	aO = vz
	goto i
d9:
	fY = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[270])))
	xW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[268])))
	fZ = 9
	xX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[267])))
	cU = Fn14055(m, aQ, xX)
	a = m.M
	if cU == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	jm = 0
	jn = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[241])))
	xZ = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[271])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, cU)
	a = m.M
	if jm <= x0 {
		goto ea
	}
	e7 = aQ
	e8 = 10
	e9 = jm
	fa = cU
B:
	oI = 0
	b = e7
	c = e8
	d = e9
	e = oI
	f = fa
	g = oI
	goto a
o:
	vy = 0
	b = dm
	c = dn
	d = do
	e = dp
	f = vy
	g = vy
	goto a
f:
	vx = 0
	z = aw
	A = vx
	B = vx
	C = ax
	r = ay
	D = az
	E = aA
	goto d
C:
	aw = hu
	ax = hv
	ay = hw
	az = hx
	aA = 0
	goto f
Z:
	z = 51
	A = 0
	B = n
	C = vw
	r = F
	D = t
	E = 0
	goto d
e:
	vv = 0
	z = Q
	A = vv
	B = R
	C = S
	r = T
	D = U
	E = vv
	goto d
aa:
	z = 59
	A = 0
	B = n
	C = vt
	r = F
	D = t
	E = vu
	goto d
ab:
	z = 59
	A = vr
	B = n
	C = 0
	r = F
	D = t
	E = vs
	goto d
D:
	Q = hq
	R = hr
	S = 0
	T = hs
	U = ht
	goto e
t:
	vq = 0
	eK = vq
	eL = fs
	eM = vq
	eN = ft
	eO = fu
	goto Q
q:
	fs = ew
	ft = ex
	fu = 0
	goto t
p:
	vp = 0
	aw = dj
	ax = vp
	ay = dk
	az = dl
	aA = vp
	goto f
u:
	vo = 0
	z = fn
	A = vo
	B = fo
	C = vo
	r = fp
	D = fq
	E = fr
	goto d
ac:
	aL = hp
	aM = vn
	aN = 0
	aO = hp
	goto i
ad:
	vm = 0
	eK = vm
	eL = vl
	eM = ho
	eN = ho
	eO = vm
	goto Q
ae:
	aw = vh
	ax = 0
	ay = vi
	az = vj
	aA = vk
	goto f
eb:
	D6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	oJ = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[241])))
	D8 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[272])))
	D9 = m.Env.PyDict_SetItem(m, D7, D8, cs)
	a = m.M
	if 0 <= D9 {
		goto ec
	}
	b = u
	c = oH
	d = ah
	e = 0
	f = L
	g = cs
	goto a
ea:
	jo = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jo {
		goto af
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = jp
	if jp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
af:
	cV = Fn14055(m, aQ, xW)
	a = m.M
	if cV == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	jq = 0
	jr = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[241])))
	x2 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[273])))
	x3 = m.Env.PyDict_SetItem(m, x1, x2, cV)
	a = m.M
	if !(jq <= x3) {
		e7 = aQ
		e8 = 11
		e9 = jq
		fa = cV
		goto B
	}
	js = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < js {
		goto ag
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jt
	if jt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ag:
	cW = Fn14055(m, aQ, xV)
	a = m.M
	if cW == 0 {
		dq = aQ
		dr = fZ
		goto n
	}
	ju = 0
	jv = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[241])))
	x5 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[274])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, cW)
	a = m.M
	if !(ju <= x6) {
		e7 = aQ
		e8 = 12
		e9 = ju
		fa = cW
		goto B
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jw {
		goto ah
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jx
	if jx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ah:
	jy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jy {
		goto ai
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jz
	if jz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	jA = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[276])))
	b4 = Fn14054(m, x8, h+48, 1)
	a = m.M
	if b4 == 0 {
		i = 1
		j = 14
		goto b
	}
	jB = 14
	x9 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[275])))
	cX = Fn14055(m, b4, jC)
	a = m.M
	if cX == 0 {
		dq = b4
		dr = jB
		goto n
	}
	jD = 0
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[241])))
	yc = m.Env.PyDict_SetItem(m, yb, jC, cX)
	a = m.M
	if yc < jD {
		a0 = b4
		a1 = jB
		a2 = cX
		a3 = jD
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jE {
		goto aj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jF
	if jF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aj:
	jG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jG {
		goto ak
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jH
	if jH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ak:
	aB = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = yf
	yg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = yh
	yi = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = yi
	yj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = yj
	yk = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = yk
	yl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = yl
	ym = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = ym
	yn = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = yn
	yo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = yq
	cY = Fn14056(m, h+48, 14)
	a = m.M
	if cY == 0 {
		i = 1
		j = 16
		goto b
	}
	f0 = 0
	jI = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[241])))
	ys = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[290])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, cY)
	a = m.M
	if !(f0 <= yt) {
		aL = cY
		aM = 16
		aN = f0
		aO = 0
		goto i
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jJ {
		goto al
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jK
	if jK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
al:
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[259])))
	a9 = Fn14057(m, yv)
	a = m.M
	if a9 == 0 {
		i = 1
		j = 23
		goto b
	}
	yw = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[291])))
	yx = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(yx)+72))
	if jM == 0 {
		goto ed
	}
	yy = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, a9, jL)
	a = m.M
	b5 = yy
ee:
	if b5 != 0 {
		goto ef
	}
	aL = a9
	aM = 23
	aN = f0
	aO = 0
	goto i
ed:
	yz = m.Env.PyObject_GetAttr(m, a9, jL)
	a = m.M
	b5 = yz
	goto ee
ef:
	jN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jN {
		goto am
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jO
	if jO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = b5
	V = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if V != 0 {
		goto eg
	}
	nx = 23
	ny = 0
	nz = b5
eh:
	nA = 0
	aw = nx
	ax = ny
	ay = nz
	az = nA
	aA = nA
	goto f
ei:
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[292])))
	c4 = Fn14057(m, CJ)
	a = m.M
	if c4 != 0 {
		goto ej
	}
	Q = 267
	R = co
	S = gp
	T = bo
	U = 0
	goto e
eg:
	jP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jP {
		goto an
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jQ
	if jQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
an:
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
ek:
	e1 = 23
	q = Fn14058(m, V)
	a = m.M
	if q == 0 {
		f1 = 0
		b = V
		c = e1
		d = f1
		e = f1
		f = V
		g = f1
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jS {
		goto ao
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jT
	if jT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	f2 = 0
	s = Fn14059(m, q)
	a = m.M
	if s == f2 {
		dm = V
		dn = e1
		do = f2
		dp = q
		goto o
	}
	f3 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[280])))
	yA = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[293])))
	yB = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[294])))
	l = Fn14060(m, s, q, jU, jU, yA, yB)
	a = m.M
	if l == 0 {
		b = V
		c = e1
		d = f2
		e = q
		f = s
		g = 0
		goto a
	}
	if q == V {
		goto el
	}
	yC = m.G1
	yD = m.Env.PyDict_SetItemString(m, l, yC+106098, V)
	a = m.M
	if !(0 <= yD) {
		b = V
		c = e1
		d = 0
		e = q
		f = s
		g = l
		goto a
	}
el:
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto ap
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[275])))
	cZ = Fn14057(m, yF)
	a = m.M
	if cZ == 0 {
		aw = 27
		ax = q
		ay = s
		az = l
		aA = 0
		goto f
	}
	b6 = Fn14061(m, cZ)
	a = m.M
	if b6 == 0 {
		b = cZ
		c = 27
		d = 0
		e = q
		f = s
		g = l
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jX {
		goto aq
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jY
	if jY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aq:
	yG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yH = m.G9
	yI = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[295])))
	if yG != yH {
		goto em
	}
	yJ = m.Env.PyDict_SetItem(m, l, jZ, b6)
	a = m.M
	j0 = yJ
en:
	j1 = 0
	if j1 <= j0 {
		goto eo
	}
	z = 27
	A = j1
	B = 0
	C = q
	r = s
	D = l
	E = b6
	goto d
em:
	yK = m.Env.PyObject_SetItem(m, l, jZ, b6)
	a = m.M
	j0 = yK
	goto en
eo:
	j2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < j2 {
		goto ar
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = j3
	if j3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ar:
	yL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yM = m.G9
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[244])))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[296])))
	if yL != yM {
		goto ep
	}
	yN = m.Env.PyDict_SetItem(m, l, j6, j5)
	a = m.M
	j7 = yN
eq:
	j8 = 0
	if j8 <= j7 {
		goto er
	}
	aw = 29
	ax = q
	ay = s
	az = l
	aA = j8
	goto f
ep:
	yO = m.Env.PyObject_SetItem(m, l, j6, j5)
	a = m.M
	j7 = yO
	goto eq
er:
	j9 = 31
	e2 = 0
	dx = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[297])))
	yQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[293])))
	yR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[241])))
	yS = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[298])))
	ba = Fn14062(m, dx+899856, e2, yP, e2, yQ, yR, yS)
	a = m.M
	if ba == e2 {
		aw = j9
		ax = q
		ay = s
		az = l
		aA = e2
		goto f
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yV = m.G9
	yW = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[299])))
	if yU != yV {
		goto es
	}
	yX = m.Env.PyDict_SetItem(m, l, ka, ba)
	a = m.M
	kb = yX
et:
	kc = 0
	if kc <= kb {
		goto eu
	}
	z = j9
	A = kc
	B = 0
	C = q
	r = s
	D = l
	E = ba
	goto d
es:
	yY = m.Env.PyObject_SetItem(m, l, ka, ba)
	a = m.M
	kb = yY
	goto et
eu:
	kd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kd {
		goto as
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ke
	if ke != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
as:
	dy = 35
	f4 = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[259])))
	bb = Fn14057(m, y0)
	a = m.M
	if bb == f4 {
		aw = dy
		ax = q
		ay = s
		az = l
		aA = f4
		goto f
	}
	y1 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[300])))
	y2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if kg == 0 {
		goto ev
	}
	y3 = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bb, kf)
	a = m.M
	b7 = y3
ew:
	if b7 != 0 {
		goto ex
	}
	z = dy
	A = bb
	B = 0
	C = q
	r = s
	D = l
	E = f4
	goto d
ev:
	y4 = m.Env.PyObject_GetAttr(m, bb, kf)
	a = m.M
	b7 = y4
	goto ew
ex:
	kh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kh {
		goto at
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ki
	if ki != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	f5 = 0
	dz = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[301])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[293])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[241])))
	y8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[302])))
	c0 = Fn14062(m, dz+899872, f5, y5, f5, y6, y7, y8)
	a = m.M
	if c0 == 0 {
		z = dy
		A = 0
		B = b7
		C = q
		r = s
		D = l
		E = f5
		goto d
	}
	y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	b8 = Fn14063(m, b7, h+52, -2147483647)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kj {
		goto au
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kk
	if kk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
au:
	kl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kl {
		goto av
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = km
	if km != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
av:
	if b8 == 0 {
		hu = dy
		hv = q
		hw = s
		hx = l
		goto C
	}
	za = *(*int32)(unsafe.Add(a, uint32(l)+4))
	zb = m.G9
	zc = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[303])))
	if za != zb {
		goto ey
	}
	zd = m.Env.PyDict_SetItem(m, l, kn, b8)
	a = m.M
	ko = zd
ez:
	kp = 0
	if kp <= ko {
		goto eA
	}
	z = dy
	A = kp
	B = 0
	C = q
	r = s
	D = l
	E = b8
	goto d
ey:
	ze = m.Env.PyObject_SetItem(m, l, kn, b8)
	a = m.M
	ko = ze
	goto ez
eA:
	kq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kq {
		goto aw
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kr
	if kr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	f6 = 40
	f7 = 0
	dA = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[304])))
	zg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[293])))
	zh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[241])))
	zi = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[305])))
	b9 = Fn14062(m, dA+899888, 2, zf, f7, zg, zh, zi)
	a = m.M
	if b9 == 0 {
		ks = 0
		z = f6
		A = f7
		B = ks
		C = q
		r = s
		D = l
		E = ks
		goto d
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	ca = Fn14061(m, b9)
	a = m.M
	if ca == 0 {
		z = f6
		A = f7
		B = 0
		C = q
		r = s
		D = l
		E = b9
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kt {
		goto ax
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ku
	if ku != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	zk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	zl = m.G9
	zm = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[306])))
	if zk != zl {
		goto eB
	}
	zn = m.Env.PyDict_SetItem(m, l, kv, ca)
	a = m.M
	kw = zn
eC:
	kx = 0
	if kx <= kw {
		goto eD
	}
	z = f6
	A = 0
	B = ca
	C = q
	r = s
	D = l
	E = kx
	goto d
eB:
	zo = m.Env.PyObject_SetItem(m, l, kv, ca)
	a = m.M
	kw = zo
	goto eC
eD:
	ky = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ky {
		goto ay
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kz
	if kz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	kA = 23
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[280])))
	cb = Fn14064(m, s, zq, q, l)
	a = m.M
	if cb == 0 {
		hu = kA
		hv = q
		hw = s
		hx = l
		goto C
	}
	zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	kB = 0
	kC = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[241])))
	zt = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[280])))
	zu = m.Env.PyDict_SetItem(m, zs, zt, cb)
	a = m.M
	if !(kB <= zu) {
		z = kA
		A = 0
		B = cb
		C = q
		r = s
		D = l
		E = kB
		goto d
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kD {
		goto az
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kE
	if kE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
az:
	kF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kF {
		goto aA
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kG
	if kG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	kH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kH {
		goto aB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kI
	if kI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	kJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kJ {
		goto aC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kK
	if kK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[259])))
	bc = Fn14057(m, zw)
	a = m.M
	if bc == 0 {
		i = 1
		j = 47
		goto b
	}
	zx = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[291])))
	zy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if kM == 0 {
		goto eE
	}
	zz = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, bc, kL)
	a = m.M
	cc = zz
eF:
	if cc != 0 {
		goto eG
	}
	e3 = 0
	ez = e3
	eA = 47
	eB = e3
	eC = bc
	eD = e3
	eE = e3
	goto P
eE:
	zA = m.Env.PyObject_GetAttr(m, bc, kL)
	a = m.M
	cc = zA
	goto eF
eG:
	kN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kN {
		goto aD
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kO
	if kO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cc
	kP = 47
	kQ = 0
	W = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if W == 0 {
		kR = 0
		aw = kP
		ax = kR
		ay = cc
		az = kR
		aA = kQ
		goto f
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kS {
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kT
	if kT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aE:
	kU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kU + 1
eH:
	t = Fn14058(m, W)
	a = m.M
	if t == 0 {
		aw = kP
		ax = W
		ay = W
		az = 0
		aA = kQ
		goto f
	}
	kV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	F = Fn14059(m, t)
	a = m.M
	if F == 0 {
		f8 = 0
		ez = f8
		eA = 47
		eB = f8
		eC = W
		eD = t
		eE = f8
		goto P
	}
	f9 = 47
	ga = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[281])))
	zB = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[293])))
	zC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[307])))
	n = Fn14060(m, F, t, kX, kX, zB, zC)
	a = m.M
	if n == 0 {
		hu = f9
		hv = W
		hw = F
		hx = t
		goto C
	}
	if t == W {
		goto eI
	}
	kY = 0
	zD = m.G1
	zE = m.Env.PyDict_SetItemString(m, n, zD+106098, W)
	a = m.M
	if !(kY <= zE) {
		z = f9
		A = 0
		B = n
		C = W
		r = F
		D = t
		E = kY
		goto d
	}
eI:
	kZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[275])))
	c1 = Fn14057(m, zG)
	a = m.M
	if c1 == 0 {
		vw = 0
		goto Z
	}
	cd = Fn14061(m, c1)
	a = m.M
	if cd == 0 {
		vw = c1
		goto Z
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k1 {
		goto aH
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k2
	if k2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aH:
	zH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zI = m.G9
	zJ = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[295])))
	if zH != zI {
		goto eJ
	}
	zK = m.Env.PyDict_SetItem(m, n, k3, cd)
	a = m.M
	k4 = zK
eK:
	k5 = 0
	if k5 <= k4 {
		goto eL
	}
	z = 51
	A = k5
	B = n
	C = 0
	r = F
	D = t
	E = cd
	goto d
eJ:
	zL = m.Env.PyObject_SetItem(m, n, k3, cd)
	a = m.M
	k4 = zL
	goto eK
eL:
	k6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < k6 {
		goto aI
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = k7
	if k7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	zM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zN = m.G9
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[244])))
	la = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[296])))
	if zM != zN {
		goto eM
	}
	zO = m.Env.PyDict_SetItem(m, n, la, k9)
	a = m.M
	lb = zO
eN:
	lc = 0
	if lc <= lb {
		goto eO
	}
	Q = 53
	R = n
	S = lc
	T = F
	U = t
	goto e
eM:
	zP = m.Env.PyObject_SetItem(m, n, la, k9)
	a = m.M
	lb = zP
	goto eN
eO:
	ld = 0
	dB = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[308])))
	zR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[293])))
	zS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[241])))
	zT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[309])))
	bd = Fn14062(m, dB+899904, 8, zQ, ld, zR, zS, zT)
	a = m.M
	if bd == 0 {
		le = 0
		z = 55
		A = le
		B = n
		C = le
		r = F
		D = t
		E = ld
		goto d
	}
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	zV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zW = m.G9
	zX = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[310])))
	if zV != zW {
		goto eP
	}
	zY = m.Env.PyDict_SetItem(m, n, lf, bd)
	a = m.M
	lg = zY
eQ:
	lh = 0
	if lh <= lg {
		goto eR
	}
	z = 55
	A = lh
	B = n
	C = 0
	r = F
	D = t
	E = bd
	goto d
eP:
	zZ = m.Env.PyObject_SetItem(m, n, lf, bd)
	a = m.M
	lg = zZ
	goto eQ
eR:
	li = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < li {
		goto aJ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lj
	if lj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aJ:
	lk = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[259])))
	be = Fn14057(m, z1)
	a = m.M
	if be == 0 {
		vt = 0
		vu = lk
		goto aa
	}
	z2 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[300])))
	z3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if lm == 0 {
		goto eS
	}
	z4 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, be, ll)
	a = m.M
	ce = z4
eT:
	if ce == 0 {
		vr = be
		vs = lk
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ln {
		goto aK
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lo
	if lo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	lp = 0
	dC = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[311])))
	z7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[293])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[241])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[312])))
	c2 = Fn14062(m, dC+899920, 8, z6, lp, z7, z8, z9)
	a = m.M
	if c2 != 0 {
		goto eU
	}
	b = ce
	c = 59
	d = n
	e = lp
	f = F
	g = t
	goto a
eS:
	z5 = m.Env.PyObject_GetAttr(m, be, ll)
	a = m.M
	ce = z5
	goto eT
eU:
	Aa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = c2
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	cf = Fn14063(m, ce, h+52, -2147483647)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lq {
		goto aL
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lr
	if lr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aL:
	ls = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ls {
		goto aM
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lt
	if lt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aM:
	if cf == 0 {
		lu = 0
		vt = lu
		vu = lu
		goto aa
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ac = m.G9
	Ad = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[313])))
	if Ab != Ac {
		goto eV
	}
	Ae = m.Env.PyDict_SetItem(m, n, lv, cf)
	a = m.M
	lw = Ae
eW:
	lx = 0
	if lw < lx {
		vr = lx
		vs = cf
		goto ab
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ly {
		goto aN
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lz
	if lz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aN:
	gb = 0
	dD = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[314])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[293])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[241])))
	Aj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[315])))
	cg = Fn14062(m, dD+899936, 2, Ag, gb, Ah, Ai, Aj)
	a = m.M
	if cg != 0 {
		goto eX
	}
	lA = 0
	z = 64
	A = gb
	B = n
	C = lA
	r = F
	D = t
	E = lA
	goto d
eV:
	Af = m.Env.PyObject_SetItem(m, n, lv, cf)
	a = m.M
	lw = Af
	goto eW
eX:
	Ak = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	ch = Fn14061(m, cg)
	a = m.M
	if ch == 0 {
		z = 64
		A = gb
		B = n
		C = 0
		r = F
		D = t
		E = cg
		goto d
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lB {
		goto aO
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lC
	if lC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aO:
	Al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Am = m.G9
	An = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[306])))
	if Al != Am {
		goto eY
	}
	Ao = m.Env.PyDict_SetItem(m, n, lD, ch)
	a = m.M
	lE = Ao
eZ:
	lF = 0
	if lF <= lE {
		goto e0
	}
	b = ch
	c = 64
	d = n
	e = lF
	f = F
	g = t
	goto a
eY:
	Ap = m.Env.PyObject_SetItem(m, n, lD, ch)
	a = m.M
	lE = Ap
	goto eZ
e0:
	lG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lG {
		goto aP
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lH
	if lH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aP:
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[281])))
	ci = Fn14064(m, F, Ar, t, n)
	a = m.M
	if ci == 0 {
		hq = f9
		hr = n
		hs = F
		ht = t
		goto D
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	lI = 0
	lJ = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[241])))
	Au = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[281])))
	Av = m.Env.PyDict_SetItem(m, At, Au, ci)
	a = m.M
	if !(lI <= Av) {
		b = ci
		c = 47
		d = n
		e = lI
		f = F
		g = t
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lK {
		goto aQ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lL
	if lL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aQ:
	lM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lM {
		goto aR
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lN
	if lN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	lO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lO {
		goto aS
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lP
	if lP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	lQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lQ {
		goto aT
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lR
	if lR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[316])))
	X = Fn14058(m, Ax)
	a = m.M
	if X == 0 {
		i = 1
		j = 72
		goto b
	}
	aC = Fn14059(m, X)
	a = m.M
	if aC == 0 {
		ew = 72
		ex = X
		goto q
	}
	gc = 72
	gd = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[283])))
	Ay = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[293])))
	Az = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[317])))
	H = Fn14060(m, aC, X, lS, lS, Ay, Az)
	a = m.M
	if H == 0 {
		dj = gc
		dk = aC
		dl = X
		goto p
	}
	AA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[316])))
	if X == lT {
		goto e1
	}
	lU = 0
	AB = m.G1
	AC = m.Env.PyDict_SetItemString(m, H, AB+106098, lT)
	a = m.M
	if AC < lU {
		fn = gc
		fo = H
		fp = aC
		fq = X
		fr = lU
		goto u
	}
e1:
	ge = 0
	dE = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[318])))
	AE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[293])))
	AF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[241])))
	AG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[319])))
	bf = Fn14062(m, dE+899952, ge, AD, ge, AE, AF, AG)
	a = m.M
	if bf == 0 {
		Q = 75
		R = H
		S = ge
		T = aC
		U = X
		goto e
	}
	AH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	AI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	AJ = m.G9
	AK = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[320])))
	if AI != AJ {
		goto e2
	}
	AL = m.Env.PyDict_SetItem(m, H, lV, bf)
	a = m.M
	lW = AL
e3:
	lX = 0
	if lX <= lW {
		goto e4
	}
	b = bf
	c = 75
	d = H
	e = lX
	f = aC
	g = X
	goto a
e2:
	AM = m.Env.PyObject_SetItem(m, H, lV, bf)
	a = m.M
	lW = AM
	goto e3
e4:
	lY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lY {
		goto aU
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lZ
	if lZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aU:
	gf = 0
	dF = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[321])))
	AO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[293])))
	AP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[241])))
	AQ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[322])))
	bg = Fn14062(m, dF+899968, gf, AN, gf, AO, AP, AQ)
	a = m.M
	if bg == 0 {
		Q = 87
		R = H
		S = gf
		T = aC
		U = X
		goto e
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	AS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	AT = m.G9
	AU = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[323])))
	if AS != AT {
		goto e5
	}
	AV = m.Env.PyDict_SetItem(m, H, l1, bg)
	a = m.M
	l2 = AV
e6:
	l3 = 0
	if l3 <= l2 {
		goto e7
	}
	b = bg
	c = 87
	d = H
	e = l3
	f = aC
	g = X
	goto a
e5:
	AW = m.Env.PyObject_SetItem(m, H, l1, bg)
	a = m.M
	l2 = AW
	goto e6
e7:
	l4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < l4 {
		goto aV
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = l5
	if l5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aV:
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[283])))
	cj = Fn14064(m, aC, AY, X, H)
	a = m.M
	if cj == 0 {
		hq = gc
		hr = H
		hs = aC
		ht = X
		goto D
	}
	AZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	l6 = 0
	l7 = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[241])))
	A1 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[283])))
	A2 = m.Env.PyDict_SetItem(m, A0, A1, cj)
	a = m.M
	if !(l6 <= A2) {
		b = cj
		c = 72
		d = H
		e = l6
		f = aC
		g = X
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l8 {
		goto aW
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = l9
	if l9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	ma = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ma {
		goto aX
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mb
	if mb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	mc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mc {
		goto aY
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = md
	if md != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	me = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < me {
		goto aZ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mf
	if mf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[324])))
	Y = Fn14058(m, A4)
	a = m.M
	if Y == 0 {
		i = 1
		j = 121
		goto b
	}
	aD = Fn14059(m, Y)
	a = m.M
	if aD == 0 {
		ew = 121
		ex = Y
		goto q
	}
	gg = 121
	gh = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[292])))
	A5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[293])))
	A6 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[325])))
	I = Fn14060(m, aD, Y, mg, mg, A5, A6)
	a = m.M
	if I == 0 {
		dj = gg
		dk = aD
		dl = Y
		goto p
	}
	A7 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[324])))
	if Y == mh {
		goto e8
	}
	mi = 0
	A8 = m.G1
	A9 = m.Env.PyDict_SetItemString(m, I, A8+106098, mh)
	a = m.M
	if A9 < mi {
		fn = gg
		fo = I
		fp = aD
		fq = Y
		fr = mi
		goto u
	}
e8:
	gi = 0
	dG = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[326])))
	Bb = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[293])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[241])))
	Bd = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[327])))
	bh = Fn14062(m, dG+899984, gi, Ba, gi, Bb, Bc, Bd)
	a = m.M
	if bh == 0 {
		Q = 124
		R = I
		S = gi
		T = aD
		U = Y
		goto e
	}
	Be = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Bf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Bg = m.G9
	Bh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[320])))
	if Bf != Bg {
		goto e9
	}
	Bi = m.Env.PyDict_SetItem(m, I, mj, bh)
	a = m.M
	mk = Bi
fa:
	ml = 0
	if ml <= mk {
		goto fb
	}
	b = bh
	c = 124
	d = I
	e = ml
	f = aD
	g = Y
	goto a
e9:
	Bj = m.Env.PyObject_SetItem(m, I, mj, bh)
	a = m.M
	mk = Bj
	goto fa
fb:
	mm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mm {
		goto a0
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mn
	if mn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a0:
	gj = 0
	dH = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[328])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[293])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[241])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[329])))
	bi = Fn14062(m, dH+900000, gj, Bk, gj, Bl, Bm, Bn)
	a = m.M
	if bi == 0 {
		Q = 129
		R = I
		S = gj
		T = aD
		U = Y
		goto e
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Bq = m.G9
	Br = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[323])))
	if Bp != Bq {
		goto fc
	}
	Bs = m.Env.PyDict_SetItem(m, I, mo, bi)
	a = m.M
	mp = Bs
fd:
	mq = 0
	if mq <= mp {
		goto fe
	}
	b = bi
	c = 129
	d = I
	e = mq
	f = aD
	g = Y
	goto a
fc:
	Bt = m.Env.PyObject_SetItem(m, I, mo, bi)
	a = m.M
	mp = Bt
	goto fd
fe:
	mr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mr {
		goto a1
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ms
	if ms != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a1:
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[292])))
	ck = Fn14064(m, aD, Bv, Y, I)
	a = m.M
	if ck == 0 {
		hq = gg
		hr = I
		hs = aD
		ht = Y
		goto D
	}
	Bw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	mt = 0
	mu = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[241])))
	By = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[292])))
	Bz = m.Env.PyDict_SetItem(m, Bx, By, ck)
	a = m.M
	if !(mt <= Bz) {
		b = ck
		c = 121
		d = I
		e = mt
		f = aD
		g = Y
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mv {
		goto a2
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mw
	if mw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a2:
	mx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mx {
		goto a3
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = my
	if my != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	mz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mz {
		goto a4
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mA
	if mA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	mB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mB {
		goto a5
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mC
	if mC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	mD = 0
	e4 = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[244])))
	mE = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[330])))
	BB = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[293])))
	BC = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[331])))
	Z = Fn14060(m, mD, BA, mE, mE, BB, BC)
	a = m.M
	if Z == 0 {
		i = 1
		j = 167
		goto b
	}
	dI = m.G1
	mF = 0
	BD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[332])))
	BE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[293])))
	BF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[241])))
	BG = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[333])))
	bj = Fn14062(m, dI+900016, mF, BD, mF, BE, BF, BG)
	a = m.M
	if bj == 0 {
		fs = 170
		ft = Z
		fu = mD
		goto t
	}
	BH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	BI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	BJ = m.G9
	BK = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[334])))
	if BI != BJ {
		goto ff
	}
	BL = m.Env.PyDict_SetItem(m, Z, mG, bj)
	a = m.M
	mH = BL
fg:
	mI = 0
	if mI <= mH {
		goto fh
	}
	aw = 170
	ax = mI
	ay = bj
	az = Z
	aA = 0
	goto f
ff:
	BM = m.Env.PyObject_SetItem(m, Z, mG, bj)
	a = m.M
	mH = BM
	goto fg
fh:
	mJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mJ {
		goto a6
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mK
	if mK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a6:
	gk = 0
	dJ = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[335])))
	BO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[293])))
	BP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[241])))
	BQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[336])))
	bk = Fn14062(m, dJ+900032, gk, BN, gk, BO, BP, BQ)
	a = m.M
	if bk == 0 {
		fs = 184
		ft = Z
		fu = gk
		goto t
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	BT = m.G9
	BU = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[320])))
	if BS != BT {
		goto fi
	}
	BV = m.Env.PyDict_SetItem(m, Z, mL, bk)
	a = m.M
	mM = BV
fj:
	mN = 0
	if mN <= mM {
		goto fk
	}
	aw = 184
	ax = mN
	ay = bk
	az = Z
	aA = 0
	goto f
fi:
	BW = m.Env.PyObject_SetItem(m, Z, mL, bk)
	a = m.M
	mM = BW
	goto fj
fk:
	mO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mO {
		goto a7
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mP
	if mP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a7:
	mQ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[244])))
	BY = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[330])))
	BZ = m.G8
	cl = Fn14064(m, BZ, BY, BX, Z)
	a = m.M
	if cl == 0 {
		ew = 167
		ex = Z
		goto q
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	mR = 0
	mS = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[241])))
	B2 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[330])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, cl)
	a = m.M
	if !(mR <= B3) {
		aw = 167
		ax = mR
		ay = cl
		az = Z
		aA = 0
		goto f
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mT {
		goto a8
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mU
	if mU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a8:
	mV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mV {
		goto a9
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mW
	if mW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[330])))
	bl = Fn14057(m, B5)
	a = m.M
	if bl == 0 {
		i = 1
		j = 192
		goto b
	}
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[280])))
	cm = Fn14057(m, B7)
	a = m.M
	if cm == 0 {
		ew = 193
		ex = bl
		goto q
	}
	mX = 0
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[283])))
	c3 = Fn14057(m, B9)
	a = m.M
	if c3 == 0 {
		aw = 194
		ax = mX
		ay = cm
		az = bl
		aA = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bl
	aa = m.Env.PyTuple_FromArray(m, h+48, int32(3))
	a = m.M
	if aa == 0 {
		Q = 191
		R = c3
		S = mX
		T = cm
		U = bl
		goto e
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mY {
		goto ba
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mZ
	if mZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ba:
	m0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m0 {
		goto bb
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = m1
	if m1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bb:
	m2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < m2 {
		goto bc
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = m3
	if m3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bc:
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m4 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = m4 + 1
fl:
	e5 = 191
	ab = Fn14058(m, aa)
	a = m.M
	if ab == 0 {
		aL = aa
		aM = e5
		aN = aa
		aO = 0
		goto i
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m5 {
		goto bd
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m6
	if m6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bd:
	m7 = 0
	aE = Fn14059(m, ab)
	a = m.M
	if aE == 0 {
		m8 = 0
		b = aa
		c = e5
		d = m8
		e = m7
		f = ab
		g = m8
		goto a
	}
	gl = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[337])))
	Ca = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[293])))
	Cb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[338])))
	J = Fn14060(m, aE, ab, m9, m9, Ca, Cb)
	a = m.M
	if J == 0 {
		b = aa
		c = e5
		d = aE
		e = m7
		f = ab
		g = 0
		goto a
	}
	if ab == aa {
		goto fm
	}
	na = 0
	Cc = m.G1
	Cd = m.Env.PyDict_SetItemString(m, J, Cc+106098, aa)
	a = m.M
	if Cd < na {
		b = aa
		c = e5
		d = aE
		e = na
		f = ab
		g = J
		goto a
	}
fm:
	nb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nb {
		goto be
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nc
	if nc != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
be:
	gm = 0
	dK = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[339])))
	Cf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[293])))
	Cg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[241])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[340])))
	bm = Fn14062(m, dK+900048, gm, Ce, gm, Cf, Cg, Ch)
	a = m.M
	if bm == 0 {
		Q = 198
		R = aE
		S = gm
		T = ab
		U = J
		goto e
	}
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Cj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Ck = m.G9
	Cl = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[299])))
	if Cj != Ck {
		goto fn
	}
	Cm = m.Env.PyDict_SetItem(m, J, nd, bm)
	a = m.M
	ne = Cm
fo:
	nf = 0
	if nf <= ne {
		goto fp
	}
	b = bm
	c = 198
	d = aE
	e = nf
	f = ab
	g = J
	goto a
fn:
	Cn = m.Env.PyObject_SetItem(m, J, nd, bm)
	a = m.M
	ne = Cn
	goto fo
fp:
	ng = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ng {
		goto bf
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nh
	if nh != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	gn = 0
	dL = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[341])))
	Cp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[293])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[241])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[342])))
	bn = Fn14062(m, dL+900064, gn, Co, gn, Cp, Cq, Cr)
	a = m.M
	if bn == 0 {
		Q = 207
		R = aE
		S = gn
		T = ab
		U = J
		goto e
	}
	Cs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Cu = m.G9
	Cv = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[303])))
	if Ct != Cu {
		goto fq
	}
	Cw = m.Env.PyDict_SetItem(m, J, ni, bn)
	a = m.M
	nj = Cw
fr:
	nk = 0
	if nk <= nj {
		goto fs
	}
	b = bn
	c = 207
	d = aE
	e = nk
	f = ab
	g = J
	goto a
fq:
	Cx = m.Env.PyObject_SetItem(m, J, ni, bn)
	a = m.M
	nj = Cx
	goto fr
fs:
	nl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nl {
		goto bg
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nm
	if nm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[337])))
	cn = Fn14064(m, aE, Cz, ab, J)
	a = m.M
	if cn == 0 {
		Q = 191
		R = aE
		S = 0
		T = ab
		U = J
		goto e
	}
	CA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	nn = 0
	no = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[241])))
	CC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[337])))
	CD = m.Env.PyDict_SetItem(m, CB, CC, cn)
	a = m.M
	if !(nn <= CD) {
		b = cn
		c = 191
		d = aE
		e = nn
		f = ab
		g = J
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < np {
		goto bh
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nq
	if nq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bh:
	nr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nr {
		goto bi
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ns
	if ns != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	nt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bj:
	nv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nv {
		goto bk
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nw
	if nw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[330])))
	bo = Fn14057(m, CF)
	a = m.M
	if bo == 0 {
		i = 1
		j = 265
		goto b
	}
	gp = 0
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[281])))
	co = Fn14057(m, CH)
	a = m.M
	if co != 0 {
		goto ei
	}
	nx = 266
	ny = gp
	nz = bo
	goto eh
ej:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c4
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bo
	af = m.Env.PyTuple_FromArray(m, h+48, int32(3))
	a = m.M
	if af == 0 {
		Q = 264
		R = co
		S = gp
		T = bo
		U = c4
		goto e
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nB {
		goto bl
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nC
	if nC != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bl:
	nD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nD {
		goto bm
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = nE
	if nE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bm:
	nF = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nF {
		goto bn
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nG
	if nG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bn:
	nH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nH {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = nH + 1
ft:
	e6 = 264
	ac = Fn14058(m, af)
	a = m.M
	if ac == 0 {
		hp = af
		vn = e6
		goto ac
	}
	nI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nI {
		goto bo
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nJ
	if nJ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	gq = 0
	aF = Fn14059(m, ac)
	a = m.M
	if aF == gq {
		dm = af
		dn = e6
		do = ac
		dp = gq
		goto o
	}
	gr = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[343])))
	CK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[293])))
	CL = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[344])))
	K = Fn14060(m, aF, ac, nK, nK, CK, CL)
	a = m.M
	if K == 0 {
		b = af
		c = e6
		d = ac
		e = gq
		f = 0
		g = aF
		goto a
	}
	if ac == af {
		goto fu
	}
	nL = 0
	CM = m.G1
	CN = m.Env.PyDict_SetItemString(m, K, CM+106098, af)
	a = m.M
	if CN < nL {
		b = af
		c = e6
		d = ac
		e = nL
		f = K
		g = aF
		goto a
	}
fu:
	nM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nM {
		goto bp
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nN
	if nN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bp:
	nO = 0
	dM = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[345])))
	CP = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[293])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[241])))
	CR = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[346])))
	bp = Fn14062(m, dM+900080, 8, CO, nO, CP, CQ, CR)
	a = m.M
	if bp == 0 {
		Q = 271
		R = ac
		S = nO
		T = K
		U = aF
		goto e
	}
	CS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	CU = m.G9
	CV = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[310])))
	if CT != CU {
		goto fv
	}
	CW = m.Env.PyDict_SetItem(m, K, nP, bp)
	a = m.M
	nQ = CW
fw:
	nR = 0
	if nR <= nQ {
		goto fx
	}
	b = bp
	c = 271
	d = ac
	e = nR
	f = K
	g = aF
	goto a
fv:
	CX = m.Env.PyObject_SetItem(m, K, nP, bp)
	a = m.M
	nQ = CX
	goto fw
fx:
	nS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nS {
		goto bq
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nT
	if nT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bq:
	nU = 0
	dN = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[347])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[293])))
	C0 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[241])))
	C1 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[348])))
	bq = Fn14062(m, dN+900096, 8, CY, nU, CZ, C0, C1)
	a = m.M
	if bq == 0 {
		Q = 280
		R = ac
		S = nU
		T = K
		U = aF
		goto e
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	C4 = m.G9
	C5 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[313])))
	if C3 != C4 {
		goto fy
	}
	C6 = m.Env.PyDict_SetItem(m, K, nV, bq)
	a = m.M
	nW = C6
fz:
	nX = 0
	if nX <= nW {
		goto fA
	}
	b = bq
	c = 280
	d = ac
	e = nX
	f = K
	g = aF
	goto a
fy:
	C7 = m.Env.PyObject_SetItem(m, K, nV, bq)
	a = m.M
	nW = C7
	goto fz
fA:
	nY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nY {
		goto br
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nZ
	if nZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
br:
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[343])))
	cp = Fn14064(m, aF, C9, ac, K)
	a = m.M
	if cp == 0 {
		Q = 264
		R = ac
		S = 0
		T = K
		U = aF
		goto e
	}
	Da = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	n0 = 0
	n1 = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[241])))
	Dc = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[343])))
	Dd = m.Env.PyDict_SetItem(m, Db, Dc, cp)
	a = m.M
	if !(n0 <= Dd) {
		b = cp
		c = 264
		d = ac
		e = n0
		f = K
		g = aF
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < n2 {
		goto bs
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = n3
	if n3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bs:
	n4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < n4 {
		goto bt
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = n5
	if n5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bt:
	n6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < n6 {
		goto bu
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = n7
	if n7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bu:
	n8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n8 {
		goto bv
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n9
	if n9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bv:
	dO = m.G1
	oa = 0
	De = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[278])))
	Df = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[293])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[241])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[349])))
	cq = Fn14062(m, dO+900112, oa, De, oa, Df, Dg, Dh)
	a = m.M
	if cq == 0 {
		i = 1
		j = 338
		goto b
	}
	Di = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	ob = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[241])))
	Dk = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[278])))
	Dl = m.Env.PyDict_SetItem(m, Dj, Dk, cq)
	a = m.M
	if !(0 <= Dl) {
		cL = 338
		cM = cq
		goto s
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oc {
		goto bw
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = od
	if od != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bw:
	dP = m.G1
	oe = 0
	Dm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[277])))
	Dn = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[293])))
	Do = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[241])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[350])))
	cr = Fn14062(m, dP+900128, oe, Dm, oe, Dn, Do, Dp)
	a = m.M
	if cr == 0 {
		i = 1
		j = 371
		goto b
	}
	Dq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	of = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[241])))
	Ds = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[277])))
	Dt = m.Env.PyDict_SetItem(m, Dr, Ds, cr)
	a = m.M
	if !(0 <= Dt) {
		cL = 371
		cM = cr
		goto s
	}
	og = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < og {
		goto bx
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oh
	if oh != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bx:
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[280])))
	c5 = Fn14057(m, Dv)
	a = m.M
	if c5 == 0 {
		i = 1
		j = 404
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c5
	ag = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ag == 0 {
		cL = 404
		cM = c5
		goto s
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oi {
		goto by
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oj
	if oj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
by:
	ok = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ok {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ok + 1
fB:
	L = Fn14058(m, ag)
	a = m.M
	if L == 0 {
		vl = 404
		ho = ag
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ol {
		goto bz
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = om
	if om != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bz:
	on = 404
	gs = 0
	ah = Fn14059(m, L)
	a = m.M
	if ah == gs {
		vh = on
		vi = L
		vj = ag
		vk = gs
		goto ae
	}
	gt = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[272])))
	Dw = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[293])))
	Dx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[351])))
	u = Fn14060(m, ah, L, oo, oo, Dw, Dx)
	a = m.M
	if u == 0 {
		fn = on
		fo = ah
		fp = L
		fq = ag
		fr = gs
		goto u
	}
	if L == ag {
		goto fC
	}
	op = 0
	Dy = m.G1
	Dz = m.Env.PyDict_SetItemString(m, u, Dy+106098, ag)
	a = m.M
	if !(op <= Dz) {
		b = u
		c = 404
		d = ah
		e = op
		f = L
		g = ag
		goto a
	}
fC:
	oq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oq {
		goto bA
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = or
	if or != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bA:
	gu = 0
	os = 421
	dQ = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[352])))
	DB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[293])))
	DC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[241])))
	DD = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[353])))
	br = Fn14062(m, dQ+900144, gu, DA, gu, DB, DC, DD)
	a = m.M
	if br == 0 {
		b = u
		c = os
		d = ah
		e = 0
		f = L
		g = gu
		goto a
	}
	DE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	DG = m.G9
	DH = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[334])))
	if DF != DG {
		goto fD
	}
	DI = m.Env.PyDict_SetItem(m, u, ot, br)
	a = m.M
	ou = DI
fE:
	if 0 <= ou {
		goto fF
	}
	b = u
	c = os
	d = ah
	e = 0
	f = L
	g = br
	goto a
fD:
	DJ = m.Env.PyObject_SetItem(m, u, ot, br)
	a = m.M
	ou = DJ
	goto fE
fF:
	ov = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ov {
		goto bB
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ow
	if ow != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bB:
	gv = 0
	ox = 423
	dR = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[354])))
	DL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[293])))
	DM = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[241])))
	DN = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[355])))
	bs = Fn14062(m, dR+900160, gv, DK, gv, DL, DM, DN)
	a = m.M
	if bs == 0 {
		b = u
		c = ox
		d = ah
		e = 0
		f = L
		g = gv
		goto a
	}
	DO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	DP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	DQ = m.G9
	DR = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[299])))
	if DP != DQ {
		goto fG
	}
	DS = m.Env.PyDict_SetItem(m, u, oy, bs)
	a = m.M
	oz = DS
fH:
	if 0 <= oz {
		goto fI
	}
	b = u
	c = ox
	d = ah
	e = 0
	f = L
	g = bs
	goto a
fG:
	DT = m.Env.PyObject_SetItem(m, u, oy, bs)
	a = m.M
	oz = DT
	goto fH
fI:
	oA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oA {
		goto bC
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oB
	if oB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bC:
	gw = 0
	oC = 425
	dS = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[356])))
	DV = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[293])))
	DW = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[241])))
	DX = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[357])))
	bt = Fn14062(m, dS+900176, gw, DU, gw, DV, DW, DX)
	a = m.M
	if bt == 0 {
		b = u
		c = oC
		d = ah
		e = 0
		f = L
		g = gw
		goto a
	}
	DY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	D0 = m.G9
	D1 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[303])))
	if DZ != D0 {
		goto fJ
	}
	D2 = m.Env.PyDict_SetItem(m, u, oD, bt)
	a = m.M
	oE = D2
fK:
	if 0 <= oE {
		goto fL
	}
	b = u
	c = oC
	d = ah
	e = 0
	f = L
	g = bt
	goto a
fJ:
	D3 = m.Env.PyObject_SetItem(m, u, oD, bt)
	a = m.M
	oE = D3
	goto fK
fL:
	oF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oF {
		goto bD
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oG
	if oG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bD:
	oH = 404
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[272])))
	cs = Fn14064(m, ah, D5, L, u)
	a = m.M
	if cs != 0 {
		goto eb
	}
	e7 = u
	e8 = oH
	e9 = ah
	fa = L
	goto B
ec:
	oK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < oK {
		goto bE
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = oL
	if oL != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bE:
	oM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oM {
		goto bF
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oN
	if oN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bF:
	oO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oO {
		goto bG
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oP
	if oP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	oQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oQ {
		goto bH
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oR
	if oR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bH:
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[281])))
	c6 = Fn14057(m, Eb)
	a = m.M
	if c6 == 0 {
		i = 1
		j = 429
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	oS = 429
	gx = 0
	ai = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ai == gx {
		dj = oS
		dk = c6
		dl = gx
		goto p
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < oT {
		goto bI
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oU
	if oU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bI:
	oV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oV {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = oV + 1
fM:
	N = Fn14058(m, ai)
	a = m.M
	if N == 0 {
		vf = oS
		hn = ai
		vg = gx
		goto bJ
	}
	oW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oW {
		goto bK
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oX
	if oX != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bK:
	gy = 0
	dT = 429
	aj = Fn14059(m, N)
	a = m.M
	if aj == gy {
		dm = N
		dn = dT
		do = ai
		dp = gy
		goto o
	}
	gz = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[288])))
	Ec = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[293])))
	Ed = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[358])))
	v = Fn14060(m, aj, N, oY, oY, Ec, Ed)
	a = m.M
	if v != 0 {
		goto fN
	}
	b = N
	c = dT
	d = ai
	e = gy
	f = aj
	g = 0
	goto a
bJ:
	Q = vf
	R = hn
	S = 0
	T = hn
	U = vg
	goto e
fN:
	if N == ai {
		goto fO
	}
	oZ = 0
	Ee = m.G1
	Ef = m.Env.PyDict_SetItemString(m, v, Ee+106098, ai)
	a = m.M
	if Ef < oZ {
		b = N
		c = dT
		d = ai
		e = oZ
		f = aj
		g = v
		goto a
	}
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bL:
	gA = 0
	dU = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[359])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[293])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[241])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[360])))
	bu = Fn14062(m, dU+900192, gA, Eg, gA, Eh, Ei, Ej)
	a = m.M
	if bu == 0 {
		b = N
		c = 447
		d = gA
		e = 0
		f = aj
		g = v
		goto a
	}
	Ek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Em = m.G9
	En = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[334])))
	if El != Em {
		goto fP
	}
	Eo = m.Env.PyDict_SetItem(m, v, o2, bu)
	a = m.M
	o3 = Eo
fQ:
	if 0 <= o3 {
		goto fR
	}
	b = N
	c = 447
	d = bu
	e = 0
	f = aj
	g = v
	goto a
fP:
	Ep = m.Env.PyObject_SetItem(m, v, o2, bu)
	a = m.M
	o3 = Ep
	goto fQ
fR:
	o4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < o4 {
		goto bM
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = o5
	if o5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bM:
	o6 = 0
	dV = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[361])))
	Er = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[293])))
	Es = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[241])))
	Et = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[362])))
	bv = Fn14062(m, dV+900208, 8, Eq, o6, Er, Es, Et)
	a = m.M
	if bv == 0 {
		b = N
		c = 449
		d = o6
		e = 0
		f = aj
		g = v
		goto a
	}
	Eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Ew = m.G9
	Ex = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[310])))
	if Ev != Ew {
		goto fS
	}
	Ey = m.Env.PyDict_SetItem(m, v, o7, bv)
	a = m.M
	o8 = Ey
fT:
	if 0 <= o8 {
		goto fU
	}
	b = N
	c = 449
	d = bv
	e = 0
	f = aj
	g = v
	goto a
fS:
	Ez = m.Env.PyObject_SetItem(m, v, o7, bv)
	a = m.M
	o8 = Ez
	goto fT
fU:
	o9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o9 {
		goto bN
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pa
	if pa != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bN:
	pb = 0
	dW = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[363])))
	EB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[293])))
	EC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[241])))
	ED = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[364])))
	bw = Fn14062(m, dW+900224, 8, EA, pb, EB, EC, ED)
	a = m.M
	if bw == 0 {
		b = N
		c = 451
		d = pb
		e = 0
		f = aj
		g = v
		goto a
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	EF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	EG = m.G9
	EH = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[313])))
	if EF != EG {
		goto fV
	}
	EI = m.Env.PyDict_SetItem(m, v, pc, bw)
	a = m.M
	pd = EI
fW:
	if 0 <= pd {
		goto fX
	}
	b = N
	c = 451
	d = bw
	e = 0
	f = aj
	g = v
	goto a
fV:
	EJ = m.Env.PyObject_SetItem(m, v, pc, bw)
	a = m.M
	pd = EJ
	goto fW
fX:
	pe = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pe {
		goto bO
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pf
	if pf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bO:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[288])))
	ct = Fn14064(m, aj, EL, N, v)
	a = m.M
	if ct == 0 {
		hj = N
		hk = dT
		hl = aj
		hm = v
		goto E
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	pg = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[241])))
	EO = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[288])))
	EP = m.Env.PyDict_SetItem(m, EN, EO, ct)
	a = m.M
	if 0 <= EP {
		goto fY
	}
	b = N
	c = dT
	d = ct
	e = 0
	f = aj
	g = v
	goto a
E:
	ve = 0
	b = hj
	c = hk
	d = ve
	e = ve
	f = hl
	g = hm
	goto a
fY:
	ph = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ph {
		goto bP
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pi
	if pi != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bP:
	pj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pj {
		goto bQ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pk
	if pk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bQ:
	pl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pl {
		goto bR
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pm
	if pm != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bR:
	pn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pn {
		goto bS
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = po
	if po != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bS:
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[280])))
	c7 = Fn14057(m, ER)
	a = m.M
	if c7 == 0 {
		i = 1
		j = 455
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c7
	gB = 0
	pp = 455
	ak = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if ak == gB {
		aI = c7
		aJ = pp
		aK = gB
		goto h
	}
	pq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pq {
		goto bT
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pr
	if pr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bT:
	ps = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ps {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ps + 1
fZ:
	G = Fn14058(m, ak)
	a = m.M
	if G == 0 {
		vb = pp
		vc = gB
		hi = ak
		goto bU
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pt {
		goto bV
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pu
	if pu != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bV:
	ad = Fn14059(m, G)
	a = m.M
	if ad != 0 {
		goto f0
	}
	dj = 455
	dk = ak
	dl = G
	goto p
bU:
	vd = 0
	b = hi
	c = vb
	d = vc
	e = vd
	f = hi
	g = vd
	goto a
f0:
	pv = 0
	fb = 455
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[365])))
	ES = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[293])))
	p = Fn14060(m, ad, G, px, px, ES, pv)
	a = m.M
	if p == 0 {
		b = ad
		c = fb
		d = 0
		e = pv
		f = ak
		g = G
		goto a
	}
	if G == ak {
		goto f1
	}
	py = 0
	ET = m.G1
	EU = m.Env.PyDict_SetItemString(m, p, ET+106098, ak)
	a = m.M
	if EU < py {
		b = ad
		c = fb
		d = p
		e = py
		f = ak
		g = G
		goto a
	}
f1:
	pz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pz {
		goto bW
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pA
	if pA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bW:
	EV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EW = m.G9
	EX = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[366])))
	if EV != EW {
		goto f2
	}
	EY = m.G5
	EZ = m.Env.PyDict_SetItem(m, p, pB, EY)
	a = m.M
	pC = EZ
f3:
	pD = 0
	if pD <= pC {
		goto f4
	}
	b = ad
	c = 457
	d = p
	e = pD
	f = 0
	g = G
	goto a
f2:
	E0 = m.G5
	E1 = m.Env.PyObject_SetItem(m, p, pB, E0)
	a = m.M
	pC = E1
	goto f3
f4:
	gC = 0
	dX = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[367])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[293])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[241])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[368])))
	bx = Fn14062(m, dX+900240, gC, E2, gC, E3, E4, E5)
	a = m.M
	if bx == 0 {
		b = ad
		c = 459
		d = p
		e = gC
		f = 0
		g = G
		goto a
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E8 = m.G9
	E9 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[334])))
	if E7 != E8 {
		goto f5
	}
	Fa = m.Env.PyDict_SetItem(m, p, pE, bx)
	a = m.M
	pF = Fa
f6:
	if 0 <= pF {
		goto f7
	}
	b = ad
	c = 459
	d = p
	e = 0
	f = bx
	g = G
	goto a
f5:
	Fb = m.Env.PyObject_SetItem(m, p, pE, bx)
	a = m.M
	pF = Fb
	goto f6
f7:
	pG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pG {
		goto bX
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pH
	if pH != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bX:
	gD = 0
	dY = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[369])))
	Fd = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[293])))
	Fe = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[241])))
	Ff = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[370])))
	by = Fn14062(m, dY+900256, gD, Fc, gD, Fd, Fe, Ff)
	a = m.M
	if by == 0 {
		b = ad
		c = 464
		d = p
		e = gD
		f = 0
		g = G
		goto a
	}
	Fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fi = m.G9
	Fj = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[299])))
	if Fh != Fi {
		goto f8
	}
	Fk = m.Env.PyDict_SetItem(m, p, pI, by)
	a = m.M
	pJ = Fk
f9:
	if 0 <= pJ {
		goto ga
	}
	b = ad
	c = 464
	d = p
	e = 0
	f = by
	g = G
	goto a
f8:
	Fl = m.Env.PyObject_SetItem(m, p, pI, by)
	a = m.M
	pJ = Fl
	goto f9
ga:
	pK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pK {
		goto bY
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pL
	if pL != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bY:
	gE = 0
	dZ = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[371])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[293])))
	Fo = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[241])))
	Fp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[372])))
	bz = Fn14062(m, dZ+900272, gE, Fm, gE, Fn, Fo, Fp)
	a = m.M
	if bz == 0 {
		b = ad
		c = 469
		d = p
		e = gE
		f = 0
		g = G
		goto a
	}
	Fq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fs = m.G9
	Ft = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[303])))
	if Fr != Fs {
		goto gb
	}
	Fu = m.Env.PyDict_SetItem(m, p, pM, bz)
	a = m.M
	pN = Fu
gc:
	if 0 <= pN {
		goto gd
	}
	b = ad
	c = 469
	d = p
	e = 0
	f = bz
	g = G
	goto a
gb:
	Fv = m.Env.PyObject_SetItem(m, p, pM, bz)
	a = m.M
	pN = Fv
	goto gc
gd:
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto bZ
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bZ:
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[365])))
	cu = Fn14064(m, ad, Fx, G, p)
	a = m.M
	if cu == 0 {
		aL = ad
		aM = fb
		aN = p
		aO = G
		goto i
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	pQ = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[241])))
	FA = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[365])))
	FB = m.Env.PyDict_SetItem(m, Fz, FA, cu)
	a = m.M
	if !(0 <= FB) {
		b = ad
		c = fb
		d = p
		e = 0
		f = cu
		g = G
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pR {
		goto b0
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pS
	if pS != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b0:
	pT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pT {
		goto b1
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pU
	if pU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b1:
	pV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pV {
		goto b2
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pW
	if pW != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b2:
	pX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pX {
		goto b3
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pY
	if pY != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b3:
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[365])))
	c8 = Fn14057(m, FD)
	a = m.M
	if c8 == 0 {
		i = 1
		j = 473
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c8
	al = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if al == 0 {
		ew = 473
		ex = c8
		goto q
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pZ {
		goto b4
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = p0
	if p0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
b4:
	p1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p1 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = p1 + 1
ge:
	fc = 473
	aG = Fn14058(m, al)
	a = m.M
	if aG == 0 {
		hp = al
		vn = fc
		goto ac
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p2 {
		goto b5
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = p3
	if p3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b5:
	gF = 0
	aX = Fn14059(m, aG)
	a = m.M
	if aX == gF {
		dm = al
		dn = fc
		do = aG
		dp = gF
		goto o
	}
	gG = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[285])))
	FE = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[293])))
	FF = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[373])))
	aR = Fn14060(m, aX, aG, p4, p4, FE, FF)
	a = m.M
	if aR == 0 {
		b = al
		c = fc
		d = aG
		e = gF
		f = 0
		g = aX
		goto a
	}
	if aG == al {
		goto gf
	}
	FG = m.G1
	FH = m.Env.PyDict_SetItemString(m, aR, FG+106098, al)
	a = m.M
	if !(0 <= FH) {
		b = al
		c = fc
		d = aG
		e = 0
		f = aR
		g = aX
		goto a
	}
gf:
	p5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p5 {
		goto b6
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = p6
	if p6 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	FI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	FJ = m.G9
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[374])))
	p9 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[366])))
	if FI != FJ {
		goto gg
	}
	FK = m.Env.PyDict_SetItem(m, aR, p9, p8)
	a = m.M
	qa = FK
gh:
	gH = 0
	if gH <= qa {
		goto gi
	}
	Q = 486
	R = aG
	S = gH
	T = aR
	U = aX
	goto e
gg:
	FL = m.Env.PyObject_SetItem(m, aR, p9, p8)
	a = m.M
	qa = FL
	goto gh
gi:
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[285])))
	cv = Fn14064(m, aX, FN, aG, aR)
	a = m.M
	if cv == 0 {
		Q = 473
		R = aG
		S = gH
		T = aR
		U = aX
		goto e
	}
	FO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	qb = 0
	qc = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[241])))
	FQ = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[285])))
	FR = m.Env.PyDict_SetItem(m, FP, FQ, cv)
	a = m.M
	if !(qb <= FR) {
		b = cv
		c = 473
		d = aG
		e = qb
		f = aR
		g = aX
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qd {
		goto b7
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qe
	if qe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b7:
	qf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qf {
		goto b8
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qg
	if qg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b8:
	qh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qh {
		goto b9
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qi
	if qi != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b9:
	qj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qj {
		goto ca
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qk
	if qk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ca:
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[365])))
	c9 = Fn14057(m, FT)
	a = m.M
	if c9 == 0 {
		i = 1
		j = 489
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c9
	am = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if am == 0 {
		cL = 489
		cM = c9
		goto s
	}
	ql = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ql {
		goto cb
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = qm
	if qm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cb:
	qn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qn {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = qn + 1
gj:
	aH = Fn14058(m, am)
	a = m.M
	if aH == 0 {
		vl = 489
		ho = am
		goto ad
	}
	qo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cc:
	qq = 489
	gI = 0
	aY = Fn14059(m, aH)
	a = m.M
	if aY == gI {
		vh = qq
		vi = aH
		vj = am
		vk = gI
		goto ae
	}
	gJ = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[286])))
	FU = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[293])))
	FV = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[375])))
	aS = Fn14060(m, aY, aH, qr, qr, FU, FV)
	a = m.M
	if aS == 0 {
		fn = qq
		fo = aY
		fp = aH
		fq = am
		fr = gI
		goto u
	}
	if aH == am {
		goto gk
	}
	qs = 0
	FW = m.G1
	FX = m.Env.PyDict_SetItemString(m, aS, FW+106098, am)
	a = m.M
	if !(qs <= FX) {
		b = aS
		c = 489
		d = aY
		e = qs
		f = aH
		g = am
		goto a
	}
gk:
	qt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qt {
		goto cd
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qu
	if qu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cd:
	FY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	FZ = m.G9
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[376])))
	qx = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[366])))
	if FY != FZ {
		goto gl
	}
	F0 = m.Env.PyDict_SetItem(m, aS, qx, qw)
	a = m.M
	qy = F0
gm:
	gK = 0
	if gK <= qy {
		goto gn
	}
	b = aS
	c = 492
	d = aY
	e = 0
	f = aH
	g = gK
	goto a
gl:
	F1 = m.Env.PyObject_SetItem(m, aS, qx, qw)
	a = m.M
	qy = F1
	goto gm
gn:
	qz = 489
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[286])))
	cw = Fn14064(m, aY, F3, aH, aS)
	a = m.M
	if cw == 0 {
		b = aS
		c = qz
		d = aY
		e = 0
		f = aH
		g = gK
		goto a
	}
	F4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	qA = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[241])))
	F6 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[286])))
	F7 = m.Env.PyDict_SetItem(m, F5, F6, cw)
	a = m.M
	if !(0 <= F7) {
		b = aS
		c = qz
		d = aY
		e = 0
		f = aH
		g = cw
		goto a
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qB {
		goto ce
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qC
	if qC != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ce:
	qD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qD {
		goto cf
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qE
	if qE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cf:
	qF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qF {
		goto cg
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qG
	if qG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cg:
	qH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qH {
		goto ch
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qI
	if qI != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ch:
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[280])))
	da = Fn14057(m, F9)
	a = m.M
	if da == 0 {
		i = 1
		j = 495
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = da
	qJ = 495
	gL = 0
	an = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if an == gL {
		dj = qJ
		dk = da
		dl = gL
		goto p
	}
	qK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qK {
		goto ci
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qL
	if qL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ci:
	qM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qM {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = qM + 1
gp:
	O = Fn14058(m, an)
	a = m.M
	if O == 0 {
		vf = qJ
		hn = an
		vg = gL
		goto bJ
	}
	qN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qN {
		goto cj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qO
	if qO != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cj:
	gM = 0
	d0 = 495
	ao = Fn14059(m, O)
	a = m.M
	if ao == gM {
		dm = O
		dn = d0
		do = an
		dp = gM
		goto o
	}
	gN = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[287])))
	Ga = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[293])))
	Gb = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[377])))
	w = Fn14060(m, ao, O, qP, qP, Ga, Gb)
	a = m.M
	if w == 0 {
		b = O
		c = d0
		d = an
		e = gM
		f = ao
		g = 0
		goto a
	}
	if O == an {
		goto gq
	}
	qQ = 0
	Gc = m.G1
	Gd = m.Env.PyDict_SetItemString(m, w, Gc+106098, an)
	a = m.M
	if Gd < qQ {
		b = O
		c = d0
		d = an
		e = qQ
		f = ao
		g = w
		goto a
	}
gq:
	qR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qR {
		goto ck
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qS
	if qS != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ck:
	gO = 0
	d1 = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[378])))
	Gf = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[293])))
	Gg = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[241])))
	Gh = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[379])))
	bA = Fn14062(m, d1+900288, gO, Ge, gO, Gf, Gg, Gh)
	a = m.M
	if bA == 0 {
		b = O
		c = 506
		d = gO
		e = 0
		f = ao
		g = w
		goto a
	}
	Gi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Gk = m.G9
	Gl = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[334])))
	if Gj != Gk {
		goto gr
	}
	Gm = m.Env.PyDict_SetItem(m, w, qT, bA)
	a = m.M
	qU = Gm
gs:
	if 0 <= qU {
		goto gt
	}
	b = O
	c = 506
	d = bA
	e = 0
	f = ao
	g = w
	goto a
gr:
	Gn = m.Env.PyObject_SetItem(m, w, qT, bA)
	a = m.M
	qU = Gn
	goto gs
gt:
	qV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qV {
		goto cl
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qW
	if qW != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cl:
	gP = 0
	d2 = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[380])))
	Gp = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[293])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[241])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[381])))
	bB = Fn14062(m, d2+900304, gP, Go, gP, Gp, Gq, Gr)
	a = m.M
	if bB == 0 {
		b = O
		c = 509
		d = gP
		e = 0
		f = ao
		g = w
		goto a
	}
	Gs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Gu = m.G9
	Gv = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[299])))
	if Gt != Gu {
		goto gu
	}
	Gw = m.Env.PyDict_SetItem(m, w, qX, bB)
	a = m.M
	qY = Gw
gv:
	if 0 <= qY {
		goto gw
	}
	b = O
	c = 509
	d = bB
	e = 0
	f = ao
	g = w
	goto a
gu:
	Gx = m.Env.PyObject_SetItem(m, w, qX, bB)
	a = m.M
	qY = Gx
	goto gv
gw:
	qZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qZ {
		goto cm
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = q0
	if q0 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cm:
	gQ = 0
	d3 = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[382])))
	Gz = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[293])))
	GA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[241])))
	GB = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[383])))
	bC = Fn14062(m, d3+900320, gQ, Gy, gQ, Gz, GA, GB)
	a = m.M
	if bC == 0 {
		b = O
		c = 512
		d = gQ
		e = 0
		f = ao
		g = w
		goto a
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	GE = m.G9
	GF = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[303])))
	if GD != GE {
		goto gx
	}
	GG = m.Env.PyDict_SetItem(m, w, q1, bC)
	a = m.M
	q2 = GG
gy:
	if 0 <= q2 {
		goto gz
	}
	b = O
	c = 512
	d = bC
	e = 0
	f = ao
	g = w
	goto a
gx:
	GH = m.Env.PyObject_SetItem(m, w, q1, bC)
	a = m.M
	q2 = GH
	goto gy
gz:
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q3 {
		goto cn
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q4
	if q4 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cn:
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[287])))
	cx = Fn14064(m, ao, GJ, O, w)
	a = m.M
	if cx == 0 {
		hj = O
		hk = d0
		hl = ao
		hm = w
		goto E
	}
	GK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	q5 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[241])))
	GM = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[287])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, cx)
	a = m.M
	if !(0 <= GN) {
		b = O
		c = d0
		d = cx
		e = 0
		f = ao
		g = w
		goto a
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < q6 {
		goto co
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = q7
	if q7 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
co:
	q8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q8 {
		goto cp
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = q9
	if q9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cp:
	ra = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ra {
		goto cq
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rb
	if rb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cq:
	rc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rc {
		goto cr
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rd
	if rd != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cr:
	gR = 0
	d4 = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[384])))
	GP = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[293])))
	GQ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[241])))
	GR = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[385])))
	cy = Fn14062(m, d4+900336, gR, GO, gR, GP, GQ, GR)
	a = m.M
	if cy == 0 {
		i = 1
		j = 534
		goto b
	}
	GS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	re = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[241])))
	GU = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[384])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cy)
	a = m.M
	if !(0 <= GV) {
		aL = cy
		aM = 534
		aN = gR
		aO = 0
		goto i
	}
	rf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < rf {
		goto cs
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = rg
	if rg != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cs:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = GX
	db = Fn14056(m, h+48, 1)
	a = m.M
	if db == 0 {
		i = 1
		j = 545
		goto b
	}
	rh = 0
	ri = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[241])))
	GZ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[387])))
	G2 = m.Env.PyDict_SetItem(m, GY, GZ, db)
	a = m.M
	if !(rh <= G2) {
		aL = db
		aM = 545
		aN = rh
		aO = 0
		goto i
	}
	rj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rj {
		goto ct
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rk
	if rk != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ct:
	rl = 0
	fd = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[244])))
	rm = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[388])))
	Ha = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[293])))
	Hb = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[389])))
	k = Fn14060(m, rl, G4, rm, rm, Ha, Hb)
	a = m.M
	if k == 0 {
		i = 1
		j = 548
		goto b
	}
	gS = 551
	d5 = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[390])))
	rn = 0
	Hd = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[293])))
	He = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[241])))
	Hf = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[391])))
	dc = Fn14062(m, d5+900352, 1, Hc, rn, Hd, He, Hf)
	a = m.M
	if dc == rn {
		aI = k
		aJ = gS
		aK = rl
		goto h
	}
	Hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dc
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ro
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[392])))
	cz = Fn14063(m, Hi, h+52, -2147483647)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rp {
		goto cu
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = rq
	if rq != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cu:
	if cz == 0 {
		aI = k
		aJ = gS
		aK = ro
		goto h
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Hk = m.G9
	Hl = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[393])))
	if Hj != Hk {
		goto gA
	}
	Hm = m.Env.PyDict_SetItem(m, k, rr, cz)
	a = m.M
	rs = Hm
gB:
	rt = 0
	if rs < rt {
		a0 = k
		a1 = gS
		a2 = cz
		a3 = rt
		goto j
	}
	ru = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ru {
		goto cv
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rv
	if rv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	fe = 0
	rw = 557
	d6 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[394])))
	Hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[293])))
	Hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[241])))
	Hr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[395])))
	bD = Fn14062(m, d6+900368, fe, Ho, fe, Hp, Hq, Hr)
	a = m.M
	if bD == fe {
		aI = k
		aJ = rw
		aK = fe
		goto h
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Hu = m.G9
	Hv = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[334])))
	if Ht != Hu {
		goto gC
	}
	Hw = m.Env.PyDict_SetItem(m, k, rx, bD)
	a = m.M
	ry = Hw
gD:
	rz = 0
	if ry < rz {
		a0 = k
		a1 = rw
		a2 = bD
		a3 = rz
		goto j
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rA {
		goto cw
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rB
	if rB != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cw:
	ff = 0
	rC = 560
	d7 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[396])))
	Hz = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[293])))
	HA = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[241])))
	HB = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[397])))
	bE = Fn14062(m, d7+900384, ff, Hy, ff, Hz, HA, HB)
	a = m.M
	if bE == ff {
		aI = k
		aJ = rC
		aK = ff
		goto h
	}
	HC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	HD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HE = m.G9
	HF = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[398])))
	if HD != HE {
		goto gE
	}
	HG = m.Env.PyDict_SetItem(m, k, rD, bE)
	a = m.M
	rE = HG
gF:
	rF = 0
	if rE < rF {
		a0 = k
		a1 = rC
		a2 = bE
		a3 = rF
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rG {
		goto cx
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rH
	if rH != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cx:
	fg = 0
	rI = 567
	d8 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[399])))
	HJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[293])))
	HK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[241])))
	HL = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[400])))
	bF = Fn14062(m, d8+900400, fg, HI, fg, HJ, HK, HL)
	a = m.M
	if bF == fg {
		aI = k
		aJ = rI
		aK = fg
		goto h
	}
	HM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HO = m.G9
	HP = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[401])))
	if HN != HO {
		goto gG
	}
	HQ = m.Env.PyDict_SetItem(m, k, rJ, bF)
	a = m.M
	rK = HQ
gH:
	rL = 0
	if rK < rL {
		a0 = k
		a1 = rI
		a2 = bF
		a3 = rL
		goto j
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rM {
		goto cy
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = rN
	if rN != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cy:
	fh = 0
	rO = 578
	d9 = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[402])))
	HT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[293])))
	HU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[241])))
	HV = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[403])))
	bG = Fn14062(m, d9+900416, fh, HS, fh, HT, HU, HV)
	a = m.M
	if bG == fh {
		aI = k
		aJ = rO
		aK = fh
		goto h
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	HY = m.G9
	HZ = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[404])))
	if HX != HY {
		goto gI
	}
	H0 = m.Env.PyDict_SetItem(m, k, rP, bG)
	a = m.M
	rQ = H0
gJ:
	rR = 0
	if rQ < rR {
		a0 = k
		a1 = rO
		a2 = bG
		a3 = rR
		goto j
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rS {
		goto cz
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rT
	if rT != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cz:
	fi = 0
	rU = 598
	ea = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[405])))
	H3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[293])))
	H4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[241])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[406])))
	bH = Fn14062(m, ea+900432, fi, H2, fi, H3, H4, H5)
	a = m.M
	if bH == fi {
		aI = k
		aJ = rU
		aK = fi
		goto h
	}
	H6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	H7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H8 = m.G9
	H9 = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[407])))
	if H7 != H8 {
		goto gK
	}
	Ia = m.Env.PyDict_SetItem(m, k, rV, bH)
	a = m.M
	rW = Ia
gL:
	rX = 0
	if rW < rX {
		a0 = k
		a1 = rU
		a2 = bH
		a3 = rX
		goto j
	}
	rY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rY {
		goto cA
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = rZ
	if rZ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cA:
	fj = 0
	r0 = 611
	eb = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[408])))
	Id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[293])))
	Ie = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[241])))
	If = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[409])))
	a4 = Fn14062(m, eb+900448, fj, Ic, fj, Id, Ie, If)
	a = m.M
	if a4 == fj {
		aI = k
		aJ = r0
		aK = fj
		goto h
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Ih = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = gT
	r1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < r1 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = r1 + 1
gM:
	Ii = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ij = m.G9
	Ik = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[411])))
	if Ii != Ij {
		goto gN
	}
	Il = m.Env.PyDict_SetItem(m, k, r2, a4)
	a = m.M
	r3 = Il
gO:
	r4 = 0
	if r3 < r4 {
		a0 = k
		a1 = r0
		a2 = a4
		a3 = r4
		goto j
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < r5 {
		goto cB
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = r6
	if r6 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cB:
	r7 = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[244])))
	Io = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[388])))
	r8 = 548
	Ip = m.G8
	cA = Fn14064(m, Ip, Io, In, k)
	a = m.M
	if cA == 0 {
		dq = k
		dr = r8
		goto n
	}
	Iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	r9 = 0
	sa = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[241])))
	Is = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[388])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, cA)
	a = m.M
	if It < r9 {
		a0 = k
		a1 = r8
		a2 = cA
		a3 = r9
		goto j
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sb {
		goto cC
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = sc
	if sc != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cC:
	sd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sd {
		goto cD
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = se
	if se != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cD:
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[388])))
	cB = Fn14057(m, Iv)
	a = m.M
	if cB != 0 {
		goto gP
	}
	i = 1
	j = 616
	goto b
gA:
	Hn = m.Env.PyObject_SetItem(m, k, rr, cz)
	a = m.M
	rs = Hn
	goto gB
gC:
	Hx = m.Env.PyObject_SetItem(m, k, rx, bD)
	a = m.M
	ry = Hx
	goto gD
gE:
	HH = m.Env.PyObject_SetItem(m, k, rD, bE)
	a = m.M
	rE = HH
	goto gF
gG:
	HR = m.Env.PyObject_SetItem(m, k, rJ, bF)
	a = m.M
	rK = HR
	goto gH
gI:
	H1 = m.Env.PyObject_SetItem(m, k, rP, bG)
	a = m.M
	rQ = H1
	goto gJ
gK:
	Ib = m.Env.PyObject_SetItem(m, k, rV, bH)
	a = m.M
	rW = Ib
	goto gL
gN:
	Im = m.Env.PyObject_SetItem(m, k, r2, a4)
	a = m.M
	r3 = Im
	goto gO
gP:
	gU = 0
	sf = 616
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[280])))
	dd = Fn14057(m, Ix)
	a = m.M
	if dd == gU {
		aI = cB
		aJ = sf
		aK = gU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dd
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cB
	ap = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if ap == 0 {
		sg = 0
		b = cB
		c = sf
		d = gU
		e = sg
		f = dd
		g = sg
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < sh {
		goto cE
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = si
	if si != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cE:
	sj = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sj {
		goto cF
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sk
	if sk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cF:
	sl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sl {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = sl + 1
gQ:
	aT = Fn14058(m, ap)
	a = m.M
	if aT != 0 {
		goto gR
	}
	va = 616
	hh = ap
gS:
	fm = 0
	z = va
	A = fm
	B = hh
	C = fm
	r = hh
	D = fm
	E = fm
	goto d
gR:
	sm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sm {
		goto cG
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sn
	if sn != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cG:
	gV = 0
	ec = 616
	a5 = Fn14059(m, aT)
	a = m.M
	if a5 == gV {
		u6 = aT
		u7 = ec
		u8 = gV
		u9 = ap
		goto cH
	}
	gW = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[284])))
	Iy = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[293])))
	Iz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[412])))
	ae = Fn14060(m, a5, aT, so, so, Iy, Iz)
	a = m.M
	if ae != 0 {
		goto gT
	}
	b = aT
	c = ec
	d = ap
	e = gV
	f = a5
	g = 0
	goto a
cH:
	dm = u6
	dn = u7
	do = u9
	dp = u8
	goto o
gT:
	if aT == ap {
		goto gU
	}
	sp = 0
	IA = m.G1
	IB = m.Env.PyDict_SetItemString(m, ae, IA+106098, ap)
	a = m.M
	if !(sp <= IB) {
		b = aT
		c = ec
		d = ap
		e = sp
		f = a5
		g = ae
		goto a
	}
gU:
	sq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sq {
		goto cI
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sr
	if sr != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	gX = 0
	ed = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[413])))
	ID = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[293])))
	IE = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[241])))
	IF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[414])))
	bI = Fn14062(m, ed+900464, gX, IC, gX, ID, IE, IF)
	a = m.M
	if bI != 0 {
		goto gV
	}
	bL = 627
	bM = gX
m:
	b = aT
	c = bL
	d = bM
	e = 0
	f = a5
	g = ae
	goto a
gW:
	sF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < sF {
		goto cJ
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = sG
	if sG != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cJ:
	sH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sH {
		goto cK
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sI
	if sI != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cK:
	sJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < sJ {
		goto cL
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sK
	if sK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cL:
	sL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < sL {
		goto cM
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = sM
	if sM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cM:
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[388])))
	cD = Fn14057(m, Jd)
	a = m.M
	if cD != 0 {
		goto gX
	}
	i = 1
	j = 690
	goto b
gV:
	IG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	IH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	II = m.G9
	IJ = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[299])))
	if IH != II {
		goto gY
	}
	IK = m.Env.PyDict_SetItem(m, ae, ss, bI)
	a = m.M
	st = IK
gZ:
	if 0 <= st {
		goto g0
	}
	bL = 627
	bM = bI
	goto m
gY:
	IL = m.Env.PyObject_SetItem(m, ae, ss, bI)
	a = m.M
	st = IL
	goto gZ
g0:
	su = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cN:
	gY = 0
	ee = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[415])))
	IN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[293])))
	IO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[241])))
	IP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[416])))
	bJ = Fn14062(m, ee+900480, gY, IM, gY, IN, IO, IP)
	a = m.M
	if bJ == 0 {
		bL = 630
		bM = gY
		goto m
	}
	IQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	IR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	IS = m.G9
	IT = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[303])))
	if IR != IS {
		goto g1
	}
	IU = m.Env.PyDict_SetItem(m, ae, sw, bJ)
	a = m.M
	sx = IU
g2:
	if 0 <= sx {
		goto g3
	}
	bL = 630
	bM = bJ
	goto m
g1:
	IV = m.Env.PyObject_SetItem(m, ae, sw, bJ)
	a = m.M
	sx = IV
	goto g2
g3:
	sy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sy {
		goto cO
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sz
	if sz != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cO:
	gZ = 0
	ef = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[417])))
	IX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[293])))
	IY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[241])))
	IZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[418])))
	bK = Fn14062(m, ef+900496, gZ, IW, gZ, IX, IY, IZ)
	a = m.M
	if bK == 0 {
		bL = 684
		bM = gZ
		goto m
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	I1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	I2 = m.G9
	I3 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[419])))
	if I1 != I2 {
		goto g4
	}
	I4 = m.Env.PyDict_SetItem(m, ae, sA, bK)
	a = m.M
	sB = I4
g5:
	if 0 <= sB {
		goto g6
	}
	bL = 684
	bM = bK
	goto m
g4:
	I5 = m.Env.PyObject_SetItem(m, ae, sA, bK)
	a = m.M
	sB = I5
	goto g5
g6:
	sC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sC {
		goto cP
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sD
	if sD != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cP:
	I6 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[284])))
	cC = Fn14064(m, a5, I7, aT, ae)
	a = m.M
	if cC == 0 {
		bL = ec
		bM = 0
		goto m
	}
	I8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	sE = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[241])))
	Ja = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[284])))
	Jb = m.Env.PyDict_SetItem(m, I9, Ja, cC)
	a = m.M
	if 0 <= Jb {
		goto gW
	}
	bL = ec
	bM = cC
	goto m
gX:
	g0 = 0
	sN = 690
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[281])))
	de = Fn14057(m, Jf)
	a = m.M
	if de == g0 {
		aI = cD
		aJ = sN
		aK = g0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = de
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cD
	aq = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if aq == 0 {
		sO = 0
		b = cD
		c = sN
		d = g0
		e = sO
		f = de
		g = sO
		goto a
	}
	sP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sP {
		goto cQ
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sQ
	if sQ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cQ:
	sR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < sR {
		goto cR
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = sS
	if sS != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cR:
	sT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sT {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = sT + 1
g7:
	aZ = Fn14058(m, aq)
	a = m.M
	if aZ == 0 {
		sU = 0
		aw = 690
		ax = sU
		ay = aq
		az = aq
		aA = sU
		goto f
	}
	sV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < sV {
		goto cS
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sW
	if sW != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cS:
	sX = 0
	fk = 690
	bN = Fn14059(m, aZ)
	a = m.M
	if bN == 0 {
		sY = 0
		b = aZ
		c = fk
		d = sY
		e = sX
		f = sY
		g = aq
		goto a
	}
	g1 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[282])))
	Jg = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[293])))
	Jh = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[420])))
	o = Fn14060(m, bN, aZ, sZ, sZ, Jg, Jh)
	a = m.M
	if o != 0 {
		goto g8
	}
	s1 = 0
	s2 = sX
g9:
	b = aZ
	c = fk
	d = s1
	e = s2
	f = bN
	g = aq
	goto a
cT:
	s3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s3 {
		goto cU
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = s4
	if s4 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cU:
	g2 = 0
	eg = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[421])))
	Jl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[293])))
	Jm = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[241])))
	Jn = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[422])))
	df = Fn14062(m, eg+900512, 1, Jk, g2, Jl, Jm, Jn)
	a = m.M
	if df == g2 {
		u5 = g2
		goto cV
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = df
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = s5
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[392])))
	cE = Fn14063(m, Jq, h+52, -2147483647)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < s6 {
		goto cW
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = s7
	if s7 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cW:
	if cE == 0 {
		u5 = s5
		goto cV
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Js = m.G9
	Jt = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[423])))
	if Jr != Js {
		goto ha
	}
	Ju = m.Env.PyDict_SetItem(m, o, s8, cE)
	a = m.M
	s9 = Ju
hb:
	if 0 <= s9 {
		goto hc
	}
	au = 703
	av = cE
g:
	b = aZ
	c = au
	d = o
	e = 0
	f = bN
	g = av
	goto a
g8:
	if aZ == aq {
		goto cT
	}
	s0 = 0
	Ji = m.G1
	Jj = m.Env.PyDict_SetItemString(m, o, Ji+106098, aq)
	a = m.M
	if s0 <= Jj {
		goto cT
	}
	s1 = o
	s2 = s0
	goto g9
cV:
	au = 703
	av = u5
	goto g
ha:
	Jv = m.Env.PyObject_SetItem(m, o, s8, cE)
	a = m.M
	s9 = Jv
	goto hb
hc:
	ta = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ta {
		goto cX
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = tb
	if tb != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cX:
	tc = 0
	eh = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[424])))
	Jx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[293])))
	Jy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[241])))
	Jz = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[425])))
	bO = Fn14062(m, eh+900528, 8, Jw, tc, Jx, Jy, Jz)
	a = m.M
	if bO == 0 {
		au = 709
		av = tc
		goto g
	}
	JA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JC = m.G9
	JD = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[426])))
	if JB != JC {
		goto hd
	}
	JE = m.Env.PyDict_SetItem(m, o, td, bO)
	a = m.M
	te = JE
he:
	if 0 <= te {
		goto hf
	}
	au = 709
	av = bO
	goto g
hd:
	JF = m.Env.PyObject_SetItem(m, o, td, bO)
	a = m.M
	te = JF
	goto he
hf:
	tf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tf {
		goto cY
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tg
	if tg != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cY:
	g3 = 0
	ei = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[427])))
	JH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[293])))
	JI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[241])))
	JJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[428])))
	bP = Fn14062(m, ei+900544, g3, JG, g3, JH, JI, JJ)
	a = m.M
	if bP == 0 {
		au = 729
		av = g3
		goto g
	}
	JK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	JL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JM = m.G9
	JN = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[429])))
	if JL != JM {
		goto hg
	}
	JO = m.Env.PyDict_SetItem(m, o, th, bP)
	a = m.M
	ti = JO
hh:
	if 0 <= ti {
		goto hi
	}
	au = 729
	av = bP
	goto g
hg:
	JP = m.Env.PyObject_SetItem(m, o, th, bP)
	a = m.M
	ti = JP
	goto hh
hi:
	tj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tj {
		goto cZ
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tk
	if tk != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cZ:
	g4 = 0
	ej = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[430])))
	JR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[293])))
	JS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[241])))
	JT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[431])))
	bQ = Fn14062(m, ej+900560, g4, JQ, g4, JR, JS, JT)
	a = m.M
	if bQ == 0 {
		au = 741
		av = g4
		goto g
	}
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	JV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	JW = m.G9
	JX = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[432])))
	if JV != JW {
		goto hj
	}
	JY = m.Env.PyDict_SetItem(m, o, tl, bQ)
	a = m.M
	tm = JY
hk:
	if 0 <= tm {
		goto hl
	}
	au = 741
	av = bQ
	goto g
hj:
	JZ = m.Env.PyObject_SetItem(m, o, tl, bQ)
	a = m.M
	tm = JZ
	goto hk
hl:
	tn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tn {
		goto c0
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = to
	if to != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c0:
	tp = 0
	ek = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[433])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[293])))
	J2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[241])))
	J3 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[434])))
	bR = Fn14062(m, ek+900576, 8, J0, tp, J1, J2, J3)
	a = m.M
	if bR == 0 {
		au = 754
		av = tp
		goto g
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J6 = m.G9
	J7 = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[435])))
	if J5 != J6 {
		goto hm
	}
	J8 = m.Env.PyDict_SetItem(m, o, tq, bR)
	a = m.M
	tr = J8
hn:
	if 0 <= tr {
		goto ho
	}
	au = 754
	av = bR
	goto g
hm:
	J9 = m.Env.PyObject_SetItem(m, o, tq, bR)
	a = m.M
	tr = J9
	goto hn
ho:
	ts = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ts {
		goto c1
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tt
	if tt != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
c1:
	tu = 0
	el = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[436])))
	Kb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[293])))
	Kc = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[241])))
	Kd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[437])))
	bS = Fn14062(m, el+900592, 8, Ka, tu, Kb, Kc, Kd)
	a = m.M
	if bS == 0 {
		au = 758
		av = tu
		goto g
	}
	Ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Kg = m.G9
	Kh = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[310])))
	if Kf != Kg {
		goto hp
	}
	Ki = m.Env.PyDict_SetItem(m, o, tv, bS)
	a = m.M
	tw = Ki
hq:
	if 0 <= tw {
		goto hr
	}
	au = 758
	av = bS
	goto g
hp:
	Kj = m.Env.PyObject_SetItem(m, o, tv, bS)
	a = m.M
	tw = Kj
	goto hq
hr:
	tx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tx {
		goto c2
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ty
	if ty != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
c2:
	tz = 0
	em = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[438])))
	Kl = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[293])))
	Km = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[241])))
	Kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[439])))
	bT = Fn14062(m, em+900608, 8, Kk, tz, Kl, Km, Kn)
	a = m.M
	if bT == 0 {
		au = 761
		av = tz
		goto g
	}
	Ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	Kp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Kq = m.G9
	Kr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[313])))
	if Kp != Kq {
		goto hs
	}
	Ks = m.Env.PyDict_SetItem(m, o, tA, bT)
	a = m.M
	tB = Ks
ht:
	if 0 <= tB {
		goto hu
	}
	au = 761
	av = bT
	goto g
hs:
	Kt = m.Env.PyObject_SetItem(m, o, tA, bT)
	a = m.M
	tB = Kt
	goto ht
hu:
	tC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tC {
		goto c3
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tD
	if tD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c3:
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[282])))
	cF = Fn14064(m, bN, Kv, aZ, o)
	a = m.M
	if cF == 0 {
		au = fk
		av = 0
		goto g
	}
	Kw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	tE = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[241])))
	Ky = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[282])))
	Kz = m.Env.PyDict_SetItem(m, Kx, Ky, cF)
	a = m.M
	if Kz < 0 {
		au = fk
		av = cF
		goto g
	}
	tF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < tF {
		goto c4
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = tG
	if tG != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
c4:
	tH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < tH {
		goto c5
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = tI
	if tI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c5:
	tJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tJ {
		goto c6
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tK
	if tK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c6:
	tL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tL {
		goto c7
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tM
	if tM != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c7:
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[280])))
	cG = Fn14057(m, KB)
	a = m.M
	if cG == 0 {
		i = 1
		j = 820
		goto b
	}
	g5 = 0
	tN = 820
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[281])))
	dg = Fn14057(m, KD)
	a = m.M
	if dg == g5 {
		aI = cG
		aJ = tN
		aK = g5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = dg
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cG
	ar = m.Env.PyTuple_FromArray(m, h+48, int32(2))
	a = m.M
	if ar == 0 {
		tO = 0
		b = cG
		c = tN
		d = g5
		e = tO
		f = dg
		g = tO
		goto a
	}
	tP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tP {
		goto c8
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tQ
	if tQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c8:
	tR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tR {
		goto c9
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = tS
	if tS != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
c9:
	tT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tT {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = tT + 1
hv:
	aU = Fn14058(m, ar)
	a = m.M
	if aU == 0 {
		va = 820
		hh = ar
		goto gS
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tU {
		goto da
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tV
	if tV != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
da:
	g6 = 0
	en = 820
	a6 = Fn14059(m, aU)
	a = m.M
	if a6 == g6 {
		u6 = aU
		u7 = en
		u8 = g6
		u9 = ar
		goto cH
	}
	g7 = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[279])))
	KE = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[293])))
	KF = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[440])))
	y = Fn14060(m, a6, aU, tW, tW, KE, KF)
	a = m.M
	if y == 0 {
		b = aU
		c = en
		d = ar
		e = g6
		f = a6
		g = 0
		goto a
	}
	if aU == ar {
		goto hw
	}
	tX = 0
	KG = m.G1
	KH = m.Env.PyDict_SetItemString(m, y, KG+106098, ar)
	a = m.M
	if !(tX <= KH) {
		b = aU
		c = en
		d = ar
		e = tX
		f = a6
		g = y
		goto a
	}
hw:
	tY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tY {
		goto db
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tZ
	if tZ != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
db:
	g8 = 0
	eo = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[441])))
	KJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[293])))
	KK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[241])))
	KL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[442])))
	a7 = Fn14062(m, eo+900624, g8, KI, g8, KJ, KK, KL)
	a = m.M
	if a7 != 0 {
		goto hx
	}
	aV = 831
	aW = g8
k:
	b = aU
	c = aV
	d = aW
	e = 0
	f = a6
	g = y
	goto a
hx:
	KM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	KN = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = g9
	t0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < t0 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = t0 + 1
hy:
	KO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	KP = m.G9
	KQ = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[334])))
	if KO != KP {
		goto hz
	}
	KR = m.Env.PyDict_SetItem(m, y, t1, a7)
	a = m.M
	t2 = KR
hA:
	if 0 <= t2 {
		goto hB
	}
	aV = 831
	aW = a7
	goto k
hz:
	KS = m.Env.PyObject_SetItem(m, y, t1, a7)
	a = m.M
	t2 = KS
	goto hA
hB:
	t3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < t3 {
		goto dc
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t4
	if t4 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dc:
	ha = 0
	ep = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[444])))
	KU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[293])))
	KV = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[241])))
	KW = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[445])))
	bU = Fn14062(m, ep+900640, ha, KT, ha, KU, KV, KW)
	a = m.M
	if bU == 0 {
		aV = 834
		aW = ha
		goto k
	}
	KX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	KZ = m.G9
	K0 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[299])))
	if KY != KZ {
		goto hC
	}
	K1 = m.Env.PyDict_SetItem(m, y, t5, bU)
	a = m.M
	t6 = K1
hD:
	if 0 <= t6 {
		goto hE
	}
	aV = 834
	aW = bU
	goto k
hC:
	K2 = m.Env.PyObject_SetItem(m, y, t5, bU)
	a = m.M
	t6 = K2
	goto hD
hE:
	t7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < t7 {
		goto dd
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = t8
	if t8 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dd:
	hb = 0
	eq = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[446])))
	K4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[293])))
	K5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[241])))
	K6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[447])))
	bV = Fn14062(m, eq+900656, hb, K3, hb, K4, K5, K6)
	a = m.M
	if bV == 0 {
		aV = 837
		aW = hb
		goto k
	}
	K7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	K8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K9 = m.G9
	La = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[303])))
	if K8 != K9 {
		goto hF
	}
	Lb = m.Env.PyDict_SetItem(m, y, t9, bV)
	a = m.M
	ua = Lb
hG:
	if 0 <= ua {
		goto hH
	}
	aV = 837
	aW = bV
	goto k
hF:
	Lc = m.Env.PyObject_SetItem(m, y, t9, bV)
	a = m.M
	ua = Lc
	goto hG
hH:
	ub = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ub {
		goto de
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uc
	if uc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
de:
	ud = 0
	er = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[448])))
	Le = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[293])))
	Lf = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[241])))
	Lg = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[449])))
	bW = Fn14062(m, er+900672, 8, Ld, ud, Le, Lf, Lg)
	a = m.M
	if bW == 0 {
		aV = 840
		aW = ud
		goto k
	}
	Lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	Li = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lj = m.G9
	Lk = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[310])))
	if Li != Lj {
		goto hI
	}
	Ll = m.Env.PyDict_SetItem(m, y, ue, bW)
	a = m.M
	uf = Ll
hJ:
	if 0 <= uf {
		goto hK
	}
	aV = 840
	aW = bW
	goto k
hI:
	Lm = m.Env.PyObject_SetItem(m, y, ue, bW)
	a = m.M
	uf = Lm
	goto hJ
hK:
	ug = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ug {
		goto df
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uh
	if uh != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
df:
	ui = 0
	es = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[450])))
	Lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[293])))
	Lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[241])))
	Lq = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[451])))
	bX = Fn14062(m, es+900688, 8, Ln, ui, Lo, Lp, Lq)
	a = m.M
	if bX == 0 {
		aV = 843
		aW = ui
		goto k
	}
	Lr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lt = m.G9
	Lu = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[313])))
	if Ls != Lt {
		goto hL
	}
	Lv = m.Env.PyDict_SetItem(m, y, uj, bX)
	a = m.M
	uk = Lv
hM:
	if 0 <= uk {
		goto hN
	}
	aV = 843
	aW = bX
	goto k
hL:
	Lw = m.Env.PyObject_SetItem(m, y, uj, bX)
	a = m.M
	uk = Lw
	goto hM
hN:
	ul = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ul {
		goto dg
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = um
	if um != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dg:
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[279])))
	cH = Fn14064(m, a6, Ly, aU, y)
	a = m.M
	if cH == 0 {
		aV = en
		aW = 0
		goto k
	}
	Lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	un = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[241])))
	LB = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[279])))
	LC = m.Env.PyDict_SetItem(m, LA, LB, cH)
	a = m.M
	if !(0 <= LC) {
		aV = en
		aW = cH
		goto k
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < uo {
		goto dh
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = up
	if up != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dh:
	uq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < uq {
		goto di
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ur
	if ur != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
di:
	us = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < us {
		goto dj
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ut
	if ut != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dj:
	uu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uu {
		goto dk
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uv
	if uv != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dk:
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[280])))
	dh = Fn14057(m, LE)
	a = m.M
	if dh == 0 {
		i = 1
		j = 847
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dh
	hc = 0
	uw = 847
	as = m.Env.PyTuple_FromArray(m, h+48, int32(1))
	a = m.M
	if as == hc {
		aI = dh
		aJ = uw
		aK = hc
		goto h
	}
	ux = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ux {
		goto dl
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = uy
	if uy != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dl:
	uz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uz {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = uz + 1
hO:
	P = Fn14058(m, as)
	a = m.M
	if P == 0 {
		vb = uw
		vc = hc
		hi = as
		goto bU
	}
	uA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uA {
		goto dm
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = uB
	if uB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dm:
	at = Fn14059(m, P)
	a = m.M
	if at == 0 {
		dj = 847
		dk = as
		dl = P
		goto p
	}
	fl = 847
	hd = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[289])))
	LF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[293])))
	LG = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[452])))
	x = Fn14060(m, at, P, uC, uC, LF, LG)
	a = m.M
	if x == 0 {
		hj = at
		hk = fl
		hl = as
		hm = P
		goto E
	}
	if P == as {
		goto hP
	}
	uD = 0
	LH = m.G1
	LI = m.Env.PyDict_SetItemString(m, x, LH+106098, as)
	a = m.M
	if LI < uD {
		b = at
		c = fl
		d = x
		e = uD
		f = as
		g = P
		goto a
	}
hP:
	uE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < uE {
		goto dn
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = uF
	if uF != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dn:
	he = 0
	et = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[453])))
	LK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[293])))
	LL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[241])))
	LM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[454])))
	bY = Fn14062(m, et+900704, he, LJ, he, LK, LL, LM)
	a = m.M
	if bY == 0 {
		b = at
		c = 850
		d = x
		e = he
		f = 0
		g = P
		goto a
	}
	LN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	LP = m.G9
	LQ = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[334])))
	if LO != LP {
		goto hQ
	}
	LR = m.Env.PyDict_SetItem(m, x, uG, bY)
	a = m.M
	uH = LR
hR:
	if 0 <= uH {
		goto hS
	}
	b = at
	c = 850
	d = x
	e = 0
	f = bY
	g = P
	goto a
hQ:
	LS = m.Env.PyObject_SetItem(m, x, uG, bY)
	a = m.M
	uH = LS
	goto hR
hS:
	uI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uI {
		goto do
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uJ
	if uJ != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
do:
	hf = 0
	eu = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[455])))
	LU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[293])))
	LV = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[241])))
	LW = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[456])))
	bZ = Fn14062(m, eu+900720, hf, LT, hf, LU, LV, LW)
	a = m.M
	if bZ == 0 {
		b = at
		c = 854
		d = x
		e = hf
		f = 0
		g = P
		goto a
	}
	LX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	LZ = m.G9
	L0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[299])))
	if LY != LZ {
		goto hT
	}
	L3 = m.Env.PyDict_SetItem(m, x, uK, bZ)
	a = m.M
	uL = L3
hU:
	if 0 <= uL {
		goto hV
	}
	b = at
	c = 854
	d = x
	e = 0
	f = bZ
	g = P
	goto a
hT:
	L5 = m.Env.PyObject_SetItem(m, x, uK, bZ)
	a = m.M
	uL = L5
	goto hU
hV:
	uM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uM {
		goto dp
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uN
	if uN != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dp:
	hg = 0
	ev = m.G1
	L7 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[457])))
	Ma = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[293])))
	Mb = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[241])))
	Mc = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[458])))
	b0 = Fn14062(m, ev+900736, hg, L7, hg, Ma, Mb, Mc)
	a = m.M
	if b0 == 0 {
		b = at
		c = 858
		d = x
		e = hg
		f = 0
		g = P
		goto a
	}
	Md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Me = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Mf = m.G9
	Mg = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[303])))
	if Me != Mf {
		goto hW
	}
	Mh = m.Env.PyDict_SetItem(m, x, uO, b0)
	a = m.M
	uP = Mh
hX:
	if 0 <= uP {
		goto hY
	}
	b = at
	c = 858
	d = x
	e = 0
	f = b0
	g = P
	goto a
hW:
	Mi = m.Env.PyObject_SetItem(m, x, uO, b0)
	a = m.M
	uP = Mi
	goto hX
hY:
	uQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uQ {
		goto dq
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uR
	if uR != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dq:
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[289])))
	cI = Fn14064(m, at, Mk, P, x)
	a = m.M
	if cI == 0 {
		aL = at
		aM = fl
		aN = x
		aO = P
		goto i
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	uS = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[241])))
	Mn = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[289])))
	Mo = m.Env.PyDict_SetItem(m, Mm, Mn, cI)
	a = m.M
	if !(0 <= Mo) {
		b = at
		c = fl
		d = x
		e = 0
		f = cI
		g = P
		goto a
	}
	uT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < uT {
		goto dr
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = uU
	if uU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dr:
	uV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < uV {
		goto ds
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = uW
	if uW != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ds:
	uX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uX {
		goto dt
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uY
	if uY != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dt:
	uZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uZ {
		goto du
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = u0
	if u0 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
du:
	di = m.Env.PyDict_New(m)
	a = m.M
	if di == 0 {
		goto c
	}
	u1 = 0
	u2 = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[241])))
	Mq = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[459])))
	Mr = m.Env.PyDict_SetItem(m, Mp, Mq, di)
	a = m.M
	if !(u1 <= Mr) {
		fs = 1
		ft = di
		fu = u1
		goto t
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < u3 {
		goto l
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = u4
	if u4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto l
dz:
	Mz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mz != 0 {
		goto l
	}
	MA = m.G1
	MB = m.G3
	MC = *(*int32)(unsafe.Add(a, uint32(MB)))
	m.Env.PyErr_SetString(m, MC, MA+93800)
	a = m.M
	goto l
dB:
	vZ = 0
	goto dC
}
