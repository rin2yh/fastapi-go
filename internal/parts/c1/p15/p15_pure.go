//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p14"
	"unsafe"
)

func Fn4818(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, p, N, q, r, d, O, P, s, t, u, v, c, w, e int32
	var i, j, k, l, Q, b, R, x, n, y, z, A, B, C, D, f int32
	var E, F, G, H, I, J, g int32
	var K, L int64
	_ = O
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if p < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 16 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+852884+r<<2)+628))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 2542
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = b
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		I = b
		J = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = I
	goto a
b:
	E = m.G1
	Fn4721(m, E+31064, 163, E+3023)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = 0
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		g = H
		goto a
	}
	I = H
	J = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn4831(m *base.Module, l0 int32) int32 {
	a := m.M
	var xI, c, xJ, hP, xK, xL, xM, hQ, hR, eL, ge, hS, hT, hU, hV, hW int32
	var hX, gf, xN, xO, xP, xQ, gg, gh, hY, xR, hZ, gi, xS, h0, xT, h1 int32
	var h2, h3, h4, h5, h6, h7, gj, J, c5, h8, h9, gk, xU, xV, cG, eM int32
	var b7, xW, xX, ia, ib, xY, ic, id, gl, c6, xZ, x0, gm, eN, gn, gp int32
	var eO, eP, gq, gr, eQ, gs, x1, x2, ie, ig, eR, x3, eS, ih, ii, x4 int32
	var ij, ik, gt, eT, il, x5, im, in, gu, gv, io, ip, iq, ir, is, gw int32
	var it, iu, x6, x7, x8, iv, x9, iw, ya, c7, gx, yb, yc, ix, iy, iz int32
	var iA, yd, ye, iB, c8, iC, iD, iE, iF, yf, yg, iG, yh, yi, gy, yj int32
	var iH, yk, yl, ym, gz, yn, yo, yp, yq, gA, yr, ys, iI, yt, yu, yv int32
	var yw, yx, yy, yz, yA, yB, yC, yD, ao, yE, yF, iJ, cH, iK, iL, yG int32
	var yH, yI, iM, iN, gB, yJ, yK, cI, iO, yL, yM, yN, iP, iQ, gC, yO int32
	var yP, cJ, iR, yQ, yR, yS, iS, iT, gD, yT, yU, cK, iU, yV, yW, yX int32
	var iV, iW, gE, yY, yZ, cL, iX, y0, y1, y2, iY, iZ, gF, y3, y4, cM int32
	var i0, y5, y6, y7, i1, i2, y8, gG, b8, y9, i3, gH, i4, za, zb, zc int32
	var i5, i6, zd, ze, aY, zf, i7, zg, i8, zh, zi, aH, i9, ja, zj, jb int32
	var zk, jc, zl, zm, b9, jd, je, gI, jf, zn, zo, zp, jg, jh, zq, zr int32
	var aZ, zs, ji, zt, jj, zu, zv, aI, jk, jl, zw, jm, zx, jn, zy, zz int32
	var ca, jo, jp, jq, jr, zA, zB, zC, js, jt, zD, zE, a0, zF, ju, zG int32
	var jv, zH, zI, cb, jw, jx, jy, gJ, jz, zJ, cc, jA, cN, jB, jC, jD int32
	var jE, jF, gK, c9, zK, zL, zM, zN, cO, zO, cP, jG, jH, jI, jJ, jK int32
	var jL, zP, zQ, zR, jM, jN, zS, zT, a1, zU, jO, zV, jP, zW, zX, ap int32
	var jQ, jR, da, eU, zY, zZ, a2, z0, jS, z1, jT, z2, z3, a3, jU, jV int32
	var z4, z5, a4, jW, z6, jX, z7, jY, z8, z9, cd, jZ, j0, j1, j2, db int32
	var j3, j4, j5, j6, j7, Aa, Ab, cQ, j8, j9, ka, kb, kc, kd, Ac, Ad int32
	var Ae, ke, kf, dc, kg, Af, Ag, Ah, Ai, a5, Aj, Ak, gL, kh, ki, kj int32
	var Al, Am, An, kk, kl, gM, dd, Ao, Ap, Aq, Ar, ce, As, km, At, Au int32
	var Av, kn, ko, Aw, Ax, a6, Ay, kp, Az, kq, AA, AB, aq, kr, ks, eV int32
	var AC, AD, a7, AE, kt, AF, ku, AG, AH, aJ, kv, kw, AI, AJ, a8, AK int32
	var kx, AL, ky, AM, AN, cf, kz, kA, kB, kC, kD, de, kE, kF, kG, kH int32
	var AO, AP, a9, kI, kJ, kK, kL, AQ, kM, AR, kN, AS, AT, cg, kO, kP int32
	var kQ, kR, AU, AV, AW, kS, kT, AX, AY, ba, AZ, kU, A0, kV, A1, A2 int32
	var ar, kW, kX, df, eW, A3, A4, bb, A5, kY, A6, kZ, A7, A8, bc, k0 int32
	var k1, A9, Ba, bd, k2, Bb, k3, Bc, k4, Bd, Be, ch, k5, k6, k7, k8 int32
	var dg, k9, la, lb, lc, ld, Bf, Bg, be, le, lf, lg, lh, Bh, li, Bi int32
	var lj, Bj, Bk, ci, lk, ll, gN, lm, Bl, Bm, Bn, ln, lo, Bo, Bp, bf int32
	var Bq, lp, Br, lq, Bs, Bt, cj, lr, ls, D, lt, lu, lv, gO, d, eX int32
	var lw, lx, ly, e, gP, gQ, lz, Bu, Bv, b, lA, lB, Bw, Bx, lC, lD int32
	var By, Bz, lE, lF, lG, BA, BB, lH, lI, gR, lJ, dh, BC, BD, BE, BF int32
	var bg, BG, BH, gS, lK, lL, BI, BJ, BK, lM, lN, eY, gT, di, BL, BM int32
	var BN, BO, ck, BP, cl, lO, lP, BQ, BR, BS, lQ, BT, BU, lR, lS, lT int32
	var lU, eZ, gU, dj, BV, BW, BX, BY, cm, BZ, cn, lV, lW, B0, B1, B2 int32
	var lX, B3, B4, lY, lZ, l1, l2, e0, gV, dk, B5, B6, B7, B8, co, B9 int32
	var cp, l3, l4, Ca, Cb, Cc, l5, Cd, Ce, l6, l7, l8, l9, e1, gW, dl int32
	var Cf, Cg, Ch, Ci, cq, Cj, cr, ma, mb, Ck, Cl, Cm, mc, Cn, Co, md int32
	var me, mf, mg, e2, mh, dm, Cp, Cq, Cr, Cs, bh, Ct, Cu, Cv, Cw, mi int32
	var Cx, Cy, mj, mk, ml, mm, e3, mn, dn, Cz, CA, CB, CC, bi, CD, CE int32
	var CF, CG, mo, CH, CI, mp, mq, mr, ms, e4, mt, do, CJ, CK, CL, CM int32
	var aK, CN, CO, gX, mu, CP, CQ, CR, mv, CS, CT, mw, mx, my, mz, e5 int32
	var gY, dp, CU, CV, CW, CX, cR, CY, mA, CZ, C0, cs, mB, mC, C1, C2 int32
	var C3, mD, C4, C5, mE, mF, mG, mH, e6, gZ, dq, C6, C7, C8, C9, cS int32
	var Da, mI, Db, Dc, ct, mJ, mK, Dd, De, Df, mL, Dg, Dh, mM, mN, mO int32
	var mP, e7, mQ, dr, Di, Dj, Dk, Dl, bj, Dm, Dn, Do, Dp, mR, Dq, Dr int32
	var mS, mT, mU, mV, e8, mW, ds, Ds, Dt, Du, Dv, bk, Dw, Dx, Dy, Dz int32
	var mX, DA, DB, mY, mZ, m0, m1, e9, m2, dt, DC, DD, DE, DF, bl, DG int32
	var DH, DI, DJ, m3, DK, DL, m4, m5, m6, m7, fa, m8, du, DM, DN, DO int32
	var DP, bm, DQ, DR, DS, DT, m9, DU, DV, na, nb, nc, nd, fb, ne, dv int32
	var DW, DX, DY, DZ, bn, D0, D1, D2, D3, nf, D4, D5, ng, nh, ni, nj int32
	var fc, nk, dw, D6, D7, D8, D9, aL, Ea, Eb, g0, nl, Ec, Ed, Ee, nm int32
	var Ef, Eg, nn, no, np, nq, fd, nr, dx, Eh, Ei, Ej, Ek, bo, El, Em int32
	var En, Eo, ns, Ep, Eq, nt, fe, nu, nv, Er, Es, nw, Et, Eu, nx, ny int32
	var aM, Ev, Ew, nz, Ex, Ey, nA, cu, N, Ez, EA, bp, EB, nB, EC, nC int32
	var ED, EE, cv, nD, nE, cT, nF, nG, nH, nI, y, nJ, nK, nL, nM, nN int32
	var EF, EG, nO, nP, ff, nQ, EH, nR, g1, nS, nT, dy, EI, EJ, EK, EL int32
	var g2, nU, nV, EM, EN, EO, fg, nW, g3, nX, nY, nZ, g4, dz, dA, n0 int32
	var n1, O, n2, n3, EP, g5, bq, dB, EQ, ER, n4, n5, n6, n7, n8, as int32
	var ah, ES, ET, EU, n9, EV, EW, oa, ob, oc, od, EX, EY, EZ, oe, E0 int32
	var E1, of, og, oh, oi, fh, oj, dC, E2, E3, E4, E5, br, E6, E7, E8 int32
	var E9, ok, Fa, Fb, ol, cU, om, on, Fc, Fd, oo, Fe, Ff, op, oq, at int32
	var Fg, Fh, or, Fi, Fj, os, bs, au, Fk, Fl, bt, Fm, ot, Fn, ou, Fo int32
	var Fp, cw, ov, ow, cV, ox, oy, oz, oA, E, oB, oC, oD, oE, oF, Fq int32
	var Fr, oG, oH, fi, oI, Fs, oJ, g6, oK, oL, dD, Ft, Fu, Fv, Fw, g7 int32
	var oM, oN, Fx, Fy, Fz, fj, oO, g8, oP, g9, oQ, oR, dE, dF, oS, oT int32
	var P, oU, oV, FA, ha, bu, dG, oW, FB, FC, oX, oY, oZ, o0, o1, ai int32
	var av, FD, FE, FF, o2, FG, FH, o3, o4, o5, o6, FI, FJ, FK, o7, FL int32
	var FM, o8, o9, pa, pb, fk, pc, dH, FN, FO, FP, FQ, bv, FR, FS, FT int32
	var FU, pd, FV, FW, pe, cW, pf, pg, FX, FY, ph, FZ, F0, pi, pj, aw int32
	var F1, F2, pk, F3, F4, pl, bw, ax, F5, F6, bx, F7, pm, F8, pn, F9 int32
	var Ga, cx, po, pp, cX, pq, pr, ps, pt, F, pu, pv, pw, px, py, Gb int32
	var Gc, pz, pA, fl, pB, Gd, pC, hb, pD, pE, dI, Ge, Gf, Gg, Gh, hc int32
	var pF, pG, Gi, Gj, Gk, fm, pH, hd, pI, he, pJ, pK, dJ, dK, pL, pM int32
	var Q, pN, pO, Gl, hf, by, dL, pP, Gm, Gn, pQ, pR, pS, pT, pU, aj int32
	var ay, Go, Gp, Gq, pV, Gr, Gs, pW, pX, pY, pZ, Gt, Gu, Gv, p0, Gw int32
	var Gx, p1, p2, p3, p4, fn, p5, dM, Gy, Gz, GA, GB, bz, GC, GD, GE int32
	var GF, p6, GG, GH, p7, fo, p8, p9, GI, GJ, qa, GK, GL, qb, qc, aN int32
	var GM, GN, qd, GO, GP, qe, cy, R, GQ, GR, bA, GS, qf, GT, qg, GU int32
	var GV, cz, qh, qi, cY, qj, qk, ql, qm, z, qn, qo, qp, qq, qr, GW int32
	var GX, qs, qt, fp, qu, GY, qv, hg, qw, qx, dN, GZ, G4, G5, Ha, hh int32
	var qy, qz, Hb, Hc, Hd, fq, qA, hi, qB, qC, qD, hj, dO, dP, qE, qF int32
	var S, qG, qH, He, hk, bB, dQ, Hf, Hg, qI, qJ, qK, qL, qM, az, ak int32
	var Hh, Hi, Hj, qN, Hk, Hl, qO, qP, qQ, qR, Hm, Hn, Ho, qS, Hp, Hq int32
	var qT, qU, qV, qW, fr, qX, dR, Hr, Hs, Ht, Hu, bC, Hv, Hw, Hx, Hy int32
	var qY, Hz, HA, qZ, fs, q0, q1, HB, HC, q2, HD, HE, q3, q4, aO, K int32
	var HF, HG, bD, HH, q5, HI, q6, HJ, HK, bE, q7, q8, q9, HL, HM, ra int32
	var HN, HO, rb, dS, HP, A, rc, rd, re, rf, rg, rh, ri, HQ, HR, rj int32
	var rk, ft, rl, HS, rm, hl, rn, ro, dT, HT, HU, HV, HW, hm, rp, rq int32
	var HX, HY, HZ, fu, rr, hn, rs, rt, ho, ru, dU, dV, rv, rw, T, rx int32
	var ry, H0, hp, bF, dW, rz, H1, H2, rA, rB, rC, rD, rE, al, aA, H3 int32
	var H4, H5, rF, H6, H7, rG, rH, rI, rJ, H8, H9, Ia, rK, Ib, Ic, rL int32
	var rM, rN, rO, fv, rP, dX, Id, Ie, If, Ig, bG, Ih, Ii, Ij, Ik, rQ int32
	var Il, Im, rR, fw, rS, rT, In, Io, rU, Ip, Iq, rV, rW, bH, U, Ir int32
	var Is, cA, fx, fy, fz, rX, It, Iu, rY, Iv, Iw, rZ, dY, Ix, B, r0 int32
	var r1, r2, r3, r4, r5, r6, Iy, Iz, r7, r8, fA, r9, IA, sa, hq, sb int32
	var sc, dZ, IB, IC, ID, IE, hr, sd, se, IF, IG, IH, fB, sf, hs, sg int32
	var sh, ht, si, d0, d1, sj, sk, V, sl, sm, II, hu, bI, d2, IJ, IK int32
	var sn, so, sp, sq, sr, am, aB, IL, IM, IN, ss, IO, IP, st, su, sv int32
	var sw, IQ, IR, IS, sx, IT, IU, sy, sz, sA, sB, fC, sC, d3, IV, IW int32
	var IX, IY, bJ, IZ, I0, I1, I2, sD, I3, I4, sE, fD, sF, sG, I5, I6 int32
	var sH, I7, I8, sI, sJ, bK, W, I9, Ja, bL, Jb, sK, Jc, sL, Jd, Je int32
	var cB, sM, sN, Jf, Jg, sO, Jh, Ji, sP, d4, Jj, C, sQ, sR, sS, sT int32
	var sU, sV, sW, sX, Jk, Jl, sY, sZ, fE, s0, Jm, s1, hv, s2, s3, d5 int32
	var Jn, Jo, Jp, Jq, hw, s4, s5, Jr, Js, Jt, fF, s6, hx, s7, s8, s9 int32
	var hy, d6, d7, ta, tb, X, tc, td, Ju, hz, bM, d8, te, Jv, Jw, tf int32
	var tg, th, ti, tj, aC, an, Jx, Jy, Jz, tk, JA, JB, tl, tm, tn, to int32
	var JC, JD, JE, tp, JF, JG, tq, tr, ts, tt, fG, tu, d9, JH, JI, JJ int32
	var JK, aP, JL, JM, hA, tv, JN, JO, JP, tw, JQ, JR, tx, ty, tz, tA int32
	var fH, tB, ea, JS, JT, JU, JV, aQ, JW, JX, hB, tC, JY, JZ, J0, tD int32
	var J1, J2, tE, tF, tG, tH, fI, tI, eb, J3, J4, J5, J6, bN, J7, J8 int32
	var J9, Ka, tJ, Kb, Kc, tK, tL, tM, tN, fJ, tO, ec, Kd, Ke, Kf, Kg int32
	var bO, Kh, Ki, Kj, Kk, tP, Kl, Km, tQ, tR, tS, tT, fK, tU, ed, Kn int32
	var Ko, Kp, Kq, bP, Kr, Ks, Kt, Ku, tV, Kv, Kw, tW, tX, tY, tZ, fL int32
	var fM, ee, Kx, Ky, Kz, KA, L, KB, fN, KC, KD, t0, KE, KF, bQ, KG int32
	var t1, KH, t2, KI, KJ, hC, t3, t4, KK, KL, KM, KN, KO, t5, KP, KQ int32
	var t6, t7, t8, t9, fO, ua, ef, KR, KS, KT, KU, bR, KV, KW, KX, KY int32
	var ub, KZ, K0, uc, ud, ue, uf, fP, ug, eg, K1, K2, K3, K4, bS, K5 int32
	var K6, K7, K8, uh, K9, La, ui, uj, uk, ul, fQ, um, eh, Lb, Lc, Ld int32
	var Le, bT, Lf, Lg, Lh, Li, un, Lj, Lk, uo, up, uq, ur, fR, us, ei int32
	var Ll, Lm, Ln, Lo, aR, Lp, Lq, hD, ut, Lr, Ls, Lt, uu, Lu, Lv, uv int32
	var uw, ux, uy, fS, uz, ej, Lw, Lx, Ly, Lz, bU, LA, LB, LC, LD, uA int32
	var LE, LF, uB, uC, uD, uE, fT, uF, ek, LG, LH, LI, LJ, bV, LK, LL int32
	var LM, LN, uG, LO, LP, uH, uI, uJ, uK, fU, uL, el, LQ, LR, LS, LT int32
	var bW, LU, LV, LW, LX, uM, LY, LZ, uN, uO, uP, uQ, fV, uR, em, L0 int32
	var L3, L5, L7, bX, Ma, Mb, Mc, Md, uS, Me, Mf, uT, uU, uV, uW, fW int32
	var uX, en, Mg, Mh, Mi, Mj, bY, Mk, Ml, Mm, Mn, uY, Mo, Mp, uZ, u0 int32
	var u1, u2, fX, u3, eo, Mq, Mr, Ms, Mt, bZ, Mu, Mv, Mw, Mx, u4, My int32
	var Mz, u5, u6, u7, u8, fY, u9, ep, MA, MB, MC, MD, b0, ME, MF, MG int32
	var MH, va, MI, MJ, vb, vc, vd, ve, fZ, vf, eq, MK, ML, MM, MN, b1 int32
	var MO, MP, MQ, MR, vg, MS, MT, vh, vi, vj, vk, f0, vl, er, MU, MV int32
	var MW, MX, b2, MY, MZ, M0, M1, vm, M2, M3, vn, vo, vp, vq, vr, f1 int32
	var vs, es, M4, M5, M6, M7, b3, M8, M9, Na, Nb, vt, Nc, Nd, vu, vv int32
	var vw, vx, vy, f2, vz, et, Ne, Nf, Ng, Nh, b4, Ni, Nj, Nk, Nl, vA int32
	var Nm, Nn, vB, vC, vD, vE, vF, vG, No, Np, cC, vH, Nq, vI, vJ, Nr int32
	var Ns, Nt, vK, vL, vM, vN, vO, vP, vQ, vR, aD, hE, vS, Nu, Nv, Nw int32
	var vT, Nx, Ny, Nz, vU, NA, NB, NC, vV, vW, hF, hG, Y, Z, hH, vX int32
	var vY, vZ, v0, v1, ND, v2, v3, NE, NF, NG, v4, v5, v6, v7, NH, v8 int32
	var v9, NI, NJ, NK, wa, wb, wc, wd, we, wf, wg, wh, NL, wi, wj, NM int32
	var NN, NO, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, NP, wu, wv, NQ int32
	var NR, NS, ww, wx, wy, wz, wA, NT, wB, wC, NU, NV, NW, f3, wD, wE int32
	var wF, wG, wH, NX, wI, wJ, NY, NZ, N0, f4, wK, hI, hJ, hK, wL, wM int32
	var wN, wO, wP, N1, wQ, wR, N2, N3, N4, b5, b6, wS, w, x, t, u int32
	var v, wT, aE, aF, aG, wU, aS, aT, aU, wV, o, p, q, wW, f5, f6 int32
	var f7, f8, cZ, c0, c1, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, G, H, I, eu int32
	var f, g, h, i, j, k, l, n, xk, xl, aa, ab, ac, ad, ae, af int32
	var ag, xm, xn, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, xo int32
	var xp, eH, cD, eI, eJ, eK, xq, xr, f9, ga, gb, gc, xs, xt, c2, c3 int32
	var c4, aV, aW, aX, xu, xv, cE, cF, xw, xx, xy, N5, N6, N7, hL, hM int32
	var xz, xA, xB, xC, r, s, N8, xD, N9, Oa, hN, xE, gd, Ob, xF, xG int32
	var Oc, Od, Oe, Of, Og, Oh, xH, hO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xR, zO, Aj, As, BG, BP, BZ, B9, Cj, Ct, CD, CN, CY, Da, Dm, Dw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DG, DQ, D0, Ea, El, EL, EO, E6, Fw, Fz, FR, Gh, Gk, GC, Ha, Hd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Hv, HW, HZ, Ih, IE, IH, IZ, Jq, Jt, JL, JW, J7, Kh, Kr, KB, KV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K5, Lf, Lp, LA, LK, LU, Ma, Mk, Mu, ME, MO, MY, M8, Ni, Nq, NG
	_, _, _, _, _, _ = NK, NO, NS, NW, N0, N4
	xI = m.G0
	c = xI - 592
	m.G0 = c
	xJ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[7])))
	if hP == 0 {
		goto dJ
	}
	if hP != l0 {
		goto dK
	}
	hO = 0
I:
	m.G0 = c + 592
	return hO
dJ:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hQ {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ + 1
dL:
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[7]))) = l0
	eL = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[8]))) = eL
	ge = 0
	if eL != 0 {
		goto dM
	}
	r = ge
	s = 1
c:
	N8 = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[7])))
	if xD == 0 {
		goto dN
	}
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[8])))
	if r^1|base.B2i32(Oa == 0) != 0 {
		gd = xD
		goto dO
	}
	hN = m.G1
	Fn4859(m, hN+18044, s, hN+1878)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[7])))
	if xE == 0 {
		goto k
	}
	gd = xE
dO:
	Ob = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[7]))) = 0
	xF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < xF {
		goto k
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = xG
	if xG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
k:
	Og = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[7])))
	if Oh != 0 {
		goto dP
	}
	xH = -1
dQ:
	hO = xH
	goto I
dK:
	xK = m.G1
	xL = m.G6
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	m.Env.PyErr_SetString(m, xM, xK+89495)
	a = m.M
	hO = -1
	goto I
dM:
	hS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < hS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = hS + 1
dR:
	hT = m.G1
	hU = m.Env.PyImport_AddModuleRef(m, hT+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[9]))) = hU
	if hU == 0 {
		r = ge
		s = 1
		goto c
	}
	hV = m.G1
	hW = m.Env.PyImport_AddModuleRef(m, hV+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[10]))) = hW
	if hW == 0 {
		r = ge
		s = 1
		goto c
	}
	hX = 0
	gf = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[7])))
	xO = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[9])))
	xP = m.Env.PyObject_SetAttrString(m, xN, gf+76223, xO)
	a = m.M
	if !(hX <= xP) {
		r = hX
		s = 1
		goto c
	}
	xQ = m.G7
	gg = *(*int32)(unsafe.Add(a, uint32(xQ)))
	if gg&-65536 == 51314688 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c+368))) = int32(uint32(gg) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+372))) = int32(uint32(gg)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = 64424509443
	gh = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = gh + 18049
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = gh + 49329
	hY = c + 384
	xR = m.Env.PyOS_snprintf(m, hY, int32(200), gh+66380, c+352)
	a = m.M
	hZ = 1
	gi = 0
	xS = m.Env.PyErr_WarnEx(m, gi, hY, hZ)
	a = m.M
	if xS < gi {
		r = gi
		s = hZ
		goto c
	}
dS:
	h0 = 0
	xT = m.G1
	h1 = m.Env.PyTuple_New(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[11]))) = h1
	if h1 == 0 {
		r = h0
		s = 1
		goto c
	}
	h2 = 0
	h3 = m.G1
	h4 = m.Env.PyBytes_FromStringAndSize(m, h3+95378, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[12]))) = h4
	if h4 == 0 {
		r = h2
		s = 1
		goto c
	}
	h5 = 0
	h6 = m.G1
	h7 = m.Env.PyUnicode_FromStringAndSize(m, h6+95378, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[13]))) = h7
	if h7 == 0 {
		r = h5
		s = 1
		goto c
	}
	gj = 0
	J = m.Env.PyBytes_FromStringAndSize(m, gj, int32(11545))
	a = m.M
	if J == gj {
		r = gj
		s = 1
		goto c
	}
	c5 = J + 16
	h8 = 0
	h9 = h8
	gk = h8
dT:
	xU = m.G1
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(xU+237744+gk))))
	cG = h9
	eM = xV | 65280
	b7 = gk + 1
dU:
	if eM&1 == 0 {
		goto dV
	}
	xW = m.G1
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(xW+237744+b7))))
	*(*uint8)(unsafe.Add(a, uint32(c5+cG))) = uint8(xX)
	ia = 1
	eO = cG + ia
	eP = b7 + ia
dW:
	if 11545 <= uint32(eO) {
		goto dX
	}
	if eM&512 == 0 {
		h9 = eO
		gk = eP
		goto dT
	}
	cG = eO
	eM = int32(uint32(eM) >> 1)
	b7 = eP
	goto dU
dX:
	if eP != 7120 {
		goto dY
	}
	gq = 0
	gr = gq
	eQ = gq
	gs = gq
dZ:
	x1 = m.G1
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(x1+236208+eQ))))
	ie = x2 & 1023
	ig = 0
	eR = m.Env.PyUnicode_DecodeUTF8(m, c5+gr, ie, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = eR
	if eR == ig {
		eS = eR
		goto J
	}
	if uint32(gs) < 43 {
		eS = eR
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, c+384)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	eS = x3
J:
	if eS != 0 {
		goto d0
	}
	ih = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ih {
		goto z
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ii
	if ii != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	r = 0
	s = 1
	goto c
dV:
	ib = b7 + 2
	xY = m.G1
	ic = xY + 237744 + b7
	id = int32(*(*int8)(unsafe.Add(a, uint32(ic))))
	gl = id & 255
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ic+1))))
	if id <= -1 {
		goto d1
	}
	gm = ib
	eN = c6
	gn = gl
K:
	gp = eN + 3
	if gp == 0 {
		goto d2
	}
	base.MemoryCopy(m, c5+cG, c5+(cG-(gn+eN))+-3, gp)
d2:
	eO = gp + cG
	eP = gm
	goto dW
d1:
	if !(base.I32_extend8_s(c6) < 0) {
		gm = ib
		eN = c6 & 31
		gn = c6<<2&384 + gl
		goto K
	}
	xZ = m.G1
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(xZ+237744+b7+2))))
	gm = b7 + 3
	eN = x0
	gn = c6<<7&16256 + gl
	goto K
L:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = xB
	s = xC
	goto c
dY:
	N5 = m.G1
	N6 = m.G6
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)))
	m.Env.PyErr_SetString(m, N7, N5+64509)
	a = m.M
	hL = 1
	hM = 0
	xz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < xz {
		r = hM
		s = hL
		goto c
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = xA
	if xA != 0 {
		r = hM
		s = hL
		goto c
	}
	xB = hM
	xC = hL
	goto L
d3:
	gt = ij
	eT = -180
d4:
	il = m.G1
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(il+237552+eT+180))))
	im = x5 & 1023
	in = m.Env.PyBytes_FromStringAndSize(m, c5+gt, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il+853604+eT+1924))) = in
	if in != 0 {
		goto d5
	}
	gu = 1
	gv = 0
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		r = gv
		s = gu
		goto c
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip == 0 {
		xB = gv
		xC = gu
		goto L
	}
	r = gv
	s = gu
	goto c
d0:
	x4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(x4+853604+eQ+400))) = eS
	ij = gr + ie
	ik = gs + 1
	if ik != 336 {
		gr = ij
		eQ = eQ + 4
		gs = ik
		goto dZ
	}
	goto d3
d6:
	ir = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ir {
		goto M
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = is
	if is != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	gw = 400
d7:
	it = 1
	iu = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6+853604+gw)))
	x8 = m.Env.PyObject_Hash(m, x7)
	a = m.M
	if x8 == -1 {
		r = iu
		s = it
		goto c
	}
	iv = gw + 4
	if iv != 1924 {
		gw = iv
		goto d7
	}
	x9 = m.G1
	iw = m.Env.PyFloat_FromDouble(m, float64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[14]))) = iw
	if iw == 0 {
		r = iu
		s = it
		goto c
	}
	ya = m.G1
	c7 = 0
	gx = ya + 855532
d8:
	if 8 < uint32(c7) {
		goto d9
	}
	yb = m.G1
	yc = int32(*(*int8)(unsafe.Add(a, uint32(yb+244865+c7))))
	iy = yc
ea:
	iz = m.Env.PyLong_FromLong(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx))) = iz
	if iz == 0 {
		goto z
	}
	iA = c7 + 1
	if iA != 11 {
		c7 = iA
		gx = gx + 4
		goto d8
	}
	yd = m.Env.PyErr_Occurred(m)
	a = m.M
	if yd != 0 {
		goto f
	}
	ye = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ye
	iB = 1
	c8 = m.Env.PyTuple_Pack(m, iB, c+336)
	a = m.M
	if c8 == 0 {
		goto eb
	}
	iC = m.G1
	iD = Fn4832(m, 0, iC+708288, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[15]))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iE {
		iG = iD
		goto ec
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iF
	if iF != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ed:
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[15])))
	iG = yg
ec:
	if iG != 0 {
		goto N
	}
eb:
	yh = m.Env.PyErr_Occurred(m)
	a = m.M
	if yh == 0 {
		goto N
	}
	r = iB
	s = 1
	goto c
d5:
	iq = eT + 4
	if iq != 0 {
		gt = gt + im
		eT = iq
		goto d4
	}
	goto d6
d9:
	if c7 == 10 {
		goto ee
	}
	ix = 16384
ef:
	iy = ix
	goto ea
ee:
	ix = 1000000
	goto ef
f:
	xy = 1
	r = xy
	s = xy
	goto c
N:
	yi = m.Env.PyErr_Occurred(m)
	a = m.M
	if yi != 0 {
		goto f
	}
	gy = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[15])))
	iH = Fn4832(m, yj, gy+708376, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[16]))) = iH
	if iH != 0 {
		goto eg
	}
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk != 0 {
		goto f
	}
eg:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[17])))
	if ym == 0 {
		goto eh
	}
	gz = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[7])))
	yo = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[18])))
	yp = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[19])))
	yq = m.Env.PyObject_SetAttr(m, yn, yo, yp)
	a = m.M
	if yq < 0 {
		goto f
	}
eh:
	gA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gA == 0 {
		goto f
	}
	yr = m.G1
	ys = m.Env.PyDict_GetItemString(m, gA, yr+18049)
	a = m.M
	if ys != 0 {
		goto ei
	}
	iI = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[7])))
	yu = m.Env.PyDict_SetItemString(m, gA, iI+18049, yt)
	a = m.M
	if yu < 0 {
		goto f
	}
ei:
	yv = Fn4833(m)
	a = m.M
	if yv < 0 {
		goto f
	}
	yw = Fn4834(m)
	a = m.M
	if yw < 0 {
		goto f
	}
	yx = Fn4835(m)
	a = m.M
	if yx < 0 {
		goto f
	}
	yy = Fn4836(m)
	a = m.M
	if yy < 0 {
		goto f
	}
	yz = Fn4837(m)
	a = m.M
	if yz < 0 {
		goto f
	}
	yA = Fn4838(m)
	a = m.M
	if yA < 0 {
		goto f
	}
	yB = Fn4839(m)
	a = m.M
	if yB < 0 {
		goto f
	}
	yC = Fn4840(m)
	a = m.M
	if yC < 0 {
		goto f
	}
	yD = Fn4841(m)
	a = m.M
	if yD < 0 {
		goto f
	}
	ao = 1
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[20])))
	iJ = 0
	cH = Fn4842(m, yF, iJ, iJ)
	a = m.M
	if cH == 0 {
		r = ao
		s = 6
		goto c
	}
	iK = 0
	iL = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[8])))
	yH = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[20])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, cH)
	a = m.M
	if iK <= yI {
		goto ej
	}
	G = cH
	H = 6
	I = iK
g:
	eu = 0
	f = G
	g = H
	h = eu
	i = I
	j = eu
	k = eu
	l = eu
	n = eu
a:
	xk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < xk {
		goto O
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = xl
	if xl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if k == 0 {
		ev = g
		ew = h
		ex = i
		ey = j
		ez = l
		eA = n
		goto A
	}
	aa = g
	ab = h
	ac = i
	ad = j
	ae = k
	af = l
	ag = n
j:
	xm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xm {
		ev = aa
		ew = ab
		ex = ac
		ey = ad
		ez = af
		eA = ag
		goto A
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xn
	if xn != 0 {
		ev = aa
		ew = ab
		ex = ac
		ey = ad
		ez = af
		eA = ag
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ev = aa
	ew = ab
	ex = ac
	ey = ad
	ez = af
	eA = ag
A:
	if eA == 0 {
		eH = ev
		cD = ew
		eI = ex
		eJ = ey
		eK = ez
		goto B
	}
	eB = ev
	eC = ew
	eD = ex
	eE = ey
	eF = ez
	eG = eA
P:
	xo = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < xo {
		eH = eB
		cD = eC
		eI = eD
		eJ = eE
		eK = eF
		goto B
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = xp
	if xp != 0 {
		eH = eB
		cD = eC
		eI = eD
		eJ = eE
		eK = eF
		goto B
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	eH = eB
	cD = eC
	eI = eD
	eJ = eE
	eK = eF
B:
	if cD == 0 {
		goto C
	}
	xq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < xq {
		goto C
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = xr
	if xr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
C:
	if eJ == 0 {
		c2 = eH
		c3 = eI
		c4 = eK
		goto p
	}
	f9 = eH
	ga = eI
	gb = eJ
	gc = eK
ek:
	xs = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < xs {
		c2 = f9
		c3 = ga
		c4 = gc
		goto p
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = xt
	if xt != 0 {
		c2 = f9
		c3 = ga
		c4 = gc
		goto p
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
	c2 = f9
	c3 = ga
	c4 = gc
p:
	if c4 == 0 {
		cE = c2
		cF = c3
		goto D
	}
	aV = c2
	aW = c3
	aX = c4
n:
	xu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xu {
		cE = aV
		cF = aW
		goto D
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xv
	if xv != 0 {
		cE = aV
		cF = aW
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	cE = aV
	cF = aW
D:
	if cF == 0 {
		r = ao
		s = cE
		goto c
	}
	xw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < xw {
		r = ao
		s = cE
		goto c
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = xx
	if xx != 0 {
		r = ao
		s = cE
		goto c
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	r = ao
	s = cE
	goto c
ej:
	iM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < iM {
		goto Q
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iN
	if iN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
Q:
	gB = 0
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[21])))
	cI = Fn4842(m, yK, gB, gB)
	a = m.M
	if cI == 0 {
		r = ao
		s = 7
		goto c
	}
	iO = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[8])))
	yM = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[21])))
	yN = m.Env.PyDict_SetItem(m, yL, yM, cI)
	a = m.M
	if !(0 <= yN) {
		G = cI
		H = 7
		I = gB
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iP {
		goto R
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iQ
	if iQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
R:
	gC = 0
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[22])))
	cJ = Fn4842(m, yP, gC, gC)
	a = m.M
	if cJ == 0 {
		r = ao
		s = 8
		goto c
	}
	iR = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[8])))
	yR = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[22])))
	yS = m.Env.PyDict_SetItem(m, yQ, yR, cJ)
	a = m.M
	if !(0 <= yS) {
		G = cJ
		H = 8
		I = gC
		goto g
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
S:
	gD = 0
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[23])))
	cK = Fn4842(m, yU, gD, gD)
	a = m.M
	if cK == 0 {
		r = ao
		s = 9
		goto c
	}
	iU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[8])))
	yW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[23])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, cK)
	a = m.M
	if !(0 <= yX) {
		G = cK
		H = 9
		I = gD
		goto g
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iV {
		goto T
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iW
	if iW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
T:
	gE = 0
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[24])))
	cL = Fn4842(m, yZ, gE, gE)
	a = m.M
	if cL == 0 {
		r = ao
		s = 10
		goto c
	}
	iX = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[8])))
	y1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[24])))
	y2 = m.Env.PyDict_SetItem(m, y0, y1, cL)
	a = m.M
	if !(0 <= y2) {
		G = cL
		H = 10
		I = gE
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	gF = 0
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[25])))
	cM = Fn4842(m, y4, gF, gF)
	a = m.M
	if cM == 0 {
		r = ao
		s = 11
		goto c
	}
	i0 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[8])))
	y6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[25])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, cM)
	a = m.M
	if !(0 <= y7) {
		G = cM
		H = 11
		I = gF
		goto g
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	y8 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[26])))
	b8 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b8 == 0 {
		r = 1
		s = 13
		goto c
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(y9))) = gG
	i3 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < i3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = i3 + 1
el:
	gH = 0
	i4 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[8])))
	zb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[27])))
	zc = m.Env.PyDict_SetItem(m, za, zb, b8)
	a = m.M
	if !(gH <= zc) {
		G = b8
		H = 13
		I = gH
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[25])))
	aY = Fn4843(m, ze)
	a = m.M
	if aY == 0 {
		r = 1
		s = 18
		goto c
	}
	zf = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[28])))
	zg = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(zg)+72))
	if i8 == 0 {
		goto em
	}
	zh = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aY, i7)
	a = m.M
	aH = zh
en:
	if aH == 0 {
		xi = aY
		xj = gH
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i9 {
		goto Y
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ja
	if ja != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	zj = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[29])))
	zk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(zk)+72))
	if jc == 0 {
		goto eo
	}
	zl = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, aH, jb)
	a = m.M
	b9 = zl
ep:
	if b9 != 0 {
		goto eq
	}
	f5 = 18
	f6 = 0
	f7 = aH
E:
	f8 = 0
	aa = f5
	ab = f8
	ac = f6
	ad = f8
	ae = f7
	af = f8
	ag = f8
	goto j
em:
	zi = m.Env.PyObject_GetAttr(m, aY, i7)
	a = m.M
	aH = zi
	goto en
X:
	G = xi
	H = 18
	I = xj
	goto g
eo:
	zm = m.Env.PyObject_GetAttr(m, aH, jb)
	a = m.M
	b9 = zm
	goto ep
Z:
	G = xg
	H = 21
	I = xh
	goto g
aa:
	r = 1
	s = 23
	goto c
ab:
	r = 1
	s = 56
	goto c
