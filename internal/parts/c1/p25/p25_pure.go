//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p24"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn278(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2568(m *base.Module, l0 int32) int32 {
	a := m.M
	var p0, v, p1, eF, p2, p3, p4, eG, eH, dm, dH, eI, eJ, eK, eL, eM int32
	var eN, dI, p5, p6, p7, p8, dJ, eO, dK, eP, p9, eQ, dL, qa, eR, qb int32
	var eS, eT, eU, eV, eW, eX, eY, dM, I, b1, eZ, e0, dN, qc, qd, bB int32
	var dn, bf, qe, qf, e1, e2, qg, e3, e4, dO, b2, qh, qi, dP, do, dQ int32
	var dR, dp, dq, dS, dT, dr, dU, qj, qk, e5, e6, ds, ql, dt, e7, e8 int32
	var qm, e9, fa, dV, du, fb, qn, fc, fd, dW, dX, fe, ff, fg, fh, fi int32
	var dY, dZ, qo, qp, qq, fj, L, qr, fk, qs, fl, R, qt, fm, qu, fn int32
	var qv, fo, qw, fp, qx, fq, qy, fr, qz, fs, qA, ft, qB, qC, fu, b3 int32
	var fv, fw, fx, fy, qD, qE, d0, qF, qG, qH, fz, fA, fB, qI, qJ, qK int32
	var qL, d1, qM, qN, qO, qP, d2, qQ, qR, fC, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, N, q2, fD, q3, q4, bC, fE, fF, q5, q6, q7, fG int32
	var fH, d3, q8, q9, bD, fI, ra, rb, rc, fJ, fK, d4, rd, re, bE, fL int32
	var rf, rg, rh, fM, fN, dv, ri, rj, bF, fO, rk, rl, rm, fP, fQ, d5 int32
	var rn, ro, rp, O, fR, fS, dw, fT, bG, fU, rq, rr, rs, fV, fW, bH int32
	var fX, rt, ru, rv, fY, fZ, f0, f1, f2, rw, rx, bg, f3, ry, f4, bI int32
	var f5, rz, rA, rB, f6, f7, f8, f9, ga, rC, rD, bh, gb, rE, gc, bJ int32
	var gd, rF, rG, rH, ge, gf, gg, gh, gi, rI, rJ, bi, gj, rK, gk, bK int32
	var gl, rL, rM, rN, gm, gn, gp, gq, gr, rO, rP, bj, gs, rQ, rR, bL int32
	var gt, gu, rS, rT, rU, gv, gw, gx, gy, gz, rV, rW, bk, gA, rX, gB int32
	var bM, gC, rY, rZ, r0, gD, gE, gF, gG, r1, r2, at, r3, gH, r4, gI int32
	var r5, r6, bl, gJ, gK, gL, gM, r7, r8, r9, gN, gO, d6, sa, sb, sc int32
	var sd, se, sf, au, sg, gP, sh, gQ, si, sj, bN, gR, gS, sk, sl, bO int32
	var gT, gU, gV, gW, sm, sn, so, gX, gY, b4, sp, sq, sr, ss, bm, st int32
	var gZ, g0, su, sv, sw, g1, g2, b5, sx, sy, sz, sA, av, sB, sC, d7 int32
	var g3, g4, g5, sD, sE, sF, g6, g7, b6, sG, sH, sI, sJ, bn, sK, g8 int32
	var g9, sL, sM, sN, ha, hb, b7, sO, sP, sQ, sR, bo, sS, hc, hd, sT int32
	var sU, sV, he, hf, b8, sW, sX, sY, sZ, bp, s0, hg, hh, s1, s2, s3 int32
	var hi, hj, hk, dx, s4, hl, s5, s6, b, dy, b9, s7, s8, s9, ta, J int32
	var tb, dz, tc, td, hm, te, tf, hn, tg, th, ti, tj, tk, ho, tl, tm int32
	var hp, hq, hr, hs, ht, ca, tn, to, tp, tq, aw, tr, ts, tt, tu, hu int32
	var tv, tw, hv, hw, hx, hy, hz, cb, tx, ty, tz, tA, S, tB, tC, d8 int32
	var hA, tD, tE, tF, hB, tG, tH, hC, hD, hE, hF, hG, cc, tI, tJ, tK int32
	var tL, ax, tM, tN, tO, tP, hH, tQ, tR, hI, hJ, hK, hL, hM, cd, tS int32
	var tT, tU, tV, T, tW, tX, d9, hN, tY, tZ, t0, hO, t1, t2, hP, hQ int32
	var hR, hS, hT, ce, t3, t4, t5, t6, ay, t7, t8, t9, ua, hU, ub, uc int32
	var hV, hW, hX, hY, hZ, cf, ud, ue, uf, ug, az, uh, ui, uj, uk, h0 int32
	var ul, um, h1, h2, h3, h4, h5, cg, un, uo, up, uq, aA, ur, us, ut int32
	var uu, h6, uv, uw, h7, h8, h9, ia, ib, ch, ux, uy, uz, uA, aB, uB int32
	var uC, uD, uE, ic, uF, uG, id, ie, ig, ih, ii, ci, uH, uI, uJ, uK int32
	var U, uL, uM, ea, ij, uN, uO, uP, ik, uQ, uR, il, im, in, io, ip int32
	var cj, uS, uT, uU, uV, V, uW, uX, eb, iq, uY, uZ, u0, ir, u1, u2 int32
	var is, it, iu, iv, iw, ck, u3, u4, u5, u6, aC, u7, u8, u9, va, ix int32
	var vb, vc, iy, iz, iA, iB, iC, cl, vd, ve, vf, vg, aD, vh, vi, vj int32
	var vk, iD, vl, vm, iE, iF, iG, iH, iI, cm, vn, vo, vp, vq, aE, vr int32
	var vs, vt, vu, iJ, vv, vw, iK, iL, iM, iN, iO, cn, vx, vy, vz, vA int32
	var aF, vB, vC, vD, vE, iP, vF, vG, iQ, iR, iS, iT, iU, co, vH, vI int32
	var vJ, vK, aG, vL, vM, vN, vO, iV, vP, vQ, iW, iX, iY, iZ, i0, cp int32
	var vR, vS, vT, vU, aH, vV, vW, vX, vY, i1, vZ, v0, i2, i3, i4, i5 int32
	var i6, cq, v1, v2, v3, v4, aI, v5, v6, v7, v8, i7, v9, wa, i8, i9 int32
	var ja, jb, jc, cr, wb, wc, wd, we, aJ, wf, wg, wh, wi, jd, wj, wk int32
	var je, jf, jg, jh, ji, cs, wl, wm, wn, wo, aK, wp, wq, wr, ws, jj int32
	var wt, wu, jk, jl, jm, jn, jo, ct, wv, ww, wx, wy, aL, wz, wA, wB int32
	var wC, jp, wD, wE, jq, jr, js, jt, ju, cu, wF, wG, wH, wI, aM, wJ int32
	var wK, wL, wM, jv, wN, wO, jw, jx, jy, jz, jA, cv, wP, wQ, wR, wS int32
	var W, wT, wU, ec, jB, wV, wW, wX, jC, wY, wZ, jD, jE, jF, jG, jH int32
	var cw, w0, w1, w2, w3, aN, w4, w5, w6, w7, jI, w8, w9, jJ, jK, jL int32
	var jM, jN, cx, xa, xb, xc, xd, aO, xe, xf, xg, xh, jO, xi, xj, jP int32
	var jQ, jR, jS, jT, cy, xk, xl, xm, xn, X, xo, xp, ed, jU, xq, xr int32
	var xs, jV, xt, xu, jW, jX, jY, jZ, j0, cz, xv, xw, xx, xy, aP, xz int32
	var xA, xB, xC, j1, xD, xE, j2, j3, j4, j5, j6, cA, xF, xG, xH, xI int32
	var aQ, xJ, xK, xL, xM, j7, xN, xO, j8, j9, ka, kb, kc, cB, xP, xQ int32
	var xR, xS, aR, xT, xU, xV, xW, kd, xX, xY, ke, kf, kg, kh, ki, cC int32
	var xZ, x0, x1, x2, aS, x3, x4, x5, x6, kj, x7, x8, kk, kl, km, kn int32
	var ko, cD, x9, ya, yb, yc, aT, yd, ye, yf, yg, kp, yh, yi, kq, kr int32
	var ks, kt, ku, cE, yj, yk, yl, ym, aU, yn, yo, yp, yq, kv, yr, ys int32
	var kw, kx, ky, kz, kA, cF, yt, yu, yv, yw, aV, yx, yy, yz, yA, kB int32
	var yB, yC, kC, kD, kE, kF, kG, cG, yD, yE, yF, yG, aW, yH, yI, yJ int32
	var yK, kH, yL, yM, kI, kJ, kK, kL, kM, cH, yN, yO, yP, yQ, Y, yR int32
	var yS, ee, kN, yT, yU, yV, kO, yW, yX, kP, kQ, kR, kS, kT, cI, yY int32
	var yZ, y0, y1, Z, y2, y3, ef, kU, y4, y5, y6, kV, y7, y8, kW, kX int32
	var kY, kZ, k0, cJ, y9, za, zb, zc, aa, zd, ze, eg, k1, zf, zg, zh int32
	var k2, zi, zj, k3, k4, k5, k6, k7, cK, zk, zl, zm, zn, ab, zo, zp int32
	var eh, k8, zq, zr, zs, k9, zt, zu, la, lb, lc, ld, le, cL, zv, zw int32
	var zx, zy, ac, zz, zA, ei, lf, zB, zC, zD, lg, zE, zF, lh, li, lj int32
	var lk, ll, cM, zG, zH, zI, zJ, ad, zK, zL, ej, lm, zM, zN, zO, ln int32
	var zP, zQ, lo, lp, lq, lr, ls, cN, zR, zS, zT, zU, ae, zV, zW, ek int32
	var lt, zX, zY, zZ, lu, z0, z1, lv, lw, lx, ly, lz, cO, z2, z3, z4 int32
	var z5, aX, z6, z7, z8, z9, lA, Aa, Ab, lB, lC, lD, lE, lF, cP, Ac int32
	var Ad, Ae, Af, af, Ag, Ah, el, lG, Ai, Aj, Ak, lH, Al, Am, lI, lJ int32
	var lK, lL, lM, cQ, An, Ao, Ap, Aq, ag, Ar, As, em, lN, At, Au, Av int32
	var lO, Aw, Ax, lP, lQ, lR, lS, lT, cR, Ay, Az, AA, AB, aY, AC, AD int32
	var AE, AF, lU, AG, AH, lV, lW, lX, lY, lZ, AI, l1, en, AJ, bq, AK int32
	var AL, br, AM, AN, AO, l2, AP, AQ, l3, l4, l5, l6, l7, l8, l9, AR int32
	var AS, ma, AT, bs, AU, mb, mc, AV, AW, AX, md, me, mf, mg, AY, AZ int32
	var bP, mh, eo, z, mi, mj, mk, n, ml, mm, bQ, u, mn, mo, mp, mq int32
	var A0, c, mr, ms, mt, mu, mv, mw, mx, A1, A2, my, mz, dA, d, cS int32
	var A3, A4, A5, A6, P, A7, A8, A9, ep, mA, Ba, Bb, Bc, mB, Bd, Be int32
	var mC, mD, mE, mF, cT, Bf, Bg, Bh, Bi, Q, Bj, Bk, Bl, eq, mG, Bm int32
	var Bn, Bo, mH, Bp, Bq, mI, mJ, mK, mL, cU, Br, Bs, Bt, Bu, aZ, Bv int32
	var Bw, Bx, By, mM, Bz, BA, mN, mO, mP, mQ, cV, BB, BC, BD, BE, a0 int32
	var BF, BG, BH, BI, mR, BJ, BK, mS, mT, mU, mV, cW, BL, BM, BN, BO int32
	var a1, BP, BQ, BR, BS, mW, BT, BU, mX, mY, mZ, m0, cX, BV, BW, BX int32
	var BY, ah, BZ, B0, er, m1, B1, B2, B3, m2, B4, B5, m3, m4, m5, m6 int32
	var m7, C, m8, B6, B7, B8, m9, B9, Ca, Cb, na, Cc, Cd, Ce, nb, Cf int32
	var Cg, Ch, Ci, Cj, Ck, nc, Cl, Cm, nd, ne, nf, ng, cY, Cn, Co, Cp int32
	var Cq, a2, Cr, Cs, Ct, Cu, nh, Cv, Cw, ni, nj, nk, nl, cZ, Cx, Cy int32
	var Cz, CA, a3, CB, CC, CD, CE, nm, CF, CG, nn, no, np, nq, ai, es int32
	var CH, CI, CJ, CK, c0, CL, CM, CN, CO, aj, CP, c1, CQ, CR, CS, nr int32
	var CT, CU, ns, nt, nu, nv, ak, et, CV, CW, CX, CY, c2, CZ, C0, C1 int32
	var C2, al, C3, c3, C4, C5, C6, nw, C7, C8, nx, ny, nz, nA, c4, C9 int32
	var Da, Db, Dc, a4, Dd, De, Df, Dg, nB, Dh, Di, nC, nD, nE, nF, c5 int32
	var Dj, Dk, Dl, Dm, am, Dn, Do, eu, nG, Dp, Dq, Dr, nH, Ds, Dt, nI int32
	var nJ, nK, nL, c6, Du, Dv, Dw, Dx, an, Dy, Dz, ev, nM, DA, DB, DC int32
	var nN, DD, DE, nO, nP, nQ, nR, c7, DF, DG, DH, DI, ao, DJ, DK, ew int32
	var nS, DL, DM, DN, nT, DO, DP, nU, nV, nW, nX, ap, ex, DQ, DR, DS int32
	var DT, c8, DU, DV, DW, DX, aq, DY, c9, DZ, D0, D1, nY, D2, D3, nZ int32
	var n0, n1, n2, da, D4, D5, D6, D7, a5, D8, D9, Ea, Eb, n3, Ec, Ed int32
	var n4, n5, n6, n7, db, Ee, Ef, Eg, Eh, a6, Ei, Ej, Ek, El, n8, Em int32
	var En, n9, oa, ob, oc, dc, Eo, Ep, Eq, Er, a7, Es, Et, Eu, Ev, od int32
	var Ew, Ex, oe, of, og, oh, dd, Ey, Ez, EA, EB, a8, EC, ED, EE, EF int32
	var oi, EG, EH, oj, ok, ol, om, de, EI, EJ, EK, EL, a9, EM, EN, EO int32
	var EP, on, EQ, ER, oo, op, oq, or, ES, ET, ba, EU, os, ot, ou, ov int32
	var EV, EW, EX, ow, ox, oy, oz, oA, oB, oC, oD, EY, EZ, bR, ey, oE int32
	var A, oF, oG, oH, B, oI, oJ, K, oK, df, oL, oM, E0, D, oN, oO int32
	var E1, E2, oP, oQ, ez, ar, oR, dg, E3, E4, E5, E6, as, E7, E8, E9 int32
	var Fa, Fb, oS, Fc, Fd, oT, oU, oV, oW, Fe, Ff, bb, oX, oY, oZ, o0 int32
	var o1, o2, Fg, o3, o4, o5, o6, Fh, Fi, Fj, o7, o8, o9, pa, pb, pc int32
	var pd, pe, bS, pf, pg, Fk, Fl, Fm, ph, pi, pj, pk, pl, pm, w, x int32
	var y, pn, po, pp, eA, g, h, i, j, pq, k, pr, E, F, G, H int32
	var ps, bT, bU, bt, bu, bv, bw, pt, pu, pv, pw, px, py, bc, bd, be int32
	var pz, pA, pB, pC, pD, pE, pF, o, l, p, q, r, s, t, pG, pH int32
	var bV, bW, bX, bY, bZ, b0, pI, pJ, dh, di, dj, dk, dl, dB, dC, dD int32
	var dE, dF, pK, pL, bx, by, bz, bA, pM, pN, pO, pP, pQ, pR, pS, Fn int32
	var Fo, Fp, eB, eC, pT, pU, e, f, Fq, pV, Fr, Fs, eD, pW, dG, Ft int32
	var pX, pY, Fu, Fv, Fw, Fx, Fy, Fz, pZ, eE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p9, st, sB, sK, sS, s0, tb, tr, tB, tM, tW, t7, uh, ur, uB, uL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uW, u7, vh, vr, vB, vL, vV, v5, wf, wp, wz, wJ, wT, w4, xe, xo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xz, xJ, xT, x3, yd, yn, yx, yH, yR, y2, zd, zo, zz, zK, zV, z6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ag, Ar, AC, AU, A7, A8, Bj, Bk, Bv, BF, BP, BZ, Cr, CB, CP, C3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dd, Dn, Dy, DJ, DY, D8, Ei, Es, EC, EM, EU, E7, E8, Fg
	p0 = m.G0
	v = p0 - 256
	m.G0 = v
	p1 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[1])))
	if eF == 0 {
		goto bG
	}
	if eF != l0 {
		goto bH
	}
	eE = 0
t:
	m.G0 = v + 256
	return eE
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG + 1
bI:
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1]))) = l0
	dm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[2]))) = dm
	dH = 0
	if dm != 0 {
		goto bJ
	}
	e = dH
	f = 1
a:
	Fq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[1])))
	if pV == 0 {
		goto bK
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[2])))
	if e^1|base.B2i32(Fs == 0) != 0 {
		dG = pV
		goto bL
	}
	eD = m.G1
	Fn2591(m, eD+73174, f, eD+2886)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	if pW == 0 {
		goto h
	}
	dG = pW
bL:
	Ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[1]))) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pX {
		goto h
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pY
	if pY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
h:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[1])))
	if Fz != 0 {
		goto bM
	}
	pZ = -1
bN:
	eE = pZ
	goto t
bH:
	p2 = m.G1
	p3 = m.G6
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	m.Env.PyErr_SetString(m, p4, p2+106087)
	a = m.M
	eE = -1
	goto t
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < eI {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = eI + 1
bO:
	eJ = m.G1
	eK = m.Env.PyImport_AddModuleRef(m, eJ+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[3]))) = eK
	if eK == 0 {
		e = dH
		f = 1
		goto a
	}
	eL = m.G1
	eM = m.Env.PyImport_AddModuleRef(m, eL+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[4]))) = eM
	if eM == 0 {
		e = dH
		f = 1
		goto a
	}
	eN = 0
	dI = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	p6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[3])))
	p7 = m.Env.PyObject_SetAttrString(m, p5, dI+89047, p6)
	a = m.M
	if !(eN <= p7) {
		e = eN
		f = 1
		goto a
	}
	p8 = m.G7
	dJ = *(*int32)(unsafe.Add(a, uint32(p8)))
	if dJ&-65536 == 51314688 {
		goto bP
	}
	eO = 16
	*(*int32)(unsafe.Add(a, uint32(v+32))) = int32(uint32(dJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(v+36))) = int32(uint32(dJ)>>(uint(eO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 64424509443
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dK + 73179
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dK + 58501
	eP = v + 48
	p9 = m.Env.PyOS_snprintf(m, eP, int32(200), dK+80033, v+eO)
	a = m.M
	eQ = 1
	dL = 0
	qa = m.Env.PyErr_WarnEx(m, dL, eP, eQ)
	a = m.M
	if qa < dL {
		e = dL
		f = eQ
		goto a
	}
bP:
	eR = 0
	qb = m.G1
	eS = m.Env.PyTuple_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[5]))) = eS
	if eS == 0 {
		e = eR
		f = 1
		goto a
	}
	eT = 0
	eU = m.G1
	eV = m.Env.PyBytes_FromStringAndSize(m, eU+107899, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[6]))) = eV
	if eV == 0 {
		e = eT
		f = 1
		goto a
	}
	eW = 0
	eX = m.G1
	eY = m.Env.PyUnicode_FromStringAndSize(m, eX+107899, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[7]))) = eY
	if eY == 0 {
		e = eW
		f = 1
		goto a
	}
	dM = 0
	I = m.Env.PyBytes_FromStringAndSize(m, dM, int32(10129))
	a = m.M
	if I == dM {
		e = dM
		f = 1
		goto a
	}
	b1 = I + 16
	eZ = 0
	e0 = eZ
	dN = eZ
bQ:
	qc = m.G1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(qc+231824+dN))))
	bB = e0
	dn = qd | 65280
	bf = dN + 1
bR:
	if dn&1 == 0 {
		goto bS
	}
	qe = m.G1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+231824+bf))))
	*(*uint8)(unsafe.Add(a, uint32(b1+bB))) = uint8(qf)
	e1 = 1
	dp = bB + e1
	dq = bf + e1
bT:
	if 10129 <= uint32(dp) {
		goto bU
	}
	if dn&512 == 0 {
		e0 = dp
		dN = dq
		goto bQ
	}
	bB = dp
	dn = int32(uint32(dn) >> 1)
	bf = dq
	goto bR
bU:
	if dq != 6805 {
		goto bV
	}
	dS = 0
	dT = dS
	dr = dS
	dU = dS
bW:
	qj = m.G1
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(qj+229952+dr))))
	e5 = qk & 1023
	e6 = 0
	ds = m.Env.PyUnicode_DecodeUTF8(m, b1+dT, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = ds
	if ds == e6 {
		dt = ds
		goto u
	}
	if uint32(dU) < 46 {
		dt = ds
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, v+48)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(v)+48))
	dt = ql
u:
	if dt != 0 {
		goto bX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	e = 0
	f = 1
	goto a
bS:
	e2 = bf + 2
	qg = m.G1
	e3 = qg + 231824 + bf
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	dO = e4 & 255
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+1))))
	if e4 <= -1 {
		goto bY
	}
	dP = e2
	do = b2
	dQ = dO
w:
	dR = do + 3
	if dR == 0 {
		goto bZ
	}
	base.MemoryCopy(m, b1+bB, b1+(bB-(dQ+do))+-3, dR)
bZ:
	dp = dR + bB
	dq = dP
	goto bT
bY:
	if !(base.I32_extend8_s(b2) < 0) {
		dP = e2
		do = b2 & 31
		dQ = b2<<2&384 + dO
		goto w
	}
	qh = m.G1
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh+231824+bf+2))))
	dP = bf + 3
	do = qi
	dQ = b2<<7&16256 + dO
	goto w
bV:
	Fn = m.G1
	Fo = m.G6
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	m.Env.PyErr_SetString(m, Fp, Fn+78537)
	a = m.M
	eB = 0
	eC = 1
	pT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pT {
		e = eB
		f = eC
		goto a
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pU
	if pU != 0 {
		e = eB
		f = eC
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = eB
	f = eC
	goto a
b0:
	dV = e9
	du = -288
b1:
	fb = m.G1
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(fb+231536+du+288))))
	fc = qn & 511
	fd = m.Env.PyBytes_FromStringAndSize(m, b1+dV, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb+933620+du+2436))) = fd
	if fd != 0 {
		goto b2
	}
	dW = 0
	dX = 1
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		e = dW
		f = dX
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		e = dW
		f = dX
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = dW
	f = dX
	goto a
bX:
	qm = m.G1
	*(*int32)(unsafe.Add(a, uint32(qm+933620+dr+572))) = dt
	e9 = dT + e5
	fa = dU + 1
	if fa != 394 {
		dT = e9
		dr = dr + 4
		dU = fa
		goto bW
	}
	goto b0
b3:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	dY = 572
b4:
	dZ = 1
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo+933620+dY)))
	qq = m.Env.PyObject_Hash(m, qp)
	a = m.M
	if qq == -1 {
		goto b5
	}
	fj = dY + 4
	if fj != 2436 {
		dY = fj
		goto b4
	}
	L = 0
	qr = m.G1
	fk = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[8]))) = fk
	if fk == L {
		e = L
		f = dZ
		goto a
	}
	qs = m.G1
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[9]))) = fl
	if fl == 0 {
		e = L
		f = dZ
		goto a
	}
	R = 1
	qt = m.G1
	fm = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[10]))) = fm
	if fm == 0 {
		e = L
		f = R
		goto a
	}
	qu = m.G1
	fn = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[11]))) = fn
	if fn == 0 {
		e = L
		f = R
		goto a
	}
	qv = m.G1
	fo = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[12]))) = fo
	if fo == 0 {
		e = L
		f = R
		goto a
	}
	qw = m.G1
	fp = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[13]))) = fp
	if fp == 0 {
		e = L
		f = R
		goto a
	}
	qx = m.G1
	fq = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[14]))) = fq
	if fq == 0 {
		e = L
		f = R
		goto a
	}
	qy = m.G1
	fr = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[15]))) = fr
	if fr == 0 {
		e = L
		f = R
		goto a
	}
	qz = m.G1
	fs = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[16]))) = fs
	if fs == 0 {
		e = L
		f = R
		goto a
	}
	qA = m.G1
	ft = m.Env.PyLong_FromLong(m, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[17]))) = ft
	if ft == 0 {
		e = L
		f = R
		goto a
	}
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto f
	}
	qC = m.G8
	*(*int32)(unsafe.Add(a, uint32(v))) = qC
	fu = 1
	b3 = m.Env.PyTuple_Pack(m, fu, v)
	a = m.M
	if b3 == 0 {
		goto b6
	}
	fv = m.G1
	fw = Fn2569(m, 0, fv+744016, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[18]))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		d0 = fw
		goto b7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fy
	if fy != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b8:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[18])))
	d0 = qE
b7:
	if d0 != 0 {
		fz = d0
		goto y
	}
b6:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto b9
	}
	e = 1
	f = fu
	goto a
b2:
	fg = du + 4
	if fg != 0 {
		dV = dV + fc
		du = fg
		goto b1
	}
	goto b3
f:
	pS = 1
	e = pS
	f = pS
	goto a
l:
	if bA == 0 {
		goto o
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pM {
		goto o
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pN
	if pN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
o:
	if bz == 0 {
		goto p
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto p
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	if by == 0 {
		e = N
		f = bx
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pQ {
		e = N
		f = bx
		goto a
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pR
	if pR != 0 {
		e = N
		f = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = N
	f = bx
	goto a
z:
	pK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pK {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pL
	if pL != 0 {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	bx = dB
	by = dC
	bz = dD
	bA = dF
	goto l
m:
	if dk == 0 {
		bx = dh
		by = di
		bz = dj
		bA = dl
		goto l
	}
	dB = dh
	dC = di
	dD = dj
	dE = dk
	dF = dl
	goto z
n:
	pI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pI {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pJ
	if pJ != 0 {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	dh = bV
	di = bW
	dj = bX
	dk = bZ
	dl = b0
	goto m
d:
	pG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pG {
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pH
	if pH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if r == 0 {
		dh = o
		di = p
		dj = q
		dk = s
		dl = t
		goto m
	}
	bV = o
	bW = p
	bX = q
	bY = r
	bZ = s
	b0 = t
	goto n
B:
	pF = 0
	o = pA
	l = pB
	p = pC
	q = pD
	r = pF
	s = pF
	t = pE
	goto d
i:
	pz = 0
	pA = bc
	pB = bd
	pC = be
	pD = pz
	pE = pz
	goto B
C:
	py = 0
	o = pt
	l = pu
	p = pv
	q = pw
	r = px
	s = py
	t = py
	goto d
j:
	pt = bt
	pu = bu
	pv = bv
	pw = 0
	px = bw
	goto C
k:
	bc = bT
	bd = bU
	be = 0
	goto i
D:
	e = 1
	f = 26
	goto a
g:
	ps = 0
	bV = E
	bW = ps
	bX = ps
	bY = F
	bZ = G
	b0 = H
	goto n
b:
	pr = 0
	E = k
	F = b
	G = pr
	H = pr
	goto g
c:
	pq = 0
	bV = g
	bW = pq
	bX = h
	bY = i
	bZ = pq
	b0 = j
	goto n
E:
	eA = 0
	bV = pn
	bW = eA
	bX = po
	bY = pp
	bZ = eA
	b0 = eA
	goto n
e:
	o = w
	l = n
	p = x
	q = 0
	r = u
	s = c
	t = y
	goto d
b5:
	e = 0
	f = dZ
	goto a
y:
	fA = m.G1
	fB = Fn2569(m, fz, fA+744104, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[19]))) = fB
	if fB != 0 {
		goto ca
	}
	qI = m.Env.PyErr_Occurred(m)
	a = m.M
	if qI != 0 {
		goto f
	}
ca:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ != 0 {
		goto f
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[20])))
	if qL == 0 {
		goto cb
	}
	d1 = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	qN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[21])))
	qO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[22])))
	qP = m.Env.PyObject_SetAttr(m, qM, qN, qO)
	a = m.M
	if qP < 0 {
		goto f
	}
cb:
	d2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d2 == 0 {
		goto f
	}
	qQ = m.G1
	qR = m.Env.PyDict_GetItemString(m, d2, qQ+73179)
	a = m.M
	if qR != 0 {
		goto cc
	}
	fC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	qT = m.Env.PyDict_SetItemString(m, d2, fC+73179, qS)
	a = m.M
	if qT < 0 {
		goto f
	}
cc:
	qU = Fn2570(m)
	a = m.M
	if qU < 0 {
		goto f
	}
	qV = Fn2571(m)
	a = m.M
	if qV < 0 {
		goto f
	}
	qW = Fn2572(m)
	a = m.M
	if qW < 0 {
		goto f
	}
	qX = Fn2573(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn2574(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn2575(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn2576(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn2577(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	N = 1
	q2 = Fn2578(m)
	a = m.M
	if 0 <= q2 {
		goto cd
	}
	e = N
	f = 1
	goto a
b9:
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[18])))
	fz = qH
	goto y
cd:
	fD = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = q4
	bC = Fn2579(m, v+48, 2)
	a = m.M
	if bC == 0 {
		e = N
		f = 7
		goto a
	}
	fE = 0
	fF = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[2])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[25])))
	q7 = m.Env.PyDict_SetItem(m, q5, q6, bC)
	a = m.M
	if !(fE <= q7) {
		bc = 7
		bd = bC
		be = fE
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	d3 = 0
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[26])))
	bD = Fn2580(m, q9, d3, d3)
	a = m.M
	if bD == 0 {
		e = N
		f = 9
		goto a
	}
	fI = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[2])))
	rb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[26])))
	rc = m.Env.PyDict_SetItem(m, ra, rb, bD)
	a = m.M
	if !(0 <= rc) {
		bc = 9
		bd = bD
		be = d3
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
G:
	d4 = 0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[27])))
	bE = Fn2580(m, re, d4, d4)
	a = m.M
	if bE == 0 {
		e = N
		f = 10
		goto a
	}
	fL = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[2])))
	rg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[27])))
	rh = m.Env.PyDict_SetItem(m, rf, rg, bE)
	a = m.M
	if !(0 <= rh) {
		bc = 10
		bd = bE
		be = d4
		goto i
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
H:
	dv = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[28])))
	bF = Fn2580(m, rj, dv, dv)
	a = m.M
	if bF == 0 {
		e = N
		f = 11
		goto a
	}
	fO = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[2])))
	rl = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[28])))
	rm = m.Env.PyDict_SetItem(m, rk, rl, bF)
	a = m.M
	if !(0 <= rm) {
		bc = 11
		bd = bF
		be = dv
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	d5 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[31])))
	O = Fn2580(m, rp, v+48, 2)
	a = m.M
	if O == 0 {
		e = N
		f = 12
		goto a
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[30])))
	dw = 12
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[29])))
	bG = Fn2581(m, O, fT)
	a = m.M
	if bG == 0 {
		bc = dw
		bd = O
		be = dv
		goto i
	}
	fU = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[2])))
	rs = m.Env.PyDict_SetItem(m, rr, fT, bG)
	a = m.M
	if rs < fU {
		bt = dw
		bu = O
		bv = fU
		bw = bG
		goto j
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fV {
		goto J
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW
	if fW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn2581(m, O, fS)
	a = m.M
	if bH == 0 {
		bT = dw
		bU = O
		goto k
	}
	fX = 0
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[2])))
	rv = m.Env.PyDict_SetItem(m, ru, fS, bH)
	a = m.M
	if rv < fX {
		bt = dw
		bu = O
		bv = fX
		bw = bH
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	f2 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[33])))
	bg = Fn2580(m, rx, v+48, 1)
	a = m.M
	if bg == 0 {
		e = 1
		f = 15
		goto a
	}
	f3 = 15
	ry = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[32])))
	bI = Fn2581(m, bg, f4)
	a = m.M
	if bI == 0 {
		bT = f3
		bU = bg
		goto k
	}
	f5 = 0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[2])))
	rB = m.Env.PyDict_SetItem(m, rA, f4, bI)
	a = m.M
	if rB < f5 {
		bt = f3
		bu = bg
		bv = f5
		bw = bI
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f6 {
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f7
	if f7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto N
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	ga = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[33])))
	bh = Fn2580(m, rD, v+48, 1)
	a = m.M
	if bh == 0 {
		e = 1
		f = 16
		goto a
	}
	gb = 16
	rE = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[34])))
	bJ = Fn2581(m, bh, gc)
	a = m.M
	if bJ == 0 {
		bT = gb
		bU = bh
		goto k
	}
	gd = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[2])))
	rH = m.Env.PyDict_SetItem(m, rG, gc, bJ)
	a = m.M
	if rH < gd {
		bt = gb
		bu = bh
		bv = gd
		bw = bJ
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ge {
		goto O
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gf
	if gf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	gi = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[36])))
	bi = Fn2580(m, rJ, v+48, 1)
	a = m.M
	if bi == 0 {
		e = 1
		f = 17
		goto a
	}
	gj = 17
	rK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[35])))
	bK = Fn2581(m, bi, gk)
	a = m.M
	if bK == 0 {
		bT = gj
		bU = bi
		goto k
	}
	gl = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[2])))
	rN = m.Env.PyDict_SetItem(m, rM, gk, bK)
	a = m.M
	if rN < gl {
		bt = gj
		bu = bi
		bv = gl
		bw = bK
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	gr = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[33])))
	bj = Fn2580(m, rP, v+48, 1)
	a = m.M
	if bj == 0 {
		e = 1
		f = 18
		goto a
	}
	gs = 18
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[37])))
	bL = Fn2581(m, bj, rR)
	a = m.M
	if bL == 0 {
		bT = gs
		bU = bj
		goto k
	}
	gt = 0
	gu = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[2])))
	rT = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[38])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, bL)
	a = m.M
	if rU < gt {
		bt = gs
		bu = bj
		bv = gt
		bw = bL
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gv {
		goto S
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gw
	if gw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto T
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
T:
	gz = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[40])))
	bk = Fn2580(m, rW, v+48, 1)
	a = m.M
	if bk == 0 {
		e = 1
		f = 19
		goto a
	}
	gA = 19
	rX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[39])))
	bM = Fn2581(m, bk, gB)
	a = m.M
	if bM == 0 {
		bT = gA
		bU = bk
		goto k
	}
	gC = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[2])))
	r0 = m.Env.PyDict_SetItem(m, rZ, gB, bM)
	a = m.M
	if r0 < gC {
		bt = gA
		bu = bk
		bv = gC
		bw = bM
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gD {
		goto U
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gE
	if gE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
U:
	gF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gF {
		goto V
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG
	if gG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
V:
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[38])))
	at = Fn2582(m, r2)
	a = m.M
	if at == 0 {
		e = 1
		f = 20
		goto a
	}
	r3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[41])))
	r4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(r4)+72))
	if gI == 0 {
		goto ce
	}
	r5 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, at, gH)
	a = m.M
	bl = r5
