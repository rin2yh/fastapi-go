//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p19"
	"unsafe"
)

func Fn2428(m *base.Module, l0 int32) int32 {
	a := m.M
	var cI, ng, h, nh, dH, ni, nj, nk, dI, dJ, cJ, cY, dK, dL, dM, dN int32
	var dO, dP, cZ, nl, nm, nn, no, c0, dQ, c1, dR, np, dS, c2, nq, dT int32
	var nr, dU, dV, dW, dX, dY, dZ, d0, c3, n, bC, d1, d2, c4, ns, nt int32
	var aK, cK, C, nu, nv, d3, d4, nw, d5, d6, c5, bD, nx, ny, c6, cL int32
	var c7, c8, cM, cN, c9, da, cO, db, nz, nA, d7, d8, cP, nB, cQ, d9 int32
	var ea, nC, eb, ec, dc, cR, ed, ee, ef, dd, de, eg, eh, ei, ej, ek int32
	var df, el, nD, nE, nF, em, cS, nG, en, eo, nH, ep, nI, nJ, eq, bE int32
	var er, es, et, eu, nK, nL, ev, nM, nN, dg, nO, ew, nP, nQ, nR, dh int32
	var nS, nT, nU, nV, di, nW, nX, ex, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, g, oa, i, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, aL, dj, ey, oK, oL, oM int32
	var ez, eA, eB, oN, oO, o, eC, oP, oQ, aM, eD, oR, oS, oT, eE, eF int32
	var eG, eH, eI, bF, oU, oV, oW, oX, D, oY, eJ, oZ, o0, o1, eK, eL int32
	var eM, bG, o2, o3, o4, o5, E, o6, eN, o7, o8, o9, eO, eP, eQ, bH int32
	var pa, pb, pc, pd, F, pe, eR, pf, pg, ph, eS, eT, eU, bI, pi, pj int32
	var pk, pl, G, pm, eV, pn, po, pp, eW, eX, eY, bJ, pq, pr, ps, pt int32
	var H, pu, eZ, pv, pw, px, e0, e1, e2, bK, py, pz, pA, pB, I, pC int32
	var e3, pD, pE, pF, e4, e5, e6, bL, pG, pH, pI, pJ, J, pK, e7, pL int32
	var pM, pN, e8, e9, fa, bM, pO, pP, pQ, pR, K, pS, fb, pT, pU, pV int32
	var fc, fd, fe, bN, pW, pX, pY, pZ, L, p0, ff, p1, p2, p3, fg, fh int32
	var fi, bO, p4, p5, p6, p7, N, p8, fj, p9, qa, qb, fk, fl, fm, bP int32
	var qc, qd, qe, qf, O, qg, fn, qh, qi, qj, fo, fp, fq, bQ, qk, ql int32
	var qm, qn, P, qo, fr, qp, qq, qr, fs, ft, fu, bR, qs, qt, qu, qv int32
	var Q, qw, fv, qx, qy, qz, fw, fx, fy, bS, qA, qB, qC, qD, R, qE int32
	var fz, qF, qG, qH, fA, fB, fC, bT, qI, qJ, qK, qL, S, qM, fD, qN int32
	var qO, qP, fE, fF, fG, bU, qQ, qR, qS, qT, T, qU, fH, qV, qW, qX int32
	var fI, fJ, fK, bV, qY, qZ, q0, q1, U, q2, fL, q3, q4, q5, fM, fN int32
	var fO, bW, q6, q7, q8, q9, V, ra, fP, rb, rc, rd, fQ, fR, re, rf int32
	var aN, fS, fT, rg, rh, ri, fU, fV, fW, bX, rj, rk, rl, rm, W, rn int32
	var fX, ro, rp, rq, fY, fZ, f0, bY, rr, rs, rt, ru, X, rv, f1, rw int32
	var rx, ry, f2, f3, f4, bZ, rz, rA, rB, rC, Y, rD, f5, rE, rF, rG int32
	var f6, f7, f8, b0, rH, rI, rJ, rK, Z, rL, f9, rM, rN, rO, ga, gb int32
	var gc, b1, rP, rQ, rR, rS, aa, rT, gd, rU, rV, rW, ge, gf, gg, b2 int32
	var rX, rY, rZ, r0, ab, r1, gh, r2, r3, r4, gi, gj, gk, b3, r5, r6 int32
	var r7, r8, ac, r9, gl, sa, sb, sc, gm, gn, gp, b4, sd, se, sf, sg int32
	var ad, sh, gq, si, sj, sk, gr, gs, gt, b5, sl, sm, sn, so, ae, sp int32
	var gu, sq, sr, ss, gv, gw, gx, b6, st, su, sv, sw, af, sx, gy, sy int32
	var sz, sA, gz, gA, gB, b7, sB, sC, sD, sE, ag, sF, gC, sG, sH, sI int32
	var gD, gE, gF, b8, sJ, sK, sL, sM, ah, sN, gG, sO, sP, sQ, gH, gI int32
	var gJ, b9, sR, sS, sT, sU, ai, sV, gK, sW, sX, sY, gL, gM, gN, ca int32
	var sZ, s0, s1, s2, aj, s3, gO, s4, s5, s6, gP, gQ, gR, cb, s7, s8 int32
	var s9, ta, ak, tb, gS, tc, td, te, gT, gU, gV, cc, tf, tg, th, ti int32
	var al, tj, gW, tk, tl, tm, gX, gY, gZ, cd, tn, to, tp, tq, am, tr int32
	var g0, ts, tt, tu, g1, g2, g3, ce, tv, tw, tx, ty, an, tz, g4, tA int32
	var tB, tC, g5, g6, g7, cf, tD, tE, tF, tG, ao, tH, g8, tI, tJ, tK int32
	var g9, ha, cg, tL, tM, tN, tO, p, tP, tQ, dk, hb, hc, hd, tR, tS int32
	var tT, he, hf, hg, ch, tU, tV, tW, tX, ap, tY, hh, tZ, t0, t1, hi int32
	var hj, dl, t2, t3, t4, j, t5, t6, hk, hl, hm, t7, t8, hn, ho, dm int32
	var hp, ci, t9, ua, ub, uc, q, ud, ue, uf, ug, hq, uh, ui, hr, hs int32
	var ht, dn, hu, cj, uj, uk, ul, um, r, un, uo, up, uq, hv, ur, us int32
	var hw, hx, hy, do, hz, ck, ut, uu, uv, uw, s, ux, uy, uz, uA, hA int32
	var uB, uC, hB, hC, hD, dp, hE, cl, uD, uE, uF, uG, t, uH, uI, uJ int32
	var uK, hF, uL, uM, hG, hH, hI, hJ, hK, uN, uO, aq, uP, hL, uQ, uR int32
	var uS, hM, hN, hO, hP, dq, uT, uU, uV, k, uW, uX, hQ, hR, hS, uY int32
	var uZ, hT, hU, dr, hV, cm, u0, u1, u2, u3, u, u4, u5, u6, u7, hW int32
	var u8, u9, hX, hY, hZ, ds, h0, cn, va, vb, vc, vd, v, ve, vf, vg int32
	var vh, h1, vi, vj, h2, h3, h4, dt, h5, co, vk, vl, vm, vn, w, vo int32
	var vp, vq, vr, h6, vs, vt, h7, h8, h9, du, ia, cp, vu, vv, vw, vx int32
	var x, vy, vz, vA, vB, ib, vC, vD, ic, id, ie, ig, ih, vE, vF, ar int32
	var vG, ii, vH, vI, vJ, ij, ik, il, im, dv, vK, vL, vM, l, vN, vO int32
	var in, io, ip, vP, vQ, iq, ir, dw, is, cq, vR, vS, vT, vU, y, vV int32
	var vW, vX, vY, it, vZ, v0, iu, iv, iw, dx, ix, cr, v1, v2, v3, v4 int32
	var z, v5, v6, v7, v8, iy, v9, wa, iz, iA, iB, dy, iC, cs, wb, wc int32
	var wd, we, A, wf, wg, wh, wi, iD, wj, wk, iE, iF, iG, dz, iH, ct int32
	var wl, wm, wn, wo, B, wp, wq, wr, ws, iI, wt, wu, iJ, iK, iL, iM int32
	var iN, wv, ww, as, wx, iO, wy, wz, wA, iP, iQ, iR, iS, iT, cu, wB int32
	var wC, wD, wE, at, wF, iU, wG, wH, wI, iV, iW, iX, cv, wJ, wK, wL int32
	var wM, au, wN, iY, wO, wP, wQ, iZ, i0, i1, cw, wR, wS, wT, wU, av int32
	var wV, i2, wW, wX, wY, i3, i4, i5, cx, wZ, w0, w1, w2, aw, w3, i6 int32
	var w4, w5, w6, i7, i8, i9, cy, w7, w8, w9, xa, ax, xb, ja, xc, xd int32
	var xe, jb, jc, jd, cz, xf, xg, xh, xi, ay, xj, je, xk, xl, xm, jf int32
	var jg, jh, cA, xn, xo, xp, xq, az, xr, ji, xs, xt, xu, jj, jk, jl int32
	var cB, xv, xw, xx, xy, aA, xz, jm, xA, xB, xC, jn, jo, jp, cC, xD int32
	var xE, xF, xG, aB, xH, jq, xI, xJ, xK, jr, js, jt, cD, xL, xM, xN int32
	var xO, aC, xP, ju, xQ, xR, xS, jv, jw, jx, cE, xT, xU, xV, xW, aD int32
	var xX, jy, xY, xZ, x0, jz, jA, jB, cF, x1, x2, x3, x4, aE, x5, jC int32
	var x6, x7, x8, jD, jE, jF, cG, x9, ya, yb, yc, aF, yd, jG, ye, yf int32
	var yg, jH, jI, jJ, cH, yh, yi, yj, yk, aG, yl, jK, ym, yn, yo, jL int32
	var jM, aO, jN, yp, yq, aP, yr, jO, jP, jQ, ys, dA, dB, yt, aH, yu int32
	var jR, aQ, yv, yw, yx, jS, jT, jU, jV, yy, dC, yz, yA, yB, yC, yD int32
	var jW, jX, cT, cU, cV, yE, yF, yG, cW, jY, jZ, j0, yH, yI, yJ, yK int32
	var yL, aR, j1, j2, yM, yN, yO, j3, j4, yP, yQ, aS, j5, j6, yR, yS int32
	var yT, j7, j8, yU, yV, aT, j9, ka, yW, yX, yY, kb, kc, yZ, y0, aU int32
	var kd, ke, y1, y2, y3, kf, kg, y4, y5, aV, kh, ki, y6, y7, y8, kj int32
	var kk, y9, za, aW, kl, km, zb, zc, zd, kn, ko, ze, zf, aX, kp, kq int32
	var zg, zh, zi, kr, ks, zj, zk, aY, kt, ku, zl, zm, zn, kv, kw, zo int32
	var zp, aZ, kx, ky, zq, zr, zs, kz, kA, zt, zu, a0, kB, kC, zv, zw int32
	var zx, kD, kE, zy, zz, a1, kF, kG, zA, zB, zC, kH, kI, zD, zE, a2 int32
	var kJ, kK, zF, zG, zH, kL, kM, zI, zJ, a3, kN, kO, zK, zL, zM, kP int32
	var kQ, zN, zO, a4, kR, kS, zP, zQ, zR, kT, kU, zS, zT, a5, kV, kW int32
	var zU, zV, zW, kX, kY, zX, zY, a6, kZ, k0, zZ, z0, z1, k1, k2, z2 int32
	var z3, a7, k3, k4, z4, z5, z6, k5, k6, z7, z8, a8, k7, k8, z9, Aa int32
	var Ab, k9, la, Ac, Ad, a9, lb, lc, Ae, Af, Ag, ld, le, Ah, Ai, ba int32
	var lf, lg, Aj, Ak, Al, lh, li, Am, An, bb, lj, lk, Ao, Ap, Aq, ll int32
	var lm, Ar, As, bc, ln, lo, At, Au, Av, lp, lq, Aw, Ax, bd, lr, ls int32
	var Ay, Az, AA, lt, lu, AB, AC, be, lv, lw, AD, AE, AF, lx, ly, AG int32
	var AH, bf, lz, lA, AI, AJ, AK, lB, lC, AL, AM, bg, lD, lE, AN, AO int32
	var AP, lF, lG, AQ, AR, bh, lH, lI, AS, AT, AU, lJ, lK, AV, AW, bi int32
	var lL, lM, AX, AY, AZ, lN, lO, A0, A1, bj, lP, lQ, A2, A3, A4, lR int32
	var lS, A5, A6, bk, lT, lU, A7, A8, A9, lV, lW, Ba, Bb, bl, lX, lY int32
	var Bc, Bd, Be, lZ, l1, Bf, Bg, bm, l2, l3, Bh, Bi, Bj, l4, l5, Bk int32
	var Bl, bn, l6, l7, Bm, Bn, Bo, l8, l9, Bp, Bq, bo, ma, mb, Br, Bs int32
	var Bt, mc, md, Bu, Bv, bp, me, mf, Bw, Bx, By, mg, mh, Bz, BA, bq int32
	var mi, mj, BB, BC, BD, mk, ml, BE, BF, br, mm, mn, BG, BH, BI, mo int32
	var mp, BJ, BK, bs, mq, mr, BL, BM, BN, ms, mt, BO, BP, bt, mu, mv int32
	var BQ, BR, BS, mw, mx, BT, BU, bu, my, mz, BV, BW, BX, mA, mB, BY int32
	var BZ, bv, mC, mD, B0, B1, B2, mE, mF, B3, B4, bw, mG, mH, B5, B6 int32
	var B7, mI, mJ, B8, B9, bx, mK, mL, Ca, Cb, Cc, mM, mN, Cd, Ce, by int32
	var mO, mP, Cf, Cg, Ch, mQ, mR, Ci, Cj, bz, mS, mT, Ck, Cl, Cm, mU int32
	var mV, Cn, Co, bA, mW, mX, Cp, Cq, Cr, mY, mZ, bB, m0, m1, Cs, Ct int32
	var Cu, m2, m3, b, c, d, m4, m5, aI, aJ, m6, m7, m8, Cv, Cw, Cx int32
	var dD, dE, m9, na, e, f, Cy, nb, Cz, CA, dF, nc, cX, CB, nd, ne int32
	var CC, CD, CE, CF, CG, CH, nf, dG int32
	var CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = np, oY, o6, pe, pm, pu, pC, pK, pS, p0, p8, qg, qo, qw, qE, qM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qU, q2, ra, rn, rv, rD, rL, rT, r1, r9, sh, sp, sx, sF, sN, sV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s3, tb, tj, tr, tz, tH, tP, tY, ud, un, ux, uH, uP, u4, ve, vo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vy, vG, vV, v5, wf, wp, wx, wF, wN, wV, w3, xb, xj, xr, xz, xH
	_, _, _, _, _ = xP, xX, x5, yd, yl
	cI = 0
	ng = m.G0
	h = ng - 288
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = cI
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = cI
	nh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[0])))
	if dH == cI {
		goto bA
	}
	if dH == l0 {
		dG = cI
		goto g
	}
	ni = m.G1
	nj = m.G6
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+119108)
	a = m.M
	dG = -1
g:
	m.G0 = h + 288
	return dG
bA:
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = l0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI + 1
bB:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[0]))) = l0
	cJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1]))) = cJ
	cY = 0
	if cJ != 0 {
		goto bC
	}
	e = cY
	f = 1
b:
	Cy = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[0])))
	if nb == 0 {
		goto bD
	}
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[1])))
	if e^1|base.B2i32(CA == 0) != 0 {
		cX = nb
		goto bE
	}
	dF = m.G1
	Fn2452(m, dF+36027, f, dF+2445)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
	if nc == 0 {
		goto d
	}
	cX = nc
bE:
	CB = m.G1
	*(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[0]))) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nd {
		goto d
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ne
	if ne != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
d:
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[0])))
	if CH != 0 {
		goto bF
	}
	nf = -1
bG:
	dG = nf
	goto g
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dK + 1
bH:
	dL = m.G1
	dM = m.Env.PyImport_AddModuleRef(m, dL+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[2]))) = dM
	if dM == 0 {
		e = cY
		f = 1
		goto b
	}
	dN = m.G1
	dO = m.Env.PyImport_AddModuleRef(m, dN+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[3]))) = dO
	if dO == 0 {
		e = cY
		f = 1
		goto b
	}
	dP = 0
	cZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	nm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	nn = m.Env.PyObject_SetAttrString(m, nl, cZ+93996, nm)
	a = m.M
	if !(dP <= nn) {
		e = dP
		f = 1
		goto b
	}
	no = m.G7
	c0 = *(*int32)(unsafe.Add(a, uint32(no)))
	if c0&-65536 == 51314688 {
		goto bI
	}
	dQ = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(c0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(c0)>>(uint(dQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c1 + 36032
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c1 + 53884
	dR = h + 48
	np = m.Env.PyOS_snprintf(m, dR, int32(200), c1+71310, h+dQ)
	a = m.M
	dS = 1
	c2 = 0
	nq = m.Env.PyErr_WarnEx(m, c2, dR, dS)
	a = m.M
	if nq < c2 {
		e = c2
		f = dS
		goto b
	}
bI:
	dT = 0
	nr = m.G1
	dU = m.Env.PyTuple_New(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[4]))) = dU
	if dU == 0 {
		e = dT
		f = 1
		goto b
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, dW+122704, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[5]))) = dX
	if dX == 0 {
		e = dV
		f = 1
		goto b
	}
	dY = 0
	dZ = m.G1
	d0 = m.Env.PyUnicode_FromStringAndSize(m, dZ+122704, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[6]))) = d0
	if d0 == 0 {
		e = dY
		f = 1
		goto b
	}
	c3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, c3, int32(3746))
	a = m.M
	if n == c3 {
		e = c3
		f = 1
		goto b
	}
	bC = n + 16
	d1 = 0
	d2 = d1
	c4 = d1
bJ:
	ns = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+218944+c4))))
	aK = d2
	cK = nt | 65280
	C = c4 + 1
bK:
	if cK&1 == 0 {
		goto bL
	}
	nu = m.G1
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(nu+218944+C))))
	*(*uint8)(unsafe.Add(a, uint32(bC+aK))) = uint8(nv)
	d3 = 1
	cM = aK + d3
	cN = C + d3
bM:
	if 3746 <= uint32(cM) {
		goto bN
	}
	if cK&512 == 0 {
		d2 = cM
		c4 = cN
		goto bJ
	}
	aK = cM
	cK = int32(uint32(cK) >> 1)
	C = cN
	goto bK
bN:
	if cN != 2120 {
		goto bO
	}
	c9 = 0
	da = c9
	cO = c9
	db = c9
bP:
	nz = m.G1
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(nz+217936+cO))))
	d7 = nA & 511
	d8 = 0
	cP = m.Env.PyUnicode_DecodeUTF8(m, bC+da, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cP
	if cP == d8 {
		cQ = cP
		goto h
	}
	if uint32(db) < 21 {
		cQ = cP
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	cQ = nB
h:
	if cQ != 0 {
		goto bQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	e = 0
	f = 1
	goto b
bL:
	d4 = C + 2
	nw = m.G1
	d5 = nw + 218944 + C
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	c5 = d6 & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d5+1))))
	if d6 <= -1 {
		goto bR
	}
	c6 = d4
	cL = bD
	c7 = c5
j:
	c8 = cL + 3
	if c8 == 0 {
		goto bS
	}
	base.MemoryCopy(m, bC+aK, bC+(aK-(c7+cL))+-3, c8)
bS:
	cM = c8 + aK
	cN = c6
	goto bM
bR:
	if !(base.I32_extend8_s(bD) < 0) {
		c6 = d4
		cL = bD & 31
		c7 = bD<<2&384 + c5
		goto j
	}
	nx = m.G1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(nx+218944+C+2))))
	c6 = C + 3
	cL = ny
	c7 = bD<<7&16256 + c5
	goto j
bO:
	Cv = m.G1
	Cw = m.G6
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	m.Env.PyErr_SetString(m, Cx, Cv+70322)
	a = m.M
	dD = 0
	dE = 1
	m9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < m9 {
		e = dD
		f = dE
		goto b
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = na
	if na != 0 {
		e = dD
		f = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dD
	f = dE
	goto b
bT:
	dc = eb
	cR = -140
bU:
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+218800+cR+140))))
	ef = m.Env.PyBytes_FromStringAndSize(m, bC+dc, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed+915796+cR+1444))) = ef
	if ef != 0 {
		goto bV
	}
	dd = 0
	de = 1
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eg {
		e = dd
		f = de
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eh
	if eh != 0 {
		e = dd
		f = de
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dd
	f = de
	goto b
bQ:
	nC = m.G1
	*(*int32)(unsafe.Add(a, uint32(nC+915796+cO+444))) = cQ
	eb = da + d7
	ec = db + 1
	if ec != 215 {
		da = eb
		cO = cO + 4
		db = ec
		goto bP
	}
	goto bT
bW:
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	df = 444
bX:
	el = 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD+915796+df)))
	nF = m.Env.PyObject_Hash(m, nE)
	a = m.M
	if nF == -1 {
		goto bY
	}
	em = df + 4
	if em != 1444 {
		df = em
		goto bX
	}
	cS = 0
	nG = m.G1
	en = m.Env.PyLong_FromLong(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[7]))) = en
	if en == cS {
		e = cS
		f = el
		goto b
	}
	eo = 1
	nH = m.G1
	ep = m.Env.PyLong_FromLong(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[8]))) = ep
	if ep == 0 {
		e = cS
		f = eo
		goto b
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto c
	}
	nJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = nJ
	eq = 1
	bE = m.Env.PyTuple_Pack(m, eq, h)
	a = m.M
	if bE == 0 {
		goto bZ
	}
	er = m.G1
	es = Fn2429(m, 0, er+766304, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[9]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		ev = es
		goto b0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eu
	if eu != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b1:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[9])))
	ev = nL
b0:
	if ev != 0 {
		goto l
	}
bZ:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto l
	}
	e = 1
	f = eq
	goto b
bV:
	ei = cR + 4
	if ei != 0 {
		dc = dc + ee
		cR = ei
		goto bU
	}
	goto bW
c:
	m8 = 1
	e = m8
	f = m8
	goto b
e:
	if aJ == 0 {
		e = g
		f = aI
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m6 {
		e = g
		f = aI
		goto b
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m7
	if m7 != 0 {
		e = g
		f = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = g
	f = aI
	goto b
a:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		aI = b
		aJ = d
		goto e
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		aI = b
		aJ = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = b
	aJ = d
	goto e
bY:
	e = 0
	f = el
	goto b
l:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto c
	}
	dg = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[9])))
	ew = Fn2429(m, nO, dg+766392, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[10]))) = ew
	if ew != 0 {
		goto b2
	}
	nP = m.Env.PyErr_Occurred(m)
	a = m.M
	if nP != 0 {
		goto c
	}
b2:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[11])))
	if nR == 0 {
		goto b3
	}
	dh = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[0])))
	nT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[12])))
	nU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[13])))
	nV = m.Env.PyObject_SetAttr(m, nS, nT, nU)
	a = m.M
	if nV < 0 {
		goto c
	}
b3:
	di = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if di == 0 {
		goto c
	}
	nW = m.G1
	nX = m.Env.PyDict_GetItemString(m, di, nW+36032)
	a = m.M
	if nX != 0 {
		goto b4
	}
	ex = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[0])))
	nZ = m.Env.PyDict_SetItemString(m, di, ex+36032, nY)
	a = m.M
	if nZ < 0 {
		goto c
	}
b4:
	n0 = Fn2430(m)
	a = m.M
	if n0 < 0 {
		goto c
	}
	n1 = Fn2431(m)
	a = m.M
	if n1 < 0 {
		goto c
	}
	n2 = Fn2432(m)
	a = m.M
	if n2 < 0 {
		goto c
	}
	n3 = Fn2433(m)
	a = m.M
	if n3 < 0 {
		goto c
	}
	n4 = Fn2434(m)
	a = m.M
	if n4 < 0 {
		goto c
	}
	n5 = Fn2435(m)
	a = m.M
	if n5 < 0 {
		goto c
	}
	n6 = Fn2436(m)
	a = m.M
	if n6 < 0 {
		goto c
	}
	n7 = Fn2437(m)
	a = m.M
	if n7 < 0 {
		goto c
	}
	n8 = Fn2438(m)
	a = m.M
	if n8 < 0 {
		goto c
	}
	n9 = Fn2439(m)
	a = m.M
	if n9 < 0 {
		goto c
	}
	g = 1
	oa = Fn2440(m)
	a = m.M
	if !(0 <= oa) {
		e = g
		f = 1
		goto b
	}
	i = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ob
	CI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = CI
	oc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = od
	CJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = CJ
	oe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = of
	og = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = ok
	CK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = CO
	ol = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = om
	CP = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(h)+160)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(h)+168)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = CS
	on = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(h)+200)) = or
	os = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(h)+244)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = oJ
	aL = Fn2441(m, h+48, 57)
	a = m.M
	if aL == 0 {
		e = g
		f = 13
		goto b
	}
	dj = 0
	ey = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	oL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[60])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aL)
	a = m.M
	if !(dj <= oM) {
		b = 13
		c = aL
		d = dj
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	eB = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[61])))
	o = Fn2442(m, oO, h+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = o
	if o == 0 {
		e = g
		f = 22
		goto b
	}
	eC = 22
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[14])))
	aM = Fn2443(m, o, oQ)
	a = m.M
	if aM == 0 {
		b = eC
		c = o
		d = dj
		goto a
	}
	eD = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	oS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[62])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, aM)
	a = m.M
	if !(0 <= oT) {
		b = eC
		c = o
		d = aM
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	eI = 0
	bF = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[43])))
	oV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[63])))
	oW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	oX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
	D = Fn2444(m, bF+765264, oU, eI, oV, oW, oX)
	a = m.M
	if D == 0 {
		e = g
		f = 27
		goto b
	}
	oY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	eJ = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	o0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[43])))
	o1 = m.Env.PyDict_SetItem(m, oZ, o0, D)
	a = m.M
	if !(0 <= o1) {
		b = 27
		c = D
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	eM = 0
	bG = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[40])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[63])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[65])))
	E = Fn2444(m, bG+765280, o2, eM, o3, o4, o5)
	a = m.M
	if E == 0 {
		e = g
		f = 31
		goto b
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	eN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	o8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[40])))
	o9 = m.Env.PyDict_SetItem(m, o7, o8, E)
	a = m.M
	if !(0 <= o9) {
		b = 31
		c = E
		d = eM
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eO {
		goto q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eP
	if eP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	eQ = 0
	bH = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[21])))
	pb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[63])))
	pc = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	pd = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	F = Fn2444(m, bH+765296, pa, eQ, pb, pc, pd)
	a = m.M
	if F == 0 {
		e = g
		f = 35
		goto b
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	eR = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[21])))
	ph = m.Env.PyDict_SetItem(m, pf, pg, F)
	a = m.M
	if !(0 <= ph) {
		b = 35
		c = F
		d = eQ
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto r
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	eU = 0
	bI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[48])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[63])))
	pk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	pl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67])))
	G = Fn2444(m, bI+765312, pi, eU, pj, pk, pl)
	a = m.M
	if G == 0 {
		e = g
		f = 39
		goto b
	}
	pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	eV = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	po = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
	pp = m.Env.PyDict_SetItem(m, pn, po, G)
	a = m.M
	if !(0 <= pp) {
		b = 39
		c = G
		d = eU
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	eY = 0
	bJ = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[63])))
	ps = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	pt = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[68])))
	H = Fn2444(m, bJ+765328, pq, eY, pr, ps, pt)
	a = m.M
	if H == 0 {
		e = g
		f = 43
		goto b
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	eZ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	pw = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[23])))
	px = m.Env.PyDict_SetItem(m, pv, pw, H)
	a = m.M
	if !(0 <= px) {
		b = 43
		c = H
		d = eY
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	e2 = 0
	bK = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25])))
	pz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[63])))
	pA = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	pB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
	I = Fn2444(m, bK+765344, py, e2, pz, pA, pB)
	a = m.M
	if I == 0 {
		e = g
		f = 47
		goto b
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	e3 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	pE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[25])))
	pF = m.Env.PyDict_SetItem(m, pD, pE, I)
	a = m.M
	if !(0 <= pF) {
		b = 47
		c = I
		d = e2
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e4 {
		goto u
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	e6 = 0
	bL = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	pH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[63])))
	pI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[70])))
	J = Fn2444(m, bL+765360, pG, e6, pH, pI, pJ)
	a = m.M
	if J == 0 {
		e = g
		f = 53
		goto b
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	e7 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	pM = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[50])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, J)
	a = m.M
	if !(0 <= pN) {
		b = 53
		c = J
		d = e6
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	fa = 0
	bM = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	pP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[63])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	pR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[71])))
	K = Fn2444(m, bM+765376, pO, fa, pP, pQ, pR)
	a = m.M
	if K == 0 {
		e = g
		f = 57
		goto b
	}
	pS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	fb = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	pU = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[58])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, K)
	a = m.M
	if !(0 <= pV) {
		b = 57
		c = K
		d = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fc {
		goto w
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fd
	if fd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	fe = 0
	bN = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[72])))
	pX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[63])))
	pY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[73])))
	L = Fn2444(m, bN+765392, pW, fe, pX, pY, pZ)
	a = m.M
	if L == 0 {
		e = g
		f = 61
		goto b
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	ff = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[72])))
	p3 = m.Env.PyDict_SetItem(m, p1, p2, L)
	a = m.M
	if !(0 <= p3) {
		b = 61
		c = L
		d = fe
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	fi = 0
	bO = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[74])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[63])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[75])))
	N = Fn2444(m, bO+765408, p4, fi, p5, p6, p7)
	a = m.M
	if N == 0 {
		e = g
		f = 65
		goto b
	}
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	fj = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	qa = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[74])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, N)
	a = m.M
	if !(0 <= qb) {
		b = 65
		c = N
		d = fi
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	fm = 0
	bP = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	qd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[63])))
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	O = Fn2444(m, bP+765424, qc, fm, qd, qe, qf)
	a = m.M
	if O == 0 {
		e = g
		f = 69
		goto b
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	fn = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	qi = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[35])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, O)
	a = m.M
	if !(0 <= qj) {
		b = 69
		c = O
		d = fm
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	fq = 0
	bQ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[36])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[63])))
	qm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	P = Fn2444(m, bQ+765440, qk, fq, ql, qm, qn)
	a = m.M
	if P == 0 {
		e = g
		f = 73
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fr = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[1])))
	qq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[36])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, P)
	a = m.M
	if !(0 <= qr) {
		b = 73
		c = P
		d = fq
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	fu = 0
	bR = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[14])))
	qt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[63])))
	qu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	qv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	Q = Fn2444(m, bR+765456, qs, fu, qt, qu, qv)
	a = m.M
	if Q == 0 {
		e = g
		f = 79
		goto b
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fv = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	qy = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[14])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, Q)
	a = m.M
	if !(0 <= qz) {
		b = 79
		c = Q
		d = fu
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	fy = 0
	bS = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[15])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[63])))
	qC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	qD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[79])))
	R = Fn2444(m, bS+765472, qA, fy, qB, qC, qD)
	a = m.M
	if R == 0 {
		e = g
		f = 83
		goto b
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fz = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	qG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[15])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, R)
	a = m.M
	if !(0 <= qH) {
		b = 83
		c = R
		d = fy
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fA {
		goto C
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fB
	if fB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	fC = 0
	bT = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[80])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[63])))
	qK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	qL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[81])))
	S = Fn2444(m, bT+765488, qI, fC, qJ, qK, qL)
	a = m.M
	if S == 0 {
		e = g
		f = 87
		goto b
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fD = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	qO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[80])))
	qP = m.Env.PyDict_SetItem(m, qN, qO, S)
	a = m.M
	if !(0 <= qP) {
		b = 87
		c = S
		d = fC
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	fG = 0
	bU = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[22])))
	qR = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[63])))
	qS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	qT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[82])))
	T = Fn2444(m, bU+765504, qQ, fG, qR, qS, qT)
	a = m.M
	if T == 0 {
		e = g
		f = 91
		goto b
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	fH = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	qW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[22])))
	qX = m.Env.PyDict_SetItem(m, qV, qW, T)
	a = m.M
	if !(0 <= qX) {
		b = 91
		c = T
		d = fG
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto E
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	fK = 0
	bV = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[63])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[83])))
	U = Fn2444(m, bV+765520, qY, fK, qZ, q0, q1)
	a = m.M
	if U == 0 {
		e = g
		f = 95
		goto b
	}
	q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	fL = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[1])))
	q4 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[30])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, U)
	a = m.M
	if !(0 <= q5) {
		b = 95
		c = U
		d = fK
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	fO = 0
	bW = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[63])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[84])))
	V = Fn2444(m, bW+765536, q6, fO, q7, q8, q9)
	a = m.M
	if V == 0 {
		e = g
		f = 99
		goto b
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	fP = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	rc = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[31])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, V)
	a = m.M
	if !(0 <= rd) {
		b = 99
		c = V
		d = fO
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[31])))
	aN = Fn2445(m, rf)
	a = m.M
	if aN == 0 {
		e = g
		f = 102
		goto b
	}
	fS = 0
	fT = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	rh = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[32])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, aN)
	a = m.M
	if !(fS <= ri) {
		b = 102
		c = aN
		d = fS
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fW = 0
	bX = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[42])))
	rk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
	rl = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	rm = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	W = Fn2444(m, bX+765552, rj, fW, rk, rl, rm)
	a = m.M
	if W == 0 {
		e = g
		f = 104
		goto b
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	fX = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	rp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[42])))
	rq = m.Env.PyDict_SetItem(m, ro, rp, W)
	a = m.M
	if !(0 <= rq) {
		b = 104
		c = W
		d = fW
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	f0 = 0
	bY = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[46])))
	rs = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[63])))
	rt = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	ru = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[86])))
	X = Fn2444(m, bY+765568, rr, f0, rs, rt, ru)
	a = m.M
	if X == 0 {
		e = g
		f = 108
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	f1 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	rx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[46])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, X)
	a = m.M
	if !(0 <= ry) {
		b = 108
		c = X
		d = f0
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	f4 = 0
	bZ = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	rA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	rB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	rC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	Y = Fn2444(m, bZ+765584, rz, f4, rA, rB, rC)
	a = m.M
	if Y == 0 {
		e = g
		f = 112
		goto b
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f5 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	rF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[47])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, Y)
	a = m.M
	if !(0 <= rG) {
		b = 112
		c = Y
		d = f4
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto K
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	f8 = 0
	b0 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[44])))
	rI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[63])))
	rJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	rK = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[88])))
	Z = Fn2444(m, b0+765600, rH, f8, rI, rJ, rK)
	a = m.M
	if Z == 0 {
		e = g
		f = 116
		goto b
	}
	rL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	f9 = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[1])))
	rN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[44])))
	rO = m.Env.PyDict_SetItem(m, rM, rN, Z)
	a = m.M
	if !(0 <= rO) {
		b = 116
		c = Z
		d = f8
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ga {
		goto L
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gb
	if gb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gc = 0
	b1 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[49])))
	rQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[63])))
	rR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	rS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[89])))
	aa = Fn2444(m, b1+765616, rP, gc, rQ, rR, rS)
	a = m.M
	if aa == 0 {
		e = g
		f = 120
		goto b
	}
	rT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	gd = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	rV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[49])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, aa)
	a = m.M
	if !(0 <= rW) {
		b = 120
		c = aa
		d = gc
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gg = 0
	b2 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[51])))
	rY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[63])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[90])))
	ab = Fn2444(m, b2+765632, rX, gg, rY, rZ, r0)
	a = m.M
	if ab == 0 {
		e = g
		f = 124
		goto b
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	gh = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	r3 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, ab)
	a = m.M
	if !(0 <= r4) {
		b = 124
		c = ab
		d = gg
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gi {
		goto N
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gj
	if gj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gk = 0
	b3 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[52])))
	r6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[63])))
	r7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	ac = Fn2444(m, b3+765648, r5, gk, r6, r7, r8)
	a = m.M
	if ac == 0 {
		e = g
		f = 128
		goto b
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	gl = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	sb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[52])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, ac)
	a = m.M
	if !(0 <= sc) {
		b = 128
		c = ac
		d = gk
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	gp = 0
	b4 = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[53])))
	se = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[63])))
	sf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	sg = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	ad = Fn2444(m, b4+765664, sd, gp, se, sf, sg)
	a = m.M
	if ad == 0 {
		e = g
		f = 132
		goto b
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gq = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	sj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[53])))
	sk = m.Env.PyDict_SetItem(m, si, sj, ad)
	a = m.M
	if !(0 <= sk) {
		b = 132
		c = ad
		d = gp
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	gt = 0
	b5 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	sm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[63])))
	sn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	so = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[93])))
	ae = Fn2444(m, b5+765680, sl, gt, sm, sn, so)
	a = m.M
	if ae == 0 {
		e = g
		f = 136
		goto b
	}
	sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	gu = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	sr = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[54])))
	ss = m.Env.PyDict_SetItem(m, sq, sr, ae)
	a = m.M
	if !(0 <= ss) {
		b = 136
		c = ae
		d = gt
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	gx = 0
	b6 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[56])))
	su = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	sv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[94])))
	af = Fn2444(m, b6+765696, st, gx, su, sv, sw)
	a = m.M
	if af == 0 {
		e = g
		f = 140
		goto b
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	gy = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	sz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[56])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, af)
	a = m.M
	if !(0 <= sA) {
		b = 140
		c = af
		d = gx
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	gB = 0
	b7 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	sC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[63])))
	sD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	sE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[95])))
	ag = Fn2444(m, b7+765712, sB, gB, sC, sD, sE)
	a = m.M
	if ag == 0 {
		e = g
		f = 144
		goto b
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	gC = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[1])))
	sH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[57])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, ag)
	a = m.M
	if !(0 <= sI) {
		b = 144
		c = ag
		d = gB
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	gF = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[59])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[63])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[96])))
	ah = Fn2444(m, b8+765728, sJ, gF, sK, sL, sM)
	a = m.M
	if ah == 0 {
		e = g
		f = 148
		goto b
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	gG = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	sP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[59])))
	sQ = m.Env.PyDict_SetItem(m, sO, sP, ah)
	a = m.M
	if !(0 <= sQ) {
		b = 148
		c = ah
		d = gF
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	gJ = 0
	b9 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[18])))
	sS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[63])))
	sT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	sU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[97])))
	ai = Fn2444(m, b9+765744, sR, gJ, sS, sT, sU)
	a = m.M
	if ai == 0 {
		e = g
		f = 154
		goto b
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gK = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	sX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[18])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ai)
	a = m.M
	if !(0 <= sY) {
		b = 154
		c = ai
		d = gJ
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto U
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	gN = 0
	ca = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[98])))
	s0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[63])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[99])))
	aj = Fn2444(m, ca+765760, sZ, gN, s0, s1, s2)
	a = m.M
	if aj == 0 {
		e = g
		f = 161
		goto b
	}
	s3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gO = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[1])))
	s5 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[98])))
	s6 = m.Env.PyDict_SetItem(m, s4, s5, aj)
	a = m.M
	if !(0 <= s6) {
		b = 161
		c = aj
		d = gN
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto V
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	gR = 0
	cb = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[19])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[63])))
	s9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	ta = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[100])))
	ak = Fn2444(m, cb+765776, s7, gR, s8, s9, ta)
	a = m.M
	if ak == 0 {
		e = g
		f = 165
		goto b
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gS = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[1])))
	td = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[19])))
	te = m.Env.PyDict_SetItem(m, tc, td, ak)
	a = m.M
	if !(0 <= te) {
		b = 165
		c = ak
		d = gR
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto W
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	gV = 0
	cc = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[20])))
	tg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[63])))
	th = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	ti = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[101])))
	al = Fn2444(m, cc+765792, tf, gV, tg, th, ti)
	a = m.M
	if al == 0 {
		e = g
		f = 173
		goto b
	}
	tj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gW = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[1])))
	tl = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[20])))
	tm = m.Env.PyDict_SetItem(m, tk, tl, al)
	a = m.M
	if !(0 <= tm) {
		b = 173
		c = al
		d = gV
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gX {
		goto X
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gY
	if gY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	gZ = 0
	cd = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	to = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[63])))
	tp = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	tq = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	am = Fn2444(m, cd+765808, tn, gZ, to, tp, tq)
	a = m.M
	if am == 0 {
		e = g
		f = 177
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	g0 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[1])))
	tt = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[24])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, am)
	a = m.M
	if !(0 <= tu) {
		b = 177
		c = am
		d = gZ
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	g3 = 0
	ce = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[103])))
	tw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[63])))
	tx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	ty = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[104])))
	an = Fn2444(m, ce+765824, tv, g3, tw, tx, ty)
	a = m.M
	if an == 0 {
		e = g
		f = 181
		goto b
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	g4 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
	tB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[103])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, an)
	a = m.M
	if !(0 <= tC) {
		b = 181
		c = an
		d = g3
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g5 {
		goto Z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g6
	if g6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	g7 = 0
	cf = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[55])))
	tE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[63])))
	tF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	tG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[105])))
	ao = Fn2444(m, cf+765840, tD, g7, tE, tF, tG)
	a = m.M
	if ao == 0 {
		e = g
		f = 189
		goto b
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	tJ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[55])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, ao)
	a = m.M
	if !(0 <= tK) {
		b = 189
		c = ao
		d = g7
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aa
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	cg = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	tM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[63])))
	tN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	tO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[106])))
	p = Fn2444(m, cg+765856, tL, 0, tM, tN, tO)
	a = m.M
	if p == 0 {
		e = g
		f = 193
		goto b
	}
	tP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	tQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = dk
	hb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hb + 1
