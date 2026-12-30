//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p20"
	"unsafe"
)

func Fn231(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 753072+a, int32(0), int32(93460))
	return
}
func Fn4997(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, s2, b, s3, hA, s4, s5, s6, hB, hC, b3, aT, hD, hE, hF, hG int32
	var hH, hI, c2, s7, s8, s9, ta, c3, hJ, c4, hK, tb, c5, tc, b4, c6 int32
	var td, hL, c7, hM, hN, c8, hO, hP, c9, I, bb, hQ, hR, da, te, tf int32
	var aU, b5, az, tg, th, hS, hT, ti, hU, hV, db, bc, tj, tk, dc, dd int32
	var b6, de, b7, b8, df, dg, b9, dh, tl, tm, hW, hX, ca, tn, cb, hY int32
	var hZ, to, h0, h1, di, cc, h2, h3, h4, dj, h5, h6, h7, h8, h9, dk int32
	var tp, tq, tr, ia, ib, bd, dl, dm, ts, tt, tu, dn, ic, id, ie, tv int32
	var be, bf, ig, ih, ii, ij, ik, tw, il, tx, ty, im, tz, tA, in, bg int32
	var io, ip, iq, ir, tB, tC, do, tD, tE, tF, is, dp, it, iu, iv, iw int32
	var ix, tG, dq, tH, tI, tJ, tK, iy, dr, tL, tM, tN, tO, ds, tP, tQ int32
	var iz, iA, tR, tS, ab, dt, iB, tT, iC, tU, iD, tV, iE, tW, iF, du int32
	var tX, dv, cd, tY, tZ, ce, iG, bh, iH, t0, t1, t2, dw, iI, iJ, cf int32
	var iK, t3, ac, t4, cg, dx, t5, iL, dy, iM, t6, t7, t8, dz, iN, iO int32
	var dA, dB, iP, iQ, iR, dC, t9, ua, ub, ch, bi, iS, iT, iU, dD, iV int32
	var uc, ud, ue, dE, iW, iX, dF, uf, dG, bj, ug, uh, ui, dH, iY, iZ int32
	var dI, dJ, i0, i1, i2, i3, uj, ci, uk, cj, dK, ul, i4, dL, bk, um int32
	var un, uo, dM, i5, i6, dN, dO, i7, i8, i9, ja, up, ck, uq, cl, dP int32
	var ur, jb, dQ, bl, us, ut, uu, dR, jc, jd, dS, dT, je, jf, jg, jh int32
	var uv, cm, uw, cn, dU, ux, ji, dV, bm, uy, uz, uA, dW, jj, jk, dX int32
	var dY, jl, jm, jn, jo, uB, R, uC, co, dZ, uD, jp, d0, jq, uE, uF int32
	var uG, d1, jr, js, d2, d3, jt, ju, jv, cp, uH, uI, uJ, uK, cq, aA int32
	var d4, jw, jx, jy, d5, jz, uL, uM, uN, d6, jA, jB, d7, uO, d8, jC int32
	var uP, uQ, uR, d9, jD, jE, ea, uS, eb, bn, uT, uU, uV, ec, jF, jG int32
	var ed, ee, jH, jI, jJ, jK, uW, cr, uX, cs, ef, uY, jL, eg, bo, uZ int32
	var u0, u1, eh, jM, jN, jO, ei, jP, jQ, u2, u3, bp, u4, jR, u5, jS int32
	var u6, u7, ej, aq, jT, ek, jU, jV, el, u8, u9, va, vb, jW, em, jX int32
	var jY, ct, jZ, vc, vd, cu, ve, j0, en, j1, vf, vg, vh, eo, j2, j3 int32
	var ep, j4, j5, j6, vi, vj, cv, vk, j7, eq, j8, vl, vm, vn, er, j9 int32
	var ka, es, kb, kc, kd, et, vo, vp, ar, ke, vq, vr, vs, vt, kf, kg int32
	var vu, cw, kh, ki, kj, eu, vv, vw, ev, cx, kk, kl, km, vx, vy, vz int32
	var ew, kn, ko, ex, kp, vA, vB, cy, vC, kq, ey, kr, vD, vE, vF, ez int32
	var ks, kt, ku, eA, kv, kw, cz, vG, vH, vI, vJ, cA, eB, kx, ky, kz int32
	var eC, kA, vK, vL, vM, eD, kB, kC, eE, vN, eF, kD, vO, vP, vQ, eG int32
	var kE, kF, eH, vR, eI, kG, vS, vT, vU, eJ, kH, kI, eK, kJ, kK, bq int32
	var br, kL, cB, vV, vW, eL, kM, vX, vY, vZ, eM, kN, kO, kP, kQ, v0 int32
	var eN, v1, eO, v2, kR, eP, v3, v4, v5, eQ, kS, kT, eR, kU, kV, kW int32
	var kX, v6, eS, v7, eT, v8, kY, eU, v9, wa, wb, eV, kZ, k0, eW, k1 int32
	var k2, cC, wc, wd, we, ad, wf, k3, wg, wh, wi, wj, eX, k4, cD, wk int32
	var aV, k5, k6, wl, wm, wn, k7, k8, k9, wo, eY, eZ, wp, aB, wq, la int32
	var aW, wr, ws, wt, lb, lc, ld, le, lf, wu, e0, e1, wv, aC, ww, lg int32
	var aX, wx, wy, wz, lh, li, lj, lk, wA, e2, wB, wC, wD, wE, wF, wG int32
	var e3, wH, wI, e4, e5, aD, as, aE, wJ, wK, wL, wM, bs, wN, wO, wP int32
	var wQ, wR, cE, wS, wT, wU, wV, ll, wW, wX, wY, wZ, e6, w0, w1, w2 int32
	var w3, e7, w4, w5, w6, w7, w8, w9, xa, e8, lm, ln, e9, lo, lp, cF int32
	var lq, xb, lr, ls, ae, cG, fa, lt, lu, cH, xc, fb, lv, xd, lw, xe int32
	var k, xf, fc, lx, xg, xh, xi, cI, ly, lz, xj, xk, lA, lB, lC, xl int32
	var xm, lD, lE, xn, xo, lF, lG, lH, xp, xq, lI, lJ, xr, xs, lK, lL int32
	var lM, xt, xu, lN, lO, xv, xw, lP, lQ, lR, xx, xy, lS, lT, xz, xA int32
	var lU, lV, lW, xB, xC, lX, lY, xD, xE, xF, xG, fd, fe, xH, D, cJ int32
	var ff, xI, xJ, aF, xK, xL, aY, cK, fg, xM, xN, aG, lZ, bt, l1, l2 int32
	var l3, l4, l5, l6, l7, xO, aZ, l8, l9, ma, mb, xP, xQ, xR, mc, md int32
	var fh, me, mf, mg, mh, fi, mi, mj, fj, fk, mk, ml, mm, fl, xS, mn int32
	var xT, mo, mp, fm, mq, mr, xU, xV, xW, ms, mt, xX, xY, xZ, x0, mu int32
	var mv, x1, x2, x3, x4, mw, mx, x5, x6, x7, x8, my, mz, x9, ya, yb int32
	var yc, fn, yd, ye, yf, mA, mB, yg, yh, mC, mD, fo, mE, mF, fp, yi int32
	var yj, yk, mG, yl, ym, yn, yo, mH, mI, fq, yp, yq, mJ, mK, mL, yr int32
	var ys, mM, mN, yt, yu, fr, yv, fs, yw, aH, mO, yx, mP, yy, mQ, mR int32
	var ft, mS, mT, fu, fv, yz, yA, yB, mU, yC, yD, mV, mW, aI, fw, mX int32
	var mY, fx, yE, yF, yG, mZ, yH, yI, yJ, yK, m0, m1, cL, cM, yL, yM int32
	var a0, yN, yO, yP, aJ, m2, yQ, yR, m3, m4, m5, m6, fy, fz, yS, yT int32
	var yU, m7, yV, yW, m8, m9, fA, na, nb, fB, nc, yX, yY, yZ, y0, fC int32
	var y1, y2, y3, fD, nd, ne, fE, y4, a1, fF, nf, ng, bu, nh, a2, ni int32
	var y5, y6, y7, nj, nk, fG, nl, nm, nn, fH, no, np, nq, fI, bv, nr int32
	var ns, y8, y9, za, nt, nu, zb, zc, zd, ze, fJ, bw, zf, zg, zh, zi int32
	var fK, zj, zk, fL, nv, fM, nw, nx, a3, ny, zl, zm, zn, zo, fN, nz int32
	var nA, fO, zp, zq, cN, a4, fP, nB, zr, nC, y, fQ, fR, nD, nE, fS int32
	var fT, nF, nG, zs, fU, fV, nH, zt, zu, zv, cO, nI, nJ, fW, fX, S int32
	var bx, nK, nL, zw, zx, zy, nM, nN, zz, zA, zB, zC, fY, by, zD, zE int32
	var zF, zG, af, zH, fZ, nO, f0, nP, nQ, f1, zI, zJ, zK, nR, zL, zM int32
	var nS, nT, nU, nV, zN, nW, zO, zP, zQ, aK, zR, nX, nY, zS, zT, zU int32
	var nZ, n0, f2, n1, n2, f3, n3, n4, n5, n6, f4, f5, zV, n7, zW, d int32
	var f6, f7, n8, n9, zX, zY, zZ, oa, ob, z0, z1, z2, z3, f8, oc, ag int32
	var aL, od, z4, z5, z6, oe, of, z7, z8, z9, Aa, og, oh, Ab, Ac, Ad int32
	var Ae, oi, oj, Af, Ag, Ah, Ai, ok, ol, Aj, Ak, Al, Am, f9, bz, An int32
	var Ao, Ap, Aq, X, Ar, ga, om, gb, on, gc, oo, op, gd, oq, or, As int32
	var At, Au, os, Av, Aw, ot, ou, ov, ow, ox, ah, oy, oz, Ax, Ay, Az int32
	var oA, bA, AA, AB, AC, AD, ge, AE, AF, bB, AG, AH, AI, oB, oC, AJ int32
	var AK, oD, oE, gf, oF, oG, oH, gg, oI, T, a5, oJ, AL, AM, AN, oK int32
	var oL, AO, AP, AQ, AR, oM, oN, AS, AT, AU, AV, oO, oP, AW, AX, AY int32
	var AZ, gh, bC, A0, A1, A2, A3, ai, A4, gi, oQ, gj, oR, oS, A5, A6 int32
	var A7, oT, A8, A9, oU, oV, oW, oX, bD, G, oY, oZ, Ba, Bb, Bc, o0 int32
	var o1, Bd, Be, Bf, o2, o3, Bg, Bh, Bi, o4, o5, Bj, Bk, Bl, o6, bE int32
	var Bm, Bn, Bo, Bp, gk, Bq, Br, bF, Bs, Bt, Bu, o7, o8, Bv, Bw, o9 int32
	var pa, gl, pb, pc, pd, gm, pe, bG, gn, pf, Bx, By, Bz, gp, bH, BA int32
	var BB, BC, BD, aj, BE, gq, pg, gr, ph, pi, BF, BG, BH, pj, BI, BJ int32
	var pk, pl, pm, pn, po, ak, pp, pq, BK, BL, BM, bI, BN, BO, BP, BQ int32
	var gs, pr, BR, BS, bJ, BT, BU, BV, ps, pt, BW, BX, pu, pv, gt, pw int32
	var px, py, pz, BY, BZ, B0, gu, B1, pA, cP, pB, B2, B3, B4, B5, gv int32
	var pC, pD, pE, pF, pG, pH, gw, B6, pI, B7, c, B8, B9, pJ, pK, pL int32
	var Ca, Cb, pM, pN, Cc, Cd, pO, pP, pQ, Ce, Cf, pR, pS, gx, pT, l int32
	var a6, pU, Cg, Ch, Ci, pV, pW, Cj, Ck, Cl, Cm, pX, gy, Cn, Co, Cp int32
	var Cq, H, pY, pZ, Cr, Cs, Ct, p0, p1, Cu, Cv, Cw, p2, p3, Cx, Cy int32
	var Cz, p4, p5, CA, CB, CC, p6, p7, CD, CE, CF, p8, p9, CG, CH, CI int32
	var gz, bK, CJ, CK, CL, CM, gA, CN, qa, gB, qb, CO, qc, qd, gC, qe int32
	var qf, qg, qh, CP, CQ, CR, qi, qj, CS, CT, qk, ql, gD, qm, qn, gE int32
	var gF, cQ, qo, qp, CU, CV, CW, gG, bL, CX, CY, CZ, C0, al, C1, gH int32
	var qq, gI, qr, qs, C2, C3, C4, qt, C5, C6, qu, qv, qw, qx, gJ, U int32
	var qy, qz, C7, C8, C9, qA, qB, Da, Db, Dc, qC, qD, Dd, De, Df, qE int32
	var qF, Dg, Dh, Di, gK, bM, Dj, Dk, Dl, Dm, gL, Dn, Do, bN, Dp, Dq int32
	var Dr, qG, qH, Ds, Dt, qI, qJ, gM, qK, qL, gN, gO, cR, qM, qN, Du int32
	var Dv, Dw, gP, bO, Dx, Dy, Dz, DA, am, DB, gQ, qO, gR, qP, qQ, DC int32
	var DD, DE, qR, DF, DG, qS, qT, qU, qV, gS, V, qW, qX, DH, DI, DJ int32
	var qY, qZ, DK, DL, DM, q0, q1, DN, DO, DP, q2, q3, DQ, DR, DS, gT int32
	var bP, DT, DU, DV, DW, gU, DX, DY, bQ, DZ, D0, D1, q4, q5, D2, D3 int32
	var q6, q7, gV, q8, q9, gW, gX, aM, ra, rb, D4, D5, D6, rc, rd, D7 int32
	var D8, D9, Ea, re, rf, Eb, Ec, Ed, Ee, rg, rh, Ef, Eg, Eh, Ei, gY int32
	var bR, Ej, Ek, El, Em, an, En, gZ, ri, g0, rj, rk, Eo, Ep, Eq, rl int32
	var Er, Es, rm, rn, ro, rp, g1, at, rq, rr, Et, Eu, Ev, g2, bS, Ew int32
	var Ex, Ey, Ez, g3, EA, EB, bT, EC, ED, EE, rs, rt, EF, EG, ru, rv int32
	var g4, rw, rx, g5, g6, cS, ry, rz, EH, EI, EJ, g7, bU, EK, EL, EM int32
	var EN, ao, EO, g8, rA, g9, rB, rC, EP, EQ, ER, rD, ES, ET, rE, rF int32
	var rG, rH, ha, au, rI, rJ, EU, EV, EW, hb, bV, EX, EY, EZ, E0, hc int32
	var E1, E2, bW, E3, E4, E5, rK, rL, E6, E7, rM, rN, hd, rO, rP, he int32
	var hf, cT, hg, rQ, E8, E9, Fa, bX, Fb, Fc, Fd, Fe, ap, Ff, hh, rR int32
	var hi, rS, rT, Fg, Fh, Fi, rU, Fj, Fk, rV, rW, rX, rY, rZ, Fl, Fm int32
	var Fn, aN, r0, Fo, r1, r2, Fp, Fq, Fr, r3, r4, r5, r6, r7, r8, a7 int32
	var r9, sa, sb, Fs, Ft, Fu, sc, sd, se, sf, bY, E, F, sg, bZ, aO int32
	var b0, b1, b2, z, A, B, C, sh, a8, a9, ba, si, sj, sk, sl, u int32
	var v, w, x, sm, J, K, L, av, aw, sn, hj, hk, hl, hm, so, sp int32
	var sq, sr, ss, st, hn, su, sv, sw, sx, ho, sy, sz, sA, n, o, p int32
	var q, sB, aP, aQ, hp, hq, hr, hs, r, s, t, ht, Y, aR, aS, hu int32
	var hv, hw, sC, sD, sE, sF, Fv, Fw, Fx, hx, sG, sH, sI, cU, cV, cW int32
	var ax, ay, cX, e, f, g, h, i, j, cY, sJ, sK, N, O, P, Z int32
	var Q, aa, cZ, sL, sM, c0, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var Fy, sX, Fz, FA, hy, sY, c1, FB, sZ, s0, FC, FD, FE, FF, FG, FH int32
	var s1, hz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tb, xH, y1, zj, zH, zR, Ar, AE, A4, Bq, BE, BR, B1, CN, C1, Dn
	_, _, _, _, _, _, _, _ = DB, DX, En, EA, EO, E1, Ff, Fo
	W = 0
	s2 = m.G0
	b = s2 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	s3 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[0])))
	if hA == W {
		goto b7
	}
	if hA == l0 {
		hz = W
		goto aa
	}
	s4 = m.G1
	s5 = m.G6
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	m.Env.PyErr_SetString(m, s6, s4+85162)
	a = m.M
	hz = -1
aa:
	m.G0 = b + 288
	return hz
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hB + 1
b8:
	hC = m.G1
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[0]))) = l0
	b3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1]))) = b3
	aT = 1
	if b3 == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hD {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hD + 1
b9:
	hE = m.G1
	hF = m.Env.PyImport_AddModuleRef(m, hE+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[2]))) = hF
	if hF == 0 {
		goto z
	}
	hG = m.G1
	hH = m.Env.PyImport_AddModuleRef(m, hG+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[3]))) = hH
	if hH == 0 {
		goto z
	}
	hI = 0
	c2 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[0])))
	s8 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[2])))
	s9 = m.Env.PyObject_SetAttrString(m, s7, c2+71284, s8)
	a = m.M
	if s9 < hI {
		ax = hI
		ay = aT
		goto j
	}
	ta = m.G7
	c3 = *(*int32)(unsafe.Add(a, uint32(ta)))
	if c3&-65536 == 51314688 {
		goto ab
	}
	hJ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c3) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c3)>>(uint(hJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4 + 12429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4 + 38923
	hK = b + 80
	tb = m.Env.PyOS_snprintf(m, hK, int32(200), c4+58098, b+hJ)
	a = m.M
	c5 = 0
	tc = m.Env.PyErr_WarnEx(m, c5, hK, int32(1))
	a = m.M
	if c5 <= tc {
		goto ab
	}
	b4 = 0
	e = c5
	f = b4
	g = b4
	h = 1
	i = b4
	j = b4
a:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cY == 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sJ {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sK
	if sK != 0 {
		N = e
		O = f
		P = g
		Z = h
		Q = i
		aa = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	N = e
	O = f
	P = g
	Z = h
	Q = i
	aa = j
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cZ == 0 {
		goto A
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < sL {
		goto A
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = sM
	if sM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
A:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c0 == 0 {
		goto B
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sN {
		goto B
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = sO
	if sO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	sP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sP {
		goto C
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sQ
	if sQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if O == 0 {
		goto D
	}
	sR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sR {
		goto D
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sS
	if sS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	sT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sT {
		goto E
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sU
	if sU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if P == 0 {
		goto F
	}
	sV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sV {
		goto F
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sW
	if sW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	Fy = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[0])))
	if sX == 0 {
		goto ca
	}
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[1])))
	if aa^1|base.B2i32(FA == 0) != 0 {
		c1 = sX
		goto cb
	}
	hy = m.G1
	Fn5010(m, hy+12424, Z, hy+1176)
	a = m.M
	sY = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[0])))
	if sY == 0 {
		goto k
	}
	c1 = sY
cb:
	FB = m.G1
	*(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[0]))) = 0
	sZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < sZ {
		goto k
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = s0
	if s0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
k:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[0])))
	if FH != 0 {
		goto cc
	}
	s1 = -1
cd:
	hz = s1
	goto aa
j:
	cX = 0
	e = ax
	f = cX
	g = cX
	h = ay
	i = cX
	j = cX
	goto a
z:
	ax = 0
	ay = aT
	goto j
ab:
	c6 = 0
	td = m.G1
	hL = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[4]))) = hL
	if hL == c6 {
		ax = c6
		ay = aT
		goto j
	}
	c7 = 0
	hM = m.G1
	hN = m.Env.PyBytes_FromStringAndSize(m, hM+89434, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[5]))) = hN
	if hN == c7 {
		ax = c7
		ay = aT
		goto j
	}
	c8 = 0
	hO = m.G1
	hP = m.Env.PyUnicode_FromStringAndSize(m, hO+89434, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6]))) = hP
	if hP == c8 {
		ax = c8
		ay = aT
		goto j
	}
	c9 = 0
	I = m.Env.PyBytes_FromStringAndSize(m, c9, int32(3878))
	a = m.M
	if I == c9 {
		ax = c9
		ay = aT
		goto j
	}
	bb = I + 16
	hQ = 0
	hR = hQ
	da = hQ
ce:
	te = m.G1
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te+376112+da))))
	aU = hR
	b5 = tf | 65280
	az = da + 1
cf:
	if b5&1 == 0 {
		goto cg
	}
	tg = m.G1
	th = int32(*(*uint8)(unsafe.Add(a, uint32(tg+376112+az))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aU))) = uint8(th)
	hS = 1
	b7 = aU + hS
	b8 = az + hS
ch:
	if 3878 <= uint32(b7) {
		goto ci
	}
	if b5&512 == 0 {
		hR = b7
		da = b8
		goto ce
	}
	aU = b7
	b5 = int32(uint32(b5) >> 1)
	az = b8
	goto cf
ci:
	if b8 != 2482 {
		goto cj
	}
	df = 0
	dg = df
	b9 = df
	dh = df
ck:
	tl = m.G1
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(tl+375232+b9))))
	hW = tm & 127
	hX = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dg, hW, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	if ca == hX {
		cb = ca
		goto ac
	}
	if uint32(dh) < 27 {
		cb = ca
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cb = tn
ac:
	if cb != 0 {
		goto cl
	}
	hY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hY {
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hZ
	if hZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	ax = 0
	ay = 1
	goto j
cg:
	hT = az + 2
	ti = m.G1
	hU = ti + 376112 + az
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU))))
	db = hV & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(hU+1))))
	if hV <= -1 {
		goto cm
	}
	dc = hT
	dd = db
	b6 = bc
ad:
	de = b6 + 3
	if de == 0 {
		goto cn
	}
	base.MemoryCopy(m, bb+aU, bb+(aU-(dd+b6))+-3, de)
cn:
	b7 = de + aU
	b8 = dc
	goto ch
cm:
	if !(base.I32_extend8_s(bc) < 0) {
		dc = hT
		dd = bc<<2&384 + db
		b6 = bc & 31
		goto ad
	}
	tj = m.G1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(tj+376112+az+2))))
	dc = az + 3
	dd = bc<<7&16256 + db
	b6 = tk
	goto ad
x:
	cW = 0
	e = cW
	f = cU
	g = cW
	h = cV
	i = cW
	j = cW
	goto a
ae:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ax = 0
	ay = sI
	goto j
cj:
	Fv = m.G1
	Fw = m.G6
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+57320)
	a = m.M
	hx = 1
	sG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sG {
		cU = 0
		cV = hx
		goto x
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sH
	if sH != 0 {
		cU = 0
		cV = hx
		goto x
	}
	sI = hx
	goto ae
co:
	di = h0
	cc = -88
cp:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+376016+cc+88))))
	h4 = m.Env.PyBytes_FromStringAndSize(m, bb+di, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h2+798356+cc+1060))) = h4
	if h4 != 0 {
		goto cq
	}
	dj = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		cU = 0
		cV = dj
		goto x
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		cU = 0
		cV = dj
		goto x
	}
	sI = dj
	goto ae
cl:
	to = m.G1
	*(*int32)(unsafe.Add(a, uint32(to+798356+b9+196))) = cb
	h0 = dg + hW
	h1 = dh + 1
	if h1 != 194 {
		dg = h0
		b9 = b9 + 4
		dh = h1
		goto ck
	}
	goto co
cr:
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		goto af
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	dk = 196
cs:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp+798356+dk)))
	tr = m.Env.PyObject_Hash(m, tq)
	a = m.M
	if tr == -1 {
		goto w
	}
	ia = dk + 4
	if ia != 1060 {
		dk = ia
		goto cs
	}
	ib = m.G1
	bd = 0
	dl = ib + 799416
	dm = ib + 378588
ct:
	if 6 < uint32(bd) {
		goto cu
	}
	ts = m.G1
	tt = int32(*(*int8)(unsafe.Add(a, uint32(ts+378595+bd))))
	dn = tt
ag:
	ic = m.Env.PyLong_FromLong(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic
	if ic == 0 {
		goto w
	}
	id = bd + 1
	if id != 10 {
		bd = id
		dl = dl + 4
		dm = dm + 2
		goto ct
	}
	ie = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ie == 0 {
		goto y
	}
	tv = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, tv+80167, int32(9))
	a = m.M
	if be == 0 {
		goto y
	}
	bf = m.Env.PyObject_GetItem(m, ie, be)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto ah
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ah:
	if bf == 0 {
		goto y
	}
	ii = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ij {
		goto ai
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ik
	if ik != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ai:
	if ii == -1 {
		goto y
	}
	tw = m.G1
	*(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[7]))) = ii
cv:
	im = 0
	tz = m.Env.PyErr_Occurred(m)
	a = m.M
	if tz != 0 {
		Y = im
		goto h
	}
	tA = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = tA
	in = 1
	bg = m.Env.PyTuple_Pack(m, in, b)
	a = m.M
	if bg == 0 {
		goto cw
	}
	io = m.G1
	ip = Fn4998(m, 0, io+667904, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[8]))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		do = ip
		goto cx
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ir
	if ir != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cy:
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[8])))
	do = tC
cx:
	if do != 0 {
		is = do
		goto cz
	}
cw:
	tD = m.Env.PyErr_Occurred(m)
	a = m.M
	if tD != 0 {
		aR = im
		aS = in
		goto n
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[8])))
	is = tF
cz:
	dp = 0
	it = m.G1
	iu = Fn4998(m, is, it+667992, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[9]))) = iu
	if iu == dp {
		goto cA
	}
	iv = m.G1
	iw = 0
	ix = Fn4998(m, iw, iv+668012, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[10]))) = ix
	if ix != 0 {
		goto cB
	}
cA:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG != 0 {
		Y = dp
		goto h
	}
cB:
	dq = 0
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		Y = dq
		goto h
	}
	tI = m.Env.PyErr_Occurred(m)
	a = m.M
	if tI != 0 {
		Y = dq
		goto h
	}
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[11])))
	if tK == 0 {
		goto aj
	}
	iy = 0
	dr = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[0])))
	tM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[12])))
	tN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[13])))
	tO = m.Env.PyObject_SetAttr(m, tL, tM, tN)
	a = m.M
	if iy <= tO {
		goto aj
	}
	hu = 0
	hv = iy
	hw = 1
ak:
	sC = hu
	sD = hv
	sE = hw
	sF = 0
cC:
	e = sC
	f = sD
	g = 0
	h = sE
	i = sF
	j = 1
	goto a
cq:
	h7 = cc + 4
	if h7 != 0 {
		di = di + h3
		cc = h7
		goto cp
	}
	goto cr
cu:
	if bd == 9 {
		dn = 1048576
		goto ag
	}
	tu = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dn = tu
	goto ag
n:
	hu = aR
	hv = 0
	hw = aS
	goto ak
y:
	il = 1
	tx = m.G1
	*(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[7]))) = il
	ty = m.Env.PyErr_Occurred(m)
	a = m.M
	if ty == 0 {
		goto cv
	}
	aR = 0
	aS = il
	goto n
h:
	aR = Y
	aS = 1
	goto n
aj:
	ds = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ds == 0 {
		Y = dq
		goto h
	}
	tP = m.G1
	tQ = m.Env.PyDict_GetItemString(m, ds, tP+12429)
	a = m.M
	if tQ != 0 {
		goto cD
	}
	iz = 0
	iA = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[0])))
	tS = m.Env.PyDict_SetItemString(m, ds, iA+12429, tR)
	a = m.M
	if tS < iz {
		Y = iz
		goto h
	}