ac:
	xf = 0
	aa = xa
	ab = xf
	ac = xb
	ad = xf
	ae = xc
	af = xd
	ag = xe
	goto j
ad:
	w9 = 0
	xa = w6
	xb = w9
	xc = w7
	xd = w9
	xe = w8
	goto ac
ae:
	xa = w2
	xb = 0
	xc = w3
	xd = w4
	xe = w5
	goto ac
af:
	r = 1
	s = 142
	goto c
ag:
	w1 = 0
	eB = wX
	eC = wY
	eD = w1
	eE = wZ
	eF = w1
	eG = w0
	goto P
o:
	wX = cZ
	wY = c0
	wZ = 0
	w0 = c1
	goto ag
ah:
	r = 1
	s = 160
	goto c
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jd {
		goto ai
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = je
	if je != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ai:
	gI = 0
	jf = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[8])))
	zo = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[30])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, b9)
	a = m.M
	if zp < gI {
		xi = b9
		xj = gI
		goto X
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jg {
		goto aj
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jh
	if jh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aj:
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[25])))
	aZ = Fn4843(m, zr)
	a = m.M
	if aZ == 0 {
		r = 1
		s = 21
		goto c
	}
	zs = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[28])))
	zt = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(zt)+72))
	if jj == 0 {
		goto er
	}
	zu = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aZ, ji)
	a = m.M
	aI = zu
es:
	if aI == 0 {
		xg = aZ
		xh = gI
		goto Z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jk {
		goto ak
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jl
	if jl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	zw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[31])))
	zx = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(zx)+72))
	if jn == 0 {
		goto et
	}
	zy = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, aI, jm)
	a = m.M
	ca = zy
eu:
	if ca != 0 {
		goto ev
	}
	f5 = 21
	f6 = 0
	f7 = aI
	goto E
er:
	zv = m.Env.PyObject_GetAttr(m, aZ, ji)
	a = m.M
	aI = zv
	goto es
et:
	zz = m.Env.PyObject_GetAttr(m, aI, jm)
	a = m.M
	ca = zz
	goto eu
ev:
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto al
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
al:
	jq = 0
	jr = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[8])))
	zB = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[32])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, ca)
	a = m.M
	if zC < jq {
		xg = ca
		xh = jq
		goto Z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto am
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
am:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[20])))
	a0 = Fn4843(m, zE)
	a = m.M
	if a0 == 0 {
		goto aa
	}
	zF = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[33])))
	zG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(zG)+72))
	if jv == 0 {
		goto ew
	}
	zH = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, a0, ju)
	a = m.M
	cb = zH
ex:
	if cb != 0 {
		goto ey
	}
	jw = 0
	f9 = 23
	ga = jw
	gb = a0
	gc = jw
	goto ek
ew:
	zI = m.Env.PyObject_GetAttr(m, a0, ju)
	a = m.M
	cb = zI
	goto ex
ey:
	jx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jx {
		goto an
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jy
	if jy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = gJ
	jz = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = zJ
	cc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[35])))
	if cc == gJ {
		jF = cb
		goto ez
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jA {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jA + 1
eA:
	cN = m.Env.PyObject_Vectorcall(m, cb, c+388, int32(-2147483648), cc)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto ao
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ao:
	jD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jD {
		goto ap
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jE
	if jE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ap:
	if cN != 0 {
		goto eB
	}
	jF = 0
ez:
	c2 = 23
	c3 = gJ
	c4 = jF
	goto p
eB:
	gK = 0
	c9 = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	zL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[37])))
	zM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[8])))
	zN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[38])))
	cO = Fn4844(m, c9+707536, gK, zK, gK, zL, zM, zN)
	a = m.M
	if cO == 0 {
		cZ = 23
		c0 = gK
		c1 = cN
		goto o
	}
	zO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	cP = Fn4845(m, cN, c+388, -2147483647)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jG {
		goto aq
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jH
	if jH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aq:
	jI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jI {
		goto ar
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jJ
	if jJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ar:
	if cP == 0 {
		goto aa
	}
	jK = 0
	jL = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[8])))
	zQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[36])))
	zR = m.Env.PyDict_SetItem(m, zP, zQ, cP)
	a = m.M
	if !(jK <= zR) {
		G = cP
		H = 23
		I = jK
		goto g
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jM {
		goto as
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jN
	if jN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
as:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[24])))
	a1 = Fn4843(m, zT)
	a = m.M
	if a1 == 0 {
		goto ab
	}
	zU = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[39])))
	zV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(zV)+72))
	if jP == 0 {
		goto eC
	}
	zW = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, a1, jO)
	a = m.M
	ap = zW
eD:
	if ap != 0 {
		goto eE
	}
	aV = 56
	aW = 0
	aX = a1
	goto n
eC:
	zX = m.Env.PyObject_GetAttr(m, a1, jO)
	a = m.M
	ap = zX
	goto eD
eE:
	jQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jQ {
		goto at
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jR
	if jR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
at:
	da = 0
	eU = 68
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[24])))
	a2 = Fn4843(m, zZ)
	a = m.M
	if a2 == da {
		w6 = eU
		w7 = ap
		w8 = da
		goto ad
	}
	z0 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[40])))
	z1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(z1)+72))
	if jT == 0 {
		goto eF
	}
	z2 = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, a2, jS)
	a = m.M
	a3 = z2
eG:
	if a3 == 0 {
		w2 = eU
		w3 = ap
		w4 = a2
		w5 = da
		goto ae
	}
	jU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jU {
		goto au
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jV
	if jV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
au:
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[24])))
	a4 = Fn4843(m, z5)
	a = m.M
	if a4 != 0 {
		goto eH
	}
	jW = 0
	jZ = jW
	j0 = jW
eI:
	aa = eU
	ab = 0
	ac = jZ
	ad = a3
	ae = ap
	af = j0
	ag = da
	goto j
eF:
	z3 = m.Env.PyObject_GetAttr(m, a2, jS)
	a = m.M
	a3 = z3
	goto eG
eJ:
	j1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j1 {
		goto av
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = j2
	if j2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	db = Fn4846(m, a3, cd)
	a = m.M
	if db != 0 {
		goto eK
	}
	j3 = 0
	aa = eU
	ab = cd
	ac = j3
	ad = a3
	ae = ap
	af = j3
	ag = da
	goto j
eH:
	z6 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[41])))
	z7 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(z7)+72))
	if jY == 0 {
		goto eL
	}
	z8 = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, a4, jX)
	a = m.M
	cd = z8
eM:
	if cd != 0 {
		goto eJ
	}
	jZ = 0
	j0 = a4
	goto eI
eL:
	z9 = m.Env.PyObject_GetAttr(m, a4, jX)
	a = m.M
	cd = z9
	goto eM
eK:
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j4 {
		goto aw
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j5
	if j5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	j6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j6 {
		goto ax
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = j7
	if j7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	Aa = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Ab
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = db
	cQ = Fn4845(m, ap, c+388, -2147483646)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < j8 {
		goto ay
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = j9
	if j9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ay:
	ka = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ka {
		goto az
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kb
	if kb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	if cQ == 0 {
		goto ab
	}
	kc = 0
	kd = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[8])))
	Ad = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[43])))
	Ae = m.Env.PyDict_SetItem(m, Ac, Ad, cQ)
	a = m.M
	if !(kc <= Ae) {
		G = cQ
		H = 56
		I = kc
		goto g
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aA:
	dc = m.G1
	kg = 0
	Af = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[37])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[45])))
	a5 = Fn4844(m, dc+707552, kg, Af, kg, Ag, Ah, Ai)
	a = m.M
	if a5 == 0 {
		r = 1
		s = 73
		goto c
	}
	Aj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	Ak = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = gL
	kh = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < kh {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = kh + 1
eN:
	ki = 0
	kj = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[8])))
	Am = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[44])))
	An = m.Env.PyDict_SetItem(m, Al, Am, a5)
	a = m.M
	if !(ki <= An) {
		G = a5
		H = 73
		I = ki
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kk {
		goto aB
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kl
	if kl != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aB:
	gM = 0
	dd = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[37])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[8])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	ce = Fn4844(m, dd+707568, gM, Ao, gM, Ap, Aq, Ar)
	a = m.M
	if ce == 0 {
		r = 1
		s = 102
		goto c
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	km = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[8])))
	Au = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[47])))
	Av = m.Env.PyDict_SetItem(m, At, Au, ce)
	a = m.M
	if !(0 <= Av) {
		G = ce
		H = 102
		I = gM
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kn {
		goto aC
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ko
	if ko != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aC:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[24])))
	a6 = Fn4843(m, Ax)
	a = m.M
	if a6 == 0 {
		goto af
	}
	Ay = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[39])))
	Az = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(Az)+72))
	if kq == 0 {
		goto eO
	}
	AA = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, a6, kp)
	a = m.M
	aq = AA
eP:
	if aq != 0 {
		goto eQ
	}
	aV = 142
	aW = 0
	aX = a6
	goto n
eO:
	AB = m.Env.PyObject_GetAttr(m, a6, kp)
	a = m.M
	aq = AB
	goto eP
eQ:
	kr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kr {
		goto aD
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ks
	if ks != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aD:
	eV = 155
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[24])))
	a7 = Fn4843(m, AD)
	a = m.M
	if a7 == 0 {
		cZ = eV
		c0 = 0
		c1 = aq
		goto o
	}
	AE = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[49])))
	AF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(AF)+72))
	if ku == 0 {
		goto eR
	}
	AG = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, a7, kt)
	a = m.M
	aJ = AG
eS:
	if aJ != 0 {
		goto eT
	}
	kz = 0
	kA = a7
eU:
	kB = 0
	eB = eV
	eC = kz
	eD = kB
	eE = kB
	eF = kA
	eG = aq
	goto P
eR:
	AH = m.Env.PyObject_GetAttr(m, a7, kt)
	a = m.M
	aJ = AH
	goto eS
eV:
	kC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kC {
		goto aE
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kD
	if kD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aE:
	de = Fn4846(m, aJ, cf)
	a = m.M
	if de != 0 {
		goto eW
	}
	wX = eV
	wY = aJ
	wZ = cf
	w0 = aq
	goto ag
eT:
	kv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kv {
		goto aF
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kw
	if kw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[24])))
	a8 = Fn4843(m, AJ)
	a = m.M
	if a8 == 0 {
		cZ = eV
		c0 = aJ
		c1 = aq
		goto o
	}
	AK = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[40])))
	AL = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(AL)+72))
	if ky == 0 {
		goto eX
	}
	AM = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, a8, kx)
	a = m.M
	cf = AM
eY:
	if cf != 0 {
		goto eV
	}
	kz = aJ
	kA = a8
	goto eU
eX:
	AN = m.Env.PyObject_GetAttr(m, a8, kx)
	a = m.M
	cf = AN
	goto eY
eW:
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kE {
		goto aG
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kF
	if kF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aG:
	kG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kG {
		goto aH
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kH
	if kH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = AP
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = de
	a9 = Fn4845(m, aq, c+388, -2147483646)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kI {
		goto aI
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kJ
	if kJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aI:
	kK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kK {
		goto aJ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kL
	if kL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	if a9 == 0 {
		goto af
	}
	AQ = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[51])))
	AR = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(AR)+72))
	if kN == 0 {
		goto eZ
	}
	AS = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, a9, kM)
	a = m.M
	cg = AS
e0:
	if cg != 0 {
		goto e1
	}
	G = a9
	H = 155
	I = 0
	goto g
eZ:
	AT = m.Env.PyObject_GetAttr(m, a9, kM)
	a = m.M
	cg = AT
	goto e0
e1:
	kO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kO {
		goto aK
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kP
	if kP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aK:
	kQ = 0
	kR = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[8])))
	AV = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[52])))
	AW = m.Env.PyDict_SetItem(m, AU, AV, cg)
	a = m.M
	if !(kQ <= AW) {
		cZ = 142
		c0 = kQ
		c1 = cg
		goto o
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kS {
		goto aL
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kT
	if kT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aL:
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[24])))
	ba = Fn4843(m, AY)
	a = m.M
	if ba == 0 {
		goto ah
	}
	AZ = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[39])))
	A0 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(A0)+72))
	if kV == 0 {
		goto e2
	}
	A1 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, ba, kU)
	a = m.M
	ar = A1
e3:
	if ar != 0 {
		goto e4
	}
	aV = 160
	aW = 0
	aX = ba
	goto n
e2:
	A2 = m.Env.PyObject_GetAttr(m, ba, kU)
	a = m.M
	ar = A2
	goto e3
e4:
	kW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kW {
		goto aM
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kX
	if kX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	df = 0
	eW = 179
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[24])))
	bb = Fn4843(m, A4)
	a = m.M
	if bb == df {
		w6 = eW
		w7 = ar
		w8 = df
		goto ad
	}
	A5 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[49])))
	A6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if kZ == 0 {
		goto e5
	}
	A7 = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, bb, kY)
	a = m.M
	bc = A7
e6:
	if bc == 0 {
		w2 = eW
		w3 = ar
		w4 = bb
		w5 = df
		goto ae
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k0 {
		goto aN
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k1
	if k1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[24])))
	bd = Fn4843(m, Ba)
	a = m.M
	if bd != 0 {
		goto e7
	}
	k2 = 0
	k5 = k2
	k6 = k2
e8:
	aa = eW
	ab = 0
	ac = k5
	ad = bc
	ae = ar
	af = k6
	ag = df
	goto j
e5:
	A8 = m.Env.PyObject_GetAttr(m, bb, kY)
	a = m.M
	bc = A8
	goto e6
e9:
	k7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k7 {
		goto aO
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k8
	if k8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aO:
	dg = Fn4846(m, bc, ch)
	a = m.M
	if dg != 0 {
		goto fa
	}
	k9 = 0
	aa = eW
	ab = ch
	ac = k9
	ad = bc
	ae = ar
	af = k9
	ag = df
	goto j
e7:
	Bb = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[40])))
	Bc = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(Bc)+72))
	if k4 == 0 {
		goto fb
	}
	Bd = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, bd, k3)
	a = m.M
	ch = Bd
fc:
	if ch != 0 {
		goto e9
	}
	k5 = 0
	k6 = bd
	goto e8
fb:
	Be = m.Env.PyObject_GetAttr(m, bd, k3)
	a = m.M
	ch = Be
	goto fc
fa:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto aP
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aP:
	lc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lc {
		goto aQ
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ld
	if ld != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Bg
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = dg
	be = Fn4845(m, ar, c+388, -2147483646)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < le {
		goto aR
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lf
	if lf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aR:
	lg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lg {
		goto aS
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lh
	if lh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	if be == 0 {
		goto ah
	}
	Bh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[51])))
	Bi = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(Bi)+72))
	if lj == 0 {
		goto fd
	}
	Bj = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, be, li)
	a = m.M
	ci = Bj
fe:
	if ci != 0 {
		goto ff
	}
	cZ = 179
	c0 = 0
	c1 = be
	goto o
fd:
	Bk = m.Env.PyObject_GetAttr(m, be, li)
	a = m.M
	ci = Bk
	goto fe
ff:
	lk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lk {
		goto aT
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ll
	if ll != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aT:
	gN = 0
	lm = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[8])))
	Bm = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[54])))
	Bn = m.Env.PyDict_SetItem(m, Bl, Bm, ci)
	a = m.M
	if !(gN <= Bn) {
		f5 = 160
		f6 = gN
		f7 = ci
		goto E
	}
	ln = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ln {
		goto aU
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lo
	if lo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aU:
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[22])))
	bf = Fn4843(m, Bp)
	a = m.M
	if bf == 0 {
		r = 1
		s = 182
		goto c
	}
	Bq = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[55])))
	Br = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(Br)+72))
	if lq == 0 {
		goto fg
	}
	Bs = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, bf, lp)
	a = m.M
	cj = Bs
fh:
	if cj != 0 {
		goto fi
	}
	f5 = 182
	f6 = gN
	f7 = bf
	goto E
fg:
	Bt = m.Env.PyObject_GetAttr(m, bf, lp)
	a = m.M
	cj = Bt
	goto fh
fi:
	lr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lr {
		goto aV
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ls
	if ls != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cj
	D = m.Env.PyTuple_FromArray(m, c+384, int32(1))
	a = m.M
	if D == 0 {
		cZ = 182
		c0 = 0
		c1 = cj
		goto o
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lt {
		goto aW
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lu
	if lu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	lv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lv {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = lv + 1
fj:
	gO = 182
	d = Fn4847(m, D)
	a = m.M
	if d == 0 {
		eX = 0
		aa = gO
		ab = eX
		ac = eX
		ad = eX
		ae = D
		af = eX
		ag = D
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lw {
		goto aX
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lx
	if lx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	ly = 0
	e = Fn4848(m, d)
	a = m.M
	if e == 0 {
		gP = 0
		aa = gO
		ab = ly
		ac = gP
		ad = gP
		ae = D
		af = d
		ag = gP
		goto j
	}
	gQ = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[26])))
	Bu = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[37])))
	Bv = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[56])))
	b = Fn4849(m, e, d, lz, lz, Bu, Bv)
	a = m.M
	if b == 0 {
		lA = 0
		aa = gO
		ab = ly
		ac = lA
		ad = lA
		ae = D
		af = d
		ag = e
		goto j
	}
	if d == D {
		goto aY
	}
	lB = 0
	Bw = m.G1
	Bx = m.Env.PyDict_SetItemString(m, b, Bw+76538, D)
	a = m.M
	if lB <= Bx {
		goto aY
	}
	aS = 182
	aT = lB
	aU = D
l:
	wV = 0
	f = b
	g = aS
	h = wV
	i = aT
	j = wV
	k = aU
	l = d
	n = e
	goto a
b:
	wW = 0
	f = b
	g = o
	h = p
	i = wW
	j = wW
	k = q
	l = d
	n = e
	goto a
aY:
	lC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lC {
		goto aZ
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lD
	if lD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	By = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Bz = m.G9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[57])))
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[58])))
	if By != Bz {
		goto fk
	}
	BA = m.Env.PyDict_SetItem(m, b, lG, lF)
	a = m.M
	lH = BA
fl:
	lI = 0
	if lI <= lH {
		goto fm
	}
	t = 203
	u = lI
	v = 0
d:
	wT = 0
	f = b
	g = t
	h = wT
	i = u
	j = v
	k = wT
	l = d
	n = e
	goto a
fk:
	BB = m.Env.PyObject_SetItem(m, b, lG, lF)
	a = m.M
	lH = BB
	goto fl
i:
	wU = 0
	f = b
	g = aE
	h = aF
	i = aG
	j = wU
	k = wU
	l = d
	n = e
	goto a
fm:
	gR = 0
	lJ = 206
	dh = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[59])))
	BD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[37])))
	BE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[8])))
	BF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[60])))
	bg = Fn4844(m, dh+707584, 1, BC, gR, BD, BE, BF)
	a = m.M
	if bg == gR {
		b5 = lJ
		b6 = gR
		goto m
	}
	BG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	BH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = gS
	lK = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < lK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = lK + 1
fn:
	lL = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[62])))
	BK = Fn4850(m, b, BJ, bg)
	a = m.M
	if BK < lL {
		o = lJ
		p = lL
		q = bg
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lM {
		goto a0
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lN
	if lN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	eY = 0
	gT = 313
	di = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[63])))
	BM = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	BN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[8])))
	BO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[64])))
	ck = Fn4844(m, di+707600, 2, BL, eY, BM, BN, BO)
	a = m.M
	if ck == eY {
		b5 = gT
		b6 = eY
		goto m
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	cl = Fn4851(m, ck)
	a = m.M
	if cl == 0 {
		aS = gT
		aT = eY
		aU = ck
		goto l
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lO {
		goto a1
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lP
	if lP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a1:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BR = m.G9
	BS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[65])))
	if BQ != BR {
		goto fo
	}
	BT = m.Env.PyDict_SetItem(m, b, lQ, cl)
	a = m.M
	lR = BT
fp:
	lS = 0
	if lR < lS {
		o = gT
		p = cl
		q = lS
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lT {
		goto a2
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lU
	if lU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a2:
	eZ = 0
	gU = 335
	dj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[66])))
	BW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[37])))
	BX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[8])))
	BY = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[67])))
	cm = Fn4844(m, dj+707616, 2, BV, eZ, BW, BX, BY)
	a = m.M
	if cm == eZ {
		b5 = gU
		b6 = eZ
		goto m
	}
	BZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	cn = Fn4851(m, cm)
	a = m.M
	if cn == 0 {
		aE = gU
		aF = cm
		aG = eZ
		goto i
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lV {
		goto a3
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lW
	if lW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a3:
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B1 = m.G9
	B2 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[68])))
	if B0 != B1 {
		goto fq
	}
	B3 = m.Env.PyDict_SetItem(m, b, lX, cn)
	a = m.M
	lY = B3
fr:
	lZ = 0
	if lY < lZ {
		o = gU
		p = lZ
		q = cn
		goto b
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < l1 {
		goto a4
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = l2
	if l2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a4:
	e0 = 0
	gV = 349
	dk = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[69])))
	B6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[37])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[8])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[70])))
	co = Fn4844(m, dk+707632, 2, B5, e0, B6, B7, B8)
	a = m.M
	if co == e0 {
		b5 = gV
		b6 = e0
		goto m
	}
	B9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	cp = Fn4851(m, co)
	a = m.M
	if cp == 0 {
		aS = gV
		aT = e0
		aU = co
		goto l
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < l3 {
		goto a5
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = l4
	if l4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a5:
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cb = m.G9
	Cc = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[71])))
	if Ca != Cb {
		goto fs
	}
	Cd = m.Env.PyDict_SetItem(m, b, l5, cp)
	a = m.M
	l6 = Cd
ft:
	l7 = 0
	if l6 < l7 {
		o = gV
		p = cp
		q = l7
		goto b
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < l8 {
		goto a6
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l9
	if l9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a6:
	e1 = 0
	gW = 361
	dl = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[72])))
	Cg = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[37])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[8])))
	Ci = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[73])))
	cq = Fn4844(m, dl+707648, 2, Cf, e1, Cg, Ch, Ci)
	a = m.M
	if cq == e1 {
		b5 = gW
		b6 = e1
		goto m
	}
	Cj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	cr = Fn4851(m, cq)
	a = m.M
	if cr == 0 {
		aE = gW
		aF = cq
		aG = e1
		goto i
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ma {
		goto a7
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mb
	if mb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cl = m.G9
	Cm = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[74])))
	if Ck != Cl {
		goto fu
	}
	Cn = m.Env.PyDict_SetItem(m, b, mc, cr)
	a = m.M
	md = Cn
fv:
	me = 0
	if md < me {
		o = gW
		p = me
		q = cr
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mf {
		goto a8
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mg
	if mg != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	e2 = 0
	mh = 373
	dm = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[75])))
	Cq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[37])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[8])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[76])))
	bh = Fn4844(m, dm+707664, e2, Cp, e2, Cq, Cr, Cs)
	a = m.M
	if bh == e2 {
		w = mh
		x = e2
		goto e
	}
	Ct = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cv = m.G9
	Cw = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[77])))
	if Cu != Cv {
		goto fw
	}
	Cx = m.Env.PyDict_SetItem(m, b, mi, bh)
	a = m.M
	mj = Cx
fx:
	mk = 0
	if mj < mk {
		o = mh
		p = mk
		q = bh
		goto b
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ml {
		goto a9
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mm
	if mm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a9:
	e3 = 0
	mn = 377
	dn = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[78])))
	CA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37])))
	CB = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[8])))
	CC = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[79])))
	bi = Fn4844(m, dn+707680, e3, Cz, e3, CA, CB, CC)
	a = m.M
	if bi == e3 {
		w = mn
		x = e3
		goto e
	}
	CD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CF = m.G9
	CG = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[80])))
	if CE != CF {
		goto fy
	}
	CH = m.Env.PyDict_SetItem(m, b, mo, bi)
	a = m.M
	mp = CH
fz:
	mq = 0
	if mp < mq {
		o = mn
		p = mq
		q = bi
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mr {
		goto ba
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ms
	if ms != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ba:
	e4 = 0
	mt = 384
	do = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[81])))
	CK = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[37])))
	CL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[8])))
	CM = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	aK = Fn4844(m, do+707696, e4, CJ, e4, CK, CL, CM)
	a = m.M
	if aK == e4 {
		w = mt
		x = e4
		goto e
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	CO = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = gX
	mu = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < mu {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = mu + 1
fA:
	CP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CQ = m.G9
	CR = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[84])))
	if CP != CQ {
		goto fB
	}
	CS = m.Env.PyDict_SetItem(m, b, mv, aK)
	a = m.M
	mw = CS
fC:
	mx = 0
	if mw < mx {
		o = mt
		p = mx
		q = aK
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < my {
		goto bb
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mz
	if mz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bb:
	e5 = 0
	gY = 441
	dp = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	CV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[37])))
	CW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[8])))
	CX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[86])))
	cR = Fn4844(m, dp+707712, e5, CU, e5, CV, CW, CX)
	a = m.M
	if cR == e5 {
		w = gY
		x = e5
		goto e
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cR
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = mA
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[87])))
	cs = Fn4845(m, C0, c+388, -2147483647)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mB {
		goto bc
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mC
	if mC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bc:
	if cs == 0 {
		w = gY
		x = mA
		goto e
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C2 = m.G9
	C3 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[88])))
	if C1 != C2 {
		goto fD
	}
	C4 = m.Env.PyDict_SetItem(m, b, mD, cs)
	a = m.M
	mE = C4
fE:
	mF = 0
	if mE < mF {
		o = gY
		p = mF
		q = cs
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mG {
		goto bd
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mH
	if mH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bd:
	e6 = 0
	gZ = 445
	dq = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[89])))
	C7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[37])))
	C8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[8])))
	C9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[90])))
	cS = Fn4844(m, dq+707728, e6, C6, e6, C7, C8, C9)
	a = m.M
	if cS == e6 {
		w = gZ
		x = e6
		goto e
	}
	Da = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cS
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = mI
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[87])))
	ct = Fn4845(m, Dc, c+388, -2147483647)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mJ {
		goto be
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mK
	if mK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
be:
	if ct == 0 {
		w = gZ
		x = mI
		goto e
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	De = m.G9
	Df = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[91])))
	if Dd != De {
		goto fF
	}
	Dg = m.Env.PyDict_SetItem(m, b, mL, ct)
	a = m.M
	mM = Dg
fG:
	mN = 0
	if mM < mN {
		o = gZ
		p = mN
		q = ct
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mO {
		goto bf
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mP
	if mP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bf:
	e7 = 0
	mQ = 449
	dr = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[92])))
	Dj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[37])))
	Dk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[8])))
	Dl = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[93])))
	bj = Fn4844(m, dr+707744, e7, Di, e7, Dj, Dk, Dl)
	a = m.M
	if bj == e7 {
		w = mQ
		x = e7
		goto e
	}
	Dm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Do = m.G9
	Dp = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[94])))
	if Dn != Do {
		goto fH
	}
	Dq = m.Env.PyDict_SetItem(m, b, mR, bj)
	a = m.M
	mS = Dq
fI:
	mT = 0
	if mS < mT {
		o = mQ
		p = mT
		q = bj
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mU {
		goto bg
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mV
	if mV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bg:
	e8 = 0
	mW = 454
	ds = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95])))
	Dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[37])))
	Du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[8])))
	Dv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[96])))
	bk = Fn4844(m, ds+707760, e8, Ds, e8, Dt, Du, Dv)
	a = m.M
	if bk == e8 {
		w = mW
		x = e8
		goto e
	}
	Dw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dy = m.G9
	Dz = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[97])))
	if Dx != Dy {
		goto fJ
	}
	DA = m.Env.PyDict_SetItem(m, b, mX, bk)
	a = m.M
	mY = DA
fK:
	mZ = 0
	if mY < mZ {
		o = mW
		p = mZ
		q = bk
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m0 {
		goto bh
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m1
	if m1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bh:
	e9 = 0
	m2 = 461
	dt = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[98])))
	DD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[37])))
	DE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[8])))
	DF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[99])))
	bl = Fn4844(m, dt+707776, e9, DC, e9, DD, DE, DF)
	a = m.M
	if bl == e9 {
		w = m2
		x = e9
		goto e
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DI = m.G9
	DJ = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[100])))
	if DH != DI {
		goto fL
	}
	DK = m.Env.PyDict_SetItem(m, b, m3, bl)
	a = m.M
	m4 = DK
fM:
	m5 = 0
	if m4 < m5 {
		o = m2
		p = m5
		q = bl
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < m6 {
		goto bi
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = m7
	if m7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bi:
	fa = 0
	m8 = 495
	du = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
	DN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	DO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[8])))
	DP = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[102])))
	bm = Fn4844(m, du+707792, fa, DM, fa, DN, DO, DP)
	a = m.M
	if bm == fa {
		w = m8
		x = fa
		goto e
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DS = m.G9
	DT = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[103])))
	if DR != DS {
		goto fN
	}
	DU = m.Env.PyDict_SetItem(m, b, m9, bm)
	a = m.M
	na = DU
fO:
	nb = 0
	if na < nb {
		o = m8
		p = nb
		q = bm
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nc {
		goto bj
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nd
	if nd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	fb = 0
	ne = 599
	dv = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[104])))
	DX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[37])))
	DY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[8])))
	DZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	bn = Fn4844(m, dv+707808, fb, DW, fb, DX, DY, DZ)
	a = m.M
	if bn == fb {
		w = ne
		x = fb
		goto e
	}
	D0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D2 = m.G9
	D3 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[106])))
	if D1 != D2 {
		goto fP
	}
	D4 = m.Env.PyDict_SetItem(m, b, nf, bn)
	a = m.M
	ng = D4
fQ:
	nh = 0
	if ng < nh {
		o = ne
		p = nh
		q = bn
		goto b
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ni {
		goto bk
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nj
	if nj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bk:
	fc = 0
	nk = 616
	dw = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[107])))
	D7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[37])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[8])))
	D9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[108])))
	aL = Fn4844(m, dw+707824, fc, D6, fc, D7, D8, D9)
	a = m.M
	if aL == fc {
		w = nk
		x = fc
		goto e
	}
	Ea = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Eb = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(aL)+64)) = g0
	nl = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = nl + 1
fR:
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ed = m.G9
	Ee = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[110])))
	if Ec != Ed {
		goto fS
	}
	Ef = m.Env.PyDict_SetItem(m, b, nm, aL)
	a = m.M
	nn = Ef
fT:
	no = 0
	if nn < no {
		o = nk
		p = no
		q = aL
		goto b
	}
	np = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < np {
		goto bl
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nq
	if nq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bl:
	fd = 0
	nr = 794
	dx = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[111])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[37])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[8])))
	Ek = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[112])))
	bo = Fn4844(m, dx+707840, fd, Eh, fd, Ei, Ej, Ek)
	a = m.M
	if bo == fd {
		w = nr
		x = fd
		goto e
	}
	El = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	En = m.G9
	Eo = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[113])))
	if Em != En {
		goto fU
	}
	Ep = m.Env.PyDict_SetItem(m, b, ns, bo)
	a = m.M
	nt = Ep
fV:
	fe = 0
	if nt < fe {
		o = nr
		p = fe
		q = bo
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nu {
		goto bm
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nv
	if nv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[110])))
	nw = m.Env.PyObject_GetItem(m, b, Es)
	a = m.M
	if nw != 0 {
		aM = nw
		goto bn
	}
	Et = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[110])))
	nx = Fn4843(m, Eu)
	a = m.M
	if nx != 0 {
		aM = nx
		goto bn
	}
	ny = 0
	t = 808
	u = ny
	v = ny
	goto d
e:
	t = w
	u = 0
	v = x
	goto d
bo:
	f = b
	g = N
	h = cu
	i = wS
	j = 0
	k = aM
	l = d
	n = e
	goto a
m:
	t = b5
	u = b6
	v = 0
	goto d
fo:
	BU = m.Env.PyObject_SetItem(m, b, lQ, cl)
	a = m.M
	lR = BU
	goto fp
fq:
	B4 = m.Env.PyObject_SetItem(m, b, lX, cn)
	a = m.M
	lY = B4
	goto fr
fs:
	Ce = m.Env.PyObject_SetItem(m, b, l5, cp)
	a = m.M
	l6 = Ce
	goto ft
fu:
	Co = m.Env.PyObject_SetItem(m, b, mc, cr)
	a = m.M
	md = Co
	goto fv
fw:
	Cy = m.Env.PyObject_SetItem(m, b, mi, bh)
	a = m.M
	mj = Cy
	goto fx
fy:
	CI = m.Env.PyObject_SetItem(m, b, mo, bi)
	a = m.M
	mp = CI
	goto fz
fB:
	CT = m.Env.PyObject_SetItem(m, b, mv, aK)
	a = m.M
	mw = CT
	goto fC
fD:
	C5 = m.Env.PyObject_SetItem(m, b, mD, cs)
	a = m.M
	mE = C5
	goto fE
fF:
	Dh = m.Env.PyObject_SetItem(m, b, mL, ct)
	a = m.M
	mM = Dh
	goto fG
fH:
	Dr = m.Env.PyObject_SetItem(m, b, mR, bj)
	a = m.M
	mS = Dr
	goto fI
fJ:
	DB = m.Env.PyObject_SetItem(m, b, mX, bk)
	a = m.M
	mY = DB
	goto fK
fL:
	DL = m.Env.PyObject_SetItem(m, b, m3, bl)
	a = m.M
	m4 = DL
	goto fM
fN:
	DV = m.Env.PyObject_SetItem(m, b, m9, bm)
	a = m.M
	na = DV
	goto fO
fP:
	D5 = m.Env.PyObject_SetItem(m, b, nf, bn)
	a = m.M
	ng = D5
	goto fQ
fS:
	Eg = m.Env.PyObject_SetItem(m, b, nm, aL)
	a = m.M
	nn = Eg
	goto fT
fU:
	Eq = m.Env.PyObject_SetItem(m, b, ns, bo)
	a = m.M
	nt = Eq
	goto fV
bn:
	Ev = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[113])))
	nz = m.Env.PyObject_GetItem(m, b, Ew)
	a = m.M
	if nz != 0 {
		cu = nz
		goto bp
	}
	Ex = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[113])))
	nA = Fn4843(m, Ey)
	a = m.M
	if nA != 0 {
		cu = nA
		goto bp
	}
	fx = 808
	fy = fe
	fz = aM
F:
	rX = 0
	f = b
	g = fx
	h = fy
	i = rX
	j = rX
	k = fz
	l = d
	n = e
	goto a
bq:
	wN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < wN {
		goto br
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = wO
	if wO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	wP = 0
	N1 = Fn4858(m)
	a = m.M
	if N1 != 0 {
		t = N
		u = wP
		v = bq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = wM
	wQ = m.G1
	if bq != 0 {
		goto fW
	}
	wR = 24961
fX:
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = wQ + wR
	N2 = m.G24
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	N4 = m.Env.PyErr_Format(m, N3, wQ+48057, c+320)
	a = m.M
	t = N
	u = wP
	v = bq
	goto d
G:
	wL = 0
	f = b
	g = hI
	h = hJ
	i = hK
	j = wL
	k = wL
	l = d
	n = e
	goto a
q:
	wK = 0
	f = b
	g = au
	h = E
	i = f4
	j = wK
	k = wK
	l = d
	n = e
	goto a
bs:
	wF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < wF {
		goto bt
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = wG
	if wG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	wH = 0
	NX = Fn4858(m)
	a = m.M
	if NX != 0 {
		t = au
		u = wH
		v = bu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = wE
	wI = m.G1
	if bu != 0 {
		goto fY
	}
	wJ = 24961
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = wI + wJ
	NY = m.G24
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)))
	N0 = m.Env.PyErr_Format(m, NZ, wI+48057, c+272)
	a = m.M
	t = au
	u = wH
	v = bu
	goto d
r:
	wD = 0
	f = b
	g = ax
	h = wD
	i = f3
	j = wD
	k = F
	l = d
	n = e
	goto a
bu:
	wy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wy {
		goto bv
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wz
	if wz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bv:
	wA = 0
	NT = Fn4858(m)
	a = m.M
	if NT != 0 {
		t = ax
		u = wA
		v = by
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = wx
	wB = m.G1
	if by != 0 {
		goto f0
	}
	wC = 24961
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = wB + wC
	NU = m.G24
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	NW = m.Env.PyErr_Format(m, NV, wB+48057, c+224)
	a = m.M
	t = ax
	u = wA
	v = by
	goto d
bw:
	f = b
	g = R
	h = cy
	i = ww
	j = 0
	k = aN
	l = d
	n = e
	goto a
bx:
	wr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wr {
		goto by
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ws
	if ws != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
by:
	wt = 0
	NP = Fn4858(m)
	a = m.M
	if NP != 0 {
		t = R
		u = wt
		v = bB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = wq
	wu = m.G1
	if bB != 0 {
		goto f2
	}
	wv = 24961
f3:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = wu + wv
	NQ = m.G24
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)))
	NS = m.Env.PyErr_Format(m, NR, wu+48057, c+176)
	a = m.M
	t = R
	u = wt
	v = bB
	goto d
bz:
	wp = 0
	f = b
	g = wm
	h = wp
	i = wn
	j = wp
	k = wo
	l = d
	n = e
	goto a
bA:
	aE = wk
	aF = wl
	aG = 0
	goto i
bB:
	wf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wf {
		goto bC
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wg
	if wg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	wh = 0
	NL = Fn4858(m)
	a = m.M
	if NL != 0 {
		aS = K
		aT = wh
		aU = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = we
	wi = m.G1
	if bF != 0 {
		goto f4
	}
	wj = 24961
f5:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = wi + wj
	NM = m.G24
	NN = *(*int32)(unsafe.Add(a, uint32(NM)))
	NO = m.Env.PyErr_Format(m, NN, wi+48057, c+128)
	a = m.M
	aS = K
	aT = wh
	aU = bF
	goto l
bD:
	wd = 0
	f = b
	g = wa
	h = wb
	i = wd
	j = wc
	k = wd
	l = d
	n = e
	goto a
f6:
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[110])))
	rY = m.Env.PyObject_GetItem(m, b, Iu)
	a = m.M
	if rY != 0 {
		dY = rY
		goto bE
	}
	Iv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[110])))
	rZ = Fn4843(m, Iw)
	a = m.M
	if rZ != 0 {
		dY = rZ
		goto bE
	}
	f = b
	g = U
	h = bH
	i = 0
	j = cA
	k = fw
	l = d
	n = e
	goto a
bp:
	N = 808
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[23])))
	bp = Fn4843(m, EA)
	a = m.M
	if bp == 0 {
		wS = 0
		goto bo
	}
	EB = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[114])))
	EC = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(EC)+72))
	if nC == 0 {
		goto f7
	}
	ED = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, bp, nB)
	a = m.M
	cv = ED
f8:
	if cv != 0 {
		goto f9
	}
	f = b
	g = N
	h = cu
	i = 0
	j = bp
	k = aM
	l = d
	n = e
	goto a
f7:
	EE = m.Env.PyObject_GetAttr(m, bp, nB)
	a = m.M
	cv = EE
	goto f8
