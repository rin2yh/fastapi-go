//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p18"
	"unsafe"
)

func Fn3232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, g, b, h, o, i, p, q, r, s, c, t, j, k, l int32
	var y, z, n, u, A, B, C, D, d, v, e, f int32
	w = m.G5
	if l0 == w {
		goto c
	}
	x = m.G5
	if l1 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto e
	}
	c = int32(uint32(b) >> 3)
f:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto g
	}
	t = c<<2 + 8
	j = l0 + t
	k = l1 + t
	l = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	n = y - z
	if uint32(l) < 2 {
		d = n
		goto d
	}
	u = -4
	if n == 0 {
		j = j + u
		k = k + u
		l = l + -1
		goto h
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto i
	}
	v = d
j:
	e = v
b:
	return int32(uint32(e) >> 31)
a:
	return f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = C - D
	goto d
c:
	A = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	B = Fn3205(m, A)
	a = m.M
	f = B
	goto a
e:
	o = 3
	i = b & o
	p = h & o
	if !(uint32(i) <= uint32(p)) {
		e = -1
		goto b
	}
	if !(uint32(p) <= uint32(i)) {
		e = 1
		goto b
	}
	q = 3
	r = int32(uint32(b) >> (uint(q) % 32))
	s = (r - int32(uint32(h)>>(uint(q)%32))) * (1 - i)
	if s != 0 {
		e = s
		goto b
	}
	c = r
	goto f
i:
	v = 0 - d
	goto j
}
func Fn3596(m *base.Module, l0 int32) int32 {
	a := m.M
	var tH, b, tI, gS, tJ, tK, tL, gT, gU, d5, eE, gV, gW, gX, gY, gZ int32
	var g0, eF, tM, tN, tO, tP, eG, g1, eH, g2, tQ, g3, eI, tR, g4, tS int32
	var g5, g6, g7, g8, g9, ha, hb, eJ, K, cU, hc, hd, eK, tT, tU, cd int32
	var d6, bq, tV, tW, he, hf, tX, hg, hh, eL, cV, tY, tZ, eM, d7, eN int32
	var eO, d8, d9, eP, eQ, ea, eR, t0, t1, hi, hj, eb, t2, ec, hk, hl int32
	var t3, hm, hn, eS, ed, ho, t4, hp, hq, eT, eU, hr, hs, ht, hu, hv int32
	var eV, hw, hx, t5, t6, t7, hy, t8, eW, eX, t9, hz, hA, ua, ce, eY int32
	var ub, hB, hC, eZ, hD, hE, hF, uc, hG, ud, cW, cX, hH, hI, hJ, hK int32
	var hL, ue, hM, uf, ug, uh, hN, cY, hO, hP, hQ, hR, ui, uj, hS, uk int32
	var ul, e0, um, hT, un, uo, up, e1, uq, ur, us, ut, e2, uu, uv, hU int32
	var uw, ux, uy, uz, uA, uB, uC, uD, cf, uE, uF, uG, uH, uI, uJ, cg int32
	var cZ, uK, uL, uM, uN, uO, e3, e4, uP, aa, uQ, c0, uR, uS, uT, uU int32
	var uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, hV, hW, hX, hY, hZ int32
	var c1, u6, u7, u8, u9, va, ch, ee, vb, vc, vd, ve, e5, e6, vf, ah int32
	var vg, ef, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, h0, h1 int32
	var h2, h3, h4, h5, eg, vt, vu, vv, h6, vw, T, e7, vx, vy, ci, vz int32
	var cj, h7, h8, vA, vB, vC, h9, ia, ck, ib, ic, vD, vE, vF, id, ie int32
	var cl, ig, ih, vG, vH, vI, ii, ij, ik, il, eh, vJ, vK, vL, vM, U int32
	var e8, vN, vO, cm, vP, cn, im, in, vQ, vR, vS, io, ip, co, iq, ir int32
	var vT, vU, vV, is, it, cp, iu, iv, vW, vX, vY, iw, ix, iy, iz, iA int32
	var vZ, iB, v0, br, iC, v1, v2, cq, iD, iE, v3, v4, v5, iF, iG, iH int32
	var iI, iJ, v6, iK, v7, bs, iL, v8, v9, cr, iM, iN, wa, wb, wc, iO int32
	var iP, iQ, iR, iS, wd, e9, we, bt, iT, wf, wg, cs, iU, iV, wh, wi int32
	var wj, iW, iX, iY, iZ, fa, wk, wl, wm, ab, i0, wn, ei, wo, ct, i1 int32
	var i2, wp, wq, wr, i3, i4, cu, i5, i6, ws, wt, wu, i7, i8, i9, ja int32
	var wv, jb, I, bu, jc, ww, wx, cv, jd, je, wy, wz, wA, jf, jg, jh int32
	var ji, fb, wB, wC, cw, jj, wD, wE, wF, jk, jl, fc, wG, wH, cx, jm int32
	var wI, wJ, wK, jn, jo, E, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU int32
	var wV, wW, cy, jp, jq, wX, wY, wZ, jr, js, jt, w0, w1, c2, w2, w3 int32
	var cz, ju, jv, w4, w5, aB, jw, jx, jy, w6, w7, c3, jz, w8, w9, cA int32
	var jA, jB, cB, jC, jD, jE, jF, jG, jH, xa, xb, xc, jI, jJ, jK, xd int32
	var xe, c4, xf, xg, cC, jL, jM, jN, jO, xh, xi, xj, jP, jQ, jR, xk int32
	var xl, c5, xm, xn, cD, jS, jT, xo, xp, cE, jU, jV, jW, jX, xq, xr int32
	var xs, jY, jZ, fd, xt, xu, xv, xw, xx, xy, cF, cG, j0, j1, xz, xA int32
	var cH, j2, j3, j4, j5, xB, xC, xD, j6, j7, fe, xE, xF, xG, xH, j8 int32
	var xI, xJ, xK, xL, xM, xN, aC, xO, j9, xP, ka, xQ, xR, bv, kb, kc int32
	var G, kd, ke, kf, ej, h, ff, kg, kh, ki, i, kj, kk, kl, km, fg int32
	var fh, kn, xS, xT, c, ko, kp, xU, xV, kq, kr, ks, g, xW, xX, kt int32
	var ku, kv, xY, xZ, kw, kx, fi, ky, c6, x0, x1, x2, x3, ai, x4, x5 int32
	var fj, kz, x6, x7, x8, kA, x9, ya, kB, kC, kD, kE, fk, kF, c7, yb int32
	var yc, yd, ye, ac, yf, yg, yh, fl, kG, yi, yj, yk, kH, yl, ym, kI int32
	var kJ, kK, kL, fm, kM, c8, yn, yo, yp, yq, aj, yr, ys, yt, yu, yv int32
	var kN, yw, yx, kO, kP, kQ, kR, fn, kS, c9, yy, yz, yA, yB, ak, yC int32
	var yD, yE, yF, yG, kT, yH, yI, kU, kV, kW, kX, fo, kY, da, yJ, yK int32
	var yL, yM, aD, yN, yO, yP, yQ, kZ, yR, yS, k0, k1, k2, k3, fp, k4 int32
	var db, yT, yU, yV, yW, aE, yX, yY, yZ, y0, k5, y1, y2, k6, k7, k8 int32
	var k9, fq, la, dc, y3, y4, y5, y6, aF, y7, y8, y9, za, lb, zb, zc int32
	var lc, ld, le, lf, fr, fs, dd, zd, ze, zf, zg, bw, zh, bx, lg, lh int32
	var zi, zj, zk, li, zl, zm, lj, lk, ll, lm, ft, ln, de, zn, zo, zp int32
	var zq, aG, zr, zs, zt, zu, lo, zv, zw, lp, lq, lr, ls, fu, fv, df int32
	var zx, zy, zz, zA, V, zB, ek, zC, zD, lt, zE, zF, cI, zG, zH, lu int32
	var lv, lw, zI, zJ, zK, zL, zM, lx, zN, zO, ly, lz, lA, lB, zP, zQ int32
	var lC, zR, zS, lD, by, zT, zU, zV, lE, zW, zX, lF, lG, lH, lI, fw int32
	var lJ, dg, zY, zZ, z0, z1, aH, z2, z3, z4, z5, lK, z6, z7, lL, lM int32
	var lN, lO, fx, lP, dh, z8, z9, Aa, Ab, Y, Ac, el, Ad, Ae, lQ, Af int32
	var Ag, lR, Ah, Ai, Aj, Ak, Al, lS, Am, An, lT, lU, lV, lW, fy, lX int32
	var di, Ao, Ap, Aq, Ar, aI, As, At, Au, Av, lY, Aw, Ax, lZ, l1, l2 int32
	var l3, fz, l4, dj, Ay, Az, AA, AB, aJ, AC, AD, AE, AF, l5, AG, AH int32
	var l6, l7, l8, l9, fA, ma, dk, AI, AJ, AK, AL, aK, AM, AN, AO, AP int32
	var mb, AQ, AR, mc, md, me, mf, em, al, mg, AS, AT, AU, AV, mh, dl int32
	var AW, AX, AY, AZ, am, A0, dm, A1, A2, A3, mi, A4, A5, mj, mk, ml int32
	var mm, fB, an, mn, A6, A7, A8, A9, mo, mp, Ba, Bb, Bc, fC, dn, Bd int32
	var Be, Bf, Bg, ad, Bh, Bi, fD, mq, do, Bj, Bk, Bl, mr, Bm, Bn, ms int32
	var mt, mu, mv, fE, mw, dp, Bo, Bp, Bq, Br, aL, Bs, Bt, Bu, Bv, mx int32
	var Bw, Bx, my, mz, mA, mB, fF, mC, dq, By, Bz, BA, BB, ao, BC, BD int32
	var fG, mD, BE, BF, BG, mE, BH, BI, mF, mG, mH, mI, fH, mJ, dr, BJ int32
	var BK, BL, BM, ap, BN, BO, fI, mK, BP, BQ, BR, mL, BS, BT, mM, mN int32
	var mO, mP, fJ, mQ, ds, BU, BV, BW, BX, aq, BY, BZ, fK, mR, B0, B1 int32
	var B2, mS, B3, B4, mT, mU, mV, mW, fL, mX, dt, B5, B6, B7, B8, aM int32
	var B9, Ca, Cb, Cc, mY, Cd, Ce, mZ, m0, m1, m2, fM, m3, du, Cf, Cg int32
	var Ch, Ci, ar, Cj, Ck, fN, m4, Cl, Cm, Cn, m5, Co, Cp, m6, m7, m8 int32
	var m9, fO, na, dv, Cq, Cr, Cs, Ct, aN, Cu, Cv, Cw, Cx, nb, Cy, Cz int32
	var nc, nd, ne, nf, fP, ng, dw, CA, CB, CC, CD, aO, CE, CF, CG, CH int32
	var nh, CI, CJ, ni, nj, nk, nl, fQ, nm, dx, CK, CL, CM, CN, aP, CO int32
	var CP, CQ, CR, nn, CS, CT, no, np, nq, nr, fR, ns, dy, CU, CV, CW int32
	var CX, aQ, CY, CZ, C0, C1, nt, C2, C3, nu, nv, nw, nx, fS, ny, dz int32
	var C4, C5, C6, C7, aR, C8, C9, Da, Db, nz, Dc, Dd, nA, nB, nC, nD int32
	var fT, nE, dA, De, Df, Dg, Dh, as, Di, Dj, fU, nF, Dk, Dl, Dm, nG int32
	var Dn, Do, nH, nI, nJ, nK, Dp, Dq, aS, Dr, nL, nM, nN, nO, Ds, Dt int32
	var Du, nP, nQ, nR, nS, nT, nU, nV, nW, Dv, Dw, cJ, nX, nY, H, nZ int32
	var n0, n1, n2, n3, n4, F, n5, n6, n7, dB, n8, J, fV, n9, Dx, Dy int32
	var s, oa, Dz, DA, ob, oc, od, dC, DB, DC, DD, DE, aT, DF, DG, DH int32
	var DI, oe, DJ, DK, of, og, oh, oi, oj, dD, DL, DM, DN, DO, aU, DP int32
	var DQ, DR, DS, ok, DT, DU, ol, om, on, oo, op, dE, DV, DW, DX, DY int32
	var aV, DZ, D0, D1, D2, oq, D3, D4, or, os, ot, ou, ov, dF, D5, D6 int32
	var D7, D8, aW, D9, Ea, Eb, Ec, ow, Ed, Ee, ox, oy, oz, oA, oB, dG int32
	var Ef, Eg, Eh, Ei, aX, Ej, Ek, El, Em, oC, En, Eo, oD, oE, oF, oG int32
	var Ep, Eq, oH, Er, Es, oI, at, Et, Eu, Ev, oJ, Ew, Ex, oK, oL, Ey int32
	var Ez, EA, oM, EB, EC, oN, oO, oP, oQ, ED, EE, bz, oR, fW, EF, oS int32
	var oT, EG, EH, EI, oU, oV, oW, oX, oY, oZ, o0, o1, o2, t, EJ, EK int32
	var dH, cK, o3, o4, fX, o5, EL, EM, EN, o6, o7, EO, EP, aY, EQ, o8 int32
	var ER, o9, ES, ET, bA, pa, pb, fY, pc, EU, EV, EW, pd, pe, EX, EY int32
	var aZ, EZ, pf, E0, pg, E1, E2, bB, ph, pi, fZ, pj, E3, E4, E5, pk int32
	var pl, E6, E7, a0, E8, pm, E9, pn, Fa, Fb, bC, po, pp, f0, pq, Fc int32
	var Fd, Fe, pr, ps, Ff, Fg, a1, Fh, pt, Fi, pu, Fj, Fk, bD, pv, pw int32
	var f1, px, Fl, Fm, Fn, py, pz, Fo, Fp, a2, Fq, pA, Fr, pB, Fs, Ft int32
	var bE, pC, pD, f2, pE, Fu, Fv, Fw, pF, pG, Fx, Fy, a3, Fz, pH, FA int32
	var pI, FB, FC, bF, pJ, pK, f3, pL, FD, FE, FF, pM, pN, FG, FH, a4 int32
	var FI, pO, FJ, pP, FK, FL, bG, pQ, pR, f4, pS, FM, FN, FO, pT, pU int32
	var FP, FQ, a5, FR, pV, FS, pW, FT, FU, bH, pX, pY, f5, pZ, FV, FW int32
	var FX, p0, p1, FY, FZ, a6, F0, p2, F1, p3, F2, F3, bI, p4, p5, f6 int32
	var p6, F4, F5, F6, p7, p8, F7, F8, a7, F9, p9, Ga, qa, Gb, Gc, bJ int32
	var qb, qc, f7, qd, Gd, Ge, Gf, qe, qf, Gg, Gh, a8, Gi, qg, Gj, qh int32
	var Gk, Gl, bK, qi, qj, f8, qk, Gm, Gn, Go, ql, qm, Gp, Gq, a9, Gr int32
	var qn, Gs, qo, Gt, Gu, bL, qp, qq, f9, qr, Gv, Gw, Gx, qs, qt, Gy int32
	var Gz, ba, GA, qu, GB, qv, GC, GD, bM, qw, qx, ga, qy, GE, GF, GG int32
	var qz, qA, GH, GI, bb, GJ, qB, GK, qC, GL, GM, bN, qD, qE, gb, qF int32
	var GN, GO, GP, qG, qH, GQ, GR, bc, GS, qI, GT, qJ, GU, GV, bO, qK int32
	var qL, gc, qM, GW, GX, GY, qN, qO, GZ, G4, bd, G9, qP, Ha, qQ, Hb int32
	var Hc, bP, qR, qS, gd, qT, Hd, He, Hf, qU, qV, Hg, Hh, be, Hi, qW int32
	var Hj, qX, Hk, Hl, bQ, qY, qZ, ge, q0, Hm, Hn, Ho, q1, q2, Hp, Hq int32
	var bf, Hr, q3, Hs, q4, Ht, Hu, bR, q5, q6, gf, q7, Hv, Hw, Hx, q8 int32
	var q9, Hy, Hz, bg, HA, ra, HB, rb, HC, HD, bS, rc, rd, gg, re, HE int32
	var HF, HG, rf, rg, HH, HI, bh, HJ, rh, HK, ri, HL, HM, bT, rj, rk int32
	var gh, rl, HN, HO, HP, rm, rn, HQ, HR, bi, HS, ro, HT, rp, HU, HV int32
	var bU, rq, rr, gi, rs, HW, HX, HY, rt, ru, HZ, H0, bj, H1, rv, H2 int32
	var rw, H3, H4, bV, rx, ry, gj, rz, H5, H6, H7, rA, rB, H8, H9, bk int32
	var Ia, rC, Ib, rD, Ic, Id, bW, rE, rF, gk, rG, Ie, If, Ig, rH, rI int32
	var Ih, Ii, bl, Ij, rJ, Ik, rK, Il, Im, bX, rL, rM, rN, rO, In, Io int32
	var Ip, rP, rQ, rR, dI, Iq, Ir, Is, It, bY, Iu, rS, Iv, Iw, Ix, rT int32
	var rU, dJ, Iy, Iz, IA, IB, bm, IC, ID, gl, rV, gm, rW, IE, IF, IG int32
	var rX, rY, IH, II, cL, IJ, IK, rZ, r0, r1, IL, IM, bn, IN, r2, IO int32
	var r3, IP, IQ, au, r4, r5, IR, IS, bo, IT, r6, IU, r7, IV, IW, bZ int32
	var gn, r8, r9, gp, IX, b0, sa, en, sb, sc, sd, se, sf, sg, sh, si int32
	var av, sj, sk, sl, IY, IZ, I0, gq, dK, I1, I2, I3, I4, bp, I5, dL int32
	var sm, sn, I6, I7, I8, so, sp, Z, sq, gr, sr, I9, Ja, Jb, ss, st int32
	var Jc, Jd, Je, gs, dM, Jf, Jg, Jh, Ji, aw, Jj, Jk, gt, su, dN, sv int32
	var sw, Jl, Jm, Jn, sx, sy, Jo, Jp, cM, sz, Jq, Jr, sA, sB, sC, gu int32
	var Js, Jt, dO, dP, sD, sE, Ju, Jv, eo, sF, sG, sH, sI, cN, sJ, sK int32
	var Jw, Jx, Jy, sL, sM, sN, ae, af, ag, sO, u, v, w, sP, sQ, sR int32
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, ep, eq, er, es, et, s1, gv int32
	var s2, gw, gx, x, y, z, s3, eu, ev, s4, s5, s6, s7, s8, s9, ta int32
	var tb, tc, b1, b2, b3, b4, b5, b6, b7, b8, td, te, tf, tg, th, gy int32
	var W, X, ax, ay, az, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, k, l, n, o, p, j, q, r, ti, tj, L, N, O int32
	var P, Q, R, S, tk, tl, dQ, dR, dS, dT, dU, dV, cO, cP, cQ, cR int32
	var cS, cT, tm, tn, dW, dX, dY, dZ, d0, ew, ex, ey, ez, eA, eB, to int32
	var tp, d1, d2, d3, b9, d4, tq, tr, A, B, C, D, ts, tt, ca, cb int32
	var cc, eC, tu, tv, tw, Jz, JA, JB, gN, gO, tx, ty, d, e, f, JC int32
	var tz, JD, JE, gP, tA, eD, JF, tB, tC, JG, JH, JI, JJ, aA, JK, JL int32
	var tD, gQ, gR int32
	var JM float64
	var JN, tE, tF, tG, JO, JP, JQ, JR, JS, JT, JU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tQ, x4, yf, yg, yr, ys, yC, yD, yN, yX, y7, zh, zr, zB, z2, Ac
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = As, AC, AM, A0, Bh, Bs, BC, BN, BY, B9, Cj, Cu, CE, CO, CY, C8
	_, _, _, _, _, _, _, _, _, _, _, _ = Di, Dr, DF, DP, DZ, D9, Ej, EF, Iu, IC, I5, Jj
	tH = m.G0
	b = tH - 256
	m.G0 = b
	tI = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[0])))
	if gS == 0 {
		goto cL
	}
	if gS != l0 {
		goto cM
	}
	gQ = 0
	gR = b
L:
	m.G0 = gR + 256
	return gQ
cL:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gT {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gT + 1
cN:
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[0]))) = l0
	d5 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1]))) = d5
	eE = 0
	if d5 != 0 {
		goto cO
	}
	d = b
	e = eE
	f = 1
a:
	JC = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[0])))
	if tz == 0 {
		goto cP
	}
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[1])))
	if e^1|base.B2i32(JE == 0) != 0 {
		eD = tz
		goto cQ
	}
	gP = m.G1
	Fn3622(m, gP+41875, f, gP+2194)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	if tA == 0 {
		aA = d
		goto k
	}
	eD = tA
cQ:
	JF = m.G1
	*(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[0]))) = 0
	tB = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < tB {
		aA = d
		goto k
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = tC
	if tC != 0 {
		aA = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	aA = d
k:
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[0])))
	if JL != 0 {
		goto cR
	}
	tD = -1
cS:
	gQ = tD
	gR = aA
	goto L
cM:
	tJ = m.G1
	tK = m.G6
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	m.Env.PyErr_SetString(m, tL, tJ+102042)
	a = m.M
	gQ = -1
	gR = b
	goto L
cO:
	gV = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gV {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gV + 1
cT:
	gW = m.G1
	gX = m.Env.PyImport_AddModuleRef(m, gW+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[2]))) = gX
	if gX == 0 {
		d = b
		e = eE
		f = 1
		goto a
	}
	gY = m.G1
	gZ = m.Env.PyImport_AddModuleRef(m, gY+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[3]))) = gZ
	if gZ == 0 {
		d = b
		e = eE
		f = 1
		goto a
	}
	g0 = 0
	eF = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[0])))
	tN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[2])))
	tO = m.Env.PyObject_SetAttrString(m, tM, eF+84169, tN)
	a = m.M
	if !(g0 <= tO) {
		d = b
		e = g0
		f = 1
		goto a
	}
	tP = m.G7
	eG = *(*int32)(unsafe.Add(a, uint32(tP)))
	if eG&-65536 == 51314688 {
		goto cU
	}
	g1 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eG)>>(uint(g1)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eH + 41880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eH + 46433
	g2 = b + 48
	tQ = m.Env.PyOS_snprintf(m, g2, int32(200), eH+68343, b+g1)
	a = m.M
	g3 = 1
	eI = 0
	tR = m.Env.PyErr_WarnEx(m, eI, g2, g3)
	a = m.M
	if tR < eI {
		d = b
		e = eI
		f = g3
		goto a
	}
cU:
	g4 = 0
	tS = m.G1
	g5 = m.Env.PyTuple_New(m, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[4]))) = g5
	if g5 == 0 {
		d = b
		e = g4
		f = 1
		goto a
	}
	g6 = 0
	g7 = m.G1
	g8 = m.Env.PyBytes_FromStringAndSize(m, g7+104833, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[5]))) = g8
	if g8 == 0 {
		d = b
		e = g6
		f = 1
		goto a
	}
	g9 = 0
	ha = m.G1
	hb = m.Env.PyUnicode_FromStringAndSize(m, ha+104833, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[6]))) = hb
	if hb == 0 {
		d = b
		e = g9
		f = 1
		goto a
	}
	eJ = 0
	K = m.Env.PyBytes_FromStringAndSize(m, eJ, int32(9321))
	a = m.M
	if K == eJ {
		d = b
		e = eJ
		f = 1
		goto a
	}
	cU = K + 16
	hc = 0
	hd = hc
	eK = hc
cV:
	tT = m.G1
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(tT+335856+eK))))
	cd = hd
	d6 = tU | 65280
	bq = eK + 1
cW:
	if d6&1 == 0 {
		goto cX
	}
	tV = m.G1
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(tV+335856+bq))))
	*(*uint8)(unsafe.Add(a, uint32(cU+cd))) = uint8(tW)
	he = 1
	d8 = cd + he
	d9 = bq + he
cY:
	if 9321 <= uint32(d8) {
		goto cZ
	}
	if d6&512 == 0 {
		hd = d8
		eK = d9
		goto cV
	}
	cd = d8
	d6 = int32(uint32(d6) >> 1)
	bq = d9
	goto cW
cZ:
	if d9 != 6514 {
		goto c0
	}
	eP = 0
	eQ = eP
	ea = eP
	eR = eP
c1:
	t0 = m.G1
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(t0+334256+ea))))
	hi = t1 & 511
	hj = 0
	eb = m.Env.PyUnicode_DecodeUTF8(m, cU+eQ, hi, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eb
	if eb == hj {
		ec = eb
		goto M
	}
	if uint32(eR) < 57 {
		ec = eb
		goto M
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ec = t2
M:
	if ec != 0 {
		goto c2
	}
	hk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hk {
		goto N
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hl
	if hl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	d = b
	e = 0
	f = 1
	goto a
cX:
	hf = bq + 2
	tX = m.G1
	hg = tX + 335856 + bq
	hh = int32(*(*int8)(unsafe.Add(a, uint32(hg))))
	eL = hh & 255
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(hg+1))))
	if hh <= -1 {
		goto c3
	}
	eM = hf
	d7 = cV
	eN = eL
O:
	eO = d7 + 3
	if eO == 0 {
		goto c4
	}
	base.MemoryCopy(m, cU+cd, cU+(cd-(eN+d7))+-3, eO)
c4:
	d8 = eO + cd
	d9 = eM
	goto cY
c3:
	if !(base.I32_extend8_s(cV) < 0) {
		eM = hf
		d7 = cV & 31
		eN = cV<<2&384 + eL
		goto O
	}
	tY = m.G1
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(tY+335856+bq+2))))
	eM = bq + 3
	d7 = tZ
	eN = cV<<7&16256 + eL
	goto O
c0:
	Jz = m.G1
	JA = m.G6
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	m.Env.PyErr_SetString(m, JB, Jz+67512)
	a = m.M
	gN = 1
	gO = 0
	tx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < tx {
		d = b
		e = gO
		f = gN
		goto a
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ty
	if ty != 0 {
		d = b
		e = gO
		f = gN
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = b
	e = gO
	f = gN
	goto a
c5:
	eS = hm
	ed = -156
c6:
	ho = m.G1
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(ho+335696+ed+156))))
	hp = t4 & 1023
	hq = m.Env.PyBytes_FromStringAndSize(m, cU+eS, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho+906676+ed+1972))) = hq
	if hq != 0 {
		goto c7
	}
	eT = 1
	eU = 0
	hr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hr {
		d = b
		e = eU
		f = eT
		goto a
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hs
	if hs != 0 {
		d = b
		e = eU
		f = eT
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = b
	e = eU
	f = eT
	goto a
c2:
	t3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t3+906676+ea+384))) = ec
	hm = eQ + hi
	hn = eR + 1
	if hn != 358 {
		eQ = hm
		ea = ea + 4
		eR = hn
		goto c1
	}
	goto c5
c8:
	hu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	eV = 384
c9:
	hw = 1
	hx = 0
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5+906676+eV)))
	t7 = m.Env.PyObject_Hash(m, t6)
	a = m.M
	if t7 == -1 {
		d = b
		e = hx
		f = hw
		goto a
	}
	hy = eV + 4
	if hy != 1972 {
		eV = hy
		goto c9
	}
	t8 = m.G1
	eW = t8 + 908648
	eX = -240
da:
	t9 = m.G1
	JM = *(*float64)(unsafe.Add(a, uint32(t9+342384+eX+240)))
	hz = m.Env.PyFloat_FromDouble(m, JM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW))) = hz
	if hz == 0 {
		d = b
		e = hx
		f = hw
		goto a
	}
	hA = eX + 8
	if hA != 0 {
		eW = eW + 4
		eX = hA
		goto da
	}
	ua = m.G1
	ce = 0
	eY = ua + 908768
db:
	if 13 < uint32(ce) {
		goto dc
	}
	ub = m.G1
	JN = int64(*(*int8)(unsafe.Add(a, uint32(ub+342624+ce))))
	tG = JN
dd:
	hB = m.Env.PyLong_FromLongLong(m, tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY))) = hB
	hC = 1
	eZ = 0
	if hB == eZ {
		d = b
		e = eZ
		f = hC
		goto a
	}
	hD = ce + 1
	if hD != 17 {
		ce = hD
		eY = eY + 4
		goto db
	}
	hE = m.G1
	hF = m.Env.PyLong_FromString(m, hE+4146, b+48, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[7]))) = hF
	if hF == 0 {
		d = b
		e = eZ
		f = hC
		goto a
	}
	uc = m.Env.PyErr_Occurred(m)
	a = m.M
	if uc != 0 {
		goto f
	}
	hG = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if hG == 0 {
		goto p
	}
	ud = m.G1
	cW = m.Env.PyUnicode_FromStringAndSize(m, ud+94257, int32(9))
	a = m.M
	if cW == 0 {
		goto p
	}
	cX = m.Env.PyObject_GetItem(m, hG, cW)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hH {
		goto Q
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = hI
	if hI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
Q:
	if cX == 0 {
		goto p
	}
	hJ = m.Env.PyObject_IsTrue(m, cX)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hK {
		goto R
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hL
	if hL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
R:
	if hJ == -1 {
		goto p
	}
	ue = m.G1
	*(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[8]))) = hJ
de:
	uh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = uh
	hN = 1
	cY = m.Env.PyTuple_Pack(m, hN, b)
	a = m.M
	if cY == 0 {
		goto df
	}
	hO = m.G1
	hP = Fn3597(m, 0, hO+731248, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9]))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hQ {
		hS = hP
		goto dg
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hR
	if hR != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dh:
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[9])))
	hS = uj
dg:
	if hS != 0 {
		goto S
	}
df:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk == 0 {
		goto S
	}
	d = b
	e = hN
	f = 1
	goto a
c7:
	ht = ed + 4
	if ht != 0 {
		eS = eS + hp
		ed = ht
		goto c6
	}
	goto c8
dc:
	if ce == 16 {
		goto di
	}
	tE = 1000003
dj:
	if ce == 14 {
		goto dk
	}
	tF = tE
dl:
	tG = tF
	goto dd
di:
	tE = 4294967296
	goto dj
dk:
	tF = 10000
	goto dl
f:
	tw = 1
	d = b
	e = tw
	f = tw
	goto a
p:
	hM = 1
	uf = m.G1
	*(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[8]))) = hM
	ug = m.Env.PyErr_Occurred(m)
	a = m.M
	if ug == 0 {
		goto de
	}
	d = b
	e = hM
	f = 1
	goto a
S:
	ul = m.Env.PyErr_Occurred(m)
	a = m.M
	if ul != 0 {
		goto f
	}
	e0 = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[9])))
	hT = Fn3597(m, um, e0+731336, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[10]))) = hT
	if hT != 0 {
		goto dm
	}
	un = m.Env.PyErr_Occurred(m)
	a = m.M
	if un != 0 {
		goto f
	}
dm:
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[11])))
	if up == 0 {
		goto dn
	}
	e1 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[0])))
	ur = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[12])))
	us = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[13])))
	ut = m.Env.PyObject_SetAttr(m, uq, ur, us)
	a = m.M
	if ut < 0 {
		goto f
	}
dn:
	e2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e2 == 0 {
		goto f
	}
	uu = m.G1
	uv = m.Env.PyDict_GetItemString(m, e2, uu+41880)
	a = m.M
	if uv != 0 {
		goto do
	}
	hU = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[0])))
	ux = m.Env.PyDict_SetItemString(m, e2, hU+41880, uw)
	a = m.M
	if ux < 0 {
		goto f
	}
do:
	uy = Fn3598(m)
	a = m.M
	if uy < 0 {
		goto f
	}
	uz = Fn3599(m)
	a = m.M
	if uz < 0 {
		goto f
	}
	uA = Fn3600(m)
	a = m.M
	if uA < 0 {
		goto f
	}
	uB = Fn3601(m)
	a = m.M
	if uB < 0 {
		goto f
	}
	uC = Fn3602(m)
	a = m.M
	if uC < 0 {
		goto f
	}
	uD = Fn3603(m)
	a = m.M
	if uD < 0 {
		goto f
	}
	cf = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uG
	uH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[19])))
	cg = Fn3604(m, uJ, b+48, 5)
	a = m.M
	if cg == 0 {
		d = b
		e = 1
		f = 53
		goto a
	}
	cZ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uO
	e3 = b + 48
	e4 = 0
dp:
	uP = *(*int32)(unsafe.Add(a, uint32(e3)))
	aa = Fn3605(m, cg, uP)
	a = m.M
	if aa == 0 {
		goto n
	}
	uQ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	switch e4 {
	default:
	case 1:
		goto dq
	case 2:
		goto dr
	case 3:
		goto ds
	case 4:
		goto dt
	}
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[20])))
	u5 = m.Env.PyDict_SetItem(m, c0, u4, aa)
	a = m.M
	if 0 <= u5 {
		goto o
	}
n:
	b5 = aa
	b6 = 0
	b7 = 53
	b8 = cg
m:
	td = b5
	te = b6
	tf = b7
	tg = b8
	th = 0
du:
	gy = 0
	k = td
	l = te
	n = tf
	o = gy
	p = gy
	j = tg
	q = th
	r = gy
