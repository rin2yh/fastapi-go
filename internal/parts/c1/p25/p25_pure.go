//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p24"
	"unsafe"
)

func Fn314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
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
	eF = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[0]))) = l0
	dm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1]))) = dm
	dH = 0
	if dm != 0 {
		goto bJ
	}
	e = dH
	f = 1
a:
	Fq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[0])))
	if pV == 0 {
		goto bK
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[1])))
	if e^1|base.B2i32(Fs == 0) != 0 {
		dG = pV
		goto bL
	}
	eD = m.G1
	Fn2591(m, eD+72259, f, eD+2886)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[0])))
	if pW == 0 {
		goto h
	}
	dG = pW
bL:
	Ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[0]))) = 0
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
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, p4, p2+105139)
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
	eK = m.Env.PyImport_AddModuleRef(m, eJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2]))) = eK
	if eK == 0 {
		e = dH
		f = 1
		goto a
	}
	eL = m.G1
	eM = m.Env.PyImport_AddModuleRef(m, eL+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[3]))) = eM
	if eM == 0 {
		e = dH
		f = 1
		goto a
	}
	eN = 0
	dI = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[0])))
	p6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	p7 = m.Env.PyObject_SetAttrString(m, p5, dI+88099, p6)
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
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dK + 72264
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dK + 57703
	eP = v + 48
	p9 = m.Env.PyOS_snprintf(m, eP, int32(200), dK+79118, v+eO)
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
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[4]))) = eS
	if eS == 0 {
		e = eR
		f = 1
		goto a
	}
	eT = 0
	eU = m.G1
	eV = m.Env.PyBytes_FromStringAndSize(m, eU+106951, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5]))) = eV
	if eV == 0 {
		e = eT
		f = 1
		goto a
	}
	eW = 0
	eX = m.G1
	eY = m.Env.PyUnicode_FromStringAndSize(m, eX+106951, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[6]))) = eY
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
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(qc+230880+dN))))
	bB = e0
	dn = qd | 65280
	bf = dN + 1
bR:
	if dn&1 == 0 {
		goto bS
	}
	qe = m.G1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+230880+bf))))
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
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(qj+229008+dr))))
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
	e3 = qg + 230880 + bf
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
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh+230880+bf+2))))
	dP = bf + 3
	do = qi
	dQ = b2<<7&16256 + dO
	goto w
bV:
	Fn = m.G1
	Fo = m.G6
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	m.Env.PyErr_SetString(m, Fp, Fn+77622)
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
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(fb+230592+du+288))))
	fc = qn & 511
	fd = m.Env.PyBytes_FromStringAndSize(m, b1+dV, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb+926516+du+2436))) = fd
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
	*(*int32)(unsafe.Add(a, uint32(qm+926516+dr+572))) = dt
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo+926516+dY)))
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
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[7]))) = fk
	if fk == L {
		e = L
		f = dZ
		goto a
	}
	qs = m.G1
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[8]))) = fl
	if fl == 0 {
		e = L
		f = dZ
		goto a
	}
	R = 1
	qt = m.G1
	fm = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[9]))) = fm
	if fm == 0 {
		e = L
		f = R
		goto a
	}
	qu = m.G1
	fn = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[10]))) = fn
	if fn == 0 {
		e = L
		f = R
		goto a
	}
	qv = m.G1
	fo = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[11]))) = fo
	if fo == 0 {
		e = L
		f = R
		goto a
	}
	qw = m.G1
	fp = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[12]))) = fp
	if fp == 0 {
		e = L
		f = R
		goto a
	}
	qx = m.G1
	fq = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[13]))) = fq
	if fq == 0 {
		e = L
		f = R
		goto a
	}
	qy = m.G1
	fr = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[14]))) = fr
	if fr == 0 {
		e = L
		f = R
		goto a
	}
	qz = m.G1
	fs = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[15]))) = fs
	if fs == 0 {
		e = L
		f = R
		goto a
	}
	qA = m.G1
	ft = m.Env.PyLong_FromLong(m, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[16]))) = ft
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
	fw = Fn2569(m, 0, fv+739792, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[17]))) = fw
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
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[17])))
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
	fB = Fn2569(m, fz, fA+739880, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[18]))) = fB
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
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[19])))
	if qL == 0 {
		goto cb
	}
	d1 = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[0])))
	qN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[20])))
	qO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[21])))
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
	qR = m.Env.PyDict_GetItemString(m, d2, qQ+72264)
	a = m.M
	if qR != 0 {
		goto cc
	}
	fC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[0])))
	qT = m.Env.PyDict_SetItemString(m, d2, fC+72264, qS)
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
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[17])))
	fz = qH
	goto y
cd:
	fD = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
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
	q5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[24])))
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
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[25])))
	bD = Fn2580(m, q9, d3, d3)
	a = m.M
	if bD == 0 {
		e = N
		f = 9
		goto a
	}
	fI = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[1])))
	rb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[25])))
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
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[26])))
	bE = Fn2580(m, re, d4, d4)
	a = m.M
	if bE == 0 {
		e = N
		f = 10
		goto a
	}
	fL = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	rg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[26])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[27])))
	bF = Fn2580(m, rj, dv, dv)
	a = m.M
	if bF == 0 {
		e = N
		f = 11
		goto a
	}
	fO = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	rl = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[27])))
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
	rn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	O = Fn2580(m, rp, v+48, 2)
	a = m.M
	if O == 0 {
		e = N
		f = 12
		goto a
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[29])))
	dw = 12
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[28])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[1])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[1])))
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
	rw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[32])))
	bg = Fn2580(m, rx, v+48, 1)
	a = m.M
	if bg == 0 {
		e = 1
		f = 15
		goto a
	}
	f3 = 15
	ry = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[31])))
	bI = Fn2581(m, bg, f4)
	a = m.M
	if bI == 0 {
		bT = f3
		bU = bg
		goto k
	}
	f5 = 0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[1])))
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
	rC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[32])))
	bh = Fn2580(m, rD, v+48, 1)
	a = m.M
	if bh == 0 {
		e = 1
		f = 16
		goto a
	}
	gb = 16
	rE = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[33])))
	bJ = Fn2581(m, bh, gc)
	a = m.M
	if bJ == 0 {
		bT = gb
		bU = bh
		goto k
	}
	gd = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[1])))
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
	rI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[35])))
	bi = Fn2580(m, rJ, v+48, 1)
	a = m.M
	if bi == 0 {
		e = 1
		f = 17
		goto a
	}
	gj = 17
	rK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[34])))
	bK = Fn2581(m, bi, gk)
	a = m.M
	if bK == 0 {
		bT = gj
		bU = bi
		goto k
	}
	gl = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[1])))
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
	rO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[32])))
	bj = Fn2580(m, rP, v+48, 1)
	a = m.M
	if bj == 0 {
		e = 1
		f = 18
		goto a
	}
	gs = 18
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[36])))
	bL = Fn2581(m, bj, rR)
	a = m.M
	if bL == 0 {
		bT = gs
		bU = bj
		goto k
	}
	gt = 0
	gu = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	rT = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[37])))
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
	rV = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[39])))
	bk = Fn2580(m, rW, v+48, 1)
	a = m.M
	if bk == 0 {
		e = 1
		f = 19
		goto a
	}
	gA = 19
	rX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[38])))
	bM = Fn2581(m, bk, gB)
	a = m.M
	if bM == 0 {
		bT = gA
		bU = bk
		goto k
	}
	gC = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[1])))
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
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[37])))
	at = Fn2582(m, r2)
	a = m.M
	if at == 0 {
		e = 1
		f = 20
		goto a
	}
	r3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[40])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[1])))
	r8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	sb = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[41])))
	sc = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	sd = m.Env.PyDict_SetItem(m, sa, sb, sc)
	a = m.M
	if !(0 <= sd) {
		e = 1
		f = 22
		goto a
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[26])))
	au = Fn2582(m, sf)
	a = m.M
	if au == 0 {
		goto D
	}
	sg = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[43])))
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[44])))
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
	sm = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[1])))
	sn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[45])))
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
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[46])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[47])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48])))
	bm = Fn2584(m, b4+738656, sp, sq, sr, ss)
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
	su = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[1])))
	sv = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[46])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	sy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	av = Fn2584(m, b5+738672, sx, sy, sz, sA)
	a = m.M
	if av == 0 {
		e = 1
		f = 39
		goto a
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	sC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = d7
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
cm:
	g4 = 0
	g5 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[1])))
	sE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[49])))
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
	sG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[52])))
	sH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[47])))
	sI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[53])))
	bn = Fn2584(m, b6+738688, sG, sH, sI, sJ)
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
	sL = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[52])))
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
	sO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[54])))
	sP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[47])))
	sQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	sR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	bo = Fn2584(m, b7+738704, sO, sP, sQ, sR)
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
	sT = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	sU = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[54])))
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
	sW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[56])))
	sX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[47])))
	sY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	bp = Fn2584(m, b8+738720, sW, sX, sY, sZ)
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
	s1 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	s2 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[56])))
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
	s4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[4])))
	hl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[22])))
	s5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[47])))
	s6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	b = Fn2585(m, hk, s4, hl, hl, s5, s6)
	a = m.M
	if b == 0 {
		e = 1
		f = 141
		goto a
	}
	dy = 156
	b9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[59])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	ta = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[60])))
	J = Fn2584(m, b9+738736, s7, s8, s9, ta)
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
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[61])))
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
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[34])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[62])))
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
	tn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[63])))
	to = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[47])))
	tp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	tq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[64])))
	aw = Fn2584(m, ca+738752, tn, to, tp, tq)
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
	hu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[65])))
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
	tx = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[66])))
	ty = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[47])))
	tz = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	tA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	S = Fn2584(m, cb+738768, tx, ty, tz, tA)
	a = m.M
	if S == 0 {
		k = hz
		goto b
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	tC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[68])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[69])))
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
	tI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[70])))
	tJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[47])))
	tK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	tL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71])))
	ax = Fn2584(m, cc+738784, tI, tJ, tK, tL)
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
	hH = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[72])))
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
	tS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	tT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[47])))
	tU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	tV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	T = Fn2584(m, cd+738800, tS, tT, tU, tV)
	a = m.M
	if T == 0 {
		k = hM
		goto b
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	tX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[75])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[76])))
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
	t3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[77])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[47])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	t6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[78])))
	ay = Fn2584(m, ce+738816, t3, t4, t5, t6)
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
	hU = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[79])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[80])))
	ue = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	uf = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	ug = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[81])))
	az = Fn2584(m, cf+738832, ud, ue, uf, ug)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[82])))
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
	un = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	uo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[47])))
	up = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	uq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[84])))
	aA = Fn2584(m, cg+738848, un, uo, up, uq)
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
	h6 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[85])))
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
	ux = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	uy = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[47])))
	uz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	uA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	aB = Fn2584(m, ch+738864, ux, uy, uz, uA)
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
	ic = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[88])))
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
	uH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[89])))
	uI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[47])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	uK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[90])))
	U = Fn2584(m, ci+738880, uH, uI, uJ, uK)
	a = m.M
	if U == 0 {
		k = ii
		goto b
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	uM = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[91])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[92])))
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
	uS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[93])))
	uT = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[47])))
	uU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	uV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94])))
	V = Fn2584(m, cj+738896, uS, uT, uU, uV)
	a = m.M
	if V == 0 {
		k = ip
		goto b
	}
	uW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	uX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[95])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[96])))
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
	u3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[97])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[47])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	u6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	aC = Fn2584(m, ck+738912, u3, u4, u5, u6)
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
	ix = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[99])))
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
	vd = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[100])))
	ve = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[47])))
	vf = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	vg = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[101])))
	aD = Fn2584(m, cl+738928, vd, ve, vf, vg)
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
	iD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[102])))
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
	vn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[103])))
	vo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47])))
	vp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104])))
	aE = Fn2584(m, cm+738944, vn, vo, vp, vq)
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
	iJ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[105])))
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
	vx = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	vy = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[47])))
	vz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	vA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[107])))
	aF = Fn2584(m, cn+738960, vx, vy, vz, vA)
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
	iP = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[108])))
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
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[109])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[47])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	vK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[110])))
	aG = Fn2584(m, co+738976, vH, vI, vJ, vK)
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
	iV = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[111])))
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
	vR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[112])))
	vS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[47])))
	vT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	vU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	aH = Fn2584(m, cp+738992, vR, vS, vT, vU)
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
	i1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[114])))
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
	v1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[115])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[47])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[116])))
	aI = Fn2584(m, cq+739008, v1, v2, v3, v4)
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
	i7 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[117])))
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
	wb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[118])))
	wc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[47])))
	wd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	we = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[119])))
	aJ = Fn2584(m, cr+739024, wb, wc, wd, we)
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
	jd = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[120])))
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
	wl = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	wm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[47])))
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[122])))
	aK = Fn2584(m, cs+739040, wl, wm, wn, wo)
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
	jj = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[123])))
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
	wv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[124])))
	ww = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[47])))
	wx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	wy = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[125])))
	aL = Fn2584(m, ct+739056, wv, ww, wx, wy)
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
	jp = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[126])))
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
	wF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[127])))
	wG = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47])))
	wH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	wI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128])))
	aM = Fn2584(m, cu+739072, wF, wG, wH, wI)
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
	jv = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[129])))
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
	wP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[130])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[47])))
	wR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	wS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[131])))
	W = Fn2584(m, cv+739088, wP, wQ, wR, wS)
	a = m.M
	if W == 0 {
		k = jA
		goto b
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	wU = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[95])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[132])))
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
	w0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[133])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[47])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[134])))
	aN = Fn2584(m, cw+739104, w0, w1, w2, w3)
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
	jI = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[135])))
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
	xa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[136])))
	xb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[47])))
	xc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	xd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[137])))
	aO = Fn2584(m, cx+739120, xa, xb, xc, xd)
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
	jO = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[138])))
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
	xk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[139])))
	xl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	xm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	xn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	X = Fn2584(m, cy+739136, xk, xl, xm, xn)
	a = m.M
	if X == 0 {
		k = jT
		goto b
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	xp = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[95])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[141])))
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
	xv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[142])))
	xw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[47])))
	xx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	xy = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[143])))
	aP = Fn2584(m, cz+739152, xv, xw, xx, xy)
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
	j1 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[144])))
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
	xF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[145])))
	xG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[47])))
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[146])))
	aQ = Fn2584(m, cA+739168, xF, xG, xH, xI)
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
	j7 = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[147])))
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
	xP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[148])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[47])))
	xR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	xS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[149])))
	aR = Fn2584(m, cB+739184, xP, xQ, xR, xS)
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
	kd = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[150])))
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
	xZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[151])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[47])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[1])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[152])))
	aS = Fn2584(m, cC+739200, xZ, x0, x1, x2)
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
	kj = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[153])))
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
	x9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[154])))
	ya = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[47])))
	yb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	yc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[155])))
	aT = Fn2584(m, cD+739216, x9, ya, yb, yc)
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
	kp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[156])))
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
	yj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[157])))
	yk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[47])))
	yl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	ym = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[158])))
	aU = Fn2584(m, cE+739232, yj, yk, yl, ym)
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
	kv = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[159])))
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
	yt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	yu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[47])))
	yv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	yw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	aV = Fn2584(m, cF+739248, yt, yu, yv, yw)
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
	kB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[162])))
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
	yD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[163])))
	yE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[47])))
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[164])))
	aW = Fn2584(m, cG+739264, yD, yE, yF, yG)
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
	kH = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[165])))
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
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[166])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[167])))
	Y = Fn2584(m, cH+739280, yN, yO, yP, yQ)
	a = m.M
	if Y == 0 {
		k = kM
		goto b
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	yS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[168])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[169])))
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
	yY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[170])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[47])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[171])))
	Z = Fn2584(m, cI+739296, yY, yZ, y0, y1)
	a = m.M
	if Z == 0 {
		k = kT
		goto b
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	y3 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[168])))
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
	kV = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[172])))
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
	y9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[173])))
	za = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[47])))
	zb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	zc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[174])))
	aa = Fn2584(m, cJ+739312, y9, za, zb, zc)
	a = m.M
	if aa == 0 {
		k = k0
		goto b
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ze = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[175])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[176])))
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
	zk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[177])))
	zl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[47])))
	zm = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	zn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[178])))
	ab = Fn2584(m, cK+739328, zk, zl, zm, zn)
	a = m.M
	if ab == 0 {
		k = k7
		goto b
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	zp = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[179])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[180])))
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
	zv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[181])))
	zw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[47])))
	zx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	zy = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[182])))
	ac = Fn2584(m, cL+739344, zv, zw, zx, zy)
	a = m.M
	if ac == 0 {
		k = le
		goto b
	}
	zz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[183])))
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
	lg = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[184])))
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
	zG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[185])))
	zH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[47])))
	zI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[186])))
	ad = Fn2584(m, cM+739360, zG, zH, zI, zJ)
	a = m.M
	if ad == 0 {
		k = ll
		goto b
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zL = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[95])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[187])))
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
	zR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[188])))
	zS = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47])))
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[189])))
	ae = Fn2584(m, cN+739376, zR, zS, zT, zU)
	a = m.M
	if ae == 0 {
		k = ls
		goto b
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[95])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[190])))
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
	z2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[191])))
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[47])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[192])))
	aX = Fn2584(m, cO+739392, z2, z3, z4, z5)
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
	lA = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[193])))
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
	Ac = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[194])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[47])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[195])))
	af = Fn2584(m, cP+739408, Ac, Ad, Ae, Af)
	a = m.M
	if af == 0 {
		k = lF
		goto b
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	Ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[95])))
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
	lH = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[196])))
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
	An = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[197])))
	Ao = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[198])))
	ag = Fn2584(m, cQ+739424, An, Ao, Ap, Aq)
	a = m.M
	if ag == 0 {
		k = lM
		goto b
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	As = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[95])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[199])))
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
	Ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[200])))
	Az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[47])))
	AA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	AB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[201])))
	aY = Fn2584(m, cR+739440, Ay, Az, AA, AB)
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
	lU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[202])))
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
	AI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = AI
	l1 = 986
	en = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[204])))
	bq = Fn2580(m, AJ, v+48, 1)
	a = m.M
	if bq == en {
		pn = l1
		po = en
		pp = b
		goto E
	}
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[203])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[203])))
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
	A2 = m.Env.PyDict_SetItemString(m, c, A1+88431, z)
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
	A3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[205])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[47])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[206])))
	P = Fn2584(m, cS+739456, A3, A4, A5, A6)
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
	AR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[4])))
	AS = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[22])))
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
	AV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1])))
	AW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[22])))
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
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[22])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[207])))
	A0 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[47])))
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
	Fh = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	Fi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[23])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[95])))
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
	mB = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[62])))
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
	Bf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[208])))
	Bg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[47])))
	Bh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	Bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[209])))
	Q = Fn2584(m, cT+739472, Bf, Bg, Bh, Bi)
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
	eq = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[210])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[69])))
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
	Br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[211])))
	Bs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	Bu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[212])))
	aZ = Fn2584(m, cU+739488, Br, Bs, Bt, Bu)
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
	mM = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[65])))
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
	BB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[213])))
	BC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[47])))
	BD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	BE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[214])))
	a0 = Fn2584(m, cV+739504, BB, BC, BD, BE)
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
	mR = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[215])))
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
	BL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[216])))
	BM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[47])))
	BN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	BO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[217])))
	a1 = Fn2584(m, cW+739520, BL, BM, BN, BO)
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
	mW = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[218])))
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
	BV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[219])))
	BW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	BX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	BY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[220])))
	ah = Fn2584(m, cX+739536, BV, BW, BX, BY)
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
	er = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[221])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[222])))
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
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[223])))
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
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[224])))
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
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[225])))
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
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[226])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[227])))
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
	Cn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[228])))
	Co = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[47])))
	Cp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	Cq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[229])))
	a2 = Fn2584(m, cY+739552, Cn, Co, Cp, Cq)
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
	nh = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[230])))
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
	Cx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[231])))
	Cy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[47])))
	Cz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	CA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[232])))
	a3 = Fn2584(m, cZ+739568, Cx, Cy, Cz, CA)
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
	nm = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[233])))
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
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[234])))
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
	CL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[235])))
	CM = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47])))
	CN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	CO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[236])))
	aj = Fn2584(m, c0+739584, CL, CM, CN, CO)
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
	nr = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[237])))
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
	CW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[234])))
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
	CZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[238])))
	C0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[47])))
	C1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	C2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[239])))
	al = Fn2584(m, c2+739600, CZ, C0, C1, C2)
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
	nw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[240])))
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
	C9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[241])))
	Da = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[47])))
	Db = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	Dc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[242])))
	a4 = Fn2584(m, c4+739616, C9, Da, Db, Dc)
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
	nB = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[243])))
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
	Dj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[244])))
	Dk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	Dl = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	Dm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[245])))
	am = Fn2584(m, c5+739632, Dj, Dk, Dl, Dm)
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
	eu = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[95])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[246])))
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
	Du = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[247])))
	Dv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47])))
	Dw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	Dx = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[248])))
	an = Fn2584(m, c6+739648, Du, Dv, Dw, Dx)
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
	ev = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[95])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[249])))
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
	DF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[250])))
	DG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[47])))
	DH = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	DI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[251])))
	ao = Fn2584(m, c7+739664, DF, DG, DH, DI)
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
	ew = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[95])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[252])))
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
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[253])))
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
	DU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[254])))
	DV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[47])))
	DW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	DX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[255])))
	aq = Fn2584(m, c8+739680, DU, DV, DW, DX)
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
	nY = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[256])))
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
	D4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[257])))
	D5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[47])))
	D6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	D7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[258])))
	a5 = Fn2584(m, da+739696, D4, D5, D6, D7)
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
	n3 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[259])))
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
	Ee = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[260])))
	Ef = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[47])))
	Eg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	Eh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[261])))
	a6 = Fn2584(m, db+739712, Ee, Ef, Eg, Eh)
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
	n8 = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[262])))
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
	Eo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[263])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[47])))
	Eq = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	Er = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[264])))
	a7 = Fn2584(m, dc+739728, Eo, Ep, Eq, Er)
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
	od = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[265])))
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
	Ey = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[266])))
	Ez = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	EA = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	EB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[267])))
	a8 = Fn2584(m, dd+739744, Ey, Ez, EA, EB)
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
	oi = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[268])))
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
	EI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[269])))
	EJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[47])))
	EK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	EL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[270])))
	a9 = Fn2584(m, de+739760, EI, EJ, EK, EL)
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
	on = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[271])))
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
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[207])))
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
	EV = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1])))
	EW = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[207])))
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
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[207])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[23])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[47])))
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
	E2 = m.Env.PyDict_SetItemString(m, D, E1+88431, A)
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
	E3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[272])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[47])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	E6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[273])))
	as = Fn2584(m, dg+739776, E3, E4, E5, E6)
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
	oS = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[240])))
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
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[23])))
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
	Fk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[274])))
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
	m.Env.PyErr_SetString(m, Fx, Fv+72259)
	a = m.M
	goto h