f9:
	nD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nD {
		goto bF
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nE
	if nE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cu
	cT = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cT == 0 {
		wS = cv
		goto bo
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nF {
		goto bG
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nG
	if nG != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bG:
	nH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nH {
		goto bH
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nI
	if nI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bH:
	y = Fn4852(m, aM, cT)
	a = m.M
	if y == 0 {
		f = b
		g = N
		h = fe
		i = 0
		j = cT
		k = aM
		l = d
		n = e
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nJ {
		goto bI
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nK
	if nK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bI:
	nL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nL {
		goto bJ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nM
	if nM != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bJ:
	nN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	EF = m.G31
	if nN == EF {
		goto ga
	}
	EG = m.G30
	if nN != EG {
		goto gb
	}
	nO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nO != 2 {
		dy = nO
		goto bK
	}
	nP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nQ {
		nR = nP
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = nQ + 1
	EH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	nR = EH
gc:
	g1 = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if nS <= 1073741823 {
		nY = nS
		nZ = ff
		g4 = g1
		goto bL
	}
	dz = ff
	dA = g1
bM:
	n0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n0 {
		as = dz
		ah = dA
		goto s
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n1
	if n1 == 0 {
		n6 = y
		n7 = dz
		n8 = dA
		goto bN
	}
	as = dz
	ah = dA
s:
	ES = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ET = m.G9
	EU = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[115])))
	if ES != ET {
		goto gd
	}
	EV = m.Env.PyDict_SetItem(m, b, n9, as)
	a = m.M
	oa = EV
ge:
	ob = 0
	if ob <= oa {
		goto gf
	}
	f = b
	g = N
	h = ob
	i = 0
	j = as
	k = ah
	l = d
	n = e
	goto a
bN:
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	as = n7
	ah = n8
	goto s
gb:
	O = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if O == 0 {
		b5 = N
		b6 = y
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n2 {
		goto bO
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n3
	if n3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bO:
	EP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(EP)+112))
	bq = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bq != 0 {
		goto gg
	}
	wM = 0
	goto bq
bL:
	*(*int32)(unsafe.Add(a, uint32(g4))) = nY + 1
	dz = nZ
	dA = g4
	goto bM
gh:
	fg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < nW {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = nW + 1
gi:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741824 <= nX {
		dz = fg
		dA = g3
		goto bM
	}
	nY = nX
	nZ = fg
	g4 = g3
	goto bL
bK:
	if dy < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 2
	EI = m.G1
	EJ = m.G24
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	EL = m.Env.PyErr_Format(m, EK, EI+94881, c+288)
	a = m.M
	t = N
	u = y
	v = 0
	goto d
ga:
	nT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nT == 2 {
		goto gh
	}
	dy = nT
	goto bK
gj:
	g2 = 0
	if dy < g2 {
		t = N
		u = y
		v = g2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = dy
	nU = m.G1
	if dy == 1 {
		goto gk
	}
	nV = 24961
gl:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = nU + nV
	EM = m.G24
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	EO = m.Env.PyErr_Format(m, EN, nU+48057, c+304)
	a = m.M
	t = N
	u = y
	v = g2
	goto d
gk:
	nV = 95378
	goto gl
gg:
	dB = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if dB == 0 {
		wM = 1
		goto bq
	}
	EQ = m.T0[g5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ER = Fn4853(m, EQ, 2)
	a = m.M
	if !(0 <= ER) {
		f = b
		g = N
		h = O
		i = 0
		j = bq
		k = dB
		l = d
		n = e
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n4 {
		as = bq
		ah = dB
		goto s
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n5
	if n5 != 0 {
		as = bq
		ah = dB
		goto s
	}
	n6 = O
	n7 = bq
	n8 = dB
	goto bN
gd:
	EW = m.Env.PyObject_SetItem(m, b, n9, as)
	a = m.M
	oa = EW
	goto ge
gf:
	oc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oc {
		goto bP
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = od
	if od != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bP:
	EX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EY = m.G9
	EZ = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[116])))
	if EX != EY {
		goto gm
	}
	E0 = m.Env.PyDict_SetItem(m, b, oe, ah)
	a = m.M
	of = E0
gn:
	og = 0
	if of < og {
		o = N
		p = og
		q = ah
		goto b
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oh {
		goto bQ
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oi
	if oi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bQ:
	fh = 0
	oj = 810
	dC = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[117])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[37])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[8])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[118])))
	br = Fn4844(m, dC+707856, fh, E2, fh, E3, E4, E5)
	a = m.M
	if br == fh {
		w = oj
		x = fh
		goto e
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E8 = m.G9
	E9 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[119])))
	if E7 != E8 {
		goto gp
	}
	Fa = m.Env.PyDict_SetItem(m, b, ok, br)
	a = m.M
	ol = Fa
gq:
	cU = 0
	if cU <= ol {
		goto gr
	}
	hI = oj
	hJ = cU
	hK = br
	goto G
gm:
	E1 = m.Env.PyObject_SetItem(m, b, oe, ah)
	a = m.M
	of = E1
	goto gn
gp:
	Fb = m.Env.PyObject_SetItem(m, b, ok, br)
	a = m.M
	ol = Fb
	goto gq
gr:
	om = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bR:
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[110])))
	oo = m.Env.PyObject_GetItem(m, b, Fd)
	a = m.M
	if oo != 0 {
		at = oo
		goto bS
	}
	Fe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[110])))
	op = Fn4843(m, Ff)
	a = m.M
	if op != 0 {
		at = op
		goto bS
	}
	oq = 0
	t = 824
	u = oq
	v = oq
	goto d
bS:
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[119])))
	or = m.Env.PyObject_GetItem(m, b, Fh)
	a = m.M
	if or != 0 {
		bs = or
		goto bT
	}
	Fi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[119])))
	os = Fn4843(m, Fj)
	a = m.M
	if os != 0 {
		bs = os
		goto bT
	}
	aE = 824
	aF = cU
	aG = at
	goto i
bT:
	au = 824
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[23])))
	bt = Fn4843(m, Fl)
	a = m.M
	if bt == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = 0
		k = bs
		l = d
		n = e
		goto a
	}
	Fm = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[120])))
	Fn = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(Fn)+72))
	if ou == 0 {
		goto gs
	}
	Fo = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, bt, ot)
	a = m.M
	cw = Fo
gt:
	if cw == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = bt
		k = bs
		l = d
		n = e
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ov {
		goto bU
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ow
	if ow != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = bs
	cV = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cV != 0 {
		goto gu
	}
	f = b
	g = au
	h = cw
	i = at
	j = 0
	k = bs
	l = d
	n = e
	goto a
gs:
	Fp = m.Env.PyObject_GetAttr(m, bt, ot)
	a = m.M
	cw = Fp
	goto gt
gu:
	ox = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ox {
		goto bV
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oy
	if oy != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bV:
	oz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oz {
		goto bW
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oA
	if oA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bW:
	E = Fn4852(m, at, cV)
	a = m.M
	if E == 0 {
		f = b
		g = au
		h = cU
		i = at
		j = cV
		k = 0
		l = d
		n = e
		goto a
	}
	oB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < oB {
		goto bX
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = oC
	if oC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bX:
	oD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < oD {
		goto bY
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oE
	if oE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bY:
	oF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fq = m.G31
	if oF == Fq {
		goto gv
	}
	Fr = m.G30
	if oF != Fr {
		goto gw
	}
	oG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if oG != 2 {
		dD = oG
		goto bZ
	}
	oH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < oI {
		oJ = oH
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = oI + 1
	Fs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	oJ = Fs
gx:
	g6 = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(g6)))
	if oK <= 1073741823 {
		g9 = g6
		oQ = fi
		oR = oK
		goto b0
	}
	dE = g6
	dF = fi
b1:
	oS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oS {
		ai = dE
		av = dF
		goto t
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oT
	if oT == 0 {
		oZ = dE
		o0 = dF
		o1 = E
		goto b2
	}
	ai = dE
	av = dF
t:
	FD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FE = m.G9
	FF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[121])))
	if FD != FE {
		goto gy
	}
	FG = m.Env.PyDict_SetItem(m, b, o2, av)
	a = m.M
	o3 = FG
gz:
	o4 = 0
	if o4 <= o3 {
		goto gA
	}
	f = b
	g = au
	h = o4
	i = ai
	j = av
	k = 0
	l = d
	n = e
	goto a
b2:
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
	ai = oZ
	av = o0
	goto t
gw:
	P = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if P != 0 {
		goto gB
	}
	f4 = 0
	goto q
b0:
	*(*int32)(unsafe.Add(a, uint32(g9))) = oR + 1
	dE = g9
	dF = oQ
	goto b1
gC:
	fj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < oO {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = oO + 1
gD:
	g8 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741824 <= oP {
		dE = g8
		dF = fj
		goto b1
	}
	g9 = g8
	oQ = fj
	oR = oP
	goto b0
bZ:
	if dD < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 2
	Ft = m.G1
	Fu = m.G24
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	Fw = m.Env.PyErr_Format(m, Fv, Ft+94881, c+240)
	a = m.M
	f4 = 0
	goto q
gv:
	oL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if oL == 2 {
		goto gC
	}
	dD = oL
	goto bZ
gE:
	g7 = 0
	if dD < g7 {
		f4 = g7
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dD
	oM = m.G1
	if dD == 1 {
		goto gF
	}
	oN = 24961
gG:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = oM + oN
	Fx = m.G24
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = m.Env.PyErr_Format(m, Fy, oM+48057, c+256)
	a = m.M
	f4 = g7
	goto q
gF:
	oN = 95378
	goto gG
gB:
	oU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oU {
		goto b3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oV
	if oV != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b3:
	FA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(FA)+112))
	bu = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bu == 0 {
		wE = 0
		goto bs
	}
	dG = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if dG == 0 {
		wE = 1
		goto bs
	}
	oW = 0
	FB = m.T0[ha].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	FC = Fn4853(m, FB, 2)
	a = m.M
	if !(oW <= FC) {
		f = b
		g = au
		h = oW
		i = dG
		j = bu
		k = P
		l = d
		n = e
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oX {
		ai = dG
		av = bu
		goto t
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oY
	if oY != 0 {
		ai = dG
		av = bu
		goto t
	}
	oZ = dG
	o0 = bu
	o1 = P
	goto b2
gy:
	FH = m.Env.PyObject_SetItem(m, b, o2, av)
	a = m.M
	o3 = FH
	goto gz
gA:
	o5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < o5 {
		goto b4
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = o6
	if o6 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b4:
	FI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FJ = m.G9
	FK = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[122])))
	if FI != FJ {
		goto gH
	}
	FL = m.Env.PyDict_SetItem(m, b, o7, ai)
	a = m.M
	o8 = FL
gI:
	o9 = 0
	if o9 <= o8 {
		goto gJ
	}
	hI = au
	hJ = o9
	hK = ai
	goto G
gH:
	FM = m.Env.PyObject_SetItem(m, b, o7, ai)
	a = m.M
	o8 = FM
	goto gI
gJ:
	pa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pa {
		goto b5
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pb
	if pb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	fk = 0
	pc = 826
	dH = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[123])))
	FO = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[37])))
	FP = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[8])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	bv = Fn4844(m, dH+707872, fk, FN, fk, FO, FP, FQ)
	a = m.M
	if bv == fk {
		w = pc
		x = fk
		goto e
	}
	FR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	FT = m.G9
	FU = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[125])))
	if FS != FT {
		goto gK
	}
	FV = m.Env.PyDict_SetItem(m, b, pd, bv)
	a = m.M
	pe = FV
gL:
	cW = 0
	if pe < cW {
		o = pc
		p = bv
		q = cW
		goto b
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pf {
		goto b6
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pg
	if pg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b6:
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[110])))
	ph = m.Env.PyObject_GetItem(m, b, FY)
	a = m.M
	if ph != 0 {
		aw = ph
		goto b7
	}
	FZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[110])))
	pi = Fn4843(m, F0)
	a = m.M
	if pi != 0 {
		aw = pi
		goto b7
	}
	pj = 0
	t = 840
	u = pj
	v = pj
	goto d
gK:
	FW = m.Env.PyObject_SetItem(m, b, pd, bv)
	a = m.M
	pe = FW
	goto gL
b7:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[125])))
	pk = m.Env.PyObject_GetItem(m, b, F2)
	a = m.M
	if pk != 0 {
		bw = pk
		goto b8
	}
	F3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[125])))
	pl = Fn4843(m, F4)
	a = m.M
	if pl != 0 {
		bw = pl
		goto b8
	}
	fx = 840
	fy = aw
	fz = cW
	goto F
b8:
	ax = 840
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[23])))
	bx = Fn4843(m, F6)
	a = m.M
	if bx == 0 {
		f = b
		g = ax
		h = aw
		i = bw
		j = 0
		k = cW
		l = d
		n = e
		goto a
	}
	F7 = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[126])))
	F8 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(F8)+72))
	if pn == 0 {
		goto gM
	}
	F9 = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, bx, pm)
	a = m.M
	cx = F9
gN:
	if cx != 0 {
		goto gO
	}
	f = b
	g = ax
	h = aw
	i = bw
	j = bx
	k = cW
	l = d
	n = e
	goto a
gM:
	Ga = m.Env.PyObject_GetAttr(m, bx, pm)
	a = m.M
	cx = Ga
	goto gN
gO:
	po = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < po {
		goto b9
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pp
	if pp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = bw
	cX = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cX == 0 {
		f = b
		g = ax
		h = aw
		i = bw
		j = 0
		k = cx
		l = d
		n = e
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pq {
		goto ca
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pr
	if pr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ca:
	ps = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ps {
		goto cb
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pt
	if pt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cb:
	F = Fn4852(m, aw, cX)
	a = m.M
	if F == 0 {
		f = b
		g = ax
		h = aw
		i = 0
		j = cX
		k = cW
		l = d
		n = e
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < pu {
		goto cc
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = pv
	if pv != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cc:
	pw = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pw {
		goto cd
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = px
	if px != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cd:
	py = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Gb = m.G31
	if py == Gb {
		goto gP
	}
	Gc = m.G30
	if py != Gc {
		goto gQ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pz != 2 {
		dI = pz
		goto ce
	}
	pA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(pA)))
	pB = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pB {
		pC = pA
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = pB + 1
	Gd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pC = Gd
gR:
	hb = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(hb)))
	if pD <= 1073741823 {
		he = hb
		pJ = pD
		pK = fl
		goto cf
	}
	dJ = hb
	dK = fl
cg:
	pL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pL {
		aj = dJ
		ay = dK
		goto u
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pM
	if pM == 0 {
		pS = dJ
		pT = dK
		pU = F
		goto ch
	}
	aj = dJ
	ay = dK
u:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gp = m.G9
	Gq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[127])))
	if Go != Gp {
		goto gS
	}
	Gr = m.Env.PyDict_SetItem(m, b, pV, ay)
	a = m.M
	pW = Gr
gT:
	pX = 0
	if pX <= pW {
		goto gU
	}
	f = b
	g = ax
	h = aj
	i = 0
	j = ay
	k = pX
	l = d
	n = e
	goto a
ch:
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
	aj = pS
	ay = pT
	goto u
gQ:
	Q = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if Q != 0 {
		goto gV
	}
	f3 = 0
	goto r
cf:
	*(*int32)(unsafe.Add(a, uint32(he))) = pJ + 1
	dJ = he
	dK = pK
	goto cg
gW:
	fm = *(*int32)(unsafe.Add(a, uint32(F)+16))
	pH = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pH {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pH + 1
gX:
	hd = *(*int32)(unsafe.Add(a, uint32(F)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741824 <= pI {
		dJ = hd
		dK = fm
		goto cg
	}
	he = hd
	pJ = pI
	pK = fm
	goto cf
ce:
	if dI < 3 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 2
	Ge = m.G1
	Gf = m.G24
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = m.Env.PyErr_Format(m, Gg, Ge+94881, c+192)
	a = m.M
	f3 = 0
	goto r
gP:
	pE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pE == 2 {
		goto gW
	}
	dI = pE
	goto ce
gY:
	hc = 0
	if dI < hc {
		f3 = hc
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dI
	pF = m.G1
	if dI == 1 {
		goto gZ
	}
	pG = 24961
g0:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = pF + pG
	Gi = m.G24
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	Gk = m.Env.PyErr_Format(m, Gj, pF+48057, c+208)
	a = m.M
	f3 = hc
	goto r
gZ:
	pG = 95378
	goto g0
gV:
	pN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pN {
		goto ci
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pO
	if pO != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ci:
	Gl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(Gl)+112))
	by = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if by == 0 {
		wx = 0
		goto bu
	}
	dL = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dL == 0 {
		wx = 1
		goto bu
	}
	pP = 0
	Gm = m.T0[hf].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	Gn = Fn4853(m, Gm, 2)
	a = m.M
	if !(pP <= Gn) {
		f = b
		g = ax
		h = dL
		i = Q
		j = by
		k = pP
		l = d
		n = e
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pQ {
		aj = dL
		ay = by
		goto u
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pR
	if pR != 0 {
		aj = dL
		ay = by
		goto u
	}
	pS = dL
	pT = by
	pU = Q
	goto ch
gS:
	Gs = m.Env.PyObject_SetItem(m, b, pV, ay)
	a = m.M
	pW = Gs
	goto gT
gU:
	pY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pY {
		goto cj
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pZ
	if pZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cj:
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gu = m.G9
	Gv = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[128])))
	if Gt != Gu {
		goto g1
	}
	Gw = m.Env.PyDict_SetItem(m, b, p0, aj)
	a = m.M
	p1 = Gw
g2:
	p2 = 0
	if p1 < p2 {
		o = ax
		p = aj
		q = p2
		goto b
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p3 {
		goto ck
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p4
	if p4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ck:
	fn = 0
	p5 = 842
	dM = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[129])))
	Gz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[37])))
	GA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[8])))
	GB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[130])))
	bz = Fn4844(m, dM+707888, fn, Gy, fn, Gz, GA, GB)
	a = m.M
	if bz == fn {
		w = p5
		x = fn
		goto e
	}
	GC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	GD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GE = m.G9
	GF = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[131])))
	if GD != GE {
		goto g3
	}
	GG = m.Env.PyDict_SetItem(m, b, p6, bz)
	a = m.M
	p7 = GG
g4:
	fo = 0
	if p7 < fo {
		o = p5
		p = fo
		q = bz
		goto b
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p8 {
		goto cl
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p9
	if p9 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cl:
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[110])))
	qa = m.Env.PyObject_GetItem(m, b, GJ)
	a = m.M
	if qa != 0 {
		aN = qa
		goto cm
	}
	GK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[110])))
	qb = Fn4843(m, GL)
	a = m.M
	if qb != 0 {
		aN = qb
		goto cm
	}
	qc = 0
	t = 862
	u = qc
	v = qc
	goto d
g1:
	Gx = m.Env.PyObject_SetItem(m, b, p0, aj)
	a = m.M
	p1 = Gx
	goto g2
g3:
	GH = m.Env.PyObject_SetItem(m, b, p6, bz)
	a = m.M
	p7 = GH
	goto g4
cm:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[131])))
	qd = m.Env.PyObject_GetItem(m, b, GN)
	a = m.M
	if qd != 0 {
		cy = qd
		goto cn
	}
	GO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[131])))
	qe = Fn4843(m, GP)
	a = m.M
	if qe != 0 {
		cy = qe
		goto cn
	}
	fx = 862
	fy = fo
	fz = aN
	goto F
cn:
	R = 862
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[23])))
	bA = Fn4843(m, GR)
	a = m.M
	if bA == 0 {
		ww = 0
		goto bw
	}
	GS = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[132])))
	GT = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if qg == 0 {
		goto g5
	}
	GU = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, bA, qf)
	a = m.M
	cz = GU
g6:
	if cz != 0 {
		goto g7
	}
	f = b
	g = R
	h = cy
	i = 0
	j = bA
	k = aN
	l = d
	n = e
	goto a
g5:
	GV = m.Env.PyObject_GetAttr(m, bA, qf)
	a = m.M
	cz = GV
	goto g6
g7:
	qh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qh {
		goto co
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qi
	if qi != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cy
	cY = m.Env.PyTuple_FromArray(m, c+384, int32(2))
	a = m.M
	if cY == 0 {
		ww = cz
		goto bw
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qj {
		goto cp
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qk
	if qk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cp:
	ql = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ql {
		goto cq
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qm
	if qm != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cq:
	z = Fn4852(m, aN, cY)
	a = m.M
	if z == 0 {
		f = b
		g = R
		h = fo
		i = 0
		j = cY
		k = aN
		l = d
		n = e
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qn {
		goto cr
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qo
	if qo != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cr:
	qp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qp {
		goto cs
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qq
	if qq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cs:
	qr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	GW = m.G31
	if qr == GW {
		goto g8
	}
	GX = m.G30
	if qr != GX {
		goto g9
	}
	qs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if qs != 2 {
		dN = qs
		goto ct
	}
	qt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < qu {
		qv = qt
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = qu + 1
	GY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	qv = GY
ha:
	hg = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(hg)))
	if qw <= 1073741823 {
		qC = qw
		qD = fp
		hj = hg
		goto cu
	}
	dO = fp
	dP = hg
cv:
	qE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qE {
		az = dO
		ak = dP
		goto v
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qF
	if qF == 0 {
		qK = z
		qL = dO
		qM = dP
		goto cw
	}
	az = dO
	ak = dP
v:
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hi = m.G9
	Hj = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[133])))
	if Hh != Hi {
		goto hb
	}
	Hk = m.Env.PyDict_SetItem(m, b, qN, az)
	a = m.M
	qO = Hk
hc:
	qP = 0
	if qP <= qO {
		goto hd
	}
	f = b
	g = R
	h = qP
	i = 0
	j = az
	k = ak
	l = d
	n = e
	goto a
cw:
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
	az = qL
	ak = qM
	goto v
g9:
	S = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if S == 0 {
		b5 = R
		b6 = z
		goto m
	}
	qG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qG {
		goto cx
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qH
	if qH != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cx:
	He = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(He)+112))
	bB = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bB != 0 {
		goto he
	}
	wq = 0
	goto bx
cu:
	*(*int32)(unsafe.Add(a, uint32(hj))) = qC + 1
	dO = qD
	dP = hj
	goto cv
hf:
	fq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qA = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < qA {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = qA + 1
hg:
	hi = *(*int32)(unsafe.Add(a, uint32(z)+20))
	qB = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741824 <= qB {
		dO = fq
		dP = hi
		goto cv
	}
	qC = qB
	qD = fq
	hj = hi
	goto cu
ct:
	if dN < 3 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 2
	GZ = m.G1
	G4 = m.G24
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	Ha = m.Env.PyErr_Format(m, G5, GZ+94881, c+144)
	a = m.M
	t = R
	u = z
	v = 0
	goto d
g8:
	qx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if qx == 2 {
		goto hf
	}
	dN = qx
	goto ct
hh:
	hh = 0
	if dN < hh {
		t = R
		u = z
		v = hh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dN
	qy = m.G1
	if dN == 1 {
		goto hi
	}
	qz = 24961
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = qy + qz
	Hb = m.G24
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	Hd = m.Env.PyErr_Format(m, Hc, qy+48057, c+160)
	a = m.M
	t = R
	u = z
	v = hh
	goto d
hi:
	qz = 95378
	goto hj
he:
	dQ = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if dQ == 0 {
		wq = 1
		goto bx
	}
	Hf = m.T0[hk].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	Hg = Fn4853(m, Hf, 2)
	a = m.M
	if !(0 <= Hg) {
		f = b
		g = R
		h = S
		i = 0
		j = bB
		k = dQ
		l = d
		n = e
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qI {
		az = bB
		ak = dQ
		goto v
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qJ
	if qJ != 0 {
		az = bB
		ak = dQ
		goto v
	}
	qK = S
	qL = bB
	qM = dQ
	goto cw
hb:
	Hl = m.Env.PyObject_SetItem(m, b, qN, az)
	a = m.M
	qO = Hl
	goto hc
hd:
	qQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qQ {
		goto cy
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qR
	if qR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cy:
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hn = m.G9
	Ho = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[134])))
	if Hm != Hn {
		goto hk
	}
	Hp = m.Env.PyDict_SetItem(m, b, qS, ak)
	a = m.M
	qT = Hp
hl:
	qU = 0
	if qT < qU {
		o = R
		p = qU
		q = ak
		goto b
	}
	qV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qV {
		goto cz
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qW
	if qW != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cz:
	fr = 0
	qX = 864
	dR = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[135])))
	Hs = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[37])))
	Ht = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[8])))
	Hu = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[136])))
	bC = Fn4844(m, dR+707904, fr, Hr, fr, Hs, Ht, Hu)
	a = m.M
	if bC == fr {
		w = qX
		x = fr
		goto e
	}
	Hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hx = m.G9
	Hy = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[137])))
	if Hw != Hx {
		goto hm
	}
	Hz = m.Env.PyDict_SetItem(m, b, qY, bC)
	a = m.M
	qZ = Hz
hn:
	fs = 0
	if fs <= qZ {
		goto ho
	}
	wm = qX
	wn = bC
	wo = fs
	goto bz
hk:
	Hq = m.Env.PyObject_SetItem(m, b, qS, ak)
	a = m.M
	qT = Hq
	goto hl
hm:
	HA = m.Env.PyObject_SetItem(m, b, qY, bC)
	a = m.M
	qZ = HA
	goto hn
ho:
	q0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q0 {
		goto cA
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q1
	if q1 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cA:
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[137])))
	q2 = m.Env.PyObject_GetItem(m, b, HC)
	a = m.M
	if q2 != 0 {
		aO = q2
		goto cB
	}
	HD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[137])))
	q3 = Fn4843(m, HE)
	a = m.M
	if q3 != 0 {
		aO = q3
		goto cB
	}
	q4 = 0
	t = 868
	u = q4
	v = q4
	goto d
cB:
	K = 868
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[23])))
	bD = Fn4843(m, HG)
	a = m.M
	if bD == 0 {
		aS = K
		aT = aO
		aU = fs
		goto l
	}
	HH = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[138])))
	HI = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(HI)+72))
	if q6 == 0 {
		goto hp
	}
	HJ = m.T0[q6].(func(*base.Module, int32, int32) int32)(m, bD, q5)
	a = m.M
	bE = HJ
hq:
	if bE != 0 {
		goto hr
	}
	q7 = 0
	f = b
	g = K
	h = q7
	i = aO
	j = q7
	k = bD
	l = d
	n = e
	goto a
hp:
	HK = m.Env.PyObject_GetAttr(m, bD, q5)
	a = m.M
	bE = HK
	goto hq
hr:
	q8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < q8 {
		goto cC
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = q9
	if q9 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cC:
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[110])))
	ra = m.Env.PyObject_GetItem(m, b, HM)
	a = m.M
	if ra != 0 {
		dS = ra
		goto cD
	}
	HN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[110])))
	rb = Fn4843(m, HO)
	a = m.M
	if rb != 0 {
		dS = rb
		goto cD
	}
	f = b
	g = K
	h = 0
	i = aO
	j = bE
	k = fs
	l = d
	n = e
	goto a
cD:
	HP = m.G11
	A = Fn4854(m, aO, bE, HP)
	a = m.M
	if A == 0 {
		f = b
		g = K
		h = 0
		i = aO
		j = bE
		k = dS
		l = d
		n = e
		goto a
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < rc {
		goto cE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rd
	if rd != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cE:
	re = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < re {
		goto cF
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rf
	if rf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cF:
	rg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < rg {
		goto cG
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = rh
	if rh != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cG:
	ri = *(*int32)(unsafe.Add(a, uint32(A)+4))
	HQ = m.G31
	if ri == HQ {
		goto hs
	}
	HR = m.G30
	if ri != HR {
		goto ht
	}
	rj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if rj != 2 {
		dT = rj
		goto cH
	}
	rk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < rl {
		rm = rk
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = rl + 1
	HS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	rm = HS
hu:
	hl = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(hl)))
	if rn <= 1073741823 {
		rt = rn
		ho = hl
		ru = ft
		goto cI
	}
	dU = hl
	dV = ft
cJ:
	rv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rv {
		al = dU
		aA = dV
		goto w
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rw
	if rw == 0 {
		rC = A
		rD = dU
		rE = dV
		goto cK
	}
	al = dU
	aA = dV
w:
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H4 = m.G9
	H5 = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[139])))
	if H3 != H4 {
		goto hv
	}
	H6 = m.Env.PyDict_SetItem(m, b, rF, aA)
	a = m.M
	rG = H6
hw:
	rH = 0
	if rH <= rG {
		goto hx
	}
	f = b
	g = K
	h = rH
	i = 0
	j = al
	k = aA
	l = d
	n = e
	goto a
cK:
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
	al = rD
	aA = rE
	goto w
ht:
	T = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if T == 0 {
		wk = K
		wl = A
		goto bA
	}
	rx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rx {
		goto cL
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ry
	if ry != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cL:
	H0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(H0)+112))
	bF = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if bF != 0 {
		goto hy
	}
	we = 0
	goto bB
cI:
	*(*int32)(unsafe.Add(a, uint32(ho))) = rt + 1
	dU = ho
	dV = ru
	goto cJ
hz:
	fu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < rr {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = rr + 1
hA:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	rs = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741824 <= rs {
		dU = hn
		dV = fu
		goto cJ
	}
	rt = rs
	ho = hn
	ru = fu
	goto cI
cH:
	if dT < 3 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	HT = m.G1
	HU = m.G24
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	HW = m.Env.PyErr_Format(m, HV, HT+94881, c+96)
	a = m.M
	aE = K
	aF = A
	aG = 0
	goto i
hs:
	ro = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ro == 2 {
		goto hz
	}
	dT = ro
	goto cH
hB:
	hm = 0
	if dT < hm {
		aE = K
		aF = A
		aG = hm
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dT
	rp = m.G1
	if dT == 1 {
		goto hC
	}
	rq = 24961
hD:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = rp + rq
	HX = m.G24
	HY = *(*int32)(unsafe.Add(a, uint32(HX)))
	HZ = m.Env.PyErr_Format(m, HY, rp+48057, c+112)
	a = m.M
	aE = K
	aF = A
	aG = hm
	goto i
hC:
	rq = 95378
	goto hD
hy:
	dW = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if dW == 0 {
		we = 1
		goto bB
	}
	rz = 0
	H1 = m.T0[hp].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	H2 = Fn4853(m, H1, 2)
	a = m.M
	if !(rz <= H2) {
		f = b
		g = K
		h = rz
		i = T
		j = dW
		k = bF
		l = d
		n = e
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rA {
		al = dW
		aA = bF
		goto w
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = rB
	if rB != 0 {
		al = dW
		aA = bF
		goto w
	}
	rC = T
	rD = dW
	rE = bF
	goto cK
hv:
	H7 = m.Env.PyObject_SetItem(m, b, rF, aA)
	a = m.M
	rG = H7
	goto hw
hx:
	rI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rI {
		goto cM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rJ
	if rJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cM:
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H9 = m.G9
	Ia = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[140])))
	if H8 != H9 {
		goto hE
	}
	Ib = m.Env.PyDict_SetItem(m, b, rK, al)
	a = m.M
	rL = Ib
hF:
	rM = 0
	if rL < rM {
		wa = K
		wb = rM
		wc = al
		goto bD
	}
	rN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rN {
		goto cN
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = rO
	if rO != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cN:
	fv = 0
	rP = 870
	dX = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[141])))
	Ie = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[37])))
	If = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[8])))
	Ig = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[142])))
	bG = Fn4844(m, dX+707920, fv, Id, fv, Ie, If, Ig)
	a = m.M
	if bG == fv {
		w = rP
		x = fv
		goto e
	}
	Ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ij = m.G9
	Ik = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[143])))
	if Ii != Ij {
		goto hG
	}
	Il = m.Env.PyDict_SetItem(m, b, rQ, bG)
	a = m.M
	rR = Il
hH:
	fw = 0
	if rR < fw {
		o = rP
		p = bG
		q = fw
		goto b
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rS {
		goto cO
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rT
	if rT != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cO:
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[143])))
	rU = m.Env.PyObject_GetItem(m, b, Io)
	a = m.M
	if rU != 0 {
		bH = rU
		goto cP
	}
	Ip = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[143])))
	rV = Fn4843(m, Iq)
	a = m.M
	if rV != 0 {
		bH = rV
		goto cP
	}
	rW = 0
	t = 876
	u = rW
	v = rW
	goto d
hE:
	Ic = m.Env.PyObject_SetItem(m, b, rK, al)
	a = m.M
	rL = Ic
	goto hF
hG:
	Im = m.Env.PyObject_SetItem(m, b, rQ, bG)
	a = m.M
	rR = Im
	goto hH
cP:
	U = 876
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[144])))
	cA = Fn4855(m, Is)
	a = m.M
	if cA != 0 {
		goto f6
	}
	fx = U
	fy = bH
	fz = fw
	goto F
bE:
	Ix = m.G11
	B = Fn4854(m, bH, cA, Ix)
	a = m.M
	if B == 0 {
		f = b
		g = U
		h = bH
		i = 0
		j = cA
		k = dY
		l = d
		n = e
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < r0 {
		goto cQ
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = r1
	if r1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cQ:
	r2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < r2 {
		goto cR
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = r3
	if r3 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cR:
	r4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < r4 {
		goto cS
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = r5
	if r5 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cS:
	r6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Iy = m.G31
	if r6 == Iy {
		goto hI
	}
	Iz = m.G30
	if r6 != Iz {
		goto hJ
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if r7 != 2 {
		dZ = r7
		goto cT
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(r8)))
	r9 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < r9 {
		sa = r8
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = r9 + 1
	IA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	sa = IA
hK:
	hq = *(*int32)(unsafe.Add(a, uint32(sa)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(hq)))
	if sb <= 1073741823 {
		sh = sb
		ht = hq
		si = fA
		goto cU
	}
	d0 = hq
	d1 = fA
cV:
	sj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sj {
		am = d0
		aB = d1
		goto x
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sk
	if sk == 0 {
		sp = B
		sq = d0
		sr = d1
		goto cW
	}
	am = d0
	aB = d1
x:
	IL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IM = m.G9
	IN = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[145])))
	if IL != IM {
		goto hL
	}
	IO = m.Env.PyDict_SetItem(m, b, ss, aB)
	a = m.M
	st = IO
hM:
	su = 0
	if su <= st {
		goto hN
	}
	f = b
	g = U
	h = su
	i = 0
	j = am
	k = aB
	l = d
	n = e
	goto a
cX:
	v5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < v5 {
		goto cY
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = v6
	if v6 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cY:
	v7 = 0
	NH = Fn4858(m)
	a = m.M
	if NH != 0 {
		aS = U
		aT = v7
		aU = bI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = v4
	v8 = m.G1
	if bI != 0 {
		goto hO
	}
	v9 = 24961
hP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v8 + v9
	NI = m.G24
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)))
	NK = m.Env.PyErr_Format(m, NJ, v8+48057, c+80)
	a = m.M
	aS = U
	aT = v7
	aU = bI
	goto l
cW:
	m.Env.X_Py_Dealloc(m, sp)
	a = m.M
	am = sq
	aB = sr
	goto x
hJ:
	V = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if V == 0 {
		b5 = U
		b6 = B
		goto m
	}
	sl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sl {
		goto cZ
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sm
	if sm != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cZ:
	II = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(II)+112))
	bI = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bI != 0 {
		goto hQ
	}
	v4 = 0
	goto cX
cU:
	*(*int32)(unsafe.Add(a, uint32(ht))) = sh + 1
	d0 = ht
	d1 = si
	goto cV
hR:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	sf = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < sf {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = sf + 1
hS:
	hs = *(*int32)(unsafe.Add(a, uint32(B)+20))
	sg = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741824 <= sg {
		d0 = hs
		d1 = fB
		goto cV
	}
	sh = sg
	ht = hs
	si = fB
	goto cU
cT:
	if dZ < 3 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	IB = m.G1
	IC = m.G24
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	IE = m.Env.PyErr_Format(m, ID, IB+94881, c+48)
	a = m.M
	t = U
	u = B
	v = 0
	goto d
hI:
	sc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if sc == 2 {
		goto hR
	}
	dZ = sc
	goto cT
hT:
	hr = 0
	if dZ < hr {
		t = U
		u = B
		v = hr
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dZ
	sd = m.G1
	if dZ == 1 {
		goto hU
	}
	se = 24961
hV:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sd + se
	IF = m.G24
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	IH = m.Env.PyErr_Format(m, IG, sd+48057, c+64)
	a = m.M
	t = U
	u = B
	v = hr
	goto d
hU:
	se = 95378
	goto hV
hQ:
	d2 = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if d2 == 0 {
		v4 = 1
		goto cX
	}
	IJ = m.T0[hu].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	IK = Fn4853(m, IJ, 2)
	a = m.M
	if !(0 <= IK) {
		f = b
		g = U
		h = V
		i = 0
		j = d2
		k = bI
		l = d
		n = e
		goto a
	}
	sn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < sn {
		am = d2
		aB = bI
		goto x
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = so
	if so != 0 {
		am = d2
		aB = bI
		goto x
	}
	sp = V
	sq = d2
	sr = bI
	goto cW
hL:
	IP = m.Env.PyObject_SetItem(m, b, ss, aB)
	a = m.M
	st = IP
	goto hM
hN:
	sv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sv {
		goto c0
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sw
	if sw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c0:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	IR = m.G9
	IS = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[146])))
	if IQ != IR {
		goto hW
	}
	IT = m.Env.PyDict_SetItem(m, b, sx, am)
	a = m.M
	sy = IT
hX:
	sz = 0
	if sy < sz {
		wa = U
		wb = sz
		wc = am
		goto bD
	}
	sA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < sA {
		goto c1
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sB
	if sB != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
c1:
	fC = 0
	sC = 878
	d3 = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[147])))
	IW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[37])))
	IX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[8])))
	IY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[148])))
	bJ = Fn4844(m, d3+707936, fC, IV, fC, IW, IX, IY)
	a = m.M
	if bJ == fC {
		w = sC
		x = fC
		goto e
	}
	IZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I1 = m.G9
	I2 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[149])))
	if I0 != I1 {
		goto hY
	}
	I3 = m.Env.PyDict_SetItem(m, b, sD, bJ)
	a = m.M
	sE = I3
hZ:
	fD = 0
	if fD <= sE {
		goto h0
	}
	wm = sC
	wn = bJ
	wo = fD
	goto bz
hW:
	IU = m.Env.PyObject_SetItem(m, b, sx, am)
	a = m.M
	sy = IU
	goto hX
hY:
	I4 = m.Env.PyObject_SetItem(m, b, sD, bJ)
	a = m.M
	sE = I4
	goto hZ
h0:
	sF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sF {
		goto c2
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sG
	if sG != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
c2:
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[149])))
	sH = m.Env.PyObject_GetItem(m, b, I6)
	a = m.M
	if sH != 0 {
		bK = sH
		goto c3
	}
	I7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[149])))
	sI = Fn4843(m, I8)
	a = m.M
	if sI != 0 {
		bK = sI
		goto c3
	}
	sJ = 0
	t = 883
	u = sJ
	v = sJ
	goto d
