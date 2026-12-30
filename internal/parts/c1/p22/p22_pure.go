//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p21"
	"unsafe"
)

func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G34
	d = m.G33
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2791(m *base.Module, l0 int32) int32 {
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
	Fn2814(m, eD+64011, f, eD+3024)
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
	m.Env.PyErr_SetString(m, p4, p2+97046)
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
	eK = m.Env.PyImport_AddModuleRef(m, eJ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2]))) = eK
	if eK == 0 {
		e = dH
		f = 1
		goto a
	}
	eL = m.G1
	eM = m.Env.PyImport_AddModuleRef(m, eL+60428)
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
	p7 = m.Env.PyObject_SetAttrString(m, p5, dI+79331, p6)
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
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dK + 64016
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dK + 50919
	eP = v + 48
	p9 = m.Env.PyOS_snprintf(m, eP, int32(200), dK+70480, v+eO)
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
	eV = m.Env.PyBytes_FromStringAndSize(m, eU+99017, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5]))) = eV
	if eV == 0 {
		e = eT
		f = 1
		goto a
	}
	eW = 0
	eX = m.G1
	eY = m.Env.PyUnicode_FromStringAndSize(m, eX+99017, eW)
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
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(qc+231312+dN))))
	bB = e0
	dn = qd | 65280
	bf = dN + 1
bR:
	if dn&1 == 0 {
		goto bS
	}
	qe = m.G1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+231312+bf))))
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
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(qj+229440+dr))))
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
	e3 = qg + 231312 + bf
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
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh+231312+bf+2))))
	dP = bf + 3
	do = qi
	dQ = b2<<7&16256 + dO
	goto w
bV:
	Fn = m.G1
	Fo = m.G6
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	m.Env.PyErr_SetString(m, Fp, Fn+69012)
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
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(fb+231024+du+288))))
	fc = qn & 511
	fd = m.Env.PyBytes_FromStringAndSize(m, b1+dV, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb+900372+du+2436))) = fd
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
	*(*int32)(unsafe.Add(a, uint32(qm+900372+dr+572))) = dt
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo+900372+dY)))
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
	qC = m.G10
	*(*int32)(unsafe.Add(a, uint32(v))) = qC
	fu = 1
	b3 = m.Env.PyTuple_Pack(m, fu, v)
	a = m.M
	if b3 == 0 {
		goto b6
	}
	fv = m.G1
	fw = Fn2792(m, 0, fv+728736, b3)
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
	fB = Fn2792(m, fz, fA+728824, 0)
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
	qR = m.Env.PyDict_GetItemString(m, d2, qQ+64016)
	a = m.M
	if qR != 0 {
		goto cc
	}
	fC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[0])))
	qT = m.Env.PyDict_SetItemString(m, d2, fC+64016, qS)
	a = m.M
	if qT < 0 {
		goto f
	}
