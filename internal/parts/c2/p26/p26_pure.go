//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p25"
	"unsafe"
)

func Fn498(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+102 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+953204+h<<2+2856))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn719(m *base.Module, l0 int32) int32 {
	a := m.M
	var bk, Bo, b, Bp, jV, Bq, Br, Bs, jW, jX, eI, jY, jZ, j0, j1, j2 int32
	var j3, f1, Bt, Bu, Bv, Bw, f2, f3, j4, Bx, f4, By, f5, Bz, j5, f6 int32
	var j6, j7, f7, j8, j9, f8, au, bl, eJ, ka, kb, f9, BA, BB, cN, eK int32
	var bM, BC, BD, kc, kd, BE, ke, kf, ga, dF, BF, BG, gb, eL, gc, gd int32
	var eM, eN, ge, eO, gf, gg, BH, BI, kg, kh, eP, BJ, eQ, ki, kj, kk int32
	var BK, kl, km, kn, gh, gi, BL, BM, BN, ko, BO, kp, BP, kq, a8, BQ int32
	var kr, BR, ks, ap, kt, BS, BT, BU, ku, gj, BV, BW, BX, BY, gk, BZ int32
	var B0, kv, kw, B1, B2, kx, B3, gl, B4, N, B5, ky, h, B6, B7, B8 int32
	var kz, B9, Ca, Cb, kA, Cc, Cd, Ce, kB, Cf, Cg, Ch, kC, Ci, Cj, Ck int32
	var kD, Cl, Cm, Cn, kE, Co, Cp, Cq, kF, Cr, Cs, Ct, kG, Cu, Cv, Cw int32
	var kH, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL int32
	var CM, CN, gm, kI, kJ, kK, CO, CP, CQ, gn, kL, kM, dG, kN, CR, CS int32
	var gp, kO, kP, CT, CU, CV, gq, kQ, kR, dH, kS, CW, CX, gr, i, kT int32
	var CY, CZ, C0, gs, kU, kV, gt, kW, C1, dI, gu, C2, gv, gw, C3, kX int32
	var gx, kY, C4, C5, C6, gy, kZ, k0, k1, gz, k2, k3, k4, dJ, C7, C8 int32
	var C9, k5, Da, k6, k7, eR, Db, Dc, Dd, k8, De, Df, gA, Dg, Dh, Di int32
	var Dj, Dk, gB, k9, la, lb, lc, gC, ld, le, eS, Dl, Dm, dK, av, gD int32
	var lf, Dn, Do, lg, Dp, Dq, Dr, gE, gF, lh, li, gG, lj, Ds, Dt, Du int32
	var Dv, gH, gI, lk, ll, bN, lm, eT, Dw, Dx, bm, Dy, ln, Dz, lo, DA int32
	var DB, a9, lp, lq, DC, DD, dL, dM, lr, ls, gJ, gK, lt, lu, bO, dN int32
	var eU, eV, dO, lv, lw, lx, DE, DF, cO, gL, ly, lz, gM, DG, DH, dP int32
	var lA, lB, dQ, DI, lC, lD, lE, DJ, gN, aS, DK, lF, gO, lG, lH, DL int32
	var eW, dR, lI, DM, DN, DO, lJ, gP, lK, lL, DP, DQ, gQ, DR, dS, gR int32
	var DS, DT, DU, gS, lM, lN, lO, gT, DV, lP, lQ, lR, lS, DW, DX, DY int32
	var DZ, gU, lT, lU, dT, D0, D1, lV, gV, D2, D3, cP, D4, aq, J, gW int32
	var lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, gX, bP, l7, D5, l8, l9 int32
	var D6, D7, D8, ma, mb, eX, D9, Ea, eY, mc, Eb, md, me, Ec, Ed, Ee int32
	var Ef, Eg, mf, gY, mg, mh, mi, dU, Eh, gZ, mj, Ei, Ej, mk, ml, Ek int32
	var El, Em, En, g0, mm, mn, g1, mo, Eo, Ep, Eq, Er, g2, mp, mq, dV int32
	var Es, Et, mr, eZ, Eu, Ev, ms, Ew, Ex, cQ, Ey, Ez, EA, bQ, bR, g3 int32
	var mt, mu, mv, mw, g4, mx, my, mz, mA, mB, mC, mD, mE, g5, EB, EC int32
	var ED, EE, cR, aT, dW, EF, EG, e0, EH, mF, EI, EJ, EK, EL, EM, bS int32
	var g6, mG, mH, mI, EN, EO, EP, mJ, g7, EQ, mK, mL, g8, ER, ES, dX int32
	var ET, mM, EU, mN, EV, EW, ba, g9, mO, mP, EX, EY, ha, dY, mQ, mR int32
	var hb, hc, mS, mT, bT, e1, e2, EZ, E0, E1, aU, E2, mU, mV, E3, E4 int32
	var E5, E6, mW, mX, mY, mZ, m0, E7, E8, E9, bU, m1, hd, Fa, he, m2 int32
	var m3, m4, m5, m6, hf, Fb, m7, m8, m9, e3, na, Fc, Fd, Fe, nb, nc int32
	var cS, aV, dZ, Ff, Fg, bV, Fh, nd, Fi, Fj, Fk, Fl, Fm, bW, ne, nf int32
	var Fn, Fo, Fp, ng, hg, Fq, nh, ni, nj, Fr, Fs, d0, Ft, nk, Fu, nl int32
	var Fv, Fw, hh, hi, nm, nn, no, hj, Fx, Fy, hk, d1, np, nq, hl, hm int32
	var hn, nr, ns, e4, d2, e5, Fz, FA, FB, aW, ho, nt, nu, nv, FC, FD int32
	var FE, FF, nw, nx, ny, nz, nA, FG, FH, FI, bX, nB, hp, FJ, hq, nC int32
	var nD, nE, nF, hr, FK, nG, nH, nI, e6, nJ, FL, FM, FN, nK, nL, nM int32
	var cT, aX, d3, FO, FP, bY, FQ, nN, FR, FS, FT, FU, FV, nO, nP, nQ int32
	var d4, FW, nR, FX, FY, nS, hs, FZ, nT, nU, ht, F0, F1, bn, F2, nV int32
	var F3, nW, F4, F5, hu, nX, nY, hv, F6, F7, hw, d5, nZ, n0, hx, hy int32
	var hz, n1, n2, d6, e7, e8, F8, F9, Ga, Gb, hA, n3, n4, hB, bZ, Gc int32
	var Gd, Ge, Gf, n5, n6, Gg, e9, n7, n8, n9, oa, Gh, Gi, Gj, cU, b0 int32
	var ob, hC, Gk, hD, oc, od, oe, of, og, oh, hE, Gl, oi, oj, ok, fa int32
	var ol, Gm, Gn, Go, om, on, cV, aY, d7, Gp, Gq, fb, Gr, oo, Gs, Gt int32
	var Gu, Gv, Gw, op, hF, oq, or, os, d8, Gx, ot, Gy, Gz, ou, hG, GA int32
	var ov, ow, d9, GB, GC, bo, GD, ox, GE, oy, GF, GG, bb, oz, oA, GH int32
	var GI, hH, ea, oB, oC, hI, hJ, oD, oE, b1, fc, fd, GJ, GK, GL, GM int32
	var GN, oF, oG, b2, GO, GP, GQ, GR, oH, oI, GS, fe, oJ, oK, oL, oM int32
	var GT, GU, GV, cW, b3, oN, hK, GW, hL, oO, oP, oQ, oR, oS, oT, hM int32
	var GX, oU, oV, oW, bp, oX, GY, GZ, G2, oY, oZ, o0, G8, G9, cX, o1 int32
	var o2, Ha, Hb, Hc, o3, o4, hN, o5, cY, o6, o7, Hd, He, Hf, o8, o9 int32
	var cZ, aZ, eb, Hg, Hh, ff, Hi, pa, Hj, Hk, Hl, Hm, Hn, b4, hO, pb int32
	var pc, pd, Ho, Hp, Hq, pe, hP, Hr, pf, pg, hQ, Hs, Ht, ec, Hu, ph int32
	var Hv, pi, Hw, Hx, bc, hR, pj, pk, Hy, Hz, hS, ed, pl, pm, hT, hU int32
	var pn, po, b5, fg, fh, HA, HB, HC, a0, HD, pp, pq, HE, HF, HG, HH int32
	var pr, ps, pt, pu, pv, HI, HJ, HK, b6, pw, hV, HL, hW, px, py, pz int32
	var pA, pB, hX, HM, pC, pD, pE, fi, pF, HN, HO, HP, pG, pH, c0, a1 int32
	var ee, HQ, HR, b7, HS, pI, HT, HU, HV, HW, HX, b8, pJ, pK, HY, HZ int32
	var H0, pL, hY, H1, pM, pN, pO, H2, H3, ef, H4, pP, H5, pQ, H6, H7 int32
	var hZ, h0, pR, pS, pT, h1, H8, H9, h2, eg, pU, pV, h3, h4, h5, pW int32
	var pX, fj, eh, fk, Ia, Ib, Ic, a2, h6, pY, pZ, p0, Id, Ie, If, Ig int32
	var p1, p2, p3, p4, p5, Ih, Ii, Ij, b9, p6, h7, Ik, h8, p7, p8, p9 int32
	var qa, qb, h9, Il, qc, qd, qe, fl, qf, Im, In, Io, qg, qh, c1, a3 int32
	var ei, Ip, Iq, ca, Ir, qi, Is, It, Iu, Iv, Iw, qj, qk, ql, ej, Ix int32
	var qm, Iy, Iz, qn, ia, IA, qo, qp, ib, IB, IC, bq, ID, qq, IE, qr int32
	var IF, IG, ic, qs, qt, id, IH, II, ie, ek, qu, qv, ig, ih, ii, qw int32
	var qx, el, fm, fn, IJ, IK, IL, IM, ij, qy, qz, ik, cb, IN, IO, IP int32
	var IQ, qA, qB, IR, fo, qC, qD, qE, qF, IS, IT, IU, c2, cc, qG, il int32
	var IV, im, qH, qI, qJ, qK, qL, in, IW, qM, qN, qO, c, qP, IX, IY int32
	var IZ, qQ, qR, qS, I0, I1, em, io, fp, I2, qT, I3, qU, I4, I5, ip int32
	var iq, qV, qW, qX, I6, c3, ir, qY, qZ, q0, q1, q2, I7, I8, I9, q3 int32
	var q4, fq, fr, Ja, Jb, br, Jc, q5, Jd, q6, Je, Jf, is, q7, q8, it int32
	var Jg, Jh, c4, Ji, iu, q9, ra, rb, rc, rd, Jj, Jk, Jl, re, rf, fs int32
	var Jm, Jn, en, ft, Jo, rg, Jp, rh, Jq, Jr, c5, iv, ri, rj, fu, Js int32
	var c6, Jt, rk, rl, rm, rn, Ju, Jv, Jw, ro, rp, bd, c7, Jx, Jy, bs int32
	var Jz, rq, JA, rr, JB, JC, ar, eo, rs, rt, JD, JE, bt, JF, ru, JG int32
	var rv, JH, JI, iw, rw, rx, JJ, JK, bu, JL, ry, JM, rz, JN, JO, ix int32
	var rA, rB, JP, JQ, bv, JR, rC, JS, rD, JT, JU, cd, rE, rF, JV, JW int32
	var bw, JX, rG, JY, rH, JZ, J0, ce, rI, rJ, J1, J2, bx, J3, rK, J4 int32
	var rL, J5, J6, be, rM, rN, J7, J8, by, ae, J9, rO, Ka, rP, Kb, Kc int32
	var cf, af, rQ, rR, Kd, Ke, Kf, Kg, Kh, rS, Ki, Kj, c8, Z, rT, rU int32
	var iy, rV, rW, iz, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int32
	var Kk, Kl, Km, r9, sa, iA, fv, Kn, Ko, bz, Kp, sb, Kq, sc, Kr, Ks int32
	var cg, ag, sd, se, c9, sf, sg, iB, sh, si, Kt, Ku, Kv, sj, sk, fw int32
	var fx, Kw, Kx, bA, sl, Ky, Kz, sm, KA, KB, KC, ch, da, db, dc, dd int32
	var de, sn, so, d, df, sp, sq, iC, sr, KD, KE, KF, ss, st, fy, su int32
	var fz, bB, sv, KG, e, sw, sx, sy, iD, KH, KI, ep, sz, KJ, sA, KK int32
	var dg, iE, sB, sC, sD, sE, KL, eq, sF, KM, sG, KN, sH, iF, sI, sJ int32
	var KO, sK, sL, sM, KP, ci, sN, KQ, sO, sP, sQ, KR, sR, iG, sS, KS int32
	var cj, sT, KT, g, sU, sV, fA, fB, P, iH, sW, KU, ck, sX, KV, j int32
	var sY, sZ, Q, iI, s0, KW, cl, s1, KX, l, s2, s3, aa, iJ, s4, KY int32
	var cm, s5, KZ, o, s6, s7, ah, iK, fC, K0, s8, K1, cn, s9, K2, K int32
	var ta, tb, as, iL, iM, tc, K3, co, td, K4, O, te, tf, aw, iN, tg int32
	var cp, th, K5, R, ti, tj, a4, iO, tk, cq, tl, K6, ab, tm, tn, bf int32
	var iP, to, K7, cr, tp, K8, ai, tq, tr, bC, iQ, ts, K9, cs, tt, La int32
	var at, tu, tv, ct, iR, tw, Lb, cu, tx, Lc, ax, ty, tz, dh, iS, tA int32
	var Ld, cv, tB, Le, a5, tC, tD, er, iT, tE, cw, tF, Lf, bg, tG, tH int32
	var fD, iU, tI, Lg, bD, tJ, Lh, bE, tK, tL, iV, tM, tN, Li, bF, tO int32
	var Lj, di, tP, tQ, tR, tS, Lk, cx, tT, Ll, dj, tU, tV, iW, tW, Lm int32
	var cy, tX, Ln, cz, tY, tZ, iX, iY, t0, iZ, t1, Lo, cA, t2, Lp, dk int32
	var t3, t4, t5, Lq, Lr, Ls, cB, t6, Lt, dl, t7, t8, t9, ua, ub, i0 int32
	var uc, ud, i1, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int32
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, L, uS, uT, uU, uV int32
	var uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, Lu int32
	var Lv, Lw, vb, vc, cC, vd, Lx, Ly, cD, es, Lz, ve, LA, LB, LC, LD int32
	var LE, a6, vf, vg, i2, LF, LG, LH, vh, i3, LI, vi, vj, vk, i4, i5 int32
	var vl, vm, LJ, LK, dm, vn, vo, i6, LL, LM, et, i7, LN, LO, dn, vp int32
	var vq, LP, LQ, LR, vr, vs, vt, vu, vv, i8, LS, vw, vx, vy, i9, LT int32
	var vz, vA, vB, LU, do, vC, vD, fE, vE, vF, vG, LV, LW, LX, vH, vI int32
	var vJ, dp, vK, vL, LY, LZ, L0, vM, vN, dq, dr, vO, ja, L3, vP, vQ int32
	var vR, jb, L4, vS, vT, eu, ev, ew, ds, ex, ey, ez, eA, cE, fF, vU int32
	var vV, eB, jc, jd, je, ac, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5 int32
	var v6, v7, v8, v9, wa, wb, wc, wd, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, S, T, U, V int32
	var W, jf, we, wf, fG, dt, du, dv, dw, jg, dx, dy, dz, dA, dB, wg int32
	var jh, ji, jj, jk, wh, jl, jm, wi, wj, wk, wl, wm, wn, wo, wp, wq int32
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, bh, wN, wO, wP, wQ, wR, wS, wT, wU, wV int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, fH, xa int32
	var L6, Ma, Mb, xb, xc, xd, fI, jn, jo, xe, xf, xg, Mc, Md, jp, jq int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw int32
	var xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM int32
	var xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2 int32
	var x3, a7, x4, x5, x6, x7, x8, jr, js, jt, ju, jv, jw, x9, ya, fJ int32
	var yb, bG, bH, bI, yc, jx, Me, yd, ye, X, jy, jz, jA, cF, aj, ak int32
	var al, eC, am, an, ao, fK, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo int32
	var yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE int32
	var yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, cG, yP, yQ, yR, yS, yT int32
	var yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9 int32
	var za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp int32
	var zq, zr, zs, Mf, Mg, Mh, zt, zu, zv, dC, jB, zw, fL, cH, zx, zy int32
	var zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, Y, ay, n, f int32
	var az, aA, aB, aC, aD, aE, aF, aG, bJ, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, fM, zL, zM, fN, zN, zO, zP, zQ, fO, zR, zS, fP, zT int32
	var zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9 int32
	var Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap int32
	var Aq, fQ, Ar, As, fR, At, Au, Av, Aw, Ax, Ay, Mi, Mj, Mk, Ml, Mm int32
	var eD, eE, Mn, fS, Az, Mo, fT, jC, eF, jD, jE, jF, Mp, Mq, Mr, Ms int32
	var Mt, AA, AB, jG, AC, Mu, fU, AD, bi, jH, cI, AE, aR, AF, AG, jI int32
	var AH, AI, AJ, AK, AL, AM, Mv, Mw, AN, AO, AP, dD, dE, k, fV, AQ int32
	var AR, AS, AT, AU, AV, Mx, cJ, fW, AW, AX, My, bK, AY, Mz, fX, jJ int32
	var eG, jK, jL, jM, MA, AZ, A0, eH, jN, MB, jO, A1, A2, A3, cK, MC int32
	var MD, A4, jP, jQ, ME, bL, fY, jR, fZ, A5, A6, jS, cL, A7, A8, A9 int32
	var Ba, Bb, MF, MG, Bc, MH, Bd, Be, ad, MI, MJ, Bf, cM, MK, Bg, Bh int32
	var Bi, Bj, Bk, ML, f0, MM, Bl, Bm, bj, MN, MO, Bn, jT, jU int32
	var MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY int64
	_, _, _, _, _, _, _, _, _, _, _, _ = Bx, Ee, EK, Fk, FT, Gu, Hl, HV, Iu, LC, Mw, MK
	bk = 0
	Bo = m.G0
	b = Bo - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	Bp = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	if jV == bk {
		goto ee
	}
	if jV == l0 {
		jT = b
		jU = bk
		goto aD
	}
	Bq = m.G1
	Br = m.G6
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	m.Env.PyErr_SetString(m, Bs, Bq+123801)
	a = m.M
	jT = b
	jU = -1
aD:
	m.G0 = jT + 432
	return jU
ee:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jW {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jW + 1
ef:
	jX = m.G1
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1]))) = l0
	eI = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[2]))) = eI
	if eI == 0 {
		goto K
	}
	jY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jY {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jY + 1
eg:
	jZ = m.G1
	j0 = m.Env.PyImport_AddModuleRef(m, jZ+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[3]))) = j0
	if j0 == 0 {
		goto K
	}
	j1 = m.G1
	j2 = m.Env.PyImport_AddModuleRef(m, j1+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[4]))) = j2
	if j2 == 0 {
		goto K
	}
	j3 = 0
	f1 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	Bu = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[3])))
	Bv = m.Env.PyObject_SetAttrString(m, Bt, f1+95811, Bu)
	a = m.M
	if Bv < j3 {
		cH = j3
		goto j
	}
	Bw = m.G7
	f2 = *(*int32)(unsafe.Add(a, uint32(Bw)))
	if f2&-65536 == 51314688 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = int32(uint32(f2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+164))) = int32(uint32(f2)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 64424509443
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f3 + 67009
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f3 + 54375
	j4 = b + 224
	Bx = m.Env.PyOS_snprintf(m, j4, int32(200), f3+72655, b+144)
	a = m.M
	f4 = 0
	By = m.Env.PyErr_WarnEx(m, f4, j4, int32(1))
	a = m.M
	if By < f4 {
		cH = f4
		goto j
	}
eh:
	f5 = 0
	Bz = m.G1
	j5 = m.Env.PyTuple_New(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[5]))) = j5
	if j5 == f5 {
		cH = f5
		goto j
	}
	f6 = 0
	j6 = m.G1
	j7 = m.Env.PyBytes_FromStringAndSize(m, j6+125320, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[6]))) = j7
	if j7 == f6 {
		cH = f6
		goto j
	}
	f7 = 0
	j8 = m.G1
	j9 = m.Env.PyUnicode_FromStringAndSize(m, j8+125320, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[7]))) = j9
	if j9 == f7 {
		cH = f7
		goto j
	}
	f8 = 0
	au = m.Env.PyBytes_FromStringAndSize(m, f8, int32(956))
	a = m.M
	if au == f8 {
		cH = f8
		goto j
	}
	bl = b + 228
	eJ = au + 16
	ka = 0
	kb = ka
	f9 = ka
ei:
	BA = m.G1
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(BA+169264+f9))))
	cN = kb
	eK = BB | 65280
	bM = f9 + 1
ej:
	if eK&1 == 0 {
		goto ek
	}
	BC = m.G1
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(BC+169264+bM))))
	*(*uint8)(unsafe.Add(a, uint32(eJ+cN))) = uint8(BD)
	kc = 1
	eM = cN + kc
	eN = bM + kc
el:
	if 956 <= uint32(eM) {
		goto em
	}
	if eK&512 == 0 {
		kb = eM
		f9 = eN
		goto ei
	}
	cN = eM
	eK = int32(uint32(eK) >> 1)
	bM = eN
	goto ej
f:
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[1])))
	if MO != 0 {
		goto en
	}
	Bn = -1
eo:
	jT = bj
	jU = Bn
	goto aD
g:
	fM = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if fM == 0 {
		goto L
	}
	zL = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < zL {
		goto L
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = zM
	if zM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
L:
	fN = *(*int32)(unsafe.Add(a, uint32(n)+212))
	if fN == 0 {
		goto M
	}
	zN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < zN {
		goto M
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = zO
	if zO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
M:
	if aD == 0 {
		goto N
	}
	zP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < zP {
		goto N
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = zQ
	if zQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+208))
	if fO == 0 {
		goto O
	}
	zR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < zR {
		goto O
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = zS
	if zS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
O:
	fP = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if fP == 0 {
		goto P
	}
	zT = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < zT {
		goto P
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = zU
	if zU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	zV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zV {
		goto Q
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zW
	if zW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	if aQ == 0 {
		goto R
	}
	zX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zX {
		goto R
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zY
	if zY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
R:
	if aC == 0 {
		goto S
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < zZ {
		goto S
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = z0
	if z0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	if aP == 0 {
		goto T
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < z1 {
		goto T
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = z2
	if z2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if aO == 0 {
		goto U
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < z3 {
		goto U
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = z4
	if z4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	if aN == 0 {
		goto V
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < z5 {
		goto V
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = z6
	if z6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	if aM == 0 {
		goto W
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < z7 {
		goto W
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = z8
	if z8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < z9 {
		goto X
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Aa
	if Aa != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if aK == 0 {
		goto Y
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ab {
		goto Y
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Ac
	if Ac != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Y:
	if aJ == 0 {
		goto Z
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Ad {
		goto Z
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Ae
	if Ae != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	if aF == 0 {
		goto aa
	}
	Af = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Af {
		goto aa
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Ag
	if Ag != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	if aI == 0 {
		goto ab
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Ah {
		goto ab
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Ai
	if Ai != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	if aE == 0 {
		goto ac
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Aj {
		goto ac
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Ak
	if Ak != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	if az == 0 {
		goto ad
	}
	Al = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Al {
		goto ad
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Am
	if Am != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if aH == 0 {
		goto ae
	}
	An = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < An {
		goto ae
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Ao
	if Ao != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aA == 0 {
		goto af
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Ap {
		goto af
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Aq
	if Aq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+176))
	if fQ == 0 {
		goto ag
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Ar {
		goto ag
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = As
	if As != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if fR == 0 {
		goto ah
	}
	At = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < At {
		goto ah
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Au
	if Au != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
ah:
	if ay == 0 {
		goto ai
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Av {
		goto ai
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Aw
	if Aw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ai:
	if aG == 0 {
		goto aj
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Ax {
		goto aj
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Ay
	if Ay != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[1])))
	if Mj == 0 {
		goto ep
	}
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[2])))
	if bJ^1|base.B2i32(Ml == 0) != 0 {
		goto h
	}
	Mm = m.G1
	eD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[8])))
	if eE == 0 {
		goto z
	}
	Mn = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[9])))
	if fS < 1 {
		goto aE
	}
	Az = fS + -1
	Mo = *(*int32)(unsafe.Add(a, uint32(eE+Az<<3)+4))
	if Mo < f {
		goto z
	}
	if fS == 1 {
		goto aE
	}
	fT = 0
	jC = Az
eq:
	eF = int32(uint32(jC-fT)>>1) + fT
	jD = *(*int32)(unsafe.Add(a, uint32(eE+eF<<3)+4))
	if f < jD {
		jE = fT
		jF = eF
		goto er
	}
	if f <= jD {
		jG = eF
		goto es
	}
	jE = eF + 1
	jF = jC
er:
	if jE < jF {
		fT = jE
		jC = jF
		goto eq
	}
	AA = eF
	AB = jD
et:
	jG = AA + base.B2i32(AB < f)
es:
	if fS <= jG {
		goto z
	}
	AC = eE + jG<<3
	Mu = *(*int32)(unsafe.Add(a, uint32(AC)+4))
	if Mu != f {
		goto z
	}
	fU = *(*int32)(unsafe.Add(a, uint32(AC)))
	AD = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < AD {
		ad = fU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = AD + 1
	ad = fU
e:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[2])))
	Bf = 0
	cM = m.Env.PyFrame_New(m, eD, ad, MJ, Bf)
	a = m.M
	if cM == Bf {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = f
	MK = m.Env.PyTraceBack_Here(m, cM)
	a = m.M
eu:
	Bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Bg {
		goto aF
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Bh
	if Bh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	if cM == 0 {
		goto h
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < Bi {
		goto h
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = Bj
	if Bj != 0 {
		goto h
	}
	Bk = cM
ev:
	m.Env.X_Py_Dealloc(m, Bk)
	a = m.M
h:
	ML = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[1])))
	if f0 == 0 {
		bj = n
		goto f
	}
	MM = m.G1
	*(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[1]))) = 0
	Bl = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < Bl {
		bj = n
		goto f
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = Bm
	if Bm != 0 {
		bj = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	bj = n
	goto f
aG:
	Y = 0
	ay = zF
	n = b
	f = zG
	az = zH
	aA = zI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	aG = zJ
	bJ = Y
	aH = zK
	aI = Y
	aJ = Y
	aK = Y
	aL = Y
	aM = Y
	aN = Y
	aO = Y
	aP = Y
	aQ = Y
	goto g
aH:
	zE = 0
	zF = zA
	zG = zB
	zH = zE
	zI = zC
	zJ = zD
	zK = zE
	goto aG
aI:
	zA = zx
	zB = zy
	zC = 0
	zD = zz
	goto aH
j:
	zx = cH
	zy = 2
	zz = 0
	goto aI
K:
	cH = 0
	goto j
em:
	if eN != 713 {
		goto ew
	}
	ge = 0
	eO = ge
	gf = ge
	gg = ge
ex:
	BH = m.G1
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(BH+168848+eO))))
	kg = BI & 31
	kh = 0
	eP = m.Env.PyUnicode_DecodeUTF8(m, eJ+gf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eP
	if eP == kh {
		eQ = eP
		goto aJ
	}
	if uint32(gg) < 9 {
		eQ = eP
		goto aJ
	}
	m.Env.PyUnicode_InternInPlace(m, b+224)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eQ = BJ
aJ:
	if eQ != 0 {
		goto ey
	}
	ki = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ki {
		goto aK
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kj
	if kj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	kk = 0
	zx = kk
	zy = 2
	zz = kk
	goto aI
ek:
	kd = bM + 2
	BE = m.G1
	ke = BE + 169264 + bM
	kf = int32(*(*int8)(unsafe.Add(a, uint32(ke))))
	ga = kf & 255
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ke+1))))
	if kf <= -1 {
		goto ez
	}
	gb = kd
	eL = dF
	gc = ga
aL:
	gd = eL + 3
	if gd == 0 {
		goto eA
	}
	base.MemoryCopy(m, eJ+cN, eJ+(cN-(gc+eL))+-3, gd)
eA:
	eM = gd + cN
	eN = gb
	goto el
ez:
	if !(base.I32_extend8_s(dF) < 0) {
		gb = kd
		eL = dF & 31
		gc = dF<<2&384 + ga
		goto aL
	}
	BF = m.G1
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(BF+169264+bM+2))))
	gb = bM + 3
	eL = BG
	gc = dF<<7&16256 + ga
	goto aL
aM:
	fL = 0
	zF = fL
	zG = zt
	zH = zw
	zI = fL
	zJ = fL
	zK = fL
	goto aG
k:
	jB = 0
	zA = jB
	zB = dC
	zC = jB
	zD = jB
	goto aH
ew:
	Mf = m.G1
	Mg = m.G6
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	m.Env.PyErr_SetString(m, Mh, Mf+71636)
	a = m.M
	zt = 2
	zu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zu {
		zw = 0
		goto aM
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zv
	if zv != 0 {
		zw = 0
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	dC = zt
	goto k
eB:
	km = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	gh = 60
eC:
	gi = 2
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL+957236+gh)))
	BN = m.Env.PyObject_Hash(m, BM)
	a = m.M
	if BN == -1 {
		dC = gi
		goto k
	}
	ko = gh + 4
	if ko != 464 {
		gh = ko
		goto eC
	}
	BO = m.G1
	kp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[10]))) = kp
	if kp == 0 {
		dC = gi
		goto k
	}
	BP = m.G1
	kq = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[11]))) = kq
	if kq == 0 {
		dC = gi
		goto k
	}
	a8 = 2
	BQ = m.G1
	kr = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[12]))) = kr
	if kr == 0 {
		dC = a8
		goto k
	}
	BR = m.G1
	ks = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[13]))) = ks
	if ks == 0 {
		dC = a8
		goto k
	}
	ap = 1
	kt = 0
	BS = m.Env.PyErr_Occurred(m)
	a = m.M
	if BS != 0 {
		am = a8
		an = kt
		ao = ap
		goto c
	}
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[14])))
	if BU == 0 {
		goto eD
	}
	ku = 0
	gj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	BW = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[15])))
	BX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[16])))
	BY = m.Env.PyObject_SetAttr(m, BV, BW, BX)
	a = m.M
	if BY < ku {
		aj = a8
		ak = ku
		al = ap
		goto d
	}
eD:
	gk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gk == 0 {
		am = a8
		an = kt
		ao = ap
		goto c
	}
	BZ = m.G1
	B0 = m.Env.PyDict_GetItemString(m, gk, BZ+67009)
	a = m.M
	if B0 != 0 {
		goto eE
	}
	kv = 0
	kw = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	B2 = m.Env.PyDict_SetItemString(m, gk, kw+67009, B1)
	a = m.M
	if B2 < kv {
		am = a8
		an = kv
		ao = ap
		goto c
	}
