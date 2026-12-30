//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p12"
	"unsafe"
)

func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	var k, l float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = m.G33
	if b != c {
		g = m.G34
		if b != g {
			if l2 == 0 {
				j = m.Env.PyNumber_Multiply(m, l0, l1)
				a = m.M
				return j
			}
			i = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
			a = m.M
			return i
		}
		h = Fn4991(m, l0, l1, l2)
		a = m.M
		return h
	}
	d = m.G5
	if l1 == d {
		f = Fn4990(m, l0, l2)
		a = m.M
		return f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = m.Env.PyFloat_FromDouble(m, base.F64_mul(k, l))
	a = m.M
	return e
}
func Fn6553(m *base.Module, l0 int32) int32 {
	a := m.M
	var r4, b, r5, fX, r6, r7, r8, fY, fZ, d8, eB, f0, f1, f2, f3, f4 int32
	var f5, eC, r9, sa, sb, sc, eD, f6, eE, f7, sd, f8, eF, se, f9, sf int32
	var ga, gb, gc, gd, ge, gf, gg, eG, T, c1, gh, gi, eH, sg, sh, b9 int32
	var d9, bw, si, sj, gj, gk, sk, gl, gm, eI, c2, sl, sm, eJ, ea, eK int32
	var eL, eb, ec, eM, eN, ed, eO, sn, so, gn, gp, ee, sp, ef, gq, gr int32
	var sq, gs, gt, eP, eg, gu, sr, gv, gw, eQ, eR, gx, gy, gz, gA, gB int32
	var eS, eT, ss, st, su, gC, aj, sv, gD, sw, gE, aJ, sx, gF, sy, gG int32
	var sz, gH, sA, gI, sB, gJ, sC, gK, sD, gL, sE, gM, sF, c3, c4, gN int32
	var gO, gP, gQ, gR, sG, gS, sH, sI, sJ, gT, c5, gU, gV, gW, gX, sK int32
	var sL, gY, sM, sN, eU, sO, gZ, sP, sQ, sR, eV, sS, sT, sU, sV, eW int32
	var sW, sX, g0, sY, sZ, s0, s1, s2, s3, g1, g2, s4, s5, s6, s7, s8 int32
	var r, eX, s9, ta, ca, g3, tb, tc, td, g4, g5, eY, te, tf, cb, g6 int32
	var tg, th, ti, g7, g8, eZ, tj, tk, cc, g9, tl, tm, tn, ha, hb, e0 int32
	var to, tp, cd, hc, tq, tr, ts, hd, he, e1, tt, tu, tv, ce, hf, hg int32
	var tw, tx, ty, hh, hi, hj, hk, e2, tz, hl, tA, tB, bx, hm, hn, tC int32
	var tD, tE, ho, hp, hq, hr, e3, tF, hs, tG, tH, by, ht, hu, tI, tJ int32
	var tK, hv, hw, hx, hy, e4, tL, hz, tM, tN, bz, eh, hA, tO, tP, tQ int32
	var hB, hC, tR, tS, H, hD, ei, ag, e5, hE, hF, au, hG, hH, hI, tT int32
	var aK, hJ, hK, tU, tV, hL, hM, tW, tX, bA, tY, hN, hO, tZ, t0, t1 int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, t2, t3, aL, t4, h0 int32
	var t5, h1, t6, t7, av, h2, h3, e6, ej, t8, t9, aM, ua, h4, ub, h5 int32
	var uc, ud, bB, h6, h7, cf, h8, h9, ia, ib, ue, uf, cg, ic, id, e7 int32
	var ie, ug, uh, ui, ig, ih, uj, uk, ch, ul, um, ci, ii, ij, ik, il int32
	var un, uo, up, im, in, am, cj, uq, ur, an, us, ck, ao, io, ip, ut int32
	var uu, cl, iq, uv, uw, c6, ux, uy, cm, ir, is, it, iu, e8, iv, cn int32
	var iw, ix, ah, iy, iz, iA, iB, iC, uz, uA, iD, iE, iF, iG, ek, uB int32
	var iH, uC, e9, el, em, en, iI, U, eo, c7, aw, uD, uE, iJ, uF, fa int32
	var iK, fb, iL, fc, iM, fd, iN, iO, uG, uH, uI, iP, iQ, iR, fe, uJ int32
	var iS, iT, iU, iV, uK, uL, uM, iW, iX, uN, uO, aN, uP, iY, uQ, iZ int32
	var uR, uS, ax, i0, i1, ff, ay, i2, i3, uT, uU, uV, i4, i5, uW, uX int32
	var uY, ep, i6, i7, i8, i9, ja, jb, uZ, u0, aO, u1, jc, u2, jd, u3 int32
	var u4, ak, je, jf, u5, u6, aP, u7, jg, u8, jh, u9, va, bC, ji, jj int32
	var jk, vb, vc, c8, aQ, jl, jm, jn, jo, vd, fg, ve, jp, vf, vg, vh int32
	var vi, co, jq, jr, aR, js, jt, ju, jv, vj, jw, vk, jx, vl, vm, bD int32
	var jy, jz, jA, jB, vn, vo, vp, jC, jD, vq, vr, aS, vs, jE, vt, jF int32
	var vu, vv, cp, jG, jH, vw, vx, cq, jI, jJ, jK, jL, vy, vz, vA, jM int32
	var jN, c9, vB, vC, vD, vE, bE, vF, jO, jP, vG, vH, vI, jQ, jR, da int32
	var vJ, vK, vL, vM, bF, vN, jS, jT, vO, vP, vQ, jU, jV, vR, vS, aT int32
	var vT, jW, vU, jX, vV, vW, cr, jY, jZ, vX, vY, aU, j0, j1, vZ, j2 int32
	var v0, j3, v1, v2, bG, j4, j5, j6, v3, v4, v5, j7, j8, db, v6, v7 int32
	var v8, v9, bH, wa, j9, wb, wc, wd, ka, kb, dc, we, wf, wg, wh, bI int32
	var wi, kc, wj, wk, wl, kd, ke, bJ, wm, wn, wo, wp, wq, wr, ws, cs int32
	var kf, wt, wu, wv, kg, kh, ww, ai, wx, wy, wz, wA, wB, wC, wD, wE int32
	var wF, wG, wH, wI, ct, ki, wJ, wK, wL, kj, kk, dd, wM, wN, wO, wP int32
	var V, wQ, wR, wS, kl, km, eq, wT, wU, kn, wV, wW, wX, ko, wY, wZ int32
	var kp, w0, w1, w2, kq, kr, w3, K, ks, d, kt, ku, e, fh, kv, w4 int32
	var w5, c, kw, kx, w6, w7, ky, kz, al, u, kA, w8, kB, w9, kC, kD int32
	var xa, xb, xc, kE, kF, xd, xe, xf, kG, kH, xg, xh, xi, kI, kJ, xj int32
	var xk, xl, kK, kL, xm, xn, xo, kM, kN, xp, xq, xr, kO, kP, xs, xt int32
	var xu, kQ, kR, xv, xw, xx, kS, kT, xy, xz, xA, xB, xC, xD, kU, xE int32
	var xF, kV, kW, kX, kY, xG, kZ, xH, xI, xJ, k0, xK, xL, xM, k1, de int32
	var k2, xN, xO, k3, bK, k4, xP, k5, xQ, k6, k7, k8, xR, xS, xT, k9 int32
	var xU, xV, la, lb, lc, ld, le, fi, ap, lf, xW, xX, xY, lg, xZ, x0 int32
	var x1, lh, x2, x3, x4, x5, x6, x7, li, x8, x9, lj, lk, ll, lm, ln int32
	var df, ya, yb, yc, yd, aV, ye, yf, yg, yh, lo, yi, yj, lp, lq, lr int32
	var ls, fj, dg, yk, yl, ym, yn, cu, yo, lt, yp, yq, bL, lu, lv, yr int32
	var ys, yt, lw, yu, yv, lx, ly, lz, lA, fk, dh, yw, yx, yy, yz, cv int32
	var yA, lB, yB, yC, bM, lC, lD, yD, yE, yF, lE, yG, yH, lF, lG, lH int32
	var lI, fl, di, yI, yJ, yK, yL, cw, yM, lJ, yN, yO, bN, lK, lL, yP int32
	var yQ, yR, lM, yS, yT, lN, lO, lP, lQ, lR, dj, yU, yV, yW, yX, aW int32
	var yY, yZ, y0, y1, lS, y2, y3, lT, lU, lV, lW, lX, dk, y4, y5, y6 int32
	var y7, az, y8, y9, fm, lY, za, zb, zc, lZ, zd, ze, l1, l2, l3, l4 int32
	var l5, dl, zf, zg, zh, zi, aX, zj, zk, zl, zm, l6, zn, zo, l7, l8 int32
	var l9, ma, mb, mc, fn, zp, md, zq, zr, aY, me, zs, zt, zu, mf, zv int32
	var zw, mg, mh, mi, mj, mk, dm, zx, zy, zz, zA, aZ, zB, zC, zD, zE int32
	var ml, zF, zG, mm, mn, mo, mp, mq, dn, zH, zI, zJ, zK, a0, zL, zM int32
	var zN, zO, mr, zP, zQ, ms, mt, mu, mv, mw, do, zR, zS, zT, zU, a1 int32
	var zV, zW, zX, zY, mx, zZ, z0, my, mz, mA, mB, mC, dp, z1, z2, z3 int32
	var z4, a2, z5, z6, z7, z8, mD, z9, Aa, mE, mF, mG, mH, mI, dq, Ab int32
	var Ac, Ad, Ae, a3, Af, Ag, Ah, Ai, mJ, Aj, Ak, mK, mL, mM, mN, mO int32
	var dr, Al, Am, An, Ao, a4, Ap, Aq, Ar, As, mP, At, Au, mQ, mR, mS int32
	var mT, mU, ds, Av, Aw, Ax, Ay, a5, Az, AA, AB, AC, mV, AD, AE, mW int32
	var mX, mY, mZ, m0, dt, AF, AG, AH, AI, aA, AJ, AK, fo, m1, AL, AM int32
	var AN, m2, AO, AP, m3, m4, m5, m6, AQ, AR, m7, AS, AT, m8, bO, AU int32
	var AV, AW, m9, AX, AY, na, nb, nc, nd, ne, du, AZ, A0, A1, A2, a6 int32
	var A3, A4, A5, A6, nf, A7, A8, ng, nh, ni, nj, nk, dv, A9, Ba, Bb int32
	var Bc, aB, Bd, Be, fp, nl, Bf, Bg, Bh, nm, Bi, Bj, nn, no, np, nq int32
	var nr, dw, Bk, Bl, Bm, Bn, aC, Bo, Bp, fq, ns, Bq, Br, Bs, nt, Bt int32
	var Bu, nu, nv, nw, nx, ny, dx, Bv, Bw, Bx, By, aD, Bz, BA, fr, nz int32
	var BB, BC, BD, nA, BE, BF, nB, nC, nD, nE, er, fs, BG, BH, a7, nF int32
	var BI, nG, BJ, nH, BK, BL, bP, nI, nJ, bQ, nK, nL, BM, BN, BO, nM int32
	var BP, BQ, nN, nO, nP, nQ, BR, BS, bR, BT, nR, nS, BU, BV, BW, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, ft, BX, BY, BZ, B0, B1, B2, cx, B3 int32
	var B4, cy, n1, n2, n3, n4, B5, B6, B7, n5, n6, B8, B9, a8, Ca, n7 int32
	var Cb, n8, Cc, Cd, L, n9, oa, ob, Ce, Cf, cz, Cg, Ch, cA, oc, od int32
	var Ci, Cj, bS, oe, of, og, oh, oi, Ck, Cl, cB, oj, cC, ok, ol, om int32
	var on, Cm, Cn, aq, oo, op, oq, Co, Cp, a9, Cq, or, Cr, os, Cs, Ct int32
	var aE, ot, ou, Cu, Cv, ba, Cw, ov, Cx, ow, Cy, Cz, bT, ox, oy, oz int32
	var dy, oA, oB, oC, oD, cD, oE, oF, oG, oH, oI, oJ, oK, oL, CA, CB int32
	var CC, oM, oN, CD, N, oO, s, oP, oQ, t, fu, oR, CE, CF, f, oS int32
	var oT, CG, CH, oU, oV, oW, dz, CI, CJ, CK, CL, bb, CM, CN, CO, CP int32
	var oX, CQ, CR, oY, oZ, o0, o1, o2, dA, CS, CT, CU, CV, bc, CW, CX int32
	var CY, CZ, o3, C0, C1, o4, o5, o6, o7, o8, dB, C2, C3, C4, C5, aF int32
	var C6, C7, fv, o9, C8, C9, Da, pa, Db, Dc, pb, pc, pd, pe, pf, dC int32
	var Dd, De, Df, Dg, bd, Dh, Di, Dj, Dk, pg, Dl, Dm, ph, pi, pj, pk int32
	var pl, dD, Dn, Do, Dp, Dq, be, Dr, Ds, Dt, Du, pm, Dv, Dw, pn, po int32
	var pp, pq, pr, dE, Dx, Dy, Dz, DA, aG, DB, DC, fw, ps, DD, DE, DF int32
	var pt, DG, DH, pu, pv, pw, px, DI, DJ, py, DK, DL, pz, bU, DM, DN int32
	var DO, pA, DP, DQ, pB, pC, pD, pE, pF, dF, DR, DS, DT, DU, bf, DV int32
	var DW, DX, DY, pG, DZ, D0, pH, pI, pJ, pK, pL, dG, D1, D2, D3, D4 int32
	var aH, D5, D6, fx, pM, D7, D8, D9, pN, Ea, Eb, pO, pP, pQ, pR, pS int32
	var dH, Ec, Ed, Ee, Ef, bg, Eg, Eh, Ei, Ej, pT, Ek, El, pU, pV, pW int32
	var pX, es, dI, Em, En, Eo, Ep, ab, Eq, fy, Er, Es, pY, Et, Eu, pZ int32
	var Ev, Ew, Ex, Ey, Ez, p0, EA, EB, p1, p2, p3, p4, EC, ED, bV, EE int32
	var p5, p6, EF, EG, EH, p7, p8, p9, qa, qb, qc, qd, qe, EI, EJ, cE int32
	var qf, fz, I, qg, qh, qi, J, fA, qj, qk, W, et, fB, ql, EK, EL int32
	var G, qm, EM, EN, qn, qo, dJ, EO, EP, EQ, ER, bh, ES, ET, EU, EV int32
	var qp, EW, EX, qq, qr, qs, qt, dK, EY, EZ, E0, E1, bi, E2, E3, E4 int32
	var E5, qu, E6, E7, qv, qw, qx, qy, E8, E9, bW, Fa, qz, qA, Fb, Fc int32
	var Fd, qB, qC, qD, qE, qF, qG, qH, qI, cF, qJ, qK, Fe, Ff, Fg, qL int32
	var qM, ac, ad, ae, af, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, eu int32
	var qX, qY, ev, ew, qZ, fC, q0, q1, Fh, Fi, dL, Fj, fD, Fk, q2, Fl int32
	var Fm, Fn, Fo, bX, q3, Fp, Fq, Fr, q4, q5, ar, as, at, q6, bY, bZ int32
	var b0, b1, b2, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var C, D, E, F, b3, b4, b5, b6, b7, rk, fE, fF, fG, fH, fI, fJ int32
	var fK, rl, cG, cH, cI, cJ, bj, bk, bl, bm, bn, rm, fL, Fs, rn, ro int32
	var rp, cK, cL, cM, rq, fM, fN, fO, rr, rs, rt, ru, rv, rw, rx, ry int32
	var fP, fQ, ex, ey, ez, fR, v, w, x, y, z, A, B, rz, rA, rB int32
	var rC, rD, rE, rF, rG, rH, rI, rJ, cN, cO, cP, cQ, cR, cS, cT, j int32
	var k, l, n, o, p, q, rK, rL, dM, dN, dO, dP, dQ, dR, bo, bp int32
	var bq, br, bs, bt, bu, bv, rM, rN, dS, dT, dU, dV, dW, dX, dY, cU int32
	var cV, cW, cX, cY, cZ, c0, rO, rP, dZ, d0, d1, d2, d3, b8, rQ, rR int32
	var O, P, Q, R, S, rS, rT, d4, d5, d6, d7, X, Y, Z, aa, rU int32
	var rV, rW, Ft, Fu, Fv, fS, fT, rX, rY, h, g, i, Fw, rZ, Fx, Fy int32
	var fU, r0, eA, Fz, r1, r2, FA, FB, FC, FD, aI, FE, FF, r3, fV, fW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sd, tY, vF, vN, wa, wi, wQ, ye, yo, yA, yM, yY, y8, zj, zB, zL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zV, z5, Af, Ap, Az, AJ, A3, Bd, Bo, Bz, BT, CM, CW, C6, Dh, Dr
	_, _, _, _, _, _, _, _, _ = DB, DV, D5, Eg, Eq, EE, ES, E2, Fa
	r4 = m.G0
	b = r4 - 256
	m.G0 = b
	r5 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[0])))
	if fX == 0 {
		goto cy
	}
	if fX != l0 {
		goto cz
	}
	fV = 0
	fW = b
H:
	m.G0 = fW + 256
	return fV
cy:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fY + 1
cA:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[0]))) = l0
	d8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[1]))) = d8
	eB = 0
	if d8 != 0 {
		goto cB
	}
	h = eB
	g = b
	i = 1
a:
	Fw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[0])))
	if rZ == 0 {
		goto cC
	}
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[1])))
	if h^1|base.B2i32(Fy == 0) != 0 {
		eA = rZ
		goto cD
	}
	fU = m.G1
	Fn6578(m, fU+22899, i, fU+2443)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[0])))
	if r0 == 0 {
		aI = g
		goto j
	}
	eA = r0
cD:
	Fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[0]))) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < r1 {
		aI = g
		goto j
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = r2
	if r2 != 0 {
		aI = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	aI = g
j:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[0])))
	if FF != 0 {
		goto cE
	}
	r3 = -1
cF:
	fV = r3
	fW = aI
	goto H
cz:
	r6 = m.G1
	r7 = m.G6
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	m.Env.PyErr_SetString(m, r8, r6+90805)
	a = m.M
	fV = -1
	fW = b
	goto H
cB:
	f0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f0 + 1
cG:
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[2]))) = f2
	if f2 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[3]))) = f4
	if f4 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f5 = 0
	eC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[0])))
	sa = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[2])))
	sb = m.Env.PyObject_SetAttrString(m, r9, eC+76223, sa)
	a = m.M
	if !(f5 <= sb) {
		h = f5
		g = b
		i = 1
		goto a
	}
	sc = m.G7
	eD = *(*int32)(unsafe.Add(a, uint32(sc)))
	if eD&-65536 == 51314688 {
		goto cH
	}
	f6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eD)>>(uint(f6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE + 22904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eE + 49329
	f7 = b + 48
	sd = m.Env.PyOS_snprintf(m, f7, int32(200), eE+66380, b+f6)
	a = m.M
	f8 = 1
	eF = 0
	se = m.Env.PyErr_WarnEx(m, eF, f7, f8)
	a = m.M
	if se < eF {
		h = eF
		g = b
		i = f8
		goto a
	}
cH:
	f9 = 0
	sf = m.G1
	ga = m.Env.PyTuple_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[4]))) = ga
	if ga == 0 {
		h = f9
		g = b
		i = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+95378, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[5]))) = gd
	if gd == 0 {
		h = gb
		g = b
		i = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+95378, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[6]))) = gg
	if gg == 0 {
		h = ge
		g = b
		i = 1
		goto a
	}
	eG = 0
	T = m.Env.PyBytes_FromStringAndSize(m, eG, int32(6648))
	a = m.M
	if T == eG {
		h = eG
		g = b
		i = 1
		goto a
	}
	c1 = T + 16
	gh = 0
	gi = gh
	eH = gh
cI:
	sg = m.G1
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(sg+362528+eH))))
	b9 = gi
	d9 = sh | 65280
	bw = eH + 1
cJ:
	if d9&1 == 0 {
		goto cK
	}
	si = m.G1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(si+362528+bw))))
	*(*uint8)(unsafe.Add(a, uint32(c1+b9))) = uint8(sj)
	gj = 1
	eb = b9 + gj
	ec = bw + gj
cL:
	if 6648 <= uint32(eb) {
		goto cM
	}
	if d9&512 == 0 {
		gi = eb
		eH = ec
		goto cI
	}
	b9 = eb
	d9 = int32(uint32(d9) >> 1)
	bw = ec
	goto cJ
cM:
	if ec != 4578 {
		goto cN
	}
	eM = 0
	eN = eM
	ed = eM
	eO = eM
cO:
	sn = m.G1
	so = int32(*(*uint16)(unsafe.Add(a, uint32(sn+361200+ed))))
	gn = so & 1023
	gp = 0
	ee = m.Env.PyUnicode_DecodeUTF8(m, c1+eN, gn, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ee
	if ee == gp {
		ef = ee
		goto I
	}
	if uint32(eO) < 54 {
		ef = ee
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ef = sp
I:
	if ef != 0 {
		goto cP
	}
	gq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gq {
		goto J
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gr
	if gr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	h = 0
	g = b
	i = 1
	goto a
cK:
	gk = bw + 2
	sk = m.G1
	gl = sk + 362528 + bw
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	eI = gm & 255
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(gl+1))))
	if gm <= -1 {
		goto cQ
	}
	eJ = gk
	ea = c2
	eK = eI
K:
	eL = ea + 3
	if eL == 0 {
		goto cR
	}
	base.MemoryCopy(m, c1+b9, c1+(b9-(eK+ea))+-3, eL)
cR:
	eb = eL + b9
	ec = eJ
	goto cL
cQ:
	if !(base.I32_extend8_s(c2) < 0) {
		eJ = gk
		ea = c2 & 31
		eK = c2<<2&384 + eI
		goto K
	}
	sl = m.G1
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl+362528+bw+2))))
	eJ = bw + 3
	ea = sm
	eK = c2<<7&16256 + eI
	goto K
cN:
	Ft = m.G1
	Fu = m.G6
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	m.Env.PyErr_SetString(m, Fv, Ft+64509)
	a = m.M
	fS = 1
	fT = 0
	rX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rX {
		h = fT
		g = b
		i = fS
		goto a
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = rY
	if rY != 0 {
		h = fT
		g = b
		i = fS
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = fT
	g = b
	i = fS
	goto a
cS:
	eP = gs
	eg = -140
cT:
	gu = m.G1
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(gu+362384+eg+140))))
	gv = sr & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, c1+eP, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+885956+eg+1608))) = gw
	if gw != 0 {
		goto cU
	}
	eQ = 1
	eR = 0
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		h = eR
		g = b
		i = eQ
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		h = eR
		g = b
		i = eQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = eR
	g = b
	i = eQ
	goto a
cP:
	sq = m.G1
	*(*int32)(unsafe.Add(a, uint32(sq+885956+ed+288))) = ef
	gs = eN + gn
	gt = eO + 1
	if gt != 295 {
		eN = gs
		ed = ed + 4
		eO = gt
		goto cO
	}
	goto cS
cV:
	gA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	eS = 288
cW:
	eT = 1
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss+885956+eS)))
	su = m.Env.PyObject_Hash(m, st)
	a = m.M
	if su == -1 {
		goto cX
	}
	gC = eS + 4
	if gC == 1608 {
		goto cY
	}
	eS = gC
	goto cW
cU:
	gz = eg + 4
	if gz != 0 {
		eP = eP + gv
		eg = gz
		goto cT
	}
	goto cV
cY:
	aj = 0
	sv = m.G1
	gD = m.Env.PyLong_FromLong(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[7]))) = gD
	if gD == aj {
		h = aj
		g = b
		i = eT
		goto a
	}
	sw = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[8]))) = gE
	if gE == 0 {
		h = aj
		g = b
		i = eT
		goto a
	}
	aJ = 1
	sx = m.G1
	gF = m.Env.PyLong_FromLong(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[9]))) = gF
	if gF == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sy = m.G1
	gG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[10]))) = gG
	if gG == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sz = m.G1
	gH = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[11]))) = gH
	if gH == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sA = m.G1
	gI = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[12]))) = gI
	if gI == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sB = m.G1
	gJ = m.Env.PyLong_FromLong(m, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[13]))) = gJ
	if gJ == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sC = m.G1
	gK = m.Env.PyLong_FromLong(m, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[14]))) = gK
	if gK == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sD = m.G1
	gL = m.Env.PyLong_FromLong(m, int32(256))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[15]))) = gL
	if gL == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sE = m.Env.PyErr_Occurred(m)
	a = m.M
	if sE != 0 {
		goto e
	}
	gM = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gM == 0 {
		goto q
	}
	sF = m.G1
	c3 = m.Env.PyUnicode_FromStringAndSize(m, sF+82819, int32(9))
	a = m.M
	if c3 == 0 {
		goto q
	}
	c4 = m.Env.PyObject_GetItem(m, gM, c3)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gN {
		goto M
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gO
	if gO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
M:
	if c4 == 0 {
		goto q
	}
	gP = m.Env.PyObject_IsTrue(m, c4)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gQ {
		goto N
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = gR
	if gR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
N:
	if gP == -1 {
		goto q
	}
	sG = m.G1
	*(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[16]))) = gP
cZ:
	sJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sJ
	gT = 1
	c5 = m.Env.PyTuple_Pack(m, gT, b)
	a = m.M
	if c5 == 0 {
		goto c0
	}
	gU = m.G1
	gV = Fn6554(m, 0, gU+733504, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[17]))) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gW {
		gY = gV
		goto c1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = gX
	if gX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
c2:
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[17])))
	gY = sL
c1:
	if gY != 0 {
		goto O
	}
c0:
	sM = m.Env.PyErr_Occurred(m)
	a = m.M
	if sM == 0 {
		goto O
	}
	h = gT
	g = b
	i = 1
	goto a
cX:
	h = 0
	g = b
	i = eT
	goto a
e:
	rW = 1
	h = rW
	g = b
	i = rW
	goto a
q:
	gS = 1
	sH = m.G1
	*(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[16]))) = gS
	sI = m.Env.PyErr_Occurred(m)
	a = m.M
	if sI == 0 {
		goto cZ
	}
	h = gS
	g = b
	i = 1
	goto a
O:
	sN = m.Env.PyErr_Occurred(m)
	a = m.M
	if sN != 0 {
		goto e
	}
	eU = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[17])))
	gZ = Fn6554(m, sO, eU+733592, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[18]))) = gZ
	if gZ != 0 {
		goto c3
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP != 0 {
		goto e
	}
c3:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[19])))
	if sR == 0 {
		goto c4
	}
	eV = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[0])))
	sT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[20])))
	sU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	sV = m.Env.PyObject_SetAttr(m, sS, sT, sU)
	a = m.M
	if sV < 0 {
		goto e
	}
c4:
	eW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eW == 0 {
		goto e
	}
	sW = m.G1
	sX = m.Env.PyDict_GetItemString(m, eW, sW+22904)
	a = m.M
	if sX != 0 {
		goto c5
	}
	g0 = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[0])))
	sZ = m.Env.PyDict_SetItemString(m, eW, g0+22904, sY)
	a = m.M
	if sZ < 0 {
		goto e
	}
c5:
	s0 = Fn6555(m)
	a = m.M
	if s0 < 0 {
		goto e
	}
	s1 = Fn6556(m)
	a = m.M
	if s1 < 0 {
		goto e
	}
	s2 = Fn6557(m)
	a = m.M
	if s2 < 0 {
		goto e
	}
	s3 = m.G1
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[22]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < g2 {
		goto c6
	}
	s4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s4))) = g2 + 1
c6:
	s5 = Fn6558(m)
	a = m.M
	if s5 < 0 {
		goto e
	}
	s6 = Fn6559(m)
	a = m.M
	if s6 < 0 {
		goto e
	}
	s7 = Fn6560(m)
	a = m.M
	if s7 < 0 {
		goto e
	}
	s8 = Fn6561(m)
	a = m.M
	if s8 < 0 {
		goto e
	}
	r = 1
	eX = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[23])))
	ca = Fn6562(m, ta, eX, eX)
	a = m.M
	if ca == 0 {
		h = r
		g = b
		i = 132
		goto a
	}
	g3 = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[1])))
	tc = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[23])))
	td = m.Env.PyDict_SetItem(m, tb, tc, ca)
	a = m.M
	if 0 <= td {
		goto c7
	}
	ar = 132
	as = ca
	at = eX
i:
	q6 = 0
	bY = ar
	bZ = as
	b0 = q6
	b1 = at
	b2 = q6
l:
	q7 = 0
	v = bY
	w = bZ
	x = b0
	y = b1
	z = q7
	A = b2
	B = q7
c:
	rz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rz {
		cN = v
		cO = x
		cP = y
		cQ = z
		cR = 0
		cS = A
		cT = B
		goto r
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rA
	rB = 0
	if rA != 0 {
		cN = v
		cO = x
		cP = y
		cQ = z
		cR = rB
		cS = A
		cT = B
		goto r
	}
	rC = v
	rD = w
	rE = x
	rF = y
	rG = z
	rH = rB
	rI = A
	rJ = B
c8:
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
	cN = rC
	cO = rE
	cP = rF
	cQ = rG
	cR = rH
	cS = rI
	cT = rJ
r:
	if cQ == 0 {
		dM = cN
		dN = cO
		dO = cP
		dP = cR
		dQ = cS
		dR = cT
		goto v
	}
	j = cN
	k = cO
	l = cP
	n = cQ
	o = cR
	p = cS
	q = cT
b:
	rK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rK {
		dM = j
		dN = k
		dO = l
		dP = o
		dQ = p
		dR = q
		goto v
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rL
	if rL != 0 {
		dM = j
		dN = k
		dO = l
		dP = o
		dQ = p
		dR = q
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dM = j
	dN = k
	dO = l
	dP = o
	dQ = p
	dR = q
v:
	if dR == 0 {
		dS = r
		dT = b
		dU = dM
		dV = dN
		dW = dO
		dX = dP
		dY = dQ
		goto w
	}
	bo = r
	bp = b
	bq = dM
	br = dN
	bs = dO
	bt = dP
	bu = dQ
	bv = dR
p:
	rM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rM {
		dS = bo
		dT = bp
		dU = bq
		dV = br
		dW = bs
		dX = bt
		dY = bu
		goto w
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rN
	if rN != 0 {
		dS = bo
		dT = bp
		dU = bq
		dV = br
		dW = bs
		dX = bt
		dY = bu
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	dS = bo
	dT = bp
	dU = bq
	dV = br
	dW = bs
	dX = bt
	dY = bu
w:
	if dY == 0 {
		dZ = dS
		d0 = dT
		d1 = dU
		d2 = dV
		d3 = dW
		b8 = dX
		goto x
	}
	cU = dS
	cV = dT
	cW = dU
	cX = dV
	cY = dW
	cZ = dX
	c0 = dY
y:
	rO = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rO {
		dZ = cU
		d0 = cV
		d1 = cW
		d2 = cX
		d3 = cY
		b8 = cZ
		goto x
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rP
	if rP != 0 {
		dZ = cU
		d0 = cV
		d1 = cW
		d2 = cX
		d3 = cY
		b8 = cZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	dZ = cU
	d0 = cV
	d1 = cW
	d2 = cX
	d3 = cY
	b8 = cZ
x:
	if b8 == 0 {
		goto z
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rQ {
		goto z
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = rR
	if rR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
z:
	if d3 == 0 {
		d4 = dZ
		d5 = d0
		d6 = d1
		d7 = d2
		goto A
	}
	O = dZ
	P = d0
	Q = d1
	R = d2
	S = d3
f:
	rS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < rS {
		d4 = O
		d5 = P
		d6 = Q
		d7 = R
		goto A
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = rT
	if rT != 0 {
		d4 = O
		d5 = P
		d6 = Q
		d7 = R
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d4 = O
	d5 = P
	d6 = Q
	d7 = R
A:
	if d7 == 0 {
		h = d4
		g = d5
		i = d6
		goto a
	}
	X = d4
	Y = d5
	Z = d6
	aa = d7
h:
	rU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rU {
		h = X
		g = Y
		i = Z
		goto a
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rV
	if rV != 0 {
		h = X
		g = Y
		i = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	h = X
	g = Y
	i = Z
	goto a
s:
	fR = 0
	bo = r
	bp = b
	bq = ex
	br = fR
	bs = fR
	bt = fR
	bu = ey
	bv = ez
	goto p
B:
	ex = fP
	ey = 0
	ez = fQ
	goto s
P:
	fP = 163
	fQ = ry
	goto B
Q:
	rx = 0
	j = rs
	k = rt
	l = ru
	n = rv
	o = rw
	p = rx
	q = rx
	goto b
C:
	rr = 0
	rs = fM
	rt = rr
	ru = fN
	rv = fO
	rw = rr
	goto Q
m:
	rq = 0
	cU = r
	cV = b
	cW = cK
	cX = rq
	cY = cL
	cZ = rq
	c0 = cM
	goto y
n:
	rm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[22])))
	Fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[22]))) = Fs
	rn = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rn {
		cN = bj
		cO = 0
		cP = bk
		cQ = bl
		cR = bm
		cS = bn
		cT = am
		goto r
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = ro
	rp = 0
	if ro != 0 {
		cN = bj
		cO = rp
		cP = bk
		cQ = bl
		cR = bm
		cS = bn
		cT = am
		goto r
	}
	rC = bj
	rD = fL
	rE = rp
	rF = bk
	rG = bl
	rH = bm
	rI = bn
	rJ = am
	goto c8
o:
	bj = cG
	bk = cH
	bl = 0
	bm = cI
	bn = cJ
	goto n
D:
	rl = 0
	cG = fJ
	cH = fK
	cI = rl
	cJ = rl
	goto o
E:
	fI = 0
	j = fE
	k = fI
	l = fF
	n = fG
	o = fI
	p = fH
	q = fI
	goto b
k:
	rk = 0
	j = b3
	k = b4
	l = b5
	n = b6
	o = rk
	p = rk
	q = b7
	goto b
d:
	b3 = C
	b4 = 0
	b5 = D
	b6 = E
	b7 = F
	goto k
R:
	rj = 0
	j = re
	k = rj
	l = rf
	n = rg
	o = rj
	p = rh
	q = ri
	goto b
S:
	rd = 0
	v = q8
	w = q9
	x = ra
	y = rb
	z = rd
	A = rd
	B = rc
	goto c
c7:
	g4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g4 {
		goto T
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g5
	if g5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
T:
	eY = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[24])))
	cb = Fn6562(m, tf, eY, eY)
	a = m.M
	if cb == 0 {
		h = r
		g = b
		i = 133
		goto a
	}
	g6 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	th = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[24])))
	ti = m.Env.PyDict_SetItem(m, tg, th, cb)
	a = m.M
	if !(0 <= ti) {
		ar = 133
		as = cb
		at = eY
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g7 {
		goto U
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g8
	if g8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
U:
	eZ = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[25])))
	cc = Fn6562(m, tk, eZ, eZ)
	a = m.M
	if cc == 0 {
		h = r
		g = b
		i = 134
		goto a
	}
	g9 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	tm = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[25])))
	tn = m.Env.PyDict_SetItem(m, tl, tm, cc)
	a = m.M
	if !(0 <= tn) {
		ar = 134
		as = cc
		at = eZ
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ha {
		goto V
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hb
	if hb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
V:
	e0 = 0
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[26])))
	cd = Fn6562(m, tp, e0, e0)
	a = m.M
	if cd == 0 {
		h = r
		g = b
		i = 135
		goto a
	}
	hc = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[1])))
	tr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[26])))
	ts = m.Env.PyDict_SetItem(m, tq, tr, cd)
	a = m.M
	if !(0 <= ts) {
		ar = 135
		as = cd
		at = e0
		goto i
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hd {
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = he
	if he != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
W:
	e1 = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tu
	tv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tv
	ce = Fn6563(m, b+48, 3)
	a = m.M
	if ce == 0 {
		h = r
		g = b
		i = 137
		goto a
	}
	hf = 0
	hg = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	tx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[30])))
	ty = m.Env.PyDict_SetItem(m, tw, tx, ce)
	a = m.M
	if !(hf <= ty) {
		ar = 137
		as = ce
		at = hf
		goto i
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hh {
		goto X
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hi
	if hi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[31])))
	e2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[32])))
	tz = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if hl == 0 {
		goto c9
	}
	tA = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, e2, hk)
	a = m.M
	bx = tA
da:
	if bx != 0 {
		goto db
	}
	h = r
	g = b
	i = 139
	goto a
c9:
	tB = m.Env.PyObject_GetAttr(m, e2, hk)
	a = m.M
	bx = tB
	goto da
db:
	hm = 0
	hn = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[1])))
	tD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	tE = m.Env.PyDict_SetItem(m, tC, tD, bx)
	a = m.M
	if !(hm <= tE) {
		ar = 139
		as = bx
		at = hm
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ho {
		goto Y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hp
	if hp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Y:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[31])))
	e3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[34])))
	tF = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if hs == 0 {
		goto dc
	}
	tG = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, e3, hr)
	a = m.M
	by = tG
dd:
	if by != 0 {
		goto de
	}
	h = r
	g = b
	i = 140
	goto a
dc:
	tH = m.Env.PyObject_GetAttr(m, e3, hr)
	a = m.M
	by = tH
	goto dd
de:
	ht = 0
	hu = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[1])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[35])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, by)
	a = m.M
	if !(ht <= tK) {
		ar = 140
		as = by
		at = ht
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto Z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
Z:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[31])))
	e4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[36])))
	tL = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if hz == 0 {
		goto df
	}
	tM = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, e4, hy)
	a = m.M
	bz = tM
dg:
	if bz != 0 {
		goto dh
	}
	h = r
	g = b
	i = 141
	goto a
df:
	tN = m.Env.PyObject_GetAttr(m, e4, hy)
	a = m.M
	bz = tN
	goto dg
dh:
	eh = 0
	hA = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	tP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[37])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, bz)
	a = m.M
	if !(eh <= tQ) {
		ar = 141
		as = bz
		at = eh
		goto i
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aa:
	tR = m.G15
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tS
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H == 0 {
		h = 1
		g = b
		i = 146
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hD {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hD + 1
di:
	ei = 146
	ag = Fn6564(m, H)
	a = m.M
	if ag == 0 {
		e5 = 0
		v = ei
		w = H
		x = e5
		y = eh
		z = H
		A = e5
		B = e5
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		goto ab
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	au = Fn6565(m, ag)
	a = m.M
	if au == 0 {
		q8 = ei
		q9 = H
		ra = 0
		rb = eh
		rc = ag
		goto S
	}
	hG = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[27])))
	tT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[38])))
	aK = Fn6566(m, au, ag, hI, hI, tT, hG)
	a = m.M
	if aK == 0 {
		hJ = 0
		v = ei
		w = H
		x = hJ
		y = hG
		z = au
		A = hJ
		B = ag
		goto c
	}
	if ag == H {
		goto dj
	}
	hK = 0
	tU = m.G1
	tV = m.Env.PyDict_SetItemString(m, aK, tU+76538, H)
	a = m.M
	if tV < hK {
		hP = ei
		hQ = H
		hR = hK
		goto ac
	}