cc:
	qU = Fn2793(m)
	a = m.M
	if qU < 0 {
		goto f
	}
	qV = Fn2794(m)
	a = m.M
	if qV < 0 {
		goto f
	}
	qW = Fn2795(m)
	a = m.M
	if qW < 0 {
		goto f
	}
	qX = Fn2796(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn2797(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn2798(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn2799(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn2800(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	N = 1
	q2 = Fn2801(m)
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
	bC = Fn2802(m, v+48, 2)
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
	bD = Fn2803(m, q9, d3, d3)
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
	bE = Fn2803(m, re, d4, d4)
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
	bF = Fn2803(m, rj, dv, dv)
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
	O = Fn2803(m, rp, v+48, 2)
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
	bG = Fn2804(m, O, fT)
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
	bH = Fn2804(m, O, fS)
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
	bg = Fn2803(m, rx, v+48, 1)
	a = m.M
	if bg == 0 {
		e = 1
		f = 15
		goto a
	}
	f3 = 15
	ry = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[31])))
	bI = Fn2804(m, bg, f4)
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
	bh = Fn2803(m, rD, v+48, 1)
	a = m.M
	if bh == 0 {
		e = 1
		f = 16
		goto a
	}
	gb = 16
	rE = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[33])))
	bJ = Fn2804(m, bh, gc)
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
	bi = Fn2803(m, rJ, v+48, 1)
	a = m.M
	if bi == 0 {
		e = 1
		f = 17
		goto a
	}
	gj = 17
	rK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[34])))
	bK = Fn2804(m, bi, gk)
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
	bj = Fn2803(m, rP, v+48, 1)
	a = m.M
	if bj == 0 {
		e = 1
		f = 18
		goto a
	}
	gs = 18
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[36])))
	bL = Fn2804(m, bj, rR)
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
	bk = Fn2803(m, rW, v+48, 1)
	a = m.M
	if bk == 0 {
		e = 1
		f = 19
		goto a
	}
	gA = 19
	rX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[38])))
	bM = Fn2804(m, bk, gB)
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
	at = Fn2805(m, r2)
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
	au = Fn2805(m, sf)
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
	bO = Fn2806(m, bN, v+52, -2147483647)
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
	bm = Fn2807(m, b4+727600, sp, sq, sr, ss)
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
	av = Fn2807(m, b5+727616, sx, sy, sz, sA)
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
	bn = Fn2807(m, b6+727632, sG, sH, sI, sJ)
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
	bo = Fn2807(m, b7+727648, sO, sP, sQ, sR)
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
	bp = Fn2807(m, b8+727664, sW, sX, sY, sZ)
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
	b = Fn2808(m, hk, s4, hl, hl, s5, s6)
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
	J = Fn2807(m, b9+727680, s7, s8, s9, ta)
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
	hn = Fn2805(m, tf)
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
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = th + 1381
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G23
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
	aw = Fn2807(m, ca+727696, tn, to, tp, tq)
	a = m.M
	if aw == 0 {
		k = ht
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G23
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
	S = Fn2807(m, cb+727712, tx, ty, tz, tA)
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
	tE = m.G23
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
	ax = Fn2807(m, cc+727728, tI, tJ, tK, tL)
	a = m.M
	if ax == 0 {
		k = hG
		goto b
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tO = m.G23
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
	T = Fn2807(m, cd+727744, tS, tT, tU, tV)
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
	tZ = m.G23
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
	ay = Fn2807(m, ce+727760, t3, t4, t5, t6)
	a = m.M
	if ay == 0 {
		k = hT
		goto b
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t9 = m.G23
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
	az = Fn2807(m, cf+727776, ud, ue, uf, ug)
	a = m.M
	if az == 0 {
		k = hZ
		goto b
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uj = m.G23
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
	aA = Fn2807(m, cg+727792, un, uo, up, uq)
	a = m.M
	if aA == 0 {
		k = h5
		goto b
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ut = m.G23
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
	aB = Fn2807(m, ch+727808, ux, uy, uz, uA)
	a = m.M
	if aB == 0 {
		k = ib
		goto b
	}
	uB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uD = m.G23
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
	U = Fn2807(m, ci+727824, uH, uI, uJ, uK)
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
	uO = m.G23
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
	V = Fn2807(m, cj+727840, uS, uT, uU, uV)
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
	uZ = m.G23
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
	aC = Fn2807(m, ck+727856, u3, u4, u5, u6)
	a = m.M
	if aC == 0 {
		k = iw
		goto b
	}
	u7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u9 = m.G23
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
	aD = Fn2807(m, cl+727872, vd, ve, vf, vg)
	a = m.M
	if aD == 0 {
		k = iC
		goto b
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vj = m.G23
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
	aE = Fn2807(m, cm+727888, vn, vo, vp, vq)
	a = m.M
	if aE == 0 {
		k = iI
		goto b
	}
	vr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vt = m.G23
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
	aF = Fn2807(m, cn+727904, vx, vy, vz, vA)
	a = m.M
	if aF == 0 {
		k = iO
		goto b
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G23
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
	aG = Fn2807(m, co+727920, vH, vI, vJ, vK)
	a = m.M
	if aG == 0 {
		k = iU
		goto b
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vN = m.G23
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
	aH = Fn2807(m, cp+727936, vR, vS, vT, vU)
	a = m.M
	if aH == 0 {
		k = i0
		goto b
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G23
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
	aI = Fn2807(m, cq+727952, v1, v2, v3, v4)
	a = m.M
	if aI == 0 {
		k = i6
		goto b
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v7 = m.G23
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
	aJ = Fn2807(m, cr+727968, wb, wc, wd, we)
	a = m.M
	if aJ == 0 {
		k = jc
		goto b
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wh = m.G23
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
	aK = Fn2807(m, cs+727984, wl, wm, wn, wo)
	a = m.M
	if aK == 0 {
		k = ji
		goto b
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wr = m.G23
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
	aL = Fn2807(m, ct+728000, wv, ww, wx, wy)
	a = m.M
	if aL == 0 {
		k = jo
		goto b
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wB = m.G23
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
	aM = Fn2807(m, cu+728016, wF, wG, wH, wI)
	a = m.M
	if aM == 0 {
		k = ju
		goto b
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G23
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
	W = Fn2807(m, cv+728032, wP, wQ, wR, wS)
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
	wW = m.G23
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
	aN = Fn2807(m, cw+728048, w0, w1, w2, w3)
	a = m.M
	if aN == 0 {
		k = jH
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G23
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
	aO = Fn2807(m, cx+728064, xa, xb, xc, xd)
	a = m.M
	if aO == 0 {
		k = jN
		goto b
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xg = m.G23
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
	X = Fn2807(m, cy+728080, xk, xl, xm, xn)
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
	xr = m.G23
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
	aP = Fn2807(m, cz+728096, xv, xw, xx, xy)
	a = m.M
	if aP == 0 {
		k = j0
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xB = m.G23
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
	aQ = Fn2807(m, cA+728112, xF, xG, xH, xI)
	a = m.M
	if aQ == 0 {
		k = j6
		goto b
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xL = m.G23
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
	aR = Fn2807(m, cB+728128, xP, xQ, xR, xS)
	a = m.M
	if aR == 0 {
		k = kc
		goto b
	}
	xT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xV = m.G23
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
	aS = Fn2807(m, cC+728144, xZ, x0, x1, x2)
	a = m.M
	if aS == 0 {
		k = ki
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G23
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
	aT = Fn2807(m, cD+728160, x9, ya, yb, yc)
	a = m.M
	if aT == 0 {
		k = ko
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yf = m.G23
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
	aU = Fn2807(m, cE+728176, yj, yk, yl, ym)
	a = m.M
	if aU == 0 {
		k = ku
		goto b
	}
	yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	yo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yp = m.G23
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
	aV = Fn2807(m, cF+728192, yt, yu, yv, yw)
	a = m.M
	if aV == 0 {
		k = kA
		goto b
	}
	yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yz = m.G23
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
	aW = Fn2807(m, cG+728208, yD, yE, yF, yG)
	a = m.M
	if aW == 0 {
		k = kG
		goto b
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yJ = m.G23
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
	Y = Fn2807(m, cH+728224, yN, yO, yP, yQ)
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
	yU = m.G23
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
	Z = Fn2807(m, cI+728240, yY, yZ, y0, y1)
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
	y5 = m.G23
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
	aa = Fn2807(m, cJ+728256, y9, za, zb, zc)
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
	zg = m.G23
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
	ab = Fn2807(m, cK+728272, zk, zl, zm, zn)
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
	zr = m.G23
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
	ac = Fn2807(m, cL+728288, zv, zw, zx, zy)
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
	zC = m.G23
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
	ad = Fn2807(m, cM+728304, zG, zH, zI, zJ)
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
	zN = m.G23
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
	ae = Fn2807(m, cN+728320, zR, zS, zT, zU)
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
	zY = m.G23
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
	aX = Fn2807(m, cO+728336, z2, z3, z4, z5)
	a = m.M
	if aX == 0 {
		k = lz
		goto b
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z8 = m.G23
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
	af = Fn2807(m, cP+728352, Ac, Ad, Ae, Af)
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
	Aj = m.G23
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
	ag = Fn2807(m, cQ+728368, An, Ao, Ap, Aq)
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
	Au = m.G23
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
	aY = Fn2807(m, cR+728384, Ay, Az, AA, AB)
	a = m.M
	if aY == 0 {
		k = lT
		goto b
	}
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AE = m.G23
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
	bq = Fn2803(m, AJ, v+48, 1)
	a = m.M
	if bq == en {
		pn = l1
		po = en
		pp = b
		goto E
	}
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[203])))
	br = Fn2804(m, bq, AL)
	a = m.M
	if br == 0 {
		g = l1
		h = en
		i = b
		j = bq
		goto c
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AN = m.G23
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
	A2 = m.Env.PyDict_SetItemString(m, c, A1+79663, z)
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
	P = Fn2807(m, cS+728400, A3, A4, A5, A6)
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
	AT = m.G10
	bs = Fn2810(m, AT, AS, AR, b)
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
	bP = Fn2805(m, AZ)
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
	n = Fn2811(m, z)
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
	u = Fn2812(m, n)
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
	c = Fn2808(m, u, n, mq, mq, A0, mo)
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
	Fn2813(m, ar, bb)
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
	Bb = m.G23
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
	Q = Fn2807(m, cT+728416, Bf, Bg, Bh, Bi)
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
	Bn = m.G23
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
	aZ = Fn2807(m, cU+728432, Br, Bs, Bt, Bu)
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
	Bx = m.G23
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
	a0 = Fn2807(m, cV+728448, BB, BC, BD, BE)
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
	BH = m.G23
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
	a1 = Fn2807(m, cW+728464, BL, BM, BN, BO)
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
	BR = m.G23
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
	ah = Fn2807(m, cX+728480, BV, BW, BX, BY)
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
	B2 = m.G23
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
	Cj = m.G23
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
	a2 = Fn2807(m, cY+728496, Cn, Co, Cp, Cq)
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
	Ct = m.G23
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
	a3 = Fn2807(m, cZ+728512, Cx, Cy, Cz, CA)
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
	CD = m.G23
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
	aj = Fn2807(m, c0+728528, CL, CM, CN, CO)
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
	CR = m.G23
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
	al = Fn2807(m, c2+728544, CZ, C0, C1, C2)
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
	C5 = m.G23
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
	a4 = Fn2807(m, c4+728560, C9, Da, Db, Dc)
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
	Df = m.G23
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
	am = Fn2807(m, c5+728576, Dj, Dk, Dl, Dm)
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
	Dq = m.G23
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
	an = Fn2807(m, c6+728592, Du, Dv, Dw, Dx)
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
	DB = m.G23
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
	ao = Fn2807(m, c7+728608, DF, DG, DH, DI)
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
	DM = m.G23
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
	aq = Fn2807(m, c8+728624, DU, DV, DW, DX)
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
	D0 = m.G23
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
	a5 = Fn2807(m, da+728640, D4, D5, D6, D7)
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
	Ea = m.G23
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
	a6 = Fn2807(m, db+728656, Ee, Ef, Eg, Eh)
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
	Ek = m.G23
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
	a7 = Fn2807(m, dc+728672, Eo, Ep, Eq, Er)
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
	Eu = m.G23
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
	a8 = Fn2807(m, dd+728688, Ey, Ez, EA, EB)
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
	EE = m.G23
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
	a9 = Fn2807(m, de+728704, EI, EJ, EK, EL)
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
	EO = m.G23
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
	ba = Fn2810(m, u, ET, n, c)
	a = m.M
	if ba == 0 {
		w = bQ
		x = 0
		y = d
		goto e
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Fn2813(m, d, ba)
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
	bR = Fn2805(m, EZ)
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
	B = Fn2811(m, A)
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
	K = Fn2812(m, B)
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
	D = Fn2808(m, K, B, oM, oM, E0, oK)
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
	E2 = m.Env.PyDict_SetItemString(m, D, E1+79663, A)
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
	as = Fn2807(m, dg+728720, E3, E4, E5, E6)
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
	Fa = m.G23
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
	bb = Fn2810(m, K, Ff, B, D)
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
	m.Env.PyErr_SetString(m, Fx, Fv+64011)
	a = m.M
	goto h
bM:
	pZ = 0
	goto bN
}
func Fn6257(m *base.Module, l0 int32) int32 {
	a := m.M
	var lK, b, lL, dE, lM, lN, lO, dF, dG, cd, cM, dH, dI, dJ, dK, dL int32
	var dM, cN, lP, lQ, lR, lS, cO, dN, cP, dO, lT, dP, cQ, lU, dQ, lV int32
	var dR, dS, dT, dU, dV, dW, dX, cR, aa, bx, dY, dZ, cS, lW, lX, bd int32
	var ce, aQ, lY, lZ, d0, d1, l1, d2, d3, cT, by, l2, l3, cU, cf, cV int32
	var cW, cg, ch, cX, ci, cY, cZ, l4, l5, d4, d5, cj, l6, ck, d6, d7 int32
	var l7, d8, d9, l8, aN, ea, l9, eb, ma, ec, mb, ed, mc, ee, md, ef int32
	var me, eg, mf, eh, ei, ej, c0, mg, mh, mi, ek, mj, el, bz, em, en int32
	var eo, ep, mk, ml, eq, mm, mn, c1, mo, er, es, et, eu, ev, mp, mq int32
	var mr, c2, ms, mt, mu, mv, c3, mw, mx, ew, my, mz, aB, c4, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, c5, be, c6, ex, mJ, mK, mL, ey, ez int32
	var eA, mM, eB, mN, aR, eC, mO, eD, bf, eE, mP, mQ, mR, eF, eG, eH int32
	var eI, eJ, mS, eK, mT, aS, eL, mU, eM, bg, eN, mV, mW, mX, eO, eP int32
	var eQ, eR, eS, mY, eT, mZ, aT, eU, m0, eV, bh, eW, m1, m2, m3, eX int32
	var eY, eZ, e0, e1, m4, e2, m5, aU, e3, m6, e4, bi, e5, m7, m8, m9 int32
	var e6, e7, e8, e9, fa, na, fb, nb, aV, fc, nc, nd, bj, fd, fe, ne int32
	var nf, ng, ff, fg, fh, fi, fj, nh, fk, ni, aW, fl, nj, nk, bk, fm int32
	var fn, nl, nm, nn, fo, fp, fq, fr, fs, no, ft, np, aX, fu, nq, fv int32
	var bl, fw, nr, ns, nt, fx, fy, fz, fA, fB, nu, fC, nv, aY, fD, nw int32
	var fE, bm, fF, nx, ny, nz, fG, fH, fI, fJ, fK, nA, fL, nB, aZ, fM int32
	var nC, fN, bn, fO, nD, nE, nF, fP, fQ, fR, fS, fT, nG, fU, nH, a0 int32
	var fV, nI, fW, bo, fX, nJ, nK, nL, fY, fZ, f0, f1, f2, nM, c7, nN int32
	var a1, f3, nO, f4, bp, f5, nP, nQ, nR, f6, f7, f8, f9, nS, nT, bq int32
	var ga, gb, L, gc, gd, ge, S, gf, gg, ab, a2, c8, gh, nU, nV, W int32
	var gi, nW, nX, gj, gk, af, gl, gm, nY, nZ, n0, gn, gp, n1, n2, n3 int32
	var n4, n5, n6, gq, n7, n8, gr, gs, gt, gu, n9, oa, a3, ob, gv, gw int32
	var oc, od, oe, gx, gy, gz, gA, gB, gC, gD, gE, of, og, br, N, gF int32
	var gG, gH, cl, T, gI, gJ, gK, ac, gL, c9, gM, oh, oi, X, gN, oj int32
	var ok, gO, gP, ag, gQ, da, gR, ol, om, on, gS, gT, oo, op, oq, or int32
	var os, ot, gU, ou, ov, gV, gW, gX, gY, ow, ox, a4, oy, gZ, g0, oz int32
	var oA, oB, g1, g2, g3, g4, g5, g6, g7, g8, oC, oD, bs, O, g9, ha int32
	var hb, hc, y, hd, he, hf, hg, B, hh, hi, hj, oE, n, hk, oF, oG int32
	var hl, hm, bA, aC, hn, ho, oH, oI, oJ, oK, oL, oM, hp, oN, oO, hq int32
	var hr, hs, ht, Y, hu, hv, oP, oQ, oR, oS, hw, oT, oU, oV, oW, db int32
	var oX, oY, oZ, o0, ad, hx, hy, o1, o2, o3, hz, hA, o4, o5, o6, hB int32
	var hC, o7, o8, o9, hD, hE, pa, pb, pc, dc, bB, pd, pe, pf, pg, ak int32
	var ph, hF, hG, hH, hI, hJ, hK, pi, pj, pk, hL, pl, pm, hM, hN, hO int32
	var hP, aO, hQ, hR, hS, pn, po, pp, dd, bC, pq, pr, ps, pt, aD, pu int32
	var bD, pv, pw, px, hT, py, pz, hU, hV, hW, hX, hY, hZ, aE, h0, h1 int32
	var h2, pA, pB, pC, de, bE, pD, pE, pF, pG, aF, pH, bF, pI, pJ, pK int32
	var h3, pL, pM, h4, h5, h6, h7, aG, h8, h9, ia, pN, pO, pP, df, ib int32
	var pQ, pR, pS, bG, pT, pU, pV, pW, aH, pX, bH, pY, pZ, p0, ic, p1 int32
	var p2, id, ie, ig, ih, ii, ij, p3, p4, a5, p5, ik, il, p6, p7, p8 int32
	var im, in, io, ip, iq, ir, is, it, p9, qa, bt, iu, dg, P, iv, iw int32
	var ix, v, iy, iz, iA, u, iB, dh, iC, qb, qc, d, iD, qd, qe, iE int32
	var iF, ae, C, iG, qf, qg, qh, qi, iH, qj, qk, ql, qm, iI, qn, qo int32
	var qp, qq, di, qr, qs, qt, qu, U, iJ, iK, qv, qw, qx, iL, iM, qy int32
	var qz, qA, iN, iO, qB, qC, qD, iP, iQ, qE, qF, qG, dj, bI, qH, qI int32
	var qJ, qK, al, qL, iR, iS, iT, iU, iV, iW, qM, qN, qO, iX, qP, qQ int32
	var iY, iZ, i0, i1, cm, aI, i2, i3, qR, qS, qT, dk, bJ, qU, qV, qW int32
	var qX, aJ, qY, bK, qZ, q0, q1, i4, q2, q3, i5, i6, i7, i8, bL, ah int32
	var i9, ja, q4, q5, q6, dl, jb, q7, q8, q9, bM, ra, rb, rc, rd, aK int32
	var re, bN, rf, rg, rh, jc, ri, rj, jd, je, jf, jg, rk, rl, a6, jh int32
	var rm, ji, jj, rn, ro, rp, jk, jl, jm, jn, jo, jp, jq, jr, rq, rr int32
	var bu, js, jt, Q, ju, jv, jw, D, jx, jy, J, dm, cn, dn, jz, rs int32
	var rt, A, jA, ru, rv, jB, jC, E, jD, jE, rw, rx, ry, rz, jF, rA int32
	var rB, rC, rD, jG, rE, rF, rG, rH, do, rI, rJ, rK, rL, V, jH, jI int32
	var rM, rN, rO, jJ, jK, rP, rQ, rR, jL, jM, rS, rT, rU, jN, jO, rV int32
	var rW, rX, jP, bO, rY, rZ, r0, r1, am, r2, jQ, jR, jS, jT, jU, jV int32
	var r3, r4, r5, jW, r6, r7, jX, jY, jZ, j0, ai, j1, j2, j3, r8, r9 int32
	var sa, dp, j4, sb, sc, sd, bP, se, sf, sg, sh, aL, si, bQ, sj, sk int32
	var sl, j5, sm, sn, j6, j7, j8, j9, so, sp, a7, ka, sq, kb, kc, sr int32
	var ss, st, kd, ke, kf, kg, kh, ki, kj, kk, su, sv, bv, R, kl, km int32
	var kn, co, x, dq, ko, kp, dr, z, ds, kq, sw, sx, w, kr, sy, sz int32
	var ks, kt, K, ku, aP, sA, sB, sC, sD, kv, sE, sF, sG, sH, dt, sI int32
	var sJ, sK, sL, Z, kw, kx, sM, sN, sO, ky, kz, sP, sQ, sR, kA, kB int32
	var sS, sT, sU, bR, sV, sW, sX, sY, an, sZ, kC, kD, kE, kF, kG, kH int32
	var s0, s1, s2, kI, s3, s4, kJ, kK, kL, kM, aj, kN, du, kO, s5, s6 int32
	var s7, kP, s8, s9, ta, bS, tb, tc, td, te, aM, tf, bT, tg, th, ti int32
	var kQ, tj, tk, kR, kS, kT, kU, tl, tm, a8, tn, kV, to, tp, tq, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, bw, k4, k5, tr, ts, tt, k6, k7, k8 int32
	var k9, la, lb, cp, cq, a9, ba, cr, cs, ct, cu, lc, bU, bV, bW, bX int32
	var dv, dw, dx, ld, bY, bZ, b0, cv, cw, cx, cy, le, lf, lg, lh, cz int32
	var cA, cB, cC, li, lj, ao, ap, lk, F, G, H, I, ll, o, p, q int32
	var r, s, t, e, f, c, g, h, i, j, lm, ln, aq, ar, as, at int32
	var au, av, lo, lp, b1, b2, b3, b4, b5, aw, ax, ay, az, aA, lq, lr int32
	var b6, b7, b8, b9, cD, cE, cF, cG, ls, lt, ca, cb, cc, cH, cI, cJ int32
	var lu, lv, bb, bc, cK, lw, lx, ly, dy, dz, lz, lA, tu, tv, tw, dA int32
	var dB, lB, lC, lD, lE, k, l, tx, lF, ty, tz, dC, lG, cL, tA, lH int32
	var lI, tB, tC, tD, tE, tF, tG, lJ, dD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lT, ob, oy, ph, pu, pH, pX, p5, qL, qY, re, rm, r2, si, sq, sZ
	_, _ = tf, tn
	lK = m.G0
	b = lK - 256
	m.G0 = b
	lL = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[275])))
	if dE == 0 {
		goto bq
	}
	if dE != l0 {
		goto br
	}
	dD = 0
G:
	m.G0 = b + 256
	return dD
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF + 1
bs:
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[275]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[276]))) = cd
	cM = 0
	if cd != 0 {
		goto bt
	}
	k = cM
	l = 1
a:
	tx = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[275])))
	if lF == 0 {
		goto bu
	}
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[276])))
	if k^1|base.B2i32(tz == 0) != 0 {
		cL = lF
		goto bv
	}
	dC = m.G1
	Fn6274(m, dC+40930, l, dC+2582)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[275])))
	if lG == 0 {
		goto g
	}
	cL = lG
bv:
	tA = m.G1
	*(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[275]))) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto g
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
g:
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[275])))
	if tG != 0 {
		goto bw
	}
	lJ = -1
bx:
	dD = lJ
	goto G
br:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+95443)
	a = m.M
	dD = -1
	goto G