bM:
	pZ = 0
	goto bN
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, la, b, lb, ba, bE, bF, cC, bG, lc, ld, le, lf, cD, lg, lh int32
	var li, lj, cE, lk, ll, lm, ln, cF, lo, lp, lq, lr, bH, cG, ls, lt int32
	var cH, lu, lv, lw, lx, bI, cI, ly, lz, bJ, cJ, lA, lB, bK, cK, lC int32
	var lD, cL, lE, lF, lG, lH, cM, lI, lJ, lK, lL, cN, lM, lN, lO, bL int32
	var cO, lP, lQ, cP, lR, lS, lT, lU, bM, cQ, lV, lW, bN, cR, lX, lY int32
	var bO, cS, lZ, l4, cT, l5, l6, l7, l8, cU, l9, ma, mb, mc, cV, md int32
	var me, mf, mg, cW, mh, mi, mj, mk, cX, ml, mm, mn, mo, cY, mp, mq int32
	var mr, ms, cZ, mt, mu, mv, mw, c0, mx, my, mz, mA, c1, mB, mC, mD int32
	var mE, bP, c2, mF, mG, c3, mH, mI, mJ, mK, c4, mL, mM, mN, mO, c5 int32
	var mP, mQ, mR, mS, c6, mT, mU, mV, mW, c7, mX, mY, mZ, m0, c8, m1 int32
	var m2, m3, m4, c9, m5, m6, da, bb, db, bQ, dc, m7, dd, m8, de, bR int32
	var df, m9, dg, na, dh, bS, di, nb, dj, nc, dk, bT, dl, nd, dm, ne int32
	var dn, bU, do, nf, dp, ng, dq, bV, nh, bc, ni, nj, nk, bd, dr, nl int32
	var nm, ds, nn, no, np, nq, dt, nr, ns, nt, nu, du, nv, nw, nx, ny int32
	var bW, dv, nz, nA, dw, nB, nC, nD, nE, bX, dx, nF, nG, bY, dy, nH int32
	var nI, bZ, dz, nJ, nK, dA, nL, nM, nN, nO, dB, nP, nQ, nR, nS, dC int32
	var nT, nU, nV, b0, dD, nW, nX, dE, nY, nZ, n0, n1, b1, dF, n2, n3 int32
	var b2, dG, n4, n5, b3, dH, n6, n7, dI, n8, n9, oa, ob, dJ, oc, od int32
	var oe, of, dK, og, oh, oi, oj, dL, ok, ol, om, on, dM, oo, op, oq int32
	var or, dN, os, ot, ou, ov, dO, ow, ox, oy, oz, dP, oA, oB, oC, oD int32
	var dQ, oE, oF, oG, oH, b4, dR, oI, oJ, dS, oK, oL, oM, oN, dT, oO int32
	var oP, oQ, oR, dU, oS, oT, oU, oV, dV, oW, oX, oY, oZ, dW, o0, o1 int32
	var o2, o3, dX, o4, o5, o6, o7, dY, o8, o9, dZ, be, d0, b5, d1, pa int32
	var d2, pb, d3, b6, d4, pc, d5, pd, d6, b7, d7, pe, d8, pf, d9, b8 int32
	var ea, pg, eb, ph, ec, b9, ed, pi, ee, pj, ef, am, bf, aK, aL, bg int32
	var bh, pk, eg, pl, pm, y, pn, po, eh, aa, ei, ej, ek, pp, pq, pr int32
	var el, em, en, eo, ep, eq, ps, pt, pu, z, er, es, et, eu, ev, ew int32
	var pv, ex, aM, ey, c, pw, ez, px, bi, py, pz, pA, ca, bj, eA, eB int32
	var eC, eD, pB, eE, eF, pC, eG, pD, eH, pE, pF, eI, pG, eJ, pH, eK int32
	var pI, pJ, eL, pK, eM, pL, eN, pM, pN, eO, pO, eP, pP, eQ, pQ, pR int32
	var eR, pS, eS, pT, eT, pU, pV, eU, pW, eV, pX, eW, pY, pZ, eX, p0 int32
	var eY, p1, eZ, p2, p3, e0, p4, e1, p5, e2, p6, p7, e3, p8, e4, p9 int32
	var e5, qa, qb, e6, qc, e7, qd, e8, qe, qf, e9, qg, fa, qh, fb, qi int32
	var qj, fc, qk, fd, ql, fe, qm, qn, ff, qo, fg, qp, fh, qq, qr, fi int32
	var qs, fj, qt, fk, qu, qv, fl, qw, fm, qx, fn, qy, qz, fo, qA, fp int32
	var qB, fq, qC, qD, fr, qE, qF, qG, qH, fs, ft, fu, A, aN, j, qI int32
	var fv, qJ, fw, qK, qL, fx, fy, fz, fA, qM, fB, qN, fC, qO, qP, fD int32
	var qQ, fE, qR, fF, qS, qT, fG, fH, fI, fJ, qU, fK, qV, qW, fL, qX int32
	var fM, qY, fN, qZ, q0, q1, q2, fO, q3, fP, q4, fQ, q5, q6, q7, q8 int32
	var fR, q9, fS, ra, fT, rb, rc, k, rd, re, rf, rg, fU, fV, fW, fX int32
	var fY, rh, ri, rj, fZ, rk, f0, rl, rm, l, f1, rn, ro, rp, rq, f2 int32
	var f3, f4, f5, f6, rr, rs, rt, ru, rv, rw, rx, f7, ry, f8, rz, rA int32
	var n, f9, rB, rC, rD, rE, ga, gb, gc, gd, ge, rF, rG, rH, rI, rJ int32
	var rK, rL, rM, gf, gg, gh, rN, rO, J, rP, gi, rQ, gj, rR, rS, B int32
	var gk, gl, gm, rT, rU, cb, cc, gn, gp, gq, gr, aO, cd, gs, gt, C int32
	var gu, gv, aP, o, rV, gw, rW, gx, rX, rY, gy, gz, gA, gB, rZ, r0 int32
	var r1, r2, gC, gD, r3, r4, K, r5, gE, r6, gF, r7, r8, p, gG, gH int32
	var r9, sa, an, sb, sc, ce, cf, gI, gJ, gK, gL, bk, ao, gM, gN, cg int32
	var sd, se, ab, gO, bl, gP, gQ, gR, gS, gT, gU, ch, gV, gW, gX, gY int32
	var gZ, g0, sf, g1, sg, g2, sh, si, g3, g4, sj, sk, L, sl, sm, ci int32
	var cj, g5, g6, g7, g8, aQ, ck, g9, ha, ac, hb, hc, sn, hd, so, he int32
	var sp, sq, hf, hg, hh, hi, ad, sr, hj, ss, hk, st, su, hl, hm, hn int32
	var ho, sv, sw, N, sx, hp, sy, hq, sz, sA, D, hr, hs, sB, sC, cl int32
	var cm, ht, hu, hv, hw, hx, ap, hy, bm, sD, ae, hz, af, hA, hB, hC int32
	var hD, hE, hF, hG, sE, hH, sF, hI, sG, sH, hJ, hK, hL, hM, sI, sJ int32
	var O, sK, hN, sL, hO, sM, sN, g, hP, hQ, sO, hR, sP, hS, sQ, sR int32
	var E, hT, sS, hU, sT, hV, sU, sV, P, hW, hX, sW, hY, sX, hZ, sY int32
	var sZ, F, h0, h1, h2, s0, h3, s1, h4, s2, s3, aq, h5, h6, s4, s5 int32
	var cn, co, h7, h8, h9, ia, ib, cp, ic, aR, Q, id, ie, ig, ih, ii int32
	var ij, s6, ik, s7, il, s8, s9, G, im, ta, in, tb, io, tc, td, ip int32
	var iq, ir, is, it, iu, te, iv, tf, iw, ag, tg, ix, th, iy, ti, tj int32
	var iz, iA, iB, iC, tk, iD, tl, iE, tm, tn, h, iF, to, tp, ar, tq int32
	var tr, aS, iG, iH, ts, tt, bn, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, tu, iS, tv, iT, tw, tx, f, iU, iV, ty, tz, as, tA, tB, aT int32
	var iW, tC, tD, bo, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, tE, i7 int32
	var tF, i8, tG, tH, i, i9, ja, tI, tJ, at, tK, tL, aU, jb, jc, jd int32
	var tM, tN, bp, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, e, jo, jp int32
	var tO, tP, tQ, tR, jq, tS, tT, tU, tV, jr, tW, tX, tY, tZ, js, t0 int32
	var t1, t2, t3, jt, t4, t5, t6, t7, ju, t8, t9, ua, ub, bq, uc, ud int32
	var ue, uf, ug, uh, R, ui, jv, uj, jw, uk, ul, ah, jx, jy, jz, jA int32
	var um, un, q, jB, jC, jD, br, uo, up, au, jE, cq, jF, jG, jH, uq int32
	var ur, av, cr, jI, jJ, jK, us, ut, uu, cs, jL, jM, bs, uv, uw, ux int32
	var uy, uz, jN, ct, jO, uA, uB, uC, uD, uE, H, uF, jP, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, uO, jQ, jR, uP, jS, uQ, jT, uR, uS, jU, jV int32
	var jW, jX, uT, uU, I, uV, jY, uW, jZ, uX, uY, aw, uZ, u0, cu, cv int32
	var j0, j1, j2, j3, cw, j4, j5, aV, ai, j6, j7, j8, j9, u1, ka, u2 int32
	var kb, u3, u4, kc, kd, ke, kf, u5, kg, kh, aj, u6, ki, u7, kj, u8 int32
	var u9, kk, kl, km, kn, va, ko, vb, kp, vc, vd, ve, vf, kq, kr, ks int32
	var vg, vh, bt, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var kG, kH, S, bu, bv, bw, bx, cx, cy, kI, kJ, kK, kL, r, s, t int32
	var kM, kN, kO, kP, kQ, kR, kS, T, U, V, W, X, Y, Z, kT, kU int32
	var aW, aX, aY, aZ, a0, a1, ax, ay, az, aA, aB, aC, kV, kW, a2, a3 int32
	var a4, a5, a6, by, bz, bA, bB, bC, kX, kY, aD, aE, aF, aG, u, v int32
	var w, x, kZ, k0, a7, a8, a9, aH, aI, aJ, k1, k2, ak, al, k3, k4 int32
	var d, k5, cz, cA, bD, k6, k7, k8, k9 int32
	_, _, _ = nk, pA, uO
	cB = 0
	la = m.G0
	b = la - 416
	m.G0 = b
	base.MemoryFill(m, b+256, cB, int32(160))
	lb = m.G1
	base.MemoryCopy(m, b+80, lb+762128, int32(164))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cB {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto m
	}
	if bE == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 106951
	py = m.G16
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, bi+106331, b+16)
	a = m.M
m:
	ca = 0
aX:
	bj = *(*int32)(unsafe.Add(a, uint32(b+256+ca)))
	if bj == 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto n
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eB
	if eB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
n:
	eC = ca + 4
	if eC != 160 {
		ca = eC
		goto aX
	}
	eD = m.G1
	Fn3811(m, eD+86720, 74, eD+1634)
	a = m.M
	k9 = 0
aY:
	m.G0 = b + 416
	return k9
z:
	eF = 0
	if eF <= eE {
		goto aZ
	}
	d = 896
a:
	k5 = m.G1
	Fn3811(m, k5+86720, d, k5+1634)
	a = m.M
	cz = eF
A:
	cA = 0
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(b+256+cA)))
	if bD == 0 {
		goto o
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < k6 {
		goto o
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = k7
	if k7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	k8 = cA + 4
	if k8 != 160 {
		cA = k8
		goto a0
	}
	k9 = cz
	goto aY
a1:
	pB = m.Env.PyObject_SetAttr(m, c, ey, am)
	a = m.M
	eE = pB
	goto z
h:
	pk = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+380))
	y = *(*int32)(unsafe.Add(a, uint32(b)+376))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+372))
	po = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+364))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+348))
	pp = *(*int32)(unsafe.Add(a, uint32(b)+344))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+340))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+336))
	el = *(*int32)(unsafe.Add(a, uint32(b)+332))
	em = *(*int32)(unsafe.Add(a, uint32(b)+328))
	en = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+304))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	z = *(*int32)(unsafe.Add(a, uint32(b)+296))
	er = *(*int32)(unsafe.Add(a, uint32(b)+292))
	es = *(*int32)(unsafe.Add(a, uint32(b)+288))
	et = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+272))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ey = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[275])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+256))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(pw)+76))
	if ez == 0 {
		goto a1
	}
	px = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, am)
	a = m.M
	eE = px
	goto z
x:
	if l2 != 1 {
		goto aW
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dr < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
a3:
	nm = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < ds {
		goto a4
	}
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(nn))) = ds + 1
a4:
	no = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = no
a5:
	np = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if np != 0 {
		goto a6
	}
	nq = m.G14
	dt = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < dt {
		goto a7
	}
	nr = m.G14
	*(*int32)(unsafe.Add(a, uint32(nr))) = dt + 1
a7:
	ns = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ns
a6:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if nt != 0 {
		goto a8
	}
	nu = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < du {
		goto a9
	}
	nv = m.G5
	*(*int32)(unsafe.Add(a, uint32(nv))) = du + 1
a9:
	nw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = nw
a8:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if nx != 0 {
		goto ba
	}
	ny = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[276])))
	dv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dv + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bW
ba:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if nz != 0 {
		goto bc
	}
	nA = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < dw {
		goto bd
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = dw + 1
bd:
	nC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nC
bc:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if nD != 0 {
		goto be
	}
	nE = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[277])))
	dx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dx + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bX
be:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if nF != 0 {
		goto bg
	}
	nG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[278])))
	dy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dy + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bY
bg:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if nH != 0 {
		goto bi
	}
	nI = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[279])))
	dz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bZ
bi:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nJ != 0 {
		goto bk
	}
	nK = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < dA {
		goto bl
	}
	nL = m.G5
	*(*int32)(unsafe.Add(a, uint32(nL))) = dA + 1
bl:
	nM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nM
bk:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if nN != 0 {
		goto bm
	}
	nO = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < dB {
		goto bn
	}
	nP = m.G5
	*(*int32)(unsafe.Add(a, uint32(nP))) = dB + 1
bn:
	nQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nQ
bm:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if nR != 0 {
		goto bo
	}
	nS = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < dC {
		goto bp
	}
	nT = m.G5
	*(*int32)(unsafe.Add(a, uint32(nT))) = dC + 1
bp:
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = nU
bo:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if nV != 0 {
		goto bq
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dD + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b0
bq:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if nW != 0 {
		goto bs
	}
	nX = m.G26
	dE = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < dE {
		goto bt
	}
	nY = m.G26
	*(*int32)(unsafe.Add(a, uint32(nY))) = dE + 1
bt:
	nZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = nZ
bs:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n0 != 0 {
		goto bu
	}
	n1 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[280])))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dF + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b1
bu:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if n2 != 0 {
		goto bw
	}
	n3 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[281])))
	dG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dG + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b2
bw:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if n4 != 0 {
		goto by
	}
	n5 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[282])))
	dH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dH + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b3
by:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if n6 != 0 {
		goto bA
	}
	n7 = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < dI {
		goto bB
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = dI + 1
bB:
	n9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n9
bA:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if oa != 0 {
		goto bC
	}
	ob = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < dJ {
		goto bD
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = dJ + 1
bD:
	od = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = od
bC:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if oe != 0 {
		goto bE
	}
	of = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < dK {
		goto bF
	}
	og = m.G5
	*(*int32)(unsafe.Add(a, uint32(og))) = dK + 1
bF:
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = oh
bE:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if oi != 0 {
		goto bG
	}
	oj = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < dL {
		goto bH
	}
	ok = m.G5
	*(*int32)(unsafe.Add(a, uint32(ok))) = dL + 1
bH:
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ol
bG:
	om = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if om != 0 {
		goto bI
	}
	on = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < dM {
		goto bJ
	}
	oo = m.G5
	*(*int32)(unsafe.Add(a, uint32(oo))) = dM + 1
bJ:
	op = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = op
bI:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if oq != 0 {
		goto bK
	}
	or = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < dN {
		goto bL
	}
	os = m.G5
	*(*int32)(unsafe.Add(a, uint32(os))) = dN + 1
bL:
	ot = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ot
bK:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if ou != 0 {
		goto bM
	}
	ov = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < dO {
		goto bN
	}
	ow = m.G5
	*(*int32)(unsafe.Add(a, uint32(ow))) = dO + 1
bN:
	ox = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ox
bM:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if oy != 0 {
		goto bO
	}
	oz = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < dP {
		goto bP
	}
	oA = m.G5
	*(*int32)(unsafe.Add(a, uint32(oA))) = dP + 1
bP:
	oB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = oB
bO:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if oC != 0 {
		goto bQ
	}
	oD = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < dQ {
		goto bR
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = dQ + 1
bR:
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = oF
bQ:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if oG != 0 {
		goto bS
	}
	oH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[277])))
	dR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dR + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b4
bS:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if oI != 0 {
		goto bU
	}
	oJ = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < dS {
		goto bV
	}
	oK = m.G26
	*(*int32)(unsafe.Add(a, uint32(oK))) = dS + 1
bV:
	oL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = oL
bU:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oM != 0 {
		goto bW
	}
	oN = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < dT {
		goto bX
	}
	oO = m.G5
	*(*int32)(unsafe.Add(a, uint32(oO))) = dT + 1
bX:
	oP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = oP
bW:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if oQ != 0 {
		goto bY
	}
	oR = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < dU {
		goto bZ
	}
	oS = m.G5
	*(*int32)(unsafe.Add(a, uint32(oS))) = dU + 1
bZ:
	oT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = oT
bY:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if oU != 0 {
		goto b0
	}
	oV = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < dV {
		goto b1
	}
	oW = m.G5
	*(*int32)(unsafe.Add(a, uint32(oW))) = dV + 1
b1:
	oX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = oX
b0:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if oY != 0 {
		goto b2
	}
	oZ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < dW {
		goto b3
	}
	o0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o0))) = dW + 1
b3:
	o1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o1
b2:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if o2 != 0 {
		goto b4
	}
	o3 = m.G26
	dX = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < dX {
		goto b5
	}
	o4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(o4))) = dX + 1
b5:
	o5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = o5
b4:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if o6 != 0 {
		goto b6
	}
	o7 = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < dY {
		goto b7
	}
	o8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o8))) = dY + 1
b7:
	o9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = o9
b6:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dZ != 0 {
		b5 = dZ
		goto b8
	}
	be = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d0 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = be
	b5 = be
b8:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if d1 != 0 {
		b6 = d1
		goto ca
	}
	pa = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < d2 {
		goto cb
	}
	pb = m.G26
	*(*int32)(unsafe.Add(a, uint32(pb))) = d2 + 1
cb:
	d3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d3
	b6 = d3
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if d4 != 0 {
		b7 = d4
		goto cc
	}
	pc = m.G5
	d5 = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < d5 {
		goto cd
	}
	pd = m.G5
	*(*int32)(unsafe.Add(a, uint32(pd))) = d5 + 1
cd:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d6
	b7 = d6
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if d7 != 0 {
		b8 = d7
		goto ce
	}
	pe = m.G26
	d8 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < d8 {
		goto cf
	}
	pf = m.G26
	*(*int32)(unsafe.Add(a, uint32(pf))) = d8 + 1
cf:
	d9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d9
	b8 = d9
ce:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ea != 0 {
		b9 = ea
		goto cg
	}
	pg = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < eb {
		goto ch
	}
	ph = m.G5
	*(*int32)(unsafe.Add(a, uint32(ph))) = eb + 1
ch:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ec
	b9 = ec
cg:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if ed != 0 {
		am = b9
		bf = b5
		aK = b6
		aL = b7
		bg = b8
		bh = ed
		goto h
	}
	pi = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < ee {
		goto ci
	}
	pj = m.G5
	*(*int32)(unsafe.Add(a, uint32(pj))) = ee + 1
ci:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ef
	am = b9
	bf = b5
	aK = b6
	aL = b7
	bg = b8
	bh = ef
	goto h
y:
	bG = 0
	lc = m.G1
	ld = Fn3972(m, l3, l1+l2<<2, b+80, bG, b+256, l2, bE, lc+86808, bG)
	a = m.M
	if ld < bG {
		goto m
	}
	le = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if le != 0 {
		goto cj
	}
	lf = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < cD {
		goto ck
	}
	lg = m.G5
	*(*int32)(unsafe.Add(a, uint32(lg))) = cD + 1
ck:
	lh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lh
cj:
	li = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if li != 0 {
		goto cl
	}
	lj = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < cE {
		goto cm
	}
	lk = m.G14
	*(*int32)(unsafe.Add(a, uint32(lk))) = cE + 1
cm:
	ll = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ll
cl:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lm != 0 {
		goto cn
	}
	ln = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < cF {
		goto co
	}
	lo = m.G5
	*(*int32)(unsafe.Add(a, uint32(lo))) = cF + 1
co:
	lp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lp
cn:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if lq != 0 {
		goto cp
	}
	lr = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[276])))
	cG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cG + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bH
cp:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ls != 0 {
		goto cr
	}
	lt = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < cH {
		goto cs
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = cH + 1
cs:
	lv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lv
cr:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lw != 0 {
		goto ct
	}
	lx = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[277])))
	cI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cI {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cI + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bI
ct:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ly != 0 {
		goto cv
	}
	lz = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[278])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cJ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cJ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bJ
cv:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lA != 0 {
		goto cx
	}
	lB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[279])))
	cK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bK
cx:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if lC != 0 {
		goto cz
	}
	lD = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < cL {
		goto cA
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = cL + 1
cA:
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lF
cz:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lG != 0 {
		goto cB
	}
	lH = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < cM {
		goto cC
	}
	lI = m.G5
	*(*int32)(unsafe.Add(a, uint32(lI))) = cM + 1
cC:
	lJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lJ
cB:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lK != 0 {
		goto cD
	}
	lL = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < cN {
		goto cE
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = cN + 1
cE:
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lN
cD:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if lO != 0 {
		goto cF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cO + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
cF:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if lP != 0 {
		goto cH
	}
	lQ = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < cP {
		goto cI
	}
	lR = m.G26
	*(*int32)(unsafe.Add(a, uint32(lR))) = cP + 1
cI:
	lS = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lS
cH:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if lT != 0 {
		goto cJ
	}
	lU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[280])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cQ + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bM
cJ:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if lV != 0 {
		goto cL
	}
	lW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[281])))
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bN
cL:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if lX != 0 {
		goto cN
	}
	lY = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[282])))
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cS {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cS + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bO
cN:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if lZ != 0 {
		goto cP
	}
	l4 = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < cT {
		goto cQ
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = cT + 1
cQ:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l6
cP:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if l7 != 0 {
		goto cR
	}
	l8 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < cU {
		goto cS
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = cU + 1
cS:
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ma
cR:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if mb != 0 {
		goto cT
	}
	mc = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < cV {
		goto cU
	}
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(md))) = cV + 1
cU:
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = me
cT:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if mf != 0 {
		goto cV
	}
	mg = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < cW {
		goto cW
	}
	mh = m.G5
	*(*int32)(unsafe.Add(a, uint32(mh))) = cW + 1
cW:
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mi
cV:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if mj != 0 {
		goto cX
	}
	mk = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < cX {
		goto cY
	}
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(ml))) = cX + 1
cY:
	mm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mm