cD:
	ab = m.G1
	dt = m.G9
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))) = dt
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[17]))) = ab + 799312
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[18]))) = ab + 799200
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19]))) = ab + 799076
	iB = 0
	tT = Fn4999(m)
	a = m.M
	if tT < iB {
		Y = iB
		goto h
	}
	iC = 0
	tU = Fn5000(m)
	a = m.M
	if tU < iC {
		Y = iC
		goto h
	}
	iD = 0
	tV = Fn5001(m)
	a = m.M
	if tV < iD {
		Y = iD
		goto h
	}
	iE = 0
	tW = Fn5002(m)
	a = m.M
	if tW < iE {
		Y = iE
		goto h
	}
	iF = 0
	du = 1
	tX = Fn5003(m)
	a = m.M
	if !(iF <= tX) {
		dv = 0
		e = iF
		f = dv
		g = dv
		h = 1
		i = dv
		j = du
		goto a
	}
	cd = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[20])))
	ce = Fn5004(m, tZ, cd, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	iG = 3
	if ce == cd {
		r = cd
		s = iG
		t = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	bh = 0
	iH = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[1])))
	t1 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[20])))
	t2 = m.Env.PyDict_SetItem(m, t0, t1, ce)
	a = m.M
	if t2 < bh {
		e = bh
		f = bh
		g = bh
		h = iG
		i = bh
		j = du
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iI {
		goto al
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iJ
	if iJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	iK = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t3
	ac = 1
	t4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[22])))
	cg = Fn5004(m, t4, b+80, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	dx = 4
	if cg == cf {
		J = cf
		K = dx
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	t5 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[21])))
	dy = Fn5005(m, cg, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	if dy == 0 {
		r = cf
		s = dx
		t = ac
		goto b
	}
	iM = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	t8 = m.Env.PyDict_SetItem(m, t7, iL, dy)
	a = m.M
	if t8 < iM {
		r = iM
		s = dx
		t = ac
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iN = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iN {
		goto am
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = iO
	if iO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
am:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iP {
		goto an
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iQ
	if iQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
an:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iR
	dC = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[25])))
	ch = Fn5004(m, ub, b+80, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	bi = 5
	if ch == iR {
		J = dA
		K = bi
		L = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[24])))
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[23])))
	dD = Fn5005(m, ch, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	if dD == 0 {
		r = dA
		s = bi
		t = ac
		goto b
	}
	iV = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[1])))
	ue = m.Env.PyDict_SetItem(m, ud, iU, dD)
	a = m.M
	if ue < iV {
		r = iV
		s = bi
		t = ac
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iW {
		goto ao
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = iX
	if iX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ao:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dG = Fn5005(m, uf, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	if dG == dF {
		r = dF
		s = bi
		t = ac
		goto b
	}
	bj = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[1])))
	ui = m.Env.PyDict_SetItem(m, uh, iT, dG)
	a = m.M
	if ui < bj {
		e = bj
		f = bj
		g = bj
		h = bi
		i = bj
		j = ac
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iY {
		goto ap
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iZ
	if iZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ap:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < i0 {
		goto aq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i1
	if i1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aq:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	i3 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uj
	ci = 1
	uk = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[27])))
	cj = Fn5004(m, uk, b+80, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	dK = 6
	if cj == i2 {
		J = dI
		K = dK
		L = ci
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	ul = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[26])))
	dL = Fn5005(m, cj, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	if dL == 0 {
		r = dI
		s = dK
		t = ci
		goto b
	}
	bk = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[1])))
	uo = m.Env.PyDict_SetItem(m, un, i4, dL)
	a = m.M
	if uo < bk {
		e = bk
		f = bk
		g = bk
		h = dK
		i = bk
		j = ci
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < i5 {
		goto ar
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = i6
	if i6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ar:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < i7 {
		goto as
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = i8
	if i8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
as:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i9
	ja = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = up
	ck = 1
	uq = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[29])))
	cl = Fn5004(m, uq, b+80, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	dP = 7
	if cl == i9 {
		J = dN
		K = dP
		L = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	ur = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[28])))
	dQ = Fn5005(m, cl, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	if dQ == 0 {
		r = dN
		s = dP
		t = ck
		goto b
	}
	bl = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	uu = m.Env.PyDict_SetItem(m, ut, jb, dQ)
	a = m.M
	if uu < bl {
		e = bl
		f = bl
		g = bl
		h = dP
		i = bl
		j = ck
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		goto at
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = jd
	if jd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
at:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	je = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < je {
		goto au
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jf
	if jf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jg
	jh = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uv
	cm = 1
	uw = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[31])))
	cn = Fn5004(m, uw, b+80, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	dU = 8
	if cn == jg {
		J = dS
		K = dU
		L = cm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	ux = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[30])))
	dV = Fn5005(m, cn, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	if dV == 0 {
		r = dS
		s = dU
		t = cm
		goto b
	}
	bm = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	uA = m.Env.PyDict_SetItem(m, uz, ji, dV)
	a = m.M
	if uA < bm {
		e = bm
		f = bm
		g = bm
		h = dU
		i = bm
		j = cm
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jj {
		goto av
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jk
	if jk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
av:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jl {
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jm
	if jm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aw:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	jo = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uB
	R = 1
	uC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[33])))
	co = Fn5004(m, uC, b+80, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	dZ = 9
	if co == jn {
		J = dX
		K = dZ
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	uD = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[32])))
	d0 = Fn5005(m, co, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	if d0 == 0 {
		r = dX
		s = dZ
		t = R
		goto b
	}
	jq = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[1])))
	uG = m.Env.PyDict_SetItem(m, uF, jp, d0)
	a = m.M
	if uG < jq {
		r = jq
		s = dZ
		t = R
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jr = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jr {
		goto ax
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = js
	if js != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ax:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jt = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ay:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jv
	cp = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	cq = Fn5004(m, uK, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	aA = 11
	if cq == jv {
		J = d2
		K = aA
		L = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	d4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[35])))
	jx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[36])))
	jy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[34])))
	d5 = Fn5005(m, cq, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	if d5 == 0 {
		r = d2
		s = aA
		t = R
		goto b
	}
	jz = 0
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[1])))
	uN = m.Env.PyDict_SetItem(m, uM, jy, d5)
	a = m.M
	if uN < jz {
		r = jz
		s = aA
		t = R
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jA {
		goto az
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = jB
	if jB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
az:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	uO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d8 = Fn5005(m, uO, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	if d8 == d7 {
		r = d7
		s = aA
		t = R
		goto b
	}
	jC = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[1])))
	uR = m.Env.PyDict_SetItem(m, uQ, jw, d8)
	a = m.M
	if uR < jC {
		r = jC
		s = aA
		t = R
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jD {
		goto aA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = jE
	if jE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aA:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eb = Fn5005(m, uS, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	if eb == ea {
		r = ea
		s = aA
		t = R
		goto b
	}
	bn = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[1])))
	uV = m.Env.PyDict_SetItem(m, uU, jx, eb)
	a = m.M
	if uV < bn {
		e = bn
		f = bn
		g = bn
		h = aA
		i = bn
		j = R
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto aB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jG
	if jG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jH {
		goto aC
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = jI
	if jI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aC:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jJ
	jK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = uW
	cr = 1
	uX = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[39])))
	cs = Fn5004(m, uX, b+80, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	ef = 12
	if cs == jJ {
		J = ed
		K = ef
		L = cr
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	uY = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[38])))
	eg = Fn5005(m, cs, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	if eg == 0 {
		r = ed
		s = ef
		t = cr
		goto b
	}
	bo = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	u1 = m.Env.PyDict_SetItem(m, u0, jL, eg)
	a = m.M
	if u1 < bo {
		e = bo
		f = bo
		g = bo
		h = ef
		i = bo
		j = cr
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jM {
		goto aD
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jN
	if jN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aD:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO
	ei = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jP {
		goto aE
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = jQ
	if jQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[20])))
	bp = Fn5006(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		goto cE
	}
	aP = jO
	aQ = 14
q:
	hp = aP
	hq = aQ
	hr = 1
aF:
	hs = 0
	N = hs
	O = hs
	P = hp
	Z = hq
	Q = hs
	aa = hr
	goto i
b:
	ht = 0
	e = ht
	f = r
	g = ht
	h = s
	i = ht
	j = t
	goto a
c:
	sB = 0
	e = n
	f = o
	g = sB
	h = p
	i = sB
	j = q
	goto a
aG:
	sA = 0
	n = sA
	o = sA
	p = sy
	q = sz
	goto c
aH:
	ho = 0
	e = ho
	f = ho
	g = sv
	h = sw
	i = ho
	j = sx
	goto a
aI:
	aR = su
	aS = 21
	goto n
G:
	n = hn
	o = 0
	p = 22
	q = 1
	goto c
aJ:
	aP = st
	aQ = 22
	goto q
aK:
	ss = 0
	e = so
	f = ss
	g = ss
	h = sp
	i = sq
	j = sr
	goto a
H:
	e = hj
	f = hk
	g = 0
	h = 52
	i = hl
	j = hm
	goto a
l:
	sn = 0
	hj = sn
	hk = av
	hl = sn
	hm = aw
	goto H
g:
	n = 0
	o = J
	p = K
	q = L
	goto c
cE:
	u4 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[40])))
	u5 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if jS == 0 {
		goto cF
	}
	u6 = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, bp, jR)
	a = m.M
	ej = u6
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	aq = 1
	jT = 14
	if ej == 0 {
		sy = jT
		sz = aq
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jU = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jU {
		goto aL
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jV
	if jV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
aL:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	va = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[41])))
	vb = m.Env.PyObject_RichCompare(m, u9, va, int32(5))
	a = m.M
	jW = Fn5007(m, vb)
	a = m.M
	if jW < el {
		r = el
		s = jT
		t = aq
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aM:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if jW == ct {
		goto cH
	}
	jZ = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vc
	vd = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[43])))
	cu = Fn5004(m, vd, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	if cu != 0 {
		goto cI
	}
	aR = ct
	aS = 15
	goto n
cF:
	u7 = m.Env.PyObject_GetAttr(m, bp, jR)
	a = m.M
	ej = u7
	goto cG
r:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[30])))
	ar = Fn5006(m, vp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ke = 19
	if ar == et {
		r = et
		s = ke
		t = aq
		goto b
	}
	vq = m.G11
	if ar == vq {
		goto aN
	}
	vr = m.G12
	if ar == vr {
		goto aN
	}
	vs = m.G5
	if ar != vs {
		goto cJ
	}
aN:
	vt = m.G11
	cw = ar
	kh = base.B2i32(ar != vt)
cK:
	ki = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ki {
		goto aO
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kj
	if kj != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aO:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	if kh != 0 {
		goto cL
	}
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[44])))
	ev = 0
	cx = Fn5004(m, vw, ev, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cx
	kk = 20
	if cx == ev {
		J = eu
		K = kk
		L = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	kl = 0
	km = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	vy = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[45])))
	vz = m.Env.PyDict_SetItem(m, vx, vy, cx)
	a = m.M
	if vz < kl {
		sv = kl
		sw = kk
		sx = aq
		goto aH
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kn {
		goto aP
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ko
	if ko != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aP:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	kp = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[47])))
	cy = Fn5004(m, vB, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	if cy == ex {
		su = ex
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	vC = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[46])))
	ey = Fn5005(m, cy, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	if ey != 0 {
		goto cM
	}
	aP = 0
	aQ = 21
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	goto r
cH:
	j6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[48])))
	cv = Fn5004(m, vj, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cN
	}
	aR = ct
	aS = 17
	goto n
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	ve = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[42])))
	en = Fn5005(m, cu, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	if en == 0 {
		aP = 0
		aQ = 15
		goto q
	}
	j1 = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[1])))
	vh = m.Env.PyDict_SetItem(m, vg, j0, en)
	a = m.M
	if !(j1 <= vh) {
		n = j1
		o = 0
		p = 15
		q = 1
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < j2 {
		goto aR
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = j3
	if j3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j4 {
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = j5
	if j5 == 0 {
		kd = ep
		goto aQ
	}
	goto r
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	vk = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[42])))
	eq = Fn5005(m, cv, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	if eq == 0 {
		aP = 0
		aQ = 17
		goto q
	}
	j8 = 0
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[1])))
	vn = m.Env.PyDict_SetItem(m, vm, j7, eq)
	a = m.M
	if !(j8 <= vn) {
		n = j8
		o = 0
		p = 17
		q = 1
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j9 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < j9 {
		goto aS
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = ka
	if ka != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kb = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kb {
		goto r
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = kc
	if kc != 0 {
		goto r
	}
	kd = es
	goto aQ
cJ:
	kf = 0
	kg = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if kg < kf {
		r = kf
		s = ke
		t = aq
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cw = vu
	kh = base.B2i32(kg == 0)
	goto cK
I:
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[26])))
	e8 = Fn5006(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	if e8 != 0 {
		goto cO
	}
	n = 0
	o = eu
	p = 43
	q = aq
	goto c
cL:
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5008(m, bq, b+76, b+64, b+60)
	a = m.M
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5008(m, br, b+56, b+52, b+48)
	a = m.M
	kL = 26
	cB = 0
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[44])))
	eL = Fn5004(m, vW, cB, cB)
	a = m.M
	if eL == cB {
		ad = kL
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	kM = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	vY = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[45])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, eL)
	a = m.M
	if vZ < 0 {
		ad = kL
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kN {
		goto aT
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kO
	if kO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aT:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kP
	kQ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v0
	eN = 27
	v1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[47])))
	eO = Fn5004(m, v1, b+80, 1)
	a = m.M
	if eO == kP {
		ad = eN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	v2 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[46])))
	eP = Fn5005(m, eO, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	if eP == 0 {
		ad = eN
		goto m
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[1])))
	v5 = m.Env.PyDict_SetItem(m, v4, kR, eP)
	a = m.M
	if v5 < 0 {
		ad = eN
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto aU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kU {
		goto aV
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = kV
	if kV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aV:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW
	kX = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v6
	eS = 28
	v7 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[50])))
	eT = Fn5004(m, v7, b+80, 1)
	a = m.M
	if eT == kW {
		ad = eS
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	v8 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[49])))
	eU = Fn5005(m, eT, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	if eU == 0 {
		ad = eS
		goto m
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[1])))
	wb = m.Env.PyDict_SetItem(m, wa, kY, eU)
	a = m.M
	if wb < 0 {
		ad = eS
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kZ {
		goto aW
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = k0
	if k0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < k1 {
		goto aX
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = k2
	if k2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aX:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	wc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4996(m, wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	wd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4996(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	we = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4996(m, we)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
cP:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4996(m, wG)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	wH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4996(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	wI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4996(m, wI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	goto I
cM:
	kr = 0
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[1])))
	vF = m.Env.PyDict_SetItem(m, vE, kq, ey)
	a = m.M
	if vF < kr {
		su = kr
		goto aI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ks = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ks {
		goto aY
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kt
	if kt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aY:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ku
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cz = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vH
	vI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
	cA = Fn5004(m, vJ, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA == 0 {
		aR = ku
		aS = 22
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	eB = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[52])))
	ky = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[49])))
	kz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	eC = Fn5005(m, cA, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	if eC == 0 {
		aP = 0
		aQ = 22
		goto q
	}
	kA = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[1])))
	vM = m.Env.PyDict_SetItem(m, vL, kz, eC)
	a = m.M
	if vM < kA {
		hn = kA
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kB = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kB {
		goto a0
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kC
	if kC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
a0:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	vN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eF = Fn5005(m, vN, kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eF
	if eF == eE {
		st = eE
		goto aJ
	}
	kD = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[1])))
	vQ = m.Env.PyDict_SetItem(m, vP, kx, eF)
	a = m.M
	if vQ < kD {
		hn = kD
		goto G
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kE {
		goto a1
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kF
	if kF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eH
	vR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eI = Fn5005(m, vR, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	if eI == eH {
		st = eH
		goto aJ
	}
	kG = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	vU = m.Env.PyDict_SetItem(m, vT, ky, eI)
	a = m.M
	if vU < kG {
		hn = kG
		goto G
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kH {
		goto a2
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kI
	if kI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto I
o:
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5012(m, br, wJ, wK, wL)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4996(m, wM)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	Fn4996(m, aD)
	a = m.M
	Fn4996(m, aE)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4996(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	wO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4996(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	wP = m.G74
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = Fn5009(m, bq, wQ)
	a = m.M
	if wR == bs {
		e6 = as
		goto a4
	}
	cE = m.G1
	Fn5010(m, cE+12429, as, cE+1176)
	a = m.M
	Fn5011(m, bq, b+44, b+72, b+68)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	wT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[45])))
	wU = m.G5
	wV = m.Env.PyDict_SetItem(m, wS, wT, wU)
	a = m.M
	if 0 <= wV {
		goto cQ
	}
	e6 = 34
a4:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5012(m, bq, w0, w1, w2)
	a = m.M
	n = bs
	o = 0
	p = e6
	q = aq
	goto c
J:
	aD = 0
	as = e4
	aE = e5
	goto o
m:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4996(m, wf)
	a = m.M
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k3
	wg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4996(m, wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	wh = m.G74
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = Fn5009(m, br, wi)
	a = m.M
	if wj == 0 {
		aD = cB
		as = ad
		aE = 0
		goto o
	}
	eX = m.G1
	Fn5010(m, eX+12429, ad, eX+1176)
	a = m.M
	Fn5011(m, br, b+68, b+72, b+44)
	a = m.M
	k4 = 30
	cD = 0
	wk = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[45])))
	aV = Fn5004(m, wk, cD, cD)
	a = m.M
	if aV == cD {
		e4 = k4
		e5 = cD
		goto J
	}
	k5 = 0
	k6 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	wm = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[45])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, aV)
	a = m.M
	if wn < k5 {
		aD = aV
		as = k4
		aE = k5
		goto o
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k7 {
		goto a5
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k8
	if k8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a5:
	k9 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wo
	eY = 31
	eZ = 0
	wp = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[53])))
	aB = Fn5004(m, wp, b+80, 1)
	a = m.M
	if aB == eZ {
		e4 = eY
		e5 = eZ
		goto J
	}
	wq = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[46])))
	aW = Fn5005(m, aB, la)
	a = m.M
	if aW == 0 {
		aD = aB
		as = eY
		aE = eZ
		goto o
	}
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[1])))
	wt = m.Env.PyDict_SetItem(m, ws, la, aW)
	a = m.M
	if !(0 <= wt) {
		aD = aB
		as = eY
		aE = aW
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lb {
		goto a6
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lc
	if lc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ld {
		goto a7
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = le
	if le != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a7:
	lf = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wu
	e0 = 32
	e1 = 0
	wv = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[54])))
	aC = Fn5004(m, wv, b+80, 1)
	a = m.M
	if aC == e1 {
		e4 = e0
		e5 = e1
		goto J
	}
	ww = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[49])))
	aX = Fn5005(m, aC, lg)
	a = m.M
	if aX == 0 {
		aD = aC
		as = e0
		aE = e1
		goto o
	}
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[1])))
	wz = m.Env.PyDict_SetItem(m, wy, lg, aX)
	a = m.M
	if !(0 <= wz) {
		aD = aC
		as = e0
		aE = aX
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lh {
		goto a8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = li
	if li != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a8:
	lj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lj {
		goto a9
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lk
	if lk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4996(m, wA)
	a = m.M
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	wB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4996(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	wC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4996(m, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e2
	wD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5012(m, br, wD, wE, wF)
	a = m.M
	goto cP
cR:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4996(m, w3)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4996(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4996(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5012(m, bq, w6, w7, w8)
	a = m.M
	goto I
cQ:
	ll = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[1])))
	wX = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[49])))
	wY = m.G5
	wZ = m.Env.PyDict_SetItem(m, wW, wX, wY)
	a = m.M
	if 0 <= wZ {
		goto cR
	}
	e6 = 35
	goto a4
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	lm = 1
	ln = m.Env.PyTuple_FromArray(m, b+80, lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ln
	if ln == 0 {
		hp = 0
		hq = 43
		hr = lm
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lo {
		goto ba
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp
	if lp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	lq = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lq {
		lr = cF
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = lq + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lr = xb
cS:
	ls = Fn5013(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ls
	ae = 1
	cG = 43
	if ls == 0 {
		sy = cG
		sz = ae
		goto aG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lt {
		goto bb
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lu
	if lu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	xc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fb = Fn5014(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	if fb == cH {
		J = cH
		K = cG
		L = ae
		goto g
	}
	lv = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[55])))
	xe = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[56])))
	k = Fn5015(m, fb, xd, lw, lw, xe)
	a = m.M
	if k == 0 {
		r = cH
		s = cG
		t = ae
		goto b
	}
	xf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if xf == fc {
		cI = fc
		goto cT
	}
	lx = 0
	xg = m.G1
	xh = m.Env.PyDict_SetItemString(m, k, xg+71720, fc)
	a = m.M
	if xh < lx {
		n = k
		o = lx
		p = cG
		q = ae
		goto c
	}
	xi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = xi
cT:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto bc
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xk = m.G9
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[57])))
	lC = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[58])))
	if xj != xk {
		goto cU
	}
	xl = m.Env.PyDict_SetItem(m, k, lC, lB)
	a = m.M
	lD = xl
cV:
	lE = 0
	if lE <= lD {
		goto cW
	}
	n = k
	o = lE
	p = 44
	q = ae
	goto c
cU:
	xm = m.Env.PyObject_SetItem(m, k, lC, lB)
	a = m.M
	lD = xm
	goto cV
cW:
	xn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xo = m.G9
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[59])))
	lH = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[60])))
	if xn != xo {
		goto cX
	}
	xp = m.Env.PyDict_SetItem(m, k, lH, lG)
	a = m.M
	lI = xp
cY:
	lJ = 0
	if lJ <= lI {
		goto cZ
	}
	n = k
	o = lJ
	p = 45
	q = ae
	goto c
cX:
	xq = m.Env.PyObject_SetItem(m, k, lH, lG)
	a = m.M
	lI = xq
	goto cY
cZ:
	xr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xs = m.G9
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[61])))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[62])))
	if xr != xs {
		goto c0
	}
	xt = m.Env.PyDict_SetItem(m, k, lM, lL)
	a = m.M
	lN = xt
c1:
	lO = 0
	if lO <= lN {
		goto c2
	}
	n = k
	o = lO
	p = 46
	q = ae
	goto c
c0:
	xu = m.Env.PyObject_SetItem(m, k, lM, lL)
	a = m.M
	lN = xu
	goto c1
c2:
	xv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xw = m.G9
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[63])))
	lR = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[64])))
	if xv != xw {
		goto c3
	}
	xx = m.Env.PyDict_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xx
c4:
	lT = 0
	if lT <= lS {
		goto c5
	}
	n = k
	o = lT
	p = 47
	q = ae
	goto c
c3:
	xy = m.Env.PyObject_SetItem(m, k, lR, lQ)
	a = m.M
	lS = xy
	goto c4
c5:
	xz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	xA = m.G9
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[65])))
	lW = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[66])))
	if xz != xA {
		goto c6
	}
	xB = m.Env.PyDict_SetItem(m, k, lW, lV)
	a = m.M
	lX = xB
c7:
	lY = 0
	if lY <= lX {
		goto c8
	}
	n = k
	o = lY
	p = 48
	q = ae
	goto c
c6:
	xC = m.Env.PyObject_SetItem(m, k, lW, lV)
	a = m.M
	lX = xC
	goto c7
c8:
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xF = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[55])))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fd = Fn5016(m, xE, xF, xG, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	if fd == 0 {
		fe = 0
		N = k
		O = fe
		P = fe
		Z = 43
		Q = fe
		aa = 1
		goto i
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	D = 1
	cJ = 38
	ff = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[42])))
	aF = Fn5006(m, xJ)
	a = m.M
	if aF == ff {
		n = k
		o = ff
		p = cJ
		q = D
		goto c
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[38])))
	aY = Fn5006(m, xL)
	a = m.M
	if aY == 0 {
		e = k
		f = ff
		g = 0
		h = 40
		i = aF
		j = D
		goto a
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	fg = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xM
	xN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = xN
	aG = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[68])))
	if aG == cK {
		e = k
		f = cK
		g = aY
		h = cJ
		i = aF
		j = D
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lZ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = lZ + 1
c9:
	bt = m.Env.PyObject_Vectorcall(m, aF, b+80|4, int32(-2147483647), aG)
	a = m.M
	l1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l1 {
		goto bd
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l2
	if l2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bd:
	l3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < l3 {
		goto be
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = l4
	if l4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
be:
	l5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < l5 {
		goto bf
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = l6
	if l6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bf:
	l7 = 0
	if bt == 0 {
		e = k
		f = cK
		g = 0
		h = cJ
		i = l7
		j = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	xO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xO
	aZ = Fn5017(m, bt, b+84, -2147483647)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < l8 {
		goto bg
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = l9
	if l9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bg:
	if aZ == 0 {
		so = k
		sp = cJ
		sq = l7
		sr = D
		goto aK
	}
	ma = 0
	mb = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	xQ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[55])))
	xR = m.Env.PyDict_SetItem(m, xP, xQ, aZ)
	a = m.M
	if !(ma <= xR) {
		e = k
		f = aZ
		g = 0
		h = 43
		i = ma
		j = D
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mc {
		goto bh
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = md
	if md != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	me = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < me {
		goto bi
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = mf
	if mf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mg {
		goto bj
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mh
	if mh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mi = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mi {
		goto bk
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mj
	if mj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bk:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mk = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mk {
		goto bl
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ml
	if ml != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bl:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mm
	fl = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[4])))
	mn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[69])))
	xT = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[56])))
	mo = Fn5015(m, mm, xS, mn, mn, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mo
	if mo == 0 {
		mp = 0
		hj = mp
		hk = fj
		hl = mp
		hm = D
		goto H
	}
	fm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	if fm == 0 {
		av = fj
		aw = D
		goto l
	}
	mq = 0
	mr = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[70])))
	xV = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[71])))
	xW = m.Env.PyDict_SetItem(m, fm, xU, xV)
	a = m.M
	if xW < mq {
		av = mq
		aw = D
		goto l
	}
	ms = m.G1
	mt = 0
	xX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[72])))
	xZ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[73])))
	x0 = m.Env.PyDict_SetItem(m, xX, xY, xZ)
	a = m.M
	if x0 < mt {
		av = mt
		aw = D
		goto l
	}
	mu = m.G1
	mv = 0
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x2 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[74])))
	x3 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[75])))
	x4 = m.Env.PyDict_SetItem(m, x1, x2, x3)
	a = m.M
	if x4 < mv {
		av = mv
		aw = D
		goto l
	}
	mw = m.G1
	mx = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x6 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[76])))
	x7 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[77])))
	x8 = m.Env.PyDict_SetItem(m, x5, x6, x7)
	a = m.M
	if x8 < mx {
		av = mx
		aw = D
		goto l
	}
	my = m.G1
	mz = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ya = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[78])))
	yb = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[79])))
	yc = m.Env.PyDict_SetItem(m, x9, ya, yb)
	a = m.M
	if yc < mz {
		av = mz
		aw = D
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	ye = m.G9
	yf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[80])))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if yd != ye {
		goto da
	}
	yg = m.Env.PyDict_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yg
db:
	mD = 0
	if mC < mD {
		av = mD
		aw = D
		goto l
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mE {
		goto bm
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mF
	if mF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yi = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	yj = m.G9
	yk = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[70])))
	if yi != yj {
		goto dc
	}
	yl = m.G5
	ym = m.Env.PyDict_SetItem(m, fp, mG, yl)
	a = m.M
	mH = ym
dd:
	mI = 0
	if mI <= mH {
		goto de
	}
	n = mI
	o = 0
	p = 53
	q = D
	goto c
da:
	yh = m.Env.PyObject_SetItem(m, fn, mA, mB)
	a = m.M
	mC = yh
	goto db
dc:
	yn = m.G5
	yo = m.Env.PyObject_SetItem(m, fp, mG, yn)
	a = m.M
	mH = yo
	goto dd
de:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yp = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	yq = m.G9
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[81])))
	mL = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[72])))
	if yp != yq {
		goto df
	}
	yr = m.Env.PyDict_SetItem(m, fq, mL, mK)
	a = m.M
	mM = yr
dg:
	mN = 0
	if mN <= mM {
		goto dh
	}
	n = mN
	o = 0
	p = 54
	q = D
	goto c
df:
	ys = m.Env.PyObject_SetItem(m, fq, mL, mK)
	a = m.M
	mM = ys
	goto dg
dh:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[24])))
	fr = Fn5006(m, yu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if fr == 0 {
		aP = 0
		aQ = 55
		goto q
	}
	yv = m.G41
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yv
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fs
	yw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[82])))
	if aH == fs {
		goto di
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mO {
		mP = fr
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mO + 1
	yx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mP = yx
dj:
	yy = m.Env.PyObject_Vectorcall(m, mP, b+84, int32(-2147483648), aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yy
	mQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bn:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mS = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mS {
		goto bo
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mT
	if mT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fu != 0 {
		goto dk
	}
di:
	n = fs
	o = 0
	p = 55
	q = 1
	goto c
dk:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yz = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	yA = m.G9
	yB = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[74])))
	if yz != yA {
		goto dl
	}
	yC = m.Env.PyDict_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yC
dm:
	mW = 0
	aI = 1
	if mW <= mV {
		goto dn
	}
	n = mW
	o = 0
	p = 55
	q = aI
	goto c
dl:
	yD = m.Env.PyObject_SetItem(m, fv, mU, fu)
	a = m.M
	mV = yD
	goto dm
dn:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mX = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mX {
		goto bp
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = mY
	if mY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yE = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	yF = m.G9
	yG = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[76])))
	if yE != yF {
		goto do
	}
	yH = m.G5
	yI = m.Env.PyDict_SetItem(m, fx, mZ, yH)
	a = m.M
	m0 = yI
dp:
	m1 = 0
	if m1 <= m0 {
		goto dq
	}
	n = m1
	o = 0
	p = 56
	q = aI
	goto c
do:
	yJ = m.G5
	yK = m.Env.PyObject_SetItem(m, fx, mZ, yJ)
	a = m.M
	m0 = yK
	goto dp
dq:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = 57
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[24])))
	a0 = Fn5006(m, yM)
	a = m.M
	if a0 == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	yN = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = yO
	yP = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[82])))
	if aJ == 0 {
		n = cL
		o = a0
		p = cM
		q = aI
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m2 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m2 + 1
dr:
	yQ = m.Env.PyObject_Vectorcall(m, a0, b+84, int32(-2147483648), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4996(m, yR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m3 {
		goto bq
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m4
	if m4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bq:
	m5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m5 {
		goto br
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = m6
	if m6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fy == 0 {
		n = cL
		o = 0
		p = cM
		q = aI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yS = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	yT = m.G9
	yU = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[78])))
	if yS != yT {
		goto ds
	}
	yV = m.Env.PyDict_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yV
dt:
	m9 = 0
	if m8 < m9 {
		r = m9
		s = cM
		t = aI
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	na = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < na {
		goto bs
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = nb
	if nb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bs:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fB
	nc = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[69])))
	yY = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[4])))
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y0 = m.G8
	fC = Fn5016(m, y0, yX, yY, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	if fC == fB {
		av = fB
		aw = aI
		goto l
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[23])))
	fD = Fn5006(m, y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	nd = 51
	ne = 1
	fE = 0
	if fD == fE {
		hp = fE
		hq = nd
		hr = ne
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y4
	a1 = Fn5017(m, fD, b+84, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nf = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nf {
		goto bt
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = ng
	if ng != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if a1 == bu {
		N = bu
		O = bu
		P = fE
		Z = nd
		Q = bu
		aa = ne
		goto i
	}
	nh = 0
	a2 = 1
	ni = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	y6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[69])))
	y7 = m.Env.PyDict_SetItem(m, y5, y6, a1)
	a = m.M
	if nh <= y7 {
		goto du
	}
	hj = 0
	hk = a1
	hl = nh
	hm = a2
	goto H
ds:
	yW = m.Env.PyObject_SetItem(m, fz, m7, fy)
	a = m.M
	m8 = yW
	goto dt
du:
	nj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nj {
		goto bu
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nk
	if nk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nl = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nl {
		goto bv
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nm
	if nm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bv:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nn
	fH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	no = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < no {
		goto bw
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = np
	if np != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bw:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nq
	fI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fI
	bv = 60
	if fI == nq {
		r = nn
		s = bv
		t = a2
		goto b
	}
	nr = 0
	ns = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[83])))
	y9 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[84])))
	za = m.Env.PyDict_SetItem(m, fI, y8, y9)
	a = m.M
	if za < nr {
		r = nr
		s = bv
		t = a2
		goto b
	}
	nt = m.G1
	nu = 0
	zb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zc = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[85])))
	zd = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[73])))
	ze = m.Env.PyDict_SetItem(m, zb, zc, zd)
	a = m.M
	if ze < nu {
		r = nu
		s = bv
		t = a2
		goto b
	}
	fJ = 0
	bw = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[86])))
	zg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[56])))
	zh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	zi = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[87])))
	fK = Fn5018(m, bw+667616, fJ, zf, zg, zh, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK == fJ {
		r = fJ
		s = bv
		t = a2
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(zk)+76)) = fL
	nv = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nv {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = nv + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nw = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nw {
		goto K
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nx
	if nx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	ny = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	zm = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[86])))
	zn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zo = m.Env.PyDict_SetItem(m, zl, zm, zn)
	a = m.M
	if zo < a3 {
		e = a3
		f = a3
		g = a3
		h = bv
		i = a3
		j = a2
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nz {
		goto bx
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nA
	if nA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bx:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	zp = m.G15
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zq
	cN = 1
	a4 = m.Env.PyTuple_FromArray(m, b+80, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	fP = 67
	if a4 == 0 {
		so = 0
		sp = fP
		sq = fO
		sr = cN
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	nB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nB {
		nC = a4
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = nB + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = zr
dv:
	y = Fn5013(m, nC)
	a = m.M
	if y == 0 {
		fQ = 0
		e = fQ
		f = fQ
		g = fQ
		h = fP
		i = fO
		j = cN
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto by
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE
	if nE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
by:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fS
	fT = Fn5014(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	if fT == fS {
		z = y
		A = fP
		B = fS
		C = cN
		goto e
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[88])))
	zs = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[56])))
	fU = Fn5015(m, fT, y, nG, nG, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	if fU != 0 {
		goto dw
	}
	a8 = y
	a9 = 0
	ba = 67
s:
	si = 0
	N = si
	O = a8
	P = a9
	Z = ba
	Q = si
	aa = 1
	goto i
d:
	sm = 0
	e = sm
	f = u
	g = sm
	h = v
	i = w
	j = x
	goto a
bz:
	N = sj
	O = d
	P = sk
	Z = sl
	Q = 0
	aa = 1
	goto i
e:
	sh = 0
	e = sh
	f = z
	g = sh
	h = A
	i = B
	j = C
	goto a
dw:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == fV {
		cO = fV
		goto bA
	}
	nH = 0
	zt = m.G1
	zu = m.Env.PyDict_SetItemString(m, fU, zt+71720, fV)
	a = m.M
	if nH <= zu {
		goto dx
	}
	n = nH
	o = y
	p = 67
	q = 1
	goto c
bA:
	nI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nI {
		goto bB
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nJ
	if nJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bB:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	S = 1
	bx = 68
	if fX == fW {
		z = y
		A = bx
		B = fW
		C = S
		goto e
	}
	nK = 0
	nL = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[89])))
	zx = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[73])))
	zy = m.Env.PyDict_SetItem(m, fX, zw, zx)
	a = m.M
	if zy < nK {
		z = y
		A = bx
		B = nK
		C = S
		goto e
	}
	nM = m.G1
	nN = 0
	zz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zA = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[85])))
	zB = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[90])))
	zC = m.Env.PyDict_SetItem(m, zz, zA, zB)
	a = m.M
	if zC < nN {
		z = y
		A = bx
		B = nN
		C = S
		goto e
	}
	fY = 0
	by = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	zE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[56])))
	zF = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	zG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	af = Fn5018(m, by+667632, fY, zD, zE, zF, zG)
	a = m.M
	if af == fY {
		z = y
		A = bx
		B = fY
		C = S
		goto e
	}
	zH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = fZ
	nO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nO + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nP = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nP {
		goto L
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = nQ
	if nQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zI = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	zJ = m.G9
	zK = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[93])))
	if zI != zJ {
		goto dy
	}
	zL = m.Env.PyDict_SetItem(m, f1, nR, af)
	a = m.M
	nS = zL
dz:
	nT = 0
	if nT <= nS {
		goto dA
	}
	e = af
	f = y
	g = 0
	h = bx
	i = nT
	j = S
	goto a
dx:
	zv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = zv
	goto bA
dy:
	zM = m.Env.PyObject_SetItem(m, f1, nR, af)
	a = m.M
	nS = zM
	goto dz