c3:
	W = 883
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[23])))
	bL = Fn4843(m, Ja)
	a = m.M
	if bL == 0 {
		aS = W
		aT = bK
		aU = fD
		goto l
	}
	Jb = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[150])))
	Jc = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Jc)+72))
	if sL == 0 {
		goto h1
	}
	Jd = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, bL, sK)
	a = m.M
	cB = Jd
h2:
	if cB != 0 {
		goto h3
	}
	f = b
	g = W
	h = 0
	i = bK
	j = bL
	k = fD
	l = d
	n = e
	goto a
h1:
	Je = m.Env.PyObject_GetAttr(m, bL, sK)
	a = m.M
	cB = Je
	goto h2
h3:
	sM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sM {
		goto c4
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sN
	if sN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
c4:
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[110])))
	sO = m.Env.PyObject_GetItem(m, b, Jg)
	a = m.M
	if sO != 0 {
		d4 = sO
		goto c5
	}
	Jh = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[110])))
	sP = Fn4843(m, Ji)
	a = m.M
	if sP != 0 {
		d4 = sP
		goto c5
	}
	sQ = 0
h4:
	f = b
	g = W
	h = 0
	i = bK
	j = sQ
	k = cB
	l = d
	n = e
	goto a
h5:
	sR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sR {
		goto c6
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sS
	if sS != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c6:
	sT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < sT {
		goto c7
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = sU
	if sU != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
c7:
	sV = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sV {
		goto c8
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = sW
	if sW != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
c8:
	sX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Jk = m.G31
	if sX == Jk {
		goto h6
	}
	Jl = m.G30
	if sX != Jl {
		goto h7
	}
	sY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if sY != 2 {
		d5 = sY
		goto c9
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < s0 {
		s1 = sZ
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = s0 + 1
	Jm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	s1 = Jm
h8:
	hv = *(*int32)(unsafe.Add(a, uint32(s1)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if s2 <= 1073741823 {
		s8 = s2
		s9 = fE
		hy = hv
		goto da
	}
	d6 = fE
	d7 = hv
db:
	ta = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ta {
		aC = d6
		an = d7
		goto y
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tb
	if tb == 0 {
		th = C
		ti = d6
		tj = d7
		goto dc
	}
	aC = d6
	an = d7
y:
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Jy = m.G9
	Jz = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[151])))
	if Jx != Jy {
		goto h9
	}
	JA = m.Env.PyDict_SetItem(m, b, tk, aC)
	a = m.M
	tl = JA
ia:
	tm = 0
	if tm <= tl {
		goto ib
	}
	f = b
	g = W
	h = tm
	i = 0
	j = aC
	k = an
	l = d
	n = e
	goto a
c5:
	Jj = m.G11
	C = Fn4854(m, bK, cB, Jj)
	a = m.M
	if C != 0 {
		goto h5
	}
	sQ = d4
	goto h4
dd:
	vZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < vZ {
		goto de
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = v0
	if v0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
de:
	v1 = 0
	ND = Fn4858(m)
	a = m.M
	if ND != 0 {
		t = W
		u = v1
		v = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = vY
	v2 = m.G1
	if bM != 0 {
		goto ic
	}
	v3 = 24961
id:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v2 + v3
	NE = m.G24
	NF = *(*int32)(unsafe.Add(a, uint32(NE)))
	NG = m.Env.PyErr_Format(m, NF, v2+48057, c+32)
	a = m.M
	t = W
	u = v1
	v = bM
	goto d
dc:
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
	aC = ti
	an = tj
	goto y
h7:
	X = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if X == 0 {
		wk = W
		wl = C
		goto bA
	}
	tc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tc {
		goto df
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = td
	if td != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
df:
	Ju = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(Ju)+112))
	bM = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if bM != 0 {
		goto ie
	}
	vY = 0
	goto dd
da:
	*(*int32)(unsafe.Add(a, uint32(hy))) = s8 + 1
	d6 = s9
	d7 = hy
	goto db
ig:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < s6 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = s6 + 1
ih:
	hx = *(*int32)(unsafe.Add(a, uint32(C)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741824 <= s7 {
		d6 = fF
		d7 = hx
		goto db
	}
	s8 = s7
	s9 = fF
	hy = hx
	goto da
c9:
	if d5 < 3 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	Jn = m.G1
	Jo = m.G24
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = m.Env.PyErr_Format(m, Jp, Jn+94881, c)
	a = m.M
	aE = W
	aF = C
	aG = 0
	goto i
h6:
	s3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if s3 == 2 {
		goto ig
	}
	d5 = s3
	goto c9
ii:
	hw = 0
	if d5 < hw {
		aE = W
		aF = C
		aG = hw
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d5
	s4 = m.G1
	if d5 == 1 {
		goto ij
	}
	s5 = 24961
ik:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s4 + s5
	Jr = m.G24
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	Jt = m.Env.PyErr_Format(m, Js, s4+48057, c+16)
	a = m.M
	aE = W
	aF = C
	aG = hw
	goto i
ij:
	s5 = 95378
	goto ik
ie:
	d8 = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if d8 == 0 {
		vY = 1
		goto dd
	}
	te = 0
	Jv = m.T0[hz].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	Jw = Fn4853(m, Jv, 2)
	a = m.M
	if !(te <= Jw) {
		f = b
		g = W
		h = te
		i = X
		j = bM
		k = d8
		l = d
		n = e
		goto a
	}
	tf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < tf {
		aC = bM
		an = d8
		goto y
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = tg
	if tg != 0 {
		aC = bM
		an = d8
		goto y
	}
	th = X
	ti = bM
	tj = d8
	goto dc
h9:
	JB = m.Env.PyObject_SetItem(m, b, tk, aC)
	a = m.M
	tl = JB
	goto ia
ib:
	tn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tn {
		goto dg
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = to
	if to != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dg:
	JC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JD = m.G9
	JE = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[152])))
	if JC != JD {
		goto il
	}
	JF = m.Env.PyDict_SetItem(m, b, tp, an)
	a = m.M
	tq = JF
im:
	tr = 0
	if tq < tr {
		o = W
		p = tr
		q = an
		goto b
	}
	ts = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ts {
		goto dh
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = tt
	if tt != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dh:
	fG = 0
	tu = 885
	d9 = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[153])))
	JI = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[37])))
	JJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[8])))
	JK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[154])))
	aP = Fn4844(m, d9+707952, fG, JH, fG, JI, JJ, JK)
	a = m.M
	if aP == fG {
		w = tu
		x = fG
		goto e
	}
	JL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	JM = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = hA
	tv = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < tv {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = tv + 1
in:
	JN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JO = m.G9
	JP = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[156])))
	if JN != JO {
		goto io
	}
	JQ = m.Env.PyDict_SetItem(m, b, tw, aP)
	a = m.M
	tx = JQ
ip:
	ty = 0
	if tx < ty {
		o = tu
		p = aP
		q = ty
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tz {
		goto di
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = tA
	if tA != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
di:
	fH = 0
	tB = 919
	ea = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[157])))
	JT = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[37])))
	JU = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[8])))
	JV = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[158])))
	aQ = Fn4844(m, ea+707968, fH, JS, fH, JT, JU, JV)
	a = m.M
	if aQ == fH {
		w = tB
		x = fH
		goto e
	}
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	JX = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = hB
	tC = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < tC {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = tC + 1
iq:
	JY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JZ = m.G9
	J0 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[159])))
	if JY != JZ {
		goto ir
	}
	J1 = m.Env.PyDict_SetItem(m, b, tD, aQ)
	a = m.M
	tE = J1
is:
	tF = 0
	if tE < tF {
		o = tB
		p = aQ
		q = tF
		goto b
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tG {
		goto dj
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tH
	if tH != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dj:
	fI = 0
	tI = 935
	eb = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[160])))
	J4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[37])))
	J5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	J6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[161])))
	bN = Fn4844(m, eb+707984, fI, J3, fI, J4, J5, J6)
	a = m.M
	if bN == fI {
		w = tI
		x = fI
		goto e
	}
	J7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J9 = m.G9
	Ka = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[162])))
	if J8 != J9 {
		goto it
	}
	Kb = m.Env.PyDict_SetItem(m, b, tJ, bN)
	a = m.M
	tK = Kb
iu:
	tL = 0
	if tK < tL {
		o = tI
		p = bN
		q = tL
		goto b
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tM {
		goto dk
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tN
	if tN != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dk:
	fJ = 0
	tO = 939
	ec = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[163])))
	Ke = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[37])))
	Kf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[8])))
	Kg = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[164])))
	bO = Fn4844(m, ec+708000, fJ, Kd, fJ, Ke, Kf, Kg)
	a = m.M
	if bO == fJ {
		w = tO
		x = fJ
		goto e
	}
	Kh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	Ki = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kj = m.G9
	Kk = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[165])))
	if Ki != Kj {
		goto iv
	}
	Kl = m.Env.PyDict_SetItem(m, b, tP, bO)
	a = m.M
	tQ = Kl
iw:
	tR = 0
	if tQ < tR {
		o = tO
		p = bO
		q = tR
		goto b
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tS {
		goto dl
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tT
	if tT != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dl:
	fK = 0
	tU = 943
	ed = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[166])))
	Ko = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[37])))
	Kp = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[8])))
	Kq = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[167])))
	bP = Fn4844(m, ed+708016, fK, Kn, fK, Ko, Kp, Kq)
	a = m.M
	if bP == fK {
		w = tU
		x = fK
		goto e
	}
	Kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Kt = m.G9
	Ku = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[168])))
	if Ks != Kt {
		goto ix
	}
	Kv = m.Env.PyDict_SetItem(m, b, tV, bP)
	a = m.M
	tW = Kv
iy:
	tX = 0
	if tW < tX {
		o = tU
		p = bP
		q = tX
		goto b
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tY {
		goto dm
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tZ
	if tZ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dm:
	fL = 0
	fM = 947
	ee = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[169])))
	Ky = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[37])))
	Kz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[8])))
	KA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[170])))
	L = Fn4844(m, ee+708032, fL, Kx, fL, Ky, Kz, KA)
	a = m.M
	if L == fL {
		w = fM
		x = fL
		goto e
	}
	KB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	fN = 0
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[171])))
	t0 = m.Env.PyObject_CallObject(m, KD, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = t0
	if t0 == fN {
		goto dn
	}
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[23])))
	bQ = Fn4843(m, KF)
	a = m.M
	if bQ == 0 {
		goto dn
	}
	KG = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[172])))
	KH = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(KH)+72))
	if t2 == 0 {
		goto iz
	}
	KI = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, bQ, t1)
	a = m.M
	hC = KI
iA:
	if hC != 0 {
		goto iB
	}
	f = b
	g = fM
	h = L
	i = 0
	j = fN
	k = bQ
	l = d
	n = e
	goto a
il:
	JG = m.Env.PyObject_SetItem(m, b, tp, an)
	a = m.M
	tq = JG
	goto im
io:
	JR = m.Env.PyObject_SetItem(m, b, tw, aP)
	a = m.M
	tx = JR
	goto ip
ir:
	J2 = m.Env.PyObject_SetItem(m, b, tD, aQ)
	a = m.M
	tE = J2
	goto is
it:
	Kc = m.Env.PyObject_SetItem(m, b, tJ, bN)
	a = m.M
	tK = Kc
	goto iu
iv:
	Km = m.Env.PyObject_SetItem(m, b, tP, bO)
	a = m.M
	tQ = Km
	goto iw
ix:
	Kw = m.Env.PyObject_SetItem(m, b, tV, bP)
	a = m.M
	tW = Kw
	goto iy
dn:
	vX = 0
	f = b
	g = fM
	h = L
	i = vX
	j = fN
	k = vX
	l = d
	n = e
	goto a
iz:
	KJ = m.Env.PyObject_GetAttr(m, bQ, t1)
	a = m.M
	hC = KJ
	goto iA
iB:
	t3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < t3 {
		goto do
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = t4
	if t4 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
do:
	KK = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(KK)+8)) = hC
	KL = m.G2
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = KL + 2596
	KM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KN = m.G9
	KO = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[173])))
	if KM != KN {
		goto iC
	}
	KP = m.Env.PyDict_SetItem(m, b, t5, L)
	a = m.M
	t6 = KP
iD:
	t7 = 0
	if t6 < t7 {
		o = fM
		p = L
		q = t7
		goto b
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < t8 {
		goto dp
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = t9
	if t9 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dp:
	fO = 0
	ua = 954
	ef = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[174])))
	KS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[37])))
	KT = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[8])))
	KU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[175])))
	bR = Fn4844(m, ef+708048, fO, KR, fO, KS, KT, KU)
	a = m.M
	if bR == fO {
		Y = ua
		Z = fO
		goto h
	}
	KV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	KX = m.G9
	KY = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[176])))
	if KW != KX {
		goto iE
	}
	KZ = m.Env.PyDict_SetItem(m, b, ub, bR)
	a = m.M
	uc = KZ
iF:
	ud = 0
	if uc < ud {
		o = ua
		p = bR
		q = ud
		goto b
	}
	ue = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ue {
		goto dq
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = uf
	if uf != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dq:
	fP = 0
	ug = 961
	eg = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[177])))
	K2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[37])))
	K3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[8])))
	K4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[178])))
	bS = Fn4844(m, eg+708064, fP, K1, fP, K2, K3, K4)
	a = m.M
	if bS == fP {
		Y = ug
		Z = fP
		goto h
	}
	K5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K7 = m.G9
	K8 = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[179])))
	if K6 != K7 {
		goto iG
	}
	K9 = m.Env.PyDict_SetItem(m, b, uh, bS)
	a = m.M
	ui = K9
iH:
	uj = 0
	if ui < uj {
		o = ug
		p = bS
		q = uj
		goto b
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < uk {
		goto dr
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ul
	if ul != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dr:
	fQ = 0
	um = 965
	eh = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[180])))
	Lc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[37])))
	Ld = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[8])))
	Le = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[181])))
	bT = Fn4844(m, eh+708080, fQ, Lb, fQ, Lc, Ld, Le)
	a = m.M
	if bT == fQ {
		Y = um
		Z = fQ
		goto h
	}
	Lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Lh = m.G9
	Li = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[182])))
	if Lg != Lh {
		goto iI
	}
	Lj = m.Env.PyDict_SetItem(m, b, un, bT)
	a = m.M
	uo = Lj
iJ:
	up = 0
	if uo < up {
		o = um
		p = bT
		q = up
		goto b
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < uq {
		goto ds
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ur
	if ur != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ds:
	fR = 0
	us = 970
	ei = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[183])))
	Lm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[37])))
	Ln = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[8])))
	Lo = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[184])))
	aR = Fn4844(m, ei+708096, fR, Ll, fR, Lm, Ln, Lo)
	a = m.M
	if aR == fR {
		Y = us
		Z = fR
		goto h
	}
	Lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Lq = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = hD
	ut = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ut {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = ut + 1
iK:
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ls = m.G9
	Lt = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[185])))
	if Lr != Ls {
		goto iL
	}
	Lu = m.Env.PyDict_SetItem(m, b, uu, aR)
	a = m.M
	uv = Lu
iM:
	uw = 0
	if uv < uw {
		o = us
		p = aR
		q = uw
		goto b
	}
	ux = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ux {
		goto dt
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uy
	if uy != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dt:
	fS = 0
	uz = 996
	ej = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[186])))
	Lx = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[37])))
	Ly = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[8])))
	Lz = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[187])))
	bU = Fn4844(m, ej+708112, fS, Lw, fS, Lx, Ly, Lz)
	a = m.M
	if bU == fS {
		Y = uz
		Z = fS
		goto h
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LC = m.G9
	LD = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[188])))
	if LB != LC {
		goto iN
	}
	LE = m.Env.PyDict_SetItem(m, b, uA, bU)
	a = m.M
	uB = LE
iO:
	uC = 0
	if uB < uC {
		o = uz
		p = bU
		q = uC
		goto b
	}
	uD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < uD {
		goto du
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = uE
	if uE != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
du:
	fT = 0
	uF = 1000
	ek = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[189])))
	LH = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[37])))
	LI = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[8])))
	LJ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[190])))
	bV = Fn4844(m, ek+708128, fT, LG, fT, LH, LI, LJ)
	a = m.M
	if bV == fT {
		Y = uF
		Z = fT
		goto h
	}
	LK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LM = m.G9
	LN = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[191])))
	if LL != LM {
		goto iP
	}
	LO = m.Env.PyDict_SetItem(m, b, uG, bV)
	a = m.M
	uH = LO
iQ:
	uI = 0
	if uH < uI {
		o = uF
		p = bV
		q = uI
		goto b
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < uJ {
		goto dv
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uK
	if uK != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dv:
	fU = 0
	uL = 1021
	el = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[192])))
	LR = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37])))
	LS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[8])))
	LT = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[193])))
	bW = Fn4844(m, el+708144, fU, LQ, fU, LR, LS, LT)
	a = m.M
	if bW == fU {
		Y = uL
		Z = fU
		goto h
	}
	LU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	LV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	LW = m.G9
	LX = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[194])))
	if LV != LW {
		goto iR
	}
	LY = m.Env.PyDict_SetItem(m, b, uM, bW)
	a = m.M
	uN = LY
iS:
	uO = 0
	if uN < uO {
		o = uL
		p = bW
		q = uO
		goto b
	}
	uP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uP {
		goto dw
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uQ
	if uQ != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dw:
	fV = 0
	uR = 1043
	em = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[195])))
	L3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[37])))
	L5 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[8])))
	L7 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[196])))
	bX = Fn4844(m, em+708160, fV, L0, fV, L3, L5, L7)
	a = m.M
	if bX == fV {
		Y = uR
		Z = fV
		goto h
	}
	Ma = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mc = m.G9
	Md = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[197])))
	if Mb != Mc {
		goto iT
	}
	Me = m.Env.PyDict_SetItem(m, b, uS, bX)
	a = m.M
	uT = Me
iU:
	uU = 0
	if uT < uU {
		o = uR
		p = bX
		q = uU
		goto b
	}
	uV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uV {
		goto dx
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uW
	if uW != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dx:
	fW = 0
	uX = 1047
	en = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[198])))
	Mh = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[37])))
	Mi = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[8])))
	Mj = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[199])))
	bY = Fn4844(m, en+708176, fW, Mg, fW, Mh, Mi, Mj)
	a = m.M
	if bY == fW {
		Y = uX
		Z = fW
		goto h
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mm = m.G9
	Mn = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[200])))
	if Ml != Mm {
		goto iV
	}
	Mo = m.Env.PyDict_SetItem(m, b, uY, bY)
	a = m.M
	uZ = Mo
iW:
	u0 = 0
	if uZ < u0 {
		o = uX
		p = bY
		q = u0
		goto b
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < u1 {
		goto dy
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = u2
	if u2 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dy:
	fX = 0
	u3 = 1051
	eo = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[201])))
	Mr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[37])))
	Ms = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[8])))
	Mt = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[202])))
	bZ = Fn4844(m, eo+708192, fX, Mq, fX, Mr, Ms, Mt)
	a = m.M
	if bZ == fX {
		Y = u3
		Z = fX
		goto h
	}
	Mu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Mw = m.G9
	Mx = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[203])))
	if Mv != Mw {
		goto iX
	}
	My = m.Env.PyDict_SetItem(m, b, u4, bZ)
	a = m.M
	u5 = My
iY:
	u6 = 0
	if u5 < u6 {
		o = u3
		p = bZ
		q = u6
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < u7 {
		goto dz
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = u8
	if u8 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dz:
	fY = 0
	u9 = 1055
	ep = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[204])))
	MB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[37])))
	MC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[8])))
	MD = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[205])))
	b0 = Fn4844(m, ep+708208, fY, MA, fY, MB, MC, MD)
	a = m.M
	if b0 == fY {
		Y = u9
		Z = fY
		goto h
	}
	ME = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MG = m.G9
	MH = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[206])))
	if MF != MG {
		goto iZ
	}
	MI = m.Env.PyDict_SetItem(m, b, va, b0)
	a = m.M
	vb = MI
i0:
	vc = 0
	if vb < vc {
		o = u9
		p = b0
		q = vc
		goto b
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < vd {
		goto dA
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ve
	if ve != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dA:
	fZ = 0
	vf = 1059
	eq = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[207])))
	ML = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[37])))
	MM = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[8])))
	MN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[208])))
	b1 = Fn4844(m, eq+708224, fZ, MK, fZ, ML, MM, MN)
	a = m.M
	if b1 == fZ {
		Y = vf
		Z = fZ
		goto h
	}
	MO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	MP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	MQ = m.G9
	MR = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[209])))
	if MP != MQ {
		goto i1
	}
	MS = m.Env.PyDict_SetItem(m, b, vg, b1)
	a = m.M
	vh = MS
i2:
	vi = 0
	if vh < vi {
		o = vf
		p = b1
		q = vi
		goto b
	}
	vj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vj {
		goto dB
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vk
	if vk != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dB:
	f0 = 0
	vl = 1067
	er = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[210])))
	MV = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[37])))
	MW = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[8])))
	MX = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[211])))
	b2 = Fn4844(m, er+708240, f0, MU, f0, MV, MW, MX)
	a = m.M
	if b2 == f0 {
		hF = vl
		hG = f0
		goto H
	}
	MY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	MZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	M0 = m.G9
	M1 = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[212])))
	if MZ != M0 {
		goto i3
	}
	M2 = m.Env.PyDict_SetItem(m, b, vm, b2)
	a = m.M
	vn = M2
i4:
	vo = 0
	if vo <= vn {
		goto i5
	}
	vp = 0
	f = b
	g = vl
	h = b2
	i = vp
	j = vp
	k = vo
	l = d
	n = e
	goto a
iC:
	KQ = m.Env.PyObject_SetItem(m, b, t5, L)
	a = m.M
	t6 = KQ
	goto iD
h:
	hH = 0
	f = b
	g = Y
	h = hH
	i = hH
	j = Z
	k = hH
	l = d
	n = e
	goto a
iE:
	K0 = m.Env.PyObject_SetItem(m, b, ub, bR)
	a = m.M
	uc = K0
	goto iF
iG:
	La = m.Env.PyObject_SetItem(m, b, uh, bS)
	a = m.M
	ui = La
	goto iH
iI:
	Lk = m.Env.PyObject_SetItem(m, b, un, bT)
	a = m.M
	uo = Lk
	goto iJ
iL:
	Lv = m.Env.PyObject_SetItem(m, b, uu, aR)
	a = m.M
	uv = Lv
	goto iM
iN:
	LF = m.Env.PyObject_SetItem(m, b, uA, bU)
	a = m.M
	uB = LF
	goto iO
iP:
	LP = m.Env.PyObject_SetItem(m, b, uG, bV)
	a = m.M
	uH = LP
	goto iQ
iR:
	LZ = m.Env.PyObject_SetItem(m, b, uM, bW)
	a = m.M
	uN = LZ
	goto iS
iT:
	Mf = m.Env.PyObject_SetItem(m, b, uS, bX)
	a = m.M
	uT = Mf
	goto iU
iV:
	Mp = m.Env.PyObject_SetItem(m, b, uY, bY)
	a = m.M
	uZ = Mp
	goto iW
iX:
	Mz = m.Env.PyObject_SetItem(m, b, u4, bZ)
	a = m.M
	u5 = Mz
	goto iY
iZ:
	MJ = m.Env.PyObject_SetItem(m, b, va, b0)
	a = m.M
	vb = MJ
	goto i0
i1:
	MT = m.Env.PyObject_SetItem(m, b, vg, b1)
	a = m.M
	vh = MT
	goto i2
H:
	hI = hF
	hJ = hG
	hK = 0
	goto G
i3:
	M3 = m.Env.PyObject_SetItem(m, b, vm, b2)
	a = m.M
	vn = M3
	goto i4
i5:
	vq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vq {
		goto dC
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vr
	if vr != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dC:
	f1 = 0
	vs = 1070
	es = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[213])))
	M5 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[37])))
	M6 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[8])))
	M7 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[214])))
	b3 = Fn4844(m, es+708256, f1, M4, f1, M5, M6, M7)
	a = m.M
	if b3 == f1 {
		hF = vs
		hG = f1
		goto H
	}
	M8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Na = m.G9
	Nb = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[215])))
	if M9 != Na {
		goto i6
	}
	Nc = m.Env.PyDict_SetItem(m, b, vt, b3)
	a = m.M
	vu = Nc
i7:
	vv = 0
	if vv <= vu {
		goto i8
	}
	vw = 0
	f = b
	g = vs
	h = b3
	i = vw
	j = vw
	k = vv
	l = d
	n = e
	goto a
i6:
	Nd = m.Env.PyObject_SetItem(m, b, vt, b3)
	a = m.M
	vu = Nd
	goto i7
i8:
	vx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vx {
		goto dD
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vy
	if vy != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dD:
	f2 = 0
	vz = 1075
	et = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[216])))
	Nf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[37])))
	Ng = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[8])))
	Nh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[217])))
	b4 = Fn4844(m, et+708272, f2, Ne, f2, Nf, Ng, Nh)
	a = m.M
	if b4 == f2 {
		hF = vz
		hG = f2
		goto H
	}
	Ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Nk = m.G9
	Nl = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[218])))
	if Nj != Nk {
		goto i9
	}
	Nm = m.Env.PyDict_SetItem(m, b, vA, b4)
	a = m.M
	vB = Nm
ja:
	vC = 0
	if vC <= vB {
		goto jb
	}
	vD = 0
	f = b
	g = vz
	h = b4
	i = vD
	j = vD
	k = vC
	l = d
	n = e
	goto a
i9:
	Nn = m.Env.PyObject_SetItem(m, b, vA, b4)
	a = m.M
	vB = Nn
	goto ja
jb:
	vE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vE {
		goto dE
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vF
	if vF != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dE:
	vG = 182
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[26])))
	cC = Fn4857(m, e, Np, d, b)
	a = m.M
	if cC == 0 {
		vH = 0
		t = vG
		u = vH
		v = vH
		goto d
	}
	Nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	vI = 0
	vJ = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[8])))
	Ns = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[26])))
	Nt = m.Env.PyDict_SetItem(m, Nr, Ns, cC)
	a = m.M
	if Nt < vI {
		o = vG
		p = cC
		q = vI
		goto b
	}
	vK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < vK {
		goto dF
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = vL
	if vL != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dF:
	vM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < vM {
		goto dG
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = vN
	if vN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
dG:
	vO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vO {
		goto dH
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vP
	if vP != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dH:
	vQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vQ {
		goto dI
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = vR
	if vR != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dI:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		goto f
	}
	hE = 1
	vS = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[219])))
	Nv = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[220])))
	Nw = m.Env.PyDict_SetItem(m, aD, Nu, Nv)
	a = m.M
	if !(0 <= Nw) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vT = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[221])))
	Ny = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[222])))
	Nz = m.Env.PyDict_SetItem(m, aD, Nx, Ny)
	a = m.M
	if !(0 <= Nz) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vU = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[8])))
	NB = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[223])))
	NC = m.Env.PyDict_SetItem(m, NA, NB, aD)
	a = m.M
	if !(0 <= NC) {
		aV = hE
		aW = 0
		aX = aD
		goto n
	}
	vV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vV {
		goto k
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vW
	if vW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
ic:
	v3 = 95378
	goto id
hO:
	v9 = 95378
	goto hP
f4:
	wj = 95378
	goto f5
f2:
	wv = 95378
	goto f3
f0:
	wC = 95378
	goto f1
fY:
	wJ = 95378
	goto fZ
fW:
	wR = 95378
	goto fX
dN:
	Oc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Oc != 0 {
		goto k
	}
	Od = m.G1
	Oe = m.G3
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)))
	m.Env.PyErr_SetString(m, Of, Od+18044)
	a = m.M
	goto k