cX:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if mn != 0 {
		goto cZ
	}
	mo = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < cY {
		goto c0
	}
	mp = m.G5
	*(*int32)(unsafe.Add(a, uint32(mp))) = cY + 1
c0:
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mq
cZ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if mr != 0 {
		goto c1
	}
	ms = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < cZ {
		goto c2
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = cZ + 1
c2:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = mu
c1:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if mv != 0 {
		goto c3
	}
	mw = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < c0 {
		goto c4
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = c0 + 1
c4:
	my = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = my
c3:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if mz != 0 {
		goto c5
	}
	mA = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < c1 {
		goto c6
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(mB))) = c1 + 1
c6:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mC
c5:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if mD != 0 {
		goto c7
	}
	mE = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[277])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bP
c7:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if mF != 0 {
		goto c9
	}
	mG = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < c3 {
		goto da
	}
	mH = m.G26
	*(*int32)(unsafe.Add(a, uint32(mH))) = c3 + 1
da:
	mI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = mI
c9:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mJ != 0 {
		goto db
	}
	mK = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < c4 {
		goto dc
	}
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(mL))) = c4 + 1
dc:
	mM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mM
db:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if mN != 0 {
		goto dd
	}
	mO = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < c5 {
		goto de
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = c5 + 1
de:
	mQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mQ
dd:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if mR != 0 {
		goto df
	}
	mS = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < c6 {
		goto dg
	}
	mT = m.G5
	*(*int32)(unsafe.Add(a, uint32(mT))) = c6 + 1
dg:
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mU
df:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if mV != 0 {
		goto dh
	}
	mW = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < c7 {
		goto di
	}
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(mX))) = c7 + 1
di:
	mY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = mY
dh:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if mZ != 0 {
		goto dj
	}
	m0 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < c8 {
		goto dk
	}
	m1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(m1))) = c8 + 1
dk:
	m2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = m2
dj:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if m3 != 0 {
		goto dl
	}
	m4 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < c9 {
		goto dm
	}
	m5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m5))) = c9 + 1
dm:
	m6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m6
dl:
	da = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if da != 0 {
		bQ = da
		goto dn
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < db {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = db + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bb
	bQ = bb
dn:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dc != 0 {
		bR = dc
		goto dp
	}
	m7 = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < dd {
		goto dq
	}
	m8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(m8))) = dd + 1
dq:
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = de
	bR = de
dp:
	df = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if df != 0 {
		bS = df
		goto dr
	}
	m9 = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < dg {
		goto ds
	}
	na = m.G5
	*(*int32)(unsafe.Add(a, uint32(na))) = dg + 1
ds:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dh
	bS = dh
dr:
	di = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if di != 0 {
		bT = di
		goto dt
	}
	nb = m.G26
	dj = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < dj {
		goto du
	}
	nc = m.G26
	*(*int32)(unsafe.Add(a, uint32(nc))) = dj + 1
du:
	dk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dk
	bT = dk
dt:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if dl != 0 {
		bU = dl
		goto dv
	}
	nd = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < dm {
		goto dw
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = dm + 1
dw:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dn
	bU = dn
dv:
	do = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if do != 0 {
		bV = do
		goto dx
	}
	nf = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < dp {
		goto dy
	}
	ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(ng))) = dp + 1
dy:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dq
	bV = dq
dx:
	if l2 != 0 {
		am = bU
		bf = bQ
		aK = bR
		aL = bS
		bg = bT
		bh = bV
		goto h
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if nh != 0 {
		am = bU
		bf = bQ
		aK = bR
		aL = bS
		bg = bT
		bh = bV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 106951
	ni = m.G16
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, bc+106331, b+48)
	a = m.M
	goto m
aV:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cC {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cC + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	goto y
a2:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
	nl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if nl != 0 {
		goto a5
	}
	goto a3
aZ:
	pC = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[283])))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(pD)+76))
	if eH == 0 {
		goto dA
	}
	pE = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, ex)
	a = m.M
	eI = pE
dB:
	if 0 <= eI {
		goto dC
	}
	d = 897
	goto a
dA:
	pF = m.Env.PyObject_SetAttr(m, c, eG, ex)
	a = m.M
	eI = pF
	goto dB
dC:
	pG = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[284])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(pH)+76))
	if eK == 0 {
		goto dD
	}
	pI = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, c, eJ, ew)
	a = m.M
	eL = pI
dE:
	if 0 <= eL {
		goto dF
	}
	d = 898
	goto a
dD:
	pJ = m.Env.PyObject_SetAttr(m, c, eJ, ew)
	a = m.M
	eL = pJ
	goto dE
dF:
	pK = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[285])))
	pL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(pL)+76))
	if eN == 0 {
		goto dG
	}
	pM = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, c, eM, ev)
	a = m.M
	eO = pM
dH:
	if 0 <= eO {
		goto dI
	}
	d = 899
	goto a
dG:
	pN = m.Env.PyObject_SetAttr(m, c, eM, ev)
	a = m.M
	eO = pN
	goto dH
dI:
	pO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[286])))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(pP)+76))
	if eQ == 0 {
		goto dJ
	}
	pQ = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, c, eP, eu)
	a = m.M
	eR = pQ
dK:
	if 0 <= eR {
		goto dL
	}
	d = 900
	goto a
dJ:
	pR = m.Env.PyObject_SetAttr(m, c, eP, eu)
	a = m.M
	eR = pR
	goto dK
dL:
	pS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[287])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(pT)+76))
	if eT == 0 {
		goto dM
	}
	pU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, c, eS, et)
	a = m.M
	eU = pU
dN:
	if 0 <= eU {
		goto dO
	}
	d = 901
	goto a
dM:
	pV = m.Env.PyObject_SetAttr(m, c, eS, et)
	a = m.M
	eU = pV
	goto dN
dO:
	pW = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[288])))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pX)+76))
	if eW == 0 {
		goto dP
	}
	pY = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, ek)
	a = m.M
	eX = pY
dQ:
	if 0 <= eX {
		goto dR
	}
	d = 902
	goto a
dP:
	pZ = m.Env.PyObject_SetAttr(m, c, eV, ek)
	a = m.M
	eX = pZ
	goto dQ
dR:
	p0 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[289])))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(p1)+76))
	if eZ == 0 {
		goto dS
	}
	p2 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, c, eY, ej)
	a = m.M
	e0 = p2
dT:
	if 0 <= e0 {
		goto dU
	}
	d = 903
	goto a
dS:
	p3 = m.Env.PyObject_SetAttr(m, c, eY, ej)
	a = m.M
	e0 = p3
	goto dT
dU:
	p4 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[290])))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(p5)+76))
	if e2 == 0 {
		goto dV
	}
	p6 = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, c, e1, ei)
	a = m.M
	e3 = p6
dW:
	if 0 <= e3 {
		goto dX
	}
	d = 904
	goto a
dV:
	p7 = m.Env.PyObject_SetAttr(m, c, e1, ei)
	a = m.M
	e3 = p7
	goto dW
dX:
	p8 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[291])))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(p9)+76))
	if e5 == 0 {
		goto dY
	}
	qa = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, c, e4, es)
	a = m.M
	e6 = qa
dZ:
	if 0 <= e6 {
		goto d0
	}
	d = 905
	goto a
dY:
	qb = m.Env.PyObject_SetAttr(m, c, e4, es)
	a = m.M
	e6 = qb
	goto dZ
d0:
	qc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[292])))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(qd)+76))
	if e8 == 0 {
		goto d1
	}
	qe = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, c, e7, er)
	a = m.M
	e9 = qe
d2:
	if 0 <= e9 {
		goto d3
	}
	d = 906
	goto a
d1:
	qf = m.Env.PyObject_SetAttr(m, c, e7, er)
	a = m.M
	e9 = qf
	goto d2
d3:
	qg = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[293])))
	qh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(qh)+76))
	if fb == 0 {
		goto d4
	}
	qi = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, c, fa, eh)
	a = m.M
	fc = qi
d5:
	if 0 <= fc {
		goto d6
	}
	d = 907
	goto a
d4:
	qj = m.Env.PyObject_SetAttr(m, c, fa, eh)
	a = m.M
	fc = qj
	goto d5
d6:
	qk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[294])))
	ql = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(ql)+76))
	if fe == 0 {
		goto d7
	}
	qm = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, c, fd, eq)
	a = m.M
	ff = qm
d8:
	if 0 <= ff {
		goto d9
	}
	d = 908
	goto a
d7:
	qn = m.Env.PyObject_SetAttr(m, c, fd, eq)
	a = m.M
	ff = qn
	goto d8
d9:
	qo = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[295])))
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(qp)+76))
	if fh == 0 {
		goto ea
	}
	qq = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, ep)
	a = m.M
	fi = qq
eb:
	if 0 <= fi {
		goto ec
	}
	d = 909
	goto a
ea:
	qr = m.Env.PyObject_SetAttr(m, c, fg, ep)
	a = m.M
	fi = qr
	goto eb
ec:
	qs = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[296])))
	qt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if fk == 0 {
		goto ed
	}
	qu = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, eo)
	a = m.M
	fl = qu
ee:
	if 0 <= fl {
		goto ef
	}
	d = 910
	goto a
ed:
	qv = m.Env.PyObject_SetAttr(m, c, fj, eo)
	a = m.M
	fl = qv
	goto ee
ef:
	qw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[297])))
	qx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(qx)+76))
	if fn == 0 {
		goto eg
	}
	qy = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, c, fm, en)
	a = m.M
	fo = qy
eh:
	if 0 <= fo {
		goto ei
	}
	d = 911
	goto a
eg:
	qz = m.Env.PyObject_SetAttr(m, c, fm, en)
	a = m.M
	fo = qz
	goto eh
ei:
	qA = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[298])))
	qB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(qB)+76))
	if fq == 0 {
		goto ej
	}
	qC = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, eg)
	a = m.M
	fr = qC
ek:
	if 0 <= fr {
		goto el
	}
	d = 912
	goto a
ej:
	qD = m.Env.PyObject_SetAttr(m, c, fp, eg)
	a = m.M
	fr = qD
	goto ek
el:
	qE = m.G26
	if z == qE {
		goto B
	}
	qF = m.G14
	if z == qF {
		goto B
	}
	qG = m.G5
	if z != qG {
		goto em
	}
B:
	qH = m.G26
	ft = base.B2i32(z == qH)
en:
	if ft == 0 {
		goto eo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fu {
		j = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fu + 1
	j = z
e:
	qI = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[299])))
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(qJ)+76))
	if fw == 0 {
		goto ep
	}
	qK = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, c, fv, j)
	a = m.M
	fx = qK
eq:
	fy = 0
	if fy <= fx {
		goto er
	}
	r = 913
	s = fy
	t = j
b:
	kM = 0
	kN = r
	kO = s
	kP = kM
	kQ = kM
	kR = t
es:
	kS = 0
	T = kS
	U = kN
	V = kO
	W = kS
	X = kP
	Y = kQ
	Z = kR
f:
	kT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kT {
		aW = T
		aX = U
		aY = V
		aZ = W
		a0 = X
		a1 = Y
		goto p
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kU
	if kU != 0 {
		aW = T
		aX = U
		aY = V
		aZ = W
		a0 = X
		a1 = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aW = T
	aX = U
	aY = V
	aZ = W
	a0 = X
	a1 = Y
p:
	if aY == 0 {
		a2 = aW
		a3 = aX
		a4 = aZ
		a5 = a0
		a6 = a1
		goto q
	}
	ax = aW
	ay = aX
	az = aY
	aA = aZ
	aB = a0
	aC = a1
r:
	kV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kV {
		a2 = ax
		a3 = ay
		a4 = aA
		a5 = aB
		a6 = aC
		goto q
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kW
	if kW != 0 {
		a2 = ax
		a3 = ay
		a4 = aA
		a5 = aB
		a6 = aC
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a2 = ax
	a3 = ay
	a4 = aA
	a5 = aB
	a6 = aC
q:
	if a5 == 0 {
		aD = a2
		aE = a3
		aF = a4
		aG = a6
		goto i
	}
	by = a2
	bz = a3
	bA = a4
	bB = a5
	bC = a6
et:
	kX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kX {
		aD = by
		aE = bz
		aF = bA
		aG = bC
		goto i
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kY
	if kY != 0 {
		aD = by
		aE = bz
		aF = bA
		aG = bC
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aD = by
	aE = bz
	aF = bA
	aG = bC
i:
	if aG == 0 {
		a7 = aD
		a8 = aE
		a9 = aF
		goto s
	}
	u = aD
	v = aE
	w = aF
	x = aG
d:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kZ {
		a7 = u
		a8 = v
		a9 = w
		goto s
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k0
	if k0 != 0 {
		a7 = u
		a8 = v
		a9 = w
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
s:
	if a9 == 0 {
		ak = a7
		al = a8
		goto t
	}
	aH = a7
	aI = a8
	aJ = a9
u:
	k1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k1 {
		ak = aH
		al = aI
		goto t
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k2
	if k2 != 0 {
		ak = aH
		al = aI
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ak = aH
	al = aI
t:
	if ak == 0 {
		d = al
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k3 {
		d = al
		goto a
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k4
	if k4 != 0 {
		d = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
em:
	fs = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto en
	}
	d = 913
	goto a
eo:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		d = 913
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		j = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	if aN == 1073741823 {
		j = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		j = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = A
	goto e
ep:
	qL = m.Env.PyObject_SetAttr(m, c, fv, j)
	a = m.M
	fx = qL
	goto eq
er:
	fz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fz {
		goto C
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fA
	if fA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	qM = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[300])))
	qN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(qN)+76))
	if fC == 0 {
		goto eu
	}
	qO = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, c, fB, aK)
	a = m.M
	fD = qO
ev:
	if 0 <= fD {
		goto ew
	}
	d = 914
	goto a
eu:
	qP = m.Env.PyObject_SetAttr(m, c, fB, aK)
	a = m.M
	fD = qP
	goto ev
ew:
	qQ = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[301])))
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(qR)+76))
	if fF == 0 {
		goto ex
	}
	qS = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, c, fE, aL)
	a = m.M
	fG = qS
ey:
	if 0 <= fG {
		goto ez
	}
	d = 915
	goto a
ex:
	qT = m.Env.PyObject_SetAttr(m, c, fE, aL)
	a = m.M
	fG = qT
	goto ey
ez:
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[302])))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[303])))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(qU)+76))
	if fK == 0 {
		goto eA
	}
	qV = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, c, fJ, fI)
	a = m.M
	fL = qV
eB:
	if 0 <= fL {
		goto eC
	}
	d = 916
	goto a
eA:
	qW = m.Env.PyObject_SetAttr(m, c, fJ, fI)
	a = m.M
	fL = qW
	goto eB
eC:
	qX = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[304])))
	qY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(qY)+76))
	if fN == 0 {
		goto eD
	}
	qZ = m.G5
	q0 = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, c, fM, qZ)
	a = m.M
	fO = q0
eE:
	if 0 <= fO {
		goto eF
	}
	d = 947
	goto a
eD:
	q1 = m.G5
	q2 = m.Env.PyObject_SetAttr(m, c, fM, q1)
	a = m.M
	fO = q2
	goto eE
eF:
	q3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[305])))
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(q4)+76))
	if fQ == 0 {
		goto eG
	}
	q5 = m.G5
	q6 = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, c, fP, q5)
	a = m.M
	fR = q6
eH:
	if 0 <= fR {
		goto eI
	}
	d = 948
	goto a
eG:
	q7 = m.G5
	q8 = m.Env.PyObject_SetAttr(m, c, fP, q7)
	a = m.M
	fR = q8
	goto eH
eI:
	q9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[291])))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(ra)+72))
	if fT == 0 {
		goto eJ
	}
	rb = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, c, fS)
	a = m.M
	k = rb
eK:
	if k != 0 {
		goto eL
	}
	d = 949
	goto a
eJ:
	rc = m.Env.PyObject_GetAttr(m, c, fS)
	a = m.M
	k = rc
	goto eK
eL:
	rd = m.G26
	if k == rd {
		goto D
	}
	re = m.G14
	if k == re {
		goto D
	}
	rf = m.G5
	if k != rf {
		goto eM
	}
D:
	rg = m.G26
	fW = base.B2i32(k == rg)
eN:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto E
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	rh = m.G1
	if fW == 0 {
		goto j
	}
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[306])))
	if ri == 0 {
		goto j
	}
	rj = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[284])))
	rk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if f0 == 0 {
		goto eO
	}
	rl = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	l = rl
eP:
	f1 = 950
	if l == 0 {
		d = f1
		goto a
	}
	rn = m.G26
	if l == rn {
		goto F
	}
	ro = m.G14
	if l == ro {
		goto F
	}
	rp = m.G5
	if l != rp {
		goto eQ
	}
F:
	rq = m.G26
	f4 = base.B2i32(l == rq)
eR:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto G
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if f4 != 0 {
		goto eS
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[307])))
	rt = m.G12
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	Fn3844(m, ru, rs, 0)
	a = m.M
	d = f1
	goto a
eM:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fU <= fV {
		fW = fV
		goto eN
	}
	r = 949
	s = fU
	t = k
	goto b
j:
	rJ = m.G26
	if y == rJ {
		goto H
	}
	rK = m.G14
	if y == rK {
		goto H
	}
	rL = m.G5
	if y != rL {
		goto eT
	}
H:
	rM = m.G26
	gg = base.B2i32(y == rM)
eU:
	if gg == 0 {
		goto eV
	}
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gh {
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gh + 1
	o = y
g:
	rV = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[308])))
	rW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(rW)+76))
	if gx == 0 {
		goto eW
	}
	rX = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, c, gw, o)
	a = m.M
	gy = rX
eX:
	gz = 0
	if gz <= gy {
		goto eY
	}
	r = 952
	s = gz
	t = o
	goto b
eO:
	rm = m.Env.PyObject_GetAttr(m, c, fZ)
	a = m.M
	l = rm
	goto eP
eQ:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto eR
	}
	r = 950
	s = f2
	t = l
	goto b
eS:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[306])))
	if rw == 0 {
		goto j
	}
	rx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[287])))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if f8 == 0 {
		goto eZ
	}
	rz = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, c, f7)
	a = m.M
	n = rz
e0:
	f9 = 951
	if n == 0 {
		d = f9
		goto a
	}
	rB = m.G26
	if n == rB {
		goto I
	}
	rC = m.G14
	if n == rC {
		goto I
	}
	rD = m.G5
	if n != rD {
		goto e1
	}
I:
	rE = m.G26
	gc = base.B2i32(n == rE)
e2:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if gc != 0 {
		goto j
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[309])))
	rH = m.G12
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	Fn3844(m, rI, rG, 0)
	a = m.M
	d = f9
	goto a
eZ:
	rA = m.Env.PyObject_GetAttr(m, c, f7)
	a = m.M
	n = rA
	goto e0
e1:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ga <= gb {
		gc = gb
		goto e2
	}
	r = 951
	s = ga
	t = n
	goto b
eT:
	gf = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= gf {
		gg = gf
		goto eU
	}
	d = 963
	goto a
eV:
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[310])))
	J = Fn3791(m, rO)
	a = m.M
	if J == 0 {
		d = 963
		goto a
	}
	rP = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[311])))
	rQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if gj == 0 {
		goto e3
	}
	rR = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, J, gi)
	a = m.M
	B = rR
e4:
	if B != 0 {
		goto e5
	}
	gk = 0
	u = gk
	v = 963
	w = gk
	x = J
	goto d
e3:
	rS = m.Env.PyObject_GetAttr(m, J, gi)
	a = m.M
	B = rS
	goto e4
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	rT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rU = m.G32
	if rT == rU {
		goto e6
	}
	aO = B
	cd = 0
	gs = b + 84
	gt = -2147483648
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	C = Fn3796(m, aO, gs, gt)
	a = m.M
	Fn3769(m, cd)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gu {
		goto L
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gv
	if gv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	if C != 0 {
		goto e8
	}
	d = 963
	goto a
e6:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gn {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gn + 1
e9:
	gp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gp {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gp + 1
fa:
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gq {
		goto M
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	aO = cb
	cd = cc
	gs = b + 80
	gt = 1
	goto e7
e8:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		o = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	if aP == 1073741823 {
		o = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		o = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = C
	goto g
eW:
	rY = m.Env.PyObject_SetAttr(m, c, gw, o)
	a = m.M
	gy = rY
	goto eX
eY:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto N
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	rZ = m.G26
	if aa == rZ {
		goto O
	}
	r0 = m.G14
	if aa == r0 {
		goto O
	}
	r1 = m.G5
	if aa != r1 {
		goto fb
	}
O:
	r2 = m.G26
	gD = base.B2i32(aa == r2)
fc:
	if gD == 0 {
		goto k
	}
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[312])))
	K = Fn3791(m, r4)
	a = m.M
	if K != 0 {
		goto fd
	}
	d = 965
	goto a
fb:
	gC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if 0 <= gC {
		gD = gC
		goto fc
	}
	d = 964
	goto a
P:
	kL = 0
	by = kL
	bz = kI
	bA = kL
	bB = kJ
	bC = kK
	goto et
v:
	kI = cx
	kJ = cy
	kK = 0
	goto P
k:
	sf = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[313])))
	sg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(sg)+76))
	if g2 == 0 {
		goto fe
	}
	sh = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, c, g1, aa)
	a = m.M
	g3 = sh
ff:
	if 0 <= g3 {
		goto fg
	}
	d = 972
	goto a
fd:
	r5 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[314])))
	r6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if gF == 0 {
		goto fh
	}
	r7 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, K, gE)
	a = m.M
	p = r7
fi:
	if p != 0 {
		goto fj
	}
	aH = 0
	aI = 965
	aJ = K
	goto u
fh:
	r8 = m.Env.PyObject_GetAttr(m, K, gE)
	a = m.M
	p = r8
	goto fi