cf:
	if bl != 0 {
		goto cg
	}
	bc = 20
	bd = at
	be = 0
	goto i
ce:
	r6 = m.Env.PyObject_GetAttr(m, at, gH)
	a = m.M
	bl = r6
	goto cf
cg:
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	gL = 0
	gM = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[2])))
	r8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[41])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bl)
	a = m.M
	if !(gL <= r9) {
		E = 20
		F = bl
		G = gL
		H = 0
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto X
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	d6 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2])))
	sb = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	sc = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	sd = m.Env.PyDict_SetItem(m, sa, sb, sc)
	a = m.M
	if !(0 <= sd) {
		e = 1
		f = 22
		goto a
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[27])))
	au = Fn2582(m, sf)
	a = m.M
	if au == 0 {
		goto D
	}
	sg = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[44])))
	sh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if gQ == 0 {
		goto ch
	}
	si = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, au, gP)
	a = m.M
	bN = si
ci:
	if bN != 0 {
		goto cj
	}
	ph = 26
	pi = 0
	pj = au
ck:
	pk = 0
	dB = ph
	dC = pi
	dD = pk
	dE = pj
	dF = pk
	goto z
ch:
	sj = m.Env.PyObject_GetAttr(m, au, gP)
	a = m.M
	bN = sj
	goto ci
cl:
	pl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pl {
		goto h
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pm
	if pm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto h
cj:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		goto Y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = sl
	bO = Fn2583(m, bN, v+52, -2147483647)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Z:
	if bO == 0 {
		goto D
	}
	gV = 0
	gW = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[2])))
	sn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[46])))
	so = m.Env.PyDict_SetItem(m, sm, sn, bO)
	a = m.M
	if !(gV <= so) {
		E = 26
		F = bO
		G = gV
		H = 0
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	b4 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[47])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[49])))
	bm = Fn2584(m, b4+742880, sp, sq, sr, ss)
	a = m.M
	if bm == 0 {
		e = 1
		f = 29
		goto a
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	gZ = 0
	g0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[2])))
	sv = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[47])))
	sw = m.Env.PyDict_SetItem(m, su, sv, bm)
	a = m.M
	if !(gZ <= sw) {
		E = 29
		F = bm
		G = gZ
		H = 0
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	b5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	sy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[51])))
	av = Fn2584(m, b5+742896, sx, sy, sz, sA)
	a = m.M
	if av == 0 {
		e = 1
		f = 39
		goto a
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	sC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = d7
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
cm:
	g4 = 0
	g5 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2])))
	sE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[50])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, av)
	a = m.M
	if !(g4 <= sF) {
		E = 39
		F = av
		G = g4
		H = 0
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	b6 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[53])))
	sH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[48])))
	sI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[54])))
	bn = Fn2584(m, b6+742912, sG, sH, sI, sJ)
	a = m.M
	if bn == 0 {
		e = 1
		f = 73
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	g8 = 0
	g9 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[2])))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[53])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, bn)
	a = m.M
	if !(g8 <= sN) {
		E = 73
		F = bn
		G = g8
		H = 0
		goto g
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ad:
	b7 = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	sP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48])))
	sQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[2])))
	sR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	bo = Fn2584(m, b7+742928, sO, sP, sQ, sR)
	a = m.M
	if bo == 0 {
		e = 1
		f = 99
		goto a
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	hc = 0
	hd = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[2])))
	sU = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[55])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bo)
	a = m.M
	if !(hc <= sV) {
		E = 99
		F = bo
		G = hc
		H = 0
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < he {
		goto ae
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hf
	if hf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	b8 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	sX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[48])))
	sY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	bp = Fn2584(m, b8+742944, sW, sX, sY, sZ)
	a = m.M
	if bp == 0 {
		e = 1
		f = 110
		goto a
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	hg = 0
	hh = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[2])))
	s2 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[57])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bp)
	a = m.M
	if !(hg <= s3) {
		E = 110
		F = bp
		G = hg
		H = 0
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hi {
		goto af
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hj
	if hj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
af:
	hk = 0
	dx = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[5])))
	hl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[23])))
	s5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	s6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[59])))
	b = Fn2585(m, hk, s4, hl, hl, s5, s6)
	a = m.M
	if b == 0 {
		e = 1
		f = 141
		goto a
	}
	dy = 156
	b9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[60])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[2])))
	ta = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[61])))
	J = Fn2584(m, b9+742960, s7, s8, s9, ta)
	a = m.M
	if J == 0 {
		E = dy
		F = b
		G = hk
		H = 0
		goto g
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dz = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[62])))
	hm = m.Env.PyObject_CallObject(m, td, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = hm
	if hm == dz {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[35])))
	hn = Fn2582(m, tf)
	a = m.M
	if hn == 0 {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	tg = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(tg)+8)) = hn
	th = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = th + 1288
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G9
	tk = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[63])))
	if ti != tj {
		goto cn
	}
	tl = m.Env.PyDict_SetItem(m, b, ho, J)
	a = m.M
	hp = tl
co:
	hq = 0
	if hp < hq {
		E = dy
		F = b
		G = hq
		H = J
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	ht = 168
	ca = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[64])))
	to = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[48])))
	tp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[2])))
	tq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[65])))
	aw = Fn2584(m, ca+742976, tn, to, tp, tq)
	a = m.M
	if aw == 0 {
		k = ht
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G9
	tu = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[66])))
	if ts != tt {
		goto cp
	}
	tv = m.Env.PyDict_SetItem(m, b, hu, aw)
	a = m.M
	hv = tv
cq:
	hw = 0
	if hv < hw {
		E = ht
		F = b
		G = hw
		H = aw
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ah:
	hz = 173
	cb = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	ty = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[48])))
	tz = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2])))
	tA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[68])))
	S = Fn2584(m, cb+742992, tx, ty, tz, tA)
	a = m.M
	if S == 0 {
		k = hz
		goto b
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	tC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = d8
	hA = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hA + 1
cr:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = m.G9
	tF = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[70])))
	if tD != tE {
		goto cs
	}
	tG = m.Env.PyDict_SetItem(m, b, hB, S)
	a = m.M
	hC = tG
ct:
	hD = 0
	if hC < hD {
		E = hz
		F = b
		G = hD
		H = S
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hE {
		goto ai
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hF
	if hF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	hG = 197
	cc = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71])))
	tJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[48])))
	tK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	tL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[72])))
	ax = Fn2584(m, cc+743008, tI, tJ, tK, tL)
	a = m.M
	if ax == 0 {
		k = hG
		goto b
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tO = m.G9
	tP = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[73])))
	if tN != tO {
		goto cu
	}
	tQ = m.Env.PyDict_SetItem(m, b, hH, ax)
	a = m.M
	hI = tQ
cv:
	hJ = 0
	if hI < hJ {
		g = hG
		h = hJ
		i = b
		j = ax
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hK {
		goto aj
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hL
	if hL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	hM = 202
	cd = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	tT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[48])))
	tU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	tV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[75])))
	T = Fn2584(m, cd+743024, tS, tT, tU, tV)
	a = m.M
	if T == 0 {
		k = hM
		goto b
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	tX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = d9
	hN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hN + 1
cw:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tZ = m.G9
	t0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[77])))
	if tY != tZ {
		goto cx
	}
	t1 = m.Env.PyDict_SetItem(m, b, hO, T)
	a = m.M
	hP = t1
cy:
	hQ = 0
	if hP < hQ {
		g = hM
		h = hQ
		i = b
		j = T
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hR {
		goto ak
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hS
	if hS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	hT = 217
	ce = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[78])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	t6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[79])))
	ay = Fn2584(m, ce+743040, t3, t4, t5, t6)
	a = m.M
	if ay == 0 {
		k = hT
		goto b
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t9 = m.G9
	ua = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[80])))
	if t8 != t9 {
		goto cz
	}
	ub = m.Env.PyDict_SetItem(m, b, hU, ay)
	a = m.M
	hV = ub
cA:
	hW = 0
	if hV < hW {
		g = hT
		h = hW
		i = b
		j = ay
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
al:
	hZ = 224
	cf = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[81])))
	ue = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
	uf = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[2])))
	ug = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[82])))
	az = Fn2584(m, cf+743056, ud, ue, uf, ug)
	a = m.M
	if az == 0 {
		k = hZ
		goto b
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uj = m.G9
	uk = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[83])))
	if ui != uj {
		goto cB
	}
	ul = m.Env.PyDict_SetItem(m, b, h0, az)
	a = m.M
	h1 = ul
cC:
	h2 = 0
	if h1 < h2 {
		g = hZ
		h = h2
		i = b
		j = az
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h3 {
		goto am
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h4
	if h4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	h5 = 227
	cg = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[84])))
	uo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48])))
	up = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[2])))
	uq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[85])))
	aA = Fn2584(m, cg+743072, un, uo, up, uq)
	a = m.M
	if aA == 0 {
		k = h5
		goto b
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ut = m.G9
	uu = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[86])))
	if us != ut {
		goto cD
	}
	uv = m.Env.PyDict_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uv
cE:
	h8 = 0
	if h7 < h8 {
		g = h5
		h = h8
		i = b
		j = aA
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h9 {
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ia
	if ia != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	ib = 233
	ch = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	uy = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[48])))
	uz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	uA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[88])))
	aB = Fn2584(m, ch+743088, ux, uy, uz, uA)
	a = m.M
	if aB == 0 {
		k = ib
		goto b
	}
	uB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uD = m.G9
	uE = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[89])))
	if uC != uD {
		goto cF
	}
	uF = m.Env.PyDict_SetItem(m, b, ic, aB)
	a = m.M
	id = uF
cG:
	ie = 0
	if id < ie {
		g = ib
		h = ie
		i = b
		j = aB
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ig {
		goto ao
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ih
	if ih != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	ii = 249
	ci = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[90])))
	uI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[48])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[2])))
	uK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[91])))
	U = Fn2584(m, ci+743104, uH, uI, uJ, uK)
	a = m.M
	if U == 0 {
		k = ii
		goto b
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	uM = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = ea
	ij = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ij {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ij + 1
cH:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uO = m.G9
	uP = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[93])))
	if uN != uO {
		goto cI
	}
	uQ = m.Env.PyDict_SetItem(m, b, ik, U)
	a = m.M
	il = uQ
cJ:
	im = 0
	if il < im {
		g = ii
		h = im
		i = b
		j = U
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < in {
		goto ap
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = io
	if io != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	ip = 343
	cj = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94])))
	uT = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[48])))
	uU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	uV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[95])))
	V = Fn2584(m, cj+743120, uS, uT, uU, uV)
	a = m.M
	if V == 0 {
		k = ip
		goto b
	}
	uW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	uX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = eb
	iq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iq {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iq + 1
cK:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uZ = m.G9
	u0 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[97])))
	if uY != uZ {
		goto cL
	}
	u1 = m.Env.PyDict_SetItem(m, b, ir, V)
	a = m.M
	is = u1
cM:
	it = 0
	if is < it {
		g = ip
		h = it
		i = b
		j = V
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iu {
		goto aq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iv
	if iv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	iw = 363
	ck = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[48])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[2])))
	u6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[99])))
	aC = Fn2584(m, ck+743136, u3, u4, u5, u6)
	a = m.M
	if aC == 0 {
		k = iw
		goto b
	}
	u7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u9 = m.G9
	va = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[100])))
	if u8 != u9 {
		goto cN
	}
	vb = m.Env.PyDict_SetItem(m, b, ix, aC)
	a = m.M
	iy = vb
cO:
	iz = 0
	if iy < iz {
		g = iw
		h = iz
		i = b
		j = aC
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iA {
		goto ar
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iB
	if iB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	iC = 410
	cl = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101])))
	ve = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[48])))
	vf = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2])))
	vg = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	aD = Fn2584(m, cl+743152, vd, ve, vf, vg)
	a = m.M
	if aD == 0 {
		k = iC
		goto b
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vj = m.G9
	vk = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[103])))
	if vi != vj {
		goto cP
	}
	vl = m.Env.PyDict_SetItem(m, b, iD, aD)
	a = m.M
	iE = vl
cQ:
	iF = 0
	if iE < iF {
		g = iC
		h = iF
		i = b
		j = aD
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto as
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	iI = 418
	cm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104])))
	vo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[48])))
	vp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[105])))
	aE = Fn2584(m, cm+743168, vn, vo, vp, vq)
	a = m.M
	if aE == 0 {
		k = iI
		goto b
	}
	vr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vt = m.G9
	vu = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[106])))
	if vs != vt {
		goto cR
	}
	vv = m.Env.PyDict_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vv
cS:
	iL = 0
	if iK < iL {
		g = iI
		h = iL
		i = b
		j = aE
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto at
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
at:
	iO = 422
	cn = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[107])))
	vy = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[48])))
	vz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[2])))
	vA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	aF = Fn2584(m, cn+743184, vx, vy, vz, vA)
	a = m.M
	if aF == 0 {
		k = iO
		goto b
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G9
	vE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[109])))
	if vC != vD {
		goto cT
	}
	vF = m.Env.PyDict_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vF
cU:
	iR = 0
	if iQ < iR {
		g = iO
		h = iR
		i = b
		j = aF
		goto c
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iS {
		goto au
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iT
	if iT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	iU = 433
	co = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[110])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[48])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	vK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[111])))
	aG = Fn2584(m, co+743200, vH, vI, vJ, vK)
	a = m.M
	if aG == 0 {
		k = iU
		goto b
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vN = m.G9
	vO = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[112])))
	if vM != vN {
		goto cV
	}
	vP = m.Env.PyDict_SetItem(m, b, iV, aG)
	a = m.M
	iW = vP
cW:
	iX = 0
	if iW < iX {
		g = iU
		h = iX
		i = b
		j = aG
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	i0 = 451
	cp = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	vS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[48])))
	vT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[2])))
	vU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	aH = Fn2584(m, cp+743216, vR, vS, vT, vU)
	a = m.M
	if aH == 0 {
		k = i0
		goto b
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G9
	vY = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[115])))
	if vW != vX {
		goto cX
	}
	vZ = m.Env.PyDict_SetItem(m, b, i1, aH)
	a = m.M
	i2 = vZ
cY:
	i3 = 0
	if i2 < i3 {
		g = i0
		h = i3
		i = b
		j = aH
		goto c
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i4 {
		goto aw
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i5
	if i5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	i6 = 463
	cq = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[116])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[2])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[117])))
	aI = Fn2584(m, cq+743232, v1, v2, v3, v4)
	a = m.M
	if aI == 0 {
		k = i6
		goto b
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v7 = m.G9
	v8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[118])))
	if v6 != v7 {
		goto cZ
	}
	v9 = m.Env.PyDict_SetItem(m, b, i7, aI)
	a = m.M
	i8 = v9
c0:
	i9 = 0
	if i8 < i9 {
		g = i6
		h = i9
		i = b
		j = aI
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto ax
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	jc = 470
	cr = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[119])))
	wc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[48])))
	wd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2])))
	we = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[120])))
	aJ = Fn2584(m, cr+743248, wb, wc, wd, we)
	a = m.M
	if aJ == 0 {
		k = jc
		goto b
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wh = m.G9
	wi = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[121])))
	if wg != wh {
		goto c1
	}
	wj = m.Env.PyDict_SetItem(m, b, jd, aJ)
	a = m.M
	je = wj
c2:
	jf = 0
	if je < jf {
		g = jc
		h = jf
		i = b
		j = aJ
		goto c
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jg {
		goto ay
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jh
	if jh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	ji = 474
	cs = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[122])))
	wm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[48])))
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[123])))
	aK = Fn2584(m, cs+743264, wl, wm, wn, wo)
	a = m.M
	if aK == 0 {
		k = ji
		goto b
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wr = m.G9
	ws = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[124])))
	if wq != wr {
		goto c3
	}
	wt = m.Env.PyDict_SetItem(m, b, jj, aK)
	a = m.M
	jk = wt
c4:
	jl = 0
	if jk < jl {
		g = ji
		h = jl
		i = b
		j = aK
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto az
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	jo = 484
	ct = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[125])))
	ww = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[48])))
	wx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[2])))
	wy = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[126])))
	aL = Fn2584(m, ct+743280, wv, ww, wx, wy)
	a = m.M
	if aL == 0 {
		k = jo
		goto b
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wB = m.G9
	wC = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[127])))
	if wA != wB {
		goto c5
	}
	wD = m.Env.PyDict_SetItem(m, b, jp, aL)
	a = m.M
	jq = wD
c6:
	jr = 0
	if jq < jr {
		g = jo
		h = jr
		i = b
		j = aL
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < js {
		goto aA
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jt
	if jt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	ju = 495
	cu = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	wG = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	wH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	wI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[129])))
	aM = Fn2584(m, cu+743296, wF, wG, wH, wI)
	a = m.M
	if aM == 0 {
		k = ju
		goto b
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G9
	wM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[130])))
	if wK != wL {
		goto c7
	}
	wN = m.Env.PyDict_SetItem(m, b, jv, aM)
	a = m.M
	jw = wN
c8:
	jx = 0
	if jw < jx {
		g = ju
		h = jx
		i = b
		j = aM
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jy {
		goto aB
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jz
	if jz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	jA = 506
	cv = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[131])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	wR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	wS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[132])))
	W = Fn2584(m, cv+743312, wP, wQ, wR, wS)
	a = m.M
	if W == 0 {
		k = jA
		goto b
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	wU = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = ec
	jB = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jB + 1
c9:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wW = m.G9
	wX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[133])))
	if wV != wW {
		goto da
	}
	wY = m.Env.PyDict_SetItem(m, b, jC, W)
	a = m.M
	jD = wY
db:
	jE = 0
	if jD < jE {
		g = jA
		h = jE
		i = b
		j = W
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto aC
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jG
	if jG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	jH = 523
	cw = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[134])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
	aN = Fn2584(m, cw+743328, w0, w1, w2, w3)
	a = m.M
	if aN == 0 {
		k = jH
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G9
	w7 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[136])))
	if w5 != w6 {
		goto dc
	}
	w8 = m.Env.PyDict_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w8
dd:
	jK = 0
	if jJ < jK {
		g = jH
		h = jK
		i = b
		j = aN
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jL {
		goto aD
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jM
	if jM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	jN = 530
	cx = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[137])))
	xb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
	xc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	xd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[138])))
	aO = Fn2584(m, cx+743344, xa, xb, xc, xd)
	a = m.M
	if aO == 0 {
		k = jN
		goto b
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xg = m.G9
	xh = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[139])))
	if xf != xg {
		goto de
	}
	xi = m.Env.PyDict_SetItem(m, b, jO, aO)
	a = m.M
	jP = xi
df:
	jQ = 0
	if jP < jQ {
		g = jN
		h = jQ
		i = b
		j = aO
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jR {
		goto aE
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	if jS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aE:
	jT = 541
	cy = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	xl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	xm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	xn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
	X = Fn2584(m, cy+743360, xk, xl, xm, xn)
	a = m.M
	if X == 0 {
		k = jT
		goto b
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	xp = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ed
	jU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jU {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jU + 1
dg:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = m.G9
	xs = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[142])))
	if xq != xr {
		goto dh
	}
	xt = m.Env.PyDict_SetItem(m, b, jV, X)
	a = m.M
	jW = xt
di:
	jX = 0
	if jW < jX {
		g = jT
		h = jX
		i = b
		j = X
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jY {
		goto aF
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jZ
	if jZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	j0 = 559
	cz = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[143])))
	xw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[48])))
	xx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2])))
	xy = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[144])))
	aP = Fn2584(m, cz+743376, xv, xw, xx, xy)
	a = m.M
	if aP == 0 {
		k = j0
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xB = m.G9
	xC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[145])))
	if xA != xB {
		goto dj
	}
	xD = m.Env.PyDict_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xD
dk:
	j3 = 0
	if j2 < j3 {
		g = j0
		h = j3
		i = b
		j = aP
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j4 {
		goto aG
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j5
	if j5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	j6 = 589
	cA = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[146])))
	xG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[48])))
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[147])))
	aQ = Fn2584(m, cA+743392, xF, xG, xH, xI)
	a = m.M
	if aQ == 0 {
		k = j6
		goto b
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xL = m.G9
	xM = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[148])))
	if xK != xL {
		goto dl
	}
	xN = m.Env.PyDict_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xN
dm:
	j9 = 0
	if j8 < j9 {
		g = j6
		h = j9
		i = b
		j = aQ
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ka {
		goto aH
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kb
	if kb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aH:
	kc = 608
	cB = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[149])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[48])))
	xR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[2])))
	xS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[150])))
	aR = Fn2584(m, cB+743408, xP, xQ, xR, xS)
	a = m.M
	if aR == 0 {
		k = kc
		goto b
	}
	xT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xV = m.G9
	xW = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[151])))
	if xU != xV {
		goto dn
	}
	xX = m.Env.PyDict_SetItem(m, b, kd, aR)
	a = m.M
	ke = xX
do:
	kf = 0
	if ke < kf {
		g = kc
		h = kf
		i = b
		j = aR
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kg {
		goto aI
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kh
	if kh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	ki = 632
	cC = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[152])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[48])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[153])))
	aS = Fn2584(m, cC+743424, xZ, x0, x1, x2)
	a = m.M
	if aS == 0 {
		k = ki
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G9
	x6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[154])))
	if x4 != x5 {
		goto dp
	}
	x7 = m.Env.PyDict_SetItem(m, b, kj, aS)
	a = m.M
	kk = x7
dq:
	kl = 0
	if kk < kl {
		g = ki
		h = kl
		i = b
		j = aS
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < km {
		goto aJ
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kn
	if kn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	ko = 641
	cD = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[155])))
	ya = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[48])))
	yb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[2])))
	yc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[156])))
	aT = Fn2584(m, cD+743440, x9, ya, yb, yc)
	a = m.M
	if aT == 0 {
		k = ko
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yf = m.G9
	yg = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[157])))
	if ye != yf {
		goto dr
	}
	yh = m.Env.PyDict_SetItem(m, b, kp, aT)
	a = m.M
	kq = yh
ds:
	kr = 0
	if kq < kr {
		g = ko
		h = kr
		i = b
		j = aT
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ks {
		goto aK
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kt
	if kt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	ku = 650
	cE = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[158])))
	yk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	yl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[2])))
	ym = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[159])))
	aU = Fn2584(m, cE+743456, yj, yk, yl, ym)
	a = m.M
	if aU == 0 {
		k = ku
		goto b
	}
	yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	yo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yp = m.G9
	yq = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[160])))
	if yo != yp {
		goto dt
	}
	yr = m.Env.PyDict_SetItem(m, b, kv, aU)
	a = m.M
	kw = yr
du:
	kx = 0
	if kw < kx {
		g = ku
		h = kx
		i = b
		j = aU
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ky {
		goto aL
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kz
	if kz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	kA = 659
	cF = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	yu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[48])))
	yv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[2])))
	yw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[162])))
	aV = Fn2584(m, cF+743472, yt, yu, yv, yw)
	a = m.M
	if aV == 0 {
		k = kA
		goto b
	}
	yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yz = m.G9
	yA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[163])))
	if yy != yz {
		goto dv
	}
	yB = m.Env.PyDict_SetItem(m, b, kB, aV)
	a = m.M
	kC = yB
dw:
	kD = 0
	if kC < kD {
		g = kA
		h = kD
		i = b
		j = aV
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kE {
		goto aM
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kF
	if kF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aM:
	kG = 668
	cG = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[164])))
	yE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[48])))
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[2])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[165])))
	aW = Fn2584(m, cG+743488, yD, yE, yF, yG)
	a = m.M
	if aW == 0 {
		k = kG
		goto b
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yJ = m.G9
	yK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[166])))
	if yI != yJ {
		goto dx
	}
	yL = m.Env.PyDict_SetItem(m, b, kH, aW)
	a = m.M
	kI = yL
dy:
	kJ = 0
	if kI < kJ {
		g = kG
		h = kJ
		i = b
		j = aW
		goto c
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kK {
		goto aN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL
	if kL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	kM = 689
	cH = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[167])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[48])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[2])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[168])))
	Y = Fn2584(m, cH+743504, yN, yO, yP, yQ)
	a = m.M
	if Y == 0 {
		k = kM
		goto b
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	yS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = ee
	kN = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kN + 1
dz:
	yT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yU = m.G9
	yV = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[170])))
	if yT != yU {
		goto dA
	}
	yW = m.Env.PyDict_SetItem(m, b, kO, Y)
	a = m.M
	kP = yW
dB:
	kQ = 0
	if kP < kQ {
		g = kM
		h = kQ
		i = b
		j = Y
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kR {
		goto aO
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kS
	if kS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aO:
	kT = 711
	cI = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[171])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[172])))
	Z = Fn2584(m, cI+743520, yY, yZ, y0, y1)
	a = m.M
	if Z == 0 {
		k = kT
		goto b
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	y3 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = ef
	kU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kU {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = kU + 1
dC:
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y5 = m.G9
	y6 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[173])))
	if y4 != y5 {
		goto dD
	}
	y7 = m.Env.PyDict_SetItem(m, b, kV, Z)
	a = m.M
	kW = y7
dE:
	kX = 0
	if kW < kX {
		g = kT
		h = kX
		i = b
		j = Z
		goto c
	}
	kY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kY {
		goto aP
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kZ
	if kZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	k0 = 745
	cJ = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[174])))
	za = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[48])))
	zb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[2])))
	zc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[175])))
	aa = Fn2584(m, cJ+743536, y9, za, zb, zc)
	a = m.M
	if aa == 0 {
		k = k0
		goto b
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ze = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = eg
	k1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < k1 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = k1 + 1
dF:
	zf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zg = m.G9
	zh = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[177])))
	if zf != zg {
		goto dG
	}
	zi = m.Env.PyDict_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zi
dH:
	k4 = 0
	if k3 < k4 {
		g = k0
		h = k4
		i = b
		j = aa
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	k7 = 796
	cK = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[178])))
	zl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	zm = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	zn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[179])))
	ab = Fn2584(m, cK+743552, zk, zl, zm, zn)
	a = m.M
	if ab == 0 {
		k = k7
		goto b
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	zp = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = eh
	k8 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < k8 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = k8 + 1
dI:
	zq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zr = m.G9
	zs = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[181])))
	if zq != zr {
		goto dJ
	}
	zt = m.Env.PyDict_SetItem(m, b, k9, ab)
	a = m.M
	la = zt
dK:
	lb = 0
	if la < lb {
		g = k7
		h = lb
		i = b
		j = ab
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lc {
		goto aR
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ld
	if ld != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	le = 818
	cL = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[182])))
	zw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[48])))
	zx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[2])))
	zy = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[183])))
	ac = Fn2584(m, cL+743568, zv, zw, zx, zy)
	a = m.M
	if ac == 0 {
		k = le
		goto b
	}
	zz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ei
	lf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lf {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = lf + 1
dL:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zC = m.G9
	zD = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[185])))
	if zB != zC {
		goto dM
	}
	zE = m.Env.PyDict_SetItem(m, b, lg, ac)
	a = m.M
	lh = zE
dN:
	li = 0
	if lh < li {
		g = le
		h = li
		i = b
		j = ac
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lj {
		goto aS
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lk
	if lk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aS:
	ll = 850
	cM = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[186])))
	zH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48])))
	zI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[187])))
	ad = Fn2584(m, cM+743584, zG, zH, zI, zJ)
	a = m.M
	if ad == 0 {
		k = ll
		goto b
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zL = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ej
	lm = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = lm + 1
dO:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zN = m.G9
	zO = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[188])))
	if zM != zN {
		goto dP
	}
	zP = m.Env.PyDict_SetItem(m, b, ln, ad)
	a = m.M
	lo = zP
dQ:
	lp = 0
	if lo < lp {
		g = ll
		h = lp
		i = b
		j = ad
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lq {
		goto aT
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lr
	if lr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ls = 866
	cN = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[189])))
	zS = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[190])))
	ae = Fn2584(m, cN+743600, zR, zS, zT, zU)
	a = m.M
	if ae == 0 {
		k = ls
		goto b
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ek
	lt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lt {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = lt + 1
dR:
	zX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zY = m.G9
	zZ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[191])))
	if zX != zY {
		goto dS
	}
	z0 = m.Env.PyDict_SetItem(m, b, lu, ae)
	a = m.M
	lv = z0
dT:
	lw = 0
	if lv < lw {
		g = ls
		h = lw
		i = b
		j = ae
		goto c
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lx {
		goto aU
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ly
	if ly != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	lz = 879
	cO = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[192])))
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[48])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[193])))
	aX = Fn2584(m, cO+743616, z2, z3, z4, z5)
	a = m.M
	if aX == 0 {
		k = lz
		goto b
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z8 = m.G9
	z9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[194])))
	if z7 != z8 {
		goto dU
	}
	Aa = m.Env.PyDict_SetItem(m, b, lA, aX)
	a = m.M
	lB = Aa
dV:
	lC = 0
	if lB < lC {
		g = lz
		h = lC
		i = b
		j = aX
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lD {
		goto aV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lE
	if lE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aV:
	lF = 925
	cP = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[195])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[48])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[2])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[196])))
	af = Fn2584(m, cP+743632, Ac, Ad, Ae, Af)
	a = m.M
	if af == 0 {
		k = lF
		goto b
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	Ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = el
	lG = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < lG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lG + 1
dW:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Aj = m.G9
	Ak = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[197])))
	if Ai != Aj {
		goto dX
	}
	Al = m.Env.PyDict_SetItem(m, b, lH, af)
	a = m.M
	lI = Al
dY:
	lJ = 0
	if lI < lJ {
		g = lF
		h = lJ
		i = b
		j = af
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lK {
		goto aW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lL
	if lL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	lM = 955
	cQ = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[198])))
	Ao = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[48])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[2])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[199])))
	ag = Fn2584(m, cQ+743648, An, Ao, Ap, Aq)
	a = m.M
	if ag == 0 {
		k = lM
		goto b
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	As = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = em
	lN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lN {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = lN + 1
dZ:
	At = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Au = m.G9
	Av = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[200])))
	if At != Au {
		goto d0
	}
	Aw = m.Env.PyDict_SetItem(m, b, lO, ag)
	a = m.M
	lP = Aw
d1:
	lQ = 0
	if lP < lQ {
		g = lM
		h = lQ
		i = b
		j = ag
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lR {
		goto aX
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lS
	if lS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	lT = 973
	cR = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[201])))
	Az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48])))
	AA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[2])))
	AB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[202])))
	aY = Fn2584(m, cR+743664, Ay, Az, AA, AB)
	a = m.M
	if aY == 0 {
		k = lT
		goto b
	}
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AE = m.G9
	AF = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[203])))
	if AD != AE {
		goto d2
	}
	AG = m.Env.PyDict_SetItem(m, b, lU, aY)
	a = m.M
	lV = AG
d3:
	lW = 0
	if lV < lW {
		g = lT
		h = lW
		i = b
		j = aY
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lX {
		goto aY
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lY
	if lY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	lZ = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = AI
	l1 = 986
	en = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[205])))
	bq = Fn2580(m, AJ, v+48, 1)
	a = m.M
	if bq == en {
		pn = l1
		po = en
		pp = b
		goto E
	}
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[204])))
	br = Fn2581(m, bq, AL)
	a = m.M
	if br == 0 {
		g = l1
		h = en
		i = b
		j = bq
		goto c
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AN = m.G9
	AO = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[204])))
	if AM != AN {
		goto d4
	}
	AP = m.Env.PyDict_SetItem(m, b, l2, br)
	a = m.M
	l3 = AP
d5:
	l4 = 0
	if l4 <= l3 {
		goto d6
	}
	mr = 986
	ms = br
	mt = l4
	mu = b
	mv = bq
d7:
	mw = 0
	o = mr
	l = ms
	p = mt
	q = mw
	r = mu
	s = mw
	t = mv
	goto d