dP:
	xH = 0
	goto dQ
}
func Fn10649(m *base.Module, l0 int32) int32 {
	a := m.M
	var FS, b, FT, mo, FU, FV, FW, mp, mq, hL, jg, mr, ms, mt, mu, mv int32
	var mw, jh, FX, FY, FZ, F0, ji, mx, jj, my, F1, mz, jk, F2, mA, F3 int32
	var mB, mC, mD, mE, mF, mG, mH, jl, at, fi, mI, mJ, jm, F4, F5, dA int32
	var hM, b6, F6, F7, mK, mL, F8, mM, mN, jn, fj, F9, Ga, jo, hN, jp int32
	var jq, hO, hP, jr, js, hQ, jt, Gb, mO, mP, hR, Gc, hS, mQ, mR, Gd int32
	var mS, mT, ju, hT, mU, mV, mW, jv, jw, mX, mY, mZ, m0, m1, jx, m2 int32
	var Ge, Gf, Gg, m3, b7, Gh, m4, fk, Gi, m5, Gj, m6, Gk, m7, Gl, m8 int32
	var Gm, m9, fl, na, nb, nc, nd, Gn, Go, ne, Gp, Gq, Gr, jy, Gs, nf int32
	var Gt, Gu, Gv, jz, Gw, Gx, Gy, Gz, jA, GA, GB, ng, GC, GD, GE, GF int32
	var GG, GH, GI, GJ, GK, GL, x, GM, GN, GO, nh, dB, jB, ni, GP, GQ int32
	var GR, nj, nk, jC, GS, GT, GU, a9, nl, nm, hU, nn, dC, no, GV, GW int32
	var GX, np, nq, dD, nr, GY, GZ, G4, ns, nt, nu, nv, jD, Ha, Hb, Hc int32
	var ba, nw, nx, hV, ny, dE, nz, Hd, He, Hf, nA, nB, dF, nC, Hg, Hh int32
	var Hi, nD, nE, nF, nG, nH, Hj, Hk, b8, nI, Hl, nJ, dG, nK, Hm, Hn int32
	var Ho, nL, nM, nN, nO, nP, Hp, Hq, b9, nQ, Hr, nR, dH, nS, Hs, Ht int32
	var Hu, nT, nU, nV, nW, nX, Hv, Hw, ca, nY, Hx, nZ, dI, n0, Hy, Hz int32
	var HA, n1, n2, n3, n4, jE, HB, HC, HD, bb, n5, n6, hW, n7, dJ, n8 int32
	var HE, HF, HG, n9, oa, dK, ob, HH, HI, HJ, oc, od, oe, of, og, HK int32
	var HL, cb, oh, HM, HN, dL, oi, oj, HO, HP, HQ, ok, ol, om, on, oo int32
	var HR, HS, cc, op, HT, oq, dM, or, HU, HV, HW, os, ot, ou, ov, ow int32
	var HX, HY, cd, ox, HZ, oy, dN, oz, H0, H1, H2, oA, oB, oC, oD, oE int32
	var H3, H4, ce, oF, H5, oG, dO, oH, H6, H7, H8, oI, oJ, oK, oL, hX int32
	var H9, Ia, Ib, Ic, aG, jF, oM, oN, dP, oO, dQ, oP, Id, Ie, If, oQ int32
	var oR, dR, oS, Ig, Ih, Ii, oT, oU, dS, oV, Ij, Ik, Il, oW, oX, oY int32
	var oZ, br, Im, In, dT, cf, Io, jG, o0, dU, Ip, Iq, Ir, o1, o2, o3 int32
	var o4, o5, o6, Is, bc, o7, o8, hY, o9, dV, pa, It, Iu, Iv, pb, pc int32
	var dW, pd, Iw, Ix, Iy, pe, pf, pg, ph, pi, Iz, IA, cg, pj, IB, pk int32
	var dX, pl, IC, ID, IE, pm, pn, po, pp, pq, IF, IG, ch, pr, IH, ps int32
	var dY, pt, II, IJ, IK, pu, pv, pw, px, py, IL, IM, ci, pz, IN, pA int32
	var dZ, pB, IO, IP, IQ, pC, pD, pE, pF, pG, IR, IS, cj, pH, IT, pI int32
	var d0, pJ, IU, IV, IW, pK, pL, pM, pN, pO, IX, IY, ck, pP, IZ, pQ int32
	var d1, pR, I0, I1, I2, pS, pT, pU, pV, I3, I4, d2, I5, I6, fm, bk int32
	var d3, pW, pX, pY, pZ, hZ, p0, I7, I8, I9, p1, p2, Ja, Jb, d4, p3 int32
	var V, p4, p5, p6, j, bs, p7, p8, p, bt, p9, qa, qb, Jc, g, cl int32
	var qc, Jd, Je, qd, qe, fn, aW, qf, qg, Jf, Jg, Jh, qh, qi, Ji, Jj int32
	var Jk, jH, fo, Jl, Jm, Jn, Jo, bl, Jp, fp, Jq, Jr, Js, qj, Jt, Ju int32
	var qk, ql, qm, qn, h0, bu, qo, qp, Jv, Jw, Jx, jI, fq, Jy, Jz, JA int32
	var JB, cm, JC, fr, qq, JD, JE, cn, qr, qs, JF, JG, JH, qt, JI, JJ int32
	var qu, qv, qw, qx, jJ, qy, JK, JL, co, bv, qz, qA, qB, JM, JN, JO int32
	var jK, fs, JP, JQ, JR, JS, cp, JT, ft, fu, qC, qD, qE, qF, qG, JU int32
	var JV, cq, qH, qI, JW, JX, JY, qJ, JZ, J0, qK, qL, qM, qN, J1, J2 int32
	var cr, J3, qO, qP, J4, J5, J6, qQ, qR, qS, qT, qU, qV, qW, qX, J7 int32
	var J8, d5, W, qY, qZ, q0, h1, S, cs, q1, q2, jL, ao, jM, q3, J9 int32
	var Ka, n, q4, Kb, Kc, q5, q6, q7, aX, jN, bd, q8, q9, Kd, Ke, Kf int32
	var ra, rb, Kg, Kh, Ki, rc, rd, Kj, Kk, Kl, jO, fv, Km, Kn, Ko, Kp int32
	var aY, Kq, Kr, Ks, jP, re, fw, Kt, Ku, Kv, rf, Kw, Kx, rg, rh, fx int32
	var ri, rj, h2, bw, rk, rl, Ky, Kz, KA, jQ, fy, KB, KC, KD, KE, ct int32
	var KF, fz, rm, KG, KH, cu, rn, ro, KI, KJ, KK, rp, KL, KM, rq, rr int32
	var rs, rt, h3, bx, ru, rv, KN, KO, KP, jR, fA, KQ, KR, KS, KT, cv int32
	var KU, fB, rw, KV, KW, cw, rx, ry, KX, KY, KZ, rz, K0, K1, rA, rB int32
	var rC, rD, K2, K3, by, K4, rE, rF, rG, rH, K5, K6, K7, rI, rJ, rK int32
	var rL, rM, rN, rO, rP, K8, K9, cx, rQ, rR, La, Lb, d6, jS, d7, rS int32
	var rT, rU, rV, rW, d8, fC, rX, rY, h4, rZ, Lc, Ld, Le, r0, r1, Lf int32
	var Lg, d9, r2, X, r3, r4, r5, T, r6, r7, fD, jT, ap, jU, r8, Lh int32
	var Li, h, r9, Lj, Lk, sa, sb, Ll, Lm, sc, sd, se, Ln, Lo, sf, sg int32
	var Lp, Lq, sh, si, sj, Lr, Ls, sk, sl, Lt, Lu, sm, sn, so, Lv, Lw int32
	var sp, sq, Lx, Ly, sr, ss, st, Lz, LA, su, sv, LB, LC, sw, sx, sy int32
	var LD, LE, sz, jV, LF, LG, cy, LH, sA, sB, LI, LJ, LK, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, LL, LM, ea, sK, sL, Y, sM, sN, sO, sP, ak int32
	var sQ, sR, aH, sS, sT, sU, sV, LN, al, sW, sX, LO, LP, sY, sZ, fE int32
	var s0, LQ, LR, cz, s1, aI, s2, s3, s4, LS, LT, LU, s5, s6, LV, LW int32
	var LX, s7, s8, LY, LZ, L0, s9, ta, L3, L5, L7, tb, tc, Ma, Mb, Mc int32
	var td, te, Md, Me, Mf, jW, fF, Mg, Mh, Mi, Mj, bz, Mk, Ml, jX, tf int32
	var fG, cA, tg, th, ti, tj, jY, Mm, Mn, Mo, tk, Mp, Mq, tl, tm, tn int32
	var to, Mr, Ms, cB, bA, Mt, tp, tq, Mu, Mv, Mw, tr, ts, tt, tu, tv int32
	var tw, tx, ty, Mx, My, eb, Z, fH, tz, tA, tB, h5, q, h6, tC, tD int32
	var jZ, B, j0, tE, Mz, MA, v, tF, tG, MB, MC, tH, tI, C, tJ, cC int32
	var tK, MD, ME, MF, tL, tM, MG, MH, MI, tN, tO, MJ, MK, ML, tP, tQ int32
	var MM, MN, MO, tR, tS, MP, MQ, MR, tT, tU, MS, MT, MU, j1, fI, MV int32
	var MW, MX, MY, be, MZ, M0, j2, tV, fJ, M1, M2, M3, tW, M4, M5, tX int32
	var tY, tZ, t0, t1, M6, M7, cD, M8, t2, t3, M9, Na, Nb, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, Nc, Nd, ec, uc, ud, am, ed, ue, uf, ug, aq int32
	var fK, uh, ui, j3, aJ, j4, uj, Ne, Nf, aR, uk, ul, Ng, Nh, um, un int32
	var j5, Ni, Nj, bf, Nk, j6, Nl, Nm, fL, uo, Nn, No, fM, up, uq, ur int32
	var ee, us, ut, uu, uv, Np, Nq, Nr, uw, ux, uy, uz, uA, uB, uC, uD int32
	var uE, uF, Ns, Nt, ef, uG, j7, aa, uH, uI, uJ, an, uK, uL, aK, h7 int32
	var uM, uN, uO, uP, uQ, uR, uS, uT, uU, j8, uV, uW, Nu, ar, uX, Nv int32
	var Nw, uY, uZ, u0, aL, u1, u2, u3, Nx, Ny, Nz, u4, u5, NA, NB, NC int32
	var u6, u7, ND, NE, NF, u8, u9, NG, NH, NI, va, vb, NJ, NK, NL, vc int32
	var vd, NM, NN, NO, j9, fN, NP, NQ, NR, NS, bg, NT, NU, ka, ve, fO int32
	var NV, NW, NX, vf, NY, NZ, vg, vh, vi, vj, N0, N1, cE, eg, N2, vk int32
	var vl, N3, N4, N5, vm, vn, vo, vp, vq, vr, vs, vt, N6, N7, eh, ab int32
	var vu, vv, vw, kb, r, kc, vx, vy, vz, D, vA, kd, vB, N8, N9, k int32
	var vC, vD, Oa, Ob, vE, vF, Oc, Od, cF, ke, U, kf, vG, vH, Oe, Of int32
	var Og, vI, vJ, Oh, Oi, Oj, vK, vL, Ok, Ol, Om, vM, vN, On, Oo, Op int32
	var vO, vP, Oq, Or, Os, vQ, vR, Ot, Ou, Ov, vS, vT, Ow, Ox, Oy, vU int32
	var vV, Oz, OA, OB, vW, vX, OC, OD, OE, vY, vZ, OF, OG, OH, v0, v1 int32
	var OI, OJ, OK, kg, fP, OL, OM, ON, OO, aZ, OP, kh, OQ, OR, v2, v3 int32
	var OS, OT, bB, v4, v5, OU, v6, OV, v7, OW, OX, ki, v8, v9, OY, OZ int32
	var fQ, cG, wa, wb, wc, wd, we, O0, O1, O2, wf, O3, O4, wg, wh, wi int32
	var wj, kj, O5, O6, aS, wk, O7, O8, bh, wl, s, wm, wn, wo, O9, Pa int32
	var Pb, wp, wq, Pc, Pd, Pe, wr, ws, Pf, Pg, Ph, wt, wu, Pi, Pj, Pk int32
	var wv, ww, Pl, Pm, Pn, wx, wy, Po, Pp, Pq, wz, wA, Pr, Ps, Pt, wB int32
	var wC, Pu, Pv, Pw, wD, wE, Px, Py, Pz, wF, wG, PA, PB, PC, wH, wI int32
	var PD, PE, PF, wJ, wK, PG, PH, PI, kk, fR, PJ, PK, PL, PM, aM, PN int32
	var h8, PO, PP, wL, wM, PQ, PR, bC, kl, PS, wN, PT, wO, PU, PV, km int32
	var wP, wQ, wR, PW, PX, fS, fT, wS, wT, wU, wV, kn, cH, wW, wX, wY int32
	var wZ, w0, PY, PZ, P0, w1, P1, P2, w2, w3, ei, w4, w5, w6, P3, P4 int32
	var cI, P5, w7, w8, P6, P7, P8, w9, xa, xb, xc, xd, xe, xf, xg, P9 int32
	var Qa, ej, xh, xi, ac, h9, xj, xk, xl, o, ko, xm, xn, ia, y, xo int32
	var xp, xq, xr, Qb, f, xs, xt, Qc, Qd, xu, xv, a0, bD, xw, xx, Qe int32
	var Qf, Qg, xy, xz, Qh, Qi, Qj, xA, xB, Qk, Ql, Qm, xC, xD, Qn, Qo int32
	var Qp, kp, fU, Qq, Qr, Qs, Qt, bi, Qu, Qv, kq, xE, fV, Qw, Qx, Qy int32
	var xF, Qz, QA, xG, xH, kr, xI, xJ, bE, bF, xK, xL, QB, QC, QD, ks int32
	var fW, QE, QF, QG, QH, cJ, QI, fX, xM, QJ, QK, cK, xN, xO, xP, QL int32
	var QM, QN, xQ, QO, QP, xR, xS, xT, xU, xV, bG, bH, xW, xX, QQ, QR int32
	var QS, kt, fY, QT, QU, QV, QW, bm, QX, fZ, QY, QZ, Q0, xY, Q1, Q2 int32
	var xZ, x0, x1, x2, x3, Q3, Q4, ek, ib, bI, x4, x5, x6, Q5, Q6, Q7 int32
	var ku, f0, Q8, Q9, Ra, Rb, cL, Rc, f1, cM, x7, x8, x9, ya, bJ, Rd int32
	var Re, Rf, yb, Rg, Rh, yc, yd, ye, yf, Ri, Rj, cN, Rk, yg, yh, Rl int32
	var Rm, Rn, yi, yj, yk, yl, ym, yn, yo, yp, Ro, Rp, el, yq, yr, ad int32
	var kv, ys, yt, yu, l, kw, yv, yw, w, yx, kx, yy, Rq, Rr, i, yz int32
	var Rs, Rt, yA, yB, ic, z, yC, yD, Ru, Rv, Rw, yE, yF, Rx, Ry, Rz int32
	var yG, yH, RA, RB, RC, yI, yJ, RD, RE, RF, yK, yL, RG, RH, RI, yM int32
	var yN, RJ, RK, RL, yO, yP, RM, RN, RO, yQ, yR, RP, RQ, RR, yS, yT int32
	var RS, RT, RU, yU, yV, RV, RW, RX, yW, yX, RY, RZ, R0, ky, f2, R1 int32
	var R2, R3, R4, au, R5, id, R6, R7, yY, R8, R9, bK, Sa, yZ, Sb, y0 int32
	var Sc, Sd, kz, y1, y2, y3, Se, Sf, f3, Sg, Sh, Si, y4, Sj, Sk, y5 int32
	var y6, kA, y7, y8, kB, em, Sl, Sm, bL, A, ie, y9, za, Sn, So, Sp int32
	var zb, zc, Sq, Sr, Ss, zd, ze, St, Su, Sv, zf, zg, Sw, Sx, Sy, zh int32
	var zi, Sz, SA, SB, zj, zk, SC, SD, SE, zl, zm, SF, SG, SH, zn, zo int32
	var SI, SJ, SK, zp, zq, SL, SM, SN, zr, zs, SO, SP, SQ, zt, zu, SR int32
	var SS, ST, zv, zw, SU, SV, SW, kC, f4, SX, SY, SZ, S0, a1, S1, kD int32
	var S2, S3, zx, S4, S5, bM, S6, zy, S7, zz, S8, S9, kE, zA, zB, Ta int32
	var Tb, f5, cO, zC, zD, zE, zF, Tc, Td, Te, zG, Tf, Tg, zH, zI, kF int32
	var zJ, zK, zL, Th, Ti, cP, Tj, zM, zN, Tk, Tl, Tm, kG, zO, zP, zQ int32
	var zR, zS, zT, zU, zV, Tn, To, en, ae, zW, zX, zY, aN, zZ, z0, z1 int32
	var z2, f6, bj, kH, kI, z3, Tp, Tq, bn, z4, Tr, Ts, z5, z6, z7, Tt int32
	var Tu, bN, f7, Tv, Tw, Tx, f8, z8, Ty, Tz, f9, z9, Aa, Ab, eo, Ac int32
	var Ad, Ae, Af, TA, TB, TC, kJ, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao int32
	var Ap, Aq, TD, TE, ga, ep, Ar, As, At, Au, TF, TG, TH, Av, Aw, Ax int32
	var TI, TJ, TK, TL, Ay, TM, TN, gb, eq, Az, AA, AB, AC, TO, TP, TQ int32
	var AD, AE, E, AF, cQ, AG, TR, TS, TT, AH, AI, TU, TV, TW, AJ, AK int32
	var TX, TY, TZ, AL, AM, T1, T2, T3, AN, AO, T4, T5, T6, AP, AQ, T7 int32
	var T8, T9, kK, gc, Ua, Ub, Uc, Ud, bo, Ue, Uf, kL, AR, gd, AS, AT int32
	var Ug, Uh, Ui, AU, AV, aO, AW, ig, AX, Uj, Uk, Ul, AY, AZ, Um, Un int32
	var Uo, A0, A1, Up, Uq, Ur, kM, ge, Us, Ut, Uu, Uv, bO, Uw, gf, A2 int32
	var A3, Ux, Uy, Uz, A4, A5, a2, A6, kN, A7, UA, UB, UC, A8, A9, UD int32
	var UE, UF, ih, kO, gg, UG, UH, UI, UJ, bP, UK, gh, Ba, Bb, UL, UM int32
	var UN, Bc, Bd, bp, Be, Bf, Bg, UO, UP, UQ, kP, gi, UR, US, UT, UU int32
	var bQ, UV, gj, Bh, Bi, UW, UX, UY, Bj, Bk, UZ, U0, cR, aT, Bl, Bm int32
	var U1, U2, U3, Bn, Bo, U4, U5, U6, Bp, Bq, U7, U8, U9, Br, Bs, Va int32
	var Vb, Vc, Bt, Bu, Vd, Ve, Vf, kQ, gk, Vg, Vh, Vi, Vj, bR, Vk, Vl int32
	var kR, Bv, gl, er, Bw, Bx, By, Bz, BA, BB, Vm, Vn, Vo, BC, BD, af int32
	var Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, es, BE, BF, Vy, Vz, VA, BG int32
	var BH, et, BI, BJ, VB, VC, VD, BK, BL, BM, eu, BN, BO, BP, BQ, BR int32
	var kS, BS, BT, BU, ii, cS, cT, cU, kT, cV, cW, cX, kU, BV, BW, BX int32
	var kV, BY, BZ, B0, kW, aP, kX, B1, B2, B3, B4, B5, kY, B6, kZ, aU int32
	var k0, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, k1, ij, ik, il, im, in int32
	var io, k2, Cg, ev, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, ip, gm, k3, Cp int32
	var Cq, Cr, Cs, Ct, k4, aQ, Cu, Cv, Cw, k5, Cx, Cy, Cz, CA, CB, CC int32
	var CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO, k6, k7, k8, k9 int32
	var la, lb, CP, CQ, CR, CS, CT, CU, CV, CW, lc, CX, CY, CZ, C0, aV int32
	var iq, C1, C2, C3, C4, C5, C6, C7, C8, ir, is, it, iu, iv, iw, ix int32
	var C9, cY, cZ, c0, c1, Da, Db, Dc, Dd, De, iy, iz, iA, iB, iC, iD int32
	var Df, Dg, Dh, Di, Dj, Dk, ld, le, lf, lg, lh, li, c2, c3, c4, c5 int32
	var c6, c7, c8, lj, c9, lk, Dl, Dm, Dn, Do, Dp, Dq, gn, bS, bT, bU int32
	var bV, bW, Dr, a3, a4, a5, a6, a7, a8, ll, lm, ln, lo, lp, lq, lr int32
	var Ds, Dt, Du, Dv, Dw, ls, lt, lu, lv, lw, lx, Dx, Dy, Dz, DA, DB int32
	var DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, ly, DP, gp int32
	var DQ, DR, DS, gq, DT, DU, DV, DW, DX, iE, gr, lz, DY, DZ, D0, D1 int32
	var D2, D3, D4, D5, D6, D7, D8, D9, iF, iG, iH, iI, iJ, lA, lB, lC int32
	var lD, lE, lF, ew, ex, ey, ez, eA, eB, eC, da, db, dc, dd, de, df int32
	var dg, dh, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En int32
	var lG, lH, lI, iK, iL, iM, iN, gs, gt, gu, gv, gw, iO, iP, iQ, iR int32
	var iS, iT, iU, Eo, Ep, iV, iW, iX, iY, iZ, Eq, Er, i0, gx, gy, gz int32
	var gA, gB, gC, i1, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, i2 int32
	var i3, i4, eD, eE, eF, eG, eH, ED, EE, EF, EG, EH, EI, EJ, EK, EL int32
	var EM, EN, EO, EP, lJ, lK, lL, lM, lN, lO, lP, lQ, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, di, dj, dk, dl, dm, dn, do, dp, dq, dr, EQ int32
	var eI, eJ, eK, eL, ER, ag, ah, ai, aj, i5, t, u, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, lR int32
	var lS, lT, lU, lV, lW, lX, lY, i6, Fb, Fc, Fd, gD, gE, gF, gG, Fe int32
	var Ff, Fg, Fh, Fi, Fj, Fk, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, mf, mg, mh, Fl, av, as, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Fm, Fn, mi, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, Fo, Fp, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var Fq, Fr, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, Fs, Ft, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, Fu, Fv, hu, hv, hw, hx, hy, hz, hA, hB, hC, ds, Fw, Fx int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, Fy, Fz, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, i7, i8, i9, ja, jb, jc, jd, je, FA, FB, dt, du, dv int32
	var dw, dx, dy, dz, FC, FD, FE, FF, FG, FH, FI, FJ, FK, VE, VF, VG int32
	var mj, mk, FL, FM, d, c, e, VH, FN, VI, VJ, ml, FO, jf, VK, FP int32
	var FQ, VL, VM, VN, VO, bq, VP, VQ, FR, mm, mn int32
	var VR, VS, VT, VU, VV, VW, VX, VY, VZ, V0, V1, V2, V3, V4, V5, V6 int64
	var V7, V8, V9, Wa, Wb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F1, Jp, JC, JT, J3, Kq, Kr, KF, KU, K4, LH, Mk, Mt, MZ, M8, Nk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NT, N2, OP, PN, P5, Qu, QI, QX, Rc, Rk, R5, S1, Tj, Tv, Ue, Uw
	_, _, _ = UK, UV, Vk
	FS = m.G0
	b = FS - 256
	m.G0 = b
	FT = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[224])))
	if mo == 0 {
		goto eJ
	}
	if mo != l0 {
		goto eK
	}
	mm = 0
	mn = b
aK:
	m.G0 = mn + 256
	return mm
eJ:
	mp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mp {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mp + 1
eL:
	mq = m.G1
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[224]))) = l0
	hL = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[225]))) = hL
	jg = 0
	if hL != 0 {
		goto eM
	}
	d = jg
	c = b
	e = 1
a:
	VH = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[224])))
	if FN == 0 {
		goto eN
	}
	VI = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[225])))
	if d^1|base.B2i32(VJ == 0) != 0 {
		jf = FN
		goto eO
	}
	ml = m.G1
	Fn10677(m, ml+61004, e, ml+4210)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[224])))
	if FO == 0 {
		bq = c
		goto l
	}
	jf = FO
eO:
	VK = m.G1
	*(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[224]))) = 0
	FP = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < FP {
		bq = c
		goto l
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = FQ
	if FQ != 0 {
		bq = c
		goto l
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	bq = c
l:
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[224])))
	if VQ != 0 {
		goto eP
	}
	FR = -1
eQ:
	mm = FR
	mn = bq
	goto aK
eK:
	FU = m.G1
	FV = m.G6
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	m.Env.PyErr_SetString(m, FW, FU+93607)
	a = m.M
	mm = -1
	mn = b
	goto aK
eM:
	mr = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < mr {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = mr + 1
eR:
	ms = m.G1
	mt = m.Env.PyImport_AddModuleRef(m, ms+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[226]))) = mt
	if mt == 0 {
		d = jg
		c = b
		e = 1
		goto a
	}
	mu = m.G1
	mv = m.Env.PyImport_AddModuleRef(m, mu+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[227]))) = mv
	if mv == 0 {
		d = jg
		c = b
		e = 1
		goto a
	}
	mw = 0
	jh = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[224])))
	FY = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[226])))
	FZ = m.Env.PyObject_SetAttrString(m, FX, jh+76223, FY)
	a = m.M
	if !(mw <= FZ) {
		d = mw
		c = b
		e = 1
		goto a
	}
	F0 = m.G7
	ji = *(*int32)(unsafe.Add(a, uint32(F0)))
	if ji&-65536 == 51314688 {
		goto eS
	}
	mx = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ji) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ji)>>(uint(mx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jj + 61009
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jj + 49329
	my = b + 48
	F1 = m.Env.PyOS_snprintf(m, my, int32(200), jj+66380, b+mx)
	a = m.M
	mz = 1
	jk = 0
	F2 = m.Env.PyErr_WarnEx(m, jk, my, mz)
	a = m.M
	if F2 < jk {
		d = jk
		c = b
		e = mz
		goto a
	}
eS:
	mA = 0
	F3 = m.G1
	mB = m.Env.PyTuple_New(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[228]))) = mB
	if mB == 0 {
		d = mA
		c = b
		e = 1
		goto a
	}
	mC = 0
	mD = m.G1
	mE = m.Env.PyBytes_FromStringAndSize(m, mD+95378, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[229]))) = mE
	if mE == 0 {
		d = mC
		c = b
		e = 1
		goto a
	}
	mF = 0
	mG = m.G1
	mH = m.Env.PyUnicode_FromStringAndSize(m, mG+95378, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[230]))) = mH
	if mH == 0 {
		d = mF
		c = b
		e = 1
		goto a
	}
	jl = 0
	at = m.Env.PyBytes_FromStringAndSize(m, jl, int32(4541))
	a = m.M
	if at == jl {
		d = jl
		c = b
		e = 1
		goto a
	}
	fi = at + 16
	mI = 0
	mJ = mI
	jm = mI
eT:
	F4 = m.G1
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(F4+591280+jm))))
	dA = mJ
	hM = F5 | 65280
	b6 = jm + 1
eU:
	if hM&1 == 0 {
		goto eV
	}
	F6 = m.G1
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(F6+591280+b6))))
	*(*uint8)(unsafe.Add(a, uint32(fi+dA))) = uint8(F7)
	mK = 1
	hO = dA + mK
	hP = b6 + mK
eW:
	if 4541 <= uint32(hO) {
		goto eX
	}
	if hM&512 == 0 {
		mJ = hO
		jm = hP
		goto eT
	}
	dA = hO
	hM = int32(uint32(hM) >> 1)
	b6 = hP
	goto eU
eX:
	if hP != 2737 {
		goto eY
	}
	jr = 0
	js = jr
	hQ = jr
	jt = jr
eZ:
	Gb = m.G1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(Gb+590320+hQ))))
	mP = 0
	hR = m.Env.PyUnicode_DecodeUTF8(m, fi+js, mO, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hR
	if hR == mP {
		hS = hR
		goto aL
	}
	if uint32(jt) < 27 {
		hS = hR
		goto aL
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hS = Gc
aL:
	if hS != 0 {
		goto e0
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mQ {
		goto aM
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mR
	if mR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	d = 0
	c = b
	e = 1
	goto a
eV:
	mL = b6 + 2
	F8 = m.G1
	mM = F8 + 591280 + b6
	mN = int32(*(*int8)(unsafe.Add(a, uint32(mM))))
	jn = mN & 255
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(mM+1))))
	if mN <= -1 {
		goto e1
	}
	jo = mL
	hN = fj
	jp = jn
aN:
	jq = hN + 3
	if jq == 0 {
		goto e2
	}
	base.MemoryCopy(m, fi+dA, fi+(dA-(jp+hN))+-3, jq)
e2:
	hO = jq + dA
	hP = jo
	goto eW
e1:
	if !(base.I32_extend8_s(fj) < 0) {
		jo = mL
		hN = fj & 31
		jp = fj<<2&384 + jn
		goto aN
	}
	F9 = m.G1
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(F9+591280+b6+2))))
	jo = b6 + 3
	hN = Ga
	jp = fj<<7&16256 + jn
	goto aN
eY:
	VE = m.G1
	VF = m.G6
	VG = *(*int32)(unsafe.Add(a, uint32(VF)))
	m.Env.PyErr_SetString(m, VG, VE+64509)
	a = m.M
	mj = 0
	mk = 1
	FL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < FL {
		d = mj
		c = b
		e = mk
		goto a
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = FM
	if FM != 0 {
		d = mj
		c = b
		e = mk
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = mj
	c = b
	e = mk
	goto a
e3:
	ju = mS
	hT = -92
e4:
	mU = m.G1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+591184+hT+92))))
	mW = m.Env.PyBytes_FromStringAndSize(m, fi+ju, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mU+928212+hT+1200))) = mW
	if mW != 0 {
		goto e5
	}
	jv = 0
	jw = 1
	mX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mX {
		d = jv
		c = b
		e = jw
		goto a
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mY
	if mY != 0 {
		d = jv
		c = b
		e = jw
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = jv
	c = b
	e = jw
	goto a
e0:
	Gd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Gd+928212+hQ+252))) = hS
	mS = js + mO
	mT = jt + 1
	if mT != 214 {
		js = mS
		hQ = hQ + 4
		jt = mT
		goto eZ
	}
	goto e3
e6:
	m0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m0 {
		goto aO
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m1
	if m1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aO:
	jx = 252
e7:
	m2 = 1
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge+928212+jx)))
	Gg = m.Env.PyObject_Hash(m, Gf)
	a = m.M
	if Gg == -1 {
		goto e8
	}
	m3 = jx + 4
	if m3 != 1200 {
		jx = m3
		goto e7
	}
	b7 = 0
	Gh = m.G1
	m4 = m.Env.PyLong_FromLong(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[231]))) = m4
	if m4 == b7 {
		d = b7
		c = b
		e = m2
		goto a
	}
	fk = 1
	Gi = m.G1
	m5 = m.Env.PyLong_FromLong(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[232]))) = m5
	if m5 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gj = m.G1
	m6 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[233]))) = m6
	if m6 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gk = m.G1
	m7 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[234]))) = m7
	if m7 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gl = m.G1
	m8 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[235]))) = m8
	if m8 == 0 {
		d = b7
		c = b
		e = fk
		goto a
	}
	Gm = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Gm
	m9 = 1
	fl = m.Env.PyTuple_Pack(m, m9, b)
	a = m.M
	if fl == 0 {
		goto e9
	}
	na = m.G1
	nb = Fn10650(m, 0, na+795152, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[236]))) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < nc {
		ne = nb
		goto fa
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = nd
	if nd != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fb:
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[236])))
	ne = Go
fa:
	if ne != 0 {
		goto aP
	}
e9:
	Gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gp == 0 {
		goto aP
	}
	d = 1
	c = b
	e = m9
	goto a
e5:
	mZ = hT + 4
	if mZ != 0 {
		ju = ju + mV
		hT = mZ
		goto e4
	}
	goto e6
e:
	FK = 1
	d = FK
	c = b
	e = FK
	goto a
E:
	if dw == 0 {
		goto W
	}
	FC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < FC {
		goto W
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = FD
	if FD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
W:
	if dy == 0 {
		goto X
	}
	FE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < FE {
		goto X
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = FF
	if FF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
X:
	if dx == 0 {
		goto Y
	}
	FG = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < FG {
		goto Y
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = FH
	if FH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
Y:
	if dz == 0 {
		d = dt
		c = du
		e = dv
		goto a
	}
	FI = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < FI {
		d = dt
		c = du
		e = dv
		goto a
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = FJ
	if FJ != 0 {
		d = dt
		c = du
		e = dv
		goto a
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	d = dt
	c = du
	e = dv
	goto a
aQ:
	FA = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < FA {
		dt = i7
		du = i8
		dv = i9
		dw = jb
		dx = jc
		dy = jd
		dz = je
		goto E
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = FB
	if FB != 0 {
		dt = i7
		du = i8
		dv = i9
		dw = jb
		dx = jc
		dy = jd
		dz = je
		goto E
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	dt = i7
	du = i8
	dv = i9
	dw = jb
	dx = jc
	dy = jd
	dz = je
	goto E
F:
	if hG == 0 {
		dt = hD
		du = hE
		dv = hF
		dw = hH
		dx = hI
		dy = hJ
		dz = hK
		goto E
	}
	i7 = hD
	i8 = hE
	i9 = hF
	ja = hG
	jb = hH
	jc = hI
	jd = hJ
	je = hK
	goto aQ
G:
	Fy = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Fy {
		hD = e9
		hE = fa
		hF = fb
		hG = fc
		hH = fd
		hI = fe
		hJ = ff
		hK = fh
		goto F
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Fz
	if Fz != 0 {
		hD = e9
		hE = fa
		hF = fb
		hG = fc
		hH = fd
		hI = fe
		hJ = ff
		hK = fh
		goto F
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	hD = e9
	hE = fa
	hF = fb
	hG = fc
	hH = fd
	hI = fe
	hJ = ff
	hK = fh
	goto F
H:
	if ds == 0 {
		goto Z
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Fw {
		goto Z
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Fx
	if Fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
Z:
	if hB == 0 {
		hD = hu
		hE = hv
		hF = hw
		hG = hx
		hH = hy
		hI = hz
		hJ = hA
		hK = hC
		goto F
	}
	e9 = hu
	fa = hv
	fb = hw
	fc = hx
	fd = hy
	fe = hz
	ff = hA
	fg = hB
	fh = hC
	goto G
I:
	Fu = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Fu {
		hu = eY
		hv = eZ
		hw = e0
		hx = e1
		hy = e2
		hz = e3
		hA = e4
		hB = e5
		hC = e6
		ds = e7
		goto H
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Fv
	if Fv != 0 {
		hu = eY
		hv = eZ
		hw = e0
		hx = e1
		hy = e2
		hz = e3
		hA = e4
		hB = e5
		hC = e6
		ds = e7
		goto H
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	hu = eY
	hv = eZ
	hw = e0
	hx = e1
	hy = e2
	hz = e3
	hA = e4
	hB = e5
	hC = e6
	ds = e7
	goto H
J:
	if ht == 0 {
		hu = hj
		hv = hk
		hw = hl
		hx = hm
		hy = hn
		hz = ho
		hA = hp
		hB = hq
		hC = hr
		ds = hs
		goto H
	}
	eY = hj
	eZ = hk
	e0 = hl
	e1 = hm
	e2 = hn
	e3 = ho
	e4 = hp
	e5 = hq
	e6 = hr
	e7 = hs
	e8 = ht
	goto I
K:
	Fs = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Fs {
		hj = eM
		hk = eN
		hl = eO
		hm = eP
		hn = eQ
		ho = eR
		hp = eS
		hq = eT
		hr = eU
		hs = eV
		ht = eW
		goto J
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Ft
	if Ft != 0 {
		hj = eM
		hk = eN
		hl = eO
		hm = eP
		hn = eQ
		ho = eR
		hp = eS
		hq = eT
		hr = eU
		hs = eV
		ht = eW
		goto J
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	hj = eM
	hk = eN
	hl = eO
	hm = eP
	hn = eQ
	ho = eR
	hp = eS
	hq = eT
	hr = eU
	hs = eV
	ht = eW
	goto J
L:
	if hi == 0 {
		hj = g7
		hk = g8
		hl = g9
		hm = ha
		hn = hb
		ho = hc
		hp = hd
		hq = he
		hr = hf
		hs = hg
		ht = hh
		goto J
	}
	eM = g7
	eN = g8
	eO = g9
	eP = ha
	eQ = hb
	eR = hc
	eS = hd
	eT = he
	eU = hf
	eV = hg
	eW = hh
	eX = hi
	goto K
aa:
	Fq = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Fq {
		g7 = gU
		g8 = gV
		g9 = gW
		ha = gX
		hb = gY
		hc = gZ
		hd = g0
		he = g1
		hf = g3
		hg = g4
		hh = g5
		hi = g6
		goto L
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Fr
	if Fr != 0 {
		g7 = gU
		g8 = gV
		g9 = gW
		ha = gX
		hb = gY
		hc = gZ
		hd = g0
		he = g1
		hf = g3
		hg = g4
		hh = g5
		hi = g6
		goto L
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	g7 = gU
	g8 = gV
	g9 = gW
	ha = gX
	hb = gY
	hc = gZ
	hd = g0
	he = g1
	hf = g3
	hg = g4
	hh = g5
	hi = g6
	goto L
M:
	if gP == 0 {
		g7 = gH
		g8 = gI
		g9 = gJ
		ha = gK
		hb = gL
		hc = gM
		hd = gN
		he = gO
		hf = gQ
		hg = gR
		hh = gS
		hi = gT
		goto L
	}
	gU = gH
	gV = gI
	gW = gJ
	gX = gK
	gY = gL
	gZ = gM
	g0 = gN
	g1 = gO
	g2 = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	goto aa
c:
	Fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Fo {
		gH = x
		gI = b
		gJ = F
		gK = G
		gL = I
		gM = J
		gN = K
		gO = L
		gP = N
		gQ = O
		gR = P
		gS = Q
		gT = R
		goto M
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Fp
	if Fp != 0 {
		gH = x
		gI = b
		gJ = F
		gK = G
		gL = I
		gM = J
		gN = K
		gO = L
		gP = N
		gQ = O
		gR = P
		gS = Q
		gT = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gH = x
	gI = b
	gJ = F
	gK = G
	gL = I
	gM = J
	gN = K
	gO = L
	gP = N
	gQ = O
	gR = P
	gS = Q
	gT = R
	goto M
f:
	Fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Fm {
		goto aR
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Fn
	if Fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	mi = 0
	if ax == mi {
		gH = x
		gI = b
		gJ = av
		gK = aw
		gL = ay
		gM = az
		gN = aA
		gO = aB
		gP = aC
		gQ = mi
		gR = aD
		gS = aE
		gT = aF
		goto M
	}
	F = av
	G = aw
	H = ax
	I = ay
	J = az
	K = aA
	L = aB
	N = aC
	O = mi
	P = aD
	Q = aE
	R = aF
	goto c
ab:
	Fl = 0
	av = l8
	as = l9
	aw = ma
	ax = Fl
	ay = mb
	az = mc
	aA = md
	aB = me
	aC = Fl
	aD = mf
	aE = mg
	aF = mh
	goto f
ac:
	l7 = 0
	l8 = lZ
	l9 = l1
	ma = l2
	mb = l3
	mc = l4
	md = l5
	me = l6
	mf = l7
	mg = l7
	mh = l7
	goto ab
aS:
	lZ = Ff
	l1 = Fg
	l2 = Fh
	l3 = Fi
	l4 = Fj
	l5 = Fk
	l6 = 0
	goto ac
A:
	Fe = 0
	Ff = gD
	Fg = gE
	Fh = Fe
	Fi = Fe
	Fj = gF
	Fk = gG
	goto aS
aT:
	gD = Fb
	gE = Fc
	gF = Fd
	gG = 0
	goto A
ad:
	i6 = 0
	av = lR
	as = lS
	aw = lT
	ax = lU
	ay = lV
	az = lW
	aA = lX
	aB = lY
	aC = i6
	aD = i6
	aE = i6
	aF = i6
	goto f
aU:
	lR = E4
	lS = E5
	lT = E6
	lU = E7
	lV = E8
	lW = E9
	lX = Fa
	lY = 0
	goto ad
aV:
	E4 = EY
	E5 = EZ
	E6 = 0
	E7 = E0
	E8 = E1
	E9 = E2
	Fa = E3
	goto aU
aW:
	EY = ET
	EZ = EU
	E0 = EV
	E1 = 0
	E2 = EW
	E3 = EX
	goto aV
b:
	ES = 0
	gD = t
	gE = u
	gF = ES
	gG = ES
	goto A
d:
	i5 = 0
	lR = ag
	lS = ah
	lT = i5
	lU = ai
	lV = i5
	lW = i5
	lX = i5
	lY = aj
	goto ad
w:
	ER = 0
	EY = eI
	EZ = eJ
	E0 = eK
	E1 = eL
	E2 = ER
	E3 = ER
	goto aV
aX:
	d = 1
	c = b
	e = 105
	goto a
o:
	EQ = 0
	av = di
	as = dj
	aw = dk
	ax = dl
	ay = dm
	az = dn
	aA = do
	aB = dp
	aC = EQ
	aD = dq
	aE = EQ
	aF = dr
	goto f
m:
	di = bX
	dj = bY
	dk = bZ
	dl = b0
	dm = b1
	dn = b2
	do = b3
	dp = b4
	dq = 0
	dr = b5
	goto o
ae:
	bX = lJ
	bY = lK
	bZ = lL
	b0 = lM
	b1 = lN
	b2 = lO
	b3 = lP
	b4 = 0
	b5 = lQ
	goto m
aY:
	lJ = EJ
	lK = EK
	lL = 0
	lM = EL
	lN = EM
	lO = EN
	lP = EO
	lQ = EP
	goto ae
aZ:
	EI = 0
	EJ = ED
	EK = EE
	EL = EF
	EM = EI
	EN = EI
	EO = EG
	EP = EH
	goto aY
x:
	ED = eE
	EE = eF
	EF = eG
	EG = 0
	EH = eH
	goto aZ
N:
	eD = 0
	av = i2
	as = p
	aw = eD
	ax = g
	ay = i3
	az = eD
	aA = eD
	aB = eD
	aC = i4
	aD = eD
	aE = eD
	aF = j
	goto f
a0:
	EC = 0
	av = Es
	as = Et
	aw = Eu
	ax = Ev
	ay = Ew
	az = Ex
	aA = Ey
	aB = Ez
	aC = EC
	aD = EC
	aE = EA
	aF = EB
	goto f
B:
	i1 = 0
	Es = gx
	Et = gy
	Eu = i1
	Ev = gz
	Ew = i1
	Ex = i1
	Ey = i1
	Ez = gA
	EA = gB
	EB = gC
	goto a0
a1:
	i0 = 0
	di = h0
	dj = p
	dk = i0
	dl = g
	dm = Er
	dn = i0
	do = i0
	dp = i0
	dq = bu
	dr = j
	goto o
O:
	Eq = 0
	EJ = iV
	EK = iW
	EL = iX
	EM = iY
	EN = Eq
	EO = Eq
	EP = iZ
	goto aY
a2:
	Ep = 0
	bX = 116
	bY = p
	bZ = co
	b0 = g
	b1 = bv
	b2 = Ep
	b3 = Ep
	b4 = Eo
	b5 = j
	goto m
P:
	iU = 0
	eM = x
	eN = b
	eO = iO
	eP = iP
	eQ = iU
	eR = iU
	eS = iU
	eT = iQ
	eU = iU
	eV = iR
	eW = iS
	eX = iT
	goto K
C:
	iO = gs
	iP = 0
	iQ = gt
	iR = gu
	iS = gv
	iT = gw
	goto P
Q:
	gs = iK
	gt = 0
	gu = iL
	gv = iM
	gw = iN
	goto C
af:
	iK = lG
	iL = 0
	iM = lH
	iN = lI
	goto Q
a3:
	lG = Em
	lH = 0
	lI = En
	goto af
a4:
	El = 0
	F = Eb
	G = Ec
	H = Ed
	I = Ee
	J = El
	K = Ef
	L = Eg
	N = Eh
	O = El
	P = Ei
	Q = Ej
	R = Ek
	goto c
p:
	Ea = 0
	Eb = da
	Ec = db
	Ed = dc
	Ee = Ea
	Ef = Ea
	Eg = dd
	Eh = de
	Ei = df
	Ej = dg
	Ek = dh
	goto a4
y:
	da = ew
	db = 0
	dc = ex
	dd = ey
	de = ez
	df = eA
	dg = eB
	dh = eC
	goto p
ag:
	ew = lA
	ex = lB
	ey = 0
	ez = lC
	eA = lD
	eB = lE
	eC = lF
	goto y
R:
	lA = iF
	lB = iG
	lC = iH
	lD = 0
	lE = iI
	lF = iJ
	goto ag
a5:
	Es = D5
	Et = aX
	Eu = D6
	Ev = S
	Ew = D7
	Ex = D8
	Ey = D9
	Ez = 0
	EA = n
	EB = ao
	goto a0
a6:
	D5 = D1
	D6 = 0
	D7 = D2
	D8 = D3
	D9 = D4
	goto a5
a7:
	D0 = 0
	D1 = DY
	D2 = D0
	D3 = D0
	D4 = DZ
	goto a6
ah:
	DY = lz
	DZ = 0
	goto a7
S:
	gr = 0
	av = jN
	as = aX
	aw = gr
	ax = S
	ay = iE
	az = gr
	aA = gr
	aB = gr
	aC = bd
	aD = gr
	aE = n
	aF = ao
	goto f
a8:
	DX = 0
	D5 = h2
	D6 = bw
	D7 = DW
	D8 = DX
	D9 = DX
	goto a5
a9:
	DV = 0
	D1 = DT
	D2 = DU
	D3 = DV
	D4 = DV
	goto a6
ba:
	gq = 0
	av = DQ
	as = aX
	aw = gq
	ax = S
	ay = gq
	az = gq
	aA = gq
	aB = DR
	aC = gq
	aD = DS
	aE = n
	aF = ao
	goto f
bb:
	gp = 0
	av = h3
	as = aX
	aw = gp
	ax = S
	ay = DP
	az = gp
	aA = gp
	aB = gp
	aC = bx
	aD = gp
	aE = n
	aF = ao
	goto f
bc:
	ly = 0
	F = DG
	G = DH
	H = DI
	I = ly
	J = ly
	K = ly
	L = DJ
	N = DK
	O = DL
	P = DM
	Q = DN
	R = DO
	goto c
bd:
	DG = Dy
	DH = 0
	DI = Dz
	DJ = DA
	DK = DB
	DL = DC
	DM = DD
	DN = DE
	DO = DF
	goto bc
ai:
	Dx = 0
	Dy = ls
	Dz = lt
	DA = Dx
	DB = lu
	DC = lv
	DD = Dx
	DE = lw
	DF = lx
	goto bd
be:
	Dw = 0
	ls = Ds
	lt = Dt
	lu = Dw
	lv = Du
	lw = Dv
	lx = Dw
	goto ai
aj:
	Dy = ll
	Dz = lm
	DA = ln
	DB = lo
	DC = lp
	DD = 0
	DE = lq
	DF = lr
	goto bd
k:
	ll = a3
	lm = a4
	ln = a5
	lo = 0
	lp = a6
	lq = a7
	lr = a8
	goto aj
n:
	Dr = 0
	ew = bS
	ex = bT
	ey = bU
	ez = bV
	eA = Dr
	eB = Dr
	eC = bW
	goto y
bf:
	gn = 0
	F = 181
	G = gn
	H = aH
	I = gn
	J = gn
	K = gn
	L = ak
	N = Dn
	O = Do
	P = gn
	Q = Dp
	R = Dq
	goto c
bg:
	Dn = 0
	Do = Dl
	Dp = al
	Dq = Dm
	goto bf
q:
	lk = 0
	Eb = fE
	Ec = cz
	Ed = aH
	Ee = lk
	Ef = aI
	Eg = ak
	Eh = lk
	Ei = lk
	Ej = al
	Ek = c9
	goto a4
r:
	lj = 0
	eM = x
	eN = b
	eO = c2
	eP = c3
	eQ = lj
	eR = lj
	eS = lj
	eT = c4
	eU = c5
	eV = c6
	eW = c7
	eX = c8
	goto K
ak:
	c2 = ld
	c3 = 0
	c4 = le
	c5 = lf
	c6 = lg
	c7 = lh
	c8 = li
	goto r
bh:
	Dk = 0
	c2 = Df
	c3 = Dg
	c4 = Dk
	c5 = Dh
	c6 = Dk
	c7 = Di
	c8 = Dj
	goto r
T:
	c2 = iy
	c3 = iz
	c4 = iA
	c5 = iB
	c6 = 0
	c7 = iC
	c8 = iD
	goto r
bi:
	De = 0
	ld = Da
	le = De
	lf = Db
	lg = De
	lh = Dc
	li = Dd
	goto ak
s:
	Da = cZ
	Db = c0
	Dc = 0
	Dd = c1
	goto bi
t:
	c2 = u0
	c3 = an
	c4 = ar
	c5 = cY
	c6 = 0
	c7 = aL
	c8 = aK
	goto r
U:
	C9 = 0
	da = is
	db = it
	dc = iu
	dd = iv
	de = iw
	df = C9
	dg = C9
	dh = ix
	goto p
bj:
	ir = 0
	i7 = x
	i8 = b
	i9 = C7
	ja = C8
	jb = ir
	jc = ir
	jd = ir
	je = ir
	goto aQ
bk:
	av = C1
	as = cF
	aw = D
	ax = k
	ay = C2
	az = C3
	aA = C4
	aB = r
	aC = U
	aD = C5
	aE = C6
	aF = 0
	goto f
i:
	iq = 0
	C1 = ke
	C2 = iq
	C3 = iq
	C4 = iq
	C5 = aV
	C6 = iq
	goto bk
bl:
	C1 = CY
	C2 = 0
	C3 = CZ
	C4 = C0
	C5 = aZ
	C6 = kh
	goto bk
al:
	CX = 0
	is = lc
	it = D
	iu = k
	iv = r
	iw = CX
	ix = CX
	goto U
bm:
	CW = 0
	DG = CP
	DH = CQ
	DI = CR
	DJ = CS
	DK = CT
	DL = CU
	DM = CW
	DN = CW
	DO = CV
	goto bc
am:
	CP = k6
	CQ = k7
	CR = k8
	CS = k9
	CT = 0
	CU = la
	CV = lb
	goto bm
bn:
	F = 349
	G = D
	H = k
	I = CI
	J = CJ
	K = CK
	L = r
	N = CL
	O = 0
	P = CM
	Q = CN
	R = CO
	goto c
bo:
	CI = CC
	CJ = 0
	CK = CD
	CL = CE
	CM = CF
	CN = CG
	CO = CH
	goto bn
bp:
	CC = Cx
	CD = 0
	CE = Cy
	CF = Cz
	CG = CA
	CH = CB
	goto bo
bq:
	k5 = 0
	Cx = k5
	Cy = Cv
	Cz = k5
	CA = k5
	CB = Cw
	goto bp
g:
	Cu = 0
	CC = bh
	CD = s
	CE = Cu
	CF = aS
	CG = Cu
	CH = aQ
	goto bo
br:
	k4 = 0
	F = 431
	G = Cp
	H = o
	I = k4
	J = k4
	K = k4
	L = y
	N = Cq
	O = Cr
	P = Cs
	Q = Ct
	R = f
	goto c
D:
	k3 = 0
	Cp = a0
	Cq = k3
	Cr = gm
	Cs = k3
	Ct = k3
	goto br
bs:
	ip = 0
	F = 445
	G = ip
	H = o
	I = ip
	J = ip
	K = ip
	L = y
	N = Cl
	O = Cm
	P = Cn
	Q = Co
	R = f
	goto c
bt:
	Cl = Ci
	Cm = Cj
	Cn = 0
	Co = Ck
	goto bs
bu:
	Ci = 0
	Cj = Ch
	Ck = bE
	goto bt
bv:
	ev = 0
	F = 460
	G = ev
	H = o
	I = ev
	J = ev
	K = ev
	L = y
	N = ev
	O = Cg
	P = bG
	Q = ev
	R = f
	goto c
V:
	k2 = 0
	bX = ij
	bY = ik
	bZ = k2
	b0 = il
	b1 = k2
	b2 = k2
	b3 = im
	b4 = in
	b5 = io
	goto m
bw:
	k1 = 0
	F = 463
	G = Cb
	H = o
	I = k1
	J = k1
	K = k1
	L = y
	N = Cc
	O = Cd
	P = Ce
	Q = Cf
	R = f
	goto c
bx:
	Cb = ek
	Cc = B8
	Cd = B9
	Ce = 0
	Cf = Ca
	goto bw
by:
	B8 = 0
	B9 = B7
	Ca = bI
	goto bx
j:
	k0 = 0
	bX = ic
	bY = i
	bZ = aU
	b0 = w
	b1 = k0
	b2 = k0
	b3 = k0
	b4 = z
	b5 = l
	goto m
bz:
	kZ = 0
	di = B6
	dj = i
	dk = au
	dl = w
	dm = kZ
	dn = kZ
	do = kZ
	dp = z
	dq = id
	dr = l
	goto o
bA:
	kY = 0
	lJ = B1
	lK = B2
	lL = B3
	lM = B4
	lN = kY
	lO = kY
	lP = kY
	lQ = B5
	goto ae
h:
	kX = 0
	di = em
	dj = i
	dk = aP
	dl = w
	dm = A
	dn = kX
	do = kX
	dp = kX
	dq = bL
	dr = l
	goto o
bB:
	kW = 0
	av = BZ
	as = i
	aw = kD
	ax = w
	ay = A
	az = B0
	aA = kW
	aB = kW
	aC = kW
	aD = bL
	aE = a1
	aF = l
	goto f
bC:
	BZ = BY
	B0 = 0
	goto bB
bD:
	kV = 0
	bX = BV
	bY = aN
	bZ = bn
	b0 = BW
	b1 = kV
	b2 = kV
	b3 = kV
	b4 = BX
	b5 = bj
	goto m
an:
	BV = 539
	BW = bN
	BX = kU
	goto bD
u:
	gD = cV
	gE = cW
	gF = 0
	gG = cX
	goto A
v:
	kT = 0
	Ff = cS
	Fg = cT
	Fh = cU
	Fi = kT
	Fj = kT
	Fk = kT
	goto aS
bE:
	ii = 0
	lZ = BS
	l1 = BT
	l2 = ii
	l3 = ii
	l4 = ii
	l5 = ii
	l6 = BU
	goto ac
bF:
	d = 1
	c = b
	e = 610
	goto a
bG:
	kS = 0
	da = BN
	db = BO
	dc = BP
	dd = kS
	de = BQ
	df = kS
	dg = kS
	dh = BR
	goto p
z:
	BN = 610
	BO = cR
	BP = aT
	BQ = 0
	BR = eu
	goto bG
bH:
	BM = 0
	ET = 83
	EU = dT
	EV = dU
	EW = BM
	EX = BM
	goto aW
e8:
	d = 0
	c = b
	e = m2
	goto a
aP:
	Gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gq != 0 {
		goto e
	}
	Gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gr != 0 {
		goto e
	}
	jy = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[236])))
	nf = Fn10650(m, Gs, jy+795240, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[237]))) = nf
	if nf != 0 {
		goto fc
	}
	Gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if Gt != 0 {
		goto e
	}
fc:
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[238])))
	if Gv == 0 {
		goto fd
	}
	jz = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[224])))
	Gx = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[239])))
	Gy = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[240])))
	Gz = m.Env.PyObject_SetAttr(m, Gw, Gx, Gy)
	a = m.M
	if Gz < 0 {
		goto e
	}
fd:
	jA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if jA == 0 {
		goto e
	}
	GA = m.G1
	GB = m.Env.PyDict_GetItemString(m, jA, GA+61009)
	a = m.M
	if GB != 0 {
		goto fe
	}
	ng = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[224])))
	GD = m.Env.PyDict_SetItemString(m, jA, ng+61009, GC)
	a = m.M
	if GD < 0 {
		goto e
	}