b:
	ti = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ti {
		goto T
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = tj
	if tj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if k == 0 {
		dQ = l
		dR = n
		dS = o
		dT = p
		dU = q
		dV = r
		goto v
	}
	L = k
	N = l
	O = n
	P = o
	Q = p
	R = q
	S = r
h:
	tk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tk {
		dQ = N
		dR = O
		dS = P
		dT = Q
		dU = R
		dV = S
		goto v
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tl
	if tl != 0 {
		dQ = N
		dR = O
		dS = P
		dT = Q
		dU = R
		dV = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	dQ = N
	dR = O
	dS = P
	dT = Q
	dU = R
	dV = S
v:
	if dT == 0 {
		dW = dQ
		dX = dR
		dY = dS
		dZ = dU
		d0 = dV
		goto w
	}
	cO = dQ
	cP = dR
	cQ = dS
	cR = dT
	cS = dU
	cT = dV
x:
	tm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tm {
		dW = cO
		dX = cP
		dY = cQ
		dZ = cS
		d0 = cT
		goto w
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = tn
	if tn != 0 {
		dW = cO
		dX = cP
		dY = cQ
		dZ = cS
		d0 = cT
		goto w
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	dW = cO
	dX = cP
	dY = cQ
	dZ = cS
	d0 = cT
w:
	if d0 == 0 {
		d1 = b
		d2 = dW
		d3 = dX
		b9 = dY
		d4 = dZ
		goto y
	}
	ew = b
	ex = dW
	ey = dX
	ez = dY
	eA = dZ
	eB = d0
dv:
	to = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < to {
		d1 = ew
		d2 = ex
		d3 = ey
		b9 = ez
		d4 = eA
		goto y
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = tp
	if tp != 0 {
		d1 = ew
		d2 = ex
		d3 = ey
		b9 = ez
		d4 = eA
		goto y
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	d1 = ew
	d2 = ex
	d3 = ey
	b9 = ez
	d4 = eA
y:
	if b9 == 0 {
		goto z
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tq {
		goto z
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tr
	if tr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
z:
	if d4 == 0 {
		ca = d1
		cb = d2
		cc = d3
		goto A
	}
	A = d1
	B = d2
	C = d3
	D = d4
e:
	ts = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ts {
		ca = A
		cb = B
		cc = C
		goto A
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = tt
	if tt != 0 {
		ca = A
		cb = B
		cc = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ca = A
	cb = B
	cc = C
A:
	eC = 1
	if cb == 0 {
		d = ca
		e = eC
		f = cc
		goto a
	}
	tu = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tu {
		d = ca
		e = eC
		f = cc
		goto a
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = tv
	if tv != 0 {
		d = ca
		e = eC
		f = cc
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	d = ca
	e = eC
	f = cc
	goto a
B:
	k = 0
	l = gG
	n = gH
	o = gI
	p = gJ
	j = gK
	q = gL
	r = gM
	goto b
C:
	gG = gA
	gH = gB
	gI = gC
	gJ = 0
	gK = gD
	gL = gE
	gM = gF
	goto B
j:
	gz = 0
	gA = ax
	gB = ay
	gC = gz
	gD = az
	gE = gz
	gF = gz
	goto C
g:
	ax = 0
	ay = W
	az = X
	goto j
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hY {
		goto U
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hZ
	if hZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
U:
	c1 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u6
	u7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u9
	va = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[19])))
	ch = Fn3604(m, va, b+48, 4)
	a = m.M
	if ch != 0 {
		goto dx
	}
	d = b
	e = 1
	f = 54
	goto a
o:
	hV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hV {
		goto V
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hW
	if hW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	hX = e4 + 1
	if hX != 5 {
		e3 = e3 + 4
		e4 = hX
		goto dp
	}
	goto dw
dt:
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[25])))
	u2 = m.Env.PyDict_SetItem(m, c0, u1, aa)
	a = m.M
	if u2 < 0 {
		goto n
	}
	goto o
ds:
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[26])))
	uZ = m.Env.PyDict_SetItem(m, c0, uY, aa)
	a = m.M
	if 0 <= uZ {
		goto o
	}
	goto n
dr:
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[27])))
	uW = m.Env.PyDict_SetItem(m, c0, uV, aa)
	a = m.M
	if 0 <= uW {
		goto o
	}
	goto n
dq:
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[28])))
	uT = m.Env.PyDict_SetItem(m, c0, uS, aa)
	a = m.M
	if 0 <= uT {
		goto o
	}
	goto n
dx:
	ee = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vd
	ve = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ve
	e5 = b + 48
	e6 = 0
dy:
	vf = *(*int32)(unsafe.Add(a, uint32(e5)))
	ah = Fn3605(m, ch, vf)
	a = m.M
	if ah == 0 {
		goto q
	}
	vg = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	switch e6 {
	default:
	case 1:
		goto dz
	case 2:
		goto dA
	case 3:
		goto dB
	}
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[29])))
	vs = m.Env.PyDict_SetItem(m, ef, vr, ah)
	a = m.M
	if 0 <= vs {
		goto r
	}
q:
	b5 = ah
	b6 = 0
	b7 = 54
	b8 = ch
	goto m
dC:
	h4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h4 {
		goto W
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = h5
	if h5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
W:
	eg = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	vu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vv
	h6 = 1
	vw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[19])))
	T = Fn3604(m, vw, b+48, 3)
	a = m.M
	if T != 0 {
		goto dD
	}
	d = b
	e = h6
	f = 55
	goto a
r:
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h0 {
		goto X
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h1
	if h1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	h2 = 4
	h3 = e6 + 1
	if h3 != h2 {
		e5 = e5 + h2
		e6 = h3
		goto dy
	}
	goto dC
dB:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[33])))
	vp = m.Env.PyDict_SetItem(m, ef, vo, ah)
	a = m.M
	if vp < 0 {
		goto q
	}
	goto r
dA:
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[34])))
	vm = m.Env.PyDict_SetItem(m, ef, vl, ah)
	a = m.M
	if 0 <= vm {
		goto r
	}
	goto q
dz:
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[35])))
	vj = m.Env.PyDict_SetItem(m, ef, vi, ah)
	a = m.M
	if 0 <= vj {
		goto r
	}
	goto q
dD:
	e7 = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[32])))
	vy = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[31])))
	ci = 55
	vz = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[30])))
	cj = Fn3605(m, T, vz)
	a = m.M
	if cj == 0 {
		W = ci
		X = T
		goto g
	}
	h7 = 0
	h8 = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	vB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[36])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, cj)
	a = m.M
	if vC < h7 {
		b5 = cj
		b6 = h7
		b7 = ci
		b8 = T
		goto m
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < h9 {
		goto Y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ia
	if ia != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Y:
	ck = Fn3605(m, T, vy)
	a = m.M
	if ck == 0 {
		W = ci
		X = T
		goto g
	}
	ib = 0
	ic = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	vE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[37])))
	vF = m.Env.PyDict_SetItem(m, vD, vE, ck)
	a = m.M
	if vF < ib {
		b5 = ck
		b6 = ib
		b7 = ci
		b8 = T
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < id {
		goto Z
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ie
	if ie != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
Z:
	cl = Fn3605(m, T, vx)
	a = m.M
	if cl == 0 {
		W = ci
		X = T
		goto g
	}
	ig = 0
	ih = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	vH = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[38])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, cl)
	a = m.M
	if vI < ig {
		b1 = cl
		b2 = ci
		b3 = T
		b4 = ig
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ii {
		goto aa
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ij
	if ij != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aa:
	ik = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ik {
		goto ab
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = il
	if il != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	eh = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vK
	vL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vL
	vM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[19])))
	U = Fn3604(m, vM, b+48, 3)
	a = m.M
	if U != 0 {
		goto dE
	}
	d = b
	e = h6
	f = 56
	goto a
l:
	td = b1
	te = 0
	tf = b2
	tg = b3
	th = b4
	goto du
dE:
	e8 = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[41])))
	vO = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[40])))
	cm = 56
	vP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[39])))
	cn = Fn3605(m, U, vP)
	a = m.M
	if cn == 0 {
		W = cm
		X = U
		goto g
	}
	im = 0
	in = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	vR = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[42])))
	vS = m.Env.PyDict_SetItem(m, vQ, vR, cn)
	a = m.M
	if vS < im {
		b5 = cn
		b6 = im
		b7 = cm
		b8 = U
		goto m
	}
	io = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < io {
		goto ac
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ip
	if ip != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ac:
	co = Fn3605(m, U, vO)
	a = m.M
	if co == 0 {
		W = cm
		X = U
		goto g
	}
	iq = 0
	ir = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	vU = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[43])))
	vV = m.Env.PyDict_SetItem(m, vT, vU, co)
	a = m.M
	if vV < iq {
		b5 = co
		b6 = iq
		b7 = cm
		b8 = U
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < is {
		goto ad
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = it
	if it != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ad:
	cp = Fn3605(m, U, vN)
	a = m.M
	if cp == 0 {
		W = cm
		X = U
		goto g
	}
	iu = 0
	iv = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	vX = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[44])))
	vY = m.Env.PyDict_SetItem(m, vW, vX, cp)
	a = m.M
	if vY < iu {
		b1 = cp
		b2 = cm
		b3 = U
		b4 = iu
		goto l
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iw {
		goto ae
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ix
	if ix != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ae:
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iy {
		goto af
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iz
	if iz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	iA = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vZ
	iB = 1
	v0 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[46])))
	br = Fn3604(m, v0, b+48, iB)
	a = m.M
	if br == 0 {
		d = b
		e = iB
		f = 57
		goto a
	}
	iC = 57
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[45])))
	cq = Fn3605(m, br, v2)
	a = m.M
	if cq == 0 {
		W = iC
		X = br
		goto g
	}
	iD = 0
	iE = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[1])))
	v4 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[47])))
	v5 = m.Env.PyDict_SetItem(m, v3, v4, cq)
	a = m.M
	if v5 < iD {
		b1 = cq
		b2 = iC
		b3 = br
		b4 = iD
		goto l
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iF {
		goto ag
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iG
	if iG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ag:
	iH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iH {
		goto ah
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iI
	if iI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ah:
	iJ = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v6
	iK = 1
	v7 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[49])))
	bs = Fn3604(m, v7, b+48, iK)
	a = m.M
	if bs == 0 {
		d = b
		e = iK
		f = 58
		goto a
	}
	iL = 58
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[48])))
	cr = Fn3605(m, bs, v9)
	a = m.M
	if cr == 0 {
		W = iL
		X = bs
		goto g
	}
	iM = 0
	iN = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[1])))
	wb = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[50])))
	wc = m.Env.PyDict_SetItem(m, wa, wb, cr)
	a = m.M
	if wc < iM {
		b1 = cr
		b2 = iL
		b3 = bs
		b4 = iM
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iO {
		goto ai
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iP
	if iP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ai:
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iQ {
		goto aj
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iR
	if iR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	iS = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wd
	e9 = 1
	we = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[52])))
	bt = Fn3604(m, we, b+48, e9)
	a = m.M
	if bt == 0 {
		d = b
		e = e9
		f = 59
		goto a
	}
	iT = 59
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[51])))
	cs = Fn3605(m, bt, wg)
	a = m.M
	if cs == 0 {
		W = iT
		X = bt
		goto g
	}
	iU = 0
	iV = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	wi = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[53])))
	wj = m.Env.PyDict_SetItem(m, wh, wi, cs)
	a = m.M
	if wj < iU {
		b1 = cs
		b2 = iT
		b3 = bt
		b4 = iU
		goto l
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iW {
		goto ak
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iX
	if iX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ak:
	iY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iY {
		goto al
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iZ
	if iZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
al:
	fa = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[56])))
	ab = Fn3604(m, wm, b+48, 2)
	a = m.M
	if ab == 0 {
		d = b
		e = e9
		f = 60
		goto a
	}
	i0 = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[55])))
	ei = 60
	wo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[54])))
	ct = Fn3605(m, ab, wo)
	a = m.M
	if ct == 0 {
		W = ei
		X = ab
		goto g
	}
	i1 = 0
	i2 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	wq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[57])))
	wr = m.Env.PyDict_SetItem(m, wp, wq, ct)
	a = m.M
	if wr < i1 {
		b5 = ct
		b6 = i1
		b7 = ei
		b8 = ab
		goto m
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i3 {
		goto am
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i4
	if i4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
am:
	cu = Fn3605(m, ab, wn)
	a = m.M
	if cu == 0 {
		W = ei
		X = ab
		goto g
	}
	i5 = 0
	i6 = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	wt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[58])))
	wu = m.Env.PyDict_SetItem(m, ws, wt, cu)
	a = m.M
	if wu < i5 {
		b1 = cu
		b2 = ei
		b3 = ab
		b4 = i5
		goto l
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i7 {
		goto an
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i8
	if i8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
an:
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i9 {
		goto ao
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ja
	if ja != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	wv = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jb
	I = 1
	bu = Fn3604(m, jb, b+48, I)
	a = m.M
	if bu == 0 {
		d = b
		e = I
		f = 61
		goto a
	}
	jc = 61
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[59])))
	cv = Fn3605(m, bu, wx)
	a = m.M
	if cv == 0 {
		W = jc
		X = bu
		goto g
	}
	jd = 0
	je = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	wz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[60])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, cv)
	a = m.M
	if wA < jd {
		b1 = cv
		b2 = jc
		b3 = bu
		b4 = jd
		goto l
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jf {
		goto ap
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jg
	if jg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ap:
	jh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jh {
		goto aq
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ji
	if ji != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aq:
	fb = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[46])))
	cw = Fn3604(m, wC, fb, fb)
	a = m.M
	if cw == 0 {
		d = b
		e = I
		f = 62
		goto a
	}
	jj = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	wE = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[61])))
	wF = m.Env.PyDict_SetItem(m, wD, wE, cw)
	a = m.M
	if !(0 <= wF) {
		ax = fb
		ay = 62
		az = cw
		goto j
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jk {
		goto ar
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jl
	if jl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ar:
	fc = 0
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[62])))
	cx = Fn3604(m, wH, fc, fc)
	a = m.M
	if cx == 0 {
		d = b
		e = I
		f = 63
		goto a
	}
	jm = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	wJ = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[62])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, cx)
	a = m.M
	if !(0 <= wK) {
		ax = fc
		ay = 63
		az = cx
		goto j
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jn {
		goto as
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jo
	if jo != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	E = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wM
	JO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = JP
	wN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wN
	JQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = JR
	wO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wO
	wP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wP
	wQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wQ
	JS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = JU
	wR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wS
	wT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = wT
	wU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wU
	wV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = wV
	wW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wW
	cy = Fn3606(m, b+48, 26)
	a = m.M
	if cy == 0 {
		d = b
		e = I
		f = 65
		goto a
	}
	jp = 0
	jq = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	wY = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[82])))
	wZ = m.Env.PyDict_SetItem(m, wX, wY, cy)
	a = m.M
	if !(jp <= wZ) {
		ax = jp
		ay = 65
		az = cy
		goto j
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jr {
		goto at
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = js
	if js != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
at:
	jt = 94
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[28])))
	c2 = Fn3607(m, w1)
	a = m.M
	if c2 == 0 {
		d = b
		e = I
		f = jt
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w3
	cz = Fn3608(m, c2, b+52, -2147483647)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ju {
		goto au
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jv
	if jv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
au:
	if cz == 0 {
		d = b
		e = I
		f = jt
		goto a
	}
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[84])))
	aB = Fn3609(m, w5, cz, 4)
	a = m.M
	if aB == 0 {
		ax = 0
		ay = 94
		az = cz
		goto j
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jw {
		goto av
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jx
	if jx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
av:
	jy = 94
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[29])))
	c3 = Fn3607(m, w7)
	a = m.M
	if c3 != 0 {
		goto dF
	}
	s5 = 0
	s6 = jy
	s7 = aB
dG:
	s8 = s5
	s9 = s6
	ta = s7
	tb = 0
dH:
	tc = 0
	cO = s8
	cP = s9
	cQ = tc
	cR = ta
	cS = tb
	cT = tc
	goto x
dF:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jz
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w9
	cA = Fn3608(m, c3, b+52, -2147483647)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jA {
		goto aw
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jB
	if jB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aw:
	if cA == 0 {
		nZ = jy
		n0 = aB
		n1 = jz
		goto ax
	}
	cB = m.Env.PyNumber_TrueDivide(m, aB, cA)
	a = m.M
	if cB != 0 {
		goto dI
	}
	kj = 0
	kk = 94
	kl = aB
	km = cA
dJ:
	fg = 0
	gG = kj
	gH = kk
	gI = fg
	gJ = kl
	gK = km
	gL = fg
	gM = fg
	goto B
s:
	s4 = 0
	k = c
	l = eu
	n = ev
	o = s4
	p = h
	j = g
	q = s4
	r = i
	goto b
d:
	s3 = 0
	k = c
	l = s3
	n = x
	o = s3
	p = h
	j = y
	q = z
	r = i
	goto b
D:
	k = c
	l = 0
	n = fv
	o = gx
	p = h
	j = g
	q = V
	r = i
	goto b
E:
	k = c
	l = 0
	n = lP
	o = gw
	p = h
	j = g
	q = Y
	r = i
	goto b
ay:
	eu = 0
	ev = s2
	goto s
F:
	k = c
	l = an
	n = fB
	o = 0
	p = h
	j = g
	q = gv
	r = i
	goto b
t:
	s1 = 0
	L = ep
	N = s1
	O = eq
	P = er
	Q = es
	R = s1
	S = et
	goto h
az:
	L = F
	N = 0
	O = 906
	P = sZ
	Q = J
	R = s
	S = s0
	goto h
aA:
	L = F
	N = 0
	O = 910
	P = sX
	Q = J
	R = s
	S = sY
	goto h
aB:
	L = F
	N = 0
	O = 918
	P = sV
	Q = J
	R = s
	S = sW
	goto h
aC:
	L = F
	N = 0
	O = 924
	P = sT
	Q = J
	R = s
	S = sU
	goto h
aD:
	L = F
	N = 0
	O = 928
	P = sR
	Q = J
	R = s
	S = sS
	goto h
aE:
	L = F
	N = 0
	O = 931
	P = sQ
	Q = J
	R = s
	S = at
	goto h
c:
	sP = 0
	ep = u
	eq = v
	er = sP
	es = w
	et = sP
	goto t
i:
	sO = 0
	ew = b
	ex = sO
	ey = ae
	ez = af
	eA = sO
	eB = ag
	goto dv
dK:
	n2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < n2 {
		goto aF
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = n3
	if n3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aF:
	n4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n4 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = n4 + 1
dL:
	F = Fn3612(m, H)
	a = m.M
	if F != 0 {
		goto dM
	}
	n5 = 0
	cO = n5
	cP = nY
	cQ = n5
	cR = H
	cS = nX
	cT = H
	goto x
ax:
	s8 = 0
	s9 = nZ
	ta = n0
	tb = n1
	goto dH
dN:
	fh = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[63])))
	xS = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[74])))
	xT = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
	c = Fn3614(m, i, h, kn, kn, xS, xT)
	a = m.M
	if c != 0 {
		goto dO
	}
	ko = 0
	gG = ki
	gH = ej
	gI = ko
	gJ = h
	gK = G
	gL = ko
	gM = i
	goto B
dI:
	jC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jC {
		goto aG
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jD
	if jD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	jE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jE {
		goto aH
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jF
	if jF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aH:
	jG = 0
	jH = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	xb = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[87])))
	xc = m.Env.PyDict_SetItem(m, xa, xb, cB)
	a = m.M
	if !(jG <= xc) {
		ae = 94
		af = jG
		ag = cB
		goto i
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jI {
		goto aI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jJ
	if jJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aI:
	jK = 95
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[20])))
	c4 = Fn3607(m, xe)
	a = m.M
	if c4 == 0 {
		d = b
		e = I
		f = jK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xg
	cC = Fn3608(m, c4, b+52, -2147483647)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jL {
		goto aJ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jM
	if jM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aJ:
	if cC == 0 {
		d = b
		e = I
		f = jK
		goto a
	}
	jN = 0
	jO = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	xi = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[89])))
	xj = m.Env.PyDict_SetItem(m, xh, xi, cC)
	a = m.M
	if !(jN <= xj) {
		ae = 95
		af = jN
		ag = cC
		goto i
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jP {
		goto aK
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jQ
	if jQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aK:
	jR = 96
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[20])))
	c5 = Fn3607(m, xl)
	a = m.M
	if c5 == 0 {
		d = b
		e = I
		f = jR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xn
	cD = Fn3608(m, c5, b+52, -2147483647)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jS {
		goto aL
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jT
	if jT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	if cD == 0 {
		d = b
		e = I
		f = jR
		goto a
	}
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[91])))
	cE = Fn3610(m, xp, cD, float64(1))
	a = m.M
	if cE == 0 {
		ae = 96
		af = 0
		ag = cD
		goto i
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jU {
		goto aM
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jV
	if jV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aM:
	jW = 0
	jX = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	xr = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[92])))
	xs = m.Env.PyDict_SetItem(m, xq, xr, cE)
	a = m.M
	if !(jW <= xs) {
		ax = jW
		ay = 96
		az = cE
		goto j
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jY {
		goto aN
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jZ
	if jZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aN:
	fd = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	xu = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[93])))
	xv = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[94])))
	xw = m.Env.PyDict_SetItem(m, xt, xu, xv)
	a = m.M
	if !(0 <= xw) {
		d = b
		e = I
		f = 97
		goto a
	}
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[93])))
	cF = Fn3607(m, xy)
	a = m.M
	if cF == 0 {
		d = b
		e = I
		f = 98
		goto a
	}
	cG = m.Env.PyNumber_Negative(m, cF)
	a = m.M
	if cG == 0 {
		ax = 0
		ay = 98
		az = cF
		goto j
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < j0 {
		goto aO
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = j1
	if j1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aO:
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[95])))
	cH = Fn3611(m, xA, cG)
	a = m.M
	if cH == 0 {
		ae = 98
		af = 0
		ag = cG
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < j2 {
		goto aP
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j3
	if j3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aP:
	j4 = 0
	j5 = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	xC = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[96])))
	xD = m.Env.PyDict_SetItem(m, xB, xC, cH)
	a = m.M
	if !(j4 <= xD) {
		ax = j4
		ay = 98
		az = cH
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < j6 {
		goto aQ
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = j7
	if j7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aQ:
	fe = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	xF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[97])))
	xG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
	xH = m.Env.PyDict_SetItem(m, xE, xF, xG)
	a = m.M
	if !(0 <= xH) {
		d = b
		e = I
		f = 99
		goto a
	}
	j8 = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	xJ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[99])))
	xK = m.G5
	xL = m.Env.PyDict_SetItem(m, xI, xJ, xK)
	a = m.M
	if !(0 <= xL) {
		d = b
		e = I
		f = 100
		goto a
	}
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[62])))
	aC = Fn3607(m, xN)
	a = m.M
	if aC == 0 {
		d = b
		e = I
		f = 103
		goto a
	}
	xO = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[63])))
	xP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if ka == 0 {
		goto dP
	}
	xQ = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, aC, j9)
	a = m.M
	bv = xQ
dQ:
	if bv != 0 {
		goto dR
	}
	ax = 0
	ay = 103
	az = aC
	goto j
dP:
	xR = m.Env.PyObject_GetAttr(m, aC, j9)
	a = m.M
	bv = xR
	goto dQ
dR:
	kb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kb {
		goto aR
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kc
	if kc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		ae = 103
		af = 0
		ag = bv
		goto i
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kd {
		goto aS
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ke
	if ke != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aS:
	kf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kf {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kf + 1
dS:
	ej = 103
	h = Fn3612(m, G)
	a = m.M
	if h == 0 {
		ff = 0
		gA = ff
		gB = ej
		gC = ff
		gD = G
		gE = ff
		gF = G
		goto C
	}
	kg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kg {
		goto aT
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kh
	if kh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	ki = 0
	i = Fn3613(m, h)
	a = m.M
	if i != 0 {
		goto dN
	}
	kj = ki
	kk = ej
	kl = h
	km = G
	goto dJ
dO:
	if h == G {
		goto dT
	}
	kp = 0
	xU = m.G1
	xV = m.Env.PyDict_SetItemString(m, c, xU+84701, G)
	a = m.M
	if xV < kp {
		x = ej
		y = G
		z = kp
		goto d
	}
dT:
	kq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kq {
		goto aU
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kr
	if kr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	ks = 0
	g = m.Env.PyList_New(m, ks)
	a = m.M
	if g == 0 {
		ep = c
		eq = 103
		er = ks
		es = h
		et = i
		goto t
	}
	xW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xX = m.G11
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[100])))
	kv = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[101])))
	if xW != xX {
		goto dU
	}
	xY = m.Env.PyDict_SetItem(m, c, kv, ku)
	a = m.M
	kw = xY
dV:
	kx = 0
	if kx <= kw {
		goto dW
	}
	eu = kx
	ev = 117
	goto s
dU:
	xZ = m.Env.PyObject_SetItem(m, c, kv, ku)
	a = m.M
	kw = xZ
	goto dV
dW:
	fi = 0
	ky = 119
	c6 = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[102])))
	x1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[74])))
	x2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	x3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[103])))
	ai = Fn3615(m, c6+730640, fi, x0, x1, x2, x3)
	a = m.M
	if ai == fi {
		x = ky
		y = g
		z = fi
		goto d
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	x5 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = fj
	kz = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = kz + 1
dX:
	x6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x7 = m.G11
	x8 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[105])))
	if x6 != x7 {
		goto dY
	}
	x9 = m.Env.PyDict_SetItem(m, c, kA, ai)
	a = m.M
	kB = x9
dZ:
	kC = 0
	if kC <= kB {
		goto d0
	}
	k = c
	l = 0
	n = ky
	o = ai
	p = h
	j = g
	q = kC
	r = i
	goto b
dY:
	ya = m.Env.PyObject_SetItem(m, c, kA, ai)
	a = m.M
	kB = ya
	goto dZ
d0:
	kD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kD {
		goto aV
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kE
	if kE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	fk = 0
	kF = 128
	c7 = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[106])))
	yc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[74])))
	yd = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	ye = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[107])))
	ac = Fn3615(m, c7+730656, fk, yb, yc, yd, ye)
	a = m.M
	if ac == fk {
		x = kF
		y = g
		z = fk
		goto d
	}
	yf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	yg = m.Env.PyList_Append(m, g, ac)
	a = m.M
	yh = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fl
	kG = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kG {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = kG + 1
d1:
	yi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yj = m.G11
	yk = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[109])))
	if yi != yj {
		goto d2
	}
	yl = m.Env.PyDict_SetItem(m, c, kH, ac)
	a = m.M
	kI = yl
d3:
	kJ = 0
	if kJ <= kI {
		goto d4
	}
	k = c
	l = 0
	n = kF
	o = ac
	p = h
	j = g
	q = kJ
	r = i
	goto b
d2:
	ym = m.Env.PyObject_SetItem(m, c, kH, ac)
	a = m.M
	kI = ym
	goto d3
d4:
	kK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kK {
		goto aW
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kL
	if kL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	fm = 0
	kM = 176
	c8 = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[110])))
	yo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[74])))
	yp = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	yq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[111])))
	aj = Fn3615(m, c8+730672, fm, yn, yo, yp, yq)
	a = m.M
	if aj == fm {
		x = kM
		y = g
		z = fm
		goto d
	}
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	ys = m.Env.PyList_Append(m, g, aj)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yu = m.G11
	yv = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[112])))
	if yt != yu {
		goto d5
	}
	yw = m.Env.PyDict_SetItem(m, c, kN, aj)
	a = m.M
	kO = yw
d6:
	kP = 0
	if kP <= kO {
		goto d7
	}
	k = c
	l = 0
	n = kM
	o = aj
	p = h
	j = g
	q = kP
	r = i
	goto b
d5:
	yx = m.Env.PyObject_SetItem(m, c, kN, aj)
	a = m.M
	kO = yx
	goto d6
d7:
	kQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kQ {
		goto aX
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kR
	if kR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	fn = 0
	kS = 180
	c9 = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[113])))
	yz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[74])))
	yA = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	yB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[114])))
	ak = Fn3615(m, c9+730688, fn, yy, yz, yA, yB)
	a = m.M
	if ak == fn {
		x = kS
		y = g
		z = fn
		goto d
	}
	yC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	yD = m.Env.PyList_Append(m, g, ak)
	a = m.M
	yE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yF = m.G11
	yG = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[76])))
	if yE != yF {
		goto d8
	}
	yH = m.Env.PyDict_SetItem(m, c, kT, ak)
	a = m.M
	kU = yH
d9:
	kV = 0
	if kV <= kU {
		goto ea
	}
	k = c
	l = 0
	n = kS
	o = ak
	p = h
	j = g
	q = kV
	r = i
	goto b
d8:
	yI = m.Env.PyObject_SetItem(m, c, kT, ak)
	a = m.M
	kU = yI
	goto d9
ea:
	kW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kW {
		goto aY
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kX
	if kX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aY:
	fo = 0
	kY = 213
	da = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[115])))
	yK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[74])))
	yL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	yM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[116])))
	aD = Fn3615(m, da+730704, fo, yJ, yK, yL, yM)
	a = m.M
	if aD == fo {
		x = kY
		y = g
		z = fo
		goto d
	}
	yN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	yO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yP = m.G11
	yQ = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[117])))
	if yO != yP {
		goto eb
	}
	yR = m.Env.PyDict_SetItem(m, c, kZ, aD)
	a = m.M
	k0 = yR
ec:
	k1 = 0
	if k1 <= k0 {
		goto ed
	}
	k = c
	l = 0
	n = kY
	o = aD
	p = h
	j = g
	q = k1
	r = i
	goto b
eb:
	yS = m.Env.PyObject_SetItem(m, c, kZ, aD)
	a = m.M
	k0 = yS
	goto ec
ed:
	k2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k2 {
		goto aZ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = k3
	if k3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aZ:
	fp = 0
	k4 = 216
	db = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[118])))
	yU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[74])))
	yV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	yW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[119])))
	aE = Fn3615(m, db+730720, fp, yT, yU, yV, yW)
	a = m.M
	if aE == fp {
		x = k4
		y = g
		z = fp
		goto d
	}
	yX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	yY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yZ = m.G11
	y0 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[120])))
	if yY != yZ {
		goto ee
	}
	y1 = m.Env.PyDict_SetItem(m, c, k5, aE)
	a = m.M
	k6 = y1
ef:
	k7 = 0
	if k7 <= k6 {
		goto eg
	}
	k = c
	l = 0
	n = k4
	o = aE
	p = h
	j = g
	q = k7
	r = i
	goto b
ee:
	y2 = m.Env.PyObject_SetItem(m, c, k5, aE)
	a = m.M
	k6 = y2
	goto ef
eg:
	k8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k8 {
		goto a0
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k9
	if k9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a0:
	fq = 0
	la = 219
	dc = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[121])))
	y4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[122])))
	aF = Fn3615(m, dc+730736, fq, y3, y4, y5, y6)
	a = m.M
	if aF == fq {
		x = la
		y = g
		z = fq
		goto d
	}
	y7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	y8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y9 = m.G11
	za = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[123])))
	if y8 != y9 {
		goto eh
	}
	zb = m.Env.PyDict_SetItem(m, c, lb, aF)
	a = m.M
	lc = zb
ei:
	ld = 0
	if ld <= lc {
		goto ej
	}
	k = c
	l = 0
	n = la
	o = aF
	p = h
	j = g
	q = ld
	r = i
	goto b
eh:
	zc = m.Env.PyObject_SetItem(m, c, lb, aF)
	a = m.M
	lc = zc
	goto ei
ej:
	le = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < le {
		goto a1
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lf
	if lf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	fr = 0
	fs = 225
	dd = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	ze = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[74])))
	zf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	zg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	bw = Fn3615(m, dd+730752, 2, zd, ze, zf, zg)
	a = m.M
	if bw == fr {
		x = fs
		y = g
		z = fr
		goto d
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	bx = Fn3616(m, bw)
	a = m.M
	if bx == 0 {
		k = c
		l = 0
		n = fs
		o = bw
		p = h
		j = g
		q = fr
		r = i
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lg {
		goto a2
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lh
	if lh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a2:
	zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zj = m.G11
	zk = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[126])))
	if zi != zj {
		goto ek
	}
	zl = m.Env.PyDict_SetItem(m, c, li, bx)
	a = m.M
	lj = zl
el:
	lk = 0
	if lk <= lj {
		goto em
	}
	k = c
	l = 0
	n = fs
	o = lk
	p = h
	j = g
	q = bx
	r = i
	goto b
ek:
	zm = m.Env.PyObject_SetItem(m, c, li, bx)
	a = m.M
	lj = zm
	goto el
em:
	ll = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ll {
		goto a3
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lm
	if lm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a3:
	ft = 0
	ln = 245
	de = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[127])))
	zo = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[74])))
	zp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	zq = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	aG = Fn3615(m, de+730768, ft, zn, zo, zp, zq)
	a = m.M
	if aG == ft {
		x = ln
		y = g
		z = ft
		goto d
	}
	zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G11
	zu = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[129])))
	if zs != zt {
		goto en
	}
	zv = m.Env.PyDict_SetItem(m, c, lo, aG)
	a = m.M
	lp = zv
eo:
	lq = 0
	if lq <= lp {
		goto ep
	}
	k = c
	l = 0
	n = ln
	o = lq
	p = h
	j = g
	q = aG
	r = i
	goto b
en:
	zw = m.Env.PyObject_SetItem(m, c, lo, aG)
	a = m.M
	lp = zw
	goto eo
ep:
	lr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lr {
		goto a4
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ls
	if ls != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a4:
	fu = 0
	fv = 254
	df = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[130])))
	zy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[74])))
	zz = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	zA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[131])))
	V = Fn3615(m, df+730784, fu, zx, zy, zz, zA)
	a = m.M
	if V == fu {
		x = fv
		y = g
		z = fu
		goto d
	}
	zB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	ek = 0
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[132])))
	lt = m.Env.PyObject_CallObject(m, zD, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = lt
	if lt == ek {
		gx = ek
		goto D
	}
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[93])))
	cI = Fn3607(m, zF)
	a = m.M
	if cI == 0 {
		gx = ek
		goto D
	}
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[98])))
	lu = m.Env.PyNumber_Lshift(m, zH, cI)
	a = m.M
	if lu == 0 {
		k = c
		l = 0
		n = fv
		o = cI
		p = h
		j = g
		q = V
		r = i
		goto b
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lv {
		goto a5
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lw
	if lw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a5:
	zI = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(zI)+8)) = lu
	zJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = zJ + 1951
	zK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zL = m.G11
	zM = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[133])))
	if zK != zL {
		goto eq
	}
	zN = m.Env.PyDict_SetItem(m, c, lx, V)
	a = m.M
	ly = zN
er:
	lz = 0
	if ly < lz {
		gx = lz
		goto D
	}
	lA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lA {
		goto a6
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lB
	if lB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a6:
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[129])))
	lC = m.Env.PyObject_GetItem(m, c, zQ)
	a = m.M
	if lC != 0 {
		by = lC
		goto a7
	}
	zR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[129])))
	lD = Fn3607(m, zS)
	a = m.M
	if lD != 0 {
		by = lD
		goto a7
	}
	eu = 0
	ev = 274
	goto s
eq:
	zO = m.Env.PyObject_SetItem(m, c, lx, V)
	a = m.M
	ly = zO
	goto er
a7:
	zT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zU = m.G11
	zV = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[134])))
	if zT != zU {
		goto es
	}
	zW = m.Env.PyDict_SetItem(m, c, lE, by)
	a = m.M
	lF = zW
et:
	lG = 0
	if lG <= lF {
		goto eu
	}
	k = c
	l = lG
	n = 274
	o = 0
	p = h
	j = g
	q = by
	r = i
	goto b
es:
	zX = m.Env.PyObject_SetItem(m, c, lE, by)
	a = m.M
	lF = zX
	goto et
eu:
	lH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lH {
		goto a8
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lI
	if lI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a8:
	fw = 0
	lJ = 287
	dg = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[135])))
	zZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[74])))
	z0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	z1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[136])))
	aH = Fn3615(m, dg+730800, fw, zY, zZ, z0, z1)
	a = m.M
	if aH == fw {
		x = lJ
		y = g
		z = fw
		goto d
	}
	z2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z4 = m.G11
	z5 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[73])))
	if z3 != z4 {
		goto ev
	}
	z6 = m.Env.PyDict_SetItem(m, c, lK, aH)
	a = m.M
	lL = z6