cn:
	tm = m.Env.PyObject_SetItem(m, b, ho, J)
	a = m.M
	hp = tm
	goto co
cp:
	tw = m.Env.PyObject_SetItem(m, b, hu, aw)
	a = m.M
	hv = tw
	goto cq
cs:
	tH = m.Env.PyObject_SetItem(m, b, hB, S)
	a = m.M
	hC = tH
	goto ct
cu:
	tR = m.Env.PyObject_SetItem(m, b, hH, ax)
	a = m.M
	hI = tR
	goto cv
cx:
	t2 = m.Env.PyObject_SetItem(m, b, hO, T)
	a = m.M
	hP = t2
	goto cy
cz:
	uc = m.Env.PyObject_SetItem(m, b, hU, ay)
	a = m.M
	hV = uc
	goto cA
cB:
	um = m.Env.PyObject_SetItem(m, b, h0, az)
	a = m.M
	h1 = um
	goto cC
cD:
	uw = m.Env.PyObject_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uw
	goto cE
cF:
	uG = m.Env.PyObject_SetItem(m, b, ic, aB)
	a = m.M
	id = uG
	goto cG
cI:
	uR = m.Env.PyObject_SetItem(m, b, ik, U)
	a = m.M
	il = uR
	goto cJ
cL:
	u2 = m.Env.PyObject_SetItem(m, b, ir, V)
	a = m.M
	is = u2
	goto cM
cN:
	vc = m.Env.PyObject_SetItem(m, b, ix, aC)
	a = m.M
	iy = vc
	goto cO
cP:
	vm = m.Env.PyObject_SetItem(m, b, iD, aD)
	a = m.M
	iE = vm
	goto cQ
cR:
	vw = m.Env.PyObject_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vw
	goto cS
cT:
	vG = m.Env.PyObject_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vG
	goto cU
cV:
	vQ = m.Env.PyObject_SetItem(m, b, iV, aG)
	a = m.M
	iW = vQ
	goto cW
cX:
	v0 = m.Env.PyObject_SetItem(m, b, i1, aH)
	a = m.M
	i2 = v0
	goto cY
cZ:
	wa = m.Env.PyObject_SetItem(m, b, i7, aI)
	a = m.M
	i8 = wa
	goto c0
c1:
	wk = m.Env.PyObject_SetItem(m, b, jd, aJ)
	a = m.M
	je = wk
	goto c2
c3:
	wu = m.Env.PyObject_SetItem(m, b, jj, aK)
	a = m.M
	jk = wu
	goto c4
c5:
	wE = m.Env.PyObject_SetItem(m, b, jp, aL)
	a = m.M
	jq = wE
	goto c6
c7:
	wO = m.Env.PyObject_SetItem(m, b, jv, aM)
	a = m.M
	jw = wO
	goto c8
da:
	wZ = m.Env.PyObject_SetItem(m, b, jC, W)
	a = m.M
	jD = wZ
	goto db
dc:
	w9 = m.Env.PyObject_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w9
	goto dd
de:
	xj = m.Env.PyObject_SetItem(m, b, jO, aO)
	a = m.M
	jP = xj
	goto df
dh:
	xu = m.Env.PyObject_SetItem(m, b, jV, X)
	a = m.M
	jW = xu
	goto di
dj:
	xE = m.Env.PyObject_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xE
	goto dk
dl:
	xO = m.Env.PyObject_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xO
	goto dm
dn:
	xY = m.Env.PyObject_SetItem(m, b, kd, aR)
	a = m.M
	ke = xY
	goto do
dp:
	x8 = m.Env.PyObject_SetItem(m, b, kj, aS)
	a = m.M
	kk = x8
	goto dq
dr:
	yi = m.Env.PyObject_SetItem(m, b, kp, aT)
	a = m.M
	kq = yi
	goto ds
dt:
	ys = m.Env.PyObject_SetItem(m, b, kv, aU)
	a = m.M
	kw = ys
	goto du
dv:
	yC = m.Env.PyObject_SetItem(m, b, kB, aV)
	a = m.M
	kC = yC
	goto dw
dx:
	yM = m.Env.PyObject_SetItem(m, b, kH, aW)
	a = m.M
	kI = yM
	goto dy
dA:
	yX = m.Env.PyObject_SetItem(m, b, kO, Y)
	a = m.M
	kP = yX
	goto dB
dD:
	y8 = m.Env.PyObject_SetItem(m, b, kV, Z)
	a = m.M
	kW = y8
	goto dE
dG:
	zj = m.Env.PyObject_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zj
	goto dH
dJ:
	zu = m.Env.PyObject_SetItem(m, b, k9, ab)
	a = m.M
	la = zu
	goto dK
dM:
	zF = m.Env.PyObject_SetItem(m, b, lg, ac)
	a = m.M
	lh = zF
	goto dN
dP:
	zQ = m.Env.PyObject_SetItem(m, b, ln, ad)
	a = m.M
	lo = zQ
	goto dQ
dS:
	z1 = m.Env.PyObject_SetItem(m, b, lu, ae)
	a = m.M
	lv = z1
	goto dT
dU:
	Ab = m.Env.PyObject_SetItem(m, b, lA, aX)
	a = m.M
	lB = Ab
	goto dV
dX:
	Am = m.Env.PyObject_SetItem(m, b, lH, af)
	a = m.M
	lI = Am
	goto dY
d0:
	Ax = m.Env.PyObject_SetItem(m, b, lO, ag)
	a = m.M
	lP = Ax
	goto d1
d2:
	AH = m.Env.PyObject_SetItem(m, b, lU, aY)
	a = m.M
	lV = AH
	goto d3
d4:
	AQ = m.Env.PyObject_SetItem(m, b, l2, br)
	a = m.M
	l3 = AQ
	goto d5
d8:
	if n == z {
		goto d9
	}
	mx = 0
	A1 = m.G1
	A2 = m.Env.PyDict_SetItemString(m, c, A1+89379, z)
	a = m.M
	if A2 < mx {
		w = bQ
		x = mx
		y = z
		goto e
	}
d9:
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto aZ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mz
	if mz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d == dA {
		oX = bQ
		oY = n
		oZ = dA
		o0 = u
		o1 = c
		goto a0
	}
	cS = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[206])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[48])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[2])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[207])))
	P = Fn2584(m, cS+743680, A3, A4, A5, A6)
	a = m.M
	if P != 0 {
		goto ea
	}
	w = 991
	x = dA
	y = d
	goto e
d6:
	l5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < l5 {
		goto a1
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = l6
	if l6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	l7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l7 {
		goto a2
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l8
	if l8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	l9 = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[5])))
	AS = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[23])))
	ma = 141
	AT = m.G8
	bs = Fn2587(m, AT, AS, AR, b)
	a = m.M
	if bs == 0 {
		k = ma
		goto b
	}
	AU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	mb = 0
	mc = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[2])))
	AW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[23])))
	AX = m.Env.PyDict_SetItem(m, AV, AW, bs)
	a = m.M
	if AX < mb {
		g = ma
		h = mb
		i = b
		j = bs
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < md {
		goto a3
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = me
	if me != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mf {
		goto a4
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mg
	if mg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a4:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[23])))
	bP = Fn2582(m, AZ)
	a = m.M
	if bP == 0 {
		e = 1
		f = 989
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bP
	mh = 989
	eo = 0
	z = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if z == eo {
		pn = mh
		po = eo
		pp = bP
		goto E
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mi {
		goto a5
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mj
	if mj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	mk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mk {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mk + 1
eb:
	n = Fn2588(m, z)
	a = m.M
	if n == 0 {
		g = mh
		h = eo
		i = z
		j = z
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ml {
		goto a6
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mm
	if mm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	bQ = 989
	u = Fn2589(m, n)
	a = m.M
	if u == 0 {
		mn = 0
		pA = bQ
		pB = n
		pC = mn
		pD = mn
		pE = z
		goto B
	}
	mo = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[208])))
	A0 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[48])))
	c = Fn2585(m, u, n, mq, mq, A0, mo)
	a = m.M
	if c != 0 {
		goto d8
	}
	mr = bQ
	ms = n
	mt = mo
	mu = u
	mv = z
	goto d7
ec:
	Fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	Fn2590(m, ar, bb)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < o3 {
		goto a7
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = o4
	if o4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	o5 = 0
	o6 = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[2])))
	Fi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[24])))
	Fj = m.Env.PyDict_SetItem(m, Fh, Fi, bb)
	a = m.M
	if o5 <= Fj {
		goto ed
	}
	o = df
	l = K
	p = D
	q = o5
	r = 0
	s = B
	t = bb
	goto d
a0:
	o2 = 0
	o = oX
	l = oY
	p = oZ
	q = o2
	r = o0
	s = o1
	t = o2
	goto d
ea:
	A7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	A8 = m.Env.PyList_Append(m, d, P)
	a = m.M
	A9 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = ep
	mA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mA + 1
ee:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bb = m.G9
	Bc = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[63])))
	if Ba != Bb {
		goto ef
	}
	Bd = m.Env.PyDict_SetItem(m, c, mB, P)
	a = m.M
	mC = Bd
eg:
	mD = 0
	if mD <= mC {
		goto eh
	}
	o = 991
	l = n
	p = mD
	q = P
	r = u
	s = c
	t = d
	goto d
ef:
	Be = m.Env.PyObject_SetItem(m, c, mB, P)
	a = m.M
	mC = Be
	goto eg
eh:
	mE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mE {
		goto a8
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mF
	if mF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	cT = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[209])))
	Bg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
	Bh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[2])))
	Bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[210])))
	Q = Fn2584(m, cT+743696, Bf, Bg, Bh, Bi)
	a = m.M
	if Q == 0 {
		w = 998
		x = 0
		y = d
		goto e
	}
	Bj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	Bk = m.Env.PyList_Append(m, d, Q)
	a = m.M
	Bl = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = eq
	mG = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mG {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mG + 1
ei:
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bn = m.G9
	Bo = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[70])))
	if Bm != Bn {
		goto ej
	}
	Bp = m.Env.PyDict_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bp
ek:
	mJ = 0
	if mJ <= mI {
		goto el
	}
	o = 998
	l = n
	p = mJ
	q = Q
	r = u
	s = c
	t = d
	goto d
ej:
	Bq = m.Env.PyObject_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bq
	goto ek
el:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto a9
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	cU = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[212])))
	Bs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[2])))
	Bu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[213])))
	aZ = Fn2584(m, cU+743712, Br, Bs, Bt, Bu)
	a = m.M
	if aZ == 0 {
		w = 1014
		x = 0
		y = d
		goto e
	}
	Bv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bx = m.G9
	By = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[66])))
	if Bw != Bx {
		goto em
	}
	Bz = m.Env.PyDict_SetItem(m, c, mM, aZ)
	a = m.M
	mN = Bz
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	o = 1014
	l = n
	p = mO
	q = aZ
	r = u
	s = c
	t = d
	goto d
em:
	BA = m.Env.PyObject_SetItem(m, c, mM, aZ)
	a = m.M
	mN = BA
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mP {
		goto ba
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mQ
	if mQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	cV = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[214])))
	BC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[48])))
	BD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[2])))
	BE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[215])))
	a0 = Fn2584(m, cV+743728, BB, BC, BD, BE)
	a = m.M
	if a0 == 0 {
		w = 1017
		x = 0
		y = d
		goto e
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BH = m.G9
	BI = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[216])))
	if BG != BH {
		goto ep
	}
	BJ = m.Env.PyDict_SetItem(m, c, mR, a0)
	a = m.M
	mS = BJ
eq:
	mT = 0
	if mT <= mS {
		goto er
	}
	o = 1017
	l = n
	p = mT
	q = a0
	r = u
	s = c
	t = d
	goto d
ep:
	BK = m.Env.PyObject_SetItem(m, c, mR, a0)
	a = m.M
	mS = BK
	goto eq
er:
	mU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mU {
		goto bb
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mV
	if mV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	cW = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[217])))
	BM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
	BN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	BO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[218])))
	a1 = Fn2584(m, cW+743744, BL, BM, BN, BO)
	a = m.M
	if a1 == 0 {
		w = 1021
		x = 0
		y = d
		goto e
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BR = m.G9
	BS = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[219])))
	if BQ != BR {
		goto es
	}
	BT = m.Env.PyDict_SetItem(m, c, mW, a1)
	a = m.M
	mX = BT
et:
	mY = 0
	if mY <= mX {
		goto eu
	}
	o = 1021
	l = n
	p = mY
	q = a1
	r = u
	s = c
	t = d
	goto d
es:
	BU = m.Env.PyObject_SetItem(m, c, mW, a1)
	a = m.M
	mX = BU
	goto et
eu:
	mZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mZ {
		goto bc
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = m0
	if m0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bc:
	cX = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[220])))
	BW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	BX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	BY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[221])))
	ah = Fn2584(m, cX+743760, BV, BW, BX, BY)
	a = m.M
	if ah == 0 {
		w = 1050
		x = 0
		y = d
		goto e
	}
	BZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	B0 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = er
	m1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < m1 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = m1 + 1
ev:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B2 = m.G9
	B3 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[223])))
	if B1 != B2 {
		goto ew
	}
	B4 = m.Env.PyDict_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B4
ex:
	m4 = 0
	if m4 <= m3 {
		goto ey
	}
	o = 1050
	l = n
	p = m4
	q = ah
	r = u
	s = c
	t = d
	goto d
ew:
	B5 = m.Env.PyObject_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B5
	goto ex
ey:
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < m5 {
		goto bd
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = m6
	if m6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	m7 = 0
	C = m.Env.PySet_New(m, m7)
	a = m.M
	if C == 0 {
		w = 1070
		x = m7
		y = d
		goto e
	}
	m8 = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[224])))
	B8 = m.Env.PySet_Add(m, C, B7)
	a = m.M
	if !(m8 <= B8) {
		o = 1070
		l = n
		p = m8
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	m9 = 0
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[225])))
	Cb = m.Env.PySet_Add(m, C, Ca)
	a = m.M
	if !(m9 <= Cb) {
		o = 1070
		l = n
		p = m9
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	na = 0
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[226])))
	Ce = m.Env.PySet_Add(m, C, Cd)
	a = m.M
	if !(na <= Ce) {
		o = 1070
		l = n
		p = na
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	nb = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[227])))
	Ch = m.Env.PySet_Add(m, C, Cg)
	a = m.M
	if !(nb <= Ch) {
		o = 1070
		l = n
		p = nb
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cj = m.G9
	Ck = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[228])))
	if Ci != Cj {
		goto ez
	}
	Cl = m.Env.PyDict_SetItem(m, c, nc, C)
	a = m.M
	nd = Cl
eA:
	ne = 0
	if ne <= nd {
		goto eB
	}
	o = 1070
	l = n
	p = ne
	q = C
	r = u
	s = c
	t = d
	goto d
ez:
	Cm = m.Env.PyObject_SetItem(m, c, nc, C)
	a = m.M
	nd = Cm
	goto eA
eB:
	nf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nf {
		goto be
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ng
	if ng != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	cY = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[229])))
	Co = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[48])))
	Cp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2])))
	Cq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[230])))
	a2 = Fn2584(m, cY+743776, Cn, Co, Cp, Cq)
	a = m.M
	if a2 == 0 {
		w = 1074
		x = 0
		y = d
		goto e
	}
	Cr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[231])))
	if Cs != Ct {
		goto eC
	}
	Cv = m.Env.PyDict_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cv
eD:
	nj = 0
	if nj <= ni {
		goto eE
	}
	o = 1074
	l = n
	p = nj
	q = a2
	r = u
	s = c
	t = d
	goto d
eC:
	Cw = m.Env.PyObject_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cw
	goto eD
eE:
	nk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nk {
		goto bf
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nl
	if nl != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	cZ = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[232])))
	Cy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[48])))
	Cz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	CA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[233])))
	a3 = Fn2584(m, cZ+743792, Cx, Cy, Cz, CA)
	a = m.M
	if a3 == 0 {
		w = 1129
		x = 0
		y = d
		goto e
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[234])))
	if CC != CD {
		goto eF
	}
	CF = m.Env.PyDict_SetItem(m, c, nm, a3)
	a = m.M
	nn = CF
eG:
	no = 0
	if no <= nn {
		goto eH
	}
	o = 1129
	l = n
	p = no
	q = a3
	r = u
	s = c
	t = d
	goto d
eF:
	CG = m.Env.PyObject_SetItem(m, c, nm, a3)
	a = m.M
	nn = CG
	goto eG
eH:
	np = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < np {
		goto bg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nq
	if nq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		w = 1137
		x = 0
		y = d
		goto e
	}
	es = 0
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[235])))
	CJ = m.G5
	CK = m.Env.PyDict_SetItem(m, ai, CI, CJ)
	a = m.M
	if !(es <= CK) {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	c0 = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[236])))
	CM = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
	CN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[2])))
	CO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[237])))
	aj = Fn2584(m, c0+743808, CL, CM, CN, CO)
	a = m.M
	if aj == 0 {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	CP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = ai
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1 + 1
	if c1 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CR = m.G9
	CS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[238])))
	if CQ != CR {
		goto eI
	}
	CT = m.Env.PyDict_SetItem(m, c, nr, aj)
	a = m.M
	ns = CT
eJ:
	nt = 0
	if nt <= ns {
		goto eK
	}
	o = 1137
	l = n
	p = aj
	q = nt
	r = u
	s = c
	t = d
	goto d
eI:
	CU = m.Env.PyObject_SetItem(m, c, nr, aj)
	a = m.M
	ns = CU
	goto eJ
eK:
	nu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nu {
		goto bh
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nv
	if nv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		w = 1142
		x = 0
		y = d
		goto e
	}
	et = 0
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[235])))
	CX = m.G5
	CY = m.Env.PyDict_SetItem(m, ak, CW, CX)
	a = m.M
	if !(et <= CY) {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	c2 = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[239])))
	C0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[48])))
	C1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[2])))
	C2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[240])))
	al = Fn2584(m, c2+743824, CZ, C0, C1, C2)
	a = m.M
	if al == 0 {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	C3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = ak
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3 + 1
	if c3 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	C4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C5 = m.G9
	C6 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[241])))
	if C4 != C5 {
		goto eL
	}
	C7 = m.Env.PyDict_SetItem(m, c, nw, al)
	a = m.M
	nx = C7
eM:
	ny = 0
	if ny <= nx {
		goto eN
	}
	o = 1142
	l = n
	p = ny
	q = al
	r = u
	s = c
	t = d
	goto d
eL:
	C8 = m.Env.PyObject_SetItem(m, c, nw, al)
	a = m.M
	nx = C8
	goto eM
eN:
	nz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nz {
		goto bi
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nA
	if nA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bi:
	c4 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[242])))
	Da = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[48])))
	Db = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[2])))
	Dc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[243])))
	a4 = Fn2584(m, c4+743840, C9, Da, Db, Dc)
	a = m.M
	if a4 == 0 {
		w = 1147
		x = 0
		y = d
		goto e
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	De = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Df = m.G9
	Dg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[244])))
	if De != Df {
		goto eO
	}
	Dh = m.Env.PyDict_SetItem(m, c, nB, a4)
	a = m.M
	nC = Dh
eP:
	nD = 0
	if nD <= nC {
		goto eQ
	}
	o = 1147
	l = n
	p = nD
	q = a4
	r = u
	s = c
	t = d
	goto d
eO:
	Di = m.Env.PyObject_SetItem(m, c, nB, a4)
	a = m.M
	nC = Di
	goto eP
eQ:
	nE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nE {
		goto bj
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nF
	if nF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bj:
	c5 = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[245])))
	Dk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[48])))
	Dl = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[2])))
	Dm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[246])))
	am = Fn2584(m, c5+743856, Dj, Dk, Dl, Dm)
	a = m.M
	if am == 0 {
		w = 1174
		x = 0
		y = d
		goto e
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Do = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = eu
	nG = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nG {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = nG + 1
eR:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G9
	Dr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[247])))
	if Dp != Dq {
		goto eS
	}
	Ds = m.Env.PyDict_SetItem(m, c, nH, am)
	a = m.M
	nI = Ds
eT:
	nJ = 0
	if nJ <= nI {
		goto eU
	}
	o = 1174
	l = n
	p = nJ
	q = am
	r = u
	s = c
	t = d
	goto d
eS:
	Dt = m.Env.PyObject_SetItem(m, c, nH, am)
	a = m.M
	nI = Dt
	goto eT
eU:
	nK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nK {
		goto bk
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nL
	if nL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bk:
	c6 = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[248])))
	Dv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48])))
	Dw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
	Dx = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[249])))
	an = Fn2584(m, c6+743872, Du, Dv, Dw, Dx)
	a = m.M
	if an == 0 {
		w = 1177
		x = 0
		y = d
		goto e
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	Dz = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = ev
	nM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nM {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = nM + 1
eV:
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[250])))
	if DA != DB {
		goto eW
	}
	DD = m.Env.PyDict_SetItem(m, c, nN, an)
	a = m.M
	nO = DD
eX:
	nP = 0
	if nP <= nO {
		goto eY
	}
	o = 1177
	l = n
	p = nP
	q = an
	r = u
	s = c
	t = d
	goto d
eW:
	DE = m.Env.PyObject_SetItem(m, c, nN, an)
	a = m.M
	nO = DE
	goto eX
eY:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < nQ {
		goto bl
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = nR
	if nR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	c7 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[251])))
	DG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48])))
	DH = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[2])))
	DI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[252])))
	ao = Fn2584(m, c7+743888, DF, DG, DH, DI)
	a = m.M
	if ao == 0 {
		w = 1180
		x = 0
		y = d
		goto e
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	DK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ew
	nS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nS {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = nS + 1
eZ:
	DL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DM = m.G9
	DN = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[253])))
	if DL != DM {
		goto e0
	}
	DO = m.Env.PyDict_SetItem(m, c, nT, ao)
	a = m.M
	nU = DO
e1:
	nV = 0
	if nV <= nU {
		goto e2
	}
	o = 1180
	l = n
	p = nV
	q = ao
	r = u
	s = c
	t = d
	goto d
e0:
	DP = m.Env.PyObject_SetItem(m, c, nT, ao)
	a = m.M
	nU = DP
	goto e1
e2:
	nW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nW {
		goto bm
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nX
	if nX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		w = 1183
		x = 0
		y = d
		goto e
	}
	ex = 0
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[254])))
	DS = m.G5
	DT = m.Env.PyDict_SetItem(m, ap, DR, DS)
	a = m.M
	if !(ex <= DT) {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	c8 = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[255])))
	DV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
	DW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[2])))
	DX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[256])))
	aq = Fn2584(m, c8+743904, DU, DV, DW, DX)
	a = m.M
	if aq == 0 {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	DY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = ap
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9 + 1
	if c9 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G9
	D1 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[257])))
	if DZ != D0 {
		goto e3
	}
	D2 = m.Env.PyDict_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D2
e4:
	n0 = 0
	if n0 <= nZ {
		goto e5
	}
	o = 1183
	l = n
	p = aq
	q = n0
	r = u
	s = c
	t = d
	goto d
e3:
	D3 = m.Env.PyObject_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D3
	goto e4
e5:
	n1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n1 {
		goto bn
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n2
	if n2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	da = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[258])))
	D5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48])))
	D6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2])))
	D7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[259])))
	a5 = Fn2584(m, da+743920, D4, D5, D6, D7)
	a = m.M
	if a5 == 0 {
		w = 1193
		x = 0
		y = d
		goto e
	}
	D8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ea = m.G9
	Eb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[260])))
	if D9 != Ea {
		goto e6
	}
	Ec = m.Env.PyDict_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ec
e7:
	n5 = 0
	if n5 <= n4 {
		goto e8
	}
	o = 1193
	l = n
	p = a5
	q = n5
	r = u
	s = c
	t = d
	goto d
e6:
	Ed = m.Env.PyObject_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ed
	goto e7
e8:
	n6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < n6 {
		goto bo
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = n7
	if n7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bo:
	db = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[261])))
	Ef = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	Eg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[2])))
	Eh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[262])))
	a6 = Fn2584(m, db+743936, Ee, Ef, Eg, Eh)
	a = m.M
	if a6 == 0 {
		w = 1196
		x = 0
		y = d
		goto e
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ek = m.G9
	El = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[263])))
	if Ej != Ek {
		goto e9
	}
	Em = m.Env.PyDict_SetItem(m, c, n8, a6)
	a = m.M
	n9 = Em
fa:
	oa = 0
	if oa <= n9 {
		goto fb
	}
	o = 1196
	l = n
	p = a6
	q = oa
	r = u
	s = c
	t = d
	goto d
e9:
	En = m.Env.PyObject_SetItem(m, c, n8, a6)
	a = m.M
	n9 = En
	goto fa
fb:
	ob = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ob {
		goto bp
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oc
	if oc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	dc = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[264])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[48])))
	Eq = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[2])))
	Er = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[265])))
	a7 = Fn2584(m, dc+743952, Eo, Ep, Eq, Er)
	a = m.M
	if a7 == 0 {
		w = 1199
		x = 0
		y = d
		goto e
	}
	Es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eu = m.G9
	Ev = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[266])))
	if Et != Eu {
		goto fc
	}
	Ew = m.Env.PyDict_SetItem(m, c, od, a7)
	a = m.M
	oe = Ew
fd:
	of = 0
	if of <= oe {
		goto fe
	}
	o = 1199
	l = n
	p = a7
	q = of
	r = u
	s = c
	t = d
	goto d
fc:
	Ex = m.Env.PyObject_SetItem(m, c, od, a7)
	a = m.M
	oe = Ex
	goto fd
fe:
	og = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < og {
		goto bq
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oh
	if oh != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bq:
	dd = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[267])))
	Ez = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	EA = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[2])))
	EB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[268])))
	a8 = Fn2584(m, dd+743968, Ey, Ez, EA, EB)
	a = m.M
	if a8 == 0 {
		w = 1202
		x = 0
		y = d
		goto e
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EE = m.G9
	EF = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[269])))
	if ED != EE {
		goto ff
	}
	EG = m.Env.PyDict_SetItem(m, c, oi, a8)
	a = m.M
	oj = EG
fg:
	ok = 0
	if ok <= oj {
		goto fh
	}
	o = 1202
	l = n
	p = a8
	q = ok
	r = u
	s = c
	t = d
	goto d
ff:
	EH = m.Env.PyObject_SetItem(m, c, oi, a8)
	a = m.M
	oj = EH
	goto fg
fh:
	ol = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ol {
		goto br
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = om
	if om != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	de = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[270])))
	EJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48])))
	EK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	EL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[271])))
	a9 = Fn2584(m, de+743984, EI, EJ, EK, EL)
	a = m.M
	if a9 == 0 {
		w = 1206
		x = 0
		y = d
		goto e
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EO = m.G9
	EP = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[272])))
	if EN != EO {
		goto fi
	}
	EQ = m.Env.PyDict_SetItem(m, c, on, a9)
	a = m.M
	oo = EQ
fj:
	op = 0
	if op <= oo {
		goto fk
	}
	o = 1206
	l = n
	p = a9
	q = op
	r = u
	s = c
	t = d
	goto d
fi:
	ER = m.Env.PyObject_SetItem(m, c, on, a9)
	a = m.M
	oo = ER
	goto fj
fk:
	oq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oq {
		goto bs
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = or
	if or != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bs:
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[208])))
	ba = Fn2587(m, u, ET, n, c)
	a = m.M
	if ba == 0 {
		w = bQ
		x = 0
		y = d
		goto e
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Fn2590(m, d, ba)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < os {
		goto bt
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ot
	if ot != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	ou = 0
	ov = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[2])))
	EW = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[208])))
	EX = m.Env.PyDict_SetItem(m, EV, EW, ba)
	a = m.M
	if !(ou <= EX) {
		o = bQ
		l = n
		p = ba
		q = ou
		r = u
		s = c
		t = 0
		goto d
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ow {
		goto bu
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ox
	if ox != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto bv
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bv:
	oA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oA {
		goto bw
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oB
	if oB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	oC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oC {
		goto bx
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oD
	if oD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bx:
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[208])))
	bR = Fn2582(m, EZ)
	a = m.M
	if bR == 0 {
		e = 1
		f = 1212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bR
	ey = 0
	oE = 1212
	A = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if A == ey {
		bc = oE
		bd = bR
		be = ey
		goto i
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oF {
		goto by
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oG
	if oG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
by:
	oH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oH {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oH + 1
fl:
	B = Fn2588(m, A)
	a = m.M
	if B == 0 {
		pt = oE
		pu = A
		pv = ey
		pw = 0
		px = A
		goto C
	}
	oI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oI {
		goto bz
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oJ
	if oJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	K = Fn2589(m, B)
	a = m.M
	if K == 0 {
		E = 1212
		F = A
		G = B
		H = 0
		goto g
	}
	oK = 0
	df = 1212
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[24])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[48])))
	D = Fn2585(m, K, B, oM, oM, E0, oK)
	a = m.M
	if D == 0 {
		oN = 0
		o = df
		l = K
		p = oN
		q = oK
		r = A
		s = B
		t = oN
		goto d
	}
	if B == A {
		goto fm
	}
	oO = 0
	E1 = m.G1
	E2 = m.Env.PyDict_SetItemString(m, D, E1+89379, A)
	a = m.M
	if !(oO <= E2) {
		o = df
		l = K
		p = D
		q = oO
		r = A
		s = B
		t = 0
		goto d
	}
fm:
	oP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oP {
		goto bA
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oQ
	if oQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	ez = 0
	ar = m.Env.PyList_New(m, ez)
	a = m.M
	if ar == 0 {
		oR = 0
		o = df
		l = K
		p = D
		q = ez
		r = oR
		s = B
		t = oR
		goto d
	}
	dg = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[273])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[48])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[2])))
	E6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[274])))
	as = Fn2584(m, dg+744000, E3, E4, E5, E6)
	a = m.M
	if as == 0 {
		o = 1214
		l = K
		p = D
		q = ez
		r = ar
		s = B
		t = 0
		goto d
	}
	E7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	E8 = m.Env.PyList_Append(m, ar, as)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fa = m.G9
	Fb = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[241])))
	if E9 != Fa {
		goto fn
	}
	Fc = m.Env.PyDict_SetItem(m, D, oS, as)
	a = m.M
	oT = Fc
fo:
	oU = 0
	if oU <= oT {
		goto fp
	}
	o = 1214
	l = K
	p = D
	q = oU
	r = ar
	s = B
	t = as
	goto d
fn:
	Fd = m.Env.PyObject_SetItem(m, D, oS, as)
	a = m.M
	oT = Fd
	goto fo
fp:
	oV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oV {
		goto bB
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oW
	if oW != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bB:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[24])))
	bb = Fn2587(m, K, Ff, B, D)
	a = m.M
	if bb != 0 {
		goto ec
	}
	oX = df
	oY = K
	oZ = D
	o0 = ar
	o1 = B
	goto a0
ed:
	o7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o7 {
		goto bC
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = o8
	if o8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bC:
	o9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < o9 {
		goto bD
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pa
	if pa != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bD:
	pb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pb {
		goto bE
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pc
	if pc != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bE:
	pd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pd {
		goto bF
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pe
	if pe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bF:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto f
	}
	pf = 0
	pg = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[2])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[275])))
	Fm = m.Env.PyDict_SetItem(m, Fk, Fl, bS)
	a = m.M
	if pf <= Fm {
		goto cl
	}
	ph = 1
	pi = pf
	pj = bS
	goto ck
bK:
	Fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fu != 0 {
		goto h
	}
	Fv = m.G1
	Fw = m.G3
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+73174)
	a = m.M
	goto h