eE:
	kx = 0
	B3 = Fn720(m)
	a = m.M
	if B3 < kx {
		am = a8
		an = kx
		ao = ap
		goto c
	}
	gl = 0
	B4 = Fn721(m)
	a = m.M
	if B4 < gl {
		am = a8
		an = gl
		ao = ap
		goto c
	}
	N = m.G1
	B5 = m.G1
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[17]))) = ky
	h = *(*int32)(unsafe.Add(a, uint32(ky)))
	if h < 1073741824 {
		goto eF
	}
	B6 = m.G1
	B7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[18]))) = B7
eG:
	B9 = m.G1
	Ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[19]))) = Ca
eH:
	Cc = m.G1
	Cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[20]))) = Cd
eI:
	Cf = m.G1
	Cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[21]))) = Cg
eJ:
	Ci = m.G1
	Cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[22]))) = Cj
eK:
	Cl = m.G1
	Cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[23]))) = Cm
eL:
	Co = m.G1
	Cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[24]))) = Cp
eM:
	Cr = m.G1
	Cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[25]))) = Cs
eN:
	Cu = m.G1
	Cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[26]))) = Cv
eO:
	Cy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Cz
	CA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = CA
	CB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = CB
	CC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = CD
	CE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = CE
	CF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = CF
	CG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = CG
	CH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CH
	CI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = CJ
	CK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = CK
	CL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = CL
	CM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = CM
	CN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = CN
	gm = Fn723(m, b+224, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gm
	kI = 8
	if gm == 0 {
		am = kI
		an = gl
		ao = ap
		goto c
	}
	kJ = 0
	kK = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[2])))
	CP = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[43])))
	CQ = m.Env.PyDict_SetItem(m, CO, CP, gm)
	a = m.M
	if CQ < kJ {
		jy = kI
		jz = kJ
		jA = ap
		goto ak
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kL = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kL {
		goto aO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = kM
	if kM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
aO:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dG
	kN = 12
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[44])))
	gp = Fn724(m, CS, dG, dG)
	a = m.M
	if gp == dG {
		am = kN
		an = dG
		ao = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gp
	kO = 0
	kP = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[2])))
	CU = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[44])))
	CV = m.Env.PyDict_SetItem(m, CT, CU, gp)
	a = m.M
	if CV < kO {
		jy = kN
		jz = kO
		jA = ap
		goto ak
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kQ = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kQ {
		goto aP
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = kR
	if kR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
aP:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dH
	kS = 13
	CW = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[45])))
	gr = Fn724(m, CX, dH, dH)
	a = m.M
	if gr == dH {
		am = kS
		an = dH
		ao = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gr
	i = 0
	kT = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[2])))
	CZ = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[45])))
	C0 = m.Env.PyDict_SetItem(m, CY, CZ, gr)
	a = m.M
	if C0 < i {
		ay = i
		n = b
		f = kS
		az = i
		aA = i
		aB = i
		aC = i
		aD = i
		aE = i
		aF = i
		aG = i
		bJ = ap
		aH = i
		aI = i
		aJ = i
		aK = i
		aL = i
		aM = i
		aN = i
		aO = i
		aP = i
		aQ = i
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	kU = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kU {
		goto aQ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kV
	if kV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aQ:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gt
	kW = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C1
	dI = 1
	gu = 14
	C2 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[45])))
	gv = Fn724(m, C2, b+224, dI)
	a = m.M
	if gv == gt {
		am = gu
		an = gt
		ao = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gv
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gw
	C3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[28])))
	gx = Fn725(m, gv, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gx
	if gx == gw {
		am = gu
		an = gw
		ao = dI
		goto c
	}
	kY = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[2])))
	C6 = m.Env.PyDict_SetItem(m, C5, kX, gx)
	a = m.M
	if C6 < kY {
		jy = gu
		jz = kY
		jA = dI
		goto ak
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < kZ {
		goto aR
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = k0
	if k0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
aR:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k1
	gz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	k2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < k2 {
		goto aS
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = k3
	if k3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k4
	dJ = m.G1
	MP = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MP
	C7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C7
	C8 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C8
	C9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C9
	k5 = 16
	Da = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[48])))
	k6 = Fn724(m, Da, b+224, 5)
	a = m.M
	if k6 == k4 {
		am = k5
		an = k1
		ao = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k6
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k7
	eR = m.G1
	MQ = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = MQ
	Db = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Dd
	k8 = k7
eP:
	De = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Df = *(*int32)(unsafe.Add(a, uint32(b+224+k8<<2)))
	gA = Fn725(m, De, Df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gA
	if gA == 0 {
		goto aT
	}
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[2])))
	Di = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Dj = *(*int32)(unsafe.Add(a, uint32(b+224+Di<<2)))
	Dk = m.Env.PyDict_SetItem(m, Dh, Dj, gA)
	a = m.M
	if Dk < 0 {
		goto aT
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	k9 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < k9 {
		goto aU
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = la
	if la != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	lc = lb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lc
	if lb < 4 {
		k8 = lc
		goto eP
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ld = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < ld {
		goto aV
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = le
	if le != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
aV:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[31])))
	dK = Fn726(m, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dK
	av = 1
	gD = 18
	if dK == eS {
		am = gD
		an = eS
		ao = av
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	Dn = m.G16
	Do = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[33])))
	if lf == Dn {
		goto eQ
	}
	Dp = m.G35
	if lf != Dp {
		goto eR
	}
eQ:
	Dq = Fn727(m, dK, lg)
	a = m.M
	gE = Dq
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	if gE == 0 {
		am = gD
		an = eS
		ao = av
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	lh = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < lh {
		goto aW
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = li
	if li != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aW:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gG
	lj = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[2])))
	Dt = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[33])))
	Du = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Dv = m.Env.PyDict_SetItem(m, Ds, Dt, Du)
	a = m.M
	if gG <= Dv {
		goto eT
	}
	gH = 0
	xl = gH
	xm = gD
	xn = gH
	xo = gG
	xp = gH
	xq = av
eU:
	xr = xl
	xs = xm
	xt = xn
	xu = xo
	xv = xp
	xw = xq
	xx = 0
eV:
	xy = 0
	xz = xr
	xA = xs
	xB = xy
	xC = xt
	xD = xu
	xE = xy
	xF = xv
	xG = xw
	xH = xx
eW:
	xI = xz
	xJ = xA
	xK = xB
	xL = xC
	xM = xD
	xN = xE
	xO = xF
	xP = xG
	xQ = xH
	xR = 0
eX:
	xS = xI
	xT = b
	xU = xJ
	xV = xK
	xW = xL
	xX = xM
	xY = xN
	xZ = 0
	x0 = xO
	x1 = xP
	x2 = xQ
	x3 = xR
eY:
	a7 = 0
	ay = xS
	n = xT
	f = xU
	az = xV
	aA = xW
	aB = xX
	aC = a7
	aD = a7
	aE = xY
	aF = xZ
	aG = x0
	bJ = x1
	aH = x2
	aI = x3
	aJ = a7
	aK = a7
	aL = a7
	aM = a7
	aN = a7
	aO = a7
	aP = a7
	aQ = a7
	goto g
ey:
	BK = m.G1
	*(*int32)(unsafe.Add(a, uint32(BK+957236+eO+60))) = eQ
	kl = gg + 1
	if kl != 101 {
		eO = eO + 4
		gf = gf + kg
		gg = kl
		goto ex
	}
	goto eB
aX:
	zs = 0
	ay = y8
	n = y9
	f = za
	az = zb
	aA = zc
	aB = zs
	aC = zd
	aD = zs
	aE = ze
	aF = zf
	aG = zg
	bJ = zh
	aH = zi
	aI = zj
	aJ = zk
	aK = zl
	aL = zm
	aM = zn
	aN = zo
	aO = zp
	aP = zq
	aQ = zr
	goto g
aY:
	y7 = 0
	y8 = yP
	y9 = yQ
	za = yR
	zb = yS
	zc = yT
	zd = y7
	ze = yU
	zf = yV
	zg = yW
	zh = yX
	zi = yY
	zj = yZ
	zk = y0
	zl = y1
	zm = y2
	zn = y3
	zo = y4
	zp = y5
	zq = y6
	zr = y7
	goto aX
aZ:
	cG = 0
	yP = yE
	yQ = yF
	yR = yG
	yS = yH
	yT = yI
	yU = yJ
	yV = yK
	yW = yL
	yX = yM
	yY = yN
	yZ = yO
	y0 = cG
	y1 = cG
	y2 = cG
	y3 = cG
	y4 = cG
	y5 = cG
	y6 = cG
	goto aY
a0:
	yE = yu
	yF = yv
	yG = yw
	yH = yx
	yI = yy
	yJ = yz
	yK = 0
	yL = yA
	yM = yB
	yN = yC
	yO = yD
	goto aZ
a1:
	yu = ym
	yv = b
	yw = yn
	yx = yo
	yy = yp
	yz = yq
	yA = yr
	yB = ys
	yC = yt
	yD = 0
	goto a0
a2:
	ym = yf
	yn = yg
	yo = yh
	yp = yi
	yq = 0
	yr = yj
	ys = yk
	yt = yl
	goto a1
c:
	fK = 0
	yf = fK
	yg = am
	yh = an
	yi = fK
	yj = fK
	yk = ao
	yl = fK
	goto a2
d:
	eC = 0
	ym = eC
	yn = aj
	yo = eC
	yp = eC
	yq = ak
	yr = eC
	ys = al
	yt = eC
	goto a1
eZ:
	Cw = m.G1
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[26]))) = kH
	*(*int32)(unsafe.Add(a, uint32(kH))) = h + 9
	if h == 1073741815 {
		goto e0
	}
	Cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cx))) = h + 10
e0:
	goto eO
e1:
	Ct = m.G1
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[25]))) = kG
	*(*int32)(unsafe.Add(a, uint32(kG))) = h + 8
	if h < 1073741816 {
		goto eZ
	}
	goto eN
e2:
	Cq = m.G1
	kF = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[24]))) = kF
	*(*int32)(unsafe.Add(a, uint32(kF))) = h + 7
	if h != 1073741817 {
		goto e1
	}
	goto eM
e3:
	Cn = m.G1
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[23]))) = kE
	*(*int32)(unsafe.Add(a, uint32(kE))) = h + 6
	if h < 1073741818 {
		goto e2
	}
	goto eL
e4:
	Ck = m.G1
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[22]))) = kD
	*(*int32)(unsafe.Add(a, uint32(kD))) = h + 5
	if h != 1073741819 {
		goto e3
	}
	goto eK
e5:
	Ch = m.G1
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[21]))) = kC
	*(*int32)(unsafe.Add(a, uint32(kC))) = h + 4
	if h < 1073741820 {
		goto e4
	}
	goto eJ
e6:
	Ce = m.G1
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[20]))) = kB
	*(*int32)(unsafe.Add(a, uint32(kB))) = h + 3
	if h != 1073741821 {
		goto e5
	}
	goto eI
e7:
	Cb = m.G1
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[19]))) = kA
	*(*int32)(unsafe.Add(a, uint32(kA))) = h + 2
	if h < 1073741822 {
		goto e6
	}
	goto eH
eF:
	B8 = m.G1
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[18]))) = kz
	*(*int32)(unsafe.Add(a, uint32(kz))) = h + 1
	if h != 1073741823 {
		goto e7
	}
	goto eG
ak:
	cF = 0
	yE = cF
	yF = b
	yG = jy
	yH = cF
	yI = cF
	yJ = cF
	yK = jz
	yL = cF
	yM = jA
	yN = cF
	yO = cF
	goto aZ
i:
	yc = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[17])))
	Me = m.G5
	*(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[17]))) = Me
	yd = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < yd {
		goto a3
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = ye
	if ye != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
a3:
	X = 0
	ay = X
	n = b
	f = 20
	az = X
	aA = bN
	aB = bG
	aC = bH
	aD = bI
	aE = X
	aF = X
	aG = X
	bJ = av
	aH = X
	aI = X
	aJ = X
	aK = X
	aL = X
	aM = X
	aN = X
	aO = X
	aP = X
	aQ = X
	goto g
A:
	yb = 0
	bG = yb
	bH = fJ
	bI = yb
	goto i
a4:
	ya = 0
	bG = x9
	bH = ya
	bI = ya
	goto i
al:
	yf = jr
	yg = js
	yh = 0
	yi = jt
	yj = ju
	yk = jv
	yl = jw
	goto a2
a5:
	jr = x4
	js = x5
	jt = x6
	ju = x7
	jv = x8
	jw = 0
	goto al
a6:
	xk = 0
	x4 = xk
	x5 = xh
	x6 = xk
	x7 = xi
	x8 = xj
	goto a5
aT:
	xh = k5
	xi = 0
	xj = 1
	goto a6
eR:
	Dr = m.Env.PyObject_GetItem(m, dK, lg)
	a = m.M
	gE = Dr
	goto eS
eT:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lk = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lk {
		goto a7
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = ll
	if ll != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
a7:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bN
	lm = m.Env.PyList_New(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lm
	if lm == bN {
		bG = bN
		bH = bN
		bI = bN
		goto i
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[31])))
	bm = Fn726(m, Dx)
	a = m.M
	if bm == eT {
		x9 = eT
		goto a4
	}
	Dy = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[49])))
	Dz = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(Dz)+72))
	if lo == 0 {
		goto e8
	}
	DA = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, bm, ln)
	a = m.M
	a9 = DA
e9:
	if a9 != 0 {
		goto fa
	}
	bG = eT
	bH = bm
	bI = 0
	goto i
e8:
	DB = m.Env.PyObject_GetAttr(m, bm, ln)
	a = m.M
	a9 = DB
	goto e9
fa:
	lp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lp {
		goto a8
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lq
	if lq != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a8:
	DC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	DD = m.G12
	if DC == DD {
		goto fb
	}
	bO = a9
	dN = 0
	eU = bl
	eV = -2147483648
am:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dN
	dO = Fn728(m, bO, eU, eV)
	a = m.M
	Fn718(m, dN)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lv {
		goto a9
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lw
	if lw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a9:
	if dO != 0 {
		goto fc
	}
	fJ = 0
	goto A
fb:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lr {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lr + 1
fd:
	ls = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ls {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ls + 1
fe:
	gJ = 1
	gK = b + 224
	lt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lt {
		bO = dL
		dN = dM
		eU = gK
		eV = gJ
		goto am
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lu
	if lu != 0 {
		bO = dL
		dN = dM
		eU = gK
		eV = gJ
		goto am
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bO = dL
	dN = dM
	eU = gK
	eV = gJ
	goto am
fc:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lx
	DE = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dO
	cO = Fn728(m, DF, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cO
	Fn718(m, lx)
	a = m.M
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gL
	ly = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ly {
		goto ba
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = lz
	if lz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ba:
	if cO == 0 {
		fJ = gL
		goto A
	}
	gM = 0
	DG = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[11])))
	dP = Fn729(m, cO, DH)
	a = m.M
	if dP == gM {
		bG = gM
		bH = gL
		bI = gM
		goto i
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lA {
		goto bb
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lB
	if lB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bb:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dP
	DI = m.G46
	lC = Fn728(m, DI, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lD {
		gN = lC
		goto ff
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lE
	if lE != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
fg:
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	gN = DJ
ff:
	if gN == 0 {
		fJ = dQ
		goto A
	}
	aS = m.Env.PyObject_GetIter(m, gN)
	a = m.M
	if aS == 0 {
		fJ = dQ
		goto A
	}
	DK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(DK)+112))
	if lF == 0 {
		bG = aS
		bH = dQ
		bI = 0
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	lG = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < lG {
		goto bc
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = lH
	if lH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	DL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eW = DL
fh:
	dR = m.T0[lF].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dR
	if dR != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eW
	lI = m.Env.PyErr_Occurred(m)
	a = m.M
	if lI == 0 {
		goto bd
	}
	DM = m.G25
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = Fn730(m, lI, DN)
	a = m.M
	if DO != 0 {
		goto fj
	}
	x9 = aS
	goto a4
an:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jq
	bG = aS
	bH = 0
	bI = jp
	goto i
fk:
	jp = jn
	jq = fI
	goto an
be:
	xa = m.G1
	L6 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = L6
	Ma = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ma
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fH
	Mb = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	xb = 2
	xc = Mb + xb
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = xc
	xd = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	fI = xd<<25>>31 + int32(uint32(xd)>>(uint(xb)%32))&7
	jn = Fn735(m, b+192, xc, fI)
	a = m.M
	if jn != 0 {
		goto fl
	}
	jp = 0
	jq = fI
	goto an
bd:
	lM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lM {
		goto bf
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lN
	if lN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bf:
	lO = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[17])))
	DV = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[17]))) = DV
	lP = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < lP {
		goto bg
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lQ
	if lQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bg:
	lR = 0
	lS = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	DX = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[30])))
	DY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	DZ = m.Env.PyDict_SetItem(m, DW, DX, DY)
	a = m.M
	if lR <= DZ {
		goto fm
	}
	w7 = 20
	w8 = lR
fn:
	w9 = 0
	x4 = w9
	x5 = w7
	x6 = w8
	x7 = w9
	x8 = av
	goto a5
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
fi:
	lJ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[17]))) = dR
	lK = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < lK {
		gQ = dR
		goto bh
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = lL
	if lL != 0 {
		gQ = dR
		goto bh
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[17])))
	gQ = DQ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	DR = m.G1
	dS = m.Env.PyObject_Repr(m, gQ)
	a = m.M
	if dS == 0 {
		gR = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = gR
		*(*int32)(unsafe.Add(a, uint32(b)+188)) = eW
		bG = aS
		bH = gR
		bI = gR
		goto i
	}
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[7])))
	DT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	DU = m.G27
	if DT == DU {
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = dS
		fH = dS
		goto be
	}
	gS = Fn731(m, dS, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gS
	if gS != 0 {
		fH = gS
		goto be
	}
	jp = 0
	jq = eW
	goto an
fm:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lT = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < lT {
		goto bi
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = lU
	if lU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bi:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dT
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[31])))
	lV = Fn726(m, D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lV
	gV = 21
	if lV == dT {
		aj = gV
		ak = dT
		al = av
		goto d
	}
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[53])))
	cP = Fn726(m, D3)
	a = m.M
	if cP == 0 {
		aj = gV
		ak = dT
		al = av
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cP
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = D4
	aq = m.Env.PyTuple_FromArray(m, b+224, int32(2))
	a = m.M
	if aq == 0 {
		J = 0
		ay = J
		n = b
		f = gV
		az = J
		aA = J
		aB = cP
		aC = J
		aD = J
		aE = dT
		aF = J
		aG = J
		bJ = av
		aH = J
		aI = J
		aJ = J
		aK = J
		aL = J
		aM = J
		aN = J
		aO = J
		aP = J
		aQ = J
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lW = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < lW {
		goto bj
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = lX
	if lX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lY {
		goto bk
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lZ
	if lZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	l1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l1 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = l1 + 1
fo:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < l3 {
		l6 = l2
		goto fp
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = l4
	if l4 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fq:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if 1 < l5 {
		goto bl
	}
	l6 = l5
fp:
	gX = l6
fr:
	bP = *(*int32)(unsafe.Add(a, uint32(aq+16+gX<<2)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < l7 {
		l8 = gX
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = l7 + 1
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	l8 = D5
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l8 + 1
	l9 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[2])))
	D7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[54])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, bP)
	a = m.M
	if 0 <= D8 {
		goto ft
	}
	jl = 21
	jm = bP
bm:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wi
	wj = jl
	wk = jm
	wl = wi
fu:
	wm = 0
	wn = wm
	wo = wj
	wp = wm
	wq = aq
	wr = wk
	ws = wl
	wt = 1
fv:
	wu = wn
	wv = wo
	ww = wp
	wx = wq
	wy = wr
	wz = ws
	wA = wt
	wB = 0
fw:
	wC = 0
	wD = wu
	wE = wv
	wF = wC
	wG = ww
	wH = wx
	wI = wy
	wJ = wC
	wK = wz
	wL = wA
	wM = wB
fx:
	bh = 0
	wN = wD
	wO = wE
	wP = wF
	wQ = wG
	wR = wH
	wS = wI
	wT = wJ
	wU = bh
	wV = wK
	wW = wL
	wX = wM
	wY = bh
	wZ = bh
	w0 = bh
	w1 = bh
	w2 = bh
	w3 = bh
	w4 = bh
	w5 = bh
fy:
	w6 = 0
	ay = wN
	n = b
	f = wO
	az = wP
	aA = wQ
	aB = wR
	aC = w6
	aD = wS
	aE = wT
	aF = wU
	aG = wV
	bJ = wW
	aH = wX
	aI = wY
	aJ = wZ
	aK = w0
	aL = w1
	aM = w2
	aN = w3
	aO = w4
	aP = w5
	aQ = w6
	goto g
ao:
	wh = 0
	xl = wh
	xm = jh
	xn = ji
	xo = jj
	xp = wh
	xq = jk
	goto eU
bl:
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mD {
		goto bn
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mE
	if mE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	g5 = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2])))
	EC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[27])))
	ED = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[55])))
	EE = m.Env.PyDict_SetItem(m, EB, EC, ED)
	a = m.M
	if 0 <= EE {
		goto fz
	}
	w7 = 25
	w8 = mC
	goto fn
ft:
	ma = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ma {
		goto bo
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mb
	if mb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bo:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eX
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[54])))
	eY = Fn726(m, Ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eY
	mc = 22
	if eY == eX {
		jl = mc
		jm = eX
		goto bm
	}
	Eb = m.G5
	if eY == Eb {
		md = 0
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = md
		me = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = me + 20102
		Ec = m.G4
		Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
		Ee = m.Env.PyErr_Format(m, Ed, me+125025, b+128)
		a = m.M
		jh = 22
		ji = md
		jj = aq
		jk = 1
		goto ao
	}
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[56])))
	mf = Fn732(m, eY, Eg, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mf
	if mf == 0 {
		jl = mc
		jm = eX
		goto bm
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mg = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < mg {
		goto bp
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = mh
	if mh != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bp:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mi
	dU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mi
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+188))
fA:
	gZ = 22
	mj = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Ej = Fn733(m, dU, Ei, b+184, b+220, b+212, Eh)
	a = m.M
	switch Ej + 1 {
	case 0:
		bQ = mj
		bR = gZ
		goto l
	case 1:
		goto fB
	default:
	}
	mk = 0
	ml = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[2])))
	El = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[57])))
	Em = *(*int32)(unsafe.Add(a, uint32(b)+220))
	En = m.Env.PyDict_SetItem(m, Ek, El, Em)
	a = m.M
	if En < mk {
		bQ = mk
		bR = gZ
		goto l
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mm = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < mm {
		goto bq
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = mn
	if mn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bq:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g1
	mo = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[2])))
	Ep = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[58])))
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Er = m.Env.PyDict_SetItem(m, Eo, Ep, Eq)
	a = m.M
	if Er < g1 {
		bQ = g1
		bR = gZ
		goto l
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mp = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < mp {
		goto br
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = mq
	if mq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
br:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dV
	Es = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[57])))
	mr = Fn726(m, Et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mr
	eZ = 23
	if mr == dV {
		bQ = dV
		bR = eZ
		goto l
	}
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[30])))
	ms = Fn726(m, Ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ms
	if ms == 0 {
		bQ = dV
		bR = eZ
		goto l
	}
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[58])))
	cQ = Fn726(m, Ex)
	a = m.M
	if cQ == 0 {
		bQ = dV
		bR = eZ
		goto l
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+212))
	EA = m.Env.PyObject_SetItem(m, Ey, cQ, Ez)
	a = m.M
	if 0 <= EA {
		goto fC
	}
	bQ = cQ
	bR = eZ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	wj = bR
	wk = dU
	wl = mj
	goto fu
fB:
	mz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mz {
		goto bs
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mA
	if mA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bs:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if mB < 2 {
		gX = mB
		goto fr
	}
	goto bl
fC:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mt = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < mt {
		goto bt
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = mu
	if mu != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mv {
		goto bu
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mw
	if mw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bu:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mx = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mx {
		goto bv
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = my
	if my != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	goto fA
fz:
	cR = 0
	aT = m.Env.PyList_New(m, cR)
	a = m.M
	if aT == cR {
		bU = cR
		goto B
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[31])))
	e0 = Fn726(m, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	if e0 == dW {
		bU = dW
		goto B
	}
	EH = m.G5
	if e0 != EH {
		goto fD
	}
	mF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = mF + 23007
	EI = m.G4
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	EK = m.Env.PyErr_Format(m, EJ, mF+125025, b)
	a = m.M
	bU = dW
B:
	m1 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[18])))
	Fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[18]))) = Fa
	he = 28
	m2 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < m2 {
		dx = he
		dy = cR
		dz = aT
		dA = bU
		dB = av
		goto o
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = m3
	if m3 != 0 {
		dx = he
		dy = cR
		dz = aT
		dA = bU
		dB = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	dx = he
	dy = cR
	dz = aT
	dA = bU
	dB = av
o:
	wg = 0
	wn = wg
	wo = dx
	wp = dy
	wq = dz
	wr = dA
	ws = wg
	wt = dB
	goto fv
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m4 {
		goto bw
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m5
	if m5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bw:
	m6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[18])))
	Fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[18]))) = Fb
	m7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < m7 {
		goto bx
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = m8
	if m8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bx:
	m9 = 0
	e3 = 1
	na = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[2])))
	Fd = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[34])))
	Fe = m.Env.PyDict_SetItem(m, Fc, Fd, aT)
	a = m.M
	if m9 <= Fe {
		goto fF
	}
	jh = 28
	ji = m9
	jj = aT
	jk = e3
	goto ao
fD:
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[49])))
	bS = Fn732(m, e0, EM, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bS
	if bS == 0 {
		bU = dW
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	mG = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mG {
		goto by
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = mH
	if mH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
by:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mI
	EN = *(*int32)(unsafe.Add(a, uint32(b)+188))
bz:
	EO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	EP = Fn733(m, bS, EO, b+216, 0, b+208, EN)
	a = m.M
	switch EP + 1 {
	case 0:
		goto p
	case 1:
		goto fE
	default:
	}
	mJ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18]))) = EQ
	mK = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < mK {
		goto bA
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = mL
	if mL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bA:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g8
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[45])))
	dX = Fn726(m, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dX
	if dX == g8 {
		goto p
	}
	ET = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[59])))
	EU = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(EU)+72))
	if mN == 0 {
		goto fG
	}
	EV = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, dX, mM)
	a = m.M
	ba = EV
fH:
	if ba == 0 {
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mO = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < mO {
		goto bB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = mP
	if mP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	EX = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	EY = m.G12
	if EX == EY {
		goto fI
	}
	bT = ba
	e1 = -2147483647
	e2 = bl
ap:
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = EZ
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = E1
	aU = Fn728(m, bT, e2, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aU
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn718(m, E2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	mU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mU {
		goto bC
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mV
	if mV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bC:
	if aU == 0 {
		goto p
	}
	E3 = m.G18
	if aU == E3 {
		goto bD
	}
	E4 = m.G17
	if aU == E4 {
		goto bD
	}
	E5 = m.G5
	if aU != E5 {
		goto fJ
	}
bD:
	E6 = m.G18
	mX = base.B2i32(aU == E6)
fK:
	mY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bE:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = m0
	if mX == m0 {
		goto bz
	}
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[18])))
	E9 = Fn734(m, aT, E8)
	a = m.M
	if E9 == 0 {
		goto bz
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	bU = bS
	goto B
fG:
	EW = m.Env.PyObject_GetAttr(m, dX, mM)
	a = m.M
	ba = EW
	goto fH
fI:
	ha = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ha
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < mQ {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = mQ + 1
fL:
	mR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mR {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = mR + 1
fM:
	hb = 2
	hc = b + 224
	mS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mS {
		bT = dY
		e1 = hb
		e2 = hc
		goto ap
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mT
	if mT != 0 {
		bT = dY
		e1 = hb
		e2 = hc
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bT = dY
	e1 = hb
	e2 = hc
	goto ap
fJ:
	mW = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if mW < 0 {
		goto p
	}
	mX = mW
	goto fK
fF:
	nb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nb {
		goto bF
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nc
	if nc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bF:
	cS = 0
	aV = m.Env.PyList_New(m, cS)
	a = m.M
	if aV == cS {
		bX = cS
		goto C
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dZ
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[31])))
	bV = Fn726(m, Fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	if bV == dZ {
		bX = dZ
		goto C
	}
	Fh = m.G5
	if bV != Fh {
		goto fN
	}
	nd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nd + 23007
	Fi = m.G4
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	Fk = m.Env.PyErr_Format(m, Fj, nd+125025, b+16)
	a = m.M
	bX = dZ
C:
	nB = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[19])))
	FJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[19]))) = FJ
	hq = 29
	nC = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nC <= 1073741823 {
		goto fO
	}
	dx = hq
	dy = cS
	dz = aV
	dA = bX
	dB = e3
	goto o
fP:
	nL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nL {
		goto bG
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nM
	if nM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bG:
	cT = 0
	aX = m.Env.PyList_New(m, cT)
	a = m.M
	if aX == cT {
		b0 = cT
		goto D
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d3
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[31])))
	bY = Fn726(m, FP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	if bY == d3 {
		b0 = d3
		goto D
	}
	FQ = m.G5
	if bY != FQ {
		goto fQ
	}
	nN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nN + 23007
	FR = m.G4
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = m.Env.PyErr_Format(m, FS, nN+125025, b+32)
	a = m.M
	b0 = d3
D:
	ob = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[20])))
	Gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[20]))) = Gk
	hD = 30
	oc = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oc {
		S = hD
		T = aX
		U = b0
		V = e6
		W = cT
		goto b
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = od
	if od != 0 {
		S = hD
		T = aX
		U = b0
		V = e6
		W = cT
		goto b
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	S = hD
	T = aX
	U = b0
	V = e6
	W = cT
b:
	jf = 0
	wu = jf
	wv = S
	ww = jf
	wx = T
	wy = U
	wz = jf
	wA = V
	wB = W
	goto fw
fO:
	nK = nC + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = nK
	if nK != 0 {
		dx = hq
		dy = cS
		dz = aV
		dA = bX
		dB = e3
		goto o
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	dx = hq
	dy = cS
	dz = aV
	dA = bX
	dB = e3
	goto o
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	nD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bH:
	nF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[19])))
	FK = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[19]))) = FK
	nG = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < nG {
		goto bI
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = nH
	if nH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bI:
	nI = 0
	e6 = 1
	nJ = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[2])))
	FM = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[35])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, aV)
	a = m.M
	if nI <= FN {
		goto fP
	}
	jh = 29
	ji = nI
	jj = aV
	jk = e6
	goto ao
