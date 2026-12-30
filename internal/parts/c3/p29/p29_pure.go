//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p28"
	"unsafe"
)

func Fn1158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var xn, b, ld, gQ, le, xo, lf, lg, dR, xp, iY, xq, lh, li, lj, lk int32
	var ll, c, iZ, lm, ln, lo, xr, i0, xs, dS, lp, lq, xt, xu, xv, lr int32
	var aY, xw, xx, i1, i2, ls, lt, lu, lv, cF, dT, lw, lx, xy, ao, ly int32
	var lz, lA, lB, xz, xA, xB, xC, lC, lD, ba, lE, lF, lG, bb, lH, lI int32
	var xD, i3, xE, dU, lJ, lK, xF, xG, xH, lL, bz, lM, lN, lO, lP, lQ int32
	var lR, lS, xI, i4, xJ, dV, lT, lU, xK, xL, xM, lV, ap, lW, xN, i5 int32
	var xO, dW, lX, lY, xP, xQ, xR, lZ, cG, l2, xS, i6, xT, dX, l3, l4 int32
	var xU, xV, xW, l5, dY, l6, xX, i7, xY, dZ, l7, l8, xZ, x0, x1, l9 int32
	var gR, bc, ma, x2, x3, i8, i9, mb, mc, md, me, mf, cH, mg, d0, x4 int32
	var aq, mh, mi, mj, mk, ml, mm, mn, x5, x6, x7, x8, mo, mp, ad, mq int32
	var mr, ms, ja, mt, x9, mu, ya, jb, yb, d1, mv, mw, yc, yd, ye, mx int32
	var aZ, yf, yg, jc, jd, my, mz, mA, mB, mC, d2, cI, mD, yh, d, mE int32
	var mF, mG, mH, yi, mI, yj, yk, bd, yl, ym, je, jf, mJ, mK, mL, mM int32
	var mN, d3, jg, mO, yn, e, mP, mQ, mR, mS, d4, cJ, ar, mT, mU, yo int32
	var yp, yq, yr, mV, mW, a0, mX, mY, mZ, m0, jh, m1, ys, m2, yt, yu int32
	var d5, m3, m4, ji, cK, yv, m5, m6, yw, yx, yy, gS, jj, m7, m8, m9 int32
	var yz, yA, be, yB, yC, jk, jl, na, nb, nc, nd, ne, d6, jm, nf, as int32
	var ng, nh, gT, yD, yE, yF, yG, ni, nj, a1, nk, nl, nm, yH, yI, bf int32
	var nn, jn, ae, yJ, yK, no, np, nq, bg, yL, jo, gU, nr, bh, gV, d7 int32
	var ns, nt, jp, nu, nv, yM, yN, cL, nw, gW, nx, ny, yO, gX, nz, yP int32
	var yQ, yR, yS, nA, yT, nB, yU, yV, cM, cN, nC, nD, yW, yX, gY, nE int32
	var yY, yZ, y0, y1, nF, y2, nG, y3, y4, cO, nH, nI, y5, y6, gZ, nJ int32
	var y7, y8, y9, za, nK, zb, nL, zc, zd, cP, nM, nN, ze, zf, zg, nO int32
	var zh, zi, zj, nP, a2, nQ, zk, zl, zm, nR, zn, zo, zp, jq, zq, zr int32
	var zs, zt, zu, zv, g0, nS, nT, nU, nV, zw, zx, o, jr, bA, zy, zz int32
	var nW, js, af, nX, nY, nZ, n0, n1, g1, n2, n3, zA, g2, n4, zB, zC int32
	var zD, zE, n5, zF, n6, zG, zH, ag, bB, zI, zJ, g3, zK, n7, zL, n8 int32
	var zM, zN, a3, jt, zO, zP, g4, n9, zQ, oa, zR, ob, zS, zT, bC, g5 int32
	var zU, zV, ju, jv, oc, od, oe, of, cQ, og, oh, g6, zW, bD, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, cR, ow, ox, oy int32
	var oz, oA, oB, zX, zY, cS, oC, oD, oE, zZ, g7, oF, z0, z1, z2, z3 int32
	var oG, z4, oH, z5, z6, cT, d8, jw, oI, oJ, z7, z8, g8, oK, z9, Aa int32
	var Ab, Ac, oL, Ad, oM, Ae, Af, cU, oN, oO, Ag, Ah, Ai, oP, Aj, Ak int32
	var Al, oQ, bi, oR, Am, An, Ao, jx, Ap, Aq, Ar, As, At, Au, g9, oS int32
	var oT, oU, oV, Av, Aw, v, jy, bE, Ax, Ay, oW, a4, jz, oX, oY, Az int32
	var ha, oZ, AA, AB, AC, AD, o0, AE, o1, AF, AG, a5, bF, AH, AI, hb int32
	var AJ, o2, AK, o3, AL, AM, bG, o4, AN, AO, jA, jB, o5, o6, o7, o8 int32
	var o9, hc, pa, cV, AP, bH, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, pm, d9, pn, po, pp, pq, pr, jC, AQ, AR, cW, ps, pt, pu, AS int32
	var hd, pv, AT, AU, AV, AW, pw, AX, px, AY, AZ, cX, ea, jD, py, pz int32
	var A0, A1, he, pA, A2, A3, A4, A5, pB, A6, pC, A7, A8, cY, pD, pE int32
	var A9, Ba, Bb, pF, Bc, Bd, Be, pG, at, pH, jE, Bf, Bg, Bh, jF, Bi int32
	var Bj, Bk, Bl, Bm, Bn, hf, pI, pJ, pK, pL, Bo, Bp, s, jG, bI, Bq int32
	var Br, pM, pN, au, hg, pO, pP, Bs, Bt, hh, Bu, pQ, Bv, pR, Bw, Bx int32
	var a6, jH, By, Bz, hi, jI, BA, pS, BB, pT, BC, BD, bJ, eb, BE, BF int32
	var jJ, jK, pU, pV, pW, pX, hj, pY, pZ, cZ, BG, bK, p0, p1, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, qb, ec, qc, qd, qe, qf, qg, qh, jL int32
	var BH, BI, c0, BJ, BK, ed, BL, BM, hk, BN, BO, hl, BP, BQ, jM, qi int32
	var qj, j, ee, ef, c1, qk, p, eg, BR, c2, ql, bL, BS, c3, qm, bM int32
	var BT, c4, qn, bN, BU, t, qo, bO, BV, a7, jN, ah, BW, BX, qp, qq int32
	var qr, BY, jO, hm, qs, bj, qt, qu, qv, qw, qx, qy, qz, BZ, B0, c5 int32
	var qA, qB, qC, B1, B2, ai, qD, jP, c6, qE, bP, B3, B4, qF, jQ, jR int32
	var hn, qG, qH, bk, qI, qJ, qK, qL, qM, qN, jS, qO, qP, jT, jU, qQ int32
	var qR, qS, qT, eh, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, B5 int32
	var B6, B7, B8, ho, hp, hq, hr, hs, ht, ei, q5, q6, q7, hu, jV, q8 int32
	var q9, ra, rb, rc, rd, re, rf, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, bQ, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, B9, Ca, Cb, Cc, rC, hO, ej, bR, bS, bT, bU, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, h, i, hP, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, hQ, jW, jX, jY, jZ, j0, j1, j2, j3, ek, bl, bm int32
	var hR, f, g, Cd, hS, Ce, Cf, c7, el, Cg, Ch, Ci, j4, hT, rY, rZ int32
	var av, r0, Cj, Ck, Cl, j5, r1, hU, Cm, Cn, Co, j6, Cp, bn, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, r2, Cq, r3, r4, r5, r6, r7, Cr, kf, r8 int32
	var Cs, Ct, c8, Cu, r9, Cv, sa, Cw, Cx, a8, sb, sc, Cy, Cz, CA, CB int32
	var kg, sd, CC, CD, CE, CF, em, CG, CH, CI, CJ, CK, en, eo, CL, se int32
	var CM, sf, kh, bV, sg, CN, sh, CO, ki, kj, si, sj, aw, sk, CP, CQ int32
	var CR, hV, CS, CT, CU, kk, sl, sm, sn, so, sp, sq, sr, CV, bo, hW int32
	var hX, hY, hZ, h0, h1, h2, ss, CW, st, su, sv, sw, sx, CX, kl, sy int32
	var CY, CZ, w, C0, sz, C1, sA, C2, bp, sB, C3, C4, C5, c9, sC, C6 int32
	var sD, sE, sF, sG, C7, aj, sH, sI, C8, C9, Da, Db, km, kn, sJ, Dc int32
	var Dd, De, Df, ep, Dg, Dh, Di, Dj, Dk, eq, er, Dl, sK, Dm, sL, ko int32
	var Dn, Do, Dp, h3, Dq, sM, Dr, sN, kp, bW, sO, Ds, sP, sQ, Dt, sR int32
	var sS, Du, kq, sT, Dv, Dw, x, Dx, sU, Dy, sV, Dz, bq, sW, DA, DB int32
	var DC, da, sX, DD, sY, sZ, s0, s1, DE, ak, s2, s3, DF, DG, DH, DI int32
	var kr, ks, s4, DJ, DK, DL, DM, es, DN, DO, DP, DQ, DR, et, eu, DS int32
	var s5, DT, s6, kt, DU, DV, DW, h4, DX, s7, DY, s8, ku, br, s9, DZ int32
	var D0, D1, db, ta, D2, tb, tc, td, te, tf, tg, th, C, ti, D3, D4 int32
	var D5, tj, bX, D6, D7, D8, dc, D9, Ea, h5, Eb, dd, tk, Ec, Ed, Ee int32
	var ev, tl, tm, tn, to, tp, Ef, Eg, Eh, h6, tq, Ei, Ej, Ek, kv, El int32
	var D, Em, tr, En, Eo, ts, Ep, tt, tu, tv, tw, tx, ty, tz, Eq, kw int32
	var tA, Er, Es, bs, Et, tB, Eu, tC, Ev, bY, tD, Ew, tE, tF, Ex, tG int32
	var tH, Ey, Ez, EA, h7, tI, tJ, al, bt, tK, EB, EC, ED, de, tL, EE int32
	var bZ, tM, tN, tO, tP, EF, EG, EH, h8, tQ, tR, tS, am, EI, EJ, EK int32
	var df, EL, dg, tT, tU, EM, b0, tV, tW, EN, EO, EP, dh, EQ, h9, b1 int32
	var tX, tY, ER, tZ, ES, t0, di, dj, dk, ET, y, z, k, t1, kx, EU int32
	var EV, t2, t3, ia, ib, n, q, l, EW, EX, t4, EY, EZ, E0, dl, E1 int32
	var E2, E3, ic, t5, t6, t7, t8, A, dm, Q, t9, ua, ub, E4, E5, uc int32
	var ud, ue, id, uf, ug, uh, ky, E6, ui, kz, E7, ie, kA, ig, ih, uj int32
	var u, ii, ew, uk, ax, bu, ay, E8, E9, ul, Fa, kB, um, kC, un, uo int32
	var kD, kE, up, uq, Fb, Fc, Fd, ur, us, ut, Fe, Ff, Fg, an, Fh, Fi int32
	var b2, uu, bv, Fj, uv, Fk, Fl, Fm, uw, Fn, Fo, ex, ux, uy, uz, uA int32
	var Fp, Fq, kF, kG, uB, uC, uD, uE, uF, kH, ey, uG, ez, uH, uI, uJ int32
	var uK, uL, uM, dn, Fr, Fs, uN, do, uO, uP, kI, r, uQ, Ft, Fu, uR int32
	var uS, ij, uT, Fv, uU, kJ, uV, uW, eA, Fw, Fx, Fy, Fz, kK, uX, uY int32
	var FA, FB, FC, ik, uZ, kL, u0, kM, u1, u2, eB, eC, u3, u4, R, u5 int32
	var u6, FD, kN, b3, eD, u7, FE, FF, u8, u9, va, vb, vc, a9, bw, vd int32
	var ve, vf, vg, FG, FH, il, vh, vi, vj, FI, vk, vl, FJ, FK, FL, vm int32
	var vn, vo, im, vp, vq, vr, vs, vt, vu, vv, vw, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, kO, kP, vx, FM, eM, eN, eO, eP, eQ, eR, eS, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, kQ, kR, kS, kT, kU, kV, in, b4, b5 int32
	var b6, b7, b8, kW, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS int32
	var vT, vU, vV, io, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7 int32
	var v8, v9, wa, wb, wc, wd, we, kX, kY, eT, b9, ca, cb, cc, wf, wg int32
	var wh, wi, wj, wk, wl, wm, wn, wo, kZ, wp, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, k0, wG, wH, wI, wJ, wK int32
	var wL, wM, k1, ip, eU, iq, ir, is, it, iu, iv, bx, iw, ix, iy, iz int32
	var iA, iB, iC, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, wN, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, wO, S, B, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, E, wP, wQ, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, lc, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, wR, wS, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, wT, wU, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, wV, wW, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, wX int32
	var wY, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, wZ, w0, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, w1, w2, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, w3, w4, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, cC, cD, cE, dO, F, G, H int32
	var I, J, K, L, N, O, P, w5, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int32
	var dP, dQ, by, xk, xl int32
	var xm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, yy, yR, y0, y9, zj, zD, z2, Ab, Al, AC, AV, A4, Be, B8, Cc
	_, _, _, _ = E0, Fz, FC, FL
	xn = m.G0
	b = xn - 336
	m.G0 = b
	ld = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[0])))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[1])))
	if le < 1 {
		goto as
	}
	xo = *(*int32)(unsafe.Add(a, uint32(gQ)+16))
	if xo != 16 {
		goto as
	}
	lf = m.G1
	lg = le + -1
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1]))) = lg
	dR = *(*int32)(unsafe.Add(a, uint32(lf+866948+lg<<2)+2356))
	xm = 0
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = xm
	*(*int64)(unsafe.Add(a, uint32(dR))) = xm
	xp = m.Env.PyObject_Init(m, dR, gQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, dR)
	a = m.M
	c = dR
de:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iZ
	lm = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < lm {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = lm + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ln {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ln + 1
dg:
	lo = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[2])))
	i0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[3])))
	xs = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, xr, i0, xs)
	a = m.M
	if dS == 0 {
		goto dh
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lp {
		aY = dS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lp + 1
	aY = dS
at:
	xw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	xx = m.G28
	if xw == xx {
		goto di
	}
	cF = 0
	dT = aY
	lw = b + 308
	lx = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	xy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xy
	ao = Fn966(m, dT, lw, lx)
	a = m.M
	if cF == 0 {
		goto D
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ly {
		goto D
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lz
	if lz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
D:
	lA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lA {
		goto au
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lB
	if lB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	if ao == 0 {
		goto E
	}
	xz = m.G23
	if ao == xz {
		goto av
	}
	xA = m.G24
	if ao == xA {
		goto av
	}
	xB = m.G5
	if ao != xB {
		goto dk
	}
av:
	xC = m.G23
	lE = base.B2i32(ao == xC)
dl:
	lF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	if lE != 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lH {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = lH + 1
dm:
	lI = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[2])))
	i3 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[4])))
	xE = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, xD, i3, xE)
	a = m.M
	if dU == 0 {
		goto dn
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lJ {
		bz = dU
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lJ + 1
	bz = dU
ax:
	lM = m.Env.PyObject_IsInstance(m, bb, bz)
	a = m.M
	if lM != -1 {
		goto do
	}
	lN = 0
	nX = bz
	nY = bb
	nZ = 1043
	n0 = lN
	n1 = lN
dp:
	g1 = 0
	k3 = nX
	k4 = nY
	k5 = g1
	k6 = nZ
	k7 = n0
	k8 = g1
	k9 = n1
	la = g1
	lb = g1
ay:
	wN = 0
	cd = k3
	ce = k4
	cf = k5
	cg = k6
	ch = k7
	ci = wN
	cj = wN
	ck = k8
	cl = k9
	cm = la
	cn = lb
k:
	wO = 0
	S = cd
	B = ce
	T = cf
	U = cg
	V = ch
	W = wO
	X = wO
	Y = ci
	Z = cj
	aa = ck
	ab = cl
	ac = cm
	E = cn
d:
	wP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < wP {
		goto az
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = wQ
	if wQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eV = S
	eW = T
	eX = U
	eY = V
	eZ = E
	e0 = W
	e1 = X
	e2 = Y
	e3 = Z
	e4 = aa
	e5 = ab
	e6 = 0
	e7 = E
	e8 = ac
G:
	lc = 0
	if eW == lc {
		co = eV
		cp = lc
		cq = eX
		cr = eY
		cs = eZ
		ct = e0
		cu = e1
		cv = e2
		cw = e3
		cx = e4
		cy = e5
		cz = e6
		cA = e7
		cB = e8
		goto n
	}
	az = eV
	aA = lc
	aB = eX
	aC = eY
	aD = eZ
	aE = e0
	aF = e1
	aG = e2
	aH = e3
	aI = e4
	aJ = e5
	aK = eW
	aL = e6
	aM = e7
	aN = e8
f:
	wR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wR {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = wS
	if wS != 0 {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
	cw = aH
	cx = aI
	cy = aJ
	cz = aL
	cA = aM
	cB = aN
n:
	if co == 0 {
		fn = cp
		fo = cq
		fp = cr
		fq = cs
		fr = ct
		fs = cu
		ft = cv
		fu = cw
		fv = cx
		fw = cy
		fx = cz
		fy = cA
		fz = cB
		goto H
	}
	e9 = co
	fa = cp
	fb = cq
	fc = cr
	fd = cs
	fe = ct
	ff = cu
	fg = cv
	fh = cw
	fi = cx
	fj = cy
	fk = cz
	fl = cA
	fm = cB
aA:
	wT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wT {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wU
	if wU != 0 {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	fn = fa
	fo = fb
	fp = fc
	fq = fd
	fr = fe
	fs = ff
	ft = fg
	fu = fh
	fv = fi
	fw = fj
	fx = fk
	fy = fl
	fz = fm
H:
	if fv == 0 {
		fN = fn
		fO = b
		fP = c
		fQ = fo
		fR = fp
		fS = fq
		fT = fr
		fU = fs
		fV = ft
		fW = fu
		fX = fw
		fY = fx
		fZ = fy
		f0 = fz
		goto I
	}
	fA = fn
	fB = fo
	fC = fp
	fD = fq
	fE = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	fL = fy
	fM = fz
aB:
	wV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < wV {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = wW
	if wW != 0 {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	fN = fA
	fO = b
	fP = c
	fQ = fB
	fR = fC
	fS = fD
	fT = fE
	fU = fF
	fV = fG
	fW = fH
	fX = fJ
	fY = fK
	fZ = fL
	f0 = fM
I:
	if fW == 0 {
		gf = fN
		gg = fO
		gh = fP
		gi = fQ
		gj = fR
		gk = fS
		gl = fT
		gm = fU
		gn = fV
		gp = fX
		gq = fY
		gr = fZ
		gs = f0
		goto J
	}
	f1 = fN
	f2 = fO
	f3 = fP
	f4 = fQ
	f5 = fR
	f6 = fS
	f7 = fT
	f8 = fU
	f9 = fV
	ga = fW
	gb = fX
	gc = fY
	gd = fZ
	ge = f0
aC:
	wX = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < wX {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = wY
	if wY != 0 {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = gb
	gq = gc
	gr = gd
	gs = ge
J:
	if gn == 0 {
		gt = gf
		gu = gg
		gv = gh
		gw = gi
		gx = gj
		gy = gk
		gz = gl
		gA = gm
		gB = gp
		gC = gq
		gD = gr
		gE = gs
		goto K
	}
	dp = gf
	dq = gg
	dr = gh
	ds = gi
	dt = gj
	du = gk
	dv = gl
	dw = gm
	dx = gn
	dy = gp
	dz = gq
	dA = gr
	dB = gs
L:
	wZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < wZ {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = w0
	if w0 != 0 {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	gt = dp
	gu = dq
	gv = dr
	gw = ds
	gx = dt
	gy = du
	gz = dv
	gA = dw
	gB = dy
	gC = dz
	gD = dA
	gE = dB
K:
	if gA == 0 {
		gF = gt
		gG = gu
		gH = gv
		gI = gw
		gJ = gx
		gK = gy
		gL = gz
		gM = gB
		gN = gC
		gO = gD
		gP = gE
		goto M
	}
	dC = gt
	dD = gu
	dE = gv
	dF = gw
	dG = gx
	dH = gy
	dI = gz
	dJ = gA
	dK = gB
	dL = gC
	dM = gD
	dN = gE
N:
	w1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < w1 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = w2
	if w2 != 0 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	gF = dC
	gG = dD
	gH = dE
	gI = dF
	gJ = dG
	gK = dH
	gL = dI
	gM = dK
	gN = dL
	gO = dM
	gP = dN
M:
	if gL == 0 {
		iO = gF
		iP = gG
		iQ = gH
		iR = gI
		iS = gJ
		iT = gK
		iU = gM
		iV = gN
		iW = gO
		iX = gP
		goto O
	}
	iD = gF
	iE = gG
	iF = gH
	iG = gI
	iH = gJ
	iI = gK
	iJ = gL
	iK = gM
	iL = gN
	iM = gO
	iN = gP
dq:
	w3 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < w3 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = w4
	if w4 != 0 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	iO = iD
	iP = iE
	iQ = iF
	iR = iG
	iS = iH
	iT = iI
	iU = iK
	iV = iL
	iW = iM
	iX = iN
O:
	F = iP
	G = iQ
	H = iO
	I = iR
	J = iS
	K = iT
	L = iU
	N = iV
	O = iW
	P = iX
c:
	w5 = m.G1
	Fn956(m, w5+35630, I, w5+2608)
	a = m.M
	aO = 0
	aP = F
	aQ = G
	aR = H
	aS = J
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
l:
	if aS == 0 {
		goto P
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < w6 {
		goto P
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = w7
	if w7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	if aU == 0 {
		goto Q
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < w8 {
		goto Q
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = w9
	if w9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if aX == 0 {
		goto R
	}
	xa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xa {
		goto R
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xb
	if xb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xc {
		goto S
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xd
	if xd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aT == 0 {
		goto T
	}
	xe = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xe {
		goto T
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xf
	if xf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aV == 0 {
		goto U
	}
	xg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xg {
		goto U
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xh
	if xh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	if aR == 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < xi {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = xj
	if xj != 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	dP = aO
	dQ = aP
	by = aQ
o:
	xk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xk {
		goto aD
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xl
	if xl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aD:
	m.G0 = dQ + 336
	return dP
g:
	dO = 0
	F = b
	G = cC
	H = cD
	I = cE
	J = dO
	K = dO
	L = dO
	N = dO
	O = dO
	P = dO
	goto c
as:
	iY = 0
	xq = *(*int32)(unsafe.Add(a, uint32(gQ)+152))
	lh = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, gQ, iY)
	a = m.M
	if lh != 0 {
		c = lh
		goto de
	}
	li = 1040
	lj = m.G5
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		cC = lj
		cD = iY
		cE = li
		goto g
	}
	ll = m.G5
	*(*int32)(unsafe.Add(a, uint32(ll))) = lk + 1
	cC = ll
	cD = iY
	cE = li
	goto g
E:
	cC = c
	cD = 0
	cE = 1042
	goto g
dh:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto dr
	}
	xt = m.G17
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_GivenExceptionMatches(m, lq, xu)
	a = m.M
	if xv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	lr = Fn959(m, i0)
	a = m.M
	if lr == 0 {
		goto E
	}
	aY = lr
	goto at
di:
	i1 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ls {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = ls + 1
ds:
	lt = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < lt {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = lt + 1
dt:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lu {
		goto aE
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lv
	if lv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	cF = i2
	dT = i1
	lw = b + 304
	lx = 2
	goto dj
r:
	k2 = 0
	k3 = k2
	k4 = ix
	k5 = k2
	k6 = iy
	k7 = iz
	k8 = k2
	k9 = iA
	la = iB
	lb = iC
	goto ay
aF:
	iw = 0
	ix = bb
	iy = 1043
	iz = iw
	iA = iw
	iB = iw
	iC = iw
	goto r
aG:
	cC = c
	cD = 0
	cE = 1044
	goto g
s:
	bx = 0
	az = bx
	aA = bx
	aB = iq
	aC = bx
	aD = bx
	aE = ir
	aF = is
	aG = it
	aH = iu
	aI = iv
	aJ = bx
	aK = ap
	aL = bx
	aM = bx
	aN = bx
	goto f
aH:
	eU = 0
	iq = 1044
	ir = eU
	is = eU
	it = eU
	iu = eU
	iv = eU
	goto s
aI:
	ip = 0
	iq = 1044
	ir = ip
	is = ip
	it = ip
	iu = ip
	iv = cG
	goto s
aJ:
	k1 = 0
	iq = 1044
	ir = k1
	is = k1
	it = k1
	iu = dY
	iv = cG
	goto s
aK:
	cC = c
	cD = mn
	cE = 1047
	goto g
aL:
	wM = 0
	az = wE
	aA = wM
	aB = wF
	aC = d
	aD = k0
	aE = wG
	aF = wH
	aG = wI
	aH = wJ
	aI = wK
	aJ = f
	aK = wL
	aL = wM
	aM = k0
	aN = g
	goto f
aM:
	wE = 0
	wF = wx
	k0 = wy
	wG = wz
	wH = wA
	wI = wB
	wJ = wC
	wK = wD
	wL = ww
	goto aL
aN:
	ww = wp
	wx = wq
	wy = wr
	wz = ws
	wA = wt
	wB = wu
	wC = wv
	wD = 0
	goto aM
aO:
	kZ = 0
	wp = wl
	wq = wm
	wr = wn
	ws = kZ
	wt = wo
	wu = kZ
	wv = kZ
	goto aN
aP:
	wp = wf
	wq = wg
	wr = wh
	ws = wi
	wt = wj
	wu = 0
	wv = wk
	goto aN
h:
	F = b
	G = c
	H = b9
	I = ca
	J = d
	K = cb
	L = f
	N = 0
	O = cc
	P = g
	goto c
V:
	eT = 0
	fA = eT
	fB = 1093
	fC = d
	fD = kX
	fE = eT
	fF = eT
	fG = kY
	fH = eT
	fI = a8
	fJ = f
	fK = eT
	fL = c8
	fM = g
	goto aB
aQ:
	we = 0
	wE = we
	wF = v7
	k0 = v8
	wG = v9
	wH = wa
	wI = wb
	wJ = wc
	wK = we
	wL = wd
	goto aL
aR:
	v7 = v1
	v8 = v2
	v9 = v3
	wa = v4
	wb = v5
	wc = 0
	wd = v6
	goto aQ
aS:
	v0 = 0
	v1 = vW
	v2 = vX
	v3 = v0
	v4 = vY
	v5 = v0
	v6 = vZ
	goto aR
aT:
	io = 0
	az = io
	aA = io
	aB = vO
	aC = d
	aD = vP
	aE = vQ
	aF = vR
	aG = vS
	aH = vT
	aI = io
	aJ = f
	aK = vU
	aL = io
	aM = vV
	aN = g
	goto f
aU:
	vN = 0
	vO = vH
	vP = vI
	vQ = vJ
	vR = vN
	vS = vN
	vT = vK
	vU = vL
	vV = vM
	goto aT
i:
	kW = 0
	vO = b4
	vP = b5
	vQ = kW
	vR = b6
	vS = kW
	vT = kW
	vU = b7
	vV = b8
	goto aT
W:
	in = 0
	f1 = in
	f2 = b
	f3 = c
	f4 = kR
	f5 = d
	f6 = kS
	f7 = in
	f8 = in
	f9 = in
	ga = kT
	gb = f
	gc = kU
	gd = kV
	ge = g
	goto aC
aV:
	kR = vF
	kS = kQ
	kT = vG
	kU = sQ
	kV = kQ
	goto W
aW:
	vE = 0
	v7 = vz
	v8 = vA
	v9 = vE
	wa = vB
	wb = vE
	wc = vC
	wd = vD
	goto aQ
p:
	vy = 0
	dC = vy
	dD = b
	dE = c
	dF = eM
	dG = d
	dH = eN
	dI = vy
	dJ = eO
	dK = eP
	dL = eQ
	dM = eR
	dN = eS
	goto N
aX:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < vx {
		aO = kP
		aP = b
		aQ = c
		aR = kO
		aS = d
		aT = n
		aU = f
		aV = q
		aW = l
		aX = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = vx + 1
	FM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = FM
	aP = b
	aQ = c
	aR = kO
	aS = d
	aT = n
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
q:
	Fn924(m, eK)
	a = m.M
	Fn924(m, eL)
	a = m.M
	eV = eE
	eW = A
	eX = eF
	eY = d
	eZ = n
	e0 = eG
	e1 = eH
	e2 = eI
	e3 = 0
	e4 = eJ
	e5 = f
	e6 = q
	e7 = l
	e8 = g
	goto G
aY:
	vw = 0
	eE = vq
	eF = vr
	eG = vs
	eH = vt
	eI = vu
	eJ = vv
	eK = vw
	eL = vw
	goto q
t:
	vp = 0
	eE = u
	eF = dm
	eG = vp
	eH = r
	eI = im
	eJ = vp
	eK = ax
	eL = ay
	goto q
aZ:
	vo = 0
	eE = u
	eF = dm
	eG = vm
	eH = vn
	eI = vo
	eJ = vo
	eK = ax
	eL = ay
	goto q
a0:
	vi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < vi {
		goto a1
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = vj
	if vj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a1:
	FI = Fn1105(m)
	a = m.M
	if FI != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vh
	vk = m.G1
	if b3 != 0 {
		goto dv
	}
	vl = 21592
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vk + vl
	FJ = m.G35
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FL = m.Env.PyErr_Format(m, FK, vk+44210, b+48)
	a = m.M
du:
	vm = b3
	vn = 0
	goto aZ
dx:
	F = b
	G = c
	H = t2
	I = 1135
	J = d
	K = y
	L = f
	N = z
	O = k
	P = g
	goto c
u:
	if ib != 0 {
		goto dy
	}
	kO = 0
	goto aX
b:
	t1 = m.G23
	kx = base.B2i32(k == t1)
	if k == t1 {
		ia = kx
		goto X
	}
	EU = m.G24
	if k == EU {
		ia = kx
		goto X
	}
	EV = m.G5
	if k == EV {
		ia = kx
		goto X
	}
	t2 = 0
	t3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if t3 < t2 {
		goto dx
	}
	ia = t3
X:
	ib = ia
	n = y
	q = z
	l = k
	goto u
m:
	ET = m.G5
	m.Env.X_Py_Dealloc(m, ET)
	a = m.M
	y = di
	z = dj
	k = dk
	goto b
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sO {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = sO + 1
dz:
	Ds = m.G10
	sP = m.Env.PyObject_IsSubclass(m, bW, Ds)
	a = m.M
	sQ = 0
	Dt = m.G5
	if sP != -1 {
		goto dA
	}
	vF = 1105
	vG = bW
	kQ = Dt
	goto aV
dB:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = kk
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hV
	ss = m.Env.PyObject_IsSubclass(m, aw, bo)
	a = m.M
	CW = m.G5
	if ss != -1 {
		goto dC
	}
	st = 0
	wf = aw
	wg = 1096
	wh = CW
	wi = st
	wj = st
	wk = bo
	goto aP
v:
	k3 = 0
	k4 = hW
	k5 = hX
	k6 = hY
	k7 = d
	k8 = hZ
	k9 = h0
	la = h1
	lb = h2
	goto ay
dD:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = j6
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = hU
	r2 = m.Env.PyObject_IsSubclass(m, av, bn)
	a = m.M
	Cq = m.G5
	if r2 != -1 {
		goto dE
	}
	r3 = 0
	sl = av
	sm = 1090
	sn = Cq
	so = r3
	sp = r3
	sq = bn
dF:
	sr = 0
	ww = sl
	wx = sm
	wy = sn
	wz = so
	wA = sp
	wB = sr
	wC = sr
	wD = sq
	goto aM
Y:
	ke = 0
	cd = ke
	ce = j7
	cf = j8
	cg = j9
	ch = d
	ci = ke
	cj = ka
	ck = ke
	cl = kb
	cm = kc
	cn = kd
	goto k
a3:
	Cd = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(Cd)))
	if 1073741823 < hS {
		goto a4
	}
	Ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ce))) = hS + 1
	if hS == 1073741823 {
		goto a4
	}
	Cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cf))) = hS + 2
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	el = *(*int32)(unsafe.Add(a, uint32(c7)))
	if el < 1073741824 {
		goto dG
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+84))
	hT = Ch
Z:
	rY = 0
	rZ = m.G5
	if -1 < hT {
		ib = rY
		n = rZ
		q = rY
		l = rZ
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = r0 + 1
dH:
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[5])))
	Cl = m.G5
	j5 = 0
	r1 = 1090
	hU = Fn944(m, Ck)
	a = m.M
	if hU == j5 {
		wl = av
		wm = r1
		wn = Cl
		wo = j5
		goto aO
	}
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[6])))
	Co = m.G5
	j6 = Fn944(m, Cn)
	a = m.M
	if j6 != 0 {
		goto dI
	}
	wf = av
	wg = r1
	wh = Co
	wi = 0
	wj = j5
	wk = hU
	goto aP
e:
	hR = 0
	aO = bl
	aP = b
	aQ = c
	aR = bm
	aS = d
	aT = hR
	aU = e
	aV = hR
	aW = hR
	aX = hR
	goto l
aa:
	ek = 0
	az = jW
	aA = ek
	aB = jX
	aC = d
	aD = ek
	aE = jY
	aF = jZ
	aG = j0
	aH = j1
	aI = j2
	aJ = e
	aK = j3
	aL = ek
	aM = ek
	aN = ek
	goto f
a5:
	hQ = 0
	jW = hQ
	jX = rU
	jY = rV
	jZ = rW
	j0 = hQ
	j1 = hQ
	j2 = hQ
	j3 = rX
	goto aa
a6:
	rU = rR
	rV = rS
	rW = 0
	rX = rT
	goto a5
a7:
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
	bl = rO
	bm = rP
	goto e
a:
	hP = 0
	F = b
	G = c
	H = h
	I = i
	J = d
	K = hP
	L = e
	N = hP
	O = hP
	P = hP
	goto c
a8:
	rN = 0
	e9 = rD
	fa = rE
	fb = rF
	fc = d
	fd = rG
	fe = rN
	ff = rN
	fg = rH
	fh = rI
	fi = rJ
	fj = e
	fk = rK
	fl = rL
	fm = rM
	goto aA
j:
	bU = 0
	rD = bR
	rE = bU
	rF = bS
	rG = bU
	rH = bU
	rI = bU
	rJ = bU
	rK = bU
	rL = bU
	rM = bT
	goto a8
w:
	ej = 0
	dC = ej
	dD = b
	dE = c
	dF = 1064
	dG = d
	dH = ej
	dI = ej
	dJ = a2
	dK = e
	dL = ej
	dM = ej
	dN = hO
	goto N
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	B9 = m.G1
	Ca = m.G18
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, B9+55644, b+80)
	a = m.M
	rC = 0
	cd = hG
	ce = hI
	cf = rC
	cg = hJ
	ch = d
	ci = hK
	cj = hL
	ck = hM
	cl = e
	cm = hN
	cn = rC
	goto k
a9:
	hG = rv
	hH = rw
	hI = rx
	hJ = ry
	hK = 0
	hL = rz
	hM = rA
	hN = rB
	goto x
ba:
	ru = 0
	hG = ro
	hH = rp
	hI = rq
	hJ = rr
	hK = rs
	hL = ru
	hM = ru
	hN = rt
	goto x
bb:
	rn = 0
	cd = rg
	ce = rh
	cf = ri
	cg = rj
	ch = d
	ci = rk
	cj = rn
	ck = rn
	cl = e
	cm = rl
	cn = rm
	goto k
ab:
	bQ = 0
	if hw == bQ {
		eV = hv
		eW = hx
		eX = hy
		eY = hz
		eZ = bQ
		e0 = hA
		e1 = hB
		e2 = hC
		e3 = hD
		e4 = hE
		e5 = hF
		e6 = bQ
		e7 = bQ
		e8 = bQ
		goto G
	}
	S = hv
	B = hw
	T = hx
	U = hy
	V = hz
	W = hA
	X = hB
	Y = hC
	Z = hD
	aa = hE
	ab = hF
	ac = bQ
	E = bQ
	goto d
dk:
	lC = 0
	lD = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if lC <= lD {
		lE = lD
		goto dl
	}
	ba = 0
	hv = ba
	hw = ao
	hx = ba
	hy = 1042
	hz = ba
	hA = lC
	hB = ba
	hC = ba
	hD = ba
	hE = ba
	hF = ba
	goto ab
bc:
	hv = q8
	hw = q9
	hx = 0
	hy = ra
	hz = d
	hA = rb
	hB = rc
	hC = rd
	hD = re
	hE = rf
	hF = e
	goto ab
bd:
	h = 0
	i = 1072
	goto a
ac:
	rU = 1073
	rV = 0
	rW = jV
	rX = bi
	goto a5
be:
	hu = 0
	iD = q5
	iE = b
	iF = c
	iG = q6
	iH = d
	iI = hu
	iJ = q7
	iK = e
	iL = hu
	iM = hu
	iN = hu
	goto dq
y:
	ei = 0
	fA = ei
	fB = ho
	fC = d
	fD = ei
	fE = hp
	fF = hq
	fG = hr
	fH = hs
	fI = ht
	fJ = e
	fK = ei
	fL = ei
	fM = ei
	goto aB
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qZ
	B5 = m.G1
	B6 = m.G18
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = m.Env.PyErr_Format(m, B7, B5+55644, b+144)
	a = m.M
	ho = q0
	hp = q1
	hq = 0
	hr = q2
	hs = q3
	ht = q4
	goto y
bg:
	qZ = qU
	q0 = qV
	q1 = qW
	q2 = qX
	q3 = 0
	q4 = qY
	goto bf
bh:
	h = 0
	i = 1076
	goto a
bi:
	eh = 0
	dp = eh
	dq = b
	dr = c
	ds = qQ
	dt = d
	du = eh
	dv = qR
	dw = qS
	dx = qT
	dy = e
	dz = eh
	dA = eh
	dB = eh
	goto L
bj:
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[7])))
	c0 = Fn944(m, BI)
	a = m.M
	if c0 != 0 {
		goto dJ
	}
	h = 0
	i = 1080
	goto a
ad:
	bl = jL
	bm = 0
	goto e
bk:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[8])))
	cS = Fn944(m, zY)
	a = m.M
	if cS == 0 {
		goto bd
	}
	oC = m.Env.PyObject_IsSubclass(m, d, cS)
	a = m.M
	if oC != -1 {
		goto dK
	}
	rR = 1072
	rS = 0
	rT = cS
	goto a6
dL:
	n2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n2 {
		goto bl
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n3
	if n3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bl:
	zA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(zA)+8))
	if g2 != 0 {
		goto dM
	}
	n4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n4 + 36062
	zB = m.G18
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = m.Env.PyErr_Format(m, zC, n4+55644, b+288)
	a = m.M
dN:
	bB = 0
	rD = o
	rE = bB
	rF = 1067
	rG = bB
	rH = af
	rI = bB
	rJ = bB
	rK = bB
	rL = bB
	rM = bB
	goto a8
dO:
	mu = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[2])))
	jb = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[9])))
	yb = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, ya, jb, yb)
	a = m.M
	if d1 == 0 {
		goto dP
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mv {
		aZ = d1
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = mv + 1
	aZ = d1
bm:
	yf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yg = m.G28
	if yf == yg {
		goto dQ
	}
	mC = b + 308
	d2 = aZ
	cI = 0
	mD = -2147483647
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cI
	yh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yh
	d = Fn966(m, d2, mC, mD)
	a = m.M
	if cI == 0 {
		goto ae
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mE {
		goto ae
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mF
	if mF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ae:
	mG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mG {
		goto bn
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mH
	if mH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bn:
	if d != 0 {
		goto dS
	}
	cC = c
	cD = 0
	cE = 1047
	goto g
F:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < mt {
		dP = ja
		dQ = b
		by = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = mt + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = x9
	dQ = b
	by = c
	goto o
dn:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK == 0 {
		goto dT
	}
	xF = m.G17
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, lK, xG)
	a = m.M
	if xH == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	lL = Fn959(m, i3)
	a = m.M
	if lL == 0 {
		goto aF
	}
	bz = lL
	goto ax
do:
	lO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lO {
		goto bo
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lP
	if lP != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	lQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lQ {
		goto bp
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lR
	if lR != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	if lM != 0 {
		goto F
	}
	lS = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	i4 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[10])))
	xJ = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, xI, i4, xJ)
	a = m.M
	if dV == 0 {
		goto dU
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lT {
		ap = dV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = lT + 1
	ap = dV
bq:
	lW = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[2])))
	i5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[11])))
	xO = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, xN, i5, xO)
	a = m.M
	if dW == 0 {
		goto dV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lX {
		cG = dW
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = lX + 1
	cG = dW
br:
	l2 = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12])))
	xT = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, xS, i6, xT)
	a = m.M
	if dX == 0 {
		goto dW
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l3 {
		dY = dX
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = l3 + 1
	dY = dX
bs:
	l6 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[2])))
	i7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[13])))
	xY = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, xX, i7, xY)
	a = m.M
	if dZ == 0 {
		goto dX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < l7 {
		gR = dZ
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l7 + 1
	gR = dZ
bt:
	bc = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bc != 0 {
		goto dY
	}
	ma = 0
	iq = 1044
	ir = ma
	is = ma
	it = gR
	iu = dY
	iv = cG
	goto s
dU:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto dZ
	}
	xK = m.G17
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, lU, xL)
	a = m.M
	if xM == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	lV = Fn959(m, i4)
	a = m.M
	if lV == 0 {
		goto aG
	}
	ap = lV
	goto bq