ew:
	lM = 0
	if lM <= lL {
		goto ex
	}
	k = c
	l = 0
	n = lJ
	o = lM
	p = h
	j = g
	q = aH
	r = i
	goto b
ev:
	z7 = m.Env.PyObject_SetItem(m, c, lK, aH)
	a = m.M
	lL = z7
	goto ew
ex:
	lN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lN {
		goto a9
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lO
	if lO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a9:
	fx = 0
	lP = 294
	dh = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[137])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[74])))
	Aa = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	Ab = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[138])))
	Y = Fn3615(m, dh+730816, fx, z8, z9, Aa, Ab)
	a = m.M
	if Y == fx {
		x = lP
		y = g
		z = fx
		goto d
	}
	Ac = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	el = 0
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[132])))
	lQ = m.Env.PyObject_CallObject(m, Ae, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = lQ
	if lQ == el {
		gw = el
		goto E
	}
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[97])))
	lR = Fn3607(m, Ag)
	a = m.M
	if lR == 0 {
		gw = el
		goto E
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(Ah)+8)) = lR
	Ai = m.G2
	*(*int32)(unsafe.Add(a, uint32(Y)+72)) = Ai + 1952
	Aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ak = m.G11
	Al = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[139])))
	if Aj != Ak {
		goto ey
	}
	Am = m.Env.PyDict_SetItem(m, c, lS, Y)
	a = m.M
	lT = Am
ez:
	lU = 0
	if lT < lU {
		gw = lU
		goto E
	}
	lV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lV {
		goto ba
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lW
	if lW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	fy = 0
	lX = 335
	di = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[140])))
	Ap = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[74])))
	Aq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	Ar = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[141])))
	aI = Fn3615(m, di+730832, fy, Ao, Ap, Aq, Ar)
	a = m.M
	if aI == fy {
		x = lX
		y = g
		z = fy
		goto d
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	At = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Au = m.G11
	Av = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[142])))
	if At != Au {
		goto eA
	}
	Aw = m.Env.PyDict_SetItem(m, c, lY, aI)
	a = m.M
	lZ = Aw
eB:
	l1 = 0
	if l1 <= lZ {
		goto eC
	}
	k = c
	l = 0
	n = lX
	o = l1
	p = h
	j = g
	q = aI
	r = i
	goto b
ey:
	An = m.Env.PyObject_SetItem(m, c, lS, Y)
	a = m.M
	lT = An
	goto ez
eA:
	Ax = m.Env.PyObject_SetItem(m, c, lY, aI)
	a = m.M
	lZ = Ax
	goto eB
eC:
	l2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < l2 {
		goto bb
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = l3
	if l3 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	fz = 0
	l4 = 347
	dj = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[143])))
	Az = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[74])))
	AA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	AB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[144])))
	aJ = Fn3615(m, dj+730848, fz, Ay, Az, AA, AB)
	a = m.M
	if aJ == fz {
		x = l4
		y = g
		z = fz
		goto d
	}
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AE = m.G11
	AF = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[66])))
	if AD != AE {
		goto eD
	}
	AG = m.Env.PyDict_SetItem(m, c, l5, aJ)
	a = m.M
	l6 = AG
eE:
	l7 = 0
	if l7 <= l6 {
		goto eF
	}
	k = c
	l = 0
	n = l4
	o = l7
	p = h
	j = g
	q = aJ
	r = i
	goto b
eD:
	AH = m.Env.PyObject_SetItem(m, c, l5, aJ)
	a = m.M
	l6 = AH
	goto eE
eF:
	l8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < l8 {
		goto bc
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l9
	if l9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bc:
	fA = 0
	ma = 356
	dk = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[145])))
	AJ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	AK = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	AL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[146])))
	aK = Fn3615(m, dk+730864, fA, AI, AJ, AK, AL)
	a = m.M
	if aK == fA {
		x = ma
		y = g
		z = fA
		goto d
	}
	AM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	AN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AO = m.G11
	AP = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[77])))
	if AN != AO {
		goto eG
	}
	AQ = m.Env.PyDict_SetItem(m, c, mb, aK)
	a = m.M
	mc = AQ
eH:
	md = 0
	if md <= mc {
		goto eI
	}
	k = c
	l = 0
	n = ma
	o = md
	p = h
	j = g
	q = aK
	r = i
	goto b
eG:
	AR = m.Env.PyObject_SetItem(m, c, mb, aK)
	a = m.M
	mc = AR
	goto eH
eI:
	me = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < me {
		goto bd
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mf
	if mf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bd:
	em = 365
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		s2 = em
		goto ay
	}
	mg = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[147])))
	AU = m.G5
	AV = m.Env.PyDict_SetItem(m, al, AT, AU)
	a = m.M
	if !(mg <= AV) {
		k = c
		l = 0
		n = em
		o = mg
		p = h
		j = g
		q = al
		r = i
		goto b
	}
	mh = 0
	dl = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[148])))
	AX = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[74])))
	AY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	AZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[149])))
	am = Fn3615(m, dl+730880, mh, AW, AX, AY, AZ)
	a = m.M
	if am == 0 {
		k = c
		l = 0
		n = em
		o = mh
		p = h
		j = g
		q = al
		r = i
		goto b
	}
	A0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = al
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dm + 1
	if dm == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = m.G11
	A3 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[75])))
	if A1 != A2 {
		goto eJ
	}
	A4 = m.Env.PyDict_SetItem(m, c, mi, am)
	a = m.M
	mj = A4
eK:
	mk = 0
	if mk <= mj {
		goto eL
	}
	k = c
	l = am
	n = em
	o = 0
	p = h
	j = g
	q = mk
	r = i
	goto b
eJ:
	A5 = m.Env.PyObject_SetItem(m, c, mi, am)
	a = m.M
	mj = A5
	goto eK
eL:
	ml = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ml {
		goto be
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mm
	if mm != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	fB = 460
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		s2 = fB
		goto ay
	}
	mn = 0
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[150])))
	A8 = m.G5
	A9 = m.Env.PyDict_SetItem(m, an, A7, A8)
	a = m.M
	if A9 < mn {
		gv = mn
		goto F
	}
	mo = 0
	mp = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[151])))
	Bb = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[98])))
	Bc = m.Env.PyDict_SetItem(m, an, Ba, Bb)
	a = m.M
	if Bc < mo {
		gv = mo
		goto F
	}
	fC = 0
	dn = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[152])))
	Be = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[74])))
	Bf = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	Bg = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[153])))
	ad = Fn3615(m, dn+730896, fC, Bd, Be, Bf, Bg)
	a = m.M
	if ad == fC {
		gv = fC
		goto F
	}
	Bh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Bi = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = fD
	mq = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < mq {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = mq + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(ad)+68)) = an
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < do {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = do + 1
	if do == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bk = m.G11
	Bl = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[154])))
	if Bj != Bk {
		goto eN
	}
	Bm = m.Env.PyDict_SetItem(m, c, mr, ad)
	a = m.M
	ms = Bm
eO:
	mt = 0
	if mt <= ms {
		goto eP
	}
	k = c
	l = 0
	n = fB
	o = mt
	p = h
	j = g
	q = ad
	r = i
	goto b
eN:
	Bn = m.Env.PyObject_SetItem(m, c, mr, ad)
	a = m.M
	ms = Bn
	goto eO
eP:
	mu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mu {
		goto bf
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mv
	if mv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bf:
	fE = 0
	mw = 500
	dp = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[155])))
	Bp = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[74])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	Br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[156])))
	aL = Fn3615(m, dp+730912, fE, Bo, Bp, Bq, Br)
	a = m.M
	if aL == fE {
		x = mw
		y = g
		z = fE
		goto d
	}
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bu = m.G11
	Bv = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[79])))
	if Bt != Bu {
		goto eQ
	}
	Bw = m.Env.PyDict_SetItem(m, c, mx, aL)
	a = m.M
	my = Bw
eR:
	mz = 0
	if mz <= my {
		goto eS
	}
	k = c
	l = 0
	n = mw
	o = mz
	p = h
	j = g
	q = aL
	r = i
	goto b
eQ:
	Bx = m.Env.PyObject_SetItem(m, c, mx, aL)
	a = m.M
	my = Bx
	goto eR
eS:
	mA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mA {
		goto bg
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mB
	if mB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bg:
	fF = 0
	mC = 511
	dq = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[157])))
	Bz = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[74])))
	BA = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	BB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	ao = Fn3615(m, dq+730928, fF, By, Bz, BA, BB)
	a = m.M
	if ao == fF {
		x = mC
		y = g
		z = fF
		goto d
	}
	BC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	BD = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = fG
	mD = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < mD {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = mD + 1
eT:
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G11
	BG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[78])))
	if BE != BF {
		goto eU
	}
	BH = m.Env.PyDict_SetItem(m, c, mE, ao)
	a = m.M
	mF = BH
eV:
	mG = 0
	if mG <= mF {
		goto eW
	}
	k = c
	l = 0
	n = mC
	o = mG
	p = h
	j = g
	q = ao
	r = i
	goto b
eU:
	BI = m.Env.PyObject_SetItem(m, c, mE, ao)
	a = m.M
	mF = BI
	goto eV
eW:
	mH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mH {
		goto bh
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mI
	if mI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	fH = 0
	mJ = 536
	dr = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[160])))
	BK = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[74])))
	BL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	BM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[161])))
	ap = Fn3615(m, dr+730944, fH, BJ, BK, BL, BM)
	a = m.M
	if ap == fH {
		x = mJ
		y = g
		z = fH
		goto d
	}
	BN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	BO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = fI
	mK = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < mK {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = mK + 1
eX:
	BP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BQ = m.G11
	BR = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[71])))
	if BP != BQ {
		goto eY
	}
	BS = m.Env.PyDict_SetItem(m, c, mL, ap)
	a = m.M
	mM = BS
eZ:
	mN = 0
	if mN <= mM {
		goto e0
	}
	k = c
	l = 0
	n = mJ
	o = mN
	p = h
	j = g
	q = ap
	r = i
	goto b
eY:
	BT = m.Env.PyObject_SetItem(m, c, mL, ap)
	a = m.M
	mM = BT
	goto eZ
e0:
	mO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mO {
		goto bi
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mP
	if mP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bi:
	fJ = 0
	mQ = 557
	ds = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[163])))
	BV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[74])))
	BW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	BX = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[164])))
	aq = Fn3615(m, ds+730960, fJ, BU, BV, BW, BX)
	a = m.M
	if aq == fJ {
		x = mQ
		y = g
		z = fJ
		goto d
	}
	BY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	BZ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = fK
	mR = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mR {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = mR + 1
e1:
	B0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B1 = m.G11
	B2 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[165])))
	if B0 != B1 {
		goto e2
	}
	B3 = m.Env.PyDict_SetItem(m, c, mS, aq)
	a = m.M
	mT = B3
e3:
	mU = 0
	if mU <= mT {
		goto e4
	}
	k = c
	l = 0
	n = mQ
	o = mU
	p = h
	j = g
	q = aq
	r = i
	goto b
e2:
	B4 = m.Env.PyObject_SetItem(m, c, mS, aq)
	a = m.M
	mT = B4
	goto e3
e4:
	mV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mV {
		goto bj
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mW
	if mW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bj:
	fL = 0
	mX = 595
	dt = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[166])))
	B6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[74])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[167])))
	aM = Fn3615(m, dt+730976, fL, B5, B6, B7, B8)
	a = m.M
	if aM == fL {
		x = mX
		y = g
		z = fL
		goto d
	}
	B9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cb = m.G11
	Cc = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[70])))
	if Ca != Cb {
		goto e5
	}
	Cd = m.Env.PyDict_SetItem(m, c, mY, aM)
	a = m.M
	mZ = Cd
e6:
	m0 = 0
	if m0 <= mZ {
		goto e7
	}
	k = c
	l = 0
	n = mX
	o = m0
	p = h
	j = g
	q = aM
	r = i
	goto b
e5:
	Ce = m.Env.PyObject_SetItem(m, c, mY, aM)
	a = m.M
	mZ = Ce
	goto e6
e7:
	m1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < m1 {
		goto bk
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = m2
	if m2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bk:
	fM = 0
	m3 = 605
	du = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[168])))
	Cg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[74])))
	Ch = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	Ci = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[169])))
	ar = Fn3615(m, du+730992, fM, Cf, Cg, Ch, Ci)
	a = m.M
	if ar == fM {
		x = m3
		y = g
		z = fM
		goto d
	}
	Cj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	Ck = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = fN
	m4 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < m4 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = m4 + 1
e8:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cm = m.G11
	Cn = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[67])))
	if Cl != Cm {
		goto e9
	}
	Co = m.Env.PyDict_SetItem(m, c, m5, ar)
	a = m.M
	m6 = Co
fa:
	m7 = 0
	if m7 <= m6 {
		goto fb
	}
	k = c
	l = 0
	n = m3
	o = m7
	p = h
	j = g
	q = ar
	r = i
	goto b
e9:
	Cp = m.Env.PyObject_SetItem(m, c, m5, ar)
	a = m.M
	m6 = Cp
	goto fa
fb:
	m8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < m8 {
		goto bl
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = m9
	if m9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	fO = 0
	na = 625
	dv = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[171])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[74])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	Ct = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[172])))
	aN = Fn3615(m, dv+731008, fO, Cq, Cr, Cs, Ct)
	a = m.M
	if aN == fO {
		x = na
		y = g
		z = fO
		goto d
	}
	Cu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cw = m.G11
	Cx = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[80])))
	if Cv != Cw {
		goto fc
	}
	Cy = m.Env.PyDict_SetItem(m, c, nb, aN)
	a = m.M
	nc = Cy
fd:
	nd = 0
	if nd <= nc {
		goto fe
	}
	k = c
	l = 0
	n = na
	o = nd
	p = h
	j = g
	q = aN
	r = i
	goto b
fc:
	Cz = m.Env.PyObject_SetItem(m, c, nb, aN)
	a = m.M
	nc = Cz
	goto fd
fe:
	ne = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ne {
		goto bm
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nf
	if nf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bm:
	fP = 0
	ng = 667
	dw = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[173])))
	CB = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	CC = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	CD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[174])))
	aO = Fn3615(m, dw+731024, fP, CA, CB, CC, CD)
	a = m.M
	if aO == fP {
		x = ng
		y = g
		z = fP
		goto d
	}
	CE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CG = m.G11
	CH = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[68])))
	if CF != CG {
		goto ff
	}
	CI = m.Env.PyDict_SetItem(m, c, nh, aO)
	a = m.M
	ni = CI
fg:
	nj = 0
	if nj <= ni {
		goto fh
	}
	k = c
	l = 0
	n = ng
	o = nj
	p = h
	j = g
	q = aO
	r = i
	goto b
ff:
	CJ = m.Env.PyObject_SetItem(m, c, nh, aO)
	a = m.M
	ni = CJ
	goto fg
fh:
	nk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nk {
		goto bn
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nl
	if nl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bn:
	fQ = 0
	nm = 736
	dx = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[175])))
	CL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[74])))
	CM = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	CN = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[176])))
	aP = Fn3615(m, dx+731040, fQ, CK, CL, CM, CN)
	a = m.M
	if aP == fQ {
		x = nm
		y = g
		z = fQ
		goto d
	}
	CO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CQ = m.G11
	CR = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[65])))
	if CP != CQ {
		goto fi
	}
	CS = m.Env.PyDict_SetItem(m, c, nn, aP)
	a = m.M
	no = CS
fj:
	np = 0
	if np <= no {
		goto fk
	}
	k = c
	l = 0
	n = nm
	o = np
	p = h
	j = g
	q = aP
	r = i
	goto b
fi:
	CT = m.Env.PyObject_SetItem(m, c, nn, aP)
	a = m.M
	no = CT
	goto fj
fk:
	nq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nq {
		goto bo
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nr
	if nr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bo:
	fR = 0
	ns = 768
	dy = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[177])))
	CV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[74])))
	CW = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	CX = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[178])))
	aQ = Fn3615(m, dy+731056, fR, CU, CV, CW, CX)
	a = m.M
	if aQ == fR {
		x = ns
		y = g
		z = fR
		goto d
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	CZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C0 = m.G11
	C1 = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[72])))
	if CZ != C0 {
		goto fl
	}
	C2 = m.Env.PyDict_SetItem(m, c, nt, aQ)
	a = m.M
	nu = C2
fm:
	nv = 0
	if nv <= nu {
		goto fn
	}
	k = c
	l = 0
	n = ns
	o = nv
	p = h
	j = g
	q = aQ
	r = i
	goto b
fl:
	C3 = m.Env.PyObject_SetItem(m, c, nt, aQ)
	a = m.M
	nu = C3
	goto fm
fn:
	nw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nw {
		goto bp
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nx
	if nx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bp:
	fS = 0
	ny = 775
	dz = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[179])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[74])))
	C6 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	C7 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[180])))
	aR = Fn3615(m, dz+731072, fS, C4, C5, C6, C7)
	a = m.M
	if aR == fS {
		x = ny
		y = g
		z = fS
		goto d
	}
	C8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	C9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Da = m.G11
	Db = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[81])))
	if C9 != Da {
		goto fo
	}
	Dc = m.Env.PyDict_SetItem(m, c, nz, aR)
	a = m.M
	nA = Dc
fp:
	nB = 0
	if nB <= nA {
		goto fq
	}
	k = c
	l = 0
	n = ny
	o = nB
	p = h
	j = g
	q = aR
	r = i
	goto b
fo:
	Dd = m.Env.PyObject_SetItem(m, c, nz, aR)
	a = m.M
	nA = Dd
	goto fp
fq:
	nC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nC {
		goto bq
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nD
	if nD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	fT = 0
	nE = 789
	dA = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[181])))
	Df = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[74])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[182])))
	as = Fn3615(m, dA+731088, fT, De, Df, Dg, Dh)
	a = m.M
	if as == fT {
		x = nE
		y = g
		z = fT
		goto d
	}
	Di = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	Dj = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = fU
	nF = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nF {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nF + 1
fr:
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dl = m.G11
	Dm = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[184])))
	if Dk != Dl {
		goto fs
	}
	Dn = m.Env.PyDict_SetItem(m, c, nG, as)
	a = m.M
	nH = Dn
ft:
	nI = 0
	if nI <= nH {
		goto fu
	}
	k = c
	l = 0
	n = nE
	o = nI
	p = h
	j = g
	q = as
	r = i
	goto b
fs:
	Do = m.Env.PyObject_SetItem(m, c, nG, as)
	a = m.M
	nH = Do
	goto ft
fu:
	nJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nJ {
		goto br
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nK
	if nK != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
br:
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[63])))
	aS = Fn3619(m, i, Dq, h, c)
	a = m.M
	if aS == 0 {
		eu = 0
		ev = 103
		goto s
	}
	Dr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	Fn3620(m, g, aS)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nL {
		goto bs
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nM
	if nM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	nN = 0
	nO = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[1])))
	Dt = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[63])))
	Du = m.Env.PyDict_SetItem(m, Ds, Dt, aS)
	a = m.M
	if !(nN <= Du) {
		L = c
		N = 0
		O = 103
		P = nN
		Q = h
		R = aS
		S = i
		goto h
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nP {
		goto bt
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nQ
	if nQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bt:
	nR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nR {
		goto bu
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nS
	if nS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	nT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nT {
		goto bv
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nU
	if nU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bv:
	nV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nV {
		goto bw
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nW
	if nW != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bw:
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[63])))
	cJ = Fn3607(m, Dw)
	a = m.M
	if cJ == 0 {
		d = b
		e = 1
		f = 897
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	nX = 0
	nY = 897
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H != 0 {
		goto dK
	}
	nZ = nY
	n0 = cJ
	n1 = nX
	goto ax
dM:
	n6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n6 {
		goto bx
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n7
	if n7 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bx:
	dB = 897
	n8 = 0
	J = Fn3613(m, F)
	a = m.M
	if J == 0 {
		ep = F
		eq = dB
		er = n8
		es = 0
		et = H
		goto t
	}
	fV = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[64])))
	Dx = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[74])))
	Dy = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[185])))
	s = Fn3614(m, J, F, n9, n9, Dx, Dy)
	a = m.M
	if s == 0 {
		ep = F
		eq = dB
		er = n8
		es = J
		et = H
		goto t
	}
	if F == H {
		goto fv
	}
	oa = 0
	Dz = m.G1
	DA = m.Env.PyDict_SetItemString(m, s, Dz+84701, H)
	a = m.M
	if !(oa <= DA) {
		L = F
		N = 0
		O = dB
		P = oa
		Q = J
		R = s
		S = H
		goto h
	}
fv:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ob {
		goto by
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oc
	if oc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
by:
	od = 0
	dC = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[186])))
	DC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[74])))
	DD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	DE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[187])))
	aT = Fn3615(m, dC+731104, od, DB, DC, DD, DE)
	a = m.M
	if aT == 0 {
		sZ = 0
		s0 = od
		goto az
	}
	DF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	DG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	DH = m.G11
	DI = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[74])))
	if DG != DH {
		goto fw
	}
	DJ = m.Env.PyDict_SetItem(m, s, oe, aT)
	a = m.M
	of = DJ
fx:
	og = 0
	if og <= of {
		goto fy
	}
	sZ = og
	s0 = aT
	goto az
fw:
	DK = m.Env.PyObject_SetItem(m, s, oe, aT)
	a = m.M
	of = DK
	goto fx
fy:
	oh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oh {
		goto bz
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oi
	if oi != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	oj = 0
	dD = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[188])))
	DM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[74])))
	DN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	DO = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[189])))
	aU = Fn3615(m, dD+731120, oj, DL, DM, DN, DO)
	a = m.M
	if aU == 0 {
		sX = 0
		sY = oj
		goto aA
	}
	DP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	DQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	DR = m.G11
	DS = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[69])))
	if DQ != DR {
		goto fz
	}
	DT = m.Env.PyDict_SetItem(m, s, ok, aU)
	a = m.M
	ol = DT
fA:
	om = 0
	if om <= ol {
		goto fB
	}
	sX = om
	sY = aU
	goto aA
fz:
	DU = m.Env.PyObject_SetItem(m, s, ok, aU)
	a = m.M
	ol = DU
	goto fA
fB:
	on = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < on {
		goto bA
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oo
	if oo != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bA:
	op = 0
	dE = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[190])))
	DW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[74])))
	DX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	DY = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[191])))
	aV = Fn3615(m, dE+731136, op, DV, DW, DX, DY)
	a = m.M
	if aV == 0 {
		sV = 0
		sW = op
		goto aB
	}
	DZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	D0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D1 = m.G11
	D2 = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[73])))
	if D0 != D1 {
		goto fC
	}
	D3 = m.Env.PyDict_SetItem(m, s, oq, aV)
	a = m.M
	or = D3
fD:
	os = 0
	if os <= or {
		goto fE
	}
	sV = os
	sW = aV
	goto aB
fC:
	D4 = m.Env.PyObject_SetItem(m, s, oq, aV)
	a = m.M
	or = D4
	goto fD
fE:
	ot = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ot {
		goto bB
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ou
	if ou != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bB:
	ov = 0
	dF = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[192])))
	D6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[74])))
	D7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[193])))
	aW = Fn3615(m, dF+731152, ov, D5, D6, D7, D8)
	a = m.M
	if aW == 0 {
		sT = 0
		sU = ov
		goto aC
	}
	D9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Eb = m.G11
	Ec = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[109])))
	if Ea != Eb {
		goto fF
	}
	Ed = m.Env.PyDict_SetItem(m, s, ow, aW)
	a = m.M
	ox = Ed
fG:
	oy = 0
	if oy <= ox {
		goto fH
	}
	sT = oy
	sU = aW
	goto aC
fF:
	Ee = m.Env.PyObject_SetItem(m, s, ow, aW)
	a = m.M
	ox = Ee
	goto fG
fH:
	oz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oz {
		goto bC
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oA
	if oA != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bC:
	oB = 0
	dG = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[194])))
	Eg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[74])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[195])))
	aX = Fn3615(m, dG+731168, oB, Ef, Eg, Eh, Ei)
	a = m.M
	if aX == 0 {
		sR = 0
		sS = oB
		goto aD
	}
	Ej = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Ek = *(*int32)(unsafe.Add(a, uint32(s)+4))
	El = m.G11
	Em = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[196])))
	if Ek != El {
		goto fI
	}
	En = m.Env.PyDict_SetItem(m, s, oC, aX)
	a = m.M
	oD = En
fJ:
	oE = 0
	if oE <= oD {
		goto fK
	}
	sR = oE
	sS = aX
	goto aD
fI:
	Eo = m.Env.PyObject_SetItem(m, s, oC, aX)
	a = m.M
	oD = Eo
	goto fJ
fK:
	oF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oF {
		goto bD
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oG
	if oG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bD:
	Ep = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[196])))
	oH = m.Env.PyObject_GetItem(m, s, Eq)
	a = m.M
	if oH != 0 {
		at = oH
		goto bE
	}
	Er = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[196])))
	oI = Fn3607(m, Es)
	a = m.M
	if oI != 0 {
		at = oI
		goto bE
	}
	oR = 931
fL:
	fW = 0
	L = F
	N = fW
	O = oR
	P = fW
	Q = J
	R = s
	S = fW
	goto h
fM:
	EF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	oS = 0
	oT = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[1])))
	EH = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[64])))
	EI = m.Env.PyDict_SetItem(m, EG, EH, bz)
	a = m.M
	if oS <= EI {
		goto fN
	}
	L = F
	N = 0
	O = dB
	P = oS
	Q = J
	R = s
	S = bz
	goto h
bE:
	Et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Eu = m.G11
	Ev = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[112])))
	if Et != Eu {
		goto fO
	}
	Ew = m.Env.PyDict_SetItem(m, s, oJ, at)
	a = m.M
	oK = Ew
fP:
	oL = 0
	if oK < oL {
		sQ = oL
		goto aE
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ez = m.G11
	EA = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[76])))
	if Ey != Ez {
		goto fQ
	}
	EB = m.Env.PyDict_SetItem(m, s, oM, at)
	a = m.M
	oN = EB
fR:
	oO = 0
	if oN < oO {
		sQ = oO
		goto aE
	}
	oP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < oP {
		goto bF
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = oQ
	if oQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bF:
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[64])))
	bz = Fn3619(m, J, EE, F, s)
	a = m.M
	if bz != 0 {
		goto fM
	}
	oR = dB
	goto fL
fO:
	Ex = m.Env.PyObject_SetItem(m, s, oJ, at)
	a = m.M
	oK = Ex
	goto fP
fQ:
	EC = m.Env.PyObject_SetItem(m, s, oM, at)
	a = m.M
	oN = EC
	goto fR
fN:
	oU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oU {
		goto bG
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oV
	if oV != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bG:
	oW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oW {
		goto bH
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oX
	if oX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bH:
	oY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oY {
		goto bI
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oZ
	if oZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bI:
	o0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < o0 {
		goto bJ
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = o1
	if o1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bJ:
	o2 = 941
	t = 1
	EJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[63])))
	dH = Fn3607(m, EK)
	a = m.M
	if dH == 0 {
		d = b
		e = t
		f = o2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cK = Fn3608(m, dH, b+52, -2147483648)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < o3 {
		goto bK
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = o4
	if o4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bK:
	if cK == 0 {
		d = b
		e = t
		f = o2
		goto a
	}
	fX = 0
	o5 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	EM = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[197])))
	EN = m.Env.PyDict_SetItem(m, EL, EM, cK)
	a = m.M
	if !(fX <= EN) {
		u = cK
		v = 941
		w = fX
		goto c
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < o6 {
		goto bL
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = o7
	if o7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bL:
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[197])))
	aY = Fn3607(m, EP)
	a = m.M
	if aY == 0 {
		d = b
		e = t
		f = 942
		goto a
	}
	EQ = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[109])))
	ER = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(ER)+72))
	if o9 == 0 {
		goto fS
	}
	ES = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, aY, o8)
	a = m.M
	bA = ES
fT:
	if bA != 0 {
		goto fU
	}
	u = aY
	v = 942
	w = fX
	goto c
fS:
	ET = m.Env.PyObject_GetAttr(m, aY, o8)
	a = m.M
	bA = ET
	goto fT
fU:
	pa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pa {
		goto bM
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pb
	if pb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bM:
	fY = 0
	pc = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	EV = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[109])))
	EW = m.Env.PyDict_SetItem(m, EU, EV, bA)
	a = m.M
	if !(fY <= EW) {
		A = b
		B = fY
		C = 942
		D = bA
		goto e
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pd {
		goto bN
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pe
	if pe != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bN:
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[197])))
	aZ = Fn3607(m, EY)
	a = m.M
	if aZ == 0 {
		d = b
		e = t
		f = 943
		goto a
	}
	EZ = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[74])))
	E0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(E0)+72))
	if pg == 0 {
		goto fV
	}
	E1 = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, aZ, pf)
	a = m.M
	bB = E1
fW:
	if bB != 0 {
		goto fX
	}
	A = b
	B = fY
	C = 943
	D = aZ
	goto e
fV:
	E2 = m.Env.PyObject_GetAttr(m, aZ, pf)
	a = m.M
	bB = E2
	goto fW
fX:
	ph = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ph {
		goto bO
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pi
	if pi != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bO:
	fZ = 0
	pj = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	E4 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[74])))
	E5 = m.Env.PyDict_SetItem(m, E3, E4, bB)
	a = m.M
	if !(fZ <= E5) {
		u = bB
		v = 943
		w = fZ
		goto c
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pk {
		goto bP
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pl
	if pl != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bP:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[197])))
	a0 = Fn3607(m, E7)
	a = m.M
	if a0 == 0 {
		d = b
		e = t
		f = 944
		goto a
	}
	E8 = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[79])))
	E9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(E9)+72))
	if pn == 0 {
		goto fY
	}
	Fa = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, a0, pm)
	a = m.M
	bC = Fa
fZ:
	if bC != 0 {
		goto f0
	}
	u = a0
	v = 944
	w = fZ
	goto c
fY:
	Fb = m.Env.PyObject_GetAttr(m, a0, pm)
	a = m.M
	bC = Fb
	goto fZ
f0:
	po = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < po {
		goto bQ
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pp
	if pp != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bQ:
	f0 = 0
	pq = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[1])))
	Fd = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[79])))
	Fe = m.Env.PyDict_SetItem(m, Fc, Fd, bC)
	a = m.M
	if !(f0 <= Fe) {
		A = b
		B = f0
		C = 944
		D = bC
		goto e
	}
	pr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pr {
		goto bR
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ps
	if ps != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bR:
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[197])))
	a1 = Fn3607(m, Fg)
	a = m.M
	if a1 == 0 {
		d = b
		e = t
		f = 945
		goto a
	}
	Fh = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[78])))
	Fi = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(Fi)+72))
	if pu == 0 {
		goto f1
	}
	Fj = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, a1, pt)
	a = m.M
	bD = Fj
f2:
	if bD != 0 {
		goto f3
	}
	A = b
	B = f0
	C = 945
	D = a1
	goto e
f1:
	Fk = m.Env.PyObject_GetAttr(m, a1, pt)
	a = m.M
	bD = Fk
	goto f2
f3:
	pv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pv {
		goto bS
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pw
	if pw != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bS:
	f1 = 0
	px = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[78])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, bD)
	a = m.M
	if !(f1 <= Fn) {
		u = bD
		v = 945
		w = f1
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < py {
		goto bT
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = pz
	if pz != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bT:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[197])))
	a2 = Fn3607(m, Fp)
	a = m.M
	if a2 == 0 {
		d = b
		e = t
		f = 946
		goto a
	}
	Fq = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[142])))
	Fr = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if pB == 0 {
		goto f4
	}
	Fs = m.T0[pB].(func(*base.Module, int32, int32) int32)(m, a2, pA)
	a = m.M
	bE = Fs
f5:
	if bE != 0 {
		goto f6
	}
	u = a2
	v = 946
	w = f1
	goto c
f4:
	Ft = m.Env.PyObject_GetAttr(m, a2, pA)
	a = m.M
	bE = Ft
	goto f5
f6:
	pC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pC {
		goto bU
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pD
	if pD != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bU:
	f2 = 0
	pE = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	Fv = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[142])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, bE)
	a = m.M
	if !(f2 <= Fw) {
		A = b
		B = f2
		C = 946
		D = bE
		goto e
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pF {
		goto bV
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pG
	if pG != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bV:
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[197])))
	a3 = Fn3607(m, Fy)
	a = m.M
	if a3 == 0 {
		d = b
		e = t
		f = 947
		goto a
	}
	Fz = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[66])))
	FA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(FA)+72))
	if pI == 0 {
		goto f7
	}
	FB = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, a3, pH)
	a = m.M
	bF = FB
f8:
	if bF != 0 {
		goto f9
	}
	A = b
	B = f2
	C = 947
	D = a3
	goto e
f7:
	FC = m.Env.PyObject_GetAttr(m, a3, pH)
	a = m.M
	bF = FC
	goto f8
f9:
	pJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pJ {
		goto bW
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pK
	if pK != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bW:
	f3 = 0
	pL = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[1])))
	FE = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[66])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, bF)
	a = m.M
	if !(f3 <= FF) {
		u = bF
		v = 947
		w = f3
		goto c
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pM {
		goto bX
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = pN
	if pN != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bX:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[197])))
	a4 = Fn3607(m, FH)
	a = m.M
	if a4 == 0 {
		d = b
		e = t
		f = 948
		goto a
	}
	FI = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[139])))
	FJ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(FJ)+72))
	if pP == 0 {
		goto ga
	}
	FK = m.T0[pP].(func(*base.Module, int32, int32) int32)(m, a4, pO)
	a = m.M
	bG = FK
gb:
	if bG != 0 {
		goto gc
	}
	u = a4
	v = 948
	w = f3
	goto c
ga:
	FL = m.Env.PyObject_GetAttr(m, a4, pO)
	a = m.M
	bG = FL
	goto gb
gc:
	pQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pQ {
		goto bY
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pR
	if pR != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bY:
	f4 = 0
	pS = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[1])))
	FN = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[139])))
	FO = m.Env.PyDict_SetItem(m, FM, FN, bG)
	a = m.M
	if !(f4 <= FO) {
		A = b
		B = f4
		C = 948
		D = bG
		goto e
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pT {
		goto bZ
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pU
	if pU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bZ:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[197])))
	a5 = Fn3607(m, FQ)
	a = m.M
	if a5 == 0 {
		d = b
		e = t
		f = 949
		goto a
	}
	FR = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[75])))
	FS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(FS)+72))
	if pW == 0 {
		goto gd
	}
	FT = m.T0[pW].(func(*base.Module, int32, int32) int32)(m, a5, pV)
	a = m.M
	bH = FT