b5:
	hc = 0
	hd = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	tS = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[41])))
	tT = m.Env.PyDict_SetItem(m, tR, tS, p)
	a = m.M
	if !(hc <= tT) {
		b = 193
		c = p
		d = hc
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	hg = 0
	ch = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[17])))
	tV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[63])))
	tW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	tX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[108])))
	ap = Fn2444(m, ch+765872, tU, hg, tV, tW, tX)
	a = m.M
	if ap == 0 {
		e = g
		f = 234
		goto b
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[17])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, ap)
	a = m.M
	if !(0 <= t1) {
		b = 234
		c = ap
		d = hg
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	dl = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[16])))
	t3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[63])))
	t4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[109])))
	j = Fn2446(m, t2, t3, t4)
	a = m.M
	if j == 0 {
		e = g
		f = 240
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t6 = m.G9
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[110])))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[111])))
	if t5 != t6 {
		goto b6
	}
	t7 = m.Env.PyDict_SetItem(m, j, hm, hl)
	a = m.M
	hn = t7
b7:
	ho = 0
	if ho <= hn {
		goto b8
	}
	b = 248
	c = j
	d = ho
	goto a
b6:
	t8 = m.Env.PyObject_SetItem(m, j, hm, hl)
	a = m.M
	hn = t8
	goto b7
b8:
	dm = 0
	hp = 250
	ci = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[112])))
	ua = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	ub = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	uc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[113])))
	q = Fn2444(m, ci+765888, t9, dm, ua, ub, uc)
	a = m.M
	if q == dm {
		b = hp
		c = j
		d = dm
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uf = m.G9
	ug = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[114])))
	if ue != uf {
		goto b9
	}
	uh = m.Env.PyDict_SetItem(m, j, hq, q)
	a = m.M
	hr = uh
ca:
	if 0 <= hr {
		goto cb
	}
	b = hp
	c = j
	d = q
	goto a
b9:
	ui = m.Env.PyObject_SetItem(m, j, hq, q)
	a = m.M
	hr = ui
	goto ca
cb:
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto ad
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	dn = 0
	hu = 268
	cj = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[115])))
	uk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[63])))
	ul = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	um = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[116])))
	r = Fn2444(m, cj+765904, uj, dn, uk, ul, um)
	a = m.M
	if r == dn {
		b = hu
		c = j
		d = dn
		goto a
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	up = m.G9
	uq = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[117])))
	if uo != up {
		goto cc
	}
	ur = m.Env.PyDict_SetItem(m, j, hv, r)
	a = m.M
	hw = ur
cd:
	if 0 <= hw {
		goto ce
	}
	b = hu
	c = j
	d = r
	goto a
cc:
	us = m.Env.PyObject_SetItem(m, j, hv, r)
	a = m.M
	hw = us
	goto cd
ce:
	hx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hx {
		goto ae
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hy
	if hy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	do = 0
	hz = 271
	ck = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[118])))
	uu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[119])))
	s = Fn2444(m, ck+765920, ut, do, uu, uv, uw)
	a = m.M
	if s == do {
		b = hz
		c = j
		d = do
		goto a
	}
	ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uz = m.G9
	uA = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[120])))
	if uy != uz {
		goto cf
	}
	uB = m.Env.PyDict_SetItem(m, j, hA, s)
	a = m.M
	hB = uB
cg:
	if 0 <= hB {
		goto ch
	}
	b = hz
	c = j
	d = s
	goto a
cf:
	uC = m.Env.PyObject_SetItem(m, j, hA, s)
	a = m.M
	hB = uC
	goto cg
ch:
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hC {
		goto af
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hD
	if hD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	dp = 0
	hE = 276
	cl = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[121])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	uF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	t = Fn2444(m, cl+765936, uD, dp, uE, uF, uG)
	a = m.M
	if t == dp {
		b = hE
		c = j
		d = dp
		goto a
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uJ = m.G9
	uK = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[123])))
	if uI != uJ {
		goto ci
	}
	uL = m.Env.PyDict_SetItem(m, j, hF, t)
	a = m.M
	hG = uL
cj:
	if 0 <= hG {
		goto ck
	}
	b = hE
	c = j
	d = t
	goto a
ci:
	uM = m.Env.PyObject_SetItem(m, j, hF, t)
	a = m.M
	hG = uM
	goto cj
ck:
	hH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hH {
		goto ag
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hI
	if hI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	hJ = 240
	hK = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[16])))
	uO = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[4])))
	aq = Fn2447(m, uN, uO, j)
	a = m.M
	if aq == 0 {
		b = hJ
		c = j
		d = 0
		goto a
	}
	uP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	hL = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	uR = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[16])))
	uS = m.Env.PyDict_SetItem(m, uQ, uR, aq)
	a = m.M
	if uS < 0 {
		b = hJ
		c = j
		d = aq
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		goto ah
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	hO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hO {
		goto ai
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hP
	if hP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	dq = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[37])))
	uU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[63])))
	uV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[124])))
	k = Fn2446(m, uT, uU, uV)
	a = m.M
	if k == 0 {
		e = g
		f = 279
		goto b
	}
	uW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uX = m.G9
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[125])))
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[111])))
	if uW != uX {
		goto cl
	}
	uY = m.Env.PyDict_SetItem(m, k, hS, hR)
	a = m.M
	hT = uY
cm:
	hU = 0
	if hU <= hT {
		goto cn
	}
	b = 285
	c = k
	d = hU
	goto a
cl:
	uZ = m.Env.PyObject_SetItem(m, k, hS, hR)
	a = m.M
	hT = uZ
	goto cm
cn:
	dr = 0
	hV = 287
	cm = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[126])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[63])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[127])))
	u = Fn2444(m, cm+765952, u0, dr, u1, u2, u3)
	a = m.M
	if u == dr {
		b = hV
		c = k
		d = dr
		goto a
	}
	u4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u6 = m.G9
	u7 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[114])))
	if u5 != u6 {
		goto co
	}
	u8 = m.Env.PyDict_SetItem(m, k, hW, u)
	a = m.M
	hX = u8
cp:
	if 0 <= hX {
		goto cq
	}
	b = hV
	c = k
	d = u
	goto a
co:
	u9 = m.Env.PyObject_SetItem(m, k, hW, u)
	a = m.M
	hX = u9
	goto cp
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	ds = 0
	h0 = 299
	cn = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[128])))
	vb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[63])))
	vc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	vd = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[129])))
	v = Fn2444(m, cn+765968, va, ds, vb, vc, vd)
	a = m.M
	if v == ds {
		b = h0
		c = k
		d = ds
		goto a
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vg = m.G9
	vh = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[117])))
	if vf != vg {
		goto cr
	}
	vi = m.Env.PyDict_SetItem(m, k, h1, v)
	a = m.M
	h2 = vi
cs:
	if 0 <= h2 {
		goto ct
	}
	b = h0
	c = k
	d = v
	goto a
cr:
	vj = m.Env.PyObject_SetItem(m, k, h1, v)
	a = m.M
	h2 = vj
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h3 {
		goto ak
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h4
	if h4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	dt = 0
	h5 = 302
	co = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[130])))
	vl = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
	vm = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	vn = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[131])))
	w = Fn2444(m, co+765984, vk, dt, vl, vm, vn)
	a = m.M
	if w == dt {
		b = h5
		c = k
		d = dt
		goto a
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vq = m.G9
	vr = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[120])))
	if vp != vq {
		goto cu
	}
	vs = m.Env.PyDict_SetItem(m, k, h6, w)
	a = m.M
	h7 = vs
cv:
	if 0 <= h7 {
		goto cw
	}
	b = h5
	c = k
	d = w
	goto a
cu:
	vt = m.Env.PyObject_SetItem(m, k, h6, w)
	a = m.M
	h7 = vt
	goto cv
cw:
	h8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h8 {
		goto al
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h9
	if h9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	du = 0
	ia = 307
	cp = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	vv = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[63])))
	vw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	vx = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[133])))
	x = Fn2444(m, cp+766000, vu, du, vv, vw, vx)
	a = m.M
	if x == du {
		b = ia
		c = k
		d = du
		goto a
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vA = m.G9
	vB = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[123])))
	if vz != vA {
		goto cx
	}
	vC = m.Env.PyDict_SetItem(m, k, ib, x)
	a = m.M
	ic = vC
cy:
	if 0 <= ic {
		goto cz
	}
	b = ia
	c = k
	d = x
	goto a
cx:
	vD = m.Env.PyObject_SetItem(m, k, ib, x)
	a = m.M
	ic = vD
	goto cy
cz:
	id = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < id {
		goto am
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ie
	if ie != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ig = 279
	ih = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[37])))
	vF = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[4])))
	ar = Fn2447(m, vE, vF, k)
	a = m.M
	if ar == 0 {
		b = ig
		c = k
		d = 0
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ii = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	vI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[37])))
	vJ = m.Env.PyDict_SetItem(m, vH, vI, ar)
	a = m.M
	if vJ < 0 {
		b = ig
		c = k
		d = ar
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ij {
		goto an
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ik
	if ik != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	il = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < il {
		goto ao
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = im
	if im != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dv = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[45])))
	vL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[63])))
	vM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[134])))
	l = Fn2446(m, vK, vL, vM)
	a = m.M
	if l == 0 {
		e = g
		f = 310
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vO = m.G9
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[135])))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[111])))
	if vN != vO {
		goto cA
	}
	vP = m.Env.PyDict_SetItem(m, l, ip, io)
	a = m.M
	iq = vP
cB:
	ir = 0
	if ir <= iq {
		goto cC
	}
	b = 317
	c = l
	d = ir
	goto a
cA:
	vQ = m.Env.PyObject_SetItem(m, l, ip, io)
	a = m.M
	iq = vQ
	goto cB
cC:
	dw = 0
	is = 319
	cq = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[136])))
	vS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[63])))
	vT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	vU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	y = Fn2444(m, cq+766016, vR, dw, vS, vT, vU)
	a = m.M
	if y == dw {
		b = is
		c = l
		d = dw
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vX = m.G9
	vY = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[114])))
	if vW != vX {
		goto cD
	}
	vZ = m.Env.PyDict_SetItem(m, l, it, y)
	a = m.M
	iu = vZ
cE:
	if 0 <= iu {
		goto cF
	}
	b = is
	c = l
	d = y
	goto a
cD:
	v0 = m.Env.PyObject_SetItem(m, l, it, y)
	a = m.M
	iu = v0
	goto cE
cF:
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dx = 0
	ix = 326
	cr = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[138])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[63])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[139])))
	z = Fn2444(m, cr+766032, v1, dx, v2, v3, v4)
	a = m.M
	if z == dx {
		b = ix
		c = l
		d = dx
		goto a
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v7 = m.G9
	v8 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[117])))
	if v6 != v7 {
		goto cG
	}
	v9 = m.Env.PyDict_SetItem(m, l, iy, z)
	a = m.M
	iz = v9
cH:
	if 0 <= iz {
		goto cI
	}
	b = ix
	c = l
	d = z
	goto a
cG:
	wa = m.Env.PyObject_SetItem(m, l, iy, z)
	a = m.M
	iz = wa
	goto cH
cI:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dy = 0
	iC = 329
	cs = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[140])))
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[63])))
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	we = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[141])))
	A = Fn2444(m, cs+766048, wb, dy, wc, wd, we)
	a = m.M
	if A == dy {
		b = iC
		c = l
		d = dy
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wh = m.G9
	wi = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[120])))
	if wg != wh {
		goto cJ
	}
	wj = m.Env.PyDict_SetItem(m, l, iD, A)
	a = m.M
	iE = wj
cK:
	if 0 <= iE {
		goto cL
	}
	b = iC
	c = l
	d = A
	goto a
cJ:
	wk = m.Env.PyObject_SetItem(m, l, iD, A)
	a = m.M
	iE = wk
	goto cK
cL:
	iF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iF {
		goto ar
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iG
	if iG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dz = 0
	iH = 337
	ct = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[142])))
	wm = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[63])))
	wn = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	wo = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[143])))
	B = Fn2444(m, ct+766064, wl, dz, wm, wn, wo)
	a = m.M
	if B == dz {
		b = iH
		c = l
		d = dz
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wr = m.G9
	ws = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[123])))
	if wq != wr {
		goto cM
	}
	wt = m.Env.PyDict_SetItem(m, l, iI, B)
	a = m.M
	iJ = wt
cN:
	if 0 <= iJ {
		goto cO
	}
	b = iH
	c = l
	d = B
	goto a
cM:
	wu = m.Env.PyObject_SetItem(m, l, iI, B)
	a = m.M
	iJ = wu
	goto cN
cO:
	iK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iK {
		goto as
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iL
	if iL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	iM = 310
	iN = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[45])))
	ww = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[4])))
	as = Fn2447(m, wv, ww, l)
	a = m.M
	if as == 0 {
		b = iM
		c = l
		d = 0
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	iO = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	wz = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[45])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, as)
	a = m.M
	if wA < 0 {
		b = iM
		c = l
		d = as
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iP {
		goto at
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iQ
	if iQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iR {
		goto au
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iS
	if iS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	iT = 0
	cu = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[26])))
	wC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[63])))
	wD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	wE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[144])))
	at = Fn2444(m, cu+766080, wB, iT, wC, wD, wE)
	a = m.M
	if at == 0 {
		e = g
		f = 347
		goto b
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	iU = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	wH = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[26])))
	wI = m.Env.PyDict_SetItem(m, wG, wH, at)
	a = m.M
	if !(0 <= wI) {
		b = 347
		c = at
		d = iT
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iV {
		goto av
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iW
	if iW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	iX = 0
	cv = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[145])))
	wK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[63])))
	wL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	wM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[146])))
	au = Fn2444(m, cv+766096, wJ, iX, wK, wL, wM)
	a = m.M
	if au == 0 {
		e = g
		f = 352
		goto b
	}
	wN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	iY = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	wP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[145])))
	wQ = m.Env.PyDict_SetItem(m, wO, wP, au)
	a = m.M
	if !(0 <= wQ) {
		b = 352
		c = au
		d = iX
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iZ {
		goto aw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i0
	if i0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	i1 = 0
	cw = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	wS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[63])))
	wT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	wU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[147])))
	av = Fn2444(m, cw+766112, wR, i1, wS, wT, wU)
	a = m.M
	if av == 0 {
		e = g
		f = 357
		goto b
	}
	wV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	i2 = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	wX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[27])))
	wY = m.Env.PyDict_SetItem(m, wW, wX, av)
	a = m.M
	if !(0 <= wY) {
		b = 357
		c = av
		d = i1
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i3 {
		goto ax
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i4
	if i4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	i5 = 0
	cx = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[148])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[149])))
	aw = Fn2444(m, cx+766128, wZ, i5, w0, w1, w2)
	a = m.M
	if aw == 0 {
		e = g
		f = 365
		goto b
	}
	w3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i6 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	w5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[148])))
	w6 = m.Env.PyDict_SetItem(m, w4, w5, aw)
	a = m.M
	if !(0 <= w6) {
		b = 365
		c = aw
		d = i5
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i7 {
		goto ay
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i8
	if i8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	i9 = 0
	cy = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[28])))
	w8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[63])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	xa = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[150])))
	ax = Fn2444(m, cy+766144, w7, i9, w8, w9, xa)
	a = m.M
	if ax == 0 {
		e = g
		f = 370
		goto b
	}
	xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	ja = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	xd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[28])))
	xe = m.Env.PyDict_SetItem(m, xc, xd, ax)
	a = m.M
	if !(0 <= xe) {
		b = 370
		c = ax
		d = i9
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	jd = 0
	cz = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[29])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[63])))
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	xi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[151])))
	ay = Fn2444(m, cz+766160, xf, jd, xg, xh, xi)
	a = m.M
	if ay == 0 {
		e = g
		f = 375
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	je = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	xl = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[29])))
	xm = m.Env.PyDict_SetItem(m, xk, xl, ay)
	a = m.M
	if !(0 <= xm) {
		b = 375
		c = ay
		d = jd
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	jh = 0
	cA = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[152])))
	xo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[63])))
	xp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
	xq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[153])))
	az = Fn2444(m, cA+766176, xn, jh, xo, xp, xq)
	a = m.M
	if az == 0 {
		e = g
		f = 380
		goto b
	}
	xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ji = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	xt = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[152])))
	xu = m.Env.PyDict_SetItem(m, xs, xt, az)
	a = m.M
	if !(0 <= xu) {
		b = 380
		c = az
		d = jh
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	jl = 0
	cB = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[154])))
	xw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[63])))
	xx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	xy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[155])))
	aA = Fn2444(m, cB+766192, xv, jl, xw, xx, xy)
	a = m.M
	if aA == 0 {
		e = g
		f = 385
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	jm = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	xB = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[154])))
	xC = m.Env.PyDict_SetItem(m, xA, xB, aA)
	a = m.M
	if !(0 <= xC) {
		b = 385
		c = aA
		d = jl
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jn {
		goto aC
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jo
	if jo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	jp = 0
	cC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	xE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
	xF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[1])))
	xG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[156])))
	aB = Fn2444(m, cC+766208, xD, jp, xE, xF, xG)
	a = m.M
	if aB == 0 {
		e = g
		f = 390
		goto b
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	jq = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	xJ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[33])))
	xK = m.Env.PyDict_SetItem(m, xI, xJ, aB)
	a = m.M
	if !(0 <= xK) {
		b = 390
		c = aB
		d = jp
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto aD
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	jt = 0
	cD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[157])))
	xM = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[63])))
	xN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	xO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[158])))
	aC = Fn2444(m, cD+766224, xL, jt, xM, xN, xO)
	a = m.M
	if aC == 0 {
		e = g
		f = 395
		goto b
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	ju = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	xR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[157])))
	xS = m.Env.PyDict_SetItem(m, xQ, xR, aC)
	a = m.M
	if !(0 <= xS) {
		b = 395
		c = aC
		d = jt
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jv {
		goto aE
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jw
	if jw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	jx = 0
	cE = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	xU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[63])))
	xV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	xW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[159])))
	aD = Fn2444(m, cE+766240, xT, jx, xU, xV, xW)
	a = m.M
	if aD == 0 {
		e = g
		f = 400
		goto b
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	jy = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	xZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[34])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, aD)
	a = m.M
	if !(0 <= x0) {
		b = 400
		c = aD
		d = jx
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jz {
		goto aF
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jA
	if jA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	jB = 0
	cF = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	x4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	aE = Fn2444(m, cF+766256, x1, jB, x2, x3, x4)
	a = m.M
	if aE == 0 {
		e = g
		f = 405
		goto b
	}
	x5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	jC = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	x7 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[160])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, aE)
	a = m.M
	if !(0 <= x8) {
		b = 405
		c = aE
		d = jB
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	jF = 0
	cG = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[38])))
	ya = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[63])))
	yb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	yc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[162])))
	aF = Fn2444(m, cG+766272, x9, jF, ya, yb, yc)
	a = m.M
	if aF == 0 {
		e = g
		f = 410
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	jG = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	yf = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[38])))
	yg = m.Env.PyDict_SetItem(m, ye, yf, aF)
	a = m.M
	if !(0 <= yg) {
		b = 410
		c = aF
		d = jF
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jH {
		goto aH
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jI
	if jI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aH:
	jJ = 0
	cH = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	yi = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[63])))
	yj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	yk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[163])))
	aG = Fn2444(m, cH+766288, yh, jJ, yi, yj, yk)
	a = m.M
	if aG == 0 {
		e = g
		f = 415
		goto b
	}
	yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	jK = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	yn = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[39])))
	yo = m.Env.PyDict_SetItem(m, ym, yn, aG)
	a = m.M
	if !(0 <= yo) {
		b = 415
		c = aG
		d = jJ
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jL {
		goto aI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jM
	if jM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2448(m, aO, h+284, h+280, h+276)
	a = m.M
	jN = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[165])))
	aP = Fn2442(m, yq, h+48)
	a = m.M
	if aP == 0 {
		goto aJ
	}
	yr = Fn2449(m, aP)
	a = m.M
	if yr < 0 {
		goto aJ
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jO {
		goto aK
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jP
	if jP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aK:
	jQ = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ys
	dA = 426
	dB = 0
	yt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[165])))
	aH = Fn2442(m, yt, h+48)
	a = m.M
	if aH == dB {
		jW = dA
		jX = dB
		goto aL
	}
	yu = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[166])))
	aQ = Fn2443(m, aH, jR)
	a = m.M
	if aQ == 0 {
		cT = dA
		cU = aH
		cV = dB
		goto aM
	}
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[1])))
	yx = m.Env.PyDict_SetItem(m, yw, jR, aQ)
	a = m.M
	if 0 <= yx {
		goto cP
	}
	cT = dA
	cU = aH
	cV = aQ
aM:
	yE = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yF = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yG = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn2451(m, aO, yE, yF, yG)
	a = m.M
	if cU == 0 {
		aI = cT
		aJ = cV
		goto e
	}
	b = cT
	c = cU
	d = cV
	goto a
aN:
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[43])))
	aR = Fn2445(m, yL)
	a = m.M
	if aR != 0 {
		goto cQ
	}
	e = g
	f = 430
	goto b