dj:
	hL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[27])))
	bA = Fn6567(m, au, tX, ag, aK)
	a = m.M
	if bA != 0 {
		goto dk
	}
	re = 146
	rf = 0
	rg = au
	rh = aK
	ri = ag
	goto R
dl:
	hS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hS {
		goto ae
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hT
	if hT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ae:
	hU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hU {
		goto af
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hV
	if hV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
af:
	hW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hW {
		goto ag
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hX
	if hX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ag:
	hY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hY {
		goto ah
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hZ
	if hZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[24])))
	aL = Fn6568(m, t3)
	a = m.M
	if aL != 0 {
		goto dm
	}
	h = 1
	g = b
	i = 163
	goto a
ac:
	v = hP
	w = hQ
	x = 0
	y = hR
	z = au
	A = aK
	B = ag
	goto c
dk:
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	hN = 0
	hO = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[27])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, bA)
	a = m.M
	if hN <= t1 {
		goto dl
	}
	hP = 146
	hQ = bA
	hR = hN
	goto ac
dm:
	t4 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[39])))
	t5 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if h1 == 0 {
		goto dn
	}
	t6 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, aL, h0)
	a = m.M
	av = t6
do:
	if av == 0 {
		ry = aL
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h2 {
		goto ai
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h3
	if h3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	e6 = 163
	ej = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[24])))
	aM = Fn6568(m, t9)
	a = m.M
	if aM == ej {
		fM = e6
		fN = ej
		fO = av
		goto C
	}
	ua = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[40])))
	ub = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(ub)+72))
	if h5 == 0 {
		goto dp
	}
	uc = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, aM, h4)
	a = m.M
	bB = uc
dq:
	if bB == 0 {
		C = e6
		D = ej
		E = av
		F = aM
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h6 {
		goto aj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h7
	if h7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	cf = Fn6569(m, av, bB)
	a = m.M
	if cf == 0 {
		fE = e6
		fF = ej
		fG = av
		fH = bB
		goto E
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h8 {
		goto ak
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h9
	if h9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	ia = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ia {
		goto al
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ib
	if ib != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
al:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[41])))
	cg = m.Env.PyNumber_Add(m, cf, uf)
	a = m.M
	if cg == 0 {
		ry = cf
		goto P
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ic {
		goto am
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = id
	if id != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
am:
	e7 = 0
	ie = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[1])))
	uh = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[42])))
	ui = m.Env.PyDict_SetItem(m, ug, uh, cg)
	a = m.M
	if e7 <= ui {
		goto dr
	}
	cK = 163
	cL = e7
	cM = cg
	goto m
dn:
	t7 = m.Env.PyObject_GetAttr(m, aL, h0)
	a = m.M
	av = t7
	goto do
dp:
	ud = m.Env.PyObject_GetAttr(m, aM, h4)
	a = m.M
	bB = ud
	goto dq
dr:
	ig = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ig {
		goto an
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ih
	if ih != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
an:
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[42])))
	ch = Fn6568(m, uk)
	a = m.M
	if ch == 0 {
		h = 1
		g = b
		i = 164
		goto a
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[43])))
	ci = m.Env.PyNumber_Add(m, ch, um)
	a = m.M
	if ci == 0 {
		cK = 164
		cL = e7
		cM = ch
		goto m
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ii {
		goto ao
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ij
	if ij != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ao:
	ik = 0
	il = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	uo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[44])))
	up = m.Env.PyDict_SetItem(m, un, uo, ci)
	a = m.M
	if !(ik <= up) {
		ex = 164
		ey = ik
		ez = ci
		goto s
	}
	im = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < im {
		goto ap
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = in
	if in != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ap:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		fJ = 166
		fK = 0
		goto D
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ur
	an = 167
	us = m.G62
	ck = Fn6570(m, us, b+52, -2147483647)
	a = m.M
	if ck == cj {
		fJ = an
		fK = cj
		goto D
	}
	ao = m.Env.PySet_New(m, ck)
	a = m.M
	if ao == 0 {
		cG = an
		cH = cj
		cI = 0
		cJ = ck
		goto o
	}
	io = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < io {
		goto aq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ip
	if ip != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aq:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[45])))
	cl = Fn6571(m, uu)
	a = m.M
	if cl == 0 {
		iq = 0
		bj = an
		bk = cj
		bl = ao
		bm = iq
		bn = iq
		goto n
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[44])))
	c6 = Fn6568(m, uw)
	a = m.M
	if c6 == 0 {
		bj = an
		bk = cj
		bl = ao
		bm = cl
		bn = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	cm = Fn6570(m, uy, b+52, -2147483646)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ir {
		goto ar
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = is
	if is != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ar:
	it = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < it {
		goto as
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iu
	if iu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
as:
	e8 = 0
	if cm == 0 {
		iv = 0
		bj = an
		bk = iv
		bl = ao
		bm = e8
		bn = iv
		goto n
	}
	cn = m.Env.PySet_New(m, cm)
	a = m.M
	if cn == 0 {
		bj = an
		bk = 0
		bl = ao
		bm = e8
		bn = cm
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iw {
		goto at
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ix
	if ix != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	ah = m.Env.PyNumber_Subtract(m, ao, cn)
	a = m.M
	if ah == 0 {
		bj = an
		bk = cn
		bl = ao
		bm = e8
		bn = 0
		goto n
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iy {
		goto au
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iz
	if iz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	iA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iA {
		goto av
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iB
	if iB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
av:
	iC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	uz = m.G30
	if iC == uz {
		goto ds
	}
	uA = m.G31
	if iC != uA {
		goto dt
	}
ds:
	iD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iD <= 1073741823 {
		goto du
	}
	U = ah
	eo = 0
	c7 = 0
F:
	aw = eo
G:
	if c7 != 0 {
		goto dv
	}
	uD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	uE = m.G30
	iJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uD != uE {
		goto dw
	}
	if iJ <= aw {
		goto t
	}
	uF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(uF+aw<<2)))
	iK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if iK < 1073741824 {
		fc = fa
		iM = iK
		goto aw
	}
	fd = fa
ax:
	ev = fd
	ew = aw + 1
dx:
	qZ = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[22]))) = ev
	q0 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < q0 {
		dL = ev
		goto ay
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = q1
	if q1 != 0 {
		dL = ev
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[22])))
	dL = Fi
ay:
	Fj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[47])))
	Fk = m.G5
	if fD == Fk {
		goto dy
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	Fl = *(*int32)(unsafe.Add(a, uint32(q2)+84))
	Fm = m.G20
	if q2 == Fm {
		goto az
	}
	if Fl&268435456 == 0 {
		goto az
	}
dy:
	Fn = m.Env.PyNumber_Remainder(m, fD, dL)
	a = m.M
	bX = Fn
dz:
	q3 = 0
	if bX != 0 {
		goto dA
	}
	cG = 166
	cH = U
	cI = q3
	cJ = 0
	goto o
aA:
	if 1073741823 < e9 {
		U = el
		eo = em
		c7 = en
		goto F
	}
	iI = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iI
	if iI != 0 {
		U = el
		eo = em
		c7 = en
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	U = el
	eo = em
	c7 = en
	goto F
dt:
	iG = 0
	ek = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	if ek != 0 {
		goto dB
	}
	cG = an
	cH = 0
	cI = iG
	cJ = ah
	goto o
du:
	iE = iD + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iE
	iF = 0
	e9 = iE
	el = ah
	em = iF
	en = iF
	goto aA
dB:
	uB = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(uB)+112))
	if iH == 0 {
		cG = an
		cH = ek
		cI = iG
		cJ = ah
		goto o
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ah)))
	e9 = uC
	el = ek
	em = -1
	en = iH
	goto aA
t:
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iP {
		goto aB
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	if iQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	iR = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[22])))
	uJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[22]))) = uJ
	iS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < iS {
		goto aC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = iT
	if iT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
aC:
	iU = 0
	iV = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	uL = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[48])))
	uM = m.Env.PyDict_SetItem(m, uK, uL, am)
	a = m.M
	if iU <= uM {
		goto dC
	}
	ex = 166
	ey = iU
	ez = am
	goto s
dv:
	iN = m.T0[c7].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if iN != 0 {
		ev = iN
		ew = aw
		goto dx
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto t
	}
	uG = m.G25
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = Fn6572(m, iO, uH)
	a = m.M
	if uI == 0 {
		fJ = an
		fK = U
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
aw:
	*(*int32)(unsafe.Add(a, uint32(fc))) = iM + 1
	fd = fc
	goto ax
dw:
	if iJ <= aw {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(U+16+aw<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < iL {
		fd = fb
		goto ax
	}
	fc = fb
	iM = iL
	goto aw
dC:
	iW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iW {
		goto aD
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iX
	if iX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[48])))
	aN = Fn6568(m, uO)
	a = m.M
	if aN == 0 {
		goto aE
	}
	uP = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[49])))
	uQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(uQ)+72))
	if iZ == 0 {
		goto dD
	}
	uR = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aN, iY)
	a = m.M
	ax = uR
dE:
	if ax != 0 {
		goto dF
	}
	cK = 168
	cL = 0
	cM = aN
	goto m
aE:
	h = 1
	g = b
	i = 168
	goto a
dD:
	uS = m.Env.PyObject_GetAttr(m, aN, iY)
	a = m.M
	ax = uS
	goto dE
dF:
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < i0 {
		goto aF
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i1
	if i1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aF:
	ff = 169
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		fM = ff
		fN = 0
		fO = ax
		goto C
	}
	i2 = 0
	i3 = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[13])))
	uU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[50])))
	uV = m.Env.PyDict_SetItem(m, ay, uT, uU)
	a = m.M
	if uV < i2 {
		fE = ff
		fF = i2
		fG = ax
		fH = ay
		goto E
	}
	i4 = 0
	i5 = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[14])))
	uX = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[51])))
	uY = m.Env.PyDict_SetItem(m, ay, uW, uX)
	a = m.M
	if uY < i4 {
		fE = ff
		fF = i4
		fG = ax
		fH = ay
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	ep = Fn6570(m, ax, b+52, -2147483647)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto aG
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto aH
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	if ep == 0 {
		goto aE
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ja {
		goto aI
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jb
	if jb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aI:
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[23])))
	aO = Fn6568(m, u0)
	a = m.M
	if aO == 0 {
		goto aJ
	}
	u1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[52])))
	u2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if jd == 0 {
		goto dG
	}
	u3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aO, jc)
	a = m.M
	ak = u3
dH:
	if ak != 0 {
		goto dI
	}
	cK = 173
	cL = 0
	cM = aO
	goto m
aJ:
	h = 1
	g = b
	i = 173
	goto a
dG:
	u4 = m.Env.PyObject_GetAttr(m, aO, jc)
	a = m.M
	ak = u4
	goto dH
dI:
	je = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < je {
		goto aK
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jf
	if jf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[23])))
	aP = Fn6568(m, u6)
	a = m.M
	if aP == 0 {
		O = r
		P = b
		Q = 173
		R = 0
		S = ak
		goto f
	}
	u7 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[53])))
	u8 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if jh == 0 {
		goto dJ
	}
	u9 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, aP, jg)
	a = m.M
	bC = u9
dK:
	if bC != 0 {
		goto dL
	}
	ar = 173
	as = aP
	at = ak
	goto i
dJ:
	va = m.Env.PyObject_GetAttr(m, aP, jg)
	a = m.M
	bC = va
	goto dK
dL:
	ji = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ji {
		goto aL
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jj
	if jj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	jk = 173
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[42])))
	c8 = Fn6568(m, vc)
	a = m.M
	if c8 == 0 {
		O = r
		P = b
		Q = jk
		R = bC
		S = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	aQ = Fn6570(m, bC, b+52, -2147483647)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jl {
		goto aM
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jm
	if jm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aM:
	jn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jn {
		goto aN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jo
	if jo != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aN:
	if aQ == 0 {
		O = r
		P = b
		Q = jk
		R = 0
		S = ak
		goto f
	}
	vd = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[54])))
	ve = m.G5
	if fg == ve {
		goto dM
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(jp)+84))
	vg = m.G20
	if jp == vg {
		goto aO
	}
	if vf&268435456 == 0 {
		goto aO
	}
dM:
	vh = m.Env.PyNumber_Remainder(m, fg, aQ)
	a = m.M
	co = vh
dN:
	if co != 0 {
		goto dO
	}
	cK = 173
	cL = ak
	cM = aQ
	goto m
aO:
	vi = m.Env.PyUnicode_Format(m, fg, aQ)
	a = m.M
	co = vi
	goto dN
dO:
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jq {
		goto aP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jr
	if jr != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	aR = Fn6570(m, ak, b+52, -2147483647)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < js {
		goto aQ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jt
	if jt != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aQ:
	ju = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ju {
		goto aR
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jv
	if jv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	if aR == 0 {
		goto aJ
	}
	vj = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[55])))
	vk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if jx == 0 {
		goto dP
	}
	vl = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aR, jw)
	a = m.M
	bD = vl
dQ:
	if bD != 0 {
		goto dR
	}
	fP = 173
	fQ = aR
	goto B
dP:
	vm = m.Env.PyObject_GetAttr(m, aR, jw)
	a = m.M
	bD = vm
	goto dQ
dR:
	jy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	jA = 0
	jB = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	vo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[56])))
	vp = m.Env.PyDict_SetItem(m, vn, vo, bD)
	a = m.M
	if !(jA <= vp) {
		O = r
		P = b
		Q = 173
		R = jA
		S = bD
		goto f
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		goto aT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jD
	if jD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aT:
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[23])))
	aS = Fn6568(m, vr)
	a = m.M
	if aS == 0 {
		goto aU
	}
	vs = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[52])))
	vt = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if jF == 0 {
		goto dS
	}
	vu = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, aS, jE)
	a = m.M
	cp = vu
dT:
	if cp != 0 {
		goto dU
	}
	X = r
	Y = b
	Z = 174
	aa = aS
	goto h
aU:
	h = 1
	g = b
	i = 174
	goto a
dS:
	vv = m.Env.PyObject_GetAttr(m, aS, jE)
	a = m.M
	cp = vv
	goto dT
dU:
	jG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jG {
		goto aV
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jH
	if jH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vx
	cq = Fn6570(m, cp, b+52, -2147483647)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jI {
		goto aW
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jJ
	if jJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aW:
	if cq == 0 {
		goto aU
	}
	jK = 0
	jL = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	vz = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[58])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, cq)
	a = m.M
	if !(jK <= vA) {
		O = r
		P = b
		Q = 174
		R = jK
		S = cq
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jM {
		goto aX
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jN
	if jN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	c9 = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[59])))
	vC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[38])))
	vD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	vE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[60])))
	bE = Fn6573(m, c9+732928, vB, vC, vD, vE)
	a = m.M
	if bE == 0 {
		h = 1
		g = b
		i = 177
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	jO = 0
	jP = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	vH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[59])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, bE)
	a = m.M
	if !(jO <= vI) {
		O = r
		P = b
		Q = 177
		R = jO
		S = bE
		goto f
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jQ {
		goto aY
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jR
	if jR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aY:
	da = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[61])))
	vK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[38])))
	vL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	vM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[62])))
	bF = Fn6573(m, da+732944, vJ, vK, vL, vM)
	a = m.M
	if bF == 0 {
		h = 1
		g = b
		i = 184
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	jS = 0
	jT = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	vP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[61])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, bF)
	a = m.M
	if !(jS <= vQ) {
		O = r
		P = b
		Q = 184
		R = jS
		S = bF
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jU {
		goto aZ
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jV
	if jV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aZ:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[23])))
	aT = Fn6568(m, vS)
	a = m.M
	if aT == 0 {
		goto a0
	}
	vT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[52])))
	vU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(vU)+72))
	if jX == 0 {
		goto dV
	}
	vV = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, aT, jW)
	a = m.M
	cr = vV
dW:
	if cr != 0 {
		goto dX
	}
	fP = 197
	fQ = aT
	goto B
a0:
	h = 1
	g = b
	i = 197
	goto a
dV:
	vW = m.Env.PyObject_GetAttr(m, aT, jW)
	a = m.M
	cr = vW
	goto dW
dX:
	jY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jY {
		goto a1
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jZ
	if jZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	aU = Fn6570(m, cr, b+52, -2147483647)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j0 {
		goto a2
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j1
	if j1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a2:
	if aU == 0 {
		goto a0
	}
	vZ = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[64])))
	v0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if j3 == 0 {
		goto dY
	}
	v1 = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, aU, j2)
	a = m.M
	bG = v1
dZ:
	if bG != 0 {
		goto d0
	}
	O = r
	P = b
	Q = 197
	R = 0
	S = aU
	goto f
dY:
	v2 = m.Env.PyObject_GetAttr(m, aU, j2)
	a = m.M
	bG = v2
	goto dZ
d0:
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j4 {
		goto a3
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j5
	if j5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	j6 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	v4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[65])))
	v5 = m.Env.PyDict_SetItem(m, v3, v4, bG)
	a = m.M
	if !(0 <= v5) {
		X = r
		Y = b
		Z = 197
		aa = bG
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j7 {
		goto a4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8
	if j8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a4:
	db = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[66])))
	v7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38])))
	v8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	v9 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[67])))
	bH = Fn6573(m, db+732960, v6, v7, v8, v9)
	a = m.M
	if bH == 0 {
		h = 1
		g = b
		i = 199
		goto a
	}
	wa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	j9 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	wc = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[66])))
	wd = m.Env.PyDict_SetItem(m, wb, wc, bH)
	a = m.M
	if !(0 <= wd) {
		X = r
		Y = b
		Z = 199
		aa = bH
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ka {
		goto a5
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kb
	if kb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a5:
	dc = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[68])))
	wf = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[38])))
	wg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	wh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	bI = Fn6573(m, dc+732976, we, wf, wg, wh)
	a = m.M
	if bI == 0 {
		h = 1
		g = b
		i = 205
		goto a
	}
	wi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	kc = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	wk = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[68])))
	wl = m.Env.PyDict_SetItem(m, wj, wk, bI)
	a = m.M
	if !(0 <= wl) {
		X = r
		Y = b
		Z = 205
		aa = bI
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kd {
		goto a6
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ke
	if ke != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a6:
	bJ = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wm
	wn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wn
	wo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wp
	wq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ws
	cs = Fn6563(m, b+48, 7)
	a = m.M
	if cs == 0 {
		h = 1
		g = b
		i = 232
		goto a
	}
	kf = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	wu = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[77])))
	wv = m.Env.PyDict_SetItem(m, wt, wu, cs)
	a = m.M
	if !(0 <= wv) {
		X = r
		Y = b
		Z = 232
		aa = cs
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kg {
		goto a7
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kh
	if kh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a7:
	ww = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ww
	ai = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wF
	wG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wH
	wI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wI
	ct = Fn6563(m, b+48, 13)
	a = m.M
	if ct == 0 {
		h = 1
		g = b
		i = 234
		goto a
	}
	ki = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	wK = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[90])))
	wL = m.Env.PyDict_SetItem(m, wJ, wK, ct)
	a = m.M
	if !(0 <= wL) {
		X = r
		Y = b
		Z = 234
		aa = ct
		goto h
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kj {
		goto a8
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kk
	if kk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a8:
	dd = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	wN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[38])))
	wO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	wP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[92])))
	V = Fn6573(m, dd+732992, wM, wN, wO, wP)
	a = m.M
	if V == 0 {
		h = 1
		g = b
		i = 238
		goto a
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[93])))
	kl = 0
	km = m.Env.PyObject_CallObject(m, wS, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = km
	eq = 238
	if km == kl {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[77])))
	kn = Fn6568(m, wU)
	a = m.M
	if kn == 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wV = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(wV)+8)) = kn
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[90])))
	ko = Fn6568(m, wX)
	a = m.M
	if ko == 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	wY = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(wY)+12)) = ko
	wZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = wZ + 3526
	kp = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	w1 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[91])))
	w2 = m.Env.PyDict_SetItem(m, w0, w1, V)
	a = m.M
	if w2 < 0 {
		X = r
		Y = b
		Z = eq
		aa = V
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kq {
		goto a9
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kr
	if kr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a9:
	w3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w3
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K == 0 {
		h = 1
		g = b
		i = 246
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ks + 1
d1:
	d = Fn6564(m, K)
	a = m.M
	if d == 0 {
		O = r
		P = b
		Q = 246
		R = K
		S = K
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kt {
		goto ba
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ku
	if ku != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ba:
	e = Fn6565(m, d)
	a = m.M
	if e != 0 {
		goto d2
	}
	kw = 0
d3:
	rs = 246
	rt = K
	ru = kw
	rv = d
	rw = 0
	goto Q
d4:
	if d == K {
		goto d5
	}
	kx = 0
	w6 = m.G1
	w7 = m.Env.PyDict_SetItemString(m, c, w6+76538, K)
	a = m.M
	if w7 < kx {
		qX = K
		qY = kx
		goto bb
	}
d5:
	ky = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ky {
		goto bc
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kz
	if kz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bc:
	al = 268
	u = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if u == 0 {
		C = al
		D = e
		E = d
		F = c
		goto d
	}
	kA = 0
	w8 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[94])))
	w9 = m.Env.PyDict_SetItem(m, u, kB, kB)
	a = m.M
	if kA <= w9 {
		goto d6
	}
	j = al
	k = u
	l = e
	n = d
	o = kA
	p = 0
	q = c
	goto b
d2:
	fh = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[95])))
	w4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[38])))
	w5 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[96])))
	c = Fn6566(m, e, d, kv, kv, w4, w5)
	a = m.M
	if c != 0 {
		goto d4
	}
	kw = e
	goto d3
bb:
	j = 246
	k = qX
	l = e
	n = d
	o = qY
	p = 0
	q = c
	goto b
d6:
	kC = 0
	kD = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[97])))
	xb = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[98])))
	xc = m.Env.PyDict_SetItem(m, u, xa, xb)
	a = m.M
	if !(kC <= xc) {
		j = al
		k = u
		l = e
		n = d
		o = kC
		p = 0
		q = c
		goto b
	}
	kE = 0
	kF = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[99])))
	xe = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[100])))
	xf = m.Env.PyDict_SetItem(m, u, xd, xe)
	a = m.M
	if !(kE <= xf) {
		j = al
		k = u
		l = e
		n = d
		o = kE
		p = 0
		q = c
		goto b
	}
	kG = 0
	kH = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[101])))
	xh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[102])))
	xi = m.Env.PyDict_SetItem(m, u, xg, xh)
	a = m.M
	if !(kG <= xi) {
		j = al
		k = u
		l = e
		n = d
		o = kG
		p = 0
		q = c
		goto b
	}
	kI = 0
	kJ = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[103])))
	xk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[104])))
	xl = m.Env.PyDict_SetItem(m, u, xj, xk)
	a = m.M
	if !(kI <= xl) {
		j = al
		k = u
		l = e
		n = d
		o = kI
		p = 0
		q = c
		goto b
	}
	kK = 0
	kL = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[105])))
	xn = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[106])))
	xo = m.Env.PyDict_SetItem(m, u, xm, xn)
	a = m.M
	if !(kK <= xo) {
		j = al
		k = u
		l = e
		n = d
		o = kK
		p = 0
		q = c
		goto b
	}
	kM = 0
	kN = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[107])))
	xq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[108])))
	xr = m.Env.PyDict_SetItem(m, u, xp, xq)
	a = m.M
	if !(kM <= xr) {
		j = al
		k = u
		l = e
		n = d
		o = kM
		p = 0
		q = c
		goto b
	}
	kO = 0
	kP = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[109])))
	xt = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[110])))
	xu = m.Env.PyDict_SetItem(m, u, xs, xt)
	a = m.M
	if !(kO <= xu) {
		j = al
		k = u
		l = e
		n = d
		o = kO
		p = 0
		q = c
		goto b
	}
	kQ = 0
	kR = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[111])))
	xw = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[112])))
	xx = m.Env.PyDict_SetItem(m, u, xv, xw)
	a = m.M
	if !(kQ <= xx) {
		j = al
		k = u
		l = e
		n = d
		o = kQ
		p = 0
		q = c
		goto b
	}
	kS = 0
	kT = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[113])))
	xz = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[114])))
	xA = m.Env.PyDict_SetItem(m, u, xy, xz)
	a = m.M
	if !(kS <= xA) {
		j = al
		k = u
		l = e
		n = d
		o = kS
		p = 0
		q = c
		goto b
	}
	xB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xC = m.G9
	xD = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[115])))
	if xB != xC {
		goto d7
	}
	xE = m.Env.PyDict_SetItem(m, c, kU, u)
	a = m.M
	kV = xE
d8:
	kW = 0
	if kW <= kV {
		goto d9
	}
	j = 267
	k = u
	l = e
	n = d
	o = kW
	p = 0
	q = c
	goto b
d7:
	xF = m.Env.PyObject_SetItem(m, c, kU, u)
	a = m.M
	kV = xF
	goto d8
d9:
	kX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kX {
		goto bd
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kY
	if kY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bd:
	xG = m.G9
	kZ = *(*int32)(unsafe.Add(a, uint32(xG)))
	if 1073741823 < kZ {
		goto ea
	}
	xH = m.G9
	*(*int32)(unsafe.Add(a, uint32(xH))) = kZ + 1
ea:
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[115])))
	k0 = m.Env.PyObject_GetItem(m, c, xJ)
	a = m.M
	if k0 != 0 {
		de = k0
		goto be
	}
	xK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[115])))
	xM = m.G9
	k1 = Fn6568(m, xL)
	a = m.M
	if k1 != 0 {
		de = k1
		goto be
	}
	re = 280
	rf = e
	rg = d
	rh = xM
	ri = c
	goto R
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de
	k2 = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[116])))
	k3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k3
	bK = m.Env.PyObject_VectorcallMethod(m, xO, b+48, int32(-2147483645), int32(0))
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < k4 {
		goto bf
	}
	xP = m.G9
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = k5
	if k5 != 0 {
		goto bf
	}
	xQ = m.G9
	m.Env.X_Py_Dealloc(m, xQ)
	a = m.M
bf:
	k6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k6 {
		goto bg
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k7
	if k7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bg:
	k8 = 280
	if bK == 0 {
		C = k8
		D = e
		E = d
		F = c
		goto d
	}
	xR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xS = m.G9
	xT = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[117])))
	if xR != xS {
		goto eb
	}
	xU = m.Env.PyDict_SetItem(m, c, k9, bK)
	a = m.M
	la = xU
ec:
	lb = 0
	if lb <= la {
		goto ed
	}
	j = k8
	k = bK
	l = e
	n = d
	o = lb
	p = 0
	q = c
	goto b
eb:
	xV = m.Env.PyObject_SetItem(m, c, k9, bK)
	a = m.M
	la = xV
	goto ec
ed:
	lc = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lc {
		goto bh
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ld
	if ld != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bh:
	le = 282
	fi = 0
	ap = m.Env.PySet_New(m, fi)
	a = m.M
	if ap == fi {
		b3 = le
		b4 = fi
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	lf = 0
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[105])))
	xY = m.Env.PySet_Add(m, ap, xX)
	a = m.M
	if xY < lf {
		eu = lf
		goto u
	}
	lg = 0
	xZ = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[107])))
	x1 = m.Env.PySet_Add(m, ap, x0)
	a = m.M
	if x1 < lg {
		eu = lg
		goto u
	}
	lh = 0
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[113])))
	x4 = m.Env.PySet_Add(m, ap, x3)
	a = m.M
	if x4 < lh {
		eu = lh
		goto u
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = m.G9
	x7 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[118])))
	if x5 != x6 {
		goto ee
	}
	x8 = m.Env.PyDict_SetItem(m, c, li, ap)
	a = m.M
	lj = x8
ef:
	lk = 0
	if lj < lk {
		eu = lk
		goto u
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ll {
		goto bi
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lm
	if lm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bi:
	ln = 284
	df = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[119])))
	yb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[38])))
	yc = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	yd = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[120])))
	aV = Fn6573(m, df+733008, ya, yb, yc, yd)
	a = m.M
	if aV == 0 {
		C = ln
		D = e
		E = d
		F = c
		goto d
	}
	ye = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yg = m.G9
	yh = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[121])))
	if yf != yg {
		goto eg
	}
	yi = m.Env.PyDict_SetItem(m, c, lo, aV)
	a = m.M
	lp = yi
eh:
	lq = 0
	if lq <= lp {
		goto ei
	}
	j = ln
	k = aV
	l = e
	n = d
	o = lq
	p = 0
	q = c
	goto b
u:
	j = le
	k = ap
	l = e
	n = d
	o = eu
	p = 0
	q = c
	goto b
ee:
	x9 = m.Env.PyObject_SetItem(m, c, li, ap)
	a = m.M
	lj = x9
	goto ef
eg:
	yj = m.Env.PyObject_SetItem(m, c, lo, aV)
	a = m.M
	lp = yj
	goto eh
ei:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lr {
		goto bj
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ls
	if ls != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bj:
	fj = 291
	dg = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[122])))
	yl = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	ym = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	yn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[123])))
	cu = Fn6573(m, dg+733024, yk, yl, ym, yn)
	a = m.M
	if cu == 0 {
		C = fj
		D = e
		E = d
		F = c
		goto d
	}
	yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[124])))
	bL = Fn6570(m, yq, b+52, -2147483647)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lu {
		goto bk
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lv
	if lv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bk:
	if bL == 0 {
		b3 = fj
		b4 = lt
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ys = m.G9
	yt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[125])))
	if yr != ys {
		goto ej
	}
	yu = m.Env.PyDict_SetItem(m, c, lw, bL)
	a = m.M
	lx = yu
ek:
	ly = 0
	if ly <= lx {
		goto el
	}
	j = fj
	k = bL
	l = e
	n = d
	o = ly
	p = 0
	q = c
	goto b
ej:
	yv = m.Env.PyObject_SetItem(m, c, lw, bL)
	a = m.M
	lx = yv
	goto ek
el:
	lz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lz {
		goto bl
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lA
	if lA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bl:
	fk = 295
	dh = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[126])))
	yx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[38])))
	yy = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	yz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[127])))
	cv = Fn6573(m, dh+733040, yw, yx, yy, yz)
	a = m.M
	if cv == 0 {
		C = fk
		D = e
		E = d
		F = c
		goto d
	}
	yA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lB
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[124])))
	bM = Fn6570(m, yC, b+52, -2147483647)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lC {
		goto bm
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lD
	if lD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bm:
	if bM == 0 {
		b3 = fk
		b4 = lB
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yE = m.G9
	yF = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[128])))
	if yD != yE {
		goto em
	}
	yG = m.Env.PyDict_SetItem(m, c, lE, bM)
	a = m.M
	lF = yG
en:
	lG = 0
	if lG <= lF {
		goto eo
	}
	j = fk
	k = bM
	l = e
	n = d
	o = lG
	p = 0
	q = c
	goto b
em:
	yH = m.Env.PyObject_SetItem(m, c, lE, bM)
	a = m.M
	lF = yH
	goto en
eo:
	lH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lH {
		goto bn
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lI
	if lI != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bn:
	fl = 299
	di = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[129])))
	yJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[38])))
	yK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	yL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
	cw = Fn6573(m, di+733056, yI, yJ, yK, yL)
	a = m.M
	if cw == 0 {
		C = fl
		D = e
		E = d
		F = c
		goto d
	}
	yM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[124])))
	bN = Fn6570(m, yO, b+52, -2147483647)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lK {
		goto bo
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lL
	if lL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bo:
	if bN == 0 {
		b3 = fl
		b4 = lJ
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yQ = m.G9
	yR = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[131])))
	if yP != yQ {
		goto ep
	}
	yS = m.Env.PyDict_SetItem(m, c, lM, bN)
	a = m.M
	lN = yS
eq:
	lO = 0
	if lO <= lN {
		goto er
	}
	j = fl
	k = bN
	l = e
	n = d
	o = lO
	p = 0
	q = c
	goto b
ep:
	yT = m.Env.PyObject_SetItem(m, c, lM, bN)
	a = m.M
	lN = yT
	goto eq
er:
	lP = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lP {
		goto bp
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lQ
	if lQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bp:
	lR = 303
	dj = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[132])))
	yV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[38])))
	yW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	yX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[133])))
	aW = Fn6573(m, dj+733072, yU, yV, yW, yX)
	a = m.M
	if aW == 0 {
		C = lR
		D = e
		E = d
		F = c
		goto d
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	y1 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[134])))
	if yZ != y0 {
		goto es
	}
	y2 = m.Env.PyDict_SetItem(m, c, lS, aW)
	a = m.M
	lT = y2
et:
	lU = 0
	if lU <= lT {
		goto eu
	}
	j = lR
	k = aW
	l = e
	n = d
	o = lU
	p = 0
	q = c
	goto b
es:
	y3 = m.Env.PyObject_SetItem(m, c, lS, aW)
	a = m.M
	lT = y3
	goto et
eu:
	lV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lV {
		goto bq
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lW
	if lW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bq:
	lX = 311
	dk = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[135])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[38])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[136])))
	az = Fn6573(m, dk+733088, y4, y5, y6, y7)
	a = m.M
	if az == 0 {
		C = lX
		D = e
		E = d
		F = c
		goto d
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	y9 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fm
	lY = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lY + 1
ev:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G9
	zc = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[138])))
	if za != zb {
		goto ew
	}
	zd = m.Env.PyDict_SetItem(m, c, lZ, az)
	a = m.M
	l1 = zd
ex:
	l2 = 0
	if l2 <= l1 {
		goto ey
	}
	j = lX
	k = az
	l = e
	n = d
	o = l2
	p = 0
	q = c
	goto b
ew:
	ze = m.Env.PyObject_SetItem(m, c, lZ, az)
	a = m.M
	l1 = ze
	goto ex
ey:
	l3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < l3 {
		goto br
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = l4
	if l4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
br:
	l5 = 319
	dl = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[139])))
	zg = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[38])))
	zh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	zi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[140])))
	aX = Fn6573(m, dl+733104, zf, zg, zh, zi)
	a = m.M
	if aX == 0 {
		C = l5
		D = e
		E = d
		F = c
		goto d
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G9
	zm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[141])))
	if zk != zl {
		goto ez
	}
	zn = m.Env.PyDict_SetItem(m, c, l6, aX)
	a = m.M
	l7 = zn
eA:
	l8 = 0
	if l8 <= l7 {
		goto eB
	}
	j = l5
	k = aX
	l = e
	n = d
	o = l8
	p = 0
	q = c
	goto b
ez:
	zo = m.Env.PyObject_SetItem(m, c, l6, aX)
	a = m.M
	l7 = zo
	goto eA
eB:
	l9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < l9 {
		goto bs
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ma
	if ma != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bs:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[142])))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[143])))
	zp = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	md = *(*int32)(unsafe.Add(a, uint32(zp)+72))
	if md == 0 {
		goto eC
	}
	zq = m.T0[md].(func(*base.Module, int32, int32) int32)(m, fn, mc)
	a = m.M
	aY = zq
eD:
	me = 327
	if aY == 0 {
		C = me
		D = e
		E = d
		F = c
		goto d
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G9
	zu = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[142])))
	if zs != zt {
		goto eE
	}
	zv = m.Env.PyDict_SetItem(m, c, mf, aY)
	a = m.M
	mg = zv
eF:
	mh = 0
	if mh <= mg {
		goto eG
	}
	j = me
	k = aY
	l = e
	n = d
	o = mh
	p = 0
	q = c
	goto b
eC:
	zr = m.Env.PyObject_GetAttr(m, fn, mc)
	a = m.M
	aY = zr
	goto eD
eE:
	zw = m.Env.PyObject_SetItem(m, c, mf, aY)
	a = m.M
	mg = zw
	goto eF
eG:
	mi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	mk = 329
	dm = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[144])))
	zy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[38])))
	zz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[145])))
	aZ = Fn6573(m, dm+733120, zx, zy, zz, zA)
	a = m.M
	if aZ == 0 {
		C = mk
		D = e
		E = d
		F = c
		goto d
	}
	zB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zD = m.G9
	zE = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[146])))
	if zC != zD {
		goto eH
	}
	zF = m.Env.PyDict_SetItem(m, c, ml, aZ)
	a = m.M
	mm = zF
eI:
	mn = 0
	if mn <= mm {
		goto eJ
	}
	j = mk
	k = aZ
	l = e
	n = d
	o = mn
	p = 0
	q = c
	goto b
eH:
	zG = m.Env.PyObject_SetItem(m, c, ml, aZ)
	a = m.M
	mm = zG
	goto eI
eJ:
	mo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	mq = 335
	dn = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[147])))
	zI = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[38])))
	zJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	zK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[148])))
	a0 = Fn6573(m, dn+733136, zH, zI, zJ, zK)
	a = m.M
	if a0 == 0 {
		C = mq
		D = e
		E = d
		F = c
		goto d
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	zM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zN = m.G9
	zO = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[49])))
	if zM != zN {
		goto eK
	}
	zP = m.Env.PyDict_SetItem(m, c, mr, a0)
	a = m.M
	ms = zP
eL:
	mt = 0
	if mt <= ms {
		goto eM
	}
	j = mq
	k = a0
	l = e
	n = d
	o = mt
	p = 0
	q = c
	goto b
eK:
	zQ = m.Env.PyObject_SetItem(m, c, mr, a0)
	a = m.M
	ms = zQ
	goto eL
eM:
	mu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mu {
		goto bv
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mv
	if mv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	mw = 347
	do = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[149])))
	zS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[38])))
	zT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	zU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[150])))
	a1 = Fn6573(m, do+733152, zR, zS, zT, zU)
	a = m.M
	if a1 == 0 {
		C = mw
		D = e
		E = d
		F = c
		goto d
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zX = m.G9
	zY = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[151])))
	if zW != zX {
		goto eN
	}
	zZ = m.Env.PyDict_SetItem(m, c, mx, a1)
	a = m.M
	my = zZ
eO:
	mz = 0
	if mz <= my {
		goto eP
	}
	j = mw
	k = a1
	l = e
	n = d
	o = mz
	p = 0
	q = c
	goto b
