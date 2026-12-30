//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p10"
	"unsafe"
)

func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, l, n, q, o, J, K, e, h, L, N, O, i int32
	var r, d, P, s, Q, t, R, j, S, T, U, u, v, V, c, W int32
	var w, X, x, Y, Z, aa, ab, ac, ad, y, ae, af, ag, z, A, f int32
	var B, C, D, g, E, F, G, k int32
	var ah int64
	var ai float64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	if l3 == p {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 90235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125401
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, j+124823, b)
	a = m.M
a:
	G = m.G1
	Fn389(m, G+90216, 3212, G+2451)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if c == 0 {
		goto i
	}
	W = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	X = m.G31
	if c == w {
		f = X
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = m.G36
	if x != Y {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = m.G30
	if Z&-6 != 8 {
		f = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = m.G30
	ad = m.G31
	if ab == 1 {
		goto m
	}
	y = ac
n:
	f = y
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		k = g
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto d
o:
	V = m.Env.PyObject_GetAttr(m, d, s)
	a = m.M
	c = V
	goto h
p:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto o
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	c = R
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	d = i
	goto c
g:
	o = 0
	J = m.G1
	K = Fn526(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, J+90235, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < o {
		goto p
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 90235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125401
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+124823, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
i:
	Fn369(m, c)
	a = m.M
	D = m.G1
	Fn389(m, D+90216, 3214, D+2451)
	a = m.M
	g = 0
	goto e
l:
	ae = m.G35
	if x != ae {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = m.G30
	ag = m.G31
	if base.F64_eq(ai, float64(1)) != 0 {
		goto s
	}
	z = af
t:
	f = z
	goto b
m:
	y = ad
	goto n
r:
	A = m.Env.PyObject_RichCompare(m, c, w, int32(2))
	a = m.M
	if A == 0 {
		goto i
	}
	f = A
	goto b
s:
	z = ag
	goto t
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, yN, b, c, yO, yP, yQ, ji, jj, jk, yR, yS, fB, yT, yU, b7 int32
	var jl, yV, yW, yX, yY, yZ, jm, dz, fC, jn, jo, jp, y0, y1, y2, y3 int32
	var b8, jq, y4, y5, y6, y7, y8, jr, dA, fD, js, jt, ju, y9, za, zb int32
	var zc, b9, jv, zd, ze, zf, zg, zh, jw, dB, fE, jx, jy, jz, zi, zj int32
	var zk, jA, jB, zl, fF, zm, ca, jC, jD, zn, zo, zp, zq, zr, jE, zs int32
	var jF, zt, jG, ai, zu, zv, fG, fH, jH, jI, jJ, jK, jL, cb, jM, zw int32
	var zx, jN, zy, dC, jO, jP, jQ, jR, zz, dD, jS, jT, zA, zB, zC, zD int32
	var zE, cc, jU, zF, dE, jV, zG, zH, zI, zJ, jW, jX, dF, fI, jY, jZ int32
	var j0, zK, zL, zM, j1, zN, fJ, zO, cd, j2, j3, zP, zQ, zR, zS, zT int32
	var j4, zU, ce, j5, zV, zW, zX, cf, dG, bx, zY, j6, j7, zZ, z0, z1 int32
	var j8, z2, j9, z3, z4, V, z5, cg, fK, ka, z6, fL, z7, ch, kb, kc int32
	var z8, z9, Aa, kd, Ab, fM, Ac, aW, Ad, ke, Ae, kf, Af, Ag, fN, Ah int32
	var kg, kh, fO, Ai, Aj, ki, kj, kk, fP, kl, km, fQ, Ak, Al, ci, fR int32
	var Am, An, Ao, Ap, fS, Aq, fT, Ar, fU, kn, As, At, ko, kp, Au, kq int32
	var cj, kr, Av, by, fV, ks, kt, dH, Aw, Ax, ku, kv, kw, Ay, fW, Az int32
	var dI, fX, kx, ky, kz, AA, aj, AB, kA, AC, kB, AD, AE, dJ, AF, aX int32
	var kC, kD, AG, aY, AH, ck, AI, AJ, AK, fY, AL, AM, AN, AO, AP, AQ int32
	var AR, AS, kE, AT, kF, u, fZ, kG, kH, AU, AV, AW, AX, AY, kI, kJ int32
	var kK, dK, kL, kM, AZ, f0, A0, cl, kN, kO, A1, A2, A3, A4, A5, kP int32
	var kQ, kR, ak, A6, kS, A7, kT, A8, A9, dL, Ba, kU, kV, Bb, aZ, Bc int32
	var cm, Bd, Be, Bf, f1, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, kW, Bo, kX int32
	var W, f2, kY, kZ, k0, k1, k2, k3, f3, Bp, k4, k5, k6, f4, Bq, Br int32
	var cn, Bs, bz, Bt, f5, Bu, Bv, Bw, Bx, By, k7, al, Bz, BA, BB, BC int32
	var BD, f6, k8, k9, BE, la, lb, BF, BG, BH, lc, BI, f7, BJ, co, ld int32
	var le, BK, BL, BM, lf, BN, f8, BO, dM, BP, lg, BQ, lh, BR, BS, am int32
	var BT, f9, li, lj, lk, BU, ll, BV, lm, BW, BX, ga, BY, ln, lo, lp int32
	var lq, BZ, B0, B1, lr, gb, ls, lt, gc, B2, gd, lu, B3, B4, lv, lw int32
	var B5, B6, ge, lx, B7, ly, gf, B8, B9, lz, Ca, Cb, Cc, Cd, lA, lB int32
	var Ce, cp, lC, Cf, Cg, lD, lE, Ch, lF, lG, dN, Ci, Cj, lH, L, lI int32
	var gg, Ck, gh, a0, Cl, Cm, Cn, Co, gi, lJ, Cp, gj, lK, lL, gk, dO int32
	var gl, lM, Cq, Cr, Cs, Ct, lN, lO, Cu, lP, lQ, Cv, gm, Cw, cq, lR int32
	var lS, Cx, Cy, Cz, gn, CA, gp, CB, dP, CC, lT, CD, lU, CE, CF, S int32
	var CG, gq, lV, lW, lX, CH, dQ, CI, CJ, lY, CK, CL, lZ, l3, CM, CN int32
	var CO, CP, l4, CQ, l5, l6, CR, l7, l8, gr, l9, ma, mb, CS, mc, gs int32
	var md, me, CT, dR, mf, mg, CU, mh, mi, dS, mj, mk, a1, ml, CV, CW int32
	var CX, a2, mm, CY, CZ, C0, mn, mo, mp, mq, bA, mr, C1, cr, C2, gt int32
	var C3, C4, ms, mt, mu, mv, C5, mw, mx, gu, my, mz, C6, gv, C7, cs int32
	var mA, mB, C8, C9, Da, Db, Dc, mC, an, Dd, mD, De, mE, Df, Dg, ao int32
	var Dh, gw, mF, mG, mH, Di, mI, Dj, Dk, Dl, mJ, Dm, dT, mK, mL, mM int32
	var mN, Dn, mO, mP, Do, mQ, gx, mR, mS, gy, mT, mU, mV, Dp, C, Dq int32
	var mW, mX, gz, gA, mY, mZ, m0, gB, gC, dU, m1, m2, F, m3, Dr, Ds int32
	var m4, m5, gD, m6, Dt, gE, gF, m7, Du, gG, gH, m8, Dv, gI, dV, m9 int32
	var Dw, na, dW, nb, nc, ct, nd, Dx, Dy, Dz, DA, gJ, ne, gK, nf, DB int32
	var DC, DD, gL, ng, gM, nh, dX, ni, cu, nj, cv, nk, DE, D, DF, DG int32
	var bB, nl, nm, DH, nn, no, DI, a3, DJ, cw, DK, cx, DL, DM, DN, np int32
	var nq, bC, bD, bE, dY, DO, nr, ns, dZ, DP, nt, nu, nv, d0, nw, nx int32
	var ny, d1, nz, nA, d2, nB, nC, nD, DQ, gN, aI, DR, nE, cy, nF, d3 int32
	var nG, DS, bF, cz, cA, nH, DT, gO, DU, cB, nI, nJ, DV, DW, DX, nK int32
	var ap, DY, nL, DZ, nM, D0, D1, gP, nN, nO, gQ, D2, D3, bG, gR, nP int32
	var nQ, gS, gT, gU, nR, nS, aJ, d4, d5, D4, D5, D6, D7, nT, gV, nU int32
	var nV, gW, nW, nX, gX, gY, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var n8, d6, cC, n9, d7, oa, D8, D9, Ea, ob, oc, a4, d8, od, oe, aK int32
	var of, d9, og, oh, oi, oj, ok, ea, gZ, ol, bH, om, bI, on, v, aq int32
	var oo, Eb, g0, Ec, cD, op, oq, Ed, Ee, Ef, or, ar, Eg, os, Eh, ot int32
	var Ei, Ej, g1, ou, ov, E, Ek, El, Em, En, ow, Eo, ox, g2, oy, g3 int32
	var g4, oz, oA, g5, oB, Ep, cE, oC, g6, g7, oD, Eq, oE, g8, bJ, Er int32
	var Es, Et, eb, g9, oF, ha, oG, Eu, oH, hb, oI, Ev, oJ, cF, hc, Ew int32
	var Ex, bK, ec, oK, oL, oM, ed, Ey, Ez, ee, oN, oO, oP, oQ, oR, oS int32
	var hd, he, oT, hf, EA, oU, EB, EC, as, oV, ED, EE, EF, EG, hg, oW int32
	var EH, oX, ef, oY, oZ, o0, EI, hh, EJ, cG, o1, o2, EK, EL, EM, o3 int32
	var at, EN, o4, EO, o5, EP, EQ, X, hi, o6, o7, ER, ES, eg, hj, o8 int32
	var o9, pa, pb, a5, cH, pc, pd, ET, EU, EV, EW, pe, EX, a6, pf, EY int32
	var pg, ph, pi, pj, pk, pl, hk, eh, pm, pn, hl, po, pp, hm, pq, pr int32
	var ps, ei, pt, pu, pv, ej, EZ, pw, ek, el, px, py, pz, pA, E0, em int32
	var E1, pB, pC, E2, E3, bL, bM, a7, a8, a9, pD, en, E4, eo, ep, pE int32
	var pF, pG, pH, E5, E6, pI, pJ, E7, E8, cI, E9, Fa, Fb, Fc, Fd, pK int32
	var pL, pM, hn, pN, pO, Fe, ho, Ff, cJ, pP, pQ, Fg, Fh, Fi, pR, Fj int32
	var hp, Fk, ba, Fl, pS, Fm, pT, Fn, Fo, hq, Fp, hr, pU, pV, pW, Fq int32
	var hs, Fr, cK, pX, pY, Fs, Ft, Fu, pZ, Fv, ht, Fw, bb, Fx, p0, Fy int32
	var p1, Fz, FA, bc, FB, p2, p3, hu, FC, FD, FE, FF, FG, cL, eq, p4 int32
	var p5, hv, p6, p7, p8, p9, qa, FH, qb, qc, cM, FI, FJ, FK, FL, FM int32
	var qd, qe, qf, hw, qg, FN, Y, qh, FO, hx, FP, cN, qi, qj, FQ, FR int32
	var FS, qk, FT, hy, FU, bd, FV, ql, FW, qm, FX, FY, hz, FZ, qn, qo int32
	var bN, F0, F1, qp, hA, qq, qr, qs, F2, hB, F3, cO, qt, qu, F4, F5 int32
	var F6, qv, F7, hC, F8, qw, qx, er, F9, qy, Ga, qz, Gb, Gc, be, Gd int32
	var hD, qA, qB, hE, Ge, qC, qD, qE, qF, qG, qH, qI, qJ, Gf, hF, Gg int32
	var cP, qK, qL, Gh, Gi, Gj, qM, Gk, hG, Gl, es, Gm, Gn, bO, hH, qN int32
	var qO, hI, hJ, hK, qP, qQ, et, aL, eu, Go, Gp, qR, cQ, qS, qT, hL int32
	var qU, qV, qW, Gq, qX, qY, cR, Gr, Gs, Gt, Gu, Gv, qZ, q0, q1, hM int32
	var q2, q3, Gw, hN, Gx, cS, q4, q5, Gy, Gz, GA, q6, GB, hO, GC, bf int32
	var GD, q7, GE, q8, GF, GG, hP, GH, hQ, q9, ra, rb, GI, hR, GJ, cT int32
	var rc, rd, GK, GL, GM, re, GN, hS, GO, bg, GP, rf, GQ, rg, GR, GS int32
	var bh, GT, rh, ri, hT, GU, GV, GW, GX, GY, cU, ev, rj, rk, hU, rl int32
	var rm, rn, ro, rp, GZ, rq, rr, rs, G2, hV, G3, cV, rt, ru, G4, G6 int32
	var G7, rv, G8, hW, G9, au, Ha, Hb, Hc, Hd, He, rw, rx, ry, rz, rA int32
	var rB, rC, Hf, hX, Hg, cW, rD, rE, Hh, Hi, Hj, rF, Hk, hY, Hl, bi int32
	var Hm, rG, Hn, rH, Ho, Hp, bj, Hq, rI, rJ, av, Hr, Hs, rK, rL, rM int32
	var rN, Ht, hZ, Hu, cX, rO, rP, Hv, Hw, Hx, rQ, Hy, h0, Hz, cY, rR int32
	var HA, rS, rT, rU, rV, bk, rW, rX, HB, h1, HC, cZ, rY, rZ, HD, HE int32
	var HF, r0, HG, h2, HH, ew, HI, r1, HJ, r2, HK, HL, h3, HM, h4, r3 int32
	var r4, r5, r6, HN, h5, HO, c0, r7, r8, HP, HQ, HR, r9, HS, h6, HT int32
	var ex, HU, sa, HV, sb, HW, HX, bl, HY, h7, sc, sd, se, HZ, H0, H1 int32
	var H2, c1, sf, sg, h8, sh, si, sj, sk, sl, H3, sm, sn, H4, h9, aM int32
	var H5, so, c2, sp, ey, sq, H6, c3, bP, c4, bm, sr, H7, H8, H9, bQ int32
	var ss, st, su, Ia, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, ia int32
	var ez, sG, sH, ib, eA, sI, sJ, Ib, sK, Ic, sL, aN, aO, bn, aP, Id int32
	var sM, Ie, If, Ig, Ih, Ii, ic, Ij, sN, id, sO, Ik, sP, ie, sQ, Il int32
	var Im, ig, In, ih, sR, Io, Ip, c5, sS, Iq, Ir, Is, ii, N, bR, It int32
	var Iu, sT, Iv, eB, Iw, sU, ij, Ix, sV, sW, Iy, Iz, bo, eC, ik, il int32
	var sX, sY, sZ, s0, s1, s2, eD, s3, IA, s4, IB, IC, ID, IE, s5, IF int32
	var IG, s6, IH, II, s7, s8, s9, ta, tb, tc, td, te, im, tf, tg, eE int32
	var th, ti, tj, IJ, tk, in, IK, tl, IL, IM, Z, c6, aa, tm, IN, io int32
	var IO, c7, tn, to, IP, IQ, IR, tp, ip, eF, IS, tq, IT, tr, IU, IV int32
	var aQ, iq, ts, tt, tu, tv, tw, tx, ty, tz, tA, c8, tB, IW, tC, IX int32
	var IY, IZ, I0, bS, tD, tE, bT, tF, tG, I1, I2, c9, tH, tI, tJ, tK int32
	var I3, tL, ir, I4, tM, I5, I6, O, tN, I7, I8, I9, Ja, tO, tP, Jb int32
	var tQ, is, Jc, tR, Jd, Je, bU, it, eG, Jf, Jg, Jh, bV, tS, tT, iu int32
	var Ji, tU, tV, tW, tX, tY, tZ, t0, Jj, iv, Jk, da, t1, t2, Jl, Jm int32
	var Jn, t3, iw, eH, Jo, t4, Jp, t5, Jq, Jr, aw, t6, ix, t7, t8, t9 int32
	var Js, Jt, db, dc, ua, ub, iy, iz, uc, ud, bp, aR, eI, eJ, Ju, ue int32
	var Jv, uf, ug, uh, ui, eK, uj, uk, J, K, G, H, T, bW, eL, ul int32
	var um, un, uo, up, eM, uq, ur, eN, us, ax, Jw, ut, uu, iA, uv, dd int32
	var uw, iB, ux, de, df, uy, iC, uz, uA, uB, uC, eO, uD, uE, uF, uG int32
	var uH, uI, bX, eP, eQ, Jx, Jy, eR, uJ, uK, uL, uM, uN, uO, iD, Jz int32
	var dg, bY, bZ, uP, eS, JA, eT, eU, uQ, uR, uS, uT, iE, uU, uV, iF int32
	var uW, uX, iG, uY, uZ, iH, u0, u1, u2, eV, u3, u4, u5, u6, eW, JB int32
	var eX, eY, u7, u8, u9, va, vb, vc, ay, az, iI, dh, di, dj, vd, ve int32
	var JC, vf, JD, vg, JE, JF, JG, vh, JH, JI, d, e, f, vi, vj, vk int32
	var JJ, dk, bq, JK, br, b0, vl, JL, JM, vm, vn, eZ, JN, JO, JP, vo int32
	var dl, vp, JQ, e0, JR, vq, iJ, vr, vs, JS, iK, vt, iL, vu, vv, b1 int32
	var vw, JT, JU, JV, dm, vx, vy, vz, vA, vB, iM, JW, e1, vC, vD, iN int32
	var vE, vF, JX, aS, JY, JZ, iO, iP, vG, vH, vI, vJ, vK, dn, iQ, vL int32
	var J0, J1, J2, J3, J4, vM, J5, vN, vO, J6, vP, do, J7, J8, J9, Ka int32
	var Kb, vQ, vR, Kc, vS, vT, e2, vU, iR, vV, Kd, Ke, e3, vW, vX, iS int32
	var vY, Kf, aT, e4, Kg, vZ, Kh, v0, Ki, Kj, ab, Kk, v1, v2, Kl, Km int32
	var e5, iT, v3, v4, v5, v6, v7, dp, iU, v8, Kn, Ko, Kp, v9, wa, wb int32
	var Kq, wc, wd, iV, we, wf, wg, Kr, iW, wh, wi, Ks, wj, iX, Kt, wk int32
	var Ku, Kv, aA, Kw, wl, Kx, Ky, Kz, KA, KB, wm, wn, KC, e6, wo, wp int32
	var wq, wr, ws, KD, iY, KE, dq, wt, wu, KF, KG, KH, KI, KJ, wv, aB int32
	var KK, ww, KL, wx, KM, KN, ac, KO, wy, wz, wA, KP, KQ, e7, e8, wB int32
	var wC, wD, wE, wF, b2, wG, wH, KR, KS, KT, wI, KU, wJ, wK, wL, iZ int32
	var wM, wN, KV, e9, wO, wP, fa, i0, wQ, KW, wR, wS, wT, i1, ad, wU int32
	var KX, bs, wV, KY, KZ, K0, K1, i2, wW, K2, i3, wX, i4, wY, i5, i6 int32
	var wZ, K3, K4, K5, K6, w0, w1, K7, dr, w2, K8, K9, La, Lb, i7, Lc int32
	var ds, w3, w4, w5, Ld, b3, dt, w6, w7, fb, Le, Lf, Lg, du, Lh, w8 int32
	var w9, Li, b4, Lj, xa, xb, Lk, Ll, xc, xd, Lm, Ln, xe, i8, xf, Lo int32
	var Lp, fc, fd, ae, af, ag, xg, P, aC, aD, Q, R, aU, fe, ff, xh int32
	var xi, xj, xk, xl, fg, xm, xn, xo, xp, xq, fh, xr, xs, xt, fi, xu int32
	var xv, xw, fj, xx, xy, xz, xA, xB, xC, aE, xD, Lq, xE, xF, xG, i9 int32
	var xH, dv, xI, ja, xJ, aF, aG, jb, Lr, aH, jc, xK, xL, Ls, Lt, xM int32
	var jd, xN, Lu, je, xO, jf, xP, xQ, fk, xR, Lv, xS, jg, Lw, Lx, fl int32
	var fm, xT, xU, xV, xW, xX, xY, Ly, Lz, xZ, jh, x0, x1, fn, x2, x3 int32
	var x4, x5, x6, x7, b5, fo, fp, LA, LB, fq, x8, x9, ya, yb, yc, yd int32
	var dw, ye, fr, yf, yg, yh, yi, yj, yk, yl, fs, ym, yn, yo, ft, yp int32
	var yq, yr, fu, ys, yt, yu, LC, dx, dy, yv, o, p, q, r, s, yw int32
	var h, i, g, j, k, l, n, fv, yx, yy, w, x, t, y, z, A int32
	var B, fw, yz, yA, yB, yC, aV, bt, U, ah, bu, bv, fx, yD, yE, yF int32
	var yG, fy, yH, yI, fz, yJ, yK, LD, LE, bw, b6, fA, LF, yL, yM int32
	var LG, LH int64
	_, _, _, _, _, _, _ = Dz, DD, Ez, IE, Jy, JG, LB
	I = 0
	yN = m.G0
	b = yN - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch yO {
	case 0:
		goto eA
	case 1:
		goto eB
	case 2:
		goto eC
	default:
		yL = b
		yM = I
	}
eD:
	m.G0 = yL + 176
	return yM
E:
	LF = *(*int32)(unsafe.Add(a, uint32(fA)+172))
	yL = fA
	yM = LF
	goto eD
k:
	*(*int32)(unsafe.Add(a, uint32(bw)+56)) = -1
	Fn9221(m, bw)
	a = m.M
	fA = b6
	goto E
j:
	fx = *(*int32)(unsafe.Add(a, uint32(U)+160))
	if fx == 0 {
		goto F
	}
	yD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < yD {
		goto F
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = yE
	if yE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
F:
	if ah == 0 {
		goto G
	}
	yF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yF {
		goto G
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yG
	if yG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	fy = *(*int32)(unsafe.Add(a, uint32(U)+156))
	if fy == 0 {
		goto H
	}
	yH = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < yH {
		goto H
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = yI
	if yI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
H:
	fz = *(*int32)(unsafe.Add(a, uint32(U)+140))
	if fz == 0 {
		goto I
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < yJ {
		goto I
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = yK
	if yK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
I:
	LD = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	if LD == 0 {
		bw = aV
		b6 = U
		goto k
	}
	LE = m.G1
	Fn9526(m)
	a = m.M
	Fn9193(m, LE+36430, bu, bv)
	a = m.M
	bw = aV
	b6 = U
	goto k
d:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if fw == 0 {
		goto J
	}
	yz = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < yz {
		goto J
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = yA
	if yA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
J:
	if A == 0 {
		aV = w
		bt = x
		U = t
		ah = y
		bu = z
		bv = B
		goto j
	}
	yB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < yB {
		aV = w
		bt = x
		U = t
		ah = y
		bu = z
		bv = B
		goto j
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = yC
	if yC != 0 {
		aV = w
		bt = x
		U = t
		ah = y
		bu = z
		bv = B
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aV = w
	bt = x
	U = t
	ah = y
	bu = z
	bv = B
	goto j
b:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if fv == 0 {
		w = h
		x = i
		t = g
		y = j
		z = k
		A = l
		B = n
		goto d
	}
	yx = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < yx {
		w = h
		x = i
		t = g
		y = j
		z = k
		A = l
		B = n
		goto d
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = yy
	if yy != 0 {
		w = h
		x = i
		t = g
		y = j
		z = k
		A = l
		B = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	w = h
	x = i
	t = g
	y = j
	z = k
	A = l
	B = n
	goto d
c:
	yw = 0
	h = o
	i = p
	g = q
	j = yw
	k = r
	l = yw
	n = s
	goto b
m:
	yv = 0
	w = l0
	x = l1
	t = b
	y = yv
	z = dx
	A = yv
	B = dy
	goto d
h:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ff == fe {
		goto K
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < xh {
		goto K
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = xi
	if xi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
K:
	xj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xj
	if R == xj {
		goto L
	}
	xk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < xk {
		goto L
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = xl
	if xl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fg == 0 {
		goto M
	}
	xm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < xm {
		goto M
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = xn
	if xn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
M:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xo
	if Q == xo {
		goto N
	}
	xp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < xp {
		goto N
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = xq
	if xq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fh == 0 {
		goto O
	}
	xr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < xr {
		goto O
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = xs
	if xs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
O:
	xt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xt
	fi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fi == xt {
		goto P
	}
	xu = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < xu {
		goto P
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = xv
	if xv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
P:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xw
	fj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fj == xw {
		goto Q
	}
	xx = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < xx {
		goto Q
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = xy
	if xy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
Q:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xz
	if P == xz {
		goto R
	}
	xA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < xA {
		goto R
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = xB
	if xB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	xC = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(xC)))
	xD = 0
	*(*int32)(unsafe.Add(a, uint32(xC))) = xD
	if aE == xD {
		goto eE
	}
	Lq = m.G5
	if aE != Lq {
		goto eF
	}
eE:
	xE = 0
	if aE == xE {
		goto S
	}
	xF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < xF {
		goto S
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = xG
	if xG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
S:
	xJ = 0
	aF = xJ
	aG = xJ
	jb = xE
eG:
	Fn9194(m, aU, b+152, b+148, b+144)
	a = m.M
	Lr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Lr != 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jc {
		xL = jc
		goto eH
	}
	xK = jc + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = xK
	xL = xK
eH:
	Ls = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 1 <= Ls {
		goto eI
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	xZ = Lt
	jh = xL
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = xZ
	if 1073741823 < jh {
		goto T
	}
	x0 = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = x0
	if x0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	x1 = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	fn = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = jb
	if fn == 0 {
		goto U
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < x2 {
		goto U
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = x3
	if x3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
U:
	if aG == 0 {
		goto V
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x4 {
		goto V
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = x5
	if x5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	if aF == 0 {
		goto W
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < x6 {
		goto W
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = x7
	if x7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fp == 0 {
		goto bp
	}
	LA = *(*int32)(unsafe.Add(a, uint32(fp)+20))
	if LA == b5 {
		goto bp
	}
	LB = m.Env.PyException_SetTraceback(m, fp, b5)
	a = m.M
bp:
	fq = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	*(*int32)(unsafe.Add(a, uint32(aU)+88)) = fp
	if fq == 0 {
		goto X
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < x8 {
		goto X
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = x9
	if x9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
X:
	if fo == 0 {
		goto Y
	}
	ya = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ya {
		goto Y
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = yb
	if yb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
Y:
	if b5 == 0 {
		goto Z
	}
	yc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yc {
		goto Z
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yd
	if yd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
Z:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	h = l0
	i = aU
	g = b
	j = dw
	k = aC
	l = dw
	n = aD
	goto b
f:
	xg = 0
	P = ae
	aC = af
	aD = ag
	Q = xg
	R = xg
	goto h
bq:
	KX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bs = wU
	wV = KX
eK:
	if i1 != 0 {
		goto eL
	}
	KY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	KZ = m.G20
	if KY != KZ {
		goto eM
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if K0 <= bs {
		goto br
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(K1+bs<<2)))
	wW = *(*int32)(unsafe.Add(a, uint32(i2)))
	if wW < 1073741824 {
		i4 = i2
		wY = wW
		goto bs
	}
	i5 = i2
bt:
	xc = i5
	xd = bs + 1
eN:
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = xc
	Fn9145(m, Lm)
	a = m.M
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+52))
	xe = 0
	i8 = Fn9519(m, Ln, 4, xe)
	a = m.M
	if i8 == xe {
		goto eO
	}
	xf = 0
	Lo = Fn9597(m, bq, i8)
	a = m.M
	if Lo == xf {
		bs = xd
		wV = xf
		goto eK
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i8
	Lp = m.G1
	fc = br
	fd = Lp + 967
aa:
	ae = 0
	af = fc
	ag = fd
	goto f
ab:
	Ks = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[3])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Kt = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	wk = *(*int32)(unsafe.Add(a, uint32(Kt)+72))
	if wk == 0 {
		goto eP
	}
	Ku = m.T0[wk].(func(*base.Module, int32, int32) int32)(m, iX, wj)
	a = m.M
	aA = Ku
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	Kw = m.G1
	wl = 1681
	if aA != 0 {
		goto eR
	}
	o = l0
	p = l1
	q = b
	r = wl
	s = Kw + 967
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	vp = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < vp {
		e0 = dl
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = vp + 1
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e0 = JQ
eS:
	JR = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	if JR < 1 {
		e1 = e0
		goto eT
	}
	vq = 0
	iJ = vq
	vr = e0
	vs = vq
eU:
	JS = *(*int32)(unsafe.Add(a, uint32(vr)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(JS+iJ)))
	vt = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < vt {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = vt + 1
eV:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iK
	vu = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < vu {
		goto bv
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = vv
	if vv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
bv:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	vw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vw {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = vw + 1
eW:
	JT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JT
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	dm = m.Env.PyObject_VectorcallMethod(m, JV, b+64, int32(-2147483646), int32(0))
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vx {
		goto bw
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vy
	if vy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bw:
	if dm == 0 {
		goto eX
	}
	vz = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vz {
		goto bx
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vA
	if vA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bx:
	vB = vs + 1
	iM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	JW = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	if vB < JW {
		iJ = iJ + 4
		vr = iM
		vs = vB
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	e1 = iM
eT:
	vC = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < vC {
		goto by
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = vD
	if vD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
by:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iN
	vE = 1672
	vF = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[5])))
	aS = Fn9197(m, JX)
	a = m.M
	if aS != 0 {
		goto eY
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = vE
	l = iN
	n = vF + 967
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gu
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = my
	mz = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[6])))
	gv = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[7])))
	C7 = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, C6, gv, C7)
	a = m.M
	if cs == my {
		goto eZ
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mA {
		an = cs
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = mA + 1
	an = cs
bz:
	Dd = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[8])))
	De = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(De)+72))
	if mE == 0 {
		goto e0
	}
	Df = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, an, mD)
	a = m.M
	ao = Df
e1:
	Dh = m.G1
	gw = 1603
	if ao != 0 {
		goto e2
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = gw
	l = an
	n = Dh + 967
	goto b
bA:
	zA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	zB = m.G5
	if zA == zB {
		goto e3
	}
	zC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jU = zC
e4:
	zF = m.G5
	if jU == zF {
		goto e5
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	jV = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zG
	zH = m.G25
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = Fn9203(m, zI, b+68, -2147483647, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zJ
	Fn9145(m, dE)
	a = m.M
	jW = 1585
	jX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jX != 0 {
		goto e6
	}
	w = l0
	x = l1
	t = b
	y = 0
	z = jW
	A = dE
	B = jV + 967
	goto d
ad:
	zu = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	zv = m.G43
	if zu == zv {
		goto e7
	}
	jL = -2147483647
	cb = ai
	jM = b + 68
e8:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zx
	jN = 0
	zy = Fn9203(m, cb, jM, jL, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zy
	dC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dC == jN {
		goto ae
	}
	jO = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jO {
		goto ae
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jP
	if jP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jQ {
		goto bB
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jR
	if jR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bB:
	zz = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dD != 0 {
		goto e9
	}
	dx = 1581
	dy = zz + 967
	goto m
bC:
	o = l0
	p = l1
	q = b
	r = 1581
	s = jG
	goto c
eC:
	zt = m.G1
	if l2 != 0 {
		goto ab
	}
	o = l0
	p = l1
	q = b
	r = 1679
	s = zt + 967
	goto c
eB:
	zs = m.G1
	if l2 != 0 {
		goto fa
	}
	o = l0
	p = l1
	q = b
	r = 1602
	s = zs + 967
	goto c
eA:
	yP = m.G5
	if l2 == yP {
		goto fb
	}
	yQ = m.G1
	ji = 1540
	jj = 0
	if l2 != 0 {
		goto fc
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = ji
	l = jj
	n = yQ + 967
	goto b
fb:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	yT = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	yU = m.G59
	if yT != yU {
		goto fd
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	jl = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yV
	yW = m.G10
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = Fn9203(m, yX, b+68, -2147483647, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yY
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9145(m, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	jm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jm != 0 {
		goto fe
	}
	aV = l0
	bt = l1
	U = b
	ah = b7
	bu = 1570
	bv = jl + 967
	goto j
fc:
	jk = m.G1
	yR = m.G10
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	m.Env.PyErr_SetString(m, yS, jk+79133)
	a = m.M
	h = l0
	i = l1
	g = b
	j = 0
	k = ji
	l = jj
	n = jk + 967
	goto b
fd:
	y1 = m.G5
	if fB != y1 {
		goto bD
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	y3 = m.G5
	if y2 == y3 {
		goto bD
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	jq = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y4
	y5 = m.G25
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = Fn9203(m, y6, b+68, -2147483647, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y7
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9145(m, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	jr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jr != 0 {
		goto ff
	}
	aV = l0
	bt = l1
	U = b
	ah = b8
	bu = 1573
	bv = jq + 967
	goto j
fe:
	dz = 0
	Fn9242(m, jm, dz, dz, dz)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < jn {
		goto bE
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = jo
	if jo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bE:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jp
	y0 = m.G1
	w = l0
	x = l1
	t = b
	y = jp
	z = 1570
	A = dz
	B = y0 + 967
	goto d
bD:
	za = m.G5
	if fB != za {
		goto bF
	}
	zb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zc = m.G5
	if zb == zc {
		goto bF
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	jv = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zd
	ze = m.G25
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = Fn9203(m, zf, b+68, -2147483647, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9145(m, zh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	jw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jw != 0 {
		goto fg
	}
	aV = l0
	bt = l1
	U = b
	ah = b9
	bu = 1577
	bv = jv + 967
	goto j
ff:
	dA = 0
	Fn9242(m, jr, dA, dA, dA)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	js = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < js {
		goto bG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = jt
	if jt != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bG:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ju
	y9 = m.G1
	w = l0
	x = l1
	t = b
	y = ju
	z = 1573
	A = dA
	B = y9 + 967
	goto d
bF:
	zj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	zk = m.G5
	if zj == zk {
		goto bA
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jA
	jB = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[6])))
	fF = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[13])))
	zm = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, zl, fF, zm)
	a = m.M
	if ca == jA {
		goto fh
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jC {
		ai = ca
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = jC + 1
	ai = ca
	goto ad
fg:
	dB = 0
	Fn9242(m, jw, dB, dB, dB)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jx = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < jx {
		goto bH
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = jy
	if jy != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bH:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jz
	zi = m.G1
	w = l0
	x = l1
	t = b
	y = jz
	z = 1577
	A = dB
	B = zi + 967
	goto d
fh:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto bI
	}
	zn = m.G1
	zo = m.G11
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, jD, zp)
	a = m.M
	if zq != 0 {
		goto fi
	}
	jG = zn + 967
	goto bC
bI:
	zr = m.G1
	jE = Fn9213(m, fF)
	a = m.M
	if jE != 0 {
		ai = jE
		goto ad
	}
	jG = zr + 967
	goto bC
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bI
fa:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jF {
		gu = l2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jF + 1
	gu = l2
	goto ac
e7:
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jH {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = jH + 1
fj:
	jI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jI {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = jI + 1
fk:
	jJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jJ {
		goto bJ
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jK
	if jK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bJ:
	jL = 2
	cb = fH
	jM = b + 64
	goto e8
e9:
	jS = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < jS {
		goto bK
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = jT
	if jT != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto bA
bL:
	k6 = 0
	f4 = m.Env.PyList_New(m, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f4
	Bq = m.G1
	if f4 != 0 {
		goto fl
	}
	w = l0
	x = l1
	t = b
	y = 0
	z = 1590
	A = k6
	B = Bq + 967
	goto d
af:
	AB = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[14])))
	AC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if kB == 0 {
		goto fm
	}
	AD = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, aj, kA)
	a = m.M
	dJ = AD
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dJ
	AF = m.G1
	aX = 1589
	if dJ != 0 {
		goto fo
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = aX
	l = aj
	n = AF + 967
	goto b
fp:
	zU = m.G5
	if cc != zU {
		goto fq
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	j5 = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zV
	zW = m.G25
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	cf = Fn9203(m, zX, b+68, -2147483647, ce)
	a = m.M
	Fn9145(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	dG = 1664
	if cf != 0 {
		goto fr
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = dG
	l = ce
	n = j5 + 967
	goto b
e3:
	zD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	zE = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if zD == zE {
		goto fp
	}
	jU = cc
	goto e4
e5:
	zL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	zM = m.G5
	if zL != zM {
		goto bL
	}
	j1 = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[6])))
	fJ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[16])))
	zO = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, zN, fJ, zO)
	a = m.M
	if cd == 0 {
		goto fs
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j2 {
		aj = cd
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = j2 + 1
	aj = cd
	goto af
e6:
	dF = 0
	Fn9242(m, jX, dF, dF, dF)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jY = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < jY {
		goto bM
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = jZ
	if jZ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bM:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	zK = m.G1
	w = l0
	x = l1
	t = b
	y = j0
	z = jW
	A = dF
	B = zK + 967
	goto d
fs:
	j3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j3 == 0 {
		goto bN
	}
	zP = m.G1
	zQ = m.G11
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	zS = m.Env.PyErr_GivenExceptionMatches(m, j3, zR)
	a = m.M
	if zS != 0 {
		goto ft
	}
	o = l0
	p = l1
	q = b
	r = 1589
	s = zP + 967
	goto c
bN:
	zT = m.G1
	j4 = Fn9213(m, fJ)
	a = m.M
	if j4 != 0 {
		aj = j4
		goto af
	}
	o = l0
	p = l1
	q = b
	r = 1589
	s = zT + 967
	goto c
ft:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
fq:
	z1 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[17])))
	z2 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if j9 == 0 {
		goto fu
	}
	z3 = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, cc, j8)
	a = m.M
	V = z3
fv:
	z5 = m.G1
	cg = 1665
	fK = 0
	if V != 0 {
		goto fw
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = cg
	l = fK
	n = z5 + 967
	goto b
fr:
	bx = 0
	Fn9242(m, cf, bx, bx, bx)
	a = m.M
	zY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if !(j6 <= 1073741823) {
		h = l0
		i = l1
		g = b
		j = 0
		k = dG
		l = bx
		n = zY + 967
		goto b
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j7
	zZ = m.G1
	if j7 != 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = dG
		l = bx
		n = zZ + 967
		goto b
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	z0 = m.G1
	h = l0
	i = l1
	g = b
	j = 0
	k = dG
	l = bx
	n = z0 + 967
	goto b
fu:
	z4 = m.Env.PyObject_GetAttr(m, cc, j8)
	a = m.M
	V = z4
	goto fv
fw:
	ka = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[6])))
	fL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[18])))
	z7 = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, z6, fL, z7)
	a = m.M
	if ch == 0 {
		goto fx
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kb {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = kb + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	aW = ch
fz:
	Ad = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[19])))
	Ae = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(Ae)+72))
	if kf == 0 {
		goto fA
	}
	Af = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, aW, ke)
	a = m.M
	fN = Af
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fN
	Ah = m.G1
	if fN != 0 {
		goto fC
	}
	h = l0
	i = l1
	g = b
	j = V
	k = cg
	l = fK
	n = Ah + 967
	goto b
fx:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto bO
	}
	z8 = m.G11
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = m.Env.PyErr_GivenExceptionMatches(m, kc, z9)
	a = m.M
	if Aa != 0 {
		goto fD
	}
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kd
	Ab = m.G1
	h = l0
	i = l1
	g = b
	j = V
	k = cg
	l = kd
	n = Ab + 967
	goto b
bO:
	fM = Fn9213(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fM
	Ac = m.G1
	if fM != 0 {
		aW = fM
		goto fz
	}
	h = l0
	i = l1
	g = b
	j = V
	k = cg
	l = fK
	n = Ac + 967
	goto b
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
fA:
	Ag = m.Env.PyObject_GetAttr(m, aW, ke)
	a = m.M
	fN = Ag
	goto fB
fC:
	kg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kg {
		goto bP
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kh
	if kh != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bP:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fO
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ki = Fn9508(m, V, Aj)
	a = m.M
	if !(fO <= ki) {
		h = l0
		i = l1
		g = b
		j = V
		k = cg
		l = fO
		n = Ai + 967
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kj {
		goto bQ
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kk
	if kk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < kl {
		goto bR
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = km
	if km != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bR:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	if ki == fQ {
		goto fE
	}
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ci = m.Env.PyObject_Repr(m, Al)
	a = m.M
	if ci != 0 {
		goto fF
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fR
	Am = m.G1
	h = l0
	i = l1
	g = b
	j = fR
	k = 1666
	l = fR
	n = Am + 967
	goto b
bS:
	kr = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[20])))
	by = m.Env.PyUnicode_Concat(m, Av, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	fV = 1666
	if by != 0 {
		goto fG
	}
	o = l0
	p = l1
	q = b
	r = fV
	s = kr + 967
	goto c
fE:
	fT = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fT
	Ar = m.G1
	if fT != 0 {
		goto fH
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = 1667
	l = fQ
	n = Ar + 967
	goto b
fF:
	An = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[21])))
	Ao = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	Ap = m.G17
	if Ao == Ap {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
		cj = ci
		goto bS
	}
	fS = Fn9546(m, ci, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fS
	Aq = m.G1
	if fS != 0 {
		cj = fS
		goto bS
	}
	o = l0
	p = l1
	q = b
	r = 1666
	s = Aq + 967
	goto c
fH:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kn = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kn {
		ko = fT
		kp = fU
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = kn + 1
	As = *(*int32)(unsafe.Add(a, uint32(c)+104))
	At = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ko = At
	kp = As
fI:
	Au = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	*(*int32)(unsafe.Add(a, uint32(Au))) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kq
	dl = kq
	goto bu
fG:
	ks = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ks {
		goto bT
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kt
	if kt != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bT:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	Aw = m.G25
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	ku = Fn9203(m, Ax, b+68, -2147483647, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kv {
		fW = ku
		goto fJ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kw
	if kw != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fK:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fW = Ay
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Az = m.G1
	if fW == 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = fV
		l = dH
		n = Az + 967
		goto b
	}
	dI = 0
	Fn9242(m, fW, dI, dI, dI)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kx {
		goto bU
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ky
	if ky != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bU:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kz
	AA = m.G1
	h = l0
	i = l1
	g = b
	j = kz
	k = fV
	l = dI
	n = AA + 967
	goto b
fm:
	AE = m.Env.PyObject_GetAttr(m, aj, kA)
	a = m.M
	dJ = AE
	goto fn
fo:
	kC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kC {
		aY = dJ
		goto fL
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kD
	if kD != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
fM:
	AG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aY = AG
fL:
	AH = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[22])))
	AI = m.G5
	if ck != AI {
		goto fN
	}
	AJ = m.G5
	AK = m.G31
	if aY != AJ {
		goto u
	}
	u = AK
v:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kG = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kG {
		goto bV
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kH
	if kH != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	AU = m.G31
	if u == AU {
		goto bW
	}
	AV = m.G30
	if u == AV {
		goto bW
	}
	AW = m.G5
	if u != AW {
		goto fO
	}
bW:
	AX = m.G31
	kK = base.B2i32(u == AX)
fP:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if kK == 0 {
		goto fQ
	}
	if 1073741823 < dK {
		goto bX
	}
	kL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kL
	if kL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bX:
	kM = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[6])))
	f0 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[23])))
	A0 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, AZ, f0, A0)
	a = m.M
	if cl == 0 {
		goto fR
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kN {
		ak = cl
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kN + 1
	ak = cl
bY:
	A6 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[24])))
	A7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(A7)+72))
	if kT == 0 {
		goto fS
	}
	A8 = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, ak, kS)
	a = m.M
	dL = A8
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dL
	Ba = m.G1
	if dL != 0 {
		goto fU
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = aX
	l = ak
	n = Ba + 967
	goto b
u:
	AT = m.G1
	kF = m.Env.PyObject_RichCompare(m, aY, ck, int32(2))
	a = m.M
	if kF != 0 {
		u = kF
		goto v
	}
	o = l0
	p = l1
	q = b
	r = aX
	s = AT + 967
	goto c
fN:
	fY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	AL = m.G35
	if fY == AL {
		goto u
	}
	AM = m.G36
	if fY != AM {
		goto fV
	}
	AN = m.G31
	if aY == ck {
		u = AN
		goto v
	}
	goto u
fV:
	AO = m.G17
	if fY != AO {
		goto u
	}
	AP = m.G31
	if aY == ck {
		u = AP
		goto v
	}
	AQ = m.G30
	AR = m.G31
	AS = m.Env.PyUnicode_Equal(m, aY, ck)
	a = m.M
	if AS != 0 {
		goto fW
	}
	kE = AQ
fX:
	u = kE
	goto v
fW:
	kE = AR
	goto fX
fO:
	AY = m.G1
	kI = 0
	kJ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if kI <= kJ {
		kK = kJ
		goto fP
	}
	h = l0
	i = l1
	g = b
	j = kI
	k = aX
	l = u
	n = AY + 967
	goto b
n:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Bp
	k4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < k4 {
		goto bZ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = k5
	if k5 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto bL
b0:
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	goto n
fQ:
	if 1073741823 < dK {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dK + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	kQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kQ {
		goto n
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kR
	if kR == 0 {
		k3 = u
		goto b0
	}
	goto n
fR:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto b1
	}
	A1 = m.G1
	A2 = m.G11
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_GivenExceptionMatches(m, kO, A3)
	a = m.M
	if A4 != 0 {
		goto fZ
	}
	o = l0
	p = l1
	q = b
	r = aX
	s = A1 + 967
	goto c
b1:
	A5 = m.G1
	kP = Fn9213(m, f0)
	a = m.M
	if kP != 0 {
		ak = kP
		goto bY
	}
	o = l0
	p = l1
	q = b
	r = aX
	s = A5 + 967
	goto c
fZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fS:
	A9 = m.Env.PyObject_GetAttr(m, ak, kS)
	a = m.M
	dL = A9
	goto fT
fU:
	kU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kU {
		aZ = dL
		goto f0
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kV
	if kV != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
f1:
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aZ = Bb
f0:
	Bc = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[25])))
	Bd = m.G5
	if cm != Bd {
		goto f2
	}
	Be = m.G5
	Bf = m.G30
	if aZ != Be {
		goto w
	}
	W = Bf
x:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kY = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < kY {
		goto b2
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kZ
	if kZ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = k0 + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	k1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k1 {
		goto n
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k2
	if k2 != 0 {
		goto n
	}
	k3 = W
	goto b0
w:
	Bo = m.G1
	kX = m.Env.PyObject_RichCompare(m, aZ, cm, int32(3))
	a = m.M
	if kX != 0 {
		W = kX
		goto x
	}
	o = l0
	p = l1
	q = b
	r = aX
	s = Bo + 967
	goto c
f2:
	f1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Bg = m.G35
	if f1 == Bg {
		goto w
	}
	Bh = m.G36
	if f1 != Bh {
		goto f4
	}
	Bi = m.G30
	if aZ == cm {
		W = Bi
		goto x
	}
	goto w
f4:
	Bj = m.G17
	if f1 != Bj {
		goto w
	}
	Bk = m.G30
	if aZ == cm {
		W = Bk
		goto x
	}
	Bl = m.G31
	Bm = m.G30
	Bn = m.Env.PyUnicode_Equal(m, aZ, cm)
	a = m.M
	if Bn != 0 {
		goto f5
	}
	kW = Bl
f6:
	W = kW
	goto x
f5:
	kW = Bm
	goto f6
fl:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Br = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[26])))
	Bs = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cn != Bs {
		goto f7
	}
	Bt = m.G5
	if bz != Bt {
		goto y
	}
ag:
	gf = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gf
	B8 = m.G1
	if gf != 0 {
		goto f8
	}
	dx = 1592
	dy = B8 + 967
	goto m
ah:
	lA = 0
	lB = m.Env.PyList_New(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lB
	Ce = m.G1
	if lB != 0 {
		goto f9
	}
	w = l0
	x = l1
	t = b
	y = 0
	z = 1599
	A = lA
	B = Ce + 967
	goto d
b3:
	if lb != 0 {
		goto ag
	}
	BF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+4))
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(BG)+87)))
	if BH&16 != 0 {
		goto b4
	}
	lc = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[6])))
	f7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[27])))
	BJ = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, BI, f7, BJ)
	a = m.M
	if co == 0 {
		goto ga
	}
	ld = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ld {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ld + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	dM = co
gc:
	BP = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[28])))
	BQ = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(BQ)+72))
	if lh == 0 {
		goto gd
	}
	BR = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, dM, lg)
	a = m.M
	am = BR
ge:
	BT = m.G1
	if am != 0 {
		goto gf
	}
	o = l0
	p = l1
	q = b
	r = 1594
	s = BT + 967
	goto c
y:
	By = m.G1
	k7 = 1591
	al = m.Env.PyObject_RichCompare(m, bz, cn, int32(2))
	a = m.M
	if al != 0 {
		goto gg
	}
	o = l0
	p = l1
	q = b
	r = k7
	s = By + 967
	goto c
f7:
	f5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Bu = m.G35
	if f5 == Bu {
		goto y
	}
	Bv = m.G36
	if f5 != Bv {
		goto gh
	}
	if bz == cn {
		goto ag
	}
	goto y
gh:
	Bw = m.G17
	if f5 != Bw {
		goto y
	}
	if bz == cn {
		goto ag
	}
	Bx = m.Env.PyUnicode_Equal(m, bz, cn)
	a = m.M
	lb = base.B2i32(Bx != 0)
	goto b3
gg:
	Bz = m.G31
	if al == Bz {
		goto b5
	}
	BA = m.G30
	if al == BA {
		goto b5
	}
	BB = m.G5
	if al != BB {
		goto gi
	}
b5:
	BC = m.G31
	f6 = base.B2i32(al == BC)
gj:
	k8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < k8 {
		goto b6
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = k9
	if k9 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	BE = m.G1
	la = 0
	if la <= f6 {
		lb = f6
		goto b3
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = k7
	l = la
	n = BE + 967
	goto b
gi:
	BD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	f6 = BD
	goto gj
gk:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lx = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lx {
		ly = ge
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = lx + 1
	B7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ly = B7
gl:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ly
	goto ah
b4:
	gc = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gc
	B2 = m.G1
	if gc != 0 {
		goto gm
	}
	dx = 1595
	dy = B2 + 967
	goto m
gn:
	lp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lp {
		goto b7
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lq
	if lq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b7:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lr = m.Env.PyObject_IsInstance(m, B0, B1)
	a = m.M
	if lr != -1 {
		goto gp
	}
	o = l0
	p = l1
	q = b
	r = 1594
	s = BZ + 967
	goto c
b8:
	w = l0
	x = l1
	t = b
	y = 0
	z = 1594
	A = ln
	B = lo
	goto d
ga:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto b9
	}
	BK = m.G11
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	BM = m.Env.PyErr_GivenExceptionMatches(m, le, BL)
	a = m.M
	if BM != 0 {
		goto gq
	}
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lf
	BN = m.G1
	ln = lf
	lo = BN + 967
	goto b8
b9:
	f8 = Fn9213(m, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f8
	BO = m.G1
	if f8 != 0 {
		dM = f8
		goto gc
	}
	dx = 1594
	dy = BO + 967
	goto m
gq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
gd:
	BS = m.Env.PyObject_GetAttr(m, dM, lg)
	a = m.M
	am = BS
	goto ge
gf:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	li = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < li {
		goto ca
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = lj
	if lj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ca:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lk
	BU = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[29])))
	BV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if lm == lk {
		goto gr
	}
	BW = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, am, ll)
	a = m.M
	ga = BW
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ga
	BY = m.G1
	if ga != 0 {
		goto gn
	}
	ln = am
	lo = BY + 967
	goto b8
gr:
	BX = m.Env.PyObject_GetAttr(m, am, ll)
	a = m.M
	ga = BX
	goto gs
gp:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ls = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ls {
		goto cb
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = lt
	if lt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if lr != 0 {
		goto gk
	}
	goto b4
gm:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lu = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lu {
		lv = gc
		lw = gd
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = lu + 1
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lv = B4
	lw = B3
gt:
	B5 = *(*int32)(unsafe.Add(a, uint32(lv)+12))
	*(*int32)(unsafe.Add(a, uint32(B5))) = lw
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto ah
f8:
	B9 = m.G5
	lz = *(*int32)(unsafe.Add(a, uint32(B9)))
	if 1073741823 < lz {
		goto gu
	}
	Ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ca))) = lz + 1
gu:
	Cb = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	Cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Cd
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto ah
f9:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lC = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Cf = m.G20
	if lC == Cf {
		goto gv
	}
	Cg = m.G21
	if lC != Cg {
		goto gw
	}
gv:
	lD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lD {
		lE = 0
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = lD + 1
	lE = 0
gx:
	L = cp
	lI = lE
	gg = 0
gy:
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gh = Ck
	a0 = lI
gz:
	if gg != 0 {
		goto gA
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Cm = m.G20
	if Cl != Cm {
		goto gB
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if Cn <= a0 {
		goto cc
	}
	Co = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(Co+a0<<2)))
	lJ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if lJ < 1073741824 {
		lL = lJ
		gk = gi
		goto cd
	}
	dO = gi
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dO
	mh = dO
	mi = a0 + 1
gC:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mh
	if dS == 0 {
		goto ai
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mj {
		goto ai
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mk
	if mk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ml = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ml {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ml + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	CV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CV
	CW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CW
	LG = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = LG
	CX = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[30])))
	if a2 == 0 {
		mr = a1
		goto gE
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mm {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = mm + 1
gF:
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[31])))
	C0 = m.Env.PyObject_VectorcallMethod(m, CZ, b+64, int32(-2147483645), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C0
	mn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mn {
		goto cf
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mo
	if mo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cf:
	mp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mp {
		goto cg
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mq
	if mq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cg:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bA != 0 {
		goto gG
	}
	mr = 0
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mr
	C1 = m.G1
	mw = 0
	mx = C1 + 967
gH:
	h = l0
	i = l1
	g = b
	j = mw
	k = 1599
	l = L
	n = mx
	goto b
gw:
	Ch = m.G1
	lF = 1601
	lG = 0
	dN = m.Env.PyObject_GetIter(m, cp)
	a = m.M
	if dN == 0 {
		h = l0
		i = l1
		g = b
		j = lG
		k = lF
		l = 0
		n = Ch + 967
		goto b
	}
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(Cj)+112))
	if lH != 0 {
		L = dN
		lI = -1
		gg = lH
		goto gy
	}
	h = l0
	i = l1
	g = b
	j = lG
	k = lF
	l = dN
	n = Ci + 967
	goto b
gI:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mv
	C5 = m.G1
	mw = mv
	mx = C5 + 967
	goto gH
aj:
	lN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lN {
		goto ch
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lO
	if lO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ch:
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Cu
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lP
	lQ = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[6])))
	gm = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[32])))
	Cw = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, Cv, gm, Cw)
	a = m.M
	if cq == lP {
		goto gJ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lR {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = lR + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cq
	dP = cq
gL:
	CC = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[33])))
	CD = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(CD)+72))
	if lU == 0 {
		goto gM
	}
	CE = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, dP, lT)
	a = m.M
	S = CE