cR:
	cW = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = jY
	if cW == jY {
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jZ {
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j0
	if j0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
f:
	yH = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yI = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yJ = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn2451(m, aO, yH, yI, yJ)
	a = m.M
	goto aN
aL:
	cT = jW
	cU = 0
	cV = jX
	goto aM
aJ:
	Fn2427(m, aP)
	a = m.M
	yB = m.G3
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = Fn2450(m, aO, yC)
	a = m.M
	if yD != 0 {
		goto cR
	}
	jW = 422
	jX = 0
	goto aL
cP:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto aO
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	jU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jU {
		goto aP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jV
	if jV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	yy = *(*int32)(unsafe.Add(a, uint32(h)+284))
	Fn2427(m, yy)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = dC
	yz = *(*int32)(unsafe.Add(a, uint32(h)+280))
	Fn2427(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = dC
	yA = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn2427(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = dC
	goto aN
cQ:
	j1 = 0
	j2 = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	yN = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[167])))
	yO = m.Env.PyDict_SetItem(m, yM, yN, aR)
	a = m.M
	if !(j1 <= yO) {
		b = 430
		c = aR
		d = j1
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j3 {
		goto aQ
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j4
	if j4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[40])))
	aS = Fn2445(m, yQ)
	a = m.M
	if aS == 0 {
		e = g
		f = 431
		goto b
	}
	j5 = 0
	j6 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	yS = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[168])))
	yT = m.Env.PyDict_SetItem(m, yR, yS, aS)
	a = m.M
	if !(j5 <= yT) {
		b = 431
		c = aS
		d = j5
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j7 {
		goto aR
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j8
	if j8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[21])))
	aT = Fn2445(m, yV)
	a = m.M
	if aT == 0 {
		e = g
		f = 432
		goto b
	}
	j9 = 0
	ka = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	yX = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[169])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aT)
	a = m.M
	if !(j9 <= yY) {
		b = 432
		c = aT
		d = j9
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kb {
		goto aS
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kc
	if kc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aS:
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[48])))
	aU = Fn2445(m, y0)
	a = m.M
	if aU == 0 {
		e = g
		f = 433
		goto b
	}
	kd = 0
	ke = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[170])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, aU)
	a = m.M
	if !(kd <= y3) {
		b = 433
		c = aU
		d = kd
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kf {
		goto aT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kg
	if kg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[23])))
	aV = Fn2445(m, y5)
	a = m.M
	if aV == 0 {
		e = g
		f = 434
		goto b
	}
	kh = 0
	ki = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	y7 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[171])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, aV)
	a = m.M
	if !(kh <= y8) {
		b = 434
		c = aV
		d = kh
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kj {
		goto aU
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kk
	if kk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[25])))
	aW = Fn2445(m, za)
	a = m.M
	if aW == 0 {
		e = g
		f = 435
		goto b
	}
	kl = 0
	km = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	zc = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[172])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, aW)
	a = m.M
	if !(kl <= zd) {
		b = 435
		c = aW
		d = kl
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aV:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[50])))
	aX = Fn2445(m, zf)
	a = m.M
	if aX == 0 {
		e = g
		f = 436
		goto b
	}
	kp = 0
	kq = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	zh = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[173])))
	zi = m.Env.PyDict_SetItem(m, zg, zh, aX)
	a = m.M
	if !(kp <= zi) {
		b = 436
		c = aX
		d = kp
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kr {
		goto aW
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ks
	if ks != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[14])))
	aY = Fn2445(m, zk)
	a = m.M
	if aY == 0 {
		e = g
		f = 437
		goto b
	}
	kt = 0
	ku = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	zm = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[174])))
	zn = m.Env.PyDict_SetItem(m, zl, zm, aY)
	a = m.M
	if !(kt <= zn) {
		b = 437
		c = aY
		d = kt
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kv {
		goto aX
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kw
	if kw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[15])))
	aZ = Fn2445(m, zp)
	a = m.M
	if aZ == 0 {
		e = g
		f = 438
		goto b
	}
	kx = 0
	ky = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	zr = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[175])))
	zs = m.Env.PyDict_SetItem(m, zq, zr, aZ)
	a = m.M
	if !(kx <= zs) {
		b = 438
		c = aZ
		d = kx
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[80])))
	a0 = Fn2445(m, zu)
	a = m.M
	if a0 == 0 {
		e = g
		f = 439
		goto b
	}
	kB = 0
	kC = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	zw = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[176])))
	zx = m.Env.PyDict_SetItem(m, zv, zw, a0)
	a = m.M
	if !(kB <= zx) {
		b = 439
		c = a0
		d = kB
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[17])))
	a1 = Fn2445(m, zz)
	a = m.M
	if a1 == 0 {
		e = g
		f = 440
		goto b
	}
	kF = 0
	kG = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	zB = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[117])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, a1)
	a = m.M
	if !(kF <= zC) {
		b = 440
		c = a1
		d = kF
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kH {
		goto a0
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kI
	if kI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[22])))
	a2 = Fn2445(m, zE)
	a = m.M
	if a2 == 0 {
		e = g
		f = 441
		goto b
	}
	kJ = 0
	kK = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	zG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[177])))
	zH = m.Env.PyDict_SetItem(m, zF, zG, a2)
	a = m.M
	if !(kJ <= zH) {
		b = 441
		c = a2
		d = kJ
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kL {
		goto a1
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kM
	if kM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[30])))
	a3 = Fn2445(m, zJ)
	a = m.M
	if a3 == 0 {
		e = g
		f = 442
		goto b
	}
	kN = 0
	kO = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	zL = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[178])))
	zM = m.Env.PyDict_SetItem(m, zK, zL, a3)
	a = m.M
	if !(kN <= zM) {
		b = 442
		c = a3
		d = kN
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kP {
		goto a2
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kQ
	if kQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[31])))
	a4 = Fn2445(m, zO)
	a = m.M
	if a4 == 0 {
		e = g
		f = 443
		goto b
	}
	kR = 0
	kS = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[1])))
	zQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[179])))
	zR = m.Env.PyDict_SetItem(m, zP, zQ, a4)
	a = m.M
	if !(kR <= zR) {
		b = 443
		c = a4
		d = kR
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kT {
		goto a3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kU
	if kU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[32])))
	a5 = Fn2445(m, zT)
	a = m.M
	if a5 == 0 {
		e = g
		f = 444
		goto b
	}
	kV = 0
	kW = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	zV = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[180])))
	zW = m.Env.PyDict_SetItem(m, zU, zV, a5)
	a = m.M
	if !(kV <= zW) {
		b = 444
		c = a5
		d = kV
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kX {
		goto a4
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kY
	if kY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[42])))
	a6 = Fn2445(m, zY)
	a = m.M
	if a6 == 0 {
		e = g
		f = 445
		goto b
	}
	kZ = 0
	k0 = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	z0 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[181])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, a6)
	a = m.M
	if !(kZ <= z1) {
		b = 445
		c = a6
		d = kZ
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k1 {
		goto a5
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k2
	if k2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[46])))
	a7 = Fn2445(m, z3)
	a = m.M
	if a7 == 0 {
		e = g
		f = 446
		goto b
	}
	k3 = 0
	k4 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	z5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[182])))
	z6 = m.Env.PyDict_SetItem(m, z4, z5, a7)
	a = m.M
	if !(k3 <= z6) {
		b = 446
		c = a7
		d = k3
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k5 {
		goto a6
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k6
	if k6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[47])))
	a8 = Fn2445(m, z8)
	a = m.M
	if a8 == 0 {
		e = g
		f = 447
		goto b
	}
	k7 = 0
	k8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[1])))
	Aa = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[183])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, a8)
	a = m.M
	if !(k7 <= Ab) {
		b = 447
		c = a8
		d = k7
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k9 {
		goto a7
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = la
	if la != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[44])))
	a9 = Fn2445(m, Ad)
	a = m.M
	if a9 == 0 {
		e = g
		f = 448
		goto b
	}
	lb = 0
	lc = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[1])))
	Af = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[184])))
	Ag = m.Env.PyDict_SetItem(m, Ae, Af, a9)
	a = m.M
	if !(lb <= Ag) {
		b = 448
		c = a9
		d = lb
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ld {
		goto a8
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = le
	if le != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[49])))
	ba = Fn2445(m, Ai)
	a = m.M
	if ba == 0 {
		e = g
		f = 449
		goto b
	}
	lf = 0
	lg = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	Ak = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[185])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, ba)
	a = m.M
	if !(lf <= Al) {
		b = 449
		c = ba
		d = lf
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lh {
		goto a9
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = li
	if li != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a9:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[51])))
	bb = Fn2445(m, An)
	a = m.M
	if bb == 0 {
		e = g
		f = 450
		goto b
	}
	lj = 0
	lk = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	Ap = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[186])))
	Aq = m.Env.PyDict_SetItem(m, Ao, Ap, bb)
	a = m.M
	if !(lj <= Aq) {
		b = 450
		c = bb
		d = lj
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ll {
		goto ba
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lm
	if lm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[52])))
	bc = Fn2445(m, As)
	a = m.M
	if bc == 0 {
		e = g
		f = 451
		goto b
	}
	ln = 0
	lo = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1])))
	Au = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[187])))
	Av = m.Env.PyDict_SetItem(m, At, Au, bc)
	a = m.M
	if !(ln <= Av) {
		b = 451
		c = bc
		d = ln
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lp {
		goto bb
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lq
	if lq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[53])))
	bd = Fn2445(m, Ax)
	a = m.M
	if bd == 0 {
		e = g
		f = 452
		goto b
	}
	lr = 0
	ls = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[1])))
	Az = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[188])))
	AA = m.Env.PyDict_SetItem(m, Ay, Az, bd)
	a = m.M
	if !(lr <= AA) {
		b = 452
		c = bd
		d = lr
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lt {
		goto bc
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lu
	if lu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[54])))
	be = Fn2445(m, AC)
	a = m.M
	if be == 0 {
		e = g
		f = 453
		goto b
	}
	lv = 0
	lw = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[1])))
	AE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[189])))
	AF = m.Env.PyDict_SetItem(m, AD, AE, be)
	a = m.M
	if !(lv <= AF) {
		b = 453
		c = be
		d = lv
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lx {
		goto bd
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ly
	if ly != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[56])))
	bf = Fn2445(m, AH)
	a = m.M
	if bf == 0 {
		e = g
		f = 454
		goto b
	}
	lz = 0
	lA = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[1])))
	AJ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[190])))
	AK = m.Env.PyDict_SetItem(m, AI, AJ, bf)
	a = m.M
	if !(lz <= AK) {
		b = 454
		c = bf
		d = lz
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lB {
		goto be
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lC
	if lC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[57])))
	bg = Fn2445(m, AM)
	a = m.M
	if bg == 0 {
		e = g
		f = 455
		goto b
	}
	lD = 0
	lE = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[1])))
	AO = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[191])))
	AP = m.Env.PyDict_SetItem(m, AN, AO, bg)
	a = m.M
	if !(lD <= AP) {
		b = 455
		c = bg
		d = lD
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto bf
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[59])))
	bh = Fn2445(m, AR)
	a = m.M
	if bh == 0 {
		e = g
		f = 456
		goto b
	}
	lH = 0
	lI = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[1])))
	AT = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[192])))
	AU = m.Env.PyDict_SetItem(m, AS, AT, bh)
	a = m.M
	if !(lH <= AU) {
		b = 456
		c = bh
		d = lH
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lJ {
		goto bg
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lK
	if lK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bg:
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[18])))
	bi = Fn2445(m, AW)
	a = m.M
	if bi == 0 {
		e = g
		f = 457
		goto b
	}
	lL = 0
	lM = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	AY = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[193])))
	AZ = m.Env.PyDict_SetItem(m, AX, AY, bi)
	a = m.M
	if !(lL <= AZ) {
		b = 457
		c = bi
		d = lL
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lN {
		goto bh
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lO
	if lO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bh:
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[98])))
	bj = Fn2445(m, A1)
	a = m.M
	if bj == 0 {
		e = g
		f = 458
		goto b
	}
	lP = 0
	lQ = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	A3 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[194])))
	A4 = m.Env.PyDict_SetItem(m, A2, A3, bj)
	a = m.M
	if !(lP <= A4) {
		b = 458
		c = bj
		d = lP
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lR {
		goto bi
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lS
	if lS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bi:
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[20])))
	bk = Fn2445(m, A6)
	a = m.M
	if bk == 0 {
		e = g
		f = 459
		goto b
	}
	lT = 0
	lU = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[1])))
	A8 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[195])))
	A9 = m.Env.PyDict_SetItem(m, A7, A8, bk)
	a = m.M
	if !(lT <= A9) {
		b = 459
		c = bk
		d = lT
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lV {
		goto bj
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lW
	if lW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bj:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[24])))
	bl = Fn2445(m, Bb)
	a = m.M
	if bl == 0 {
		e = g
		f = 460
		goto b
	}
	lX = 0
	lY = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	Bd = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[196])))
	Be = m.Env.PyDict_SetItem(m, Bc, Bd, bl)
	a = m.M
	if !(lX <= Be) {
		b = 460
		c = bl
		d = lX
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lZ {
		goto bk
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = l1
	if l1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[55])))
	bm = Fn2445(m, Bg)
	a = m.M
	if bm == 0 {
		e = g
		f = 461
		goto b
	}
	l2 = 0
	l3 = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[1])))
	Bi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[197])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bm)
	a = m.M
	if !(l2 <= Bj) {
		b = 461
		c = bm
		d = l2
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < l4 {
		goto bl
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = l5
	if l5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bl:
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[26])))
	bn = Fn2445(m, Bl)
	a = m.M
	if bn == 0 {
		e = g
		f = 462
		goto b
	}
	l6 = 0
	l7 = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[198])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, bn)
	a = m.M
	if !(l6 <= Bo) {
		b = 462
		c = bn
		d = l6
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < l8 {
		goto bm
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = l9
	if l9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bm:
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[145])))
	bo = Fn2445(m, Bq)
	a = m.M
	if bo == 0 {
		e = g
		f = 463
		goto b
	}
	ma = 0
	mb = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	Bs = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[199])))
	Bt = m.Env.PyDict_SetItem(m, Br, Bs, bo)
	a = m.M
	if !(ma <= Bt) {
		b = 463
		c = bo
		d = ma
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mc {
		goto bn
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = md
	if md != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bn:
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[27])))
	bp = Fn2445(m, Bv)
	a = m.M
	if bp == 0 {
		e = g
		f = 464
		goto b
	}
	me = 0
	mf = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[1])))
	Bx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[200])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bp)
	a = m.M
	if !(me <= By) {
		b = 464
		c = bp
		d = me
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mg {
		goto bo
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mh
	if mh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bo:
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[148])))
	bq = Fn2445(m, BA)
	a = m.M
	if bq == 0 {
		e = g
		f = 465
		goto b
	}
	mi = 0
	mj = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	BC = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[201])))
	BD = m.Env.PyDict_SetItem(m, BB, BC, bq)
	a = m.M
	if !(mi <= BD) {
		b = 465
		c = bq
		d = mi
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mk {
		goto bp
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ml
	if ml != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[28])))
	br = Fn2445(m, BF)
	a = m.M
	if br == 0 {
		e = g
		f = 466
		goto b
	}
	mm = 0
	mn = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[1])))
	BH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[202])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, br)
	a = m.M
	if !(mm <= BI) {
		b = 466
		c = br
		d = mm
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mo {
		goto bq
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mp
	if mp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bq:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[29])))
	bs = Fn2445(m, BK)
	a = m.M
	if bs == 0 {
		e = g
		f = 467
		goto b
	}
	mq = 0
	mr = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[1])))
	BM = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[203])))
	BN = m.Env.PyDict_SetItem(m, BL, BM, bs)
	a = m.M
	if !(mq <= BN) {
		b = 467
		c = bs
		d = mq
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ms {
		goto br
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mt
	if mt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[152])))
	bt = Fn2445(m, BP)
	a = m.M
	if bt == 0 {
		e = g
		f = 468
		goto b
	}
	mu = 0
	mv = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	BR = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[204])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, bt)
	a = m.M
	if !(mu <= BS) {
		b = 468
		c = bt
		d = mu
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto bs
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bs:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[154])))
	bu = Fn2445(m, BU)
	a = m.M
	if bu == 0 {
		e = g
		f = 469
		goto b
	}
	my = 0
	mz = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	BW = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[205])))
	BX = m.Env.PyDict_SetItem(m, BV, BW, bu)
	a = m.M
	if !(my <= BX) {
		b = 469
		c = bu
		d = my
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mA {
		goto bt
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mB
	if mB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[33])))
	bv = Fn2445(m, BZ)
	a = m.M
	if bv == 0 {
		e = g
		f = 470
		goto b
	}
	mC = 0
	mD = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	B1 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[206])))
	B2 = m.Env.PyDict_SetItem(m, B0, B1, bv)
	a = m.M
	if !(mC <= B2) {
		b = 470
		c = bv
		d = mC
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mE {
		goto bu
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mF
	if mF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[157])))
	bw = Fn2445(m, B4)
	a = m.M
	if bw == 0 {
		e = g
		f = 471
		goto b
	}
	mG = 0
	mH = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	B6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[207])))
	B7 = m.Env.PyDict_SetItem(m, B5, B6, bw)
	a = m.M
	if !(mG <= B7) {
		b = 471
		c = bw
		d = mG
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mI {
		goto bv
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mJ
	if mJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bv:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[34])))
	bx = Fn2445(m, B9)
	a = m.M
	if bx == 0 {
		e = g
		f = 472
		goto b
	}
	mK = 0
	mL = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	Cb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[208])))
	Cc = m.Env.PyDict_SetItem(m, Ca, Cb, bx)
	a = m.M
	if !(mK <= Cc) {
		b = 472
		c = bx
		d = mK
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mM {
		goto bw
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mN
	if mN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bw:
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[160])))
	by = Fn2445(m, Ce)
	a = m.M
	if by == 0 {
		e = g
		f = 473
		goto b
	}
	mO = 0
	mP = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[1])))
	Cg = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[209])))
	Ch = m.Env.PyDict_SetItem(m, Cf, Cg, by)
	a = m.M
	if !(mO <= Ch) {
		b = 473
		c = by
		d = mO
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bx
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bx:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[38])))
	bz = Fn2445(m, Cj)
	a = m.M
	if bz == 0 {
		e = g
		f = 474
		goto b
	}
	mS = 0
	mT = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	Cl = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[210])))
	Cm = m.Env.PyDict_SetItem(m, Ck, Cl, bz)
	a = m.M
	if !(mS <= Cm) {
		b = 474
		c = bz
		d = mS
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mU {
		goto by
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mV
	if mV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
by:
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[39])))
	bA = Fn2445(m, Co)
	a = m.M
	if bA == 0 {
		e = g
		f = 475
		goto b
	}
	mW = 0
	mX = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	Cq = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[211])))
	Cr = m.Env.PyDict_SetItem(m, Cp, Cq, bA)
	a = m.M
	if !(mW <= Cr) {
		b = 475
		c = bA
		d = mW
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mY {
		goto bz
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mZ
	if mZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bz:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		goto c
	}
	m0 = 0
	m1 = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[1])))
	Ct = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[212])))
	Cu = m.Env.PyDict_SetItem(m, Cs, Ct, bB)
	a = m.M
	if !(m0 <= Cu) {
		b = 1
		c = bB
		d = m0
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m2 {
		goto d
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m3
	if m3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto d
bD:
	CC = m.Env.PyErr_Occurred(m)
	a = m.M
	if CC != 0 {
		goto d
	}
	CD = m.G1
	CE = m.G3
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	m.Env.PyErr_SetString(m, CF, CD+36027)
	a = m.M
	goto d
bF:
	nf = 0
	goto bG
}
func Fn4245(m *base.Module, l0 int32) int32 {
	a := m.M
	var EK, b, EL, ma, EM, EN, EO, mb, mc, hY, j3, md, me, mf, mg, mh int32
	var mi, j4, EP, EQ, ER, ES, j5, mj, j6, mk, ET, ml, j7, EU, mm, EV int32
	var mn, mo, mp, mq, mr, ms, mt, j8, ap, fm, mu, mv, j9, EW, EX, dC int32
	var hZ, cq, EY, EZ, mw, mx, E0, my, mz, ka, fn, E1, E2, kb, h0, kc int32
	var kd, h1, h2, ke, kf, h3, kg, E3, E4, mA, mB, h4, E5, h5, mC, mD int32
	var E6, mE, mF, kh, h6, mG, E7, mH, mI, ki, kj, mJ, mK, mL, mM, mN int32
	var kk, fo, mO, E8, E9, Fa, mP, Fb, mQ, h7, Fc, mR, Fd, mS, Fe, mT int32
	var Ff, Fg, mU, fp, mV, mW, mX, mY, Fh, Fi, mZ, Fj, Fk, m0, Fl, fq int32
	var fr, m1, m2, m3, m4, m5, Fm, m6, Fn, Fo, kl, Fp, m7, Fq, Fr, Fs int32
	var km, Ft, Fu, Fv, Fw, kn, Fx, Fy, m8, Fz, FA, FB, FC, FD, FE, FF int32
	var FG, FH, g, FI, fs, FJ, FK, dD, m9, FL, FM, FN, na, nb, nc, FO int32
	var ko, FP, cr, nd, FQ, ne, dE, nf, FR, FS, FT, ng, nh, ni, nj, kp int32
	var FU, FV, kq, FW, bc, nk, nl, h8, nm, dF, nn, FX, FY, FZ, no, np int32
	var dG, nq, F0, F1, F2, nr, ns, nt, nu, F3, nv, kr, cs, nw, F4, nx int32
	var dH, ny, F5, F6, F7, nz, nA, nB, nC, ks, F8, F9, kt, Ga, bd, nD int32
	var nE, h9, nF, dI, nG, Gb, Gc, Gd, nH, nI, dJ, nJ, Ge, Gf, Gg, nK int32
	var nL, nM, nN, ku, Gh, kv, Gi, aq, kw, nO, nP, dK, nQ, dL, nR, Gj int32
	var Gk, Gl, nS, nT, dM, nU, Gm, Gn, Go, nV, nW, dN, nX, Gp, Gq, Gr int32
	var nY, nZ, n0, n1, ft, Gs, Gt, Gu, Gv, kx, Gw, Z, ia, n2, n3, n4 int32
	var bV, n5, dO, n6, Gx, Gy, Gz, n7, n8, dP, n9, GA, GB, GC, oa, ob int32
	var dQ, oc, GD, GE, GF, od, oe, dR, of, GG, GH, GI, og, oh, oi, oj int32
	var ok, GJ, ky, GK, ct, ol, GL, om, dS, on, GM, GN, GO, oo, op, oq int32
	var or, bW, GP, GQ, GR, GS, GT, GU, GV, GW, os, dT, cu, GX, GY, GZ int32
	var G2, G4, Ha, Hb, kz, ot, dU, Hc, Hd, He, ou, ov, ow, ox, oy, kA int32
	var Hf, kB, Hg, ar, kC, oz, oA, dV, oB, dW, oC, Hh, Hi, Hj, oD, oE int32
	var dX, oF, Hk, Hl, Hm, oG, oH, dY, oI, Hn, Ho, Hp, oJ, oK, oL, oM int32
	var ib, Hq, Hr, Hs, kD, Ht, as, kE, oN, oO, dZ, oP, d0, oQ, Hu, Hv int32
	var Hw, oR, oS, d1, oT, Hx, Hy, Hz, oU, oV, d2, oW, HA, HB, HC, oX int32
	var oY, oZ, o0, kF, HD, HE, HF, cv, o1, HG, o2, d3, o3, HH, HI, HJ int32
	var o4, o5, o6, o7, kG, HK, HL, o8, HM, cw, o9, HN, pa, d4, pb, HO int32
	var HP, HQ, pc, pd, pe, pf, ic, HR, HS, HT, HU, be, pg, ph, id, pi int32
	var d5, pj, HV, HW, HX, pk, pl, d6, pm, HY, HZ, H0, pn, po, pp, pq int32
	var ie, H1, H2, H3, H4, bf, pr, ps, ig, pt, d7, pu, H5, H6, H7, pv int32
	var pw, d8, px, H8, H9, Ia, py, pz, pA, pB, kH, Ib, Ic, pC, Id, cx int32
	var pD, Ie, pE, d9, pF, If, Ig, Ih, pG, pH, pI, pJ, Ii, Ij, bg, Ik int32
	var Il, Im, In, pK, pL, kI, pM, pN, pO, kJ, Io, Ip, Iq, cy, pP, Ir int32
	var pQ, ea, pR, Is, It, Iu, pS, pT, pU, pV, kK, Iv, Iw, Ix, cz, pW int32
	var Iy, pX, eb, pY, Iz, IA, IB, pZ, p0, p1, p2, kL, IC, ID, p3, IE int32
	var cA, p4, IF, p5, ec, p6, IG, IH, II, p7, p8, p9, qa, qb, ih, IJ int32
	var qc, IK, IL, G, at, qd, qe, IM, IN, IO, qf, qg, IP, IQ, IR, qh int32
	var qi, IS, IT, IU, qj, qk, IV, IW, IX, ql, qm, IY, IZ, I0, qn, qo int32
	var I1, I2, I3, I4, I5, I6, qp, I7, I8, qq, qr, qs, qt, I9, Ja, qu int32
	var qv, qw, Jb, Jc, qx, ii, qy, Jd, Je, Jf, aK, Jg, ij, Jh, Ji, ed int32
	var qz, Jj, ik, Jk, cB, qA, fu, qB, qC, qD, qE, ee, qF, qG, qH, Jl int32
	var Jm, Jn, qI, qJ, qK, qL, qM, qN, qO, il, Jo, qP, Jp, Jq, H, aJ int32
	var qQ, qR, Jr, Js, Jt, qS, qT, Ju, Jv, Jw, qU, qV, Jx, Jy, Jz, qW int32
	var qX, JA, JB, JC, qY, qZ, JD, JE, JF, JG, JH, JI, q0, JJ, JK, q1 int32
	var q2, q3, q4, JL, JM, q5, q6, q7, JN, JO, q8, im, q9, JP, JQ, JR int32
	var aL, JS, in, JT, JU, ef, JV, kM, JW, cC, ra, fv, rb, rc, rd, re int32
	var eg, rf, rg, rh, JX, JY, JZ, ri, rj, rk, rl, rm, rn, ro, io, J0 int32
	var rp, J1, J2, I, bu, rq, rr, J3, J4, J5, rs, rt, J6, J7, J8, J9 int32
	var Ka, Kb, ru, Kc, Kd, rv, rw, rx, ry, Ke, Kf, rz, rA, rB, Kg, Kh int32
	var rC, ip, rD, Ki, Kj, Kk, aM, Kl, iq, Km, Kn, eh, Ko, ir, Kp, cD int32
	var rE, fw, rF, rG, rH, rI, ei, rJ, rK, rL, Kq, Kr, Ks, rM, rN, rO int32
	var rP, rQ, rR, rS, is, Kt, rT, Ku, Kv, J, au, rU, rV, Kw, Kx, Ky int32
	var rW, rX, Kz, KA, KB, rY, rZ, KC, KD, KE, r0, r1, KF, KG, KH, r2 int32
	var r3, KI, KJ, KK, r4, r5, KL, KM, KN, KO, KP, KQ, r6, KR, KS, r7 int32
	var r8, r9, sa, KT, KU, sb, sc, sd, KV, KW, se, it, sf, KX, KY, KZ int32
	var aN, K0, iu, K1, K2, ej, K3, iv, K4, cE, sg, fx, sh, si, sj, sk int32
	var ek, sl, sm, sn, K5, K6, K7, so, sp, sq, sr, ss, st, su, iw, K8 int32
	var sv, K9, La, K, aO, sw, sx, Lb, Lc, Ld, sy, sz, Le, Lf, Lg, sA int32
	var sB, Lh, Li, Lj, sC, sD, Lk, Ll, Lm, Ln, Lo, Lp, sE, Lq, Lr, sF int32
	var sG, sH, sI, Ls, Lt, sJ, sK, sL, Lu, Lv, sM, ix, sN, Lw, Lx, Ly int32
	var aP, Lz, iy, LA, LB, el, LC, kN, LD, cF, sO, fy, sP, sQ, sR, sS int32
	var em, sT, sU, sV, LE, LF, LG, sW, sX, sY, sZ, s0, s1, s2, iz, LH int32
	var s3, LI, LJ, L, bv, s4, s5, LK, LL, LM, s6, s7, LN, LO, LP, LQ int32
	var LR, LS, s8, LT, LU, s9, ta, tb, tc, LV, LW, td, te, tf, LX, LY int32
	var tg, iA, th, LZ, L0, L3, aQ, L5, iB, L7, Ma, en, Mb, iC, Mc, cG int32
	var ti, fz, tj, tk, tl, tm, eo, tn, to, tp, Md, Me, Mf, tq, tr, ts int32
	var tt, tu, tv, kO, Mg, Mh, Mi, Mj, tw, Mk, Ml, fA, Mm, Mn, ep, tx int32
	var ty, tz, tA, Mo, Mp, Mq, tB, tC, kP, Mr, Ms, Mt, Mu, Mv, Mw, cH int32
	var tD, tE, Mx, My, eq, kQ, kR, kS, tF, er, tG, tH, tI, tJ, R, tK int32
	var tL, tM, i, tN, tO, tP, bh, k, kT, kU, tQ, Mz, MA, h, fB, tR int32
	var MB, MC, iD, tS, tT, av, tU, tV, MD, ME, MF, tW, tX, MG, MH, MI int32
	var tY, tZ, MJ, MK, ML, MM, MN, MO, t0, MP, MQ, t1, t2, t3, t4, MR int32
	var MS, MT, t5, MU, MV, MW, MX, t6, t7, kV, fC, MY, MZ, M0, M1, bX int32
	var M2, M3, M4, M5, t8, M6, M7, t9, ua, ub, bi, uc, ud, M8, M9, Na int32
	var ue, uf, Nb, Nc, Nd, ug, uh, Ne, Nf, Ng, iE, fD, Nh, Ni, Nj, Nk int32
	var bw, Nl, fE, Nm, Nn, No, ui, Np, Nq, uj, uk, iF, ul, um, bj, un int32
	var uo, Nr, Ns, Nt, up, uq, Nu, Nv, Nw, ur, us, Nx, Ny, Nz, iG, fF int32
	var NA, NB, NC, ND, bk, NE, NF, kW, ut, fG, NG, NH, NI, uu, NJ, NK int32
	var uv, fH, uw, ux, bl, uy, uz, NL, NM, NN, uA, uB, NO, NP, NQ, uC int32
	var uD, NR, NS, NT, iH, fI, NU, NV, NW, NX, bx, NY, fJ, NZ, N0, N1 int32
	var uE, N2, N3, uF, uG, iI, uH, uI, by, uJ, uK, N4, N5, N6, uL, uM int32
	var N7, N8, N9, iJ, fK, Oa, Ob, Oc, Od, bz, Oe, fL, Of, Og, Oh, uN int32
	var Oi, Oj, uO, fM, uP, uQ, kX, Ok, Ol, bA, Om, On, Oo, fN, es, uR int32
	var uS, uT, Op, Oq, Or, iK, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3 int32
	var Os, Ot, cI, Ou, Ov, et, u4, kY, u5, Ow, cJ, u6, eu, u7, u8, u9 int32
	var va, vb, vc, vd, ve, vf, iL, vg, Ox, Oy, Oz, vh, vi, OA, OB, cK int32
	var vj, OC, OD, ev, iM, ew, iN, vk, vl, vm, vn, S, vo, vp, vq, y int32
	var vr, vs, vt, N, vu, kZ, vv, OE, OF, j, vw, OG, OH, vx, vy, T int32
	var vz, vA, OI, OJ, OK, vB, vC, OL, OM, ON, vD, vE, OO, OP, OQ, vF int32
	var vG, OR, OS, OT, vH, vI, OU, OV, OW, OX, OY, OZ, vJ, O0, O1, vK int32
	var vL, vM, vN, fO, bm, vO, O2, O3, O4, O5, ae, vP, vQ, O6, O7, O8 int32
	var vR, vS, O9, Pa, Pb, vT, vU, Pc, Pd, Pe, vV, vW, Pf, Pg, Ph, vX int32
	var vY, Pi, Pj, Pk, vZ, v0, Pl, Pm, Pn, k0, fP, Po, Pp, Pq, Pr, bY int32
	var Ps, v1, v2, v3, v4, v5, v6, v7, Pt, Pu, cL, v8, v9, Pv, Pw, Px int32
	var wa, Py, Pz, wb, wc, iO, wd, we, ex, aw, wf, wg, PA, PB, PC, wh int32
	var wi, PD, PE, PF, wj, wk, PG, PH, PI, iP, fQ, PJ, PK, PL, PM, bB int32
	var PN, fR, PO, PP, PQ, wl, PR, PS, wm, wn, wo, wp, wq, PT, PU, aR int32
	var PV, iQ, PW, PX, ey, PY, k1, PZ, cM, wr, fS, ws, wt, wu, wv, ww int32
	var ez, wx, wy, wz, wA, wB, wC, k2, wD, wE, P0, P1, P2, k3, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, wN, wO, aS, wP, k4, wQ, P3, P4, P5, wR int32
	var wS, P6, P7, P8, iR, fT, P9, Qa, Qb, Qc, bZ, Qd, fU, wT, wU, Qe int32
	var Qf, Qg, wV, wW, bC, wX, wY, Qh, Qi, Qj, wZ, w0, Qk, Ql, Qm, iS int32
	var fV, Qn, Qo, Qp, Qq, b0, Qr, fW, w1, w2, Qs, Qt, Qu, w3, w4, aT int32
	var w5, k5, w6, Qv, Qw, Qx, w7, w8, Qy, Qz, QA, iT, fX, QB, QC, QD int32
	var QE, b1, QF, fY, w9, xa, QG, QH, QI, xb, xc, QJ, QK, eA, xd, xe int32
	var QL, QM, QN, xf, xg, bn, xh, xi, QO, QP, QQ, xj, xk, QR, QS, QT int32
	var xl, xm, QU, QV, QW, iU, fZ, QX, QY, QZ, Q0, b2, Q1, f0, xn, xo int32
	var Q2, Q3, Q4, xp, xq, ax, xr, iV, xs, Q5, Q6, Q7, xt, xu, Q8, Q9 int32
	var Ra, xv, xw, Rb, Rc, Rd, iW, f1, Re, Rf, Rg, Rh, b3, Ri, f2, xx int32
	var xy, Rj, Rk, Rl, xz, xA, xB, iX, Rm, xC, Rn, Ro, f, D, xD, b4 int32
	var xE, Rp, Rq, Rr, xF, xG, Rs, Rt, Ru, xH, xI, Rv, Rw, Rx, xJ, xK int32
	var Ry, Rz, RA, xL, xM, RB, RC, RD, xN, xO, RE, RF, RG, xP, xQ, RH int32
	var RI, RJ, RK, RL, RM, xR, RN, RO, xS, xT, xU, xV, k6, RP, RQ, eB int32
	var RR, k7, RS, cN, xW, cO, xX, xY, xZ, x0, RT, RU, RV, x1, RW, RX int32
	var x2, x3, x4, x5, RY, RZ, eC, R0, k8, R1, cP, x6, cQ, x7, x8, x9 int32
	var ya, yb, R2, R3, R4, yc, R5, R6, yd, ye, yf, yg, R7, R8, eD, R9 int32
	var k9, Sa, cR, yh, cS, yi, yj, yk, yl, ym, Sb, Sc, Sd, yn, Se, Sf int32
	var yo, yp, yq, yr, la, Sg, Sh, eE, Si, lb, Sj, cT, ys, cU, yt, yu int32
	var yv, yw, Sk, Sl, Sm, yx, Sn, So, yy, yz, yA, yB, Sp, Sq, eF, Sr int32
	var lc, Ss, cV, yC, cW, yD, yE, yF, yG, yH, St, Su, Sv, yI, Sw, Sx int32
	var yJ, yK, yL, yM, Sy, Sz, eG, SA, ld, SB, cX, yN, cY, yO, yP, yQ int32
	var yR, yS, SC, SD, SE, yT, SF, SG, yU, yV, yW, yX, le, SH, SI, eH int32
	var SJ, lf, SK, cZ, yY, c0, yZ, y0, y1, y2, SL, SM, SN, y3, SO, SP int32
	var y4, y5, y6, y7, ay, y8, iY, y9, SQ, SR, SS, za, zb, ST, SU, SV int32
	var zc, zd, SW, SX, SY, lg, f3, SZ, S0, S1, S2, bD, S3, S4, lh, ze int32
	var f4, c1, zf, zg, S5, S6, S7, zh, S8, S9, zi, zj, zk, zl, bE, zm int32
	var zn, zo, Ta, Tb, Tc, iZ, f5, Td, Te, Tf, Tg, bF, Th, f6, Ti, Tj int32
	var Tk, zp, Tl, Tm, zq, zr, zs, zt, zu, bG, zv, zw, Tn, To, Tp, zx int32
	var zy, Tq, Tr, Ts, i0, f7, Tt, Tu, Tv, Tw, bH, Tx, f8, Ty, Tz, TA int32
	var zz, TB, TC, zA, zB, zC, zD, zE, TD, TE, TF, aU, TG, i1, TH, TI int32
	var eI, TJ, i2, TK, c2, zF, f9, zG, zH, zI, zJ, zK, eJ, zL, zM, zN int32
	var zO, TL, TM, TN, zP, zQ, zR, zS, zT, zU, zV, aV, zW, zX, TO, TP int32
	var TQ, zY, zZ, TR, TS, TT, z0, z1, TU, TV, TW, z2, z3, TX, TY, TZ int32
	var i3, ga, T1, T2, T3, T4, b5, T5, gb, z4, z5, T6, T7, T8, z6, z7 int32
	var ab, z8, gc, z9, T9, Ua, Ub, Aa, Ab, Uc, Ud, Ue, Ac, Ad, Uf, Ug int32
	var Uh, Ae, Af, Ui, Uj, Uk, i4, gd, Ul, Um, Un, Uo, b6, Up, ge, Ag int32
	var Ah, Uq, Ur, Us, Ai, Aj, bo, Ak, Al, Ut, Uu, Uv, Am, An, Uw, Ux int32
	var Uy, Ao, Ap, Uz, UA, UB, i5, gf, UC, UD, UE, UF, b7, UG, gg, Aq int32
	var Ar, UH, UI, UJ, As, At, az, Au, i6, Av, UK, UL, UM, Aw, Ax, UN int32
	var UO, UP, Ay, Az, UQ, UR, US, i7, gh, UT, UU, UV, UW, b8, UX, gi int32
	var AA, AB, UY, UZ, U0, AC, AD, bp, AE, AF, U1, U2, U3, AG, AH, U4 int32
	var U5, U6, AI, AJ, U7, U8, U9, i8, gj, Va, Vb, Vc, Vd, b9, Ve, gk int32
	var AK, AL, Vf, Vg, Vh, AM, AN, aA, AO, i9, AP, Vi, Vj, Vk, AQ, AR int32
	var Vl, Vm, Vn, AS, AT, Vo, Vp, Vq, ja, gl, Vr, Vs, Vt, Vu, ca, Vv int32
	var gm, AU, AV, Vw, Vx, Vy, AW, AX, li, Vz, VA, VB, VC, bI, AY, AZ int32
	var VD, VE, VF, A0, A1, VG, VH, VI, jb, gn, VJ, VK, VL, VM, cb, VN int32
	var gp, A2, A3, VO, VP, VQ, A4, A5, aW, A6, lj, A7, VR, VS, VT, A8 int32
	var A9, VU, VV, VW, jc, gq, VX, VY, VZ, V0, cc, V1, gr, Ba, Bb, V2 int32
	var V3, V4, Bc, Bd, bJ, Be, Bf, V5, V6, V7, Bg, Bh, V8, V9, Wa, jd int32
	var gs, Wb, Wc, Wd, We, cd, Wf, gt, Bi, Bj, Wg, Wh, Wi, Bk, Bl, af int32
	var Bm, gu, Wj, Wk, Wl, Wm, lk, Wn, Wo, Wp, Wq, aB, Bn, Bo, Wr, Ws int32
	var Wt, je, Bp, Bq, Wu, Wv, Ww, Br, Bs, Wx, Wy, Wz, Bt, Bu, WA, WB int32
	var WC, jf, gv, WD, WE, WF, WG, bK, WH, Bv, Bw, Bx, By, Bz, BA, ll int32
	var BB, WI, WJ, WK, BC, BD, WL, WM, U, WN, WO, aa, WP, WQ, ce, BE int32
	var WR, BF, WS, BG, WT, WU, ac, lm, BH, BI, WV, WW, cf, gw, WX, BJ int32
	var WY, BK, WZ, W0, aC, BL, BM, BN, W1, W2, cg, jg, W3, BO, W4, BP int32
	var W5, W6, aX, jh, BQ, BR, W7, W8, ch, ji, W9, BS, Xa, BT, Xb, Xc int32
	var bq, BU, BV, BW, Xd, Xe, ci, Xf, BX, Xg, BY, Xh, Xi, bL, BZ, B0 int32
	var Xj, Xk, cj, B1, B2, B3, Xl, B4, Xm, B5, Xn, Xo, c3, B6, B7, eK int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var Co, Cp, Xp, Xq, Xr, Cq, Cr, ad, Cs, gx, Ct, Xs, Xt, Xu, Cu, Cv int32
	var Xv, Xw, Xx, Cw, Cx, Xy, Xz, XA, Cy, Cz, XB, XC, XD, jj, gy, XE int32
	var XF, XG, XH, bM, XI, XJ, ln, CA, gz, CB, XK, XL, XM, CC, CD, aY int32
	var lo, CE, XN, XO, XP, CF, XQ, XR, XS, gA, lp, XT, XU, XV, XW, ck int32
	var XX, gB, CG, CH, XY, XZ, X0, CI, CJ, aZ, CK, lq, CL, X1, X2, X3 int32
	var CM, CN, X4, X5, X6, jk, gC, X7, X8, X9, Ya, cl, Yb, gD, CO, Yc int32
	var Yd, Ye, CP, CQ, eL, CR, Yf, Yg, Yh, CS, CT, CU, CV, CW, CX, jl int32
	var jm, lr, jn, ls, jo, jp, jq, bN, bO, bP, gE, jr, js, gF, jt, lt int32
	var CY, CZ, C0, ju, br, bs, bt, C1, C2, C3, C4, C5, C6, lu, lv, eM int32
	var eN, eO, jv, a0, a1, a2, jw, jx, jy, lw, jz, O, P, Q, C7, jA int32
	var jB, jC, jD, jE, C8, c4, c5, c6, gG, aD, aE, aF, jF, C9, Da, Db int32
	var Dc, Dd, De, Df, c7, lx, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp int32
	var Dq, gH, gI, gJ, gK, gL, gM, gN, ly, c8, c9, lz, lA, lB, lC, gO int32
	var Dr, Ds, Dt, Du, jG, lD, lE, lF, lG, lH, gP, lI, jH, jI, jJ, Dv int32
	var Dw, gQ, ag, ah, ai, aj, ak, al, jK, eP, eQ, Dx, Dy, Dz, DA, DB int32
	var DC, jL, DD, DE, eR, gR, gS, gT, gU, jM, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, DF, lR, gV, da, gW, gX, gY, gZ, g0, lS, DG, DH, DI, DJ int32
	var lT, DK, DL, DM, DN, DO, g1, g2, g3, g4, DP, eS, am, an, ao, g5 int32
	var DQ, DR, DS, DT, db, g6, g7, g8, lU, g9, ha, hb, hc, dc, dd, de int32
	var df, dg, DU, E, F, cm, cn, co, cp, jN, jO, jP, jQ, jR, dh, di int32
	var dj, dk, dl, dm, DV, DW, DX, DY, DZ, D0, D1, lV, lW, lX, lY, lZ int32
	var l1, l2, l3, D2, z, A, B, C, eT, aG, aH, aI, D3, hd, he, hf int32
	var V, W, X, Y, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, eU int32
	var eV, eW, eX, eY, eZ, e0, hg, hh, hi, hj, hk, hl, hm, hn, Ef, l int32
	var n, o, p, q, r, s, t, u, v, w, x, Eg, Eh, l4, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, Ei, Ej, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, Ek, El, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, Em, En, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, a3, a4, a5, a6, a7, a8, a9, ba, bb, Eo, Ep, hI, hJ int32
	var hK, hL, dz, dA, hM, hN, Eq, Er, Es, Et, hO, hP, hQ, hR, hS, hT int32
	var Eu, Ev, hU, hV, hW, dB, hX, Ew, Ex, bQ, bR, bS, bT, Ey, Ez, EA int32
	var Yi, Yj, Yk, l5, l6, EB, EC, ED, EE, c, d, e, Yl, EF, Ym, Yn int32
	var l7, EG, j2, Yo, EH, EI, Yp, Yq, Yr, Ys, bU, Yt, Yu, EJ, l8, l9 int32
	var Yv, Yw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ET, Jg, JS, Kl, K0, Lz, L5, M2, Nl, NE, NY, Oe, Om, Ps, PN, PV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qd, Qr, QF, Q1, Ri, S3, Th, Tx, TG, T5, Up, UG, UX, Ve, Vv, VN
	_, _, _, _, _, _ = V1, Wf, WH, XI, XX, Yb
	EK = m.G0
	b = EK - 256
	m.G0 = b
	EL = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[213])))
	if ma == 0 {
		goto eD
	}
	if ma != l0 {
		goto eE
	}
	l8 = 0
	l9 = b