eN:
	z0 = m.Env.PyObject_SetItem(m, c, mx, a1)
	a = m.M
	my = z0
	goto eO
eP:
	mA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mA {
		goto bw
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mB
	if mB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	mC = 351
	dp = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[152])))
	z2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[38])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[153])))
	a2 = Fn6573(m, dp+733168, z1, z2, z3, z4)
	a = m.M
	if a2 == 0 {
		C = mC
		D = e
		E = d
		F = c
		goto d
	}
	z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z7 = m.G9
	z8 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[154])))
	if z6 != z7 {
		goto eQ
	}
	z9 = m.Env.PyDict_SetItem(m, c, mD, a2)
	a = m.M
	mE = z9
eR:
	mF = 0
	if mF <= mE {
		goto eS
	}
	j = mC
	k = a2
	l = e
	n = d
	o = mF
	p = 0
	q = c
	goto b
eQ:
	Aa = m.Env.PyObject_SetItem(m, c, mD, a2)
	a = m.M
	mE = Aa
	goto eR
eS:
	mG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mG {
		goto bx
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mH
	if mH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	mI = 354
	dq = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[155])))
	Ac = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	Ad = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[156])))
	a3 = Fn6573(m, dq+733184, Ab, Ac, Ad, Ae)
	a = m.M
	if a3 == 0 {
		C = mI
		D = e
		E = d
		F = c
		goto d
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ah = m.G9
	Ai = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[157])))
	if Ag != Ah {
		goto eT
	}
	Aj = m.Env.PyDict_SetItem(m, c, mJ, a3)
	a = m.M
	mK = Aj
eU:
	mL = 0
	if mL <= mK {
		goto eV
	}
	j = mI
	k = a3
	l = e
	n = d
	o = mL
	p = 0
	q = c
	goto b
eT:
	Ak = m.Env.PyObject_SetItem(m, c, mJ, a3)
	a = m.M
	mK = Ak
	goto eU
eV:
	mM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mM {
		goto by
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mN
	if mN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
by:
	mO = 368
	dr = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[158])))
	Am = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[38])))
	An = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[159])))
	a4 = Fn6573(m, dr+733200, Al, Am, An, Ao)
	a = m.M
	if a4 == 0 {
		C = mO
		D = e
		E = d
		F = c
		goto d
	}
	Ap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ar = m.G9
	As = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[160])))
	if Aq != Ar {
		goto eW
	}
	At = m.Env.PyDict_SetItem(m, c, mP, a4)
	a = m.M
	mQ = At
eX:
	mR = 0
	if mR <= mQ {
		goto eY
	}
	j = mO
	k = a4
	l = e
	n = d
	o = mR
	p = 0
	q = c
	goto b
eW:
	Au = m.Env.PyObject_SetItem(m, c, mP, a4)
	a = m.M
	mQ = Au
	goto eX
eY:
	mS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mS {
		goto bz
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mT
	if mT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bz:
	mU = 375
	ds = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[161])))
	Aw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[38])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	Ay = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[162])))
	a5 = Fn6573(m, ds+733216, Av, Aw, Ax, Ay)
	a = m.M
	if a5 == 0 {
		C = mU
		D = e
		E = d
		F = c
		goto d
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AB = m.G9
	AC = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[163])))
	if AA != AB {
		goto eZ
	}
	AD = m.Env.PyDict_SetItem(m, c, mV, a5)
	a = m.M
	mW = AD
e0:
	mX = 0
	if mX <= mW {
		goto e1
	}
	j = mU
	k = a5
	l = e
	n = d
	o = mX
	p = 0
	q = c
	goto b
eZ:
	AE = m.Env.PyObject_SetItem(m, c, mV, a5)
	a = m.M
	mW = AE
	goto e0
e1:
	mY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mY {
		goto bA
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mZ
	if mZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bA:
	m0 = 386
	dt = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[164])))
	AG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[38])))
	AH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	AI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[165])))
	aA = Fn6573(m, dt+733232, AF, AG, AH, AI)
	a = m.M
	if aA == 0 {
		C = m0
		D = e
		E = d
		F = c
		goto d
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	AK = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fo
	m1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < m1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = m1 + 1
e2:
	AL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AM = m.G9
	AN = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[167])))
	if AL != AM {
		goto e3
	}
	AO = m.Env.PyDict_SetItem(m, c, m2, aA)
	a = m.M
	m3 = AO
e4:
	m4 = 0
	if m4 <= m3 {
		goto e5
	}
	j = m0
	k = aA
	l = e
	n = d
	o = m4
	p = 0
	q = c
	goto b
e3:
	AP = m.Env.PyObject_SetItem(m, c, m2, aA)
	a = m.M
	m3 = AP
	goto e4
e5:
	m5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < m5 {
		goto bB
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = m6
	if m6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bB:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[167])))
	m7 = m.Env.PyObject_GetItem(m, c, AR)
	a = m.M
	if m7 != 0 {
		bO = m7
		goto bC
	}
	AS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[167])))
	m8 = Fn6568(m, AT)
	a = m.M
	if m8 != 0 {
		bO = m8
		goto bC
	}
	b3 = 389
	b4 = 0
	b5 = e
	b6 = d
	b7 = c
	goto k
bC:
	AU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AV = m.G9
	AW = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[168])))
	if AU != AV {
		goto e6
	}
	AX = m.Env.PyDict_SetItem(m, c, m9, bO)
	a = m.M
	na = AX
e7:
	nb = 0
	if nb <= na {
		goto e8
	}
	j = 389
	k = bO
	l = e
	n = d
	o = nb
	p = 0
	q = c
	goto b
e6:
	AY = m.Env.PyObject_SetItem(m, c, m9, bO)
	a = m.M
	na = AY
	goto e7
e8:
	nc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nc {
		goto bD
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nd
	if nd != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bD:
	ne = 391
	du = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[169])))
	A0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	A1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	A2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[170])))
	a6 = Fn6573(m, du+733248, AZ, A0, A1, A2)
	a = m.M
	if a6 == 0 {
		C = ne
		D = e
		E = d
		F = c
		goto d
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A5 = m.G9
	A6 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[171])))
	if A4 != A5 {
		goto e9
	}
	A7 = m.Env.PyDict_SetItem(m, c, nf, a6)
	a = m.M
	ng = A7
fa:
	nh = 0
	if nh <= ng {
		goto fb
	}
	j = ne
	k = a6
	l = e
	n = d
	o = nh
	p = 0
	q = c
	goto b
e9:
	A8 = m.Env.PyObject_SetItem(m, c, nf, a6)
	a = m.M
	ng = A8
	goto fa
fb:
	ni = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bE:
	nk = 394
	dv = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[172])))
	Ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	Bb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[173])))
	aB = Fn6573(m, dv+733264, A9, Ba, Bb, Bc)
	a = m.M
	if aB == 0 {
		C = nk
		D = e
		E = d
		F = c
		goto d
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Be = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fp
	nl = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nl {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = nl + 1
fc:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bg = m.G9
	Bh = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[174])))
	if Bf != Bg {
		goto fd
	}
	Bi = m.Env.PyDict_SetItem(m, c, nm, aB)
	a = m.M
	nn = Bi
fe:
	no = 0
	if no <= nn {
		goto ff
	}
	j = nk
	k = aB
	l = e
	n = d
	o = no
	p = 0
	q = c
	goto b
fd:
	Bj = m.Env.PyObject_SetItem(m, c, nm, aB)
	a = m.M
	nn = Bj
	goto fe
ff:
	np = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < np {
		goto bF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nq
	if nq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bF:
	nr = 412
	dw = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[175])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[38])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[176])))
	aC = Fn6573(m, dw+733280, Bk, Bl, Bm, Bn)
	a = m.M
	if aC == 0 {
		C = nr
		D = e
		E = d
		F = c
		goto d
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Bp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(aC)+64)) = fq
	ns = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ns {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = ns + 1
fg:
	Bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Br = m.G9
	Bs = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[177])))
	if Bq != Br {
		goto fh
	}
	Bt = m.Env.PyDict_SetItem(m, c, nt, aC)
	a = m.M
	nu = Bt
fi:
	nv = 0
	if nv <= nu {
		goto fj
	}
	j = nr
	k = aC
	l = e
	n = d
	o = nv
	p = 0
	q = c
	goto b
fh:
	Bu = m.Env.PyObject_SetItem(m, c, nt, aC)
	a = m.M
	nu = Bu
	goto fi
fj:
	nw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nw {
		goto bG
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nx
	if nx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bG:
	ny = 420
	dx = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[178])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[38])))
	Bx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	By = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[179])))
	aD = Fn6573(m, dx+733296, Bv, Bw, Bx, By)
	a = m.M
	if aD == 0 {
		C = ny
		D = e
		E = d
		F = c
		goto d
	}
	Bz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	BA = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = fr
	nz = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nz + 1
fk:
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G9
	BD = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[180])))
	if BB != BC {
		goto fl
	}
	BE = m.Env.PyDict_SetItem(m, c, nA, aD)
	a = m.M
	nB = BE
fm:
	nC = 0
	if nC <= nB {
		goto fn
	}
	j = ny
	k = aD
	l = e
	n = d
	o = nC
	p = 0
	q = c
	goto b
fl:
	BF = m.Env.PyObject_SetItem(m, c, nA, aD)
	a = m.M
	nB = BF
	goto fm
fn:
	nD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bH:
	er = 453
	fs = 0
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[25])))
	a7 = Fn6568(m, BH)
	a = m.M
	if a7 == 0 {
		nF = 0
		j = er
		k = nF
		l = e
		n = d
		o = fs
		p = nF
		q = c
		goto b
	}
	BI = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[181])))
	BJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(BJ)+72))
	if nH == 0 {
		goto fo
	}
	BK = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, a7, nG)
	a = m.M
	bP = BK
fp:
	if bP != 0 {
		goto fq
	}
	j = er
	k = a7
	l = e
	n = d
	o = fs
	p = 0
	q = c
	goto b
fo:
	BL = m.Env.PyObject_GetAttr(m, a7, nG)
	a = m.M
	bP = BL
	goto fp
fq:
	nI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nI {
		goto bI
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nJ
	if nJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bI:
	bQ = Fn6575(m, bP)
	a = m.M
	if bQ == 0 {
		j = er
		k = 0
		l = e
		n = d
		o = fs
		p = bP
		q = c
		goto b
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bJ:
	BM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BN = m.G9
	BO = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[182])))
	if BM != BN {
		goto fr
	}
	BP = m.Env.PyDict_SetItem(m, c, nM, bQ)
	a = m.M
	nN = BP
fs:
	nO = 0
	if nO <= nN {
		goto ft
	}
	j = er
	k = bQ
	l = e
	n = d
	o = nO
	p = 0
	q = c
	goto b
fr:
	BQ = m.Env.PyObject_SetItem(m, c, nM, bQ)
	a = m.M
	nN = BQ
	goto fs
ft:
	nP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nP {
		goto bK
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nQ
	if nQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bK:
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[95])))
	bR = Fn6567(m, e, BS, d, c)
	a = m.M
	if bR == 0 {
		b3 = 246
		b4 = 0
		b5 = e
		b6 = d
		b7 = c
		goto k
	}
	BT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	nR = 0
	nS = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	BV = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[95])))
	BW = m.Env.PyDict_SetItem(m, BU, BV, bR)
	a = m.M
	if BW < nR {
		qX = bR
		qY = nR
		goto bb
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nT {
		goto bL
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nU
	if nU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bL:
	nV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nV {
		goto bM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nW
	if nW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	nX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nX {
		goto bN
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nY
	if nY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bN:
	nZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nZ {
		goto bO
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n0
	if n0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	ft = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	BY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[183])))
	BZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[184])))
	B0 = m.Env.PyDict_SetItem(m, BX, BY, BZ)
	a = m.M
	if !(0 <= B0) {
		h = 1
		g = b
		i = 465
		goto a
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[183])))
	cx = Fn6568(m, B2)
	a = m.M
	if cx == 0 {
		h = 1
		g = b
		i = 466
		goto a
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[185])))
	cy = m.Env.PyNumber_Add(m, cx, B4)
	a = m.M
	if cy == 0 {
		fM = 466
		fN = 0
		fO = cx
		goto C
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < n1 {
		goto bP
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = n2
	if n2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bP:
	n3 = 0
	n4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	B6 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[186])))
	B7 = m.Env.PyDict_SetItem(m, B5, B6, cy)
	a = m.M
	if !(n3 <= B7) {
		O = r
		P = b
		Q = 466
		R = n3
		S = cy
		goto f
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < n5 {
		goto bQ
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = n6
	if n6 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bQ:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[23])))
	a8 = Fn6568(m, B9)
	a = m.M
	if a8 == 0 {
		goto bR
	}
	Ca = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[52])))
	Cb = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(Cb)+72))
	if n8 == 0 {
		goto fu
	}
	Cc = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, a8, n7)
	a = m.M
	L = Cc
fv:
	n9 = 0
	if L != 0 {
		goto fw
	}
	ex = 467
	ey = n9
	ez = a8
	goto s
bR:
	h = 1
	g = b
	i = 467
	goto a
fu:
	Cd = m.Env.PyObject_GetAttr(m, a8, n7)
	a = m.M
	L = Cd
	goto fv
fw:
	oa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oa {
		goto bS
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ob
	if ob != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bS:
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[183])))
	cz = Fn6568(m, Cf)
	a = m.M
	if cz == 0 {
		X = r
		Y = b
		Z = 470
		aa = L
		goto h
	}
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[187])))
	cA = m.Env.PyNumber_Add(m, Ch, cz)
	a = m.M
	if cA != 0 {
		goto fx
	}
	qT = 470
	qU = n9
	qV = cz
fy:
	qW = 0
	bo = r
	bp = b
	bq = qT
	br = L
	bs = qW
	bt = qW
	bu = qU
	bv = qV
	goto p
fx:
	oc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oc {
		goto bT
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = od
	if od != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bT:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[188])))
	bS = m.Env.PyNumber_Add(m, cA, Cj)
	a = m.M
	if bS == 0 {
		oe = 0
		cU = r
		cV = b
		cW = 470
		cX = L
		cY = oe
		cZ = oe
		c0 = cA
		goto y
	}
	of = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < of {
		goto bU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = og
	if og != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bU:
	oh = 481
	oi = 0
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[186])))
	cB = Fn6568(m, Cl)
	a = m.M
	if cB == 0 {
		oj = 0
		bo = r
		bp = b
		bq = oh
		br = L
		bs = oj
		bt = oi
		bu = oj
		bv = bS
		goto p
	}
	cC = Fn6569(m, bS, cB)
	a = m.M
	if cC == 0 {
		bo = r
		bp = b
		bq = oh
		br = L
		bs = 0
		bt = oi
		bu = cB
		bv = bS
		goto p
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ok {
		goto bV
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ol
	if ol != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bV:
	om = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < om {
		goto bW
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = on
	if on != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bW:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[189])))
	aq = m.Env.PyNumber_Add(m, cC, Cn)
	a = m.M
	if aq == 0 {
		oo = 0
		bY = 481
		bZ = cC
		b0 = L
		b1 = oo
		b2 = oo
		goto l
	}
	op = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < op {
		goto bX
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = oq
	if oq != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bX:
	Co = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[23])))
	a9 = Fn6568(m, Cp)
	a = m.M
	if a9 != 0 {
		goto fz
	}
	qP = 486
	qQ = L
	qR = aq
fA:
	qS = 0
	cU = r
	cV = b
	cW = qP
	cX = qQ
	cY = qS
	cZ = qS
	c0 = qR
	goto y
fz:
	Cq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[190])))
	Cr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	os = *(*int32)(unsafe.Add(a, uint32(Cr)+72))
	if os == 0 {
		goto fB
	}
	Cs = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a9, or)
	a = m.M
	aE = Cs
fC:
	if aE != 0 {
		goto fD
	}
	ac = 486
	ad = a9
	ae = L
	af = aq
g:
	bY = ac
	bZ = ad
	b0 = ae
	b1 = 0
	b2 = af
	goto l
fB:
	Ct = m.Env.PyObject_GetAttr(m, a9, or)
	a = m.M
	aE = Ct
	goto fC
bY:
	v = 492
	w = s
	x = t
	y = qN
	z = 0
	A = f
	B = qO
	goto c
fD:
	ot = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ot {
		goto bZ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ou
	if ou != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bZ:
	Cu = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[23])))
	ba = Fn6568(m, Cv)
	a = m.M
	if ba == 0 {
		qT = 486
		qU = aq
		qV = aE
		goto fy
	}
	Cw = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[191])))
	Cx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Cx)+72))
	if ow == 0 {
		goto fE
	}
	Cy = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, ba, ov)
	a = m.M
	bT = Cy
fF:
	if bT != 0 {
		goto fG
	}
	ox = 0
	v = 486
	w = ba
	x = L
	y = ox
	z = ox
	A = aq
	B = aE
	goto c
fE:
	Cz = m.Env.PyObject_GetAttr(m, ba, ov)
	a = m.M
	bT = Cz
	goto fF
fG:
	oy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oy {
		goto b0
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = oz
	if oz != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b0:
	dy = Fn6576(m, aE, bT)
	a = m.M
	if dy == 0 {
		bo = r
		bp = b
		bq = 486
		br = L
		bs = 0
		bt = bT
		bu = aq
		bv = aE
		goto p
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < oA {
		goto b1
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oB
	if oB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b1:
	oC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oC {
		goto b2
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oD
	if oD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	cD = Fn6570(m, L, b+52, -2147483646)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oE {
		goto b3
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oF
	if oF != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b3:
	oG = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < oG {
		goto b4
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oH
	if oH != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
b4:
	oI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oI {
		goto b5
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oJ
	if oJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b5:
	if cD == 0 {
		goto bR
	}
	oK = 0
	oL = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[1])))
	CB = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[192])))
	CC = m.Env.PyDict_SetItem(m, CA, CB, cD)
	a = m.M
	if !(oK <= CC) {
		O = r
		P = b
		Q = 467
		R = oK
		S = cD
		goto f
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < oM {
		goto b6
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = oN
	if oN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b6:
	CD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CD
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		h = 1
		g = b
		i = 492
		goto a
	}
	oO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oO {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = oO + 1
fH:
	s = Fn6564(m, N)
	a = m.M
	if s == 0 {
		O = r
		P = b
		Q = 492
		R = N
		S = N
		goto f
	}
	oP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oP {
		goto b7
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oQ
	if oQ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b7:
	t = Fn6565(m, s)
	a = m.M
	if t != 0 {
		goto fI
	}
	oS = 0
fJ:
	q8 = 492
	q9 = s
	ra = oS
	rb = N
	rc = 0
	goto S
fK:
	if s == N {
		goto fL
	}
	oT = 0
	CG = m.G1
	CH = m.Env.PyDict_SetItemString(m, f, CG+76538, N)
	a = m.M
	if CH < oT {
		qN = N
		qO = oT
		goto bY
	}
fL:
	oU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oU {
		goto b8
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oV
	if oV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b8:
	oW = 495
	dz = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[193])))
	CJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[38])))
	CK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	CL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[194])))
	bb = Fn6573(m, dz+733312, CI, CJ, CK, CL)
	a = m.M
	if bb == 0 {
		ac = oW
		ad = s
		ae = t
		af = f
		goto g
	}
	CM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CO = m.G9
	CP = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[195])))
	if CN != CO {
		goto fM
	}
	CQ = m.Env.PyDict_SetItem(m, f, oX, bb)
	a = m.M
	oY = CQ
fN:
	oZ = 0
	if oZ <= oY {
		goto fO
	}
	v = oW
	w = s
	x = t
	y = bb
	z = 0
	A = f
	B = oZ
	goto c
fI:
	fu = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[28])))
	CE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[38])))
	CF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[196])))
	f = Fn6566(m, t, s, oR, oR, CE, CF)
	a = m.M
	if f != 0 {
		goto fK
	}
	oS = t
	goto fJ
fM:
	CR = m.Env.PyObject_SetItem(m, f, oX, bb)
	a = m.M
	oY = CR
	goto fN
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o0 {
		goto b9
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = o1
	if o1 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b9:
	o2 = 504
	dA = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[197])))
	CT = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[38])))
	CU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	CV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[198])))
	bc = Fn6573(m, dA+733328, CS, CT, CU, CV)
	a = m.M
	if bc == 0 {
		ac = o2
		ad = s
		ae = t
		af = f
		goto g
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CY = m.G9
	CZ = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[199])))
	if CX != CY {
		goto fP
	}
	C0 = m.Env.PyDict_SetItem(m, f, o3, bc)
	a = m.M
	o4 = C0
fQ:
	o5 = 0
	if o5 <= o4 {
		goto fR
	}
	v = o2
	w = s
	x = t
	y = bc
	z = 0
	A = f
	B = o5
	goto c
fP:
	C1 = m.Env.PyObject_SetItem(m, f, o3, bc)
	a = m.M
	o4 = C1
	goto fQ
fR:
	o6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < o6 {
		goto ca
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = o7
	if o7 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ca:
	o8 = 513
	dB = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[200])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[38])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[201])))
	aF = Fn6573(m, dB+733344, C2, C3, C4, C5)
	a = m.M
	if aF == 0 {
		ac = o8
		ad = s
		ae = t
		af = f
		goto g
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	C7 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = fv
	o9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < o9 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = o9 + 1
fS:
	C8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C9 = m.G9
	Da = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[121])))
	if C8 != C9 {
		goto fT
	}
	Db = m.Env.PyDict_SetItem(m, f, pa, aF)
	a = m.M
	pb = Db
fU:
	pc = 0
	if pc <= pb {
		goto fV
	}
	v = o8
	w = s
	x = t
	y = aF
	z = 0
	A = f
	B = pc
	goto c
fT:
	Dc = m.Env.PyObject_SetItem(m, f, pa, aF)
	a = m.M
	pb = Dc
	goto fU
fV:
	pd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pd {
		goto cb
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pe
	if pe != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cb:
	pf = 517
	dC = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[202])))
	De = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[38])))
	Df = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[203])))
	bd = Fn6573(m, dC+733360, Dd, De, Df, Dg)
	a = m.M
	if bd == 0 {
		ac = pf
		ad = s
		ae = t
		af = f
		goto g
	}
	Dh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dj = m.G9
	Dk = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[204])))
	if Di != Dj {
		goto fW
	}
	Dl = m.Env.PyDict_SetItem(m, f, pg, bd)
	a = m.M
	ph = Dl
fX:
	pi = 0
	if pi <= ph {
		goto fY
	}
	v = pf
	w = s
	x = t
	y = bd
	z = 0
	A = f
	B = pi
	goto c
fW:
	Dm = m.Env.PyObject_SetItem(m, f, pg, bd)
	a = m.M
	ph = Dm
	goto fX
fY:
	pj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pj {
		goto cc
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pk
	if pk != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cc:
	pl = 523
	dD = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[205])))
	Do = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[38])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	Dq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[206])))
	be = Fn6573(m, dD+733376, Dn, Do, Dp, Dq)
	a = m.M
	if be == 0 {
		ac = pl
		ad = s
		ae = t
		af = f
		goto g
	}
	Dr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dt = m.G9
	Du = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[134])))
	if Ds != Dt {
		goto fZ
	}
	Dv = m.Env.PyDict_SetItem(m, f, pm, be)
	a = m.M
	pn = Dv
f0:
	po = 0
	if po <= pn {
		goto f1
	}
	v = pl
	w = s
	x = t
	y = be
	z = 0
	A = f
	B = po
	goto c
fZ:
	Dw = m.Env.PyObject_SetItem(m, f, pm, be)
	a = m.M
	pn = Dw
	goto f0
f1:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto cd
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cd:
	pr = 532
	dE = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[207])))
	Dy = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[38])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	DA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[208])))
	aG = Fn6573(m, dE+733392, Dx, Dy, Dz, DA)
	a = m.M
	if aG == 0 {
		ac = pr
		ad = s
		ae = t
		af = f
		goto g
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	DC = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = fw
	ps = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ps {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = ps + 1
f2:
	DD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DE = m.G9
	DF = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[167])))
	if DD != DE {
		goto f3
	}
	DG = m.Env.PyDict_SetItem(m, f, pt, aG)
	a = m.M
	pu = DG
f4:
	pv = 0
	if pv <= pu {
		goto f5
	}
	v = pr
	w = s
	x = t
	y = aG
	z = 0
	A = f
	B = pv
	goto c
f3:
	DH = m.Env.PyObject_SetItem(m, f, pt, aG)
	a = m.M
	pu = DH
	goto f4
f5:
	pw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pw {
		goto ce
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = px
	if px != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ce:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[167])))
	py = m.Env.PyObject_GetItem(m, f, DJ)
	a = m.M
	if py != 0 {
		bU = py
		goto cf
	}
	DK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[167])))
	pz = Fn6568(m, DL)
	a = m.M
	if pz != 0 {
		bU = pz
		goto cf
	}
	ac = 543
	ad = s
	ae = t
	af = f
	goto g
cf:
	DM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DN = m.G9
	DO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[168])))
	if DM != DN {
		goto f6
	}
	DP = m.Env.PyDict_SetItem(m, f, pA, bU)
	a = m.M
	pB = DP
f7:
	pC = 0
	if pC <= pB {
		goto f8
	}
	v = 543
	w = s
	x = t
	y = bU
	z = 0
	A = f
	B = pC
	goto c
f6:
	DQ = m.Env.PyObject_SetItem(m, f, pA, bU)
	a = m.M
	pB = DQ
	goto f7
f8:
	pD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pD {
		goto cg
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pE
	if pE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cg:
	pF = 545
	dF = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[210])))
	DS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[38])))
	DT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[211])))
	bf = Fn6573(m, dF+733408, DR, DS, DT, DU)
	a = m.M
	if bf == 0 {
		ac = pF
		ad = s
		ae = t
		af = f
		goto g
	}
	DV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DX = m.G9
	DY = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[171])))
	if DW != DX {
		goto f9
	}
	DZ = m.Env.PyDict_SetItem(m, f, pG, bf)
	a = m.M
	pH = DZ
ga:
	pI = 0
	if pI <= pH {
		goto gb
	}
	v = pF
	w = s
	x = t
	y = bf
	z = 0
	A = f
	B = pI
	goto c
f9:
	D0 = m.Env.PyObject_SetItem(m, f, pG, bf)
	a = m.M
	pH = D0
	goto ga
gb:
	pJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pJ {
		goto ch
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pK
	if pK != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	pL = 552
	dG = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[212])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[38])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[213])))
	aH = Fn6573(m, dG+733424, D1, D2, D3, D4)
	a = m.M
	if aH == 0 {
		ac = pL
		ad = s
		ae = t
		af = f
		goto g
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	D6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = fx
	pM = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < pM {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = pM + 1
gc:
	D7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D8 = m.G9
	D9 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[177])))
	if D7 != D8 {
		goto gd
	}
	Ea = m.Env.PyDict_SetItem(m, f, pN, aH)
	a = m.M
	pO = Ea
ge:
	pP = 0
	if pP <= pO {
		goto gf
	}
	v = pL
	w = s
	x = t
	y = aH
	z = 0
	A = f
	B = pP
	goto c
gd:
	Eb = m.Env.PyObject_SetItem(m, f, pN, aH)
	a = m.M
	pO = Eb
	goto ge
gf:
	pQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pQ {
		goto ci
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pR
	if pR != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ci:
	pS = 565
	dH = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[214])))
	Ed = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[38])))
	Ee = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[215])))
	bg = Fn6573(m, dH+733440, Ec, Ed, Ee, Ef)
	a = m.M
	if bg == 0 {
		ac = pS
		ad = s
		ae = t
		af = f
		goto g
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ei = m.G9
	Ej = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[216])))
	if Eh != Ei {
		goto gg
	}
	Ek = m.Env.PyDict_SetItem(m, f, pT, bg)
	a = m.M
	pU = Ek
gh:
	pV = 0
	if pV <= pU {
		goto gi
	}
	v = pS
	w = s
	x = t
	y = bg
	z = 0
	A = f
	B = pV
	goto c
gg:
	El = m.Env.PyObject_SetItem(m, f, pT, bg)
	a = m.M
	pU = El
	goto gh
gi:
	pW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pW {
		goto cj
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pX
	if pX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cj:
	es = 579
	dI = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[217])))
	En = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[38])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[218])))
	ab = Fn6573(m, dI+733456, Em, En, Eo, Ep)
	a = m.M
	if ab == 0 {
		ac = es
		ad = s
		ae = t
		af = f
		goto g
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	fy = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[219])))
	pY = m.Env.PyObject_CallObject(m, Es, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = pY
	if pY == 0 {
		v = es
		w = s
		x = t
		y = ab
		z = 0
		A = f
		B = fy
		goto c
	}
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[192])))
	pZ = Fn6568(m, Eu)
	a = m.M
	if pZ == 0 {
		v = es
		w = s
		x = t
		y = ab
		z = 0
		A = f
		B = fy
		goto c
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Ev)+8)) = pZ
	Ew = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Ew + 3527
	Ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ey = m.G9
	Ez = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[220])))
	if Ex != Ey {
		goto gj
	}
	EA = m.Env.PyDict_SetItem(m, f, p0, ab)
	a = m.M
	p1 = EA
gk:
	p2 = 0
	if p2 <= p1 {
		goto gl
	}
	v = es
	w = s
	x = t
	y = ab
	z = 0
	A = f
	B = p2
	goto c
gj:
	EB = m.Env.PyObject_SetItem(m, f, p0, ab)
	a = m.M
	p1 = EB
	goto gk
gl:
	p3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p3 {
		goto ck
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p4
	if p4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ck:
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[28])))
	bV = Fn6567(m, t, ED, s, f)
	a = m.M
	if bV == 0 {
		bY = 492
		bZ = s
		b0 = t
		b1 = 0
		b2 = f
		goto l
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	p5 = 0
	p6 = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[1])))
	EG = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[28])))
	EH = m.Env.PyDict_SetItem(m, EF, EG, bV)
	a = m.M
	if EH < p5 {
		qN = bV
		qO = p5
		goto bY
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < p7 {
		goto cl
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = p8
	if p8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cl:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p9 {
		goto cm
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qa
	if qa != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cm:
	qb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qb {
		goto cn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qc
	if qc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cn:
	qd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qd {
		goto co
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qe
	if qe != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
co:
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[28])))
	cE = Fn6568(m, EJ)
	a = m.M
	if cE == 0 {
		h = 1
		g = b
		i = 640
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	qf = 640
	fz = 0
	I = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if I == fz {
		ar = qf
		as = cE
		at = fz
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qg {
		goto cp
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qh
	if qh != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cp:
	qi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qi {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qi + 1
gm:
	J = Fn6564(m, I)
	a = m.M
	if J == 0 {
		fA = 0
		v = qf
		w = I
		x = I
		y = fz
		z = fA
		A = fA
		B = fA
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qj {
		goto cq
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qk
	if qk != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cq:
	W = Fn6565(m, J)
	a = m.M
	if W == 0 {
		qP = 640
		qQ = I
		qR = J
		goto fA
	}
	et = 640
	fB = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[29])))
	EK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[38])))
	EL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[221])))
	G = Fn6566(m, W, J, ql, ql, EK, EL)
	a = m.M
	if G == 0 {
		ac = et
		ad = W
		ae = I
		af = J
		goto g
	}
	if J == I {
		goto gn
	}
	qm = 0
	EM = m.G1
	EN = m.Env.PyDict_SetItemString(m, G, EM+76538, I)
	a = m.M
	if !(qm <= EN) {
		v = et
		w = W
		x = I
		y = G
		z = 0
		A = J
		B = qm
		goto c
	}
gn:
	qn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qn {
		goto cr
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qo
	if qo != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cr:
	dJ = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[222])))
	EP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[38])))
	EQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	ER = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[223])))
	bh = Fn6573(m, dJ+733472, EO, EP, EQ, ER)
	a = m.M
	if bh == 0 {
		bY = 647
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	ES = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, uint32(G)+4))
	EU = m.G9
	EV = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[195])))
	if ET != EU {
		goto gp
	}
	EW = m.Env.PyDict_SetItem(m, G, qp, bh)
	a = m.M
	qq = EW
gq:
	qr = 0
	if qr <= qq {
		goto gr
	}
	v = 647
	w = W
	x = bh
	y = G
	z = 0
	A = J
	B = qr
	goto c
gp:
	EX = m.Env.PyObject_SetItem(m, G, qp, bh)
	a = m.M
	qq = EX
	goto gq
gr:
	qs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qs {
		goto cs
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qt
	if qt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cs:
	dK = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[224])))
	EZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[38])))
	E0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	E1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[225])))
	bi = Fn6573(m, dK+733488, EY, EZ, E0, E1)
	a = m.M
	if bi == 0 {
		bY = 650
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	E2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	E4 = m.G9
	E5 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[199])))
	if E3 != E4 {
		goto gs
	}
	E6 = m.Env.PyDict_SetItem(m, G, qu, bi)
	a = m.M
	qv = E6
gt:
	qw = 0
	if qw <= qv {
		goto gu
	}
	v = 650
	w = W
	x = bi
	y = G
	z = 0
	A = J
	B = qw
	goto c
gs:
	E7 = m.Env.PyObject_SetItem(m, G, qu, bi)
	a = m.M
	qv = E7
	goto gt