ge:
	if bH != 0 {
		goto gf
	}
	A = b
	B = f4
	C = 949
	D = a5
	goto e
gd:
	FU = m.Env.PyObject_GetAttr(m, a5, pV)
	a = m.M
	bH = FU
	goto ge
gf:
	pX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pX {
		goto b0
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pY
	if pY != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b0:
	f5 = 0
	pZ = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[1])))
	FW = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[75])))
	FX = m.Env.PyDict_SetItem(m, FV, FW, bH)
	a = m.M
	if !(f5 <= FX) {
		u = bH
		v = 949
		w = f5
		goto c
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < p0 {
		goto b1
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = p1
	if p1 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
b1:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[197])))
	a6 = Fn3607(m, FZ)
	a = m.M
	if a6 == 0 {
		d = b
		e = t
		f = 950
		goto a
	}
	F0 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[77])))
	F1 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(F1)+72))
	if p3 == 0 {
		goto gg
	}
	F2 = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, a6, p2)
	a = m.M
	bI = F2
gh:
	if bI != 0 {
		goto gi
	}
	u = a6
	v = 950
	w = f5
	goto c
gg:
	F3 = m.Env.PyObject_GetAttr(m, a6, p2)
	a = m.M
	bI = F3
	goto gh
gi:
	p4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p4 {
		goto b2
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p5
	if p5 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b2:
	f6 = 0
	p6 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[1])))
	F5 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[77])))
	F6 = m.Env.PyDict_SetItem(m, F4, F5, bI)
	a = m.M
	if !(f6 <= F6) {
		A = b
		B = f6
		C = 950
		D = bI
		goto e
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < p7 {
		goto b3
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = p8
	if p8 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b3:
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[197])))
	a7 = Fn3607(m, F8)
	a = m.M
	if a7 == 0 {
		d = b
		e = t
		f = 951
		goto a
	}
	F9 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[154])))
	Ga = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(Ga)+72))
	if qa == 0 {
		goto gj
	}
	Gb = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, a7, p9)
	a = m.M
	bJ = Gb
gk:
	if bJ != 0 {
		goto gl
	}
	A = b
	B = f6
	C = 951
	D = a7
	goto e
gj:
	Gc = m.Env.PyObject_GetAttr(m, a7, p9)
	a = m.M
	bJ = Gc
	goto gk
gl:
	qb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qb {
		goto b4
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = qc
	if qc != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b4:
	f7 = 0
	qd = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[1])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[154])))
	Gf = m.Env.PyDict_SetItem(m, Gd, Ge, bJ)
	a = m.M
	if !(f7 <= Gf) {
		u = bJ
		v = 951
		w = f7
		goto c
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qe {
		goto b5
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qf
	if qf != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b5:
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[197])))
	a8 = Fn3607(m, Gh)
	a = m.M
	if a8 == 0 {
		d = b
		e = t
		f = 952
		goto a
	}
	Gi = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[71])))
	Gj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(Gj)+72))
	if qh == 0 {
		goto gm
	}
	Gk = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, a8, qg)
	a = m.M
	bK = Gk
gn:
	if bK != 0 {
		goto gp
	}
	u = a8
	v = 952
	w = f7
	goto c
gm:
	Gl = m.Env.PyObject_GetAttr(m, a8, qg)
	a = m.M
	bK = Gl
	goto gn
gp:
	qi = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < qi {
		goto b6
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = qj
	if qj != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b6:
	f8 = 0
	qk = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[71])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bK)
	a = m.M
	if !(f8 <= Go) {
		A = b
		B = f8
		C = 952
		D = bK
		goto e
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ql {
		goto b7
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qm
	if qm != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b7:
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[197])))
	a9 = Fn3607(m, Gq)
	a = m.M
	if a9 == 0 {
		d = b
		e = t
		f = 953
		goto a
	}
	Gr = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[70])))
	Gs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(Gs)+72))
	if qo == 0 {
		goto gq
	}
	Gt = m.T0[qo].(func(*base.Module, int32, int32) int32)(m, a9, qn)
	a = m.M
	bL = Gt
gr:
	if bL != 0 {
		goto gs
	}
	A = b
	B = f8
	C = 953
	D = a9
	goto e
gq:
	Gu = m.Env.PyObject_GetAttr(m, a9, qn)
	a = m.M
	bL = Gu
	goto gr
gs:
	qp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qp {
		goto b8
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qq
	if qq != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b8:
	f9 = 0
	qr = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[1])))
	Gw = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[70])))
	Gx = m.Env.PyDict_SetItem(m, Gv, Gw, bL)
	a = m.M
	if !(f9 <= Gx) {
		u = bL
		v = 953
		w = f9
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qs {
		goto b9
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qt
	if qt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b9:
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[197])))
	ba = Fn3607(m, Gz)
	a = m.M
	if ba == 0 {
		d = b
		e = t
		f = 954
		goto a
	}
	GA = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[67])))
	GB = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(GB)+72))
	if qv == 0 {
		goto gt
	}
	GC = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, ba, qu)
	a = m.M
	bM = GC
gu:
	if bM != 0 {
		goto gv
	}
	u = ba
	v = 954
	w = f9
	goto c
gt:
	GD = m.Env.PyObject_GetAttr(m, ba, qu)
	a = m.M
	bM = GD
	goto gu
gv:
	qw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qw {
		goto ca
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qx
	if qx != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ca:
	ga = 0
	qy = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[1])))
	GF = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[67])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, bM)
	a = m.M
	if !(ga <= GG) {
		A = b
		B = ga
		C = 954
		D = bM
		goto e
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qz {
		goto cb
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qA
	if qA != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cb:
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[197])))
	bb = Fn3607(m, GI)
	a = m.M
	if bb == 0 {
		d = b
		e = t
		f = 955
		goto a
	}
	GJ = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[80])))
	GK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(GK)+72))
	if qC == 0 {
		goto gw
	}
	GL = m.T0[qC].(func(*base.Module, int32, int32) int32)(m, bb, qB)
	a = m.M
	bN = GL
gx:
	if bN != 0 {
		goto gy
	}
	A = b
	B = ga
	C = 955
	D = bb
	goto e
gw:
	GM = m.Env.PyObject_GetAttr(m, bb, qB)
	a = m.M
	bN = GM
	goto gx
gy:
	qD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qD {
		goto cc
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qE
	if qE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cc:
	gb = 0
	qF = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[80])))
	GP = m.Env.PyDict_SetItem(m, GN, GO, bN)
	a = m.M
	if !(gb <= GP) {
		u = bN
		v = 955
		w = gb
		goto c
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qG {
		goto cd
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qH
	if qH != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cd:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[197])))
	bc = Fn3607(m, GR)
	a = m.M
	if bc == 0 {
		d = b
		e = t
		f = 956
		goto a
	}
	GS = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[68])))
	GT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if qJ == 0 {
		goto gz
	}
	GU = m.T0[qJ].(func(*base.Module, int32, int32) int32)(m, bc, qI)
	a = m.M
	bO = GU
gA:
	if bO != 0 {
		goto gB
	}
	u = bc
	v = 956
	w = gb
	goto c
gz:
	GV = m.Env.PyObject_GetAttr(m, bc, qI)
	a = m.M
	bO = GV
	goto gA
gB:
	qK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < qK {
		goto ce
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = qL
	if qL != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ce:
	gc = 0
	qM = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	GX = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[68])))
	GY = m.Env.PyDict_SetItem(m, GW, GX, bO)
	a = m.M
	if !(gc <= GY) {
		A = b
		B = gc
		C = 956
		D = bO
		goto e
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qN {
		goto cf
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qO
	if qO != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cf:
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[197])))
	bd = Fn3607(m, G4)
	a = m.M
	if bd == 0 {
		d = b
		e = t
		f = 957
		goto a
	}
	G9 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[165])))
	Ha = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(Ha)+72))
	if qQ == 0 {
		goto gC
	}
	Hb = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, bd, qP)
	a = m.M
	bP = Hb
gD:
	if bP != 0 {
		goto gE
	}
	A = b
	B = gc
	C = 957
	D = bd
	goto e
gC:
	Hc = m.Env.PyObject_GetAttr(m, bd, qP)
	a = m.M
	bP = Hc
	goto gD
gE:
	qR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qR {
		goto cg
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qS
	if qS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cg:
	gd = 0
	qT = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[1])))
	He = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[165])))
	Hf = m.Env.PyDict_SetItem(m, Hd, He, bP)
	a = m.M
	if !(gd <= Hf) {
		u = bP
		v = 957
		w = gd
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qU {
		goto ch
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qV
	if qV != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ch:
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[197])))
	be = Fn3607(m, Hh)
	a = m.M
	if be == 0 {
		d = b
		e = t
		f = 958
		goto a
	}
	Hi = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[65])))
	Hj = *(*int32)(unsafe.Add(a, uint32(be)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(Hj)+72))
	if qX == 0 {
		goto gF
	}
	Hk = m.T0[qX].(func(*base.Module, int32, int32) int32)(m, be, qW)
	a = m.M
	bQ = Hk
gG:
	if bQ != 0 {
		goto gH
	}
	u = be
	v = 958
	w = gd
	goto c
gF:
	Hl = m.Env.PyObject_GetAttr(m, be, qW)
	a = m.M
	bQ = Hl
	goto gG
gH:
	qY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qY {
		goto ci
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qZ
	if qZ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ci:
	ge = 0
	q0 = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[1])))
	Hn = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[65])))
	Ho = m.Env.PyDict_SetItem(m, Hm, Hn, bQ)
	a = m.M
	if !(ge <= Ho) {
		A = b
		B = ge
		C = 958
		D = bQ
		goto e
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < q1 {
		goto cj
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = q2
	if q2 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cj:
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[197])))
	bf = Fn3607(m, Hq)
	a = m.M
	if bf == 0 {
		d = b
		e = t
		f = 959
		goto a
	}
	Hr = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[184])))
	Hs = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if q4 == 0 {
		goto gI
	}
	Ht = m.T0[q4].(func(*base.Module, int32, int32) int32)(m, bf, q3)
	a = m.M
	bR = Ht
gJ:
	if bR != 0 {
		goto gK
	}
	A = b
	B = ge
	C = 959
	D = bf
	goto e
gI:
	Hu = m.Env.PyObject_GetAttr(m, bf, q3)
	a = m.M
	bR = Hu
	goto gJ
gK:
	q5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q5 {
		goto ck
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = q6
	if q6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ck:
	gf = 0
	q7 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	Hw = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[184])))
	Hx = m.Env.PyDict_SetItem(m, Hv, Hw, bR)
	a = m.M
	if !(gf <= Hx) {
		u = bR
		v = 959
		w = gf
		goto c
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < q8 {
		goto cl
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = q9
	if q9 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cl:
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[197])))
	bg = Fn3607(m, Hz)
	a = m.M
	if bg == 0 {
		d = b
		e = t
		f = 960
		goto a
	}
	HA = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[72])))
	HB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(HB)+72))
	if rb == 0 {
		goto gL
	}
	HC = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, bg, ra)
	a = m.M
	bS = HC
gM:
	if bS != 0 {
		goto gN
	}
	u = bg
	v = 960
	w = gf
	goto c
gL:
	HD = m.Env.PyObject_GetAttr(m, bg, ra)
	a = m.M
	bS = HD
	goto gM
gN:
	rc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rc {
		goto cm
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = rd
	if rd != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cm:
	gg = 0
	re = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[1])))
	HF = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[72])))
	HG = m.Env.PyDict_SetItem(m, HE, HF, bS)
	a = m.M
	if !(gg <= HG) {
		A = b
		B = gg
		C = 960
		D = bS
		goto e
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rf {
		goto cn
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rg
	if rg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cn:
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[197])))
	bh = Fn3607(m, HI)
	a = m.M
	if bh == 0 {
		d = b
		e = t
		f = 961
		goto a
	}
	HJ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[81])))
	HK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(HK)+72))
	if ri == 0 {
		goto gO
	}
	HL = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, bh, rh)
	a = m.M
	bT = HL
gP:
	if bT != 0 {
		goto gQ
	}
	A = b
	B = gg
	C = 961
	D = bh
	goto e
gO:
	HM = m.Env.PyObject_GetAttr(m, bh, rh)
	a = m.M
	bT = HM
	goto gP
gQ:
	rj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rj {
		goto co
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rk
	if rk != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
co:
	gh = 0
	rl = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[1])))
	HO = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[81])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, bT)
	a = m.M
	if !(gh <= HP) {
		u = bT
		v = 961
		w = gh
		goto c
	}
	rm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rm {
		goto cp
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rn
	if rn != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cp:
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[197])))
	bi = Fn3607(m, HR)
	a = m.M
	if bi == 0 {
		d = b
		e = t
		f = 962
		goto a
	}
	HS = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[112])))
	HT = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(HT)+72))
	if rp == 0 {
		goto gR
	}
	HU = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, bi, ro)
	a = m.M
	bU = HU
gS:
	if bU != 0 {
		goto gT
	}
	u = bi
	v = 962
	w = gh
	goto c
gR:
	HV = m.Env.PyObject_GetAttr(m, bi, ro)
	a = m.M
	bU = HV
	goto gS
gT:
	rq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rq {
		goto cq
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rr
	if rr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cq:
	gi = 0
	rs = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[1])))
	HX = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[112])))
	HY = m.Env.PyDict_SetItem(m, HW, HX, bU)
	a = m.M
	if !(gi <= HY) {
		A = b
		B = gi
		C = 962
		D = bU
		goto e
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rt {
		goto cr
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ru
	if ru != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cr:
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[197])))
	bj = Fn3607(m, H0)
	a = m.M
	if bj == 0 {
		d = b
		e = t
		f = 963
		goto a
	}
	H1 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[76])))
	H2 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(H2)+72))
	if rw == 0 {
		goto gU
	}
	H3 = m.T0[rw].(func(*base.Module, int32, int32) int32)(m, bj, rv)
	a = m.M
	bV = H3
gV:
	if bV != 0 {
		goto gW
	}
	A = b
	B = gi
	C = 963
	D = bj
	goto e
gU:
	H4 = m.Env.PyObject_GetAttr(m, bj, rv)
	a = m.M
	bV = H4
	goto gV
gW:
	rx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rx {
		goto cs
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ry
	if ry != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cs:
	gj = 0
	rz = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[1])))
	H6 = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[76])))
	H7 = m.Env.PyDict_SetItem(m, H5, H6, bV)
	a = m.M
	if !(gj <= H7) {
		u = bV
		v = 963
		w = gj
		goto c
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rA {
		goto ct
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rB
	if rB != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ct:
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[197])))
	bk = Fn3607(m, H9)
	a = m.M
	if bk == 0 {
		d = b
		e = t
		f = 964
		goto a
	}
	Ia = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[69])))
	Ib = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	rD = *(*int32)(unsafe.Add(a, uint32(Ib)+72))
	if rD == 0 {
		goto gX
	}
	Ic = m.T0[rD].(func(*base.Module, int32, int32) int32)(m, bk, rC)
	a = m.M
	bW = Ic
gY:
	if bW != 0 {
		goto gZ
	}
	u = bk
	v = 964
	w = gj
	goto c
gX:
	Id = m.Env.PyObject_GetAttr(m, bk, rC)
	a = m.M
	bW = Id
	goto gY
gZ:
	rE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rE {
		goto cu
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rF
	if rF != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cu:
	gk = 0
	rG = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[69])))
	Ig = m.Env.PyDict_SetItem(m, Ie, If, bW)
	a = m.M
	if !(gk <= Ig) {
		A = b
		B = gk
		C = 964
		D = bW
		goto e
	}
	rH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rH {
		goto cv
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rI
	if rI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cv:
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[197])))
	bl = Fn3607(m, Ii)
	a = m.M
	if bl == 0 {
		d = b
		e = t
		f = 965
		goto a
	}
	Ij = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[73])))
	Ik = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if rK == 0 {
		goto g0
	}
	Il = m.T0[rK].(func(*base.Module, int32, int32) int32)(m, bl, rJ)
	a = m.M
	bX = Il
g1:
	if bX != 0 {
		goto g2
	}
	A = b
	B = gk
	C = 965
	D = bl
	goto e
g0:
	Im = m.Env.PyObject_GetAttr(m, bl, rJ)
	a = m.M
	bX = Im
	goto g1
g2:
	rL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < rL {
		goto cw
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = rM
	if rM != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cw:
	rN = 0
	rO = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[1])))
	Io = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[73])))
	Ip = m.Env.PyDict_SetItem(m, In, Io, bX)
	a = m.M
	if !(rN <= Ip) {
		u = bX
		v = 965
		w = rN
		goto c
	}
	rP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rP {
		goto cx
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rQ
	if rQ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cx:
	rR = 0
	dI = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[198])))
	Ir = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[74])))
	Is = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[199])))
	bY = Fn3615(m, dI+731184, rR, Iq, Ir, Is, It)
	a = m.M
	if bY == 0 {
		d = b
		e = t
		f = 971
		goto a
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	rS = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	Iw = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[198])))
	Ix = m.Env.PyDict_SetItem(m, Iv, Iw, bY)
	a = m.M
	if !(0 <= Ix) {
		u = bY
		v = 971
		w = rR
		goto c
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rT {
		goto cy
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rU
	if rU != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cy:
	dJ = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[200])))
	Iz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[74])))
	IA = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	IB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[201])))
	bm = Fn3615(m, dJ+731200, 0, Iy, Iz, IA, IB)
	a = m.M
	if bm == 0 {
		d = b
		e = t
		f = 988
		goto a
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	ID = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(bm)+64)) = gl
	rV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < rV {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = rV + 1
g3:
	gm = 0
	rW = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	IF = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[200])))
	IG = m.Env.PyDict_SetItem(m, IE, IF, bm)
	a = m.M
	if !(gm <= IG) {
		u = bm
		v = 988
		w = gm
		goto c
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < rX {
		goto cz
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = rY
	if rY != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cz:
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[61])))
	cL = Fn3607(m, II)
	a = m.M
	if cL == 0 {
		d = b
		e = t
		f = 1012
		goto a
	}
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[203])))
	rZ = m.Env.PyObject_HasAttrWithError(m, cL, IK)
	a = m.M
	if rZ == -1 {
		u = cL
		v = 1012
		w = gm
		goto c
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < r0 {
		goto cA
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = r1
	if r1 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cA:
	if rZ == 0 {
		goto u
	}
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[61])))
	bn = Fn3607(m, IM)
	a = m.M
	if bn != 0 {
		goto g4
	}
	d = b
	e = t
	f = 1013
	goto a
g5:
	sN = 0
	gA = gp
	gB = 1013
	gC = sN
	gD = bZ
	gE = sN
	gF = au
	goto C
u:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av != 0 {
		goto g6
	}
	d = b
	e = t
	f = 1020
	goto a
g4:
	IN = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[204])))
	IO = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(IO)+72))
	if r3 == 0 {
		goto g7
	}
	IP = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, bn, r2)
	a = m.M
	au = IP
g8:
	if au != 0 {
		goto g9
	}
	s5 = 0
	s6 = 1013
	s7 = bn
	goto dG
g7:
	IQ = m.Env.PyObject_GetAttr(m, bn, r2)
	a = m.M
	au = IQ
	goto g8
g9:
	r4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < r4 {
		goto cB
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = r5
	if r5 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cB:
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[197])))
	bo = Fn3607(m, IS)
	a = m.M
	if bo == 0 {
		ae = 1013
		af = 0
		ag = au
		goto i
	}
	IT = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[109])))
	IU = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(IU)+72))
	if r7 == 0 {
		goto ha
	}
	IV = m.T0[r7].(func(*base.Module, int32, int32) int32)(m, bo, r6)
	a = m.M
	bZ = IV
hb:
	if bZ != 0 {
		goto hc
	}
	gn = 0
	cO = gn
	cP = 1013
	cQ = gn
	cR = bo
	cS = gn
	cT = au
	goto x
ha:
	IW = m.Env.PyObject_GetAttr(m, bo, r6)
	a = m.M
	bZ = IW
	goto hb