fj:
	gG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gG {
		goto Q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gH
	if gH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[315])))
	an = Fn3791(m, sa)
	a = m.M
	if an == 0 {
		cx = 969
		cy = p
		goto v
	}
	sb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	sc = m.G32
	if sb == sc {
		goto fk
	}
	bk = 0
	ao = p
	gM = b + 80 | 4
	gN = -2147483647
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	cg = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = se
	ab = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[318])))
	if ab == 0 {
		gV = bk
		gW = an
		gX = ao
		goto fm
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO + 1
fn:
	bl = m.Env.PyObject_Vectorcall(m, ao, gM, gN, ab)
	a = m.M
	Fn3769(m, bk)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto R
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gR {
		goto S
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gS
	if gS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	gT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gT {
		goto T
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gU
	if gU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	if bl != 0 {
		goto fo
	}
	ch = 0
	gV = ch
	gW = ch
	gX = ch
fm:
	gY = 0
	aW = gY
	aX = 965
	aY = gV
	aZ = gW
	a0 = gX
	a1 = gY
	goto p
fk:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
fp:
	gJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gJ {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gJ + 1
fq:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto U
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bk = cf
	ao = ce
	gM = b + 80
	gN = 2
	goto fl
fo:
	gZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto k
fe:
	si = m.Env.PyObject_SetAttr(m, c, g1, aa)
	a = m.M
	g3 = si
	goto ff
fg:
	g4 = 989
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[319])))
	L = Fn3791(m, sk)
	a = m.M
	if L == 0 {
		d = g4
		goto a
	}
	sl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	sm = m.G32
	if sl == sm {
		goto fr
	}
	aQ = L
	ck = 0
	g9 = b + 84
	ha = -2147483648
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	ac = Fn3796(m, aQ, g9, ha)
	a = m.M
	Fn3769(m, ck)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hb {
		goto V
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hc
	if hc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if ac == 0 {
		d = g4
		goto a
	}
	sn = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[320])))
	so = *(*int32)(unsafe.Add(a, uint32(c)+4))
	he = *(*int32)(unsafe.Add(a, uint32(so)+76))
	if he == 0 {
		goto ft
	}
	sp = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, c, hd, ac)
	a = m.M
	hf = sp
fu:
	hg = 0
	if hg <= hf {
		goto fv
	}
	r = 973
	s = hg
	t = ac
	goto b
fr:
	ci = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g5 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = g5 + 1
fw:
	g6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g6 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g6 + 1
fx:
	g7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g7 {
		goto W
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g8
	if g8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	aQ = ci
	ck = cj
	g9 = b + 80
	ha = 1
	goto fs
ft:
	sq = m.Env.PyObject_SetAttr(m, c, hd, ac)
	a = m.M
	hf = sq
	goto fu
fv:
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hh {
		goto X
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hi
	if hi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = 1006
		goto a
	}
	sr = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[321])))
	ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ss)+76))
	if hk == 0 {
		goto fy
	}
	st = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, ad)
	a = m.M
	hl = st
fz:
	hm = 0
	if hm <= hl {
		goto fA
	}
	r = 990
	s = hm
	t = ad
	goto b
fy:
	su = m.Env.PyObject_SetAttr(m, c, hj, ad)
	a = m.M
	hl = su
	goto fz
fA:
	hn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hn {
		goto Y
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ho
	if ho != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[310])))
	N = Fn3791(m, sw)
	a = m.M
	if N == 0 {
		d = 1007
		goto a
	}
	sx = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[311])))
	sy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if hq == 0 {
		goto fB
	}
	sz = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, N, hp)
	a = m.M
	D = sz
fC:
	if D != 0 {
		goto fD
	}
	cx = 1007
	cy = N
	goto v
fB:
	sA = m.Env.PyObject_GetAttr(m, N, hp)
	a = m.M
	D = sA
	goto fC
fD:
	hr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hr {
		goto Z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hs
	if hs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	sB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sC = m.G32
	if sB == sC {
		goto fE
	}
	hx = b + 80 | 4
	ap = D
	hy = -2147483648
	bm = 0
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = po
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	sD = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[322])))
	if ae == 0 {
		hF = ap
		hG = bm
		goto fG
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hz + 1
fH:
	af = m.Env.PyObject_Vectorcall(m, ap, hx, hy, ae)
	a = m.M
	Fn3769(m, bm)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto aa
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hB
	if hB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	hC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if af != 0 {
		goto fI
	}
	hE = 0
	hF = hE
	hG = hE
fG:
	aD = 0
	aE = 1007
	aF = hF
	aG = hG
	goto i
fE:
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ht {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ht + 1
fJ:
	hu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hu {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hu + 1
fK:
	hv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hv {
		goto ac
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hw
	if hw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	hx = b + 80
	ap = cl
	hy = 1
	bm = cm
	goto fF
fI:
	sE = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[323])))
	sF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sF)+76))
	if hI == 0 {
		goto fL
	}
	sG = m.T0[hI].(func(*base.Module, int32, int32, int32) int32)(m, c, hH, af)
	a = m.M
	hJ = sG
fM:
	hK = 0
	if hK <= hJ {
		goto fN
	}
	r = 1007
	s = hK
	t = af
	goto b
fL:
	sH = m.Env.PyObject_SetAttr(m, c, hH, af)
	a = m.M
	hJ = sH
	goto fM
fN:
	hL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[310])))
	O = Fn3791(m, sJ)
	a = m.M
	if O == 0 {
		d = 1025
		goto a
	}
	sK = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[324])))
	sL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if hO == 0 {
		goto fO
	}
	sM = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, O, hN)
	a = m.M
	g = sM
fP:
	if g != 0 {
		goto fQ
	}
	cx = 1025
	cy = O
	goto v
fO:
	sN = m.Env.PyObject_GetAttr(m, O, hN)
	a = m.M
	g = sN
	goto fP
fQ:
	hP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hP {
		goto ae
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hQ
	if hQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	sO = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[323])))
	sP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(sP)+72))
	if hS == 0 {
		goto fR
	}
	sQ = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, c, hR)
	a = m.M
	E = sQ
fS:
	if E != 0 {
		goto fT
	}
	hT = 0
	u = hT
	v = 1026
	w = hT
	x = g
	goto d
fR:
	sR = m.Env.PyObject_GetAttr(m, c, hR)
	a = m.M
	E = sR
	goto fS
fT:
	sS = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[325])))
	sT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if hV == 0 {
		goto fU
	}
	sU = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, E, hU)
	a = m.M
	P = sU
fV:
	if P != 0 {
		goto fW
	}
	kI = 1026
	kJ = E
	kK = g
	goto P
fU:
	sV = m.Env.PyObject_GetAttr(m, E, hU)
	a = m.M
	P = sV
	goto fV
fW:
	hW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hW {
		goto af
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hX
	if hX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	sW = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[323])))
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if hZ == 0 {
		goto fX
	}
	sY = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, c, hY)
	a = m.M
	F = sY
fY:
	h0 = 0
	h1 = 1026
	if F != 0 {
		goto fZ
	}
	h2 = 0
	ax = h0
	ay = h1
	az = P
	aA = h2
	aB = h2
	aC = g
	goto r
fX:
	sZ = m.Env.PyObject_GetAttr(m, c, hY)
	a = m.M
	F = sZ
	goto fY
fZ:
	s0 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[326])))
	s1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if h4 == 0 {
		goto f0
	}
	s2 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, F, h3)
	a = m.M
	aq = s2
f1:
	if aq != 0 {
		goto f2
	}
	ax = h0
	ay = h1
	az = P
	aA = 0
	aB = F
	aC = g
	goto r
f0:
	s3 = m.Env.PyObject_GetAttr(m, F, h3)
	a = m.M
	aq = s3
	goto f1
f2:
	h5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h5 {
		goto ag
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h6
	if h6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s5 = m.G32
	if s4 == s5 {
		goto f3
	}
	ib = b + 84
	cp = 0
	ic = -2147483646
	aR = g
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = Fn3796(m, aR, ib, ic)
	a = m.M
	Fn3769(m, cp)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < id {
		goto ah
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ie
	if ie != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto ai
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ii = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ii {
		goto aj
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ij
	if ij != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	if Q != 0 {
		goto f5
	}
	d = 1025
	goto a
f3:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h7 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h7 + 1
f6:
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
f7:
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h9 {
		goto ak
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ia
	if ia != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	ib = b + 80
	cp = co
	ic = 3
	aR = cn
	goto f4
f5:
	s6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[323])))
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if il == 0 {
		goto f8
	}
	s8 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, c, ik)
	a = m.M
	G = s8
f9:
	im = 1025
	if G != 0 {
		goto ga
	}
	r = im
	s = 0
	t = Q
	goto b
f8:
	s9 = m.Env.PyObject_GetAttr(m, c, ik)
	a = m.M
	G = s9
	goto f9
ga:
	ta = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[326])))
	tb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	io = *(*int32)(unsafe.Add(a, uint32(tb)+76))
	if io == 0 {
		goto gb
	}
	tc = m.T0[io].(func(*base.Module, int32, int32, int32) int32)(m, G, in, Q)
	a = m.M
	ip = tc
gc:
	iq = 0
	if ip < iq {
		bu = im
		bv = iq
		bw = G
		bx = Q
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ir {
		goto al
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = is
	if is != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	it = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < it {
		goto am
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iu
	if iu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	te = m.G5
	if el != te {
		goto gd
	}
	iv = m.Env.PyDict_New(m)
	a = m.M
	if iv != 0 {
		ag = iv
		goto an
	}
	d = 1030
	goto a
gb:
	td = m.Env.PyObject_SetAttr(m, G, in, Q)
	a = m.M
	ip = td
	goto gc
l:
	kN = bu
	kO = bv
	kP = 0
	kQ = bw
	kR = bx
	goto es
an:
	tg = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[327])))
	th = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(th)+76))
	if iy == 0 {
		goto ge
	}
	ti = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, c, ix, ag)
	a = m.M
	iz = ti
gf:
	iA = 0
	if iA <= iz {
		goto gg
	}
	u = iA
	v = 1028
	w = 0
	x = ag
	goto d
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	tf = m.G9
	iw = Fn3796(m, tf, b+84, -2147483647)
	a = m.M
	if iw != 0 {
		ag = iw
		goto an
	}
	d = 1030
	goto a
ge:
	tj = m.Env.PyObject_SetAttr(m, c, ix, ag)
	a = m.M
	iz = tj
	goto gf
gg:
	iB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iB {
		goto ao
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iC
	if iC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	tk = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[327])))
	tl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(tl)+72))
	if iE == 0 {
		goto gh
	}
	tm = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, c, iD)
	a = m.M
	h = tm
gi:
	if h != 0 {
		goto gj
	}
	d = 1031
	goto a
gh:
	tn = m.Env.PyObject_GetAttr(m, c, iD)
	a = m.M
	h = tn
	goto gi
gj:
	iF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iF {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iF + 1
gk:
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[328])))
	ar = Fn3791(m, tp)
	a = m.M
	if ar != 0 {
		goto gl
	}
	iG = 0
gm:
	iH = 0
	T = h
	U = 1031
	V = iG
	W = iH
	X = 0
	Y = iH
	Z = h
	goto f
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bn = m.Env.PyObject_VectorcallMethod(m, tt, b+80, int32(-2147483645), int32(0))
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iI {
		goto ap
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iJ
	if iJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iK {
		goto aq
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iL
	if iL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	iM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iM {
		goto ar
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iN
	if iN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ar:
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iO {
		goto as
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	if iP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if bn != 0 {
		goto gp
	}
	d = 1031
	goto a
gl:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[330])))
	aS = Fn3791(m, tr)
	a = m.M
	if aS != 0 {
		goto gn
	}
	iG = ar
	goto gm
gp:
	iQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iQ {
		goto at
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iR
	if iR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	tu = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[327])))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if iT == 0 {
		goto gq
	}
	tw = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, c, iS)
	a = m.M
	f = tw
gr:
	iU = 1032
	if f == 0 {
		d = iU
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iV {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iV + 1
gs:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[331])))
	as = Fn3791(m, tz)
	a = m.M
	if as != 0 {
		goto gt
	}
	aH = f
	aI = 1033
	aJ = f
	goto u
gq:
	tx = m.Env.PyObject_GetAttr(m, c, iS)
	a = m.M
	f = tx
	goto gr
gt:
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[332])))
	aT = Fn3791(m, tB)
	a = m.M
	if aT == 0 {
		iW = 0
		ax = f
		ay = 1033
		az = as
		aA = f
		aB = iW
		aC = iW
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bo = m.Env.PyObject_VectorcallMethod(m, tD, b+80, int32(-2147483645), int32(0))
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iX {
		goto au
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iY
	if iY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	iZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iZ {
		goto av
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i0
	if i0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	i1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i1 {
		goto aw
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i2
	if i2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	i3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i3 {
		goto ax
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i4
	if i4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if bo == 0 {
		d = iU
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < i5 {
		goto ay
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i6
	if i6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	tE = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[327])))
	tF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if i8 == 0 {
		goto gu
	}
	tG = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, c, i7)
	a = m.M
	i = tG
gv:
	i9 = 1037
	if i == 0 {
		d = i9
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ja {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ja + 1
gw:
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[333])))
	at = Fn3791(m, tJ)
	a = m.M
	if at != 0 {
		goto gx
	}
	jb = 1038
	jc = 0
gy:
	jd = 0
	T = jd
	U = jb
	V = jc
	W = i
	X = 0
	Y = jd
	Z = i
	goto f
gu:
	tH = m.Env.PyObject_GetAttr(m, c, i7)
	a = m.M
	i = tH
	goto gv
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bp = m.Env.PyObject_VectorcallMethod(m, tN, b+80, int32(-2147483645), int32(0))
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	ji = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ji {
		goto aB
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jj
	if jj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	jk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jk {
		goto aC
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jl
	if jl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	if bp == 0 {
		d = i9
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jm {
		goto aD
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jn
	if jn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aD:
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e != 0 {
		goto gA
	}
	d = 1043
	goto a
gx:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[334])))
	aU = Fn3791(m, tL)
	a = m.M
	if aU != 0 {
		goto gz
	}
	jb = 1039
	jc = at
	goto gy
gA:
	jo = 0
	jp = 1043
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[335])))
	tQ = m.G5
	tR = m.Env.PyDict_SetItem(m, e, tP, tQ)
	a = m.M
	if tR < jo {
		S = jo
		goto c
	}
	jq = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[336])))
	tU = m.G5
	tV = m.Env.PyDict_SetItem(m, e, tT, tU)
	a = m.M
	if tV < jq {
		S = jq
		goto c
	}
	jr = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[337])))
	tY = m.G5
	tZ = m.Env.PyDict_SetItem(m, e, tX, tY)
	a = m.M
	if tZ < jr {
		S = jr
		goto c
	}
	js = 0
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[338])))
	t2 = m.G26
	t3 = m.Env.PyDict_SetItem(m, e, t1, t2)
	a = m.M
	if t3 < js {
		S = js
		goto c
	}
	jt = 0
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[339])))
	t6 = m.G26
	t7 = m.Env.PyDict_SetItem(m, e, t5, t6)
	a = m.M
	if t7 < jt {
		S = jt
		goto c
	}
	ju = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[340])))
	ua = m.G26
	ub = m.Env.PyDict_SetItem(m, e, t9, ua)
	a = m.M
	if ub < ju {
		S = ju
		goto c
	}
	bq = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[341])))
	ue = m.G26
	uf = m.Env.PyDict_SetItem(m, e, ud, ue)
	a = m.M
	if uf < bq {
		S = bq
		goto c
	}
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[342])))
	R = Fn3791(m, uh)
	a = m.M
	if R == 0 {
		kA = bq
		goto aE
	}
	ui = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[343])))
	uj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if jw == 0 {
		goto gB
	}
	uk = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, R, jv)
	a = m.M
	ah = uk
gC:
	if ah != 0 {
		goto gD
	}
	jx = 0
	kE = bq
	kF = R
	kG = jx
	kH = jx
gE:
	T = 0
	U = 1050
	V = kE
	W = kF
	X = kG
	Y = kH
	Z = e
	goto f
c:
	r = jp
	s = S
	t = e
	goto b
aF:
	kD = 0
	kE = kB
	kF = kD
	kG = kC
	kH = kD
	goto gE
aE:
	kB = kA
	kC = 0
	goto aF
gB:
	ul = m.Env.PyObject_GetAttr(m, R, jv)
	a = m.M
	ah = ul
	goto gC
gD:
	jy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jy {
		goto aG
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jz
	if jz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	jA = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[344])))
	q = Fn3846(m, ah, un, jA)
	a = m.M
	if q == 0 {
		kB = jA
		kC = ah
		goto aF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jB {
		goto aH
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jC
	if jC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	jD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jD {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = jD + 1
gF:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	au = m.Env.PyObject_VectorcallMethod(m, up, b+80, int32(-2147483647), br)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jE {
		goto w
	}
	cq = jE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		jG = cq
		goto gG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jF {
		goto w
	}
	jG = jF
gG:
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jH
	if jH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if au == 0 {
		kA = br
		goto aE
	}
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[346])))
	av = Fn3973(m, au, ur)
	a = m.M
	if av == 0 {
		cr = 0
		T = au
		U = 1051
		V = br
		W = cr
		X = cr
		Y = cr
		Z = e
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jI {
		goto aI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jJ
	if jJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	jK = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[347])))
	uu = m.Env.PyDict_SetItem(m, e, ut, av)
	a = m.M
	if !(jK <= uu) {
		cs = 0
		T = cs
		U = jp
		V = jK
		W = av
		X = cs
		Y = cs
		Z = e
		goto f
	}
	jL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jL {
		goto aJ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jM
	if jM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aJ:
	bs = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[348])))
	ux = m.G5
	uy = m.Env.PyDict_SetItem(m, e, uw, ux)
	a = m.M
	if uy < bs {
		S = bs
		goto c
	}
	uz = m.G5
	if aM == uz {
		goto gH
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		H = aM
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jN + 1
	H = aM
aK:
	uF = m.Env.PyDict_Update(m, e, H)
	a = m.M
	if -1 < uF {
		goto gI
	}
	jP = 1053
	uG = m.G4
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_ExceptionMatches(m, uH)
	a = m.M
	if uI != 0 {
		goto gJ
	}
	bu = jP
	bv = bs
	bw = e
	bx = H
	goto l
gH:
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		jO = 0
		u = jO
		v = 1053
		w = jO
		x = e
		goto d
	}
	uA = m.G5
	if ct != uA {
		H = ct
		goto aK
	}
	uB = m.G1
	uC = m.G16
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	m.Env.PyErr_SetString(m, uD, uB+67114)
	a = m.M
	uE = m.G5
	bu = 1053
	bv = 0
	bw = e
	bx = uE
	goto l
gI:
	jQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jQ {
		goto aL
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jR
	if jR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	uP = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[349])))
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(uQ)+76))
	if jT == 0 {
		goto gK
	}
	uR = m.T0[jT].(func(*base.Module, int32, int32, int32) int32)(m, c, jS, e)
	a = m.M
	jU = uR
gL:
	jV = 0
	if jV <= jU {
		goto gM
	}
	u = jV
	v = 1042
	w = 0
	x = e
	goto d
gJ:
	uJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uK
	uL = m.G1
	uM = m.G16
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = m.Env.PyErr_Format(m, uN, uL+58753, b)
	a = m.M
	bu = jP
	bv = bs
	bw = e
	bx = H
	goto l
gK:
	uS = m.Env.PyObject_SetAttr(m, c, jS, e)
	a = m.M
	jU = uS
	goto gL
gM:
	jW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jW {
		goto aM
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jX
	if jX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[350])))
	I = Fn3791(m, uU)
	a = m.M
	if I == 0 {
		d = 1055
		goto a
	}
	uV = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[349])))
	uW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if jZ == 0 {
		goto gN
	}
	uX = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, c, jY)
	a = m.M
	aw = uX
gO:
	if aw != 0 {
		goto gP
	}
	aH = 0
	aI = 1055
	aJ = I
	goto u
gN:
	uY = m.Env.PyObject_GetAttr(m, c, jY)
	a = m.M
	aw = uY
	goto gO
gP:
	uZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u0 = m.G32
	if uZ == u0 {
		goto gQ
	}
	cw = 0
	j4 = b + 84
	j5 = -2147483647
	aV = I
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ai = Fn3796(m, aV, j4, j5)
	a = m.M
	Fn3769(m, cw)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j6 {
		goto aN
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j7
	if j7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aN:
	j8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j8 {
		goto aO
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = j9
	if j9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aO:
	if ai != 0 {
		goto gS
	}
	d = 1055
	goto a
gQ:
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j0 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = j0 + 1
gT:
	j1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j1 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = j1 + 1
gU:
	j2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j2 {
		goto aP
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j3
	if j3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	cw = cv
	j4 = b + 80
	j5 = 2
	aV = cu
	goto gR
gS:
	u1 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[351])))
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(u2)+76))
	if kb == 0 {
		goto gV
	}
	u3 = m.T0[kb].(func(*base.Module, int32, int32, int32) int32)(m, c, ka, ai)
	a = m.M
	kc = u3
gW:
	kd = 0
	if kd <= kc {
		goto gX
	}
	u = kd
	v = 1055
	w = 0
	x = ai
	goto d
gV:
	u4 = m.Env.PyObject_SetAttr(m, c, ka, ai)
	a = m.M
	kc = u4
	goto gW
gX:
	ke = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ke {
		goto aQ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kf
	if kf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	u5 = m.G5
	if em != u5 {
		goto gY
	}
	kg = m.Env.PyList_New(m, int32(0))
	a = m.M
	if kg != 0 {
		aj = kg
		goto aR
	}
	d = 1058
	goto a
aR:
	u6 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[352])))
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(u7)+76))
	if kj == 0 {
		goto gZ
	}
	u8 = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, c, ki, aj)
	a = m.M
	kk = u8
g0:
	kl = 0
	if kl <= kk {
		goto g1
	}
	u = kl
	v = 1057
	w = 0
	x = aj
	goto d
gY:
	kh = m.Env.PySequence_List(m, em)
	a = m.M
	if kh != 0 {
		aj = kh
		goto aR
	}
	d = 1058
	goto a
gZ:
	u9 = m.Env.PyObject_SetAttr(m, c, ki, aj)
	a = m.M
	kk = u9
	goto g0
g1:
	km = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < km {
		goto aS
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kn
	if kn != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	va = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[353])))
	vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(vb)+76))
	if kp == 0 {
		goto g2
	}
	vc = m.G5
	vd = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, c, ko, vc)
	a = m.M
	kq = vd
g3:
	if 0 <= kq {
		goto g4
	}
	d = 1060
	goto a
g2:
	ve = m.G5
	vf = m.Env.PyObject_SetAttr(m, c, ko, ve)
	a = m.M
	kq = vf
	goto g3