dA:
	nU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nU {
		goto bC
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nV
	if nV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bC:
	zN = m.G1
	nW = 67
	zO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zP = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[88])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = Fn5016(m, zO, zP, y, zQ)
	a = m.M
	if aK == 0 {
		J = y
		K = nW
		L = S
		goto g
	}
	zR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	nX = 0
	nY = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
	zT = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[88])))
	zU = m.Env.PyDict_SetItem(m, zS, zT, aK)
	a = m.M
	if !(nX <= zU) {
		e = aK
		f = y
		g = 0
		h = nW
		i = nX
		j = S
		goto a
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nZ {
		goto bD
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = n0
	if n0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n1 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < n1 {
		goto bE
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = n2
	if n2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n3 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < n3 {
		goto bF
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = n4
	if n4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < n5 {
		goto bG
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n6
	if n6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	f4 = 0
	f5 = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[4])))
	n7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[94])))
	zW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[56])))
	d = Fn5015(m, f4, zV, n7, n7, zW)
	a = m.M
	if d == 0 {
		n = f4
		o = 0
		p = 72
		q = S
		goto c
	}
	f6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = 73
	if f6 == 0 {
		n = f4
		o = d
		p = f7
		q = S
		goto c
	}
	n8 = 0
	n9 = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[95])))
	zY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[96])))
	zZ = m.Env.PyDict_SetItem(m, f6, zX, zY)
	a = m.M
	if zZ < n8 {
		z = d
		A = f7
		B = n8
		C = S
		goto e
	}
	oa = m.G1
	ob = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[97])))
	z2 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[98])))
	z3 = m.Env.PyDict_SetItem(m, z0, z1, z2)
	a = m.M
	if z3 < ob {
		z = d
		A = f7
		B = ob
		C = S
		goto e
	}
	f8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	if f8 == 0 {
		a8 = d
		a9 = 0
		ba = 73
		goto s
	}
	oc = 0
	ag = 1
	aL = 73
	od = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[99])))
	z5 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[35])))
	z6 = m.Env.PyDict_SetItem(m, f8, z4, z5)
	a = m.M
	if z6 < oc {
		z = d
		A = aL
		B = oc
		C = ag
		goto e
	}
	oe = m.G1
	of = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z8 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[100])))
	z9 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[101])))
	Aa = m.Env.PyDict_SetItem(m, z7, z8, z9)
	a = m.M
	if Aa < of {
		z = d
		A = aL
		B = of
		C = ag
		goto e
	}
	og = m.G1
	oh = 0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ac = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[95])))
	Ad = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[102])))
	Ae = m.Env.PyDict_SetItem(m, Ab, Ac, Ad)
	a = m.M
	if Ae < oh {
		u = d
		v = aL
		w = oh
		x = ag
		goto d
	}
	oi = m.G1
	oj = 0
	Af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ag = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[97])))
	Ah = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[103])))
	Ai = m.Env.PyDict_SetItem(m, Af, Ag, Ah)
	a = m.M
	if Ai < oj {
		u = d
		v = aL
		w = oj
		x = ag
		goto d
	}
	ok = m.G1
	ol = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ak = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[85])))
	Al = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[90])))
	Am = m.Env.PyDict_SetItem(m, Aj, Ak, Al)
	a = m.M
	if Am < ol {
		u = d
		v = aL
		w = ol
		x = ag
		goto d
	}
	f9 = 0
	bz = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[56])))
	Ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	Aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[105])))
	X = Fn5018(m, bz+667648, f9, An, Ao, Ap, Aq)
	a = m.M
	if X == f9 {
		u = d
		v = aL
		w = f9
		x = ag
		goto d
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = ga
	om = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < om {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = om + 1
dB:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = gb
	on = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < on {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = on + 1
dC:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto bH
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = op
	if op != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oq = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oq {
		goto bI
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = or
	if or != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(d)+4))
	At = m.G9
	Au = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[93])))
	if As != At {
		goto dD
	}
	Av = m.Env.PyDict_SetItem(m, d, os, X)
	a = m.M
	ot = Av
dE:
	ou = 0
	if ou <= ot {
		goto dF
	}
	e = X
	f = d
	g = 0
	h = aL
	i = ou
	j = ag
	goto a
dD:
	Aw = m.Env.PyObject_SetItem(m, d, os, X)
	a = m.M
	ot = Aw
	goto dE
dF:
	ov = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ov {
		goto bJ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ow
	if ow != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bJ:
	ox = 92
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		J = d
		K = ox
		L = ag
		goto g
	}
	oy = 0
	oz = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[85])))
	Ay = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[90])))
	Az = m.Env.PyDict_SetItem(m, ah, Ax, Ay)
	a = m.M
	if !(oy <= Az) {
		e = ah
		f = d
		g = 0
		h = ox
		i = oy
		j = ag
		goto a
	}
	oA = 0
	bA = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	AB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	AC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	AD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	ge = Fn5018(m, bA+667664, oA, AA, AB, AC, AD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ge
	if ge == 0 {
		sj = ah
		sk = oA
		sl = 92
		goto bz
	}
	AE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(AF)+76)) = ah
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
	if bB == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	AG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AH = m.G9
	AI = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[108])))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if AG != AH {
		goto dG
	}
	AJ = m.Env.PyDict_SetItem(m, d, oB, oC)
	a = m.M
	oD = AJ
dH:
	oE = 0
	if oE <= oD {
		goto dI
	}
	n = oE
	o = d
	p = 92
	q = 1
	goto c
dG:
	AK = m.Env.PyObject_SetItem(m, d, oB, oC)
	a = m.M
	oD = AK
	goto dH
dI:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bK:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oH
	gg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gg == 0 {
		a8 = d
		a9 = oH
		ba = 97
		goto s
	}
	oI = 0
	T = 1
	a5 = 97
	oJ = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[74])))
	AM = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[109])))
	AN = m.Env.PyDict_SetItem(m, gg, AL, AM)
	a = m.M
	if AN < oI {
		u = d
		v = a5
		w = oI
		x = T
		goto d
	}
	oK = m.G1
	oL = 0
	AO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AP = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[110])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[103])))
	AR = m.Env.PyDict_SetItem(m, AO, AP, AQ)
	a = m.M
	if AR < oL {
		u = d
		v = a5
		w = oL
		x = T
		goto d
	}
	oM = m.G1
	oN = 0
	AS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AT = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[111])))
	AU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[103])))
	AV = m.Env.PyDict_SetItem(m, AS, AT, AU)
	a = m.M
	if AV < oN {
		u = d
		v = a5
		w = oN
		x = T
		goto d
	}
	oO = m.G1
	oP = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AX = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[85])))
	AY = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[90])))
	AZ = m.Env.PyDict_SetItem(m, AW, AX, AY)
	a = m.M
	if AZ < oP {
		u = d
		v = a5
		w = oP
		x = T
		goto d
	}
	gh = 0
	bC = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	A1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[56])))
	A2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	A3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[113])))
	ai = Fn5018(m, bC+667680, gh, A0, A1, A2, A3)
	a = m.M
	if ai == gh {
		u = d
		v = a5
		w = gh
		x = T
		goto d
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = gi
	oQ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oQ + 1
	gj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oR = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oR {
		goto N
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = oS
	if oS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A6 = m.G9
	A7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[114])))
	if A5 != A6 {
		goto dJ
	}
	A8 = m.Env.PyDict_SetItem(m, d, oT, ai)
	a = m.M
	oU = A8
dK:
	oV = 0
	if oV <= oU {
		goto dL
	}
	e = ai
	f = d
	g = 0
	h = a5
	i = oV
	j = T
	goto a
dJ:
	A9 = m.Env.PyObject_SetItem(m, d, oT, ai)
	a = m.M
	oU = A9
	goto dK
dL:
	oW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oW {
		goto bL
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oX
	if oX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bL:
	bD = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		J = d
		K = bD
		L = T
		goto g
	}
	oY = 0
	oZ = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[74])))
	Bb = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[109])))
	Bc = m.Env.PyDict_SetItem(m, G, Ba, Bb)
	a = m.M
	if !(oY <= Bc) {
		e = G
		f = d
		g = 0
		h = bD
		i = oY
		j = T
		goto a
	}
	o0 = 0
	o1 = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[110])))
	Be = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[103])))
	Bf = m.Env.PyDict_SetItem(m, G, Bd, Be)
	a = m.M
	if !(o0 <= Bf) {
		e = G
		f = d
		g = 0
		h = bD
		i = o0
		j = T
		goto a
	}
	o2 = 0
	o3 = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[111])))
	Bh = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[103])))
	Bi = m.Env.PyDict_SetItem(m, G, Bg, Bh)
	a = m.M
	if !(o2 <= Bi) {
		e = G
		f = d
		g = 0
		h = bD
		i = o2
		j = T
		goto a
	}
	o4 = 0
	o5 = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[85])))
	Bk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[90])))
	Bl = m.Env.PyDict_SetItem(m, G, Bj, Bk)
	a = m.M
	if !(o4 <= Bl) {
		e = G
		f = d
		g = 0
		h = bD
		i = o4
		j = T
		goto a
	}
	o6 = 0
	bE = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	Bn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[56])))
	Bo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[116])))
	gk = Fn5018(m, bE+667696, o6, Bm, Bn, Bo, Bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gk
	if gk == 0 {
		sj = G
		sk = o6
		sl = 103
		goto bz
	}
	Bq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	Br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(Br)+76)) = G
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	if bF == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	Bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bt = m.G9
	Bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[117])))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Bs != Bt {
		goto dM
	}
	Bv = m.Env.PyDict_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bv
dN:
	pa = 0
	if pa <= o9 {
		goto dO
	}
	z = d
	A = 103
	B = pa
	C = 1
	goto e
dM:
	Bw = m.Env.PyObject_SetItem(m, d, o7, o8)
	a = m.M
	o9 = Bw
	goto dN
dO:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pb = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pb {
		goto bM
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pc
	if pc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bM:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pd
	gm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gm
	if gm == 0 {
		a8 = d
		a9 = pd
		ba = 109
		goto s
	}
	pe = 0
	bG = 1
	gn = 109
	pf = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[85])))
	By = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[90])))
	Bz = m.Env.PyDict_SetItem(m, gm, Bx, By)
	a = m.M
	if Bz < pe {
		u = d
		v = gn
		w = pe
		x = bG
		goto d
	}
	gp = 0
	bH = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	BB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
	BC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	BD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[119])))
	aj = Fn5018(m, bH+667712, gp, BA, BB, BC, BD)
	a = m.M
	if aj == gp {
		u = d
		v = gn
		w = gp
		x = bG
		goto d
	}
	BE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = gq
	pg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = pg + 1
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ph = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ph {
		goto P
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pi
	if pi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	BF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BG = m.G9
	BH = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[120])))
	if BF != BG {
		goto dP
	}
	BI = m.Env.PyDict_SetItem(m, d, pj, aj)
	a = m.M
	pk = BI
dQ:
	pl = 0
	if pl <= pk {
		goto dR
	}
	e = aj
	f = d
	g = 0
	h = gn
	i = pl
	j = bG
	goto a
dP:
	BJ = m.Env.PyObject_SetItem(m, d, pj, aj)
	a = m.M
	pk = BJ
	goto dQ
dR:
	pm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pm {
		goto bN
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pn
	if pn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bN:
	po = 117
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		b0 = d
		b1 = po
		b2 = bG
		goto t
	}
	pp = 0
	pq = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[85])))
	BL = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[34])))
	BM = m.Env.PyDict_SetItem(m, ak, BK, BL)
	a = m.M
	if pp <= BM {
		goto dS
	}
	e = ak
	f = d
	g = 0
	h = po
	i = pp
	j = bG
	goto a
t:
	z = b0
	A = b1
	B = 0
	C = b2
	goto e
dS:
	bI = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	BO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[56])))
	BP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	BQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	gs = Fn5018(m, bI+667728, 8, BN, BO, BP, BQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gs
	if gs == 0 {
		pr = 0
		N = ak
		O = d
		P = pr
		Z = 117
		Q = pr
		aa = 1
		goto i
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(BS)+76)) = ak
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
	if bJ == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	BT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BU = m.G9
	BV = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[123])))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if BT != BU {
		goto dT
	}
	BW = m.Env.PyDict_SetItem(m, d, ps, pt)
	a = m.M
	pu = BW
dU:
	pv = 0
	if pv <= pu {
		goto dV
	}
	z = d
	A = 117
	B = pv
	C = 1
	goto e
dT:
	BX = m.Env.PyObject_SetItem(m, d, ps, pt)
	a = m.M
	pu = BX
	goto dU
dV:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pw = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pw {
		goto bO
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = px
	if px != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bO:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = py
	pz = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[94])))
	BZ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[4])))
	B0 = m.G8
	gu = Fn5016(m, B0, BY, BZ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gu
	if gu == 0 {
		a8 = d
		a9 = py
		ba = 72
		goto s
	}
	B1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
	a = m.M
	pA = 0
	cP = 1
	pB = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[1])))
	B3 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[94])))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B5 = m.Env.PyDict_SetItem(m, B2, B3, B4)
	a = m.M
	if !(pA <= B5) {
		z = d
		A = 72
		B = pA
		C = cP
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < pC {
		goto bP
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = pD
	if pD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bP:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pF {
		goto bQ
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pG
	if pG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bQ:
	pH = 0
	gw = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[4])))
	pI = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[124])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[56])))
	c = Fn5015(m, pH, B6, pI, pI, B7)
	a = m.M
	if c == pH {
		sv = pE
		sw = 133
		sx = cP
		goto aH
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B9 = m.G9
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[98])))
	pL = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[125])))
	if B8 != B9 {
		goto dW
	}
	Ca = m.Env.PyDict_SetItem(m, c, pL, pK)
	a = m.M
	pM = Ca
dX:
	pN = 0
	if pN <= pM {
		goto dY
	}
	z = c
	A = 134
	B = pN
	C = cP
	goto e
dW:
	Cb = m.Env.PyObject_SetItem(m, c, pL, pK)
	a = m.M
	pM = Cb
	goto dX
dY:
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cd = m.G9
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[98])))
	pQ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[97])))
	if Cc != Cd {
		goto dZ
	}
	Ce = m.Env.PyDict_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Ce
d0:
	pS = 0
	if pS <= pR {
		goto d1
	}
	z = c
	A = 136
	B = pS
	C = cP
	goto e
dZ:
	Cf = m.Env.PyObject_SetItem(m, c, pQ, pP)
	a = m.M
	pR = Cf
	goto d0
d1:
	gx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	if gx == 0 {
		a8 = c
		a9 = 0
		ba = 139
		goto s
	}
	pT = 0
	l = 1
	a6 = 139
	pU = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[126])))
	Ch = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[96])))
	Ci = m.Env.PyDict_SetItem(m, gx, Cg, Ch)
	a = m.M
	if Ci < pT {
		u = c
		v = a6
		w = pT
		x = l
		goto d
	}
	pV = m.G1
	pW = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ck = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[95])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[96])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if Cm < pW {
		u = c
		v = a6
		w = pW
		x = l
		goto d
	}
	pX = m.G1
	gy = 0
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Co = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[97])))
	Cp = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[98])))
	Cq = m.Env.PyDict_SetItem(m, Cn, Co, Cp)
	a = m.M
	if Cq < gy {
		z = c
		A = a6
		B = gy
		C = l
		goto e
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		u = c
		v = a6
		w = gy
		x = l
		goto d
	}
	pY = 0
	pZ = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[99])))
	Cs = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[35])))
	Ct = m.Env.PyDict_SetItem(m, H, Cr, Cs)
	a = m.M
	if Ct < pY {
		aO = pY
		goto p
	}
	p0 = 0
	p1 = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[100])))
	Cv = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[101])))
	Cw = m.Env.PyDict_SetItem(m, H, Cu, Cv)
	a = m.M
	if Cw < p0 {
		aO = p0
		goto p
	}
	p2 = 0
	p3 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[126])))
	Cy = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[102])))
	Cz = m.Env.PyDict_SetItem(m, H, Cx, Cy)
	a = m.M
	if Cz < p2 {
		aO = p2
		goto p
	}
	p4 = 0
	p5 = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[95])))
	CB = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[102])))
	CC = m.Env.PyDict_SetItem(m, H, CA, CB)
	a = m.M
	if CC < p4 {
		aO = p4
		goto p
	}
	p6 = 0
	p7 = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[97])))
	CE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[103])))
	CF = m.Env.PyDict_SetItem(m, H, CD, CE)
	a = m.M
	if CF < p6 {
		aO = p6
		goto p
	}
	p8 = 0
	p9 = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[85])))
	CH = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[90])))
	CI = m.Env.PyDict_SetItem(m, H, CG, CH)
	a = m.M
	if CI < p8 {
		aO = p8
		goto p
	}
	gz = 0
	bK = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
	CK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[56])))
	CL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	CM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[128])))
	gA = Fn5018(m, bK+667744, gz, CJ, CK, CL, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	if gA == gz {
		aO = gz
		goto p
	}
	CN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gA)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(qa)+68)) = gB
	qb = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < qb {
		qc = qa
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = qb + 1
	CO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qc = CO
d2:
	*(*int32)(unsafe.Add(a, uint32(qc)+76)) = H
	qd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qd + 1
d3:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qe {
		goto bR
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qf
	if qf != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qg {
		goto bS
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qh
	if qh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bS:
	CP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CQ = m.G9
	CR = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[93])))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if CP != CQ {
		goto d4
	}
	CS = m.Env.PyDict_SetItem(m, c, qi, qj)
	a = m.M
	qk = CS
d5:
	ql = 0
	if qk < ql {
		u = c
		v = a6
		w = ql
		x = l
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qm = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < qm {
		goto bT
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = qn
	if qn != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bT:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gE
	gF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gF
	cQ = 164
	if gF == gE {
		u = c
		v = cQ
		w = gE
		x = l
		goto d
	}
	qo = 0
	qp = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[85])))
	CV = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[90])))
	CW = m.Env.PyDict_SetItem(m, gF, CU, CV)
	a = m.M
	if CW < qo {
		u = c
		v = cQ
		w = qo
		x = l
		goto d
	}
	gG = 0
	bL = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[129])))
	CY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[56])))
	CZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	C0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	al = Fn5018(m, bL+667760, gG, CX, CY, CZ, C0)
	a = m.M
	if al == gG {
		u = c
		v = cQ
		w = gG
		x = l
		goto d
	}
	C1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = gH
	qq = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = qq + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < qr {
		goto R
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = qs
	if qs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C3 = m.G9
	C4 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[131])))
	if C2 != C3 {
		goto d6
	}
	C5 = m.Env.PyDict_SetItem(m, c, qt, al)
	a = m.M
	qu = C5
d7:
	qv = 0
	if qv <= qu {
		goto d8
	}
	e = al
	f = c
	g = 0
	h = cQ
	i = qv
	j = l
	goto a
p:
	e = H
	f = c
	g = 0
	h = a6
	i = aO
	j = l
	goto a
d4:
	CT = m.Env.PyObject_SetItem(m, c, qi, qj)
	a = m.M
	qk = CT
	goto d5
d6:
	C6 = m.Env.PyObject_SetItem(m, c, qt, al)
	a = m.M
	qu = C6
	goto d7
d8:
	qw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qw {
		goto bU
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qx
	if qx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gJ = 167
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		b0 = c
		b1 = gJ
		b2 = l
		goto t
	}
	qy = 0
	qz = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[74])))
	C8 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[109])))
	C9 = m.Env.PyDict_SetItem(m, U, C7, C8)
	a = m.M
	if C9 < qy {
		bZ = qy
		goto u
	}
	qA = 0
	qB = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[110])))
	Db = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[103])))
	Dc = m.Env.PyDict_SetItem(m, U, Da, Db)
	a = m.M
	if Dc < qA {
		bZ = qA
		goto u
	}
	qC = 0
	qD = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[111])))
	De = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[103])))
	Df = m.Env.PyDict_SetItem(m, U, Dd, De)
	a = m.M
	if Df < qC {
		bZ = qC
		goto u
	}
	qE = 0
	qF = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[85])))
	Dh = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[90])))
	Di = m.Env.PyDict_SetItem(m, U, Dg, Dh)
	a = m.M
	if Di < qE {
		bZ = qE
		goto u
	}
	gK = 0
	bM = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[132])))
	Dk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	Dl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[133])))
	gL = Fn5018(m, bM+667776, gK, Dj, Dk, Dl, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	if gL == gK {
		bZ = gK
		goto u
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	Do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(Do)+76)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	if bN == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G9
	Dr = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[134])))
	qH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Dp != Dq {
		goto d9
	}
	Ds = m.Env.PyDict_SetItem(m, c, qG, qH)
	a = m.M
	qI = Ds
ea:
	qJ = 0
	if qI < qJ {
		u = c
		v = gJ
		w = qJ
		x = l
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qK = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qK {
		goto bV
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qL
	if qL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bV:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	gO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	cR = 176
	if gO == gN {
		E = gN
		F = cR
		goto f
	}
	qM = 0
	qN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[85])))
	Dv = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[90])))
	Dw = m.Env.PyDict_SetItem(m, gO, Du, Dv)
	a = m.M
	if Dw < qM {
		E = qM
		F = cR
		goto f
	}
	gP = 0
	bO = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[135])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[56])))
	Dz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	DA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[136])))
	am = Fn5018(m, bO+667792, gP, Dx, Dy, Dz, DA)
	a = m.M
	if am == gP {
		E = gP
		F = cR
		goto f
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = gQ
	qO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qO {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qO + 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qP = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qP {
		goto T
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qQ
	if qQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	DC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DD = m.G9
	DE = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[137])))
	if DC != DD {
		goto eb
	}
	DF = m.Env.PyDict_SetItem(m, c, qR, am)
	a = m.M
	qS = DF
ec:
	qT = 0
	if qT <= qS {
		goto ed
	}
	e = am
	f = c
	g = 0
	h = cR
	i = qT
	j = l
	goto a
u:
	e = U
	f = c
	g = 0
	h = gJ
	i = bZ
	j = l
	goto a
d9:
	Dt = m.Env.PyObject_SetItem(m, c, qG, qH)
	a = m.M
	qI = Dt
	goto ea
f:
	sg = 0
	e = sg
	f = c
	g = E
	h = F
	i = sg
	j = l
	goto a
eb:
	DG = m.Env.PyObject_SetItem(m, c, qR, am)
	a = m.M
	qS = DG
	goto ec
ed:
	qU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qU {
		goto bW
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qV
	if qV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bW:
	gS = 191
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		b0 = c
		b1 = gS
		b2 = l
		goto t
	}
	qW = 0
	qX = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[74])))
	DI = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[109])))
	DJ = m.Env.PyDict_SetItem(m, V, DH, DI)
	a = m.M
	if DJ < qW {
		bY = qW
		goto v
	}
	qY = 0
	qZ = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[110])))
	DL = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[103])))
	DM = m.Env.PyDict_SetItem(m, V, DK, DL)
	a = m.M
	if DM < qY {
		bY = qY
		goto v
	}
	q0 = 0
	q1 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[111])))
	DO = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[103])))
	DP = m.Env.PyDict_SetItem(m, V, DN, DO)
	a = m.M
	if DP < q0 {
		bY = q0
		goto v
	}
	q2 = 0
	q3 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[85])))
	DR = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[90])))
	DS = m.Env.PyDict_SetItem(m, V, DQ, DR)
	a = m.M
	if DS < q2 {
		bY = q2
		goto v
	}
	gT = 0
	bP = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[138])))
	DU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[56])))
	DV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	DW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[139])))
	gU = Fn5018(m, bP+667808, gT, DT, DU, DV, DW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gU
	if gU == gT {
		bY = gT
		goto v
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(DY)+76)) = V
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
	if bQ == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G9
	D1 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[140])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if DZ != D0 {
		goto ee
	}
	D2 = m.Env.PyDict_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D2
ef:
	q7 = 0
	if q6 < q7 {
		E = q7
		F = gS
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q8 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < q8 {
		goto bX
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = q9
	if q9 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
bX:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	gX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX
	aM = 194
	if gX == gW {
		E = gW
		F = aM
		goto f
	}
	ra = 0
	rb = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[74])))
	D5 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[109])))
	D6 = m.Env.PyDict_SetItem(m, gX, D4, D5)
	a = m.M
	if D6 < ra {
		E = ra
		F = aM
		goto f
	}
	rc = m.G1
	rd = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D8 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[110])))
	D9 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[103])))
	Ea = m.Env.PyDict_SetItem(m, D7, D8, D9)
	a = m.M
	if Ea < rd {
		E = rd
		F = aM
		goto f
	}
	re = m.G1
	rf = 0
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ec = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[111])))
	Ed = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[103])))
	Ee = m.Env.PyDict_SetItem(m, Eb, Ec, Ed)
	a = m.M
	if Ee < rf {
		E = rf
		F = aM
		goto f
	}
	rg = m.G1
	rh = 0
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Eg = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[85])))
	Eh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[90])))
	Ei = m.Env.PyDict_SetItem(m, Ef, Eg, Eh)
	a = m.M
	if Ei < rh {
		E = rh
		F = aM
		goto f
	}
	gY = 0
	bR = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[141])))
	Ek = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[56])))
	El = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	Em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[142])))
	an = Fn5018(m, bR+667824, gY, Ej, Ek, El, Em)
	a = m.M
	if an == gY {
		E = gY
		F = aM
		goto f
	}
	En = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = gZ
	ri = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ri {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = ri + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rj = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < rj {
		goto V
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = rk
	if rk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ep = m.G9
	Eq = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[143])))
	if Eo != Ep {
		goto eg
	}
	Er = m.Env.PyDict_SetItem(m, c, rl, an)
	a = m.M
	rm = Er
eh:
	rn = 0
	if rn <= rm {
		goto ei
	}
	e = an
	f = c
	g = 0
	h = aM
	i = rn
	j = l
	goto a
v:
	e = V
	f = c
	g = 0
	h = gS
	i = bY
	j = l
	goto a
ee:
	D3 = m.Env.PyObject_SetItem(m, c, q4, q5)
	a = m.M
	q6 = D3
	goto ef
eg:
	Es = m.Env.PyObject_SetItem(m, c, rl, an)
	a = m.M
	rm = Es
	goto eh
ei:
	ro = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ro {
		goto bY
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rp
	if rp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	g1 = 197
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		b0 = c
		b1 = g1
		b2 = l
		goto t
	}
	rq = 0
	rr = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[85])))
	Eu = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[90])))
	Ev = m.Env.PyDict_SetItem(m, at, Et, Eu)
	a = m.M
	if Ev < rq {
		sf = rq
		goto bZ
	}
	g2 = 0
	bS = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[144])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	Ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[145])))
	g3 = Fn5018(m, bS+667840, g2, Ew, Ex, Ey, Ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	if g3 == g2 {
		sf = g2
		goto bZ
	}
	EA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	EB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(EB)+76)) = at
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
	if bT == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	EC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ED = m.G9
	EE = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[146])))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if EC != ED {
		goto ej
	}
	EF = m.Env.PyDict_SetItem(m, c, rs, rt)
	a = m.M
	ru = EF
ek:
	rv = 0
	if ru < rv {
		E = rv
		F = g1
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rw = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rw {
		goto b0
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rx
	if rx != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
b0:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g5
	g6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	cS = 205
	if g6 == g5 {
		E = g5
		F = cS
		goto f
	}
	ry = 0
	rz = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[85])))
	EI = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[90])))
	EJ = m.Env.PyDict_SetItem(m, g6, EH, EI)
	a = m.M
	if EJ < ry {
		E = ry
		F = cS
		goto f
	}
	g7 = 0
	bU = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[147])))
	EL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[56])))
	EM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	EN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[148])))
	ao = Fn5018(m, bU+667856, g7, EK, EL, EM, EN)
	a = m.M
	if ao == g7 {
		E = g7
		F = cS
		goto f
	}
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = g8
	rA = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < rA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = rA + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rB = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rB {
		goto X
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = rC
	if rC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	EP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EQ = m.G9
	ER = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[149])))
	if EP != EQ {
		goto el
	}
	ES = m.Env.PyDict_SetItem(m, c, rD, ao)
	a = m.M
	rE = ES
em:
	rF = 0
	if rF <= rE {
		goto en
	}
	e = ao
	f = c
	g = 0
	h = cS
	i = rF
	j = l
	goto a
bZ:
	e = at
	f = c
	g = 0
	h = g1
	i = sf
	j = l
	goto a
ej:
	EG = m.Env.PyObject_SetItem(m, c, rs, rt)
	a = m.M
	ru = EG
	goto ek
el:
	ET = m.Env.PyObject_SetItem(m, c, rD, ao)
	a = m.M
	rE = ET
	goto em
en:
	rG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < rG {
		goto b1
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = rH
	if rH != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b1:
	ha = 230
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		b0 = c
		b1 = ha
		b2 = l
		goto t
	}
	rI = 0
	rJ = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[85])))
	EV = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[90])))
	EW = m.Env.PyDict_SetItem(m, au, EU, EV)
	a = m.M
	if EW < rI {
		se = rI
		goto b2
	}
	hb = 0
	bV = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[150])))
	EY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[56])))
	EZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	hc = Fn5018(m, bV+667872, hb, EX, EY, EZ, E0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hc
	if hc == hb {
		se = hb
		goto b2
	}
	E1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hc)
	a = m.M
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(E2)+76)) = au
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
	if bW == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E4 = m.G9
	E5 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[152])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E3 != E4 {
		goto eo
	}
	E6 = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = E6
ep:
	rN = 0
	if rM < rN {
		E = rN
		F = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rO = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < rO {
		goto b3
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = rP
	if rP != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b3:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = he
	hf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hf
	cT = 233
	if hf == he {
		E = he
		F = cT
		goto f
	}
	hg = 0
	rQ = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[85])))
	E9 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[34])))
	Fa = m.Env.PyDict_SetItem(m, hf, E8, E9)
	a = m.M
	if Fa < hg {
		z = c
		A = cT
		B = hg
		C = l
		goto e
	}
	bX = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[153])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[56])))
	Fd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	Fe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[154])))
	ap = Fn5018(m, bX+667888, 8, Fb, Fc, Fd, Fe)
	a = m.M
	if ap == 0 {
		u = c
		v = cT
		w = hg
		x = l
		goto d
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = hh
	rR = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rR {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = rR + 1
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rS = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < rS {
		goto Z
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = rT
	if rT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fh = m.G9
	Fi = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[123])))
	if Fg != Fh {
		goto eq
	}
	Fj = m.Env.PyDict_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fj
er:
	rW = 0
	if rW <= rV {
		goto es
	}
	e = ap
	f = c
	g = 0
	h = cT
	i = rW
	j = l
	goto a
b2:
	e = au
	f = c
	g = 0
	h = ha
	i = se
	j = l
	goto a
eo:
	E7 = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = E7
	goto ep
eq:
	Fk = m.Env.PyObject_SetItem(m, c, rU, ap)
	a = m.M
	rV = Fk
	goto er
es:
	rX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < rX {
		goto b4
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = rY
	if rY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
b4:
	rZ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[4])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[124])))
	Fn = m.G8
	aN = Fn5016(m, Fn, Fm, Fl, c)
	a = m.M
	if aN != 0 {
		goto et
	}
	r0 = 0
	r3 = r0
	r4 = r0
eu:
	e = r3
	f = c
	g = 0
	h = 133
	i = r4
	j = l
	goto a
ev:
	r5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < r5 {
		goto b5
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = r6
	if r6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r7 {
		goto b6
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r8
	if r8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b6:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto ew
	}
	r9 = 0
	hu = r9
	hv = r9
	hw = 1
	goto ak
et:
	Fo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	r1 = 0
	r2 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[1])))
	Fq = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[124])))
	Fr = m.Env.PyDict_SetItem(m, Fp, Fq, aN)
	a = m.M
	if r1 <= Fr {
		goto ev
	}
	r3 = aN
	r4 = r1
	goto eu