fN:
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[49])))
	bW = Fn732(m, bV, Fm, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	if bW == 0 {
		bX = dZ
		goto C
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+188))
bK:
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fp = Fn733(m, bW, Fo, b+180, 0, b+204, Fn)
	a = m.M
	switch Fp + 1 {
	case 0:
		goto q
	case 1:
		goto fR
	default:
	}
	ng = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[19])))
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[19]))) = Fq
	nh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < nh {
		goto bL
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = ni
	if ni != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
bL:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nj
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[45])))
	d0 = Fn726(m, Fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	if d0 == nj {
		goto q
	}
	Ft = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[60])))
	Fu = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(Fu)+72))
	if nl == 0 {
		goto fS
	}
	Fv = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, d0, nk)
	a = m.M
	hh = Fv
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hh
	if hh == 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	nm = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < nm {
		goto bM
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = nn
	if nn != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bM:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	hj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fx = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	Fy = m.G12
	if Fx != Fy {
		e4 = -2147483647
		d2 = no
		e5 = bl
		goto aq
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	np = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < np {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = np + 1
fU:
	nq = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < nq {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(hk))) = nq + 1
fV:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hk
	hm = 2
	hn = b + 224
	nr = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < nr {
		e4 = hm
		d2 = d1
		e5 = hn
		goto aq
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = ns
	if ns != 0 {
		e4 = hm
		d2 = d1
		e5 = hn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
	e4 = hm
	d2 = d1
	e5 = hn
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d2
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aW = Fn728(m, FB, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aW
	Fn718(m, d2)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+220))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < nt {
		goto bN
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = nu
	if nu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bN:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nv
	if aW == nv {
		goto q
	}
	FC = m.G18
	if aW == FC {
		goto bO
	}
	FD = m.G17
	if aW == FD {
		goto bO
	}
	FE = m.G5
	if aW != FE {
		goto fW
	}
bO:
	FF = m.G18
	nx = base.B2i32(aW == FF)
fX:
	ny = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ny {
		goto bP
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nz
	if nz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bP:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nA
	if nx == nA {
		goto bK
	}
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[19])))
	FI = Fn734(m, aV, FH)
	a = m.M
	if FI == 0 {
		goto bK
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	bX = bW
	goto C
fS:
	Fw = m.Env.PyObject_GetAttr(m, d0, nk)
	a = m.M
	hh = Fw
	goto fT
fW:
	nw = m.Env.PyObject_IsTrue(m, aW)
	a = m.M
	if nw < 0 {
		goto q
	}
	nx = nw
	goto fX
m:
	jg = 0
	xr = jg
	xs = dt
	xt = jg
	xu = du
	xv = jg
	xw = dv
	xx = dw
	goto eV
bQ:
	fG = 0
	jr = fG
	js = we
	jt = fG
	ju = fG
	jv = wf
	jw = fG
	goto al
fY:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oe
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < of {
		goto bR
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = og
	if og != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bR:
	oh = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[20])))
	Gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[20]))) = Gl
	oi = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < oi {
		goto bS
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = oj
	if oj != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bS:
	ok = 0
	fa = 1
	ol = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[2])))
	Gn = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[36])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, aX)
	a = m.M
	if ok <= Go {
		goto fZ
	}
	dt = 30
	du = aX
	dv = fa
	dw = ok
	goto m
fQ:
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[49])))
	nO = Fn732(m, bY, FV, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nO
	if nO == 0 {
		b0 = d3
		goto D
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nP {
		goto bT
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nQ
	if nQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bT:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	FW = *(*int32)(unsafe.Add(a, uint32(b)+188))
bU:
	nR = 0
	FX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	FY = Fn733(m, d4, FX, b+216, nR, b+220, FW)
	a = m.M
	switch FY + 1 {
	case 0:
		cU = nR
		goto r
	case 1:
		goto fY
	default:
	}
	nS = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[20])))
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[20]))) = FZ
	nT = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < nT {
		goto bV
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = nU
	if nU != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
bV:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ht
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[45])))
	bn = Fn726(m, F1)
	a = m.M
	if bn == ht {
		cU = ht
		goto r
	}
	F2 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[61])))
	F3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(F3)+72))
	if nW == 0 {
		goto f0
	}
	F4 = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, bn, nV)
	a = m.M
	hu = F4
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hu
	if hu != 0 {
		goto f2
	}
	cU = bn
r:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	b0 = d4
	goto D
f3:
	cU = oa
	goto r
f0:
	F5 = m.Env.PyObject_GetAttr(m, bn, nV)
	a = m.M
	hu = F5
	goto f1
f2:
	nX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nX {
		goto bW
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nY
	if nY != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bW:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	F6 = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	F7 = m.G12
	if F6 == F7 {
		goto f4
	}
	d6 = 0
	e7 = -2147483647
	e8 = bl
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d6
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = F9
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Gb = Fn728(m, Ga, e8, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Gb
	Fn718(m, d6)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	n3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < n3 {
		goto bX
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = n4
	if n4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bX:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hB
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bZ == hB {
		cU = hB
		goto r
	}
	Gc = m.G18
	if bZ == Gc {
		goto bY
	}
	Gd = m.G17
	if bZ == Gd {
		goto bY
	}
	Ge = m.G5
	if bZ != Ge {
		goto f5
	}
bY:
	Gf = m.G18
	e9 = bZ
	n7 = base.B2i32(bZ != Gf)
f6:
	n8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < n8 {
		goto bZ
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = n9
	if n9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if n7 != 0 {
		goto bU
	}
	oa = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[20])))
	Gj = Fn734(m, aX, Gi)
	a = m.M
	if Gj == oa {
		goto bU
	}
	goto f3
f4:
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nZ {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = nZ + 1
f7:
	n0 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < n0 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = n0 + 1
f8:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hw
	hy = 2
	hz = b + 224
	n1 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < n1 {
		d6 = d5
		e7 = hy
		e8 = hz
		goto ar
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = n2
	if n2 != 0 {
		d6 = d5
		e7 = hy
		e8 = hz
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	d6 = d5
	e7 = hy
	e8 = hz
	goto ar
f5:
	n5 = 0
	n6 = m.Env.PyObject_IsTrue(m, bZ)
	a = m.M
	if n6 < n5 {
		cU = n5
		goto r
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e9 = Gg
	n7 = base.B2i32(n6 == 0)
	goto f6
fZ:
	om = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < om {
		goto b0
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = on
	if on != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b0:
	cV = 0
	aY = m.Env.PyList_New(m, cV)
	a = m.M
	if aY == cV {
		b3 = cV
		goto E
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[31])))
	fb = Fn726(m, Gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fb
	if fb == d7 {
		b3 = d7
		goto E
	}
	Gr = m.G5
	if fb != Gr {
		goto f9
	}
	oo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oo + 23007
	Gs = m.G4
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	Gu = m.Env.PyErr_Format(m, Gt, oo+125025, b+48)
	a = m.M
	b3 = d7
E:
	oN = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[21])))
	GW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[21]))) = GW
	hL = 31
	oO = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < oO {
		S = hL
		T = aY
		U = b3
		V = fa
		W = cV
		goto b
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = oP
	if oP != 0 {
		S = hL
		T = aY
		U = b3
		V = fa
		W = cV
		goto b
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	S = hL
	T = aY
	U = b3
	V = fa
	W = cV
	goto b
ga:
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oR {
		goto b1
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oS
	if oS != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
b1:
	oT = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[21])))
	GX = m.G5
	*(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[21]))) = GX
	oU = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < oU {
		goto b2
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = oV
	if oV != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
b2:
	oW = 0
	bp = 1
	oX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[2])))
	GZ = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[37])))
	G2 = m.Env.PyDict_SetItem(m, GY, GZ, aY)
	a = m.M
	if oW <= G2 {
		goto gb
	}
	dt = 31
	du = aY
	dv = bp
	dw = oW
	goto m
f9:
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[49])))
	op = Fn732(m, fb, Gw, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = op
	if op == 0 {
		b3 = d7
		goto E
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	oq = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < oq {
		goto b3
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = or
	if or != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
b3:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = os
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = os
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+188))
b4:
	ot = 0
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Gz = Fn733(m, d8, Gy, b+180, ot, b+212, Gx)
	a = m.M
	switch Gz + 1 {
	case 0:
		cW = ot
		goto s
	case 1:
		goto ga
	default:
	}
	ou = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[21])))
	GA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[21]))) = GA
	ov = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < ov {
		goto b5
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ow
	if ow != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
b5:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d9
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[45])))
	bo = Fn726(m, GC)
	a = m.M
	if bo == d9 {
		cW = d9
		goto s
	}
	GD = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[62])))
	GE = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(GE)+72))
	if oy == 0 {
		goto gc
	}
	GF = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, bo, ox)
	a = m.M
	bb = GF
gd:
	if bb != 0 {
		goto ge
	}
	cW = bo
s:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	b3 = d8
	goto E
gf:
	cW = oM
	goto s
gc:
	GG = m.Env.PyObject_GetAttr(m, bo, ox)
	a = m.M
	bb = GG
	goto gd
ge:
	oz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oz {
		goto b6
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oA
	if oA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b6:
	GH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	GI = m.G12
	if GH == GI {
		goto gg
	}
	b1 = bb
	fc = bl
	fd = -2147483647
as:
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = GJ
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = GL
	GM = Fn728(m, b1, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn718(m, GN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oF {
		goto b7
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oG
	if oG != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b7:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b2 == 0 {
		cW = d9
		goto s
	}
	GO = m.G18
	if b2 == GO {
		goto b8
	}
	GP = m.G17
	if b2 == GP {
		goto b8
	}
	GQ = m.G5
	if b2 != GQ {
		goto gh
	}
b8:
	GR = m.G18
	fe = b2
	oJ = base.B2i32(b2 != GR)
gi:
	oK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oK {
		goto b9
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = oL
	if oL != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if oJ != 0 {
		goto b4
	}
	oM = 0
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[21])))
	GV = Fn734(m, aY, GU)
	a = m.M
	if GV == oM {
		goto b4
	}
	goto gf
gg:
	hH = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hH
	ea = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < oB {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = oB + 1
gj:
	oC = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < oC {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = oC + 1
gk:
	hI = 2
	hJ = b + 224
	oD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oD {
		b1 = ea
		fc = hJ
		fd = hI
		goto as
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oE
	if oE != 0 {
		b1 = ea
		fc = hJ
		fd = hI
		goto as
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	b1 = ea
	fc = hJ
	fd = hI
	goto as
gh:
	oH = 0
	oI = m.Env.PyObject_IsTrue(m, b2)
	a = m.M
	if oI < oH {
		cW = oH
		goto s
	}
	GS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fe = GS
	oJ = base.B2i32(oI == 0)
	goto gi
gb:
	oY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < oY {
		goto ca
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oZ
	if oZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ca:
	o0 = 32
	G8 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[37])))
	cX = Fn726(m, G9)
	a = m.M
	if cX == 0 {
		we = o0
		wf = bp
		goto bQ
	}
	o1 = 0
	o2 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[2])))
	Hb = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[38])))
	Hc = m.Env.PyDict_SetItem(m, Ha, Hb, cX)
	a = m.M
	if Hc < o1 {
		da = o0
		db = cX
		dc = bp
		dd = o1
		goto n
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < o3 {
		goto cb
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = o4
	if o4 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cb:
	hN = 0
	o5 = 33
	cY = m.Env.PyList_New(m, hN)
	a = m.M
	if cY == hN {
		aj = o5
		ak = hN
		al = bp
		goto d
	}
	o6 = 0
	o7 = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[2])))
	He = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[39])))
	Hf = m.Env.PyDict_SetItem(m, Hd, He, cY)
	a = m.M
	if Hf < o6 {
		da = o5
		db = cY
		dc = bp
		dd = o6
		goto n
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < o8 {
		goto cc
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = o9
	if o9 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cc:
	cZ = 0
	aZ = m.Env.PyList_New(m, cZ)
	a = m.M
	if aZ == cZ {
		b6 = cZ
		goto F
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eb
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[31])))
	ff = Fn726(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ff
	if ff == eb {
		b6 = eb
		goto F
	}
	Hi = m.G5
	if ff != Hi {
		goto gl
	}
	pa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pa + 23007
	Hj = m.G4
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	Hl = m.Env.PyErr_Format(m, Hk, pa+125025, b+64)
	a = m.M
	b6 = eb
F:
	pw = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[22])))
	HL = m.G5
	*(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[22]))) = HL
	hW = 34
	px = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < px {
		S = hW
		T = aZ
		U = b6
		V = bp
		W = cZ
		goto b
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = py
	if py != 0 {
		S = hW
		T = aZ
		U = b6
		V = bp
		W = cZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	S = hW
	T = aZ
	U = b6
	V = bp
	W = cZ
	goto b
a:
	ay = p
	n = b
	f = q
	az = r
	aA = s
	aB = 0
	aC = t
	aD = u
	aE = v
	aF = w
	aG = x
	bJ = y
	aH = z
	aI = A
	aJ = B
	aK = C
	aL = D
	aM = E
	aN = F
	aO = G
	aP = H
	aQ = I
	goto g
cd:
	wd = 0
	p = vW
	q = vX
	r = vY
	s = vZ
	t = wd
	u = v0
	v = v1
	w = v2
	x = v3
	y = c
	z = v4
	A = v5
	B = v6
	C = v7
	D = v8
	E = v9
	F = wa
	G = wb
	H = wc
	I = wd
	goto a
at:
	ac = 0
	vW = ac
	vX = jc
	vY = ac
	vZ = ac
	v0 = jd
	v1 = je
	v2 = ac
	v3 = ac
	v4 = ac
	v5 = ac
	v6 = ac
	v7 = ac
	v8 = ac
	v9 = ac
	wa = ac
	wb = ac
	wc = ac
	goto cd
ce:
	eB = 0
	wD = eB
	wE = vU
	wF = eB
	wG = eB
	wH = vV
	wI = ar
	wJ = bd
	wK = eB
	wL = c
	wM = eB
	goto fx
G:
	jc = 43
	jd = ar
	je = bd
	goto at
H:
	vU = 43
	vV = fF
	goto ce
t:
	cE = 0
	xS = cE
	xT = b
	xU = ex
	xV = cE
	xW = cE
	xX = ey
	xY = cE
	xZ = ez
	x0 = cE
	x1 = eA
	x2 = cE
	x3 = cE
	goto eY
u:
	ds = 0
	yu = ds
	yv = b
	yw = eu
	yx = ds
	yy = ds
	yz = ds
	yA = ds
	yB = ev
	yC = ds
	yD = ew
	goto a0
gm:
	sn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sn {
		goto cf
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = so
	if so != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ch
	d = 1
	df = Fn723(m, b+224, d)
	a = m.M
	if df == 0 {
		eu = fx
		ev = d
		ew = fw
		goto u
	}
	sp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sp {
		goto cg
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sq
	if sq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cg:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iC
	sr = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[2])))
	KE = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[29])))
	KF = m.Env.PyDict_SetItem(m, KD, KE, df)
	a = m.M
	if KF < iC {
		ex = fx
		ey = df
		ez = iC
		eA = d
		goto t
	}
	ss = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ss {
		goto ch
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = st
	if st != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ch:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fy
	su = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fz
	bB = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bB
	if bB == fy {
		goto gn
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sv {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = sv + 1
gp:
	KG = m.G35
	e = m.Env.PyObject_Vectorcall(m, KG, b+224|4, int32(-2147483648), bB)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sw {
		goto ci
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sx
	if sx != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if e != 0 {
		goto gq
	}
gn:
	xh = 53
	xi = fy
	xj = d
	goto a6
n:
	de = 0
	xI = de
	xJ = da
	xK = de
	xL = de
	xM = db
	xN = de
	xO = de
	xP = dc
	xQ = de
	xR = dd
	goto eX
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pz {
		goto cj
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pA
	if pA != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cj:
	pB = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[22])))
	HM = m.G5
	*(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[22]))) = HM
	pC = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pC {
		goto ck
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = pD
	if pD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
ck:
	pE = 0
	fi = 1
	pF = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[2])))
	HO = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[40])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, aZ)
	a = m.M
	if pE <= HP {
		goto gs
	}
	dt = 34
	du = aZ
	dv = fi
	dw = pE
	goto m
gl:
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[49])))
	b4 = Fn732(m, ff, Hn, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b4
	if b4 == 0 {
		b6 = eb
		goto F
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pb {
		goto cl
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = pc
	if pc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
cl:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pd
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pd
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+188))
cm:
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Hq = Fn733(m, b4, Hp, b+216, 0, b+208, Ho)
	a = m.M
	switch Hq + 1 {
	case 0:
		goto v
	case 1:
		goto gr
	default:
	}
	pe = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[22])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[22]))) = Hr
	pf = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pf {
		goto cn
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pg
	if pg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cn:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hQ
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[45])))
	ec = Fn726(m, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if ec == hQ {
		goto v
	}
	Hu = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[64])))
	Hv = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if pi == 0 {
		goto gt
	}
	Hw = m.T0[pi].(func(*base.Module, int32, int32) int32)(m, ec, ph)
	a = m.M
	bc = Hw
gu:
	if bc == 0 {
		goto v
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	pj = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < pj {
		goto co
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = pk
	if pk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Hz = m.G12
	if Hy == Hz {
		goto gv
	}
	b5 = bc
	fg = -2147483647
	fh = bl
au:
	HA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = HA
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = HC
	a0 = Fn728(m, b5, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a0
	HD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn718(m, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	pp = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pp {
		goto cp
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = pq
	if pq != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cp:
	if a0 == 0 {
		goto v
	}
	HE = m.G18
	if a0 == HE {
		goto cq
	}
	HF = m.G17
	if a0 == HF {
		goto cq
	}
	HG = m.G5
	if a0 != HG {
		goto gw
	}
cq:
	HH = m.G18
	ps = base.B2i32(a0 == HH)
gx:
	pt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pt {
		goto cr
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pu
	if pu != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cr:
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pv
	if ps == pv {
		goto cm
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[22])))
	HK = Fn734(m, aZ, HJ)
	a = m.M
	if HK == 0 {
		goto cm
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	b6 = b4
	goto F
gt:
	Hx = m.Env.PyObject_GetAttr(m, ec, ph)
	a = m.M
	bc = Hx
	goto gu
gv:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hS
	ed = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pl {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = pl + 1
gy:
	pm = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pm {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = pm + 1
gz:
	hT = 2
	hU = b + 224
	pn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pn {
		b5 = ed
		fg = hT
		fh = hU
		goto au
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = po
	if po != 0 {
		b5 = ed
		fg = hT
		fh = hU
		goto au
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	b5 = ed
	fg = hT
	fh = hU
	goto au
gw:
	pr = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if pr < 0 {
		goto v
	}
	ps = pr
	goto gx
gs:
	pG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pG {
		goto cs
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pH
	if pH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	c0 = 0
	a1 = m.Env.PyList_New(m, c0)
	a = m.M
	if a1 == c0 {
		b9 = c0
		goto I
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[31])))
	b7 = Fn726(m, HR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b7
	if b7 == ee {
		b9 = ee
		goto I
	}
	HS = m.G5
	if b7 != HS {
		goto gA
	}
	pI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pI + 23007
	HT = m.G4
	HU = *(*int32)(unsafe.Add(a, uint32(HT)))
	HV = m.Env.PyErr_Format(m, HU, pI+125025, b+80)
	a = m.M
	b9 = ee
I:
	p6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[23])))
	Ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[23]))) = Ik
	h8 = 35
	p7 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < p7 {
		S = h8
		T = a1
		U = b9
		V = fi
		W = c0
		goto b
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = p8
	if p8 != 0 {
		S = h8
		T = a1
		U = b9
		V = fi
		W = c0
		goto b
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	S = h8
	T = a1
	U = b9
	V = fi
	W = c0
	goto b
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p9 {
		goto ct
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qa
	if qa != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ct:
	qb = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[23])))
	Il = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[23]))) = Il
	qc = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < qc {
		goto cu
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = qd
	if qd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
cu:
	qe = 0
	fl = 1
	qf = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[2])))
	In = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[41])))
	Io = m.Env.PyDict_SetItem(m, Im, In, a1)
	a = m.M
	if qe <= Io {
		goto gC
	}
	dt = 35
	du = a1
	dv = fl
	dw = qe
	goto m
gA:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[49])))
	b8 = Fn732(m, b7, HX, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	if b8 == 0 {
		b9 = ee
		goto I
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pJ {
		goto cv
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = pK
	if pK != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	HY = *(*int32)(unsafe.Add(a, uint32(b)+188))
cw:
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	H0 = Fn733(m, b8, HZ, b+180, 0, b+204, HY)
	a = m.M
	switch H0 + 1 {
	case 0:
		goto w
	case 1:
		goto gB
	default:
	}
	pL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[23])))
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[23]))) = H1
	pM = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pM {
		goto cx
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = pN
	if pN != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
cx:
	pO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pO
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[45])))
	ef = Fn726(m, H3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	if ef == pO {
		goto w
	}
	H4 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[65])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(H5)+72))
	if pQ == 0 {
		goto gD
	}
	H6 = m.T0[pQ].(func(*base.Module, int32, int32) int32)(m, ef, pP)
	a = m.M
	hZ = H6
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hZ
	if hZ == 0 {
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pR = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < pR {
		goto cy
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = pS
	if pS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cy:
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pT
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	H8 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	H9 = m.G12
	if H8 != H9 {
		fj = -2147483647
		eh = pT
		fk = bl
		goto av
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pU {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = pU + 1
gF:
	pV = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < pV {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = pV + 1
gG:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h2
	h4 = 2
	h5 = b + 224
	pW = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < pW {
		fj = h4
		eh = eg
		fk = h5
		goto av
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = pX
	if pX != 0 {
		fj = h4
		eh = eg
		fk = h5
		goto av
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	fj = h4
	eh = eg
	fk = h5
av:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eh
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a2 = Fn728(m, Ic, fk, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	Fn718(m, eh)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	pY = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < pY {
		goto cz
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = pZ
	if pZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
cz:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p0
	if a2 == p0 {
		goto w
	}
	Id = m.G18
	if a2 == Id {
		goto cA
	}
	Ie = m.G17
	if a2 == Ie {
		goto cA
	}
	If = m.G5
	if a2 != If {
		goto gH
	}
cA:
	Ig = m.G18
	p2 = base.B2i32(a2 == Ig)
gI:
	p3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < p3 {
		goto cB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = p4
	if p4 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cB:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p5
	if p2 == p5 {
		goto cw
	}
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[23])))
	Ij = Fn734(m, a1, Ii)
	a = m.M
	if Ij == 0 {
		goto cw
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	b9 = b8
	goto I
gD:
	H7 = m.Env.PyObject_GetAttr(m, ef, pP)
	a = m.M
	hZ = H7
	goto gE
gH:
	p1 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if p1 < 0 {
		goto w
	}
	p2 = p1
	goto gI
gC:
	qg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qg {
		goto cC
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qh
	if qh != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cC:
	c1 = 0
	a3 = m.Env.PyList_New(m, c1)
	a = m.M
	if a3 == c1 {
		cc = c1
		goto J
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ei
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[31])))
	ca = Fn726(m, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ca
	if ca == ei {
		cc = ei
		goto J
	}
	Ir = m.G5
	if ca != Ir {
		goto gJ
	}
	qi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qi + 23007
	Is = m.G4
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	Iu = m.Env.PyErr_Format(m, It, qi+125025, b+96)
	a = m.M
	cc = ei
J:
	qG = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[24])))
	IV = m.G5
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[24]))) = IV
	im = 36
	qH = *(*int32)(unsafe.Add(a, uint32(il)))
	if qH <= 1073741823 {
		goto gK
	}
	S = im
	T = a3
	U = cc
	V = fl
	W = c1
	goto b
gL:
	qR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qR {
		goto cD
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qS
	if qS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cD:
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[45])))
	em = Fn726(m, I1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = em
	io = 0
	fp = 39
	if em == io {
		aj = fp
		ak = io
		al = c
		goto d
	}
	I2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[66])))
	I3 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(I3)+72))
	if qU == 0 {
		goto gM
	}
	I4 = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, em, qT)
	a = m.M
	ip = I4
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ip
	if ip == 0 {
		aj = fp
		ak = io
		al = c
		goto d
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	qV = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < qV {
		goto cE
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = qW
	if qW != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cE:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c3 = Fn728(m, I6, b+228, -2147483648)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+212))
	qY = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < qY {
		goto cF
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = qZ
	if qZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cF:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q0
	if c3 == q0 {
		aj = fp
		ak = qX
		al = c
		goto d
	}
	q1 = 0
	q2 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[2])))
	I8 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[67])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, c3)
	a = m.M
	if I9 < q1 {
		da = fp
		db = c3
		dc = c
		dd = q1
		goto n
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < q3 {
		goto cG
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = q4
	if q4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
cG:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fq
	fr = 40
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[45])))
	br = Fn726(m, Jb)
	a = m.M
	if br == fq {
		aj = fr
		ak = fq
		al = c
		goto d
	}
	Jc = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[68])))
	Jd = *(*int32)(unsafe.Add(a, uint32(br)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(Jd)+72))
	if q6 == 0 {
		goto gO
	}
	Je = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, br, q5)
	a = m.M
	is = Je
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = is
	if is == 0 {
		jc = fr
		jd = br
		je = fq
		goto at
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < q7 {
		goto cH
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = q8
	if q8 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cH:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = it
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c4 = Fn728(m, Jh, b+228, -2147483648)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn718(m, Ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	q9 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < q9 {
		goto cI
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = ra
	if ra != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cI:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = rb
	if c4 == rb {
		aj = fr
		ak = it
		al = c
		goto d
	}
	rc = 0
	rd = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[2])))
	Jk = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[69])))
	Jl = m.Env.PyDict_SetItem(m, Jj, Jk, c4)
	a = m.M
	if Jl < rc {
		da = fr
		db = c4
		dc = c
		dd = rc
		goto n
	}
	re = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < re {
		goto cJ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = rf
	if rf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cJ:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[45])))
	en = Fn726(m, Jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = en
	ft = 41
	if en == fs {
		aj = ft
		ak = fs
		al = c
		goto d
	}
	Jo = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[70])))
	Jp = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(Jp)+72))
	if rh == 0 {
		goto gQ
	}
	Jq = m.T0[rh].(func(*base.Module, int32, int32) int32)(m, en, rg)
	a = m.M
	c5 = Jq
gR:
	if c5 == 0 {
		aj = ft
		ak = fs
		al = c
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ri = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < ri {
		goto cK
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rj
	if rj != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cK:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	Js = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Js
	c6 = Fn728(m, c5, b+228, -2147483648)
	a = m.M
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn718(m, Jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	rk = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rk {
		goto cL
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rl
	if rl != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cL:
	if c6 == 0 {
		aj = ft
		ak = fu
		al = c
		goto d
	}
	rm = 0
	rn = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[2])))
	Jv = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[71])))
	Jw = m.Env.PyDict_SetItem(m, Ju, Jv, c6)
	a = m.M
	if Jw < rm {
		da = ft
		db = c6
		dc = c
		dd = rm
		goto n
	}
	ro = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ro {
		goto cM
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rp
	if rp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cM:
	bd = 0
	c7 = 42
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[44])))
	bs = Fn726(m, Jy)
	a = m.M
	if bs == bd {
		aj = c7
		ak = bd
		al = c
		goto d
	}
	Jz = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[72])))
	JA = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(JA)+72))
	if rr == 0 {
		goto gS
	}
	JB = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, bs, rq)
	a = m.M
	ar = JB
gT:
	if ar != 0 {
		goto gU
	}
	eo = 0
	xz = eo
	xA = c7
	xB = eo
	xC = eo
	xD = bs
	xE = bd
	xF = eo
	xG = c
	xH = eo
	goto eW
gK:
	qQ = qH + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = qQ
	if qQ != 0 {
		S = im
		T = a3
		U = cc
		V = fl
		W = c1
		goto b
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	S = im
	T = a3
	U = cc
	V = fl
	W = c1
	goto b
gV:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qJ {
		goto cN
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qK
	if qK != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cN:
	qL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[24])))
	IW = m.G5
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[24]))) = IW
	qM = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qM {
		goto cO
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = qN
	if qN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cO:
	qO = 0
	c = 1
	qP = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[2])))
	IY = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[42])))
	IZ = m.Env.PyDict_SetItem(m, IX, IY, a3)
	a = m.M
	if qO <= IZ {
		goto gL
	}
	dt = 36
	du = a3
	dv = c
	dw = qO
	goto m
gJ:
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[49])))
	qj = Fn732(m, ca, Iw, b+180, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = qj
	if qj == 0 {
		cc = ei
		goto J
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qk {
		goto cP
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ql
	if ql != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cP:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+188))
cQ:
	qm = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Iz = Fn733(m, ej, Iy, b+216, qm, b+220, Ix)
	a = m.M
	switch Iz + 1 {
	case 0:
		c2 = qm
		goto x
	case 1:
		goto gV
	default:
	}
	qn = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[24])))
	IA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[24]))) = IA
	qo = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < qo {
		goto cR
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qp
	if qp != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cR:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ib
	IB = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[45])))
	bq = Fn726(m, IC)
	a = m.M
	if bq == ib {
		c2 = ib
		goto x
	}
	ID = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[73])))
	IE = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if qr == 0 {
		goto gW
	}
	IF = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, bq, qq)
	a = m.M
	ic = IF
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ic
	if ic != 0 {
		goto gY
	}
	c2 = bq
x:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cc = ej
	goto J
gZ:
	c2 = qF
	goto x
gW:
	IG = m.Env.PyObject_GetAttr(m, bq, qq)
	a = m.M
	ic = IG
	goto gX
gY:
	qs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qs {
		goto cS
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qt
	if qt != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cS:
	id = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IH = *(*int32)(unsafe.Add(a, uint32(id)+4))
	II = m.G12
	if IH == II {
		goto g0
	}
	el = 0
	fm = -2147483647
	fn = bl
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = el
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	IM = Fn728(m, IL, fn, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = IM
	Fn718(m, el)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(b)+212))
	qy = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qy {
		goto cT
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = qz
	if qz != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
cT:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ik
	cb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cb == ik {
		c2 = ik
		goto x
	}
	IN = m.G18
	if cb == IN {
		goto cU
	}
	IO = m.G17
	if cb == IO {
		goto cU
	}
	IP = m.G5
	if cb != IP {
		goto g1
	}
cU:
	IQ = m.G18
	fo = cb
	qC = base.B2i32(cb != IQ)
g2:
	qD = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qD {
		goto cV
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = qE
	if qE != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if qC != 0 {
		goto cQ
	}
	qF = 0
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[24])))
	IU = Fn734(m, a3, IT)
	a = m.M
	if IU == qF {
		goto cQ
	}
	goto gZ