dV:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto d0
	}
	xP = m.G17
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_GivenExceptionMatches(m, lY, xQ)
	a = m.M
	if xR == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lZ = Fn959(m, i5)
	a = m.M
	if lZ == 0 {
		goto aH
	}
	cG = lZ
	goto br
dW:
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto d1
	}
	xU = m.G17
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	xW = m.Env.PyErr_GivenExceptionMatches(m, l4, xV)
	a = m.M
	if xW == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	l5 = Fn959(m, i6)
	a = m.M
	if l5 == 0 {
		goto aI
	}
	dY = l5
	goto bs
dX:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto d2
	}
	xZ = m.G17
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_GivenExceptionMatches(m, l8, x0)
	a = m.M
	if x1 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	l9 = Fn959(m, i7)
	a = m.M
	if l9 == 0 {
		goto aJ
	}
	gR = l9
	goto bt
dY:
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	x2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x3 = m.G28
	if x2 == x3 {
		goto d3
	}
	mf = b + 308
	cH = 0
	mg = -2147483646
	d0 = ap
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bc
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x4
	aq = Fn966(m, d0, mf, mg)
	a = m.M
	if cH == 0 {
		goto af
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mh {
		goto af
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mi
	if mi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
af:
	mj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mj {
		goto bu
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mk
	if mk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bu:
	ml = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bv:
	mn = 0
	if aq != 0 {
		goto d5
	}
	cC = c
	cD = mn
	cE = 1044
	goto g
d3:
	i8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	mb = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < mb {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = mb + 1
d6:
	mc = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < mc {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = mc + 1
d7:
	md = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < md {
		goto bw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = me
	if me != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	mf = b + 304
	cH = i9
	mg = 3
	d0 = i8
	goto d4
d5:
	x5 = m.G23
	if aq == x5 {
		goto bx
	}
	x6 = m.G24
	if aq == x6 {
		goto bx
	}
	x7 = m.G5
	if aq != x7 {
		goto d8
	}
bx:
	x8 = m.G23
	mq = base.B2i32(aq == x8)
d9:
	mr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
by:
	if mq == 0 {
		goto dO
	}
	goto F
d8:
	mo = 0
	mp = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if mo <= mp {
		mq = mp
		goto d9
	}
	ad = 0
	co = aq
	cp = ad
	cq = 1044
	cr = ad
	cs = ad
	ct = mo
	cu = ad
	cv = ad
	cw = ad
	cx = ad
	cy = ad
	cz = ad
	cA = ad
	cB = ad
	goto n
dP:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto ea
	}
	yc = m.G17
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, mw, yd)
	a = m.M
	if ye == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	mx = Fn959(m, jb)
	a = m.M
	if mx == 0 {
		goto aK
	}
	aZ = mx
	goto bm
dQ:
	jc = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	my = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < my {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = my + 1
eb:
	mz = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < mz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = mz + 1
ec:
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mA {
		goto bz
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mB
	if mB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	mC = b + 304
	d2 = jc
	cI = jd
	mD = 2
	goto dR
dS:
	yi = m.G5
	if d == yi {
		mI = 0
		f = mI
		g = mI
		goto a3
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[14])))
	bd = Fn944(m, yk)
	a = m.M
	if bd != 0 {
		goto ed
	}
	mS = 0
ee:
	d4 = 0
	F = b
	G = c
	H = mS
	I = 1049
	J = d
	K = d4
	L = d4
	N = d4
	O = d4
	P = d4
	goto c
ef:
	cJ = Fn1159(m, e)
	a = m.M
	if cJ != 0 {
		goto eg
	}
	h = mR
	i = 1050
	goto a
ed:
	yl = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ym = m.G28
	if yl == ym {
		goto eh
	}
	mN = b + 308
	d3 = bd
	jg = 0
	mO = -2147483647
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jg
	yn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yn
	e = Fn966(m, d3, mN, mO)
	a = m.M
	Fn924(m, jg)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mP {
		goto bA
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = mQ
	if mQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bA:
	mR = 0
	if e != 0 {
		goto ef
	}
	mS = mR
	goto ee
eh:
	je = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < mJ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = mJ + 1
ej:
	mK = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < mK {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = mK + 1
ek:
	mL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mL {
		goto bB
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mM
	if mM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bB:
	mN = b + 304
	d3 = je
	jg = jf
	mO = 2
	goto ei
eg:
	ar = Fn1160(m, cJ)
	a = m.M
	if ar == 0 {
		bR = cJ
		bS = 1050
		bT = 0
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mT {
		goto bC
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mU
	if mU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bC:
	yo = m.G23
	if ar == yo {
		goto bD
	}
	yp = m.G24
	if ar == yp {
		goto bD
	}
	yq = m.G5
	if ar != yq {
		goto el
	}
bD:
	yr = m.G23
	mX = base.B2i32(ar == yr)
em:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bE:
	if mX == 0 {
		goto en
	}
	m0 = 0
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < m1 {
		bl = jh
		bm = m0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = m1 + 1
	ys = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = ys
	bm = m0
	goto e
el:
	mV = 0
	mW = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if mV <= mW {
		mX = mW
		goto em
	}
	a0 = 0
	eV = a0
	eW = ar
	eX = 1050
	eY = d
	eZ = a0
	e0 = a0
	e1 = a0
	e2 = a0
	e3 = a0
	e4 = a0
	e5 = e
	e6 = a0
	e7 = a0
	e8 = mV
	goto G
en:
	m2 = 0
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[15])))
	d5 = Fn944(m, yu)
	a = m.M
	if d5 == 0 {
		h = m2
		i = 1054
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < m3 {
		goto bF
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = m4
	if m4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bF:
	if d != d5 {
		goto eo
	}
	ji = 0
	cK = Fn1091(m, e, ji, ji)
	a = m.M
	if cK != 0 {
		goto ep
	}
	h = ji
	i = 1055
	goto a
eo:
	m9 = 1056
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[16])))
	be = Fn944(m, yA)
	a = m.M
	if be == 0 {
		h = m2
		i = m9
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	yC = m.G28
	if yB == yC {
		goto eq
	}
	ne = b + 308
	d6 = be
	jm = 0
	nf = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jm
	as = Fn966(m, d6, ne, nf)
	a = m.M
	Fn924(m, jm)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ng {
		goto bG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nh
	if nh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bG:
	gT = 0
	if as == gT {
		h = gT
		i = m9
		goto a
	}
	yD = m.G23
	if as == yD {
		goto bH
	}
	yE = m.G24
	if as == yE {
		goto bH
	}
	yF = m.G5
	if as != yF {
		goto es
	}
bH:
	yG = m.G23
	nk = base.B2i32(as == yG)
et:
	nl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nl {
		goto bI
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nm
	if nm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	if nk == 0 {
		goto eu
	}
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[17])))
	bf = Fn944(m, yI)
	a = m.M
	if bf != 0 {
		goto ev
	}
	h = gT
	i = 1057
	goto a
ep:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(yv)+12))
	if m5 != 0 {
		goto ew
	}
	m6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m6 + 35681
	yw = m.G18
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, m6+55644, b+64)
	a = m.M
ex:
	rR = 1055
	rS = 0
	rT = cK
	goto a6
ey:
	jj = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m7 {
		bl = gS
		bm = jj
		goto e
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m8
	if m8 != 0 {
		bl = gS
		bm = jj
		goto e
	}
	rO = gS
	rP = jj
	rQ = cK
	goto a7
ew:
	gS = Fn1158(m, m5, cK)
	a = m.M
	if gS != 0 {
		goto ey
	}
	goto ex
eq:
	jk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	na = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < na {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = na + 1
ez:
	nb = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < nb {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = nb + 1
eA:
	nc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nc {
		goto bJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nd
	if nd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bJ:
	ne = b + 304
	d6 = jk
	jm = jl
	nf = 2
	goto er
es:
	ni = 0
	nj = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if ni <= nj {
		nk = nj
		goto et
	}
	a1 = 0
	co = as
	cp = a1
	cq = 1056
	cr = d
	cs = a1
	ct = ni
	cu = a1
	cv = a1
	cw = a1
	cx = a1
	cy = e
	cz = a1
	cA = a1
	cB = a1
	goto n
eu:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[18])))
	cL = Fn944(m, yN)
	a = m.M
	if cL != 0 {
		goto eB
	}
	h = gT
	i = 1059
	goto a
ev:
	nn = 1057
	jn = 0
	ae = Fn1161(m, c, e)
	a = m.M
	if ae == jn {
		bR = bf
		bS = nn
		bT = jn
		goto j
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	yK = m.G29
	if yJ != yK {
		goto eC
	}
	no = *(*int32)(unsafe.Add(a, uint32(ae)))
	if no <= 1073741823 {
		goto eD
	}
	bh = ae
ag:
	gV = Fn946(m, bf, bh)
	a = m.M
	if gV != 0 {
		goto eE
	}
	d7 = 0
	jW = bf
	jX = 1057
	jY = d7
	jZ = d7
	j0 = d7
	j1 = d7
	j2 = d7
	j3 = bh
	goto aa
bK:
	if 1073741823 < jo {
		bh = gU
		goto ag
	}
	nr = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nr
	if nr != 0 {
		bh = gU
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bh = gU
	goto ag
eC:
	nq = m.Env.PySequence_Tuple(m, ae)
	a = m.M
	if nq != 0 {
		goto eF
	}
	bg = 0
	e9 = bf
	fa = bg
	fb = nn
	fc = d
	fd = bg
	fe = bg
	ff = ae
	fg = bg
	fh = bg
	fi = bg
	fj = e
	fk = bg
	fl = bg
	fm = jn
	goto aA
eD:
	np = no + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = np
	jo = np
	gU = ae
	goto bK
eF:
	yL = *(*int32)(unsafe.Add(a, uint32(ae)))
	jo = yL
	gU = nq
	goto bK
eE:
	ns = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ns {
		goto bL
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nt
	if nt != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	jp = 0
	nu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nu {
		bl = gV
		bm = jp
		goto e
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nv
	if nv != 0 {
		bl = gV
		bm = jp
		goto e
	}
	rO = gV
	rP = jp
	rQ = bh
	goto a7
eB:
	nw = m.Env.PyObject_IsSubclass(m, d, cL)
	a = m.M
	if nw == -1 {
		gW = 0
		eM = 1059
		eN = gW
		eO = cL
		eP = e
		eQ = gW
		eR = gW
		eS = gW
		goto p
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nx {
		goto bM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ny
	if ny != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bM:
	if nw == 0 {
		goto bk
	}
	yO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(yO)+8))
	if gX == 0 {
		nz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = nz + 36062
		yP = m.G18
		yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
		yR = m.Env.PyErr_Format(m, yQ, nz+55644, b+224)
		a = m.M
		h = 0
		i = 1060
		goto a
	}
	yS = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[19])))
	yT = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(yT)+72))
	if nB == 0 {
		goto eG
	}
	yU = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, gX, nA)
	a = m.M
	cM = yU
eH:
	cN = 0
	if cM != 0 {
		goto eI
	}
	h = cN
	i = 1060
	goto a
eG:
	yV = m.Env.PyObject_GetAttr(m, gX, nA)
	a = m.M
	cM = yV
	goto eH
eI:
	nC = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nC {
		goto bN
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nD
	if nD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bN:
	yW = m.G5
	if cM != yW {
		goto ah
	}
	yX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(yX)+8))
	if gY != 0 {
		goto eJ
	}
	nE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nE + 36062
	yY = m.G18
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, nE+55644, b+240)
	a = m.M
	h = cN
	i = 1061
	goto a
ah:
	zf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+16))
	if zg != 0 {
		goto eK
	}
	nO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = nO + 12657
	zh = m.G18
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = m.Env.PyErr_Format(m, zi, nO+55644, b+272)
	a = m.M
	h = cN
	i = 1064
	goto a
eJ:
	y1 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[20])))
	y2 = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if nG == 0 {
		goto eL
	}
	y3 = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, gY, nF)
	a = m.M
	cO = y3
eM:
	if cO != 0 {
		goto eN
	}
	h = cN
	i = 1061
	goto a
eL:
	y4 = m.Env.PyObject_GetAttr(m, gY, nF)
	a = m.M
	cO = y4
	goto eM
eN:
	nH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nH {
		goto bO
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nI
	if nI != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bO:
	y5 = m.G5
	if cO != y5 {
		goto ah
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(y6)+8))
	if gZ == 0 {
		nJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = nJ + 36062
		y7 = m.G18
		y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
		y9 = m.Env.PyErr_Format(m, y8, nJ+55644, b+256)
		a = m.M
		h = cN
		i = 1062
		goto a
	}
	za = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[21])))
	zb = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if nL == 0 {
		goto eO
	}
	zc = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, gZ, nK)
	a = m.M
	cP = zc
eP:
	if cP != 0 {
		goto eQ
	}
	h = cN
	i = 1062
	goto a
eO:
	zd = m.Env.PyObject_GetAttr(m, gZ, nK)
	a = m.M
	cP = zd
	goto eP
eQ:
	nM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nM {
		goto bP
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nN
	if nN != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bP:
	ze = m.G5
	if cP == ze {
		goto bk
	}
	goto ah
eK:
	nP = 0
	a2 = m.Env.PySet_New(m, nP)
	a = m.M
	if a2 == 0 {
		h = nP
		i = 1064
		goto a
	}
	nQ = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[19])))
	zm = m.Env.PySet_Add(m, a2, zl)
	a = m.M
	if zm < nQ {
		hO = nQ
		goto w
	}
	nR = 0
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[20])))
	zp = m.Env.PySet_Add(m, a2, zo)
	a = m.M
	if zp < nR {
		hO = nR
		goto w
	}
	jq = 0
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[21])))
	zs = m.Env.PySet_Add(m, a2, zr)
	a = m.M
	if zs < jq {
		hO = jq
		goto w
	}
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+16))
	g0 = Fn1104(m, zt+867140, zv, a2)
	a = m.M
	if g0 == 0 {
		hO = jq
		goto w
	}
	nS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nS {
		goto bQ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nT
	if nT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bQ:
	nU = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nU {
		goto bR
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = nV
	if nV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bR:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[22])))
	o = Fn944(m, zx)
	a = m.M
	if o == 0 {
		h = 0
		i = 1065
		goto a
	}
	jr = 0
	bA = Fn1091(m, e, jr, jr)
	a = m.M
	if bA == 0 {
		bR = o
		bS = 1066
		bT = jr
		goto j
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(zz)+12))
	if nW == 0 {
		js = 0
		rv = o
		rw = zy + 35681
		rx = bA
		ry = 1066
		rz = js
		rA = js
		rB = js
		goto a9
	}
	af = Fn1158(m, nW, bA)
	a = m.M
	if af != 0 {
		goto dL
	}
	nX = o
	nY = bA
	nZ = 1066
	n0 = d
	n1 = e
	goto dp
eR:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(zJ)+8))
	if g3 != 0 {
		goto eS
	}
	ro = o
	rp = zI + 36062
	rq = ag
	rr = 1068
	rs = af
	rt = 0
	goto ba
dM:
	zE = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[19])))
	zF = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(zF)+72))
	if n6 == 0 {
		goto eT
	}
	zG = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, g2, n5)
	a = m.M
	ag = zG
eU:
	if ag != 0 {
		goto eR
	}
	goto dN
eT:
	zH = m.Env.PyObject_GetAttr(m, g2, n5)
	a = m.M
	ag = zH
	goto eU
eS:
	zK = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[20])))
	zL = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if n8 == 0 {
		goto eV
	}
	zM = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, g3, n7)
	a = m.M
	a3 = zM
eW:
	if a3 != 0 {
		goto eX
	}
	jt = 0
	rg = o
	rh = ag
	ri = jt
	rj = 1068
	rk = af
	rl = jt
	rm = jt
	goto bb
eV:
	zN = m.Env.PyObject_GetAttr(m, g3, n7)
	a = m.M
	a3 = zN
	goto eW
eX:
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(zP)+8))
	if g4 == 0 {
		n9 = 0
		hG = o
		hH = zO + 36062
		hI = ag
		hJ = 1069
		hK = af
		hL = a3
		hM = n9
		hN = n9
		goto x
	}
	zQ = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[21])))
	zR = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(zR)+72))
	if ob == 0 {
		goto eY
	}
	zS = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, g4, oa)
	a = m.M
	bC = zS
eZ:
	if bC != 0 {
		goto e0
	}
	g5 = 0
	cd = o
	ce = ag
	cf = g5
	cg = 1069
	ch = d
	ci = af
	cj = a3
	ck = g5
	cl = e
	cm = g5
	cn = g5
	goto k
eY:
	zT = m.Env.PyObject_GetAttr(m, g4, oa)
	a = m.M
	bC = zT
	goto eZ
e0:
	zU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zV = m.G28
	if zU == zV {
		goto e1
	}
	cQ = o
	og = b + 304 | 4
	oh = -2147483647
	g6 = 0
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	zW = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[23])))
	if bD == 0 {
		ow = cQ
		ox = ag
		oy = g6
		oz = af
		oA = a3
		oB = bC
		goto e3
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oi {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = oi + 1
e4:
	oj = m.Env.PyObject_Vectorcall(m, cQ, og, oh, bD)
	a = m.M
	Fn924(m, g6)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ok {
		goto bS
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ol
	if ol != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	om = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < om {
		goto bT
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = on
	if on != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bT:
	oo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oo {
		goto bU
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = op
	if op != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bU:
	oq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oq {
		goto bV
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = or
	if or != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bV:
	os = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < os {
		goto bW
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ot
	if ot != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bW:
	ou = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ou {
		goto bX
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ov
	if ov != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bX:
	if oj != 0 {
		jL = oj
		goto ad
	}
	cR = 0
	ow = cR
	ox = cR
	oy = cR
	oz = cR
	oA = cR
	oB = cR
e3:
	q8 = ow
	q9 = ox
	ra = 1065
	rb = 0
	rc = oy
	rd = oz
	re = oA
	rf = oB
	goto bc
e1:
	ju = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < oc {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = oc + 1
e5:
	od = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < od {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = od + 1
e6:
	oe = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	cQ = ju
	og = b + 304
	oh = 2
	g6 = jv
	goto e2
dK:
	oD = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oD {
		goto bZ
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oE
	if oE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bZ:
	if oC == 0 {
		goto b0
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(zZ)+8))
	if g7 != 0 {
		goto e7
	}
	oF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oF + 36062
	z0 = m.G18
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, oF+55644, b+160)
	a = m.M
	goto bd
b0:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[24])))
	cW = Fn944(m, AR)
	a = m.M
	if cW == 0 {
		goto bh
	}
	ps = m.Env.PyObject_IsSubclass(m, d, cW)
	a = m.M
	if ps != -1 {
		goto e8
	}
	bR = cW
	bS = 1076
	bT = 0
	goto j
e7:
	z3 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[19])))
	z4 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if oH == 0 {
		goto e9
	}
	z5 = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g7, oG)
	a = m.M
	cT = z5
fa:
	d8 = 0
	jw = 1072
	if cT == d8 {
		h = d8
		i = jw
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oI {
		goto b1
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oJ
	if oJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b1:
	z7 = m.G5
	if cT != z7 {
		goto b2
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(z8)+8))
	if g8 != 0 {
		goto fb
	}
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oK + 36062
	z9 = m.G18
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = m.Env.PyErr_Format(m, Aa, oK+55644, b+176)
	a = m.M
	h = d8
	i = jw
	goto a
e9:
	z6 = m.Env.PyObject_GetAttr(m, g7, oG)
	a = m.M
	cT = z6
	goto fa
b2:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+16))
	if Ai != 0 {
		goto fc
	}
	oP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oP + 12657
	Aj = m.G18
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = m.Env.PyErr_Format(m, Ak, oP+55644, b+192)
	a = m.M
	h = d8
	i = 1073
	goto a
fb:
	Ac = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[20])))
	Ad = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(Ad)+72))
	if oM == 0 {
		goto fd
	}
	Ae = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, g8, oL)
	a = m.M
	cU = Ae
fe:
	if cU == 0 {
		h = d8
		i = jw
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oN {
		goto b3
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oO
	if oO != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b3:
	Ag = m.G5
	if cU == Ag {
		goto b0
	}
	goto b2
fd:
	Af = m.Env.PyObject_GetAttr(m, g8, oL)
	a = m.M
	cU = Af
	goto fe
fc:
	oQ = 0
	bi = m.Env.PySet_New(m, oQ)
	a = m.M
	if bi == 0 {
		h = oQ
		i = 1073
		goto a
	}
	oR = 0
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[19])))
	Ao = m.Env.PySet_Add(m, bi, An)
	a = m.M
	if Ao < oR {
		jV = oR
		goto ac
	}
	jx = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[20])))
	Ar = m.Env.PySet_Add(m, bi, Aq)
	a = m.M
	if Ar < jx {
		jV = jx
		goto ac
	}
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+16))
	g9 = Fn1104(m, As+867140, Au, bi)
	a = m.M
	if g9 == 0 {
		jV = jx
		goto ac
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oS {
		goto b4
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oT
	if oT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b4:
	oU = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oU {
		goto b5
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oV
	if oV != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
b5:
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[25])))
	v = Fn944(m, Aw)
	a = m.M
	if v == 0 {
		h = 0
		i = 1074
		goto a
	}
	jy = 0
	bE = Fn1091(m, e, jy, jy)
	a = m.M
	if bE == 0 {
		q5 = jy
		q6 = 1074
		q7 = v
		goto be
	}
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(Ay)+12))
	if oW == 0 {
		qU = Ax + 35681
		qV = 1074
		qW = v
		qX = 0
		qY = bE
		goto bg
	}
	a4 = Fn1158(m, oW, bE)
	a = m.M
	if a4 == 0 {
		jz = 0
		ho = 1074
		hp = v
		hq = jz
		hr = jz
		hs = jz
		ht = bE
		goto y
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oX {
		goto b6
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oY
	if oY != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b6:
	Az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(Az)+8))
	if ha != 0 {
		goto ff
	}
	oZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oZ + 36062
	AA = m.G18
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	AC = m.Env.PyErr_Format(m, AB, oZ+55644, b+208)
	a = m.M
fg:
	bF = 0
	f1 = bF
	f2 = b
	f3 = c
	f4 = 1074
	f5 = d
	f6 = bF
	f7 = v
	f8 = bF
	f9 = bF
	ga = a4
	gb = e
	gc = bF
	gd = bF
	ge = bF
	goto aC
fh:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(AI)+8))
	if hb != 0 {
		goto fi
	}
	qZ = AH + 36062
	q0 = 1074
	q1 = v
	q2 = 0
	q3 = a4
	q4 = a5
	goto bf
ff:
	AD = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[19])))
	AE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if o1 == 0 {
		goto fj
	}
	AF = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ha, o0)
	a = m.M
	a5 = AF
fk:
	if a5 != 0 {
		goto fh
	}
	goto fg
fj:
	AG = m.Env.PyObject_GetAttr(m, ha, o0)
	a = m.M
	a5 = AG
	goto fk
fi:
	AJ = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[20])))
	AK = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if o3 == 0 {
		goto fl
	}
	AL = m.T0[o3].(func(*base.Module, int32, int32) int32)(m, hb, o2)
	a = m.M
	bG = AL
fm:
	if bG != 0 {
		goto fn
	}
	o4 = 0
	ho = 1074
	hp = v
	hq = o4
	hr = o4
	hs = a4
	ht = a5
	goto y
fl:
	AM = m.Env.PyObject_GetAttr(m, hb, o2)
	a = m.M
	bG = AM
	goto fm
