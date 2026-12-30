//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p21"
	"unsafe"
)

func Fn5303(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, s, c, b, t, u, k, v, w, f, x, l, y, z, A, d int32
	var B, C, D, n, o, p, E, F, g, G, H, I, J, j, K, e int32
	var L, N, O, q, r, h int32
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if t == i {
		goto f
	}
	Fn5266(m, b)
	a = m.M
	h = i
c:
	m.G0 = c + 16
	return h
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k == 0 {
		goto g
	}
	v = m.G5
	w = Fn5267(m, b, k, v, c+8)
	a = m.M
	j = w
d:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(K)
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j {
	case 0:
		goto h
	case 1:
		h = e
		goto c
	default:
	}
a:
	h = 0
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto i
	}
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	if l != y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = m.G5
	A = Fn5265(m, f, z, c+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch A {
	case 0:
		goto k
	case 1:
		g = d
		goto e
	default:
	}
b:
	g = 0
e:
	if g != 0 {
		goto l
	}
	G = Fn5268(m, b, c+8)
	a = m.M
	j = G
	goto d
i:
	I = m.G5
	J = Fn5269(m, b, I, c+8, 0)
	a = m.M
	j = J
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	g = F
	goto e
k:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	n = 0
	Fn5272(m, d, base.B2i32(C == D), n)
	a = m.M
	if d == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(H)
	h = g
	goto c
h:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	Fn5272(m, e, base.B2i32(N == O), 1)
	a = m.M
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn7431(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, y3, b, y4, kP, y5, y6, y7, kQ, kR, cS, an, kS, kT, kU, kV int32
	var kW, kX, ep, y8, y9, za, zb, eq, kY, er, kZ, zc, es, zd, bt, et int32
	var ze, k0, eu, k1, k2, ev, k3, k4, ew, D, bu, k5, k6, ex, zf, zg int32
	var aZ, cT, aH, zh, zi, k7, k8, zj, k9, la, ey, bv, zk, zl, ez, cU int32
	var eA, eB, cV, cW, eC, eD, cX, eE, zm, lb, lc, cY, zn, cZ, ld, le int32
	var zo, lf, lg, eF, c0, lh, zp, li, lj, lk, ll, lm, ln, lo, lp, lq int32
	var eG, zq, zr, zs, lr, aI, zt, ls, zu, lt, zv, lu, zw, lv, zx, lw int32
	var zy, lx, ly, zz, bw, bx, lz, lA, lB, lC, lD, zA, lE, zB, zC, lF int32
	var zD, zE, lG, by, lH, lI, lJ, lK, zF, zG, eH, zH, zI, zJ, lL, eI int32
	var lM, lN, lO, lP, lQ, zK, lR, zL, zM, eJ, eK, zN, lS, lT, eL, lU int32
	var lV, eM, lW, lX, lY, lZ, zO, zP, zQ, l1, eN, zR, zS, zT, zU, eO int32
	var zV, zW, l2, l3, zX, zY, l4, zZ, l5, z0, l6, z1, l7, z2, l8, z3 int32
	var l9, z4, ma, z5, mb, z6, mc, z7, md, z8, me, z9, mf, Aa, mg, Ab int32
	var mh, Ac, mi, H, Ad, c1, c2, Ae, Af, c3, mj, mk, ml, Ag, Ah, Ai int32
	var eP, mm, mn, bz, Aj, Ak, c4, mo, mp, mq, Al, Am, An, eQ, mr, ms int32
	var c5, eR, Ao, Ap, c6, aJ, eS, mt, mu, mv, eT, mw, Aq, Ar, As, eU int32
	var mx, my, eV, At, eW, mz, Au, Av, Aw, eX, mA, mB, eY, Ax, eZ, a0 int32
	var Ay, Az, AA, e0, mC, mD, e1, e2, mE, mF, mG, mH, AB, c7, AC, c8 int32
	var e3, AD, mI, e4, a1, AE, AF, AG, e5, mJ, mK, e6, e7, mL, mM, mN int32
	var mO, AH, t, AI, c9, e8, AJ, AK, e9, mP, mQ, AL, AM, AN, fa, mR int32
	var mS, fb, fc, mT, mU, mV, a2, AO, AP, AQ, AR, AS, AT, da, R, bA int32
	var mW, mX, mY, mZ, m0, fd, m1, AU, AV, AW, fe, m2, m3, ff, AX, fg int32
	var m4, AY, AZ, A0, fh, m5, m6, fi, A1, fj, m7, A2, A3, A4, fk, m8 int32
	var m9, fl, A5, fm, na, A6, A7, A8, fn, nb, nc, fo, A9, fp, nd, Ba int32
	var Bb, Bc, fq, ne, nf, ng, fr, nh, ni, db, Bd, Be, dc, nj, nk, nl int32
	var Bf, Bg, Bh, fs, nm, nn, dd, no, Bi, de, bB, np, nq, nr, ft, ns int32
	var Bj, Bk, Bl, fu, nt, nu, fv, Bm, fw, nv, Bn, Bo, Bp, fx, nw, nx int32
	var ny, fy, nz, nA, nB, aK, Bq, Br, Bs, Bt, Bu, Bv, Bw, fz, fA, a3 int32
	var Bx, By, Bz, BA, BB, BC, fB, BD, nC, fC, BE, BF, BG, fD, nD, nE int32
	var nF, fE, nG, nH, df, nI, BH, BI, dg, fF, BJ, nJ, fG, nK, BK, BL int32
	var BM, fH, nL, nM, fI, fJ, nN, nO, nP, fK, BN, BO, dh, aL, fL, nQ int32
	var nR, nS, fM, nT, BP, BQ, BR, fN, nU, nV, fO, BS, fP, nW, BT, BU int32
	var BV, fQ, nX, nY, fR, BW, fS, nZ, BX, BY, BZ, fT, n0, n1, fU, fV int32
	var n2, n3, n4, di, B0, B1, B2, dj, ad, dk, n5, n6, n7, n8, fW, n9 int32
	var B3, B4, B5, fX, oa, ob, fY, B6, fZ, oc, B7, B8, B9, f0, od, oe int32
	var f1, Ca, f2, of, Cb, Cc, Cd, f3, og, oh, f4, Ce, f5, oi, Cf, Cg int32
	var Ch, f6, oj, ok, ol, f7, om, on, oo, Ci, Cj, ao, op, Ck, Cl, Cm int32
	var Cn, oq, or, Co, dl, os, ot, ou, ov, Cp, dm, Cq, dn, f8, Cr, ow int32
	var f9, a4, Cs, Ct, Cu, ga, ox, oy, gb, gc, oz, oA, oB, oC, Cv, do int32
	var Cw, dp, gd, Cx, oD, ge, a5, Cy, Cz, CA, gf, oE, oF, gg, gh, oG int32
	var oH, oI, oJ, CB, dq, CC, dr, gi, CD, oK, gj, a6, CE, CF, CG, gk int32
	var oL, oM, gl, gm, oN, oO, oP, oQ, CH, ds, CI, dt, gn, CJ, oR, gp int32
	var a7, CK, CL, CM, gq, oS, oT, gr, oU, oV, bC, bD, oW, CN, CO, gs int32
	var CP, oX, gt, CQ, CR, CS, gu, oY, oZ, gv, o0, o1, du, CT, CU, CV int32
	var CW, o2, CX, CY, CZ, C0, dv, C1, gw, C2, aM, C3, o3, a8, gx, gy int32
	var C4, C5, C6, o4, o5, o6, o7, C7, gz, C8, C9, Da, Db, Dc, Dd, gA int32
	var De, Df, o8, gB, o9, Dg, Dh, Di, Dj, dw, Dk, Dl, Dm, Dn, Do, dx int32
	var Dp, Dq, Dr, Ds, pa, Dt, Du, Dv, Dw, gC, Dx, Dy, Dz, DA, DB, DC int32
	var DD, bE, gD, DE, pb, DF, pc, DG, DH, gE, pd, gF, pe, pf, gG, DI int32
	var DJ, DK, DL, pg, gH, ph, pi, a9, pj, DM, dy, DN, dz, gI, DO, pk int32
	var gJ, ba, DP, DQ, DR, gK, pl, pm, gL, pn, po, pp, DS, dA, DT, dB int32
	var gM, DU, pq, gN, bb, DV, DW, DX, gO, pr, ps, gP, pt, pu, pv, dC int32
	var gQ, bc, pw, DY, DZ, D0, D1, px, D2, D3, D4, D5, py, D6, D7, D8 int32
	var D9, pz, Ea, Eb, Ec, Ed, pA, Ee, Ef, Eg, pB, pC, Eh, Ei, Ej, Ek int32
	var gR, pD, pE, gS, gT, bF, pF, pG, El, Em, En, pH, pI, Eo, Ep, Eq int32
	var Er, gU, bG, Es, Et, Eu, Ev, gV, Ew, Ex, gW, pJ, gX, pK, pL, aN int32
	var pM, Ey, Ez, EA, EB, gY, pN, pO, dD, EC, ED, k, bd, bH, pP, EE int32
	var pQ, pR, gZ, pS, pT, g0, EF, g1, pU, g2, EG, pV, EH, aO, EI, g3 int32
	var pW, EJ, EK, EL, dE, pX, pY, g4, EM, EN, EO, EP, g5, EQ, pZ, p0 int32
	var ER, ES, ET, EU, g6, p1, p2, p3, p4, g7, p5, p6, bI, g8, p7, p8 int32
	var p9, ae, EV, EW, S, EX, EY, qa, EZ, E0, be, E1, bf, qb, qc, E2 int32
	var aP, g9, qd, qe, ha, qf, qg, E3, E4, bg, qh, qi, qj, qk, ql, hb int32
	var E5, E6, bh, E7, E8, qm, E9, aQ, qn, Fa, Fb, hc, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, Fc, Fd, Fe, hd, qA, qB, bJ, Ff int32
	var Fg, qC, T, Fh, Fi, bi, Fj, bj, qD, qE, Fk, ap, he, qF, qG, hf int32
	var qH, qI, Fl, Fm, bk, Fn, Fo, hg, bl, qJ, qK, hh, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, aR, qT, l, qU, qV, qW, qX, p, hi, qY, Fp, Fq int32
	var c, hj, qZ, Fr, Fs, Ft, dF, q0, q1, hk, hl, q2, q3, Fu, Fv, Fw int32
	var q4, q5, Fx, Fy, Fz, FA, q6, q7, FB, FC, FD, FE, hm, bK, FF, FG int32
	var FH, FI, hn, FJ, FK, q8, ho, q9, FL, ra, hp, rb, hq, rc, rd, FM int32
	var FN, FO, re, rf, FP, FQ, rg, rh, hr, ri, rj, hs, ht, rk, rl, FR int32
	var FS, FT, rm, rn, FU, FV, FW, FX, hu, bL, FY, FZ, F0, F1, hv, F2 int32
	var F3, hw, ro, hx, rp, rq, F4, F5, F6, rr, rs, F7, F8, rt, ru, hy int32
	var rv, rw, hz, hA, rx, ry, F9, Ga, Gb, hB, bM, Gc, Gd, Ge, Gf, hC int32
	var Gg, Gh, hD, rz, hE, rA, rB, Gi, Gj, Gk, rC, rD, Gl, Gm, rE, rF int32
	var hF, rG, rH, hG, hH, rI, rJ, Gn, Go, Gp, hI, bN, Gq, Gr, Gs, Gt int32
	var hJ, Gu, Gv, hK, rK, hL, rL, rM, Gw, Gx, Gy, rN, rO, Gz, GA, rP int32
	var rQ, hM, rR, rS, rT, rU, rV, hN, GB, rW, GC, GD, bO, GE, GF, GG int32
	var rX, GH, GI, rY, rZ, r0, hO, r1, r2, r3, r4, r5, hP, GJ, r6, GK int32
	var GL, bP, GM, GN, GO, r7, GP, GQ, r8, r9, sa, hQ, sb, sc, dG, hR int32
	var sd, se, GR, GS, GT, hS, bQ, GU, GV, GW, GX, aS, GY, hT, sf, hU int32
	var sg, sh, dH, GZ, G4, Ha, Hb, Hc, si, sj, hV, Hd, He, Hf, sk, Hg int32
	var Hh, sl, sm, hW, sn, so, hX, hY, sp, sq, Hi, Hj, Hk, hZ, bR, Hl int32
	var Hm, Hn, Ho, h0, Hp, Hq, h1, sr, h2, ss, st, dI, Hr, Hs, Ht, su int32
	var h3, sv, sw, Hu, dJ, sx, Hv, Hw, Hx, sy, Hy, Hz, sz, sA, h4, sB int32
	var sC, dK, aq, sD, sE, HA, HB, HC, h5, bS, HD, HE, HF, HG, h6, HH int32
	var HI, bT, HJ, HK, h7, HL, HM, HN, HO, h8, sF, sG, sH, h9, HP, HQ int32
	var HR, sI, HS, HT, sJ, sK, ia, sL, sM, dL, ib, sN, sO, HU, HV, HW int32
	var ic, bU, HX, HY, HZ, H0, aT, H1, id, sP, ie, sQ, sR, dM, H2, H3 int32
	var H4, H5, H6, sS, sT, ig, H7, H8, H9, sU, Ia, Ib, sV, sW, ih, sX int32
	var sY, sZ, ii, s0, s1, Ic, Id, Ie, ij, bV, If, Ig, Ih, Ii, ik, Ij int32
	var Ik, il, s2, im, s3, s4, dN, Il, Im, In, s5, in, s6, s7, Io, dO int32
	var s8, Ip, Iq, Ir, s9, Is, It, ta, tb, io, tc, td, dP, ar, te, tf int32
	var Iu, Iv, Iw, ip, bW, Ix, Iy, Iz, IA, iq, IB, IC, bX, ID, IE, ir int32
	var IF, IG, IH, II, is, tg, th, ti, it, IJ, IK, IL, tj, IM, IN, tk int32
	var tl, iu, tm, tn, dQ, iv, to, tp, IO, IP, IQ, iw, bY, IR, IS, IT int32
	var IU, aU, IV, ix, tq, iy, tr, ts, dR, IW, IX, IY, IZ, I0, tt, tu int32
	var iz, I1, I2, I3, tv, I4, I5, tw, tx, iA, ty, tz, iB, iC, tA, tB int32
	var I6, I7, I8, iD, bZ, I9, Ja, Jb, Jc, iE, Jd, Je, iF, tC, iG, tD int32
	var tE, dS, Jf, Jg, Jh, tF, iH, tG, tH, Ji, dT, tI, Jj, Jk, Jl, tJ int32
	var Jm, Jn, tK, tL, iI, tM, tN, dU, as, tO, tP, Jo, Jp, Jq, iJ, b0 int32
	var Jr, Js, Jt, Ju, iK, Jv, Jw, b1, Jx, Jy, iL, Jz, JA, JB, JC, iM int32
	var tQ, tR, tS, iN, JD, JE, JF, tT, JG, JH, tU, tV, iO, tW, tX, iP int32
	var iQ, tY, tZ, JI, JJ, JK, iR, b2, JL, JM, JN, JO, aV, JP, iS, t0 int32
	var iT, t1, t2, dV, JQ, JR, JS, JT, JU, t3, t4, iU, JV, JW, JX, t5 int32
	var JY, JZ, t6, t7, iV, t8, t9, iW, iX, ua, ub, J0, J1, J2, iY, b3 int32
	var J3, J4, J5, J6, iZ, J7, J8, i0, uc, i1, ud, ue, dW, J9, Ka, Kb int32
	var uf, i2, ug, uh, Kc, dX, ui, Kd, Ke, Kf, uj, Kg, Kh, uk, ul, i3 int32
	var um, un, dY, at, uo, up, Ki, Kj, Kk, i4, b4, Kl, Km, Kn, Ko, i5 int32
	var Kp, Kq, b5, Kr, Ks, i6, Kt, Ku, Kv, Kw, i7, uq, ur, us, i8, Kx int32
	var Ky, Kz, ut, KA, KB, uu, uv, i9, uw, ux, ja, jb, uy, uz, KC, KD int32
	var KE, uA, uB, KF, KG, KH, KI, uC, uD, KJ, KK, KL, KM, jc, b6, KN int32
	var KO, KP, KQ, jd, KR, KS, je, uE, jf, uF, uG, KT, KU, KV, uH, uI int32
	var KW, KX, uJ, uK, jg, uL, uM, jh, KY, KZ, ji, K0, uN, uO, K1, K2 int32
	var K3, K4, jj, uP, uQ, uR, uS, uT, uU, uV, uW, jk, au, uX, uY, K5 int32
	var K6, K7, b7, K8, K9, La, Lb, av, Lc, b8, uZ, u0, Ld, Le, Lf, u1 int32
	var u2, b9, U, u3, u4, Lg, Lh, Li, jl, u5, Lj, Lk, Ll, ca, Lm, Ln int32
	var Lo, Lp, aw, Lq, cb, u6, u7, Lr, Ls, Lt, u8, u9, cc, Lu, Lv, aW int32
	var Lw, Lx, bm, bn, va, vb, vc, vd, w, y, ve, vf, vg, q, vh, vi int32
	var u, jm, vj, vk, Ly, jn, vl, Lz, LA, vm, vn, jo, v, jp, vo, vp int32
	var LB, LC, LD, jq, LE, LF, LG, vq, vr, LH, LI, vs, vt, jr, vu, vv int32
	var js, jt, af, vw, vx, LJ, LK, LL, vy, vz, LM, LN, LO, LP, vA, vB int32
	var LQ, LR, LS, LT, ju, cd, LU, LV, LW, LX, jv, LY, LZ, L0, L3, ce int32
	var L4, L6, vC, Ma, Mb, vD, Mc, Md, Me, Mf, vE, jw, jx, Mg, Mh, vF int32
	var jy, vG, vH, jz, Mi, Mj, Mk, vI, vJ, Ml, Mm, vK, vL, jA, vM, vN int32
	var dZ, d0, ax, vO, vP, Mn, Mo, Mp, jB, cf, Mq, Mr, Ms, Mt, aX, Mu int32
	var cg, Mv, Mw, Mx, jC, My, Mz, vQ, vR, jD, jE, MA, MB, MC, vS, MD int32
	var ME, vT, vU, jF, vV, vW, jG, jH, ch, vX, vY, MF, MG, MH, jI, ci int32
	var MI, MJ, MK, ML, aY, MM, jJ, vZ, jK, v0, v1, d1, MN, MO, v2, v3 int32
	var v4, MP, d2, jL, MQ, MR, MS, v5, MT, MU, v6, v7, jM, v8, v9, jN int32
	var jO, d3, jP, wa, MV, MW, MX, cj, MY, MZ, M0, M1, ag, M2, jQ, wb int32
	var jR, wc, wd, jS, M3, M4, M5, we, M6, M7, wf, wg, wh, wi, jT, ay int32
	var wj, wk, M8, M9, Na, ck, Nb, Nc, Nd, Ne, jU, Nf, Ng, cl, jV, Nh int32
	var Ni, Nj, wl, wm, Nk, Nl, wn, wo, jW, wp, wq, jX, jY, d4, jZ, wr int32
	var Nm, Nn, No, cm, Np, Nq, Nr, Ns, ah, Nt, j0, ws, j1, wt, wu, j2 int32
	var Nu, Nv, Nw, wv, Nx, Ny, ww, wx, wy, wz, j3, V, wA, wB, Nz, NA int32
	var NB, wC, wD, NC, ND, NE, j4, wE, NF, NG, NH, j5, wF, wG, NI, NJ int32
	var NK, wH, wI, NL, NM, NN, NO, wJ, wK, NP, NQ, NR, NS, wL, j6, NT int32
	var NU, NV, NW, cn, NX, NY, NZ, N0, ab, N1, wM, j7, wN, wO, wP, j8 int32
	var wQ, wR, j9, N2, N3, N4, wS, N5, N6, wT, wU, wV, W, x, wW, N7 int32
	var N8, N9, wX, Oa, Ob, Oc, wY, Od, Oe, Of, ka, wZ, Og, Oh, Oi, w0 int32
	var Oj, Ok, Ol, Om, w1, On, Oo, Op, Oq, w2, Or, Os, Ot, Ou, co, w3 int32
	var Ov, Ow, Ox, Oy, ac, Oz, w4, kb, w5, w6, w7, kc, w8, w9, kd, OA int32
	var OB, OC, xa, OD, OE, xb, xc, xd, xe, ke, az, xf, xg, OF, OG, OH int32
	var cp, OI, OJ, OK, OL, kf, OM, ON, cq, kg, OO, OP, OQ, xh, xi, OR int32
	var OS, xj, xk, kh, xl, xm, ki, kj, d5, xn, OT, OU, OV, cr, OW, OX int32
	var OY, OZ, ai, O0, kk, xo, kl, xp, xq, km, O1, O2, O3, xr, O4, O5 int32
	var xs, xt, xu, kn, aj, xv, O6, O7, O8, xw, O9, Pa, Pb, cs, Pc, Pd int32
	var Pe, Pf, ko, Pg, Ph, ct, kp, Pi, Pj, Pk, xx, xy, Pl, Pm, xz, kq int32
	var xA, xB, xC, kr, bo, xD, Pn, Po, Pp, xE, Pq, Pr, Ps, Pt, xF, Pu int32
	var Pv, Pw, Px, cu, Py, Pz, PA, PB, ak, PC, ks, xG, kt, xH, xI, ku int32
	var PD, PE, PF, xJ, PG, PH, xK, xL, xM, PI, PJ, PK, aA, xN, PL, xO int32
	var xP, xQ, xR, PM, PN, PO, xS, xT, kv, xU, xV, xW, xX, xY, xZ, bp int32
	var x0, x1, x2, PP, PQ, PR, x3, x4, aB, al, cv, x5, x6, n, o, cw int32
	var cx, x7, kw, kx, ky, kz, cy, cz, cA, cB, cC, x8, x9, bq, ya, kA int32
	var cD, d6, yb, kB, cE, cF, yc, kC, d7, cG, yd, kD, cH, cI, d8, d9 int32
	var cJ, br, cK, cL, cM, ye, yf, yg, yh, yi, yj, yk, yl, kE, kF, kG int32
	var ym, yn, yo, yp, yq, kH, cN, cO, kI, r, s, yr, kJ, kK, kL, kM int32
	var A, B, C, I, J, K, ys, L, N, O, P, Q, yt, X, Y, Z int32
	var yu, E, F, G, ea, eb, ec, ed, ee, ef, eg, eh, ei, yv, bs, yw int32
	var z, ej, ek, aC, aD, aE, yx, yy, yz, yA, yB, yC, cP, PS, PT, PU int32
	var yD, yE, yF, yG, yH, cQ, am, aF, aG, cR, d, e, f, i, g, h int32
	var j, el, yI, yJ, em, yK, yL, en, yM, yN, yO, yP, yQ, yR, yS, yT int32
	var yU, yV, yW, yX, PV, yY, PW, PX, kN, yZ, eo, PY, y0, y1, PZ, P0 int32
	var P1, P2, P3, P4, y2, kO int32
	var P5, P6, P7, P8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zc, Ew, EQ, FJ, F2, Gg, Gu, GY, Hp, HH, H1, Ij, IB, IV, Jd, Jv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JP, J7, Kp, KR, K0, Lc, Lq, LY, L0, Mu, MM, M2, Nf, Nt, N1, Oz
	_, _, _, _, _ = OM, O0, Pg, PC, PL
	aa = 0
	y3 = m.G0
	b = y3 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	y4 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[2])))
	if kP == aa {
		goto du
	}
	if kP == l0 {
		kO = aa
		goto aK
	}
	y5 = m.G1
	y6 = m.G6
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	m.Env.PyErr_SetString(m, y7, y5+97462)
	a = m.M
	kO = -1
aK:
	m.G0 = b + 288
	return kO
du:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kQ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kQ + 1
dv:
	kR = m.G1
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[2]))) = l0
	cS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[3]))) = cS
	an = 1
	if cS == 0 {
		am = an
		goto j
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kS {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kS + 1
dw:
	kT = m.G1
	kU = m.Env.PyImport_AddModuleRef(m, kT+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[4]))) = kU
	if kU == 0 {
		am = an
		goto j
	}
	kV = m.G1
	kW = m.Env.PyImport_AddModuleRef(m, kV+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[5]))) = kW
	if kW == 0 {
		am = an
		goto j
	}
	kX = 0
	ep = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	y9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[4])))
	za = m.Env.PyObject_SetAttrString(m, y8, ep+82552, y9)
	a = m.M
	if za < kX {
		aF = kX
		aG = an
		goto l
	}
	zb = m.G7
	eq = *(*int32)(unsafe.Add(a, uint32(zb)))
	if eq&-65536 == 51314688 {
		goto aL
	}
	kY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eq)>>(uint(kY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er + 11878
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = er + 45249
	kZ = b + 80
	zc = m.Env.PyOS_snprintf(m, kZ, int32(200), er+66868, b+kY)
	a = m.M
	es = 0
	zd = m.Env.PyErr_WarnEx(m, es, kZ, int32(1))
	a = m.M
	if es <= zd {
		goto aL
	}
	bt = 0
	d = es
	e = bt
	f = bt
	i = 1
	g = bt
	h = bt
	j = bt
a:
	el = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if el == 0 {
		goto M
	}
	yI = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < yI {
		goto M
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = yJ
	if yJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
M:
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if em == 0 {
		goto N
	}
	yK = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < yK {
		goto N
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = yL
	if yL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
N:
	en = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if en == 0 {
		goto O
	}
	yM = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < yM {
		goto O
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = yN
	if yN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
O:
	if d == 0 {
		goto P
	}
	yO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < yO {
		goto P
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = yP
	if yP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if e == 0 {
		goto Q
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < yQ {
		goto Q
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = yR
	if yR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	yS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < yS {
		goto R
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = yT
	if yT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	yU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < yU {
		goto S
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = yV
	if yV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if h == 0 {
		goto T
	}
	yW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < yW {
		goto T
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = yX
	if yX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	PV = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[2])))
	if yY == 0 {
		goto dx
	}
	PW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[3])))
	if j^1|base.B2i32(PX == 0) != 0 {
		eo = yY
		goto dy
	}
	kN = m.G1
	Fn7453(m, kN+11873, i, kN+996)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[2])))
	if yZ == 0 {
		goto m
	}
	eo = yZ
dy:
	PY = m.G1
	*(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[2]))) = 0
	y0 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < y0 {
		goto m
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = y1
	if y1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
m:
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[2])))
	if P4 != 0 {
		goto dz
	}
	y2 = -1
dA:
	kO = y2
	goto aK
l:
	cR = 0
	d = aF
	e = cR
	f = cR
	i = aG
	g = cR
	h = cR
	j = cR
	goto a
j:
	aF = 0
	aG = am
	goto l
aL:
	et = 0
	ze = m.G1
	k0 = m.Env.PyTuple_New(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[6]))) = k0
	if k0 == et {
		aF = et
		aG = an
		goto l
	}
	eu = 0
	k1 = m.G1
	k2 = m.Env.PyBytes_FromStringAndSize(m, k1+102944, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[7]))) = k2
	if k2 == eu {
		aF = eu
		aG = an
		goto l
	}
	ev = 0
	k3 = m.G1
	k4 = m.Env.PyUnicode_FromStringAndSize(m, k3+102944, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[8]))) = k4
	if k4 == ev {
		aF = ev
		aG = an
		goto l
	}
	ew = 0
	D = m.Env.PyBytes_FromStringAndSize(m, ew, int32(4526))
	a = m.M
	if D == ew {
		aF = ew
		aG = an
		goto l
	}
	bu = D + 16
	k5 = 0
	k6 = k5
	ex = k5
dB:
	zf = m.G1
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(zf+457680+ex))))
	aZ = k6
	cT = zg | 65280
	aH = ex + 1
dC:
	if cT&1 == 0 {
		goto dD
	}
	zh = m.G1
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(zh+457680+aH))))
	*(*uint8)(unsafe.Add(a, uint32(bu+aZ))) = uint8(zi)
	k7 = 1
	cV = aZ + k7
	cW = aH + k7
dE:
	if 4526 <= uint32(cV) {
		goto dF
	}
	if cT&512 == 0 {
		k6 = cV
		ex = cW
		goto dB
	}
	aZ = cV
	cT = int32(uint32(cT) >> 1)
	aH = cW
	goto dC
dF:
	if cW != 2965 {
		goto dG
	}
	eC = 0
	eD = eC
	cX = eC
	eE = eC
dH:
	zm = m.G1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(zm+456448+cX))))
	lc = 0
	cY = m.Env.PyUnicode_DecodeUTF8(m, bu+eD, lb, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	if cY == lc {
		cZ = cY
		goto aM
	}
	if uint32(eE) < 39 {
		cZ = cY
		goto aM
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	zn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cZ = zn
aM:
	if cZ != 0 {
		goto dI
	}
	ld = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ld {
		goto U
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = le
	if le != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	aF = 0
	aG = 1
	goto l
dD:
	k8 = aH + 2
	zj = m.G1
	k9 = zj + 457680 + aH
	la = int32(*(*int8)(unsafe.Add(a, uint32(k9))))
	ey = la & 255
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k9+1))))
	if la <= -1 {
		goto dJ
	}
	ez = k8
	cU = bv
	eA = ey
aN:
	eB = cU + 3
	if eB == 0 {
		goto dK
	}
	base.MemoryCopy(m, bu+aZ, bu+(aZ-(eA+cU))+-3, eB)
dK:
	cV = eB + aZ
	cW = ez
	goto dE
dJ:
	if !(base.I32_extend8_s(bv) < 0) {
		ez = k8
		cU = bv & 31
		eA = bv<<2&384 + ey
		goto aN
	}
	zk = m.G1
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(zk+457680+aH+2))))
	ez = aH + 3
	cU = zl
	eA = bv<<7&16256 + ey
	goto aN
aO:
	cQ = 0
	d = cQ
	e = yH
	f = cQ
	i = yD
	g = cQ
	h = cQ
	j = cQ
	goto a
aP:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aF = 0
	aG = yG
	goto l
dG:
	PS = m.G1
	PT = m.G6
	PU = *(*int32)(unsafe.Add(a, uint32(PT)))
	m.Env.PyErr_SetString(m, PU, PS+66037)
	a = m.M
	yD = 1
	yE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < yE {
		yH = 0
		goto aO
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = yF
	if yF != 0 {
		yH = 0
		goto aO
	}
	yG = yD
	goto aP
dL:
	eF = lf
	c0 = -132
dM:
	lh = m.G1
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(lh+457536+c0+132))))
	li = zp & 127
	lj = m.Env.PyBytes_FromStringAndSize(m, bu+eF, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lh+924372+c0+1600))) = lj
	if lj != 0 {
		goto dN
	}
	lk = 1
	ll = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ll {
		yC = 0
		goto dO
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lm
	ln = 0
	if lm == ln {
		yG = lk
		goto aP
	}
	yC = ln
dO:
	cP = 0
	d = cP
	e = cP
	f = yC
	i = lk
	g = cP
	h = cP
	j = cP
	goto a
dI:
	zo = m.G1
	*(*int32)(unsafe.Add(a, uint32(zo+924372+cX+388))) = cZ
	lf = eD + lb
	lg = eE + 1
	if lg != 270 {
		eD = lf
		cX = cX + 4
		eE = lg
		goto dH
	}
	goto dL
dP:
	lp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lp {
		goto aQ
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lq
	if lq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	eG = 388
dQ:
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq+924372+eG)))
	zs = m.Env.PyObject_Hash(m, zr)
	a = m.M
	if zs == -1 {
		goto U
	}
	lr = eG + 4
	if lr != 1600 {
		eG = lr
		goto dQ
	}
	aI = 1
	zt = m.G1
	ls = m.Env.PyLong_FromLong(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[9]))) = ls
	if ls == 0 {
		am = aI
		goto j
	}
	zu = m.G1
	lt = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[10]))) = lt
	if lt == 0 {
		am = aI
		goto j
	}
	zv = m.G1
	lu = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[11]))) = lu
	if lu == 0 {
		am = aI
		goto j
	}
	zw = m.G1
	lv = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[12]))) = lv
	if lv == 0 {
		am = aI
		goto j
	}
	zx = m.G1
	lw = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[13]))) = lw
	if lw == 0 {
		am = aI
		goto j
	}
	zy = m.G1
	lx = m.Env.PyLong_FromLong(m, int32(1048576))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[14]))) = lx
	if lx == 0 {
		am = aI
		goto j
	}
	ly = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ly == 0 {
		goto D
	}
	zz = m.G1
	bw = m.Env.PyUnicode_FromStringAndSize(m, zz+92420, int32(9))
	a = m.M
	if bw == 0 {
		goto D
	}
	bx = m.Env.PyObject_GetItem(m, ly, bw)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lz {
		goto aR
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lA
	if lA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aR:
	if bx == 0 {
		goto D
	}
	lB = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lC {
		goto aS
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lD
	if lD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aS:
	if lB == -1 {
		goto D
	}
	zA = m.G1
	*(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[15]))) = lB
dR:
	lF = 0
	zD = m.Env.PyErr_Occurred(m)
	a = m.M
	if zD != 0 {
		z = lF
		goto d
	}
	zE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = zE
	lG = 1
	by = m.Env.PyTuple_Pack(m, lG, b)
	a = m.M
	if by == 0 {
		goto dS
	}
	lH = m.G1
	lI = Fn7432(m, 0, lH+782960, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[16]))) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lJ {
		eH = lI
		goto dT
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lK
	if lK != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dU:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[16])))
	eH = zG
dT:
	if eH != 0 {
		lL = eH
		goto dV
	}
dS:
	zH = m.Env.PyErr_Occurred(m)
	a = m.M
	if zH != 0 {
		ej = lF
		ek = lG
		goto V
	}
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[16])))
	lL = zJ
dV:
	eI = 0
	lM = m.G1
	lN = Fn7432(m, lL, lM+783048, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[17]))) = lN
	if lN == eI {
		goto dW
	}
	lO = m.G1
	lP = 0
	lQ = Fn7432(m, lP, lO+783068, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[18]))) = lQ
	if lQ != 0 {
		goto dX
	}
dW:
	zK = m.Env.PyErr_Occurred(m)
	a = m.M
	if zK != 0 {
		z = eI
		goto d
	}
dX:
	lR = 0
	zL = m.Env.PyErr_Occurred(m)
	a = m.M
	if zL != 0 {
		z = lR
		goto d
	}
	zM = m.Env.PyErr_Occurred(m)
	a = m.M
	if zM != 0 {
		z = lR
		goto d
	}
	eJ = m.G1
	eK = 0
	zN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[16])))
	lS = Fn7432(m, zN, eJ+783632, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[19]))) = lS
	if lS == eK {
		goto W
	}
	lT = m.G1
	eL = 0
	lU = Fn7432(m, eL, lT+783652, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[20]))) = lU
	if lU == eL {
		goto W
	}
	lV = m.G1
	eM = 0
	lW = Fn7432(m, eM, lV+783672, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[21]))) = lW
	if lW == eM {
		goto W
	}
	lX = m.G1
	lY = 0
	lZ = Fn7432(m, lY, lX+783692, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[22]))) = lZ
	if lZ != 0 {
		goto dY
	}
W:
	zO = m.Env.PyErr_Occurred(m)
	a = m.M
	if zO != 0 {
		z = eK
		goto d
	}
dY:
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[23])))
	if zQ == 0 {
		goto dZ
	}
	l1 = 0
	eN = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[2])))
	zS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[24])))
	zT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[25])))
	zU = m.Env.PyObject_SetAttr(m, zR, zS, zT)
	a = m.M
	if zU < l1 {
		z = l1
		goto d
	}
dZ:
	eO = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eO != 0 {
		goto d0
	}
	ej = 0
	ek = 1
V:
	aC = ej
	aD = 0
	aE = ek
o:
	yx = aC
	yy = aD
	yz = 0
	yA = aE
d1:
	yB = 0
	d = yx
	e = yy
	f = yz
	i = yA
	g = yB
	h = yB
	j = 1
	goto a
dN:
	lo = c0 + 4
	if lo != 0 {
		eF = eF + li
		c0 = lo
		goto dM
	}
	goto dP
d:
	ej = z
	ek = 1
	goto V
aT:
	ej = 0
	ek = yw
	goto V
D:
	lE = 1
	zB = m.G1
	*(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[15]))) = lE
	zC = m.Env.PyErr_Occurred(m)
	a = m.M
	if zC != 0 {
		yw = lE
		goto aT
	}
	goto dR
d0:
	zV = m.G1
	zW = m.Env.PyDict_GetItemString(m, eO, zV+11878)
	a = m.M
	if zW != 0 {
		goto d2
	}
	l2 = 0
	l3 = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[2])))
	zY = m.Env.PyDict_SetItemString(m, eO, l3+11878, zX)
	a = m.M
	if zY < l2 {
		z = l2
		goto d
	}
d2:
	l4 = 0
	zZ = Fn7433(m)
	a = m.M
	if zZ < l4 {
		z = l4
		goto d
	}
	l5 = 0
	z0 = Fn7434(m)
	a = m.M
	if z0 < l5 {
		z = l5
		goto d
	}
	l6 = 0
	z1 = Fn7435(m)
	a = m.M
	if z1 < l6 {
		z = l6
		goto d
	}
	l7 = 0
	z2 = Fn7436(m)
	a = m.M
	if z2 < l7 {
		z = l7
		goto d
	}
	l8 = 0
	z3 = Fn7437(m)
	a = m.M
	if z3 < l8 {
		z = l8
		goto d
	}
	l9 = 0
	z4 = Fn7438(m)
	a = m.M
	if z4 < l9 {
		z = l9
		goto d
	}
	ma = 0
	z5 = Fn7439(m)
	a = m.M
	if z5 < ma {
		z = ma
		goto d
	}
	mb = 0
	z6 = Fn7440(m)
	a = m.M
	if z6 < mb {
		z = mb
		goto d
	}
	mc = 0
	z7 = Fn7441(m)
	a = m.M
	if z7 < mc {
		bs = mc
		goto p
	}
	md = 0
	z8 = Fn7442(m)
	a = m.M
	if z8 < md {
		bs = md
		goto p
	}
	me = 0
	z9 = Fn7443(m)
	a = m.M
	if z9 < me {
		bs = me
		goto p
	}
	mf = 0
	Aa = Fn7444(m)
	a = m.M
	if Aa < mf {
		bs = mf
		goto p
	}
	mg = 0
	Ab = Fn7445(m)
	a = m.M
	if Ab < mg {
		bs = mg
		goto p
	}
	mh = 0
	Ac = Fn7446(m)
	a = m.M
	if Ac < mh {
		bs = mh
		goto p
	}
	mi = 0
	H = 1
	Ad = Fn7447(m)
	a = m.M
	if mi <= Ad {
		goto d3
	}
	c1 = 0
	d = c1
	e = mi
	f = c1
	i = 1
	g = c1
	h = c1
	j = H
	goto a
p:
	aC = 0
	aD = bs
	aE = 1
	goto o
d3:
	c2 = 0
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[26])))
	c3 = Fn7448(m, Af, c2, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	mj = 3
	if c3 == c2 {
		E = c2
		F = mj
		G = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	mk = 0
	ml = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[3])))
	Ah = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[26])))
	Ai = m.Env.PyDict_SetItem(m, Ag, Ah, c3)
	a = m.M
	if Ai < mk {
		X = mk
		Y = mj
		Z = H
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mm {
		goto aU
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = mn
	if mn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
aU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[27])))
	c4 = Fn7448(m, Ak, bz, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c4
	mo = 4
	if c4 == bz {
		E = bz
		F = mo
		G = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	mp = 0
	mq = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[3])))
	Am = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[27])))
	An = m.Env.PyDict_SetItem(m, Al, Am, c4)
	a = m.M
	if An < mp {
		X = mp
		Y = mo
		Z = H
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mr = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < mr {
		goto aV
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ms
	if ms != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aV:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	eR = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ao
	P5 = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P5
	Ap = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	c6 = Fn7448(m, Ap, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	aJ = 5
	if c6 == c5 {
		I = c5
		J = aJ
		K = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	eS = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[29])))
	mu = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[31])))
	mv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[28])))
	eT = Fn7449(m, c6, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	if eT == 0 {
		E = c5
		F = aJ
		G = H
		goto f
	}
	mw = 0
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[3])))
	As = m.Env.PyDict_SetItem(m, Ar, mv, eT)
	a = m.M
	if As < mw {
		E = mw
		F = aJ
		G = H
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < mx {
		goto aW
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = my
	if my != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
aW:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV
	At = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eW = Fn7449(m, At, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	if eW == eV {
		E = eV
		F = aJ
		G = H
		goto f
	}
	mz = 0
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[3])))
	Aw = m.Env.PyDict_SetItem(m, Av, mt, eW)
	a = m.M
	if Aw < mz {
		E = mz
		F = aJ
		G = H
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mA = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mA {
		goto aX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = mB
	if mB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aX:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eZ = Fn7449(m, Ax, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	if eZ == eY {
		E = eY
		F = aJ
		G = H
		goto f
	}
	a0 = 0
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[3])))
	AA = m.Env.PyDict_SetItem(m, Az, mu, eZ)
	a = m.M
	if AA < a0 {
		d = a0
		e = a0
		f = a0
		i = aJ
		g = a0
		h = a0
		j = H
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mC = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mC {
		goto aY
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = mD
	if mD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
aY:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < mE {
		goto aZ
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = mF
	if mF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aZ:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AB
	c7 = 1
	AC = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[33])))
	c8 = Fn7448(m, AC, b+80, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8
	e3 = 6
	if c8 == mG {
		I = e1
		J = e3
		K = c7
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	AD = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[32])))
	e4 = Fn7449(m, c8, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e4
	if e4 == 0 {
		E = e1
		F = e3
		G = c7
		goto f
	}
	a1 = 0
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[3])))
	AG = m.Env.PyDict_SetItem(m, AF, mI, e4)
	a = m.M
	if AG < a1 {
		d = a1
		e = a1
		f = a1
		i = e3
		g = a1
		h = a1
		j = c7
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mJ = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mJ {
		goto a0
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = mK
	if mK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
a0:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mL = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mL {
		goto a1
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = mM
	if mM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
a1:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AH
	t = 1
	AI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[35])))
	c9 = Fn7448(m, AI, b+80, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	e8 = 7
	if c9 == mN {
		I = e6
		J = e8
		K = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[34])))
	e9 = Fn7449(m, c9, AK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	if e9 == 0 {
		E = e6
		F = e8
		G = t
		goto f
	}
	mP = 0
	mQ = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[3])))
	AM = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[36])))
	AN = m.Env.PyDict_SetItem(m, AL, AM, e9)
	a = m.M
	if AN < mP {
		X = mP
		Y = e8
		Z = t
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mR = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < mR {
		goto a2
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = mS
	if mS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
a2:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mT = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mT {
		goto a3
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mU
	if mU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
a3:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mV
	a2 = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AP
	AQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = AQ
	AR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	da = Fn7448(m, AT, b+80, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	R = 8
	if da == mV {
		I = fb
		J = R
		K = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	bA = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	mX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	mY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	fd = Fn7449(m, da, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	if fd == 0 {
		E = fb
		F = R
		G = t
		goto f
	}
	m1 = 0
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[3])))
	AW = m.Env.PyDict_SetItem(m, AV, m0, fd)
	a = m.M
	if AW < m1 {
		E = m1
		F = R
		G = t
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m2 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < m2 {
		goto a4
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = m3
	if m3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
a4:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ff
	AX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fg = Fn7449(m, AX, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg
	if fg == ff {
		E = ff
		F = R
		G = t
		goto f
	}
	m4 = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[3])))
	A0 = m.Env.PyDict_SetItem(m, AZ, mW, fg)
	a = m.M
	if A0 < m4 {
		E = m4
		F = R
		G = t
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < m5 {
		goto a5
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = m6
	if m6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
a5:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fj = Fn7449(m, A1, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	if fj == fi {
		A = fi
		B = R
		C = t
		goto e
	}
	m7 = 0
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[3])))
	A4 = m.Env.PyDict_SetItem(m, A3, mX, fj)
	a = m.M
	if A4 < m7 {
		A = m7
		B = R
		C = t
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m8 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < m8 {
		goto a6
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = m9
	if m9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
a6:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fl
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fm = Fn7449(m, A5, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	if fm == fl {
		A = fl
		B = R
		C = t
		goto e
	}
	na = 0
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[3])))
	A8 = m.Env.PyDict_SetItem(m, A7, mY, fm)
	a = m.M
	if A8 < na {
		A = na
		B = R
		C = t
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto a7
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
a7:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fo
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fp = Fn7449(m, A9, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fp
	if fp == fo {
		A = fo
		B = R
		C = t
		goto e
	}
	nd = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[3])))
	Bc = m.Env.PyDict_SetItem(m, Bb, mZ, fp)
	a = m.M
	if Bc < nd {
		X = nd
		Y = R
		Z = t
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ne = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ne {
		goto a8
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = nf
	if nf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
a8:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ng
	fr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nh = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nh {
		goto a9
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = ni
	if ni != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a9:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[43])))
	dc = Fn7448(m, Be, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	nj = 10
	if dc == db {
		A = ng
		B = nj
		C = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	nk = 0
	nl = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[3])))
	Bg = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[43])))
	Bh = m.Env.PyDict_SetItem(m, Bf, Bg, dc)
	a = m.M
	if Bh < nk {
		X = nk
		Y = nj
		Z = t
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nm = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nm {
		goto ba
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = nn
	if nn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
ba:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	no = m.G1
	P6 = *(*int64)(unsafe.Add(a, uint32(no)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P6
	Bi = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[45])))
	de = Fn7448(m, Bi, b+80, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	bB = 12
	if de == dd {
		I = dd
		J = bB
		K = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[46])))
	nr = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[44])))
	ft = Fn7449(m, de, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ft
	if ft == 0 {
		A = dd
		B = bB
		C = t
		goto e
	}
	ns = 0
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[3])))
	Bl = m.Env.PyDict_SetItem(m, Bk, nr, ft)
	a = m.M
	if Bl < ns {
		A = ns
		B = bB
		C = t
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nt = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < nt {
		goto bb
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nu
	if nu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bb:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fv
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fw = Fn7449(m, Bm, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fw
	if fw == fv {
		X = fv
		Y = bB
		Z = t
		goto i
	}
	nv = 0
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[3])))
	Bp = m.Env.PyDict_SetItem(m, Bo, nq, fw)
	a = m.M
	if Bp < nv {
		X = nv
		Y = bB
		Z = t
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nw = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nw {
		goto bc
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = nx
	if nx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bc:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ny
	fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nz {
		goto bd
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = nA
	if nA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bd:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nB
	aK = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Bq
	Br = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Br
	Bs = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Bs
	Bt = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[53])))
	fz = Fn7448(m, Bw, b+80, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fz
	fA = 13
	if fz == nB {
		X = ny
		Y = fA
		Z = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	a3 = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = By
	Bz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = BA
	BB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = BB
	BC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = BC
	fB = 0
d4:
	BD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nC = *(*int32)(unsafe.Add(a, uint32(b+80+fB)))
	fC = Fn7449(m, BD, nC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	if fC == 0 {
		cN = fA
		cO = t
		goto s
	}
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[3])))
	BG = m.Env.PyDict_SetItem(m, BF, nC, fC)
	a = m.M
	if BG < 0 {
		cN = fA
		cO = t
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nD = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nD {
		goto be
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nE
	if nE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nF = fB + 4
	if nF != 24 {
		fB = nF
		goto d4
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nG {
		goto bf
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nH
	if nH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bf:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = df
	nI = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BH
	BI = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[55])))
	dg = Fn7448(m, BI, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	fF = 14
	if dg == df {
		kL = df
		kM = fF
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	BJ = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[54])))
	fG = Fn7449(m, dg, nJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	if fG == 0 {
		kJ = df
		kK = fF
		goto Y
	}
	nK = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[3])))
	BM = m.Env.PyDict_SetItem(m, BL, nJ, fG)
	a = m.M
	if BM < nK {
		r = nK
		s = fF
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nL = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < nL {
		goto bg
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = nM
	if nM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bg:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nN = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < nN {
		goto bh
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = nO
	if nO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
bh:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nP
	fK = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BN
	P7 = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P7
	BO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[58])))
	dh = Fn7448(m, BO, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	aL = 15
	if dh == nP {
		kL = fI
		kM = aL
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	fL = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[57])))
	nR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[59])))
	nS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[56])))
	fM = Fn7449(m, dh, nS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM
	if fM == 0 {
		kJ = fI
		kK = aL
		goto Y
	}
	nT = 0
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[3])))
	BR = m.Env.PyDict_SetItem(m, BQ, nS, fM)
	a = m.M
	if BR < nT {
		r = nT
		s = aL
		goto c
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nU = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nU {
		goto bi
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nV
	if nV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bi:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	BS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fP = Fn7449(m, BS, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fP
	if fP == fO {
		r = fO
		s = aL
		goto c
	}
	nW = 0
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[3])))
	BV = m.Env.PyDict_SetItem(m, BU, nQ, fP)
	a = m.M
	if BV < nW {
		r = nW
		s = aL
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nX = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nX {
		goto bj
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nY
	if nY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bj:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fR
	BW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fS = Fn7449(m, BW, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	if fS == fR {
		r = fR
		s = aL
		goto c
	}
	nZ = 0
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[3])))
	BZ = m.Env.PyDict_SetItem(m, BY, nR, fS)
	a = m.M
	if BZ < nZ {
		r = nZ
		s = aL
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n0 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < n0 {
		goto bk
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = n1
	if n1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bk:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n2 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < n2 {
		goto bl
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = n3
	if n3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
bl:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n4
	di = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B1
	P8 = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P8
	B2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[63])))
	dj = Fn7448(m, B2, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	ad = 16
	if dj == n4 {
		kL = fU
		kM = ad
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[61])))
	n6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[62])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[64])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[60])))
	fW = Fn7449(m, dj, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	if fW == 0 {
		kJ = fU
		kK = ad
		goto Y
	}
	n9 = 0
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[3])))
	B5 = m.Env.PyDict_SetItem(m, B4, n8, fW)
	a = m.M
	if B5 < n9 {
		r = n9
		s = ad
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oa = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < oa {
		goto bm
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ob
	if ob != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bm:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fZ = Fn7449(m, B6, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fZ
	if fZ == fY {
		r = fY
		s = ad
		goto c
	}
	oc = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[3])))
	B9 = m.Env.PyDict_SetItem(m, B8, n5, fZ)
	a = m.M
	if B9 < oc {
		r = oc
		s = ad
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	od = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bn:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f1
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f2 = Fn7449(m, Ca, n6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	if f2 == f1 {
		r = f1
		s = ad
		goto c
	}
	of = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[3])))
	Cd = m.Env.PyDict_SetItem(m, Cc, n6, f2)
	a = m.M
	if Cd < of {
		r = of
		s = ad
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	og = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < og {
		goto bo
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = oh
	if oh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bo:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f5 = Fn7449(m, Ce, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f5
	if f5 == f4 {
		r = f4
		s = ad
		goto c
	}
	oi = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[3])))
	Ch = m.Env.PyDict_SetItem(m, Cg, n7, f5)
	a = m.M
	if Ch < oi {
		r = oi
		s = ad
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oj = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oj {
		goto bp
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = ok
	if ok != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bp:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ol
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	om = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < om {
		goto bq
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = on
	if on != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bq:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oo
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[37])))
	ao = Fn7450(m, Cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	op = 18
	if ao == oo {
		r = ol
		s = op
		goto c
	}
	Ck = m.G23
	if ao == Ck {
		goto br
	}
	Cl = m.G24
	if ao == Cl {
		goto br
	}
	Cm = m.G5
	if ao != Cm {
		goto d5
	}
br:
	Cn = m.G23
	dl = ao
	os = base.B2i32(ao != Cn)
d6:
	ot = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ot {
		goto bs
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ou
	if ou != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if os != 0 {
		goto d7
	}
	ov = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Cp
	dm = 1
	Cq = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[66])))
	dn = Fn7448(m, Cq, b+80, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	f8 = 19
	if dn == 0 {
		cN = f8
		cO = dm
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	Cr = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[65])))
	f9 = Fn7449(m, dn, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	if f9 == 0 {
		cN = f8
		cO = dm
		goto s
	}
	a4 = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[3])))
	Cu = m.Env.PyDict_SetItem(m, Ct, ow, f9)
	a = m.M
	if Cu < a4 {
		d = a4
		e = a4
		f = a4
		i = f8
		g = a4
		h = a4
		j = dm
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ox = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < ox {
		goto bt
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = oy
	if oy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bt:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oz = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oz {
		goto bu
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oA
	if oA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bu:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB
	oC = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Cv
	do = 1
	Cw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[68])))
	dp = Fn7448(m, Cw, b+80, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	gd = 21
	if dp == oB {
		I = gb
		J = gd
		K = do
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	Cx = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[67])))
	ge = Fn7449(m, dp, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	if ge == 0 {
		A = gb
		B = gd
		C = do
		goto e
	}
	a5 = 0
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[3])))
	CA = m.Env.PyDict_SetItem(m, Cz, oD, ge)
	a = m.M
	if CA < a5 {
		d = a5
		e = a5
		f = a5
		i = gd
		g = a5
		h = a5
		j = do
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oE = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < oE {
		goto bv
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = oF
	if oF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bv:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oG = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oG {
		goto bw
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oH
	if oH != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bw:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oI
	oJ = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CB
	dq = 1
	CC = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[70])))
	dr = Fn7448(m, CC, b+80, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	gi = 22
	if dr == oI {
		I = gg
		J = gi
		K = dq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	CD = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[69])))
	gj = Fn7449(m, dr, oK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj
	if gj == 0 {
		A = gg
		B = gi
		C = dq
		goto e
	}
	a6 = 0
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[3])))
	CG = m.Env.PyDict_SetItem(m, CF, oK, gj)
	a = m.M
	if CG < a6 {
		d = a6
		e = a6
		f = a6
		i = gi
		g = a6
		h = a6
		j = dq
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oL = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oL {
		goto bx
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oM
	if oM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bx:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oN = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < oN {
		goto by
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = oO
	if oO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
by:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oP
	oQ = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CH
	ds = 1
	CI = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[72])))
	dt = Fn7448(m, CI, b+80, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dt
	gn = 23
	if dt == oP {
		I = gl
		J = gn
		K = ds
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	CJ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[71])))
	gp = Fn7449(m, dt, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	if gp == 0 {
		A = gl
		B = gn
		C = ds
		goto e
	}
	a7 = 0
	CK = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[3])))
	CM = m.Env.PyDict_SetItem(m, CL, oR, gp)
	a = m.M
	if CM < a7 {
		d = a7
		e = a7
		f = a7
		i = gn
		g = a7
		h = a7
		j = ds
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oS = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < oS {
		goto bz
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = oT
	if oT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < oU {
		goto bA
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = oV
	if oV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
bB:
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[27])))
	bE = Fn7450(m, DD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gD = 33
	if bE == 0 {
		yw = gD
		goto aT
	}
	DE = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[73])))
	DF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(DF)+72))
	if pc == 0 {
		goto d8
	}
	DG = m.T0[pc].(func(*base.Module, int32, int32) int32)(m, bE, pb)
	a = m.M
	gE = DG
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gE
	if gE != 0 {
		goto ea
	}
	pd = 0
	aC = pd
	aD = pd
	aE = gD
	goto o
E:
	yv = 0
	d = ee
	e = ef
	f = eg
	i = eh
	g = yv
	h = yv
	j = ei
	goto a
F:
	ee = ea
	ef = eb
	eg = 0
	eh = ec
	ei = ed
	goto E
f:
	ea = 0
	eb = E
	ec = F
	ed = G
	goto F
i:
	yu = 0
	ee = yu
	ef = yu
	eg = X
	eh = Y
	ei = Z
	goto E
h:
	yt = 0
	d = L
	e = N
	f = O
	i = P
	g = yt
	h = yt
	j = Q
	goto a
g:
	ys = 0
	L = ys
	N = I
	O = ys
	P = J
	Q = K
	goto h
e:
	ea = 0
	eb = A
	ec = B
	ed = C
	goto F
X:
	aC = 0
	aD = kL
	aE = kM
	goto o
Y:
	aC = 0
	aD = kJ
	aE = kK
	goto o
c:
	yr = 0
	yx = yr
	yy = yr
	yz = r
	yA = s
	goto d1
s:
	kI = 0
	L = kI
	N = kI
	O = kI
	P = cN
	Q = cO
	goto h
d5:
	oq = 0
	or = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if or < oq {
		r = oq
		s = op
		goto c
	}
	Co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dl = Co
	os = base.B2i32(or == 0)
	goto d6
d7:
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7451(m, bC, b+76, b+64, b+60)
	a = m.M
	bD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7451(m, bD, b+56, b+52, b+48)
	a = m.M
	oW = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CN
	CO = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[66])))
	gs = Fn7448(m, CO, b+80, 1)
	a = m.M
	if gs == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gs
	CP = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[65])))
	gt = Fn7449(m, gs, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt
	if gt == 0 {
		goto Z
	}
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[3])))
	CS = m.Env.PyDict_SetItem(m, CR, oX, gt)
	a = m.M
	if CS < 0 {
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oY = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oY {
		goto bC
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = oZ
	if oZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o0 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < o0 {
		goto bD
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = o1
	if o1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bD:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	CT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7430(m, CT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	CU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7430(m, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	CV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7430(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
eb:
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7430(m, Dd)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gA
	De = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7430(m, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gA
	Df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7430(m, Df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gA
	goto bB
bE:
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7455(m, bD, Dg, Dh, Di)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7430(m, Dj)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dw
	Fn7430(m, o8)
	a = m.M
	Fn7430(m, o9)
	a = m.M
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, Dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, Dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	Dm = m.G76
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = Fn7452(m, bC, Dn)
	a = m.M
	if Do == dw {
		pa = gB
		goto ec
	}
	dx = m.G1
	Fn7453(m, dx+11878, gB, dx+996)
	a = m.M
	Fn7454(m, bC, b+44, b+68, b+72)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[3])))
	Dq = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	Dr = m.G5
	Ds = m.Env.PyDict_SetItem(m, Dp, Dq, Dr)
	a = m.M
	if 0 <= Ds {
		goto ed
	}
	pa = 31
ec:
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Du = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Dv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7455(m, bC, Dt, Du, Dv)
	a = m.M
	cN = pa
	cO = 1
	goto s
Z:
	CW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, CW)
	a = m.M
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o2
	CX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, CX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o2
	CY = m.G76
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	C0 = Fn7452(m, bD, CZ)
	a = m.M
	if C0 != 0 {
		goto ee
	}
	gx = 0
	gy = 27
bF:
	o8 = gx
	gB = gy
	o9 = 0
	goto bE
ef:
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[3])))
	C6 = m.Env.PyDict_SetItem(m, C5, o3, a8)
	a = m.M
	if C6 < 0 {
		o8 = aM
		gB = gw
		o9 = a8
		goto bE
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < o4 {
		goto bG
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = o5
	if o5 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bG:
	o6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < o6 {
		goto bH
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = o7
	if o7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, C7)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gz
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, C8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7430(m, C9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gz
	Da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7455(m, bD, Da, Db, Dc)
	a = m.M
	goto eb
ee:
	dv = m.G1
	Fn7453(m, dv+11878, 27, dv+996)
	a = m.M
	Fn7454(m, bD, b+72, b+68, b+44)
	a = m.M
	C1 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C1
	gw = 29
	C2 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[74])))
	aM = Fn7448(m, C2, b+80, 1)
	a = m.M
	if aM == 0 {
		gx = 0
		gy = gw
		goto bF
	}
	C3 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[65])))
	a8 = Fn7449(m, aM, o3)
	a = m.M
	if a8 != 0 {
		goto ef
	}
	gx = aM
	gy = gw
	goto bF
ed:
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7430(m, Dw)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, Dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gC
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gC
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	DA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	DB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7455(m, bC, Dz, DA, DB)
	a = m.M
	goto bB
d8:
	DH = m.Env.PyObject_GetAttr(m, bE, pb)
	a = m.M
	gE = DH
	goto d9
ea:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pe = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pe {
		goto bI
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pf
	if pf != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bI:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DK = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[75])))
	DL = m.Env.PyObject_RichCompare(m, DJ, DK, int32(5))
	a = m.M
	pg = Fn7456(m, DL)
	a = m.M
	if pg < gG {
		r = gG
		s = gD
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ph = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < ph {
		goto bJ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = pi
	if pi != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bJ:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if pg == a9 {
		goto eg
	}
	pj = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DM
	dy = 1
	DN = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[42])))
	dz = Fn7448(m, DN, b+80, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dz
	gI = 34
	if dz == 0 {
		I = a9
		J = gI
		K = dy
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	DO = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[76])))
	gJ = Fn7449(m, dz, pk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gJ
	if gJ == 0 {
		A = a9
		B = gI
		C = dy
		goto e
	}
	ba = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[3])))
	DR = m.Env.PyDict_SetItem(m, DQ, pk, gJ)
	a = m.M
	if DR < ba {
		d = ba
		e = ba
		f = ba
		i = gI
		g = ba
		h = ba
		j = dy
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < pl {
		goto bK
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = pm
	if pm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pn = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < pn {
		goto G
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = po
	if po == 0 {
		pv = gL
		goto bL
	}
G:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	gQ = m.Env.PySet_New(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	bc = 39
	if gQ == dC {
		r = dC
		s = bc
		goto c
	}
	pw = 0
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[77])))
	D0 = m.Env.PySet_Add(m, gQ, DZ)
	a = m.M
	if D0 < pw {
		r = pw
		s = bc
		goto c
	}
	D1 = m.G1
	px = 0
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D3 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[78])))
	D4 = m.Env.PySet_Add(m, D2, D3)
	a = m.M
	if D4 < px {
		r = px
		s = bc
		goto c
	}
	D5 = m.G1
	py = 0
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D7 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[79])))
	D8 = m.Env.PySet_Add(m, D6, D7)
	a = m.M
	if D8 < py {
		r = py
		s = bc
		goto c
	}
	D9 = m.G1
	pz = 0
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Eb = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[80])))
	Ec = m.Env.PySet_Add(m, Ea, Eb)
	a = m.M
	if Ec < pz {
		r = pz
		s = bc
		goto c
	}
	Ed = m.G1
	pA = 0
	Ee = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[81])))
	Eg = m.Env.PySet_Add(m, Ee, Ef)
	a = m.M
	if Eg < pA {
		r = pA
		s = bc
		goto c
	}
	pB = 0
	pC = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[3])))
	Ei = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[82])))
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ek = m.Env.PyDict_SetItem(m, Eh, Ei, Ej)
	a = m.M
	if pB <= Ek {
		goto eh
	}
	aC = 0
	aD = pB
	aE = 38
	goto o
bL:
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
	goto G
eg:
	pp = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DS
	dA = 1
	DT = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[83])))
	dB = Fn7448(m, DT, b+80, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	gM = 36
	if dB == 0 {
		I = a9
		J = gM
		K = dA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	DU = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[76])))
	gN = Fn7449(m, dB, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	if gN == 0 {
		A = a9
		B = gM
		C = dA
		goto e
	}
	bb = 0
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[3])))
	DX = m.Env.PyDict_SetItem(m, DW, pq, gN)
	a = m.M
	if DX < bb {
		d = bb
		e = bb
		f = bb
		i = gM
		g = bb
		h = bb
		j = dA
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pr = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < pr {
		goto bM
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = ps
	if ps != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pt = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = pu
	if pu != 0 {
		goto G
	}
	pv = gP
	goto bL
eh:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pD = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < pD {
		goto bN
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = pE
	if pE != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
bN:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	gT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gT
	bF = 47
	if gT == gS {
		r = gS
		s = bF
		goto c
	}
	pF = 0
	pG = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[84])))
	Em = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[85])))
	En = m.Env.PyDict_SetItem(m, gT, El, Em)
	a = m.M
	if En < pF {
		r = pF
		s = bF
		goto c
	}
	pH = m.G1
	pI = 0
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ep = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[86])))
	Eq = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[87])))
	Er = m.Env.PyDict_SetItem(m, Eo, Ep, Eq)
	a = m.M
	if Er < pI {
		r = pI
		s = bF
		goto c
	}
	gU = 0
	bG = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	Et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
	Eu = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3])))
	Ev = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[90])))
	gV = Fn7457(m, bG+782448, gU, Es, Et, Eu, Ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	if gV == gU {
		r = gU
		s = bF
		goto c
	}
	Ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gV)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Ex)+76)) = gW
	pJ = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = pJ + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pK = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pK {
		goto aa
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pL
	if pL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
aa:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	pM = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[3])))
	Ez = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[88])))
	EA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	EB = m.Env.PyDict_SetItem(m, Ey, Ez, EA)
	a = m.M
	if EB < aN {
		d = aN
		e = aN
		f = aN
		i = bF
		g = aN
		h = aN
		j = 1
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pN = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pN {
		goto bO
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pO
	if pO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bO:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dD
	EC = m.G17
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ED
	k = 1
	bd = m.Env.PyTuple_FromArray(m, b+80, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	bH = 74
	if bd == dD {
		I = dD
		J = bH
		K = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	pP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pP {
		pQ = bd
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = pP + 1
	EE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pQ = EE
ei:
	pR = Fn7458(m, pQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pR
	if pR == 0 {
		A = dD
		B = bH
		C = k
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pS = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pS {
		goto bP
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pT
	if pT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
bP:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	EF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g1 = Fn7459(m, EF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	if g1 == g0 {
		X = g0
		Y = bH
		Z = k
		goto i
	}
	pU = m.G1
	g2 = 0
	EG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[91])))
	EH = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[89])))
	aO = Fn7460(m, g1, EG, pV, pV, EH, g2)
	a = m.M
	if aO == g2 {
		X = g2
		Y = bH
		Z = k
		goto i
	}
	EI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if EI == g3 {
		dE = g3
		goto ej
	}
	pW = 0
	EJ = m.G1
	EK = m.Env.PyDict_SetItemString(m, aO, EJ+83084, g3)
	a = m.M
	if EK < pW {
		kH = pW
		goto ab
	}
	EL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dE = EL
ej:
	pX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pX {
		goto bQ
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pY
	if pY != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bQ:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g4
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EO = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[91])))
	EP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g5 = Fn7461(m, EN, EO, EP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	if g5 == g4 {
		kH = g4
		goto ab
	}
	EQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	pZ = 0
	p0 = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[3])))
	ES = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[91])))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+72))
	EU = m.Env.PyDict_SetItem(m, ER, ES, ET)
	a = m.M
	if EU < pZ {
		kH = pZ
		goto ab
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p1 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < p1 {
		goto bR
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = p2
	if p2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p3 {
		goto bS
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = p4
	if p4 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bS:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < p5 {
		goto bT
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = p6
	if p6 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bT:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p7 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < p7 {
		goto bU
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = p8
	if p8 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
bU:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p9
	ae = 78
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[76])))
	S = Fn7450(m, EW)
	a = m.M
	if S != 0 {
		goto ek
	}
	kE = 0
	kF = ae
	kG = bI
bV:
	ym = kE
	yn = 0
	yo = kF
	yp = kG
el:
	yq = 0
	d = ym
	e = yn
	f = yq
	i = yo
	g = yp
	h = yq
	j = k
	goto a
ab:
	L = aO
	N = kH
	O = 0
	P = bH
	Q = k
	goto h
ek:
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[31])))
	qa = Fn7450(m, EY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qa
	if qa == 0 {
		goto bW
	}
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[38])))
	be = Fn7450(m, E0)
	a = m.M
	if be == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	E1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E1
	bf = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if bf == 0 {
		yk = be
		yl = bI
		goto bX
	}
	qb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qb {
		goto bY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qc
	if qc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bY:
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = Fn7462(m, E2, bf)
	a = m.M
	if aP != 0 {
		goto em
	}
	yf = S
	yg = bf
	yh = ae
	yi = bI
en:
	yj = 0
	d = yf
	e = yj
	f = yg
	i = yh
	g = yi
	h = yj
	j = k
	goto a
bW:
	kE = S
	kF = ae
	kG = bI
	goto bV
bX:
	ym = S
	yn = yk
	yo = ae
	yp = yl
	goto el
em:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qd = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < qd {
		goto bZ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = qe
	if qe != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
bZ:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ha
	qf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qf {
		goto b0
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qg
	if qg != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b0:
	E3 = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[52])))
	bg = Fn7450(m, E4)
	a = m.M
	if bg == 0 {
		yk = aP
		yl = ha
		goto bX
	}
	qh = Fn7463(m, aP, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qh
	if qh == 0 {
		d = S
		e = aP
		f = bg
		i = ae
		g = ha
		h = 0
		j = k
		goto a
	}
	qi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qi {
		goto b1
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qj
	if qj != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b1:
	qk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qk {
		goto b2
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ql
	if ql != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b2:
	hb = 0
	E5 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[52])))
	bh = Fn7450(m, E6)
	a = m.M
	if bh == 0 {
		L = S
		N = hb
		O = 0
		P = ae
		Q = k
		goto h
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E8
	qm = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E9
	aQ = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[93])))
	if aQ == 0 {
		L = S
		N = hb
		O = bh
		P = ae
		Q = k
		goto h
	}
	qn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qn {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qn + 1
eo:
	Fa = m.Env.PyObject_Vectorcall(m, S, b+80|4, int32(-2147483647), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Fa
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, Fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qo = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < qo {
		goto b3
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = qp
	if qp != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qq {
		goto b4
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qr
	if qr != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b4:
	qs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qs {
		goto b5
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qt
	if qt != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b5:
	qu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qu {
		goto b6
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qv
	if qv != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b6:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if qw == 0 {
		qx = 0
		L = qx
		N = hb
		O = qx
		P = ae
		Q = k
		goto h
	}
	qy = 0
	qz = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[3])))
	Fd = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[92])))
	Fe = m.Env.PyDict_SetItem(m, Fc, Fd, qw)
	a = m.M
	if Fe < qy {
		X = qy
		Y = ae
		Z = k
		goto i
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < qA {
		goto b7
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = qB
	if qB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b7:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[31])))
	qC = Fn7450(m, Fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qC
	T = 81
	if qC == bJ {
		goto b8
	}
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[38])))
	bi = Fn7450(m, Fi)
	a = m.M
	if bi == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	Fj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Fj
	bj = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	if bj != 0 {
		goto ep
	}
	L = bi
	N = 0
	O = bJ
	P = T
	Q = k
	goto h
b8:
	ye = 0
	L = ye
	N = ye
	O = bJ
	P = T
	Q = k
	goto h
ep:
	qD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qD {
		goto b9
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qE
	if qE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b9:
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = Fn7462(m, Fk, bj)
	a = m.M
	if ap == 0 {
		cK = bj
		cL = bJ
		cM = T
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qF = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < qF {
		goto ca
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = qG
	if qG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
ca:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hf
	qH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qH {
		goto cb
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qI
	if qI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cb:
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[39])))
	bk = Fn7450(m, Fm)
	a = m.M
	if bk != 0 {
		goto eq
	}
	L = ap
	N = 0
	O = hf
	P = T
	Q = k
	goto h
t:
	ee = 0
	ef = cK
	eg = cL
	eh = cM
	ei = k
	goto E
eq:
	Fn = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[92])))
	hg = Fn7450(m, Fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hg
	if hg == 0 {
		goto cc
	}
	bl = Fn7462(m, bk, hg)
	a = m.M
	if bl == 0 {
		goto cc
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qJ {
		goto cd
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qK
	if qK != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cd:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qL = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < qL {
		goto ce
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = qM
	if qM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ce:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	qO = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qO
	if qO != 0 {
		goto er
	}
	L = ap
	N = qN
	O = bl
	P = T
	Q = k
	goto h
cc:
	L = ap
	N = bk
	O = hf
	P = T
	Q = k
	goto h
er:
	qP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qP {
		goto cf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qQ
	if qQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cf:
	qR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qR {
		goto cg
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = qS
	if qS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cg:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qT {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = qT + 1
es:
	l = Fn7458(m, aR)
	a = m.M
	if l == 0 {
		qU = 0
		L = qU
		N = qU
		O = aR
		P = T
		Q = k
		goto h
	}
	qV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qV {
		goto ch
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qW
	if qW != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ch:
	qX = 0
	p = Fn7459(m, l)
	a = m.M
	if p == 0 {
		kE = l
		kF = T
		kG = qX
		goto bV
	}
	hi = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[94])))
	Fp = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[89])))
	Fq = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[95])))
	c = Fn7460(m, p, l, qY, qY, Fp, Fq)
	a = m.M
	if c == 0 {
		yf = l
		yg = p
		yh = T
		yi = qX
		goto en
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == hj {
		dF = hj
		goto ci
	}
	qZ = 0
	Fr = m.G1
	Fs = m.Env.PyDict_SetItemString(m, c, Fr+83084, hj)
	a = m.M
	if qZ <= Fs {
		goto et
	}
	d = l
	e = c
	f = p
	i = T
	g = qZ
	h = 0
	j = k
	goto a
ci:
	q0 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < q0 {
		goto cj
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = q1
	if q1 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cj:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hk
	hl = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hl
	if hl == hk {
		br = hk
		goto q
	}
	q2 = 0
	q3 = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[96])))
	Fv = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[62])))
	Fw = m.Env.PyDict_SetItem(m, hl, Fu, Fv)
	a = m.M
	if Fw < q2 {
		br = q2
		goto q
	}
	q4 = m.G1
	q5 = 0
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fy = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[97])))
	Fz = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[98])))
	FA = m.Env.PyDict_SetItem(m, Fx, Fy, Fz)
	a = m.M
	if FA < q5 {
		br = q5
		goto q
	}
	q6 = m.G1
	q7 = 0
	FB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	FC = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[86])))
	FD = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[99])))
	FE = m.Env.PyDict_SetItem(m, FB, FC, FD)
	a = m.M
	if FE < q7 {
		br = q7
		goto q
	}
	hm = 0
	bK = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[100])))
	FG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[89])))
	FH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	FI = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	hn = Fn7457(m, bK+782464, hm, FF, FG, FH, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hn
	if hn == hm {
		br = hm
		goto q
	}
	FJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	FK = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ho = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(q8)+64)) = ho
	q9 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < q9 {
		ra = q8
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = q9 + 1
	FL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ra = FL
eu:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ra)+76)) = hp
	rb = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < rb {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = rb + 1
	hq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rc = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rc {
		goto ac
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rd
	if rd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	FM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FN = m.G9
	FO = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[103])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if FM != FN {
		goto ev
	}
	FP = m.Env.PyDict_SetItem(m, c, re, rf)
	a = m.M
	rg = FP
ew:
	rh = 0
	if rg < rh {
		br = rh
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ri = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ri {
		goto ck
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = rj
	if rj != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
ck:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ht
	if ht == hs {
		cJ = hs
		goto u
	}
	rk = 0
	rl = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[104])))
	FS = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[85])))
	FT = m.Env.PyDict_SetItem(m, ht, FR, FS)
	a = m.M
	if FT < rk {
		cJ = rk
		goto u
	}
	rm = m.G1
	rn = 0
	FU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	FV = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[86])))
	FW = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[38])))
	FX = m.Env.PyDict_SetItem(m, FU, FV, FW)
	a = m.M
	if FX < rn {
		cJ = rn
		goto u
	}
	hu = 0
	bL = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
	FZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	F0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	F1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[106])))
	hv = Fn7457(m, bL+782480, hu, FY, FZ, F0, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hv
	if hv == hu {
		cJ = hu
		goto u
	}
	F2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(F3)+76)) = hw
	ro = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < ro {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = ro + 1
	hx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rp = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < rp {
		goto ad
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = rq
	if rq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	F4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F5 = m.G9
	F6 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[107])))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F4 != F5 {
		goto ex
	}
	F7 = m.Env.PyDict_SetItem(m, c, rr, rs)
	a = m.M
	rt = F7
ey:
	ru = 0
	if rt < ru {
		cJ = ru
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rv = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < rv {
		goto cl
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = rw
	if rw != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
cl:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hz
	hA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hA
	if hA == hz {
		d9 = hz
		goto H
	}
	rx = 0
	ry = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[86])))
	Ga = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[108])))
	Gb = m.Env.PyDict_SetItem(m, hA, F9, Ga)
	a = m.M
	if Gb < rx {
		d9 = rx
		goto H
	}
	hB = 0
	bM = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	Gd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	Ge = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	Gf = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[110])))
	hC = Fn7457(m, bM+782496, hB, Gc, Gd, Ge, Gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hC
	if hC == hB {
		d9 = hB
		goto H
	}
	Gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(Gh)+76)) = hD
	rz = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < rz {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = rz + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rA = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < rA {
		goto ae
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = rB
	if rB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gj = m.G9
	Gk = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[111])))
	rD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Gi != Gj {
		goto ez
	}
	Gl = m.Env.PyDict_SetItem(m, c, rC, rD)
	a = m.M
	rE = Gl
eA:
	rF = 0
	if rE < rF {
		d9 = rF
		goto H
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rG = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < rG {
		goto cm
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = rH
	if rH != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cm:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hG
	hH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hH
	if hH == hG {
		d8 = hG
		goto I
	}
	rI = 0
	rJ = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[86])))
	Go = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[112])))
	Gp = m.Env.PyDict_SetItem(m, hH, Gn, Go)
	a = m.M
	if Gp < rI {
		d8 = rI
		goto I
	}
	hI = 0
	bN = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[113])))
	Gr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[89])))
	Gs = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	Gt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	hJ = Fn7457(m, bN+782512, hI, Gq, Gr, Gs, Gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hJ
	if hJ == hI {
		d8 = hI
		goto I
	}
	Gu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hJ)
	a = m.M
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Gv)+76)) = hK
	rK = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < rK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = rK + 1
	hL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rL = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < rL {
		goto af
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = rM
	if rM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gx = m.G9
	Gy = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[115])))
	rO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Gw != Gx {
		goto eB
	}
	Gz = m.Env.PyDict_SetItem(m, c, rN, rO)
	a = m.M
	rP = Gz
eC:
	rQ = 0
	if rP < rQ {
		d8 = rQ
		goto I
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rR = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < rR {
		goto cn
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = rS
	if rS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
cn:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rT
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[116])))
	hN = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[117])))
	GB = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	rW = *(*int32)(unsafe.Add(a, uint32(GB)+72))
	if rW == rT {
		goto eD
	}
	GC = m.T0[rW].(func(*base.Module, int32, int32) int32)(m, hN, rV)
	a = m.M
	bO = GC
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if bO != 0 {
		goto eF
	}
	r0 = 0
eG:
	d = l
	e = c
	f = p
	i = 103
	g = r0
	h = 0
	j = k
	goto a
et:
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dF = Ft
	goto ci
q:
	d = l
	e = c
	f = p
	i = 87
	g = br
	h = 0
	j = k
	goto a
ev:
	FQ = m.Env.PyObject_SetItem(m, c, re, rf)
	a = m.M
	rg = FQ
	goto ew
u:
	d = l
	e = c
	f = p
	i = 91
	g = cJ
	h = 0
	j = k
	goto a
ex:
	F8 = m.Env.PyObject_SetItem(m, c, rr, rs)
	a = m.M
	rt = F8
	goto ey
H:
	d = l
	e = c
	f = p
	i = 94
	g = d9
	h = 0
	j = k
	goto a
ez:
	Gm = m.Env.PyObject_SetItem(m, c, rC, rD)
	a = m.M
	rE = Gm
	goto eA
I:
	d = l
	e = c
	f = p
	i = 97
	g = d8
	h = 0
	j = k
	goto a
eB:
	GA = m.Env.PyObject_SetItem(m, c, rN, rO)
	a = m.M
	rP = GA
	goto eC
eD:
	GD = m.Env.PyObject_GetAttr(m, hN, rV)
	a = m.M
	bO = GD
	goto eE
eH:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < r1 {
		goto co
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = r2
	if r2 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
co:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r3
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[118])))
	hP = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[117])))
	GJ = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(GJ)+72))
	if r6 == r3 {
		goto eI
	}
	GK = m.T0[r6].(func(*base.Module, int32, int32) int32)(m, hP, r5)
	a = m.M
	bP = GK
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	if bP != 0 {
		goto eK
	}
	sa = 0
eL:
	d = l
	e = c
	f = p
	i = 104
	g = sa
	h = 0
	j = k
	goto a
eF:
	GE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GF = m.G9
	GG = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[116])))
	if GE != GF {
		goto eM
	}
	GH = m.Env.PyDict_SetItem(m, c, rX, bO)
	a = m.M
	rY = GH
eN:
	rZ = 0
	if rZ <= rY {
		goto eH
	}
	r0 = rZ
	goto eG
eM:
	GI = m.Env.PyObject_SetItem(m, c, rX, bO)
	a = m.M
	rY = GI
	goto eN
eI:
	GL = m.Env.PyObject_GetAttr(m, hP, r5)
	a = m.M
	bP = GL
	goto eJ
eO:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sb = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < sb {
		goto cp
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = sc
	if sc != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
cp:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	hR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hR
	if hR == dG {
		cI = dG
		goto v
	}
	sd = 0
	se = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[86])))
	GS = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[38])))
	GT = m.Env.PyDict_SetItem(m, hR, GR, GS)
	a = m.M
	if GT < sd {
		cI = sd
		goto v
	}
	hS = 0
	bQ = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	GV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	GW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	GX = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	aS = Fn7457(m, bQ+782528, hS, GU, GV, GW, GX)
	a = m.M
	if aS == hS {
		cI = hS
		goto v
	}
	GY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = hT
	sf = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < sf {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = sf + 1
	hU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sg = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < sg {
		goto ag
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = sh
	if sh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
ag:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = GZ
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	Hb = Fn7464(m, Ha, b+84, -2147483647, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, Hc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	si = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < si {
		goto cq
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sj
	if sj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cq:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if hV == 0 {
		cI = dH
		goto v
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	He = m.G9
	Hf = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[122])))
	if Hd != He {
		goto eP
	}
	Hg = m.Env.PyDict_SetItem(m, c, sk, hV)
	a = m.M
	sl = Hg
eQ:
	sm = 0
	if sl < sm {
		cI = sm
		goto v
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sn = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < sn {
		goto cr
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = so
	if so != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
cr:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hX
	hY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hY
	if hY == hX {
		cH = hX
		goto w
	}
	sp = 0
	sq = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[86])))
	Hj = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[47])))
	Hk = m.Env.PyDict_SetItem(m, hY, Hi, Hj)
	a = m.M
	if Hk < sp {
		cH = sp
		goto w
	}
	hZ = 0
	bR = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	Hm = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
	Hn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3])))
	Ho = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	h0 = Fn7457(m, bR+782544, hZ, Hl, Hm, Hn, Ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	if h0 == hZ {
		cH = hZ
		goto w
	}
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h0)
	a = m.M
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Hq)+76)) = h1
	sr = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < sr {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = sr + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ss = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < ss {
		goto ah
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = st
	if st != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
ah:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hr
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[121])))
	su = Fn7464(m, Ht, b+84, -2147483647, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = su
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sv = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < sv {
		dJ = su
		goto eR
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sw
	if sw != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
eS:
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dJ = Hu
eR:
	sx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sx
	if dJ == sx {
		cH = dI
		goto w
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hw = m.G9
	Hx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[125])))
	if Hv != Hw {
		goto eT
	}
	Hy = m.Env.PyDict_SetItem(m, c, sy, dJ)
	a = m.M
	sz = Hy
eU:
	sA = 0
	if sz < sA {
		cH = sA
		goto w
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sB = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < sB {
		goto cs
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = sC
	if sC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
cs:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == dK {
		kD = dK
		goto ai
	}
	sD = 0
	sE = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[86])))
	HB = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[47])))
	HC = m.Env.PyDict_SetItem(m, aq, HA, HB)
	a = m.M
	if HC < sD {
		yd = sD
		goto ct
	}
	h5 = 0
	bS = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[126])))
	HE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	HF = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3])))
	HG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[127])))
	h6 = Fn7457(m, bS+782560, h5, HD, HE, HF, HG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h6
	if h6 == h5 {
		yd = h5
		goto ct
	}
	HH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(HI)+76)) = aq
	bT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bT + 1
	if bT == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bT
	if bT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = HJ
	HK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HK
	h7 = 0
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[121])))
	HN = Fn7464(m, HM, b+84, -2147483647, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = HN
	HO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, HO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sF = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < sF {
		goto cu
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = sG
	if sG != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cu:
	sH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sH
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h9 == sH {
		kD = h7
		goto ai
	}
	HP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HQ = m.G9
	HR = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[128])))
	if HP != HQ {
		goto eV
	}
	HS = m.Env.PyDict_SetItem(m, c, sI, h9)
	a = m.M
	sJ = HS
eW:
	sK = 0
	if sJ < sK {
		kD = sK
		goto ai
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sL = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < sL {
		goto cv
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = sM
	if sM != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cv:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	ib = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	if ib == dL {
		cG = dL
		goto x
	}
	sN = 0
	sO = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[86])))
	HV = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[50])))
	HW = m.Env.PyDict_SetItem(m, ib, HU, HV)
	a = m.M
	if HW < sN {
		cG = sN
		goto x
	}
	ic = 0
	bU = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	HY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	HZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	H0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[130])))
	aT = Fn7457(m, bU+782576, ic, HX, HY, HZ, H0)
	a = m.M
	if aT == ic {
		cG = ic
		goto x
	}
	H1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = id
	sP = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < sP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = sP + 1
	ie = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sQ = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < sQ {
		goto ak
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = sR
	if sR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
ak:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H2
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	H5 = Fn7464(m, H4, b+84, -2147483647, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H5
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, H6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dM
	sS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < sS {
		goto cw
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = sT
	if sT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cw:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ig == 0 {
		cG = dM
		goto x
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H8 = m.G9
	H9 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[131])))
	if H7 != H8 {
		goto eX
	}
	Ia = m.Env.PyDict_SetItem(m, c, sU, ig)
	a = m.M
	sV = Ia
eY:
	sW = 0
	if sV < sW {
		cG = sW
		goto x
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sX = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < sX {
		goto cx
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = sY
	if sY != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
cx:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sZ
	ii = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ii
	if ii != 0 {
		goto eZ
	}
	d = l
	e = c
	f = p
	i = 139
	g = sZ
	h = 0
	j = k
	goto a
eK:
	GM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GN = m.G9
	GO = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[118])))
	if GM != GN {
		goto e0
	}
	GP = m.Env.PyDict_SetItem(m, c, r7, bP)
	a = m.M
	r8 = GP
e1:
	r9 = 0
	if r9 <= r8 {
		goto eO
	}
	sa = r9
	goto eL
e0:
	GQ = m.Env.PyObject_SetItem(m, c, r7, bP)
	a = m.M
	r8 = GQ
	goto e1
v:
	d = l
	e = c
	f = p
	i = 106
	g = cI
	h = 0
	j = k
	goto a
eP:
	Hh = m.Env.PyObject_SetItem(m, c, sk, hV)
	a = m.M
	sl = Hh
	goto eQ
w:
	d = l
	e = c
	f = p
	i = 110
	g = cH
	h = 0
	j = k
	goto a
eT:
	Hz = m.Env.PyObject_SetItem(m, c, sy, dJ)
	a = m.M
	sz = Hz
	goto eU
ai:
	d = l
	e = c
	f = p
	i = 116
	g = kD
	h = 0
	j = k
	goto a
ct:
	d = l
	e = c
	f = p
	i = 116
	g = aq
	h = yd
	j = k
	goto a
eV:
	HT = m.Env.PyObject_SetItem(m, c, sI, h9)
	a = m.M
	sJ = HT
	goto eW
x:
	d = l
	e = c
	f = p
	i = 133
	g = cG
	h = 0
	j = k
	goto a
eX:
	Ib = m.Env.PyObject_SetItem(m, c, sU, ig)
	a = m.M
	sV = Ib
	goto eY
eZ:
	s0 = 0
	s1 = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[86])))
	Id = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[51])))
	Ie = m.Env.PyDict_SetItem(m, ii, Ic, Id)
	a = m.M
	if Ie < s0 {
		d7 = s0
		goto J
	}
	ij = 0
	bV = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[132])))
	Ig = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[89])))
	Ih = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[3])))
	Ii = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[133])))
	ik = Fn7457(m, bV+782592, ij, If, Ig, Ih, Ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ik
	if ik == ij {
		d7 = ij
		goto J
	}
	Ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+68))
	il = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Ik)+76)) = il
	s2 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < s2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = s2 + 1
	im = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s3 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < s3 {
		goto al
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = s4
	if s4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
al:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN
	Il = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Il
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[121])))
	s5 = Fn7464(m, In, b+84, -2147483647, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s5
	in = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s6 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < s6 {
		dO = s5
		goto e2
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = s7
	if s7 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
e3:
	Io = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dO = Io
e2:
	s8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s8
	if dO == s8 {
		d7 = dN
		goto J
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Iq = m.G9
	Ir = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[134])))
	if Ip != Iq {
		goto e4
	}
	Is = m.Env.PyDict_SetItem(m, c, s9, dO)
	a = m.M
	ta = Is
e5:
	tb = 0
	if ta < tb {
		d7 = tb
		goto J
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tc = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < tc {
		goto cy
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = td
	if td != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cy:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == dP {
		kC = dP
		goto am
	}
	te = 0
	tf = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[86])))
	Iv = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[135])))
	Iw = m.Env.PyDict_SetItem(m, ar, Iu, Iv)
	a = m.M
	if Iw < te {
		yc = te
		goto cz
	}
	ip = 0
	bW = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[136])))
	Iy = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	Iz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[3])))
	IA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[137])))
	iq = Fn7457(m, bW+782608, ip, Ix, Iy, Iz, IA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iq
	if iq == ip {
		yc = ip
		goto cz
	}
	IB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	IC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(IC)+76)) = ar
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX + 1
	if bX == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX
	if bX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	ID = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ID
	IE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = IE
	ir = 0
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[121])))
	IH = Fn7464(m, IG, b+84, -2147483647, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = IH
	II = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, II)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tg = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tg {
		goto cA
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = th
	if th != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cA:
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ti
	it = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if it == ti {
		kC = ir
		goto am
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	IK = m.G9
	IL = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[138])))
	if IJ != IK {
		goto e6
	}
	IM = m.Env.PyDict_SetItem(m, c, tj, it)
	a = m.M
	tk = IM
e7:
	tl = 0
	if tk < tl {
		kC = tl
		goto am
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tm = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tm {
		goto cB
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = tn
	if tn != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cB:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dQ
	iv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iv
	if iv == dQ {
		cF = dQ
		goto y
	}
	to = 0
	tp = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[86])))
	IP = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[87])))
	IQ = m.Env.PyDict_SetItem(m, iv, IO, IP)
	a = m.M
	if IQ < to {
		cF = to
		goto y
	}
	iw = 0
	bY = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[139])))
	IS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[89])))
	IT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	IU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[140])))
	aU = Fn7457(m, bY+782624, iw, IR, IS, IT, IU)
	a = m.M
	if aU == iw {
		cF = iw
		goto y
	}
	IV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = ix
	tq = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < tq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = tq + 1
	iy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tr = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < tr {
		goto ao
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = ts
	if ts != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
ao:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	IW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = IW
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	IZ = Fn7464(m, IY, b+84, -2147483647, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = IZ
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	tt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < tt {
		goto cC
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = tu
	if tu != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cC:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iz == 0 {
		cF = dR
		goto y
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I2 = m.G9
	I3 = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[34])))
	if I1 != I2 {
		goto e8
	}
	I4 = m.Env.PyDict_SetItem(m, c, tv, iz)
	a = m.M
	tw = I4
e9:
	tx = 0
	if tw < tx {
		cF = tx
		goto y
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ty = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ty {
		goto cD
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = tz
	if tz != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
cD:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	iC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iC
	if iC == iB {
		cE = iB
		goto z
	}
	tA = 0
	tB = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[86])))
	I7 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[141])))
	I8 = m.Env.PyDict_SetItem(m, iC, I6, I7)
	a = m.M
	if I8 < tA {
		cE = tA
		goto z
	}
	iD = 0
	bZ = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[142])))
	Ja = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[89])))
	Jb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	Jc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[143])))
	iE = Fn7457(m, bZ+782640, iD, I9, Ja, Jb, Jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	if iE == iD {
		cE = iD
		goto z
	}
	Jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Je)+76)) = iF
	tC = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < tC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = tC + 1
	iG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tD = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < tD {
		goto ap
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = tE
	if tE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
ap:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Jf
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[121])))
	tF = Fn7464(m, Jh, b+84, -2147483647, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tF
	iH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tG = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < tG {
		dT = tF
		goto fa
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = tH
	if tH != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
fb:
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dT = Ji
fa:
	tI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tI
	if dT == tI {
		cE = dS
		goto z
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Jk = m.G9
	Jl = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[144])))
	if Jj != Jk {
		goto fc
	}
	Jm = m.Env.PyDict_SetItem(m, c, tJ, dT)
	a = m.M
	tK = Jm
fd:
	tL = 0
	if tK < tL {
		cE = tL
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tM = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < tM {
		goto cE
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = tN
	if tN != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
cE:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dU
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == dU {
		kB = dU
		goto aq
	}
	tO = 0
	tP = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[86])))
	Jp = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[135])))
	Jq = m.Env.PyDict_SetItem(m, as, Jo, Jp)
	a = m.M
	if Jq < tO {
		yb = tO
		goto cF
	}
	iJ = 0
	b0 = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	Js = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[89])))
	Jt = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3])))
	Ju = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[146])))
	iK = Fn7457(m, b0+782656, iJ, Jr, Js, Jt, Ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iK
	if iK == iJ {
		yb = iJ
		goto cF
	}
	Jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iK)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Jw)+76)) = as
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b1 + 1
	if b1 == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b1
	if b1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Jx
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Jy
	iL = 0
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[121])))
	JB = Fn7464(m, JA, b+84, -2147483647, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JB
	JC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, JC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tQ = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < tQ {
		goto cG
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = tR
	if tR != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
cG:
	tS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tS
	iN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iN == tS {
		kB = iL
		goto aq
	}
	JD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	JE = m.G9
	JF = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[147])))
	if JD != JE {
		goto fe
	}
	JG = m.Env.PyDict_SetItem(m, c, tT, iN)
	a = m.M
	tU = JG
ff:
	tV = 0
	if tU < tV {
		kB = tV
		goto aq
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tW = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < tW {
		goto cH
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = tX
	if tX != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
cH:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iP
	iQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	if iQ != 0 {
		goto fg
	}
	d = l
	e = c
	f = p
	i = 179
	g = iP
	h = 0
	j = k
	goto a
J:
	d = l
	e = c
	f = p
	i = 139
	g = d7
	h = 0
	j = k
	goto a
e4:
	It = m.Env.PyObject_SetItem(m, c, s9, dO)
	a = m.M
	ta = It
	goto e5
am:
	d = l
	e = c
	f = p
	i = 145
	g = kC
	h = 0
	j = k
	goto a
cz:
	d = l
	e = c
	f = p
	i = 145
	g = ar
	h = yc
	j = k
	goto a
e6:
	IN = m.Env.PyObject_SetItem(m, c, tj, it)
	a = m.M
	tk = IN
	goto e7
y:
	d = l
	e = c
	f = p
	i = 150
	g = cF
	h = 0
	j = k
	goto a
e8:
	I5 = m.Env.PyObject_SetItem(m, c, tv, iz)
	a = m.M
	tw = I5
	goto e9
z:
	d = l
	e = c
	f = p
	i = 162
	g = cE
	h = 0
	j = k
	goto a
fc:
	Jn = m.Env.PyObject_SetItem(m, c, tJ, dT)
	a = m.M
	tK = Jn
	goto fd
aq:
	d = l
	e = c
	f = p
	i = 170
	g = kB
	h = 0
	j = k
	goto a
cF:
	d = l
	e = c
	f = p
	i = 170
	g = as
	h = yb
	j = k
	goto a
fe:
	JH = m.Env.PyObject_SetItem(m, c, tT, iN)
	a = m.M
	tU = JH
	goto ff
fg:
	tY = 0
	tZ = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[86])))
	JJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[38])))
	JK = m.Env.PyDict_SetItem(m, iQ, JI, JJ)
	a = m.M
	if JK < tY {
		d6 = tY
		goto K
	}
	iR = 0
	b2 = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[148])))
	JM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[89])))
	JN = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[3])))
	JO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[149])))
	aV = Fn7457(m, b2+782672, iR, JL, JM, JN, JO)
	a = m.M
	if aV == iR {
		d6 = iR
		goto K
	}
	JP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = iS
	t0 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < t0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = t0 + 1
	iT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t1 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < t1 {
		goto as
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = t2
	if t2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
as:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = JQ
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	JT = Fn7464(m, JS, b+84, -2147483647, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7430(m, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	t3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < t3 {
		goto cI
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = t4
	if t4 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cI:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iU == 0 {
		d6 = dV
		goto K
	}
	JV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	JW = m.G9
	JX = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[150])))
	if JV != JW {
		goto fh
	}
	JY = m.Env.PyDict_SetItem(m, c, t5, iU)
	a = m.M
	t6 = JY
fi:
	t7 = 0
	if t6 < t7 {
		d6 = t7
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t8 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < t8 {
		goto cJ
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = t9
	if t9 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
cJ:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iW
	iX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	if iX == iW {
		cD = iW
		goto A
	}
	ua = 0
	ub = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[86])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[38])))
	J2 = m.Env.PyDict_SetItem(m, iX, J0, J1)
	a = m.M
	if J2 < ua {
		cD = ua
		goto A
	}
	iY = 0
	b3 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[151])))
	J4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[89])))
	J5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	J6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[152])))
	iZ = Fn7457(m, b3+782688, iY, J3, J4, J5, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iZ
	if iZ == iY {
		cD = iY
		goto A
	}
	J7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iZ)
	a = m.M
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(J8)+76)) = i0
	uc = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < uc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = uc + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ud = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ud {
		goto at
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ue
	if ue != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
at:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dW
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J9
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[121])))
	uf = Fn7464(m, Kb, b+84, -2147483647, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uf
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ug = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ug {
		dX = uf
		goto fj
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = uh
	if uh != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
fk:
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dX = Kc
fj:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ui
	if dX == ui {
		cD = dW
		goto A
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ke = m.G9
	Kf = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[153])))
	if Kd != Ke {
		goto fl
	}
	Kg = m.Env.PyDict_SetItem(m, c, uj, dX)
	a = m.M
	uk = Kg
fm:
	ul = 0
	if uk < ul {
		cD = ul
		goto A
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	um = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < um {
		goto cK
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = un
	if un != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
cK:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dY
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == dY {
		kA = dY
		goto au
	}
	uo = 0
	up = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[86])))
	Kj = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[92])))
	Kk = m.Env.PyDict_SetItem(m, at, Ki, Kj)
	a = m.M
	if Kk < uo {
		ya = uo
		goto cL
	}
	i4 = 0
	b4 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[154])))
	Km = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	Kn = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[3])))
	Ko = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[155])))
	i5 = Fn7457(m, b4+782704, i4, Kl, Km, Kn, Ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	if i5 == i4 {
		ya = i4
		goto cL
	}
	Kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i5)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Kq)+76)) = at
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5 + 1
	if b5 == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5
	if b5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	Kr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ks
	i6 = 0
	Kt = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[121])))
	Kv = Fn7464(m, Ku, b+84, -2147483647, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Kv
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7430(m, Kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < uq {
		goto cM
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ur
	if ur != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cM:
	us = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = us
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i8 == us {
		kA = i6
		goto au
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ky = m.G9
	Kz = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[156])))
	if Kx != Ky {
		goto fn
	}
	KA = m.Env.PyDict_SetItem(m, c, ut, i8)
	a = m.M
	uu = KA
fo:
	uv = 0
	if uu < uv {
		kA = uv
		goto au
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uw = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < uw {
		goto cN
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ux
	if ux != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cN:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ja
	jb = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jb
	if jb == ja {
		bq = ja
		goto r
	}
	uy = 0
	uz = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[157])))
	KD = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[85])))
	KE = m.Env.PyDict_SetItem(m, jb, KC, KD)
	a = m.M
	if KE < uy {
		bq = uy
		goto r
	}
	uA = m.G1
	uB = 0
	KF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KG = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[138])))
	KH = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[38])))
	KI = m.Env.PyDict_SetItem(m, KF, KG, KH)
	a = m.M
	if KI < uB {
		bq = uB
		goto r
	}
	uC = m.G1
	uD = 0
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KK = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[86])))
	KL = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[47])))
	KM = m.Env.PyDict_SetItem(m, KJ, KK, KL)
	a = m.M
	if KM < uD {
		bq = uD
		goto r
	}
	jc = 0
	b6 = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[158])))
	KO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	KP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[3])))
	KQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[159])))
	jd = Fn7457(m, b6+782720, jc, KN, KO, KP, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jd
	if jd == jc {
		bq = jc
		goto r
	}
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jd)
	a = m.M
	KS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	je = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(KS)+76)) = je
	uE = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < uE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = uE + 1
	jf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uF = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < uF {
		goto aw
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = uG
	if uG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	KT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	KU = m.G9
	KV = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[160])))
	uI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if KT != KU {
		goto fp
	}
	KW = m.Env.PyDict_SetItem(m, c, uH, uI)
	a = m.M
	uJ = KW
fq:
	uK = 0
	if uJ < uK {
		bq = uK
		goto r
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uL = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uL {
		goto cO
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = uM
	if uM != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cO:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jh
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[94])))
	ji = Fn7461(m, p, KZ, l, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ji
	if ji == jh {
		x9 = jh
		goto cP
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	uN = 0
	uO = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[3])))
	K2 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[94])))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K4 = m.Env.PyDict_SetItem(m, K1, K2, K3)
	a = m.M
	if K4 < uN {
		x9 = uN
		goto cP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uP = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < uP {
		goto cQ
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = uQ
	if uQ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < uR {
		goto cR
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = uS
	if uS != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cR:
	uT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < uT {
		goto cS
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = uU
	if uU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cS:
	uV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < uV {
		goto cT
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = uW
	if uW != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cT:
	jk = 207
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		x8 = jk
		goto cU
	}
	uX = 0
	uY = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[86])))
	K6 = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[40])))
	K7 = m.Env.PyDict_SetItem(m, au, K5, K6)
	a = m.M
	if K7 < uX {
		goto cV
	}
	b7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[161])))
	K9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	La = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	Lb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[162])))
	av = Fn7457(m, b7+782736, 8, K8, K9, La, Lb)
	a = m.M
	if av == 0 {
		goto cV
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = au
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b8 + 1
	if b8 == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if b8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ax:
	uZ = 0
	u0 = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[3])))
	Le = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[161])))
	Lf = m.Env.PyDict_SetItem(m, Ld, Le, av)
	a = m.M
	if Lf < uZ {
		cK = uZ
		cL = av
		cM = jk
		goto t
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < u1 {
		goto cW
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = u2
	if u2 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cW:
	b9 = 211
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		x8 = b9
		goto cU
	}
	u3 = 0
	u4 = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[163])))
	Lh = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[60])))
	Li = m.Env.PyDict_SetItem(m, U, Lg, Lh)
	a = m.M
	if Li < u3 {
		cK = u3
		cL = U
		cM = b9
		goto t
	}
	jl = 0
	u5 = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[86])))
	Lk = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[40])))
	Ll = m.Env.PyDict_SetItem(m, U, Lj, Lk)
	a = m.M
	if Ll < jl {
		cK = jl
		cL = U
		cM = b9
		goto t
	}
	ca = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[164])))
	Ln = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[89])))
	Lo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
	Lp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[165])))
	aw = Fn7457(m, ca+782752, 8, Lm, Ln, Lo, Lp)
	a = m.M
	if aw == 0 {
		cK = jl
		cL = U
		cM = b9
		goto t
	}
	Lq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = U
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	if cb == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb
	if cb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	u6 = 0
	u7 = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[3])))
	Ls = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[164])))
	Lt = m.Env.PyDict_SetItem(m, Lr, Ls, aw)
	a = m.M
	if u6 <= Lt {
		goto fr
	}
	ea = aw
	eb = u6
	ec = b9
	ed = k
	goto F
K:
	d = l
	e = c
	f = p
	i = 179
	g = 0
	h = d6
	j = k
	goto a
fh:
	JZ = m.Env.PyObject_SetItem(m, c, t5, iU)
	a = m.M
	t6 = JZ
	goto fi
A:
	d = l
	e = c
	f = p
	i = 184
	g = 0
	h = cD
	j = k
	goto a
fl:
	Kh = m.Env.PyObject_SetItem(m, c, uj, dX)
	a = m.M
	uk = Kh
	goto fm
au:
	d = l
	e = c
	f = p
	i = 189
	g = 0
	h = kA
	j = k
	goto a
cL:
	d = l
	e = c
	f = p
	i = 189
	g = at
	h = ya
	j = k
	goto a
fn:
	KB = m.Env.PyObject_SetItem(m, c, ut, i8)
	a = m.M
	uu = KB
	goto fo
r:
	d = l
	e = c
	f = p
	i = 199
	g = 0
	h = bq
	j = k
	goto a
fp:
	KX = m.Env.PyObject_SetItem(m, c, uH, uI)
	a = m.M
	uJ = KX
	goto fq
cP:
	d = l
	e = c
	f = p
	i = T
	g = 0
	h = x9
	j = k
	goto a
cU:
	I = 0
	J = x8
	K = k
	goto g
cV:
	ea = au
	eb = uX
	ec = jk
	ed = k
	goto F
fr:
	u8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < u8 {
		goto cX
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = u9
	if u9 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cX:
	cc = 0
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[94])))
	aW = Fn7450(m, Lv)
	a = m.M
	if aW != 0 {
		goto fs
	}
	x7 = 0
ft:
	kw = x7
	kx = 0
	ky = cc
	kz = k
cY:
	cy = kw
	cz = kx
	cA = 0
	cB = ky
	cC = kz
L:
	d = cy
	e = cz
	f = cA
	i = 215
	g = 0
	h = cB
	j = cC
	goto a
fs:
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[92])))
	bm = Fn7450(m, Lx)
	a = m.M
	if bm == 0 {
		x7 = aW
		goto ft
	}
	bn = Fn7462(m, aW, bm)
	a = m.M
	if bn == 0 {
		cy = aW
		cz = 0
		cA = bm
		cB = cc
		cC = k
		goto L
	}
	va = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < va {
		goto cZ
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vb
	if vb != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cZ:
	vc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < vc {
		goto c0
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = vd
	if vd != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	w = 1
	y = m.Env.PyTuple_FromArray(m, b+80, w)
	a = m.M
	if y == 0 {
		kw = 0
		kx = bn
		ky = cc
		kz = w
		goto cY
	}
	ve = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ve {
		goto c1
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = vf
	if vf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
c1:
	vg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < vg {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = vg + 1
fu:
	q = Fn7458(m, y)
	a = m.M
	if q == 0 {
		cy = 0
		cz = y
		cA = y
		cB = cc
		cC = w
		goto L
	}
	vh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < vh {
		goto c2
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = vi
	if vi != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c2:
	u = Fn7459(m, q)
	a = m.M
	if u == 0 {
		cy = q
		cz = 0
		cA = y
		cB = cc
		cC = w
		goto L
	}
	jm = 0
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[166])))
	Ly = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[89])))
	jn = Fn7460(m, u, q, vk, vk, Ly, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	if jn == jm {
		cw = y
		cx = jm
		goto B
	}
	if q == y {
		goto fv
	}
	vl = 0
	Lz = m.G1
	LA = m.Env.PyDict_SetItemString(m, jn, Lz+83084, y)
	a = m.M
	if LA < vl {
		cw = y
		cx = vl
		goto B
	}
fv:
	vm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < vm {
		goto c3
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = vn
	if vn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c3:
	jo = 0
	v = m.Env.PyList_New(m, jo)
	a = m.M
	if v != 0 {
		goto fw
	}
	kw = q
	kx = u
	ky = jo
	kz = w
	goto cY
B:
	cy = q
	cz = u
	cA = cw
	cB = cx
	cC = w
	goto L
fw:
	jp = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jp
	if jp == 0 {
		cw = v
		cx = jo
		goto B
	}
	vo = 0
	vp = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[167])))
	LC = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[168])))
	LD = m.Env.PyDict_SetItem(m, jp, LB, LC)
	a = m.M
	if LD < vo {
		cw = v
		cx = vo
		goto B
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LE = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	LF = m.G9
	LG = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[169])))
	vr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if LE != LF {
		goto fx
	}
	LH = m.Env.PyDict_SetItem(m, jq, vq, vr)
	a = m.M
	vs = LH
fy:
	vt = 0
	if vs < vt {
		cw = v
		cx = vt
		goto B
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vu = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < vu {
		goto c4
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = vv
	if vv != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
c4:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = js
	jt = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jt
	af = 218
	if jt == js {
		n = af
		o = js
		goto b
	}
	vw = 0
	vx = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[96])))
	LK = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[62])))
	LL = m.Env.PyDict_SetItem(m, jt, LJ, LK)
	a = m.M
	if LL < vw {
		n = af
		o = vw
		goto b
	}
	vy = m.G1
	vz = 0
	LM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LN = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[97])))
	LO = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[61])))
	LP = m.Env.PyDict_SetItem(m, LM, LN, LO)
	a = m.M
	if LP < vz {
		n = af
		o = vz
		goto b
	}
	vA = m.G1
	vB = 0
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LR = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[170])))
	LS = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[64])))
	LT = m.Env.PyDict_SetItem(m, LQ, LR, LS)
	a = m.M
	if LT < vB {
		n = af
		o = vB
		goto b
	}
	ju = 0
	cd = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[171])))
	LV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[89])))
	LW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[3])))
	LX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[172])))
	jv = Fn7457(m, cd+782768, ju, LU, LV, LW, LX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jv
	if jv == ju {
		n = af
		o = ju
		goto b
	}
	LY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L0 = m.Env.PyList_Append(m, v, LZ)
	a = m.M
	L3 = m.G1
	ce = 0
	L4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L6 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[173])))
	vC = m.Env.PyObject_CallObject(m, L6, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L4)+56)) = vC
	if vC == ce {
		n = af
		o = ce
		goto b
	}
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[161])))
	vD = Fn7450(m, Mb)
	a = m.M
	if vD == 0 {
		n = af
		o = ce
		goto b
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+56))
	*(*int32)(unsafe.Add(a, uint32(Md)+8)) = vD
	Me = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[164])))
	vE = Fn7450(m, Mf)
	a = m.M
	if vE == 0 {
		n = af
		o = ce
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(jw)+76)) = jx
	Mg = *(*int32)(unsafe.Add(a, uint32(jw)+56))
	*(*int32)(unsafe.Add(a, uint32(Mg)+12)) = vE
	Mh = m.G2
	*(*int32)(unsafe.Add(a, uint32(jw)+72)) = Mh + 4039
	vF = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < vF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = vF + 1
	jy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vG = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < vG {
		goto az
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = vH
	if vH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mi = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	Mj = m.G9
	Mk = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[103])))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Mi != Mj {
		goto fz
	}
	Ml = m.Env.PyDict_SetItem(m, jz, vI, vJ)
	a = m.M
	vK = Ml
fA:
	vL = 0
	if vK < vL {
		n = af
		o = vL
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vM = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < vM {
		goto c5
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = vN
	if vN != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
c5:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	d0 = 227
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == dZ {
		n = d0
		o = dZ
		goto b
	}
	vO = 0
	vP = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[86])))
	Mo = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[85])))
	Mp = m.Env.PyDict_SetItem(m, ax, Mn, Mo)
	a = m.M
	if Mp < vO {
		x6 = vO
		goto c6
	}
	jB = 0
	cf = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[174])))
	Mr = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[89])))
	Ms = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	Mt = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[175])))
	aX = Fn7457(m, cf+782784, jB, Mq, Mr, Ms, Mt)
	a = m.M
	if aX == jB {
		x6 = jB
		goto c6
	}
	Mu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = ax
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cg + 1
	if cg == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cg
	if cg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Mv
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	jC = 0
	My = Fn7464(m, Mx, b+84, -2147483647, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = My
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn7430(m, Mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jC
	vQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vQ {
		goto c7
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vR
	if vR != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
c7:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if jD == 0 {
		n = d0
		o = jC
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MA = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	MB = m.G9
	MC = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[176])))
	if MA != MB {
		goto fB
	}
	MD = m.Env.PyDict_SetItem(m, jE, vS, jD)
	a = m.M
	vT = MD
fC:
	vU = 0
	if vT < vU {
		n = d0
		o = vU
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vV = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < vV {
		goto c8
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = vW
	if vW != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
c8:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jG
	jH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jH
	ch = 231
	if jH == jG {
		n = ch
		o = jG
		goto b
	}
	vX = 0
	vY = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[86])))
	MG = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[61])))
	MH = m.Env.PyDict_SetItem(m, jH, MF, MG)
	a = m.M
	if MH < vX {
		n = ch
		o = vX
		goto b
	}
	jI = 0
	ci = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177])))
	MJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[89])))
	MK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	ML = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[178])))
	aY = Fn7457(m, ci+782800, jI, MI, MJ, MK, ML)
	a = m.M
	if aY == jI {
		n = ch
		o = jI
		goto b
	}
	MM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = jJ
	vZ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < vZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = vZ + 1
	jK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < v0 {
		goto aB
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = v1
	if v1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
aB:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	v2 = Fn7464(m, MO, b+84, -2147483647, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v2
	v3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < v3 {
		d2 = v2
		goto fD
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = v4
	if v4 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
fE:
	MP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d2 = MP
fD:
	if d2 == 0 {
		n = ch
		o = d1
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MQ = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	MR = m.G9
	MS = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[97])))
	if MQ != MR {
		goto fF
	}
	MT = m.Env.PyDict_SetItem(m, jL, v5, d2)
	a = m.M
	v6 = MT
fG:
	v7 = 0
	if v6 < v7 {
		n = ch
		o = v7
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v8 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < v8 {
		goto c9
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = v9
	if v9 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
c9:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jN
	jO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	d3 = 235
	if jO == jN {
		n = d3
		o = jN
		goto b
	}
	jP = 0
	wa = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[86])))
	MW = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[179])))
	MX = m.Env.PyDict_SetItem(m, jO, MV, MW)
	a = m.M
	if MX < jP {
		n = d3
		o = jP
		goto b
	}
	cj = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[180])))
	MZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[89])))
	M0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[3])))
	M1 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[181])))
	ag = Fn7457(m, cj+782816, 8, MY, MZ, M0, M1)
	a = m.M
	if ag == 0 {
		n = d3
		o = jP
		goto b
	}
	M2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = jQ
	wb = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < wb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = wb + 1
	jR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wc = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < wc {
		goto aC
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = wd
	if wd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	M3 = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	M4 = m.G9
	M5 = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[182])))
	if M3 != M4 {
		goto fH
	}
	M6 = m.Env.PyDict_SetItem(m, jS, we, ag)
	a = m.M
	wf = M6
fI:
	wg = 0
	if wg <= wf {
		goto fJ
	}
	d = q
	e = u
	f = v
	i = d3
	g = ag
	h = wg
	j = w
	goto a
fx:
	LI = m.Env.PyObject_SetItem(m, jq, vq, vr)
	a = m.M
	vs = LI
	goto fy
b:
	d = q
	e = u
	f = v
	i = n
	g = 0
	h = o
	j = w
	goto a
fz:
	Mm = m.Env.PyObject_SetItem(m, jz, vI, vJ)
	a = m.M
	vK = Mm
	goto fA
c6:
	d = q
	e = u
	f = v
	i = d0
	g = ax
	h = x6
	j = w
	goto a
fB:
	ME = m.Env.PyObject_SetItem(m, jE, vS, jD)
	a = m.M
	vT = ME
	goto fC
fF:
	MU = m.Env.PyObject_SetItem(m, jL, v5, d2)
	a = m.M
	v6 = MU
	goto fG
fH:
	M7 = m.Env.PyObject_SetItem(m, jS, we, ag)
	a = m.M
	wf = M7
	goto fI
fJ:
	wh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wh {
		goto da
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wi
	if wi != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	jT = 255
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		cv = jT
		goto C
	}
	wj = 0
	wk = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[86])))
	M9 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[183])))
	Na = m.Env.PyDict_SetItem(m, ay, M8, M9)
	a = m.M
	if Na < wj {
		goto db
	}
	ck = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[184])))
	Nc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[3])))
	Ne = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[185])))
	jU = Fn7457(m, ck+782832, 8, Nb, Nc, Nd, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jU
	if jU == 0 {
		goto db
	}
	Nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jU)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Ng)+76)) = ay
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
	if cl == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl
	if cl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aD:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nh = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	Ni = m.G9
	Nj = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[186])))
	wm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Nh != Ni {
		goto fK
	}
	Nk = m.Env.PyDict_SetItem(m, jV, wl, wm)
	a = m.M
	wn = Nk
fL:
	wo = 0
	if wn < wo {
		n = jT
		o = wo
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wp = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < wp {
		goto dc
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = wq
	if wq != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
dc:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jX
	jY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	d4 = 266
	if jY == jX {
		n = d4
		o = jX
		goto b
	}
	jZ = 0
	wr = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[86])))
	Nn = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[38])))
	No = m.Env.PyDict_SetItem(m, jY, Nm, Nn)
	a = m.M
	if No < jZ {
		n = d4
		o = jZ
		goto b
	}
	cm = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[187])))
	Nq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[89])))
	Nr = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[3])))
	Ns = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[188])))
	ah = Fn7457(m, cm+782848, 8, Np, Nq, Nr, Ns)
	a = m.M
	if ah == 0 {
		n = d4
		o = jZ
		goto b
	}
	Nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = j0
	ws = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < ws {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = ws + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wt = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < wt {
		goto aE
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = wu
	if wu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nu = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	Nv = m.G9
	Nw = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[26])))
	if Nu != Nv {
		goto fM
	}
	Nx = m.Env.PyDict_SetItem(m, j2, wv, ah)
	a = m.M
	ww = Nx
fN:
	wx = 0
	if wx <= ww {
		goto fO
	}
	d = q
	e = u
	f = v
	i = d4
	g = ah
	h = wx
	j = w
	goto a
C:
	x5 = 0
	d = q
	e = u
	f = v
	i = cv
	g = x5
	h = x5
	j = w
	goto a
db:
	d = q
	e = u
	f = v
	i = jT
	g = ay
	h = wj
	j = w
	goto a
fK:
	Nl = m.Env.PyObject_SetItem(m, jV, wl, wm)
	a = m.M
	wn = Nl
	goto fL
fM:
	Ny = m.Env.PyObject_SetItem(m, j2, wv, ah)
	a = m.M
	ww = Ny
	goto fN
fO:
	wy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < wy {
		goto dd
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = wz
	if wz != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dd:
	j3 = 272
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		cv = j3
		goto C
	}
	wA = 0
	wB = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[189])))
	NA = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[13])))
	NB = m.Env.PyDict_SetItem(m, V, Nz, NA)
	a = m.M
	if NB < wA {
		al = wA
		goto k
	}
	wC = 0
	wD = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[190])))
	ND = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[13])))
	NE = m.Env.PyDict_SetItem(m, V, NC, ND)
	a = m.M
	if NE < wC {
		al = wC
		goto k
	}
	j4 = 0
	wE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[191])))
	NG = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[14])))
	NH = m.Env.PyDict_SetItem(m, V, NF, NG)
	a = m.M
	if NH < j4 {
		al = j4
		goto k
	}
	j5 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j5
	if j5 == 0 {
		al = j4
		goto k
	}
	wF = 0
	wG = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[189])))
	NJ = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[192])))
	NK = m.Env.PyDict_SetItem(m, j5, NI, NJ)
	a = m.M
	if NK < wF {
		al = wF
		goto k
	}
	wH = m.G1
	wI = 0
	NL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	NM = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[190])))
	NN = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[192])))
	NO = m.Env.PyDict_SetItem(m, NL, NM, NN)
	a = m.M
	if NO < wI {
		al = wI
		goto k
	}
	wJ = m.G1
	wK = 0
	NP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	NQ = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[191])))
	NR = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[112])))
	NS = m.Env.PyDict_SetItem(m, NP, NQ, NR)
	a = m.M
	if NS < wK {
		al = wK
		goto k
	}
	wL = m.G1
	j6 = 0
	NT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	NU = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[86])))
	NV = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[49])))
	NW = m.Env.PyDict_SetItem(m, NT, NU, NV)
	a = m.M
	if NW < j6 {
		al = j6
		goto k
	}
	cn = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[193])))
	NY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[89])))
	NZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[3])))
	N0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[194])))
	ab = Fn7457(m, cn+782864, 8, NX, NY, NZ, N0)
	a = m.M
	if ab == 0 {
		al = j6
		goto k
	}
	N1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = V
	wM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < wM {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = wM + 1
fP:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = j7
	wN = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < wN {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(j7))) = wN + 1
fQ:
	wO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < wO {
		goto de
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = wP
	if wP != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
de:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wQ = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < wQ {
		goto df
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = wR
	if wR != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N2 = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	N3 = m.G9
	N4 = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[195])))
	if N2 != N3 {
		goto fR
	}
	N5 = m.Env.PyDict_SetItem(m, j9, wS, ab)
	a = m.M
	wT = N5
fS:
	if 0 <= wT {
		goto fT
	}
	d = q
	e = u
	f = v
	i = j3
	g = 0
	h = ab
	j = w
	goto a
k:
	d = q
	e = u
	f = v
	i = j3
	g = V
	h = al
	j = w
	goto a
fR:
	N6 = m.Env.PyObject_SetItem(m, j9, wS, ab)
	a = m.M
	wT = N6
	goto fS
fT:
	wU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wU {
		goto dg
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = wV
	if wV != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dg:
	W = 319
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		cv = W
		goto C
	}
	wW = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[189])))
	N8 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[13])))
	N9 = m.Env.PyDict_SetItem(m, x, N7, N8)
	a = m.M
	if N9 < 0 {
		n = W
		o = x
		goto b
	}
	wX = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[190])))
	Ob = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[13])))
	Oc = m.Env.PyDict_SetItem(m, x, Oa, Ob)
	a = m.M
	if Oc < 0 {
		n = W
		o = x
		goto b
	}
	wY = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[191])))
	Oe = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[14])))
	Of = m.Env.PyDict_SetItem(m, x, Od, Oe)
	a = m.M
	if Of < 0 {
		n = W
		o = x
		goto b
	}
	ka = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ka
	if ka == 0 {
		n = W
		o = x
		goto b
	}
	wZ = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[189])))
	Oh = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[192])))
	Oi = m.Env.PyDict_SetItem(m, ka, Og, Oh)
	a = m.M
	if Oi < 0 {
		n = W
		o = x
		goto b
	}
	w0 = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ok = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[190])))
	Ol = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[192])))
	Om = m.Env.PyDict_SetItem(m, Oj, Ok, Ol)
	a = m.M
	if Om < 0 {
		n = W
		o = x
		goto b
	}
	w1 = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Oo = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[191])))
	Op = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[112])))
	Oq = m.Env.PyDict_SetItem(m, On, Oo, Op)
	a = m.M
	if Oq < 0 {
		n = W
		o = x
		goto b
	}
	w2 = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Os = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[86])))
	Ot = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[196])))
	Ou = m.Env.PyDict_SetItem(m, Or, Os, Ot)
	a = m.M
	if Ou < 0 {
		n = W
		o = x
		goto b
	}
	co = m.G1
	w3 = 0
	Ov = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[197])))
	Ow = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[89])))
	Ox = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
	Oy = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[198])))
	ac = Fn7457(m, co+782880, w3, Ov, Ow, Ox, Oy)
	a = m.M
	if ac == w3 {
		n = W
		o = x
		goto b
	}
	Oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+68)) = x
	w4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < w4 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = w4 + 1
fU:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = kb
	w5 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < w5 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(kb))) = w5 + 1
fV:
	w6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < w6 {
		goto dh
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = w7
	if w7 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
dh:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w8 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < w8 {
		goto di
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = w9
	if w9 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
di:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OA = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	OB = m.G9
	OC = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[199])))
	if OA != OB {
		goto fW
	}
	OD = m.Env.PyDict_SetItem(m, kd, xa, ac)
	a = m.M
	xb = OD
fX:
	xc = 0
	if xc <= xb {
		goto fY
	}
	d = q
	e = u
	f = v
	i = W
	g = ac
	h = xc
	j = w
	goto a
fW:
	OE = m.Env.PyObject_SetItem(m, kd, xa, ac)
	a = m.M
	xb = OE
	goto fX
fY:
	xd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xd {
		goto dj
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xe
	if xe != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dj:
	ke = 330
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		cv = ke
		goto C
	}
	xf = 0
	xg = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[86])))
	OG = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[99])))
	OH = m.Env.PyDict_SetItem(m, az, OF, OG)
	a = m.M
	if OH < xf {
		goto dk
	}
	cp = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[200])))
	OJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[89])))
	OK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	OL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[201])))
	kf = Fn7457(m, cp+782896, 8, OI, OJ, OK, OL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf
	if kf == 0 {
		goto dk
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kf)
	a = m.M
	ON = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ON)+76)) = az
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cq + 1
	if cq == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	if cq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OO = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	OP = m.G9
	OQ = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[202])))
	xi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if OO != OP {
		goto fZ
	}
	OR = m.Env.PyDict_SetItem(m, kg, xh, xi)
	a = m.M
	xj = OR
f0:
	xk = 0
	if xj < xk {
		n = ke
		o = xk
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xl = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < xl {
		goto dl
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = xm
	if xm != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
dl:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ki
	kj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kj
	d5 = 334
	if kj == ki {
		n = d5
		o = ki
		goto b
	}
	xn = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[86])))
	OU = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[203])))
	OV = m.Env.PyDict_SetItem(m, kj, OT, OU)
	a = m.M
	if OV < 0 {
		aB = d5
		goto n
	}
	cr = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[204])))
	OX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
	OY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	OZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[205])))
	ai = Fn7457(m, cr+782912, 8, OW, OX, OY, OZ)
	a = m.M
	if ai == 0 {
		aB = d5
		goto n
	}
	O0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = kk
	xo = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < xo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = xo + 1
	kl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xp = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < xp {
		goto aG
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = xq
	if xq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O1 = *(*int32)(unsafe.Add(a, uint32(km)+4))
	O2 = m.G9
	O3 = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[206])))
	if O1 != O2 {
		goto f1
	}
	O4 = m.Env.PyDict_SetItem(m, km, xr, ai)
	a = m.M
	xs = O4
f2:
	if 0 <= xs {
		goto f3
	}
	d = q
	e = u
	f = v
	i = d5
	g = ai
	h = 0
	j = w
	goto a
dk:
	d = q
	e = u
	f = v
	i = ke
	g = az
	h = xf
	j = w
	goto a
fZ:
	OS = m.Env.PyObject_SetItem(m, kg, xh, xi)
	a = m.M
	xj = OS
	goto f0
n:
	ee = q
	ef = u
	eg = v
	eh = aB
	ei = w
	goto E
f1:
	O5 = m.Env.PyObject_SetItem(m, km, xr, ai)
	a = m.M
	xs = O5
	goto f2
f3:
	xt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xt {
		goto dm
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xu
	if xu != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dm:
	kn = 348
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		cv = kn
		goto C
	}
	xv = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[207])))
	O7 = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[85])))
	O8 = m.Env.PyDict_SetItem(m, aj, O6, O7)
	a = m.M
	if O8 < 0 {
		goto aH
	}
	xw = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[86])))
	Pa = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[99])))
	Pb = m.Env.PyDict_SetItem(m, aj, O9, Pa)
	a = m.M
	if Pb < 0 {
		goto aH
	}
	cs = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[208])))
	Pd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	Pe = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[3])))
	Pf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[209])))
	ko = Fn7457(m, cs+782928, 8, Pc, Pd, Pe, Pf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ko
	if ko == 0 {
		goto aH
	}
	Pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ko)
	a = m.M
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(Ph)+76)) = aj
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct + 1
	if ct == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pi = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	Pj = m.G9
	Pk = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[210])))
	xy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Pi != Pj {
		goto f4
	}
	Pl = m.Env.PyDict_SetItem(m, kp, xx, xy)
	a = m.M
	xz = Pl
f5:
	if xz < 0 {
		aB = kn
		goto n
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xA = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < xA {
		goto dn
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = xB
	if xB != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
dn:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xC
	kr = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kr
	bo = 356
	if kr == xC {
		aB = bo
		goto n
	}
	xD = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[211])))
	Po = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[85])))
	Pp = m.Env.PyDict_SetItem(m, kr, Pn, Po)
	a = m.M
	if Pp < 0 {
		aB = bo
		goto n
	}
	xE = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Pr = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[212])))
	Ps = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[85])))
	Pt = m.Env.PyDict_SetItem(m, Pq, Pr, Ps)
	a = m.M
	if Pt < 0 {
		aB = bo
		goto n
	}
	xF = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Pv = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[86])))
	Pw = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[99])))
	Px = m.Env.PyDict_SetItem(m, Pu, Pv, Pw)
	a = m.M
	if Px < 0 {
		aB = bo
		goto n
	}
	cu = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[213])))
	Pz = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[89])))
	PA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	PB = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[214])))
	ak = Fn7457(m, cu+782944, 8, Py, Pz, PA, PB)
	a = m.M
	if ak == 0 {
		aB = bo
		goto n
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = ks
	xG = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < xG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ks))) = xG + 1
	kt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xH = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < xH {
		goto aJ
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = xI
	if xI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PD = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	PE = m.G9
	PF = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[215])))
	if PD != PE {
		goto f6
	}
	PG = m.Env.PyDict_SetItem(m, ku, xJ, ak)
	a = m.M
	xK = PG
f7:
	if 0 <= xK {
		goto f8
	}
	d = q
	e = u
	f = v
	i = bo
	g = ak
	h = 0
	j = w
	goto a
aH:
	d = q
	e = u
	f = v
	i = kn
	g = aj
	h = 0
	j = w
	goto a
f4:
	Pm = m.Env.PyObject_SetItem(m, kp, xx, xy)
	a = m.M
	xz = Pm
	goto f5
f6:
	PH = m.Env.PyObject_SetItem(m, ku, xJ, ak)
	a = m.M
	xK = PH
	goto f7
f8:
	xL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < xL {
		goto do
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = xM
	if xM != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
do:
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[166])))
	PK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = Fn7461(m, u, PJ, q, PK)
	a = m.M
	if aA == 0 {
		xN = 0
		d = q
		e = u
		f = v
		i = 215
		g = xN
		h = xN
		j = w
		goto a
	}
	PL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	Fn7466(m, v, aA)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < xO {
		goto dp
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = xP
	if xP != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dp:
	xQ = 0
	xR = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[3])))
	PN = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[166])))
	PO = m.Env.PyDict_SetItem(m, PM, PN, aA)
	a = m.M
	if !(xQ <= PO) {
		d = q
		e = u
		f = xQ
		i = 215
		g = aA
		h = 0
		j = w
		goto a
	}
	xS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < xS {
		goto dq
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = xT
	if xT != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dq:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xU = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < xU {
		goto dr
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = xV
	if xV != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < xW {
		goto ds
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = xX
	if xX != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ds:
	xY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < xY {
		goto dt
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = xZ
	if xZ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
dt:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		x0 = 0
		aC = x0
		aD = x0
		aE = 1
		goto o
	}
	x1 = 0
	x2 = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[3])))
	PQ = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[216])))
	PR = m.Env.PyDict_SetItem(m, PP, PQ, bp)
	a = m.M
	if !(x1 <= PR) {
		aC = bp
		aD = x1
		aE = 1
		goto o
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < x3 {
		goto m
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = x4
	if x4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto m
dx:
	PZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if PZ != 0 {
		goto m
	}
	P0 = m.G1
	P1 = m.G3
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)))
	m.Env.PyErr_SetString(m, P2, P0+11873)
	a = m.M
	goto m
dz:
	y2 = 0
	goto dA
}
func Fn11617(m *base.Module, l0 int32) int32 {
	a := m.M
	var T4, b, T5, r2, T6, r3, T7, T8, aU, t, ak, r4, T9, Ua, r5, r6 int32
	var r7, r8, r9, kb, ay, Ub, sa, aK, Uc, ni, kc, kd, ke, sb, gZ, kf int32
	var B, sc, kg, aL, dz, h, d, e, f, g, l, n, i, j, k, o int32
	var p, q, r, s, Ud, Ue, sd, Uf, nj, se, nk, sf, sg, nl, nm, sh int32
	var si, Ug, Uh, Ui, an, sj, sk, Uj, sl, Uk, sm, Ul, Um, bX, sn, kh int32
	var Un, Uo, u, so, nn, sp, sq, sr, ss, fQ, Up, st, Uq, su, Ur, Us int32
	var en, dA, sv, sw, Ut, sx, Uu, sy, Uv, Uw, eo, sz, x, sA, sB, sC int32
	var az, sD, sE, Ux, sF, Uy, sG, Uz, UA, v, sH, ki, UB, sI, UC, UD int32
	var ep, sJ, UE, no, UF, g0, sK, sL, UG, UH, UI, UJ, UK, sM, eq, sN int32
	var sO, UL, sP, sQ, sR, sS, UM, np, sT, UN, UO, kj, UP, sU, UQ, sV int32
	var sW, UR, nq, US, g1, sX, sY, UT, UU, UV, UW, UX, sZ, er, s0, s1 int32
	var UY, s2, s3, UZ, nr, s4, U0, U1, kk, U2, s5, U3, s6, U4, U5, U6 int32
	var fR, s7, s8, U7, s9, ta, U8, tb, U9, ns, tc, Va, Vb, kl, Vc, td int32
	var Vd, te, nt, Ve, z, tf, tg, Vf, Vg, th, Vh, ti, Vi, Vj, bY, km int32
	var Vk, Vl, Vm, Vn, tj, tk, tl, tm, tn, Vo, Vp, dB, Vq, to, Vr, Vs int32
	var Vt, Vu, fS, aE, Vv, Vw, nu, nv, tp, tq, tr, ts, g2, tt, nw, tu int32
	var g3, tv, tw, tx, ty, tz, kn, tA, tB, tC, fT, tD, tE, Vx, nx, Vy int32
	var g4, tF, tG, Vz, VA, VB, tH, dC, VC, tI, VD, tJ, VE, VF, aM, g5 int32
	var tK, tL, tM, VG, ny, VH, g6, tN, tO, VI, VJ, VK, tP, bZ, tQ, VL int32
	var nz, VM, g7, tR, tS, VN, VO, VP, tT, cA, tU, VQ, nA, VR, g8, tV int32
	var tW, VS, VT, VU, tX, aO, tY, VV, VW, tZ, nB, VX, t0, t1, VY, VZ int32
	var V0, V1, V2, V3, V4, V5, t2, t3, V6, a5, nC, aP, t4, t5, t6, fU int32
	var aV, g9, a6, V7, V8, nD, nE, t7, t8, t9, ua, fV, ha, ub, uc, ud int32
	var ue, uf, aW, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, nF, V9, uu, Wa, uv, Wb, Wc, b0, uw, ux, Wd, We, nG, ko, uy int32
	var nH, uz, uA, uB, uC, uD, Wf, Wg, dV, Wh, uE, Wi, uF, Wj, Wk, b1 int32
	var uG, uH, Wl, Wm, fW, uI, Wn, Wo, hb, uJ, Wp, Wq, nI, nJ, uK, uL int32
	var uM, uN, nK, uO, uP, hc, uQ, Wr, Ws, es, uR, uS, uT, uU, uV, uW int32
	var nL, Wt, uX, Wu, uY, Wv, Ww, b2, uZ, u0, Wx, Wy, kp, u1, nM, u2 int32
	var u3, u4, u5, u6, Wz, nN, u7, WA, WB, dD, u8, u9, va, aX, vb, WC int32
	var vc, vd, nO, kq, ve, dE, vf, vg, hd, vh, vi, WD, nP, vj, WE, WF int32
	var dF, vk, vl, vm, aY, vn, WG, vo, vp, kr, nQ, vq, dW, vr, vs, he int32
	var vt, vu, vv, hf, ao, ap, al, am, aq, vw, WH, nR, WI, hg, vx, vy int32
	var WJ, WK, WL, vz, dG, WM, vA, WN, vB, WO, WP, aQ, vC, vD, vE, vF int32
	var vG, vH, vI, vJ, nS, vK, vL, vM, WQ, nT, WR, hh, vN, vO, WS, WT int32
	var WU, vP, cB, vQ, WV, nU, WW, hi, vR, vS, WX, WY, WZ, vT, dH, vU int32
	var nV, et, dI, fX, b3, W0, vV, W1, vW, W2, W3, eu, vX, vY, vZ, hj int32
	var W4, W5, nW, nX, v0, v1, v2, v3, fY, hk, v4, v5, W6, v6, aZ, v7 int32
	var v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, W7, wl, W8 int32
	var wm, W9, Xa, b4, wn, wo, Xb, Xc, ks, wp, nY, wq, wr, ws, wt, wu int32
	var Xd, wv, Xe, ww, Xf, Xg, a0, wx, Xh, wy, Xi, wz, Xj, Xk, fZ, Xl int32
	var Xm, kt, wA, wB, wC, wD, wE, wF, wG, wH, Xn, wI, Xo, wJ, Xp, Xq int32
	var aD, Xr, wK, Xs, Xt, Xu, Xv, hl, nZ, wL, wM, Xw, wN, Xx, Xy, Xz int32
	var XA, XB, wO, XC, wP, XD, hm, wQ, wR, XE, wS, ku, wT, wU, XF, wV int32
	var XG, wW, XH, XI, b5, wX, wY, wZ, XJ, XK, kv, w0, n0, w1, w2, w3 int32
	var w4, w5, XL, w6, XM, w7, XN, XO, b6, w8, w9, xa, XP, XQ, kw, xb int32
	var n1, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, dX, xo, xp int32
	var xq, xr, xs, xt, xu, xv, xw, cC, xx, xy, xz, xA, xB, xC, xD, xE int32
	var xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, aN, aF, n2, xR int32
	var xS, xT, xU, aG, xV, xW, xX, xY, xZ, ev, ew, ex, x0, x1, x2, hn int32
	var kx, c, x3, x4, XR, x5, XS, x6, XT, XU, C, ar, x7, x8, n3, a1 int32
	var a2, x9, XV, XW, ya, n4, XX, yb, yc, XY, XZ, X0, X1, X2, X3, X4 int32
	var X5, yd, ye, X6, b7, yf, yg, X7, X8, dY, yh, yi, n5, ky, f0, X9 int32
	var Ya, f1, yj, yk, n6, ey, yl, ym, yn, yo, yp, yq, f2, yr, ys, yt int32
	var a7, yu, D, b8, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, ez, yv, yw, yx, yy, yz, yA, yB, f3, a8, Yb, Yc, dZ int32
	var yC, yD, yE, f4, b9, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP int32
	var yQ, yR, yS, Yd, Ye, f5, yT, yU, yV, d0, ca, yW, yX, yY, yZ, om int32
	var on, aH, Yf, Yg, Yh, y0, oo, y1, y2, y3, y4, Yi, Yj, Yk, Yl, Ym int32
	var Yn, y5, op, y6, Yo, ho, Yp, kz, oq, y7, d1, y8, at, y9, za, zb int32
	var zc, zd, ze, hp, A, au, zf, zg, Yq, zh, Yr, zi, Ys, Yt, dJ, kA int32
	var zj, Yu, or, Yv, hq, zk, zl, Yw, Yx, Yy, zm, eA, zn, zo, zp, zq int32
	var zr, zs, Yz, zt, YA, zu, YB, YC, d2, os, ot, zv, YD, ou, YE, hr int32
	var zw, zx, YF, YG, YH, zy, eB, zz, zA, zB, zC, zD, zE, YI, zF, YJ int32
	var zG, YK, YL, cD, hs, zH, zI, kB, zJ, YM, YN, zK, zL, YO, zM, YP int32
	var zN, YQ, YR, cE, zO, zP, kC, zQ, YS, YT, zR, zS, YU, ov, zT, YV int32
	var YW, ht, zU, zV, YX, ow, zW, YY, YZ, hu, zX, zY, Y0, zZ, Y1, z0 int32
	var Y2, Y3, eC, z1, z2, z3, Y4, z4, Y5, z5, Y6, Y7, f6, av, z6, z7 int32
	var z8, z9, E, F, Y8, Aa, Y9, Ab, Za, Zb, d3, ox, oy, Ac, Zc, oz int32
	var Zd, hv, Ad, Ae, Ze, Zf, Zg, Af, eD, Ag, Ah, cb, Ai, Aj, Ak, Al int32
	var Zh, kD, Zi, kE, Zj, Zk, cF, oA, Am, An, kF, Ao, Zl, Zm, cc, Zn int32
	var Zo, f7, Ap, Aq, Ar, As, Zp, oB, At, Zq, Zr, hw, Au, Av, Aw, G int32
	var Zs, Ax, Zt, Ay, Zu, Zv, dK, kG, Az, AA, Zw, oC, AB, Zx, Zy, cd int32
	var AC, AD, Zz, AE, ZA, oD, ZB, hx, AF, AG, ZC, ZD, ZE, AH, dL, ZF int32
	var AI, ZG, AJ, ZH, ZI, dM, AK, AL, ZJ, ZK, oE, oF, AM, AN, AO, AP int32
	var hy, f8, AQ, AR, ZL, ZM, d4, AS, AT, AU, AV, f9, AW, AX, AY, ZN int32
	var oG, ZO, hz, AZ, A0, ZP, ZQ, ZR, A1, dN, ZS, A2, ZT, A3, ZU, ZV int32
	var aR, A4, A5, A6, A7, oH, ZW, oI, ZX, A8, A9, ZY, ZZ, eE, Z0, Z1 int32
	var kH, cG, Ba, Bb, Bc, oJ, cH, cI, Z2, oK, Bd, Z3, Z4, Be, Bf, Bg int32
	var ga, d5, cJ, eF, Bh, Bi, Bj, Bk, Z5, Bl, oL, oM, Z6, Z7, Bm, Z8 int32
	var Z9, aaa, aab, Bn, Bo, gb, Bp, Bq, Br, Bs, Bt, hA, Bu, Bv, Bw, Bx int32
	var By, Bz, aac, oN, aad, hB, BA, BB, aae, aaf, aag, BC, hC, BD, BE, y int32
	var H, aah, BF, aai, BG, aaj, aak, d6, oO, BH, aal, oP, aam, hD, BI, BJ int32
	var aan, aao, aap, BK, eG, BL, BM, ce, BN, BO, BP, BQ, BR, BS, aaq, oQ int32
	var aar, hE, BT, BU, aas, aat, aau, BV, cf, BW, BX, cg, BY, aav, BZ, B0 int32
	var oR, kI, B1, cK, B2, B3, hF, B4, B5, aaw, B6, aax, B7, aay, aaz, d7 int32
	var oS, oT, B8, aaA, oU, aaB, hG, B9, Ca, aaC, aaD, aaE, Cb, eH, Cc, Cd int32
	var cL, Ce, Cf, Cg, Ch, Ci, Cj, aaF, oV, aaG, hH, Ck, Cl, aaH, aaI, aaJ int32
	var Cm, ch, Cn, Co, cM, Cp, aaK, Cq, Cr, oW, kJ, Cs, cN, Ct, Cu, hI int32
	var Cv, Cw, aaL, Cx, aaM, Cy, aaN, aaO, d8, oX, oY, Cz, aaP, oZ, aaQ, hJ int32
	var CA, CB, aaR, aaS, aaT, CC, eI, CD, CE, ci, CF, CG, CH, CI, CJ, CK int32
	var aaU, o0, aaV, hK, CL, CM, aaW, aaX, aaY, CN, cj, CO, CP, cO, CQ, aaZ int32
	var CR, CS, o1, kK, CT, cP, CU, CV, hL, CW, CX, o2, w, aa0, CY, aa1 int32
	var CZ, aa2, aa3, cQ, C0, C1, C2, C3, ck, C4, aa4, C5, C6, o3, kL, C7 int32
	var I, C8, C9, hM, Da, Db, aa5, Dc, aa6, Dd, aa7, aa8, cR, aS, De, Df int32
	var Dg, cl, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du int32
	var eJ, Dv, aa9, Dw, Dx, o4, kM, Dy, J, Dz, DA, hN, DB, DC, DD, DE int32
	var aba, abb, aI, DF, DG, kN, a9, DH, abc, abd, DI, DJ, kO, DK, abe, DL int32
	var o5, DM, DN, hO, abf, abg, abh, abi, o6, DO, DP, abj, abk, abl, kP, DQ int32
	var o7, DR, DS, o8, DT, hP, hQ, DU, DV, ba, kQ, bb, DW, DX, abm, o9 int32
	var eK, hR, DY, abn, abo, eL, DZ, D0, D1, D2, D3, aA, aw, D4, D5, D6 int32
	var D7, D8, abp, pa, abq, hS, D9, Ea, abr, abs, abt, Eb, dO, abu, Ec, abv int32
	var Ed, abw, abx, aJ, Ee, d9, Ef, Eg, Eh, aby, pb, abz, hT, Ei, Ej, abA int32
	var abB, abC, Ek, bc, El, abD, pc, abE, hU, Em, En, abF, abG, abH, Eo, cm int32
	var abI, Ep, abJ, Eq, abK, abL, cn, hV, dP, abM, Er, abN, Es, abO, abP, cS int32
	var ea, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, eb, abQ, EC, abR, ED, abS int32
	var abT, dQ, ec, abU, EE, abV, EF, abW, abX, ed, ee, EG, dR, EH, ef, abY int32
	var EI, abZ, EJ, ab0, ab1, eM, EK, eg, EL, EM, gc, ab2, EN, ab3, EO, ab4 int32
	var ab5, eN, dS, ab6, EP, ab7, EQ, ab8, ab9, gd, eh, ER, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, aca, acb, pd, pe, E0, E1, E2, E3, hW, ge, E4, E5 int32
	var acc, acd, eO, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi int32
	var Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, ei, Fw, Fx int32
	var ace, Fy, acf, Fz, acg, ach, co, FA, FB, aci, acj, kR, FC, pf, FD, FE int32
	var FF, FG, FH, ack, FI, acl, FJ, acm, acn, cp, FK, FL, aco, acp, kS, FM int32
	var pg, FN, FO, FP, FQ, FR, acq, FS, acr, FT, acs, act, cq, FU, FV, acu int32
	var acv, kT, FW, ph, FX, FY, FZ, F0, F1, acw, F2, acx, F3, acy, acz, a3 int32
	var F4, acA, F5, acB, F6, acC, acD, gf, aB, acE, acF, kU, F7, F8, F9, Ga int32
	var Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq int32
	var Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG int32
	var GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW int32
	var GX, GY, GZ, G2, G3, G4, G6, G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf int32
	var Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, ej, ek, Hp, Hq, Hr, kV, Hs int32
	var Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI int32
	var HJ, HK, HL, HM, HN, pi, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX int32
	var HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, cr, el, em, dT, ID, IE, IF int32
	var IG, IH, II, IJ, IK, IL, IM, IN, IO, IP, IQ, IR, IS, IT, IU, IV int32
	var IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, ax, I8, I9, Ja int32
	var acG, Jb, Jc, acH, acI, acJ, cs, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl int32
	var Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB int32
	var JC, JD, eP, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ int32
	var JR, JS, JT, JU, JV, JW, JX, JY, JZ, J0, J1, J2, J3, J4, J5, J6 int32
	var J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, Kq, bd, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB int32
	var KC, KD, cT, ct, cu, be, bf, pj, pk, cv, pl, pm, pn, po, pp, pq int32
	var pr, ps, pt, pu, pv, pw, px, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, eQ, as, ib, ic, id, cw, cU, KE, KF, KG, KH, KI int32
	var dU, cx, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, eR, KV, KW, KX, aC int32
	var KY, KZ, K0, K1, a4, K2, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc int32
	var Ld, Le, Lf, Lg, Lh, Li, eS, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, bg, p1, p2, bh, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr int32
	var Ls, Lt, Lu, Lv, Lw, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd int32
	var qe, qf, qg, qh, eT, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH int32
	var LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX int32
	var LY, LZ, L0, L3, L7, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk int32
	var Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA int32
	var MB, cy, MC, MD, ME, MF, cz, kW, kX, kY, bi, ie, ig, bj, MG, MH int32
	var MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, qi, qj, qk, ql int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, eU, MU, MV, MW, MX int32
	var MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd int32
	var Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt int32
	var Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ int32
	var NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ int32
	var N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, eV, Oa, Ob, Oc, Od, Oe int32
	var Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou int32
	var Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK int32
	var OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0 int32
	var O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, kZ, k0 int32
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, eW, Pf int32
	var Pg, Ph, Pi, Pj, gY, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, lf, Pk, Pl, Pm, Pn, Po, Pp, Pq int32
	var Pr, Ps, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC, PD, PE, PF, PG int32
	var PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW int32
	var PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, qx, qy, qz, qA, qB, qC int32
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS int32
	var qT, qU, qV, qW, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi int32
	var Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, qX, Qy, Qz, QA, QB int32
	var QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR int32
	var QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7 int32
	var Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn int32
	var Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, lI int32
	var RD, RE, RF, RG, RH, RI, RJ, RK, RL, RM, RN, RO, RP, RQ, RR, RS int32
	var RT, RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8 int32
	var R9, Sa, Sb, Sc, Sd, Se, Sf, bk, bl, bm, aT, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, Sg int32
	var Sh, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, Si, Sj, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, Sk, Sl, iU, fg, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var fh, fi, fj, fk, fl, fm, fn, fo, jm, Sm, Sn, So, Sp, Sq, Sr, Ss int32
	var St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, mP, SE, SF, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, SG, SH, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, SI int32
	var SJ, SK, SL, SM, SN, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX, SY int32
	var SZ, S0, S1, S2, S3, S4, S5, S6, S7, S8, S9, Ta, Tb, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, Tc int32
	var Td, jP, Te, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, Tf, Tg, Th, Ti, Tj, Tk, Tl, Tm int32
	var Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, TC int32
	var TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS int32
	var TT, TU, TV, TW int32
	var acK, acL, TX, TY, acM, acN, TZ, T1, acO, acP, T2, r1, T3 int64
	var acQ, acR float64
	_, _, _ = abi, abl, acJ
	T4 = m.G0
	b = T4 - 144
	m.G0 = b
	T5 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[217])))
	T6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(T6)+72))
	if r3 == 0 {
		goto eZ
	}
	T7 = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, l0, r2)
	a = m.M
	aU = T7
e0:
	t = 0
	if aU != 0 {
		goto e1
	}
	ak = 0
	K = b
	L = ak
	N = t
	O = 2137
	P = ak
	Q = ak
	R = ak
	S = ak
	T = ak
	U = ak
	V = ak
	W = ak
	X = ak
	Y = ak
	Z = ak
	aa = ak
	ab = ak
	ac = ak
	ad = ak
	ae = ak
	af = ak
	ag = ak
	ah = ak
	ai = ak
	aj = ak
a:
	Tc = m.G1
	Fn11252(m, Tc+62580, O, Tc+2891)
	a = m.M
	Td = K
	jP = L
	Te = N
	jQ = P
	jR = Q
	jS = R
	jT = S
	jU = T
	jV = U
	jW = V
	jX = W
	jY = X
	jZ = Y
	j0 = Z
	j1 = aa
	j2 = ab
	j3 = ac
	j4 = ad
	j5 = ae
	j6 = af
	j7 = ag
	j8 = ah
	j9 = ai
	ka = aj
e2:
	if ka == 0 {
		goto A
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < Tf {
		goto A
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = Tg
	if Tg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
A:
	if j9 == 0 {
		goto B
	}
	Th = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < Th {
		goto B
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = Ti
	if Ti != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
B:
	if j8 == 0 {
		goto C
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Tj {
		goto C
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = Tk
	if Tk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
C:
	if j7 == 0 {
		goto D
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Tl {
		goto D
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Tm
	if Tm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
D:
	if j6 == 0 {
		goto E
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < Tn {
		goto E
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = To
	if To != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
E:
	if j5 == 0 {
		goto F
	}
	Tp = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Tp {
		goto F
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Tq
	if Tq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
F:
	if j4 == 0 {
		goto G
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Tr {
		goto G
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = Ts
	if Ts != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
G:
	if j3 == 0 {
		goto H
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < Tt {
		goto H
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = Tu
	if Tu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
H:
	if j2 == 0 {
		goto I
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < Tv {
		goto I
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Tw
	if Tw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
I:
	if j1 == 0 {
		goto J
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Tx {
		goto J
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = Ty
	if Ty != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
J:
	if j0 == 0 {
		goto K
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Tz {
		goto K
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = TA
	if TA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
K:
	if jZ == 0 {
		goto L
	}
	TB = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < TB {
		goto L
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = TC
	if TC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
L:
	if jY == 0 {
		goto M
	}
	TD = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < TD {
		goto M
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = TE
	if TE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
M:
	if jX == 0 {
		goto N
	}
	TF = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < TF {
		goto N
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = TG
	if TG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
N:
	if jW == 0 {
		goto O
	}
	TH = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < TH {
		goto O
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = TI
	if TI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
O:
	if jV == 0 {
		goto P
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < TJ {
		goto P
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = TK
	if TK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
P:
	if jU == 0 {
		goto Q
	}
	TL = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < TL {
		goto Q
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = TM
	if TM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
Q:
	if jT == 0 {
		goto R
	}
	TN = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < TN {
		goto R
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = TO
	if TO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
R:
	if jS == 0 {
		goto S
	}
	TP = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < TP {
		goto S
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = TQ
	if TQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
S:
	if jR == 0 {
		goto T
	}
	TR = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < TR {
		goto T
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = TS
	if TS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
T:
	if jP == 0 {
		goto U
	}
	TT = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < TT {
		goto U
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = TU
	if TU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
U:
	if jQ == 0 {
		goto V
	}
	TV = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < TV {
		goto V
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = TW
	if TW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
V:
	m.G0 = Td + 144
	return Te
eZ:
	T8 = m.Env.PyObject_GetAttr(m, l0, r2)
	a = m.M
	aU = T8
	goto e0
e1:
	r4 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	T9 = m.G12
	if r4 == T9 {
		goto e3
	}
	Ua = m.G29
	if r4 != Ua {
		goto e4
	}
e3:
	r5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if r5 <= 1073741823 {
		goto e5
	}
	gZ = 0
	kf = 0
	B = aU
W:
	sc = b + 52
	kg = b + 48 | 4
	aL = 0
	dz = kf
	h = aL
	d = aL
	e = aL
	f = aL
	g = aL
	l = aL
	n = aL
	i = aL
	j = aL
	k = aL
	o = aL
	p = aL
	q = aL
	r = aL
	s = aL
X:
	if gZ != 0 {
		goto e6
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ue = m.G12
	sd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if Ud != Ue {
		goto e7
	}
	if sd <= dz {
		goto r
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(Uf+dz<<2)))
	se = *(*int32)(unsafe.Add(a, uint32(nj)))
	if se < 1073741824 {
		sg = se
		nl = nj
		goto bh
	}
	nm = nj
bi:
	kx = dz + 1
	c = nm
e8:
	if s == 0 {
		goto Y
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x3 {
		goto Y
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = x4
	if x4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	XR = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[218])))
	XS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(XS)+72))
	if x6 == 0 {
		goto e9
	}
	XT = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, c, x5)
	a = m.M
	C = XT
fa:
	if C != 0 {
		goto fb
	}
	ar = 0
	cV = b
	cW = ar
	cX = ar
	cY = t
	cZ = 2138
	c0 = ar
	c1 = ar
	c2 = ar
	c3 = ar
	c4 = ar
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = c
	dk = B
	dl = ar
	dm = ar
	dn = ar
	do = ar
	dp = ar
	dq = ar
	dr = ar
	ds = ar
	dt = ar
	du = ar
	dv = ar
	dw = ar
	dx = ar
	dy = ar
e:
	Si = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Si {
		ih = cV
		ii = cW
		ij = cX
		ik = cY
		il = cZ
		im = c0
		in = c1
		io = c2
		ip = c3
		iq = c4
		ir = c5
		is = c6
		it = c7
		iu = c8
		iv = c9
		iw = da
		ix = db
		iy = dc
		iz = dd
		iA = de
		iB = df
		iC = dg
		iD = dh
		iE = di
		iF = dj
		iG = dl
		iH = dm
		iI = dn
		iJ = do
		iK = dp
		iL = dq
		iM = dr
		iN = ds
		iO = dt
		iP = du
		iQ = dv
		iR = dw
		iS = dx
		iT = dy
		goto Z
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Sj
	if Sj != 0 {
		ih = cV
		ii = cW
		ij = cX
		ik = cY
		il = cZ
		im = c0
		in = c1
		io = c2
		ip = c3
		iq = c4
		ir = c5
		is = c6
		it = c7
		iu = c8
		iv = c9
		iw = da
		ix = db
		iy = dc
		iz = dd
		iA = de
		iB = df
		iC = dg
		iD = dh
		iE = di
		iF = dj
		iG = dl
		iH = dm
		iI = dn
		iJ = do
		iK = dp
		iL = dq
		iM = dr
		iN = ds
		iO = dt
		iP = du
		iQ = dv
		iR = dw
		iS = dx
		iT = dy
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	ih = cV
	ii = cW
	ij = cX
	ik = cY
	il = cZ
	im = c0
	in = c1
	io = c2
	ip = c3
	iq = c4
	ir = c5
	is = c6
	it = c7
	iu = c8
	iv = c9
	iw = da
	ix = db
	iy = dc
	iz = dd
	iA = de
	iB = df
	iC = dg
	iD = dh
	iE = di
	iF = dj
	iG = dl
	iH = dm
	iI = dn
	iJ = do
	iK = dp
	iL = dq
	iM = dr
	iN = ds
	iO = dt
	iP = du
	iQ = dv
	iR = dw
	iS = dx
	iT = dy
Z:
	if ii == 0 {
		iU = ih
		fg = ij
		iV = ik
		iW = il
		iX = im
		iY = in
		iZ = io
		i0 = ip
		i1 = iq
		i2 = ir
		i3 = is
		i4 = it
		i5 = iu
		i6 = iv
		i7 = iw
		i8 = ix
		i9 = iy
		ja = iz
		jb = iA
		jc = iB
		jd = iC
		je = iD
		jf = iE
		jg = iF
		jh = iG
		ji = iH
		jj = iI
		jk = iJ
		jl = iK
		fh = iL
		fi = iM
		fj = iN
		fk = iO
		fl = iP
		fm = iQ
		fn = iR
		fo = iS
		jm = iT
		goto aa
	}
	lJ = ih
	lK = ii
	lL = ij
	lM = ik
	lN = il
	lO = im
	lP = in
	lQ = io
	lR = ip
	lS = iq
	lT = ir
	lU = is
	lV = it
	lW = iu
	lX = iv
	lY = iw
	lZ = ix
	l1 = iy
	l2 = iz
	l3 = iA
	l4 = iB
	l5 = iC
	l6 = iD
	l7 = iE
	l8 = iF
	l9 = iG
	ma = iH
	mb = iI
	mc = iJ
	md = iK
	me = iL
	mf = iM
	mg = iN
	mh = iO
	mi = iP
	mj = iQ
	mk = iR
	ml = iS
	mm = iT
fc:
	Sk = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Sk {
		iU = lJ
		fg = lL
		iV = lM
		iW = lN
		iX = lO
		iY = lP
		iZ = lQ
		i0 = lR
		i1 = lS
		i2 = lT
		i3 = lU
		i4 = lV
		i5 = lW
		i6 = lX
		i7 = lY
		i8 = lZ
		i9 = l1
		ja = l2
		jb = l3
		jc = l4
		jd = l5
		je = l6
		jf = l7
		jg = l8
		jh = l9
		ji = ma
		jj = mb
		jk = mc
		jl = md
		fh = me
		fi = mf
		fj = mg
		fk = mh
		fl = mi
		fm = mj
		fn = mk
		fo = ml
		jm = mm
		goto aa
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Sl
	if Sl != 0 {
		iU = lJ
		fg = lL
		iV = lM
		iW = lN
		iX = lO
		iY = lP
		iZ = lQ
		i0 = lR
		i1 = lS
		i2 = lT
		i3 = lU
		i4 = lV
		i5 = lW
		i6 = lX
		i7 = lY
		i8 = lZ
		i9 = l1
		ja = l2
		jb = l3
		jc = l4
		jd = l5
		je = l6
		jf = l7
		jg = l8
		jh = l9
		ji = ma
		jj = mb
		jk = mc
		jl = md
		fh = me
		fi = mf
		fj = mg
		fk = mh
		fl = mi
		fm = mj
		fn = mk
		fo = ml
		jm = mm
		goto aa
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
	iU = lJ
	fg = lL
	iV = lM
	iW = lN
	iX = lO
	iY = lP
	iZ = lQ
	i0 = lR
	i1 = lS
	i2 = lT
	i3 = lU
	i4 = lV
	i5 = lW
	i6 = lX
	i7 = lY
	i8 = lZ
	i9 = l1
	ja = l2
	jb = l3
	jc = l4
	jd = l5
	je = l6
	jf = l7
	jg = l8
	jh = l9
	ji = ma
	jj = mb
	jk = mc
	jl = md
	fh = me
	fi = mf
	fj = mg
	fk = mh
	fl = mi
	fm = mj
	fn = mk
	fo = ml
	jm = mm
aa:
	if fg == 0 {
		goto ab
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Sm {
		goto ab
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Sn
	if Sn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
ab:
	if fo == 0 {
		goto ac
	}
	So = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < So {
		goto ac
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Sp
	if Sp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ac:
	if fn == 0 {
		goto ad
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Sq {
		goto ad
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Sr
	if Sr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ad:
	if fm == 0 {
		goto ae
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Ss {
		goto ae
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = St
	if St != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ae:
	if fl == 0 {
		goto af
	}
	Su = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Su {
		goto af
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Sv
	if Sv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
af:
	if fk == 0 {
		goto ag
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Sw {
		goto ag
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Sx
	if Sx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ag:
	if fj == 0 {
		goto ah
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Sy {
		goto ah
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Sz
	if Sz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ah:
	if fi == 0 {
		goto ai
	}
	SA = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < SA {
		goto ai
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = SB
	if SB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ai:
	if fh == 0 {
		goto aj
	}
	SC = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < SC {
		goto aj
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = SD
	if SD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aj:
	if jl == 0 {
		jn = iU
		jo = iV
		jp = iW
		jq = iX
		jr = iY
		js = iZ
		jt = i0
		ju = i1
		jv = i2
		jw = i3
		jx = i4
		jy = i5
		jz = i6
		jA = i7
		jB = i8
		jC = i9
		jD = ja
		jE = jb
		jF = jc
		jG = jd
		jH = je
		jI = jf
		jJ = jg
		jK = jh
		jL = ji
		jM = jj
		jN = jk
		jO = jm
		goto ak
	}
	mn = iU
	mo = iV
	mp = iW
	mq = iX
	mr = iY
	ms = iZ
	mt = i0
	mu = i1
	mv = i2
	mw = i3
	mx = i4
	my = i5
	mz = i6
	mA = i7
	mB = i8
	mC = i9
	mD = ja
	mE = jb
	mF = jc
	mG = jd
	mH = je
	mI = jf
	mJ = jg
	mK = jh
	mL = ji
	mM = jj
	mN = jk
	mO = jl
	mP = jm
fd:
	SE = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < SE {
		jn = mn
		jo = mo
		jp = mp
		jq = mq
		jr = mr
		js = ms
		jt = mt
		ju = mu
		jv = mv
		jw = mw
		jx = mx
		jy = my
		jz = mz
		jA = mA
		jB = mB
		jC = mC
		jD = mD
		jE = mE
		jF = mF
		jG = mG
		jH = mH
		jI = mI
		jJ = mJ
		jK = mK
		jL = mL
		jM = mM
		jN = mN
		jO = mP
		goto ak
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = SF
	if SF != 0 {
		jn = mn
		jo = mo
		jp = mp
		jq = mq
		jr = mr
		js = ms
		jt = mt
		ju = mu
		jv = mv
		jw = mw
		jx = mx
		jy = my
		jz = mz
		jA = mA
		jB = mB
		jC = mC
		jD = mD
		jE = mE
		jF = mF
		jG = mG
		jH = mH
		jI = mI
		jJ = mJ
		jK = mK
		jL = mL
		jM = mM
		jN = mN
		jO = mP
		goto ak
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	jn = mn
	jo = mo
	jp = mp
	jq = mq
	jr = mr
	js = ms
	jt = mt
	ju = mu
	jv = mv
	jw = mw
	jx = mx
	jy = my
	jz = mz
	jA = mA
	jB = mB
	jC = mC
	jD = mD
	jE = mE
	jF = mF
	jG = mG
	jH = mH
	jI = mI
	jJ = mJ
	jK = mK
	jL = mL
	jM = mM
	jN = mN
	jO = mP
ak:
	if jN == 0 {
		fp = jn
		fq = jo
		fr = jp
		fs = jq
		ft = jr
		fu = js
		fv = jt
		fw = ju
		fx = jv
		fy = jw
		fz = jx
		fA = jy
		fB = jz
		fC = jA
		fD = jB
		fE = jC
		fF = jD
		fG = jE
		fH = jF
		fI = jG
		fJ = jH
		fK = jI
		fL = jJ
		fM = jK
		fN = jL
		fO = jM
		fP = jO
		goto al
	}
	mQ = jn
	mR = jo
	mS = jp
	mT = jq
	mU = jr
	mV = js
	mW = jt
	mX = ju
	mY = jv
	mZ = jw
	m0 = jx
	m1 = jy
	m2 = jz
	m3 = jA
	m4 = jB
	m5 = jC
	m6 = jD
	m7 = jE
	m8 = jF
	m9 = jG
	na = jH
	nb = jI
	nc = jJ
	nd = jK
	ne = jL
	nf = jM
	ng = jN
	nh = jO
fe:
	SG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < SG {
		fp = mQ
		fq = mR
		fr = mS
		fs = mT
		ft = mU
		fu = mV
		fv = mW
		fw = mX
		fx = mY
		fy = mZ
		fz = m0
		fA = m1
		fB = m2
		fC = m3
		fD = m4
		fE = m5
		fF = m6
		fG = m7
		fH = m8
		fI = m9
		fJ = na
		fK = nb
		fL = nc
		fM = nd
		fN = ne
		fO = nf
		fP = nh
		goto al
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = SH
	if SH != 0 {
		fp = mQ
		fq = mR
		fr = mS
		fs = mT
		ft = mU
		fu = mV
		fv = mW
		fw = mX
		fx = mY
		fy = mZ
		fz = m0
		fA = m1
		fB = m2
		fC = m3
		fD = m4
		fE = m5
		fF = m6
		fG = m7
		fH = m8
		fI = m9
		fJ = na
		fK = nb
		fL = nc
		fM = nd
		fN = ne
		fO = nf
		fP = nh
		goto al
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
	fp = mQ
	fq = mR
	fr = mS
	fs = mT
	ft = mU
	fu = mV
	fv = mW
	fw = mX
	fx = mY
	fy = mZ
	fz = m0
	fA = m1
	fB = m2
	fC = m3
	fD = m4
	fE = m5
	fF = m6
	fG = m7
	fH = m8
	fI = m9
	fJ = na
	fK = nb
	fL = nc
	fM = nd
	fN = ne
	fO = nf
	fP = nh
al:
	if fO == 0 {
		goto am
	}
	SI = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < SI {
		goto am
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = SJ
	if SJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
am:
	if fN == 0 {
		rC = fp
		rD = fq
		rE = fr
		rF = fs
		rG = ft
		rH = fu
		rI = fv
		rJ = fw
		rK = fx
		rL = fy
		rM = fz
		rN = fA
		rO = fB
		rP = fC
		rQ = fD
		rR = fE
		rS = fF
		rT = fG
		rU = fH
		rV = fI
		rW = fJ
		rX = fK
		rY = fL
		rZ = fM
		r0 = fP
		goto bj
	}
	SK = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < SK {
		rC = fp
		rD = fq
		rE = fr
		rF = fs
		rG = ft
		rH = fu
		rI = fv
		rJ = fw
		rK = fx
		rL = fy
		rM = fz
		rN = fA
		rO = fB
		rP = fC
		rQ = fD
		rR = fE
		rS = fF
		rT = fG
		rU = fH
		rV = fI
		rW = fJ
		rX = fK
		rY = fL
		rZ = fM
		r0 = fP
		goto bj
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = SL
	if SL != 0 {
		K = fp
		L = fM
		N = fq
		O = fr
		P = fs
		Q = fP
		R = ft
		S = fu
		T = fv
		U = fw
		V = fx
		W = fy
		X = fz
		Y = fA
		Z = fB
		aa = fC
		ab = fD
		ac = fE
		ad = fF
		ae = fG
		af = fH
		ag = fI
		ah = fJ
		ai = fK
		aj = fL
		goto a
	}
	SM = fp
	SN = fq
	SO = fr
	SP = fs
	SQ = ft
	SR = fu
	SS = fv
	ST = fw
	SU = fx
	SV = fy
	SW = fz
	SX = fA
	SY = fB
	SZ = fC
	S0 = fD
	S1 = fE
	S2 = fF
	S3 = fG
	S4 = fH
	S5 = fI
	S6 = fJ
	S7 = fK
	S8 = fL
	S9 = fM
	Ta = fN
	Tb = fP
ff:
	m.Env.X_Py_Dealloc(m, Ta)
	a = m.M
	rC = SM
	rD = SN
	rE = SO
	rF = SP
	rG = SQ
	rH = SR
	rI = SS
	rJ = ST
	rK = SU
	rL = SV
	rM = SW
	rN = SX
	rO = SY
	rP = SZ
	rQ = S0
	rR = S1
	rS = S2
	rT = S3
	rU = S4
	rV = S5
	rW = S6
	rX = S7
	rY = S8
	rZ = S9
	r0 = Tb
bj:
	K = rC
	L = rZ
	N = rD
	O = rE
	P = rF
	Q = r0
	R = rG
	S = rH
	T = rI
	U = rJ
	V = rK
	W = rL
	X = rM
	Y = rN
	Z = rO
	aa = rP
	ab = rQ
	ac = rR
	ad = rS
	ae = rT
	af = rU
	ag = rV
	ah = rW
	ai = rX
	aj = rY
	goto a
bk:
	rB = 0
	if rn == rB {
		ih = qY
		ii = qZ
		ij = q0
		ik = q1
		il = q2
		im = q3
		in = q4
		io = q5
		ip = q6
		iq = q7
		ir = q8
		is = q9
		it = ra
		iu = rb
		iv = rc
		iw = rd
		ix = re
		iy = rf
		iz = rg
		iA = rh
		iB = ri
		iC = rj
		iD = rk
		iE = rl
		iF = rm
		iG = ro
		iH = rB
		iI = rp
		iJ = rq
		iK = rr
		iL = rs
		iM = rt
		iN = ru
		iO = rv
		iP = rw
		iQ = rx
		iR = ry
		iS = rz
		iT = rA
		goto Z
	}
	cV = qY
	cW = qZ
	cX = q0
	cY = q1
	cZ = q2
	c0 = q3
	c1 = q4
	c2 = q5
	c3 = q6
	c4 = q7
	c5 = q8
	c6 = q9
	c7 = ra
	c8 = rb
	c9 = rc
	da = rd
	db = re
	dc = rf
	dd = rg
	de = rh
	df = ri
	dg = rj
	dh = rk
	di = rl
	dj = rm
	dk = rn
	dl = ro
	dm = rB
	dn = rp
	do = rq
	dp = rr
	dq = rs
	dr = rt
	ds = ru
	dt = rv
	du = rw
	dv = rx
	dw = ry
	dx = rz
	dy = rA
	goto e
b:
	Sg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Sg {
		goto bl
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Sh
	if Sh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bl:
	qY = bk
	qZ = bl
	q0 = bm
	q1 = bn
	q2 = bo
	q3 = bp
	q4 = br
	q5 = bs
	q6 = bt
	q7 = bu
	q8 = bv
	q9 = bw
	ra = bx
	rb = by
	rc = bz
	rd = bA
	re = bB
	rf = bC
	rg = bD
	rh = bE
	ri = bF
	rj = bG
	rk = bH
	rl = bK
	rm = bJ
	rn = bI
	ro = bL
	rp = bM
	rq = bN
	rr = bO
	rs = bP
	rt = bQ
	ru = bR
	rv = bS
	rw = bT
	rx = bU
	ry = bV
	rz = bW
	rA = bq
	goto bk
bm:
	Sf = 0
	bk = RD
	bl = RE
	bm = RF
	aT = RG
	bn = RH
	bo = RI
	bp = RJ
	bq = RK
	br = RL
	bs = RM
	bt = RN
	bu = RO
	bv = RP
	bw = RQ
	bx = RR
	by = RS
	bz = RT
	bA = RU
	bB = RV
	bC = RW
	bD = RX
	bE = RY
	bF = RZ
	bG = R0
	bH = R1
	bI = R2
	bJ = R3
	bK = R4
	bL = R5
	bM = Sf
	bN = Sf
	bO = R6
	bP = R7
	bQ = R8
	bR = R9
	bS = Sa
	bT = Sb
	bU = Sc
	bV = Sd
	bW = Se
	goto b
bn:
	lI = 0
	RD = Q5
	RE = Q6
	RF = Q7
	RG = Q8
	RH = Q9
	RI = Ra
	RJ = Rb
	RK = Rc
	RL = Rd
	RM = Re
	RN = Rf
	RO = Rg
	RP = Rh
	RQ = Ri
	RR = Rj
	RS = Rk
	RT = Rl
	RU = Rm
	RV = Rn
	RW = Ro
	RX = Rp
	RY = Rq
	RZ = Rr
	R0 = Rs
	R1 = Rt
	R2 = Ru
	R3 = Rv
	R4 = Rw
	R5 = Rx
	R6 = lI
	R7 = lI
	R8 = lI
	R9 = lI
	Sa = Ry
	Sb = Rz
	Sc = RA
	Sd = RB
	Se = RC
	goto bm
bo:
	Q5 = Qy
	Q6 = Qz
	Q7 = QA
	Q8 = QB
	Q9 = QC
	Ra = QD
	Rb = QE
	Rc = QF
	Rd = QG
	Re = QH
	Rf = QI
	Rg = QJ
	Rh = QK
	Ri = QL
	Rj = QM
	Rk = QN
	Rl = QO
	Rm = QP
	Rn = QQ
	Ro = QR
	Rp = QS
	Rq = QT
	Rr = QU
	Rs = QV
	Rt = QW
	Ru = QX
	Rv = QY
	Rw = QZ
	Rx = Q0
	Ry = 0
	Rz = Q1
	RA = Q2
	RB = Q3
	RC = Q4
	goto bn
s:
	qX = 0
	Qy = b
	Qz = lg
	QA = lh
	QB = li
	QC = t
	QD = lj
	QE = lk
	QF = ll
	QG = lm
	QH = ln
	QI = lo
	QJ = lp
	QK = lq
	QL = lr
	QM = ls
	QN = lt
	QO = lu
	QP = lv
	QQ = lw
	QR = lx
	QS = ly
	QT = lz
	QU = lA
	QV = lB
	QW = lC
	QX = lD
	QY = lE
	QZ = lF
	Q0 = lG
	Q1 = qX
	Q2 = qX
	Q3 = qX
	Q4 = lH
	goto bo
bp:
	lg = P7
	lh = P8
	li = P9
	lj = Qa
	lk = Qb
	ll = Qc
	lm = Qd
	ln = Qe
	lo = Qf
	lp = Qg
	lq = Qh
	lr = Qi
	ls = Qj
	lt = Qk
	lu = Ql
	lv = Qm
	lw = Qn
	lx = Qo
	ly = Qp
	lz = Qq
	lA = Qr
	lB = Qs
	lC = Qt
	lD = Qu
	lE = Qv
	lF = Qw
	lG = Qx
	lH = 0
	goto s
an:
	P7 = qx
	P8 = 0
	P9 = qy
	Qa = qz
	Qb = qA
	Qc = qB
	Qd = qC
	Qe = qD
	Qf = qE
	Qg = qF
	Qh = qG
	Qi = qH
	Qj = qI
	Qk = qJ
	Ql = qK
	Qm = qL
	Qn = qM
	Qo = qN
	Qp = qO
	Qq = qP
	Qr = qQ
	Qs = qR
	Qt = qS
	Qu = qT
	Qv = qU
	Qw = qV
	Qx = qW
	goto bp
bq:
	qx = 0
	qy = PI
	qz = PJ
	qA = PK
	qB = PL
	qC = PM
	qD = PN
	qE = PO
	qF = PP
	qG = PQ
	qH = PR
	qI = PS
	qJ = PT
	qK = PU
	qL = PV
	qM = PW
	qN = PX
	qO = PY
	qP = PZ
	qQ = P0
	qR = P1
	qS = P2
	qT = P3
	qU = P4
	qV = P5
	qW = P6
	goto an
br:
	PH = 0
	PI = Pk
	PJ = Pl
	PK = PH
	PL = Pm
	PM = Pn
	PN = Po
	PO = Pp
	PP = Pq
	PQ = Pr
	PR = Ps
	PS = Pt
	PT = Pu
	PU = Pv
	PV = Pw
	PW = Px
	PX = Py
	PY = Pz
	PZ = PA
	P0 = PB
	P1 = PC
	P2 = PD
	P3 = PE
	P4 = PF
	P5 = PG
	P6 = PH
	goto bq
f:
	lf = 0
	Pk = eX
	Pl = eY
	Pm = lf
	Pn = lf
	Po = lf
	Pp = lf
	Pq = eZ
	Pr = e0
	Ps = e1
	Pt = e2
	Pu = e3
	Pv = e4
	Pw = e5
	Px = e6
	Py = e7
	Pz = e8
	PA = e9
	PB = fa
	PC = fb
	PD = fc
	PE = fd
	PF = fe
	PG = ff
	goto br
bs:
	gY = 0
	qx = Pf
	qy = Pg
	qz = Ph
	qA = gY
	qB = gY
	qC = gY
	qD = gY
	qE = gY
	qF = Pi
	qG = h
	qH = d
	qI = e
	qJ = f
	qK = g
	qL = l
	qM = n
	qN = i
	qO = j
	qP = k
	qQ = o
	qR = p
	qS = Pj
	qT = B
	qU = c
	qV = C
	qW = gY
	goto an
t:
	eW = 0
	P7 = eW
	P8 = kZ
	P9 = k0
	Qa = k1
	Qb = eW
	Qc = eW
	Qd = eW
	Qe = eW
	Qf = eW
	Qg = k2
	Qh = h
	Qi = k3
	Qj = k4
	Qk = k5
	Ql = k6
	Qm = k7
	Qn = k8
	Qo = k9
	Qp = la
	Qq = lb
	Qr = lc
	Qs = ld
	Qt = le
	Qu = B
	Qv = c
	Qw = C
	Qx = eW
	goto bp
bt:
	cV = b
	cW = OH
	cX = OI
	cY = t
	cZ = OJ
	c0 = OK
	c1 = OL
	c2 = OM
	c3 = ON
	c4 = OO
	c5 = h
	c6 = OP
	c7 = OQ
	c8 = OR
	c9 = OS
	da = OT
	db = OU
	dc = OV
	dd = OW
	de = OX
	df = OY
	dg = OZ
	dh = O0
	di = C
	dj = c
	dk = B
	dl = O1
	dm = O2
	dn = O3
	do = O4
	dp = O5
	dq = O6
	dr = O7
	ds = O8
	dt = O9
	du = Pa
	dv = Pb
	dw = Pc
	dx = Pd
	dy = Pe
	goto e
bu:
	OH = Oa
	OI = Ob
	OJ = Oc
	OK = Od
	OL = Oe
	OM = Of
	ON = Og
	OO = Oh
	OP = Oi
	OQ = Oj
	OR = Ok
	OS = Ol
	OT = Om
	OU = On
	OV = Oo
	OW = Op
	OX = Oq
	OY = Or
	OZ = Os
	O0 = D
	O1 = Ot
	O2 = Ou
	O3 = Ov
	O4 = Ow
	O5 = Ox
	O6 = Oy
	O7 = Oz
	O8 = OA
	O9 = OB
	Pa = OC
	Pb = OD
	Pc = OE
	Pd = OF
	Pe = OG
	goto bt
bv:
	eV = 0
	Oa = NV
	Ob = NW
	Oc = NX
	Od = eV
	Oe = eV
	Of = eV
	Og = eV
	Oh = eV
	Oi = d
	Oj = e
	Ok = f
	Ol = g
	Om = l
	On = n
	Oo = i
	Op = j
	Oq = k
	Or = o
	Os = p
	Ot = eV
	Ou = NY
	Ov = NZ
	Ow = N0
	Ox = N1
	Oy = N2
	Oz = N3
	OA = N4
	OB = N5
	OC = N6
	OD = N7
	OE = N8
	OF = N9
	OG = eV
	goto bu
bw:
	Oa = Np
	Ob = Nq
	Oc = Nr
	Od = Ns
	Oe = Nt
	Of = Nu
	Og = Nv
	Oh = Nw
	Oi = Nx
	Oj = Ny
	Ok = Nz
	Ol = NA
	Om = NB
	On = NC
	Oo = ND
	Op = NE
	Oq = NF
	Or = NG
	Os = at
	Ot = NH
	Ou = NI
	Ov = NJ
	Ow = NK
	Ox = NL
	Oy = NM
	Oz = NN
	OA = NO
	OB = NP
	OC = NQ
	OD = NR
	OE = NS
	OF = NT
	OG = NU
	goto bu
bx:
	Np = MU
	Nq = MV
	Nr = MW
	Ns = MX
	Nt = MY
	Nu = MZ
	Nv = M0
	Nw = M1
	Nx = M2
	Ny = M3
	Nz = M4
	NA = M5
	NB = M6
	NC = M7
	ND = M8
	NE = M9
	NF = Na
	NG = A
	NH = Nb
	NI = Nc
	NJ = Nd
	NK = Ne
	NL = Nf
	NM = Ng
	NN = Nh
	NO = Ni
	NP = Nj
	NQ = Nk
	NR = Nl
	NS = Nm
	NT = Nn
	NU = No
	goto bw
ao:
	eU = 0
	MU = qi
	MV = qj
	MW = qk
	MX = eU
	MY = eU
	MZ = eU
	M0 = eU
	M1 = eU
	M2 = d
	M3 = e
	M4 = f
	M5 = g
	M6 = l
	M7 = n
	M8 = i
	M9 = j
	Na = k
	Nb = eU
	Nc = ql
	Nd = qm
	Ne = qn
	Nf = qo
	Ng = qp
	Nh = qq
	Ni = qr
	Nj = qs
	Nk = qt
	Nl = qu
	Nm = qv
	Nn = qw
	No = eU
	goto bx
by:
	qi = 0
	qj = MG
	qk = MH
	ql = MI
	qm = MJ
	qn = MK
	qo = ML
	qp = MM
	qq = MN
	qr = MO
	qs = MP
	qt = MQ
	qu = MR
	qv = MS
	qw = MT
	goto ao
m:
	bj = 0
	MG = bj
	MH = ie
	MI = ig
	MJ = bj
	MK = bj
	ML = bj
	MM = bj
	MN = bj
	MO = bj
	MP = bj
	MQ = bj
	MR = bj
	MS = bj
	MT = bj
	goto by
u:
	bi = 0
	qi = kW
	qj = bi
	qk = kX
	ql = kY
	qm = bi
	qn = bi
	qo = bi
	qp = bi
	qq = bi
	qr = bi
	qs = bi
	qt = bi
	qu = bi
	qv = bi
	qw = bi
	goto ao
bz:
	cz = 0
	qi = MC
	qj = MD
	qk = ME
	ql = MF
	qm = cz
	qn = cz
	qo = cz
	qp = cz
	qq = cz
	qr = cz
	qs = cz
	qt = cz
	qu = cz
	qv = cz
	qw = cz
	goto ao
bA:
	cy = 0
	MG = d2
	MH = ot
	MI = os
	MJ = cy
	MK = cy
	ML = cy
	MM = cy
	MN = cy
	MO = cy
	MP = cy
	MQ = cy
	MR = cy
	MS = cy
	MT = cy
	goto by
bB:
	MU = L0
	MV = L3
	MW = L7
	MX = Ma
	MY = Mb
	MZ = Mc
	M0 = Md
	M1 = Me
	M2 = Mf
	M3 = Mg
	M4 = Mh
	M5 = Mi
	M6 = Mj
	M7 = Mk
	M8 = Ml
	M9 = Mm
	Na = MB
	Nb = Mn
	Nc = Mo
	Nd = Mp
	Ne = Mq
	Nf = Mr
	Ng = Ms
	Nh = Mt
	Ni = Mu
	Nj = Mv
	Nk = Mw
	Nl = Mx
	Nm = My
	Nn = Mz
	No = MA
	goto bx
bC:
	L0 = Lx
	L3 = Ly
	L7 = Lz
	Ma = LA
	Mb = LB
	Mc = LC
	Md = LD
	Me = LE
	Mf = LF
	Mg = LG
	Mh = LH
	Mi = LI
	Mj = LJ
	Mk = LK
	Ml = LL
	Mm = F
	Mn = LM
	Mo = LN
	Mp = LO
	Mq = LP
	Mr = LQ
	Ms = LR
	Mt = LS
	Mu = LT
	Mv = LU
	Mw = LV
	Mx = LW
	My = LX
	Mz = LY
	MA = LZ
	MB = E
	goto bB
ap:
	eT = 0
	Lx = p3
	Ly = p4
	Lz = p5
	LA = eT
	LB = eT
	LC = eT
	LD = eT
	LE = eT
	LF = d
	LG = e
	LH = f
	LI = g
	LJ = l
	LK = n
	LL = i
	LM = eT
	LN = p6
	LO = p7
	LP = p8
	LQ = p9
	LR = qa
	LS = qb
	LT = qc
	LU = qd
	LV = qe
	LW = qf
	LX = qg
	LY = qh
	LZ = eT
	goto bC
bD:
	p3 = 0
	p4 = Lj
	p5 = Lk
	p6 = Ll
	p7 = Lm
	p8 = Ln
	p9 = Lo
	qa = Lp
	qb = Lq
	qc = Lr
	qd = Ls
	qe = Lt
	qf = Lu
	qg = Lv
	qh = Lw
	goto ap
aq:
	bh = 0
	Lj = bh
	Lk = p1
	Ll = p2
	Lm = bh
	Ln = bh
	Lo = bh
	Lp = bh
	Lq = bh
	Lr = bh
	Ls = bh
	Lt = bh
	Lu = bh
	Lv = bh
	Lw = bh
	goto bD
bE:
	bg = 0
	p3 = d3
	p4 = bg
	p5 = oy
	p6 = ox
	p7 = bg
	p8 = bg
	p9 = bg
	qa = bg
	qb = bg
	qc = bg
	qd = bg
	qe = bg
	qf = bg
	qg = bg
	qh = bg
	goto ap
g:
	Lx = gw
	Ly = gx
	Lz = gy
	LA = gz
	LB = gA
	LC = gB
	LD = gC
	LE = gD
	LF = gE
	LG = gF
	LH = gG
	LI = gH
	LJ = gI
	LK = gJ
	LL = G
	LM = gK
	LN = gL
	LO = gM
	LP = gN
	LQ = gO
	LR = gP
	LS = gQ
	LT = gR
	LU = gS
	LV = gT
	LW = gU
	LX = gV
	LY = gW
	LZ = gX
	goto bC
bF:
	eS = 0
	gw = K2
	gx = K3
	gy = K4
	gz = eS
	gA = eS
	gB = eS
	gC = eS
	gD = eS
	gE = d
	gF = e
	gG = f
	gH = g
	gI = K5
	gJ = K6
	gK = eS
	gL = K7
	gM = K8
	gN = K9
	gO = La
	gP = Lb
	gQ = Lc
	gR = Ld
	gS = Le
	gT = Lf
	gU = Lg
	gV = Lh
	gW = Li
	gX = eS
	goto g
bG:
	a4 = 0
	K2 = a4
	K3 = a4
	K4 = KY
	K5 = KZ
	K6 = K0
	K7 = K1
	K8 = a4
	K9 = a4
	La = a4
	Lb = a4
	Lc = a4
	Ld = a4
	Le = a4
	Lf = a4
	Lg = a4
	Lh = a4
	Li = a4
	goto bF
bH:
	aC = 0
	gw = aC
	gx = aC
	gy = KV
	gz = aC
	gA = aC
	gB = aC
	gC = aC
	gD = aC
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = dK
	gK = aC
	gL = KW
	gM = KX
	gN = aC
	gO = aC
	gP = aC
	gQ = aC
	gR = aC
	gS = aC
	gT = aC
	gU = aC
	gV = aC
	gW = aC
	gX = aC
	goto g
bI:
	KV = 2162
	KW = kG
	KX = 0
	goto bH
ar:
	eR = 0
	gw = pM
	gx = pN
	gy = pO
	gz = eR
	gA = eR
	gB = eR
	gC = eR
	gD = eR
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = d4
	gK = eR
	gL = pP
	gM = pQ
	gN = pR
	gO = pS
	gP = pT
	gQ = pU
	gR = pV
	gS = pW
	gT = pX
	gU = pY
	gV = pZ
	gW = p0
	gX = eR
	goto g
as:
	pM = 0
	pN = py
	pO = pz
	pP = pA
	pQ = pB
	pR = pC
	pS = pD
	pT = pE
	pU = pF
	pV = pG
	pW = pH
	pX = pI
	pY = pJ
	pZ = pK
	p0 = pL
	goto ar
bJ:
	py = 0
	pz = KJ
	pA = KK
	pB = f9
	pC = KL
	pD = KM
	pE = KN
	pF = KO
	pG = KP
	pH = KQ
	pI = KR
	pJ = KS
	pK = KT
	pL = KU
	goto as
bK:
	cx = 0
	KJ = 2163
	KK = cx
	KL = cx
	KM = cx
	KN = cx
	KO = cx
	KP = cx
	KQ = cx
	KR = cx
	KS = cx
	KT = cx
	KU = cx
	goto bJ
bL:
	dU = 0
	py = KE
	pz = KF
	pA = KG
	pB = KH
	pC = KI
	pD = dU
	pE = dU
	pF = dU
	pG = dU
	pH = dU
	pI = dU
	pJ = dU
	pK = dU
	pL = dU
	goto as
bM:
	cU = 0
	KJ = 2164
	KK = cU
	KL = cU
	KM = cU
	KN = cU
	KO = cU
	KP = cU
	KQ = cU
	KR = cU
	KS = cU
	KT = cU
	KU = aR
	goto bJ
n:
	cw = 0
	pM = ib
	pN = cw
	pO = ic
	pP = cw
	pQ = id
	pR = cw
	pS = cw
	pT = cw
	pU = cw
	pV = cw
	pW = cw
	pX = cw
	pY = cw
	pZ = cw
	p0 = aR
	goto ar
bN:
	ib = kH
	ic = 2165
	id = f9
	goto n
bO:
	as = 0
	gw = as
	gx = as
	gy = 2167
	gz = as
	gA = as
	gB = as
	gC = as
	gD = as
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = hA
	gK = as
	gL = as
	gM = as
	gN = as
	gO = as
	gP = as
	gQ = as
	gR = as
	gS = as
	gT = as
	gU = as
	gV = as
	gW = as
	gX = as
	goto g
h:
	eQ = 0
	gw = gg
	gx = gh
	gy = gi
	gz = eQ
	gA = eQ
	gB = eQ
	gC = eQ
	gD = eQ
	gE = d
	gF = e
	gG = f
	gH = g
	gI = y
	gJ = H
	gK = eQ
	gL = gj
	gM = gk
	gN = gl
	gO = gm
	gP = gn
	gQ = gp
	gR = gq
	gS = gr
	gT = gs
	gU = gt
	gV = gu
	gW = gv
	gX = eQ
	goto g
o:
	gg = 0
	gh = hX
	gi = hY
	gj = hZ
	gk = h0
	gl = h1
	gm = h2
	gn = h3
	gp = h4
	gq = h5
	gr = h6
	gs = h7
	gt = h8
	gu = h9
	gv = ia
	goto h
at:
	hX = 0
	hY = pl
	hZ = pm
	h0 = pn
	h1 = po
	h2 = pp
	h3 = pq
	h4 = pr
	h5 = ps
	h6 = pt
	h7 = pu
	h8 = pv
	h9 = pw
	ia = px
	goto o
au:
	cv = 0
	pl = pj
	pm = pk
	pn = cv
	po = cv
	pp = cv
	pq = cv
	pr = cv
	ps = cv
	pt = cv
	pu = cv
	pv = cv
	pw = cv
	px = cv
	goto at
bP:
	bf = 0
	gg = d6
	gh = bf
	gi = oO
	gj = kG
	gk = bf
	gl = bf
	gm = bf
	gn = bf
	gp = bf
	gq = bf
	gr = bf
	gs = bf
	gt = bf
	gu = bf
	gv = bf
	goto h
bQ:
	be = 0
	hX = y
	hY = 2170
	hZ = be
	h0 = be
	h1 = be
	h2 = be
	h3 = be
	h4 = be
	h5 = be
	h6 = be
	h7 = be
	h8 = be
	h9 = be
	ia = be
	goto o
bR:
	cu = 0
	hX = d7
	hY = oT
	hZ = oS
	h0 = cu
	h1 = cu
	h2 = cu
	h3 = cu
	h4 = cu
	h5 = cu
	h6 = cu
	h7 = cu
	h8 = cu
	h9 = cu
	ia = cu
	goto o
bS:
	ct = 0
	pl = 2172
	pm = ct
	pn = ct
	po = ct
	pp = ct
	pq = ct
	pr = ct
	ps = ct
	pt = ct
	pu = ct
	pv = ct
	pw = ct
	px = y
	goto at
bT:
	cT = 0
	pl = oY
	pm = oX
	pn = cT
	po = cT
	pp = cT
	pq = cT
	pr = cT
	ps = cT
	pt = cT
	pu = cT
	pv = cT
	pw = cT
	px = d8
	goto at
bU:
	gg = y
	gh = 0
	gi = Kr
	gj = Ks
	gk = Kt
	gl = Ku
	gm = Kv
	gn = Kw
	gp = Kx
	gq = Ky
	gr = Kz
	gs = KA
	gt = KB
	gu = KC
	gv = KD
	goto h
bV:
	bd = 0
	Kr = 2174
	Ks = bd
	Kt = bd
	Ku = bd
	Kv = bd
	Kw = bd
	Kx = bd
	Ky = bd
	Kz = bd
	KA = bd
	KB = bd
	KC = bd
	KD = bd
	goto bU
bW:
	gw = J2
	gx = J3
	gy = J4
	gz = J5
	gA = J6
	gB = J7
	gC = J8
	gD = J9
	gE = Ka
	gF = Kb
	gG = Kc
	gH = I
	gI = w
	gJ = H
	gK = Kd
	gL = Ke
	gM = Kf
	gN = Kg
	gO = Kh
	gP = Ki
	gQ = Kj
	gR = Kk
	gS = Kl
	gT = Km
	gU = Kn
	gV = Ko
	gW = Kp
	gX = Kq
	goto g
bX:
	J2 = JE
	J3 = JF
	J4 = JG
	J5 = JH
	J6 = JI
	J7 = JJ
	J8 = JK
	J9 = JL
	Ka = JM
	Kb = JN
	Kc = J
	Kd = JO
	Ke = JP
	Kf = JQ
	Kg = JR
	Kh = JS
	Ki = JT
	Kj = JU
	Kk = JV
	Kl = JW
	Km = JX
	Kn = JY
	Ko = JZ
	Kp = J0
	Kq = J1
	goto bW
bY:
	eP = 0
	JE = Jq
	JF = Jr
	JG = 2178
	JH = eP
	JI = eP
	JJ = eP
	JK = eP
	JL = eP
	JM = d
	JN = e
	JO = eP
	JP = Js
	JQ = Jt
	JR = Ju
	JS = Jv
	JT = Jw
	JU = Jx
	JV = Jy
	JW = Jz
	JX = JA
	JY = JB
	JZ = JC
	J0 = JD
	J1 = eP
	goto bX
bZ:
	Jq = 0
	Jr = Jd
	Js = Je
	Jt = Jf
	Ju = Jg
	Jv = Jh
	Jw = Ji
	Jx = Jj
	Jy = Jk
	Jz = Jl
	JA = Jm
	JB = Jn
	JC = Jo
	JD = Jp
	goto bY
b0:
	I9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < I9 {
		goto b1
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ja
	if Ja != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b1:
	acG = Fn11413(m)
	a = m.M
	if acG != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I8
	Jb = m.G1
	if eK != 0 {
		goto fh
	}
	Jc = 21592
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Jb + Jc
	acH = m.G35
	acI = *(*int32)(unsafe.Add(a, uint32(acH)))
	acJ = m.Env.PyErr_Format(m, acI, Jb+44210, b+32)
	a = m.M
fg:
	cs = 0
	Jd = eK
	Je = 0
	Jf = cs
	Jg = cs
	Jh = cs
	Ji = cs
	Jj = cs
	Jk = cs
	Jl = cs
	Jm = cs
	Jn = cs
	Jo = cs
	Jp = cs
	goto bZ
b2:
	ax = 0
	JE = ax
	JF = ax
	JG = 2179
	JH = ax
	JI = ax
	JJ = ax
	JK = ax
	JL = ax
	JM = aA
	JN = aw
	JO = ax
	JP = kN
	JQ = ax
	JR = ax
	JS = ax
	JT = ax
	JU = ax
	JV = ax
	JW = ax
	JX = ax
	JY = ax
	JZ = ax
	J0 = ax
	J1 = ax
	goto bX
b3:
	eX = aJ
	eY = 2179
	eZ = 0
	e0 = h
	e1 = aA
	e2 = aw
	e3 = J
	e4 = I
	e5 = w
	e6 = H
	e7 = G
	e8 = F
	e9 = E
	fa = A
	fb = at
	fc = D
	fd = B
	fe = c
	ff = C
	goto f
b4:
	kZ = bc
	k0 = aJ
	k1 = 2180
	k2 = 0
	k3 = aA
	k4 = aw
	k5 = J
	k6 = I
	k7 = w
	k8 = H
	k9 = G
	la = F
	lb = E
	lc = A
	ld = at
	le = D
	goto t
b5:
	I7 = 0
	bk = b
	bl = IW
	bm = bc
	aT = aJ
	bn = t
	bo = 2184
	bp = IX
	bq = IY
	br = IZ
	bs = I0
	bt = I1
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = I2
	bM = I7
	bN = I7
	bO = I3
	bP = I4
	bQ = I5
	bR = ed
	bS = dQ
	bT = cS
	bU = cn
	bV = cm
	bW = I6
	goto b
b6:
	IW = IM
	IX = IN
	IY = IO
	IZ = IP
	I0 = IQ
	I1 = IR
	I2 = IS
	I3 = 0
	I4 = IT
	I5 = IU
	I6 = IV
	goto b5
b7:
	IM = ID
	IN = IE
	IO = IF
	IP = IG
	IQ = IH
	IR = II
	IS = IJ
	IT = 0
	IU = IK
	IV = IL
	goto b6
b8:
	dT = 0
	ID = dT
	IE = dT
	IF = dT
	IG = dT
	IH = dT
	II = dT
	IJ = dT
	IK = dT
	IL = dT
	goto b7
b9:
	em = 0
	ID = em
	IE = em
	IF = em
	IG = em
	IH = em
	II = em
	IJ = em
	IK = dR
	IL = em
	goto b7
ca:
	el = 0
	IM = el
	IN = el
	IO = el
	IP = el
	IQ = el
	IR = el
	IS = el
	IT = ef
	IU = dR
	IV = el
	goto b6
cb:
	cr = 0
	qY = b
	qZ = Id
	q0 = Ie
	q1 = t
	q2 = If
	q3 = Ig
	q4 = Ih
	q5 = Ii
	q6 = Ij
	q7 = Ik
	q8 = Il
	q9 = Im
	ra = In
	rb = Io
	rc = Ip
	rd = Iq
	re = Ir
	rf = Is
	rg = It
	rh = Iu
	ri = Iv
	rj = Iw
	rk = Ix
	rl = Iy
	rm = Iz
	rn = IA
	ro = IB
	rp = cr
	rq = cr
	rr = cr
	rs = cr
	rt = cr
	ru = cr
	rv = cr
	rw = cr
	rx = cr
	ry = cr
	rz = cr
	rA = IC
	goto bk
cc:
	Id = HO
	Ie = 0
	If = HP
	Ig = HQ
	Ih = HR
	Ii = HS
	Ij = HT
	Ik = HU
	Il = HV
	Im = HW
	In = HX
	Io = HY
	Ip = HZ
	Iq = H0
	Ir = H1
	Is = H2
	It = H3
	Iu = H4
	Iv = H5
	Iw = H6
	Ix = H7
	Iy = H8
	Iz = H9
	IA = Ia
	IB = Ib
	IC = Ic
	goto cb
cd:
	pi = 0
	HO = pi
	HP = Hs
	HQ = pi
	HR = Ht
	HS = Hu
	HT = Hv
	HU = Hw
	HV = Hx
	HW = Hy
	HX = Hz
	HY = HA
	HZ = HB
	H0 = HC
	H1 = HD
	H2 = HE
	H3 = HF
	H4 = HG
	H5 = HH
	H6 = HI
	H7 = HJ
	H8 = HK
	H9 = HL
	Ia = HM
	Ib = pi
	Ic = HN
	goto cc
ce:
	kV = 0
	Hs = Hp
	Ht = kV
	Hu = kV
	Hv = kV
	Hw = Hq
	Hx = Hr
	Hy = aA
	Hz = aw
	HA = J
	HB = I
	HC = w
	HD = H
	HE = G
	HF = F
	HG = E
	HH = A
	HI = at
	HJ = D
	HK = C
	HL = c
	HM = B
	HN = kV
	goto cd
c:
	Hp = ej
	Hq = ek
	Hr = eO
	goto ce
cf:
	PI = GY
	PJ = GZ
	PK = G2
	PL = G3
	PM = G4
	PN = G6
	PO = G7
	PP = G8
	PQ = G9
	PR = Ha
	PS = Hb
	PT = Hc
	PU = Hd
	PV = He
	PW = Hf
	PX = Hg
	PY = Hh
	PZ = Hi
	P0 = Hj
	P1 = Hk
	P2 = Hl
	P3 = 0
	P4 = Hm
	P5 = Hn
	P6 = Ho
	goto bq
cg:
	GY = GB
	GZ = GC
	G2 = 0
	G3 = GD
	G4 = GE
	G6 = GF
	G7 = GG
	G8 = GH
	G9 = GI
	Ha = GJ
	Hb = GK
	Hc = GL
	Hd = GM
	He = GN
	Hf = GO
	Hg = GP
	Hh = GQ
	Hi = GR
	Hj = GS
	Hk = GT
	Hl = GU
	Hm = GV
	Hn = GW
	Ho = GX
	goto cf
ch:
	GB = Gf
	GC = Gg
	GD = Gh
	GE = Gi
	GF = Gj
	GG = Gk
	GH = Gl
	GI = Gm
	GJ = Gn
	GK = Go
	GL = Gp
	GM = Gq
	GN = Gr
	GO = Gs
	GP = Gt
	GQ = Gu
	GR = Gv
	GS = Gw
	GT = Gx
	GU = Gy
	GV = Gz
	GW = GA
	GX = 0
	goto cg
ci:
	if 1073741823 < ni {
		gZ = kc
		kf = kd
		B = ke
		goto W
	}
	sb = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = sb
	if sb != 0 {
		gZ = kc
		kf = kd
		B = ke
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	gZ = kc
	kf = kd
	B = ke
	goto W
e4:
	r8 = 2137
	r9 = 0
	kb = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if kb != 0 {
		goto fj
	}
	ay = 0
	Gf = aU
	Gg = r8
	Gh = ay
	Gi = ay
	Gj = ay
	Gk = ay
	Gl = ay
	Gm = ay
	Gn = ay
	Go = ay
	Gp = ay
	Gq = ay
	Gr = ay
	Gs = ay
	Gt = ay
	Gu = ay
	Gv = ay
	Gw = ay
	Gx = ay
	Gy = ay
	Gz = r9
	GA = ay
	goto ch
e5:
	r6 = r5 + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = r6
	r7 = 0
	ni = r6
	kc = r7
	kd = r7
	ke = aU
	goto ci
fj:
	Ub = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(Ub)+112))
	if sa == 0 {
		aK = 0
		eX = aU
		eY = r8
		eZ = aK
		e0 = aK
		e1 = aK
		e2 = aK
		e3 = aK
		e4 = aK
		e5 = aK
		e6 = aK
		e7 = aK
		e8 = aK
		e9 = aK
		fa = aK
		fb = aK
		fc = aK
		fd = kb
		fe = r9
		ff = aK
		goto f
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(aU)))
	ni = Uc
	kc = sa
	kd = -1
	ke = kb
	goto ci
r:
	sj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sj {
		goto cj
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sk
	if sk != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cj:
	Uj = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[219])))
	Uk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(Uk)+72))
	if sm == 0 {
		goto fk
	}
	Ul = m.T0[sm].(func(*base.Module, int32, int32) int32)(m, l0, sl)
	a = m.M
	bX = Ul
fl:
	if bX != 0 {
		goto fm
	}
	ss = 0
fn:
	fQ = 0
	K = b
	L = fQ
	N = t
	O = 2192
	P = ss
	Q = fQ
	R = fQ
	S = fQ
	T = fQ
	U = fQ
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
e6:
	sh = m.T0[gZ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if sh != 0 {
		kx = dz
		c = sh
		goto e8
	}
	si = m.Env.PyErr_Occurred(m)
	a = m.M
	if si == 0 {
		goto r
	}
	Ug = m.G30
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)))
	Ui = Fn11292(m, si, Uh)
	a = m.M
	if Ui != 0 {
		goto fo
	}
	an = 0
	cV = b
	cW = an
	cX = an
	cY = t
	cZ = 2137
	c0 = an
	c1 = an
	c2 = an
	c3 = an
	c4 = an
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = B
	dl = an
	dm = an
	dn = an
	do = an
	dp = an
	dq = an
	dr = an
	ds = an
	dt = an
	du = an
	dv = an
	dw = an
	dx = an
	dy = an
	goto e
bh:
	*(*int32)(unsafe.Add(a, uint32(nl))) = sg + 1
	nm = nl
	goto bi
e7:
	if sd <= dz {
		goto r
	}
	nk = *(*int32)(unsafe.Add(a, uint32(B+16+dz<<2)))
	sf = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < sf {
		nm = nk
		goto bi
	}
	sg = sf
	nl = nk
	goto bh
fo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
fk:
	Um = m.Env.PyObject_GetAttr(m, l0, sl)
	a = m.M
	bX = Um
	goto fl
fp:
	Up = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[217])))
	Uq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Uq)+72))
	if su == 0 {
		goto fq
	}
	Ur = m.T0[su].(func(*base.Module, int32, int32) int32)(m, l0, st)
	a = m.M
	en = Ur
fr:
	if en != 0 {
		goto fs
	}
	x1 = 2194
	x2 = kh
ft:
	hn = 0
	K = b
	L = hn
	N = t
	O = x1
	P = x2
	Q = hn
	R = hn
	S = hn
	T = hn
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fm:
	sn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sn {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = sn + 1
fu:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	u = m.Env.PyObject_VectorcallMethod(m, Uo, b+48, int32(-2147483647), kh)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < so {
		goto av
	}
	nn = so + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nn
	if nn != 0 {
		sq = nn
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sp {
		goto av
	}
	sq = sp
fv:
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sr
	if sr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
av:
	if u != 0 {
		goto fp
	}
	ss = kh
	goto fn
fq:
	Us = m.Env.PyObject_GetAttr(m, l0, st)
	a = m.M
	en = Us
	goto fr
fs:
	dA = m.Env.PyObject_Size(m, en)
	a = m.M
	if dA != -1 {
		goto fw
	}
	sA = 2194
	sB = en
	sC = 0
fx:
	az = 0
	cV = b
	cW = az
	cX = az
	cY = t
	cZ = sA
	c0 = az
	c1 = az
	c2 = az
	c3 = az
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = sB
	dl = az
	dm = sC
	dn = az
	do = az
	dp = az
	dq = az
	dr = az
	ds = az
	dt = az
	du = az
	dv = az
	dw = az
	dx = az
	dy = az
	goto e
fy:
	sD = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sD {
		goto ck
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sE
	if sE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ck:
	Ux = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[221])))
	Uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(Uy)+72))
	if sG == 0 {
		goto fz
	}
	Uz = m.T0[sG].(func(*base.Module, int32, int32) int32)(m, l0, sF)
	a = m.M
	v = Uz
fA:
	sH = 0
	if v != 0 {
		goto fB
	}
	ki = 0
	K = b
	L = ki
	N = t
	O = 2196
	P = sH
	Q = ki
	R = ki
	S = ki
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fw:
	sv = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sv {
		goto cl
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sw
	if sw != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cl:
	Ut = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[221])))
	Uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(Uu)+72))
	if sy == 0 {
		goto fC
	}
	Uv = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, l0, sx)
	a = m.M
	eo = Uv
fD:
	if eo != 0 {
		goto fE
	}
	x1 = 2195
	x2 = 0
	goto ft
fC:
	Uw = m.Env.PyObject_GetAttr(m, l0, sx)
	a = m.M
	eo = Uw
	goto fD
fE:
	sz = 0
	x = Fn11450(m, u, eo, sz)
	a = m.M
	if x != 0 {
		goto fy
	}
	sA = 2195
	sB = eo
	sC = sz
	goto fx
fz:
	UA = m.Env.PyObject_GetAttr(m, l0, sF)
	a = m.M
	v = UA
	goto fA
fB:
	UB = m.G5
	sI = *(*int32)(unsafe.Add(a, uint32(UB)))
	if 1073741823 < sI {
		goto fF
	}
	UC = m.G5
	*(*int32)(unsafe.Add(a, uint32(UC))) = sI + 1
fF:
	UD = m.G5
	ep = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if ep != 0 {
		goto fG
	}
	ev = 2198
	ew = sH
	ex = UD
i:
	x0 = 0
	K = b
	L = x0
	N = t
	O = ev
	P = ew
	Q = x0
	R = ex
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fG:
	sJ = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[222])))
	no = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[223])))
	UF = *(*int32)(unsafe.Add(a, uint32(no)+12))
	g0 = m.Env.X_PyDict_GetItem_KnownHash(m, UE, no, UF)
	a = m.M
	if g0 == 0 {
		goto fH
	}
	sK = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < sK {
		eq = g0
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = sK + 1
	eq = g0
cm:
	sN = 0
	sO = Fn11478(m, ep, eq)
	a = m.M
	UL = m.G5
	if sN <= sO {
		goto fI
	}
	Pk = ep
	Pl = 2198
	Pm = sN
	Pn = UL
	Po = v
	Pp = x
	Pq = u
	Pr = h
	Ps = d
	Pt = e
	Pu = f
	Pv = g
	Pw = l
	Px = n
	Py = i
	Pz = j
	PA = k
	PB = o
	PC = p
	PD = q
	PE = eq
	PF = s
	PG = r
	goto br
cn:
	Gf = xX
	Gg = xY
	Gh = 0
	Gi = xZ
	Gj = v
	Gk = x
	Gl = u
	Gm = h
	Gn = d
	Go = e
	Gp = f
	Gq = g
	Gr = l
	Gs = n
	Gt = i
	Gu = j
	Gv = k
	Gw = o
	Gx = p
	Gy = q
	Gz = s
	GA = r
	goto ch
co:
	xX = ep
	xY = 2198
	xZ = xW
	goto cn
fH:
	sL = m.Env.PyErr_Occurred(m)
	a = m.M
	if sL == 0 {
		goto fJ
	}
	UG = m.G17
	UH = *(*int32)(unsafe.Add(a, uint32(UG)))
	UI = m.G5
	UJ = m.Env.PyErr_GivenExceptionMatches(m, sL, UH)
	a = m.M
	if UJ == 0 {
		xW = UI
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fJ:
	UK = m.G5
	sM = Fn11271(m, no)
	a = m.M
	if sM == 0 {
		xW = UK
		goto co
	}
	eq = sM
	goto cm
fI:
	sP = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sP {
		goto cp
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sQ
	if sQ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cp:
	sR = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sR {
		goto cq
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sS
	if sS != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cq:
	if sO == 0 {
		goto fK
	}
	UM = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[224])))
	sT = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < sT {
		kj = np
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = sT + 1
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[224])))
	kj = UO
fL:
	UP = m.G5
	sU = *(*int32)(unsafe.Add(a, uint32(UP)))
	if 1073741823 < sU {
		z = kj
		goto j
	}
	UQ = m.G5
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(UQ))) = sV
	if sV == 0 {
		nt = kj
		goto aw
	}
	z = kj
j:
	tf = 0
	tg = m.G5
	if z != tg {
		goto fM
	}
	hf = dA
	ao = 0
	ap = tg
	al = v
	am = x
	aq = tf
ax:
	vw = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[222])))
	nR = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[225])))
	WI = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	hg = m.Env.X_PyDict_GetItem_KnownHash(m, WH, nR, WI)
	a = m.M
	if hg == 0 {
		goto fN
	}
	vx = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < vx {
		dG = hg
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = vx + 1
	dG = hg
cr:
	WM = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[226])))
	WN = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(WN)+72))
	if vB == 0 {
		goto fO
	}
	WO = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, dG, vA)
	a = m.M
	aQ = WO
fP:
	if aQ != 0 {
		goto fQ
	}
	vC = 2223
	vD = 0
	vE = ap
	vF = al
	vG = am
	vH = aq
	vI = dG
	vJ = ao
fR:
	nS = 0
	mn = b
	mo = t
	mp = vC
	mq = vD
	mr = vE
	ms = vF
	mt = vG
	mu = u
	mv = h
	mw = d
	mx = e
	my = f
	mz = g
	mA = l
	mB = n
	mC = i
	mD = j
	mE = k
	mF = o
	mG = p
	mH = q
	mI = r
	mJ = s
	mK = vH
	mL = nS
	mM = nS
	mN = nS
	mO = vI
	mP = vJ
	goto fd
cs:
	ev = 2200
	ew = 0
	ex = xV
	goto i
ct:
	aG = 0
	cV = b
	cW = aG
	cX = aG
	cY = t
	cZ = xR
	c0 = aG
	c1 = xS
	c2 = v
	c3 = x
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = xT
	dl = aG
	dm = xU
	dn = aG
	do = aG
	dp = aG
	dq = aG
	dr = aG
	ds = aG
	dt = aG
	du = aG
	dv = aG
	dw = aG
	dx = aG
	dy = aG
	goto e
ay:
	ev = 2209
	ew = n2
	ex = z
	goto i
cu:
	xX = aM
	xY = 2210
	xZ = z
	goto cn
cv:
	aF = 0
	bk = b
	bl = aF
	bm = aF
	aT = aM
	bn = t
	bo = 2210
	bp = aF
	bq = aF
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aF
	bJ = s
	bK = r
	bL = aF
	bM = aF
	bN = bZ
	bO = aF
	bP = aF
	bQ = aF
	bR = aF
	bS = aF
	bT = aF
	bU = aF
	bV = aF
	bW = aF
	goto b
cw:
	aN = 0
	bk = b
	bl = aN
	bm = aN
	aT = aM
	bn = t
	bo = 2211
	bp = aN
	bq = aN
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aN
	bJ = s
	bK = r
	bL = aN
	bM = cA
	bN = bZ
	bO = aN
	bP = aN
	bQ = aN
	bR = aN
	bS = aN
	bT = aN
	bU = aN
	bV = aN
	bW = aN
	goto b
cx:
	K = b
	L = 0
	N = t
	O = 2215
	P = xQ
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
az:
	K = b
	L = aq
	N = t
	O = 2223
	P = 0
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
cy:
	GY = aQ
	GZ = 2223
	G2 = 0
	G3 = ao
	G4 = ap
	G6 = al
	G7 = am
	G8 = u
	G9 = h
	Ha = d
	Hb = e
	Hc = f
	Hd = g
	He = l
	Hf = n
	Hg = i
	Hh = j
	Hi = k
	Hj = o
	Hk = p
	Hl = q
	Hm = s
	Hn = r
	Ho = aq
	goto cf
cz:
	RD = b
	RE = xx
	RF = xy
	RG = xz
	RH = t
	RI = xA
	RJ = xB
	RK = xC
	RL = xD
	RM = xE
	RN = xF
	RO = u
	RP = h
	RQ = d
	RR = e
	RS = f
	RT = g
	RU = l
	RV = n
	RW = i
	RX = j
	RY = k
	RZ = o
	R0 = p
	R1 = q
	R2 = xG
	R3 = s
	R4 = r
	R5 = xH
	R6 = xI
	R7 = 0
	R8 = xJ
	R9 = xK
	Sa = xL
	Sb = xM
	Sc = xN
	Sd = xO
	Se = xP
	goto bm
cA:
	cC = 0
	xx = cC
	xy = cC
	xz = xo
	xA = xp
	xB = xq
	xC = xr
	xD = xs
	xE = xt
	xF = xu
	xG = cC
	xH = xv
	xI = xw
	xJ = cC
	xK = cC
	xL = cC
	xM = cC
	xN = cC
	xO = cC
	xP = cC
	goto cz
fQ:
	vK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vK {
		goto cB
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = vL
	if vL != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cB:
	vM = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[222])))
	nT = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[227])))
	WR = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	hh = m.Env.X_PyDict_GetItem_KnownHash(m, WQ, nT, WR)
	a = m.M
	if hh == 0 {
		goto fS
	}
	vN = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < vN {
		cB = hh
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = vN + 1
	cB = hh
cC:
	vQ = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[222])))
	nU = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[228])))
	WW = *(*int32)(unsafe.Add(a, uint32(nU)+12))
	hi = m.Env.X_PyDict_GetItem_KnownHash(m, WV, nU, WW)
	a = m.M
	if hi == 0 {
		goto fT
	}
	vR = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < vR {
		dH = hi
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = vR + 1
	dH = hi
cD:
	vU = 2224
	nV = 0
	et = m.Env.PyLong_FromSsize_t(m, hf)
	a = m.M
	if et != 0 {
		goto fU
	}
	dI = 0
	xx = dI
	xy = dI
	xz = aQ
	xA = vU
	xB = nV
	xC = ao
	xD = ap
	xE = al
	xF = am
	xG = dI
	xH = aq
	xI = cB
	xJ = dH
	xK = dI
	xL = dI
	xM = dI
	xN = dI
	xO = dI
	xP = dI
	goto cz
aw:
	Ve = m.G5
	m.Env.X_Py_Dealloc(m, Ve)
	a = m.M
	z = nt
	goto j
fK:
	sW = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[222])))
	nq = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[229])))
	US = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	g1 = m.Env.X_PyDict_GetItem_KnownHash(m, UR, nq, US)
	a = m.M
	if g1 == 0 {
		goto fV
	}
	sX = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < sX {
		er = g1
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = sX + 1
	er = g1
cE:
	s0 = 0
	s1 = Fn11462(m, v, er)
	a = m.M
	UY = m.G5
	if s0 <= s1 {
		goto fW
	}
	xR = 2200
	xS = UY
	xT = er
	xU = s0
	goto ct
fV:
	sY = m.Env.PyErr_Occurred(m)
	a = m.M
	if sY == 0 {
		goto fX
	}
	UT = m.G17
	UU = *(*int32)(unsafe.Add(a, uint32(UT)))
	UV = m.G5
	UW = m.Env.PyErr_GivenExceptionMatches(m, sY, UU)
	a = m.M
	if UW == 0 {
		xV = UV
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fX:
	UX = m.G5
	sZ = Fn11271(m, nq)
	a = m.M
	if sZ == 0 {
		xV = UX
		goto cs
	}
	er = sZ
	goto cE
fW:
	s2 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < s2 {
		goto cF
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = s3
	if s3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cF:
	if s1 == 0 {
		goto fY
	}
	UZ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[230])))
	s4 = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < s4 {
		kk = nr
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(nr))) = s4 + 1
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[230])))
	kk = U1
fZ:
	U2 = m.G5
	s5 = *(*int32)(unsafe.Add(a, uint32(U2)))
	if 1073741823 < s5 {
		z = kk
		goto j
	}
	U3 = m.G5
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(U3))) = s6
	if s6 == 0 {
		nt = kk
		goto aw
	}
	z = kk
	goto j
fY:
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[229])))
	U6 = m.G5
	fR = Fn11250(m, U5)
	a = m.M
	if fR == 0 {
		ev = 2202
		ew = 0
		ex = U6
		goto i
	}
	s7 = 0
	s8 = Fn11462(m, x, fR)
	a = m.M
	U7 = m.G5
	if !(s7 <= s8) {
		xR = 2202
		xS = U7
		xT = fR
		xU = s7
		goto ct
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < s9 {
		goto cG
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = ta
	if ta != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
cG:
	U8 = m.G5
	if s8 == 0 {
		tb = 0
		hf = dA
		ao = tb
		ap = U8
		al = v
		am = x
		aq = tb
		goto ax
	}
	U9 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[231])))
	tc = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < tc {
		kl = ns
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(ns))) = tc + 1
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[231])))
	kl = Vb
f0:
	Vc = m.G5
	td = *(*int32)(unsafe.Add(a, uint32(Vc)))
	if 1073741823 < td {
		z = kl
		goto j
	}
	Vd = m.G5
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(Vd))) = te
	if te != 0 {
		z = kl
		goto j
	}
	nt = kl
	goto aw
fM:
	Vf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Vf == 0 {
		hf = dA
		ao = 0
		ap = z
		al = v
		am = x
		aq = tf
		goto ax
	}
	Vg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[232])))
	Vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(Vh)+72))
	if ti == 0 {
		goto f1
	}
	Vi = m.T0[ti].(func(*base.Module, int32, int32) int32)(m, l0, th)
	a = m.M
	bY = Vi
f2:
	km = 0
	if bY != 0 {
		goto f3
	}
	ev = 2206
	ew = km
	ex = z
	goto i
f1:
	Vj = m.Env.PyObject_GetAttr(m, l0, th)
	a = m.M
	bY = Vj
	goto f2
f3:
	Vk = m.G23
	if bY == Vk {
		goto cH
	}
	Vl = m.G24
	if bY == Vl {
		goto cH
	}
	Vm = m.G5
	if bY != Vm {
		goto f4
	}
cH:
	Vn = m.G23
	tl = base.B2i32(bY == Vn)
f5:
	tm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tm {
		goto cI
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = tn
	if tn != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cI:
	if tl != 0 {
		goto f6
	}
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[233])))
	dB = Fn11250(m, Vp)
	a = m.M
	if dB != 0 {
		goto f7
	}
	ev = 2207
	ew = km
	ex = z
	goto i
f4:
	tj = 0
	tk = m.Env.PyObject_IsTrue(m, bY)
	a = m.M
	if tj <= tk {
		tl = tk
		goto f5
	}
	Hs = 2206
	Ht = z
	Hu = v
	Hv = x
	Hw = u
	Hx = h
	Hy = d
	Hz = e
	HA = f
	HB = g
	HC = l
	HD = n
	HE = i
	HF = j
	HG = k
	HH = o
	HI = p
	HJ = q
	HK = r
	HL = s
	HM = bY
	HN = tj
	goto cd
f6:
	tE = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[222])))
	nx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[225])))
	Vy = *(*int32)(unsafe.Add(a, uint32(nx)+12))
	g4 = m.Env.X_PyDict_GetItem_KnownHash(m, Vx, nx, Vy)
	a = m.M
	if g4 == 0 {
		goto f8
	}
	tF = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < tF {
		dC = g4
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = tF + 1
	dC = g4
cJ:
	VC = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[226])))
	VD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(VD)+72))
	if tJ == 0 {
		goto f9
	}
	VE = m.T0[tJ].(func(*base.Module, int32, int32) int32)(m, dC, tI)
	a = m.M
	aM = VE
ga:
	if aM != 0 {
		goto gb
	}
	g5 = 0
	mQ = b
	mR = t
	mS = 2209
	mT = g5
	mU = z
	mV = v
	mW = x
	mX = u
	mY = h
	mZ = d
	m0 = e
	m1 = f
	m2 = g
	m3 = l
	m4 = n
	m5 = i
	m6 = j
	m7 = k
	m8 = o
	m9 = p
	na = q
	nb = r
	nc = s
	nd = g5
	ne = g5
	nf = g5
	ng = dC
	nh = g5
	goto fe
f7:
	Vq = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[234])))
	Vr = m.G5
	if to != Vr {
		goto gc
	}
	Vs = m.G5
	Vt = m.Env.PyNumber_Add(m, z, Vs)
	a = m.M
	fS = Vt
gd:
	if fS != 0 {
		goto ge
	}
	aE = 0
	lJ = b
	lK = dB
	lL = aE
	lM = t
	lN = 2207
	lO = aE
	lP = z
	lQ = v
	lR = x
	lS = u
	lT = h
	lU = d
	lV = e
	lW = f
	lX = g
	lY = l
	lZ = n
	l1 = i
	l2 = j
	l3 = k
	l4 = o
	l5 = p
	l6 = q
	l7 = r
	l8 = s
	l9 = aE
	ma = aE
	mb = aE
	mc = aE
	md = aE
	me = aE
	mf = aE
	mg = aE
	mh = aE
	mi = aE
	mj = aE
	mk = aE
	ml = aE
	mm = aE
	goto fc
gc:
	Vu = m.Env.PyUnicode_Concat(m, z, to)
	a = m.M
	fS = Vu
	goto gd
ge:
	Vv = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	Vw = m.G28
	if Vv == Vw {
		goto gf
	}
	g2 = dB
	tt = -2147483647
	nw = 0
	tu = sc
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS
	g3 = Fn11261(m, g2, tu, tt)
	a = m.M
	Fn11230(m, nw)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < tv {
		goto cK
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = tw
	if tw != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cK:
	tx = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < tx {
		goto cL
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ty
	if ty != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
cL:
	tz = 2207
	if g3 != 0 {
		goto gh
	}
	ev = tz
	ew = 0
	ex = z
	goto i
gf:
	nu = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < tp {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(nv))) = tp + 1
gi:
	tq = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < tq {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = tq + 1
gj:
	tr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < tr {
		goto cM
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ts
	if ts != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cM:
	g2 = nu
	tt = 2
	nw = nv
	tu = b + 48
	goto gg
gh:
	kn = 0
	Fn11302(m, g3, kn, kn, kn)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(g3)))
	if !(tA <= 1073741823) {
		tB = 0
		K = b
		L = kn
		N = t
		O = tz
		P = tB
		Q = tB
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	tC = tA + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = tC
	fT = 0
	tD = 2207
	if tC != 0 {
		K = b
		L = fT
		N = t
		O = tD
		P = fT
		Q = fT
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	SM = b
	SN = t
	SO = tD
	SP = fT
	SQ = z
	SR = v
	SS = x
	ST = u
	SU = h
	SV = d
	SW = e
	SX = f
	SY = g
	SZ = l
	S0 = n
	S1 = i
	S2 = j
	S3 = k
	S4 = o
	S5 = p
	S6 = q
	S7 = r
	S8 = s
	S9 = fT
	Ta = g3
	Tb = fT
	goto ff
f8:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG == 0 {
		goto gk
	}
	Vz = m.G17
	VA = *(*int32)(unsafe.Add(a, uint32(Vz)))
	VB = m.Env.PyErr_GivenExceptionMatches(m, tG, VA)
	a = m.M
	if VB == 0 {
		n2 = km
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	tH = Fn11271(m, nx)
	a = m.M
	if tH == 0 {
		n2 = km
		goto ay
	}
	dC = tH
	goto cJ
f9:
	VF = m.Env.PyObject_GetAttr(m, dC, tI)
	a = m.M
	aM = VF
	goto ga
gb:
	tK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < tK {
		goto cN
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tL
	if tL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cN:
	tM = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[222])))
	ny = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[235])))
	VH = *(*int32)(unsafe.Add(a, uint32(ny)+12))
	g6 = m.Env.X_PyDict_GetItem_KnownHash(m, VG, ny, VH)
	a = m.M
	if g6 == 0 {
		goto gl
	}
	tN = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < tN {
		bZ = g6
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = tN + 1
	bZ = g6
cO:
	tQ = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[222])))
	nz = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[236])))
	VM = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	g7 = m.Env.X_PyDict_GetItem_KnownHash(m, VL, nz, VM)
	a = m.M
	if g7 == 0 {
		goto gm
	}
	tR = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < tR {
		cA = g7
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = tR + 1
	cA = g7
cP:
	tU = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[222])))
	nA = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[237])))
	VR = *(*int32)(unsafe.Add(a, uint32(nA)+12))
	g8 = m.Env.X_PyDict_GetItem_KnownHash(m, VQ, nA, VR)
	a = m.M
	if g8 == 0 {
		goto gn
	}
	tV = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < tV {
		aO = g8
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = tV + 1
	aO = g8
cQ:
	tY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	VV = m.G25
	VW = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[238])))
	if tY != VV {
		goto gp
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if nB&1 == 0 {
		goto gq
	}
	VX = m.Env.PyLong_FromLong(m, int32(-12))
	a = m.M
	a5 = VX
p:
	nC = 2211
	if a5 != 0 {
		goto gr
	}
	aP = 0
	bk = b
	bl = aP
	bm = aP
	aT = aM
	bn = t
	bo = nC
	bp = aP
	bq = aP
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aP
	bJ = s
	bK = r
	bL = aP
	bM = cA
	bN = bZ
	bO = aO
	bP = aP
	bQ = aP
	bR = aP
	bS = aP
	bT = aP
	bU = aP
	bV = aP
	bW = aP
	goto b
gl:
	tO = m.Env.PyErr_Occurred(m)
	a = m.M
	if tO == 0 {
		goto gs
	}
	VI = m.G17
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	VK = m.Env.PyErr_GivenExceptionMatches(m, tO, VJ)
	a = m.M
	if VK == 0 {
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gs:
	tP = Fn11271(m, ny)
	a = m.M
	if tP == 0 {
		goto cu
	}
	bZ = tP
	goto cO
gm:
	tS = m.Env.PyErr_Occurred(m)
	a = m.M
	if tS == 0 {
		goto gt
	}
	VN = m.G17
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	VP = m.Env.PyErr_GivenExceptionMatches(m, tS, VO)
	a = m.M
	if VP == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	tT = Fn11271(m, nz)
	a = m.M
	if tT == 0 {
		goto cv
	}
	cA = tT
	goto cP
gn:
	tW = m.Env.PyErr_Occurred(m)
	a = m.M
	if tW == 0 {
		goto gu
	}
	VS = m.G17
	VT = *(*int32)(unsafe.Add(a, uint32(VS)))
	VU = m.Env.PyErr_GivenExceptionMatches(m, tW, VT)
	a = m.M
	if VU == 0 {
		goto cw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gu:
	tX = Fn11271(m, nA)
	a = m.M
	if tX == 0 {
		goto cw
	}
	aO = tX
	goto cQ
gv:
	t2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if t0 != 0 {
		goto gw
	}
	t3 = t2
gx:
	V6 = m.Env.PyLong_FromLong(m, t3+-12)
	a = m.M
	a5 = V6
	goto p
gp:
	V3 = m.G22
	if tY != V3 {
		goto gy
	}
	acQ = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	V4 = m.Env.PyFloat_FromDouble(m, base.F64_add(acQ, float64(-12)))
	a = m.M
	a5 = V4
	goto p
gq:
	t0 = nB & 2
	t1 = int32(uint32(nB) >> 3)
	if t1 == 1 {
		goto gv
	}
	if t1 != 2 {
		goto gz
	}
	acK = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+16)))
	acL = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+12)))
	TX = acK<<30 | acL
	if t0 != 0 {
		goto gA
	}
	TY = TX
gB:
	VY = m.Env.PyLong_FromLongLong(m, TY+-12)
	a = m.M
	a5 = VY
	goto p
gz:
	VZ = m.G25
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+48))
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)+4))
	V2 = m.T0[V1].(func(*base.Module, int32, int32) int32)(m, aO, tZ)
	a = m.M
	a5 = V2
	goto p
gA:
	TY = 0 - TX
	goto gB
gy:
	V5 = m.Env.PyNumber_Subtract(m, aO, tZ)
	a = m.M
	a5 = V5
	goto p
gw:
	t3 = 0 - t2
	goto gx
gr:
	t4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < t4 {
		goto cR
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = t5
	if t5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cR:
	t6 = 0
	fU = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if fU == 0 {
		aV = 0
		bk = b
		bl = aV
		bm = aV
		aT = aM
		bn = t
		bo = nC
		bp = aV
		bq = t6
		br = z
		bs = v
		bt = x
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = aV
		bJ = s
		bK = r
		bL = aV
		bM = cA
		bN = bZ
		bO = aV
		bP = a5
		bQ = aV
		bR = aV
		bS = aV
		bT = aV
		bU = aV
		bV = aV
		bW = aV
		goto b
	}
	g9 = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if g9 == 0 {
		a6 = 0
		bk = b
		bl = a6
		bm = a6
		aT = aM
		bn = t
		bo = nC
		bp = a6
		bq = t6
		br = z
		bs = v
		bt = x
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = a6
		bJ = s
		bK = r
		bL = a6
		bM = cA
		bN = bZ
		bO = fU
		bP = a5
		bQ = a6
		bR = a6
		bS = a6
		bT = a6
		bU = a6
		bV = a6
		bW = a6
		goto b
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	V8 = m.G28
	if V7 == V8 {
		goto gC
	}
	fV = 0
	ha = aM
	ub = kg
	uc = -2147483637
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	aW = Fn11261(m, ha, ub, uc)
	a = m.M
	if fV == 0 {
		goto aA
	}
	ug = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ug {
		goto aA
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = uh
	if uh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
aA:
	ui = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ui {
		goto cS
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uj
	if uj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cS:
	uk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uk {
		goto cT
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ul
	if ul != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cT:
	um = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < um {
		goto cU
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = un
	if un != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cU:
	uo = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < uo {
		goto cV
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = up
	if up != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cV:
	uq = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < uq {
		goto cW
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = ur
	if ur != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cW:
	us = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < us {
		goto cX
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = ut
	if ut != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
cX:
	nF = 0
	if aW == nF {
		n2 = nF
		goto ay
	}
	V9 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[219])))
	Wa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(Wa)+72))
	if uv == 0 {
		goto gE
	}
	Wb = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, l0, uu)
	a = m.M
	b0 = Wb
gF:
	uw = 2213
	if b0 != 0 {
		goto gG
	}
	K = b
	L = 0
	N = t
	O = uw
	P = nF
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
gC:
	nD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	t7 = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < t7 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(nE))) = t7 + 1
gH:
	t8 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < t8 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(nD))) = t8 + 1
gI:
	t9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < t9 {
		goto cY
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ua
	if ua != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cY:
	fV = nE
	ha = nD
	ub = b + 48
	uc = 12
	goto gD
gE:
	Wc = m.Env.PyObject_GetAttr(m, l0, uu)
	a = m.M
	b0 = Wc
	goto gF
gG:
	ux = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ux {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ux + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	nG = 0
	ko = m.Env.PyObject_VectorcallMethod(m, We, b+48, int32(-2147483646), nG)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uy {
		goto aB
	}
	nH = uy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nH
	if nH != 0 {
		uA = nH
		goto gK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uz {
		goto aB
	}
	uA = uz
gK:
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uB
	if uB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aB:
	if ko == 0 {
		K = b
		L = 0
		N = t
		O = uw
		P = nG
		Q = aW
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < uC {
		goto cZ
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = uD
	if uD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cZ:
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[225])))
	dV = Fn11250(m, Wg)
	a = m.M
	if dV == 0 {
		xQ = nG
		goto cx
	}
	Wh = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[226])))
	Wi = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(Wi)+72))
	if uF == 0 {
		goto gL
	}
	Wj = m.T0[uF].(func(*base.Module, int32, int32) int32)(m, dV, uE)
	a = m.M
	b1 = Wj
gM:
	if b1 != 0 {
		goto gN
	}
	GB = dV
	GC = 2215
	GD = aW
	GE = z
	GF = v
	GG = x
	GH = u
	GI = h
	GJ = d
	GK = e
	GL = f
	GM = g
	GN = l
	GO = n
	GP = i
	GQ = j
	GR = k
	GS = o
	GT = p
	GU = q
	GV = s
	GW = r
	GX = 0
	goto cg
gL:
	Wk = m.Env.PyObject_GetAttr(m, dV, uE)
	a = m.M
	b1 = Wk
	goto gM
gN:
	uG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uG {
		goto c0
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = uH
	if uH != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
c0:
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[242])))
	fW = Fn11250(m, Wm)
	a = m.M
	if fW == 0 {
		uI = 0
		vC = 2216
		vD = uI
		vE = z
		vF = v
		vG = x
		vH = uI
		vI = b1
		vJ = aW
		goto fR
	}
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[243])))
	hb = Fn11250(m, Wo)
	a = m.M
	if hb == 0 {
		uJ = 0
		xo = fW
		xp = 2217
		xq = uJ
		xr = aW
		xs = z
		xt = v
		xu = x
		xv = uJ
		xw = b1
		goto cA
	}
	Wp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	Wq = m.G28
	if Wp == Wq {
		goto gO
	}
	nK = 0
	uO = kg
	uP = -2147483643
	hc = b1
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	uQ = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Wr
	Ws = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ws
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	es = Fn11261(m, hc, uO, uP)
	a = m.M
	Fn11230(m, nK)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < uR {
		goto c1
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = uS
	if uS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
c1:
	uT = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < uT {
		goto c2
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = uU
	if uU != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
c2:
	uV = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < uV {
		goto c3
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = uW
	if uW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
c3:
	nL = 0
	if es == nL {
		xQ = nL
		goto cx
	}
	Wt = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[219])))
	Wu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(Wu)+72))
	if uY == 0 {
		goto gQ
	}
	Wv = m.T0[uY].(func(*base.Module, int32, int32) int32)(m, l0, uX)
	a = m.M
	b2 = Wv
gR:
	uZ = 2218
	if b2 != 0 {
		goto gS
	}
	K = b
	L = es
	N = t
	O = uZ
	P = nL
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
gO:
	nI = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < uK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = uK + 1
gT:
	uL = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < uL {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(nI))) = uL + 1
gU:
	uM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < uM {
		goto c4
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uN
	if uN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
c4:
	nK = nJ
	uO = b + 48
	uP = 6
	hc = nI
	goto gP
gQ:
	Ww = m.Env.PyObject_GetAttr(m, l0, uX)
	a = m.M
	b2 = Ww
	goto gR
gS:
	u0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = u0 + 1
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	kp = m.Env.PyObject_VectorcallMethod(m, Wy, b+48, int32(-2147483646), int32(0))
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u1 {
		goto aC
	}
	nM = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nM
	if nM != 0 {
		u3 = nM
		goto gW
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u2 {
		goto aC
	}
	u3 = u2
gW:
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = u4
	if u4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aC:
	if kp == 0 {
		K = b
		L = es
		N = t
		O = uZ
		P = 0
		Q = aW
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < u5 {
		goto c5
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = u6
	if u6 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
c5:
	Wz = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[245])))
	u7 = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < u7 {
		dD = nN
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(nN))) = u7 + 1
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[245])))
	dD = WB
gX:
	u8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < u8 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = u8 + 1
gY:
	u9 = 0
	va = Fn11618(m, dD, x)
	a = m.M
	if !(u9 <= va) {
		aX = 0
		cV = b
		cW = aX
		cX = aX
		cY = t
		cZ = 2220
		c0 = aX
		c1 = z
		c2 = v
		c3 = x
		c4 = u
		c5 = h
		c6 = d
		c7 = e
		c8 = f
		c9 = g
		da = l
		db = n
		dc = i
		dd = j
		de = k
		df = o
		dg = p
		dh = q
		di = r
		dj = s
		dk = x
		dl = es
		dm = dD
		dn = u9
		do = aX
		dp = aX
		dq = aX
		dr = aX
		ds = aX
		dt = aX
		du = aX
		dv = aX
		dw = aX
		dx = aX
		dy = aW
		goto e
	}
	if va == 0 {
		goto gZ
	}
	vb = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vb {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = vb + 1
g0:
	WC = *(*int32)(unsafe.Add(a, uint32(x)))
	nO = WC
	kq = dD
g1:
	if 1073741823 < nO {
		dE = kq
		goto aD
	}
	ve = nO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ve
	if ve != 0 {
		dE = kq
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	dE = kq
aD:
	vf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vf {
		goto c6
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vg
	if vg != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = hd + 1
	if hd == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = hd
	if hd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aE:
	vh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < vh {
		goto c7
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = vi
	if vi != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c7:
	WD = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[245])))
	vj = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < vj {
		dF = nP
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = vj + 1
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[245])))
	dF = WF
g2:
	vk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vk {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = vk + 1
g3:
	vl = 0
	vm = Fn11618(m, dF, v)
	a = m.M
	if vl <= vm {
		goto g4
	}
	aY = 0
	cV = b
	cW = aY
	cX = aY
	cY = t
	cZ = 2221
	c0 = aY
	c1 = z
	c2 = v
	c3 = dE
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = v
	dl = es
	dm = dF
	dn = vl
	do = aY
	dp = aY
	dq = aY
	dr = aY
	ds = aY
	dt = aY
	du = aY
	dv = aY
	dw = aY
	dx = aY
	dy = aW
	goto e
gZ:
	vc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < vc {
		dE = x
		goto aD
	}
	vd = vc + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = vd
	nO = vd
	kq = x
	goto g1
g4:
	if vm == 0 {
		goto g5
	}
	vn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < vn {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = vn + 1
g6:
	WG = *(*int32)(unsafe.Add(a, uint32(v)))
	kr = dF
	nQ = WG
g7:
	if 1073741823 < nQ {
		dW = kr
		goto aF
	}
	vq = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vq
	if vq != 0 {
		dW = kr
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	dW = kr
aF:
	vr = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < vr {
		goto c8
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = vs
	if vs != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
c8:
	he = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < he {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = he + 1
	if he == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = he
	if he != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aG:
	if dA < 65535 {
		goto g8
	}
	vt = 65535
g9:
	vu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vu {
		goto c9
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vv
	if vv != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c9:
	hf = vt
	ao = aW
	ap = z
	al = dW
	am = dE
	aq = es
	goto ax
g5:
	vo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vo {
		dW = v
		goto aF
	}
	vp = vo + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = vp
	kr = v
	nQ = vp
	goto g7
g8:
	vt = dA
	goto g9
fN:
	vy = m.Env.PyErr_Occurred(m)
	a = m.M
	if vy == 0 {
		goto ha
	}
	WJ = m.G17
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)))
	WL = m.Env.PyErr_GivenExceptionMatches(m, vy, WK)
	a = m.M
	if WL == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ha:
	vz = Fn11271(m, nR)
	a = m.M
	if vz == 0 {
		goto az
	}
	dG = vz
	goto cr
fO:
	WP = m.Env.PyObject_GetAttr(m, dG, vA)
	a = m.M
	aQ = WP
	goto fP
fS:
	vO = m.Env.PyErr_Occurred(m)
	a = m.M
	if vO == 0 {
		goto hb
	}
	WS = m.G17
	WT = *(*int32)(unsafe.Add(a, uint32(WS)))
	WU = m.Env.PyErr_GivenExceptionMatches(m, vO, WT)
	a = m.M
	if WU == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	vP = Fn11271(m, nT)
	a = m.M
	if vP == 0 {
		goto cy
	}
	cB = vP
	goto cC
da:
	xo = aQ
	xp = 2223
	xq = 0
	xr = ao
	xs = ap
	xt = al
	xu = am
	xv = aq
	xw = cB
	goto cA
fT:
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS == 0 {
		goto hc
	}
	WX = m.G17
	WY = *(*int32)(unsafe.Add(a, uint32(WX)))
	WZ = m.Env.PyErr_GivenExceptionMatches(m, vS, WY)
	a = m.M
	if WZ == 0 {
		goto da
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hc:
	vT = Fn11271(m, nU)
	a = m.M
	if vT == 0 {
		goto da
	}
	dH = vT
	goto cD
fU:
	fX = m.Env.PyLong_FromSsize_t(m, hf)
	a = m.M
	if fX == 0 {
		b3 = 0
		bk = b
		bl = b3
		bm = b3
		aT = aQ
		bn = t
		bo = vU
		bp = nV
		bq = ao
		br = ap
		bs = al
		bt = am
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = b3
		bJ = s
		bK = r
		bL = aq
		bM = et
		bN = b3
		bO = cB
		bP = b3
		bQ = dH
		bR = b3
		bS = b3
		bT = b3
		bU = b3
		bV = b3
		bW = b3
		goto b
	}
	W0 = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[246])))
	W1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(W1)+72))
	if vW == 0 {
		goto hd
	}
	W2 = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, l0, vV)
	a = m.M
	eu = W2
he:
	if eu == 0 {
		goto db
	}
	vX = m.Env.PyObject_Size(m, eu)
	a = m.M
	if vX != -1 {
		goto hf
	}
	xm = eu
	xn = 0
hg:
	dX = 0
	bk = b
	bl = xm
	bm = dX
	aT = aQ
	bn = t
	bo = 2225
	bp = nV
	bq = ao
	br = ap
	bs = al
	bt = am
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = xn
	bJ = s
	bK = r
	bL = aq
	bM = et
	bN = fX
	bO = cB
	bP = dX
	bQ = dH
	bR = dX
	bS = dX
	bT = dX
	bU = dX
	bV = dX
	bW = dX
	goto b
hd:
	W3 = m.Env.PyObject_GetAttr(m, l0, vV)
	a = m.M
	eu = W3
	goto he
db:
	xl = 0
	xm = xl
	xn = xl
	goto hg
hf:
	vY = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vY {
		goto dc
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vZ
	if vZ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dc:
	hj = m.Env.PyLong_FromSsize_t(m, vX)
	a = m.M
	if hj == 0 {
		goto db
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	W5 = m.G28
	if W4 == W5 {
		goto hh
	}
	fY = 0
	hk = aQ
	v4 = -2147483639
	v5 = kg
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	W6 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v6
	aZ = Fn11261(m, hk, v5, v4)
	a = m.M
	if fY == 0 {
		goto aH
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < v7 {
		goto aH
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = v8
	if v8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
aH:
	v9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < v9 {
		goto dd
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wa
	if wa != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dd:
	wb = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < wb {
		goto de
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = wc
	if wc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
de:
	wd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wd {
		goto df
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = we
	if we != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
df:
	wf = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < wf {
		goto dg
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = wg
	if wg != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dg:
	wh = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < wh {
		goto dh
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = wi
	if wi != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dh:
	wj = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < wj {
		goto di
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = wk
	if wk != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
di:
	if aZ == 0 {
		goto az
	}
	W7 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[219])))
	W8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wm = *(*int32)(unsafe.Add(a, uint32(W8)+72))
	if wm == 0 {
		goto hj
	}
	W9 = m.T0[wm].(func(*base.Module, int32, int32) int32)(m, l0, wl)
	a = m.M
	b4 = W9
hk:
	wn = 2226
	if b4 != 0 {
		goto hl
	}
	K = b
	L = aq
	N = t
	O = wn
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hh:
	nW = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	v0 = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < v0 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(nX))) = v0 + 1
hm:
	v1 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < v1 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(nW))) = v1 + 1
hn:
	v2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < v2 {
		goto dj
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v3
	if v3 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dj:
	fY = nX
	hk = nW
	v4 = 10
	v5 = b + 48
	goto hi
hj:
	Xa = m.Env.PyObject_GetAttr(m, l0, wl)
	a = m.M
	b4 = Xa
	goto hk
hl:
	wo = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wo {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = wo + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	ks = m.Env.PyObject_VectorcallMethod(m, Xc, b+48, int32(-2147483646), int32(0))
	a = m.M
	wp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wp {
		goto aI
	}
	nY = wp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nY
	if nY != 0 {
		wr = nY
		goto hp
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wq {
		goto aI
	}
	wr = wq
hp:
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ws
	if ws != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aI:
	if ks == 0 {
		K = b
		L = aq
		N = t
		O = wn
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < wt {
		goto dk
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = wu
	if wu != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dk:
	Xd = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[219])))
	Xe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ww = *(*int32)(unsafe.Add(a, uint32(Xe)+72))
	if ww == 0 {
		goto hq
	}
	Xf = m.T0[ww].(func(*base.Module, int32, int32) int32)(m, l0, wv)
	a = m.M
	a0 = Xf
hr:
	if a0 == 0 {
		goto dl
	}
	wx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wx {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = wx + 1
hs:
	Xh = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[246])))
	Xi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wz = *(*int32)(unsafe.Add(a, uint32(Xi)+72))
	if wz == 0 {
		goto ht
	}
	Xj = m.T0[wz].(func(*base.Module, int32, int32) int32)(m, l0, wy)
	a = m.M
	fZ = Xj
hu:
	if fZ != 0 {
		goto hv
	}
	qx = a0
	qy = a0
	qz = 2227
	qA = aZ
	qB = ao
	qC = ap
	qD = al
	qE = am
	qF = u
	qG = h
	qH = d
	qI = e
	qJ = f
	qK = g
	qL = l
	qM = n
	qN = i
	qO = j
	qP = k
	qQ = o
	qR = p
	qS = q
	qT = 0
	qU = s
	qV = r
	qW = aq
	goto an
hq:
	Xg = m.Env.PyObject_GetAttr(m, l0, wv)
	a = m.M
	a0 = Xg
	goto hr
dl:
	K = b
	L = aq
	N = t
	O = 2227
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
ht:
	Xk = m.Env.PyObject_GetAttr(m, l0, wy)
	a = m.M
	fZ = Xk
	goto hu
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fZ
	Xl = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	kt = m.Env.PyObject_VectorcallMethod(m, Xm, b+48, int32(-2147483646), int32(0))
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wA {
		goto dm
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wB
	if wB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dm:
	wC = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < wC {
		goto dn
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = wD
	if wD != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
dn:
	wE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wE {
		goto do
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wF
	if wF != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
do:
	if kt == 0 {
		goto dl
	}
	wG = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < wG {
		goto dp
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = wH
	if wH != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dp:
	Xn = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[247])))
	Xo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(Xo)+72))
	if wJ == 0 {
		goto hw
	}
	Xp = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, l0, wI)
	a = m.M
	aD = Xp
hx:
	if aD != 0 {
		goto hy
	}
	K = b
	L = aq
	N = t
	O = 2228
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hw:
	Xq = m.Env.PyObject_GetAttr(m, l0, wI)
	a = m.M
	aD = Xq
	goto hx
hy:
	Xr = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[248])))
	if aD != wK {
		goto hz
	}
	ku = 1
aJ:
	wT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < wT {
		goto dq
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = wU
	if wU != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dq:
	if ku == 0 {
		goto v
	}
	XF = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[219])))
	XG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(XG)+72))
	if wW == 0 {
		goto hA
	}
	XH = m.T0[wW].(func(*base.Module, int32, int32) int32)(m, l0, wV)
	a = m.M
	b5 = XH
hB:
	wX = 2229
	if b5 != 0 {
		goto hC
	}
	K = b
	L = aq
	N = t
	O = wX
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hz:
	Xs = m.G5
	if aD == Xs {
		ku = 0
		goto aJ
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Xu = m.G11
	if Xt != Xu {
		goto hD
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if Xv != 1 {
		goto hE
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nZ = hl & 32
	wL = int32(uint32(hl)>>2) & 7
	if wL == 1 {
		goto hF
	}
	if wL != 2 {
		goto hG
	}
	if nZ == 0 {
		goto hH
	}
	if hl&64 != 0 {
		goto hI
	}
	wM = 28
hJ:
	Xw = int32(*(*uint16)(unsafe.Add(a, uint32(aD+wM))))
	hm = Xw
w:
	if hm == 97 {
		wQ = 2
		goto hK
	}
hE:
	wQ = 3
hK:
	ku = base.B2i32(2 == wQ)
	goto aJ
hD:
	wR = 0
	XE = m.Env.PyObject_RichCompare(m, aD, wK, int32(2))
	a = m.M
	wS = Fn11425(m, XE)
	a = m.M
	if wR <= wS {
		ku = wS
		goto aJ
	}
	HO = wR
	HP = 2228
	HQ = aZ
	HR = ap
	HS = al
	HT = am
	HU = u
	HV = h
	HW = d
	HX = e
	HY = f
	HZ = g
	H0 = l
	H1 = n
	H2 = i
	H3 = j
	H4 = k
	H5 = o
	H6 = p
	H7 = q
	H8 = r
	H9 = s
	Ia = aD
	Ib = aq
	Ic = ao
	goto cc
hG:
	if nZ == 0 {
		goto hL
	}
	if hl&64 != 0 {
		goto hM
	}
	wO = 28
hN:
	wP = aD + wO
hO:
	XD = *(*int32)(unsafe.Add(a, uint32(wP)))
	hm = XD
	goto w
hH:
	XA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	XB = int32(*(*uint16)(unsafe.Add(a, uint32(XA))))
	hm = XB
	goto w
hF:
	if nZ == 0 {
		goto hP
	}
	if hl&64 != 0 {
		goto hQ
	}
	wN = 28
hR:
	Xx = int32(*(*uint8)(unsafe.Add(a, uint32(aD+wN))))
	hm = Xx
	goto w
hI:
	wM = 20
	goto hJ
hP:
	Xy = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(Xy))))
	hm = Xz
	goto w
hQ:
	wN = 20
	goto hR
hL:
	XC = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	wP = XC
	goto hO
hM:
	wO = 20
	goto hN
v:
	XL = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[219])))
	XM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(XM)+72))
	if w7 == 0 {
		goto hS
	}
	XN = m.T0[w7].(func(*base.Module, int32, int32) int32)(m, l0, w6)
	a = m.M
	b6 = XN
hT:
	w8 = 2230
	if b6 != 0 {
		goto hU
	}
	K = b
	L = aq
	N = t
	O = w8
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hA:
	XI = m.Env.PyObject_GetAttr(m, l0, wV)
	a = m.M
	b5 = XI
	goto hB
hC:
	wY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < wY {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = wY + 1
hV:
	wZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wZ
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	kv = m.Env.PyObject_VectorcallMethod(m, XK, b+48, int32(-2147483647), wZ)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < w0 {
		goto aK
	}
	n0 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = n0
	if n0 != 0 {
		w2 = n0
		goto hW
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	w1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < w1 {
		goto aK
	}
	w2 = w1
hW:
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = w3
	if w3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aK:
	if kv == 0 {
		K = b
		L = aq
		N = t
		O = wX
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < w4 {
		goto v
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = w5
	if w5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	goto v
hS:
	XO = m.Env.PyObject_GetAttr(m, l0, w6)
	a = m.M
	b6 = XO
	goto hT
hU:
	w9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < w9 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = w9 + 1
hX:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xa
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	kw = m.Env.PyObject_VectorcallMethod(m, XQ, b+48, int32(-2147483647), xa)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < xb {
		goto aL
	}
	n1 = xb + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = n1
	if n1 != 0 {
		xd = n1
		goto hY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < xc {
		goto aL
	}
	xd = xc
hY:
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = xe
	if xe != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	if kw == 0 {
		K = b
		L = aq
		N = t
		O = w8
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xf {
		goto dr
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = xg
	if xg != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
dr:
	xh = m.G5
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	if 1073741823 < xi {
		xk = xh
		goto hZ
	}
	xj = m.G5
	*(*int32)(unsafe.Add(a, uint32(xj))) = xi + 1
	xk = xj
hZ:
	Td = b
	jP = aq
	Te = xk
	jQ = aZ
	jR = ao
	jS = ap
	jT = al
	jU = am
	jV = u
	jW = h
	jX = d
	jY = e
	jZ = f
	j0 = g
	j1 = l
	j2 = n
	j3 = i
	j4 = j
	j5 = k
	j6 = o
	j7 = p
	j8 = q
	j9 = r
	ka = s
	goto e2
e9:
	XU = m.Env.PyObject_GetAttr(m, c, x5)
	a = m.M
	C = XU
	goto fa
fb:
	if r == 0 {
		goto aM
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x7 {
		goto aM
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = x8
	if x8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	n3 = 0
	a1 = Fn11442(m, C, n3, n3)
	a = m.M
	if a1 != 0 {
		goto h0
	}
	a2 = 0
	n7 = a2
	n8 = a2
	n9 = 2139
	oa = n3
	ob = a2
	oc = a2
	od = a2
	oe = a2
	of = a2
	og = a2
	oh = a2
	oi = a2
	oj = a2
	ok = a2
	ol = a2
ds:
	ez = 0
	OH = n7
	OI = n8
	OJ = n9
	OK = ez
	OL = ez
	OM = ez
	ON = ez
	OO = ez
	OP = d
	OQ = e
	OR = f
	OS = g
	OT = l
	OU = n
	OV = i
	OW = j
	OX = k
	OY = o
	OZ = p
	O0 = q
	O1 = ez
	O2 = oa
	O3 = ob
	O4 = oc
	O5 = od
	O6 = oe
	O7 = of
	O8 = og
	O9 = oh
	Pa = oi
	Pb = oj
	Pc = ok
	Pd = ol
	Pe = ez
	goto bt
h1:
	yv = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < yv {
		goto dt
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = yw
	if yw != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dt:
	yx = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < yx {
		goto du
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = yy
	if yy != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
du:
	if q == 0 {
		goto aN
	}
	yz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < yz {
		goto aN
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = yA
	if yA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	yB = 0
	f3 = Fn11442(m, C, 3, yB)
	a = m.M
	if f3 != 0 {
		goto h2
	}
	a8 = 0
	yF = a8
	yG = 2140
	yH = yB
	yI = a8
	yJ = a8
	yK = a8
	yL = a8
	yM = a8
	yN = a8
	yO = a8
	yP = a8
	yQ = a8
	yR = a8
	yS = a8
h3:
	NV = 0
	NW = yF
	NX = yG
	NY = yH
	NZ = yI
	N0 = yJ
	N1 = yK
	N2 = yL
	N3 = yM
	N4 = yN
	N5 = yO
	N6 = yP
	N7 = yQ
	N8 = yR
	N9 = yS
	goto bv
h0:
	x9 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	XV = m.G25
	XW = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[251])))
	if x9 != XV {
		goto h4
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if n4&1 == 0 {
		goto h5
	}
	XX = m.Env.PyLong_FromLong(m, int32(-1980))
	a = m.M
	b7 = XX
q:
	if b7 != 0 {
		goto h6
	}
	eX = a1
	eY = 2139
	eZ = 0
	e0 = h
	e1 = d
	e2 = e
	e3 = f
	e4 = g
	e5 = l
	e6 = n
	e7 = i
	e8 = j
	e9 = k
	fa = o
	fb = p
	fc = q
	fd = B
	fe = c
	ff = C
	goto f
h7:
	yd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if yb != 0 {
		goto h8
	}
	ye = yd
h9:
	X6 = m.Env.PyLong_FromLong(m, ye+-1980)
	a = m.M
	b7 = X6
	goto q
h4:
	X3 = m.G22
	if x9 != X3 {
		goto ia
	}
	acR = *(*float64)(unsafe.Add(a, uint32(a1)+8))
	X4 = m.Env.PyFloat_FromDouble(m, base.F64_add(acR, float64(-1980)))
	a = m.M
	b7 = X4
	goto q
h5:
	yb = n4 & 2
	yc = int32(uint32(n4) >> 3)
	if yc == 1 {
		goto h7
	}
	if yc != 2 {
		goto ib
	}
	acM = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+16)))
	acN = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+12)))
	TZ = acM<<30 | acN
	if yb != 0 {
		goto ic
	}
	T1 = TZ
id:
	XY = m.Env.PyLong_FromLongLong(m, T1+-1980)
	a = m.M
	b7 = XY
	goto q
ib:
	XZ = m.G25
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+48))
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+4))
	X2 = m.T0[X1].(func(*base.Module, int32, int32) int32)(m, a1, ya)
	a = m.M
	b7 = X2
	goto q
ic:
	T1 = 0 - TZ
	goto id
ia:
	X5 = m.Env.PyNumber_Subtract(m, a1, ya)
	a = m.M
	b7 = X5
	goto q
h8:
	ye = 0 - yd
	goto h9
h6:
	yf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < yf {
		goto dv
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = yg
	if yg != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dv:
	X7 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[252])))
	dY = Fn11493(m, b7, X8, 9)
	a = m.M
	if dY != 0 {
		goto ie
	}
	yr = b7
	ys = 2139
	yt = 0
ig:
	a7 = 0
	n7 = yr
	n8 = a7
	n9 = ys
	oa = yt
	ob = a7
	oc = a7
	od = a7
	oe = a7
	of = a7
	og = a7
	oh = a7
	oi = a7
	oj = a7
	ok = a7
	ol = a7
	goto ds
ih:
	yu = 0
	D = Fn11494(m, ey, f2, yu)
	a = m.M
	if D != 0 {
		goto h1
	}
	b8 = 0
	n7 = ey
	n8 = f2
	n9 = yq
	oa = yu
	ob = b8
	oc = b8
	od = b8
	oe = b8
	of = b8
	og = b8
	oh = b8
	oi = b8
	oj = b8
	ok = b8
	ol = b8
	goto ds
ie:
	yh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < yh {
		goto dw
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = yi
	if yi != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dw:
	n5 = 2139
	ky = 0
	f0 = Fn11442(m, C, 1, ky)
	a = m.M
	if f0 == ky {
		eX = dY
		eY = n5
		eZ = ky
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = q
		fd = B
		fe = c
		ff = C
		goto f
	}
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[253])))
	f1 = Fn11493(m, f0, Ya, 5)
	a = m.M
	if f1 == 0 {
		Pf = f0
		Pg = dY
		Ph = n5
		Pi = ky
		Pj = q
		goto bs
	}
	yj = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < yj {
		goto dx
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = yk
	if yk != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
dx:
	n6 = 0
	ey = Fn11494(m, dY, f1, n6)
	a = m.M
	if ey == n6 {
		kZ = f1
		k0 = dY
		k1 = n5
		k2 = n6
		k3 = d
		k4 = e
		k5 = f
		k6 = g
		k7 = l
		k8 = n
		k9 = i
		la = j
		lb = k
		lc = o
		ld = p
		le = q
		goto t
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < yl {
		goto dy
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ym
	if ym != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dy:
	yn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < yn {
		goto dz
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = yo
	if yo != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dz:
	yp = 0
	yq = 2139
	f2 = Fn11442(m, C, 2, yp)
	a = m.M
	if f2 != 0 {
		goto ih
	}
	yr = ey
	ys = yq
	yt = yp
	goto ig
ii:
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[253])))
	f5 = Fn11493(m, f4, Ye, 5)
	a = m.M
	if f5 != 0 {
		goto ij
	}
	kZ = dZ
	k0 = f4
	k1 = 2140
	k2 = 0
	k3 = d
	k4 = e
	k5 = f
	k6 = g
	k7 = l
	k8 = n
	k9 = i
	la = j
	lb = k
	lc = o
	ld = p
	le = D
	goto t
h2:
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[254])))
	dZ = Fn11493(m, f3, Yc, 11)
	a = m.M
	if dZ == 0 {
		eX = f3
		eY = 2140
		eZ = 0
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = D
		fd = B
		fe = c
		ff = C
		goto f
	}
	yC = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < yC {
		goto dA
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yD
	if yD != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
dA:
	yE = 0
	f4 = Fn11442(m, C, 4, yE)
	a = m.M
	if f4 != 0 {
		goto ii
	}
	b9 = 0
	yF = dZ
	yG = 2140
	yH = yE
	yI = b9
	yJ = b9
	yK = b9
	yL = b9
	yM = b9
	yN = b9
	yO = b9
	yP = b9
	yQ = b9
	yR = b9
	yS = b9
	goto h3
ij:
	yT = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < yT {
		goto dB
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = yU
	if yU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dB:
	yV = 0
	d0 = Fn11494(m, dZ, f5, yV)
	a = m.M
	if d0 == 0 {
		ca = 0
		NV = f5
		NW = dZ
		NX = 2140
		NY = yV
		NZ = ca
		N0 = ca
		N1 = ca
		N2 = ca
		N3 = ca
		N4 = ca
		N5 = ca
		N6 = ca
		N7 = ca
		N8 = ca
		N9 = ca
		goto bv
	}
	yW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < yW {
		goto dC
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = yX
	if yX != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dC:
	yY = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < yY {
		goto dD
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = yZ
	if yZ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
dD:
	om = 2140
	on = 0
	aH = Fn11442(m, C, 5, on)
	a = m.M
	if aH == 0 {
		eX = d0
		eY = om
		eZ = on
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = D
		fd = B
		fe = c
		ff = C
		goto f
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Yg = m.G25
	Yh = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[255])))
	if Yf != Yg {
		goto ik
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if oo&1 == 0 {
		goto il
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if y1 <= 1073741823 {
		goto im
	}
	d1 = aH
aO:
	y8 = 0
	at = Fn11494(m, d0, d1, y8)
	a = m.M
	if at != 0 {
		goto in
	}
	kZ = d1
	k0 = d0
	k1 = om
	k2 = y8
	k3 = d
	k4 = e
	k5 = f
	k6 = g
	k7 = l
	k8 = n
	k9 = i
	la = j
	lb = k
	lc = o
	ld = p
	le = D
	goto t
dE:
	if 1073741823 < oq {
		d1 = kz
		goto aO
	}
	y7 = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = y7
	if y7 != 0 {
		d1 = kz
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d1 = kz
	goto aO
x:
	if ho != 0 {
		goto io
	}
	Pf = aH
	Pg = d0
	Ph = om
	Pi = on
	Pj = D
	goto bs
ip:
	y5 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if y3 != 0 {
		goto iq
	}
	op = y5
ir:
	y6 = base.I32_div_s(op, int32(2))
	Yo = m.Env.PyLong_FromLong(m, y6-base.B2i32(op < y6<<1))
	a = m.M
	ho = Yo
	goto x
ik:
	Yn = m.Env.PyNumber_FloorDivide(m, aH, y0)
	a = m.M
	ho = Yn
	goto x
il:
	y3 = oo & 2
	y4 = int32(uint32(oo) >> 3)
	if y4 == 1 {
		goto ip
	}
	if y4 != 2 {
		goto is
	}
	acO = int64(*(*uint32)(unsafe.Add(a, uint32(aH)+16)))
	acP = int64(*(*uint32)(unsafe.Add(a, uint32(aH)+12)))
	T2 = acO<<30 | acP
	if y3 != 0 {
		goto it
	}
	r1 = T2
iu:
	T3 = base.I64_div_s(r1, int64(2))
	Yi = m.Env.PyLong_FromLongLong(m, T3-base.I64_extend_i32_u(base.B2i32(r1 < T3<<1)))
	a = m.M
	ho = Yi
	goto x
im:
	y2 = y1 + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = y2
	kz = aH
	oq = y2
	goto dE
is:
	Yj = m.G25
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+48))
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+116))
	Ym = m.T0[Yl].(func(*base.Module, int32, int32) int32)(m, aH, y0)
	a = m.M
	ho = Ym
	goto x
it:
	r1 = 0 - T2
	goto iu
iq:
	op = 0 - y5
	goto ir
io:
	Yp = *(*int32)(unsafe.Add(a, uint32(aH)))
	kz = ho
	oq = Yp
	goto dE
in:
	y9 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < y9 {
		goto dF
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = za
	if za != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dF:
	zb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < zb {
		goto dG
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = zc
	if zc != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dG:
	if p == 0 {
		goto aP
	}
	zd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < zd {
		goto aP
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ze
	if ze != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	hp = 0
	A = m.Env.PyList_New(m, hp)
	a = m.M
	if A == 0 {
		au = 0
		Np = au
		Nq = au
		Nr = 2141
		Ns = au
		Nt = au
		Nu = au
		Nv = au
		Nw = au
		Nx = d
		Ny = e
		Nz = f
		NA = g
		NB = l
		NC = n
		ND = i
		NE = j
		NF = k
		NG = o
		NH = au
		NI = hp
		NJ = au
		NK = au
		NL = au
		NM = au
		NN = au
		NO = au
		NP = au
		NQ = au
		NR = au
		NS = au
		NT = au
		NU = au
		goto bw
	}
	if o == 0 {
		goto aQ
	}
	zf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < zf {
		goto aQ
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = zg
	if zg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	Yq = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[256])))
	Yr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(Yr)+72))
	if zi == 0 {
		goto iv
	}
	Ys = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, c, zh)
	a = m.M
	dJ = Ys
iw:
	kA = 2142
	if dJ == 0 {
		ie = kA
		ig = hp
		goto m
	}
	zj = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[222])))
	or = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[229])))
	Yv = *(*int32)(unsafe.Add(a, uint32(or)+12))
	hq = m.Env.X_PyDict_GetItem_KnownHash(m, Yu, or, Yv)
	a = m.M
	if hq == 0 {
		goto ix
	}
	zk = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < zk {
		eA = hq
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = zk + 1
	eA = hq
dH:
	zn = 0
	zo = Fn11462(m, dJ, eA)
	a = m.M
	if zo < zn {
		MC = dJ
		MD = eA
		ME = kA
		MF = zn
		goto bz
	}
	zp = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < zp {
		goto dI
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = zq
	if zq != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dI:
	zr = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < zr {
		goto dJ
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = zs
	if zs != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dJ:
	if zo != 0 {
		goto iy
	}
	Yz = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[257])))
	YA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zu = *(*int32)(unsafe.Add(a, uint32(YA)+72))
	if zu == 0 {
		goto iz
	}
	YB = m.T0[zu].(func(*base.Module, int32, int32) int32)(m, c, zt)
	a = m.M
	d2 = YB
iA:
	os = 0
	ot = 2143
	if d2 == os {
		ie = ot
		ig = os
		goto m
	}
	zv = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[222])))
	ou = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[229])))
	YE = *(*int32)(unsafe.Add(a, uint32(ou)+12))
	hr = m.Env.X_PyDict_GetItem_KnownHash(m, YD, ou, YE)
	a = m.M
	if hr == 0 {
		goto iB
	}
	zw = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < zw {
		eB = hr
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = zw + 1
	eB = hr
dK:
	zz = 0
	zA = Fn11462(m, d2, eB)
	a = m.M
	if zA < zz {
		MC = eB
		MD = d2
		ME = ot
		MF = zz
		goto bz
	}
	zB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < zB {
		goto dL
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = zC
	if zC != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dL:
	zD = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < zD {
		goto dM
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = zE
	if zE != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dM:
	if zA == 0 {
		goto iC
	}
iy:
	YI = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[256])))
	YJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(YJ)+72))
	if zG == 0 {
		goto iD
	}
	YK = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, c, zF)
	a = m.M
	cD = YK
iE:
	hs = 0
	zH = 2144
	if cD == hs {
		ie = zH
		ig = hs
		goto m
	}
	zI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if zI <= kB {
		goto dN
	}
	if kB <= zI>>1 {
		goto dN
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < zJ {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = zJ + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kB + 1
	YM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(YM+kB<<2))) = cD
iG:
	zK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < zK {
		goto dO
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = zL
	if zL != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dO:
	YO = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[257])))
	YP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zN = *(*int32)(unsafe.Add(a, uint32(YP)+72))
	if zN == 0 {
		goto iH
	}
	YQ = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, c, zM)
	a = m.M
	cE = YQ
iI:
	zO = 2145
	if cE == 0 {
		ie = zO
		ig = hs
		goto m
	}
	zP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if zP <= kC {
		goto dP
	}
	if kC <= zP>>1 {
		goto dP
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zQ {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = zQ + 1
iJ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kC + 1
	YS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(YS+kC<<2))) = cE
iK:
	zR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zR {
		goto dQ
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = zS
	if zS != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dQ:
	YU = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[245])))
	zT = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < zT {
		ht = ov
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = zT + 1
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[245])))
	ht = YW
iL:
	if k == 0 {
		goto aR
	}
	zU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < zU {
		goto aR
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = zV
	if zV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	YX = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[245])))
	zW = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < zW {
		hu = ow
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ow))) = zW + 1
	YY = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[245])))
	hu = YZ
iM:
	if j == 0 {
		E = ht
		F = hu
		goto k
	}
	zX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < zX {
		E = ht
		F = hu
		goto k
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = zY
	if zY == 0 {
		z8 = ht
		z9 = hu
		goto dR
	}
	E = ht
	F = hu
k:
	Y8 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[258])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ab = *(*int32)(unsafe.Add(a, uint32(Y9)+72))
	if Ab == 0 {
		goto iN
	}
	Za = m.T0[Ab].(func(*base.Module, int32, int32) int32)(m, c, Aa)
	a = m.M
	d3 = Za
iO:
	ox = 0
	oy = 2152
	if d3 == ox {
		p1 = oy
		p2 = ox
		goto aq
	}
	Ac = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[222])))
	oz = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[229])))
	Zd = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	hv = m.Env.X_PyDict_GetItem_KnownHash(m, Zc, oz, Zd)
	a = m.M
	if hv == 0 {
		goto iP
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ad {
		eD = hv
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = Ad + 1
	eD = hv
dS:
	Ag = 0
	Ah = Fn11462(m, d3, eD)
	a = m.M
	if Ag <= Ah {
		goto iQ
	}
	cb = 0
	p3 = d3
	p4 = eD
	p5 = oy
	p6 = Ag
	p7 = cb
	p8 = cb
	p9 = cb
	qa = cb
	qb = cb
	qc = cb
	qd = cb
	qe = cb
	qf = cb
	qg = cb
	qh = cb
	goto ap
iv:
	Yt = m.Env.PyObject_GetAttr(m, c, zh)
	a = m.M
	dJ = Yt
	goto iw
ix:
	zl = m.Env.PyErr_Occurred(m)
	a = m.M
	if zl == 0 {
		goto iR
	}
	Yw = m.G17
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)))
	Yy = m.Env.PyErr_GivenExceptionMatches(m, zl, Yx)
	a = m.M
	if Yy == 0 {
		kW = dJ
		kX = kA
		kY = hp
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iR:
	zm = Fn11271(m, or)
	a = m.M
	if zm == 0 {
		kW = dJ
		kX = kA
		kY = hp
		goto u
	}
	eA = zm
	goto dH
dR:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = z8
	F = z9
	goto k
iC:
	Y0 = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[256])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(Y1)+72))
	if z0 == 0 {
		goto iS
	}
	Y2 = m.T0[z0].(func(*base.Module, int32, int32) int32)(m, c, zZ)
	a = m.M
	eC = Y2
iT:
	z1 = 0
	if eC != 0 {
		goto iU
	}
	ie = 2149
	ig = z1
	goto m
iz:
	YC = m.Env.PyObject_GetAttr(m, c, zt)
	a = m.M
	d2 = YC
	goto iA
iB:
	zx = m.Env.PyErr_Occurred(m)
	a = m.M
	if zx == 0 {
		goto iV
	}
	YF = m.G17
	YG = *(*int32)(unsafe.Add(a, uint32(YF)))
	YH = m.Env.PyErr_GivenExceptionMatches(m, zx, YG)
	a = m.M
	if YH == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iV:
	zy = Fn11271(m, ou)
	a = m.M
	if zy == 0 {
		goto bA
	}
	eB = zy
	goto dK
iD:
	YL = m.Env.PyObject_GetAttr(m, c, zF)
	a = m.M
	cD = YL
	goto iE
dN:
	YN = m.Env.PyList_Append(m, A, cD)
	a = m.M
	if YN == -1 {
		kW = cD
		kX = zH
		kY = hs
		goto u
	}
	goto iG
iH:
	YR = m.Env.PyObject_GetAttr(m, c, zM)
	a = m.M
	cE = YR
	goto iI
dP:
	YT = m.Env.PyList_Append(m, A, cE)
	a = m.M
	if YT == -1 {
		kW = cE
		kX = zO
		kY = hs
		goto u
	}
	goto iK
iS:
	Y3 = m.Env.PyObject_GetAttr(m, c, zZ)
	a = m.M
	eC = Y3
	goto iT
iU:
	if k == 0 {
		goto aS
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z2 {
		goto aS
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z3
	if z3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aS:
	Y4 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[257])))
	Y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Y5)+72))
	if z5 == 0 {
		goto iW
	}
	Y6 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, c, z4)
	a = m.M
	f6 = Y6
iX:
	if f6 != 0 {
		goto iY
	}
	av = 0
	L0 = av
	L3 = av
	L7 = 2150
	Ma = av
	Mb = av
	Mc = av
	Md = av
	Me = av
	Mf = d
	Mg = e
	Mh = f
	Mi = g
	Mj = l
	Mk = n
	Ml = i
	Mm = j
	Mn = av
	Mo = z1
	Mp = av
	Mq = av
	Mr = av
	Ms = av
	Mt = av
	Mu = av
	Mv = av
	Mw = av
	Mx = av
	My = av
	Mz = av
	MA = av
	MB = eC
	goto bB
iW:
	Y7 = m.Env.PyObject_GetAttr(m, c, z4)
	a = m.M
	f6 = Y7
	goto iX
iY:
	if j == 0 {
		E = eC
		F = f6
		goto k
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z6 {
		E = eC
		F = f6
		goto k
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z7
	if z7 != 0 {
		E = eC
		F = f6
		goto k
	}
	z8 = eC
	z9 = f6
	goto dR
iN:
	Zb = m.Env.PyObject_GetAttr(m, c, Aa)
	a = m.M
	d3 = Zb
	goto iO
iP:
	Ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ae == 0 {
		goto iZ
	}
	Ze = m.G17
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)))
	Zg = m.Env.PyErr_GivenExceptionMatches(m, Ae, Zf)
	a = m.M
	if Zg == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iZ:
	Af = Fn11271(m, oz)
	a = m.M
	if Af == 0 {
		goto bE
	}
	eD = Af
	goto dS
iQ:
	Ai = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Ai {
		goto dT
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Aj
	if Aj != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dT:
	Ak = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Ak {
		goto dU
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Al
	if Al != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dU:
	Zh = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[258])))
	Zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(Zi)+72))
	if Ah == 0 {
		goto i0
	}
	if kE == 0 {
		goto i1
	}
	Zj = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	cF = Zj
i2:
	oA = 0
	Am = 2153
	if cF == oA {
		p1 = Am
		p2 = oA
		goto aq
	}
	An = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if An <= kF {
		goto dV
	}
	if kF <= An>>1 {
		goto dV
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ao {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = Ao + 1
i3:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kF + 1
	Zl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(Zl+kF<<2))) = cF
i4:
	Ar = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ar {
		goto dW
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = As
	if As != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dW:
	Zp = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[245])))
	At = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < At {
		hw = oB
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = At + 1
	Zq = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[245])))
	hw = Zr
i5:
	if i == 0 {
		G = hw
		goto l
	}
	Au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Au {
		G = hw
		goto l
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Av
	if Av != 0 {
		G = hw
		goto l
	}
	Aw = hw
i6:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = Aw
l:
	Zs = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[259])))
	Zt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(Zt)+72))
	if Ay == 0 {
		goto i7
	}
	Zu = m.T0[Ay].(func(*base.Module, int32, int32) int32)(m, c, Ax)
	a = m.M
	dK = Zu
i8:
	kG = 0
	if dK != 0 {
		goto i9
	}
	KY = 2158
	KZ = l
	K0 = n
	K1 = kG
	goto bG
i0:
	if kE == 0 {
		goto ja
	}
	Zn = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	f7 = Zn
jb:
	if f7 != 0 {
		goto jc
	}
	p1 = 2156
	p2 = 0
	goto aq
i1:
	Zk = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	cF = Zk
	goto i2
dV:
	Zm = m.Env.PyList_Append(m, A, cF)
	a = m.M
	if Zm != -1 {
		goto i4
	}
	cc = 0
	Lj = cF
	Lk = Am
	Ll = oA
	Lm = cc
	Ln = cc
	Lo = cc
	Lp = cc
	Lq = cc
	Lr = cc
	Ls = cc
	Lt = cc
	Lu = cc
	Lv = cc
	Lw = cc
	goto bD
ja:
	Zo = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	f7 = Zo
	goto jb
jc:
	if i == 0 {
		G = f7
		goto l
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Ap {
		G = f7
		goto l
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Aq
	if Aq != 0 {
		G = f7
		goto l
	}
	Aw = f7
	goto i6
i7:
	Zv = m.Env.PyObject_GetAttr(m, c, Ax)
	a = m.M
	dK = Zv
	goto i8
i9:
	if n == 0 {
		goto aT
	}
	Az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Az {
		goto aT
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = AA
	if AA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	Zw = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[240])))
	AB = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < AB {
		cd = oC
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = AB + 1
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[240])))
	cd = Zy
jd:
	if l == 0 {
		goto aU
	}
	AC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < AC {
		goto aU
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = AD
	if AD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	Zz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Zz != 0 {
		goto je
	}
	y = cd
	H = dK
aV:
	aah = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[260])))
	aai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(aai)+72))
	if BG == 0 {
		goto jf
	}
	aaj = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, c, BF)
	a = m.M
	d6 = aaj
jg:
	oO = 2169
	if d6 == 0 {
		pj = oO
		pk = kG
		goto au
	}
	BH = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[222])))
	oP = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[261])))
	aam = *(*int32)(unsafe.Add(a, uint32(oP)+12))
	hD = m.Env.X_PyDict_GetItem_KnownHash(m, aal, oP, aam)
	a = m.M
	if hD == 0 {
		goto jh
	}
	BI = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < BI {
		eG = hD
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = BI + 1
	eG = hD
dX:
	BL = 0
	BM = Fn11426(m, d6, eG)
	a = m.M
	if BL <= BM {
		goto ji
	}
	ce = 0
	gg = d6
	gh = eG
	gi = oO
	gj = BL
	gk = ce
	gl = ce
	gm = ce
	gn = ce
	gp = ce
	gq = ce
	gr = ce
	gs = ce
	gt = ce
	gu = ce
	gv = ce
	goto h
je:
	AE = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[222])))
	oD = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[262])))
	ZB = *(*int32)(unsafe.Add(a, uint32(oD)+12))
	hx = m.Env.X_PyDict_GetItem_KnownHash(m, ZA, oD, ZB)
	a = m.M
	if hx == 0 {
		goto jj
	}
	AF = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < AF {
		dL = hx
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = AF + 1
	dL = hx
dY:
	ZF = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[263])))
	ZG = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	AJ = *(*int32)(unsafe.Add(a, uint32(ZG)+72))
	if AJ == 0 {
		goto jk
	}
	ZH = m.T0[AJ].(func(*base.Module, int32, int32) int32)(m, dL, AI)
	a = m.M
	dM = ZH
jl:
	if dM != 0 {
		goto jm
	}
	eX = dL
	eY = 2162
	eZ = 0
	e0 = h
	e1 = d
	e2 = e
	e3 = f
	e4 = g
	e5 = cd
	e6 = dK
	e7 = G
	e8 = F
	e9 = E
	fa = A
	fb = at
	fc = D
	fd = B
	fe = c
	ff = C
	goto f
jj:
	AG = m.Env.PyErr_Occurred(m)
	a = m.M
	if AG == 0 {
		goto jn
	}
	ZC = m.G17
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)))
	ZE = m.Env.PyErr_GivenExceptionMatches(m, AG, ZD)
	a = m.M
	if ZE == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jn:
	AH = Fn11271(m, oD)
	a = m.M
	if AH == 0 {
		goto bI
	}
	dL = AH
	goto dY
jk:
	ZI = m.Env.PyObject_GetAttr(m, dL, AI)
	a = m.M
	dM = ZI
	goto jl
jm:
	AK = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < AK {
		goto dZ
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = AL
	if AL != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dZ:
	ZJ = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	ZK = m.G28
	if ZJ == ZK {
		goto jo
	}
	hy = dM
	f8 = 0
	AQ = -2147483646
	AR = sc
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZM
	d4 = Fn11261(m, hy, AR, AQ)
	a = m.M
	if f8 == 0 {
		goto aW
	}
	AS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < AS {
		goto aW
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = AT
	if AT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aW:
	AU = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < AU {
		goto d0
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = AV
	if AV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
d0:
	f9 = 0
	if d4 != 0 {
		goto jq
	}
	KV = 2162
	KW = 0
	KX = f9
	goto bH
jo:
	oE = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	AM = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < AM {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = AM + 1
jr:
	AN = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < AN {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(oE))) = AN + 1
js:
	AO = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < AO {
		goto d1
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = AP
	if AP != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
d1:
	hy = oE
	f8 = oF
	AQ = 3
	AR = b + 48
	goto jp
jq:
	AW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < AW {
		goto d2
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = AX
	if AX != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
d2:
	AY = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[222])))
	oG = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[225])))
	ZO = *(*int32)(unsafe.Add(a, uint32(oG)+12))
	hz = m.Env.X_PyDict_GetItem_KnownHash(m, ZN, oG, ZO)
	a = m.M
	if hz == 0 {
		goto jt
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < AZ {
		dN = hz
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = AZ + 1
	dN = hz
d3:
	ZS = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[226])))
	ZT = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	A3 = *(*int32)(unsafe.Add(a, uint32(ZT)+72))
	if A3 == 0 {
		goto ju
	}
	ZU = m.T0[A3].(func(*base.Module, int32, int32) int32)(m, dN, A2)
	a = m.M
	aR = ZU
jv:
	A4 = 2163
	if aR != 0 {
		goto jw
	}
	A5 = 0
	KE = dN
	KF = A4
	KG = A5
	KH = f9
	KI = A5
	goto bL
jt:
	A0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if A0 == 0 {
		goto jx
	}
	ZP = m.G17
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)))
	ZR = m.Env.PyErr_GivenExceptionMatches(m, A0, ZQ)
	a = m.M
	if ZR == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jx:
	A1 = Fn11271(m, oG)
	a = m.M
	if A1 == 0 {
		goto bK
	}
	dN = A1
	goto d3
ju:
	ZV = m.Env.PyObject_GetAttr(m, dN, A2)
	a = m.M
	aR = ZV
	goto jv
jw:
	A6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < A6 {
		goto d4
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = A7
	if A7 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
d4:
	oH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if oH == -1 {
		goto bM
	}
	ZW = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[265])))
	ZX = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(ZX)+52))
	if A8 == 0 {
		goto d5
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+8))
	if A9 == 0 {
		goto d5
	}
	ZY = m.T0[A9].(func(*base.Module, int32, int32) int32)(m, oI, oH)
	a = m.M
	eE = ZY
jy:
	if eE == 0 {
		goto bM
	}
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[266])))
	kH = m.Env.PyUnicode_Concat(m, Z1, eE)
	a = m.M
	if kH != 0 {
		goto jz
	}
	cG = 0
	py = eE
	pz = 2164
	pA = cG
	pB = f9
	pC = cG
	pD = cG
	pE = cG
	pF = cG
	pG = cG
	pH = cG
	pI = cG
	pJ = cG
	pK = cG
	pL = aR
	goto as
d5:
	ZZ = Fn11603(m, oI, oH)
	a = m.M
	eE = ZZ
	goto jy
jz:
	Ba = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Ba {
		goto d6
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Bb
	if Bb != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
d6:
	Bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Bc == -1 {
		goto bN
	}
	oJ = m.Env.PyLong_FromSsize_t(m, Bc<<3)
	a = m.M
	if oJ == 0 {
		goto bN
	}
	cH = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cH == 0 {
		cI = 0
		pM = kH
		pN = oJ
		pO = A4
		pP = cI
		pQ = f9
		pR = cI
		pS = cI
		pT = cI
		pU = cI
		pV = cI
		pW = cI
		pX = cI
		pY = cI
		pZ = cI
		p0 = aR
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = kH
	Z2 = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[244])))
	Bd = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < Bd {
		Be = oK
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(oK))) = Bd + 1
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[244])))
	Be = Z4
jA:
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = oJ
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = Be
	Bf = 2163
	Bg = 0
	ga = m.Env.PySequence_Tuple(m, A)
	a = m.M
	if ga == 0 {
		d5 = 0
		lg = d5
		lh = d5
		li = cH
		lj = Bf
		lk = d5
		ll = d5
		lm = d5
		ln = d5
		lo = d5
		lp = Bg
		lq = h
		lr = d
		ls = e
		lt = f
		lu = g
		lv = cd
		lw = d4
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = d5
		lH = aR
		goto s
	}
	cJ = m.Env.PyNumber_Add(m, cH, ga)
	a = m.M
	if cJ == 0 {
		eF = 0
		lg = eF
		lh = ga
		li = cH
		lj = Bf
		lk = eF
		ll = eF
		lm = eF
		ln = eF
		lo = eF
		lp = Bg
		lq = h
		lr = d
		ls = e
		lt = f
		lu = g
		lv = cd
		lw = d4
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = eF
		lH = aR
		goto s
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Bh {
		goto d7
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Bi
	if Bi != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
d7:
	Bj = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Bj {
		goto d8
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Bk
	if Bk != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
d8:
	Z5 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(Z5)+64))
	if Bl == 0 {
		goto jB
	}
	oL = 0
	oM = 2163
	Z6 = m.G1
	Z7 = m.Env.Py_EnterRecursiveCall(m, Z6+10679)
	a = m.M
	if Z7 != 0 {
		ib = cJ
		ic = oM
		id = oL
		goto n
	}
	Bm = m.T0[Bl].(func(*base.Module, int32, int32, int32) int32)(m, aR, cJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Bm != 0 {
		gb = Bm
		goto d9
	}
	Z8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z8 != 0 {
		ib = cJ
		ic = oM
		id = oL
		goto n
	}
	Z9 = m.G1
	aaa = m.G16
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)))
	m.Env.PyErr_SetString(m, aab, Z9+42561)
	a = m.M
	ib = cJ
	ic = oM
	id = oL
	goto n
d9:
	Bp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Bp {
		goto ea
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Bq
	if Bq != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ea:
	Br = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Br {
		goto eb
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Bs
	if Bs != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eb:
	Bt = 0
	hA = Fn11452(m, gb, d4, Bt)
	a = m.M
	if hA != 0 {
		goto jC
	}
	Bu = 0
	KE = gb
	KF = 2165
	KG = Bu
	KH = Bu
	KI = Bt
	goto bL
jB:
	Bn = 0
	Bo = m.Env.PyObject_Call(m, aR, cJ, Bn)
	a = m.M
	if Bo != 0 {
		gb = Bo
		goto d9
	}
	ib = cJ
	ic = 2163
	id = Bn
	goto n
jC:
	Bv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Bv {
		goto ec
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = Bw
	if Bw != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
ec:
	Bx = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Bx {
		goto ed
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = By
	if By != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ed:
	Bz = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[222])))
	oN = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[267])))
	aad = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	hB = m.Env.X_PyDict_GetItem_KnownHash(m, aac, oN, aad)
	a = m.M
	if hB == 0 {
		goto jD
	}
	BA = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < BA {
		hC = hB
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = BA + 1
	hC = hB
ee:
	BD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < BD {
		y = hC
		H = hA
		goto aV
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = BE
	if BE != 0 {
		y = hC
		H = hA
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	y = hC
	H = hA
	goto aV
jD:
	BB = m.Env.PyErr_Occurred(m)
	a = m.M
	if BB == 0 {
		goto jE
	}
	aae = m.G17
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)))
	aag = m.Env.PyErr_GivenExceptionMatches(m, BB, aaf)
	a = m.M
	if aag == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jE:
	BC = Fn11271(m, oN)
	a = m.M
	if BC == 0 {
		goto bO
	}
	hC = BC
	goto ee
jf:
	aak = m.Env.PyObject_GetAttr(m, c, BF)
	a = m.M
	d6 = aak
	goto jg
jh:
	BJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if BJ == 0 {
		goto jF
	}
	aan = m.G17
	aao = *(*int32)(unsafe.Add(a, uint32(aan)))
	aap = m.Env.PyErr_GivenExceptionMatches(m, BJ, aao)
	a = m.M
	if aap == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jF:
	BK = Fn11271(m, oP)
	a = m.M
	if BK == 0 {
		goto bP
	}
	eG = BK
	goto dX
ji:
	BN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < BN {
		goto ef
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = BO
	if BO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ef:
	BP = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < BP {
		goto eg
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = BQ
	if BQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
eg:
	if BM == 0 {
		goto jG
	}
	BR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < BR {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = BR + 1
jH:
	BS = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[222])))
	oQ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[268])))
	aar = *(*int32)(unsafe.Add(a, uint32(oQ)+12))
	hE = m.Env.X_PyDict_GetItem_KnownHash(m, aaq, oQ, aar)
	a = m.M
	if hE == 0 {
		goto jI
	}
	BT = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < BT {
		cf = hE
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = BT + 1
	cf = hE
eh:
	BW = 0
	BX = Fn11462(m, y, cf)
	a = m.M
	if BW <= BX {
		goto jJ
	}
	cg = 0
	gg = cf
	gh = y
	gi = 2170
	gj = BW
	gk = cg
	gl = cg
	gm = cg
	gn = cg
	gp = cg
	gq = cg
	gr = cg
	gs = cg
	gt = cg
	gu = cg
	gv = cg
	goto h
d:
	aa0 = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[269])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(aa1)+72))
	if CZ == 0 {
		goto jK
	}
	aa2 = m.T0[CZ].(func(*base.Module, int32, int32) int32)(m, c, CY)
	a = m.M
	cQ = aa2
jL:
	C0 = 2176
	if cQ != 0 {
		goto jM
	}
	KY = C0
	KZ = w
	K0 = H
	K1 = 0
	goto bG
aX:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = o2
	goto d
jG:
	aaw = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[260])))
	aax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(aax)+72))
	if B7 == 0 {
		goto jN
	}
	aay = m.T0[B7].(func(*base.Module, int32, int32) int32)(m, c, B6)
	a = m.M
	d7 = aay
jO:
	oS = 0
	oT = 2171
	if d7 == oS {
		pj = oT
		pk = oS
		goto au
	}
	B8 = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[222])))
	oU = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[270])))
	aaB = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	hG = m.Env.X_PyDict_GetItem_KnownHash(m, aaA, oU, aaB)
	a = m.M
	if hG == 0 {
		goto jP
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < B9 {
		eH = hG
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = B9 + 1
	eH = hG
ei:
	Cc = 0
	Cd = Fn11426(m, d7, eH)
	a = m.M
	if Cc <= Cd {
		goto jQ
	}
	cL = 0
	hX = d7
	hY = oT
	hZ = Cc
	h0 = cL
	h1 = cL
	h2 = cL
	h3 = cL
	h4 = cL
	h5 = cL
	h6 = cL
	h7 = cL
	h8 = cL
	h9 = cL
	ia = eH
	goto o
jI:
	BU = m.Env.PyErr_Occurred(m)
	a = m.M
	if BU == 0 {
		goto jR
	}
	aas = m.G17
	aat = *(*int32)(unsafe.Add(a, uint32(aas)))
	aau = m.Env.PyErr_GivenExceptionMatches(m, BU, aat)
	a = m.M
	if aau == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jR:
	BV = Fn11271(m, oQ)
	a = m.M
	if BV == 0 {
		goto bQ
	}
	cf = BV
	goto eh
jJ:
	if BX == 0 {
		goto jS
	}
	BY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < BY {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = BY + 1
jT:
	aav = *(*int32)(unsafe.Add(a, uint32(cf)))
	oR = aav
	kI = y
jU:
	if 1073741823 < oR {
		cK = kI
		goto aY
	}
	B1 = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = B1
	if B1 != 0 {
		cK = kI
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	cK = kI
aY:
	B2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B2 {
		goto ej
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = B3
	if B3 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ej:
	hF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hF {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hF + 1
	if hF == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hF
	if hF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aZ:
	B4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B4 {
		w = cK
		goto d
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = B5
	if B5 == 0 {
		o2 = cK
		goto aX
	}
	w = cK
	goto d
jS:
	BZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if !(BZ <= 1073741823) {
		cK = cf
		goto aY
	}
	B0 = BZ + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = B0
	oR = B0
	kI = cf
	goto jU
jN:
	aaz = m.Env.PyObject_GetAttr(m, c, B6)
	a = m.M
	d7 = aaz
	goto jO
jP:
	Ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ca == 0 {
		goto jV
	}
	aaC = m.G17
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)))
	aaE = m.Env.PyErr_GivenExceptionMatches(m, Ca, aaD)
	a = m.M
	if aaE == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jV:
	Cb = Fn11271(m, oU)
	a = m.M
	if Cb == 0 {
		goto bR
	}
	eH = Cb
	goto ei
jQ:
	Ce = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < Ce {
		goto ek
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = Cf
	if Cf != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ek:
	Cg = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Cg {
		goto el
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = Ch
	if Ch != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
el:
	if Cd == 0 {
		goto jW
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Ci {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Ci + 1
jX:
	Cj = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[222])))
	oV = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[271])))
	aaG = *(*int32)(unsafe.Add(a, uint32(oV)+12))
	hH = m.Env.X_PyDict_GetItem_KnownHash(m, aaF, oV, aaG)
	a = m.M
	if hH == 0 {
		goto jY
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Ck {
		ch = hH
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = Ck + 1
	ch = hH
em:
	Cn = 0
	Co = Fn11462(m, y, ch)
	a = m.M
	if Cn <= Co {
		goto jZ
	}
	cM = 0
	hX = ch
	hY = 2172
	hZ = Cn
	h0 = cM
	h1 = cM
	h2 = cM
	h3 = cM
	h4 = cM
	h5 = cM
	h6 = cM
	h7 = cM
	h8 = cM
	h9 = cM
	ia = y
	goto o
jW:
	aaL = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[260])))
	aaM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cy = *(*int32)(unsafe.Add(a, uint32(aaM)+72))
	if Cy == 0 {
		goto j0
	}
	aaN = m.T0[Cy].(func(*base.Module, int32, int32) int32)(m, c, Cx)
	a = m.M
	d8 = aaN
j1:
	oX = 0
	oY = 2173
	if d8 == oX {
		pj = oY
		pk = oX
		goto au
	}
	Cz = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[222])))
	oZ = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[272])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(oZ)+12))
	hJ = m.Env.X_PyDict_GetItem_KnownHash(m, aaP, oZ, aaQ)
	a = m.M
	if hJ == 0 {
		goto j2
	}
	CA = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < CA {
		eI = hJ
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = CA + 1
	eI = hJ
en:
	CD = 0
	CE = Fn11426(m, d8, eI)
	a = m.M
	if CD <= CE {
		goto j3
	}
	ci = 0
	gg = eI
	gh = ci
	gi = oY
	gj = CD
	gk = ci
	gl = ci
	gm = ci
	gn = ci
	gp = ci
	gq = ci
	gr = ci
	gs = ci
	gt = ci
	gu = ci
	gv = d8
	goto h
jY:
	Cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cl == 0 {
		goto j4
	}
	aaH = m.G17
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)))
	aaJ = m.Env.PyErr_GivenExceptionMatches(m, Cl, aaI)
	a = m.M
	if aaJ == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j4:
	Cm = Fn11271(m, oV)
	a = m.M
	if Cm == 0 {
		goto bS
	}
	ch = Cm
	goto em
jZ:
	if Co == 0 {
		goto j5
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Cp {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Cp + 1
j6:
	aaK = *(*int32)(unsafe.Add(a, uint32(ch)))
	oW = aaK
	kJ = y
j7:
	if 1073741823 < oW {
		cN = kJ
		goto a0
	}
	Cs = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Cs
	if Cs != 0 {
		cN = kJ
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	cN = kJ
a0:
	Ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Ct {
		goto eo
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Cu
	if Cu != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
eo:
	hI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hI + 1
	if hI == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hI
	if hI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	Cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Cv {
		w = cN
		goto d
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Cw
	if Cw == 0 {
		o2 = cN
		goto aX
	}
	w = cN
	goto d
j5:
	Cq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if !(Cq <= 1073741823) {
		cN = ch
		goto a0
	}
	Cr = Cq + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Cr
	oW = Cr
	kJ = ch
	goto j7
j0:
	aaO = m.Env.PyObject_GetAttr(m, c, Cx)
	a = m.M
	d8 = aaO
	goto j1
j2:
	CB = m.Env.PyErr_Occurred(m)
	a = m.M
	if CB == 0 {
		goto j8
	}
	aaR = m.G17
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)))
	aaT = m.Env.PyErr_GivenExceptionMatches(m, CB, aaS)
	a = m.M
	if aaT == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j8:
	CC = Fn11271(m, oZ)
	a = m.M
	if CC == 0 {
		goto bT
	}
	eI = CC
	goto en
j3:
	CF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < CF {
		goto ep
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = CG
	if CG != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ep:
	CH = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < CH {
		goto eq
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = CI
	if CI != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
eq:
	if CE == 0 {
		w = y
		goto d
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CJ {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = CJ + 1
j9:
	CK = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[222])))
	o0 = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[273])))
	aaV = *(*int32)(unsafe.Add(a, uint32(o0)+12))
	hK = m.Env.X_PyDict_GetItem_KnownHash(m, aaU, o0, aaV)
	a = m.M
	if hK == 0 {
		goto ka
	}
	CL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < CL {
		cj = hK
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = CL + 1
	cj = hK
er:
	CO = 0
	CP = Fn11462(m, y, cj)
	a = m.M
	if CO <= CP {
		goto kb
	}
	cO = 0
	Kr = 2174
	Ks = CO
	Kt = cO
	Ku = cO
	Kv = cO
	Kw = cO
	Kx = cO
	Ky = cO
	Kz = cO
	KA = cO
	KB = cO
	KC = cO
	KD = cj
	goto bU
ka:
	CM = m.Env.PyErr_Occurred(m)
	a = m.M
	if CM == 0 {
		goto kc
	}
	aaW = m.G17
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)))
	aaY = m.Env.PyErr_GivenExceptionMatches(m, CM, aaX)
	a = m.M
	if aaY == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kc:
	CN = Fn11271(m, o0)
	a = m.M
	if CN == 0 {
		goto bV
	}
	cj = CN
	goto er
kb:
	if CP == 0 {
		goto kd
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CQ {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = CQ + 1
ke:
	aaZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	o1 = aaZ
	kK = y
kf:
	if 1073741823 < o1 {
		cP = kK
		goto a2
	}
	CT = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = CT
	if CT != 0 {
		cP = kK
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	cP = kK
a2:
	CU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CU {
		goto es
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = CV
	if CV != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
es:
	hL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL + 1
	if hL == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL
	if hL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a3:
	CW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CW {
		w = cP
		goto d
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = CX
	if CX != 0 {
		w = cP
		goto d
	}
	o2 = cP
	goto aX
kd:
	CR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if !(CR <= 1073741823) {
		cP = cj
		goto a2
	}
	CS = CR + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = CS
	o1 = CS
	kK = cj
	goto kf
jK:
	aa3 = m.Env.PyObject_GetAttr(m, c, CY)
	a = m.M
	cQ = aa3
	goto jL
jM:
	C1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C1 {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C1 + 1
kg:
	C2 = 0
	C3 = Fn11462(m, cQ, w)
	a = m.M
	if !(C2 <= C3) {
		ck = 0
		K2 = cQ
		K3 = w
		K4 = C0
		K5 = w
		K6 = H
		K7 = C2
		K8 = ck
		K9 = ck
		La = ck
		Lb = ck
		Lc = ck
		Ld = ck
		Le = ck
		Lf = ck
		Lg = ck
		Lh = ck
		Li = ck
		goto bF
	}
	if C3 == 0 {
		goto kh
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < C4 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = C4 + 1
ki:
	aa4 = *(*int32)(unsafe.Add(a, uint32(w)))
	o3 = aa4
	kL = cQ
kj:
	if 1073741823 < o3 {
		I = kL
		goto a4
	}
	C7 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = C7
	if C7 != 0 {
		I = kL
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = kL
a4:
	C8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < C8 {
		goto et
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = C9
	if C9 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
et:
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hM + 1
	if hM == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hM
	if hM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	if g == 0 {
		goto a6
	}
	Da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Da {
		goto a6
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Db
	if Db != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a6:
	aa5 = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[274])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(aa6)+72))
	if Dd == 0 {
		goto kk
	}
	aa7 = m.T0[Dd].(func(*base.Module, int32, int32) int32)(m, c, Dc)
	a = m.M
	cR = aa7
kl:
	if cR != 0 {
		goto km
	}
	aS = 0
	Dh = aS
	Di = aS
	Dj = aS
	Dk = aS
	Dl = aS
	Dm = aS
	Dn = aS
	Do = aS
	Dp = aS
	Dq = aS
	Dr = aS
	Ds = aS
	Dt = aS
	Du = aS
kn:
	eJ = 0
	J2 = Dh
	J3 = Di
	J4 = 2177
	J5 = eJ
	J6 = eJ
	J7 = eJ
	J8 = eJ
	J9 = eJ
	Ka = d
	Kb = e
	Kc = f
	Kd = eJ
	Ke = Dj
	Kf = Dk
	Kg = Dl
	Kh = Dm
	Ki = Dn
	Kj = Do
	Kk = Dp
	Kl = Dq
	Km = Dr
	Kn = Ds
	Ko = Dt
	Kp = Du
	Kq = eJ
	goto bW
kh:
	C5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C5 {
		I = w
		goto a4
	}
	C6 = C5 + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = C6
	o3 = C6
	kL = w
	goto kj
kk:
	aa8 = m.Env.PyObject_GetAttr(m, c, Dc)
	a = m.M
	cR = aa8
	goto kl
ko:
	if Dg == 0 {
		goto kp
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Dv {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = Dv + 1
kq:
	aa9 = *(*int32)(unsafe.Add(a, uint32(w)))
	o4 = aa9
	kM = cR
kr:
	if 1073741823 < o4 {
		J = kM
		goto a7
	}
	Dy = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Dy
	if Dy != 0 {
		J = kM
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	J = kM
a7:
	Dz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Dz {
		goto eu
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = DA
	if DA != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eu:
	hN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hN + 1
	if hN == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hN
	if hN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	if f == 0 {
		goto a9
	}
	DB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < DB {
		goto a9
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = DC
	if DC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	DD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < DD {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = DD + 1
ks:
	DE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DE
	aba = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, abb, b+48, int32(-2147483647), DE)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < DF {
		goto ev
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = DG
	if DG != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ev:
	kN = 0
	if aI != 0 {
		goto kt
	}
	a9 = 0
	Jd = a9
	Je = kN
	Jf = a9
	Jg = a9
	Jh = a9
	Ji = a9
	Jj = a9
	Jk = a9
	Jl = a9
	Jm = a9
	Jn = a9
	Jo = a9
	Jp = a9
	goto bZ
km:
	De = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < De {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = De + 1
ku:
	Df = 0
	Dg = Fn11462(m, cR, w)
	a = m.M
	if Df <= Dg {
		goto ko
	}
	cl = 0
	Dh = cR
	Di = cl
	Dj = Df
	Dk = cl
	Dl = cl
	Dm = cl
	Dn = cl
	Do = cl
	Dp = cl
	Dq = cl
	Dr = cl
	Ds = cl
	Dt = cl
	Du = w
	goto kn
kp:
	Dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Dw {
		J = w
		goto a7
	}
	Dx = Dw + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Dx
	o4 = Dx
	kM = w
	goto kr
kt:
	DH = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	abc = m.G29
	if DH == abc {
		goto kv
	}
	abd = m.G12
	if DH != abd {
		goto kw
	}
	DI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if DI != 2 {
		hO = DI
		goto ew
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DK = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < DK {
		DL = DJ
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = DK + 1
	abe = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	DL = abe
kx:
	o5 = *(*int32)(unsafe.Add(a, uint32(DL)+4))
	DM = *(*int32)(unsafe.Add(a, uint32(o5)))
	if DM <= 1073741823 {
		DS = DM
		o8 = o5
		DT = kO
		goto ex
	}
	hP = o5
	hQ = kO
ey:
	DU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < DU {
		aA = hP
		aw = hQ
		goto y
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = DV
	if DV == 0 {
		D1 = aI
		D2 = hP
		D3 = hQ
		goto ez
	}
	aA = hP
	aw = hQ
y:
	if e == 0 {
		goto ba
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D4 {
		goto ba
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D5
	if D5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	if d == 0 {
		goto bb
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D6 {
		goto bb
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D7
	if D7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	D8 = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[222])))
	pa = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[225])))
	abq = *(*int32)(unsafe.Add(a, uint32(pa)+12))
	hS = m.Env.X_PyDict_GetItem_KnownHash(m, abp, pa, abq)
	a = m.M
	if hS == 0 {
		goto ky
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < D9 {
		dO = hS
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = D9 + 1
	dO = hS
eA:
	abu = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[226])))
	abv = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Ed = *(*int32)(unsafe.Add(a, uint32(abv)+72))
	if Ed == 0 {
		goto kz
	}
	abw = m.T0[Ed].(func(*base.Module, int32, int32) int32)(m, dO, Ec)
	a = m.M
	aJ = abw
kA:
	Ee = 2179
	if aJ != 0 {
		goto kB
	}
	d9 = 0
	Id = d9
	Ie = dO
	If = Ee
	Ig = d9
	Ih = d9
	Ii = d9
	Ij = d9
	Ik = d9
	Il = h
	Im = aA
	In = aw
	Io = J
	Ip = I
	Iq = w
	Ir = H
	Is = G
	It = F
	Iu = E
	Iv = A
	Iw = at
	Ix = D
	Iy = C
	Iz = c
	IA = B
	IB = d9
	IC = d9
	goto cb
ez:
	m.Env.X_Py_Dealloc(m, D1)
	a = m.M
	aA = D2
	aw = D3
	goto y
kC:
	DW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < DW {
		goto eB
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = DX
	if DX != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
eB:
	abm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(abm)+112))
	eK = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	if eK != 0 {
		goto kD
	}
	I8 = 0
	goto b0
z:
	bb = 0
	Jq = aI
	Jr = bb
	Js = kQ
	Jt = bb
	Ju = bb
	Jv = bb
	Jw = bb
	Jx = bb
	Jy = bb
	Jz = bb
	JA = bb
	JB = bb
	JC = bb
	JD = bb
	goto bY
kw:
	ba = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if ba != 0 {
		goto kC
	}
	kQ = kN
	goto z
ex:
	*(*int32)(unsafe.Add(a, uint32(o8))) = DS + 1
	hP = o8
	hQ = DT
	goto ey
kE:
	kP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	DQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < DQ {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = DQ + 1
kF:
	o7 = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	DR = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741824 <= DR {
		hP = o7
		hQ = kP
		goto ey
	}
	DS = DR
	o8 = o7
	DT = kP
	goto ex
ew:
	if hO < 3 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	abf = m.G1
	abg = m.G35
	abh = *(*int32)(unsafe.Add(a, uint32(abg)))
	abi = m.Env.PyErr_Format(m, abh, abf+102482, b)
	a = m.M
	kQ = kN
	goto z
kv:
	DN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if DN == 2 {
		goto kE
	}
	hO = DN
	goto ew
kG:
	o6 = 0
	if hO < o6 {
		kQ = o6
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hO
	DO = m.G1
	if hO == 1 {
		goto kH
	}
	DP = 21592
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = DO + DP
	abj = m.G35
	abk = *(*int32)(unsafe.Add(a, uint32(abj)))
	abl = m.Env.PyErr_Format(m, abk, DO+44210, b+16)
	a = m.M
	kQ = o6
	goto z
kH:
	DP = 102944
	goto kI
kD:
	hR = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	if hR == 0 {
		I8 = 1
		goto b0
	}
	DY = 0
	abn = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	abo = Fn11412(m, abn, 2)
	a = m.M
	if !(DY <= abo) {
		eL = 0
		lg = eL
		lh = eK
		li = ba
		lj = 2178
		lk = eL
		ll = eL
		lm = eL
		ln = eL
		lo = eL
		lp = DY
		lq = h
		lr = d
		ls = e
		lt = J
		lu = I
		lv = w
		lw = H
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = eL
		lH = hR
		goto s
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < DZ {
		aA = hR
		aw = eK
		goto y
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = D0
	if D0 != 0 {
		aA = hR
		aw = eK
		goto y
	}
	D1 = ba
	D2 = hR
	D3 = eK
	goto ez
ky:
	Ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ea == 0 {
		goto kJ
	}
	abr = m.G17
	abs = *(*int32)(unsafe.Add(a, uint32(abr)))
	abt = m.Env.PyErr_GivenExceptionMatches(m, Ea, abs)
	a = m.M
	if abt == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kJ:
	Eb = Fn11271(m, pa)
	a = m.M
	if Eb == 0 {
		goto b2
	}
	dO = Eb
	goto eA
kz:
	abx = m.Env.PyObject_GetAttr(m, dO, Ec)
	a = m.M
	aJ = abx
	goto kA
kB:
	Ef = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Ef {
		goto eC
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Eg
	if Eg != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eC:
	Eh = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[222])))
	pb = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[276])))
	abz = *(*int32)(unsafe.Add(a, uint32(pb)+12))
	hT = m.Env.X_PyDict_GetItem_KnownHash(m, aby, pb, abz)
	a = m.M
	if hT == 0 {
		goto kK
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Ei {
		bc = hT
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = Ei + 1
	bc = hT
eD:
	El = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[222])))
	pc = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[277])))
	abE = *(*int32)(unsafe.Add(a, uint32(pc)+12))
	hU = m.Env.X_PyDict_GetItem_KnownHash(m, abD, pc, abE)
	a = m.M
	if hU == 0 {
		goto kL
	}
	Em = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Em {
		cm = hU
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = Em + 1
	cm = hU
eE:
	abI = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[278])))
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eq = *(*int32)(unsafe.Add(a, uint32(abJ)+72))
	if Eq == 0 {
		goto kM
	}
	abK = m.T0[Eq].(func(*base.Module, int32, int32) int32)(m, c, Ep)
	a = m.M
	cn = abK
kN:
	hV = 0
	if cn != 0 {
		goto kO
	}
	dP = 0
	Et = dP
	Eu = dP
	Ev = dP
	Ew = dP
	Ex = dP
	Ey = dP
	Ez = dP
	EA = dP
	EB = dP
kP:
	eb = 0
	bk = b
	bl = Et
	bm = bc
	aT = aJ
	bn = t
	bo = 2181
	bp = Eu
	bq = Ev
	br = Ew
	bs = Ex
	bt = Ey
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = Ez
	bM = eb
	bN = eb
	bO = eb
	bP = eb
	bQ = eb
	bR = eb
	bS = eb
	bT = eb
	bU = EA
	bV = cm
	bW = EB
	goto b
kK:
	Ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ej == 0 {
		goto kQ
	}
	abA = m.G17
	abB = *(*int32)(unsafe.Add(a, uint32(abA)))
	abC = m.Env.PyErr_GivenExceptionMatches(m, Ej, abB)
	a = m.M
	if abC == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kQ:
	Ek = Fn11271(m, pb)
	a = m.M
	if Ek == 0 {
		goto b3
	}
	bc = Ek
	goto eD
kL:
	En = m.Env.PyErr_Occurred(m)
	a = m.M
	if En == 0 {
		goto kR
	}
	abF = m.G17
	abG = *(*int32)(unsafe.Add(a, uint32(abF)))
	abH = m.Env.PyErr_GivenExceptionMatches(m, En, abG)
	a = m.M
	if abH == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kR:
	Eo = Fn11271(m, pc)
	a = m.M
	if Eo == 0 {
		goto b4
	}
	cm = Eo
	goto eE
kM:
	abL = m.Env.PyObject_GetAttr(m, c, Ep)
	a = m.M
	cn = abL
	goto kN
kS:
	abQ = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[260])))
	abR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(abR)+72))
	if ED == 0 {
		goto kT
	}
	abS = m.T0[ED].(func(*base.Module, int32, int32) int32)(m, c, EC)
	a = m.M
	dQ = abS
kU:
	if dQ != 0 {
		goto kV
	}
	ec = 0
	Qy = b
	Qz = ec
	QA = bc
	QB = aJ
	QC = t
	QD = 2182
	QE = ec
	QF = ec
	QG = ec
	QH = ec
	QI = ec
	QJ = hV
	QK = h
	QL = aA
	QM = aw
	QN = J
	QO = I
	QP = w
	QQ = H
	QR = G
	QS = F
	QT = E
	QU = A
	QV = at
	QW = D
	QX = B
	QY = c
	QZ = C
	Q0 = ec
	Q1 = cS
	Q2 = cn
	Q3 = cm
	Q4 = ec
	goto bo
kO:
	abM = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[279])))
	abN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Es = *(*int32)(unsafe.Add(a, uint32(abN)+72))
	if Es == 0 {
		goto kW
	}
	abO = m.T0[Es].(func(*base.Module, int32, int32) int32)(m, c, Er)
	a = m.M
	cS = abO
kX:
	if cS != 0 {
		goto kS
	}
	ea = 0
	Et = ea
	Eu = ea
	Ev = ea
	Ew = ea
	Ex = ea
	Ey = ea
	Ez = ea
	EA = cn
	EB = ea
	goto kP
kW:
	abP = m.Env.PyObject_GetAttr(m, c, Er)
	a = m.M
	cS = abP
	goto kX
kT:
	abT = m.Env.PyObject_GetAttr(m, c, EC)
	a = m.M
	dQ = abT
	goto kU
kV:
	abU = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[280])))
	abV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EF = *(*int32)(unsafe.Add(a, uint32(abV)+72))
	if EF == 0 {
		goto kY
	}
	abW = m.T0[EF].(func(*base.Module, int32, int32) int32)(m, c, EE)
	a = m.M
	ed = abW
kZ:
	if ed != 0 {
		goto k0
	}
	ee = 0
	Q5 = b
	Q6 = ee
	Q7 = bc
	Q8 = aJ
	Q9 = t
	Ra = 2183
	Rb = ee
	Rc = ee
	Rd = ee
	Re = ee
	Rf = ee
	Rg = hV
	Rh = h
	Ri = aA
	Rj = aw
	Rk = J
	Rl = I
	Rm = w
	Rn = H
	Ro = G
	Rp = F
	Rq = E
	Rr = A
	Rs = at
	Rt = D
	Ru = B
	Rv = c
	Rw = C
	Rx = ee
	Ry = dQ
	Rz = cS
	RA = cn
	RB = cm
	RC = ee
	goto bn
kY:
	abX = m.Env.PyObject_GetAttr(m, c, EE)
	a = m.M
	ed = abX
	goto kZ
k0:
	EG = m.Env.PyObject_Size(m, aw)
	a = m.M
	if EG == -1 {
		goto b8
	}
	dR = m.Env.PyLong_FromSsize_t(m, EG)
	a = m.M
	if dR == 0 {
		goto b8
	}
	EH = m.Env.PyObject_Size(m, H)
	a = m.M
	if EH == -1 {
		goto b9
	}
	ef = m.Env.PyLong_FromSsize_t(m, EH)
	a = m.M
	if ef == 0 {
		goto b9
	}
	abY = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[281])))
	abZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(abZ)+72))
	if EJ == 0 {
		goto k1
	}
	ab0 = m.T0[EJ].(func(*base.Module, int32, int32) int32)(m, c, EI)
	a = m.M
	eM = ab0
k2:
	if eM == 0 {
		goto ca
	}
	EK = m.Env.PyObject_Size(m, eM)
	a = m.M
	if EK != -1 {
		goto k3
	}
	eg = 0
	IW = eg
	IX = eg
	IY = eg
	IZ = eg
	I0 = eg
	I1 = eg
	I2 = eg
	I3 = eM
	I4 = ef
	I5 = dR
	I6 = eg
	goto b5
k1:
	ab1 = m.Env.PyObject_GetAttr(m, c, EI)
	a = m.M
	eM = ab1
	goto k2
k3:
	EL = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < EL {
		goto eF
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = EM
	if EM != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
eF:
	gc = m.Env.PyLong_FromSsize_t(m, EK)
	a = m.M
	if gc == 0 {
		goto ca
	}
	ab2 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[282])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EO = *(*int32)(unsafe.Add(a, uint32(ab3)+72))
	if EO == 0 {
		goto k4
	}
	ab4 = m.T0[EO].(func(*base.Module, int32, int32) int32)(m, c, EN)
	a = m.M
	eN = ab4
k5:
	if eN != 0 {
		goto k6
	}
	dS = 0
	ER = dS
	ES = dS
	ET = dS
	EU = dS
	EV = dS
	EW = dS
	EX = dS
	EY = dS
	EZ = dS
k7:
	bk = b
	bl = ER
	bm = bc
	aT = aJ
	bn = t
	bo = 2185
	bp = ES
	bq = ET
	br = EU
	bs = EV
	bt = EW
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = EX
	bM = 0
	bN = EY
	bO = gc
	bP = ef
	bQ = dR
	bR = ed
	bS = dQ
	bT = cS
	bU = cn
	bV = cm
	bW = EZ
	goto b
k4:
	ab5 = m.Env.PyObject_GetAttr(m, c, EN)
	a = m.M
	eN = ab5
	goto k5
k8:
	aca = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	acb = m.G28
	if aca == acb {
		goto k9
	}
	hW = aJ
	ge = 0
	E4 = -2147483628
	E5 = kg
la:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eN
	acc = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = acd
	eO = Fn11261(m, hW, E5, E4)
	a = m.M
	if ge == 0 {
		goto bc
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < E6 {
		goto bc
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = E7
	if E7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bc:
	E8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < E8 {
		goto eG
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = E9
	if E9 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eG:
	Fa = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Fa {
		goto eH
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Fb
	if Fb != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
eH:
	Fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Fc {
		goto eI
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Fd
	if Fd != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eI:
	Fe = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Fe {
		goto eJ
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Ff
	if Ff != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eJ:
	Fg = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Fg {
		goto eK
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Fh
	if Fh != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eK:
	Fi = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Fi {
		goto eL
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Fj
	if Fj != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
eL:
	Fk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Fk {
		goto eM
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Fl
	if Fl != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eM:
	Fm = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < Fm {
		goto eN
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = Fn
	if Fn != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
eN:
	Fo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Fo {
		goto eO
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = Fp
	if Fp != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
eO:
	Fq = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Fq {
		goto eP
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Fr
	if Fr != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
eP:
	Fs = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Fs {
		goto eQ
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Ft
	if Ft != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eQ:
	Fu = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Fu {
		goto eR
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Fv
	if Fv != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
eR:
	ei = 0
	if eO != 0 {
		goto lb
	}
	Hp = Ee
	Hq = ei
	Hr = h
	goto ce
k6:
	ab6 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[283])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EQ = *(*int32)(unsafe.Add(a, uint32(ab7)+72))
	if EQ == 0 {
		goto lc
	}
	ab8 = m.T0[EQ].(func(*base.Module, int32, int32) int32)(m, c, EP)
	a = m.M
	gd = ab8
ld:
	if gd != 0 {
		goto k8
	}
	eh = 0
	ER = eh
	ES = eh
	ET = eh
	EU = eh
	EV = eh
	EW = eh
	EX = eh
	EY = eN
	EZ = eh
	goto k7
lc:
	ab9 = m.Env.PyObject_GetAttr(m, c, EP)
	a = m.M
	gd = ab9
	goto ld
k9:
	pd = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	E0 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < E0 {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(pe))) = E0 + 1
le:
	E1 = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < E1 {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(pd))) = E1 + 1
lf:
	E2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < E2 {
		goto eS
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E3
	if E3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eS:
	hW = pd
	ge = pe
	E4 = 21
	E5 = b + 48
	goto la
lb:
	if h == 0 {
		goto bd
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Fw {
		goto bd
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Fx
	if Fx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	ace = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[219])))
	acf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(acf)+72))
	if Fz == 0 {
		goto lg
	}
	acg = m.T0[Fz].(func(*base.Module, int32, int32) int32)(m, l0, Fy)
	a = m.M
	co = acg
lh:
	FA = 2187
	if co == 0 {
		ej = FA
		ek = ei
		goto c
	}
	FB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FB {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = FB + 1
li:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	aci = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kR = m.Env.PyObject_VectorcallMethod(m, acj, b+48, int32(-2147483646), int32(0))
	a = m.M
	FC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FC {
		goto be
	}
	pf = FC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pf
	if pf != 0 {
		FE = pf
		goto lj
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FD {
		goto be
	}
	FE = FD
lj:
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = FF
	if FF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
be:
	if kR == 0 {
		ej = FA
		ek = ei
		goto c
	}
	FG = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < FG {
		goto eT
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = FH
	if FH != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
eT:
	ack = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[219])))
	acl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(acl)+72))
	if FJ == 0 {
		goto lk
	}
	acm = m.T0[FJ].(func(*base.Module, int32, int32) int32)(m, l0, FI)
	a = m.M
	cp = acm
ll:
	FK = 2188
	if cp == 0 {
		ej = FK
		ek = ei
		goto c
	}
	FL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FL {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = FL + 1
lm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	aco = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	kS = m.Env.PyObject_VectorcallMethod(m, acp, b+48, int32(-2147483646), int32(0))
	a = m.M
	FM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FM {
		goto bf
	}
	pg = FM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pg
	if pg != 0 {
		FO = pg
		goto ln
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	FN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FN {
		goto bf
	}
	FO = FN
ln:
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = FP
	if FP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bf:
	if kS == 0 {
		ej = FK
		ek = ei
		goto c
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < FQ {
		goto eU
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = FR
	if FR != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
eU:
	acq = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[219])))
	acr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(acr)+72))
	if FT == 0 {
		goto lo
	}
	acs = m.T0[FT].(func(*base.Module, int32, int32) int32)(m, l0, FS)
	a = m.M
	cq = acs
lp:
	FU = 2189
	if cq == 0 {
		ej = FU
		ek = ei
		goto c
	}
	FV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FV {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = FV + 1
lq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	acu = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	kT = m.Env.PyObject_VectorcallMethod(m, acv, b+48, int32(-2147483646), int32(0))
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FW {
		goto bg
	}
	ph = FW + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ph
	if ph != 0 {
		FY = ph
		goto lr
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	FX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FX {
		goto bg
	}
	FY = FX
lr:
	FZ = FY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = FZ
	if FZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bg:
	if kT == 0 {
		ej = FU
		ek = ei
		goto c
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < F0 {
		goto eV
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = F1
	if F1 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
eV:
	acw = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[219])))
	acx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F3 = *(*int32)(unsafe.Add(a, uint32(acx)+72))
	if F3 == 0 {
		goto ls
	}
	acy = m.T0[F3].(func(*base.Module, int32, int32) int32)(m, l0, F2)
	a = m.M
	a3 = acy
lt:
	if a3 != 0 {
		goto lu
	}
	ej = 2190
	ek = ei
	goto c
lg:
	ach = m.Env.PyObject_GetAttr(m, l0, Fy)
	a = m.M
	co = ach
	goto lh
lk:
	acn = m.Env.PyObject_GetAttr(m, l0, FI)
	a = m.M
	cp = acn
	goto ll
lo:
	act = m.Env.PyObject_GetAttr(m, l0, FS)
	a = m.M
	cq = act
	goto lp
ls:
	acz = m.Env.PyObject_GetAttr(m, l0, F2)
	a = m.M
	a3 = acz
	goto lt
lu:
	F4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < F4 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = F4 + 1
lv:
	acA = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[281])))
	acB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F6 = *(*int32)(unsafe.Add(a, uint32(acB)+72))
	if F6 == 0 {
		goto lw
	}
	acC = m.T0[F6].(func(*base.Module, int32, int32) int32)(m, c, F5)
	a = m.M
	gf = acC
lx:
	if gf != 0 {
		goto ly
	}
	aB = 0
	bk = b
	bl = aB
	bm = aB
	aT = a3
	bn = t
	bo = 2190
	bp = aB
	bq = aB
	br = aB
	bs = aB
	bt = aB
	bu = aB
	bv = eO
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = aB
	bM = a3
	bN = aB
	bO = aB
	bP = aB
	bQ = aB
	bR = aB
	bS = aB
	bT = aB
	bU = aB
	bV = aB
	bW = aB
	goto b
lw:
	acD = m.Env.PyObject_GetAttr(m, c, F5)
	a = m.M
	gf = acD
	goto lx
ly:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gf
	acE = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	kU = m.Env.PyObject_VectorcallMethod(m, acF, b+48, int32(-2147483646), int32(0))
	a = m.M
	F7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < F7 {
		goto eW
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = F8
	if F8 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
eW:
	F9 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < F9 {
		goto eX
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Ga
	if Ga != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eX:
	Gb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Gb {
		goto eY
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Gc
	if Gc != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
eY:
	if kU == 0 {
		ej = 2190
		ek = 0
		goto c
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Gd {
		dz = kx
		h = eO
		d = aA
		e = aw
		f = J
		g = I
		l = w
		n = H
		i = G
		j = F
		k = E
		o = A
		p = at
		q = D
		r = C
		s = c
		goto X
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = Ge
	if Ge != 0 {
		dz = kx
		h = eO
		d = aA
		e = aw
		f = J
		g = I
		l = w
		n = H
		i = G
		j = F
		k = E
		o = A
		p = at
		q = D
		r = C
		s = c
		goto X
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
	dz = kx
	h = eO
	d = aA
	e = aw
	f = J
	g = I
	l = w
	n = H
	i = G
	j = F
	k = E
	o = A
	p = at
	q = D
	r = C
	s = c
	goto X
fh:
	Jc = 102944
	goto fi
}