bM:
	pZ = 0
	goto bN
}
func Fn7807(m *base.Module, l0 int32) int32 {
	a := m.M
	var lq, b, lr, dO, ls, lt, lu, dP, dQ, cm, cR, dR, dS, dT, dU, dV int32
	var dW, cS, lv, lw, lx, ly, cT, dX, cU, dY, lz, dZ, cV, lA, d0, lB int32
	var d1, d2, d3, d4, d5, d6, d7, cW, O, bG, d8, d9, cX, lC, lD, a0 int32
	var cn, aM, lE, lF, ea, eb, lG, ec, ed, cY, bH, lH, lI, cZ, co, c0 int32
	var c1, cp, cq, c2, c3, cr, c4, lJ, lK, ee, ef, cs, lL, ct, eg, eh int32
	var lM, ei, ej, c5, cu, ek, lN, el, em, c6, c7, en, eo, ep, eq, er int32
	var c8, K, x, lO, lP, lQ, es, lR, et, lS, eu, lT, ev, lU, ew, lV int32
	var ex, lW, ey, lX, ez, lY, eA, lZ, eB, l1, eC, l2, eD, l3, eE, l4 int32
	var eF, l5, eG, l6, eH, bI, l7, eI, l8, eJ, l9, eK, ma, eL, mb, mc int32
	var eM, bJ, eN, eO, eP, eQ, md, me, c9, mf, mg, mh, eR, eS, eT, eU int32
	var eV, eW, eX, mi, mj, eY, mk, bK, bL, eZ, e0, e1, e2, e3, ml, e4 int32
	var mm, mn, mo, da, mp, e5, mq, mr, ms, db, mt, mu, mv, mw, dc, mx int32
	var my, e6, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, dd, a1, de, e7, mO, mP, mQ, e8, e9, fa, mR, bM, mS, aN, fb int32
	var mT, fc, a2, fd, mU, mV, mW, fe, ff, fg, fh, df, mX, mY, mZ, ag int32
	var fi, fj, cv, fk, a3, fl, m0, m1, m2, fm, fn, a4, fo, m3, m4, m5 int32
	var fp, fq, fr, fs, dg, m6, m7, m8, ah, ft, fu, cw, fv, a5, fw, m9 int32
	var na, nb, fx, fy, a6, fz, nc, nd, ne, fA, fB, fC, fD, cx, nf, ng int32
	var nh, ni, T, dh, fE, fF, a7, fG, a8, fH, nj, nk, nl, fI, fJ, a9 int32
	var fK, nm, nn, no, fL, fM, ba, fN, np, nq, nr, fO, fP, fQ, fR, fS int32
	var ns, di, nt, aO, fT, nu, fU, bb, fV, nv, nw, nx, fW, fX, fY, fZ int32
	var au, ny, nz, nA, nB, nC, nD, nE, nF, f0, nG, bc, aH, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, dj, f1, bd, nP, nQ, nR, f2, f3, f4, f5, f6 int32
	var f7, nS, cy, nT, aP, f8, nU, nV, be, f9, ga, nW, nX, nY, gb, gc int32
	var gd, ge, cz, nZ, n0, n1, n2, U, dk, gf, gg, bf, gh, bg, gi, n3 int32
	var n4, n5, gj, gk, bh, gl, n6, n7, n8, gm, gn, bi, gp, n9, oa, ob int32
	var gq, gr, gs, gt, dl, oc, od, oe, ai, gu, gv, cA, gw, bj, gx, of int32
	var og, oh, gy, gz, bk, gA, oi, oj, ok, gB, gC, gD, gE, gF, ol, dm int32
	var om, aQ, gG, on, gH, bl, gI, oo, op, oq, gJ, gK, gL, gM, gN, or int32
	var aj, gO, gP, cB, gQ, bm, gR, os, ot, ou, gS, gT, bn, gU, ov, ow int32
	var ox, gV, gW, gX, gY, gZ, oy, Z, oz, aR, g0, oA, g1, bo, g2, oB int32
	var oC, oD, g3, g4, g5, g6, bN, oE, oF, oG, oH, z, bO, g7, g8, g9 int32
	var ha, ak, hb, bp, hc, oI, oJ, oK, hd, he, bq, hf, oL, oM, oN, hg int32
	var hh, br, hi, oO, oP, oQ, hj, hk, bs, hl, oR, oS, oT, hm, hn, bt int32
	var ho, oU, oV, oW, hp, hq, hr, hs, ht, oX, oY, al, oZ, o0, o1, o2 int32
	var hu, hv, hw, hx, hy, o3, o4, am, o5, o6, o7, o8, hz, hA, hB, hC int32
	var hD, cC, o9, pa, pb, pc, V, dn, hE, hF, bu, hG, bv, hH, pd, pe int32
	var pf, hI, hJ, bw, hK, pg, ph, pi, hL, hM, bx, hN, pj, pk, pl, hO int32
	var hP, hQ, hR, cD, pm, pn, po, pp, W, do, hS, hT, by, hU, bz, hV int32
	var pq, pr, ps, hW, hX, bA, hY, pt, pu, pv, hZ, h0, bB, h1, pw, px int32
	var py, h2, h3, h4, h5, h6, dp, pz, pA, pB, pC, dq, pD, pE, pF, pG int32
	var h7, v, bP, pH, pI, pJ, h8, pK, pL, pM, h9, pN, pO, pP, ia, pQ int32
	var pR, pS, dr, pT, pU, pV, pW, pX, ib, ic, id, pY, ds, cE, ie, aI int32
	var dt, ig, pZ, p0, p1, ih, ii, p2, p3, aS, p4, p5, bC, bD, ij, ik int32
	var il, im, E, in, io, ip, iq, cF, u, ir, is, it, w, iu, iv, p6 int32
	var s, p7, p8, iw, ix, X, cG, iy, p9, qa, qb, iz, qc, qd, qe, iA int32
	var qf, qg, qh, bQ, du, qi, qj, qk, ql, av, qm, bR, qn, qo, qp, iB int32
	var qq, qr, iC, iD, iE, cH, aa, iF, qs, qt, qu, iG, qv, qw, qx, bS int32
	var dv, qy, qz, qA, qB, aw, qC, bT, qD, qE, qF, iH, qG, qH, iI, iJ int32
	var iK, qI, qJ, aT, qK, iL, qL, qM, qN, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, aU, qO, qP, bU, bE, iV, iW, iX, iY, qQ, qR, qS, iZ, i0 int32
	var ab, i1, dw, i2, qT, qU, qV, i3, i4, qW, qX, qY, cI, bV, qZ, q0 int32
	var q1, q2, aJ, q3, bW, i5, i6, q4, q5, q6, i7, i8, Y, i9, cJ, ja int32
	var q7, q8, q9, jb, jc, ra, rb, rc, jd, je, rd, re, rf, cK, bX, rg int32
	var rh, ri, rj, aK, rk, bY, jf, jg, rl, rm, rn, jh, ji, ac, jj, dx int32
	var jk, ro, rp, rq, jl, jm, rr, rs, rt, cL, bZ, ru, rv, rw, rx, aL int32
	var ry, b0, jn, jo, rz, rA, rB, jp, jq, jr, cM, rC, js, rD, rE, t int32
	var ad, jt, dy, ju, rF, rG, rH, jv, jw, rI, rJ, rK, dz, b1, rL, rM int32
	var rN, rO, ax, rP, b2, rQ, rR, rS, jx, rT, rU, jy, jz, jA, jB, L int32
	var jC, b3, jD, rV, rW, rX, jE, jF, rY, rZ, r0, jG, jH, r1, r2, r3 int32
	var jI, jJ, r4, r5, r6, dA, b4, r7, r8, r9, sa, ay, sb, b5, sc, sd int32
	var se, jK, sf, sg, jL, jM, jN, jO, jP, sh, si, sj, aV, sk, jQ, jR int32
	var sl, sm, sn, jS, jT, jU, jV, dB, dC, so, jW, sp, f, ae, jX, dD int32
	var jY, sq, sr, ss, jZ, j0, st, su, sv, dE, b6, sw, sx, sy, sz, az int32
	var sA, b7, sB, sC, sD, j1, sE, sF, j2, j3, j4, j5, aA, j6, j7, j8 int32
	var sG, sH, sI, cN, b8, sJ, sK, sL, sM, aB, sN, b9, sO, sP, sQ, j9 int32
	var sR, sS, ka, kb, kc, kd, aC, ke, kf, kg, sT, sU, sV, dF, ca, sW int32
	var sX, sY, sZ, aD, s0, cb, s1, s2, s3, kh, s4, s5, ki, kj, kk, kl int32
	var af, km, dG, kn, s6, s7, s8, ko, kp, s9, ta, tb, cO, cc, tc, td int32
	var te, tf, aE, tg, cd, th, ti, tj, kq, tk, tl, kr, ks, kt, ku, F int32
	var dH, aF, tm, tn, to, tp, y, kv, kw, tq, tr, ts, kx, ky, tt, tu int32
	var tv, kz, kA, tw, tx, ty, kB, kC, tz, tA, tB, kD, kE, tC, tD, tE int32
	var kF, kG, tF, tG, tH, kH, ce, tI, tJ, tK, tL, an, tM, kI, kJ, kK int32
	var kL, kM, kN, tN, tO, tP, kO, tQ, tR, kP, kQ, kR, kS, kT, tS, tT int32
	var tU, aW, tV, kU, kV, tW, tX, tY, kW, kX, kY, kZ, bF, k0, k1, tZ int32
	var t0, t1, k2, k3, g, h, i, j, ao, ap, aq, k4, k5, k6, q, r int32
	var ar, as, at, k7, N, P, Q, R, S, k8, k9, dI, k, l, n, o int32
	var p, la, lb, cf, cg, ch, ci, G, H, I, J, lc, ld, cj, ck, cl int32
	var A, B, C, D, le, lf, aX, aY, aZ, cP, lg, lh, li, t2, t3, t4 int32
	var dJ, dK, lj, lk, c, d, e, t5, ll, t6, t7, dL, lm, cQ, t8, ln int32
	var lo, t9, ua, ub, uc, aG, ud, ue, lp, dM, dN int32
	var uf, ug int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lz, qm, qC, qK, q3, rk, ry, rP, sb, sk, sA, sN, s0, tg, tM, tV
	lq = m.G0
	b = lq - 256
	m.G0 = b
	lr = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[276])))
	if dO == 0 {
		goto bh
	}
	if dO != l0 {
		goto bi
	}
	dM = 0
	dN = b
C:
	m.G0 = dN + 256
	return dM
bh:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP + 1
bj:
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[276]))) = l0
	cm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[277]))) = cm
	cR = 0
	if cm != 0 {
		goto bk
	}
	c = b
	d = cR
	e = 1
a:
	t5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[276])))
	if ll == 0 {
		goto bl
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[277])))
	if d^1|base.B2i32(t7 == 0) != 0 {
		cQ = ll
		goto bm
	}
	dL = m.G1
	Fn7830(m, dL+56655, e, dL+2662)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[276])))
	if lm == 0 {
		aG = c
		goto k
	}
	cQ = lm
bm:
	t8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[276]))) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ln {
		aG = c
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lo
	if lo != 0 {
		aG = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aG = c
k:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[276])))
	if ue != 0 {
		goto bn
	}
	lp = -1
bo:
	dM = lp
	dN = aG
	goto C
bi:
	ls = m.G1
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	m.Env.PyErr_SetString(m, lu, ls+105366)
	a = m.M
	dM = -1
	dN = b
	goto C
bk:
	dR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dR + 1
bp:
	dS = m.G1
	dT = m.Env.PyImport_AddModuleRef(m, dS+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[278]))) = dT
	if dT == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dU = m.G1
	dV = m.Env.PyImport_AddModuleRef(m, dU+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[279]))) = dV
	if dV == 0 {
		c = b
		d = cR
		e = 1
		goto a
	}
	dW = 0
	cS = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[276])))
	lw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[278])))
	lx = m.Env.PyObject_SetAttrString(m, lv, cS+89047, lw)
	a = m.M
	if !(dW <= lx) {
		c = b
		d = dW
		e = 1
		goto a
	}
	ly = m.G7
	cT = *(*int32)(unsafe.Add(a, uint32(ly)))
	if cT&-65536 == 51314688 {
		goto bq
	}
	dX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cT)>>(uint(dX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + 56660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 58501
	dY = b + 48
	lz = m.Env.PyOS_snprintf(m, dY, int32(200), cU+80033, b+dX)
	a = m.M
	dZ = 1
	cV = 0
	lA = m.Env.PyErr_WarnEx(m, cV, dY, dZ)
	a = m.M
	if lA < cV {
		c = b
		d = cV
		e = dZ
		goto a
	}
bq:
	d0 = 0
	lB = m.G1
	d1 = m.Env.PyTuple_New(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[280]))) = d1
	if d1 == 0 {
		c = b
		d = d0
		e = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyBytes_FromStringAndSize(m, d3+107899, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[281]))) = d4
	if d4 == 0 {
		c = b
		d = d2
		e = 1
		goto a
	}
	d5 = 0
	d6 = m.G1
	d7 = m.Env.PyUnicode_FromStringAndSize(m, d6+107899, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[282]))) = d7
	if d7 == 0 {
		c = b
		d = d5
		e = 1
		goto a
	}
	cW = 0
	O = m.Env.PyBytes_FromStringAndSize(m, cW, int32(5345))
	a = m.M
	if O == cW {
		c = b
		d = cW
		e = 1
		goto a
	}
	bG = O + 16
	d8 = 0
	d9 = d8
	cX = d8
br:
	lC = m.G1
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC+443840+cX))))
	a0 = d9
	cn = lD | 65280
	aM = cX + 1
bs:
	if cn&1 == 0 {
		goto bt
	}
	lE = m.G1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE+443840+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bG+a0))) = uint8(lF)
	ea = 1
	cp = a0 + ea
	cq = aM + ea
bu:
	if 5345 <= uint32(cp) {
		goto bv
	}
	if cn&512 == 0 {
		d9 = cp
		cX = cq
		goto br
	}
	a0 = cp
	cn = int32(uint32(cn) >> 1)
	aM = cq
	goto bs
bv:
	if cq != 3621 {
		goto bw
	}
	c2 = 0
	c3 = c2
	cr = c2
	c4 = c2
bx:
	lJ = m.G1
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+442480+cr))))
	ee = lK & 127
	ef = 0
	cs = m.Env.PyUnicode_DecodeUTF8(m, bG+c3, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	if cs == ef {
		ct = cs
		goto D
	}
	if uint32(c4) < 55 {
		ct = cs
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ct = lL
D:
	if ct != 0 {
		goto by
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	c = b
	d = 0
	e = 1
	goto a
bt:
	eb = aM + 2
	lG = m.G1
	ec = lG + 443840 + aM
	ed = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	cY = ed & 255
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ec+1))))
	if ed <= -1 {
		goto bz
	}
	cZ = eb
	co = bH
	c0 = cY
F:
	c1 = co + 3
	if c1 == 0 {
		goto bA
	}
	base.MemoryCopy(m, bG+a0, bG+(a0-(c0+co))+-3, c1)
bA:
	cp = c1 + a0
	cq = cZ
	goto bu
bz:
	if !(base.I32_extend8_s(bH) < 0) {
		cZ = eb
		co = bH & 31
		c0 = bH<<2&384 + cY
		goto F
	}
	lH = m.G1
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH+443840+aM+2))))
	cZ = aM + 3
	co = lI
	c0 = bH<<7&16256 + cY
	goto F
bw:
	t2 = m.G1
	t3 = m.G6
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	m.Env.PyErr_SetString(m, t4, t2+78537)
	a = m.M
	dJ = 1
	dK = 0
	lj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lj {
		c = b
		d = dK
		e = dJ
		goto a
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lk
	if lk != 0 {
		c = b
		d = dK
		e = dJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = dK
	e = dJ
	goto a
bB:
	c5 = ei
	cu = -64
bC:
	ek = m.G1
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(ek+443776+cu+64))))
	el = lN & 511
	em = m.Env.PyBytes_FromStringAndSize(m, bG+c5, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek+981204+cu+1676))) = em
	if em != 0 {
		goto bD
	}
	c6 = 1
	c7 = 0
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		c = b
		d = c7
		e = c6
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		c = b
		d = c7
		e = c6
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = b
	d = c7
	e = c6
	goto a
by:
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(lM+981204+cr+328))) = ct
	ei = c3 + ee
	ej = c4 + 1
	if ej != 321 {
		c3 = ei
		cr = cr + 4
		c4 = ej
		goto bx
	}
	goto bB
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto G
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	c8 = 328
bF:
	K = 1
	x = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO+981204+c8)))
	lQ = m.Env.PyObject_Hash(m, lP)
	a = m.M
	if lQ == -1 {
		c = b
		d = x
		e = K
		goto a
	}
	es = c8 + 4
	if es != 1676 {
		c8 = es
		goto bF
	}
	lR = m.G1
	et = m.Env.PyFloat_FromDouble(m, float64(0.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[283]))) = et
	if et == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lS = m.G1
	eu = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[284]))) = eu
	if eu == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lT = m.G1
	ev = m.Env.PyFloat_FromDouble(m, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[285]))) = ev
	if ev == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lU = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(2.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[286]))) = ew
	if ew == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lV = m.G1
	ex = m.Env.PyFloat_FromDouble(m, float64(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[287]))) = ex
	if ex == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lW = m.G1
	ey = m.Env.PyFloat_FromDouble(m, float64(7.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[288]))) = ey
	if ey == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lX = m.G1
	ez = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[289]))) = ez
	if ez == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lY = m.G1
	eA = m.Env.PyFloat_FromDouble(m, float64(0.05))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[290]))) = eA
	if eA == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	lZ = m.G1
	eB = m.Env.PyFloat_FromDouble(m, float64(0.25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[291]))) = eB
	if eB == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l1 = m.G1
	eC = m.Env.PyFloat_FromDouble(m, float64(0.75))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[292]))) = eC
	if eC == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l2 = m.G1
	eD = m.Env.PyFloat_FromDouble(m, float64(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[293]))) = eD
	if eD == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l3 = m.G1
	eE = m.Env.PyFloat_FromDouble(m, float64(0.005))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[294]))) = eE
	if eE == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l4 = m.G1
	eF = m.Env.PyFloat_FromDouble(m, float64(0.025))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[295]))) = eF
	if eF == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l5 = m.G1
	eG = m.Env.PyFloat_FromDouble(m, float64(0.075))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[296]))) = eG
	if eG == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	l6 = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[297]))) = eH
	if eH == 0 {
		c = b
		d = x
		e = K
		goto a
	}
	bI = 1
	l7 = m.G1
	eI = m.Env.PyLong_FromLong(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[298]))) = eI
	if eI == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l8 = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[299]))) = eJ
	if eJ == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	l9 = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[300]))) = eK
	if eK == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	ma = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[301]))) = eL
	if eL == 0 {
		c = b
		d = x
		e = bI
		goto a
	}
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb != 0 {
		goto e
	}
	mc = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	eM = 1
	bJ = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bJ == 0 {
		goto bG
	}
	eN = m.G1
	eO = Fn7808(m, 0, eN+836000, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[302]))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eP {
		c9 = eO
		goto bH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ
	if eQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[302])))
	c9 = me
bH:
	if c9 != 0 {
		eR = c9
		goto H
	}
bG:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bJ
	}
	c = b
	d = eM
	e = 1
	goto a
bD:
	ep = cu + 4
	if ep != 0 {
		c5 = c5 + el
		cu = ep
		goto bC
	}
	goto bE
e:
	li = 1
	c = b
	d = li
	e = li
	goto a
H:
	eS = m.G1
	eT = 0
	eU = Fn7808(m, eR, eS+836088, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[303]))) = eU
	if eU == eT {
		goto bK
	}
	eV = m.G1
	eW = 0
	eX = Fn7808(m, eW, eV+836108, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[304]))) = eX
	if eX != 0 {
		goto bL
	}
bK:
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi != 0 {
		goto e
	}
bL:
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj != 0 {
		goto e
	}
	eY = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eY == 0 {
		goto m
	}
	mk = m.G1
	bK = m.Env.PyUnicode_FromStringAndSize(m, mk+95848, int32(9))
	a = m.M
	if bK == 0 {
		goto m
	}
	bL = m.Env.PyObject_GetItem(m, eY, bK)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if bL == 0 {
		goto m
	}
	e1 = m.Env.PyObject_IsTrue(m, bL)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto J
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	if e1 == -1 {
		goto m
	}
	ml = m.G1
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[305]))) = e1
bM:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo != 0 {
		goto e
	}
	da = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[302])))
	e5 = Fn7808(m, mp, da+836688, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[306]))) = e5
	if e5 != 0 {
		goto bN
	}
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq != 0 {
		goto e
	}
bN:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[307])))
	if ms == 0 {
		goto bO
	}
	db = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[276])))
	mu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[308])))
	mv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[309])))
	mw = m.Env.PyObject_SetAttr(m, mt, mu, mv)
	a = m.M
	if mw < 0 {
		goto e
	}
bO:
	dc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dc == 0 {
		goto e
	}
	mx = m.G1
	my = m.Env.PyDict_GetItemString(m, dc, mx+56660)
	a = m.M
	if my != 0 {
		goto bP
	}
	e6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[276])))
	mA = m.Env.PyDict_SetItemString(m, dc, e6+56660, mz)
	a = m.M
	if mA < 0 {
		goto e
	}
bP:
	mB = Fn7809(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn7810(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn7811(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn7812(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn7813(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn7814(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = Fn7815(m)
	a = m.M
	if mH < 0 {
		goto e
	}
	mI = Fn7816(m)
	a = m.M
	if mI < 0 {
		goto e
	}
	mJ = Fn7817(m)
	a = m.M
	if mJ < 0 {
		goto e
	}
	mK = Fn7818(m)
	a = m.M
	if mK < 0 {
		goto e
	}
	mL = Fn7819(m)
	a = m.M
	if mL < 0 {
		goto e
	}
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[310])))
	dd = 0
	a1 = Fn7820(m, mN, dd, dd)
	a = m.M
	if a1 == dd {
		goto e
	}
	de = 0
	e7 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[277])))
	mP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[310])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, a1)
	a = m.M
	if de <= mQ {
		goto bQ
	}
	ar = a1
	as = 1
	at = de
j:
	k7 = 0
	N = ar
	P = as
	Q = k7
	R = at
	S = k7
h:
	k8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k8 {
		goto K
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k9
	if k9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dI = 0
	if Q == dI {
		cf = P
		cg = R
		ch = S
		ci = dI
		goto n
	}
	k = P
	l = Q
	n = R
	o = S
	p = dI
c:
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < la {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lb
	if lb != 0 {
		cf = k
		cg = n
		ch = o
		ci = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cf = k
	cg = n
	ch = o
	ci = p
n:
	if ch == 0 {
		cj = cf
		ck = cg
		cl = ci
		goto o
	}
	G = cf
	H = cg
	I = ch
	J = ci
g:
	lc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lc {
		cj = G
		ck = H
		cl = J
		goto o
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ld
	if ld != 0 {
		cj = G
		ck = H
		cl = J
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cj = G
	ck = H
	cl = J
o:
	if ck == 0 {
		aX = b
		aY = cj
		aZ = cl
		goto p
	}
	A = b
	B = cj
	C = ck
	D = cl
f:
	le = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < le {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lf
	if lf != 0 {
		aX = A
		aY = B
		aZ = D
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aX = A
	aY = B
	aZ = D
p:
	cP = 1
	if aZ == 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lg {
		c = aX
		d = cP
		e = aY
		goto a
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lh
	if lh != 0 {
		c = aX
		d = cP
		e = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aX
	d = cP
	e = aY
	goto a
bJ:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[302])))
	eR = mh
	goto H
m:
	e4 = 1
	mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[305]))) = e4
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto bM
	}
	c = b
	d = e4
	e = 1
	goto a
bQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto L
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fa = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	bM = 1
	mS = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[312])))
	aN = Fn7820(m, mS, b+48, bM)
	a = m.M
	if aN == 0 {
		c = b
		d = bM
		e = 2
		goto a
	}
	fb = 2
	mT = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[311])))
	a2 = Fn7821(m, aN, fc)
	a = m.M
	if a2 == 0 {
		ar = aN
		as = fb
		at = de
		goto j
	}
	fd = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[277])))
	mW = m.Env.PyDict_SetItem(m, mV, fc, a2)
	a = m.M
	if mW < fd {
		g = aN
		h = fb
		i = a2
		j = fd
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fe {
		goto M
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ff
	if ff != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto N
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	df = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[315])))
	ag = Fn7820(m, mZ, b+48, 2)
	a = m.M
	if ag != 0 {
		goto bR
	}
	c = b
	d = bM
	e = 3
	goto a
d:
	ar = q
	as = r
	at = 0
	goto j
O:
	ar = k5
	as = 26
	at = k6
	goto j
i:
	k4 = 0
	k = ao
	l = ap
	n = k4
	o = aq
	p = k4
	goto c
b:
	N = g
	P = h
	Q = i
	R = j
	S = 0
	goto h
bR:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[314])))
	cv = 3
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[313])))
	a3 = Fn7821(m, ag, fk)
	a = m.M
	if a3 == 0 {
		q = ag
		r = cv
		goto d
	}
	fl = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[277])))
	m2 = m.Env.PyDict_SetItem(m, m1, fk, a3)
	a = m.M
	if m2 < fl {
		g = ag
		h = cv
		i = a3
		j = fl
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn7821(m, ag, fj)
	a = m.M
	if a4 == 0 {
		q = ag
		r = cv
		goto d
	}
	fo = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[277])))
	m5 = m.Env.PyDict_SetItem(m, m4, fj, a4)
	a = m.M
	if m5 < fo {
		g = ag
		h = cv
		i = a4
		j = fo
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fp {
		goto Q
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fq
	if fq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	fr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[318])))
	ah = Fn7820(m, m8, b+48, 2)
	a = m.M
	if ah == 0 {
		c = b
		d = bM
		e = 4
		goto a
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[317])))
	cw = 4
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[316])))
	a5 = Fn7821(m, ah, fv)
	a = m.M
	if a5 == 0 {
		q = ah
		r = cw
		goto d
	}
	fw = 0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[277])))
	nb = m.Env.PyDict_SetItem(m, na, fv, a5)
	a = m.M
	if nb < fw {
		g = ah
		h = cw
		i = a5
		j = fw
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	a6 = Fn7821(m, ah, fu)
	a = m.M
	if a6 == 0 {
		q = ah
		r = cw
		goto d
	}
	fz = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[277])))
	ne = m.Env.PyDict_SetItem(m, nd, fu, a6)
	a = m.M
	if ne < fz {
		g = ah
		h = cw
		i = a6
		j = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	cx = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[322])))
	T = Fn7820(m, ni, b+48, 3)
	a = m.M
	if T == 0 {
		c = b
		d = bM
		e = 5
		goto a
	}
	dh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[321])))
	fF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[320])))
	a7 = 5
	fG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[319])))
	a8 = Fn7821(m, T, fG)
	a = m.M
	if a8 == 0 {
		q = T
		r = a7
		goto d
	}
	fH = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[277])))
	nl = m.Env.PyDict_SetItem(m, nk, fG, a8)
	a = m.M
	if nl < fH {
		g = T
		h = a7
		i = a8
		j = fH
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	a9 = Fn7821(m, T, fF)
	a = m.M
	if a9 == 0 {
		q = T
		r = a7
		goto d
	}
	fK = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[277])))
	no = m.Env.PyDict_SetItem(m, nn, fF, a9)
	a = m.M
	if no < fK {
		g = T
		h = a7
		i = a9
		j = fK
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto W
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	ba = Fn7821(m, T, fE)
	a = m.M
	if ba == 0 {
		q = T
		r = a7
		goto d
	}
	fN = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[277])))
	nr = m.Env.PyDict_SetItem(m, nq, fE, ba)
	a = m.M
	if nr < fN {
		g = T
		h = a7
		i = ba
		j = fN
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fO {
		goto X
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fP
	if fP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fS = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	di = 1
	nt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[324])))
	aO = Fn7820(m, nt, b+48, di)
	a = m.M
	if aO == 0 {
		c = b
		d = di
		e = 7
		goto a
	}
	fT = 7
	nu = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[323])))
	bb = Fn7821(m, aO, fU)
	a = m.M
	if bb == 0 {
		q = aO
		r = fT
		goto d
	}
	fV = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[277])))
	nx = m.Env.PyDict_SetItem(m, nw, fU, bb)
	a = m.M
	if nx < fV {
		g = aO
		h = fT
		i = bb
		j = fV
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto Z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	au = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nF
	f0 = 8
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[333])))
	bc = Fn7820(m, nG, b+48, f0)
	a = m.M
	if bc == 0 {
		c = b
		d = di
		e = f0
		goto a
	}
	aH = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	dj = 0
bS:
	f1 = *(*int32)(unsafe.Add(a, uint32(b+48+dj)))
	bd = Fn7821(m, bc, f1)
	a = m.M
	if bd == 0 {
		goto ab
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[277])))
	nR = m.Env.PyDict_SetItem(m, nQ, f1, bd)
	a = m.M
	if nR < 0 {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		goto ac
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	f4 = dj + 4
	if f4 != 32 {
		dj = f4
		goto bS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f5 {
		goto ad
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f6
	if f6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	f7 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	cy = 1
	nT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[335])))
	aP = Fn7820(m, nT, b+48, cy)
	a = m.M
	if aP != 0 {
		goto bT
	}
	c = b
	d = cy
	e = 18
	goto a
ae:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hx {
		goto af
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hy
	if hy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if hw != 0 {
		goto bU
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[327])))
	am = Fn7822(m, o4)
	a = m.M
	if am == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	o5 = m.G26
	if am == o5 {
		goto ag
	}
	o6 = m.G14
	if am == o6 {
		goto ag
	}
	o7 = m.G5
	if am != o7 {
		goto bV
	}
ag:
	o8 = m.G26
	hB = base.B2i32(am == o8)
bW:
	hC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hC {
		goto ah
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hD
	if hD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if hB == 0 {
		goto bX
	}
bU:
	cC = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[339])))
	V = Fn7820(m, pc, b+48, 3)
	a = m.M
	if V != 0 {
		goto bY
	}
	c = b
	d = Z
	e = 27
	goto a
ab:
	g = bc
	h = 8
	i = bd
	j = 0
	goto b
bT:
	f8 = 18
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[334])))
	be = Fn7821(m, aP, nV)
	a = m.M
	if be == 0 {
		q = aP
		r = f8
		goto d
	}
	f9 = 0
	ga = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[277])))
	nX = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[340])))
	nY = m.Env.PyDict_SetItem(m, nW, nX, be)
	a = m.M
	if nY < f9 {
		g = aP
		h = f8
		i = be
		j = f9
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	cz = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[335])))
	U = Fn7820(m, n2, b+48, 3)
	a = m.M
	if U == 0 {
		c = b
		d = cy
		e = 19
		goto a
	}
	dk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[343])))
	gg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[342])))
	bf = 19
	gh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[341])))
	bg = Fn7821(m, U, gh)
	a = m.M
	if bg == 0 {
		q = U
		r = bf
		goto d
	}
	gi = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[277])))
	n5 = m.Env.PyDict_SetItem(m, n4, gh, bg)
	a = m.M
	if n5 < gi {
		g = U
		h = bf
		i = bg
		j = gi
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ak:
	bh = Fn7821(m, U, gg)
	a = m.M
	if bh == 0 {
		q = U
		r = bf
		goto d
	}
	gl = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[277])))
	n8 = m.Env.PyDict_SetItem(m, n7, gg, bh)
	a = m.M
	if n8 < gl {
		g = U
		h = bf
		i = bh
		j = gl
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		goto al
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	if gn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	bi = Fn7821(m, U, gf)
	a = m.M
	if bi == 0 {
		q = U
		r = bf
		goto d
	}
	gp = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[277])))
	ob = m.Env.PyDict_SetItem(m, oa, gf, bi)
	a = m.M
	if ob < gp {
		g = U
		h = bf
		i = bi
		j = gp
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	gs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gs {
		goto an
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gt
	if gt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	dl = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[346])))
	ai = Fn7820(m, oe, b+48, 2)
	a = m.M
	if ai == 0 {
		c = b
		d = cy
		e = 20
		goto a
	}
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[345])))
	cA = 20
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[344])))
	bj = Fn7821(m, ai, gw)
	a = m.M
	if bj == 0 {
		q = ai
		r = cA
		goto d
	}
	gx = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[277])))
	oh = m.Env.PyDict_SetItem(m, og, gw, bj)
	a = m.M
	if oh < gx {
		g = ai
		h = cA
		i = bj
		j = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gy {
		goto ao
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gz
	if gz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ao:
	bk = Fn7821(m, ai, gv)
	a = m.M
	if bk == 0 {
		q = ai
		r = cA
		goto d
	}
	gA = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[277])))
	ok = m.Env.PyDict_SetItem(m, oj, gv, bk)
	a = m.M
	if ok < gA {
		g = ai
		h = cA
		i = bk
		j = gA
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto ap
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ap:
	gD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gD {
		goto aq
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE
	if gE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	gF = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	dm = 1
	om = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[348])))
	aQ = Fn7820(m, om, b+48, dm)
	a = m.M
	if aQ == 0 {
		c = b
		d = dm
		e = 21
		goto a
	}
	gG = 21
	on = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[347])))
	bl = Fn7821(m, aQ, gH)
	a = m.M
	if bl == 0 {
		q = aQ
		r = gG
		goto d
	}
	gI = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[277])))
	oq = m.Env.PyDict_SetItem(m, op, gH, bl)
	a = m.M
	if oq < gI {
		g = aQ
		h = gG
		i = bl
		j = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	gN = m.G1
	uf = *(*int64)(unsafe.Add(a, uint32(gN)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uf
	or = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[350])))
	aj = Fn7820(m, or, b+48, 2)
	a = m.M
	if aj == 0 {
		c = b
		d = dm
		e = 22
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[351])))
	cB = 22
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[349])))
	bm = Fn7821(m, aj, gQ)
	a = m.M
	if bm == 0 {
		q = aj
		r = cB
		goto d
	}
	gR = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[277])))
	ou = m.Env.PyDict_SetItem(m, ot, gQ, bm)
	a = m.M
	if ou < gR {
		g = aj
		h = cB
		i = bm
		j = gR
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
at:
	bn = Fn7821(m, aj, gP)
	a = m.M
	if bn == 0 {
		q = aj
		r = cB
		goto d
	}
	gU = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[277])))
	ox = m.Env.PyDict_SetItem(m, ow, gP, bn)
	a = m.M
	if ox < gU {
		g = aj
		h = cB
		i = bn
		j = gU
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
au:
	gX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gX {
		goto av
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY
	if gY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
av:
	gZ = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oy
	Z = 1
	oz = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[353])))
	aR = Fn7820(m, oz, b+48, Z)
	a = m.M
	if aR == 0 {
		c = b
		d = Z
		e = 23
		goto a
	}
	g0 = 23
	oA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[352])))
	bo = Fn7821(m, aR, g1)
	a = m.M
	if bo == 0 {
		q = aR
		r = g0
		goto d
	}
	g2 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[277])))
	oD = m.Env.PyDict_SetItem(m, oC, g1, bo)
	a = m.M
	if oD < g2 {
		g = aR
		h = g0
		i = bo
		j = g2
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g5 {
		goto ax
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6
	if g6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	bN = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oG
	ug = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ug
	oH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[358])))
	z = Fn7820(m, oH, b+48, 5)
	a = m.M
	if z == 0 {
		c = b
		d = Z
		e = 24
		goto a
	}
	bO = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[359])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[357])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[356])))
	ha = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[355])))
	ak = 24
	hb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[354])))
	bp = Fn7821(m, z, hb)
	a = m.M
	if bp == 0 {
		q = z
		r = ak
		goto d
	}
	hc = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[277])))
	oK = m.Env.PyDict_SetItem(m, oJ, hb, bp)
	a = m.M
	if oK < hc {
		g = z
		h = ak
		i = bp
		j = hc
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = Fn7821(m, z, ha)
	a = m.M
	if bq == 0 {
		q = z
		r = ak
		goto d
	}
	hf = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[277])))
	oN = m.Env.PyDict_SetItem(m, oM, ha, bq)
	a = m.M
	if oN < hf {
		g = z
		h = ak
		i = bq
		j = hf
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hg {
		goto az
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hh
	if hh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	br = Fn7821(m, z, g9)
	a = m.M
	if br == 0 {
		q = z
		r = ak
		goto d
	}
	hi = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[277])))
	oQ = m.Env.PyDict_SetItem(m, oP, g9, br)
	a = m.M
	if oQ < hi {
		g = z
		h = ak
		i = br
		j = hi
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aA
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aA:
	bs = Fn7821(m, z, g8)
	a = m.M
	if bs == 0 {
		q = z
		r = ak
		goto d
	}
	hl = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[277])))
	oT = m.Env.PyDict_SetItem(m, oS, g8, bs)
	a = m.M
	if oT < hl {
		g = z
		h = ak
		i = bs
		j = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	bt = Fn7821(m, z, g7)
	a = m.M
	if bt == 0 {
		q = z
		r = ak
		goto d
	}
	ho = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[277])))
	oW = m.Env.PyDict_SetItem(m, oV, g7, bt)
	a = m.M
	if oW < ho {
		g = z
		h = ak
		i = bt
		j = ho
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto aC
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aC:
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	ht = 26
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[316])))
	al = Fn7822(m, oY)
	a = m.M
	if al == 0 {
		c = b
		d = Z
		e = ht
		goto a
	}
	oZ = m.G26
	if al == oZ {
		goto aE
	}
	o0 = m.G14
	if al == o0 {
		goto aE
	}
	o1 = m.G5
	if al != o1 {
		goto bZ
	}