gu:
	qx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qx {
		goto ct
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qy
	if qy != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ct:
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[29])))
	bW = Fn6567(m, W, E9, J, G)
	a = m.M
	if bW == 0 {
		bY = et
		bZ = W
		b0 = 0
		b1 = G
		b2 = J
		goto l
	}
	Fa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	qz = 0
	qA = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[29])))
	Fd = m.Env.PyDict_SetItem(m, Fb, Fc, bW)
	a = m.M
	if !(qz <= Fd) {
		v = et
		w = W
		x = bW
		y = G
		z = 0
		A = J
		B = qz
		goto c
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qB {
		goto cu
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qC
	if qC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cu:
	qD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qD {
		goto cv
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qE
	if qE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cv:
	qF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qF {
		goto cw
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qG
	if qG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cw:
	qH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qH {
		goto cx
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qI
	if qI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cx:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		goto e
	}
	qJ = 0
	qK = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[1])))
	Ff = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[226])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, cF)
	a = m.M
	if !(qJ <= Fg) {
		cK = 1
		cL = qJ
		cM = cF
		goto m
	}
	qL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qL {
		aI = b
		goto j
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qM
	if qM != 0 {
		aI = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	aI = b
	goto j
az:
	Fo = m.Env.PyUnicode_Format(m, fD, dL)
	a = m.M
	bX = Fo
	goto dz
dA:
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[22])))
	Fr = m.Env.PyDict_SetItem(m, am, Fq, bX)
	a = m.M
	if Fr != 0 {
		cG = 166
		cH = U
		cI = q3
		cJ = bX
		goto o
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < q4 {
		aw = ew
		goto G
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = q5
	if q5 != 0 {
		aw = ew
		goto G
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	aw = ew
	goto G
cC:
	FA = m.Env.PyErr_Occurred(m)
	a = m.M
	if FA != 0 {
		aI = g
		goto j
	}
	FB = m.G1
	FC = m.G3
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	m.Env.PyErr_SetString(m, FD, FB+22899)
	a = m.M
	aI = g
	goto j
cE:
	r3 = 0
	goto cF
}
func Fn10058(m *base.Module, l0 int32) int32 {
	a := m.M
	var Fz, b, FA, k0, FB, FC, FD, k1, k2, g3, iq, k3, k4, k5, k6, k7 int32
	var k8, ir, FE, FF, FG, FH, is, k9, it, la, FI, lb, iu, FJ, lc, FK int32
	var ld, le, lf, lg, lh, li, lj, iv, aU, fx, lk, ll, iw, FL, FM, eu int32
	var g4, dr, FN, FO, lm, ln, FP, lo, lp, ix, fy, FQ, FR, iy, g5, iz int32
	var iA, g6, g7, iB, iC, g8, iD, FS, lq, lr, g9, FT, ha, ls, lt, FU int32
	var lu, lv, iE, hb, lw, lx, ly, iF, iG, lz, lA, lB, lC, lD, iH, FV int32
	var FW, FX, lE, FY, FZ, lF, fz, lG, lH, lI, lJ, F0, F1, lK, F2, F3 int32
	var F4, F5, iI, F6, F7, F8, F9, iJ, Ga, Gb, lL, Gc, Gd, Ge, Gf, Gg int32
	var Gh, r, Gi, Gj, Gk, lM, ev, iK, lN, Gl, Gm, Gn, lO, lP, lQ, Go int32
	var Gp, ds, lR, Gq, lS, ew, lT, Gr, Gs, Gt, lU, lV, lW, lX, lY, Gu int32
	var Gv, dt, lZ, Gw, l1, ex, l2, Gx, Gy, Gz, l3, l4, l5, l6, l7, GA int32
	var GB, du, l8, GC, l9, ey, ma, GD, GE, GF, mb, mc, md, me, mf, GG int32
	var GH, dv, mg, GI, mh, ez, mi, GJ, GK, GL, mj, mk, ml, mm, mn, GM int32
	var GN, dw, mo, GO, mp, eA, mq, GP, GQ, GR, mr, ms, mt, mu, mv, GS int32
	var GT, dx, mw, GU, mx, eB, my, GV, GW, GX, mz, mA, mB, mC, mD, GY int32
	var GZ, dy, mE, G2, mF, eC, mG, G4, Ha, Hb, mH, mI, mJ, mK, mL, Hc int32
	var Hd, dz, mM, He, mN, eD, mO, Hf, Hg, Hh, mP, mQ, mR, mS, mT, Hi int32
	var Hj, dA, mU, Hk, mV, eE, mW, Hl, Hm, Hn, mX, mY, mZ, m0, ac, Ho int32
	var Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, eF, ae, Hy, Hz, HA, HB, HC int32
	var HD, HE, HF, HG, iL, m1, eG, HH, HI, HJ, m2, m3, m4, m5, m6, m7 int32
	var HK, HL, dB, m8, HM, m9, eH, na, HN, HO, HP, nb, nc, nd, ne, nf int32
	var HQ, HR, dC, ng, HS, nh, eI, ni, HT, HU, HV, nj, nk, nl, nm, nn int32
	var HW, HX, dD, no, HY, np, eJ, nq, HZ, H0, H1, nr, ns, nt, nu, nv int32
	var H2, H3, dE, nw, H4, nx, eK, ny, H5, H6, H7, nz, nA, nB, nC, nD int32
	var H8, H9, dF, nE, Ia, nF, eL, nG, Ib, Ic, Id, nH, nI, nJ, nK, Ie int32
	var If, eM, Ig, Ih, fA, nL, eN, nM, nN, nO, nP, hc, nQ, Ii, Ij, Ik int32
	var nR, nS, Il, Im, dG, nT, In, Io, eO, dH, nU, nV, nW, nX, Ip, Iq int32
	var eP, dI, nY, nZ, n0, n1, iM, n2, Ir, Is, eQ, dJ, n3, n4, n5, n6 int32
	var It, Iu, eR, dK, n7, n8, n9, oa, iN, ob, Iv, Iw, eS, dL, oc, od int32
	var oe, of, Ix, Iy, eT, eU, og, oh, oi, oj, hd, ok, Iz, IA, IB, ol int32
	var om, IC, ID, eV, on, af, oo, op, oq, ag, fB, or, os, aV, he, iO int32
	var ot, IE, IF, am, fC, ou, IG, IH, ov, ow, ox, II, IJ, dM, bc, oy int32
	var oz, oA, IK, IL, IM, oB, oC, IN, IO, IP, oD, oE, IQ, IR, IS, oF int32
	var oG, IT, IU, IV, oH, oI, IW, IX, IY, oJ, oK, IZ, I0, I1, hf, fD int32
	var I2, I3, I4, I5, c8, I6, I7, iP, oL, fE, oM, dN, oN, oO, oP, oQ int32
	var I8, I9, Ja, oR, Jb, Jc, oS, oT, oU, oV, Jd, Je, dO, oW, oX, Jf int32
	var oY, oZ, Jg, Jh, Ji, o0, o1, o2, o3, o4, o5, o6, o7, Jj, Jk, eW int32
	var ah, o8, o9, pa, hg, u, hh, pb, pc, pd, R, iQ, pe, Jl, Jm, E int32
	var pf, Jn, Jo, pg, ph, S, pi, dP, pj, Jp, Jq, Jr, pk, pl, Js, Jt int32
	var Ju, pm, pn, Jv, Jw, Jx, po, pp, Jy, Jz, JA, pq, pr, JB, JC, JD int32
	var ps, pt, JE, JF, JG, hi, fF, JH, JI, JJ, JK, cs, JL, JM, iR, pu int32
	var fG, JN, JO, JP, pv, JQ, JR, pw, px, py, pz, pA, JS, JT, dQ, JU int32
	var pB, pC, JV, JW, JX, pD, pE, pF, pG, pH, pI, pJ, pK, JY, JZ, eX int32
	var pL, pM, ai, iS, pN, pO, pP, F, pQ, pR, pS, ad, pT, pU, pV, pW int32
	var J0, s, pX, pY, J1, J2, pZ, p0, iT, cI, p1, p2, J3, J4, J5, hj int32
	var fH, J6, J7, J8, J9, cJ, Ka, fI, Kb, Kc, Kd, p3, Ke, Kf, p4, p5 int32
	var p6, p7, bd, p8, p9, qa, Kg, Kh, Ki, qb, qc, Kj, Kk, Kl, qd, qe int32
	var Km, Kn, Ko, qf, qg, Kp, Kq, Kr, qh, qi, Ks, Kt, Ku, qj, qk, Kv int32
	var Kw, Kx, hk, fJ, Ky, Kz, KA, KB, ct, KC, KD, iU, ql, fK, KE, KF int32
	var KG, qm, KH, KI, qn, qo, qp, qq, hl, bz, qr, qs, KJ, KK, KL, qt int32
	var qu, KM, KN, KO, hm, fL, KP, KQ, KR, KS, cK, KT, fM, KU, KV, KW int32
	var qv, KX, KY, qw, qx, qy, qz, KZ, K0, dR, eY, K1, qA, qB, K2, K3 int32
	var K4, qC, qD, qE, qF, qG, qH, qI, qJ, iV, iW, K5, qK, K6, aj, ay int32
	var qL, fN, qM, K7, K8, K9, qN, qO, La, Lb, Lc, qP, qQ, Ld, Le, Lf int32
	var qR, qS, Lg, Lh, Li, Lj, Lk, Ll, qT, Lm, Ln, qU, qV, qW, qX, qY int32
	var Lo, Lp, Lq, cL, Lr, qZ, Ls, Lt, fO, iX, eZ, q0, q1, q2, q3, Lu int32
	var Lv, Lw, q4, q5, q6, q7, q8, q9, Lx, Ly, e0, an, ra, rb, rc, iY int32
	var e, rd, re, f, iZ, rf, Lz, LA, c, rg, rh, ri, LB, LC, rj, rk int32
	var rl, h, az, rm, fP, rn, LD, LE, LF, ro, rp, LG, LH, LI, rq, rr int32
	var LJ, LK, LL, rs, rt, LM, LN, LO, hn, fQ, LP, LQ, LR, LS, bA, LT int32
	var LU, LV, i0, ru, fR, LW, LX, LY, rv, LZ, L0, rw, rx, ry, rz, ho int32
	var c9, rA, rB, L3, L5, L7, hp, fS, Ma, Mb, Mc, Md, dS, Me, fT, i1 int32
	var Mf, Mg, dT, rC, rD, Mh, Mi, Mj, rE, Mk, Ml, rF, rG, i2, rH, rI int32
	var cM, rJ, rK, rL, Mm, Mn, Mo, hq, fU, Mp, Mq, Mr, Ms, dU, Mt, fV int32
	var i3, Mu, Mv, dV, rM, rN, rO, Mw, Mx, My, rP, Mz, MA, rQ, rR, i4 int32
	var rS, rT, hr, da, rU, rV, MB, MC, MD, hs, fW, ME, MF, MG, MH, dW int32
	var MI, fX, i5, MJ, MK, dX, rW, rX, ML, MM, MN, rY, MO, MP, rZ, r0 int32
	var i6, r1, r2, db, T, r3, r4, MQ, MR, MS, r5, r6, MT, MU, MV, r7 int32
	var r8, MW, MX, MY, r9, sa, MZ, M0, M1, sb, sc, M2, M3, M4, sd, se int32
	var M5, M6, M7, ht, fY, M8, M9, Na, Nb, cu, Nc, Nd, i7, sf, fZ, Ne int32
	var Nf, Ng, sg, Nh, Ni, sh, si, sj, sk, i8, be, sl, sm, Nj, Nk, Nl int32
	var sn, so, Nm, Nn, No, sp, sq, Np, Nq, Nr, sr, ss, Ns, Nt, Nu, st int32
	var su, Nv, Nw, Nx, sv, sw, Ny, Nz, NA, i9, f0, NB, NC, ND, NE, dY int32
	var NF, f1, ja, NG, NH, dZ, sx, sy, NI, NJ, NK, sz, NL, NM, sA, sB int32
	var sC, sD, f2, sE, NN, NO, dc, hu, cv, sF, NP, NQ, NR, NS, aW, sG int32
	var sH, NT, NU, NV, sI, sJ, NW, NX, NY, sK, sL, NZ, N0, N1, sM, sN int32
	var N2, N3, N4, sO, sP, N5, N6, N7, sQ, sR, N8, N9, Oa, hv, f3, Ob int32
	var Oc, Od, Oe, cN, Of, Og, jb, sS, sT, sU, sV, sW, sX, sY, sZ, d0 int32
	var s0, s1, s2, s3, Oh, Oi, Oj, s4, Ok, Ol, s5, s6, s7, s8, f4, jc int32
	var Om, On, dd, cw, s9, Oo, Op, Oq, Or, aX, ta, tb, Os, Ot, Ou, tc int32
	var td, Ov, Ow, Ox, te, tf, Oy, Oz, OA, tg, th, OB, OC, OD, ti, tj int32
	var OE, OF, OG, tk, tl, OH, OI, OJ, hw, f5, OK, OL, OM, ON, cO, OO int32
	var OP, jd, tm, tn, to, tp, tq, tr, ts, tt, d1, tu, tv, tw, tx, OQ int32
	var OR, OS, ty, OT, OU, tz, tA, tB, tC, f6, je, OV, OW, de, cx, tD int32
	var OX, OY, OZ, O0, aA, tE, tF, O1, O2, O3, tG, tH, O4, O5, O6, tI int32
	var tJ, O7, O8, O9, tK, tL, Pa, Pb, Pc, tM, tN, Pd, Pe, Pf, tO, tP int32
	var Pg, Ph, Pi, tQ, tR, Pj, Pk, Pl, hx, f7, Pm, Pn, Po, Pp, cP, Pq int32
	var Pr, jf, tS, tT, tU, tV, tW, tX, tY, tZ, d2, t0, t1, t2, t3, Ps int32
	var Pt, Pu, t4, Pv, Pw, t5, t6, t7, t8, f8, jg, Px, Py, df, bB, t9 int32
	var Pz, PA, PB, PC, jh, PD, PE, PF, PG, aB, ua, ub, PH, PI, PJ, uc int32
	var ud, PK, PL, PM, ue, uf, PN, PO, PP, ug, uh, PQ, PR, PS, ui, uj int32
	var PT, PU, PV, uk, ul, PW, PX, PY, um, un, PZ, P0, P1, hy, f9, P2 int32
	var P3, P4, P5, cQ, P6, P7, ji, uo, up, uq, ur, us, ut, uu, uv, d3 int32
	var uw, ux, uy, uz, P8, P9, Qa, uA, Qb, Qc, uB, uC, uD, uE, bC, jj int32
	var jk, Qd, Qe, Qf, Qg, aY, uF, Qh, Qi, Qj, uG, Qk, Ql, Qm, uH, Qn int32
	var Qo, Qp, uI, Qq, Qr, Qs, uJ, Qt, Qu, Qv, uK, Qw, Qx, Qy, ga, jl int32
	var Qz, QA, QB, QC, bD, QD, QE, jm, uL, uM, uN, uO, uP, uQ, uR, QF int32
	var QG, QH, uS, QI, QJ, uT, uU, uV, uW, QK, QL, dg, jn, cy, uX, QM int32
	var QN, QO, QP, aC, uY, uZ, QQ, QR, QS, u0, u1, QT, QU, QV, u2, u3 int32
	var QW, QX, QY, u4, u5, QZ, Q0, Q1, u6, u7, Q2, Q3, Q4, u8, u9, Q5 int32
	var Q6, Q7, va, vb, Q8, Q9, Ra, hz, gb, Rb, Rc, Rd, Re, cR, Rf, Rg int32
	var jo, vc, vd, ve, vf, vg, vh, vi, vj, d4, vk, vl, vm, vn, vo, Rh int32
	var Ri, Rj, vp, Rk, Rl, vq, vr, vs, vt, e1, jp, Rm, Rn, dh, cz, vu int32
	var Ro, Rp, Rq, Rr, aD, vv, vw, Rs, Rt, Ru, vx, vy, Rv, Rw, Rx, vz int32
	var vA, Ry, Rz, RA, vB, vC, RB, RC, RD, vD, vE, RE, RF, RG, vF, vG int32
	var RH, RI, RJ, vH, vI, RK, RL, RM, hA, gc, RN, RO, RP, RQ, cS, RR int32
	var RS, jq, vJ, vK, vL, vM, vN, vO, vP, vQ, d5, vR, vS, vT, vU, RT int32
	var RU, RV, vV, RW, RX, vW, vX, vY, vZ, RY, RZ, di, R0, v0, v1, v2 int32
	var v3, R1, R2, R3, v4, v5, v6, v7, v8, v9, wa, wb, R4, R5, e2, ak int32
	var wc, wd, we, wf, hB, l, hC, wg, wh, n, e3, e4, e5, e6, gd, wi int32
	var wj, wk, R6, d, wl, wm, wn, wo, wp, wq, wr, R7, R8, ws, wt, wu int32
	var o, aE, wv, ww, ge, wx, R9, Sa, Sb, wy, wz, Sc, Sd, Se, wA, wB int32
	var Sf, Sg, Sh, wC, wD, Si, Sj, Sk, hD, gf, Sl, Sm, Sn, So, bE, Sp int32
	var Sq, Sr, jr, wE, gg, Ss, St, Su, wF, Sv, Sw, wG, wH, wI, wJ, hE int32
	var bF, wK, Sx, Sy, Sz, wL, SA, SB, SC, gh, js, SD, SE, SF, SG, cT int32
	var SH, gi, SI, SJ, SK, wM, SL, SM, wN, wO, wP, wQ, bq, wR, jt, hF int32
	var SN, SO, SP, SQ, aF, wS, SR, SS, ST, wT, SU, SV, SW, wU, SX, SY int32
	var SZ, wV, S0, S1, S2, wW, S3, S4, S5, wX, S6, S7, S8, gj, ju, S9 int32
	var Ta, Tb, Tc, bG, Td, Te, jv, wY, wZ, w0, w1, w2, w3, w4, Tf, Tg int32
	var Th, w5, Ti, Tj, w6, w7, w8, w9, xa, cU, jw, Tk, Tl, Tm, Tn, aZ int32
	var xb, To, Tp, Tq, xc, Tr, Ts, Tt, xd, Tu, Tv, Tw, xe, Tx, Ty, Tz int32
	var xf, TA, TB, TC, xg, TD, TE, TF, gk, jx, TG, TH, TI, TJ, bH, TK int32
	var TL, jy, xh, xi, xj, xk, xl, xm, xn, TM, TN, TO, xo, TP, TQ, xp int32
	var xq, xr, xs, bI, xt, jz, jA, TR, TS, TT, TU, aG, xu, TV, TW, TX int32
	var xv, TY, TZ, T0, xw, T1, T2, T3, xx, T4, T5, T6, xy, T7, T8, T9 int32
	var xz, Ua, Ub, Uc, xA, Ud, Ue, Uf, gl, jB, Ug, Uh, Ui, Uj, bJ, Uk int32
	var Ul, jC, xB, xC, xD, xE, xF, xG, xH, Um, Un, Uo, xI, Up, Uq, xJ int32
	var xK, xL, xM, xN, cA, xO, Ur, Us, Ut, Uu, jD, Uv, Uw, Ux, Uy, aH int32
	var xP, Uz, UA, UB, xQ, UC, UD, UE, xR, UF, UG, UH, xS, UI, UJ, UK int32
	var xT, UL, UM, UN, xU, UO, UP, UQ, xV, UR, US, UT, gm, jE, UU, UV int32
	var UW, UX, bK, UY, UZ, jF, xW, xX, xY, xZ, x0, x1, x2, U0, U1, U2 int32
	var x3, U3, U4, x4, x5, x6, x7, bL, x8, jG, jH, U5, U6, U7, U8, a0 int32
	var x9, U9, Va, Vb, ya, Vc, Vd, Ve, yb, Vf, Vg, Vh, yc, Vi, Vj, Vk int32
	var yd, Vl, Vm, Vn, ye, Vo, Vp, Vq, gn, jI, Vr, Vs, Vt, Vu, bM, Vv int32
	var Vw, jJ, yf, yg, yh, yi, yj, yk, yl, Vx, Vy, Vz, ym, VA, VB, yn int32
	var yo, yp, yq, yr, cV, jK, VC, VD, VE, VF, aI, ys, VG, VH, VI, yt int32
	var VJ, VK, VL, yu, VM, VN, VO, yv, VP, VQ, VR, yw, VS, VT, VU, yx int32
	var VV, VW, VX, yy, VY, VZ, V0, gp, jL, V1, V2, V3, V4, bN, V5, V6 int32
	var jM, yz, yA, yB, yC, yD, yE, yF, V7, V8, V9, yG, Wa, Wb, yH, yI int32
	var yJ, yK, bO, yL, jN, jO, Wc, Wd, We, Wf, aJ, yM, Wg, Wh, Wi, yN int32
	var Wj, Wk, Wl, yO, Wm, Wn, Wo, yP, Wp, Wq, Wr, yQ, Ws, Wt, Wu, yR int32
	var Wv, Ww, Wx, yS, Wy, Wz, WA, gq, jP, WB, WC, WD, WE, bP, WF, WG int32
	var jQ, yT, yU, yV, yW, yX, yY, yZ, WH, WI, WJ, y0, WK, WL, y1, y2 int32
	var y3, y4, WM, WN, dj, y5, WO, y6, y7, y8, y9, WP, WQ, WR, za, zb int32
	var zc, zd, ze, zf, zg, zh, zi, WS, WT, e7, al, zj, zk, zl, zm, p int32
	var zn, zo, q, zp, zq, zr, zs, zt, hG, jR, zu, WU, WV, i, zv, WW int32
	var WX, zw, zx, bQ, hH, zy, WY, WZ, W0, W1, aK, zz, zA, W2, W3, W4 int32
	var zB, zC, W5, W6, W7, zD, zE, W8, W9, Xa, zF, zG, Xb, Xc, Xd, zH int32
	var zI, Xe, Xf, Xg, zJ, zK, Xh, Xi, Xj, gr, zL, Xk, Xl, Xm, Xn, bR int32
	var Xo, Xp, jS, zM, zN, zO, zP, zQ, zR, zS, Xq, Xr, Xs, zT, Xt, Xu int32
	var zU, zV, zW, zX, bS, hI, zY, Xv, Xw, Xx, Xy, aL, zZ, z0, Xz, XA int32
	var XB, z1, z2, XC, XD, XE, z3, z4, XF, XG, XH, z5, z6, XI, XJ, XK int32
	var z7, z8, XL, XM, XN, z9, Aa, XO, XP, XQ, gs, Ab, XR, XS, XT, XU int32
	var bT, XV, XW, jT, Ac, Ad, Ae, Af, Ag, Ah, Ai, XX, XY, XZ, Aj, X0 int32
	var X1, Ak, Al, Am, An, bU, hJ, Ao, X2, X3, X4, X5, aM, Ap, Aq, X6 int32
	var X7, X8, Ar, As, X9, Ya, Yb, At, Au, Yc, Yd, Ye, Av, Aw, Yf, Yg int32
	var Yh, Ax, Ay, Yi, Yj, Yk, Az, AA, Yl, Ym, Yn, gt, AB, Yo, Yp, Yq int32
	var Yr, bV, Ys, Yt, jU, AC, AD, AE, AF, AG, AH, AI, Yu, Yv, Yw, AJ int32
	var Yx, Yy, AK, AL, AM, AN, bW, hK, AO, Yz, YA, YB, YC, ao, AP, AQ int32
	var YD, YE, YF, AR, AS, YG, YH, YI, AT, AU, YJ, YK, YL, AV, AW, YM int32
	var YN, YO, AX, AY, YP, YQ, YR, AZ, A0, YS, YT, YU, A1, A2, YV, YW int32
	var YX, gu, A3, YY, YZ, Y0, Y1, bX, Y2, Y3, jV, A4, A5, A6, A7, A8 int32
	var A9, Ba, Y4, Y5, Y6, Bb, Y7, Y8, Bc, Bd, Be, Bf, br, hL, Bg, Y9 int32
	var Za, Zb, Zc, jW, Zd, Ze, Zf, Zg, ap, Bh, Bi, Zh, Zi, Zj, Bj, Bk int32
	var Zk, Zl, Zm, Bl, Bm, Zn, Zo, Zp, Bn, Bo, Zq, Zr, Zs, Bp, Bq, Zt int32
	var Zu, Zv, Br, Bs, Zw, Zx, Zy, Bt, Bu, Zz, ZA, ZB, gv, Bv, ZC, ZD int32
	var ZE, ZF, bY, ZG, ZH, jX, Bw, Bx, By, Bz, BA, BB, BC, ZI, ZJ, ZK int32
	var BD, ZL, ZM, BE, BF, BG, BH, bZ, hM, BI, ZN, ZO, ZP, ZQ, aq, BJ int32
	var BK, ZR, ZS, ZT, BL, BM, ZU, ZV, ZW, BN, BO, ZX, ZY, ZZ, BP, BQ int32
	var Z0, Z1, Z2, BR, BS, Z3, Z4, Z5, BT, BU, Z6, Z7, Z8, BV, BW, Z9 int32
	var aaa, aab, gw, BX, aac, aad, aae, aaf, b0, aag, aah, jY, BY, BZ, B0, B1 int32
	var B2, B3, B4, aai, aaj, aak, B5, aal, aam, B6, B7, B8, B9, b1, hN, Ca int32
	var aan, aao, aap, aaq, ar, Cb, Cc, aar, aas, aat, Cd, Ce, aau, aav, aaw, Cf int32
	var Cg, aax, aay, aaz, Ch, Ci, aaA, aaB, aaC, Cj, Ck, aaD, aaE, aaF, Cl, Cm int32
	var aaG, aaH, aaI, Cn, Co, aaJ, aaK, aaL, gx, Cp, aaM, aaN, aaO, aaP, b2, aaQ int32
	var aaR, jZ, Cq, Cr, Cs, Ct, Cu, Cv, Cw, aaS, aaT, aaU, Cx, aaV, aaW, Cy int32
	var Cz, CA, CB, aaX, aaY, d6, aaZ, CC, CD, aa0, aa1, aa2, CE, CF, CG, CH int32
	var CI, CJ, CK, CL, CM, aa3, aa4, gy, e8, CN, CO, CP, CQ, aa5, aa6, aa7 int32
	var CR, CS, CT, aa8, aa9, aba, abb, CU, abc, abd, gz, e9, CV, CW, CX, CY int32
	var abe, abf, abg, CZ, C0, U, d7, C1, abh, abi, abj, C2, abk, abl, abm, C3 int32
	var abn, abo, abp, C4, abq, abr, abs, C5, abt, abu, abv, C6, abw, abx, aby, gA int32
	var j0, abz, abA, abB, abC, cW, abD, abE, j1, C7, gB, C8, C9, abF, abG, abH int32
	var Da, Db, bf, Dc, hO, Dd, abI, abJ, abK, De, Df, abL, abM, abN, Dg, Dh int32
	var abO, abP, abQ, hP, gC, abR, abS, abT, abU, dk, abV, gD, Di, Dj, abW, abX int32
	var abY, Dk, Dl, b3, j2, Dm, abZ, ab0, ab1, Dn, ab2, ab3, ab4, gE, j3, ab5 int32
	var ab6, ab7, ab8, dl, ab9, gF, Do, Dp, aca, acb, acc, Dq, Dr, cX, Ds, Dt int32
	var Du, acd, ace, acf, hQ, gG, acg, ach, aci, acj, dm, ack, gH, Dv, Dw, acl int32
	var acm, acn, Dx, Dy, fa, Dz, DA, aco, acp, acq, DB, DC, DD, DE, DF, DG int32
	var DH, DI, fb, fc, fd, cB, cC, DJ, d8, DK, d9, DL, ea, j4, DM, eb int32
	var DN, fe, DO, j5, j6, j7, j8, ff, DP, fg, DQ, fh, fi, fj, DR, DS int32
	var DT, DU, j9, ka, kb, DV, kc, hR, DW, kd, fk, fl, fm, ke, DX, aN int32
	var aO, aP, aQ, aR, aS, aT, DY, kf, kg, hS, hT, hU, hV, DZ, b4, b5 int32
	var b6, b7, b8, b9, ca, D0, kh, ki, kj, kk, kl, dn, D1, do, D2, dp int32
	var km, D3, dq, D4, ec, D5, ed, ee, ef, eg, eh, D6, V, W, X, Y int32
	var Z, aa, ab, kn, ko, kp, kq, kr, ks, kt, ku, D7, D8, D9, cD, cY int32
	var cZ, c0, Ea, Eb, kv, kw, kx, hW, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej int32
	var ei, ky, kz, kA, Ek, El, Em, En, Eo, Ep, Eq, as, at, au, av, aw int32
	var ax, bs, bt, bu, bv, bw, bx, by, cE, cF, cG, cH, Er, a1, a2, a3 int32
	var a4, a5, a6, Es, hX, hY, hZ, h0, h1, h2, h3, h4, Et, kB, kC, kD int32
	var kE, kF, kG, Eu, ej, cb, cc, cd, ce, cf, cg, kH, Ev, Ew, Ex, Ey int32
	var Ez, EA, EB, h5, h6, kI, kJ, kK, EC, ED, EE, EF, EG, gI, gJ, gK int32
	var gL, gM, gN, EH, EI, EJ, EK, EL, EM, h7, bg, bh, a7, a8, a9, ba int32
	var EN, EO, EP, EQ, ER, ES, ET, EU, h8, h9, ia, ib, ic, id, ie, ig int32
	var ek, el, em, EV, EW, EX, EY, kL, EZ, E0, E1, E2, E3, E4, E5, E6 int32
	var bi, bb, bj, bk, bl, bm, bn, bo, bp, E7, E8, gO, v, w, t, x int32
	var y, z, A, B, C, D, E9, Fa, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, Fb, Fc, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, G, H, I, J, K, L, N, O int32
	var P, Q, Fd, Fe, gP, gQ, gR, gS, gT, gU, gV, en, gW, Ff, Fg, ih int32
	var ii, ij, ik, il, im, in, io, Fh, Fi, gX, gY, gZ, g0, eo, g1, g2 int32
	var Fj, Fk, c1, c2, c3, c4, c5, c6, Fl, Fm, ep, eq, er, es, et, Fn int32
	var Fo, Fp, Fq, Fr, acr, acs, act, kV, kW, Fs, Ft, j, g, k, acu, Fu int32
	var acv, acw, kX, Fv, ip, acx, Fw, Fx, acy, acz, acA, acB, c7, acC, acD, Fy int32
	var kY, kZ int32
	var acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FI, I6, Jf, JL, JU, Ka, KC, KT, K1, Lr, LT, LU, Me, Mt, MI, Nc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NF, Of, OO, Pq, P6, QD, Rf, RR, R0, Sp, Sq, SH, Td, TK, Uk, UY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vv, V5, WF, WO, Xo, XV, Ys, Y2, ZG, aag, aaQ, aaZ, abD, abV, ab9, ack
	Fz = m.G0
	b = Fz - 256
	m.G0 = b
	FA = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[227])))
	if k0 == 0 {
		goto eC
	}
	if k0 != l0 {
		goto eD
	}
	kY = 0
	kZ = b
aQ:
	m.G0 = kZ + 256
	return kY
eC:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k1 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k1 + 1
eE:
	k2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[227]))) = l0
	g3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[228]))) = g3
	iq = 0
	if g3 != 0 {
		goto eF
	}
	j = iq
	g = b
	k = 1
a:
	acu = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[227])))
	if Fu == 0 {
		goto eG
	}
	acv = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[228])))
	if j^1|base.B2i32(acw == 0) != 0 {
		ip = Fu
		goto eH
	}
	kX = m.G1
	Fn10076(m, kX+46588, k, kX+4010)
	a = m.M
	Fv = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[227])))
	if Fv == 0 {
		c7 = g
		goto s
	}
	ip = Fv
eH:
	acx = m.G1
	*(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[227]))) = 0
	Fw = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Fw {
		c7 = g
		goto s
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Fx
	if Fx != 0 {
		c7 = g
		goto s
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	c7 = g
s:
	acC = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(acC)+uint32(_consts[227])))
	if acD != 0 {
		goto eI
	}
	Fy = -1
eJ:
	kY = Fy
	kZ = c7
	goto aQ
eD:
	FB = m.G1
	FC = m.G6
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	m.Env.PyErr_SetString(m, FD, FB+92327)
	a = m.M
	kY = -1
	kZ = b
	goto aQ
eF:
	k3 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < k3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = k3 + 1
eK:
	k4 = m.G1
	k5 = m.Env.PyImport_AddModuleRef(m, k4+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[229]))) = k5
	if k5 == 0 {
		j = iq
		g = b
		k = 1
		goto a
	}
	k6 = m.G1
	k7 = m.Env.PyImport_AddModuleRef(m, k6+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[230]))) = k7
	if k7 == 0 {
		j = iq
		g = b
		k = 1
		goto a
	}
	k8 = 0
	ir = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[227])))
	FF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[229])))
	FG = m.Env.PyObject_SetAttrString(m, FE, ir+76223, FF)
	a = m.M
	if !(k8 <= FG) {
		j = k8
		g = b
		k = 1
		goto a
	}
	FH = m.G7
	is = *(*int32)(unsafe.Add(a, uint32(FH)))
	if is&-65536 == 51314688 {
		goto eL
	}
	k9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(is) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(is)>>(uint(k9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	it = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = it + 46593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = it + 49329
	la = b + 48
	FI = m.Env.PyOS_snprintf(m, la, int32(200), it+66380, b+k9)
	a = m.M
	lb = 1
	iu = 0
	FJ = m.Env.PyErr_WarnEx(m, iu, la, lb)
	a = m.M
	if FJ < iu {
		j = iu
		g = b
		k = lb
		goto a
	}
eL:
	lc = 0
	FK = m.G1
	ld = m.Env.PyTuple_New(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[231]))) = ld
	if ld == 0 {
		j = lc
		g = b
		k = 1
		goto a
	}
	le = 0
	lf = m.G1
	lg = m.Env.PyBytes_FromStringAndSize(m, lf+95378, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[232]))) = lg
	if lg == 0 {
		j = le
		g = b
		k = 1
		goto a
	}
	lh = 0
	li = m.G1
	lj = m.Env.PyUnicode_FromStringAndSize(m, li+95378, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[233]))) = lj
	if lj == 0 {
		j = lh
		g = b
		k = 1
		goto a
	}
	iv = 0
	aU = m.Env.PyBytes_FromStringAndSize(m, iv, int32(6469))
	a = m.M
	if aU == iv {
		j = iv
		g = b
		k = 1
		goto a
	}
	fx = aU + 16
	lk = 0
	ll = lk
	iw = lk
eM:
	FL = m.G1
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(FL+553408+iw))))
	eu = ll
	g4 = FM | 65280
	dr = iw + 1
eN:
	if g4&1 == 0 {
		goto eO
	}
	FN = m.G1
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(FN+553408+dr))))
	*(*uint8)(unsafe.Add(a, uint32(fx+eu))) = uint8(FO)
	lm = 1
	g6 = eu + lm
	g7 = dr + lm
eP:
	if 6469 <= uint32(g6) {
		goto eQ
	}
	if g4&512 == 0 {
		ll = g6
		iw = g7
		goto eM
	}
	eu = g6
	g4 = int32(uint32(g4) >> 1)
	dr = g7
	goto eN
eQ:
	if g7 != 3074 {
		goto eR
	}
	iB = 0
	iC = iB
	g8 = iB
	iD = iB
eS:
	FS = m.G1
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(FS+552400+g8))))
	lr = 0
	g9 = m.Env.PyUnicode_DecodeUTF8(m, fx+iC, lq, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	if g9 == lr {
		ha = g9
		goto aR
	}
	if uint32(iD) < 22 {
		ha = g9
		goto aR
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ha = FT
aR:
	if ha != 0 {
		goto eT
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ls {
		goto ah
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lt
	if lt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	j = 0
	g = b
	k = 1
	goto a
eO:
	ln = dr + 2
	FP = m.G1
	lo = FP + 553408 + dr
	lp = int32(*(*int8)(unsafe.Add(a, uint32(lo))))
	ix = lp & 255
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(lo+1))))
	if lp <= -1 {
		goto eU
	}
	iy = ln
	g5 = fy
	iz = ix
aS:
	iA = g5 + 3
	if iA == 0 {
		goto eV
	}
	base.MemoryCopy(m, fx+eu, fx+(eu-(iz+g5))+-3, iA)
eV:
	g6 = iA + eu
	g7 = iy
	goto eP
eU:
	if !(base.I32_extend8_s(fy) < 0) {
		iy = ln
		g5 = fy & 31
		iz = fy<<2&384 + ix
		goto aS
	}
	FQ = m.G1
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(FQ+553408+dr+2))))
	iy = dr + 3
	g5 = FR
	iz = fy<<7&16256 + ix
	goto aS
eR:
	acr = m.G1
	acs = m.G6
	act = *(*int32)(unsafe.Add(a, uint32(acs)))
	m.Env.PyErr_SetString(m, act, acr+64509)
	a = m.M
	kV = 0
	kW = 1
	Fs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Fs {
		j = kV
		g = b
		k = kW
		goto a
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Ft
	if Ft != 0 {
		j = kV
		g = b
		k = kW
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	j = kV
	g = b
	k = kW
	goto a
eW:
	iE = lu
	hb = -144
eX:
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw+553264+hb+144))))
	ly = m.Env.PyBytes_FromStringAndSize(m, fx+iE, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lw+923364+hb+1304))) = ly
	if ly != 0 {
		goto eY
	}
	iF = 0
	iG = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lz {
		j = iF
		g = b
		k = iG
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lA
	if lA != 0 {
		j = iF
		g = b
		k = iG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	j = iF
	g = b
	k = iG
	goto a
eT:
	FU = m.G1
	*(*int32)(unsafe.Add(a, uint32(FU+923364+g8+304))) = ha
	lu = iC + lq
	lv = iD + 1
	if lv != 214 {
		iC = lu
		g8 = g8 + 4
		iD = lv
		goto eS
	}
	goto eW
eZ:
	lC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lC {
		goto aT
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lD
	if lD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	iH = 304
e0:
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV+923364+iH)))
	FX = m.Env.PyObject_Hash(m, FW)
	a = m.M
	if FX == -1 {
		goto ah
	}
	lE = iH + 4
	if lE != 1304 {
		iH = lE
		goto e0
	}
	FY = m.Env.PyErr_Occurred(m)
	a = m.M
	if FY != 0 {
		goto n
	}
	FZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = FZ
	lF = 1
	fz = m.Env.PyTuple_Pack(m, lF, b)
	a = m.M
	if fz == 0 {
		goto e1
	}
	lG = m.G1
	lH = Fn10059(m, 0, lG+786448, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[234]))) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lI {
		lK = lH
		goto e2
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = lJ
	if lJ != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
e3:
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[234])))
	lK = F1
e2:
	if lK != 0 {
		goto aU
	}
e1:
	F2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F2 == 0 {
		goto aU
	}
	j = 1
	g = b
	k = lF
	goto a
eY:
	lB = hb + 4
	if lB != 0 {
		iE = iE + lx
		hb = lB
		goto eX
	}
	goto eZ
n:
	Fr = 1
	j = Fr
	g = b
	k = Fr
	goto a
aU:
	F3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F3 != 0 {
		goto n
	}
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[235])))
	if F5 == 0 {
		goto e4
	}
	iI = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[227])))
	F7 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[236])))
	F8 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[237])))
	F9 = m.Env.PyObject_SetAttr(m, F6, F7, F8)
	a = m.M
	if F9 < 0 {
		goto n
	}
e4:
	iJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iJ == 0 {
		goto n
	}
	Ga = m.G1
	Gb = m.Env.PyDict_GetItemString(m, iJ, Ga+46593)
	a = m.M
	if Gb != 0 {
		goto e5
	}
	lL = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[227])))
	Gd = m.Env.PyDict_SetItemString(m, iJ, lL+46593, Gc)
	a = m.M
	if Gd < 0 {
		goto n
	}
e5:
	Ge = Fn10060(m)
	a = m.M
	if Ge < 0 {
		goto n
	}
	Gf = Fn10061(m)
	a = m.M
	if Gf < 0 {
		goto n
	}
	Gg = Fn10062(m)
	a = m.M
	if Gg < 0 {
		goto n
	}
	Gh = Fn10063(m)
	a = m.M
	if Gh < 0 {
		goto n
	}
	r = 1
	Gi = Fn10064(m)
	a = m.M
	if !(0 <= Gi) {
		j = r
		g = b
		k = 1
		goto a
	}
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[238])))
	lM = 0
	ev = Fn10065(m, Gk, lM, lM)
	a = m.M
	if ev == 0 {
		j = r
		g = b
		k = 34
		goto a
	}
	iK = 0
	lN = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[228])))
	Gm = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[238])))
	Gn = m.Env.PyDict_SetItem(m, Gl, Gm, ev)
	a = m.M
	if iK <= Gn {
		goto e6
	}
	ek = 34
	el = ev
	em = iK
P:
	EV = ek
	EW = el
	EX = 0
	EY = em
e7:
	kL = 0
	EZ = EV
	E0 = EW
	E1 = EX
	E2 = kL
	E3 = EY
	E4 = kL
	E5 = kL
e8:
	E6 = 0
	bi = EZ
	bb = E0
	bj = E1
	bk = E6
	bl = E2
	bm = E3
	bn = E4
	bo = E6
	bp = E5