aT:
	m.G0 = l9 + 256
	return l8
eD:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb + 1
eF:
	mc = m.G1
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[213]))) = l0
	hY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[214]))) = hY
	j3 = 0
	if hY != 0 {
		goto eG
	}
	c = b
	d = j3
	e = 1
a:
	Yl = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[213])))
	if EF == 0 {
		goto eH
	}
	Ym = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[214])))
	if d^1|base.B2i32(Yn == 0) != 0 {
		j2 = EF
		goto eI
	}
	l7 = m.G1
	Fn4266(m, l7+16771, e, l7+1361)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[213])))
	if EG == 0 {
		bU = c
		goto o
	}
	j2 = EG
eI:
	Yo = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[213]))) = 0
	EH = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < EH {
		bU = c
		goto o
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = EI
	if EI != 0 {
		bU = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
	bU = c
o:
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[213])))
	if Yu != 0 {
		goto eJ
	}
	EJ = -1
eK:
	l8 = EJ
	l9 = bU
	goto aT
eE:
	EM = m.G1
	EN = m.G6
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	m.Env.PyErr_SetString(m, EO, EM+116606)
	a = m.M
	l8 = -1
	l9 = b
	goto aT
eG:
	md = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < md {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = md + 1
eL:
	me = m.G1
	mf = m.Env.PyImport_AddModuleRef(m, me+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[215]))) = mf
	if mf == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mg = m.G1
	mh = m.Env.PyImport_AddModuleRef(m, mg+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[216]))) = mh
	if mh == 0 {
		c = b
		d = j3
		e = 1
		goto a
	}
	mi = 0
	j4 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[213])))
	EQ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[215])))
	ER = m.Env.PyObject_SetAttrString(m, EP, j4+93996, EQ)
	a = m.M
	if !(mi <= ER) {
		c = b
		d = mi
		e = 1
		goto a
	}
	ES = m.G7
	j5 = *(*int32)(unsafe.Add(a, uint32(ES)))
	if j5&-65536 == 51314688 {
		goto eM
	}
	mj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(j5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(j5)>>(uint(mj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j6 + 16776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j6 + 53884
	mk = b + 48
	ET = m.Env.PyOS_snprintf(m, mk, int32(200), j6+71310, b+mj)
	a = m.M
	ml = 1
	j7 = 0
	EU = m.Env.PyErr_WarnEx(m, j7, mk, ml)
	a = m.M
	if EU < j7 {
		c = b
		d = j7
		e = ml
		goto a
	}
eM:
	mm = 0
	EV = m.G1
	mn = m.Env.PyTuple_New(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[217]))) = mn
	if mn == 0 {
		c = b
		d = mm
		e = 1
		goto a
	}
	mo = 0
	mp = m.G1
	mq = m.Env.PyBytes_FromStringAndSize(m, mp+122704, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[218]))) = mq
	if mq == 0 {
		c = b
		d = mo
		e = 1
		goto a
	}
	mr = 0
	ms = m.G1
	mt = m.Env.PyUnicode_FromStringAndSize(m, ms+122704, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[219]))) = mt
	if mt == 0 {
		c = b
		d = mr
		e = 1
		goto a
	}
	j8 = 0
	ap = m.Env.PyBytes_FromStringAndSize(m, j8, int32(13048))
	a = m.M
	if ap == j8 {
		c = b
		d = j8
		e = 1
		goto a
	}
	fm = ap + 16
	mu = 0
	mv = mu
	j9 = mu
eN:
	EW = m.G1
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(EW+306016+j9))))
	dC = mv
	hZ = EX | 65280
	cq = j9 + 1
eO:
	if hZ&1 == 0 {
		goto eP
	}
	EY = m.G1
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(EY+306016+cq))))
	*(*uint8)(unsafe.Add(a, uint32(fm+dC))) = uint8(EZ)
	mw = 1
	h1 = dC + mw
	h2 = cq + mw
eQ:
	if 13048 <= uint32(h1) {
		goto eR
	}
	if hZ&512 == 0 {
		mv = h1
		j9 = h2
		goto eN
	}
	dC = h1
	hZ = int32(uint32(hZ) >> 1)
	cq = h2
	goto eO
eR:
	if h2 != 6376 {
		goto eS
	}
	ke = 0
	kf = ke
	h3 = ke
	kg = ke
eT:
	E3 = m.G1
	E4 = int32(*(*uint16)(unsafe.Add(a, uint32(E3+304464+h3))))
	mA = E4 & 1023
	mB = 0
	h4 = m.Env.PyUnicode_DecodeUTF8(m, fm+kf, mA, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h4
	if h4 == mB {
		h5 = h4
		goto aU
	}
	if uint32(kg) < 91 {
		h5 = h4
		goto aU
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h5 = E5
aU:
	if h5 != 0 {
		goto eU
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mC {
		goto aV
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mD
	if mD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	c = b
	d = 0
	e = 1
	goto a
eP:
	mx = cq + 2
	E0 = m.G1
	my = E0 + 306016 + cq
	mz = int32(*(*int8)(unsafe.Add(a, uint32(my))))
	ka = mz & 255
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(my+1))))
	if mz <= -1 {
		goto eV
	}
	kb = mx
	h0 = fn
	kc = ka
aW:
	kd = h0 + 3
	if kd == 0 {
		goto eW
	}
	base.MemoryCopy(m, fm+dC, fm+(dC-(kc+h0))+-3, kd)
eW:
	h1 = kd + dC
	h2 = kb
	goto eQ
eV:
	if !(base.I32_extend8_s(fn) < 0) {
		kb = mx
		h0 = fn & 31
		kc = fn<<2&384 + ka
		goto aW
	}
	E1 = m.G1
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(E1+306016+cq+2))))
	kb = cq + 3
	h0 = E2
	kc = fn<<7&16256 + ka
	goto aW
aX:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	c = b
	d = ED
	e = EE
	goto a
eS:
	Yi = m.G1
	Yj = m.G6
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)))
	m.Env.PyErr_SetString(m, Yk, Yi+70322)
	a = m.M
	l5 = 0
	l6 = 1
	EB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < EB {
		c = b
		d = l5
		e = l6
		goto a
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = EC
	if EC != 0 {
		c = b
		d = l5
		e = l6
		goto a
	}
	ED = l5
	EE = l6
	goto aX
eX:
	kh = mE
	h6 = -128
eY:
	mG = m.G1
	E7 = int32(*(*uint16)(unsafe.Add(a, uint32(mG+305888+h6+128))))
	mH = E7 & 1023
	mI = m.Env.PyBytes_FromStringAndSize(m, fm+kh, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mG+933828+h6+1868))) = mI
	if mI != 0 {
		goto eZ
	}
	ki = 0
	kj = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mJ {
		c = b
		d = ki
		e = kj
		goto a
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mK
	if mK == 0 {
		ED = ki
		EE = kj
		goto aX
	}
	c = b
	d = ki
	e = kj
	goto a
eU:
	E6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(E6+933828+h3+316))) = h5
	mE = kf + mA
	mF = kg + 1
	if mF != 356 {
		kf = mE
		h3 = h3 + 4
		kg = mF
		goto eT
	}
	goto eX
e0:
	mM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mM {
		goto aY
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mN
	if mN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	kk = 316
e1:
	fo = 0
	mO = 1
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8+933828+kk)))
	Fa = m.Env.PyObject_Hash(m, E9)
	a = m.M
	if Fa == -1 {
		c = b
		d = fo
		e = mO
		goto a
	}
	mP = kk + 4
	if mP != 1868 {
		kk = mP
		goto e1
	}
	Fb = m.G1
	mQ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[220]))) = mQ
	if mQ == 0 {
		c = b
		d = fo
		e = mO
		goto a
	}
	h7 = 1
	Fc = m.G1
	mR = m.Env.PyLong_FromLong(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[221]))) = mR
	if mR == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fd = m.G1
	mS = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[222]))) = mS
	if mS == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Fe = m.G1
	mT = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[223]))) = mT
	if mT == 0 {
		c = b
		d = fo
		e = h7
		goto a
	}
	Ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ff != 0 {
		goto g
	}
	Fg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Fg
	mU = 1
	fp = m.Env.PyTuple_Pack(m, mU, b)
	a = m.M
	if fp == 0 {
		goto e2
	}
	mV = m.G1
	mW = Fn4246(m, 0, mV+790896, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[224]))) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mX {
		mZ = mW
		goto e3
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mY
	if mY != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
e4:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[224])))
	mZ = Fi
e3:
	if mZ != 0 {
		goto aZ
	}
e2:
	Fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fj == 0 {
		goto aZ
	}
	c = b
	d = 1
	e = mU
	goto a
eZ:
	mL = h6 + 4
	if mL != 0 {
		kh = kh + mH
		h6 = mL
		goto eY
	}
	goto e0
g:
	EA = 1
	c = b
	d = EA
	e = EA
	goto a
aZ:
	Fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fk != 0 {
		goto g
	}
	m0 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if m0 == 0 {
		goto L
	}
	Fl = m.G1
	fq = m.Env.PyUnicode_FromStringAndSize(m, Fl+102922, int32(9))
	a = m.M
	if fq == 0 {
		goto L
	}
	fr = m.Env.PyObject_GetItem(m, m0, fq)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < m1 {
		goto a0
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = m2
	if m2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
a0:
	if fr == 0 {
		goto L
	}
	m3 = m.Env.PyObject_IsTrue(m, fr)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < m4 {
		goto a1
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = m5
	if m5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a1:
	if m3 == -1 {
		goto L
	}
	Fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[225]))) = m3
e5:
	kl = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[224])))
	m7 = Fn4246(m, Fp, kl+790984, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[226]))) = m7
	if m7 != 0 {
		goto e6
	}
	Fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fq != 0 {
		goto g
	}
e6:
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[227])))
	if Fs == 0 {
		goto e7
	}
	km = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[213])))
	Fu = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[228])))
	Fv = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[229])))
	Fw = m.Env.PyObject_SetAttr(m, Ft, Fu, Fv)
	a = m.M
	if Fw < 0 {
		goto g
	}
e7:
	kn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kn == 0 {
		goto g
	}
	Fx = m.G1
	Fy = m.Env.PyDict_GetItemString(m, kn, Fx+16776)
	a = m.M
	if Fy != 0 {
		goto e8
	}
	m8 = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[213])))
	FA = m.Env.PyDict_SetItemString(m, kn, m8+16776, Fz)
	a = m.M
	if FA < 0 {
		goto g
	}
e8:
	FB = Fn4247(m)
	a = m.M
	if FB < 0 {
		goto g
	}
	FC = Fn4248(m)
	a = m.M
	if FC < 0 {
		goto g
	}
	FD = Fn4249(m)
	a = m.M
	if FD < 0 {
		goto g
	}
	FE = Fn4250(m)
	a = m.M
	if FE < 0 {
		goto g
	}
	FF = Fn4251(m)
	a = m.M
	if FF < 0 {
		goto g
	}
	FG = Fn4252(m)
	a = m.M
	if FG < 0 {
		goto g
	}
	FH = Fn4253(m)
	a = m.M
	if FH < 0 {
		goto g
	}
	g = 1
	FI = Fn4254(m)
	a = m.M
	if 0 <= FI {
		goto e9
	}
	c = b
	d = g
	e = 1
	goto a
L:
	m6 = 1
	Fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[225]))) = m6
	Fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fo == 0 {
		goto e5
	}
	c = b
	d = 1
	e = m6
	goto a
e9:
	fs = 0
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[230])))
	dD = Fn4255(m, FK, fs, fs, fs, fs)
	a = m.M
	if dD == 0 {
		c = b
		d = g
		e = 5
		goto a
	}
	m9 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[214])))
	FM = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[230])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, dD)
	a = m.M
	if 0 <= FN {
		goto fa
	}
	hd = dD
	he = 5
	hf = fs
M:
	V = hd
	W = he
	X = 0
	Y = hf
f:
	D4 = V
	D5 = W
	D6 = X
	D7 = 0
	D8 = Y
fb:
	D9 = D4
	Ea = D5
	Eb = D6
	Ec = 0
	Ed = D7
	Ee = D8
fc:
	eU = D9
	eV = Ea
	eW = Eb
	eX = Ec
	eY = Ed
	eZ = Ee
	e0 = 0
C:
	hg = eU
	hh = eV
	hi = eW
	hj = eX
	hk = eY
	hl = eZ
	hm = e0
	hn = 0
N:
	Ef = 0
	l = hg
	n = b
	o = g
	p = hh
	q = hi
	r = Ef
	s = hj
	t = hk
	u = hl
	v = Ef
	w = hm
	x = hn
b:
	Eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Eg {
		goto a2
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Eh
	if Eh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a2:
	l4 = 0
	if r == l4 {
		e1 = n
		e2 = o
		e3 = p
		e4 = q
		e5 = s
		e6 = t
		e7 = u
		e8 = v
		e9 = w
		fa = l4
		fb = x
		goto O
	}
	dn = n
	do = o
	dp = p
	dq = q
	dr = r
	ds = s
	dt = t
	du = u
	dv = v
	dw = w
	dx = l4
	dy = x
P:
	Ei = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Ei {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Ej
	if Ej != 0 {
		e1 = dn
		e2 = do
		e3 = dp
		e4 = dq
		e5 = ds
		e6 = dt
		e7 = du
		e8 = dv
		e9 = dw
		fa = dx
		fb = dy
		goto O
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	e1 = dn
	e2 = do
	e3 = dp
	e4 = dq
	e5 = ds
	e6 = dt
	e7 = du
	e8 = dv
	e9 = dw
	fa = dx
	fb = dy
O:
	if e8 == 0 {
		fc = e1
		fd = e2
		fe = e3
		ff = e4
		fg = e5
		fh = e6
		fi = e7
		fj = e9
		fk = fa
		fl = fb
		goto Q
	}
	ho = e1
	hp = e2
	hq = e3
	hr = e4
	hs = e5
	ht = e6
	hu = e7
	hv = e8
	hw = e9
	hx = fa
	hy = fb
a3:
	Ek = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ek {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = El
	if El != 0 {
		fc = ho
		fd = hp
		fe = hq
		ff = hr
		fg = hs
		fh = ht
		fi = hu
		fj = hw
		fk = hx
		fl = hy
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	fc = ho
	fd = hp
	fe = hq
	ff = hr
	fg = hs
	fh = ht
	fi = hu
	fj = hw
	fk = hx
	fl = hy
Q:
	if fl == 0 {
		hz = fc
		hA = fd
		hB = fe
		hC = ff
		hD = fg
		hE = fh
		hF = fi
		hG = fj
		hH = fk
		goto ac
	}
	jS = fc
	jT = fd
	jU = fe
	jV = ff
	jW = fg
	jX = fh
	jY = fi
	jZ = fj
	j0 = fk
	j1 = fl
fd:
	Em = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Em {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = En
	if En != 0 {
		hz = jS
		hA = jT
		hB = jU
		hC = jV
		hD = jW
		hE = jX
		hF = jY
		hG = jZ
		hH = j0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	hz = jS
	hA = jT
	hB = jU
	hC = jV
	hD = jW
	hE = jX
	hF = jY
	hG = jZ
	hH = j0
ac:
	if hG == 0 {
		hI = hz
		hJ = hA
		hK = hB
		hL = hC
		dz = hD
		dA = hE
		hM = hF
		hN = hH
		goto ad
	}
	a3 = hz
	a4 = hA
	a5 = hB
	a6 = hC
	a7 = hD
	a8 = hE
	a9 = hF
	ba = hG
	bb = hH
p:
	Eo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Eo {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ep
	if Ep != 0 {
		hI = a3
		hJ = a4
		hK = a5
		hL = a6
		dz = a7
		dA = a8
		hM = a9
		hN = bb
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	hI = a3
	hJ = a4
	hK = a5
	hL = a6
	dz = a7
	dA = a8
	hM = a9
	hN = bb
ad:
	if dz == 0 {
		goto ae
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Eq {
		goto ae
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Er
	if Er != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ae:
	if dA == 0 {
		goto af
	}
	Es = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Es {
		goto af
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Et
	if Et != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
af:
	if hL == 0 {
		hU = hI
		hV = hJ
		hW = hK
		dB = hM
		hX = hN
		goto ag
	}
	hO = hI
	hP = hJ
	hQ = hK
	hR = hL
	hS = hM
	hT = hN
a4:
	Eu = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Eu {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Ev
	if Ev != 0 {
		hU = hO
		hV = hP
		hW = hQ
		dB = hS
		hX = hT
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	hU = hO
	hV = hP
	hW = hQ
	dB = hS
	hX = hT
ag:
	if dB == 0 {
		goto ah
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ew {
		goto ah
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ex
	if Ex != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ah:
	if hX == 0 {
		c = hU
		d = hV
		e = hW
		goto a
	}
	bQ = hU
	bR = hV
	bS = hW
	bT = hX
y:
	Ey = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ey {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Ez
	if Ez != 0 {
		c = bQ
		d = bR
		e = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bQ
	d = bR
	e = bS
	goto a
fa:
	na = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < na {
		goto a5
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nb
	if nb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
a5:
	nc = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FO
	ko = 0
	FP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[232])))
	cr = Fn4255(m, FP, b+48, 1, ko, ko)
	a = m.M
	if cr == 0 {
		c = b
		d = 1
		e = 6
		goto a
	}
	nd = 6
	FQ = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[231])))
	dE = Fn4256(m, cr, ne)
	a = m.M
	if dE == 0 {
		aG = cr
		aH = nd
		aI = ko
		goto j
	}
	nf = 0
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[214])))
	FT = m.Env.PyDict_SetItem(m, FS, ne, dE)
	a = m.M
	if FT < nf {
		z = cr
		A = nd
		B = dE
		C = nf
		goto c
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ng {
		goto a6
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nh
	if nh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a6:
	ni = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ni {
		goto a7
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nj
	if nj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a7:
	kp = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FV
	kq = 0
	FW = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[235])))
	bc = Fn4255(m, FW, b+48, 2, kq, kq)
	a = m.M
	if bc != 0 {
		goto fe
	}
	c = b
	d = 1
	e = 7
	goto a
j:
	D3 = 0
	D4 = aG
	D5 = aH
	D6 = D3
	D7 = aI
	D8 = D3
	goto fb
c:
	eT = 0
	l = z
	n = b
	o = g
	p = A
	q = eT
	r = B
	s = eT
	t = eT
	u = eT
	v = C
	w = eT
	x = eT
	goto b
fe:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[234])))
	h8 = 7
	nm = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[233])))
	dF = Fn4256(m, bc, nm)
	a = m.M
	if dF == 0 {
		aG = bc
		aH = h8
		aI = kq
		goto j
	}
	nn = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[214])))
	FZ = m.Env.PyDict_SetItem(m, FY, nm, dF)
	a = m.M
	if FZ < nn {
		cm = bc
		cn = h8
		co = dF
		cp = nn
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		goto a8
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a8:
	dG = Fn4256(m, bc, nl)
	a = m.M
	if dG == 0 {
		E = bc
		F = h8
		goto d
	}
	nq = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[214])))
	F2 = m.Env.PyDict_SetItem(m, F1, nl, dG)
	a = m.M
	if F2 < nq {
		z = bc
		A = h8
		B = dG
		C = nq
		goto c
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nr {
		goto a9
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ns
	if ns != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
a9:
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto ba
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nu
	if nu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ba:
	F3 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	kr = 0
	cs = Fn4255(m, nv, b+48, 1, kr, kr)
	a = m.M
	if cs != 0 {
		goto ff
	}
	c = b
	d = 1
	e = 8
	goto a
ai:
	D2 = 0
	l = lV
	n = b
	o = g
	p = lW
	q = lX
	r = lY
	s = lZ
	t = l1
	u = l2
	v = D2
	w = l3
	x = D2
	goto b
bb:
	lV = DV
	lW = DW
	lX = DX
	lY = DY
	lZ = DZ
	l1 = D0
	l2 = D1
	l3 = 0
	goto ai
r:
	DV = dh
	DW = di
	DX = dj
	DY = dk
	DZ = 0
	D0 = dl
	D1 = dm
	goto bb
R:
	dh = jN
	di = jO
	dj = 0
	dk = jP
	dl = jQ
	dm = jR
	goto r
q:
	jN = cm
	jO = cn
	jP = co
	jQ = cp
	jR = 0
	goto R
d:
	hd = E
	he = F
	hf = 0
	goto M
ff:
	nw = 8
	F4 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[236])))
	dH = Fn4256(m, cs, nx)
	a = m.M
	if dH == 0 {
		aG = cs
		aH = nw
		aI = kr
		goto j
	}
	ny = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[214])))
	F7 = m.Env.PyDict_SetItem(m, F6, nx, dH)
	a = m.M
	if F7 < ny {
		z = cs
		A = nw
		B = dH
		C = ny
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nz {
		goto bc
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nA
	if nA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bc:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto bd
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bd:
	ks = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F9
	kt = 0
	Ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[239])))
	bd = Fn4255(m, Ga, b+48, 2, kt, kt)
	a = m.M
	if bd == 0 {
		c = b
		d = 1
		e = 9
		goto a
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[238])))
	h9 = 9
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[237])))
	dI = Fn4256(m, bd, nF)
	a = m.M
	if dI == 0 {
		aG = bd
		aH = h9
		aI = kt
		goto j
	}
	nG = 0
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[214])))
	Gd = m.Env.PyDict_SetItem(m, Gc, nF, dI)
	a = m.M
	if Gd < nG {
		cm = bd
		cn = h9
		co = dI
		cp = nG
		goto q
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nH {
		goto be
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nI
	if nI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
be:
	dJ = Fn4256(m, bd, nE)
	a = m.M
	if dJ == 0 {
		E = bd
		F = h9
		goto d
	}
	nJ = 0
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[214])))
	Gg = m.Env.PyDict_SetItem(m, Gf, nE, dJ)
	a = m.M
	if Gg < nJ {
		z = bd
		A = h9
		B = dJ
		C = nJ
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nK {
		goto bf
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nL
	if nL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bf:
	nM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nM {
		goto bg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nN
	if nN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	ku = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gh
	Yv = *(*int64)(unsafe.Add(a, uint32(ku)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Yv
	kv = 0
	Gi = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[242])))
	aq = Fn4255(m, Gi, b+48, 3, kv, kv)
	a = m.M
	if aq == 0 {
		c = b
		d = 1
		e = 10
		goto a
	}
	kw = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[243])))
	nP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[241])))
	dK = 10
	nQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[240])))
	dL = Fn4256(m, aq, nQ)
	a = m.M
	if dL == 0 {
		aG = aq
		aH = dK
		aI = kv
		goto j
	}
	nR = 0
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[214])))
	Gl = m.Env.PyDict_SetItem(m, Gk, nQ, dL)
	a = m.M
	if Gl < nR {
		cm = aq
		cn = dK
		co = dL
		cp = nR
		goto q
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nS {
		goto bh
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nT
	if nT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bh:
	dM = Fn4256(m, aq, nP)
	a = m.M
	if dM == 0 {
		E = aq
		F = dK
		goto d
	}
	nU = 0
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[214])))
	Go = m.Env.PyDict_SetItem(m, Gn, nP, dM)
	a = m.M
	if Go < nU {
		cm = aq
		cn = dK
		co = dM
		cp = nU
		goto q
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	dN = Fn4256(m, aq, nO)
	a = m.M
	if dN == 0 {
		E = aq
		F = dK
		goto d
	}
	nX = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[214])))
	Gr = m.Env.PyDict_SetItem(m, Gq, nO, dN)
	a = m.M
	if Gr < nX {
		z = aq
		A = dK
		B = dN
		C = nX
		goto c
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nY {
		goto bj
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nZ
	if nZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bj:
	n0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n0 {
		goto bk
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n1
	if n1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	ft = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gv
	kx = 0
	Gw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[248])))
	Z = Fn4255(m, Gw, b+48, 4, kx, kx)
	a = m.M
	if Z == 0 {
		c = b
		d = 1
		e = 11
		goto a
	}
	ia = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[247])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[246])))
	n4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[245])))
	bV = 11
	n5 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[244])))
	dO = Fn4256(m, Z, n5)
	a = m.M
	if dO == 0 {
		aG = Z
		aH = bV
		aI = kx
		goto j
	}
	n6 = 0
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[214])))
	Gz = m.Env.PyDict_SetItem(m, Gy, n5, dO)
	a = m.M
	if Gz < n6 {
		cm = Z
		cn = bV
		co = dO
		cp = n6
		goto q
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n7 {
		goto bl
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n8
	if n8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bl:
	dP = Fn4256(m, Z, n4)
	a = m.M
	if dP == 0 {
		E = Z
		F = bV
		goto d
	}
	n9 = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[214])))
	GC = m.Env.PyDict_SetItem(m, GB, n4, dP)
	a = m.M
	if GC < n9 {
		cm = Z
		cn = bV
		co = dP
		cp = n9
		goto q
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto bm
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bm:
	dQ = Fn4256(m, Z, n3)
	a = m.M
	if dQ == 0 {
		E = Z
		F = bV
		goto d
	}
	oc = 0
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[214])))
	GF = m.Env.PyDict_SetItem(m, GE, n3, dQ)
	a = m.M
	if GF < oc {
		cm = Z
		cn = bV
		co = dQ
		cp = oc
		goto q
	}
	od = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bn:
	dR = Fn4256(m, Z, n2)
	a = m.M
	if dR == 0 {
		E = Z
		F = bV
		goto d
	}
	of = 0
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[214])))
	GI = m.Env.PyDict_SetItem(m, GH, n2, dR)
	a = m.M
	if GI < of {
		z = Z
		A = bV
		B = dR
		C = of
		goto c
	}
	og = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < og {
		goto bo
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oh
	if oh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bo:
	oi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oi {
		goto bp
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oj
	if oj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	ok = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GJ
	ky = 0
	GK = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[250])))
	ct = Fn4255(m, GK, b+48, 1, ky, ky)
	a = m.M
	if ct == 0 {
		c = b
		d = 1
		e = 12
		goto a
	}
	ol = 12
	GL = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[249])))
	dS = Fn4256(m, ct, om)
	a = m.M
	if dS == 0 {
		aG = ct
		aH = ol
		aI = ky
		goto j
	}
	on = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[214])))
	GO = m.Env.PyDict_SetItem(m, GN, om, dS)
	a = m.M
	if GO < on {
		z = ct
		A = ol
		B = dS
		C = on
		goto c
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oo {
		goto bq
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = op
	if op != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bq:
	oq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oq {
		goto br
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = or
	if or != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
br:
	bW = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GR
	GS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[258])))
	os = 0
	dT = Fn4255(m, GW, b+48, 7, os, os)
	a = m.M
	if dT == 0 {
		c = b
		d = 1
		e = 13
		goto a
	}
	cu = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G2
	G4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G4
	Ha = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hb
	kz = 0