hc:
	r8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < r8 {
		goto cC
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = r9
	if r9 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	IX = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[205])))
	if b0 == gp {
		goto g5
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sa {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = sa + 1
hd:
	en = m.Env.PyObject_Vectorcall(m, au, b+52, int32(-2147483648), b0)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sb {
		goto cD
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sc
	if sc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cD:
	sd = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sd {
		goto cE
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = se
	if se != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cE:
	sf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < sf {
		goto cF
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sg
	if sg != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cF:
	if en == 0 {
		d = b
		e = t
		f = 1013
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sh {
		goto u
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = si
	if si != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	goto u
g6:
	sj = 0
	sk = 1020
	sl = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[206])))
	IZ = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[207])))
	I0 = m.Env.PyDict_SetItem(m, av, IY, IZ)
	a = m.M
	if I0 < sj {
		u = av
		v = sk
		w = sj
		goto c
	}
	gq = 0
	dK = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[208])))
	I2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[74])))
	I3 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[209])))
	bp = Fn3615(m, dK+731216, gq, I1, I2, I3, I4)
	a = m.M
	if bp == gq {
		u = av
		v = sk
		w = gq
		goto c
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = av
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dL + 1
	if dL == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dL
	if dL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	sm = 0
	sn = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[1])))
	I7 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[208])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, bp)
	a = m.M
	if !(sm <= I8) {
		ae = 1020
		af = sm
		ag = bp
		goto i
	}
	so = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < so {
		goto cG
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sp
	if sp != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cG:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		d = b
		e = t
		f = 1047
		goto a
	}
	sq = 0
	gr = 1047
	sr = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[206])))
	Ja = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[207])))
	Jb = m.Env.PyDict_SetItem(m, Z, I9, Ja)
	a = m.M
	if Jb < sq {
		ae = gr
		af = sq
		ag = Z
		goto i
	}
	ss = 0
	st = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[210])))
	Jd = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[211])))
	Je = m.Env.PyDict_SetItem(m, Z, Jc, Jd)
	a = m.M
	if Je < ss {
		ae = gr
		af = ss
		ag = Z
		goto i
	}
	gs = 0
	dM = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[212])))
	Jg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
	Jh = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	Ji = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[213])))
	aw = Fn3615(m, dM+731232, gs, Jf, Jg, Jh, Ji)
	a = m.M
	if aw == gs {
		ae = gr
		af = gs
		ag = Z
		goto i
	}
	Jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	Jk = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(aw)+64)) = gt
	su = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < su {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = su + 1
he:
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = Z
	dN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN + 1
	if dN == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	if dN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	sv = 0
	sw = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	Jm = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[212])))
	Jn = m.Env.PyDict_SetItem(m, Jl, Jm, aw)
	a = m.M
	if !(sv <= Jn) {
		u = aw
		v = 1047
		w = sv
		goto c
	}
	sx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sx {
		goto cH
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sy
	if sy != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cH:
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[12])))
	cM = Fn3607(m, Jp)
	a = m.M
	if cM == 0 {
		d = b
		e = t
		f = 1086
		goto a
	}
	sz = 0
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[13])))
	sA = Fn3621(m, cM, Jr)
	a = m.M
	if !(sz <= sA) {
		u = cM
		v = 1086
		w = sz
		goto c
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < sB {
		goto cI
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = sC
	if sC != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cI:
	if sA == 0 {
		goto K
	}
	gu = 1087
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[212])))
	dO = Fn3607(m, Jt)
	a = m.M
	if dO == 0 {
		d = b
		e = t
		f = gu
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	dP = Fn3608(m, dO, b+52, -2147483648)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sD {
		goto cJ
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = sE
	if sE != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cJ:
	if dP == 0 {
		d = b
		e = t
		f = gu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	eo = Fn3608(m, Jv, b+52, -2147483647)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < sF {
		goto cK
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = sG
	if sG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cK:
	if eo == 0 {
		d = b
		e = t
		f = gu
		goto a
	}
	sH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sH {
		goto K
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sI
	if sI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
K:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		goto f
	}
	sJ = 0
	sK = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	Jx = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[215])))
	Jy = m.Env.PyDict_SetItem(m, Jw, Jx, cN)
	a = m.M
	if !(sJ <= Jy) {
		u = cN
		v = 1
		w = sJ
		goto c
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < sL {
		aA = b
		goto k
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = sM
	if sM != 0 {
		aA = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	aA = b
	goto k
cP:
	JG = m.Env.PyErr_Occurred(m)
	a = m.M
	if JG != 0 {
		aA = d
		goto k
	}
	JH = m.G1
	JI = m.G3
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	m.Env.PyErr_SetString(m, JJ, JH+41875)
	a = m.M
	aA = d
	goto k
cR:
	tD = 0
	goto cS
}
func Fn9628(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, zs, b, zt, kE, zu, zv, zw, kF, kG, cB, K, kH, kI, kJ, kK int32
	var kL, kM, ea, zx, zy, zz, zA, eb, kN, ec, kO, zB, ed, zC, kP, ee int32
	var zD, kQ, ef, kR, kS, eg, kT, kU, eh, u, aN, kV, kW, ei, zE, zF int32
	var aH, cC, at, zG, zH, kX, kY, zI, kZ, k0, ej, aO, zJ, zK, ek, cD int32
	var el, em, cE, cF, en, eo, cG, ep, zL, zM, k1, k2, cH, zN, cI, k3 int32
	var k4, zO, k5, k6, eq, cJ, k7, zP, k8, k9, er, la, lb, lc, ld, le int32
	var es, et, zQ, zR, zS, lf, eu, zT, lg, zU, lh, au, zV, li, zW, lj int32
	var zX, lk, zY, ll, zZ, lm, z0, ln, ev, z1, z2, lo, aP, lp, lq, lr int32
	var ls, z3, z4, lt, z5, z6, ew, lu, z7, lv, z8, z9, Aa, lw, ex, Ab int32
	var Ac, Ad, Ae, ey, Af, Ag, lx, ly, Ah, Ai, lz, Aj, lA, Ak, lB, Al int32
	var lC, Am, lD, An, lE, Ao, lF, Ap, lG, Aq, lH, Ar, lI, As, lJ, At int32
	var v, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, AG, ez, lK int32
	var w, lL, AH, AI, AJ, eA, lM, lN, cK, AK, AL, cL, lO, lP, AM, AN int32
	var AO, eB, lQ, lR, cM, AP, AQ, cN, lS, lT, AR, AS, AT, eC, lU, lV int32
	var cO, AU, AV, cP, lW, lX, AW, AX, AY, eD, lY, lZ, cQ, AZ, A0, cR int32
	var l1, l2, A1, A2, A3, eE, l3, l4, cS, A4, A5, cT, l5, l6, A6, A7 int32
	var A8, eF, l7, l8, cU, A9, Ba, cV, l9, eG, ma, Bb, Bc, Bd, eH, mb int32
	var mc, eI, md, Be, t, Bf, cW, eJ, Bg, Bh, eK, me, Bi, Bj, Bk, eL int32
	var mf, mg, eM, mh, mi, cX, Bl, Bm, cY, mj, mk, Bn, Bo, Bp, eN, ml int32
	var mm, cZ, Bq, Br, c0, mn, mo, Bs, Bt, Bu, eO, mp, mq, c1, Bv, Bw int32
	var c2, mr, ms, Bx, By, Bz, eP, mt, mu, c3, BA, BB, c4, mv, mw, BC int32
	var BD, BE, eQ, mx, my, c5, BF, BG, c6, mz, eR, mA, BH, BI, BJ, eS int32
	var mB, mC, mD, BK, BL, aQ, BM, mE, BN, mF, BO, BP, eT, eU, mG, eV int32
	var mH, mI, mJ, mK, BQ, BR, BS, BT, eW, mL, mM, mN, BU, BV, aR, BW int32
	var mO, BX, mP, BY, BZ, eX, eY, mQ, mR, eZ, B0, B1, aS, c7, c8, B2 int32
	var mS, B3, mT, B4, B5, e0, e1, mU, mV, e2, B6, B7, mW, e3, mX, mY int32
	var mZ, e4, m0, m1, e5, B8, B9, aT, Ca, m2, Cb, m3, Cc, Cd, e6, e7 int32
	var m4, m5, e8, Ce, Cf, m6, aU, m7, e9, m8, m9, fa, na, nb, nc, nd int32
	var Cg, Ch, Ci, Cj, fb, ne, nf, fc, Ck, Cl, fd, ng, Cm, Cn, nh, fe int32
	var ni, nj, ff, Co, Cp, nk, Cq, Cr, aV, Cs, nl, Ct, nm, Cu, Cv, fg int32
	var fh, nn, no, np, nq, Cw, Cx, nr, fi, ns, nt, nu, fj, nv, nw, nx int32
	var ny, Cy, Cz, CA, CB, fk, nz, nA, CC, CD, fl, nB, nC, CE, CF, CG int32
	var fm, nD, nE, nF, CH, CI, fn, CJ, CK, nG, fo, nH, nI, fp, CL, CM int32
	var nJ, CN, CO, aW, nK, c9, nL, CP, nM, CQ, nN, CR, CS, fq, fr, nO int32
	var nP, nQ, fs, CT, CU, nR, ft, nS, nT, nU, fu, nV, nW, fv, nX, CV int32
	var CW, CX, CY, fw, nY, nZ, n0, fx, CZ, C0, C1, C2, n1, fy, C3, C4 int32
	var C5, C6, n2, C7, C8, fz, fA, C9, Da, Db, fB, n3, n4, n5, n6, D int32
	var n7, Dc, Dd, De, fC, n8, n9, da, aX, Df, Dg, Dh, Di, fD, oa, Dj int32
	var ob, Dk, Dl, Dm, Dn, fE, oc, od, db, aY, Do, Dp, Dq, Dr, fF, oe int32
	var Ds, of, Dt, Du, Dv, Dw, fG, og, oh, dc, aZ, Dx, Dy, Dz, DA, fH int32
	var oi, DB, oj, DC, DD, DE, DF, fI, ok, ol, dd, de, DG, om, DH, DI int32
	var a0, DJ, DK, on, oo, op, DL, DM, oq, or, a1, a2, DN, DO, DP, DQ int32
	var aI, DR, DS, DT, DU, DV, DW, os, ot, ou, fJ, fK, DX, DY, DZ, ov int32
	var D0, D1, ow, ox, fL, oy, oz, df, a3, D2, D3, D4, D5, fM, D6, fN int32
	var D7, D8, D9, oA, oB, Ea, Eb, oC, oD, fO, oE, oF, dg, a4, Ec, Ed int32
	var Ee, Ef, fP, Eg, fQ, Eh, Ei, Ej, oG, oH, Ek, El, oI, oJ, fR, oK int32
	var oL, oM, oN, Em, En, Eo, Ep, fS, Eq, oO, r, oP, Er, Es, Et, Eu int32
	var fT, oQ, oR, fU, oS, oT, dh, a5, Ev, Ew, Ex, Ey, fV, oU, Ez, oV int32
	var EA, EB, EC, ED, fW, oW, oX, di, a6, EE, EF, EG, EH, fX, oY, EI int32
	var EJ, oZ, fY, o0, EK, o1, o2, EL, EM, EN, fZ, o3, o4, f0, o5, EO int32
	var EP, EQ, ER, a7, f1, ES, ET, EU, EV, f2, o6, EW, o7, EX, EY, EZ int32
	var E0, f3, o8, o9, dj, a8, E1, E2, E3, E4, f4, pa, E5, pb, E6, E7 int32
	var E8, E9, f5, pc, pd, dk, a9, Fa, Fb, Fc, Fd, f6, pe, Fe, pf, Ff int32
	var Fg, Fh, Fi, f7, pg, ph, dl, ba, Fj, Fk, Fl, Fm, f8, pi, Fn, pj int32
	var Fo, Fp, Fq, Fr, f9, pk, pl, dm, bb, Fs, Ft, Fu, Fv, ga, pm, Fw int32
	var gb, pn, Fx, Fy, Fz, FA, gc, po, pp, pq, FB, FC, bc, FD, pr, FE int32
	var ps, FF, FG, G, gd, pt, pu, ge, FH, FI, bd, FJ, pv, FK, pw, FL int32
	var FM, gf, gg, px, py, gh, FN, FO, be, FP, pz, FQ, pA, FR, FS, E int32
	var gi, pB, pC, gj, gk, bf, av, FT, pD, pE, pF, FU, FV, FW, gl, pG int32
	var pH, gm, FX, FY, pI, pJ, gn, FZ, F0, L, F1, pK, F2, pL, F3, F4 int32
	var gp, pM, pN, p, F5, F6, s, gq, pO, pP, gr, pQ, pR, F7, F8, F9 int32
	var Ga, pS, pT, pU, dn, pV, gs, gt, Gb, Gc, N, pW, pX, Gd, pY, Ge int32
	var pZ, Gf, Gg, gu, p0, p1, Gh, Gi, O, Gj, p2, Gk, p3, Gl, Gm, gv int32
	var p4, p5, p6, Gn, Go, p7, gw, p8, p9, gx, qa, qb, Gp, Gq, do, qc int32
	var qd, qe, Gr, Gs, Gt, Gu, gy, qf, qg, dp, bg, Gv, Gw, Gx, Gy, gz int32
	var qh, Gz, qi, GA, GB, GC, GD, gA, qj, qk, ql, bh, GE, GF, bi, GG int32
	var qm, GH, qn, GI, GJ, gB, gC, qo, qp, qq, GK, GL, bj, GM, qr, GN int32
	var qs, GO, GP, gD, gE, qt, qu, gF, GQ, GR, qv, gG, qw, qx, gH, qy int32
	var qz, qA, GS, GT, bk, GU, qB, GV, qC, GW, GX, gI, gJ, qD, qE, gK int32
	var GY, GZ, qF, gL, qG, qH, gM, qI, qJ, qK, Ha, Hb, qL, Hc, Hd, gN int32
	var qM, qN, dq, He, Hf, Hg, Hh, gO, Hi, Hj, Hk, Hl, Hm, dr, Hn, Ho int32
	var Hp, Hq, qO, Hr, Hs, Ht, Hu, gP, Hv, Hw, Hx, Hy, Hz, bl, gQ, HA int32
	var HB, HC, HD, gR, qP, HE, qQ, HF, HG, HH, HI, gS, qR, qS, ds, bm int32
	var HJ, HK, HL, HM, gT, qT, HN, qU, HO, HP, HQ, HR, gU, qV, qW, dt int32
	var bn, HS, HT, HU, HV, gV, qX, HW, qY, HX, HY, HZ, H0, gW, qZ, q0 int32
	var gX, q1, H1, H2, H3, H4, bo, gY, H5, H6, H7, H8, gZ, q2, H9, q3 int32
	var Ia, Ib, Ic, Id, g0, q4, q5, du, bp, Ie, If, Ig, Ih, g1, q6, Ii int32
	var q7, Ij, Ik, Il, Im, g2, q8, q9, dv, bq, In, Io, Ip, Iq, g3, ra int32
	var Ir, rb, Is, It, Iu, Iv, g4, rc, rd, dw, br, Iw, Ix, Iy, Iz, g5 int32
	var re, IA, IB, rf, g6, rg, IC, rh, ri, ID, IE, IF, g7, rj, rk, dx int32
	var bs, IG, IH, II, IJ, g8, rl, IK, IL, rm, g9, rn, IM, ro, rp, IN int32
	var IO, IP, ha, rq, rr, dy, bt, IQ, IR, IS, IT, hb, rs, IU, IV, dz int32
	var IW, IX, rt, IY, IZ, hc, hd, I0, I1, he, dA, ru, I2, I3, I4, hf int32
	var rv, rw, dB, dC, I5, rx, I6, I7, bu, I8, I9, Ja, ry, Jb, Jc, Jd int32
	var Je, rz, rA, hg, Jf, Jg, Jh, rB, Ji, Jj, Jk, Jl, rC, rD, hh, bv int32
	var Jm, Jn, Jo, Jp, hi, Jq, Jr, Js, hj, rE, hk, Jt, Ju, Jv, rF, rG int32
	var Jw, Jx, rH, rI, hl, rJ, rK, dD, bw, Jy, Jz, JA, JB, hm, JC, JD int32
	var dE, JE, JF, rL, aw, ax, JG, JH, bx, JI, rM, JJ, rN, JK, JL, ay int32
	var hn, rO, rP, rQ, JM, JN, rR, rS, rT, JO, JP, JQ, ho, JR, JS, by int32
	var JT, rU, JU, rV, JV, JW, hp, hq, rW, rX, dF, JX, JY, hr, JZ, J0 int32
	var J1, rY, J2, J3, rZ, hs, ht, r0, r1, dG, bz, J4, J5, J6, J7, hu int32
	var J8, hv, J9, Ka, Kb, r2, r3, Kc, Kd, r4, r5, hw, r6, r7, dH, bA int32
	var Ke, Kf, Kg, Kh, hx, Ki, hy, Kj, Kk, Kl, r8, r9, Km, Kn, sa, sb int32
	var hz, sc, sd, se, sf, Ko, Kp, Kq, Kr, hA, Ks, sg, sh, si, Kt, Ku int32
	var Kv, Kw, hB, sj, sk, sl, hC, sm, sn, hD, dI, Kx, so, Ky, Kz, sp int32
	var hE, bB, KA, KB, KC, KD, hF, KE, KF, KG, hG, sq, hH, KH, KI, KJ int32
	var sr, ss, KK, KL, st, su, hI, sv, sw, dJ, bC, KM, KN, KO, KP, hJ int32
	var KQ, hK, KR, KS, KT, sx, sy, KU, KV, sz, sA, hL, sB, sC, dK, bD int32
	var KW, KX, KY, KZ, hM, K0, hN, K1, K2, K3, sD, sE, K4, K5, sF, sG int32
	var hO, sH, sI, dL, bE, K6, K7, K8, K9, hP, La, hQ, Lb, Lc, Ld, sJ int32
	var sK, Le, Lf, sL, sM, hR, sN, sO, dM, bF, Lg, Lh, Li, Lj, hS, Lk int32
	var hT, Ll, Lm, Ln, sP, sQ, Lo, Lp, sR, sS, hU, sT, sU, dN, bG, Lq int32
	var Lr, Ls, Lt, hV, Lu, hW, Lv, Lw, Lx, sV, sW, Ly, Lz, sX, sY, hX int32
	var sZ, s0, dO, bH, LA, LB, LC, LD, hY, LE, hZ, LF, LG, LH, s1, s2 int32
	var LI, LJ, s3, s4, h0, s5, s6, s7, s8, LK, LL, LM, LN, h1, LO, s9 int32
	var dP, ta, LP, LQ, LR, LS, h2, tb, tc, h3, td, te, tf, h4, h5, LT int32
	var LU, LV, LW, LX, h6, LY, LZ, L0, L3, h7, bI, L4, L6, Ma, Mb, h8 int32
	var Mc, Md, tg, h9, th, Me, ti, ia, tj, ib, tk, tl, ic, tm, Mf, Mg int32
	var Mh, Mi, id, tn, to, ie, Mj, Mk, bJ, Ml, tp, Mm, tq, Mn, Mo, ig int32
	var tr, ih, ts, tt, tu, Mp, Mq, Mr, tv, ii, tw, tx, ty, Ms, Mt, bK int32
	var Mu, tz, Mv, tA, Mw, Mx, ij, ik, tB, tC, il, My, Mz, MA, tD, im int32
	var tE, tF, in, MB, MC, io, tG, tH, MD, ME, MF, ip, tI, tJ, tK, MG int32
	var MH, iq, tL, tM, MI, MJ, tN, ir, tO, tP, MK, ML, bL, tQ, is, tR int32
	var MM, MN, MO, it, tS, tT, tU, iu, iv, iw, MP, MQ, MR, MS, bM, ix int32
	var MT, MU, MV, MW, iy, MX, MY, tV, iz, tW, MZ, tX, iA, tY, iB, tZ int32
	var t0, dQ, t1, M0, M1, M2, M3, iC, t2, t3, t4, t5, t6, bN, t7, M4 int32
	var M5, bO, M6, t8, M7, t9, M8, M9, iD, iE, ua, ub, iF, Na, iG, uc int32
	var ud, iH, ue, uf, dR, ug, Nb, uh, ui, g, iI, uj, uk, ul, iJ, iK int32
	var um, Nc, Nd, iL, h, dS, iM, un, Ne, Nf, Ng, dT, uo, up, iN, Nh int32
	var Ni, Nj, uq, Nk, Nl, Nm, Nn, ur, iO, iP, us, No, Np, Nq, Nr, dU int32
	var bP, Ns, Nt, Nu, Nv, F, Nw, Nx, iQ, ut, iR, uu, iS, uv, uw, iT int32
	var Ny, Nz, NA, ux, NB, NC, uy, uz, uA, uB, ND, NE, P, NF, uC, NG int32
	var uD, NH, NI, iU, uE, uF, NJ, az, iV, uG, uH, iW, NK, NL, NM, uI int32
	var NN, NO, uJ, uK, uL, iX, bQ, NP, NQ, NR, NS, Q, NT, iY, NU, NV int32
	var NW, uM, NX, NY, uN, uO, uP, iZ, bR, NZ, N0, N1, N2, R, N3, i0 int32
	var N4, N5, N6, uQ, N7, N8, uR, uS, uT, i1, bS, N9, Oa, Ob, Oc, S int32
	var Od, i2, Oe, Of, Og, uU, Oh, Oi, uV, uW, uX, i3, bT, Oj, Ok, Ol int32
	var Om, T, On, i4, Oo, Op, Oq, uY, Or, Os, uZ, u0, u1, i5, bU, Ot int32
	var Ou, Ov, Ow, U, Ox, i6, Oy, Oz, OA, u2, OB, OC, u3, u4, u5, i7 int32
	var bV, OD, OE, OF, OG, V, OH, i8, OI, OJ, OK, u6, OL, OM, u7, u8 int32
	var u9, i9, bW, ON, OO, OP, OQ, W, OR, ja, OS, OT, OU, va, OV, OW int32
	var vb, vc, vd, dV, bX, OX, OY, OZ, O0, aJ, O1, O2, O3, O4, aA, O5 int32
	var ve, vf, vg, jb, O6, O7, O8, vh, O9, Pa, vi, vj, vk, dW, bY, Pb int32
	var Pc, Pd, Pe, jc, Pf, vl, Pg, Ph, Pi, aB, jd, vm, vn, vo, je, Pj int32
	var Pk, Pl, vp, Pm, Pn, vq, vr, vs, bZ, b0, Po, Pp, Pq, Pr, aK, Ps int32
	var Pt, Pu, Pv, aC, Pw, vt, vu, vv, jf, Px, Py, Pz, vw, PA, PB, vx int32
	var vy, vz, jg, b1, PC, PD, PE, PF, X, PG, jh, PH, PI, PJ, vA, PK int32
	var PL, vB, vC, vD, ji, b2, PM, PN, PO, PP, Y, PQ, jj, PR, PS, PT int32
	var vE, PU, PV, vF, vG, vH, jk, b3, PW, PX, PY, PZ, Z, P0, jl, P1 int32
	var P2, P3, vI, P4, P5, vJ, vK, vL, dX, b4, P6, P7, P8, P9, jm, Qa int32
	var vM, Qb, Qc, Qd, aD, jn, vN, vO, vP, jo, Qe, Qf, Qg, vQ, Qh, Qi int32
	var vR, vS, vT, b5, b6, Qj, Qk, Ql, Qm, aL, Qn, Qo, Qp, Qq, aE, Qr int32
	var vU, vV, vW, jp, Qs, Qt, Qu, vX, Qv, Qw, vY, vZ, v0, dY, b7, Qx int32
	var Qy, Qz, QA, jq, QB, v1, QC, QD, QE, aF, jr, v2, v3, v4, js, QF int32
	var QG, QH, v5, QI, QJ, v6, v7, v8, jt, b8, QK, QL, QM, QN, aa, QO int32
	var ju, QP, QQ, QR, v9, QS, QT, wa, wb, wc, jv, b9, QU, QV, QW, QX int32
	var ab, QY, jw, QZ, Q0, Q1, wd, Q2, Q3, we, wf, wg, jx, ca, Q4, Q5 int32
	var Q6, Q7, ac, Q8, jy, Q9, Ra, Rb, wh, Rc, Rd, wi, wj, wk, jz, cb int32
	var Re, Rf, Rg, Rh, ad, Ri, jA, Rj, Rk, Rl, wl, Rm, Rn, wm, wn, wo int32
	var jB, cc, Ro, Rp, Rq, Rr, ae, Rs, jC, Rt, Ru, Rv, wp, Rw, Rx, wq int32
	var wr, ws, jD, cd, Ry, Rz, RA, RB, af, RC, jE, RD, RE, RF, wt, RG int32
	var RH, wu, wv, ww, jF, ce, RI, RJ, RK, RL, ag, RM, jG, RN, RO, RP int32
	var wx, RQ, RR, wy, wz, wA, jH, cf, RS, RT, RU, RV, ah, RW, jI, RX int32
	var RY, RZ, wB, R0, R1, wC, wD, wE, jJ, cg, R2, R3, R4, R5, ai, R6 int32
	var jK, R7, R8, R9, wF, Sa, Sb, wG, wH, wI, jL, ch, Sc, Sd, Se, Sf int32
	var aj, Sg, jM, Sh, Si, Sj, wJ, Sk, Sl, wK, wL, wM, jN, ci, Sm, Sn int32
	var So, Sp, H, Sq, Sr, jO, wN, jP, Ss, St, Su, wO, Sv, Sw, wP, wQ int32
	var wR, jQ, cj, Sx, Sy, Sz, SA, ak, SB, jR, SC, SD, SE, wS, SF, SG int32
	var wT, wU, wV, jS, ck, SH, SI, SJ, SK, al, SL, jT, SM, SN, SO, wW int32
	var SP, SQ, wX, wY, wZ, jU, cl, SR, SS, ST, SU, am, SV, jV, SW, SX int32
	var SY, w0, SZ, S0, w1, w2, w3, jW, cm, S1, S2, S3, S4, an, S5, jX int32
	var S6, S7, S8, w4, S9, Ta, w5, w6, w7, Tb, Tc, Td, Te, aG, Tf, w8 int32
	var Tg, Th, Ti, w9, xa, jY, xb, xc, jZ, xd, xe, xf, xg, xh, dZ, Tj int32
	var xi, Tk, Tl, k, j0, xj, d0, j1, Tm, Tn, To, Tp, j2, cn, Tq, Tr int32
	var Ts, Tt, j3, Tu, Tv, xk, j4, xl, Tw, xm, j5, xn, j6, xo, xp, Tx int32
	var Ty, Tz, xq, xr, TA, TB, xs, xt, j7, xu, xv, d1, co, TC, TD, TE int32
	var TF, j8, TG, TH, xw, j9, xx, TI, xy, xz, ka, xA, xB, TJ, TK, TL int32
	var xC, xD, TM, TN, xE, xF, kb, xG, xH, kc, cp, TO, TP, TQ, TR, kd int32
	var TS, TT, xI, ke, xJ, TU, xK, xL, B, xM, kf, xN, xO, TV, TW, TX int32
	var xP, xQ, TY, TZ, xR, xS, kg, xT, xU, d2, cq, T1, T2, T3, T4, kh int32
	var xV, T5, T6, T7, T8, xW, xX, T9, Ua, xY, xZ, ki, x0, x1, d3, cr int32
	var Ub, Uc, Ud, Ue, kj, x2, Uf, Ug, Uh, Ui, x3, x4, Uj, Uk, x5, x6 int32
	var kk, x7, x8, d4, cs, Ul, Um, Un, Uo, kl, x9, Up, Uq, Ur, Us, ya int32
	var yb, Ut, Uu, yc, km, yd, ye, d5, ct, Uv, Uw, Ux, Uy, kn, yf, Uz int32
	var UA, UB, UC, yg, yh, UD, UE, yi, ko, yj, yk, yl, UF, UG, cu, UH int32
	var ym, UI, yn, UJ, UK, kp, kq, yo, yp, yq, UL, yr, kr, ys, ks, yt int32
	var yu, UM, UN, UO, yv, yw, UP, UQ, yx, kt, yy, yz, yA, yB, UR, US int32
	var UT, ku, UU, yC, UV, UW, UX, UY, kv, yD, yE, yF, yG, yH, aM, yI int32
	var yJ, UZ, U0, U1, yK, yL, yM, cv, cw, yN, yO, yP, yQ, yR, yS, yT int32
	var kw, kx, ky, kz, yU, yV, yW, yX, yY, yZ, y0, kA, y1, y2, y3, y4 int32
	var y5, y6, l, n, o, cx, cy, y7, q, ao, ap, U2, U3, U4, kB, y8 int32
	var y9, za, i, j, zb, C, I, J, zc, c, d, e, f, d6, zd, ze int32
	var x, y, z, A, d7, zf, zg, cz, aq, cA, ar, d8, zh, zi, zj, zk int32
	var zl, zm, U5, zn, U6, U7, kC, zo, d9, U8, zp, zq, U9, Va, Vb, Vc int32
	var Vd, Ve, zr, kD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zB, Dj, Ds, DB, DR, D6, Eg, Eq, Ez, EI, EW, E5, Fe, Fn, Fw, Gz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HE, HN, HW, H9, Ii, Ir, IA, IK, IU, Jq, JC, J8, Ki, Ks, KE, KQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K0, La, Lk, Lu, LE, LO, Mc, MX, Nw, NT, N3, Od, On, Ox, OH, OR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O1, Pf, Ps, PG, PQ, P0, Qa, Qn, QB, QO, QY, Q8, Ri, Rs, RC, RM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = RW, R6, Sg, Sq, SB, SL, SV, S5, Tf, Tu, TG, TS, T5, Uf, Up, Uz
	_ = UU
	as = 0
	zs = m.G0
	b = zs - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	zt = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[216])))
	if kE == as {
		goto c2
	}
	if kE == l0 {
		kD = as
		goto A
	}
	zu = m.G1
	zv = m.G6
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	m.Env.PyErr_SetString(m, zw, zu+103558)
	a = m.M
	kD = -1
A:
	m.G0 = b + 272
	return kD
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	kF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF + 1
c3:
	kG = m.G1
	*(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[216]))) = l0
	cB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[217]))) = cB
	K = 1
	if cB == 0 {
		C = K
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kH {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = kH + 1
c4:
	kI = m.G1
	kJ = m.Env.PyImport_AddModuleRef(m, kI+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[218]))) = kJ
	if kJ == 0 {
		C = K
		goto e
	}
	kK = m.G1
	kL = m.Env.PyImport_AddModuleRef(m, kK+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[219]))) = kL
	if kL == 0 {
		C = K
		goto e
	}
	kM = 0
	ea = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[216])))
	zy = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[218])))
	zz = m.Env.PyObject_SetAttrString(m, zx, ea+84169, zy)
	a = m.M
	if zz < kM {
		I = kM
		J = K
		goto f
	}
	zA = m.G7
	eb = *(*int32)(unsafe.Add(a, uint32(zA)))
	if eb&-65536 == 51314688 {
		goto B
	}
	kN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eb)>>(uint(kN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ec + 59729
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ec + 46433
	kO = b + 64
	zB = m.Env.PyOS_snprintf(m, kO, int32(200), ec+68343, b+kN)
	a = m.M
	ed = 0
	zC = m.Env.PyErr_WarnEx(m, ed, kO, int32(1))
	a = m.M
	if ed <= zC {
		goto B
	}
	kP = 0
	c = ed
	d = 1
	e = kP
	f = kP
a:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d6 == 0 {
		goto p
	}
	zd = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < zd {
		goto p
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ze
	if ze != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
p:
	x = d
	y = e
	z = f
	A = c
g:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d7 == 0 {
		cz = x
		aq = y
		cA = z
		ar = A
		goto n
	}
	zf = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < zf {
		cz = x
		aq = y
		cA = z
		ar = A
		goto n
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = zg
	if zg != 0 {
		cz = x
		aq = y
		cA = z
		ar = A
		goto n
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	cz = x
	aq = y
	cA = z
	ar = A
n:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d8 == 0 {
		goto q
	}
	zh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < zh {
		goto q
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = zi
	if zi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	zj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < zj {
		goto r
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = zk
	if zk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	zl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < zl {
		goto s
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = zm
	if zm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	U5 = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[216])))
	if zn == 0 {
		goto c5
	}
	U6 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[217])))
	if cA^1|base.B2i32(U7 == 0) != 0 {
		d9 = zn
		goto c6
	}
	kC = m.G1
	Fn9652(m, kC+59724, cz, kC+2501)
	a = m.M
	zo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[216])))
	if zo == 0 {
		goto i
	}
	d9 = zo
c6:
	U8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[216]))) = 0
	zp = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < zp {
		goto i
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = zq
	if zq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
i:
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[216])))
	if Ve != 0 {
		goto c7
	}
	zr = -1
c8:
	kD = zr
	goto A
f:
	zc = 0
	c = I
	d = J
	e = zc
	f = zc
	goto a
e:
	I = 0
	J = C
	goto f
B:
	ee = 0
	zD = m.G1
	kQ = m.Env.PyTuple_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[220]))) = kQ
	if kQ == ee {
		I = ee
		J = K
		goto f
	}
	ef = 0
	kR = m.G1
	kS = m.Env.PyBytes_FromStringAndSize(m, kR+104833, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[221]))) = kS
	if kS == ef {
		I = ef
		J = K
		goto f
	}
	eg = 0
	kT = m.G1
	kU = m.Env.PyUnicode_FromStringAndSize(m, kT+104833, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[222]))) = kU
	if kU == eg {
		I = eg
		J = K
		goto f
	}
	eh = 0
	u = m.Env.PyBytes_FromStringAndSize(m, eh, int32(10260))
	a = m.M
	if u == eh {
		I = eh
		J = K
		goto f
	}
	aN = u + 16
	kV = 0
	kW = kV
	ei = kV
c9:
	zE = m.G1
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(zE+511936+ei))))
	aH = kW
	cC = zF | 65280
	at = ei + 1
da:
	if cC&1 == 0 {
		goto db
	}
	zG = m.G1
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(zG+511936+at))))
	*(*uint8)(unsafe.Add(a, uint32(aN+aH))) = uint8(zH)
	kX = 1
	cE = aH + kX
	cF = at + kX
dc:
	if 10260 <= uint32(cE) {
		goto dd
	}
	if cC&512 == 0 {
		kW = cE
		ei = cF
		goto c9
	}
	aH = cE
	cC = int32(uint32(cC) >> 1)
	at = cF
	goto da
dd:
	if cF != 6509 {
		goto de
	}
	en = 0
	eo = en
	cG = en
	ep = en
df:
	zL = m.G1
	zM = int32(*(*uint16)(unsafe.Add(a, uint32(zL+510160+cG))))
	k1 = zM & 1023
	k2 = 0
	cH = m.Env.PyUnicode_DecodeUTF8(m, aN+eo, k1, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	if cH == k2 {
		cI = cH
		goto C
	}
	if uint32(ep) < 39 {
		cI = cH
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	zN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = zN
C:
	if cI != 0 {
		goto dg
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	I = 0
	J = 1
	goto f
db:
	kY = at + 2
	zI = m.G1
	kZ = zI + 511936 + at
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(kZ))))
	ej = k0 & 255
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+1))))
	if k0 <= -1 {
		goto dh
	}
	ek = kY
	cD = aO
	el = ej
E:
	em = cD + 3
	if em == 0 {
		goto di
	}
	base.MemoryCopy(m, aN+aH, aN+(aH-(el+cD))+-3, em)
di:
	cE = em + aH
	cF = ek
	goto dc
dh:
	if !(base.I32_extend8_s(aO) < 0) {
		ek = kY
		cD = aO & 31
		el = aO<<2&384 + ej
		goto E
	}
	zJ = m.G1
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(zJ+511936+at+2))))
	ek = at + 3
	cD = zK
	el = aO<<7&16256 + ej
	goto E
b:
	zb = 0
	c = zb
	d = i
	e = zb
	f = j
	goto a
F:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = 0
	J = za
	goto f
de:
	U2 = m.G1
	U3 = m.G6
	U4 = *(*int32)(unsafe.Add(a, uint32(U3)))
	m.Env.PyErr_SetString(m, U4, U2+67512)
	a = m.M
	kB = 1
	y8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y8 {
		i = kB
		j = 0
		goto b
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = y9
	if y9 != 0 {
		i = kB
		j = 0
		goto b
	}
	za = kB
	goto F
dj:
	eq = k5
	cJ = -276
dk:
	k7 = m.G1
	zP = int32(*(*uint16)(unsafe.Add(a, uint32(k7+511648+cJ+276))))
	k8 = zP & 511
	k9 = m.Env.PyBytes_FromStringAndSize(m, aN+eq, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k7+956852+cJ+2308))) = k9
	if k9 != 0 {
		goto dl
	}
	er = 1
	la = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < la {
		i = er
		j = 0
		goto b
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lb
	if lb != 0 {
		i = er
		j = 0
		goto b
	}
	za = er
	goto F
dg:
	zO = m.G1
	*(*int32)(unsafe.Add(a, uint32(zO+956852+cG+552))) = cI
	k5 = eo + k1
	k6 = ep + 1
	if k6 != 370 {
		eo = k5
		cG = cG + 4
		ep = k6
		goto df
	}
	goto dj
dm:
	ld = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ld {
		goto G
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = le
	if le != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	es = 552
dn:
	et = 1
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ+956852+es)))
	zS = m.Env.PyObject_Hash(m, zR)
	a = m.M
	if zS == -1 {
		C = et
		goto e
	}
	lf = es + 4
	if lf != 2308 {
		es = lf
		goto dn
	}
	eu = 0
	zT = m.G1
	lg = m.Env.PyLong_FromLong(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[223]))) = lg
	if lg == eu {
		I = eu
		J = et
		goto f
	}
	zU = m.G1
	lh = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[224]))) = lh
	if lh == 0 {
		C = et
		goto e
	}
	au = 1
	zV = m.G1
	li = m.Env.PyLong_FromLong(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[225]))) = li
	if li == 0 {
		C = au
		goto e
	}
	zW = m.G1
	lj = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[226]))) = lj
	if lj == 0 {
		C = au
		goto e
	}
	zX = m.G1
	lk = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[227]))) = lk
	if lk == 0 {
		C = au
		goto e
	}
	zY = m.G1
	ll = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[228]))) = ll
	if ll == 0 {
		C = au
		goto e
	}
	zZ = m.G1
	lm = m.Env.PyLong_FromLong(m, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[229]))) = lm
	if lm == 0 {
		C = au
		goto e
	}
	z0 = m.G1
	ln = m.Env.PyLong_FromLong(m, int32(448))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[230]))) = ln
	if ln == 0 {
		C = au
		goto e
	}
	ev = 0
	z1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z1 != 0 {
		q = ev
		goto d
	}
	z2 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = z2
	lo = 1
	aP = m.Env.PyTuple_Pack(m, lo, b)
	a = m.M
	if aP == 0 {
		goto do
	}
	lp = m.G1
	lq = Fn9629(m, 0, lp+828304, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[231]))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lr {
		lt = lq
		goto dp
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ls
	if ls != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dq:
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[231])))
	lt = z4
dp:
	if lt != 0 {
		goto dr
	}
do:
	z5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z5 != 0 {
		ao = ev
		ap = lo
		goto j
	}
dr:
	z6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z6 != 0 {
		q = ev
		goto d
	}
	ew = m.G1
	lu = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[231])))
	lv = Fn9629(m, z7, ew+828392, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[232]))) = lv
	if lv != 0 {
		goto ds
	}
	z8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z8 != 0 {
		q = lu
		goto d
	}
ds:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[233])))
	if Aa == 0 {
		goto dt
	}
	lw = 0
	ex = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[216])))
	Ac = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[234])))
	Ad = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[235])))
	Ae = m.Env.PyObject_SetAttr(m, Ab, Ac, Ad)
	a = m.M
	if Ae < lw {
		q = lw
		goto d
	}
dt:
	ey = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ey != 0 {
		goto du
	}
	ao = 0
	ap = 1
j:
	c = ao
	d = ap
	e = 0
	f = 1
	goto a
dl:
	lc = cJ + 4
	if lc != 0 {
		eq = eq + k8
		cJ = lc
		goto dk
	}
	goto dm
d:
	ao = q
	ap = 1
	goto j
du:
	Af = m.G1
	Ag = m.Env.PyDict_GetItemString(m, ey, Af+59729)
	a = m.M
	if Ag != 0 {
		goto dv
	}
	lx = 0
	ly = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[216])))
	Ai = m.Env.PyDict_SetItemString(m, ey, ly+59729, Ah)
	a = m.M
	if Ai < lx {
		q = lx
		goto d
	}
dv:
	lz = 0
	Aj = Fn9630(m)
	a = m.M
	if Aj < lz {
		q = lz
		goto d
	}
	lA = 0
	Ak = Fn9631(m)
	a = m.M
	if Ak < lA {
		q = lA
		goto d
	}
	lB = 0
	Al = Fn9632(m)
	a = m.M
	if Al < lB {
		q = lB
		goto d
	}
	lC = 0
	Am = Fn9633(m)
	a = m.M
	if Am < lC {
		q = lC
		goto d
	}
	lD = 0
	An = Fn9634(m)
	a = m.M
	if An < lD {
		q = lD
		goto d
	}
	lE = 0
	Ao = Fn9635(m)
	a = m.M
	if Ao < lE {
		q = lE
		goto d
	}
	lF = 0
	Ap = Fn9636(m)
	a = m.M
	if Ap < lF {
		q = lF
		goto d
	}
	lG = 0
	Aq = Fn9637(m)
	a = m.M
	if Aq < lG {
		q = lG
		goto d
	}
	lH = 0
	Ar = Fn9638(m)
	a = m.M
	if Ar < lH {
		q = lH
		goto d
	}
	lI = 0
	As = Fn9639(m)
	a = m.M
	if As < lI {
		q = lI
		goto d
	}
	lJ = 0
	At = Fn9640(m)
	a = m.M
	if At < lJ {
		q = lJ
		goto d
	}
	v = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Au
	Av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Av
	Aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = AA
	AB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = AB
	AC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = AD
	AE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = AG
	ez = Fn9641(m, b+64, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	if ez != 0 {
		goto dw
	}
	l = 26
	n = 0
	o = 1
c:
	x = l
	y = n
	z = o
	A = 0
	goto g
k:
	y7 = 0
	c = y7
	d = cx
	e = y7
	f = cy
	goto a
dw:
	lK = 0
	w = 1
	lL = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[217])))
	AI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[249])))
	AJ = m.Env.PyDict_SetItem(m, AH, AI, ez)
	a = m.M
	if !(lK <= AJ) {
		c = lK
		d = 26
		e = 0
		f = w
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < lM {
		goto H
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = lN
	if lN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[250])))
	cL = Fn9642(m, AL, cK, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	lO = 39
	if cL == cK {
		i = lO
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	lP = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[217])))
	AN = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[251])))
	AO = m.Env.PyDict_SetItem(m, AM, AN, cL)
	a = m.M
	if AO < 0 {
		i = lO
		j = w
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lQ {
		goto I
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lR
	if lR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
I:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[252])))
	cN = Fn9642(m, AQ, cM, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	lS = 40
	if cN == cM {
		i = lS
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	lT = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[217])))
	AS = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[253])))
	AT = m.Env.PyDict_SetItem(m, AR, AS, cN)
	a = m.M
	if AT < 0 {
		i = lS
		j = w
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lU = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lU {
		goto J
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lV
	if lV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
J:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[254])))
	cP = Fn9642(m, AV, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	lW = 41
	if cP == cO {
		i = lW
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	lX = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[217])))
	AX = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[255])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, cP)
	a = m.M
	if AY < 0 {
		i = lW
		j = w
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lY {
		goto K
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = lZ
	if lZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
K:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[256])))
	cR = Fn9642(m, A0, cQ, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	l1 = 42
	if cR == cQ {
		i = l1
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	l2 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[217])))
	A2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[257])))
	A3 = m.Env.PyDict_SetItem(m, A1, A2, cR)
	a = m.M
	if A3 < 0 {
		i = l1
		j = w
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < l3 {
		goto L
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = l4
	if l4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
L:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[258])))
	cT = Fn9642(m, A5, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	l5 = 43
	if cT == cS {
		i = l5
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	l6 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[217])))
	A7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[259])))
	A8 = m.Env.PyDict_SetItem(m, A6, A7, cT)
	a = m.M
	if A8 < 0 {
		i = l5
		j = w
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l7 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < l7 {
		goto M
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = l8
	if l8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
M:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[260])))
	cV = Fn9642(m, Ba, cU, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	l9 = 44
	if cV == cU {
		i = l9
		j = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	eG = 0
	ma = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[217])))
	Bc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[261])))
	Bd = m.Env.PyDict_SetItem(m, Bb, Bc, cV)
	a = m.M
	if Bd < eG {
		c = eG
		d = l9
		e = eG
		f = w
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mb = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < mb {
		goto N
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = mc
	if mc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
N:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	md = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Be
	t = 1
	Bf = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[263])))
	cW = Fn9642(m, Bf, b+64, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	eJ = 45
	if cW == 0 {
		c = eI
		d = eJ
		e = 0
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[262])))
	eK = Fn9643(m, cW, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	if eK == 0 {
		c = eI
		d = eJ
		e = 0
		f = t
		goto a
	}
	me = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[217])))
	Bj = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[264])))
	Bk = m.Env.PyDict_SetItem(m, Bi, Bj, eK)
	a = m.M
	if Bk < 0 {
		i = eJ
		j = t
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mf {
		goto O
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mg
	if mg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < mh {
		goto P
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = mi
	if mi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
P:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[265])))
	cY = Fn9642(m, Bm, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	mj = 46
	if cY == cX {
		i = mj
		j = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	mk = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[217])))
	Bo = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[266])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, cY)
	a = m.M
	if Bp < 0 {
		i = mj
		j = t
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ml = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ml {
		goto Q
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = mm
	if mm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
Q:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[267])))
	c0 = Fn9642(m, Br, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	mn = 47
	if c0 == cZ {
		i = mn
		j = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	mo = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[217])))
	Bt = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[268])))
	Bu = m.Env.PyDict_SetItem(m, Bs, Bt, c0)
	a = m.M
	if Bu < 0 {
		i = mn
		j = t
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mp = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < mp {
		goto R
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = mq
	if mq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
R:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[269])))
	c2 = Fn9642(m, Bw, c1, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	mr = 48
	if c2 == c1 {
		i = mr
		j = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c2
	ms = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[217])))
	By = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[270])))
	Bz = m.Env.PyDict_SetItem(m, Bx, By, c2)
	a = m.M
	if Bz < 0 {
		i = mr
		j = t
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mt = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mt {
		goto S
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = mu
	if mu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
S:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[271])))
	c4 = Fn9642(m, BB, c3, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	mv = 49
	if c4 == c3 {
		i = mv
		j = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	mw = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[217])))
	BD = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[272])))
	BE = m.Env.PyDict_SetItem(m, BC, BD, c4)
	a = m.M
	if BE < 0 {
		i = mv
		j = t
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < mx {
		goto T
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = my
	if my != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
T:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[273])))
	c6 = Fn9642(m, BG, c5, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	mz = 50
	if c6 == c5 {
		i = mz
		j = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	eR = 0
	mA = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[217])))
	BI = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[273])))
	BJ = m.Env.PyDict_SetItem(m, BH, BI, c6)
	a = m.M
	if BJ < eR {
		c = eR
		d = mz
		e = eR
		f = t
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < mB {
		goto U
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = mC
	if mC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
U:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mD
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[273])))
	aQ = Fn9644(m, BL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if aQ == 0 {
		l = 51
		n = mD
		o = 1
		goto c
	}
	BM = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[274])))
	BN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(BN)+72))
	if mF == 0 {
		goto dx
	}
	BO = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, aQ, mE)
	a = m.M
	eT = BO
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	eU = 1
	mG = 51
	if eT == 0 {
		cx = mG
		cy = eU
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mH = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < mH {
		goto V
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = mI
	if mI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
V:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mJ
	mK = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[217])))
	BR = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[275])))
	BS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BT = m.Env.PyDict_SetItem(m, BQ, BR, BS)
	a = m.M
	if BT < mJ {
		i = mG
		j = eU
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mL = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < mL {
		goto W
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = mM
	if mM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
W:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[257])))
	aR = Fn9644(m, BV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	if aR != 0 {
		goto dz
	}
	c = mN
	d = 53
	e = 0
	f = eU
	goto a
dx:
	BP = m.Env.PyObject_GetAttr(m, aQ, mE)
	a = m.M
	eT = BP
	goto dy
dz:
	BW = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[276])))
	BX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(BX)+72))
	if mP == 0 {
		goto dA
	}
	BY = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, aR, mO)
	a = m.M
	eX = BY
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	if eX == 0 {
		goto X
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < mQ {
		goto Y
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = mR
	if mR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
Y:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	B0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[257])))
	aS = Fn9644(m, B1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	c7 = 1
	c8 = 53
	if aS != 0 {
		goto dC
	}
	c = eZ
	d = c8
	e = 0
	f = c7
	goto a
dA:
	BZ = m.Env.PyObject_GetAttr(m, aR, mO)
	a = m.M
	eX = BZ
	goto dB
X:
	l = 53
	n = 0
	o = 1
	goto c
dC:
	B2 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[277])))
	B3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(B3)+72))
	if mT == 0 {
		goto dD
	}
	B4 = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, aS, mS)
	a = m.M
	e0 = B4
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	if e0 != 0 {
		goto dF
	}
	c = eZ
	d = c8
	e = 0
	f = c7
	goto a