gN:
	CG = m.G1
	if S != 0 {
		goto gO
	}
	o = l0
	p = l1
	q = b
	r = 1602
	s = CG + 967
	goto c
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gh
	goto aj
gA:
	gl = m.T0[gg].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	if gl != 0 {
		mh = gl
		mi = a0
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gh
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM == 0 {
		goto aj
	}
	Cq = m.G1
	Cr = m.G22
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)))
	Ct = Fn9243(m, lM, Cs)
	a = m.M
	if Ct != 0 {
		goto gP
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = 1601
	l = L
	n = Cq + 967
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(gk))) = lL + 1
	dO = gk
	goto ce
gB:
	Cp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if Cp <= a0 {
		goto cc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L+16+a0<<2)))
	lK = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lK {
		dO = gj
		goto ce
	}
	lL = lK
	gk = gj
	goto cd
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
gJ:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto ci
	}
	Cx = m.G11
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	Cz = m.Env.PyErr_GivenExceptionMatches(m, lS, Cy)
	a = m.M
	if Cz != 0 {
		goto gQ
	}
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gn
	CA = m.G1
	w = l0
	x = l1
	t = b
	y = gn
	z = 1602
	A = gn
	B = CA + 967
	goto d
ci:
	gp = Fn9213(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gp
	CB = m.G1
	if gp != 0 {
		dP = gp
		goto gL
	}
	dx = 1602
	dy = CB + 967
	goto m
gQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ci
gM:
	CF = m.Env.PyObject_GetAttr(m, dP, lT)
	a = m.M
	S = CF
	goto gN
gO:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lV = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < lV {
		goto cj
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = lW
	if lW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cj:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lX
	CH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dQ = m.Env.PySequence_Tuple(m, CH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	CI = m.G1
	if dQ == 0 {
		w = l0
		x = l1
		t = b
		y = lX
		z = 1602
		A = S
		B = CI + 967
		goto d
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(CJ)+64))
	if lY == 0 {
		goto gR
	}
	CK = m.G1
	CL = m.Env.Py_EnterRecursiveCall(m, CK+19531)
	a = m.M
	if CL != 0 {
		goto ak
	}
	lZ = 0
	l3 = m.T0[lY].(func(*base.Module, int32, int32, int32) int32)(m, S, dQ, lZ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if l3 == lZ {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l3
gT:
	l7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < l7 {
		goto ck
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = l8
	if l8 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ck:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l9 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < l9 {
		goto cl
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = ma
	if ma != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cl:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mb
	CS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mc = Fn9534(m, l0, CS, b+172)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	md = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < md {
		goto cm
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = me
	if me != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	CT = m.G1
	if mc == 1 {
		goto gU
	}
	if mc == 0 {
		goto gV
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = 1602
	l = mb
	n = CT + 967
	goto b
gR:
	l5 = 0
	l6 = m.Env.PyObject_Call(m, S, dQ, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l6
	CR = m.G1
	if l6 != 0 {
		goto gT
	}
	h = l0
	i = l1
	g = b
	j = l5
	k = 1602
	l = S
	n = CR + 967
	goto b
ak:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l4
	CQ = m.G1
	h = l0
	i = l1
	g = b
	j = l4
	k = 1602
	l = S
	n = CQ + 967
	goto b
gS:
	CM = m.Env.PyErr_Occurred(m)
	a = m.M
	if CM != 0 {
		goto ak
	}
	CN = m.G1
	CO = m.G12
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	m.Env.PyErr_SetString(m, CP, CN+56327)
	a = m.M
	goto ak
gV:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gu = CU
	goto ac
gU:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dR == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mf {
		goto al
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mg
	if mg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	fA = b
	goto E
gG:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	C2 = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if C2 <= gt {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = gt + 1
	C3 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(C3+gt<<2))) = bA
gX:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mu
	gh = mu
	a0 = mi
	goto gz
gW:
	C4 = m.Env.PyList_Append(m, cr, bA)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ms {
		goto cn
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mt
	if mt != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cn:
	if C4 != 0 {
		goto gI
	}
	goto gX
eZ:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto co
	}
	C8 = m.G1
	C9 = m.G11
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	Db = m.Env.PyErr_GivenExceptionMatches(m, mB, Da)
	a = m.M
	if Db != 0 {
		goto gY
	}
	o = l0
	p = l1
	q = b
	r = 1603
	s = C8 + 967
	goto c
co:
	Dc = m.G1
	mC = Fn9213(m, gv)
	a = m.M
	if mC != 0 {
		an = mC
		goto bz
	}
	o = l0
	p = l1
	q = b
	r = 1603
	s = Dc + 967
	goto c
gY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto co
e0:
	Dg = m.Env.PyObject_GetAttr(m, an, mD)
	a = m.M
	ao = Dg
	goto e1
e2:
	mF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mF {
		goto cp
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mG
	if mG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	mH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mH {
		mI = ao
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = mH + 1
	Di = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mI = Di
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mI
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dj
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[34])))
	mJ = 0
	Dm = m.Env.PyObject_VectorcallMethod(m, Dl, b+64, int32(-2147483646), mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Dm
	dT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dT == mJ {
		goto am
	}
	mK = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mK {
		goto am
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mL
	if mL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mM {
		goto cq
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mN
	if mN != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cq:
	Dn = m.G1
	mO = 0
	mP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if mP == 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = gw
		l = mO
		n = Dn + 967
		goto b
	}
	Do = m.G1
	mQ = m.Env.PySet_New(m, mP)
	a = m.M
	if mQ == 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = gw
		l = mO
		n = Do + 967
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mR = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mR {
		goto cr
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mS
	if mS != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cr:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mQ
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = m.Env.PyObject_GetIter(m, Dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	Dq = m.G1
	mW = 1607
	if C == 0 {
		ae = mT
		af = mW
		ag = Dq + 967
		goto f
	}
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mX
	gz = m.Env.PyIter_Next(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gz
	if gz == mX {
		goto ct
	}
	gA = b + 64 | 4
	mY = b + 68
	mZ = 0
	m0 = gz
	gB = mZ
	gC = mZ
g0:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = m0
	if dU == 0 {
		goto an
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < m1 {
		goto an
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = m2
	if m2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Dr = m.G21
	if m3 == Dr {
		goto g1
	}
	Ds = m.G20
	if m3 != Ds {
		goto g2
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if m4 != 5 {
		ct = m4
		goto cu
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < m6 {
		gE = m5
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = m6 + 1
	Dt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gE = Dt
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gD
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < m7 {
		gG = gE
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = m7 + 1
	Du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gG = Du
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < m8 {
		gI = gG
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = m8 + 1
	Dv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gI = Dv
g5:
	dV = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < m9 {
		na = gI
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = m9 + 1
	Dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	na = Dw
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(na)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < nb {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = nb + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dW
	bC = dV
	bD = gH
	bE = dW
o:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	DO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = DO
	if dY == 0 {
		goto ao
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nr {
		goto ao
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ns
	if ns != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	DP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = DP
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nt
	if dZ == nt {
		goto ap
	}
	nu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < nu {
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = nv
	if nv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
ap:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bD
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nw
	if d0 == nw {
		goto aq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nx {
		goto aq
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ny
	if ny != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	if d1 == 0 {
		goto ar
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nz {
		goto ar
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nA
	if nA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bE
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nB
	if d2 == nB {
		goto as
	}
	nC = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nC {
		goto as
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nD
	if nD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	DQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gN = DQ
g8:
	aI = *(*int32)(unsafe.Add(a, uint32(gN)))
	if aI == 0 {
		goto g9
	}
	DR = m.G5
	if aI != DR {
		goto ha
	}
g9:
	nE = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if nE != 0 {
		gN = nE
		goto g8
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	bF = cy
	cz = cy
	cA = cy
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bF
	nH = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[6])))
	gO = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[18])))
	DU = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, DT, gO, DU)
	a = m.M
	if cB == 0 {
		goto hc
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nI {
		ap = cB
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = nI + 1
	ap = cB
cv:
	DY = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[18])))
	DZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(DZ)+72))
	if nM == 0 {
		goto hd
	}
	D0 = m.T0[nM].(func(*base.Module, int32, int32) int32)(m, ap, nL)
	a = m.M
	gP = D0
he:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gP
	if gP == 0 {
		ob = ap
		goto cw
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nN {
		goto cx
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nO
	if nO != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cx:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	D2 = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	D3 = m.G43
	if D2 == D3 {
		goto hf
	}
	aJ = 0
	d4 = -2147483645
	d5 = gA
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	D4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D5
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D4
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nT = 0
	gV = Fn9203(m, D7, d5, d4, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gV
	if aJ == nT {
		goto au
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nU {
		goto au
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nV
	if nV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nW {
		goto cy
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = nX
	if nX != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cy:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gX
	if gV == gX {
		ob = gX
		goto cw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gV
	nY = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < nY {
		goto cz
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = nZ
	if nZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cz:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n0
	if cA == n0 {
		goto av
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < n1 {
		goto av
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = n2
	if n2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
av:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n3
	if cz == n3 {
		goto aw
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < n4 {
		goto aw
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = n5
	if n5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aw:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n6
	if bF == n6 {
		goto ax
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < n7 {
		goto ax
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = n8
	if n8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	n9 = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if n9 <= d7 {
		goto cA
	}
	if d7 <= n9>>1 {
		goto cA
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < oa {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = oa + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = d7 + 1
	D8 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(D8+d7<<2))) = d6
hh:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	E9 = m.G31
	if cI == E9 {
		goto cB
	}
	Fa = m.G30
	if cI == Fa {
		goto cB
	}
	Fb = m.G5
	if cI != Fb {
		goto hi
	}
cB:
	Fc = m.G31
	pM = base.B2i32(cI == Fc)
hj:
	if pM == 0 {
		goto cC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	pN = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pN {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = pN + 1
hk:
	pO = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[6])))
	ho = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[18])))
	Ff = *(*int32)(unsafe.Add(a, uint32(ho)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, Fe, ho, Ff)
	a = m.M
	if cJ == 0 {
		goto hl
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < pP {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pP + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	ba = cJ
hn:
	Fl = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[35])))
	Fm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(Fm)+72))
	if pT == 0 {
		goto ho
	}
	Fn = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, ba, pS)
	a = m.M
	hq = Fn
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hq
	Fp = m.G1
	hr = 0
	if hq != 0 {
		goto hq
	}
	d = hr
	e = 1621
	f = Fp + 967
a:
	P = d
	aC = e
	aD = f
	Q = 0
	R = C
	goto h
hr:
	vi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < vi {
		goto cD
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = vj
	if vj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cD:
	vk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	JJ = *(*int32)(unsafe.Add(a, uint32(vk)+8))
	if JJ != 0 {
		goto hs
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	bq = m.Env.PyList_New(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	JK = m.G1
	br = 1655
	if bq != 0 {
		goto ht
	}
	ae = dk
	af = br
	ag = JK + 967
	goto f
ct:
	JH = m.G1
	JI = Fn9576(m)
	a = m.M
	if JI == 0 {
		goto hr
	}
	d = 0
	e = mW
	f = JH + 967
	goto a
hu:
	vd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < vd {
		goto cE
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ve
	if ve != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cE:
	JC = m.G1
	vf = 0
	JD = Fn9576(m)
	a = m.M
	if JD == vf {
		goto hv
	}
	vh = JC + 967
hw:
	P = di
	aC = 1608
	aD = vh
	Q = vf
	R = C
	goto h
p:
	goto hu
g2:
	DE = m.G1
	D = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if D != 0 {
		goto hx
	}
	d = 0
	e = 1608
	f = DE + 967
	goto a
hy:
	gL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gL
	ng = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ng {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = ng + 1
hz:
	gM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gM
	nh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nh {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = nh + 1
hA:
	dX = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ni = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ni {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ni + 1
hB:
	cu = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	nj = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nj {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nj + 1
hC:
	cv = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	nk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nk {
		bC = cu
		bD = dX
		bE = cv
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = nk + 1
	bC = cu
	bD = dX
	bE = cv
	goto o
cu:
	if ct < 6 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	nd = m.G1
	Dx = m.G25
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dz = m.Env.PyErr_Format(m, Dy, nd+124907, b+16)
	a = m.M
	d = 0
	e = 1608
	f = nd + 967
	goto a
g1:
	nc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if nc == 5 {
		goto hy
	}
	ct = nc
	goto cu
hD:
	DA = m.G1
	gJ = 0
	ne = 1608
	if !(gJ <= ct) {
		d = gJ
		e = ne
		f = DA + 967
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	gK = m.G1
	if ct == 1 {
		goto hE
	}
	nf = 30796
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK + nf
	DB = m.G25
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	DD = m.Env.PyErr_Format(m, DC, gK+60307, b+32)
	a = m.M
	d = gJ
	e = ne
	f = gK + 967
	goto a
hE:
	nf = 125401
	goto hF
hx:
	DF = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(DG)+112))
	nl = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if nl == 0 {
		nm = 0
		dh = DF + 30796
		di = nm
		dj = nm
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nl
	DH = m.G1
	nn = 0
	no = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if no == 0 {
		dh = DH + 125401
		di = nn
		dj = 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = no
	DI = m.G1
	a3 = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if a3 == 0 {
		dh = DI + 30796
		di = nn
		dj = 2
		goto p
	}
	DJ = m.G1
	cw = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cw == 0 {
		dh = DJ + 30796
		di = a3
		dj = 3
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	DK = m.G1
	cx = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cx == 0 {
		dh = DK + 30796
		di = a3
		dj = 4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	DL = m.G1
	DM = m.T0[bB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	DN = Fn9579(m, DM, 5)
	a = m.M
	if !(0 <= DN) {
		P = a3
		aC = 1608
		aD = DL + 967
		Q = D
		R = C
		goto h
	}
	np = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < np {
		bC = cw
		bD = a3
		bE = cx
		goto o
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nq
	if nq != 0 {
		bC = cw
		bD = a3
		bE = cx
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bC = cw
	bD = a3
	bE = cx
	goto o
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	nF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nF {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = nF + 1
hG:
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d3
	nG = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < nG {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = nG + 1
hH:
	DS = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	bF = DS
	cz = aI
	cA = d3
	goto hb
i:
	iI = m.Env.PyIter_Next(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iI
	if iI != 0 {
		m0 = iI
		gB = ay
		gC = az
		goto g0
	}
	goto ct
q:
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = of
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d9 == of {
		goto ay
	}
	og = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < og {
		goto ay
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = oh
	if oh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ay:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oi
	if aK == oi {
		goto az
	}
	oj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oj {
		goto az
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ok
	if ok != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	if ea != 0 {
		goto hI
	}
	ol = 0
	v = ol
	aq = ol
aA:
	oo = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[6])))
	g0 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[18])))
	Ec = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, Eb, g0, Ec)
	a = m.M
	if cD == 0 {
		goto hJ
	}
	op = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < op {
		ar = cD
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = op + 1
	ar = cD
cF:
	Eg = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[36])))
	Eh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(Eh)+72))
	if ot == 0 {
		goto hK
	}
	Ei = m.T0[ot].(func(*base.Module, int32, int32) int32)(m, ar, os)
	a = m.M
	g1 = Ei
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g1
	if g1 != 0 {
		goto hM
	}
	a7 = ar
	a8 = 0
	a9 = 1611
aB:
	pD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	en = *(*int32)(unsafe.Add(a, uint32(pD)))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(pD))) = E4
	eo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if en == 0 {
		goto aC
	}
	pE = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < pE {
		goto aC
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = pF
	if pF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aC:
	if ep == 0 {
		goto aD
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < pG {
		goto aD
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = pH
	if pH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aD:
	E5 = m.G1
	if eo != 0 {
		goto hN
	}
	P = a7
	aC = a9
	aD = E5 + 967
	Q = a8
	R = C
	goto h
cG:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d8 == a4 {
		aK = a4
		goto q
	}
	od = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < od {
		aK = a4
		goto q
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oe
	if oe != 0 {
		aK = a4
		goto q
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	aK = a4
	goto q
hc:
	nJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nJ == 0 {
		goto hO
	}
	DV = m.G11
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	DX = m.Env.PyErr_GivenExceptionMatches(m, nJ, DW)
	a = m.M
	if DX == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hO:
	nK = Fn9213(m, gO)
	a = m.M
	if nK == 0 {
		goto cG
	}
	ap = nK
	goto cv
hd:
	D1 = m.Env.PyObject_GetAttr(m, ap, nL)
	a = m.M
	gP = D1
	goto he
cw:
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oc
	aK = ob
	goto q
hf:
	bG = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nP {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = nP + 1
hP:
	nQ = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nQ {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = nQ + 1
hQ:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gR
	gT = 4
	gU = b + 64
	nR = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < nR {
		aJ = bG
		d4 = gT
		d5 = gU
		goto at
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = nS
	if nS != 0 {
		aJ = bG
		d4 = gT
		d5 = gU
		goto at
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	aJ = bG
	d4 = gT
	d5 = gU
	goto at
cA:
	D9 = m.G1
	Ea = m.Env.PyList_Append(m, cC, d6)
	a = m.M
	if Ea != -1 {
		goto hh
	}
	d = 0
	e = 1618
	f = D9 + 967
	goto a
hI:
	bH = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	om = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < om {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = om + 1
hR:
	bI = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	if bI == 0 {
		v = bH
		aq = 0
		goto aA
	}
	on = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < on {
		v = bH
		aq = bI
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = on + 1
	v = bH
	aq = bI
	goto aA
l:
	a7 = bL
	a8 = 0
	a9 = bM
	goto aB
cH:
	bL = 0
	bM = 1611
	goto l
hJ:
	oq = m.Env.PyErr_Occurred(m)
	a = m.M
	if oq == 0 {
		goto hS
	}
	Ed = m.G11
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	Ef = m.Env.PyErr_GivenExceptionMatches(m, oq, Ee)
	a = m.M
	if Ef == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hS:
	or = Fn9213(m, g0)
	a = m.M
	if or == 0 {
		goto cH
	}
	ar = or
	goto cF
hK:
	Ej = m.Env.PyObject_GetAttr(m, ar, os)
	a = m.M
	g1 = Ej
	goto hL
hM:
	ou = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ou {
		goto cI
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ov
	if ov != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cI:
	E = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if v == E {
		bK = E
		ec = 1
		goto aE
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(v)+4))
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+84))
	if -1 < El {
		goto aF
	}
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if Em&64 == 0 {
		goto aF
	}
	En = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(En)+84))
	if -1 < ow {
		goto cJ
	}
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if Eo&64 == 0 {
		goto cJ
	}
	ox = 1
	if v == E {
		cE = ox
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if g2 == 0 {
		goto hT
	}
	oy = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if 1 <= oy {
		goto hU
	}
	oC = 0
hV:
	bK = E
	ec = oC
aE:
	oK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oK {
		goto cK
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oL
	if oL != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cK:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oM
	ed = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ed == oM {
		goto cL
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(ed)+20))
	if Ey == aq {
		goto cL
	}
	Ez = m.Env.PyException_SetTraceback(m, ed, aq)
	a = m.M
cL:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ed
	if ee == 0 {
		goto aG
	}
	oN = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < oN {
		goto aG
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = oO
	if oO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aG:
	if v == 0 {
		goto aH
	}
	oP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < oP {
		goto aH
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = oQ
	if oQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aH:
	if aq == 0 {
		goto aI
	}
	oR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oR {
		goto aI
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oS
	if oS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	if ec != 0 {
		goto hW
	}
	bL = 0
	bM = 1610
	goto l
aF:
	Ew = m.Env.PyErr_GivenExceptionMatches(m, v, E)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bK = Ex
	ec = Ew
	goto aE
cJ:
	if ow&67108864 == 0 {
		goto aF
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 1 <= g6 {
		goto hX
	}
	hc = 0
cM:
	bK = E
	ec = hc
	goto aE
r:
	oC = cE
	goto hV
hT:
	g5 = v
hY:
	if g5 == 0 {
		goto hZ
	}
	oB = *(*int32)(unsafe.Add(a, uint32(g5)+128))
	if oB != E {
		g5 = oB
		goto hY
	}
	cE = ox
	goto r
hU:
	g3 = g2 + 16
	g4 = oy + -1
h0:
	oz = *(*int32)(unsafe.Add(a, uint32(g3)))
	oA = base.B2i32(oz == E)
	if oz == E {
		cE = oA
		goto r
	}
	if g4 != 0 {
		g3 = g3 + 4
		g4 = g4 + -1
		goto h0
	}
	cE = oA
	goto r
hZ:
	Ep = m.G14
	cE = base.B2i32(E == Ep)
	goto r
hX:
	g7 = E + 16
	oD = g6
h1:
	Eq = *(*int32)(unsafe.Add(a, uint32(g7)))
	if v == Eq {
		goto h2
	}
	oE = oD + -1
	if oE != 0 {
		g7 = g7 + 4
		oD = oE
		goto h1
	}
	g8 = 0
h3:
	bJ = *(*int32)(unsafe.Add(a, uint32(E+16+g8<<2)))
	Er = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+84))
	if -1 < Es {
		goto s
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if Et&64 == 0 {
		goto s
	}
	eb = 1
	if v == bJ {
		cF = eb
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if g9 == 0 {
		goto h4
	}
	oF = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	if oF < 1 {
		goto s
	}
	ha = g9 + 16
	oG = oF
h5:
	Eu = *(*int32)(unsafe.Add(a, uint32(ha)))
	if Eu == bJ {
		cF = eb
		goto t
	}
	oH = oG + -1
	if oH == 0 {
		goto s
	}
	ha = ha + 4
	oG = oH
	goto h5
h2:
	hc = 1
	goto cM
t:
	hc = cF
	goto cM
h6:
	cF = 0
	goto t
s:
	oJ = g8 + 1
	if oJ != g6 {
		g8 = oJ
		goto h3
	}
	goto h6
h4:
	hb = v
h7:
	if hb == 0 {
		goto h8
	}
	oI = *(*int32)(unsafe.Add(a, uint32(hb)+128))
	if oI != bJ {
		hb = oI
		goto h7
	}
	cF = eb
	goto t
h8:
	Ev = m.G14
	if bJ == Ev {
		cF = eb
		goto t
	}
	goto s
hW:
	he = m.G1
	Fn9193(m, he+36396, 1610, he+967)
	a = m.M
	Fn9194(m, l1, b+160, b+168, b+156)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[3])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	EA = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(EA)+72))
	if oU == 0 {
		goto h9
	}
	EB = m.T0[oU].(func(*base.Module, int32, int32) int32)(m, hf, oT)
	a = m.M
	as = EB
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	oV = 1613
	if as != 0 {
		goto ib
	}
	bL = 0
	bM = oV
	goto l
h9:
	EC = m.Env.PyObject_GetAttr(m, hf, oT)
	a = m.M
	as = EC
	goto ia
ib:
	ED = m.G31
	if as == ED {
		goto cN
	}
	EE = m.G30
	if as == EE {
		goto cN
	}
	EF = m.G5
	if as != EF {
		goto ic
	}
cN:
	EG = m.G31
	oX = base.B2i32(as != EG)
	ef = as
id:
	oY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < oY {
		goto cO
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = oZ
	if oZ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if oX != 0 {
		goto cP
	}
	o0 = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[6])))
	hh = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[37])))
	EJ = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, EI, hh, EJ)
	a = m.M
	if cG == 0 {
		goto ie
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < o1 {
		at = cG
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = o1 + 1
	at = cG
cQ:
	EN = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[38])))
	EO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(EO)+72))
	if o5 == 0 {
		goto ig
	}
	EP = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, at, o4)
	a = m.M
	X = EP
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	hi = 1614
	if X != 0 {
		goto ii
	}
	a7 = 0
	a8 = at
	a9 = hi
	goto aB
ic:
	hg = 0
	oW = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if oW < hg {
		a7 = hg
		a8 = hg
		a9 = oV
		goto aB
	}
	EH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oX = base.B2i32(oW == 0)
	ef = EH
	goto id
cR:
	bL = 0
	bM = 1614
	goto l
cP:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	po = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < po {
		goto cS
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = pp
	if pp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pq {
		goto cT
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pr
	if pr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
cT:
	ps = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ps
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ei == ps {
		goto aJ
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < pt {
		goto aJ
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = pu
	if pu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aJ:
	pv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(pv)))
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(pv))) = EZ
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pw
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	el = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ej == pw {
		goto aK
	}
	px = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < px {
		goto aK
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = py
	if py != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aK:
	if el == 0 {
		goto aL
	}
	pz = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pz {
		goto aL
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = pA
	if pA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aL:
	E0 = m.G1
	em = 1610
	if ek != 0 {
		goto ij
	}
	ay = E0 + 967
	az = em
	goto i
ie:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto ik
	}
	EK = m.G11
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	EM = m.Env.PyErr_GivenExceptionMatches(m, o2, EL)
	a = m.M
	if EM == 0 {
		goto cR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ik:
	o3 = Fn9213(m, hh)
	a = m.M
	if o3 == 0 {
		goto cR
	}
	at = o3
	goto cQ
ig:
	EQ = m.Env.PyObject_GetAttr(m, at, o4)
	a = m.M
	X = EQ
	goto ih
ii:
	o6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < o6 {
		goto cU
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = o7
	if o7 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cU:
	ER = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ES = m.G43
	if ER == ES {
		goto il
	}
	a5 = 0
	cH = X
	pc = -2147483644
	pd = gA
im:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	ET = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ET
	EU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EU
	EV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = EW
	pe = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = EX
	a6 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[40])))
	if a6 == 0 {
		bL = a5
		bM = hi
		goto l
	}
	pf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pf {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = pf + 1
in:
	EY = m.Env.PyObject_Vectorcall(m, cH, pd, pc, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = EY
	if a5 == 0 {
		goto aM
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pg {
		goto aM
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ph
	if ph != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aM:
	pi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pi {
		goto cV
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pj
	if pj != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cV:
	pk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < pk {
		goto cW
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = pl
	if pl != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cW:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hk
	eh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eh == hk {
		bL = hk
		bM = hi
		goto l
	}
	pm = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < pm {
		goto cX
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = pn
	if pn != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto cP
il:
	eg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < o8 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = o8 + 1
io:
	o9 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < o9 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = o9 + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eg
	pa = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pa {
		goto cY
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pb
	if pb != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cY:
	a5 = hj
	cH = eg
	pc = 5
	pd = b + 64
	goto im
ij:
	E1 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if !(pB <= 1073741823) {
		ay = E1 + 967
		az = em
		goto i
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = pC
	E2 = m.G1
	if pC != 0 {
		ay = E2 + 967
		az = em
		goto i
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	E3 = m.G1
	ay = E3 + 967
	az = em
	goto i
hN:
	E6 = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(eo)))
	if !(pI <= 1073741823) {
		P = a7
		aC = a9
		aD = E6 + 967
		Q = a8
		R = C
		goto h
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = pJ
	E7 = m.G1
	if pJ != 0 {
		P = a7
		aC = a9
		aD = E7 + 967
		Q = a8
		R = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	E8 = m.G1
	P = a7
	aC = a9
	aD = E8 + 967
	Q = a8
	R = C
	goto h
hi:
	Fd = m.G1
	pK = 0
	pL = m.Env.PyObject_IsTrue(m, cI)
	a = m.M
	if pK <= pL {
		pM = pL
		goto hj
	}
	d = pK
	e = 1619
	f = Fd + 967
	goto a
cC:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	FI = m.G31
	if cM == FI {
		goto cZ
	}
	FJ = m.G30
	if cM == FJ {
		goto cZ
	}
	FK = m.G5
	if cM != FK {
		goto iq
	}
cZ:
	FL = m.G31
	qf = base.B2i32(cM == FL)
ir:
	if qf == 0 {
		goto aN
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qg {
		Y = hw
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qg + 1
	FN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = FN
is:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	qh = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[6])))
	hx = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[18])))
	FP = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, FO, hx, FP)
	a = m.M
	if cN == 0 {
		goto it
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qi {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = qi + 1
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
	bd = cN
iv:
	FV = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[41])))
	FW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(FW)+72))
	if qm == 0 {
		goto iw
	}
	FX = m.T0[qm].(func(*base.Module, int32, int32) int32)(m, bd, ql)
	a = m.M
	hz = FX
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	FZ = m.G1
	if hz != 0 {
		goto iy
	}
	d = 0
	e = 1624
	f = FZ + 967
	goto a
hl:
	pQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pQ == 0 {
		goto c0
	}
	Fg = m.G11
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = m.Env.PyErr_GivenExceptionMatches(m, pQ, Fh)
	a = m.M
	if Fi != 0 {
		goto iz
	}
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pR
	Fj = m.G1
	d = pR
	e = 1621
	f = Fj + 967
	goto a
c0:
	hp = Fn9213(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hp
	Fk = m.G1
	if hp != 0 {
		ba = hp
		goto hn
	}
	d = 0
	e = 1621
	f = Fk + 967
	goto a
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c0
ho:
	Fo = m.Env.PyObject_GetAttr(m, ba, pS)
	a = m.M
	hq = Fo
	goto hp
hq:
	pU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pU {
		goto c1
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pV
	if pV != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
c1:
	pW = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[6])))
	hs = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[18])))
	Fr = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, Fq, hs, Fr)
	a = m.M
	if cK == 0 {
		goto iA
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pX {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = pX + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	bb = cK
iC:
	Fx = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[42])))
	Fy = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(Fy)+72))
	if p1 == 0 {
		goto iD
	}
	Fz = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, bb, p0)
	a = m.M
	bc = Fz
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	FB = m.G1
	if bc != 0 {
		goto iF
	}
	d = hr
	e = 1621
	f = FB + 967
	goto a
iA:
	pY = m.Env.PyErr_Occurred(m)
	a = m.M
	if pY == 0 {
		goto c2
	}
	Fs = m.G11
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	Fu = m.Env.PyErr_GivenExceptionMatches(m, pY, Ft)
	a = m.M
	if Fu != 0 {
		goto iG
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pZ
	Fv = m.G1
	d = pZ
	e = 1621
	f = Fv + 967
	goto a
c2:
	ht = Fn9213(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ht
	Fw = m.G1
	if ht != 0 {
		bb = ht
		goto iC
	}
	d = hr
	e = 1621
	f = Fw + 967
	goto a
iG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c2
iD:
	FA = m.Env.PyObject_GetAttr(m, bb, p0)
	a = m.M
	bc = FA
	goto iE
iF:
	p2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < p2 {
		goto c3
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = p3
	if p3 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
c3:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hu
	FC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FC
	FD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = FD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	FE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = FE
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[43])))
	cL = m.Env.PyObject_VectorcallMethod(m, FG, b+64, int32(-2147483644), hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cL
	eq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if eq == hu {
		goto aO
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < p4 {
		goto aO
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = p5
	if p5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	p6 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < p6 {
		goto c4
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = p7
	if p7 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	p8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < p8 {
		goto c5
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = p9
	if p9 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
c5:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qa
	FH = m.G1
	if cL == 0 {
		d = qa
		e = 1620
		f = FH + 967
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < qb {
		goto c6
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = qc
	if qc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto cC
iq:
	FM = m.G1
	qd = 0
	qe = m.Env.PyObject_IsTrue(m, cM)
	a = m.M
	if qd <= qe {
		qf = qe
		goto ir
	}
	d = qd
	e = 1624
	f = FM + 967
	goto a
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Gr = m.G31
	if cR == Gr {
		goto c7
	}
	Gs = m.G30
	if cR == Gs {
		goto c7
	}
	Gt = m.G5
	if cR != Gt {
		goto iH
	}
c7:
	Gu = m.G31
	q1 = base.B2i32(cR == Gu)
iI:
	if q1 == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hM
	q2 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < q2 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = q2 + 1
iJ:
	q3 = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[6])))
	hN = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[18])))
	Gx = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, Gw, hN, Gx)
	a = m.M
	if cS == 0 {
		goto iK
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q4 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q4 + 1
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cS
	bf = cS
iM:
	GD = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[35])))
	GE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(GE)+72))
	if q8 == 0 {
		goto iN
	}
	GF = m.T0[q8].(func(*base.Module, int32, int32) int32)(m, bf, q7)
	a = m.M
	hP = GF
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hP
	GH = m.G1
	hQ = 0
	if hP != 0 {
		goto iP
	}
	d = hQ
	e = 1628
	f = GH + 967
	goto a
it:
	qj = m.Env.PyErr_Occurred(m)
	a = m.M
	if qj == 0 {
		goto c8
	}
	FQ = m.G11
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FS = m.Env.PyErr_GivenExceptionMatches(m, qj, FR)
	a = m.M
	if FS != 0 {
		goto iQ
	}
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qk
	FT = m.G1
	d = qk
	e = 1624
	f = FT + 967
	goto a
c8:
	hy = Fn9213(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hy
	FU = m.G1
	if hy != 0 {
		bd = hy
		goto iv
	}
	d = 0
	e = 1624
	f = FU + 967
	goto a
iQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c8
iw:
	FY = m.Env.PyObject_GetAttr(m, bd, ql)
	a = m.M
	hz = FY
	goto ix
iy:
	qn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qn {
		goto c9
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qo
	if qo != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
c9:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qp = Fn9500(m, Y, F1)
	a = m.M
	if !(bN <= qp) {
		d = bN
		e = 1624
		f = F0 + 967
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qq = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < qq {
		goto da
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = qr
	if qr != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if qp != 0 {
		goto iR
	}
	qs = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[6])))
	hB = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[18])))
	F3 = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, F2, hB, F3)
	a = m.M
	if cO == 0 {
		goto iS
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qt {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = qt + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	er = cO
iU:
	F9 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[44])))
	Ga = *(*int32)(unsafe.Add(a, uint32(er)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(Ga)+72))
	if qz == 0 {
		goto iV
	}
	Gb = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, er, qy)
	a = m.M
	be = Gb
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	Gd = m.G1
	if be != 0 {
		goto iX
	}
	d = bN
	e = 1624
	f = Gd + 967
	goto a
db:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qI
	qJ = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[6])))
	hF = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[45])))
	Gg = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, Gf, hF, Gg)
	a = m.M
	if cP == qI {
		goto iY
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < qK {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = qK + 1
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
	es = cP
i0:
	Gm = *(*int32)(unsafe.Add(a, uint32(es)+4))
	Gn = m.G43
	if Gm == Gn {
		goto i1
	}
	et = mY
	aL = 0
	eu = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	Go = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Go
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qR = 0
	cQ = Fn9203(m, Gp, et, eu, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cQ
	if aL == qR {
		goto aQ
	}
	qS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qS {
		goto aQ
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qT
	if qT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qU = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qU {
		goto dc
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qV
	if qV != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
dc:
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qW
	Gq = m.G1
	if cQ != 0 {
		goto i2
	}
	d = qW
	e = 1625
	f = Gq + 967
	goto a
iR:
	qw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qw {
		goto dd
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qx
	if qx != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto db
iS:
	qu = m.Env.PyErr_Occurred(m)
	a = m.M
	if qu == 0 {
		goto de
	}
	F4 = m.G11
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	F6 = m.Env.PyErr_GivenExceptionMatches(m, qu, F5)
	a = m.M
	if F6 != 0 {
		goto i3
	}
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qv
	F7 = m.G1
	d = qv
	e = 1624
	f = F7 + 967
	goto a
de:
	hC = Fn9213(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hC
	F8 = m.G1
	if hC != 0 {
		er = hC
		goto iU
	}
	d = bN
	e = 1624
	f = F8 + 967
	goto a
i3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto de
iV:
	Gc = m.Env.PyObject_GetAttr(m, er, qy)
	a = m.M
	be = Gc
	goto iW
iX:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qA = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qA {
		goto df
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qB
	if qB != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
df:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hE
	Ge = m.G1
	qC = Fn9500(m, Y, be)
	a = m.M
	if !(hE <= qC) {
		P = 0
		aC = 1624
		aD = Ge + 967
		Q = hE
		R = C
		goto h
	}
	qD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qD {
		goto dg
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qE
	if qE != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	qF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qF {
		goto dh
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qG
	if qG != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
dh:
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qH
	if qC == qH {
		goto aN
	}
	goto db
iY:
	qL = m.Env.PyErr_Occurred(m)
	a = m.M
	if qL == 0 {
		goto di
	}
	Gh = m.G11
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	Gj = m.Env.PyErr_GivenExceptionMatches(m, qL, Gi)
	a = m.M
	if Gj != 0 {
		goto i4
	}
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qM
	Gk = m.G1
	d = qM
	e = 1625
	f = Gk + 967
	goto a
di:
	hG = Fn9213(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hG
	Gl = m.G1
	if hG != 0 {
		es = hG
		goto i0
	}
	d = bN
	e = 1625
	f = Gl + 967
	goto a
i4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto di
i1:
	bO = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	hH = *(*int32)(unsafe.Add(a, uint32(es)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qN {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = qN + 1
i5:
	qO = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qO {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = qO + 1
i6:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hH
	hJ = 2
	hK = b + 64
	qP = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qP {
		et = hK
		aL = bO
		eu = hJ
		goto aP
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = qQ
	if qQ != 0 {
		et = hK
		aL = bO
		eu = hJ
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	et = hK
	aL = bO
	eu = hJ
	goto aP
i2:
	qX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < qX {
		goto dj
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = qY
	if qY != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto aN
iH:
	Gv = m.G1
	qZ = 0
	q0 = m.Env.PyObject_IsTrue(m, cR)
	a = m.M
	if qZ <= q0 {
		q1 = q0
		goto iI
	}
	d = qZ
	e = 1626
	f = Gv + 967
	goto a
z:
	rs = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[6])))
	hV = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[46])))
	G3 = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	cV = m.Env.X_PyDict_GetItem_KnownHash(m, G2, hV, G3)
	a = m.M
	if cV == 0 {
		goto i7
	}
	rt = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < rt {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = rt + 1
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	au = cV
i9:
	Ha = m.G31
	if au == Ha {
		goto dk
	}
	Hb = m.G30
	if au == Hb {
		goto dk
	}
	Hc = m.G5
	if au != Hc {
		goto ja
	}
dk:
	Hd = m.G31
	ry = base.B2i32(au == Hd)
jb:
	rz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rz {
		goto dl
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rA
	if rA != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dl:
	rB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rB
	if ry == rB {
		goto A
	}
	rC = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[6])))
	hX = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[18])))
	Hg = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, Hf, hX, Hg)
	a = m.M
	if cW == 0 {
		goto jc
	}
	rD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < rD {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = rD + 1
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cW
	bi = cW
je:
	Hm = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[44])))
	Hn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(Hn)+72))
	if rH == 0 {
		goto jf
	}
	Ho = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, bi, rG)
	a = m.M
	bj = Ho
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	Hq = m.G1
	if bj != 0 {
		goto jh
	}
	d = 0
	e = 1633
	f = Hq + 967
	goto a
iK:
	q5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q5 == 0 {
		goto dm
	}
	Gy = m.G11
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	GA = m.Env.PyErr_GivenExceptionMatches(m, q5, Gz)
	a = m.M
	if GA != 0 {
		goto ji
	}
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q6
	GB = m.G1
	d = q6
	e = 1628
	f = GB + 967
	goto a
dm:
	hO = Fn9213(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hO
	GC = m.G1
	if hO != 0 {
		bf = hO
		goto iM
	}
	d = 0
	e = 1628
	f = GC + 967
	goto a
ji:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dm
iN:
	GG = m.Env.PyObject_GetAttr(m, bf, q7)
	a = m.M
	hP = GG
	goto iO
iP:
	q9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q9 {
		goto dn
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ra
	if ra != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dn:
	rb = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[6])))
	hR = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[18])))
	GJ = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, GI, hR, GJ)
	a = m.M
	if cT == 0 {
		goto jj
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < rc {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = rc + 1
jk:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	bg = cT
jl:
	GP = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[47])))
	GQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(GQ)+72))
	if rg == 0 {
		goto jm
	}
	GR = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, bg, rf)
	a = m.M
	bh = GR
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	GT = m.G1
	if bh != 0 {
		goto jo
	}
	d = hQ
	e = 1628
	f = GT + 967
	goto a
jj:
	rd = m.Env.PyErr_Occurred(m)
	a = m.M
	if rd == 0 {
		goto do
	}
	GK = m.G11
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	GM = m.Env.PyErr_GivenExceptionMatches(m, rd, GL)
	a = m.M
	if GM != 0 {
		goto jp
	}
	re = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = re
	GN = m.G1
	d = re
	e = 1628
	f = GN + 967
	goto a
do:
	hS = Fn9213(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hS
	GO = m.G1
	if hS != 0 {
		bg = hS
		goto jl
	}
	d = hQ
	e = 1628
	f = GO + 967
	goto a
jp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto do
jm:
	GS = m.Env.PyObject_GetAttr(m, bg, rf)
	a = m.M
	bh = GS
	goto jn
jo:
	rh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rh {
		goto dp
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ri
	if ri != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dp:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hT
	GU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GU
	GV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = GV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	GW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GW
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[43])))
	cU = m.Env.PyObject_VectorcallMethod(m, GY, b+64, int32(-2147483644), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cU
	ev = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ev == hT {
		goto aR
	}
	rj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < rj {
		goto aR
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = rk
	if rk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rl = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < rl {
		goto dq
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = rm
	if rm != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	rn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rn {
		goto dr
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ro
	if ro != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dr:
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rp
	GZ = m.G1
	if cU == 0 {
		d = rp
		e = 1627
		f = GZ + 967
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < rq {
		goto z
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = rr
	if rr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto z
i7:
	ru = m.Env.PyErr_Occurred(m)
	a = m.M
	if ru == 0 {
		goto ds
	}
	G4 = m.G11
	G6 = *(*int32)(unsafe.Add(a, uint32(G4)))
	G7 = m.Env.PyErr_GivenExceptionMatches(m, ru, G6)
	a = m.M
	if G7 != 0 {
		goto jq
	}
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rv
	G8 = m.G1
	d = rv
	e = 1632
	f = G8 + 967
	goto a
ds:
	hW = Fn9213(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hW
	G9 = m.G1
	if hW != 0 {
		au = hW
		goto i9
	}
	d = 0
	e = 1632
	f = G9 + 967
	goto a
jq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ds
ja:
	He = m.G1
	rw = 0
	rx = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if rw <= rx {
		ry = rx
		goto jb
	}
	d = rw
	e = 1632
	f = He + 967
	goto a
A:
	H4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	h9 = H4
jr:
	aM = *(*int32)(unsafe.Add(a, uint32(h9)))
	if aM == 0 {
		goto js
	}
	H5 = m.G5
	if aM != H5 {
		goto jt
	}
js:
	so = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if so != 0 {
		h9 = so
		goto jr
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	c3 = c2
	bP = c2
	c4 = c2
ju:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	bm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	sr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < sr {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = sr + 1
jv:
	H7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H7
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	bQ = m.Env.PyObject_VectorcallMethod(m, H9, b+64, int32(-2147483646), int32(0))
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ss {
		goto dt
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = st
	if st != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dt:
	su = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = su
	Ia = m.G1
	if bQ == su {
		goto jw
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < sv {
		goto du
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = sw
	if sw != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
du:
	sx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sx
	if c4 == sx {
		goto aS
	}
	sy = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < sy {
		goto aS
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = sz
	if sz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aS:
	sA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sA
	if c3 == sA {
		goto aT
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < sB {
		goto aT
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = sC
	if sC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aT:
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sD
	if bP == sD {
		goto aU
	}
	sE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sE {
		goto aU
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = sF
	if sF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ay = gB
	az = gC
	goto i
jc:
	rE = m.Env.PyErr_Occurred(m)
	a = m.M
	if rE == 0 {
		goto dv
	}
	Hh = m.G11
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	Hj = m.Env.PyErr_GivenExceptionMatches(m, rE, Hi)
	a = m.M
	if Hj != 0 {
		goto jx
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rF
	Hk = m.G1
	d = rF
	e = 1633
	f = Hk + 967
	goto a
dv:
	hY = Fn9213(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hY
	Hl = m.G1
	if hY != 0 {
		bi = hY
		goto je
	}
	d = 0
	e = 1633
	f = Hl + 967
	goto a
jx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dv
jf:
	Hp = m.Env.PyObject_GetAttr(m, bi, rG)
	a = m.M
	bj = Hp
	goto jg
jh:
	rI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rI {
		goto dw
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rJ
	if rJ != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dw:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rK = Fn9500(m, Hs, bj)
	a = m.M
	if !(av <= rK) {
		d = av
		e = 1633
		f = Hr + 967
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rL {
		goto dx
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rM
	if rM != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dx:
	if rK == 0 {
		goto A
	}
	rN = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[6])))
	hZ = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[18])))
	Hu = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, Ht, hZ, Hu)
	a = m.M
	if cX == 0 {
		goto jy
	}
	rO = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < rO {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = rO + 1
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = cX
jA:
	rR = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[49])))
	rS = m.Env.PyObject_HasAttrWithError(m, cY, HA)
	a = m.M
	if rS != -1 {
		goto jB
	}
	d = av
	e = 1634
	f = rR + 967
	goto a
jy:
	rP = m.Env.PyErr_Occurred(m)
	a = m.M
	if rP == 0 {
		goto dy
	}
	Hv = m.G11
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	Hx = m.Env.PyErr_GivenExceptionMatches(m, rP, Hw)
	a = m.M
	if Hx != 0 {
		goto jC
	}
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rQ
	Hy = m.G1
	d = rQ
	e = 1634
	f = Hy + 967
	goto a
dy:
	h0 = Fn9213(m, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h0
	Hz = m.G1
	if h0 != 0 {
		cY = h0
		goto jA
	}
	d = av
	e = 1634
	f = Hz + 967
	goto a
jC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dy
jB:
	rT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < rT {
		goto dz
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = rU
	if rU != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dz:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rV
	if rS == rV {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	rW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rW {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = rW + 1
jD:
	rX = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[6])))
	h1 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[18])))
	HC = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, HB, h1, HC)
	a = m.M
	if cZ == 0 {
		goto jE
	}
	rY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < rY {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = rY + 1
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	ew = cZ
jG:
	HI = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[49])))
	HJ = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(HJ)+72))
	if r2 == 0 {
		goto jH
	}
	HK = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, ew, r1)
	a = m.M
	h3 = HK
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h3
	HM = m.G1
	if h3 != 0 {
		goto jJ
	}
	d = av
	e = 1635
	f = HM + 967
	goto a
jE:
	rZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if rZ == 0 {
		goto dA
	}
	HD = m.G11
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	HF = m.Env.PyErr_GivenExceptionMatches(m, rZ, HE)
	a = m.M
	if HF != 0 {
		goto jK
	}
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r0
	HG = m.G1
	d = r0
	e = 1635
	f = HG + 967
	goto a
dA:
	h2 = Fn9213(m, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h2
	HH = m.G1
	if h2 != 0 {
		ew = h2
		goto jG
	}
	d = av
	e = 1635
	f = HH + 967
	goto a
jK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dA
jH:
	HL = m.Env.PyObject_GetAttr(m, ew, r1)
	a = m.M
	h3 = HL
	goto jI
jJ:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	r3 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < r3 {
		goto dB
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = r4
	if r4 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dB:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r5
	r6 = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[6])))
	h5 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[18])))
	HO = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, HN, h5, HO)
	a = m.M
	if c0 == r5 {
		goto jL
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < r7 {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = r7 + 1
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	ex = c0
jN:
	HU = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[50])))
	HV = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(HV)+72))
	if sb == 0 {
		goto jO
	}
	HW = m.T0[sb].(func(*base.Module, int32, int32) int32)(m, ex, sa)
	a = m.M
	bl = HW