fe:
	GE = Fn10651(m)
	a = m.M
	if GE < 0 {
		goto e
	}
	GF = Fn10652(m)
	a = m.M
	if GF < 0 {
		goto e
	}
	GG = Fn10653(m)
	a = m.M
	if GG < 0 {
		goto e
	}
	GH = Fn10654(m)
	a = m.M
	if GH < 0 {
		goto e
	}
	GI = Fn10655(m)
	a = m.M
	if GI < 0 {
		goto e
	}
	GJ = Fn10656(m)
	a = m.M
	if GJ < 0 {
		goto e
	}
	GK = Fn10657(m)
	a = m.M
	if GK < 0 {
		goto e
	}
	GL = Fn10658(m)
	a = m.M
	if GL < 0 {
		goto e
	}
	x = 1
	GM = Fn10659(m)
	a = m.M
	if !(0 <= GM) {
		d = x
		c = b
		e = 1
		goto a
	}
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[241])))
	nh = 0
	dB = Fn10660(m, GO, nh, nh)
	a = m.M
	if dB == 0 {
		d = x
		c = b
		e = 65
		goto a
	}
	jB = 0
	ni = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[225])))
	GQ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[241])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, dB)
	a = m.M
	if !(jB <= GR) {
		gD = 65
		gE = dB
		gF = jB
		gG = 0
		goto A
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nj {
		goto bI
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nk
	if nk != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bI:
	jC = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[244])))
	a9 = Fn10660(m, GU, b+48, 2)
	a = m.M
	if a9 == 0 {
		d = x
		c = b
		e = 66
		goto a
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[243])))
	hU = 66
	nn = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[242])))
	dC = Fn10661(m, a9, nn)
	a = m.M
	if dC == 0 {
		Fb = hU
		Fc = a9
		Fd = jB
		goto aT
	}
	no = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[225])))
	GX = m.Env.PyDict_SetItem(m, GW, nn, dC)
	a = m.M
	if !(no <= GX) {
		ET = hU
		EU = a9
		EV = dC
		EW = 0
		EX = no
		goto aW
	}
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < np {
		goto bJ
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nq
	if nq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bJ:
	dD = Fn10661(m, a9, nm)
	a = m.M
	if dD == 0 {
		t = hU
		u = a9
		goto b
	}
	nr = 0
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[225])))
	G4 = m.Env.PyDict_SetItem(m, GZ, nm, dD)
	a = m.M
	if G4 < nr {
		ag = hU
		ah = a9
		ai = dD
		aj = nr
		goto d
	}
	ns = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ns {
		goto bK
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nt
	if nt != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bK:
	nu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nu {
		goto bL
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nv
	if nv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bL:
	jD = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[247])))
	ba = Fn10660(m, Hc, b+48, 2)
	a = m.M
	if ba == 0 {
		d = x
		c = b
		e = 67
		goto a
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[246])))
	hV = 67
	ny = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[245])))
	dE = Fn10661(m, ba, ny)
	a = m.M
	if dE == 0 {
		t = hV
		u = ba
		goto b
	}
	nz = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[225])))
	Hf = m.Env.PyDict_SetItem(m, He, ny, dE)
	a = m.M
	if Hf < nz {
		eI = hV
		eJ = ba
		eK = dE
		eL = nz
		goto w
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nA {
		goto bM
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nB
	if nB != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bM:
	dF = Fn10661(m, ba, nx)
	a = m.M
	if dF == 0 {
		t = hV
		u = ba
		goto b
	}
	nC = 0
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[225])))
	Hi = m.Env.PyDict_SetItem(m, Hh, nx, dF)
	a = m.M
	if Hi < nC {
		ag = hV
		ah = ba
		ai = dF
		aj = nC
		goto d
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nD {
		goto bN
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nE
	if nE != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bN:
	nF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nF {
		goto bO
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nG
	if nG != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bO:
	nH = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hj
	Hk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[249])))
	b8 = Fn10660(m, Hk, b+48, 1)
	a = m.M
	if b8 == 0 {
		d = 1
		c = b
		e = 68
		goto a
	}
	nI = 68
	Hl = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[248])))
	dG = Fn10661(m, b8, nJ)
	a = m.M
	if dG == 0 {
		t = nI
		u = b8
		goto b
	}
	nK = 0
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[225])))
	Ho = m.Env.PyDict_SetItem(m, Hn, nJ, dG)
	a = m.M
	if Ho < nK {
		ag = nI
		ah = b8
		ai = dG
		aj = nK
		goto d
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nL {
		goto bP
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nM
	if nM != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bP:
	nN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nN {
		goto bQ
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nO
	if nO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bQ:
	nP = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[251])))
	b9 = Fn10660(m, Hq, b+48, 1)
	a = m.M
	if b9 == 0 {
		d = 1
		c = b
		e = 69
		goto a
	}
	nQ = 69
	Hr = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[250])))
	dH = Fn10661(m, b9, nR)
	a = m.M
	if dH == 0 {
		t = nQ
		u = b9
		goto b
	}
	nS = 0
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[225])))
	Hu = m.Env.PyDict_SetItem(m, Ht, nR, dH)
	a = m.M
	if Hu < nS {
		ag = nQ
		ah = b9
		ai = dH
		aj = nS
		goto d
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nT {
		goto bR
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nU
	if nU != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	nV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nV {
		goto bS
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nW
	if nW != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bS:
	nX = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[253])))
	ca = Fn10660(m, Hw, b+48, 1)
	a = m.M
	if ca == 0 {
		d = 1
		c = b
		e = 70
		goto a
	}
	nY = 70
	Hx = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[252])))
	dI = Fn10661(m, ca, nZ)
	a = m.M
	if dI == 0 {
		t = nY
		u = ca
		goto b
	}
	n0 = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[225])))
	HA = m.Env.PyDict_SetItem(m, Hz, nZ, dI)
	a = m.M
	if HA < n0 {
		ag = nY
		ah = ca
		ai = dI
		aj = n0
		goto d
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < n1 {
		goto bT
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = n2
	if n2 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bT:
	n3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bU:
	jE = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[256])))
	bb = Fn10660(m, HD, b+48, 2)
	a = m.M
	if bb == 0 {
		d = 1
		c = b
		e = 72
		goto a
	}
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[255])))
	hW = 72
	n7 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[254])))
	dJ = Fn10661(m, bb, n7)
	a = m.M
	if dJ == 0 {
		t = hW
		u = bb
		goto b
	}
	n8 = 0
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[225])))
	HG = m.Env.PyDict_SetItem(m, HF, n7, dJ)
	a = m.M
	if HG < n8 {
		eI = hW
		eJ = bb
		eK = dJ
		eL = n8
		goto w
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < n9 {
		goto bV
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = oa
	if oa != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bV:
	dK = Fn10661(m, bb, n6)
	a = m.M
	if dK == 0 {
		t = hW
		u = bb
		goto b
	}
	ob = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[225])))
	HJ = m.Env.PyDict_SetItem(m, HI, n6, dK)
	a = m.M
	if HJ < ob {
		ag = hW
		ah = bb
		ai = dK
		aj = ob
		goto d
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oc {
		goto bW
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = od
	if od != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bW:
	oe = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oe {
		goto bX
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = of
	if of != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bX:
	og = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[258])))
	cb = Fn10660(m, HL, b+48, 1)
	a = m.M
	if cb == 0 {
		d = 1
		c = b
		e = 74
		goto a
	}
	oh = 74
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[257])))
	dL = Fn10661(m, cb, HN)
	a = m.M
	if dL == 0 {
		t = oh
		u = cb
		goto b
	}
	oi = 0
	oj = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[225])))
	HP = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[259])))
	HQ = m.Env.PyDict_SetItem(m, HO, HP, dL)
	a = m.M
	if HQ < oi {
		ag = oh
		ah = cb
		ai = dL
		aj = oi
		goto d
	}
	ok = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ok {
		goto bY
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ol
	if ol != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bY:
	om = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < om {
		goto bZ
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = on
	if on != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bZ:
	oo = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HR
	HS = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[261])))
	cc = Fn10660(m, HS, b+48, 1)
	a = m.M
	if cc == 0 {
		d = 1
		c = b
		e = 75
		goto a
	}
	op = 75
	HT = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[260])))
	dM = Fn10661(m, cc, oq)
	a = m.M
	if dM == 0 {
		t = op
		u = cc
		goto b
	}
	or = 0
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[225])))
	HW = m.Env.PyDict_SetItem(m, HV, oq, dM)
	a = m.M
	if HW < or {
		ag = op
		ah = cc
		ai = dM
		aj = or
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < os {
		goto b0
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ot
	if ot != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
b0:
	ou = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ou {
		goto b1
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ov
	if ov != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
b1:
	ow = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[263])))
	cd = Fn10660(m, HY, b+48, 1)
	a = m.M
	if cd == 0 {
		d = 1
		c = b
		e = 76
		goto a
	}
	ox = 76
	HZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[262])))
	dN = Fn10661(m, cd, oy)
	a = m.M
	if dN == 0 {
		t = ox
		u = cd
		goto b
	}
	oz = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[225])))
	H2 = m.Env.PyDict_SetItem(m, H1, oy, dN)
	a = m.M
	if H2 < oz {
		ag = ox
		ah = cd
		ai = dN
		aj = oz
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oA {
		goto b2
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oB
	if oB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
b2:
	oC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oC {
		goto b3
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oD
	if oD != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
b3:
	oE = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H3
	H4 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[265])))
	ce = Fn10660(m, H4, b+48, 1)
	a = m.M
	if ce == 0 {
		d = 1
		c = b
		e = 77
		goto a
	}
	oF = 77
	H5 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[264])))
	dO = Fn10661(m, ce, oG)
	a = m.M
	if dO == 0 {
		t = oF
		u = ce
		goto b
	}
	oH = 0
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[225])))
	H8 = m.Env.PyDict_SetItem(m, H7, oG, dO)
	a = m.M
	if H8 < oH {
		ag = oF
		ah = ce
		ai = dO
		aj = oH
		goto d
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < oI {
		goto b4
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oJ
	if oJ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
b4:
	oK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oK {
		goto b5
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = oL
	if oL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b5:
	hX = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[269])))
	aG = Fn10660(m, Ic, b+48, 3)
	a = m.M
	if aG == 0 {
		d = 1
		c = b
		e = 78
		goto a
	}
	jF = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[268])))
	oN = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[267])))
	dP = 78
	oO = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[266])))
	dQ = Fn10661(m, aG, oO)
	a = m.M
	if dQ == 0 {
		t = dP
		u = aG
		goto b
	}
	oP = 0
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[225])))
	If = m.Env.PyDict_SetItem(m, Ie, oO, dQ)
	a = m.M
	if If < oP {
		eI = dP
		eJ = aG
		eK = dQ
		eL = oP
		goto w
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oQ {
		goto b6
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oR
	if oR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
b6:
	dR = Fn10661(m, aG, oN)
	a = m.M
	if dR == 0 {
		t = dP
		u = aG
		goto b
	}
	oS = 0
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[225])))
	Ii = m.Env.PyDict_SetItem(m, Ih, oN, dR)
	a = m.M
	if Ii < oS {
		eI = dP
		eJ = aG
		eK = dR
		eL = oS
		goto w
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oT {
		goto b7
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oU
	if oU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
b7:
	dS = Fn10661(m, aG, oM)
	a = m.M
	if dS == 0 {
		t = dP
		u = aG
		goto b
	}
	oV = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[225])))
	Il = m.Env.PyDict_SetItem(m, Ik, oM, dS)
	a = m.M
	if Il < oV {
		ag = dP
		ah = aG
		ai = dS
		aj = oV
		goto d
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oW {
		goto b8
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oX
	if oX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
b8:
	oY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oY {
		goto b9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oZ
	if oZ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b9:
	br = m.G1
	VR = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = VT
	Im = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Im
	VU = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = VW
	In = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[277])))
	dT = Fn10660(m, In, b+48, 13)
	a = m.M
	if dT == 0 {
		d = 1
		c = b
		e = 83
		goto a
	}
	cf = m.G1
	VX = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = VZ
	Io = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Io
	V0 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = V2
	jG = 0
ff:
	o0 = *(*int32)(unsafe.Add(a, uint32(b+48+jG)))
	dU = Fn10661(m, dT, o0)
	a = m.M
	if dU == 0 {
		goto bH
	}
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[225])))
	Ir = m.Env.PyDict_SetItem(m, Iq, o0, dU)
	a = m.M
	if Ir < 0 {
		goto bH
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < o1 {
		goto ca
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = o2
	if o2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ca:
	o3 = jG + 4
	if o3 != 52 {
		jG = o3
		goto ff
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < o4 {
		goto cb
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = o5
	if o5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cb:
	o6 = m.G1
	V3 = *(*int64)(unsafe.Add(a, uint32(o6)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V3
	Is = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[279])))
	bc = Fn10660(m, Is, b+48, 2)
	a = m.M
	if bc == 0 {
		d = 1
		c = b
		e = 98
		goto a
	}
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[280])))
	hY = 98
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[278])))
	dV = Fn10661(m, bc, o9)
	a = m.M
	if dV == 0 {
		t = hY
		u = bc
		goto b
	}
	pa = 0
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[225])))
	Iv = m.Env.PyDict_SetItem(m, Iu, o9, dV)
	a = m.M
	if Iv < pa {
		eI = hY
		eJ = bc
		eK = dV
		eL = pa
		goto w
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pb {
		goto cc
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pc
	if pc != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cc:
	dW = Fn10661(m, bc, o8)
	a = m.M
	if dW == 0 {
		t = hY
		u = bc
		goto b
	}
	pd = 0
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[225])))
	Iy = m.Env.PyDict_SetItem(m, Ix, o8, dW)
	a = m.M
	if Iy < pd {
		ag = hY
		ah = bc
		ai = dW
		aj = pd
		goto d
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pe {
		goto cd
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pf
	if pf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cd:
	pg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pg {
		goto ce
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ph
	if ph != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ce:
	pi = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[282])))
	cg = Fn10660(m, IA, b+48, 1)
	a = m.M
	if cg == 0 {
		d = 1
		c = b
		e = 99
		goto a
	}
	pj = 99
	IB = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[281])))
	dX = Fn10661(m, cg, pk)
	a = m.M
	if dX == 0 {
		t = pj
		u = cg
		goto b
	}
	pl = 0
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[225])))
	IE = m.Env.PyDict_SetItem(m, ID, pk, dX)
	a = m.M
	if IE < pl {
		ag = pj
		ah = cg
		ai = dX
		aj = pl
		goto d
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < pm {
		goto cf
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pn
	if pn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cf:
	po = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < po {
		goto cg
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pp
	if pp != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cg:
	pq = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[284])))
	ch = Fn10660(m, IG, b+48, 1)
	a = m.M
	if ch == 0 {
		d = 1
		c = b
		e = 100
		goto a
	}
	pr = 100
	IH = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[283])))
	dY = Fn10661(m, ch, ps)
	a = m.M
	if dY == 0 {
		t = pr
		u = ch
		goto b
	}
	pt = 0
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[225])))
	IK = m.Env.PyDict_SetItem(m, IJ, ps, dY)
	a = m.M
	if IK < pt {
		ag = pr
		ah = ch
		ai = dY
		aj = pt
		goto d
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pu {
		goto ch
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pv
	if pv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ch:
	pw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pw {
		goto ci
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = px
	if px != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ci:
	py = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[286])))
	ci = Fn10660(m, IM, b+48, 1)
	a = m.M
	if ci == 0 {
		d = 1
		c = b
		e = 101
		goto a
	}
	pz = 101
	IN = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[285])))
	dZ = Fn10661(m, ci, pA)
	a = m.M
	if dZ == 0 {
		t = pz
		u = ci
		goto b
	}
	pB = 0
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[225])))
	IQ = m.Env.PyDict_SetItem(m, IP, pA, dZ)
	a = m.M
	if IQ < pB {
		ag = pz
		ah = ci
		ai = dZ
		aj = pB
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pC {
		goto cj
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pD
	if pD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cj:
	pE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pE {
		goto ck
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pF
	if pF != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ck:
	pG = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IR
	IS = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[288])))
	cj = Fn10660(m, IS, b+48, 1)
	a = m.M
	if cj == 0 {
		d = 1
		c = b
		e = 102
		goto a
	}
	pH = 102
	IT = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[287])))
	d0 = Fn10661(m, cj, pI)
	a = m.M
	if d0 == 0 {
		t = pH
		u = cj
		goto b
	}
	pJ = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[225])))
	IW = m.Env.PyDict_SetItem(m, IV, pI, d0)
	a = m.M
	if IW < pJ {
		ag = pH
		ah = cj
		ai = d0
		aj = pJ
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pK {
		goto cl
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pL
	if pL != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
cl:
	pM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pM {
		goto cm
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pN
	if pN != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cm:
	pO = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IX
	IY = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[290])))
	ck = Fn10660(m, IY, b+48, 1)
	a = m.M
	if ck == 0 {
		d = 1
		c = b
		e = 103
		goto a
	}
	pP = 103
	IZ = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[289])))
	d1 = Fn10661(m, ck, pQ)
	a = m.M
	if d1 == 0 {
		t = pP
		u = ck
		goto b
	}
	pR = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[225])))
	I2 = m.Env.PyDict_SetItem(m, I1, pQ, d1)
	a = m.M
	if I2 < pR {
		ag = pP
		ah = ck
		ai = d1
		aj = pR
		goto d
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pS {
		goto cn
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pT
	if pT != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
cn:
	pU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pU {
		goto co
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = pV
	if pV != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
co:
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[250])))
	d2 = Fn10662(m, I4)
	a = m.M
	if d2 == 0 {
		goto aX
	}
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[239])))
	fm = Fn10662(m, I6)
	a = m.M
	if fm == 0 {
		bk = 0
		gU = x
		gV = b
		gW = 105
		gX = bk
		gY = bk
		gZ = bk
		g0 = bk
		g1 = bk
		g2 = d2
		g3 = bk
		g4 = bk
		g5 = bk
		g6 = bk
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	d3 = Fn10663(m, d2, b+52, -2147483647)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pW {
		goto cp
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pX
	if pX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cp:
	pY = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pY {
		goto cq
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pZ
	if pZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cq:
	if d3 == 0 {
		goto aX
	}
	hZ = 0
	p0 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[225])))
	I8 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[291])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, d3)
	a = m.M
	if !(hZ <= I9) {
		gD = 105
		gE = d3
		gF = hZ
		gG = 0
		goto A
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < p1 {
		goto cr
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = p2
	if p2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cr:
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[242])))
	d4 = Fn10662(m, Jb)
	a = m.M
	if d4 == 0 {
		d = 1
		c = b
		e = 108
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	p3 = 108
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		Fb = p3
		Fc = d4
		Fd = hZ
		goto aT
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < p4 {
		goto cs
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = p5
	if p5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cs:
	p6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p6 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p6 + 1
fg:
	j = Fn10664(m, V)
	a = m.M
	if j == 0 {
		bs = 0
		av = p3
		as = V
		aw = bs
		ax = bs
		ay = bs
		az = hZ
		aA = bs
		aB = bs
		aC = V
		aD = bs
		aE = bs
		aF = bs
		goto f
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p7 {
		goto ct
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p8
	if p8 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ct:
	p = Fn10665(m, j)
	a = m.M
	if p == 0 {
		bt = 0
		gU = x
		gV = b
		gW = 108
		gX = bt
		gY = bt
		gZ = bt
		g0 = bt
		g1 = bt
		g2 = V
		g3 = bt
		g4 = bt
		g5 = bt
		g6 = j
		goto aa
	}
	p9 = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[292])))
	Jc = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[293])))
	g = Fn10666(m, p, j, qb, qb, Jc, p9)
	a = m.M
	if g == 0 {
		cl = 0
		av = 108
		as = p
		aw = cl
		ax = cl
		ay = p9
		az = cl
		aA = cl
		aB = cl
		aC = V
		aD = cl
		aE = cl
		aF = j
		goto f
	}
	if j == V {
		goto fh
	}
	qc = 0
	Jd = m.G1
	Je = m.Env.PyDict_SetItemString(m, g, Jd+76538, V)
	a = m.M
	if !(qc <= Je) {
		i2 = 108
		i3 = qc
		i4 = V
		goto N
	}
fh:
	qd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qd {
		goto cu
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qe
	if qe != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cu:
	fn = 109
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		eE = fn
		eF = p
		eG = g
		eH = j
		goto x
	}
	qf = 0
	qg = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[257])))
	Jg = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[294])))
	Jh = m.Env.PyDict_SetItem(m, aW, Jf, Jg)
	a = m.M
	if Jh < qf {
		i2 = fn
		i3 = qf
		i4 = aW
		goto N
	}
	qh = 0
	qi = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[295])))
	Jj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[296])))
	Jk = m.Env.PyDict_SetItem(m, aW, Ji, Jj)
	a = m.M
	if Jk < qh {
		i2 = fn
		i3 = qh
		i4 = aW
		goto N
	}
	jH = 0
	fo = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[297])))
	Jm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[293])))
	Jn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[225])))
	Jo = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[298])))
	bl = Fn10667(m, fo+794800, Jl, jH, Jm, Jn, Jo)
	a = m.M
	if bl == jH {
		i2 = fn
		i3 = jH
		i4 = aW
		goto N
	}
	Jp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aW
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp + 1
	if fp == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	Jq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Jr = m.G9
	Js = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[299])))
	if Jq != Jr {
		goto fi
	}
	Jt = m.Env.PyDict_SetItem(m, g, qj, bl)
	a = m.M
	qk = Jt
fj:
	ql = 0
	if qk < ql {
		gx = fn
		gy = p
		gz = g
		gA = ql
		gB = bl
		gC = j
		goto B
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < qm {
		goto cv
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = qn
	if qn != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cv:
	h0 = 112
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		eE = h0
		eF = p
		eG = g
		eH = j
		goto x
	}
	qo = 0
	qp = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[295])))
	Jw = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[294])))
	Jx = m.Env.PyDict_SetItem(m, bu, Jv, Jw)
	a = m.M
	if Jx < qo {
		Er = qo
		goto a1
	}
	jI = 0
	fq = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[300])))
	Jz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[293])))
	JA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[225])))
	JB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[301])))
	cm = Fn10667(m, fq+794816, Jy, jI, Jz, JA, JB)
	a = m.M
	if cm == jI {
		Er = jI
		goto a1
	}
	JC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = bu
	fr = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fr {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fr + 1
	if fr == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ap:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	cn = Fn10663(m, JE, b+52, -2147483647)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qr {
		goto cw
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qs
	if qs != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cw:
	if cn == 0 {
		iV = h0
		iW = p
		iX = g
		iY = qq
		iZ = j
		goto O
	}
	JF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	JG = m.G9
	JH = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[257])))
	if JF != JG {
		goto fk
	}
	JI = m.Env.PyDict_SetItem(m, g, qt, cn)
	a = m.M
	qu = JI
fl:
	qv = 0
	if qu < qv {
		gx = h0
		gy = p
		gz = g
		gA = qv
		gB = cn
		gC = j
		goto B
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qw {
		goto cx
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qx
	if qx != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cx:
	jJ = 0
	qy = 117
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[243])))
	co = Fn10662(m, JL)
	a = m.M
	if co == jJ {
		iV = qy
		iW = p
		iX = g
		iY = jJ
		iZ = j
		goto O
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto fm
	}
	qz = 0
	lJ = 116
	lK = p
	lL = co
	lM = g
	lN = jJ
	lO = qz
	lP = qz
	lQ = j
	goto ae
fi:
	Ju = m.Env.PyObject_SetItem(m, g, qj, bl)
	a = m.M
	qk = Ju
	goto fj
fk:
	JJ = m.Env.PyObject_SetItem(m, g, qt, cn)
	a = m.M
	qu = JJ
	goto fl
fm:
	qA = 0
	qB = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[295])))
	JN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[303])))
	JO = m.Env.PyDict_SetItem(m, bv, JM, JN)
	a = m.M
	if JO < qA {
		Eo = qA
		goto a2
	}
	jK = 0
	fs = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[304])))
	JQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[293])))
	JR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[225])))
	JS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[305])))
	cp = Fn10667(m, fs+794832, JP, jK, JQ, JR, JS)
	a = m.M
	if cp == jK {
		Eo = jK
		goto a2
	}
	JT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = bv
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft + 1
	if ft == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	fu = Fn10663(m, co, b+52, -2147483647)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qC {
		goto cy
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qD
	if qD != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cy:
	qE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qE {
		goto cz
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qF
	if qF != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cz:
	if fu == 0 {
		eE = qy
		eF = p
		eG = g
		eH = j
		goto x
	}
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qG
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu
	cq = Fn10663(m, JV, b+52, -2147483647)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qH {
		goto cA
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qI
	if qI != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cA:
	if cq == 0 {
		iV = 116
		iW = p
		iX = g
		iY = qG
		iZ = j
		goto O
	}
	JW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	JX = m.G9
	JY = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[306])))
	if JW != JX {
		goto fn
	}
	JZ = m.Env.PyDict_SetItem(m, g, qJ, cq)
	a = m.M
	qK = JZ
fo:
	qL = 0
	if qL <= qK {
		goto fp
	}
	gx = 116
	gy = p
	gz = g
	gA = qL
	gB = cq
	gC = j
	goto B
fn:
	J0 = m.Env.PyObject_SetItem(m, g, qJ, cq)
	a = m.M
	qK = J0
	goto fo
fp:
	qM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qM {
		goto cB
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qN
	if qN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cB:
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[292])))
	cr = Fn10668(m, p, J2, j, g)
	a = m.M
	if cr == 0 {
		ED = 108
		EE = p
		EF = g
		EG = 0
		EH = j
		goto aZ
	}
	J3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	qO = 0
	qP = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[225])))
	J5 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[292])))
	J6 = m.Env.PyDict_SetItem(m, J4, J5, cr)
	a = m.M
	if !(qO <= J6) {
		gx = 108
		gy = p
		gz = g
		gA = qO
		gB = cr
		gC = j
		goto B
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qQ {
		goto cC
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qR
	if qR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cC:
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qS {
		goto cD
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qT
	if qT != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cD:
	qU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < qU {
		goto cE
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = qV
	if qV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cE:
	qW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qW {
		goto cF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qX
	if qX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cF:
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[292])))
	d5 = Fn10662(m, J8)
	a = m.M
	if d5 == 0 {
		d = 1
		c = b
		e = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W == 0 {
		Em = 122
		En = d5
		goto a3
	}
	qY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qY {
		goto cG
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qZ
	if qZ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cG:
	q0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q0 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = q0 + 1
fq:
	h1 = 122
	S = Fn10664(m, W)
	a = m.M
	if S == 0 {
		cs = 0
		l8 = h1
		l9 = W
		ma = cs
		mb = cs
		mc = cs
		md = cs
		me = cs
		mf = cs
		mg = cs
		mh = W
		goto ab
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q1 {
		goto cH
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q2
	if q2 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cH:
	jL = 0
	ao = Fn10665(m, S)
	a = m.M
	if ao == jL {
		eI = h1
		eJ = W
		eK = S
		eL = jL
		goto w
	}
	jM = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[307])))
	J9 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[293])))
	Ka = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[308])))
	n = Fn10666(m, ao, S, q3, q3, J9, Ka)
	a = m.M
	if n == 0 {
		iV = h1
		iW = W
		iX = S
		iY = jL
		iZ = ao
		goto O
	}
	if S == W {
		goto fr
	}
	q4 = 0
	Kb = m.G1
	Kc = m.Env.PyDict_SetItemString(m, n, Kb+76538, W)
	a = m.M
	if Kc < q4 {
		gx = h1
		gy = W
		gz = S
		gA = q4
		gB = n
		gC = ao
		goto B
	}
fr:
	q5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q5 {
		goto cI
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q6
	if q6 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cI:
	q7 = 0
	aX = m.Env.PyList_New(m, q7)
	a = m.M
	if aX == 0 {
		iF = 122
		iG = S
		iH = q7
		iI = n
		iJ = ao
		goto R
	}
	jN = 130
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		lz = jN
		goto ah
	}
	q8 = 0
	q9 = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[257])))
	Ke = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[294])))
	Kf = m.Env.PyDict_SetItem(m, bd, Kd, Ke)
	a = m.M
	if Kf < q8 {
		iE = q8
		goto S
	}
	ra = 0
	rb = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[306])))
	Kh = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[303])))
	Ki = m.Env.PyDict_SetItem(m, bd, Kg, Kh)
	a = m.M
	if Ki < ra {
		iE = ra
		goto S
	}
	rc = 0
	rd = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[295])))
	Kk = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[296])))
	Kl = m.Env.PyDict_SetItem(m, bd, Kj, Kk)
	a = m.M
	if Kl < rc {
		iE = rc
		goto S
	}
	jO = 0
	fv = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[309])))
	Kn = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[293])))
	Ko = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[225])))
	Kp = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[310])))
	aY = Fn10667(m, fv+794848, Km, jO, Kn, Ko, Kp)
	a = m.M
	if aY == jO {
		iE = jO
		goto S
	}
	Kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	Kr = m.Env.PyList_Append(m, aX, aY)
	a = m.M
	Ks = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jP
	re = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < re {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = re + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = bd
	fw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fw + 1
	if fw == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ar:
	Kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ku = m.G9
	Kv = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[299])))
	if Kt != Ku {
		goto ft
	}
	Kw = m.Env.PyDict_SetItem(m, n, rf, aY)
	a = m.M
	rg = Kw
fu:
	rh = 0
	if rh <= rg {
		goto fv
	}
	fx = 0
	av = jN
	as = aX
	aw = fx
	ax = S
	ay = fx
	az = fx
	aA = fx
	aB = aY
	aC = fx
	aD = rh
	aE = n
	aF = ao
	goto f
ft:
	Kx = m.Env.PyObject_SetItem(m, n, rf, aY)
	a = m.M
	rg = Kx
	goto fu
fv:
	ri = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ri {
		goto cJ
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rj
	if rj != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cJ:
	h2 = 138
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		lz = h2
		goto ah
	}
	rk = 0
	rl = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[295])))
	Kz = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[303])))
	KA = m.Env.PyDict_SetItem(m, bw, Ky, Kz)
	a = m.M
	if KA < rk {
		DW = rk
		goto a8
	}
	jQ = 0
	fy = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[312])))
	KC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[293])))
	KD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[225])))
	KE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[313])))
	ct = Fn10667(m, fy+794864, KB, jQ, KC, KD, KE)
	a = m.M
	if ct == jQ {
		DW = jQ
		goto a8
	}
	KF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bw
	fz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz + 1
	if fz == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	cu = Fn10663(m, KH, b+52, -2147483647)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < rn {
		goto cK
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ro
	if ro != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cK:
	if cu == 0 {
		DT = h2
		DU = rm
		goto a9
	}
	KI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	KJ = m.G9
	KK = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[306])))
	if KI != KJ {
		goto fw
	}
	KL = m.Env.PyDict_SetItem(m, n, rp, cu)
	a = m.M
	rq = KL
fx:
	rr = 0
	if rq < rr {
		DQ = h2
		DR = cu
		DS = rr
		goto ba
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < rs {
		goto cL
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = rt
	if rt != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cL:
	h3 = 142
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		lz = h3
		goto ah
	}
	ru = 0
	rv = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[295])))
	KO = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[314])))
	KP = m.Env.PyDict_SetItem(m, bx, KN, KO)
	a = m.M
	if KP < ru {
		DP = ru
		goto bb
	}
	jR = 0
	fA = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[315])))
	KR = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[293])))
	KS = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[225])))
	KT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[316])))
	cv = Fn10667(m, fA+794880, KQ, jR, KR, KS, KT)
	a = m.M
	if cv == jR {
		DP = jR
		goto bb
	}
	KU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = bx
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB + 1
	if fB == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB
	if fB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rw
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	cw = Fn10663(m, KW, b+52, -2147483647)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rx {
		goto cM
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ry
	if ry != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cM:
	if cw == 0 {
		DT = h3
		DU = rw
		goto a9
	}
	KX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	KY = m.G9
	KZ = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[317])))
	if KX != KY {
		goto fy
	}
	K0 = m.Env.PyDict_SetItem(m, n, rz, cw)
	a = m.M
	rA = K0
fz:
	rB = 0
	if rA < rB {
		DQ = h3
		DR = cw
		DS = rB
		goto ba
	}
	rC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rC {
		goto cN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rD
	if rD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cN:
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[307])))
	by = Fn10668(m, ao, K3, S, n)
	a = m.M
	if by != 0 {
		goto fA
	}
	DY = 122
	DZ = 0
	goto a7
fw:
	KM = m.Env.PyObject_SetItem(m, n, rp, cu)
	a = m.M
	rq = KM
	goto fx
fy:
	K1 = m.Env.PyObject_SetItem(m, n, rz, cw)
	a = m.M
	rA = K1
	goto fz