aE:
	o2 = m.G26
	hw = base.B2i32(al == o2)
	goto ae
bZ:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hu <= hv {
		hw = hv
		goto ae
	}
	k5 = al
	k6 = hu
	goto O
l:
	dp = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[277])))
	pA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[360])))
	pB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[361])))
	pC = m.Env.PyDict_SetItem(m, pz, pA, pB)
	a = m.M
	if 0 <= pC {
		goto b0
	}
	c = b
	d = Z
	e = 39
	goto a
aF:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	goto l
bX:
	cD = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[362])))
	W = Fn7820(m, pp, b+48, 3)
	a = m.M
	if W != 0 {
		goto b1
	}
	c = b
	d = Z
	e = 33
	goto a
bV:
	hz = 0
	hA = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if hA < hz {
		k5 = am
		k6 = hz
		goto O
	}
	hB = hA
	goto bW
bY:
	dn = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[338])))
	hF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[337])))
	bu = 27
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[336])))
	bv = Fn7821(m, V, hG)
	a = m.M
	if bv == 0 {
		q = V
		r = bu
		goto d
	}
	hH = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[277])))
	pf = m.Env.PyDict_SetItem(m, pe, hG, bv)
	a = m.M
	if pf < hH {
		g = V
		h = bu
		i = bv
		j = hH
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	bw = Fn7821(m, V, hF)
	a = m.M
	if bw == 0 {
		q = V
		r = bu
		goto d
	}
	hK = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[277])))
	pi = m.Env.PyDict_SetItem(m, ph, hF, bw)
	a = m.M
	if pi < hK {
		g = V
		h = bu
		i = bw
		j = hK
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hL {
		goto aH
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hM
	if hM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aH:
	bx = Fn7821(m, V, hE)
	a = m.M
	if bx == 0 {
		q = V
		r = bu
		goto d
	}
	hN = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[277])))
	pl = m.Env.PyDict_SetItem(m, pk, hE, bx)
	a = m.M
	if pl < hN {
		g = V
		h = bu
		i = bx
		j = hN
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aI:
	hQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hQ {
		goto l
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hR
	if hR == 0 {
		h6 = V
		goto aF
	}
	goto l
b1:
	do = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[338])))
	hT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[337])))
	by = 33
	hU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[336])))
	bz = Fn7821(m, W, hU)
	a = m.M
	if bz == 0 {
		q = W
		r = by
		goto d
	}
	hV = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[277])))
	ps = m.Env.PyDict_SetItem(m, pr, hU, bz)
	a = m.M
	if ps < hV {
		g = W
		h = by
		i = bz
		j = hV
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	bA = Fn7821(m, W, hT)
	a = m.M
	if bA == 0 {
		q = W
		r = by
		goto d
	}
	hY = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[277])))
	pv = m.Env.PyDict_SetItem(m, pu, hT, bA)
	a = m.M
	if pv < hY {
		g = W
		h = by
		i = bA
		j = hY
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aK:
	bB = Fn7821(m, W, hS)
	a = m.M
	if bB == 0 {
		q = W
		r = by
		goto d
	}
	h1 = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[277])))
	py = m.Env.PyDict_SetItem(m, px, hS, bB)
	a = m.M
	if py < h1 {
		g = W
		h = by
		i = bB
		j = h1
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h2 {
		goto aL
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h3
	if h3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aL:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h4 {
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h5
	if h5 != 0 {
		goto l
	}
	h6 = W
	goto aF
b0:
	dq = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[277])))
	pE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[363])))
	pF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[364])))
	pG = m.Env.PyDict_SetItem(m, pD, pE, pF)
	a = m.M
	if !(0 <= pG) {
		c = b
		d = Z
		e = 55
		goto a
	}
	h7 = 0
	v = m.Env.PySet_New(m, h7)
	a = m.M
	if v == 0 {
		c = b
		d = Z
		e = 59
		goto a
	}
	bP = 59
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[365])))
	pJ = m.Env.PySet_Add(m, v, pI)
	a = m.M
	if pJ < 0 {
		ar = v
		as = bP
		at = h7
		goto j
	}
	h8 = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[366])))
	pM = m.Env.PySet_Add(m, v, pL)
	a = m.M
	if pM < h8 {
		ar = v
		as = bP
		at = h8
		goto j
	}
	h9 = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[367])))
	pP = m.Env.PySet_Add(m, v, pO)
	a = m.M
	if pP < h9 {
		ar = v
		as = bP
		at = h9
		goto j
	}
	ia = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[368])))
	pS = m.Env.PySet_Add(m, v, pR)
	a = m.M
	if pS < ia {
		ar = v
		as = bP
		at = ia
		goto j
	}
	dr = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[369])))
	pV = m.Env.PySet_Add(m, v, pU)
	a = m.M
	if pV < dr {
		ar = v
		as = bP
		at = dr
		goto j
	}
	pW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pX = m.G45
	if pW != pX {
		goto b2
	}
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if ib <= 1073741823 {
		goto b3
	}
	aI = v
q:
	dt = 0
	ig = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[277])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[370])))
	p1 = m.Env.PyDict_SetItem(m, pZ, p0, aI)
	a = m.M
	if dt <= p1 {
		goto b4
	}
	ao = 57
	ap = aI
	aq = dt
	goto i
aM:
	if 1073741823 < ds {
		aI = cE
		goto q
	}
	ie = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	if ie != 0 {
		aI = cE
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aI = cE
	goto q
b2:
	id = m.Env.PyFrozenSet_New(m, v)
	a = m.M
	if id != 0 {
		goto b5
	}
	ar = v
	as = 57
	at = dr
	goto j
b3:
	ic = ib + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	ds = ic
	cE = v
	goto aM
b5:
	pY = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = pY
	cE = id
	goto aM
b4:
	ih = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ih {
		goto aN
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ii
	if ii != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[347])))
	aS = Fn7822(m, p3)
	a = m.M
	if aS == 0 {
		c = b
		d = Z
		e = 68
		goto a
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[352])))
	bC = Fn7822(m, p5)
	a = m.M
	if bC == 0 {
		ao = 68
		ap = aS
		aq = dt
		goto i
	}
	bD = Fn7823(m, aS, bC)
	a = m.M
	if bD == 0 {
		g = bC
		h = 68
		i = aS
		j = 0
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ij {
		goto aO
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ik
	if ik != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aO:
	il = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < il {
		goto aP
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = im
	if im != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		in = 0
		G = 68
		H = in
		I = bD
		J = in
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < io {
		goto aQ
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ip
	if ip != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aQ:
	iq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iq {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iq + 1
b6:
	cF = 68
	u = Fn7824(m, E)
	a = m.M
	if u == 0 {
		ir = 0
		N = E
		P = cF
		Q = ir
		R = ir
		S = E
		goto h
	}
	is = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	w = Fn7825(m, u)
	a = m.M
	if w == 0 {
		g = E
		h = cF
		i = u
		j = 0
		goto b
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[371])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[372])))
	s = Fn7826(m, w, u, iv, iv, p6, 0)
	a = m.M
	if s == 0 {
		N = E
		P = cF
		Q = u
		R = 0
		S = w
		goto h
	}
	if u == E {
		goto b7
	}
	p7 = m.G1
	p8 = m.Env.PyDict_SetItemString(m, s, p7+89379, E)
	a = m.M
	if p8 < 0 {
		N = E
		P = cF
		Q = u
		R = s
		S = w
		goto h
	}
b7:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto aS
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		k = 69
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	cG = 69
	iy = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[373])))
	qa = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[352])))
	qb = m.Env.PyDict_SetItem(m, X, p9, qa)
	a = m.M
	if qb < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iz = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[374])))
	qd = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[375])))
	qe = m.Env.PyDict_SetItem(m, X, qc, qd)
	a = m.M
	if qe < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	iA = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[376])))
	qg = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[377])))
	qh = m.Env.PyDict_SetItem(m, X, qf, qg)
	a = m.M
	if qh < 0 {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	bQ = m.G1
	du = 0
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[378])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[372])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[277])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[379])))
	av = Fn7827(m, bQ+835808, du, qi, du, qj, qk, ql)
	a = m.M
	if av == du {
		N = X
		P = cG
		Q = u
		R = s
		S = w
		goto h
	}
	qm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = X
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR + 1
	if bR == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	qn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qo = m.G9
	qp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[380])))
	if qn != qo {
		goto b8
	}
	qq = m.Env.PyDict_SetItem(m, s, iB, av)
	a = m.M
	iC = qq
b9:
	if 0 <= iC {
		goto ca
	}
	k = 69
	l = u
	n = s
	o = w
	p = av
	goto c
b8:
	qr = m.Env.PyObject_SetItem(m, s, iB, av)
	a = m.M
	iC = qr
	goto b9
ca:
	iD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iD {
		goto aT
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iE
	if iE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aT:
	cH = 78
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		k = cH
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	iF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[373])))
	qt = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[352])))
	qu = m.Env.PyDict_SetItem(m, aa, qs, qt)
	a = m.M
	if qu < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	iG = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[376])))
	qw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[381])))
	qx = m.Env.PyDict_SetItem(m, aa, qv, qw)
	a = m.M
	if qx < 0 {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	bS = m.G1
	dv = 0
	qy = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[382])))
	qz = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[372])))
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[277])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[383])))
	aw = Fn7827(m, bS+835824, dv, qy, dv, qz, qA, qB)
	a = m.M
	if aw == dv {
		k = cH
		l = u
		n = s
		o = w
		p = aa
		goto c
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = aa
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT + 1
	if bT == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	qD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qE = m.G9
	qF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[384])))
	if qD != qE {
		goto cb
	}
	qG = m.Env.PyDict_SetItem(m, s, iH, aw)
	a = m.M
	iI = qG
cc:
	if 0 <= iI {
		goto cd
	}
	N = aw
	P = 78
	Q = u
	R = s
	S = w
	goto h
cb:
	qH = m.Env.PyObject_SetItem(m, s, iH, aw)
	a = m.M
	iI = qH
	goto cc
cd:
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iJ {
		goto aU
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iK
	if iK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aU:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[371])))
	aT = Fn7828(m, w, qJ, u, s)
	a = m.M
	if aT == 0 {
		k = 68
		l = u
		n = s
		o = w
		p = 0
		goto c
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iL = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[277])))
	qM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[371])))
	qN = m.Env.PyDict_SetItem(m, qL, qM, aT)
	a = m.M
	if !(0 <= qN) {
		N = aT
		P = 68
		Q = u
		R = s
		S = w
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iN
	if iN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	iO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iO {
		goto aW
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iP
	if iP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	iQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iQ {
		goto aX
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iR
	if iR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iS {
		goto aY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	if iT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	iU = 82
	aU = 1
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[371])))
	bU = Fn7822(m, qP)
	a = m.M
	if bU == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bE = Fn7829(m, bU, b+52, -2147483648)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aZ:
	if bE == 0 {
		c = b
		d = aU
		e = iU
		goto a
	}
	iX = 0
	iY = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[277])))
	qR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[385])))
	qS = m.Env.PyDict_SetItem(m, qQ, qR, bE)
	a = m.M
	if !(iX <= qS) {
		ao = 82
		ap = bE
		aq = iX
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iZ {
		goto a0
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = i0
	if i0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a0:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = aU
		e = 85
		goto a
	}
	i1 = 0
	dw = 85
	i2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[386])))
	qU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[317])))
	qV = m.Env.PyDict_SetItem(m, ab, qT, qU)
	a = m.M
	if qV < i1 {
		ao = dw
		ap = ab
		aq = i1
		goto i
	}
	i3 = 0
	i4 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[376])))
	qX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[387])))
	qY = m.Env.PyDict_SetItem(m, ab, qW, qX)
	a = m.M
	if qY < i3 {
		ao = dw
		ap = ab
		aq = i3
		goto i
	}
	cI = 0
	bV = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[388])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[372])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[277])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[389])))
	aJ = Fn7827(m, bV+835840, cI, qZ, cI, q0, q1, q2)
	a = m.M
	if aJ == cI {
		ao = dw
		ap = ab
		aq = cI
		goto i
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ab
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW + 1
	if bW == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	i5 = 0
	i6 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[277])))
	q5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[388])))
	q6 = m.Env.PyDict_SetItem(m, q4, q5, aJ)
	a = m.M
	if !(i5 <= q6) {
		A = b
		B = 85
		C = aJ
		D = i5
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto a1
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		c = b
		d = aU
		e = 100
		goto a
	}
	i9 = 0
	cJ = 100
	ja = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[390])))
	q8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[357])))
	q9 = m.Env.PyDict_SetItem(m, Y, q7, q8)
	a = m.M
	if q9 < i9 {
		A = b
		B = cJ
		C = Y
		D = i9
		goto f
	}
	jb = 0
	jc = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[391])))
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[392])))
	rc = m.Env.PyDict_SetItem(m, Y, ra, rb)
	a = m.M
	if rc < jb {
		A = b
		B = cJ
		C = Y
		D = jb
		goto f
	}
	jd = 0
	je = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[376])))
	re = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[393])))
	rf = m.Env.PyDict_SetItem(m, Y, rd, re)
	a = m.M
	if rf < jd {
		A = b
		B = cJ
		C = Y
		D = jd
		goto f
	}
	cK = 0
	bX = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[394])))
	rh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[372])))
	ri = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[277])))
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[395])))
	aK = Fn7827(m, bX+835856, cK, rg, cK, rh, ri, rj)
	a = m.M
	if aK == cK {
		A = b
		B = cJ
		C = Y
		D = cK
		goto f
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = Y
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY + 1
	if bY == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	jf = 0
	jg = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[277])))
	rm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[394])))
	rn = m.Env.PyDict_SetItem(m, rl, rm, aK)
	a = m.M
	if !(jf <= rn) {
		ao = 100
		ap = aK
		aq = jf
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jh {
		goto a2
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ji
	if ji != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a2:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		c = b
		d = aU
		e = 129
		goto a
	}
	jj = 0
	dx = 129
	jk = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[390])))
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[357])))
	rq = m.Env.PyDict_SetItem(m, ac, ro, rp)
	a = m.M
	if rq < jj {
		ao = dx
		ap = ac
		aq = jj
		goto i
	}
	jl = 0
	jm = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[376])))
	rs = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[396])))
	rt = m.Env.PyDict_SetItem(m, ac, rr, rs)
	a = m.M
	if rt < jl {
		ao = dx
		ap = ac
		aq = jl
		goto i
	}
	cL = 0
	bZ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[397])))
	rv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[372])))
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[277])))
	rx = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[398])))
	aL = Fn7827(m, bZ+835872, cL, ru, cL, rv, rw, rx)
	a = m.M
	if aL == cL {
		ao = dx
		ap = ac
		aq = cL
		goto i
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0 + 1
	if b0 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	jn = 0
	jo = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[277])))
	rA = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[397])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, aL)
	a = m.M
	if !(jn <= rB) {
		A = b
		B = 129
		C = aL
		D = jn
		goto f
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto a3
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	jr = 0
	cM = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[280])))
	js = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[399])))
	rD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[372])))
	rE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[400])))
	t = Fn7826(m, jr, rC, js, js, rD, rE)
	a = m.M
	if t == 0 {
		c = b
		d = aU
		e = 156
		goto a
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		A = b
		B = 159
		C = t
		D = jr
		goto f
	}
	jt = 0
	dy = 159
	ju = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[401])))
	rG = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[354])))
	rH = m.Env.PyDict_SetItem(m, ad, rF, rG)
	a = m.M
	if !(jt <= rH) {
		k = dy
		l = ad
		n = t
		o = jt
		p = 0
		goto c
	}
	jv = 0
	jw = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[376])))
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[393])))
	rK = m.Env.PyDict_SetItem(m, ad, rI, rJ)
	a = m.M
	if !(jv <= rK) {
		k = dy
		l = ad
		n = t
		o = jv
		p = 0
		goto c
	}
	dz = 0
	b1 = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[402])))
	rM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[372])))
	rN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[277])))
	rO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[403])))
	ax = Fn7827(m, b1+835888, dz, rL, dz, rM, rN, rO)
	a = m.M
	if ax == 0 {
		k = dy
		l = ad
		n = t
		o = 0
		p = dz
		goto c
	}
	rP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = ad
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2 + 1
	if b2 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	rQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rR = m.G9
	rS = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[404])))
	if rQ != rR {
		goto ce
	}
	rT = m.Env.PyDict_SetItem(m, t, jx, ax)
	a = m.M
	jy = rT
cf:
	jz = 0
	if jz <= jy {
		goto cg
	}
	G = 159
	H = t
	I = ax
	J = jz
	goto g
ce:
	rU = m.Env.PyObject_SetItem(m, t, jx, ax)
	a = m.M
	jy = rU
	goto cf
cg:
	jA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jA {
		goto a4
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jB
	if jB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a4:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		A = b
		B = 162
		C = t
		D = 0
		goto f
	}
	jC = 0
	b3 = 162
	jD = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[390])))
	rW = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[357])))
	rX = m.Env.PyDict_SetItem(m, L, rV, rW)
	a = m.M
	if rX < jC {
		G = b3
		H = t
		I = L
		J = jC
		goto g
	}
	jE = 0
	jF = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[405])))
	rZ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[356])))
	r0 = m.Env.PyDict_SetItem(m, L, rY, rZ)
	a = m.M
	if r0 < jE {
		G = b3
		H = t
		I = L
		J = jE
		goto g
	}
	jG = 0
	jH = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[406])))
	r2 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[359])))
	r3 = m.Env.PyDict_SetItem(m, L, r1, r2)
	a = m.M
	if r3 < jG {
		G = b3
		H = t
		I = L
		J = jG
		goto g
	}
	jI = 0
	jJ = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[376])))
	r5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[393])))
	r6 = m.Env.PyDict_SetItem(m, L, r4, r5)
	a = m.M
	if r6 < jI {
		G = b3
		H = t
		I = L
		J = jI
		goto g
	}
	dA = 0
	b4 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[407])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[372])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[277])))
	sa = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[408])))
	ay = Fn7827(m, b4+835904, 8, r7, dA, r8, r9, sa)
	a = m.M
	if ay == dA {
		G = b3
		H = t
		I = L
		J = dA
		goto g
	}
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5 + 1
	if b5 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	sc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sd = m.G9
	se = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[409])))
	if sc != sd {
		goto ch
	}
	sf = m.Env.PyDict_SetItem(m, t, jK, ay)
	a = m.M
	jL = sf
ci:
	jM = 0
	if jM <= jL {
		goto cj
	}
	k = 162
	l = ay
	n = t
	o = jM
	p = 0
	goto c
ch:
	sg = m.Env.PyObject_SetItem(m, t, jK, ay)
	a = m.M
	jL = sg
	goto ci
cj:
	jN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jN {
		goto a5
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jO
	if jO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	jP = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[280])))
	si = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[399])))
	sj = m.G8
	aV = Fn7828(m, sj, si, sh, t)
	a = m.M
	if aV == 0 {
		A = b
		B = 156
		C = t
		D = 0
		goto f
	}
	sk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	jQ = 0
	jR = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[277])))
	sm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[399])))
	sn = m.Env.PyDict_SetItem(m, sl, sm, aV)
	a = m.M
	if !(jQ <= sn) {
		k = 156
		l = aV
		n = t
		o = jQ
		p = 0
		goto c
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jS {
		goto a6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jT
	if jT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a6:
	jU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jU {
		goto a7
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jV
	if jV != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a7:
	dB = 0
	dC = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[280])))
	jW = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[410])))
	sp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[372])))
	f = Fn7826(m, dB, so, jW, jW, sp, dB)
	a = m.M
	if f == 0 {
		c = b
		d = aU
		e = 170
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		A = b
		B = 171
		C = f
		D = dB
		goto f
	}
	jX = 0
	dD = 171
	jY = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[411])))
	sr = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[328])))
	ss = m.Env.PyDict_SetItem(m, ae, sq, sr)
	a = m.M
	if !(jX <= ss) {
		k = dD
		l = ae
		n = f
		o = jX
		p = 0
		goto c
	}
	jZ = 0
	j0 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[376])))
	su = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[393])))
	sv = m.Env.PyDict_SetItem(m, ae, st, su)
	a = m.M
	if !(jZ <= sv) {
		k = dD
		l = ae
		n = f
		o = jZ
		p = 0
		goto c
	}
	dE = 0
	b6 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[412])))
	sx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[372])))
	sy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[277])))
	sz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[413])))
	az = Fn7827(m, b6+835920, dE, sw, dE, sx, sy, sz)
	a = m.M
	if az == 0 {
		k = dD
		l = ae
		n = f
		o = 0
		p = dE
		goto c
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	if b7 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sC = m.G9
	sD = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[404])))
	if sB != sC {
		goto ck
	}
	sE = m.Env.PyDict_SetItem(m, f, j1, az)
	a = m.M
	j2 = sE
cl:
	j3 = 0
	if j3 <= j2 {
		goto cm
	}
	G = 171
	H = f
	I = az
	J = j3
	goto g
ck:
	sF = m.Env.PyObject_SetItem(m, f, j1, az)
	a = m.M
	j2 = sF
	goto cl
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a8
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		A = b
		B = 187
		C = f
		D = 0
		goto f
	}
	j6 = 0
	j7 = 187
	j8 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[376])))
	sH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[387])))
	sI = m.Env.PyDict_SetItem(m, aA, sG, sH)
	a = m.M
	if sI < j6 {
		G = j7
		H = f
		I = aA
		J = j6
		goto g
	}
	cN = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[414])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[372])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[277])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[415])))
	aB = Fn7827(m, b8+835936, cN, sJ, cN, sK, sL, sM)
	a = m.M
	if aB == cN {
		G = j7
		H = f
		I = aA
		J = cN
		goto g
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
	if b9 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9
	if b9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	sO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sP = m.G9
	sQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[416])))
	if sO != sP {
		goto cn
	}
	sR = m.Env.PyDict_SetItem(m, f, j9, aB)
	a = m.M
	ka = sR
co:
	kb = 0
	if kb <= ka {
		goto cp
	}
	k = 187
	l = aB
	n = f
	o = kb
	p = 0
	goto c
cn:
	sS = m.Env.PyObject_SetItem(m, f, j9, aB)
	a = m.M
	ka = sS
	goto co
cp:
	kc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kc {
		goto a9
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kd
	if kd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a9:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		A = b
		B = 213
		C = f
		D = 0
		goto f
	}
	ke = 0
	kf = 213
	kg = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[376])))
	sU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[417])))
	sV = m.Env.PyDict_SetItem(m, aC, sT, sU)
	a = m.M
	if !(ke <= sV) {
		k = kf
		l = aC
		n = f
		o = ke
		p = 0
		goto c
	}
	dF = 0
	ca = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[418])))
	sX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[372])))
	sY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[277])))
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[419])))
	aD = Fn7827(m, ca+835952, dF, sW, dF, sX, sY, sZ)
	a = m.M
	if aD == 0 {
		k = kf
		l = aC
		n = f
		o = 0
		p = dF
		goto c
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aC
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb + 1
	if cb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb
	if cb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	s1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s2 = m.G9
	s3 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[420])))
	if s1 != s2 {
		goto cq
	}
	s4 = m.Env.PyDict_SetItem(m, f, kh, aD)
	a = m.M
	ki = s4
cr:
	kj = 0
	if kj <= ki {
		goto cs
	}
	G = 213
	H = f
	I = aD
	J = kj
	goto g
cq:
	s5 = m.Env.PyObject_SetItem(m, f, kh, aD)
	a = m.M
	ki = s5
	goto cr
cs:
	kk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kk {
		goto ba
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kl
	if kl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ba:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		A = b
		B = 232
		C = f
		D = 0
		goto f
	}
	km = 0
	dG = 232
	kn = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[421])))
	s7 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[422])))
	s8 = m.Env.PyDict_SetItem(m, af, s6, s7)
	a = m.M
	if s8 < km {
		G = dG
		H = f
		I = af
		J = km
		goto g
	}
	ko = 0
	kp = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[376])))
	ta = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[423])))
	tb = m.Env.PyDict_SetItem(m, af, s9, ta)
	a = m.M
	if tb < ko {
		G = dG
		H = f
		I = af
		J = ko
		goto g
	}
	cO = 0
	cc = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[424])))
	td = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[372])))
	te = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[277])))
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[425])))
	aE = Fn7827(m, cc+835968, cO, tc, cO, td, te, tf)
	a = m.M
	if aE == cO {
		G = dG
		H = f
		I = af
		J = cO
		goto g
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = af
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd + 1
	if cd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cd
	if cd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	th = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ti = m.G9
	tj = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[426])))
	if th != ti {
		goto ct
	}
	tk = m.Env.PyDict_SetItem(m, f, kq, aE)
	a = m.M
	kr = tk
cu:
	ks = 0
	if ks <= kr {
		goto cv
	}
	k = 232
	l = aE
	n = f
	o = ks
	p = 0
	goto c
ct:
	tl = m.Env.PyObject_SetItem(m, f, kq, aE)
	a = m.M
	kr = tl
	goto cu
cv:
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kt {
		goto bb
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ku
	if ku != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bb:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		A = b
		B = 241
		C = f
		D = 0
		goto f
	}
	dH = 0
	aF = 241
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[427])))
	to = m.G14
	tp = m.Env.PyDict_SetItem(m, F, tn, to)
	a = m.M
	if !(dH <= tp) {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		k = aF
		l = F
		n = f
		o = dH
		p = 0
		goto c
	}
	kv = 0
	kw = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[401])))
	tr = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[354])))
	ts = m.Env.PyDict_SetItem(m, y, tq, tr)
	a = m.M
	if !(kv <= ts) {
		k = aF
		l = F
		n = f
		o = y
		p = kv
		goto c
	}
	kx = 0
	ky = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[390])))
	tu = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[357])))
	tv = m.Env.PyDict_SetItem(m, y, tt, tu)
	a = m.M
	if !(kx <= tv) {
		k = aF
		l = F
		n = f
		o = y
		p = kx
		goto c
	}
	kz = 0
	kA = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[405])))
	tx = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[356])))
	ty = m.Env.PyDict_SetItem(m, y, tw, tx)
	a = m.M
	if !(kz <= ty) {
		k = aF
		l = F
		n = f
		o = y
		p = kz
		goto c
	}
	kB = 0
	kC = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[406])))
	tA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[359])))
	tB = m.Env.PyDict_SetItem(m, y, tz, tA)
	a = m.M
	if !(kB <= tB) {
		k = aF
		l = F
		n = f
		o = y
		p = kB
		goto c
	}
	kD = 0
	kE = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[427])))
	tD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[387])))
	tE = m.Env.PyDict_SetItem(m, y, tC, tD)
	a = m.M
	if !(kD <= tE) {
		k = aF
		l = F
		n = f
		o = y
		p = kD
		goto c
	}
	kF = 0
	kG = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[376])))
	tG = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[393])))
	tH = m.Env.PyDict_SetItem(m, y, tF, tG)
	a = m.M
	if !(kF <= tH) {
		k = aF
		l = F
		n = f
		o = y
		p = kF
		goto c
	}
	kH = 0
	ce = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[428])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[372])))
	tK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[277])))
	tL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[429])))
	an = Fn7827(m, ce+835984, 8, tI, kH, tJ, tK, tL)
	a = m.M
	if an == 0 {
		k = aF
		l = F
		n = f
		o = y
		p = kH
		goto c
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = F
	kI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = kI + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = y
	kJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ + 1
cx:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kK {
		goto bc
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	kM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kM {
		goto bd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kN
	if kN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	tN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tO = m.G9
	tP = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[409])))
	if tN != tO {
		goto cy
	}
	tQ = m.Env.PyDict_SetItem(m, f, kO, an)
	a = m.M
	kP = tQ
cz:
	kQ = 0
	if kQ <= kP {
		goto cA
	}
	N = an
	P = 241
	Q = 0
	R = f
	S = kQ
	goto h
cy:
	tR = m.Env.PyObject_SetItem(m, f, kO, an)
	a = m.M
	kP = tR
	goto cz