jP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	HY = m.G1
	if bl != 0 {
		goto jQ
	}
	d = av
	e = 1636
	f = HY + 967
	goto a
jL:
	r8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r8 == 0 {
		goto dC
	}
	HP = m.G11
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	HR = m.Env.PyErr_GivenExceptionMatches(m, r8, HQ)
	a = m.M
	if HR != 0 {
		goto jR
	}
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r9
	HS = m.G1
	d = r9
	e = 1636
	f = HS + 967
	goto a
dC:
	h6 = Fn9213(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h6
	HT = m.G1
	if h6 != 0 {
		ex = h6
		goto jN
	}
	d = av
	e = 1636
	f = HT + 967
	goto a
jR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dC
jO:
	HX = m.Env.PyObject_GetAttr(m, ex, sa)
	a = m.M
	bl = HX
	goto jP
jQ:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sc = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sc {
		goto dD
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = sd
	if sd != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dD:
	se = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = se
	HZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = HZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H0
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	c1 = m.Env.PyObject_VectorcallMethod(m, H2, b+64, int32(-2147483644), se)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	sf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < sf {
		goto dE
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = sg
	if sg != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sh = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < sh {
		goto dF
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = si
	if si != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	sj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sj {
		goto dG
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sk
	if sk != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dG:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sl
	H3 = m.G1
	if c1 == 0 {
		d = sl
		e = 1635
		f = H3 + 967
		goto a
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < sm {
		goto dH
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = sn
	if sn != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto A
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	sp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < sp {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = sp + 1
jS:
	ey = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	sq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sq {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = sq + 1
jT:
	H6 = m.Env.PyException_GetTraceback(m, aM)
	a = m.M
	c3 = aM
	bP = H6
	c4 = ey
	goto ju
jw:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ia
	ez = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ez == ia {
		goto aV
	}
	sG = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sG {
		goto aV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = sH
	if sH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aV:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ib
	eA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eA == ib {
		goto aW
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < sI {
		goto aW
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = sJ
	if sJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Ib = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Ic = m.G67
	sL = 1639
	if sK != 0 {
		goto jU
	}
	dg = l1
	bY = Ib + 967
	bZ = sL
B:
	uP = *(*int32)(unsafe.Add(a, uint32(dg)+92))
	eS = *(*int32)(unsafe.Add(a, uint32(uP)))
	JA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(uP))) = JA
	eT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eS == 0 {
		goto aX
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < uQ {
		goto aX
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = uR
	if uR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aX:
	if eU == 0 {
		goto aY
	}
	uS = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < uS {
		goto aY
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = uT
	if uT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
aY:
	iE = 0
	if eT == iE {
		goto aZ
	}
	uU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < uU {
		goto aZ
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = uV
	if uV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	d = iE
	e = bZ
	f = bY
	goto a
dI:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	uW = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < uW {
		goto dJ
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = uX
	if uX != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	iG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uY = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < uY {
		goto dK
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = uZ
	if uZ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u0 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < u0 {
		goto dL
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = u1
	if u1 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
dL:
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u2
	eV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eV == u2 {
		goto a0
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < u3 {
		goto a0
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = u4
	if u4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
a0:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eW = *(*int32)(unsafe.Add(a, uint32(u6)))
	JB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(u6))) = JB
	eX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eW == u5 {
		goto a1
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < u7 {
		goto a1
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = u8
	if u8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
a1:
	if eY == 0 {
		goto a2
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < u9 {
		goto a2
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = va
	if va != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
a2:
	if eX == 0 {
		ay = aO
		az = aN
		goto i
	}
	vb = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < vb {
		ay = aO
		az = aN
		goto i
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = vc
	if vc != 0 {
		ay = aO
		az = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	ay = aO
	az = aN
	goto i
jU:
	if bQ != 0 {
		goto jV
	}
	aN = 1639
jW:
	if bQ != 0 {
		goto jX
	}
	aO = Ia + 967
jY:
	bn = *(*int32)(unsafe.Add(a, uint32(sK)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Ic)))
	if bn == aP {
		goto C
	}
	Id = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(Id)+84))
	if sM&67108864 == 0 {
		goto jZ
	}
	Ie = Fn9211(m, bn, aP)
	a = m.M
	ig = Ie
dM:
	if ig != 0 {
		goto C
	}
	dg = l1
	bY = aO
	bZ = aN
	goto B
jV:
	aN = gC
	goto jW
jX:
	aO = gB
	goto jY
C:
	In = m.G1
	Fn9193(m, In+36396, aN, aO)
	a = m.M
	Fn9194(m, l1, b+160, b+140, b+164)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+140))
	sR = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < sR {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = sR + 1
j0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ih
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c5 = m.Env.PyObject_Repr(m, Ip)
	a = m.M
	if c5 != 0 {
		goto j1
	}
	sS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sS
	J = sS
	K = 1643
e:
	G = 0
	H = J
	T = K
g:
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eL
	if H == eL {
		goto a3
	}
	ul = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ul {
		goto a3
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = um
	if um != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = un
	if G == un {
		goto a4
	}
	uo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uo {
		goto a4
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = up
	if up != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if eM == 0 {
		goto a5
	}
	uq = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < uq {
		goto a5
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ur
	if ur != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
a5:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	us = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(us))) = eN
	if ax == eN {
		goto j2
	}
	Jw = m.G5
	if ax != Jw {
		goto j3
	}
j2:
	if ax == 0 {
		goto a6
	}
	ut = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ut {
		goto a6
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uu
	if uu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	ux = 0
	de = ux
	df = ux
	uy = eN
j4:
	Fn9194(m, bW, b+108, b+104, b+100)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	uz = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < uz {
		goto dN
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = uA
	if uA != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
dN:
	uB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	eO = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uy
	if eO == uB {
		goto a7
	}
	uD = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < uD {
		goto a7
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = uE
	if uE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a7:
	if de == 0 {
		goto a8
	}
	uF = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < uF {
		goto a8
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = uG
	if uG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a8:
	if df == 0 {
		goto a9
	}
	uH = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < uH {
		goto a9
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = uI
	if uI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a9:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eQ == 0 {
		goto dO
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	if Jx == bX {
		goto dO
	}
	Jy = m.Env.PyException_SetTraceback(m, eQ, bX)
	a = m.M
dO:
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	*(*int32)(unsafe.Add(a, uint32(bW)+88)) = eQ
	if eR == 0 {
		goto ba
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < uJ {
		goto ba
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = uK
	if uK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ba:
	if eP == 0 {
		goto bb
	}
	uL = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < uL {
		goto bb
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = uM
	if uM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bb:
	if bX == 0 {
		goto bc
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uN {
		goto bc
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uO
	if uO != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bc:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iD
	Jz = m.G1
	dg = bW
	bY = Jz + 967
	bZ = T
	goto B
jZ:
	If = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+84))
	if -1 < Ig {
		goto D
	}
	if -1 < sM {
		goto D
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	if Ih&1073741824 == 0 {
		goto D
	}
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if Ii&64 == 0 {
		goto D
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bn)+172))
	if ic == 0 {
		goto j5
	}
	Ij = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	if 1 <= sN {
		goto j6
	}
	dg = l1
	bY = Ij + 967
	bZ = sL
	goto B
D:
	Im = m.Env.PyErr_GivenExceptionMatches(m, bn, aP)
	a = m.M
	ig = Im
	goto dM
j5:
	ie = bn
j7:
	if ie == 0 {
		goto j8
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(ie)+128))
	if sQ == aP {
		goto C
	}
	ie = sQ
	goto j7
j6:
	id = ic + 16
	sO = sN
j9:
	Ik = *(*int32)(unsafe.Add(a, uint32(id)))
	if Ik == aP {
		goto C
	}
	sP = sO + -1
	if sP != 0 {
		id = id + 4
		sO = sP
		goto j9
	}
	dg = l1
	bY = aO
	bZ = aN
	goto B
j8:
	Il = m.G14
	ig = base.B2i32(aP == Il)
	goto dM
j1:
	Iq = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[21])))
	Ir = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	Is = m.G17
	if Ir != Is {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c5
	N = c5
kb:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	It = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	Iu = m.G17
	if It != Iu {
		goto kc
	}
	sT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sT {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = sT + 1
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	Iv = m.G17
	sU = Iv
	ij = bR
ke:
	Ix = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[51])))
	sW = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if sW == 0 {
		goto kf
	}
	Iy = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, ij, sV)
	a = m.M
	bo = Iy
kg:
	eC = 0
	ik = 1643
	if bo == eC {
		G = eC
		H = N
		T = ik
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sX = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < sX {
		goto dP
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = sY
	if sY != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dP:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	s0 = Fn9203(m, bo, gA, -2147483648, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s0
	if s0 != 0 {
		goto kh
	}
	G = bo
	H = N
	T = ik
	goto g
ka:
	ii = Fn9546(m, c5, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ii
	if ii != 0 {
		N = ii
		goto kb
	}
	J = 0
	K = 1643
	goto e
kc:
	eB = m.Env.PyObject_Str(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eB
	if eB == 0 {
		G = 0
		H = N
		T = 1643
		goto g
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	sU = Iw
	ij = eB
	goto ke
kf:
	Iz = m.Env.PyObject_GetAttr(m, ij, sV)
	a = m.M
	bo = Iz
	goto kg
kh:
	s1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < s1 {
		goto dQ
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = s2
	if s2 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dQ:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	s3 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	IA = m.G17
	if s3 != IA {
		s4 = m.G1
		IB = *(*int32)(unsafe.Add(a, uint32(s3)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = s4 + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = IB
		IC = m.G10
		ID = *(*int32)(unsafe.Add(a, uint32(IC)))
		IE = m.Env.PyErr_Format(m, ID, s4+30561, b)
		a = m.M
		G = eC
		H = N
		T = ik
		goto g
	}
	s5 = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = IG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	s6 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	IH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	II = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	s7 = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	s8 = 25
	s9 = 31
	ta = 2
	tb = 7
	tc = Fn9547(m, b+112, 4, IH+II+44, s7<<(uint(s8)%32)>>(uint(s9)%32)+int32(uint32(s7)>>(uint(ta)%32))&tb|(s6<<(uint(s8)%32)>>(uint(s9)%32)+int32(uint32(s6)>>(uint(ta)%32))&tb))
	a = m.M
	if tc == 0 {
		G = eC
		H = N
		T = 1641
		goto g
	}
	td = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < td {
		goto dR
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = te
	if te != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tf = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < tf {
		goto dS
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = tg
	if tg != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dS:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = tc
	th = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = th
	if eE == th {
		goto bd
	}
	ti = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ti {
		goto bd
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = tj
	if tj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bd:
	IJ = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[54])))
	in = *(*int32)(unsafe.Add(a, uint32(c)+24))
	IK = *(*int32)(unsafe.Add(a, uint32(in)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(IK)+72))
	if tl == 0 {
		goto ki
	}
	IL = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, in, tk)
	a = m.M
	Z = IL
kj:
	c6 = 1644
	aa = 0
	if Z == aa {
		J = aa
		K = c6
		goto e
	}
	tm = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[6])))
	io = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[54])))
	IO = *(*int32)(unsafe.Add(a, uint32(io)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, IN, io, IO)
	a = m.M
	if c7 == 0 {
		goto kk
	}
	tn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < tn {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = tn + 1
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	eF = c7
km:
	IS = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[55])))
	IT = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(IT)+72))
	if tr == 0 {
		goto kn
	}
	IU = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, eF, tq)
	a = m.M
	aQ = IU
ko:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	if aQ == 0 {
		G = Z
		H = aa
		T = c6
		goto g
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ts = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < ts {
		goto dT
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = tt
	if tt != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dT:
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tu
	tv = Fn9500(m, Z, aQ)
	a = m.M
	if tu <= tv {
		goto kp
	}
	G = Z
	H = aQ
	T = c6
	goto g
ki:
	IM = m.Env.PyObject_GetAttr(m, in, tk)
	a = m.M
	Z = IM
	goto kj
kk:
	to = m.Env.PyErr_Occurred(m)
	a = m.M
	if to == 0 {
		goto dU
	}
	IP = m.G11
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	IR = m.Env.PyErr_GivenExceptionMatches(m, to, IQ)
	a = m.M
	if IR != 0 {
		goto kq
	}
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tp
	G = Z
	H = tp
	T = c6
	goto g
dU:
	ip = Fn9213(m, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ip
	if ip == 0 {
		G = Z
		H = aa
		T = c6
		goto g
	}
	eF = ip
	goto km
kq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dU
kn:
	IV = m.Env.PyObject_GetAttr(m, eF, tq)
	a = m.M
	aQ = IV
	goto ko
kp:
	tw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tw {
		goto dV
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tx
	if tx != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dV:
	ty = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ty {
		goto dW
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tz
	if tz != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dW:
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = tA
	if tv == tA {
		goto kr
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	tB = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	IW = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	if tB <= IW>>1 {
		goto ks
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = tC
	IX = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	IY = *(*int32)(unsafe.Add(a, uint32(IX+tC<<2)))
	bS = IY
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	if bS != 0 {
		goto ku
	}
	J = aa
	K = 1646
	goto e
dX:
	tX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tX {
		goto dY
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tY
	if tY != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dY:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = tZ
	if tW == tZ {
		goto dI
	}
	t0 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[6])))
	iv = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[37])))
	Jk = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, Jj, iv, Jk)
	a = m.M
	if da == 0 {
		goto kv
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < t1 {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = t1 + 1
kw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	eH = da
kx:
	Jo = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[38])))
	Jp = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(Jp)+72))
	if t5 == 0 {
		goto ky
	}
	Jq = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, eH, t4)
	a = m.M
	aw = Jq
kz:
	t6 = 1649
	if aw == 0 {
		J = aa
		K = t6
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+168))
	t7 = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < t7 {
		goto dZ
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = t8
	if t8 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
dZ:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t9
	Js = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Jt = m.G43
	if Js == Jt {
		goto kA
	}
	bp = aw
	aR = t9
	eI = -2147483647
	eJ = mY
be:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	Ju = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ju
	ue = 0
	Jv = Fn9203(m, bp, eJ, eI, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Jv
	if aR == ue {
		goto bf
	}
	uf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < uf {
		goto bf
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ug
	if ug != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bf:
	uh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uh {
		goto d0
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ui
	if ui != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
d0:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eK != 0 {
		goto kB
	}
	J = 0
	K = t6
	goto e
kr:
	Jb = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[54])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Jc = *(*int32)(unsafe.Add(a, uint32(is)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(Jc)+72))
	if tR == 0 {
		goto kC
	}
	Jd = m.T0[tR].(func(*base.Module, int32, int32) int32)(m, is, tQ)
	a = m.M
	bU = Jd
kD:
	it = 1651
	if bU == 0 {
		J = aa
		K = it
		goto e
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eG
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Jf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	Jg = m.G67
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	bV = Fn9203(m, Jh, b+68, -2147483646, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	Fn9145(m, eG)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tS {
		goto d1
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tT
	if tT != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
d1:
	if bV == 0 {
		J = eG
		K = it
		goto e
	}
	iu = 0
	Ji = m.G5
	Fn9242(m, bV, iu, iu, Ji)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tU {
		goto d2
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = tV
	if tV != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	J = iu
	K = it
	goto e
ks:
	IZ = m.G1
	I0 = Fn9656(m, IZ+981816, c8)
	a = m.M
	bS = I0
	goto kt
ku:
	tD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tD {
		goto d3
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tE
	if tE != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
d3:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	tF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tF {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = tF + 1
kE:
	tG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tG
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	c9 = m.Env.PyObject_VectorcallMethod(m, I2, b+64, int32(-2147483647), tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	tH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tH {
		goto d4
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tI
	if tI != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d4:
	if c9 == 0 {
		J = aa
		K = 1647
		goto e
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < tJ {
		goto d5
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = tK
	if tK != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
d5:
	I3 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[3])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+96))
	I4 = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(I4)+72))
	if tM == 0 {
		goto kF
	}
	I5 = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, ir, tL)
	a = m.M
	O = I5
kG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	tN = 1648
	if O == 0 {
		J = aa
		K = tN
		goto e
	}
	I7 = m.G31
	if O == I7 {
		goto d6
	}
	I8 = m.G30
	if O == I8 {
		goto d6
	}
	I9 = m.G5
	if O != I9 {
		goto kH
	}
d6:
	Ja = m.G31
	tW = base.B2i32(O == Ja)
	goto dX
kF:
	I6 = m.Env.PyObject_GetAttr(m, ir, tL)
	a = m.M
	O = I6
	goto kG
kH:
	tO = 0
	tP = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if tO <= tP {
		tW = tP
		goto dX
	}
	G = tO
	H = O
	T = tN
	goto g
kC:
	Je = m.Env.PyObject_GetAttr(m, is, tQ)
	a = m.M
	bU = Je
	goto kD
kv:
	t2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t2 == 0 {
		goto d7
	}
	Jl = m.G11
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	Jn = m.Env.PyErr_GivenExceptionMatches(m, t2, Jm)
	a = m.M
	if Jn != 0 {
		goto kI
	}
	t3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t3
	J = t3
	K = 1649
	goto e
d7:
	iw = Fn9213(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iw
	if iw != 0 {
		eH = iw
		goto kx
	}
	J = aa
	K = 1649
	goto e
kI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d7
ky:
	Jr = m.Env.PyObject_GetAttr(m, eH, t4)
	a = m.M
	aw = Jr
	goto kz
kA:
	db = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ua {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ua + 1
kJ:
	ub = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ub {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ub + 1
kK:
	iy = 2
	iz = b + 64
	uc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < uc {
		bp = db
		aR = dc
		eI = iy
		eJ = iz
		goto be
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ud
	if ud != 0 {
		bp = db
		aR = dc
		eI = iy
		eJ = iz
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bp = db
	aR = dc
	eI = iy
	eJ = iz
	goto be
kB:
	uj = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < uj {
		goto d8
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = uk
	if uk != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto dI
j3:
	iA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < uv {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = uv + 1
kL:
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if dd != 0 {
		goto kM
	}
	iB = 0
d9:
	de = iA
	df = iB
	uy = ax
	goto j4
kM:
	uw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < uw {
		iB = dd
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = uw + 1
	iB = dd
	goto d9
aZ:
	d = iE
	e = bZ
	f = bY
	goto a
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	vg = m.G1
	JE = m.G25
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	JG = m.Env.PyErr_Format(m, JF, vg+60307, b+48)
	a = m.M
	vh = vg + 967
	goto hw
hs:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	dl = vk
	goto bu
ht:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	vl = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	JL = m.G20
	if vl == JL {
		goto kN
	}
	JM = m.G21
	if vl != JM {
		goto kO
	}
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	vm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < vm {
		vn = 0
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = vm + 1
	vn = 0
kP:
	i1 = 0
	ad = b0
	wU = vn
	goto bq
kO:
	eZ = m.Env.PyObject_GetIter(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	JN = m.G1
	if eZ == 0 {
		ae = dk
		af = br
		ag = JN + 967
		goto f
	}
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(JP)+112))
	if vo != 0 {
		i1 = vo
		ad = eZ
		wU = -1
		goto bq
	}
	ae = dk
	af = br
	ag = JO + 967
	goto f
ea:
	if vT == 0 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	vU = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < vU {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = vU + 1
kQ:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e2
	vV = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[57])))
	Ke = m.Env.PyObject_VectorcallMethod(m, Kd, b+64, int32(-2147483647), iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Ke
	Fn9145(m, e2)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e3 != 0 {
		goto kR
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = 1676
	l = iR
	n = vV + 967
	goto b
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	Kc = m.G1
	vS = 0
	h = l0
	i = l1
	g = b
	j = vS
	k = 1670
	l = vS
	n = Kc + 967
	goto b
eY:
	JY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	JZ = m.G43
	if JY == JZ {
		goto kS
	}
	vK = b + 64 | 4
	dn = aS
	iQ = 0
	vL = -2147483641
kT:
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iQ
	J2 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J4
	LH = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = LH
	vM = 0
	J5 = Fn9203(m, dn, vK, vL, vM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J5
	Fn9145(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = vM
	vN = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < vN {
		goto eb
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = vO
	if vO != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
eb:
	J6 = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if vP != 0 {
		goto kU
	}
	o = l0
	p = l1
	q = b
	r = vE
	s = J6 + 967
	goto c
kS:
	iO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	vG = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < vG {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = vG + 1
kV:
	vH = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < vH {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = vH + 1
kW:
	vI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vI {
		goto ec
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vJ
	if vJ != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ec:
	vK = b + 64
	dn = iO
	iQ = iP
	vL = 8
	goto kT
kU:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = vP
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(c)+128))
	J7 = m.G31
	if do == J7 {
		goto ed
	}
	J8 = m.G30
	if do == J8 {
		goto ed
	}
	J9 = m.G5
	if do != J9 {
		goto kX
	}
ed:
	Ka = m.G31
	vT = base.B2i32(do == Ka)
	goto ea
kX:
	Kb = m.G1
	vQ = 0
	vR = m.Env.PyObject_IsTrue(m, do)
	a = m.M
	if vQ <= vR {
		vT = vR
		goto ea
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = 1675
	l = vQ
	n = Kb + 967
	goto b
kR:
	vW = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < vW {
		goto ee
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = vX
	if vX != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ee:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iS
	vY = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[32])))
	aT = Fn9197(m, Kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	e4 = 1679
	if aT == 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = e4
		l = iS
		n = vY + 967
		goto b
	}
	Kg = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[58])))
	Kh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(Kh)+72))
	if v0 == 0 {
		goto kY
	}
	Ki = m.T0[v0].(func(*base.Module, int32, int32) int32)(m, aT, vZ)
	a = m.M
	ab = Ki
kZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	Kk = m.G1
	if ab != 0 {
		goto k0
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = e4
	l = iS
	n = Kk + 967
	goto b
kY:
	Kj = m.Env.PyObject_GetAttr(m, aT, vZ)
	a = m.M
	ab = Kj
	goto kZ
k0:
	v1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < v1 {
		goto ef
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = v2
	if v2 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Kl = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Km = m.G43
	if Kl == Km {
		goto k1
	}
	v7 = b + 68
	dp = ab
	iU = 0
	v8 = -2147483647
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iU
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ko
	Kp = Fn9203(m, dp, v7, v8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Kp
	Fn9145(m, iU)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < v9 {
		goto eg
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = wa
	if wa != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
eg:
	wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wb
	Kq = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if wc != 0 {
		goto k3
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = e4
	l = wb
	n = Kq + 967
	goto b
k1:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	v3 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < v3 {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = v3 + 1
k4:
	v4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < v4 {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = v4 + 1
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e5
	v5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < v5 {
		goto eh
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = v6
	if v6 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
eh:
	v7 = b + 64
	dp = e5
	iU = iT
	v8 = 2
	goto k2
k3:
	wd = Fn9534(m, l0, wc, b+172)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	we = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < we {
		goto ei
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = wf
	if wf != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
ei:
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wg
	Kr = m.G1
	if wd == 1 {
		goto k6
	}
	if wd != 0 {
		h = l0
		i = l1
		g = b
		j = 0
		k = e4
		l = wg
		n = Kr + 967
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	wh = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < wh {
		goto ej
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = wi
	if wi != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto ab
k6:
	Fn9231(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	fA = b
	goto E
eP:
	Kv = m.Env.PyObject_GetAttr(m, iX, wj)
	a = m.M
	aA = Kv
	goto eQ
eR:
	Kx = m.G31
	if aA == Kx {
		goto ek
	}
	Ky = m.G30
	if aA == Ky {
		goto ek
	}
	Kz = m.G5
	if aA != Kz {
		goto k7
	}
ek:
	KA = m.G31
	e6 = aA
	wo = base.B2i32(aA != KA)
k8:
	wp = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < wp {
		goto el
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = wq
	if wq != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if wo != 0 {
		goto em
	}
	wr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wr
	ws = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[6])))
	iY = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[37])))
	KE = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	dq = m.Env.X_PyDict_GetItem_KnownHash(m, KD, iY, KE)
	a = m.M
	if dq == wr {
		goto k9
	}
	wt = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < wt {
		aB = dq
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = wt + 1
	aB = dq
en:
	KK = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[60])))
	KL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(KL)+72))
	if wx == 0 {
		goto la
	}
	KM = m.T0[wx].(func(*base.Module, int32, int32) int32)(m, aB, ww)
	a = m.M
	ac = KM
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	KO = m.G1
	wy = 1682
	if ac != 0 {
		goto lc
	}
	h = l0
	i = l1
	g = b
	j = aB
	k = wy
	l = 0
	n = KO + 967
	goto b
k7:
	KB = m.G1
	wm = 0
	wn = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if !(wm <= wn) {
		h = l0
		i = l1
		g = b
		j = 0
		k = wl
		l = wm
		n = KB + 967
		goto b
	}
	KC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e6 = KC
	wo = base.B2i32(wn == 0)
	goto k8
em:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	wQ = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < wQ {
		wR = i0
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = wQ + 1
	KW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	wR = KW
ld:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = wR
	if fa == 0 {
		bw = l0
		b6 = b
		goto k
	}
	wS = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < wS {
		bw = l0
		b6 = b
		goto k
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = wT
	if wT != 0 {
		bw = l0
		b6 = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	bw = l0
	b6 = b
	goto k
k9:
	wu = m.Env.PyErr_Occurred(m)
	a = m.M
	if wu == 0 {
		goto eo
	}
	KF = m.G1
	KG = m.G11
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	KI = m.Env.PyErr_GivenExceptionMatches(m, wu, KH)
	a = m.M
	if KI != 0 {
		goto le
	}
	o = l0
	p = l1
	q = b
	r = 1682
	s = KF + 967
	goto c
eo:
	KJ = m.G1
	wv = Fn9213(m, iY)
	a = m.M
	if wv != 0 {
		aB = wv
		goto en
	}
	o = l0
	p = l1
	q = b
	r = 1682
	s = KJ + 967
	goto c
le:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eo
la:
	KN = m.Env.PyObject_GetAttr(m, aB, ww)
	a = m.M
	ac = KN
	goto lb
lc:
	wz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wz {
		goto ep
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wA
	if wA != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ep:
	KP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	KQ = m.G43
	if KP == KQ {
		goto lf
	}
	wF = b + 68
	b2 = 0
	wG = ac
	wH = -2147483646
lg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	KR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = KR
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KT
	wI = 0
	KU = Fn9203(m, wG, wF, wH, wI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = KU
	if b2 == wI {
		goto bg
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < wJ {
		goto bg
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = wK
	if wK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bg:
	wL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wL
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wM = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < wM {
		goto eq
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = wN
	if wN != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	KV = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e9 != 0 {
		goto lh
	}
	h = l0
	i = l1
	g = b
	j = 0
	k = wy
	l = wL
	n = KV + 967
	goto b
lf:
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	wB = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < wB {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = wB + 1
li:
	wC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < wC {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = wC + 1
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	wD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wD {
		goto er
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wE
	if wE != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
er:
	wF = b + 64
	b2 = e7
	wG = e8
	wH = 3
	goto lg
lh:
	wO = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wO {
		goto es
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wP
	if wP != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
es:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto em
bh:
	w0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < w0 {
		goto et
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = w1
	if w1 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
et:
	K7 = m.G1
	dr = m.Env.PyObject_Repr(m, bq)
	a = m.M
	if dr != 0 {
		goto lk
	}
	w2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w2
	K8 = m.G1
	ae = w2
	af = br
	ag = K8 + 967
	goto f
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wV
	goto bh
eL:
	i6 = m.T0[i1].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	if i6 != 0 {
		xc = i6
		xd = bs
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i6
	wZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wZ == 0 {
		goto bh
	}
	K3 = m.G1
	K4 = m.G22
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	K6 = Fn9243(m, wZ, K5)
	a = m.M
	if K6 != 0 {
		goto ll
	}
	fc = br
	fd = K3 + 967
	goto aa
bs:
	*(*int32)(unsafe.Add(a, uint32(i4))) = wY + 1
	i5 = i4
	goto bt
eM:
	K2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if K2 <= bs {
		goto br
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ad+16+bs<<2)))
	wX = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < wX {
		i5 = i3
		goto bt
	}
	i4 = i3
	wY = wX
	goto bs
ll:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
lk:
	K9 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[21])))
	La = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	Lb = m.G17
	if La != Lb {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = dr
ln:
	w3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < w3 {
		goto eu
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = w4
	if w4 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eu:
	w5 = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[62])))
	b3 = m.Env.PyUnicode_Concat(m, Ld, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	dt = 1654
	if b3 != 0 {
		goto lo
	}
	fc = dt
	fd = w5 + 967
	goto aa
lm:
	i7 = Fn9546(m, dr, K9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i7
	Lc = m.G1
	if i7 != 0 {
		ds = i7
		goto ln
	}
	fc = br
	fd = Lc + 967
	goto aa
lo:
	w6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < w6 {
		goto ev
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = w7
	if w7 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ev:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	Le = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Le
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	Lf = m.G67
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	du = Fn9203(m, Lg, b+68, -2147483647, fb)
	a = m.M
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9145(m, Lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	w8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < w8 {
		goto ew
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = w9
	if w9 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Li = m.G1
	if du == 0 {
		ae = fb
		af = dt
		ag = Li + 967
		goto f
	}
	b4 = 0
	Fn9242(m, du, b4, b4, b4)
	a = m.M
	Lj = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(du)))
	if !(xa <= 1073741823) {
		ae = b4
		af = dt
		ag = Lj + 967
		goto f
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = xb
	Lk = m.G1
	if xb != 0 {
		ae = b4
		af = dt
		ag = Lk + 967
		goto f
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	Ll = m.G1
	ae = b4
	af = dt
	ag = Ll + 967
	goto f
eF:
	i9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < xH {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = xH + 1
lp:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if dv != 0 {
		goto lq
	}
	ja = 0
ex:
	aF = ja
	aG = i9
	jb = aE
	goto eG
lq:
	xI = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < xI {
		ja = dv
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = xI + 1
	ja = dv
	goto ex
lr:
	ye = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	fr = *(*int32)(unsafe.Add(a, uint32(ye)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = jb
	yf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yf
	if fr == yf {
		goto bi
	}
	yg = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < yg {
		goto bi
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = yh
	if yh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bi:
	if aG == 0 {
		goto bj
	}
	yi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < yi {
		goto bj
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = yj
	if yj != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	if aF == 0 {
		goto bk
	}
	yk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < yk {
		goto bk
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = yl
	if yl != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bk:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fs == 0 {
		goto bl
	}
	ym = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ym {
		goto bl
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = yn
	if yn != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bl:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = yo
	ft = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ft == yo {
		goto bm
	}
	yp = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < yp {
		goto bm
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = yq
	if yq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bm:
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = yr
	fu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fu == yr {
		goto bn
	}
	ys = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ys {
		goto bn
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = yt
	if yt != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bn:
	yu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = yu
	LC = m.G1
	h = l0
	i = aU
	g = b
	j = aH
	k = 1661
	l = yu
	n = LC + 967
	goto b
eI:
	xM = 0
	jd = xM
	xN = xM
ls:
	Lu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	je = *(*int32)(unsafe.Add(a, uint32(Lu+jd)))
	xO = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < xO {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = xO + 1
lt:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = je
	xP = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < xP {
		goto ey
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = xQ
	if xQ != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
ey:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	xR = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < xR {
		xS = fk
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = xR + 1
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xS = Lv
lu:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xS
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[56])))
	fl = m.Env.PyObject_VectorcallMethod(m, Lx, b+64, int32(-2147483647), jg)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fm == jg {
		goto bo
	}
	xT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < xT {
		goto bo
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = xU
	if xU != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bo:
	xV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xV
	if fl == xV {
		goto lr
	}
	xW = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < xW {
		goto ez
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = xX
	if xX != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ez:
	xY = xN + 1
	Ly = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if xY < Ly {
		jd = jd + 4
		xN = xY
		goto ls
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(aH)))
	xZ = 0
	jh = Lz
	goto eJ
}
func Fn12675(m *base.Module, l0 int32) int32 {
	a := m.M
	var vA, p, vB, hi, vC, vD, vE, hj, hk, eF, fg, hl, hm, hn, ho, hp int32
	var hq, fh, vF, vG, vH, vI, fi, hr, fj, hs, vJ, ht, fk, vK, hu, vL int32
	var hv, hw, hx, hy, hz, hA, hB, fl, U, cN, hC, hD, fm, vM, vN, ca int32
	var eG, bH, vO, vP, hE, hF, vQ, hG, hH, fn, cO, vR, vS, fo, eH, fp int32
	var fq, eI, eJ, fr, fs, eK, ft, vT, vU, hI, hJ, eL, vV, eM, hK, hL int32
	var vW, hM, hN, fu, eN, hO, vX, hP, hQ, fv, fw, hR, hS, hT, hU, hV int32
	var fx, fy, vY, vZ, v0, hW, aq, v1, hX, v2, hY, cb, v3, hZ, v4, h0 int32
	var v5, h1, v6, h2, v7, h3, v8, v9, h4, cP, h5, h6, h7, h8, wa, wb int32
	var fz, wc, wd, we, h9, ia, ib, ic, id, ie, ig, wf, wg, ih, wh, cQ int32
	var cR, ii, ij, ik, il, im, wi, in, wj, wk, wl, wm, wn, fA, wo, wp int32
	var wq, wr, fB, ws, wt, io, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD int32
	var wE, wF, R, cS, wG, wH, cc, ip, wI, wJ, wK, iq, ir, cT, wL, wM int32
	var cd, is, wN, wO, wP, it, iu, cU, wQ, wR, ce, iv, wS, wT, wU, iw int32
	var ix, cV, wV, wW, cf, iy, wX, wY, wZ, iz, iA, cW, w0, w1, cg, iB int32
	var w2, w3, w4, iC, iD, cX, w5, w6, ch, iE, w7, w8, w9, iF, iG, cY int32
	var xa, xb, ci, iH, xc, xd, xe, iI, iJ, cZ, xf, xg, cj, iK, xh, xi int32
	var xj, iL, iM, c0, xk, xl, ck, iN, xm, xn, xo, iO, iP, c1, xp, xq int32
	var cl, iQ, xr, xs, xt, iR, iS, c2, xu, xv, cm, iT, xw, xx, xy, iU int32
	var iV, cn, xz, xA, co, iW, xB, xC, xD, iX, iY, fC, xE, xF, iZ, xG int32
	var bI, i0, xH, i1, cp, i2, xI, xJ, xK, i3, i4, i5, i6, i7, fD, xL int32
	var xM, i8, xN, bJ, i9, xO, ja, cq, jb, xP, xQ, xR, jc, jd, je, jf int32
	var fE, xS, xT, jg, xU, bK, jh, xV, ji, cr, jj, xW, xX, xY, jk, jl int32
	var jm, jn, fF, xZ, x0, jo, x1, bL, jp, x2, jq, cs, jr, x3, x4, x5 int32
	var js, jt, ju, jv, fG, x6, x7, jw, x8, bM, jx, x9, jy, ct, jz, ya int32
	var yb, yc, jA, jB, jC, jD, fH, yd, ye, jE, yf, bN, jF, yg, jG, cu int32
	var jH, yh, yi, yj, jI, jJ, jK, jL, fI, yk, yl, jM, ym, bO, jN, yn int32
	var jO, cv, jP, yo, yp, yq, jQ, jR, jS, jT, fJ, yr, ys, jU, yt, bP int32
	var jV, yu, jW, cw, jX, yv, yw, yx, jY, jZ, j0, j1, fK, yy, yz, j2 int32
	var yA, bQ, j3, yB, j4, cx, j5, yC, yD, yE, j6, j7, j8, j9, fL, yF int32
	var yG, ka, yH, bR, kb, yI, kc, cy, kd, yJ, yK, yL, ke, kf, kg, kh int32
	var fM, yM, yN, ki, yO, bS, kj, yP, kk, cz, kl, yQ, yR, yS, km, kn int32
	var ko, kp, fN, yT, yU, yV, yW, yX, yY, aG, yZ, kq, y0, kr, y1, y2 int32
	var bT, ks, kt, ku, y3, y4, kv, kw, kx, ky, y5, y6, eO, y7, y8, c3 int32
	var fO, kz, kA, fP, c4, y9, za, zb, zc, bU, zd, kB, ze, zf, zg, kC int32
	var kD, eP, c5, zh, zi, zj, zk, bV, zl, kE, zm, zn, zo, kF, kG, zp int32
	var zq, aH, zr, kH, zs, kI, zt, zu, bW, kJ, kK, kL, fQ, E, kM, kN int32
	var kO, u, kP, kQ, w, c6, fR, kR, zv, zw, c, ad, ae, af, ag, kS int32
	var kT, zx, zy, kU, kV, fS, x, fT, c7, zz, zA, zB, zC, ah, zD, zE int32
	var zF, fU, kW, zG, zH, zI, kX, zJ, zK, kY, kZ, k0, k1, fV, c8, zL int32
	var zM, zN, zO, ar, zP, zQ, zR, zS, zT, k2, zU, zV, k3, k4, k5, k6 int32
	var fW, c9, zW, zX, zY, zZ, aI, z0, z1, z2, z3, k7, z4, z5, k8, k9 int32
	var la, lb, fX, da, z6, z7, z8, z9, aJ, Aa, Ab, Ac, Ad, lc, Ae, Af int32
	var ld, le, lf, lg, fY, db, Ag, Ah, Ai, Aj, aK, Ak, Al, Am, An, lh int32
	var Ao, Ap, li, lj, lk, ll, fZ, dc, Aq, Ar, As, At, aL, Au, Av, Aw int32
	var Ax, lm, Ay, Az, ln, lo, lp, lq, f0, dd, AA, AB, AC, AD, aM, AE int32
	var AF, AG, AH, lr, AI, AJ, ls, lt, lu, lv, f1, de, AK, AL, AM, AN int32
	var as, AO, AP, f2, lw, AQ, AR, AS, lx, AT, AU, ly, lz, lA, lB, f3 int32
	var df, AV, AW, AX, AY, at, AZ, A0, f4, lC, A1, A2, A3, lD, A4, A5 int32
	var lE, lF, lG, lH, lI, dg, A6, A7, A8, A9, au, Ba, Bb, f5, lJ, Bc int32
	var Bd, Be, lK, Bf, Bg, lL, lM, lN, lO, f6, dh, Bh, Bi, Bj, Bk, aN int32
	var Bl, Bm, Bn, Bo, lP, Bp, Bq, lQ, lR, lS, lT, F, lU, lV, Br, Bs int32
	var Bt, Bu, lW, Bv, Bw, Bx, By, lX, Bz, BA, BB, BC, lY, BD, BE, BF int32
	var BG, lZ, BH, BI, BJ, BK, f7, di, BL, BM, BN, BO, ai, BP, BQ, f8 int32
	var l1, dj, BR, BS, BT, l2, BU, BV, l3, l4, l5, l6, D, l7, l8, BW int32
	var BX, BY, BZ, l9, ma, B0, B1, B2, mb, B3, B4, B5, B6, mc, B7, B8 int32
	var B9, Ca, md, Cb, Cc, Cd, Ce, me, Cf, Cg, Ch, Ci, mf, Cj, Ck, Cl int32
	var Cm, f9, dk, Cn, Co, Cp, Cq, aj, Cr, Cs, ga, mg, dl, Ct, Cu, Cv int32
	var mh, Cw, Cx, mi, mj, mk, ml, mm, dm, Cy, Cz, CA, CB, aO, CC, CD int32
	var CE, CF, mn, CG, CH, mo, mp, mq, mr, gb, dn, CI, CJ, CK, CL, aP int32
	var CM, CN, CO, CP, ms, CQ, CR, mt, mu, mv, mw, gc, do, CS, CT, CU int32
	var CV, aQ, CW, CX, CY, CZ, mx, C0, C1, my, mz, mA, mB, gd, dp, C2 int32
	var C3, C4, C5, aR, C6, C7, C8, C9, mC, Da, Db, mD, mE, mF, mG, ge int32
	var dq, Dc, Dd, De, Df, av, Dg, Dh, Di, Dj, Dk, mH, Dl, Dm, mI, mJ int32
	var mK, mL, Dn, Do, aS, Dp, mM, mN, mO, mP, Dq, Dr, Ds, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, Dt, Du, aT, Dv, mY, Dw, mZ, Dx, Dy, bX, eQ int32
	var m0, m1, m2, gf, G, m3, m4, m5, q, m6, m7, r, gg, dr, m8, m9 int32
	var na, Dz, b, gh, nb, DA, DB, nc, nd, ne, s, gi, DC, DD, nf, ng int32
	var nh, DE, DF, ni, nj, gj, ds, DG, DH, DI, DJ, ak, nk, DK, DL, DM int32
	var gk, nl, DN, DO, DP, nm, DQ, DR, nn, no, np, nq, gl, dt, DS, DT int32
	var DU, DV, aU, nr, DW, DX, DY, DZ, ns, D0, D1, nt, nu, nv, nw, gm int32
	var du, D2, D3, D4, D5, aV, nx, D6, D7, D8, D9, ny, Ea, Eb, nz, nA int32
	var nB, nC, gn, dv, Ec, Ed, Ee, Ef, aW, nD, Eg, Eh, Ei, Ej, nE, Ek int32
	var El, nF, nG, nH, nI, gp, dw, Em, En, Eo, Ep, aX, nJ, Eq, Er, Es int32
	var Et, nK, Eu, Ev, nL, nM, nN, nO, gq, dx, Ew, Ex, Ey, Ez, aY, nP int32
	var EA, EB, EC, ED, nQ, EE, EF, nR, nS, nT, nU, gr, dy, EG, EH, EI int32
	var EJ, aZ, nV, EK, EL, EM, EN, nW, EO, EP, nX, nY, nZ, n0, gs, dz int32
	var EQ, ER, ES, ET, a0, n1, EU, EV, EW, EX, n2, EY, EZ, n3, n4, n5 int32
	var n6, gt, dA, E0, E1, E2, E3, a1, n7, E4, E5, E6, E7, n8, E8, E9 int32
	var n9, oa, ob, oc, gu, dB, Fa, Fb, Fc, Fd, a2, od, Fe, Ff, Fg, Fh int32
	var oe, Fi, Fj, of, og, oh, oi, gv, dC, Fk, Fl, Fm, Fn, a3, oj, Fo int32
	var Fp, Fq, Fr, ok, Fs, Ft, ol, om, on, oo, gw, dD, Fu, Fv, Fw, Fx int32
	var Y, op, Fy, eR, Fz, FA, oq, FB, FC, a4, FD, or, FE, os, FF, FG int32
	var gx, ot, ou, FH, FI, FJ, FK, FL, ov, FM, FN, ow, ox, oy, oz, gy int32
	var dE, FO, FP, FQ, FR, aw, oA, FS, FT, gz, oB, FU, FV, FW, oC, FX int32
	var FY, oD, oE, oF, oG, gA, dF, FZ, F0, F1, F2, a5, oH, F3, F4, F5 int32
	var F6, oI, F7, F8, oJ, oK, oL, oM, gB, dG, F9, Ga, Gb, Gc, a6, oN int32
	var Gd, Ge, Gf, Gg, oO, Gh, Gi, oP, oQ, oR, oS, Gj, Gk, a7, Gl, oT int32
	var oU, oV, oW, Gm, Gn, Go, oX, oY, oZ, o0, o1, o2, o3, o4, Gp, Gq int32
	var a8, Gr, o5, Gs, o6, Gt, Gu, ax, gC, o7, o8, o9, eS, Gv, Gw, a9 int32
	var Gx, pa, Gy, pb, Gz, GA, bY, pc, pd, H, pe, pf, pg, ph, pi, pj int32
	var t, pk, pl, pm, cA, v, pn, po, pp, gD, pq, pr, GB, d, ps, GC int32
	var GD, pt, pu, pv, z, gE, dH, GE, GF, GG, GH, al, GI, GJ, GK, gF int32
	var pw, GL, GM, GN, px, GO, GP, py, pz, pA, pB, gG, dI, GQ, GR, GS int32
	var GT, ba, GU, GV, GW, GX, pC, GY, GZ, pD, pE, pF, pG, gH, dJ, G4 int32
	var Ha, Hb, Hc, bb, Hd, He, Hf, Hg, pH, Hh, Hi, pI, pJ, pK, pL, gI int32
	var dK, Hj, Hk, Hl, Hm, bc, Hn, Ho, Hp, Hq, pM, Hr, Hs, pN, pO, pP int32
	var pQ, gJ, dL, Ht, Hu, Hv, Hw, bd, Hx, Hy, Hz, HA, pR, HB, HC, pS int32
	var pT, pU, pV, gK, dM, HD, HE, HF, HG, be, HH, HI, HJ, HK, pW, HL int32
	var HM, pX, pY, pZ, p0, gL, dN, HN, HO, HP, HQ, bf, HR, HS, HT, HU int32
	var p1, HV, HW, p2, p3, p4, p5, gM, dO, HX, HY, HZ, H0, bg, H1, H2 int32
	var H3, H4, p6, H5, H6, p7, p8, p9, qa, gN, dP, H7, H8, H9, Ia, bh int32
	var Ib, Ic, Id, Ie, qb, If, Ig, qc, qd, qe, qf, gO, dQ, Ih, Ii, Ij int32
	var Ik, bi, Il, Im, In, Io, qg, Ip, Iq, qh, qi, qj, qk, gP, dR, Ir int32
	var Is, It, Iu, bj, ql, Iv, Iw, Ix, Iy, qm, Iz, IA, qn, qo, qp, qq int32
	var gQ, dS, IB, IC, ID, IE, bk, IF, IG, IH, II, qr, IJ, IK, qs, qt int32
	var qu, qv, gR, dT, IL, IM, IN, IO, Z, IP, dU, IQ, IR, qw, IS, IT int32
	var bl, IU, qx, IV, qy, IW, IX, gS, qz, qA, IY, IZ, I0, I1, I2, qB int32
	var I3, I4, qC, qD, qE, qF, gT, dV, I5, I6, I7, I8, bm, I9, Ja, Jb int32
	var Jc, qG, Jd, Je, qH, qI, qJ, qK, gU, dW, Jf, Jg, Jh, Ji, ay, Jj int32
	var Jk, gV, qL, Jl, Jm, Jn, qM, Jo, Jp, qN, qO, qP, qQ, gW, dX, Jq int32
	var Jr, Js, Jt, az, Ju, Jv, gX, qR, Jw, Jx, Jy, qS, Jz, JA, qT, qU int32
	var qV, qW, gY, dY, JB, JC, JD, JE, bn, JF, JG, JH, JI, qX, JJ, JK int32
	var qY, qZ, q0, q1, JL, JM, bo, JN, q2, q3, q4, q5, JO, JP, JQ, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, JR, JS, bp, JT, re, JU, rf, JV, JW int32
	var bZ, rg, rh, I, ri, rj, rk, rl, eT, S, gZ, rm, rn, aa, ro, rp int32
	var rq, JX, V, rr, JY, JZ, rs, rt, g0, dZ, J0, J1, J2, J3, bq, J4 int32
	var J5, J6, J7, ru, J8, J9, rv, rw, rx, ry, Ka, Kb, b0, Kc, rz, rA int32
	var Kd, Ke, Kf, rB, rC, rD, rE, rF, rG, rH, rI, rJ, eU, Kg, rK, Kh int32
	var Ki, T, rL, d0, g1, Kj, Kk, Kl, Km, br, Kn, Ko, Kp, Kq, rM, Kr int32
	var Ks, rN, rO, rP, rQ, rR, eV, d1, Kt, Ku, Kv, Kw, bs, Kx, Ky, Kz int32
	var KA, rS, KB, KC, rT, rU, rV, rW, rX, KD, KE, rY, KF, b1, KG, rZ int32
	var r0, KH, KI, KJ, r1, r2, r3, r4, r5, eW, KK, r6, KL, KM, y, r7 int32
	var d2, g2, KN, KO, KP, KQ, bt, KR, KS, KT, KU, r8, KV, KW, r9, sa int32
	var sb, sc, d3, eX, d4, KX, KY, KZ, K0, W, K1, d5, K2, K3, sd, K4 int32
	var K5, bu, K6, se, K7, sf, K8, K9, g3, sg, sh, La, Lb, Lc, Ld, Le int32
	var si, Lf, Lg, sj, sk, sl, sm, sn, eY, d6, Lh, Li, Lj, Lk, bv, Ll int32
	var Lm, Ln, Lo, so, Lp, Lq, sp, sq, sr, ss, st, eZ, d7, Lr, Ls, Lt int32
	var Lu, bw, Lv, Lw, Lx, Ly, su, Lz, LA, sv, sw, sx, sy, sz, e0, d8 int32
	var LB, LC, LD, LE, bx, LF, LG, LH, LI, sA, LJ, LK, sB, sC, sD, sE int32
	var sF, e1, d9, LL, LM, LN, LO, by, LP, LQ, LR, LS, sG, LT, LU, sH int32
	var sI, sJ, sK, sL, LV, LW, sM, LX, b2, LY, sN, sO, LZ, L0, L3, sP int32
	var sQ, sR, sS, e2, ea, L5, L7, Ma, Mb, b3, Mc, sT, Md, Me, Mf, sU int32
	var sV, Mg, Mh, bz, Mi, sW, Mj, sX, Mk, Ml, b4, sY, sZ, J, s0, s1 int32
	var s2, s3, ab, s4, s5, s6, s7, ac, s8, g4, s9, Mm, Mn, X, ta, Mo int32
	var Mp, tb, tc, td, Mq, Mr, b5, te, Ms, Mt, Mu, tf, Mv, Mw, tg, th int32
	var ti, tj, Mx, My, b6, e3, Mz, tk, tl, MA, MB, MC, tm, tn, to, tp int32
	var tq, tr, ts, tt, MD, ME, cB, tu, tv, MF, MG, MH, tw, tx, MI, MJ int32
	var cC, ty, tz, MK, ML, MM, tA, tB, MN, MO, cD, tC, tD, MP, MQ, MR int32
	var tE, tF, cE, tG, tH, MS, MT, MU, tI, tJ, e4, e5, e6, e7, tK, aA int32
	var aB, aC, cF, cG, tL, tM, tN, g5, g6, g7, tO, tP, tQ, tR, tS, tT int32
	var tU, tV, g8, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8 int32
	var t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, g9, ha, hb, hc, uk int32
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA int32
	var uB, am, an, bA, bB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int32
	var uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2 int32
	var u3, u4, aD, aE, aF, u5, bC, bD, bE, bF, bG, u6, ao, ap, A, B int32
	var C, hd, K, L, N, O, P, Q, u7, u8, u9, va, vb, vc, cH, cI int32
	var cJ, cK, cL, cM, vd, f, e, g, h, i, j, k, l, ve, vf, e8 int32
	var e9, fa, fb, fc, fd, fe, vg, vh, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, vi, vj, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var vk, vl, ex, ey, ez, eA, eB, eC, eD, eE, vm, vn, b7, b8, b9, vo int32
	var vp, vq, vr, vs, MV, MW, MX, he, hf, vt, vu, n, o, MY, vv, MZ int32
	var M0, hg, vw, ff, M1, vx, vy, M2, M3, M4, M5, M6, M7, vz, hh int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vJ, zd, zl, zD, zE, zP, zQ, z0, Aa, Ak, Au, AE, AO, AZ, Ba, Bl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BP, Cr, CC, CM, CW, C6, Dg, Dh, Dp, DK, DL, DW, D6, Eg, Eq, EA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EK, EU, E4, Fe, Fo, Fy, FS, F3, Gd, Gl, GI, GJ, GU, Hd, Hn, Hx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HH, HR, H1, Ib, Il, Iv, IF, IP, I9, Jj, Ju, JF, JN, J4, Kc, Kn
	_, _, _, _, _, _, _, _, _, _, _ = Kx, KG, KR, K1, Ll, Lv, LF, LP, LY, Mc, Mz
	vA = m.G0
	p = vA - 256
	m.G0 = p
	vB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[63])))
	if hi == 0 {
		goto cO
	}
	if hi != l0 {
		goto cP
	}
	hh = 0
B:
	m.G0 = p + 256
	return hh
cO:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hj {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hj + 1
cQ:
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[63]))) = l0
	eF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[64]))) = eF
	fg = 0
	if eF != 0 {
		goto cR
	}
	n = fg
	o = 1
b:
	MY = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[63])))
	if vv == 0 {
		goto cS
	}
	MZ = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[64])))
	if n^1|base.B2i32(M0 == 0) != 0 {
		ff = vv
		goto cT
	}
	hg = m.G1
	Fn12702(m, hg+20988, o, hg+903)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[63])))
	if vw == 0 {
		goto k
	}
	ff = vw
cT:
	M1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[63]))) = 0
	vx = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < vx {
		goto k
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = vy
	if vy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
k:
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[63])))
	if M7 != 0 {
		goto cU
	}
	vz = -1
cV:
	hh = vz
	goto B
cP:
	vC = m.G1
	vD = m.G6
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+119335)
	a = m.M
	hh = -1
	goto B
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hl {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hl + 1
cW:
	hm = m.G1
	hn = m.Env.PyImport_AddModuleRef(m, hm+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[65]))) = hn
	if hn == 0 {
		n = fg
		o = 1
		goto b
	}
	ho = m.G1
	hp = m.Env.PyImport_AddModuleRef(m, ho+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[66]))) = hp
	if hp == 0 {
		n = fg
		o = 1
		goto b
	}
	hq = 0
	fh = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[63])))
	vG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[65])))
	vH = m.Env.PyObject_SetAttrString(m, vF, fh+106005, vG)
	a = m.M
	if !(hq <= vH) {
		n = hq
		o = 1
		goto b
	}
	vI = m.G7
	fi = *(*int32)(unsafe.Add(a, uint32(vI)))
	if fi&-65536 == 51314688 {
		goto cX
	}
	hr = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(fi) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(fi)>>(uint(hr)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	fj = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = fj + 20993
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fj + 61814
	hs = p + 48
	vJ = m.Env.PyOS_snprintf(m, hs, int32(200), fj+92658, p+hr)
	a = m.M
	ht = 1
	fk = 0
	vK = m.Env.PyErr_WarnEx(m, fk, hs, ht)
	a = m.M
	if vK < fk {
		n = fk
		o = ht
		goto b
	}
cX:
	hu = 0
	vL = m.G1
	hv = m.Env.PyTuple_New(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[67]))) = hv
	if hv == 0 {
		n = hu
		o = 1
		goto b
	}
	hw = 0
	hx = m.G1
	hy = m.Env.PyBytes_FromStringAndSize(m, hx+125401, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[68]))) = hy
	if hy == 0 {
		n = hw
		o = 1
		goto b
	}
	hz = 0
	hA = m.G1
	hB = m.Env.PyUnicode_FromStringAndSize(m, hA+125401, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[69]))) = hB
	if hB == 0 {
		n = hz
		o = 1
		goto b
	}
	fl = 0
	U = m.Env.PyBytes_FromStringAndSize(m, fl, int32(12906))
	a = m.M
	if U == fl {
		n = fl
		o = 1
		goto b
	}
	cN = U + 16
	hC = 0
	hD = hC
	fm = hC
cY:
	vM = m.G1
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(vM+580992+fm))))
	ca = hD
	eG = vN | 65280
	bH = fm + 1
cZ:
	if eG&1 == 0 {
		goto c0
	}
	vO = m.G1
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(vO+580992+bH))))
	*(*uint8)(unsafe.Add(a, uint32(cN+ca))) = uint8(vP)
	hE = 1
	eI = ca + hE
	eJ = bH + hE
c1:
	if 12906 <= uint32(eI) {
		goto c2
	}
	if eG&512 == 0 {
		hD = eI
		fm = eJ
		goto cY
	}
	ca = eI
	eG = int32(uint32(eG) >> 1)
	bH = eJ
	goto cZ
c2:
	if eJ != 7600 {
		goto c3
	}
	fr = 0
	fs = fr
	eK = fr
	ft = fr
c4:
	vT = m.G1
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(vT+578912+eK))))
	hI = vU & 1023
	hJ = 0
	eL = m.Env.PyUnicode_DecodeUTF8(m, cN+fs, hI, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = eL
	if eL == hJ {
		eM = eL
		goto C
	}
	if uint32(ft) < 62 {
		eM = eL
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(p)+48))
	eM = vV
C:
	if eM != 0 {
		goto c5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hK {
		goto D
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hL
	if hL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	n = 0
	o = 1
	goto b
c0:
	hF = bH + 2
	vQ = m.G1
	hG = vQ + 580992 + bH
	hH = int32(*(*int8)(unsafe.Add(a, uint32(hG))))
	fn = hH & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(hG+1))))
	if hH <= -1 {
		goto c6
	}
	fo = hF
	eH = cO
	fp = fn
E:
	fq = eH + 3
	if fq == 0 {
		goto c7
	}
	base.MemoryCopy(m, cN+ca, cN+(ca-(fp+eH))+-3, fq)
c7:
	eI = fq + ca
	eJ = fo
	goto c1
c6:
	if !(base.I32_extend8_s(cO) < 0) {
		fo = hF
		eH = cO & 31
		fp = cO<<2&384 + fn
		goto E
	}
	vR = m.G1
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(vR+580992+bH+2))))
	fo = bH + 3
	eH = vS
	fp = cO<<7&16256 + fn
	goto E
c3:
	MV = m.G1
	MW = m.G6
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	m.Env.PyErr_SetString(m, MX, MV+90949)
	a = m.M
	he = 1
	hf = 0
	vt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < vt {
		n = hf
		o = he
		goto b
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = vu
	if vu != 0 {
		n = hf
		o = he
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = hf
	o = he
	goto b
c8:
	fu = hM
	eN = -228
c9:
	hO = m.G1
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(hO+580752+eN+228))))
	hP = vX & 511
	hQ = m.Env.PyBytes_FromStringAndSize(m, cN+fu, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO+1008980+eN+2480))) = hQ
	if hQ != 0 {
		goto da
	}
	fv = 1
	fw = 0
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hR {
		n = fw
		o = fv
		goto b
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hS
	if hS != 0 {
		n = fw
		o = fv
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = fw
	o = fv
	goto b
c5:
	vW = m.G1
	*(*int32)(unsafe.Add(a, uint32(vW+1008980+eK+420))) = eM
	hM = fs + hI
	hN = ft + 1
	if hN != 458 {
		fs = hM
		eK = eK + 4
		ft = hN
		goto c4
	}
	goto c8
db:
	hU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	fx = 420
dc:
	fy = 1
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY+1008980+fx)))
	v0 = m.Env.PyObject_Hash(m, vZ)
	a = m.M
	if v0 == -1 {
		goto dd
	}
	hW = fx + 4
	if hW == 2480 {
		goto de
	}
	fx = hW
	goto dc
da:
	hT = eN + 4
	if hT != 0 {
		fu = fu + hP
		eN = hT
		goto c9
	}
	goto db
de:
	aq = 0
	v1 = m.G1
	hX = m.Env.PyLong_FromLong(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[70]))) = hX
	if hX == aq {
		n = aq
		o = fy
		goto b
	}
	v2 = m.G1
	hY = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[71]))) = hY
	if hY == 0 {
		n = aq
		o = fy
		goto b
	}
	cb = 1
	v3 = m.G1
	hZ = m.Env.PyLong_FromLong(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[72]))) = hZ
	if hZ == 0 {
		n = aq
		o = cb
		goto b
	}
	v4 = m.G1
	h0 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[73]))) = h0
	if h0 == 0 {
		n = aq
		o = cb
		goto b
	}
	v5 = m.G1
	h1 = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[74]))) = h1
	if h1 == 0 {
		n = aq
		o = cb
		goto b
	}
	v6 = m.G1
	h2 = m.Env.PyLong_FromLong(m, int32(255))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[75]))) = h2
	if h2 == 0 {
		n = aq
		o = cb
		goto b
	}
	v7 = m.G1
	h3 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[76]))) = h3
	if h3 == 0 {
		n = aq
		o = cb
		goto b
	}
	v8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v8 != 0 {
		goto d
	}
	v9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = v9
	h4 = 1
	cP = m.Env.PyTuple_Pack(m, h4, p)
	a = m.M
	if cP == 0 {
		goto df
	}
	h5 = m.G1
	h6 = Fn12676(m, 0, h5+882336, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[77]))) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < h7 {
		fz = h6
		goto dg
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = h8
	if h8 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dh:
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[77])))
	fz = wb