ew:
	sa = 0
	sb = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[1])))
	Ft = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[155])))
	Fu = m.Env.PyDict_SetItem(m, Fs, Ft, a7)
	a = m.M
	if !(sa <= Fu) {
		sC = 0
		sD = a7
		sE = 1
		sF = sa
		goto cC
	}
	sc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sc {
		goto k
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sd
	if sd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto k
ca:
	FC = m.Env.PyErr_Occurred(m)
	a = m.M
	if FC != 0 {
		goto k
	}
	FD = m.G1
	FE = m.G3
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	m.Env.PyErr_SetString(m, FF, FD+12424)
	a = m.M
	goto k
cc:
	s1 = 0
	goto cd
}
func Fn6902(m *base.Module, l0 int32) int32 {
	a := m.M
	var lR, p, lS, d2, lT, lU, lV, d3, d4, ck, cS, d5, d6, d7, d8, d9 int32
	var ea, cT, lW, lX, lY, lZ, cU, eb, cV, ec, l1, ed, cW, l2, ee, l3 int32
	var ef, eg, eh, ei, ej, ek, el, cX, D, br, em, en, cY, l4, l5, a7 int32
	var cl, aO, l6, l7, eo, ep, l8, eq, er, cZ, bs, l9, ma, c0, cm, c1 int32
	var c2, cn, co, c3, c4, cp, c5, mb, mc, es, et, cq, md, cr, eu, ev int32
	var me, ew, ex, c6, cs, ey, mf, ez, eA, c7, c8, eB, eC, eD, eE, eF int32
	var c9, eG, mg, mh, mi, eH, aJ, mj, eI, a8, mk, eJ, ml, eK, mm, eL int32
	var mn, eM, mo, eN, eO, mp, bt, bu, eP, eQ, eR, eS, eT, mq, eU, mr int32
	var ms, mt, mu, eV, bv, eW, eX, eY, eZ, mv, mw, da, mx, my, mz, e0 int32
	var e1, e2, e3, e4, e5, e6, mA, mB, mC, db, mD, e7, e8, e9, dc, fa int32
	var fb, dd, fc, fd, fe, ff, mE, mF, mG, de, mH, mI, mJ, mK, df, mL int32
	var mM, fg, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, af, m7, m8, m9, fh, a9, fi, fj, na, nb int32
	var nc, fk, fl, fm, ct, nd, ne, ba, fn, nf, ng, nh, fo, fp, fq, dg int32
	var ni, nj, nk, ag, fr, fs, cu, ft, bb, fu, nl, nm, nn, fv, fw, bc int32
	var fx, no, np, nq, fy, fz, fA, fB, dh, nr, ns, nt, ah, fC, fD, cv int32
	var fE, bd, fF, nu, nv, nw, fG, fH, be, fI, nx, ny, nz, fJ, fK, fL int32
	var fM, di, nA, nB, nC, ai, fN, fO, cw, fP, bf, fQ, nD, nE, nF, fR int32
	var fS, bg, fT, nG, nH, nI, fU, fV, fW, fX, fY, nJ, nK, aP, fZ, nL int32
	var f0, bh, f1, nM, nN, nO, f2, f3, f4, f5, cx, nP, nQ, nR, y, cy int32
	var f6, f7, f8, aK, f9, bi, ga, nS, nT, nU, gb, gc, bj, gd, nV, nW int32
	var nX, ge, gf, bk, gg, nY, nZ, n0, gh, gi, bl, gj, n1, n2, n3, gk int32
	var gl, gm, gn, n4, n5, aL, n6, gp, n7, gq, n8, n9, aQ, dj, gr, gs int32
	var t, gt, gu, gv, gw, cz, u, cA, gx, gy, E, cB, gz, gA, gB, oa int32
	var q, gC, gD, ob, oc, gE, gF, od, oe, gG, gH, gI, of, og, gJ, gK int32
	var oh, oi, gL, gM, gN, oj, ok, gO, gP, ol, om, gQ, gR, gS, on, oo int32
	var gT, gU, op, oq, gV, gW, gX, or, os, gY, dk, ot, ou, aR, ov, gZ int32
	var g0, ow, ox, oy, g1, g2, g3, g4, g5, g6, g7, g8, oz, oA, v, g9 int32
	var r, ha, hb, A, hc, hd, he, hf, oB, w, hg, oC, oD, hh, hi, bm int32
	var F, hj, hk, oE, oF, oG, hl, hm, oH, oI, oJ, hn, ho, oK, oL, oM int32
	var hp, bw, oN, oO, oP, oQ, aj, oR, oS, dl, hq, bx, oT, oU, oV, hr int32
	var oW, oX, hs, ht, hu, hv, hw, oY, oZ, aS, o0, hx, hy, o1, o2, o3 int32
	var hz, hA, hB, hC, hD, hE, hF, hG, o4, o5, z, hH, R, hI, hJ, hK int32
	var dm, aM, dn, hL, o6, o7, aq, hM, o8, o9, hN, hO, hP, hQ, pa, pb int32
	var aT, hR, pc, hS, hT, pd, pe, pf, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var pg, ph, aU, do, h2, pi, pj, bn, bo, h3, h4, h5, h6, x, h7, h8 int32
	var h9, j, dp, ia, ib, bp, k, ic, dq, id, ie, pk, b, ig, pl, pm int32
	var ih, ii, cC, l, B, ij, ik, pn, po, pp, il, im, pq, pr, ps, in int32
	var io, pt, pu, pv, ip, iq, pw, px, py, ir, by, pz, pA, pB, pC, ak int32
	var pD, pE, bz, pF, pG, pH, is, pI, pJ, it, iu, iv, iw, ar, ix, dr int32
	var iy, pK, pL, pM, bA, pN, pO, pP, pQ, as, pR, bB, pS, pT, pU, iz int32
	var pV, pW, iA, iB, iC, S, iD, iE, iF, pX, pY, pZ, ds, iG, p0, p1 int32
	var p2, bC, p3, p4, p5, p6, at, p7, bD, p8, p9, qa, iH, qb, qc, iI int32
	var iJ, iK, iL, G, iM, iN, iO, qd, qe, qf, iP, iQ, qg, qh, qi, dt int32
	var iR, qj, qk, ql, bE, qm, qn, qo, qp, al, qq, qr, du, iS, bF, qs int32
	var qt, qu, iT, qv, qw, iU, iV, iW, T, iX, iY, iZ, qx, qy, qz, i0 int32
	var i1, qA, qB, qC, i2, bG, qD, qE, qF, qG, au, qH, bH, qI, qJ, qK int32
	var i3, qL, qM, i4, i5, i6, i7, av, i8, dv, i9, qN, qO, qP, bI, qQ int32
	var qR, qS, qT, aw, qU, bJ, qV, qW, qX, ja, qY, qZ, jb, jc, jd, ax int32
	var je, dw, jf, q0, q1, q2, bK, q3, q4, q5, q6, ay, q7, bL, q8, q9 int32
	var ra, jg, rb, rc, jh, ji, jj, jk, U, jl, jm, jn, rd, re, rf, dx int32
	var jo, rg, rh, ri, bM, rj, rk, rl, rm, am, rn, ro, dy, jp, bN, rp int32
	var rq, rr, jq, rs, rt, jr, js, jt, az, ju, dz, jv, ru, rv, rw, bO int32
	var rx, ry, rz, rA, aA, rB, bP, rC, rD, rE, jw, rF, rG, jx, jy, jz int32
	var jA, aB, jB, dA, jC, rH, rI, rJ, bQ, rK, rL, rM, rN, aC, rO, bR int32
	var rP, rQ, rR, jD, rS, rT, jE, jF, jG, aD, jH, dB, jI, rU, rV, rW int32
	var bS, rX, rY, rZ, r0, aE, r1, bT, r2, r3, r4, jJ, r5, r6, jK, jL int32
	var jM, jN, V, jO, jP, jQ, r7, r8, r9, dC, jR, sa, sb, sc, bU, sd int32
	var se, sf, sg, aF, sh, bV, si, sj, sk, jS, sl, sm, jT, jU, jV, W int32
	var jW, jX, jY, sn, so, sp, dD, jZ, sq, sr, ss, bW, st, su, sv, sw int32
	var aG, sx, bX, sy, sz, sA, j0, sB, sC, j1, j2, j3, j4, H, j5, j6 int32
	var j7, sD, sE, sF, j8, j9, sG, sH, sI, dE, ka, sJ, sK, sL, bY, sM int32
	var sN, sO, sP, an, sQ, sR, dF, kb, bZ, sS, sT, sU, kc, sV, sW, kd int32
	var ke, kf, I, kg, kh, ki, sX, sY, sZ, kj, kk, s0, s1, s2, dG, kl int32
	var s3, s4, s5, b0, s6, s7, s8, s9, ao, ta, tb, dH, km, b1, tc, td int32
	var te, kn, tf, tg, ko, kp, kq, kr, X, ks, kt, ku, th, ti, tj, dI int32
	var kv, tk, tl, tm, b2, tn, to, tp, tq, aH, tr, b3, ts, tt, tu, kw int32
	var tv, tw, kx, ky, kz, tx, ty, aN, kA, tz, kB, kC, kD, kE, tA, tB int32
	var tC, kF, kG, kH, kI, kJ, kK, kL, kM, dJ, dK, tD, kN, tE, s, cD int32
	var Y, kO, kP, tF, tG, tH, kQ, kR, tI, tJ, tK, kS, kT, tL, tM, tN int32
	var dL, b4, tO, tP, tQ, tR, ap, tS, tT, dM, kU, b5, tU, tV, tW, kV int32
	var tX, tY, kW, kX, kY, kZ, aV, C, k0, k1, tZ, t0, t1, k2, k3, t2 int32
	var t3, t4, k4, k5, t5, t6, t7, dN, k6, t8, t9, ua, b6, ub, uc, ud int32
	var ue, aI, uf, b7, ug, uh, ui, k7, uj, uk, k8, k9, la, lb, lc, ul int32
	var um, ld, un, aW, uo, le, lf, up, uq, ur, lg, lh, li, lj, bq, lk int32
	var ll, us, ut, uu, lm, ln, lo, aX, aY, aZ, dO, lp, lq, lr, ls, dP int32
	var dQ, dR, dS, dT, lt, b8, b9, ca, cb, J, K, dU, a0, a1, a2, a3 int32
	var cE, cF, cG, cH, cI, lu, dV, dW, dX, lv, L, N, O, P, Q, lw int32
	var d, c, e, f, g, h, i, lx, ly, Z, aa, ab, ac, ad, ae, lz int32
	var lA, cc, cd, ce, cf, cg, cJ, cK, cL, cM, cN, lB, lC, ch, ci, cj int32
	var a4, lD, lE, cO, cP, cQ, lF, lG, a5, a6, lH, lI, lJ, uv, uw, ux int32
	var dY, dZ, lK, lL, n, o, uy, lM, uz, uA, d0, lN, cR, uB, lO, lP int32
	var uC, uD, uE, uF, uG, uH, lQ, d1 int32
	var uI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l1, ov, oR, o0, pc, pD, pE, pR, p7, qq, qH, qU, q7, rn, rB, rO
	_, _, _, _, _, _, _, _, _, _ = r1, sh, sx, sQ, ta, tr, tz, tS, uf, uo
	lR = m.G0
	p = lR - 256
	m.G0 = p
	lS = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[156])))
	if d2 == 0 {
		goto bf
	}
	if d2 != l0 {
		goto bg
	}
	d1 = 0
M:
	m.G0 = p + 256
	return d1
bf:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + 1
bh:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[156]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[157]))) = ck
	cS = 0
	if ck != 0 {
		goto bi
	}
	n = cS
	o = 1
b:
	uy = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[156])))
	if lM == 0 {
		goto bj
	}
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[157])))
	if n^1|base.B2i32(uA == 0) != 0 {
		cR = lM
		goto bk
	}
	d0 = m.G1
	Fn6933(m, d0+11750, o, d0+944)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[156])))
	if lN == 0 {
		goto f
	}
	cR = lN
bk:
	uB = m.G1
	*(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[156]))) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lO {
		goto f
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lP
	if lP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
f:
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[156])))
	if uH != 0 {
		goto bl
	}
	lQ = -1
bm:
	d1 = lQ
	goto M
bg:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+84588)
	a = m.M
	d1 = -1
	goto M
bi:
	d5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d5 + 1
bn:
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[158]))) = d7
	if d7 == 0 {
		n = cS
		o = 1
		goto b
	}
	d8 = m.G1
	d9 = m.Env.PyImport_AddModuleRef(m, d8+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[159]))) = d9
	if d9 == 0 {
		n = cS
		o = 1
		goto b
	}
	ea = 0
	cT = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[156])))
	lX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[158])))
	lY = m.Env.PyObject_SetAttrString(m, lW, cT+71284, lX)
	a = m.M
	if !(ea <= lY) {
		n = ea
		o = 1
		goto b
	}
	lZ = m.G7
	cU = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if cU&-65536 == 51314688 {
		goto bo
	}
	eb = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(cU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(cU)>>(uint(eb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cV + 11755
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cV + 38923
	ec = p + 48
	l1 = m.Env.PyOS_snprintf(m, ec, int32(200), cV+58098, p+eb)
	a = m.M
	ed = 1
	cW = 0
	l2 = m.Env.PyErr_WarnEx(m, cW, ec, ed)
	a = m.M
	if l2 < cW {
		n = cW
		o = ed
		goto b
	}
bo:
	ee = 0
	l3 = m.G1
	ef = m.Env.PyTuple_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[160]))) = ef
	if ef == 0 {
		n = ee
		o = 1
		goto b
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, eh+89434, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[161]))) = ei
	if ei == 0 {
		n = eg
		o = 1
		goto b
	}
	ej = 0
	ek = m.G1
	el = m.Env.PyUnicode_FromStringAndSize(m, ek+89434, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[162]))) = el
	if el == 0 {
		n = ej
		o = 1
		goto b
	}
	cX = 0
	D = m.Env.PyBytes_FromStringAndSize(m, cX, int32(2666))
	a = m.M
	if D == cX {
		n = cX
		o = 1
		goto b
	}
	br = D + 16
	em = 0
	en = em
	cY = em
bp:
	l4 = m.G1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+410816+cY))))
	a7 = en
	cl = l5 | 65280
	aO = cY + 1
bq:
	if cl&1 == 0 {
		goto br
	}
	l6 = m.G1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+410816+aO))))
	*(*uint8)(unsafe.Add(a, uint32(br+a7))) = uint8(l7)
	eo = 1
	cn = a7 + eo
	co = aO + eo
bs:
	if 2666 <= uint32(cn) {
		goto bt
	}
	if cl&512 == 0 {
		en = cn
		cY = co
		goto bp
	}
	a7 = cn
	cl = int32(uint32(cl) >> 1)
	aO = co
	goto bq
bt:
	if co != 1579 {
		goto bu
	}
	c3 = 0
	c4 = c3
	cp = c3
	c5 = c3
bv:
	mb = m.G1
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+410096+cp))))
	es = mc & 127
	et = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, br+c4, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = cq
	if cq == et {
		cr = cq
		goto N
	}
	if uint32(c5) < 36 {
		cr = cq
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cr = md
N:
	if cr != 0 {
		goto bw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	n = 0
	o = 1
	goto b
br:
	ep = aO + 2
	l8 = m.G1
	eq = l8 + 410816 + aO
	er = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	cZ = er & 255
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(eq+1))))
	if er <= -1 {
		goto bx
	}
	c0 = ep
	cm = bs
	c1 = cZ
P:
	c2 = cm + 3
	if c2 == 0 {
		goto by
	}
	base.MemoryCopy(m, br+a7, br+(a7-(c1+cm))+-3, c2)
by:
	cn = c2 + a7
	co = c0
	goto bs
bx:
	if !(base.I32_extend8_s(bs) < 0) {
		c0 = ep
		cm = bs & 31
		c1 = bs<<2&384 + cZ
		goto P
	}
	l9 = m.G1
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+410816+aO+2))))
	c0 = aO + 3
	cm = ma
	c1 = bs<<7&16256 + cZ
	goto P
bu:
	uv = m.G1
	uw = m.G6
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	m.Env.PyErr_SetString(m, ux, uv+57320)
	a = m.M
	dY = 0
	dZ = 1
	lK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lK {
		n = dY
		o = dZ
		goto b
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lL
	if lL != 0 {
		n = dY
		o = dZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = dY
	o = dZ
	goto b
bz:
	c6 = ew
	cs = -68
bA:
	ey = m.G1
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ey+410736+cs+68))))
	ez = mf & 127
	eA = m.Env.PyBytes_FromStringAndSize(m, br+c6, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey+811844+cs+1012))) = eA
	if eA != 0 {
		goto bB
	}
	c7 = 0
	c8 = 1
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eB {
		n = c7
		o = c8
		goto b
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eC
	if eC != 0 {
		n = c7
		o = c8
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = c7
	o = c8
	goto b
bw:
	me = m.G1
	*(*int32)(unsafe.Add(a, uint32(me+811844+cp+308))) = cr
	ew = c4 + es
	ex = c5 + 1
	if ex != 159 {
		c4 = ew
		cp = cp + 4
		c5 = ex
		goto bv
	}
	goto bz
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	c9 = 308
bD:
	eG = 1
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+811844+c9)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto bE
	}
	eH = c9 + 4
	if eH == 1012 {
		goto bF
	}
	c9 = eH
	goto bD
bB:
	eD = cs + 4
	if eD != 0 {
		c6 = c6 + ez
		cs = eD
		goto bA
	}
	goto bC
bF:
	aJ = 0
	mj = m.G1
	eI = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[163]))) = eI
	if eI == aJ {
		n = aJ
		o = eG
		goto b
	}
	a8 = 1
	mk = m.G1
	eJ = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[164]))) = eJ
	if eJ == 0 {
		n = aJ
		o = a8
		goto b
	}
	ml = m.G1
	eK = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[165]))) = eK
	if eK == 0 {
		n = aJ
		o = a8
		goto b
	}
	mm = m.G1
	eL = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[166]))) = eL
	if eL == 0 {
		n = aJ
		o = a8
		goto b
	}
	mn = m.G1
	eM = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[167]))) = eM
	if eM == 0 {
		n = aJ
		o = a8
		goto b
	}
	mo = m.G1
	eN = m.Env.PyLong_FromLong(m, int32(1006))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[168]))) = eN
	if eN == 0 {
		n = aJ
		o = a8
		goto b
	}
	eO = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eO == 0 {
		goto k
	}
	mp = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, mp+80167, int32(9))
	a = m.M
	if bt == 0 {
		goto k
	}
	bu = m.Env.PyObject_GetItem(m, eO, bt)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eQ
	if eQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
R:
	if bu == 0 {
		goto k
	}
	eR = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	if eR == -1 {
		goto k
	}
	mq = m.G1
	*(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[169]))) = eR
bG:
	mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if mt != 0 {
		goto c
	}
	mu = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = mu
	eV = 1
	bv = m.Env.PyTuple_Pack(m, eV, p)
	a = m.M
	if bv == 0 {
		goto bH
	}
	eW = m.G1
	eX = Fn6903(m, 0, eW+698848, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[170]))) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eY {
		da = eX
		goto bI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eZ
	if eZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bJ:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[170])))
	da = mw
bI:
	if da != 0 {
		e0 = da
		goto T
	}
bH:
	mx = m.Env.PyErr_Occurred(m)
	a = m.M
	if mx == 0 {
		goto bK
	}
	n = 1
	o = eV
	goto b
bE:
	n = 0
	o = eG
	goto b
k:
	eU = 1
	mr = m.G1
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[169]))) = eU
	ms = m.Env.PyErr_Occurred(m)
	a = m.M
	if ms == 0 {
		goto bG
	}
	n = 1
	o = eU
	goto b
c:
	lJ = 1
	n = lJ
	o = lJ
	goto b
T:
	e1 = m.G1
	e2 = 0
	e3 = Fn6903(m, e0, e1+698936, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[171]))) = e3
	if e3 == e2 {
		goto bL
	}
	e4 = m.G1
	e5 = 0
	e6 = Fn6903(m, e5, e4+698956, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[172]))) = e6
	if e6 != 0 {
		goto bM
	}
bL:
	mA = m.Env.PyErr_Occurred(m)
	a = m.M
	if mA != 0 {
		goto c
	}
bM:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto c
	}
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC != 0 {
		goto c
	}
	db = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[170])))
	e7 = 0
	e8 = Fn6903(m, mD, db+699520, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[173]))) = e8
	if e8 == e7 {
		goto m
	}
	e9 = m.G1
	dc = 0
	fa = Fn6903(m, dc, e9+699540, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[174]))) = fa
	if fa == dc {
		goto m
	}
	fb = m.G1
	dd = 0
	fc = Fn6903(m, dd, fb+699560, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[175]))) = fc
	if fc == dd {
		goto m
	}
	fd = m.G1
	fe = 0
	ff = Fn6903(m, fe, fd+699580, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[176]))) = ff
	if ff != 0 {
		goto bN
	}
m:
	mE = m.Env.PyErr_Occurred(m)
	a = m.M
	if mE != 0 {
		goto c
	}
bN:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[177])))
	if mG == 0 {
		goto bO
	}
	de = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[156])))
	mI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[178])))
	mJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[179])))
	mK = m.Env.PyObject_SetAttr(m, mH, mI, mJ)
	a = m.M
	if mK < 0 {
		goto c
	}
bO:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto c
	}
	mL = m.G1
	mM = m.Env.PyDict_GetItemString(m, df, mL+11755)
	a = m.M
	if mM != 0 {
		goto bP
	}
	fg = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[156])))
	mO = m.Env.PyDict_SetItemString(m, df, fg+11755, mN)
	a = m.M
	if mO < 0 {
		goto c
	}
bP:
	mP = Fn6904(m)
	a = m.M
	if mP < 0 {
		goto c
	}
	mQ = Fn6905(m)
	a = m.M
	if mQ < 0 {
		goto c
	}
	mR = Fn6906(m)
	a = m.M
	if mR < 0 {
		goto c
	}
	mS = Fn6907(m)
	a = m.M
	if mS < 0 {
		goto c
	}
	mT = Fn6908(m)
	a = m.M
	if mT < 0 {
		goto c
	}
	mU = Fn6909(m)
	a = m.M
	if mU < 0 {
		goto c
	}
	mV = Fn6910(m)
	a = m.M
	if mV < 0 {
		goto c
	}
	mW = Fn6911(m)
	a = m.M
	if mW < 0 {
		goto c
	}
	mX = Fn6912(m)
	a = m.M
	if mX < 0 {
		goto c
	}
	mY = Fn6913(m)
	a = m.M
	if mY < 0 {
		goto c
	}
	mZ = Fn6914(m)
	a = m.M
	if mZ < 0 {
		goto c
	}
	m0 = Fn6915(m)
	a = m.M
	if m0 < 0 {
		goto c
	}
	m1 = Fn6916(m)
	a = m.M
	if m1 < 0 {
		goto c
	}
	m2 = Fn6917(m)
	a = m.M
	if m2 < 0 {
		goto c
	}
	m3 = Fn6918(m)
	a = m.M
	if m3 < 0 {
		goto c
	}
	m4 = Fn6919(m)
	a = m.M
	if m4 < 0 {
		goto c
	}
	m5 = Fn6920(m)
	a = m.M
	if m5 < 0 {
		goto c
	}
	m6 = Fn6921(m)
	a = m.M
	if m6 < 0 {
		goto c
	}
	af = 1
	m7 = Fn6922(m)
	a = m.M
	if 0 <= m7 {
		goto bQ
	}
	n = af
	o = 1
	goto b
bK:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[170])))
	e0 = mz
	goto T
bQ:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[180])))
	fh = 0
	a9 = Fn6923(m, m9, fh, fh)
	a = m.M
	if a9 == 0 {
		n = af
		o = 3
		goto b
	}
	fi = 0
	fj = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[157])))
	nb = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[180])))
	nc = m.Env.PyDict_SetItem(m, na, nb, a9)
	a = m.M
	if fi <= nc {
		goto bR
	}
	fk = 0
	L = 3
	N = a9
	O = fi
	P = fk
	Q = fk
e:
	lw = 0
	d = L
	c = N
	e = lw
	f = lw
	g = O
	h = P
	i = Q
a:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lx {
		goto U
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ly
	if ly != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if e == 0 {
		cc = d
		cd = f
		ce = g
		cf = h
		cg = i
		goto n
	}
	Z = d
	aa = e
	ab = f
	ac = g
	ad = h
	ae = i
g:
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		cc = Z
		cd = ab
		ce = ac
		cf = ad
		cg = ae
		goto n
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA != 0 {
		cc = Z
		cd = ab
		ce = ac
		cf = ad
		cg = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cc = Z
	cd = ab
	ce = ac
	cf = ad
	cg = ae
n:
	if cd == 0 {
		ch = cc
		ci = ce
		cj = cf
		a4 = cg
		goto o
	}
	cJ = cc
	cK = cd
	cL = ce
	cM = cf
	cN = cg
bS:
	lB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lB {
		ch = cJ
		ci = cL
		cj = cM
		a4 = cN
		goto o
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lC
	if lC != 0 {
		ch = cJ
		ci = cL
		cj = cM
		a4 = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	ch = cJ
	ci = cL
	cj = cM
	a4 = cN
o:
	if a4 == 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lD {
		goto p
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lE
	if lE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	if cj == 0 {
		a5 = ch
		a6 = ci
		goto q
	}
	cO = ch
	cP = ci
	cQ = cj
bT:
	lF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lF {
		a5 = cO
		a6 = cP
		goto q
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lG
	if lG != 0 {
		a5 = cO
		a6 = cP
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	a5 = cO
	a6 = cP
q:
	if a6 == 0 {
		n = af
		o = a5
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lH {
		n = af
		o = a5
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lI
	if lI != 0 {
		n = af
		o = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	n = af
	o = a5
	goto b
bR:
	fl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
V:
	ct = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[181])))
	ba = Fn6923(m, ne, ct, ct)
	a = m.M
	if ba == 0 {
		n = af
		o = 4
		goto b
	}
	fn = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[157])))
	ng = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[181])))
	nh = m.Env.PyDict_SetItem(m, nf, ng, ba)
	a = m.M
	if !(0 <= nh) {
		fo = 0
		L = 4
		N = ba
		O = ct
		P = fo
		Q = fo
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto W
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
W:
	dg = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[184])))
	ag = Fn6923(m, nk, p+48, 2)
	a = m.M
	if ag == 0 {
		n = af
		o = 5
		goto b
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[183])))
	cu = 5
	ft = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[182])))
	bb = Fn6924(m, ag, ft)
	a = m.M
	if bb == 0 {
		dV = cu
		dW = ag
		dX = ct
		goto r
	}
	fu = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[157])))
	nn = m.Env.PyDict_SetItem(m, nm, ft, bb)
	a = m.M
	if nn < fu {
		a0 = cu
		a1 = ag
		a2 = bb
		a3 = fu
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	bc = Fn6924(m, ag, fs)
	a = m.M
	if bc == 0 {
		J = cu
		K = ag
		goto d
	}
	fx = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[157])))
	nq = m.Env.PyDict_SetItem(m, np, fs, bc)
	a = m.M
	if nq < fx {
		b8 = cu
		b9 = ag
		ca = bc
		cb = fx
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Y:
	fA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	dh = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[187])))
	ah = Fn6923(m, nt, p+48, 2)
	a = m.M
	if ah != 0 {
		goto bU
	}
	n = af
	o = 6
	goto b
r:
	lv = 0
	L = dV
	N = dW
	O = dX
	P = lv
	Q = lv
	goto e
l:
	lu = 0
	d = cE
	c = cF
	e = cG
	f = lu
	g = cH
	h = cI
	i = lu
	goto a
h:
	cE = a0
	cF = a1
	cG = a2
	cH = a3
	cI = 0
	goto l
d:
	dU = 0
	L = J
	N = K
	O = dU
	P = dU
	Q = dU
	goto e
j:
	cE = b8
	cF = b9
	cG = ca
	cH = 0
	cI = cb
	goto l
bU:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[186])))
	cv = 6
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[185])))
	bd = Fn6924(m, ah, fE)
	a = m.M
	if bd == 0 {
		J = cv
		K = ah
		goto d
	}
	fF = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[157])))
	nw = m.Env.PyDict_SetItem(m, nv, fE, bd)
	a = m.M
	if nw < fF {
		a0 = cv
		a1 = ah
		a2 = bd
		a3 = fF
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto aa
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	be = Fn6924(m, ah, fD)
	a = m.M
	if be == 0 {
		J = cv
		K = ah
		goto d
	}
	fI = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[157])))
	nz = m.Env.PyDict_SetItem(m, ny, fD, be)
	a = m.M
	if nz < fI {
		b8 = cv
		b9 = ah
		ca = be
		cb = fI
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fJ {
		goto ab
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fK
	if fK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto ac
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	di = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[190])))
	ai = Fn6923(m, nC, p+48, 2)
	a = m.M
	if ai == 0 {
		n = af
		o = 8
		goto b
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[189])))
	cw = 8
	fP = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[188])))
	bf = Fn6924(m, ai, fP)
	a = m.M
	if bf == 0 {
		J = cw
		K = ai
		goto d
	}
	fQ = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[157])))
	nF = m.Env.PyDict_SetItem(m, nE, fP, bf)
	a = m.M
	if nF < fQ {
		a0 = cw
		a1 = ai
		a2 = bf
		a3 = fQ
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto ad
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ad:
	bg = Fn6924(m, ai, fO)
	a = m.M
	if bg == 0 {
		J = cw
		K = ai
		goto d
	}
	fT = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[157])))
	nI = m.Env.PyDict_SetItem(m, nH, fO, bg)
	a = m.M
	if nI < fT {
		b8 = cw
		b9 = ai
		ca = bg
		cb = fT
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fU {
		goto ae
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fV
	if fV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	fY = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[192])))
	aP = Fn6923(m, nK, p+48, 1)
	a = m.M
	if aP == 0 {
		n = 1
		o = 9
		goto b
	}
	fZ = 9
	nL = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[191])))
	bh = Fn6924(m, aP, f0)
	a = m.M
	if bh == 0 {
		J = fZ
		K = aP
		goto d
	}
	f1 = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[157])))
	nO = m.Env.PyDict_SetItem(m, nN, f0, bh)
	a = m.M
	if nO < f1 {
		b8 = fZ
		b9 = aP
		ca = bh
		cb = f1
		goto j
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	cx = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = nQ
	uI = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = uI
	nR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[196])))
	y = Fn6923(m, nR, p+48, 4)
	a = m.M
	if y == 0 {
		n = 1
		o = 10
		goto b
	}
	cy = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[197])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[195])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[194])))
	aK = 10
	f9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[193])))
	bi = Fn6924(m, y, f9)
	a = m.M
	if bi == 0 {
		J = aK
		K = y
		goto d
	}
	ga = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[157])))
	nU = m.Env.PyDict_SetItem(m, nT, f9, bi)
	a = m.M
	if nU < ga {
		a0 = aK
		a1 = y
		a2 = bi
		a3 = ga
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	bj = Fn6924(m, y, f8)
	a = m.M
	if bj == 0 {
		J = aK
		K = y
		goto d
	}
	gd = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[157])))
	nX = m.Env.PyDict_SetItem(m, nW, f8, bj)
	a = m.M
	if nX < gd {
		a0 = aK
		a1 = y
		a2 = bj
		a3 = gd
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ge {
		goto aj
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf
	if gf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	bk = Fn6924(m, y, f7)
	a = m.M
	if bk == 0 {
		J = aK
		K = y
		goto d
	}
	gg = 0
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[157])))
	n0 = m.Env.PyDict_SetItem(m, nZ, f7, bk)
	a = m.M
	if n0 < gg {
		a0 = aK
		a1 = y
		a2 = bk
		a3 = gg
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto ak
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	bl = Fn6924(m, y, f6)
	a = m.M
	if bl == 0 {
		J = aK
		K = y
		goto d
	}
	gj = 0
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[157])))
	n3 = m.Env.PyDict_SetItem(m, n2, f6, bl)
	a = m.M
	if n3 < gj {
		b8 = aK
		b9 = y
		ca = bl
		cb = gj
		goto j
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		goto al
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gl
	if gl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	gm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gm {
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gn
	if gn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[180])))
	aL = Fn6925(m, n5)
	a = m.M
	if aL == 0 {
		n = 1
		o = 13
		goto b
	}
	n6 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[198])))
	n7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gq == 0 {
		goto bV
	}
	n8 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aL, gp)
	a = m.M
	aQ = n8
bW:
	if aQ != 0 {
		goto bX
	}
	dj = 0
	L = 13
	N = aL
	O = dj
	P = dj
	Q = dj
	goto e
bV:
	n9 = m.Env.PyObject_GetAttr(m, aL, gp)
	a = m.M
	aQ = n9
	goto bW
bX:
	gr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aQ
	t = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if t != 0 {
		goto bY
	}
	gt = 0
	dQ = 13
	dR = aQ
	dS = gt
	dT = gt
ao:
	lt = 0
	Z = dQ
	aa = dR
	ab = dS
	ac = lt
	ad = lt
	ae = dT
	goto g
bY:
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gu {
		goto ap
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gv
	if gv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	gw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gw {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gw + 1
bZ:
	cz = 13
	u = Fn6926(m, t)
	a = m.M
	if u == 0 {
		cA = 0
		d = cz
		c = t
		e = t
		f = cA
		g = cA
		h = cA
		i = cA
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aq
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	E = Fn6927(m, u)
	a = m.M
	if E == 0 {
		cB = 0
		d = cz
		c = t
		e = cB
		f = u
		g = cB
		h = cB
		i = cB
		goto a
	}
	gz = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[199])))
	oa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[200])))
	q = Fn6928(m, E, u, gB, gB, oa, gz)
	a = m.M
	if q == 0 {
		gC = 0
		d = cz
		c = t
		e = E
		f = u
		g = gz
		h = gC
		i = gC
		goto a
	}
	if u == t {
		goto b0
	}
	gD = 0
	ob = m.G1
	oc = m.Env.PyDict_SetItemString(m, q, ob+71720, t)
	a = m.M
	if !(gD <= oc) {
		d = cz
		c = t
		e = E
		f = u
		g = 0
		h = gD
		i = q
		goto a
	}