fA:
	K4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Fn10669(m, aX, by)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rE {
		goto cO
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rF
	if rF != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cO:
	rG = 0
	rH = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[225])))
	K6 = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[307])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, by)
	a = m.M
	if !(rG <= K7) {
		ew = 122
		ex = S
		ey = by
		ez = rG
		eA = 0
		eB = n
		eC = ao
		goto y
	}
	rI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rI {
		goto cP
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rJ
	if rJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cP:
	rK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rK {
		goto cQ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rL
	if rL != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cQ:
	rM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rM {
		goto cR
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rN
	if rN != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cR:
	rO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < rO {
		goto cS
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = rP
	if rP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cS:
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[246])))
	cx = Fn10662(m, K9)
	a = m.M
	if cx == 0 {
		d = 1
		c = b
		e = 149
		goto a
	}
	rQ = 149
	rR = 0
	La = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[307])))
	d6 = Fn10662(m, Lb)
	a = m.M
	if d6 == 0 {
		jS = 0
		lA = rQ
		lB = cx
		lC = jS
		lD = rR
		lE = jS
		lF = jS
		goto ag
	}
	d7 = Fn10670(m, cx, d6)
	a = m.M
	if d7 == 0 {
		rS = 0
		lA = rQ
		lB = cx
		lC = rS
		lD = rR
		lE = rS
		lF = d6
		goto ag
	}
	rT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rT {
		goto cT
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = rU
	if rU != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cT:
	rV = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < rV {
		goto cU
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = rW
	if rW != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cU:
	d8 = Fn10671(m, d7)
	a = m.M
	if d8 != 0 {
		goto fB
	}
	fC = 0
	uM = 149
	uN = fC
	uO = fC
	uP = fC
	uQ = fC
	uR = fC
	uS = d7
fC:
	uT = 0
	eY = x
	eZ = b
	e0 = uM
	e1 = uN
	e2 = uO
	e3 = uP
	e4 = uQ
	e5 = uT
	e6 = uR
	e7 = uT
	e8 = uS
	goto I
fD:
	uU = 247
	j8 = 0
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[318])))
	Nu = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[293])))
	ar = Fn10666(m, aK, an, uW, uW, Nu, j8)
	a = m.M
	if ar == j8 {
		Df = uU
		Dg = an
		Dh = j8
		Di = aa
		Dj = aK
		goto bh
	}
	if an == aa {
		goto fE
	}
	uX = 0
	Nv = m.G1
	Nw = m.Env.PyDict_SetItemString(m, ar, Nv+76538, aa)
	a = m.M
	if Nw < uX {
		iy = uU
		iz = an
		iA = ar
		iB = uX
		iC = aa
		iD = aK
		goto T
	}
fE:
	uY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uY {
		goto cV
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uZ
	if uZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	u0 = 248
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL != 0 {
		goto fF
	}
	u1 = 0
	iO = u0
	iP = an
	iQ = ar
	iR = u1
	iS = u1
	iT = aK
	goto P
fB:
	rX = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < rX {
		goto cW
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = rY
	if rY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cW:
	h4 = 0
	rZ = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[225])))
	Ld = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[319])))
	Le = m.Env.PyDict_SetItem(m, Lc, Ld, d8)
	a = m.M
	if !(h4 <= Le) {
		iK = 149
		iL = h4
		iM = 0
		iN = d8
		goto Q
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < r0 {
		goto cX
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = r1
	if r1 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
cX:
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[248])))
	d9 = Fn10662(m, Lg)
	a = m.M
	if d9 == 0 {
		d = 1
		c = b
		e = 152
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	r2 = 152
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		iK = r2
		iL = h4
		iM = 0
		iN = d9
		goto Q
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < r3 {
		goto cY
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = r4
	if r4 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cY:
	r5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < r5 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = r5 + 1
fG:
	T = Fn10664(m, X)
	a = m.M
	if T == 0 {
		iK = r2
		iL = h4
		iM = X
		iN = X
		goto Q
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < r6 {
		goto cZ
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = r7
	if r7 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cZ:
	fD = 152
	jT = 0
	ap = Fn10665(m, T)
	a = m.M
	if ap == jT {
		Ds = fD
		Dt = T
		Du = jT
		Dv = X
		goto be
	}
	jU = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[320])))
	Lh = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[293])))
	Li = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[321])))
	h = Fn10666(m, ap, T, r8, r8, Lh, Li)
	a = m.M
	if h == 0 {
		ls = fD
		lt = T
		lu = 0
		lv = jT
		lw = X
		lx = ap
		goto ai
	}
	if T == X {
		goto fH
	}
	r9 = 0
	Lj = m.G1
	Lk = m.Env.PyDict_SetItemString(m, h, Lj+76538, X)
	a = m.M
	if Lk < r9 {
		a3 = fD
		a4 = T
		a5 = h
		a6 = r9
		a7 = X
		a8 = ap
		goto k
	}
fH:
	sa = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < sa {
		goto c0
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = sb
	if sb != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c0:
	Ll = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lm = m.G9
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[231])))
	se = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[322])))
	if Ll != Lm {
		goto fI
	}
	Ln = m.Env.PyDict_SetItem(m, h, se, sd)
	a = m.M
	sf = Ln
fJ:
	sg = 0
	if sg <= sf {
		goto fK
	}
	bS = 161
	bT = T
	bU = h
	bV = sg
	bW = ap
	goto n
fI:
	Lo = m.Env.PyObject_SetItem(m, h, se, sd)
	a = m.M
	sf = Lo
	goto fJ
fK:
	Lp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lq = m.G9
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[232])))
	sj = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[323])))
	if Lp != Lq {
		goto fL
	}
	Lr = m.Env.PyDict_SetItem(m, h, sj, si)
	a = m.M
	sk = Lr
fM:
	sl = 0
	if sl <= sk {
		goto fN
	}
	bS = 165
	bT = T
	bU = h
	bV = sl
	bW = ap
	goto n
fL:
	Ls = m.Env.PyObject_SetItem(m, h, sj, si)
	a = m.M
	sk = Ls
	goto fM
fN:
	Lt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Lu = m.G9
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[233])))
	so = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[324])))
	if Lt != Lu {
		goto fO
	}
	Lv = m.Env.PyDict_SetItem(m, h, so, sn)
	a = m.M
	sp = Lv
fP:
	sq = 0
	if sq <= sp {
		goto fQ
	}
	bS = 168
	bT = T
	bU = h
	bV = sq
	bW = ap
	goto n
fO:
	Lw = m.Env.PyObject_SetItem(m, h, so, sn)
	a = m.M
	sp = Lw
	goto fP
fQ:
	Lx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ly = m.G9
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[234])))
	st = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[325])))
	if Lx != Ly {
		goto fR
	}
	Lz = m.Env.PyDict_SetItem(m, h, st, ss)
	a = m.M
	su = Lz
fS:
	sv = 0
	if sv <= su {
		goto fT
	}
	bS = 173
	bT = T
	bU = h
	bV = sv
	bW = ap
	goto n
fR:
	LA = m.Env.PyObject_SetItem(m, h, st, ss)
	a = m.M
	su = LA
	goto fS
fT:
	LB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	LC = m.G9
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[235])))
	sy = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[326])))
	if LB != LC {
		goto fU
	}
	LD = m.Env.PyDict_SetItem(m, h, sy, sx)
	a = m.M
	sz = LD
fV:
	jV = 0
	if jV <= sz {
		goto fW
	}
	bS = 178
	bT = T
	bU = h
	bV = jV
	bW = ap
	goto n
fU:
	LE = m.Env.PyObject_SetItem(m, h, sy, sx)
	a = m.M
	sz = LE
	goto fV
fW:
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[320])))
	cy = Fn10668(m, ap, LG, T, h)
	a = m.M
	if cy == 0 {
		bS = fD
		bT = T
		bU = h
		bV = jV
		bW = ap
		goto n
	}
	LH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	sA = 0
	sB = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[225])))
	LJ = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[320])))
	LK = m.Env.PyDict_SetItem(m, LI, LJ, cy)
	a = m.M
	if LK < sA {
		a3 = fD
		a4 = T
		a5 = h
		a6 = sA
		a7 = cy
		a8 = ap
		goto k
	}
	sC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sC {
		goto c1
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = sD
	if sD != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
c1:
	sE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sE {
		goto c2
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sF
	if sF != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c2:
	sG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sG {
		goto c3
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sH
	if sH != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c3:
	sI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sI {
		goto c4
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = sJ
	if sJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c4:
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[283])))
	ea = Fn10662(m, LM)
	a = m.M
	if ea == 0 {
		d = 1
		c = b
		e = 181
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	sK = 181
	sL = 0
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		sM = 0
		iF = sK
		iG = ea
		iH = sM
		iI = sL
		iJ = sM
		goto R
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sN {
		goto c5
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sO
	if sO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
c5:
	sP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sP {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = sP + 1
fX:
	ak = Fn10664(m, Y)
	a = m.M
	if ak == 0 {
		iF = sK
		iG = Y
		iH = 0
		iI = sL
		iJ = Y
		goto R
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sQ {
		goto c6
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = sR
	if sR != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c6:
	aH = Fn10665(m, ak)
	a = m.M
	if aH == 0 {
		sS = 0
		gs = 181
		gt = ak
		gu = sS
		gv = sS
		gw = Y
		goto C
	}
	sT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[327])))
	LN = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[293])))
	al = Fn10666(m, aH, ak, sV, sV, LN, sT)
	a = m.M
	if al == 0 {
		sW = 0
		Dn = sW
		Do = sT
		Dp = sW
		Dq = Y
		goto bf
	}
	if ak == Y {
		goto fY
	}
	sX = 0
	LO = m.G1
	LP = m.Env.PyDict_SetItemString(m, al, LO+76538, Y)
	a = m.M
	if LP < sX {
		Dl = sX
		Dm = Y
		goto bg
	}
fY:
	sY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < sY {
		goto c7
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = sZ
	if sZ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c7:
	fE = 182
	s0 = 0
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[243])))
	cz = Fn10662(m, LR)
	a = m.M
	if cz == 0 {
		s1 = 0
		ew = fE
		ex = aH
		ey = ak
		ez = s1
		eA = s1
		eB = al
		eC = s0
		goto y
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		s2 = 0
		da = fE
		db = cz
		dc = aH
		dd = ak
		de = s2
		df = s2
		dg = al
		dh = s0
		goto p
	}
	s3 = 0
	s4 = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[328])))
	LT = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[329])))
	LU = m.Env.PyDict_SetItem(m, aI, LS, LT)
	a = m.M
	if LU < s3 {
		c9 = s3
		goto q
	}
	s5 = 0
	s6 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[330])))
	LW = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[331])))
	LX = m.Env.PyDict_SetItem(m, aI, LV, LW)
	a = m.M
	if LX < s5 {
		c9 = s5
		goto q
	}
	s7 = 0
	s8 = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[332])))
	LZ = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[331])))
	L0 = m.Env.PyDict_SetItem(m, aI, LY, LZ)
	a = m.M
	if L0 < s7 {
		c9 = s7
		goto q
	}
	s9 = 0
	ta = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[306])))
	L5 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[303])))
	L7 = m.Env.PyDict_SetItem(m, aI, L3, L5)
	a = m.M
	if L7 < s9 {
		c9 = s9
		goto q
	}
	tb = 0
	tc = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[333])))
	Mb = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[254])))
	Mc = m.Env.PyDict_SetItem(m, aI, Ma, Mb)
	a = m.M
	if Mc < tb {
		c9 = tb
		goto q
	}
	td = 0
	te = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[295])))
	Me = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[334])))
	Mf = m.Env.PyDict_SetItem(m, aI, Md, Me)
	a = m.M
	if Mf < td {
		c9 = td
		goto q
	}
	jW = 0
	fF = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[335])))
	Mh = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[293])))
	Mi = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[225])))
	Mj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[336])))
	bz = Fn10667(m, fF+794896, Mg, jW, Mh, Mi, Mj)
	a = m.M
	if bz == jW {
		c9 = jW
		goto q
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Ml = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(bz)+64)) = jX
	tf = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < tf {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = tf + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = aI
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fG + 1
	if fG == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fG
	if fG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	cA = Fn10663(m, cz, b+52, -2147483647)
	a = m.M
	tg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tg {
		goto c8
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = th
	if th != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c8:
	ti = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ti {
		goto c9
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = tj
	if tj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
c9:
	if cA == 0 {
		jY = 0
		ew = fE
		ex = aH
		ey = ak
		ez = jY
		eA = jY
		eB = al
		eC = jY
		goto y
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Mn = m.G9
	Mo = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[338])))
	if Mm != Mn {
		goto f0
	}
	Mp = m.Env.PyDict_SetItem(m, al, tk, cA)
	a = m.M
	tl = Mp
f1:
	tm = 0
	if tl < tm {
		a3 = fE
		a4 = aH
		a5 = ak
		a6 = tm
		a7 = al
		a8 = cA
		goto k
	}
	tn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < tn {
		goto da
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = to
	if to != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
da:
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[327])))
	cB = Fn10668(m, aH, Ms, ak, al)
	a = m.M
	if cB != 0 {
		goto f2
	}
	bA = 0
	F = 181
	G = bA
	H = aH
	I = bA
	J = bA
	K = bA
	L = ak
	N = bA
	O = bA
	P = bA
	Q = al
	R = bA
	goto c
f0:
	Mq = m.Env.PyObject_SetItem(m, al, tk, cA)
	a = m.M
	tl = Mq
	goto f1
f2:
	Mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	tp = 0
	tq = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[225])))
	Mv = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[327])))
	Mw = m.Env.PyDict_SetItem(m, Mu, Mv, cB)
	a = m.M
	if Mw < tp {
		Dl = tp
		Dm = cB
		goto bg
	}
	tr = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tr {
		goto db
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ts
	if ts != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
db:
	tt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < tt {
		goto dc
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = tu
	if tu != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dc:
	tv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tv {
		goto dd
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tw
	if tw != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dd:
	tx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < tx {
		goto de
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ty
	if ty != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
de:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[327])))
	eb = Fn10662(m, My)
	a = m.M
	if eb == 0 {
		d = 1
		c = b
		e = 221
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eb
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		fH = 0
		e9 = x
		fa = b
		fb = 221
		fc = fH
		fd = fH
		fe = fH
		ff = fH
		fg = eb
		fh = fH
		goto G
	}
	tz = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < tz {
		goto df
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = tA
	if tA != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
df:
	tB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tB {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = tB + 1
f3:
	h5 = 221
	q = Fn10664(m, Z)
	a = m.M
	if q == 0 {
		h6 = 0
		ew = h5
		ex = Z
		ey = Z
		ez = h6
		eA = h6
		eB = h6
		eC = h6
		goto y
	}
	tC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tC {
		goto dg
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tD
	if tD != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dg:
	jZ = 0
	B = Fn10665(m, q)
	a = m.M
	if B == jZ {
		Ds = h5
		Dt = Z
		Du = jZ
		Dv = q
		goto be
	}
	j0 = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[339])))
	Mz = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[293])))
	MA = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[340])))
	v = Fn10666(m, B, q, tE, tE, Mz, MA)
	a = m.M
	if v == 0 {
		tF = 0
		ll = h5
		lm = Z
		ln = B
		lo = tF
		lp = jZ
		lq = q
		lr = tF
		goto aj
	}
	if q == Z {
		goto f4
	}
	tG = 0
	MB = m.G1
	MC = m.Env.PyDict_SetItemString(m, v, MB+76538, Z)
	a = m.M
	if MC < tG {
		a3 = h5
		a4 = Z
		a5 = B
		a6 = tG
		a7 = q
		a8 = v
		goto k
	}
f4:
	tH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tH {
		goto dh
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tI
	if tI != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dh:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		gs = 227
		gt = B
		gu = 0
		gv = q
		gw = v
		goto C
	}
	tJ = 0
	cC = 227
	tK = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[328])))
	ME = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[329])))
	MF = m.Env.PyDict_SetItem(m, C, MD, ME)
	a = m.M
	if MF < tJ {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tJ
		a7 = q
		a8 = v
		goto k
	}
	tL = 0
	tM = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[330])))
	MH = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[331])))
	MI = m.Env.PyDict_SetItem(m, C, MG, MH)
	a = m.M
	if MI < tL {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tL
		a7 = q
		a8 = v
		goto k
	}
	tN = 0
	tO = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[332])))
	MK = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[331])))
	ML = m.Env.PyDict_SetItem(m, C, MJ, MK)
	a = m.M
	if ML < tN {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tN
		a7 = q
		a8 = v
		goto k
	}
	tP = 0
	tQ = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[306])))
	MN = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[303])))
	MO = m.Env.PyDict_SetItem(m, C, MM, MN)
	a = m.M
	if MO < tP {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tP
		a7 = q
		a8 = v
		goto k
	}
	tR = 0
	tS = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[333])))
	MQ = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[254])))
	MR = m.Env.PyDict_SetItem(m, C, MP, MQ)
	a = m.M
	if MR < tR {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tR
		a7 = q
		a8 = v
		goto k
	}
	tT = 0
	tU = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[295])))
	MT = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[334])))
	MU = m.Env.PyDict_SetItem(m, C, MS, MT)
	a = m.M
	if MU < tT {
		a3 = cC
		a4 = C
		a5 = B
		a6 = tT
		a7 = q
		a8 = v
		goto k
	}
	j1 = 0
	fI = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[341])))
	MW = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[293])))
	MX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[225])))
	MY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[342])))
	be = Fn10667(m, fI+794912, MV, j1, MW, MX, MY)
	a = m.M
	if be == j1 {
		a3 = cC
		a4 = C
		a5 = B
		a6 = j1
		a7 = q
		a8 = v
		goto k
	}
	MZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	M0 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = j2
	tV = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < tV {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = tV + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = C
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fJ + 1
	if fJ == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	M1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	M2 = m.G9
	M3 = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[338])))
	if M1 != M2 {
		goto f6
	}
	M4 = m.Env.PyDict_SetItem(m, v, tW, be)
	a = m.M
	tX = M4
f7:
	tY = 0
	if tY <= tX {
		goto f8
	}
	iO = 227
	iP = be
	iQ = B
	iR = tY
	iS = q
	iT = v
	goto P
f6:
	M5 = m.Env.PyObject_SetItem(m, v, tW, be)
	a = m.M
	tX = M5
	goto f7
f8:
	tZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < tZ {
		goto di
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = t0
	if t0 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
di:
	t1 = 221
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[339])))
	cD = Fn10668(m, B, M7, q, v)
	a = m.M
	if cD == 0 {
		gs = t1
		gt = B
		gu = 0
		gv = q
		gw = v
		goto C
	}
	M8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	t2 = 0
	t3 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[225])))
	Na = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[339])))
	Nb = m.Env.PyDict_SetItem(m, M9, Na, cD)
	a = m.M
	if !(t2 <= Nb) {
		c2 = t1
		c3 = cD
		c4 = B
		c5 = t2
		c6 = 0
		c7 = q
		c8 = v
		goto r
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t4 {
		goto dj
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = t5
	if t5 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dj:
	t6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < t6 {
		goto dk
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = t7
	if t7 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dk:
	t8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < t8 {
		goto dl
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = t9
	if t9 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dl:
	ua = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ua {
		goto dm
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ub
	if ub != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
dm:
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[339])))
	ec = Fn10662(m, Nd)
	a = m.M
	if ec == 0 {
		d = 1
		c = b
		e = 240
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	uc = 0
	ud = 240
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		ed = 0
		eY = x
		eZ = b
		e0 = ud
		e1 = ed
		e2 = ed
		e3 = ed
		e4 = ed
		e5 = ed
		e6 = uc
		e7 = ed
		e8 = ec
		goto I
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ue {
		goto dn
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = uf
	if uf != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
dn:
	ug = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ug {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ug + 1
f9:
	aq = Fn10664(m, am)
	a = m.M
	if aq == 0 {
		fK = 0
		eY = x
		eZ = b
		e0 = ud
		e1 = fK
		e2 = fK
		e3 = fK
		e4 = fK
		e5 = am
		e6 = uc
		e7 = fK
		e8 = am
		goto I
	}
	uh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < uh {
		goto do
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ui
	if ui != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
do:
	j3 = 240
	aJ = Fn10665(m, aq)
	a = m.M
	if aJ != 0 {
		goto ga
	}
	uk = 0
gb:
	ld = j3
	le = am
	lf = 0
	lg = 0
	lh = uk
	li = aq
	goto ak
gc:
	if aq == am {
		goto dp
	}
	ul = 0
	Ng = m.G1
	Nh = m.Env.PyDict_SetItemString(m, aR, Ng+76538, am)
	a = m.M
	if ul <= Nh {
		goto dp
	}
	c2 = j3
	c3 = aR
	c4 = am
	c5 = ul
	c6 = 0
	c7 = aJ
	c8 = aq
	goto r
ga:
	j4 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[343])))
	Ne = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[293])))
	Nf = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[340])))
	aR = Fn10666(m, aJ, aq, uj, uj, Ne, Nf)
	a = m.M
	if aR != 0 {
		goto gc
	}
	uk = aJ
	goto gb
dp:
	um = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < um {
		goto dq
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = un
	if un != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dq:
	j5 = 0
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[343])))
	bf = Fn10668(m, aJ, Nj, aq, aR)
	a = m.M
	if bf == j5 {
		Df = j3
		Dg = aR
		Dh = j5
		Di = aJ
		Dj = aq
		goto bh
	}
	Nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	j6 = 239
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[255])))
	fL = Fn10662(m, Nm)
	a = m.M
	if fL == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = j5
		iC = aJ
		iD = aq
		goto T
	}
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = No
	fM = Fn10663(m, fL, b+52, -2147483647)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < up {
		goto dr
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = uq
	if uq != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
dr:
	if fM == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = uo
		iC = aJ
		iD = aq
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ur
	ee = Fn10663(m, fM, b+52, -2147483647)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < us {
		goto ds
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = ut
	if ut != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ds:
	if ee == 0 {
		iy = j6
		iz = aR
		iA = bf
		iB = ur
		iC = aJ
		iD = aq
		goto T
	}
	uu = 0
	uv = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[225])))
	Nq = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[343])))
	Nr = m.Env.PyDict_SetItem(m, Np, Nq, ee)
	a = m.M
	if !(uu <= Nr) {
		da = 240
		db = aR
		dc = ee
		dd = bf
		de = uu
		df = 0
		dg = aJ
		dh = aq
		goto p
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < uw {
		goto dt
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ux
	if ux != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dt:
	uy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < uy {
		goto du
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = uz
	if uz != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
du:
	uA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < uA {
		goto dv
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uB
	if uB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dv:
	uC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < uC {
		goto dw
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = uD
	if uD != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dw:
	uE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uE {
		goto dx
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uF
	if uF != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dx:
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[327])))
	ef = Fn10662(m, Nt)
	a = m.M
	if ef == 0 {
		d = 1
		c = b
		e = 247
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	uG = 247
	j7 = 0
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == j7 {
		cZ = uG
		c0 = j7
		c1 = ef
		goto s
	}
	uH = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uH {
		goto dy
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = uI
	if uI != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dy:
	uJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uJ {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = uJ + 1
gd:
	an = Fn10664(m, aa)
	a = m.M
	if an == 0 {
		Da = uG
		Db = j7
		Dc = aa
		Dd = aa
		goto bi
	}
	uK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uK {
		goto dz
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uL
	if uL != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dz:
	aK = Fn10665(m, an)
	a = m.M
	if aK != 0 {
		goto fD
	}
	h7 = 0
	uM = 247
	uN = an
	uO = h7
	uP = h7
	uQ = h7
	uR = h7
	uS = aa
	goto fC
fF:
	u2 = 0
	u3 = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[328])))
	Ny = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[329])))
	Nz = m.Env.PyDict_SetItem(m, aL, Nx, Ny)
	a = m.M
	if Nz < u2 {
		cY = u2
		goto t
	}
	u4 = 0
	u5 = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[330])))
	NB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[331])))
	NC = m.Env.PyDict_SetItem(m, aL, NA, NB)
	a = m.M
	if NC < u4 {
		cY = u4
		goto t
	}
	u6 = 0
	u7 = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[332])))
	NE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[331])))
	NF = m.Env.PyDict_SetItem(m, aL, ND, NE)
	a = m.M
	if NF < u6 {
		cY = u6
		goto t
	}
	u8 = 0
	u9 = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[306])))
	NH = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[303])))
	NI = m.Env.PyDict_SetItem(m, aL, NG, NH)
	a = m.M
	if NI < u8 {
		cY = u8
		goto t
	}
	va = 0
	vb = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[333])))
	NK = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[254])))
	NL = m.Env.PyDict_SetItem(m, aL, NJ, NK)
	a = m.M
	if NL < va {
		cY = va
		goto t
	}
	vc = 0
	vd = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[295])))
	NN = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[334])))
	NO = m.Env.PyDict_SetItem(m, aL, NM, NN)
	a = m.M
	if NO < vc {
		cY = vc
		goto t
	}
	j9 = 0
	fN = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[345])))
	NQ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[293])))
	NR = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[225])))
	NS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[346])))
	bg = Fn10667(m, fN+794928, NP, j9, NQ, NR, NS)
	a = m.M
	if bg == j9 {
		cY = j9
		goto t
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	NU = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = ka
	ve = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < ve {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = ve + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = aL
	fO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO + 1
	if fO == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	NV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	NW = m.G9
	NX = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[338])))
	if NV != NW {
		goto gf
	}
	NY = m.Env.PyDict_SetItem(m, ar, vf, bg)
	a = m.M
	vg = NY
gg:
	vh = 0
	if vh <= vg {
		goto gh
	}
	is = 248
	it = an
	iu = bg
	iv = ar
	iw = vh
	ix = aK
	goto U
gf:
	NZ = m.Env.PyObject_SetItem(m, ar, vf, bg)
	a = m.M
	vg = NZ
	goto gg
gh:
	vi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < vi {
		goto dA
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = vj
	if vj != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dA:
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[318])))
	cE = Fn10668(m, aK, N1, an, ar)
	a = m.M
	if cE == 0 {
		eg = 0
		eM = x
		eN = b
		eO = 247
		eP = an
		eQ = eg
		eR = eg
		eS = eg
		eT = ar
		eU = eg
		eV = eg
		eW = eg
		eX = aK
		goto K
	}
	N2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	vk = 0
	vl = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[225])))
	N4 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[318])))
	N5 = m.Env.PyDict_SetItem(m, N3, N4, cE)
	a = m.M
	if !(vk <= N5) {
		is = 247
		it = an
		iu = cE
		iv = ar
		iw = vk
		ix = aK
		goto U
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < vm {
		goto dB
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = vn
	if vn != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dB:
	vo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vo {
		goto dC
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vp
	if vp != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dC:
	vq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vq {
		goto dD
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vr
	if vr != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dD:
	vs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vs {
		goto dE
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vt
	if vt != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dE:
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[283])))
	eh = Fn10662(m, N7)
	a = m.M
	if eh == 0 {
		d = 1
		c = b
		e = 271
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eh
	ab = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ab == 0 {
		C7 = 271
		C8 = eh
		goto bj
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < vu {
		goto dF
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = vv
	if vv != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dF:
	vw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vw {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = vw + 1
gi:
	kb = 271
	r = Fn10664(m, ab)
	a = m.M
	if r == 0 {
		kc = 0
		iO = kb
		iP = ab
		iQ = kc
		iR = kc
		iS = kc
		iT = ab
		goto P
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vx {
		goto dG
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vy
	if vy != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dG:
	vz = 0
	D = Fn10665(m, r)
	a = m.M
	if D == 0 {
		vA = 0
		ld = kb
		le = r
		lf = vz
		lg = vA
		lh = vA
		li = ab
		goto ak
	}
	kd = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[347])))
	N8 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[293])))
	N9 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[348])))
	k = Fn10666(m, D, r, vB, vB, N8, N9)
	a = m.M
	if k == 0 {
		vC = 0
		c2 = kb
		c3 = D
		c4 = r
		c5 = vz
		c6 = vC
		c7 = vC
		c8 = ab
		goto r
	}
	if r == ab {
		goto gj
	}
	vD = 0
	Oa = m.G1
	Ob = m.Env.PyDict_SetItemString(m, k, Oa+76538, ab)
	a = m.M
	if !(vD <= Ob) {
		is = 271
		it = D
		iu = k
		iv = r
		iw = vD
		ix = ab
		goto U
	}
gj:
	vE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vE {
		goto dH
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vF
	if vF != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dH:
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[243])))
	cF = Fn10662(m, Od)
	a = m.M
	if cF == 0 {
		lc = 278
		goto al
	}
	ke = 278
	U = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if U == 0 {
		kf = 0
		lR = ke
		lS = cF
		lT = D
		lU = k
		lV = kf
		lW = kf
		lX = kf
		lY = r
		goto ad
	}
	vG = 0
	vH = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[349])))
	Of = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[329])))
	Og = m.Env.PyDict_SetItem(m, U, Oe, Of)
	a = m.M
	if Og < vG {
		aV = vG
		goto i
	}
	vI = 0
	vJ = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[257])))
	Oi = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[350])))
	Oj = m.Env.PyDict_SetItem(m, U, Oh, Oi)
	a = m.M
	if Oj < vI {
		aV = vI
		goto i
	}
	vK = 0
	vL = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[351])))
	Ol = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[320])))
	Om = m.Env.PyDict_SetItem(m, U, Ok, Ol)
	a = m.M
	if Om < vK {
		aV = vK
		goto i
	}
	vM = 0
	vN = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[306])))
	Oo = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[303])))
	Op = m.Env.PyDict_SetItem(m, U, On, Oo)
	a = m.M
	if Op < vM {
		aV = vM
		goto i
	}
	vO = 0
	vP = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[352])))
	Or = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[319])))
	Os = m.Env.PyDict_SetItem(m, U, Oq, Or)
	a = m.M
	if Os < vO {
		aV = vO
		goto i
	}
	vQ = 0
	vR = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[353])))
	Ou = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[354])))
	Ov = m.Env.PyDict_SetItem(m, U, Ot, Ou)
	a = m.M
	if Ov < vQ {
		aV = vQ
		goto i
	}
	vS = 0
	vT = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[355])))
	Ox = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[356])))
	Oy = m.Env.PyDict_SetItem(m, U, Ow, Ox)
	a = m.M
	if Oy < vS {
		aV = vS
		goto i
	}
	vU = 0
	vV = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[357])))
	OA = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[356])))
	OB = m.Env.PyDict_SetItem(m, U, Oz, OA)
	a = m.M
	if OB < vU {
		aV = vU
		goto i
	}
	vW = 0
	vX = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[358])))
	OD = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[331])))
	OE = m.Env.PyDict_SetItem(m, U, OC, OD)
	a = m.M
	if OE < vW {
		aV = vW
		goto i
	}
	vY = 0
	vZ = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[333])))
	OG = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[254])))
	OH = m.Env.PyDict_SetItem(m, U, OF, OG)
	a = m.M
	if OH < vY {
		aV = vY
		goto i
	}
	v0 = 0
	v1 = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[295])))
	OJ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[359])))
	OK = m.Env.PyDict_SetItem(m, U, OI, OJ)
	a = m.M
	if OK < v0 {
		aV = v0
		goto i
	}
	kg = 0
	fP = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[360])))
	OM = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[293])))
	ON = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[225])))
	OO = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[361])))
	aZ = Fn10667(m, fP+794944, OL, kg, OM, ON, OO)
	a = m.M
	if aZ == kg {
		aV = kg
		goto i
	}
	OP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	kh = 0
	OQ = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[362])))
	v2 = m.Env.PyObject_CallObject(m, OR, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = v2
	if v2 == kh {
		v4 = ke
		goto gk
	}
	v3 = 283
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[320])))
	bB = Fn10662(m, OT)
	a = m.M
	if bB != 0 {
		goto gl
	}
	v4 = v3
gk:
	v5 = 0
	CY = v4
	CZ = v5
	C0 = v5
	goto bl
gl:
	OU = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[322])))
	OV = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(OV)+72))
	if v7 == 0 {
		goto gm
	}
	OW = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, bB, v6)
	a = m.M
	ki = OW
gn:
	if ki != 0 {
		goto gp
	}
	CY = v3
	CZ = 0
	C0 = bB
	goto bl
gm:
	OX = m.Env.PyObject_GetAttr(m, bB, v6)
	a = m.M
	ki = OX
	goto gn
gp:
	v8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < v8 {
		goto dI
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = v9
	if v9 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = U
	OY = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(OY)+8)) = ki
	OZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(aZ)+72)) = OZ + 5868
	fQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fQ + 1
	if fQ == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fQ
	if fQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	cG = Fn10663(m, cF, b+52, -2147483647)
	a = m.M
	wa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < wa {
		goto dJ
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = wb
	if wb != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dJ:
	wc = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < wc {
		goto dK
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = wd
	if wd != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dK:
	we = 278
	if cG == 0 {
		lc = we
		goto al
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O1 = m.G9
	O2 = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[363])))
	if O0 != O1 {
		goto gq
	}
	O3 = m.Env.PyDict_SetItem(m, k, wf, cG)
	a = m.M
	wg = O3
gr:
	wh = 0
	if wg < wh {
		k6 = we
		k7 = D
		k8 = k
		k9 = r
		la = wh
		lb = cG
		goto am
	}
	wi = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wi {
		goto dL
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = wj
	if wj != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dL:
	kj = 0
	O5 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[285])))
	aS = Fn10662(m, O6)
	a = m.M
	if aS != 0 {
		goto gs
	}
	Cv = 0
	Cw = kj
	goto bq
gq:
	O4 = m.Env.PyObject_SetItem(m, k, wf, cG)
	a = m.M
	wg = O4
	goto gr
gs:
	wk = 350
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[243])))
	bh = Fn10662(m, O8)
	a = m.M
	if bh == 0 {
		wl = 0
		da = wk
		db = D
		dc = k
		dd = r
		de = wl
		df = aS
		dg = wl
		dh = kj
		goto p
	}
	s = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if s == 0 {
		wm = 0
		Cx = bh
		Cy = wm
		Cz = aS
		CA = wm
		CB = kj
		goto bp
	}
	wn = 0
	wo = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[349])))
	Pa = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[329])))
	Pb = m.Env.PyDict_SetItem(m, s, O9, Pa)
	a = m.M
	if Pb < wn {
		aQ = wn
		goto g
	}
	wp = 0
	wq = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[257])))
	Pd = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[350])))
	Pe = m.Env.PyDict_SetItem(m, s, Pc, Pd)
	a = m.M
	if Pe < wp {
		aQ = wp
		goto g
	}
	wr = 0
	ws = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[351])))
	Pg = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[320])))
	Ph = m.Env.PyDict_SetItem(m, s, Pf, Pg)
	a = m.M
	if Ph < wr {
		aQ = wr
		goto g
	}
	wt = 0
	wu = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[306])))
	Pj = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[303])))
	Pk = m.Env.PyDict_SetItem(m, s, Pi, Pj)
	a = m.M
	if Pk < wt {
		aQ = wt
		goto g
	}
	wv = 0
	ww = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[352])))
	Pm = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[319])))
	Pn = m.Env.PyDict_SetItem(m, s, Pl, Pm)
	a = m.M
	if Pn < wv {
		aQ = wv
		goto g
	}
	wx = 0
	wy = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[353])))
	Pp = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[354])))
	Pq = m.Env.PyDict_SetItem(m, s, Po, Pp)
	a = m.M
	if Pq < wx {
		aQ = wx
		goto g
	}
	wz = 0
	wA = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[355])))
	Ps = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[356])))
	Pt = m.Env.PyDict_SetItem(m, s, Pr, Ps)
	a = m.M
	if Pt < wz {
		aQ = wz
		goto g
	}
	wB = 0
	wC = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[357])))
	Pv = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[356])))
	Pw = m.Env.PyDict_SetItem(m, s, Pu, Pv)
	a = m.M
	if Pw < wB {
		aQ = wB
		goto g
	}
	wD = 0
	wE = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[364])))
	Py = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[356])))
	Pz = m.Env.PyDict_SetItem(m, s, Px, Py)
	a = m.M
	if Pz < wD {
		aQ = wD
		goto g
	}
	wF = 0
	wG = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[358])))
	PB = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[331])))
	PC = m.Env.PyDict_SetItem(m, s, PA, PB)
	a = m.M
	if PC < wF {
		aQ = wF
		goto g
	}
	wH = 0
	wI = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[333])))
	PE = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[254])))
	PF = m.Env.PyDict_SetItem(m, s, PD, PE)
	a = m.M
	if PF < wH {
		aQ = wH
		goto g
	}
	wJ = 0
	wK = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[295])))
	PH = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[365])))
	PI = m.Env.PyDict_SetItem(m, s, PG, PH)
	a = m.M
	if PI < wJ {
		aQ = wJ
		goto g
	}
	kk = 0
	fR = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[366])))
	PK = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[293])))
	PL = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[225])))
	PM = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[367])))
	aM = Fn10667(m, fR+794960, PJ, kk, PK, PL, PM)
	a = m.M
	if aM == kk {
		aQ = kk
		goto g
	}
	PN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	h8 = 0
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[362])))
	wL = m.Env.PyObject_CallObject(m, PP, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = wL
	if wL == 0 {
		wM = 0
		CI = bh
		CJ = aM
		CK = s
		CL = wM
		CM = aS
		CN = wM
		CO = h8
		goto bn
	}
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[320])))
	bC = Fn10662(m, PR)
	a = m.M
	if bC == 0 {
		kl = 0
		F = 355
		G = D
		H = k
		I = bh
		J = aM
		K = s
		L = r
		N = kl
		O = kl
		P = aS
		Q = kl
		R = h8
		goto c
	}
	PS = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[322])))
	PT = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(PT)+72))
	if wO == 0 {
		goto gt
	}
	PU = m.T0[wO].(func(*base.Module, int32, int32) int32)(m, bC, wN)
	a = m.M
	km = PU
gu:
	if km != 0 {
		goto gv
	}
	wP = 0
	F = 355
	G = D
	H = k
	I = bh
	J = aM
	K = s
	L = r
	N = wP
	O = bC
	P = aS
	Q = wP
	R = h8
	goto c
gt:
	PV = m.Env.PyObject_GetAttr(m, bC, wN)
	a = m.M
	km = PV
	goto gu