cA:
	kR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	kT = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[280])))
	tT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[410])))
	tU = m.G8
	aW = Fn7828(m, tU, tT, tS, f)
	a = m.M
	if aW == 0 {
		A = b
		B = 170
		C = f
		D = 0
		goto f
	}
	tV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	kU = 0
	kV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[277])))
	tX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[410])))
	tY = m.Env.PyDict_SetItem(m, tW, tX, aW)
	a = m.M
	if !(kU <= tY) {
		N = aW
		P = 170
		Q = 0
		R = f
		S = kU
		goto h
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kW {
		goto bf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kX
	if kX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto bg
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kZ
	if kZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bg:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto e
	}
	k0 = 0
	k1 = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[277])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[430])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, bF)
	a = m.M
	if !(k0 <= t1) {
		A = b
		B = 1
		C = bF
		D = k0
		goto f
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		aG = b
		goto k
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		aG = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	aG = b
	goto k
bl:
	t9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t9 != 0 {
		aG = c
		goto k
	}
	ua = m.G1
	ub = m.G3
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	m.Env.PyErr_SetString(m, uc, ua+56655)
	a = m.M
	aG = c
	goto k
bn:
	lp = 0
	goto bo
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var pH, b, pI, fh, pJ, pK, pL, fi, fj, dd, dC, fk, fl, fm, fn, fo int32
	var fp, dD, pM, pN, pO, pP, dE, fq, dF, fr, pQ, fs, dG, pR, ft, pS int32
	var fu, fv, fw, fx, fy, fz, fA, dH, T, cq, fB, fC, dI, pT, pU, bw int32
	var de, aU, pV, pW, fD, fE, pX, fF, fG, dJ, cr, pY, pZ, dK, df, dL int32
	var dM, dg, dh, dN, dO, di, dP, p0, p1, fH, fI, dj, p2, dk, fJ, fK int32
	var p3, fL, fM, dQ, dl, fN, p4, fO, fP, dR, dS, fQ, fR, fS, fT, fU int32
	var dT, X, Y, p5, p6, p7, fV, p8, fW, p9, fX, qa, fY, qb, fZ, qc int32
	var f0, qd, f1, qe, f2, qf, f3, qg, f4, cs, f5, f6, f7, f8, qh, qi int32
	var dU, qj, qk, ql, f9, ga, gb, gc, gd, ge, gf, qm, qn, qo, qp, dV int32
	var qq, gg, qr, dW, qs, gh, gi, gj, dX, gk, gl, dY, gm, gn, gp, gq int32
	var qt, qu, qv, dZ, qw, qx, qy, qz, d0, qA, qB, gr, qC, qD, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV int32
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, gs, bx, gt, gu, q7 int32
	var q8, q9, gv, gw, d1, ra, rb, by, gx, rc, rd, re, gy, gz, d2, rf int32
	var rg, bz, gA, rh, ri, rj, gB, gC, d3, rk, rl, bA, gD, rm, rn, ro int32
	var gE, gF, d4, rp, rq, bB, gG, rr, rs, rt, gH, gI, d5, ru, rv, bC int32
	var gJ, rw, rx, ry, gK, gL, d6, rz, rA, bD, gM, rB, rC, rD, gN, gO int32
	var d7, rE, rF, bE, gP, rG, rH, rI, gQ, gR, d8, rJ, rK, bF, gS, rL int32
	var rM, rN, gT, gU, d9, rO, rP, bG, gV, rQ, rR, rS, gW, gX, ea, rT int32
	var rU, bH, gY, rV, rW, rX, gZ, g0, dm, rY, rZ, r0, bI, eb, r1, r2 int32
	var ec, g1, bJ, r3, r4, r5, g2, g3, g4, g5, g6, ed, r6, r7, bK, g7 int32
	var r8, r9, sa, g8, g9, ee, sb, sc, bL, ha, sd, se, sf, hb, hc, ef int32
	var sg, sh, bM, hd, si, sj, sk, he, hf, eg, sl, sm, bN, hg, sn, so int32
	var sp, hh, hi, eh, sq, sr, bO, hj, ss, st, su, hk, hl, ei, sv, sw int32
	var bP, hm, sx, sy, sz, hn, ho, ej, sA, sB, bQ, hp, sC, sD, sE, hq int32
	var hr, ek, sF, sG, bR, hs, sH, sI, sJ, ht, hu, el, sK, sL, bS, hv int32
	var sM, sN, sO, hw, hx, em, sP, sQ, bT, hy, sR, sS, sT, hz, hA, en int32
	var sU, sV, bU, hB, sW, sX, sY, hC, hD, eo, sZ, s0, bV, hE, s1, s2 int32
	var s3, hF, hG, ep, s4, s5, bW, hH, s6, s7, s8, hI, hJ, eq, s9, ta int32
	var bX, hK, tb, tc, td, hL, hM, te, tf, ag, tg, hN, th, hO, ti, tj int32
	var bY, hP, hQ, hR, hS, tk, tl, bZ, hT, hU, hV, hW, tm, tn, to, hX int32
	var hY, ct, hZ, tp, tq, tr, ts, ah, tt, tu, er, h0, h1, h2, tv, tw int32
	var tx, h3, h4, es, et, ty, h5, tz, D, h6, cu, eu, tA, tB, tC, tD int32
	var ai, tE, tF, tG, tH, h7, tI, tJ, h8, h9, ia, ib, dn, ic, cv, tK int32
	var tL, tM, tN, Z, tO, tP, ev, id, tQ, tR, tS, ie, tT, tU, ig, ih int32
	var ii, ij, do, ik, cw, tV, tW, tX, tY, aj, tZ, t0, t1, t2, il, t3 int32
	var t4, im, in, io, ip, iq, t5, t6, ir, t7, aV, t8, is, it, t9, ua int32
	var ub, iu, iv, iw, ix, uc, ud, ak, ue, iy, uf, iz, ug, uh, aW, iA int32
	var iB, K, iC, iD, iE, dp, v, iF, iG, E, ew, iH, iI, ui, r, uj int32
	var uk, iJ, iK, iL, O, dq, iM, cx, ul, um, un, uo, aa, up, uq, ur int32
	var us, ut, iN, uu, uv, iO, iP, iQ, dr, iR, cy, uw, ux, uy, uz, al int32
	var uA, uB, uC, uD, iS, uE, uF, iT, iU, iV, ds, iW, cz, uG, uH, uI int32
	var uJ, am, uK, uL, uM, uN, iX, uO, uP, iY, iZ, i0, dt, i1, cA, uQ int32
	var uR, uS, uT, an, uU, uV, uW, uX, i2, uY, uZ, i3, i4, i5, u0, u1 int32
	var ao, u2, i6, i7, i8, u3, u4, u5, i9, ja, jb, jc, jd, je, jf, jg int32
	var U, ex, cB, u6, u7, u8, u9, aX, va, jh, vb, vc, vd, ji, jj, ey int32
	var ez, ve, jk, vf, W, jl, cC, eA, vg, vh, vi, vj, ap, vk, vl, vm int32
	var vn, jm, vo, vp, jn, jo, jp, jq, jr, vq, vr, js, vs, aY, vt, jt int32
	var ju, vu, vv, vw, jv, jw, jx, jy, eB, eC, vx, jz, vy, n, jA, cD int32
	var eD, vz, vA, vB, vC, aq, vD, vE, vF, vG, jB, vH, vI, jC, jD, jE int32
	var jF, jG, du, cE, vJ, vK, vL, vM, ar, vN, vO, vP, vQ, jH, vR, vS int32
	var jI, jJ, jK, jL, jM, eE, cF, vT, vU, vV, vW, as, vX, vY, vZ, v0 int32
	var jN, v1, v2, jO, jP, jQ, jR, jS, eF, cG, v3, v4, v5, v6, at, v7 int32
	var v8, v9, wa, jT, wb, wc, jU, jV, jW, jX, jY, eG, cH, wd, we, wf int32
	var wg, au, wh, wi, wj, wk, jZ, wl, wm, j0, j1, j2, j3, j4, wn, wo int32
	var j5, wp, aZ, wq, j6, j7, wr, ws, wt, j8, j9, ka, kb, wu, wv, av int32
	var ww, kc, wx, kd, wy, wz, b0, ke, kf, kg, kh, wA, wB, b1, ki, kj int32
	var kk, kl, wC, wD, wE, km, kn, wF, wG, aw, wH, ko, wI, kp, wJ, wK int32
	var a0, kq, kr, eH, eI, wL, wM, a1, ks, b2, kt, ku, kv, kw, kx, ky int32
	var kz, wN, wO, wP, kA, kB, wQ, wR, ax, wS, kC, wT, kD, wU, wV, b3 int32
	var kE, kF, kG, wW, wX, b4, kH, kI, kJ, kK, wY, wZ, w0, kL, kM, b5 int32
	var kN, kO, w1, w2, w3, kP, kQ, b6, kR, kS, w4, w5, w6, kT, kU, kV int32
	var b7, kW, w7, w8, w9, kX, kY, eJ, cI, xa, xb, xc, xd, a2, xe, kZ int32
	var xf, xg, xh, k0, k1, b8, cJ, xi, xj, xk, xl, a3, xm, k2, xn, xo int32
	var xp, k3, k4, k5, xq, xr, u, L, k6, dv, N, k7, k8, V, eK, k9 int32
	var xs, xt, P, xu, xv, la, lb, ab, cK, lc, xw, xx, xy, xz, ac, xA int32
	var xB, xC, xD, xE, ld, xF, xG, le, lf, lg, xH, xI, ay, xJ, lh, li int32
	var lj, lk, xK, xL, xM, ll, lm, ln, lo, lp, lq, lr, ls, cL, xN, xO int32
	var xP, xQ, az, xR, xS, eL, lt, lu, lv, xT, xU, xV, lw, lx, cM, xW int32
	var xX, xY, xZ, aA, x0, x1, eM, ly, lz, lA, x2, x3, x4, lB, lC, eN int32
	var cN, x5, x6, x7, x8, a4, x9, lD, ya, yb, yc, lE, lF, eO, cO, yd int32
	var ye, yf, yg, a5, yh, lG, yi, yj, yk, lH, lI, eP, cP, yl, ym, yn int32
	var yo, a6, yp, lJ, yq, yr, ys, lK, lL, eQ, cQ, yt, yu, yv, yw, a7 int32
	var yx, lM, yy, yz, yA, lN, lO, eR, cR, yB, yC, yD, yE, a8, yF, lP int32
	var yG, yH, yI, lQ, lR, b9, cS, yJ, yK, yL, yM, a9, yN, lS, yO, yP int32
	var yQ, lT, lU, t, cT, yR, yS, aB, yT, lV, yU, lW, yV, yW, ad, lX int32
	var lY, yX, lZ, yY, l1, yZ, y0, aC, l2, l3, y1, y2, ca, cb, l4, l5 int32
	var l6, l7, l8, y3, y4, y5, l9, ma, y6, y7, aD, mb, y8, mc, y9, md int32
	var za, zb, ae, me, mf, zc, mg, zd, mh, ze, zf, aE, mi, mj, mk, ml int32
	var zg, zh, cc, mm, cd, mn, mo, mp, mq, mr, zi, zj, zk, ms, mt, mu int32
	var eS, zl, zm, ba, zn, zo, ce, cf, mv, mw, mx, my, mz, zp, zq, zr int32
	var mA, mB, mC, mD, zs, zt, zu, mE, mF, eT, cU, zv, zw, zx, zy, bb int32
	var zz, mG, zA, zB, zC, mH, mI, eU, cV, zD, zE, zF, zG, bc, zH, mJ int32
	var zI, zJ, zK, mK, mL, eV, cW, zL, zM, zN, zO, bd, zP, mM, zQ, zR int32
	var zS, mN, mO, eW, cX, zT, zU, zV, zW, be, zX, mP, zY, zZ, z0, mQ int32
	var mR, w, mS, cY, z1, z2, z3, z4, mT, z5, z6, z7, z8, mU, z9, Aa int32
	var Ab, Ac, eX, Ad, Ae, Af, Ag, Ah, Ai, cg, mV, Aj, Ak, Al, mW, mX int32
	var Am, An, aF, mY, Ao, mZ, Ap, m0, Aq, Ar, bf, m1, m2, m3, As, At int32
	var Au, m4, m5, dw, m6, Av, Aw, Ax, m7, m8, s, m9, Ay, Az, aG, AA int32
	var na, AB, nb, AC, AD, bg, nc, nd, ne, AE, AF, AG, nf, ng, AH, AI int32
	var aH, nh, AJ, ni, AK, nj, AL, AM, bh, nk, nl, eY, AN, AO, AP, nm int32
	var nn, AQ, AR, aI, AS, no, AT, np, AU, AV, bi, nq, nr, ns, AW, AX int32
	var AY, nt, nu, AZ, A0, aJ, nv, A1, nw, A2, nx, A3, A4, bj, ny, nz int32
	var nA, A5, A6, A7, nB, nC, eZ, A8, A9, aK, Ba, nD, Bb, nE, Bc, Bd int32
	var bk, nF, nG, nH, Be, Bf, Bg, nI, nJ, Bh, Bi, aL, Bj, nK, Bk, nL int32
	var Bl, Bm, bl, nM, nN, nO, Bn, Bo, Bp, nP, nQ, nR, nS, Bq, Br, Bs int32
	var nT, nU, e0, e1, Bt, nV, Bu, j, nW, cZ, nX, Bv, Bw, Bx, By, aM int32
	var Bz, BA, BB, BC, nY, BD, BE, nZ, n0, n1, e2, n2, c0, BF, BG, BH int32
	var BI, aN, BJ, BK, BL, BM, n3, BN, BO, n4, n5, n6, e3, n7, c1, BP int32
	var BQ, BR, BS, aO, BT, BU, BV, BW, n8, BX, BY, n9, oa, ob, e4, oc int32
	var c2, BZ, B0, B1, B2, aP, B3, B4, B5, B6, od, B7, B8, oe, of, og int32
	var e5, oh, c3, B9, Ca, Cb, Cc, aQ, Cd, Ce, Cf, Cg, oi, Ch, Ci, oj int32
	var ok, ol, e6, om, c4, Cj, Ck, Cl, Cm, aR, Cn, Co, Cp, Cq, on, Cr int32
	var Cs, oo, op, oq, e7, or, c5, Ct, Cu, Cv, Cw, aS, Cx, Cy, Cz, CA int32
	var os, CB, CC, ot, ou, ov, e8, ow, c6, CD, CE, CF, CG, aT, CH, CI int32
	var CJ, CK, ox, CL, CM, oy, oz, oA, oB, CN, CO, oC, CP, bm, CQ, oD int32
	var CR, CS, CT, oE, oF, oG, oH, oI, CU, CV, CW, CX, c7, oJ, CY, CZ int32
	var C0, C1, bn, C2, oK, oL, C3, C4, C5, oM, oN, e9, c8, C6, C7, C8 int32
	var C9, bo, Da, oO, Db, Dc, Dd, oP, oQ, oR, De, Df, c9, dx, oS, oT int32
	var oU, oV, ch, oW, oX, Dg, Dh, Di, oY, oZ, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, pb, pc, fa, fb, pd, pe, bp, bq, br, bs, pf int32
	var pg, ph, Q, R, S, pi, dy, dz, dA, pj, o, p, q, pk, pl, pm int32
	var pn, po, C, F, G, H, I, J, pp, pq, x, y, z, A, B, pr int32
	var ps, ci, cj, ck, cl, c, d, e, f, pt, pu, da, db, dc, cm, cn int32
	var co, cp, pv, pw, bt, bu, bv, px, py, k, l, pz, Dj, Dk, Dl, fc int32
	var fd, pA, pB, g, h, i, Dm, pC, Dn, Do, fe, pD, dB, Dp, pE, pF int32
	var Dq, Dr, Ds, Dt, af, Du, Dv, pG, ff, fg int32
	var Dw, Dx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pQ, tt, tE, tO, tZ, t8, up, uq, uA, uK, uU, u2, va, vk, vt, vD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vN, vX, v7, wh, wq, xe, xm, xA, xB, xJ, xR, x0, x9, yh, yp, yx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yF, yN, zz, zH, zP, zX, Bz, BJ, BT, B3, Cd, Cn, Cx, CH, CQ, C2
	_ = Da
	pH = m.G0
	b = pH - 256
	m.G0 = b
	pI = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[431])))
	if fh == 0 {
		goto b6
	}
	if fh != l0 {
		goto b7
	}
	ff = 0
	fg = b
r:
	m.G0 = fg + 256
	return ff
b6:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fi {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi + 1
b8:
	fj = m.G1
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[431]))) = l0
	dd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[432]))) = dd
	dC = 0
	if dd != 0 {
		goto b9
	}
	g = b
	h = dC
	i = 1
b:
	Dm = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[431])))
	if pC == 0 {
		goto ca
	}
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[432])))
	if h^1|base.B2i32(Do == 0) != 0 {
		dB = pC
		goto cb
	}
	fe = m.G1
	Fn8167(m, fe+8422, i, fe+1010)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[431])))
	if pD == 0 {
		af = g
		goto i
	}
	dB = pD
cb:
	Dp = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[431]))) = 0
	pE = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pE {
		af = g
		goto i
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pF
	if pF != 0 {
		af = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	af = g
i:
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[431])))
	if Dv != 0 {
		goto cc
	}
	pG = -1
cd:
	ff = pG
	fg = af
	goto r
b7:
	pJ = m.G1
	pK = m.G6
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	m.Env.PyErr_SetString(m, pL, pJ+100866)
	a = m.M
	ff = -1
	fg = b
	goto r
b9:
	fk = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fk {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fk + 1
ce:
	fl = m.G1
	fm = m.Env.PyImport_AddModuleRef(m, fl+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[433]))) = fm
	if fm == 0 {
		g = b
		h = dC
		i = 1
		goto b
	}
	fn = m.G1
	fo = m.Env.PyImport_AddModuleRef(m, fn+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[434]))) = fo
	if fo == 0 {
		g = b
		h = dC
		i = 1
		goto b
	}
	fp = 0
	dD = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[431])))
	pN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[433])))
	pO = m.Env.PyObject_SetAttrString(m, pM, dD+89047, pN)
	a = m.M
	if !(fp <= pO) {
		g = b
		h = fp
		i = 1
		goto b
	}
	pP = m.G7
	dE = *(*int32)(unsafe.Add(a, uint32(pP)))
	if dE&-65536 == 51314688 {
		goto cf
	}
	fq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dE)>>(uint(fq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dF + 8427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF + 58501
	fr = b + 48
	pQ = m.Env.PyOS_snprintf(m, fr, int32(200), dF+80033, b+fq)
	a = m.M
	fs = 1
	dG = 0
	pR = m.Env.PyErr_WarnEx(m, dG, fr, fs)
	a = m.M
	if pR < dG {
		g = b
		h = dG
		i = fs
		goto b
	}
cf:
	ft = 0
	pS = m.G1
	fu = m.Env.PyTuple_New(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[435]))) = fu
	if fu == 0 {
		g = b
		h = ft
		i = 1
		goto b
	}
	fv = 0
	fw = m.G1
	fx = m.Env.PyBytes_FromStringAndSize(m, fw+107899, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[436]))) = fx
	if fx == 0 {
		g = b
		h = fv
		i = 1
		goto b
	}
	fy = 0
	fz = m.G1
	fA = m.Env.PyUnicode_FromStringAndSize(m, fz+107899, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[437]))) = fA
	if fA == 0 {
		g = b
		h = fy
		i = 1
		goto b
	}
	dH = 0
	T = m.Env.PyBytes_FromStringAndSize(m, dH, int32(7438))
	a = m.M
	if T == dH {
		g = b
		h = dH
		i = 1
		goto b
	}
	cq = T + 16
	fB = 0
	fC = fB
	dI = fB
cg:
	pT = m.G1
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(pT+453648+dI))))
	bw = fC
	de = pU | 65280
	aU = dI + 1
ch:
	if de&1 == 0 {
		goto ci
	}
	pV = m.G1
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(pV+453648+aU))))
	*(*uint8)(unsafe.Add(a, uint32(cq+bw))) = uint8(pW)
	fD = 1
	dg = bw + fD
	dh = aU + fD
cj:
	if 7438 <= uint32(dg) {
		goto ck
	}
	if de&512 == 0 {
		fC = dg
		dI = dh
		goto cg
	}
	bw = dg
	de = int32(uint32(de) >> 1)
	aU = dh
	goto ch
ck:
	if dh != 5361 {
		goto cl
	}
	dN = 0
	dO = dN
	di = dN
	dP = dN
cm:
	p0 = m.G1
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p0+451664+di))))
	fH = p1 & 63
	fI = 0
	dj = m.Env.PyUnicode_DecodeUTF8(m, cq+dO, fH, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	if dj == fI {
		dk = dj
		goto s
	}
	if uint32(dP) < 22 {
		dk = dj
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dk = p2
s:
	if dk != 0 {
		goto cn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	g = b
	h = 0
	i = 1
	goto b
ci:
	fE = aU + 2
	pX = m.G1
	fF = pX + 453648 + aU
	fG = int32(*(*int8)(unsafe.Add(a, uint32(fF))))
	dJ = fG & 255
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(fF+1))))
	if fG <= -1 {
		goto co
	}
	dK = fE
	df = cr
	dL = dJ
u:
	dM = df + 3
	if dM == 0 {
		goto cp
	}
	base.MemoryCopy(m, cq+bw, cq+(bw-(dL+df))+-3, dM)
cp:
	dg = dM + bw
	dh = dK
	goto cj
co:
	if !(base.I32_extend8_s(cr) < 0) {
		dK = fE
		df = cr & 31
		dL = cr<<2&384 + dJ
		goto u
	}
	pY = m.G1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(pY+453648+aU+2))))
	dK = aU + 3
	df = pZ
	dL = cr<<7&16256 + dJ
	goto u
cl:
	Dj = m.G1
	Dk = m.G6
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	m.Env.PyErr_SetString(m, Dl, Dj+78537)
	a = m.M
	fc = 1
	fd = 0
	pA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pA {
		g = b
		h = fd
		i = fc
		goto b
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = pB
	if pB != 0 {
		g = b
		h = fd
		i = fc
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = b
	h = fd
	i = fc
	goto b
cq:
	dQ = fL
	dl = -228
cr:
	fN = m.G1
	p4 = int32(*(*uint16)(unsafe.Add(a, uint32(fN+453408+dl+228))))
	fO = p4 & 511
	fP = m.Env.PyBytes_FromStringAndSize(m, cq+dQ, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN+984276+dl+2532))) = fP
	if fP != 0 {
		goto cs
	}
	dR = 1
	dS = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		g = b
		h = dS
		i = dR
		goto b
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		g = b
		h = dS
		i = dR
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = b
	h = dS
	i = dR
	goto b
cn:
	p3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p3+984276+di+564))) = dk
	fL = dO + fH
	fM = dP + 1
	if fM != 435 {
		dO = fL
		di = di + 4
		dP = fM
		goto cm
	}
	goto cq
ct:
	fT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fT {
		goto v
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fU
	if fU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	dT = 564
cu:
	X = 1
	Y = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5+984276+dT)))
	p7 = m.Env.PyObject_Hash(m, p6)
	a = m.M
	if p7 == -1 {
		g = b
		h = Y
		i = X
		goto b
	}
	fV = dT + 4
	if fV != 2532 {
		dT = fV
		goto cu
	}
	p8 = m.G1
	fW = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[438]))) = fW
	if fW == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	p9 = m.G1
	fX = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[439]))) = fX
	if fX == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qa = m.G1
	fY = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[440]))) = fY
	if fY == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qb = m.G1
	fZ = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[441]))) = fZ
	if fZ == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qc = m.G1
	f0 = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[442]))) = f0
	if f0 == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qd = m.G1
	f1 = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[443]))) = f1
	if f1 == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qe = m.G1
	f2 = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[444]))) = f2
	if f2 == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qf = m.G1
	f3 = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[445]))) = f3
	if f3 == 0 {
		g = b
		h = Y
		i = X
		goto b
	}
	qg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qg
	f4 = 1
	cs = m.Env.PyTuple_Pack(m, f4, b)
	a = m.M
	if cs == 0 {
		goto cv
	}
	f5 = m.G1
	f6 = Fn8129(m, 0, f5+841616, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[446]))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < f7 {
		dU = f6
		goto cw
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = f8
	if f8 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cx:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[446])))
	dU = qi
cw:
	if dU != 0 {
		f9 = dU
		goto w
	}
cv:
	qj = m.Env.PyErr_Occurred(m)
	a = m.M
	if qj == 0 {
		goto cy
	}
	g = b
	h = f4
	i = 1
	goto b
cs:
	fS = dl + 4
	if fS != 0 {
		dQ = dQ + fO
		dl = fS
		goto cr
	}
	goto ct
w:
	ga = m.G1
	gb = 0
	gc = Fn8129(m, f9, ga+841704, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[447]))) = gc
	if gc == gb {
		goto cz
	}
	gd = m.G1
	ge = 0
	gf = Fn8129(m, ge, gd+841724, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[448]))) = gf
	if gf != 0 {
		goto cA
	}
cz:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm != 0 {
		goto c
	}
cA:
	qn = m.Env.PyErr_Occurred(m)
	a = m.M
	if qn != 0 {
		goto c
	}
	qo = m.Env.PyErr_Occurred(m)
	a = m.M
	if qo != 0 {
		goto c
	}
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp != 0 {
		goto c
	}
	dV = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[446])))
	gg = Fn8129(m, qq, dV+842304, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[449]))) = gg
	if gg != 0 {
		goto cB
	}
	qr = m.Env.PyErr_Occurred(m)
	a = m.M
	if qr != 0 {
		goto c
	}
cB:
	dW = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[446])))
	gh = 0
	gi = Fn8129(m, qs, dW+842728, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[450]))) = gi
	if gi == gh {
		goto m
	}
	gj = m.G1
	dX = 0
	gk = Fn8129(m, dX, gj+842748, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[451]))) = gk
	if gk == dX {
		goto m
	}
	gl = m.G1
	dY = 0
	gm = Fn8129(m, dY, gl+842768, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[452]))) = gm
	if gm == dY {
		goto m
	}
	gn = m.G1
	gp = 0
	gq = Fn8129(m, gp, gn+842788, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[453]))) = gq
	if gq != 0 {
		goto cC
	}
m:
	qt = m.Env.PyErr_Occurred(m)
	a = m.M
	if qt != 0 {
		goto c
	}
cC:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[454])))
	if qv == 0 {
		goto cD
	}
	dZ = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[431])))
	qx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[455])))
	qy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[456])))
	qz = m.Env.PyObject_SetAttr(m, qw, qx, qy)
	a = m.M
	if qz < 0 {
		goto c
	}
cD:
	d0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d0 == 0 {
		goto c
	}
	qA = m.G1
	qB = m.Env.PyDict_GetItemString(m, d0, qA+8427)
	a = m.M
	if qB != 0 {
		goto cE
	}
	gr = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[431])))
	qD = m.Env.PyDict_SetItemString(m, d0, gr+8427, qC)
	a = m.M
	if qD < 0 {
		goto c
	}
cE:
	qE = Fn8130(m)
	a = m.M
	if qE < 0 {
		goto c
	}
	qF = Fn8131(m)
	a = m.M
	if qF < 0 {
		goto c
	}
	qG = Fn8132(m)
	a = m.M
	if qG < 0 {
		goto c
	}
	qH = Fn8133(m)
	a = m.M
	if qH < 0 {
		goto c
	}
	qI = Fn8134(m)
	a = m.M
	if qI < 0 {
		goto c
	}
	qJ = Fn8135(m)
	a = m.M
	if qJ < 0 {
		goto c
	}
	qK = Fn8136(m)
	a = m.M
	if qK < 0 {
		goto c
	}
	qL = Fn8137(m)
	a = m.M
	if qL < 0 {
		goto c
	}
	qM = Fn8138(m)
	a = m.M
	if qM < 0 {
		goto c
	}
	qN = Fn8139(m)
	a = m.M
	if qN < 0 {
		goto c
	}
	qO = Fn8140(m)
	a = m.M
	if qO < 0 {
		goto c
	}
	qP = Fn8141(m)
	a = m.M
	if qP < 0 {
		goto c
	}
	qQ = Fn8142(m)
	a = m.M
	if qQ < 0 {
		goto c
	}
	qR = Fn8143(m)
	a = m.M
	if qR < 0 {
		goto c
	}
	qS = Fn8144(m)
	a = m.M
	if qS < 0 {
		goto c
	}
	qT = Fn8145(m)
	a = m.M
	if qT < 0 {
		goto c
	}
	qU = Fn8146(m)
	a = m.M
	if qU < 0 {
		goto c
	}
	qV = Fn8147(m)
	a = m.M
	if qV < 0 {
		goto c
	}
	qW = Fn8148(m)
	a = m.M
	if qW < 0 {
		goto c
	}
	qX = Fn8149(m)
	a = m.M
	if qX < 0 {
		goto c
	}
	qY = Fn8150(m)
	a = m.M
	if qY < 0 {
		goto c
	}
	qZ = Fn8151(m)
	a = m.M
	if qZ < 0 {
		goto c
	}
	q0 = Fn8152(m)
	a = m.M
	if q0 < 0 {
		goto c
	}
	q1 = Fn8153(m)
	a = m.M
	if q1 < 0 {
		goto c
	}
	q2 = Fn8154(m)
	a = m.M
	if q2 < 0 {
		goto c
	}
	q3 = Fn8155(m)
	a = m.M
	if q3 < 0 {
		goto c
	}
	q4 = Fn8156(m)
	a = m.M
	if q4 < 0 {
		goto c
	}
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[457])))
	gs = 0
	bx = Fn8157(m, q6, gs, gs)
	a = m.M
	if bx != 0 {
		goto cF
	}
	k = b
	l = 18
d:
	g = k
	h = 1
	i = l
	goto b
cy:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[446])))
	f9 = ql
	goto w
c:
	pz = 1
	g = b
	h = pz
	i = pz
	goto b
cF:
	gt = 0
	gu = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[432])))
	q8 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[457])))
	q9 = m.Env.PyDict_SetItem(m, q7, q8, bx)
	a = m.M
	if gt <= q9 {
		goto cG
	}
	o = bx
	p = 18
	q = gt
e:
	pk = o
	pl = p
	pm = q
	pn = 0
cH:
	po = 0
	C = pk
	F = pl
	G = pm
	H = po
	I = po
	J = pn