dg:
	if fz != 0 {
		h9 = fz
		goto G
	}
df:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc == 0 {
		goto di
	}
	n = h4
	o = 1
	goto b
dd:
	n = 0
	o = fy
	goto b
d:
	vs = 1
	n = vs
	o = vs
	goto b
G:
	ia = m.G1
	ib = 0
	ic = Fn12676(m, h9, ia+882424, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[78]))) = ic
	if ic == ib {
		goto dj
	}
	id = m.G1
	ie = 0
	ig = Fn12676(m, ie, id+882444, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[79]))) = ig
	if ig != 0 {
		goto dk
	}
dj:
	wf = m.Env.PyErr_Occurred(m)
	a = m.M
	if wf != 0 {
		goto d
	}
dk:
	wg = m.Env.PyErr_Occurred(m)
	a = m.M
	if wg != 0 {
		goto d
	}
	ih = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ih == 0 {
		goto p
	}
	wh = m.G1
	cQ = m.Env.PyUnicode_FromStringAndSize(m, wh+114226, int32(9))
	a = m.M
	if cQ == 0 {
		goto p
	}
	cR = m.Env.PyObject_GetItem(m, ih, cQ)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ii {
		goto H
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ij
	if ij != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
H:
	if cR == 0 {
		goto p
	}
	ik = m.Env.PyObject_IsTrue(m, cR)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < il {
		goto I
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = im
	if im != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
I:
	if ik == -1 {
		goto p
	}
	wi = m.G1
	*(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[80]))) = ik