fn:
	AN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AO = m.G28
	if AN == AO {
		goto fo
	}
	o9 = b + 304 | 4
	hc = 0
	pa = -2147483647
	cV = v
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hc
	AP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[26])))
	if bH == 0 {
		pn = bG
		po = hc
		pp = cV
		pq = a4
		pr = a5
		goto fq
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pb {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = pb + 1
fr:
	pc = m.Env.PyObject_Vectorcall(m, cV, o9, pa, bH)
	a = m.M
	Fn924(m, hc)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pd {
		goto b7
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pe
	if pe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b7:
	pf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pf {
		goto b8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pg
	if pg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b8:
	ph = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ph {
		goto b9
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pi
	if pi != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b9:
	pj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pj {
		goto ca
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pk
	if pk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ca:
	pl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pl {
		goto cb
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pm
	if pm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cb:
	if pc != 0 {
		jL = pc
		goto ad
	}
	d9 = 0
	pn = d9
	po = d9
	pp = d9
	pq = d9
	pr = d9
fq:
	jC = 0
	hv = jC
	hw = pn
	hx = po
	hy = 1074
	hz = d
	hA = pp
	hB = jC
	hC = jC
	hD = pq
	hE = pr
	hF = e
	goto ab
fo:
	jA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < o5 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = o5 + 1
fs:
	o6 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < o6 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = o6 + 1
ft:
	o7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < o7 {
		goto cc
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = o8
	if o8 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cc:
	o9 = b + 304
	hc = jB
	pa = 2
	cV = jA
	goto fp
e8:
	pt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pt {
		goto cd
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pu
	if pu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cd:
	if ps == 0 {
		goto bj
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(AS)+8))
	if hd == 0 {
		pv = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = pv + 36062
		AT = m.G18
		AU = *(*int32)(unsafe.Add(a, uint32(AT)))
		AV = m.Env.PyErr_Format(m, AU, pv+55644, b+96)
		a = m.M
		goto bh
	}
	AW = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[19])))
	AX = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	px = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if px == 0 {
		goto fu
	}
	AY = m.T0[px].(func(*base.Module, int32, int32) int32)(m, hd, pw)
	a = m.M
	cX = AY
fv:
	ea = 0
	jD = 1076
	if cX == ea {
		h = ea
		i = jD
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ce:
	A0 = m.G5
	if cX != A0 {
		goto cf
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	he = *(*int32)(unsafe.Add(a, uint32(A1)+8))
	if he != 0 {
		goto fw
	}
	pA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pA + 36062
	A2 = m.G18
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_Format(m, A3, pA+55644, b+112)
	a = m.M
	h = ea
	i = jD
	goto a
fu:
	AZ = m.Env.PyObject_GetAttr(m, hd, pw)
	a = m.M
	cX = AZ
	goto fv
cf:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+16))
	if Bb != 0 {
		goto fx
	}
	pF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pF + 12657
	Bc = m.G18
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = m.Env.PyErr_Format(m, Bd, pF+55644, b+128)
	a = m.M
	h = ea
	i = 1077
	goto a
fw:
	A5 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[20])))
	A6 = *(*int32)(unsafe.Add(a, uint32(he)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if pC == 0 {
		goto fy
	}
	A7 = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, he, pB)
	a = m.M
	cY = A7
fz:
	if cY == 0 {
		h = ea
		i = jD
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pD {
		goto cg
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pE
	if pE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	A9 = m.G5
	if cY == A9 {
		goto bj
	}
	goto cf
fy:
	A8 = m.Env.PyObject_GetAttr(m, he, pB)
	a = m.M
	cY = A8
	goto fz
fx:
	pG = 0
	at = m.Env.PySet_New(m, pG)
	a = m.M
	if at == 0 {
		h = pG
		i = 1077
		goto a
	}
	pH = 0
	jE = 1077
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[19])))
	Bh = m.Env.PySet_Add(m, at, Bg)
	a = m.M
	if Bh < pH {
		bR = at
		bS = jE
		bT = pH
		goto j
	}
	jF = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[20])))
	Bk = m.Env.PySet_Add(m, at, Bj)
	a = m.M
	if Bk < jF {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+16))
	hf = Fn1104(m, Bl+867140, Bn, at)
	a = m.M
	if hf == 0 {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	pI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ch:
	pK = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ci:
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[27])))
	s = Fn944(m, Bp)
	a = m.M
	if s == 0 {
		h = 0
		i = 1078
		goto a
	}
	jG = 0
	bI = Fn1091(m, e, jG, jG)
	a = m.M
	if bI == 0 {
		qQ = 1078
		qR = jG
		qS = 0
		qT = s
		goto bi
	}
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(Br)+12))
	if pM == 0 {
		pN = 0
		ro = pN
		rp = Bq + 35681
		rq = bI
		rr = 1078
		rs = s
		rt = pN
		goto ba
	}
	au = Fn1158(m, pM, bI)
	a = m.M
	if au == 0 {
		hg = 0
		rg = hg
		rh = bI
		ri = hg
		rj = 1078
		rk = s
		rl = hg
		rm = hg
		goto bb
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pO {
		goto cj
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pP
	if pP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cj:
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(Bt)+8))
	if hh == 0 {
		qU = Bs + 36062
		qV = 1078
		qW = 0
		qX = s
		qY = au
		goto bg
	}
	Bu = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[19])))
	Bv = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(Bv)+72))
	if pR == 0 {
		goto fA
	}
	Bw = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, hh, pQ)
	a = m.M
	a6 = Bw
fB:
	if a6 != 0 {
		goto fC
	}
	jH = 0
	ho = 1078
	hp = jH
	hq = jH
	hr = s
	hs = jH
	ht = au
	goto y
fA:
	Bx = m.Env.PyObject_GetAttr(m, hh, pQ)
	a = m.M
	a6 = Bx
	goto fB
fC:
	By = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(Bz)+8))
	if hi == 0 {
		jI = 0
		hG = jI
		hH = By + 36062
		hI = a6
		hJ = 1078
		hK = s
		hL = jI
		hM = au
		hN = jI
		goto x
	}
	BA = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[20])))
	BB = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(BB)+72))
	if pT == 0 {
		goto fD
	}
	BC = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, hi, pS)
	a = m.M
	bJ = BC
fE:
	if bJ != 0 {
		goto fF
	}
	eb = 0
	cd = eb
	ce = a6
	cf = eb
	cg = 1078
	ch = d
	ci = s
	cj = eb
	ck = au
	cl = e
	cm = eb
	cn = eb
	goto k
fD:
	BD = m.Env.PyObject_GetAttr(m, hi, pS)
	a = m.M
	bJ = BD
	goto fE
fF:
	BE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	BF = m.G28
	if BE == BF {
		goto fG
	}
	hj = 0
	pY = b + 304 | 4
	pZ = -2147483647
	cZ = s
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hj
	BG = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[26])))
	if bK == 0 {
		qc = hj
		qd = a6
		qe = cZ
		qf = bJ
		qg = au
		goto fI
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = p0 + 1
fJ:
	p1 = m.Env.PyObject_Vectorcall(m, cZ, pY, pZ, bK)
	a = m.M
	Fn924(m, hj)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < p2 {
		goto ck
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = p3
	if p3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ck:
	p4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p4 {
		goto cl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p5
	if p5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cl:
	p6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < p6 {
		goto cm
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = p7
	if p7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cm:
	p8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p8 {
		goto cn
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p9
	if p9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cn:
	qa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qa {
		goto co
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qb
	if qb != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
co:
	if p1 != 0 {
		jL = p1
		goto ad
	}
	ec = 0
	qc = ec
	qd = ec
	qe = ec
	qf = ec
	qg = ec
fI:
	qh = 0
	q8 = qc
	q9 = qd
	ra = 1078
	rb = qh
	rc = qh
	rd = qe
	re = qf
	rf = qg
	goto bc
fG:
	jJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < pU {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = pU + 1
fK:
	pV = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pV {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = pV + 1
fL:
	pW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pW {
		goto cp
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pX
	if pX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cp:
	hj = jK
	pY = b + 304
	pZ = 2
	cZ = jJ
	goto fH
dJ:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[18])))
	ed = Fn944(m, BK)
	a = m.M
	if ed == 0 {
		q5 = 0
		q6 = 1080
		q7 = c0
		goto be
	}
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[8])))
	hk = Fn944(m, BM)
	a = m.M
	if hk == 0 {
		qQ = 1080
		qR = c0
		qS = 0
		qT = ed
		goto bi
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[24])))
	hl = Fn944(m, BO)
	a = m.M
	if hl != 0 {
		goto fM
	}
	qi = 0
fN:
	qj = 0
	jW = qj
	jX = 1080
	jY = c0
	jZ = 0
	j0 = ed
	j1 = qi
	j2 = qj
	j3 = hk
	goto aa
fO:
	j = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if j != 0 {
		goto fP
	}
	ee = 0
	S = ee
	B = jM
	T = hk
	U = 1080
	V = d
	W = c0
	X = ee
	Y = ed
	Z = hl
	aa = ee
	ab = e
	ac = ee
	E = ee
	goto d
fM:
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[28])))
	jM = Fn944(m, BQ)
	a = m.M
	if jM != 0 {
		goto fO
	}
	qi = hl
	goto fN
fP:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = jM
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hk
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c0
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef + 1
	if ef == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	qk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qk {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = qk + 1
fQ:
	p = 0
	Fn924(m, p)
	a = m.M
	eg = 1081
	BR = m.Env.PyObject_IsSubclass(m, d, c1)
	a = m.M
	switch BR + 1 {
	case 0:
		S = p
		B = j
		T = p
		U = eg
		V = d
		W = p
		X = p
		Y = p
		Z = p
		aa = p
		ab = e
		ac = c1
		E = p
		goto d
	case 1:
		goto fR
	default:
		a7 = c1
	}
z:
	jN = 1082
	ah = Fn1162(m, c, e)
	a = m.M
	if ah == 0 {
		ix = j
		iy = jN
		iz = d
		iA = e
		iB = a7
		iC = p
		goto r
	}
	BW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	BX = m.G29
	if BW != BX {
		goto fS
	}
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if qp <= 1073741823 {
		goto fT
	}
	bj = ah
aj:
	qt = Fn946(m, a7, bj)
	a = m.M
	if qt != 0 {
		goto fU
	}
	j7 = j
	j8 = 0
	j9 = jN
	ka = bj
	kb = e
	kc = a7
	kd = p
	goto Y
ak:
	jU = 0
	aO = qt
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jU
	aU = e
	aV = jU
	aW = jU
	aX = a7
	goto l
fV:
	qy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= qy {
		goto cq
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qz
	if qz != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cq:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[29])))
	c5 = Fn944(m, B0)
	a = m.M
	if c5 != 0 {
		goto fW
	}
	qO = 0
	qP = 1084
fX:
	jT = 0
	F = b
	G = c
	H = qO
	I = qP
	J = d
	K = jT
	L = e
	N = jT
	O = jT
	P = t
	goto c
fR:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ql = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ql {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ql + 1
fY:
	Fn924(m, c1)
	a = m.M
	bL = 0
	BS = m.Env.PyObject_IsSubclass(m, d, c2)
	a = m.M
	switch BS + 1 {
	case 0:
		S = bL
		B = j
		T = bL
		U = eg
		V = d
		W = bL
		X = bL
		Y = bL
		Z = bL
		aa = bL
		ab = e
		ac = c2
		E = p
		goto d
	case 1:
	default:
		a7 = c2
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	qm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qm {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = qm + 1
fZ:
	Fn924(m, c2)
	a = m.M
	bM = 0
	BT = m.Env.PyObject_IsSubclass(m, d, c3)
	a = m.M
	switch BT + 1 {
	case 0:
		S = bM
		B = j
		T = bM
		U = eg
		V = d
		W = bM
		X = bM
		Y = bM
		Z = bM
		aa = bM
		ab = e
		ac = c3
		E = p
		goto d
	case 1:
	default:
		a7 = c3
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qn {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qn + 1
f0:
	Fn924(m, c3)
	a = m.M
	bN = 0
	BU = m.Env.PyObject_IsSubclass(m, d, c4)
	a = m.M
	switch BU + 1 {
	case 0:
		S = bN
		B = j
		T = bN
		U = eg
		V = d
		W = bN
		X = bN
		Y = bN
		Z = bN
		aa = bN
		ab = e
		ac = c4
		E = p
		goto d
	case 1:
	default:
		a7 = c4
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qo {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = qo + 1
f1:
	Fn924(m, c4)
	a = m.M
	bO = 0
	BV = m.Env.PyObject_IsSubclass(m, d, t)
	a = m.M
	switch BV + 1 {
	case 0:
		S = bO
		B = j
		T = bO
		U = eg
		V = d
		W = bO
		X = bO
		Y = bO
		Z = bO
		aa = bO
		ab = e
		ac = t
		E = p
		goto d
	case 1:
		goto fV
	default:
		a7 = t
		goto z
	}
cr:
	if 1073741823 < jO {
		bj = hm
		goto aj
	}
	qs = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qs
	if qs != 0 {
		bj = hm
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bj = hm
	goto aj
fS:
	qr = m.Env.PySequence_Tuple(m, ah)
	a = m.M
	if qr != 0 {
		goto f2
	}
	hW = j
	hX = 0
	hY = jN
	hZ = ah
	h0 = e
	h1 = a7
	h2 = p
	goto v
fT:
	qq = qp + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	jO = qq
	hm = ah
	goto cr
f2:
	BY = *(*int32)(unsafe.Add(a, uint32(ah)))
	jO = BY
	hm = qr
	goto cr
fU:
	qu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qu {
		goto cs
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qv
	if qv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cs:
	qw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qw {
		goto ak
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qx
	if qx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto ak
fW:
	qA = m.Env.PyObject_IsSubclass(m, d, c5)
	a = m.M
	if qA == -1 {
		ix = c5
		iy = 1084
		iz = d
		iA = e
		iB = t
		iC = 0
		goto r
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qB {
		goto ct
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qC
	if qC != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ct:
	if qA == 0 {
		f = e
		g = t
		goto a3
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[29])))
	ai = Fn944(m, B2)
	a = m.M
	if ai == 0 {
		qO = 0
		qP = 1085
		goto fX
	}
	qD = 1085
	jP = 0
	c6 = Fn1091(m, e, jP, jP)
	a = m.M
	if c6 == 0 {
		ix = ai
		iy = qD
		iz = d
		iA = e
		iB = t
		iC = jP
		goto r
	}
	qE = 0
	bP = Fn1091(m, e, 1, qE)
	a = m.M
	if bP == 0 {
		hW = ai
		hX = 0
		hY = qD
		hZ = c6
		h0 = e
		h1 = t
		h2 = qE
		goto v
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(B4)+12))
	if qF == 0 {
		rv = 0
		rw = B3 + 35681
		rx = ai
		ry = 1085
		rz = bP
		rA = c6
		rB = t
		goto a9
	}
	jQ = 1085
	jR = Fn1158(m, qF, bP)
	a = m.M
	if jR == 0 {
		hn = 0
		cd = hn
		ce = ai
		cf = hn
		cg = jQ
		ch = d
		ci = hn
		cj = bP
		ck = c6
		cl = e
		cm = t
		cn = hn
		goto k
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qG {
		goto cu
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qH
	if qH != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cu:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk == 0 {
		hW = ai
		hX = jR
		hY = jQ
		hZ = c6
		h0 = e
		h1 = t
		h2 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = jR
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = c6
	qI = Fn946(m, ai, bk)
	a = m.M
	if qI == 0 {
		qJ = 0
		j7 = ai
		j8 = qJ
		j9 = jQ
		ka = bk
		kb = e
		kc = t
		kd = qJ
		goto Y
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qK {
		goto cv
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qL
	if qL != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cv:
	qM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qM {
		goto cw
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qN
	if qN != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cw:
	jS = 0
	aO = qI
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jS
	aU = e
	aV = jS
	aW = jS
	aX = t
	goto l
dG:
	*(*int32)(unsafe.Add(a, uint32(c7))) = el + 1
	Ci = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(Ci)+84))
	if el == 1073741823 {
		hT = j4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = el
	if el != 0 {
		hT = j4
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	hT = j4
	goto Z
dI:
	Cp = m.G5
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto dD
	}
	j7 = j6
	j8 = av
	j9 = 1090
	ka = hU
	kb = f
	kc = g
	kd = Cp
	goto Y
f3:
	CV = m.G5
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto dB
	}
	hW = kk
	hX = aw
	hY = 1096
	hZ = hV
	h0 = f
	h1 = g
	h2 = CV
	goto v
dE:
	r4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r4 {
		goto cx
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = r5
	if r5 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cx:
	r6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < r6 {
		goto cy
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = r7
	if r7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cy:
	if r2 == 0 {
		goto f4
	}
	Cr = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[30])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < r8 {
		c8 = kf
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = r8 + 1
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[30])))
	c8 = Ct
f5:
	Cu = m.G5
	r9 = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if 1073741823 < r9 {
		goto cz
	}
	Cv = m.G5
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(Cv))) = sa
	if sa != 0 {
		goto cz
	}
	Cw = m.G5
	m.Env.X_Py_Dealloc(m, Cw)
	a = m.M
cz:
	Cx = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto f6
	}
	b9 = 0
	ca = 1093
	cb = Cx
	cc = c8
	goto h
f4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sg {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = sg + 1
f7:
	CN = m.G11
	sh = m.Env.PyObject_IsSubclass(m, bV, CN)
	a = m.M
	CO = m.G5
	ki = 0
	kj = 1096
	if sh == -1 {
		vW = kj
		vX = CO
		vY = ki
		vZ = bV
		goto aS
	}
	si = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < si {
		goto cA
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sj
	if sj != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cA:
	if sh == 0 {
		goto a2
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sk {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = sk + 1
f8:
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[31])))
	CR = m.G5
	hV = Fn944(m, CQ)
	a = m.M
	if hV == 0 {
		wl = aw
		wm = kj
		wn = CR
		wo = ki
		goto aO
	}
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[32])))
	CU = m.G5
	kk = Fn944(m, CT)
	a = m.M
	if kk != 0 {
		goto f3
	}
	sl = aw
	sm = kj
	sn = CU
	so = 0
	sp = ki
	sq = hV
	goto dF
f6:
	sb = 0
	sc = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[33])))
	Cz = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[34])))
	CA = m.Env.PyDict_SetItem(m, a8, Cy, Cz)
	a = m.M
	CB = m.G5
	if CA < sb {
		kX = CB
		kY = sb
		goto V
	}
	kg = 0
	sd = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[35])))
	CD = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[36])))
	CE = m.Env.PyDict_SetItem(m, a8, CC, CD)
	a = m.M
	CF = m.G5
	if CE < kg {
		kX = CF
		kY = kg
		goto V
	}
	em = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[37])))
	CH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[2])))
	CI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[38])))
	CJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[39])))
	CK = m.G5
	en = Fn947(m, em+686808, CJ, c, CI, CH, CG)
	a = m.M
	if en == 0 {
		kX = CK
		kY = kg
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = a8
	eo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eo {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo + 1
	if eo == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	CL = m.G5
	se = *(*int32)(unsafe.Add(a, uint32(CL)))
	if !(se <= 1073741823) {
		y = en
		z = 0
		k = c8
		goto b
	}
	CM = m.G5
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(CM))) = sf
	kh = 0
	if sf == kh {
		di = en
		dj = kh
		dk = c8
		goto m
	}
	y = en
	z = kh
	k = c8
	goto b
dC:
	su = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < su {
		goto cB
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sv
	if sv != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cB:
	sw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < sw {
		goto cC
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = sx
	if sx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cC:
	if ss != 0 {
		goto a2
	}
	CX = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[40])))
	sy = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < sy {
		w = kl
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = sy + 1
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[40])))
	w = CZ
f9:
	C0 = m.G5
	sz = *(*int32)(unsafe.Add(a, uint32(C0)))
	if 1073741823 < sz {
		goto cD
	}
	C1 = m.G5
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(C1))) = sA
	if sA != 0 {
		goto cD
	}
	C2 = m.G5
	m.Env.X_Py_Dealloc(m, C2)
	a = m.M
cD:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sB {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = sB + 1
ga:
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[41])))
	C5 = m.G5
	c9 = Fn944(m, C4)
	a = m.M
	if c9 == 0 {
		kR = 1098
		kS = C5
		kT = bp
		kU = 0
		kV = w
		goto W
	}
	sC = m.Env.PyObject_IsSubclass(m, bp, c9)
	a = m.M
	C6 = m.G5
	if sC == -1 {
		vH = 1098
		vI = C6
		vJ = 0
		vK = bp
		vL = c9
		vM = w
		goto aU
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sD {
		goto cE
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sE
	if sE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cE:
	sF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sF {
		goto cF
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sG
	if sG != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cF:
	if sC == 0 {
		goto gb
	}
	C7 = m.G5
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj != 0 {
		goto gc
	}
	b9 = 0
	ca = 1100
	cb = C7
	cc = w
	goto h
gb:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[42])))
	Dp = m.G5
	h3 = Fn944(m, Do)
	a = m.M
	if h3 != 0 {
		goto gd
	}
	b9 = 0
	ca = 1104
	cb = Dp
	cc = w
	goto h
gc:
	sH = 0
	sI = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[33])))
	C9 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[34])))
	Da = m.Env.PyDict_SetItem(m, aj, C8, C9)
	a = m.M
	Db = m.G5
	km = 1100
	if Da < sH {
		b4 = km
		b5 = Db
		b6 = sH
		b7 = aj
		b8 = w
		goto i
	}
	kn = 0
	sJ = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[35])))
	Dd = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[36])))
	De = m.Env.PyDict_SetItem(m, aj, Dc, Dd)
	a = m.M
	Df = m.G5
	if De < kn {
		b4 = km
		b5 = Df
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	ep = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	Di = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[38])))
	Dj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[39])))
	Dk = m.G5
	eq = Fn947(m, ep+686824, Dj, c, Di, Dh, Dg)
	a = m.M
	if eq == 0 {
		b4 = km
		b5 = Dk
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = aj
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er + 1
	if er == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	Dl = m.G5
	sK = *(*int32)(unsafe.Add(a, uint32(Dl)))
	if !(sK <= 1073741823) {
		y = eq
		z = 0
		k = w
		goto b
	}
	Dm = m.G5
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Dm))) = sL
	ko = 0
	if sL == ko {
		di = eq
		dj = ko
		dk = w
		goto m
	}
	y = eq
	z = ko
	k = w
	goto b
gd:
	Dq = m.G5
	sM = *(*int32)(unsafe.Add(a, uint32(Dq)))
	if !(sM <= 1073741823) {
		y = h3
		z = 0
		k = w
		goto b
	}
	Dr = m.G5
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(Dr))) = sN
	kp = 0
	if sN == kp {
		di = h3
		dj = kp
		dk = w
		goto m
	}
	y = h3
	z = kp
	k = w
	goto b
dA:
	sR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sR {
		goto cG
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sS
	if sS != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cG:
	if sP == 0 {
		goto ge
	}
	Du = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[40])))
	sT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < sT {
		x = kq
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sT + 1
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[40])))
	x = Dw
gf:
	Dx = m.G5
	sU = *(*int32)(unsafe.Add(a, uint32(Dx)))
	if 1073741823 < sU {
		goto cH
	}
	Dy = m.G5
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(Dy))) = sV
	if sV != 0 {
		goto cH
	}
	Dz = m.G5
	m.Env.X_Py_Dealloc(m, Dz)
	a = m.M
cH:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sW {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = sW + 1
gg:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[44])))
	DC = m.G5
	da = Fn944(m, DB)
	a = m.M
	if da != 0 {
		goto gh
	}
	kR = 1107
	kS = DC
	kT = bq
	kU = sQ
	kV = x
	goto W
ge:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s9 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = s9 + 1
gi:
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[45])))
	D1 = m.G5
	db = Fn944(m, D0)
	a = m.M
	if db != 0 {
		goto gj
	}
	vF = 1114
	vG = br
	kQ = D1
	goto aV
gh:
	sX = m.Env.PyObject_IsSubclass(m, bq, da)
	a = m.M
	DD = m.G5
	if sX == -1 {
		vH = 1107
		vI = DD
		vJ = 0
		vK = bq
		vL = da
		vM = x
		goto aU
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cI
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cI:
	s0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < s0 {
		goto cJ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = s1
	if s1 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cJ:
	if sX == 0 {
		goto gk
	}
	DE = m.G5
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto gl
	}
	b9 = 0
	ca = 1109
	cb = DE
	cc = x
	goto h
gk:
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[46])))
	DW = m.G5
	h4 = Fn944(m, DV)
	a = m.M
	if h4 != 0 {
		goto gm
	}
	b9 = 0
	ca = 1113
	cb = DW
	cc = x
	goto h
gl:
	s2 = 0
	s3 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[33])))
	DG = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[34])))
	DH = m.Env.PyDict_SetItem(m, ak, DF, DG)
	a = m.M
	DI = m.G5
	kr = 1109
	if DH < s2 {
		b4 = kr
		b5 = DI
		b6 = s2
		b7 = ak
		b8 = x
		goto i
	}
	ks = 0
	s4 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[35])))
	DK = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[36])))
	DL = m.Env.PyDict_SetItem(m, ak, DJ, DK)
	a = m.M
	DM = m.G5
	if DL < ks {
		b4 = kr
		b5 = DM
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	es = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[47])))
	DO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	DP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[38])))
	DQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[39])))
	DR = m.G5
	et = Fn947(m, es+686840, DQ, c, DP, DO, DN)
	a = m.M
	if et == 0 {
		b4 = kr
		b5 = DR
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = ak
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eu {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu + 1
	if eu == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	DS = m.G5
	s5 = *(*int32)(unsafe.Add(a, uint32(DS)))
	if !(s5 <= 1073741823) {
		y = et
		z = 0
		k = x
		goto b
	}
	DT = m.G5
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(DT))) = s6
	kt = 0
	if s6 == kt {
		di = et
		dj = kt
		dk = x
		goto m
	}
	y = et
	z = kt
	k = x
	goto b
gm:
	DX = m.G5
	s7 = *(*int32)(unsafe.Add(a, uint32(DX)))
	if !(s7 <= 1073741823) {
		y = h4
		z = 0
		k = x
		goto b
	}
	DY = m.G5
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(DY))) = s8
	ku = 0
	if s8 == ku {
		di = h4
		dj = ku
		dk = x
		goto m
	}
	y = h4
	z = ku
	k = x
	goto b
gj:
	ta = m.Env.PyObject_IsSubclass(m, br, db)
	a = m.M
	D2 = m.G5
	tb = 1114
	if ta == -1 {
		vz = tb
		vA = D2
		vB = 0
		vC = br
		vD = db
		goto aW
	}
	tc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tc {
		goto cK
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = td
	if td != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cK:
	te = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < te {
		goto cL
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = tf
	if tf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cL:
	tg = m.G5
	if ta == 0 {
		th = 0
		ib = th
		n = tg
		q = th
		l = tg
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ti {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ti + 1
gn:
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[48])))
	D5 = m.G5
	tj = 0
	bX = Fn944(m, D4)
	a = m.M
	if bX == 0 {
		vW = 1117
		vX = D5
		vY = tj
		vZ = C
		goto aS
	}
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[49])))
	D8 = m.G5
	dc = Fn944(m, D7)
	a = m.M
	if dc == 0 {
		vz = 1118
		vA = D8
		vB = tj
		vC = bX
		vD = C
		goto aW
	}
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[50])))
	h5 = 0
	Eb = m.G5
	dd = Fn944(m, Ea)
	a = m.M
	if dd != 0 {
		goto gp
	}
	tk = 0
	tl = tk
	tm = 1119
	tn = tk
	to = Eb
gq:
	tp = 0
	S = tl
	B = dc
	T = C
	U = tm
	V = d
	W = tp
	X = h5
	Y = tp
	Z = bX
	aa = tn
	ab = f
	ac = g
	E = to
	goto d
gr:
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[12])))
	Eh = m.G5
	h6 = Fn944(m, Eg)
	a = m.M
	if h6 != 0 {
		goto gs
	}
	tq = 0
	S = tq
	B = dc
	T = C
	U = 1121
	V = d
	W = tq
	X = h5
	Y = ev
	Z = bX
	aa = dd
	ab = f
	ac = g
	E = Eh
	goto d
gp:
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[11])))
	Ee = m.G5
	ev = Fn944(m, Ed)
	a = m.M
	if ev != 0 {
		goto gr
	}
	tl = 0
	tm = 1120
	tn = dd
	to = Ee
	goto gq
gs:
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[13])))
	Ek = m.G5
	kv = Fn944(m, Ej)
	a = m.M
	if kv == 0 {
		S = 0
		B = dc
		T = C
		U = 1122
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = Ek
		goto d
	}
	El = m.G5
	D = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if D == 0 {
		S = kv
		B = dc
		T = C
		U = 1117
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = El
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = kv
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = h6
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bX
	Em = m.G48
	tr = *(*int32)(unsafe.Add(a, uint32(Em)))
	if 1073741823 < tr {
		goto gt
	}
	En = m.G48
	*(*int32)(unsafe.Add(a, uint32(En))) = tr + 1
gt:
	Eo = m.G48
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = Eo
	ts = m.Env.PyObject_IsSubclass(m, C, D)
	a = m.M
	Ep = m.G5
	if ts == -1 {
		tt = 0
		v1 = tb
		v2 = Ep
		v3 = tt
		v4 = D
		v5 = tt
		v6 = C
		goto aR
	}
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto cM
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cM:
	tw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < tw {
		goto cN
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = tx
	if tx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cN:
	ty = 0
	tz = m.G5
	if ts != 0 {
		ib = ty
		n = tz
		q = ty
		l = tz
		goto u
	}
	Eq = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[51])))
	tA = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < tA {
		bs = kw
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = tA + 1
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[51])))
	bs = Es
gu:
	Et = m.G5
	tB = *(*int32)(unsafe.Add(a, uint32(Et)))
	if 1073741823 < tB {
		goto cO
	}
	Eu = m.G5
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(Eu))) = tC
	if tC != 0 {
		goto cO
	}
	Ev = m.G5
	m.Env.X_Py_Dealloc(m, Ev)
	a = m.M
cO:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tD {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = tD + 1
gv:
	Ew = m.G22
	tE = m.Env.PyObject_IsSubclass(m, bY, Ew)
	a = m.M
	tF = 0
	Ex = m.G5
	if tE == -1 {
		eM = 1128
		eN = Ex
		eO = bY
		eP = f
		eQ = tF
		eR = bs
		eS = g
		goto p
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tG {
		goto cP
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = tH
	if tH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cP:
	if tE != 0 {
		goto gw
	}
	al = bs
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tK {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = tK + 1
gx:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[52])))
	ED = m.G5
	de = Fn944(m, EC)
	a = m.M
	if de != 0 {
		goto gy
	}
	eM = 1130
	eN = ED
	eO = bt
	eP = f
	eQ = tF
	eR = al
	eS = g
	goto p
gw:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[53])))
	EA = m.G5
	h7 = m.Env.PyNumber_InPlaceAdd(m, bs, Ez)
	a = m.M
	if h7 == 0 {
		b9 = 0
		ca = 1129
		cb = EA
		cc = bs
		goto h
	}
	tI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tI {
		al = h7
		goto ao
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = tJ
	if tJ != 0 {
		al = h7
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	al = h7
	goto ao
gy:
	tL = m.Env.PyObject_IsSubclass(m, bt, de)
	a = m.M
	EE = m.G5
	if tL == -1 {
		bZ = 0
		az = bZ
		aA = bZ
		aB = 1130
		aC = d
		aD = EE
		aE = bZ
		aF = bt
		aG = bZ
		aH = bZ
		aI = bZ
		aJ = f
		aK = de
		aL = bZ
		aM = al
		aN = g
		goto f
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tM {
		goto cQ
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tN
	if tN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cQ:
	tO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < tO {
		goto cR
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = tP
	if tP != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cR:
	if tL != 0 {
		goto gz
	}
	am = al
ap:
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[45])))
	EK = m.G5
	df = Fn944(m, EJ)
	a = m.M
	if df != 0 {
		goto gA
	}
	b9 = 0
	ca = 1132
	cb = EK
	cc = am
	goto h
gz:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[54])))
	EH = m.G5
	h8 = m.Env.PyNumber_InPlaceAdd(m, al, EG)
	a = m.M
	if h8 == 0 {
		tQ = 0
		F = b
		G = c
		H = tQ
		I = 1131
		J = d
		K = EH
		L = f
		N = tQ
		O = al
		P = g
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < tR {
		am = h8
		goto ap
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = tS
	if tS != 0 {
		am = h8
		goto ap
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	am = h8
	goto ap
gA:
	EL = m.G5
	dg = Fn1163(m, c, df)
	a = m.M
	if dg == 0 {
		b4 = 1132
		b5 = EL
		b6 = 0
		b7 = df
		b8 = am
		goto i
	}
	tT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < tT {
		goto cS
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = tU
	if tU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cS:
	EM = m.G5
	b0 = Fn1164(m, dg)
	a = m.M
	if b0 == 0 {
		eM = 1132
		eN = EM
		eO = dg
		eP = f
		eQ = 0
		eR = am
		eS = g
		goto p
	}
	tV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tV {
		goto cT
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = tW
	if tW != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cT:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[55])))
	EP = m.G5
	dh = Fn944(m, EO)
	a = m.M
	if dh == 0 {
		F = b
		G = c
		H = 0
		I = 1133
		J = d
		K = EP
		L = f
		N = b0
		O = am
		P = g
		goto c
	}
	EQ = m.G5
	h9 = Fn946(m, dh, b0)
	a = m.M
	if h9 == 0 {
		b1 = 0
		az = b1
		aA = b1
		aB = 1133
		aC = d
		aD = EQ
		aE = b1
		aF = b1
		aG = b1
		aH = b1
		aI = b1
		aJ = f
		aK = dh
		aL = b0
		aM = am
		aN = g
		goto f
	}
	tX = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tX {
		goto cU
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = tY
	if tY != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cU:
	ER = m.G5
	tZ = *(*int32)(unsafe.Add(a, uint32(ER)))
	if 1073741823 < tZ {
		y = h9
		z = b0
		k = am
		goto b
	}
	ES = m.G5
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(ES))) = t0
	if t0 != 0 {
		y = h9
		z = b0
		k = am
		goto b
	}
	di = h9
	dj = b0
	dk = am
	goto m
dy:
	EW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+16))
	if EX != 0 {
		goto gB
	}
	t4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t4 + 12657
	EY = m.G18
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	E0 = m.Env.PyErr_Format(m, EZ, t4+55644, b)
	a = m.M
gC:
	F = b
	G = c
	H = 0
	I = 1136
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gD:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+16))
	ic = Fn1104(m, E1+867140, E3, dl)
	a = m.M
	if ic != 0 {
		goto gE
	}
	eM = 1136
	eN = n
	eO = dl
	eP = f
	eQ = q
	eR = l
	eS = g
	goto p
gB:
	dl = m.Env.PySet_New(m, l)
	a = m.M
	if dl != 0 {
		goto gD
	}
	goto gC