g0:
	ie = *(*int32)(unsafe.Add(a, uint32(id)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(id)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qu {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = qu + 1
g3:
	qv = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < qv {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = qv + 1
g4:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ie
	ih = 2
	ii = b + 224
	qw = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < qw {
		el = ek
		fm = ih
		fn = ii
		goto aw
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = qx
	if qx != 0 {
		el = ek
		fm = ih
		fn = ii
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	el = ek
	fm = ih
	fn = ii
	goto aw
g1:
	qA = 0
	qB = m.Env.PyObject_IsTrue(m, cb)
	a = m.M
	if qB < qA {
		c2 = qA
		goto x
	}
	IR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fo = IR
	qC = base.B2i32(qB == 0)
	goto g2
gM:
	I5 = m.Env.PyObject_GetAttr(m, em, qT)
	a = m.M
	ip = I5
	goto gN
gO:
	Jf = m.Env.PyObject_GetAttr(m, br, q5)
	a = m.M
	is = Jf
	goto gP
gQ:
	Jr = m.Env.PyObject_GetAttr(m, en, rg)
	a = m.M
	c5 = Jr
	goto gR
gS:
	JC = m.Env.PyObject_GetAttr(m, bs, rq)
	a = m.M
	ar = JC
	goto gT
gU:
	rs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rs {
		goto cW
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rt
	if rt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cW:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[44])))
	bt = Fn726(m, JE)
	a = m.M
	if bt == 0 {
		jc = c7
		jd = ar
		je = bd
		goto at
	}
	JF = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[74])))
	JG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if rv == 0 {
		goto g5
	}
	JH = m.T0[rv].(func(*base.Module, int32, int32) int32)(m, bt, ru)
	a = m.M
	iw = JH
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iw
	if iw == 0 {
		vU = c7
		vV = bt
		goto ce
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < rw {
		goto cX
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = rx
	if rx != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cX:
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[44])))
	bu = Fn726(m, JK)
	a = m.M
	if bu == 0 {
		goto G
	}
	JL = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[75])))
	JM = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(JM)+72))
	if rz == 0 {
		goto g7
	}
	JN = m.T0[rz].(func(*base.Module, int32, int32) int32)(m, bu, ry)
	a = m.M
	ix = JN
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ix
	if ix == 0 {
		fF = bu
		goto H
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rA {
		goto cY
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rB
	if rB != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cY:
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[44])))
	bv = Fn726(m, JQ)
	a = m.M
	if bv == 0 {
		goto G
	}
	JR = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[76])))
	JS = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rD = *(*int32)(unsafe.Add(a, uint32(JS)+72))
	if rD == 0 {
		goto g9
	}
	JT = m.T0[rD].(func(*base.Module, int32, int32) int32)(m, bv, rC)
	a = m.M
	cd = JT
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	if cd == 0 {
		fF = bv
		goto H
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rE {
		goto cZ
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rF
	if rF != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cZ:
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[44])))
	bw = Fn726(m, JW)
	a = m.M
	if bw == 0 {
		goto G
	}
	JX = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[77])))
	JY = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(JY)+72))
	if rH == 0 {
		goto hb
	}
	JZ = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, bw, rG)
	a = m.M
	ce = JZ
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ce
	if ce == 0 {
		fF = bw
		goto H
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rI {
		goto c0
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rJ
	if rJ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c0:
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[44])))
	bx = Fn726(m, J2)
	a = m.M
	if bx == 0 {
		goto G
	}
	J3 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[78])))
	J4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(J4)+72))
	if rL == 0 {
		goto hd
	}
	J5 = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bx, rK)
	a = m.M
	be = J5
he:
	if be == 0 {
		fF = bx
		goto H
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < rM {
		goto c1
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rN
	if rN != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
c1:
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[44])))
	by = Fn726(m, J8)
	a = m.M
	if by != 0 {
		goto hf
	}
	ae = 0
	vW = ae
	vX = 44
	vY = ae
	vZ = ae
	v0 = ar
	v1 = bd
	v2 = ae
	v3 = ae
	v4 = ae
	v5 = ae
	v6 = ae
	v7 = ae
	v8 = ae
	v9 = ae
	wa = ae
	wb = ae
	wc = be
	goto cd
g5:
	JI = m.Env.PyObject_GetAttr(m, bt, ru)
	a = m.M
	iw = JI
	goto g6
g7:
	JO = m.Env.PyObject_GetAttr(m, bu, ry)
	a = m.M
	ix = JO
	goto g8
g9:
	JU = m.Env.PyObject_GetAttr(m, bv, rC)
	a = m.M
	cd = JU
	goto ha
hb:
	J0 = m.Env.PyObject_GetAttr(m, bw, rG)
	a = m.M
	ce = J0
	goto hc
hd:
	J6 = m.Env.PyObject_GetAttr(m, bx, rK)
	a = m.M
	be = J6
	goto he
hf:
	J9 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[79])))
	Ka = *(*int32)(unsafe.Add(a, uint32(by)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Ka)+72))
	if rP == 0 {
		goto hg
	}
	Kb = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, by, rO)
	a = m.M
	cf = Kb
hh:
	if cf != 0 {
		goto hi
	}
	af = 0
	wN = af
	wO = 44
	wP = af
	wQ = af
	wR = by
	wS = ar
	wT = bd
	wU = af
	wV = af
	wW = c
	wX = af
	wY = af
	wZ = af
	w0 = af
	w1 = af
	w2 = af
	w3 = af
	w4 = af
	w5 = be
	goto fy
hg:
	Kc = m.Env.PyObject_GetAttr(m, by, rO)
	a = m.M
	cf = Kc
	goto hh
hi:
	rQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rQ {
		goto c2
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rR
	if rR != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ar
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Kd
	Ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ke
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cd
	Kf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Kf
	Kg = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Kg
	Kh = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Kh
	rS = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Kj
	c8 = Fn723(m, b+224, 12)
	a = m.M
	if c8 == 0 {
		Z = 0
		p = Z
		q = c7
		r = Z
		s = Z
		t = Z
		u = ar
		v = bd
		w = Z
		x = Z
		y = c
		z = Z
		A = Z
		B = Z
		C = Z
		D = Z
		E = Z
		F = Z
		G = Z
		H = be
		I = cf
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < rT {
		goto c3
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = rU
	if rU != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
c3:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	rV = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < rV {
		goto c4
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = rW
	if rW != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	rX = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < rX {
		goto c5
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = rY
	if rY != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < rZ {
		goto c6
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = r0
	if r0 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < r1 {
		goto c7
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = r2
	if r2 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	r3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < r3 {
		goto c8
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = r4
	if r4 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
c8:
	r5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < r5 {
		goto c9
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = r6
	if r6 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
c9:
	r7 = 0
	r8 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[2])))
	Kl = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[81])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, c8)
	a = m.M
	if Km < r7 {
		ex = c7
		ey = c8
		ez = r7
		eA = c
		goto t
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < r9 {
		goto da
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = sa
	if sa != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
da:
	iA = 0
	fv = 48
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[45])))
	bz = Fn726(m, Ko)
	a = m.M
	if bz == iA {
		eu = fv
		ev = c
		ew = iA
		goto u
	}
	Kp = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[82])))
	Kq = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(Kq)+72))
	if sc == 0 {
		goto hj
	}
	Kr = m.T0[sc].(func(*base.Module, int32, int32) int32)(m, bz, sb)
	a = m.M
	cg = Kr
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cg
	if cg != 0 {
		goto hl
	}
	ag = 0
	yP = ag
	yQ = b
	yR = fv
	yS = ag
	yT = ag
	yU = ag
	yV = ag
	yW = ag
	yX = c
	yY = ag
	yZ = iA
	y0 = ag
	y1 = ag
	y2 = ag
	y3 = ag
	y4 = ag
	y5 = ag
	y6 = bz
	goto aY
hj:
	Ks = m.Env.PyObject_GetAttr(m, bz, sb)
	a = m.M
	cg = Ks
	goto hk
hl:
	sd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sd {
		goto db
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = se
	if se != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
db:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	c9 = Fn728(m, cg, b+228, -2147483648)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sf {
		goto dc
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sg
	if sg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
dc:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iB
	if c9 == iB {
		eu = fv
		ev = c
		ew = iB
		goto u
	}
	sh = 0
	si = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[2])))
	Ku = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[83])))
	Kv = m.Env.PyDict_SetItem(m, Kt, Ku, c9)
	a = m.M
	if Kv < sh {
		ex = fv
		ey = c9
		ez = sh
		eA = c
		goto t
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sj {
		goto dd
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sk
	if sk != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dd:
	fw = 0
	fx = 50
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[31])))
	bA = Fn726(m, Kx)
	a = m.M
	if bA == fw {
		eu = fx
		ev = c
		ew = fw
		goto u
	}
	sl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Ky = m.G16
	Kz = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[84])))
	if sl == Ky {
		goto hm
	}
	KA = m.G35
	if sl != KA {
		goto hn
	}
hm:
	KB = Fn727(m, bA, sm)
	a = m.M
	ch = KB
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ch
	if ch != 0 {
		goto gm
	}
	da = fx
	db = bA
	dc = c
	dd = fw
	goto n
hn:
	KC = m.Env.PyObject_GetItem(m, bA, sm)
	a = m.M
	ch = KC
	goto ho
gq:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sy
	iD = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = KI
	ep = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ep
	if ep == sy {
		goto hp
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sz {
		sA = ep
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = sz + 1
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sA = KJ
hq:
	KK = m.G35
	dg = m.Env.PyObject_Vectorcall(m, KK, b+228, int32(-2147483648), sA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dg
	iE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sB = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < sB {
		goto de
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = sC
	if sC != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if dg != 0 {
		goto hr
	}
hp:
	fA = 59
	fB = 0
ax:
	P = 0
	y8 = P
	y9 = b
	za = fA
	zb = P
	zc = P
	zd = P
	ze = P
	zf = P
	zg = fB
	zh = d
	zi = P
	zj = P
	zk = P
	zl = P
	zm = P
	zn = P
	zo = P
	zp = P
	zq = P
	zr = e
	goto aX
hs:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iH
	sW = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KU
	ck = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[86])))
	if ck == iH {
		goto ht
	}
	sX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sX {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = sX + 1
hu:
	KV = m.G35
	j = m.Env.PyObject_Vectorcall(m, KV, b+228, int32(-2147483648), ck)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sY {
		goto df
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sZ
	if sZ != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
df:
	if j != 0 {
		goto hv
	}
ht:
	Q = 0
	p = Q
	q = 72
	r = Q
	s = Q
	t = Q
	u = g
	v = Q
	w = Q
	x = iH
	y = d
	z = Q
	A = Q
	B = Q
	C = Q
	D = Q
	E = Q
	F = Q
	G = Q
	H = Q
	I = e
	goto a
hr:
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sD
	sE = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KL
	eq = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eq
	if eq == sD {
		goto hw
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sF {
		sG = eq
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = sF + 1
	KM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sG = KM
hx:
	KN = m.G35
	sH = m.Env.PyObject_Vectorcall(m, KN, b+228, int32(-2147483648), sG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sH
	iF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sI = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < sI {
		sK = sH
		goto hy
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = sJ
	if sJ != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
hz:
	KO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	sK = KO
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if sK != 0 {
		goto hA
	}
hw:
	fA = 63
	fB = 0
	goto ax
hA:
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sL
	sM = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KP
	ci = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[86])))
	if ci == sL {
		goto hB
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sN {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = sN + 1
hC:
	KQ = m.G35
	sO = m.Env.PyObject_Vectorcall(m, KQ, b+228, int32(-2147483648), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sO
	sP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sP {
		sR = sO
		goto hD
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sQ
	if sQ != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hE:
	KR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sR = KR
hD:
	if sR != 0 {
		goto hF
	}
hB:
	fA = 66
	fB = 0
	goto ax
hF:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iG
	sS = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KS
	cj = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[86])))
	if cj == iG {
		goto hG
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sT {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = sT + 1
hH:
	KT = m.G35
	g = m.Env.PyObject_Vectorcall(m, KT, b+228, int32(-2147483648), cj)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sU {
		goto dg
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sV
	if sV != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dg:
	if g != 0 {
		goto hs
	}
hG:
	fA = 69
	fB = iG
	goto ax
hv:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iI
	s0 = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KW
	cl = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[86])))
	if cl == iI {
		goto hI
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < s1 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = s1 + 1
hJ:
	KX = m.G35
	l = m.Env.PyObject_Vectorcall(m, KX, b+228, int32(-2147483648), cl)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < s2 {
		goto dh
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = s3
	if s3 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dh:
	if l != 0 {
		goto hK
	}
hI:
	aa = 0
	p = aa
	q = 75
	r = aa
	s = aa
	t = j
	u = g
	v = aa
	w = aa
	x = iI
	y = d
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
	E = aa
	F = aa
	G = aa
	H = aa
	I = e
	goto a
hK:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iJ
	s4 = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = KY
	cm = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[86])))
	if cm == iJ {
		goto hL
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s5 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = s5 + 1
hM:
	KZ = m.G35
	o = m.Env.PyObject_Vectorcall(m, KZ, b+228, int32(-2147483648), cm)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s6 {
		goto di
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = s7
	if s7 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
di:
	if o != 0 {
		goto hN
	}
hL:
	ah = 0
	p = ah
	q = 78
	r = ah
	s = ah
	t = j
	u = g
	v = ah
	w = ah
	x = iJ
	y = d
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = ah
	G = l
	H = ah
	I = e
	goto a
hN:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iK
	fC = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K0
	s8 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s8
	K1 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K1
	cn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[87])))
	if cn == iK {
		goto hO
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < s9 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = s9 + 1
hP:
	K2 = m.G35
	K = m.Env.PyObject_Vectorcall(m, K2, b+224|4, int32(-2147483648), cn)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ta {
		goto dj
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tb
	if tb != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dj:
	if K != 0 {
		goto hQ
	}
hO:
	as = 0
	p = as
	q = 81
	r = as
	s = as
	t = j
	u = g
	v = as
	w = as
	x = iK
	y = d
	z = as
	A = as
	B = as
	C = as
	D = as
	E = as
	F = o
	G = l
	H = as
	I = e
	goto a
hQ:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iL
	iM = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = tc
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = tc
	K3 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = K3
	co = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[88])))
	if co == iL {
		goto hR
	}
	td = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < td {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = td + 1
hS:
	K4 = m.G35
	O = m.Env.PyObject_Vectorcall(m, K4, b+224|4, int32(-2147483648), co)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < te {
		goto dk
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = tf
	if tf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dk:
	if O != 0 {
		goto hT
	}
hR:
	aw = 0
	p = aw
	q = 87
	r = aw
	s = aw
	t = j
	u = g
	v = aw
	w = aw
	x = iL
	y = d
	z = aw
	A = aw
	B = aw
	C = aw
	D = aw
	E = K
	F = o
	G = l
	H = aw
	I = e
	goto a
hT:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iN
	tg = m.G1
	MR = *(*int64)(unsafe.Add(a, uint32(tg)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MR
	cp = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[89])))
	if cp == iN {
		goto hU
	}
	th = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < th {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = th + 1
hV:
	K5 = m.G35
	R = m.Env.PyObject_Vectorcall(m, K5, b+228, int32(-2147483648), cp)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ti {
		goto dl
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tj
	if tj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dl:
	if R != 0 {
		goto hW
	}
hU:
	a4 = 0
	p = iN
	q = 92
	r = a4
	s = a4
	t = j
	u = g
	v = a4
	w = a4
	x = a4
	y = d
	z = a4
	A = a4
	B = a4
	C = a4
	D = O
	E = K
	F = o
	G = l
	H = a4
	I = e
	goto a
hW:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iO
	tk = m.G1
	MS = *(*int64)(unsafe.Add(a, uint32(tk)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MS
	cq = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[89])))
	if cq == iO {
		goto hX
	}
	tl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tl {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = tl + 1
hY:
	K6 = m.G35
	ab = m.Env.PyObject_Vectorcall(m, K6, b+228, int32(-2147483648), cq)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tm {
		goto dm
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tn
	if tn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dm:
	if ab != 0 {
		goto hZ
	}
hX:
	bf = 0
	p = iO
	q = 96
	r = bf
	s = bf
	t = j
	u = g
	v = bf
	w = bf
	x = bf
	y = d
	z = bf
	A = bf
	B = bf
	C = R
	D = O
	E = K
	F = o
	G = l
	H = bf
	I = e
	goto a
hZ:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iP
	to = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K7
	cr = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[86])))
	if cr == iP {
		goto h0
	}
	tp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tp {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = tp + 1
h1:
	K8 = m.G35
	ai = m.Env.PyObject_Vectorcall(m, K8, b+228, int32(-2147483648), cr)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tq {
		goto dn
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tr
	if tr != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dn:
	if ai != 0 {
		goto h2
	}
h0:
	bC = 0
	p = iP
	q = 100
	r = bC
	s = bC
	t = j
	u = g
	v = bC
	w = bC
	x = bC
	y = d
	z = bC
	A = bC
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = bC
	I = e
	goto a
h2:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iQ
	ts = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = K9
	cs = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[86])))
	if cs == iQ {
		goto h3
	}
	tt = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < tt {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = tt + 1
h4:
	La = m.G35
	at = m.Env.PyObject_Vectorcall(m, La, b+228, int32(-2147483648), cs)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < tu {
		goto do
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = tv
	if tv != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
do:
	if at != 0 {
		goto h5
	}
h3:
	ct = 0
	p = iQ
	q = 103
	r = ct
	s = ct
	t = j
	u = g
	v = ct
	w = ai
	x = ct
	y = d
	z = ct
	A = ct
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = ct
	I = e
	goto a
h5:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iR
	tw = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lb
	cu = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[86])))
	if cu == iR {
		goto h6
	}
	tx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < tx {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = tx + 1
h7:
	Lc = m.G35
	ax = m.Env.PyObject_Vectorcall(m, Lc, b+228, int32(-2147483648), cu)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ty {
		goto dp
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = tz
	if tz != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
dp:
	if ax != 0 {
		goto h8
	}
h6:
	dh = 0
	p = iR
	q = 106
	r = dh
	s = dh
	t = j
	u = g
	v = dh
	w = ai
	x = dh
	y = d
	z = dh
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = dh
	I = e
	goto a
h8:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iS
	tA = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Ld
	cv = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[86])))
	if cv == iS {
		goto h9
	}
	tB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tB {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = tB + 1
ia:
	Le = m.G35
	a5 = m.Env.PyObject_Vectorcall(m, Le, b+228, int32(-2147483648), cv)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tC {
		goto dq
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tD
	if tD != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
dq:
	if a5 != 0 {
		goto ib
	}
h9:
	er = 0
	p = iS
	q = 109
	r = er
	s = er
	t = j
	u = g
	v = ax
	w = ai
	x = er
	y = d
	z = er
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = er
	I = e
	goto a
ib:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iT
	tE = m.G1
	MT = *(*int64)(unsafe.Add(a, uint32(tE)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = MT
	cw = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[90])))
	if cw == iT {
		goto ic
	}
	tF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tF {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = tF + 1
id:
	Lf = m.G35
	bg = m.Env.PyObject_Vectorcall(m, Lf, b+228, int32(-2147483648), cw)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tG {
		goto dr
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tH
	if tH != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dr:
	if bg != 0 {
		goto ie
	}
ic:
	fD = 0
	p = iT
	q = 112
	r = a5
	s = fD
	t = j
	u = g
	v = ax
	w = ai
	x = fD
	y = d
	z = fD
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = fD
	I = e
	goto a
ie:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iU
	tI = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lg
	bD = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	if bD == iU {
		goto ig
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tJ {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = tJ + 1
ih:
	Lh = m.G35
	bE = m.Env.PyObject_Vectorcall(m, Lh, b+228, int32(-2147483648), bD)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tK {
		goto ds
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = tL
	if tL != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if bE != 0 {
		goto ii
	}
ig:
	iV = 0
	p = iU
	q = 116
	r = a5
	s = iV
	t = j
	u = g
	v = ax
	w = ai
	x = iV
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = iV
	I = e
	goto a
ii:
	tM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = tM
	tN = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Li
	bF = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	if bF == tM {
		goto ij
	}
	tO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tO {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = tO + 1
ik:
	Lj = m.G35
	di = m.Env.PyObject_Vectorcall(m, Lj, b+228, int32(-2147483648), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	tP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tP {
		goto dt
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tQ
	if tQ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if di != 0 {
		goto il
	}
ij:
	iX = 0
	iY = 119
du:
	t0 = 0
	p = iX
	q = iY
	r = a5
	s = bE
	t = j
	u = g
	v = ax
	w = ai
	x = t0
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = t0
	I = e
	goto a
im:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iZ
	t1 = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lo
	cA = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[86])))
	if cA == iZ {
		goto in
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < t2 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = t2 + 1
io:
	Lp = m.G35
	dk = m.Env.PyObject_Vectorcall(m, Lp, b+228, int32(-2147483648), cA)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < t3 {
		goto dv
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = t4
	if t4 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dv:
	if dk != 0 {
		goto ip
	}
in:
	p = cz
	q = 128
	r = a5
	s = bE
	t = j
	u = g
	v = ax
	w = ai
	x = 0
	y = d
	z = bg
	A = at
	B = ab
	C = R
	D = O
	E = K
	F = o
	G = l
	H = iZ
	I = e
	goto a
il:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = tR
	tS = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lk
	cx = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[86])))
	if cx == tR {
		goto iq
	}
	tT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tT {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = tT + 1
ir:
	Ll = m.G35
	dj = m.Env.PyObject_Vectorcall(m, Ll, b+228, int32(-2147483648), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	tU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tU {
		goto dw
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tV
	if tV != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dw:
	if dj != 0 {
		goto is
	}
iq:
	iX = 0
	iY = 122
	goto du
is:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iW
	tW = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Lm
	cy = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[86])))
	if cy == iW {
		goto it
	}
	tX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < tX {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = tX + 1
iu:
	Ln = m.G35
	cz = m.Env.PyObject_Vectorcall(m, Ln, b+228, int32(-2147483648), cy)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < tY {
		goto dx
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = tZ
	if tZ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dx:
	if cz != 0 {
		goto im
	}
it:
	iX = iW
	iY = 125
	goto du
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	t5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = t5
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Lq
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Lr
	Ls = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[91])))
	if cB != 0 {
		goto iv
	}
	uS = cz
	uT = a5
	uU = bE
	uV = dk
	uW = j
	uX = g
	uY = ax
	uZ = ai
	u0 = bg
	u1 = at
	u2 = ab
	u3 = R
	u4 = O
	u5 = K
	u6 = o
	u7 = l
	u8 = e
iw:
	p = uS
	q = 52
	r = uT
	s = uU
	t = uW
	u = uX
	v = uY
	w = uZ
	x = uV
	y = d
	z = u0
	A = u1
	B = u2
	C = u3
	D = u4
	E = u5
	F = u6
	G = u7
	H = t5
	I = u8
	goto a
ix:
	u9 = 0
	va = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[2])))
	Lv = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[92])))
	Lw = m.Env.PyDict_SetItem(m, Lu, Lv, dl)
	a = m.M
	if u9 <= Lw {
		goto iy
	}
	dt = 52
	du = dl
	dv = d
	dw = u9
	goto m
iv:
	t6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < t6 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = t6 + 1
iz:
	Lt = m.G35
	dl = m.Env.PyObject_Vectorcall(m, Lt, b+224|4, int32(-2147483648), cB)
	a = m.M
	t7 = 0
	Fn718(m, t7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t8 {
		goto dy
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t9
	if t9 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dy:
	ua = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ua {
		goto dz
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ub
	if ub != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	uc = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < uc {
		goto dA
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = ud
	if ud != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ue = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ue {
		goto dB
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = uf
	if uf != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ug = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ug {
		goto dC
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = uh
	if uh != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
dC:
	ui = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ui {
		goto dD
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = uj
	if uj != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dD:
	uk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < uk {
		goto dE
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ul
	if ul != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
dE:
	um = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < um {
		goto dF
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = un
	if un != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dF:
	uo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < uo {
		goto dG
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = up
	if up != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dG:
	uq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < uq {
		goto dH
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ur
	if ur != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dH:
	us = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < us {
		goto dI
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ut
	if ut != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dI:
	uu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < uu {
		goto dJ
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = uv
	if uv != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dJ:
	uw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uw {
		goto dK
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ux
	if ux != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dK:
	uy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < uy {
		goto dL
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uz
	if uz != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dL:
	uA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uA {
		goto dM
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uB
	if uB != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dM:
	uC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uC {
		goto dN
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uD
	if uD != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dN:
	uE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < uE {
		goto dO
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = uF
	if uF != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dO:
	uG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uG {
		goto dP
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uH
	if uH != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dP:
	uI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < uI {
		goto dQ
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = uJ
	if uJ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < uK {
		goto dR
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = uL
	if uL != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < uM {
		goto dS
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uN
	if uN != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dS:
	uO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < uO {
		goto dT
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = uP
	if uP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dT:
	uQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < uQ {
		goto dU
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = uR
	if uR != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dU:
	if dl != 0 {
		goto ix
	}
	L = 0
	uS = L
	uT = L
	uU = L
	uV = L
	uW = L
	uX = L
	uY = L
	uZ = L
	u0 = L
	u1 = L
	u2 = L
	u3 = L
	u4 = L
	u5 = L
	u6 = L
	u7 = L
	u8 = L
	goto iw
iy:
	vb = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < vb {
		goto dV
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = vc
	if vc != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
dV:
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC != 0 {
		goto iA
	}
	dq = 133
	dr = 0
y:
	vO = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[25])))
	L3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[25]))) = L3
	vP = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vP {
		goto dW
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = vQ
	if vQ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
dW:
	vR = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[26])))
	L4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[26]))) = L4
	vS = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < vS {
		goto dX
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = vT
	if vT != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dX:
	jr = dr
	js = dq
	jt = 0
	ju = cC
	jv = d
	jw = 0
	goto al
iA:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = vd
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[92])))
	cD = Fn726(m, Ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	es = 134
	if cD == vd {
		goto dY
	}
	Lz = m.G5
	if cD != Lz {
		goto iB
	}
	ve = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ve + 20102
	LA = m.G4
	LB = *(*int32)(unsafe.Add(a, uint32(LA)))
	LC = m.Env.PyErr_Format(m, LB, ve+125025, b+112)
	a = m.M
dY:
	dq = es
	dr = 0
	goto y
iB:
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[56])))
	a6 = Fn732(m, cD, LE, b+216, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	if a6 == 0 {
		goto dY
	}
	vf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vf {
		goto dZ
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vg
	if vg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dZ:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i2
	Fn718(m, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i2
	LF = *(*int32)(unsafe.Add(a, uint32(b)+188))
iC:
	LG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	LH = Fn733(m, a6, LG, b+180, b+176, b+172, LF)
	a = m.M
	switch LH + 1 {
	case 0:
		dq = es
		dr = a6
		goto y
	case 1:
		goto iD
	default:
	}
	vh = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[25])))
	LI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[25]))) = LI
	vi = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < vi {
		goto d0
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = vj
	if vj != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
d0:
	vk = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[26])))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[26]))) = i5
	vl = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < vl {
		dm = i5
		goto d1
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = vm
	if vm != 0 {
		dm = i5
		goto d1
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
	LJ = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[26])))
	dm = LK
d1:
	vn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vo {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = vo + 1
iE:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dm
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[49])))
	et = m.Env.PyObject_VectorcallMethod(m, LM, b+224, int32(-2147483647), i6)
	a = m.M
	Fn718(m, dm)
	a = m.M
	if et == i6 {
		dq = es
		dr = a6
		goto y
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i7
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = et
	dn = Fn728(m, LO, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	Fn718(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i7
	vp = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < vp {
		goto d2
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = vq
	if vq != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
d2:
	if dn == 0 {
		dq = es
		dr = a6
		goto y
	}
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[25])))
	LR = m.Env.PyDict_SetItem(m, cC, LQ, dn)
	a = m.M
	if LR != 0 {
		dq = es
		dr = a6
		goto y
	}
	vr = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < vr {
		goto d3
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = vs
	if vs != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto iC
iD:
	vt = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vt {
		goto d4
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vu
	if vu != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
d4:
	vv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[25])))
	LS = m.G5
	*(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[25]))) = LS
	vw = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < vw {
		goto d5
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = vx
	if vx != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
d5:
	vy = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[26])))
	LT = m.G5
	*(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[26]))) = LT
	vz = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vz {
		goto d6
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = vA
	if vA != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
d6:
	vB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = vB
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cC
	LU = m.G35
	do = Fn728(m, LU, b+228, -2147483647)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < vC {
		goto d7
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = vD
	if vD != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
d7:
	fE = 1
	vE = 133
	if do == 0 {
		eu = vE
		ev = fE
		ew = vB
		goto u
	}
	vF = 0
	vG = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[2])))
	LW = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[94])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, do)
	a = m.M
	if LX < vF {
		ex = vE
		ey = do
		ez = vF
		eA = fE
		goto t
	}
	vH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vH {
		goto d8
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vI
	if vI != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
d8:
	vJ = 2
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		we = vJ
		wf = fE
		goto bQ
	}
	vK = 0
	vL = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[2])))
	LZ = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[95])))
	L0 = m.Env.PyDict_SetItem(m, LY, LZ, dp)
	a = m.M
	if L0 < vK {
		ex = vJ
		ey = dp
		ez = vK
		eA = fE
		goto t
	}
	vM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < vM {
		bj = b
		goto f
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = vN
	if vN != 0 {
		bj = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	bj = b
	goto f
fl:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	xe = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < xe {
		goto d9
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = xf
	if xf != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
d9:
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xg
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Md = Fn736(m, Mc, jn)
	a = m.M
	if Md == xg {
		eW = fI
		goto fh
	}
	goto fk
z:
	bi = *(*int32)(unsafe.Add(a, uint32(eD)+88))
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(eD)+88)) = jH
	if bi == jH {
		goto iF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	AE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AE {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = AE + 1
iG:
	aR = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if aR == 0 {
		goto ea
	}
	AF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < AF {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = AF + 1
ea:
	AG = m.G1
	jI = m.Env.PyCode_NewEmpty(m, AG+3540, AG+67004, f)
	a = m.M
	if jI != 0 {
		goto iH
	}
	AH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AH {
		goto eb
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = AI
	if AI != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eb:
	AJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < AJ {
		goto ec
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = AK
	if AK != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ec:
	if aR == 0 {
		goto h
	}
	AL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < AL {
		goto h
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = AM
	if AM == 0 {
		Bk = aR
		goto ev
	}
	goto h
aE:
	Mt = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	AA = 0
	AB = Mt
	goto et
ep:
	Mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mp != 0 {
		bj = n
		goto f
	}
	Mq = m.G1
	Mr = m.G3
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	m.Env.PyErr_SetString(m, Ms, Mq+67004)
	a = m.M
	bj = n
	goto f
ay:
	fV = *(*int32)(unsafe.Add(a, uint32(eD)+88))
	*(*int32)(unsafe.Add(a, uint32(eD)+88)) = bi
	if fV == 0 {
		goto az
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < AQ {
		goto az
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = AR
	if AR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
az:
	if dE == 0 {
		goto aA
	}
	AS = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < AS {
		goto aA
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = AT
	if AT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aA:
	if dD == 0 {
		goto aB
	}
	AU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < AU {
		goto aB
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = AV
	if AV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aB:
	Mx = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[8])))
	if cJ != 0 {
		goto iI
	}
	fW = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if fW == 0 {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(fW))) = k
	AW = m.G1
	*(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[8]))) = fW
	*(*int64)(unsafe.Add(a, uint32(AW)+uint32(_consts[9]))) = 274877906945
	AX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < AX {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = AX + 1
	ad = k
	goto e
iF:
	AN = 0
	AO = m.G1
	AP = m.Env.PyCode_NewEmpty(m, AO+3540, AO+67004, f)
	a = m.M
	if AP == AN {
		goto h
	}
	dD = AN
	dE = jH
	k = AP
	goto ay
iH:
	Mv = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if Mv == aR {
		dD = aR
		dE = cI
		k = jI
		goto ay
	}
	Mw = m.Env.PyException_SetTraceback(m, bi, aR)
	a = m.M
	dD = aR
	dE = cI
	k = jI
	goto ay
iI:
	My = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[9])))
	if bK < 1 {
		goto ed
	}
	AY = bK + -1
	Mz = *(*int32)(unsafe.Add(a, uint32(cJ+AY<<3)+4))
	if Mz < f {
		cK = bK
		goto aC
	}
	if bK == 1 {
		goto ed
	}
	fX = 0
	jJ = AY
iJ:
	eG = int32(uint32(jJ-fX)>>1) + fX
	jK = *(*int32)(unsafe.Add(a, uint32(cJ+eG<<3)+4))
	if f < jK {
		jL = fX
		jM = eG
		goto iK
	}
	if f <= jK {
		eH = eG
		goto iL
	}
	jL = eG + 1
	jM = jJ
iK:
	if jL < jM {
		fX = jL
		jJ = jM
		goto iJ
	}
	AZ = eG
	A0 = jK
iM:
	eH = AZ + base.B2i32(A0 < f)
iL:
	if bK <= eH {
		cK = eH
		goto aC
	}
	jN = cJ + eH<<3
	MB = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if MB != f {
		cK = eH
		goto aC
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = k
	A1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A1 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A1 + 1
iN:
	A2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < A2 {
		ad = k
		goto e
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = A3
	if A3 != 0 {
		ad = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	ad = k
	goto e
aC:
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[96])))
	if bK != MD {
		bL = bK
		fY = cJ
		goto iO
	}
	A4 = bK + 64
	jP = m.Env.PyMem_Realloc(m, cJ, A4<<3)
	a = m.M
	if jP == 0 {
		ad = k
		goto e
	}
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[96]))) = A4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[8]))) = jP
	ME = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[9])))
	bL = ME
	fY = jP