b0:
	gE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gE {
		goto ar
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gF
	if gF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	od = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oe = m.G9
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[163])))
	gI = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[201])))
	if od != oe {
		goto b1
	}
	of = m.Env.PyDict_SetItem(m, q, gI, gH)
	a = m.M
	gJ = of
b2:
	gK = 0
	if gK <= gJ {
		goto b3
	}
	Z = 14
	aa = E
	ab = u
	ac = 0
	ad = gK
	ae = q
	goto g
b1:
	og = m.Env.PyObject_SetItem(m, q, gI, gH)
	a = m.M
	gJ = og
	goto b2
b3:
	oh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oi = m.G9
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[164])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[202])))
	if oh != oi {
		goto b4
	}
	oj = m.Env.PyDict_SetItem(m, q, gN, gM)
	a = m.M
	gO = oj
b5:
	gP = 0
	if gP <= gO {
		goto b6
	}
	Z = 15
	aa = E
	ab = u
	ac = 0
	ad = gP
	ae = q
	goto g
b4:
	ok = m.Env.PyObject_SetItem(m, q, gN, gM)
	a = m.M
	gO = ok
	goto b5
b6:
	ol = *(*int32)(unsafe.Add(a, uint32(q)+4))
	om = m.G9
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[165])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[203])))
	if ol != om {
		goto b7
	}
	on = m.Env.PyDict_SetItem(m, q, gS, gR)
	a = m.M
	gT = on
b8:
	gU = 0
	if gU <= gT {
		goto b9
	}
	Z = 16
	aa = E
	ab = u
	ac = 0
	ad = gU
	ae = q
	goto g
b7:
	oo = m.Env.PyObject_SetItem(m, q, gS, gR)
	a = m.M
	gT = oo
	goto b8
b9:
	op = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oq = m.G9
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[166])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[204])))
	if op != oq {
		goto ca
	}
	or = m.Env.PyDict_SetItem(m, q, gX, gW)
	a = m.M
	gY = or
cb:
	dk = 0
	if dk <= gY {
		goto cc
	}
	Z = 17
	aa = E
	ab = u
	ac = 0
	ad = dk
	ae = q
	goto g
ca:
	os = m.Env.PyObject_SetItem(m, q, gX, gW)
	a = m.M
	gY = os
	goto cb
cc:
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[199])))
	aR = Fn6929(m, E, ou, u, q)
	a = m.M
	if aR == 0 {
		Z = 13
		aa = E
		ab = u
		ac = 0
		ad = dk
		ae = q
		goto g
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	gZ = 0
	g0 = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[157])))
	ox = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[199])))
	oy = m.Env.PyDict_SetItem(m, ow, ox, aR)
	a = m.M
	if !(gZ <= oy) {
		d = 13
		c = aR
		e = E
		f = u
		g = gZ
		h = 0
		i = q
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto as
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	g5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g5 {
		goto au
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g6
	if g6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g7 {
		goto av
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g8
	if g8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = oA
	v = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if v == 0 {
		n = 1
		o = 20
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g9 + 1
cd:
	r = Fn6926(m, v)
	a = m.M
	if r == 0 {
		dQ = 20
		dR = v
		dS = v
		dT = 0
		goto ao
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto aw
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	A = Fn6927(m, r)
	a = m.M
	if A == 0 {
		hc = 0
		cJ = 20
		cK = v
		cL = hc
		cM = hc
		cN = r
		goto bS
	}
	hd = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[205])))
	oB = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[200])))
	w = Fn6928(m, A, r, hf, hf, oB, hd)
	a = m.M
	if w == 0 {
		Z = 20
		aa = A
		ab = v
		ac = 0
		ad = hd
		ae = r
		goto g
	}
	if r == v {
		goto ce
	}
	hg = 0
	oC = m.G1
	oD = m.Env.PyDict_SetItemString(m, w, oC+71720, v)
	a = m.M
	if !(hg <= oD) {
		d = 20
		c = w
		e = A
		f = v
		g = hg
		h = 0
		i = r
		goto a
	}
ce:
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		goto ax
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hi
	if hi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	bm = 21
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		ls = bm
		goto ay
	}
	hj = 0
	hk = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[206])))
	oF = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[207])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if hj <= oG {
		goto cf
	}
	d = bm
	c = w
	e = A
	f = F
	g = hj
	h = 0
	i = r
	goto a
ay:
	dP = 0
	d = ls
	c = w
	e = A
	f = dP
	g = dP
	h = dP
	i = r
	goto a
cf:
	hl = 0
	hm = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[208])))
	oI = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[209])))
	oJ = m.Env.PyDict_SetItem(m, F, oH, oI)
	a = m.M
	if !(hl <= oJ) {
		d = bm
		c = w
		e = A
		f = F
		g = hl
		h = 0
		i = r
		goto a
	}
	hn = 0
	ho = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[210])))
	oL = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[211])))
	oM = m.Env.PyDict_SetItem(m, F, oK, oL)
	a = m.M
	if !(hn <= oM) {
		d = bm
		c = w
		e = A
		f = F
		g = hn
		h = 0
		i = r
		goto a
	}
	hp = 0
	bw = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[212])))
	oO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[200])))
	oP = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[213])))
	aj = Fn6930(m, bw+698544, hp, oN, oO, oP, oQ)
	a = m.M
	if aj == 0 {
		d = bm
		c = w
		e = A
		f = F
		g = hp
		h = 0
		i = r
		goto a
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = dl
	hq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hq {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hq + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = F
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bx + 1
	if bx == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	oT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oU = m.G9
	oV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[215])))
	if oT != oU {
		goto ch
	}
	oW = m.Env.PyDict_SetItem(m, w, hr, aj)
	a = m.M
	hs = oW
ci:
	ht = 0
	if ht <= hs {
		goto cj
	}
	d = bm
	c = w
	e = A
	f = ht
	g = 0
	h = aj
	i = r
	goto a
ch:
	oX = m.Env.PyObject_SetItem(m, w, hr, aj)
	a = m.M
	hs = oX
	goto ci
cj:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		goto az
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
az:
	hw = 20
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[205])))
	aS = Fn6929(m, A, oZ, r, w)
	a = m.M
	if aS == 0 {
		ls = hw
		goto ay
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[157])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[205])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aS)
	a = m.M
	if !(hx <= o3) {
		d = hw
		c = w
		e = A
		f = hx
		g = 0
		h = aS
		i = r
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto aA
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aA:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hB {
		goto aB
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hC
	if hC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hD {
		goto aC
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hE
	if hE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hF {
		goto aD
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	o4 = m.G6
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = o5
	z = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if z == 0 {
		n = 1
		o = 26
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hH + 1
ck:
	R = Fn6926(m, z)
	a = m.M
	if R == 0 {
		dQ = 26
		dR = z
		dS = 0
		dT = z
		goto ao
	}
	hI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hI {
		goto aE
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hJ
	if hJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	hK = 0
	dm = 26
	aM = Fn6927(m, R)
	a = m.M
	if aM == 0 {
		L = dm
		N = R
		O = hK
		P = 0
		Q = z
		goto e
	}
	dn = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[216])))
	o6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[200])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[217])))
	aq = Fn6928(m, aM, R, hL, hL, o6, o7)
	a = m.M
	if aq != 0 {
		goto cl
	}
	hN = hK
	hO = 0
cm:
	lp = hN
	lq = hO
	lr = z
cn:
	d = dm
	c = R
	e = aM
	f = 0
	g = lp
	h = lq
	i = lr
	goto a
aF:
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		goto aG
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hQ
	if hQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[216])))
	aT = Fn6929(m, aM, pb, R, aq)
	a = m.M
	if aT != 0 {
		goto co
	}
	hR = 0
	lp = hR
	lq = aq
	lr = hR
	goto cn
cl:
	if R == z {
		goto aF
	}
	hM = 0
	o8 = m.G1
	o9 = m.Env.PyDict_SetItemString(m, aq, o8+71720, z)
	a = m.M
	if hM <= o9 {
		goto aF
	}
	hN = hM
	hO = aq
	goto cm
co:
	pc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	hS = 0
	hT = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[157])))
	pe = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[216])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, aT)
	a = m.M
	if !(hS <= pf) {
		d = dm
		c = R
		e = aM
		f = hS
		g = 0
		h = aq
		i = aT
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto aH
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aJ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto aK
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h1
	if h1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[188])))
	aU = Fn6925(m, ph)
	a = m.M
	if aU == 0 {
		n = 1
		o = 32
		goto b
	}
	do = 0
	h2 = 32
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[189])))
	bn = Fn6925(m, pj)
	a = m.M
	if bn == do {
		dV = h2
		dW = aU
		dX = do
		goto r
	}
	bo = Fn6931(m, aU, bn)
	a = m.M
	if bo == 0 {
		a0 = h2
		a1 = aU
		a2 = bn
		a3 = do
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h3 {
		goto aL
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h4
	if h4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h5 {
		goto aM
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h6
	if h6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bo
	x = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if x == 0 {
		cO = 32
		cP = 0
		cQ = bo
		goto bT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto aN
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aN:
	h9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h9 + 1
cp:
	j = Fn6926(m, x)
	a = m.M
	if j == 0 {
		dp = 0
		Z = 32
		aa = x
		ab = dp
		ac = dp
		ad = x
		ae = dp
		goto g
	}
	ia = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ia {
		goto aO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ib
	if ib != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	bp = 32
	k = Fn6927(m, j)
	a = m.M
	if k == 0 {
		ic = 0
		cE = bp
		cF = j
		cG = x
		cH = ic
		cI = ic
		goto l
	}
	dq = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[218])))
	pk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[200])))
	b = Fn6928(m, k, j, ie, ie, pk, dq)
	a = m.M
	if b == dq {
		cE = bp
		cF = j
		cG = x
		cH = dq
		cI = k
		goto l
	}
	if j == x {
		goto cq
	}
	ig = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, b, pl+71720, x)
	a = m.M
	if !(ig <= pm) {
		d = bp
		c = j
		e = x
		f = 0
		g = ig
		h = k
		i = b
		goto a
	}
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		goto aP
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	cC = 0
	l = m.Env.PyList_New(m, cC)
	a = m.M
	if l == cC {
		L = bp
		N = j
		O = cC
		P = k
		Q = b
		goto e
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		d = 33
		c = j
		e = l
		f = 0
		g = cC
		h = k
		i = b
		goto a
	}
	ij = 0
	ik = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[219])))
	po = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[195])))
	pp = m.Env.PyDict_SetItem(m, B, pn, po)
	a = m.M
	if !(ij <= pp) {
		d = 33
		c = j
		e = l
		f = B
		g = ij
		h = k
		i = b
		goto a
	}
	il = 0
	im = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[220])))
	pr = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[194])))
	ps = m.Env.PyDict_SetItem(m, B, pq, pr)
	a = m.M
	if !(il <= ps) {
		d = 33
		c = j
		e = l
		f = B
		g = il
		h = k
		i = b
		goto a
	}
	in = 0
	io = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[221])))
	pu = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[197])))
	pv = m.Env.PyDict_SetItem(m, B, pt, pu)
	a = m.M
	if !(in <= pv) {
		d = 33
		c = j
		e = l
		f = B
		g = in
		h = k
		i = b
		goto a
	}
	ip = 0
	iq = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[210])))
	px = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[211])))
	py = m.Env.PyDict_SetItem(m, B, pw, px)
	a = m.M
	if !(ip <= py) {
		d = 33
		c = j
		e = l
		f = B
		g = ip
		h = k
		i = b
		goto a
	}
	ir = 0
	by = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[222])))
	pA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[200])))
	pB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[157])))
	pC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[223])))
	ak = Fn6930(m, by+698560, ir, pz, pA, pB, pC)
	a = m.M
	if ak == 0 {
		d = 33
		c = j
		e = l
		f = B
		g = ir
		h = k
		i = b
		goto a
	}
	pD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	pE = m.Env.PyList_Append(m, l, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
	if bz == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pG = m.G9
	pH = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[215])))
	if pF != pG {
		goto cr
	}
	pI = m.Env.PyDict_SetItem(m, b, is, ak)
	a = m.M
	it = pI
cs:
	iu = 0
	if iu <= it {
		goto ct
	}
	d = 33
	c = j
	e = l
	f = iu
	g = ak
	h = k
	i = b
	goto a
cr:
	pJ = m.Env.PyObject_SetItem(m, b, is, ak)
	a = m.M
	it = pJ
	goto cs
ct:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto aQ
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iw
	if iw != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ix = 0
		d = 41
		c = j
		e = l
		f = ix
		g = ix
		h = k
		i = b
		goto a
	}
	dr = 0
	iy = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[210])))
	pL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[193])))
	pM = m.Env.PyDict_SetItem(m, ar, pK, pL)
	a = m.M
	if !(dr <= pM) {
		d = 41
		c = j
		e = l
		f = dr
		g = ar
		h = k
		i = b
		goto a
	}
	bA = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[224])))
	pO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[200])))
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[157])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[225])))
	as = Fn6930(m, bA+698576, 8, pN, pO, pP, pQ)
	a = m.M
	if as == 0 {
		d = 41
		c = j
		e = l
		f = dr
		g = ar
		h = k
		i = b
		goto a
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
	if bB == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pT = m.G9
	pU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[220])))
	if pS != pT {
		goto cu
	}
	pV = m.Env.PyDict_SetItem(m, b, iz, as)
	a = m.M
	iA = pV
cv:
	if 0 <= iA {
		goto cw
	}
	d = 41
	c = j
	e = l
	f = as
	g = 0
	h = k
	i = b
	goto a
cu:
	pW = m.Env.PyObject_SetItem(m, b, iz, as)
	a = m.M
	iA = pW
	goto cv
cw:
	iB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iB {
		goto aR
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iC
	if iC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		iD = 0
		d = 65
		c = j
		e = l
		f = iD
		g = iD
		h = k
		i = b
		goto a
	}
	iE = 0
	iF = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[226])))
	pY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[193])))
	pZ = m.Env.PyDict_SetItem(m, S, pX, pY)
	a = m.M
	if !(iE <= pZ) {
		d = 65
		c = j
		e = l
		f = S
		g = iE
		h = k
		i = b
		goto a
	}
	ds = 0
	iG = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[210])))
	p1 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[211])))
	p2 = m.Env.PyDict_SetItem(m, S, p0, p1)
	a = m.M
	if !(ds <= p2) {
		d = 65
		c = j
		e = l
		f = S
		g = ds
		h = k
		i = b
		goto a
	}
	bC = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[227])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[200])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[157])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[228])))
	at = Fn6930(m, bC+698592, 8, p3, p4, p5, p6)
	a = m.M
	if at == 0 {
		d = 65
		c = j
		e = l
		f = S
		g = ds
		h = k
		i = b
		goto a
	}
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = S
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p9 = m.G9
	qa = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[221])))
	if p8 != p9 {
		goto cx
	}
	qb = m.Env.PyDict_SetItem(m, b, iH, at)
	a = m.M
	iI = qb
cy:
	iJ = 0
	if iJ <= iI {
		goto cz
	}
	d = 65
	c = j
	e = l
	f = iJ
	g = at
	h = k
	i = b
	goto a
cx:
	qc = m.Env.PyObject_SetItem(m, b, iH, at)
	a = m.M
	iI = qc
	goto cy
cz:
	iK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		iM = 0
		d = 106
		c = j
		e = l
		f = iM
		g = iM
		h = k
		i = b
		goto a
	}
	iN = 0
	iO = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[229])))
	qe = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[209])))
	qf = m.Env.PyDict_SetItem(m, G, qd, qe)
	a = m.M
	if !(iN <= qf) {
		d = 106
		c = j
		e = l
		f = iN
		g = G
		h = k
		i = b
		goto a
	}
	iP = 0
	iQ = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[230])))
	qh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[231])))
	qi = m.Env.PyDict_SetItem(m, G, qg, qh)
	a = m.M
	if !(iP <= qi) {
		d = 106
		c = j
		e = l
		f = iP
		g = G
		h = k
		i = b
		goto a
	}
	dt = 0
	iR = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[210])))
	qk = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[211])))
	ql = m.Env.PyDict_SetItem(m, G, qj, qk)
	a = m.M
	if !(dt <= ql) {
		d = 106
		c = j
		e = l
		f = dt
		g = G
		h = k
		i = b
		goto a
	}
	bE = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[232])))
	qn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[200])))
	qo = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[157])))
	qp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[233])))
	al = Fn6930(m, bE+698608, 8, qm, qn, qo, qp)
	a = m.M
	if al == 0 {
		d = 106
		c = j
		e = l
		f = dt
		g = G
		h = k
		i = b
		goto a
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	qr = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = du
	iS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iS {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iS + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = G
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	if bF == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qt = m.G9
	qu = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[235])))
	if qs != qt {
		goto cB
	}
	qv = m.Env.PyDict_SetItem(m, b, iT, al)
	a = m.M
	iU = qv
cC:
	if 0 <= iU {
		goto cD
	}
	d = 106
	c = j
	e = l
	f = al
	g = 0
	h = k
	i = b
	goto a
cB:
	qw = m.Env.PyObject_SetItem(m, b, iT, al)
	a = m.M
	iU = qw
	goto cC
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iV {
		goto aT
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iW
	if iW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		iX = 0
		d = 118
		c = j
		e = l
		f = iX
		g = iX
		h = k
		i = b
		goto a
	}
	iY = 0
	iZ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[226])))
	qy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[193])))
	qz = m.Env.PyDict_SetItem(m, T, qx, qy)
	a = m.M
	if !(iY <= qz) {
		d = 118
		c = j
		e = l
		f = T
		g = iY
		h = k
		i = b
		goto a
	}
	i0 = 0
	i1 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[210])))
	qB = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[211])))
	qC = m.Env.PyDict_SetItem(m, T, qA, qB)
	a = m.M
	if !(i0 <= qC) {
		d = 118
		c = j
		e = l
		f = T
		g = i0
		h = k
		i = b
		goto a
	}
	i2 = 0
	bG = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[236])))
	qE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[200])))
	qF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[157])))
	qG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[237])))
	au = Fn6930(m, bG+698624, i2, qD, qE, qF, qG)
	a = m.M
	if au == 0 {
		d = 118
		c = j
		e = l
		f = T
		g = i2
		h = k
		i = b
		goto a
	}
	qH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = T
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bH + 1
	if bH == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	qI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qJ = m.G9
	qK = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[238])))
	if qI != qJ {
		goto cE
	}
	qL = m.Env.PyDict_SetItem(m, b, i3, au)
	a = m.M
	i4 = qL
cF:
	i5 = 0
	if i5 <= i4 {
		goto cG
	}
	d = 118
	c = j
	e = l
	f = i5
	g = au
	h = k
	i = b
	goto a
cE:
	qM = m.Env.PyObject_SetItem(m, b, i3, au)
	a = m.M
	i4 = qM
	goto cF
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i6 {
		goto aU
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if i7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		i8 = 0
		d = 122
		c = j
		e = l
		f = i8
		g = i8
		h = k
		i = b
		goto a
	}
	dv = 0
	i9 = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[210])))
	qO = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[239])))
	qP = m.Env.PyDict_SetItem(m, av, qN, qO)
	a = m.M
	if !(dv <= qP) {
		d = 122
		c = j
		e = l
		f = dv
		g = av
		h = k
		i = b
		goto a
	}
	bI = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[240])))
	qR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[200])))
	qS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[157])))
	qT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[241])))
	aw = Fn6930(m, bI+698640, 8, qQ, qR, qS, qT)
	a = m.M
	if aw == 0 {
		d = 122
		c = j
		e = l
		f = dv
		g = av
		h = k
		i = b
		goto a
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
	if bJ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qW = m.G9
	qX = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[242])))
	if qV != qW {
		goto cH
	}
	qY = m.Env.PyDict_SetItem(m, b, ja, aw)
	a = m.M
	jb = qY
cI:
	if 0 <= jb {
		goto cJ
	}
	d = 122
	c = j
	e = l
	f = aw
	g = 0
	h = k
	i = b
	goto a
cH:
	qZ = m.Env.PyObject_SetItem(m, b, ja, aw)
	a = m.M
	jb = qZ
	goto cI
cJ:
	jc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jc {
		goto aV
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jd
	if jd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aV:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		je = 0
		d = 129
		c = j
		e = l
		f = je
		g = je
		h = k
		i = b
		goto a
	}
	dw = 0
	jf = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[210])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[243])))
	q2 = m.Env.PyDict_SetItem(m, ax, q0, q1)
	a = m.M
	if !(dw <= q2) {
		d = 129
		c = j
		e = l
		f = ax
		g = dw
		h = k
		i = b
		goto a
	}
	bK = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[244])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[200])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[157])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[245])))
	ay = Fn6930(m, bK+698656, 8, q3, q4, q5, q6)
	a = m.M
	if ay == 0 {
		d = 129
		c = j
		e = l
		f = ax
		g = dw
		h = k
		i = b
		goto a
	}
	q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ax
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL + 1
	if bL == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q9 = m.G9
	ra = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[246])))
	if q8 != q9 {
		goto cK
	}
	rb = m.Env.PyDict_SetItem(m, b, jg, ay)
	a = m.M
	jh = rb
cL:
	ji = 0
	if ji <= jh {
		goto cM
	}
	d = 129
	c = j
	e = l
	f = ji
	g = ay
	h = k
	i = b
	goto a
cK:
	rc = m.Env.PyObject_SetItem(m, b, jg, ay)
	a = m.M
	jh = rc
	goto cL
cM:
	jj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jj {
		goto aW
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jk
	if jk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		jl = 0
		d = 136
		c = j
		e = l
		f = jl
		g = jl
		h = k
		i = b
		goto a
	}
	jm = 0
	jn = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[247])))
	re = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[239])))
	rf = m.Env.PyDict_SetItem(m, U, rd, re)
	a = m.M
	if !(jm <= rf) {
		d = 136
		c = j
		e = l
		f = jm
		g = U
		h = k
		i = b
		goto a
	}
	dx = 0
	jo = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[210])))
	rh = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[185])))
	ri = m.Env.PyDict_SetItem(m, U, rg, rh)
	a = m.M
	if !(dx <= ri) {
		d = 136
		c = j
		e = l
		f = dx
		g = U
		h = k
		i = b
		goto a
	}
	bM = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[248])))
	rk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[200])))
	rl = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[157])))
	rm = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[249])))
	am = Fn6930(m, bM+698672, 8, rj, rk, rl, rm)
	a = m.M
	if am == 0 {
		d = 136
		c = j
		e = l
		f = dx
		g = U
		h = k
		i = b
		goto a
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	ro = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = dy
	jp = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jp {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jp + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	if bN == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN
	if bN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rq = m.G9
	rr = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[251])))
	if rp != rq {
		goto cO
	}
	rs = m.Env.PyDict_SetItem(m, b, jq, am)
	a = m.M
	jr = rs
cP:
	if 0 <= jr {
		goto cQ
	}
	d = 136
	c = j
	e = l
	f = am
	g = 0
	h = k
	i = b
	goto a
cO:
	rt = m.Env.PyObject_SetItem(m, b, jq, am)
	a = m.M
	jr = rt
	goto cP
cQ:
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < js {
		goto aX
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jt
	if jt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		ju = 0
		d = 150
		c = j
		e = l
		f = ju
		g = ju
		h = k
		i = b
		goto a
	}
	dz = 0
	jv = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[210])))
	rv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[252])))
	rw = m.Env.PyDict_SetItem(m, az, ru, rv)
	a = m.M
	if !(dz <= rw) {
		d = 150
		c = j
		e = l
		f = az
		g = dz
		h = k
		i = b
		goto a
	}
	bO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[253])))
	ry = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[200])))
	rz = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[157])))
	rA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[254])))
	aA = Fn6930(m, bO+698688, 8, rx, ry, rz, rA)
	a = m.M
	if aA == 0 {
		d = 150
		c = j
		e = l
		f = az
		g = dz
		h = k
		i = b
		goto a
	}
	rB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
	if bP == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rD = m.G9
	rE = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[255])))
	if rC != rD {
		goto cR
	}
	rF = m.Env.PyDict_SetItem(m, b, jw, aA)
	a = m.M
	jx = rF
cS:
	jy = 0
	if jy <= jx {
		goto cT
	}
	d = 150
	c = j
	e = l
	f = jy
	g = aA
	h = k
	i = b
	goto a
cR:
	rG = m.Env.PyObject_SetItem(m, b, jw, aA)
	a = m.M
	jx = rG
	goto cS
cT:
	jz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jz {
		goto aY
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jA
	if jA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		jB = 0
		d = 157
		c = j
		e = l
		f = jB
		g = jB
		h = k
		i = b
		goto a
	}
	dA = 0
	jC = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[210])))
	rI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[256])))
	rJ = m.Env.PyDict_SetItem(m, aB, rH, rI)
	a = m.M
	if !(dA <= rJ) {
		d = 157
		c = j
		e = l
		f = dA
		g = aB
		h = k
		i = b
		goto a
	}
	bQ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[257])))
	rL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[200])))
	rM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[157])))
	rN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[258])))
	aC = Fn6930(m, bQ+698704, 8, rK, rL, rM, rN)
	a = m.M
	if aC == 0 {
		d = 157
		c = j
		e = l
		f = dA
		g = aB
		h = k
		i = b
		goto a
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aB
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
	if bR == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	rP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rQ = m.G9
	rR = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[259])))
	if rP != rQ {
		goto cU
	}
	rS = m.Env.PyDict_SetItem(m, b, jD, aC)
	a = m.M
	jE = rS
cV:
	if 0 <= jE {
		goto cW
	}
	d = 157
	c = j
	e = l
	f = aC
	g = 0
	h = k
	i = b
	goto a
cU:
	rT = m.Env.PyObject_SetItem(m, b, jD, aC)
	a = m.M
	jE = rT
	goto cV
cW:
	jF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jF {
		goto aZ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jG
	if jG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		jH = 0
		d = 164
		c = j
		e = l
		f = jH
		g = jH
		h = k
		i = b
		goto a
	}
	dB = 0
	jI = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[210])))
	rV = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[260])))
	rW = m.Env.PyDict_SetItem(m, aD, rU, rV)
	a = m.M
	if !(dB <= rW) {
		d = 164
		c = j
		e = l
		f = aD
		g = dB
		h = k
		i = b
		goto a
	}
	bS = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[261])))
	rY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[200])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[157])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[262])))
	aE = Fn6930(m, bS+698720, 8, rX, rY, rZ, r0)
	a = m.M
	if aE == 0 {
		d = 164
		c = j
		e = l
		f = aD
		g = dB
		h = k
		i = b
		goto a
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = aD
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
	if bT == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r3 = m.G9
	r4 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[263])))
	if r2 != r3 {
		goto cX
	}
	r5 = m.Env.PyDict_SetItem(m, b, jJ, aE)
	a = m.M
	jK = r5
cY:
	jL = 0
	if jL <= jK {
		goto cZ
	}
	d = 164
	c = j
	e = l
	f = jL
	g = aE
	h = k
	i = b
	goto a
cX:
	r6 = m.Env.PyObject_SetItem(m, b, jJ, aE)
	a = m.M
	jK = r6
	goto cY
cZ:
	jM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jM {
		goto a0
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jN
	if jN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a0:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		jO = 0
		d = 171
		c = j
		e = l
		f = jO
		g = jO
		h = k
		i = b
		goto a
	}
	jP = 0
	jQ = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[264])))
	r8 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[239])))
	r9 = m.Env.PyDict_SetItem(m, V, r7, r8)
	a = m.M
	if !(jP <= r9) {
		d = 171
		c = j
		e = l
		f = jP
		g = V
		h = k
		i = b
		goto a
	}
	dC = 0
	jR = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[210])))
	sb = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[211])))
	sc = m.Env.PyDict_SetItem(m, V, sa, sb)
	a = m.M
	if !(dC <= sc) {
		d = 171
		c = j
		e = l
		f = dC
		g = V
		h = k
		i = b
		goto a
	}
	bU = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[265])))
	se = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[200])))
	sf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[157])))
	sg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[266])))
	aF = Fn6930(m, bU+698736, 8, sd, se, sf, sg)
	a = m.M
	if aF == 0 {
		d = 171
		c = j
		e = l
		f = dC
		g = V
		h = k
		i = b
		goto a
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = V
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
	if bV == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = m.G9
	sk = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[267])))
	if si != sj {
		goto c0
	}
	sl = m.Env.PyDict_SetItem(m, b, jS, aF)
	a = m.M
	jT = sl
c1:
	if 0 <= jT {
		goto c2
	}
	d = 171
	c = j
	e = l
	f = aF
	g = 0
	h = k
	i = b
	goto a
c0:
	sm = m.Env.PyObject_SetItem(m, b, jS, aF)
	a = m.M
	jT = sm
	goto c1
c2:
	jU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jU {
		goto a1
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jV
	if jV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		jW = 0
		d = 174
		c = j
		e = l
		f = jW
		g = jW
		h = k
		i = b
		goto a
	}
	jX = 0
	jY = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[264])))
	so = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[243])))
	sp = m.Env.PyDict_SetItem(m, W, sn, so)
	a = m.M
	if !(jX <= sp) {
		d = 174
		c = j
		e = l
		f = W
		g = jX
		h = k
		i = b
		goto a
	}
	dD = 0
	jZ = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[210])))
	sr = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[211])))
	ss = m.Env.PyDict_SetItem(m, W, sq, sr)
	a = m.M
	if !(dD <= ss) {
		d = 174
		c = j
		e = l
		f = W
		g = dD
		h = k
		i = b
		goto a
	}
	bW = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[268])))
	su = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200])))
	sv = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[157])))
	sw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[269])))
	aG = Fn6930(m, bW+698752, 8, st, su, sv, sw)
	a = m.M
	if aG == 0 {
		d = 174
		c = j
		e = l
		f = W
		g = dD
		h = k
		i = b
		goto a
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	if bX == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sz = m.G9
	sA = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[270])))
	if sy != sz {
		goto c3
	}
	sB = m.Env.PyDict_SetItem(m, b, j0, aG)
	a = m.M
	j1 = sB
c4:
	j2 = 0
	if j2 <= j1 {
		goto c5
	}
	d = 174
	c = j
	e = l
	f = j2
	g = aG
	h = k
	i = b
	goto a
c3:
	sC = m.Env.PyObject_SetItem(m, b, j0, aG)
	a = m.M
	j1 = sC
	goto c4
c5:
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j3 {
		goto a2
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j4
	if j4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		j5 = 0
		d = 177
		c = j
		e = l
		f = j5
		g = j5
		h = k
		i = b
		goto a
	}
	j6 = 0
	j7 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[264])))
	sE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[185])))
	sF = m.Env.PyDict_SetItem(m, H, sD, sE)
	a = m.M
	if !(j6 <= sF) {
		d = 177
		c = j
		e = l
		f = j6
		g = H
		h = k
		i = b
		goto a
	}
	j8 = 0
	j9 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[247])))
	sH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[239])))
	sI = m.Env.PyDict_SetItem(m, H, sG, sH)
	a = m.M
	if !(j8 <= sI) {
		d = 177
		c = j
		e = l
		f = j8
		g = H
		h = k
		i = b
		goto a
	}
	dE = 0
	ka = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[210])))
	sK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[211])))
	sL = m.Env.PyDict_SetItem(m, H, sJ, sK)
	a = m.M
	if !(dE <= sL) {
		d = 177
		c = j
		e = l
		f = dE
		g = H
		h = k
		i = b
		goto a
	}
	bY = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[271])))
	sN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[200])))
	sO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[157])))
	sP = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[272])))
	an = Fn6930(m, bY+698768, 8, sM, sN, sO, sP)
	a = m.M
	if an == 0 {
		d = 177
		c = j
		e = l
		f = dE
		g = H
		h = k
		i = b
		goto a
	}
	sQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	sR = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = dF
	kb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kb + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = H
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ + 1
	if bZ == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sT = m.G9
	sU = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[273])))
	if sS != sT {
		goto c7
	}
	sV = m.Env.PyDict_SetItem(m, b, kc, an)
	a = m.M
	kd = sV
c8:
	if 0 <= kd {
		goto c9
	}
	d = 177
	c = j
	e = l
	f = an
	g = 0
	h = k
	i = b
	goto a
c7:
	sW = m.Env.PyObject_SetItem(m, b, kc, an)
	a = m.M
	kd = sW
	goto c8