bt:
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
by:
	dI = m.G1
	dJ = m.Env.PyImport_AddModuleRef(m, dI+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[277]))) = dJ
	if dJ == 0 {
		k = cM
		l = 1
		goto a
	}
	dK = m.G1
	dL = m.Env.PyImport_AddModuleRef(m, dK+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[278]))) = dL
	if dL == 0 {
		k = cM
		l = 1
		goto a
	}
	dM = 0
	cN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[275])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[277])))
	lR = m.Env.PyObject_SetAttrString(m, lP, cN+79331, lQ)
	a = m.M
	if !(dM <= lR) {
		k = dM
		l = 1
		goto a
	}
	lS = m.G7
	cO = *(*int32)(unsafe.Add(a, uint32(lS)))
	if cO&-65536 == 51314688 {
		goto bz
	}
	dN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cO)>>(uint(dN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP + 40935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cP + 50919
	dO = b + 48
	lT = m.Env.PyOS_snprintf(m, dO, int32(200), cP+70480, b+dN)
	a = m.M
	dP = 1
	cQ = 0
	lU = m.Env.PyErr_WarnEx(m, cQ, dO, dP)
	a = m.M
	if lU < cQ {
		k = cQ
		l = dP
		goto a
	}
bz:
	dQ = 0
	lV = m.G1
	dR = m.Env.PyTuple_New(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[279]))) = dR
	if dR == 0 {
		k = dQ
		l = 1
		goto a
	}
	dS = 0
	dT = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, dT+99017, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[280]))) = dU
	if dU == 0 {
		k = dS
		l = 1
		goto a
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyUnicode_FromStringAndSize(m, dW+99017, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[281]))) = dX
	if dX == 0 {
		k = dV
		l = 1
		goto a
	}
	cR = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cR, int32(8194))
	a = m.M
	if aa == cR {
		k = cR
		l = 1
		goto a
	}
	bx = aa + 16
	dY = 0
	dZ = dY
	cS = dY
bA:
	lW = m.G1
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW+357808+cS))))
	bd = dZ
	ce = lX | 65280
	aQ = cS + 1
bB:
	if ce&1 == 0 {
		goto bC
	}
	lY = m.G1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY+357808+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+bd))) = uint8(lZ)
	d0 = 1
	cg = bd + d0
	ch = aQ + d0
bD:
	if 8194 <= uint32(cg) {
		goto bE
	}
	if ce&512 == 0 {
		dZ = cg
		cS = ch
		goto bA
	}
	bd = cg
	ce = int32(uint32(ce) >> 1)
	aQ = ch
	goto bB
bE:
	if ch != 2911 {
		goto bF
	}
	cX = 0
	ci = cX
	cY = cX
	cZ = cX
bG:
	l4 = m.G1
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4+357248+ci))))
	d4 = l5 & 1023
	d5 = 0
	cj = m.Env.PyUnicode_DecodeUTF8(m, bx+cY, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if cj == d5 {
		ck = cj
		goto H
	}
	if uint32(cZ) < 32 {
		ck = cj
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = l6
H:
	if ck != 0 {
		goto bH
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto r
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	k = 0
	l = 1
	goto a
bC:
	d1 = aQ + 2
	l1 = m.G1
	d2 = l1 + 357808 + aQ
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	cT = d3 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if d3 <= -1 {
		goto bI
	}
	cU = d1
	cf = by
	cV = cT
I:
	cW = cf + 3
	if cW == 0 {
		goto bJ
	}
	base.MemoryCopy(m, bx+bd, bx+(bd-(cV+cf))+-3, cW)
bJ:
	cg = cW + bd
	ch = cU
	goto bD
bI:
	if !(base.I32_extend8_s(by) < 0) {
		cU = d1
		cf = by & 31
		cV = by<<2&384 + cT
		goto I
	}
	l2 = m.G1
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+357808+aQ+2))))
	cU = aQ + 3
	cf = l3
	cV = by<<7&16256 + cT
	goto I
J:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = lD
	l = lE
	goto a
bF:
	tu = m.G1
	tv = m.G6
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	m.Env.PyErr_SetString(m, tw, tu+69012)
	a = m.M
	dA = 0
	dB = 1
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		k = dA
		l = dB
		goto a
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		k = dA
		l = dB
		goto a
	}
	lD = dA
	lE = dB
	goto J
bK:
	l8 = m.G1
	aN = bx + d8
	ea = m.Env.PyBytes_FromStringAndSize(m, aN, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[282]))) = ea
	if ea == 0 {
		goto h
	}
	l9 = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, aN+78, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[283]))) = eb
	if eb == 0 {
		goto h
	}
	ma = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, aN+142, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[284]))) = ec
	if ec == 0 {
		goto h
	}
	mb = m.G1
	ed = m.Env.PyBytes_FromStringAndSize(m, aN+211, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[285]))) = ed
	if ed == 0 {
		goto h
	}
	mc = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, aN+272, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[286]))) = ee
	if ee == 0 {
		goto h
	}
	md = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aN+280, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[287]))) = ef
	if ef == 0 {
		goto h
	}
	me = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aN+314, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[288]))) = eg
	if eg == 0 {
		goto h
	}
	mf = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aN+337, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[289]))) = eh
	if eh == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	c0 = 180
bL:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+931012+c0)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto r
	}
	ek = c0 + 4
	if ek != 760 {
		c0 = ek
		goto bL
	}
	mj = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = mj
	el = 1
	bz = m.Env.PyTuple_Pack(m, el, b)
	a = m.M
	if bz == 0 {
		goto bM
	}
	em = m.G1
	en = Fn6258(m, 0, em+784464, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[290]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eo {
		eq = en
		goto bN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ep
	if ep != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bO:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[290])))
	eq = ml
bN:
	if eq != 0 {
		goto L
	}
bM:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto L
	}
	k = 1
	l = el
	goto a
bH:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7+931012+ci+180))) = ck
	d8 = cY + d4
	d9 = cZ + 1
	if d9 != 137 {
		ci = ci + 4
		cY = d8
		cZ = d9
		goto bG
	}
	goto bK
h:
	dy = 0
	dz = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		k = dy
		l = dz
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA == 0 {
		lD = dy
		lE = dz
		goto J
	}
	k = dy
	l = dz
	goto a
L:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn != 0 {
		goto e
	}
	c1 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[290])))
	er = 0
	es = Fn6258(m, mo, c1+784552, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[291]))) = es
	if es == er {
		goto bP
	}
	et = m.G1
	eu = 0
	ev = Fn6258(m, eu, et+784572, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[292]))) = ev
	if ev != 0 {
		goto bQ
	}
bP:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto e
	}
bQ:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[293])))
	if mr == 0 {
		goto bR
	}
	c2 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[275])))
	mt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[294])))
	mu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[295])))
	mv = m.Env.PyObject_SetAttr(m, ms, mt, mu)
	a = m.M
	if mv < 0 {
		goto e
	}
bR:
	c3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c3 == 0 {
		goto e
	}
	mw = m.G1
	mx = m.Env.PyDict_GetItemString(m, c3, mw+40935)
	a = m.M
	if mx != 0 {
		goto bS
	}
	ew = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[275])))
	mz = m.Env.PyDict_SetItemString(m, c3, ew+40935, my)
	a = m.M
	if mz < 0 {
		goto e
	}
bS:
	aB = m.G1
	c4 = m.G23
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[296]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[297]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[298]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[299]))) = aB + 931736
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[300]))) = aB + 931656
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[301]))) = aB + 931620
	mA = Fn6259(m)
	a = m.M
	if mA < 0 {
		goto e
	}
	mB = Fn6260(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn6261(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn6262(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn6263(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn6264(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn6265(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[302])))
	c5 = 0
	be = Fn6266(m, mI, c5, c5)
	a = m.M
	if be == c5 {
		goto e
	}
	c6 = 0
	ex = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[276])))
	mK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[302])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, be)
	a = m.M
	if c6 <= mL {
		goto bT
	}
	F = 1
	G = be
	H = 0
	I = c6
d:
	ll = 0
	o = ll
	p = F
	q = G
	r = H
	s = I
	t = ll
c:
	e = o
	f = p
	c = q
	g = r
	h = s
	i = t
	j = 0
b:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if h == 0 {
		b1 = e
		b2 = f
		b3 = g
		b4 = i
		b5 = j
		goto s
	}
	aq = e
	ar = f
	as = g
	at = h
	au = i
	av = j
i:
	lo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lo {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lp
	if lp != 0 {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	b1 = aq
	b2 = ar
	b3 = as
	b4 = au
	b5 = av
s:
	if b3 == 0 {
		b6 = b1
		b7 = b2
		b8 = b4
		b9 = b5
		goto t
	}
	aw = b1
	ax = b2
	ay = b3
	az = b4
	aA = b5
j:
	lq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lq {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lr
	if lr != 0 {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b6 = aw
	b7 = ax
	b8 = az
	b9 = aA
t:
	if b6 == 0 {
		ca = b7
		cb = b8
		cc = b9
		goto u
	}
	cD = b6
	cE = b7
	cF = b8
	cG = b9
bU:
	ls = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ls {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lt
	if lt != 0 {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ca = cE
	cb = cF
	cc = cG
u:
	if cb == 0 {
		bb = ca
		bc = cc
		goto v
	}
	cH = ca
	cI = cb
	cJ = cc
bV:
	lu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lu {
		bb = cH
		bc = cJ
		goto v
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lv
	if lv != 0 {
		bb = cH
		bc = cJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bb = cH
	bc = cJ
v:
	cK = 1
	if bc == 0 {
		k = cK
		l = bb
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		k = cK
		l = bb
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		k = cK
		l = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	k = cK
	l = bb
	goto a
e:
	ly = 1
	k = ly
	l = ly
	goto a
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
N:
	eA = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	eB = 1
	mN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[304])))
	aR = Fn6266(m, mN, b+48, eB)
	a = m.M
	if aR == 0 {
		k = eB
		l = 2
		goto a
	}
	eC = 2
	mO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[303])))
	bf = Fn6267(m, aR, eD)
	a = m.M
	if bf == 0 {
		F = eC
		G = aR
		H = 0
		I = c6
		goto d
	}
	eE = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[276])))
	mR = m.Env.PyDict_SetItem(m, mQ, eD, bf)
	a = m.M
	if !(eE <= mR) {
		F = eC
		G = aR
		H = eE
		I = bf
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	eK = 1
	mT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[306])))
	aS = Fn6266(m, mT, b+48, eK)
	a = m.M
	if aS == 0 {
		k = eK
		l = 3
		goto a
	}
	eL = 3
	mU = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[305])))
	bg = Fn6267(m, aS, eM)
	a = m.M
	if bg == 0 {
		ao = eL
		ap = aS
		goto f
	}
	eN = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[276])))
	mX = m.Env.PyDict_SetItem(m, mW, eM, bg)
	a = m.M
	if mX < eN {
		F = eL
		G = aS
		H = eN
		I = bg
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	eS = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mY
	eT = 1
	mZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[308])))
	aT = Fn6266(m, mZ, b+48, eT)
	a = m.M
	if aT != 0 {
		goto bW
	}
	k = eT
	l = 5
	goto a
f:
	lk = 0
	F = ao
	G = ap
	H = lk
	I = lk
	goto d