g4:
	kr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kr {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kr + 1
g5:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ks
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bt = m.Env.PyObject_VectorcallMethod(m, vh, b+80, int32(-2147483647), ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kt {
		goto aT
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ku
	if ku != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	if bt == 0 {
		d = 1061
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	kx = m.G5
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ky {
		cz = kx
		goto A
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = ky + 1
	cz = kz
	goto A
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, ui, b, c, iy, uj, uk, iz, fd, ul, um, un, fe, ba, uo, iA int32
	var up, iB, uq, ur, cE, bx, us, ut, uu, uv, iC, iD, cF, cG, cH, ff int32
	var fg, iE, uw, W, ux, uy, cI, cJ, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, uz, cK, iO, iP, iQ, fh, iR, iS, iT, iU, by, iV, uA, uB, fi int32
	var iW, iX, fj, fk, iY, uC, X, uD, uE, cL, cM, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, uF, uG, uH, cN, i7, i8, fl, i9, ja, cO, jb, jc, jd int32
	var uI, je, fm, uJ, jf, uK, uL, aH, jg, jh, ji, jj, jk, fn, fo, jl int32
	var jm, cP, jn, jo, jp, fp, fq, fr, fs, ft, jq, uM, bz, uN, uO, bb int32
	var fu, jr, js, fv, fw, fx, jt, ju, cQ, ah, cR, jv, uP, fy, jw, jx int32
	var bA, fz, jy, jz, fA, jA, jB, jC, fB, jD, uQ, Y, uR, uS, fC, cS int32
	var jE, jF, jG, jH, jI, jJ, jK, uT, uU, bc, cT, jL, jM, jN, fD, jO int32
	var jP, jQ, jR, fE, uV, uW, jS, jT, cU, jU, uX, uY, uZ, fF, jV, u0 int32
	var bB, u1, u2, bd, fG, jW, jX, fH, fI, fJ, jY, jZ, cV, ai, cW, u3 int32
	var u4, u5, bC, j0, j1, fK, fL, j2, j3, j4, j5, j6, u6, j7, fM, u7 int32
	var j8, u8, u9, aI, j9, ka, kb, kc, kd, fN, ke, kf, cX, kg, kh, ki int32
	var kj, cY, cZ, c0, kk, kl, km, kn, va, ko, vb, fO, vc, bD, kp, kq int32
	var vd, ve, vf, kr, fP, vg, fQ, vh, bE, ks, kt, vi, vj, vk, ku, fR int32
	var fS, kv, kw, vl, fT, vm, bF, kx, ky, vn, vo, vp, kz, fU, fV, kA int32
	var kB, vq, fW, vr, bG, kC, kD, vs, vt, vu, kE, fX, fY, vv, fZ, kF int32
	var vw, vx, f0, kG, kH, vy, f1, vz, bH, kI, kJ, vA, vB, vC, kK, f2 int32
	var f3, kL, kM, vD, f4, vE, bI, kN, kO, vF, vG, vH, kP, f5, f6, vI int32
	var f7, kQ, vJ, vK, c1, vL, vM, vN, bJ, c2, vO, vP, kR, kS, vQ, kT int32
	var vR, bK, vS, vT, vU, vV, vW, kU, vX, kV, kW, c3, f8, vY, vZ, v0 int32
	var kX, kY, v1, v2, G, c4, kZ, k0, c5, k1, v3, v4, k2, k3, k4, k5 int32
	var f9, v5, k6, v6, ga, c6, c7, k7, c8, bL, k8, be, x, aj, v7, v8 int32
	var k9, v9, gb, la, gc, lb, gd, lc, ge, ld, le, wa, wb, wc, lf, lg int32
	var gf, lh, li, gg, gh, lj, wd, Z, we, wf, bf, bg, lk, ll, gi, gj int32
	var lm, ln, c9, da, db, dc, wg, wh, dd, lo, lp, lq, gk, lr, ls, de int32
	var lt, lu, lv, lw, ak, df, lx, ly, gl, lz, wi, lA, dg, lB, lC, al int32
	var lD, wj, wk, bh, gm, lE, lF, lG, wl, wm, wn, wo, wp, wq, wr, ws int32
	var lH, lI, wt, bi, gn, gp, lJ, lK, wu, gq, aJ, wv, lL, gr, lM, gs int32
	var lN, ww, aK, P, aa, wx, lO, gt, wy, lP, wz, wA, gu, dh, lQ, lR int32
	var gv, lS, wB, ab, wC, wD, di, dj, lT, lU, lV, lW, lX, lY, lZ, l3 int32
	var l4, dk, dl, l5, l6, gw, l7, l8, wE, wF, gx, K, gy, gz, l9, wG int32
	var wH, ma, mb, bM, mc, dm, md, wI, wJ, me, mf, dn, gA, gB, mg, mh int32
	var mi, do, dp, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, ac int32
	var dq, mv, mw, mx, gC, wK, aL, am, wL, my, wM, wN, wO, wP, wQ, gD int32
	var mz, gE, mA, wR, mB, gF, mC, wS, wT, gG, mD, mE, dr, mF, mG, mH int32
	var ds, mI, mJ, mK, mL, mM, mN, mO, bN, bO, bP, bQ, bR, bS, bj, L int32
	var dt, Q, R, S, gH, mP, gI, wU, gJ, aM, wV, mQ, gK, mR, gL, mS int32
	var wW, mT, mU, mV, gM, wX, wY, du, mW, gN, gO, N, mX, wZ, w0, mY int32
	var mZ, dv, m0, w1, gP, dw, m1, w2, m2, dx, m3, m4, bT, w3, w4, w5 int32
	var w6, gQ, m5, m6, m7, w7, w8, w9, dy, m8, dz, m9, dA, na, dB, y int32
	var xa, dC, bU, xb, nb, bV, xc, bW, xd, xe, xf, nc, nd, aN, aO, aP int32
	var dD, ne, nf, dE, ng, nh, dF, ni, nj, gR, nk, xg, nl, dG, nm, nn int32
	var gS, no, np, gT, nq, xh, nr, dH, ns, nt, gU, gV, nu, nv, nw, xi int32
	var xj, xk, xl, xm, aQ, aR, dI, nx, ny, bX, bY, nz, dJ, nA, nB, nC int32
	var nD, nE, dK, nF, nG, nH, dL, nI, nJ, nK, nL, xn, aS, an, xo, nM int32
	var xp, xq, xr, xs, xt, gW, nN, nO, gX, xu, nP, gY, nQ, xv, xw, gZ int32
	var nR, g0, nS, xx, ao, xy, xz, bZ, b0, nT, nU, g1, g2, nV, nW, ap int32
	var aT, dM, dN, xA, xB, nX, nY, nZ, n0, dO, aq, n1, dP, n2, n3, n4 int32
	var n5, b1, n6, n7, n8, n9, oa, dQ, ob, oc, od, dR, oe, of, og, dS int32
	var oh, oi, oj, dT, ok, ol, om, on, oo, op, oq, xC, xD, p, or, os int32
	var xE, xF, ot, ou, dU, ov, xG, g3, g4, ow, xH, ox, g5, oy, oz, b2 int32
	var xI, xJ, xK, xL, g6, oA, oB, oC, xM, xN, xO, dV, oD, g7, oE, g8 int32
	var oF, oG, oH, g9, b3, b4, oI, oJ, dW, z, oK, oL, oM, xP, dX, b5 int32
	var xQ, oN, xR, b6, xS, oO, xT, xU, oP, oQ, oR, oS, oT, b7, b8, xV int32
	var xW, xX, xY, ha, oU, xZ, oV, x0, x1, oW, oX, x2, oY, x3, bk, x4 int32
	var x5, x6, x7, x8, oZ, x9, ya, o0, o1, dY, hb, yb, yc, yd, o2, o3 int32
	var ye, yf, O, dZ, o4, o5, d0, o6, o7, o8, d1, o9, yg, yh, pa, pb int32
	var pc, pd, hc, yi, pe, yj, hd, d2, d3, pf, d4, b9, he, ar, A, as int32
	var yk, yl, pg, ym, hf, ph, hg, pi, hh, pj, d5, hi, pk, yn, yo, yp int32
	var pl, pm, hj, pn, po, hk, hl, pp, yq, at, yr, ys, bl, ca, pq, pr int32
	var hm, hn, ps, pt, aU, d6, d7, d8, yt, yu, d9, pu, pv, pw, px, py int32
	var ea, pz, pA, pB, pC, au, eb, pD, pE, t, pF, ec, pG, pH, pI, yv int32
	var yw, bm, ho, pJ, pK, pL, yx, yy, yz, yA, yB, yC, yD, yE, pM, pN int32
	var yF, aV, pO, pP, pQ, yG, hp, aW, yH, pR, hq, pS, hr, pT, yI, aX int32
	var ad, T, yJ, pU, hs, yK, pV, yL, yM, ed, pW, ee, pX, pY, pZ, ht int32
	var p0, yN, av, yO, yP, hu, hv, p1, p2, p3, p4, cb, p5, p6, p7, yQ int32
	var yR, ef, p8, p9, qa, qb, qc, eg, qd, qe, hw, qf, yS, cc, yT, yU int32
	var hx, cd, qg, qh, hy, hz, hA, qi, qj, aw, eh, ei, yV, yW, hB, qk int32
	var ql, hC, qm, qn, qo, yX, yY, qp, bn, H, hD, yZ, hE, qq, y0, y1 int32
	var hF, qr, hG, qs, y2, y3, qt, qu, qv, ce, qw, ej, qx, y4, y5, qy int32
	var qz, qA, qB, qC, qD, qE, qF, aY, aZ, ek, qG, qH, qI, qJ, qK, ae int32
	var el, qL, qM, qN, hH, y6, a0, ax, y7, qO, y8, y9, za, zb, zc, hI int32
	var qP, hJ, qQ, zd, qR, hK, qS, ze, zf, hL, qT, qU, em, qV, qW, qX int32
	var en, qY, qZ, q0, q1, q2, q3, q4, eo, ep, eq, er, es, et, eu, cf int32
	var ay, ev, cg, a1, U, V, hM, q5, hN, zg, hO, a2, zh, q6, hP, q7 int32
	var hQ, q8, zi, q9, ra, rb, hR, zj, zk, ew, rc, hS, hT, q, rd, zl int32
	var zm, re, rf, ex, rg, zn, hU, ey, rh, zo, hV, hW, ri, zp, rj, ez int32
	var rk, rl, ch, zq, zr, zs, zt, rm, hX, rn, ro, rp, zu, zv, zw, hY int32
	var hZ, eA, rq, eB, rr, h0, rs, eC, rt, eD, u, zx, ru, zy, ci, a3 int32
	var zz, cj, zA, rv, zB, ck, zC, zD, rw, rx, a4, a5, a6, eE, ry, rz int32
	var eF, rA, rB, eG, zE, rC, rD, eH, rE, rF, rG, rH, eI, rI, rJ, rK int32
	var rL, h1, rM, zF, rN, eJ, rO, rP, eK, eL, rQ, rR, rS, zG, zH, zI int32
	var zJ, zK, bo, bp, bq, eM, rT, rU, rV, eN, rW, rX, rY, rZ, r0, r1 int32
	var r2, eO, r3, r4, r5, eP, r6, r7, r8, r9, zL, a7, az, zM, sa, zN int32
	var zO, zP, zQ, zR, h2, sb, sc, h3, zS, sd, h4, se, zT, zU, h5, sf int32
	var h6, sg, zV, aA, zW, zX, cl, cm, sh, si, h7, h8, sj, sk, aB, a8 int32
	var eQ, eR, zY, zZ, sl, sm, sn, so, eS, aC, sp, eT, sq, sr, ss, st int32
	var cn, su, sv, sw, sx, sy, eU, sz, sA, sB, eV, sC, sD, sE, eW, sF int32
	var sG, sH, eX, sI, sJ, sK, sL, sM, sN, sO, z0, j, sP, sQ, z1, z2 int32
	var sR, sS, h9, sT, z3, ia, eY, sU, z4, ib, eZ, sV, z5, sW, ic, sX int32
	var sY, co, z6, z7, z8, z9, id, sZ, s0, s1, Aa, Ab, Ac, ie, s2, e0 int32
	var s3, e1, s4, ig, s5, s6, ih, s7, s8, cp, cq, cr, s9, ta, e2, v int32
	var tb, tc, td, Ad, Ae, cs, te, Af, ct, Ag, cu, Ah, cv, Ai, Aj, tf int32
	var tg, th, ti, tj, tk, cw, cx, cy, Ak, Al, Am, An, Ao, ii, tl, Ap int32
	var tm, ij, br, a9, tn, to, Aq, e3, e4, tp, tq, tr, Ar, As, At, Au int32
	var Av, ts, aD, af, aE, tt, tu, Aw, tv, tw, ik, il, tx, ty, tz, Ax int32
	var Ay, Az, AA, AB, d, e, f, g, h, tA, B, C, D, w, E, F int32
	var e5, tB, tC, tD, tE, k, l, n, i, o, e6, tF, tG, bs, cz, aF int32
	var s, cA, e7, tH, tI, e8, tJ, tK, tL, tM, AC, tN, tO, AD, I, AE int32
	var J, AF, AG, AH, AI, tP, AJ, tQ, im, tR, in, io, tS, tT, ip, tU int32
	var AK, cB, tV, iq, ir, tW, AL, tX, is, bt, AM, AN, AO, e9, it, tY int32
	var iu, tZ, AP, t0, iv, t1, AQ, t2, cC, iw, AR, ix, fa, t3, t4, fb int32
	var t5, t6, t7, AS, AT, bu, cD, t8, t9, AU, AV, ua, ub, uc, ud, ag int32
	var aG, fc, AW, bv, bw int32
	var AX, AY, ue, uf, AZ, A0, ug, uh int64
	var A1, A2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vR, vW, w6, w9, xm, xL, xO, x3, x8, zt, zw, zK, z9, Ac, Av, AB
	r = 0
	ui = m.G0
	b = ui - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r
	iy = b + 236
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch uj {
	case 0:
		goto da
	case 1:
		goto db
	case 2:
		goto dc
	case 3:
		goto dd
	case 4:
		goto de
	case 5:
		goto df
	case 6:
		goto dg
	default:
		bv = b
		bw = r
	}
l:
	m.G0 = bv + 272
	return bw
T:
	AW = *(*int32)(unsafe.Add(a, uint32(fc)+260))
	bv = fc
	bw = AW
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = -1
	Fn9542(m, ag)
	a = m.M
	fc = aG
	goto T
m:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+248))
	if e7 == 0 {
		goto U
	}
	tH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tH {
		goto U
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = tI
	if tI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(s)+244))
	if e8 == 0 {
		goto V
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < tJ {
		goto V
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = tK
	if tK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
V:
	if aF == 0 {
		goto W
	}
	tL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tL {
		goto W
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tM
	if tM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	AC = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	if AC == 0 {
		ag = bs
		aG = s
		goto d
	}
	tN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+88))
	if tO != 0 {
		goto dh
	}
	I = 0
di:
	AE = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(AE)))
	if I == J {
		goto dj
	}
	AF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+84))
	if -1 < AG {
		goto X
	}
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if AH&64 == 0 {
		goto X
	}
	AI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(AI)+84))
	if -1 < tP {
		goto bA
	}
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if AJ&64 == 0 {
		goto bA
	}
	tQ = 1
	if I == J {
		cB = tQ
		goto n
	}
	im = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if im == 0 {
		goto dk
	}
	tR = *(*int32)(unsafe.Add(a, uint32(im)+8))
	if 1 <= tR {
		goto dl
	}
	tV = 0
dm:
	ix = tV
bB:
	if ix == 0 {
		goto i
	}