gE:
	t5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < t5 {
		goto cV
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = t6
	if t6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cV:
	t7 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < t7 {
		goto cW
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = t8
	if t8 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cW:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto gF
	}
	t9 = 1137
gG:
	ua = 0
	uf = t9
	ug = ua
	uh = ua
gH:
	ky = 0
	vq = ky
	vr = uf
	vs = ug
	vt = uh
	vu = ky
	vv = ky
	goto aY
A:
	uk = 0
	ax = uk
	bu = ii
	ay = uk
cX:
	if ew != 0 {
		goto gI
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	E9 = m.G12
	ul = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if E8 != E9 {
		goto gJ
	}
	if ul <= bu {
		goto B
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(Fa+bu<<2)))
	um = *(*int32)(unsafe.Add(a, uint32(kB)))
	if um < 1073741824 {
		uo = um
		kD = kB
		goto cY
	}
	kE = kB
cZ:
	kI = bu + 1
	r = kE
gK:
	uQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ft = m.G29
	if uQ == Ft {
		goto gL
	}
	Fu = m.G12
	if uQ != Fu {
		goto gM
	}
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uR != 2 {
		eA = uR
		goto c0
	}
	uS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < uT {
		uU = uS
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = uT + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	uU = Fv
gN:
	kJ = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if uV <= 1073741823 {
		kM = kJ
		u1 = uV
		u2 = ij
		goto c1
	}
	eB = kJ
	eC = ij
c2:
	u3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u3 {
		a9 = eB
		bw = eC
		goto C
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u4
	if u4 == 0 {
		va = eB
		vb = r
		vc = eC
		goto c3
	}
	a9 = eB
	bw = eC
C:
	if ay == 0 {
		goto aq
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vd {
		goto aq
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ve
	if ve != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if ax == 0 {
		goto ar
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < vf {
		goto ar
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = vg
	if vg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	FG = m.G5
	if a9 == FG {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	FH = m.Env.PyDict_SetItem(m, A, bw, a9)
	a = m.M
	if FH == 0 {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	il = 0
	eE = u
	eF = 1138
	eG = il
	eH = il
	eI = il
	eJ = il
	eK = a9
	eL = bw
	goto q
c4:
	if 1073741823 < kA {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	uj = kA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uj
	if uj != 0 {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	u = ie
	ii = ig
	ew = ih
	goto A
gO:
	E6 = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(E6)+112))
	if ui != 0 {
		goto gP
	}
	kz = 0
	vq = id
	vr = dm
	vs = kz
	vt = Q
	vu = kz
	vv = kz
	goto aY
gQ:
	ub = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E4 = m.G12
	if ub == E4 {
		goto gR
	}
	E5 = m.G29
	if ub != E5 {
		goto gS
	}
gR:
	uc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uc <= 1073741823 {
		goto gT
	}
	u = Q
	ii = 0
	ew = 0
	goto A
gF:
	dm = 1139
	Q = Fn1165(m, c, l)
	a = m.M
	if Q != 0 {
		goto gQ
	}
	t9 = dm
	goto gG
gS:
	id = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if id != 0 {
		goto gO
	}
	uf = dm
	ug = 0
	uh = Q
	goto gH
gT:
	ud = uc + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ud
	ue = 0
	ie = Q
	kA = ud
	ig = ue
	ih = ue
	goto c4
gP:
	E7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ie = id
	kA = E7
	ig = -1
	ih = ui
	goto c4
B:
	us = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < us {
		goto c5
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ut
	if ut != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c5:
	Fn924(m, ax)
	a = m.M
	Fn924(m, ay)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Fe == 0 {
		kO = A
		goto aX
	}
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[56])))
	an = Fn944(m, Fg)
	a = m.M
	if an != 0 {
		goto gU
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gI:
	up = m.T0[ew].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if up != 0 {
		kI = bu
		r = up
		goto gK
	}
	uq = m.Env.PyErr_Occurred(m)
	a = m.M
	if uq == 0 {
		goto B
	}
	Fb = m.G30
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	Fd = Fn981(m, uq, Fc)
	a = m.M
	if Fd != 0 {
		goto gV
	}
	ur = 0
	vm = ur
	vn = ur
	goto aZ
cY:
	*(*int32)(unsafe.Add(a, uint32(kD))) = uo + 1
	kE = kD
	goto cZ
gJ:
	if ul <= bu {
		goto B
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u+16+bu<<2)))
	un = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < un {
		kE = kC
		goto cZ
	}
	uo = un
	kD = kC
	goto cY
gV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
gU:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[57])))
	b2 = Fn944(m, Fi)
	a = m.M
	if b2 == 0 {
		dC = A
		dD = b
		dE = c
		dF = 1143
		dG = d
		dH = n
		dI = 0
		dJ = an
		dK = f
		dL = q
		dM = l
		dN = g
		goto N
	}
	uu = 1143
	bv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bv == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = 0
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	Fj = m.G50
	uv = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if 1073741823 < uv {
		goto gW
	}
	Fk = m.G50
	*(*int32)(unsafe.Add(a, uint32(Fk))) = uv + 1
gW:
	Fl = m.G50
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = Fl
	Fm = m.G8
	uw = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < uw {
		goto gX
	}
	Fn = m.G8
	*(*int32)(unsafe.Add(a, uint32(Fn))) = uw + 1
gX:
	Fo = m.G8
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = Fo
	ex = Fn946(m, b2, bv)
	a = m.M
	if ex == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = bv
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ux {
		goto c6
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = uy
	if uy != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c6:
	uz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < uz {
		goto c7
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = uA
	if uA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
c7:
	Fp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Fq = m.G28
	if Fp == Fq {
		goto gY
	}
	uF = -2147483646
	kH = 0
	ey = an
	uG = b + 308
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ex
	ez = Fn966(m, ey, uG, uF)
	a = m.M
	Fn924(m, kH)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < uH {
		goto c8
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = uI
	if uI != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
c8:
	uJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < uJ {
		goto c9
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = uK
	if uK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
c9:
	if ez != 0 {
		goto g0
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gY:
	kF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < uB {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = uB + 1
g1:
	uC = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < uC {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = uC + 1
g2:
	uD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < uD {
		goto da
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = uE
	if uE != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
da:
	uF = 3
	kH = kG
	ey = kF
	uG = b + 304
	goto gZ
g0:
	uL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
db:
	dn = m.Env.PyDict_Copy(m, A)
	a = m.M
	if dn == 0 {
		F = b
		G = c
		H = A
		I = 1144
		J = d
		K = ez
		L = f
		N = q
		O = l
		P = g
		goto c
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[58])))
	uN = Fn986(m, ez, Fs, dn)
	a = m.M
	if uN == 0 {
		do = 0
		az = do
		aA = A
		aB = 1144
		aC = d
		aD = ez
		aE = do
		aF = do
		aG = do
		aH = do
		aI = do
		aJ = f
		aK = dn
		aL = q
		aM = l
		aN = g
		goto f
	}
	uO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uO {
		goto dc
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = uP
	if uP != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dc:
	aO = uN
	aP = b
	aQ = c
	aR = A
	aS = d
	aT = ez
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
c3:
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
	a9 = va
	bw = vc
	goto C
gM:
	R = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if R != 0 {
		goto g3
	}
	im = 0
	goto t
c1:
	*(*int32)(unsafe.Add(a, uint32(kM))) = u1 + 1
	eB = kM
	eC = u2
	goto c2
g4:
	ik = *(*int32)(unsafe.Add(a, uint32(r)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uZ {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = uZ + 1
g5:
	kL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	u0 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741824 <= u0 {
		eB = kL
		eC = ik
		goto c2
	}
	kM = kL
	u1 = u0
	u2 = ik
	goto c1
c0:
	if eA < 3 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Fw = m.G1
	Fx = m.G35
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = m.Env.PyErr_Format(m, Fy, Fw+102482, b+16)
	a = m.M
	im = 0
	goto t
gL:
	uW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uW == 2 {
		goto g4
	}
	eA = uW
	goto c0
g6:
	kK = 0
	if eA < kK {
		im = kK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	uX = m.G1
	if eA == 1 {
		goto g7
	}
	uY = 21592
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = uX + uY
	FA = m.G35
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	FC = m.Env.PyErr_Format(m, FB, uX+44210, b+32)
	a = m.M
	im = kK
	goto t
g7:
	uY = 102944
	goto g8
g3:
	u5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u5 {
		goto dd
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u6
	if u6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dd:
	FD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(FD)+112))
	b3 = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if b3 == 0 {
		vh = 0
		goto a0
	}
	eD = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if eD == 0 {
		vh = 1
		goto a0
	}
	u7 = 0
	FE = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	FF = Fn1103(m, FE, 2)
	a = m.M
	if !(u7 <= FF) {
		eE = u
		eF = dm
		eG = b3
		eH = u7
		eI = eD
		eJ = R
		eK = ax
		eL = ay
		goto q
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < u8 {
		a9 = eD
		bw = b3
		goto C
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = u9
	if u9 != 0 {
		a9 = eD
		bw = b3
		goto C
	}
	va = eD
	vb = R
	vc = b3
	goto c3
dv:
	vl = 102944
	goto dw
}
func Fn1770(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+869 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+874388+g<<2+1548))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, q8, c, hi, q9, eB, ra, b0, hj, hk, rb, rc, rd, eC, eD, hl int32
	var aX, re, hm, rf, hn, rg, rh, W, ho, hp, hq, ri, rj, eE, eF, hr int32
	var hs, ht, hu, bv, b1, hv, hw, rk, rl, hx, rm, hy, hz, hA, hB, c1 int32
	var hC, hD, hE, hF, rn, eG, ro, b2, hG, hH, rp, rq, rr, hI, X, rs int32
	var rt, eH, eI, hJ, hK, hL, hM, b3, bw, hN, hO, hP, ru, hQ, hR, hS int32
	var hT, hU, aY, rv, rw, rx, ry, z, hV, rz, hW, c2, hX, hY, eJ, c3 int32
	var rA, rB, A, rC, c4, hZ, b4, rD, rE, rF, eK, h0, rG, rH, h1, rI int32
	var rJ, rK, rL, rM, rN, eL, eM, h2, h3, h4, h5, eN, h6, b5, h7, rO int32
	var rP, eO, h8, h9, ia, ib, ic, id, c5, eP, ie, ig, ih, rQ, c6, ii int32
	var rR, b6, ij, rS, rT, eQ, c7, ik, aw, aZ, il, im, in, rU, io, b7 int32
	var u, ip, c8, eR, f, b8, b, rV, iq, b9, ca, v, r, rW, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, ir, r9, sa, d, is, it int32
	var iu, eS, iv, sb, g, iw, ix, ax, iy, sc, sd, bx, eT, iz, iA, iB int32
	var se, sf, sg, sh, si, sj, sk, sl, iC, iD, sm, by, eU, eV, iE, iF int32
	var a0, sn, eW, a1, so, iG, eX, iH, eY, iI, sp, a2, n, s, iJ, sq int32
	var eZ, sr, cb, iK, iL, ss, st, su, e0, ay, sv, sw, c9, e1, iM, iN int32
	var iO, iP, cc, bz, iQ, iR, iS, i, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, sx, e2, sy, cd, i2, i3, sz, sA, sB, i4, Y, sC, i5, sD, i6 int32
	var sE, sF, B, da, i7, i8, i9, sG, ja, sH, jb, sI, sJ, bA, sK, sL int32
	var db, e3, jc, jd, je, jf, jg, ce, jh, ji, jj, C, dc, jk, jl, jm int32
	var jn, jo, jp, bB, sM, sN, sO, sP, jq, jr, e4, e5, sQ, a3, az, sR int32
	var js, sS, sT, sU, sV, sW, e6, jt, e7, ju, sX, jv, e8, jw, sY, sZ int32
	var e9, jx, jy, dd, jz, jA, jB, de, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, df, s0, s1, aA, s2, jM, s3, jN, s4, s5, a4, jO, jP, jQ int32
	var jR, jS, s6, jT, s7, jU, s8, s9, fa, ta, jV, jW, fb, dg, jX, a5 int32
	var tb, tc, Z, td, fc, te, jY, tf, tg, th, ti, a6, tj, tk, cf, cg int32
	var jZ, j0, fd, fe, j1, j2, ch, dh, a7, di, ci, j3, j4, j5, j6, j7 int32
	var bC, j8, j9, ka, tl, ff, tm, cj, kb, kc, tn, to, tp, kd, w, tq int32
	var tr, ts, tt, ke, kf, kg, kh, ki, tu, kj, kk, tv, tw, tx, kl, ty int32
	var km, fg, tz, kn, tA, ko, tB, tC, fh, kp, kq, bD, kr, ks, kt, ku int32
	var kv, kw, kx, ky, fi, fj, h, e, kz, fk, kA, kB, fl, kC, kD, tD int32
	var tE, tF, tG, kE, kF, kG, kH, kI, kJ, tH, fm, tI, ck, kK, kL, tJ int32
	var tK, tL, kM, aa, tM, tN, fn, cl, kN, kO, fo, fp, kP, kQ, a8, dj int32
	var dk, tO, kR, tP, dl, kS, kT, kU, kV, kW, a9, tQ, tR, tS, tT, kX int32
	var kY, tU, dm, kZ, k0, k1, k2, tV, fq, tW, cm, k3, k4, tX, tY, tZ int32
	var dn, fr, fs, do, t0, k5, t1, k6, t2, t3, o, bE, ft, k7, k8, fu int32
	var k9, t4, fv, t5, cn, la, lb, t6, t7, t8, lc, ab, t9, ld, ua, le int32
	var ub, uc, ac, lf, lg, ud, ue, bF, co, lh, li, fw, fx, lj, lk, ba int32
	var dp, dq, dr, ll, uf, ds, lm, ln, lo, lp, lq, ug, uh, ui, cp, cq int32
	var lr, ls, fy, fz, lt, lu, aB, bb, dt, du, uj, lv, uk, lw, lx, fA int32
	var ly, lz, lA, lB, lC, dv, lD, lE, fB, fC, fD, ul, lF, dw, fE, um int32
	var un, uo, lG, lH, up, uq, cr, dx, bc, ur, lI, lJ, bd, us, lK, lL int32
	var ut, uu, lM, lN, j, lO, uv, lP, lQ, lR, be, fF, lS, lT, fG, uw int32
	var aC, fH, ux, fI, fJ, lU, lV, lW, lX, cs, lY, lZ, fK, uy, l, dy int32
	var l3, l4, l5, l6, fL, l7, l8, ct, uz, fM, bf, uA, l9, fN, ma, fO int32
	var mb, uB, cu, cv, cw, cx, uC, fP, bg, uD, mc, fQ, md, fR, me, uE int32
	var bh, dz, bi, mf, fS, uF, mg, dA, fT, uG, uH, uI, mh, mi, uJ, uK int32
	var x, dB, mj, mk, dC, uL, ml, mm, bj, uM, mn, mo, fU, uN, uO, fV int32
	var mp, mq, mr, uP, uQ, dD, uR, ms, mt, bk, mu, mv, mw, dE, uS, fW int32
	var mx, uT, fX, cy, my, mz, fY, fZ, f0, mA, mB, aD, dF, dG, f1, uU int32
	var uV, mC, mD, f2, mE, mF, mG, mH, mI, mJ, cz, k, uW, uX, aE, mK int32
	var uY, uZ, u0, u1, dH, mL, u2, mM, dI, mN, mO, f3, p, u3, u4, mP int32
	var u5, u6, aF, u7, mQ, u8, mR, u9, va, bG, mS, mT, f4, vb, vc, f5 int32
	var cA, mU, mV, f6, f7, f8, mW, mX, cB, dJ, dK, vd, ve, mY, mZ, f9 int32
	var m0, m1, ga, dL, m2, m3, m4, vf, vg, vh, dM, m5, vi, vj, D, vk int32
	var vl, vm, vn, m6, m7, vo, vp, m8, m9, na, nb, nc, nd, vq, vr, E int32
	var vs, vt, vu, vv, ne, nf, ng, nh, ni, nj, vw, vx, F, vy, vz, vA int32
	var vB, nk, nl, vC, vD, aG, gb, vE, vF, vG, vH, nm, nn, vI, dN, no int32
	var np, nq, dO, vJ, vK, nr, vL, vM, ns, dP, vN, vO, ad, nt, nu, nv int32
	var nw, nx, gc, ny, gd, nz, nA, nB, nC, ge, vP, vQ, gf, cC, nD, nE int32
	var gg, gh, gi, nF, nG, cD, dQ, dR, dS, vR, vS, nH, nI, nJ, gj, nK int32
	var nL, dT, dU, nM, nN, nO, gk, gl, gm, nP, nQ, nR, G, gn, vT, vU int32
	var cE, vV, vW, gp, gq, nS, nT, gr, gs, gt, nU, nV, dV, dW, vX, vY int32
	var nW, dX, vZ, gu, nX, nY, nZ, n0, n1, n2, v0, v1, v2, v3, aH, v4 int32
	var v5, dY, cF, n3, dZ, n4, bH, n5, n6, v6, v7, cG, v8, n7, n8, v9 int32
	var wa, gv, d0, n9, oa, ob, wb, wc, wd, we, wf, aI, oc, wg, wh, wi int32
	var wj, d1, od, wk, oe, d2, of, og, q, wl, wm, aJ, wn, wo, wp, gw int32
	var cH, oh, oi, gx, gy, oj, ok, bl, d3, d4, wq, gz, wr, ws, ol, om int32
	var d5, on, oo, op, wt, wu, wv, oq, H, ww, wx, cI, gA, or, d6, os int32
	var ot, ou, wy, wz, cJ, wA, wB, ov, ow, wC, wD, gB, d7, ox, oy, oz int32
	var cK, oA, wE, wF, wG, cL, oB, wH, wI, cM, oC, oD, oE, oF, oG, gC int32
	var wJ, wK, d8, oH, oI, oJ, oK, d9, wL, I, wM, wN, ea, gD, oL, eb int32
	var oM, ec, oN, oO, wO, wP, cN, wQ, wR, oP, oQ, wS, wT, gE, ed, oR int32
	var oS, oT, oU, oV, bm, wU, wV, wW, gF, wX, wY, ae, oW, wZ, w0, gG int32
	var bI, oX, oY, gH, gI, oZ, o0, ee, bn, ef, w1, gJ, w2, w3, o1, o2 int32
	var eg, eh, o3, o4, ei, w4, w5, w6, bJ, bK, bL, bM, bN, w7, w8, w9 int32
	var bo, bp, o5, aK, aL, aM, aN, xa, ej, xb, xc, o6, xd, gK, xe, cO int32
	var ek, J, o7, o8, o9, pa, xf, xg, xh, xi, xj, gL, pb, pc, pd, xk int32
	var xl, xm, gM, xn, xo, xp, xq, gN, xr, xs, xt, xu, cP, pe, xv, xw int32
	var cQ, pf, pg, ph, pi, pj, pk, xx, xy, el, pl, pm, pn, po, cR, cS int32
	var em, pp, pq, cT, gO, pr, en, ps, pt, pu, pv, pw, eo, px, py, pz int32
	var pA, xz, pB, aO, K, xA, pC, xB, xC, xD, xE, xF, pD, gP, pE, gQ int32
	var gR, pF, pG, gS, pH, xG, cU, pI, xH, gT, pJ, bq, pK, ep, xI, xJ int32
	var aP, xK, pL, xL, pM, xM, xN, y, pN, pO, pP, xO, xP, eq, L, pQ int32
	var gU, pR, pS, pT, xQ, xR, xS, xT, pU, pV, pW, pX, pY, gV, xU, pZ int32
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, er, br, cV, x6, x7 int32
	var cW, p0, p1, gW, x8, x9, cX, p2, p3, cY, p4, p5, ya, yb, yc, es int32
	var aQ, aR, gX, gY, gZ, p6, p7, p8, p9, et, bs, qa, qb, yd, ye, yf int32
	var yg, yh, yi, bO, g0, qc, eu, qd, qe, qf, qg, qh, qi, yj, bt, yk int32
	var yl, qj, ym, g1, yn, cZ, af, qk, ql, qm, qn, yo, yp, yq, yr, ys int32
	var g2, qo, qp, yt, yu, yv, g3, g4, g5, qq, yw, g6, yx, bP, bQ, qr int32
	var aS, aT, qs, g7, ev, ew, c0, qt, g8, g9, qu, ag, ah, ai, aj, ak int32
	var al, qv, ex, qw, qx, qy, qz, qA, qB, qC, ha, hb, hc, hd, he, hf int32
	var hg, N, O, P, Q, R, S, T, U, V, qD, qE, qF, hh, qG, aU int32
	var aV, aW, bu, am, an, bR, ao, bS, ap, bT, bU, bV, bW, bX, ey, qH int32
	var qI, qJ, qK, ez, qL, qM, qN, qO, eA, qP, qQ, qR, qS, qT, bY, bZ int32
	var aq, ar, as, at, au, av, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int32
	var q4, q5 int32
	var yy, yz, q6, q7 int64
	var yA, yB float64
	_ = rL
	t = 0
	q8 = m.G0
	c = q8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	hi = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[60])))
	eB = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[61])))
	ra = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q9, eB, ra)
	a = m.M
	if b0 == t {
		goto c2
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hj {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hj + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b0
	aX = b0
c4:
	re = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[62])))
	rf = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(rf)+72))
	if hn == 0 {
		goto c5
	}
	rg = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, aX, hm)
	a = m.M
	W = rg
c6:
	ho = 290
	if W == 0 {
		hh = ho
		goto A
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hp {
		goto aQ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hq
	if hq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	ri = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rj = m.G28
	if ri == rj {
		goto c7
	}
	bv = 0
	b1 = W
	hv = -2147483645
	hw = c + 16 | 4
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rl
	hx = 0
	rm = Fn4448(m, b1, hw, hv, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rm
	if bv == hx {
		goto B
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hy {
		goto B
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hz
	if hz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
B:
	hA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hA {
		goto aR
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hB
	if hB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if c1 == 0 {
		hh = ho
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hC {
		goto aS
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hD
	if hD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aS:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hE
	hF = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[60])))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[64])))
	ro = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, rn, eG, ro)
	a = m.M
	if b2 == hE {
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hG {
		X = b2
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hG + 1
	X = b2
aT:
	rs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	rt = m.G28
	if rs == rt {
		goto da
	}
	b3 = X
	bw = 0
	hN = -2147483646
	hO = c + 20
db:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	hP = 0
	ru = Fn4448(m, b3, hO, hN, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ru
	if bw == hP {
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hQ {
		goto C
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hR
	if hR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	hS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aU:
	hU = 292
	aY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aY == 0 {
		hh = hU
		goto A
	}
	rv = m.G23
	if aY == rv {
		goto aV
	}
	rw = m.G24
	if aY == rw {
		goto aV
	}
	rx = m.G5
	if aY != rx {
		goto dc
	}
aV:
	ry = m.G23
	hW = base.B2i32(aY != ry)
	c2 = aY
dd:
	hX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aW:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eJ
	if hW != 0 {
		goto de
	}
	c3 = 293
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[65])))
	A = Fn4427(m, rB)
	a = m.M
	if A == 0 {
		qE = eJ
		goto aX
	}
	rC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[66])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hZ + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4
	b4 = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[67])))
	rF = m.Env.PyObject_VectorcallMethod(m, rE, c+16, int32(-2147483645), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = rF
	Fn4405(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b4
	eK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if eK == b4 {
		aU = b4
		aV = c3
		aW = A
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	rG = m.G11
	if h0 == rG {
		goto aY
	}
	rH = m.G5
	if eK == rH {
		goto aY
	}
	h1 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = h1 + 21735
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rI
	rJ = m.G15
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_Format(m, rK, h1+21363, c)
	a = m.M
	aU = b4
	aV = c3
	aW = A
d:
	bu = 0
	am = c
	an = bu
	bR = bu
	ao = aU
	bS = aV
	ap = aW
	bT = bu
	bU = bu
	bV = bu
	bW = bu
	bX = bu
j:
	ey = *(*int32)(unsafe.Add(a, uint32(am)+76))
	if ey == 0 {
		goto D
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qH {
		goto D
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qI
	if qI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qJ {
		goto E
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qK
	if qK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	ez = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if ez == 0 {
		goto F
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qL {
		goto F
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qM
	if qM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
F:
	if ap == 0 {
		goto G
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qN {
		goto G
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qO
	if qO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	eA = *(*int32)(unsafe.Add(a, uint32(am)+68))
	if eA == 0 {
		goto H
	}
	qP = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qP {
		goto H
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qQ
	if qQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
H:
	if ao == 0 {
		goto I
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qR {
		goto I
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qS
	if qS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	qT = m.G1
	Fn4423(m, qT+58210, bS, qT+2220)
	a = m.M
	bY = 0
	bZ = am
	aq = bR
	ar = bT
	as = bU
	at = bV
	au = bW
	av = bX
k:
	if av == 0 {
		goto J
	}
	qU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qU {
		goto J
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qV
	if qV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ar == 0 {
		goto K
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qW {
		goto K
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qX
	if qX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	if as == 0 {
		goto L
	}
	qY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qY {
		goto L
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qZ
	if qZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if au == 0 {
		goto M
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q0 {
		goto M
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = q1
	if q1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	if aq == 0 {
		goto N
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < q2 {
		goto N
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q3
	if q3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	if at == 0 {
		goto O
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < q4 {
		goto O
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = q5
	if q5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	m.G0 = bZ + 80
	return bY
c2:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto aZ
	}
	rb = m.G17
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_GivenExceptionMatches(m, hk, rc)
	a = m.M
	if rd != 0 {
		goto dg
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eC
	aU = eC
	aV = 290
	aW = eC
	goto d
aZ:
	eD = Fn4447(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eD
	if eD != 0 {
		aX = eD
		goto c4
	}
	hl = 0
	aU = hl
	aV = 290
	aW = hl
	goto d
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
c5:
	rh = m.Env.PyObject_GetAttr(m, aX, hm)
	a = m.M
	W = rh
	goto c6
A:
	qG = 0
	aU = qG
	aV = hh
	aW = qG
	goto d
c7:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hr + 1
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hs {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hs + 1
di:
	ht = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ht {
		goto a0
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hu
	if hu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a0:
	bv = eF
	b1 = eE
	hv = 4
	hw = c + 16
	goto c8
a1:
	qF = 0
	aU = qF
	aV = 292
	aW = qF
	goto d
c9:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto dj
	}
	rp = m.G17
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, hH, rq)
	a = m.M
	if rr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	hI = Fn4447(m, eG)
	a = m.M
	if hI == 0 {
		goto a1
	}
	X = hI
	goto aT
da:
	eH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hJ + 1
dk:
	hK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hK {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hK + 1
dl:
	hL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hL {
		goto a2
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hM
	if hM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	b3 = eH
	bw = eI
	hN = 3
	hO = c + 16
	goto db
dc:
	z = 0
	hV = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if hV < z {
		am = c
		an = z
		bR = z
		ao = z
		bS = hU
		ap = z
		bT = z
		bU = z
		bV = z
		bW = z
		bX = z
		goto j
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hW = base.B2i32(hV == 0)
	c2 = rz
	goto dd
aX:
	aU = qE
	aV = c3
	aW = 0
	goto d
de:
	rQ = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[68])))
	ii = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ii <= 1073741823 {
		goto dm
	}
	eQ = c6
	c7 = c6
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eQ
	ik = 296
	aw = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto dn
	}
	aZ = 0
	am = c
	an = aZ
	bR = aZ
	ao = eJ
	bS = ik
	ap = aZ
	bT = aZ
	bU = aZ
	bV = aZ
	bW = aZ
	bX = c7
	goto j
aY:
	rM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	rN = m.G28
	if rM == rN {
		goto do
	}
	eN = 0
	h6 = c + 20
	b5 = A
	h7 = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eN
	rO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rO
	rP = Fn4448(m, b5, h6, h7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rP
	Fn4405(m, eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h8 {
		goto a4
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = h9
	if h9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a4:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ib {
		goto a5
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ic
	if ic != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a5:
	id = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if id == 0 {
		qE = ia
		goto aX
	}
	c5 = 0
	Fn4477(m, id, c5, c5, c5)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ie = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < ie {
		goto a6
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ig
	if ig != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
a6:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ih
	aU = c5
	aV = c3
	aW = ih
	goto d
do:
	eL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < h2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = h2 + 1
dq:
	h3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < h3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = h3 + 1
dr:
	h4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h4 {
		goto a7
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h5
	if h5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	eN = eM
	h6 = c + 16
	b5 = eL
	h7 = 2
	goto dp
dm:
	*(*int32)(unsafe.Add(a, uint32(c6))) = ii + 1
	rR = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[68])))
	ij = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(ij <= 1073741823) {
		eQ = b6
		c7 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ij + 1
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[68])))
	eQ = rT
	c7 = b6
	goto a3
dn:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < il {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = il + 1
ds:
	im = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(im))) = l0
	in = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < in {
		io = im
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = in + 1
	rU = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	io = rU
dt:
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aw
	b7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b7 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7 + 1
	if b7 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	u = c + 20
	ip = c + 16 | 4
	c8 = 0
	eR = l0
	f = l1
	b8 = l2
	b = c
	rV = ik
	iq = c8
	b9 = c8
	ca = c8
	v = c8
	r = c7
	rW = u
	rX = u
	rY = u
	rZ = u
	r0 = u
	r1 = u
	r2 = u
	r3 = u
	r4 = ip
	r5 = u
	r6 = u
	r7 = ip
	r8 = u
	ir = 1
du:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+12))
	d = *(*int32)(unsafe.Add(a, uint32(sa+iq<<2)))
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < is {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = is + 1
dv:
	if ca == 0 {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iv = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iv {
		g = eS
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iv + 1
	sb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = sb
dw:
	if b9 == 0 {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iy = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	sc = m.G25
	sd = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[69])))
	if iy != sc {
		goto dx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if eT&1 == 0 {
		goto dy
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iz {
		eU = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iz + 1
	eU = bx
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iE = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iE {
		goto a9
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = iF
	if iF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eU
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eW = sn
dz:
	a1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if a1 == 0 {
		goto dA
	}
	so = m.G5
	if a1 != so {
		goto dB
	}
dA:
	iG = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if iG != 0 {
		eW = iG
		goto dz
	}
	eX = 0
	a2 = eX
	n = eX
	s = eX
dC:
	iJ = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[60])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[70])))
	sr = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, sq, eZ, sr)
	a = m.M
	if cb == 0 {
		goto dD
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iK {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = iK + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	ay = cb
dF:
	sv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	sw = m.G28
	if sv == sw {
		goto dG
	}
	cc = ay
	bz = 0
	iQ = rW
	iR = -2147483647
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	iS = 0
	i = Fn4448(m, cc, iQ, iR, iS)
	a = m.M
	if bz == iS {
		goto S
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iT {
		goto S
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iU
	if iU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	iV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iV {
		goto ba
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iW
	if iW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ba:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX
	if i == iX {
		goto T
	}
	if v == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i0
	i1 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[60])))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[71])))
	sy = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sx, e2, sy)
	a = m.M
	if cd == i0 {
		goto dI
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i2 {
		Y = cd
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = i2 + 1
	Y = cd
bb:
	sC = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[72])))
	sD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if i6 == 0 {
		goto dJ
	}
	sE = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Y, i5)
	a = m.M
	B = sE
dK:
	da = 304
	if B != 0 {
		goto dL
	}
	i7 = 0
	ag = Y
	ah = i7
	ai = i7
	aj = i
	ak = d
	al = da
b:
	qv = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = a2
	if ex == 0 {
		goto V
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qw {
		goto V
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = qx
	if qx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
V:
	if n == 0 {
		goto W
	}
	qy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qy {
		goto W
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qz
	if qz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	qA = 0
	if s == qA {
		goto X
	}
	qB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qB {
		goto X
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qC
	if qC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	am = b
	an = ag
	bR = 0
	ao = ah
	bS = al
	ap = ai
	bT = g
	bU = ak
	bV = qA
	bW = aj
	bX = r
	goto j
a:
	qD = 0
	am = N
	an = O
	bR = qD
	ao = P
	bS = Q
	ap = R
	bT = S
	bU = T
	bV = qD
	bW = U
	bX = V
	goto j
Y:
	hg = 0
	N = ha
	O = hg
	P = hg
	Q = hb
	R = hg
	S = hc
	T = hd
	U = he
	V = hf
	goto a
Z:
	qu = 0
	ag = qu
	ah = g8
	ai = qu
	aj = i
	ak = d
	al = g9
	goto b
bc:
	g8 = 0
	g9 = 304
	goto Z
l:
	qt = 0
	ag = qt
	ah = qt
	ai = bB
	aj = i
	ak = d
	al = c0
	goto b
s:
	ag = 0
	ah = ev
	ai = ew
	aj = i
	ak = a5
	al = 306
	goto b
aa:
	ev = g7
	ew = 0
	goto s
bd:
	c0 = 307
	goto l
dM:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kA = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < kA {
		goto be
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = kB
	if kB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kC {
		goto bf
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kD
	if kD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	tD = m.G23
	if b8 == tD {
		goto bg
	}
	tE = m.G24
	if b8 == tE {
		goto bg
	}
	tF = m.G5
	if b8 != tF {
		goto dN
	}
bg:
	tG = m.G23
	kH = base.B2i32(b8 == tG)
dO:
	if kH != 0 {
		goto bh
	}
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[60])))
	fm = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[73])))
	tI = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, tH, fm, tI)
	a = m.M
	if ck == kI {
		goto dP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kK {
		aa = ck
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kK + 1
	aa = ck
bi:
	tM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tN = m.G28
	if tM == tN {
		goto dQ
	}
	a8 = aa
	dj = -2147483647
	dk = rZ
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	tO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tO
	kR = 0
	tP = Fn4448(m, a8, dk, dj, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tP
	dl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dl == kR {
		goto ac
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kS {
		goto ac
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kT
	if kT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bj:
	kW = 310
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 == 0 {
		ha = b
		hb = kW
		hc = g
		hd = d
		he = h
		hf = e
		goto Y
	}
	tQ = m.G23
	if a9 == tQ {
		goto bk
	}
	tR = m.G24
	if a9 == tR {
		goto bk
	}
	tS = m.G5
	if a9 != tS {
		goto dR
	}
bk:
	tT = m.G23
	dm = a9
	kZ = base.B2i32(a9 != tT)
dS:
	k0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < k0 {
		goto bl
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = k1
	if k1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if kZ != 0 {
		goto bh
	}
	k2 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[60])))
	fq = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[74])))
	tW = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tV, fq, tW)
	a = m.M
	if cm == 0 {
		goto dT
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < k3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = k3 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	do = cm
dV:
	t0 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[75])))
	t1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if k6 == 0 {
		goto dW
	}
	t2 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, do, k5)
	a = m.M
	o = t2
dX:
	bE = 311
	if o == 0 {
		ha = b
		hb = bE
		hc = g
		hd = d
		he = h
		hf = e
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k7 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < k7 {
		goto bm
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = k8
	if k8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bm:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fu
	k9 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[60])))
	fv = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[74])))
	t5 = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, t4, fv, t5)
	a = m.M
	if cn == fu {
		goto dY
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < la {
		ab = cn
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = la + 1
	ab = cn
bn:
	t9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[76])))
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	le = *(*int32)(unsafe.Add(a, uint32(ua)+72))
	if le == 0 {
		goto dZ
	}
	ub = m.T0[le].(func(*base.Module, int32, int32) int32)(m, ab, ld)
	a = m.M
	ac = ub
d0:
	if ac != 0 {
		goto d1
	}
	N = b
	O = ab
	P = o
	Q = bE
	R = 0
	S = g
	T = d
	U = h
	V = e
	goto a
m:
	if by == 0 {
		ha = b
		hb = rV
		hc = g
		hd = d
		he = v
		hf = r
		goto Y
	}
	eU = by
	goto a8
d2:
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if iA != 0 {
		goto d3
	}
	iD = iC
d4:
	sm = m.Env.PyLong_FromLong(m, iD+1)
	a = m.M
	by = sm
	goto m
dx:
	sj = m.G22
	if iy != sj {
		goto d5
	}
	yA = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	sk = m.Env.PyFloat_FromDouble(m, base.F64_add(yA, float64(1)))
	a = m.M
	by = sk
	goto m
dy:
	iA = eT & 2
	iB = int32(uint32(eT) >> 3)
	if iB == 1 {
		goto d2
	}
	if iB != 2 {
		goto d6
	}
	yy = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+16)))
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+12)))
	q6 = yy<<30 | yz
	if iA != 0 {
		goto d7
	}
	q7 = q6
d8:
	se = m.Env.PyLong_FromLongLong(m, q7+1)
	a = m.M
	by = se
	goto m
d6:
	sf = m.G25
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+48))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, ax, bx)
	a = m.M
	by = si
	goto m