bW:
	eU = 5
	m0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[307])))
	bh = Fn6267(m, aT, eV)
	a = m.M
	if bh == 0 {
		ao = eU
		ap = aT
		goto f
	}
	eW = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[276])))
	m3 = m.Env.PyDict_SetItem(m, m2, eV, bh)
	a = m.M
	if m3 < eW {
		F = eU
		G = aT
		H = eW
		I = bh
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eX {
		goto S
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eY
	if eY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	e1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m4
	e2 = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[310])))
	aU = Fn6266(m, m5, b+48, e2)
	a = m.M
	if aU == 0 {
		k = e2
		l = 6
		goto a
	}
	e3 = 6
	m6 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[309])))
	bi = Fn6267(m, aU, e4)
	a = m.M
	if bi == 0 {
		ao = e3
		ap = aU
		goto f
	}
	e5 = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[276])))
	m9 = m.Env.PyDict_SetItem(m, m8, e4, bi)
	a = m.M
	if m9 < e5 {
		F = e3
		G = aU
		H = e5
		I = bi
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	fa = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	fb = 1
	nb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[312])))
	aV = Fn6266(m, nb, b+48, fb)
	a = m.M
	if aV == 0 {
		k = fb
		l = 7
		goto a
	}
	fc = 7
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[311])))
	bj = Fn6267(m, aV, nd)
	a = m.M
	if bj == 0 {
		ao = fc
		ap = aV
		goto f
	}
	fd = 0
	fe = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[276])))
	nf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[313])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, bj)
	a = m.M
	if ng < fd {
		F = fc
		G = aV
		H = fd
		I = bj
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto X
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	fj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	fk = 1
	ni = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[312])))
	aW = Fn6266(m, ni, b+48, fk)
	a = m.M
	if aW == 0 {
		k = fk
		l = 8
		goto a
	}
	fl = 8
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[314])))
	bk = Fn6267(m, aW, nk)
	a = m.M
	if bk == 0 {
		ao = fl
		ap = aW
		goto f
	}
	fm = 0
	fn = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[276])))
	nm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[315])))
	nn = m.Env.PyDict_SetItem(m, nl, nm, bk)
	a = m.M
	if nn < fm {
		F = fl
		G = aW
		H = fm
		I = bk
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Y:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	fs = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	ft = 1
	np = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[317])))
	aX = Fn6266(m, np, b+48, ft)
	a = m.M
	if aX == 0 {
		k = ft
		l = 9
		goto a
	}
	fu = 9
	nq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[316])))
	bl = Fn6267(m, aX, fv)
	a = m.M
	if bl == 0 {
		ao = fu
		ap = aX
		goto f
	}
	fw = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[276])))
	nt = m.Env.PyDict_SetItem(m, ns, fv, bl)
	a = m.M
	if nt < fw {
		F = fu
		G = aX
		H = fw
		I = bl
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fx {
		goto aa
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fy
	if fy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto ab
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	fB = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	fC = 1
	nv = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[319])))
	aY = Fn6266(m, nv, b+48, fC)
	a = m.M
	if aY == 0 {
		k = fC
		l = 10
		goto a
	}
	fD = 10
	nw = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[318])))
	bm = Fn6267(m, aY, fE)
	a = m.M
	if bm == 0 {
		ao = fD
		ap = aY
		goto f
	}
	fF = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[276])))
	nz = m.Env.PyDict_SetItem(m, ny, fE, bm)
	a = m.M
	if nz < fF {
		F = fD
		G = aY
		H = fF
		I = bm
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ad
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	fK = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	fL = 1
	nB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[321])))
	aZ = Fn6266(m, nB, b+48, fL)
	a = m.M
	if aZ == 0 {
		k = fL
		l = 11
		goto a
	}
	fM = 11
	nC = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[320])))
	bn = Fn6267(m, aZ, fN)
	a = m.M
	if bn == 0 {
		ao = fM
		ap = aZ
		goto f
	}
	fO = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[276])))
	nF = m.Env.PyDict_SetItem(m, nE, fN, bn)
	a = m.M
	if nF < fO {
		F = fM
		G = aZ
		H = fO
		I = bn
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ae:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		goto af
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fS
	if fS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
af:
	fT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nG
	fU = 1
	nH = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[323])))
	a0 = Fn6266(m, nH, b+48, fU)
	a = m.M
	if a0 == 0 {
		k = fU
		l = 12
		goto a
	}
	fV = 12
	nI = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[322])))
	bo = Fn6267(m, a0, fW)
	a = m.M
	if bo == 0 {
		ao = fV
		ap = a0
		goto f
	}
	fX = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[276])))
	nL = m.Env.PyDict_SetItem(m, nK, fW, bo)
	a = m.M
	if nL < fX {
		F = fV
		G = a0
		H = fX
		I = bo
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto ah
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	f2 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nM
	c7 = 1
	nN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[325])))
	a1 = Fn6266(m, nN, b+48, c7)
	a = m.M
	if a1 == 0 {
		k = c7
		l = 13
		goto a
	}
	f3 = 13
	nO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[324])))
	bp = Fn6267(m, a1, f4)
	a = m.M
	if bp == 0 {
		ao = f3
		ap = a1
		goto f
	}
	f5 = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[276])))
	nR = m.Env.PyDict_SetItem(m, nQ, f4, bp)
	a = m.M
	if nR < f5 {
		F = f3
		G = a1
		H = f5
		I = bp
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f6 {
		goto ai
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f7
	if f7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto aj
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[320])))
	bq = Fn6268(m, nT)
	a = m.M
	if bq == 0 {
		k = c7
		l = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	ga = 16
	gb = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L != 0 {
		goto bX
	}
	cv = gb
	cw = ga
	cx = bq
	cy = 0
w:
	le = 0
	o = cv
	p = cw
	q = cx
	r = le
	s = cy
	t = le
	goto c
ak:
	lj = 0
	o = W
	p = a2
	q = ab
	r = S
	s = lj
	t = lj
	goto c
o:
	li = 0
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = li
	av = li
	goto i
al:
	cz = T
	cA = 29
	cB = ac
	cC = X
	goto o
am:
	cz = 0
	cA = lf
	cB = lg
	cC = lh
	goto o
bX:
	gc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gc {
		goto an
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gd
	if gd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
an:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ge + 1
bY:
	S = Fn6269(m, L)
	a = m.M
	if S == 0 {
		cv = gb
		cw = ga
		cx = L
		cy = L
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	ab = Fn6270(m, S)
	a = m.M
	if ab == 0 {
		cz = 0
		cA = 16
		cB = S
		cC = L
		goto o
	}
	a2 = 16
	c8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[326])))
	nU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[327])))
	nV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[328])))
	W = Fn6271(m, ab, S, gh, gh, nU, nV)
	a = m.M
	if W == 0 {
		F = a2
		G = ab
		H = S
		I = L
		goto d
	}
	if S == L {
		goto bZ
	}
	gi = 0
	nW = m.G1
	nX = m.Env.PyDict_SetItemString(m, W, nW+79663, L)
	a = m.M
	if nX < gi {
		o = W
		p = a2
		q = ab
		r = S
		s = L
		t = gi
		goto c
	}
bZ:
	gj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto ak
	}
	gl = 0
	gm = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[329])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[330])))
	n0 = m.Env.PyDict_SetItem(m, af, nY, nZ)
	a = m.M
	if n0 < gl {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gl
		goto c
	}
	gn = 0
	gp = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[331])))
	n2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[332])))
	n3 = m.Env.PyDict_SetItem(m, af, n1, n2)
	a = m.M
	if n3 < gn {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gn
		goto c
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G23
	n6 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[333])))
	if n4 != n5 {
		goto b0
	}
	n7 = m.Env.PyDict_SetItem(m, W, gq, af)
	a = m.M
	gr = n7
b1:
	gs = 0
	if gr < gs {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[326])))
	a3 = Fn6272(m, ab, oa, S, W)
	a = m.M
	if a3 == 0 {
		goto ak
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	gv = 0
	gw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[276])))
	od = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[326])))
	oe = m.Env.PyDict_SetItem(m, oc, od, a3)
	a = m.M
	if oe < gv {
		o = W
		p = a2
		q = ab
		r = S
		s = a3
		t = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	gB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	gD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[320])))
	br = Fn6268(m, og)
	a = m.M
	if br != 0 {
		goto b2
	}
	k = 1
	l = 29
	goto a
b0:
	n8 = m.Env.PyObject_SetItem(m, W, gq, af)
	a = m.M
	gr = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto b3
	}
	k6 = 29
	k7 = br
	k8 = 0
b4:
	k9 = 0
	aw = k9
	ax = k6
	ay = k7
	az = k9
	aA = k8
	goto j
l:
	e = B
	f = 72
	c = n
	g = bZ
	h = y
	i = b0
	j = 0
	goto b
m:
	e = B
	f = 72
	c = n
	g = Y
	h = y
	i = ad
	j = bY
	goto b
av:
	e = B
	f = 84
	c = n
	g = ld
	h = y
	i = 0
	j = aO
	goto b
x:
	e = B
	f = 87
	c = n
	g = dw
	h = y
	i = dx
	j = 0
	goto b
y:
	e = B
	f = 94
	c = n
	g = dv
	h = y
	i = 0
	j = aG
	goto b
n:
	e = bU
	f = 107
	c = v
	g = bV
	h = bW
	i = bX
	j = 0
	goto b
p:
	lc = 0
	o = lc
	p = cr
	q = cs
	r = lc
	s = ct
	t = cu
	goto c
k:
	e = a9
	f = 256
	c = J
	g = A
	h = ba
	i = D
	j = 0
	goto b
q:
	e = cp
	f = 305
	c = J
	g = A
	h = cq
	i = D
	j = 0
	goto b
b5:
	la = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < la {
		goto g
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb
	if lb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto aw
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aw:
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gH + 1
b6:
	cl = 29
	T = Fn6269(m, N)
	a = m.M
	if T == 0 {
		F = cl
		G = N
		H = N
		I = 0
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto ax
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gJ
	if gJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	gK = 0
	ac = Fn6270(m, T)
	a = m.M
	if ac == 0 {
		gL = 0
		o = T
		p = cl
		q = N
		r = gL
		s = gL
		t = gK
		goto c
	}
	c9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[334])))
	oh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[327])))
	oi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[335])))
	X = Fn6271(m, ac, T, gM, gM, oh, oi)
	a = m.M
	if X == 0 {
		o = T
		p = cl
		q = N
		r = ac
		s = 0
		t = gK
		goto c
	}
	if T == N {
		goto b7
	}
	gN = 0
	oj = m.G1
	ok = m.Env.PyDict_SetItemString(m, X, oj+79663, N)
	a = m.M
	if ok < gN {
		o = T
		p = cl
		q = N
		r = ac
		s = X
		t = gN
		goto c
	}
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto ay
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto al
	}
	gQ = 0
	da = 29
	gR = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[336])))
	om = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[337])))
	on = m.Env.PyDict_SetItem(m, ag, ol, om)
	a = m.M
	if on < gQ {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gQ
		goto c
	}
	gS = 0
	gT = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[338])))
	op = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[339])))
	oq = m.Env.PyDict_SetItem(m, ag, oo, op)
	a = m.M
	if oq < gS {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gS
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	os = m.G23
	ot = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[333])))
	if or != os {
		goto b8
	}
	ou = m.Env.PyDict_SetItem(m, X, gU, ag)
	a = m.M
	gV = ou
b9:
	gW = 0
	if gV < gW {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[334])))
	a4 = Fn6272(m, ac, ox, T, X)
	a = m.M
	if a4 == 0 {
		goto al
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	gZ = 0
	g0 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[276])))
	oA = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[334])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, a4)
	a = m.M
	if gZ <= oB {
		goto ca
	}
	o = T
	p = 29
	q = a4
	r = ac
	s = X
	t = gZ
	goto c
b8:
	ov = m.Env.PyObject_SetItem(m, X, gU, ag)
	a = m.M
	gV = ov
	goto b9
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g3 {
		goto aB
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g4
	if g4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g5 {
		goto aC
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g6
	if g6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto aD
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g8
	if g8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[316])))
	bs = Fn6268(m, oD)
	a = m.M
	if bs == 0 {
		k = 1
		l = 69
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		g9 = 0
		cD = bs
		cE = 69
		cF = g9
		cG = g9
		goto bU
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ha {
		goto aE
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hb
	if hb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aE:
	hc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hc + 1
cb:
	y = Fn6269(m, O)
	a = m.M
	if y == 0 {
		hd = 0
		aw = O
		ax = 69
		ay = O
		az = hd
		aA = hd
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	hg = 69
	B = Fn6270(m, y)
	a = m.M
	if B == 0 {
		lf = hg
		lg = O
		lh = y
		goto am
	}
	hh = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[311])))
	oE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[327])))
	n = Fn6271(m, B, y, hj, hj, oE, hh)
	a = m.M
	if n == 0 {
		aq = B
		ar = hg
		as = O
		at = y
		au = hh
		av = 0
		goto i
	}
	if y == O {
		goto cc
	}
	hk = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, n, oF+79663, O)
	a = m.M
	if !(hk <= oG) {
		o = B
		p = 69
		q = n
		r = O
		s = y
		t = hk
		goto c
	}