fg:
	ot = *(*int32)(unsafe.Add(a, uint32(b+48+kz)))
	dU = Fn4256(m, dT, ot)
	a = m.M
	if dU == 0 {
		goto bs
	}
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[214])))
	He = m.Env.PyDict_SetItem(m, Hd, ot, dU)
	a = m.M
	if He < 0 {
		goto bs
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ou {
		goto bt
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov
	if ov != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bt:
	ow = kz + 4
	if ow != 28 {
		kz = ow
		goto fg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ox {
		goto bu
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oy
	if oy != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bu:
	kA = m.G1
	Yw = *(*int64)(unsafe.Add(a, uint32(kA)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Yw
	Hf = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hf
	kB = 0
	Hg = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[261])))
	ar = Fn4255(m, Hg, b+48, 3, kB, kB)
	a = m.M
	if ar != 0 {
		goto fh
	}
	c = b
	d = 1
	e = 15
	goto a
s:
	DU = 0
	DV = dc
	DW = dd
	DX = DU
	DY = de
	DZ = df
	D0 = DU
	D1 = dg
	goto bb
D:
	dc = g9
	dd = ha
	de = hb
	df = hc
	dg = 0
	goto s
E:
	lU = 0
	D9 = g6
	Ea = g7
	Eb = lU
	Ec = g8
	Ed = lU
	Ee = lU
	goto fc
bv:
	pN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pN {
		goto bw
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pO
	if pO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	if pM == 0 {
		goto S
	}
	kJ = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Io
	Ip = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[263])))
	Iq = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[264])))
	cy = Fn4255(m, Ip, b+48, 1, Iq, 2)
	a = m.M
	if cy != 0 {
		goto fi
	}
	c = b
	d = 1
	e = 25
	goto a
bs:
	kI = 0
	dh = dT
	di = 13
	dj = kI
	dk = dU
	dl = kI
	dm = kI
	goto r
fh:
	kC = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[260])))
	oA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[265])))
	dV = 15
	oB = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[259])))
	dW = Fn4256(m, ar, oB)
	a = m.M
	if dW == 0 {
		aG = ar
		aH = dV
		aI = kB
		goto j
	}
	oC = 0
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[214])))
	Hj = m.Env.PyDict_SetItem(m, Hi, oB, dW)
	a = m.M
	if Hj < oC {
		cm = ar
		cn = dV
		co = dW
		cp = oC
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oD {
		goto bx
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oE
	if oE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bx:
	dX = Fn4256(m, ar, oA)
	a = m.M
	if dX == 0 {
		E = ar
		F = dV
		goto d
	}
	oF = 0
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[214])))
	Hm = m.Env.PyDict_SetItem(m, Hl, oA, dX)
	a = m.M
	if Hm < oF {
		g9 = ar
		ha = dV
		hb = dX
		hc = oF
		goto D
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oG {
		goto by
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oH
	if oH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
by:
	dY = Fn4256(m, ar, oz)
	a = m.M
	if dY == 0 {
		E = ar
		F = dV
		goto d
	}
	oI = 0
	Hn = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[214])))
	Hp = m.Env.PyDict_SetItem(m, Ho, oz, dY)
	a = m.M
	if Hp < oI {
		z = ar
		A = dV
		B = dY
		C = oI
		goto c
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oJ {
		goto bz
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oK
	if oK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bz:
	oL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oL {
		goto bA
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oM
	if oM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bA:
	ib = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hs
	kD = 0
	Ht = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[269])))
	as = Fn4255(m, Ht, b+48, 3, kD, kD)
	a = m.M
	if as == 0 {
		c = b
		d = 1
		e = 16
		goto a
	}
	kE = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[268])))
	oO = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[267])))
	dZ = 16
	oP = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[266])))
	d0 = Fn4256(m, as, oP)
	a = m.M
	if d0 == 0 {
		g6 = as
		g7 = dZ
		g8 = kD
		goto E
	}
	oQ = 0
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[214])))
	Hw = m.Env.PyDict_SetItem(m, Hv, oP, d0)
	a = m.M
	if Hw < oQ {
		g9 = as
		ha = dZ
		hb = d0
		hc = oQ
		goto D
	}
	oR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oR {
		goto bB
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oS
	if oS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bB:
	d1 = Fn4256(m, as, oO)
	a = m.M
	if d1 == 0 {
		E = as
		F = dZ
		goto d
	}
	oT = 0
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[214])))
	Hz = m.Env.PyDict_SetItem(m, Hy, oO, d1)
	a = m.M
	if Hz < oT {
		g9 = as
		ha = dZ
		hb = d1
		hc = oT
		goto D
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oU {
		goto bC
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oV
	if oV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bC:
	d2 = Fn4256(m, as, oN)
	a = m.M
	if d2 == 0 {
		E = as
		F = dZ
		goto d
	}
	oW = 0
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[214])))
	HC = m.Env.PyDict_SetItem(m, HB, oN, d2)
	a = m.M
	if HC < oW {
		z = as
		A = dZ
		B = d2
		C = oW
		goto c
	}
	oX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oX {
		goto bD
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oY
	if oY != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bD:
	oZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oZ {
		goto bE
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = o0
	if o0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bE:
	kF = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[271])))
	HF = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[272])))
	cv = Fn4255(m, HE, b+48, 1, HF, 2)
	a = m.M
	if cv == 0 {
		c = b
		d = 1
		e = 18
		goto a
	}
	o1 = 18
	HG = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[270])))
	d3 = Fn4256(m, cv, o2)
	a = m.M
	if d3 == 0 {
		E = cv
		F = o1
		goto d
	}
	o3 = 0
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[214])))
	HJ = m.Env.PyDict_SetItem(m, HI, o2, d3)
	a = m.M
	if HJ < o3 {
		z = cv
		A = o1
		B = d3
		C = o3
		goto c
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o4 {
		goto bF
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o5
	if o5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bF:
	o6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < o6 {
		goto bG
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = o7
	if o7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	kG = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[274])))
	o8 = 1
	HM = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[275])))
	cw = Fn4255(m, HL, b+48, o8, HM, o8)
	a = m.M
	if cw == 0 {
		c = b
		d = 1
		e = 19
		goto a
	}
	o9 = 19
	HN = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[273])))
	d4 = Fn4256(m, cw, pa)
	a = m.M
	if d4 == 0 {
		E = cw
		F = o9
		goto d
	}
	pb = 0
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[214])))
	HQ = m.Env.PyDict_SetItem(m, HP, pa, d4)
	a = m.M
	if HQ < pb {
		z = cw
		A = o9
		B = d4
		C = pb
		goto c
	}
	pc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pc {
		goto bH
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pd
	if pd != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bH:
	pe = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pe {
		goto bI
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pf
	if pf != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bI:
	ic = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HR
	HS = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HS
	HT = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[278])))
	HU = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[279])))
	be = Fn4255(m, HT, b+48, 2, HU, 1)
	a = m.M
	if be == 0 {
		c = b
		d = 1
		e = 20
		goto a
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[277])))
	id = 20
	pi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[276])))
	d5 = Fn4256(m, be, pi)
	a = m.M
	if d5 == 0 {
		E = be
		F = id
		goto d
	}
	pj = 0
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[214])))
	HX = m.Env.PyDict_SetItem(m, HW, pi, d5)
	a = m.M
	if HX < pj {
		g9 = be
		ha = id
		hb = d5
		hc = pj
		goto D
	}
	pk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pk {
		goto bJ
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pl
	if pl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bJ:
	d6 = Fn4256(m, be, ph)
	a = m.M
	if d6 == 0 {
		E = be
		F = id
		goto d
	}
	pm = 0
	HY = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[214])))
	H0 = m.Env.PyDict_SetItem(m, HZ, ph, d6)
	a = m.M
	if H0 < pm {
		z = be
		A = id
		B = d6
		C = pm
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pn {
		goto bK
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = po
	if po != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bK:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto bL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bL:
	ie = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H1
	H2 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H2
	H3 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[282])))
	H4 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[283])))
	bf = Fn4255(m, H3, b+48, 2, H4, 1)
	a = m.M
	if bf == 0 {
		c = b
		d = 1
		e = 21
		goto a
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[281])))
	ig = 21
	pt = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[280])))
	d7 = Fn4256(m, bf, pt)
	a = m.M
	if d7 == 0 {
		E = bf
		F = ig
		goto d
	}
	pu = 0
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[214])))
	H7 = m.Env.PyDict_SetItem(m, H6, pt, d7)
	a = m.M
	if H7 < pu {
		g9 = bf
		ha = ig
		hb = d7
		hc = pu
		goto D
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pv {
		goto bM
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pw
	if pw != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bM:
	d8 = Fn4256(m, bf, ps)
	a = m.M
	if d8 == 0 {
		E = bf
		F = ig
		goto d
	}
	px = 0
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[214])))
	Ia = m.Env.PyDict_SetItem(m, H9, ps, d8)
	a = m.M
	if Ia < px {
		z = bf
		A = ig
		B = d8
		C = px
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < py {
		goto bN
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pz
	if pz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bN:
	pA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pA {
		goto bO
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pB
	if pB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bO:
	kH = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[285])))
	pC = 1
	Id = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[286])))
	cx = Fn4255(m, Ic, b+48, pC, Id, pC)
	a = m.M
	if cx == 0 {
		c = b
		d = 1
		e = 22
		goto a
	}
	pD = 22
	Ie = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[284])))
	d9 = Fn4256(m, cx, pE)
	a = m.M
	if d9 == 0 {
		E = cx
		F = pD
		goto d
	}
	pF = 0
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[214])))
	Ih = m.Env.PyDict_SetItem(m, Ig, pE, d9)
	a = m.M
	if Ih < pF {
		z = cx
		A = pD
		B = d9
		C = pF
		goto c
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pG {
		goto bP
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pH
	if pH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bP:
	pI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pI {
		goto bQ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pJ
	if pJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bQ:
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[251])))
	bg = Fn4257(m, Ij)
	a = m.M
	if bg == 0 {
		c = b
		d = 1
		e = 24
		goto a
	}
	Ik = m.G22
	if bg == Ik {
		goto bR
	}
	Il = m.G21
	if bg == Il {
		goto bR
	}
	Im = m.G5
	if bg != Im {
		goto fj
	}
bR:
	In = m.G22
	pM = base.B2i32(bg == In)
	goto bv
fj:
	pK = 0
	pL = m.Env.PyObject_IsTrue(m, bg)
	a = m.M
	if pK <= pL {
		pM = pL
		goto bv
	}
	hd = bg
	he = 24
	hf = pK
	goto M
S:
	qb = 0
	ih = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[217])))
	qc = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[287])))
	IK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[288])))
	IL = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[289])))
	G = Fn4258(m, qb, IJ, qc, qc, IK, IL)
	a = m.M
	if G != 0 {
		goto fk
	}
	c = b
	d = 1
	e = 31
	goto a
fi:
	pP = 25
	Ir = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[262])))
	ea = Fn4256(m, cy, pQ)
	a = m.M
	if ea == 0 {
		E = cy
		F = pP
		goto d
	}
	pR = 0
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[214])))
	Iu = m.Env.PyDict_SetItem(m, It, pQ, ea)
	a = m.M
	if Iu < pR {
		z = cy
		A = pP
		B = ea
		C = pR
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pS {
		goto bS
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pT
	if pT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bS:
	pU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pU {
		goto bT
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pV
	if pV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bT:
	kK = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iv
	Iw = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[291])))
	Ix = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[292])))
	cz = Fn4255(m, Iw, b+48, 1, Ix, 2)
	a = m.M
	if cz == 0 {
		c = b
		d = 1
		e = 26
		goto a
	}
	pW = 26
	Iy = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[290])))
	eb = Fn4256(m, cz, pX)
	a = m.M
	if eb == 0 {
		E = cz
		F = pW
		goto d
	}
	pY = 0
	Iz = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[214])))
	IB = m.Env.PyDict_SetItem(m, IA, pX, eb)
	a = m.M
	if IB < pY {
		z = cz
		A = pW
		B = eb
		C = pY
		goto c
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pZ {
		goto bU
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = p0
	if p0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bU:
	p1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < p1 {
		goto bV
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = p2
	if p2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bV:
	kL = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[294])))
	p3 = 1
	IE = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[295])))
	cA = Fn4255(m, ID, b+48, p3, IE, p3)
	a = m.M
	if cA == 0 {
		c = b
		d = 1
		e = 27
		goto a
	}
	p4 = 27
	IF = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[293])))
	ec = Fn4256(m, cA, p5)
	a = m.M
	if ec == 0 {
		E = cA
		F = p4
		goto d
	}
	p6 = 0
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[214])))
	II = m.Env.PyDict_SetItem(m, IH, p5, ec)
	a = m.M
	if II < p6 {
		z = cA
		A = p4
		B = ec
		C = p6
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < p7 {
		goto bW
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = p8
	if p8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bW:
	p9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < p9 {
		goto S
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qa
	if qa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto S
fk:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		g6 = G
		g7 = 31
		g8 = qb
		goto E
	}
	qd = 0
	qe = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[296])))
	IN = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[297])))
	IO = m.Env.PyDict_SetItem(m, at, IM, IN)
	a = m.M
	if IO < qd {
		db = qd
		goto t
	}
	qf = 0
	qg = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[263])))
	IQ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[298])))
	IR = m.Env.PyDict_SetItem(m, at, IP, IQ)
	a = m.M
	if IR < qf {
		db = qf
		goto t
	}
	qh = 0
	qi = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[299])))
	IT = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[300])))
	IU = m.Env.PyDict_SetItem(m, at, IS, IT)
	a = m.M
	if IU < qh {
		db = qh
		goto t
	}
	qj = 0
	qk = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[301])))
	IW = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[302])))
	IX = m.Env.PyDict_SetItem(m, at, IV, IW)
	a = m.M
	if IX < qj {
		db = qj
		goto t
	}
	ql = 0
	qm = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[303])))
	IZ = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[302])))
	I0 = m.Env.PyDict_SetItem(m, at, IY, IZ)
	a = m.M
	if I0 < ql {
		db = ql
		goto t
	}
	qn = 0
	qo = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[304])))
	I2 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[305])))
	I3 = m.Env.PyDict_SetItem(m, at, I1, I2)
	a = m.M
	if I3 < qn {
		db = qn
		goto t
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I5 = m.G9
	I6 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[306])))
	if I4 != I5 {
		goto fl
	}
	I7 = m.Env.PyDict_SetItem(m, G, qp, at)
	a = m.M
	qq = I7
fm:
	qr = 0
	if qq < qr {
		db = qr
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qs {
		goto bX
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qt
	if qt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bX:
	I9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Ja = m.G9
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[307])))
	qw = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[296])))
	if I9 != Ja {
		goto fn
	}
	Jb = m.Env.PyDict_SetItem(m, G, qw, qv)
	a = m.M
	qx = Jb
fo:
	ii = 0
	if ii <= qx {
		goto fp
	}
	hd = G
	he = 45
	hf = ii
	goto M
t:
	dc = G
	dd = 31
	de = at
	df = db
	dg = 0
	goto s
fl:
	I8 = m.Env.PyObject_SetItem(m, G, qp, at)
	a = m.M
	qq = I8
	goto fm
fn:
	Jc = m.Env.PyObject_SetItem(m, G, qw, qv)
	a = m.M
	qx = Jc
	goto fo
fp:
	qy = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[217])))
	Je = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[287])))
	Jf = m.G8
	aK = Fn4259(m, Jf, Je, Jd, G)
	a = m.M
	if aK == 0 {
		hd = G
		he = 31
		hf = ii
		goto M
	}
	Jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ij = 30
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[237])))
	ed = Fn4257(m, Ji)
	a = m.M
	if ed == 0 {
		qz = 0
		dh = G
		di = ij
		dj = qz
		dk = aK
		dl = qz
		dm = ii
		goto r
	}
	Jj = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jj
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	Jk = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[308])))
	if cB == ik {
		jN = G
		jO = ij
		jP = aK
		jQ = ed
		jR = ik
		goto R
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qA {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = qA + 1
fq:
	fu = m.Env.PyObject_Vectorcall(m, ed, b+52, int32(-2147483648), cB)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto bY
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bY:
	qD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qD {
		goto bZ
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qE
	if qE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bZ:
	if fu == 0 {
		DQ = G
		DR = ij
		DS = aK
		DT = ik
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ee = Fn4260(m, fu, b+52, -2147483647)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qF {
		goto b1
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qG
	if qG != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b1:
	if ee == 0 {
		am = G
		an = ij
		ao = aK
		goto h
	}
	qH = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[214])))
	Jm = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[287])))
	Jn = m.Env.PyDict_SetItem(m, Jl, Jm, ee)
	a = m.M
	if 0 <= Jn {
		goto fr
	}
	z = G
	A = 31
	B = aK
	C = ee
	goto c
b0:
	jN = DQ
	jO = DR
	jP = DS
	jQ = 0
	jR = DT
	goto R
h:
	g5 = 0
	lV = am
	lW = an
	lX = g5
	lY = ao
	lZ = g5
	l1 = g5
	l2 = g5
	l3 = g5
	goto ai
fr:
	qI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qI {
		goto b2
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qJ
	if qJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b2:
	qK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qK {
		goto b3
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qL
	if qL != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b3:
	qM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qM {
		goto b4
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qN
	if qN != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b4:
	qO = 0
	il = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[217])))
	qP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[309])))
	Jp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[288])))
	Jq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[310])))
	H = Fn4258(m, qO, Jo, qP, qP, Jp, Jq)
	a = m.M
	if H == 0 {
		c = b
		d = 1
		e = 55
		goto a
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		g6 = H
		g7 = 55
		g8 = qO
		goto E
	}
	qQ = 0
	qR = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[296])))
	Js = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[297])))
	Jt = m.Env.PyDict_SetItem(m, aJ, Jr, Js)
	a = m.M
	if Jt < qQ {
		eS = qQ
		goto z
	}
	qS = 0
	qT = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[263])))
	Jv = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[298])))
	Jw = m.Env.PyDict_SetItem(m, aJ, Ju, Jv)
	a = m.M
	if Jw < qS {
		eS = qS
		goto z
	}
	qU = 0
	qV = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[299])))
	Jy = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[290])))
	Jz = m.Env.PyDict_SetItem(m, aJ, Jx, Jy)
	a = m.M
	if Jz < qU {
		eS = qU
		goto z
	}
	qW = 0
	qX = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[304])))
	JB = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[305])))
	JC = m.Env.PyDict_SetItem(m, aJ, JA, JB)
	a = m.M
	if JC < qW {
		eS = qW
		goto z
	}
	qY = 0
	qZ = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[311])))
	JE = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[252])))
	JF = m.Env.PyDict_SetItem(m, aJ, JD, JE)
	a = m.M
	if JF < qY {
		eS = qY
		goto z
	}
	JG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JH = m.G9
	JI = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[306])))
	if JG != JH {
		goto fs
	}
	JJ = m.Env.PyDict_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JJ
ft:
	q2 = 0
	if q1 < q2 {
		eS = q2
		goto z
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < q3 {
		goto b5
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q4
	if q4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
b5:
	JL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	JM = m.G9
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[312])))
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[296])))
	if JL != JM {
		goto fu
	}
	JN = m.Env.PyDict_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JN
fv:
	im = 0
	if im <= q8 {
		goto fw
	}
	V = H
	W = 69
	X = im
	Y = 0
	goto f
z:
	dc = H
	dd = 55
	de = aJ
	df = eS
	dg = 0
	goto s
fs:
	JK = m.Env.PyObject_SetItem(m, H, q0, aJ)
	a = m.M
	q1 = JK
	goto ft
fu:
	JO = m.Env.PyObject_SetItem(m, H, q7, q6)
	a = m.M
	q8 = JO
	goto fv
fw:
	q9 = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[217])))
	JQ = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[309])))
	JR = m.G8
	aL = Fn4259(m, JR, JQ, JP, H)
	a = m.M
	if aL == 0 {
		V = H
		W = 55
		X = im
		Y = 0
		goto f
	}
	JS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	in = 54
	JT = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[237])))
	ef = Fn4257(m, JU)
	a = m.M
	if ef == 0 {
		g1 = H
		g2 = in
		g3 = im
		g4 = aL
		goto F
	}
	JV = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JV
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	JW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[308])))
	if cC != 0 {
		goto fx
	}
	dh = H
	di = in
	dj = ef
	dk = aL
	dl = 0
	dm = kM
	goto r
F:
	DP = 0
	dh = g1
	di = g2
	dj = g3
	dk = g4
	dl = DP
	dm = DP
	goto r
fx:
	ra = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ra {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ra + 1
fy:
	fv = m.Env.PyObject_Vectorcall(m, ef, b+52, int32(-2147483648), cC)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rb {
		goto b6
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rc
	if rc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b6:
	rd = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rd {
		goto b7
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = re
	if re != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
b7:
	if fv == 0 {
		DK = H
		DL = in
		DM = aL
		DN = kM
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eg = Fn4260(m, fv, b+52, -2147483647)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < rf {
		goto b9
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = rg
	if rg != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
b9:
	if eg == 0 {
		am = H
		an = in
		ao = aL
		goto h
	}
	rh = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[214])))
	JY = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[309])))
	JZ = m.Env.PyDict_SetItem(m, JX, JY, eg)
	a = m.M
	if 0 <= JZ {
		goto fz
	}
	z = H
	A = 55
	B = aL
	C = eg
	goto c
b8:
	DO = 0
	dh = DK
	di = DL
	dj = DO
	dk = DM
	dl = DO
	dm = DN
	goto r
fz:
	ri = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ri {
		goto ca
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rj
	if rj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ca:
	rk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rk {
		goto cb
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rl
	if rl != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cb:
	rm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rm {
		goto cc
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rn
	if rn != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cc:
	ro = 0
	io = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[217])))
	rp = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[313])))
	J1 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[288])))
	J2 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[314])))
	I = Fn4258(m, ro, J0, rp, rp, J1, J2)
	a = m.M
	if I == 0 {
		c = b
		d = 1
		e = 78
		goto a
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		g6 = I
		g7 = 78
		g8 = ro
		goto E
	}
	rq = 0
	rr = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[296])))
	J4 = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[297])))
	J5 = m.Env.PyDict_SetItem(m, bu, J3, J4)
	a = m.M
	if J5 < rq {
		lT = rq
		goto aj
	}
	rs = 0
	rt = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[299])))
	J7 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[300])))
	J8 = m.Env.PyDict_SetItem(m, bu, J6, J7)
	a = m.M
	if J8 < rs {
		lT = rs
		goto aj
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ka = m.G9
	Kb = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[306])))
	if J9 != Ka {
		goto fA
	}
	Kc = m.Env.PyDict_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kc
fB:
	rw = 0
	if rv < rw {
		lT = rw
		goto aj
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rx {
		goto cd
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ry
	if ry != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cd:
	Ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Kf = m.G9
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[315])))
	rB = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[296])))
	if Ke != Kf {
		goto fC
	}
	Kg = m.Env.PyDict_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kg
fD:
	ip = 0
	if ip <= rC {
		goto fE
	}
	V = I
	W = 87
	X = ip
	Y = 0
	goto f
aj:
	dc = I
	dd = 78
	de = bu
	df = lT
	dg = 0
	goto s
fA:
	Kd = m.Env.PyObject_SetItem(m, I, ru, bu)
	a = m.M
	rv = Kd
	goto fB
fC:
	Kh = m.Env.PyObject_SetItem(m, I, rB, rA)
	a = m.M
	rC = Kh
	goto fD
fE:
	rD = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[217])))
	Kj = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[313])))
	Kk = m.G8
	aM = Fn4259(m, Kk, Kj, Ki, I)
	a = m.M
	if aM == 0 {
		V = I
		W = 78
		X = ip
		Y = 0
		goto f
	}
	Kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	iq = 77
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[237])))
	eh = Fn4257(m, Kn)
	a = m.M
	if eh == 0 {
		g1 = I
		g2 = iq
		g3 = ip
		g4 = aM
		goto F
	}
	Ko = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ko
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	Kp = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[308])))
	if cD == ir {
		dc = I
		dd = iq
		de = aM
		df = eh
		dg = ir
		goto s
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rE {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = rE + 1
fF:
	fw = m.Env.PyObject_Vectorcall(m, eh, b+52, int32(-2147483648), cD)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rF {
		goto ce
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rG
	if rG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ce:
	rH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rH {
		goto cf
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rI
	if rI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cf:
	if fw == 0 {
		DG = I
		DH = iq
		DI = aM
		DJ = ir
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ei = Fn4260(m, fw, b+52, -2147483647)
	a = m.M
	rJ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < rJ {
		goto ch
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = rK
	if rK != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ch:
	if ei == 0 {
		am = I
		an = iq
		ao = aM
		goto h
	}
	rL = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[214])))
	Kr = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[313])))
	Ks = m.Env.PyDict_SetItem(m, Kq, Kr, ei)
	a = m.M
	if 0 <= Ks {
		goto fG
	}
	z = I
	A = 78
	B = aM
	C = ei
	goto c
cg:
	dc = DG
	dd = DH
	de = DI
	df = 0
	dg = DJ
	goto s
fG:
	rM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rM {
		goto ci
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rN
	if rN != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ci:
	rO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rO {
		goto cj
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rP
	if rP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	rQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rQ {
		goto ck
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rR
	if rR != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ck:
	rS = 0
	is = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[217])))
	rT = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[316])))
	Ku = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[288])))
	Kv = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[317])))
	J = Fn4258(m, rS, Kt, rT, rT, Ku, Kv)
	a = m.M
	if J == 0 {
		c = b
		d = 1
		e = 92
		goto a
	}
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		g6 = J
		g7 = 92
		g8 = rS
		goto E
	}
	rU = 0
	rV = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[296])))
	Kx = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[297])))
	Ky = m.Env.PyDict_SetItem(m, au, Kw, Kx)
	a = m.M
	if Ky < rU {
		da = rU
		goto u
	}
	rW = 0
	rX = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[263])))
	KA = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[298])))
	KB = m.Env.PyDict_SetItem(m, au, Kz, KA)
	a = m.M
	if KB < rW {
		da = rW
		goto u
	}
	rY = 0
	rZ = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[299])))
	KD = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[318])))
	KE = m.Env.PyDict_SetItem(m, au, KC, KD)
	a = m.M
	if KE < rY {
		da = rY
		goto u
	}
	r0 = 0
	r1 = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[319])))
	KG = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[320])))
	KH = m.Env.PyDict_SetItem(m, au, KF, KG)
	a = m.M
	if KH < r0 {
		da = r0
		goto u
	}
	r2 = 0
	r3 = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[321])))
	KJ = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[322])))
	KK = m.Env.PyDict_SetItem(m, au, KI, KJ)
	a = m.M
	if KK < r2 {
		da = r2
		goto u
	}
	r4 = 0
	r5 = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[304])))
	KM = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[305])))
	KN = m.Env.PyDict_SetItem(m, au, KL, KM)
	a = m.M
	if KN < r4 {
		da = r4
		goto u
	}
	KO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KP = m.G9
	KQ = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[306])))
	if KO != KP {
		goto fH
	}
	KR = m.Env.PyDict_SetItem(m, J, r6, au)
	a = m.M
	r7 = KR
fI:
	r8 = 0
	if r7 < r8 {
		da = r8
		goto u
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < r9 {
		goto cl
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sa
	if sa != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cl:
	KT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	KU = m.G9
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[323])))
	sd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[296])))
	if KT != KU {
		goto fJ
	}
	KV = m.Env.PyDict_SetItem(m, J, sd, sc)
	a = m.M
	se = KV
fK:
	it = 0
	if it <= se {
		goto fL
	}
	V = J
	W = 106
	X = it
	Y = 0
	goto f
G:
	lS = 0
	lV = gW
	lW = gX
	lX = lS
	lY = gY
	lZ = lS
	l1 = lS
	l2 = gZ
	l3 = g0
	goto ai
u:
	gW = J
	gX = 92
	gY = au
	gZ = 0
	g0 = da
	goto G
fH:
	KS = m.Env.PyObject_SetItem(m, J, r6, au)
	a = m.M
	r7 = KS
	goto fI
fJ:
	KW = m.Env.PyObject_SetItem(m, J, sd, sc)
	a = m.M
	se = KW
	goto fK
fL:
	sf = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[217])))
	KY = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[316])))
	KZ = m.G8
	aN = Fn4259(m, KZ, KY, KX, J)
	a = m.M
	if aN == 0 {
		V = J
		W = 92
		X = it
		Y = 0
		goto f
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iu = 91
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[237])))
	ej = Fn4257(m, K2)
	a = m.M
	if ej == 0 {
		g1 = J
		g2 = iu
		g3 = it
		g4 = aN
		goto F
	}
	K3 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K3
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iv
	K4 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[308])))
	if cE == iv {
		jN = J
		jO = iu
		jP = aN
		jQ = ej
		jR = iv
		goto R
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sg {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = sg + 1
fM:
	fx = m.Env.PyObject_Vectorcall(m, ej, b+52, int32(-2147483648), cE)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sh {
		goto cm
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = si
	if si != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cm:
	sj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sj {
		goto cn
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sk
	if sk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cn:
	if fx == 0 {
		DQ = J
		DR = iu
		DS = aN
		DT = iv
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ek = Fn4260(m, fx, b+52, -2147483647)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < sl {
		goto co
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = sm
	if sm != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
co:
	if ek == 0 {
		am = J
		an = iu
		ao = aN
		goto h
	}
	sn = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[214])))
	K6 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[316])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, ek)
	a = m.M
	if !(0 <= K7) {
		z = J
		A = 92
		B = aN
		C = ek
		goto c
	}
	so = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < so {
		goto cp
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sp
	if sp != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cp:
	sq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sq {
		goto cq
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sr
	if sr != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cq:
	ss = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ss {
		goto cr
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = st
	if st != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cr:
	su = 0
	iw = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[217])))
	sv = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[324])))
	K9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[288])))
	La = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[325])))
	K = Fn4258(m, su, K8, sv, sv, K9, La)
	a = m.M
	if K == 0 {
		c = b
		d = 1
		e = 115
		goto a
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto fN
	}
	kQ = K
	kR = 115
	kS = su
cs:
	tF = 0
	C1 = kQ
	C2 = kR
	C3 = tF
	C4 = tF
	C5 = kS
fO:
	C6 = 0
	eU = C1
	eV = C2
	eW = C3
	eX = C6
	eY = C6
	eZ = C4
	e0 = C5
	goto C
H:
	gW = K
	gX = 115
	gY = aO
	gZ = 0
	g0 = gV
	goto G
ak:
	gW = L
	gX = 134
	gY = bv
	gZ = 0
	g0 = lR
	goto G
al:
	DF = 0
	l = lJ
	n = b
	o = g
	p = lK
	q = lL
	r = DF
	s = lM
	t = lN
	u = lO
	v = lP
	w = lQ
	x = DF
	goto b
I:
	jM = 0
	lJ = gR
	lK = gS
	lL = jM
	lM = jM
	lN = jM
	lO = jM
	lP = gT
	lQ = gU
	goto al
ct:
	eR = 0
	dn = b
	do = g
	dp = 156
	dq = eR
	dr = DD
	ds = eR
	dt = eR
	du = eR
	dv = DE
	dw = eR
	dx = 0
	dy = eR
	goto P
cu:
	jL = 0
	l = Dx
	n = b
	o = g
	p = Dy
	q = Dz
	r = DA
	s = jL
	t = jL
	u = DB
	v = jL
	w = jL
	x = DC
	goto b
A:
	Dx = i
	Dy = eP
	Dz = eQ
	DA = k
	DB = 0
	DC = h
	goto cu
i:
	jK = 0
	l = ag
	n = b
	o = g
	p = ah
	q = jK
	r = ai
	s = jK
	t = jK
	u = jK
	v = aj
	w = ak
	x = al
	goto b
cv:
	gQ = 0
	l = i
	n = b
	o = g
	p = Dv
	q = gQ
	r = k
	s = gQ
	t = gQ
	u = gQ
	v = Dw
	w = gQ
	x = h
	goto b
T:
	ag = i
	ah = 180
	ai = k
	aj = bi
	ak = jJ
	al = h
	goto i
U:
	ag = i
	ah = 190
	ai = k
	aj = jI
	ak = bj
	al = h
	goto i
V:
	ag = i
	ah = 197
	ai = k
	aj = bl
	ak = jH
	al = h
	goto i
am:
	ag = i
	ah = 201
	ai = k
	aj = lI
	ak = by
	al = h
	goto i
an:
	gP = 0
	l = lD
	n = b
	o = g
	p = lE
	q = gP
	r = lF
	s = gP
	t = gP
	u = gP
	v = gP
	w = lG
	x = lH
	goto b
cw:
	jG = 0
	jS = b
	jT = g
	jU = Dr
	jV = jG
	jW = Ds
	jX = jG
	jY = jG
	jZ = Dt
	j0 = jG
	j1 = Du
	goto fd
ao:
	gO = 0
	e1 = b
	e2 = g
	e3 = lz
	e4 = gO
	e5 = gO
	e6 = gO
	e7 = gO
	e8 = lA
	e9 = lB
	fa = gO
	fb = lC
	goto O
v:
	ag = y
	ah = 210
	ai = c8
	aj = j
	ak = N
	al = c9
	goto i
J:
	ly = 0
	l = gH
	n = b
	o = g
	p = gI
	q = gJ
	r = ly
	s = ly
	t = gK
	u = gL
	v = gM
	w = gN
	x = ly
	goto b