dl:
	wl = m.Env.PyErr_Occurred(m)
	a = m.M
	if wl != 0 {
		goto d
	}
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[81])))
	if wn == 0 {
		goto dm
	}
	fA = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[63])))
	wp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[82])))
	wq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[83])))
	wr = m.Env.PyObject_SetAttr(m, wo, wp, wq)
	a = m.M
	if wr < 0 {
		goto d
	}
dm:
	fB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fB == 0 {
		goto d
	}
	ws = m.G1
	wt = m.Env.PyDict_GetItemString(m, fB, ws+20993)
	a = m.M
	if wt != 0 {
		goto dn
	}
	io = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[63])))
	wv = m.Env.PyDict_SetItemString(m, fB, io+20993, wu)
	a = m.M
	if wv < 0 {
		goto d
	}
dn:
	ww = Fn12677(m)
	a = m.M
	if ww < 0 {
		goto d
	}
	wx = Fn12678(m)
	a = m.M
	if wx < 0 {
		goto d
	}
	wy = Fn12679(m)
	a = m.M
	if wy < 0 {
		goto d
	}
	wz = Fn12680(m)
	a = m.M
	if wz < 0 {
		goto d
	}
	wA = Fn12681(m)
	a = m.M
	if wA < 0 {
		goto d
	}
	wB = Fn12682(m)
	a = m.M
	if wB < 0 {
		goto d
	}
	wC = Fn12683(m)
	a = m.M
	if wC < 0 {
		goto d
	}
	wD = Fn12684(m)
	a = m.M
	if wD < 0 {
		goto d
	}
	wE = Fn12685(m)
	a = m.M
	if wE < 0 {
		goto d
	}
	wF = Fn12686(m)
	a = m.M
	if wF < 0 {
		goto d
	}
	R = 1
	cS = 0
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[84])))
	cc = Fn12687(m, wH, cS, cS, cS, cS)
	a = m.M
	if cc != 0 {
		goto do
	}
	n = R
	o = 3
	goto b
di:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[77])))
	h9 = we
	goto G
p:
	in = 1
	wj = m.G1
	*(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[80]))) = in
	wk = m.Env.PyErr_Occurred(m)
	a = m.M
	if wk == 0 {
		goto dl
	}
	n = in
	o = 1
	goto b
do:
	ip = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[64])))
	wJ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[84])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, cc)
	a = m.M
	if 0 <= wK {
		goto dp
	}
	A = 3
	B = cc
	C = cS
c:
	hd = 0
	K = A
	L = B
	N = C
	O = hd
	P = hd
	Q = hd
e:
	u7 = 0
	f = K
	e = L
	g = u7
	h = N
	i = u7
	j = O
	k = P
	l = Q