cc:
	hl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	bA = 69
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	hn = 0
	ho = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[340])))
	oI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[313])))
	oJ = m.Env.PyDict_SetItem(m, aC, oH, oI)
	a = m.M
	if oJ < hn {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hn
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G23
	oM = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[333])))
	if oK != oL {
		goto cd
	}
	oN = m.Env.PyDict_SetItem(m, n, hp, aC)
	a = m.M
	hq = oN
ce:
	hr = 0
	if hq < hr {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto cf
	}
	hu = 0
	bZ = hu
	b0 = hu
	goto l
cd:
	oO = m.Env.PyObject_SetItem(m, n, hp, aC)
	a = m.M
	hq = oO
	goto ce
cf:
	hv = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[341])))
	oR = m.G5
	oS = m.Env.PyDict_SetItem(m, Y, oQ, oR)
	a = m.M
	if oS < hv {
		bZ = Y
		b0 = hv
		goto l
	}
	hw = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[342])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, Y, oU, oV)
	a = m.M
	if oW < hw {
		bZ = Y
		b0 = hw
		goto l
	}
	db = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[343])))
	oZ = m.G33
	o0 = m.Env.PyDict_SetItem(m, Y, oY, oZ)
	a = m.M
	if o0 < db {
		bZ = Y
		b0 = db
		goto l
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bZ = Y
		b0 = db
		goto l
	}
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[336])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[344])))
	o3 = m.Env.PyDict_SetItem(m, ad, o1, o2)
	a = m.M
	if o3 < hx {
		bY = hx
		goto m
	}
	hz = 0
	hA = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[341])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[345])))
	o6 = m.Env.PyDict_SetItem(m, ad, o4, o5)
	a = m.M
	if o6 < hz {
		bY = hz
		goto m
	}
	hB = 0
	hC = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[342])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[345])))
	o9 = m.Env.PyDict_SetItem(m, ad, o7, o8)
	a = m.M
	if o9 < hB {
		bY = hB
		goto m
	}
	hD = 0
	hE = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[343])))
	pb = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[346])))
	pc = m.Env.PyDict_SetItem(m, ad, pa, pb)
	a = m.M
	if pc < hD {
		bY = hD
		goto m
	}
	dc = 0
	bB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[347])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[327])))
	pf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[276])))
	pg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[348])))
	ak = Fn6273(m, bB+784288, dc, pd, pe, pf, pg)
	a = m.M
	if ak == dc {
		bY = dc
		goto m
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = Y
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hF + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = ad
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hG + 1
ch:
	hH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hH {
		goto aI
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	if hI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hJ {
		goto aJ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hK
	if hK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = m.G23
	pk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[349])))
	if pi != pj {
		goto ci
	}
	pl = m.Env.PyDict_SetItem(m, n, hL, ak)
	a = m.M
	hM = pl
cj:
	hN = 0
	if hN <= hM {
		goto ck
	}
	e = B
	f = 72
	c = n
	g = hN
	h = y
	i = 0
	j = ak
	goto b
ci:
	pm = m.Env.PyObject_SetItem(m, n, hL, ak)
	a = m.M
	hM = pm
	goto cj
ck:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto aK
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cl
	}
	hQ = 0
	hW = hQ
	hX = hQ
cm:
	e = B
	f = 84
	c = n
	g = hW
	h = y
	i = hX
	j = 0
	goto b
cn:
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto co
	}
	h0 = 0
	dw = h0
	dx = h0
	goto x
cl:
	hR = 0
	hS = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[350])))
	po = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[351])))
	pp = m.Env.PyDict_SetItem(m, aO, pn, po)
	a = m.M
	if pp < hR {
		ld = hR
		goto av
	}
	dd = 0
	bC = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[352])))
	pr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[327])))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[276])))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[353])))
	aD = Fn6273(m, bC+784304, dd, pq, pr, ps, pt)
	a = m.M
	if aD == dd {
		ld = dd
		goto av
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aO
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
	if bD == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pw = m.G23
	px = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[354])))
	if pv != pw {
		goto cp
	}
	py = m.Env.PyDict_SetItem(m, n, hT, aD)
	a = m.M
	hU = py
cq:
	hV = 0
	if hV <= hU {
		goto cn
	}
	hW = hV
	hX = aD
	goto cm
cp:
	pz = m.Env.PyObject_SetItem(m, n, hT, aD)
	a = m.M
	hU = pz
	goto cq
co:
	h1 = 0
	h2 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[350])))
	pB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[309])))
	pC = m.Env.PyDict_SetItem(m, aE, pA, pB)
	a = m.M
	if pC < h1 {
		dw = h1
		dx = aE
		goto x
	}
	de = 0
	bE = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[355])))
	pE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[327])))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[276])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[356])))
	aF = Fn6273(m, bE+784320, de, pD, pE, pF, pG)
	a = m.M
	if aF == de {
		dw = de
		dx = aE
		goto x
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bF {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	if bF == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	pI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pJ = m.G23
	pK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[357])))
	if pI != pJ {
		goto cr
	}
	pL = m.Env.PyDict_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pL
cs:
	h5 = 0
	if h5 <= h4 {
		goto ct
	}
	e = B
	f = 87
	c = n
	g = h5
	h = y
	i = 0
	j = aF
	goto b
cr:
	pM = m.Env.PyObject_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pM
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG != 0 {
		goto cu
	}
	h8 = 0
	ig = h8
	ih = h8
cv:
	e = B
	f = 94
	c = n
	g = ig
	h = y
	i = ih
	j = 0
	goto b
cw:
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto aN
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[311])))
	a5 = Fn6272(m, B, p4, y, n)
	a = m.M
	if a5 == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	ik = 0
	il = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[276])))
	p7 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[311])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, a5)
	a = m.M
	if p8 < ik {
		o = B
		p = bA
		q = n
		r = ik
		s = y
		t = a5
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < im {
		goto aO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = in
	if in != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aO:
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < io {
		goto aP
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ip
	if ip != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		goto aQ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[311])))
	bt = Fn6268(m, qa)
	a = m.M
	if bt != 0 {
		goto cx
	}
	k = 1
	l = 107
	goto a
cu:
	h9 = 0
	ia = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[358])))
	pO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[322])))
	pP = m.Env.PyDict_SetItem(m, aG, pN, pO)
	a = m.M
	if pP < h9 {
		dv = h9
		goto y
	}
	df = 0
	ib = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[350])))
	pR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[359])))
	pS = m.Env.PyDict_SetItem(m, aG, pQ, pR)
	a = m.M
	if pS < df {
		dv = df
		goto y
	}
	bG = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[360])))
	pU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[327])))
	pV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[276])))
	pW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[361])))
	aH = Fn6273(m, bG+784336, 8, pT, pU, pV, pW)
	a = m.M
	if aH == 0 {
		dv = df
		goto y
	}
	pX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
	if bH == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pZ = m.G23
	p0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[362])))
	if pY != pZ {
		goto cy
	}
	p1 = m.Env.PyDict_SetItem(m, n, ic, aH)
	a = m.M
	id = p1
cz:
	ie = 0
	if ie <= id {
		goto cw
	}
	ig = ie
	ih = aH
	goto cv
cy:
	p2 = m.Env.PyObject_SetItem(m, n, ic, aH)
	a = m.M
	id = p2
	goto cz
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	iu = 107
	dg = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == dg {
		lf = iu
		lg = dg
		lh = bt
		goto am
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iv {
		goto aS
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw
	if iw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	ix = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ix {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ix + 1
cA:
	v = Fn6269(m, P)
	a = m.M
	if v == 0 {
		cz = P
		cA = iu
		cB = dg
		cC = P
		goto o
	}
	iy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iy {
		goto aT
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iz
	if iz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	iA = 0
	u = Fn6270(m, v)
	a = m.M
	if u == 0 {
		iB = 0
		bU = P
		bV = iA
		bW = iB
		bX = iB
		goto n
	}
	dh = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[363])))
	qb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[327])))
	qc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[364])))
	d = Fn6271(m, u, v, iC, iC, qb, qc)
	a = m.M
	if d == 0 {
		bU = P
		bV = iA
		bW = u
		bX = 0
		goto n
	}
	if v == P {
		goto cB
	}
	iD = 0
	qd = m.G1
	qe = m.Env.PyDict_SetItemString(m, d, qd+79663, P)
	a = m.M
	if qe < iD {
		bU = P
		bV = iD
		bW = u
		bX = d
		goto n
	}
cB:
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iE {
		goto aU
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iF
	if iF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	ae = 142
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		cr = ae
		cs = v
		ct = u
		cu = d
		goto p
	}
	iG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[341])))
	qh = m.G5
	qi = m.Env.PyDict_SetItem(m, C, qg, qh)
	a = m.M
	if qi < iG {
		o = C
		p = ae
		q = v
		r = iG
		s = u
		t = d
		goto c
	}
	iH = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[365])))
	ql = m.G5
	qm = m.Env.PyDict_SetItem(m, C, qk, ql)
	a = m.M
	if qm < iH {
		o = C
		p = ae
		q = v
		r = iH
		s = u
		t = d
		goto c
	}
	iI = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[342])))
	qp = m.G5
	qq = m.Env.PyDict_SetItem(m, C, qo, qp)
	a = m.M
	if qq < iI {
		o = C
		p = ae
		q = v
		r = iI
		s = u
		t = d
		goto c
	}
	di = 0
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[343])))
	qt = m.G33
	qu = m.Env.PyDict_SetItem(m, C, qs, qt)
	a = m.M
	if qu < di {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	iJ = 0
	iK = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[341])))
	qw = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[366])))
	qx = m.Env.PyDict_SetItem(m, U, qv, qw)
	a = m.M
	if qx < iJ {
		e = C
		f = ae
		c = v
		g = iJ
		h = u
		i = d
		j = U
		goto b
	}
	iL = 0
	iM = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[365])))
	qz = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[367])))
	qA = m.Env.PyDict_SetItem(m, U, qy, qz)
	a = m.M
	if qA < iL {
		e = C
		f = ae
		c = v
		g = iL
		h = u
		i = d
		j = U
		goto b
	}
	iN = 0
	iO = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[342])))
	qC = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[368])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iN {
		e = C
		f = ae
		c = v
		g = iN
		h = u
		i = d
		j = U
		goto b
	}
	iP = 0
	iQ = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[343])))
	qF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[369])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iP {
		e = C
		f = ae
		c = v
		g = iP
		h = u
		i = d
		j = U
		goto b
	}
	dj = 0
	bI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[370])))
	qI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[327])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[276])))
	qK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[371])))
	al = Fn6273(m, bI+784352, dj, qH, qI, qJ, qK)
	a = m.M
	if al == dj {
		e = C
		f = ae
		c = v
		g = dj
		h = u
		i = d
		j = U
		goto b
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iR + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = U
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iS + 1
cD:
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	iV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G23
	qO = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[349])))
	if qM != qN {
		goto cE
	}
	qP = m.Env.PyDict_SetItem(m, d, iX, al)
	a = m.M
	iY = qP
cF:
	iZ = 0
	if iZ <= iY {
		goto cG
	}
	o = iZ
	p = ae
	q = v
	r = al
	s = u
	t = d
	goto c
cE:
	qQ = m.Env.PyObject_SetItem(m, d, iX, al)
	a = m.M
	iY = qQ
	goto cF
cG:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cm = 199
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cr = cm
		cs = v
		ct = u
		cu = d
		goto p
	}
	i2 = 0
	i3 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[350])))
	qS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[351])))
	qT = m.Env.PyDict_SetItem(m, aI, qR, qS)
	a = m.M
	if qT < i2 {
		o = i2
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	dk = 0
	bJ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[372])))
	qV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[327])))
	qW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[276])))
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[373])))
	aJ = Fn6273(m, bJ+784368, dk, qU, qV, qW, qX)
	a = m.M
	if aJ == dk {
		o = dk
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aI
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
	if bK == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q0 = m.G23
	q1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[354])))
	if qZ != q0 {
		goto cH
	}
	q2 = m.Env.PyDict_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q2
cI:
	i6 = 0
	if i6 <= i5 {
		goto cJ
	}
	e = 0
	f = cm
	c = v
	g = i6
	h = u
	i = d
	j = aJ
	goto b
cH:
	q3 = m.Env.PyObject_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q3
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	bL = 204
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cr = bL
		cs = v
		ct = u
		cu = d
		goto p
	}
	i9 = 0
	ja = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[358])))
	q5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[322])))
	q6 = m.Env.PyDict_SetItem(m, ah, q4, q5)
	a = m.M
	if !(i9 <= q6) {
		e = 0
		f = bL
		c = v
		g = i9
		h = u
		i = d
		j = ah
		goto b
	}
	dl = 0
	jb = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[350])))
	q8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[374])))
	q9 = m.Env.PyDict_SetItem(m, ah, q7, q8)
	a = m.M
	if !(dl <= q9) {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	bM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[375])))
	rb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[327])))
	rc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[276])))
	rd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[376])))
	aK = Fn6273(m, bM+784384, 8, ra, rb, rc, rd)
	a = m.M
	if aK == 0 {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ah
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rg = m.G23
	rh = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[362])))
	if rf != rg {
		goto cK
	}
	ri = m.Env.PyDict_SetItem(m, d, jc, aK)
	a = m.M
	jd = ri