cx:
	Dq = 0
	gH = y
	gI = Do
	gJ = Dp
	gK = Dq
	gL = Dq
	gM = j
	gN = N
	goto J
cy:
	Do = Dn
	Dp = 0
	goto cx
cz:
	Dm = 0
	l = y
	n = b
	o = g
	p = Dh
	q = Di
	r = Dm
	s = Dm
	t = Dj
	u = Dk
	v = j
	w = N
	x = Dl
	goto b
cA:
	Dg = 0
	Dh = fO
	Di = Dg
	Dj = bm
	Dk = Dg
	Dl = vO
	goto cz
w:
	lx = 0
	l = y
	n = b
	o = g
	p = fO
	q = lx
	r = lx
	s = ae
	t = bm
	u = lx
	v = j
	w = N
	x = c7
	goto b
cB:
	Dh = Dc
	Di = Dd
	Dj = 0
	Dk = De
	Dl = Df
	goto cz
cC:
	Db = 0
	Dc = C9
	Dd = Db
	De = Db
	Df = Da
	goto cB
k:
	jF = 0
	eU = aD
	eV = aE
	eW = jF
	eX = jF
	eY = jF
	eZ = jF
	e0 = aF
	goto C
x:
	gG = 0
	lJ = c4
	lK = c5
	lL = gG
	lM = gG
	lN = gG
	lO = gG
	lP = c6
	lQ = gG
	goto al
W:
	C8 = 0
	a3 = b
	a4 = g
	a5 = jA
	a6 = jB
	a7 = C8
	a8 = C8
	a9 = jC
	ba = jD
	bb = jE
	goto p
e:
	C7 = 0
	jA = O
	jB = C7
	jC = C7
	jD = P
	jE = Q
	goto W
ap:
	jz = 0
	a3 = b
	a4 = g
	a5 = 308
	a6 = jz
	a7 = jz
	a8 = jz
	a9 = jz
	ba = bC
	bb = lw
	goto p
X:
	jy = 0
	a3 = b
	a4 = g
	a5 = 357
	a6 = jy
	a7 = jy
	a8 = jy
	a9 = jy
	ba = bn
	bb = jx
	goto p
l:
	jw = 0
	hg = a0
	hh = a1
	hi = jw
	hj = jw
	hk = jw
	hl = jw
	hm = f
	hn = a2
	goto N
Y:
	O = jv
	P = f
	Q = 0
	goto e
B:
	jA = eM
	jB = eN
	jC = 0
	jD = f
	jE = eO
	goto W
aq:
	eM = lu
	eN = 0
	eO = lv
	goto B
fP:
	er = Fn4261(m, cH, eq)
	a = m.M
	if er == 0 {
		gR = cH
		gS = tE
		gT = eq
		gU = tD
		goto I
	}
	tG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < tG {
		goto cD
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = tH
	if tH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cD:
	tI = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tI {
		goto cE
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tJ
	if tJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R != 0 {
		goto fQ
	}
	DD = er
	DE = 0
	goto ct
fN:
	sw = 0
	sx = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[296])))
	Lc = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[297])))
	Ld = m.Env.PyDict_SetItem(m, aO, Lb, Lc)
	a = m.M
	if Ld < sw {
		gV = sw
		goto H
	}
	sy = 0
	sz = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[299])))
	Lf = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[318])))
	Lg = m.Env.PyDict_SetItem(m, aO, Le, Lf)
	a = m.M
	if Lg < sy {
		gV = sy
		goto H
	}
	sA = 0
	sB = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[319])))
	Li = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[320])))
	Lj = m.Env.PyDict_SetItem(m, aO, Lh, Li)
	a = m.M
	if Lj < sA {
		gV = sA
		goto H
	}
	sC = 0
	sD = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[321])))
	Ll = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[322])))
	Lm = m.Env.PyDict_SetItem(m, aO, Lk, Ll)
	a = m.M
	if Lm < sC {
		gV = sC
		goto H
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Lo = m.G9
	Lp = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[306])))
	if Ln != Lo {
		goto fR
	}
	Lq = m.Env.PyDict_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lq
fS:
	sG = 0
	if sF < sG {
		gV = sG
		goto H
	}
	sH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sH {
		goto cF
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sI
	if sI != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cF:
	Ls = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Lt = m.G9
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[326])))
	sL = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[296])))
	if Ls != Lt {
		goto fT
	}
	Lu = m.Env.PyDict_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lu
fU:
	ix = 0
	if ix <= sM {
		goto fV
	}
	V = K
	W = 127
	X = ix
	Y = 0
	goto f
fR:
	Lr = m.Env.PyObject_SetItem(m, K, sE, aO)
	a = m.M
	sF = Lr
	goto fS
fT:
	Lv = m.Env.PyObject_SetItem(m, K, sL, sK)
	a = m.M
	sM = Lv
	goto fU
fV:
	sN = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[217])))
	Lx = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[324])))
	Ly = m.G8
	aP = Fn4259(m, Ly, Lx, Lw, K)
	a = m.M
	if aP == 0 {
		V = K
		W = 115
		X = ix
		Y = 0
		goto f
	}
	Lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iy = 114
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[237])))
	el = Fn4257(m, LB)
	a = m.M
	if el == 0 {
		g1 = K
		g2 = iy
		g3 = ix
		g4 = aP
		goto F
	}
	LC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LC
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kN
	LD = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[308])))
	if cF == 0 {
		dh = K
		di = iy
		dj = el
		dk = aP
		dl = 0
		dm = kN
		goto r
	}
	sO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sO {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = sO + 1
fW:
	fy = m.Env.PyObject_Vectorcall(m, el, b+52, int32(-2147483648), cF)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < sP {
		goto cG
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = sQ
	if sQ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cG:
	sR = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sR {
		goto cH
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sS
	if sS != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cH:
	if fy == 0 {
		DK = K
		DL = iy
		DM = aP
		DN = kN
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	em = Fn4260(m, fy, b+52, -2147483647)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < sT {
		goto cI
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = sU
	if sU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
cI:
	if em == 0 {
		am = K
		an = iy
		ao = aP
		goto h
	}
	sV = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[214])))
	LF = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[324])))
	LG = m.Env.PyDict_SetItem(m, LE, LF, em)
	a = m.M
	if !(0 <= LG) {
		z = K
		A = 115
		B = aP
		C = em
		goto c
	}
	sW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sW {
		goto cJ
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sX
	if sX != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cJ:
	sY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sY {
		goto cK
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sZ
	if sZ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	s0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < s0 {
		goto cL
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = s1
	if s1 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cL:
	s2 = 0
	iz = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[217])))
	s3 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[327])))
	LI = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[288])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[328])))
	L = Fn4258(m, s2, LH, s3, s3, LI, LJ)
	a = m.M
	if L == 0 {
		c = b
		d = 1
		e = 134
		goto a
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		kQ = L
		kR = 134
		kS = s2
		goto cs
	}
	s4 = 0
	s5 = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[296])))
	LL = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[297])))
	LM = m.Env.PyDict_SetItem(m, bv, LK, LL)
	a = m.M
	if LM < s4 {
		lR = s4
		goto ak
	}
	s6 = 0
	s7 = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[299])))
	LO = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[329])))
	LP = m.Env.PyDict_SetItem(m, bv, LN, LO)
	a = m.M
	if LP < s6 {
		lR = s6
		goto ak
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LR = m.G9
	LS = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[306])))
	if LQ != LR {
		goto fX
	}
	LT = m.Env.PyDict_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LT
fY:
	ta = 0
	if s9 < ta {
		lR = ta
		goto ak
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tb {
		goto cM
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tc
	if tc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cM:
	LV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	LW = m.G9
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[330])))
	tf = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[296])))
	if LV != LW {
		goto fZ
	}
	LX = m.Env.PyDict_SetItem(m, L, tf, te)
	a = m.M
	tg = LX
f0:
	iA = 0
	if iA <= tg {
		goto f1
	}
	V = L
	W = 143
	X = iA
	Y = 0
	goto f
fX:
	LU = m.Env.PyObject_SetItem(m, L, s8, bv)
	a = m.M
	s9 = LU
	goto fY
fZ:
	LY = m.Env.PyObject_SetItem(m, L, tf, te)
	a = m.M
	tg = LY
	goto f0
f1:
	th = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[217])))
	L0 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[327])))
	L3 = m.G8
	aQ = Fn4259(m, L3, L0, LZ, L)
	a = m.M
	if aQ == 0 {
		V = L
		W = 134
		X = iA
		Y = 0
		goto f
	}
	L5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = 133
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[237])))
	en = Fn4257(m, Ma)
	a = m.M
	if en == 0 {
		g1 = L
		g2 = iB
		g3 = iA
		g4 = aQ
		goto F
	}
	Mb = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mb
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iC
	Mc = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[308])))
	if cG == iC {
		dc = L
		dd = iB
		de = aQ
		df = en
		dg = iC
		goto s
	}
	ti = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ti {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ti + 1
f2:
	fz = m.Env.PyObject_Vectorcall(m, en, b+52, int32(-2147483648), cG)
	a = m.M
	tj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < tj {
		goto cN
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = tk
	if tk != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cN:
	tl = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < tl {
		goto cO
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = tm
	if tm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cO:
	if fz == 0 {
		DG = L
		DH = iB
		DI = aQ
		DJ = iC
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eo = Fn4260(m, fz, b+52, -2147483647)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < tn {
		goto cP
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = to
	if to != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cP:
	if eo == 0 {
		am = L
		an = iB
		ao = aQ
		goto h
	}
	tp = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[214])))
	Me = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[327])))
	Mf = m.Env.PyDict_SetItem(m, Md, Me, eo)
	a = m.M
	if !(0 <= Mf) {
		z = L
		A = 134
		B = aQ
		C = eo
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tq {
		goto cQ
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = tr
	if tr != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cQ:
	ts = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ts {
		goto cR
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tt
	if tt != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cR:
	tu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tu {
		goto cS
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tv
	if tv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cS:
	kO = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[214])))
	Mh = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[331])))
	Mi = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[332])))
	Mj = m.Env.PyDict_SetItem(m, Mg, Mh, Mi)
	a = m.M
	if !(0 <= Mj) {
		c = b
		d = 1
		e = 147
		goto a
	}
	tw = 149
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[257])))
	fA = Fn4257(m, Ml)
	a = m.M
	if fA == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mn
	ep = Fn4260(m, fA, b+52, -2147483647)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < tx {
		goto cT
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ty
	if ty != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cT:
	if ep == 0 {
		c = b
		d = 1
		e = tw
		goto a
	}
	tz = 0
	tA = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[214])))
	Mp = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[333])))
	Mq = m.Env.PyDict_SetItem(m, Mo, Mp, ep)
	a = m.M
	if !(tz <= Mq) {
		V = ep
		W = 149
		X = tz
		Y = 0
		goto f
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tB {
		goto cU
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tC
	if tC != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cU:
	kP = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[214])))
	Ms = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[334])))
	Mt = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[335])))
	Mu = m.Env.PyDict_SetItem(m, Mr, Ms, Mt)
	a = m.M
	if !(0 <= Mu) {
		c = b
		d = 1
		e = 150
		goto a
	}
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[254])))
	cH = Fn4257(m, Mw)
	a = m.M
	if cH == 0 {
		c = b
		d = 1
		e = 156
		goto a
	}
	tD = 0
	tE = 156
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[333])))
	eq = Fn4257(m, My)
	a = m.M
	if eq != 0 {
		goto fP
	}
	kQ = cH
	kR = tE
	kS = tD
	goto cs
fQ:
	tK = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < tK {
		goto cV
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = tL
	if tL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cV:
	tM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tM {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = tM + 1
f3:
	i = Fn4262(m, R)
	a = m.M
	if i == 0 {
		DD = R
		DE = R
		goto ct
	}
	tN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tN {
		goto cW
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tO
	if tO != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cW:
	tP = 0
	bh = 156
	k = Fn4263(m, i)
	a = m.M
	if k == 0 {
		kT = 0
		gH = i
		gI = bh
		gJ = kT
		gK = kT
		gL = kT
		gM = R
		gN = tP
		goto J
	}
	kU = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[336])))
	Mz = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[288])))
	MA = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[337])))
	h = Fn4258(m, k, i, tQ, tQ, Mz, MA)
	a = m.M
	if h == 0 {
		fB = 0
		l = i
		n = b
		o = g
		p = bh
		q = fB
		r = k
		s = fB
		t = fB
		u = fB
		v = R
		w = tP
		x = fB
		goto b
	}
	if i == R {
		goto f4
	}
	tR = 0
	MB = m.G1
	MC = m.Env.PyDict_SetItemString(m, h, MB+95045, R)
	a = m.M
	if !(tR <= MC) {
		iD = 0
		l = i
		n = b
		o = g
		p = bh
		q = iD
		r = k
		s = iD
		t = iD
		u = iD
		v = R
		w = tR
		x = h
		goto b
	}
f4:
	tS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tS {
		goto cX
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tT
	if tT != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cX:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		eP = bh
		eQ = 0
		goto A
	}
	tU = 0
	tV = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[338])))
	ME = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[339])))
	MF = m.Env.PyDict_SetItem(m, av, MD, ME)
	a = m.M
	if MF < tU {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tU
		al = h
		goto i
	}
	tW = 0
	tX = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[340])))
	MH = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[331])))
	MI = m.Env.PyDict_SetItem(m, av, MG, MH)
	a = m.M
	if MI < tW {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tW
		al = h
		goto i
	}
	tY = 0
	tZ = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[341])))
	MK = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[342])))
	ML = m.Env.PyDict_SetItem(m, av, MJ, MK)
	a = m.M
	if ML < tY {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = tY
		al = h
		goto i
	}
	MM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MN = m.G9
	MO = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[306])))
	if MM != MN {
		goto f5
	}
	MP = m.Env.PyDict_SetItem(m, h, t0, av)
	a = m.M
	t1 = MP
f6:
	t2 = 0
	if t1 < t2 {
		ag = i
		ah = bh
		ai = k
		aj = av
		ak = t2
		al = h
		goto i
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < t3 {
		goto cY
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = t4
	if t4 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cY:
	MR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	MS = m.G9
	MT = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[341])))
	if MR != MS {
		goto f7
	}
	MU = m.G5
	MV = m.Env.PyDict_SetItem(m, h, t5, MU)
	a = m.M
	t6 = MV
f8:
	t7 = 0
	if t7 <= t6 {
		goto f9
	}
	eP = 172
	eQ = t7
	goto A
f5:
	MQ = m.Env.PyObject_SetItem(m, h, t0, av)
	a = m.M
	t1 = MQ
	goto f6
f7:
	MW = m.G5
	MX = m.Env.PyObject_SetItem(m, h, t5, MW)
	a = m.M
	t6 = MX
	goto f8
f9:
	kV = 0
	fC = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[343])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[288])))
	M0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[214])))
	M1 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[344])))
	bX = Fn4264(m, fC+790448, kV, MY, kV, MZ, M0, M1)
	a = m.M
	if bX == 0 {
		lD = i
		lE = 174
		lF = k
		lG = kV
		lH = h
		goto an
	}
	M2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	M3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	M4 = m.G9
	M5 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[345])))
	if M3 != M4 {
		goto ga
	}
	M6 = m.Env.PyDict_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M6
gb:
	if 0 <= t9 {
		goto gc
	}
	Dv = 174
	Dw = bX
	goto cv
ga:
	M7 = m.Env.PyObject_SetItem(m, h, t8, bX)
	a = m.M
	t9 = M7
	goto gb
gc:
	ua = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ua {
		goto cZ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ub
	if ub != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cZ:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		eP = 180
		eQ = 0
		goto A
	}
	uc = 0
	ud = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[346])))
	M9 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[347])))
	Na = m.Env.PyDict_SetItem(m, bi, M8, M9)
	a = m.M
	if Na < uc {
		jJ = uc
		goto T
	}
	ue = 0
	uf = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[348])))
	Nc = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[349])))
	Nd = m.Env.PyDict_SetItem(m, bi, Nb, Nc)
	a = m.M
	if Nd < ue {
		jJ = ue
		goto T
	}
	ug = 0
	uh = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[350])))
	Nf = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[351])))
	Ng = m.Env.PyDict_SetItem(m, bi, Ne, Nf)
	a = m.M
	if Ng < ug {
		jJ = ug
		goto T
	}
	iE = 0
	fD = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[352])))
	Ni = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[288])))
	Nj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[214])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[353])))
	bw = Fn4264(m, fD+790464, iE, Nh, iE, Ni, Nj, Nk)
	a = m.M
	if bw == iE {
		jJ = iE
		goto T
	}
	Nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = bi
	fE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE + 1
	if fE == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fE
	if fE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ar:
	Nm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Nn = m.G9
	No = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[354])))
	if Nm != Nn {
		goto gd
	}
	Np = m.Env.PyDict_SetItem(m, h, ui, bw)
	a = m.M
	uj = Np
ge:
	uk = 0
	if uk <= uj {
		goto gf
	}
	iF = 0
	l = i
	n = b
	o = g
	p = 180
	q = iF
	r = k
	s = iF
	t = iF
	u = iF
	v = uk
	w = bw
	x = h
	goto b
gd:
	Nq = m.Env.PyObject_SetItem(m, h, ui, bw)
	a = m.M
	uj = Nq
	goto ge
gf:
	ul = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ul {
		goto c0
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = um
	if um != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c0:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		eP = 190
		eQ = 0
		goto A
	}
	un = 0
	uo = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[355])))
	Ns = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[356])))
	Nt = m.Env.PyDict_SetItem(m, bj, Nr, Ns)
	a = m.M
	if Nt < un {
		jI = un
		goto U
	}
	up = 0
	uq = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[357])))
	Nv = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[358])))
	Nw = m.Env.PyDict_SetItem(m, bj, Nu, Nv)
	a = m.M
	if Nw < up {
		jI = up
		goto U
	}
	ur = 0
	us = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[350])))
	Ny = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[351])))
	Nz = m.Env.PyDict_SetItem(m, bj, Nx, Ny)
	a = m.M
	if Nz < ur {
		jI = ur
		goto U
	}
	iG = 0
	fF = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[359])))
	NB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[288])))
	NC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[214])))
	ND = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[360])))
	bk = Fn4264(m, fF+790480, iG, NA, iG, NB, NC, ND)
	a = m.M
	if bk == iG {
		jI = iG
		goto U
	}
	NE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	NF = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(bk)+64)) = kW
	ut = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < ut {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = ut + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = bj
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG + 1
	if fG == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
as:
	NG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	NH = m.G9
	NI = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[362])))
	if NG != NH {
		goto gh
	}
	NJ = m.Env.PyDict_SetItem(m, h, uu, bk)
	a = m.M
	uv = NJ
gi:
	if 0 <= uv {
		goto gj
	}
	fH = 0
	l = i
	n = b
	o = g
	p = 190
	q = fH
	r = k
	s = fH
	t = fH
	u = fH
	v = bk
	w = fH
	x = h
	goto b
gh:
	NK = m.Env.PyObject_SetItem(m, h, uu, bk)
	a = m.M
	uv = NK
	goto gi
gj:
	uw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < uw {
		goto c1
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ux
	if ux != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
c1:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		eP = 197
		eQ = 0
		goto A
	}
	uy = 0
	uz = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[363])))
	NM = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[252])))
	NN = m.Env.PyDict_SetItem(m, bl, NL, NM)
	a = m.M
	if NN < uy {
		jH = uy
		goto V
	}
	uA = 0
	uB = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[348])))
	NP = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[349])))
	NQ = m.Env.PyDict_SetItem(m, bl, NO, NP)
	a = m.M
	if NQ < uA {
		jH = uA
		goto V
	}
	uC = 0
	uD = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[350])))
	NS = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[364])))
	NT = m.Env.PyDict_SetItem(m, bl, NR, NS)
	a = m.M
	if NT < uC {
		jH = uC
		goto V
	}
	iH = 0
	fI = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[365])))
	NV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[288])))
	NW = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[214])))
	NX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[366])))
	bx = Fn4264(m, fI+790496, iH, NU, iH, NV, NW, NX)
	a = m.M
	if bx == iH {
		jH = iH
		goto V
	}
	NY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = bl
	fJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ + 1
	if fJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
at:
	NZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N0 = m.G9
	N1 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[367])))
	if NZ != N0 {
		goto gk
	}
	N2 = m.Env.PyDict_SetItem(m, h, uE, bx)
	a = m.M
	uF = N2
gl:
	uG = 0
	if uG <= uF {
		goto gm
	}
	iI = 0
	l = i
	n = b
	o = g
	p = 197
	q = iI
	r = k
	s = iI
	t = iI
	u = iI
	v = uG
	w = bx
	x = h
	goto b
gk:
	N3 = m.Env.PyObject_SetItem(m, h, uE, bx)
	a = m.M
	uF = N3
	goto gl
gm:
	uH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uH {
		goto c2
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uI
	if uI != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
c2:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		eP = 201
		eQ = 0
		goto A
	}
	uJ = 0
	uK = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[348])))
	N5 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[349])))
	N6 = m.Env.PyDict_SetItem(m, by, N4, N5)
	a = m.M
	if N6 < uJ {
		lI = uJ
		goto am
	}
	uL = 0
	uM = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[350])))
	N8 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[252])))
	N9 = m.Env.PyDict_SetItem(m, by, N7, N8)
	a = m.M
	if N9 < uL {
		lI = uL
		goto am
	}
	iJ = 0
	fK = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[368])))
	Ob = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[288])))
	Oc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[214])))
	Od = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[369])))
	bz = Fn4264(m, fK+790512, iJ, Oa, iJ, Ob, Oc, Od)
	a = m.M
	if bz == iJ {
		lI = iJ
		goto am
	}
	Oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = by
	fL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL + 1
	if fL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fL
	if fL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	Of = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Og = m.G9
	Oh = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[370])))
	if Of != Og {
		goto gn
	}
	Oi = m.Env.PyDict_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oi
gp:
	if 0 <= uO {
		goto gq
	}
	fM = 0
	l = i
	n = b
	o = g
	p = 201
	q = fM
	r = k
	s = fM
	t = fM
	u = fM
	v = bz
	w = fM
	x = h
	goto b
gn:
	Oj = m.Env.PyObject_SetItem(m, h, uN, bz)
	a = m.M
	uO = Oj
	goto gp
gq:
	uP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uP {
		goto c3
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uQ
	if uQ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c3:
	kX = 0
	Ok = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[336])))
	bA = Fn4259(m, k, Ol, i, h)
	a = m.M
	if bA == kX {
		lD = i
		lE = bh
		lF = k
		lG = kX
		lH = h
		goto an
	}
	Om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	On = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[237])))
	fN = Fn4257(m, Oo)
	a = m.M
	if fN == 0 {
		ag = i
		ah = 155
		ai = k
		aj = bA
		ak = kX
		al = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	es = Fn4260(m, fN, b+52, -2147483647)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < uR {
		goto c4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = uS
	if uS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c4:
	if es == 0 {
		Dv = 155
		Dw = bA
		goto cv
	}
	uT = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[214])))
	Oq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[336])))
	Or = m.Env.PyDict_SetItem(m, Op, Oq, es)
	a = m.M
	if !(0 <= Or) {
		iK = 0
		l = i
		n = b
		o = g
		p = bh
		q = iK
		r = k
		s = iK
		t = iK
		u = iK
		v = bA
		w = es
		x = h
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uU {
		goto c5
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uV
	if uV != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
c5:
	uW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uW {
		goto c6
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = uX
	if uX != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c6:
	uY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < uY {
		goto c7
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = uZ
	if uZ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c7:
	u0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u0 {
		goto c8
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = u1
	if u1 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	u2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u2 {
		goto c9
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u3
	if u3 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c9:
	Os = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[257])))
	cI = Fn4257(m, Ot)
	a = m.M
	if cI == 0 {
		c = b
		d = 1
		e = 206
		goto a
	}
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[331])))
	et = Fn4257(m, Ov)
	a = m.M
	if et == 0 {
		u4 = 0
		Dr = 206
		Ds = u4
		Dt = u4
		Du = cI
		goto cw
	}
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = et
	u5 = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ow
	cJ = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[372])))
	if cJ == kY {
		ve = et
		vf = cI
		goto gr
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u6 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = u6 + 1
gs:
	eu = m.Env.PyObject_Vectorcall(m, cI, b+52, int32(-2147483647), cJ)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < u7 {
		goto da
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = u8
	if u8 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
da:
	u9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u9 {
		goto db
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = va
	if va != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
db:
	vb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < vb {
		goto dc
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = vc
	if vc != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dc:
	if eu != 0 {
		goto gt
	}
	vd = 0
	ve = vd
	vf = vd
gr:
	lz = 206
	lA = ve
	lB = kY
	lC = vf
	goto ao
gt:
	iL = 0
	vg = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[214])))
	Oy = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[371])))
	Oz = m.Env.PyDict_SetItem(m, Ox, Oy, eu)
	a = m.M
	if !(iL <= Oz) {
		V = eu
		W = 206
		X = iL
		Y = 0
		goto f
	}
	vh = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vh {
		goto dd
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vi
	if vi != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dd:
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[254])))
	cK = Fn4257(m, OB)
	a = m.M
	if cK == 0 {
		c = b
		d = 1
		e = 210
		goto a
	}
	vj = 210
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[371])))
	ev = Fn4257(m, OD)
	a = m.M
	if ev == 0 {
		iM = 0
		eU = cK
		eV = vj
		eW = iL
		eX = iM
		eY = iM
		eZ = iM
		e0 = iM
		goto C
	}
	ew = Fn4261(m, cK, ev)
	a = m.M
	if ew == 0 {
		iN = 0
		hg = cK
		hh = vj
		hi = iL
		hj = iN
		hk = iN
		hl = iN
		hm = iN
		hn = ev
		goto N
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vk {
		goto de
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vl
	if vl != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
de:
	vm = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < vm {
		goto df
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vn
	if vn != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		O = 210
		P = ew
		Q = 0
		goto e
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < vo {
		goto dg
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = vp
	if vp != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
dg:
	vq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vq {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = vq + 1
gu:
	y = Fn4262(m, S)
	a = m.M
	if y == 0 {
		Dr = 210
		Ds = 0
		Dt = S
		Du = S
		goto cw
	}
	vr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vr {
		goto dh
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vs
	if vs != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dh:
	vt = 0
	N = Fn4263(m, y)
	a = m.M
	if N == 0 {
		vu = 0
		Dx = y
		Dy = 210
		Dz = vu
		DA = vt
		DB = vu
		DC = S
		goto cu
	}
	kZ = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[373])))
	OE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[288])))
	OF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[374])))
	j = Fn4258(m, N, y, vv, vv, OE, OF)
	a = m.M
	if j == 0 {
		lD = y
		lE = 210
		lF = vt
		lG = N
		lH = S
		goto an
	}
	if y == S {
		goto gv
	}
	vw = 0
	OG = m.G1
	OH = m.Env.PyDict_SetItemString(m, j, OG+95045, S)
	a = m.M
	if OH < vw {
		c8 = vw
		c9 = S
		goto v
	}
gv:
	vx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vx {
		goto di
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vy
	if vy != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
di:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		Do = 210
		Dp = 0
		goto cx
	}
	vz = 0
	vA = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[375])))
	OJ = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[349])))
	OK = m.Env.PyDict_SetItem(m, T, OI, OJ)
	a = m.M
	if OK < vz {
		c8 = vz
		c9 = T
		goto v
	}
	vB = 0
	vC = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[376])))
	OM = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[349])))
	ON = m.Env.PyDict_SetItem(m, T, OL, OM)
	a = m.M
	if ON < vB {
		c8 = vB
		c9 = T
		goto v
	}
	vD = 0
	vE = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[346])))
	OP = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[377])))
	OQ = m.Env.PyDict_SetItem(m, T, OO, OP)
	a = m.M
	if OQ < vD {
		c8 = vD
		c9 = T
		goto v
	}
	vF = 0
	vG = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[341])))
	OS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[378])))
	OT = m.Env.PyDict_SetItem(m, T, OR, OS)
	a = m.M
	if OT < vF {
		c8 = vF
		c9 = T
		goto v
	}
	vH = 0
	vI = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[379])))
	OV = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[371])))
	OW = m.Env.PyDict_SetItem(m, T, OU, OV)
	a = m.M
	if OW < vH {
		c8 = vH
		c9 = T
		goto v
	}
	OX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	OY = m.G9
	OZ = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[306])))
	if OX != OY {
		goto gw
	}
	O0 = m.Env.PyDict_SetItem(m, j, vJ, T)
	a = m.M
	vK = O0
gx:
	vL = 0
	if vK < vL {
		c8 = vL
		c9 = T
		goto v
	}
	vM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < vM {
		goto dj
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = vN
	if vN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
dj:
	fO = 230
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		Dn = fO
		goto cy
	}
	vO = 0
	O2 = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[375])))
	O4 = m.G5
	O5 = m.Env.PyDict_SetItem(m, bm, O3, O4)
	a = m.M
	if O5 < vO {
		goto cA
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto cA
	}
	vP = 0
	vQ = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[380])))
	O7 = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[252])))
	O8 = m.Env.PyDict_SetItem(m, ae, O6, O7)
	a = m.M
	if O8 < vP {
		c7 = vP
		goto w
	}
	vR = 0
	vS = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[376])))
	Pa = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[349])))
	Pb = m.Env.PyDict_SetItem(m, ae, O9, Pa)
	a = m.M
	if Pb < vR {
		c7 = vR
		goto w
	}
	vT = 0
	vU = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[375])))
	Pd = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[381])))
	Pe = m.Env.PyDict_SetItem(m, ae, Pc, Pd)
	a = m.M
	if Pe < vT {
		c7 = vT
		goto w
	}
	vV = 0
	vW = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[341])))
	Pg = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[378])))
	Ph = m.Env.PyDict_SetItem(m, ae, Pf, Pg)
	a = m.M
	if Ph < vV {
		c7 = vV
		goto w
	}
	vX = 0
	vY = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[379])))
	Pj = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[371])))
	Pk = m.Env.PyDict_SetItem(m, ae, Pi, Pj)
	a = m.M
	if Pk < vX {
		c7 = vX
		goto w
	}
	vZ = 0
	v0 = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[350])))
	Pm = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[382])))
	Pn = m.Env.PyDict_SetItem(m, ae, Pl, Pm)
	a = m.M
	if Pn < vZ {
		c7 = vZ
		goto w
	}
	k0 = 0
	fP = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[383])))
	Pp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[288])))
	Pq = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[214])))
	Pr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[384])))
	bY = Fn4264(m, fP+790528, 1, Po, k0, Pp, Pq, Pr)
	a = m.M
	if bY == k0 {
		c7 = k0
		goto w
	}
	Ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = bm
	v1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v1 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = v1 + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ae
	v2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v2 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = v2 + 1
gz:
	v3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < v3 {
		goto dk
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = v4
	if v4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dk:
	v5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v5 {
		goto dl
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = v6
	if v6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dl:
	v7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v7
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	cL = Fn4260(m, Pu, b+52, -2147483647)
	a = m.M
	v8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < v8 {
		goto dm
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = v9
	if v9 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dm:
	if cL == 0 {
		C9 = fO
		Da = v7
		goto cC
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Pw = m.G9
	Px = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[386])))
	if Pv != Pw {
		goto gA
	}
	Py = m.Env.PyDict_SetItem(m, j, wa, cL)
	a = m.M
	wb = Py
gB:
	wc = 0
	if wc <= wb {
		goto gC
	}
	iO = 0
	l = y
	n = b
	o = g
	p = fO
	q = iO
	r = wc
	s = iO
	t = iO
	u = iO
	v = j
	w = N
	x = cL
	goto b
gw:
	O1 = m.Env.PyObject_SetItem(m, j, vJ, T)
	a = m.M
	vK = O1
	goto gx
gA:
	Pz = m.Env.PyObject_SetItem(m, j, wa, cL)
	a = m.M
	wb = Pz
	goto gB
gC:
	wd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < wd {
		goto dn
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = we
	if we != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dn:
	ex = 272
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		Dn = ex
		goto cy
	}
	wf = 0
	wg = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[387])))
	PB = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[252])))
	PC = m.Env.PyDict_SetItem(m, aw, PA, PB)
	a = m.M
	if PC < wf {
		ag = y
		ah = ex
		ai = wf
		aj = j
		ak = N
		al = aw
		goto i
	}
	wh = 0
	wi = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[375])))
	PE = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[349])))
	PF = m.Env.PyDict_SetItem(m, aw, PD, PE)
	a = m.M
	if PF < wh {
		ag = y
		ah = ex
		ai = wh
		aj = j
		ak = N
		al = aw
		goto i
	}
	wj = 0
	wk = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[350])))
	PH = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[382])))
	PI = m.Env.PyDict_SetItem(m, aw, PG, PH)
	a = m.M
	if PI < wj {
		ag = y
		ah = ex
		ai = wj
		aj = j
		ak = N
		al = aw
		goto i
	}
	iP = 0
	fQ = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[388])))
	PK = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[288])))
	PL = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[214])))
	PM = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[389])))
	bB = Fn4264(m, fQ+790544, iP, PJ, iP, PK, PL, PM)
	a = m.M
	if bB == iP {
		ag = y
		ah = ex
		ai = iP
		aj = j
		ak = N
		al = aw
		goto i
	}
	PN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = aw
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR + 1
	if fR == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fR
	if fR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	PO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	PP = m.G9
	PQ = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[390])))
	if PO != PP {
		goto gD
	}
	PR = m.Env.PyDict_SetItem(m, j, wl, bB)
	a = m.M
	wm = PR
gE:
	wn = 0
	if wn <= wm {
		goto gF
	}
	wz = ex
	wA = bB
	wB = wn
	wC = 0