c9:
	ke = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ke {
		goto a3
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kf
	if kf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a3:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		kg = 0
		d = 186
		c = j
		e = l
		f = kg
		g = kg
		h = k
		i = b
		goto a
	}
	kh = 0
	ki = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[206])))
	sY = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[207])))
	sZ = m.Env.PyDict_SetItem(m, I, sX, sY)
	a = m.M
	if !(kh <= sZ) {
		d = 186
		c = j
		e = l
		f = I
		g = kh
		h = k
		i = b
		goto a
	}
	kj = 0
	kk = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[208])))
	s1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[209])))
	s2 = m.Env.PyDict_SetItem(m, I, s0, s1)
	a = m.M
	if !(kj <= s2) {
		d = 186
		c = j
		e = l
		f = I
		g = kj
		h = k
		i = b
		goto a
	}
	dG = 0
	kl = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[210])))
	s4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[211])))
	s5 = m.Env.PyDict_SetItem(m, I, s3, s4)
	a = m.M
	if !(dG <= s5) {
		d = 186
		c = j
		e = l
		f = I
		g = dG
		h = k
		i = b
		goto a
	}
	b0 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[274])))
	s7 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[200])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[157])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275])))
	ao = Fn6930(m, b0+698784, 8, s6, s7, s8, s9)
	a = m.M
	if ao == 0 {
		d = 186
		c = j
		e = l
		f = I
		g = dG
		h = k
		i = b
		goto a
	}
	ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	tb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = dH
	km = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < km {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = km + 1
da:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = I
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	if b1 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	td = m.G9
	te = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[276])))
	if tc != td {
		goto db
	}
	tf = m.Env.PyDict_SetItem(m, b, kn, ao)
	a = m.M
	ko = tf
dc:
	kp = 0
	if kp <= ko {
		goto dd
	}
	d = 186
	c = j
	e = l
	f = kp
	g = ao
	h = k
	i = b
	goto a
db:
	tg = m.Env.PyObject_SetItem(m, b, kn, ao)
	a = m.M
	ko = tg
	goto dc
dd:
	kq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kq {
		goto a4
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kr
	if kr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		ks = 0
		d = 189
		c = j
		e = l
		f = ks
		g = ks
		h = k
		i = b
		goto a
	}
	kt = 0
	ku = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[277])))
	ti = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[191])))
	tj = m.Env.PyDict_SetItem(m, X, th, ti)
	a = m.M
	if !(kt <= tj) {
		d = 189
		c = j
		e = l
		f = kt
		g = X
		h = k
		i = b
		goto a
	}
	dI = 0
	kv = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[210])))
	tl = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[211])))
	tm = m.Env.PyDict_SetItem(m, X, tk, tl)
	a = m.M
	if !(dI <= tm) {
		d = 189
		c = j
		e = l
		f = dI
		g = X
		h = k
		i = b
		goto a
	}
	b2 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[278])))
	to = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[200])))
	tp = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[157])))
	tq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[279])))
	aH = Fn6930(m, b2+698800, 8, tn, to, tp, tq)
	a = m.M
	if aH == 0 {
		d = 189
		c = j
		e = l
		f = dI
		g = X
		h = k
		i = b
		goto a
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = X
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
	if b3 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G9
	tu = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[280])))
	if ts != tt {
		goto de
	}
	tv = m.Env.PyDict_SetItem(m, b, kw, aH)
	a = m.M
	kx = tv
df:
	if 0 <= kx {
		goto dg
	}
	d = 189
	c = j
	e = l
	f = aH
	g = 0
	h = k
	i = b
	goto a
de:
	tw = m.Env.PyObject_SetItem(m, b, kw, aH)
	a = m.M
	kx = tw
	goto df
dg:
	ky = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ky {
		goto a5
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kz
	if kz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a5:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[218])))
	aN = Fn6929(m, k, ty, j, b)
	a = m.M
	if aN == 0 {
		kA = 0
		d = bp
		c = j
		e = l
		f = kA
		g = kA
		h = k
		i = b
		goto a
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Fn6932(m, l, aN)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kB {
		goto a6
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kC
	if kC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	kD = 0
	kE = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[157])))
	tB = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[218])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, aN)
	a = m.M
	if !(kD <= tC) {
		d = bp
		c = j
		e = kD
		f = aN
		g = 0
		h = k
		i = b
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kF {
		goto a7
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kG
	if kG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a7:
	kH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kH {
		goto a8
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kI
	if kI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a8:
	kJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kJ {
		goto a9
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kK
	if kK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	kL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kL {
		goto ba
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kM
	if kM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ba:
	dJ = 0
	dK = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	kN = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[281])))
	tE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[200])))
	s = Fn6928(m, dJ, tD, kN, kN, tE, dJ)
	a = m.M
	if s == 0 {
		n = 1
		o = 196
		goto b
	}
	cD = 197
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		dV = cD
		dW = s
		dX = dJ
		goto r
	}
	kO = 0
	kP = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[206])))
	tG = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[207])))
	tH = m.Env.PyDict_SetItem(m, Y, tF, tG)
	a = m.M
	if tH < kO {
		dO = kO
		goto J
	}
	kQ = 0
	kR = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[208])))
	tJ = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[209])))
	tK = m.Env.PyDict_SetItem(m, Y, tI, tJ)
	a = m.M
	if tK < kQ {
		dO = kQ
		goto J
	}
	kS = 0
	kT = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[210])))
	tM = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[211])))
	tN = m.Env.PyDict_SetItem(m, Y, tL, tM)
	a = m.M
	if tN < kS {
		dO = kS
		goto J
	}
	dL = 0
	b4 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[282])))
	tP = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[200])))
	tQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[157])))
	tR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[283])))
	ap = Fn6930(m, b4+698816, dL, tO, tP, tQ, tR)
	a = m.M
	if ap == dL {
		aX = cD
		aY = Y
		aZ = dL
		goto i
	}
	tS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	tT = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = dM
	kU = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kU {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = kU + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Y
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
	if b5 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	tU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tV = m.G9
	tW = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[215])))
	if tU != tV {
		goto di
	}
	tX = m.Env.PyDict_SetItem(m, s, kV, ap)
	a = m.M
	kW = tX
dj:
	kX = 0
	if kX <= kW {
		goto dk
	}
	L = cD
	N = s
	O = 0
	P = kX
	Q = ap
	goto e
J:
	L = cD
	N = s
	O = dO
	P = Y
	Q = 0
	goto e
i:
	L = aX
	N = s
	O = 0
	P = aY
	Q = aZ
	goto e
di:
	tY = m.Env.PyObject_SetItem(m, s, kV, ap)
	a = m.M
	kW = tY
	goto dj
dk:
	kY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kY {
		goto bb
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kZ
	if kZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bb:
	aV = 201
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		J = aV
		K = s
		goto d
	}
	k0 = 0
	k1 = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[219])))
	t0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[195])))
	t1 = m.Env.PyDict_SetItem(m, C, tZ, t0)
	a = m.M
	if t1 < k0 {
		aX = aV
		aY = k0
		aZ = C
		goto i
	}
	k2 = 0
	k3 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[220])))
	t3 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[194])))
	t4 = m.Env.PyDict_SetItem(m, C, t2, t3)
	a = m.M
	if t4 < k2 {
		aX = aV
		aY = k2
		aZ = C
		goto i
	}
	k4 = 0
	k5 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[221])))
	t6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[197])))
	t7 = m.Env.PyDict_SetItem(m, C, t5, t6)
	a = m.M
	if t7 < k4 {
		aX = aV
		aY = k4
		aZ = C
		goto i
	}
	dN = 0
	k6 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[210])))
	t9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[211])))
	ua = m.Env.PyDict_SetItem(m, C, t8, t9)
	a = m.M
	if ua < dN {
		aX = aV
		aY = dN
		aZ = C
		goto i
	}
	b6 = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[284])))
	uc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[200])))
	ud = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[157])))
	ue = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[285])))
	aI = Fn6930(m, b6+698832, 8, ub, uc, ud, ue)
	a = m.M
	if aI == 0 {
		aX = aV
		aY = dN
		aZ = C
		goto i
	}
	uf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = C
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7 + 1
	if b7 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	ug = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uh = m.G9
	ui = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[286])))
	if ug != uh {
		goto dl
	}
	uj = m.Env.PyDict_SetItem(m, s, k7, aI)
	a = m.M
	k8 = uj
dm:
	k9 = 0
	if k9 <= k8 {
		goto dn
	}
	L = aV
	N = s
	O = 0
	P = aI
	Q = k9
	goto e
dl:
	uk = m.Env.PyObject_SetItem(m, s, k7, aI)
	a = m.M
	k8 = uk
	goto dm
dn:
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto bc
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	lc = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[160])))
	um = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[281])))
	ld = 196
	un = m.G8
	aW = Fn6929(m, un, um, ul, s)
	a = m.M
	if aW == 0 {
		J = ld
		K = s
		goto d
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	le = 0
	lf = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[157])))
	uq = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[281])))
	ur = m.Env.PyDict_SetItem(m, up, uq, aW)
	a = m.M
	if ur < le {
		aX = ld
		aY = aW
		aZ = le
		goto i
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lg {
		goto bd
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lh
	if lh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bd:
	li = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < li {
		goto be
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lj
	if lj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		goto c
	}
	lk = 0
	ll = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[157])))
	ut = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[287])))
	uu = m.Env.PyDict_SetItem(m, us, ut, bq)
	a = m.M
	if !(lk <= uu) {
		lm = 0
		L = 1
		N = bq
		O = lk
		P = lm
		Q = lm
		goto e
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ln {
		goto f
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lo
	if lo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto f
bj:
	uC = m.Env.PyErr_Occurred(m)
	a = m.M
	if uC != 0 {
		goto f
	}
	uD = m.G1
	uE = m.G3
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	m.Env.PyErr_SetString(m, uF, uD+11750)
	a = m.M
	goto f
bl:
	lQ = 0
	goto bm
}
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, tz, b, hy, cf, hz, tA, hA, hB, ba, tB, tC, hC, hD, hE, hF int32
	var hG, hH, d, hI, hJ, hK, tD, dP, tE, bb, hL, hM, tF, tG, tH, hN int32
	var dQ, bc, hO, hP, hQ, hR, hS, dR, tI, tJ, hT, cg, hU, hV, tK, dS int32
	var hW, hX, c, tL, hY, tM, hZ, tN, tO, G, O, h0, h1, tP, dT, tQ int32
	var bd, h2, h3, tR, tS, tT, h4, dU, h5, ch, tU, h6, tV, h7, tW, tX int32
	var dV, dW, dX, h8, h9, ia, tY, ib, dY, tZ, ic, t0, t1, dZ, d0, id int32
	var ie, ci, t2, i, ig, ih, t3, t4, t5, be, d1, ii, ij, t6, ik, t7 int32
	var t8, t9, ua, ub, il, uc, im, ud, bf, in, ue, io, uf, aH, ak, ip int32
	var iq, ir, is, it, ug, d2, uh, bg, iu, iv, ui, uj, uk, iw, d3, cj int32
	var ul, ix, um, iy, un, uo, U, d4, d5, iz, iA, iB, up, iC, uq, iD int32
	var ur, us, d6, iE, iF, iG, ut, uu, iH, uv, uw, iI, ux, ck, iJ, iK int32
	var d7, iL, iM, d8, iN, iO, iP, P, iQ, uy, d9, uz, bh, iR, iS, uA int32
	var uB, uC, iT, ea, iU, cl, uD, iV, uE, iW, uF, uG, eb, al, ec, iX int32
	var iY, iZ, uH, i0, ed, uI, i1, uJ, uK, ee, ef, i2, i3, uL, aI, uM int32
	var uN, uO, i4, i5, i6, uP, cm, i7, i8, i9, ja, jb, uQ, eg, uR, bi int32
	var jc, jd, uS, uT, uU, je, eh, cn, uV, jf, uW, jg, uX, uY, ei, ej int32
	var jh, ji, jj, uZ, jk, ek, u0, jl, u1, u2, el, em, jm, jn, co, u3 int32
	var j, jo, jp, u4, u5, u6, bj, en, jq, jr, u7, js, u8, u9, va, vb int32
	var vc, jt, vd, ju, ve, bk, jv, vf, jw, vg, aJ, am, jx, jy, jz, jA int32
	var jB, vh, eo, vi, bl, jC, jD, vj, vk, vl, jE, ep, cp, vm, jF, vn int32
	var jG, vo, vp, V, bm, eq, jH, jI, jJ, vq, jK, vr, jL, vs, vt, er int32
	var jM, jN, jO, jP, vu, es, vv, bn, jQ, jR, vw, vx, vy, jS, W, vz int32
	var jT, vA, jU, vB, vC, X, jV, jW, vD, jX, vE, jY, vF, vG, aK, jZ int32
	var j0, j1, vH, vI, vJ, vK, j2, vL, cq, j3, j4, et, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, at, kd, vM, eu, vN, bo, ke, kf, vO, vP, vQ, kg int32
	var ev, cr, vR, kh, vS, ki, vT, vU, ew, an, ex, kj, kk, aL, kl, vV int32
	var vW, vX, km, kn, ey, ko, kp, bp, H, kq, vY, vZ, kr, ks, ez, kt int32
	var v0, eA, eB, ku, v1, kv, eC, kw, kx, bq, v2, v3, v4, v5, eD, ky int32
	var kz, v6, v7, v8, eE, kA, cs, kB, eF, kC, eG, eH, kD, kE, q, eI int32
	var kF, kG, eJ, v9, ct, kH, wa, wb, aM, kI, wc, kJ, wd, we, kK, kL int32
	var f, h, e, kM, kN, kO, wf, kP, wg, kQ, wh, wi, Y, cu, wj, wk int32
	var wl, wm, kR, kS, wn, cv, kT, kU, kV, wo, wp, wq, wr, kW, kX, kY int32
	var ws, wt, wu, wv, kZ, k0, k1, k2, k3, k4, ww, k5, wx, k6, wy, wz int32
	var Z, Q, wA, wB, wC, wD, k7, k8, wE, cw, k9, la, lb, lc, wF, eK int32
	var wG, br, ld, le, wH, wI, wJ, eL, cx, wK, lf, wL, lg, wM, wN, eM int32
	var eN, lh, li, lj, wO, lk, eO, wP, ll, wQ, wR, eP, eQ, lm, ln, lo int32
	var lp, wS, eR, wT, bs, lq, lr, wU, wV, wW, ls, eS, cy, wX, lt, wY int32
	var lu, wZ, w0, aa, eT, lv, lw, lx, w1, ly, w2, lz, w3, w4, eU, lA int32
	var lB, lC, w5, w6, w7, w8, lD, lE, eV, lF, lG, eW, lH, lI, w9, lJ int32
	var eX, lK, lL, eY, lM, lN, lO, lP, lQ, lR, xa, eZ, xb, bt, lS, lT int32
	var xc, xd, xe, lU, e0, cz, xf, lV, xg, lW, xh, xi, e1, au, e2, lX int32
	var lY, lZ, xj, l4, e3, xk, l5, xl, xm, e4, e5, l6, l7, l8, l9, xn int32
	var e6, xo, bu, ma, mb, xp, xq, xr, e7, cA, xs, mc, xt, md, xu, xv int32
	var e8, e9, me, mf, mg, xw, mh, fa, xx, mi, xy, xz, fb, fc, mj, mk int32
	var fd, fe, xA, ff, ml, xB, xC, xD, mm, bv, xE, xF, cB, mn, xG, fg int32
	var xH, bw, mo, mp, xI, xJ, xK, mq, fh, cC, xL, mr, xM, ms, xN, xO int32
	var ab, aN, fi, mt, mu, mv, xP, mw, xQ, mx, xR, xS, fj, my, mz, mA int32
	var fk, mB, mC, mD, xT, fl, xU, bx, mE, mF, xV, xW, xX, mG, fm, cD int32
	var xY, mH, xZ, mI, x0, x1, ac, fn, mJ, mK, mL, x2, mM, x3, mN, x4 int32
	var x5, fo, mO, mP, x6, x7, x8, aO, mQ, mR, fp, mS, mT, cE, mU, mV int32
	var mW, mX, x9, ya, yb, yc, mY, yd, ye, fq, mZ, m0, fr, m1, m2, fs int32
	var I, m3, m4, cF, yf, yg, by, cG, yh, m5, yi, m6, yj, yk, ft, fu int32
	var m7, m8, m9, yl, na, fv, ym, nb, yn, yo, fw, fx, nc, nd, ne, yp int32
	var p, nf, ng, yq, yr, ys, bz, fy, nh, ni, yt, nj, yu, yv, yw, yx int32
	var yy, nk, yz, nl, yA, bA, nm, nn, yB, no, yC, aP, cH, np, nq, nr int32
	var ns, yD, yE, bB, fz, cI, yF, nt, yG, nu, yH, yI, fA, fB, nv, nw int32
	var nx, yJ, ny, fC, yK, nz, yL, yM, fD, fE, nA, nB, cJ, yN, yO, yP int32
	var yQ, yR, yS, fF, nC, nD, nE, ad, nF, yT, nG, yU, nH, yV, yW, ae int32
	var fG, yX, yY, yZ, y0, nI, nJ, y1, cK, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, o, af, y2, y3, y4, y5, nU, nV, nW, nX, y6, nY, bC int32
	var y7, y8, y9, za, nZ, av, zb, zc, zd, ze, n0, n1, zf, cL, n2, n3 int32
	var n4, n5, zg, n6, zh, n7, zi, zj, ag, n8, zk, zl, zm, zn, n9, oa int32
	var zo, cM, ob, oc, od, oe, of, og, oh, bD, zp, zq, zr, zs, zt, zu int32
	var oi, oj, cN, fH, ok, ol, om, zv, zw, bE, fI, fJ, zx, on, zy, oo int32
	var zz, zA, fK, fL, op, oq, cO, or, zB, os, zC, zD, ot, zE, zF, fM int32
	var ou, ov, fN, aQ, ow, ox, cP, zG, zH, bF, zI, oy, zJ, oz, zK, zL int32
	var fO, fP, oA, oB, cQ, oC, zM, oD, zN, zO, oE, zP, zQ, fQ, oF, oG int32
	var fR, g, oH, oI, cR, zR, zS, bG, fS, zT, oJ, zU, oK, zV, zW, fT int32
	var fU, oL, oM, cS, oN, zX, oO, zY, zZ, oP, z0, z1, fV, oQ, oR, fW int32
	var r, z2, z3, z4, z5, oS, oT, oU, z6, z7, bH, fX, cT, z8, oV, z9 int32
	var oW, Aa, Ab, fY, fZ, oX, oY, cU, oZ, Ac, o0, Ad, Ae, o1, Af, Ag int32
	var f0, o2, o3, f1, aw, Ah, Ai, Aj, Ak, o4, o5, Al, cV, o6, o7, o8 int32
	var cW, o9, Am, An, bI, f2, Ao, pa, Ap, pb, Aq, Ar, f3, f4, pc, pd int32
	var f5, As, At, f6, f7, pe, pf, f8, f9, ga, pg, ph, cX, cY, Au, Av int32
	var Aw, bJ, pi, Ax, pj, Ay, Az, AA, gb, pk, pl, gc, pm, pn, cZ, po int32
	var pp, pq, pr, AB, ps, bK, AC, AD, AE, AF, pt, ax, AG, AH, AI, AJ int32
	var pu, pv, AK, c0, pw, px, py, gd, AL, AM, bL, ge, AN, pz, AO, pA int32
	var AP, AQ, gf, gg, pB, pC, c1, pD, AR, pE, AS, AT, pF, AU, AV, gh int32
	var pG, pH, gi, ay, AW, AX, AY, AZ, pI, pJ, A0, c2, pK, pL, pM, gj int32
	var bM, c3, A1, A2, bN, A3, pN, A4, pO, A5, A6, gk, gl, pP, pQ, gm int32
	var A7, A8, gn, gp, pR, pS, gq, gr, gs, pT, pU, c4, c5, A9, Ba, Bb int32
	var Bc, gt, pV, pW, pX, c6, pY, pZ, c7, Bd, Be, Bf, Bg, c8, Bh, Bi int32
	var Bj, Bk, Bl, Bm, gu, c9, Bn, ao, Bo, p0, Bp, p1, Bq, Br, J, p2 int32
	var p3, p4, Bs, Bt, p5, p6, gv, p7, p8, p9, Bu, ap, Bv, Bw, Bx, By int32
	var qa, qb, Bz, da, qc, qd, qe, qf, BA, BB, BC, BD, gw, qg, bO, bP int32
	var BE, BF, BG, BH, gx, BI, BJ, BK, BL, BM, qh, qi, BN, bQ, qj, BO int32
	var qk, BP, BQ, BR, BS, gy, ql, qm, qn, BT, BU, s, db, qo, BV, BW int32
	var BX, bR, BY, BZ, gz, gA, qp, qq, gB, gC, gD, qr, qs, dc, dd, qt int32
	var B0, B1, B2, B3, gE, qu, qv, qw, qx, gF, gG, qy, qz, aR, de, df int32
	var qA, B4, B5, B6, B7, qB, B8, B9, E, bS, Ca, Cb, Cc, bT, Cd, Ce int32
	var gH, gI, qC, qD, gJ, gK, gL, qE, qF, dg, dh, qG, Cf, Cg, Ch, Ci int32
	var gM, qH, qI, qJ, qK, qL, gN, qM, qN, di, dj, bU, Cj, Ck, bV, Cl int32
	var qO, Cm, qP, Cn, Co, gO, dk, qQ, qR, gP, Cp, Cq, gQ, gR, qS, qT int32
	var gS, gT, gU, qU, qV, dl, dm, Cr, Cs, Ct, Cu, gV, qW, qX, dn, Cv int32
	var gW, bW, Cw, Cx, Cy, qY, Cz, CA, CB, gX, ah, qZ, q0, gY, q1, q2 int32
	var q3, CC, CD, CE, CF, q4, q5, do, CG, CH, CI, CJ, CK, bX, q6, q7 int32
	var q8, q9, CL, gZ, ra, rb, CM, CN, CO, CP, g0, CQ, CR, CS, rc, rd int32
	var aq, CT, aS, CU, CV, CW, re, CX, CY, CZ, g1, ai, rf, rg, g2, rh int32
	var ri, rj, C0, C1, C2, C3, C4, g3, rk, rl, C5, C6, C7, C8, g4, C9 int32
	var Da, Db, rm, Dc, g5, Dd, De, Df, Dg, Dh, Di, dp, Dj, Dk, Dl, Dm int32
	var bY, rn, ro, rp, rq, rr, rs, rt, g6, Dn, g7, Do, Dp, Dq, Dr, Ds int32
	var ru, rv, rw, rx, bZ, b0, b1, K, L, ry, rz, rA, rB, rC, rD, g8 int32
	var b2, rE, rF, rG, rH, rI, rJ, rK, R, S, T, rL, rM, rN, rO, rP int32
	var rQ, g9, rR, rS, rT, rU, rV, ha, rW, rX, hb, rY, hc, dq, dr, rZ int32
	var r0, r1, r2, r3, r4, r5, r6, r7, r8, hd, he, hf, hg, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var hh, aT, aU, ss, N, aV, aW, st, b3, b4, b5, b6, ds, dt, du, dv int32
	var dw, hi, hj, hk, hl, su, sv, Dt, Du, Dv, Dw, Dx, ar, as, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, sF, b7, sG, sH, sI, sJ, sK, hm, aX int32
	var b8, b9, sL, sM, sN, hn, ho, hp, hq, hr, hs, ht, hu, hv, ca, sO int32
	var sP, hw, hx, dx, dy, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, cb int32
	var cc, cd, ce, aj, t, u, v, k, w, l, x, y, n, z, A, B int32
	var C, D, dz, s0, s1, dA, s2, s3, dB, s4, s5, s6, s7, s8, s9, dC int32
	var ta, tb, tc, td, te, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, tf, tg, az, aA, dO int32
	var a9, aB, aC, aD, aE, aF, aG, th, ti, tj, tk, tl, tm, tn, to, tp int32
	var tq, tr, ts, tt, tu, tv, tw, tx, ty int32
	_, _, _, _ = tB, v5, v8, Dx
	F = 0
	tz = m.G0
	b = tz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	hy = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[288])))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[289])))
	if hz < 1 {
		goto ag
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if tA != 12 {
		goto ag
	}
	hA = m.G1
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[289]))) = hB
	ba = *(*int32)(unsafe.Add(a, uint32(hA+836212+hB<<2)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	tB = m.Env.PyObject_Init(m, ba, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, ba)
	a = m.M
	d = ba
c8:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hI {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hI + 1
c9:
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hJ + 1
da:
	hK = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[290])))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[291])))
	tE = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, tD, dP, tE)
	a = m.M
	if bb == 0 {
		goto db
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hL + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	bc = bb
dd:
	hO = m.Env.PyObject_IsInstance(m, l1, bc)
	a = m.M
	if hO == -1 {
		goto ah
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto ai
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	if hO == hR {
		goto de
	}
	c = l1
df:
	tL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[293])))
	tM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if hZ == 0 {
		goto dg
	}
	tN = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, c, hY)
	a = m.M
	G = tN
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	if G != 0 {
		goto di
	}
	O = 0
	t = O
	u = l2
	v = O
	k = O
	w = d
	l = O
	x = 1927
	y = c
	n = O
	z = O
	A = O
	B = O
	C = O
	D = O
a:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dz == 0 {
		goto x
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < s0 {
		goto x
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = s1
	if s1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
x:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dA == 0 {
		goto y
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < s2 {
		goto y
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = s3
	if s3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dB == 0 {
		goto z
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s4 {
		goto z
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s5
	if s5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s6 {
		goto A
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s7
	if s7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s8 {
		goto B
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = s9
	if s9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dC == 0 {
		goto C
	}
	ta = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ta {
		goto C
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tb
	if tb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < tc {
		goto D
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = td
	if td != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	te = m.G1
	Fn9467(m, te+28493, x, te+2593)
	a = m.M
	aY = t
	aZ = u
	a0 = v
	a1 = 0
	a2 = w
	a3 = y
	a4 = z
	a5 = A
	a6 = B
	a7 = C
	a8 = D
o:
	if a0 == 0 {
		az = aY
		aA = aZ
		dO = a1
		a9 = a2
		aB = a3
		aC = a4
		aD = a5
		aE = a6
		aF = a7
		aG = a8
		goto E
	}
	dD = aY
	dE = aZ
	dF = a0
	dG = a1
	dH = a2
	dI = a3
	dJ = a4
	dK = a5
	dL = a6
	dM = a7
	dN = a8
dj:
	tf = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tf {
		az = dD
		aA = dE
		dO = dG
		a9 = dH
		aB = dI
		aC = dJ
		aD = dK
		aE = dL
		aF = dM
		aG = dN
		goto E
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = tg
	if tg != 0 {
		az = dD
		aA = dE
		dO = dG
		a9 = dH
		aB = dI
		aC = dJ
		aD = dK
		aE = dL
		aF = dM
		aG = dN
		goto E
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	az = dD
	aA = dE
	dO = dG
	a9 = dH
	aB = dI
	aC = dJ
	aD = dK
	aE = dL
	aF = dM
	aG = dN
E:
	if aG == 0 {
		goto F
	}
	th = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < th {
		goto F
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ti
	if ti != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	if aF == 0 {
		goto G
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tj {
		goto G
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tk
	if tk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	tl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tl {
		goto H
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tm
	if tm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aD == 0 {
		goto I
	}
	tn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < tn {
		goto I
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = to
	if to != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	if az == 0 {
		goto J
	}
	tp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < tp {
		goto J
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = tq
	if tq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if aC == 0 {
		goto K
	}
	tr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tr {
		goto K
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ts
	if ts != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if aB == 0 {
		goto L
	}
	tt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < tt {
		goto L
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = tu
	if tu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	if aA == 0 {
		goto M
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tv {
		goto M
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = tw
	if tw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
M:
	tx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < tx {
		goto aj
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ty
	if ty != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	m.G0 = b + 96
	return dO
j:
	aj = 0
	t = aj
	u = l2
	v = aj
	k = aj
	w = cc
	l = cd
	x = ce
	y = l1
	n = aj
	z = aj
	A = aj
	B = aj
	C = aj
	D = aj
	goto a
ag:
	tC = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	hC = m.T0[tC].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if hC != 0 {
		d = hC
		goto c8
	}
	hD = 0
	hE = 1918
	hF = m.G5
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < hG {
		cc = hF
		cd = hD
		ce = hE
		goto j
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = hG + 1
	cc = hH
	cd = hD
	ce = hE
	goto j
de:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hS {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hS + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	dR = 0
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[294])))
	hT = m.Env.PyObject_VectorcallMethod(m, tJ, b+40, int32(-2147483646), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hT
	cg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cg == dR {
		dS = hT
		goto dl
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hU {
		goto ak
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hV
	if hV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ak:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = tK
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dS != 0 {
		goto dm
	}
	cc = d
	cd = dR
	ce = 1923
	goto j
ah:
	cc = d
	cd = 0
	ce = 1922
	goto j
db:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto al
	}
	tF = m.G15
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, hM, tG)
	a = m.M
	if tH != 0 {
		goto dn
	}
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	cc = d
	cd = hN
	ce = 1922
	goto j
al:
	dQ = Fn9486(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ
	if dQ == 0 {
		goto ah
	}
	bc = dQ
	goto dd
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
dm:
	hW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hW {
		goto am
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hX
	if hX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = dS
	goto df
dg:
	tO = m.Env.PyObject_GetAttr(m, c, hY)
	a = m.M
	G = tO
	goto dh
di:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h0
	h1 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[290])))
	dT = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[295])))
	tQ = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, tP, dT, tQ)
	a = m.M
	if bd == h0 {
		goto do
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h2 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h2 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	ch = bd
dq:
	tU = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[296])))
	tV = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(tV)+72))
	if h7 == 0 {
		goto dr
	}
	tW = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ch, h6)
	a = m.M
	dV = tW
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	dW = 1928
	if dV == 0 {
		hx = dW
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h8 {
		goto an
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = h9
	if h9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
an:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	tY = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[297])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	tZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if ic == ia {
		goto dt
	}
	t0 = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, dY, ib)
	a = m.M
	dZ = t0
du:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dZ
	if dZ == 0 {
		hx = dW
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	id = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < id {
		goto ao
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ie
	if ie != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ao:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	t2 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ig = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[298])))
	if i != ig {
		goto dv
	}
	aH = 1
	ak = i
k:
	ip = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ip {
		goto ap
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq
	if iq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ir
	if aH == ir {
		goto dw
	}
	P = G
dx:
	iQ = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[290])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[295])))
	uz = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, uy, d9, uz)
	a = m.M
	if bh == 0 {
		goto dy
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iR {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iR + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	cl = bh
dA:
	uD = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[296])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(uE)+72))
	if iW == 0 {
		goto dB
	}
	uF = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, cl, iV)
	a = m.M
	eb = uF
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eb
	al = 1930
	if eb == 0 {
		aX = al
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iX = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iX {
		goto aq
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = iY
	if iY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aq:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iZ
	uH = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[299])))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+84))
	uI = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if i1 == iZ {
		goto dD
	}
	uJ = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, ed, i0)
	a = m.M
	ee = uJ
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	if ee == 0 {
		aX = al
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i2 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < i2 {
		goto ar
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = i3
	if i3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	uL = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uL == aI {
		goto as
	}
	uM = m.G12
	if aI == uM {
		goto as
	}
	uN = m.G5
	if aI != uN {
		goto dF
	}
as:
	uO = m.G11
	cm = aI
	i7 = base.B2i32(aI != uO)
dG:
	i8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i8 {
		goto at
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i9
	if i9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ja
	if i7 == ja {
		goto dH
	}
	at = P
au:
	kd = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[290])))
	eu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[295])))
	vN = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, vM, eu, vN)
	a = m.M
	if bo == 0 {
		goto dI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ke {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ke + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	cr = bo
dK:
	vR = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[296])))
	vS = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if ki == 0 {
		goto dL
	}
	vT = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, cr, kh)
	a = m.M
	ew = vT
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	an = 1934
	if ew != 0 {
		goto dN
	}
	ar = an
	as = 0
e:
	sw = 0
	sx = sw
	sy = sw
	sz = ar
	sA = as
dO:
	sB = sx
	sC = sy
	sD = sz
	sE = sA
	sF = 0
dP:
	b7 = 0
	t = b7
	u = l2
	v = at
	k = sB
	w = d
	l = sC
	x = sD
	y = c
	n = sE
	z = sF
	A = b7
	B = b7
	C = b7
	D = b7
	goto a
av:
	cb = 0
	t = cb
	u = l2
	v = G
	k = sV
	w = d
	l = sW
	x = sX
	y = c
	n = sY
	z = sZ
	A = cb
	B = cb
	C = cb
	D = cb
	goto a
aw:
	sV = sR
	sW = sS
	sX = sT
	sY = sU
	sZ = 0
	goto av