cL:
	je = 0
	if je <= jd {
		goto cM
	}
	o = je
	p = bL
	q = v
	r = aK
	s = u
	t = d
	goto c
cK:
	rj = m.Env.PyObject_SetItem(m, d, jc, aK)
	a = m.M
	jd = rj
	goto cL
cM:
	jf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jf {
		goto aZ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jg
	if jg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[363])))
	a6 = Fn6272(m, u, rl, v, d)
	a = m.M
	if a6 == 0 {
		jh = 0
		bU = jh
		bV = jh
		bW = u
		bX = d
		goto n
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ji = 0
	jj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[276])))
	ro = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[363])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, a6)
	a = m.M
	if rp < ji {
		bU = ji
		bV = a6
		bW = u
		bX = d
		goto n
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto a1
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	jo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jo {
		goto a2
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a2:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jq {
		goto a3
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jr
	if jr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[311])))
	bu = Fn6268(m, rr)
	a = m.M
	if bu == 0 {
		k = 1
		l = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	js = 224
	jt = 0
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		F = js
		G = bu
		H = jt
		I = 0
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto a4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jw + 1
cN:
	D = Fn6269(m, Q)
	a = m.M
	if D == 0 {
		F = js
		G = Q
		H = jt
		I = Q
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jx {
		goto a5
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jy
	if jy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	J = Fn6270(m, D)
	a = m.M
	if J == 0 {
		dm = 0
		aq = dm
		ar = 224
		as = dm
		at = Q
		au = D
		av = dm
		goto i
	}
	cn = 224
	dn = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[314])))
	rs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[327])))
	rt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[377])))
	A = Fn6271(m, J, D, jz, jz, rs, rt)
	a = m.M
	if A == 0 {
		cr = cn
		cs = J
		ct = Q
		cu = D
		goto p
	}
	if D == Q {
		goto cO
	}
	jA = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, A, ru+79663, Q)
	a = m.M
	if rv < jA {
		o = jA
		p = cn
		q = J
		r = A
		s = Q
		t = D
		goto c
	}
cO:
	jB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jB {
		goto a6
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jC
	if jC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		jD = 0
		a9 = jD
		ba = jD
		goto k
	}
	jE = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[378])))
	ry = m.G5
	rz = m.Env.PyDict_SetItem(m, E, rx, ry)
	a = m.M
	if rz < jE {
		a9 = jE
		ba = E
		goto k
	}
	jF = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[341])))
	rC = m.G5
	rD = m.Env.PyDict_SetItem(m, E, rB, rC)
	a = m.M
	if rD < jF {
		a9 = jF
		ba = E
		goto k
	}
	jG = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[342])))
	rG = m.G5
	rH = m.Env.PyDict_SetItem(m, E, rF, rG)
	a = m.M
	if rH < jG {
		a9 = jG
		ba = E
		goto k
	}
	do = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[343])))
	rK = m.G33
	rL = m.Env.PyDict_SetItem(m, E, rJ, rK)
	a = m.M
	if rL < do {
		a9 = do
		ba = E
		goto k
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		a9 = do
		ba = E
		goto k
	}
	jH = 0
	jI = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[378])))
	rN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[379])))
	rO = m.Env.PyDict_SetItem(m, V, rM, rN)
	a = m.M
	if !(jH <= rO) {
		e = jH
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jJ = 0
	jK = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[341])))
	rQ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[366])))
	rR = m.Env.PyDict_SetItem(m, V, rP, rQ)
	a = m.M
	if !(jJ <= rR) {
		e = jJ
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jL = 0
	jM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[342])))
	rT = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[368])))
	rU = m.Env.PyDict_SetItem(m, V, rS, rT)
	a = m.M
	if !(jL <= rU) {
		e = jL
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jN = 0
	jO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[343])))
	rW = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[380])))
	rX = m.Env.PyDict_SetItem(m, V, rV, rW)
	a = m.M
	if !(jN <= rX) {
		e = jN
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jP = 0
	bO = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[381])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[327])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[276])))
	r1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[382])))
	am = Fn6273(m, bO+784400, jP, rY, rZ, r0, r1)
	a = m.M
	if am == 0 {
		e = jP
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = E
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = V
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
cQ:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto a7
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	jU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	r3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r4 = m.G23
	r5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[349])))
	if r3 != r4 {
		goto cR
	}
	r6 = m.Env.PyDict_SetItem(m, A, jW, am)
	a = m.M
	jX = r6
cS:
	jY = 0
	if jY <= jX {
		goto cT
	}
	a9 = am
	ba = jY
	goto k
cR:
	r7 = m.Env.PyObject_SetItem(m, A, jW, am)
	a = m.M
	jX = r7
	goto cS
cT:
	jZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		j1 = 0
		cp = j1
		cq = j1
		goto q
	}
	j2 = 0
	j3 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[358])))
	r9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[322])))
	sa = m.Env.PyDict_SetItem(m, ai, r8, r9)
	a = m.M
	if sa < j2 {
		cp = ai
		cq = j2
		goto q
	}
	dp = 0
	j4 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[350])))
	sc = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[359])))
	sd = m.Env.PyDict_SetItem(m, ai, sb, sc)
	a = m.M
	if sd < dp {
		cp = ai
		cq = dp
		goto q
	}
	bP = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[383])))
	sf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[327])))
	sg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[276])))
	sh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[384])))
	aL = Fn6273(m, bP+784416, 8, se, sf, sg, sh)
	a = m.M
	if aL == 0 {
		cp = ai
		cq = dp
		goto q
	}
	si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ai
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
	if bQ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	sj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sk = m.G23
	sl = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[362])))
	if sj != sk {
		goto cU
	}
	sm = m.Env.PyDict_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sm
cV:
	j7 = 0
	if j7 <= j6 {
		goto cW
	}
	e = 0
	f = 305
	c = J
	g = A
	h = j7
	i = D
	j = aL
	goto b
cU:
	sn = m.Env.PyObject_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sn
	goto cV
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[314])))
	a7 = Fn6272(m, J, sp, D, A)
	a = m.M
	if a7 == 0 {
		ka = 0
		o = ka
		p = cn
		q = J
		r = A
		s = ka
		t = D
		goto c
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kb = 0
	kc = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[276])))
	ss = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[314])))
	st = m.Env.PyDict_SetItem(m, sr, ss, a7)
	a = m.M
	if !(kb <= st) {
		e = 0
		f = cn
		c = J
		g = A
		h = kb
		i = D
		j = a7
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kd {
		goto bb
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ke
	if ke != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	kf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kf {
		goto bc
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kg
	if kg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bd:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		goto be
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kk
	if kk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[311])))
	bv = Fn6268(m, sv)
	a = m.M
	if bv == 0 {
		k = 1
		l = 323
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		cH = 323
		cI = bv
		cJ = 0
		goto bV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kl {
		goto bf
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = km
	if km != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bf:
	kn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kn + 1
cX:
	co = 323
	x = Fn6269(m, R)
	a = m.M
	if x == 0 {
		dq = 0
		o = dq
		p = co
		q = R
		r = dq
		s = dq
		t = R
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ko {
		goto bg
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kp
	if kp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dr = 0
	z = Fn6270(m, x)
	a = m.M
	if z == dr {
		F = co
		G = R
		H = x
		I = dr
		goto d
	}
	ds = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[385])))
	sw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[327])))
	sx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[386])))
	w = Fn6271(m, z, x, kq, kq, sw, sx)
	a = m.M
	if w == 0 {
		o = 0
		p = co
		q = R
		r = x
		s = dr
		t = z
		goto c
	}
	if x == R {
		goto cY
	}
	kr = 0
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, w, sy+79663, R)
	a = m.M
	if !(kr <= sz) {
		e = 0
		f = co
		c = R
		g = x
		h = kr
		i = z
		j = w
		goto b
	}
cY:
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto bh
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		aw = 0
		ax = 361
		ay = x
		az = z
		aA = w
		goto j
	}
	ku = 0
	aP = 361
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[341])))
	sC = m.G5
	sD = m.Env.PyDict_SetItem(m, K, sB, sC)
	a = m.M
	if !(ku <= sD) {
		e = 0
		f = aP
		c = K
		g = x
		h = ku
		i = z
		j = w
		goto b
	}
	kv = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[342])))
	sG = m.G5
	sH = m.Env.PyDict_SetItem(m, K, sF, sG)
	a = m.M
	if !(kv <= sH) {
		e = 0
		f = aP
		c = K
		g = x
		h = kv
		i = z
		j = w
		goto b
	}
	dt = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[343])))
	sK = m.G33
	sL = m.Env.PyDict_SetItem(m, K, sJ, sK)
	a = m.M
	if !(dt <= sL) {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	kw = 0
	kx = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[341])))
	sN = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[366])))
	sO = m.Env.PyDict_SetItem(m, Z, sM, sN)
	a = m.M
	if sO < kw {
		e = Z
		f = aP
		c = K
		g = x
		h = kw
		i = z
		j = w
		goto b
	}
	ky = 0
	kz = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[342])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[368])))
	sR = m.Env.PyDict_SetItem(m, Z, sP, sQ)
	a = m.M
	if sR < ky {
		e = Z
		f = aP
		c = K
		g = x
		h = ky
		i = z
		j = w
		goto b
	}
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[343])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[387])))
	sU = m.Env.PyDict_SetItem(m, Z, sS, sT)
	a = m.M
	if sU < kA {
		e = Z
		f = aP
		c = K
		g = x
		h = kA
		i = z
		j = w
		goto b
	}
	bR = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[388])))
	sW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[327])))
	sX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[276])))
	sY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[389])))
	an = Fn6273(m, bR+784432, 0, sV, sW, sX, sY)
	a = m.M
	if an == 0 {
		e = Z
		f = aP
		c = K
		g = x
		h = 0
		i = z
		j = w
		goto b
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = K
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kC {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = Z
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kD + 1
c0:
	kE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kE {
		goto bi
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kF
	if kF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bi:
	kG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kG {
		goto bj
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kH
	if kH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bj:
	s0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s1 = m.G23
	s2 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[349])))
	if s0 != s1 {
		goto c1
	}
	s3 = m.Env.PyDict_SetItem(m, w, kI, an)
	a = m.M
	kJ = s3
c2:
	kK = 0
	if kK <= kJ {
		goto c3
	}
	aq = kK
	ar = 361
	as = x
	at = an
	au = z
	av = w
	goto i
c1:
	s4 = m.Env.PyObject_SetItem(m, w, kI, an)
	a = m.M
	kJ = s4
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kL {
		goto bk
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kM
	if kM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bk:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aw = 0
		ax = 408
		ay = x
		az = z
		aA = w
		goto j
	}
	kN = 0
	du = 408
	kO = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[358])))
	s6 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[322])))
	s7 = m.Env.PyDict_SetItem(m, aj, s5, s6)
	a = m.M
	if s7 < kN {
		aq = kN
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	kP = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[350])))
	s9 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[359])))
	ta = m.Env.PyDict_SetItem(m, aj, s8, s9)
	a = m.M
	if !(0 <= ta) {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	bS = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[390])))
	tc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[327])))
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[276])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[391])))
	aM = Fn6273(m, bS+784448, 8, tb, tc, td, te)
	a = m.M
	if aM == 0 {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = aj
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
	if bT == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	tg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = m.G23
	ti = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[362])))
	if tg != th {
		goto c4
	}
	tj = m.Env.PyDict_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tj
c5:
	if 0 <= kR {
		goto c6
	}
	aw = aM
	ax = 408
	ay = x
	az = z
	aA = w
	goto j
c4:
	tk = m.Env.PyObject_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tk
	goto c5
c6:
	kS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kS {
		goto bl
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kT
	if kT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	kU = 323
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[385])))
	a8 = Fn6272(m, z, tm, x, w)
	a = m.M
	if a8 == 0 {
		aw = 0
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kV = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[276])))
	tp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[385])))
	tq = m.Env.PyDict_SetItem(m, to, tp, a8)
	a = m.M
	if tq < 0 {
		aw = a8
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bm
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bm:
	kY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kY {
		goto bn
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kZ
	if kZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto bo
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	k2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k2 {
		goto bp
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k3
	if k3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto e
	}
	k4 = 0
	k5 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[276])))
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[392])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, bw)
	a = m.M
	if k4 <= tt {
		goto b5
	}
	k6 = 1
	k7 = bw
	k8 = k4
	goto b4
bu:
	tB = m.Env.PyErr_Occurred(m)
	a = m.M
	if tB != 0 {
		goto g
	}
	tC = m.G1
	tD = m.G3
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	m.Env.PyErr_SetString(m, tE, tC+40930)
	a = m.M
	goto g