gG:
	k2 = 0
	l = y
	n = b
	o = g
	p = wz
	q = wA
	r = wB
	s = k2
	t = k2
	u = wC
	v = j
	w = N
	x = k2
	goto b
gD:
	PS = m.Env.PyObject_SetItem(m, j, wl, bB)
	a = m.M
	wm = PS
	goto gE
gH:
	wD = 0
	wE = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[214])))
	P1 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[373])))
	P2 = m.Env.PyDict_SetItem(m, P0, P1, ez)
	a = m.M
	if wD <= P2 {
		goto gI
	}
	k3 = 0
	l = y
	n = b
	o = g
	p = 210
	q = aR
	r = wD
	s = k3
	t = k3
	u = k3
	v = j
	w = N
	x = ez
	goto b
gF:
	wo = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < wo {
		goto do
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = wp
	if wp != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
do:
	wq = 0
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[373])))
	aR = Fn4259(m, N, PU, y, j)
	a = m.M
	if aR == 0 {
		C9 = 210
		Da = wq
		goto cC
	}
	PV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iQ = 209
	PW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[237])))
	ey = Fn4257(m, PX)
	a = m.M
	if ey == 0 {
		Dc = iQ
		Dd = aR
		De = 0
		Df = wq
		goto cB
	}
	PY = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PY
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k1
	PZ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[308])))
	if cM == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = ey
		gM = j
		gN = N
		goto J
	}
	wr = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < wr {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = wr + 1
gJ:
	fS = m.Env.PyObject_Vectorcall(m, ey, b+52, int32(-2147483648), cM)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ws {
		goto dp
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = wt
	if wt != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dp:
	wu = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < wu {
		goto dq
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = wv
	if wv != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dq:
	if fS == 0 {
		gH = y
		gI = iQ
		gJ = aR
		gK = k1
		gL = 0
		gM = j
		gN = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	ww = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ww
	ez = Fn4260(m, fS, b+52, -2147483647)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < wx {
		goto dr
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = wy
	if wy != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dr:
	if ez != 0 {
		goto gH
	}
	wz = iQ
	wA = aR
	wB = ww
	wC = 0
	goto gG
gI:
	wF = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < wF {
		goto ds
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = wG
	if wG != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ds:
	wH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < wH {
		goto dt
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = wI
	if wI != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dt:
	wJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wJ {
		goto du
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wK
	if wK != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
du:
	wL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wL {
		goto dv
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wM
	if wM != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
dv:
	wN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < wN {
		goto dw
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wO
	if wO != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dw:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		c = b
		d = 1
		e = 291
		goto a
	}
	wP = 0
	k4 = 291
	wQ = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[391])))
	P4 = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[392])))
	P5 = m.Env.PyDict_SetItem(m, aS, P3, P4)
	a = m.M
	if P5 < wP {
		aD = aS
		aE = k4
		aF = wP
		goto k
	}
	wR = 0
	wS = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[350])))
	P7 = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[393])))
	P8 = m.Env.PyDict_SetItem(m, aS, P6, P7)
	a = m.M
	if P8 < wR {
		aD = aS
		aE = k4
		aF = wR
		goto k
	}
	iR = 0
	fT = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[394])))
	Qa = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[288])))
	Qb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[214])))
	Qc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[395])))
	bZ = Fn4264(m, fT+790560, iR, P9, iR, Qa, Qb, Qc)
	a = m.M
	if bZ == iR {
		c4 = aS
		c5 = k4
		c6 = iR
		goto x
	}
	Qd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aS
	fU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU + 1
	if fU == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fU
	if fU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	wT = 0
	wU = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[214])))
	Qf = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[394])))
	Qg = m.Env.PyDict_SetItem(m, Qe, Qf, bZ)
	a = m.M
	if !(wT <= Qg) {
		O = 291
		P = bZ
		Q = wT
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wV {
		goto dx
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wW
	if wW != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dx:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		c = b
		d = 1
		e = 308
		goto a
	}
	wX = 0
	wY = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[391])))
	Qi = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[392])))
	Qj = m.Env.PyDict_SetItem(m, bC, Qh, Qi)
	a = m.M
	if Qj < wX {
		lw = wX
		goto ap
	}
	wZ = 0
	w0 = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[350])))
	Ql = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[393])))
	Qm = m.Env.PyDict_SetItem(m, bC, Qk, Ql)
	a = m.M
	if Qm < wZ {
		lw = wZ
		goto ap
	}
	iS = 0
	fV = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[396])))
	Qo = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[288])))
	Qp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[214])))
	Qq = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[397])))
	b0 = Fn4264(m, fV+790576, iS, Qn, iS, Qo, Qp, Qq)
	a = m.M
	if b0 == iS {
		lw = iS
		goto ap
	}
	Qr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bC
	fW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW + 1
	if fW == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	w1 = 0
	w2 = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[214])))
	Qt = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[396])))
	Qu = m.Env.PyDict_SetItem(m, Qs, Qt, b0)
	a = m.M
	if !(w1 <= Qu) {
		V = b0
		W = 308
		X = w1
		Y = 0
		goto f
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < w3 {
		goto dy
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = w4
	if w4 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dy:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		c = b
		d = 1
		e = 326
		goto a
	}
	w5 = 0
	k5 = 326
	w6 = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[398])))
	Qw = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[393])))
	Qx = m.Env.PyDict_SetItem(m, aT, Qv, Qw)
	a = m.M
	if Qx < w5 {
		aD = aT
		aE = k5
		aF = w5
		goto k
	}
	w7 = 0
	w8 = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[350])))
	Qz = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[393])))
	QA = m.Env.PyDict_SetItem(m, aT, Qy, Qz)
	a = m.M
	if QA < w7 {
		aD = aT
		aE = k5
		aF = w7
		goto k
	}
	iT = 0
	fX = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[399])))
	QC = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[288])))
	QD = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[214])))
	QE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[400])))
	b1 = Fn4264(m, fX+790592, iT, QB, iT, QC, QD, QE)
	a = m.M
	if b1 == iT {
		am = aT
		an = k5
		ao = iT
		goto h
	}
	QF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = aT
	fY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY + 1
	if fY == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	w9 = 0
	xa = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[214])))
	QH = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[399])))
	QI = m.Env.PyDict_SetItem(m, QG, QH, b1)
	a = m.M
	if !(w9 <= QI) {
		O = 326
		P = b1
		Q = w9
		goto e
	}
	xb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < xb {
		goto dz
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = xc
	if xc != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dz:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[401])))
	eA = Fn4260(m, QK, b+52, -2147483648)
	a = m.M
	if eA == 0 {
		c = b
		d = 1
		e = 354
		goto a
	}
	xd = 0
	xe = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[214])))
	QM = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[402])))
	QN = m.Env.PyDict_SetItem(m, QL, QM, eA)
	a = m.M
	if !(xd <= QN) {
		O = 354
		P = eA
		Q = xd
		goto e
	}
	xf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < xf {
		goto dA
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = xg
	if xg != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dA:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		c = b
		d = 1
		e = 357
		goto a
	}
	xh = 0
	xi = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[391])))
	QP = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[403])))
	QQ = m.Env.PyDict_SetItem(m, bn, QO, QP)
	a = m.M
	if QQ < xh {
		jx = xh
		goto X
	}
	xj = 0
	xk = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[348])))
	QS = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[349])))
	QT = m.Env.PyDict_SetItem(m, bn, QR, QS)
	a = m.M
	if QT < xj {
		jx = xj
		goto X
	}
	xl = 0
	xm = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[350])))
	QV = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[252])))
	QW = m.Env.PyDict_SetItem(m, bn, QU, QV)
	a = m.M
	if QW < xl {
		jx = xl
		goto X
	}
	iU = 0
	fZ = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[404])))
	QY = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[288])))
	QZ = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[214])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[405])))
	b2 = Fn4264(m, fZ+790608, iU, QX, iU, QY, QZ, Q0)
	a = m.M
	if b2 == iU {
		jx = iU
		goto X
	}
	Q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = bn
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0 + 1
	if f0 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0
	if f0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	xn = 0
	xo = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[214])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[404])))
	Q4 = m.Env.PyDict_SetItem(m, Q2, Q3, b2)
	a = m.M
	if !(xn <= Q4) {
		V = b2
		W = 357
		X = xn
		Y = 0
		goto f
	}
	xp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xp {
		goto dB
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xq
	if xq != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dB:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		c = b
		d = 1
		e = 392
		goto a
	}
	xr = 0
	iV = 392
	xs = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[391])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[392])))
	Q7 = m.Env.PyDict_SetItem(m, ax, Q5, Q6)
	a = m.M
	if Q7 < xr {
		aD = ax
		aE = iV
		aF = xr
		goto k
	}
	xt = 0
	xu = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[348])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[349])))
	Ra = m.Env.PyDict_SetItem(m, ax, Q8, Q9)
	a = m.M
	if Ra < xt {
		aD = ax
		aE = iV
		aF = xt
		goto k
	}
	xv = 0
	xw = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[350])))
	Rc = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[252])))
	Rd = m.Env.PyDict_SetItem(m, ax, Rb, Rc)
	a = m.M
	if Rd < xv {
		aD = ax
		aE = iV
		aF = xv
		goto k
	}
	iW = 0
	f1 = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[406])))
	Rf = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[288])))
	Rg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[214])))
	Rh = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[407])))
	b3 = Fn4264(m, f1+790624, iW, Re, iW, Rf, Rg, Rh)
	a = m.M
	if b3 == iW {
		am = ax
		an = iV
		ao = iW
		goto h
	}
	Ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = ax
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
	if f2 == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2
	if f2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	xx = 0
	xy = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[214])))
	Rk = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[406])))
	Rl = m.Env.PyDict_SetItem(m, Rj, Rk, b3)
	a = m.M
	if !(xx <= Rl) {
		O = 392
		P = b3
		Q = xx
		goto e
	}
	xz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < xz {
		goto dC
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = xA
	if xA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dC:
	xB = 0
	iX = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[217])))
	xC = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[408])))
	Rn = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[288])))
	Ro = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[409])))
	f = Fn4258(m, xB, Rm, xC, xC, Rn, Ro)
	a = m.M
	if f == 0 {
		c = b
		d = 1
		e = 414
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		O = 414
		P = f
		Q = xB
		goto e
	}
	xD = 0
	b4 = 414
	xE = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[410])))
	Rq = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[411])))
	Rr = m.Env.PyDict_SetItem(m, D, Rp, Rq)
	a = m.M
	if Rr < xD {
		a0 = D
		a1 = b4
		a2 = xD
		goto l
	}
	xF = 0
	xG = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[412])))
	Rt = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[413])))
	Ru = m.Env.PyDict_SetItem(m, D, Rs, Rt)
	a = m.M
	if Ru < xF {
		a0 = D
		a1 = b4
		a2 = xF
		goto l
	}
	xH = 0
	xI = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[414])))
	Rw = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[415])))
	Rx = m.Env.PyDict_SetItem(m, D, Rv, Rw)
	a = m.M
	if Rx < xH {
		a0 = D
		a1 = b4
		a2 = xH
		goto l
	}
	xJ = 0
	xK = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[416])))
	Rz = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[417])))
	RA = m.Env.PyDict_SetItem(m, D, Ry, Rz)
	a = m.M
	if RA < xJ {
		a0 = D
		a1 = b4
		a2 = xJ
		goto l
	}
	xL = 0
	xM = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[418])))
	RC = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[419])))
	RD = m.Env.PyDict_SetItem(m, D, RB, RC)
	a = m.M
	if RD < xL {
		a0 = D
		a1 = b4
		a2 = xL
		goto l
	}
	xN = 0
	xO = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[420])))
	RF = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[421])))
	RG = m.Env.PyDict_SetItem(m, D, RE, RF)
	a = m.M
	if RG < xN {
		a0 = D
		a1 = b4
		a2 = xN
		goto l
	}
	xP = 0
	xQ = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[422])))
	RI = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[423])))
	RJ = m.Env.PyDict_SetItem(m, D, RH, RI)
	a = m.M
	if RJ < xP {
		a0 = D
		a1 = b4
		a2 = xP
		goto l
	}
	RK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RL = m.G9
	RM = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[306])))
	if RK != RL {
		goto gK
	}
	RN = m.Env.PyDict_SetItem(m, f, xR, D)
	a = m.M
	xS = RN
gL:
	xT = 0
	if xS < xT {
		gR = D
		gS = b4
		gT = xT
		gU = f
		goto I
	}
	xU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < xU {
		goto dD
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = xV
	if xV != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dD:
	k6 = 421
	RP = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[238])))
	eB = Fn4257(m, RQ)
	a = m.M
	if eB == 0 {
		jv = k6
		goto Y
	}
	RR = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RR
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k7
	RS = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[424])))
	if cN != 0 {
		goto gM
	}
	eM = k6
	eN = eB
	eO = k7
	goto B
gK:
	RO = m.Env.PyObject_SetItem(m, f, xR, D)
	a = m.M
	xS = RO
	goto gL
gM:
	xW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xW {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = xW + 1
gN:
	cO = m.Env.PyObject_Vectorcall(m, eB, b+52, int32(-2147483648), cN)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xX {
		goto dE
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xY
	if xY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dE:
	xZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < xZ {
		goto dF
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = x0
	if x0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dF:
	if cO == 0 {
		lu = k6
		lv = k7
		goto aq
	}
	RT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	RU = m.G9
	RV = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[410])))
	if RT != RU {
		goto gO
	}
	RW = m.Env.PyDict_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RW
gP:
	x3 = 0
	if x3 <= x2 {
		goto gQ
	}
	br = cO
	bs = 421
	bt = x3
m:
	C1 = br
	C2 = bs
	C3 = bt
	C4 = 0
	C5 = f
	goto fO
gO:
	RX = m.Env.PyObject_SetItem(m, f, x1, cO)
	a = m.M
	x2 = RX
	goto gP
gQ:
	x4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < x4 {
		goto dG
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = x5
	if x5 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dG:
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[238])))
	eC = Fn4257(m, RZ)
	a = m.M
	if eC == 0 {
		O = 422
		P = f
		Q = 0
		goto e
	}
	R0 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R0
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k8
	R1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[424])))
	if cP == k8 {
		yb = eC
		goto gR
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = x6 + 1
gS:
	cQ = m.Env.PyObject_Vectorcall(m, eC, b+52, int32(-2147483648), cP)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < x7 {
		goto dH
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = x8
	if x8 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dH:
	x9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < x9 {
		goto dI
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ya
	if ya != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dI:
	if cQ != 0 {
		goto gT
	}
	yb = 0
gR:
	CY = 422
	CZ = k8
	C0 = yb
gU:
	ju = 0
	fc = b
	fd = g
	fe = CY
	ff = ju
	fg = ju
	fh = ju
	fi = ju
	fj = f
	fk = CZ
	fl = C0
	goto Q
gT:
	R2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R3 = m.G9
	R4 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[412])))
	if R2 != R3 {
		goto gV
	}
	R5 = m.Env.PyDict_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R5
gW:
	ye = 0
	if ye <= yd {
		goto gX
	}
	br = cQ
	bs = 422
	bt = ye
	goto m
gV:
	R6 = m.Env.PyObject_SetItem(m, f, yc, cQ)
	a = m.M
	yd = R6
	goto gW
gX:
	yf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yf {
		goto dJ
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yg
	if yg != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dJ:
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[238])))
	eD = Fn4257(m, R8)
	a = m.M
	if eD == 0 {
		O = 423
		P = f
		Q = 0
		goto e
	}
	R9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R9
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k9
	Sa = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[424])))
	if cR == k9 {
		ym = eD
		goto gY
	}
	yh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yh {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = yh + 1
gZ:
	cS = m.Env.PyObject_Vectorcall(m, eD, b+52, int32(-2147483648), cR)
	a = m.M
	yi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yi {
		goto dK
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yj
	if yj != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dK:
	yk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < yk {
		goto dL
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = yl
	if yl != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dL:
	if cS != 0 {
		goto g0
	}
	ym = 0
gY:
	lz = 423
	lA = ym
	lB = f
	lC = k9
	goto ao
g0:
	Sb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sc = m.G9
	Sd = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[414])))
	if Sb != Sc {
		goto g1
	}
	Se = m.Env.PyDict_SetItem(m, f, yn, cS)
	a = m.M
	yo = Se
g2:
	yp = 0
	if yp <= yo {
		goto g3
	}
	br = cS
	bs = 423
	bt = yp
	goto m
g1:
	Sf = m.Env.PyObject_SetItem(m, f, yn, cS)
	a = m.M
	yo = Sf
	goto g2
g3:
	yq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < yq {
		goto dM
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = yr
	if yr != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dM:
	la = 424
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[238])))
	eE = Fn4257(m, Sh)
	a = m.M
	if eE == 0 {
		jv = la
		goto Y
	}
	Si = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Si
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	Sj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[424])))
	if cT == 0 {
		eM = la
		eN = eE
		eO = lb
		goto B
	}
	ys = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ys {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ys + 1
g4:
	cU = m.Env.PyObject_Vectorcall(m, eE, b+52, int32(-2147483648), cT)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < yt {
		goto dN
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = yu
	if yu != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dN:
	yv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < yv {
		goto dO
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = yw
	if yw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dO:
	if cU == 0 {
		lu = la
		lv = lb
		goto aq
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Sl = m.G9
	Sm = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[416])))
	if Sk != Sl {
		goto g5
	}
	Sn = m.Env.PyDict_SetItem(m, f, yx, cU)
	a = m.M
	yy = Sn
g6:
	yz = 0
	if yz <= yy {
		goto g7
	}
	br = cU
	bs = 424
	bt = yz
	goto m
g5:
	So = m.Env.PyObject_SetItem(m, f, yx, cU)
	a = m.M
	yy = So
	goto g6
g7:
	yA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yA {
		goto dP
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yB
	if yB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dP:
	Sp = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[238])))
	eF = Fn4257(m, Sq)
	a = m.M
	if eF == 0 {
		O = 425
		P = f
		Q = 0
		goto e
	}
	Sr = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sr
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	Ss = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[424])))
	if cV == lc {
		yH = eF
		goto g8
	}
	yC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yC {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = yC + 1
g9:
	cW = m.Env.PyObject_Vectorcall(m, eF, b+52, int32(-2147483648), cV)
	a = m.M
	yD = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < yD {
		goto dQ
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = yE
	if yE != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dQ:
	yF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < yF {
		goto dR
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = yG
	if yG != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dR:
	if cW != 0 {
		goto ha
	}
	yH = 0
g8:
	CY = 425
	CZ = lc
	C0 = yH
	goto gU
ha:
	St = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Su = m.G9
	Sv = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[418])))
	if St != Su {
		goto hb
	}
	Sw = m.Env.PyDict_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sw
hc:
	yK = 0
	if yK <= yJ {
		goto hd
	}
	br = cW
	bs = 425
	bt = yK
	goto m
hb:
	Sx = m.Env.PyObject_SetItem(m, f, yI, cW)
	a = m.M
	yJ = Sx
	goto hc
hd:
	yL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yL {
		goto dS
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yM
	if yM != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dS:
	Sy = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[238])))
	eG = Fn4257(m, Sz)
	a = m.M
	if eG == 0 {
		O = 426
		P = f
		Q = 0
		goto e
	}
	SA = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SA
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	SB = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[424])))
	if cX == ld {
		yS = eG
		goto he
	}
	yN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yN {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = yN + 1
hf:
	cY = m.Env.PyObject_Vectorcall(m, eG, b+52, int32(-2147483648), cX)
	a = m.M
	yO = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < yO {
		goto dT
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = yP
	if yP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dT:
	yQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < yQ {
		goto dU
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = yR
	if yR != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dU:
	if cY != 0 {
		goto hg
	}
	yS = 0
he:
	lz = 426
	lA = yS
	lB = f
	lC = ld
	goto ao
hg:
	SC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SD = m.G9
	SE = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[420])))
	if SC != SD {
		goto hh
	}
	SF = m.Env.PyDict_SetItem(m, f, yT, cY)
	a = m.M
	yU = SF
hi:
	yV = 0
	if yV <= yU {
		goto hj
	}
	br = cY
	bs = 426
	bt = yV
	goto m
hh:
	SG = m.Env.PyObject_SetItem(m, f, yT, cY)
	a = m.M
	yU = SG
	goto hi
hj:
	yW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yW {
		goto dV
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yX
	if yX != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dV:
	le = 427
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[238])))
	eH = Fn4257(m, SI)
	a = m.M
	if eH == 0 {
		jv = le
		goto Y
	}
	SJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SJ
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	SK = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[424])))
	if cZ == 0 {
		eM = le
		eN = eH
		eO = lf
		goto B
	}
	yY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yY {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yY + 1
hk:
	c0 = m.Env.PyObject_Vectorcall(m, eH, b+52, int32(-2147483648), cZ)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yZ {
		goto dW
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y0
	if y0 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dW:
	y1 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < y1 {
		goto dX
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = y2
	if y2 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dX:
	if c0 == 0 {
		lu = le
		lv = lf
		goto aq
	}
	SL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	SM = m.G9
	SN = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[422])))
	if SL != SM {
		goto hl
	}
	SO = m.Env.PyDict_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SO
hm:
	y5 = 0
	if y5 <= y4 {
		goto hn
	}
	br = c0
	bs = 427
	bt = y5
	goto m
hl:
	SP = m.Env.PyObject_SetItem(m, f, y3, c0)
	a = m.M
	y4 = SP
	goto hm
hn:
	y6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < y6 {
		goto dY
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = y7
	if y7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dY:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		O = 429
		P = f
		Q = 0
		goto e
	}
	y8 = 0
	iY = 429
	y9 = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[425])))
	SR = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[392])))
	SS = m.Env.PyDict_SetItem(m, ay, SQ, SR)
	a = m.M
	if SS < y8 {
		a0 = ay
		a1 = iY
		a2 = y8
		goto l
	}
	za = 0
	zb = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[426])))
	SU = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[302])))
	SV = m.Env.PyDict_SetItem(m, ay, ST, SU)
	a = m.M
	if SV < za {
		a0 = ay
		a1 = iY
		a2 = za
		goto l
	}
	zc = 0
	zd = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[350])))
	SX = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[266])))
	SY = m.Env.PyDict_SetItem(m, ay, SW, SX)
	a = m.M
	if SY < zc {
		a0 = ay
		a1 = iY
		a2 = zc
		goto l
	}
	lg = 0
	f3 = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[427])))
	S0 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[288])))
	S1 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[214])))
	S2 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[428])))
	bD = Fn4264(m, f3+790640, 2, SZ, lg, S0, S1, S2)
	a = m.M
	if bD == lg {
		gR = ay
		gS = iY
		gT = lg
		gU = f
		goto I
	}
	S3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	S4 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(bD)+64)) = lh
	ze = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < ze {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = ze + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ay
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4 + 1
	if f4 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f4
	if f4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	c1 = Fn4265(m, bD)
	a = m.M
	if c1 == 0 {
		eM = 429
		eN = bD
		eO = 0
		goto B
	}
	zf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < zf {
		goto dZ
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = zg
	if zg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dZ:
	S5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S6 = m.G9
	S7 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[386])))
	if S5 != S6 {
		goto hp
	}
	S8 = m.Env.PyDict_SetItem(m, f, zh, c1)
	a = m.M
	zi = S8
hq:
	zj = 0
	if zj <= zi {
		goto hr
	}
	br = c1
	bs = 429
	bt = zj
	goto m
hp:
	S9 = m.Env.PyObject_SetItem(m, f, zh, c1)
	a = m.M
	zi = S9
	goto hq
hr:
	zk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zk {
		goto d0
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zl
	if zl != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
d0:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		O = 511
		P = f
		Q = 0
		goto e
	}
	zm = 0
	zn = 511
	zo = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[350])))
	Tb = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[364])))
	Tc = m.Env.PyDict_SetItem(m, bE, Ta, Tb)
	a = m.M
	if Tc < zm {
		a0 = bE
		a1 = zn
		a2 = zm
		goto l
	}
	iZ = 0
	f5 = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[430])))
	Te = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[288])))
	Tf = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[214])))
	Tg = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[431])))
	bF = Fn4264(m, f5+790656, iZ, Td, iZ, Te, Tf, Tg)
	a = m.M
	if bF == iZ {
		gR = bE
		gS = zn
		gT = iZ
		gU = f
		goto I
	}
	Th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6 + 1
	if f6 == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	Ti = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Tj = m.G9
	Tk = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[432])))
	if Ti != Tj {
		goto hs
	}
	Tl = m.Env.PyDict_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tl
ht:
	zr = 0
	if zr <= zq {
		goto hu
	}
	eM = 511
	eN = bF
	eO = zr
	goto B
hs:
	Tm = m.Env.PyObject_SetItem(m, f, zp, bF)
	a = m.M
	zq = Tm
	goto ht
hu:
	zs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < zs {
		goto d1
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = zt
	if zt != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
d1:
	zu = 522
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		jv = zu
		goto Y
	}
	zv = 0
	zw = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[433])))
	To = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[293])))
	Tp = m.Env.PyDict_SetItem(m, bG, Tn, To)
	a = m.M
	if Tp < zv {
		lt = zv
		goto aD
	}
	zx = 0
	zy = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[350])))
	Tr = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[364])))
	Ts = m.Env.PyDict_SetItem(m, bG, Tq, Tr)
	a = m.M
	if Ts < zx {
		lt = zx
		goto aD
	}
	i0 = 0
	f7 = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[434])))
	Tu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[288])))
	Tv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[214])))
	Tw = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[435])))
	bH = Fn4264(m, f7+790672, i0, Tt, i0, Tu, Tv, Tw)
	a = m.M
	if bH == i0 {
		lt = i0
		goto aD
	}
	Tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8 + 1
	if f8 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f8
	if f8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	Ty = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Tz = m.G9
	TA = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[436])))
	if Ty != Tz {
		goto hv
	}
	TB = m.Env.PyDict_SetItem(m, f, zz, bH)
	a = m.M
	zA = TB
hw:
	zB = 0
	if zB <= zA {
		goto hx
	}
	br = bH
	bs = 522
	bt = zB
	goto m
aD:
	jA = zu
	jB = bG
	jC = 0
	jD = f
	jE = lt
	goto W
hv:
	TC = m.Env.PyObject_SetItem(m, f, zz, bH)
	a = m.M
	zA = TC
	goto hw
hx:
	zC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zC {
		goto d2
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zD
	if zD != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
d2:
	zE = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[217])))
	TE = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[408])))
	TF = m.G8
	aU = Fn4259(m, TF, TE, TD, f)
	a = m.M
	if aU == 0 {
		O = 414
		P = f
		Q = 0
		goto e
	}
	TG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i1 = 413
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[237])))
	eI = Fn4257(m, TI)
	a = m.M
	if eI == 0 {
		br = aU
		bs = i1
		bt = 0
		goto m
	}
	TJ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TJ
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	TK = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[308])))
	if c2 == i2 {
		gW = aU
		gX = i1
		gY = eI
		gZ = i2
		g0 = f
		goto G
	}
	zF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zF {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = zF + 1
hy:
	f9 = m.Env.PyObject_Vectorcall(m, eI, b+52, int32(-2147483648), c2)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zG {
		goto d3
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zH
	if zH != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d3:
	zI = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < zI {
		goto d4
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = zJ
	if zJ != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d4:
	if f9 == 0 {
		gW = aU
		gX = i1
		gY = 0
		gZ = i2
		g0 = f
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	eJ = Fn4260(m, f9, b+52, -2147483647)
	a = m.M
	zL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < zL {
		goto d5
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = zM
	if zM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
d5:
	if eJ == 0 {
		gR = aU
		gS = i1
		gT = zK
		gU = f
		goto I
	}
	zN = 0
	zO = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[214])))
	TM = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[408])))
	TN = m.Env.PyDict_SetItem(m, TL, TM, eJ)
	a = m.M
	if !(zN <= TN) {
		zP = 0
		eU = aU
		eV = 414
		eW = eJ
		eX = zP
		eY = zN
		eZ = zP
		e0 = f
		goto C
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zQ {
		goto d6
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zR
	if zR != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d6:
	zS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < zS {
		goto d7
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = zT
	if zT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
d7:
	zU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d8:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		c = b
		d = 1
		e = 528
		goto a
	}
	zW = 0
	zX = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[425])))
	TP = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[392])))
	TQ = m.Env.PyDict_SetItem(m, aV, TO, TP)
	a = m.M
	if TQ < zW {
		gF = zW
		goto K
	}
	zY = 0
	zZ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[375])))
	TS = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[437])))
	TT = m.Env.PyDict_SetItem(m, aV, TR, TS)
	a = m.M
	if TT < zY {
		gF = zY
		goto K
	}
	z0 = 0
	z1 = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[438])))
	TV = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[302])))
	TW = m.Env.PyDict_SetItem(m, aV, TU, TV)
	a = m.M
	if TW < z0 {
		gF = z0
		goto K
	}
	z2 = 0
	z3 = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[350])))
	TY = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[439])))
	TZ = m.Env.PyDict_SetItem(m, aV, TX, TY)
	a = m.M
	if TZ < z2 {
		gF = z2
		goto K
	}
	i3 = 0
	ga = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[440])))
	T2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[288])))
	T3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[214])))
	T4 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[441])))
	b5 = Fn4264(m, ga+790688, i3, T1, i3, T2, T3, T4)
	a = m.M
	if b5 == i3 {
		gF = i3
		goto K
	}
	T5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = aV
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb + 1
	if gb == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	z4 = 0
	z5 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[214])))
	T7 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[440])))
	T8 = m.Env.PyDict_SetItem(m, T6, T7, b5)
	a = m.M
	if z4 <= T8 {
		goto hz
	}
	V = b5
	W = 528
	X = z4
	Y = 0
	goto f
K:
	jt = 0
	a3 = b
	a4 = g
	a5 = 528
	a6 = jt
	a7 = jt
	a8 = jt
	a9 = jt
	ba = aV
	bb = gF
	goto p
hz:
	z6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < z6 {
		goto d9
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = z7
	if z7 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
d9:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c = b
		d = 1
		e = 583
		goto a
	}
	z8 = 0
	gc = 583
	z9 = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[442])))
	Ua = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[377])))
	Ub = m.Env.PyDict_SetItem(m, ab, T9, Ua)
	a = m.M
	if Ub < z8 {
		aD = ab
		aE = gc
		aF = z8
		goto k
	}
	Aa = 0
	Ab = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[299])))
	Ud = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[290])))
	Ue = m.Env.PyDict_SetItem(m, ab, Uc, Ud)
	a = m.M
	if Ue < Aa {
		aD = ab
		aE = gc
		aF = Aa
		goto k
	}
	Ac = 0
	Ad = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[443])))
	Ug = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[444])))
	Uh = m.Env.PyDict_SetItem(m, ab, Uf, Ug)
	a = m.M
	if Uh < Ac {
		aD = ab
		aE = gc
		aF = Ac
		goto k
	}
	Ae = 0
	Af = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[350])))
	Uj = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[302])))
	Uk = m.Env.PyDict_SetItem(m, ab, Ui, Uj)
	a = m.M
	if Uk < Ae {
		aD = ab
		aE = gc
		aF = Ae
		goto k
	}
	i4 = 0
	gd = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[445])))
	Um = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[288])))
	Un = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[214])))
	Uo = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[446])))
	b6 = Fn4264(m, gd+790704, i4, Ul, i4, Um, Un, Uo)
	a = m.M
	if b6 == i4 {
		am = ab
		an = gc
		ao = i4
		goto h
	}
	Up = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = ab
	ge = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ge {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge + 1
	if ge == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aG:
	Ag = 0
	Ah = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[214])))
	Ur = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[445])))
	Us = m.Env.PyDict_SetItem(m, Uq, Ur, b6)
	a = m.M
	if !(Ag <= Us) {
		O = 583
		P = b6
		Q = Ag
		goto e
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ai {
		goto ea
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Aj
	if Aj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ea:
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		c = b
		d = 1
		e = 623
		goto a
	}
	Ak = 0
	Al = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[447])))
	Uu = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[377])))
	Uv = m.Env.PyDict_SetItem(m, bo, Ut, Uu)
	a = m.M
	if Uv < Ak {
		jr = Ak
		goto Z
	}
	Am = 0
	An = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[299])))
	Ux = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[318])))
	Uy = m.Env.PyDict_SetItem(m, bo, Uw, Ux)
	a = m.M
	if Uy < Am {
		jr = Am
		goto Z
	}
	Ao = 0
	Ap = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[350])))
	UA = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[448])))
	UB = m.Env.PyDict_SetItem(m, bo, Uz, UA)
	a = m.M
	if UB < Ao {
		jr = Ao
		goto Z
	}
	i5 = 0
	gf = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[449])))
	UD = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[288])))
	UE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[214])))
	UF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[450])))
	b7 = Fn4264(m, gf+790720, i5, UC, i5, UD, UE, UF)
	a = m.M
	if b7 == i5 {
		jr = i5
		goto Z
	}
	UG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bo
	gg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg + 1
	if gg == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gg
	if gg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aH:
	Aq = 0
	Ar = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[214])))
	UI = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[449])))
	UJ = m.Env.PyDict_SetItem(m, UH, UI, b7)
	a = m.M
	if Aq <= UJ {
		goto hA
	}
	V = b7
	W = 623
	X = Aq
	Y = 0
	goto f
Z:
	js = 0
	a3 = b
	a4 = g
	a5 = 623
	a6 = js
	a7 = js
	a8 = js
	a9 = js
	ba = bo
	bb = jr
	goto p