a:
	ve = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ve {
		goto J
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vf
	if vf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if h == 0 {
		eb = f
		ec = g
		ed = i
		ee = j
		ef = k
		eg = l
		goto q
	}
	e8 = f
	e9 = g
	fa = h
	fb = i
	fc = j
	fd = k
	fe = l
dq:
	vg = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vg {
		eb = e8
		ec = e9
		ed = fb
		ee = fc
		ef = fd
		eg = fe
		goto q
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = vh
	if vh != 0 {
		eb = e8
		ec = e9
		ed = fb
		ee = fc
		ef = fd
		eg = fe
		goto q
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	eb = e8
	ec = e9
	ed = fb
	ee = fc
	ef = fd
	eg = fe
q:
	if ee == 0 {
		en = eb
		eo = ec
		ep = ed
		eq = ef
		er = eg
		goto r
	}
	eh = eb
	ei = ec
	ej = ed
	ek = ee
	el = ef
	em = eg
K:
	vi = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < vi {
		en = eh
		eo = ei
		ep = ej
		eq = el
		er = em
		goto r
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = vj
	if vj != 0 {
		en = eh
		eo = ei
		ep = ej
		eq = el
		er = em
		goto r
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	en = eh
	eo = ei
	ep = ej
	eq = el
	er = em
r:
	if eq == 0 {
		ex = en
		ey = eo
		ez = ep
		eA = er
		goto s
	}
	es = en
	et = eo
	eu = ep
	ev = eq
	ew = er
L:
	vk = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < vk {
		ex = es
		ey = et
		ez = eu
		eA = ew
		goto s
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vl
	if vl != 0 {
		ex = es
		ey = et
		ez = eu
		eA = ew
		goto s
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	ex = es
	ey = et
	ez = eu
	eA = ew
s:
	if eA == 0 {
		b7 = ex
		b8 = ey
		b9 = ez
		goto t
	}
	eB = ex
	eC = ey
	eD = ez
	eE = eA
M:
	vm = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < vm {
		b7 = eB
		b8 = eC
		b9 = eD
		goto t
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = vn
	if vn != 0 {
		b7 = eB
		b8 = eC
		b9 = eD
		goto t
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	b7 = eB
	b8 = eC
	b9 = eD
t:
	if b9 == 0 {
		goto u
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vo {
		goto u
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vp
	if vp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
u:
	if b8 == 0 {
		n = R
		o = b7
		goto b
	}
	vq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < vq {
		n = R
		o = b7
		goto b
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = vr
	if vr != 0 {
		n = R
		o = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	n = R
	o = b7
	goto b
n:
	vd = 0
	f = cH
	e = cI
	g = vd
	h = cJ
	i = vd
	j = cK
	k = cL
	l = cM
	goto a
N:
	vc = 0
	cH = u8
	cI = u9
	cJ = va
	cK = vb
	cL = vc
	cM = vc
	goto n
dp:
	iq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iq {
		goto O
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ir
	if ir != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
O:
	cT = 0
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[85])))
	cd = Fn12687(m, wM, cT, cT, cT, cT)
	a = m.M
	if cd == 0 {
		n = R
		o = 4
		goto b
	}
	is = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[64])))
	wO = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[85])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, cd)
	a = m.M
	if !(0 <= wP) {
		A = 4
		B = cd
		C = cT
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < it {
		goto P
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iu
	if iu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
P:
	cU = 0
	wQ = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[86])))
	ce = Fn12687(m, wR, cU, cU, cU, cU)
	a = m.M
	if ce == 0 {
		n = R
		o = 5
		goto b
	}
	iv = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[64])))
	wT = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[86])))
	wU = m.Env.PyDict_SetItem(m, wS, wT, ce)
	a = m.M
	if !(0 <= wU) {
		A = 5
		B = ce
		C = cU
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iw {
		goto Q
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ix
	if ix != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Q:
	cV = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[87])))
	cf = Fn12687(m, wW, cV, cV, cV, cV)
	a = m.M
	if cf == 0 {
		n = R
		o = 6
		goto b
	}
	iy = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[64])))
	wY = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[87])))
	wZ = m.Env.PyDict_SetItem(m, wX, wY, cf)
	a = m.M
	if !(0 <= wZ) {
		A = 6
		B = cf
		C = cV
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iz {
		goto R
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iA
	if iA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
R:
	cW = 0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[88])))
	cg = Fn12687(m, w1, cW, cW, cW, cW)
	a = m.M
	if cg == 0 {
		n = R
		o = 7
		goto b
	}
	iB = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[64])))
	w3 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[88])))
	w4 = m.Env.PyDict_SetItem(m, w2, w3, cg)
	a = m.M
	if !(0 <= w4) {
		A = 7
		B = cg
		C = cW
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iC {
		goto S
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iD
	if iD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
S:
	cX = 0
	w5 = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[89])))
	ch = Fn12687(m, w6, cX, cX, cX, cX)
	a = m.M
	if ch == 0 {
		n = R
		o = 8
		goto b
	}
	iE = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[64])))
	w8 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[89])))
	w9 = m.Env.PyDict_SetItem(m, w7, w8, ch)
	a = m.M
	if !(0 <= w9) {
		A = 8
		B = ch
		C = cX
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
T:
	cY = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[90])))
	ci = Fn12687(m, xb, cY, cY, cY, cY)
	a = m.M
	if ci == 0 {
		n = R
		o = 9
		goto b
	}
	iH = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[64])))
	xd = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[90])))
	xe = m.Env.PyDict_SetItem(m, xc, xd, ci)
	a = m.M
	if !(0 <= xe) {
		A = 9
		B = ci
		C = cY
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iI {
		goto U
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iJ
	if iJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
U:
	cZ = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[91])))
	cj = Fn12687(m, xg, cZ, cZ, cZ, cZ)
	a = m.M
	if cj == 0 {
		n = R
		o = 10
		goto b
	}
	iK = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[64])))
	xi = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[91])))
	xj = m.Env.PyDict_SetItem(m, xh, xi, cj)
	a = m.M
	if !(0 <= xj) {
		A = 10
		B = cj
		C = cZ
		goto c
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iL {
		goto V
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iM
	if iM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
V:
	c0 = 0
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[92])))
	ck = Fn12687(m, xl, c0, c0, c0, c0)
	a = m.M
	if ck == 0 {
		n = R
		o = 11
		goto b
	}
	iN = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[64])))
	xn = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[92])))
	xo = m.Env.PyDict_SetItem(m, xm, xn, ck)
	a = m.M
	if !(0 <= xo) {
		A = 11
		B = ck
		C = c0
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iO {
		goto W
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iP
	if iP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
W:
	c1 = 0
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[93])))
	cl = Fn12687(m, xq, c1, c1, c1, c1)
	a = m.M
	if cl == 0 {
		n = R
		o = 12
		goto b
	}
	iQ = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[64])))
	xs = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[93])))
	xt = m.Env.PyDict_SetItem(m, xr, xs, cl)
	a = m.M
	if !(0 <= xt) {
		A = 12
		B = cl
		C = c1
		goto c
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iR {
		goto X
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iS
	if iS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
X:
	c2 = 0
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[94])))
	cm = Fn12687(m, xv, c2, c2, c2, c2)
	a = m.M
	if cm == 0 {
		n = R
		o = 13
		goto b
	}
	iT = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[64])))
	xx = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[94])))
	xy = m.Env.PyDict_SetItem(m, xw, xx, cm)
	a = m.M
	if !(0 <= xy) {
		A = 13
		B = cm
		C = c2
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iU {
		goto Y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iV
	if iV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Y:
	cn = 0
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[95])))
	co = Fn12687(m, xA, cn, cn, cn, cn)
	a = m.M
	if co == 0 {
		n = R
		o = 14
		goto b
	}
	iW = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[64])))
	xC = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[95])))
	xD = m.Env.PyDict_SetItem(m, xB, xC, co)
	a = m.M
	if !(0 <= xD) {
		A = 14
		B = co
		C = cn
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iX {
		goto Z
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iY
	if iY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Z:
	fC = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[97])))
	iZ = 1
	xG = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[98])))
	bI = Fn12687(m, xF, p+48, iZ, xG, iZ)
	a = m.M
	if bI == 0 {
		n = 1
		o = 16
		goto b
	}
	i0 = 16
	xH = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[96])))
	cp = Fn12688(m, bI, i1)
	a = m.M
	if cp == 0 {
		u8 = i0
		u9 = bI
		va = cn
		vb = 0
		goto N
	}
	i2 = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[64])))
	xK = m.Env.PyDict_SetItem(m, xJ, i1, cp)
	a = m.M
	if !(i2 <= xK) {
		i3 = 0
		K = i0
		L = bI
		N = cp
		O = i2
		P = i3
		Q = i3
		goto e
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i4 {
		goto aa
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i5
	if i5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aa:
	i6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i6 {
		goto ab
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i7
	if i7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ab:
	fD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = xL
	xM = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[97])))
	i8 = 1
	xN = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[98])))
	bJ = Fn12687(m, xM, p+48, i8, xN, i8)
	a = m.M
	if bJ == 0 {
		n = 1
		o = 17
		goto b
	}
	i9 = 17
	xO = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[99])))
	cq = Fn12688(m, bJ, ja)
	a = m.M
	if cq == 0 {
		ao = i9
		ap = bJ
		goto g
	}
	jb = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[64])))
	xR = m.Env.PyDict_SetItem(m, xQ, ja, cq)
	a = m.M
	if xR < jb {
		ad = i9
		ae = bJ
		af = cq
		ag = jb
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jc {
		goto ac
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jd
	if jd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ac:
	je = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < je {
		goto ad
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jf
	if jf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	fE = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = xS
	xT = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[97])))
	jg = 1
	xU = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[98])))
	bK = Fn12687(m, xT, p+48, jg, xU, jg)
	a = m.M
	if bK != 0 {
		goto dr
	}
	n = 1
	o = 18
	goto b
g:
	A = ao
	B = ap
	C = 0
	goto c
l:
	u6 = 0
	e8 = bC
	e9 = u6
	fa = bD
	fb = u6
	fc = bE
	fd = bF
	fe = bG
	goto dq
i:
	u5 = 0
	bC = aD
	bD = aE
	bE = aF
	bF = u5
	bG = u5
	goto l
ae:
	aD = 54
	aE = u3
	aF = u4
	goto i
af:
	cH = uY
	cI = uZ
	cJ = 0
	cK = u0
	cL = u1
	cM = u2
	goto n
ag:
	f = 61
	e = w
	g = 0
	h = x
	i = uW
	j = u
	k = c
	l = uX
	goto a
ah:
	f = 70
	e = w
	g = 0
	h = x
	i = uU
	j = u
	k = c
	l = uV
	goto a
ai:
	f = 84
	e = w
	g = 0
	h = x
	i = uS
	j = u
	k = c
	l = uT
	goto a
aj:
	f = 91
	e = w
	g = 0
	h = x
	i = uQ
	j = u
	k = c
	l = uR
	goto a
ak:
	f = 136
	e = w
	g = 0
	h = x
	i = uO
	j = u
	k = c
	l = uP
	goto a
al:
	f = 146
	e = w
	g = 0
	h = x
	i = uM
	j = u
	k = c
	l = uN
	goto a
am:
	f = 178
	e = w
	g = 0
	h = x
	i = uK
	j = u
	k = c
	l = uL
	goto a
an:
	f = 190
	e = w
	g = 0
	h = x
	i = uI
	j = u
	k = c
	l = uJ
	goto a
ao:
	f = 194
	e = w
	g = 0
	h = x
	i = uG
	j = u
	k = c
	l = uH
	goto a
ap:
	f = 198
	e = w
	g = 0
	h = x
	i = uE
	j = u
	k = c
	l = uF
	goto a
aq:
	f = 220
	e = w
	g = 0
	h = x
	i = uC
	j = u
	k = c
	l = uD
	goto a
m:
	f = 223
	e = w
	g = 0
	h = x
	i = bA
	j = u
	k = c
	l = bB
	goto a
h:
	f = 273
	e = w
	g = 0
	h = x
	i = am
	j = u
	k = c
	l = an
	goto a
ar:
	f = 355
	e = w
	g = 0
	h = x
	i = uA
	j = u
	k = c
	l = uB
	goto a
as:
	f = 378
	e = w
	g = 0
	h = x
	i = uy
	j = u
	k = c
	l = uz
	goto a
at:
	f = 451
	e = w
	g = 0
	h = x
	i = uw
	j = u
	k = c
	l = ux
	goto a
au:
	f = 455
	e = w
	g = 0
	h = x
	i = uu
	j = u
	k = c
	l = uv
	goto a
av:
	f = 463
	e = w
	g = 0
	h = x
	i = us
	j = u
	k = c
	l = ut
	goto a
aw:
	ur = 0
	f = ul
	e = um
	g = ur
	h = ur
	i = un
	j = uo
	k = up
	l = uq
	goto a
ax:
	f = 595
	e = r
	g = eR
	h = Y
	i = 0
	j = s
	k = q
	l = b
	goto a
v:
	uk = 0
	K = g9
	L = ha
	N = hb
	O = uk
	P = hc
	Q = uk
	goto e
ds:
	gD = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[101])))
	GB = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[102])))
	d = Fn12696(m, v, t, pr, pr, GB, gD)
	a = m.M
	if d == gD {
		uY = cA
		uZ = t
		u0 = gD
		u1 = H
		u2 = v
		goto af
	}
	if t == H {
		goto dt
	}
	ps = 0
	GC = m.G1
	GD = m.Env.PyDict_SetItemString(m, d, GC+106098, H)
	a = m.M
	if GD < ps {
		K = cA
		L = t
		N = d
		O = ps
		P = H
		Q = v
		goto e
	}
dt:
	pt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pt {
		goto ay
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pu
	if pu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	pv = 0
	z = m.Env.PyList_New(m, pv)
	a = m.M
	if z != 0 {
		goto du
	}
	K = cA
	L = t
	N = d
	O = pv
	P = 0
	Q = v
	goto e
az:
	g9 = pn
	ha = po
	hb = 0
	hc = pp
	goto v
dv:
	if u == E {
		goto dw
	}
	kT = 0
	zx = m.G1
	zy = m.Env.PyDict_SetItemString(m, c, zx+106098, E)
	a = m.M
	if zy < kT {
		K = c6
		L = w
		N = E
		O = u
		P = c
		Q = kT
		goto e
	}
dw:
	kU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kU {
		goto aA
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kV
	if kV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	fS = 0
	x = m.Env.PyList_New(m, fS)
	a = m.M
	if x == fS {
		uY = c6
		uZ = w
		u0 = u
		u1 = c
		u2 = fS
		goto af
	}
	fT = 0
	c7 = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[103])))
	zA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[102])))
	zB = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[64])))
	zC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[104])))
	ah = Fn12693(m, c7+881376, fT, zz, fT, zA, zB, zC)
	a = m.M
	if ah != 0 {
		goto dx
	}
	uW = 0
	uX = fT
	goto ag
f:
	kS = 0
	K = ad
	L = ae
	N = af
	O = ag
	P = kS
	Q = kS
	goto e
dr:
	jh = 18
	xV = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[100])))
	cr = Fn12688(m, bK, ji)
	a = m.M
	if cr == 0 {
		ao = jh
		ap = bK
		goto g
	}
	jj = 0
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[64])))
	xY = m.Env.PyDict_SetItem(m, xX, ji, cr)
	a = m.M
	if xY < jj {
		ad = jh
		ae = bK
		af = cr
		ag = jj
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jk {
		goto aB
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jl
	if jl != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jm {
		goto aC
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jn
	if jn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aC:
	fF = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[97])))
	jo = 1
	x1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[98])))
	bL = Fn12687(m, x0, p+48, jo, x1, jo)
	a = m.M
	if bL == 0 {
		n = 1
		o = 19
		goto b
	}
	jp = 19
	x2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[105])))
	cs = Fn12688(m, bL, jq)
	a = m.M
	if cs == 0 {
		ao = jp
		ap = bL
		goto g
	}
	jr = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[64])))
	x5 = m.Env.PyDict_SetItem(m, x4, jq, cs)
	a = m.M
	if x5 < jr {
		ad = jp
		ae = bL
		af = cs
		ag = jr
		goto f
	}
	js = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < js {
		goto aD
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jt
	if jt != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aD:
	ju = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ju {
		goto aE
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jv
	if jv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aE:
	fG = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = x6
	x7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[97])))
	jw = 1
	x8 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[98])))
	bM = Fn12687(m, x7, p+48, jw, x8, jw)
	a = m.M
	if bM == 0 {
		n = 1
		o = 20
		goto b
	}
	jx = 20
	x9 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[106])))
	ct = Fn12688(m, bM, jy)
	a = m.M
	if ct == 0 {
		ao = jx
		ap = bM
		goto g
	}
	jz = 0
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[64])))
	yc = m.Env.PyDict_SetItem(m, yb, jy, ct)
	a = m.M
	if yc < jz {
		ad = jx
		ae = bM
		af = ct
		ag = jz
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jA {
		goto aF
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jB
	if jB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aF:
	jC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jC {
		goto aG
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jD
	if jD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aG:
	fH = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[97])))
	jE = 1
	yf = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[98])))
	bN = Fn12687(m, ye, p+48, jE, yf, jE)
	a = m.M
	if bN == 0 {
		n = 1
		o = 21
		goto b
	}
	jF = 21
	yg = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[107])))
	cu = Fn12688(m, bN, jG)
	a = m.M
	if cu == 0 {
		ao = jF
		ap = bN
		goto g
	}
	jH = 0
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[64])))
	yj = m.Env.PyDict_SetItem(m, yi, jG, cu)
	a = m.M
	if yj < jH {
		ad = jF
		ae = bN
		af = cu
		ag = jH
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jI {
		goto aH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jJ
	if jJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aH:
	jK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jK {
		goto aI
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jL
	if jL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aI:
	fI = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yk
	yl = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[97])))
	jM = 1
	ym = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[98])))
	bO = Fn12687(m, yl, p+48, jM, ym, jM)
	a = m.M
	if bO == 0 {
		n = 1
		o = 22
		goto b
	}
	jN = 22
	yn = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[108])))
	cv = Fn12688(m, bO, jO)
	a = m.M
	if cv == 0 {
		ao = jN
		ap = bO
		goto g
	}
	jP = 0
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[64])))
	yq = m.Env.PyDict_SetItem(m, yp, jO, cv)
	a = m.M
	if yq < jP {
		ad = jN
		ae = bO
		af = cv
		ag = jP
		goto f
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jQ {
		goto aJ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jR
	if jR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aJ:
	jS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jS {
		goto aK
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jT
	if jT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aK:
	fJ = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yr
	ys = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[97])))
	jU = 1
	yt = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[98])))
	bP = Fn12687(m, ys, p+48, jU, yt, jU)
	a = m.M
	if bP == 0 {
		n = 1
		o = 23
		goto b
	}
	jV = 23
	yu = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[109])))
	cw = Fn12688(m, bP, jW)
	a = m.M
	if cw == 0 {
		ao = jV
		ap = bP
		goto g
	}
	jX = 0
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[64])))
	yx = m.Env.PyDict_SetItem(m, yw, jW, cw)
	a = m.M
	if yx < jX {
		ad = jV
		ae = bP
		af = cw
		ag = jX
		goto f
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jY {
		goto aL
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jZ
	if jZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aL:
	j0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < j0 {
		goto aM
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = j1
	if j1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aM:
	fK = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yy
	yz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[97])))
	j2 = 1
	yA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[98])))
	bQ = Fn12687(m, yz, p+48, j2, yA, j2)
	a = m.M
	if bQ == 0 {
		n = 1
		o = 24
		goto b
	}
	j3 = 24
	yB = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[110])))
	cx = Fn12688(m, bQ, j4)
	a = m.M
	if cx == 0 {
		ao = j3
		ap = bQ
		goto g
	}
	j5 = 0
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[64])))
	yE = m.Env.PyDict_SetItem(m, yD, j4, cx)
	a = m.M
	if yE < j5 {
		ad = j3
		ae = bQ
		af = cx
		ag = j5
		goto f
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < j6 {
		goto aN
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = j7
	if j7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aN:
	j8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j8 {
		goto aO
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j9
	if j9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aO:
	fL = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yF
	yG = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[97])))
	ka = 1
	yH = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[98])))
	bR = Fn12687(m, yG, p+48, ka, yH, ka)
	a = m.M
	if bR == 0 {
		n = 1
		o = 25
		goto b
	}
	kb = 25
	yI = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[111])))
	cy = Fn12688(m, bR, kc)
	a = m.M
	if cy == 0 {
		ao = kb
		ap = bR
		goto g
	}
	kd = 0
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[64])))
	yL = m.Env.PyDict_SetItem(m, yK, kc, cy)
	a = m.M
	if yL < kd {
		ad = kb
		ae = bR
		af = cy
		ag = kd
		goto f
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ke {
		goto aP
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kf
	if kf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aP:
	kg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kg {
		goto aQ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kh
	if kh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aQ:
	fM = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[113])))
	ki = 1
	yO = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[114])))
	bS = Fn12687(m, yN, p+48, ki, yO, ki)
	a = m.M
	if bS == 0 {
		n = 1
		o = 26
		goto b
	}
	kj = 26
	yP = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[112])))
	cz = Fn12688(m, bS, kk)
	a = m.M
	if cz == 0 {
		ao = kj
		ap = bS
		goto g
	}
	kl = 0
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[64])))
	yS = m.Env.PyDict_SetItem(m, yR, kk, cz)
	a = m.M
	if yS < kl {
		ad = kj
		ae = bS
		af = cz
		ag = kl
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < km {
		goto aR
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kn
	if kn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aR:
	ko = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ko {
		goto aS
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp
	if kp != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aS:
	fN = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[64])))
	yU = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[115])))
	yV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[116])))
	yW = m.Env.PyDict_SetItem(m, yT, yU, yV)
	a = m.M
	if !(0 <= yW) {
		n = 1
		o = 29
		goto b
	}
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[93])))
	aG = Fn12689(m, yY)
	a = m.M
	if aG == 0 {
		n = 1
		o = 35
		goto b
	}
	yZ = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[117])))
	y0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if kr == 0 {
		goto dy
	}
	y1 = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, aG, kq)
	a = m.M
	bT = y1
dz:
	if bT != 0 {
		goto dA
	}
	A = 35
	B = aG
	C = 0
	goto c
dy:
	y2 = m.Env.PyObject_GetAttr(m, aG, kq)
	a = m.M
	bT = y2
	goto dz
dA:
	ks = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ks {
		goto aT
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kt
	if kt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	ku = 0
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[118])))
	kv = Fn12690(m, bT, y4)
	a = m.M
	if !(ku <= kv) {
		aD = 35
		aE = bT
		aF = ku
		goto i
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kw {
		goto aU
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kx
	if kx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aU:
	if kv == 0 {
		goto dB
	}
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ky
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = y6
	eO = 36
	y7 = m.G3
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	c3 = Fn12691(m, y8, p+52, -2147483647, ky)
	a = m.M
	if c3 != 0 {
		goto dC
	}
	n = 1
	o = eO
	goto b
dB:
	fP = 0
	c4 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[120])))
	za = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[102])))
	zb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[64])))
	zc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[121])))
	bU = Fn12693(m, c4+881344, fP, y9, fP, za, zb, zc)
	a = m.M
	if bU != 0 {
		goto dD
	}
	n = 1
	o = 39
	goto b
dC:
	fO = 0
	Fn12692(m, c3, fO, fO, fO)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if !(kz <= 1073741823) {
		n = 1
		o = eO
		goto b
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kA
	if kA != 0 {
		n = 1
		o = eO
		goto b
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	n = 1
	o = eO
	goto b
dD:
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	kB = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[64])))
	zf = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[120])))
	zg = m.Env.PyDict_SetItem(m, ze, zf, bU)
	a = m.M
	if !(0 <= zg) {
		aD = 39
		aE = bU
		aF = fP
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto aV
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aV:
	eP = 0
	c5 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[122])))
	zi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[102])))
	zj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	zk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[123])))
	bV = Fn12693(m, c5+881360, eP, zh, eP, zi, zj, zk)
	a = m.M
	if bV == 0 {
		n = 1
		o = 44
		goto b
	}
	zl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	kE = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[64])))
	zn = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[122])))
	zo = m.Env.PyDict_SetItem(m, zm, zn, bV)
	a = m.M
	if !(0 <= zo) {
		aD = 44
		aE = bV
		aF = eP
		goto i
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kF {
		goto aW
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kG
	if kG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aW:
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[109])))
	aH = Fn12689(m, zq)
	a = m.M
	if aH == 0 {
		n = 1
		o = 54
		goto b
	}
	zr = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[124])))
	zs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(zs)+72))
	if kI == 0 {
		goto dE
	}
	zt = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aH, kH)
	a = m.M
	bW = zt
dF:
	if bW == 0 {
		u3 = aH
		u4 = eP
		goto ae
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kJ {
		goto aX
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kK
	if kK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bW
	kL = 54
	fQ = 0
	E = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if E == fQ {
		pn = kL
		po = bW
		pp = fQ
		goto az
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kM {
		goto aY
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kN
	if kN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aY:
	kO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kO {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = kO + 1
dG:
	u = Fn12694(m, E)
	a = m.M
	if u != 0 {
		goto dH
	}
	g9 = kL
	ha = E
	hb = E
	hc = fQ
	goto v
dE:
	zu = m.Env.PyObject_GetAttr(m, aH, kH)
	a = m.M
	bW = zu
	goto dF
dH:
	kP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kP {
		goto aZ
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kQ
	if kQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aZ:
	w = Fn12695(m, u)
	a = m.M
	if w == 0 {
		u3 = E
		u4 = u
		goto ae
	}
	c6 = 54
	fR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[125])))
	zv = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[102])))
	zw = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[126])))
	c = Fn12696(m, w, u, kR, kR, zv, zw)
	a = m.M
	if c != 0 {
		goto dv
	}
	ad = c6
	ae = w
	af = E
	ag = u
	goto f
dx:
	zD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	zE = m.Env.PyList_Append(m, x, ah)
	a = m.M
	zF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = fU
	kW = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kW {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = kW + 1
dI:
	zG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zH = m.G9
	zI = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[128])))
	if zG != zH {
		goto dJ
	}
	zJ = m.Env.PyDict_SetItem(m, c, kX, ah)
	a = m.M
	kY = zJ
dK:
	kZ = 0
	if kZ <= kY {
		goto dL
	}
	uW = kZ
	uX = ah
	goto ag
dJ:
	zK = m.Env.PyObject_SetItem(m, c, kX, ah)
	a = m.M
	kY = zK
	goto dK
dL:
	k0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k0 {
		goto a0
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k1
	if k1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a0:
	fV = 0
	c8 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[129])))
	zM = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[102])))
	zN = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[64])))
	zO = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[130])))
	ar = Fn12693(m, c8+881392, fV, zL, fV, zM, zN, zO)
	a = m.M
	if ar == 0 {
		uU = 0
		uV = fV
		goto ah
	}
	zP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	zQ = m.Env.PyList_Append(m, x, ar)
	a = m.M
	zR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zS = m.G9
	zT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[131])))
	if zR != zS {
		goto dM
	}
	zU = m.Env.PyDict_SetItem(m, c, k2, ar)
	a = m.M
	k3 = zU
dN:
	k4 = 0
	if k4 <= k3 {
		goto dO
	}
	uU = k4
	uV = ar
	goto ah
dM:
	zV = m.Env.PyObject_SetItem(m, c, k2, ar)
	a = m.M
	k3 = zV
	goto dN
dO:
	k5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < k5 {
		goto a1
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = k6
	if k6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	fW = 0
	c9 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[132])))
	zX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[102])))
	zY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[64])))
	zZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[133])))
	aI = Fn12693(m, c9+881408, fW, zW, fW, zX, zY, zZ)
	a = m.M
	if aI == 0 {
		uS = 0
		uT = fW
		goto ai
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z2 = m.G9
	z3 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[134])))
	if z1 != z2 {
		goto dP
	}
	z4 = m.Env.PyDict_SetItem(m, c, k7, aI)
	a = m.M
	k8 = z4
dQ:
	k9 = 0
	if k9 <= k8 {
		goto dR
	}
	uS = k9
	uT = aI
	goto ai
dP:
	z5 = m.Env.PyObject_SetItem(m, c, k7, aI)
	a = m.M
	k8 = z5
	goto dQ
dR:
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto a2
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a2:
	fX = 0
	da = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[135])))
	z7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[102])))
	z8 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[64])))
	z9 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[136])))
	aJ = Fn12693(m, da+881424, fX, z6, fX, z7, z8, z9)
	a = m.M
	if aJ == 0 {
		uQ = 0
		uR = fX
		goto aj
	}
	Aa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ac = m.G9
	Ad = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[137])))
	if Ab != Ac {
		goto dS
	}
	Ae = m.Env.PyDict_SetItem(m, c, lc, aJ)
	a = m.M
	ld = Ae
dT:
	le = 0
	if le <= ld {
		goto dU
	}
	uQ = le
	uR = aJ
	goto aj
dS:
	Af = m.Env.PyObject_SetItem(m, c, lc, aJ)
	a = m.M
	ld = Af
	goto dT
dU:
	lf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lf {
		goto a3
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lg
	if lg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a3:
	fY = 0
	db = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[138])))
	Ah = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[102])))
	Ai = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[64])))
	Aj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139])))
	aK = Fn12693(m, db+881440, fY, Ag, fY, Ah, Ai, Aj)
	a = m.M
	if aK == 0 {
		uO = 0
		uP = fY
		goto ak
	}
	Ak = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Am = m.G9
	An = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[140])))
	if Al != Am {
		goto dV
	}
	Ao = m.Env.PyDict_SetItem(m, c, lh, aK)
	a = m.M
	li = Ao
dW:
	lj = 0
	if lj <= li {
		goto dX
	}
	uO = lj
	uP = aK
	goto ak
dV:
	Ap = m.Env.PyObject_SetItem(m, c, lh, aK)
	a = m.M
	li = Ap
	goto dW
dX:
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lk {
		goto a4
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ll
	if ll != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a4:
	fZ = 0
	dc = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[141])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[102])))
	As = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[64])))
	At = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[142])))
	aL = Fn12693(m, dc+881456, fZ, Aq, fZ, Ar, As, At)
	a = m.M
	if aL == 0 {
		uM = 0
		uN = fZ
		goto al
	}
	Au = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Aw = m.G9
	Ax = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[143])))
	if Av != Aw {
		goto dY
	}
	Ay = m.Env.PyDict_SetItem(m, c, lm, aL)
	a = m.M
	ln = Ay
dZ:
	lo = 0
	if lo <= ln {
		goto d0
	}
	uM = lo
	uN = aL
	goto al
dY:
	Az = m.Env.PyObject_SetItem(m, c, lm, aL)
	a = m.M
	ln = Az
	goto dZ
d0:
	lp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lp {
		goto a5
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lq
	if lq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	f0 = 0
	dd = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[144])))
	AB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[102])))
	AC = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[64])))
	AD = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[145])))
	aM = Fn12693(m, dd+881472, f0, AA, f0, AB, AC, AD)
	a = m.M
	if aM == 0 {
		uK = 0
		uL = f0
		goto am
	}
	AE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AG = m.G9
	AH = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[146])))
	if AF != AG {
		goto d1
	}
	AI = m.Env.PyDict_SetItem(m, c, lr, aM)
	a = m.M
	ls = AI
d2:
	lt = 0
	if lt <= ls {
		goto d3
	}
	uK = lt
	uL = aM
	goto am
d1:
	AJ = m.Env.PyObject_SetItem(m, c, lr, aM)
	a = m.M
	ls = AJ
	goto d2
d3:
	lu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lu {
		goto a6
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lv
	if lv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a6:
	f1 = 0
	de = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[147])))
	AL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[102])))
	AM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[64])))
	AN = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[148])))
	as = Fn12693(m, de+881488, f1, AK, f1, AL, AM, AN)
	a = m.M
	if as == 0 {
		uI = 0
		uJ = f1
		goto an
	}
	AO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	AP = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = f2
	lw = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < lw {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = lw + 1
d4:
	AQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AR = m.G9
	AS = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[150])))
	if AQ != AR {
		goto d5
	}
	AT = m.Env.PyDict_SetItem(m, c, lx, as)
	a = m.M
	ly = AT
d6:
	lz = 0
	if lz <= ly {
		goto d7
	}
	uI = lz
	uJ = as
	goto an
d5:
	AU = m.Env.PyObject_SetItem(m, c, lx, as)
	a = m.M
	ly = AU
	goto d6
d7:
	lA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a7:
	f3 = 0
	df = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151])))
	AW = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[102])))
	AX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[64])))
	AY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[152])))
	at = Fn12693(m, df+881504, f3, AV, f3, AW, AX, AY)
	a = m.M
	if at == 0 {
		uG = 0
		uH = f3
		goto ao
	}
	AZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	A0 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = f4
	lC = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < lC {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = lC + 1
d8:
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = m.G9
	A3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[153])))
	if A1 != A2 {
		goto d9
	}
	A4 = m.Env.PyDict_SetItem(m, c, lD, at)
	a = m.M
	lE = A4
ea:
	lF = 0
	if lF <= lE {
		goto eb
	}
	uG = lF
	uH = at
	goto ao
d9:
	A5 = m.Env.PyObject_SetItem(m, c, lD, at)
	a = m.M
	lE = A5
	goto ea
eb:
	lG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lG {
		goto a8
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lH
	if lH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a8:
	lI = 0
	dg = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[154])))
	A7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[102])))
	A8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[64])))
	A9 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[155])))
	au = Fn12693(m, dg+881520, 8, A6, lI, A7, A8, A9)
	a = m.M
	if au == 0 {
		uE = 0
		uF = lI
		goto ap
	}
	Ba = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	Bb = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = f5
	lJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < lJ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = lJ + 1
ec:
	Bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bd = m.G9
	Be = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[156])))
	if Bc != Bd {
		goto ed
	}
	Bf = m.Env.PyDict_SetItem(m, c, lK, au)
	a = m.M
	lL = Bf
ee:
	lM = 0
	if lM <= lL {
		goto ef
	}
	uE = lM
	uF = au
	goto ap
ed:
	Bg = m.Env.PyObject_SetItem(m, c, lK, au)
	a = m.M
	lL = Bg
	goto ee
ef:
	lN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lN {
		goto a9
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lO
	if lO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a9:
	f6 = 0
	dh = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[157])))
	Bi = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[102])))
	Bj = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[64])))
	Bk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[158])))
	aN = Fn12693(m, dh+881536, f6, Bh, f6, Bi, Bj, Bk)
	a = m.M
	if aN == 0 {
		uC = 0
		uD = f6
		goto aq
	}
	Bl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bn = m.G9
	Bo = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[159])))
	if Bm != Bn {
		goto eg
	}
	Bp = m.Env.PyDict_SetItem(m, c, lP, aN)
	a = m.M
	lQ = Bp
eh:
	lR = 0
	if lR <= lQ {
		goto ei
	}
	uC = lR
	uD = aN
	goto aq
eg:
	Bq = m.Env.PyObject_SetItem(m, c, lP, aN)
	a = m.M
	lQ = Bq
	goto eh
ei:
	lS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lS {
		goto ba
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lT
	if lT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ba:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		lU = 0
		bA = lU
		bB = lU
		goto m
	}
	lV = 0
	Br = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[160])))
	Bt = m.G5
	Bu = m.Env.PyDict_SetItem(m, F, Bs, Bt)
	a = m.M
	if Bu < lV {
		bA = lV
		bB = F
		goto m
	}
	lW = 0
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[161])))
	Bx = m.G5
	By = m.Env.PyDict_SetItem(m, F, Bw, Bx)
	a = m.M
	if By < lW {
		bA = lW
		bB = F
		goto m
	}
	lX = 0
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[162])))
	BB = m.G5
	BC = m.Env.PyDict_SetItem(m, F, BA, BB)
	a = m.M
	if BC < lX {
		bA = lX
		bB = F
		goto m
	}
	lY = 0
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[163])))
	BF = m.G5
	BG = m.Env.PyDict_SetItem(m, F, BE, BF)
	a = m.M
	if BG < lY {
		bA = lY
		bB = F
		goto m
	}
	lZ = 0
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[164])))
	BJ = m.G5
	BK = m.Env.PyDict_SetItem(m, F, BI, BJ)
	a = m.M
	if BK < lZ {
		bA = lZ
		bB = F
		goto m
	}
	f7 = 0
	di = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[165])))
	BM = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[102])))
	BN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[64])))
	BO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[166])))
	ai = Fn12693(m, di+881552, 8, BL, f7, BM, BN, BO)
	a = m.M
	if ai == f7 {
		bA = f7
		bB = F
		goto m
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	BQ = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = f8
	l1 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < l1 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = l1 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = F
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dj + 1
	if dj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	BR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BS = m.G9
	BT = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[167])))
	if BR != BS {
		goto ek
	}
	BU = m.Env.PyDict_SetItem(m, c, l2, ai)
	a = m.M
	l3 = BU
el:
	l4 = 0
	if l4 <= l3 {
		goto em
	}
	bA = ai
	bB = l4
	goto m
ek:
	BV = m.Env.PyObject_SetItem(m, c, l2, ai)
	a = m.M
	l3 = BV
	goto el