p:
	sQ = 0
	sR = sQ
	sS = dx
	sT = dy
	sU = sQ
	goto aw
do:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto ax
	}
	tR = m.G15
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, h3, tS)
	a = m.M
	if tT != 0 {
		goto dQ
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h4
	h5 = h4
dR:
	dx = h5
	dy = 1928
	goto p
ax:
	dU = Fn9486(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	if dU != 0 {
		ch = dU
		goto dq
	}
	h5 = 0
	goto dR
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
dr:
	tX = m.Env.PyObject_GetAttr(m, ch, h6)
	a = m.M
	dV = tX
	goto ds
N:
	dx = 0
	dy = hx
	goto p
dt:
	t1 = m.Env.PyObject_GetAttr(m, dY, ib)
	a = m.M
	dZ = t1
	goto du
ay:
	hw = 0
	sV = hw
	sW = hw
	sX = sO
	sY = hw
	sZ = sP
	goto av
dv:
	ih = m.G5
	if i == ih {
		aH = ci
		ak = ih
		goto k
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t4 = m.G10
	if t3 != t4 {
		goto dS
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t5 != 1 {
		aH = ci
		ak = i
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d1 = be & 32
	ii = int32(uint32(be)>>2) & 7
	if ii == 1 {
		goto dT
	}
	if ii != 2 {
		goto dU
	}
	if d1 == 0 {
		goto dV
	}
	if be&64 != 0 {
		goto dW
	}
	ij = 28
dX:
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(i+ij))))
	bf = t6
q:
	if bf != 47 {
		aH = ci
		ak = i
		goto k
	}
	aH = 1
	ak = i
	goto k
dS:
	in = 0
	ue = m.Env.PyObject_RichCompare(m, i, ig, int32(3))
	a = m.M
	io = Fn9640(m, ue)
	a = m.M
	if io < in {
		sO = dW
		sP = in
		goto ay
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = base.B2i32(io == 0)
	ak = uf
	goto k
dU:
	if d1 == 0 {
		goto dY
	}
	if be&64 != 0 {
		goto dZ
	}
	il = 28
d0:
	im = i + il
d1:
	ud = *(*int32)(unsafe.Add(a, uint32(im)))
	bf = ud
	goto q
dV:
	ua = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(ua))))
	bf = ub
	goto q
dT:
	if d1 == 0 {
		goto d2
	}
	if be&64 != 0 {
		goto d3
	}
	ik = 28
d4:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ik))))
	bf = t7
	goto q
dW:
	ij = 20
	goto dX
d2:
	t8 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	bf = t9
	goto q
d3:
	ik = 20
	goto d4
dY:
	uc = *(*int32)(unsafe.Add(a, uint32(i)+28))
	im = uc
	goto d1
dZ:
	il = 20
	goto d0
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	is = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < is {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = is + 1
d5:
	it = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[290])))
	d2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[295])))
	uh = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ug, d2, uh)
	a = m.M
	if bg == 0 {
		goto d6
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iu {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iu + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	cj = bg
d8:
	ul = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[296])))
	um = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if iy == 0 {
		goto d9
	}
	un = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, cj, ix)
	a = m.M
	U = un
ea:
	d4 = 1929
	if U == 0 {
		hx = d4
		goto N
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iz {
		goto az
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = iA
	if iA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
az:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iB
	up = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[297])))
	uq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if iD == iB {
		goto eb
	}
	ur = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, U, iC)
	a = m.M
	d6 = ur
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	if d6 != 0 {
		goto ed
	}
	iE = 0
	sR = U
	sS = iE
	sT = d4
	sU = iE
	goto aw
d6:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto aA
	}
	ui = m.G15
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, iv, uj)
	a = m.M
	if uk != 0 {
		goto ee
	}
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	dx = iw
	dy = 1929
	goto p
aA:
	d3 = Fn9486(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	if d3 != 0 {
		cj = d3
		goto d8
	}
	dx = 0
	dy = 1929
	goto p
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
d9:
	uo = m.Env.PyObject_GetAttr(m, cj, ix)
	a = m.M
	U = uo
	goto ea
eb:
	us = m.Env.PyObject_GetAttr(m, U, iC)
	a = m.M
	d6 = us
	goto ec
ed:
	iF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iF {
		goto aB
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iG
	if iG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uu
	iH = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[300])))
	iI = 0
	ux = m.Env.PyObject_VectorcallMethod(m, uw, b+40, int32(-2147483645), iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ux
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ck == iI {
		goto O
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iJ {
		goto O
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iK
	if iK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iL {
		goto aC
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = iM
	if iM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
aC:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	iN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if iN == d8 {
		sO = d4
		sP = d8
		goto ay
	}
	iO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iO {
		goto aD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iP
	if iP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	P = iN
	goto dx
P:
	ca = 0
	t = ca
	u = l2
	v = P
	k = hr
	w = d
	l = hs
	x = ht
	y = c
	n = hu
	z = hv
	A = ca
	B = ca
	C = ca
	D = ca
	goto a
Q:
	hr = hn
	hs = ho
	ht = hp
	hu = hq
	hv = 0
	goto P
aE:
	hn = 0
	ho = sL
	hp = sM
	hq = sN
	goto Q
l:
	sL = b8
	sM = b9
	sN = 0
	goto aE
dy:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto aF
	}
	uA = m.G15
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, iS, uB)
	a = m.M
	if uC != 0 {
		goto ef
	}
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iT
	iU = iT
eg:
	b8 = iU
	b9 = 1930
	goto l
aF:
	ea = Fn9486(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ea
	if ea != 0 {
		cl = ea
		goto dA
	}
	iU = 0
	goto eg
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
dB:
	uG = m.Env.PyObject_GetAttr(m, cl, iV)
	a = m.M
	eb = uG
	goto dC
f:
	b8 = 0
	b9 = aX
	goto l
dD:
	uK = m.Env.PyObject_GetAttr(m, ed, i0)
	a = m.M
	ee = uK
	goto dE
dF:
	i4 = 0
	i5 = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if !(i4 <= i5) {
		i6 = 0
		hn = i4
		ho = i6
		hp = al
		hq = i6
		goto Q
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cm = uP
	i7 = base.B2i32(i5 == 0)
	goto dG
aG:
	hm = 0
	hr = hm
	hs = hm
	ht = sJ
	hu = hm
	hv = sK
	goto P
aH:
	sI = 0
	hr = sH
	hs = sI
	ht = bm
	hu = sI
	hv = jM
	goto P
aI:
	sG = 0
	sL = sG
	sM = bm
	sN = sG
	goto aE
dH:
	jb = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[290])))
	eg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[295])))
	uR = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, eg, uR)
	a = m.M
	if bi == 0 {
		goto eh
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jc {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jc + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	cn = bi
ej:
	uV = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[296])))
	uW = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if jg == 0 {
		goto ek
	}
	uX = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, cn, jf)
	a = m.M
	ei = uX
el:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	if ei == 0 {
		aX = al
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jh {
		goto aJ
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ji
	if ji != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aJ:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jj
	uZ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[299])))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u0 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if jl == jj {
		goto em
	}
	u1 = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, ek, jk)
	a = m.M
	el = u1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	if el == 0 {
		aX = al
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jm = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jm {
		goto aK
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jn
	if jn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aK:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	u3 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jo = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[298])))
	if j != jo {
		goto eo
	}
	aJ = 1
	am = j
m:
	jx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jx {
		goto aL
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jy
	if jy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jz
	if aJ == jz {
		goto ep
	}
	at = P
	goto au
eh:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto aM
	}
	uS = m.G15
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, jd, uT)
	a = m.M
	if uU != 0 {
		goto eq
	}
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = je
	b8 = je
	b9 = al
	goto l
aM:
	eh = Fn9486(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eh
	if eh == 0 {
		aX = al
		goto f
	}
	cn = eh
	goto ej
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
ek:
	uY = m.Env.PyObject_GetAttr(m, cn, jf)
	a = m.M
	ei = uY
	goto el
em:
	u2 = m.Env.PyObject_GetAttr(m, ek, jk)
	a = m.M
	el = u2
	goto en
eo:
	jp = m.G5
	if j == jp {
		aJ = co
		am = jp
		goto m
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u5 = m.G10
	if u4 != u5 {
		goto er
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u6 != 1 {
		aJ = co
		am = j
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	en = bj & 32
	jq = int32(uint32(bj)>>2) & 7
	if jq == 1 {
		goto es
	}
	if jq != 2 {
		goto et
	}
	if en == 0 {
		goto eu
	}
	if bj&64 != 0 {
		goto ev
	}
	jr = 28
ew:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(j+jr))))
	bk = u7
r:
	if bk != 47 {
		aJ = co
		am = j
		goto m
	}
	aJ = 1
	am = j
	goto m
er:
	jv = 0
	vf = m.Env.PyObject_RichCompare(m, j, jo, int32(3))
	a = m.M
	jw = Fn9640(m, vf)
	a = m.M
	if jw < jv {
		sJ = al
		sK = jv
		goto aG
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = base.B2i32(jw == 0)
	am = vg
	goto m
et:
	if en == 0 {
		goto ex
	}
	if bj&64 != 0 {
		goto ey
	}
	jt = 28
ez:
	ju = j + jt
eA:
	ve = *(*int32)(unsafe.Add(a, uint32(ju)))
	bk = ve
	goto r
eu:
	vb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(vb))))
	bk = vc
	goto r
es:
	if en == 0 {
		goto eB
	}
	if bj&64 != 0 {
		goto eC
	}
	js = 28
eD:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+js))))
	bk = u8
	goto r
ev:
	jr = 20
	goto ew
eB:
	u9 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(u9))))
	bk = va
	goto r
eC:
	js = 20
	goto eD
ex:
	vd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ju = vd
	goto eA
ey:
	jt = 20
	goto ez
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jA + 1
eE:
	jB = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[290])))
	eo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[295])))
	vi = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, vh, eo, vi)
	a = m.M
	if bl == 0 {
		goto eF
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jC + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	cp = bl
eH:
	vm = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[296])))
	vn = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if jG == 0 {
		goto eI
	}
	vo = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, cp, jF)
	a = m.M
	V = vo
eJ:
	bm = 1931
	if V == 0 {
		aX = bm
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jH {
		goto aN
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jI
	if jI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aN:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jJ
	vq = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[299])))
	vr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(vr)+72))
	if jL == jJ {
		goto eK
	}
	vs = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, V, jK)
	a = m.M
	er = vs
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = er
	jM = 0
	if er == jM {
		sH = V
		goto aH
	}
	jN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jN {
		goto aO
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jO
	if jO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	jP = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[290])))
	es = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[295])))
	vv = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, vu, es, vv)
	a = m.M
	if bn == 0 {
		goto eM
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jQ {
		W = bn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = jQ + 1
	W = bn
aP:
	vz = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[296])))
	vA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if jU == 0 {
		goto eN
	}
	vB = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, W, jT)
	a = m.M
	X = vB
eO:
	if X == 0 {
		sH = W
		goto aH
	}
	jV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jV {
		goto aQ
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jW
	if jW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	vD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[297])))
	vE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if jY == 0 {
		goto eP
	}
	vF = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, X, jX)
	a = m.M
	aK = vF
eQ:
	if aK != 0 {
		goto eR
	}
	jZ = 0
	hn = jZ
	ho = jZ
	hp = bm
	hq = X
	goto Q
eF:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto aR
	}
	vj = m.G15
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, jD, vk)
	a = m.M
	if vl != 0 {
		goto eS
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jE
	b8 = jE
	b9 = 1931
	goto l
aR:
	ep = Fn9486(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	if ep != 0 {
		cp = ep
		goto eH
	}
	b8 = 0
	b9 = 1931
	goto l
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
eI:
	vp = m.Env.PyObject_GetAttr(m, cp, jF)
	a = m.M
	V = vp
	goto eJ
eK:
	vt = m.Env.PyObject_GetAttr(m, V, jK)
	a = m.M
	er = vt
	goto eL
eM:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto eT
	}
	vw = m.G15
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_GivenExceptionMatches(m, jR, vx)
	a = m.M
	if vy == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jS = Fn9486(m, es)
	a = m.M
	if jS == 0 {
		goto aI
	}
	W = jS
	goto aP
eN:
	vC = m.Env.PyObject_GetAttr(m, W, jT)
	a = m.M
	X = vC
	goto eO
eP:
	vG = m.Env.PyObject_GetAttr(m, X, jX)
	a = m.M
	aK = vG
	goto eQ
eR:
	j0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j0 {
		goto aS
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j1
	if j1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	vH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	vI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = vI
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[300])))
	j2 = 0
	vL = m.Env.PyObject_VectorcallMethod(m, vK, b+40, int32(-2147483645), j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vL
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cq == j2 {
		goto R
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j3 {
		goto R
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j4
	if j4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j5 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j5 {
		goto aT
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j6
	if j6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aT:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j8 {
		goto aU
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j9
	if j9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ka == 0 {
		sJ = bm
		sK = j7
		goto aG
	}
	kb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kb {
		goto aV
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kc
	if kc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	at = ka
	goto au
dI:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto aW
	}
	vO = m.G15
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, kf, vP)
	a = m.M
	if vQ != 0 {
		goto eU
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kg
	ar = 1934
	as = kg
	goto e
aW:
	ev = Fn9486(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	if ev != 0 {
		cr = ev
		goto dK
	}
	ar = 1934
	as = 0
	goto e
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dL:
	vU = m.Env.PyObject_GetAttr(m, cr, kh)
	a = m.M
	ew = vU
	goto dM
dN:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kj = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kj {
		goto aX
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kk
	if kk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kl {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	vX = m.Env.PyObject_VectorcallMethod(m, vW, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vX
	km = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < km {
		goto aY
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kn
	if kn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ko = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ko {
		goto aZ
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kp
	if kp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aZ:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == bp {
		ar = an
		as = bp
		goto e
	}
	kq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vY = m.G21
	if kq == vY {
		goto eW
	}
	vZ = m.G20
	if kq != vZ {
		goto eX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if kr != 3 {
		bq = kr
		goto a0
	}
	ks = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kt {
		eA = ks
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kt + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eA = v0
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ez
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ku {
		kv = eA
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ku + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	kv = v1
eZ:
	eC = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kw {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kw + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	eG = eB
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kD = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kD {
		goto a2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kE
	if kE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = eG
S:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kM {
		goto a3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kN
	if kN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kO
	wf = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[302])))
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if kQ == kO {
		goto e1
	}
	wh = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, l0, kP)
	a = m.M
	Y = wh
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	cu = 1935
	if Y == 0 {
		N = cu
		goto b
	}
	wj = m.G11
	if Y == wj {
		goto a4
	}
	wk = m.G12
	if Y == wk {
		goto a4
	}
	wl = m.G5
	if Y != wl {
		goto e3
	}
a4:
	wm = m.G11
	cv = Y
	kT = base.B2i32(Y != wm)
e4:
	kU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kU {
		goto a5
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kV
	if kV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if kT != 0 {
		goto a6
	}
	wo = m.G11
	if h == wo {
		goto a7
	}
	wp = m.G12
	if h == wp {
		goto a7
	}
	wq = m.G5
	if h != wq {
		goto e5
	}
a7:
	wr = m.G11
	kY = base.B2i32(h == wr)
e6:
	if kY != 0 {
		goto e7
	}
	ws = m.G11
	if f == ws {
		goto a8
	}
	wt = m.G12
	if f == wt {
		goto a8
	}
	wu = m.G5
	if f != wu {
		goto e8
	}
a8:
	wv = m.G11
	k1 = base.B2i32(f == wv)
e9:
	if k1 == 0 {
		goto a6
	}
e7:
	k2 = m.G5
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < k3 {
		sr = k2
		goto fa
	}
	k4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k4))) = k3 + 1
	sr = k4
fa:
	hh = 0
	aY = hh
	aZ = l2
	a0 = e
	a1 = sr
	a2 = d
	a3 = c
	a4 = 0
	a5 = hh
	a6 = hh
	a7 = f
	a8 = h
	goto o
T:
	su = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < su {
		goto a9
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sv
	if sv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	Dt = Fn9628(m)
	a = m.M
	if Dt != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hk
	Du = m.G1
	Dv = m.G38
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	Dx = m.Env.PyErr_Format(m, Dw, Du+37992, b+32)
	a = m.M
fb:
	sx = hj
	sy = 0
	sz = an
	sA = 0
	goto dO
eX:
	q = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if q == 0 {
		ar = an
		as = bp
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kF = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kF {
		goto ba
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = kG
	if kG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ba:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eJ
	v9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(v9)+112))
	kH = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH
	wa = m.G1
	if kH != 0 {
		goto fc
	}
	hj = eJ
	hk = wa + 18628
	hl = 0
	goto T
fd:
	eE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	kA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kA {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kA + 1
fe:
	cs = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kB {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kB + 1
ff:
	eF = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eF
	kC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kC {
		eG = cs
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kC + 1
	eG = cs
	goto a1
a0:
	if bq < 4 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	v2 = m.G1
	v3 = m.G38
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+88972, b)
	a = m.M
	ar = an
	as = bp
	goto e
eW:
	kx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if kx == 3 {
		goto fd
	}
	bq = kx
	goto a0
fg:
	eD = 0
	if bq < eD {
		ar = an
		as = eD
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	ky = m.G1
	if bq == 1 {
		goto fh
	}
	kz = 18628
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ky + kz
	v6 = m.G38
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ky+37992, b+16)
	a = m.M
	ar = an
	as = eD
	goto e
fh:
	kz = 89434
	goto fi
fc:
	wb = m.G1
	aM = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aM == 0 {
		hj = eJ
		hk = wb + 89434
		hl = 1
		goto T
	}
	kI = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kI
	wc = m.G1
	if kI == 0 {
		hj = aM
		hk = wc + 18628
		hl = 2
		goto T
	}
	kJ = 0
	wd = m.T0[ct].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	we = Fn9627(m, wd, 3)
	a = m.M
	if !(kJ <= we) {
		sB = aM
		sC = 0
		sD = an
		sE = q
		sF = kJ
		goto dP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kK {
		f = aM
		goto S
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kL
	if kL != 0 {
		f = aM
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = aM
	goto S
e1:
	wi = m.Env.PyObject_GetAttr(m, l0, kP)
	a = m.M
	Y = wi
	goto e2
s:
	hi = 0
	t = hi
	u = l2
	v = e
	k = ds
	w = d
	l = dt
	x = du
	y = c
	n = dv
	z = dw
	A = hi
	B = hi
	C = f
	D = h
	goto a
n:
	ds = b3
	dt = b4
	du = b5
	dv = b6
	dw = 0
	goto s
g:
	st = 0
	b3 = st
	b4 = st
	b5 = aV
	b6 = aW
	goto n
b:
	aV = N
	aW = 0
	goto g
h:
	ss = 0
	b3 = aT
	b4 = ss
	b5 = aU
	b6 = ss
	goto n
e3:
	kR = 0
	kS = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if kS < kR {
		aT = kR
		aU = cu
		goto h
	}
	wn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cv = wn
	kT = base.B2i32(kS == 0)
	goto e4
a6:
	ww = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[302])))
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if k6 == 0 {
		goto fj
	}
	wy = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, l0, k5)
	a = m.M
	Z = wy
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	Q = 1937
	if Z == 0 {
		N = Q
		goto b
	}
	wA = m.G11
	if Z == wA {
		goto bb
	}
	wB = m.G12
	if Z == wB {
		goto bb
	}
	wC = m.G5
	if Z != wC {
		goto fl
	}
bb:
	wD = m.G11
	cw = Z
	k9 = base.B2i32(Z != wD)
fm:
	la = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < la {
		goto bc
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lb
	if lb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if k9 != 0 {
		goto bd
	}
	lc = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[290])))
	eK = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[295])))
	wG = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, wF, eK, wG)
	a = m.M
	if br == 0 {
		goto fn
	}
	ld = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ld {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ld + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	cx = br
fp:
	wK = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[296])))
	wL = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(wL)+72))
	if lg == 0 {
		goto fq
	}
	wM = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, cx, lf)
	a = m.M
	eM = wM
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eM
	if eM == 0 {
		N = Q
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lh = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lh {
		goto be
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = li
	if li != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
be:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lj
	wO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[303])))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if ll == lj {
		goto fs
	}
	wQ = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, eO, lk)
	a = m.M
	eP = wQ
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if eP == 0 {
		N = Q
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lm = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lm {
		goto bf
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ln
	if ln != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lo {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lo + 1
fu:
	lp = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[290])))
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[295])))
	wT = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, wS, eR, wT)
	a = m.M
	if bs == 0 {
		goto fv
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lq + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	cy = bs
fx:
	wX = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[296])))
	wY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if lu == 0 {
		goto fy
	}
	wZ = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, cy, lt)
	a = m.M
	aa = wZ
fz:
	if aa == 0 {
		goto bg
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lv = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lv {
		goto bh
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lw
	if lw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bh:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lx
	w1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[297])))
	w2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if lz == lx {
		goto fA
	}
	w3 = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aa, ly)
	a = m.M
	eU = w3
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	if eU != 0 {
		goto fC
	}
	lA = 0
	ds = e
	dt = lA
	du = Q
	dv = aa
	dw = lA
	goto s
e5:
	kW = 0
	kX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if kX < kW {
		aT = kW
		aU = cu
		goto h
	}
	kY = kX
	goto e6
e8:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if k0 < kZ {
		aT = kZ
		aU = cu
		goto h
	}
	k1 = k0
	goto e9
fj:
	wz = m.Env.PyObject_GetAttr(m, l0, k5)
	a = m.M
	Z = wz
	goto fk
fl:
	k7 = 0
	k8 = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if k8 < k7 {
		aT = k7
		aU = Q
		goto h
	}
	wE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cw = wE
	k9 = base.B2i32(k8 == 0)
	goto fm
bi:
	sq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sq
	aV = sp
	aW = sq
	goto g
bj:
	b3 = e
	b4 = 0
	b5 = Q
	b6 = so
	goto n
bg:
	so = 0
	goto bj
bk:
	sn = 0
	dD = sn
	dE = l2
	dF = sj
	dG = sk
	dH = d
	dI = c
	dJ = sn
	dK = sl
	dL = sm
	dM = f
	dN = h
	goto dj
bl:
	sj = sg
	sk = sh
	sl = 0
	sm = si
	goto bk
bm:
	sf = m.G5
	*(*int32)(unsafe.Add(a, uint32(sf))) = sd + 1
	sg = sc
	sh = sf
	si = se
	goto bl
bd:
	lR = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[290])))
	eZ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[295])))
	xb = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, xa, eZ, xb)
	a = m.M
	if bt == 0 {
		goto fD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lS {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = lS + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	cz = bt
fF:
	xf = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[296])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if lW == 0 {
		goto fG
	}
	xh = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, cz, lV)
	a = m.M
	e1 = xh
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e1
	au = 1939
	if e1 == 0 {
		N = au
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lX = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lX {
		goto bn
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lY
	if lY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bn:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lZ
	xj = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[304])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	xk = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if l5 == lZ {
		goto fI
	}
	xl = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, e3, l4)
	a = m.M
	e4 = xl
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	if e4 == 0 {
		N = au
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < l6 {
		goto bo
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = l7
	if l7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bo:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l8
	l9 = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[290])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[295])))
	xo = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, xn, e6, xo)
	a = m.M
	if bu == l8 {
		goto fK
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ma + 1
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	cA = bu
fM:
	xs = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[296])))
	xt = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	md = *(*int32)(unsafe.Add(a, uint32(xt)+72))
	if md == 0 {
		goto fN
	}
	xu = m.T0[md].(func(*base.Module, int32, int32) int32)(m, cA, mc)
	a = m.M
	e8 = xu
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	if e8 == 0 {
		N = au
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	me = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < me {
		goto bp
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = mf
	if mf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bp:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mg
	xw = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[303])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xx = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xx)+72))
	if mi == mg {
		goto fP
	}
	xy = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, fa, mh)
	a = m.M
	fb = xy
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fb
	if fb == 0 {
		N = au
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mj {
		goto bq
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mk
	if mk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bq:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	fe = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe
	if fe == fd {
		he = au
		hf = fd
		goto U
	}
	xA = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[305])))
	ml = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ml {
		mm = ff
		bv = fe
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = ml + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[305])))
	xD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mm = xC
	bv = xD
fR:
	xE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = xE
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = mm
	xF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = xF
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	mn = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[290])))
	fg = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[295])))
	xH = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, xG, fg, xH)
	a = m.M
	if bw == cB {
		goto fS
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mo {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mo + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	cC = bw
fU:
	xL = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[296])))
	xM = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(xM)+72))
	if ms == 0 {
		goto fV
	}
	xN = m.T0[ms].(func(*base.Module, int32, int32) int32)(m, cC, mr)
	a = m.M
	ab = xN
fW:
	aN = 1940
	if ab == 0 {
		N = aN
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mt = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mt {
		goto br
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mu
	if mu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
br:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mv
	xP = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[297])))
	xQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if mx == mv {
		goto fX
	}
	xR = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, ab, mw)
	a = m.M
	fj = xR
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fj
	if fj != 0 {
		goto fZ
	}
	my = 0
	b3 = ab
	b4 = my
	b5 = aN
	b6 = my
	goto n
fn:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto f0
	}
	wH = m.G15
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_GivenExceptionMatches(m, le, wI)
	a = m.M
	if wJ == 0 {
		sp = Q
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	eL = Fn9486(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eL
	if eL == 0 {
		N = Q
		goto b
	}
	cx = eL
	goto fp
fq:
	wN = m.Env.PyObject_GetAttr(m, cx, lf)
	a = m.M
	eM = wN
	goto fr
fs:
	wR = m.Env.PyObject_GetAttr(m, eO, lk)
	a = m.M
	eP = wR
	goto ft
fv:
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr == 0 {
		goto bs
	}
	wU = m.G15
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_GivenExceptionMatches(m, lr, wV)
	a = m.M
	if wW != 0 {
		goto f1
	}
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ls
	so = ls
	goto bj
bs:
	eS = Fn9486(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	if eS == 0 {
		goto bg
	}
	cy = eS
	goto fx
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
fy:
	w0 = m.Env.PyObject_GetAttr(m, cy, lt)
	a = m.M
	aa = w0
	goto fz
fA:
	w4 = m.Env.PyObject_GetAttr(m, aa, ly)
	a = m.M
	eU = w4
	goto fB
fC:
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		goto bt
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bt:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w5
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	w8 = m.Env.PyObject_VectorcallMethod(m, w7, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w8
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lD {
		goto bu
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lE
	if lE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bu:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lF = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lF {
		goto bv
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = lG
	if lG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bv:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	lH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if lH == eW {
		aT = eW
		aU = Q
		goto h
	}
	lI = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lJ = m.Env.PySequence_Contains(m, lH, w9)
	a = m.M
	if lJ < lI {
		aT = lI
		aU = Q
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lK {
		goto bw
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lL
	if lL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lM = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lM {
		goto bx
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = lN
	if lN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if lJ != 1 {
		goto bd
	}
	lO = 0
	lP = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741824 <= lQ {
		sg = e
		sh = lP
		si = lO
		goto bl
	}
	sc = e
	sd = lQ
	se = lO
	goto bm
fD:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto by
	}
	xc = m.G15
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	xe = m.Env.PyErr_GivenExceptionMatches(m, lT, xd)
	a = m.M
	if xe != 0 {
		goto f2
	}
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lU
	aV = 1939
	aW = lU
	goto g
by:
	e0 = Fn9486(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e0
	if e0 != 0 {
		cz = e0
		goto fF
	}
	aV = 1939
	aW = 0
	goto g
f2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
fG:
	xi = m.Env.PyObject_GetAttr(m, cz, lV)
	a = m.M
	e1 = xi
	goto fH
fI:
	xm = m.Env.PyObject_GetAttr(m, e3, l4)
	a = m.M
	e4 = xm
	goto fJ
fK:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto f3
	}
	xp = m.G15
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = m.Env.PyErr_GivenExceptionMatches(m, mb, xq)
	a = m.M
	if xr == 0 {
		sp = au
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f3:
	e7 = Fn9486(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e7
	if e7 == 0 {
		N = au
		goto b
	}
	cA = e7
	goto fM
fN:
	xv = m.Env.PyObject_GetAttr(m, cA, mc)
	a = m.M
	e8 = xv
	goto fO
fP:
	xz = m.Env.PyObject_GetAttr(m, fa, mh)
	a = m.M
	fb = xz
	goto fQ
bz:
	b3 = sa
	b4 = sb
	b5 = aN
	b6 = e
	goto n
bA:
	sa = r9
	sb = 0
	goto bz
bB:
	r9 = 0
	goto bA
U:
	hg = 0
	ds = hg
	dt = hg
	du = he
	dv = hg
	dw = hf
	goto s
fS:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto bC
	}
	xI = m.G15
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_GivenExceptionMatches(m, mp, xJ)
	a = m.M
	if xK != 0 {
		goto f4
	}
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mq
	aV = 1940
	aW = mq
	goto g
bC:
	fh = Fn9486(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	if fh != 0 {
		cC = fh
		goto fU
	}
	aV = 1940
	aW = 0
	goto g
f4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fV:
	xO = m.Env.PyObject_GetAttr(m, cC, mr)
	a = m.M
	ab = xO
	goto fW
fX:
	xS = m.Env.PyObject_GetAttr(m, ab, mw)
	a = m.M
	fj = xS
	goto fY
fZ:
	mz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mz {
		goto bD
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mA
	if mA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bD:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fk
	mB = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mB {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = mB + 1
f5:
	mC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mC {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mC + 1
f6:
	mD = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[290])))
	fl = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[295])))
	xU = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, xT, fl, xU)
	a = m.M
	if bx == 0 {
		goto f7
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mE {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mE + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	cD = bx
f9:
	xY = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[296])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if mI == 0 {
		goto ga
	}
	x0 = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, cD, mH)
	a = m.M
	ac = x0
gb:
	if ac == 0 {
		goto bB
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mJ {
		goto bE
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mK
	if mK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bE:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mL
	x2 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[297])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if mN == mL {
		goto gc
	}
	x4 = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, ac, mM)
	a = m.M
	fo = x4
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	if fo != 0 {
		goto ge
	}
	sa = 0
	sb = ac
	goto bz
f7:
	mF = m.Env.PyErr_Occurred(m)
	a = m.M
	if mF == 0 {
		goto bF
	}
	xV = m.G15
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_GivenExceptionMatches(m, mF, xW)
	a = m.M
	if xX != 0 {
		goto gf
	}
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mG
	r9 = mG
	goto bA
bF:
	fm = Fn9486(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fm
	if fm == 0 {
		goto bB
	}
	cD = fm
	goto f9
gf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
ga:
	x1 = m.Env.PyObject_GetAttr(m, cD, mH)
	a = m.M
	ac = x1
	goto gb
gc:
	x5 = m.Env.PyObject_GetAttr(m, ac, mM)
	a = m.M
	fo = x5
	goto gd
ge:
	mO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mO {
		goto bG
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mP
	if mP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bG:
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x6
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	aO = m.Env.PyObject_VectorcallMethod(m, x8, b+40, int32(-2147483646), int32(0))
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mQ {
		goto bH
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mR
	if mR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bH:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mS {
		goto bI
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mT
	if mT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bI:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	if aO == cE {
		he = aN
		hf = cE
		goto U
	}
	mU = Fn9823(m, d, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mU
	if mU == 0 {
		mV = 0
		ds = aO
		dt = mV
		du = aN
		dv = mV
		dw = cE
		goto s
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mW {
		goto bJ
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mX
	if mX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bJ:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ya
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[307])))
	mY = 0
	yd = m.Env.PyObject_VectorcallMethod(m, yc, b+40, int32(-2147483646), mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mY
	fq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mZ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mZ {
		goto bK
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m0
	if m0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < m1 {
		goto bL
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = m2
	if m2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bL:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == fs {
		he = aN
		hf = fs
		goto U
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto bM
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m4
	if m4 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bM:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[295])))
	by = Fn9465(m, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	cG = 1942
	if by == cF {
		dq = cF
		dr = cG
		goto t
	}
	yh = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[296])))
	yi = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if m6 == 0 {
		goto gg
	}
	yj = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, by, m5)
	a = m.M
	ft = yj
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	if ft == 0 {
		dq = cF
		dr = cG
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < m7 {
		goto bN
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = m8
	if m8 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bN:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m9
	yl = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[297])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ym = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(ym)+72))
	if nb == m9 {
		goto gi
	}
	yn = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, fv, na)
	a = m.M
	fw = yn
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fw
	if fw == 0 {
		rY = cG
		goto bO
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nc = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nc {
		goto bP
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = nd
	if nd != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bP:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ne
	yp = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nf = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[308])))
	if p != nf {
		goto gk
	}
	aP = p
	cH = 1
V:
	np = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < np {
		goto bQ
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nq
	if nq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bQ:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	if cH != 0 {
		goto gl
	}
	o = I
	af = nr
gm:
	y2 = m.G11
	if o == y2 {
		goto bR
	}
	y3 = m.G12
	if o == y3 {
		goto bR
	}
	y4 = m.G5
	if o != y4 {
		goto gn
	}
bR:
	y5 = m.G11
	nW = base.B2i32(o == y5)
gp:
	if nW != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	nX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nX {
		nY = c
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nX + 1
	y6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nY = y6
gq:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nY
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[309])))
	y9 = m.Env.PyObject_VectorcallMethod(m, y8, b+40, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, za)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	nZ = 1949
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == bC {
		R = l2
		S = bC
		T = nZ
		goto d
	}
	zb = m.G11
	if av == zb {
		goto bT
	}
	zc = m.G12
	if av == zc {
		goto bT
	}
	zd = m.G5
	if av != zd {
		goto gr
	}
bT:
	ze = m.G11
	cL = av
	n2 = base.B2i32(av != ze)
gs:
	n3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bU:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n5
	if n2 == n5 {
		goto bS
	}
	zg = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[302])))
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if n7 == 0 {
		goto gt
	}
	zi = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, l0, n6)
	a = m.M
	ag = zi
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	n8 = 1950
	if ag != 0 {
		goto gv
	}
	rG = n8
	rH = 0