dD:
	B5 = m.Env.PyObject_GetAttr(m, aS, mS)
	a = m.M
	e0 = B5
	goto dE
dF:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mU = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mU {
		goto Z
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = mV
	if mV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
Z:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mW = Fn9645(m, B6, B7, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mW
	if mW == e2 {
		i = c8
		j = c7
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mX = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mX {
		goto aa
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mY
	if mY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
aa:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mZ
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m0 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < m0 {
		goto ab
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = m1
	if m1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ab:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e5
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[257])))
	aT = Fn9644(m, B9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	if aT == e5 {
		c = mZ
		d = c8
		e = e5
		f = c7
		goto a
	}
	Ca = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[278])))
	Cb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(Cb)+72))
	if m3 == 0 {
		goto dG
	}
	Cc = m.T0[m3].(func(*base.Module, int32, int32) int32)(m, aT, m2)
	a = m.M
	e6 = Cc
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	if e6 == 0 {
		goto X
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < m4 {
		goto ac
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = m5
	if m5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
ac:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e8
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m6 = Fn9645(m, Ce, Cf, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	aU = 1
	m7 = 53
	if m6 == e8 {
		i = m7
		j = aU
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < m8 {
		goto ad
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = m9
	if m9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	na = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < na {
		goto ae
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = nb
	if nb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
ae:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	nd = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[217])))
	Ch = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[279])))
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Cj = m.Env.PyDict_SetItem(m, Cg, Ch, Ci)
	a = m.M
	if Cj < nc {
		i = m7
		j = aU
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ne = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ne {
		goto af
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = nf
	if nf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
af:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fc
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[257])))
	fd = Fn9644(m, Cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd
	ng = 54
	if fd != 0 {
		goto dI
	}
	c = fc
	d = ng
	e = 0
	f = aU
	goto a
dG:
	Cd = m.Env.PyObject_GetAttr(m, aT, m2)
	a = m.M
	e6 = Cd
	goto dH
dI:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[280])))
	nh = m.Env.PyObject_HasAttrWithError(m, fd, Cn)
	a = m.M
	if nh == -1 {
		c = fc
		d = ng
		e = 0
		f = aU
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < ni {
		goto ag
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = nj
	if nj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
ag:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ff
	if nh == ff {
		goto ah
	}
	Co = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[279])))
	nk = Fn9644(m, Cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nk
	if nk == 0 {
		y5 = ff
		y6 = aU
		goto ai
	}
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[257])))
	aV = Fn9644(m, Cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	if aV != 0 {
		goto dJ
	}
	l = 55
	n = 0
	o = 1
	goto c
ai:
	c = y5
	d = 55
	e = 0
	f = y6
	goto a
ah:
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[279])))
	fl = Fn9644(m, CD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fl
	if fl != 0 {
		goto dK
	}
	l = 57
	n = 0
	o = 1
	goto c
dJ:
	Cs = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[280])))
	Ct = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(Ct)+72))
	if nm == 0 {
		goto dL
	}
	Cu = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, aV, nl)
	a = m.M
	fg = Cu
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fg
	if fg != 0 {
		goto dN
	}
	cx = 55
	cy = 1
	goto k
dL:
	Cv = m.Env.PyObject_GetAttr(m, aV, nl)
	a = m.M
	fg = Cv
	goto dM
dN:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nn = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nn {
		goto aj
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = no
	if no != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aj:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = np
	nq = 1
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nr = Fn9645(m, Cw, Cx, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nr
	if nr == 0 {
		l = 55
		n = np
		o = nq
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ns = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ns {
		goto ak
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = nt
	if nt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ak:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	fj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nv = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nv {
		goto al
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = nw
	if nw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
al:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	ny = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[217])))
	Cz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[279])))
	CA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CB = m.Env.PyDict_SetItem(m, Cy, Cz, CA)
	a = m.M
	if !(nx <= CB) {
		y5 = nu
		y6 = 1
		goto ai
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nz = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < nz {
		goto am
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = nA
	if nA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto ah
dK:
	nB = 0
	nC = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[217])))
	CF = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[281])))
	CG = m.Env.PyDict_SetItem(m, CE, CF, fl)
	a = m.M
	if !(nB <= CG) {
		c = nB
		d = 57
		e = 0
		f = 1
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nD = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < nD {
		goto an
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = nE
	if nE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
an:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nF
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[257])))
	fn = Fn9644(m, CI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	if fn == 0 {
		l = 58
		n = nF
		o = 1
		goto c
	}
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[282])))
	nG = m.Env.PyObject_HasAttrWithError(m, fn, CK)
	a = m.M
	if nG == -1 {
		ao = 0
		ap = 58
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nH = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nH {
		goto ao
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nI
	if nI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ao:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fp
	if nG == fp {
		goto ap
	}
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[281])))
	nJ = Fn9644(m, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nJ
	if nJ != 0 {
		goto dO
	}
	l = 59
	n = fp
	o = 1
	goto c
ap:
	n0 = 0
	fx = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[217])))
	C0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[243])))
	C1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[228])))
	C2 = m.Env.PyDict_SetItem(m, CZ, C0, C1)
	a = m.M
	if n0 <= C2 {
		goto dP
	}
	ao = n0
	ap = 65
	goto j
dO:
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[257])))
	aW = Fn9644(m, CO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	nK = 1
	c9 = 59
	nL = 0
	if aW == 0 {
		c = nL
		d = c9
		e = 0
		f = nK
		goto a
	}
	CP = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[282])))
	CQ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(CQ)+72))
	if nN == 0 {
		goto dQ
	}
	CR = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, aW, nM)
	a = m.M
	fq = CR
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	if fq != 0 {
		goto dS
	}
	c = nL
	d = c9
	e = 0
	f = nK
	goto a
dQ:
	CS = m.Env.PyObject_GetAttr(m, aW, nM)
	a = m.M
	fq = CS
	goto dR
dS:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nO = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nO {
		goto aq
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nP
	if nP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aq:
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nQ
	fs = 1
	CT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nR = Fn9645(m, CT, CU, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	if nR == nQ {
		i = c9
		j = fs
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nS = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < nS {
		goto ar
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nT
	if nT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ar:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nU
	fu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nV = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < nV {
		goto as
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nW
	if nW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
as:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	nX = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[217])))
	CW = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[281])))
	CX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CY = m.Env.PyDict_SetItem(m, CV, CW, CX)
	a = m.M
	if CY < fv {
		c = nU
		d = c9
		e = fv
		f = fs
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nY {
		goto at
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = nZ
	if nZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto ap
dP:
	n1 = 0
	fy = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[217])))
	C4 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[283])))
	C5 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[284])))
	C6 = m.Env.PyDict_SetItem(m, C3, C4, C5)
	a = m.M
	if !(n1 <= C6) {
		ao = n1
		ap = 71
		goto j
	}
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n2
	C7 = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[275])))
	fz = Fn9644(m, C8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fz
	if fz == 0 {
		l = 75
		n = n2
		o = 1
		goto c
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C9
	Da = Fn9646(m, fz, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Da
	Db = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9627(m, Db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < n3 {
		goto au
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = n4
	if n4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n5 == 0 {
		cz = 75
		aq = 0
		cA = 1
		ar = fA
		goto n
	}
	n6 = 0
	D = 1
	n7 = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[217])))
	Dd = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[285])))
	De = m.Env.PyDict_SetItem(m, Dc, Dd, n5)
	a = m.M
	if !(n6 <= De) {
		c = n6
		d = 75
		e = 0
		f = D
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < n8 {
		goto av
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = n9
	if n9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
av:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	aX = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[286])))
	Dg = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[287])))
	Dh = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[217])))
	Di = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[288])))
	fD = Fn9647(m, aX+827104, da, Df, da, Dg, Dh, Di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	oa = 78
	if fD == da {
		i = oa
		j = D
		goto b
	}
	Dj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	ob = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[217])))
	Dl = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[286])))
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dn = m.Env.PyDict_SetItem(m, Dk, Dl, Dm)
	a = m.M
	if Dn < 0 {
		i = oa
		j = D
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oc = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < oc {
		goto aw
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = od
	if od != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
aw:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	aY = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[289])))
	Dp = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[287])))
	Dq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[217])))
	Dr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[290])))
	fF = Fn9647(m, aY+827120, db, Do, db, Dp, Dq, Dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	oe = 87
	if fF == db {
		i = oe
		j = D
		goto b
	}
	Ds = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	of = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[217])))
	Du = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[289])))
	Dv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dw = m.Env.PyDict_SetItem(m, Dt, Du, Dv)
	a = m.M
	if Dw < 0 {
		i = oe
		j = D
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	og = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < og {
		goto ax
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = oh
	if oh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
ax:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	aZ = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[291])))
	Dy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[287])))
	Dz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[217])))
	DA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[292])))
	fH = Fn9647(m, aZ+827136, dc, Dx, dc, Dy, Dz, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fH
	oi = 116
	if fH == dc {
		i = oi
		j = D
		goto b
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	oj = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[217])))
	DD = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[291])))
	DE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DF = m.Env.PyDict_SetItem(m, DC, DD, DE)
	a = m.M
	if DF < 0 {
		i = oi
		j = D
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ok = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ok {
		goto ay
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = ol
	if ol != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
ay:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	de = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[220])))
	om = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[293])))
	DH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[287])))
	DI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[294])))
	a0 = Fn9648(m, dd, DG, om, om, DH, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	if a0 == dd {
		y3 = dd
		y4 = D
		goto az
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	DK = m.G11
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[295])))
	op = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[296])))
	if DJ != DK {
		goto dT
	}
	DL = m.Env.PyDict_SetItem(m, a0, op, oo)
	a = m.M
	oq = DL
dU:
	or = 0
	if or <= oq {
		goto dV
	}
	c = or
	d = 142
	e = 0
	f = D
	goto a
az:
	c = y3
	d = 134
	e = 0
	f = y4
	goto a
dT:
	DM = m.Env.PyObject_SetItem(m, a0, op, oo)
	a = m.M
	oq = DM
	goto dU
dV:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[297])))
	DO = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[287])))
	DP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[217])))
	DQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[298])))
	aI = Fn9647(m, a2+827152, a1, DN, a1, DO, DP, DQ)
	a = m.M
	if aI == a1 {
		y1 = a1
		y2 = D
		goto aA
	}
	DR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	DS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DS
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[299])))
	DV = Fn9646(m, DU, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = DV
	DW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9627(m, DW)
	a = m.M
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ot {
		goto aB
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ou
	if ou != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fJ != 0 {
		goto dW
	}
	l = 144
	n = os
	o = 1
	goto c
aA:
	c = y1
	d = 144
	e = 0
	f = y2
	goto a
dW:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DX = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	DY = m.G11
	DZ = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[300])))
	if DX != DY {
		goto dX
	}
	D0 = m.Env.PyDict_SetItem(m, fK, ov, fJ)
	a = m.M
	ow = D0
dY:
	ox = 0
	if ox <= ow {
		goto dZ
	}
	y1 = ox
	y2 = 1
	goto aA
dX:
	D1 = m.Env.PyObject_SetItem(m, fK, ov, fJ)
	a = m.M
	ow = D1
	goto dY
dZ:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oy = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oy {
		goto aC
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = oz
	if oz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
aC:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df
	a3 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[301])))
	D3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[287])))
	D4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[217])))
	D5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[302])))
	fM = Fn9647(m, a3+827168, df, D2, df, D3, D4, D5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fM
	if fM == 0 {
		l = 152
		n = df
		o = 1
		goto c
	}
	D6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D7 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	D8 = m.G11
	D9 = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[303])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D7 != D8 {
		goto d0
	}
	Ea = m.Env.PyDict_SetItem(m, fN, oA, oB)
	a = m.M
	oC = Ea
d1:
	oD = 0
	if oD <= oC {
		goto d2
	}
	c = oD
	d = 152
	e = 0
	f = 1
	goto a
d0:
	Eb = m.Env.PyObject_SetItem(m, fN, oA, oB)
	a = m.M
	oC = Eb
	goto d1
d2:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oE = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < oE {
		goto aD
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = oF
	if oF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
aD:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	a4 = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[304])))
	Ed = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[287])))
	Ee = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[217])))
	Ef = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[305])))
	fP = Fn9647(m, a4+827184, dg, Ec, dg, Ed, Ee, Ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	if fP == 0 {
		l = 155
		n = dg
		o = 1
		goto c
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Eh = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	Ei = m.G11
	Ej = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[306])))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eh != Ei {
		goto d3
	}
	Ek = m.Env.PyDict_SetItem(m, fQ, oG, oH)
	a = m.M
	oI = Ek
d4:
	oJ = 0
	if oJ <= oI {
		goto d5
	}
	c = oJ
	d = 155
	e = 0
	f = 1
	goto a
d3:
	El = m.Env.PyObject_SetItem(m, fQ, oG, oH)
	a = m.M
	oI = El
	goto d4
d5:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oK = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < oK {
		goto aE
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = oL
	if oL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aE:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oM
	oN = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[293])))
	En = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[220])))
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ep = m.G8
	fS = Fn9649(m, Ep, Em, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fS
	if fS == 0 {
		l = 134
		n = oM
		o = 1
		goto c
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	oO = 0
	r = 1
	oP = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[217])))
	Es = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[293])))
	Et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Eu = m.Env.PyDict_SetItem(m, Er, Es, Et)
	a = m.M
	if Eu < oO {
		y3 = oO
		y4 = r
		goto az
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < oQ {
		goto aF
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = oR
	if oR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oS = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < oS {
		goto aG
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = oT
	if oT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
aG:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	a5 = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[307])))
	Ew = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[287])))
	Ex = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[217])))
	Ey = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[308])))
	fV = Fn9647(m, a5+827200, dh, Ev, dh, Ew, Ex, Ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	oU = 158
	if fV == dh {
		i = oU
		j = r
		goto b
	}
	Ez = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	oV = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[217])))
	EB = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[307])))
	EC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ED = m.Env.PyDict_SetItem(m, EA, EB, EC)
	a = m.M
	if ED < 0 {
		i = oU
		j = r
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oW = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < oW {
		goto aH
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = oX
	if oX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
aH:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	a6 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[309])))
	EF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[287])))
	EG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[217])))
	EH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[310])))
	fX = Fn9647(m, a6+827216, di, EE, di, EF, EG, EH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fX
	oY = 185
	if fX == di {
		i = oY
		j = r
		goto b
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fX)
	a = m.M
	EJ = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(EJ)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(oZ)+64)) = fY
	o0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < o0 {
		o1 = oZ
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = o0 + 1
	EK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o1 = EK
d6:
	o2 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[217])))
	EM = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[309])))
	EN = m.Env.PyDict_SetItem(m, EL, EM, o1)
	a = m.M
	if EN < 0 {
		i = oY
		j = r
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o3 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < o3 {
		goto aI
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o4
	if o4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aI:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	o5 = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[217])))
	EP = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[312])))
	EQ = m.G5
	ER = m.Env.PyDict_SetItem(m, EO, EP, EQ)
	a = m.M
	if !(f0 <= ER) {
		c = f0
		d = 227
		e = 0
		f = r
		goto a
	}
	a7 = m.G1
	f1 = 0
	ES = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[313])))
	ET = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[287])))
	EU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[217])))
	EV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[314])))
	f2 = Fn9647(m, a7+827232, f1, ES, f1, ET, EU, EV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f2
	o6 = 229
	if f2 == f1 {
		i = o6
		j = r
		goto b
	}
	EW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	o7 = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[217])))
	EY = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[313])))
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E0 = m.Env.PyDict_SetItem(m, EX, EY, EZ)
	a = m.M
	if E0 < 0 {
		i = o6
		j = r
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o8 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < o8 {
		goto aJ
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = o9
	if o9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
aJ:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	a8 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[315])))
	E2 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[287])))
	E3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[217])))
	E4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[316])))
	f4 = Fn9647(m, a8+827248, dj, E1, dj, E2, E3, E4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f4
	pa = 243
	if f4 == dj {
		i = pa
		j = r
		goto b
	}
	E5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f4)
	a = m.M
	pb = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[217])))
	E7 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[315])))
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E9 = m.Env.PyDict_SetItem(m, E6, E7, E8)
	a = m.M
	if E9 < 0 {
		i = pa
		j = r
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pc = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pc {
		goto aK
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = pd
	if pd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
aK:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	a9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[317])))
	Fb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[287])))
	Fc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[217])))
	Fd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[318])))
	f6 = Fn9647(m, a9+827264, dk, Fa, dk, Fb, Fc, Fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f6
	pe = 270
	if f6 == dk {
		i = pe
		j = r
		goto b
	}
	Fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f6)
	a = m.M
	pf = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[217])))
	Fg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[317])))
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fi = m.Env.PyDict_SetItem(m, Ff, Fg, Fh)
	a = m.M
	if Fi < 0 {
		i = pe
		j = r
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pg = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < pg {
		goto aL
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = ph
	if ph != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
aL:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	ba = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[319])))
	Fk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[287])))
	Fl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[217])))
	Fm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[320])))
	f8 = Fn9647(m, ba+827280, dl, Fj, dl, Fk, Fl, Fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f8
	pi = 277
	if f8 == dl {
		i = pi
		j = r
		goto b
	}
	Fn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f8)
	a = m.M
	pj = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[217])))
	Fp = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[319])))
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fr = m.Env.PyDict_SetItem(m, Fo, Fp, Fq)
	a = m.M
	if Fr < 0 {
		i = pi
		j = r
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pk = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < pk {
		goto aM
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = pl
	if pl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
aM:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	bb = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[321])))
	Ft = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[287])))
	Fu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[217])))
	Fv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[322])))
	ga = Fn9647(m, bb+827296, dm, Fs, dm, Ft, Fu, Fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	pm = 285
	if ga == dm {
		i = pm
		j = r
		goto b
	}
	Fw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ga)
	a = m.M
	gb = 0
	pn = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[217])))
	Fy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[321])))
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FA = m.Env.PyDict_SetItem(m, Fx, Fy, Fz)
	a = m.M
	if FA < gb {
		c = gb
		d = pm
		e = gb
		f = r
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	po = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < po {
		goto aN
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pp
	if pp != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aN:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pq
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[257])))
	bc = Fn9644(m, FC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	if bc == 0 {
		l = 292
		n = pq
		o = 1
		goto c
	}
	FD = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[323])))
	FE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(FE)+72))
	if ps == 0 {
		goto d7
	}
	FF = m.T0[ps].(func(*base.Module, int32, int32) int32)(m, bc, pr)
	a = m.M
	G = FF
d8:
	if G != 0 {
		goto d9
	}
	cx = 292
	cy = 1
	goto k
d7:
	FG = m.Env.PyObject_GetAttr(m, bc, pr)
	a = m.M
	G = FG
	goto d8
d9:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pt = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < pt {
		goto aO
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = pu
	if pu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
aO:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[257])))
	bd = Fn9644(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	if bd == ge {
		kA = ge
		goto t
	}
	FJ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[324])))
	FK = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(FK)+72))
	if pw == 0 {
		goto ea
	}
	FL = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, bd, pv)
	a = m.M
	gf = FL
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	if gf == 0 {
		goto aP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	px = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < px {
		goto aQ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = py
	if py != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
aQ:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gh
	FN = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[257])))
	be = Fn9644(m, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	if be == gh {
		kA = gh
		goto t
	}
	FP = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[325])))
	FQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	if pA == 0 {
		goto ec
	}
	FR = m.T0[pA].(func(*base.Module, int32, int32) int32)(m, be, pz)
	a = m.M
	E = FR
ed:
	if E == 0 {
		goto aP
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pB = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < pB {
		goto aR
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = pC
	if pC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aR:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gj
	gk = m.Env.PySet_New(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	if gk == gj {
		kA = E
		goto t
	}
	bf = 1
	av = 292
	FT = m.Env.PySet_Add(m, gk, G)
	a = m.M
	if 0 <= FT {
		goto ee
	}
	c = E
	d = av
	e = G
	f = bf
	goto a
t:
	x = 292
	y = G
	z = 1
	A = kA
	goto g
ea:
	FM = m.Env.PyObject_GetAttr(m, bd, pv)
	a = m.M
	gf = FM
	goto eb
aP:
	c = 0
	d = 292
	e = G
	f = 1
	goto a
ec:
	FS = m.Env.PyObject_GetAttr(m, be, pz)
	a = m.M
	E = FS
	goto ed
ee:
	pD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < pD {
		goto aS
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = pE
	if pE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	pF = 0
	FU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	FW = m.Env.PySet_Add(m, FU, FV)
	a = m.M
	if !(pF <= FW) {
		c = E
		d = av
		e = pF
		f = bf
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pG = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pG {
		goto aT
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pH
	if pH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
aT:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gm
	FX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FY = m.Env.PySet_Add(m, FX, E)
	a = m.M
	if !(gm <= FY) {
		c = E
		d = av
		e = gm
		f = bf
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pI {
		goto aU
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pJ
	if pJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	gn = 0
	FZ = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[257])))
	L = Fn9644(m, F0)
	a = m.M
	if L == 0 {
		c = 0
		d = av
		e = gn
		f = bf
		goto a
	}
	F1 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[326])))
	F2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(F2)+72))
	if pL == 0 {
		goto ef
	}
	F3 = m.T0[pL].(func(*base.Module, int32, int32) int32)(m, L, pK)
	a = m.M
	gp = F3
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	if gp == 0 {
		c = L
		d = av
		e = gn
		f = bf
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pM {
		goto aV
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = pN
	if pN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	p = 1
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = m.Env.PyObject_RichCompare(m, F5, F6, p)
	a = m.M
	if s != 0 {
		goto eh
	}
	c = 0
	d = av
	e = gn
	f = p
	goto a
ef:
	F4 = m.Env.PyObject_GetAttr(m, L, pK)
	a = m.M
	gp = F4
	goto eg
eh:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pO = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pO {
		goto aW
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = pP
	if pP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pQ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pQ {
		goto aX
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pR
	if pR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	F7 = m.G9
	if s == F7 {
		goto aY
	}
	F8 = m.G10
	if s == F8 {
		goto aY
	}
	F9 = m.G5
	if s != F9 {
		goto ei
	}
aY:
	Ga = m.G9
	pU = base.B2i32(s == Ga)
ej:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if pU == 0 {
		goto ek
	}
	if 1073741823 < dn {
		goto aZ
	}
	pV = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pV
	if pV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aZ:
	gs = 293
	gt = 0
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[257])))
	N = Fn9644(m, Gc)
	a = m.M
	if N != 0 {
		goto el
	}
	c = 0
	d = gs
	e = gt
	f = p
	goto a
ei:
	pS = 0
	pT = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if pT < pS {
		c = s
		d = av
		e = pS
		f = p
		goto a
	}
	pU = pT
	goto ej
o:
	qd = 0
	qe = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[217])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[327])))
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gu = m.Env.PyDict_SetItem(m, Gr, Gs, Gt)
	a = m.M
	if qd <= Gu {
		goto em
	}
	c = qd
	d = 291
	e = 0
	f = p
	goto a
el:
	Gd = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[323])))
	Ge = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(Ge)+72))
	if pZ == 0 {
		goto en
	}
	Gf = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, N, pY)
	a = m.M
	gu = Gf
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	if gu == 0 {
		c = N
		d = gs
		e = gt
		f = p
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p0 {
		goto a0
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = p1
	if p1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a0:
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[257])))
	O = Fn9644(m, Gi)
	a = m.M
	if O != 0 {
		goto ep
	}
	c = 0
	d = gs
	e = gt
	f = p
	goto a
ek:
	if 1073741823 < dn {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dn + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	pW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pW {
		goto o
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pX
	if pX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto o
en:
	Gg = m.Env.PyObject_GetAttr(m, N, pY)
	a = m.M
	gu = Gg
	goto eo
ep:
	Gj = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[328])))
	Gk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Gk)+72))
	if p3 == 0 {
		goto er
	}
	Gl = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, O, p2)
	a = m.M
	gv = Gl
es:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gv
	if gv != 0 {
		goto et
	}
	x = 293
	y = 0
	z = 1
	A = O
	goto g
er:
	Gm = m.Env.PyObject_GetAttr(m, O, p2)
	a = m.M
	gv = Gm
	goto es
et:
	p4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p4 {
		goto a1
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = p5
	if p5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a1:
	p6 = 0
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Go = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p7 = m.Env.PySequence_Contains(m, Gn, Go)
	a = m.M
	if !(p6 <= p7) {
		c = p6
		d = 293
		e = 0
		f = 1
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p8 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < p8 {
		goto a2
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = p9
	if p9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qa = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < qa {
		goto a3
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = qb
	if qb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
a3:
	Gp = m.G10
	Gq = m.G9
	if p7 == 1 {
		goto eu
	}
	do = Gp
ev:
	qc = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qc {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = qc + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	goto o
eu:
	do = Gq
	goto ev
em:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qf = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < qf {
		goto a4
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = qg
	if qg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
a4:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dp
	bg = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[329])))
	Gw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[287])))
	Gx = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[217])))
	Gy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[330])))
	gz = Fn9647(m, bg+827312, dp, Gv, dp, Gw, Gx, Gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	qh = 296
	if gz == dp {
		i = qh
		j = p
		goto b
	}
	Gz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gz)
	a = m.M
	qi = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[217])))
	GB = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[329])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GD = m.Env.PyDict_SetItem(m, GA, GB, GC)
	a = m.M
	if GD < 0 {
		i = qh
		j = p
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qj = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qj {
		goto a5
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = qk
	if qk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
a5:
	ql = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ql
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9650(m, bh, b+60, b+44, b+40)
	a = m.M
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[257])))
	bi = Fn9644(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	if bi == ql {
		goto h
	}
	GG = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[331])))
	GH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(GH)+72))
	if qn == 0 {
		goto ex
	}
	GI = m.T0[qn].(func(*base.Module, int32, int32) int32)(m, bi, qm)
	a = m.M
	gB = GI
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gB
	if gB == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qo = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qo {
		goto a6
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qp
	if qp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
a6:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qq
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[257])))
	bj = Fn9644(m, GL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	if bj == qq {
		goto h
	}
	GM = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[332])))
	GN = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(GN)+72))
	if qs == 0 {
		goto ez
	}
	GO = m.T0[qs].(func(*base.Module, int32, int32) int32)(m, bj, qr)
	a = m.M
	gD = GO
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	if gD == 0 {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qt = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < qt {
		goto a7
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = qu
	if qu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
a7:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	GQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	GR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qv = Fn9645(m, GQ, GR, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qv
	if qv == gF {
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qw = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < qw {
		goto a8
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = qx
	if qx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qy = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qy {
		goto a9
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = qz
	if qz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
a9:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qA
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[257])))
	bk = Fn9644(m, GT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	if bk == qA {
		goto h
	}
	GU = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[280])))
	GV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(GV)+72))
	if qC == 0 {
		goto eB
	}
	GW = m.T0[qC].(func(*base.Module, int32, int32) int32)(m, bk, qB)
	a = m.M
	gI = GW
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gI
	if gI == 0 {
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qD {
		goto ba
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qE
	if qE != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ba:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gK
	GY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qF = Fn9645(m, GY, GZ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qF
	if qF == gK {
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qG = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qI = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qI {
		goto bc
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qJ
	if qJ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bc:
	qK = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[217])))
	Hb = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[333])))
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qL
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Hd = m.Env.PyDict_SetItem(m, Ha, Hb, Hc)
	a = m.M
	if Hd < qL {
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qM = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qM {
		goto bd
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qN
	if qN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bd:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	He = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9627(m, He)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9627(m, Hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9627(m, Hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dq
eD:
	bl = m.G1
	gQ = 0
	HA = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[334])))
	HB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[287])))
	HC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[217])))
	HD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[335])))
	gR = Fn9647(m, bl+827328, gQ, HA, gQ, HB, HC, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gR
	qP = 309
	if gR == gQ {
		i = qP
		j = p
		goto b
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	qQ = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[217])))
	HG = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[334])))
	HH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HI = m.Env.PyDict_SetItem(m, HF, HG, HH)
	a = m.M
	if HI < 0 {
		i = qP
		j = p
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qR = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < qR {
		goto be
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = qS
	if qS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
be:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ds
	bm = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[244])))
	HK = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[287])))
	HL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[217])))
	HM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[336])))
	gT = Fn9647(m, bm+827344, ds, HJ, ds, HK, HL, HM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gT
	qT = 342
	if gT == ds {
		i = qT
		j = p
		goto b
	}
	HN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gT)
	a = m.M
	qU = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[217])))
	HP = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[244])))
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HR = m.Env.PyDict_SetItem(m, HO, HP, HQ)
	a = m.M
	if HR < 0 {
		i = qT
		j = p
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qV {
		goto bf
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = qW
	if qW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bf:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	bn = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[247])))
	HT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[287])))
	HU = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[217])))
	HV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[337])))
	gV = Fn9647(m, bn+827360, dt, HS, dt, HT, HU, HV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV
	qX = 346
	if gV == dt {
		i = qX
		j = p
		goto b
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gV)
	a = m.M
	qY = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[217])))
	HY = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[247])))
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H0 = m.Env.PyDict_SetItem(m, HX, HY, HZ)
	a = m.M
	if H0 < 0 {
		i = qX
		j = p
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qZ = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < qZ {
		goto bg
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = q0
	if q0 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bg:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	q1 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[217])))
	H2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[245])))
	H3 = m.G5
	H4 = m.Env.PyDict_SetItem(m, H1, H2, H3)
	a = m.M
	if gX <= H4 {
		goto eE
	}
	c = gX
	d = 350
	e = 0
	f = p
	goto a
h:
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9627(m, Hh)
	a = m.M
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9627(m, Hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gO
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9627(m, Hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gO
	Hk = m.G4
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	Hm = Fn9651(m, bh, Hl)
	a = m.M
	if Hm != 0 {
		goto eF
	}
	qO = 305
eG:
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9654(m, bh, Hr, Hs, Ht)
	a = m.M
	cx = qO
	cy = p
	goto k
ex:
	GJ = m.Env.PyObject_GetAttr(m, bi, qm)
	a = m.M
	gB = GJ
	goto ey
ez:
	GP = m.Env.PyObject_GetAttr(m, bj, qr)
	a = m.M
	gD = GP
	goto eA
eB:
	GX = m.Env.PyObject_GetAttr(m, bk, qB)
	a = m.M
	gI = GX
	goto eC
eH:
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9627(m, Hu)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9627(m, Hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gP
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9627(m, Hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9654(m, bh, Hx, Hy, Hz)
	a = m.M
	goto eD
eF:
	dr = m.G1
	Fn9652(m, dr+59729, 305, dr+2501)
	a = m.M
	Fn9653(m, bh, b+48, b+56, b+52)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[217])))
	Ho = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[333])))
	Hp = m.G5
	Hq = m.Env.PyDict_SetItem(m, Hn, Ho, Hp)
	a = m.M
	if 0 <= Hq {
		goto eH
	}
	qO = 307
	goto eG
eE:
	bo = m.G1
	gY = 0
	H5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[338])))
	H6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[287])))
	H7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[217])))
	H8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[339])))
	gZ = Fn9647(m, bo+827376, gY, H5, gY, H6, H7, H8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gZ
	q2 = 352
	if gZ == gY {
		i = q2
		j = p
		goto b
	}
	H9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gZ)
	a = m.M
	q3 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[217])))
	Ib = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[338])))
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Id = m.Env.PyDict_SetItem(m, Ia, Ib, Ic)
	a = m.M
	if Id < 0 {
		i = q2
		j = p
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q4 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < q4 {
		goto bh
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = q5
	if q5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bh:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	bp = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[246])))
	If = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[287])))
	Ig = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[217])))
	Ih = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[340])))
	g1 = Fn9647(m, bp+827392, du, Ie, du, If, Ig, Ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g1
	q6 = 364
	if g1 == du {
		i = q6
		j = p
		goto b
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	q7 = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[217])))
	Ik = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[246])))
	Il = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Im = m.Env.PyDict_SetItem(m, Ij, Ik, Il)
	a = m.M
	if Im < 0 {
		i = q6
		j = p
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q8 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < q8 {
		goto bi
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = q9
	if q9 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bi:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	bq = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[248])))
	Io = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[287])))
	Ip = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[217])))
	Iq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[341])))
	g3 = Fn9647(m, bq+827408, dv, In, dv, Io, Ip, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	ra = 368
	if g3 == dv {
		i = ra
		j = p
		goto b
	}
	Ir = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	rb = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[217])))
	It = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[248])))
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Iv = m.Env.PyDict_SetItem(m, Is, It, Iu)
	a = m.M
	if Iv < 0 {
		i = ra
		j = p
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rc = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rc {
		goto bj
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rd
	if rd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bj:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	br = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[240])))
	Ix = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[287])))
	Iy = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[217])))
	Iz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[342])))
	g5 = Fn9647(m, br+827424, dw, Iw, dw, Ix, Iy, Iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g5
	re = 372
	if g5 == dw {
		i = re
		j = p
		goto b
	}
	IA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g5)
	a = m.M
	IB = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g6 = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(rf)+64)) = g6
	rg = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < rg {
		rh = rf
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = rg + 1
	IC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rh = IC
eI:
	ri = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[217])))
	IE = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[240])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, rh)
	a = m.M
	if IF < 0 {
		yZ = re
		goto bk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rj = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < rj {
		goto bl
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = rk
	if rk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bl:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	bs = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[241])))
	IH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[287])))
	II = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[217])))
	IJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[344])))
	g8 = Fn9647(m, bs+827440, dx, IG, dx, IH, II, IJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g8
	rl = 411
	if g8 == dx {
		i = rl
		j = p
		goto b
	}
	IK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
	a = m.M
	IL = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g9 = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(rm)+64)) = g9
	rn = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rn {
		ro = rm
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = rn + 1
	IM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ro = IM
eJ:
	rp = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[217])))
	IO = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[241])))
	IP = m.Env.PyDict_SetItem(m, IN, IO, ro)
	a = m.M
	if IP < 0 {
		yZ = rl
		goto bk
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rq = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < rq {
		goto bm
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = rr
	if rr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
bm:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	bt = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[242])))
	IR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[287])))
	IS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[217])))
	IT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[346])))
	hb = Fn9647(m, bt+827456, dy, IQ, dy, IR, IS, IT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	rs = 455
	if hb == dy {
		i = rs
		j = p
		goto b
	}
	IU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	IV = m.G1
	dz = 0
	IW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IX = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[347])))
	rt = m.Env.PyObject_CallObject(m, IX, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(IW)+56)) = rt
	if rt == dz {
		c = dz
		d = rs
		e = dz
		f = p
		goto a
	}
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[283])))
	hc = Fn9644(m, IZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	if hc != 0 {
		goto eK
	}
	l = 455
	n = 0
	o = 1
	goto c
bk:
	y0 = 0
	c = y0
	d = yZ
	e = y0
	f = p
	goto a
eK:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I0 = *(*int32)(unsafe.Add(a, uint32(hd)+56))
	*(*int32)(unsafe.Add(a, uint32(I0)+8)) = hc
	I1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(hd)+72)) = I1 + 5390
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	dA = 1
	ru = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[217])))
	I3 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[242])))
	I4 = m.Env.PyDict_SetItem(m, I2, I3, hd)
	a = m.M
	if !(he <= I4) {
		c = he
		d = 455
		e = 0
		f = dA
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rv = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < rv {
		goto bn
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = rw
	if rw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bn:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[220])))
	rx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[348])))
	I6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[287])))
	I7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[349])))
	bu = Fn9648(m, dB, I5, rx, rx, I6, I7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	if bu == dB {
		yX = dB
		yY = dA
		goto bo
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	I9 = m.G11
	Ja = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[350])))
	if I8 != I9 {
		goto eL
	}
	Jb = m.G10
	Jc = m.Env.PyDict_SetItem(m, bu, ry, Jb)
	a = m.M
	rz = Jc