em:
	l5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < l5 {
		goto bb
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = l6
	if l6 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		l7 = 0
		am = l7
		an = l7
		goto h
	}
	l8 = 0
	BW = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[161])))
	BY = m.G5
	BZ = m.Env.PyDict_SetItem(m, D, BX, BY)
	a = m.M
	if BZ < l8 {
		am = D
		an = l8
		goto h
	}
	l9 = 0
	ma = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[168])))
	B1 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[74])))
	B2 = m.Env.PyDict_SetItem(m, D, B0, B1)
	a = m.M
	if B2 < l9 {
		am = D
		an = l9
		goto h
	}
	mb = 0
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[160])))
	B5 = m.G5
	B6 = m.Env.PyDict_SetItem(m, D, B4, B5)
	a = m.M
	if B6 < mb {
		am = D
		an = mb
		goto h
	}
	mc = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[163])))
	B9 = m.G5
	Ca = m.Env.PyDict_SetItem(m, D, B8, B9)
	a = m.M
	if Ca < mc {
		am = D
		an = mc
		goto h
	}
	md = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[164])))
	Cd = m.G5
	Ce = m.Env.PyDict_SetItem(m, D, Cc, Cd)
	a = m.M
	if Ce < md {
		am = D
		an = md
		goto h
	}
	me = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[169])))
	Ch = m.G31
	Ci = m.Env.PyDict_SetItem(m, D, Cg, Ch)
	a = m.M
	if Ci < me {
		am = D
		an = me
		goto h
	}
	mf = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[170])))
	Cl = m.G31
	Cm = m.Env.PyDict_SetItem(m, D, Ck, Cl)
	a = m.M
	if Cm < mf {
		am = D
		an = mf
		goto h
	}
	f9 = 0
	dk = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[171])))
	Co = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	Cp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[64])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[172])))
	aj = Fn12693(m, dk+881568, 8, Cn, f9, Co, Cp, Cq)
	a = m.M
	if aj == f9 {
		am = D
		an = f9
		goto h
	}
	Cr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	Cs = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = ga
	mg = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < mg {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = mg + 1
en:
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = D
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dl {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dl + 1
	if dl == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cu = m.G9
	Cv = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[173])))
	if Ct != Cu {
		goto eo
	}
	Cw = m.Env.PyDict_SetItem(m, c, mh, aj)
	a = m.M
	mi = Cw
ep:
	mj = 0
	if mj <= mi {
		goto eq
	}
	am = mj
	an = aj
	goto h
eo:
	Cx = m.Env.PyObject_SetItem(m, c, mh, aj)
	a = m.M
	mi = Cx
	goto ep
eq:
	mk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mk {
		goto bc
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ml
	if ml != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bc:
	mm = 0
	dm = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[174])))
	Cz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[102])))
	CA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[64])))
	CB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[175])))
	aO = Fn12693(m, dm+881584, 8, Cy, mm, Cz, CA, CB)
	a = m.M
	if aO == 0 {
		uA = 0
		uB = mm
		goto ar
	}
	CC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CE = m.G9
	CF = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[176])))
	if CD != CE {
		goto er
	}
	CG = m.Env.PyDict_SetItem(m, c, mn, aO)
	a = m.M
	mo = CG
es:
	mp = 0
	if mp <= mo {
		goto et
	}
	uA = mp
	uB = aO
	goto ar
er:
	CH = m.Env.PyObject_SetItem(m, c, mn, aO)
	a = m.M
	mo = CH
	goto es
et:
	mq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mq {
		goto bd
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mr
	if mr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bd:
	gb = 0
	dn = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[177])))
	CJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[102])))
	CK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[64])))
	CL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[178])))
	aP = Fn12693(m, dn+881600, gb, CI, gb, CJ, CK, CL)
	a = m.M
	if aP == 0 {
		uy = 0
		uz = gb
		goto as
	}
	CM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CO = m.G9
	CP = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[179])))
	if CN != CO {
		goto eu
	}
	CQ = m.Env.PyDict_SetItem(m, c, ms, aP)
	a = m.M
	mt = CQ
ev:
	mu = 0
	if mu <= mt {
		goto ew
	}
	uy = mu
	uz = aP
	goto as
eu:
	CR = m.Env.PyObject_SetItem(m, c, ms, aP)
	a = m.M
	mt = CR
	goto ev
ew:
	mv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mv {
		goto be
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mw
	if mw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
be:
	gc = 0
	do = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[180])))
	CT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[102])))
	CU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[64])))
	CV = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[181])))
	aQ = Fn12693(m, do+881616, gc, CS, gc, CT, CU, CV)
	a = m.M
	if aQ == 0 {
		uw = 0
		ux = gc
		goto at
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CY = m.G9
	CZ = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[182])))
	if CX != CY {
		goto ex
	}
	C0 = m.Env.PyDict_SetItem(m, c, mx, aQ)
	a = m.M
	my = C0
ey:
	mz = 0
	if mz <= my {
		goto ez
	}
	uw = mz
	ux = aQ
	goto at
ex:
	C1 = m.Env.PyObject_SetItem(m, c, mx, aQ)
	a = m.M
	my = C1
	goto ey
ez:
	mA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mA {
		goto bf
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mB
	if mB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	gd = 0
	dp = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[183])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[102])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[64])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[184])))
	aR = Fn12693(m, dp+881632, gd, C2, gd, C3, C4, C5)
	a = m.M
	if aR == 0 {
		uu = 0
		uv = gd
		goto au
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G9
	C9 = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[185])))
	if C7 != C8 {
		goto eA
	}
	Da = m.Env.PyDict_SetItem(m, c, mC, aR)
	a = m.M
	mD = Da
eB:
	mE = 0
	if mE <= mD {
		goto eC
	}
	uu = mE
	uv = aR
	goto au
eA:
	Db = m.Env.PyObject_SetItem(m, c, mC, aR)
	a = m.M
	mD = Db
	goto eB
eC:
	mF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mF {
		goto bg
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mG
	if mG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bg:
	ge = 0
	dq = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[186])))
	Dd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[102])))
	De = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[64])))
	Df = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[187])))
	av = Fn12693(m, dq+881648, ge, Dc, ge, Dd, De, Df)
	a = m.M
	if av == 0 {
		us = 0
		ut = ge
		goto av
	}
	Dg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Dh = m.Env.PyList_Append(m, x, av)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dj = m.G9
	Dk = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[188])))
	if Di != Dj {
		goto eD
	}
	Dl = m.Env.PyDict_SetItem(m, c, mH, av)
	a = m.M
	mI = Dl
eE:
	mJ = 0
	if mJ <= mI {
		goto eF
	}
	us = mJ
	ut = av
	goto av
eD:
	Dm = m.Env.PyObject_SetItem(m, c, mH, av)
	a = m.M
	mI = Dm
	goto eE
eF:
	mK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mK {
		goto bh
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mL
	if mL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[125])))
	aS = Fn12697(m, w, Do, u, c)
	a = m.M
	if aS == 0 {
		K = c6
		L = w
		N = x
		O = u
		P = c
		Q = 0
		goto e
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	Fn12698(m, x, aS)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mM {
		goto bi
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mN
	if mN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	mO = 0
	mP = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[64])))
	Dr = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[125])))
	Ds = m.Env.PyDict_SetItem(m, Dq, Dr, aS)
	a = m.M
	if Ds < mO {
		ul = c6
		um = w
		un = mO
		uo = u
		up = c
		uq = aS
		goto aw
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mQ {
		goto bj
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mR
	if mR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	mS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mS {
		goto bk
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mT
	if mT != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	mU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mU {
		goto bl
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mV
	if mV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bl:
	mW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mW {
		goto bm
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mX
	if mX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[111])))
	aT = Fn12689(m, Du)
	a = m.M
	if aT == 0 {
		n = 1
		o = 485
		goto b
	}
	Dv = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[189])))
	Dw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(Dw)+72))
	if mZ == 0 {
		goto eG
	}
	Dx = m.T0[mZ].(func(*base.Module, int32, int32) int32)(m, aT, mY)
	a = m.M
	bX = Dx
eH:
	if bX != 0 {
		goto eI
	}
	eQ = 0
	eh = 485
	ei = eQ
	ej = eQ
	ek = aT
	el = eQ
	em = eQ
	goto K
eG:
	Dy = m.Env.PyObject_GetAttr(m, aT, mY)
	a = m.M
	bX = Dy
	goto eH
eI:
	m0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < m0 {
		goto bn
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = m1
	if m1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bX
	m2 = 485
	gf = 0
	G = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if G == gf {
		A = m2
		B = bX
		C = gf
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < m3 {
		goto bo
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = m4
	if m4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bo:
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = m5 + 1
eJ:
	q = Fn12694(m, G)
	a = m.M
	if q == 0 {
		u8 = m2
		u9 = G
		va = gf
		vb = G
		goto N
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m6 {
		goto bp
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m7
	if m7 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bp:
	r = Fn12695(m, q)
	a = m.M
	if r == 0 {
		gg = 0
		eh = 485
		ei = gg
		ej = gg
		ek = G
		el = q
		em = gg
		goto K
	}
	dr = 485
	m8 = 0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[190])))
	Dz = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[102])))
	b = Fn12696(m, r, q, na, na, Dz, m8)
	a = m.M
	if b == 0 {
		gh = 0
		f = dr
		e = r
		g = gh
		h = gh
		i = m8
		j = G
		k = q
		l = gh
		goto a
	}
	if q == G {
		goto eK
	}
	nb = 0
	DA = m.G1
	DB = m.Env.PyDict_SetItemString(m, b, DA+106098, G)
	a = m.M
	if DB < nb {
		ul = dr
		um = r
		un = nb
		uo = G
		up = q
		uq = b
		goto aw
	}
eK:
	nc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nc {
		goto bq
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nd
	if nd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	ne = 0
	s = m.Env.PyList_New(m, ne)
	a = m.M
	if s == 0 {
		gi = 0
		f = dr
		e = r
		g = ne
		h = gi
		i = gi
		j = gi
		k = q
		l = b
		goto a
	}
	DC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DD = m.G9
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[76])))
	nh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[191])))
	if DC != DD {
		goto eL
	}
	DE = m.Env.PyDict_SetItem(m, b, nh, ng)
	a = m.M
	ni = DE
eM:
	nj = 0
	if nj <= ni {
		goto eN
	}
	K = 487
	L = r
	N = nj
	O = s
	P = q
	Q = b
	goto e
eL:
	DF = m.Env.PyObject_SetItem(m, b, nh, ng)
	a = m.M
	ni = DF
	goto eM
eN:
	gj = 0
	ds = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[192])))
	DH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[102])))
	DI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[64])))
	DJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[193])))
	ak = Fn12693(m, ds+881664, gj, DG, gj, DH, DI, DJ)
	a = m.M
	if ak == 0 {
		nk = 0
		f = 489
		e = r
		g = gj
		h = nk
		i = nk
		j = s
		k = q
		l = b
		goto a
	}
	DK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	DL = m.Env.PyList_Append(m, s, ak)
	a = m.M
	DM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = gk
	nl = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nl {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = nl + 1
eO:
	DN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DO = m.G9
	DP = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[128])))
	if DN != DO {
		goto eP
	}
	DQ = m.Env.PyDict_SetItem(m, b, nm, ak)
	a = m.M
	nn = DQ
eQ:
	no = 0
	if no <= nn {
		goto eR
	}
	f = 489
	e = r
	g = 0
	h = ak
	i = no
	j = s
	k = q
	l = b
	goto a
eP:
	DR = m.Env.PyObject_SetItem(m, b, nm, ak)
	a = m.M
	nn = DR
	goto eQ
eR:
	np = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < np {
		goto br
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nq
	if nq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
br:
	gl = 0
	dt = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[194])))
	DT = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[102])))
	DU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	DV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[195])))
	aU = Fn12693(m, dt+881680, gl, DS, gl, DT, DU, DV)
	a = m.M
	if aU == 0 {
		nr = 0
		f = 519
		e = r
		g = gl
		h = nr
		i = nr
		j = s
		k = q
		l = b
		goto a
	}
	DW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DY = m.G9
	DZ = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[196])))
	if DX != DY {
		goto eS
	}
	D0 = m.Env.PyDict_SetItem(m, b, ns, aU)
	a = m.M
	nt = D0
eT:
	nu = 0
	if nu <= nt {
		goto eU
	}
	f = 519
	e = r
	g = 0
	h = aU
	i = nu
	j = s
	k = q
	l = b
	goto a
eS:
	D1 = m.Env.PyObject_SetItem(m, b, ns, aU)
	a = m.M
	nt = D1
	goto eT
eU:
	nv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nv {
		goto bs
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nw
	if nw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bs:
	gm = 0
	du = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[197])))
	D3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[102])))
	D4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[64])))
	D5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[198])))
	aV = Fn12693(m, du+881696, gm, D2, gm, D3, D4, D5)
	a = m.M
	if aV == 0 {
		nx = 0
		f = 524
		e = r
		g = gm
		h = nx
		i = nx
		j = s
		k = q
		l = b
		goto a
	}
	D6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D8 = m.G9
	D9 = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[199])))
	if D7 != D8 {
		goto eV
	}
	Ea = m.Env.PyDict_SetItem(m, b, ny, aV)
	a = m.M
	nz = Ea
eW:
	nA = 0
	if nA <= nz {
		goto eX
	}
	f = 524
	e = r
	g = 0
	h = aV
	i = nA
	j = s
	k = q
	l = b
	goto a
eV:
	Eb = m.Env.PyObject_SetItem(m, b, ny, aV)
	a = m.M
	nz = Eb
	goto eW
eX:
	nB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nB {
		goto bt
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nC
	if nC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bt:
	gn = 0
	dv = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[200])))
	Ed = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[102])))
	Ee = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[64])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[201])))
	aW = Fn12693(m, dv+881712, gn, Ec, gn, Ed, Ee, Ef)
	a = m.M
	if aW == 0 {
		nD = 0
		f = 527
		e = r
		g = gn
		h = nD
		i = nD
		j = s
		k = q
		l = b
		goto a
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ei = m.G9
	Ej = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[202])))
	if Eh != Ei {
		goto eY
	}
	Ek = m.Env.PyDict_SetItem(m, b, nE, aW)
	a = m.M
	nF = Ek
eZ:
	nG = 0
	if nG <= nF {
		goto e0
	}
	f = 527
	e = r
	g = 0
	h = aW
	i = nG
	j = s
	k = q
	l = b
	goto a
eY:
	El = m.Env.PyObject_SetItem(m, b, nE, aW)
	a = m.M
	nF = El
	goto eZ
e0:
	nH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nH {
		goto bu
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nI
	if nI != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bu:
	gp = 0
	dw = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[203])))
	En = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[102])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[64])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[204])))
	aX = Fn12693(m, dw+881728, gp, Em, gp, En, Eo, Ep)
	a = m.M
	if aX == 0 {
		nJ = 0
		f = 548
		e = r
		g = gp
		h = nJ
		i = nJ
		j = s
		k = q
		l = b
		goto a
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Es = m.G9
	Et = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[205])))
	if Er != Es {
		goto e1
	}
	Eu = m.Env.PyDict_SetItem(m, b, nK, aX)
	a = m.M
	nL = Eu
e2:
	nM = 0
	if nM <= nL {
		goto e3
	}
	f = 548
	e = r
	g = 0
	h = aX
	i = nM
	j = s
	k = q
	l = b
	goto a
e1:
	Ev = m.Env.PyObject_SetItem(m, b, nK, aX)
	a = m.M
	nL = Ev
	goto e2
e3:
	nN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nN {
		goto bv
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nO
	if nO != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bv:
	gq = 0
	dx = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[206])))
	Ex = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[102])))
	Ey = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[64])))
	Ez = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[207])))
	aY = Fn12693(m, dx+881744, gq, Ew, gq, Ex, Ey, Ez)
	a = m.M
	if aY == 0 {
		nP = 0
		f = 566
		e = r
		g = gq
		h = nP
		i = nP
		j = s
		k = q
		l = b
		goto a
	}
	EA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	EB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EC = m.G9
	ED = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[208])))
	if EB != EC {
		goto e4
	}
	EE = m.Env.PyDict_SetItem(m, b, nQ, aY)
	a = m.M
	nR = EE
e5:
	nS = 0
	if nS <= nR {
		goto e6
	}
	f = 566
	e = r
	g = 0
	h = aY
	i = nS
	j = s
	k = q
	l = b
	goto a
e4:
	EF = m.Env.PyObject_SetItem(m, b, nQ, aY)
	a = m.M
	nR = EF
	goto e5
e6:
	nT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nT {
		goto bw
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nU
	if nU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bw:
	gr = 0
	dy = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[209])))
	EH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[102])))
	EI = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[64])))
	EJ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[210])))
	aZ = Fn12693(m, dy+881760, gr, EG, gr, EH, EI, EJ)
	a = m.M
	if aZ == 0 {
		nV = 0
		f = 574
		e = r
		g = gr
		h = nV
		i = nV
		j = s
		k = q
		l = b
		goto a
	}
	EK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	EL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EM = m.G9
	EN = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[211])))
	if EL != EM {
		goto e7
	}
	EO = m.Env.PyDict_SetItem(m, b, nW, aZ)
	a = m.M
	nX = EO
e8:
	nY = 0
	if nY <= nX {
		goto e9
	}
	f = 574
	e = r
	g = 0
	h = aZ
	i = nY
	j = s
	k = q
	l = b
	goto a
e7:
	EP = m.Env.PyObject_SetItem(m, b, nW, aZ)
	a = m.M
	nX = EP
	goto e8
e9:
	nZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nZ {
		goto bx
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n0
	if n0 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bx:
	gs = 0
	dz = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[212])))
	ER = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[102])))
	ES = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[64])))
	ET = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[213])))
	a0 = Fn12693(m, dz+881776, gs, EQ, gs, ER, ES, ET)
	a = m.M
	if a0 == 0 {
		n1 = 0
		f = 582
		e = r
		g = gs
		h = n1
		i = n1
		j = s
		k = q
		l = b
		goto a
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	EV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EW = m.G9
	EX = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[214])))
	if EV != EW {
		goto fa
	}
	EY = m.Env.PyDict_SetItem(m, b, n2, a0)
	a = m.M
	n3 = EY
fb:
	n4 = 0
	if n4 <= n3 {
		goto fc
	}
	f = 582
	e = r
	g = 0
	h = a0
	i = n4
	j = s
	k = q
	l = b
	goto a
fa:
	EZ = m.Env.PyObject_SetItem(m, b, n2, a0)
	a = m.M
	n3 = EZ
	goto fb
fc:
	n5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n5 {
		goto by
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n6
	if n6 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
by:
	gt = 0
	dA = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[215])))
	E1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[102])))
	E2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[216])))
	a1 = Fn12693(m, dA+881792, gt, E0, gt, E1, E2, E3)
	a = m.M
	if a1 == 0 {
		n7 = 0
		f = 585
		e = r
		g = gt
		h = n7
		i = n7
		j = s
		k = q
		l = b
		goto a
	}
	E4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E6 = m.G9
	E7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[217])))
	if E5 != E6 {
		goto fd
	}
	E8 = m.Env.PyDict_SetItem(m, b, n8, a1)
	a = m.M
	n9 = E8
fe:
	oa = 0
	if oa <= n9 {
		goto ff
	}
	f = 585
	e = r
	g = 0
	h = a1
	i = oa
	j = s
	k = q
	l = b
	goto a
fd:
	E9 = m.Env.PyObject_SetItem(m, b, n8, a1)
	a = m.M
	n9 = E9
	goto fe
ff:
	ob = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ob {
		goto bz
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oc
	if oc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bz:
	gu = 0
	dB = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[218])))
	Fb = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[102])))
	Fc = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[64])))
	Fd = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[219])))
	a2 = Fn12693(m, dB+881808, gu, Fa, gu, Fb, Fc, Fd)
	a = m.M
	if a2 == 0 {
		od = 0
		f = 588
		e = r
		g = gu
		h = od
		i = od
		j = s
		k = q
		l = b
		goto a
	}
	Fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fg = m.G9
	Fh = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[220])))
	if Ff != Fg {
		goto fg
	}
	Fi = m.Env.PyDict_SetItem(m, b, oe, a2)
	a = m.M
	of = Fi
fh:
	og = 0
	if og <= of {
		goto fi
	}
	f = 588
	e = r
	g = 0
	h = a2
	i = og
	j = s
	k = q
	l = b
	goto a
fg:
	Fj = m.Env.PyObject_SetItem(m, b, oe, a2)
	a = m.M
	of = Fj
	goto fh
fi:
	oh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oh {
		goto bA
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oi
	if oi != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bA:
	gv = 0
	dC = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[221])))
	Fl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[102])))
	Fm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[64])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[222])))
	a3 = Fn12693(m, dC+881824, gv, Fk, gv, Fl, Fm, Fn)
	a = m.M
	if a3 == 0 {
		oj = 0
		f = 591
		e = r
		g = gv
		h = oj
		i = oj
		j = s
		k = q
		l = b
		goto a
	}
	Fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fq = m.G9
	Fr = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[131])))
	if Fp != Fq {
		goto fj
	}
	Fs = m.Env.PyDict_SetItem(m, b, ok, a3)
	a = m.M
	ol = Fs
fk:
	om = 0
	if om <= ol {
		goto fl
	}
	f = 591
	e = r
	g = 0
	h = a3
	i = om
	j = s
	k = q
	l = b
	goto a
fj:
	Ft = m.Env.PyObject_SetItem(m, b, ok, a3)
	a = m.M
	ol = Ft
	goto fk
fl:
	on = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < on {
		goto bB
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oo
	if oo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bB:
	gw = 0
	dD = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[223])))
	Fv = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[102])))
	Fw = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[64])))
	Fx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[224])))
	Y = Fn12693(m, dD+881840, gw, Fu, gw, Fv, Fw, Fx)
	a = m.M
	if Y == 0 {
		op = 0
		f = 595
		e = r
		g = gw
		h = op
		i = op
		j = s
		k = q
		l = b
		goto a
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	eR = 0
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[225])))
	oq = m.Env.PyObject_CallObject(m, FA, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = oq
	if oq == eR {
		goto ax
	}
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[95])))
	a4 = Fn12689(m, FC)
	a = m.M
	if a4 == 0 {
		goto ax
	}
	FD = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[226])))
	FE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	os = *(*int32)(unsafe.Add(a, uint32(FE)+72))
	if os == 0 {
		goto fm
	}
	FF = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a4, or)
	a = m.M
	gx = FF
fn:
	if gx != 0 {
		goto fo
	}
	f = 595
	e = r
	g = eR
	h = Y
	i = a4
	j = s
	k = q
	l = b
	goto a
fm:
	FG = m.Env.PyObject_GetAttr(m, a4, or)
	a = m.M
	gx = FG
	goto fn
fo:
	ot = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ot {
		goto bC
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ou
	if ou != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bC:
	FH = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(FH)+8)) = gx
	FI = m.G2
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = FI + 7844
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FK = m.G9
	FL = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[227])))
	if FJ != FK {
		goto fp
	}
	FM = m.Env.PyDict_SetItem(m, b, ov, Y)
	a = m.M
	ow = FM
fq:
	ox = 0
	if ox <= ow {
		goto fr
	}
	f = 595
	e = r
	g = 0
	h = Y
	i = ox
	j = s
	k = q
	l = b
	goto a
fp:
	FN = m.Env.PyObject_SetItem(m, b, ov, Y)
	a = m.M
	ow = FN
	goto fq
fr:
	oy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < oy {
		goto bD
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = oz
	if oz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bD:
	gy = 0
	dE = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[228])))
	FP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[102])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[64])))
	FR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[229])))
	aw = Fn12693(m, dE+881856, gy, FO, gy, FP, FQ, FR)
	a = m.M
	if aw == 0 {
		oA = 0
		f = 600
		e = r
		g = gy
		h = oA
		i = oA
		j = s
		k = q
		l = b
		goto a
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	FT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(aw)+64)) = gz
	oB = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < oB {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = oB + 1
fs:
	FU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FV = m.G9
	FW = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[231])))
	if FU != FV {
		goto ft
	}
	FX = m.Env.PyDict_SetItem(m, b, oC, aw)
	a = m.M
	oD = FX
fu:
	oE = 0
	if oE <= oD {
		goto fv
	}
	f = 600
	e = r
	g = 0
	h = aw
	i = oE
	j = s
	k = q
	l = b
	goto a
ft:
	FY = m.Env.PyObject_SetItem(m, b, oC, aw)
	a = m.M
	oD = FY
	goto fu
fv:
	oF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oF {
		goto bE
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oG
	if oG != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bE:
	gA = 0
	dF = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[232])))
	F0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[102])))
	F1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[64])))
	F2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[233])))
	a5 = Fn12693(m, dF+881872, gA, FZ, gA, F0, F1, F2)
	a = m.M
	if a5 == 0 {
		oH = 0
		f = 614
		e = r
		g = gA
		h = oH
		i = oH
		j = s
		k = q
		l = b
		goto a
	}
	F3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F5 = m.G9
	F6 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[234])))
	if F4 != F5 {
		goto fw
	}
	F7 = m.Env.PyDict_SetItem(m, b, oI, a5)
	a = m.M
	oJ = F7
fx:
	oK = 0
	if oK <= oJ {
		goto fy
	}
	f = 614
	e = r
	g = 0
	h = a5
	i = oK
	j = s
	k = q
	l = b
	goto a
fw:
	F8 = m.Env.PyObject_SetItem(m, b, oI, a5)
	a = m.M
	oJ = F8
	goto fx
fy:
	oL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oL {
		goto bF
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oM
	if oM != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bF:
	gB = 0
	dG = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[235])))
	Ga = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[102])))
	Gb = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[64])))
	Gc = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[236])))
	a6 = Fn12693(m, dG+881888, gB, F9, gB, Ga, Gb, Gc)
	a = m.M
	if a6 == 0 {
		oN = 0
		f = 619
		e = r
		g = gB
		h = oN
		i = oN
		j = s
		k = q
		l = b
		goto a
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gf = m.G9
	Gg = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[237])))
	if Ge != Gf {
		goto fz
	}
	Gh = m.Env.PyDict_SetItem(m, b, oO, a6)
	a = m.M
	oP = Gh
fA:
	oQ = 0
	if oQ <= oP {
		goto fB
	}
	f = 619
	e = r
	g = 0
	h = a6
	i = oQ
	j = s
	k = q
	l = b
	goto a
fz:
	Gi = m.Env.PyObject_SetItem(m, b, oO, a6)
	a = m.M
	oP = Gi
	goto fA
fB:
	oR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oR {
		goto bG
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oS
	if oS != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bG:
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[190])))
	a7 = Fn12697(m, r, Gk, q, b)
	a = m.M
	if a7 == 0 {
		K = dr
		L = r
		N = 0
		O = s
		P = q
		Q = b
		goto e
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	Fn12698(m, s, a7)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oT {
		goto bH
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oU
	if oU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bH:
	oV = 0
	oW = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[64])))
	Gn = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[190])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, a7)
	a = m.M
	if Go < oV {
		K = dr
		L = r
		N = a7
		O = oV
		P = q
		Q = b
		goto e
	}
	oX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oX {
		goto bI
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oY
	if oY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bI:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < oZ {
		goto bJ
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o0
	if o0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < o1 {
		goto bK
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = o2
	if o2 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bK:
	o3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < o3 {
		goto bL
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = o4
	if o4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[111])))
	a8 = Fn12689(m, Gq)
	a = m.M
	if a8 == 0 {
		n = 1
		o = 629
		goto b
	}
	Gr = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[238])))
	Gs = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(Gs)+72))
	if o6 == 0 {
		goto fC
	}
	Gt = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, a8, o5)
	a = m.M
	ax = Gt
fD:
	if ax != 0 {
		goto fE
	}
	gC = 0
	es = 629
	et = gC
	eu = gC
	ev = a8
	ew = gC
	goto L
fC:
	Gu = m.Env.PyObject_GetAttr(m, a8, o5)
	a = m.M
	ax = Gu
	goto fD
fE:
	o7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < o7 {
		goto bM
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = o8
	if o8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bM:
	o9 = 630
	eS = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[111])))
	a9 = Fn12689(m, Gw)
	a = m.M
	if a9 == eS {
		A = o9
		B = ax
		C = eS
		goto c
	}
	Gx = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[239])))
	Gy = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Gy)+72))
	if pb == 0 {
		goto fF
	}
	Gz = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, a9, pa)
	a = m.M
	bY = Gz
fG:
	if bY == 0 {
		g9 = o9
		ha = ax
		hb = eS
		hc = a9
		goto v
	}
	pc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pc {
		goto bN
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pd
	if pd != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bY
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ax
	H = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if H != 0 {
		goto fH
	}
	pe = 0
	K = 629
	L = ax
	N = eS
	O = pe
	P = pe
	Q = bY
	goto e
fF:
	GA = m.Env.PyObject_GetAttr(m, a9, pa)
	a = m.M
	bY = GA
	goto fG
fH:
	pf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pf {
		goto bO
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pg
	if pg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bO:
	ph = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ph {
		goto bP
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pi
	if pi != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bP:
	pj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pj {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = pj + 1
fI:
	t = Fn12694(m, H)
	a = m.M
	if t == 0 {
		pk = 0
		es = 629
		et = pk
		eu = pk
		ev = H
		ew = H
		goto L
	}
	pl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pl {
		goto bQ
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pm
	if pm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	cA = 629
	v = Fn12695(m, t)
	a = m.M
	if v != 0 {
		goto ds
	}
	pn = cA
	po = t
	pp = H
	goto az
du:
	gE = 0
	dH = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[240])))
	GF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[102])))
	GG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[64])))
	GH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[241])))
	al = Fn12693(m, dH+881904, gE, GE, gE, GF, GG, GH)
	a = m.M
	if al != 0 {
		goto fJ
	}
	ui = 0
	uj = gE
fK:
	f = 632
	e = t
	g = 0
	h = d
	i = ui
	j = uj
	k = z
	l = v
	goto a
fJ:
	GI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	GJ = m.Env.PyList_Append(m, z, al)
	a = m.M
	GK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = gF
	pw = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pw {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = pw + 1
fL:
	GL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GM = m.G9
	GN = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[128])))
	if GL != GM {
		goto fM
	}
	GO = m.Env.PyDict_SetItem(m, d, px, al)
	a = m.M
	py = GO
fN:
	pz = 0
	if pz <= py {
		goto fO
	}
	ui = pz
	uj = al
	goto fK
fM:
	GP = m.Env.PyObject_SetItem(m, d, px, al)
	a = m.M
	py = GP
	goto fN
fO:
	pA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pA {
		goto bR
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pB
	if pB != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bR:
	gG = 0
	dI = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[242])))
	GR = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[102])))
	GS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64])))
	GT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[243])))
	ba = Fn12693(m, dI+881920, gG, GQ, gG, GR, GS, GT)
	a = m.M
	if ba != 0 {
		goto fP
	}
	ug = 0
	uh = gG
fQ:
	f = 682
	e = t
	g = 0
	h = d
	i = ug
	j = uh
	k = z
	l = v
	goto a
fP:
	GU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	GV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GW = m.G9
	GX = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[202])))
	if GV != GW {
		goto fR
	}
	GY = m.Env.PyDict_SetItem(m, d, pC, ba)
	a = m.M
	pD = GY
fS:
	pE = 0
	if pE <= pD {
		goto fT
	}
	ug = pE
	uh = ba
	goto fQ
fR:
	GZ = m.Env.PyObject_SetItem(m, d, pC, ba)
	a = m.M
	pD = GZ
	goto fS
fT:
	pF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pF {
		goto bS
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pG
	if pG != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bS:
	gH = 0
	dJ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[244])))
	Ha = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[102])))
	Hb = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[64])))
	Hc = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[245])))
	bb = Fn12693(m, dJ+881936, gH, G4, gH, Ha, Hb, Hc)
	a = m.M
	if bb != 0 {
		goto fU
	}
	ue = 0
	uf = gH
fV:
	f = 706
	e = t
	g = 0
	h = d
	i = ue
	j = uf
	k = z
	l = v
	goto a
fU:
	Hd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	He = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hf = m.G9
	Hg = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[246])))
	if He != Hf {
		goto fW
	}
	Hh = m.Env.PyDict_SetItem(m, d, pH, bb)
	a = m.M
	pI = Hh
fX:
	pJ = 0
	if pJ <= pI {
		goto fY
	}
	ue = pJ
	uf = bb
	goto fV
fW:
	Hi = m.Env.PyObject_SetItem(m, d, pH, bb)
	a = m.M
	pI = Hi
	goto fX
fY:
	pK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pK {
		goto bT
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pL
	if pL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bT:
	gI = 0
	dK = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[247])))
	Hk = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[102])))
	Hl = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[64])))
	Hm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[248])))
	bc = Fn12693(m, dK+881952, gI, Hj, gI, Hk, Hl, Hm)
	a = m.M
	if bc != 0 {
		goto fZ
	}
	uc = 0
	ud = gI
f0:
	f = 709
	e = t
	g = 0
	h = d
	i = uc
	j = ud
	k = z
	l = v
	goto a
fZ:
	Hn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Ho = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hp = m.G9
	Hq = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[205])))
	if Ho != Hp {
		goto f1
	}
	Hr = m.Env.PyDict_SetItem(m, d, pM, bc)
	a = m.M
	pN = Hr
f2:
	pO = 0
	if pO <= pN {
		goto f3
	}
	uc = pO
	ud = bc
	goto f0
f1:
	Hs = m.Env.PyObject_SetItem(m, d, pM, bc)
	a = m.M
	pN = Hs
	goto f2
f3:
	pP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pP {
		goto bU
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pQ
	if pQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bU:
	gJ = 0
	dL = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[249])))
	Hu = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[102])))
	Hv = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[64])))
	Hw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[250])))
	bd = Fn12693(m, dL+881968, gJ, Ht, gJ, Hu, Hv, Hw)
	a = m.M
	if bd != 0 {
		goto f4
	}
	ua = 0
	ub = gJ
f5:
	f = 718
	e = t
	g = 0
	h = d
	i = ua
	j = ub
	k = z
	l = v
	goto a
f4:
	Hx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hz = m.G9
	HA = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[251])))
	if Hy != Hz {
		goto f6
	}
	HB = m.Env.PyDict_SetItem(m, d, pR, bd)
	a = m.M
	pS = HB
f7:
	pT = 0
	if pT <= pS {
		goto f8
	}
	ua = pT
	ub = bd
	goto f5
f6:
	HC = m.Env.PyObject_SetItem(m, d, pR, bd)
	a = m.M
	pS = HC
	goto f7
f8:
	pU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pU {
		goto bV
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pV
	if pV != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bV:
	gK = 0
	dM = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[252])))
	HE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[102])))
	HF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	HG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[253])))
	be = Fn12693(m, dM+881984, gK, HD, gK, HE, HF, HG)
	a = m.M
	if be != 0 {
		goto f9
	}
	t8 = 0
	t9 = gK
ga:
	f = 753
	e = t
	g = 0
	h = d
	i = t8
	j = t9
	k = z
	l = v
	goto a