d7:
	q7 = 0 - q6
	goto d8
d5:
	sl = m.Env.PyNumber_Add(m, ax, bx)
	a = m.M
	by = sl
	goto m
d3:
	iD = 0 - iC
	goto d4
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iH {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = iH + 1
d9:
	eY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iI {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iI + 1
ea:
	sp = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	a2 = a1
	n = eY
	s = sp
	goto dC
n:
	kz = 1
	if ir&kz != 0 {
		iq = kz
		b9 = g
		ca = d
		v = h
		r = e
		ir = 0
		goto du
	}
	goto dM
ad:
	h = fi
	e = fj
	goto n
bo:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fi = kx
	fj = ky
	goto ad
bp:
	jK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bq:
	if jJ == 0 {
		goto eb
	}
	df = 305
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[74])))
	aA = Fn4427(m, s1)
	a = m.M
	if aA == 0 {
		c0 = df
		goto l
	}
	s2 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[77])))
	s3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if jN == 0 {
		goto ec
	}
	s4 = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, aA, jM)
	a = m.M
	a4 = s4
ed:
	if a4 != 0 {
		goto ee
	}
	ag = 0
	ah = aA
	ai = bB
	aj = i
	ak = d
	al = df
	goto b
T:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	sQ = m.G55
	if e5 == e4 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	az = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if a3 != az {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = 0
	dd = e5
eg:
	jz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jz {
		goto ae
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jA
	if jA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ae:
	jB = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	de = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = a2
	if de == 0 {
		goto af
	}
	jC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jC {
		goto af
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jD
	if jD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
af:
	if n == 0 {
		goto ag
	}
	jE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jE {
		goto ag
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jF
	if jF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if s == 0 {
		h = v
		e = r
		goto n
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		h = v
		e = r
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH == 0 {
		kx = v
		ky = r
		goto bo
	}
	h = v
	e = r
	goto n
dD:
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto eh
	}
	ss = m.G17
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_GivenExceptionMatches(m, iL, st)
	a = m.M
	if su == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	e0 = Fn4447(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	if e0 == 0 {
		goto T
	}
	ay = e0
	goto dF
dG:
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iM {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = iM + 1
ei:
	iN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iN {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iN + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	iO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iO {
		goto br
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iP
	if iP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
br:
	cc = c9
	bz = e1
	iQ = b + 16
	iR = 2
	goto dH
dI:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto ek
	}
	sz = m.G17
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, i3, sA)
	a = m.M
	if sB == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	i4 = Fn4447(m, e2)
	a = m.M
	if i4 == 0 {
		goto bc
	}
	Y = i4
	goto bb
dJ:
	sF = m.Env.PyObject_GetAttr(m, Y, i5)
	a = m.M
	B = sF
	goto dK
dL:
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i8 {
		goto bs
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i9
	if i9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bs:
	sG = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[78])))
	sH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if jb == 0 {
		goto el
	}
	sI = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, i, ja)
	a = m.M
	bA = sI
em:
	if bA == 0 {
		g8 = B
		g9 = da
		goto Z
	}
	sK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sL = m.G28
	if sK == sL {
		goto en
	}
	jg = 0
	ce = B
	jh = -2147483647
	ji = rX
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jg
	jj = 0
	C = Fn4448(m, ce, ji, jh, jj)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc == jj {
		goto ah
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jk {
		goto ah
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jl
	if jl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jm {
		goto bt
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jn
	if jn != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bt:
	jo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jo {
		goto bu
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jp
	if jp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bu:
	bB = 0
	if C == bB {
		c0 = da
		goto l
	}
	sM = m.G23
	if C == sM {
		goto bv
	}
	sN = m.G24
	if C == sN {
		goto bv
	}
	sO = m.G5
	if C != sO {
		goto ep
	}
bv:
	sP = m.G23
	jJ = base.B2i32(C == sP)
	goto bp
el:
	sJ = m.Env.PyObject_GetAttr(m, i, ja)
	a = m.M
	bA = sJ
	goto em
en:
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jc {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jc + 1
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jd {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = jd + 1
er:
	je = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < je {
		goto bw
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jf
	if jf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bw:
	jg = db
	ce = e3
	jh = 2
	ji = b + 16
	goto eo
ep:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if jq <= jr {
		jJ = jr
		goto bp
	}
	ag = 0
	ah = jq
	ai = C
	aj = i
	ak = d
	al = da
	goto b
t:
	jI = 0
	ag = jI
	ah = e4
	ai = jI
	aj = v
	ak = d
	al = 298
	goto b
ef:
	sR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	js = *(*int32)(unsafe.Add(a, uint32(sR)+84))
	if js&67108864 == 0 {
		goto es
	}
	sS = Fn4445(m, a3, az)
	a = m.M
	e9 = sS
bx:
	if e9 == 0 {
		goto t
	}
by:
	jx = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = jy
	if jx == jy {
		goto ae
	}
	dd = jx
	goto eg
es:
	sT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+84))
	if -1 < sU {
		goto u
	}
	if -1 < js {
		goto u
	}
	sV = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if sV&1073741824 == 0 {
		goto u
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if sW&64 == 0 {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)+172))
	if e6 == 0 {
		goto et
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if jt < 1 {
		goto t
	}
	e7 = e6 + 16
	ju = jt
eu:
	sX = *(*int32)(unsafe.Add(a, uint32(e7)))
	if sX == az {
		goto by
	}
	jv = ju + -1
	if jv == 0 {
		goto t
	}
	e7 = e7 + 4
	ju = jv
	goto eu
u:
	sZ = m.Env.PyErr_GivenExceptionMatches(m, a3, az)
	a = m.M
	e9 = sZ
	goto bx
et:
	e8 = a3
ev:
	if e8 == 0 {
		goto ew
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e8)+128))
	if jw != az {
		e8 = jw
		goto ev
	}
	goto by
ew:
	sY = m.G20
	e9 = base.B2i32(az == sY)
	goto bx
eb:
	ka = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[60])))
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[79])))
	tm = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, tl, ff, tm)
	a = m.M
	if cj == 0 {
		goto ex
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kb {
		w = cj
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kb + 1
	w = cj
bz:
	tq = m.G23
	if w == tq {
		goto bA
	}
	tr = m.G24
	if w == tr {
		goto bA
	}
	ts = m.G5
	if w != ts {
		goto ey
	}
bA:
	tt = m.G23
	kg = base.B2i32(w == tt)
ez:
	kh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kh {
		goto bB
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ki
	if ki != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	if kg == 0 {
		bD = r
		goto ai
	}
	tu = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[68])))
	if g == kj {
		goto eA
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tv = m.G25
	if kk != tv {
		goto eB
	}
	tw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fg = tw & 1
bC:
	if fg == 0 {
		bD = r
		goto ai
	}
eA:
	tz = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[80])))
	tA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if ko == 0 {
		goto eC
	}
	tB = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, i, kn)
	a = m.M
	fh = tB
eD:
	if fh != 0 {
		goto eE
	}
	c0 = 308
	goto l
ec:
	s5 = m.Env.PyObject_GetAttr(m, aA, jM)
	a = m.M
	a4 = s5
	goto ed
ee:
	jO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jO {
		goto bD
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jP
	if jP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bD:
	jQ = m.Env.PyObject_IsInstance(m, d, a4)
	a = m.M
	if jQ == -1 {
		ag = a4
		ah = 0
		ai = bB
		aj = i
		ak = d
		al = df
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jR {
		goto bE
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jS
	if jS != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bE:
	if jQ == 0 {
		goto eF
	}
	s6 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[81])))
	s7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if jU == 0 {
		goto eG
	}
	s8 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, d, jT)
	a = m.M
	fa = s8
eH:
	if fa == 0 {
		c0 = df
		goto l
	}
	ta = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = ta
	dg = fa
eI:
	if 1073741823 < fb {
		a5 = dg
		goto aj
	}
	jX = fb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jX
	if jX != 0 {
		a5 = dg
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a5 = dg
aj:
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[82])))
	Z = Fn4427(m, tc)
	a = m.M
	if Z != 0 {
		goto eJ
	}
	ev = 0
	ew = bB
	goto s
eF:
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if jV <= 1073741823 {
		goto eK
	}
	a5 = d
	goto aj
eG:
	s9 = m.Env.PyObject_GetAttr(m, d, jT)
	a = m.M
	fa = s9
	goto eH
eK:
	jW = jV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jW
	fb = jW
	dg = d
	goto eI
eJ:
	td = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[83])))
	te = m.G5
	if fc == te {
		goto eL
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(jY)+84))
	tg = m.G11
	if jY == tg {
		goto bF
	}
	if tf&268435456 == 0 {
		goto bF
	}