bw:
	lJ = 0
	goto bx
}
func Fn9354(m *base.Module, l0 int32) int32 {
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
	fX = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[393])))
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
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[393]))) = l0
	d8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[394]))) = d8
	eB = 0
	if d8 != 0 {
		goto cB
	}
	h = eB
	g = b
	i = 1
a:
	Fw = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[393])))
	if rZ == 0 {
		goto cC
	}
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[394])))
	if h^1|base.B2i32(Fy == 0) != 0 {
		eA = rZ
		goto cD
	}
	fU = m.G1
	Fn9379(m, fU+24376, i, fU+2242)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[393])))
	if r0 == 0 {
		aI = g
		goto j
	}
	eA = r0
cD:
	Fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[393]))) = 0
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
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[393])))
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
	m.Env.PyErr_SetString(m, r8, r6+94378)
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
	f2 = m.Env.PyImport_AddModuleRef(m, f1+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[395]))) = f2
	if f2 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[396]))) = f4
	if f4 == 0 {
		h = eB
		g = b
		i = 1
		goto a
	}
	f5 = 0
	eC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[393])))
	sa = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[395])))
	sb = m.Env.PyObject_SetAttrString(m, r9, eC+79331, sa)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE + 24381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eE + 50919
	f7 = b + 48
	sd = m.Env.PyOS_snprintf(m, f7, int32(200), eE+70480, b+f6)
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
	*(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[397]))) = ga
	if ga == 0 {
		h = f9
		g = b
		i = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+99017, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[398]))) = gd
	if gd == 0 {
		h = gb
		g = b
		i = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+99017, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[399]))) = gg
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
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(sg+521616+eH))))
	b9 = gi
	d9 = sh | 65280
	bw = eH + 1
cJ:
	if d9&1 == 0 {
		goto cK
	}
	si = m.G1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(si+521616+bw))))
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
	so = int32(*(*uint16)(unsafe.Add(a, uint32(sn+520288+ed))))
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
	gl = sk + 521616 + bw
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
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(sl+521616+bw+2))))
	eJ = bw + 3
	ea = sm
	eK = c2<<7&16256 + eI
	goto K
cN:
	Ft = m.G1
	Fu = m.G6
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	m.Env.PyErr_SetString(m, Fv, Ft+69012)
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
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(gu+521472+eg+140))))
	gv = sr & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, c1+eP, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+974308+eg+1608))) = gw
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
	*(*int32)(unsafe.Add(a, uint32(sq+974308+ed+288))) = ef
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
	st = *(*int32)(unsafe.Add(a, uint32(ss+974308+eS)))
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
	*(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[400]))) = gD
	if gD == aj {
		h = aj
		g = b
		i = eT
		goto a
	}
	sw = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[401]))) = gE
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
	*(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[402]))) = gF
	if gF == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sy = m.G1
	gG = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[403]))) = gG
	if gG == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sz = m.G1
	gH = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[404]))) = gH
	if gH == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sA = m.G1
	gI = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[405]))) = gI
	if gI == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sB = m.G1
	gJ = m.Env.PyLong_FromLong(m, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[406]))) = gJ
	if gJ == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sC = m.G1
	gK = m.Env.PyLong_FromLong(m, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[407]))) = gK
	if gK == 0 {
		h = aj
		g = b
		i = aJ
		goto a
	}
	sD = m.G1
	gL = m.Env.PyLong_FromLong(m, int32(256))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[408]))) = gL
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
	c3 = m.Env.PyUnicode_FromStringAndSize(m, sF+86372, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[409]))) = gP
cZ:
	sJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = sJ
	gT = 1
	c5 = m.Env.PyTuple_Pack(m, gT, b)
	a = m.M
	if c5 == 0 {
		goto c0
	}
	gU = m.G1
	gV = Fn9355(m, 0, gU+832576, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[410]))) = gV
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
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[410])))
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
	*(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[409]))) = gS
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
	sO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[410])))
	gZ = Fn9355(m, sO, eU+832664, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[411]))) = gZ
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[412])))
	if sR == 0 {
		goto c4
	}
	eV = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[393])))
	sT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[413])))
	sU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[414])))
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
	sX = m.Env.PyDict_GetItemString(m, eW, sW+24381)
	a = m.M
	if sX != 0 {
		goto c5
	}
	g0 = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[393])))
	sZ = m.Env.PyDict_SetItemString(m, eW, g0+24381, sY)
	a = m.M
	if sZ < 0 {
		goto e
	}
c5:
	s0 = Fn9356(m)
	a = m.M
	if s0 < 0 {
		goto e
	}
	s1 = Fn9357(m)
	a = m.M
	if s1 < 0 {
		goto e
	}
	s2 = Fn9358(m)
	a = m.M
	if s2 < 0 {
		goto e
	}
	s3 = m.G1
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[415]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < g2 {
		goto c6
	}
	s4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s4))) = g2 + 1
c6:
	s5 = Fn9359(m)
	a = m.M
	if s5 < 0 {
		goto e
	}
	s6 = Fn9360(m)
	a = m.M
	if s6 < 0 {
		goto e
	}
	s7 = Fn9361(m)
	a = m.M
	if s7 < 0 {
		goto e
	}
	s8 = Fn9362(m)
	a = m.M
	if s8 < 0 {
		goto e
	}
	r = 1
	eX = 0
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[416])))
	ca = Fn9363(m, ta, eX, eX)
	a = m.M
	if ca == 0 {
		h = r
		g = b
		i = 132
		goto a
	}
	g3 = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[394])))
	tc = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[416])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[415])))
	Fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[415]))) = Fs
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
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[417])))
	cb = Fn9363(m, tf, eY, eY)
	a = m.M
	if cb == 0 {
		h = r
		g = b
		i = 133
		goto a
	}
	g6 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[394])))
	th = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[417])))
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
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[418])))
	cc = Fn9363(m, tk, eZ, eZ)
	a = m.M
	if cc == 0 {
		h = r
		g = b
		i = 134
		goto a
	}
	g9 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[394])))
	tm = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[418])))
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
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[419])))
	cd = Fn9363(m, tp, e0, e0)
	a = m.M
	if cd == 0 {
		h = r
		g = b
		i = 135
		goto a
	}
	hc = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[394])))
	tr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[419])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tu
	tv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tv
	ce = Fn9364(m, b+48, 3)
	a = m.M
	if ce == 0 {
		h = r
		g = b
		i = 137
		goto a
	}
	hf = 0
	hg = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[394])))
	tx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[423])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[424])))
	e2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[425])))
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
	tC = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[394])))
	tD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[426])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[424])))
	e3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[427])))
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
	tI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[394])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[428])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[424])))
	e4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[429])))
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
	tO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[394])))
	tP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[430])))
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
	tR = m.G8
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
	ag = Fn9365(m, H)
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
	au = Fn9366(m, ag)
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
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[420])))
	tT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[431])))
	aK = Fn9367(m, au, ag, hI, hI, tT, hG)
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
	tV = m.Env.PyDict_SetItemString(m, aK, tU+79663, H)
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
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[420])))
	bA = Fn9368(m, au, tX, ag, aK)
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
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[417])))
	aL = Fn9369(m, t3)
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
	tZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[394])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[420])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[432])))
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
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[417])))
	aM = Fn9369(m, t9)
	a = m.M
	if aM == ej {
		fM = e6
		fN = ej
		fO = av
		goto C
	}
	ua = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[433])))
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
	cf = Fn9370(m, av, bB)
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
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[434])))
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
	ug = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[394])))
	uh = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[435])))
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
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[435])))
	ch = Fn9369(m, uk)
	a = m.M
	if ch == 0 {
		h = 1
		g = b
		i = 164
		goto a
	}
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[436])))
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
	un = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[394])))
	uo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[437])))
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
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ur
	an = 167
	us = m.G20
	ck = Fn9371(m, us, b+52, -2147483647)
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
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[438])))
	cl = Fn9372(m, uu)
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
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[437])))
	c6 = Fn9369(m, uw)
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	cm = Fn9371(m, uy, b+52, -2147483646)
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
	uz = m.G22
	if iC == uz {
		goto ds
	}
	uA = m.G16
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
	uE = m.G22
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
	fC = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[415]))) = ev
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
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[415])))
	dL = Fi
ay:
	Fj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[440])))
	Fk = m.G5
	if fD == Fk {
		goto dy
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	Fl = *(*int32)(unsafe.Add(a, uint32(q2)+84))
	Fm = m.G15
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
	fe = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[415])))
	uJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[415]))) = uJ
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
	uK = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[394])))
	uL = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[441])))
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
	uG = m.G37
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = Fn9373(m, iO, uH)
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
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[441])))
	aN = Fn9369(m, uO)
	a = m.M
	if aN == 0 {
		goto aE
	}
	uP = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[442])))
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
	uT = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[406])))
	uU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[443])))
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
	uW = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[407])))
	uX = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[444])))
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
	ep = Fn9371(m, ax, b+52, -2147483647)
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[416])))
	aO = Fn9369(m, u0)
	a = m.M
	if aO == 0 {
		goto aJ
	}
	u1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[445])))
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
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[416])))
	aP = Fn9369(m, u6)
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
	jg = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[446])))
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
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[435])))
	c8 = Fn9369(m, vc)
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
	aQ = Fn9371(m, bC, b+52, -2147483647)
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
	fg = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[447])))
	ve = m.G5
	if fg == ve {
		goto dM
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(jp)+84))
	vg = m.G15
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
	aR = Fn9371(m, ak, b+52, -2147483647)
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
	jw = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[448])))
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
	vn = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[394])))
	vo = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[449])))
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
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[416])))
	aS = Fn9369(m, vr)
	a = m.M
	if aS == 0 {
		goto aU
	}
	vs = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[445])))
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
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vx
	cq = Fn9371(m, cp, b+52, -2147483647)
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
	vy = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[394])))
	vz = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[451])))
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
	vB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[452])))
	vC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[431])))
	vD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[394])))
	vE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[453])))
	bE = Fn9374(m, c9+832000, vB, vC, vD, vE)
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
	vG = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[394])))
	vH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[452])))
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
	vJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[454])))
	vK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[431])))
	vL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[394])))
	vM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[455])))
	bF = Fn9374(m, da+832016, vJ, vK, vL, vM)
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
	vO = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[394])))
	vP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[454])))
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
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[416])))
	aT = Fn9369(m, vS)
	a = m.M
	if aT == 0 {
		goto a0
	}
	vT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[445])))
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
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	aU = Fn9371(m, cr, b+52, -2147483647)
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
	j2 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[457])))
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
	v3 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[394])))
	v4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[458])))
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
	v6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[459])))
	v7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[431])))
	v8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[394])))
	v9 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[460])))
	bH = Fn9374(m, db+832032, v6, v7, v8, v9)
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
	wb = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[394])))
	wc = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[459])))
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
	we = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[461])))
	wf = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[431])))
	wg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[394])))
	wh = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[462])))
	bI = Fn9374(m, dc+832048, we, wf, wg, wh)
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
	wj = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[394])))
	wk = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[461])))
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
	wm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wm
	wn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wn
	wo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wp
	wq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ws
	cs = Fn9364(m, b+48, 7)
	a = m.M
	if cs == 0 {
		h = 1
		g = b
		i = 232
		goto a
	}
	kf = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[394])))
	wu = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[470])))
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
	wx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wF
	wG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wH
	wI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wI
	ct = Fn9364(m, b+48, 13)
	a = m.M
	if ct == 0 {
		h = 1
		g = b
		i = 234
		goto a
	}
	ki = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[394])))
	wK = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[483])))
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
	wM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[484])))
	wN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[431])))
	wO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[394])))
	wP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[485])))
	V = Fn9374(m, dd+832064, wM, wN, wO, wP)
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
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[486])))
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
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[470])))
	kn = Fn9369(m, wU)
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
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[483])))
	ko = Fn9369(m, wX)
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
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = wZ + 5057
	kp = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[394])))
	w1 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[484])))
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
	w3 = m.G23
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
	d = Fn9365(m, K)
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
	e = Fn9366(m, d)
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
	w7 = m.Env.PyDict_SetItemString(m, c, w6+79663, K)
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
	kB = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[487])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[488])))
	w4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[431])))
	w5 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[489])))
	c = Fn9367(m, e, d, kv, kv, w4, w5)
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
	xa = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[490])))
	xb = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[491])))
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
	xd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[492])))
	xe = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[493])))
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
	xg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[494])))
	xh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[495])))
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
	xj = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[496])))
	xk = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[497])))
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
	xm = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[498])))
	xn = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[499])))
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
	xp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[500])))
	xq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[501])))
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
	xs = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[502])))
	xt = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[503])))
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
	xv = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[504])))
	xw = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[505])))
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
	xy = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[506])))
	xz = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[507])))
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
	xC = m.G23
	xD = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[508])))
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
	xG = m.G23
	kZ = *(*int32)(unsafe.Add(a, uint32(xG)))
	if 1073741823 < kZ {
		goto ea
	}
	xH = m.G23
	*(*int32)(unsafe.Add(a, uint32(xH))) = kZ + 1