eM:
	rA = 0
	if rA <= rz {
		goto eN
	}
	c = rA
	d = 492
	e = 0
	f = dA
	goto a
bo:
	c = yX
	d = 487
	e = 0
	f = yY
	goto a
eL:
	Jd = m.G10
	Je = m.Env.PyObject_SetItem(m, bu, ry, Jd)
	a = m.M
	rz = Je
	goto eM
eN:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jf = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	Jg = m.G11
	Jh = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[351])))
	if Jf != Jg {
		goto eO
	}
	Ji = m.G10
	Jj = m.Env.PyDict_SetItem(m, hg, rB, Ji)
	a = m.M
	rC = Jj
eP:
	rD = 0
	if rD <= rC {
		goto eQ
	}
	c = rD
	d = 493
	e = 0
	f = dA
	goto a
eO:
	Jk = m.G10
	Jl = m.Env.PyObject_SetItem(m, hg, rB, Jk)
	a = m.M
	rC = Jl
	goto eP
eQ:
	hh = 0
	bv = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[352])))
	Jn = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[287])))
	Jo = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[217])))
	Jp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[353])))
	hi = Fn9647(m, bv+827472, hh, Jm, hh, Jn, Jo, Jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	if hi == 0 {
		l = 495
		n = hh
		o = 1
		goto c
	}
	Jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hj = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(Js)+64)) = hj
	rE = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < rE {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = rE + 1
eR:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jt = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	Ju = m.G11
	Jv = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[355])))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Jt != Ju {
		goto eS
	}
	Jw = m.Env.PyDict_SetItem(m, hk, rF, rG)
	a = m.M
	rH = Jw
eT:
	rI = 0
	if rI <= rH {
		goto eU
	}
	c = rI
	d = 495
	e = 0
	f = 1
	goto a
eS:
	Jx = m.Env.PyObject_SetItem(m, hk, rF, rG)
	a = m.M
	rH = Jx
	goto eT
eU:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rJ = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < rJ {
		goto bp
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = rK
	if rK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bp:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	bw = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[356])))
	Jz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[287])))
	JA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[217])))
	JB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[357])))
	hm = Fn9647(m, bw+827488, dD, Jy, dD, Jz, JA, JB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	if hm == 0 {
		l = 509
		n = dD
		o = 1
		goto c
	}
	JC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	JD = m.G1
	dE = 0
	JE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JF = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[358])))
	rL = m.Env.PyObject_CallObject(m, JF, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(JE)+56)) = rL
	aw = 1
	ax = 509
	if rL == 0 {
		c = dE
		d = ax
		e = 0
		f = aw
		goto a
	}
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[257])))
	bx = Fn9644(m, JH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	if bx == 0 {
		c = dE
		d = ax
		e = 0
		f = aw
		goto a
	}
	JI = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[359])))
	JJ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(JJ)+72))
	if rN == 0 {
		goto eV
	}
	JK = m.T0[rN].(func(*base.Module, int32, int32) int32)(m, bx, rM)
	a = m.M
	ay = JK
eW:
	if ay != 0 {
		goto eX
	}
	c = dE
	d = ax
	e = 0
	f = aw
	goto a
eV:
	JL = m.Env.PyObject_GetAttr(m, bx, rM)
	a = m.M
	ay = JL
	goto eW
eX:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rO = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < rO {
		goto bq
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = rP
	if rP != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bq:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rQ
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[360])))
	rR = Fn9656(m, ay, JN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rR
	if rR == 0 {
		c = ay
		d = ax
		e = rQ
		f = aw
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rS {
		goto br
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rT
	if rT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
br:
	JO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+56))
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(JP)+8)) = JQ
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[257])))
	by = Fn9644(m, JS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	if by == 0 {
		c = ho
		d = ax
		e = 0
		f = aw
		goto a
	}
	JT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[324])))
	JU = *(*int32)(unsafe.Add(a, uint32(by)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(JU)+72))
	if rV == 0 {
		goto eY
	}
	JV = m.T0[rV].(func(*base.Module, int32, int32) int32)(m, by, rU)
	a = m.M
	hp = JV
eZ:
	if hp != 0 {
		goto e0
	}
	c = ho
	d = ax
	e = 0
	f = aw
	goto a
eY:
	JW = m.Env.PyObject_GetAttr(m, by, rU)
	a = m.M
	hp = JW
	goto eZ
e0:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rW = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rW {
		goto bs
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rX
	if rX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JX = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	*(*int32)(unsafe.Add(a, uint32(JX)+12)) = hp
	JY = m.G2
	*(*int32)(unsafe.Add(a, uint32(dF)+72)) = JY + 5391
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JZ = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	J0 = m.G11
	J1 = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[361])))
	if JZ != J0 {
		goto e1
	}
	J2 = m.Env.PyDict_SetItem(m, hr, rY, dF)
	a = m.M
	rZ = J2
e2:
	hs = 0
	if rZ < hs {
		c = hs
		d = ax
		e = hs
		f = aw
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r0 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < r0 {
		goto bt
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = r1
	if r1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bt:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	bz = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[362])))
	J5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[287])))
	J6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[217])))
	J7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[363])))
	hu = Fn9647(m, bz+827504, dG, J4, dG, J5, J6, J7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hu
	if hu != 0 {
		goto e3
	}
	l = 525
	n = dG
	o = 1
	goto c
e1:
	J3 = m.Env.PyObject_SetItem(m, hr, rY, dF)
	a = m.M
	rZ = J3
	goto e2
e3:
	J8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J9 = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	Ka = m.G11
	Kb = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[364])))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J9 != Ka {
		goto e4
	}
	Kc = m.Env.PyDict_SetItem(m, hv, r2, r3)
	a = m.M
	r4 = Kc
e5:
	r5 = 0
	if r5 <= r4 {
		goto e6
	}
	c = r5
	d = 525
	e = 0
	f = 1
	goto a
e4:
	Kd = m.Env.PyObject_SetItem(m, hv, r2, r3)
	a = m.M
	r4 = Kd
	goto e5
e6:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r6 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < r6 {
		goto bu
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = r7
	if r7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
bu:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	bA = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[365])))
	Kf = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[287])))
	Kg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[217])))
	Kh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[366])))
	hx = Fn9647(m, bA+827520, dH, Ke, dH, Kf, Kg, Kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hx
	if hx == 0 {
		l = 534
		n = dH
		o = 1
		goto c
	}
	Ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kj = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	Kk = m.G11
	Kl = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[367])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Kj != Kk {
		goto e7
	}
	Km = m.Env.PyDict_SetItem(m, hy, r8, r9)
	a = m.M
	sa = Km
e8:
	sb = 0
	if sb <= sa {
		goto e9
	}
	c = sb
	d = 534
	e = 0
	f = 1
	goto a
e7:
	Kn = m.Env.PyObject_SetItem(m, hy, r8, r9)
	a = m.M
	sa = Kn
	goto e8
e9:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sc = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < sc {
		goto bv
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = sd
	if sd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
bv:
	se = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = se
	sf = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[348])))
	Kp = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[220])))
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kr = m.G8
	hA = Fn9649(m, Kr, Ko, Kp, Kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hA
	if hA == 0 {
		l = 487
		n = se
		o = 1
		goto c
	}
	Ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
	a = m.M
	sg = 0
	sh = 1
	si = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[217])))
	Ku = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[348])))
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kw = m.Env.PyDict_SetItem(m, Kt, Ku, Kv)
	a = m.M
	if Kw < sg {
		yX = sg
		yY = sh
		goto bo
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sj = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < sj {
		goto bw
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = sk
	if sk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bw:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sl
	hC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sm = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < sm {
		goto bx
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = sn
	if sn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bx:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hD
	dI = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[220])))
	so = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[368])))
	Ky = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[287])))
	Kz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[369])))
	sp = Fn9648(m, hD, Kx, so, so, Ky, Kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sp
	if sp == hD {
		yV = sl
		yW = sh
		goto by
	}
	hE = 0
	bB = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[370])))
	KB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[287])))
	KC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[217])))
	KD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[371])))
	hF = Fn9647(m, bB+827536, hE, KA, hE, KB, KC, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF
	if hF != 0 {
		goto fa
	}
	l = 549
	n = hE
	o = 1
	goto c
by:
	c = yV
	d = 541
	e = 0
	f = yW
	goto a
fa:
	KE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
	a = m.M
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(KG)+64)) = hG
	sq = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < sq {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = sq + 1
fb:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KH = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	KI = m.G11
	KJ = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[355])))
	ss = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KH != KI {
		goto fc
	}
	KK = m.Env.PyDict_SetItem(m, hH, sr, ss)
	a = m.M
	st = KK
fd:
	su = 0
	if su <= st {
		goto fe
	}
	c = su
	d = 549
	e = 0
	f = 1
	goto a
fc:
	KL = m.Env.PyObject_SetItem(m, hH, sr, ss)
	a = m.M
	st = KL
	goto fd
fe:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sv = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < sv {
		goto bz
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = sw
	if sw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
bz:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dJ
	bC = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[373])))
	KN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[287])))
	KO = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[217])))
	KP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[374])))
	hJ = Fn9647(m, bC+827552, dJ, KM, dJ, KN, KO, KP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hJ
	if hJ == 0 {
		l = 560
		n = dJ
		o = 1
		goto c
	}
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KR = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	KS = m.G11
	KT = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[375])))
	sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KR != KS {
		goto ff
	}
	KU = m.Env.PyDict_SetItem(m, hK, sx, sy)
	a = m.M
	sz = KU
fg:
	sA = 0
	if sA <= sz {
		goto fh
	}
	c = sA
	d = 560
	e = 0
	f = 1
	goto a
ff:
	KV = m.Env.PyObject_SetItem(m, hK, sx, sy)
	a = m.M
	sz = KV
	goto fg
fh:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sB = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < sB {
		goto bA
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = sC
	if sC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bA:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK
	bD = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[376])))
	KX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[287])))
	KY = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[217])))
	KZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[377])))
	hM = Fn9647(m, bD+827568, dK, KW, dK, KX, KY, KZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hM
	if hM == 0 {
		l = 564
		n = dK
		o = 1
		goto c
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hM)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K1 = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	K2 = m.G11
	K3 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[378])))
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K1 != K2 {
		goto fi
	}
	K4 = m.Env.PyDict_SetItem(m, hN, sD, sE)
	a = m.M
	sF = K4
fj:
	sG = 0
	if sG <= sF {
		goto fk
	}
	c = sG
	d = 564
	e = 0
	f = 1
	goto a
fi:
	K5 = m.Env.PyObject_SetItem(m, hN, sD, sE)
	a = m.M
	sF = K5
	goto fj
fk:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sH = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < sH {
		goto bB
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = sI
	if sI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
bB:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	bE = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[379])))
	K7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[287])))
	K8 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[217])))
	K9 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[380])))
	hP = Fn9647(m, bE+827584, dL, K6, dL, K7, K8, K9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hP
	if hP == 0 {
		l = 585
		n = dL
		o = 1
		goto c
	}
	La = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Lb = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	Lc = m.G11
	Ld = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[381])))
	sK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Lb != Lc {
		goto fl
	}
	Le = m.Env.PyDict_SetItem(m, hQ, sJ, sK)
	a = m.M
	sL = Le
fm:
	sM = 0
	if sM <= sL {
		goto fn
	}
	c = sM
	d = 585
	e = 0
	f = 1
	goto a
fl:
	Lf = m.Env.PyObject_SetItem(m, hQ, sJ, sK)
	a = m.M
	sL = Lf
	goto fm
fn:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sN = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < sN {
		goto bC
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = sO
	if sO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
bC:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	bF = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[382])))
	Lh = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[287])))
	Li = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[217])))
	Lj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[383])))
	hS = Fn9647(m, bF+827600, dM, Lg, dM, Lh, Li, Lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hS
	if hS == 0 {
		l = 591
		n = dM
		o = 1
		goto c
	}
	Lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ll = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	Lm = m.G11
	Ln = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[384])))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ll != Lm {
		goto fo
	}
	Lo = m.Env.PyDict_SetItem(m, hT, sP, sQ)
	a = m.M
	sR = Lo
fp:
	sS = 0
	if sS <= sR {
		goto fq
	}
	c = sS
	d = 591
	e = 0
	f = 1
	goto a
fo:
	Lp = m.Env.PyObject_SetItem(m, hT, sP, sQ)
	a = m.M
	sR = Lp
	goto fp
fq:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sT = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < sT {
		goto bD
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = sU
	if sU != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
bD:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	bG = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[385])))
	Lr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[287])))
	Ls = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[217])))
	Lt = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[386])))
	hV = Fn9647(m, bG+827616, dN, Lq, dN, Lr, Ls, Lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	if hV == 0 {
		l = 596
		n = dN
		o = 1
		goto c
	}
	Lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Lv = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	Lw = m.G11
	Lx = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[364])))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Lv != Lw {
		goto fr
	}
	Ly = m.Env.PyDict_SetItem(m, hW, sV, sW)
	a = m.M
	sX = Ly
fs:
	sY = 0
	if sY <= sX {
		goto ft
	}
	c = sY
	d = 596
	e = 0
	f = 1
	goto a
fr:
	Lz = m.Env.PyObject_SetItem(m, hW, sV, sW)
	a = m.M
	sX = Lz
	goto fs
ft:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sZ = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < sZ {
		goto bE
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = s0
	if s0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
bE:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	bH = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[387])))
	LB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[287])))
	LC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[217])))
	LD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[388])))
	hY = Fn9647(m, bH+827632, dO, LA, dO, LB, LC, LD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	if hY == 0 {
		l = 603
		n = dO
		o = 1
		goto c
	}
	LE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LF = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	LG = m.G11
	LH = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[303])))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if LF != LG {
		goto fu
	}
	LI = m.Env.PyDict_SetItem(m, hZ, s1, s2)
	a = m.M
	s3 = LI
fv:
	s4 = 0
	if s4 <= s3 {
		goto fw
	}
	c = s4
	d = 603
	e = 0
	f = 1
	goto a
fu:
	LJ = m.Env.PyObject_SetItem(m, hZ, s1, s2)
	a = m.M
	s3 = LJ
	goto fv
fw:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s5 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < s5 {
		goto bF
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = s6
	if s6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bF:
	s7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s7
	s8 = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[368])))
	LL = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[220])))
	LM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LN = m.G8
	h1 = Fn9649(m, LN, LK, LL, LM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		l = 541
		n = s7
		o = 1
		goto c
	}
	LO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	s9 = 0
	dP = 1
	ta = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[217])))
	LQ = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[368])))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LS = m.Env.PyDict_SetItem(m, LP, LQ, LR)
	a = m.M
	if LS < s9 {
		yV = s9
		yW = dP
		goto by
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tb = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < tb {
		goto bG
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = tc
	if tc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	td = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < td {
		goto bH
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = te
	if te != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
bH:
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tf
	h4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	h5 = 612
	if h4 == tf {
		i = h5
		j = dP
		goto b
	}
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[389])))
	LV = m.G5
	LW = m.Env.PyDict_SetItem(m, h4, LU, LV)
	a = m.M
	if LW < 0 {
		i = h5
		j = dP
		goto b
	}
	LX = m.G1
	h6 = 0
	LY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LZ = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[390])))
	L0 = m.G9
	L3 = m.Env.PyDict_SetItem(m, LY, LZ, L0)
	a = m.M
	if L3 < h6 {
		c = h6
		d = h5
		e = h6
		f = dP
		goto a
	}
	h7 = 0
	bI = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[236])))
	L6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[287])))
	Ma = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[217])))
	Mb = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[391])))
	h8 = Fn9647(m, bI+827648, h7, L4, h7, L6, Ma, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h8
	if h8 == 0 {
		l = 612
		n = h7
		o = 1
		goto c
	}
	Mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h8)
	a = m.M
	Md = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(tg)+64)) = h9
	th = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < th {
		ti = tg
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = th + 1
	Me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ti = Me
fx:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ti)+68)) = ia
	tj = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < tj {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = tj + 1
	ib = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tk = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < tk {
		goto u
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = tl
	if tl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
u:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	tm = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[217])))
	Mg = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[236])))
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mi = m.Env.PyDict_SetItem(m, Mf, Mg, Mh)
	a = m.M
	if !(ic <= Mi) {
		c = ic
		d = 612
		e = 0
		f = 1
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tn = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < tn {
		goto bI
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = to
	if to != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
bI:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[257])))
	bJ = Fn9644(m, Mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	if bJ == ie {
		yU = ie
		goto fy
	}
	Ml = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[359])))
	Mm = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(Mm)+72))
	if tq == 0 {
		goto fz
	}
	Mn = m.T0[tq].(func(*base.Module, int32, int32) int32)(m, bJ, tp)
	a = m.M
	ig = Mn
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	tr = 674
	if ig == 0 {
		goto bJ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ts = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ts {
		goto bK
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = tt
	if tt != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
bK:
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tu
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Mr = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[393])))
	tv = Fn9658(m, Mq, Mr)
	a = m.M
	if tv < tu {
		i = tr
		j = 1
		goto b
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tw = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < tw {
		goto bL
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = tx
	if tx != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
bL:
	ty = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ty
	if tv != 0 {
		goto bM
	}
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[268])))
	bK = Fn9644(m, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	if bK == 0 {
		goto bJ
	}
	Mu = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[394])))
	Mv = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(Mv)+72))
	if tA == 0 {
		goto fB
	}
	Mw = m.T0[tA].(func(*base.Module, int32, int32) int32)(m, bK, tz)
	a = m.M
	ij = Mw
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ij
	if ij != 0 {
		goto fD
	}
	yU = 0
fy:
	l = 674
	n = yU
	o = 1
	goto c
fz:
	Mo = m.Env.PyObject_GetAttr(m, bJ, tp)
	a = m.M
	ig = Mo
	goto fA
bJ:
	ao = 0
	ap = tr
	goto j
l:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = t7
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[255])))
	bO = Fn9644(m, M5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	if bO != 0 {
		goto fE
	}
	ao = t7
	ap = 760
	goto j
bN:
	m.Env.X_Py_Dealloc(m, t5)
	a = m.M
	bN = t6
	goto l
fF:
	MG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[257])))
	iq = Fn9644(m, MH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq != 0 {
		goto fG
	}
	x = 683
	y = 0
	z = 1
	A = in
	goto g
bM:
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[236])))
	io = Fn9644(m, MC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io != 0 {
		goto fH
	}
	l = 677
	n = ty
	o = 1
	goto c
fB:
	Mx = m.Env.PyObject_GetAttr(m, bK, tz)
	a = m.M
	ij = Mx
	goto fC
fD:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tB = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < tB {
		goto bO
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = tC
	if tC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
bO:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = il
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MA = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[395])))
	tD = Fn9659(m, Mz, MA)
	a = m.M
	if !(il <= tD) {
		c = il
		d = 674
		e = 0
		f = 1
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < tE {
		goto bP
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = tF
	if tF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
bP:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if tD == in {
		goto fF
	}
	goto bM
fH:
	tG = 0
	tH = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[217])))
	ME = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[237])))
	MF = m.Env.PyDict_SetItem(m, MD, ME, io)
	a = m.M
	if !(tG <= MF) {
		c = tG
		d = 677
		e = 0
		f = 1
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(ip)))
	if !(tI <= 1073741823) {
		bN = b + 56
		goto l
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = tJ
	tK = b + 56
	if tJ == 0 {
		t5 = ip
		t6 = tK
		goto bN
	}
	bN = tK
	goto l
fG:
	tL = 1
	tM = 683
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[396])))
	tN = m.Env.PyObject_HasAttrWithError(m, iq, MJ)
	a = m.M
	if tN == -1 {
		cx = tM
		cy = tL
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tO = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < tO {
		goto bQ
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = tP
	if tP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bQ:
	MK = m.G10
	ML = m.G9
	if tN != 0 {
		goto fI
	}
	bL = MK
fJ:
	tQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < tQ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = tQ + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	is = 0
	tR = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[217])))
	MN = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[397])))
	MO = m.Env.PyDict_SetItem(m, MM, MN, bL)
	a = m.M
	if MO < is {
		c = is
		d = tM
		e = is
		f = tL
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tS = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < tS {
		goto bR
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = tT
	if tT != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bR:
	tU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tU
	iu = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	if iu != 0 {
		goto fL
	}
	l = 685
	n = tU
	o = 1
	goto c
fI:
	bL = ML
	goto fJ
fL:
	iv = 1
	iw = 685
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[389])))
	MR = m.G5
	MS = m.Env.PyDict_SetItem(m, iu, MQ, MR)
	a = m.M
	if MS < 0 {
		i = iw
		j = iv
		goto b
	}
	bM = m.G1
	ix = 0
	MT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[237])))
	MU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[287])))
	MV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[217])))
	MW = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[398])))
	iy = Fn9647(m, bM+827664, ix, MT, ix, MU, MV, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iy
	if iy == ix {
		i = iw
		j = iv
		goto b
	}
	MX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	MY = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iz = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(tV)+64)) = iz
	tW = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < tW {
		tX = tV
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(iz))) = tW + 1
	MZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tX = MZ
fM:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(tX)+68)) = iA
	tY = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < tY {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = tY + 1
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tZ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < tZ {
		goto v
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = t0
	if t0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
v:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	t1 = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[217])))
	M1 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[237])))
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	M3 = m.Env.PyDict_SetItem(m, M0, M1, M2)
	a = m.M
	if M3 < dQ {
		c = dQ
		d = iw
		e = dQ
		f = iv
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t2 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if !(t2 <= 1073741823) {
		bN = b + 52
		goto l
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = t3
	t4 = b + 52
	if t3 != 0 {
		bN = t4
		goto l
	}
	t5 = iC
	t6 = t4
	goto bN
fE:
	M6 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[400])))
	M7 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(M7)+72))
	if t9 == 0 {
		goto fN
	}
	M8 = m.T0[t9].(func(*base.Module, int32, int32) int32)(m, bO, t8)
	a = m.M
	iD = M8
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	if iD != 0 {
		goto fP
	}
	l = 760
	n = 0
	o = 1
	goto c
fN:
	M9 = m.Env.PyObject_GetAttr(m, bO, t8)
	a = m.M
	iD = M9
	goto fO
fP:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ua = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ua {
		goto bS
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = ub
	if ub != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
bS:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	Na = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Na
	iG = 1
	uc = m.Env.PyTuple_FromArray(m, b+64, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uc
	ud = 760
	if uc == 0 {
		c = iF
		d = ud
		e = 0
		f = iG
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ue = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < ue {
		goto bT
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = uf
	if uf != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
bT:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	ug = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ug {
		uh = dR
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ug + 1
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uh = Nb
fQ:
	ui = 0
	g = Fn9660(m, uh)
	a = m.M
	if g == ui {
		c = iF
		d = ud
		e = ui
		f = iG
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uj = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < uj {
		goto bU
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = uk
	if uk != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
bU:
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ul
	iJ = Fn9661(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		x = 760
		y = ul
		z = 1
		A = g
		goto g
	}
	iK = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[238])))
	Nc = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[287])))
	Nd = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[401])))
	iL = Fn9648(m, iJ, g, um, um, Nc, Nd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iL
	h = 1
	dS = 760
	if iL == 0 {
		kx = dS
		ky = h
		kz = g
		goto w
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g == iM {
		dT = iM
		goto bV
	}
	un = 0
	Ne = m.G1
	Nf = m.Env.PyDict_SetItemString(m, iL, Ne+84701, iM)
	a = m.M
	if un <= Nf {
		goto fR
	}
	c = g
	d = dS
	e = un
	f = h
	goto a
w:
	c = kz
	d = kx
	e = 0
	f = ky
	goto a
bV:
	uo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < uo {
		goto bW
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = up
	if up != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Nh = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	Ni = m.G11
	Nj = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[402])))
	if Nh != Ni {
		goto fS
	}
	Nk = m.G10
	Nl = m.Env.PyDict_SetItem(m, iN, uq, Nk)
	a = m.M
	ur = Nl
fT:
	iO = 0
	if iO <= ur {
		goto fU
	}
	c = g
	d = 765
	e = iO
	f = h
	goto a
fR:
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dT = Ng
	goto bV
fS:
	Nm = m.G10
	Nn = m.Env.PyObject_SetItem(m, iN, uq, Nm)
	a = m.M
	ur = Nn
	goto fT
fU:
	iP = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iP
	if iP == 0 {
		kw = iO
		goto x
	}
	us = 0
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[389])))
	Nq = m.G5
	Nr = m.Env.PyDict_SetItem(m, iP, Np, Nq)
	a = m.M
	if Nr < us {
		kw = us
		goto x
	}
	dU = 0
	bP = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[403])))
	Nt = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[287])))
	Nu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[217])))
	Nv = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[404])))
	F = Fn9647(m, bP+827680, dU, Ns, dU, Nt, Nu, Nv)
	a = m.M
	if F == dU {
		kw = dU
		goto x
	}
	Nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	Nx = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = iQ
	ut = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < ut {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ut + 1
fV:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = iR
	uu = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < uu {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = uu + 1
	iS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uv = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < uv {
		goto y
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = uw
	if uw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Ny = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	Nz = m.G11
	NA = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[355])))
	if Ny != Nz {
		goto fW
	}
	NB = m.Env.PyDict_SetItem(m, iT, ux, F)
	a = m.M
	uy = NB
fX:
	if 0 <= uy {
		goto fY
	}
	c = g
	d = 767
	e = F
	f = h
	goto a
x:
	c = g
	d = 767
	e = kw
	f = h
	goto a
fW:
	NC = m.Env.PyObject_SetItem(m, iT, ux, F)
	a = m.M
	uy = NC
	goto fX
fY:
	uz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < uz {
		goto bX
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = uA
	if uA != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bX:
	uB = 0
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[270])))
	P = Fn9644(m, NE)
	a = m.M
	if P == uB {
		goto bY
	}
	NF = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[406])))
	NG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	uD = *(*int32)(unsafe.Add(a, uint32(NG)+72))
	if uD == 0 {
		goto fZ
	}
	NH = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, P, uC)
	a = m.M
	iU = NH
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	if iU != 0 {
		goto f1
	}
	c = g
	d = 784
	e = P
	f = h
	goto a
bY:
	c = g
	d = 784
	e = uB
	f = h
	goto a
fZ:
	NI = m.Env.PyObject_GetAttr(m, P, uC)
	a = m.M
	iU = NI
	goto f0
f1:
	uE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < uE {
		goto bZ
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = uF
	if uF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bZ:
	NJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = Fn9662(m, NJ)
	a = m.M
	if az == 0 {
		goto bY
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uG = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < uG {
		goto b0
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = uH
	if uH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	NK = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	NL = m.G11
	NM = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[407])))
	if NK != NL {
		goto f2
	}
	NN = m.Env.PyDict_SetItem(m, iW, uI, az)
	a = m.M
	uJ = NN
f3:
	if 0 <= uJ {
		goto f4
	}
	c = g
	d = 784
	e = az
	f = h
	goto a
f2:
	NO = m.Env.PyObject_SetItem(m, iW, uI, az)
	a = m.M
	uJ = NO
	goto f3
f4:
	uK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uK {
		goto b1
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uL
	if uL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b1:
	iX = 0
	bQ = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[408])))
	NQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[287])))
	NR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[217])))
	NS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[409])))
	Q = Fn9647(m, bQ+827696, iX, NP, iX, NQ, NR, NS)
	a = m.M
	if Q == 0 {
		c = g
		d = 786
		e = iX
		f = h
		goto a
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	NU = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	NV = m.G11
	NW = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[410])))
	if NU != NV {
		goto f5
	}
	NX = m.Env.PyDict_SetItem(m, iY, uM, Q)
	a = m.M
	uN = NX
f6:
	if 0 <= uN {
		goto f7
	}
	c = g
	d = 786
	e = Q
	f = h
	goto a
f5:
	NY = m.Env.PyObject_SetItem(m, iY, uM, Q)
	a = m.M
	uN = NY
	goto f6
f7:
	uO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < uO {
		goto b2
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uP
	if uP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b2:
	iZ = 0
	bR = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[411])))
	N0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[287])))
	N1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[217])))
	N2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[412])))
	R = Fn9647(m, bR+827712, iZ, NZ, iZ, N0, N1, N2)
	a = m.M
	if R == 0 {
		c = g
		d = 792
		e = iZ
		f = h
		goto a
	}
	N3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N4 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	N5 = m.G11
	N6 = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[413])))
	if N4 != N5 {
		goto f8
	}
	N7 = m.Env.PyDict_SetItem(m, i0, uQ, R)
	a = m.M
	uR = N7
f9:
	if 0 <= uR {
		goto ga
	}
	c = g
	d = 792
	e = R
	f = h
	goto a
f8:
	N8 = m.Env.PyObject_SetItem(m, i0, uQ, R)
	a = m.M
	uR = N8
	goto f9
ga:
	uS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uS {
		goto b3
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uT
	if uT != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
b3:
	i1 = 0
	bS = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[414])))
	Oa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[287])))
	Ob = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[217])))
	Oc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[415])))
	S = Fn9647(m, bS+827728, i1, N9, i1, Oa, Ob, Oc)
	a = m.M
	if S == 0 {
		c = g
		d = 813
		e = i1
		f = h
		goto a
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Oe = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	Of = m.G11
	Og = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[381])))
	if Oe != Of {
		goto gb
	}
	Oh = m.Env.PyDict_SetItem(m, i2, uU, S)
	a = m.M
	uV = Oh
gc:
	if 0 <= uV {
		goto gd
	}
	c = g
	d = 813
	e = S
	f = h
	goto a
gb:
	Oi = m.Env.PyObject_SetItem(m, i2, uU, S)
	a = m.M
	uV = Oi
	goto gc
gd:
	uW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < uW {
		goto b4
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = uX
	if uX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b4:
	i3 = 0
	bT = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[416])))
	Ok = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[287])))
	Ol = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[217])))
	Om = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[417])))
	T = Fn9647(m, bT+827744, i3, Oj, i3, Ok, Ol, Om)
	a = m.M
	if T == 0 {
		c = g
		d = 818
		e = i3
		f = h
		goto a
	}
	On = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Oo = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	Op = m.G11
	Oq = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[384])))
	if Oo != Op {
		goto ge
	}
	Or = m.Env.PyDict_SetItem(m, i4, uY, T)
	a = m.M
	uZ = Or
gf:
	if 0 <= uZ {
		goto gg
	}
	c = g
	d = 818
	e = T
	f = h
	goto a
ge:
	Os = m.Env.PyObject_SetItem(m, i4, uY, T)
	a = m.M
	uZ = Os
	goto gf
gg:
	u0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < u0 {
		goto b5
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = u1
	if u1 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b5:
	i5 = 0
	bU = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[418])))
	Ou = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[287])))
	Ov = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[217])))
	Ow = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[419])))
	U = Fn9647(m, bU+827760, i5, Ot, i5, Ou, Ov, Ow)
	a = m.M
	if U == 0 {
		c = g
		d = 822
		e = i5
		f = h
		goto a
	}
	Ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Oy = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	Oz = m.G11
	OA = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[303])))
	if Oy != Oz {
		goto gh
	}
	OB = m.Env.PyDict_SetItem(m, i6, u2, U)
	a = m.M
	u3 = OB
gi:
	if 0 <= u3 {
		goto gj
	}
	c = g
	d = 822
	e = U
	f = h
	goto a
gh:
	OC = m.Env.PyObject_SetItem(m, i6, u2, U)
	a = m.M
	u3 = OC
	goto gi
gj:
	u4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < u4 {
		goto b6
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = u5
	if u5 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b6:
	i7 = 0
	bV = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[420])))
	OE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[287])))
	OF = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[217])))
	OG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[421])))
	V = Fn9647(m, bV+827776, i7, OD, i7, OE, OF, OG)
	a = m.M
	if V == 0 {
		c = g
		d = 825
		e = i7
		f = h
		goto a
	}
	OH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	OI = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	OJ = m.G11
	OK = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[367])))
	if OI != OJ {
		goto gk
	}
	OL = m.Env.PyDict_SetItem(m, i8, u6, V)
	a = m.M
	u7 = OL
gl:
	if 0 <= u7 {
		goto gm
	}
	c = g
	d = 825
	e = V
	f = h
	goto a
gk:
	OM = m.Env.PyObject_SetItem(m, i8, u6, V)
	a = m.M
	u7 = OM
	goto gl
gm:
	u8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < u8 {
		goto b7
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = u9
	if u9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	i9 = 0
	bW = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[422])))
	OO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[287])))
	OP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[217])))
	OQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[423])))
	W = Fn9647(m, bW+827792, i9, ON, i9, OO, OP, OQ)
	a = m.M
	if W == 0 {
		c = g
		d = 835
		e = i9
		f = h
		goto a
	}
	OR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+48))
	OS = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	OT = m.G11
	OU = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[364])))
	if OS != OT {
		goto gn
	}
	OV = m.Env.PyDict_SetItem(m, ja, va, W)
	a = m.M
	vb = OV
gp:
	if 0 <= vb {
		goto gq
	}
	c = g
	d = 835
	e = W
	f = h
	goto a
gn:
	OW = m.Env.PyObject_SetItem(m, ja, va, W)
	a = m.M
	vb = OW
	goto gp