k:
	E7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < E7 {
		goto aV
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = E8
	if E8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aV:
	gO = 0
	if bk == gO {
		kM = bi
		kN = gO
		kO = bj
		kP = bl
		kQ = bm
		kR = bn
		kS = bo
		kT = bp
		kU = gO
		goto e9
	}
	v = bi
	w = bj
	t = bk
	x = bl
	y = bm
	z = bn
	A = bo
	B = bp
	C = gO
	D = gO
b:
	E9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E9 {
		goto aW
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Fa
	if Fa != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	kM = v
	kN = D
	kO = w
	kP = x
	kQ = y
	kR = z
	kS = A
	kT = B
	kU = C
e9:
	if kS == 0 {
		fn = r
		fo = b
		fp = kM
		fq = kN
		fr = kO
		fs = kP
		ft = kQ
		fu = kR
		fv = kT
		fw = kU
		goto aa
	}
	ch = r
	ci = b
	cj = kM
	ck = kN
	cl = kO
	cm = kP
	cn = kQ
	co = kR
	cp = kS
	cq = kT
	cr = kU
t:
	Fb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < Fb {
		fn = ch
		fo = ci
		fp = cj
		fq = ck
		fr = cl
		fs = cm
		ft = cn
		fu = co
		fv = cq
		fw = cr
		goto aa
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = Fc
	if Fc != 0 {
		fn = ch
		fo = ci
		fp = cj
		fq = ck
		fr = cl
		fs = cm
		ft = cn
		fu = co
		fv = cq
		fw = cr
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = cm
	ft = cn
	fu = co
	fv = cq
	fw = cr
aa:
	if fs == 0 {
		gP = fn
		gQ = fo
		gR = fp
		gS = fq
		gT = fr
		gU = ft
		gV = fu
		en = fv
		gW = fw
		goto ai
	}
	G = fn
	H = fo
	I = fp
	J = fq
	K = fr
	L = fs
	N = ft
	O = fu
	P = fv
	Q = fw
d:
	Fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Fd {
		gP = G
		gQ = H
		gR = I
		gS = J
		gT = K
		gU = N
		gV = O
		en = P
		gW = Q
		goto ai
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Fe
	if Fe != 0 {
		gP = G
		gQ = H
		gR = I
		gS = J
		gT = K
		gU = N
		gV = O
		en = P
		gW = Q
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	gP = G
	gQ = H
	gR = I
	gS = J
	gT = K
	gU = N
	gV = O
	en = P
	gW = Q
ai:
	if en == 0 {
		goto aj
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < Ff {
		goto aj
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = Fg
	if Fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aj:
	if gV == 0 {
		gX = gP
		gY = gQ
		gZ = gR
		g0 = gS
		eo = gT
		g1 = gU
		g2 = gW
		goto ak
	}
	ih = gP
	ii = gQ
	ij = gR
	ik = gS
	il = gT
	im = gU
	in = gV
	io = gW
fa:
	Fh = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Fh {
		gX = ih
		gY = ii
		gZ = ij
		g0 = ik
		eo = il
		g1 = im
		g2 = io
		goto ak
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = Fi
	if Fi != 0 {
		gX = ih
		gY = ii
		gZ = ij
		g0 = ik
		eo = il
		g1 = im
		g2 = io
		goto ak
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
	gX = ih
	gY = ii
	gZ = ij
	g0 = ik
	eo = il
	g1 = im
	g2 = io
ak:
	if eo == 0 {
		goto al
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Fj {
		goto al
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Fk
	if Fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
al:
	if g2 == 0 {
		ep = gX
		eq = gY
		er = gZ
		es = g0
		et = g1
		goto am
	}
	c1 = gX
	c2 = gY
	c3 = gZ
	c4 = g0
	c5 = g1
	c6 = g2
Q:
	Fl = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Fl {
		ep = c1
		eq = c2
		er = c3
		es = c4
		et = c5
		goto am
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Fm
	if Fm != 0 {
		ep = c1
		eq = c2
		er = c3
		es = c4
		et = c5
		goto am
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	ep = c1
	eq = c2
	er = c3
	es = c4
	et = c5
am:
	if et == 0 {
		goto an
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Fn {
		goto an
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Fo
	if Fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
an:
	if es == 0 {
		j = ep
		g = eq
		k = er
		goto a
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Fp {
		j = ep
		g = eq
		k = er
		goto a
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Fq
	if Fq != 0 {
		j = ep
		g = eq
		k = er
		goto a
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	j = ep
	g = eq
	k = er
	goto a
e6:
	lO = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < lO {
		goto aX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = lP
	if lP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aX:
	lQ = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Go
	Gp = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[240])))
	ds = Fn10065(m, Gp, b+48, 1)
	a = m.M
	if ds == 0 {
		j = 1
		g = b
		k = 35
		goto a
	}
	lR = 35
	Gq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[239])))
	ew = Fn10066(m, ds, lS)
	a = m.M
	if ew == 0 {
		ek = lR
		el = ds
		em = iK
		goto P
	}
	lT = 0
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[228])))
	Gt = m.Env.PyDict_SetItem(m, Gs, lS, ew)
	a = m.M
	if Gt < lT {
		a7 = lR
		a8 = ds
		a9 = ew
		ba = lT
		goto g
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < lU {
		goto aY
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = lV
	if lV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aY:
	lW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lW {
		goto aZ
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lX
	if lX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aZ:
	lY = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[242])))
	dt = Fn10065(m, Gv, b+48, 1)
	a = m.M
	if dt != 0 {
		goto fb
	}
	j = 1
	g = b
	k = 36
	goto a
ab:
	bi = h8
	bb = h9
	bj = ia
	bk = ib
	bl = ic
	bm = id
	bn = ie
	bo = 0
	bp = ig
	goto k
a0:
	EU = 0
	h8 = EO
	h9 = EP
	ia = EQ
	ib = ER
	ic = EU
	id = ES
	ie = ET
	ig = EU
	goto ab
g:
	EN = 0
	EO = a7
	EP = a8
	EQ = EN
	ER = a9
	ES = EN
	ET = ba
	goto a0
fb:
	lZ = 36
	Gw = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[241])))
	ex = Fn10066(m, dt, l1)
	a = m.M
	if ex == 0 {
		bg = lZ
		bh = dt
		goto i
	}
	l2 = 0
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[228])))
	Gz = m.Env.PyDict_SetItem(m, Gy, l1, ex)
	a = m.M
	if Gz < l2 {
		a7 = lZ
		a8 = dt
		a9 = ex
		ba = l2
		goto g
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < l3 {
		goto a1
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = l4
	if l4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
a1:
	l5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < l5 {
		goto a2
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = l6
	if l6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
a2:
	l7 = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GA
	GB = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[244])))
	du = Fn10065(m, GB, b+48, 1)
	a = m.M
	if du != 0 {
		goto fc
	}
	j = 1
	g = b
	k = 37
	goto a
i:
	ek = bg
	el = bh
	em = 0
	goto P
fc:
	l8 = 37
	GC = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[243])))
	ey = Fn10066(m, du, l9)
	a = m.M
	if ey == 0 {
		bg = l8
		bh = du
		goto i
	}
	ma = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[228])))
	GF = m.Env.PyDict_SetItem(m, GE, l9, ey)
	a = m.M
	if GF < ma {
		a7 = l8
		a8 = du
		a9 = ey
		ba = ma
		goto g
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < mb {
		goto a3
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = mc
	if mc != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
a3:
	md = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < md {
		goto a4
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = me
	if me != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a4:
	mf = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GG
	GH = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[246])))
	dv = Fn10065(m, GH, b+48, 1)
	a = m.M
	if dv == 0 {
		j = 1
		g = b
		k = 38
		goto a
	}
	mg = 38
	GI = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[245])))
	ez = Fn10066(m, dv, mh)
	a = m.M
	if ez == 0 {
		bg = mg
		bh = dv
		goto i
	}
	mi = 0
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[228])))
	GL = m.Env.PyDict_SetItem(m, GK, mh, ez)
	a = m.M
	if GL < mi {
		a7 = mg
		a8 = dv
		a9 = ez
		ba = mi
		goto g
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < mj {
		goto a5
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = mk
	if mk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a5:
	ml = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ml {
		goto a6
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mm
	if mm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
a6:
	mn = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	GN = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[248])))
	dw = Fn10065(m, GN, b+48, 1)
	a = m.M
	if dw == 0 {
		j = 1
		g = b
		k = 39
		goto a
	}
	mo = 39
	GO = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[247])))
	eA = Fn10066(m, dw, mp)
	a = m.M
	if eA == 0 {
		bg = mo
		bh = dw
		goto i
	}
	mq = 0
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[228])))
	GR = m.Env.PyDict_SetItem(m, GQ, mp, eA)
	a = m.M
	if GR < mq {
		a7 = mo
		a8 = dw
		a9 = eA
		ba = mq
		goto g
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < mr {
		goto a7
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ms
	if ms != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
a7:
	mt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mt {
		goto a8
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mu
	if mu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
a8:
	mv = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[250])))
	dx = Fn10065(m, GT, b+48, 1)
	a = m.M
	if dx == 0 {
		j = 1
		g = b
		k = 40
		goto a
	}
	mw = 40
	GU = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[249])))
	eB = Fn10066(m, dx, mx)
	a = m.M
	if eB == 0 {
		bg = mw
		bh = dx
		goto i
	}
	my = 0
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[228])))
	GX = m.Env.PyDict_SetItem(m, GW, mx, eB)
	a = m.M
	if GX < my {
		a7 = mw
		a8 = dx
		a9 = eB
		ba = my
		goto g
	}
	mz = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mz {
		goto a9
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = mA
	if mA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
a9:
	mB = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mB {
		goto ba
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mC
	if mC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ba:
	mD = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[252])))
	dy = Fn10065(m, GZ, b+48, 1)
	a = m.M
	if dy == 0 {
		j = 1
		g = b
		k = 41
		goto a
	}
	mE = 41
	G2 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[251])))
	eC = Fn10066(m, dy, mF)
	a = m.M
	if eC == 0 {
		bg = mE
		bh = dy
		goto i
	}
	mG = 0
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[228])))
	Hb = m.Env.PyDict_SetItem(m, Ha, mF, eC)
	a = m.M
	if Hb < mG {
		a7 = mE
		a8 = dy
		a9 = eC
		ba = mG
		goto g
	}
	mH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mH {
		goto bb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mI
	if mI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bb:
	mJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mJ {
		goto bc
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mK
	if mK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bc:
	mL = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[254])))
	dz = Fn10065(m, Hd, b+48, 1)
	a = m.M
	if dz == 0 {
		j = 1
		g = b
		k = 43
		goto a
	}
	mM = 43
	He = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[253])))
	eD = Fn10066(m, dz, mN)
	a = m.M
	if eD == 0 {
		bg = mM
		bh = dz
		goto i
	}
	mO = 0
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[228])))
	Hh = m.Env.PyDict_SetItem(m, Hg, mN, eD)
	a = m.M
	if Hh < mO {
		a7 = mM
		a8 = dz
		a9 = eD
		ba = mO
		goto g
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mP {
		goto bd
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mQ
	if mQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bd:
	mR = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mR {
		goto be
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mS
	if mS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
be:
	mT = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hi
	Hj = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[256])))
	dA = Fn10065(m, Hj, b+48, 1)
	a = m.M
	if dA == 0 {
		j = 1
		g = b
		k = 45
		goto a
	}
	mU = 45
	Hk = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[255])))
	eE = Fn10066(m, dA, mV)
	a = m.M
	if eE == 0 {
		bg = mU
		bh = dA
		goto i
	}
	mW = 0
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[228])))
	Hn = m.Env.PyDict_SetItem(m, Hm, mV, eE)
	a = m.M
	if Hn < mW {
		a7 = mU
		a8 = dA
		a9 = eE
		ba = mW
		goto g
	}
	mX = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mX {
		goto bf
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mY
	if mY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bf:
	mZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mZ {
		goto bg
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = m0
	if m0 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bg:
	ac = m.G1
	acE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = acF
	Ho = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ho
	acG = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = acJ
	Hp = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Hu
	acK = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = acK
	Hv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Hv
	acL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = acL
	Hw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[274])))
	eF = Fn10065(m, Hx, b+48, 25)
	a = m.M
	if eF == 0 {
		j = 1
		g = b
		k = 46
		goto a
	}
	ae = m.G1
	acM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = acN
	Hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hy
	acO = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = acR
	Hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = HE
	acS = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = acS
	HF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = HF
	acT = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = acT
	HG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = HG
	iL = 0
fd:
	m1 = *(*int32)(unsafe.Add(a, uint32(b+48+iL)))
	eG = Fn10066(m, eF, m1)
	a = m.M
	if eG == 0 {
		goto bh
	}
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[228])))
	HJ = m.Env.PyDict_SetItem(m, HI, m1, eG)
	a = m.M
	if HJ < 0 {
		goto bh
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < m2 {
		goto bi
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = m3
	if m3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bi:
	m4 = iL + 4
	if m4 != 100 {
		iL = m4
		goto fd
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < m5 {
		goto bj
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = m6
	if m6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bj:
	m7 = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[276])))
	dB = Fn10065(m, HL, b+48, 1)
	a = m.M
	if dB != 0 {
		goto fe
	}
	j = 1
	g = b
	k = 73
	goto a
bk:
	j = 1
	g = b
	k = 81
	goto a
bl:
	h7 = 0
	bi = EI
	bb = EJ
	bj = EK
	bk = h7
	bl = h7
	bm = EL
	bn = h7
	bo = EM
	bp = h7
	goto k
X:
	EH = 0
	G = r
	H = b
	I = gI
	J = EH
	K = gJ
	L = gK
	N = EH
	O = gL
	P = gM
	Q = gN
	goto d
bm:
	EG = 0
	gI = EC
	gJ = EG
	gK = ED
	gL = EE
	gM = EF
	gN = EG
	goto X
ao:
	EC = kI
	ED = kJ
	EE = 0
	EF = kK
	goto bm
ac:
	kI = h5
	kJ = h6
	kK = 0
	goto ao
bn:
	EV = Ez
	EW = EA
	EX = EB
	EY = 0
	goto e7
bo:
	EI = Ev
	EJ = Ew
	EK = Ex
	EL = 0
	EM = Ey
	goto bl
l:
	kH = 0
	bi = cb
	bb = cc
	bj = cd
	bk = ce
	bl = cf
	bm = kH
	bn = kH
	bo = cg
	bp = kH
	goto k
C:
	h8 = 101
	h9 = aV
	ia = bc
	ib = am
	ic = ag
	id = 0
	ie = dM
	ig = ej
	goto ab
ap:
	Eu = 0
	h8 = kB
	h9 = kC
	ia = kD
	ib = kE
	ic = kF
	id = kG
	ie = Eu
	ig = Eu
	goto ab
ad:
	Et = 0
	v = hX
	w = hY
	t = hZ
	x = h0
	y = Et
	z = h1
	A = h2
	B = h3
	C = h4
	D = Et
	goto b
h:
	Es = 0
	hX = a1
	hY = Es
	hZ = a2
	h0 = a3
	h1 = a4
	h2 = a5
	h3 = a6
	h4 = Es
	goto ad
o:
	Er = 0
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = Er
	a5 = cH
	a6 = Er
	goto h
j:
	hX = bs
	hY = 0
	hZ = bt
	h0 = bu
	h1 = bv
	h2 = bw
	h3 = bx
	h4 = by
	goto ad
e:
	bs = as
	bt = at
	bu = au
	bv = av
	bw = aw
	bx = 0
	by = ax
	goto j
bp:
	Eq = 0
	a1 = Ep
	a2 = ad
	a3 = Eq
	a4 = s
	a5 = F
	a6 = Eq
	goto h
bq:
	Eo = 0
	bi = Ek
	bb = El
	bj = Em
	bk = ad
	bl = Eo
	bm = En
	bn = s
	bo = F
	bp = Eo
	goto k
aq:
	Ek = ky
	El = kz
	Em = 0
	En = kA
	goto bq
D:
	Ek = 160
	El = bd
	Em = ei
	En = 0
	goto bq
br:
	Ej = 0
	ch = r
	ci = b
	cj = Ec
	ck = Ed
	cl = Ee
	cm = Ej
	cn = Ef
	co = Eg
	cp = Eh
	cq = Ej
	cr = Ei
	goto t
ar:
	hW = 0
	Ec = kv
	Ed = kw
	Ee = hW
	Ef = hW
	Eg = hW
	Eh = kx
	Ei = hW
	goto br
bs:
	kv = 184
	kw = Eb
	kx = aj
	goto ar
r:
	Ea = 0
	bi = cY
	bb = cZ
	bj = c0
	bk = h
	bl = c
	bm = Ea
	bn = e
	bo = f
	bp = Ea
	goto k
p:
	a1 = cD
	a2 = h
	a3 = c
	a4 = e
	a5 = f
	a6 = 0
	goto h
bt:
	bs = ho
	bt = h
	bu = c
	bv = e
	bw = f
	bx = c9
	by = D9
	goto j
bu:
	hX = hr
	hY = da
	hZ = h
	h0 = c
	h1 = e
	h2 = f
	h3 = 0
	h4 = D8
	goto ad
as:
	D7 = 0
	v = kn
	w = D7
	t = ko
	x = kp
	y = D7
	z = kq
	A = kr
	B = ks
	C = kt
	D = ku
	goto b
c:
	kn = V
	ko = W
	kp = X
	kq = Y
	kr = Z
	ks = 0
	kt = aa
	ku = ab
	goto as
E:
	D6 = 0
	bi = ef
	bb = eg
	bj = D6
	bk = h
	bl = c
	bm = eh
	bn = e
	bo = f
	bp = D6
	goto k
F:
	bs = i8
	bt = h
	bu = c
	bv = e
	bw = f
	bx = be
	by = ee
	goto j
bv:
	kn = f2
	ko = h
	kp = c
	kq = e
	kr = f
	ks = cv
	kt = dc
	ku = sF
	goto as
G:
	v = f2
	w = 0
	t = h
	x = c
	y = aW
	z = e
	A = f
	B = cv
	C = dc
	D = ed
	goto b
bw:
	D5 = 0
	v = f4
	w = cw
	t = h
	x = c
	y = D5
	z = e
	A = f
	B = D5
	C = s9
	D = dd
	goto b
H:
	v = f4
	w = cw
	t = h
	x = c
	y = aX
	z = e
	A = f
	B = 0
	C = ec
	D = dd
	goto b
bx:
	D4 = 0
	v = f6
	w = D4
	t = h
	x = c
	y = D4
	z = e
	A = f
	B = de
	C = cx
	D = tD
	goto b
u:
	v = f6
	w = 0
	t = h
	x = c
	y = aA
	z = e
	A = f
	B = de
	C = cx
	D = dq
	goto b
at:
	D3 = 0
	v = f8
	w = df
	t = h
	x = c
	y = D3
	z = e
	A = f
	B = D3
	C = km
	D = bB
	goto b
v:
	v = f8
	w = df
	t = h
	x = c
	y = aB
	z = e
	A = f
	B = 0
	C = dp
	D = bB
	goto b
I:
	D2 = 0
	bi = jk
	bb = bC
	bj = aY
	bk = h
	bl = c
	bm = D2
	bn = e
	bo = f
	bp = D2
	goto k
by:
	bi = jn
	bb = dg
	bj = uX
	bk = h
	bl = c
	bm = 0
	bn = e
	bo = f
	bp = cy
	goto k
w:
	bi = jn
	bb = dg
	bj = do
	bk = h
	bl = c
	bm = aC
	bn = e
	bo = f
	bp = cy
	goto k
bz:
	D1 = 0
	v = e1
	w = cz
	t = h
	x = c
	y = D1
	z = e
	A = f
	B = D1
	C = vu
	D = dh
	goto b
x:
	v = e1
	w = cz
	t = h
	x = c
	y = aD
	z = e
	A = f
	B = 0
	C = dn
	D = dh
	goto b
au:
	gI = kh
	gJ = 0
	gK = ki
	gL = kj
	gM = kk
	gN = kl
	goto X
m:
	D0 = 0
	ch = r
	ci = b
	cj = b4
	ck = b5
	cl = D0
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = D0
	cr = ca
	goto t
ae:
	DZ = 0
	b4 = hV
	b5 = DZ
	b6 = l
	b7 = DZ
	b8 = n
	b9 = o
	ca = d
	goto m
af:
	b4 = hS
	b5 = hT
	b6 = l
	b7 = 0
	b8 = n
	b9 = hU
	ca = d
	goto m
Y:
	kg = 0
	v = hF
	w = kg
	t = bq
	x = l
	y = kg
	z = n
	A = o
	B = kg
	C = d
	D = aF
	goto b
bA:
	kf = 0
	v = hF
	w = kf
	t = bq
	x = l
	y = kf
	z = n
	A = o
	B = kf
	C = d
	D = aF
	goto b
f:
	DY = 0
	ch = r
	ci = b
	cj = aN
	ck = aO
	cl = DY
	cm = aP
	cn = DY
	co = aQ
	cp = aR
	cq = aS
	cr = aT
	goto t
av:
	DX = 0
	ch = r
	ci = b
	cj = xa
	ck = ke
	cl = DX
	cm = l
	cn = DX
	co = n
	cp = o
	cq = cU
	cr = d
	goto t
J:
	ke = aZ
	goto av
R:
	kn = fk
	ko = fl
	kp = l
	kq = n
	kr = o
	ks = 0
	kt = d
	ku = fm
	goto as
y:
	kd = 0
	v = jA
	w = kd
	t = bI
	x = l
	y = kd
	z = n
	A = o
	B = kd
	C = d
	D = aG
	goto b
ag:
	DW = 0
	ch = r
	ci = b
	cj = xN
	ck = hR
	cl = DW
	cm = l
	cn = DW
	co = n
	cp = o
	cq = cA
	cr = d
	goto t
z:
	hR = aH
	goto ag
K:
	kc = 0
	v = jH
	w = kc
	t = bL
	x = l
	y = kc
	z = n
	A = o
	B = kc
	C = d
	D = a0
	goto b
aw:
	DV = 0
	ch = r
	ci = b
	cj = yr
	ck = kb
	cl = DV
	cm = l
	cn = DV
	co = n
	cp = o
	cq = cV
	cr = d
	goto t
A:
	kb = aI
	goto aw
B:
	ka = 0
	v = jO
	w = ka
	t = bO
	x = l
	y = ka
	z = n
	A = o
	B = ka
	C = d
	D = aJ
	goto b
bB:
	j9 = 0
	G = r
	H = b
	I = 757
	J = 0
	K = j9
	L = DS
	N = j9
	O = DT
	P = DU
	Q = j9
	goto d
S:
	DR = 0
	G = r
	H = b
	I = fh
	J = fi
	K = DR
	L = q
	N = DR
	O = fj
	P = i
	Q = p
	goto d
bC:
	DQ = 0
	G = r
	H = b
	I = 763
	J = zy
	K = DQ
	L = q
	N = DQ
	O = bQ
	P = i
	Q = p
	goto d
T:
	aN = 763
	aO = fg
	aP = q
	aQ = bQ
	aR = aK
	aS = i
	aT = p
	goto f
bD:
	DP = 0
	G = r
	H = b
	I = 791
	J = bS
	K = DP
	L = q
	N = DP
	O = zY
	P = i
	Q = p
	goto d
U:
	aN = 791
	aO = bS
	aP = q
	aQ = ff
	aR = aL
	aS = i
	aT = p
	goto f
ax:
	j8 = 0
	ch = r
	ci = b
	cj = j5
	ck = j6
	cl = j8
	cm = q
	cn = j8
	co = j8
	cp = j7
	cq = i
	cr = p
	goto t
bE:
	DO = 0
	G = r
	H = b
	I = 818
	J = Ao
	K = DO
	L = q
	N = DO
	O = bU
	P = i
	Q = p
	goto d
V:
	aN = 818
	aO = fe
	aP = q
	aQ = bU
	aR = aM
	aS = i
	aT = p
	goto f
bF:
	DN = 0
	G = r
	H = b
	I = 845
	J = bW
	K = DN
	L = q
	N = DN
	O = AO
	P = i
	Q = p
	goto d
L:
	aN = 845
	aO = bW
	aP = q
	aQ = eb
	aR = ao
	aS = i
	aT = p
	goto f
ay:
	DM = 0
	G = r
	H = b
	I = 878
	J = j4
	K = DM
	L = q
	N = DM
	O = br
	P = i
	Q = p
	goto d
M:
	aN = 878
	aO = ea
	aP = q
	aQ = br
	aR = ap
	aS = i
	aT = p
	goto f
bG:
	DL = 0
	G = r
	H = b
	I = 911
	J = bZ
	K = DL
	L = q
	N = DL
	O = BI
	P = i
	Q = p
	goto d
N:
	aN = 911
	aO = bZ
	aP = q
	aQ = d9
	aR = aq
	aS = i
	aT = p
	goto f
bH:
	DK = 0
	G = r
	H = b
	I = 944
	J = Ca
	K = DK
	L = q
	N = DK
	O = b1
	P = i
	Q = p
	goto d
O:
	aN = 944
	aO = d8
	aP = q
	aQ = b1
	aR = ar
	aS = i
	aT = p
	goto f
q:
	DJ = 0
	c1 = r
	c2 = b
	c3 = cB
	c4 = DJ
	c5 = DJ
	c6 = cC
	goto Q
W:
	EC = fb
	ED = fc
	EE = fd
	EF = 0
	goto bm
bI:
	EO = DE
	EP = DF
	EQ = DG
	ER = DH
	ES = DI
	ET = 0
	goto a0
bh:
	DD = 0
	DE = 46
	DF = eF
	DG = DD
	DH = eG
	DI = DD
	goto bI
fe:
	m8 = 73
	HM = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[275])))
	eH = Fn10066(m, dB, m9)
	a = m.M
	if eH == 0 {
		bg = m8
		bh = dB
		goto i
	}
	na = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[228])))
	HP = m.Env.PyDict_SetItem(m, HO, m9, eH)
	a = m.M
	if HP < na {
		a7 = m8
		a8 = dB
		a9 = eH
		ba = na
		goto g
	}
	nb = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < nb {
		goto bJ
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = nc
	if nc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bJ:
	nd = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nd {
		goto bK
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ne
	if ne != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bK:
	nf = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HQ
	HR = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[278])))
	dC = Fn10065(m, HR, b+48, 1)
	a = m.M
	if dC == 0 {
		j = 1
		g = b
		k = 74
		goto a
	}
	ng = 74
	HS = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[277])))
	eI = Fn10066(m, dC, nh)
	a = m.M
	if eI == 0 {
		bg = ng
		bh = dC
		goto i
	}
	ni = 0
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[228])))
	HV = m.Env.PyDict_SetItem(m, HU, nh, eI)
	a = m.M
	if HV < ni {
		a7 = ng
		a8 = dC
		a9 = eI
		ba = ni
		goto g
	}
	nj = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < nj {
		goto bL
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = nk
	if nk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bL:
	nl = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bM:
	nn = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[280])))
	dD = Fn10065(m, HX, b+48, 1)
	a = m.M
	if dD == 0 {
		j = 1
		g = b
		k = 75
		goto a
	}
	no = 75
	HY = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[279])))
	eJ = Fn10066(m, dD, np)
	a = m.M
	if eJ == 0 {
		bg = no
		bh = dD
		goto i
	}
	nq = 0
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[228])))
	H1 = m.Env.PyDict_SetItem(m, H0, np, eJ)
	a = m.M
	if H1 < nq {
		a7 = no
		a8 = dD
		a9 = eJ
		ba = nq
		goto g
	}
	nr = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nr {
		goto bN
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ns
	if ns != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bN:
	nt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nt {
		goto bO
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nu
	if nu != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bO:
	nv = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H2
	H3 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[282])))
	dE = Fn10065(m, H3, b+48, 1)
	a = m.M
	if dE == 0 {
		j = 1
		g = b
		k = 76
		goto a
	}
	nw = 76
	H4 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[281])))
	eK = Fn10066(m, dE, nx)
	a = m.M
	if eK == 0 {
		bg = nw
		bh = dE
		goto i
	}
	ny = 0
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[228])))
	H7 = m.Env.PyDict_SetItem(m, H6, nx, eK)
	a = m.M
	if H7 < ny {
		a7 = nw
		a8 = dE
		a9 = eK
		ba = ny
		goto g
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nz {
		goto bP
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = nA
	if nA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bP:
	nB = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nB {
		goto bQ
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nC
	if nC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bQ:
	nD = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H8
	H9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[284])))
	dF = Fn10065(m, H9, b+48, 1)
	a = m.M
	if dF == 0 {
		j = 1
		g = b
		k = 77
		goto a
	}
	nE = 77
	Ia = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[283])))
	eL = Fn10066(m, dF, nF)
	a = m.M
	if eL == 0 {
		bg = nE
		bh = dF
		goto i
	}
	nG = 0
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[228])))
	Id = m.Env.PyDict_SetItem(m, Ic, nF, eL)
	a = m.M
	if Id < nG {
		a7 = nE
		a8 = dF
		a9 = eL
		ba = nG
		goto g
	}
	nH = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nH {
		goto bR
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = nI
	if nI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bR:
	nJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nJ {
		goto bS
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nK
	if nK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bS:
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[245])))
	eM = Fn10067(m, If)
	a = m.M
	if eM == 0 {
		goto bk
	}
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[236])))
	fA = Fn10067(m, Ih)
	a = m.M
	if fA == 0 {
		kv = 81
		kw = 0
		kx = eM
		goto ar
	}
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fA
	eN = Fn10068(m, eM, b+52, -2147483647, nL)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < nM {
		goto bT
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = nN
	if nN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bT:
	nO = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < nO {
		goto bU
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = nP
	if nP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bU:
	if eN == 0 {
		goto bk
	}
	hc = 0
	nQ = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[228])))
	Ij = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[285])))
	Ik = m.Env.PyDict_SetItem(m, Ii, Ij, eN)
	a = m.M
	if !(hc <= Ik) {
		ek = 81
		el = eN
		em = hc
		goto P
	}
	nR = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nR {
		goto bV
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = nS
	if nS != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bV:
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[269])))
	dG = Fn10067(m, Im)
	a = m.M
	if dG == 0 {
		j = 1
		g = b
		k = 86
		goto a
	}
	nT = 87
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[286])))
	eO = Fn10067(m, Io)
	a = m.M
	if eO == 0 {
		ek = nT
		el = dG
		em = hc
		goto P
	}
	dH = Fn10069(m, dG, eO)
	a = m.M
	if dH == 0 {
		EI = nT
		EJ = dG
		EK = 0
		EL = hc
		EM = eO
		goto bl
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nU {
		goto bW
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nV
	if nV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bW:
	nW = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nW {
		goto bX
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = nX
	if nX != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bX:
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[270])))
	eP = Fn10067(m, Iq)
	a = m.M
	if eP == 0 {
		h5 = 88
		h6 = dH
		goto ac
	}
	dI = Fn10069(m, dH, eP)
	a = m.M
	if dI != 0 {
		goto ff
	}
	e3 = 88
	e4 = 0
	e5 = dH
	e6 = eP
Z:
	gd = 0
	ch = r
	ci = b
	cj = e3
	ck = e4
	cl = gd
	cm = e5
	cn = gd
	co = gd
	cp = e6
	cq = gd
	cr = gd
	goto t
fg:
	hG = 757
	jR = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[287])))
	WU = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[288])))
	WV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[289])))
	i = Fn10072(m, q, p, zu, zu, WU, WV)
	a = m.M
	if i != 0 {
		goto fh
	}
	kh = hG
	ki = q
	kj = al
	kk = 0
	kl = p
	goto au
bY:
	zt = 0
	ih = r
	ii = b
	ij = zp
	ik = zt
	il = zq
	im = zt
	in = zr
	io = zs
	goto fa
fi:
	if l == ak {
		goto fj
	}
	wr = 0
	R7 = m.G1
	R8 = m.Env.PyDict_SetItemString(m, d, R7+76538, ak)
	a = m.M
	if R8 < wr {
		hS = hB
		hT = wr
		hU = ak
		goto af
	}
fj:
	ws = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ws {
		goto bZ
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wt
	if wt != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bZ:
	wu = 0
	o = m.Env.PyList_New(m, wu)
	a = m.M
	if o != 0 {
		goto fk
	}
	kh = 564
	ki = l
	kj = n
	kk = wu
	kl = d
	goto au
b0:
	wq = 0
	b4 = wl
	b5 = wm
	b6 = wn
	b7 = wq
	b8 = wo
	b9 = wp
	ca = wq
	goto m
fl:
	wi = 0
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[290])))
	R6 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[288])))
	d = Fn10072(m, n, l, wk, wk, R6, wi)
	a = m.M
	if d != 0 {
		goto fi
	}
	wl = hB
	wm = wi
	wn = l
	wo = n
	wp = ak
	goto b0
ff:
	nY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nY {
		goto b1
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nZ
	if nZ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b1:
	n0 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < n0 {
		goto b2
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = n1
	if n1 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b2:
	iM = 0
	n2 = 89
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[271])))
	eQ = Fn10067(m, Is)
	a = m.M
	if eQ == iM {
		Ez = n2
		EA = dI
		EB = iM
		goto bn
	}
	dJ = Fn10069(m, dI, eQ)
	a = m.M
	if dJ == 0 {
		Ev = n2
		Ew = dI
		Ex = iM
		Ey = eQ
		goto bo
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < n3 {
		goto b3
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = n4
	if n4 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
b3:
	n5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < n5 {
		goto b4
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = n6
	if n6 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b4:
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[272])))
	eR = Fn10067(m, Iu)
	a = m.M
	if eR == 0 {
		h5 = 90
		h6 = dJ
		goto ac
	}
	dK = Fn10069(m, dJ, eR)
	a = m.M
	if dK == 0 {
		e3 = 90
		e4 = 0
		e5 = dJ
		e6 = eR
		goto Z
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < n7 {
		goto b5
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = n8
	if n8 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b5:
	n9 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < n9 {
		goto b6
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = oa
	if oa != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
b6:
	iN = 0
	ob = 91
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[291])))
	eS = Fn10067(m, Iw)
	a = m.M
	if eS == iN {
		Ez = ob
		EA = dK
		EB = iN
		goto bn
	}
	dL = Fn10069(m, dK, eS)
	a = m.M
	if dL == 0 {
		Ev = ob
		Ew = dK
		Ex = iN
		Ey = eS
		goto bo
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oc {
		goto b7
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = od
	if od != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
b7:
	oe = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oe {
		goto b8
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = of
	if of != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b8:
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[273])))
	eT = Fn10067(m, Iy)
	a = m.M
	if eT == 0 {
		h5 = 92
		h6 = dL
		goto ac
	}
	eU = Fn10069(m, dL, eT)
	a = m.M
	if eU == 0 {
		e3 = 92
		e4 = 0
		e5 = dL
		e6 = eT
		goto Z
	}
	og = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < og {
		goto b9
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = oh
	if oh != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
b9:
	oi = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < oi {
		goto ca
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = oj
	if oj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ca:
	hd = 0
	ok = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[228])))
	IA = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[292])))
	IB = m.Env.PyDict_SetItem(m, Iz, IA, eU)
	a = m.M
	if !(hd <= IB) {
		ek = 85
		el = eU
		em = hd
		goto P
	}
	ol = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ol {
		goto cb
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = om
	if om != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cb:
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[275])))
	eV = Fn10067(m, ID)
	a = m.M
	if eV == 0 {
		j = 1
		g = b
		k = 96
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	on = 96
	af = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if af == 0 {
		ek = on
		el = eV
		em = hd
		goto P
	}
	oo = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < oo {
		goto cc
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = op
	if op != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cc:
	oq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oq {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = oq + 1
fm:
	ag = Fn10070(m, af)
	a = m.M
	if ag == 0 {
		fB = 0
		bi = on
		bb = af
		bj = fB
		bk = fB
		bl = fB
		bm = hd
		bn = fB
		bo = af
		bp = fB
		goto k
	}
	or = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < or {
		goto cd
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = os
	if os != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cd:
	aV = Fn10071(m, ag)
	a = m.M
	if aV == 0 {
		e3 = 96
		e4 = 0
		e5 = ag
		e6 = af
		goto Z
	}
	he = 96
	iO = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[293])))
	IE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[288])))
	IF = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[294])))
	am = Fn10072(m, aV, ag, ot, ot, IE, IF)
	a = m.M
	if am == 0 {
		fC = 0
		bi = he
		bb = aV
		bj = fC
		bk = fC
		bl = ag
		bm = fC
		bn = fC
		bo = af
		bp = fC
		goto k
	}
	if ag == af {
		goto fn
	}
	ou = 0
	IG = m.G1
	IH = m.Env.PyDict_SetItemString(m, am, IG+76538, af)
	a = m.M
	if IH < ou {
		cb = he
		cc = aV
		cd = ou
		ce = am
		cf = ag
		cg = af
		goto l
	}
fn:
	ov = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ov {
		goto ce
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ow
	if ow != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ce:
	ox = 0
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[239])))
	dM = Fn10067(m, IJ)
	a = m.M
	if dM == 0 {
		kB = 101
		kC = aV
		kD = ox
		kE = am
		kF = ag
		kG = 0
		goto ap
	}
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		oy = 0
		h8 = 101
		h9 = aV
		ia = ox
		ib = am
		ic = ag
		id = oy
		ie = dM
		ig = oy
		goto ab
	}
	oz = 0
	oA = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[295])))
	IL = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[296])))
	IM = m.Env.PyDict_SetItem(m, bc, IK, IL)
	a = m.M
	if IM < oz {
		ej = oz
		goto C
	}
	oB = 0
	oC = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[297])))
	IO = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[298])))
	IP = m.Env.PyDict_SetItem(m, bc, IN, IO)
	a = m.M
	if IP < oB {
		ej = oB
		goto C
	}
	oD = 0
	oE = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[299])))
	IR = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[298])))
	IS = m.Env.PyDict_SetItem(m, bc, IQ, IR)
	a = m.M
	if IS < oD {
		ej = oD
		goto C
	}
	oF = 0
	oG = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[300])))
	IU = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[283])))
	IV = m.Env.PyDict_SetItem(m, bc, IT, IU)
	a = m.M
	if IV < oF {
		ej = oF
		goto C
	}
	oH = 0
	oI = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[301])))
	IX = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[253])))
	IY = m.Env.PyDict_SetItem(m, bc, IW, IX)
	a = m.M
	if IY < oH {
		ej = oH
		goto C
	}
	oJ = 0
	oK = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[302])))
	I0 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[303])))
	I1 = m.Env.PyDict_SetItem(m, bc, IZ, I0)
	a = m.M
	if I1 < oJ {
		ej = oJ
		goto C
	}
	hf = 0
	fD = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[304])))
	I3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[288])))
	I4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[228])))
	I5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[305])))
	c8 = Fn10073(m, fD+785840, hf, I2, hf, I3, I4, I5)
	a = m.M
	if c8 == hf {
		ej = hf
		goto C
	}
	I6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	I7 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(c8)+64)) = iP
	oL = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < oL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = oL + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = bc
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
	if fE == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE
	if fE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
az:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	dN = Fn10068(m, dM, b+52, -2147483647, oM)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oN {
		goto cf
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = oO
	if oO != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
cf:
	oP = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < oP {
		goto cg
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = oQ
	if oQ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
cg:
	if dN != 0 {
		goto fp
	}
	oW = 101
	oX = 0
fq:
	kB = oW
	kC = aV
	kD = 0
	kE = am
	kF = ag
	kG = oX
	goto ap
fr:
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	oY = 0
	oZ = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[228])))
	Jh = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[293])))
	Ji = m.Env.PyDict_SetItem(m, Jg, Jh, dO)
	a = m.M
	if Ji < oY {
		cb = he
		cc = aV
		cd = oY
		ce = am
		cf = ag
		cg = dO
		goto l
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < o0 {
		goto ch
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = o1
	if o1 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ch:
	o2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o2 {
		goto ci
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o3
	if o3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ci:
	o4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o4 {
		goto cj
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o5
	if o5 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cj:
	o6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < o6 {
		goto ck
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = o7
	if o7 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ck:
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[293])))
	eW = Fn10067(m, Jk)
	a = m.M
	if eW != 0 {
		goto fs
	}
	j = 1
	g = b
	k = 139
	goto a
fp:
	I8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	I9 = m.G9
	Ja = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[307])))
	if I8 != I9 {
		goto ft
	}
	Jb = m.Env.PyDict_SetItem(m, am, oR, dN)
	a = m.M
	oS = Jb
fu:
	oT = 0
	if oT <= oS {
		goto fv
	}
	cb = 101
	cc = aV
	cd = oT
	ce = am
	cf = ag
	cg = dN
	goto l
ft:
	Jc = m.Env.PyObject_SetItem(m, am, oR, dN)
	a = m.M
	oS = Jc
	goto fu