gv:
	wQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wQ {
		goto dM
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wR
	if wR != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = s
	PW = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	*(*int32)(unsafe.Add(a, uint32(PW)+8)) = km
	PX = m.G2
	*(*int32)(unsafe.Add(a, uint32(aM)+72)) = PX + 5869
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fS + 1
	if fS == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	fT = Fn10663(m, bh, b+52, -2147483647)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wS {
		goto dN
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wT
	if wT != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dN:
	wU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < wU {
		goto dO
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = wV
	if wV != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dO:
	if fT == 0 {
		kn = 0
		da = wk
		db = D
		dc = k
		dd = r
		de = kn
		df = aS
		dg = kn
		dh = kn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT
	cH = Fn10663(m, aS, b+52, -2147483647)
	a = m.M
	wW = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < wW {
		goto dP
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = wX
	if wX != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
dP:
	wY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < wY {
		goto dQ
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = wZ
	if wZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dQ:
	if cH == 0 {
		w0 = 0
		Cv = w0
		Cw = w0
		goto bq
	}
	PY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	PZ = m.G9
	P0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[368])))
	if PY != PZ {
		goto gw
	}
	P1 = m.Env.PyDict_SetItem(m, k, w1, cH)
	a = m.M
	w2 = P1
gx:
	w3 = 0
	if w3 <= w2 {
		goto gy
	}
	ei = 0
	F = 349
	G = D
	H = k
	I = ei
	J = ei
	K = ei
	L = r
	N = ei
	O = w3
	P = ei
	Q = ei
	R = cH
	goto c
gw:
	P2 = m.Env.PyObject_SetItem(m, k, w1, cH)
	a = m.M
	w2 = P2
	goto gx
gy:
	w4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < w4 {
		goto dR
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = w5
	if w5 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dR:
	w6 = 271
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[347])))
	cI = Fn10668(m, D, P4, r, k)
	a = m.M
	if cI == 0 {
		lc = w6
		goto al
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	w7 = 0
	w8 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[225])))
	P7 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[347])))
	P8 = m.Env.PyDict_SetItem(m, P6, P7, cI)
	a = m.M
	if P8 < w7 {
		k6 = w6
		k7 = D
		k8 = k
		k9 = r
		la = w7
		lb = cI
		goto am
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < w9 {
		goto dS
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = xa
	if xa != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dS:
	xb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < xb {
		goto dT
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = xc
	if xc != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dT:
	xd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xd {
		goto dU
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xe
	if xe != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dU:
	xf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < xf {
		goto dV
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = xg
	if xg != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dV:
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[347])))
	ej = Fn10662(m, Qa)
	a = m.M
	if ej == 0 {
		d = 1
		c = b
		e = 429
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	xh = 0
	xi = 429
	ac = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ac == 0 {
		h9 = 0
		e9 = x
		fa = b
		fb = xi
		fc = h9
		fd = h9
		fe = h9
		ff = h9
		fg = ej
		fh = xh
		goto G
	}
	xj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < xj {
		goto dW
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = xk
	if xk != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dW:
	xl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xl {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = xl + 1
gz:
	o = Fn10664(m, ac)
	a = m.M
	if o == 0 {
		ko = 0
		e9 = x
		fa = b
		fb = xi
		fc = ac
		fd = ko
		fe = ko
		ff = ko
		fg = ac
		fh = xh
		goto G
	}
	xm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xm {
		goto dX
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xn
	if xn != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dX:
	ia = 429
	y = Fn10665(m, o)
	a = m.M
	if y == 0 {
		xo = 0
		BN = ia
		BO = ac
		BP = o
		BQ = xo
		BR = xo
		goto bG
	}
	xp = 0
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[369])))
	Qb = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[293])))
	f = Fn10666(m, y, o, xr, xr, Qb, xp)
	a = m.M
	if f == 0 {
		xs = 0
		CP = ia
		CQ = ac
		CR = o
		CS = y
		CT = xs
		CU = xp
		CV = xs
		goto bm
	}
	if o == ac {
		goto gA
	}
	xt = 0
	Qc = m.G1
	Qd = m.Env.PyDict_SetItemString(m, f, Qc+76538, ac)
	a = m.M
	if Qd < xt {
		k6 = ia
		k7 = ac
		k8 = o
		k9 = y
		la = xt
		lb = f
		goto am
	}
gA:
	xu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xu {
		goto dY
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xv
	if xv != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dY:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		bD = 0
		F = 431
		G = bD
		H = o
		I = bD
		J = bD
		K = bD
		L = y
		N = bD
		O = bD
		P = bD
		Q = bD
		R = f
		goto c
	}
	xw = 0
	xx = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[328])))
	Qf = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[329])))
	Qg = m.Env.PyDict_SetItem(m, a0, Qe, Qf)
	a = m.M
	if Qg < xw {
		gm = xw
		goto D
	}
	xy = 0
	xz = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[330])))
	Qi = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[331])))
	Qj = m.Env.PyDict_SetItem(m, a0, Qh, Qi)
	a = m.M
	if Qj < xy {
		gm = xy
		goto D
	}
	xA = 0
	xB = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[332])))
	Ql = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[331])))
	Qm = m.Env.PyDict_SetItem(m, a0, Qk, Ql)
	a = m.M
	if Qm < xA {
		gm = xA
		goto D
	}
	xC = 0
	xD = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[306])))
	Qo = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[303])))
	Qp = m.Env.PyDict_SetItem(m, a0, Qn, Qo)
	a = m.M
	if Qp < xC {
		gm = xC
		goto D
	}
	kp = 0
	fU = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[370])))
	Qr = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[293])))
	Qs = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[225])))
	Qt = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[371])))
	bi = Fn10667(m, fU+794976, Qq, kp, Qr, Qs, Qt)
	a = m.M
	if bi == kp {
		gm = kp
		goto D
	}
	Qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Qv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(bi)+64)) = kq
	xE = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < xE {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = xE + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = a0
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	if fV == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
az:
	Qw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qx = m.G9
	Qy = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[299])))
	if Qw != Qx {
		goto gC
	}
	Qz = m.Env.PyDict_SetItem(m, f, xF, bi)
	a = m.M
	xG = Qz
gD:
	xH = 0
	if xH <= xG {
		goto gE
	}
	kr = 0
	Cp = kr
	Cq = kr
	Cr = xH
	Cs = bi
	Ct = kr
	goto br
gC:
	QA = m.Env.PyObject_SetItem(m, f, xF, bi)
	a = m.M
	xG = QA
	goto gD
gE:
	xI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < xI {
		goto dZ
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = xJ
	if xJ != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dZ:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		bF = 0
		F = 445
		G = bF
		H = o
		I = bF
		J = bF
		K = bF
		L = y
		N = bF
		O = bF
		P = bF
		Q = bF
		R = f
		goto c
	}
	xK = 0
	xL = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[295])))
	QC = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[347])))
	QD = m.Env.PyDict_SetItem(m, bE, QB, QC)
	a = m.M
	if QD < xK {
		Ch = xK
		goto bu
	}
	ks = 0
	fW = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[372])))
	QF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[293])))
	QG = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[225])))
	QH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[373])))
	cJ = Fn10667(m, fW+794992, QE, ks, QF, QG, QH)
	a = m.M
	if cJ == ks {
		Ch = ks
		goto bu
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = bE
	fX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX + 1
	if fX == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aA:
	xM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xM
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = Fn10663(m, QK, b+52, -2147483647)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < xN {
		goto d0
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = xO
	if xO != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
d0:
	if cK == 0 {
		xP = 0
		Ci = xP
		Cj = xM
		Ck = xP
		goto bt
	}
	QL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QM = m.G9
	QN = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[374])))
	if QL != QM {
		goto gF
	}
	QO = m.Env.PyDict_SetItem(m, f, xQ, cK)
	a = m.M
	xR = QO
gG:
	xS = 0
	if xS <= xR {
		goto gH
	}
	xT = 0
	Cl = xT
	Cm = xS
	Cn = cK
	Co = xT
	goto bs
gF:
	QP = m.Env.PyObject_SetItem(m, f, xQ, cK)
	a = m.M
	xR = QP
	goto gG
gH:
	xU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < xU {
		goto d1
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = xV
	if xV != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
d1:
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		bH = 0
		F = 460
		G = bH
		H = o
		I = bH
		J = bH
		K = bH
		L = y
		N = bH
		O = bH
		P = bH
		Q = bH
		R = f
		goto c
	}
	xW = 0
	xX = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[295])))
	QR = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[274])))
	QS = m.Env.PyDict_SetItem(m, bG, QQ, QR)
	a = m.M
	if QS < xW {
		Cg = xW
		goto bv
	}
	kt = 0
	fY = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[375])))
	QU = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[293])))
	QV = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[225])))
	QW = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[376])))
	bm = Fn10667(m, fY+795008, QT, kt, QU, QV, QW)
	a = m.M
	if bm == kt {
		Cg = kt
		goto bv
	}
	QX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = bG
	fZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fZ + 1
	if fZ == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fZ
	if fZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aB:
	QY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QZ = m.G9
	Q0 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[363])))
	if QY != QZ {
		goto gI
	}
	Q1 = m.Env.PyDict_SetItem(m, f, xY, bm)
	a = m.M
	xZ = Q1
gJ:
	x0 = 0
	if x0 <= xZ {
		goto gK
	}
	ij = 460
	ik = bm
	il = o
	im = x0
	in = y
	io = f
	goto V
gI:
	Q2 = m.Env.PyObject_SetItem(m, f, xY, bm)
	a = m.M
	xZ = Q2
	goto gJ
gK:
	x1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < x1 {
		goto d2
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = x2
	if x2 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
d2:
	x3 = 0
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[285])))
	ek = Fn10662(m, Q4)
	a = m.M
	if ek == 0 {
		ib = 0
		Cb = ib
		Cc = ib
		Cd = x3
		Ce = ib
		Cf = ib
		goto bw
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		x4 = 0
		B8 = x4
		B9 = x3
		Ca = x4
		goto bx
	}
	x5 = 0
	x6 = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[295])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[377])))
	Q7 = m.Env.PyDict_SetItem(m, bI, Q5, Q6)
	a = m.M
	if Q7 < x5 {
		B7 = x5
		goto by
	}
	ku = 0
	f0 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[378])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[293])))
	Ra = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[225])))
	Rb = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[379])))
	cL = Fn10667(m, f0+795024, Q8, ku, Q9, Ra, Rb)
	a = m.M
	if cL == ku {
		B7 = ku
		goto by
	}
	Rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = bI
	f1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1 + 1
	if f1 == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f1
	if f1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = Fn10663(m, ek, b+52, -2147483647)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < x7 {
		goto d3
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = x8
	if x8 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
d3:
	x9 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < x9 {
		goto d4
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ya
	if ya != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
d4:
	if cM == 0 {
		bJ = 0
		F = 463
		G = bJ
		H = o
		I = bJ
		J = bJ
		K = bJ
		L = y
		N = bJ
		O = bJ
		P = bJ
		Q = bJ
		R = f
		goto c
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Re = m.G9
	Rf = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[368])))
	if Rd != Re {
		goto gL
	}
	Rg = m.Env.PyDict_SetItem(m, f, yb, cM)
	a = m.M
	yc = Rg
gM:
	yd = 0
	if yd <= yc {
		goto gN
	}
	ij = 463
	ik = cM
	il = o
	im = yd
	in = y
	io = f
	goto V
gL:
	Rh = m.Env.PyObject_SetItem(m, f, yb, cM)
	a = m.M
	yc = Rh
	goto gM
gN:
	ye = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ye {
		goto d5
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = yf
	if yf != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
d5:
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[369])))
	cN = Fn10668(m, y, Rj, o, f)
	a = m.M
	if cN == 0 {
		bS = ia
		bT = o
		bU = y
		bV = 0
		bW = f
		goto n
	}
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	yg = 0
	yh = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[225])))
	Rm = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[369])))
	Rn = m.Env.PyDict_SetItem(m, Rl, Rm, cN)
	a = m.M
	if !(yg <= Rn) {
		ij = 429
		ik = cN
		il = o
		im = yg
		in = y
		io = f
		goto V
	}
	yi = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < yi {
		goto d6
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = yj
	if yj != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
d6:
	yk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < yk {
		goto d7
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = yl
	if yl != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d7:
	ym = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ym {
		goto d8
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = yn
	if yn != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d8:
	yo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < yo {
		goto d9
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = yp
	if yp != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d9:
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[347])))
	el = Fn10662(m, Rp)
	a = m.M
	if el == 0 {
		d = 1
		c = b
		e = 469
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	yq = 469
	yr = 0
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		kv = 0
		ls = yq
		lt = el
		lu = kv
		lv = yr
		lw = kv
		lx = kv
		goto ai
	}
	ys = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ys {
		goto ea
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = yt
	if yt != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ea:
	yu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yu {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = yu + 1
gO:
	l = Fn10664(m, ad)
	a = m.M
	if l == 0 {
		kw = 0
		ll = yq
		lm = ad
		ln = ad
		lo = kw
		lp = yr
		lq = kw
		lr = kw
		goto aj
	}
	yv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yv {
		goto eb
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = yw
	if yw != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
eb:
	w = Fn10665(m, l)
	a = m.M
	if w == 0 {
		yx = 0
		gs = 469
		gt = ad
		gu = yx
		gv = yx
		gw = l
		goto C
	}
	kx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[380])))
	Rq = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[293])))
	Rr = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[381])))
	i = Fn10666(m, w, l, yy, yy, Rq, Rr)
	a = m.M
	if i == 0 {
		bS = 469
		bT = w
		bU = ad
		bV = 0
		bW = l
		goto n
	}
	if l == ad {
		goto gP
	}
	yz = 0
	Rs = m.G1
	Rt = m.Env.PyDict_SetItemString(m, i, Rs+76538, ad)
	a = m.M
	if !(yz <= Rt) {
		ij = 469
		ik = i
		il = w
		im = yz
		in = ad
		io = l
		goto V
	}
gP:
	yA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yA {
		goto ec
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = yB
	if yB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ec:
	ic = 475
	z = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if z == 0 {
		eE = ic
		eF = i
		eG = w
		eH = l
		goto x
	}
	yC = 0
	yD = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[349])))
	Rv = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[329])))
	Rw = m.Env.PyDict_SetItem(m, z, Ru, Rv)
	a = m.M
	if Rw < yC {
		aU = yC
		goto j
	}
	yE = 0
	yF = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[257])))
	Ry = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[350])))
	Rz = m.Env.PyDict_SetItem(m, z, Rx, Ry)
	a = m.M
	if Rz < yE {
		aU = yE
		goto j
	}
	yG = 0
	yH = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[351])))
	RB = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[320])))
	RC = m.Env.PyDict_SetItem(m, z, RA, RB)
	a = m.M
	if RC < yG {
		aU = yG
		goto j
	}
	yI = 0
	yJ = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[306])))
	RE = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[303])))
	RF = m.Env.PyDict_SetItem(m, z, RD, RE)
	a = m.M
	if RF < yI {
		aU = yI
		goto j
	}
	yK = 0
	yL = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[352])))
	RH = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[319])))
	RI = m.Env.PyDict_SetItem(m, z, RG, RH)
	a = m.M
	if RI < yK {
		aU = yK
		goto j
	}
	yM = 0
	yN = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[353])))
	RK = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[354])))
	RL = m.Env.PyDict_SetItem(m, z, RJ, RK)
	a = m.M
	if RL < yM {
		aU = yM
		goto j
	}
	yO = 0
	yP = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[355])))
	RN = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[356])))
	RO = m.Env.PyDict_SetItem(m, z, RM, RN)
	a = m.M
	if RO < yO {
		aU = yO
		goto j
	}
	yQ = 0
	yR = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[357])))
	RQ = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[356])))
	RR = m.Env.PyDict_SetItem(m, z, RP, RQ)
	a = m.M
	if RR < yQ {
		aU = yQ
		goto j
	}
	yS = 0
	yT = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[358])))
	RT = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[331])))
	RU = m.Env.PyDict_SetItem(m, z, RS, RT)
	a = m.M
	if RU < yS {
		aU = yS
		goto j
	}
	yU = 0
	yV = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[333])))
	RW = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[254])))
	RX = m.Env.PyDict_SetItem(m, z, RV, RW)
	a = m.M
	if RX < yU {
		aU = yU
		goto j
	}
	yW = 0
	yX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[295])))
	RZ = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[359])))
	R0 = m.Env.PyDict_SetItem(m, z, RY, RZ)
	a = m.M
	if R0 < yW {
		aU = yW
		goto j
	}
	ky = 0
	f2 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[382])))
	R2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[293])))
	R3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[225])))
	R4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[383])))
	au = Fn10667(m, f2+795040, R1, ky, R2, R3, R4)
	a = m.M
	if au == ky {
		aU = ky
		goto j
	}
	R5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	id = 0
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[362])))
	yY = m.Env.PyObject_CallObject(m, R7, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = yY
	if yY == id {
		B6 = ic
		goto bz
	}
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[320])))
	bK = Fn10662(m, R9)
	a = m.M
	if bK == 0 {
		B6 = 479
		goto bz
	}
	Sa = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[322])))
	Sb = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(Sb)+72))
	if y0 == 0 {
		goto gQ
	}
	Sc = m.T0[y0].(func(*base.Module, int32, int32) int32)(m, bK, yZ)
	a = m.M
	kz = Sc
gR:
	if kz != 0 {
		goto gS
	}
	y1 = 0
	di = 479
	dj = i
	dk = au
	dl = w
	dm = bK
	dn = y1
	do = y1
	dp = z
	dq = id
	dr = l
	goto o
gQ:
	Sd = m.Env.PyObject_GetAttr(m, bK, yZ)
	a = m.M
	kz = Sd
	goto gR
gS:
	y2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < y2 {
		goto ed
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = y3
	if y3 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ed:
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = z
	Se = *(*int32)(unsafe.Add(a, uint32(au)+56))
	*(*int32)(unsafe.Add(a, uint32(Se)+8)) = kz
	Sf = m.G2
	*(*int32)(unsafe.Add(a, uint32(au)+72)) = Sf + 5870
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3 + 1
	if f3 == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	Sg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Sh = m.G9
	Si = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[363])))
	if Sg != Sh {
		goto gT
	}
	Sj = m.Env.PyDict_SetItem(m, i, y4, au)
	a = m.M
	y5 = Sj
gU:
	y6 = 0
	if y6 <= y5 {
		goto gV
	}
	kA = 0
	bX = ic
	bY = i
	bZ = au
	b0 = w
	b1 = kA
	b2 = kA
	b3 = kA
	b4 = y6
	b5 = l
	goto m
gT:
	Sk = m.Env.PyObject_SetItem(m, i, y4, au)
	a = m.M
	y5 = Sk
	goto gU
gV:
	y7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < y7 {
		goto ee
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = y8
	if y8 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ee:
	kB = 0
	em = 503
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[285])))
	bL = Fn10662(m, Sm)
	a = m.M
	if bL == kB {
		B1 = em
		B2 = i
		B3 = kB
		B4 = w
		B5 = l
		goto bA
	}
	A = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if A == 0 {
		ie = 0
		di = em
		dj = i
		dk = kB
		dl = w
		dm = ie
		dn = ie
		do = ie
		dp = ie
		dq = bL
		dr = l
		goto o
	}
	y9 = 0
	za = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[349])))
	So = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[329])))
	Sp = m.Env.PyDict_SetItem(m, A, Sn, So)
	a = m.M
	if Sp < y9 {
		aP = y9
		goto h
	}
	zb = 0
	zc = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[257])))
	Sr = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[350])))
	Ss = m.Env.PyDict_SetItem(m, A, Sq, Sr)
	a = m.M
	if Ss < zb {
		aP = zb
		goto h
	}
	zd = 0
	ze = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[351])))
	Su = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[320])))
	Sv = m.Env.PyDict_SetItem(m, A, St, Su)
	a = m.M
	if Sv < zd {
		aP = zd
		goto h
	}
	zf = 0
	zg = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[306])))
	Sx = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[303])))
	Sy = m.Env.PyDict_SetItem(m, A, Sw, Sx)
	a = m.M
	if Sy < zf {
		aP = zf
		goto h
	}
	zh = 0
	zi = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[352])))
	SA = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[319])))
	SB = m.Env.PyDict_SetItem(m, A, Sz, SA)
	a = m.M
	if SB < zh {
		aP = zh
		goto h
	}
	zj = 0
	zk = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[353])))
	SD = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[354])))
	SE = m.Env.PyDict_SetItem(m, A, SC, SD)
	a = m.M
	if SE < zj {
		aP = zj
		goto h
	}
	zl = 0
	zm = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[355])))
	SG = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[356])))
	SH = m.Env.PyDict_SetItem(m, A, SF, SG)
	a = m.M
	if SH < zl {
		aP = zl
		goto h
	}
	zn = 0
	zo = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[357])))
	SJ = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[356])))
	SK = m.Env.PyDict_SetItem(m, A, SI, SJ)
	a = m.M
	if SK < zn {
		aP = zn
		goto h
	}
	zp = 0
	zq = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[364])))
	SM = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[356])))
	SN = m.Env.PyDict_SetItem(m, A, SL, SM)
	a = m.M
	if SN < zp {
		aP = zp
		goto h
	}
	zr = 0
	zs = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[358])))
	SP = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[331])))
	SQ = m.Env.PyDict_SetItem(m, A, SO, SP)
	a = m.M
	if SQ < zr {
		aP = zr
		goto h
	}
	zt = 0
	zu = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[333])))
	SS = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[254])))
	ST = m.Env.PyDict_SetItem(m, A, SR, SS)
	a = m.M
	if ST < zt {
		aP = zt
		goto h
	}
	zv = 0
	zw = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[295])))
	SV = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[365])))
	SW = m.Env.PyDict_SetItem(m, A, SU, SV)
	a = m.M
	if SW < zv {
		aP = zv
		goto h
	}
	kC = 0
	f4 = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[384])))
	SY = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[293])))
	SZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[225])))
	S0 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[385])))
	a1 = Fn10667(m, f4+795056, SX, kC, SY, SZ, S0)
	a = m.M
	if a1 == kC {
		aP = kC
		goto h
	}
	S1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kD = 0
	S2 = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[362])))
	zx = m.Env.PyObject_CallObject(m, S3, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+56)) = zx
	if zx == kD {
		BY = em
		goto bC
	}
	S4 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[320])))
	bM = Fn10662(m, S5)
	a = m.M
	if bM == 0 {
		BY = 508
		goto bC
	}
	S6 = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[322])))
	S7 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	zz = *(*int32)(unsafe.Add(a, uint32(S7)+72))
	if zz == 0 {
		goto gW
	}
	S8 = m.T0[zz].(func(*base.Module, int32, int32) int32)(m, bM, zy)
	a = m.M
	kE = S8
gX:
	if kE != 0 {
		goto gY
	}
	BZ = 508
	B0 = bM
	goto bB
gW:
	S9 = m.Env.PyObject_GetAttr(m, bM, zy)
	a = m.M
	kE = S9
	goto gX
gY:
	zA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < zA {
		goto ef
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = zB
	if zB != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = A
	Ta = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	*(*int32)(unsafe.Add(a, uint32(Ta)+8)) = kE
	Tb = m.G2
	*(*int32)(unsafe.Add(a, uint32(a1)+72)) = Tb + 5871
	f5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f5 + 1
	if f5 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f5
	if f5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	cO = Fn10663(m, bL, b+52, -2147483647)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zC {
		goto eg
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zD
	if zD != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eg:
	zE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < zE {
		goto eh
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = zF
	if zF != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eh:
	if cO == 0 {
		eE = em
		eF = i
		eG = w
		eH = l
		goto x
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Td = m.G9
	Te = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[368])))
	if Tc != Td {
		goto gZ
	}
	Tf = m.Env.PyDict_SetItem(m, i, zG, cO)
	a = m.M
	zH = Tf
g0:
	zI = 0
	if zI <= zH {
		goto g1
	}
	kF = 0
	bX = em
	bY = i
	bZ = cO
	b0 = w
	b1 = kF
	b2 = kF
	b3 = kF
	b4 = zI
	b5 = l
	goto m
gZ:
	Tg = m.Env.PyObject_SetItem(m, i, zG, cO)
	a = m.M
	zH = Tg
	goto g0
g1:
	zJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < zJ {
		goto ei
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = zK
	if zK != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ei:
	zL = 469
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[380])))
	cP = Fn10668(m, w, Ti, l, i)
	a = m.M
	if cP == 0 {
		eE = zL
		eF = i
		eG = w
		eH = l
		goto x
	}
	Tj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	zM = 0
	zN = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[225])))
	Tl = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[380])))
	Tm = m.Env.PyDict_SetItem(m, Tk, Tl, cP)
	a = m.M
	if !(zM <= Tm) {
		kG = 0
		bX = zL
		bY = i
		bZ = cP
		b0 = w
		b1 = kG
		b2 = kG
		b3 = kG
		b4 = zM
		b5 = l
		goto m
	}
	zO = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < zO {
		goto ej
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = zP
	if zP != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ej:
	zQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < zQ {
		goto ek
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = zR
	if zR != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ek:
	zS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < zS {
		goto el
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = zT
	if zT != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
el:
	zU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < zU {
		goto em
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = zV
	if zV != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
em:
	Tn = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[380])))
	en = Fn10662(m, To)
	a = m.M
	if en == 0 {
		d = 1
		c = b
		e = 540
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		Em = 540
		En = en
		goto a3
	}
	zW = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < zW {
		goto en
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = zX
	if zX != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
en:
	zY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zY {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zY + 1
g2:
	aN = Fn10664(m, ae)
	a = m.M
	if aN == 0 {
		zZ = 0
		iF = 540
		iG = ae
		iH = zZ
		iI = zZ
		iJ = ae
		goto R
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z0 {
		goto eo
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = z1
	if z1 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
eo:
	z2 = 0
	f6 = 540
	bj = Fn10665(m, aN)
	a = m.M
	if bj == 0 {
		kH = 0
		E4 = f6
		E5 = aN
		E6 = z2
		E7 = ae
		E8 = kH
		E9 = kH
		Fa = kH
		goto aU
	}
	kI = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[386])))
	Tp = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[293])))
	Tq = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[381])))
	bn = Fn10666(m, bj, aN, z3, z3, Tp, Tq)
	a = m.M
	if bn == 0 {
		B1 = f6
		B2 = aN
		B3 = z2
		B4 = ae
		B5 = bj
		goto bA
	}
	if aN == ae {
		goto g3
	}
	z4 = 0
	Tr = m.G1
	Ts = m.Env.PyDict_SetItemString(m, bn, Tr+76538, ae)
	a = m.M
	if Ts < z4 {
		BV = f6
		BW = ae
		BX = z4
		goto bD
	}
g3:
	z5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z5 {
		goto ep
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = z6
	if z6 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ep:
	z7 = 0
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[386])))
	bN = Fn10668(m, bj, Tu, aN, bn)
	a = m.M
	if bN == 0 {
		f7 = 0
		l8 = f6
		l9 = aN
		ma = bn
		mb = f7
		mc = f7
		md = f7
		me = z7
		mf = f7
		mg = f7
		mh = bj
		goto ab
	}
	Tv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[255])))
	f8 = Fn10662(m, Tx)
	a = m.M
	if f8 == 0 {
		kU = z7
		goto an
	}
	z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z8
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tz
	f9 = Fn10663(m, f8, b+52, -2147483647)
	a = m.M
	z9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < z9 {
		goto eq
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Aa
	if Aa != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
eq:
	if f9 == 0 {
		kU = z8
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	Ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ab
	eo = Fn10663(m, f9, b+52, -2147483647)
	a = m.M
	Ac = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Ac {
		goto er
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Ad
	if Ad != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
er:
	if eo == 0 {
		kU = Ab
		goto an
	}
	Ae = 0
	Af = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[225])))
	TB = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[386])))
	TC = m.Env.PyDict_SetItem(m, TA, TB, eo)
	a = m.M
	if !(Ae <= TC) {
		kJ = 0
		di = f6
		dj = aN
		dk = bn
		dl = bN
		dm = kJ
		dn = kJ
		do = kJ
		dp = Ae
		dq = eo
		dr = bj
		goto o
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Ag {
		goto es
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Ah
	if Ah != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
es:
	Ai = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ai {
		goto et
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Aj
	if Aj != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
et:
	Ak = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Ak {
		goto eu
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Al
	if Al != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
eu:
	Am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Am {
		goto ev
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = An
	if An != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ev:
	Ao = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Ao {
		goto ew
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Ap
	if Ap != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ew:
	Aq = 547
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[287])))
	ga = Fn10662(m, TE)
	a = m.M
	if ga == 0 {
		d = 1
		c = b
		e = Aq
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ep = Fn10663(m, ga, b+52, -2147483648)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Ar {
		goto ex
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = As
	if As != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
ex:
	if ep == 0 {
		d = 1
		c = b
		e = Aq
		goto a
	}
	At = 0
	Au = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[225])))
	TG = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[388])))
	TH = m.Env.PyDict_SetItem(m, TF, TG, ep)
	a = m.M
	if !(At <= TH) {
		cV = 547
		cW = ep
		cX = At
		goto u
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < Av {
		goto ey
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = Aw
	if Aw != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ey:
	Ax = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[225])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[389])))
	TK = m.G5
	TL = m.Env.PyDict_SetItem(m, TI, TJ, TK)
	a = m.M
	if !(0 <= TL) {
		d = 1
		c = b
		e = 548
		goto a
	}
	Ay = 549
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[318])))
	gb = Fn10662(m, TN)
	a = m.M
	if gb == 0 {
		d = 1
		c = b
		e = Ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	eq = Fn10663(m, gb, b+52, -2147483648)
	a = m.M
	Az = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Az {
		goto ez
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = AA
	if AA != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
ez:
	if eq == 0 {
		d = 1
		c = b
		e = Ay
		goto a
	}
	AB = 0
	AC = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[225])))
	TP = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[390])))
	TQ = m.Env.PyDict_SetItem(m, TO, TP, eq)
	a = m.M
	if !(AB <= TQ) {
		cV = 549
		cW = eq
		cX = AB
		goto u
	}
	AD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < AD {
		goto eA
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = AE
	if AE != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
eA:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = 1
		c = b
		e = 552
		goto a
	}
	AF = 0
	cQ = 552
	AG = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[328])))
	TS = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[329])))
	TT = m.Env.PyDict_SetItem(m, E, TR, TS)
	a = m.M
	if TT < AF {
		cS = cQ
		cT = E
		cU = AF
		goto v
	}
	AH = 0
	AI = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[330])))
	TV = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[331])))
	TW = m.Env.PyDict_SetItem(m, E, TU, TV)
	a = m.M
	if TW < AH {
		cS = cQ
		cT = E
		cU = AH
		goto v
	}
	AJ = 0
	AK = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[391])))
	TY = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[392])))
	TZ = m.Env.PyDict_SetItem(m, E, TX, TY)
	a = m.M
	if TZ < AJ {
		cS = cQ
		cT = E
		cU = AJ
		goto v
	}
	AL = 0
	AM = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[332])))
	T2 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[331])))
	T3 = m.Env.PyDict_SetItem(m, E, T1, T2)
	a = m.M
	if T3 < AL {
		cS = cQ
		cT = E
		cU = AL
		goto v
	}
	AN = 0
	AO = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[306])))
	T5 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[303])))
	T6 = m.Env.PyDict_SetItem(m, E, T4, T5)
	a = m.M
	if T6 < AN {
		cS = cQ
		cT = E
		cU = AN
		goto v
	}
	AP = 0
	AQ = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[295])))
	T8 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[334])))
	T9 = m.Env.PyDict_SetItem(m, E, T7, T8)
	a = m.M
	if T9 < AP {
		cS = cQ
		cT = E
		cU = AP
		goto v
	}
	kK = 0
	gc = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[338])))
	Ub = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[293])))
	Uc = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[225])))
	Ud = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[393])))
	bo = Fn10667(m, gc+795072, Ua, kK, Ub, Uc, Ud)
	a = m.M
	if bo == kK {
		BS = cQ
		BT = E
		BU = kK
		goto bE
	}
	Ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	Uf = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = kL
	AR = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < AR {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = AR + 1
g4:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = E
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gd + 1
	if gd == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	AS = 0
	AT = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[225])))
	Uh = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[338])))
	Ui = m.Env.PyDict_SetItem(m, Ug, Uh, bo)
	a = m.M
	if !(AS <= Ui) {
		lG = 552
		lH = AS
		lI = bo
		goto af
	}
	AU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < AU {
		goto eB
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = AV
	if AV != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eB:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = 1
		c = b
		e = 576
		goto a
	}
	AW = 0
	ig = 576
	AX = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[391])))
	Uk = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[327])))
	Ul = m.Env.PyDict_SetItem(m, aO, Uj, Uk)
	a = m.M
	if Ul < AW {
		cZ = ig
		c0 = AW
		c1 = aO
		goto s
	}
	AY = 0
	AZ = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[395])))
	Un = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[356])))
	Uo = m.Env.PyDict_SetItem(m, aO, Um, Un)
	a = m.M
	if Uo < AY {
		cZ = ig
		c0 = AY
		c1 = aO
		goto s
	}
	A0 = 0
	A1 = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[295])))
	Uq = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[296])))
	Ur = m.Env.PyDict_SetItem(m, aO, Up, Uq)
	a = m.M
	if Ur < A0 {
		cZ = ig
		c0 = A0
		c1 = aO
		goto s
	}
	kM = 0
	ge = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[396])))
	Ut = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[293])))
	Uu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[225])))
	Uv = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[397])))
	bO = Fn10667(m, ge+795088, Us, kM, Ut, Uu, Uv)
	a = m.M
	if bO == kM {
		cZ = ig
		c0 = kM
		c1 = aO
		goto s
	}
	Uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aO
	gf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gf + 1
	if gf == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gf
	if gf != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aG:
	A2 = 0
	A3 = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[225])))
	Uy = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[396])))
	Uz = m.Env.PyDict_SetItem(m, Ux, Uy, bO)
	a = m.M
	if !(A2 <= Uz) {
		cV = 576
		cW = bO
		cX = A2
		goto u
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < A4 {
		goto eC
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = A5
	if A5 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
eC:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		d = 1
		c = b
		e = 587
		goto a
	}
	A6 = 0
	kN = 587
	A7 = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[391])))
	UB = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[327])))
	UC = m.Env.PyDict_SetItem(m, a2, UA, UB)
	a = m.M
	if UC < A6 {
		cS = kN
		cT = a2
		cU = A6
		goto v
	}
	A8 = 0
	A9 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[295])))
	UE = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[296])))
	UF = m.Env.PyDict_SetItem(m, a2, UD, UE)
	a = m.M
	if !(A8 <= UF) {
		ih = 0
		lZ = kN
		l1 = a2
		l2 = ih
		l3 = ih
		l4 = ih
		l5 = ih
		l6 = A8
		goto ac
	}
	kO = 0
	gg = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[398])))
	UH = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[293])))
	UI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[225])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[399])))
	bP = Fn10667(m, gg+795104, UG, kO, UH, UI, UJ)
	a = m.M
	if bP == kO {
		BS = kN
		BT = a2
		BU = kO
		goto bE
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = a2
	gh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh + 1
	if gh == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	Ba = 0
	Bb = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[225])))
	UM = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[398])))
	UN = m.Env.PyDict_SetItem(m, UL, UM, bP)
	a = m.M
	if !(Ba <= UN) {
		lG = 587
		lH = Ba
		lI = bP
		goto af
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Bc {
		goto eD
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Bd
	if Bd != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
eD:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		d = 1
		c = b
		e = 596
		goto a
	}
	Be = 0
	Bf = 596
	Bg = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[295])))
	UP = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[327])))
	UQ = m.Env.PyDict_SetItem(m, bp, UO, UP)
	a = m.M
	if UQ < Be {
		cZ = Bf
		c0 = Be
		c1 = bp
		goto s
	}
	kP = 0
	gi = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[400])))
	US = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[293])))
	UT = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[225])))
	UU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[401])))
	bQ = Fn10667(m, gi+795120, UR, kP, US, UT, UU)
	a = m.M
	if bQ == kP {
		cZ = Bf
		c0 = kP
		c1 = bp
		goto s
	}
	UV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = bp
	gj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj + 1
	if gj == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj
	if gj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	Bh = 0
	Bi = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[225])))
	UX = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[400])))
	UY = m.Env.PyDict_SetItem(m, UW, UX, bQ)
	a = m.M
	if !(Bh <= UY) {
		cV = 596
		cW = bQ
		cX = Bh
		goto u
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Bj {
		goto eE
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Bk
	if Bk != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eE:
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[285])))
	cR = Fn10662(m, U0)
	a = m.M
	if cR == 0 {
		goto bF
	}
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		C7 = 610
		C8 = cR
		goto bj
	}
	Bl = 0
	Bm = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[402])))
	U2 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[274])))
	U3 = m.Env.PyDict_SetItem(m, aT, U1, U2)
	a = m.M
	if U3 < Bl {
		eu = Bl
		goto z
	}
	Bn = 0
	Bo = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[364])))
	U5 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[356])))
	U6 = m.Env.PyDict_SetItem(m, aT, U4, U5)
	a = m.M
	if U6 < Bn {
		eu = Bn
		goto z
	}
	Bp = 0
	Bq = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[355])))
	U8 = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[356])))
	U9 = m.Env.PyDict_SetItem(m, aT, U7, U8)
	a = m.M
	if U9 < Bp {
		eu = Bp
		goto z
	}
	Br = 0
	Bs = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[357])))
	Vb = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[356])))
	Vc = m.Env.PyDict_SetItem(m, aT, Va, Vb)
	a = m.M
	if Vc < Br {
		eu = Br
		goto z
	}
	Bt = 0
	Bu = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[295])))
	Ve = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[377])))
	Vf = m.Env.PyDict_SetItem(m, aT, Vd, Ve)
	a = m.M
	if Vf < Bt {
		eu = Bt
		goto z
	}
	kQ = 0
	gk = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[403])))
	Vh = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[293])))
	Vi = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[225])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[404])))
	bR = Fn10667(m, gk+795136, Vg, kQ, Vh, Vi, Vj)
	a = m.M
	if bR == kQ {
		eu = kQ
		goto z
	}
	Vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Vl = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = kR
	Bv = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Bv {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = Bv + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aT
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	if gl == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl
	if gl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	er = Fn10663(m, cR, b+52, -2147483647)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Bw {
		goto eF
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Bx
	if Bx != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eF:
	By = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < By {
		goto eG
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Bz
	if Bz != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eG:
	if er == 0 {
		goto bF
	}
	BA = 0
	BB = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[225])))
	Vn = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[403])))
	Vo = m.Env.PyDict_SetItem(m, Vm, Vn, er)
	a = m.M
	if !(BA <= Vo) {
		cV = 610
		cW = er
		cX = BA
		goto u
	}
	BC = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < BC {
		goto eH
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = BD
	if BD != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
eH:
	af = m.G1
	V4 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V6
	Vp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vp
	Vq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Vq
	V7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V8
	Vr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Vr
	Vs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Vs
	V9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V9
	Vt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Vt
	Wa = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = Wa
	Vu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Vu
	Wb = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Wb
	Vv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Vv
	Vw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Vw
	Vx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Vx
	es = Fn10676(m, b+48, 25)
	a = m.M
	if es == 0 {
		d = 1
		c = b
		e = 667
		goto a
	}
	BE = 0
	BF = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[225])))
	Vz = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[407])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, es)
	a = m.M
	if !(BE <= VA) {
		cV = 667
		cW = es
		cX = BE
		goto u
	}
	BG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < BG {
		goto eI
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = BH
	if BH != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
eI:
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		goto e
	}
	BI = 0
	BJ = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[225])))
	VC = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[408])))
	VD = m.Env.PyDict_SetItem(m, VB, VC, et)
	a = m.M
	if !(BI <= VD) {
		cV = 1
		cW = et
		cX = BI
		goto u
	}
	BK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < BK {
		bq = b
		goto l
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = BL
	if BL != 0 {
		bq = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	bq = b
	goto l
eN:
	VL = m.Env.PyErr_Occurred(m)
	a = m.M
	if VL != 0 {
		bq = c
		goto l
	}
	VM = m.G1
	VN = m.G3
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	m.Env.PyErr_SetString(m, VO, VM+61004)
	a = m.M
	bq = c
	goto l
eP:
	FR = 0
	goto eQ
}