dj:
	Fn9660(m, tN, s+232, s+268, s+264)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(s)+232))
	if fa == 0 {
		goto Y
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < t3 {
		goto Y
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = t4
	if t4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
Y:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if fb == 0 {
		goto Z
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < t5 {
		goto Z
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = t6
	if t6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
Z:
	t7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(s))) = t7 + 49206
	AS = m.G6
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	bu = m.Env.PyObject_CallFunction(m, AT, t7+29040, s)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if bu != 0 {
		goto dn
	}
	if cD == 0 {
		goto i
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t8 {
		goto i
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = t9
	if t9 == 0 {
		uc = cD
		goto bC
	}
i:
	ud = m.G1
	Fn9529(m, ud+71926, cA, ud+2456)
	a = m.M
	ag = bs
	aG = s
	goto d
b:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if e6 == 0 {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	tF = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tF {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = tG
	if tG != 0 {
		bs = k
		cz = l
		aF = n
		s = i
		cA = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	bs = k
	cz = l
	aF = n
	s = i
	cA = o
	goto m
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+256))
	if e5 == 0 {
		goto aa
	}
	tB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < tB {
		goto aa
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = tC
	if tC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aa:
	if E == 0 {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < tD {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = tE
	if tE != 0 {
		k = B
		l = C
		n = D
		i = w
		o = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = B
	l = C
	n = D
	i = w
	o = F
	goto b
bD:
	tA = 0
	B = l0
	C = l1
	D = tA
	w = b
	E = tA
	F = 363
	goto c
a:
	B = d
	C = e
	D = 0
	w = f
	E = g
	F = h
	goto c
ab:
	tx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < tx {
		goto bE
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ty
	if ty != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	tz = 0
	Ax = Fn9659(m)
	a = m.M
	if Ax != 0 {
		d = l0
		e = l1
		f = b
		g = tz
		h = dW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ik
	Ay = m.G1
	Az = m.G34
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = m.Env.PyErr_Format(m, AA, Ay+55460, b+112)
	a = m.M
	d = l0
	e = l1
	f = b
	g = tz
	h = dW
	goto a
o:
	tt = m.G5
	*(*int32)(unsafe.Add(a, uint32(af)+260)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	if 1073741823 < tu {
		goto do
	}
	Aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Aw))) = tu + 1
do:
	if aE == 0 {
		ag = aD
		aG = af
		goto d
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tv {
		ag = aD
		aG = af
		goto d
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tw
	if tw != 0 {
		ag = aD
		aG = af
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ag = aD
	aG = af
	goto d
bF:
	ts = 0
	B = l0
	C = l1
	D = ts
	w = b
	E = ts
	F = 386
	goto c
x:
	tp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < tp {
		goto bG
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tq
	if tq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bG:
	tr = 0
	Ar = Fn9659(m)
	a = m.M
	if Ar != 0 {
		d = l0
		e = l1
		f = b
		g = tr
		h = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e4
	As = m.G1
	At = m.G34
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	Av = m.Env.PyErr_Format(m, Au, As+55460, b+224)
	a = m.M
	d = l0
	e = l1
	f = b
	g = tr
	h = e2
	goto a
p:
	tn = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9)+260)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < to {
		ag = br
		aG = a9
		goto d
	}
	Aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(Aq))) = to + 1
	ag = br
	aG = a9
	goto d
ac:
	d = l0
	e = l1
	f = b
	g = 0
	h = ij
	goto a
y:
	cf = eo
	ay = ep
	ev = eq
	cg = er
	a1 = es
	U = et
	V = eu
z:
	switch cf {
	case 0:
		goto dp
	case 1:
		goto dq
	case 2:
		goto dr
	default:
	}
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rV
	eN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eN == rV {
		goto ad
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rW {
		goto ad
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rX
	if rX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ad:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rY
	if cg == rY {
		goto ae
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < rZ {
		goto ae
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r0
	if r0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ae:
	if a1 == 0 {
		goto af
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < r1 {
		goto af
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = r2
	if r2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
af:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eO == 0 {
		goto ag
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < r3 {
		goto ag
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = r4
	if r4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ag:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r5
	eP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eP == r5 {
		goto ah
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < r6 {
		goto ah
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = r7
	if r7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ah:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	zL = m.G15
	if r9 == r8 {
		aC = ay
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	az = *(*int32)(unsafe.Add(a, uint32(zL)))
	if a7 == az {
		goto ai
	}
	zM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(zM)+84))
	if sa&67108864 == 0 {
		goto ds
	}
	zN = Fn9535(m, a7, az)
	a = m.M
	h5 = zN
bH:
	if h5 == 0 {
		aC = ay
		goto A
	}
ai:
	sf = m.G1
	Fn9529(m, sf+71920, ay, sf+2456)
	a = m.M
	Fn9660(m, l1, b+248, b+256, b+252)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sg {
		aA = h6
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = sg + 1
	zV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = zV
dt:
	zW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	zX = m.G32
	if zW == zX {
		goto du
	}
	aB = 0
	a8 = aA
	eQ = -2147483647
	eR = iy
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aB
	zY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = zY
	zZ = Fn9528(m, a8, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zZ
	if aB == 0 {
		goto ak
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sl {
		goto ak
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sm
	if sm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ak:
	sn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < sn {
		goto bI
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = so
	if so != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bI:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eS != 0 {
		goto dv
	}
	aC = 404
A:
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eT = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = ev
	if eT == 0 {
		goto al
	}
	sq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < sq {
		goto al
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = sr
	if sr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	ss = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ss {
		goto am
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = st
	if st != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	cn = 0
	if V == cn {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < su {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = sv
	if sv != 0 {
		d = l0
		e = l1
		f = b
		g = cn
		h = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = l0
	e = l1
	f = b
	g = cn
	h = aC
	goto a
dw:
	if 1073741823 < c2 {
		oW = bJ
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c2 + 1
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[355])))
	oW = x1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oW
	oX = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[356])))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[357])))
	x3 = m.Env.PyObject_GetOptionalAttr(m, x2, oY, b+232)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bk != 0 {
		goto dy
	}
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oY
	x5 = m.G1
	x6 = m.G17
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = m.Env.PyErr_Format(m, x7, x5+77365, b+128)
	a = m.M
dz:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oZ
	d = l0
	e = l1
	f = b
	g = oZ
	h = 386
	goto a
q:
	bj = bN
	L = bO
	dt = bP
	Q = bQ
	R = bR
	S = bS
r:
	switch bj {
	case 0:
		goto dA
	case 1:
		goto dB
	case 2:
		goto dC
	case 3:
		goto dD
	default:
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dK == 0 {
		goto an
	}
	nF = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nF {
		goto an
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nG
	if nG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
an:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nH
	dL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dL == nH {
		goto ao
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nI {
		goto ao
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nJ
	if nJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ao:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	xn = m.G15
	if nL == nK {
		aq = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(nL)+4))
	an = *(*int32)(unsafe.Add(a, uint32(xn)))
	if aS == an {
		goto ap
	}
	xo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(xo)+84))
	if nM&67108864 == 0 {
		goto dE
	}
	xp = Fn9535(m, aS, an)
	a = m.M
	gZ = xp
bJ:
	if gZ == 0 {
		aq = L
		goto B
	}
ap:
	nR = m.G1
	Fn9529(m, nR+71920, L, nR+2456)
	a = m.M
	Fn9660(m, l1, b+256, b+244, b+248)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nS {
		ao = g0
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = nS + 1
	xx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = xx
dF:
	xy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xz = m.G32
	if xy == xz {
		goto dG
	}
	ap = 0
	aT = ao
	dM = -2147483647
	dN = iy
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ap
	xA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = xA
	xB = Fn9528(m, aT, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xB
	if ap == 0 {
		goto ar
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nX {
		goto ar
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nY
	if nY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	nZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nZ {
		goto bK
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = n0
	if n0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bK:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dO != 0 {
		goto dH
	}
	aq = 378
B:
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dP = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = dt
	if dP == 0 {
		goto as
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n2 {
		goto as
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n3
	if n3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
as:
	if R == 0 {
		goto at
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n4 {
		goto at
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n5
	if n5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	b1 = 0
	if Q == b1 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < n6 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = n7
	if n7 != 0 {
		d = l0
		e = l1
		f = b
		g = b1
		h = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	d = l0
	e = l1
	f = b
	g = b1
	h = aq
	goto a
bL:
	va = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[358])))
	if kn == 0 {
		goto dI
	}
	vb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[359])))
	vc = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, ko, fO, vc)
	a = m.M
	if bD == 0 {
		goto dJ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kp {
		f0 = bD
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kp + 1
	f0 = bD
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f0
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kG
	kH = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[358])))
	f1 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[360])))
	vz = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, vy, f1, vz)
	a = m.M
	if bH == kG {
		goto dK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		f3 = bH
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	f3 = bH
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f3
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kL
	kM = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[358])))
	f4 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[361])))
	vE = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, vD, f4, vE)
	a = m.M
	if bI == kL {
		goto dL
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kN {
		f6 = bI
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kN + 1
	f6 = bI
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	vI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[362])))
	kQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < kQ {
		c1 = f7
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = kQ + 1
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[362])))
	c1 = vK
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	vL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	vM = m.G5
	vN = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[355])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if vL != vM {
		goto dw
	}
	if 1073741823 < c2 {
		kR = bJ
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c2 + 1
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[355])))
	kR = vP
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kR
	kS = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[356])))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[357])))
	vR = m.Env.PyObject_GetOptionalAttr(m, vQ, kT, b+232)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != 0 {
		goto dN
	}
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kT
	vT = m.G1
	vU = m.G17
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_Format(m, vV, vT+77365, b+16)
	a = m.M
dO:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kU
	d = l0
	e = l1
	f = b
	g = kU
	h = 363
	goto a
bP:
	eo = 3
	ep = kk
	eq = fp
	er = kl
	es = km
	et = fr
	eu = fq
	goto y
C:
	eo = 2
	ep = cY
	eq = fp
	er = cZ
	es = c0
	et = fr
	eu = fq
	goto y
av:
	eo = 1
	ep = jU
	eq = fp
	er = fK
	es = cU
	et = fr
	eu = fq
	goto y
dP:
	bN = 3
	bO = 375
	bP = cF
	bQ = cG
	bR = cH
	bS = iQ
	goto q
bQ:
	bN = 2
	bO = ki
	bP = cF
	bQ = cG
	bR = cH
	bS = kj
	goto q
dQ:
	bN = 1
	bO = iV
	bP = cF
	bQ = cG
	bR = cH
	bS = by
	goto q
dg:
	if l2 != 0 {
		br = l0
		a9 = b
		goto p
	}
	ij = 408
	goto ac
df:
	j6 = 0
	if l2 != 0 {
		goto dR
	}
	d = l0
	e = l1
	f = b
	g = j6
	h = 407
	goto a
de:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fs
	if l2 == fs {
		cY = 398
		cZ = r
		c0 = fs
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < jq {
		bz = ft
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = jq + 1
	uM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bz = uM
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bz
	uN = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	uO = m.G32
	if uN == uO {
		goto dT
	}
	cQ = b + 236
	ah = 0
	cR = -2147483648
aw:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	uP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fy = Fn9528(m, uP, cQ, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fy
	if ah == jv {
		goto ax
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bA
	fz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jy {
		goto bR
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = jz
	if jz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	if fy != 0 {
		goto dU
	}
	kk = 399
	kl = bA
	km = 0
	goto bP
dd:
	jp = 0
	if l2 != 0 {
		aD = l0
		af = b
		aE = jp
		goto o
	}
	d = l0
	e = l1
	f = b
	g = jp
	h = 383
	goto a
dc:
	jd = 0
	if l2 != 0 {
		goto dV
	}
	d = l0
	e = l1
	f = b
	g = jd
	h = 382
	goto a
db:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ff
	if l2 == ff {
		ki = 374
		kj = ff
		goto bQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iE = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < iE {
		W = fg
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = iE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = uw
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = W
	ux = *(*int32)(unsafe.Add(a, uint32(W)+4))
	uy = m.G32
	if ux == uy {
		goto dX
	}
	iJ = 0
	iK = W
	iL = b + 236
	iM = -2147483648
dY:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iJ
	uz = Fn9528(m, iK, iL, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uz
	cK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cK == iN {
		goto ay
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iO {
		goto ay
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iP
	if iP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ay:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iQ
	fh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iR = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < iR {
		goto bS
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = iS
	if iS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bS:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if iU == iT {
		goto dP
	}
	by = 0
	iV = 375
	uA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uB = Fn9617(m, uA, by, iU)
	a = m.M
	if uB < by {
		ki = iV
		kj = by
		goto bQ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iW = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < iW {
		goto bT
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = iX
	if iX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bT:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < iY {
		X = fk
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = iY + 1
	uC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = uC
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	uD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	uE = m.G32
	if uD == uE {
		goto d0
	}
	i3 = fj
	i4 = X
	i5 = b + 236
	i6 = -2147483646
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = i3
	uF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = uG
	uH = Fn9528(m, i4, i5, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uH
	cN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cN == 0 {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i7 {
		goto az
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i8
	if i8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cO != 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bN = 4
	bO = 376
	bP = cF
	bQ = cG
	bR = cH
	bS = by
	goto q
da:
	uk = m.G5
	if l2 == uk {
		goto d3
	}
	iz = 330
	fd = 0
	if l2 == fd {
		d = l0
		e = l1
		f = b
		g = fd
		h = iz
		goto a
	}
	ul = m.G1
	um = m.G16
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	m.Env.PyErr_SetString(m, un, ul+38697)
	a = m.M
	d = l0
	e = l1
	f = b
	g = fd
	h = iz
	goto a
d3:
	fe = 0
	ba = m.Env.PyList_New(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ba
	if ba == 0 {
		k = l0
		l = l1
		n = fe
		i = b
		o = 348
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	uo = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[363])))
	up = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(up)+72))
	if iB == 0 {
		goto d4
	}
	uq = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, ba, iA)
	a = m.M
	cE = uq
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cE
	if cE != 0 {
		goto d6
	}
	k = l0
	l = l1
	n = fe
	i = b
	o = 349
	goto b
d4:
	ur = m.Env.PyObject_GetAttr(m, ba, iA)
	a = m.M
	cE = ur
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	us = m.G26
	if bx == us {
		goto bV
	}
	ut = m.G14
	if bx == ut {
		goto bV
	}
	uu = m.G5
	if bx != uu {
		goto d7
	}
bV:
	uv = m.G26
	kn = base.B2i32(bx == uv)
	goto bL
d7:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	if iC <= iD {
		kn = iD
		goto bL
	}
	d = l0
	e = l1
	f = b
	g = iC
	h = 351
	goto a
dX:
	cI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iF {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iF + 1
d8:
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iG + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cJ
	iH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iH {
		goto bW
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iI
	if iI != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bW:
	iJ = cI
	iK = cJ
	iL = b + 232
	iM = 1
	goto dY
d0:
	cL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iZ + 1
ea:
	i0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = i0 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cM
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i1 {
		goto bX
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = i2
	if i2 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	i3 = cL
	i4 = cM
	i5 = b + 232
	i6 = 3
	goto d1
d2:
	jb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jb {
		goto bY
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jc
	if jc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	goto dQ
dV:
	uI = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[364])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	uJ = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if jf == 0 {
		goto ec
	}
	uK = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, fm, je)
	a = m.M
	aH = uK
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aH
	jg = 383
	if aH == 0 {
		d = l0
		e = l1
		f = b
		g = jd
		h = jg
		goto a
	}
	jh = Fn9656(m, l0, aH, b+260)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ji {
		goto bZ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jj
	if jj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bZ:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jk
	if jh == 1 {
		goto ee
	}
	if jh != 0 {
		B = l0
		C = l1
		D = 0
		w = b
		E = jk
		F = jg
		goto c
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jl = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < jl {
		aD = l0
		af = b
		aE = fn
		goto o
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = jm
	if jm != 0 {
		aD = l0
		af = b
		aE = fn
		goto o
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	aD = l0
	af = b
	aE = fn
	goto o
ec:
	uL = m.Env.PyObject_GetAttr(m, fm, je)
	a = m.M
	aH = uL
	goto ed
ee:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cP == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jn {
		goto aA
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jo
	if jo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	fc = b
	goto T
dT:
	bb = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bb
	fu = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jr {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = jr + 1
ef:
	js = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < js {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = js + 1
eg:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fw = 1
	fx = b + 232
	jt = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jt {
		cQ = fx
		ah = bb
		cR = fw
		goto aw
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ju
	if ju != 0 {
		cQ = fx
		ah = bb
		cR = fw
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cQ = fx
	ah = bb
	cR = fw
	goto aw
dU:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fy
	jA = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jA {
		goto b0
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = jB
	if jB != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b0:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jC
	fB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jD = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < jD {
		Y = fB
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = jD + 1
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = uQ
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Y
	uR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	uS = m.G32
	if uR == uS {
		goto ei
	}
	jI = b + 236
	jJ = Y
	jK = -2147483647
ej:
	uT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uU
	bc = Fn9528(m, jJ, jI, jK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	cT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cT == 0 {
		goto aB
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jL {
		goto aB
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jM
	if jM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aB:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jN
	fD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jO = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < jO {
		goto b1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = jP
	if jP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
b1:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jQ
	jR = 400
	if bc == jQ {
		cY = jR
		cZ = bA
		c0 = jN
		goto C
	}
	fE = 0
	uV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uW = Fn9617(m, uV, fE, bc)
	a = m.M
	if uW < fE {
		cY = jR
		cZ = bA
		c0 = fE
		goto C
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jS {
		goto b2
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jT
	if jT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cU
	jU = 401
	uX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	uZ = Fn9617(m, uX, 2, uY)
	a = m.M
	if uZ < cU {
		cY = jU
		cZ = bA
		c0 = cU
		goto C
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < jV {
		bB = fF
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = jV + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = u0
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bB
	u1 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	u2 = m.G32
	if u1 == u2 {
		goto el
	}
	cV = b + 236
	ai = 0
	cW = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ai
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bC = Fn9528(m, u5, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	if ai == 0 {
		goto aD
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j0 {
		goto aD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j1
	if j1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	j2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < j2 {
		goto b3
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = j3
	if j3 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	if bC != 0 {
		goto em
	}
	kk = 402
	kl = fK
	km = 0
	goto bP
ei:
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fC
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < jE {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = jE + 1
en:
	jF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jF {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = jF + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cS
	jG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jG {
		goto b4
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jH
	if jH != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b4:
	jI = b + 232
	jJ = cS
	jK = 2
	goto ej
el:
	bd = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bd
	fG = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jW {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = jW + 1
ep:
	jX = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jX {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = jX + 1
eq:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fG
	fI = 3
	fJ = b + 232
	jY = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jY {
		cV = fJ
		ai = bd
		cW = fI
		goto aC
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jZ
	if jZ != 0 {
		cV = fJ
		ai = bd
		cW = fI
		goto aC
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	cV = fJ
	ai = bd
	cW = fI
	goto aC
em:
	j4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j4 {
		goto av
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = j5
	if j5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto av
dR:
	u6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[364])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(u7)+72))
	if j8 == 0 {
		goto er
	}
	u8 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, fM, j7)
	a = m.M
	aI = u8
es:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aI
	j9 = 408
	if aI == 0 {
		d = l0
		e = l1
		f = b
		g = j6
		h = j9
		goto a
	}
	ka = Fn9656(m, l0, aI, b+260)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kb {
		goto b5
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kc
	if kc != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b5:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kd
	if ka == 1 {
		goto et
	}
	if ka != 0 {
		B = l0
		C = l1
		D = 0
		w = b
		E = kd
		F = j9
		goto c
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ke = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ke {
		br = l0
		a9 = b
		goto p
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = kf
	if kf != 0 {
		br = l0
		a9 = b
		goto p
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	br = l0
	a9 = b
	goto p
er:
	u9 = m.Env.PyObject_GetAttr(m, fM, j7)
	a = m.M
	aI = u9
	goto es
et:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cX == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kg {
		goto aE
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kh
	if kh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	fc = b
	goto T
dI:
	vg = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[365])))
	vh = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, ko, fQ, vh)
	a = m.M
	if bE == 0 {
		goto eu
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ks {
		fS = bE
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ks + 1
	fS = bE
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fS
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kv
	kw = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[358])))
	fT = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[366])))
	vm = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, vl, fT, vm)
	a = m.M
	if bF == kv {
		goto ev
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kx {
		fV = bF
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = kx + 1
	fV = bF
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fV
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kA
	kB = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[358])))
	fW = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[367])))
	vr = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, vq, fW, vr)
	a = m.M
	if bG == kA {
		goto ew
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kC {
		fY = bG
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kC + 1
	fY = bG
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	vv = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[368])))
	kF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kF {
		c1 = fZ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kF + 1
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[368])))
	c1 = vx
	goto au
dJ:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto b9
	}
	vd = m.G20
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = m.Env.PyErr_GivenExceptionMatches(m, kq, ve)
	a = m.M
	if vf != 0 {
		goto ex
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kr
	k = l0
	l = l1
	n = kr
	i = b
	o = 352
	goto b
b9:
	fP = Fn9538(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fP
	if fP != 0 {
		f0 = fP
		goto bM
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 352
	goto b
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
eu:
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto ca
	}
	vi = m.G20
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	vk = m.Env.PyErr_GivenExceptionMatches(m, kt, vj)
	a = m.M
	if vk != 0 {
		goto ey
	}
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ku
	k = l0
	l = l1
	n = ku
	i = b
	o = 357
	goto b
ca:
	fR = Fn9538(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fR
	if fR != 0 {
		fS = fR
		goto b6
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 357
	goto b
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ca
ev:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto cb
	}
	vn = m.G20
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_GivenExceptionMatches(m, ky, vo)
	a = m.M
	if vp != 0 {
		goto ez
	}
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kz
	k = l0
	l = l1
	n = kz
	i = b
	o = 358
	goto b
cb:
	fU = Fn9538(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fU
	if fU != 0 {
		fV = fU
		goto b7
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 358
	goto b
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
ew:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD == 0 {
		goto cc
	}
	vs = m.G20
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, kD, vt)
	a = m.M
	if vu != 0 {
		goto eA
	}
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kE
	k = l0
	l = l1
	n = kE
	i = b
	o = 359
	goto b
cc:
	fX = Fn9538(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fX
	if fX != 0 {
		fY = fX
		goto b8
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 359
	goto b
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
dK:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto cd
	}
	vA = m.G20
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = m.Env.PyErr_GivenExceptionMatches(m, kJ, vB)
	a = m.M
	if vC != 0 {
		goto eB
	}
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kK
	k = l0
	l = l1
	n = kK
	i = b
	o = 353
	goto b
cd:
	f2 = Fn9538(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	if f2 != 0 {
		f3 = f2
		goto bN
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 353
	goto b
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
dL:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto ce
	}
	vF = m.G20
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = m.Env.PyErr_GivenExceptionMatches(m, kO, vG)
	a = m.M
	if vH != 0 {
		goto eC
	}
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kP
	k = l0
	l = l1
	n = kP
	i = b
	o = 354
	goto b
ce:
	f5 = Fn9538(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f5
	if f5 != 0 {
		f6 = f5
		goto bO
	}
	k = l0
	l = l1
	n = 0
	i = b
	o = 354
	goto b
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	vX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = vX
	kV = b + 236
	kW = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[369])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[370])))
	if f8 != vY {
		goto eD
	}
	kX = 24
eE:
	kY = *(*int32)(unsafe.Add(a, uint32(c3+kX)))
	if kY == 0 {
		goto cf
	}
	v1 = m.T0[kY].(func(*base.Module, int32, int32, int32, int32) int32)(m, c3, kV, -2147483646, 0)
	a = m.M
	G = v1
eF:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c4
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto cg
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	c5 = 363
	if G != 0 {
		goto eG
	}
	B = l0
	C = l1
	D = c4
	w = b
	E = 0
	F = c5
	goto c
cf:
	v2 = m.Env.PyObject_VectorcallDict(m, c3, kV, int32(-2147483646), int32(0))
	a = m.M
	G = v2
	goto eF
eD:
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+85)))
	if vZ&8 == 0 {
		goto cf
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(f8)+28))
	kX = v0
	goto eE
eG:
	k1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v3 = m.G11
	if k1 == v3 {
		goto eH
	}
	v4 = m.G13
	if k1 != v4 {
		goto eI
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = G
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k3 {
		c8 = k2
		bL = k2
		goto aF
	}
	k4 = k3 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = k4
	k5 = 0
	ga = k4
	c6 = k5
	c7 = k5
eJ:
	if 1073741823 < ga {
		c8 = c6
		bL = c7
		goto aF
	}
	k7 = ga + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k7
	if k7 != 0 {
		c8 = c6
		bL = c7
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c8 = c6
	bL = c7
aF:
	k8 = b + 236
	be = c5
	x = c8
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bL != 0 {
		goto eK
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v8 = m.G11
	k9 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if v7 != v8 {
		goto eL
	}
	if k9 <= x {
		goto D
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(v9+x<<2)))
	la = *(*int32)(unsafe.Add(a, uint32(gb)))
	if la < 1073741824 {
		gd = gb
		lc = la
		goto ch
	}
	ge = gb
ci:
	lw = ge
	ak = x + 1
eM:
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lw
	if df == 0 {
		goto aG
	}
	lx = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lx {
		goto aG
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ly
	if ly != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lz = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < lz {
		lA = gl
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = lz + 1
	wi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lA = wi
eN:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lA
	if dg == 0 {
		goto aH
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lB {
		goto aH
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lC
	if lC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	al = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	wj = m.G27
	wk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[368])))
	if lD != wj {
		goto eO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if gm&1 == 0 {
		goto eP
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lE {
		gn = bh
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = lE + 1
	gn = bh
cj:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lJ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lJ {
		goto ck
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lK
	if lK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gn
	wu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gq = wu
eQ:
	aJ = *(*int32)(unsafe.Add(a, uint32(gq)))
	if aJ == 0 {
		goto eR
	}
	wv = m.G5
	if aJ != wv {
		goto eS
	}
eR:
	lL = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if lL != 0 {
		gq = lL
		goto eQ
	}
	gr = 0
	aK = gr
	P = gr
	aa = gr
eT:
	wx = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[371])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wy = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(wy)+72))
	if lP == 0 {
		goto eU
	}
	wz = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, gt, lO)
	a = m.M
	gu = wz
eV:
	if gu == 0 {
		goto eW
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gu
	if dh == 0 {
		goto aI
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lQ {
		goto aI
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lR
	if lR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lS = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < lS {
		ab = gv
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = lS + 1
	wB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ab = wB
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	wC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	wD = m.G32
	if wC == wD {
		goto eY
	}
	lX = ab
	lY = -2147483648
	lZ = k8
	l3 = 0
eZ:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l3
	dk = Fn9528(m, lX, lZ, lY)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dl == l4 {
		goto aJ
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < l5 {
		goto aJ
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = l6
	if l6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	l7 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < l7 {
		goto cl
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = l8
	if l8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
cl:
	if dk == 0 {
		goto cm
	}
	wE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	wF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = Fn9657(m, wE, wF)
	a = m.M
	if gx != 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	do = 366
	dp = dk
e1:
	mj = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mj {
		ac = do
		goto E
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mk
	if mk != 0 {
		ac = do
		goto E
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	ac = do
E:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dq == 0 {
		goto aK
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mv {
		goto aK
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mw
	if mw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aK:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mx
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	wK = m.G15
	if gC == mx {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	am = *(*int32)(unsafe.Add(a, uint32(wK)))
	if aL != am {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	dr = gC
e3:
	mF = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mF {
		goto aL
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mG
	if mG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aL:
	mH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aK
	if ds == 0 {
		goto aM
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mI {
		goto aM
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mJ
	if mJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aM:
	if P == 0 {
		goto aN
	}
	mK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mK {
		goto aN
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mL
	if mL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	if aa == 0 {
		be = ac
		x = ak
		goto e
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mM {
		be = ac
		x = ak
		goto e
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mN
	if mN != 0 {
		be = ac
		x = ak
		goto e
	}
	mO = ac
e4:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	be = mO
	x = ak
	goto e
eI:
	f9 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f9
	if f9 == 0 {
		B = l0
		C = l1
		D = c4
		w = b
		E = G
		F = c5
		goto c
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(v5)+112))
	if k6 == 0 {
		B = l0
		C = l1
		D = c4
		w = b
		E = G
		F = c5
		goto c
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ga = v6
	c6 = -1
	c7 = k6
	goto eJ
e5:
	Fn9525(m, l1, P, aK, aa)
	a = m.M
	ij = ac
	goto ac
D:
	lf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lf {
		goto cn
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lg
	if lg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cn:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	lh = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lh {
		goto co
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = li
	if li != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
co:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < lj {
		Z = gh
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = lj + 1
	wd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = wd
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Z
	we = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	wf = m.G32
	if we == wf {
		goto e7
	}
	c9 = Z
	da = gg
	db = -2147483647
	dc = k8
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	wg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = wg
	wh = Fn9528(m, c9, dc, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wh
	dd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dd == 0 {
		goto aP
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lo {
		goto aP
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lp
	if lp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aP:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lq
	gk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	lr = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lr {
		goto cp
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = ls
	if ls != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if de != 0 {
		goto e8
	}
	bs = l0
	cz = l1
	aF = lq
	s = b
	cA = 369
	goto m
eK:
	ld = m.T0[bL].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	if ld != 0 {
		lw = ld
		ak = x
		goto eM
	}
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto D
	}
	wa = m.G15
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = Fn9555(m, le, wb)
	a = m.M
	if wc == 0 {
		goto bD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ch:
	*(*int32)(unsafe.Add(a, uint32(gd))) = lc + 1
	ge = gd
	goto ci
eL:
	if k9 <= x {
		goto D
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj+x<<2+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lb {
		ge = gc
		goto ci
	}
	gd = gc
	lc = lb
	goto ch
e7:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lk {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = lk + 1
e9:
	ll = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ll {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ll + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	gi = 2
	gj = b + 232
	lm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lm {
		c9 = bg
		da = bf
		db = gi
		dc = gj
		goto aO
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ln
	if ln != 0 {
		c9 = bg
		da = bf
		db = gi
		dc = gj
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c9 = bg
	da = bf
	db = gi
	dc = gj
	goto aO
e8:
	lt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lt {
		goto cq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lu
	if lu != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cq:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lv
	bN = lv
	bO = be
	bP = r
	bQ = r
	bR = r
	bS = r
	goto q
s:
	if bi == 0 {
		goto bD
	}
	gn = bi
	goto cj
fb:
	lH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if lF != 0 {
		goto fc
	}
	lI = lH
fd:
	wt = m.Env.PyLong_FromLong(m, lI+1)
	a = m.M
	bi = wt
	goto s
eO:
	wq = m.G25
	if lD != wq {
		goto fe
	}
	A1 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	wr = m.Env.PyFloat_FromDouble(m, base.F64_add(A1, float64(1)))
	a = m.M
	bi = wr
	goto s
eP:
	lF = gm & 2
	lG = int32(uint32(gm) >> 3)
	if lG == 1 {
		goto fb
	}
	if lG != 2 {
		goto ff
	}
	AX = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	AY = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	ue = AX<<30 | AY
	if lF != 0 {
		goto fg
	}
	uf = ue
fh:
	wl = m.Env.PyLong_FromLongLong(m, uf+1)
	a = m.M
	bi = wl
	goto s
ff:
	wm = m.G27
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+48))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = m.T0[wo].(func(*base.Module, int32, int32) int32)(m, al, bh)
	a = m.M
	bi = wp
	goto s
fg:
	uf = 0 - ue
	goto fh
fe:
	ws = m.Env.PyNumber_Add(m, al, bh)
	a = m.M
	bi = ws
	goto s
fc:
	lI = 0 - lH
	goto fd
eS:
	lM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lM {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lM + 1
fi:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < lN {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = lN + 1
fj:
	ww = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	aK = aJ
	P = gs
	aa = ww
	goto eT
eU:
	wA = m.Env.PyObject_GetAttr(m, gt, lO)
	a = m.M
	gu = wA
	goto eV
F:
	goto e5
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ac = mu
	goto E
cm:
	mu = 366
	goto cr
cs:
	ml = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ml {
		goto ct
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mm
	if mm != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ct:
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mn
	if P == mn {
		goto aQ
	}
	mo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mo {
		goto aQ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mp
	if mp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	if aK == 0 {
		goto aR
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mq {
		goto aR
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mr
	if mr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	if aa == 0 {
		x = ak
		goto e
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ms {
		x = ak
		goto e
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mt
	if mt != 0 {
		x = ak
		goto e
	}
	mO = be
	goto e4
cu:
	mg = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < mg {
		goto cv
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = mh
	if mh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cv:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mi
	if gB == mi {
		ac = gA
		goto E
	}
	do = gA
	dp = gB
	goto e1
eW:
	me = 365
	mf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if mf == 0 {
		mu = me
		goto cr
	}
	dn = mf
	gA = me
	gB = 0
	goto cu
eY:
	di = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lT {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = lT + 1
fk:
	lU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lU {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = lU + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
	lV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lV {
		goto cw
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lW
	if lW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cw:
	lX = dj
	lY = 1
	lZ = b + 232
	l3 = di
	goto eZ
e0:
	K = m.Env.PyList_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	if K == 0 {
		dn = gx
		gA = 366
		gB = dk
		goto cu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(gy))) = dk
	gz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < l9 {
		ma = gz
		mb = gy
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = l9 + 1
	wG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	wH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ma = wH
	mb = wG
fm:
	*(*int32)(unsafe.Add(a, uint32(mb)+8)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mc = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if mc <= dm {
		goto cx
	}
	if dm <= mc>>1 {
		goto cx
	}
	md = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < md {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = md + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dm + 1
	wI = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(wI+dm<<2))) = K
	goto cs
cx:
	wJ = m.Env.PyList_Append(m, bM, K)
	a = m.M
	if wJ == -1 {
		goto cm
	}
	goto cs
e2:
	wL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	my = *(*int32)(unsafe.Add(a, uint32(wL)+84))
	if my&67108864 == 0 {
		goto fo
	}
	wM = Fn9535(m, aL, am)
	a = m.M
	gG = wM
cy:
	if gG == 0 {
		goto F
	}
cz:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = mE
	if mD == mE {
		goto aL
	}
	dr = mD
	goto e3
fo:
	wN = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+84))
	if -1 < wO {
		goto G
	}
	if -1 < my {
		goto G
	}
	wP = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if wP&1073741824 == 0 {
		goto G
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if wQ&64 == 0 {
		goto G
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+172))
	if gD == 0 {
		goto fp
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if mz < 1 {
		goto F
	}
	gE = gD + 16
	mA = mz
fq:
	wR = *(*int32)(unsafe.Add(a, uint32(gE)))
	if wR == am {
		goto cz
	}
	mB = mA + -1
	if mB == 0 {
		goto F
	}
	gE = gE + 4
	mA = mB
	goto fq
G:
	wT = m.Env.PyErr_GivenExceptionMatches(m, aL, am)
	a = m.M
	gG = wT
	goto cy
fp:
	gF = aL
fr:
	if gF == 0 {
		goto fs
	}
	mC = *(*int32)(unsafe.Add(a, uint32(gF)+128))
	if mC != am {
		gF = mC
		goto fr
	}
	goto cz
fs:
	wS = m.G23
	gG = base.B2i32(am == wS)
	goto cy
H:
	bj = 4
	goto r
I:
	bj = 0
	goto r
ft:
	if gI != 0 {
		goto fu
	}
	xC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aD = l0
	af = b
	aE = xC
	goto o
dD:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = nz
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dJ == nz {
		goto aS
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nA {
		goto aS
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nB
	if nB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aS:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nC
	if S == nC {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto H
t:
	bj = 3
	L = bX
	S = bY
	goto r
dC:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dI == 0 {
		bX = L
		bY = S
		goto t
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nx {
		bX = L
		bY = S
		goto t
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = ny
	if ny != 0 {
		bX = L
		bY = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	bX = L
	bY = S
	goto t
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	wX = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	if wX == 0 {
		goto fv
	}
	wY = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	du = *(*int32)(unsafe.Add(a, uint32(wY)))
	mW = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mW {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mW + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = du
	N = du
fx:
	mX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wZ = m.G13
	if mX == wZ {
		goto fy
	}
	w0 = m.G11
	if mX != w0 {
		goto fz
	}
	mY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mY != 3 {
		bT = mY
		goto cA
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < m0 {
		gP = mZ
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = m0 + 1
	w1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gP = w1
fA:
	dw = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < m1 {
		m2 = gP
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = m1 + 1
	w2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m2 = w2
fB:
	dx = *(*int32)(unsafe.Add(a, uint32(m2)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < m3 {
		aN = dv
		aO = dw
		aP = dx
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = m3 + 1
	aN = dv
	aO = dw
	aP = dx
j:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	if dD == 0 {
		goto aT
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ne {
		goto aT
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nf
	if nf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	if dE == 0 {
		goto aU
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ng {
		goto aU
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nh
	if nh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	if dF == 0 {
		goto aV
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ni {
		goto aV
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nj
	if nj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aV:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	nk = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nk {
		nl = gR
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = nk + 1
	xg = *(*int32)(unsafe.Add(a, uint32(b)+256))
	nl = xg
fC:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nl
	if dG == 0 {
		goto aW
	}
	nm = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nm {
		goto aW
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nn
	if nn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	no = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < no {
		goto cB
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = np
	if np != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nq = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nq {
		nr = gT
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nq + 1
	xh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	nr = xh
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dH == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ns {
		goto aX
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nt
	if nt != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	bw = nr
	goto l
dA:
	gH = 0
	mP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gI = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	if gI == -1 {
		d = l0
		e = l1
		f = b
		g = gH
		h = 370
		goto a
	}
	if gI < 2 {
		goto ft
	}
	wU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gJ = wU
fE:
	aM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if aM == 0 {
		goto fF
	}
	wV = m.G5
	if aM != wV {
		goto fG
	}
fF:
	mQ = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if mQ != 0 {
		gJ = mQ
		goto fE
	}
	gK = 0
	mT = gK
	mU = gK
	mV = gK
fH:
	bj = 1
	dt = mT
	Q = mU
	R = mV
	goto r
fG:
	mR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mR {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = mR + 1
fI:
	gL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mS {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mS + 1
fJ:
	wW = m.Env.PyException_GetTraceback(m, aM)
	a = m.M
	mT = aM
	mU = wW
	mV = gL
	goto fH
fv:
	gN = 0
	gO = Fn9620(m, gM, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gO
	if gO == gN {
		bX = 373
		bY = gN
		goto t
	}
	N = gO
	goto fx
f:
	bj = 2
	L = aQ
	S = aR
	goto r
aY:
	nu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nu {
		goto cC
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nv
	if nv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cC:
	nw = 0
	xi = Fn9659(m)
	a = m.M
	if xi != 0 {
		aQ = dB
		aR = nw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	xj = m.G1
	xk = m.G34
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_Format(m, xl, xj+55460, b+64)
	a = m.M
	aQ = dB
	aR = nw
	goto f
fz:
	dB = 373
	y = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if y != 0 {
		goto fK
	}
	aQ = dB
	aR = 0
	goto f
fL:
	dy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < m8 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = m8 + 1
fM:
	dz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < m9 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = m9 + 1
fN:
	dA = *(*int32)(unsafe.Add(a, uint32(N)+24))
	na = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < na {
		aN = dy
		aO = dz
		aP = dA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = na + 1
	aN = dy
	aO = dz
	aP = dA
	goto j
cA:
	if bT < 4 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	w3 = m.G1
	w4 = m.G34
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_Format(m, w5, w3+106415, b+32)
	a = m.M
	aQ = 373
	aR = 0
	goto f
fy:
	m4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if m4 == 3 {
		goto fL
	}
	bT = m4
	goto cA
fO:
	gQ = 0
	m5 = 373
	if bT < gQ {
		aQ = m5
		aR = gQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	m6 = m.G1
	if bT == 1 {
		goto fP
	}
	m7 = 29040
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m6 + m7
	w7 = m.G34
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_Format(m, w8, m6+55460, b+48)
	a = m.M
	aQ = m5
	aR = gQ
	goto f
fP:
	m7 = 106951
	goto fQ
fK:
	xa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(xa)+112))
	bU = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bU
	xb = m.G1
	nb = 0
	if bU == nb {
		gU = xb + 29040
		gV = nb
		goto aY
	}
	bV = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	xc = m.G1
	if bV == 0 {
		gU = xc + 106951
		gV = 1
		goto aY
	}
	bW = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	xd = m.G1
	if bW == 0 {
		gU = xd + 29040
		gV = 2
		goto aY
	}
	xe = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xf = Fn9658(m, xe, 3)
	a = m.M
	if xf < 0 {
		aQ = dB
		aR = y
		goto f
	}
	nc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nc {
		aN = bU
		aO = bV
		aP = bW
		goto j
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nd
	if nd != 0 {
		aN = bU
		aO = bV
		aP = bW
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aN = bU
	aO = bV
	aP = bW
	goto j
dH:
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto cD
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cD:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oa
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dQ == oa {
		goto aZ
	}
	ob = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ob {
		goto aZ
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oc
	if oc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aZ:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = od
	dR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dR == od {
		goto a0
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto a0
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
a0:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = og
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dS == og {
		goto a1
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oh {
		goto a1
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oi
	if oi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a1:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = dt
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ok
	if dT == ok {
		goto a2
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ol {
		goto a2
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = om
	if om != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
a2:
	if R == 0 {
		goto a3
	}
	on = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < on {
		goto a3
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oo
	if oo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	if Q == 0 {
		goto I
	}
	op = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < op {
		goto I
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oq
	if oq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto I
dE:
	xq = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+84))
	if -1 < xr {
		goto J
	}
	if -1 < nM {
		goto J
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if xs&1073741824 == 0 {
		goto J
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if xt&64 == 0 {
		goto J
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if gW == 0 {
		goto fR
	}
	nN = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if nN < 1 {
		aq = L
		goto B
	}
	nO = nN
	gX = gW + 16
fS:
	xu = *(*int32)(unsafe.Add(a, uint32(gX)))
	if xu == an {
		goto ap
	}
	nP = nO + -1
	if nP == 0 {
		aq = L
		goto B
	}
	nO = nP
	gX = gX + 4
	goto fS
J:
	xw = m.Env.PyErr_GivenExceptionMatches(m, aS, an)
	a = m.M
	gZ = xw
	goto bJ
fR:
	gY = aS
fT:
	if gY == 0 {
		goto fU
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(gY)+128))
	if nQ != an {
		gY = nQ
		goto fT
	}
	goto ap
fU:
	xv = m.G23
	gZ = base.B2i32(an == xv)
	goto bJ
dG:
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nT {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = nT + 1
fV:
	nU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nU {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nU + 1
fW:
	g1 = 2
	g2 = b + 232
	nV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nV {
		ap = b0
		aT = bZ
		dM = g1
		dN = g2
		goto aq
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nW
	if nW != 0 {
		ap = b0
		aT = bZ
		dM = g1
		dN = g2
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ap = b0
	aT = bZ
	dM = g1
	dN = g2
	goto aq
fu:
	xD = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	p = *(*int32)(unsafe.Add(a, uint32(xD)))
	or = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < or {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = or + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	os = *(*int32)(unsafe.Add(a, uint32(p)+4))
	xE = m.G13
	if os == xE {
		goto fY
	}
	xF = m.G11
	if os != xF {
		goto fZ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ot != 3 {
		b2 = ot
		goto cE
	}
	ou = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ov {
		g3 = ou
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov + 1
	xG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g3 = xG
f0:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < ow {
		ox = g3
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = ow + 1
	xH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ox = xH
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(g5)))
	if oy <= 1073741823 {
		oG = oy
		oH = dU
		g9 = g5
		goto cF
	}
	b3 = dU
	b4 = g5
cG:
	oI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oI {
		b7 = b3
		b8 = b4
		goto K
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oJ
	if oJ == 0 {
		oR = b3
		oS = p
		oT = b4
		goto cH
	}
	b7 = b3
	b8 = b4
K:
	xV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	Fn9511(m, xV)
	a = m.M
	xW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = xX
	Fn9511(m, xW)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn9511(m, xY)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oU = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < oU {
		oV = ha
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = oU + 1
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	oV = xZ
f2:
	Fn9553(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bv = b
	bw = oV
	goto l
cH:
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
	b7 = oR
	b8 = oT
	goto K
fZ:
	dW = 381
	z = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if z == 0 {
		d = l0
		e = l1
		f = b
		g = gH
		h = dW
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oK {
		goto cI
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oL
	if oL != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cI:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oM
	xP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(xP)+112))
	b5 = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b5
	xQ = m.G1
	if b5 != 0 {
		goto f3
	}
	ik = xQ + 29040
	il = oM
	goto ab
cF:
	*(*int32)(unsafe.Add(a, uint32(g9))) = oG + 1
	b3 = oH
	b4 = g9
	goto cG
f4:
	dV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oD = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oD {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oD + 1
f5:
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g7
	oE = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oE {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = oE + 1
f6:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	oF = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741824 <= oF {
		b3 = dV
		b4 = g8
		goto cG
	}
	oG = oF
	oH = dV
	g9 = g8
	goto cF
cE:
	if b2 < 4 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	xI = m.G1
	xJ = m.G34
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xL = m.Env.PyErr_Format(m, xK, xI+106415, b+80)
	a = m.M
	d = l0
	e = l1
	f = b
	g = gH
	h = 381
	goto a
fY:
	oz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oz == 3 {
		goto f4
	}
	b2 = oz
	goto cE
f7:
	g6 = 0
	oA = 381
	if b2 < g6 {
		d = l0
		e = l1
		f = b
		g = g6
		h = oA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	oB = m.G1
	if b2 == 1 {
		goto f8
	}
	oC = 29040
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oB + oC
	xM = m.G34
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = m.Env.PyErr_Format(m, xN, oB+55460, b+96)
	a = m.M
	d = l0
	e = l1
	f = b
	g = g6
	h = oA
	goto a
f8:
	oC = 106951
	goto f9
f3:
	oN = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oN
	xR = m.G1
	if oN == 0 {
		ik = xR + 106951
		il = 1
		goto ab
	}
	b6 = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	xS = m.G1
	if b6 == 0 {
		ik = xS + 29040
		il = 2
		goto ab
	}
	oO = 0
	xT = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	xU = Fn9658(m, xT, 3)
	a = m.M
	if xU < oO {
		B = l0
		C = l1
		D = z
		w = b
		E = oO
		F = dW
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oP {
		b7 = b5
		b8 = b6
		goto K
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oQ
	if oQ != 0 {
		b7 = b5
		b8 = b6
		goto K
	}
	oR = b5
	oS = z
	oT = b6
	goto cH
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bk
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x9
	ya = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ya
	o0 = b + 236
	o1 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[369])))
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[370])))
	if hb != yb {
		goto ga
	}
	o2 = 24
gb:
	o3 = *(*int32)(unsafe.Add(a, uint32(dY+o2)))
	if o3 == 0 {
		goto cJ
	}
	ye = m.T0[o3].(func(*base.Module, int32, int32, int32, int32) int32)(m, dY, o0, -2147483646, 0)
	a = m.M
	O = ye
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = O
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dZ == 0 {
		goto a4
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < o4 {
		goto a4
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o5
	if o5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a4:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d0
	o6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o6 {
		goto cK
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o7
	if o7 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o8
	d1 = 386
	if O == o8 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	yg = m.G11
	if o9 == yg {
		goto gd
	}
	yh = m.G13
	if o9 != yh {
		goto ge
	}
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = O
	pa = 0
	pb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pb {
		d4 = pa
		b9 = pa
		goto a5
	}
	pc = pb + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = pc
	pd = 0
	hd = pc
	d2 = pd
	d3 = pd
gf:
	if 1073741823 < hd {
		d4 = d2
		b9 = d3
		goto a5
	}
	pf = hd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		d4 = d2
		b9 = d3
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d4 = d2
	b9 = d3
a5:
	he = b + 236
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	ar = d1
	A = d4
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b9 != 0 {
		goto gg
	}
	yk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	yl = m.G11
	pg = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if yk != yl {
		goto gh
	}
	if pg <= A {
		goto L
	}
	ym = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(ym+A<<2)))
	ph = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ph < 1073741824 {
		hh = hf
		pj = ph
		goto cL
	}
	d5 = hf
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d5
	pC = d5
	au = A + 1
gi:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pC
	if eb == 0 {
		goto a6
	}
	pD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pD {
		goto a6
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = pE
	if pE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a6:
	t = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pF {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = pF + 1
gj:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	if ec == 0 {
		goto a7
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pG {
		goto a7
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pH
	if pH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a7:
	pI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	yv = m.G27
	yw = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[368])))
	if pI != yv {
		goto gk
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ho&1 == 0 {
		goto gl
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pJ {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pJ + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bm
	pO = bm
gn:
	pP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pP {
		goto cN
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pQ
	if pQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pO
	yG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hp = yG
gp:
	aW = *(*int32)(unsafe.Add(a, uint32(hp)))
	if aW == 0 {
		goto gq
	}
	yH = m.G5
	if aW != yH {
		goto gr
	}
gq:
	pR = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	if pR != 0 {
		hp = pR
		goto gp
	}
	hq = 0
	aX = hq
	ad = hq
	T = hq
gs:
	yJ = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[371])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yK = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if pV == 0 {
		goto gt
	}
	yL = m.T0[pV].(func(*base.Module, int32, int32) int32)(m, hs, pU)
	a = m.M
	ed = yL
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ed
	pW = 0
	if ed != 0 {
		goto gv
	}
	aY = 388
	aZ = pW
a8:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ek == 0 {
		goto a9
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qG {
		goto a9
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qH
	if qH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
a9:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qI
	if aZ == qI {
		ae = aY
		goto M
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qJ {
		ae = aY
		goto M
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qK
	if qK != 0 {
		ae = aY
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
M:
	el = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if el == 0 {
		goto ba
	}
	qL = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qL {
		goto ba
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qM
	if qM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
ba:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = qN
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	y6 = m.G15
	if hH == qN {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(y6)))
	if a0 != ax {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	em = hH
gx:
	qV = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qV {
		goto bb
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qW
	if qW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bb:
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	en = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = aX
	if en == 0 {
		goto bc
	}
	qY = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qY {
		goto bc
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qZ
	if qZ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bc:
	if T == 0 {
		goto bd
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < q0 {
		goto bd
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = q1
	if q1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	if ad == 0 {
		ar = ae
		A = au
		goto g
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < q2 {
		ar = ae
		A = au
		goto g
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = q3
	if q3 != 0 {
		ar = ae
		A = au
		goto g
	}
	q4 = ae
gy:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = q4
	A = au
	goto g
cJ:
	yf = m.Env.PyObject_VectorcallDict(m, dY, o0, int32(-2147483646), int32(0))
	a = m.M
	O = yf
	goto gc
ga:
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+85)))
	if yc&8 == 0 {
		goto cJ
	}
	yd = *(*int32)(unsafe.Add(a, uint32(hb)+28))
	o2 = yd
	goto gb
ge:
	hc = m.Env.PyObject_GetIter(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hc
	if hc == 0 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	yi = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(yi)+112))
	if pe == 0 {
		d = l0
		e = l1
		f = b
		g = d0
		h = d1
		goto a
	}
	yj = *(*int32)(unsafe.Add(a, uint32(O)))
	hd = yj
	d2 = -1
	d3 = pe
	goto gf
gz:
	Fn9525(m, l1, T, aX, ad)
	a = m.M
	ij = ae
	goto ac
L:
	pl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pl {
		goto cO
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pm
	if pm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cO:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pn = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pn {
		goto cP
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = po
	if po != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cP:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < pp {
		at = hl
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = pp + 1
	yq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = yq
gA:
	yr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ys = m.G32
	if yr == ys {
		goto gB
	}
	aU = at
	d6 = hk
	d7 = -2147483647
	d8 = he
be:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d6
	yt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = yt
	yu = Fn9528(m, aU, d8, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = yu
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if d9 == 0 {
		goto bf
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pu {
		goto bf
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pv
	if pv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bf:
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < px {
		goto cQ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = py
	if py != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cQ:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ea != 0 {
		goto gC
	}
	d = l0
	e = l1
	f = b
	g = pw
	h = 393
	goto a
gg:
	hi = m.T0[b9].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hi
	if hi != 0 {
		pC = hi
		au = A
		goto gi
	}
	pk = m.Env.PyErr_Occurred(m)
	a = m.M
	if pk == 0 {
		goto L
	}
	yn = m.G15
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = Fn9555(m, pk, yo)
	a = m.M
	if yp == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
cL:
	*(*int32)(unsafe.Add(a, uint32(hh))) = pj + 1
	d5 = hh
	goto cM
gh:
	if pg <= A {
		goto L
	}
	hg = *(*int32)(unsafe.Add(a, uint32(as+A<<2+16)))
	pi = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pi {
		d5 = hg
		goto cM
	}
	hh = hg
	pj = pi
	goto cL
gB:
	bl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	ca = *(*int32)(unsafe.Add(a, uint32(at)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pq {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pq + 1
gD:
	pr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < pr {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = pr + 1
gE:
	hm = 2
	hn = b + 232
	ps = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ps {
		aU = ca
		d6 = bl
		d7 = hm
		d8 = hn
		goto be
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pt
	if pt != 0 {
		aU = ca
		d6 = bl
		d7 = hm
		d8 = hn
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aU = ca
	d6 = bl
	d7 = hm
	d8 = hn
	goto be
gC:
	pz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pz {
		goto cR
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pA
	if pA != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cR:
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pB
	eo = pB
	ep = ar
	eq = r
	er = r
	es = r
	et = r
	eu = r
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aV
	if aV == 0 {
		goto bF
	}
	pO = aV
	goto gn
gF:
	pM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if pK != 0 {
		goto gG
	}
	pN = pM
gH:
	yF = m.Env.PyLong_FromLong(m, pN+1)
	a = m.M
	aV = yF
	goto u
gk:
	yC = m.G25
	if pI != yC {
		goto gI
	}
	A2 = *(*float64)(unsafe.Add(a, uint32(t)+8))
	yD = m.Env.PyFloat_FromDouble(m, base.F64_add(A2, float64(1)))
	a = m.M
	aV = yD
	goto u
gl:
	pK = ho & 2
	pL = int32(uint32(ho) >> 3)
	if pL == 1 {
		goto gF
	}
	if pL != 2 {
		goto gJ
	}
	AZ = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	A0 = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	ug = AZ<<30 | A0
	if pK != 0 {
		goto gK
	}
	uh = ug
gL:
	yx = m.Env.PyLong_FromLongLong(m, uh+1)
	a = m.M
	aV = yx
	goto u
gJ:
	yy = m.G27
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+48))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.T0[yA].(func(*base.Module, int32, int32) int32)(m, t, bm)
	a = m.M
	aV = yB
	goto u
gK:
	uh = 0 - ug
	goto gL
gI:
	yE = m.Env.PyNumber_Add(m, t, bm)
	a = m.M
	aV = yE
	goto u
gG:
	pN = 0 - pM
	goto gH
gr:
	pS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pS {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = pS + 1
gM:
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < pT {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = pT + 1
gN:
	yI = m.Env.PyException_GetTraceback(m, aW)
	a = m.M
	aX = aW
	ad = yI
	T = hr
	goto gs
gt:
	yM = m.Env.PyObject_GetAttr(m, hs, pU)
	a = m.M
	ed = yM
	goto gu
N:
	goto gz
gv:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ed
	if ee == 0 {
		goto bg
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pX {
		goto bg
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pY
	if pY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bg:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = pZ
	ht = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p0 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < p0 {
		av = ht
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = p0 + 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	av = yN
gO:
	yO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	yP = m.G32
	if yO == yP {
		goto gP
	}
	cb = av
	p5 = he
	p6 = -2147483648
gQ:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = p7
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = yQ
	yR = Fn9528(m, cb, p5, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = yR
	ef = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ef == p7 {
		goto bh
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < p8 {
		goto bh
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = p9
	if p9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	qa = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qa {
		goto cS
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qb
	if qb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cS:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if qc != 0 {
		goto gR
	}
	aY = 389
	aZ = pW
	goto a8
gP:
	hu = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < p1 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = p1 + 1
gS:
	p2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < p2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = p2 + 1
gT:
	p3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < p3 {
		goto cT
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = p4
	if p4 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cT:
	cb = hv
	p5 = b + 232
	p6 = 1
	goto gQ
gR:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = qc
	if eg == 0 {
		goto bi
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qd {
		goto bi
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qe
	if qe != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qf = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qf {
		cc = hw
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qf + 1
	yS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cc = yS
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cc
	yT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	yU = m.G32
	if yT == yU {
		goto gV
	}
	aw = 0
	eh = he
	ei = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aw
	yV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = yV
	yW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	hB = Fn9528(m, yW, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hB
	if aw == 0 {
		goto bk
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < qk {
		goto bk
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ql
	if ql != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bk:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	qm = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < qm {
		goto cU
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = qn
	if qn != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
cU:
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qo
	if hB == qo {
		goto cV
	}
	yX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	yY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qp = Fn9657(m, yX, yY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qp
	if qp == 0 {
		goto cV
	}
	bn = 390
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	if H != 0 {
		goto gW
	}
	aY = bn
	aZ = 0
	goto a8
gV:
	hx = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	qg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qg {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = qg + 1
gX:
	qh = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qh {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = qh + 1
gY:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hx
	hz = 2
	hA = b + 232
	qi = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qi {
		aw = cd
		eh = hA
		ei = hz
		goto bj
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qj
	if qj != 0 {
		aw = cd
		eh = hA
		ei = hz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
	aw = cd
	eh = hA
	ei = hz
	goto bj
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ae = 390
	goto M
gW:
	hD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hB
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = yZ
	hE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qq = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qq {
		hF = hD
		qr = hE
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qq + 1
	y0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hF = y0
	qr = y1
gZ:
	*(*int32)(unsafe.Add(a, uint32(hF)+8)) = qr
	hG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qs = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < qs {
		qt = hF
		qu = hG
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = qs + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qt = y2
	qu = y3
g0:
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = qu
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qv
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qw = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if qw <= ej {
		goto cW
	}
	if ej <= qw>>1 {
		goto cW
	}
	qx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qx {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qx + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = ej + 1
	y4 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(y4+ej<<2))) = H
g2:
	qy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qy {
		goto cX
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qz
	if qz != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cX:
	if T == 0 {
		goto bl
	}
	qA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qA {
		goto bl
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qB
	if qB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	if aX == 0 {
		goto bm
	}
	qC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qC {
		goto bm
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qD
	if qD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	if ad == 0 {
		ar = bn
		A = au
		goto g
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qE {
		ar = bn
		A = au
		goto g
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qF
	if qF != 0 {
		ar = bn
		A = au
		goto g
	}
	q4 = bn
	goto gy
cW:
	y5 = m.Env.PyList_Append(m, ce, H)
	a = m.M
	if y5 == -1 {
		aY = bn
		aZ = H
		goto a8
	}
	goto g2
gw:
	y7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(y7)+84))
	if qO&67108864 == 0 {
		goto g3
	}
	y8 = Fn9535(m, a0, ax)
	a = m.M
	hL = y8
cY:
	if hL == 0 {
		goto N
	}
cZ:
	qT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = qU
	if qT == qU {
		goto bb
	}
	em = qT
	goto gx
g3:
	y9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	za = *(*int32)(unsafe.Add(a, uint32(y9)+84))
	if -1 < za {
		goto O
	}
	if -1 < qO {
		goto O
	}
	zb = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if zb&1073741824 == 0 {
		goto O
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if zc&64 == 0 {
		goto O
	}
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+172))
	if hI == 0 {
		goto g4
	}
	qP = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	if qP < 1 {
		goto N
	}
	hJ = hI + 16
	qQ = qP
g5:
	zd = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if zd == ax {
		goto cZ
	}
	qR = qQ + -1
	if qR == 0 {
		goto N
	}
	hJ = hJ + 4
	qQ = qR
	goto g5
O:
	zf = m.Env.PyErr_GivenExceptionMatches(m, a0, ax)
	a = m.M
	hL = zf
	goto cY
g4:
	hK = a0
g6:
	if hK == 0 {
		goto g7
	}
	qS = *(*int32)(unsafe.Add(a, uint32(hK)+128))
	if qS != ax {
		hK = qS
		goto g6
	}
	goto cZ
g7:
	ze = m.G23
	hL = base.B2i32(ax == ze)
	goto cY
P:
	cf = 0
	goto z
g8:
	if hN == 0 {
		br = l0
		a9 = b
		goto p
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	j = *(*int32)(unsafe.Add(a, uint32(z0)))
	sP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < sP {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = sP + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	sQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z1 = m.G13
	if sQ == z1 {
		goto ha
	}
	z2 = m.G11
	if sQ != z2 {
		goto hb
	}
	sR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sR != 4 {
		co = sR
		goto c0
	}
	sS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sT {
		ia = sS
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = sT + 1
	z3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ia = z3
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h9
	eY = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < sU {
		ib = ia
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = sU + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ib = z4
hd:
	eZ = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < sV {
		sW = ib
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sV + 1
	z5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	sW = z5
he:
	ic = *(*int32)(unsafe.Add(a, uint32(sW)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(ic)))
	if sX <= 1073741823 {
		s6 = sX
		ih = ic
		s7 = eY
		s8 = eZ
		goto c1
	}
	cp = ic
	cq = eY
	cr = eZ
c2:
	s9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s9 {
		cw = cp
		cx = cq
		cy = cr
		goto Q
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ta
	if ta == 0 {
		th = cp
		ti = cq
		tj = j
		tk = cr
		goto c3
	}
	cw = cp
	cx = cq
	cy = cr
Q:
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Al
	Fn9511(m, Ak)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn9511(m, Am)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cy
	Fn9511(m, An)
	a = m.M
	Ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cw
	Fn9511(m, Ao)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tl = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < tl {
		tm = ii
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = tl + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	tm = Ap
hf:
	Fn9553(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bv = b
	bw = tm
	goto l
k:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eM == 0 {
		goto bn
	}
	rT = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < rT {
		goto bn
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rU
	if rU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bn:
	cf = 3
	ay = bo
	cg = bp
	a1 = bq
	goto z
R:
	rQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rQ {
		goto c4
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = rR
	if rR != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c4:
	rS = 0
	zG = Fn9659(m)
	a = m.M
	if zG != 0 {
		bo = eD
		bp = a3
		bq = rS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	zH = m.G1
	zI = m.G34
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_Format(m, zJ, zH+55460, b+176)
	a = m.M
	bo = eD
	bp = a3
	bq = rS
	goto k
h:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	if eE == 0 {
		goto bo
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ry {
		goto bo
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = rz
	if rz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	if eF == 0 {
		goto bp
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rA {
		goto bp
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rB
	if rB != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bp:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	zE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = zE
	if eG == 0 {
		goto bq
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < rC {
		goto bq
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = rD
	if rD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bq:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a5
	rE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rE
	if eH == rE {
		goto br
	}
	rF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < rF {
		goto br
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = rG
	if rG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
br:
	rH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rH {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = rH + 1
hg:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	if eI == 0 {
		goto bs
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < rI {
		goto bs
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = rJ
	if rJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bs:
	rK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rK {
		goto c5
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rL
	if rL != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c5:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rM = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < rM {
		rN = h1
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = rM + 1
	zF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rN = zF
hh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eJ == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	rO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rO {
		goto bt
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rP
	if rP != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	bv = b
	bw = rN
	goto l
hi:
	eD = 397
	u = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if u != 0 {
		goto hj
	}
	bo = eD
	bp = 0
	bq = 0
	goto k
hk:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	rq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < rq {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = rq + 1
hl:
	eB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	rr = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rr {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = rr + 1
hm:
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h0
	rs = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rs {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = rs + 1
hn:
	eC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	rt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < rt {
		a4 = eB
		a5 = eC
		a6 = eA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = rt + 1
	a4 = eB
	a5 = eC
	a6 = eA
	goto h
dr:
	bo = ay
	bp = 0
	bq = a1
	goto k
dq:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zj = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	if zj == 0 {
		goto ho
	}
	zk = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(zk)))
	rc = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < rc {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = rc + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	q = ew
hq:
	rd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	zl = m.G13
	if rd == zl {
		goto hr
	}
	zm = m.G11
	if rd != zm {
		goto hi
	}
	re = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if re != 4 {
		ch = re
		goto c6
	}
	rf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(rf)))
	rg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < rg {
		hU = rf
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = rg + 1
	zn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hU = zn
hs:
	ey = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < rh {
		hV = hU
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = rh + 1
	zo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hV = zo
ht:
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ri {
		rj = hV
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = ri + 1
	zp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	rj = zp
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hW
	ez = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < rk {
		a4 = ey
		a5 = ez
		a6 = ex
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = rk + 1
	a4 = ey
	a5 = ez
	a6 = ex
	goto h
dp:
	hM = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hN = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	if hN == -1 {
		d = l0
		e = l1
		f = b
		g = hM
		h = 394
		goto a
	}
	if hN < 2 {
		goto g8
	}
	zg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hO = zg
hv:
	a2 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if a2 == 0 {
		goto hw
	}
	zh = m.G5
	if a2 != zh {
		goto hx
	}
hw:
	q6 = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	if q6 != 0 {
		hO = q6
		goto hv
	}
	hP = 0
	q9 = hP
	ra = hP
	rb = hP
hy:
	cf = 1
	ev = q9
	U = ra
	V = rb
	goto z
hx:
	q7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < q7 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = q7 + 1
hz:
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < q8 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = q8 + 1
hA:
	zi = m.Env.PyException_GetTraceback(m, a2)
	a = m.M
	q9 = a2
	ra = hQ
	rb = zi
	goto hy
bu:
	cf = 2
	ay = hY
	a1 = hZ
	goto z
ho:
	hS = 0
	hT = Fn9620(m, hR, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hT
	if hT == hS {
		hY = 397
		hZ = hS
		goto bu
	}
	q = hT
	goto hq
c6:
	if ch < 5 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	zq = m.G1
	zr = m.G34
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = m.Env.PyErr_Format(m, zs, zq+106415, b+144)
	a = m.M
	rm = 0
	bo = 397
	bp = rm
	bq = rm
	goto k
hr:
	rl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if rl == 4 {
		goto hk
	}
	ch = rl
	goto c6
hB:
	hX = 0
	rn = 397
	if ch < hX {
		hY = rn
		hZ = hX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	ro = m.G1
	if ch == 1 {
		goto hC
	}
	rp = 29040
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro + rp
	zu = m.G34
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = m.Env.PyErr_Format(m, zv, ro+55460, b+160)
	a = m.M
	hY = rn
	hZ = hX
	goto bu
hC:
	rp = 106951
	goto hD
hj:
	zx = m.G1
	ru = 0
	zy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(zy)+112))
	a3 = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if a3 == ru {
		eK = ru
		eL = zx + 29040
		goto R
	}
	zz = m.G1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cj == 0 {
		eK = 1
		eL = zz + 106951
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cj
	zA = m.G1
	rv = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if rv == 0 {
		eK = 2
		eL = zA + 29040
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rv
	zB = m.G1
	ck = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ck == 0 {
		eK = 3
		eL = zB + 29040
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ck
	zC = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	zD = Fn9658(m, zC, 4)
	a = m.M
	if zD < 0 {
		bo = eD
		bp = a3
		bq = u
		goto k
	}
	rw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < rw {
		a4 = cj
		a5 = ck
		a6 = a3
		goto h
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = rx
	if rx != 0 {
		a4 = cj
		a5 = ck
		a6 = a3
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	a4 = cj
	a5 = ck
	a6 = a3
	goto h
dv:
	sw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < sw {
		goto c7
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = sx
	if sx != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
c7:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sy
	eU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eU == sy {
		goto bv
	}
	sz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sz {
		goto bv
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = sA
	if sA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bv:
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sB
	eV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eV == sB {
		goto bw
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < sC {
		goto bw
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = sD
	if sD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bw:
	sE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = sE
	eW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eW == sE {
		goto bx
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < sF {
		goto bx
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = sG
	if sG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bx:
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eX = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = ev
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = sI
	if eX == sI {
		goto by
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < sJ {
		goto by
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = sK
	if sK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
by:
	if U == 0 {
		goto bz
	}
	sL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sL {
		goto bz
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = sM
	if sM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bz:
	if V == 0 {
		goto P
	}
	sN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < sN {
		goto P
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = sO
	if sO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto P
ds:
	zO = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+84))
	if -1 < zP {
		goto S
	}
	if -1 < sa {
		goto S
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if zQ&1073741824 == 0 {
		goto S
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if zR&64 == 0 {
		goto S
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)+172))
	if h2 == 0 {
		goto hE
	}
	sb = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	if sb < 1 {
		aC = ay
		goto A
	}
	sc = sb
	h3 = h2 + 16
hF:
	zS = *(*int32)(unsafe.Add(a, uint32(h3)))
	if zS == az {
		goto ai
	}
	sd = sc + -1
	if sd == 0 {
		aC = ay
		goto A
	}
	sc = sd
	h3 = h3 + 4
	goto hF
S:
	zU = m.Env.PyErr_GivenExceptionMatches(m, a7, az)
	a = m.M
	h5 = zU
	goto bH
hE:
	h4 = a7
hG:
	if h4 == 0 {
		goto hH
	}
	se = *(*int32)(unsafe.Add(a, uint32(h4)+128))
	if se != az {
		h4 = se
		goto hG
	}
	goto ai
hH:
	zT = m.G23
	h5 = base.B2i32(az == zT)
	goto bH
du:
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sh {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = sh + 1
hI:
	si = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < si {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = si + 1
hJ:
	h7 = 2
	h8 = b + 232
	sj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sj {
		aB = cm
		a8 = cl
		eQ = h7
		eR = h8
		goto aj
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = sk
	if sk != 0 {
		aB = cm
		a8 = cl
		eQ = h7
		eR = h8
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aB = cm
	a8 = cl
	eQ = h7
	eR = h8
	goto aj
c3:
	m.Env.X_Py_Dealloc(m, tj)
	a = m.M
	cw = th
	cx = ti
	cy = tk
	goto Q
hb:
	e2 = 406
	v = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if v == 0 {
		d = l0
		e = l1
		f = b
		g = hM
		h = e2
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < tb {
		goto c8
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = tc
	if tc != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c8:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = td
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(Ae)+112))
	te = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if te != 0 {
		goto hK
	}
	e3 = td
	e4 = Ad + 29040
	goto x
c1:
	*(*int32)(unsafe.Add(a, uint32(ih))) = s6 + 1
	cp = ih
	cq = s7
	cr = s8
	goto c2
hL:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ie
	s2 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < s2 {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = s2 + 1
hM:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s3 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s3 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = s3 + 1
hN:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	s4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < s4 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = s4 + 1
hO:
	ig = *(*int32)(unsafe.Add(a, uint32(j)+28))
	s5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741824 <= s5 {
		cp = ig
		cq = e0
		cr = e1
		goto c2
	}
	s6 = s5
	ih = ig
	s7 = e0
	s8 = e1
	goto c1
c0:
	if co < 5 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	z6 = m.G1
	z7 = m.G34
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = m.Env.PyErr_Format(m, z8, z6+106415, b+192)
	a = m.M
	d = l0
	e = l1
	f = b
	g = hM
	h = 406
	goto a
ha:
	sY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if sY == 4 {
		goto hL
	}
	co = sY
	goto c0
hP:
	id = 0
	sZ = 406
	if co < id {
		d = l0
		e = l1
		f = b
		g = id
		h = sZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = co
	s0 = m.G1
	if co == 1 {
		goto hQ
	}
	s1 = 29040
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s0 + s1
	Aa = m.G34
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = m.Env.PyErr_Format(m, Ab, s0+55460, b+208)
	a = m.M
	d = l0
	e = l1
	f = b
	g = id
	h = sZ
	goto a
hQ:
	s1 = 106951
	goto hR
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = te
	Af = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ct == 0 {
		e3 = 1
		e4 = Af + 106951
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	Ag = m.G1
	cu = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cu == 0 {
		e3 = 2
		e4 = Ag + 29040
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	Ah = m.G1
	cv = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cv == 0 {
		e3 = 3
		e4 = Ah + 29040
		goto x
	}
	Ai = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Aj = Fn9658(m, Ai, 4)
	a = m.M
	if Aj < 0 {
		B = l0
		C = l1
		D = v
		w = b
		E = cv
		F = e2
		goto c
	}
	tf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < tf {
		cw = cv
		cx = ct
		cy = cu
		goto Q
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tg
	if tg != 0 {
		cw = cv
		cx = ct
		cy = cu
		goto Q
	}
	th = cv
	ti = ct
	tj = v
	tk = cu
	goto c3
dh:
	AD = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	I = AD
	goto di
X:
	AR = m.Env.PyErr_GivenExceptionMatches(m, I, J)
	a = m.M
	ix = AR
	goto bB
bA:
	if tP&67108864 == 0 {
		goto X
	}
	iq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 1 <= iq {
		goto hS
	}
	iw = 0
c9:
	ix = iw
	goto bB
n:
	tV = cB
	goto dm
dk:
	ip = I
hT:
	if ip == 0 {
		goto hU
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ip)+128))
	if tU != J {
		ip = tU
		goto hT
	}
	cB = tQ
	goto n
dl:
	in = im + 16
	io = tR + -1
hV:
	tS = *(*int32)(unsafe.Add(a, uint32(in)))
	tT = base.B2i32(tS == J)
	if tS == J {
		cB = tT
		goto n
	}
	if io != 0 {
		in = in + 4
		io = io + -1
		goto hV
	}
	cB = tT
	goto n
hU:
	AK = m.G23
	cB = base.B2i32(J == AK)
	goto n
hS:
	ir = J + 16
	tW = iq
hW:
	AL = *(*int32)(unsafe.Add(a, uint32(ir)))
	if I == AL {
		goto hX
	}
	tX = tW + -1
	if tX != 0 {
		ir = ir + 4
		tW = tX
		goto hW
	}
	is = 0
hY:
	bt = *(*int32)(unsafe.Add(a, uint32(J+16+is<<2)))
	AM = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+84))
	if -1 < AN {
		goto v
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	if AO&64 == 0 {
		goto v
	}
	e9 = 1
	if I == bt {
		cC = e9
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if it == 0 {
		goto hZ
	}
	tY = *(*int32)(unsafe.Add(a, uint32(it)+8))
	if tY < 1 {
		goto v
	}
	iu = it + 16
	tZ = tY
h0:
	AP = *(*int32)(unsafe.Add(a, uint32(iu)))
	if AP == bt {
		cC = e9
		goto w
	}
	t0 = tZ + -1
	if t0 == 0 {
		goto v
	}
	iu = iu + 4
	tZ = t0
	goto h0
hX:
	iw = 1
	goto c9
w:
	iw = cC
	goto c9
h1:
	cC = 0
	goto w
v:
	t2 = is + 1
	if t2 != iq {
		is = t2
		goto hY
	}
	goto h1
hZ:
	iv = I
h2:
	if iv == 0 {
		goto h3
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(iv)+128))
	if t1 != bt {
		iv = t1
		goto h2
	}
	cC = e9
	goto w
h3:
	AQ = m.G23
	if bt == AQ {
		cC = e9
		goto w
	}
	goto v
bC:
	m.Env.X_Py_Dealloc(m, uc)
	a = m.M
	goto i
dn:
	m.Env.PyException_SetCause(m, bu, cD)
	a = m.M
	AU = m.G6
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	m.Env.PyErr_SetObject(m, AV, bu)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ua {
		goto i
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ub
	if ub != 0 {
		goto i
	}
	uc = bu
	goto bC
}