eL:
	th = m.Env.PyNumber_Remainder(m, fc, a5)
	a = m.M
	a6 = th
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	if a6 == 0 {
		ev = Z
		ew = bB
		goto s
	}
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G28
	if tj == tk {
		goto eN
	}
	ch = 0
	dh = -2147483647
	a7 = Z
	di = rY
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	ci = Fn4448(m, a7, di, dh, 0)
	a = m.M
	Fn4405(m, ch)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j3 {
		goto bG
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j4
	if j4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bG:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < j6 {
		goto bH
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = j7
	if j7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	if ci == 0 {
		g7 = j5
		goto aa
	}
	bC = 0
	Fn4477(m, ci, bC, bC, bC)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j8 {
		g7 = bC
		goto aa
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j9
	if j9 != 0 {
		g7 = bC
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	ev = bC
	ew = 0
	goto s
bF:
	ti = m.Env.PyUnicode_Format(m, fc, a5)
	a = m.M
	a6 = ti
	goto eM
eN:
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jZ + 1
eO:
	j0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j0 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j0 + 1
eP:
	fd = 2
	fe = b + 16
	j1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j1 {
		ch = cg
		dh = fd
		a7 = cf
		di = fe
		goto ak
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = j2
	if j2 != 0 {
		ch = cg
		dh = fd
		a7 = cf
		di = fe
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ch = cg
	dh = fd
	a7 = cf
	di = fe
	goto ak
ex:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto eQ
	}
	tn = m.G17
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, kc, to)
	a = m.M
	if tp == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	kd = Fn4447(m, ff)
	a = m.M
	if kd == 0 {
		goto bd
	}
	w = kd
	goto bz
ey:
	ke = 0
	kf = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ke <= kf {
		kg = kf
		goto ez
	}
	ag = 0
	ah = ke
	ai = w
	aj = i
	ak = d
	al = 307
	goto b
ai:
	if n == 0 {
		goto al
	}
	kr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kr {
		goto al
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ks
	if ks != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if a2 == 0 {
		goto am
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kt {
		goto am
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ku
	if ku != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	if s == 0 {
		fi = i
		fj = bD
		goto ad
	}
	kv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kv {
		fi = i
		fj = bD
		goto ad
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kw
	if kw != 0 {
		h = i
		e = bD
		goto n
	}
	kx = i
	ky = bD
	goto bo
eB:
	tx = m.G22
	if kk == tx {
		yB = *(*float64)(unsafe.Add(a, uint32(g)+8))
		fg = base.F64_eq(yB, float64(0))
		goto bC
	}
	kl = 0
	ty = m.Env.PyObject_RichCompare(m, g, kj, int32(2))
	a = m.M
	km = Fn4564(m, ty)
	a = m.M
	if kl <= km {
		fg = km
		goto bC
	}
	g8 = kl
	g9 = 307
	goto Z
eC:
	tC = m.Env.PyObject_GetAttr(m, i, kn)
	a = m.M
	fh = tC
	goto eD
eE:
	kp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kp {
		goto bI
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kq
	if kq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	bD = fh
	goto ai
dN:
	kE = 0
	kF = m.Env.PyObject_IsTrue(m, b8)
	a = m.M
	if kE <= kF {
		kH = kF
		goto dO
	}
	kG = 0
	N = b
	O = kG
	P = kE
	Q = 310
	R = kG
	S = g
	T = d
	U = h
	V = e
	goto a
c:
	qs = 0
	N = b
	O = qs
	P = aS
	Q = aT
	R = qs
	S = g
	T = d
	U = h
	V = e
	goto a
o:
	qr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qr {
		bY = f
		bZ = b
		aq = bP
		ar = g
		as = d
		at = bQ
		au = h
		av = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qr + 1
	bY = f
	bZ = b
	aq = bP
	ar = g
	as = d
	at = bQ
	au = h
	av = e
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fD = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ul
	lF = b + 20
	dw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[85])))
	fE = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	um = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[86])))
	if fE != um {
		goto eR
	}
	lG = 24
eS:
	lH = *(*int32)(unsafe.Add(a, uint32(dw+lG)))
	if lH == 0 {
		goto bJ
	}
	up = m.T0[lH].(func(*base.Module, int32, int32, int32, int32) int32)(m, dw, lF, -2147483646, 0)
	a = m.M
	cr = up
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	dx = 0
	bc = 313
	if cr == dx {
		aS = dx
		aT = bc
		goto c
	}
	ur = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[87])))
	bd = m.Env.X_PyType_Lookup(m, lI, lJ)
	a = m.M
	if bd == 0 {
		goto eU
	}
	us = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(us)+136))
	if lK != 0 {
		goto eV
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lL {
		j = bd
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = lL + 1
	j = bd
bK:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lO
	uv = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[88])))
	be = m.Env.X_PyType_Lookup(m, lQ, lR)
	a = m.M
	if be == lO {
		goto eW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fF)+136))
	if lS != 0 {
		goto eX
	}
	lT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lT {
		aC = be
		fH = fF
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lT + 1
	aC = be
	fH = fF
bL:
	ux = m.G28
	if fH == ux {
		goto eY
	}
	cs = aC
	lY = -2147483648
	lZ = r2
eZ:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fK
	uy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uy
	l = Fn4448(m, cs, lZ, lY, fK)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dy == fK {
		goto an
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < l3 {
		goto an
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = l4
	if l4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < l5 {
		goto bM
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = l6
	if l6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bM:
	if l == 0 {
		goto ao
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l7 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < l7 {
		goto bN
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = l8
	if l8 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ct = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	fM = uz
e0:
	bf = *(*int32)(unsafe.Add(a, uint32(fM)))
	if bf == 0 {
		goto e1
	}
	uA = m.G5
	if bf != uA {
		goto e2
	}
e1:
	l9 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if l9 != 0 {
		fM = l9
		goto e0
	}
	fN = 0
	cu = fN
	cv = fN
	cw = fN
e3:
	cx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	fP = uC
e4:
	bg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bg == 0 {
		goto e5
	}
	uD = m.G5
	if bg != uD {
		goto e6
	}
e5:
	mc = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if mc != 0 {
		fP = mc
		goto e4
	}
	fQ = 0
	bh = fQ
	dz = fQ
	bi = fQ
e7:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mf
	fS = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = uF
	mg = b + 20
	dA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[85])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[86])))
	if fT != uG {
		goto e8
	}
	mh = 24
e9:
	mi = *(*int32)(unsafe.Add(a, uint32(dA+mh)))
	if mi == 0 {
		goto bO
	}
	uJ = m.T0[mi].(func(*base.Module, int32, int32, int32, int32) int32)(m, dA, mg, -2147483646, 0)
	a = m.M
	x = uJ
fa:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB == 0 {
		goto ap
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mj {
		goto ap
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mk
	if mk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ap:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC
	if x == dC {
		cT = dC
		gO = dC
		goto fb
	}
	uL = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[87])))
	bj = m.Env.X_PyType_Lookup(m, ml, mm)
	a = m.M
	if bj == 0 {
		goto fc
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(uM)+136))
	if mn != 0 {
		goto fd
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mo {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = mo + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	dD = bj
ff:
	uR = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[88])))
	bk = m.Env.X_PyType_Lookup(m, ms, mt)
	a = m.M
	if bk == 0 {
		goto fg
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+136))
	if mv != 0 {
		goto fh
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mw {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = mw + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	fW = bk
	mx = mu
fj:
	uT = m.G28
	if mx == uT {
		goto fk
	}
	aD = 0
	dF = r3
	dG = -2147483648
aq:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	uU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uV = Fn4448(m, uU, dF, dG, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uV
	if aD == f1 {
		goto ar
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mC {
		goto ar
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mD
	if mD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mE {
		goto bP
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = mF
	if mF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bP:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if mH == mG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mI {
		goto bQ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mJ
	if mJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bQ:
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, cz, b+60, b+56, b+52)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[90])))
	aE = Fn4427(m, uX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	mK = 317
	if aE != 0 {
		goto fl
	}
	bo = 0
	bp = mK
h:
	o5 = 0
	aK = bo
	aL = o5
	aM = o5
	aN = bp
e:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, xa)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	Fn4405(m, aL)
	a = m.M
	Fn4405(m, aK)
	a = m.M
	Fn4405(m, ej)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	Fn4405(m, aM)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, xc)
	a = m.M
	o6 = m.G1
	Fn4423(m, o6+58210, aN, o6+2220)
	a = m.M
	Fn4424(m, cz, b+72, b+68, b+76)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xd
	gK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gK
	xe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xe
	cO = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if cO == ej {
		goto at
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = Fn4440(m, ek, cO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	o7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < o7 {
		goto bR
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = o8
	if o8 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < o9 {
		goto bS
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pa
	if pa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bS:
	if J == 0 {
		goto at
	}
	xf = m.G23
	if J == xf {
		goto bT
	}
	xg = m.G24
	if J == xg {
		goto bT
	}
	xh = m.G5
	if J != xh {
		goto fm
	}
bT:
	xi = m.G23
	gL = base.B2i32(J == xi)
fn:
	pb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pb {
		goto bU
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pc
	if pc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bU:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pd
	if gL < pd {
		goto at
	}
	if gL != 0 {
		goto fo
	}
	xk = m.Env.PyThreadState_Get(m)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4468(m, xk, xl, gK, xm)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gM
at:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4425(m, cz, xn, xo, xp)
	a = m.M
	cR = 0
	cS = k
v:
	em = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if em == 0 {
		goto au
	}
	pp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pp {
		goto au
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pq
	if pq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
au:
	cT = cR
	gO = cS
fb:
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pr
	en = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if en == pr {
		goto av
	}
	ps = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ps {
		goto av
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = pt
	if pt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
av:
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pu
	if cT == pu {
		goto aw
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pv {
		goto aw
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pw
	if pw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aw:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eo == 0 {
		goto ax
	}
	px = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < px {
		goto ax
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = py
	if py != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ax:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	xz = m.G62
	pB = 315
	if pA == pz {
		g0 = pB
		goto bV
	}
	aO = *(*int32)(unsafe.Add(a, uint32(pA)+4))
	K = *(*int32)(unsafe.Add(a, uint32(xz)))
	if aO == K {
		goto fp
	}
	xA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(xA)+84))
	if pC&67108864 == 0 {
		goto fq
	}
	xB = Fn4445(m, aO, K)
	a = m.M
	gT = xB
bW:
	if gT == 0 {
		g0 = pB
		goto bV
	}
fp:
	pJ = m.G1
	Fn4423(m, pJ+58210, 315, pJ+2220)
	a = m.M
	Fn4424(m, cx, b+76, b+68, b+72)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pK {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = pK + 1
fr:
	ep = 348
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[74])))
	aP = Fn4427(m, xJ)
	a = m.M
	if aP != 0 {
		goto fs
	}
	aQ = ep
	aR = 0
f:
	gX = 0
	gY = aQ
	gZ = aR
bX:
	p6 = gX
	p7 = gY
	p8 = gZ
	p9 = 0
ft:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	Fn4405(m, p6)
	a = m.M
	Fn4405(m, p8)
	a = m.M
	Fn4405(m, bs)
	a = m.M
	Fn4405(m, p9)
	a = m.M
	Fn4572(m, et, b+60, b+40, b+44)
	a = m.M
	Fn4424(m, et, b+64, b+52, b+56)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qa {
		goto bY
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qb
	if qb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bY:
	yd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4425(m, et, yd, ye, yf)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4468(m, et, yg, yh, yi)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	g0 = p7
bV:
	qc = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = dz
	if eu == 0 {
		goto ay
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qd {
		goto ay
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qe
	if qe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ay:
	if bi == 0 {
		goto az
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qf {
		goto az
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qg
	if qg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
az:
	if bh == 0 {
		goto aA
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qh {
		goto aA
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qi
	if qi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aA:
	yj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, yj)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Fn4405(m, bt)
	a = m.M
	Fn4405(m, bt)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	Fn4405(m, bt)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, yl)
	a = m.M
	qj = m.G1
	Fn4423(m, qj+58210, g0, qj+2220)
	a = m.M
	Fn4424(m, ct, b+72, b+68, b+76)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ym
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g1
	yn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = yn
	cZ = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if cZ == bt {
		goto aB
	}
	af = Fn4440(m, j, cZ, 0)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qk {
		goto bZ
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ql
	if ql != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bZ:
	qm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qm {
		goto b0
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qn
	if qn != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
b0:
	if af == 0 {
		goto aB
	}
	yo = m.G23
	if af == yo {
		goto b1
	}
	yp = m.G24
	if af == yp {
		goto b1
	}
	yq = m.G5
	if af != yq {
		goto fu
	}
b1:
	yr = m.G23
	g2 = base.B2i32(af == yr)
fv:
	qo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < qo {
		goto b2
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = qp
	if qp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b2:
	if g2 < 0 {
		goto aB
	}
	if g2 != 0 {
		goto fw
	}
	yt = m.Env.PyThreadState_Get(m)
	a = m.M
	yu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	yv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4468(m, yt, yu, g1, yv)
	a = m.M
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g3
aB:
	Fn4425(m, ct, cw, cv, cu)
	a = m.M
	g4 = bt
	g5 = gO
b3:
	qq = 0
	am = b
	an = qq
	bR = l
	ao = g4
	bS = bc
	ap = qq
	bT = g
	bU = d
	bV = g5
	bW = h
	bX = e
	goto j
b4:
	fC = 0
	N = b
	O = fC
	P = fC
	Q = 310
	R = fC
	S = g
	T = d
	U = h
	V = e
	goto a
dP:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL == 0 {
		goto fx
	}
	tJ = m.G17
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = m.Env.PyErr_GivenExceptionMatches(m, kL, tK)
	a = m.M
	if tL == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	kM = Fn4447(m, fm)
	a = m.M
	if kM == 0 {
		goto b4
	}
	aa = kM
	goto bi
dQ:
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < kN {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = kN + 1
fy:
	kO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kO {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kO + 1
fz:
	fo = 2
	fp = b + 16
	kP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kP {
		a8 = cl
		dj = fo
		dk = fp
		goto ab
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kQ
	if kQ != 0 {
		a8 = cl
		dj = fo
		dk = fp
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	a8 = cl
	dj = fo
	dk = fp
	goto ab
dR:
	kX = 0
	kY = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if kY < kX {
		aS = kX
		aT = kW
		goto c
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dm = tU
	kZ = base.B2i32(kY == 0)
	goto dS
dT:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto b5
	}
	tX = m.G17
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_GivenExceptionMatches(m, k4, tY)
	a = m.M
	if tZ != 0 {
		goto fA
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	N = b
	O = dn
	P = dn
	Q = 311
	R = dn
	S = g
	T = d
	U = h
	V = e
	goto a
b5:
	fr = Fn4447(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if fr != 0 {
		do = fr
		goto dV
	}
	fs = 0
	N = b
	O = fs
	P = fs
	Q = 311
	R = fs
	S = g
	T = d
	U = h
	V = e
	goto a
fA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
dW:
	t3 = m.Env.PyObject_GetAttr(m, do, k5)
	a = m.M
	o = t3
	goto dX
dY:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fB
	}
	t6 = m.G17
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = m.Env.PyErr_GivenExceptionMatches(m, lb, t7)
	a = m.M
	if t8 == 0 {
		aS = o
		aT = bE
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fB:
	lc = Fn4447(m, fv)
	a = m.M
	if lc == 0 {
		aS = o
		aT = bE
		goto c
	}
	ab = lc
	goto bn
dZ:
	uc = m.Env.PyObject_GetAttr(m, ab, ld)
	a = m.M
	ac = uc
	goto d0
d1:
	lf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lf {
		goto b6
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lg
	if lg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	ud = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ue = m.G28
	if ud == ue {
		goto fC
	}
	ba = ac
	dp = -2147483647
	dq = 0
	dr = r0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	ll = 0
	uf = Fn4448(m, ba, dr, dp, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ds == ll {
		goto aD
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lm {
		goto aD
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ln
	if ln != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aD:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lp {
		goto b7
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lq
	if lq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b7:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ug != 0 {
		goto fD
	}
	N = b
	O = 0
	P = o
	Q = bE
	R = lo
	S = g
	T = d
	U = h
	V = e
	goto a
fC:
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lh {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lh + 1
fE:
	li = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < li {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = li + 1
fF:
	fw = 2
	fx = b + 16
	lj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lj {
		ba = co
		dp = fw
		dq = bF
		dr = fx
		goto aC
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lk
	if lk != 0 {
		ba = co
		dp = fw
		dq = bF
		dr = fx
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ba = co
	dp = fw
	dq = bF
	dr = fx
	goto aC
fD:
	uh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ui = m.G28
	if uh == ui {
		goto fG
	}
	aB = 0
	bb = o
	dt = -2147483646
	du = r1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	uj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uj
	lv = 0
	uk = Fn4448(m, bb, du, dt, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uk
	if aB == lv {
		goto aF
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lw {
		goto aF
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lx
	if lx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ly = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b8:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lB {
		goto b9
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lC
	if lC != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dv == 0 {
		aS = lA
		aT = bE
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lD {
		goto ca
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lE
	if lE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ca:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	bP = fB
	bQ = fB
	goto o
fG:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lr {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = lr + 1
fH:
	ls = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ls {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ls + 1
fI:
	fy = 3
	fz = b + 16
	lt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lt {
		aB = cq
		bb = cp
		dt = fy
		du = fz
		goto aE
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lu
	if lu != 0 {
		aB = cq
		bb = cp
		dt = fy
		du = fz
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aB = cq
	bb = cp
	dt = fy
	du = fz
	goto aE
bJ:
	uq = m.Env.PyObject_VectorcallDict(m, dw, lF, int32(-2147483646), int32(0))
	a = m.M
	cr = uq
	goto eT
eR:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+85)))
	if un&8 == 0 {
		goto bJ
	}
	uo = *(*int32)(unsafe.Add(a, uint32(fE)+28))
	lG = uo
	goto eS
eV:
	lN = m.T0[lK].(func(*base.Module, int32, int32, int32) int32)(m, bd, cr, lI)
	a = m.M
	if lN == 0 {
		aS = dx
		aT = bc
		goto c
	}
	j = lN
	goto bK
eU:
	ut = m.G4
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	m.Env.PyErr_SetObject(m, uu, lJ)
	a = m.M
	lM = 0
	N = b
	O = lM
	P = dx
	Q = bc
	R = lM
	S = g
	T = d
	U = h
	V = e
	goto a
fw:
	yw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, yw)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	Fn4405(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	yx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	Fn4425(m, ct, cw, cv, cu)
	a = m.M
	bP = l
	bQ = gO
	goto o
cb:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto fJ
	}
	pe = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[91])))
	cQ = Fn4440(m, cP, xw, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	pf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pf {
		goto cc
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pg
	if pg != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ph
	if cQ == ph {
		cR = pe
		cS = k
		goto v
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pi {
		goto cd
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pj
	if pj != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
fJ:
	Fn4405(m, bi)
	a = m.M
	Fn4405(m, dz)
	a = m.M
	Fn4405(m, bh)
	a = m.M
	Fn4405(m, cw)
	a = m.M
	Fn4405(m, cv)
	a = m.M
	Fn4405(m, cu)
	a = m.M
	pk = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[91])))
	el = Fn4440(m, j, xy, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pl {
		goto ce
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pm
	if pm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ce:
	if el == 0 {
		g4 = pk
		g5 = k
		goto b3
	}
	pn = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pn {
		bP = l
		bQ = k
		goto o
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = po
	if po != 0 {
		bP = l
		bQ = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	bP = l
	bQ = k
	goto o
i:
	w7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn4425(m, bK, w7, w8, w9)
	a = m.M
	bo = bJ
	bp = bN
	goto h
w:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[92])))
	ae = Fn4427(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	oW = 344
	if ae == gF {
		bo = gF
		bp = oW
		goto h
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w0 = m.G28
	if wZ == w0 {
		goto fK
	}
	ee = -2147483646
	bn = ae
	ef = r8
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w1
	gJ = 0
	w2 = Fn4448(m, bn, ef, ee, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w2
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gJ
	o1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < o1 {
		goto cf
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = o2
	if o2 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cf:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eh == eg {
		aK = gJ
		aL = eg
		aM = eg
		aN = oW
		goto e
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < o3 {
		goto cg
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = o4
	if o4 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cg:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ei
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4405(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4405(m, w6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	goto cb
g:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4425(m, bm, wU, wV, wW)
	a = m.M
	goto w
ch:
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
	bm = oV
	goto g
x:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, wL)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	Fn4405(m, d9)
	a = m.M
	Fn4405(m, I)
	a = m.M
	Fn4405(m, I)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, wM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	wN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, wN)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
	if ea == I {
		ec = I
		goto ci
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gD
	oL = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < oL {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = oL + 1
fL:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if eb == 0 {
		ec = I
		goto ci
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < oM {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = oM + 1
fM:
	ec = eb
ci:
	oN = b + 40
	oO = b + 48
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[93])))
	cN = Fn4427(m, wP)
	a = m.M
	if cN != 0 {
		goto fN
	}
	bJ = ec
	bK = p
	bL = oN
	bM = oO
	bN = 321
	goto i
p:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4425(m, cz, wE, wF, wG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cL == 0 {
		goto fO
	}
	oB = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[91])))
	cM = Fn4440(m, cL, wI, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	oC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oC {
		goto cj
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = oD
	if oD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cj:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oE
	if cM == oE {
		cR = oB
		cS = k
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oF {
		goto ck
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oG
	if oG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
fO:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	Fn4425(m, cx, bi, dz, bh)
	a = m.M
	Fn4425(m, ct, cw, cv, cu)
	a = m.M
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[91])))
	d8 = Fn4440(m, j, wK, gC)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oH {
		goto cl
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oI
	if oI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cl:
	if d8 == 0 {
		g4 = gC
		g5 = k
		goto b3
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oJ {
		bY = f
		bZ = b
		aq = l
		ar = g
		as = d
		at = k
		au = h
		av = e
		goto k
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oK
	if oK != 0 {
		bY = f
		bZ = b
		aq = l
		ar = g
		as = d
		at = k
		au = h
		av = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	bY = f
	bZ = b
	aq = l
	ar = g
	as = d
	at = k
	au = h
	av = e
	goto k
q:
	oA = 0
	aK = oA
	aL = m5
	aM = oA
	aN = cK
	goto e
cm:
	nQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nQ {
		goto cn
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nR
	if nR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cn:
	if nP == 0 {
		goto co
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, G, b+40, b+44, b+48)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[94])))
	cE = Fn4427(m, vU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	if cE == gn {
		goto cp
	}
	vV = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	vW = m.G28
	if vV != vW {
		dV = -2147483646
		dW = r5
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < nS {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = nS + 1
fP:
	nT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nT {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = nT + 1
fQ:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gq
	gs = 3
	gt = b + 16
	nU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < nU {
		dV = gs
		dW = gt
		goto aH
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = nV
	if nV != 0 {
		dV = gs
		dW = gt
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
	dV = gs
	dW = gt
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	vX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nW = 0
	dX = Fn4448(m, vY, dW, dV, nW)
	a = m.M
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, vZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nW
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nX = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < nX {
		goto cq
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = nY
	if nY != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cq:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nZ
	if dX == nZ {
		goto cp
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < n0 {
		goto cr
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = n1
	if n1 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cr:
	n2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n2 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n2 + 1
fR:
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, G, v0, v1, v2)
	a = m.M
	goto p
aI:
	aK = gk
	aL = 0
	aM = gl
	aN = gm
	goto e
cs:
	nc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nc {
		goto ct
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nd
	if nd != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ct:
	if nb != 0 {
		goto fS
	}
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[95])))
	E = Fn4427(m, vr)
	a = m.M
	if E == 0 {
		cK = dM
		goto q
	}
	vs = m.G23
	if E == vs {
		goto cu
	}
	vt = m.G24
	if E == vt {
		goto cu
	}
	vu = m.G5
	if E != vu {
		goto fT
	}
cu:
	vv = m.G23
	ng = base.B2i32(E == vv)
fU:
	nh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nh {
		goto cv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ni
	if ni != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	if ng == 0 {
		goto fV
	}
fS:
	nj = 326
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[95])))
	F = Fn4427(m, vx)
	a = m.M
	if F == 0 {
		cK = nj
		goto q
	}
	vy = m.G23
	if F == vy {
		goto cw
	}
	vz = m.G24
	if F == vz {
		goto cw
	}
	vA = m.G5
	if F != vA {
		goto fW
	}
cw:
	vB = m.G23
	nP = base.B2i32(F == vB)
	goto cm
y:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = na
	cR = x
	cS = na
	goto v
fc:
	uP = m.G4
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	m.Env.PyErr_SetObject(m, uQ, mm)
	a = m.M
	goto y
ao:
	fV = 0
	mp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mp {
		aS = fV
		aT = bc
		goto c
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mq
	if mq != 0 {
		aS = fV
		aT = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	mr = 0
	N = b
	O = mr
	P = fV
	Q = bc
	R = mr
	S = g
	T = d
	U = h
	V = e
	goto a
eW:
	uN = m.G4
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	m.Env.PyErr_SetObject(m, uO, lR)
	a = m.M
	goto ao
eX:
	fG = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, be, lP, lQ)
	a = m.M
	if fG == 0 {
		goto ao
	}
	uw = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	aC = fG
	fH = uw
	goto bL
eY:
	fI = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lU {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lU + 1
fX:
	lV = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < lV {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lV + 1
fY:
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lW {
		goto cx
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lX
	if lX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cx:
	cs = fJ
	lY = 1
	lZ = b + 16
	goto eZ
e2:
	ma = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ma {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ma + 1
fZ:
	fO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mb {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mb + 1
f0:
	uB = m.Env.PyException_GetTraceback(m, bf)
	a = m.M
	cu = uB
	cv = bf
	cw = fO
	goto e3
e6:
	md = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < md {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = md + 1
f1:
	fR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	me = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < me {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = me + 1
f2:
	uE = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bh = uE
	dz = bg
	bi = fR
	goto e7
bO:
	uK = m.Env.PyObject_VectorcallDict(m, dA, mg, int32(-2147483646), int32(0))
	a = m.M
	x = uK
	goto fa
e8:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+85)))
	if uH&8 == 0 {
		goto bO
	}
	uI = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	mh = uI
	goto e9
fd:
	fU = m.T0[mn].(func(*base.Module, int32, int32, int32) int32)(m, bj, x, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fU
	if fU != 0 {
		dD = fU
		goto ff
	}
	cR = x
	cS = 0
	goto v
as:
	m8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < m8 {
		goto y
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = m9
	if m9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	goto y
fg:
	vo = m.G4
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	m.Env.PyErr_SetObject(m, vp, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto as
fh:
	dE = m.T0[mv].(func(*base.Module, int32, int32, int32) int32)(m, bk, x, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	if dE == 0 {
		goto as
	}
	uS = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	fW = dE
	mx = uS
	goto fj
fk:
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	my = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < my {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = my + 1
f3:
	mz = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < mz {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = mz + 1
f4:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	fZ = 1
	f0 = b + 16
	mA = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mA {
		aD = cy
		dF = f0
		dG = fZ
		goto aq
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = mB
	if mB != 0 {
		aD = cy
		dF = f0
		dG = fZ
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	aD = cy
	dF = f0
	dG = fZ
	goto aq
fl:
	uY = m.G23
	if aE == uY {
		goto cy
	}
	uZ = m.G24
	if aE == uZ {
		goto cy
	}
	u0 = m.G5
	if aE != u0 {
		goto f5
	}
cy:
	u1 = m.G23
	mM = base.B2i32(aE != u1)
	dI = aE
f6:
	mN = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mN {
		goto cz
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mO
	if mO != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cz:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f3
	if mM != 0 {
		goto f7
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, p, b+48, b+44, b+40)
	a = m.M
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[96])))
	mP = Fn4427(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mP
	if mP == 0 {
		d9 = f3
		goto x
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[97])))
	aF = Fn4427(m, u6)
	a = m.M
	if aF == 0 {
		d9 = f3
		goto x
	}
	u7 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[98])))
	u8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if mR == 0 {
		goto f8
	}
	u9 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, aF, mQ)
	a = m.M
	bG = u9
f9:
	if bG != 0 {
		goto ga
	}
	d9 = aF
	goto x
f5:
	dH = 0
	mL = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if mL < dH {
		aK = dH
		aL = dH
		aM = dH
		aN = mK
		goto e
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mM = base.B2i32(mL == 0)
	dI = u2
	goto f6
f7:
	dM = 324
	m5 = 0
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[99])))
	D = Fn4427(m, vj)
	a = m.M
	if D == m5 {
		cK = dM
		goto q
	}
	vk = m.G23
	if D == vk {
		goto cA
	}
	vl = m.G24
	if D == vl {
		goto cA
	}
	vm = m.G5
	if D != vm {
		goto gb
	}
cA:
	vn = m.G23
	nb = base.B2i32(D == vn)
	goto cs
f8:
	va = m.Env.PyObject_GetAttr(m, aF, mQ)
	a = m.M
	bG = va
	goto f9
ga:
	mS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mS {
		goto cB
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mT
	if mT != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vb = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	vc = m.G28
	if vb != vc {
		cB = 0
		dJ = -2147483645
		dK = r4
		goto aJ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mU {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = mU + 1
gc:
	mV = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < mV {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = mV + 1
gd:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	f7 = 4
	f8 = b + 16
	mW = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < mW {
		cB = cA
		dJ = f7
		dK = f8
		goto aJ
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = mX
	if mX != 0 {
		cB = cA
		dJ = f7
		dK = f8
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	cB = cA
	dJ = f7
	dK = f8
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	vd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ve = Fn4448(m, vd, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ve
	Fn4405(m, cB)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mY {
		goto cC
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = mZ
	if mZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cC:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m0 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < m0 {
		goto cD
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = m1
	if m1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cD:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ga
	dL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dL == ga {
		d9 = ga
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < m2 {
		goto cE
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = m3
	if m3 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m4 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = m4 + 1
ge:
	vf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	vg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4425(m, p, vf, vg, vh)
	a = m.M
	goto p
gb:
	m6 = 0
	m7 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if m6 <= m7 {
		nb = m7
		goto cs
	}
	gk = D
	gl = m6
	gm = dM
	goto aI
fV:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[79])))
	aG = Fn4427(m, vD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	gb = 340
	if aG == 0 {
		cK = gb
		goto q
	}
	vE = m.G23
	if aG == vE {
		goto cF
	}
	vF = m.G24
	if aG == vF {
		goto cF
	}
	vG = m.G5
	if aG != vG {
		goto gf
	}
cF:
	vH = m.G23
	dN = aG
	no = base.B2i32(aG != vH)
gg:
	np = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < np {
		goto cG
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nq
	if nq != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cG:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	if no != 0 {
		goto w
	}
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[68])))
	nr = Fn4602(m, e, vK)
	a = m.M
	if nr < 0 {
		bo = dO
		bp = gb
		goto h
	}
	if nr == 0 {
		goto w
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[100])))
	ns = Fn4427(m, vM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ns
	dP = 341
	if ns == 0 {
		bo = dO
		bp = dP
		goto h
	}
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[101])))
	ad = Fn4427(m, vO)
	a = m.M
	if ad == 0 {
		bo = dO
		bp = dP
		goto h
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nt {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nt + 1
gh:
	nu = 0
	nv = Fn4579(m, ad, e)
	a = m.M
	if nu <= nv {
		goto gi
	}
	aK = nu
	aL = e
	aM = ad
	aN = dP
	goto e
fT:
	ne = 0
	nf = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if nf < ne {
		gk = E
		gl = ne
		gm = dM
		goto aI
	}
	ng = nf
	goto fU
fW:
	nk = 0
	nl = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if nk <= nl {
		nP = nl
		goto cm
	}
	gk = F
	gl = nk
	gm = nj
	goto aI
gf:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if nn < nm {
		bo = nm
		bp = gb
		goto h
	}
	vI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dN = vI
	no = base.B2i32(nn == 0)
	goto gg
gi:
	if nv == 0 {
		goto gj
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if nw < 1073741824 {
		gc = ad
		ny = nw
		goto cH
	}
	gd = ad
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	nz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nz {
		goto cJ
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nA
	if nA != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cJ:
	nB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nB {
		goto cK
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nC
	if nC != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cK:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vP = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	vQ = m.G28
	if vP != vQ {
		cD = 0
		dQ = -2147483645
		dR = r7
		goto aK
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nD {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = nD + 1
gk:
	nE = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < nE {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = nE + 1
gl:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gf
	gh = 4
	gi = b + 16
	nF = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < nF {
		cD = cC
		dQ = gh
		dR = gi
		goto aK
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = nG
	if nG != 0 {
		cD = cC
		dQ = gh
		dR = gi
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	cD = cC
	dQ = gh
	dR = gi
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	dS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dS
	vR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vS = Fn4448(m, vR, dR, dQ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vS
	Fn4405(m, cD)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nH {
		goto cL
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nI
	if nI != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cL:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	gj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nK = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nK {
		goto cM
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nL
	if nL != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cM:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == dT {
		aK = nJ
		aL = dT
		aM = dT
		aN = dP
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nM {
		goto cN
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nN
	if nN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = nO + 1
	goto p
cH:
	*(*int32)(unsafe.Add(a, uint32(gc))) = ny + 1
	gd = gc
	goto cI
gj:
	nx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nx {
		gd = e
		goto cI
	}
	gc = e
	ny = nx
	goto cH
co:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[99])))
	aI = Fn4427(m, wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	oc = 332
	if aI == 0 {
		cK = oc
		goto q
	}
	wg = m.G23
	if aI == wg {
		goto cO
	}
	wh = m.G24
	if aI == wh {
		goto cO
	}
	wi = m.G5
	if aI != wi {
		goto gm
	}
cO:
	wj = m.G23
	oe = base.B2i32(aI != wj)
	d2 = aI
gn:
	of = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < of {
		goto cP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = og
	if og != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if oe != 0 {
		goto w
	}
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, q, b+48, b+44, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[102])))
	aJ = Fn4427(m, wm)
	a = m.M
	if aJ != 0 {
		goto gp
	}
	wn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oq = wn
gq:
	Fn4405(m, oq)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Fn4405(m, H)
	a = m.M
	Fn4405(m, H)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, ww)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	Fn4405(m, H)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, wx)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if cI == H {
		goto aL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gA
	or = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < or {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = or + 1
gr:
	d6 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d6
	if d6 == 0 {
		goto aL
	}
	os = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < os {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = os + 1
aL:
	ot = b + 40
	ou = b + 48
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[93])))
	cJ = Fn4427(m, wz)
	a = m.M
	if cJ != 0 {
		goto gs
	}
	bJ = cI
	bK = q
	bL = ot
	bM = ou
	bN = 336
	goto i
cp:
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, v3)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	Fn4405(m, aH)
	a = m.M
	Fn4405(m, aH)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, v5)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if dY == aH {
		bH = gn
		goto aM
	}
	cF = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n3 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n3 + 1
gt:
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ == 0 {
		bH = cF
		goto aM
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < n4 {
		bH = cF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n4 + 1
	bH = cF
aM:
	n5 = b + 48
	n6 = b + 40
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[93])))
	cG = Fn4427(m, v7)
	a = m.M
	if cG == 0 {
		bJ = bH
		bK = G
		bL = n5
		bM = n6
		bN = 330
		goto i
	}
	v8 = Fn4467(m, bH, cG)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n7 {
		goto cQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = n8
	if n8 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cQ:
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4468(m, G, bH, v9, wa)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gv
	if v8 == 0 {
		bJ = gv
		bK = G
		bL = n5
		bM = n6
		bN = 328
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = n9
	if d0 == n9 {
		goto aN
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oa {
		goto aN
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ob
	if ob != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aN:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, G, wb, wc, wd)
	a = m.M
	goto co
gm:
	d1 = 0
	od = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if od < d1 {
		aK = d1
		aL = d1
		aM = d1
		aN = oc
		goto e
	}
	wk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oe = base.B2i32(od == 0)
	d2 = wk
	goto gn
gp:
	wo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	wp = m.G28
	if wo == wp {
		goto gu
	}
	bl = aJ
	d3 = -2147483646
	d4 = r6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	wq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wq
	gz = 0
	wr = Fn4448(m, bl, d4, d3, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gz
	ol = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ol {
		goto cR
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = om
	if om != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cR:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d5 == 0 {
		oq = gz
		goto gq
	}
	on = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < on {
		goto cS
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = oo
	if oo != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < op {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = op + 1
gv:
	Fn4405(m, 0)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4425(m, q, wt, wu, wv)
	a = m.M
	goto p
gu:
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gw
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < oh {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = oh + 1
gw:
	oi = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oi {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = oi + 1
gx:
	gx = 3
	gy = b + 16
	oj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oj {
		bl = cH
		d3 = gx
		d4 = gy
		goto aO
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ok
	if ok != 0 {
		bl = cH
		d3 = gx
		d4 = gy
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	bl = cH
	d3 = gx
	d4 = gy
	goto aO
gs:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	wB = Fn4467(m, wA, cJ)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ov {
		goto cT
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ow
	if ow != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cT:
	wC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	wD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4468(m, q, wC, cI, wD)
	a = m.M
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	if wB == 0 {
		bJ = gB
		bK = q
		bL = ot
		bM = ou
		bN = 334
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ox
	if d7 == ox {
		bm = q
		goto g
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < oy {
		bm = q
		goto g
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = oz
	if oz == 0 {
		oU = d7
		oV = q
		goto ch
	}
	bm = q
	goto g
fN:
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wR = Fn4467(m, wQ, cN)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oP {
		goto cU
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = oQ
	if oQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cU:
	wS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4468(m, p, wS, wT, ec)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gE
	if wR == 0 {
		bJ = gE
		bK = p
		bL = oN
		bM = oO
		bN = 319
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)+88))
	oR = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = oR
	if ed == oR {
		bm = p
		goto g
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < oS {
		bm = p
		goto g
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = oT
	if oT != 0 {
		bm = p
		goto g
	}
	oU = ed
	oV = p
	goto ch
fK:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gG
	bI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oX {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = oX + 1
gy:
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oY + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	gH = 3
	gI = b + 16
	oZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oZ {
		ee = gH
		bn = bI
		ef = gI
		goto aG
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = o0
	if o0 != 0 {
		ee = gH
		bn = bI
		ef = gI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ee = gH
	bn = bI
	ef = gI
	goto aG
fo:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4405(m, xq)
	a = m.M
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	Fn4405(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gN
	xr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4405(m, xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gN
	xs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4425(m, cz, xs, xt, xu)
	a = m.M
	goto cb
fm:
	xj = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	gL = xj
	goto fn
fq:
	xC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+84))
	if -1 < xD {
		goto z
	}
	if -1 < pC {
		goto z
	}
	xE = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if xE&1073741824 == 0 {
		goto z
	}
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if xF&64 == 0 {
		goto z
	}
	pD = 1
	if aO == K {
		cU = pD
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if gP == 0 {
		goto gA
	}
	pE = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if 1 <= pE {
		goto gB
	}
	pI = 0
gC:
	gT = pI
	goto bW
z:
	xH = m.Env.PyErr_GivenExceptionMatches(m, aO, K)
	a = m.M
	gT = xH
	goto bW
r:
	pI = cU
	goto gC
gA:
	gS = aO
gD:
	if gS == 0 {
		goto gE
	}
	pH = *(*int32)(unsafe.Add(a, uint32(gS)+128))
	if pH != K {
		gS = pH
		goto gD
	}
	cU = pD
	goto r
gB:
	gQ = gP + 16
	gR = pE + -1
gF:
	pF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	pG = base.B2i32(pF == K)
	if pF == K {
		cU = pG
		goto r
	}
	if gR != 0 {
		gQ = gQ + 4
		gR = gR + -1
		goto gF
	}
	cU = pG
	goto r
gE:
	xG = m.G20
	cU = base.B2i32(K == xG)
	goto r
fs:
	xK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[81])))
	xL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(xL)+72))
	if pM == 0 {
		goto gG
	}
	xM = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, aP, pL)
	a = m.M
	y = xM
gH:
	if y != 0 {
		goto gI
	}
	gX = aP
	gY = ep
	gZ = 0
	goto bX
gG:
	xN = m.Env.PyObject_GetAttr(m, aP, pL)
	a = m.M
	y = xN
	goto gH
gI:
	pN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pN {
		goto cV
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pO
	if pO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cV:
	pP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pP {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = pP + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	eq = 0
	L = m.Env.PyObject_VectorcallMethod(m, xP, b+16, int32(-2147483646), eq)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pQ {
		goto aP
	}
	gU = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gU
	if gU != 0 {
		pS = gU
		goto gK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pR {
		goto aP
	}
	pS = pR
gK:
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = pT
	if pT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	if L == 0 {
		aQ = ep
		aR = eq
		goto f
	}
	xQ = m.G23
	if L == xQ {
		goto cW
	}
	xR = m.G24
	if L == xR {
		goto cW
	}
	xS = m.G5
	if L != xS {
		goto gL
	}
cW:
	xT = m.G23
	pW = base.B2i32(L == xT)
gM:
	pX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pX {
		goto cX
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = pY
	if pY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cX:
	if pW != 0 {
		goto gN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xU = m.G11
	if gV != xU {
		goto gO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pZ {
		br = f
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = pZ + 1
	br = f
cY:
	cV = 349
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[104])))
	cW = m.Env.PyUnicode_Concat(m, x7, br)
	a = m.M
	if cW != 0 {
		goto gP
	}
	p6 = 0
	p7 = cV
	p8 = eq
	p9 = br
	goto ft
gL:
	pU = 0
	pV = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if pU <= pV {
		pW = pV
		goto gM
	}
	gX = pU
	gY = ep
	gZ = L
	goto bX
gN:
	ya = m.Env.PyThreadState_Get(m)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4468(m, ya, yb, bq, yc)
	a = m.M
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	aQ = 351
	aR = es
	goto f
gO:
	xV = m.G25
	if gV != xV {
		goto gQ
	}
	xW = m.G25
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+44))
	xY = m.T0[xX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	er = xY
cZ:
	if er == 0 {
		aQ = 349
		aR = eq
		goto f
	}
	br = er
	goto cY
gQ:
	xZ = m.G22
	if gV == xZ {
		x0 = m.G22
		x1 = *(*int32)(unsafe.Add(a, uint32(x0)+44))
		x2 = m.T0[x1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		er = x2
		goto cZ
	}
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[105])))
	x5 = m.Env.PyObject_Format(m, f, x4)
	a = m.M
	er = x5
	goto cZ
gP:
	p0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < p0 {
		goto c0
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = p1
	if p1 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
c0:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	x8 = m.G63
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	cX = Fn4448(m, x9, b+20, -2147483647, gW)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < p2 {
		goto c1
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = p3
	if p3 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
c1:
	if cX == 0 {
		aQ = cV
		aR = gW
		goto f
	}
	cY = 0
	Fn4477(m, cX, cY, cY, bq)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < p4 {
		aQ = cV
		aR = cY
		goto f
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = p5
	if p5 != 0 {
		aQ = cV
		aR = cY
		goto f
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	aQ = cV
	aR = cY
	goto f
fu:
	ys = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	g2 = ys
	goto fv
}
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, qK, b, c, qL, qM, c6, gi, qN, qO, qP, c7, gj, qQ, qR, gk int32
	var qS, qT, qU, y, qV, bk, qW, gl, c8, qX, qY, qZ, q0, c9, da, db int32
	var dc, gm, gn, gp, gq, V, q1, q2, q3, q4, q5, dd, gr, gs, gt, gu int32
	var aN, gv, gw, W, q6, bl, q7, gx, de, q8, q9, ra, rb, gy, X, rc int32
	var rd, re, rf, rg, df, gz, gA, gB, rh, a4, ce, gC, gD, gE, ri, rj int32
	var L, aO, dg, gF, gG, gH, rk, rl, rm, rn, ro, dh, di, gI, gJ, gK int32
	var gL, cf, a5, gM, gN, gO, rp, bm, gP, rq, gQ, rr, gR, gS, dj, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, dk, dl, g2, g3, g4, rs, dm, aP int32
	var rt, g5, dn, g6, do, g7, ru, aw, ax, ay, g8, rv, dp, rw, bn, g9 int32
	var ha, rx, ry, rz, hb, dq, aQ, rA, hc, rB, hd, rC, rD, z, he, hf int32
	var hg, rE, hh, dr, rF, hi, rG, rH, cg, rI, rJ, rK, rL, hj, hk, ds int32
	var hl, hm, hn, ho, hp, hq, hr, dt, hs, ht, hu, ch, hv, hw, N, A int32
	var B, C, hx, rM, rN, hy, hz, ci, hA, rO, hB, du, hC, hD, bo, rP int32
	var rQ, rR, rS, dv, hE, hF, rT, rU, rV, bp, hG, dw, hH, dx, dy, hI int32
	var hJ, D, dz, hK, hL, dA, rW, dB, a6, hM, hN, hO, hP, hQ, rX, hR int32
	var hS, rY, rZ, r0, r1, r2, hT, hU, cj, r3, dC, hV, hW, hX, hY, hZ int32
	var h0, bq, r4, r5, r6, r7, h1, h2, h3, h4, h5, r8, dD, r9, br, h6 int32
	var h7, sa, sb, sc, dE, dF, ck, sd, h8, se, h9, sf, sg, O, dG, ia int32
	var ib, ic, sh, id, dH, si, ie, sj, sk, dI, sl, sm, dJ, dK, ig, ih int32
	var ii, ij, ik, bs, il, sn, so, sp, cl, im, in, dL, io, ip, iq, ir int32
	var is, Y, sq, sr, ss, st, it, iu, iv, iw, ix, iy, a7, iz, su, sv int32
	var sw, sx, sy, iA, dM, iB, iC, sz, bt, sA, sB, sC, sD, iD, iE, iF int32
	var sE, sF, bu, sG, iG, sH, iH, sI, sJ, dN, dO, iI, iJ, iK, sK, iL int32
	var dP, sL, iM, sM, sN, dQ, dR, sO, sP, dS, bv, iN, iO, dT, dU, dV int32
	var iP, iQ, bw, cm, cn, sQ, sR, P, dW, iR, iS, dX, dY, iT, iU, iV int32
	var co, sS, sT, sU, sV, iW, iX, iY, iZ, i0, sW, i1, dZ, sX, i2, sY int32
	var sZ, F, s0, s1, s2, s3, i3, i4, i5, i6, i7, d0, s4, s5, bx, s6 int32
	var i8, s7, i9, s8, s9, Z, ja, d1, jb, jc, jd, ta, je, tb, jf, tc int32
	var td, jg, d2, te, jh, ji, d3, tf, tg, by, th, jj, ti, jk, tj, tk int32
	var d4, d5, jl, jm, bz, jn, tl, jo, d6, tm, jp, tn, to, cp, tp, tq int32
	var tr, a8, d7, jq, jr, d8, js, jt, ju, jv, jw, jx, jy, jz, p, jA int32
	var ts, tt, jB, jC, d9, jD, tu, jE, ea, jF, jG, bA, tv, tw, tx, ty int32
	var eb, jH, jI, jJ, tz, tA, tB, ec, jK, ed, jL, jM, jN, cq, E, jO int32
	var jP, ee, tC, ef, eg, jQ, jR, jS, jT, jU, tD, jV, jW, tE, tF, tG int32
	var jX, tH, tI, jY, jZ, eh, tJ, j0, j1, ei, j2, j3, j4, tK, j5, tL int32
	var j6, tM, ej, tN, bB, j7, j8, tO, tP, tQ, ek, el, cr, tR, j9, tS int32
	var ka, tT, tU, Q, em, kb, kc, kd, tV, ke, en, tW, kf, tX, tY, eo int32
	var tZ, t0, ep, eq, kg, kh, ki, kj, kk, bC, kl, t1, t2, t3, cs, km int32
	var kn, er, ko, kp, kq, kr, ks, aa, t4, t5, t6, t7, kt, ku, kv, kw int32
	var kx, ky, es, kz, t8, t9, kA, ua, ub, uc, ab, kB, kC, kD, ud, ue int32
	var R, kE, kF, et, kG, kH, kI, uf, ug, uh, ui, kJ, kK, uj, kL, eu int32
	var uk, kM, ul, um, G, kN, un, uo, up, uq, kO, kP, kQ, kR, kS, kT int32
	var kU, ur, ev, us, bD, kV, kW, ut, uu, uv, kX, ac, uw, kY, ux, kZ int32
	var uy, uz, ew, ct, k0, k1, ex, k2, uA, k3, ey, uB, k4, uC, uD, a9 int32
	var uE, k5, uF, uG, k6, ba, cu, k7, k8, k9, la, ez, lb, lc, eA, ld int32
	var le, lf, lg, lh, q, li, uH, uI, lj, lk, eB, ll, uJ, lm, eC, ln int32
	var lo, bE, uK, uL, uM, uN, eD, lp, lq, lr, uO, uP, uQ, eE, ls, eF int32
	var lt, eG, lu, bF, lv, lw, lx, ly, eH, lz, uR, eI, eJ, uS, bG, lA int32
	var eK, lB, lC, eL, lD, uT, lE, lF, uU, uV, uW, lG, uX, uY, uZ, eM int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, bH, bI, eN, u0, lP, lQ, eO, lR int32
	var lS, bJ, u1, u2, u3, u4, lT, lU, lV, lW, u5, eP, u6, bK, lX, lY int32
	var u7, u8, u9, lZ, eQ, cv, va, l3, vb, l4, vc, vd, eR, eS, l5, l6 int32
	var l7, ve, l8, eT, vf, l9, vg, vh, eU, eV, vi, vj, eW, bL, ma, mb int32
	var eX, eY, eZ, mc, md, az, cw, cx, vk, vl, S, me, mf, e0, mg, mh int32
	var mi, e1, mj, mk, vm, vn, vo, vp, ml, mm, mn, mo, mp, mq, mr, ms int32
	var vq, e2, vr, bM, mt, mu, vs, vt, vu, mv, e3, mw, mx, vv, e4, vw int32
	var bN, my, mz, vx, vy, vz, mA, ad, vA, vB, e5, e6, mB, mC, mD, mE int32
	var mF, bb, mG, vC, mH, vD, bO, mI, vE, mJ, vF, cy, mK, mL, e7, mM int32
	var mN, mO, mP, bP, mQ, e8, mR, mS, mT, cz, vG, vH, e9, fa, mU, mV int32
	var fb, fc, fd, mW, mX, cA, cB, vI, vJ, vK, mY, vL, aR, mZ, vM, fe int32
	var cC, m0, m1, m2, m3, ff, m4, m5, m6, m7, m8, m9, na, cD, nb, fg int32
	var vN, vO, aA, vP, vQ, fh, fi, nc, nd, ne, nf, bc, ng, nh, vR, vS int32
	var vT, bQ, ni, vU, nj, H, vV, fj, nk, nl, nm, nn, no, vW, cE, vX int32
	var np, vY, nq, vZ, v0, cF, v1, v2, nr, fk, ns, nt, v3, v4, bR, nu int32
	var v5, nv, v6, v7, fl, fm, nw, nx, ny, fn, nz, nA, nB, fo, nC, nD int32
	var fp, v8, v9, bS, wa, wb, fq, fr, nE, nF, fs, ft, fu, nG, nH, cG int32
	var cH, wc, wd, we, aS, nI, wf, fv, wg, nJ, nK, fw, nL, nM, wh, cI int32
	var nN, wi, nO, wj, wk, wl, fx, wm, wn, fy, wo, wp, fz, nP, nQ, nR int32
	var aB, nS, r, s, t, u, cJ, nT, nU, nV, nW, nX, bT, aC, aD, cK int32
	var nY, nZ, aE, cL, n0, n1, n2, n3, wq, cM, aT, aF, wr, n4, ws, wt int32
	var wu, wv, ww, fA, n5, fB, n6, wx, n7, fC, n8, wy, wz, fD, cN, wA int32
	var fE, wB, bU, n9, oa, wC, wD, wE, ob, ae, wF, wG, fF, fG, oc, od int32
	var oe, of, aU, bd, og, oh, oi, wH, aV, oj, bV, ok, ol, om, on, oo int32
	var op, cO, oq, fH, or, os, wI, ot, aW, aG, wJ, ou, wK, wL, wM, wN int32
	var wO, fI, ov, fJ, ow, wP, ox, fK, oy, wQ, wR, fL, oz, fM, oA, wS int32
	var bW, wT, oB, wU, oC, wV, wW, g, aX, oD, wX, fN, wY, bX, oE, oF int32
	var wZ, w0, w1, oG, af, w2, oH, w3, oI, w4, w5, f, oJ, oK, bY, w6 int32
	var oL, w7, w8, fO, oM, w9, oN, ag, xa, xb, xc, xd, xe, cP, oO, oP int32
	var xf, oQ, xg, cQ, fP, oR, oS, oT, oU, oV, bZ, oW, fQ, fR, fS, xh int32
	var xi, oX, oY, xj, fT, oZ, xk, o0, ah, xl, xm, xn, xo, xp, cR, o1 int32
	var o2, xq, xr, xs, xt, xu, o3, xv, xw, xx, xy, xz, o4, xA, xB, xC int32
	var xD, ai, xE, xF, xG, xH, xI, cS, o5, o6, fU, fV, aH, o7, xJ, o8 int32
	var aI, T, xK, o9, xL, xM, xN, xO, xP, pa, fW, pb, fX, fY, pc, pd int32
	var fZ, pe, xQ, b0, pf, xR, f0, f1, be, xS, aJ, xT, xU, f2, f3, pg int32
	var ph, pi, pj, cT, bf, pk, pl, pm, xV, aY, pn, b1, po, pp, pq, pr int32
	var b2, ps, pt, pu, xW, xX, k, pv, pw, px, py, b3, xY, xZ, aK, x0 int32
	var x1, f4, f5, pz, pA, pB, pC, bg, cU, pD, pE, pF, x2, aZ, pG, b4 int32
	var pH, pI, pJ, pK, pL, pM, pN, b5, pO, pP, f6, x3, pQ, pR, b6, b7 int32
	var pS, I, aL, J, K, bh, cV, pT, pU, pV, pW, pX, pY, pZ, aj, f7 int32
	var x4, p0, p1, f8, p2, b8, p3, f9, p4, b9, ca, p5, ga, p6, p7, p8 int32
	var p9, cW, qa, qb, qc, qd, qe, qf, bi, cX, cY, x5, x6, cZ, qg, qh int32
	var qi, qj, qk, ql, c0, v, w, x, aM, a0, a1, a2, qm, c1, qn, qo int32
	var qp, qq, c2, qr, qs, ak, d, e, al, am, an, gb, gc, gd, ge, gf int32
	var gg, gh, ao, ap, aq, U, ar, as, at, au, c3, qt, qu, qv, qw, qx int32
	var qy, l, n, h, i, j, o, c4, qz, qA, c5, qB, qC, qD, qE, qF int32
	var qG, x7, qH, a3, bj, cb, x8, qI, qJ int32
	var x9, ya, cc, cd float64
	_, _, _, _, _, _, _, _, _, _ = rS, rV, r0, ty, tB, tG, uN, uQ, uW, x6
	av = 0
	qK = m.G0
	b = qK - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qL {
	case 0:
		goto cV
	case 1:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	default:
		qI = b
		qJ = av
	}
cZ:
	m.G0 = qI + 192
	return qJ
t:
	x8 = *(*int32)(unsafe.Add(a, uint32(cb)+188))
	qI = cb
	qJ = x8
	goto cZ
l:
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = -1
	Fn8476(m, a3)
	a = m.M
	cb = bj
	goto t
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if c4 == 0 {
		goto B
	}
	qz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qz {
		goto B
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qA
	if qA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if c5 == 0 {
		goto C
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qB {
		goto C
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qC
	if qC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	qD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qD {
		goto D
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qE
	if qE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	qF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qF {
		goto E
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qG
	if qG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	x7 = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if x7 == 0 {
		a3 = l
		bj = i
		goto l
	}
	qH = m.G1
	Fn8587(m)
	a = m.M
	Fn8462(m, qH+53412, o, qH+1802)
	a = m.M
	a3 = l
	bj = i
	goto l
m:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+184))
	if c3 == 0 {
		goto F
	}
	qt = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qt {
		goto F
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qu
	if qu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	if ar == 0 {
		goto G
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qv {
		goto G
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qw
	if qw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if au == 0 {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qx {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qy
	if qy != 0 {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	l = ao
	n = ap
	h = aq
	i = U
	j = as
	o = at
	goto c
H:
	ao = gb
	ap = gc
	aq = gd
	U = ge
	ar = 0
	as = gf
	at = gg
	au = gh
	goto m
g:
	gb = l0
	gc = l1
	gd = al
	ge = b
	gf = am
	gg = an
	gh = 0
	goto H
a:
	al = 0
	am = d
	an = e
	goto g
h:
	d = 0
	e = ak
	goto a
o:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cK == 0 {
		goto I
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nY {
		goto I
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nZ
	if nZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
I:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	cL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cL == aE {
		goto J
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n0 {
		goto J
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n1
	if n1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
J:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	wq = m.G67
	cM = 123
	if n3 == n2 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(wq)))
	if aT == aF {
		goto K
	}
	wr = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(wr)+84))
	if n4&67108864 == 0 {
		goto c0
	}
	ws = Fn8594(m, aT, aF)
	a = m.M
	fD = ws
aB:
	if fD == 0 {
		goto L
	}
K:
	cN = m.G1
	Fn8462(m, cN+53378, 123, cN+1802)
	a = m.M
	Fn8589(m, l1, b+184, b+176, b+180)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	wB = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, wA, fE, wB)
	a = m.M
	if bU == 0 {
		goto c1
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		ae = bU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
	ae = bU
aC:
	wF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	wG = m.G28
	if wF == wG {
		goto c2
	}
	aU = 0
	bd = ae
	og = b + 148
	oh = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	oi = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wH
	aV = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[109])))
	if aV != 0 {
		goto c4
	}
	aM = l1
	a0 = bd
	a1 = aU
	a2 = 125
M:
	qm = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	c1 = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = bT
	if c1 == 0 {
		goto N
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qn {
		goto N
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qo
	if qo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
N:
	if aC == 0 {
		goto O
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < qp {
		goto O
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = qq
	if qq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	c2 = 0
	if aD != 0 {
		goto c5
	}
	ao = l0
	ap = aM
	aq = a0
	U = b
	ar = a1
	as = c2
	at = a2
	au = 0
	goto m
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cJ == 0 {
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nT {
		goto P
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nU
	if nU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
P:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nV
	if s == nV {
		bT = r
		aC = t
		aD = u
		goto o
	}
	nW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nW {
		bT = r
		aC = t
		aD = u
		goto o
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nX
	if nX != 0 {
		bT = r
		aC = t
		aD = u
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = r
	aC = t
	aD = u
	goto o
i:
	nS = 0
	l = l0
	n = l1
	h = nS
	i = b
	j = nS
	o = aB
	goto c
aD:
	aB = 140
	goto i
aE:
	al = nQ
	am = 0
	an = nR
	goto g
aF:
	d = nP
	e = 144
	goto a
aG:
	d = 0
	e = 144
	goto a
aH:
	m9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < m9 {
		goto aI
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = na
	if na != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	if m8 != 0 {
		goto c6
	}
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nb
	fg = 148
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[110])))
	aA = Fn8454(m, vO)
	a = m.M
	if aA == nb {
		nQ = cD
		nR = fg
		goto aE
	}
	vP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	vQ = m.G28
	if vP == vQ {
		goto c7
	}
	bc = aA
	ng = b + 148
	nh = -2147483648
c8:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vS
	vT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ
	if bQ != 0 {
		goto c9
	}
	al = cD
	am = bc
	an = fg
	goto g
u:
	d = 0
	e = 155
	goto a
aJ:
	d = m7
	e = 156
	goto a
aK:
	d = 0
	e = 156
	goto a
Q:
	d = 0
	e = 157
	goto a
aL:
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	vH = m.G28
	if vG == vH {
		goto da
	}
	cA = b + 144 | 4
	cB = -2147483647
R:
	vI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = vK
	mY = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vL
	aR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[113])))
	if aR == 0 {
		goto Q
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mZ {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = mZ + 1
db:
	vM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fe = m.Env.PyObject_Vectorcall(m, vM, cA, cB, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fe
	cC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cC == 0 {
		goto S
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < m0 {
		goto S
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = m1
	if m1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < m2 {
		goto aM
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = m3
	if m3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aM:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m4 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < m4 {
		goto aN
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = m5
	if m5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
aN:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = m6
	if fe == m6 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fe
	Fn8442(m, 0)
	a = m.M
	a3 = l0
	bj = b
	goto l
T:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[106])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[107])))
	vw = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, vv, e4, vw)
	a = m.M
	if bN == mw {
		goto dc
	}
	my = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < my {
		ad = bN
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = my + 1
	ad = bN
aO:
	vA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	vB = m.G28
	if vA == vB {
		goto dd
	}
	mF = b + 148
	bb = ad
	mG = -2147483648
de:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vC
	mH = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vD
	bO = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bO
	if bO == 0 {
		mQ = bb
		goto df
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mI {
		mJ = bO
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = mI + 1
	vE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mJ = vE
dg:
	vF = m.Env.PyObject_Vectorcall(m, bb, mF, mG, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = vF
	cy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cy == 0 {
		goto U
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mK {
		goto U
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mL
	if mL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mM {
		goto aP
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = mN
	if mN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mO {
		goto aQ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mP
	if mP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bP != 0 {
		goto dh
	}
	mQ = 0
df:
	al = 0
	am = mQ
	an = 158
	goto g
V:
	li = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uH = m.G29
	if li == uH {
		goto di
	}
	uI = m.G12
	if li != uI {
		goto dj
	}
	lj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lj != 2 {
		bE = lj
		goto aR
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ll {
		lm = lk
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ll + 1
	uJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lm = uJ
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ln <= 1073741823 {
		eG = eC
		lu = ln
		goto aS
	}
	bF = eC
aT:
	lv = *(*int32)(unsafe.Add(a, uint32(q)))
	if lv <= 1073741823 {
		goto dl
	}
	bH = bF
	bI = b + 180
v:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u0
	lP = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lP {
		goto aU
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lQ
	if lQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < lR {
		goto aV
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = lS
	if lS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u1 = m.G23
	if bJ == u1 {
		goto aW
	}
	u2 = m.G24
	if bJ == u2 {
		goto aW
	}
	u3 = m.G5
	if bJ != u3 {
		goto dm
	}
aW:
	u4 = m.G23
	lV = base.B2i32(bJ == u4)
dn:
	if lV == 0 {
		goto T
	}
	lW = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[106])))
	eP = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[114])))
	u6 = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, u5, eP, u6)
	a = m.M
	if bK == 0 {
		goto do
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = lX + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bK
	cv = bK
dq:
	va = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[115])))
	vb = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if l4 == 0 {
		goto dr
	}
	vc = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, cv, l3)
	a = m.M
	eR = vc
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	if eR != 0 {
		goto dt
	}
	aB = 156
	goto i
p:
	uj = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[116])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	uk = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if kM == 0 {
		goto du
	}
	ul = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, eu, kL)
	a = m.M
	G = ul
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	kN = 153
	if G == 0 {
		ak = kN
		goto h
	}
	un = m.G23
	if G == un {
		goto aX
	}
	uo = m.G24
	if G == uo {
		goto aX
	}
	up = m.G5
	if G != up {
		goto dw
	}
aX:
	uq = m.G23
	kQ = base.B2i32(G == uq)
dx:
	kR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kR {
		goto aY
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kS
	if kS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kT
	if kQ == kT {
		goto T
	}
	kU = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[106])))
	ev = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[117])))
	us = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, ur, ev, us)
	a = m.M
	if bD == 0 {
		goto dy
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kV {
		ac = bD
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kV + 1
	ac = bD
aZ:
	uw = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[118])))
	ux = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if kZ == 0 {
		goto dz
	}
	uy = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, ac, kY)
	a = m.M
	ew = uy
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ct = 155
	if ew == 0 {
		d = ac
		e = ct
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k0 {
		goto a0
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k1
	if k1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	k2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < k2 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = k2 + 1
dB:
	uA = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[119])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	uB = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if k4 == 0 {
		goto dC
	}
	uC = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, ey, k3)
	a = m.M
	a9 = uC
dD:
	if a9 == 0 {
		ak = ct
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a9
	uE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = uE
	k5 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[121])))
	k6 = 0
	ba = m.Env.PyObject_VectorcallMethod(m, uG, b+144, int32(-2147483645), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	cu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cu == k6 {
		goto W
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k7 {
		goto W
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = k8
	if k8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k9 {
		goto a1
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = la
	if la != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a1:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lb = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lb {
		goto a2
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lc
	if lc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a2:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	if ba == eA {
		d = eA
		e = ct
		goto a
	}
	ld = Fn8586(m, l0, ba, b+188)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < le {
		goto a3
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lf
	if lf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a3:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lg
	if ld == 1 {
		goto dE
	}
	if ld != 0 {
		d = lg
		e = ct
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	q = lh
	goto V
X:
	jA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ts = m.G29
	if jA == ts {
		goto dF
	}
	tt = m.G12
	if jA != tt {
		goto dG
	}
	jB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jB != 2 {
		bA = jB
		goto a4
	}
	jC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jD {
		jE = jC
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = jD + 1
	tu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jE = tu
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jF {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jF + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
a5:
	jM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jM {
		goto a6
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jN
	if jN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = tJ
	j0 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < j0 {
		goto a7
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = j1
	if j1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < j3 {
		j5 = j2
		goto dJ
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = j4
	if j4 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dK:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j5 = tK
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	tL = m.G5
	if j5 == tL {
		goto p
	}
	j6 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[106])))
	ej = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[114])))
	tN = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, tM, ej, tN)
	a = m.M
	if bB == 0 {
		goto dL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j7 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = j7 + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bB
	cr = bB
dN:
	tR = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[115])))
	tS = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if ka == 0 {
		goto dO
	}
	tT = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, cr, j9)
	a = m.M
	Q = tT
dP:
	if Q != 0 {
		goto dQ
	}
	d = 0
	e = 145
	goto a
a8:
	if h3 == 0 {
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h4
	h5 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[106])))
	dD = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[114])))
	r9 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, r8, dD, r9)
	a = m.M
	if br == h4 {
		goto dR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h6 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h6 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	ck = br
dT:
	sd = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[115])))
	se = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if h9 == 0 {
		goto dU
	}
	sf = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, ck, h8)
	a = m.M
	O = sf
dV:
	if O != 0 {
		goto dW
	}
	d = 0
	e = 136
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	bT = aw
	aC = ax
	aD = ay
	goto o
Z:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	rM = m.G29
	if hx == rM {
		goto dX
	}
	rN = m.G12
	if hx != rN {
		goto dY
	}
	hy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if hy != 2 {
		bo = hy
		goto bb
	}
	hz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hA {
		hB = hz
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hA + 1
	rO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hB = rO
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	du = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hC {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hC + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dx = ci
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hI {
		goto bd
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hJ
	if hJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	cj = dx
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r3
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dC
	if B == dC {
		goto ab
	}
	hV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hV {
		goto ab
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hW
	if hW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if A == 0 {
		goto ac
	}
	hX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hX {
		goto ac
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hY
	if hY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if C == 0 {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r4 = m.G23
	if bq == r4 {
		goto be
	}
	r5 = m.G24
	if bq == r5 {
		goto be
	}
	r6 = m.G5
	if bq != r6 {
		goto d1
	}
be:
	r7 = m.G23
	h3 = base.B2i32(bq == r7)
	goto a8
bf:
	rs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dm = rs
d2:
	aP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aP == 0 {
		goto d3
	}
	rt = m.G5
	if aP != rt {
		goto d4
	}
d3:
	g5 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if g5 != 0 {
		dm = g5
		goto d2
	}
	dn = 0
	aw = dn
	ax = dn
	ay = dn
d5:
	g8 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[106])))
	dp = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117])))
	rw = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, rv, dp, rw)
	a = m.M
	if bn == 0 {
		goto d6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g9 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9 + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	aQ = bn
d8:
	rA = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[118])))
	rB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if hd == 0 {
		goto d9
	}
	rC = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, aQ, hc)
	a = m.M
	z = rC
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	if z != 0 {
		goto eb
	}
	r = aw
	s = 0
	t = ax
	u = ay
	goto f
bg:
	q6 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[122])))
	q7 = m.G5
	if bl != q7 {
		goto ec
	}
	gx = m.G5
	if W != gx {
		goto w
	}
	a4 = gx
	ce = 1
ae:
	gC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gC {
		goto bh
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gD
	if gD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bh:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gE
	if ce != 0 {
		goto bf
	}
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[107])))
	L = Fn8454(m, rj)
	a = m.M
	if L == 0 {
		g4 = gE
		goto bi
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	dg = 120
	if aO != 0 {
		goto ed
	}
	gF = 0
	gb = l0
	gc = l1
	gd = gF
	ge = b
	gf = gF
	gg = dg
	gh = L
	goto H
q:
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		goto bj
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gw
	if gw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto bf
x:
	gq = 119
	V = m.Env.PyObject_RichCompare(m, y, bk, int32(3))
	a = m.M
	if V == 0 {
		ak = gq
		goto h
	}
	q1 = m.G23
	if V == q1 {
		goto bk
	}
	q2 = m.G24
	if V == q2 {
		goto bk
	}
	q3 = m.G5
	if V != q3 {
		goto ee
	}
bk:
	q4 = m.G23
	dd = base.B2i32(V == q4)
ef:
	gr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gr {
		goto bl
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gs
	if gs != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bl:
	gt = 0
	if dd < gt {
		d = gt
		e = gq
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dd != 0 {
		W = gu
		goto bg
	}
	aN = gu
	goto q
cY:
	if l2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gp {
		q = l2
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gp + 1
	q = l2
	goto V
cX:
	if l2 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gn {
		p = l2
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn + 1
	p = l2
	goto X
cW:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	da = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dc
	if l2 == dc {
		r = c9
		s = dc
		t = da
		u = db
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l2
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gm {
		N = l2
		A = c9
		B = da
		C = db
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gm + 1
	N = l2
	A = c9
	B = da
	C = db
	goto Z
cV:
	qM = m.G5
	if l2 == qM {
		goto eg
	}
	c6 = 0
	gi = 115
	if l2 == c6 {
		d = c6
		e = gi
		goto a
	}
	qN = m.G1
	qO = m.G15
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	m.Env.PyErr_SetString(m, qP, qN+56199)
	a = m.M
	d = c6
	e = gi
	goto a
eg:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gj = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	qQ = m.G9
	qR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[123])))
	if gj == qQ {
		goto eh
	}
	qS = m.G33
	if gj != qS {
		goto ei
	}
eh:
	qT = Fn8584(m, c7, gk)
	a = m.M
	y = qT
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	if y != 0 {
		goto ek
	}
	aB = 119
	goto i
ei:
	qU = m.Env.PyObject_GetItem(m, c7, gk)
	a = m.M
	y = qU
	goto ej
ek:
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[124])))
	qW = m.G5
	if bk != qW {
		goto el
	}
	gl = m.G5
	if y == gl {
		aN = gl
		goto q
	}
	goto x
el:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qX = m.G22
	if c8 == qX {
		goto x
	}
	qY = m.G25
	if c8 != qY {
		goto em
	}
	if y != bk {
		goto x
	}
	aN = y
	goto q
em:
	qZ = m.G11
	if c8 != qZ {
		goto x
	}
	if y == bk {
		aN = y
		goto q
	}
	q0 = m.Env.PyUnicode_Equal(m, y, bk)
	a = m.M
	if q0 != 0 {
		aN = y
		goto q
	}
	W = y
	goto bg
ee:
	q5 = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dd = q5
	goto ef
bm:
	a4 = W
	ce = 1
	goto ae
w:
	gy = 119
	X = m.Env.PyObject_RichCompare(m, W, bl, int32(3))
	a = m.M
	if X == 0 {
		ak = gy
		goto h
	}
	rc = m.G23
	if X == rc {
		goto bn
	}
	rd = m.G24
	if X == rd {
		goto bn
	}
	re = m.G5
	if X != re {
		goto en
	}
bn:
	rf = m.G23
	df = base.B2i32(X == rf)
eo:
	gz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gz {
		goto bo
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gA
	if gA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	gB = 0
	if df < gB {
		d = gB
		e = gy
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a4 = rh
	ce = base.B2i32(df == 0)
	goto ae
ec:
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	q8 = m.G22
	if de == q8 {
		goto w
	}
	q9 = m.G25
	if de != q9 {
		goto ep
	}
	if W != bl {
		goto w
	}
	goto bm
ep:
	ra = m.G11
	if de != ra {
		goto w
	}
	if W == bl {
		goto bm
	}
	rb = m.Env.PyUnicode_Equal(m, W, bl)
	a = m.M
	a4 = W
	ce = base.B2i32(rb != 0)
	goto ae
en:
	rg = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	df = rg
	goto eo
bi:
	l = l0
	n = l1
	h = g4
	i = b
	j = 0
	o = 120
	goto c
ed:
	gG = 0
	gH = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[125])))
	rl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[126])))
	rm = m.Env.PyDict_SetItem(m, aO, rk, rl)
	a = m.M
	if !(gG <= rm) {
		gb = l0
		gc = l1
		gd = 0
		ge = b
		gf = gG
		gg = dg
		gh = L
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ro = m.G28
	if rn == ro {
		goto eq
	}
	cf = 0
	a5 = L
	gM = b + 148
	gN = -2147483648
er:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	gO = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rp
	bm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	if bm == 0 {
		gZ = cf
		g0 = a5
		goto es
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		gQ = bm
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gP + 1
	rq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gQ = rq
et:
	rr = m.Env.PyObject_Vectorcall(m, a5, gM, gN, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = rr
	Fn8442(m, cf)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gR {
		goto bp
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gS
	if gS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gT = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gT {
		goto bq
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = gU
	if gU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gV {
		goto br
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gW
	if gW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
br:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gX != 0 {
		goto eu
	}
	gY = 0
	gZ = gY
	g0 = gY
es:
	g1 = 0
	ao = l0
	ap = l1
	aq = g1
	U = b
	ar = gZ
	as = g1
	at = dg
	au = g0
	goto m
eq:
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gI {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gI + 1
ev:
	gJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gJ {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gJ + 1
ew:
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto bs
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	if gL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	cf = di
	a5 = dh
	gM = b + 144
	gN = 1
	goto er
eu:
	dk = 0
	Fn8498(m, gX, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	g2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g2 {
		goto bt
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = g3
	if g3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	g4 = dk
	goto bi
d4:
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g6 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = g6 + 1
ex:
	do = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g7 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g7 + 1
ey:
	ru = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aw = aP
	ax = do
	ay = ru
	goto d5
d6:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto bu
	}
	rx = m.G17
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, ha, ry)
	a = m.M
	if rz != 0 {
		goto ez
	}
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hb
	r = aw
	s = hb
	t = ax
	u = ay
	goto f
bu:
	dq = Fn8465(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	if dq != 0 {
		aQ = dq
		goto d8
	}
	r = aw
	s = 0
	t = ax
	u = ay
	goto f
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
d9:
	rD = m.Env.PyObject_GetAttr(m, aQ, hc)
	a = m.M
	z = rD
	goto ea
eb:
	he = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < he {
		goto bv
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hf
	if hf != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hg {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hg + 1
eA:
	rE = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[119])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rF = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if hi == 0 {
		goto eB
	}
	rG = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, dr, hh)
	a = m.M
	cg = rG
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	if cg == 0 {
		r = aw
		s = z
		t = ax
		u = ay
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	rI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rI
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	rL = m.Env.PyObject_VectorcallMethod(m, rK, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = rL
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hj {
		goto bw
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hk
	if hk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hl {
		goto bx
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hm
	if hm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hn {
		goto by
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ho
	if ho != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
by:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if hq == hp {
		goto ba
	}
	hr = Fn8586(m, l0, hq, b+188)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hs {
		goto bz
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ht
	if ht != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if hr == 1 {
		goto eD
	}
	if hr != 0 {
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	N = hu
	A = aw
	B = ax
	C = ay
	goto Z
eB:
	rH = m.Env.PyObject_GetAttr(m, dr, hh)
	a = m.M
	cg = rH
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hv {
		goto af
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hw
	if hw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cb = b
	goto t
dY:
	D = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if D != 0 {
		goto eE
	}
	r = A
	s = 0
	t = B
	u = C
	goto f
eF:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	hG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hG {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hG + 1
eG:
	dw = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hH {
		dx = bp
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hH + 1
	dx = bp
	goto bc
bb:
	if bo < 3 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	rP = m.G1
	rQ = m.G35
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_Format(m, rR, rP+102482, b+96)
	a = m.M
	r = A
	s = 0
	t = B
	u = C
	goto f
dX:
	hD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if hD == 2 {
		goto eF
	}
	bo = hD
	goto bb
eH:
	dv = 0
	if bo < dv {
		r = A
		s = dv
		t = B
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	hE = m.G1
	if bo == 1 {
		goto eI
	}
	hF = 21592
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hE + hF
	rT = m.G35
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, hE+44210, b+112)
	a = m.M
	r = A
	s = dv
	t = B
	u = C
	goto f
eI:
	hF = 102944
	goto eJ
eE:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hK = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hK {
		goto bA
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = hL
	if hL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bA:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	rW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(rW)+112))
	a6 = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	if a6 == dA {
		hN = dA
		goto eK
	}
	hM = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hM
	if hM != 0 {
		goto eL
	}
	hN = 1
eK:
	hO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hO {
		goto bB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hP
	if hP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bB:
	hQ = 0
	rX = Fn8570(m)
	a = m.M
	if rX != 0 {
		r = A
		s = hQ
		t = B
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hN
	hR = m.G1
	if a6 != 0 {
		goto eM
	}
	hS = 21592
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hR + hS
	rY = m.G35
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, hR+44210, b+128)
	a = m.M
	r = A
	s = hQ
	t = B
	u = C
	goto f
eL:
	r1 = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	r2 = Fn8572(m, r1)
	a = m.M
	if r2 < 0 {
		r = A
		s = D
		t = B
		u = C
		goto f
	}
	hT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hT {
		cj = a6
		goto aa
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hU
	if hU != 0 {
		cj = a6
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cj = a6
	goto aa
eM:
	hS = 102944
	goto eN
d1:
	h1 = 0
	h2 = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if h1 <= h2 {
		h3 = h2
		goto a8
	}
	d = h1
	e = 136
	goto a
a9:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sA = m.G23
	if bt == sA {
		goto bC
	}
	sB = m.G24
	if bt == sB {
		goto bC
	}
	sC = m.G5
	if bt != sC {
		goto eO
	}
bC:
	sD = m.G23
	iF = base.B2i32(bt == sD)
eP:
	if iF == 0 {
		goto p
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[114])))
	bu = Fn8454(m, sF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	if bu == 0 {
		goto aD
	}
	sG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[129])))
	sH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if iH == 0 {
		goto eQ
	}
	sI = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, bu, iG)
	a = m.M
	dN = sI
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	if dN != 0 {
		goto eS
	}
	d = 0
	e = 140
	goto a
dR:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto bD
	}
	sa = m.G17
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_GivenExceptionMatches(m, h7, sb)
	a = m.M
	if sc != 0 {
		goto eT
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	l = l0
	n = l1
	h = dE
	i = b
	j = dE
	o = 136
	goto c
bD:
	dF = Fn8465(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	if dF != 0 {
		ck = dF
		goto dT
	}
	aB = 136
	goto i
eT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
dU:
	sg = m.Env.PyObject_GetAttr(m, ck, h8)
	a = m.M
	O = sg
	goto dV
dW:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ia = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ia {
		goto bE
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ib
	if ib != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bE:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ic
	sh = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[130])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	si = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if ie == ic {
		goto eU
	}
	sj = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, dH, id)
	a = m.M
	dI = sj
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dI
	if dI != 0 {
		goto eW
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = O
	o = 136
	goto c
eU:
	sk = m.Env.PyObject_GetAttr(m, dH, id)
	a = m.M
	dI = sk
	goto eV
eW:
	sl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	sm = m.G28
	if sl == sm {
		goto eX
	}
	ik = b + 148
	bs = O
	il = -2147483647
eY:
	sn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = so
	sp = Fn8468(m, bs, ik, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sp
	cl = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cl == 0 {
		goto ag
	}
	im = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < im {
		goto ag
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = in
	if in != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	io = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < io {
		goto bF
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ip
	if ip != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iq {
		goto bG
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ir
	if ir != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bG:
	is = 136
	Y = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if Y == 0 {
		ak = is
		goto h
	}
	sq = m.G23
	if Y == sq {
		goto bH
	}
	sr = m.G24
	if Y == sr {
		goto bH
	}
	ss = m.G5
	if Y != ss {
		goto eZ
	}
bH:
	st = m.G23
	iv = base.B2i32(Y == st)
e0:
	iw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iw {
		goto bI
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ix
	if ix != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iy
	if iv == iy {
		goto a9
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iz {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iz + 1
e1:
	su = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = su
	sw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = sw
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	iA = 0
	dM = m.Env.PyObject_VectorcallMethod(m, sy, b+144, int32(-2147483644), iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dM
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto bJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bJ:
	if dM != 0 {
		goto e2
	}
	d = iA
	e = 138
	goto a
eX:
	dJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ig {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ig + 1
e3:
	ih = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ih {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ih + 1
e4:
	ii = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ii {
		goto bK
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ij
	if ij != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bK:
	ik = b + 144
	bs = dK
	il = 2
	goto eY
eZ:
	it = 0
	iu = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if iu < it {
		d = it
		e = is
		goto a
	}
	iv = iu
	goto e0
e2:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dM
	Fn8442(m, sz)
	a = m.M
	a3 = l0
	bj = b
	goto l
eO:
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if iD <= iE {
		iF = iE
		goto eP
	}
	d = iD
	e = 140
	goto a
eQ:
	sJ = m.Env.PyObject_GetAttr(m, bu, iG)
	a = m.M
	dN = sJ
	goto eR
eS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iI = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iI {
		goto bL
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = iJ
	if iJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bL:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iK
	sK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[130])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sL = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if iM == iK {
		goto e5
	}
	sM = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, dP, iL)
	a = m.M
	dQ = sM
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dQ
	if dQ == 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	sO = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	sP = m.G28
	if sO == sP {
		goto e7
	}
	bw = 0
	cm = b + 148
	cn = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sQ
	sR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	P = Fn8468(m, sR, cm, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	Fn8442(m, bw)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iR = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bM:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	iT = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < iT {
		goto bN
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = iU
	if iU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bN:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iV
	co = 140
	if P == iV {
		d = dX
		e = co
		goto a
	}
	sS = m.G23
	if P == sS {
		goto bO
	}
	sT = m.G24
	if P == sT {
		goto bO
	}
	sU = m.G5
	if P != sU {
		goto e8
	}
bO:
	sV = m.G23
	iY = base.B2i32(P == sV)
e9:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto bP
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bP:
	if iY == 0 {
		goto p
	}
	sW = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[116])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sX = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if i2 == 0 {
		goto fa
	}
	sY = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, dZ, i1)
	a = m.M
	F = sY
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	if F == 0 {
		d = dX
		e = co
		goto a
	}
	s0 = m.G23
	if F == s0 {
		goto bQ
	}
	s1 = m.G24
	if F == s1 {
		goto bQ
	}
	s2 = m.G5
	if F != s2 {
		goto fc
	}
bQ:
	s3 = m.G23
	i5 = base.B2i32(F == s3)
fd:
	i6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i6 {
		goto bR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i7
	if i7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bR:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d0
	if i5 == d0 {
		goto p
	}
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[132])))
	bx = Fn8454(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bx
	if bx != 0 {
		goto fe
	}
	l = l0
	n = l1
	h = d0
	i = b
	j = 0
	o = 143
	goto c
e5:
	sN = m.Env.PyObject_GetAttr(m, dP, iL)
	a = m.M
	dQ = sN
	goto e6
e7:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iN {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iN + 1
ff:
	iO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iO {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = iO + 1
fg:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dU = 2
	dV = b + 144
	iP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iP {
		bw = bv
		cm = dV
		cn = dU
		goto ah
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = iQ
	if iQ != 0 {
		bw = bv
		cm = dV
		cn = dU
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	bw = bv
	cm = dV
	cn = dU
	goto ah
e8:
	iW = 0
	iX = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if iX < iW {
		nQ = iW
		nR = co
		goto aE
	}
	iY = iX
	goto e9
fa:
	sZ = m.Env.PyObject_GetAttr(m, dZ, i1)
	a = m.M
	F = sZ
	goto fb
fc:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if i4 < i3 {
		d = i3
		e = co
		goto a
	}
	i5 = i4
	goto fd
fe:
	s6 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[133])))
	s7 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if i9 == 0 {
		goto fh
	}
	s8 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, bx, i8)
	a = m.M
	Z = s8
fi:
	ja = 143
	if Z == 0 {
		ak = ja
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jb {
		goto bS
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jc
	if jc != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	jd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jd {
		je = Z
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jd + 1
	ta = *(*int32)(unsafe.Add(a, uint32(b)+176))
	je = ta
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = je
	tb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tb
	jf = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tc
	td = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[135])))
	jg = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, td, b+144, int32(-2147483645), jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	te = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8442(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jh {
		goto bT
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ji
	if ji != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bT:
	if d2 == 0 {
		ak = ja
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d2
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[117])))
	by = Fn8454(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	if by == d3 {
		nP = d3
		goto aF
	}
	th = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[118])))
	ti = *(*int32)(unsafe.Add(a, uint32(by)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if jk == 0 {
		goto fk
	}
	tj = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, by, jj)
	a = m.M
	d4 = tj
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	if d4 != 0 {
		goto fm
	}
	aB = 144
	goto i
fh:
	s9 = m.Env.PyObject_GetAttr(m, bx, i8)
	a = m.M
	Z = s9
	goto fi
fk:
	tk = m.Env.PyObject_GetAttr(m, by, jj)
	a = m.M
	d4 = tk
	goto fl
fm:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jl {
		goto bU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jm
	if jm != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jn {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jn + 1
fn:
	tl = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[119])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tm = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if jp == 0 {
		goto fo
	}
	tn = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, d6, jo)
	a = m.M
	cp = tn
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	if cp != 0 {
		goto fq
	}
	al = 0
	am = bz
	an = 144
	goto g
fo:
	to = m.Env.PyObject_GetAttr(m, d6, jo)
	a = m.M
	cp = to
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	tp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[121])))
	a8 = m.Env.PyObject_VectorcallMethod(m, tr, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	Fn8442(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jq = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jq {
		goto bV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = jr
	if jr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	js = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < js {
		goto bW
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = jt
	if jt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bW:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ju
	if a8 == 0 {
		l = l0
		n = l1
		h = ju
		i = b
		j = 0
		o = 144
		goto c
	}
	jv = Fn8586(m, l0, a8, b+188)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jw {
		goto bX
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jx
	if jx != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jy
	if jv == 1 {
		goto fr
	}
	if jv != 0 {
		nP = jy
		goto aF
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	p = jz
	goto X
fr:
	Fn8486(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cb = b
	goto t
dG:
	cq = 144
	E = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if E == 0 {
		ak = cq
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto bY
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bY:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	tC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(tC)+112))
	eg = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eg
	if eg == ee {
		jR = ee
		goto fs
	}
	jQ = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jQ
	if jQ != 0 {
		goto ft
	}
	jR = 1
fs:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto bZ
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bZ:
	jU = 0
	tD = Fn8570(m)
	a = m.M
	if tD != 0 {
		d = jU
		e = cq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jR
	jV = m.G1
	if eg != 0 {
		goto fu
	}
	jW = 21592
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jV + jW
	tE = m.G35
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, jV+44210, b+80)
	a = m.M
	d = jU
	e = cq
	goto a
fw:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	jK = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jK {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jK + 1
fx:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ed
	jL = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jL + 1
	goto a5
a4:
	if bA < 3 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tv = m.G1
	tw = m.G35
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, tv+102482, b+48)
	a = m.M
	goto aG
dF:
	jG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jG == 2 {
		goto fw
	}
	bA = jG
	goto a4
fy:
	eb = 0
	jH = 144
	if bA < eb {
		d = eb
		e = jH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	jI = m.G1
	if bA == 1 {
		goto fz
	}
	jJ = 21592
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jI + jJ
	tz = m.G35
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_Format(m, tA, jI+44210, b+64)
	a = m.M
	d = eb
	e = jH
	goto a
fz:
	jJ = 102944
	goto fA
ft:
	jX = 0
	tH = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	tI = Fn8572(m, tH)
	a = m.M
	if tI < jX {
		al = jX
		am = E
		an = cq
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jY {
		goto Y
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jZ
	if jZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto Y
fu:
	jW = 102944
	goto fv
dL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto b0
	}
	tO = m.G17
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, j8, tP)
	a = m.M
	if tQ != 0 {
		goto fB
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ek
	l = l0
	n = l1
	h = ek
	i = b
	j = ek
	o = 145
	goto c
b0:
	el = Fn8465(m, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	if el != 0 {
		cr = el
		goto dN
	}
	aB = 145
	goto i
fB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
dO:
	tU = m.Env.PyObject_GetAttr(m, cr, j9)
	a = m.M
	Q = tU
	goto dP
dQ:
	em = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < kb {
		goto b1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = kc
	if kc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
b1:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kd
	tV = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[130])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tW = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if kf == kd {
		goto fC
	}
	tX = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, en, ke)
	a = m.M
	eo = tX
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	if eo != 0 {
		goto fE
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = Q
	o = 145
	goto c
fC:
	tY = m.Env.PyObject_GetAttr(m, en, ke)
	a = m.M
	eo = tY
	goto fD
fE:
	tZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t0 = m.G28
	if tZ == t0 {
		goto fF
	}
	kk = b + 148
	bC = Q
	kl = -2147483647
fG:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t2
	t3 = Fn8468(m, bC, kk, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t3
	cs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cs == 0 {
		goto ai
	}
	km = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < km {
		goto ai
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kn
	if kn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ko = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ko {
		goto b2
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = kp
	if kp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kq {
		goto b3
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kr
	if kr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b3:
	ks = 145
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aa == 0 {
		ak = ks
		goto h
	}
	t4 = m.G23
	if aa == t4 {
		goto b4
	}
	t5 = m.G24
	if aa == t5 {
		goto b4
	}
	t6 = m.G5
	if aa != t6 {
		goto fH
	}
b4:
	t7 = m.G23
	kv = base.B2i32(aa == t7)
fI:
	kw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kw {
		goto b5
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kx
	if kx != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b5:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ky
	if kv == ky {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	t8 = m.G9
	t9 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[133])))
	if kz == t8 {
		goto fJ
	}
	ua = m.G33
	if kz != ua {
		goto fK
	}
fJ:
	ub = Fn8584(m, es, kA)
	a = m.M
	ab = ub
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	kB = 146
	if ab == 0 {
		aB = kB
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kC {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = kC + 1
fM:
	kD = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	R = m.Env.PyObject_VectorcallMethod(m, ue, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	kE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kG = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < kG {
		goto b7
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = kH
	if kH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
b7:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	if R != 0 {
		goto fN
	}
	l = l0
	n = l1
	h = kI
	i = b
	j = 0
	o = kB
	goto c
fF:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < kg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = kg + 1
fO:
	kh = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kh {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = kh + 1
fP:
	ki = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ki {
		goto b8
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kj
	if kj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b8:
	kk = b + 144
	bC = eq
	kl = 2
	goto fG
fH:
	kt = 0
	ku = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if ku < kt {
		d = kt
		e = ks
		goto a
	}
	kv = ku
	goto fI
fK:
	uc = m.Env.PyObject_GetItem(m, es, kA)
	a = m.M
	ab = uc
	goto fL
fN:
	uf = m.G23
	if R == uf {
		goto b9
	}
	ug = m.G24
	if R == ug {
		goto b9
	}
	uh = m.G5
	if R != uh {
		goto fQ
	}
b9:
	ui = m.G23
	m8 = base.B2i32(R == ui)
	goto aH
fQ:
	kJ = 0
	kK = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if kJ <= kK {
		m8 = kK
		goto aH
	}
	d = kJ
	e = 146
	goto a
du:
	um = m.Env.PyObject_GetAttr(m, eu, kL)
	a = m.M
	G = um
	goto dv
dw:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if kP < kO {
		d = kO
		e = kN
		goto a
	}
	kQ = kP
	goto dx
dy:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto fR
	}
	ut = m.G17
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = m.Env.PyErr_GivenExceptionMatches(m, kW, uu)
	a = m.M
	if uv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fR:
	kX = Fn8465(m, ev)
	a = m.M
	if kX == 0 {
		goto u
	}
	ac = kX
	goto aZ
dz:
	uz = m.Env.PyObject_GetAttr(m, ac, kY)
	a = m.M
	ew = uz
	goto dA
dC:
	uD = m.Env.PyObject_GetAttr(m, ey, k3)
	a = m.M
	a9 = uD
	goto dD
dE:
	Fn8486(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cb = b
	goto t
ca:
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	bH = lN
	bI = lO
	goto v
dl:
	lK = lv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lK
	lL = b + 180
	if lK != 0 {
		bH = bF
		bI = lL
		goto v
	}
	lM = q
	lN = bF
	lO = lL
	goto ca
dj:
	lw = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lw
	if lw != 0 {
		goto fS
	}
	aB = 155
	goto i
aS:
	*(*int32)(unsafe.Add(a, uint32(eG))) = lu + 1
	bF = eG
	goto aT
fT:
	eE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	ls = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ls {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ls + 1
fU:
	eF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= lt {
		bF = eF
		goto aT
	}
	eG = eF
	lu = lt
	goto aS
aR:
	if bE < 3 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uK = m.G1
	uL = m.G35
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, uK+102482, b)
	a = m.M
	goto u
di:
	lo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lo == 2 {
		goto fT
	}
	bE = lo
	goto aR
fV:
	eD = 0
	lp = 155
	if bE < eD {
		d = eD
		e = lp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	lq = m.G1
	if bE == 1 {
		goto fW
	}
	lr = 21592
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lq + lr
	uO = m.G35
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, lq+44210, b+16)
	a = m.M
	d = eD
	e = lp
	goto a
fW:
	lr = 102944
	goto fX
fS:
	lx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lx {
		goto cb
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ly
	if ly != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cb:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	lz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uR = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(uR)+112))
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eJ
	if eJ == eH {
		lA = eH
		goto fY
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bG = m.T0[eI].(func(*base.Module, int32) int32)(m, uS)
	a = m.M
	if bG != 0 {
		goto fZ
	}
	lA = 1
fY:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lB = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < lB {
		goto cc
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = lC
	if lC != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cc:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eL
	lD = 155
	uT = Fn8570(m)
	a = m.M
	if uT != 0 {
		d = eL
		e = lD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lA
	lE = m.G1
	if eJ != 0 {
		goto f0
	}
	lF = 21592
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lE + lF
	uU = m.G35
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, lE+44210, b+32)
	a = m.M
	d = eL
	e = lD
	goto a
fZ:
	lG = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uY = m.T0[eI].(func(*base.Module, int32) int32)(m, uX)
	a = m.M
	uZ = Fn8572(m, uY)
	a = m.M
	if lG <= uZ {
		goto f2
	}
	al = lG
	am = bG
	an = 155
	goto g
f0:
	lF = 102944
	goto f1
f2:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lH = *(*int32)(unsafe.Add(a, uint32(eM)))
	if !(lH <= 1073741823) {
		bH = bG
		bI = b + 184
		goto v
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lI
	lJ = b + 184
	if lI == 0 {
		lM = eM
		lN = bG
		lO = lJ
		goto ca
	}
	bH = bG
	bI = lJ
	goto v
dm:
	lT = 0
	lU = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if lU < lT {
		m7 = lT
		goto aJ
	}
	lV = lU
	goto dn
do:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto cd
	}
	u7 = m.G17
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_GivenExceptionMatches(m, lY, u8)
	a = m.M
	if u9 != 0 {
		goto f3
	}
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lZ
	d = lZ
	e = 156
	goto a
cd:
	eQ = Fn8465(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	if eQ == 0 {
		goto aK
	}
	cv = eQ
	goto dq
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
dr:
	vd = m.Env.PyObject_GetAttr(m, cv, l3)
	a = m.M
	eR = vd
	goto ds
dt:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	l5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < l5 {
		goto ce
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = l6
	if l6 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ce:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l7
	ve = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[130])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vf = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if l9 == l7 {
		goto f4
	}
	vg = m.T0[l9].(func(*base.Module, int32, int32) int32)(m, eT, l8)
	a = m.M
	eU = vg
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eU
	if eU == 0 {
		goto aK
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	vi = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	vj = m.G28
	if vi == vj {
		goto f6
	}
	az = 0
	cw = b + 148
	cx = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	vk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	S = Fn8468(m, vl, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	if az == 0 {
		goto ak
	}
	me = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < me {
		goto ak
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mf
	if mf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ak:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mg = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mg {
		goto cf
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = mh
	if mh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cf:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mi
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mj = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mj {
		goto cg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = mk
	if mk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if S != 0 {
		goto f7
	}
	l = l0
	n = l1
	h = mi
	i = b
	j = 0
	o = 156
	goto c
f4:
	vh = m.Env.PyObject_GetAttr(m, eT, l8)
	a = m.M
	eU = vh
	goto f5
f6:
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ma {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ma + 1
f8:
	mb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < mb {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = mb + 1
f9:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eW
	eY = 2
	eZ = b + 144
	mc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mc {
		az = bL
		cw = eZ
		cx = eY
		goto aj
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = md
	if md != 0 {
		az = bL
		cw = eZ
		cx = eY
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	az = bL
	cw = eZ
	cx = eY
	goto aj
f7:
	vm = m.G23
	if S == vm {
		goto ch
	}
	vn = m.G24
	if S == vn {
		goto ch
	}
	vo = m.G5
	if S != vo {
		goto ga
	}
ch:
	vp = m.G23
	mn = base.B2i32(S == vp)
gb:
	mo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mo {
		goto ci
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mp
	if mp != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mq
	if mn == mq {
		goto T
	}
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mr
	ms = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[106])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[138])))
	vr = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, vq, e2, vr)
	a = m.M
	if bM == mr {
		goto gc
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mt {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = mt + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	cz = bM
	goto aL
ga:
	ml = 0
	mm = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if mm < ml {
		m7 = ml
		goto aJ
	}
	mn = mm
	goto gb
gc:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto cj
	}
	vs = m.G17
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, mu, vt)
	a = m.M
	if vu != 0 {
		goto ge
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mv
	d = mv
	e = 157
	goto a
cj:
	e3 = Fn8465(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e3
	if e3 != 0 {
		cz = e3
		goto aL
	}
	goto Q
ge:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
ck:
	d = mT
	e = 158
	goto a
cl:
	mT = 0
	goto ck
dc:
	mz = m.Env.PyErr_Occurred(m)
	a = m.M
	if mz == 0 {
		goto gf
	}
	vx = m.G17
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_GivenExceptionMatches(m, mz, vy)
	a = m.M
	if vz == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	mA = Fn8465(m, e4)
	a = m.M
	if mA == 0 {
		goto cl
	}
	ad = mA
	goto aO
dd:
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mB + 1
gg:
	mC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < mC {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = mC + 1
gh:
	mD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cm:
	mF = b + 144
	bb = e6
	mG = 1
	goto de
dh:
	e8 = 0
	Fn8498(m, bP, e8, e8)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mR {
		goto cn
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mS
	if mS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	mT = e8
	goto ck
da:
	e9 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mU {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mU + 1
gi:
	mV = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < mV {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = mV + 1
gj:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fa
	fc = 2
	fd = b + 144
	mW = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mW {
		cA = fd
		cB = fc
		goto R
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mX
	if mX != 0 {
		cA = fd
		cB = fc
		goto R
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	cA = fd
	cB = fc
	goto R
al:
	al = 0
	am = fz
	an = 149
	goto g
c6:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cI
	nN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nN {
		nO = cI
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = nN + 1
	wi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nO = wi
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nO
	wj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wj
	wl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wl
	fx = 0
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[131])))
	fy = m.Env.PyObject_VectorcallMethod(m, wn, b+144, int32(-2147483644), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	wo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8442(m, wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	if fy != 0 {
		goto gl
	}
	l = l0
	n = l1
	h = fx
	i = b
	j = 0
	o = 151
	goto c
c7:
	fh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nc {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = nc + 1
gm:
	nd = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nd {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = nd + 1
gn:
	ne = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ne {
		goto co
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nf
	if nf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
co:
	bc = fi
	ng = b + 144
	nh = 1
	goto c8
c9:
	ni = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ni {
		nj = bQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ni + 1
	vU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nj = vU
gp:
	H = m.Env.PyObject_Vectorcall(m, bc, ng, nh, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	vV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8442(m, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nk {
		goto cp
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = nl
	if nl != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nm {
		goto cq
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nn
	if nn != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cq:
	if H == 0 {
		al = cD
		am = 0
		an = fg
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cE = H
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = no + 1
	vW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cE = vW
gq:
	vX = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[133])))
	vY = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if nq == 0 {
		goto gr
	}
	vZ = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, cE, np)
	a = m.M
	cF = vZ
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	if cF == 0 {
		fz = H
		goto al
	}
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[136])))
	nr = m.Env.PyNumber_Add(m, cF, v2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if nr != 0 {
		goto gt
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = H
	o = 149
	goto c
gr:
	v0 = m.Env.PyObject_GetAttr(m, cE, np)
	a = m.M
	cF = v0
	goto gs
gt:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ns = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ns {
		goto cr
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = nt
	if nt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v3
	v4 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	if bR == 0 {
		fz = H
		goto al
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nu {
		nv = bR
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = nu + 1
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nv = v5
gu:
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[140])))
	fl = m.Env.PyObject_VectorcallMethod(m, v7, b+144, int32(-2147483647), nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	Fn8442(m, H)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nw = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < nw {
		goto cs
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = nx
	if nx != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cs:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ny
	fn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nz = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nz {
		goto ct
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nA
	if nA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ct:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nB
	if fl == nB {
		fz = ny
		goto al
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fl
	nC = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nC {
		goto cu
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nD
	if nD != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cu:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[141])))
	bS = Fn8454(m, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bS
	if bS == 0 {
		l = l0
		n = l1
		h = fp
		i = b
		j = 0
		o = 150
		goto c
	}
	wa = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	wb = m.G28
	if wa == wb {
		goto gv
	}
	cG = b + 148
	cH = -2147483648
am:
	wc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wd
	we = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[142])))
	if aS == 0 {
		goto gw
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nI {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = nI + 1
gx:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fv = m.Env.PyObject_Vectorcall(m, wf, cG, cH, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	wg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8442(m, wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nJ {
		goto cv
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nK
	if nK != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nL = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nL {
		goto cw
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = nM
	if nM != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if fv != 0 {
		goto gy
	}
gw:
	d = 0
	e = 150
	goto a
gv:
	fq = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nE {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nE + 1
gz:
	nF = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nF {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nF + 1
gA:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	ft = 1
	fu = b + 144
	nG = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nG {
		cG = fu
		cH = ft
		goto am
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = nH
	if nH != 0 {
		cG = fu
		cH = ft
		goto am
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	cG = fu
	cH = ft
	goto am
gy:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fv
	Fn8442(m, wh)
	a = m.M
	a3 = l0
	bj = b
	goto l
gl:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fy
	Fn8442(m, wp)
	a = m.M
	a3 = l0
	bj = b
	goto l
d:
	aM = v
	a0 = w
	a1 = 0
	a2 = x
	goto M
cx:
	v = l1
	w = aE
	x = 125
	goto d
L:
	wI = m.G55
	ot = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ot == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(wI)))
	if aW == aG {
		goto an
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(wJ)+84))
	if ou&67108864 == 0 {
		goto gB
	}
	wK = Fn8594(m, aW, aG)
	a = m.M
	fL = wK
cy:
	if fL == 0 {
		goto ao
	}
an:
	oz = m.G1
	Fn8462(m, oz+53378, 123, oz+1802)
	a = m.M
	Fn8589(m, l1, b+180, b+176, b+184)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	oA = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < oA {
		bW = fM
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = oA + 1
	wS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bW = wS
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	wT = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[143])))
	wU = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(wU)+72))
	if oC == 0 {
		goto gD
	}
	wV = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, bW, oB)
	a = m.M
	g = wV
gE:
	aX = 128
	if g == 0 {
		pR = aX
		goto cz
	}
	oD = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[106])))
	fN = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[143])))
	wY = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, wX, fN, wY)
	a = m.M
	if bX == 0 {
		goto gF
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oE {
		af = bX
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oE + 1
	af = bX
cA:
	w2 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[144])))
	w3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(w3)+72))
	if oI == 0 {
		goto gG
	}
	w4 = m.T0[oI].(func(*base.Module, int32, int32) int32)(m, af, oH)
	a = m.M
	f = w4
gH:
	if f != 0 {
		goto gI
	}
	I = af
	aL = aX
	J = g
	K = 0
j:
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	if I == cV {
		goto ap
	}
	pT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pT {
		goto ap
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pU
	if pU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	if K == 0 {
		goto aq
	}
	pV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pV {
		goto aq
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pW
	if pW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	if J == 0 {
		goto ar
	}
	pX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pX {
		goto ar
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pY
	if pY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	pZ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(pZ)))
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(pZ))) = f7
	if aj == f7 {
		goto gJ
	}
	x4 = m.G5
	if aj != x4 {
		goto gK
	}
gJ:
	if aj == 0 {
		goto as
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p0 {
		goto as
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p1
	if p1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	p4 = 0
	b9 = p4
	ca = p4
	p5 = f7
gL:
	Fn8589(m, bh, b+172, b+168, b+164)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < p6 {
		goto cB
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = p7
	if p7 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
cB:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = p5
	if cW == p8 {
		goto at
	}
	qa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qa {
		goto at
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qb
	if qb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
at:
	if ca == 0 {
		goto au
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qc {
		goto au
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qd
	if qd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
au:
	if b9 == 0 {
		goto av
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qe {
		goto av
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qf
	if qf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
av:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cY == 0 {
		goto cC
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if x5 == bi {
		goto cC
	}
	x6 = m.Env.PyException_SetTraceback(m, cY, bi)
	a = m.M
cC:
	cZ = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	*(*int32)(unsafe.Add(a, uint32(bh)+88)) = cY
	if cZ == 0 {
		goto aw
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qg {
		goto aw
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qh
	if qh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aw:
	if cX == 0 {
		goto ax
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qi {
		goto ax
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qj
	if qj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ax:
	if bi == 0 {
		goto ay
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qk {
		goto ay
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ql
	if ql != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	v = bh
	w = c0
	x = aL
	goto d
c0:
	wt = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+84))
	if -1 < wu {
		goto y
	}
	if -1 < n4 {
		goto y
	}
	wv = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	if wv&1073741824 == 0 {
		goto y
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if ww&64 == 0 {
		goto y
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aT)+172))
	if fA == 0 {
		goto gM
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if n5 < 1 {
		goto L
	}
	fB = fA + 16
	n6 = n5
gN:
	wx = *(*int32)(unsafe.Add(a, uint32(fB)))
	if wx == aF {
		goto K
	}
	n7 = n6 + -1
	if n7 == 0 {
		goto L
	}
	fB = fB + 4
	n6 = n7
	goto gN
y:
	wz = m.Env.PyErr_GivenExceptionMatches(m, aT, aF)
	a = m.M
	fD = wz
	goto aB
gM:
	fC = aT
gO:
	if fC == 0 {
		goto gP
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fC)+128))
	if n8 != aF {
		fC = n8
		goto gO
	}
	goto K
gP:
	wy = m.G20
	fD = base.B2i32(aF == wy)
	goto aB
c1:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto gQ
	}
	wC = m.G17
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, oa, wD)
	a = m.M
	if wE == 0 {
		goto cx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	ob = Fn8465(m, fE)
	a = m.M
	if ob == 0 {
		goto cx
	}
	ae = ob
	goto aC
c2:
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < oc {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = oc + 1
gR:
	od = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < od {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = od + 1
gS:
	oe = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oe {
		goto cD
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = of
	if of != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cD:
	aU = fG
	bd = fF
	og = b + 144
	oh = 1
	goto c3
c4:
	oj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oj {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = oj + 1
gT:
	bV = m.Env.PyObject_Vectorcall(m, bd, og, oh, aV)
	a = m.M
	if aU == 0 {
		goto az
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ok {
		goto az
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ol
	if ol != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	om = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < om {
		goto cE
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = on
	if on != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cE:
	oo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oo {
		goto cF
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = op
	if op != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cF:
	cO = 0
	if bV == 0 {
		aM = l1
		a0 = cO
		a1 = 0
		a2 = 125
		goto M
	}
	oq = 0
	Fn8498(m, bV, oq, oq)
	a = m.M
	fH = 125
	or = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < or {
		v = l1
		w = cO
		x = fH
		goto d
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = os
	if os != 0 {
		v = l1
		w = cO
		x = fH
		goto d
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	v = l1
	w = cO
	x = fH
	goto d
r:
	pS = 0
	I = pS
	aL = b6
	J = pS
	K = b7
	goto j
cz:
	b6 = pR
	b7 = 0
	goto r
cG:
	pQ = 0
	I = pQ
	aL = aX
	J = g
	K = pQ
	goto j
b:
	pv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pv {
		goto cH
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pw
	if pw != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cH:
	px = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < px {
		goto cI
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = py
	if py != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cI:
	if k == 0 {
		goto gU
	}
	b3 = 129
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[107])))
	aK = Fn8454(m, xZ)
	a = m.M
	if aK == 0 {
		pR = b3
		goto cz
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	x1 = m.G28
	if x0 == x1 {
		goto gV
	}
	bg = aK
	cU = 0
	pD = b + 148
	pE = -2147483648
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cU
	pF = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x2
	aZ = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[109])))
	if aZ == 0 {
		pM = bg
		pN = cU
		goto gX
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pG {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pG + 1
gY:
	b4 = m.Env.PyObject_Vectorcall(m, bg, pD, pE, aZ)
	a = m.M
	Fn8442(m, cU)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pH {
		goto cJ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pI
	if pI != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cJ:
	pJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pJ {
		goto cK
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pK
	if pK != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cK:
	if b4 != 0 {
		goto gZ
	}
	pL = 0
	pM = pL
	pN = pL
gX:
	I = pM
	aL = b3
	J = pN
	K = 0
	goto j
e:
	k = 0
	goto b
g0:
	xW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	xX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = base.B2i32(xW-xX == 0)
	goto b
ao:
	xJ = m.G35
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if o8 == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	T = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if aI == T {
		goto g1
	}
	xK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(xK)+84))
	if o9&67108864 == 0 {
		goto g2
	}
	xL = Fn8594(m, aI, T)
	a = m.M
	f0 = xL
cL:
	if f0 == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
g1:
	f1 = m.G1
	Fn8462(m, f1+53378, 123, f1+1802)
	a = m.M
	Fn8589(m, l1, b+184, b+176, b+180)
	a = m.M
	be = 134
	xS = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[107])))
	aJ = Fn8454(m, xS)
	a = m.M
	if aJ == 0 {
		v = l1
		w = aE
		x = be
		goto d
	}
	xT = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	xU = m.G28
	if xT == xU {
		goto g3
	}
	cT = 0
	bf = aJ
	pk = b + 148
	pl = -2147483648
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	pm = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xV
	aY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[109])))
	if aY == 0 {
		aM = l1
		a0 = cT
		a1 = bf
		a2 = be
		goto M
	}
	pn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pn {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = pn + 1
g5:
	b1 = m.Env.PyObject_Vectorcall(m, bf, pk, pl, aY)
	a = m.M
	Fn8442(m, cT)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < po {
		goto cM
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pp
	if pp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cM:
	pq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pq {
		goto cN
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pr
	if pr != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cN:
	b2 = 0
	if b1 == b2 {
		v = l1
		w = b2
		x = be
		goto d
	}
	ps = 0
	Fn8498(m, b1, ps, ps)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pt {
		v = l1
		w = b2
		x = be
		goto d
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pu
	if pu != 0 {
		v = l1
		w = b2
		x = be
		goto d
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	v = l1
	w = b2
	x = be
	goto d
gB:
	wL = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+84))
	if -1 < wM {
		goto z
	}
	if -1 < ou {
		goto z
	}
	wN = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if wN&1073741824 == 0 {
		goto z
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if wO&64 == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if fI == 0 {
		goto g6
	}
	ov = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if ov < 1 {
		goto ao
	}
	fJ = fI + 16
	ow = ov
g7:
	wP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if wP == aG {
		goto an
	}
	ox = ow + -1
	if ox == 0 {
		goto ao
	}
	fJ = fJ + 4
	ow = ox
	goto g7
z:
	wR = m.Env.PyErr_GivenExceptionMatches(m, aW, aG)
	a = m.M
	fL = wR
	goto cy
g6:
	fK = aW
g8:
	if fK == 0 {
		goto g9
	}
	oy = *(*int32)(unsafe.Add(a, uint32(fK)+128))
	if oy != aG {
		fK = oy
		goto g8
	}
	goto an
g9:
	wQ = m.G20
	fL = base.B2i32(aG == wQ)
	goto cy
gD:
	wW = m.Env.PyObject_GetAttr(m, bW, oB)
	a = m.M
	g = wW
	goto gE
gF:
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == 0 {
		goto ha
	}
	wZ = m.G17
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, oF, w0)
	a = m.M
	if w1 == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ha:
	oG = Fn8465(m, fN)
	a = m.M
	if oG == 0 {
		goto cG
	}
	af = oG
	goto cA
gG:
	w5 = m.Env.PyObject_GetAttr(m, af, oH)
	a = m.M
	f = w5
	goto gH
gI:
	oJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oJ {
		goto cO
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oK
	if oK != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cO:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w6 = m.G22
	if bY != w6 {
		goto hb
	}
	oL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w7 = m.G22
	if oL != w7 {
		goto hc
	}
	x9 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ya = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(x9, ya) != 0 {
		goto e
	}
	k = 1
	goto b
k:
	o7 = 0
	if aH < o7 {
		I = o7
		aL = aX
		J = g
		K = f
		goto j
	}
	k = aH
	goto b
aA:
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
	aH = fU
	goto k
n:
	ai = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ai != 0 {
		goto hd
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
hb:
	xf = m.G25
	if bY != xf {
		goto he
	}
	if g == f {
		k = 1
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xg = m.G25
	if oQ != xg {
		goto hf
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ != fP {
		goto hg
	}
	bZ = int32(uint32(cQ) >> 3)
hh:
	if bZ == 0 {
		k = 1
		goto b
	}
	if bZ == 1 {
		goto g0
	}
	oW = bZ<<2 + 8
	fQ = g + oW
	fR = bZ
	fS = f + oW
hi:
	xh = *(*int32)(unsafe.Add(a, uint32(fQ)))
	xi = *(*int32)(unsafe.Add(a, uint32(fS)))
	oX = xh - xi
	if uint32(fR) < 2 {
		goto hj
	}
	oY = -4
	if oX == 0 {
		fQ = fQ + oY
		fR = fR + -1
		fS = fS + oY
		goto hi
	}
hj:
	k = base.B2i32(oX == 0)
	goto b
hc:
	w8 = m.G25
	if oL != w8 {
		goto n
	}
	cc = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fO) {
		goto hk
	}
	oM = 1
	w9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(cc, base.F64_convert_i32_s(w9*(oM-fO&3))) != 0 {
		goto e
	}
	k = oM
	goto b
hk:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cc)<<1) {
		goto e
	}
	oN = fO & 3
	if base.F64_ge(cc, float64(0)) == 0 {
		goto hl
	}
	if 1 < uint32(oN) {
		goto e
	}
	if base.F64_lt(cc, float64(1.073741824e+09)) != 0 {
		goto e
	}
hm:
	ag = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ag != 0 {
		goto hn
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
hl:
	if oN == 0 {
		goto e
	}
	if base.F64_gt(cc, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto hm
hn:
	xa = m.G23
	if ag == xa {
		goto cP
	}
	xb = m.G24
	if ag == xb {
		goto cP
	}
	xc = m.G5
	if ag != xc {
		goto ho
	}
cP:
	xd = m.G23
	cP = base.B2i32(ag == xd)
hp:
	oO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oO {
		aH = cP
		goto k
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = oP
	if oP == 0 {
		fU = cP
		fV = ag
		goto aA
	}
	aH = cP
	goto k
ho:
	xe = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	cP = xe
	goto hp
he:
	xq = m.G11
	if bY != xq {
		goto hq
	}
	if g != f {
		goto hr
	}
	k = 1
	goto b
hf:
	xj = m.G22
	if oQ != xj {
		goto n
	}
	cd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fT) {
		goto hs
	}
	oZ = 1
	xk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(cd, base.F64_convert_i32_s(xk*(oZ-fT&3))) != 0 {
		k = oZ
		goto b
	}
	goto e
hg:
	oR = 3
	oS = cQ & oR
	if oS != fP&oR {
		k = 0
		goto b
	}
	oT = 0
	oU = 3
	oV = int32(uint32(cQ) >> (uint(oU) % 32))
	if base.B2i32(oV-int32(uint32(fP)>>(uint(oU)%32)) != oT)&base.B2i32(oS != 1) != 0 {
		k = oT
		goto b
	}
	bZ = oV
	goto hh
hs:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cd)<<1) {
		goto e
	}
	o0 = fT & 3
	if base.F64_ge(cd, float64(0)) == 0 {
		goto ht
	}
	if 1 < uint32(o0) {
		goto e
	}
	if base.F64_lt(cd, float64(1.073741824e+09)) != 0 {
		goto e
	}
hu:
	ah = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ah != 0 {
		goto hv
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
ht:
	if o0 == 0 {
		goto e
	}
	if base.F64_gt(cd, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto hu
hv:
	xl = m.G23
	if ah == xl {
		goto cQ
	}
	xm = m.G24
	if ah == xm {
		goto cQ
	}
	xn = m.G5
	if ah != xn {
		goto hw
	}
cQ:
	xo = m.G23
	cR = base.B2i32(ah == xo)
hx:
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o1 {
		aH = cR
		goto k
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o2
	if o2 == 0 {
		fU = cR
		fV = ah
		goto aA
	}
	aH = cR
	goto k
hw:
	xp = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	cR = xp
	goto hx
hq:
	xu = m.G10
	if bY != xu {
		goto hy
	}
	if g != f {
		goto hz
	}
	k = 1
	goto b
hr:
	xr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xs = m.G11
	if xr != xs {
		goto n
	}
	xt = m.Env.PyUnicode_Equal(m, g, f)
	a = m.M
	k = base.B2i32(xt != 0)
	goto b
hy:
	xz = m.G26
	if bY != xz {
		goto n
	}
	if g != f {
		goto hA
	}
	k = 1
	goto b
hz:
	o3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xv = m.G10
	if o3 == xv {
		xw = Fn8595(m, g, f)
		a = m.M
		k = xw
		goto b
	}
	xx = m.G26
	if o3 != xx {
		goto n
	}
	xy = Fn8596(m, g, f)
	a = m.M
	k = xy
	goto b
hA:
	o4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xA = m.G26
	if o4 == xA {
		xB = Fn8597(m, g, f)
		a = m.M
		k = xB
		goto b
	}
	xC = m.G10
	if o4 != xC {
		goto n
	}
	xD = Fn8598(m, g, f)
	a = m.M
	k = xD
	goto b
hd:
	xE = m.G23
	if ai == xE {
		goto cR
	}
	xF = m.G24
	if ai == xF {
		goto cR
	}
	xG = m.G5
	if ai != xG {
		goto hB
	}
cR:
	xH = m.G23
	cS = base.B2i32(ai == xH)
hC:
	o5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < o5 {
		aH = cS
		goto k
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = o6
	if o6 != 0 {
		aH = cS
		goto k
	}
	fU = cS
	fV = ai
	goto aA
hB:
	xI = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	cS = xI
	goto hC
g2:
	xM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+84))
	if -1 < xN {
		goto A
	}
	if -1 < o9 {
		goto A
	}
	xO = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if xO&1073741824 == 0 {
		goto A
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if xP&64 == 0 {
		goto A
	}
	pa = 1
	if aI == T {
		b0 = pa
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if fW == 0 {
		goto hD
	}
	pb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if 1 <= pb {
		goto hE
	}
	pf = 0
hF:
	f0 = pf
	goto cL
A:
	xR = m.Env.PyErr_GivenExceptionMatches(m, aI, T)
	a = m.M
	f0 = xR
	goto cL
s:
	pf = b0
	goto hF
hD:
	fZ = aI
hG:
	if fZ == 0 {
		goto hH
	}
	pe = *(*int32)(unsafe.Add(a, uint32(fZ)+128))
	if pe != T {
		fZ = pe
		goto hG
	}
	b0 = pa
	goto s
hE:
	fX = fW + 16
	fY = pb + -1
hI:
	pc = *(*int32)(unsafe.Add(a, uint32(fX)))
	pd = base.B2i32(pc == T)
	if pc == T {
		b0 = pd
		goto s
	}
	if fY != 0 {
		fX = fX + 4
		fY = fY + -1
		goto hI
	}
	b0 = pd
	goto s
hH:
	xQ = m.G20
	b0 = base.B2i32(T == xQ)
	goto s
g3:
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < pg {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = pg + 1
hJ:
	ph = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ph {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = ph + 1
hK:
	pi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pi {
		goto cS
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pj
	if pj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cS:
	cT = f3
	bf = f2
	pk = b + 144
	pl = 1
	goto g4
gU:
	f6 = 0
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8498(m, x3, f6, f6)
	a = m.M
	b6 = 131
	b7 = f6
	goto r
gV:
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pz {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = pz + 1
hL:
	pA = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < pA {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = pA + 1
hM:
	pB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pB {
		goto cT
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pC
	if pC != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cT:
	bg = f4
	cU = f5
	pD = b + 144
	pE = 1
	goto gW
gZ:
	b5 = 0
	Fn8498(m, b4, b5, b5)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pO {
		b6 = b3
		b7 = b5
		goto r
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pP
	if pP != 0 {
		b6 = b3
		b7 = b5
		goto r
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	b6 = b3
	b7 = b5
	goto r
gK:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < p2 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = p2 + 1
hN:
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if b8 != 0 {
		goto hO
	}
	f9 = 0
cU:
	b9 = f9
	ca = f8
	p5 = aj
	goto gL
hO:
	p3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p3 {
		f9 = b8
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = p3 + 1
	f9 = b8
	goto cU
c5:
	qr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if !(qr <= 1073741823) {
		ao = l0
		ap = aM
		aq = a0
		U = b
		ar = a1
		as = c2
		at = a2
		au = 0
		goto m
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qs
	if qs != 0 {
		ao = l0
		ap = aM
		aq = a0
		U = b
		ar = a1
		as = c2
		at = a2
		au = 0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ao = l0
	ap = aM
	aq = a0
	U = b
	ar = a1
	as = c2
	at = a2
	au = 0
	goto m
}