hA:
	As = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < As {
		goto eb
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = At
	if At != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eb:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		c = b
		d = 1
		e = 662
		goto a
	}
	Au = 0
	i6 = 662
	Av = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[447])))
	UL = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[377])))
	UM = m.Env.PyDict_SetItem(m, az, UK, UL)
	a = m.M
	if UM < Au {
		aD = az
		aE = i6
		aF = Au
		goto k
	}
	Aw = 0
	Ax = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[299])))
	UO = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[318])))
	UP = m.Env.PyDict_SetItem(m, az, UN, UO)
	a = m.M
	if UP < Aw {
		aD = az
		aE = i6
		aF = Aw
		goto k
	}
	Ay = 0
	Az = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[350])))
	UR = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[302])))
	US = m.Env.PyDict_SetItem(m, az, UQ, UR)
	a = m.M
	if US < Ay {
		bN = az
		bO = i6
		bP = Ay
		goto n
	}
	i7 = 0
	gh = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[451])))
	UU = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[288])))
	UV = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[214])))
	UW = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[452])))
	b8 = Fn4264(m, gh+790736, i7, UT, i7, UU, UV, UW)
	a = m.M
	if b8 == i7 {
		am = az
		an = i6
		ao = i7
		goto h
	}
	UX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = az
	gi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi + 1
	if gi == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gi
	if gi != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	AA = 0
	AB = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[214])))
	UZ = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[451])))
	U0 = m.Env.PyDict_SetItem(m, UY, UZ, b8)
	a = m.M
	if AA <= U0 {
		goto hB
	}
	O = 662
	P = b8
	Q = AA
	goto e
n:
	gE = 0
	hg = bN
	hh = bO
	hi = gE
	hj = gE
	hk = gE
	hl = gE
	hm = gE
	hn = bP
	goto N
hB:
	AC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < AC {
		goto ec
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = AD
	if AD != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ec:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		c = b
		d = 1
		e = 690
		goto a
	}
	AE = 0
	AF = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[447])))
	U2 = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[377])))
	U3 = m.Env.PyDict_SetItem(m, bp, U1, U2)
	a = m.M
	if U3 < AE {
		jp = AE
		goto aa
	}
	AG = 0
	AH = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[299])))
	U5 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[318])))
	U6 = m.Env.PyDict_SetItem(m, bp, U4, U5)
	a = m.M
	if U6 < AG {
		jp = AG
		goto aa
	}
	AI = 0
	AJ = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[350])))
	U8 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[302])))
	U9 = m.Env.PyDict_SetItem(m, bp, U7, U8)
	a = m.M
	if U9 < AI {
		jp = AI
		goto aa
	}
	i8 = 0
	gj = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[453])))
	Vb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[288])))
	Vc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[214])))
	Vd = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[454])))
	b9 = Fn4264(m, gj+790752, i8, Va, i8, Vb, Vc, Vd)
	a = m.M
	if b9 == i8 {
		jp = i8
		goto aa
	}
	Ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = bp
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk + 1
	if gk == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aJ:
	AK = 0
	AL = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[214])))
	Vg = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[453])))
	Vh = m.Env.PyDict_SetItem(m, Vf, Vg, b9)
	a = m.M
	if AK <= Vh {
		goto hC
	}
	aG = b9
	aH = 690
	aI = AK
	goto j
aa:
	jq = 0
	a3 = b
	a4 = g
	a5 = 690
	a6 = jq
	a7 = jq
	a8 = jq
	a9 = jq
	ba = bp
	bb = jp
	goto p
hC:
	AM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < AM {
		goto ed
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = AN
	if AN != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ed:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		c = b
		d = 1
		e = 718
		goto a
	}
	AO = 0
	i9 = 718
	AP = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[299])))
	Vj = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[318])))
	Vk = m.Env.PyDict_SetItem(m, aA, Vi, Vj)
	a = m.M
	if Vk < AO {
		bN = aA
		bO = i9
		bP = AO
		goto n
	}
	AQ = 0
	AR = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[455])))
	Vm = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[456])))
	Vn = m.Env.PyDict_SetItem(m, aA, Vl, Vm)
	a = m.M
	if Vn < AQ {
		bN = aA
		bO = i9
		bP = AQ
		goto n
	}
	AS = 0
	AT = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[350])))
	Vp = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[305])))
	Vq = m.Env.PyDict_SetItem(m, aA, Vo, Vp)
	a = m.M
	if Vq < AS {
		bN = aA
		bO = i9
		bP = AS
		goto n
	}
	ja = 0
	gl = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[457])))
	Vs = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[288])))
	Vt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[214])))
	Vu = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[458])))
	ca = Fn4264(m, gl+790768, ja, Vr, ja, Vs, Vt, Vu)
	a = m.M
	if ca == ja {
		am = aA
		an = i9
		ao = ja
		goto h
	}
	Vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = aA
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm + 1
	if gm == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	AU = 0
	AV = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[214])))
	Vx = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[457])))
	Vy = m.Env.PyDict_SetItem(m, Vw, Vx, ca)
	a = m.M
	if !(AU <= Vy) {
		O = 718
		P = ca
		Q = AU
		goto e
	}
	AW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < AW {
		goto ee
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = AX
	if AX != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ee:
	li = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[214])))
	VA = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[459])))
	VB = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[460])))
	VC = m.Env.PyDict_SetItem(m, Vz, VA, VB)
	a = m.M
	if !(0 <= VC) {
		c = b
		d = 1
		e = 738
		goto a
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		c = b
		d = 1
		e = 743
		goto a
	}
	AY = 0
	AZ = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[461])))
	VE = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[459])))
	VF = m.Env.PyDict_SetItem(m, bI, VD, VE)
	a = m.M
	if VF < AY {
		ls = AY
		goto aL
	}
	A0 = 0
	A1 = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[350])))
	VH = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[302])))
	VI = m.Env.PyDict_SetItem(m, bI, VG, VH)
	a = m.M
	if VI < A0 {
		ls = A0
		goto aL
	}
	jb = 0
	gn = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[462])))
	VK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[288])))
	VL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[214])))
	VM = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[463])))
	cb = Fn4264(m, gn+790784, jb, VJ, jb, VK, VL, VM)
	a = m.M
	if cb == jb {
		ls = jb
		goto aL
	}
	VN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = bI
	gp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp + 1
	if gp == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	A2 = 0
	A3 = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[214])))
	VP = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[462])))
	VQ = m.Env.PyDict_SetItem(m, VO, VP, cb)
	a = m.M
	if A2 <= VQ {
		goto hD
	}
	aG = cb
	aH = 743
	aI = A2
	goto j
aL:
	jo = 0
	a3 = b
	a4 = g
	a5 = 743
	a6 = jo
	a7 = jo
	a8 = jo
	a9 = jo
	ba = bI
	bb = ls
	goto p
hD:
	A4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < A4 {
		goto ef
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = A5
	if A5 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ef:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		c = b
		d = 1
		e = 762
		goto a
	}
	A6 = 0
	lj = 762
	A7 = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[461])))
	VS = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[459])))
	VT = m.Env.PyDict_SetItem(m, aW, VR, VS)
	a = m.M
	if VT < A6 {
		bN = aW
		bO = lj
		bP = A6
		goto n
	}
	A8 = 0
	A9 = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[350])))
	VV = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[252])))
	VW = m.Env.PyDict_SetItem(m, aW, VU, VV)
	a = m.M
	if VW < A8 {
		bN = aW
		bO = lj
		bP = A8
		goto n
	}
	jc = 0
	gq = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[464])))
	VY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[288])))
	VZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[214])))
	V0 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[465])))
	cc = Fn4264(m, gq+790800, jc, VX, jc, VY, VZ, V0)
	a = m.M
	if cc == jc {
		am = aW
		an = lj
		ao = jc
		goto h
	}
	V1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = aW
	gr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gr {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr + 1
	if gr == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	Ba = 0
	Bb = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[214])))
	V3 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[464])))
	V4 = m.Env.PyDict_SetItem(m, V2, V3, cc)
	a = m.M
	if !(Ba <= V4) {
		O = 762
		P = cc
		Q = Ba
		goto e
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Bc {
		goto eg
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Bd
	if Bd != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
eg:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		c = b
		d = 1
		e = 778
		goto a
	}
	Be = 0
	Bf = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[461])))
	V6 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[459])))
	V7 = m.Env.PyDict_SetItem(m, bJ, V5, V6)
	a = m.M
	if V7 < Be {
		lr = Be
		goto aO
	}
	Bg = 0
	Bh = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[350])))
	V9 = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[302])))
	Wa = m.Env.PyDict_SetItem(m, bJ, V8, V9)
	a = m.M
	if Wa < Bg {
		lr = Bg
		goto aO
	}
	jd = 0
	gs = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[466])))
	Wc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[288])))
	Wd = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[214])))
	We = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[467])))
	cd = Fn4264(m, gs+790816, jd, Wb, jd, Wc, Wd, We)
	a = m.M
	if cd == jd {
		lr = jd
		goto aO
	}
	Wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bJ
	gt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt + 1
	if gt == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aP:
	Bi = 0
	Bj = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[214])))
	Wh = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[466])))
	Wi = m.Env.PyDict_SetItem(m, Wg, Wh, cd)
	a = m.M
	if Bi <= Wi {
		goto hE
	}
	aG = cd
	aH = 778
	aI = Bi
	goto j
aO:
	jn = 0
	a3 = b
	a4 = g
	a5 = 778
	a6 = jn
	a7 = jn
	a8 = jn
	a9 = jn
	ba = bJ
	bb = lr
	goto p
hE:
	Bk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Bk {
		goto eh
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Bl
	if Bl != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eh:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		c = b
		d = 1
		e = 786
		goto a
	}
	Bm = 0
	gu = 786
	Wj = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[468])))
	Wl = m.G22
	Wm = m.Env.PyDict_SetItem(m, af, Wk, Wl)
	a = m.M
	if Wm < Bm {
		bN = af
		bO = gu
		bP = Bm
		goto n
	}
	lk = 0
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[469])))
	Wp = m.G22
	Wq = m.Env.PyDict_SetItem(m, af, Wo, Wp)
	a = m.M
	if Wq < lk {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		bN = af
		bO = gu
		bP = lk
		goto n
	}
	Bn = 0
	Bo = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[346])))
	Ws = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[252])))
	Wt = m.Env.PyDict_SetItem(m, aB, Wr, Ws)
	a = m.M
	if !(Bn <= Wt) {
		je = 0
		hg = af
		hh = gu
		hi = je
		hj = je
		hk = je
		hl = je
		hm = aB
		hn = Bn
		goto N
	}
	Bp = 0
	Bq = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[468])))
	Wv = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[302])))
	Ww = m.Env.PyDict_SetItem(m, aB, Wu, Wv)
	a = m.M
	if Ww < Bp {
		jl = Bp
		goto ab
	}
	Br = 0
	Bs = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[469])))
	Wy = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[302])))
	Wz = m.Env.PyDict_SetItem(m, aB, Wx, Wy)
	a = m.M
	if Wz < Br {
		jl = Br
		goto ab
	}
	Bt = 0
	Bu = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[350])))
	WB = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[252])))
	WC = m.Env.PyDict_SetItem(m, aB, WA, WB)
	a = m.M
	if WC < Bt {
		jl = Bt
		goto ab
	}
	jf = 0
	gv = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[470])))
	WE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[288])))
	WF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[214])))
	WG = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[471])))
	bK = Fn4264(m, gv+790832, jf, WD, jf, WE, WF, WG)
	a = m.M
	if bK == jf {
		jl = jf
		goto ab
	}
	WH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+68)) = af
	Bv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bv {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Bv + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aB
	Bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bw {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = Bw + 1
hG:
	Bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bx {
		goto ei
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = By
	if By != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ei:
	Bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Bz {
		goto ej
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = BA
	if BA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ej:
	ll = 0
	BB = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[214])))
	WJ = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[470])))
	WK = m.Env.PyDict_SetItem(m, WI, WJ, bK)
	a = m.M
	if ll <= WK {
		goto hH
	}
	hO = b
	hP = g
	hQ = 786
	hR = bK
	hS = 0
	hT = ll
	goto a4
ab:
	jm = 0
	lJ = af
	lK = gu
	lL = jm
	lM = jm
	lN = jm
	lO = jm
	lP = jl
	lQ = aB
	goto al
hH:
	BC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < BC {
		goto ek
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = BD
	if BD != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ek:
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[241])))
	U = Fn4257(m, WM)
	a = m.M
	if U == 0 {
		c = b
		d = 1
		e = 827
		goto a
	}
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[243])))
	aa = Fn4257(m, WO)
	a = m.M
	if aa == 0 {
		hO = b
		hP = g
		hQ = 828
		hR = U
		hS = 0
		hT = ll
		goto a4
	}
	WP = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[230])))
	ce = Fn4257(m, WQ)
	a = m.M
	if ce == 0 {
		BE = 0
		jA = 829
		jB = U
		jC = BE
		jD = aa
		jE = BE
		goto W
	}
	WR = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[472])))
	WS = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(WS)+72))
	if BG == 0 {
		goto hI
	}
	WT = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, ce, BF)
	a = m.M
	ac = WT
hJ:
	if ac != 0 {
		goto hK
	}
	lm = 0
	eU = ce
	eV = 829
	eW = U
	eX = lm
	eY = lm
	eZ = lm
	e0 = aa
	goto C
hI:
	WU = m.Env.PyObject_GetAttr(m, ce, BF)
	a = m.M
	ac = WU
	goto hJ
hK:
	BH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < BH {
		goto el
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = BI
	if BI != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
el:
	WV = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[230])))
	cf = Fn4257(m, WW)
	a = m.M
	if cf == 0 {
		gw = 0
		ho = b
		hp = g
		hq = 830
		hr = U
		hs = gw
		ht = gw
		hu = gw
		hv = ac
		hw = aa
		hx = gw
		hy = gw
		goto a3
	}
	WX = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[473])))
	WY = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(WY)+72))
	if BK == 0 {
		goto hL
	}
	WZ = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, cf, BJ)
	a = m.M
	aC = WZ
hM:
	if aC != 0 {
		goto hN
	}
	BL = 0
	gH = cf
	gI = 830
	gJ = U
	gK = BL
	gL = BL
	gM = ac
	gN = aa
	goto J
hL:
	W0 = m.Env.PyObject_GetAttr(m, cf, BJ)
	a = m.M
	aC = W0
	goto hM
hN:
	BM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < BM {
		goto em
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = BN
	if BN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
em:
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[230])))
	cg = Fn4257(m, W2)
	a = m.M
	if cg == 0 {
		jg = 0
		ho = b
		hp = g
		hq = 831
		hr = U
		hs = jg
		ht = jg
		hu = jg
		hv = ac
		hw = aa
		hx = jg
		hy = aC
		goto a3
	}
	W3 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[474])))
	W4 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(W4)+72))
	if BP == 0 {
		goto hO
	}
	W5 = m.T0[BP].(func(*base.Module, int32, int32) int32)(m, cg, BO)
	a = m.M
	aX = W5
hP:
	if aX != 0 {
		goto hQ
	}
	jh = 0
	l = cg
	n = b
	o = g
	p = 831
	q = U
	r = jh
	s = jh
	t = jh
	u = jh
	v = ac
	w = aa
	x = aC
	goto b
hO:
	W6 = m.Env.PyObject_GetAttr(m, cg, BO)
	a = m.M
	aX = W6
	goto hP
hQ:
	BQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < BQ {
		goto en
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = BR
	if BR != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
en:
	W7 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[230])))
	ch = Fn4257(m, W8)
	a = m.M
	if ch == 0 {
		ji = 0
		dn = b
		do = g
		dp = 832
		dq = U
		dr = aX
		ds = ji
		dt = ji
		du = ji
		dv = ac
		dw = aa
		dx = ji
		dy = aC
		goto P
	}
	W9 = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[475])))
	Xa = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(Xa)+72))
	if BT == 0 {
		goto hR
	}
	Xb = m.T0[BT].(func(*base.Module, int32, int32) int32)(m, ch, BS)
	a = m.M
	bq = Xb
hS:
	if bq != 0 {
		goto hT
	}
	BU = 0
	CU = ch
	CV = 832
	CW = BU
	CX = BU
hU:
	l = CU
	n = b
	o = g
	p = CV
	q = U
	r = aX
	s = 0
	t = CW
	u = CX
	v = ac
	w = aa
	x = aC
	goto b
hR:
	Xc = m.Env.PyObject_GetAttr(m, ch, BS)
	a = m.M
	bq = Xc
	goto hS
hT:
	BV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < BV {
		goto eo
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = BW
	if BW != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
eo:
	Xd = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[230])))
	ci = Fn4257(m, Xe)
	a = m.M
	if ci != 0 {
		goto hV
	}
	B1 = 833
	B2 = 0
hW:
	B3 = 0
	dn = b
	do = g
	dp = B1
	dq = U
	dr = aX
	ds = B2
	dt = B3
	du = bq
	dv = ac
	dw = aa
	dx = B3
	dy = aC
	goto P
hX:
	Xl = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[476])))
	Xm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(Xm)+72))
	if B5 == 0 {
		goto hY
	}
	Xn = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, cj, B4)
	a = m.M
	c3 = Xn
hZ:
	if c3 != 0 {
		goto h0
	}
	l = cj
	n = b
	o = g
	p = 834
	q = U
	r = aX
	s = bL
	t = 0
	u = bq
	v = ac
	w = aa
	x = aC
	goto b
hV:
	Xf = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(Xf)+uint32(_consts[477])))
	Xg = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(Xg)+72))
	if BY == 0 {
		goto h1
	}
	Xh = m.T0[BY].(func(*base.Module, int32, int32) int32)(m, ci, BX)
	a = m.M
	bL = Xh
h2:
	if bL != 0 {
		goto h3
	}
	CU = ci
	CV = 833
	CW = 0
	CX = bq
	goto hU
h1:
	Xi = m.Env.PyObject_GetAttr(m, ci, BX)
	a = m.M
	bL = Xi
	goto h2
h3:
	BZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < BZ {
		goto ep
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = B0
	if B0 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ep:
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[230])))
	cj = Fn4257(m, Xk)
	a = m.M
	if cj != 0 {
		goto hX
	}
	B1 = 834
	B2 = bL
	goto hW
hY:
	Xo = m.Env.PyObject_GetAttr(m, cj, B4)
	a = m.M
	c3 = Xo
	goto hZ
h0:
	B6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < B6 {
		goto eq
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = B7
	if B7 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	eK = m.Env.PyTuple_FromArray(m, b+48, int32(8))
	a = m.M
	if eK == 0 {
		dn = b
		do = g
		dp = 827
		dq = U
		dr = aX
		ds = bL
		dt = 0
		du = bq
		dv = ac
		dw = aa
		dx = c3
		dy = aC
		goto P
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < B8 {
		goto er
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = B9
	if B9 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
er:
	Ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ca {
		goto es
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Cb
	if Cb != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
es:
	Cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Cc {
		goto et
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Cd
	if Cd != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
et:
	Ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ce {
		goto eu
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Cf
	if Cf != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eu:
	Cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Cg {
		goto ev
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Ch
	if Ch != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ev:
	Ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ci {
		goto ew
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Cj
	if Cj != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ew:
	Ck = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ck {
		goto ex
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Cl
	if Cl != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ex:
	Cm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Cm {
		goto ey
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Cn
	if Cn != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ey:
	Co = 0
	Cp = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[214])))
	Xq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[478])))
	Xr = m.Env.PyDict_SetItem(m, Xp, Xq, eK)
	a = m.M
	if !(Co <= Xr) {
		aG = eK
		aH = 826
		aI = Co
		goto j
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Cq {
		goto ez
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Cr
	if Cr != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ez:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		c = b
		d = 1
		e = 838
		goto a
	}
	Cs = 0
	gx = 838
	Ct = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[479])))
	Xt = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[252])))
	Xu = m.Env.PyDict_SetItem(m, ad, Xs, Xt)
	a = m.M
	if Xu < Cs {
		c4 = ad
		c5 = gx
		c6 = Cs
		goto x
	}
	Cu = 0
	Cv = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[480])))
	Xw = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[481])))
	Xx = m.Env.PyDict_SetItem(m, ad, Xv, Xw)
	a = m.M
	if Xx < Cu {
		c4 = ad
		c5 = gx
		c6 = Cu
		goto x
	}
	Cw = 0
	Cx = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[482])))
	Xz = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[483])))
	XA = m.Env.PyDict_SetItem(m, ad, Xy, Xz)
	a = m.M
	if XA < Cw {
		c4 = ad
		c5 = gx
		c6 = Cw
		goto x
	}
	Cy = 0
	Cz = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[350])))
	XC = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[484])))
	XD = m.Env.PyDict_SetItem(m, ad, XB, XC)
	a = m.M
	if XD < Cy {
		c4 = ad
		c5 = gx
		c6 = Cy
		goto x
	}
	jj = 0
	gy = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[485])))
	XF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[288])))
	XG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[214])))
	XH = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[486])))
	bM = Fn4264(m, gy+790848, jj, XE, jj, XF, XG, XH)
	a = m.M
	if bM == jj {
		am = ad
		an = gx
		ao = jj
		goto h
	}
	XI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	XJ = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = ln
	CA = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < CA {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = CA + 1
h4:
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ad
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz + 1
	if gz == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	CB = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[214])))
	XL = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[485])))
	XM = m.Env.PyDict_SetItem(m, XK, XL, bM)
	a = m.M
	if !(0 <= XM) {
		bQ = b
		bR = g
		bS = 838
		bT = bM
		goto y
	}
	CC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < CC {
		goto eA
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = CD
	if CD != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eA:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		c = b
		d = 1
		e = 872
		goto a
	}
	lo = 872
	CE = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[488])))
	XO = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[245])))
	XP = m.Env.PyDict_SetItem(m, aY, XN, XO)
	a = m.M
	if XP < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	CF = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[350])))
	XR = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[456])))
	XS = m.Env.PyDict_SetItem(m, aY, XQ, XR)
	a = m.M
	if XS < 0 {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	gA = m.G1
	lp = 0
	XT = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[489])))
	XU = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[288])))
	XV = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[214])))
	XW = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[490])))
	ck = Fn4264(m, gA+790864, lp, XT, lp, XU, XV, XW)
	a = m.M
	if ck == lp {
		bQ = b
		bR = g
		bS = lo
		bT = aY
		goto y
	}
	XX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = aY
	gB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB + 1
	if gB == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	CG = 0
	CH = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[214])))
	XZ = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[489])))
	X0 = m.Env.PyDict_SetItem(m, XY, XZ, ck)
	a = m.M
	if !(CG <= X0) {
		aG = ck
		aH = 872
		aI = CG
		goto j
	}
	CI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < CI {
		goto eB
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = CJ
	if CJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eB:
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		c = b
		d = 1
		e = 894
		goto a
	}
	CK = 0
	lq = 894
	CL = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[491])))
	X2 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[252])))
	X3 = m.Env.PyDict_SetItem(m, aZ, X1, X2)
	a = m.M
	if X3 < CK {
		c4 = aZ
		c5 = lq
		c6 = CK
		goto x
	}
	CM = 0
	CN = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[350])))
	X5 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[252])))
	X6 = m.Env.PyDict_SetItem(m, aZ, X4, X5)
	a = m.M
	if X6 < CM {
		c4 = aZ
		c5 = lq
		c6 = CM
		goto x
	}
	jk = 0
	gC = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[492])))
	X8 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[288])))
	X9 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[214])))
	Ya = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[493])))
	cl = Fn4264(m, gC+790880, jk, X7, jk, X8, X9, Ya)
	a = m.M
	if cl == jk {
		am = aZ
		an = lq
		ao = jk
		goto h
	}
	Yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = aZ
	gD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD + 1
	if gD == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aS:
	CO = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[214])))
	Yd = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[492])))
	Ye = m.Env.PyDict_SetItem(m, Yc, Yd, cl)
	a = m.M
	if !(0 <= Ye) {
		bQ = b
		bR = g
		bS = 894
		bT = cl
		goto y
	}
	CP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < CP {
		goto eC
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = CQ
	if CQ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eC:
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		goto g
	}
	CR = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[214])))
	Yg = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[494])))
	Yh = m.Env.PyDict_SetItem(m, Yf, Yg, eL)
	a = m.M
	if !(0 <= Yh) {
		bQ = b
		bR = g
		bS = 1
		bT = eL
		goto y
	}
	CS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < CS {
		bU = b
		goto o
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = CT
	if CT != 0 {
		bU = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	bU = b
	goto o
eH:
	Yp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Yp != 0 {
		bU = c
		goto o
	}
	Yq = m.G1
	Yr = m.G3
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)))
	m.Env.PyErr_SetString(m, Ys, Yq+16771)
	a = m.M
	bU = c
	goto o
eJ:
	EJ = 0
	goto eK
}
func Fn6892(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6887(m, l0)
	return a
}
func Fn11319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, v, cG, ae, af, aG, ag, cH, cI, aH, cJ, aI, cK, aJ, ah int32
	var aK, cL, aL, cM, aM, ai, aN, cN, aO, cO, aP, aj, aQ, cP, aR, cQ int32
	var aS, ak, aT, cR, aU, cS, aV, al, aW, cT, aX, cU, aY, am, aZ, cV int32
	var a0, cW, a1, an, cX, F, cY, cZ, c0, G, a2, a3, ao, a4, c1, H int32
	var c2, a5, c3, c4, c5, a6, c6, c7, c8, a7, c9, da, db, n, dc, a8 int32
	var dd, a9, de, w, ap, h, c, aq, ar, as, at, au, f, ba, df, I int32
	var dg, dh, di, J, bb, bc, K, bd, be, L, bf, bg, N, bh, bi, O int32
	var bj, bk, P, bl, bm, Q, bn, bo, bp, bq, dj, av, dk, x, br, bs int32
	var dl, dm, dn, aw, k, do, bt, dp, bu, dq, dr, d, bv, bw, bx, ds int32
	var by, dt, bz, du, dv, g, dw, bA, dx, bB, dy, dz, e, bC, bD, ax int32
	var dA, bE, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, R, bF, bG int32
	var dM, dN, y, ay, bH, bI, dO, dP, az, aA, bJ, bK, bL, bM, o, z int32
	var bN, bO, dQ, dR, bP, S, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, l, aB, b1, aC, dS, dT, A, b2, dU, b3, dV, dW, B, b4, b5 int32
	var aD, b6, b7, b8, b9, dX, ca, cb, cc, cd, ce, cf, aE, aF, p, q int32
	var r, T, cg, ch, s, t, C, u, ci, cj, ck, cl, i, j, cm, D int32
	var U, cn, co, V, cp, cq, W, cr, cs, X, ct, cu, Y, cv, cw, Z int32
	var cx, cy, aa, cz, cA, ab, cB, cC, ac, cD, cE, E int32
	var ad, dY, dZ, d0, d1 int64
	_, _ = c0, di
	cF = m.G0
	b = cF - 160
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	v = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	dY = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 12146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122704
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, I+122245, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bp = m.G1
	Fn11121(m, bp+12087, 450, bp+2982)
	a = m.M
	E = 0
d:
	m.G0 = b + 160
	return E
B:
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab == 0 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ac == 0 {
		E = D
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		E = D
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		E = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto d
a:
	cm = m.G1
	Fn11121(m, cm+12087, j, cm+2982)
	a = m.M
	D = 0
	U = i
	goto B
D:
	i = l
	j = 473
	goto a
u:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if s == 0 {
		i = t
		j = u
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		i = t
		j = u
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		i = t
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	j = u
	goto a
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if q == 0 {
		i = p
		j = r
		goto a
	}
	s = 0
	t = p
	C = q
	u = r
	goto u
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		aC = aB
		goto W
	}
	b1 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	aC = b1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dT = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	if A == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		b3 = A
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b2 + 1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b3 = dU
Y:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[501])))
	B = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto F
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	if B == b8 {
		goto D
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	dX = m.G9
	ca = Fn11107(m, dX, b+68, -2147483647, b9)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto H
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if ca == 0 {
		goto Z
	}
	D = ca
	U = l
	goto B
aa:
	bq = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[502])))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[503])))
	dk = *(*int32)(unsafe.Add(a, uint32(av)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dj, av, dk)
	a = m.M
	if x == 0 {
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = br + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	k = x
ad:
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[504])))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bu == 0 {
		goto ae
	}
	dq = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, k, bt)
	a = m.M
	d = dq
af:
	bv = 466
	if d != 0 {
		goto ag
	}
	p = c
	q = 0
	r = bv
	goto b
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ah:
	df = m.G5
	if h != df {
		goto aa
	}
	l = c
	goto e
z:
	if l2 != 1 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	c1 = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	if H < 1073741824 {
		goto aj
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
I:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = m.G21
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < a6 {
		goto ak
	}
	c6 = m.G21
	*(*int32)(unsafe.Add(a, uint32(c6))) = a6 + 1
ak:
	c7 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c7
	c8 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a7 {
		goto al
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a7 + 1
al:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = m.G21
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if n < 1073741824 {
		goto am
	}
	dc = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
an:
	dd = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
J:
	w = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	ap = m.G5
	h = ap
	c = w
	aq = ap
	ar = ap
	as = w
	at = w
	au = w
	goto w
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
A:
	ag = 0
	cH = m.G1
	cI = Fn11252(m, l3, l1+l2<<2, b+64, ag, b+112, l2, ae, cH+12146, ag)
	a = m.M
	if cI < ag {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH != 0 {
		ah = aH
		goto ao
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto ap
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
ap:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	ah = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK != 0 {
		ai = aK
		goto aq
	}
	cL = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aL {
		goto ar
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL + 1
ar:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	ai = aM
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN != 0 {
		aj = aN
		goto as
	}
	cN = m.G21
	aO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aO {
		goto at
	}
	cO = m.G21
	*(*int32)(unsafe.Add(a, uint32(cO))) = aO + 1
at:
	aP = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	aj = aP
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aQ != 0 {
		ak = aQ
		goto au
	}
	cP = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aR {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aR + 1
av:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	ak = aS
au:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT != 0 {
		al = aT
		goto aw
	}
	cR = m.G21
	aU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aU {
		goto ax
	}
	cS = m.G21
	*(*int32)(unsafe.Add(a, uint32(cS))) = aU + 1
ax:
	aV = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	al = aV
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != 0 {
		am = aW
		goto ay
	}
	cT = m.G21
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aX {
		goto az
	}
	cU = m.G21
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX + 1
az:
	aY = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	am = aY
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ != 0 {
		an = aZ
		goto aA
	}
	cV = m.G21
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a0 {
		goto aB
	}
	cW = m.G21
	*(*int32)(unsafe.Add(a, uint32(cW))) = a0 + 1
aB:
	a1 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	an = a1
aA:
	if l2 != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cX != 0 {
		h = ak
		c = al
		aq = ah
		ar = ai
		as = aj
		at = am
		au = an
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 12146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 122704
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, F+122245, b+32)
	a = m.M
	goto f
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto A
aj:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if H == 1073741823 {
		goto I
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = H + 2
	goto I
aD:
	a9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if 1073741821 < n {
		goto J
	}
	de = m.G21
	*(*int32)(unsafe.Add(a, uint32(de))) = n + 3
	goto J
am:
	a8 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a8))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if n != 1073741823 {
		goto aD
	}
	goto an
ab:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto K
	}
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bs, dm)
	a = m.M
	if dn != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	i = c
	j = 466
	goto a
K:
	aw = Fn11124(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	if aw != 0 {
		k = aw
		goto ad
	}
	i = c
	j = 466
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ae:
	dr = m.Env.PyObject_GetAttr(m, k, bt)
	a = m.M
	d = dr
	goto af
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	ds = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[505])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bz == 0 {
		goto aF
	}
	du = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, f, by)
	a = m.M
	g = du
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if g != 0 {
		goto aH
	}
	s = 0
	t = c
	C = d
	u = 467
	goto u
aF:
	dv = m.Env.PyObject_GetAttr(m, f, by)
	a = m.M
	g = dv
	goto aG
aH:
	dw = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[506])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bB == 0 {
		goto aI
	}
	dy = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, bA)
	a = m.M
	e = dy
aJ:
	if e != 0 {
		goto aK
	}
	p = c
	q = d
	r = 467
	goto b
aI:
	dz = m.Env.PyObject_GetAttr(m, g, bA)
	a = m.M
	e = dz
	goto aJ
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G26
	if ax != dA {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[507])))
	y = Fn11253(m, b+156, dN)
	a = m.M
	if y != 0 {
		goto aO
	}
	p = c
	q = d
	r = 467
	goto b
aL:
	dB = m.G24
	if ax != dB {
		goto aP
	}
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	R = dE
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R != 0 {
		goto aN
	}
	s = e
	t = c
	C = d
	u = 467
	goto u
aP:
	dF = m.G25
	if ax == dF {
		dG = m.G25
		dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
		dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		R = dI
		goto O
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[508])))
	dL = m.Env.PyObject_Format(m, e, dK)
	a = m.M
	R = dL
	goto O
aO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = m.G27
	if dO == dP {
		goto aQ
	}
	o = 0
	z = d
	bN = b + 68
	bO = -2147483646
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dQ = m.G65
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	bP = 0
	S = Fn11107(m, z, bN, bO, bP)
	a = m.M
	if o == bP {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if S != 0 {
		goto aS
	}
	p = c
	q = 0
	r = bv
	goto b
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bK + 1
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	o = aA
	z = az
	bN = b + 64
	bO = 3
	goto aR
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		l = h
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = h
	goto e
y:
	p = l
	q = aE
	r = aF
	goto b
X:
	if 1073741823 < aC {
		goto D
	}
	cd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	ce = 0
	cf = 473
	if cd != 0 {
		aE = ce
		aF = cf
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = ce
	aF = cf
	goto y
Z:
	aE = 0
	aF = 472
	goto y
}