fv:
	oU = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oU {
		goto cl
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oV
	if oV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cl:
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[293])))
	dO = Fn10074(m, aV, Je, ag, am)
	a = m.M
	if dO != 0 {
		goto fr
	}
	oW = he
	oX = 0
	goto fq
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	ah = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ah == 0 {
		h5 = 139
		h6 = eW
		goto ac
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < o8 {
		goto cm
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = o9
	if o9 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cm:
	pa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pa {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = pa + 1
fw:
	hg = 139
	u = Fn10070(m, ah)
	a = m.M
	if u == 0 {
		hh = 0
		EZ = hg
		E0 = ah
		E1 = hh
		E2 = ah
		E3 = hh
		E4 = hh
		E5 = hh
		goto e8
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pb {
		goto cn
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pc
	if pc != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cn:
	pd = 0
	R = Fn10071(m, u)
	a = m.M
	if R == 0 {
		DE = hg
		DF = ah
		DG = pd
		DH = u
		DI = 0
		goto bI
	}
	iQ = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[308])))
	Jl = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[288])))
	Jm = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[309])))
	E = Fn10072(m, R, u, pe, pe, Jl, Jm)
	a = m.M
	if E == 0 {
		kB = hg
		kC = ah
		kD = pd
		kE = u
		kF = R
		kG = 0
		goto ap
	}
	if u == ah {
		goto fx
	}
	pf = 0
	Jn = m.G1
	Jo = m.Env.PyDict_SetItemString(m, E, Jn+76538, ah)
	a = m.M
	if Jo < pf {
		cb = hg
		cc = ah
		cd = pf
		ce = u
		cf = R
		cg = E
		goto l
	}
fx:
	pg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pg {
		goto co
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ph
	if ph != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
co:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		cE = 142
		cF = u
		cG = R
		cH = E
		goto o
	}
	pi = 0
	dP = 142
	pj = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[295])))
	Jq = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[296])))
	Jr = m.Env.PyDict_SetItem(m, S, Jp, Jq)
	a = m.M
	if Jr < pi {
		cb = dP
		cc = S
		cd = pi
		ce = u
		cf = R
		cg = E
		goto l
	}
	pk = 0
	pl = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[297])))
	Jt = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[298])))
	Ju = m.Env.PyDict_SetItem(m, S, Js, Jt)
	a = m.M
	if Ju < pk {
		cb = dP
		cc = S
		cd = pk
		ce = u
		cf = R
		cg = E
		goto l
	}
	pm = 0
	pn = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[299])))
	Jw = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[298])))
	Jx = m.Env.PyDict_SetItem(m, S, Jv, Jw)
	a = m.M
	if Jx < pm {
		cb = dP
		cc = S
		cd = pm
		ce = u
		cf = R
		cg = E
		goto l
	}
	po = 0
	pp = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[300])))
	Jz = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[283])))
	JA = m.Env.PyDict_SetItem(m, S, Jy, Jz)
	a = m.M
	if JA < po {
		cb = dP
		cc = S
		cd = po
		ce = u
		cf = R
		cg = E
		goto l
	}
	pq = 0
	pr = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[301])))
	JC = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[253])))
	JD = m.Env.PyDict_SetItem(m, S, JB, JC)
	a = m.M
	if JD < pq {
		cb = dP
		cc = S
		cd = pq
		ce = u
		cf = R
		cg = E
		goto l
	}
	ps = 0
	pt = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[302])))
	JF = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[303])))
	JG = m.Env.PyDict_SetItem(m, S, JE, JF)
	a = m.M
	if JG < ps {
		cb = dP
		cc = S
		cd = ps
		ce = u
		cf = R
		cg = E
		goto l
	}
	hi = 0
	fF = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[310])))
	JI = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[288])))
	JJ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[228])))
	JK = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[311])))
	cs = Fn10073(m, fF+785856, hi, JH, hi, JI, JJ, JK)
	a = m.M
	if cs == hi {
		cb = dP
		cc = S
		cd = hi
		ce = u
		cf = R
		cg = E
		goto l
	}
	JL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	JM = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(cs)+64)) = iR
	pu = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pu {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = pu + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = S
	fG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fG + 1
	if fG == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	if fG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	JN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	JO = m.G9
	JP = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[307])))
	if JN != JO {
		goto fz
	}
	JQ = m.Env.PyDict_SetItem(m, E, pv, cs)
	a = m.M
	pw = JQ
fA:
	px = 0
	if px <= pw {
		goto fB
	}
	a1 = 142
	a2 = u
	a3 = R
	a4 = cs
	a5 = E
	a6 = px
	goto h
fz:
	JR = m.Env.PyObject_SetItem(m, E, pv, cs)
	a = m.M
	pw = JR
	goto fA
fB:
	py = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < py {
		goto cp
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = pz
	if pz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cp:
	pA = 139
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[308])))
	dQ = Fn10074(m, R, JT, u, E)
	a = m.M
	if dQ == 0 {
		cE = pA
		cF = u
		cG = R
		cH = E
		goto o
	}
	JU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	pB = 0
	pC = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[228])))
	JW = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[308])))
	JX = m.Env.PyDict_SetItem(m, JV, JW, dQ)
	a = m.M
	if JX < pB {
		as = pA
		at = u
		au = R
		av = dQ
		aw = E
		ax = pB
		goto e
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pD {
		goto cq
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pE
	if pE != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cq:
	pF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pF {
		goto cr
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pG
	if pG != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cr:
	pH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pH {
		goto cs
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pI
	if pI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cs:
	pJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < pJ {
		goto ct
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = pK
	if pK != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ct:
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[293])))
	eX = Fn10067(m, JZ)
	a = m.M
	if eX == 0 {
		j = 1
		g = b
		k = 154
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eX
	pL = 154
	pM = 0
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		iS = 0
		a1 = pL
		a2 = eX
		a3 = iS
		a4 = pM
		a5 = iS
		a6 = iS
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < pN {
		goto cu
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = pO
	if pO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cu:
	pP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pP {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = pP + 1
fC:
	F = Fn10070(m, ai)
	a = m.M
	if F == 0 {
		pQ = 0
		a1 = pL
		a2 = ai
		a3 = ai
		a4 = pM
		a5 = pQ
		a6 = pQ
		goto h
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pR {
		goto cv
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pS
	if pS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cv:
	ad = Fn10071(m, F)
	a = m.M
	if ad == 0 {
		e3 = 154
		e4 = 0
		e5 = ai
		e6 = F
		goto Z
	}
	pT = 154
	pU = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[312])))
	J0 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[288])))
	s = Fn10072(m, ad, F, pW, pW, J0, pU)
	a = m.M
	if s == 0 {
		pX = 0
		bs = pT
		bt = ad
		bu = ai
		bv = pX
		bw = F
		bx = pX
		by = pU
		goto j
	}
	if F == ai {
		goto fD
	}
	pY = 0
	J1 = m.G1
	J2 = m.Env.PyDict_SetItemString(m, s, J1+76538, ai)
	a = m.M
	if J2 < pY {
		as = pT
		at = ad
		au = ai
		av = s
		aw = F
		ax = pY
		goto e
	}
fD:
	pZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pZ {
		goto cw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = p0
	if p0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cw:
	iT = 155
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Ep = iT
		goto bp
	}
	p1 = 0
	p2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[302])))
	J4 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[313])))
	J5 = m.Env.PyDict_SetItem(m, cI, J3, J4)
	a = m.M
	if J5 < p1 {
		as = iT
		at = ad
		au = cI
		av = s
		aw = F
		ax = p1
		goto e
	}
	hj = 0
	fH = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[314])))
	J7 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[288])))
	J8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[228])))
	J9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[315])))
	cJ = Fn10073(m, fH+785872, hj, J6, hj, J7, J8, J9)
	a = m.M
	if cJ == hj {
		as = iT
		at = ad
		au = cI
		av = s
		aw = F
		ax = hj
		goto e
	}
	Ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	fI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fI + 1
	if fI == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fI
	if fI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aB:
	Kb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Kc = m.G9
	Kd = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[316])))
	if Kb != Kc {
		goto fE
	}
	Ke = m.Env.PyDict_SetItem(m, s, p3, cJ)
	a = m.M
	p4 = Ke
fF:
	p5 = 0
	if p5 <= p4 {
		goto fG
	}
	ky = 155
	kz = cJ
	kA = p5
	goto aq
fE:
	Kf = m.Env.PyObject_SetItem(m, s, p3, cJ)
	a = m.M
	p4 = Kf
	goto fF
fG:
	p6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < p6 {
		goto cx
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = p7
	if p7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cx:
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		p8 = 0
		a1 = 160
		a2 = ad
		a3 = p8
		a4 = s
		a5 = F
		a6 = p8
		goto h
	}
	p9 = 0
	qa = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[295])))
	Kh = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[296])))
	Ki = m.Env.PyDict_SetItem(m, bd, Kg, Kh)
	a = m.M
	if Ki < p9 {
		ei = p9
		goto D
	}
	qb = 0
	qc = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[297])))
	Kk = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[298])))
	Kl = m.Env.PyDict_SetItem(m, bd, Kj, Kk)
	a = m.M
	if Kl < qb {
		ei = qb
		goto D
	}
	qd = 0
	qe = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[299])))
	Kn = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[298])))
	Ko = m.Env.PyDict_SetItem(m, bd, Km, Kn)
	a = m.M
	if Ko < qd {
		ei = qd
		goto D
	}
	qf = 0
	qg = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[300])))
	Kq = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[283])))
	Kr = m.Env.PyDict_SetItem(m, bd, Kp, Kq)
	a = m.M
	if Kr < qf {
		ei = qf
		goto D
	}
	qh = 0
	qi = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[301])))
	Kt = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[253])))
	Ku = m.Env.PyDict_SetItem(m, bd, Ks, Kt)
	a = m.M
	if Ku < qh {
		ei = qh
		goto D
	}
	qj = 0
	qk = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[302])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[303])))
	Kx = m.Env.PyDict_SetItem(m, bd, Kv, Kw)
	a = m.M
	if Kx < qj {
		ei = qj
		goto D
	}
	hk = 0
	fJ = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[317])))
	Kz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[288])))
	KA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[228])))
	KB = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[318])))
	ct = Fn10073(m, fJ+785888, hk, Ky, hk, Kz, KA, KB)
	a = m.M
	if ct == hk {
		ei = hk
		goto D
	}
	KC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	KD = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(ct)+64)) = iU
	ql = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < ql {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = ql + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bd
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK + 1
	if fK == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aC:
	KE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	KF = m.G9
	KG = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[307])))
	if KE != KF {
		goto fI
	}
	KH = m.Env.PyDict_SetItem(m, s, qm, ct)
	a = m.M
	qn = KH
fJ:
	qo = 0
	if qo <= qn {
		goto fK
	}
	a1 = 160
	a2 = ad
	a3 = ct
	a4 = s
	a5 = F
	a6 = qo
	goto h
fI:
	KI = m.Env.PyObject_SetItem(m, s, qm, ct)
	a = m.M
	qn = KI
	goto fJ
fK:
	qp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qp {
		goto cy
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qq
	if qq != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cy:
	hl = 176
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		Ep = hl
		goto bp
	}
	qr = 0
	qs = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[319])))
	KK = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[293])))
	KL = m.Env.PyDict_SetItem(m, bz, KJ, KK)
	a = m.M
	if KL < qr {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = qr
		goto e
	}
	qt = 0
	qu = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[302])))
	KN = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[313])))
	KO = m.Env.PyDict_SetItem(m, bz, KM, KN)
	a = m.M
	if KO < qt {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = qt
		goto e
	}
	hm = 0
	fL = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[320])))
	KQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[288])))
	KR = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[228])))
	KS = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[321])))
	cK = Fn10073(m, fL+785904, hm, KP, hm, KQ, KR, KS)
	a = m.M
	if cK == hm {
		as = hl
		at = ad
		au = bz
		av = s
		aw = F
		ax = hm
		goto e
	}
	KT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = bz
	fM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fM + 1
	if fM == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	KU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	KV = m.G9
	KW = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[322])))
	if KU != KV {
		goto fL
	}
	KX = m.Env.PyDict_SetItem(m, s, qv, cK)
	a = m.M
	qw = KX
fM:
	qx = 0
	if qx <= qw {
		goto fN
	}
	ky = 176
	kz = cK
	kA = qx
	goto aq
fL:
	KY = m.Env.PyObject_SetItem(m, s, qv, cK)
	a = m.M
	qw = KY
	goto fM
fN:
	qy = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qy {
		goto cz
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qz
	if qz != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cz:
	KZ = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[312])))
	dR = Fn10074(m, ad, K0, F, s)
	a = m.M
	if dR == 0 {
		eY = 0
		v = 154
		w = eY
		t = ad
		x = eY
		y = eY
		z = s
		A = F
		B = eY
		C = eY
		D = eY
		goto b
	}
	K1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	qA = 0
	qB = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[228])))
	K3 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[312])))
	K4 = m.Env.PyDict_SetItem(m, K2, K3, dR)
	a = m.M
	if !(qA <= K4) {
		ky = 154
		kz = dR
		kA = qA
		goto aq
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < qC {
		goto cA
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = qD
	if qD != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cA:
	qE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qE {
		goto cB
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qF
	if qF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cB:
	qG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qG {
		goto cC
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qH
	if qH != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cC:
	qI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qI {
		goto cD
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qJ
	if qJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cD:
	iV = 0
	iW = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[231])))
	qK = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[323])))
	K6 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[288])))
	aj = Fn10072(m, iV, K5, qK, qK, K6, iV)
	a = m.M
	if aj == 0 {
		j = 1
		g = b
		k = 184
		goto a
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		Eb = iV
		goto bs
	}
	qL = 0
	fN = 184
	qM = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[324])))
	K8 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[296])))
	K9 = m.Env.PyDict_SetItem(m, ay, K7, K8)
	a = m.M
	if K9 < qL {
		cE = fN
		cF = ay
		cG = qL
		cH = aj
		goto o
	}
	qN = 0
	qO = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[325])))
	Lb = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[326])))
	Lc = m.Env.PyDict_SetItem(m, ay, La, Lb)
	a = m.M
	if Lc < qN {
		cE = fN
		cF = ay
		cG = qN
		cH = aj
		goto o
	}
	qP = 0
	qQ = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[327])))
	Le = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[326])))
	Lf = m.Env.PyDict_SetItem(m, ay, Ld, Le)
	a = m.M
	if Lf < qP {
		cE = fN
		cF = ay
		cG = qP
		cH = aj
		goto o
	}
	qR = 0
	qS = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[328])))
	Lh = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[329])))
	Li = m.Env.PyDict_SetItem(m, ay, Lg, Lh)
	a = m.M
	if Li < qR {
		cE = fN
		cF = ay
		cG = qR
		cH = aj
		goto o
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Lk = m.G9
	Ll = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[330])))
	if Lj != Lk {
		goto fO
	}
	Lm = m.Env.PyDict_SetItem(m, aj, qT, ay)
	a = m.M
	qU = Lm
fP:
	qV = 0
	if qU < qV {
		cE = fN
		cF = ay
		cG = qV
		cH = aj
		goto o
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qW {
		goto cE
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qX
	if qX != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cE:
	qY = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[231])))
	Lp = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[323])))
	Lq = m.G8
	cL = Fn10074(m, Lq, Lp, Lo, aj)
	a = m.M
	if cL != 0 {
		goto fQ
	}
	Eb = 0
	goto bs
fO:
	Ln = m.Env.PyObject_SetItem(m, aj, qT, ay)
	a = m.M
	qU = Ln
	goto fP
fQ:
	Lr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	qZ = 183
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[243])))
	fO = Fn10067(m, Lt)
	a = m.M
	if fO == 0 {
		cE = qZ
		cF = cL
		cG = 0
		cH = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iX
	eZ = Fn10068(m, fO, b+52, -2147483647, iX)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < q0 {
		goto cF
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = q1
	if q1 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
cF:
	if eZ == 0 {
		cE = qZ
		cF = cL
		cG = iX
		cH = aj
		goto o
	}
	q2 = 0
	q3 = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[228])))
	Lv = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[323])))
	Lw = m.Env.PyDict_SetItem(m, Lu, Lv, eZ)
	a = m.M
	if !(q2 <= Lw) {
		a1 = 184
		a2 = cL
		a3 = q2
		a4 = eZ
		a5 = aj
		a6 = 0
		goto h
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < q4 {
		goto cG
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = q5
	if q5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cG:
	q6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < q6 {
		goto cH
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = q7
	if q7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cH:
	q8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < q8 {
		goto cI
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = q9
	if q9 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cI:
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[275])))
	e0 = Fn10067(m, Ly)
	a = m.M
	if e0 == 0 {
		j = 1
		g = b
		k = 191
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		kv = 191
		kw = 0
		kx = e0
		goto ar
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ra {
		goto cJ
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = rb
	if rb != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cJ:
	rc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rc {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rc + 1
fR:
	iY = 191
	e = Fn10070(m, an)
	a = m.M
	if e == 0 {
		cE = iY
		cF = an
		cG = 0
		cH = an
		goto o
	}
	rd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rd {
		goto cK
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = re
	if re != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cK:
	f = Fn10071(m, e)
	a = m.M
	if f != 0 {
		goto fS
	}
	rg = 0
fT:
	rh = 0
	bs = iY
	bt = an
	bu = rh
	bv = e
	bw = rg
	bx = rh
	by = 0
	goto j
fU:
	if e == an {
		goto fV
	}
	ri = 0
	LB = m.G1
	LC = m.Env.PyDict_SetItemString(m, c, LB+76538, an)
	a = m.M
	if LC < ri {
		as = iY
		at = an
		au = c
		av = e
		aw = f
		ax = ri
		goto e
	}
fV:
	rj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rj {
		goto cL
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rk
	if rk != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cL:
	rl = 0
	h = m.Env.PyList_New(m, rl)
	a = m.M
	if h != 0 {
		goto fW
	}
	wl = 191
	wm = rl
	wn = c
	wo = e
	wp = f
	goto b0
fS:
	iZ = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[303])))
	Lz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[288])))
	LA = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[331])))
	c = Fn10072(m, f, e, rf, rf, Lz, LA)
	a = m.M
	if c != 0 {
		goto fU
	}
	rg = f
	goto fT
fW:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		a1 = 198
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	rm = 0
	fP = 198
	rn = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[295])))
	LE = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[296])))
	LF = m.Env.PyDict_SetItem(m, az, LD, LE)
	a = m.M
	if LF < rm {
		cY = fP
		cZ = az
		c0 = rm
		goto r
	}
	ro = 0
	rp = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[297])))
	LH = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[298])))
	LI = m.Env.PyDict_SetItem(m, az, LG, LH)
	a = m.M
	if LI < ro {
		cY = fP
		cZ = az
		c0 = ro
		goto r
	}
	rq = 0
	rr = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[299])))
	LK = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[298])))
	LL = m.Env.PyDict_SetItem(m, az, LJ, LK)
	a = m.M
	if LL < rq {
		cY = fP
		cZ = az
		c0 = rq
		goto r
	}
	rs = 0
	rt = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[302])))
	LN = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[313])))
	LO = m.Env.PyDict_SetItem(m, az, LM, LN)
	a = m.M
	if LO < rs {
		cY = fP
		cZ = az
		c0 = rs
		goto r
	}
	hn = 0
	fQ = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[332])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[288])))
	LR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[228])))
	LS = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[333])))
	bA = Fn10073(m, fQ+785920, hn, LP, hn, LQ, LR, LS)
	a = m.M
	if bA == hn {
		cY = fP
		cZ = az
		c0 = hn
		goto r
	}
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	LU = m.Env.PyList_Append(m, h, bA)
	a = m.M
	LV = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = i0
	ru = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ru {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = ru + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = az
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fR + 1
	if fR == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	LW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	LX = m.G9
	LY = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[316])))
	if LW != LX {
		goto fY
	}
	LZ = m.Env.PyDict_SetItem(m, c, rv, bA)
	a = m.M
	rw = LZ
fZ:
	rx = 0
	if rx <= rw {
		goto f0
	}
	bs = 198
	bt = h
	bu = c
	bv = e
	bw = f
	bx = rx
	by = bA
	goto j
fY:
	L0 = m.Env.PyObject_SetItem(m, c, rv, bA)
	a = m.M
	rw = L0
	goto fZ
f0:
	ry = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ry {
		goto cM
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rz
	if rz != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cM:
	ho = 211
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		cD = ho
		goto p
	}
	rA = 0
	rB = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[302])))
	L5 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[296])))
	L7 = m.Env.PyDict_SetItem(m, c9, L3, L5)
	a = m.M
	if L7 < rA {
		D9 = rA
		goto bt
	}
	hp = 0
	fS = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[335])))
	Mb = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[288])))
	Mc = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[228])))
	Md = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[336])))
	dS = Fn10073(m, fS+785936, hp, Ma, hp, Mb, Mc, Md)
	a = m.M
	if dS == hp {
		D9 = hp
		goto bt
	}
	Me = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = c9
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT + 1
	if fT == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aF:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = Fn10068(m, Mg, b+52, -2147483647, i1)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < rC {
		goto cN
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = rD
	if rD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cN:
	if dT == 0 {
		as = ho
		at = h
		au = c
		av = e
		aw = f
		ax = i1
		goto e
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mi = m.G9
	Mj = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[295])))
	if Mh != Mi {
		goto f1
	}
	Mk = m.Env.PyDict_SetItem(m, c, rE, dT)
	a = m.M
	rF = Mk
f2:
	rG = 0
	if rG <= rF {
		goto f3
	}
	i2 = 0
	v = ho
	w = i2
	t = h
	x = c
	y = i2
	z = e
	A = f
	B = i2
	C = dT
	D = rG
	goto b
f1:
	Ml = m.Env.PyObject_SetItem(m, c, rE, dT)
	a = m.M
	rF = Ml
	goto f2
f3:
	rH = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < rH {
		goto cO
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = rI
	if rI != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cO:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		a1 = 218
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	rJ = 0
	rK = 218
	rL = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[302])))
	Mn = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[298])))
	Mo = m.Env.PyDict_SetItem(m, cM, Mm, Mn)
	a = m.M
	if Mo < rJ {
		cY = rK
		cZ = cM
		c0 = rJ
		goto r
	}
	hq = 0
	fU = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[338])))
	Mq = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[288])))
	Mr = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[228])))
	Ms = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[339])))
	dU = Fn10073(m, fU+785952, hq, Mp, hq, Mq, Mr, Ms)
	a = m.M
	if dU == hq {
		cY = rK
		cZ = cM
		c0 = hq
		goto r
	}
	Mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = cM
	fV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fV {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fV + 1
	if fV == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fV
	if fV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aG:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i3
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = Fn10068(m, Mv, b+52, -2147483647, i3)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < rM {
		goto cP
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rN
	if rN != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cP:
	rO = 218
	if dV == 0 {
		as = rO
		at = h
		au = c
		av = e
		aw = f
		ax = i3
		goto e
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mx = m.G9
	My = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[297])))
	if Mw != Mx {
		goto f4
	}
	Mz = m.Env.PyDict_SetItem(m, c, rP, dV)
	a = m.M
	rQ = Mz
f5:
	rR = 0
	if rR <= rQ {
		goto f6
	}
	i4 = 0
	v = rO
	w = i4
	t = h
	x = c
	y = i4
	z = e
	A = f
	B = i4
	C = dV
	D = rR
	goto b
f4:
	MA = m.Env.PyObject_SetItem(m, c, rP, dV)
	a = m.M
	rQ = MA
	goto f5
f6:
	rS = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < rS {
		goto cQ
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = rT
	if rT != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cQ:
	hr = 225
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		cD = hr
		goto p
	}
	rU = 0
	rV = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[302])))
	MC = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[298])))
	MD = m.Env.PyDict_SetItem(m, da, MB, MC)
	a = m.M
	if MD < rU {
		D8 = rU
		goto bu
	}
	hs = 0
	fW = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[340])))
	MF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[288])))
	MG = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[228])))
	MH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[341])))
	dW = Fn10073(m, fW+785968, hs, ME, hs, MF, MG, MH)
	a = m.M
	if dW == hs {
		D8 = hs
		goto bu
	}
	MI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = da
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	if fX == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX
	if fX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aH:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	MJ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	dX = Fn10068(m, MK, b+52, -2147483647, i5)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < rW {
		goto cR
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = rX
	if rX != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cR:
	if dX == 0 {
		as = hr
		at = h
		au = c
		av = e
		aw = f
		ax = i5
		goto e
	}
	ML = *(*int32)(unsafe.Add(a, uint32(c)+4))
	MM = m.G9
	MN = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[299])))
	if ML != MM {
		goto f7
	}
	MO = m.Env.PyDict_SetItem(m, c, rY, dX)
	a = m.M
	rZ = MO
f8:
	r0 = 0
	if r0 <= rZ {
		goto f9
	}
	i6 = 0
	v = hr
	w = i6
	t = h
	x = c
	y = i6
	z = e
	A = f
	B = i6
	C = dX
	D = r0
	goto b
f7:
	MP = m.Env.PyObject_SetItem(m, c, rY, dX)
	a = m.M
	rZ = MP
	goto f8
f9:
	r1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < r1 {
		goto cS
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = r2
	if r2 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cS:
	db = 232
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		cD = db
		goto p
	}
	r3 = 0
	r4 = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[295])))
	MR = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[296])))
	MS = m.Env.PyDict_SetItem(m, T, MQ, MR)
	a = m.M
	if MS < r3 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r3
		goto c
	}
	r5 = 0
	r6 = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[342])))
	MU = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[343])))
	MV = m.Env.PyDict_SetItem(m, T, MT, MU)
	a = m.M
	if MV < r5 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r5
		goto c
	}
	r7 = 0
	r8 = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[344])))
	MX = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[296])))
	MY = m.Env.PyDict_SetItem(m, T, MW, MX)
	a = m.M
	if MY < r7 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r7
		goto c
	}
	r9 = 0
	sa = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[345])))
	M0 = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[296])))
	M1 = m.Env.PyDict_SetItem(m, T, MZ, M0)
	a = m.M
	if M1 < r9 {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = r9
		goto c
	}
	sb = 0
	sc = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[346])))
	M3 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[329])))
	M4 = m.Env.PyDict_SetItem(m, T, M2, M3)
	a = m.M
	if M4 < sb {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = sb
		goto c
	}
	sd = 0
	se = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[302])))
	M6 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[323])))
	M7 = m.Env.PyDict_SetItem(m, T, M5, M6)
	a = m.M
	if M7 < sd {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = sd
		goto c
	}
	ht = 0
	fY = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[347])))
	M9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[288])))
	Na = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[228])))
	Nb = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[348])))
	cu = Fn10073(m, fY+785984, ht, M8, ht, M9, Na, Nb)
	a = m.M
	if cu == ht {
		V = db
		W = h
		X = c
		Y = e
		Z = f
		aa = T
		ab = ht
		goto c
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	Nd = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(cu)+64)) = i7
	sf = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < sf {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = sf + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = T
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ + 1
	if fZ == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ
	if fZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Nf = m.G9
	Ng = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[350])))
	if Ne != Nf {
		goto gb
	}
	Nh = m.Env.PyDict_SetItem(m, c, sg, cu)
	a = m.M
	sh = Nh
gc:
	si = 0
	if si <= sh {
		goto gd
	}
	ef = 232
	eg = cu
	eh = si
	goto E
gb:
	Ni = m.Env.PyObject_SetItem(m, c, sg, cu)
	a = m.M
	sh = Ni
	goto gc
gd:
	sj = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < sj {
		goto cT
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = sk
	if sk != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cT:
	i8 = 274
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		cD = i8
		goto p
	}
	sl = 0
	sm = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[295])))
	Nk = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[296])))
	Nl = m.Env.PyDict_SetItem(m, be, Nj, Nk)
	a = m.M
	if Nl < sl {
		ee = sl
		goto F
	}
	sn = 0
	so = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[351])))
	Nn = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[296])))
	No = m.Env.PyDict_SetItem(m, be, Nm, Nn)
	a = m.M
	if No < sn {
		ee = sn
		goto F
	}
	sp = 0
	sq = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[344])))
	Nq = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[296])))
	Nr = m.Env.PyDict_SetItem(m, be, Np, Nq)
	a = m.M
	if Nr < sp {
		ee = sp
		goto F
	}
	sr = 0
	ss = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[345])))
	Nt = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[296])))
	Nu = m.Env.PyDict_SetItem(m, be, Ns, Nt)
	a = m.M
	if Nu < sr {
		ee = sr
		goto F
	}
	st = 0
	su = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[352])))
	Nw = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[323])))
	Nx = m.Env.PyDict_SetItem(m, be, Nv, Nw)
	a = m.M
	if Nx < st {
		ee = st
		goto F
	}
	sv = 0
	sw = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[302])))
	Nz = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[313])))
	NA = m.Env.PyDict_SetItem(m, be, Ny, Nz)
	a = m.M
	if NA < sv {
		ee = sv
		goto F
	}
	i9 = 0
	f0 = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[353])))
	NC = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[288])))
	ND = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[228])))
	NE = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[354])))
	dY = Fn10073(m, f0+786000, 1, NB, i9, NC, ND, NE)
	a = m.M
	if dY == i9 {
		ee = i9
		goto F
	}
	NF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = be
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f1 + 1
	if f1 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aJ:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	dZ = Fn10068(m, NH, b+52, -2147483647, ja)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < sx {
		goto cU
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = sy
	if sy != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cU:
	if dZ == 0 {
		as = i8
		at = h
		au = c
		av = e
		aw = f
		ax = ja
		goto e
	}
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NJ = m.G9
	NK = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[356])))
	if NI != NJ {
		goto ge
	}
	NL = m.Env.PyDict_SetItem(m, c, sz, dZ)
	a = m.M
	sA = NL
gf:
	sB = 0
	if sB <= sA {
		goto gg
	}
	ef = 274
	eg = dZ
	eh = sB
	goto E
ge:
	NM = m.Env.PyObject_SetItem(m, c, sz, dZ)
	a = m.M
	sA = NM
	goto gf