gw:
	rI = 0
	rJ = rG
	rK = rH
gx:
	rM = l2
	rN = 0
	rO = rI
	rP = rJ
	rQ = rK
gy:
	g9 = 0
	t = g9
	u = rM
	v = o
	k = rN
	w = d
	l = rO
	x = rP
	y = c
	n = rQ
	z = g9
	A = g9
	B = af
	C = f
	D = h
	goto a
bV:
	hd = 0
	t = hd
	u = l2
	v = I
	k = r4
	w = d
	l = r5
	x = r6
	y = c
	n = r7
	z = r8
	A = hd
	B = hd
	C = f
	D = h
	goto a
bW:
	r4 = r0
	r5 = r1
	r6 = r2
	r7 = r3
	r8 = 0
	goto bV
t:
	rZ = 0
	r0 = dq
	r1 = rZ
	r2 = dr
	r3 = rZ
	goto bW
gg:
	yk = m.Env.PyObject_GetAttr(m, by, m5)
	a = m.M
	ft = yk
	goto gh
gi:
	yo = m.Env.PyObject_GetAttr(m, fv, na)
	a = m.M
	fw = yo
	goto gj
bO:
	hc = 0
	r0 = hc
	r1 = hc
	r2 = rY
	r3 = hc
	goto bW
bX:
	hb = 0
	r4 = hb
	r5 = hb
	r6 = rW
	r7 = hb
	r8 = rX
	goto bV
gk:
	ng = m.G5
	if p == ng {
		aP = ng
		cH = ne
		goto V
	}
	yq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yr = m.G10
	if yq != yr {
		goto gz
	}
	ys = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ys != 1 {
		goto gA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fy = bz & 32
	nh = int32(uint32(bz)>>2) & 7
	if nh == 1 {
		goto gB
	}
	if nh != 2 {
		goto gC
	}
	if fy == 0 {
		goto gD
	}
	if bz&64 != 0 {
		goto gE
	}
	ni = 28
gF:
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(p+ni))))
	bA = yt
u:
	if bA == 92 {
		nm = 2
		goto gG
	}
gA:
	nm = 3
gG:
	aP = p
	cH = base.B2i32(2 == nm)
	goto V
gz:
	nn = 0
	yB = m.Env.PyObject_RichCompare(m, p, nf, int32(2))
	a = m.M
	no = Fn9640(m, yB)
	a = m.M
	if no < nn {
		rW = cG
		rX = nn
		goto bX
	}
	yC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = yC
	cH = no
	goto V
gC:
	if fy == 0 {
		goto gH
	}
	if bz&64 != 0 {
		goto gI
	}
	nk = 28
gJ:
	nl = p + nk
gK:
	yA = *(*int32)(unsafe.Add(a, uint32(nl)))
	bA = yA
	goto u
gD:
	yx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	yy = int32(*(*uint16)(unsafe.Add(a, uint32(yx))))
	bA = yy
	goto u
gB:
	if fy == 0 {
		goto gL
	}
	if bz&64 != 0 {
		goto gM
	}
	nj = 28
gN:
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(p+nj))))
	bA = yu
	goto u
gE:
	ni = 20
	goto gF
gL:
	yv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(yv))))
	bA = yw
	goto u
gM:
	nj = 20
	goto gN
gH:
	yz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nl = yz
	goto gK
gI:
	nk = 20
	goto gJ
bY:
	ha = 0
	t = ha
	u = l2
	v = I
	k = rT
	w = d
	l = rU
	x = 1945
	y = c
	n = rV
	z = ha
	A = ha
	B = ad
	C = f
	D = h
	goto a
bZ:
	rS = 0
	rT = rR
	rU = rS
	rV = rS
	goto bY
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	ns = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ns {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ns + 1
gO:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[295])))
	bB = Fn9465(m, yE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	fz = 0
	cI = 1944
	if bB == fz {
		dq = fz
		dr = cI
		goto t
	}
	yF = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[296])))
	yG = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if nu == 0 {
		goto gP
	}
	yH = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, bB, nt)
	a = m.M
	fA = yH
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	if fA == 0 {
		dq = fz
		dr = cI
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nv {
		goto b0
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nw
	if nw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b0:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nx
	yJ = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[297])))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yK = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if nz == nx {
		goto gR
	}
	yL = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, fC, ny)
	a = m.M
	fD = yL
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fD
	if fD == 0 {
		rY = cI
		goto bO
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nA = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nA {
		goto b1
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nB
	if nB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	yN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yN
	yO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yO
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[310])))
	yR = m.Env.PyObject_VectorcallMethod(m, yQ, b+40, int32(-2147483645), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yR
	yS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	fF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nC = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nC {
		goto b2
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = nD
	if nD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
b2:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nE
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == nE {
		rW = cI
		rX = cJ
		goto bX
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	yT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[302])))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if nH == nF {
		goto gT
	}
	yV = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, l0, nG)
	a = m.M
	ae = yV
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if ae != 0 {
		goto gV
	}
	fG = 0
	rT = fG
	rU = fG
	rV = fG
	goto bY
gP:
	yI = m.Env.PyObject_GetAttr(m, bB, nt)
	a = m.M
	fA = yI
	goto gQ
gR:
	yM = m.Env.PyObject_GetAttr(m, fC, ny)
	a = m.M
	fD = yM
	goto gS
gT:
	yW = m.Env.PyObject_GetAttr(m, l0, nG)
	a = m.M
	ae = yW
	goto gU
gV:
	yX = m.G11
	if ae == yX {
		goto b3
	}
	yY = m.G12
	if ae == yY {
		goto b3
	}
	yZ = m.G5
	if ae != yZ {
		goto gW
	}
b3:
	y0 = m.G11
	cK = ae
	nK = base.B2i32(ae != y0)
gX:
	nL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nL {
		goto b4
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nM
	if nM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
b4:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	if nK != 0 {
		goto b5
	}
	nO = Fn9675(m, ad, I)
	a = m.M
	if nO < 0 {
		rR = nN
		goto bZ
	}
	if nO == 0 {
		goto b5
	}
	nP = m.G5
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	if nQ < 1073741824 {
		sc = I
		sd = nQ
		se = ad
		goto bm
	}
	sj = I
	sk = nP
	sl = 0
	sm = ad
	goto bk
gW:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if nJ < nI {
		rR = nI
		goto bZ
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cK = y1
	nK = base.B2i32(nJ == 0)
	goto gX
b5:
	nR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nR {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = nR + 1
gY:
	nS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nS {
		goto b6
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nT
	if nT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b6:
	o = ad
	af = ad
	goto gm
d:
	rL = 0
	rM = R
	rN = S
	rO = rL
	rP = T
	rQ = rL
	goto gy
gn:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if nU <= nV {
		nW = nV
		goto gp
	}
	rG = 1949
	rH = nU
	goto gw
b7:
	rF = 0
	aY = rF
	aZ = l2
	a0 = o
	a1 = rE
	a2 = d
	a3 = c
	a4 = oe
	a5 = rF
	a6 = af
	a7 = f
	a8 = h
	goto o
bS:
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[295])))
	bE = Fn9465(m, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fI = 0
	fJ = 1954
	if bE == fI {
		R = l2
		S = fI
		T = fJ
		goto d
	}
	zx = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[296])))
	zy = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if oo == 0 {
		goto gZ
	}
	zz = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, bE, on)
	a = m.M
	fK = zz
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fK
	if fK == 0 {
		R = l2
		S = fI
		T = fJ
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	op = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < op {
		goto b8
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = oq
	if oq != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	or = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < or {
		os = cO
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = or + 1
	zB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	os = zB
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = os
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[307])))
	ot = 0
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+40, int32(-2147483645), ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zE
	zF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, zF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ot
	fM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ou = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ou {
		goto b9
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = ov
	if ov != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b9:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fN
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aQ == fN {
		R = l2
		S = fN
		T = fJ
		goto d
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ow {
		goto ca
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ox
	if ox != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ca:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[295])))
	bF = Fn9465(m, zH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	if bF == cP {
		g8 = cP
		goto W
	}
	zI = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[296])))
	zJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(zJ)+72))
	if oz == 0 {
		goto g2
	}
	zK = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bF, oy)
	a = m.M
	fO = zK
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fO
	if fO == 0 {
		g8 = cP
		goto W
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < oA {
		goto cb
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = oB
	if oB != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	oC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oC {
		oD = cQ
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oC + 1
	zM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oD = zM
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oD
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[311])))
	oE = 0
	zP = m.Env.PyObject_VectorcallMethod(m, zO, b+40, int32(-2147483646), oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, zQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oE
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oF = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < oF {
		goto cc
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = oG
	if oG != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cc:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fR
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == fR {
		g8 = fR
		goto W
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oH {
		goto cd
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oI
	if oI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cd:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[295])))
	bG = Fn9465(m, zS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	fS = 1958
	if bG == cR {
		R = g
		S = cR
		T = fS
		goto d
	}
	zT = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[296])))
	zU = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(zU)+72))
	if oK == 0 {
		goto g5
	}
	zV = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, bG, oJ)
	a = m.M
	fT = zV
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT
	if fT == 0 {
		R = g
		S = cR
		T = fS
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oL = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < oL {
		goto ce
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = oM
	if oM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	oN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oN {
		oO = cS
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = oN + 1
	zX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oO = zX
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oO
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[312])))
	oP = 0
	z0 = m.Env.PyObject_VectorcallMethod(m, zZ, b+40, int32(-2147483646), oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, z1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oP
	fV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oQ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < oQ {
		goto cf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = oR
	if oR != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cf:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fW
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == fW {
		R = g
		S = fW
		T = fS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	z2 = m.G11
	if r == z2 {
		goto cg
	}
	z3 = m.G12
	if r == z3 {
		goto cg
	}
	z4 = m.G5
	if r != z4 {
		goto g8
	}
cg:
	z5 = m.G11
	oU = base.B2i32(r == z5)
g9:
	if oU == 0 {
		goto X
	}
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[295])))
	bH = Fn9465(m, z7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	fX = 0
	cT = 1959
	if bH == fX {
		K = fX
		L = cT
		goto c
	}
	z8 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[296])))
	z9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(z9)+72))
	if oW == 0 {
		goto ha
	}
	Aa = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bH, oV)
	a = m.M
	fY = Aa
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fY
	if fY == 0 {
		K = fX
		L = cT
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	oX = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < oX {
		goto ch
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oY
	if oY != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	oZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oZ {
		o0 = cU
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = oZ + 1
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o0 = Ac
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o0
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[313])))
	o1 = 0
	Af = m.Env.PyObject_VectorcallMethod(m, Ae, b+40, int32(-2147483646), o1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, Ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o2 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < o2 {
		goto ci
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = o3
	if o3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
ci:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == f1 {
		K = f1
		L = cT
		goto c
	}
	Ah = m.G11
	if aw == Ah {
		goto cj
	}
	Ai = m.G12
	if aw == Ai {
		goto cj
	}
	Aj = m.G5
	if aw != Aj {
		goto hd
	}
cj:
	Ak = m.G11
	cV = aw
	o6 = base.B2i32(aw != Ak)
he:
	o7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < o7 {
		goto ck
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = o8
	if o8 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ck:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if o6 == cW {
		goto X
	}
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o9
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[295])))
	bI = Fn9465(m, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	f2 = 1960
	if bI == o9 {
		K = cW
		L = f2
		goto c
	}
	Ao = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[314])))
	Ap = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if pb == 0 {
		goto hf
	}
	Aq = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, bI, pa)
	a = m.M
	f3 = Aq
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f3
	if f3 == 0 {
		K = cW
		L = f2
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < pc {
		goto cl
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = pd
	if pd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	As = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	At = m.G28
	if As == At {
		goto hh
	}
	cX = b + 44
	cY = -2147483647
Y:
	Au = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	Av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Av
	Aw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	if bJ == 0 {
		goto hi
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pi {
		pj = bJ
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pi + 1
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pj = Ax
hj:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Az = m.Env.PyObject_Vectorcall(m, Ay, cX, cY, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < pk {
		goto cm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = pl
	if pl != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pm = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pm {
		goto cn
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pn
	if pn != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cZ != 0 {
		goto hk
	}
hi:
	po = 0
	bZ = po
	b0 = f2
	b1 = po
v:
	rz = 0
	rA = bZ
	rB = b0
	rC = b1
hl:
	rD = 0
	t = rD
	u = g
	v = o
	k = rz
	w = d
	l = rA
	x = rB
	y = c
	n = rC
	z = rD
	A = r
	B = af
	C = f
	D = h
	goto a
gr:
	n0 = 0
	n1 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if n1 < n0 {
		R = l2
		S = n0
		T = nZ
		goto d
	}
	zf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cL = zf
	n2 = base.B2i32(n1 == 0)
	goto gs
gt:
	zj = m.Env.PyObject_GetAttr(m, l0, n6)
	a = m.M
	ag = zj
	goto gu
gv:
	zk = m.G11
	if ag == zk {
		goto co
	}
	zl = m.G12
	if ag == zl {
		goto co
	}
	zm = m.G5
	if ag != zm {
		goto hm
	}
co:
	zn = m.G11
	cM = ag
	ob = base.B2i32(ag != zn)
hn:
	oc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oc {
		goto cp
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = od
	if od != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cp:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oe
	if ob != 0 {
		goto ho
	}
	of = m.G5
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < og {
		rE = of
		goto b7
	}
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(oh))) = og + 1
	rE = oh
	goto b7
hm:
	n9 = 0
	oa = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if oa < n9 {
		R = l2
		S = n9
		T = n8
		goto d
	}
	zo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = zo
	ob = base.B2i32(oa == 0)
	goto hn
ho:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	zp = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zq
	zr = m.G38
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = Fn9476(m, zs, b+44, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	oi = 1952
	oj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if oj == bD {
		R = l2
		S = bD
		T = oi
		goto d
	}
	cN = 0
	Fn9517(m, oj, cN, cN, cN)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ok = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ok {
		goto cq
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ol
	if ol != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cq:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = om
	rI = cN
	rJ = oi
	rK = om
	goto gx
gZ:
	zA = m.Env.PyObject_GetAttr(m, bE, on)
	a = m.M
	fK = zA
	goto g0
W:
	b2 = 0
	t = b2
	u = aQ
	v = o
	k = g8
	w = d
	l = b2
	x = 1955
	y = c
	n = b2
	z = b2
	A = b2
	B = af
	C = f
	D = h
	goto a
g2:
	zL = m.Env.PyObject_GetAttr(m, bF, oy)
	a = m.M
	fO = zL
	goto g3
g5:
	zW = m.Env.PyObject_GetAttr(m, bG, oJ)
	a = m.M
	fT = zW
	goto g6
c:
	ry = 0
	rz = K
	rA = ry
	rB = L
	rC = ry
	goto hl
cr:
	bZ = 0
	b0 = rw
	b1 = rx
	goto v
g8:
	oS = 0
	oT = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if oS <= oT {
		oU = oT
		goto g9
	}
	rw = 1959
	rx = oS
	goto cr
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	pr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pr {
		ps = c
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pr + 1
	AB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ps = AB
hp:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[309])))
	AE = m.Env.PyObject_VectorcallMethod(m, AD, b+40, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	pt = 1962
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == bK {
		K = bK
		L = pt
		goto c
	}
	AG = m.G11
	if ax == AG {
		goto cs
	}
	AH = m.G12
	if ax == AH {
		goto cs
	}
	AI = m.G5
	if ax != AI {
		goto hq
	}
cs:
	AJ = m.G11
	c0 = ax
	pw = base.B2i32(ax != AJ)
hr:
	px = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < px {
		goto ct
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = py
	if py != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ct:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gd
	if pw != 0 {
		goto hs
	}
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[295])))
	bL = Fn9465(m, AM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	ge = 1963
	if bL == 0 {
		goto cu
	}
	AN = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[296])))
	AO = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(AO)+72))
	if pA == 0 {
		goto ht
	}
	AP = m.T0[pA].(func(*base.Module, int32, int32) int32)(m, bL, pz)
	a = m.M
	gf = AP
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	if gf == 0 {
		goto cu
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pB = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < pB {
		goto cv
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = pC
	if pC != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	pD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < pD {
		pE = c1
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = pD + 1
	AR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pE = AR
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pE
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[317])))
	pF = 0
	AU = m.Env.PyObject_VectorcallMethod(m, AT, b+40, int32(-2147483646), pF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, AV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pF
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	pG = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pG {
		goto cw
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = pH
	if pH != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cw:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == gi {
		K = gi
		L = ge
		goto c
	}
	AW = m.G11
	if ay == AW {
		goto cx
	}
	AX = m.G12
	if ay == AX {
		goto cx
	}
	AY = m.G5
	if ay != AY {
		goto hw
	}
cx:
	AZ = m.G11
	c2 = ay
	pK = base.B2i32(ay != AZ)
hx:
	pL = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pL {
		goto cy
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pM
	if pM != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cy:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gj
	if pK == gj {
		goto cz
	}
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, bM, b+76, b+72, b+68)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[295])))
	bN = Fn9465(m, A2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	if bN == c3 {
		goto Z
	}
	A3 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[318])))
	A4 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(A4)+72))
	if pO == 0 {
		goto hy
	}
	A5 = m.T0[pO].(func(*base.Module, int32, int32) int32)(m, bN, pN)
	a = m.M
	gk = A5
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gk
	if gk == 0 {
		goto Z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < pP {
		goto cA
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = pQ
	if pQ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A7 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	A8 = m.G28
	if A7 == A8 {
		goto hA
	}
	c4 = -2147483647
	c5 = b + 44
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A9
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Bb = Fn9476(m, Ba, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, Bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pV = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pV {
		goto cB
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pW
	if pW != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
cB:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pX
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c6 == pX {
		goto Z
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < pY {
		goto cC
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = pZ
	if pZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cC:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9445(m, Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	Be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9445(m, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9445(m, Bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
cz:
	qh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qh {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = qh + 1
hB:
	aY = 0
	aZ = g
	a0 = o
	a1 = g
	a2 = d
	a3 = c
	a4 = gj
	a5 = r
	a6 = af
	a7 = f
	a8 = h
	goto o
ha:
	Ab = m.Env.PyObject_GetAttr(m, bH, oV)
	a = m.M
	fY = Ab
	goto hb
hd:
	o4 = 0
	o5 = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if o5 < o4 {
		K = o4
		L = cT
		goto c
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = Al
	o6 = base.B2i32(o5 == 0)
	goto he
hf:
	Ar = m.Env.PyObject_GetAttr(m, bI, pa)
	a = m.M
	f3 = Ar
	goto hg
hh:
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < pe {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = pe + 1
hC:
	pf = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < pf {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = pf + 1
hD:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	f9 = 2
	ga = b + 40
	pg = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < pg {
		cX = ga
		cY = f9
		goto Y
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ph
	if ph != 0 {
		cX = ga
		cY = f9
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	cX = ga
	cY = f9
	goto Y
hk:
	pp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pp {
		goto cD
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pq
	if pq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto X
hq:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if pv < pu {
		K = pu
		L = pt
		goto c
	}
	AK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = AK
	pw = base.B2i32(pv == 0)
	goto hr
cu:
	bZ = gd
	b0 = ge
	b1 = 0
	goto v
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qi {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qi + 1
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	BN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	if bQ == 0 {
		goto hF
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qj {
		qk = bQ
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qj + 1
	BO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qk = BO
hG:
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[320])))
	BR = m.Env.PyObject_VectorcallMethod(m, BQ, b+40, int32(-2147483646), qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = BR
	BS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, BS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ql = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ql {
		goto cE
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = qm
	if qm != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if qn != 0 {
		goto hH
	}
hF:
	bZ = gd
	b0 = 1971
	b1 = 0
	goto v
ht:
	AQ = m.Env.PyObject_GetAttr(m, bL, pz)
	a = m.M
	gf = AQ
	goto hu
hw:
	pI = 0
	pJ = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if pJ < pI {
		K = pI
		L = ge
		goto c
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c2 = A0
	pK = base.B2i32(pJ == 0)
	goto hx
Z:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, Bg)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, Bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c8
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, Bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	Bk = m.G77
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = Fn9466(m, bM, Bl)
	a = m.M
	if Bm != 0 {
		goto hI
	}
	bO = 1965
	bP = c3
w:
	BE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	BF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9469(m, bM, BE, BF, BG)
	a = m.M
	rw = bO
	rx = bP
	goto cr
hy:
	A6 = m.Env.PyObject_GetAttr(m, bN, pN)
	a = m.M
	gk = A6
	goto hz
hA:
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < pR {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = pR + 1
hJ:
	pS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < pS {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = pS + 1
hK:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gp
	gr = 2
	gs = b + 40
	pT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < pT {
		c4 = gr
		c5 = gs
		goto aa
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = pU
	if pU != 0 {
		c4 = gr
		c5 = gs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
	c4 = gr
	c5 = gs
	goto aa
hL:
	BH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, BH)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx
	BI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, BI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gx
	BK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	BL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9469(m, bM, BK, BL, BM)
	a = m.M
	goto cz
hI:
	gu = m.G1
	Fn9467(m, gu+28493, 1965, gu+2593)
	a = m.M
	Fn9468(m, bM, b+84, b+80, b+92)
	a = m.M
	c9 = 1967
	Bn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[295])))
	ao = Fn9465(m, Bn)
	a = m.M
	if ao == 0 {
		bO = c9
		bP = c3
		goto w
	}
	Bo = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[296])))
	Bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(Bp)+72))
	if p1 == 0 {
		goto hM
	}
	Bq = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, ao, p0)
	a = m.M
	J = Bq
hN:
	if J != 0 {
		goto hO
	}
	bO = c9
	bP = ao
	goto w
hM:
	Br = m.Env.PyObject_GetAttr(m, ao, p0)
	a = m.M
	J = Br
	goto hN
hO:
	p2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < p2 {
		goto cF
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = p3
	if p3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cF:
	p4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = p4 + 1
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	p5 = m.Env.PyObject_VectorcallMethod(m, Bt, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p6 {
		ap = p5
		goto hQ
	}
	gv = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		p8 = gv
		goto hR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p7 {
		goto cG
	}
	p8 = p7
hR:
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = p9
	if p9 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cG:
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = Bu
hQ:
	if ap == 0 {
		qg = c9
		goto hS
	}
	Bv = m.G11
	if ap == Bv {
		goto cH
	}
	Bw = m.G12
	if ap == Bw {
		goto cH
	}
	Bx = m.G5
	if ap != Bx {
		goto hT
	}
cH:
	By = m.G11
	da = ap
	qc = base.B2i32(ap != By)
hU:
	qd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qd {
		goto cI
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qe
	if qe != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cI:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qf
	if qc == qf {
		goto hL
	}
	BA = m.Env.PyThreadState_Get(m)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	BD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9508(m, BA, BB, BC, BD)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gw
	qg = 1968
hS:
	bO = qg
	bP = 0
	goto w
hT:
	qa = 0
	qb = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if qb < qa {
		bO = c9
		bP = qa
		goto w
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	da = Bz
	qc = base.B2i32(qb == 0)
	goto hU
hH:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[321])))
	s = Fn9663(m, qn, BU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	db = 1971
	if s == 0 {
		K = 0
		L = db
		goto c
	}
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qo
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	BX = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[322])))
	bR = Fn9663(m, BW, BX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if bR == qo {
		goto cJ
	}
	BY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	BZ = m.G28
	if BY == BZ {
		goto hV
	}
	dc = b + 44
	dd = -2147483648
ab:
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qt
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B2 = Fn9476(m, B1, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, B3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qt
	gE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qu = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < qu {
		goto cK
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = qv
	if qv != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
cK:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if qx == qw {
		goto cJ
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qx
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	qy = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < qy {
		goto cL
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = qz
	if qz != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cL:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	de = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, de, b+72, b+76, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	df = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	qA = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[324])))
	B6 = Fn9476(m, B5, b+44, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	qB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if qB == aR {
		aq = gF
		goto i
	}
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[321])))
	E = Fn9663(m, qB, B9)
	a = m.M
	if E == 0 {
		aq = gF
		goto i
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	Ca = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Cc = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[322])))
	bT = Fn9663(m, Cb, Cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	if bT == bS {
		goto cM
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Ce = m.G28
	if Cd == Ce {
		goto hW
	}
	dg = -2147483648
	dh = b + 44
ac:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qG
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cf
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Ch = Fn9476(m, Cg, dh, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ch
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, Ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qG
	gM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qH {
		goto cN
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qI
	if qI != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
cN:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if qK == qJ {
		goto cM
	}
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qK
	gN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qM = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qM {
		goto cO
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qN
	if qN != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
cO:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	dj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, dj, b+60, b+56, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[325])))
	bV = Fn9465(m, Ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV == di {
		gW = qL
		goto cP
	}
	Cl = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[326])))
	Cm = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(Cm)+72))
	if qP == 0 {
		goto hX
	}
	Cn = m.T0[qP].(func(*base.Module, int32, int32) int32)(m, bV, qO)
	a = m.M
	gO = Cn
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gO
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if gO == 0 {
		gW = dk
		goto cP
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qQ {
		goto cQ
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qR
	if qR != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cp = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	Cq = m.G28
	if Cp == Cq {
		goto hZ
	}
	dl = b + 44
	dm = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = df
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cr
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ct = Fn9476(m, Cs, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, Cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qW {
		goto cR
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = qX
	if qX != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dn != 0 {
		goto h0
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gW = Cv
cP:
	Fn9445(m, gW)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, Cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, Cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, Cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	qY = m.G1
	Fn9467(m, qY+28493, 1973, qY+2593)
	a = m.M
	Fn9468(m, dj, b+80, b+84, b+88)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cz
	CA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CA
	CB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CB
	gX = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gX
	if gX == bW {
		goto ae
	}
	ah = Fn9518(m, E, gX, 0)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qZ {
		goto cS
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q0
	if q0 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cS:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q1 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < q1 {
		goto cT
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = q2
	if q2 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cT:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q3
	if ah == q3 {
		goto ae
	}
	CC = m.G11
	if ah == CC {
		goto cU
	}
	CD = m.G12
	if ah == CD {
		goto cU
	}
	CE = m.G5
	if ah != CE {
		goto h1
	}
cU:
	CF = m.G11
	gZ = base.B2i32(ah == CF)
h2:
	ra = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ra {
		goto cV
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = rb
	if rb != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cV:
	if gZ < 0 {
		goto ae
	}
	if gZ != 0 {
		goto h3
	}
	CM = m.Env.PyThreadState_Get(m)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	CO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9508(m, CM, CN, CO, CP)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
ae:
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	CR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9469(m, dj, CQ, CR, CS)
	a = m.M
	aq = bU
i:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9445(m, CT)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	CU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	CV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	CW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, CW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	re = m.G1
	Fn9467(m, re+28493, 1972, re+2593)
	a = m.M
	Fn9468(m, de, b+88, b+84, b+80)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CZ
	g1 = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g1
	if g1 == aS {
		goto af
	}
	ai = Fn9518(m, s, g1, 0)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rf {
		goto cW
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rg
	if rg != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rh = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < rh {
		goto cX
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ri
	if ri != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
cX:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rj
	if ai == rj {
		goto af
	}
	C0 = m.G11
	if ai == C0 {
		goto cY
	}
	C1 = m.G12
	if ai == C1 {
		goto cY
	}
	C2 = m.G5
	if ai != C2 {
		goto h4
	}
cY:
	C3 = m.G11
	g3 = base.B2i32(ai == C3)
h5:
	rk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rk {
		goto cZ
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rl
	if rl != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cZ:
	if g3 < 0 {
		goto af
	}
	if g3 != 0 {
		goto h6
	}
	C5 = m.Env.PyThreadState_Get(m)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9508(m, C5, C6, C7, C8)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
af:
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9469(m, de, C9, Da, Db)
	a = m.M
	rm = 0
	t = df
	u = g
	v = o
	k = rm
	w = d
	l = aS
	x = db
	y = c
	n = rm
	z = aq
	A = r
	B = af
	C = f
	D = h
	goto a
c0:
	rv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rv {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = rv + 1
h7:
	aY = df
	aZ = g
	a0 = o
	a1 = g
	a2 = d
	a3 = c
	a4 = ru
	a5 = r
	a6 = af
	a7 = f
	a8 = h
	goto o
h6:
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, Dn)
	a = m.M
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g7
	Do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, Dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9469(m, de, Dq, Dr, Ds)
	a = m.M
	ru = aq
	goto c0
cJ:
	rs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rs {
		goto c1
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rt
	if rt != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c1:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	bZ = g6
	b0 = db
	b1 = g6
	goto v
hV:
	gz = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < qp {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = qp + 1
h8:
	qq = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qq {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = qq + 1
h9:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gA
	gC = 1
	gD = b + 40
	qr = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < qr {
		dc = gD
		dd = gC
		goto ab
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = qs
	if qs != 0 {
		dc = gD
		dd = gC
		goto ab
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	dc = gD
	dd = gC
	goto ab
c2:
	Di = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9445(m, Di)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9445(m, Dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9445(m, Dk)
	a = m.M
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[327])))
	bY = Fn9518(m, s, Dm, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	rn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rn {
		goto c3
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ro
	if ro != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bY != 0 {
		goto ia
	}
	rp = 0
	t = df
	u = g
	v = o
	k = dp
	w = d
	l = rp
	x = db
	y = c
	n = rp
	z = bU
	A = r
	B = af
	C = f
	D = h
	goto a
h3:
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9445(m, Dc)
	a = m.M
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g5
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9445(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g5
	De = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9445(m, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g5
	Df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Dg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9469(m, dj, Df, Dg, Dh)
	a = m.M
	goto c2
cM:
	rc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < rc {
		aq = bS
		goto i
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = rd
	if rd != 0 {
		aq = bS
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aq = bS
	goto i
hW:
	gH = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	qC = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < qC {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = qC + 1
ib:
	qD = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < qD {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = qD + 1
ic:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gK = 1
	gL = b + 40
	qE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qE {
		dg = gK
		dh = gL
		goto ac
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qF
	if qF != 0 {
		dg = gK
		dh = gL
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	dg = gK
	dh = gL
	goto ac
h1:
	CL = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	gZ = CL
	goto h2
h0:
	q4 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < q4 {
		goto c4
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = q5
	if q5 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
c4:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	CG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, CG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	CH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9445(m, CH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = do
	CI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, CI)
	a = m.M
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[327])))
	bX = Fn9518(m, E, CK, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	q6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q6 {
		goto c5
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q7
	if q7 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
c5:
	if bX == 0 {
		aq = bU
		goto i
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < q8 {
		goto c6
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = q9
	if q9 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto c2
hX:
	Co = m.Env.PyObject_GetAttr(m, bV, qO)
	a = m.M
	gO = Co
	goto hY
hZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	qS = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qS {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qS + 1
id:
	qT = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qT {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = qT + 1
ie:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gR
	gT = 3
	gU = b + 40
	qU = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < qU {
		dl = gU
		dm = gT
		goto ad
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = qV
	if qV != 0 {
		dl = gU
		dm = gT
		goto ad
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	dl = gU
	dm = gT
	goto ad
h4:
	C4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	g3 = C4
	goto h5
ia:
	rq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rq {
		goto c7
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rr
	if rr != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ru = bU
	goto c0
}