ea:
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[508])))
	k0 = m.Env.PyObject_GetItem(m, c, xJ)
	a = m.M
	if k0 != 0 {
		de = k0
		goto be
	}
	xK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[508])))
	xM = m.G23
	k1 = Fn9369(m, xL)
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
	xN = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[509])))
	k3 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k3
	bK = m.Env.PyObject_VectorcallMethod(m, xO, b+48, int32(-2147483645), int32(0))
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < k4 {
		goto bf
	}
	xP = m.G23
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(xP))) = k5
	if k5 != 0 {
		goto bf
	}
	xQ = m.G23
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
	xS = m.G23
	xT = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[510])))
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
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[498])))
	xY = m.Env.PySet_Add(m, ap, xX)
	a = m.M
	if xY < lf {
		eu = lf
		goto u
	}
	lg = 0
	xZ = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[500])))
	x1 = m.Env.PySet_Add(m, ap, x0)
	a = m.M
	if x1 < lg {
		eu = lg
		goto u
	}
	lh = 0
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[506])))
	x4 = m.Env.PySet_Add(m, ap, x3)
	a = m.M
	if x4 < lh {
		eu = lh
		goto u
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = m.G23
	x7 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[511])))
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
	ya = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[512])))
	yb = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[431])))
	yc = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[394])))
	yd = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[513])))
	aV = Fn9374(m, df+832080, ya, yb, yc, yd)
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
	yg = m.G23
	yh = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[514])))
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
	yk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[515])))
	yl = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[431])))
	ym = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[394])))
	yn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[516])))
	cu = Fn9374(m, dg+832096, yk, yl, ym, yn)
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
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[517])))
	bL = Fn9371(m, yq, b+52, -2147483647)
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
	ys = m.G23
	yt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[518])))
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
	yw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[519])))
	yx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[431])))
	yy = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[394])))
	yz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[520])))
	cv = Fn9374(m, dh+832112, yw, yx, yy, yz)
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
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[517])))
	bM = Fn9371(m, yC, b+52, -2147483647)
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
	yE = m.G23
	yF = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[521])))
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
	yI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[522])))
	yJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[431])))
	yK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[394])))
	yL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[523])))
	cw = Fn9374(m, di+832128, yI, yJ, yK, yL)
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
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[517])))
	bN = Fn9371(m, yO, b+52, -2147483647)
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
	yQ = m.G23
	yR = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[524])))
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
	yU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[525])))
	yV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[431])))
	yW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[394])))
	yX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[526])))
	aW = Fn9374(m, dj+832144, yU, yV, yW, yX)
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
	y0 = m.G23
	y1 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[527])))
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
	y4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[528])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[431])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[394])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[529])))
	az = Fn9374(m, dk+832160, y4, y5, y6, y7)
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
	fm = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fm
	lY = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lY + 1
ev:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G23
	zc = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[531])))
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
	zf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[532])))
	zg = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[431])))
	zh = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[394])))
	zi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[533])))
	aX = Fn9374(m, dl+832176, zf, zg, zh, zi)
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
	zl = m.G23
	zm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[534])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[535])))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[536])))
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
	zt = m.G23
	zu = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[535])))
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
	zx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[537])))
	zy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[431])))
	zz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[394])))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[538])))
	aZ = Fn9374(m, dm+832192, zx, zy, zz, zA)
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
	zD = m.G23
	zE = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[539])))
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
	zH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[540])))
	zI = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[431])))
	zJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[394])))
	zK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[541])))
	a0 = Fn9374(m, dn+832208, zH, zI, zJ, zK)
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
	zN = m.G23
	zO = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[442])))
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
	zR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[542])))
	zS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[431])))
	zT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[394])))
	zU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[543])))
	a1 = Fn9374(m, do+832224, zR, zS, zT, zU)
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
	zX = m.G23
	zY = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[544])))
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
	z1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[545])))
	z2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[431])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[394])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[546])))
	a2 = Fn9374(m, dp+832240, z1, z2, z3, z4)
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
	z7 = m.G23
	z8 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[547])))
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
	Ab = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[548])))
	Ac = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[431])))
	Ad = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[394])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[549])))
	a3 = Fn9374(m, dq+832256, Ab, Ac, Ad, Ae)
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
	Ah = m.G23
	Ai = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[550])))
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
	Al = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[551])))
	Am = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[431])))
	An = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[394])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[552])))
	a4 = Fn9374(m, dr+832272, Al, Am, An, Ao)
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
	Ar = m.G23
	As = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[553])))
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
	Av = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[554])))
	Aw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[431])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[394])))
	Ay = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[555])))
	a5 = Fn9374(m, ds+832288, Av, Aw, Ax, Ay)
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
	AB = m.G23
	AC = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[556])))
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
	AF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[557])))
	AG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[431])))
	AH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[394])))
	AI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[558])))
	aA = Fn9374(m, dt+832304, AF, AG, AH, AI)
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
	fo = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fo
	m1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < m1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = m1 + 1
e2:
	AL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AM = m.G23
	AN = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[560])))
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
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[560])))
	m7 = m.Env.PyObject_GetItem(m, c, AR)
	a = m.M
	if m7 != 0 {
		bO = m7
		goto bC
	}
	AS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[560])))
	m8 = Fn9369(m, AT)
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
	AV = m.G23
	AW = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[561])))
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
	AZ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[562])))
	A0 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[431])))
	A1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[394])))
	A2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[563])))
	a6 = Fn9374(m, du+832320, AZ, A0, A1, A2)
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
	A5 = m.G23
	A6 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[564])))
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
	A9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[565])))
	Ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[431])))
	Bb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[394])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[566])))
	aB = Fn9374(m, dv+832336, A9, Ba, Bb, Bc)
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
	fp = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fp
	nl = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nl {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = nl + 1
fc:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bg = m.G23
	Bh = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[567])))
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
	Bk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[568])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[431])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[394])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[569])))
	aC = Fn9374(m, dw+832352, Bk, Bl, Bm, Bn)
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
	fq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(aC)+64)) = fq
	ns = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ns {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = ns + 1
fg:
	Bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Br = m.G23
	Bs = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[570])))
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
	Bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[571])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[431])))
	Bx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[394])))
	By = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[572])))
	aD = Fn9374(m, dx+832368, Bv, Bw, Bx, By)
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
	fr = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = fr
	nz = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nz + 1
fk:
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G23
	BD = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[573])))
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
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[418])))
	a7 = Fn9369(m, BH)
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
	nG = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[574])))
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
	bQ = Fn9376(m, bP)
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
	BN = m.G23
	BO = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[575])))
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
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[488])))
	bR = Fn9368(m, e, BS, d, c)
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
	BU = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[394])))
	BV = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[488])))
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
	BX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[394])))
	BY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[576])))
	BZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[577])))
	B0 = m.Env.PyDict_SetItem(m, BX, BY, BZ)
	a = m.M
	if !(0 <= B0) {
		h = 1
		g = b
		i = 465
		goto a
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[576])))
	cx = Fn9369(m, B2)
	a = m.M
	if cx == 0 {
		h = 1
		g = b
		i = 466
		goto a
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[578])))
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
	B5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[394])))
	B6 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[579])))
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
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[416])))
	a8 = Fn9369(m, B9)
	a = m.M
	if a8 == 0 {
		goto bR
	}
	Ca = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[445])))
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
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[576])))
	cz = Fn9369(m, Cf)
	a = m.M
	if cz == 0 {
		X = r
		Y = b
		Z = 470
		aa = L
		goto h
	}
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[580])))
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
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[581])))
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
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[579])))
	cB = Fn9369(m, Cl)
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
	cC = Fn9370(m, bS, cB)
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
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[582])))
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
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[416])))
	a9 = Fn9369(m, Cp)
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
	or = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[583])))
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
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[416])))
	ba = Fn9369(m, Cv)
	a = m.M
	if ba == 0 {
		qT = 486
		qU = aq
		qV = aE
		goto fy
	}
	Cw = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[584])))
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
	dy = Fn9377(m, aE, bT)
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
	cD = Fn9371(m, L, b+52, -2147483646)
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
	CA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[394])))
	CB = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[585])))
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
	CD = m.G23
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
	s = Fn9365(m, N)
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
	t = Fn9366(m, s)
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
	CH = m.Env.PyDict_SetItemString(m, f, CG+79663, N)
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
	CI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[586])))
	CJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[431])))
	CK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[394])))
	CL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[587])))
	bb = Fn9374(m, dz+832384, CI, CJ, CK, CL)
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
	CO = m.G23
	CP = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[588])))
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
	oR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[421])))
	CE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[431])))
	CF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[589])))
	f = Fn9367(m, t, s, oR, oR, CE, CF)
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
	CS = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[590])))
	CT = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[431])))
	CU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[394])))
	CV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[591])))
	bc = Fn9374(m, dA+832400, CS, CT, CU, CV)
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
	CY = m.G23
	CZ = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[592])))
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
	C2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[593])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[431])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[394])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[594])))
	aF = Fn9374(m, dB+832416, C2, C3, C4, C5)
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
	fv = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = fv
	o9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < o9 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = o9 + 1
fS:
	C8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C9 = m.G23
	Da = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[514])))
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
	Dd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[595])))
	De = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[431])))
	Df = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[394])))
	Dg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[596])))
	bd = Fn9374(m, dC+832432, Dd, De, Df, Dg)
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
	Dj = m.G23
	Dk = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[597])))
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
	Dn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[598])))
	Do = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[431])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[394])))
	Dq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[599])))
	be = Fn9374(m, dD+832448, Dn, Do, Dp, Dq)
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
	Dt = m.G23
	Du = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[527])))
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
	Dx = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[600])))
	Dy = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[431])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[394])))
	DA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[601])))
	aG = Fn9374(m, dE+832464, Dx, Dy, Dz, DA)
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
	fw = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = fw
	ps = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ps {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = ps + 1
f2:
	DD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	DE = m.G23
	DF = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[560])))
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
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[560])))
	py = m.Env.PyObject_GetItem(m, f, DJ)
	a = m.M
	if py != 0 {
		bU = py
		goto cf
	}
	DK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[560])))
	pz = Fn9369(m, DL)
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
	DN = m.G23
	DO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[561])))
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
	DR = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[603])))
	DS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[431])))
	DT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[394])))
	DU = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[604])))
	bf = Fn9374(m, dF+832480, DR, DS, DT, DU)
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
	DX = m.G23
	DY = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[564])))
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
	D1 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[605])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[431])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[394])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[606])))
	aH = Fn9374(m, dG+832496, D1, D2, D3, D4)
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
	fx = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(aH)+64)) = fx
	pM = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < pM {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = pM + 1
gc:
	D7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D8 = m.G23
	D9 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[570])))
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
	Ec = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[607])))
	Ed = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[431])))
	Ee = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[394])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[608])))
	bg = Fn9374(m, dH+832512, Ec, Ed, Ee, Ef)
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
	Ei = m.G23
	Ej = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[609])))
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
	Em = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[610])))
	En = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[431])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[394])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[611])))
	ab = Fn9374(m, dI+832528, Em, En, Eo, Ep)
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
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[612])))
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
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[585])))
	pZ = Fn9369(m, Eu)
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
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Ew + 5058
	Ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ey = m.G23
	Ez = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[613])))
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
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[421])))
	bV = Fn9368(m, t, ED, s, f)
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
	EF = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[394])))
	EG = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[421])))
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
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[421])))
	cE = Fn9369(m, EJ)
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
	J = Fn9365(m, I)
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
	W = Fn9366(m, J)
	a = m.M
	if W == 0 {
		qP = 640
		qQ = I
		qR = J
		goto fA
	}
	et = 640
	fB = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[422])))
	EK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[431])))
	EL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[614])))
	G = Fn9367(m, W, J, ql, ql, EK, EL)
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
	EN = m.Env.PyDict_SetItemString(m, G, EM+79663, I)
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
	EO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[615])))
	EP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[431])))
	EQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[394])))
	ER = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[616])))
	bh = Fn9374(m, dJ+832544, EO, EP, EQ, ER)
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
	EU = m.G23
	EV = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[588])))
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
	EY = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[617])))
	EZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[431])))
	E0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[394])))
	E1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[618])))
	bi = Fn9374(m, dK+832560, EY, EZ, E0, E1)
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
	E4 = m.G23
	E5 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[592])))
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
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[422])))
	bW = Fn9368(m, W, E9, J, G)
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
	Fb = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[394])))
	Fc = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[422])))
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
	Fe = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[394])))
	Ff = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[619])))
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
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[415])))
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
	m.Env.PyErr_SetString(m, FD, FB+24376)
	a = m.M
	aI = g
	goto j
cE:
	r3 = 0
	goto cF
}