gg:
	sC = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < sC {
		goto cV
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sD
	if sD != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cV:
	f2 = 293
	sE = 0
	NN = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[239])))
	dc = Fn10067(m, NO)
	a = m.M
	if dc == 0 {
		hu = 0
		v = f2
		w = hu
		t = h
		x = c
		y = hu
		z = e
		A = f
		B = hu
		C = hu
		D = sE
		goto b
	}
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		V = f2
		W = h
		X = c
		Y = e
		Z = f
		aa = dc
		ab = sE
		goto c
	}
	sF = 0
	NP = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[357])))
	NR = m.G5
	NS = m.Env.PyDict_SetItem(m, cv, NQ, NR)
	a = m.M
	if NS < sF {
		goto bv
	}
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto bv
	}
	sG = 0
	sH = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[295])))
	NU = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[296])))
	NV = m.Env.PyDict_SetItem(m, aW, NT, NU)
	a = m.M
	if NV < sG {
		ed = sG
		goto G
	}
	sI = 0
	sJ = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[344])))
	NX = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[296])))
	NY = m.Env.PyDict_SetItem(m, aW, NW, NX)
	a = m.M
	if NY < sI {
		ed = sI
		goto G
	}
	sK = 0
	sL = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[345])))
	N0 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[296])))
	N1 = m.Env.PyDict_SetItem(m, aW, NZ, N0)
	a = m.M
	if N1 < sK {
		ed = sK
		goto G
	}
	sM = 0
	sN = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[357])))
	N3 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[358])))
	N4 = m.Env.PyDict_SetItem(m, aW, N2, N3)
	a = m.M
	if N4 < sM {
		ed = sM
		goto G
	}
	sO = 0
	sP = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[301])))
	N6 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[253])))
	N7 = m.Env.PyDict_SetItem(m, aW, N5, N6)
	a = m.M
	if N7 < sO {
		ed = sO
		goto G
	}
	sQ = 0
	sR = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[302])))
	N9 = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[359])))
	Oa = m.Env.PyDict_SetItem(m, aW, N8, N9)
	a = m.M
	if Oa < sQ {
		ed = sQ
		goto G
	}
	hv = 0
	f3 = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[360])))
	Oc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[288])))
	Od = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[228])))
	Oe = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[361])))
	cN = Fn10073(m, f3+786016, hv, Ob, hv, Oc, Od, Oe)
	a = m.M
	if cN == hv {
		ed = hv
		goto G
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	Og = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(cN)+64)) = jb
	sS = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < sS {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = sS + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(cN)+68)) = cv
	sT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sT {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = sT + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = aW
	sU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sU {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = sU + 1
gj:
	sV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sV {
		goto cW
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sW
	if sW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cW:
	sX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sX {
		goto cX
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = sY
	if sY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cX:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	d0 = Fn10068(m, dc, b+52, -2147483647, sZ)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < s0 {
		goto cY
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = s1
	if s1 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cY:
	s2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < s2 {
		goto cZ
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = s3
	if s3 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cZ:
	if d0 == 0 {
		cD = f2
		goto p
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Oi = m.G9
	Oj = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[363])))
	if Oh != Oi {
		goto gk
	}
	Ok = m.Env.PyDict_SetItem(m, c, s4, d0)
	a = m.M
	s5 = Ok
gl:
	s6 = 0
	if s6 <= s5 {
		goto gm
	}
	ef = 293
	eg = d0
	eh = s6
	goto E
gk:
	Ol = m.Env.PyObject_SetItem(m, c, s4, d0)
	a = m.M
	s5 = Ol
	goto gl
gm:
	s7 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < s7 {
		goto c0
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = s8
	if s8 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
c0:
	f4 = 312
	jc = 0
	Om = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[239])))
	dd = Fn10067(m, On)
	a = m.M
	if dd == jc {
		as = f4
		at = h
		au = c
		av = e
		aw = f
		ax = jc
		goto e
	}
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		V = f4
		W = h
		X = c
		Y = e
		Z = f
		aa = jc
		ab = dd
		goto c
	}
	s9 = 0
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[357])))
	Oq = m.G5
	Or = m.Env.PyDict_SetItem(m, cw, Op, Oq)
	a = m.M
	if Or < s9 {
		goto bw
	}
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		goto bw
	}
	ta = 0
	tb = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[295])))
	Ot = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[296])))
	Ou = m.Env.PyDict_SetItem(m, aX, Os, Ot)
	a = m.M
	if Ou < ta {
		ec = ta
		goto H
	}
	tc = 0
	td = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[344])))
	Ow = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[296])))
	Ox = m.Env.PyDict_SetItem(m, aX, Ov, Ow)
	a = m.M
	if Ox < tc {
		ec = tc
		goto H
	}
	te = 0
	tf = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[345])))
	Oz = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[296])))
	OA = m.Env.PyDict_SetItem(m, aX, Oy, Oz)
	a = m.M
	if OA < te {
		ec = te
		goto H
	}
	tg = 0
	th = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[357])))
	OC = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[358])))
	OD = m.Env.PyDict_SetItem(m, aX, OB, OC)
	a = m.M
	if OD < tg {
		ec = tg
		goto H
	}
	ti = 0
	tj = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[301])))
	OF = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[253])))
	OG = m.Env.PyDict_SetItem(m, aX, OE, OF)
	a = m.M
	if OG < ti {
		ec = ti
		goto H
	}
	tk = 0
	tl = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[302])))
	OI = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[265])))
	OJ = m.Env.PyDict_SetItem(m, aX, OH, OI)
	a = m.M
	if OJ < tk {
		ec = tk
		goto H
	}
	hw = 0
	f5 = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[364])))
	OL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[288])))
	OM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[228])))
	ON = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[365])))
	cO = Fn10073(m, f5+786032, hw, OK, hw, OL, OM, ON)
	a = m.M
	if cO == hw {
		ec = hw
		goto H
	}
	OO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	OP = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(cO)+64)) = jd
	tm = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < tm {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = tm + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(cO)+68)) = cw
	tn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tn {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = tn + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = aX
	to = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < to {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = to + 1
gq:
	tp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < tp {
		goto c1
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tq
	if tq != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c1:
	tr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < tr {
		goto c2
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ts
	if ts != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
c2:
	tt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	d1 = Fn10068(m, dd, b+52, -2147483647, tt)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tu {
		goto c3
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tv
	if tv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
c3:
	tw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < tw {
		goto c4
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = tx
	if tx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
c4:
	if d1 == 0 {
		cD = f4
		goto p
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OR = m.G9
	OS = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[366])))
	if OQ != OR {
		goto gr
	}
	OT = m.Env.PyDict_SetItem(m, c, ty, d1)
	a = m.M
	tz = OT
gs:
	tA = 0
	if tA <= tz {
		goto gt
	}
	ef = 312
	eg = d1
	eh = tA
	goto E
gr:
	OU = m.Env.PyObject_SetItem(m, c, ty, d1)
	a = m.M
	tz = OU
	goto gs
gt:
	tB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < tB {
		goto c5
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = tC
	if tC != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
c5:
	f6 = 331
	je = 0
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[239])))
	de = Fn10067(m, OW)
	a = m.M
	if de == je {
		as = f6
		at = h
		au = c
		av = e
		aw = f
		ax = je
		goto e
	}
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		bs = f6
		bt = h
		bu = c
		bv = e
		bw = f
		bx = de
		by = je
		goto j
	}
	tD = 0
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[357])))
	OZ = m.G5
	O0 = m.Env.PyDict_SetItem(m, cx, OY, OZ)
	a = m.M
	if O0 < tD {
		goto bx
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		goto bx
	}
	tE = 0
	tF = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[295])))
	O2 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[296])))
	O3 = m.Env.PyDict_SetItem(m, aA, O1, O2)
	a = m.M
	if O3 < tE {
		dq = tE
		goto u
	}
	tG = 0
	tH = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[367])))
	O5 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[368])))
	O6 = m.Env.PyDict_SetItem(m, aA, O4, O5)
	a = m.M
	if O6 < tG {
		dq = tG
		goto u
	}
	tI = 0
	tJ = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[344])))
	O8 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[296])))
	O9 = m.Env.PyDict_SetItem(m, aA, O7, O8)
	a = m.M
	if O9 < tI {
		dq = tI
		goto u
	}
	tK = 0
	tL = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[345])))
	Pb = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[296])))
	Pc = m.Env.PyDict_SetItem(m, aA, Pa, Pb)
	a = m.M
	if Pc < tK {
		dq = tK
		goto u
	}
	tM = 0
	tN = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[357])))
	Pe = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[358])))
	Pf = m.Env.PyDict_SetItem(m, aA, Pd, Pe)
	a = m.M
	if Pf < tM {
		dq = tM
		goto u
	}
	tO = 0
	tP = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[301])))
	Ph = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[253])))
	Pi = m.Env.PyDict_SetItem(m, aA, Pg, Ph)
	a = m.M
	if Pi < tO {
		dq = tO
		goto u
	}
	tQ = 0
	tR = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[302])))
	Pk = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[263])))
	Pl = m.Env.PyDict_SetItem(m, aA, Pj, Pk)
	a = m.M
	if Pl < tQ {
		dq = tQ
		goto u
	}
	hx = 0
	f7 = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[369])))
	Pn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[288])))
	Po = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[228])))
	Pp = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[370])))
	cP = Fn10073(m, f7+786048, hx, Pm, hx, Pn, Po, Pp)
	a = m.M
	if cP == hx {
		dq = hx
		goto u
	}
	Pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	Pr = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(cP)+64)) = jf
	tS = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < tS {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = tS + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(cP)+68)) = cx
	tT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tT {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = tT + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = aA
	tU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tU {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = tU + 1
gw:
	tV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tV {
		goto c6
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tW
	if tW != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
c6:
	tX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tX {
		goto c7
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = tY
	if tY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c7:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	d2 = Fn10068(m, de, b+52, -2147483647, tZ)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < t0 {
		goto c8
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = t1
	if t1 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
c8:
	t2 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < t2 {
		goto c9
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = t3
	if t3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
c9:
	if d2 == 0 {
		cD = f6
		goto p
	}
	Ps = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pt = m.G9
	Pu = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[372])))
	if Ps != Pt {
		goto gx
	}
	Pv = m.Env.PyDict_SetItem(m, c, t4, d2)
	a = m.M
	t5 = Pv
gy:
	t6 = 0
	if t6 <= t5 {
		goto gz
	}
	ef = 331
	eg = d2
	eh = t6
	goto E
gx:
	Pw = m.Env.PyObject_SetItem(m, c, t4, d2)
	a = m.M
	t5 = Pw
	goto gy
gz:
	t7 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < t7 {
		goto da
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = t8
	if t8 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
da:
	f8 = 478
	jg = 0
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[239])))
	df = Fn10067(m, Py)
	a = m.M
	if df == jg {
		as = f8
		at = h
		au = c
		av = e
		aw = f
		ax = jg
		goto e
	}
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		hX = f8
		hY = df
		hZ = h
		h0 = c
		h1 = e
		h2 = f
		h3 = 0
		h4 = jg
		goto ad
	}
	t9 = 0
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[373])))
	PB = m.G5
	PC = m.Env.PyDict_SetItem(m, bB, PA, PB)
	a = m.M
	if PC < t9 {
		km = t9
		goto at
	}
	jh = 0
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[357])))
	PF = m.G5
	PG = m.Env.PyDict_SetItem(m, bB, PE, PF)
	a = m.M
	if PG < jh {
		km = jh
		goto at
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		km = jh
		goto at
	}
	ua = 0
	ub = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[295])))
	PI = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[296])))
	PJ = m.Env.PyDict_SetItem(m, aB, PH, PI)
	a = m.M
	if PJ < ua {
		dp = ua
		goto v
	}
	uc = 0
	ud = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[344])))
	PL = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[296])))
	PM = m.Env.PyDict_SetItem(m, aB, PK, PL)
	a = m.M
	if PM < uc {
		dp = uc
		goto v
	}
	ue = 0
	uf = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[345])))
	PO = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[296])))
	PP = m.Env.PyDict_SetItem(m, aB, PN, PO)
	a = m.M
	if PP < ue {
		dp = ue
		goto v
	}
	ug = 0
	uh = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[373])))
	PR = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[374])))
	PS = m.Env.PyDict_SetItem(m, aB, PQ, PR)
	a = m.M
	if PS < ug {
		dp = ug
		goto v
	}
	ui = 0
	uj = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[357])))
	PU = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[358])))
	PV = m.Env.PyDict_SetItem(m, aB, PT, PU)
	a = m.M
	if PV < ui {
		dp = ui
		goto v
	}
	uk = 0
	ul = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[301])))
	PX = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[253])))
	PY = m.Env.PyDict_SetItem(m, aB, PW, PX)
	a = m.M
	if PY < uk {
		dp = uk
		goto v
	}
	um = 0
	un = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[302])))
	P0 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[375])))
	P1 = m.Env.PyDict_SetItem(m, aB, PZ, P0)
	a = m.M
	if P1 < um {
		dp = um
		goto v
	}
	hy = 0
	f9 = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[376])))
	P3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[288])))
	P4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[228])))
	P5 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[377])))
	cQ = Fn10073(m, f9+786064, hy, P2, hy, P3, P4, P5)
	a = m.M
	if cQ == hy {
		dp = hy
		goto v
	}
	P6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	P7 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(cQ)+64)) = ji
	uo = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < uo {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = uo + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(cQ)+68)) = bB
	up = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < up {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = up + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = aB
	uq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < uq {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = uq + 1
gC:
	ur = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ur {
		goto db
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = us
	if us != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
db:
	ut = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ut {
		goto dc
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = uu
	if uu != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dc:
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	d3 = Fn10068(m, df, b+52, -2147483647, uv)
	a = m.M
	uw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < uw {
		goto dd
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ux
	if ux != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dd:
	uy = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < uy {
		goto de
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = uz
	if uz != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
de:
	if d3 == 0 {
		cD = f8
		goto p
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P9 = m.G9
	Qa = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[378])))
	if P8 != P9 {
		goto gD
	}
	Qb = m.Env.PyDict_SetItem(m, c, uA, d3)
	a = m.M
	uB = Qb
gE:
	uC = 0
	if uC <= uB {
		goto gF
	}
	ef = 478
	eg = d3
	eh = uC
	goto E
gD:
	Qc = m.Env.PyObject_SetItem(m, c, uA, d3)
	a = m.M
	uB = Qc
	goto gE
gF:
	uD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uD {
		goto df
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = uE
	if uE != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
df:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		a1 = 498
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	jj = 0
	jk = 498
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[357])))
	Qf = m.G5
	Qg = m.Env.PyDict_SetItem(m, bC, Qe, Qf)
	a = m.M
	if Qg < jj {
		cY = jk
		cZ = bC
		c0 = jj
		goto r
	}
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		cY = jk
		cZ = bC
		c0 = jj
		goto r
	}
	uF = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[295])))
	Qi = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[296])))
	Qj = m.Env.PyDict_SetItem(m, aY, Qh, Qi)
	a = m.M
	if Qj < 0 {
		goto I
	}
	uG = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[344])))
	Ql = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[296])))
	Qm = m.Env.PyDict_SetItem(m, aY, Qk, Ql)
	a = m.M
	if Qm < 0 {
		goto I
	}
	uH = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[345])))
	Qo = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[296])))
	Qp = m.Env.PyDict_SetItem(m, aY, Qn, Qo)
	a = m.M
	if Qp < 0 {
		goto I
	}
	uI = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[357])))
	Qr = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[358])))
	Qs = m.Env.PyDict_SetItem(m, aY, Qq, Qr)
	a = m.M
	if Qs < 0 {
		goto I
	}
	uJ = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[301])))
	Qu = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[253])))
	Qv = m.Env.PyDict_SetItem(m, aY, Qt, Qu)
	a = m.M
	if Qv < 0 {
		goto I
	}
	uK = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[302])))
	Qx = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[258])))
	Qy = m.Env.PyDict_SetItem(m, aY, Qw, Qx)
	a = m.M
	if Qy < 0 {
		goto I
	}
	ga = m.G1
	jl = 0
	Qz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[379])))
	QA = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[288])))
	QB = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[228])))
	QC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[380])))
	bD = Fn10073(m, ga+786080, jl, Qz, jl, QA, QB, QC)
	a = m.M
	if bD == jl {
		goto I
	}
	QD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	QE = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = jm
	uL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < uL {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = uL + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(bD)+68)) = bC
	uM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uM {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = uM + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = aY
	uN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uN {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = uN + 1
gI:
	uO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uO {
		goto dg
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = uP
	if uP != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dg:
	uQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < uQ {
		goto dh
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = uR
	if uR != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dh:
	QF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QG = m.G9
	QH = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[381])))
	if QF != QG {
		goto gJ
	}
	QI = m.Env.PyDict_SetItem(m, c, uS, bD)
	a = m.M
	uT = QI
gK:
	uU = 0
	if uU <= uT {
		goto gL
	}
	bs = 498
	bt = h
	bu = c
	bv = e
	bw = f
	bx = uU
	by = bD
	goto j
gJ:
	QJ = m.Env.PyObject_SetItem(m, c, uS, bD)
	a = m.M
	uT = QJ
	goto gK
gL:
	uV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uV {
		goto di
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uW
	if uW != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
di:
	QK = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[239])))
	dg = Fn10067(m, QL)
	a = m.M
	if dg == 0 {
		a1 = 517
		a2 = h
		a3 = c
		a4 = e
		a5 = f
		a6 = 0
		goto h
	}
	jn = 517
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		ef = jn
		eg = dg
		eh = 0
		goto E
	}
	uX = 0
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[357])))
	QO = m.G5
	QP = m.Env.PyDict_SetItem(m, cy, QN, QO)
	a = m.M
	if QP < uX {
		goto by
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		goto by
	}
	uY = 0
	uZ = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[295])))
	QR = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[296])))
	QS = m.Env.PyDict_SetItem(m, aC, QQ, QR)
	a = m.M
	if QS < uY {
		do = uY
		goto w
	}
	u0 = 0
	u1 = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[367])))
	QU = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[368])))
	QV = m.Env.PyDict_SetItem(m, aC, QT, QU)
	a = m.M
	if QV < u0 {
		do = u0
		goto w
	}
	u2 = 0
	u3 = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[344])))
	QX = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[296])))
	QY = m.Env.PyDict_SetItem(m, aC, QW, QX)
	a = m.M
	if QY < u2 {
		do = u2
		goto w
	}
	u4 = 0
	u5 = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[345])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[296])))
	Q1 = m.Env.PyDict_SetItem(m, aC, QZ, Q0)
	a = m.M
	if Q1 < u4 {
		do = u4
		goto w
	}
	u6 = 0
	u7 = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[357])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[358])))
	Q4 = m.Env.PyDict_SetItem(m, aC, Q2, Q3)
	a = m.M
	if Q4 < u6 {
		do = u6
		goto w
	}
	u8 = 0
	u9 = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[301])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[253])))
	Q7 = m.Env.PyDict_SetItem(m, aC, Q5, Q6)
	a = m.M
	if Q7 < u8 {
		do = u8
		goto w
	}
	va = 0
	vb = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[302])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[382])))
	Ra = m.Env.PyDict_SetItem(m, aC, Q8, Q9)
	a = m.M
	if Ra < va {
		do = va
		goto w
	}
	hz = 0
	gb = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[383])))
	Rc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[288])))
	Rd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[228])))
	Re = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[384])))
	cR = Fn10073(m, gb+786096, hz, Rb, hz, Rc, Rd, Re)
	a = m.M
	if cR == hz {
		do = hz
		goto w
	}
	Rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	Rg = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(cR)+64)) = jo
	vc = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vc {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vc + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(cR)+68)) = cy
	vd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vd {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = vd + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = aC
	ve = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ve {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ve + 1
gO:
	vf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vf {
		goto dj
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vg
	if vg != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dj:
	vh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < vh {
		goto dk
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = vi
	if vi != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dk:
	vj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	d4 = Fn10068(m, dg, b+52, -2147483647, vj)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vk {
		goto dl
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vl
	if vl != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dl:
	vm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < vm {
		goto dm
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = vn
	if vn != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dm:
	vo = 517
	if d4 == 0 {
		cD = vo
		goto p
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ri = m.G9
	Rj = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[385])))
	if Rh != Ri {
		goto gP
	}
	Rk = m.Env.PyDict_SetItem(m, c, vp, d4)
	a = m.M
	vq = Rk
gQ:
	vr = 0
	if vq < vr {
		V = vo
		W = h
		X = c
		Y = e
		Z = f
		aa = d4
		ab = vr
		goto c
	}
	vs = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < vs {
		goto dn
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = vt
	if vt != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
dn:
	e1 = 540
	jp = 0
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[239])))
	dh = Fn10067(m, Rn)
	a = m.M
	if dh == jp {
		as = e1
		at = h
		au = c
		av = e
		aw = f
		ax = jp
		goto e
	}
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		V = e1
		W = h
		X = c
		Y = e
		Z = f
		aa = jp
		ab = dh
		goto c
	}
	vu = 0
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[357])))
	Rq = m.G5
	Rr = m.Env.PyDict_SetItem(m, cz, Rp, Rq)
	a = m.M
	if Rr < vu {
		goto bz
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		goto bz
	}
	vv = 0
	vw = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[295])))
	Rt = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[296])))
	Ru = m.Env.PyDict_SetItem(m, aD, Rs, Rt)
	a = m.M
	if Ru < vv {
		dn = vv
		goto x
	}
	vx = 0
	vy = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[367])))
	Rw = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[368])))
	Rx = m.Env.PyDict_SetItem(m, aD, Rv, Rw)
	a = m.M
	if Rx < vx {
		dn = vx
		goto x
	}
	vz = 0
	vA = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[344])))
	Rz = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[296])))
	RA = m.Env.PyDict_SetItem(m, aD, Ry, Rz)
	a = m.M
	if RA < vz {
		dn = vz
		goto x
	}
	vB = 0
	vC = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[345])))
	RC = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[296])))
	RD = m.Env.PyDict_SetItem(m, aD, RB, RC)
	a = m.M
	if RD < vB {
		dn = vB
		goto x
	}
	vD = 0
	vE = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[357])))
	RF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[358])))
	RG = m.Env.PyDict_SetItem(m, aD, RE, RF)
	a = m.M
	if RG < vD {
		dn = vD
		goto x
	}
	vF = 0
	vG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[301])))
	RI = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[253])))
	RJ = m.Env.PyDict_SetItem(m, aD, RH, RI)
	a = m.M
	if RJ < vF {
		dn = vF
		goto x
	}
	vH = 0
	vI = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[302])))
	RL = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[264])))
	RM = m.Env.PyDict_SetItem(m, aD, RK, RL)
	a = m.M
	if RM < vH {
		dn = vH
		goto x
	}
	hA = 0
	gc = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[386])))
	RO = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[288])))
	RP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[228])))
	RQ = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[387])))
	cS = Fn10073(m, gc+786112, hA, RN, hA, RO, RP, RQ)
	a = m.M
	if cS == hA {
		dn = hA
		goto x
	}
	RR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	RS = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(cS)+64)) = jq
	vJ = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < vJ {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = vJ + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(cS)+68)) = cz
	vK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vK {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = vK + 1
gS:
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = aD
	vL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vL {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = vL + 1
gT:
	vM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vM {
		goto do
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vN
	if vN != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
do:
	vO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < vO {
		goto dp
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = vP
	if vP != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dp:
	vQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	d5 = Fn10068(m, dh, b+52, -2147483647, vQ)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vR {
		goto dq
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vS
	if vS != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dq:
	vT = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < vT {
		goto dr
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = vU
	if vU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dr:
	if d5 == 0 {
		cD = e1
		goto p
	}
	RT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RU = m.G9
	RV = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[388])))
	if RT != RU {
		goto gU
	}
	RW = m.Env.PyDict_SetItem(m, c, vV, d5)
	a = m.M
	vW = RW
gV:
	vX = 0
	if vW < vX {
		V = e1
		W = h
		X = c
		Y = e
		Z = f
		aa = d5
		ab = vX
		goto c
	}
	vY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vY {
		goto ds
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vZ
	if vZ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ds:
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[303])))
	di = Fn10074(m, f, RZ, e, c)
	a = m.M
	if di != 0 {
		goto gW
	}
	a1 = 191
	a2 = h
	a3 = c
	a4 = e
	a5 = f
	a6 = 0
	goto h
gP:
	Rl = m.Env.PyObject_SetItem(m, c, vp, d4)
	a = m.M
	vq = Rl
	goto gQ
gU:
	RX = m.Env.PyObject_SetItem(m, c, vV, d5)
	a = m.M
	vW = RX
	goto gV
gW:
	R0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	Fn10075(m, h, di)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v0 {
		goto dt
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v1
	if v1 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
dt:
	v2 = 0
	v3 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[228])))
	R2 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[303])))
	R3 = m.Env.PyDict_SetItem(m, R1, R2, di)
	a = m.M
	if !(v2 <= R3) {
		b4 = 191
		b5 = v2
		b6 = c
		b7 = 0
		b8 = e
		b9 = f
		ca = di
		goto m
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < v4 {
		goto du
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = v5
	if v5 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
du:
	v6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v6 {
		goto dv
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v7
	if v7 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dv:
	v8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v8 {
		goto dw
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v9
	if v9 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dw:
	wa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wa {
		goto dx
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wb
	if wb != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dx:
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[303])))
	e2 = Fn10067(m, R5)
	a = m.M
	if e2 == 0 {
		j = 1
		g = b
		k = 564
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == 0 {
		wc = 0
		zp = 564
		zq = wc
		zr = e2
		zs = wc
		goto bY
	}
	wd = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < wd {
		goto dy
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = we
	if we != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dy:
	wf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wf {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = wf + 1
gX:
	hB = 564
	l = Fn10070(m, ak)
	a = m.M
	if l == 0 {
		hC = 0
		Ec = hB
		Ed = hC
		Ee = hC
		Ef = hC
		Eg = ak
		Eh = ak
		Ei = hC
		goto br
	}
	wg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wg {
		goto dz
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wh
	if wh != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dz:
	n = Fn10071(m, l)
	a = m.M
	if n != 0 {
		goto fl
	}
	e3 = hB
	e4 = 0
	e5 = l
	e6 = ak
	goto Z
fk:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		wv = 0
		b4 = 565
		b5 = wv
		b6 = l
		b7 = wv
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	ww = 0
	ge = 565
	wx = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[295])))
	Sa = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[296])))
	Sb = m.Env.PyDict_SetItem(m, aE, R9, Sa)
	a = m.M
	if Sb < ww {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = ww
		goto c
	}
	wy = 0
	wz = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[297])))
	Sd = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[298])))
	Se = m.Env.PyDict_SetItem(m, aE, Sc, Sd)
	a = m.M
	if Se < wy {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wy
		goto c
	}
	wA = 0
	wB = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[299])))
	Sg = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[298])))
	Sh = m.Env.PyDict_SetItem(m, aE, Sf, Sg)
	a = m.M
	if Sh < wA {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wA
		goto c
	}
	wC = 0
	wD = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[302])))
	Sj = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[313])))
	Sk = m.Env.PyDict_SetItem(m, aE, Si, Sj)
	a = m.M
	if Sk < wC {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = wC
		goto c
	}
	hD = 0
	gf = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[389])))
	Sm = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[288])))
	Sn = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[228])))
	So = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[390])))
	bE = Fn10073(m, gf+786128, hD, Sl, hD, Sm, Sn, So)
	a = m.M
	if bE == hD {
		V = ge
		W = aE
		X = l
		Y = n
		Z = o
		aa = d
		ab = hD
		goto c
	}
	Sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	Sq = m.Env.PyList_Append(m, o, bE)
	a = m.M
	Sr = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = jr
	wE = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < wE {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = wE + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aE
	gg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg + 1
	if gg == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	Ss = *(*int32)(unsafe.Add(a, uint32(d)+4))
	St = m.G9
	Su = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[316])))
	if Ss != St {
		goto gZ
	}
	Sv = m.Env.PyDict_SetItem(m, d, wF, bE)
	a = m.M
	wG = Sv
g0:
	wH = 0
	if wH <= wG {
		goto g1
	}
	b4 = 565
	b5 = bE
	b6 = l
	b7 = wH
	b8 = n
	b9 = o
	ca = d
	goto m
gZ:
	Sw = m.Env.PyObject_SetItem(m, d, wF, bE)
	a = m.M
	wG = Sw
	goto g0
g1:
	wI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < wI {
		goto dA
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = wJ
	if wJ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dA:
	hE = 576
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		hV = hE
		goto ae
	}
	wK = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[319])))
	Sy = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[293])))
	Sz = m.Env.PyDict_SetItem(m, bF, Sx, Sy)
	a = m.M
	if Sz < 0 {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	wL = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[302])))
	SB = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[313])))
	SC = m.Env.PyDict_SetItem(m, bF, SA, SB)
	a = m.M
	if SC < 0 {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	gh = m.G1
	js = 0
	SD = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[391])))
	SE = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[288])))
	SF = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[228])))
	SG = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[392])))
	cT = Fn10073(m, gh+786144, js, SD, js, SE, SF, SG)
	a = m.M
	if cT == js {
		hS = hE
		hT = bF
		hU = o
		goto af
	}
	SH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bF
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi + 1
	if gi == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi
	if gi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aL:
	SI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	SJ = m.G9
	SK = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[322])))
	if SI != SJ {
		goto g2
	}
	SL = m.Env.PyDict_SetItem(m, d, wM, cT)
	a = m.M
	wN = SL
g3:
	wO = 0
	if wO <= wN {
		goto g4
	}
	bs = 576
	bt = cT
	bu = l
	bv = n
	bw = o
	bx = wO
	by = d
	goto j
g2:
	SM = m.Env.PyObject_SetItem(m, d, wM, cT)
	a = m.M
	wN = SM
	goto g3
g4:
	wP = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wP {
		goto dB
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = wQ
	if wQ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dB:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		wR = 0
		b4 = 591
		b5 = wR
		b6 = l
		b7 = wR
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jt = 0
	hF = 591
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[357])))
	SP = m.G5
	SQ = m.Env.PyDict_SetItem(m, bq, SO, SP)
	a = m.M
	if SQ < jt {
		V = hF
		W = bq
		X = l
		Y = n
		Z = o
		aa = d
		ab = jt
		goto c
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		V = hF
		W = bq
		X = l
		Y = n
		Z = o
		aa = d
		ab = jt
		goto c
	}
	wS = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[295])))
	SS = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[296])))
	ST = m.Env.PyDict_SetItem(m, aF, SR, SS)
	a = m.M
	if ST < 0 {
		goto Y
	}
	wT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[344])))
	SV = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[296])))
	SW = m.Env.PyDict_SetItem(m, aF, SU, SV)
	a = m.M
	if SW < 0 {
		goto Y
	}
	wU = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[345])))
	SY = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[296])))
	SZ = m.Env.PyDict_SetItem(m, aF, SX, SY)
	a = m.M
	if SZ < 0 {
		goto Y
	}
	wV = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[357])))
	S1 = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[358])))
	S2 = m.Env.PyDict_SetItem(m, aF, S0, S1)
	a = m.M
	if S2 < 0 {
		goto Y
	}
	wW = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[301])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[253])))
	S5 = m.Env.PyDict_SetItem(m, aF, S3, S4)
	a = m.M
	if S5 < 0 {
		goto Y
	}
	wX = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[302])))
	S7 = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[359])))
	S8 = m.Env.PyDict_SetItem(m, aF, S6, S7)
	a = m.M
	if S8 < 0 {
		goto bA
	}
	gj = m.G1
	ju = 0
	S9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[393])))
	Ta = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[288])))
	Tb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[228])))
	Tc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[394])))
	bG = Fn10073(m, gj+786160, ju, S9, ju, Ta, Tb, Tc)
	a = m.M
	if bG == ju {
		goto bA
	}
	Td = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Te = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bG)+64)) = jv
	wY = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < wY {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = wY + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = bq
	wZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < wZ {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = wZ + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aF
	w0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < w0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = w0 + 1
g7:
	w1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < w1 {
		goto dC
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = w2
	if w2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dC:
	w3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < w3 {
		goto dD
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = w4
	if w4 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dD:
	Tf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Tg = m.G9
	Th = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[363])))
	if Tf != Tg {
		goto g8
	}
	Ti = m.Env.PyDict_SetItem(m, d, w5, bG)
	a = m.M
	w6 = Ti
g9:
	w7 = 0
	if w7 <= w6 {
		goto ha
	}
	aN = 591
	aO = w7
	aP = l
	aQ = n
	aR = o
	aS = bG
	aT = d
	goto f
g8:
	Tj = m.Env.PyObject_SetItem(m, d, w5, bG)
	a = m.M
	w6 = Tj
	goto g9
ha:
	w8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < w8 {
		goto dE
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = w9
	if w9 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dE:
	xa = 612
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		hV = xa
		goto ae
	}
	jw = 0
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[357])))
	Tm = m.G5
	Tn = m.Env.PyDict_SetItem(m, cU, Tl, Tm)
	a = m.M
	if Tn < jw {
		ke = jw
		goto av
	}
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		ke = jw
		goto av
	}
	xb = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[295])))
	Tp = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[296])))
	Tq = m.Env.PyDict_SetItem(m, aZ, To, Tp)
	a = m.M
	if Tq < 0 {
		goto J
	}
	xc = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[344])))
	Ts = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[296])))
	Tt = m.Env.PyDict_SetItem(m, aZ, Tr, Ts)
	a = m.M
	if Tt < 0 {
		goto J
	}
	xd = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[345])))
	Tv = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[296])))
	Tw = m.Env.PyDict_SetItem(m, aZ, Tu, Tv)
	a = m.M
	if Tw < 0 {
		goto J
	}
	xe = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[357])))
	Ty = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[358])))
	Tz = m.Env.PyDict_SetItem(m, aZ, Tx, Ty)
	a = m.M
	if Tz < 0 {
		goto J
	}
	xf = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[301])))
	TB = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[253])))
	TC = m.Env.PyDict_SetItem(m, aZ, TA, TB)
	a = m.M
	if TC < 0 {
		goto J
	}
	xg = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[302])))
	TE = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[265])))
	TF = m.Env.PyDict_SetItem(m, aZ, TD, TE)
	a = m.M
	if TF < 0 {
		goto J
	}
	gk = m.G1
	jx = 0
	TG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[395])))
	TH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[288])))
	TI = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[228])))
	TJ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[396])))
	bH = Fn10073(m, gk+786176, jx, TG, jx, TH, TI, TJ)
	a = m.M
	if bH == jx {
		goto J
	}
	TK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	TL = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bH)+64)) = jy
	xh = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < xh {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = xh + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = cU
	xi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xi {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = xi + 1
hc:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = aZ
	xj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < xj {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = xj + 1
hd:
	xk = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < xk {
		goto dF
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = xl
	if xl != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dF:
	xm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < xm {
		goto dG
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = xn
	if xn != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dG:
	TM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TN = m.G9
	TO = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[366])))
	if TM != TN {
		goto he
	}
	TP = m.Env.PyDict_SetItem(m, d, xo, bH)
	a = m.M
	xp = TP
hf:
	xq = 0
	if xq <= xp {
		goto hg
	}
	bs = 612
	bt = bH
	bu = l
	bv = n
	bw = o
	bx = xq
	by = d
	goto j
he:
	TQ = m.Env.PyObject_SetItem(m, d, xo, bH)
	a = m.M
	xp = TQ
	goto hf
hg:
	xr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < xr {
		goto dH
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = xs
	if xs != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dH:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		xt = 0
		b4 = 633
		b5 = xt
		b6 = l
		b7 = xt
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jz = 0
	jA = 633
	TR = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[357])))
	TT = m.G5
	TU = m.Env.PyDict_SetItem(m, bI, TS, TT)
	a = m.M
	if TU < jz {
		fk = jA
		fl = bI
		fm = jz
		goto R
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		fk = jA
		fl = bI
		fm = jz
		goto R
	}
	xu = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[295])))
	TW = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[296])))
	TX = m.Env.PyDict_SetItem(m, aG, TV, TW)
	a = m.M
	if TX < 0 {
		goto y
	}
	xv = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[367])))
	TZ = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[368])))
	T0 = m.Env.PyDict_SetItem(m, aG, TY, TZ)
	a = m.M
	if T0 < 0 {
		goto y
	}
	xw = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[344])))
	T2 = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[296])))
	T3 = m.Env.PyDict_SetItem(m, aG, T1, T2)
	a = m.M
	if T3 < 0 {
		goto y
	}
	xx = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[345])))
	T5 = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[296])))
	T6 = m.Env.PyDict_SetItem(m, aG, T4, T5)
	a = m.M
	if T6 < 0 {
		goto y
	}
	xy = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[357])))
	T8 = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[358])))
	T9 = m.Env.PyDict_SetItem(m, aG, T7, T8)
	a = m.M
	if T9 < 0 {
		goto y
	}
	xz = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[301])))
	Ub = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[253])))
	Uc = m.Env.PyDict_SetItem(m, aG, Ua, Ub)
	a = m.M
	if Uc < 0 {
		goto y
	}
	xA = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[302])))
	Ue = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[263])))
	Uf = m.Env.PyDict_SetItem(m, aG, Ud, Ue)
	a = m.M
	if Uf < 0 {
		goto y
	}
	gl = m.G1
	jB = 0
	Ug = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[397])))
	Uh = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[288])))
	Ui = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[228])))
	Uj = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[398])))
	bJ = Fn10073(m, gl+786192, jB, Ug, jB, Uh, Ui, Uj)
	a = m.M
	if bJ == jB {
		goto y
	}
	Uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Ul = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = jC
	xB = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < xB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = xB + 1
hh:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = bI
	xC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = xC + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aG
	xD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xD {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xD + 1
hj:
	xE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < xE {
		goto dI
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = xF
	if xF != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dI:
	xG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xG {
		goto dJ
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xH
	if xH != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dJ:
	Um = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Un = m.G9
	Uo = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[372])))
	if Um != Un {
		goto hk
	}
	Up = m.Env.PyDict_SetItem(m, d, xI, bJ)
	a = m.M
	xJ = Up
hl:
	xK = 0
	if xK <= xJ {
		goto hm
	}
	aN = 633
	aO = xK
	aP = l
	aQ = n
	aR = o
	aS = bJ
	aT = d
	goto f
hk:
	Uq = m.Env.PyObject_SetItem(m, d, xI, bJ)
	a = m.M
	xJ = Uq
	goto hl
hm:
	xL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < xL {
		goto dK
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = xM
	if xM != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dK:
	xN = 658
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		hV = xN
		goto ae
	}
	xO = 0
	Ur = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[373])))
	Ut = m.G5
	Uu = m.Env.PyDict_SetItem(m, cA, Us, Ut)
	a = m.M
	if Uu < xO {
		hR = xO
		goto ag
	}
	jD = 0
	Uv = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[357])))
	Ux = m.G5
	Uy = m.Env.PyDict_SetItem(m, cA, Uw, Ux)
	a = m.M
	if Uy < jD {
		hR = jD
		goto ag
	}
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		hR = jD
		goto ag
	}
	xP = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[295])))
	UA = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[296])))
	UB = m.Env.PyDict_SetItem(m, aH, Uz, UA)
	a = m.M
	if UB < 0 {
		goto z
	}
	xQ = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[344])))
	UD = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[296])))
	UE = m.Env.PyDict_SetItem(m, aH, UC, UD)
	a = m.M
	if UE < 0 {
		goto z
	}
	xR = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[345])))
	UG = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[296])))
	UH = m.Env.PyDict_SetItem(m, aH, UF, UG)
	a = m.M
	if UH < 0 {
		goto z
	}
	xS = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[373])))
	UJ = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[374])))
	UK = m.Env.PyDict_SetItem(m, aH, UI, UJ)
	a = m.M
	if UK < 0 {
		goto z
	}
	xT = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[357])))
	UM = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[358])))
	UN = m.Env.PyDict_SetItem(m, aH, UL, UM)
	a = m.M
	if UN < 0 {
		goto z
	}
	xU = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[301])))
	UP = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[253])))
	UQ = m.Env.PyDict_SetItem(m, aH, UO, UP)
	a = m.M
	if UQ < 0 {
		goto z
	}
	xV = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[302])))
	US = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[375])))
	UT = m.Env.PyDict_SetItem(m, aH, UR, US)
	a = m.M
	if UT < 0 {
		goto z
	}
	gm = m.G1
	jE = 0
	UU = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[399])))
	UV = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[288])))
	UW = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[228])))
	UX = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[400])))
	bK = Fn10073(m, gm+786208, jE, UU, jE, UV, UW, UX)
	a = m.M
	if bK == jE {
		goto z
	}
	UY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	UZ = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bK)+64)) = jF
	xW = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < xW {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(jF))) = xW + 1