g:
	pp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pp {
		goto x
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pq
	if pq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if H == 0 {
		ci = F
		cj = G
		ck = I
		cl = J
		goto k
	}
	x = F
	y = G
	z = H
	A = I
	B = J
f:
	pr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pr {
		ci = x
		cj = y
		ck = A
		cl = B
		goto k
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ps
	if ps != 0 {
		ci = x
		cj = y
		ck = A
		cl = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ci = x
	cj = y
	ck = A
	cl = B
k:
	if ck == 0 {
		da = ci
		db = cj
		dc = cl
		goto n
	}
	c = ci
	d = cj
	e = ck
	f = cl
a:
	pt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pt {
		da = c
		db = d
		dc = f
		goto n
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pu
	if pu != 0 {
		da = c
		db = d
		dc = f
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	da = c
	db = d
	dc = f
n:
	if dc == 0 {
		bt = b
		bu = da
		bv = db
		goto o
	}
	cm = b
	cn = da
	co = db
	cp = dc
p:
	pv = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pv {
		bt = cm
		bu = cn
		bv = co
		goto o
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pw
	if pw != 0 {
		bt = cm
		bu = cn
		bv = co
		goto o
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bt = cm
	bu = cn
	bv = co
o:
	if bv == 0 {
		k = bt
		l = bu
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < px {
		k = bt
		l = bu
		goto d
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = py
	if py != 0 {
		k = bt
		l = bu
		goto d
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	k = bt
	l = bu
	goto d
y:
	k = b
	l = 47
	goto d
cG:
	gv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
z:
	d1 = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[458])))
	by = Fn8157(m, rb, d1, d1)
	a = m.M
	if by == 0 {
		k = b
		l = 19
		goto d
	}
	gx = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[432])))
	rd = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[458])))
	re = m.Env.PyDict_SetItem(m, rc, rd, by)
	a = m.M
	if !(0 <= re) {
		o = by
		p = 19
		q = d1
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gy {
		goto A
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gz
	if gz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	d2 = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[459])))
	bz = Fn8157(m, rg, d2, d2)
	a = m.M
	if bz == 0 {
		k = b
		l = 20
		goto d
	}
	gA = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[432])))
	ri = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[459])))
	rj = m.Env.PyDict_SetItem(m, rh, ri, bz)
	a = m.M
	if !(0 <= rj) {
		o = bz
		p = 20
		q = d2
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gB {
		goto B
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gC
	if gC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	d3 = 0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[460])))
	bA = Fn8157(m, rl, d3, d3)
	a = m.M
	if bA == 0 {
		k = b
		l = 21
		goto d
	}
	gD = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[432])))
	rn = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[460])))
	ro = m.Env.PyDict_SetItem(m, rm, rn, bA)
	a = m.M
	if !(0 <= ro) {
		o = bA
		p = 21
		q = d3
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gE {
		goto C
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gF
	if gF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
C:
	d4 = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[461])))
	bB = Fn8157(m, rq, d4, d4)
	a = m.M
	if bB == 0 {
		k = b
		l = 22
		goto d
	}
	gG = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[432])))
	rs = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[461])))
	rt = m.Env.PyDict_SetItem(m, rr, rs, bB)
	a = m.M
	if !(0 <= rt) {
		o = bB
		p = 22
		q = d4
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gH {
		goto D
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gI
	if gI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	d5 = 0
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[462])))
	bC = Fn8157(m, rv, d5, d5)
	a = m.M
	if bC == 0 {
		k = b
		l = 23
		goto d
	}
	gJ = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[432])))
	rx = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[462])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, bC)
	a = m.M
	if !(0 <= ry) {
		o = bC
		p = 23
		q = d5
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto E
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
E:
	d6 = 0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[463])))
	bD = Fn8157(m, rA, d6, d6)
	a = m.M
	if bD == 0 {
		k = b
		l = 24
		goto d
	}
	gM = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[432])))
	rC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[463])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, bD)
	a = m.M
	if !(0 <= rD) {
		o = bD
		p = 24
		q = d6
		goto e
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gN {
		goto F
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gO
	if gO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	d7 = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[464])))
	bE = Fn8157(m, rF, d7, d7)
	a = m.M
	if bE == 0 {
		k = b
		l = 25
		goto d
	}
	gP = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[432])))
	rH = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[464])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, bE)
	a = m.M
	if !(0 <= rI) {
		o = bE
		p = 25
		q = d7
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gQ {
		goto G
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gR
	if gR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	d8 = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[465])))
	bF = Fn8157(m, rK, d8, d8)
	a = m.M
	if bF == 0 {
		k = b
		l = 26
		goto d
	}
	gS = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[432])))
	rM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[465])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, bF)
	a = m.M
	if !(0 <= rN) {
		o = bF
		p = 26
		q = d8
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gT {
		goto H
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
H:
	d9 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[466])))
	bG = Fn8157(m, rP, d9, d9)
	a = m.M
	if bG == 0 {
		k = b
		l = 27
		goto d
	}
	gV = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[432])))
	rR = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[466])))
	rS = m.Env.PyDict_SetItem(m, rQ, rR, bG)
	a = m.M
	if !(0 <= rS) {
		o = bG
		p = 27
		q = d9
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gW {
		goto I
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gX
	if gX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
I:
	ea = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[467])))
	bH = Fn8157(m, rU, ea, ea)
	a = m.M
	if bH == 0 {
		k = b
		l = 28
		goto d
	}
	gY = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[432])))
	rW = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[467])))
	rX = m.Env.PyDict_SetItem(m, rV, rW, bH)
	a = m.M
	if !(0 <= rX) {
		o = bH
		p = 28
		q = ea
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gZ {
		goto J
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g0
	if g0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
J:
	dm = m.G1
	Dw = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Dw
	rY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[471])))
	bI = Fn8157(m, r0, b+48, 4)
	a = m.M
	if bI == 0 {
		k = b
		l = 30
		goto d
	}
	eb = m.G1
	Dx = *(*int64)(unsafe.Add(a, uint32(eb)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Dx
	r1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r2
	ec = 0
cI:
	g1 = *(*int32)(unsafe.Add(a, uint32(b+48+ec)))
	bJ = Fn8158(m, bI, g1)
	a = m.M
	if bJ == 0 {
		goto K
	}
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[432])))
	r5 = m.Env.PyDict_SetItem(m, r4, g1, bJ)
	a = m.M
	if r5 < 0 {
		goto K
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g2 {
		goto L
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g3
	if g3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
L:
	g4 = ec + 4
	if g4 != 16 {
		ec = g4
		goto cI
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g5 {
		goto M
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g6
	if g6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	ed = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[472])))
	bK = Fn8157(m, r7, ed, ed)
	a = m.M
	if bK != 0 {
		goto cJ
	}
	k = b
	l = 32
	goto d
l:
	pj = 0
	C = D
	F = dy
	G = pj
	H = pj
	I = dz
	J = dA
	goto g
h:
	pi = 0
	x = Q
	y = pi
	z = R
	A = S
	B = pi
	goto f
N:
	Q = pg
	R = ph
	S = 0
	goto h
j:
	pf = 0
	C = bp
	F = bq
	G = br
	H = pf
	I = bs
	J = pf
	goto g
O:
	bp = pd
	bq = 395
	br = pe
	bs = t
	goto j
q:
	bp = fa
	bq = 466
	br = fb
	bs = s
	goto j
P:
	bp = pc
	bq = 467
	br = 0
	bs = s
	goto j
Q:
	pb = 0
	c = o9
	d = pb
	e = pa
	f = pb
	goto a
R:
	C = o4
	F = o5
	G = o6
	H = o7
	I = 0
	J = o8
	goto g
S:
	o4 = o0
	o5 = o1
	o6 = o2
	o7 = o3
	o8 = 0
	goto R
K:
	o0 = bI
	o1 = 30
	o2 = 0
	o3 = bJ
	goto S
cJ:
	g7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[432])))
	r9 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[472])))
	sa = m.Env.PyDict_SetItem(m, r8, r9, bK)
	a = m.M
	if !(0 <= sa) {
		o = bK
		p = 32
		q = ed
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
T:
	ee = 0
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[473])))
	bL = Fn8157(m, sc, ee, ee)
	a = m.M
	if bL == 0 {
		k = b
		l = 33
		goto d
	}
	ha = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[432])))
	se = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[473])))
	sf = m.Env.PyDict_SetItem(m, sd, se, bL)
	a = m.M
	if !(0 <= sf) {
		o = bL
		p = 33
		q = ee
		goto e
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hb {
		goto U
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hc
	if hc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	ef = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[474])))
	bM = Fn8157(m, sh, ef, ef)
	a = m.M
	if bM == 0 {
		k = b
		l = 34
		goto d
	}
	hd = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[432])))
	sj = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[473])))
	sk = m.Env.PyDict_SetItem(m, si, sj, bM)
	a = m.M
	if !(0 <= sk) {
		o = bM
		p = 34
		q = ef
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < he {
		goto V
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hf
	if hf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	eg = 0
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[475])))
	bN = Fn8157(m, sm, eg, eg)
	a = m.M
	if bN == 0 {
		k = b
		l = 35
		goto d
	}
	hg = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[432])))
	so = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[473])))
	sp = m.Env.PyDict_SetItem(m, sn, so, bN)
	a = m.M
	if !(0 <= sp) {
		o = bN
		p = 35
		q = eg
		goto e
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hh {
		goto W
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hi
	if hi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	eh = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[476])))
	bO = Fn8157(m, sr, eh, eh)
	a = m.M
	if bO == 0 {
		k = b
		l = 36
		goto d
	}
	hj = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[432])))
	st = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[473])))
	su = m.Env.PyDict_SetItem(m, ss, st, bO)
	a = m.M
	if !(0 <= su) {
		o = bO
		p = 36
		q = eh
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hk {
		goto X
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hl
	if hl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
X:
	ei = 0
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[477])))
	bP = Fn8157(m, sw, ei, ei)
	a = m.M
	if bP == 0 {
		k = b
		l = 37
		goto d
	}
	hm = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[432])))
	sy = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[473])))
	sz = m.Env.PyDict_SetItem(m, sx, sy, bP)
	a = m.M
	if !(0 <= sz) {
		o = bP
		p = 37
		q = ei
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto Y
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
Y:
	ej = 0
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[478])))
	bQ = Fn8157(m, sB, ej, ej)
	a = m.M
	if bQ == 0 {
		k = b
		l = 38
		goto d
	}
	hp = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[432])))
	sD = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[473])))
	sE = m.Env.PyDict_SetItem(m, sC, sD, bQ)
	a = m.M
	if !(0 <= sE) {
		o = bQ
		p = 38
		q = ej
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hq {
		goto Z
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hr
	if hr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Z:
	ek = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[479])))
	bR = Fn8157(m, sG, ek, ek)
	a = m.M
	if bR == 0 {
		k = b
		l = 39
		goto d
	}
	hs = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[432])))
	sI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[473])))
	sJ = m.Env.PyDict_SetItem(m, sH, sI, bR)
	a = m.M
	if !(0 <= sJ) {
		o = bR
		p = 39
		q = ek
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ht {
		goto aa
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hu
	if hu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	el = 0
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[480])))
	bS = Fn8157(m, sL, el, el)
	a = m.M
	if bS == 0 {
		k = b
		l = 40
		goto d
	}
	hv = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[432])))
	sN = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[473])))
	sO = m.Env.PyDict_SetItem(m, sM, sN, bS)
	a = m.M
	if !(0 <= sO) {
		o = bS
		p = 40
		q = el
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hw {
		goto ab
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hx
	if hx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ab:
	em = 0
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[481])))
	bT = Fn8157(m, sQ, em, em)
	a = m.M
	if bT == 0 {
		k = b
		l = 41
		goto d
	}
	hy = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[432])))
	sS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[473])))
	sT = m.Env.PyDict_SetItem(m, sR, sS, bT)
	a = m.M
	if !(0 <= sT) {
		o = bT
		p = 41
		q = em
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hz {
		goto ac
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hA
	if hA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ac:
	en = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[482])))
	bU = Fn8157(m, sV, en, en)
	a = m.M
	if bU == 0 {
		k = b
		l = 42
		goto d
	}
	hB = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[432])))
	sX = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[482])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, bU)
	a = m.M
	if !(0 <= sY) {
		o = bU
		p = 42
		q = en
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hC {
		goto ad
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hD
	if hD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	eo = 0
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[483])))
	bV = Fn8157(m, s0, eo, eo)
	a = m.M
	if bV == 0 {
		k = b
		l = 43
		goto d
	}
	hE = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[432])))
	s2 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[483])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bV)
	a = m.M
	if !(0 <= s3) {
		o = bV
		p = 43
		q = eo
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hF {
		goto ae
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hG
	if hG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	ep = 0
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[484])))
	bW = Fn8157(m, s5, ep, ep)
	a = m.M
	if bW == 0 {
		k = b
		l = 44
		goto d
	}
	hH = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[432])))
	s7 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[485])))
	s8 = m.Env.PyDict_SetItem(m, s6, s7, bW)
	a = m.M
	if !(0 <= s8) {
		o = bW
		p = 44
		q = ep
		goto e
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hI {
		goto af
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hJ
	if hJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	eq = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[486])))
	bX = Fn8157(m, ta, eq, eq)
	a = m.M
	if bX == 0 {
		k = b
		l = 45
		goto d
	}
	hK = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[432])))
	tc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[485])))
	td = m.Env.PyDict_SetItem(m, tb, tc, bX)
	a = m.M
	if !(0 <= td) {
		o = bX
		p = 45
		q = eq
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto ag
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hM
	if hM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ag:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[464])))
	ag = Fn8159(m, tf)
	a = m.M
	if ag == 0 {
		goto y
	}
	tg = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[487])))
	th = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(th)+72))
	if hO == 0 {
		goto cK
	}
	ti = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, ag, hN)
	a = m.M
	bY = ti
cL:
	if bY != 0 {
		goto cM
	}
	hP = 0
	c = 47
	d = hP
	e = ag
	f = hP
	goto a
cK:
	tj = m.Env.PyObject_GetAttr(m, ag, hN)
	a = m.M
	bY = tj
	goto cL
cM:
	hQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hQ {
		goto ah
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hR
	if hR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tl
	bZ = Fn8160(m, bY, b+52, -2147483647, hS)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hT {
		goto ai
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hU
	if hU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ai:
	if bZ == 0 {
		goto y
	}
	hV = 0
	hW = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[432])))
	tn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[489])))
	to = m.Env.PyDict_SetItem(m, tm, tn, bZ)
	a = m.M
	if !(hV <= to) {
		o = bZ
		p = 47
		q = hV
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hX {
		goto aj
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hY
	if hY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aj:
	ct = m.G1
	hZ = 0
	tp = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[490])))
	tq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[491])))
	tr = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[432])))
	ts = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[492])))
	ah = Fn8161(m, ct+840976, hZ, tp, hZ, tq, tr, ts)
	a = m.M
	if ah == 0 {
		k = b
		l = 50
		goto d
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tu = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = er
	h0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < h0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = h0 + 1
cN:
	h1 = 0
	h2 = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[432])))
	tw = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[490])))
	tx = m.Env.PyDict_SetItem(m, tv, tw, ah)
	a = m.M
	if !(h1 <= tx) {
		o = ah
		p = 50
		q = h1
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h3 {
		goto ak
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h4
	if h4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	es = 0
	et = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[435])))
	h5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[494])))
	tz = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[491])))
	D = Fn8162(m, es, ty, h5, h5, tz, es)
	a = m.M
	if D == 0 {
		k = b
		l = 55
		goto d
	}
	h6 = 56
	cu = m.G1
	eu = 0
	tA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[495])))
	tB = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[491])))
	tC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[432])))
	tD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[496])))
	ai = Fn8161(m, cu+840992, eu, tA, eu, tB, tC, tD)
	a = m.M
	if ai == eu {
		o = D
		p = h6
		q = es
		goto e
	}
	tE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	tG = m.G9
	tH = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[497])))
	if tF != tG {
		goto cO
	}
	tI = m.Env.PyDict_SetItem(m, D, h7, ai)
	a = m.M
	h8 = tI
cP:
	h9 = 0
	if h8 < h9 {
		dy = h6
		dz = h9
		dA = ai
		goto l
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ia {
		goto al
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ib
	if ib != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	dn = 0
	ic = 59
	cv = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[498])))
	tL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[491])))
	tM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[432])))
	tN = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[499])))
	Z = Fn8161(m, cv+841008, dn, tK, dn, tL, tM, tN)
	a = m.M
	if Z == dn {
		o = D
		p = ic
		q = dn
		goto e
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	tP = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = ev
	id = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < id {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = id + 1
cQ:
	tQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	tR = m.G9
	tS = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[501])))
	if tQ != tR {
		goto cR
	}
	tT = m.Env.PyDict_SetItem(m, D, ie, Z)
	a = m.M
	ig = tT
cS:
	ih = 0
	if ig < ih {
		dy = ic
		dz = ih
		dA = Z
		goto l
	}
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto am
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	do = 0
	ik = 75
	cw = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[502])))
	tW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[491])))
	tX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[432])))
	tY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[503])))
	aj = Fn8161(m, cw+841024, do, tV, do, tW, tX, tY)
	a = m.M
	if aj == do {
		o = D
		p = ik
		q = do
		goto e
	}
	tZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t1 = m.G9
	t2 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[504])))
	if t0 != t1 {
		goto cT
	}
	t3 = m.Env.PyDict_SetItem(m, D, il, aj)
	a = m.M
	im = t3
cU:
	in = 0
	if im < in {
		dy = ik
		dz = in
		dA = aj
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < io {
		goto an
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ip
	if ip != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	iq = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[435])))
	t6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[494])))
	ir = 55
	t7 = m.G8
	aV = Fn8163(m, t7, t6, t5, D)
	a = m.M
	if aV != 0 {
		goto cV
	}
	o = D
	p = ir
	q = 0
	goto e
cO:
	tJ = m.Env.PyObject_SetItem(m, D, h7, ai)
	a = m.M
	h8 = tJ
	goto cP
cR:
	tU = m.Env.PyObject_SetItem(m, D, ie, Z)
	a = m.M
	ig = tU
	goto cS
cT:
	t4 = m.Env.PyObject_SetItem(m, D, il, aj)
	a = m.M
	im = t4
	goto cU
cV:
	t8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	is = 0
	it = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[432])))
	ua = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[494])))
	ub = m.Env.PyDict_SetItem(m, t9, ua, aV)
	a = m.M
	if ub < is {
		dy = ir
		dz = is
		dA = aV
		goto l
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iu {
		goto ao
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iv
	if iv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ao:
	iw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iw {
		goto ap
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ix
	if ix != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[457])))
	ak = Fn8159(m, ud)
	a = m.M
	if ak == 0 {
		k = b
		l = 79
		goto d
	}
	ue = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[505])))
	uf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if iz == 0 {
		goto cW
	}
	ug = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, ak, iy)
	a = m.M
	aW = ug
cX:
	if aW != 0 {
		goto cY
	}
	o = ak
	p = 79
	q = 0
	goto e
cW:
	uh = m.Env.PyObject_GetAttr(m, ak, iy)
	a = m.M
	aW = uh
	goto cX
cY:
	iA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K == 0 {
		cm = b
		cn = 79
		co = 0
		cp = aW
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iC {
		goto ar
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iD
	if iD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ar:
	iE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iE {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iE + 1
cZ:
	dp = 79
	v = Fn8164(m, K)
	a = m.M
	if v == 0 {
		pk = K
		pl = dp
		pm = 0
		pn = K
		goto cH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iF {
		goto as
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iG
	if iG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	E = Fn8165(m, v)
	a = m.M
	if E == 0 {
		o0 = K
		o1 = dp
		o2 = 0
		o3 = v
		goto S
	}
	ew = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[506])))
	ui = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[491])))
	r = Fn8162(m, E, v, iI, iI, ui, ew)
	a = m.M
	if r == ew {
		o4 = K
		o5 = dp
		o6 = ew
		o7 = v
		o8 = E
		goto R
	}
	if v == K {
		goto c0
	}
	uj = m.G1
	uk = m.Env.PyDict_SetItemString(m, r, uj+89379, K)
	a = m.M
	if !(0 <= uk) {
		C = K
		F = dp
		G = 0
		H = v
		I = r
		J = E
		goto g
	}
c0:
	iJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iJ {
		goto at
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iK
	if iK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	iL = 0
	O = m.Env.PyList_New(m, iL)
	a = m.M
	if O == 0 {
		x = 79
		y = iL
		z = v
		A = r
		B = E
		goto f
	}
	dq = 0
	iM = 80
	cx = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[507])))
	um = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[491])))
	un = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[432])))
	uo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[508])))
	aa = Fn8161(m, cx+841040, dq, ul, dq, um, un, uo)
	a = m.M
	if aa == dq {
		C = O
		F = iM
		G = dq
		H = v
		I = r
		J = E
		goto g
	}
	up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	uq = m.Env.PyList_Append(m, O, aa)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(r)+4))
	us = m.G9
	ut = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[497])))
	if ur != us {
		goto c1
	}
	uu = m.Env.PyDict_SetItem(m, r, iN, aa)
	a = m.M
	iO = uu
c2:
	if 0 <= iO {
		goto c3
	}
	C = O
	F = iM
	G = aa
	H = v
	I = r
	J = E
	goto g
c1:
	uv = m.Env.PyObject_SetItem(m, r, iN, aa)
	a = m.M
	iO = uv
	goto c2
c3:
	iP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iP {
		goto au
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iQ
	if iQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	dr = 0
	iR = 85
	cy = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[509])))
	ux = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[491])))
	uy = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[432])))
	uz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[510])))
	al = Fn8161(m, cy+841056, dr, uw, dr, ux, uy, uz)
	a = m.M
	if al == dr {
		C = O
		F = iR
		G = dr
		H = v
		I = r
		J = E
		goto g
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	uB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	uC = m.G9
	uD = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[511])))
	if uB != uC {
		goto c4
	}
	uE = m.Env.PyDict_SetItem(m, r, iS, al)
	a = m.M
	iT = uE
c5:
	if 0 <= iT {
		goto c6
	}
	C = O
	F = iR
	G = al
	H = v
	I = r
	J = E
	goto g
c4:
	uF = m.Env.PyObject_SetItem(m, r, iS, al)
	a = m.M
	iT = uF
	goto c5
c6:
	iU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iU {
		goto av
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iV
	if iV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	ds = 0
	iW = 89
	cz = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[512])))
	uH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[491])))
	uI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[432])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[513])))
	am = Fn8161(m, cz+841072, ds, uG, ds, uH, uI, uJ)
	a = m.M
	if am == ds {
		C = O
		F = iW
		G = ds
		H = v
		I = r
		J = E
		goto g
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	uM = m.G9
	uN = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[514])))
	if uL != uM {
		goto c7
	}
	uO = m.Env.PyDict_SetItem(m, r, iX, am)
	a = m.M
	iY = uO
c8:
	if 0 <= iY {
		goto c9
	}
	C = O
	F = iW
	G = am
	H = v
	I = r
	J = E
	goto g
c7:
	uP = m.Env.PyObject_SetItem(m, r, iX, am)
	a = m.M
	iY = uP
	goto c8
c9:
	iZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iZ {
		goto aw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i0
	if i0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	dt = 0
	i1 = 92
	cA = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[515])))
	uR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[491])))
	uS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[432])))
	uT = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[516])))
	an = Fn8161(m, cA+841088, dt, uQ, dt, uR, uS, uT)
	a = m.M
	if an == dt {
		C = O
		F = i1
		G = dt
		H = v
		I = r
		J = E
		goto g
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	uW = m.G9
	uX = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[517])))
	if uV != uW {
		goto da
	}
	uY = m.Env.PyDict_SetItem(m, r, i2, an)
	a = m.M
	i3 = uY
db:
	if 0 <= i3 {
		goto dc
	}
	C = O
	F = i1
	G = an
	H = v
	I = r
	J = E
	goto g
da:
	uZ = m.Env.PyObject_SetItem(m, r, i2, an)
	a = m.M
	i3 = uZ
	goto db
dc:
	i4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i4 {
		goto ax
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i5
	if i5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[506])))
	ao = Fn8163(m, E, u1, v, r)
	a = m.M
	if ao == 0 {
		C = O
		F = 79
		G = 0
		H = v
		I = r
		J = E
		goto g
	}
	u2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	Fn8166(m, O, ao)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	i8 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[432])))
	u4 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[506])))
	u5 = m.Env.PyDict_SetItem(m, u3, u4, ao)
	a = m.M
	if !(0 <= u5) {
		x = 79
		y = ao
		z = v
		A = r
		B = E
		goto f
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i9 {
		goto az
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ja
	if ja != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	jb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jb {
		goto aA
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jc
	if jc != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	jd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jd {
		goto aB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = je
	if je != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	jf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jf {
		goto aC
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jg
	if jg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	U = 1
	ex = 0
	cB = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[518])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[491])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[432])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[519])))
	aX = Fn8161(m, cB+841104, ex, u6, ex, u7, u8, u9)
	a = m.M
	if aX == 0 {
		g = b
		h = U
		i = 102
		goto b
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	jh = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[432])))
	vc = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[518])))
	vd = m.Env.PyDict_SetItem(m, vb, vc, aX)
	a = m.M
	if !(0 <= vd) {
		Q = 102
		R = aX
		S = ex
		goto h
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ji {
		goto aD
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jj
	if jj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	ey = 0
	ez = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[435])))
	jk = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[520])))
	vf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[491])))
	W = Fn8162(m, ey, ve, jk, jk, vf, ey)
	a = m.M
	if W == 0 {
		g = b
		h = U
		i = 112
		goto b
	}
	jl = 113
	cC = m.G1
	eA = 0
	vg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[521])))
	vh = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[491])))
	vi = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[432])))
	vj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[522])))
	ap = Fn8161(m, cC+841120, eA, vg, eA, vh, vi, vj)
	a = m.M
	if ap == eA {
		Q = jl
		R = W
		S = ey
		goto h
	}
	vk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	vl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	vm = m.G9
	vn = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[497])))
	if vl != vm {
		goto dd
	}
	vo = m.Env.PyDict_SetItem(m, W, jm, ap)
	a = m.M
	jn = vo
de:
	jo = 0
	if jo <= jn {
		goto df
	}
	x = jl
	y = 0
	z = W
	A = jo
	B = ap
	goto f
dd:
	vp = m.Env.PyObject_SetItem(m, W, jm, ap)
	a = m.M
	jn = vp
	goto de
df:
	jp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jp {
		goto aE
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jq
	if jq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	jr = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[435])))
	vr = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[520])))
	js = 112
	vs = m.G8
	aY = Fn8163(m, vs, vr, vq, W)
	a = m.M
	if aY == 0 {
		pg = js
		ph = W
		goto N
	}
	vt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jt = 0
	ju = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[432])))
	vv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[520])))
	vw = m.Env.PyDict_SetItem(m, vu, vv, aY)
	a = m.M
	if !(jt <= vw) {
		x = js
		y = 0
		z = W
		A = jt
		B = aY
		goto f
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jv {
		goto aF
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jw
	if jw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aF:
	jx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jx {
		goto aG
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jy
	if jy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	eB = 0
	eC = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[435])))
	jz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[523])))
	vy = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[491])))
	n = Fn8162(m, eB, vx, jz, jz, vy, eB)
	a = m.M
	if n == 0 {
		g = b
		h = U
		i = 118
		goto b
	}
	jA = 119
	cD = m.G1
	eD = 0
	vz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[524])))
	vA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[491])))
	vB = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[432])))
	vC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[525])))
	aq = Fn8161(m, cD+841136, eD, vz, eD, vA, vB, vC)
	a = m.M
	if aq == eD {
		Q = jA
		R = n
		S = eB
		goto h
	}
	vD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vF = m.G9
	vG = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[497])))
	if vE != vF {
		goto dg
	}
	vH = m.Env.PyDict_SetItem(m, n, jB, aq)
	a = m.M
	jC = vH
dh:
	jD = 0
	if jD <= jC {
		goto di
	}
	x = jA
	y = 0
	z = n
	A = jD
	B = aq
	goto f
dg:
	vI = m.Env.PyObject_SetItem(m, n, jB, aq)
	a = m.M
	jC = vI
	goto dh
di:
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jE {
		goto aH
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	if jF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	jG = 126
	du = 0
	cE = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[526])))
	vK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[491])))
	vL = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[432])))
	vM = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[527])))
	ar = Fn8161(m, cE+841152, du, vJ, du, vK, vL, vM)
	a = m.M
	if ar == du {
		Q = jG
		R = n
		S = du
		goto h
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vP = m.G9
	vQ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[528])))
	if vO != vP {
		goto dj
	}
	vR = m.Env.PyDict_SetItem(m, n, jH, ar)
	a = m.M
	jI = vR
dk:
	jJ = 0
	if jJ <= jI {
		goto dl
	}
	x = jG
	y = 0
	z = n
	A = jJ
	B = ar
	goto f
dj:
	vS = m.Env.PyObject_SetItem(m, n, jH, ar)
	a = m.M
	jI = vS
	goto dk
dl:
	jK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jK {
		goto aI
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jL
	if jL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	jM = 155
	eE = 0
	cF = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[529])))
	vU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[491])))
	vV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[432])))
	vW = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[530])))
	as = Fn8161(m, cF+841168, 8, vT, eE, vU, vV, vW)
	a = m.M
	if as == eE {
		Q = jM
		R = n
		S = eE
		goto h
	}
	vX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	vY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vZ = m.G9
	v0 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[531])))
	if vY != vZ {
		goto dm
	}
	v1 = m.Env.PyDict_SetItem(m, n, jN, as)
	a = m.M
	jO = v1
dn:
	jP = 0
	if jP <= jO {
		goto do
	}
	x = jM
	y = 0
	z = n
	A = jP
	B = as
	goto f
dm:
	v2 = m.Env.PyObject_SetItem(m, n, jN, as)
	a = m.M
	jO = v2
	goto dn
do:
	jQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jQ {
		goto aJ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jR
	if jR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	jS = 213
	eF = 0
	cG = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[532])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[491])))
	v5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[432])))
	v6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[533])))
	at = Fn8161(m, cG+841184, 8, v3, eF, v4, v5, v6)
	a = m.M
	if at == eF {
		Q = jS
		R = n
		S = eF
		goto h
	}
	v7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	v8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v9 = m.G9
	wa = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[534])))
	if v8 != v9 {
		goto dp
	}
	wb = m.Env.PyDict_SetItem(m, n, jT, at)
	a = m.M
	jU = wb
dq:
	jV = 0
	if jV <= jU {
		goto dr
	}
	x = jS
	y = 0
	z = n
	A = jV
	B = at
	goto f
dp:
	wc = m.Env.PyObject_SetItem(m, n, jT, at)
	a = m.M
	jU = wc
	goto dq
dr:
	jW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jW {
		goto aK
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jX
	if jX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aK:
	jY = 248
	eG = 0
	cH = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[535])))
	we = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[491])))
	wf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[432])))
	wg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[536])))
	au = Fn8161(m, cH+841200, 8, wd, eG, we, wf, wg)
	a = m.M
	if au == eG {
		Q = jY
		R = n
		S = eG
		goto h
	}
	wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wj = m.G9
	wk = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[537])))
	if wi != wj {
		goto ds
	}
	wl = m.Env.PyDict_SetItem(m, n, jZ, au)
	a = m.M
	j0 = wl
dt:
	j1 = 0
	if j1 <= j0 {
		goto du
	}
	x = jY
	y = 0
	z = n
	A = j1
	B = au
	goto f
ds:
	wm = m.Env.PyObject_SetItem(m, n, jZ, au)
	a = m.M
	j0 = wm
	goto dt
du:
	j2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j2 {
		goto aL
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j3
	if j3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	j4 = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[435])))
	wo = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[523])))
	j5 = 118
	wp = m.G8
	aZ = Fn8163(m, wp, wo, wn, n)
	a = m.M
	if aZ == 0 {
		pg = j5
		ph = n
		goto N
	}
	wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	j6 = 0
	j7 = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[432])))
	ws = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[523])))
	wt = m.Env.PyDict_SetItem(m, wr, ws, aZ)
	a = m.M
	if !(j6 <= wt) {
		x = j5
		y = 0
		z = n
		A = j6
		B = aZ
		goto f
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j8 {
		goto aM
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j9
	if j9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aM:
	ka = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ka {
		goto aN
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kb
	if kb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[458])))
	av = Fn8159(m, wv)
	a = m.M
	if av == 0 {
		g = b
		h = U
		i = 262
		goto b
	}
	ww = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[538])))
	wx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if kd == 0 {
		goto dv
	}
	wy = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, av, kc)
	a = m.M
	b0 = wy
dw:
	if b0 != 0 {
		goto dx
	}
	ke = 0
	c = 262
	d = ke
	e = av
	f = ke
	goto a
dv:
	wz = m.Env.PyObject_GetAttr(m, av, kc)
	a = m.M
	b0 = wz
	goto dw
dx:
	kf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kf {
		goto aO
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kg
	if kg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aO:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wB
	b1 = Fn8160(m, b0, b+52, -2147483647, kh)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ki {
		goto aP
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kj
	if kj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aP:
	if b1 == 0 {
		g = b
		h = U
		i = 262
		goto b
	}
	kk = 0
	kl = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[432])))
	wD = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[540])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, b1)
	a = m.M
	if !(kk <= wE) {
		Q = 262
		R = b1
		S = kk
		goto h
	}
	km = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < km {
		goto aQ
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kn
	if kn != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aQ:
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[458])))
	aw = Fn8159(m, wG)
	a = m.M
	if aw == 0 {
		g = b
		h = U
		i = 263
		goto b
	}
	wH = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[538])))
	wI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if kp == 0 {
		goto dy
	}
	wJ = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, aw, ko)
	a = m.M
	a0 = wJ
dz:
	if a0 != 0 {
		goto dA
	}
	cm = b
	cn = 263
	co = 0
	cp = aw
	goto p
dy:
	wK = m.Env.PyObject_GetAttr(m, aw, ko)
	a = m.M
	a0 = wK
	goto dz
dA:
	kq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kq {
		goto aR
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kr
	if kr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aR:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eH
	eI = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wM
	a1 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[542])))
	if a1 == eH {
		kx = a0
		goto dB
	}
	ks = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ks {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ks + 1
dC:
	b2 = m.Env.PyObject_Vectorcall(m, a0, b+52, int32(-2147483647), a1)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kt {
		goto aS
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ku
	if ku != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kv {
		goto aT
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kw
	if kw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if b2 != 0 {
		goto dD
	}
	kx = 0
dB:
	ci = 263
	cj = 0
	ck = kx
	cl = eH
	goto k
dD:
	ky = 0
	kz = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[432])))
	wO = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[543])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, b2)
	a = m.M
	if !(ky <= wP) {
		Q = 263
		R = b2
		S = ky
		goto h
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kA {
		goto aU
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kB
	if kB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	wQ = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[460])))
	ax = Fn8159(m, wR)
	a = m.M
	if ax == 0 {
		g = b
		h = U
		i = 264
		goto b
	}
	wS = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[544])))
	wT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if kD == 0 {
		goto dE
	}
	wU = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, ax, kC)
	a = m.M
	b3 = wU
dF:
	if b3 != 0 {
		goto dG
	}
	cm = b
	cn = 264
	co = 0
	cp = ax
	goto p
dE:
	wV = m.Env.PyObject_GetAttr(m, ax, kC)
	a = m.M
	b3 = wV
	goto dF
dG:
	kE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kE {
		goto aV
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kF
	if kF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kG
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wX
	b4 = Fn8160(m, b3, b+52, -2147483647, kG)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kH {
		goto aW
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kI
	if kI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aW:
	if b4 == 0 {
		g = b
		h = U
		i = 264
		goto b
	}
	kJ = 0
	kK = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[432])))
	wZ = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[545])))
	w0 = m.Env.PyDict_SetItem(m, wY, wZ, b4)
	a = m.M
	if !(kJ <= w0) {
		Q = 264
		R = b4
		S = kJ
		goto h
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kL {
		goto aX
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = kM
	if kM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aX:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		g = b
		h = U
		i = 265
		goto b
	}
	kN = 0
	kO = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[432])))
	w2 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[546])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, b5)
	a = m.M
	if !(kN <= w3) {
		Q = 265
		R = b5
		S = kN
		goto h
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kP {
		goto aY
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kQ
	if kQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aY:
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		g = b
		h = U
		i = 266
		goto b
	}
	kR = 0
	kS = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[432])))
	w5 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[547])))
	w6 = m.Env.PyDict_SetItem(m, w4, w5, b6)
	a = m.M
	if !(kR <= w6) {
		Q = 266
		R = b6
		S = kR
		goto h
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kT {
		goto aZ
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kU
	if kU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aZ:
	kV = 0
	b7 = m.Env.PySet_New(m, kV)
	a = m.M
	if b7 == 0 {
		g = b
		h = U
		i = 267
		goto b
	}
	kW = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[432])))
	w8 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[548])))
	w9 = m.Env.PyDict_SetItem(m, w7, w8, b7)
	a = m.M
	if !(0 <= w9) {
		Q = 267
		R = b7
		S = kV
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kX {
		goto a0
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kY
	if kY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a0:
	eJ = 0
	cI = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[549])))
	xb = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[491])))
	xc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[432])))
	xd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[550])))
	a2 = Fn8161(m, cI+841216, eJ, xa, eJ, xb, xc, xd)
	a = m.M
	if a2 == 0 {
		g = b
		h = U
		i = 270
		goto b
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	kZ = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[432])))
	xg = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[549])))
	xh = m.Env.PyDict_SetItem(m, xf, xg, a2)
	a = m.M
	if !(0 <= xh) {
		Q = 270
		R = a2
		S = eJ
		goto h
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k0 {
		goto a1
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k1
	if k1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	b8 = 0
	cJ = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[551])))
	xj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[491])))
	xk = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[432])))
	xl = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[552])))
	a3 = Fn8161(m, cJ+841232, b8, xi, b8, xj, xk, xl)
	a = m.M
	if a3 == 0 {
		g = b
		h = U
		i = 274
		goto b
	}
	xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	k2 = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[432])))
	xo = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[551])))
	xp = m.Env.PyDict_SetItem(m, xn, xo, a3)
	a = m.M
	if !(0 <= xp) {
		k3 = 0
		x = 274
		y = k3
		z = a3
		A = k3
		B = b8
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k4 {
		goto a2
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k5
	if k5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	xq = m.G20
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xr
	u = 1
	L = m.Env.PyTuple_FromArray(m, b+48, u)
	a = m.M
	if L == 0 {
		g = b
		h = u
		i = 278
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k6 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k6 + 1
dH:
	dv = 278
	N = Fn8164(m, L)
	a = m.M
	if N == 0 {
		x = dv
		y = L
		z = L
		A = 0
		B = b8
		goto f
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k7 {
		goto a3
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k8
	if k8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	V = Fn8165(m, N)
	a = m.M
	if V == 0 {
		x = dv
		y = 0
		z = L
		A = N
		B = b8
		goto f
	}
	eK = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[553])))
	xs = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[491])))
	xt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[554])))
	P = Fn8162(m, V, N, k9, k9, xs, xt)
	a = m.M
	if P == 0 {
		x = dv
		y = V
		z = L
		A = N
		B = b8
		goto f
	}
	if N == L {
		goto dI
	}
	xu = m.G1
	xv = m.Env.PyDict_SetItemString(m, P, xu+89379, L)
	a = m.M
	if !(0 <= xv) {
		x = dv
		y = V
		z = L
		A = N
		B = P
		goto f
	}
dI:
	la = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < la {
		goto a4
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lb
	if lb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a4:
	ab = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ab == 0 {
		c = 278
		d = V
		e = N
		f = P
		goto a
	}
	cK = m.G1
	lc = 0
	xw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[555])))
	xx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[491])))
	xy = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[432])))
	xz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[556])))
	ac = Fn8161(m, cK+841248, lc, xw, lc, xx, xy, xz)
	a = m.M
	if ac == 0 {
		x = 281
		y = V
		z = ab
		A = N
		B = P
		goto f
	}
	xA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	xB = m.Env.PyList_Append(m, ab, ac)
	a = m.M
	xC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xD = m.G9
	xE = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[497])))
	if xC != xD {
		goto dJ
	}
	xF = m.Env.PyDict_SetItem(m, P, ld, ac)
	a = m.M
	le = xF