gq:
	vc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < vc {
		goto b8
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = vd
	if vd != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b8:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	bX = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[424])))
	OY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[287])))
	OZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[217])))
	O0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[425])))
	aJ = Fn9647(m, bX+827808, dV, OX, dV, OY, OZ, O0)
	a = m.M
	if aJ == 0 {
		c = g
		d = 838
		e = dV
		f = h
		goto a
	}
	O1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O2
	O3 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[299])))
	aA = Fn9646(m, O4, b+68, -2147483647)
	a = m.M
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9627(m, O5)
	a = m.M
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < vf {
		goto b9
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = vg
	if vg != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b9:
	if aA == 0 {
		c = g
		d = 838
		e = ve
		f = h
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O6 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	O7 = m.G11
	O8 = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[426])))
	if O6 != O7 {
		goto gr
	}
	O9 = m.Env.PyDict_SetItem(m, jb, vh, aA)
	a = m.M
	vi = O9
gs:
	if 0 <= vi {
		goto gt
	}
	c = g
	d = 838
	e = aA
	f = h
	goto a
gr:
	Pa = m.Env.PyObject_SetItem(m, jb, vh, aA)
	a = m.M
	vi = Pa
	goto gs
gt:
	vj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < vj {
		goto ca
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = vk
	if vk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ca:
	dW = 0
	bY = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[427])))
	Pc = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[287])))
	Pd = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[217])))
	Pe = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[428])))
	jc = Fn9647(m, bY+827824, dW, Pb, dW, Pc, Pd, Pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jc
	if jc == dW {
		yT = dW
		goto cb
	}
	Pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	vl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vl
	Pg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Pg
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[299])))
	aB = Fn9646(m, Pi, b+68, -2147483647)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vm = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < vm {
		goto cc
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = vn
	if vn != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cc:
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vo
	if aB == vo {
		yT = vl
		goto cb
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Pj = *(*int32)(unsafe.Add(a, uint32(je)+4))
	Pk = m.G11
	Pl = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[429])))
	if Pj != Pk {
		goto gu
	}
	Pm = m.Env.PyDict_SetItem(m, je, vp, aB)
	a = m.M
	vq = Pm
gv:
	if 0 <= vq {
		goto gw
	}
	c = g
	d = 842
	e = aB
	f = h
	goto a
cb:
	c = g
	d = 842
	e = yT
	f = h
	goto a
gu:
	Pn = m.Env.PyObject_SetItem(m, je, vp, aB)
	a = m.M
	vq = Pn
	goto gv
gw:
	vr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vr {
		goto cd
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vs
	if vs != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cd:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	b0 = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[430])))
	Pp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[287])))
	Pq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[217])))
	Pr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[431])))
	aK = Fn9647(m, b0+827840, bZ, Po, bZ, Pp, Pq, Pr)
	a = m.M
	if aK == bZ {
		yS = bZ
		goto ce
	}
	Ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Pt
	Pu = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[299])))
	aC = Fn9646(m, Pv, b+68, -2147483647)
	a = m.M
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9627(m, Pw)
	a = m.M
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vt
	vu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vu {
		goto cf
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vv
	if vv != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cf:
	if aC == 0 {
		yS = vt
		goto ce
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Px = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	Py = m.G11
	Pz = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[389])))
	if Px != Py {
		goto gx
	}
	PA = m.Env.PyDict_SetItem(m, jf, vw, aC)
	a = m.M
	vx = PA
gy:
	if 0 <= vx {
		goto gz
	}
	c = g
	d = 846
	e = aC
	f = h
	goto a
ce:
	c = g
	d = 846
	e = yS
	f = h
	goto a
gx:
	PB = m.Env.PyObject_SetItem(m, jf, vw, aC)
	a = m.M
	vx = PB
	goto gy
gz:
	vy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vy {
		goto cg
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = vz
	if vz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cg:
	jg = 0
	b1 = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[432])))
	PD = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[287])))
	PE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[217])))
	PF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[433])))
	X = Fn9647(m, b1+827856, jg, PC, jg, PD, PE, PF)
	a = m.M
	if X == 0 {
		c = g
		d = 850
		e = jg
		f = h
		goto a
	}
	PG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	PH = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	PI = m.G11
	PJ = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[434])))
	if PH != PI {
		goto gA
	}
	PK = m.Env.PyDict_SetItem(m, jh, vA, X)
	a = m.M
	vB = PK
gB:
	if 0 <= vB {
		goto gC
	}
	c = g
	d = 850
	e = X
	f = h
	goto a
gA:
	PL = m.Env.PyObject_SetItem(m, jh, vA, X)
	a = m.M
	vB = PL
	goto gB
gC:
	vC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < vC {
		goto ch
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = vD
	if vD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ch:
	ji = 0
	b2 = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[435])))
	PN = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[287])))
	PO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[217])))
	PP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[436])))
	Y = Fn9647(m, b2+827872, ji, PM, ji, PN, PO, PP)
	a = m.M
	if Y == 0 {
		c = g
		d = 854
		e = ji
		f = h
		goto a
	}
	PQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	PR = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	PS = m.G11
	PT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[437])))
	if PR != PS {
		goto gD
	}
	PU = m.Env.PyDict_SetItem(m, jj, vE, Y)
	a = m.M
	vF = PU
gE:
	if 0 <= vF {
		goto gF
	}
	c = g
	d = 854
	e = Y
	f = h
	goto a
gD:
	PV = m.Env.PyObject_SetItem(m, jj, vE, Y)
	a = m.M
	vF = PV
	goto gE
gF:
	vG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < vG {
		goto ci
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = vH
	if vH != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ci:
	jk = 0
	b3 = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[438])))
	PX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[287])))
	PY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[217])))
	PZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[439])))
	Z = Fn9647(m, b3+827888, jk, PW, jk, PX, PY, PZ)
	a = m.M
	if Z == 0 {
		c = g
		d = 857
		e = jk
		f = h
		goto a
	}
	P0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P1 = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	P2 = m.G11
	P3 = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[440])))
	if P1 != P2 {
		goto gG
	}
	P4 = m.Env.PyDict_SetItem(m, jl, vI, Z)
	a = m.M
	vJ = P4
gH:
	if 0 <= vJ {
		goto gI
	}
	c = g
	d = 857
	e = Z
	f = h
	goto a
gG:
	P5 = m.Env.PyObject_SetItem(m, jl, vI, Z)
	a = m.M
	vJ = P5
	goto gH
gI:
	vK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < vK {
		goto cj
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = vL
	if vL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cj:
	dX = 0
	b4 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[441])))
	P7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[287])))
	P8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[217])))
	P9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[442])))
	jm = Fn9647(m, b4+827904, dX, P6, dX, P7, P8, P9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jm
	if jm == dX {
		yR = dX
		goto ck
	}
	Qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vM
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qb
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[299])))
	aD = Fn9646(m, Qd, b+68, -2147483647)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vN = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < vN {
		goto cl
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = vO
	if vO != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
cl:
	vP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vP
	if aD == vP {
		yR = vM
		goto ck
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Qe = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	Qf = m.G11
	Qg = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[443])))
	if Qe != Qf {
		goto gJ
	}
	Qh = m.Env.PyDict_SetItem(m, jo, vQ, aD)
	a = m.M
	vR = Qh
gK:
	if 0 <= vR {
		goto gL
	}
	c = g
	d = 860
	e = aD
	f = h
	goto a
ck:
	c = g
	d = 860
	e = yR
	f = h
	goto a
gJ:
	Qi = m.Env.PyObject_SetItem(m, jo, vQ, aD)
	a = m.M
	vR = Qi
	goto gK
gL:
	vS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vS {
		goto cm
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vT
	if vT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cm:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	b6 = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[444])))
	Qk = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[287])))
	Ql = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[217])))
	Qm = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[445])))
	aL = Fn9647(m, b6+827920, b5, Qj, b5, Qk, Ql, Qm)
	a = m.M
	if aL == b5 {
		yQ = b5
		goto cn
	}
	Qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qo
	Qp = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[299])))
	aE = Fn9646(m, Qq, b+68, -2147483647)
	a = m.M
	Qr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9627(m, Qr)
	a = m.M
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < vV {
		goto co
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = vW
	if vW != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
co:
	if aE == 0 {
		yQ = vU
		goto cn
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Qs = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Qt = m.G11
	Qu = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[359])))
	if Qs != Qt {
		goto gM
	}
	Qv = m.Env.PyDict_SetItem(m, jp, vX, aE)
	a = m.M
	vY = Qv
gN:
	if 0 <= vY {
		goto gO
	}
	c = g
	d = 867
	e = aE
	f = h
	goto a
cn:
	c = g
	d = 867
	e = yQ
	f = h
	goto a
gM:
	Qw = m.Env.PyObject_SetItem(m, jp, vX, aE)
	a = m.M
	vY = Qw
	goto gN
gO:
	vZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vZ {
		goto cp
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = v0
	if v0 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cp:
	dY = 0
	b7 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[446])))
	Qy = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[287])))
	Qz = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[217])))
	QA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[447])))
	jq = Fn9647(m, b7+827936, dY, Qx, dY, Qy, Qz, QA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jq
	if jq == dY {
		yP = dY
		goto cq
	}
	QB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	v1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v1
	QC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QC
	QD = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[299])))
	aF = Fn9646(m, QE, b+68, -2147483647)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v2 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < v2 {
		goto cr
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = v3
	if v3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cr:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v4
	if aF == v4 {
		yP = v1
		goto cq
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+48))
	QF = *(*int32)(unsafe.Add(a, uint32(js)+4))
	QG = m.G11
	QH = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[448])))
	if QF != QG {
		goto gP
	}
	QI = m.Env.PyDict_SetItem(m, js, v5, aF)
	a = m.M
	v6 = QI
gQ:
	if 0 <= v6 {
		goto gR
	}
	c = g
	d = 874
	e = aF
	f = h
	goto a
cq:
	c = g
	d = 874
	e = yP
	f = h
	goto a
gP:
	QJ = m.Env.PyObject_SetItem(m, js, v5, aF)
	a = m.M
	v6 = QJ
	goto gQ
gR:
	v7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < v7 {
		goto cs
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = v8
	if v8 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cs:
	jt = 0
	b8 = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[449])))
	QL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[287])))
	QM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[217])))
	QN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[450])))
	aa = Fn9647(m, b8+827952, jt, QK, jt, QL, QM, QN)
	a = m.M
	if aa == 0 {
		c = g
		d = 878
		e = jt
		f = h
		goto a
	}
	QO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+48))
	QP = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	QQ = m.G11
	QR = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[451])))
	if QP != QQ {
		goto gS
	}
	QS = m.Env.PyDict_SetItem(m, ju, v9, aa)
	a = m.M
	wa = QS
gT:
	if 0 <= wa {
		goto gU
	}
	c = g
	d = 878
	e = aa
	f = h
	goto a
gS:
	QT = m.Env.PyObject_SetItem(m, ju, v9, aa)
	a = m.M
	wa = QT
	goto gT
gU:
	wb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < wb {
		goto ct
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = wc
	if wc != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ct:
	jv = 0
	b9 = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[452])))
	QV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[287])))
	QW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[217])))
	QX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[453])))
	ab = Fn9647(m, b9+827968, jv, QU, jv, QV, QW, QX)
	a = m.M
	if ab == 0 {
		c = g
		d = 881
		e = jv
		f = h
		goto a
	}
	QY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	QZ = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	Q0 = m.G11
	Q1 = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[454])))
	if QZ != Q0 {
		goto gV
	}
	Q2 = m.Env.PyDict_SetItem(m, jw, wd, ab)
	a = m.M
	we = Q2
gW:
	if 0 <= we {
		goto gX
	}
	c = g
	d = 881
	e = ab
	f = h
	goto a
gV:
	Q3 = m.Env.PyObject_SetItem(m, jw, wd, ab)
	a = m.M
	we = Q3
	goto gW
gX:
	wf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wf {
		goto cu
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = wg
	if wg != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cu:
	jx = 0
	ca = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[455])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[287])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[217])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[456])))
	ac = Fn9647(m, ca+827984, jx, Q4, jx, Q5, Q6, Q7)
	a = m.M
	if ac == 0 {
		c = g
		d = 884
		e = jx
		f = h
		goto a
	}
	Q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q9 = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	Ra = m.G11
	Rb = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[457])))
	if Q9 != Ra {
		goto gY
	}
	Rc = m.Env.PyDict_SetItem(m, jy, wh, ac)
	a = m.M
	wi = Rc
gZ:
	if 0 <= wi {
		goto g0
	}
	c = g
	d = 884
	e = ac
	f = h
	goto a
gY:
	Rd = m.Env.PyObject_SetItem(m, jy, wh, ac)
	a = m.M
	wi = Rd
	goto gZ
g0:
	wj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wj {
		goto cv
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wk
	if wk != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cv:
	jz = 0
	cb = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[458])))
	Rf = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[287])))
	Rg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[217])))
	Rh = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[459])))
	ad = Fn9647(m, cb+828000, jz, Re, jz, Rf, Rg, Rh)
	a = m.M
	if ad == 0 {
		c = g
		d = 887
		e = jz
		f = h
		goto a
	}
	Ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Rj = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	Rk = m.G11
	Rl = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[460])))
	if Rj != Rk {
		goto g1
	}
	Rm = m.Env.PyDict_SetItem(m, jA, wl, ad)
	a = m.M
	wm = Rm
g2:
	if 0 <= wm {
		goto g3
	}
	c = g
	d = 887
	e = ad
	f = h
	goto a
g1:
	Rn = m.Env.PyObject_SetItem(m, jA, wl, ad)
	a = m.M
	wm = Rn
	goto g2
g3:
	wn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < wn {
		goto cw
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = wo
	if wo != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cw:
	jB = 0
	cc = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[461])))
	Rp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[287])))
	Rq = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[217])))
	Rr = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[462])))
	ae = Fn9647(m, cc+828016, jB, Ro, jB, Rp, Rq, Rr)
	a = m.M
	if ae == 0 {
		c = g
		d = 890
		e = jB
		f = h
		goto a
	}
	Rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Rt = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	Ru = m.G11
	Rv = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[463])))
	if Rt != Ru {
		goto g4
	}
	Rw = m.Env.PyDict_SetItem(m, jC, wp, ae)
	a = m.M
	wq = Rw
g5:
	if 0 <= wq {
		goto g6
	}
	c = g
	d = 890
	e = ae
	f = h
	goto a
g4:
	Rx = m.Env.PyObject_SetItem(m, jC, wp, ae)
	a = m.M
	wq = Rx
	goto g5
g6:
	wr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < wr {
		goto cx
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ws
	if ws != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cx:
	jD = 0
	cd = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[464])))
	Rz = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[287])))
	RA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[217])))
	RB = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[465])))
	af = Fn9647(m, cd+828032, jD, Ry, jD, Rz, RA, RB)
	a = m.M
	if af == 0 {
		c = g
		d = 893
		e = jD
		f = h
		goto a
	}
	RC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	RD = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	RE = m.G11
	RF = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[466])))
	if RD != RE {
		goto g7
	}
	RG = m.Env.PyDict_SetItem(m, jE, wt, af)
	a = m.M
	wu = RG
g8:
	if 0 <= wu {
		goto g9
	}
	c = g
	d = 893
	e = af
	f = h
	goto a
g7:
	RH = m.Env.PyObject_SetItem(m, jE, wt, af)
	a = m.M
	wu = RH
	goto g8
g9:
	wv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < wv {
		goto cy
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ww
	if ww != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cy:
	jF = 0
	ce = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[467])))
	RJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[287])))
	RK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[217])))
	RL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[468])))
	ag = Fn9647(m, ce+828048, jF, RI, jF, RJ, RK, RL)
	a = m.M
	if ag == 0 {
		c = g
		d = 896
		e = jF
		f = h
		goto a
	}
	RM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	RN = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	RO = m.G11
	RP = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[469])))
	if RN != RO {
		goto ha
	}
	RQ = m.Env.PyDict_SetItem(m, jG, wx, ag)
	a = m.M
	wy = RQ
hb:
	if 0 <= wy {
		goto hc
	}
	c = g
	d = 896
	e = ag
	f = h
	goto a
ha:
	RR = m.Env.PyObject_SetItem(m, jG, wx, ag)
	a = m.M
	wy = RR
	goto hb
hc:
	wz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wz {
		goto cz
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wA
	if wA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cz:
	jH = 0
	cf = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[470])))
	RT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[287])))
	RU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[217])))
	RV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[471])))
	ah = Fn9647(m, cf+828064, jH, RS, jH, RT, RU, RV)
	a = m.M
	if ah == 0 {
		c = g
		d = 899
		e = jH
		f = h
		goto a
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	RX = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	RY = m.G11
	RZ = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[472])))
	if RX != RY {
		goto hd
	}
	R0 = m.Env.PyDict_SetItem(m, jI, wB, ah)
	a = m.M
	wC = R0
he:
	if 0 <= wC {
		goto hf
	}
	c = g
	d = 899
	e = ah
	f = h
	goto a
hd:
	R1 = m.Env.PyObject_SetItem(m, jI, wB, ah)
	a = m.M
	wC = R1
	goto he
hf:
	wD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < wD {
		goto cA
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = wE
	if wE != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cA:
	jJ = 0
	cg = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[473])))
	R3 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[287])))
	R4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[217])))
	R5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[474])))
	ai = Fn9647(m, cg+828080, jJ, R2, jJ, R3, R4, R5)
	a = m.M
	if ai == 0 {
		c = g
		d = 902
		e = jJ
		f = h
		goto a
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R7 = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	R8 = m.G11
	R9 = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[475])))
	if R7 != R8 {
		goto hg
	}
	Sa = m.Env.PyDict_SetItem(m, jK, wF, ai)
	a = m.M
	wG = Sa
hh:
	if 0 <= wG {
		goto hi
	}
	c = g
	d = 902
	e = ai
	f = h
	goto a
hg:
	Sb = m.Env.PyObject_SetItem(m, jK, wF, ai)
	a = m.M
	wG = Sb
	goto hh
hi:
	wH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wH {
		goto cB
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wI
	if wI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cB:
	jL = 0
	ch = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[476])))
	Sd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[287])))
	Se = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[217])))
	Sf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[477])))
	aj = Fn9647(m, ch+828096, jL, Sc, jL, Sd, Se, Sf)
	a = m.M
	if aj == 0 {
		c = g
		d = 905
		e = jL
		f = h
		goto a
	}
	Sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Sh = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	Si = m.G11
	Sj = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[478])))
	if Sh != Si {
		goto hj
	}
	Sk = m.Env.PyDict_SetItem(m, jM, wJ, aj)
	a = m.M
	wK = Sk
hk:
	if 0 <= wK {
		goto hl
	}
	c = g
	d = 905
	e = aj
	f = h
	goto a
hj:
	Sl = m.Env.PyObject_SetItem(m, jM, wJ, aj)
	a = m.M
	wK = Sl
	goto hk
hl:
	wL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wL {
		goto cC
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wM
	if wM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cC:
	jN = 0
	ci = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[479])))
	Sn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[287])))
	So = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[217])))
	Sp = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[480])))
	H = Fn9647(m, ci+828112, jN, Sm, jN, Sn, So, Sp)
	a = m.M
	if H == 0 {
		c = g
		d = 908
		e = jN
		f = h
		goto a
	}
	Sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	Sr = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = jO
	wN = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < wN {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = wN + 1
hm:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Ss = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	St = m.G11
	Su = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[481])))
	if Ss != St {
		goto hn
	}
	Sv = m.Env.PyDict_SetItem(m, jP, wO, H)
	a = m.M
	wP = Sv
ho:
	if 0 <= wP {
		goto hp
	}
	c = g
	d = 908
	e = H
	f = h
	goto a
hn:
	Sw = m.Env.PyObject_SetItem(m, jP, wO, H)
	a = m.M
	wP = Sw
	goto ho
hp:
	wQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < wQ {
		goto cD
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = wR
	if wR != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cD:
	jQ = 0
	cj = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[482])))
	Sy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[287])))
	Sz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[217])))
	SA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[483])))
	ak = Fn9647(m, cj+828128, jQ, Sx, jQ, Sy, Sz, SA)
	a = m.M
	if ak == 0 {
		c = g
		d = 916
		e = jQ
		f = h
		goto a
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	SC = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	SD = m.G11
	SE = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[484])))
	if SC != SD {
		goto hq
	}
	SF = m.Env.PyDict_SetItem(m, jR, wS, ak)
	a = m.M
	wT = SF
hr:
	if 0 <= wT {
		goto hs
	}
	c = g
	d = 916
	e = ak
	f = h
	goto a
hq:
	SG = m.Env.PyObject_SetItem(m, jR, wS, ak)
	a = m.M
	wT = SG
	goto hr
hs:
	wU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wU {
		goto cE
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wV
	if wV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cE:
	jS = 0
	ck = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[485])))
	SI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[287])))
	SJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[217])))
	SK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[486])))
	al = Fn9647(m, ck+828144, jS, SH, jS, SI, SJ, SK)
	a = m.M
	if al == 0 {
		c = g
		d = 919
		e = jS
		f = h
		goto a
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	SM = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	SN = m.G11
	SO = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[487])))
	if SM != SN {
		goto ht
	}
	SP = m.Env.PyDict_SetItem(m, jT, wW, al)
	a = m.M
	wX = SP
hu:
	if 0 <= wX {
		goto hv
	}
	c = g
	d = 919
	e = al
	f = h
	goto a
ht:
	SQ = m.Env.PyObject_SetItem(m, jT, wW, al)
	a = m.M
	wX = SQ
	goto hu
hv:
	wY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wY {
		goto cF
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = wZ
	if wZ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cF:
	jU = 0
	cl = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[488])))
	SS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[287])))
	ST = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[217])))
	SU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[489])))
	am = Fn9647(m, cl+828160, jU, SR, jU, SS, ST, SU)
	a = m.M
	if am == 0 {
		c = g
		d = 925
		e = jU
		f = h
		goto a
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	SW = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	SX = m.G11
	SY = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[490])))
	if SW != SX {
		goto hw
	}
	SZ = m.Env.PyDict_SetItem(m, jV, w0, am)
	a = m.M
	w1 = SZ
hx:
	if 0 <= w1 {
		goto hy
	}
	c = g
	d = 925
	e = am
	f = h
	goto a
hw:
	S0 = m.Env.PyObject_SetItem(m, jV, w0, am)
	a = m.M
	w1 = S0
	goto hx
hy:
	w2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < w2 {
		goto cG
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = w3
	if w3 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cG:
	jW = 0
	cm = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[491])))
	S2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[287])))
	S3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[217])))
	S4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[492])))
	an = Fn9647(m, cm+828176, jW, S1, jW, S2, S3, S4)
	a = m.M
	if an == 0 {
		c = g
		d = 935
		e = jW
		f = h
		goto a
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S6 = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	S7 = m.G11
	S8 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[493])))
	if S6 != S7 {
		goto hz
	}
	S9 = m.Env.PyDict_SetItem(m, jX, w4, an)
	a = m.M
	w5 = S9
hA:
	if 0 <= w5 {
		goto hB
	}
	c = g
	d = 935
	e = an
	f = h
	goto a
hz:
	Ta = m.Env.PyObject_SetItem(m, jX, w4, an)
	a = m.M
	w5 = Ta
	goto hA
hB:
	w6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < w6 {
		goto cH
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = w7
	if w7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cH:
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Td = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[238])))
	Te = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aG = Fn9649(m, Tc, Td, g, Te)
	a = m.M
	if aG == 0 {
		kx = dS
		ky = h
		kz = g
		goto w
	}
	Tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	w8 = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[217])))
	Th = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[238])))
	Ti = m.Env.PyDict_SetItem(m, Tg, Th, aG)
	a = m.M
	if !(0 <= Ti) {
		c = g
		d = dS
		e = aG
		f = h
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < w9 {
		goto cI
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xa
	if xa != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cI:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xb = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < xb {
		goto cJ
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = xc
	if xc != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xd = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < xd {
		goto cK
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = xe
	if xe != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < xf {
		goto cL
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = xg
	if xg != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cL:
	xh = 0
	dZ = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[220])))
	xi = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[239])))
	Tk = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[287])))
	Tl = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[494])))
	k = Fn9648(m, xh, Tj, xi, xi, Tk, Tl)
	a = m.M
	if k == xh {
		i = 939
		j = h
		goto b
	}
	j0 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j0
	if j0 == 0 {
		x = 959
		y = 0
		z = 1
		A = k
		goto g
	}
	xj = 0
	d0 = 1
	j1 = 959
	Tm = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[495])))
	To = m.G9
	Tp = m.Env.PyDict_SetItem(m, j0, Tn, To)
	a = m.M
	if !(xj <= Tp) {
		c = k
		d = j1
		e = xj
		f = d0
		goto a
	}
	j2 = 0
	cn = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[496])))
	Tr = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[287])))
	Ts = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[217])))
	Tt = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[497])))
	j3 = Fn9647(m, cn+828192, j2, Tq, j2, Tr, Ts, Tt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	if j3 == 0 {
		c = k
		d = j1
		e = j2
		f = d0
		goto a
	}
	Tu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j3)
	a = m.M
	Tv = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j4 = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(xk)+64)) = j4
	xl = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < xl {
		xm = xk
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = xl + 1
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xm = Tw
hC:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(xm)+68)) = j5
	xn = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < xn {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = xn + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xo = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < xo {
		goto z
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = xp
	if xp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Tx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ty = m.G11
	Tz = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[355])))
	xr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Tx != Ty {
		goto hD
	}
	TA = m.Env.PyDict_SetItem(m, k, xq, xr)
	a = m.M
	xs = TA
hE:
	xt = 0
	if xt <= xs {
		goto hF
	}
	c = k
	d = j1
	e = xt
	f = d0
	goto a
hD:
	TB = m.Env.PyObject_SetItem(m, k, xq, xr)
	a = m.M
	xs = TB
	goto hE
hF:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xu = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < xu {
		goto cM
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = xv
	if xv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cM:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	co = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[498])))
	TD = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[287])))
	TE = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[217])))
	TF = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[499])))
	j8 = Fn9647(m, co+828208, 2, TC, d1, TD, TE, TF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j8
	if j8 == d1 {
		yN = d1
		yO = d0
		goto cN
	}
	TG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j8)
	a = m.M
	TH = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j9 = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(xw)+64)) = j9
	xx = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < xx {
		xy = xw
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = xx + 1
	TI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xy = TI
hG:
	xz = Fn9662(m, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xz
	if xz != 0 {
		goto hH
	}
	x = 969
	y = 0
	z = 1
	A = k
	goto g
cN:
	c = k
	d = 969
	e = yN
	f = yO
	goto a
hH:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xA = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < xA {
		goto cO
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = xB
	if xB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	TJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	TK = m.G11
	TL = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[501])))
	xD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if TJ != TK {
		goto hI
	}
	TM = m.Env.PyDict_SetItem(m, k, xC, xD)
	a = m.M
	xE = TM
hJ:
	xF = 0
	if xF <= xE {
		goto hK
	}
	yN = xF
	yO = 1
	goto cN
hI:
	TN = m.Env.PyObject_SetItem(m, k, xC, xD)
	a = m.M
	xE = TN
	goto hJ
hK:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xG = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < xG {
		goto cP
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = xH
	if xH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cP:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kc
	cp = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[502])))
	TP = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[287])))
	TQ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[217])))
	TR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[503])))
	kd = Fn9647(m, cp+828224, 2, TO, kc, TP, TQ, TR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kd
	if kd == 0 {
		x = 1037
		y = kc
		z = 1
		A = k
		goto g
	}
	TS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kd)
	a = m.M
	TT = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ke = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(xI)+64)) = ke
	xJ = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < xJ {
		xK = xI
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(ke))) = xJ + 1
	TU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xK = TU
hL:
	xL = Fn9662(m, xK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xL
	B = 1
	xM = 1037
	if xL == 0 {
		kx = xM
		ky = B
		kz = k
		goto w
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xN = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < xN {
		goto cQ
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = xO
	if xO != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	TV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	TW = m.G11
	TX = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[505])))
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if TV != TW {
		goto hM
	}
	TY = m.Env.PyDict_SetItem(m, k, xP, xQ)
	a = m.M
	xR = TY
hN:
	xS = 0
	if xS <= xR {
		goto hO
	}
	c = k
	d = xM
	e = xS
	f = B
	goto a
hM:
	TZ = m.Env.PyObject_SetItem(m, k, xP, xQ)
	a = m.M
	xR = TZ
	goto hN
hO:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xT = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < xT {
		goto cR
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = xU
	if xU != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
cR:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d2
	cq = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[506])))
	T2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[287])))
	T3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[217])))
	T4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[507])))
	kh = Fn9647(m, cq+828240, d2, T1, d2, T2, T3, T4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	xV = 1043
	if kh == 0 {
		c = k
		d = xV
		e = d2
		f = B
		goto a
	}
	T5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kh)
	a = m.M
	T6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T7 = m.G11
	T8 = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[375])))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T6 != T7 {
		goto hP
	}
	T9 = m.Env.PyDict_SetItem(m, k, xW, xX)
	a = m.M
	xY = T9
hQ:
	xZ = 0
	if xZ <= xY {
		goto hR
	}
	c = k
	d = xV
	e = xZ
	f = B
	goto a
hP:
	Ua = m.Env.PyObject_SetItem(m, k, xW, xX)
	a = m.M
	xY = Ua
	goto hQ
hR:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x0 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < x0 {
		goto cS
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = x1
	if x1 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
cS:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d3
	cr = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[508])))
	Uc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[287])))
	Ud = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[217])))
	Ue = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[509])))
	kj = Fn9647(m, cr+828256, d3, Ub, d3, Uc, Ud, Ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kj
	x2 = 1046
	if kj == 0 {
		c = k
		d = x2
		e = d3
		f = B
		goto a
	}
	Uf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kj)
	a = m.M
	Ug = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Uh = m.G11
	Ui = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[381])))
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Ug != Uh {
		goto hS
	}
	Uj = m.Env.PyDict_SetItem(m, k, x3, x4)
	a = m.M
	x5 = Uj
hT:
	x6 = 0
	if x6 <= x5 {
		goto hU
	}
	c = k
	d = x2
	e = x6
	f = B
	goto a
hS:
	Uk = m.Env.PyObject_SetItem(m, k, x3, x4)
	a = m.M
	x5 = Uk
	goto hT
hU:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x7 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < x7 {
		goto cT
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = x8
	if x8 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
cT:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	cs = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[510])))
	Um = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[287])))
	Un = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[217])))
	Uo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[511])))
	kl = Fn9647(m, cs+828272, d4, Ul, d4, Um, Un, Uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kl
	x9 = 1049
	if kl == 0 {
		c = k
		d = x9
		e = d4
		f = B
		goto a
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kl)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Ur = m.G11
	Us = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[384])))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Uq != Ur {
		goto hV
	}
	Ut = m.Env.PyDict_SetItem(m, k, ya, yb)
	a = m.M
	yc = Ut
hW:
	if yc < 0 {
		cv = x9
		cw = B
		goto m
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yd = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < yd {
		goto cU
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = ye
	if ye != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
cU:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	ct = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[512])))
	Uw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[287])))
	Ux = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[217])))
	Uy = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[513])))
	kn = Fn9647(m, ct+828288, d5, Uv, d5, Uw, Ux, Uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kn
	yf = 1053
	if kn == d5 {
		cv = yf
		cw = B
		goto m
	}
	Uz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kn)
	a = m.M
	UA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	UB = m.G11
	UC = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[361])))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if UA != UB {
		goto hX
	}
	UD = m.Env.PyDict_SetItem(m, k, yg, yh)
	a = m.M
	yi = UD
hY:
	if yi < 0 {
		cv = yf
		cw = B
		goto m
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yj = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < yj {
		goto cV
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = yk
	if yk != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cV:
	yl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yl
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[270])))
	cu = Fn9644(m, UG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	if cu != 0 {
		goto hZ
	}
	c = k
	d = 1057
	e = yl
	f = B
	goto a
hV:
	Uu = m.Env.PyObject_SetItem(m, k, ya, yb)
	a = m.M
	yc = Uu
	goto hW
m:
	c = k
	d = cv
	e = 0
	f = cw
	goto a
hX:
	UE = m.Env.PyObject_SetItem(m, k, yg, yh)
	a = m.M
	yi = UE
	goto hY
hZ:
	UH = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[406])))
	UI = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(UI)+72))
	if yn == 0 {
		goto h0
	}
	UJ = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, cu, ym)
	a = m.M
	kp = UJ
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	if kp != 0 {
		goto h2
	}
	x = 1057
	y = 0
	z = 1
	A = k
	goto g
h0:
	UK = m.Env.PyObject_GetAttr(m, cu, ym)
	a = m.M
	kp = UK
	goto h1
h2:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yo = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < yo {
		goto cW
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = yp
	if yp != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
cW:
	yq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yq
	UL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yr = Fn9662(m, UL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yr
	kr = 1
	ys = 1057
	if yr == yq {
		cv = ys
		cw = kr
		goto m
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < yt {
		goto cX
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = yu
	if yu != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	UM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	UN = m.G11
	UO = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[407])))
	yw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if UM != UN {
		goto h3
	}
	UP = m.Env.PyDict_SetItem(m, k, yv, yw)
	a = m.M
	yx = UP
h4:
	if yx < 0 {
		cv = ys
		cw = kr
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yy = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < yy {
		goto cY
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = yz
	if yz != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cY:
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yA
	yB = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[239])))
	US = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[220])))
	UT = m.G8
	ku = Fn9649(m, UT, UR, US, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ku
	if ku == yA {
		goto cZ
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ku)
	a = m.M
	yC = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[217])))
	UW = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[239])))
	UX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	UY = m.Env.PyDict_SetItem(m, UV, UW, UX)
	a = m.M
	if UY < 0 {
		goto cZ
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	yD = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < yD {
		goto c0
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = yE
	if yE != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
c0:
	yF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yF
	yG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yG {
		goto c1
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yH
	if yH != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c1:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		q = yF
		goto d
	}
	yI = 0
	yJ = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[217])))
	U0 = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[514])))
	U1 = m.Env.PyDict_SetItem(m, UZ, U0, aM)
	a = m.M
	if yI <= U1 {
		goto h5
	}
	yK = 1
	c = aM
	d = yK
	e = yI
	f = yK
	goto a
h3:
	UQ = m.Env.PyObject_SetItem(m, k, yv, yw)
	a = m.M
	yx = UQ
	goto h4
cZ:
	c = k
	d = 939
	e = 0
	f = kr
	goto a
h5:
	yL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < yL {
		goto i
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = yM
	if yM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto i
c5:
	U9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if U9 != 0 {
		goto i
	}
	Va = m.G1
	Vb = m.G3
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)))
	m.Env.PyErr_SetString(m, Vc, Va+59724)
	a = m.M
	goto i
c7:
	zr = 0
	goto c8
}