hn:
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = cA
	xX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < xX {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = xX + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aH
	xY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < xY {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = xY + 1
hp:
	xZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < xZ {
		goto dL
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = x0
	if x0 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dL:
	x1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < x1 {
		goto dM
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = x2
	if x2 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dM:
	U0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U1 = m.G9
	U2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[378])))
	if U0 != U1 {
		goto hq
	}
	U3 = m.Env.PyDict_SetItem(m, d, x3, bK)
	a = m.M
	x4 = U3
hr:
	x5 = 0
	if x5 <= x4 {
		goto hs
	}
	bs = 658
	bt = bK
	bu = l
	bv = n
	bw = o
	bx = x5
	by = d
	goto j
hq:
	U4 = m.Env.PyObject_SetItem(m, d, x3, bK)
	a = m.M
	x4 = U4
	goto hr
hs:
	x6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < x6 {
		goto dN
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = x7
	if x7 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dN:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		x8 = 0
		b4 = 685
		b5 = x8
		b6 = l
		b7 = x8
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jG = 0
	jH = 685
	U5 = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[357])))
	U7 = m.G5
	U8 = m.Env.PyDict_SetItem(m, bL, U6, U7)
	a = m.M
	if U8 < jG {
		fk = jH
		fl = bL
		fm = jG
		goto R
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		fk = jH
		fl = bL
		fm = jG
		goto R
	}
	x9 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[295])))
	Va = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[296])))
	Vb = m.Env.PyDict_SetItem(m, a0, U9, Va)
	a = m.M
	if Vb < 0 {
		goto K
	}
	ya = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[344])))
	Vd = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[296])))
	Ve = m.Env.PyDict_SetItem(m, a0, Vc, Vd)
	a = m.M
	if Ve < 0 {
		goto K
	}
	yb = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[345])))
	Vg = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[296])))
	Vh = m.Env.PyDict_SetItem(m, a0, Vf, Vg)
	a = m.M
	if Vh < 0 {
		goto K
	}
	yc = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[357])))
	Vj = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[358])))
	Vk = m.Env.PyDict_SetItem(m, a0, Vi, Vj)
	a = m.M
	if Vk < 0 {
		goto K
	}
	yd = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[301])))
	Vm = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[253])))
	Vn = m.Env.PyDict_SetItem(m, a0, Vl, Vm)
	a = m.M
	if Vn < 0 {
		goto K
	}
	ye = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[302])))
	Vp = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[258])))
	Vq = m.Env.PyDict_SetItem(m, a0, Vo, Vp)
	a = m.M
	if Vq < 0 {
		goto K
	}
	gn = m.G1
	jI = 0
	Vr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[401])))
	Vs = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[288])))
	Vt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[228])))
	Vu = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[402])))
	bM = Fn10073(m, gn+786224, jI, Vr, jI, Vs, Vt, Vu)
	a = m.M
	if bM == jI {
		goto K
	}
	Vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Vw = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = jJ
	yf = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < yf {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = yf + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(bM)+68)) = bL
	yg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < yg {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = yg + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = a0
	yh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < yh {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = yh + 1
hv:
	yi = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < yi {
		goto dO
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = yj
	if yj != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dO:
	yk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < yk {
		goto dP
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = yl
	if yl != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dP:
	Vx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vy = m.G9
	Vz = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[381])))
	if Vx != Vy {
		goto hw
	}
	VA = m.Env.PyDict_SetItem(m, d, ym, bM)
	a = m.M
	yn = VA
hx:
	yo = 0
	if yo <= yn {
		goto hy
	}
	aN = 685
	aO = yo
	aP = l
	aQ = n
	aR = o
	aS = bM
	aT = d
	goto f
hw:
	VB = m.Env.PyObject_SetItem(m, d, ym, bM)
	a = m.M
	yn = VB
	goto hx
hy:
	yp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < yp {
		goto dQ
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = yq
	if yq != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dQ:
	yr = 706
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		hV = yr
		goto ae
	}
	jK = 0
	VC = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[357])))
	VE = m.G5
	VF = m.Env.PyDict_SetItem(m, cV, VD, VE)
	a = m.M
	if VF < jK {
		kb = jK
		goto aw
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		kb = jK
		goto aw
	}
	ys = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[295])))
	VH = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[296])))
	VI = m.Env.PyDict_SetItem(m, aI, VG, VH)
	a = m.M
	if VI < 0 {
		goto A
	}
	yt = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[367])))
	VK = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[368])))
	VL = m.Env.PyDict_SetItem(m, aI, VJ, VK)
	a = m.M
	if VL < 0 {
		goto A
	}
	yu = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[344])))
	VN = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[296])))
	VO = m.Env.PyDict_SetItem(m, aI, VM, VN)
	a = m.M
	if VO < 0 {
		goto A
	}
	yv = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[345])))
	VQ = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[296])))
	VR = m.Env.PyDict_SetItem(m, aI, VP, VQ)
	a = m.M
	if VR < 0 {
		goto A
	}
	yw = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[357])))
	VT = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[358])))
	VU = m.Env.PyDict_SetItem(m, aI, VS, VT)
	a = m.M
	if VU < 0 {
		goto A
	}
	yx = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[301])))
	VW = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[253])))
	VX = m.Env.PyDict_SetItem(m, aI, VV, VW)
	a = m.M
	if VX < 0 {
		goto A
	}
	yy = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[302])))
	VZ = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[382])))
	V0 = m.Env.PyDict_SetItem(m, aI, VY, VZ)
	a = m.M
	if V0 < 0 {
		goto A
	}
	gp = m.G1
	jL = 0
	V1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[403])))
	V2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[288])))
	V3 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[228])))
	V4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[404])))
	bN = Fn10073(m, gp+786240, jL, V1, jL, V2, V3, V4)
	a = m.M
	if bN == jL {
		goto A
	}
	V5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	V6 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(bN)+64)) = jM
	yz = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < yz {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = yz + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = cV
	yA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yA {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = yA + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = aI
	yB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < yB {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = yB + 1
hB:
	yC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yC {
		goto dR
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = yD
	if yD != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dR:
	yE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < yE {
		goto dS
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = yF
	if yF != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dS:
	V7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V8 = m.G9
	V9 = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[385])))
	if V7 != V8 {
		goto hC
	}
	Wa = m.Env.PyDict_SetItem(m, d, yG, bN)
	a = m.M
	yH = Wa
hD:
	yI = 0
	if yI <= yH {
		goto hE
	}
	bs = 706
	bt = bN
	bu = l
	bv = n
	bw = o
	bx = yI
	by = d
	goto j
hC:
	Wb = m.Env.PyObject_SetItem(m, d, yG, bN)
	a = m.M
	yH = Wb
	goto hD
hE:
	yJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < yJ {
		goto dT
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = yK
	if yK != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dT:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		yL = 0
		b4 = 731
		b5 = yL
		b6 = l
		b7 = yL
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	jN = 0
	jO = 731
	Wc = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[357])))
	We = m.G5
	Wf = m.Env.PyDict_SetItem(m, bO, Wd, We)
	a = m.M
	if Wf < jN {
		fk = jO
		fl = bO
		fm = jN
		goto R
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		fk = jO
		fl = bO
		fm = jN
		goto R
	}
	yM = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[295])))
	Wh = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[296])))
	Wi = m.Env.PyDict_SetItem(m, aJ, Wg, Wh)
	a = m.M
	if Wi < 0 {
		goto B
	}
	yN = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[367])))
	Wk = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[368])))
	Wl = m.Env.PyDict_SetItem(m, aJ, Wj, Wk)
	a = m.M
	if Wl < 0 {
		goto B
	}
	yO = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[344])))
	Wn = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[296])))
	Wo = m.Env.PyDict_SetItem(m, aJ, Wm, Wn)
	a = m.M
	if Wo < 0 {
		goto B
	}
	yP = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[345])))
	Wq = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[296])))
	Wr = m.Env.PyDict_SetItem(m, aJ, Wp, Wq)
	a = m.M
	if Wr < 0 {
		goto B
	}
	yQ = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[357])))
	Wt = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[358])))
	Wu = m.Env.PyDict_SetItem(m, aJ, Ws, Wt)
	a = m.M
	if Wu < 0 {
		goto B
	}
	yR = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[301])))
	Ww = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[253])))
	Wx = m.Env.PyDict_SetItem(m, aJ, Wv, Ww)
	a = m.M
	if Wx < 0 {
		goto B
	}
	yS = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[302])))
	Wz = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[264])))
	WA = m.Env.PyDict_SetItem(m, aJ, Wy, Wz)
	a = m.M
	if WA < 0 {
		goto B
	}
	gq = m.G1
	jP = 0
	WB = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[405])))
	WC = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[288])))
	WD = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[228])))
	WE = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[406])))
	bP = Fn10073(m, gq+786256, jP, WB, jP, WC, WD, WE)
	a = m.M
	if bP == jP {
		goto B
	}
	WF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	WG = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = jQ
	yT = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < yT {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = yT + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = bO
	yU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < yU {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = yU + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aJ
	yV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yV {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yV + 1
hH:
	yW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < yW {
		goto dU
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = yX
	if yX != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dU:
	yY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yY {
		goto dV
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yZ
	if yZ != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dV:
	WH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WI = m.G9
	WJ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[388])))
	if WH != WI {
		goto hI
	}
	WK = m.Env.PyDict_SetItem(m, d, y0, bP)
	a = m.M
	y1 = WK
hJ:
	y2 = 0
	if y2 <= y1 {
		goto hK
	}
	aN = 731
	aO = y2
	aP = l
	aQ = n
	aR = o
	aS = bP
	aT = d
	goto f
hI:
	WL = m.Env.PyObject_SetItem(m, d, y0, bP)
	a = m.M
	y1 = WL
	goto hJ
hK:
	y3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < y3 {
		goto dW
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = y4
	if y4 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dW:
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[290])))
	dj = Fn10074(m, n, WN, l, d)
	a = m.M
	if dj == 0 {
		y5 = 0
		b4 = 564
		b5 = y5
		b6 = l
		b7 = y5
		b8 = n
		b9 = o
		ca = d
		goto m
	}
	WO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	Fn10075(m, o, dj)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y6 {
		goto dX
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y7
	if y7 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dX:
	y8 = 0
	y9 = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[228])))
	WQ = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[290])))
	WR = m.Env.PyDict_SetItem(m, WP, WQ, dj)
	a = m.M
	if !(y8 <= WR) {
		za = 0
		fn = r
		fo = b
		fp = 564
		fq = y8
		fr = za
		fs = l
		ft = za
		fu = n
		fv = dj
		fw = d
		goto aa
	}
	zb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < zb {
		goto dY
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = zc
	if zc != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
dY:
	zd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < zd {
		goto dZ
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ze
	if ze != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dZ:
	zf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < zf {
		goto d0
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = zg
	if zg != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d0:
	zh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < zh {
		goto d1
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = zi
	if zi != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d1:
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[303])))
	e7 = Fn10067(m, WT)
	a = m.M
	if e7 == 0 {
		j = 1
		g = b
		k = 757
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		zj = 0
		DS = e7
		DT = zj
		DU = zj
		goto bB
	}
	zk = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < zk {
		goto d2
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = zl
	if zl != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
d2:
	zm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zm {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = zm + 1
hL:
	p = Fn10070(m, al)
	a = m.M
	if p == 0 {
		DS = al
		DT = al
		DU = 0
		goto bB
	}
	zn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zn {
		goto d3
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zo
	if zo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d3:
	q = Fn10071(m, p)
	a = m.M
	if q != 0 {
		goto fg
	}
	zp = 757
	zq = 0
	zr = al
	zs = p
	goto bY
fh:
	if p == al {
		goto hM
	}
	zv = 0
	WW = m.G1
	WX = m.Env.PyDict_SetItemString(m, i, WW+76538, al)
	a = m.M
	if WX < zv {
		fh = hG
		fi = zv
		fj = al
		goto S
	}
hM:
	zw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zw {
		goto d4
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zx
	if zx != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
d4:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		hH = 0
		G = r
		H = b
		I = 763
		J = hH
		K = hH
		L = q
		N = hH
		O = hH
		P = i
		Q = p
		goto d
	}
	zy = 0
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[357])))
	W0 = m.G5
	W1 = m.Env.PyDict_SetItem(m, bQ, WZ, W0)
	a = m.M
	if W1 < zy {
		goto bC
	}
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		goto bC
	}
	zz = 0
	zA = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[295])))
	W3 = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[296])))
	W4 = m.Env.PyDict_SetItem(m, aK, W2, W3)
	a = m.M
	if W4 < zz {
		fg = zz
		goto T
	}
	zB = 0
	zC = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[344])))
	W6 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[296])))
	W7 = m.Env.PyDict_SetItem(m, aK, W5, W6)
	a = m.M
	if W7 < zB {
		fg = zB
		goto T
	}
	zD = 0
	zE = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[345])))
	W9 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[296])))
	Xa = m.Env.PyDict_SetItem(m, aK, W8, W9)
	a = m.M
	if Xa < zD {
		fg = zD
		goto T
	}
	zF = 0
	zG = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[357])))
	Xc = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[358])))
	Xd = m.Env.PyDict_SetItem(m, aK, Xb, Xc)
	a = m.M
	if Xd < zF {
		fg = zF
		goto T
	}
	zH = 0
	zI = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[301])))
	Xf = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[253])))
	Xg = m.Env.PyDict_SetItem(m, aK, Xe, Xf)
	a = m.M
	if Xg < zH {
		fg = zH
		goto T
	}
	zJ = 0
	zK = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[302])))
	Xi = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[359])))
	Xj = m.Env.PyDict_SetItem(m, aK, Xh, Xi)
	a = m.M
	if Xj < zJ {
		fg = zJ
		goto T
	}
	gr = m.G1
	zL = 0
	Xk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[407])))
	Xl = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[288])))
	Xm = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[228])))
	Xn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[408])))
	bR = Fn10073(m, gr+786272, zL, Xk, zL, Xl, Xm, Xn)
	a = m.M
	if bR == 0 {
		aN = 763
		aO = 0
		aP = q
		aQ = bQ
		aR = aK
		aS = i
		aT = p
		goto f
	}
	Xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Xp = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = jS
	zM = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < zM {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = zM + 1
hN:
	*(*int32)(unsafe.Add(a, uint32(bR)+68)) = bQ
	zN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < zN {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zN + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aK
	zO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < zO {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = zO + 1
hP:
	zP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < zP {
		goto d5
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = zQ
	if zQ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
d5:
	zR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < zR {
		goto d6
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = zS
	if zS != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
d6:
	Xq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Xr = m.G9
	Xs = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[363])))
	if Xq != Xr {
		goto hQ
	}
	Xt = m.Env.PyDict_SetItem(m, i, zT, bR)
	a = m.M
	zU = Xt
hR:
	zV = 0
	if zV <= zU {
		goto hS
	}
	fh = 763
	fi = bR
	fj = zV
	goto S
hQ:
	Xu = m.Env.PyObject_SetItem(m, i, zT, bR)
	a = m.M
	zU = Xu
	goto hR
hS:
	zW = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < zW {
		goto d7
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = zX
	if zX != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d7:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		hI = 0
		G = r
		H = b
		I = 791
		J = hI
		K = hI
		L = q
		N = hI
		O = hI
		P = i
		Q = p
		goto d
	}
	zY = 0
	Xv = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[357])))
	Xx = m.G5
	Xy = m.Env.PyDict_SetItem(m, bS, Xw, Xx)
	a = m.M
	if Xy < zY {
		goto bD
	}
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		goto bD
	}
	zZ = 0
	z0 = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[295])))
	XA = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[296])))
	XB = m.Env.PyDict_SetItem(m, aL, Xz, XA)
	a = m.M
	if XB < zZ {
		ff = zZ
		goto U
	}
	z1 = 0
	z2 = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[344])))
	XD = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[296])))
	XE = m.Env.PyDict_SetItem(m, aL, XC, XD)
	a = m.M
	if XE < z1 {
		ff = z1
		goto U
	}
	z3 = 0
	z4 = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[345])))
	XG = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[296])))
	XH = m.Env.PyDict_SetItem(m, aL, XF, XG)
	a = m.M
	if XH < z3 {
		ff = z3
		goto U
	}
	z5 = 0
	z6 = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[357])))
	XJ = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[358])))
	XK = m.Env.PyDict_SetItem(m, aL, XI, XJ)
	a = m.M
	if XK < z5 {
		ff = z5
		goto U
	}
	z7 = 0
	z8 = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[301])))
	XM = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[253])))
	XN = m.Env.PyDict_SetItem(m, aL, XL, XM)
	a = m.M
	if XN < z7 {
		ff = z7
		goto U
	}
	z9 = 0
	Aa = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[302])))
	XP = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[258])))
	XQ = m.Env.PyDict_SetItem(m, aL, XO, XP)
	a = m.M
	if XQ < z9 {
		ff = z9
		goto U
	}
	gs = m.G1
	Ab = 0
	XR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[409])))
	XS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[288])))
	XT = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[228])))
	XU = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[410])))
	bT = Fn10073(m, gs+786288, Ab, XR, Ab, XS, XT, XU)
	a = m.M
	if bT == 0 {
		j5 = 791
		j6 = bS
		j7 = aL
		goto ax
	}
	XV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	XW = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bT)+64)) = jT
	Ac = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < Ac {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(jT))) = Ac + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(bT)+68)) = bS
	Ad = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Ad {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = Ad + 1
hU:
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aL
	Ae = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ae {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ae + 1
hV:
	Af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Af {
		goto d8
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Ag
	if Ag != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
d8:
	Ah = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Ah {
		goto d9
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ai
	if Ai != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
d9:
	XX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	XY = m.G9
	XZ = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[381])))
	if XX != XY {
		goto hW
	}
	X0 = m.Env.PyDict_SetItem(m, i, Aj, bT)
	a = m.M
	Ak = X0
hX:
	Al = 0
	if Al <= Ak {
		goto hY
	}
	gI = 791
	gJ = Al
	gK = q
	gL = bT
	gM = i
	gN = p
	goto X
hW:
	X1 = m.Env.PyObject_SetItem(m, i, Aj, bT)
	a = m.M
	Ak = X1
	goto hX
hY:
	Am = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Am {
		goto ea
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = An
	if An != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ea:
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		hJ = 0
		G = r
		H = b
		I = 818
		J = hJ
		K = hJ
		L = q
		N = hJ
		O = hJ
		P = i
		Q = p
		goto d
	}
	Ao = 0
	X2 = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[357])))
	X4 = m.G5
	X5 = m.Env.PyDict_SetItem(m, bU, X3, X4)
	a = m.M
	if X5 < Ao {
		goto bE
	}
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		goto bE
	}
	Ap = 0
	Aq = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[295])))
	X7 = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[296])))
	X8 = m.Env.PyDict_SetItem(m, aM, X6, X7)
	a = m.M
	if X8 < Ap {
		fe = Ap
		goto V
	}
	Ar = 0
	As = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[344])))
	Ya = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[296])))
	Yb = m.Env.PyDict_SetItem(m, aM, X9, Ya)
	a = m.M
	if Yb < Ar {
		fe = Ar
		goto V
	}
	At = 0
	Au = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[345])))
	Yd = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[296])))
	Ye = m.Env.PyDict_SetItem(m, aM, Yc, Yd)
	a = m.M
	if Ye < At {
		fe = At
		goto V
	}
	Av = 0
	Aw = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[357])))
	Yg = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[358])))
	Yh = m.Env.PyDict_SetItem(m, aM, Yf, Yg)
	a = m.M
	if Yh < Av {
		fe = Av
		goto V
	}
	Ax = 0
	Ay = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[301])))
	Yj = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[253])))
	Yk = m.Env.PyDict_SetItem(m, aM, Yi, Yj)
	a = m.M
	if Yk < Ax {
		fe = Ax
		goto V
	}
	Az = 0
	AA = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[302])))
	Ym = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[265])))
	Yn = m.Env.PyDict_SetItem(m, aM, Yl, Ym)
	a = m.M
	if Yn < Az {
		fe = Az
		goto V
	}
	gt = m.G1
	AB = 0
	Yo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[411])))
	Yp = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[288])))
	Yq = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[228])))
	Yr = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[412])))
	bV = Fn10073(m, gt+786304, AB, Yo, AB, Yp, Yq, Yr)
	a = m.M
	if bV == 0 {
		aN = 818
		aO = 0
		aP = q
		aQ = bU
		aR = aM
		aS = i
		aT = p
		goto f
	}
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	Yt = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = jU
	AC = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < AC {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = AC + 1
hZ:
	*(*int32)(unsafe.Add(a, uint32(bV)+68)) = bU
	AD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < AD {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = AD + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = aM
	AE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < AE {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = AE + 1
h1:
	AF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < AF {
		goto eb
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = AG
	if AG != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
eb:
	AH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < AH {
		goto ec
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = AI
	if AI != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ec:
	Yu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Yv = m.G9
	Yw = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[366])))
	if Yu != Yv {
		goto h2
	}
	Yx = m.Env.PyDict_SetItem(m, i, AJ, bV)
	a = m.M
	AK = Yx
h3:
	AL = 0
	if AL <= AK {
		goto h4
	}
	fh = 818
	fi = bV
	fj = AL
	goto S
h2:
	Yy = m.Env.PyObject_SetItem(m, i, AJ, bV)
	a = m.M
	AK = Yy
	goto h3
h4:
	AM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < AM {
		goto ed
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = AN
	if AN != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ed:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		hK = 0
		G = r
		H = b
		I = 845
		J = hK
		K = hK
		L = q
		N = hK
		O = hK
		P = i
		Q = p
		goto d
	}
	AO = 0
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[357])))
	YB = m.G5
	YC = m.Env.PyDict_SetItem(m, bW, YA, YB)
	a = m.M
	if YC < AO {
		goto bF
	}
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		goto bF
	}
	AP = 0
	AQ = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[295])))
	YE = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[296])))
	YF = m.Env.PyDict_SetItem(m, ao, YD, YE)
	a = m.M
	if YF < AP {
		eb = AP
		goto L
	}
	AR = 0
	AS = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[367])))
	YH = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[368])))
	YI = m.Env.PyDict_SetItem(m, ao, YG, YH)
	a = m.M
	if YI < AR {
		eb = AR
		goto L
	}
	AT = 0
	AU = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[344])))
	YK = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[296])))
	YL = m.Env.PyDict_SetItem(m, ao, YJ, YK)
	a = m.M
	if YL < AT {
		eb = AT
		goto L
	}
	AV = 0
	AW = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[345])))
	YN = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[296])))
	YO = m.Env.PyDict_SetItem(m, ao, YM, YN)
	a = m.M
	if YO < AV {
		eb = AV
		goto L
	}
	AX = 0
	AY = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[357])))
	YQ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[358])))
	YR = m.Env.PyDict_SetItem(m, ao, YP, YQ)
	a = m.M
	if YR < AX {
		eb = AX
		goto L
	}
	AZ = 0
	A0 = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[301])))
	YT = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[253])))
	YU = m.Env.PyDict_SetItem(m, ao, YS, YT)
	a = m.M
	if YU < AZ {
		eb = AZ
		goto L
	}
	A1 = 0
	A2 = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[302])))
	YW = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[263])))
	YX = m.Env.PyDict_SetItem(m, ao, YV, YW)
	a = m.M
	if YX < A1 {
		eb = A1
		goto L
	}
	gu = m.G1
	A3 = 0
	YY = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[413])))
	YZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[288])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[228])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[414])))
	bX = Fn10073(m, gu+786320, A3, YY, A3, YZ, Y0, Y1)
	a = m.M
	if bX == 0 {
		j5 = 845
		j6 = bW
		j7 = ao
		goto ax
	}
	Y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	Y3 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(bX)+64)) = jV
	A4 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < A4 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = A4 + 1
h5:
	*(*int32)(unsafe.Add(a, uint32(bX)+68)) = bW
	A5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < A5 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = A5 + 1
h6:
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = ao
	A6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < A6 {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = A6 + 1
h7:
	A7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < A7 {
		goto ee
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = A8
	if A8 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ee:
	A9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < A9 {
		goto ef
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Ba
	if Ba != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ef:
	Y4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y5 = m.G9
	Y6 = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[372])))
	if Y4 != Y5 {
		goto h8
	}
	Y7 = m.Env.PyDict_SetItem(m, i, Bb, bX)
	a = m.M
	Bc = Y7
h9:
	Bd = 0
	if Bd <= Bc {
		goto ia
	}
	gI = 845
	gJ = Bd
	gK = q
	gL = bX
	gM = i
	gN = p
	goto X
h8:
	Y8 = m.Env.PyObject_SetItem(m, i, Bb, bX)
	a = m.M
	Bc = Y8
	goto h9
ia:
	Be = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Be {
		goto eg
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Bf
	if Bf != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eg:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		hL = 0
		G = r
		H = b
		I = 878
		J = hL
		K = hL
		L = q
		N = hL
		O = hL
		P = i
		Q = p
		goto d
	}
	Bg = 0
	Y9 = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[373])))
	Zb = m.G5
	Zc = m.Env.PyDict_SetItem(m, br, Za, Zb)
	a = m.M
	if Zc < Bg {
		j4 = Bg
		goto ay
	}
	jW = 0
	Zd = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[357])))
	Zf = m.G5
	Zg = m.Env.PyDict_SetItem(m, br, Ze, Zf)
	a = m.M
	if Zg < jW {
		j4 = jW
		goto ay
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		j4 = jW
		goto ay
	}
	Bh = 0
	Bi = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[295])))
	Zi = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[296])))
	Zj = m.Env.PyDict_SetItem(m, ap, Zh, Zi)
	a = m.M
	if Zj < Bh {
		ea = Bh
		goto M
	}
	Bj = 0
	Bk = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[344])))
	Zl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[296])))
	Zm = m.Env.PyDict_SetItem(m, ap, Zk, Zl)
	a = m.M
	if Zm < Bj {
		ea = Bj
		goto M
	}
	Bl = 0
	Bm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[345])))
	Zo = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[296])))
	Zp = m.Env.PyDict_SetItem(m, ap, Zn, Zo)
	a = m.M
	if Zp < Bl {
		ea = Bl
		goto M
	}
	Bn = 0
	Bo = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[373])))
	Zr = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[374])))
	Zs = m.Env.PyDict_SetItem(m, ap, Zq, Zr)
	a = m.M
	if Zs < Bn {
		ea = Bn
		goto M
	}
	Bp = 0
	Bq = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[357])))
	Zu = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[358])))
	Zv = m.Env.PyDict_SetItem(m, ap, Zt, Zu)
	a = m.M
	if Zv < Bp {
		ea = Bp
		goto M
	}
	Br = 0
	Bs = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[301])))
	Zx = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[253])))
	Zy = m.Env.PyDict_SetItem(m, ap, Zw, Zx)
	a = m.M
	if Zy < Br {
		ea = Br
		goto M
	}
	Bt = 0
	Bu = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[302])))
	ZA = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[375])))
	ZB = m.Env.PyDict_SetItem(m, ap, Zz, ZA)
	a = m.M
	if ZB < Bt {
		ea = Bt
		goto M
	}
	gv = m.G1
	Bv = 0
	ZC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[415])))
	ZD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[288])))
	ZE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[228])))
	ZF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[416])))
	bY = Fn10073(m, gv+786336, Bv, ZC, Bv, ZD, ZE, ZF)
	a = m.M
	if bY == 0 {
		aN = 878
		aO = 0
		aP = q
		aQ = br
		aR = ap
		aS = i
		aT = p
		goto f
	}
	ZG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	ZH = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ZH)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(bY)+64)) = jX
	Bw = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Bw {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = Bw + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = br
	Bx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bx {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = Bx + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ap
	By = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < By {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = By + 1
id:
	Bz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bz {
		goto eh
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = BA
	if BA != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
eh:
	BB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < BB {
		goto ei
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = BC
	if BC != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ei:
	ZI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ZJ = m.G9
	ZK = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[378])))
	if ZI != ZJ {
		goto ie
	}
	ZL = m.Env.PyDict_SetItem(m, i, BD, bY)
	a = m.M
	BE = ZL
ig:
	BF = 0
	if BF <= BE {
		goto ih
	}
	fh = 878
	fi = bY
	fj = BF
	goto S
ie:
	ZM = m.Env.PyObject_SetItem(m, i, BD, bY)
	a = m.M
	BE = ZM
	goto ig
ih:
	BG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < BG {
		goto ej
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = BH
	if BH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ej:
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		hM = 0
		G = r
		H = b
		I = 911
		J = hM
		K = hM
		L = q
		N = hM
		O = hM
		P = i
		Q = p
		goto d
	}
	BI = 0
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[357])))
	ZP = m.G5
	ZQ = m.Env.PyDict_SetItem(m, bZ, ZO, ZP)
	a = m.M
	if ZQ < BI {
		goto bG
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		goto bG
	}
	BJ = 0
	BK = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[295])))
	ZS = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[296])))
	ZT = m.Env.PyDict_SetItem(m, aq, ZR, ZS)
	a = m.M
	if ZT < BJ {
		d9 = BJ
		goto N
	}
	BL = 0
	BM = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[367])))
	ZV = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[368])))
	ZW = m.Env.PyDict_SetItem(m, aq, ZU, ZV)
	a = m.M
	if ZW < BL {
		d9 = BL
		goto N
	}
	BN = 0
	BO = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[344])))
	ZY = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[296])))
	ZZ = m.Env.PyDict_SetItem(m, aq, ZX, ZY)
	a = m.M
	if ZZ < BN {
		d9 = BN
		goto N
	}
	BP = 0
	BQ = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[345])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[296])))
	Z2 = m.Env.PyDict_SetItem(m, aq, Z0, Z1)
	a = m.M
	if Z2 < BP {
		d9 = BP
		goto N
	}
	BR = 0
	BS = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[357])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[358])))
	Z5 = m.Env.PyDict_SetItem(m, aq, Z3, Z4)
	a = m.M
	if Z5 < BR {
		d9 = BR
		goto N
	}
	BT = 0
	BU = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[301])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[253])))
	Z8 = m.Env.PyDict_SetItem(m, aq, Z6, Z7)
	a = m.M
	if Z8 < BT {
		d9 = BT
		goto N
	}
	BV = 0
	BW = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[302])))
	aaa = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[382])))
	aab = m.Env.PyDict_SetItem(m, aq, Z9, aaa)
	a = m.M
	if aab < BV {
		d9 = BV
		goto N
	}
	gw = m.G1
	BX = 0
	aac = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[417])))
	aad = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[288])))
	aae = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[228])))
	aaf = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[418])))
	b0 = Fn10073(m, gw+786352, BX, aac, BX, aad, aae, aaf)
	a = m.M
	if b0 == 0 {
		j5 = 911
		j6 = bZ
		j7 = aq
		goto ax
	}
	aag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	aah = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b0)+64)) = jY
	BY = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < BY {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = BY + 1
ii:
	*(*int32)(unsafe.Add(a, uint32(b0)+68)) = bZ
	BZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < BZ {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = BZ + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = aq
	B0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < B0 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = B0 + 1
ik:
	B1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < B1 {
		goto ek
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = B2
	if B2 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ek:
	B3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < B3 {
		goto el
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = B4
	if B4 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
el:
	aai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aaj = m.G9
	aak = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[385])))
	if aai != aaj {
		goto il
	}
	aal = m.Env.PyDict_SetItem(m, i, B5, b0)
	a = m.M
	B6 = aal
im:
	B7 = 0
	if B7 <= B6 {
		goto in
	}
	gI = 911
	gJ = B7
	gK = q
	gL = b0
	gM = i
	gN = p
	goto X
il:
	aam = m.Env.PyObject_SetItem(m, i, B5, b0)
	a = m.M
	B6 = aam
	goto im
in:
	B8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < B8 {
		goto em
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = B9
	if B9 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
em:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		hN = 0
		G = r
		H = b
		I = 944
		J = hN
		K = hN
		L = q
		N = hN
		O = hN
		P = i
		Q = p
		goto d
	}
	Ca = 0
	aan = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[357])))
	aap = m.G5
	aaq = m.Env.PyDict_SetItem(m, b1, aao, aap)
	a = m.M
	if aaq < Ca {
		goto bH
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		goto bH
	}
	Cb = 0
	Cc = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[295])))
	aas = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[296])))
	aat = m.Env.PyDict_SetItem(m, ar, aar, aas)
	a = m.M
	if aat < Cb {
		d8 = Cb
		goto O
	}
	Cd = 0
	Ce = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[367])))
	aav = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[368])))
	aaw = m.Env.PyDict_SetItem(m, ar, aau, aav)
	a = m.M
	if aaw < Cd {
		d8 = Cd
		goto O
	}
	Cf = 0
	Cg = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[344])))
	aay = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[296])))
	aaz = m.Env.PyDict_SetItem(m, ar, aax, aay)
	a = m.M
	if aaz < Cf {
		d8 = Cf
		goto O
	}
	Ch = 0
	Ci = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[345])))
	aaB = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[296])))
	aaC = m.Env.PyDict_SetItem(m, ar, aaA, aaB)
	a = m.M
	if aaC < Ch {
		d8 = Ch
		goto O
	}
	Cj = 0
	Ck = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[357])))
	aaE = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[358])))
	aaF = m.Env.PyDict_SetItem(m, ar, aaD, aaE)
	a = m.M
	if aaF < Cj {
		d8 = Cj
		goto O
	}
	Cl = 0
	Cm = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[301])))
	aaH = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[253])))
	aaI = m.Env.PyDict_SetItem(m, ar, aaG, aaH)
	a = m.M
	if aaI < Cl {
		d8 = Cl
		goto O
	}
	Cn = 0
	Co = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[302])))
	aaK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[264])))
	aaL = m.Env.PyDict_SetItem(m, ar, aaJ, aaK)
	a = m.M
	if aaL < Cn {
		d8 = Cn
		goto O
	}
	gx = m.G1
	Cp = 0
	aaM = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[419])))
	aaN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[288])))
	aaO = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[228])))
	aaP = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[420])))
	b2 = Fn10073(m, gx+786368, Cp, aaM, Cp, aaN, aaO, aaP)
	a = m.M
	if b2 == 0 {
		aN = 944
		aO = 0
		aP = q
		aQ = b1
		aR = ar
		aS = i
		aT = p
		goto f
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	aaR = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b2)+64)) = jZ
	Cq = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < Cq {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = Cq + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b2)+68)) = b1
	Cr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Cr {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = Cr + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = ar
	Cs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Cs {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = Cs + 1
iq:
	Ct = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < Ct {
		goto en
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = Cu
	if Cu != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
en:
	Cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Cv {
		goto eo
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Cw
	if Cw != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
eo:
	aaS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aaT = m.G9
	aaU = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[388])))
	if aaS != aaT {
		goto ir
	}
	aaV = m.Env.PyDict_SetItem(m, i, Cx, b2)
	a = m.M
	Cy = aaV
is:
	Cz = 0
	if Cz <= Cy {
		goto it
	}
	fh = 944
	fi = b2
	fj = Cz
	goto S
ir:
	aaW = m.Env.PyObject_SetItem(m, i, Cx, b2)
	a = m.M
	Cy = aaW
	goto is
it:
	CA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < CA {
		goto ep
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = CB
	if CB != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ep:
	aaX = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(aaX)+uint32(_consts[287])))
	d6 = Fn10074(m, q, aaY, p, i)
	a = m.M
	if d6 == 0 {
		kh = hG
		ki = q
		kj = 0
		kk = i
		kl = p
		goto au
	}
	aaZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	CC = 0
	CD = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[228])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[287])))
	aa2 = m.Env.PyDict_SetItem(m, aa0, aa1, d6)
	a = m.M
	if aa2 < CC {
		fh = hG
		fi = d6
		fj = CC
		goto S
	}
	CE = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CE {
		goto eq
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CF
	if CF != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
eq:
	CG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < CG {
		goto er
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = CH
	if CH != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
er:
	CI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < CI {
		goto es
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = CJ
	if CJ != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
es:
	CK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < CK {
		goto et
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = CL
	if CL != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
et:
	CM = 978
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[279])))
	gy = Fn10067(m, aa4)
	a = m.M
	if gy == 0 {
		j = 1
		g = b
		k = CM
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	e8 = Fn10068(m, gy, b+52, -2147483648, 0)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < CN {
		goto eu
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = CO
	if CO != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
eu:
	if e8 == 0 {
		j = 1
		g = b
		k = CM
		goto a
	}
	CP = 0
	CQ = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[228])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[421])))
	aa7 = m.Env.PyDict_SetItem(m, aa5, aa6, e8)
	a = m.M
	if !(CP <= aa7) {
		c1 = r
		c2 = b
		c3 = 978
		c4 = CP
		c5 = 0
		c6 = e8
		goto Q
	}
	CR = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < CR {
		goto ev
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = CS
	if CS != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ev:
	CT = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[228])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[422])))
	aba = m.G5
	abb = m.Env.PyDict_SetItem(m, aa8, aa9, aba)
	a = m.M
	if !(0 <= abb) {
		j = 1
		g = b
		k = 979
		goto a
	}
	CU = 980
	abc = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[312])))
	gz = Fn10067(m, abd)
	a = m.M
	if gz == 0 {
		j = 1
		g = b
		k = CU
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	e9 = Fn10068(m, gz, b+52, -2147483648, 0)
	a = m.M
	CV = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < CV {
		goto ew
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = CW
	if CW != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
ew:
	if e9 == 0 {
		j = 1
		g = b
		k = CU
		goto a
	}
	CX = 0
	CY = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[228])))
	abf = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[423])))
	abg = m.Env.PyDict_SetItem(m, abe, abf, e9)
	a = m.M
	if !(CX <= abg) {
		c1 = r
		c2 = b
		c3 = 980
		c4 = CX
		c5 = 0
		c6 = e9
		goto Q
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < CZ {
		goto ex
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = C0
	if C0 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ex:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		j = 1
		g = b
		k = 983
		goto a
	}
	d7 = 983
	C1 = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[295])))
	abi = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[296])))
	abj = m.Env.PyDict_SetItem(m, U, abh, abi)
	a = m.M
	if abj < 0 {
		cB = d7
		cC = U
		goto q
	}
	C2 = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[297])))
	abl = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[296])))
	abm = m.Env.PyDict_SetItem(m, U, abk, abl)
	a = m.M
	if abm < 0 {
		cB = d7
		cC = U
		goto q
	}
	C3 = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[319])))
	abo = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[424])))
	abp = m.Env.PyDict_SetItem(m, U, abn, abo)
	a = m.M
	if abp < 0 {
		cB = d7
		cC = U
		goto q
	}
	C4 = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[299])))
	abr = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[298])))
	abs = m.Env.PyDict_SetItem(m, U, abq, abr)
	a = m.M
	if abs < 0 {
		cB = d7
		cC = U
		goto q
	}
	C5 = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[300])))
	abu = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[283])))
	abv = m.Env.PyDict_SetItem(m, U, abt, abu)
	a = m.M
	if abv < 0 {
		cB = d7
		cC = U
		goto q
	}
	C6 = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[302])))
	abx = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[303])))
	aby = m.Env.PyDict_SetItem(m, U, abw, abx)
	a = m.M
	if aby < 0 {
		cB = d7
		cC = U
		goto q
	}
	gA = m.G1
	j0 = 0
	abz = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[307])))
	abA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[288])))
	abB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[228])))
	abC = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[425])))
	cW = Fn10073(m, gA+786384, j0, abz, j0, abA, abB, abC)
	a = m.M
	if cW == j0 {
		cB = d7
		cC = U
		goto q
	}
	abD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	abE = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(cW)+64)) = j1
	C7 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < C7 {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = C7 + 1
iu:
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = U
	gB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gB + 1
	if gB == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	C8 = 0
	C9 = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[228])))
	abG = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[307])))
	abH = m.Env.PyDict_SetItem(m, abF, abG, cW)
	a = m.M
	if !(C8 <= abH) {
		kI = 983
		kJ = cW
		kK = C8
		goto ao
	}
	Da = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Da {
		goto ey
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Db
	if Db != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ey:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf == 0 {
		j = 1
		g = b
		k = 1002
		goto a
	}
	Dc = 0
	hO = 1002
	Dd = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[319])))
	abJ = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[293])))
	abK = m.Env.PyDict_SetItem(m, bf, abI, abJ)
	a = m.M
	if abK < Dc {
		fb = hO
		fc = bf
		fd = Dc
		goto W
	}
	De = 0
	Df = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[427])))
	abM = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[326])))
	abN = m.Env.PyDict_SetItem(m, bf, abL, abM)
	a = m.M
	if abN < De {
		fb = hO
		fc = bf
		fd = De
		goto W
	}
	Dg = 0
	Dh = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[302])))
	abP = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[313])))
	abQ = m.Env.PyDict_SetItem(m, bf, abO, abP)
	a = m.M
	if abQ < Dg {
		fb = hO
		fc = bf
		fd = Dg
		goto W
	}
	hP = 0
	gC = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[428])))
	abS = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[288])))
	abT = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[228])))
	abU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[429])))
	dk = Fn10073(m, gC+786400, hP, abR, hP, abS, abT, abU)
	a = m.M
	if dk == hP {
		fb = hO
		fc = bf
		fd = hP
		goto W
	}
	abV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = bf
	gD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gD + 1
	if gD == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gD
	if gD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	Di = 0
	Dj = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[228])))
	abX = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[428])))
	abY = m.Env.PyDict_SetItem(m, abW, abX, dk)
	a = m.M
	if !(Di <= abY) {
		c1 = r
		c2 = b
		c3 = 1002
		c4 = Di
		c5 = 0
		c6 = dk
		goto Q
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Dk {
		goto ez
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Dl
	if Dl != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ez:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		j = 1
		g = b
		k = 1016
		goto a
	}
	j2 = 1016
	Dm = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[319])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[293])))
	ab1 = m.Env.PyDict_SetItem(m, b3, abZ, ab0)
	a = m.M
	if ab1 < 0 {
		cB = j2
		cC = b3
		goto q
	}
	Dn = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[302])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[313])))
	ab4 = m.Env.PyDict_SetItem(m, b3, ab2, ab3)
	a = m.M
	if ab4 < 0 {
		cB = j2
		cC = b3
		goto q
	}
	gE = m.G1
	j3 = 0
	ab5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[430])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[288])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[228])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[431])))
	dl = Fn10073(m, gE+786416, j3, ab5, j3, ab6, ab7, ab8)
	a = m.M
	if dl == j3 {
		cB = j2
		cC = b3
		goto q
	}
	ab9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = b3
	gF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF + 1
	if gF == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aO:
	Do = 0
	Dp = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[228])))
	acb = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[430])))
	acc = m.Env.PyDict_SetItem(m, aca, acb, dl)
	a = m.M
	if !(Do <= acc) {
		kI = 1016
		kJ = dl
		kK = Do
		goto ao
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Dq {
		goto eA
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Dr
	if Dr != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
eA:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		j = 1
		g = b
		k = 1025
		goto a
	}
	Ds = 0
	Dt = 1025
	Du = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[302])))
	ace = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[293])))
	acf = m.Env.PyDict_SetItem(m, cX, acd, ace)
	a = m.M
	if acf < Ds {
		fb = Dt
		fc = cX
		fd = Ds
		goto W
	}
	hQ = 0
	gG = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[432])))
	ach = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[288])))
	aci = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[228])))
	acj = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[433])))
	dm = Fn10073(m, gG+786432, hQ, acg, hQ, ach, aci, acj)
	a = m.M
	if dm == hQ {
		fb = Dt
		fc = cX
		fd = hQ
		goto W
	}
	ack = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = cX
	gH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gH + 1
	if gH == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aP:
	Dv = 0
	Dw = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[228])))
	acm = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[432])))
	acn = m.Env.PyDict_SetItem(m, acl, acm, dm)
	a = m.M
	if !(Dv <= acn) {
		c1 = r
		c2 = b
		c3 = 1025
		c4 = Dv
		c5 = 0
		c6 = dm
		goto Q
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Dx {
		goto eB
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Dy
	if Dy != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
eB:
	fa = m.Env.PyDict_New(m)
	a = m.M
	if fa == 0 {
		goto n
	}
	Dz = 0
	DA = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[228])))
	acp = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[434])))
	acq = m.Env.PyDict_SetItem(m, aco, acp, fa)
	a = m.M
	if !(Dz <= acq) {
		c1 = r
		c2 = b
		c3 = 1
		c4 = Dz
		c5 = 0
		c6 = fa
		goto Q
	}
	DB = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < DB {
		c7 = b
		goto s
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = DC
	if DC != 0 {
		c7 = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	c7 = b
	goto s
eG:
	acy = m.Env.PyErr_Occurred(m)
	a = m.M
	if acy != 0 {
		c7 = g
		goto s
	}
	acz = m.G1
	acA = m.G3
	acB = *(*int32)(unsafe.Add(a, uint32(acA)))
	m.Env.PyErr_SetString(m, acB, acz+46588)
	a = m.M
	c7 = g
	goto s
eI:
	Fy = 0
	goto eJ
}