iO:
	if bL <= cK {
		Bc = bL
		goto iP
	}
	jR = (bL - cK) & 3
	if jR == 0 {
		jS = bL
		goto iQ
	}
	fZ = bL<<3 + fY + -8
	A5 = jR
iR:
	MU = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(fZ+8))) = MU
	A6 = A5 + -1
	if A6 != 0 {
		fZ = fZ + -8
		A5 = A6
		goto iR
	}
	jS = bL - jR
iQ:
	if 4294967292 < uint32(cK-bL) {
		goto iS
	}
	cL = jS<<3 + fY + -32
	A7 = jS
iT:
	A8 = cL + 24
	MV = *(*int64)(unsafe.Add(a, uint32(A8)))
	*(*int64)(unsafe.Add(a, uint32(cL+32))) = MV
	A9 = cL + 16
	MW = *(*int64)(unsafe.Add(a, uint32(A9)))
	Ba = cL + 8
	MX = *(*int64)(unsafe.Add(a, uint32(Ba)))
	*(*int64)(unsafe.Add(a, uint32(A9))) = MX
	*(*int64)(unsafe.Add(a, uint32(A8))) = MW
	MY = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(Ba))) = MY
	Bb = A7 + -4
	if cK < Bb {
		cL = cL + -32
		A7 = Bb
		goto iT
	}
iS:
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[9])))
	Bc = MG
iP:
	MH = m.G1
	*(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[9]))) = Bc + 1
	Bd = fY + cK<<3
	*(*int32)(unsafe.Add(a, uint32(Bd))) = k
	*(*int32)(unsafe.Add(a, uint32(Bd)+4)) = f
	Be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Be {
		ad = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Be + 1
	ad = k
	goto e
ed:
	MA = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	AZ = 0
	A0 = MA
	goto iM
en:
	Bn = 0
	goto eo
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, BT, b, mR, e9, mS, BU, mT, mU, ds, BV, BW, mV, mW, mX, mY int32
	var mZ, m0, d, m1, m2, m3, m4, BX, hR, BY, dt, m5, m6, BZ, B0, B1 int32
	var m7, hS, bc, B2, m8, B3, m9, B4, B5, hT, na, nb, nc, hU, B6, B7 int32
	var hV, hW, nd, ne, hX, hY, hZ, nf, ng, fa, fb, B8, B9, Ca, fc, nh int32
	var ni, nj, h0, nk, nl, I, h1, nm, Cb, nn, h2, Cc, no, Cd, Ce, bd int32
	var as, np, Cf, nq, Cg, Ch, nr, Ci, fd, ns, nt, h3, nu, nv, du, h4 int32
	var Cj, nw, nx, be, Ck, ny, nz, Cl, Cm, nA, i, nB, Cn, nC, nD, nE int32
	var bf, nF, nG, nH, fe, Co, h5, nI, Cp, h6, h7, nJ, nK, h8, h9, ia int32
	var nL, nM, ff, fg, nN, Cq, Cr, Cs, fh, nO, nP, ib, nQ, nR, nS, fi int32
	var nT, nU, ic, nV, nW, T, ch, dv, Ct, id, bg, Cu, nX, ie, nY, ig int32
	var nZ, Cv, dw, bh, U, Cw, n0, ih, Cx, n1, Cy, Cz, bi, fj, n2, CA int32
	var n3, CB, dx, n4, CC, n5, CD, CE, CF, fk, n6, n7, ii, n8, n9, ij int32
	var oa, ob, oc, ik, CG, od, oe, bj, CH, of, og, CI, CJ, oh, CK, CL int32
	var il, oi, oj, D, ok, CM, ol, om, on, bk, oo, op, oq, fl, CN, im int32
	var or, CO, in, io, os, ot, ip, iq, ir, ou, ov, fm, fn, ow, CP, CQ int32
	var CR, fo, ox, oy, is, oz, oA, oB, oC, it, oD, oE, dy, CS, iu, bl int32
	var CT, oF, iv, oG, iw, oH, CU, dz, aW, aX, bm, oI, CV, oJ, CW, oK int32
	var CX, oL, CY, CZ, bn, oM, oN, C0, oO, oP, C1, C2, oQ, C3, fp, oR int32
	var oS, ix, oT, oU, oV, e, oW, oX, P, iy, C4, C5, C6, iz, oY, oZ int32
	var iA, o0, o1, o2, C7, C8, o3, C9, Da, Db, fq, o4, o5, Dc, Dd, o6 int32
	var iB, o7, o8, o9, De, pa, iC, Df, pb, Dg, Dh, bo, pc, pd, Di, pe int32
	var iD, Dj, Dk, Dl, Dm, iE, pf, pg, ph, pi, pj, pk, aY, pl, Dn, Do int32
	var dA, Dp, Dq, iF, iG, pm, pn, iH, iI, iJ, po, pp, fr, fs, Dr, Ds int32
	var Dt, Du, pq, iK, pr, ps, pt, aZ, Dv, Dw, Dx, Dy, pu, pv, iL, Dz int32
	var DA, dB, pw, DB, DC, iM, iN, px, py, iO, iP, iQ, pz, pA, ft, fu int32
	var DD, DE, DF, DG, pB, iR, pC, pD, pE, h, pF, DH, pG, pH, pI, f int32
	var DI, DJ, DK, N, at, iS, iT, DL, DM, DN, iU, iV, DO, DP, ci, DQ int32
	var pJ, pK, fv, fw, pL, pM, B, iW, pN, pO, pP, DR, pQ, iX, DS, pR int32
	var DT, DU, bp, iY, pS, DV, pT, iZ, DW, DX, DY, DZ, i0, pU, pV, pW int32
	var pX, D0, D1, G, dC, D2, D3, D4, dD, D5, D6, i1, i2, pY, pZ, i3 int32
	var i4, i5, p0, p1, fx, fy, p2, D7, D8, D9, Ea, i6, p3, p4, p5, fz int32
	var p6, p7, i7, p8, p9, qa, dE, Eb, qb, i8, Ec, qc, Ed, Ee, bq, qd int32
	var Ef, qe, fA, Eg, Eh, Ei, Ej, i9, qf, qg, qh, qi, Ek, El, Q, dF int32
	var Em, En, Eo, dG, Ep, Eq, ja, jb, qj, qk, jc, jd, je, ql, qm, fB int32
	var fC, qn, Er, Es, Et, Eu, jf, qo, qp, qq, fD, qr, qs, jg, qt, qu int32
	var qv, dH, qw, Ev, Ew, jh, ji, qx, qy, jj, jk, jl, qz, qA, fE, fF int32
	var Ex, Ey, Ez, EA, qB, jm, qC, qD, qE, qF, br, EB, EC, ED, EE, qG int32
	var qH, EF, fG, qI, qJ, qK, dI, qL, dJ, EG, EH, EI, EJ, qM, bs, EK int32
	var EL, EM, EN, qN, qO, EO, fH, qP, qQ, qR, qS, qT, qU, EP, qV, EQ int32
	var qW, ER, ES, dK, qX, fI, ET, qY, EU, EV, EW, qZ, EX, EY, q0, jn int32
	var q1, q2, fJ, EZ, q3, E0, fK, fL, q4, E1, q5, jo, fM, jp, E2, E3 int32
	var dL, E4, E5, jq, jr, q6, q7, js, jt, ju, q8, q9, fN, fO, E6, E7 int32
	var E8, E9, jv, ra, rb, rc, rd, Fa, Fb, jw, re, rf, Fc, jx, rg, rh int32
	var ri, a0, Fd, Fe, Ff, Fg, rj, rk, aD, fP, rl, Fh, Fi, rm, jy, Fj int32
	var rn, jz, Fk, ro, Fl, Fm, jA, Fn, rp, jB, Fo, rq, Fp, Fq, jC, Fr int32
	var Fs, Ft, Fu, rr, rs, rt, Fv, Fw, ru, jD, Fx, rv, jE, Fy, rw, Fz int32
	var FA, bt, jF, FB, FC, jG, jH, rx, ry, jI, jJ, jK, rz, rA, fQ, fR int32
	var FD, FE, dM, rB, FF, rC, FG, jL, FH, rD, rE, jM, rF, rG, rH, jN int32
	var rI, rJ, rK, rL, cj, a1, rM, rN, fS, FI, FJ, jO, rO, rP, a2, J int32
	var rQ, rR, au, dN, av, jP, FK, FL, jQ, jR, rS, rT, jS, jT, jU, rU int32
	var rV, fT, fU, FM, FN, FO, FP, a3, rW, FQ, FR, FS, jV, rX, rY, jW int32
	var rZ, r0, r1, r2, r3, r4, r5, jX, r6, r7, r8, r9, dO, FT, FU, FV int32
	var fV, fW, dP, FW, bu, FX, FY, FZ, F0, F1, F2, F3, sa, sb, jY, sc int32
	var F4, ck, sd, F5, F6, dQ, F7, se, F8, sf, F9, Ga, jZ, j0, sg, sh int32
	var j1, Gb, Gc, j2, j3, si, sj, j4, j5, j6, sk, sl, fX, fY, Gd, Ge int32
	var dR, Gf, j7, sm, sn, so, sp, sq, sr, fZ, cl, Gg, Gh, Gi, ss, st int32
	var su, Gj, Gk, Gl, Gm, Gn, Go, cm, sv, Gp, Gq, Gr, sw, Gs, sx, Gt int32
	var sy, sz, sA, f0, Gu, sB, sC, dS, sD, Gv, sE, Gw, sF, Gx, Gy, j8 int32
	var j9, sG, Gz, sH, GA, sI, ka, GB, sJ, GC, GD, a4, GE, GF, sK, sL int32
	var kb, sM, sN, kc, sO, sP, sQ, GG, GH, sR, kd, sS, sT, ke, sU, sV int32
	var sW, GI, GJ, sX, kf, sY, sZ, kg, s0, s1, kh, s2, s3, GK, s4, g int32
	var aE, GL, s5, ki, GM, s6, GN, GO, aF, kj, kk, GP, s7, GQ, s8, GR int32
	var GS, kl, s9, ta, km, GT, GU, GV, tb, kn, tc, td, ko, kp, GW, te int32
	var GX, GY, GZ, G2, tf, G3, G6, kq, tg, G7, f1, f2, f3, G8, G9, Ha int32
	var th, bv, aw, kr, dT, Hb, ti, Hc, tj, Hd, He, bw, tk, tl, Hf, ks int32
	var f4, Hg, Hh, aG, kt, Hi, tm, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr int32
	var Hs, Ht, dU, ku, tn, to, y, z, Hu, tp, Hv, tq, Hw, Hx, aH, tr int32
	var ts, Hy, tt, tu, Hz, kv, HA, HB, HC, tv, tw, kw, f5, HD, HE, HF int32
	var dV, f6, HG, tx, HH, ty, HI, HJ, kx, ky, tz, tA, tB, kz, HK, HL int32
	var kA, dW, tC, tD, kB, kC, kD, tE, tF, cn, f7, f8, HM, HN, dX, tG int32
	var HO, tH, HP, HQ, kE, tI, tJ, tK, kF, tL, tM, tN, tO, kG, tP, tQ int32
	var kH, tR, HR, tS, kI, HS, tT, HT, HU, f9, tU, HV, kJ, HW, HX, HY int32
	var HZ, kK, tV, tW, tX, ga, tY, tZ, t0, gb, dY, H0, H1, H2, H3, co int32
	var H4, H5, H6, dZ, t1, H7, t2, H8, H9, Ia, Ib, kL, t3, t4, t5, t6 int32
	var kM, t7, t8, t9, A, ua, kN, Ic, Id, ub, Ie, If, uc, gc, ud, Ig int32
	var Ih, a5, Ii, ue, Ij, uf, Ik, Il, kO, ug, uh, Im, ui, In, uj, Io int32
	var Ip, ax, gd, uk, ul, Iq, um, kP, Ir, un, Is, It, d0, uo, kQ, Iu int32
	var up, Iv, Iw, Ix, kR, Iy, Iz, bx, kS, uq, ur, us, IA, IB, ge, ut int32
	var IC, uu, kT, kU, uv, ID, uw, kV, IE, ux, IF, IG, cp, uy, IH, II int32
	var IJ, uz, kW, IK, uA, uB, IL, IM, kX, uC, uD, uE, kY, kZ, uF, uG int32
	var IN, IO, E, uH, k0, IP, IQ, k1, k2, uI, uJ, k3, k4, k5, uK, uL int32
	var gf, gg, IR, IS, IT, a6, uM, IU, IV, IW, uN, uO, k6, uP, uQ, uR int32
	var uS, uT, uU, uV, k7, uW, uX, C, uY, d1, IX, IY, aI, IZ, uZ, k8 int32
	var I0, u0, I1, I2, aJ, u1, I3, u2, gh, I4, I5, cq, I6, u3, u4, I7 int32
	var I8, k9, cr, u5, u6, la, lb, u7, u8, by, gi, gj, I9, Ja, Jb, u9 int32
	var va, vb, vc, lc, bz, vd, Jc, ve, ld, Jd, vf, Je, Jf, ay, vg, gk int32
	var Jg, Jh, Ji, vh, vi, F, vj, gl, gm, Jj, Jk, aK, Jl, Jm, cs, d2 int32
	var vk, vl, le, lf, vm, vn, bA, d3, gn, gp, Jn, Jo, Jp, vo, vp, lg int32
	var H, vq, vr, vs, Jq, vt, lh, Jr, vu, Js, Jt, V, vv, vw, Ju, vx int32
	var Jv, vy, Jw, Jx, gq, Jy, bB, vz, Jz, JA, JB, li, vA, vB, vC, vD int32
	var vE, vF, lj, K, lk, ll, lm, JC, JD, a7, JE, vG, JF, vH, JG, JH int32
	var ln, vI, vJ, vK, d4, bC, lo, JI, JJ, a8, JK, vL, JL, vM, JM, JN int32
	var lp, vN, vO, lq, JO, JP, lr, ls, vP, vQ, lt, lu, lv, vR, vS, gr int32
	var gs, JQ, JR, JS, JT, gt, lw, vT, vU, ct, vV, JU, JV, vW, vX, lx int32
	var vY, JW, vZ, ly, lz, v0, v1, gu, d5, JX, JY, v2, gv, JZ, lA, v3 int32
	var lB, v4, v5, lC, gw, J0, lD, v6, J1, J2, J3, lE, v7, v8, J4, J5 int32
	var gx, v9, J6, wa, lF, J7, wb, J8, J9, cu, lG, Ka, wc, Kb, wd, Kc int32
	var Kd, lH, lI, we, wf, wg, Ke, wh, lJ, Kf, wi, Kg, Kh, lK, lL, wj int32
	var wk, wl, lM, Ki, Kj, cv, lN, wm, wn, lO, lP, lQ, wo, wp, gy, d6 int32
	var gz, Kk, Kl, Km, d7, wq, Kn, wr, Ko, Kp, ws, wt, wu, wv, lR, ww int32
	var wx, lS, wy, wz, lT, wA, wB, lU, wC, wD, wE, az, wF, wG, lV, wH int32
	var Kq, wI, lW, Kr, wJ, Ks, Kt, bD, lX, wK, Ku, wL, gA, Kv, Kw, Kx int32
	var Ky, lY, wM, wN, wO, Kz, lZ, KA, KB, KC, KD, l3, wP, wQ, cw, wR int32
	var wS, gB, KE, KF, d8, KG, KH, l4, l5, wT, wU, l6, l7, l8, wV, wW int32
	var gC, gD, KI, KJ, KK, KL, KM, KN, wX, l9, wY, wZ, w0, cx, w1, w2 int32
	var w3, KO, w4, ma, KP, w5, KQ, KR, bE, w6, KS, w7, mb, KT, KU, KV int32
	var KW, mc, w8, w9, gE, xa, KX, KY, KZ, K0, K1, d9, xb, xc, xd, xe int32
	var md, K2, K3, K4, K5, K6, ea, xf, xg, xh, xi, me, xj, mf, bF, xk int32
	var K7, xl, K8, xm, K9, La, gF, mg, Lb, aL, aM, xn, xo, xp, xq, mh int32
	var gG, eb, aN, aO, aP, ec, mi, mj, mk, ml, xr, xs, cy, cz, cA, cB int32
	var gH, xt, Lc, Ld, xu, xv, Le, xw, mm, xx, xy, xz, Lf, Lg, cC, ed int32
	var xA, xB, mn, mo, xC, xD, a9, gI, ee, gJ, Lh, xE, Li, ef, xF, Lj int32
	var xG, Lk, mp, xH, xI, mq, xJ, xK, xL, xM, xN, xO, gK, mr, xP, xQ int32
	var xR, cD, cE, cF, cG, xS, xT, xU, cH, cI, cJ, cK, ba, xV, xW, xX int32
	var eg, eh, ei, xY, xZ, gL, gM, cL, cM, cN, aQ, k, v, l, n, o int32
	var p, q, r, s, t, u, w, x, Ll, bb, Lm, Ln, Lo, Lp, Lq, Lr int32
	var x0, Ls, Lt, Lu, ms, aA, x1, x2, mt, x3, x4, x5, Lv, Lw, Lx, Ly int32
	var Lz, mu, x6, x7, x8, LA, LB, LC, LD, mv, LE, LF, LG, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, LH, aR, LI, LJ, LK, LL, LM, LN, x9 int32
	var ya, LO, LP, LQ, mw, aS, yb, yc, mx, yd, ye, yf, LR, LS, LT, LU int32
	var LV, my, yg, yh, LW, LX, LY, LZ, mz, L0, L7, L8, L9, cO, Ma, Mb int32
	var Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, ej, yi, yj, yk, yl, Mk, mA, Ml int32
	var Mm, Mn, Mo, Mp, ek, el, em, en, eo, ep, eq, er, es, et, Mq, Mr int32
	var gX, ym, yn, Ms, mB, yo, yp, yq, yr, bG, ys, aT, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, yt, Mt, yu, mC, Mu, yv, Mv int32
	var Mw, bH, yw, yx, Mx, yy, mD, My, Mz, MA, MB, mE, yz, yA, yB, yC int32
	var yD, yE, yF, W, yG, yH, yI, yJ, yK, aB, yL, R, yM, yN, yO, yP int32
	var yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, eu, ev, y2, y3 int32
	var y4, y5, y6, y7, y8, aC, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, cP, bV, bW, MC, aU, MD, ME, MF, MG, MH, MI, y9, MJ int32
	var MK, ML, mF, aV, za, zb, mG, zc, zd, ze, MM, MN, MO, MP, MQ, mH int32
	var zf, zg, MR, MS, MT, MU, mI, MV, MW, mJ, MX, MY, bX, bY, bZ, b0 int32
	var hb, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, MZ int32
	var zh, M0, zi, M1, M2, M3, zj, M4, M5, M6, M7, cQ, zk, zl, M8, zm int32
	var M9, zn, zo, O, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, mK, eJ, eK, zp, hc, zq, zr, zs, zt, zu, zv, Na, Nb, hd, zw int32
	var zx, zy, zz, Nc, zA, Nd, zB, Ne, X, Y, c, Z, cf, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, he, zC, zD int32
	var zE, hf, zF, zG, zH, hg, zI, zJ, zK, hh, zL, zM, zN, hi, zO, zP int32
	var zQ, hj, zR, zS, zT, hk, zU, zV, zW, zX, Nf, Ng, Nh, hl, Ni, zY int32
	var Nj, Nk, Nl, zZ, Nm, Nn, No, Np, aq, z0, z1, mL, z2, z3, z4, Nq int32
	var Nr, Ns, Nt, Nu, mM, z5, z6, Nv, Nw, Nx, Ny, mN, z7, hm, z8, z9 int32
	var Aa, Ab, Ac, Ad, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, hn, Ae, Af, Ag, ho, Ah, Ai, Aj int32
	var hp, Ak, Al, Am, An, hq, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN int32
	var Nz, NA, AO, NB, NC, ND, NE, cR, AP, AQ, AR, AS, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, AT int32
	var AU, AV, AW, cg, L, e5, e6, e7, mO, AX, AY, AZ, A0, A1, A2, S int32
	var hr, hs, ht, ar, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, A3, A4, hL, A5, A6, hM, A7, A8, hN, A9, Ba int32
	var hO, Bb, Bc, hP, Bd, Be, hQ, Bf, Bg, Bh, db, dc, dd, mP, e8, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, mQ, dq, dr, Bi, Bj int32
	var Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz int32
	var BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP int32
	var BQ, BR int32
	var BS int64
	_, _, _, _ = BV, EW, GZ, Ix
	j = 0
	BT = m.G0
	b = BT - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	mR = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[97])))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[98])))
	if mS < 1 {
		goto a8
	}
	BU = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	if BU != 16 {
		goto a8
	}
	mT = m.G1
	mU = mS + -1
	*(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[98]))) = mU
	ds = *(*int32)(unsafe.Add(a, uint32(mT+1000052+mU<<2)+uint32(_consts[99])))
	BS = 0
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = BS
	*(*int64)(unsafe.Add(a, uint32(ds))) = BS
	BV = m.Env.PyObject_Init(m, ds, e9)
	a = m.M
	m.Env.PyObject_GC_Track(m, ds)
	a = m.M
	d = ds
eb:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m1 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m1 + 1
ec:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < m2 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = m2 + 1
ed:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = m3
	m4 = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[100])))
	hR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[101])))
	BY = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, BX, hR, BY)
	a = m.M
	if dt == m3 {
		goto ee
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < m5 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = m5 + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dt
	bc = dt
eg:
	B2 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[102])))
	B3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(B3)+72))
	if m9 == 0 {
		goto eh
	}
	B4 = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, bc, m8)
	a = m.M
	hT = B4
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hT
	na = 1971
	if hT != 0 {
		goto ej
	}
	e5 = 0
	e6 = d
	e7 = na
r:
	mO = 0
	AX = e5
	AY = e6
	AZ = e7
	A0 = mO
	A1 = mO
	A2 = mO
ek:
	S = 0
	hr = AX
	hs = l1
	ht = S
	ar = b
	hu = AY
	hv = AZ
	hw = A0
	hx = S
	hy = A1
	hz = A2
	hA = S
	hB = S
	hC = S
	hD = S
	hE = S
	hF = S
	hG = S
	hH = S
	hI = S
	hJ = S
B:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+204))
	if hK == 0 {
		goto C
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < A3 {
		goto C
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = A4
	if A4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
C:
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+200))
	if hL == 0 {
		goto D
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < A5 {
		goto D
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = A6
	if A6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
D:
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if hM == 0 {
		goto E
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < A7 {
		goto E
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = A8
	if A8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
E:
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+192))
	if hN == 0 {
		goto F
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < A9 {
		goto F
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Ba
	if Ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
F:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+148))
	if hO == 0 {
		goto G
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Bb {
		goto G
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Bc
	if Bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
G:
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	if hP == 0 {
		goto H
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Bd {
		goto H
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Be
	if Be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
H:
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	if hQ == 0 {
		goto I
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Bf {
		goto I
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Bg
	if Bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
I:
	Bh = m.G1
	Fn5700(m, Bh+77352, hv, Bh+3818)
	a = m.M
	db = hr
	dc = hs
	dd = ht
	mP = ar
	e8 = hu
	de = hw
	df = hx
	dg = hy
	dh = hz
	di = hA
	dj = hB
	dk = hC
	dl = hD
	dm = hE
	dn = hF
	do = hG
	dp = hH
	mQ = 0
	dq = hI
	dr = hJ
a9:
	if df == 0 {
		goto J
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Bi {
		goto J
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Bj
	if Bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
J:
	if di == 0 {
		goto K
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Bk {
		goto K
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Bl
	if Bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
K:
	if dq == 0 {
		goto L
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Bm {
		goto L
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Bn
	if Bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
L:
	if dd == 0 {
		goto M
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Bo {
		goto M
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Bp
	if Bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
M:
	if dj == 0 {
		goto N
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Bq {
		goto N
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Br
	if Br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
N:
	if dk == 0 {
		goto O
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Bs {
		goto O
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Bt
	if Bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
O:
	if dr == 0 {
		goto P
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bu {
		goto P
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bv
	if Bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
P:
	if dl == 0 {
		goto Q
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Bw {
		goto Q
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Bx
	if Bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
Q:
	if dp == 0 {
		goto R
	}
	By = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < By {
		goto R
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Bz
	if Bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
R:
	if dm == 0 {
		goto S
	}
	BA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < BA {
		goto S
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = BB
	if BB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
S:
	if do == 0 {
		goto T
	}
	BC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < BC {
		goto T
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = BD
	if BD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
T:
	if dn == 0 {
		goto U
	}
	BE = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < BE {
		goto U
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = BF
	if BF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
U:
	if de == 0 {
		goto V
	}
	BG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < BG {
		goto V
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = BH
	if BH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
V:
	if dh == 0 {
		goto W
	}
	BI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BI {
		goto W
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = BJ
	if BJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
W:
	if dg == 0 {
		goto X
	}
	BK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BK {
		goto X
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BL
	if BL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
X:
	if db == 0 {
		goto Y
	}
	BM = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < BM {
		goto Y
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = BN
	if BN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
Y:
	if dc == 0 {
		goto Z
	}
	BO = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < BO {
		goto Z
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = BP
	if BP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
Z:
	BQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < BQ {
		goto ba
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = BR
	if BR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ba:
	m.G0 = mP + 208
	return mQ
a8:
	BW = *(*int32)(unsafe.Add(a, uint32(e9)+152))
	mV = m.T0[BW].(func(*base.Module, int32, int32) int32)(m, e9, 0)
	a = m.M
	if mV != 0 {
		d = mV
		goto eb
	}
	mW = 0
	mX = 1967
	mY = m.G5
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < mZ {
		e5 = mW
		e6 = mY
		e7 = mX
		goto r
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = mZ + 1
	e5 = mW
	e6 = m0
	e7 = mX
	goto r
ee:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto bb
	}
	BZ = m.G22
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	B1 = m.Env.PyErr_GivenExceptionMatches(m, m6, B0)
	a = m.M
	if B1 != 0 {
		goto el
	}
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = m7
	e5 = m7
	e6 = d
	e7 = 1971
	goto r
bb:
	hS = Fn5703(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hS
	if hS != 0 {
		bc = hS
		goto eg
	}
	e5 = 0
	e6 = d
	e7 = 1971
	goto r
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
eh:
	B5 = m.Env.PyObject_GetAttr(m, bc, m8)
	a = m.M
	hT = B5
	goto ei
ej:
	nb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nb {
		goto bc
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nc
	if nc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	B6 = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	B7 = m.G12
	if B6 == B7 {
		goto em
	}
	fa = b + 52
	fb = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ca = Fn5687(m, B9, fa, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ca
	fc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fc == 0 {
		goto ab
	}
	nh = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < nh {
		goto ab
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ni
	if ni != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ab:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nj
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nk = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < nk {
		goto bd
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = nl
	if nl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if I != 0 {
		goto en
	}
	h1 = 0
	AX = h1
	AY = d
	AZ = na
	A0 = nj
	A1 = h1
	A2 = h1
	goto ek
em:
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < nd {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = nd + 1
eo:
	ne = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ne {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = ne + 1
ep:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hW
	hY = 3
	hZ = b + 48
	nf = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < nf {
		fa = hZ
		fb = hY
		goto aa
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = ng
	if ng != 0 {
		fa = hZ
		fb = hY
		goto aa
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
	fa = hZ
	fb = hY
	goto aa
en:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nm
	Cb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[103])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Cc = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	no = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if no == nm {
		goto eq
	}
	Cd = m.T0[no].(func(*base.Module, int32, int32) int32)(m, h2, nn)
	a = m.M
	bd = Cd
er:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	as = 1973
	if bd != 0 {
		goto es
	}
	cg = 0
e:
	L = 0
	hr = cg
	hs = l1
	ht = L
	ar = b
	hu = d
	hv = as
	hw = L
	hx = I
	hy = L
	hz = L
	hA = L
	hB = L
	hC = L
	hD = L
	hE = L
	hF = L
	hG = L
	hH = L
	hI = L
	hJ = L
	goto B
eq:
	Ce = m.Env.PyObject_GetAttr(m, h2, nn)
	a = m.M
	bd = Ce
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	np = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < np {
		nq = bd
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = np + 1
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nq = Cf
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[104])))
	nr = 0
	Ci = m.Env.PyObject_VectorcallMethod(m, Ch, b+48, int32(-2147483646), nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ci
	fd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fd == nr {
		goto ac
	}
	ns = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ns {
		goto ac
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = nt
	if nt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nu = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < nu {
		goto be
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = nv
	if nv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
be:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = du
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if h4 == du {
		cg = du
		goto e
	}
	Cj = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[105])))
	be = m.Env.X_PyType_Lookup(m, nw, nx)
	a = m.M
	if be == 0 {
		goto eu
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(Ck)+136))
	if ny != 0 {
		goto ev
	}
	nz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nz {
		i = be
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = nz + 1
	i = be
bf:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nB
	Cn = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[106])))
	bf = m.Env.X_PyType_Lookup(m, nD, nE)
	a = m.M
	if bf == nB {
		goto ew
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+136))
	if nG != 0 {
		goto ex
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nH {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = nH + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bf
	h5 = bf
	nI = nF
ez:
	Cp = m.G12
	if nI == Cp {
		goto eA
	}
	ff = b + 52
	fg = -2147483648
ad:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cq
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Cs = Fn5687(m, Cr, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Cs
	fh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fh == nN {
		goto ae
	}
	nO = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nO {
		goto ae
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = nP
	if nP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nQ = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < nQ {
		goto bg
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = nR
	if nR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
bg:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nS
	fi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fi == nS {
		goto af
	}
	nT = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nT {
		goto bh
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = nU
	if nU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(b)+204))
	nV = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
bi:
	T = b + 52
	ch = b + 48 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ct = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	id = Ct
eB:
	bg = *(*int32)(unsafe.Add(a, uint32(id)))
	if bg == 0 {
		goto eC
	}
	Cu = m.G5
	if bg != Cu {
		goto eD
	}
eC:
	nX = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if nX != 0 {
		id = nX
		goto eB
	}
	ie = 0
	dw = ie
	bh = ie
	U = ie
eE:
	Cw = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[107])))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Cx = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(Cx)+72))
	if n1 == 0 {
		goto eF
	}
	Cy = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, ih, n0)
	a = m.M
	bi = Cy
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bi
	fj = 0
	if bi == fj {
		a2 = fj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bi
	n2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < n2 {
		n3 = bi
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = n2 + 1
	CA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	n3 = CA
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n3
	CB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	if dx == 0 {
		a2 = fj
		goto b
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < n4 {
		n5 = dx
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = n4 + 1
	CC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n5 = CC
eI:
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[109])))
	CF = m.Env.PyObject_VectorcallMethod(m, CE, b+48, int32(-2147483647), n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = CF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fk == 0 {
		goto ag
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < n6 {
		goto ag
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = n7
	if n7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < n8 {
		goto bj
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = n9
	if n9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oa = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < oa {
		goto bk
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = ob
	if ob != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bk:
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oc
	ik = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ik == oc {
		a2 = fj
		goto b
	}
	CG = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[105])))
	bj = m.Env.X_PyType_Lookup(m, od, oe)
	a = m.M
	if bj == 0 {
		goto eJ
	}
	CH = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	of = *(*int32)(unsafe.Add(a, uint32(CH)+136))
	if of != 0 {
		goto eK
	}
	og = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < og {
		D = bj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = og + 1
	D = bj
bl:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ok
	CM = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(b)+204))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	on = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[106])))
	bk = m.Env.X_PyType_Lookup(m, om, on)
	a = m.M
	if bk == ok {
		goto eL
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+136))
	if op != 0 {
		goto eM
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oq {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = oq + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bk
	im = bk
	or = oo
eO:
	CO = m.G12
	if or == CO {
		goto eP
	}
	fm = -2147483648
	fn = T
ah:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ow
	CP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CP
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CR = Fn5687(m, CQ, fn, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = CR
	fo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fo == ow {
		goto ai
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ox {
		goto ai
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = oy
	if oy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oz = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < oz {
		goto bm
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = oA
	if oA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bm:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if oC == oB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oC
	it = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oD = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < oD {
		goto bn
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = oE
	if oE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	CS = *(*int32)(unsafe.Add(a, uint32(dy)+92))
	iu = CS
eQ:
	bl = *(*int32)(unsafe.Add(a, uint32(iu)))
	if bl == 0 {
		goto eR
	}
	CT = m.G5
	if bl != CT {
		goto eS
	}
eR:
	oF = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	if oF != 0 {
		iu = oF
		goto eQ
	}
	iv = 0
	dz = iv
	aW = iv
	aX = iv
eT:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oI
	CV = m.G5
	if bm == CV {
		goto eU
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oJ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = oJ + 1
eV:
	O = 0
	ew = oI
	ex = O
	ey = O
	ez = O
	eA = O
	eB = O
	eC = O
	eD = O
	eE = O
	eF = O
	eG = O
	eH = O
	eI = O
	mK = bm
	eJ = O
	eK = l1
bo:
	zp = *(*int32)(unsafe.Add(a, uint32(dy)+92))
	hc = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = dz
	if hc == 0 {
		goto ak
	}
	zq = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < zq {
		goto ak
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = zr
	if zr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
ak:
	if aW == 0 {
		goto al
	}
	zs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < zs {
		goto al
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = zt
	if zt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	if aX == 0 {
		goto am
	}
	zu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < zu {
		goto am
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = zv
	if zv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[110])))
	hd = Fn5736(m, D, Nb)
	a = m.M
	zw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < zw {
		goto bp
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zx
	if zx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	if hd != 0 {
		goto eW
	}
	X = ew
	Y = ex
	c = b
	Z = d
	cf = as
	aa = ey
	ab = I
	ac = ez
	ad = eA
	ae = bm
	af = eB
	ag = eC
	ah = eD
	ai = eE
	aj = eF
	ak = eG
	al = eH
	am = bh
	an = eI
	ao = eJ
	ap = eK
an:
	he = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if he == 0 {
		goto ao
	}
	zC = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < zC {
		goto ao
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = zD
	if zD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
ao:
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = zE
	hf = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hf == zE {
		goto ap
	}
	zF = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < zF {
		goto ap
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = zG
	if zG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ap:
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = zH
	hg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hg == zH {
		goto aq
	}
	zI = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < zI {
		goto aq
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = zJ
	if zJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aq:
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = zK
	hh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if hh == zK {
		goto ar
	}
	zL = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < zL {
		goto ar
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = zM
	if zM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ar:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = zN
	hi = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if hi == zN {
		goto as
	}
	zO = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < zO {
		goto as
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = zP
	if zP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
as:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = zQ
	hj = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if hj == zQ {
		goto at
	}
	zR = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < zR {
		goto at
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = zS
	if zS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
at:
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = zT
	hk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hk == zT {
		goto au
	}
	zU = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < zU {
		goto au
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = zV
	if zV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
au:
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = zW
	zX = m.G1
	Fn5700(m, zX+77352, 1974, zX+3818)
	a = m.M
	Fn6011(m, dv, c+148, c+192, c+200)
	a = m.M
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Nf
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Ng
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Nh
	hl = m.Env.PyTuple_FromArray(m, c+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hl
	if hl == zW {
		goto av
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zY = *(*int32)(unsafe.Add(a, uint32(Ni)+64))
	if zY != 0 {
		goto eX
	}
	Nj = m.Env.PyObject_Call(m, i, hl, int32(0))
	a = m.M
	aq = Nj
bq:
	z0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z0 {
		goto br
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z1
	if z1 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
br:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	z2 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < z2 {
		goto bs
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = z3
	if z3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
bs:
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z4
	if aq == z4 {
		goto av
	}
	Nq = m.G18
	if aq == Nq {
		goto bt
	}
	Nr = m.G17
	if aq == Nr {
		goto bt
	}
	Ns = m.G5
	if aq != Ns {
		goto eY
	}
bt:
	Nt = m.G18
	mM = base.B2i32(aq == Nt)
eZ:
	z5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < z5 {
		goto bu
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = z6
	if z6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bu:
	if mM < 0 {
		goto av
	}
	if mM != 0 {
		goto e0
	}
	Nv = m.Env.PyThreadState_Get(m)
	a = m.M
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+200))
	Fn5725(m, Nv, Nw, Nx, Ny)
	a = m.M
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = mN
av:
	z7 = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	hm = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = dw
	if hm == 0 {
		goto aw
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < z8 {
		goto aw
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = z9
	if z9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aw:
	if U == 0 {
		goto ax
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Aa {
		goto ax
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Ab
	if Ab != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	if am == 0 {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Ac {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Ad
	if Ad != 0 {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	eL = X
	eM = Y
	eN = c
	eO = Z
	eP = cf
	eQ = aa
	eR = ab
	eS = ac
	eT = ad
	eU = ae
	eV = af
	eW = ag
	eX = ah
	eY = ai
	eZ = aj
	e0 = ak
	e1 = al
	e2 = an
	e3 = ao
	e4 = ap
s:
	hr = eL
	hs = e4
	ht = eM
	ar = eN
	hu = eO
	hv = eP
	hw = eQ
	hx = eR
	hy = eS
	hz = eT
	hA = eU
	hB = eV
	hC = eW
	hD = eX
	hE = eY
	hF = eZ
	hG = e0
	hH = e1
	hI = e2
	hJ = e3
	goto B
ev:
	nA = m.T0[ny].(func(*base.Module, int32, int32, int32) int32)(m, be, h4, nw)
	a = m.M
	if nA == 0 {
		cg = du
		goto e
	}
	i = nA
	goto bf
eu:
	Cl = m.G4
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	m.Env.PyErr_SetObject(m, Cm, nx)
	a = m.M
	cg = du
	goto e
f:
	AT = m.G5
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	if 1073741823 < AU {
		AW = AT
		goto e1
	}
	AV = m.G5
	*(*int32)(unsafe.Add(a, uint32(AV))) = AU + 1
	AW = AV
e1:
	db = cS
	dc = da
	dd = cT
	mP = cU
	e8 = cV
	de = cW
	df = cX
	dg = cY
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
	dm = c4
	dn = c5
	do = c6
	dp = c7
	mQ = AW
	dq = c8
	dr = c9
	goto a9
ay:
	AP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < AP {
		goto bv
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = AQ
	if AQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bv:
	if cR != 0 {
		goto e2
	}
	hr = ew
	hs = eK
	ht = ex
	ar = b
	hu = d
	hv = as
	hw = ey
	hx = I
	hy = ez
	hz = eA
	hA = bm
	hB = eB
	hC = eC
	hD = eD
	hE = eE
	hF = eF
	hG = eG
	hH = eH
	hI = eI
	hJ = eJ
	goto B
e3:
	Nz = m.G1
	NA = m.Env.Py_EnterRecursiveCall(m, Nz+12782)
	a = m.M
	if NA != 0 {
		goto bw
	}
	AO = m.T0[zB].(func(*base.Module, int32, int32, int32) int32)(m, i, zA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AO != 0 {
		cR = AO
		goto ay
	}
	NB = m.Env.PyErr_Occurred(m)
	a = m.M
	if NB != 0 {
		goto bw
	}
	NC = m.G1
	ND = m.G20
	NE = *(*int32)(unsafe.Add(a, uint32(ND)))
	m.Env.PyErr_SetString(m, NE, NC+51519)
	a = m.M
bw:
	cR = 0
	goto ay
bx:
	m.Env.X_Py_Dealloc(m, AK)
	a = m.M
	cS = Au
	cT = Av
	cU = Aw
	cV = Ax
	cW = Ay
	cX = Az
	cY = AA
	cZ = AB
	c0 = AC
	c1 = AD
	c2 = AE
	c3 = AF
	c4 = AG
	c5 = AH
	c6 = AI
	c7 = AJ
	c8 = AL
	c9 = AM
	da = AN
	goto f
e0:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hn == 0 {
		goto az
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Ae {
		goto az
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Af
	if Af != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
az:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = Ag
	ho = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if ho == Ag {
		goto aA
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Ah {
		goto aA
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Ai
	if Ai != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aA:
	Aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Aj
	hp = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hp == Aj {
		goto aB
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Ak {
		goto aB
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Al
	if Al != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
aB:
	Am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	hq = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(An))) = dw
	if hq == Am {
		goto aC
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Ao {
		goto aC
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Ap
	if Ap != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
aC:
	if U == 0 {
		goto aD
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Aq {
		goto aD
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Ar
	if Ar != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	if am == 0 {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	As = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < As {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = At
	if At != 0 {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	Au = X
	Av = Y
	Aw = c
	Ax = Z
	Ay = aa
	Az = ab
	AA = ac
	AB = ad
	AC = ae
	AD = af
	AE = ag
	AF = ah
	AG = ai
	AH = aj
	AI = ak
	AJ = al
	AK = am
	AL = an
	AM = ao
	AN = ap
	goto bx
t:
	Fn5650(m, U)
	a = m.M
	Fn5650(m, dw)
	a = m.M
	Fn5650(m, bh)
	a = m.M
	MZ = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[110])))
	M0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(M0)+64))
	if zi != 0 {
		goto e4
	}
	M1 = m.Env.PyObject_Call(m, i, zh, int32(0))
	a = m.M
	cQ = M1
by:
	zk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < zk {
		goto bz
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = zl
	if zl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bz:
	M8 = m.G5
	if cQ == 0 {
		eL = bX
		eM = bY
		eN = bZ
		eO = b0
		eP = hb
		eQ = b1
		eR = b2
		eS = b3
		eT = b4
		eU = M8
		eV = b5
		eW = b6
		eX = b7
		eY = b8
		eZ = b9
		e0 = ca
		e1 = cb
		e2 = cc
		e3 = cd
		e4 = ce
		goto s
	}
	zm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	M9 = m.G5
	if 1073741823 < zm {
		cS = bX
		cT = bY
		cU = bZ
		cV = b0
		cW = b1
		cX = b2
		cY = b3
		cZ = b4
		c0 = M9
		c1 = b5
		c2 = b6
		c3 = b7
		c4 = b8
		c5 = b9
		c6 = ca
		c7 = cb
		c8 = cc
		c9 = cd
		da = ce
		goto f
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = zn
	zo = m.G5
	if zn != 0 {
		cS = bX
		cT = bY
		cU = bZ
		cV = b0
		cW = b1
		cX = b2
		cY = b3
		cZ = b4
		c0 = zo
		c1 = b5
		c2 = b6
		c3 = b7
		c4 = b8
		c5 = b9
		c6 = ca
		c7 = cb
		c8 = cc
		c9 = cd
		da = ce
		goto f
	}
	Au = bX
	Av = bY
	Aw = bZ
	Ax = b0
	Ay = b1
	Az = b2
	AA = b3
	AB = b4
	AC = zo
	AD = b5
	AE = b6
	AF = b7
	AG = b8
	AH = b9
	AI = ca
	AJ = cb
	AK = cQ
	AL = cc
	AM = cd
	AN = ce
	goto bx
g:
	MC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, MC)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aU
	MD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, MD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	ME = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, ME)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	MF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, MF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	Fn5650(m, aU)
	a = m.M
	MG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, MG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	MH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, MH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	MI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5650(m, MI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	y9 = m.G1
	Fn5700(m, y9+77352, cP, y9+3818)
	a = m.M
	Fn6011(m, dy, b+200, b+192, b+148)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MJ
	MK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MK
	ML = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ML
	mF = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mF
	if mF == aU {
		goto aE
	}
	aV = Fn5736(m, D, mF)
	a = m.M
	za = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < za {
		goto bA
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zb
	if zb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bA:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	zc = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < zc {
		goto bB
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = zd
	if zd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
bB:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ze
	if aV == ze {
		goto aE
	}
	MM = m.G18
	if aV == MM {
		goto bC
	}
	MN = m.G17
	if aV == MN {
		goto bC
	}
	MO = m.G5
	if aV != MO {
		goto e5
	}
bC:
	MP = m.G18
	mH = base.B2i32(aV == MP)
e6:
	zf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zf {
		goto bD
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zg
	if zg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bD:
	if mH < 0 {
		goto aE
	}
	if mH != 0 {
		goto e7
	}
	MR = m.Env.PyThreadState_Get(m)
	a = m.M
	MS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	MT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	MU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5725(m, MR, MS, MT, MU)
	a = m.M
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mI
aE:
	Fn6015(m, dy, aW, dz, aX)
	a = m.M
	MV = m.G5
	X = bI
	Y = bJ
	c = b
	Z = d
	cf = as
	aa = bK
	ab = I
	ac = bL
	ad = bM
	ae = MV
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	am = bh
	an = bU
	ao = bV
	ap = bW
	goto an
bE:
	aC = 0
	bI = y5
	bJ = aC
	bK = aC
	bL = y6
	bM = y7
	bN = aC
	bO = aC
	bP = aC
	bQ = aC
	bR = aC
	bS = aC
	bT = aC
	bU = e
	cP = y8
	bV = aC
	bW = l1
	goto g
bF:
	y5 = y2
	y6 = y3
	y7 = 0
	y8 = y4
	goto bE
l:
	y2 = 0
	y3 = eu
	y4 = ev
	goto bF
bG:
	y1 = 0
	y2 = y1
	y3 = y1
	y4 = y0
	goto bF
bH:
	bI = yM
	bJ = yN
	bK = yO
	bL = yP
	bM = yQ
	bN = yR
	bO = yS
	bP = yT
	bQ = yU
	bR = yV
	bS = yW
	bT = yX
	bU = aY
	cP = yY
	bV = yZ
	bW = l1
	goto g
bI:
	R = 0
	yM = R
	yN = R
	yO = R
	yP = yL
	yQ = R
	yR = R
	yS = R
	yT = R
	yU = R
	yV = R
	yW = R
	yX = R
	yY = 1983
	yZ = R
	goto bH
bJ:
	aB = 0
	yM = yI
	yN = aZ
	yO = aB
	yP = yJ
	yQ = aB
	yR = aB
	yS = aB
	yT = aB
	yU = aB
	yV = aB
	yW = aB
	yX = aB
	yY = yK
	yZ = aB
	goto bH
bK:
	yI = yG
	yJ = 0
	yK = yH
	goto bJ
bL:
	if yt == 0 {
		goto e8
	}
	Mt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[107])))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Mu = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if yv == 0 {
		goto e9
	}
	Mv = m.T0[yv].(func(*base.Module, int32, int32) int32)(m, mC, yu)
	a = m.M
	bH = Mv
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bH
	yw = 1985
	if bH != 0 {
		goto fb
	}
	yG = 0
	yH = yw
	goto bK
u:
	bI = gY
	bJ = 0
	bK = gZ
	bL = g0
	bM = g1
	bN = h
	bO = g2
	bP = g3
	bQ = g4
	bR = g5
	bS = g6
	bT = g7
	bU = g8
	cP = g9
	bV = ha
	bW = f
	goto g
bM:
	aT = 0
	gY = aT
	gZ = aT
	g0 = ys
	g1 = aT
	g2 = N
	g3 = aT
	g4 = aT
	g5 = aT
	g6 = aT
	g7 = aT
	g8 = e
	g9 = 1998
	ha = aT
	goto u
bN:
	bG = 0
	gY = yq
	gZ = bG
	g0 = yr
	g1 = bG
	g2 = N
	g3 = bG
	g4 = bG
	g5 = bG
	g6 = bG
	g7 = bG
	g8 = e
	g9 = iY
	ha = B
	goto u
bO:
	yq = 0
	yr = iZ
	goto bN
bP:
	Fn5650(m, aW)
	a = m.M
	Fn5650(m, dz)
	a = m.M
	Fn5650(m, aX)
	a = m.M
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[110])))
	gX = Fn5736(m, D, Mr)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ym {
		goto bQ
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = yn
	if yn != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	Ms = m.G5
	if gX != 0 {
		goto fc
	}
	X = ek
	Y = 0
	c = b
	Z = d
	cf = as
	aa = el
	ab = I
	ac = em
	ad = en
	ae = Ms
	af = h
	ag = N
	ah = eo
	ai = ep
	aj = eq
	ak = er
	al = es
	am = bh
	an = et
	ao = B
	ap = f
	goto an
fd:
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, Mk)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mA
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, Ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mA
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, Mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mA
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6015(m, dE, Mn, Mo, Mp)
	a = m.M
	ek = gN
	el = gO
	em = gP
	en = gQ
	eo = gR
	ep = gS
	eq = gT
	er = gU
	es = gV
	et = gW
	goto bP
fe:
	L9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, L9)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, Ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Md = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Me = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6015(m, dH, Mc, Md, Me)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5650(m, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5650(m, Mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5650(m, Mh)
	a = m.M
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[110])))
	ej = Fn5736(m, G, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ej
	yi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yi {
		goto bR
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yj
	if yj != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bR:
	if ej == 0 {
		bI = k
		bJ = cO
		bK = l
		bL = n
		bM = o
		bN = h
		bO = N
		bP = p
		bQ = q
		bR = r
		bS = s
		bT = t
		bU = u
		cP = iY
		bV = B
		bW = f
		goto g
	}
	yk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < yk {
		goto bS
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = yl
	if yl != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	ek = k
	el = l
	em = n
	en = o
	eo = p
	ep = q
	eq = r
	er = s
	es = t
	et = u
	goto bP
aF:
	LH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, LH)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	LI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, LI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, LJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	LK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	Fn5650(m, aR)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	LM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, LM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	LN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5650(m, LN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	x9 = 2000
	ya = m.G1
	Fn5700(m, ya+77352, x9, ya+3818)
	a = m.M
	Fn6011(m, dE, b+148, b+192, b+200)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LQ
	mw = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mw
	if mw == aR {
		goto aG
	}
	aS = Fn5736(m, G, mw)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yb {
		goto bT
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yc
	if yc != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yd = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < yd {
		goto bU
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = ye
	if ye != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
bU:
	yf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yf
	if aS == yf {
		goto aG
	}
	LR = m.G18
	if aS == LR {
		goto bV
	}
	LS = m.G17
	if aS == LS {
		goto bV
	}
	LT = m.G5
	if aS != LT {
		goto ff
	}
bV:
	LU = m.G18
	my = base.B2i32(aS == LU)
fg:
	yg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < yg {
		goto bW
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = yh
	if yh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	if my < 0 {
		goto aG
	}
	if my != 0 {
		goto fd
	}
	LW = m.Env.PyThreadState_Get(m)
	a = m.M
	LX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	LY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5725(m, LW, LX, LY, LZ)
	a = m.M
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mz
aG:
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	L8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6015(m, dE, L0, L7, L8)
	a = m.M
	gY = gN
	gZ = gO
	g0 = gP
	g1 = gQ
	g2 = N
	g3 = gR
	g4 = gS
	g5 = gT
	g6 = gU
	g7 = gV
	g8 = gW
	g9 = x9
	ha = B
	goto u
a:
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Ll)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bb
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bb
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	Fn5650(m, v)
	a = m.M
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5650(m, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn5650(m, w)
	a = m.M
	x0 = m.G1
	Fn5700(m, x0+77352, x, x0+3818)
	a = m.M
	Fn6011(m, dH, b+200, b+192, b+148)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ls
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lu
	ms = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ms
	if ms == bb {
		goto aH
	}
	aA = Fn5736(m, Q, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	x1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < x1 {
		goto bX
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = x2
	if x2 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bX:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	x3 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < x3 {
		goto bY
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = x4
	if x4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
bY:
	x5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x5
	if aA == x5 {
		goto aH
	}
	Lv = m.G18
	if aA == Lv {
		goto bZ
	}
	Lw = m.G17
	if aA == Lw {
		goto bZ
	}
	Lx = m.G5
	if aA != Lx {
		goto fh
	}
bZ:
	Ly = m.G18
	mu = base.B2i32(aA == Ly)
fi:
	x6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < x6 {
		goto b0
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = x7
	if x7 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	x8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x8
	if mu < x8 {
		goto aH
	}
	if mu != 0 {
		goto fe
	}
	LA = m.Env.PyThreadState_Get(m)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5725(m, LA, LB, LC, LD)
	a = m.M
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mv
aH:
	LE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6015(m, dH, LE, LF, LG)
	a = m.M
	gN = k
	gO = l
	gP = n
	gQ = o
	gR = p
	gS = q
	gT = r
	gU = s
	gV = t
	gW = u
	goto aF
h:
	aQ = 0
	k = aQ
	v = cL
	l = aQ
	n = aQ
	o = aQ
	p = aQ
	q = aQ
	r = aQ
	s = aQ
	t = aQ
	u = e
	w = cM
	x = cN
	goto a
v:
	cL = 0
	cM = gL
	cN = gM
	goto h
b1:
	xZ = 0
	cL = xZ
	cM = xZ
	cN = xY
	goto h
m:
	Fn5650(m, eh)
	a = m.M
	Fn5650(m, eg)
	a = m.M
	xY = ei
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xX
	eg = xV
	eh = xW
	ei = fI
	goto m
aI:
	xV = jp
	xW = jo
	xX = 1
	goto b2
i:
	ba = 0
	k = ba
	v = ba
	l = ba
	n = ba
	o = ba
	p = cH
	q = ba
	r = ba
	s = ba
	t = cI
	u = e
	w = cJ
	x = cK
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xS
	cH = a0
	cI = xT
	cJ = 0
	cK = xU
	goto i
j:
	xS = 1
	xT = dS
	xU = 2012
	goto b3
aJ:
	GL = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[111])))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+12))
	GM = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(GM)+72))
	if s6 == 0 {
		goto fj
	}
	GN = m.T0[s6].(func(*base.Module, int32, int32) int32)(m, ki, s5)
	a = m.M
	aF = GN
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	kj = 0
	kk = 2030
	if aF == kj {
		cH = g
		cI = aE
		cJ = kj
		cK = kk
		goto i
	}
	GP = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[112])))
	GQ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(GQ)+72))
	if s8 == 0 {
		goto fl
	}
	GR = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, aF, s7)
	a = m.M
	kl = GR
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kl
	if kl == 0 {
		cH = g
		cI = aE
		cJ = kj
		cK = kk
		goto i
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < s9 {
		goto b4
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ta
	if ta != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b4:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = km
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	GV = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[113])))
	tb = Fn5915(m, GU, GV)
	a = m.M
	if tb < km {
		cH = g
		cI = aE
		cJ = km
		cK = kk
		goto i
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tc = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < tc {
		goto b5
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = td
	if td != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
b5:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ko
	if tb == ko {
		y = ko
		z = aE
		goto b6
	}
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kp
	GW = m.G5
	if g != GW {
		goto fn
	}
	te = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = te + 20102
	GX = m.G4
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = m.Env.PyErr_Format(m, GY, te+125025, b+16)
	a = m.M
	G2 = m.G5
	cH = G2
	cI = aE
	cJ = kp
	cK = 2032
	goto i
b7:
	g = s4
	aE = 0
	goto aJ
b8:
	if sw == 0 {
		s4 = a0
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Gs = m.Env.PyDict_Size(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Gs
	sx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sx {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = sx + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, Gt)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sy
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sz
	sA = sy
	f0 = sz
fp:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sB = 1
	sC = Fn5918(m, sA, Gu, b+160, 0, b+196, sB)
	a = m.M
	switch sC + sB {
	case 0:
		xS = sC
		xT = f0
		xU = 2011
		goto b3
	case 1:
		goto fq
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, f0)
	a = m.M
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sD
	Gv = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[114])))
	Gw = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if sF == sD {
		goto fr
	}
	Gx = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, dS, sE)
	a = m.M
	j8 = Gx
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j8
	if j8 == 0 {
		goto j
	}
	j9 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j9
	if j9 == 0 {
		goto j
	}
	sG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sG {
		sH = j9
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = sG + 1
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sH = Gz
ft:
	*(*int32)(unsafe.Add(a, uint32(sH)+16)) = h
	GA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[115])))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+12))
	GB = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(GB)+72))
	if sJ == 0 {
		goto fu
	}
	GC = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, ka, sI)
	a = m.M
	a4 = GC
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		goto j
	}
	GE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	GF = m.G13
	if GE != GF {
		goto fw
	}
	sK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sK {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = sK + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
fy:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sO = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < sO {
		goto b9
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = sP
	if sP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
b9:
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sQ
	GG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sR = m.Env.PyNumber_Add(m, GG, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sR
	if sR == sQ {
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sS = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < sS {
		goto ca
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = sT
	if sT != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sU = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < sU {
		goto cb
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = sV
	if sV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
cb:
	sW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sW
	GI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sX = Fn5736(m, GI, GJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sX
	if sX == sW {
		goto j
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sY = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < sY {
		goto cc
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = sZ
	if sZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s0 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < s0 {
		goto cd
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = s1
	if s1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	s2 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < s2 {
		goto ce
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = s3
	if s3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	GK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sA = GK
	f0 = dS
	goto fp
w:
	FW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, FW)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	FX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, FX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	FY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	Fn5650(m, fW)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bu
	F2 = m.G11
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	sa = Fn6013(m, fP, F3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sa
	if sa == bu {
		sv = dP
		goto fz
	}
	sb = m.G1
	Fn5700(m, sb+77352, dP, sb+3818)
	a = m.M
	Fn6011(m, fP, b+200, b+148, b+132)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sc = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < sc {
		ck = jY
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = sc + 1
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ck = F4
fA:
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sd
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[116])))
	dQ = Fn5681(m, F6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dQ
	if dQ == sd {
		goto n
	}
	F7 = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[117])))
	F8 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(F8)+72))
	if sf == 0 {
		goto fB
	}
	F9 = m.T0[sf].(func(*base.Module, int32, int32) int32)(m, dQ, se)
	a = m.M
	jZ = F9
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jZ
	if jZ == 0 {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sg = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < sg {
		goto cf
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = sh
	if sh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Gb = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	Gc = m.G12
	if Gb != Gc {
		fX = -2147483647
		fY = T
		goto aK
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(j1)+8))
	si = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < si {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = si + 1
fD:
	sj = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < sj {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = sj + 1
fE:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j3
	j5 = 2
	j6 = b + 48
	sk = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < sk {
		fX = j5
		fY = j6
		goto aK
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = sl
	if sl != 0 {
		fX = j5
		fY = j6
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
	fX = j5
	fY = j6
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gd
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dR = Fn5687(m, Ge, fY, fX)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, Gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sm = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < sm {
		goto cg
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = sn
	if sn != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cg:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = so
	if dR == so {
		goto n
	}
	sp = 0
	Fn5735(m, dR, sp, sp, ck)
	a = m.M
	sq = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < sq {
		goto n
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = sr
	if sr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
n:
	fZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cl
	Fn5650(m, cl)
	a = m.M
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, Gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	Fn6014(m, fZ, b+116, b+112, b+108)
	a = m.M
	Fn6011(m, fZ, b+128, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	ss = 2022
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < st {
		goto ch
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = su
	if su != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ch:
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn6015(m, fZ, Gj, Gk, Gl)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Go = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5725(m, fZ, Gm, Gn, Go)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	sv = ss
fz:
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn6015(m, fP, Gp, Gq, Gr)
	a = m.M
	xY = sv
	goto b1
x:
	fW = 0
	dP = fV
	goto w
ci:
	if rQ == 0 {
		goto fF
	}
	rR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rR {
		av = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = rR + 1
	av = h
o:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	FK = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	FL = m.G12
	if FK != FL {
		fT = -2147483647
		fU = ch
		goto aL
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < rS {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = rS + 1
fG:
	rT = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < rT {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = rT + 1
fH:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jR
	jT = 2
	jU = b + 48
	rU = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rU {
		fT = jT
		fU = jU
		goto aL
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rV
	if rV != 0 {
		fT = jT
		fU = jU
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	fT = jT
	fU = jU
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	FM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FM
	FN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	FO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = FO
	FP = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	if a3 == 0 {
		fW = av
		dP = jy
		goto w
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rW {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = rW + 1
fI:
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	FR = m.Env.PyObject_Vectorcall(m, FQ, fU, fT, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FR
	FS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, FS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rX = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rX {
		goto cj
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rY
	if rY != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	rZ = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < rZ {
		goto ck
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = r0
	if r0 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r1 {
		goto cl
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = r2
	if r2 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cl:
	r3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < r3 {
		goto cm
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = r4
	if r4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cm:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r5
	jX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	r6 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < r6 {
		goto cn
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = r7
	if r7 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cn:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if r9 == r8 {
		fW = r5
		dP = jy
		goto w
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dO
	FT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5650(m, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	FU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5650(m, FU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	FV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5650(m, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	g = r9
	aE = dO
	goto aJ
b:
	J = 0
	X = a2
	Y = J
	c = b
	Z = d
	cf = as
	aa = J
	ab = I
	ac = J
	ad = J
	ae = J
	af = J
	ag = J
	ah = J
	ai = J
	aj = J
	ak = J
	al = J
	am = bh
	an = J
	ao = J
	ap = l1
	goto an
af:
	il = 0
	oi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oi {
		cg = il
		goto e
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oj
	if oj != 0 {
		cg = il
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cg = il
	goto e
ew:
	CK = m.G4
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	m.Env.PyErr_SetObject(m, CL, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	goto af
ex:
	fe = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, bf, nC, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fe
	if fe == 0 {
		goto af
	}
	Co = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	h5 = fe
	nI = Co
	goto ez
eA:
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < nJ {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = nJ + 1
fJ:
	nK = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < nK {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = nK + 1
fK:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h7
	h9 = 1
	ia = b + 48
	nL = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < nL {
		ff = ia
		fg = h9
		goto ad
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = nM
	if nM != 0 {
		ff = ia
		fg = h9
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	ff = ia
	fg = h9
	goto ad
eD:
	nY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nY {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = nY + 1
fL:
	ig = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nZ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nZ + 1
fM:
	Cv = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	dw = bg
	bh = Cv
	U = ig
	goto eE
eF:
	Cz = m.Env.PyObject_GetAttr(m, ih, n0)
	a = m.M
	bi = Cz
	goto eG
eK:
	oh = m.T0[of].(func(*base.Module, int32, int32, int32) int32)(m, bj, ik, od)
	a = m.M
	if oh != 0 {
		D = oh
		goto bl
	}
	a2 = 0
	goto b
eJ:
	CI = m.G4
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	m.Env.PyErr_SetObject(m, CJ, oe)
	a = m.M
	a2 = 0
	goto b
aj:
	jO = 0
	rO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < rO {
		a2 = jO
		goto b
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rP
	if rP != 0 {
		a2 = jO
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	a2 = jO
	goto b
eL:
	FI = m.G4
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)))
	m.Env.PyErr_SetObject(m, FJ, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto aj
eM:
	fl = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, bk, ol, om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fl
	if fl == 0 {
		goto aj
	}
	CN = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	im = fl
	or = CN
	goto eO
eP:
	in = *(*int32)(unsafe.Add(a, uint32(im)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = in
	io = *(*int32)(unsafe.Add(a, uint32(im)+8))
	os = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < os {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = os + 1
fN:
	ot = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < ot {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ot + 1
fO:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = io
	iq = 1
	ir = b + 48
	ou = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < ou {
		fm = iq
		fn = ir
		goto ah
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = ov
	if ov != 0 {
		fm = iq
		fn = ir
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	fm = iq
	fn = ir
	goto ah
eS:
	oG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oG {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = oG + 1
fP:
	iw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < oH {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = oH + 1
fQ:
	CU = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	dz = bl
	aW = iw
	aX = CU
	goto eT
eU:
	CW = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[119])))
	CX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if oL == 0 {
		goto fR
	}
	CY = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, l1, oK)
	a = m.M
	bn = CY
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bn
	if bn != 0 {
		goto fT
	}
	oM = 0
	oW = oM
	oX = oM
fU:
	P = 0
	bI = oW
	bJ = P
	bK = P
	bL = oX
	bM = P
	bN = P
	bO = P
	bP = P
	bQ = P
	bR = P
	bS = P
	bT = P
	bU = P
	cP = 1979
	bV = P
	bW = l1
	goto g
fR:
	CZ = m.Env.PyObject_GetAttr(m, l1, oK)
	a = m.M
	bn = CZ
	goto fS
fV:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iy
	C4 = m.G5
	if e == C4 {
		goto co
	}
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[120])))
	iz = Fn5681(m, C6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iz
	oY = 1980
	if iz == 0 {
		eu = iy
		ev = oY
		goto l
	}
	oZ = m.Env.PyObject_IsInstance(m, e, iz)
	a = m.M
	if oZ == -1 {
		eu = iy
		ev = oY
		goto l
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	o0 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < o0 {
		goto cp
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = o1
	if o1 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if oZ != 0 {
		goto co
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C7 = m.G16
	C8 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[121])))
	if o2 == C7 {
		goto fW
	}
	C9 = m.G35
	if o2 != C9 {
		goto fX
	}
fW:
	Da = Fn5686(m, e, o3)
	a = m.M
	fq = Da
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fq
	o4 = 1981
	if fq == 0 {
		y0 = o4
		goto bG
	}
	o5 = 0
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[122])))
	o6 = Fn5915(m, fq, Dd)
	a = m.M
	if o6 < o5 {
		eu = o5
		ev = o4
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	o7 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < o7 {
		goto cq
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = o8
	if o8 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
cq:
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o9
	if o6 != 0 {
		goto fZ
	}
	aY = e
f0:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pl
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[123])))
	dA = Fn5681(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dA
	if dA == pl {
		yL = o9
		goto bI
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	Dq = m.G12
	if Dp != Dq {
		fr = -2147483647
		fs = T
		goto aM
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < pm {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = pm + 1
f1:
	pn = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < pn {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = pn + 1
f2:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iG
	iI = 2
	iJ = b + 48
	po = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < po {
		fr = iI
		fs = iJ
		goto aM
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = pp
	if pp != 0 {
		fr = iI
		fs = iJ
		goto aM
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	fr = iI
	fs = iJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dr
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Dt = Fn5687(m, Ds, fs, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dt
	Du = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Du)
	a = m.M
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pq
	iK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pr = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < pr {
		goto cr
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ps
	if ps != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cr:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pt
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aZ == pt {
		yL = pq
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Dv = m.G18
	if aZ == Dv {
		goto cs
	}
	Dw = m.G17
	if aZ == Dw {
		goto cs
	}
	Dx = m.G5
	if aZ != Dx {
		goto f3
	}
cs:
	Dy = m.G18
	yt = base.B2i32(aZ == Dy)
	goto bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bn
	oN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oN {
		oO = bn
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = oN + 1
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oO = C0
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oO
	oP = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C1
	C2 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[125])))
	oQ = 0
	C3 = m.Env.PyObject_VectorcallMethod(m, C2, b+48, int32(-2147483646), oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C3
	fp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fp == oQ {
		goto aN
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < oR {
		goto aN
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = oS
	if oS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oT = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < oT {
		goto ct
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = oU
	if oU != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ct:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oV
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e != 0 {
		goto fV
	}
	oW = 0
	oX = oV
	goto fU
co:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iL
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[126])))
	dB = Fn5681(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	pw = 1989
	if dB == iL {
		eu = iL
		ev = pw
		goto l
	}
	DB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	DC = m.G12
	if DB != DC {
		ft = -2147483647
		fu = T
		goto aO
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	px = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < px {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = px + 1
f5:
	py = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < py {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = py + 1
f6:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iN
	iP = 2
	iQ = b + 48
	pz = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < pz {
		ft = iP
		fu = iQ
		goto aO
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = pA
	if pA != 0 {
		ft = iP
		fu = iQ
		goto aO
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	ft = iP
	fu = iQ
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	DD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DD
	DE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	DF = Fn5687(m, DE, fu, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, DG)
	a = m.M
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pB
	iR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pC = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pC {
		goto cu
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = pD
	if pD != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cu:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pE
	h = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h == pE {
		eu = pB
		ev = pw
		goto l
	}
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pF
	DH = m.G5
	if l2 != DH {
		goto f7
	}
	f = l1
aP:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[127])))
	DK = m.G5
	N = Fn5924(m, f, DJ, DK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N
	if N != 0 {
		goto f8
	}
	at = 0
	gY = pF
	gZ = at
	g0 = at
	g1 = at
	g2 = at
	g3 = at
	g4 = at
	g5 = at
	g6 = at
	g7 = at
	g8 = e
	g9 = 1996
	ha = at
	goto u
fX:
	Db = m.Env.PyObject_GetItem(m, e, o3)
	a = m.M
	fq = Db
	goto fY
fZ:
	De = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[107])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Df = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Df)+72))
	if pb == 0 {
		goto f9
	}
	Dg = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, iC, pa)
	a = m.M
	bo = Dg
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	pc = 1982
	if bo == 0 {
		y0 = pc
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	pd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pd {
		pe = bo
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pd + 1
	Di = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pe = Di
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pe
	iD = 0
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[128])))
	Dl = m.Env.PyObject_VectorcallMethod(m, Dk, b+48, int32(-2147483646), iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pf = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < pf {
		goto cv
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = pg
	if pg != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ph != 0 {
		goto gc
	}
	pi = 0
	y5 = pi
	y6 = pi
	y7 = iD
	y8 = pc
	goto bE
f9:
	Dh = m.Env.PyObject_GetAttr(m, iC, pa)
	a = m.M
	bo = Dh
	goto ga
gc:
	pj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pj {
		goto cw
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pk
	if pk != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aY = ph
	goto f0
f3:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if pu <= pv {
		yt = pv
		goto bL
	}
	yG = pu
	yH = 1984
	goto bK
f7:
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pG {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pG + 1
gd:
	pH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pH {
		f = l2
		goto aP
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = pI
	if pI != 0 {
		f = l2
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	f = l2
	goto aP
f8:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iS
	iT = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DL
	DM = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[130])))
	DN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[131])))
	iU = Fn5679(m, DM, b+48, 1, DN, 2)
	a = m.M
	if iU == iS {
		ys = iS
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iU
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iV
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[129])))
	ci = Fn5680(m, iU, DP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	if ci == iV {
		ys = iV
		goto bM
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if DQ != 0 {
		fv = ci
		fw = 0
		goto cx
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if pJ <= 1073741823 {
		goto ge
	}
	B = ci
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pN = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < pN {
		goto cy
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = pO
	if pO != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cy:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pP
	DR = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[132])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	DS = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(DS)+72))
	if pR == pP {
		goto gf
	}
	DT = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, iX, pQ)
	a = m.M
	bp = DT
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bp
	iY = 2000
	if bp != 0 {
		goto gh
	}
	fS = 0
aR:
	yq = fS
	yr = 0
	goto bN
cx:
	pL = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < pL {
		B = fw
		goto aQ
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = pM
	if pM != 0 {
		B = fw
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	B = fw
	goto aQ
ge:
	*(*int32)(unsafe.Add(a, uint32(ci))) = pJ + 1
	pK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fv = pK
	fw = pK
	goto cx
gf:
	DU = m.Env.PyObject_GetAttr(m, iX, pQ)
	a = m.M
	bp = DU
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	pS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pS {
		pT = bp
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = pS + 1
	DV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pT = DV
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	iZ = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[104])))
	DY = m.Env.PyObject_VectorcallMethod(m, DX, b+48, int32(-2147483646), iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, DZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pU = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < pU {
		goto cz
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = pV
	if pV != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
cz:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if pX == pW {
		goto bO
	}
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[105])))
	G = Fn6021(m, pX, D1)
	a = m.M
	if G == 0 {
		goto bO
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	D4 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[106])))
	dD = Fn6021(m, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dD
	if dD == dC {
		goto cA
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	D6 = m.G12
	if D5 == D6 {
		goto gj
	}
	fx = -2147483648
	fy = T
aS:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p2
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D7
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	D9 = Fn5687(m, D8, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, Ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p2
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	p3 = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < p3 {
		goto cB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = p4
	if p4 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cB:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p5
	fz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fz == p5 {
		goto cA
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < p6 {
		goto cC
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = p7
	if p7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	p8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < p8 {
		goto cD
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = p9
	if p9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cD:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qa
	dE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, dE, b+184, b+180, b+176)
	a = m.M
	Eb = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[133])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Ec = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(Ec)+72))
	if qc == qa {
		goto gk
	}
	Ed = m.T0[qc].(func(*base.Module, int32, int32) int32)(m, i8, qb)
	a = m.M
	bq = Ed
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bq != 0 {
		goto gm
	}
	cj = 0
p:
	a1 = 0
	gN = cj
	gO = a1
	gP = a1
	gQ = a1
	gR = a1
	gS = a1
	gT = a1
	gU = a1
	gV = a1
	gW = e
	goto aF
cA:
	rM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < rM {
		fS = dC
		goto aR
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = rN
	if rN != 0 {
		fS = dC
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	fS = dC
	goto aR
gj:
	i1 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < pY {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = pY + 1
gn:
	pZ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < pZ {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = pZ + 1
gp:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i2
	i4 = 1
	i5 = b + 48
	p0 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < p0 {
		fx = i4
		fy = i5
		goto aS
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = p1
	if p1 != 0 {
		fx = i4
		fy = i5
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
	fx = i4
	fy = i5
	goto aS
gk:
	Ee = m.Env.PyObject_GetAttr(m, i8, qb)
	a = m.M
	bq = Ee
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	qd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qd {
		qe = bq
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = qd + 1
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+204))
	qe = Ef
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qe
	fA = 0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[104])))
	Ei = m.Env.PyObject_VectorcallMethod(m, Eh, b+48, int32(-2147483646), fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fA
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < qf {
		goto cE
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = qg
	if qg != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cE:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if qi == qh {
		cj = fA
		goto p
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[105])))
	Q = Fn6021(m, qi, El)
	a = m.M
	if Q == 0 {
		cj = fA
		goto p
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Eo = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[106])))
	dG = Fn6021(m, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	if dG == dF {
		goto cF
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	Eq = m.G12
	if Ep == Eq {
		goto gr
	}
	fB = -2147483648
	fC = T
aT:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qn
	Er = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Er
	Es = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Et = Fn5687(m, Es, fC, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Et
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qn
	jf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qo = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < qo {
		goto cG
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = qp
	if qp != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cG:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qq
	fD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fD == qq {
		goto cF
	}
	qr = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qr {
		goto cH
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qs
	if qs != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	qt = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < qt {
		goto cI
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = qu
	if qu != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cI:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qv
	dH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, dH, b+172, b+168, b+164)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qw {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = qw + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	Ev = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ew = m.G12
	if Ev != Ew {
		fE = -2147483647
		fF = T
		goto aU
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(B)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < qx {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = qx + 1
gt:
	qy = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < qy {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = qy + 1
gu:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ji
	jk = 2
	jl = b + 48
	qz = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < qz {
		fE = jk
		fF = jl
		goto aU
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = qA
	if qA != 0 {
		fE = jk
		fF = jl
		goto aU
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
	fE = jk
	fF = jl
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Ez = Fn5687(m, Ey, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ez
	EA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, EA)
	a = m.M
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qB
	jm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qC = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < qC {
		goto cJ
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = qD
	if qD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
cJ:
	qE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qE
	qF = 2001
	br = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if br == qE {
		gL = qB
		gM = qF
		goto v
	}
	EB = m.G18
	if br == EB {
		goto cK
	}
	EC = m.G17
	if br == EC {
		goto cK
	}
	ED = m.G5
	if br != ED {
		goto gv
	}
cK:
	EE = m.G18
	fG = br
	qI = base.B2i32(br != EE)
gw:
	qJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < qJ {
		goto cL
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = qK
	if qK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cL:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dI
	if qI != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	qL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qL + 1
gy:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[134])))
	EI = m.Env.PyObject_VectorcallMethod(m, EH, b+48, int32(-2147483647), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = EI
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, EJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	qM = 2002
	bs = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bs == dJ {
		gL = dJ
		gM = qM
		goto v
	}
	EK = m.G18
	if bs == EK {
		goto cM
	}
	EL = m.G17
	if bs == EL {
		goto cM
	}
	EM = m.G5
	if bs != EM {
		goto gz
	}
cM:
	EN = m.G18
	fH = bs
	qP = base.B2i32(bs != EN)
gA:
	qQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qQ {
		goto cN
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = qR
	if qR != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cN:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qS
	if qP != 0 {
		goto gB
	}
	qT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qT
	if qT != 0 {
		goto gC
	}
	eg = qS
	eh = 0
	ei = 2007
	goto m
cF:
	rK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rK {
		cj = dF
		goto p
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rL
	if rL != 0 {
		cj = dF
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cj = dF
	goto p
gr:
	ja = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < qj {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = qj + 1
gD:
	qk = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < qk {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = qk + 1
gE:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jb
	jd = 1
	je = b + 48
	ql = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ql {
		fB = jd
		fC = je
		goto aT
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = qm
	if qm != 0 {
		fB = jd
		fC = je
		goto aT
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
	fB = jd
	fC = je
	goto aT
gv:
	qG = 0
	qH = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if qH < qG {
		gL = qG
		gM = qF
		goto v
	}
	EF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fG = EF
	qI = base.B2i32(qH == 0)
	goto gw
gx:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rt
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[135])))
	ru = Fn5681(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ru
	jD = 2024
	if ru == rt {
		gL = dI
		gM = jD
		goto v
	}
	Fx = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[111])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fy = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(Fy)+72))
	if rw == 0 {
		goto gF
	}
	Fz = m.T0[rw].(func(*base.Module, int32, int32) int32)(m, jE, rv)
	a = m.M
	bt = Fz
gG:
	if bt != 0 {
		goto gH
	}
	cL = 0
	cM = dI
	cN = 2027
	goto h
gz:
	qN = 0
	qO = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if !(qN <= qO) {
		cL = qN
		cM = 0
		cN = qM
		goto h
	}
	EO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fH = EO
	qP = base.B2i32(qO == 0)
	goto gA
gB:
	fP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, fP, b+144, b+140, b+136)
	a = m.M
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rl
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[136])))
	rm = Fn5681(m, Fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rm
	jy = 2015
	if rm == rl {
		fV = jy
		goto x
	}
	Fj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[111])))
	jz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fk = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(Fk)+72))
	if ro == 0 {
		goto gI
	}
	Fl = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, jz, rn)
	a = m.M
	jA = Fl
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jA
	if jA != 0 {
		goto gK
	}
	fV = 2017
	goto x
gC:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qU
	EP = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[137])))
	EQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(EQ)+72))
	if qW == qU {
		goto gL
	}
	ER = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, f, qV)
	a = m.M
	dK = ER
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	qX = 0
	fI = 2008
	if dK != 0 {
		goto gN
	}
	eg = qX
	eh = 0
	ei = fI
	goto m
gL:
	ES = m.Env.PyObject_GetAttr(m, f, qV)
	a = m.M
	dK = ES
	goto gM
gN:
	ET = m.G5
	if dK == ET {
		qY = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = qY + 20102
		EU = m.G4
		EV = *(*int32)(unsafe.Add(a, uint32(EU)))
		EW = m.Env.PyErr_Format(m, EV, qY+125025, b+32)
		a = m.M
		eg = qX
		eh = 0
		ei = fI
		goto m
	}
	qZ = 0
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[138])))
	q0 = Fn5917(m, dK, qZ, EY, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q0
	if q0 == 0 {
		eg = qZ
		eh = 0
		ei = fI
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	q1 = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < q1 {
		goto cO
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = q2
	if q2 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
cO:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, EZ)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fJ
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fK = fJ
	fL = fJ
	q4 = q3
gO:
	E1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q5 = Fn5918(m, q4, E1, b+188, b+204, b+192, E0)
	a = m.M
	switch q5 + 1 {
	case 0:
		xV = fK
		xW = fL
		xX = q5
		goto b2
	case 1:
		goto gP
	default:
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, fL)
	a = m.M
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	jp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[139])))
	dL = Fn5681(m, E3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	if dL == fM {
		goto aI
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	E5 = m.G12
	if E4 != E5 {
		fN = -2147483647
		fO = T
		goto aV
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < q6 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = q6 + 1
gQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < q7 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = q7 + 1
gR:
	js = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jr
	jt = 2
	ju = b + 48
	q8 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < q8 {
		fN = jt
		fO = ju
		goto aV
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = q9
	if q9 != 0 {
		fN = jt
		fO = ju
		goto aV
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	fN = jt
	fO = ju
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jp
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E6
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	E8 = Fn5687(m, E7, fO, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, E9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ra = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < ra {
		goto cP
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = rb
	if rb != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cP:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if rd == rc {
		goto aI
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fb = m.Env.PyDict_SetItem(m, Fa, jo, rd)
	a = m.M
	if Fb != 0 {
		goto aI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	re = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < re {
		goto cQ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = rf
	if rf != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fK = jp
	fL = jo
	q4 = Fc
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rg = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < rg {
		goto cR
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = rh
	if rh != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
cR:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ri
	Fn5650(m, fL)
	a = m.M
	Fn5650(m, fK)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ri
	Fd = m.G18
	if h == Fd {
		goto cS
	}
	Fe = m.G17
	if h == Fe {
		goto cS
	}
	Ff = m.G5
	if h != Ff {
		goto gS
	}
cS:
	Fg = m.G18
	sw = base.B2i32(h == Fg)
	goto b8
gS:
	rj = 0
	rk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if rj <= rk {
		sw = rk
		goto b8
	}
	aD = 0
	k = aD
	v = aD
	l = aD
	n = aD
	o = aD
	p = a0
	q = aD
	r = aD
	s = aD
	t = aD
	u = e
	w = rj
	x = 2010
	goto a
gI:
	Fm = m.Env.PyObject_GetAttr(m, jz, rn)
	a = m.M
	jA = Fm
	goto gJ
gK:
	Fn = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[132])))
	jB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fo = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(Fo)+72))
	if rq == 0 {
		goto gT
	}
	Fp = m.T0[rq].(func(*base.Module, int32, int32) int32)(m, jB, rp)
	a = m.M
	jC = Fp
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jC
	if jC != 0 {
		goto gV
	}
	fV = 2018
	goto x
gT:
	Fq = m.Env.PyObject_GetAttr(m, jB, rp)
	a = m.M
	jC = Fq
	goto gU
gV:
	Fr = m.G18
	if h == Fr {
		goto cT
	}
	Fs = m.G17
	if h == Fs {
		goto cT
	}
	Ft = m.G5
	if h != Ft {
		goto gW
	}
cT:
	Fu = m.G18
	rQ = base.B2i32(h == Fu)
	goto ci
gW:
	rr = 0
	rs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if rr <= rs {
		rQ = rs
		goto ci
	}
	fW = rr
	dP = 2019
	goto w
gF:
	FA = m.Env.PyObject_GetAttr(m, jE, rv)
	a = m.M
	bt = FA
	goto gG
gH:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FB = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	FC = m.G12
	if FB != FC {
		fQ = -2147483647
		fR = ch
		goto aW
	}
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < rx {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = rx + 1
gX:
	ry = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < ry {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = ry + 1
gY:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jH
	jJ = 2
	jK = b + 48
	rz = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < rz {
		fQ = jJ
		fR = jK
		goto aW
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = rA
	if rA != 0 {
		fQ = jJ
		fR = jK
		goto aW
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	fQ = jJ
	fR = jK
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	FD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FD
	FE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	if dM == 0 {
		cL = bt
		cM = dI
		cN = jD
		goto h
	}
	rB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rB {
		rC = dM
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = rB + 1
	FF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	rC = FF
gZ:
	FG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jL = m.Env.PyObject_Vectorcall(m, FG, fR, fQ, rC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jL
	FH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, FH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	rD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < rD {
		goto cU
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = rE
	if rE != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cU:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	rF = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < rF {
		goto cV
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = rG
	if rG != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
cV:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rH
	jN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rI = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < rI {
		goto cW
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = rJ
	if rJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if jL != 0 {
		s4 = jL
		goto b7
	}
	cL = rH
	cM = dI
	cN = jD
	goto h
fF:
	au = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	if au == 0 {
		fV = 2019
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		av = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dN + 1
	if dN == 1073741823 {
		av = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		av = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	av = au
	goto o
fB:
	Ga = m.Env.PyObject_GetAttr(m, dQ, se)
	a = m.M
	jZ = Ga
	goto fC
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sM = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < sM {
		goto cX
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = sN
	if sN != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	g = a0
	aE = f0
	goto aJ
fr:
	Gy = m.Env.PyObject_GetAttr(m, dS, sE)
	a = m.M
	j8 = Gy
	goto fs
fu:
	GD = m.Env.PyObject_GetAttr(m, ka, sI)
	a = m.M
	a4 = GD
	goto fv
fw:
	sL = m.Env.PySequence_Tuple(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sL
	if sL == 0 {
		goto j
	}
	goto fy
fj:
	GO = m.Env.PyObject_GetAttr(m, ki, s5)
	a = m.M
	aF = GO
	goto fk
fl:
	GS = m.Env.PyObject_GetAttr(m, aF, s7)
	a = m.M
	kl = GS
	goto fm
k:
	cG = 0
	k = cG
	v = cD
	l = cG
	n = cG
	o = cG
	p = g
	q = aw
	r = cG
	s = cG
	t = dT
	u = e
	w = cE
	x = cF
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lh
	xE = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Li
	ef = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ef
	if ef != 0 {
		goto g0
	}
	cD = a9
	cE = 0
	cF = f4
	goto k
g1:
	cC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cC
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	xA = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < xA {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = xA + 1
g2:
	xB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xB {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = xB + 1
g3:
	mn = 2
	mo = b + 92
	xC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xC {
		a9 = ed
		gI = mn
		ee = cC
		gJ = mo
		goto y
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xD
	if xD != 0 {
		a9 = ed
		gI = mn
		ee = cC
		gJ = mo
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	a9 = ed
	gI = mn
	ee = cC
	gJ = mo
	goto y
cY:
	cD = aG
	cE = ks
	cF = 2035
	goto k
cZ:
	xt = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lc
	Ld = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ld
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gH
	xu = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	xv = xu<<25>>31 + int32(uint32(xu)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xv
	Le = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	xw = Fn5912(m, b+48, 3, Le+106, xv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xw
	if xw == 0 {
		goto cY
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xx = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < xx {
		goto c0
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = xy
	if xy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
c0:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xz
	Lf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Lg = m.G12
	if Lf == Lg {
		goto g1
	}
	a9 = aG
	gI = -2147483647
	ee = xz
	gJ = b + 96
	goto y
b6:
	Hu = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[119])))
	Hv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if tq == 0 {
		goto g4
	}
	Hw = m.T0[tq].(func(*base.Module, int32, int32) int32)(m, f, tp)
	a = m.M
	aH = Hw
g5:
	tr = 2040
	if aH == 0 {
		xr = tr
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aH
	ts = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ts {
		tt = aH
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ts + 1
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tt = Hy
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hz
	kv = 0
	HA = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[125])))
	HB = m.Env.PyObject_VectorcallMethod(m, HA, b+48, int32(-2147483646), kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, HC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kv
	tv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tv {
		goto c2
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tw
	if tw != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c2:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kw == 0 {
		mk = kv
		ml = tr
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kw
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f5
	HD = m.G5
	if kw != HD {
		goto g7
	}
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[146])))
	dV = Fn5681(m, HF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	f6 = 2042
	if dV == 0 {
		mk = f5
		ml = f6
		goto aX
	}
	HG = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[147])))
	HH = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(HH)+72))
	if ty == 0 {
		goto g8
	}
	HI = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, dV, tx)
	a = m.M
	kx = HI
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kx
	if kx == 0 {
		mk = f5
		ml = f6
		goto aX
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < tz {
		goto c3
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = tA
	if tA != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
c3:
	tB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tB
	kz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	HK = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	HL = m.G12
	if HK != HL {
		cn = tB
		f7 = -2147483647
		f8 = T
		goto aY
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < tC {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = tC + 1
ha:
	tD = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < tD {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = tD + 1
hb:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kA
	kC = 2
	kD = b + 48
	tE = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < tE {
		cn = dW
		f7 = kC
		f8 = kD
		goto aY
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = tF
	if tF != 0 {
		cn = dW
		f7 = kC
		f8 = kD
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
	cn = dW
	f7 = kC
	f8 = kD
aY:
	HM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	HN = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	if dX == 0 {
		mi = cn
		mj = f6
		goto aZ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < tG {
		tH = dX
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = tG + 1
	HO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tH = HO
hc:
	HP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	HQ = m.Env.PyObject_Vectorcall(m, HP, f8, f7, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HQ
	Fn5650(m, cn)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tI = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < tI {
		goto c4
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = tJ
	if tJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
c4:
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tK
	kF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tL = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < tL {
		goto c5
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = tM
	if tM != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
c5:
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tO == tN {
		mi = tK
		mj = f6
		goto aZ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < tP {
		goto c6
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = tQ
	if tQ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kH
	tR = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < tR {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = tR + 1
hd:
	HR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[111])))
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	HS = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(HS)+72))
	if tT == 0 {
		goto he
	}
	HT = m.T0[tT].(func(*base.Module, int32, int32) int32)(m, kI, tS)
	a = m.M
	f9 = HT
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	tU = 2043
	if f9 == 0 {
		xr = tU
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f9
	HV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HV
	kJ = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[149])))
	HY = m.Env.PyObject_VectorcallMethod(m, HX, b+48, int32(-2147483646), kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HY
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, HZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tV = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < tV {
		goto c7
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = tW
	if tW != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
c7:
	tX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tX
	ga = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ga == tX {
		mi = kJ
		mj = tU
		goto aZ
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < tY {
		goto c8
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = tZ
	if tZ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	t0 = Fn6092(m, d, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t0
	if t0 != 0 {
		goto hg
	}
	cy = 0
	cz = f5
	cA = 2047
q:
	cB = 0
	k = cB
	v = cy
	l = cB
	n = cB
	o = cB
	p = g
	q = y
	r = cB
	s = cB
	t = z
	u = e
	w = cz
	x = cA
	goto a
fn:
	tf = 0
	G3 = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[138])))
	kq = Fn5917(m, g, tf, G6, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kq
	tg = 2032
	if kq == tf {
		cH = g
		cI = aE
		cJ = kp
		cK = tg
		goto i
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, G7)
	a = m.M
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kq
	f2 = f1
	f3 = aE
hh:
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+152))
	th = Fn5918(m, G8, G9, b+188, b+132, b+204, Ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = th
	bv = 0
	switch th + 1 {
	case 0:
		k = bv
		v = bv
		l = bv
		n = bv
		o = bv
		p = g
		q = f2
		r = bv
		s = bv
		t = f3
		u = e
		w = f1
		x = tg
		goto a
	case 1:
		goto hi
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, f2)
	a = m.M
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kr
	dT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kr
	Hb = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[150])))
	Hc = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(Hc)+72))
	if tj == kr {
		goto hj
	}
	Hd = m.T0[tj].(func(*base.Module, int32, int32) int32)(m, dT, ti)
	a = m.M
	bw = Hd
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	if bw != 0 {
		goto hl
	}
	cD = 0
	cE = f1
	cF = 2033
	goto k
hi:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tn = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < tn {
		goto c9
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = to
	if to != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	y = f2
	z = f3
	goto b6
hm:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ks
	f4 = 2034
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[151])))
	aG = Fn5681(m, Hh)
	a = m.M
	if aG != 0 {
		goto hn
	}
	cD = 0
	cE = ks
	cF = f4
	goto k
hj:
	He = m.Env.PyObject_GetAttr(m, dT, ti)
	a = m.M
	bw = He
	goto hk
hl:
	tk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tk {
		goto da
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tl
	if tl != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Hf = m.G17
	if bw != Hf {
		f2 = aw
		f3 = dT
		goto hh
	}
	goto hm
hn:
	kt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Hi = m.G27
	if kt != Hi {
		goto ho
	}
	tm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tm {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = tm + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	gH = aw
	goto cZ
ho:
	Hj = m.G26
	if kt != Hj {
		goto hq
	}
	Hk = m.G26
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+44))
	Hm = m.T0[Hl].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	dU = Hm
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	if dU != 0 {
		gH = dU
		goto cZ
	}
	goto cY
hq:
	Hn = m.G10
	if kt == Hn {
		Ho = m.G10
		Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+44))
		Hq = m.T0[Hp].(func(*base.Module, int32) int32)(m, aw)
		a = m.M
		dU = Hq
		goto db
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[152])))
	Ht = m.Env.PyObject_Format(m, aw, Hs)
	a = m.M
	dU = Ht
	goto db
g4:
	Hx = m.Env.PyObject_GetAttr(m, f, tp)
	a = m.M
	aH = Hx
	goto g5
c1:
	xs = 0
	cy = xs
	cz = xs
	cA = xr
	goto q
aX:
	cy = 0
	cz = mk
	cA = ml
	goto q
aZ:
	cy = mi
	cz = 0
	cA = mj
	goto q
g8:
	HJ = m.Env.PyObject_GetAttr(m, dV, tx)
	a = m.M
	kx = HJ
	goto g9
he:
	HU = m.Env.PyObject_GetAttr(m, kI, tS)
	a = m.M
	f9 = HU
	goto hf
hg:
	gb = 0
	dY = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[153])))
	H1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[154])))
	H2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[100])))
	H3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[155])))
	co = Fn5688(m, dY+858400, gb, H0, gb, H1, H2, H3)
	a = m.M
	if co == 0 {
		cy = 0
		cz = gb
		cA = 2048
		goto q
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H5
	H6 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dZ
	if dZ == 0 {
		ua = co
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < t1 {
		t2 = dZ
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = t1 + 1
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t2 = H7
hs:
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[157])))
	Ia = m.Env.PyObject_Vectorcall(m, H9, b+52, int32(-2147483647), t2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	t3 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < t3 {
		goto dc
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = t4
	if t4 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < t5 {
		goto dd
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = t6
	if t6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dd:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t7 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < t7 {
		goto de
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = t8
	if t8 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
de:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t9
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto ht
	}
	ua = t9
hr:
	cy = ua
	cz = gb
	cA = 2046
	goto q
ht:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kN
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[158])))
	ub = m.Env.PyObject_HasAttrWithError(m, f, Id)
	a = m.M
	if ub != -1 {
		goto hu
	}
	aN = 0
	aO = kN
	aP = 2050
c:
	ec = 0
	k = ec
	v = aN
	l = ec
	n = ec
	o = ec
	p = g
	q = y
	r = ec
	s = A
	t = z
	u = e
	w = aO
	x = aP
	goto a
hu:
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[159])))
	uc = m.Env.PyObject_HasAttrWithError(m, f, If)
	a = m.M
	if uc == -1 {
		aN = 0
		aO = kN
		aP = 2051
		goto c
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gc
	ud = 2053
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[160])))
	a5 = Fn5681(m, Ih)
	a = m.M
	if a5 == 0 {
		aN = 0
		aO = gc
		aP = ud
		goto c
	}
	Ii = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[161])))
	Ij = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(Ij)+72))
	if uf == 0 {
		goto hv
	}
	Ik = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, a5, ue)
	a = m.M
	kO = Ik
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kO
	if kO == 0 {
		aN = a5
		aO = gc
		aP = ud
		goto c
	}
	ug = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ug {
		goto df
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uh
	if uh != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
df:
	Im = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[162])))
	In = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uj = *(*int32)(unsafe.Add(a, uint32(In)+72))
	if uj == 0 {
		goto hx
	}
	Io = m.T0[uj].(func(*base.Module, int32, int32) int32)(m, f, ui)
	a = m.M
	ax = Io
hy:
	if ax != 0 {
		goto hz
	}
	aN = 0
	aO = gc
	aP = 2054
	goto c
hv:
	Il = m.Env.PyObject_GetAttr(m, a5, ue)
	a = m.M
	kO = Il
	goto hw
hx:
	Ip = m.Env.PyObject_GetAttr(m, f, ui)
	a = m.M
	ax = Ip
	goto hy
hz:
	gd = 0
	uk = m.Env.PyList_New(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uk
	if uk == 0 {
		Fn5650(m, 0)
		a = m.M
		aN = ax
		aO = gd
		aP = 2056
		goto c
	}
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ul
	Iq = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[163])))
	kP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ir = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Ir)+72))
	if un == ul {
		goto hA
	}
	Is = m.T0[un].(func(*base.Module, int32, int32) int32)(m, kP, um)
	a = m.M
	d0 = Is
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	uo = 0
	kQ = 2058
	if d0 == uo {
		kY = uo
		kZ = kQ
		goto a0
	}
	Iu = m.G5
	if d0 != Iu {
		goto hC
	}
	up = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = up + 23007
	Iv = m.G4
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	Ix = m.Env.PyErr_Format(m, Iw, up+125025, b)
	a = m.M
	Fn5650(m, 0)
	a = m.M
	aN = ax
	aO = gd
	aP = kQ
	goto c
hA:
	It = m.Env.PyObject_GetAttr(m, kP, um)
	a = m.M
	d0 = It
	goto hB
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	uF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uF {
		goto dg
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uG
	if uG != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dg:
	Fn5650(m, ge)
	a = m.M
	IN = m.G17
	IO = m.G18
	if ub != 0 {
		goto hE
	}
	E = IN
hF:
	uH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uH {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = uH + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IP = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	IQ = m.G12
	if IP != IQ {
		gf = -2147483646
		gg = ch
		goto a1
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < uI {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = uI + 1
hH:
	uJ = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < uJ {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = uJ + 1
hI:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k2
	k4 = 3
	k5 = b + 48
	uK = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < uK {
		gf = k4
		gg = k5
		goto a1
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = uL
	if uL != 0 {
		gf = k4
		gg = k5
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	gf = k4
	gg = k5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	IR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	IS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = IS
	IT = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 == 0 {
		uY = ax
		goto hJ
	}
	uM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uM {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = uM + 1
hK:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IV = m.Env.PyObject_Vectorcall(m, IU, gg, gf, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, IW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uN {
		goto dh
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uO
	if uO != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dh:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uP = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < uP {
		goto di
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = uQ
	if uQ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
di:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uR {
		goto dj
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = uS
	if uS != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uT {
		goto dk
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uU
	if uU != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dk:
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uV
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	uW = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < uW {
		goto dl
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = uX
	if uX != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C != 0 {
		goto hL
	}
	uY = uV
hJ:
	aN = uY
	aO = 0
	aP = 2053
	goto c
a0:
	Fn5650(m, kY)
	a = m.M
	aN = ax
	aO = gd
	aP = kZ
	goto c
hC:
	kR = 0
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[165])))
	bx = Fn5917(m, d0, kR, Iz, b+188, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	if bx == kR {
		kY = kR
		kZ = kQ
		goto a0
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	uq = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < uq {
		goto dm
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = ur
	if ur != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
dm:
	us = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = us
	IA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5650(m, IA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	IB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ge = us
hM:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ut
	IC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	uu = Fn5918(m, bx, IC, b+160, ut, b+104, IB)
	a = m.M
	switch uu + 1 {
	case 0:
		uC = ge
		uD = uu
		uE = 2058
		goto hN
	case 1:
		goto hD
	default:
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5650(m, ge)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	uv = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < uv {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = uv + 1
hO:
	ID = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[166])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	IE = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if ux == 0 {
		goto hP
	}
	IF = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, kV, uw)
	a = m.M
	cp = IF
hQ:
	uy = 2057
	if cp == 0 {
		kX = uy
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	IH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IH
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	uz = 0
	kW = m.Env.PyObject_VectorcallMethod(m, IJ, b+48, int32(-2147483645), uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kW
	IK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, IK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = uz
	uA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uA {
		goto do
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uB
	if uB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
do:
	if kW == 0 {
		kX = uy
		goto dn
	}
	IL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	IM = Fn6035(m, IL, kW)
	a = m.M
	if IM == 0 {
		ge = kT
		goto hM
	}
	kX = 2056
dn:
	uC = kT
	uD = 1
	uE = kX
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = uD
	kY = uC
	kZ = uE
	goto a0
hP:
	IG = m.Env.PyObject_GetAttr(m, kV, uw)
	a = m.M
	cp = IG
	goto hQ
hE:
	E = IO
	goto hF
hL:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[168])))
	aI = Fn5681(m, IY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == d1 {
		gG = d1
		goto z
	}
	IZ = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[169])))
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(I0)+72))
	if u0 == 0 {
		goto hR
	}
	I1 = m.T0[u0].(func(*base.Module, int32, int32) int32)(m, k8, uZ)
	a = m.M
	aJ = I1
hS:
	if aJ == 0 {
		gG = d1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	u1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < u1 {
		u2 = aJ
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u1 + 1
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	u2 = I3
hT:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u2
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[165])))
	cq = m.Env.PyObject_VectorcallMethod(m, I5, b+48, int32(-2147483647), gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, I6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	u3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < u3 {
		goto dp
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u4
	if u4 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dp:
	if cq == 0 {
		gG = gh
		goto z
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I8 = m.G12
	if I7 == I8 {
		goto hU
	}
	by = aI
	gi = -2147483646
	gj = T
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	Ja = Fn5687(m, by, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < u9 {
		goto dq
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = va
	if va != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	vb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vb {
		goto dr
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vc
	if vc != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dr:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lc
	bz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bz == lc {
		gG = lc
		goto z
	}
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vd
	Jc = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[170])))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Jd = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Jd)+72))
	if vf == vd {
		goto hV
	}
	Je = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, ld, ve)
	a = m.M
	ay = Je
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	if ay != 0 {
		goto hX
	}
	vj = 0
hY:
	gl = 0
	k = gl
	v = gl
	l = bz
	n = gl
	o = gl
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = vj
	x = 2065
	goto a
z:
	eb = 0
	k = eb
	v = eb
	l = eb
	n = eb
	o = eb
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = gG
	x = 2063
	goto a
hR:
	I2 = m.Env.PyObject_GetAttr(m, k8, uZ)
	a = m.M
	aJ = I2
	goto hS
hU:
	k9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k9
	cr = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < u5 {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = u5 + 1
hZ:
	u6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < u6 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = u6 + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	la = 3
	lb = b + 48
	u7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < u7 {
		by = cr
		gi = la
		gj = lb
		goto a2
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = u8
	if u8 != 0 {
		by = cr
		gi = la
		gj = lb
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	by = cr
	gi = la
	gj = lb
	goto a2
hV:
	Jf = m.Env.PyObject_GetAttr(m, ld, ve)
	a = m.M
	ay = Jf
	goto hW
h1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[171])))
	aK = Fn5681(m, Jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK == gm {
		xq = gm
		goto ds
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Jm = m.G12
	if Jl == Jm {
		goto h2
	}
	bA = aK
	d3 = 0
	gn = -2147483645
	gp = ch
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d3
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jo
	Jp = Fn5687(m, bA, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jp
	Fn5650(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	vo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vo {
		goto dt
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vp
	if vp != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dt:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lg
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if H == lg {
		xq = lg
		goto ds
	}
	vq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < vq {
		goto du
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = vr
	if vr != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
du:
	vs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vs
	Jq = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[111])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Jr = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(Jr)+72))
	if vu == vs {
		goto h3
	}
	Js = m.T0[vu].(func(*base.Module, int32, int32) int32)(m, lh, vt)
	a = m.M
	V = Js
h4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	vv = 0
	if V == vv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	vw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < vw {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = vw + 1
h5:
	Ju = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[162])))
	Jv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(Jv)+72))
	if vy == 0 {
		goto h6
	}
	Jw = m.T0[vy].(func(*base.Module, int32, int32) int32)(m, f, vx)
	a = m.M
	gq = Jw
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gq
	if gq == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Jy = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[173])))
	if bB == 0 {
		goto a4
	}
	vz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vz {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = vz + 1
h8:
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[174])))
	JB = m.Env.PyObject_VectorcallMethod(m, JA, b+48, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = JB
	Fn5650(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vA = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < vA {
		goto dv
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = vB
	if vB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vC {
		goto dw
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vD
	if vD != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dw:
	vE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < vE {
		goto dx
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = vF
	if vF != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dx:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lj
	K = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if K != 0 {
		goto h9
	}
a4:
	lk = 0
	k = lk
	v = lk
	l = H
	n = lk
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = vv
	x = 2068
	goto a
hX:
	vg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vg {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = vg + 1
ia:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[165])))
	Ji = m.Env.PyObject_VectorcallMethod(m, Jh, b+48, int32(-2147483647), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ji
	Fn5650(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	vh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vh {
		goto dy
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = vi
	if vi != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if F != 0 {
		goto h1
	}
	vj = gk
	goto hY
ds:
	mh = 0
	k = mh
	v = mh
	l = bz
	n = mh
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = xq
	x = 2066
	goto a
h2:
	cs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	vk = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < vk {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = vk + 1
ib:
	vl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < vl {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = vl + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	le = 4
	lf = b + 48
	vm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vm {
		bA = cs
		d3 = d2
		gn = le
		gp = lf
		goto a3
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vn
	if vn != 0 {
		bA = cs
		d3 = d2
		gn = le
		gp = lf
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bA = cs
	d3 = d2
	gn = le
	gp = lf
	goto a3
h3:
	Jt = m.Env.PyObject_GetAttr(m, lh, vt)
	a = m.M
	V = Jt
	goto h4
h9:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ll
	lm = 2070
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[160])))
	a7 = Fn5681(m, JD)
	a = m.M
	if a7 == ll {
		xn = lj
		xo = lm
		goto dz
	}
	JE = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[175])))
	JF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(JF)+72))
	if vH == 0 {
		goto id
	}
	JG = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, a7, vG)
	a = m.M
	ln = JG
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ln
	if ln != 0 {
		goto ig
	}
	k = lj
	v = a7
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = 0
	x = lm
	goto a
h6:
	Jx = m.Env.PyObject_GetAttr(m, f, vx)
	a = m.M
	gq = Jx
	goto h7
dz:
	xp = 0
	k = xn
	v = xp
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = xp
	x = xo
	goto a
id:
	JH = m.Env.PyObject_GetAttr(m, a7, vG)
	a = m.M
	ln = JH
	goto ie
ig:
	vI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vI {
		goto dA
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vJ
	if vJ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dA:
	vK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < vK {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = vK + 1
ih:
	d4 = 0
	bC = m.Env.PyList_New(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if bC == d4 {
		aL = d4
		aM = d4
		goto d
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lo
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[130])))
	a8 = Fn5681(m, JJ)
	a = m.M
	if a8 != 0 {
		goto ii
	}
	aL = lo
	aM = 0
d:
	Fn5650(m, aL)
	a = m.M
	k = d4
	v = E
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = aM
	x = 2076
	goto a
ii:
	JK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[176])))
	JL = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(JL)+72))
	if vM == 0 {
		goto ij
	}
	JM = m.T0[vM].(func(*base.Module, int32, int32) int32)(m, a8, vL)
	a = m.M
	lp = JM
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lp
	if lp == 0 {
		aL = lo
		aM = a8
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vN {
		goto dB
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vO
	if vO != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dB:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JO = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	JP = m.G12
	if JO != JP {
		gr = -2147483647
		gs = T
		goto a5
	}
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < vP {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = vP + 1
il:
	vQ = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < vQ {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = vQ + 1
im:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ls
	lu = 2
	lv = b + 48
	vR = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < vR {
		gr = lu
		gs = lv
		goto a5
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = vS
	if vS != 0 {
		gr = lu
		gs = lv
		goto a5
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	gr = lu
	gs = lv
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JQ
	JR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JS = Fn5687(m, JR, gs, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = JS
	JT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, JT)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gt
	lw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	vT = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < vT {
		goto dC
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = vU
	if vU != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ct != 0 {
		goto in
	}
	aL = 0
	aM = gt
	goto d
ij:
	JN = m.Env.PyObject_GetAttr(m, a8, vL)
	a = m.M
	lp = JN
	goto ik
in:
	vV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	JU = m.G14
	if vV == JU {
		goto io
	}
	JV = m.G13
	if vV != JV {
		goto ip
	}
io:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	vW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < vW {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = vW + 1
iq:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = vX
	ly = vX
ir:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	v0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < v0 {
		goto dD
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = v1
	if v1 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
dD:
	gu = 0
is:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ly != 0 {
		goto it
	}
	JX = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	JY = m.G14
	v2 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JX != JY {
		goto iu
	}
	if v2 <= gv {
		goto A
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(JZ+gv<<2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(lA)))
	if v3 < 1073741824 {
		v5 = v3
		lC = lA
		goto dE
	}
	gw = lA
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J0 + 1
	bF = gw
iv:
	Fn5650(m, gu)
	a = m.M
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xk
	K7 = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[177])))
	K8 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(K8)+72))
	if xm == xk {
		goto iw
	}
	K9 = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, bF, xl)
	a = m.M
	gF = K9
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	mg = 0
	if gF == mg {
		aL = bF
		aM = mg
		goto d
	}
	Lb = Fn6035(m, bC, gF)
	a = m.M
	if Lb == 0 {
		gu = bF
		goto is
	}
	aL = bF
	aM = mg
	goto d
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	lx = m.Env.PyObject_GetIter(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lx
	if lx == 0 {
		aL = 0
		aM = gt
		goto d
	}
	vY = 0
	JW = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(JW)+112))
	if vZ == vY {
		aL = vY
		aM = gt
		goto d
	}
	ly = vZ
	goto ir
A:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v7 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < v7 {
		goto dG
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = v8
	if v8 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	Fn5650(m, gu)
	a = m.M
	J4 = m.G17
	J5 = m.G18
	if uc != 0 {
		goto iy
	}
	gx = J4
iz:
	v9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < v9 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = v9 + 1
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gx
	J6 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[133])))
	lF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J7 = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(J7)+72))
	if wb == 0 {
		goto iB
	}
	J8 = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, lF, wa)
	a = m.M
	cu = J8
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	lG = 0
	if cu == lG {
		mf = lG
		goto dH
	}
	Ka = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[178])))
	Kb = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(Kb)+72))
	if wd == 0 {
		goto iD
	}
	Kc = m.T0[wd].(func(*base.Module, int32, int32) int32)(m, cu, wc)
	a = m.M
	lH = Kc
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lH
	if lH == 0 {
		mf = lG
		goto dH
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	we = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < we {
		goto dI
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = wf
	if wf != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
dI:
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wg
	Ke = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[179])))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Kf = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(Kf)+72))
	if wi == wg {
		goto iF
	}
	Kg = m.T0[wi].(func(*base.Module, int32, int32) int32)(m, lJ, wh)
	a = m.M
	lK = Kg
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lK
	if lK != 0 {
		goto iH
	}
	mf = 0
dH:
	k = 0
	v = E
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = mf
	x = 2081
	goto a
it:
	lD = m.T0[ly].(func(*base.Module, int32) int32)(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lD
	if lD != 0 {
		bF = lD
		goto iv
	}
	v6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v6 == 0 {
		goto A
	}
	J1 = m.G25
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
	J3 = Fn5724(m, v6, J2)
	a = m.M
	if J3 != 0 {
		goto iI
	}
	aL = gu
	aM = 0
	goto d
dE:
	*(*int32)(unsafe.Add(a, uint32(lC))) = v5 + 1
	gw = lC
	goto dF
iu:
	if v2 <= gv {
		goto A
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d5+gv<<2+16)))
	v4 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < v4 {
		gw = lB
		goto dF
	}
	v5 = v4
	lC = lB
	goto dE
iI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
iy:
	gx = J5
	goto iz
iB:
	J9 = m.Env.PyObject_GetAttr(m, lF, wa)
	a = m.M
	cu = J9
	goto iC
iD:
	Kd = m.Env.PyObject_GetAttr(m, cu, wc)
	a = m.M
	lH = Kd
	goto iE
iF:
	Kh = m.Env.PyObject_GetAttr(m, lJ, wh)
	a = m.M
	lK = Kh
	goto iG
iH:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wj = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < wj {
		goto dJ
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = wk
	if wk != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
dJ:
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wl
	lM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Ki = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	Kj = m.G12
	if Ki != Kj {
		gy = -2147483646
		d6 = wl
		gz = ch
		goto a6
	}
	cv = *(*int32)(unsafe.Add(a, uint32(lM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < wm {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = wm + 1
iJ:
	wn = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < wn {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = wn + 1
iK:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lN
	lP = 3
	lQ = b + 48
	wo = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < wo {
		gy = lP
		d6 = cv
		gz = lQ
		goto a6
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = wp
	if wp != 0 {
		gy = lP
		d6 = cv
		gz = lQ
		goto a6
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	gy = lP
	d6 = cv
	gz = lQ
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Kl
	Km = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	if d7 == 0 {
		wF = E
		goto iL
	}
	wq = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < wq {
		wr = d7
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = wq + 1
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wr = Kn
iM:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Kp = m.Env.PyObject_Vectorcall(m, Ko, gz, gy, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Kp
	Fn5650(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ws = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ws {
		goto dK
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = wt
	if wt != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dK:
	wu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wu {
		goto dL
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wv
	if wv != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ww = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < ww {
		goto dM
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = wx
	if wx != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	lS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wy = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < wy {
		goto dN
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = wz
	if wz != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wA = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < wA {
		goto dO
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = wB
	if wB != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wC = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < wC {
		goto dP
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = wD
	if wD != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
dP:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wE
	az = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if az != 0 {
		goto iN
	}
	wF = wE
iL:
	wG = 0
	k = wG
	v = wF
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = wG
	x = lm
	goto a
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lV
	wH = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < wH {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = wH + 1
iO:
	Kq = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[181])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Kr = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(Kr)+72))
	if wJ == 0 {
		goto iP
	}
	Ks = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, lW, wI)
	a = m.M
	bD = Ks
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	lX = 2083
	if bD == 0 {
		xn = az
		xo = lX
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bD
	wK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wK {
		wL = bD
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = wK + 1
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wL = Ku
iR:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wL
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[165])))
	Kx = m.Env.PyObject_VectorcallMethod(m, Kw, b+48, int32(-2147483647), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gA
	lY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wM = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < wM {
		goto dQ
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = wN
	if wN != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if wO != 0 {
		goto iS
	}
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = gA
	x = lX
	goto a
iP:
	Kt = m.Env.PyObject_GetAttr(m, lW, wI)
	a = m.M
	bD = Kt
	goto iQ
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kz
	lZ = 0
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[182])))
	KC = m.Env.PyObject_VectorcallMethod(m, KB, b+48, int32(-2147483645), lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KC
	KD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lZ
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < wP {
		goto dR
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = wQ
	if wQ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cw == 0 {
		k = az
		v = 0
		l = H
		n = K
		o = F
		p = g
		q = y
		r = C
		s = A
		t = z
		u = e
		w = lZ
		x = lX
		goto a
	}
	wR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wR {
		goto dS
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wS
	if wS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dS:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gB
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[171])))
	d8 = Fn5681(m, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	if d8 == gB {
		xj = gB
		goto dT
	}
	KG = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	KH = m.G12
	if KG != KH {
		gC = ch
		gD = -2147483645
		goto a7
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	wT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < wT {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = wT + 1
iT:
	wU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < wU {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = wU + 1
iU:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	l7 = 4
	l8 = b + 48
	wV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < wV {
		gC = l8
		gD = l7
		goto a7
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = wW
	if wW != 0 {
		gC = l8
		gD = l7
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	gC = l8
	gD = l7
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	KI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KI
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KK
	KL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	KM = Fn5687(m, KL, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KM
	KN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, KN)
	a = m.M
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wX
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wY = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < wY {
		goto dU
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = wZ
	if wZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
dU:
	w0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cx == w0 {
		xj = wX
		goto dT
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < w1 {
		goto dV
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = w2
	if w2 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dV:
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w3
	KO = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[107])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+12))
	KP = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(KP)+72))
	if w5 == w3 {
		goto iV
	}
	KQ = m.T0[w5].(func(*base.Module, int32, int32) int32)(m, ma, w4)
	a = m.M
	bE = KQ
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bE
	if bE != 0 {
		goto iX
	}
	xa = 0
iY:
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = cx
	w = xa
	x = 2085
	goto a
dT:
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = cw
	w = xj
	x = 2084
	goto a
iV:
	KR = m.Env.PyObject_GetAttr(m, ma, w4)
	a = m.M
	bE = KR
	goto iW
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	KX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	KY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6015(m, dH, KX, KY, KZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[110])))
	d9 = Fn5736(m, Q, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	xb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < xb {
		goto dW
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = xc
	if xc != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dW:
	if d9 != 0 {
		goto i0
	}
	gN = az
	gO = H
	gP = K
	gQ = F
	gR = g
	gS = y
	gT = C
	gU = A
	gV = z
	gW = cx
	goto aF
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	w6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < w6 {
		w7 = bE
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = w6 + 1
	KS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w7 = KS
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w7
	mb = 0
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[184])))
	KV = m.Env.PyObject_VectorcallMethod(m, KU, b+48, int32(-2147483646), mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KV
	KW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, KW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	w8 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < w8 {
		goto dX
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = w9
	if w9 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if gE != 0 {
		goto iZ
	}
	xa = mb
	goto iY
i0:
	xd = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < xd {
		goto dY
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = xe
	if xe != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dY:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6015(m, dE, K2, K3, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gE
	K5 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[110])))
	ea = Fn5736(m, G, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	xf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= xf {
		goto dZ
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = xg
	if xg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dZ:
	if ea == 0 {
		bI = az
		bJ = md
		bK = H
		bL = K
		bM = F
		bN = h
		bO = N
		bP = g
		bQ = y
		bR = C
		bS = A
		bT = z
		bU = cx
		cP = iY
		bV = B
		bW = f
		goto g
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xh {
		goto d0
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xi
	if xi != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
d0:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = me
	ew = az
	ex = me
	ey = H
	ez = K
	eA = F
	eB = h
	eC = N
	eD = g
	eE = y
	eF = C
	eG = A
	eH = z
	eI = cx
	mK = gE
	eJ = B
	eK = f
	goto bo
iw:
	La = m.Env.PyObject_GetAttr(m, bF, xl)
	a = m.M
	gF = La
	goto ix
g0:
	xF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < xF {
		xG = ef
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = xF + 1
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xG = Lj
i2:
	Lk = m.Env.PyObject_Vectorcall(m, a9, gJ, gI, xG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Lk
	Fn5650(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xH = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < xH {
		goto d1
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = xI
	if xI != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xJ = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < xJ {
		goto d2
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = xK
	if xK != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
d2:
	xL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xL
	xM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < xM {
		goto d3
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = xN
	if xN != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
d3:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if xO == 0 {
		cD = xL
		cE = 0
		cF = f4
		goto k
	}
	gK = 0
	Fn5735(m, xO, gK, gK, gK)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xP = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < xP {
		goto d4
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = xQ
	if xQ != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
d4:
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xR
	cD = xR
	cE = gK
	cF = f4
	goto k
fh:
	Lz = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	mu = Lz
	goto fi
ff:
	LV = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	my = LV
	goto fg
fc:
	mB = 0
	yo = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < yo {
		bX = ek
		bY = mB
		bZ = b
		b0 = d
		hb = as
		b1 = el
		b2 = I
		b3 = em
		b4 = en
		b5 = h
		b6 = N
		b7 = eo
		b8 = ep
		b9 = eq
		ca = er
		cb = es
		cc = et
		cd = B
		ce = f
		goto t
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = yp
	if yp != 0 {
		bX = ek
		bY = mB
		bZ = b
		b0 = d
		hb = as
		b1 = el
		b2 = I
		b3 = em
		b4 = en
		b5 = h
		b6 = N
		b7 = eo
		b8 = ep
		b9 = eq
		ca = er
		cb = es
		cc = et
		cd = B
		ce = f
		goto t
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	bX = ek
	bY = mB
	bZ = b
	b0 = d
	hb = as
	b1 = el
	b2 = I
	b3 = em
	b4 = en
	b5 = h
	b6 = N
	b7 = eo
	b8 = ep
	b9 = eq
	ca = er
	cb = es
	cc = et
	cd = B
	ce = f
	goto t
d5:
	W = 0
	ew = yE
	ex = aZ
	ey = W
	ez = W
	eA = W
	eB = W
	eC = W
	eD = W
	eE = W
	eF = W
	eG = W
	eH = W
	eI = aY
	mK = yF
	eJ = W
	eK = l1
	goto bo
e8:
	yD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yD {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yD + 1
i3:
	yE = 0
	yF = aY
	goto d5
e9:
	Mw = m.Env.PyObject_GetAttr(m, mC, yu)
	a = m.M
	bH = Mw
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bH
	yx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yx {
		yy = bH
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = yx + 1
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yy = Mx
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yy
	mD = 0
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[184])))
	MA = m.Env.PyObject_VectorcallMethod(m, Mz, b+48, int32(-2147483646), mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = MA
	MB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn5650(m, MB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yz = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < yz {
		goto d6
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = yA
	if yA != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	yB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if yB == 0 {
		yI = 0
		yJ = mD
		yK = yw
		goto bJ
	}
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yC
	yE = yC
	yF = yB
	goto d5
e7:
	MW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn5650(m, MW)
	a = m.M
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mJ
	MX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn5650(m, MX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mJ
	MY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mJ
	Fn6015(m, dy, aW, dz, aX)
	a = m.M
	bX = bI
	bY = bJ
	bZ = b
	b0 = d
	hb = as
	b1 = bK
	b2 = I
	b3 = bL
	b4 = bM
	b5 = bN
	b6 = bO
	b7 = bP
	b8 = bQ
	b9 = bR
	ca = bS
	cb = bT
	cc = bU
	cd = bV
	ce = bW
	goto t
e5:
	MQ = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	mH = MQ
	goto e6
e4:
	M2 = m.G1
	M3 = m.Env.Py_EnterRecursiveCall(m, M2+12782)
	a = m.M
	if M3 != 0 {
		goto d7
	}
	zj = m.T0[zi].(func(*base.Module, int32, int32, int32) int32)(m, i, zh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zj != 0 {
		cQ = zj
		goto by
	}
	M4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M4 != 0 {
		goto d7
	}
	M5 = m.G1
	M6 = m.G20
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)))
	m.Env.PyErr_SetString(m, M7, M5+51519)
	a = m.M
d7:
	cQ = 0
	goto by
eW:
	zy = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < zy {
		goto d8
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = zz
	if zz != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
d8:
	Fn6015(m, dv, U, dw, bh)
	a = m.M
	Nc = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[110])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(Nd)+64))
	if zB != 0 {
		goto e3
	}
	Ne = m.Env.PyObject_Call(m, i, zA, int32(0))
	a = m.M
	cR = Ne
	goto ay
eX:
	Nk = m.G1
	Nl = m.Env.Py_EnterRecursiveCall(m, Nk+12782)
	a = m.M
	if Nl != 0 {
		goto d9
	}
	zZ = m.T0[zY].(func(*base.Module, int32, int32, int32) int32)(m, i, hl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zZ != 0 {
		aq = zZ
		goto bq
	}
	Nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if Nm != 0 {
		goto d9
	}
	Nn = m.G1
	No = m.G20
	Np = *(*int32)(unsafe.Add(a, uint32(No)))
	m.Env.PyErr_SetString(m, Np, Nn+51519)
	a = m.M
d9:
	aq = 0
	goto bq
eY:
	Nu = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	mM = Nu
	goto eZ
e2:
	AR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < AR {
		goto ea
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = AS
	if AS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ea:
	db = ew
	dc = eK
	dd = ex
	mP = b
	e8 = d
	de = ey
	df = I
	dg = ez
	dh = eA
	di = bm
	dj = eB
	dk = eC
	dl = eD
	dm = eE
	dn = eF
	do = eG
	dp = eH
	mQ = mK
	dq = eI
	dr = eJ
	goto a9
}