dK:
	if 0 <= le {
		goto dL
	}
	C = ac
	F = 281
	G = V
	H = ab
	I = N
	J = P
	goto g
dJ:
	xG = m.Env.PyObject_SetItem(m, P, ld, ac)
	a = m.M
	le = xG
	goto dK
dL:
	lf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lf {
		goto a5
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lg
	if lg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a5:
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[553])))
	ay = Fn8163(m, V, xI, N, P)
	a = m.M
	if ay == 0 {
		x = 278
		y = V
		z = ab
		A = N
		B = P
		goto f
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Fn8166(m, ab, ay)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lh {
		goto a6
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = li
	if li != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a6:
	lj = 0
	lk = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[432])))
	xL = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[553])))
	xM = m.Env.PyDict_SetItem(m, xK, xL, ay)
	a = m.M
	if !(lj <= xM) {
		C = ay
		F = 278
		G = V
		H = lj
		I = N
		J = P
		goto g
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ll {
		goto a7
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lm
	if lm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	ln = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ln {
		goto a8
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lo
	if lo != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	lp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lp {
		goto a9
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lq
	if lq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a9:
	lr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lr {
		goto ba
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ls
	if ls != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ba:
	cL = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[557])))
	xO = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[491])))
	xP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[432])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[558])))
	az = Fn8161(m, cL+841264, 8, xN, 0, xO, xP, xQ)
	a = m.M
	if az == 0 {
		g = b
		h = u
		i = 286
		goto b
	}
	xR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	xS = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = eL
	lt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lt {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = lt + 1
dM:
	lu = 0
	lv = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[432])))
	xU = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[557])))
	xV = m.Env.PyDict_SetItem(m, xT, xU, az)
	a = m.M
	if !(lu <= xV) {
		c = 286
		d = lu
		e = az
		f = 0
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lw {
		goto bb
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lx
	if lx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	cM = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[559])))
	xX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[491])))
	xY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[432])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[560])))
	aA = Fn8161(m, cM+841280, 8, xW, 0, xX, xY, xZ)
	a = m.M
	if aA == 0 {
		g = b
		h = u
		i = 299
		goto b
	}
	x0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	x1 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = eM
	ly = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ly {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = ly + 1
dN:
	lz = 0
	lA = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[432])))
	x3 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[559])))
	x4 = m.Env.PyDict_SetItem(m, x2, x3, aA)
	a = m.M
	if !(lz <= x4) {
		c = 299
		d = lz
		e = aA
		f = 0
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lB {
		goto bc
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lC
	if lC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bc:
	eN = 0
	cN = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[562])))
	x6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[491])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[432])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[563])))
	a4 = Fn8161(m, cN+841296, eN, x5, eN, x6, x7, x8)
	a = m.M
	if a4 == 0 {
		g = b
		h = u
		i = 310
		goto b
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	lD = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[432])))
	yb = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[562])))
	yc = m.Env.PyDict_SetItem(m, ya, yb, a4)
	a = m.M
	if !(0 <= yc) {
		c = 310
		d = eN
		e = a4
		f = 0
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lE {
		goto bd
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lF
	if lF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bd:
	eO = 0
	cO = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[564])))
	ye = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[491])))
	yf = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[432])))
	yg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[565])))
	a5 = Fn8161(m, cO+841312, eO, yd, eO, ye, yf, yg)
	a = m.M
	if a5 == 0 {
		g = b
		h = u
		i = 320
		goto b
	}
	yh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	lG = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[432])))
	yj = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[564])))
	yk = m.Env.PyDict_SetItem(m, yi, yj, a5)
	a = m.M
	if !(0 <= yk) {
		c = 320
		d = eO
		e = a5
		f = 0
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lH {
		goto be
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lI
	if lI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
be:
	eP = 0
	cP = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[566])))
	ym = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[491])))
	yn = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[432])))
	yo = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[567])))
	a6 = Fn8161(m, cP+841328, eP, yl, eP, ym, yn, yo)
	a = m.M
	if a6 == 0 {
		g = b
		h = u
		i = 364
		goto b
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	lJ = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[432])))
	yr = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[566])))
	ys = m.Env.PyDict_SetItem(m, yq, yr, a6)
	a = m.M
	if !(0 <= ys) {
		c = 364
		d = eP
		e = a6
		f = 0
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lK {
		goto bf
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lL
	if lL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bf:
	eQ = 0
	cQ = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[568])))
	yu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[491])))
	yv = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[432])))
	yw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[569])))
	a7 = Fn8161(m, cQ+841344, eQ, yt, eQ, yu, yv, yw)
	a = m.M
	if a7 == 0 {
		g = b
		h = u
		i = 368
		goto b
	}
	yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lM = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[432])))
	yz = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[568])))
	yA = m.Env.PyDict_SetItem(m, yy, yz, a7)
	a = m.M
	if !(0 <= yA) {
		c = 368
		d = eQ
		e = a7
		f = 0
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lN {
		goto bg
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lO
	if lO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bg:
	eR = 0
	cR = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[570])))
	yC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[491])))
	yD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[432])))
	yE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[571])))
	a8 = Fn8161(m, cR+841360, eR, yB, eR, yC, yD, yE)
	a = m.M
	if a8 == 0 {
		g = b
		h = u
		i = 383
		goto b
	}
	yF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lP = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[432])))
	yH = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[570])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, a8)
	a = m.M
	if !(0 <= yI) {
		c = 383
		d = eR
		e = a8
		f = 0
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lQ {
		goto bh
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lR
	if lR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bh:
	b9 = 0
	cS = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[572])))
	yK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[491])))
	yL = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[432])))
	yM = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[573])))
	a9 = Fn8161(m, cS+841376, b9, yJ, b9, yK, yL, yM)
	a = m.M
	if a9 == 0 {
		g = b
		h = u
		i = 387
		goto b
	}
	yN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	lS = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[432])))
	yP = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[572])))
	yQ = m.Env.PyDict_SetItem(m, yO, yP, a9)
	a = m.M
	if !(0 <= yQ) {
		c = 387
		d = 0
		e = a9
		f = b9
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lT {
		goto bi
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lU
	if lU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bi:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		g = b
		h = u
		i = 395
		goto b
	}
	cT = 395
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[485])))
	aB = Fn8159(m, yS)
	a = m.M
	if aB == 0 {
		c = cT
		d = 0
		e = t
		f = b9
		goto a
	}
	yT = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[574])))
	yU = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if lW == 0 {
		goto dO
	}
	yV = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, aB, lV)
	a = m.M
	ad = yV
dP:
	if ad != 0 {
		goto dQ
	}
	c = cT
	d = aB
	e = t
	f = b9
	goto a
dO:
	yW = m.Env.PyObject_GetAttr(m, aB, lV)
	a = m.M
	ad = yW
	goto dP
dQ:
	lX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lX {
		goto bj
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lY
	if lY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bj:
	yX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[575])))
	yY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	l1 = *(*int32)(unsafe.Add(a, uint32(yY)+72))
	if l1 == 0 {
		goto dR
	}
	yZ = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ad, lZ)
	a = m.M
	aC = yZ
dS:
	if aC != 0 {
		goto dT
	}
	c = cT
	d = 0
	e = t
	f = ad
	goto a
dR:
	y0 = m.Env.PyObject_GetAttr(m, ad, lZ)
	a = m.M
	aC = y0
	goto dS
dT:
	l2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l2 {
		goto bk
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l3
	if l3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bk:
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[566])))
	ca = Fn8159(m, y2)
	a = m.M
	if ca == 0 {
		c = cT
		d = aC
		e = t
		f = b9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	cb = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cb == 0 {
		c = cT
		d = aC
		e = t
		f = ca
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < l4 {
		goto bl
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = l5
	if l5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bl:
	l6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l6 {
		goto bm
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = l7
	if l7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bm:
	l8 = 0
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[576])))
	y5 = m.Env.PyDict_SetItem(m, t, y4, cb)
	a = m.M
	if y5 < l8 {
		pd = cb
		pe = l8
		goto O
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < l9 {
		goto bn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ma
	if ma != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bn:
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[473])))
	aD = Fn8159(m, y7)
	a = m.M
	if aD == 0 {
		mb = 0
		c = 396
		d = mb
		e = t
		f = mb
		goto a
	}
	y8 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[574])))
	y9 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	md = *(*int32)(unsafe.Add(a, uint32(y9)+72))
	if md == 0 {
		goto dU
	}
	za = m.T0[md].(func(*base.Module, int32, int32) int32)(m, aD, mc)
	a = m.M
	ae = za
dV:
	if ae != 0 {
		goto dW
	}
	bp = aD
	bq = 396
	br = 0
	bs = t
	goto j
dU:
	zb = m.Env.PyObject_GetAttr(m, aD, mc)
	a = m.M
	ae = zb
	goto dV
dW:
	me = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < me {
		goto bo
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mf
	if mf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bo:
	zc = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[577])))
	zd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(zd)+72))
	if mh == 0 {
		goto dX
	}
	ze = m.T0[mh].(func(*base.Module, int32, int32) int32)(m, ae, mg)
	a = m.M
	aE = ze
dY:
	if aE != 0 {
		goto dZ
	}
	c = 396
	d = 0
	e = t
	f = ae
	goto a
dX:
	zf = m.Env.PyObject_GetAttr(m, ae, mg)
	a = m.M
	aE = zf
	goto dY
dZ:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mi {
		goto bp
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mj
	if mj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bp:
	mk = 0
	ml = 396
	zg = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[570])))
	cc = Fn8159(m, zh)
	a = m.M
	if cc == 0 {
		mm = 0
		C = aE
		F = ml
		G = mm
		H = mk
		I = t
		J = mm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	cd = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cd == 0 {
		C = aE
		F = ml
		G = 0
		H = mk
		I = t
		J = cc
		goto g
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mn {
		goto bq
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mo
	if mo != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bq:
	mp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mp {
		goto br
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = mq
	if mq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
br:
	mr = 0
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[578])))
	zk = m.Env.PyDict_SetItem(m, t, zj, cd)
	a = m.M
	if !(mr <= zk) {
		c = 395
		d = cd
		e = t
		f = mr
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ms {
		goto bs
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = mt
	if mt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bs:
	mu = 0
	eS = 397
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[553])))
	ba = Fn8159(m, zm)
	a = m.M
	if ba == 0 {
		c = eS
		d = 0
		e = t
		f = mu
		goto a
	}
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[572])))
	ce = Fn8159(m, zo)
	a = m.M
	if ce == 0 {
		c = eS
		d = ba
		e = t
		f = mu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	cf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cf == 0 {
		c = eS
		d = ba
		e = t
		f = ce
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mv {
		goto bt
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mw
	if mw != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bt:
	mx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mx {
		goto bu
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = my
	if my != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bu:
	mz = 0
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[579])))
	zr = m.Env.PyDict_SetItem(m, t, zq, cf)
	a = m.M
	if zr < mz {
		pd = cf
		pe = mz
		goto O
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mA {
		goto bv
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mB
	if mB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bv:
	mC = 0
	mD = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[432])))
	zt = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[580])))
	zu = m.Env.PyDict_SetItem(m, zs, zt, t)
	a = m.M
	if !(mC <= zu) {
		c = 394
		d = mC
		e = t
		f = 0
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mE {
		goto bw
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mF
	if mF != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bw:
	eT = 0
	cU = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[581])))
	zw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[491])))
	zx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[432])))
	zy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[582])))
	bb = Fn8161(m, cU+841392, eT, zv, eT, zw, zx, zy)
	a = m.M
	if bb == 0 {
		g = b
		h = u
		i = 401
		goto b
	}
	zz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mG = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[432])))
	zB = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[581])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, bb)
	a = m.M
	if !(0 <= zC) {
		c = 401
		d = eT
		e = bb
		f = 0
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mH {
		goto bx
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mI
	if mI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bx:
	eU = 0
	cV = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[583])))
	zE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[491])))
	zF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[432])))
	zG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[584])))
	bc = Fn8161(m, cV+841408, eU, zD, eU, zE, zF, zG)
	a = m.M
	if bc == 0 {
		g = b
		h = u
		i = 413
		goto b
	}
	zH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	mJ = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[432])))
	zJ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[583])))
	zK = m.Env.PyDict_SetItem(m, zI, zJ, bc)
	a = m.M
	if !(0 <= zK) {
		c = 413
		d = eU
		e = bc
		f = 0
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mK {
		goto by
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mL
	if mL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
by:
	eV = 0
	cW = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[585])))
	zM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[491])))
	zN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[432])))
	zO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[586])))
	bd = Fn8161(m, cW+841424, eV, zL, eV, zM, zN, zO)
	a = m.M
	if bd == 0 {
		g = b
		h = u
		i = 423
		goto b
	}
	zP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mM = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[432])))
	zR = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[585])))
	zS = m.Env.PyDict_SetItem(m, zQ, zR, bd)
	a = m.M
	if !(0 <= zS) {
		c = 423
		d = eV
		e = bd
		f = 0
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mN {
		goto bz
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mO
	if mO != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bz:
	eW = 0
	cX = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[587])))
	zU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[491])))
	zV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[432])))
	zW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[588])))
	be = Fn8161(m, cX+841440, eW, zT, eW, zU, zV, zW)
	a = m.M
	if be == 0 {
		g = b
		h = u
		i = 444
		goto b
	}
	zX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	mP = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[432])))
	zZ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[587])))
	z0 = m.Env.PyDict_SetItem(m, zY, zZ, be)
	a = m.M
	if !(0 <= z0) {
		c = 444
		d = eW
		e = be
		f = 0
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mQ {
		goto bA
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mR
	if mR != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bA:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		g = b
		h = u
		i = 462
		goto b
	}
	mS = 0
	cY = 462
	z1 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[589])))
	z3 = m.G33
	z4 = m.Env.PyDict_SetItem(m, w, z2, z3)
	a = m.M
	if !(mS <= z4) {
		c = cY
		d = 0
		e = w
		f = mS
		goto a
	}
	mT = 0
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[590])))
	z7 = m.G27
	z8 = m.Env.PyDict_SetItem(m, w, z6, z7)
	a = m.M
	if !(mT <= z8) {
		c = cY
		d = 0
		e = w
		f = mT
		goto a
	}
	mU = 0
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[591])))
	Ab = m.G25
	Ac = m.Env.PyDict_SetItem(m, w, Aa, Ab)
	a = m.M
	if !(mU <= Ac) {
		c = cY
		d = 0
		e = w
		f = mU
		goto a
	}
	eX = 0
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[592])))
	Af = m.G58
	Ag = m.Env.PyDict_SetItem(m, w, Ae, Af)
	a = m.M
	if !(eX <= Ag) {
		c = cY
		d = 0
		e = w
		f = eX
		goto a
	}
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[593])))
	cg = Fn8159(m, Ai)
	a = m.M
	if cg == 0 {
		c = cY
		d = 0
		e = w
		f = eX
		goto a
	}
	mV = 0
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[594])))
	Al = m.Env.PyDict_SetItem(m, w, Ak, cg)
	a = m.M
	if !(mV <= Al) {
		bp = cg
		bq = 462
		br = mV
		bs = w
		goto j
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mW {
		goto bB
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mX
	if mX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bB:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[482])))
	aF = Fn8159(m, An)
	a = m.M
	if aF == 0 {
		mY = 0
		c = 463
		d = mY
		e = w
		f = mY
		goto a
	}
	Ao = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[595])))
	Ap = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if m0 == 0 {
		goto d0
	}
	Aq = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, aF, mZ)
	a = m.M
	bf = Aq
d1:
	if bf != 0 {
		goto d2
	}
	bp = aF
	bq = 463
	br = 0
	bs = w
	goto j
d0:
	Ar = m.Env.PyObject_GetAttr(m, aF, mZ)
	a = m.M
	bf = Ar
	goto d1
d2:
	m1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < m1 {
		goto bC
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = m2
	if m2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	m3 = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[596])))
	Au = m.Env.PyDict_SetItem(m, w, At, bf)
	a = m.M
	if !(m3 <= Au) {
		c = 462
		d = m3
		e = w
		f = bf
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < m4 {
		goto bD
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = m5
	if m5 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bD:
	dw = 0
	m6 = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[432])))
	Aw = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[597])))
	Ax = m.Env.PyDict_SetItem(m, Av, Aw, w)
	a = m.M
	if !(dw <= Ax) {
		c = 461
		d = dw
		e = w
		f = 0
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < m7 {
		goto bE
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = m8
	if m8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bE:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		g = b
		h = u
		i = 466
		goto b
	}
	m9 = 466
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[473])))
	aG = Fn8159(m, Az)
	a = m.M
	if aG == 0 {
		c = m9
		d = dw
		e = s
		f = 0
		goto a
	}
	AA = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[598])))
	AB = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(AB)+72))
	if nb == 0 {
		goto d3
	}
	AC = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, aG, na)
	a = m.M
	bg = AC
d4:
	if bg == 0 {
		c = m9
		d = dw
		e = s
		f = aG
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nc {
		goto bF
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nd
	if nd != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bF:
	ne = 0
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[599])))
	AG = m.Env.PyDict_SetItem(m, s, AF, bg)
	a = m.M
	if AG < ne {
		fa = bg
		fb = ne
		goto q
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nf {
		goto bG
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ng
	if ng != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bG:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[473])))
	aH = Fn8159(m, AI)
	a = m.M
	if aH != 0 {
		goto d5
	}
	nh = 0
	c = 466
	d = nh
	e = s
	f = nh
	goto a
d3:
	AD = m.Env.PyObject_GetAttr(m, aG, na)
	a = m.M
	bg = AD
	goto d4
d5:
	AJ = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[600])))
	AK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if nj == 0 {
		goto d6
	}
	AL = m.T0[nj].(func(*base.Module, int32, int32) int32)(m, aH, ni)
	a = m.M
	bh = AL
d7:
	if bh != 0 {
		goto d8
	}
	bp = aH
	bq = 466
	br = 0
	bs = s
	goto j
d6:
	AM = m.Env.PyObject_GetAttr(m, aH, ni)
	a = m.M
	bh = AM
	goto d7
d8:
	nk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nk {
		goto bH
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nl
	if nl != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bH:
	eY = 466
	AN = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[601])))
	AP = m.Env.PyDict_SetItem(m, s, AO, bh)
	a = m.M
	if !(0 <= AP) {
		c = eY
		d = 0
		e = s
		f = bh
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nm {
		goto bI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nn
	if nn != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bI:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[473])))
	aI = Fn8159(m, AR)
	a = m.M
	if aI == 0 {
		c = eY
		d = 0
		e = s
		f = 0
		goto a
	}
	AS = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[602])))
	AT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	np = *(*int32)(unsafe.Add(a, uint32(AT)+72))
	if np == 0 {
		goto d9
	}
	AU = m.T0[np].(func(*base.Module, int32, int32) int32)(m, aI, no)
	a = m.M
	bi = AU
ea:
	if bi != 0 {
		goto eb
	}
	c = eY
	d = 0
	e = s
	f = aI
	goto a
d9:
	AV = m.Env.PyObject_GetAttr(m, aI, no)
	a = m.M
	bi = AV
	goto ea
eb:
	nq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nq {
		goto bJ
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nr
	if nr != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bJ:
	ns = 0
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[603])))
	AY = m.Env.PyDict_SetItem(m, s, AX, bi)
	a = m.M
	if AY < ns {
		fa = bi
		fb = ns
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nt {
		goto bK
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nu
	if nu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bK:
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[473])))
	aJ = Fn8159(m, A0)
	a = m.M
	if aJ == 0 {
		nv = 0
		c = 467
		d = nv
		e = s
		f = nv
		goto a
	}
	A1 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[604])))
	A2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(A2)+72))
	if nx == 0 {
		goto ec
	}
	A3 = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, aJ, nw)
	a = m.M
	bj = A3
ed:
	if bj == 0 {
		pc = aJ
		goto P
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ny {
		goto bL
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nz
	if nz != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bL:
	nA = 0
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[605])))
	A7 = m.Env.PyDict_SetItem(m, s, A6, bj)
	a = m.M
	if nA <= A7 {
		goto ee
	}
	c = 466
	d = nA
	e = s
	f = bj
	goto a
ec:
	A4 = m.Env.PyObject_GetAttr(m, aJ, nw)
	a = m.M
	bj = A4
	goto ed
ee:
	nB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nB {
		goto bM
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nC
	if nC != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bM:
	eZ = 467
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[473])))
	aK = Fn8159(m, A9)
	a = m.M
	if aK == 0 {
		c = eZ
		d = 0
		e = s
		f = 0
		goto a
	}
	Ba = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[606])))
	Bb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(Bb)+72))
	if nE == 0 {
		goto ef
	}
	Bc = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, aK, nD)
	a = m.M
	bk = Bc
eg:
	if bk != 0 {
		goto eh
	}
	c = eZ
	d = 0
	e = s
	f = aK
	goto a
ef:
	Bd = m.Env.PyObject_GetAttr(m, aK, nD)
	a = m.M
	bk = Bd
	goto eg
eh:
	nF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nF {
		goto bN
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nG
	if nG != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bN:
	nH = 0
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[607])))
	Bg = m.Env.PyDict_SetItem(m, s, Bf, bk)
	a = m.M
	if Bg < nH {
		fa = bk
		fb = nH
		goto q
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nI {
		goto bO
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nJ
	if nJ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bO:
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[473])))
	aL = Fn8159(m, Bi)
	a = m.M
	if aL == 0 {
		o9 = eZ
		pa = s
		goto Q
	}
	Bj = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[608])))
	Bk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Bk)+72))
	if nL == 0 {
		goto ei
	}
	Bl = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, aL, nK)
	a = m.M
	bl = Bl
ej:
	if bl == 0 {
		pc = aL
		goto P
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nM {
		goto bP
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nN
	if nN != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bP:
	nO = 0
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[609])))
	Bp = m.Env.PyDict_SetItem(m, s, Bo, bl)
	a = m.M
	if nO <= Bp {
		goto ek
	}
	c = 466
	d = nO
	e = s
	f = bl
	goto a
ei:
	Bm = m.Env.PyObject_GetAttr(m, aL, nK)
	a = m.M
	bl = Bm
	goto ej
ek:
	nP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nP {
		goto bQ
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nQ
	if nQ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bQ:
	nR = 0
	nS = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[432])))
	Br = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[610])))
	Bs = m.Env.PyDict_SetItem(m, Bq, Br, s)
	a = m.M
	if !(nR <= Bs) {
		c = 465
		d = nR
		e = s
		f = 0
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nT {
		goto bR
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nU
	if nU != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bR:
	e0 = 0
	e1 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[435])))
	nV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[611])))
	Bu = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[491])))
	j = Fn8162(m, e0, Bt, nV, nV, Bu, e0)
	a = m.M
	if j == 0 {
		g = b
		h = u
		i = 471
		goto b
	}
	nW = 472
	cZ = m.G1
	nX = 0
	Bv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[612])))
	Bw = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[491])))
	Bx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[432])))
	By = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[613])))
	aM = Fn8161(m, cZ+841456, nX, Bv, nX, Bw, Bx, By)
	a = m.M
	if aM == 0 {
		c = nW
		d = 0
		e = j
		f = e0
		goto a
	}
	Bz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	BA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BB = m.G9
	BC = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[497])))
	if BA != BB {
		goto el
	}
	BD = m.Env.PyDict_SetItem(m, j, nY, aM)
	a = m.M
	nZ = BD
em:
	if 0 <= nZ {
		goto en
	}
	c = nW
	d = 0
	e = j
	f = aM
	goto a
el:
	BE = m.Env.PyObject_SetItem(m, j, nY, aM)
	a = m.M
	nZ = BE
	goto em
en:
	n0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < n0 {
		goto bS
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = n1
	if n1 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bS:
	e2 = 0
	n2 = 477
	c0 = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[614])))
	BG = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[491])))
	BH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[432])))
	BI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[615])))
	aN = Fn8161(m, c0+841472, e2, BF, e2, BG, BH, BI)
	a = m.M
	if aN == 0 {
		c = n2
		d = 0
		e = j
		f = e2
		goto a
	}
	BJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	BK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BL = m.G9
	BM = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[616])))
	if BK != BL {
		goto eo
	}
	BN = m.Env.PyDict_SetItem(m, j, n3, aN)
	a = m.M
	n4 = BN
ep:
	if 0 <= n4 {
		goto eq
	}
	c = n2
	d = 0
	e = j
	f = aN
	goto a
eo:
	BO = m.Env.PyObject_SetItem(m, j, n3, aN)
	a = m.M
	n4 = BO
	goto ep
eq:
	n5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n5 {
		goto bT
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n6
	if n6 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bT:
	e3 = 0
	n7 = 483
	c1 = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[617])))
	BQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[491])))
	BR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[432])))
	BS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[618])))
	aO = Fn8161(m, c1+841488, e3, BP, e3, BQ, BR, BS)
	a = m.M
	if aO == 0 {
		c = n7
		d = 0
		e = j
		f = e3
		goto a
	}
	BT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	BU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	BV = m.G9
	BW = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[619])))
	if BU != BV {
		goto er
	}
	BX = m.Env.PyDict_SetItem(m, j, n8, aO)
	a = m.M
	n9 = BX
es:
	if 0 <= n9 {
		goto et
	}
	c = n7
	d = 0
	e = j
	f = aO
	goto a
er:
	BY = m.Env.PyObject_SetItem(m, j, n8, aO)
	a = m.M
	n9 = BY
	goto es
et:
	oa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oa {
		goto bU
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ob
	if ob != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bU:
	e4 = 0
	oc = 497
	c2 = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[620])))
	B0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[491])))
	B1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[432])))
	B2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[621])))
	aP = Fn8161(m, c2+841504, e4, BZ, e4, B0, B1, B2)
	a = m.M
	if aP == 0 {
		c = oc
		d = 0
		e = j
		f = e4
		goto a
	}
	B3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	B4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B5 = m.G9
	B6 = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[622])))
	if B4 != B5 {
		goto eu
	}
	B7 = m.Env.PyDict_SetItem(m, j, od, aP)
	a = m.M
	oe = B7
ev:
	if 0 <= oe {
		goto ew
	}
	c = oc
	d = 0
	e = j
	f = aP
	goto a
eu:
	B8 = m.Env.PyObject_SetItem(m, j, od, aP)
	a = m.M
	oe = B8
	goto ev
ew:
	of = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < of {
		goto bV
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = og
	if og != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	e5 = 0
	oh = 504
	c3 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[623])))
	Ca = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[491])))
	Cb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[432])))
	Cc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[624])))
	aQ = Fn8161(m, c3+841520, e5, B9, e5, Ca, Cb, Cc)
	a = m.M
	if aQ == 0 {
		c = oh
		d = 0
		e = j
		f = e5
		goto a
	}
	Cd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	Ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Cf = m.G9
	Cg = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[625])))
	if Ce != Cf {
		goto ex
	}
	Ch = m.Env.PyDict_SetItem(m, j, oi, aQ)
	a = m.M
	oj = Ch
ey:
	if 0 <= oj {
		goto ez
	}
	c = oh
	d = 0
	e = j
	f = aQ
	goto a
ex:
	Ci = m.Env.PyObject_SetItem(m, j, oi, aQ)
	a = m.M
	oj = Ci
	goto ey
ez:
	ok = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ok {
		goto bW
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ol
	if ol != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bW:
	e6 = 0
	om = 518
	c4 = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[626])))
	Ck = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[491])))
	Cl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[432])))
	Cm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[627])))
	aR = Fn8161(m, c4+841536, e6, Cj, e6, Ck, Cl, Cm)
	a = m.M
	if aR == 0 {
		c = om
		d = 0
		e = j
		f = e6
		goto a
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Cp = m.G9
	Cq = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[628])))
	if Co != Cp {
		goto eA
	}
	Cr = m.Env.PyDict_SetItem(m, j, on, aR)
	a = m.M
	oo = Cr
eB:
	if 0 <= oo {
		goto eC
	}
	c = om
	d = 0
	e = j
	f = aR
	goto a
eA:
	Cs = m.Env.PyObject_SetItem(m, j, on, aR)
	a = m.M
	oo = Cs
	goto eB
eC:
	op = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < op {
		goto bX
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oq
	if oq != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bX:
	e7 = 0
	or = 535
	c5 = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[629])))
	Cu = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[491])))
	Cv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[432])))
	Cw = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[630])))
	aS = Fn8161(m, c5+841552, e7, Ct, e7, Cu, Cv, Cw)
	a = m.M
	if aS == 0 {
		c = or
		d = 0
		e = j
		f = e7
		goto a
	}
	Cx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	Cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Cz = m.G9
	CA = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[631])))
	if Cy != Cz {
		goto eD
	}
	CB = m.Env.PyDict_SetItem(m, j, os, aS)
	a = m.M
	ot = CB
eE:
	if 0 <= ot {
		goto eF
	}
	c = or
	d = 0
	e = j
	f = aS
	goto a
eD:
	CC = m.Env.PyObject_SetItem(m, j, os, aS)
	a = m.M
	ot = CC
	goto eE
eF:
	ou = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ou {
		goto bY
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ov
	if ov != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bY:
	e8 = 0
	ow = 584
	c6 = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[632])))
	CE = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[491])))
	CF = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[432])))
	CG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[633])))
	aT = Fn8161(m, c6+841568, e8, CD, e8, CE, CF, CG)
	a = m.M
	if aT == 0 {
		c = ow
		d = 0
		e = j
		f = e8
		goto a
	}
	CH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	CI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	CJ = m.G9
	CK = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[634])))
	if CI != CJ {
		goto eG
	}
	CL = m.Env.PyDict_SetItem(m, j, ox, aT)
	a = m.M
	oy = CL
eH:
	if 0 <= oy {
		goto eI
	}
	c = ow
	d = 0
	e = j
	f = aT
	goto a
eG:
	CM = m.Env.PyObject_SetItem(m, j, ox, aT)
	a = m.M
	oy = CM
	goto eH
eI:
	oz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oz {
		goto bZ
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oA
	if oA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bZ:
	oB = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[435])))
	CO = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[611])))
	oC = 471
	CP = m.G8
	bm = Fn8163(m, CP, CO, CN, j)
	a = m.M
	if bm == 0 {
		o9 = oC
		pa = j
		goto Q
	}
	CQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	oD = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[432])))
	CS = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[611])))
	CT = m.Env.PyDict_SetItem(m, CR, CS, bm)
	a = m.M
	if !(0 <= CT) {
		c = oC
		d = 0
		e = j
		f = bm
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oE {
		goto b0
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oF
	if oF != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b0:
	oG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oG {
		goto b1
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oH
	if oH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b1:
	oI = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[432])))
	CV = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[635])))
	CW = m.G5
	CX = m.Env.PyDict_SetItem(m, CU, CV, CW)
	a = m.M
	if !(0 <= CX) {
		g = b
		h = u
		i = 615
		goto b
	}
	c7 = m.G1
	oJ = 0
	CY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[634])))
	CZ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[491])))
	C0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[432])))
	C1 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[636])))
	bn = Fn8161(m, c7+841584, oJ, CY, oJ, CZ, C0, C1)
	a = m.M
	if bn == 0 {
		g = b
		h = u
		i = 618
		goto b
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	oK = 0
	oL = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[432])))
	C4 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[634])))
	C5 = m.Env.PyDict_SetItem(m, C3, C4, bn)
	a = m.M
	if !(oK <= C5) {
		c = 618
		d = oK
		e = bn
		f = 0
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oM {
		goto b2
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oN
	if oN != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b2:
	e9 = 0
	c8 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[637])))
	C7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[491])))
	C8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[432])))
	C9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[638])))
	bo = Fn8161(m, c8+841600, e9, C6, e9, C7, C8, C9)
	a = m.M
	if bo == 0 {
		g = b
		h = u
		i = 629
		goto b
	}
	Da = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	oO = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[432])))
	Dc = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[637])))
	Dd = m.Env.PyDict_SetItem(m, Db, Dc, bo)
	a = m.M
	if !(0 <= Dd) {
		c = 629
		d = e9
		e = bo
		f = 0
		goto a
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oP {
		goto b3
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oQ
	if oQ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b3:
	oR = 642
	De = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[518])))
	c9 = Fn8159(m, Df)
	a = m.M
	if c9 == 0 {
		g = b
		h = u
		i = oR
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	dx = Fn8160(m, c9, b+52, -2147483648, 0)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oS {
		goto b4
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = oT
	if oT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
b4:
	if dx == 0 {
		g = b
		h = u
		i = oR
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < oU {
		goto b5
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oV
	if oV != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
b5:
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		goto c
	}
	oW = 0
	oX = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[432])))
	Dh = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[639])))
	Di = m.Env.PyDict_SetItem(m, Dg, Dh, ch)
	a = m.M
	if !(oW <= Di) {
		c = 1
		d = oW
		e = ch
		f = 0
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oY {
		af = b
		goto i
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = oZ
	if oZ != 0 {
		af = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	af = b
	goto i
ca:
	Dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dq != 0 {
		af = g
		goto i
	}
	Dr = m.G1
	Ds = m.G3
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	m.Env.PyErr_SetString(m, Dt, Dr+8422)
	a = m.M
	af = g
	goto i
cc:
	pG = 0
	goto cd
}