f9:
	HH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HJ = m.G9
	HK = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[254])))
	if HI != HJ {
		goto gb
	}
	HL = m.Env.PyDict_SetItem(m, d, pW, be)
	a = m.M
	pX = HL
gc:
	pY = 0
	if pY <= pX {
		goto gd
	}
	t8 = pY
	t9 = be
	goto ga
gb:
	HM = m.Env.PyObject_SetItem(m, d, pW, be)
	a = m.M
	pX = HM
	goto gc
gd:
	pZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pZ {
		goto bW
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = p0
	if p0 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bW:
	gL = 0
	dN = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[255])))
	HO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[102])))
	HP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[64])))
	HQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[256])))
	bf = Fn12693(m, dN+882000, gL, HN, gL, HO, HP, HQ)
	a = m.M
	if bf != 0 {
		goto ge
	}
	t6 = 0
	t7 = gL
gf:
	f = 781
	e = t
	g = 0
	h = d
	i = t6
	j = t7
	k = z
	l = v
	goto a
ge:
	HR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	HS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	HT = m.G9
	HU = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[257])))
	if HS != HT {
		goto gg
	}
	HV = m.Env.PyDict_SetItem(m, d, p1, bf)
	a = m.M
	p2 = HV
gh:
	p3 = 0
	if p3 <= p2 {
		goto gi
	}
	t6 = p3
	t7 = bf
	goto gf
gg:
	HW = m.Env.PyObject_SetItem(m, d, p1, bf)
	a = m.M
	p2 = HW
	goto gh
gi:
	p4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < p4 {
		goto bX
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = p5
	if p5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bX:
	gM = 0
	dO = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[258])))
	HY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[102])))
	HZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[64])))
	H0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[259])))
	bg = Fn12693(m, dO+882016, gM, HX, gM, HY, HZ, H0)
	a = m.M
	if bg != 0 {
		goto gj
	}
	t4 = 0
	t5 = gM
gk:
	f = 784
	e = t
	g = 0
	h = d
	i = t4
	j = t5
	k = z
	l = v
	goto a
gj:
	H1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H3 = m.G9
	H4 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[260])))
	if H2 != H3 {
		goto gl
	}
	H5 = m.Env.PyDict_SetItem(m, d, p6, bg)
	a = m.M
	p7 = H5
gm:
	p8 = 0
	if p8 <= p7 {
		goto gn
	}
	t4 = p8
	t5 = bg
	goto gk
gl:
	H6 = m.Env.PyObject_SetItem(m, d, p6, bg)
	a = m.M
	p7 = H6
	goto gm
gn:
	p9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < p9 {
		goto bY
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qa
	if qa != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bY:
	gN = 0
	dP = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[261])))
	H8 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[102])))
	H9 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[64])))
	Ia = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[262])))
	bh = Fn12693(m, dP+882032, gN, H7, gN, H8, H9, Ia)
	a = m.M
	if bh != 0 {
		goto gp
	}
	t2 = 0
	t3 = gN
gq:
	f = 793
	e = t
	g = 0
	h = d
	i = t2
	j = t3
	k = z
	l = v
	goto a
gp:
	Ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Id = m.G9
	Ie = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[214])))
	if Ic != Id {
		goto gr
	}
	If = m.Env.PyDict_SetItem(m, d, qb, bh)
	a = m.M
	qc = If
gs:
	qd = 0
	if qd <= qc {
		goto gt
	}
	t2 = qd
	t3 = bh
	goto gq
gr:
	Ig = m.Env.PyObject_SetItem(m, d, qb, bh)
	a = m.M
	qc = Ig
	goto gs
gt:
	qe = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qe {
		goto bZ
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qf
	if qf != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bZ:
	gO = 0
	dQ = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[263])))
	Ii = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[102])))
	Ij = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	Ik = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[264])))
	bi = Fn12693(m, dQ+882048, gO, Ih, gO, Ii, Ij, Ik)
	a = m.M
	if bi != 0 {
		goto gu
	}
	t0 = 0
	t1 = gO
gv:
	f = 796
	e = t
	g = 0
	h = d
	i = t0
	j = t1
	k = z
	l = v
	goto a
gu:
	Il = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(d)+4))
	In = m.G9
	Io = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[217])))
	if Im != In {
		goto gw
	}
	Ip = m.Env.PyDict_SetItem(m, d, qg, bi)
	a = m.M
	qh = Ip
gx:
	qi = 0
	if qi <= qh {
		goto gy
	}
	t0 = qi
	t1 = bi
	goto gv
gw:
	Iq = m.Env.PyObject_SetItem(m, d, qg, bi)
	a = m.M
	qh = Iq
	goto gx
gy:
	qj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qj {
		goto b0
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qk
	if qk != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b0:
	gP = 0
	dR = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[265])))
	Is = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[102])))
	It = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[64])))
	Iu = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[266])))
	bj = Fn12693(m, dR+882064, gP, Ir, gP, Is, It, Iu)
	a = m.M
	if bj == 0 {
		ql = 0
		f = 799
		e = t
		g = ql
		h = d
		i = ql
		j = gP
		k = z
		l = v
		goto a
	}
	Iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Iw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ix = m.G9
	Iy = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[220])))
	if Iw != Ix {
		goto gz
	}
	Iz = m.Env.PyDict_SetItem(m, d, qm, bj)
	a = m.M
	qn = Iz
gA:
	qo = 0
	if qo <= qn {
		goto gB
	}
	f = 799
	e = t
	g = 0
	h = d
	i = qo
	j = bj
	k = z
	l = v
	goto a
gz:
	IA = m.Env.PyObject_SetItem(m, d, qm, bj)
	a = m.M
	qn = IA
	goto gA
gB:
	qp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qp {
		goto b1
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qq
	if qq != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
b1:
	gQ = 0
	dS = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[267])))
	IC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[102])))
	ID = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[64])))
	IE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[268])))
	bk = Fn12693(m, dS+882080, gQ, IB, gQ, IC, ID, IE)
	a = m.M
	if bk != 0 {
		goto gC
	}
	tY = 0
	tZ = gQ
gD:
	f = 802
	e = t
	g = 0
	h = d
	i = tY
	j = tZ
	k = z
	l = v
	goto a
gC:
	IF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	IG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IH = m.G9
	II = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[131])))
	if IG != IH {
		goto gE
	}
	IJ = m.Env.PyDict_SetItem(m, d, qr, bk)
	a = m.M
	qs = IJ
gF:
	qt = 0
	if qt <= qs {
		goto gG
	}
	tY = qt
	tZ = bk
	goto gD
gE:
	IK = m.Env.PyObject_SetItem(m, d, qr, bk)
	a = m.M
	qs = IK
	goto gF
gG:
	qu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qu {
		goto b2
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qv
	if qv != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b2:
	gR = 0
	dT = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[269])))
	IM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[102])))
	IN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[64])))
	IO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[270])))
	Z = Fn12693(m, dT+882096, gR, IL, gR, IM, IN, IO)
	a = m.M
	if Z != 0 {
		goto gH
	}
	tW = 0
	tX = gR
gI:
	f = 807
	e = t
	g = 0
	h = d
	i = tW
	j = tX
	k = z
	l = v
	goto a
gH:
	IP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	dU = 0
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[225])))
	qw = m.Env.PyObject_CallObject(m, IR, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = qw
	if qw == dU {
		g8 = dU
		goto y
	}
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[95])))
	bl = Fn12689(m, IT)
	a = m.M
	if bl == 0 {
		g8 = dU
		goto y
	}
	IU = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[226])))
	IV = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(IV)+72))
	if qy == 0 {
		goto gJ
	}
	IW = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, bl, qx)
	a = m.M
	gS = IW
gK:
	if gS != 0 {
		goto gL
	}
	f = 807
	e = t
	g = bl
	h = d
	i = dU
	j = Z
	k = z
	l = v
	goto a
y:
	tW = g8
	tX = Z
	goto gI
gJ:
	IX = m.Env.PyObject_GetAttr(m, bl, qx)
	a = m.M
	gS = IX
	goto gK
gL:
	qz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qz {
		goto b3
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = qA
	if qA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b3:
	IY = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(IY)+8)) = gS
	IZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = IZ + 7845
	I0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I1 = m.G9
	I2 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[227])))
	if I0 != I1 {
		goto gM
	}
	I3 = m.Env.PyDict_SetItem(m, d, qB, Z)
	a = m.M
	qC = I3
gN:
	qD = 0
	if qC < qD {
		g8 = qD
		goto y
	}
	qE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qE {
		goto b4
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qF
	if qF != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b4:
	gT = 0
	dV = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[271])))
	I6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[102])))
	I7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[64])))
	I8 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[272])))
	bm = Fn12693(m, dV+882112, gT, I5, gT, I6, I7, I8)
	a = m.M
	if bm != 0 {
		goto gO
	}
	tU = 0
	tV = gT
gP:
	f = 812
	e = t
	g = 0
	h = d
	i = tU
	j = tV
	k = z
	l = v
	goto a
gM:
	I4 = m.Env.PyObject_SetItem(m, d, qB, Z)
	a = m.M
	qC = I4
	goto gN
gO:
	I9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jb = m.G9
	Jc = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[273])))
	if Ja != Jb {
		goto gQ
	}
	Jd = m.Env.PyDict_SetItem(m, d, qG, bm)
	a = m.M
	qH = Jd
gR:
	qI = 0
	if qI <= qH {
		goto gS
	}
	tU = qI
	tV = bm
	goto gP
gQ:
	Je = m.Env.PyObject_SetItem(m, d, qG, bm)
	a = m.M
	qH = Je
	goto gR
gS:
	qJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < qJ {
		goto b5
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = qK
	if qK != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b5:
	gU = 0
	dW = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[274])))
	Jg = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[102])))
	Jh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[64])))
	Ji = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[275])))
	ay = Fn12693(m, dW+882128, gU, Jf, gU, Jg, Jh, Ji)
	a = m.M
	if ay != 0 {
		goto gT
	}
	tS = 0
	tT = gU
gU:
	f = 815
	e = t
	g = 0
	h = d
	i = tS
	j = tT
	k = z
	l = v
	goto a
gT:
	Jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Jk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = gV
	qL = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qL {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = qL + 1
gV:
	Jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jm = m.G9
	Jn = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[231])))
	if Jl != Jm {
		goto gW
	}
	Jo = m.Env.PyDict_SetItem(m, d, qM, ay)
	a = m.M
	qN = Jo
gX:
	qO = 0
	if qO <= qN {
		goto gY
	}
	tS = qO
	tT = ay
	goto gU
gW:
	Jp = m.Env.PyObject_SetItem(m, d, qM, ay)
	a = m.M
	qN = Jp
	goto gX
gY:
	qP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qP {
		goto b6
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qQ
	if qQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b6:
	gW = 0
	dX = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[276])))
	Jr = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[102])))
	Js = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[64])))
	Jt = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[277])))
	az = Fn12693(m, dX+882144, gW, Jq, gW, Jr, Js, Jt)
	a = m.M
	if az != 0 {
		goto gZ
	}
	tQ = 0
	tR = gW
g0:
	f = 829
	e = t
	g = 0
	h = d
	i = tQ
	j = tR
	k = z
	l = v
	goto a
gZ:
	Ju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Jv = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = gX
	qR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < qR {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = qR + 1
g1:
	Jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Jx = m.G9
	Jy = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[234])))
	if Jw != Jx {
		goto g2
	}
	Jz = m.Env.PyDict_SetItem(m, d, qS, az)
	a = m.M
	qT = Jz
g3:
	qU = 0
	if qU <= qT {
		goto g4
	}
	tQ = qU
	tR = az
	goto g0
g2:
	JA = m.Env.PyObject_SetItem(m, d, qS, az)
	a = m.M
	qT = JA
	goto g3
g4:
	qV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qV {
		goto b7
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qW
	if qW != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b7:
	gY = 0
	dY = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[278])))
	JC = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[102])))
	JD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[64])))
	JE = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[279])))
	bn = Fn12693(m, dY+882160, gY, JB, gY, JC, JD, JE)
	a = m.M
	if bn != 0 {
		goto g5
	}
	tO = 0
	tP = gY
g6:
	f = 837
	e = t
	g = 0
	h = d
	i = tO
	j = tP
	k = z
	l = v
	goto a
g5:
	JF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	JG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	JH = m.G9
	JI = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[237])))
	if JG != JH {
		goto g7
	}
	JJ = m.Env.PyDict_SetItem(m, d, qX, bn)
	a = m.M
	qY = JJ
g8:
	qZ = 0
	if qZ <= qY {
		goto g9
	}
	tO = qZ
	tP = bn
	goto g6
g7:
	JK = m.Env.PyObject_SetItem(m, d, qX, bn)
	a = m.M
	qY = JK
	goto g8
g9:
	q0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < q0 {
		goto b8
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = q1
	if q1 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b8:
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[101])))
	bo = Fn12697(m, v, JM, t, d)
	a = m.M
	if bo == 0 {
		K = cA
		L = t
		N = d
		O = 0
		P = z
		Q = v
		goto e
	}
	JN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Fn12698(m, z, bo)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q2 {
		goto b9
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q3
	if q3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b9:
	q4 = 0
	q5 = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[64])))
	JP = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[101])))
	JQ = m.Env.PyDict_SetItem(m, JO, JP, bo)
	a = m.M
	if JQ < q4 {
		cH = cA
		cI = t
		cJ = d
		cK = bo
		cL = q4
		cM = v
		goto n
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < q6 {
		goto ca
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = q7
	if q7 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ca:
	q8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q8 {
		goto cb
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q9
	if q9 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cb:
	ra = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ra {
		goto cc
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = rb
	if rb != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cc:
	rc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rc {
		goto cd
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rd
	if rd != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cd:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[99])))
	bp = Fn12689(m, JS)
	a = m.M
	if bp == 0 {
		n = 1
		o = 847
		goto b
	}
	JT = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[280])))
	JU = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(JU)+72))
	if rf == 0 {
		goto ha
	}
	JV = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, bp, re)
	a = m.M
	bZ = JV
hb:
	if bZ != 0 {
		goto hc
	}
	A = 847
	B = bp
	C = 0
	goto c
ha:
	JW = m.Env.PyObject_GetAttr(m, bp, re)
	a = m.M
	bZ = JW
	goto hb
hc:
	rg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < rg {
		goto ce
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = rh
	if rh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bZ
	I = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if I == 0 {
		ri = 0
		eB = 847
		eC = ri
		eD = ri
		eE = bZ
		goto M
	}
	rj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rj {
		goto cf
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rk
	if rk != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cf:
	rl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rl {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = rl + 1
hd:
	eT = 847
	S = Fn12694(m, I)
	a = m.M
	if S == 0 {
		gZ = 0
		K = eT
		L = I
		N = gZ
		O = gZ
		P = gZ
		Q = I
		goto e
	}
	rm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rm {
		goto cg
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rn
	if rn != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cg:
	aa = Fn12695(m, S)
	a = m.M
	if aa == 0 {
		A = eT
		B = I
		C = S
		goto c
	}
	ro = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[281])))
	JX = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[102])))
	V = Fn12696(m, aa, S, rq, rq, JX, ro)
	a = m.M
	if V == 0 {
		cH = eT
		cI = I
		cJ = S
		cK = 0
		cL = ro
		cM = aa
		goto n
	}
	if S == I {
		goto he
	}
	rr = 0
	JY = m.G1
	JZ = m.Env.PyDict_SetItemString(m, V, JY+106098, I)
	a = m.M
	if JZ < rr {
		cH = eT
		cI = I
		cJ = S
		cK = V
		cL = rr
		cM = aa
		goto n
	}
he:
	rs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rs {
		goto ch
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rt
	if rt != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ch:
	g0 = 0
	dZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[282])))
	J1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[102])))
	J2 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[64])))
	J3 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[283])))
	bq = Fn12693(m, dZ+882176, g0, J0, g0, J1, J2, J3)
	a = m.M
	if bq == 0 {
		bC = 849
		bD = S
		bE = V
		bF = g0
		bG = aa
		goto l
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	J6 = m.G9
	J7 = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[284])))
	if J5 != J6 {
		goto hf
	}
	J8 = m.Env.PyDict_SetItem(m, V, ru, bq)
	a = m.M
	rv = J8
hg:
	rw = 0
	if rw <= rv {
		goto hh
	}
	K = 849
	L = bq
	N = S
	O = V
	P = rw
	Q = aa
	goto e
hf:
	J9 = m.Env.PyObject_SetItem(m, V, ru, bq)
	a = m.M
	rv = J9
	goto hg
hh:
	rx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < rx {
		goto ci
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ry
	if ry != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ci:
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[281])))
	b0 = Fn12697(m, aa, Kb, S, V)
	a = m.M
	if b0 == 0 {
		bC = 847
		bD = S
		bE = V
		bF = 0
		bG = aa
		goto l
	}
	Kc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	rz = 0
	rA = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[64])))
	Ke = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[281])))
	Kf = m.Env.PyDict_SetItem(m, Kd, Ke, b0)
	a = m.M
	if !(rz <= Kf) {
		K = 847
		L = b0
		N = S
		O = V
		P = rz
		Q = aa
		goto e
	}
	rB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rB {
		goto cj
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rC
	if rC != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cj:
	rD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rD {
		goto ck
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rE
	if rE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ck:
	rF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rF {
		goto cl
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rG
	if rG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cl:
	rH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < rH {
		goto cm
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = rI
	if rI != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cm:
	rJ = 0
	eU = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[67])))
	rK = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[285])))
	Kh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[102])))
	Ki = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[286])))
	T = Fn12696(m, rJ, Kg, rK, rK, Kh, Ki)
	a = m.M
	if T == 0 {
		n = 1
		o = 871
		goto b
	}
	rL = 883
	d0 = m.G1
	g1 = 0
	Kj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[287])))
	Kk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[102])))
	Kl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[64])))
	Km = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[288])))
	br = Fn12693(m, d0+882192, g1, Kj, g1, Kk, Kl, Km)
	a = m.M
	if br == g1 {
		aD = rL
		aE = T
		aF = rJ
		goto i
	}
	Kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Kp = m.G9
	Kq = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[289])))
	if Ko != Kp {
		goto hi
	}
	Kr = m.Env.PyDict_SetItem(m, T, rM, br)
	a = m.M
	rN = Kr
hj:
	rO = 0
	if rN < rO {
		g5 = rL
		g6 = rO
		g7 = br
		goto z
	}
	rP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rP {
		goto cn
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rQ
	if rQ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cn:
	rR = 888
	eV = 0
	d1 = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[290])))
	Ku = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[102])))
	Kv = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[64])))
	Kw = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[291])))
	bs = Fn12693(m, d1+882208, eV, Kt, eV, Ku, Kv, Kw)
	a = m.M
	if bs == eV {
		aD = rR
		aE = T
		aF = eV
		goto i
	}
	Kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Ky = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Kz = m.G9
	KA = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[292])))
	if Ky != Kz {
		goto hk
	}
	KB = m.Env.PyDict_SetItem(m, T, rS, bs)
	a = m.M
	rT = KB
hl:
	rU = 0
	if rT < rU {
		g5 = rR
		g6 = rU
		g7 = bs
		goto z
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rV {
		goto co
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rW
	if rW != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
co:
	rX = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[67])))
	KE = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[285])))
	rY = 871
	KF = m.G8
	b1 = Fn12697(m, KF, KE, KD, T)
	a = m.M
	if b1 == 0 {
		tM = rY
		tN = T
		goto cp
	}
	KG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	rZ = 0
	r0 = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[64])))
	KI = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[285])))
	KJ = m.Env.PyDict_SetItem(m, KH, KI, b1)
	a = m.M
	if KJ < rZ {
		g5 = rY
		g6 = rZ
		g7 = b1
		goto z
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r1 {
		goto cq
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r2
	if r2 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cq:
	r3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < r3 {
		goto cr
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = r4
	if r4 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cr:
	r5 = 0
	eW = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[67])))
	r6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[293])))
	KL = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	KM = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[294])))
	y = Fn12696(m, r5, KK, r6, r6, KL, KM)
	a = m.M
	if y != 0 {
		goto hm
	}
	n = 1
	o = 907
	goto b
hi:
	Ks = m.Env.PyObject_SetItem(m, T, rM, br)
	a = m.M
	rN = Ks
	goto hj
z:
	bC = g5
	bD = T
	bE = g6
	bF = 0
	bG = g7
	goto l
hk:
	KC = m.Env.PyObject_SetItem(m, T, rS, bs)
	a = m.M
	rT = KC
	goto hl
cp:
	aD = tM
	aE = tN
	aF = 0
	goto i
hm:
	r7 = 920
	d2 = m.G1
	g2 = 0
	KN = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[295])))
	KO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[102])))
	KP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[64])))
	KQ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[296])))
	bt = Fn12693(m, d2+882224, g2, KN, g2, KO, KP, KQ)
	a = m.M
	if bt == g2 {
		cF = r7
		cG = r5
		goto o
	}
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	KS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	KT = m.G9
	KU = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[128])))
	if KS != KT {
		goto hn
	}
	KV = m.Env.PyDict_SetItem(m, y, r8, bt)
	a = m.M
	r9 = KV
ho:
	sa = 0
	if r9 < sa {
		aA = r7
		aB = sa
		aC = bt
		goto j
	}
	sb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < sb {
		goto cs
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = sc
	if sc != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cs:
	d3 = 924
	eX = 0
	d4 = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[297])))
	KY = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[102])))
	KZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[64])))
	K0 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[298])))
	W = Fn12693(m, d4+882240, eX, KX, eX, KY, KZ, K0)
	a = m.M
	if W == eX {
		cF = d3
		cG = eX
		goto o
	}
	K1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	d5 = 0
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[225])))
	sd = m.Env.PyObject_CallObject(m, K3, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = sd
	if sd == d5 {
		aA = d3
		aB = d5
		aC = W
		goto j
	}
	K4 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[95])))
	bu = Fn12689(m, K5)
	a = m.M
	if bu == 0 {
		aA = d3
		aB = d5
		aC = W
		goto j
	}
	K6 = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[226])))
	K7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(K7)+72))
	if sf == 0 {
		goto hp
	}
	K8 = m.T0[sf].(func(*base.Module, int32, int32) int32)(m, bu, se)
	a = m.M
	g3 = K8
hq:
	if g3 != 0 {
		goto hr
	}
	bC = d3
	bD = y
	bE = bu
	bF = d5
	bG = W
	goto l
o:
	tL = 0
	bC = cF
	bD = y
	bE = tL
	bF = cG
	bG = tL
	goto l
hn:
	KW = m.Env.PyObject_SetItem(m, y, r8, bt)
	a = m.M
	r9 = KW
	goto ho
j:
	bC = aA
	bD = y
	bE = 0
	bF = aB
	bG = aC
	goto l
hp:
	K9 = m.Env.PyObject_GetAttr(m, bu, se)
	a = m.M
	g3 = K9
	goto hq
hr:
	sg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < sg {
		goto ct
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = sh
	if sh != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ct:
	La = *(*int32)(unsafe.Add(a, uint32(W)+56))
	*(*int32)(unsafe.Add(a, uint32(La)+8)) = g3
	Lb = m.G2
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = Lb + 7846
	Lc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Ld = m.G9
	Le = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[227])))
	if Lc != Ld {
		goto hs
	}
	Lf = m.Env.PyDict_SetItem(m, y, si, W)
	a = m.M
	sj = Lf
ht:
	sk = 0
	if sj < sk {
		aA = d3
		aB = sk
		aC = W
		goto j
	}
	sl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sl {
		goto cu
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sm
	if sm != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cu:
	sn = 932
	eY = 0
	d6 = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[299])))
	Li = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[102])))
	Lj = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	Lk = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[300])))
	bv = Fn12693(m, d6+882256, eY, Lh, eY, Li, Lj, Lk)
	a = m.M
	if bv == eY {
		cF = sn
		cG = eY
		goto o
	}
	Ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	Lm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Ln = m.G9
	Lo = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[289])))
	if Lm != Ln {
		goto hu
	}
	Lp = m.Env.PyDict_SetItem(m, y, so, bv)
	a = m.M
	sp = Lp
hv:
	sq = 0
	if sp < sq {
		aA = sn
		aB = sq
		aC = bv
		goto j
	}
	sr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < sr {
		goto cv
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ss
	if ss != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cv:
	st = 941
	eZ = 0
	d7 = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[301])))
	Ls = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[102])))
	Lt = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[64])))
	Lu = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[302])))
	bw = Fn12693(m, d7+882272, eZ, Lr, eZ, Ls, Lt, Lu)
	a = m.M
	if bw == eZ {
		cF = st
		cG = eZ
		goto o
	}
	Lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	Lw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lx = m.G9
	Ly = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[303])))
	if Lw != Lx {
		goto hw
	}
	Lz = m.Env.PyDict_SetItem(m, y, su, bw)
	a = m.M
	sv = Lz
hx:
	sw = 0
	if sv < sw {
		aA = st
		aB = sw
		aC = bw
		goto j
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < sx {
		goto cw
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = sy
	if sy != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cw:
	sz = 990
	e0 = 0
	d8 = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[304])))
	LC = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[102])))
	LD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[64])))
	LE = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[305])))
	bx = Fn12693(m, d8+882288, e0, LB, e0, LC, LD, LE)
	a = m.M
	if bx == e0 {
		cF = sz
		cG = e0
		goto o
	}
	LF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	LG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LH = m.G9
	LI = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[306])))
	if LG != LH {
		goto hy
	}
	LJ = m.Env.PyDict_SetItem(m, y, sA, bx)
	a = m.M
	sB = LJ
hz:
	sC = 0
	if sB < sC {
		aA = sz
		aB = sC
		aC = bx
		goto j
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < sD {
		goto cx
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = sE
	if sE != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cx:
	sF = 994
	e1 = 0
	d9 = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[307])))
	LM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[102])))
	LN = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[64])))
	LO = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[308])))
	by = Fn12693(m, d9+882304, e1, LL, e1, LM, LN, LO)
	a = m.M
	if by == e1 {
		cF = sF
		cG = e1
		goto o
	}
	LP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	LQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LR = m.G9
	LS = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[309])))
	if LQ != LR {
		goto hA
	}
	LT = m.Env.PyDict_SetItem(m, y, sG, by)
	a = m.M
	sH = LT
hB:
	sI = 0
	if sH < sI {
		aA = sF
		aB = sI
		aC = by
		goto j
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < sJ {
		goto cy
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = sK
	if sK != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cy:
	sL = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[67])))
	LW = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[293])))
	sM = 907
	LX = m.G8
	b2 = Fn12697(m, LX, LW, LV, y)
	a = m.M
	if b2 == 0 {
		tM = sM
		tN = y
		goto cp
	}
	LY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	sN = 0
	sO = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[64])))
	L0 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[293])))
	L3 = m.Env.PyDict_SetItem(m, LZ, L0, b2)
	a = m.M
	if L3 < sN {
		aA = sM
		aB = sN
		aC = b2
		goto j
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sP {
		goto cz
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sQ
	if sQ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cz:
	sR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sR {
		goto cA
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sS
	if sS != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cA:
	e2 = 0
	ea = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[310])))
	L7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[102])))
	Ma = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[64])))
	Mb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[311])))
	b3 = Fn12693(m, ea+882320, e2, L5, e2, L7, Ma, Mb)
	a = m.M
	if b3 != 0 {
		goto hC
	}
	n = 1
	o = 1012
	goto b
hs:
	Lg = m.Env.PyObject_SetItem(m, y, si, W)
	a = m.M
	sj = Lg
	goto ht
hu:
	Lq = m.Env.PyObject_SetItem(m, y, so, bv)
	a = m.M
	sp = Lq
	goto hv
hw:
	LA = m.Env.PyObject_SetItem(m, y, su, bw)
	a = m.M
	sv = LA
	goto hx
hy:
	LK = m.Env.PyObject_SetItem(m, y, sA, bx)
	a = m.M
	sB = LK
	goto hz
hA:
	LU = m.Env.PyObject_SetItem(m, y, sG, by)
	a = m.M
	sH = LU
	goto hB
hC:
	Mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	sT = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[64])))
	Me = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[310])))
	Mf = m.Env.PyDict_SetItem(m, Md, Me, b3)
	a = m.M
	if !(0 <= Mf) {
		aD = 1012
		aE = b3
		aF = e2
		goto i
	}
	sU = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sU {
		goto cB
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = sV
	if sV != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cB:
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[106])))
	bz = Fn12689(m, Mh)
	a = m.M
	if bz == 0 {
		n = 1
		o = 1024
		goto b
	}
	Mi = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[312])))
	Mj = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(Mj)+72))
	if sX == 0 {
		goto hD
	}
	Mk = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, bz, sW)
	a = m.M
	b4 = Mk
hE:
	if b4 != 0 {
		goto hF
	}
	aD = 1024
	aE = bz
	aF = e2
	goto i
hD:
	Ml = m.Env.PyObject_GetAttr(m, bz, sW)
	a = m.M
	b4 = Ml
	goto hE
hF:
	sY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sY {
		goto cC
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sZ
	if sZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = b4
	J = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if J == 0 {
		s0 = 0
		eB = 1024
		eC = s0
		eD = s0
		eE = b4
		goto M
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < s1 {
		goto cD
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = s2
	if s2 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cD:
	s3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < s3 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = s3 + 1
hG:
	ab = Fn12694(m, J)
	a = m.M
	if ab == 0 {
		s4 = 0
		bC = 1024
		bD = J
		bE = s4
		bF = s4
		bG = J
		goto l
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < s5 {
		goto cE
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = s6
	if s6 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cE:
	s7 = 0
	ac = Fn12695(m, ab)
	a = m.M
	if ac != 0 {
		goto hH
	}
	s8 = 0
	e4 = J
	e5 = s8
	e6 = s7
	e7 = s8
A:
	tK = 0
	f = 1024
	e = ab
	g = tK
	h = e4
	i = tK
	j = e5
	k = e6
	l = e7
	goto a
hH:
	g4 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[313])))
	Mm = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[102])))
	Mn = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[314])))
	X = Fn12696(m, ac, ab, s9, s9, Mm, Mn)
	a = m.M
	if X == 0 {
		e4 = J
		e5 = 0
		e6 = s7
		e7 = ac
		goto A
	}
	if ab == J {
		goto hI
	}
	ta = 0
	Mo = m.G1
	Mp = m.Env.PyDict_SetItemString(m, X, Mo+106098, J)
	a = m.M
	if Mp < ta {
		e4 = J
		e5 = X
		e6 = ta
		e7 = ac
		goto A
	}
hI:
	tb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < tb {
		goto cF
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = tc
	if tc != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cF:
	td = 1026
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[125])))
	b5 = Fn12689(m, Mr)
	a = m.M
	if b5 == 0 {
		te = 0
		K = td
		L = ab
		N = te
		O = X
		P = te
		Q = ac
		goto e
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Mt = m.G9
	Mu = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[315])))
	if Ms != Mt {
		goto hJ
	}
	Mv = m.Env.PyDict_SetItem(m, X, tf, b5)
	a = m.M
	tg = Mv
hK:
	th = 0
	if th <= tg {
		goto hL
	}
	cH = td
	cI = ab
	cJ = b5
	cK = X
	cL = th
	cM = ac
	goto n
hJ:
	Mw = m.Env.PyObject_SetItem(m, X, tf, b5)
	a = m.M
	tg = Mw
	goto hK
hL:
	ti = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ti {
		goto cG
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = tj
	if tj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cG:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[313])))
	b6 = Fn12697(m, ac, My, ab, X)
	a = m.M
	if b6 == 0 {
		e3 = 0
		f = 1024
		e = ab
		g = e3
		h = e3
		i = e3
		j = X
		k = e3
		l = ac
		goto a
	}
	Mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	tk = 0
	tl = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[64])))
	MB = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[313])))
	MC = m.Env.PyDict_SetItem(m, MA, MB, b6)
	a = m.M
	if !(tk <= MC) {
		e4 = b6
		e5 = X
		e6 = tk
		e7 = ac
		goto A
	}
	tm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < tm {
		goto cH
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = tn
	if tn != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cH:
	to = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < to {
		goto cI
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tp
	if tp != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cI:
	tq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < tq {
		goto cJ
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = tr
	if tr != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cJ:
	ts = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ts {
		goto cK
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tt
	if tt != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cK:
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[125])))
	cB = Fn12689(m, ME)
	a = m.M
	if cB == 0 {
		n = 1
		o = 1029
		goto b
	}
	tu = 0
	tv = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[64])))
	MG = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[316])))
	MH = m.Env.PyDict_SetItem(m, MF, MG, cB)
	a = m.M
	if !(tu <= MH) {
		A = 1029
		B = cB
		C = tu
		goto c
	}
	tw = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tw {
		goto cL
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = tx
	if tx != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cL:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[313])))
	cC = Fn12689(m, MJ)
	a = m.M
	if cC == 0 {
		n = 1
		o = 1030
		goto b
	}
	ty = 0
	tz = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[64])))
	ML = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[317])))
	MM = m.Env.PyDict_SetItem(m, MK, ML, cC)
	a = m.M
	if !(ty <= MM) {
		A = 1030
		B = cC
		C = ty
		goto c
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tA {
		goto cM
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = tB
	if tB != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cM:
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[316])))
	cD = Fn12689(m, MO)
	a = m.M
	if cD == 0 {
		n = 1
		o = 1031
		goto b
	}
	tC = 0
	tD = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[64])))
	MQ = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[318])))
	MR = m.Env.PyDict_SetItem(m, MP, MQ, cD)
	a = m.M
	if !(tC <= MR) {
		A = 1031
		B = cD
		C = tC
		goto c
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < tE {
		goto cN
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = tF
	if tF != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cN:
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		goto d
	}
	tG = 0
	tH = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[64])))
	MT = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[319])))
	MU = m.Env.PyDict_SetItem(m, MS, MT, cE)
	a = m.M
	if !(tG <= MU) {
		A = 1
		B = cE
		C = tG
		goto c
	}
	tI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < tI {
		goto k
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = tJ
	if tJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto k
cS:
	M2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M2 != 0 {
		goto k
	}
	M3 = m.G1
	M4 = m.G3
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)))
	m.Env.PyErr_SetString(m, M5, M3+20988)
	a = m.M
	goto k
cU:
	vz = 0
	goto cV
}
