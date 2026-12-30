//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p26"
	"unsafe"
)

func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q9 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[2])))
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
	rj = m.G23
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
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rl
	hx = 0
	rm = Fn4081(m, b1, hw, hv, hx)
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
	rn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[4])))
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
	rt = m.G23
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
	ru = Fn4081(m, b3, hO, hN, hP)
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
	rv = m.G9
	if aY == rv {
		goto aV
	}
	rw = m.G10
	if aY == rw {
		goto aV
	}
	rx = m.G5
	if aY != rx {
		goto dc
	}
aV:
	ry = m.G9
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
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[5])))
	A = Fn4060(m, rB)
	a = m.M
	if A == 0 {
		qE = eJ
		goto aX
	}
	rC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[6])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[7])))
	rF = m.Env.PyObject_VectorcallMethod(m, rE, c+16, int32(-2147483645), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = rF
	Fn4038(m, c4)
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
	rG = m.G14
	if h0 == rG {
		goto aY
	}
	rH = m.G5
	if eK == rH {
		goto aY
	}
	h1 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = h1 + 21140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rI
	rJ = m.G15
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_Format(m, rK, h1+20768, c)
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
	Fn4056(m, qT+56615, bS, qT+2134)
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
	rb = m.G18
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
	eD = Fn4080(m, eB)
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
	rp = m.G18
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, hH, rq)
	a = m.M
	if rr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	hI = Fn4080(m, eG)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[8])))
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
	rN = m.G23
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
	rP = Fn4081(m, b5, h6, h7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rP
	Fn4038(m, eN)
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
	Fn4110(m, id, c5, c5, c5)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[8])))
	ij = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(ij <= 1073741823) {
		eQ = b6
		c7 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ij + 1
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[8])))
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
	sc = m.G12
	sd = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[9])))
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
	sq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[10])))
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
	sw = m.G23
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
	i = Fn4081(m, cc, iQ, iR, iS)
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
	sx = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[0])))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[11])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[12])))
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
	tD = m.G9
	if b8 == tD {
		goto bg
	}
	tE = m.G10
	if b8 == tE {
		goto bg
	}
	tF = m.G5
	if b8 != tF {
		goto dN
	}
bg:
	tG = m.G9
	kH = base.B2i32(b8 == tG)
dO:
	if kH != 0 {
		goto bh
	}
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[0])))
	fm = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[13])))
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
	tN = m.G23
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
	tP = Fn4081(m, a8, dk, dj, kR)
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
	tQ = m.G9
	if a9 == tQ {
		goto bk
	}
	tR = m.G10
	if a9 == tR {
		goto bk
	}
	tS = m.G5
	if a9 != tS {
		goto dR
	}
bk:
	tT = m.G9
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
	tV = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[0])))
	fq = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[14])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[15])))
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
	t4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[0])))
	fv = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[14])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[16])))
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
	sj = m.G34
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
	sf = m.G12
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
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[14])))
	aA = Fn4060(m, s1)
	a = m.M
	if aA == 0 {
		c0 = df
		goto l
	}
	s2 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[17])))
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
	sQ = m.G54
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
	ss = m.G18
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_GivenExceptionMatches(m, iL, st)
	a = m.M
	if su == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	e0 = Fn4080(m, eZ)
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
	sz = m.G18
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, i3, sA)
	a = m.M
	if sB == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	i4 = Fn4080(m, e2)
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
	ja = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[18])))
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
	sL = m.G23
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
	C = Fn4081(m, ce, ji, jh, jj)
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
	sM = m.G9
	if C == sM {
		goto bv
	}
	sN = m.G10
	if C == sN {
		goto bv
	}
	sO = m.G5
	if C != sO {
		goto ep
	}
bv:
	sP = m.G9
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
	sS = Fn4078(m, a3, az)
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
	sY = m.G21
	e9 = base.B2i32(az == sY)
	goto bx
eb:
	ka = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[0])))
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[19])))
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
	tq = m.G9
	if w == tq {
		goto bA
	}
	tr = m.G10
	if w == tr {
		goto bA
	}
	ts = m.G5
	if w != ts {
		goto ey
	}
bA:
	tt = m.G9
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
	kj = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[8])))
	if g == kj {
		goto eA
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tv = m.G12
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
	kn = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[20])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[21])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[22])))
	Z = Fn4060(m, tc)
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
	fc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[23])))
	te = m.G5
	if fc == te {
		goto eL
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(jY)+84))
	tg = m.G14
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
	tk = m.G23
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
	ci = Fn4081(m, a7, di, dh, 0)
	a = m.M
	Fn4038(m, ch)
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
	Fn4110(m, ci, bC, bC, bC)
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
	tn = m.G18
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, kc, to)
	a = m.M
	if tp == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	kd = Fn4080(m, ff)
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
	tx = m.G34
	if kk == tx {
		yB = *(*float64)(unsafe.Add(a, uint32(g)+8))
		fg = base.F64_eq(yB, float64(0))
		goto bC
	}
	kl = 0
	ty = m.Env.PyObject_RichCompare(m, g, kj, int32(2))
	a = m.M
	km = Fn4197(m, ty)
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
	ul = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ul
	lF = b + 20
	dw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[25])))
	fE = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	um = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[26])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[27])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[28])))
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
	ux = m.G23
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
	l = Fn4081(m, cs, lZ, lY, fK)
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
	uF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = uF
	mg = b + 20
	dA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[25])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[26])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[27])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[28])))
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
	uT = m.G23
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
	uV = Fn4081(m, uU, dF, dG, f1)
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
	Fn4054(m, cz, b+60, b+56, b+52)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[30])))
	aE = Fn4060(m, uX)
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
	Fn4038(m, xa)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	Fn4038(m, aL)
	a = m.M
	Fn4038(m, aK)
	a = m.M
	Fn4038(m, ej)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	Fn4038(m, aM)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, xc)
	a = m.M
	o6 = m.G1
	Fn4056(m, o6+56615, aN, o6+2134)
	a = m.M
	Fn4057(m, cz, b+72, b+68, b+76)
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
	J = Fn4073(m, ek, cO, 0)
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
	xf = m.G9
	if J == xf {
		goto bT
	}
	xg = m.G10
	if J == xg {
		goto bT
	}
	xh = m.G5
	if J != xh {
		goto fm
	}
bT:
	xi = m.G9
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
	Fn4101(m, xk, xl, gK, xm)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gM
at:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4058(m, cz, xn, xo, xp)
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
	xz = m.G61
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
	xB = Fn4078(m, aO, K)
	a = m.M
	gT = xB
bW:
	if gT == 0 {
		g0 = pB
		goto bV
	}
fp:
	pJ = m.G1
	Fn4056(m, pJ+56615, 315, pJ+2134)
	a = m.M
	Fn4057(m, cx, b+76, b+68, b+72)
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
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[14])))
	aP = Fn4060(m, xJ)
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
	Fn4038(m, p6)
	a = m.M
	Fn4038(m, p8)
	a = m.M
	Fn4038(m, bs)
	a = m.M
	Fn4038(m, p9)
	a = m.M
	Fn4205(m, et, b+60, b+40, b+44)
	a = m.M
	Fn4057(m, et, b+64, b+52, b+56)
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
	Fn4058(m, et, yd, ye, yf)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4101(m, et, yg, yh, yi)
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
	Fn4038(m, yj)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Fn4038(m, bt)
	a = m.M
	Fn4038(m, bt)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	Fn4038(m, bt)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, yl)
	a = m.M
	qj = m.G1
	Fn4056(m, qj+56615, g0, qj+2134)
	a = m.M
	Fn4057(m, ct, b+72, b+68, b+76)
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
	af = Fn4073(m, j, cZ, 0)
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
	yo = m.G9
	if af == yo {
		goto b1
	}
	yp = m.G10
	if af == yp {
		goto b1
	}
	yq = m.G5
	if af != yq {
		goto fu
	}
b1:
	yr = m.G9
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
	Fn4101(m, yt, yu, g1, yv)
	a = m.M
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g3
aB:
	Fn4058(m, ct, cw, cv, cu)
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
	tJ = m.G18
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = m.Env.PyErr_GivenExceptionMatches(m, kL, tK)
	a = m.M
	if tL == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	kM = Fn4080(m, fm)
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
	tX = m.G18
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
	fr = Fn4080(m, fq)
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
	t6 = m.G18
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
	lc = Fn4080(m, fv)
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
	ue = m.G23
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
	uf = Fn4081(m, ba, dr, dp, ll)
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
	ui = m.G23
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
	uk = Fn4081(m, bb, du, dt, lv)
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
	Fn4038(m, yw)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	Fn4038(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	yx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	Fn4058(m, ct, cw, cv, cu)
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
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[31])))
	cQ = Fn4073(m, cP, xw, pe)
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
	Fn4038(m, bi)
	a = m.M
	Fn4038(m, dz)
	a = m.M
	Fn4038(m, bh)
	a = m.M
	Fn4038(m, cw)
	a = m.M
	Fn4038(m, cv)
	a = m.M
	Fn4038(m, cu)
	a = m.M
	pk = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[31])))
	el = Fn4073(m, j, xy, pk)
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
	Fn4058(m, bK, w7, w8, w9)
	a = m.M
	bo = bJ
	bp = bN
	goto h
w:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[32])))
	ae = Fn4060(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	oW = 344
	if ae == gF {
		bo = gF
		bp = oW
		goto h
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w0 = m.G23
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
	w2 = Fn4081(m, bn, ef, ee, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w2
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, w3)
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
	Fn4038(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4038(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4038(m, w6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	goto cb
g:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4058(m, bm, wU, wV, wW)
	a = m.M
	goto w
ch:
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
	bm = oV
	goto g
x:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, wL)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	Fn4038(m, d9)
	a = m.M
	Fn4038(m, I)
	a = m.M
	Fn4038(m, I)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, wM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	wN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, wN)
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
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[33])))
	cN = Fn4060(m, wP)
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
	Fn4058(m, cz, wE, wF, wG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cL == 0 {
		goto fO
	}
	oB = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[31])))
	cM = Fn4073(m, cL, wI, oB)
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
	Fn4058(m, cx, bi, dz, bh)
	a = m.M
	Fn4058(m, ct, cw, cv, cu)
	a = m.M
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[31])))
	d8 = Fn4073(m, j, wK, gC)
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
	Fn4054(m, G, b+40, b+44, b+48)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[34])))
	cE = Fn4060(m, vU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	if cE == gn {
		goto cp
	}
	vV = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	vW = m.G23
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
	dX = Fn4081(m, vY, dW, dV, nW)
	a = m.M
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, vZ)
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
	Fn4058(m, G, v0, v1, v2)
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
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[35])))
	E = Fn4060(m, vr)
	a = m.M
	if E == 0 {
		cK = dM
		goto q
	}
	vs = m.G9
	if E == vs {
		goto cu
	}
	vt = m.G10
	if E == vt {
		goto cu
	}
	vu = m.G5
	if E != vu {
		goto fT
	}
cu:
	vv = m.G9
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
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[35])))
	F = Fn4060(m, vx)
	a = m.M
	if F == 0 {
		cK = nj
		goto q
	}
	vy = m.G9
	if F == vy {
		goto cw
	}
	vz = m.G10
	if F == vz {
		goto cw
	}
	vA = m.G5
	if F != vA {
		goto fW
	}
cw:
	vB = m.G9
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
	uY = m.G9
	if aE == uY {
		goto cy
	}
	uZ = m.G10
	if aE == uZ {
		goto cy
	}
	u0 = m.G5
	if aE != u0 {
		goto f5
	}
cy:
	u1 = m.G9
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
	Fn4054(m, p, b+48, b+44, b+40)
	a = m.M
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[36])))
	mP = Fn4060(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mP
	if mP == 0 {
		d9 = f3
		goto x
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[37])))
	aF = Fn4060(m, u6)
	a = m.M
	if aF == 0 {
		d9 = f3
		goto x
	}
	u7 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[38])))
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
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[39])))
	D = Fn4060(m, vj)
	a = m.M
	if D == m5 {
		cK = dM
		goto q
	}
	vk = m.G9
	if D == vk {
		goto cA
	}
	vl = m.G10
	if D == vl {
		goto cA
	}
	vm = m.G5
	if D != vm {
		goto gb
	}
cA:
	vn = m.G9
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
	vc = m.G23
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
	ve = Fn4081(m, vd, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ve
	Fn4038(m, cB)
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
	Fn4058(m, p, vf, vg, vh)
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
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[19])))
	aG = Fn4060(m, vD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	gb = 340
	if aG == 0 {
		cK = gb
		goto q
	}
	vE = m.G9
	if aG == vE {
		goto cF
	}
	vF = m.G10
	if aG == vF {
		goto cF
	}
	vG = m.G5
	if aG != vG {
		goto gf
	}
cF:
	vH = m.G9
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
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[8])))
	nr = Fn4235(m, e, vK)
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
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[40])))
	ns = Fn4060(m, vM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ns
	dP = 341
	if ns == 0 {
		bo = dO
		bp = dP
		goto h
	}
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[41])))
	ad = Fn4060(m, vO)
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
	nv = Fn4212(m, ad, e)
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
	vQ = m.G23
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
	vS = Fn4081(m, vR, dR, dQ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vS
	Fn4038(m, cD)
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
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[39])))
	aI = Fn4060(m, wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	oc = 332
	if aI == 0 {
		cK = oc
		goto q
	}
	wg = m.G9
	if aI == wg {
		goto cO
	}
	wh = m.G10
	if aI == wh {
		goto cO
	}
	wi = m.G5
	if aI != wi {
		goto gm
	}
cO:
	wj = m.G9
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
	Fn4054(m, q, b+48, b+44, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[42])))
	aJ = Fn4060(m, wm)
	a = m.M
	if aJ != 0 {
		goto gp
	}
	wn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oq = wn
gq:
	Fn4038(m, oq)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Fn4038(m, H)
	a = m.M
	Fn4038(m, H)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, ww)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	Fn4038(m, H)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, wx)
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
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[33])))
	cJ = Fn4060(m, wz)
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
	Fn4038(m, v3)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	Fn4038(m, aH)
	a = m.M
	Fn4038(m, aH)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, v5)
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
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[33])))
	cG = Fn4060(m, v7)
	a = m.M
	if cG == 0 {
		bJ = bH
		bK = G
		bL = n5
		bM = n6
		bN = 330
		goto i
	}
	v8 = Fn4100(m, bH, cG)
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
	Fn4101(m, G, bH, v9, wa)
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
	Fn4058(m, G, wb, wc, wd)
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
	wp = m.G23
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
	wr = Fn4081(m, bl, d4, d3, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4038(m, ws)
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
	Fn4038(m, 0)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4058(m, q, wt, wu, wv)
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
	wB = Fn4100(m, wA, cJ)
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
	Fn4101(m, q, wC, cI, wD)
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
	wR = Fn4100(m, wQ, cN)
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
	Fn4101(m, p, wS, wT, ec)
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
	Fn4038(m, xq)
	a = m.M
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	Fn4038(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gN
	xr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gN
	xs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4058(m, cz, xs, xt, xu)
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
	xG = m.G21
	cU = base.B2i32(K == xG)
	goto r
fs:
	xK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[21])))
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
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[43])))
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
	xQ = m.G9
	if L == xQ {
		goto cW
	}
	xR = m.G10
	if L == xR {
		goto cW
	}
	xS = m.G5
	if L != xS {
		goto gL
	}
cW:
	xT = m.G9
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
	xU = m.G14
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
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[44])))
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
	Fn4101(m, ya, yb, bq, yc)
	a = m.M
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	aQ = 351
	aR = es
	goto f
gO:
	xV = m.G12
	if gV != xV {
		goto gQ
	}
	xW = m.G12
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
	xZ = m.G34
	if gV == xZ {
		x0 = m.G34
		x1 = *(*int32)(unsafe.Add(a, uint32(x0)+44))
		x2 = m.T0[x1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		er = x2
		goto cZ
	}
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[45])))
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
	x8 = m.G62
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	cX = Fn4081(m, x9, b+20, -2147483647, gW)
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
	Fn4110(m, cX, cY, cY, bq)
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
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+99579, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn5323(m, at+6041, 72, at+1085)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+99579, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[50])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G23
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ae = Fn5316(m, i, ac, ad)
	a = m.M
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 72 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5368(m, l3, G, b+56, b+72, l2, n, aB+6190)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn5368(m, l3, G, b+56, b+72, l2, n, aw+6190)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn5323(m, ak+6041, 73, ak+1085)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G18
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn5325(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = D
	g = E
	ac = b + 56
	ad = 2
	goto A
}
func Fn7323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, rf, b, c, rg, rh, gC, dT, ri, rj, rk, rl, gD, dU, rm, gE int32
	var rn, ro, aH, dV, gF, gG, rp, rq, rr, gH, rs, rt, bf, gI, gJ, ru int32
	var rv, rw, gK, rx, ry, rz, gL, dW, rA, gM, rB, rC, aj, gN, gO, rD int32
	var gP, gQ, rE, rF, gR, gS, b1, gT, gU, dX, gV, gW, dY, gX, gY, rG int32
	var dZ, rH, bg, gZ, g0, rI, rJ, rK, g1, d0, d1, rL, rM, g2, b2, rN int32
	var g3, rO, rP, rQ, rR, rS, d2, rT, g4, g5, rU, rV, rW, rX, d3, rY int32
	var d4, aI, g6, g7, g8, g9, rZ, ha, r0, r1, r2, r3, hb, hc, r4, hd int32
	var r5, r6, b3, d5, he, r7, hf, r8, r9, sa, sb, d6, sc, hg, sd, se int32
	var sf, sg, sh, si, sj, aJ, sk, d7, d8, sl, hh, sm, hi, sn, so, sp int32
	var sq, hj, hk, b4, sr, ss, d9, ea, hl, hm, eb, ec, ed, hn, ho, b5 int32
	var b6, st, su, sv, hp, j, b7, hq, hr, ee, hs, ht, ef, hu, sw, sx int32
	var hv, hw, eg, hx, sy, hy, eh, hz, hA, bh, sz, sA, sB, sC, hB, hC int32
	var sD, sE, sF, ei, hD, ej, hE, hF, hG, y, hH, hI, sG, ek, el, hJ int32
	var sH, sI, hK, hL, hM, hN, sJ, b8, sK, sL, hO, hP, sM, sN, hQ, b9 int32
	var hR, ca, hS, sO, sP, bi, em, sQ, sR, en, eo, hT, hU, ep, eq, er int32
	var hV, hW, cb, cc, sS, sT, hX, Q, sU, hY, hZ, es, h0, h1, h2, sV int32
	var sW, ak, sX, sY, bj, sZ, s0, et, bk, h3, h4, eu, ev, ew, h5, h6 int32
	var bl, cd, ce, h7, s1, s2, ex, h8, h9, ia, ib, ic, ey, id, ie, s3 int32
	var s4, s5, s6, ez, bm, eA, ig, ih, s7, eB, W, s8, ii, bn, ij, cf int32
	var ik, s9, il, eC, eD, ta, im, in, tb, eE, tc, cg, io, ip, td, te int32
	var tf, iq, tg, ir, eF, th, is, ti, tj, H, eG, tk, tl, eH, bo, it int32
	var iu, eI, eJ, eK, iv, iw, z, ch, ci, tm, tn, to, tp, tq, al, ix int32
	var tr, ts, iy, iz, iA, iB, iC, iD, eL, iE, iF, aK, iG, tt, iH, eM int32
	var tu, tv, iI, cj, iJ, iK, tw, eN, iL, eO, iM, iN, iO, tx, ty, tz int32
	var ck, iP, iQ, iR, cl, aL, tA, iS, eP, tB, iT, tC, tD, iU, iV, eQ int32
	var iW, iX, iY, iZ, i0, i1, cm, i2, i3, i4, cn, i5, i6, tE, co, i7 int32
	var i8, D, E, i9, cp, ja, jb, bp, aM, jc, jd, je, cq, jf, jg, tF int32
	var jh, tG, tH, ji, jj, tI, tJ, jk, cr, jl, cs, jm, tK, tL, bq, eR int32
	var tM, tN, eS, eT, jn, jo, eU, eV, eW, jp, jq, ct, cu, tO, tP, jr int32
	var aN, tQ, js, jt, eX, ju, jv, jw, tR, tS, am, tT, tU, br, tV, tW int32
	var eY, bs, jx, jy, eZ, e0, e1, jz, jA, bt, cv, cw, jB, tX, tY, e2 int32
	var jC, jD, jE, jF, jG, e3, jH, jI, tZ, t0, t1, t2, e4, bu, e5, jJ int32
	var jK, t3, e6, X, t4, jL, cx, jM, e7, jN, t5, jO, w, e8, t6, jP int32
	var jQ, t7, e9, t8, cy, jR, jS, t9, ua, ub, jT, jU, aO, jV, jW, fa int32
	var uc, ud, bv, jX, ue, uf, fb, fc, jY, jZ, fd, fe, ff, j0, j1, cz int32
	var cA, cB, ug, uh, an, ui, fg, j2, j3, j4, uj, j5, fh, uk, j6, ul int32
	var um, j7, j8, j9, ka, un, kb, fi, uo, kc, up, uq, I, fj, ur, us int32
	var aP, fk, kd, ke, fl, fm, fn, kf, kg, A, cC, cD, ut, uu, uv, uw int32
	var Y, kh, ux, uy, ki, kj, kk, kl, km, kn, ko, fo, kp, kq, aQ, kr int32
	var uz, ks, fp, uA, uB, kt, cE, ku, kv, uC, fq, fr, kw, kx, fs, ky int32
	var kz, kA, kB, uD, uE, uF, cF, kC, kD, cG, ao, uG, kE, ft, uH, kF int32
	var uI, uJ, kG, kH, fu, kI, kJ, kK, kL, kM, cH, kN, kO, kP, cI, kQ int32
	var kR, cJ, kS, kT, r, p, B, kU, cK, kV, kW, kX, cL, kY, kZ, k0 int32
	var cM, k1, k2, k3, k4, k5, k6, uK, uL, fv, aR, aS, uM, k7, uN, uO int32
	var uP, k8, uQ, uR, uS, uT, Z, k9, la, lb, lc, ld, le, lf, uU, uV int32
	var uW, uX, uY, uZ, u0, lg, u1, J, ap, aa, u2, u3, u4, u5, u6, fw int32
	var lh, li, lj, u7, u8, u9, fx, R, lk, cN, va, cO, ll, lm, ln, lo int32
	var lp, lq, cP, lr, ls, lt, cQ, lu, lv, lw, lx, ly, lz, cR, vb, lA int32
	var cS, lB, lC, lD, lE, lF, lG, aq, vc, lH, vd, lI, ve, vf, vg, lJ int32
	var vh, vi, vj, vk, ab, lK, lL, lM, lN, lO, lP, lQ, vl, vm, vn, vo int32
	var cT, lR, lS, fy, fz, lT, cU, lU, lV, lW, cV, lX, lY, lZ, cW, l3 int32
	var l4, cX, l5, l6, l7, cY, l8, l9, cZ, ma, mb, fA, c0, mc, md, c1 int32
	var c2, aT, me, c3, mf, k, mg, vp, fB, vq, bw, mh, mi, vr, vs, vt int32
	var mj, n, vu, vv, vw, vx, mk, vy, ml, fC, mm, fD, fE, mn, mo, fF int32
	var mp, vz, bx, mq, fG, fH, mr, vA, ms, fI, aU, vB, vC, vD, c4, fJ int32
	var mt, fK, mu, vE, mv, fL, mw, vF, mx, by, fM, vG, c5, my, mz, aV int32
	var c6, vH, vI, c7, mA, mB, mC, mD, mE, mF, fN, mG, fO, mH, vJ, mI int32
	var vK, mJ, fP, vL, mK, vM, vN, ar, mL, mM, vO, vP, mN, mO, mP, mQ int32
	var c8, as, vQ, vR, S, vS, mR, fQ, vT, mS, vU, vV, at, vW, vX, c9 int32
	var fR, mT, mU, mV, mW, mX, aW, mY, da, mZ, vY, au, m0, bz, m1, m2 int32
	var m3, m4, m5, m6, bA, m7, m8, m9, fS, vZ, av, aw, na, nb, nc, nd int32
	var ne, nf, ng, bB, bC, nh, bD, bE, aX, aY, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, T, v0, v1, ns, nt, nu, fT, nv, bF, nw, fU, nx int32
	var aZ, bG, fV, fW, ny, nz, nA, nB, db, nC, nD, nE, nF, nG, nH, a0 int32
	var dc, dd, v2, v3, de, nI, nJ, nK, nL, nM, nN, bH, ac, ax, nO, df int32
	var v4, dg, dh, nP, nQ, nR, nS, bI, nT, nU, nV, nW, bJ, ad, nX, di int32
	var nY, nZ, n0, n1, n2, n3, v5, v6, fX, a1, a2, v7, n4, v8, v9, wa int32
	var n5, wb, wc, wd, we, ay, n6, n7, n8, n9, oa, ob, oc, wf, od, wg int32
	var wh, wi, wj, oe, wk, wl, wm, wn, K, a3, az, wo, wp, wq, wr, ws int32
	var fY, of, og, wt, wu, wv, fZ, ww, wx, wy, bK, oh, bL, oi, dj, oj int32
	var ok, ol, om, on, oo, dk, op, oq, or, dl, os, ot, ou, ov, ow, ox int32
	var dm, wz, oy, dn, do, oz, oA, oB, oC, oD, oE, F, wA, oF, wB, oG int32
	var wC, wD, wE, oH, wF, wG, wH, wI, ae, oI, oJ, oK, oL, oM, oN, oO int32
	var wJ, wK, wL, wM, dp, oP, oQ, f0, f1, oR, oS, oT, af, oU, dq, oV int32
	var oW, oX, dr, oY, oZ, o0, ds, o1, o2, o3, s, t, q, u, dt, o4 int32
	var o5, ag, C, d, L, du, o6, o7, f2, dv, o8, o9, dw, dx, a4, pa int32
	var dy, pb, l, pc, wN, f3, wO, bM, pd, pe, wP, wQ, wR, pf, N, a5 int32
	var x, a6, wS, pg, f4, wT, ph, wU, wV, dz, dA, pi, pj, o, wW, wX int32
	var wY, wZ, pk, w0, pl, f5, pm, f6, f7, pn, po, f8, pp, w1, bN, pq int32
	var f9, ga, pr, w2, ps, gb, a7, w3, w4, w5, dB, gc, pt, gd, pu, w6 int32
	var pv, ge, pw, w7, px, bO, gf, w8, dC, py, pz, a8, dD, w9, xa, dE int32
	var pA, pB, pC, pD, pE, pF, gg, pG, gh, pH, xb, pI, xc, pJ, gi, xd int32
	var pK, xe, xf, aA, pL, pM, xg, xh, pN, pO, pP, xi, xj, U, pQ, bP int32
	var xk, pR, gj, xl, pS, xm, xn, aB, xo, xp, dF, gk, pT, pU, pV, pW int32
	var bQ, dG, pX, pY, pZ, xq, aC, p0, bR, p1, p2, p3, p4, p5, p6, gl int32
	var p7, p8, bS, p9, qa, gm, xr, bT, bU, gn, gp, gq, bV, bW, qb, bX int32
	var a9, ba, qc, qd, dH, qe, qf, qg, qh, qi, qj, qk, ql, V, gr, xs int32
	var qm, qn, gs, qo, bY, qp, gt, qq, bb, bc, qr, gu, qs, qt, qu, qv int32
	var dI, qw, qx, qy, qz, qA, qB, bd, dJ, dK, xt, xu, dL, qC, qD, qE int32
	var qF, qG, qH, bZ, ah, aD, qI, dM, xv, dN, dO, qJ, qK, qL, qM, b0 int32
	var qN, qO, qP, qQ, qR, qS, qT, xw, qU, qV, xx, xy, xz, gv, gw, qW int32
	var qX, gx, f, g, e, h, i, dP, qY, qZ, ai, aE, G, O, aF, dQ int32
	var q0, q1, q2, q3, dR, q4, q5, dS, q6, q7, xA, q8, aG, be, P, xB int32
	var q9, ra int32
	var rb, gy, gz, rc, rd, gA, gB, re int64
	_, _, _, _, _, _, _ = sC, sF, vI, v3, xa, xu, xz
	v = 0
	rf = m.G0
	b = rf - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	rg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch rg {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	case 3:
		goto c9
	case 4:
		goto da
	case 5:
		goto db
	case 6:
		goto dc
	case 7:
		goto dd
	case 8:
		goto de
	default:
		q9 = b
		ra = v
	}
df:
	m.G0 = q9 + 128
	return ra
e:
	xB = *(*int32)(unsafe.Add(a, uint32(P)+124))
	q9 = P
	ra = xB
	goto df
h:
	*(*int32)(unsafe.Add(a, uint32(aG)+56)) = -1
	Fn7114(m, aG)
	a = m.M
	P = be
	goto e
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if dQ == 0 {
		goto E
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < q0 {
		goto E
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = q1
	if q1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q2 {
		goto F
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = q3
	if q3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	dR = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if dR == 0 {
		goto G
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < q4 {
		goto G
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = q5
	if q5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
G:
	dS = *(*int32)(unsafe.Add(a, uint32(G)+80))
	if dS == 0 {
		goto H
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < q6 {
		goto H
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = q7
	if q7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
H:
	xA = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	if xA == 0 {
		aG = ai
		be = G
		goto h
	}
	Fn7306(m, 0)
	a = m.M
	q8 = m.G1
	Fn7086(m, q8+39751, aF, q8+964)
	a = m.M
	aG = ai
	be = G
	goto h
a:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if dP == 0 {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	qY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < qY {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = qZ
	if qZ != 0 {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ai = f
	aE = g
	G = e
	O = h
	aF = i
	goto g
I:
	ai = l0
	aE = l1
	G = b
	O = gx
	aF = 285
	goto g
w:
	gv = 285
	gw = 0
	qW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qW {
		f = l0
		g = l1
		e = b
		h = gw
		i = gv
		goto a
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qX
	if qX != 0 {
		f = l0
		g = l1
		e = b
		h = gw
		i = gv
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = l0
	g = l1
	e = b
	h = gw
	i = gv
	goto a
bw:
	qQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qQ {
		goto bx
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qR
	if qR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bx:
	qS = 285
	qT = 0
	xw = Fn7273(m)
	a = m.M
	if xw != 0 {
		f = l0
		g = l1
		e = b
		h = qT
		i = qS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qP
	qU = m.G1
	if el != 0 {
		goto dg
	}
	qV = 20997
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qU + qV
	xx = m.G26
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, qU+42843, b+32)
	a = m.M
	f = l0
	g = l1
	e = b
	h = qT
	i = qS
	goto a
x:
	qI = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dM = *(*int32)(unsafe.Add(a, uint32(qI)))
	xv = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(qI))) = xv
	dN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if dM == 0 {
		goto J
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < qJ {
		goto J
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = qK
	if qK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dO == 0 {
		goto K
	}
	qL = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < qL {
		goto K
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = qM
	if qM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
K:
	b0 = 0
	if dN == b0 {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < qN {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = qO
	if qO != 0 {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	f = ag
	g = ah
	e = d
	h = b0
	i = aD
	goto a
L:
	if l == o {
		dC = 1
		goto M
	}
	wW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+84))
	if -1 < wX {
		goto N
	}
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if wY&64 == 0 {
		goto N
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(wZ)+84))
	if -1 < pk {
		goto by
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if w0&64 == 0 {
		goto by
	}
	pl = 1
	if l == o {
		bN = pl
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if f5 == 0 {
		goto di
	}
	pm = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	if 1 <= pm {
		goto dj
	}
	pq = 0
dk:
	dC = pq
M:
	py = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < py {
		goto bz
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = pz
	if pz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bz:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if dD == 0 {
		goto bA
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	if w9 == a8 {
		goto bA
	}
	xa = m.Env.PyException_SetTraceback(m, dD, a8)
	a = m.M
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = dD
	if dE == 0 {
		goto O
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pA {
		goto O
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pB
	if pB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
O:
	if l == 0 {
		goto P
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pC {
		goto P
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pD
	if pD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if a8 == 0 {
		goto Q
	}
	pE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pE {
		goto Q
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pF
	if pF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Q:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gg
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = gg
	if dC != 0 {
		goto dl
	}
	ah = C
	aD = 288
	goto x
i:
	wS = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[51])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	wT = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if ph == 0 {
		goto dm
	}
	wU = m.T0[ph].(func(*base.Module, int32, int32) int32)(m, f4, pg)
	a = m.M
	dz = wU
dn:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = dz
	if dz != 0 {
		goto do
	}
	f = N
	g = a5
	e = x
	h = 0
	i = 317
	goto a
m:
	du = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if du == 0 {
		goto R
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < o6 {
		goto R
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = o7
	if o7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
R:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f2
	dv = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if dv == f2 {
		goto S
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < o8 {
		goto S
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = o9
	if o9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
S:
	dw = *(*int32)(unsafe.Add(a, uint32(C)+88))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dw
	if dw == dx {
		l = f2
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = a4
	pa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pa {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = pa + 1
dp:
	dy = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dy
	if dy == 0 {
		l = a4
		goto T
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pb {
		l = a4
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = pb + 1
	l = a4
T:
	pc = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[52])))
	f3 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[53])))
	wO = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, wN, f3, wO)
	a = m.M
	if bM == 0 {
		goto dq
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pd {
		o = bM
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = pd + 1
	o = bM
	goto L
b:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if dt == 0 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o4 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o5
	if o5 != 0 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	ag = s
	C = t
	d = q
	L = u
	goto m
bB:
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
	s = l0
	t = l1
	q = b
	u = c
	goto b
bC:
	dq = *(*int32)(unsafe.Add(a, uint32(af)+112))
	if dq == 0 {
		goto U
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oV {
		goto U
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oW
	if oW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(af)+112)) = oX
	dr = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if dr == oX {
		goto V
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oY {
		goto V
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oZ
	if oZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
V:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = o0
	ds = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if ds == o0 {
		goto W
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < o1 {
		goto W
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = o2
	if o2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(af)+104)) = 0
	N = oS
	a5 = oT
	x = af
	a6 = oU
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	oS = l0
	oT = l1
	af = b
	oU = c
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if 1073741823 < f1 {
		goto y
	}
	oR = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = oR
	if oR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	goto y
n:
	if F == 0 {
		oS = l0
		oT = l1
		af = b
		oU = c
		goto bC
	}
	wA = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[54])))
	wB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(wB)+64))
	if oG != 0 {
		goto dr
	}
	wC = m.Env.PyObject_Call(m, F, oF, int32(0))
	a = m.M
	ae = wC
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	oI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oI {
		goto bF
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oJ
	if oJ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	if ae == oK {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oL = Fn7314(m, l0, ae, b+124)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oM {
		goto bG
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = oN
	if oN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if oL == 1 {
		goto ds
	}
	if oL != 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(oO)))
	f0 = oO
	f1 = wJ
	goto bD
dt:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dk == 0 {
		goto X
	}
	op = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < op {
		goto X
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oq
	if oq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
X:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = or
	dl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dl == or {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < os {
		goto Y
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ot
	if ot != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
Y:
	ou = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ou
	if az == ou {
		goto Z
	}
	ov = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ov {
		goto Z
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ow
	if ow != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	ox = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(ox)))
	wz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ox))) = wz
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oy
	dn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dm == oy {
		goto aa
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oz {
		goto aa
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = oA
	if oA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aa:
	if do == 0 {
		goto ab
	}
	oB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < oB {
		goto ab
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oC
	if oC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ab:
	if dn == 0 {
		F = a3
		goto n
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < oD {
		F = a3
		goto n
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oE
	if oE != 0 {
		F = a3
		goto n
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	F = a3
	goto n
bH:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = oh
	if dj == 0 {
		goto ac
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oj {
		goto ac
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ok
	if ok != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ac:
	if bL == 0 {
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ol {
		goto ad
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = om
	if om != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ad:
	if bK == 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < on {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oo
	if oo == 0 {
		o3 = bK
		goto bB
	}
	s = l0
	t = l1
	q = b
	u = c
	goto b
o:
	ww = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bK = wy
	oh = ww
	bL = wx
	goto bH
ae:
	wo = m.G9
	if K == wo {
		goto bI
	}
	wp = m.G10
	if K == wp {
		goto bI
	}
	wq = m.G5
	if K != wq {
		goto du
	}
bI:
	wr = m.G9
	fY = base.B2i32(K == wr)
dv:
	of = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < of {
		goto bJ
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = og
	if og != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	if fY < 0 {
		goto o
	}
	if fY != 0 {
		goto dt
	}
	wt = m.Env.PyThreadState_Get(m)
	a = m.M
	wu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7132(m, wt, wu, wv, az)
	a = m.M
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fZ
	goto o
p:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nX
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if di == nX {
		goto af
	}
	nY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nY {
		goto af
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nZ
	if nZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
af:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n0
	if ad == n0 {
		goto ag
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < n1 {
		goto ag
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = n2
	if n2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	n3 = m.G1
	Fn7086(m, n3+39724, bJ, n3+964)
	a = m.M
	Fn7087(m, l1, b+116, b+120, b+100)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v6
	fX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if a1 == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(v7)+64))
	if n4 != 0 {
		goto dw
	}
	v8 = m.Env.PyObject_Call(m, a2, a1, int32(0))
	a = m.M
	ay = v8
bK:
	n6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n6 {
		goto bL
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n7
	if n7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n8 {
		goto bM
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n9
	if n9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bM:
	if ay == 0 {
		goto o
	}
	oa = Fn7314(m, l0, ay, b+124)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ob {
		goto bN
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oc
	if oc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bN:
	if oa == 1 {
		goto dx
	}
	if oa != 0 {
		goto o
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = od
	K = wf
	a3 = od
	az = fX
	goto ae
bO:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nW
	bJ = nV
	ad = nW
	goto p
ah:
	nV = 289
	goto bO
c:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cX == 0 {
		goto ai
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < l5 {
		goto ai
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = l6
	if l6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ai:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	cY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cY == l7 {
		goto aj
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < l8 {
		goto aj
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = l9
	if l9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cZ == 0 {
		goto ak
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ma {
		goto ak
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mb
	if mb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ak:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 == fA {
		goto al
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mc {
		goto al
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = md
	if md != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	if c1 == c2 {
		k = fA
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	me = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < me {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = me + 1
dy:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	if c3 == 0 {
		k = aT
		goto am
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mf {
		k = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mf + 1
	k = aT
am:
	mg = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[52])))
	fB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[53])))
	vq = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, vp, fB, vq)
	a = m.M
	if bw == 0 {
		goto dz
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mh {
		n = bw
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mh + 1
	n = bw
bP:
	if k == n {
		c5 = 1
		goto an
	}
	vu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+84))
	if -1 < vv {
		goto ao
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if vw&64 == 0 {
		goto ao
	}
	vx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(vx)+84))
	if -1 < mk {
		goto bQ
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if vy&64 == 0 {
		goto bQ
	}
	ml = 1
	if k == n {
		bx = ml
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fC == 0 {
		goto dA
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	if 1 <= mm {
		goto dB
	}
	mq = 0
dC:
	c5 = mq
an:
	my = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < my {
		goto bR
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mz
	if mz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c6 == 0 {
		goto bS
	}
	vH = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if vH == aV {
		goto bS
	}
	vI = m.Env.PyException_SetTraceback(m, c6, aV)
	a = m.M
bS:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = c6
	if c7 == 0 {
		goto ap
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mA {
		goto ap
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mB
	if mB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ap:
	if k == 0 {
		goto aq
	}
	mC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mC {
		goto aq
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mD
	if mD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if aV == 0 {
		goto ar
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mE {
		goto ar
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mF
	if mF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	if c5 != 0 {
		goto dD
	}
	ac = l1
	ax = 303
as:
	nO = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	df = *(*int32)(unsafe.Add(a, uint32(nO)))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(nO))) = v4
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if df == 0 {
		goto at
	}
	nP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nP {
		goto at
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nQ
	if nQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
at:
	if dh == 0 {
		goto au
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nR {
		goto au
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nS
	if nS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
au:
	bI = 0
	if dg == bI {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nT {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nU
	if nU != 0 {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	f = l0
	g = ac
	e = b
	h = bI
	i = ax
	goto a
bT:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cU == 0 {
		goto av
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lU {
		goto av
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lV
	if lV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lW
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV == lW {
		goto aw
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lX {
		goto aw
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lY
	if lY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aw:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lZ
	cW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cW == lZ {
		goto ax
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < l3 {
		goto ax
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = l4
	if l4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	N = l0
	a5 = l1
	x = b
	a6 = c
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if 1073741823 < fz {
		goto z
	}
	lT = fz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lT
	if lT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	goto z
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto bT
	}
	vc = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[54])))
	vd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(vd)+64))
	if lI != 0 {
		goto dE
	}
	ve = m.Env.PyObject_Call(m, aq, lH, int32(0))
	a = m.M
	ab = ve
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	lK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bW:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lM
	if ab == lM {
		goto c
	}
	lN = Fn7314(m, l0, ab, b+124)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lO {
		goto bX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lP
	if lP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if lN == 1 {
		goto dF
	}
	if lN != 0 {
		goto c
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	vl = *(*int32)(unsafe.Add(a, uint32(lQ)))
	fy = lQ
	fz = vl
	goto bU
dG:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cP == 0 {
		goto ay
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lr {
		goto ay
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ls
	if ls != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ay:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lt
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cQ == lt {
		goto az
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lu {
		goto az
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lv
	if lv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	if ap == lw {
		goto aA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lx {
		goto aA
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ly
	if ly != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(lz)))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(lz))) = vb
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lA
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cR == lA {
		goto aB
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lB {
		goto aB
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lC
	if lC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aB:
	if aa == 0 {
		goto aC
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lD {
		goto aC
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lE
	if lE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	if cS == 0 {
		goto r
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lF {
		goto r
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lG
	if lG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto r
j:
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(lk)))
	va = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(lk))) = va
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cN == 0 {
		goto aD
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ll {
		goto aD
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lm
	if lm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aD:
	if R == 0 {
		goto aE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ln {
		goto aE
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lo
	if lo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	if cO == 0 {
		goto c
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lp {
		goto c
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lq
	if lq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto c
aF:
	u2 = m.G9
	if J == u2 {
		goto bY
	}
	u3 = m.G10
	if J == u3 {
		goto bY
	}
	u4 = m.G5
	if J != u4 {
		goto dH
	}
bY:
	u5 = m.G9
	fw = base.B2i32(J == u5)
dI:
	lh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lh {
		goto bZ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = li
	if li != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lj
	if fw < lj {
		R = aa
		goto j
	}
	if fw != 0 {
		goto dG
	}
	u7 = m.Env.PyThreadState_Get(m)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7132(m, u7, u8, u9, ap)
	a = m.M
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	R = aa
	goto j
d:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kU
	cK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cK == kU {
		goto aG
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kV {
		goto aG
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kW
	if kW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aG:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == kX {
		goto aH
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kY {
		goto aH
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kZ
	if kZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aH:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cM == k0 {
		goto aI
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < k1 {
		goto aI
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = k2
	if k2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aI:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k3
	if r == k3 {
		goto aJ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k4 {
		goto aJ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k5
	if k5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	k6 = m.G1
	Fn7086(m, k6+39724, B, k6+964)
	a = m.M
	Fn7087(m, l1, b+120, b+116, b+80)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uL
	fv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	aR = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aR == 0 {
		R = p
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uM)+64))
	if k7 != 0 {
		goto dJ
	}
	uN = m.Env.PyObject_Call(m, aS, aR, int32(0))
	a = m.M
	Z = uN
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	k9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k9 {
		goto b1
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = la
	if la != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lb {
		goto b2
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lc
	if lc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b2:
	if Z == 0 {
		R = p
		goto j
	}
	ld = Fn7314(m, l0, Z, b+124)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < le {
		goto b3
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lf
	if lf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ld == 1 {
		goto dK
	}
	if ld != 0 {
		R = p
		goto j
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	J = uU
	ap = fv
	aa = p
	goto aF
dL:
	cJ = 304
	if A == 0 {
		r = I
		p = w
		B = cJ
		goto d
	}
	kS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kS {
		r = I
		p = w
		B = cJ
		goto d
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kT
	if kT != 0 {
		r = I
		p = w
		B = cJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = I
	p = w
	B = cJ
	goto d
aK:
	uG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[51])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uH = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(uH)+76))
	if kF == 0 {
		goto dM
	}
	uI = m.T0[kF].(func(*base.Module, int32, int32, int32) int32)(m, ft, kE, cG)
	a = m.M
	kG = uI
dN:
	kH = 0
	if kH <= kG {
		goto dO
	}
	r = kH
	p = ao
	B = 310
	goto d
b4:
	un = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[55])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uo = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if kc == 0 {
		goto dP
	}
	up = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, fi, kb)
	a = m.M
	I = up
dQ:
	if I != 0 {
		goto dR
	}
	r = 0
	p = w
	B = 305
	goto d
dS:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[56])))
	bv = Fn7083(m, ud)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	jX = 316
	if bv == fa {
		ai = l0
		aE = l1
		G = b
		O = fa
		aF = jX
		goto g
	}
	ue = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	uf = m.G23
	if ue == uf {
		goto dT
	}
	cz = b + 52
	cA = -2147483648
aL:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	ug = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	uh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = Fn7097(m, uh, cz, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ui = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7063(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	fg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < j2 {
		goto b5
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = j3
	if j3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b5:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j4
	if an == j4 {
		ai = l0
		aE = l1
		G = b
		O = cB
		aF = jX
		goto g
	}
	uj = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[51])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uk = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(uk)+76))
	if j6 == 0 {
		goto dU
	}
	ul = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, fh, j5, an)
	a = m.M
	j7 = ul
dV:
	j8 = 0
	if j8 <= j7 {
		goto dW
	}
	f = l0
	g = l1
	e = b
	h = j8
	i = 316
	goto a
A:
	jV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jV {
		goto b6
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jW
	if jW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e4
	jJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jJ {
		goto b7
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jK
	if jK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e6 = t3
dX:
	X = *(*int32)(unsafe.Add(a, uint32(e6)))
	if X == 0 {
		goto dY
	}
	t4 = m.G5
	if X != t4 {
		goto dZ
	}
dY:
	jL = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if jL != 0 {
		e6 = jL
		goto dX
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	jO = cx
	w = cx
	e8 = cx
d0:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jP
	jQ = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[52])))
	e9 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[57])))
	t8 = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, t7, e9, t8)
	a = m.M
	if cy == jP {
		goto d1
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jR + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	goto b4
d3:
	tF = m.G1
	jh = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tH = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[58])))
	ji = Fn7324(m, tG, tH)
	a = m.M
	if jh <= ji {
		goto d4
	}
	f = l0
	g = l1
	e = b
	h = jh
	i = 301
	goto a
b8:
	jf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jf {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jg
	if jg != 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	o3 = cq
	goto bB
B:
	jc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jc {
		goto b9
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jd
	if jd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b9:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = je
	if bp == je {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	cq = bp
	goto b8
f:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cp == i9 {
		bJ = D
		ad = E
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ja {
		bJ = D
		ad = E
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jb
	if jb != 0 {
		bJ = D
		ad = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bJ = D
	ad = E
	goto p
d5:
	co = 289
	if z == 0 {
		D = co
		E = H
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i7 {
		D = co
		E = H
		goto f
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i8
	if i8 != 0 {
		D = co
		E = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	D = co
	E = H
	goto f
aN:
	tA = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[51])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tB = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(tB)+76))
	if iT == 0 {
		goto d6
	}
	tC = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, eP, iS, cl)
	a = m.M
	iU = tC
d7:
	iV = 0
	if iV <= iU {
		goto d8
	}
	D = 296
	E = iV
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	ig = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ig {
		goto ca
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ih
	if ih != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ca:
	s7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eB = s7
d9:
	W = *(*int32)(unsafe.Add(a, uint32(eB)))
	if W == 0 {
		goto ea
	}
	s8 = m.G5
	if W != s8 {
		goto eb
	}
ea:
	ii = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if ii != 0 {
		eB = ii
		goto d9
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	il = bn
	eC = bn
	eD = bn
ec:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ta
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = im
	in = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[52])))
	eE = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[59])))
	tc = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, tb, eE, tc)
	a = m.M
	if cg == im {
		goto ed
	}
	io = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < io {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = io + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
ef:
	tg = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[55])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	th = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	is = *(*int32)(unsafe.Add(a, uint32(th)+72))
	if is == 0 {
		goto eg
	}
	ti = m.T0[is].(func(*base.Module, int32, int32) int32)(m, eF, ir)
	a = m.M
	H = ti
eh:
	if H != 0 {
		goto ei
	}
	D = 290
	E = 0
	goto f
cb:
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ss = m.G23
	if sr == ss {
		goto ej
	}
	b5 = b + 52
	b6 = -2147483647
aP:
	st = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	su = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hp = 0
	j = Fn7097(m, sv, b5, b6, hp)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 == hp {
		goto aQ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hq {
		goto aQ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hr
	if hr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hs = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hs {
		goto cc
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ht
	if ht != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cc:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ef
	if j == ef {
		gx = ef
		goto I
	}
	hu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G32
	if hu == sw {
		goto ek
	}
	sx = m.G31
	if hu != sx {
		goto el
	}
	hv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hv != 2 {
		bh = hv
		goto cd
	}
	hw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hx {
		hy = hw
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hx + 1
	sy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hy = sy
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hz {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hz + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hF {
		goto C
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hG
	if hG == 0 {
		hM = j
		goto cf
	}
C:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hN
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sJ
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[60])))
	hO = Fn7324(m, hN, sL)
	a = m.M
	if b8 <= hO {
		goto eo
	}
	f = l0
	g = l1
	e = b
	h = b8
	i = 286
	goto a
de:
	sm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hi
	sn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	so = *(*int32)(unsafe.Add(a, uint32(c)+56))
	re = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = re
	sp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = re
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = so
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sp
	if l2 == hi {
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hj < 1073741824 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto z
dd:
	sd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	se = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gB
	sf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gB
	sh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	si = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = se
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sd
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sg
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sh
	sj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sk
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aJ
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	sl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sl
	if l2 == aJ {
		R = d7
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hh {
		J = l2
		ap = d8
		aa = d7
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hh + 1
	J = l2
	ap = d8
	aa = d7
	goto aF
dc:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hf
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gA
	sa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gA
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	if l2 != 0 {
		goto eq
	}
	r = hf
	p = d6
	B = 310
	goto d
db:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hd
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = rd
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rd
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	if l2 == hd {
		aO = b3
		goto A
	}
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		e4 = l2
		bu = d5
		e5 = b3
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
	e4 = l2
	bu = d5
	e5 = b3
	goto aM
da:
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ha
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = rc
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r2
	if l2 == ha {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hb < 1073741824 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto y
c9:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gz
	rW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gz
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aI
	if l2 == aI {
		bK = g8
		oh = g7
		bL = g6
		goto bH
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g9 {
		K = l2
		a3 = d4
		az = d3
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g9 + 1
	K = l2
	a3 = d4
	az = d3
	goto ae
c8:
	rO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gy
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gy
	rS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rT
	if l2 != 0 {
		goto es
	}
	D = 296
	E = g4
	goto f
c7:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	rL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = rb
	rM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g2
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	if l2 == g2 {
		bp = d1
		aM = b2
		goto B
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g3 {
		ez = l2
		bm = d1
		eA = b2
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g3 + 1
	ez = l2
	bm = d1
	eA = b2
	goto aO
c6:
	rh = m.G5
	if l2 == rh {
		goto et
	}
	gC = 272
	dT = 0
	if l2 == dT {
		f = l0
		g = l1
		e = b
		h = dT
		i = gC
		goto a
	}
	ri = m.G1
	rj = m.G15
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	m.Env.PyErr_SetString(m, rk, ri+54604)
	a = m.M
	f = l0
	g = l1
	e = b
	h = dT
	i = gC
	goto a
et:
	rl = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[51])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	rm = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if gE == 0 {
		goto eu
	}
	rn = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, dU, gD)
	a = m.M
	aH = rn
ev:
	dV = 0
	if aH != 0 {
		goto ew
	}
	f = l0
	g = l1
	e = b
	h = dV
	i = 279
	goto a
eu:
	ro = m.Env.PyObject_GetAttr(m, dU, gD)
	a = m.M
	aH = ro
	goto ev
ew:
	gF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gF {
		goto cg
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gG
	if gG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	rp = m.G5
	if aH != rp {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[61])))
	if rr == 0 {
		goto ex
	}
	gH = 280
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[62])))
	bf = Fn7083(m, rt)
	a = m.M
	if bf == 0 {
		f = l0
		g = l1
		e = b
		h = dV
		i = gH
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gI {
		goto ch
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gJ
	if gJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	ru = m.G5
	if bf == ru {
		rv = m.G1
		rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[63])))
		gK = 0
		rx = m.G37
		ry = *(*int32)(unsafe.Add(a, uint32(rx)))
		Fn7136(m, ry, rw, gK)
		a = m.M
		f = l0
		g = l1
		e = b
		h = gK
		i = gH
		goto a
	}
ex:
	rz = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[55])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	rA = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if gM == 0 {
		goto ey
	}
	rB = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, dW, gL)
	a = m.M
	aj = rB
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	gN = 283
	if aj == 0 {
		f = l0
		g = l1
		e = b
		h = dV
		i = gN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		gP = aj
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gO + 1
	rD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gP = rD
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	gQ = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[65])))
	gR = 0
	gS = m.Env.PyObject_VectorcallMethod(m, rF, b+48, int32(-2147483646), gR)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 == gR {
		goto aR
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gV = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gV {
		goto ci
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gW
	if gW != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ci:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	if gS == dY {
		f = l0
		g = l1
		e = b
		h = dY
		i = gN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	gY = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[52])))
	dZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[62])))
	rH = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, rG, dZ, rH)
	a = m.M
	if bg == gX {
		goto eB
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gZ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gZ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	b4 = bg
	goto cb
ey:
	rC = m.Env.PyObject_GetAttr(m, dW, gL)
	a = m.M
	aj = rC
	goto ez
eB:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto cj
	}
	rI = m.G18
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_GivenExceptionMatches(m, g0, rJ)
	a = m.M
	if rK != 0 {
		goto eD
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	gx = g1
	goto I
cj:
	d0 = Fn7102(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	if d0 != 0 {
		b4 = d0
		goto cb
	}
	gx = 0
	goto I
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
es:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g5 {
		cl = l2
		aL = d2
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g5 + 1
	cl = l2
	aL = d2
	goto aN
er:
	hc = hb + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hc
	f0 = l2
	f1 = hc
	goto bD
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	hg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hg {
		cG = l2
		ao = d6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hg + 1
	cG = l2
	ao = d6
	goto aK
ep:
	hk = hj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hk
	fy = l2
	fz = hk
	goto bU
ej:
	d9 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hl {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hl + 1
eE:
	hm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < hm {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = hm + 1
eF:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	ec = 2
	ed = b + 48
	hn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hn {
		b5 = ed
		b6 = ec
		goto aP
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ho
	if ho != 0 {
		b5 = ed
		b6 = ec
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	b5 = ed
	b6 = ec
	goto aP
cf:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	goto C
el:
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y == 0 {
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hH {
		goto ck
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hI
	if hI != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ck:
	sG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	el = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = el
	if el != 0 {
		goto eG
	}
	qP = 0
	goto bw
eH:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	hD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hD {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hD + 1
eI:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ej
	hE = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hE + 1
	goto ce
cd:
	if bh < 3 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sz = m.G1
	sA = m.G26
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = m.Env.PyErr_Format(m, sB, sz+99663, b)
	a = m.M
	goto w
ek:
	hA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hA == 2 {
		goto eH
	}
	bh = hA
	goto cd
eJ:
	if bh < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	hB = m.G1
	if bh != 0 {
		goto eK
	}
	hC = 20997
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hB + hC
	sD = m.G26
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hB+42843, b+16)
	a = m.M
	goto w
eK:
	hC = 100125
	goto eL
eG:
	hJ = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hJ
	if hJ == 0 {
		qP = 1
		goto bw
	}
	sH = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	sI = Fn7272(m, sH)
	a = m.M
	if !(0 <= sI) {
		f = l0
		g = l1
		e = b
		h = y
		i = 285
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		goto C
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		goto C
	}
	hM = y
	goto cf
eo:
	if hO == 0 {
		goto d3
	}
	Fn7084(m, l1, b+112, b+108, b+104)
	a = m.M
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[66])))
	hQ = Fn7083(m, sN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hQ
	if hQ == hP {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hR {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hR + 1
eM:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	hS = -2147483647
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[67])))
	bi = m.Env.PyObject_VectorcallMethod(m, sP, b+48, hS, ca)
	a = m.M
	Fn7063(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if bi == ca {
		ag = l0
		C = l1
		d = b
		L = c
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	sR = m.G23
	if sQ == sR {
		goto eN
	}
	cb = b + 52
	cc = hS
aS:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	sT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = 0
	Q = Fn7097(m, sT, cb, cc, hX)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7063(m, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hY {
		goto cl
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hZ
	if hZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cl:
	es = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h0 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < h0 {
		goto cm
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = h1
	if h1 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cm:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	if Q == h2 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[68])))
	ak = Fn7319(m, Q, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ak == 0 {
		cq = Q
		goto b8
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[69])))
	bj = Fn7319(m, Q, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	if bj == 0 {
		bp = Q
		aM = ak
		goto B
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	s0 = m.G23
	if sZ == s0 {
		goto eO
	}
	bl = 0
	cd = b + 52
	ce = -2147483648
aT:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s2 = Fn7097(m, s1, cd, ce, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s2
	Fn7063(m, bl)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < h8 {
		goto cn
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = h9
	if h9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cn:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ib == ia {
		bp = Q
		aM = ak
		goto B
	}
	ic = Fn7314(m, l0, ib, b+124)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	id = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < id {
		goto co
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ie
	if ie != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ic == 1 {
		goto eP
	}
	if ic != 0 {
		bp = Q
		aM = ak
		goto B
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ez = s3
	bm = Q
	eA = ak
	goto aO
eN:
	en = *(*int32)(unsafe.Add(a, uint32(em)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(em)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hT {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hT + 1
eQ:
	hU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hU + 1
eR:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	eq = 2
	er = b + 48
	hV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hV {
		cb = er
		cc = eq
		goto aS
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = hW
	if hW != 0 {
		cb = er
		cc = eq
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	cb = er
	cc = eq
	goto aS
eO:
	et = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h3 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = h3 + 1
eS:
	h4 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h4 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h4 + 1
eT:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	ev = 1
	ew = b + 48
	h5 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < h5 {
		bl = bk
		cd = ew
		ce = ev
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = h6
	if h6 != 0 {
		bl = bk
		cd = ew
		ce = ev
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	bl = bk
	cd = ew
	ce = ev
	goto aT
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s6
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto e
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	ij = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ij {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ij + 1
eU:
	cf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	ik = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ik {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ik + 1
eV:
	s9 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	il = W
	eC = cf
	eD = s9
	goto ec
ed:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto eW
	}
	td = m.G18
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_GivenExceptionMatches(m, ip, te)
	a = m.M
	if tf == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eW:
	iq = Fn7102(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iq
	if iq == 0 {
		goto ah
	}
	goto ef
eg:
	tj = m.Env.PyObject_GetAttr(m, eF, ir)
	a = m.M
	H = tj
	goto eh
ei:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tk = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	tl = m.G23
	if tk == tl {
		goto eX
	}
	z = 0
	ch = b + 48 | 4
	ci = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	tm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tp
	tq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[70])))
	if al == 0 {
		goto d5
	}
	ix = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ix {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ix + 1
eY:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ts = m.Env.PyObject_Vectorcall(m, tr, ch, ci, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ts
	if z == 0 {
		goto aV
	}
	iy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iy {
		goto aV
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iz
	if iz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	iA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iA {
		goto cp
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iB
	if iB != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cp:
	iC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iC {
		goto cq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iD
	if iD != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iE = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iE {
		goto cr
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = iF
	if iF != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cr:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	iG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iG {
		iH = aK
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iG + 1
	tt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iH = tt
eZ:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iH
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[71])))
	iI = m.Env.PyObject_VectorcallMethod(m, tv, b+48, int32(-2147483647), eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iI
	cj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cj == eM {
		eN = iI
		goto e0
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iJ {
		goto cs
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iK
	if iK != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cs:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eN = tw
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if eN != 0 {
		goto e1
	}
	nV = 296
	goto bO
eX:
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < it {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = it + 1
e2:
	iu = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < iu {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = iu + 1
e3:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	eJ = 3
	eK = b + 48
	iv = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iv {
		z = bo
		ch = eK
		ci = eJ
		goto aU
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = iw
	if iw != 0 {
		z = bo
		ch = eK
		ci = eJ
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = bo
	ch = eK
	ci = eJ
	goto aU
e1:
	iL = Fn7314(m, l0, eN, b+124)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iM {
		goto ct
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = iN
	if iN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ct:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iO
	if iL == 1 {
		goto e4
	}
	if iL != 0 {
		D = 296
		E = iO
		goto f
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cl = iR
	aL = eC
	goto aN
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = il
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eA
	tx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ty
	tz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = tz
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iP {
		goto aW
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iQ
	if iQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto e
d6:
	tD = m.Env.PyObject_SetAttr(m, eP, iS, cl)
	a = m.M
	iU = tD
	goto d7
d8:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iW {
		goto cu
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iX
	if iX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cu:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iY
	if aL == iY {
		goto aX
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iZ {
		goto aX
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = i0
	if i0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aX:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cm == i1 {
		goto aY
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i2 {
		goto aY
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i3
	if i3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aY:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i4
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cn == i4 {
		goto aZ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		goto aZ
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = i6
	if i6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	tE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = tE
	goto n
d4:
	if ji == 0 {
		goto dS
	}
	Fn7084(m, l1, b+104, b+108, b+112)
	a = m.M
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jj
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[66])))
	jk = Fn7083(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jk
	if jk == jj {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jl {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jl + 1
e5:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	jm = -2147483647
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[67])))
	bq = m.Env.PyObject_VectorcallMethod(m, tL, b+48, jm, cs)
	a = m.M
	Fn7063(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	if bq == cs {
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tM = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	tN = m.G23
	if tM == tN {
		goto e6
	}
	ct = b + 52
	cu = jm
a0:
	tO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	tP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jr = 0
	aN = Fn7097(m, tP, ct, cu, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7063(m, tQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < js {
		goto cv
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jt
	if jt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cv:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ju = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ju {
		goto cw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = jv
	if jv != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cw:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jw
	if aN == jw {
		goto c
	}
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[68])))
	am = Fn7319(m, aN, tS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		goto c
	}
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[69])))
	br = Fn7319(m, aN, tU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		aO = am
		goto A
	}
	tV = *(*int32)(unsafe.Add(a, uint32(br)+4))
	tW = m.G23
	if tV == tW {
		goto e7
	}
	bt = 0
	cv = b + 52
	cw = -2147483648
a1:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	tX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tY = Fn7097(m, tX, cv, cw, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tY
	Fn7063(m, bt)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jC {
		goto cx
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = jD
	if jD != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cx:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jF == jE {
		aO = am
		goto A
	}
	jG = Fn7314(m, l0, jF, b+124)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jH = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jH {
		goto cy
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = jI
	if jI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if jG == 1 {
		goto e8
	}
	if jG != 0 {
		aO = am
		goto A
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e4 = tZ
	bu = aN
	e5 = am
	goto aM
e6:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jn {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jn + 1
e9:
	jo = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jo {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jo + 1
fa:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eV = 2
	eW = b + 48
	jp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jp {
		ct = eW
		cu = eV
		goto a0
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = jq
	if jq != 0 {
		ct = eW
		cu = eV
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	ct = eW
	cu = eV
	goto a0
e7:
	eY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jx {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jx + 1
fb:
	jy = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jy {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jy + 1
fc:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	e0 = 1
	e1 = b + 48
	jz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jz {
		bt = bs
		cv = e1
		cw = e0
		goto a1
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jA
	if jA != 0 {
		bt = bs
		cv = e1
		cw = e0
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	bt = bs
	cv = e1
	cw = e0
	goto a1
e8:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t2
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto e
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	jM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jM {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jM + 1
fd:
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jN {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = jN + 1
fe:
	t5 = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	jO = X
	w = e7
	e8 = t5
	goto d0
d1:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS == 0 {
		goto cz
	}
	t9 = m.G18
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, jS, ua)
	a = m.M
	if ub != 0 {
		goto ff
	}
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jT
	r = jT
	p = w
	B = 304
	goto d
cz:
	jU = Fn7102(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jU
	if jU != 0 {
		goto b4
	}
	r = 0
	p = w
	B = 304
	goto d
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
dT:
	fb = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < jY {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = jY + 1
fg:
	jZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < jZ {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = jZ + 1
fh:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fc
	fe = 1
	ff = b + 48
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < j0 {
		cz = ff
		cA = fe
		goto aL
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = j1
	if j1 != 0 {
		cz = ff
		cA = fe
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	cz = ff
	cA = fe
	goto aL
dU:
	um = m.Env.PyObject_SetAttr(m, fh, j5, an)
	a = m.M
	j7 = um
	goto dV
dW:
	j9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j9 {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ka
	if ka != 0 {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = l0
	a5 = l1
	x = b
	a6 = c
	goto i
dP:
	uq = m.Env.PyObject_GetAttr(m, fi, kb)
	a = m.M
	I = uq
	goto dQ
dR:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ur = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	us = m.G23
	if ur == us {
		goto fi
	}
	A = 0
	cC = b + 48 | 4
	cD = -2147483646
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	ut = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uv
	uw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	if Y == 0 {
		goto dL
	}
	kh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kh {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kh + 1
fj:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+116))
	uy = m.Env.PyObject_Vectorcall(m, ux, cC, cD, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uy
	if A == 0 {
		goto a3
	}
	ki = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ki {
		goto a3
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kj
	if kj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kk {
		goto cA
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kl
	if kl != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cA:
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < km {
		goto cB
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kn
	if kn != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	fo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kp {
		goto cC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kq
	if kq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ != 0 {
		goto fk
	}
	r = ko
	p = w
	B = 304
	goto d
fi:
	aP = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kd {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = kd + 1
fl:
	ke = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ke {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = ke + 1
fm:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fk
	fm = 3
	fn = b + 48
	kf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kf {
		A = aP
		cC = fn
		cD = fm
		goto a2
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kg
	if kg != 0 {
		A = aP
		cC = fn
		cD = fm
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	A = aP
	cC = fn
	cD = fm
	goto a2
fk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	kr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kr {
		ks = aQ
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kr + 1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ks = uz
fn:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[71])))
	kt = m.Env.PyObject_VectorcallMethod(m, uB, b+48, int32(-2147483647), fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kt
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == fp {
		fq = kt
		goto fo
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ku {
		goto cD
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kv
	if kv != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cD:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fq = uC
fo:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fr
	kw = 310
	if fq == fr {
		r = fr
		p = w
		B = kw
		goto d
	}
	kx = Fn7314(m, l0, fq, b+124)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ky = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ky {
		goto cE
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = kz
	if kz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cE:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kA
	if kx == 1 {
		goto fp
	}
	if kx != 0 {
		r = kA
		p = w
		B = kw
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cG = kB
	ao = w
	goto aK
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jO
	uD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = uF
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cF == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kC {
		goto a4
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kD
	if kD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto e
dM:
	uJ = m.Env.PyObject_SetAttr(m, ft, kE, cG)
	a = m.M
	kG = uJ
	goto dN
dO:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kI = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < kI {
		goto cF
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = kJ
	if kJ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cF:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	if ao == kK {
		goto a5
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kL {
		goto a5
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kM
	if kM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cH == 0 {
		goto a6
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kN {
		goto a6
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kO
	if kO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a6:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kP
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cI == kP {
		goto a7
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kQ {
		goto a7
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kR
	if kR != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto r
dJ:
	uO = m.G1
	uP = m.Env.Py_EnterRecursiveCall(m, uO+10430)
	a = m.M
	if uP != 0 {
		goto cG
	}
	k8 = m.T0[k7].(func(*base.Module, int32, int32, int32) int32)(m, aS, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k8 != 0 {
		Z = k8
		goto b0
	}
	uQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if uQ != 0 {
		goto cG
	}
	uR = m.G1
	uS = m.G19
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	m.Env.PyErr_SetString(m, uT, uR+41256)
	a = m.M
cG:
	Z = 0
	goto b0
dK:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = uZ
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u0
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lg
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lg
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto e
dH:
	u6 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	fw = u6
	goto dI
dE:
	vf = m.G1
	vg = m.Env.Py_EnterRecursiveCall(m, vf+10430)
	a = m.M
	if vg != 0 {
		goto cH
	}
	lJ = m.T0[lI].(func(*base.Module, int32, int32, int32) int32)(m, aq, lH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lJ != 0 {
		ab = lJ
		goto bV
	}
	vh = m.Env.PyErr_Occurred(m)
	a = m.M
	if vh != 0 {
		goto cH
	}
	vi = m.G1
	vj = m.G19
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	m.Env.PyErr_SetString(m, vk, vi+41256)
	a = m.M
cH:
	ab = 0
	goto bV
dF:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	vm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vm
	vn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = vo
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cT == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lR {
		goto a8
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lS
	if lS != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	P = b
	goto e
dz:
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi == 0 {
		goto cI
	}
	vr = m.G18
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, mi, vs)
	a = m.M
	if vt != 0 {
		goto fq
	}
	ac = l1
	ax = 311
	goto as
cI:
	mj = Fn7102(m, fB)
	a = m.M
	if mj != 0 {
		n = mj
		goto bP
	}
	ac = l1
	ax = 311
	goto as
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
ao:
	vG = m.Env.PyErr_GivenExceptionMatches(m, k, n)
	a = m.M
	c5 = vG
	goto an
bQ:
	if mk&67108864 == 0 {
		goto ao
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= fG {
		goto fr
	}
	fM = 0
cJ:
	c5 = fM
	goto an
q:
	mq = bx
	goto dC
dA:
	fF = k
fs:
	if fF == 0 {
		goto ft
	}
	mp = *(*int32)(unsafe.Add(a, uint32(fF)+128))
	if mp != n {
		fF = mp
		goto fs
	}
	bx = ml
	goto q
dB:
	fD = fC + 16
	fE = mm + -1
fu:
	mn = *(*int32)(unsafe.Add(a, uint32(fD)))
	mo = base.B2i32(mn == n)
	if mn == n {
		bx = mo
		goto q
	}
	if fE != 0 {
		fD = fD + 4
		fE = fE + -1
		goto fu
	}
	bx = mo
	goto q
ft:
	vz = m.G21
	bx = base.B2i32(n == vz)
	goto q
fr:
	fH = n + 16
	mr = fG
fv:
	vA = *(*int32)(unsafe.Add(a, uint32(fH)))
	if k == vA {
		goto fw
	}
	ms = mr + -1
	if ms != 0 {
		fH = fH + 4
		mr = ms
		goto fv
	}
	fI = 0
fx:
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+fI<<2)))
	vB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+84))
	if -1 < vC {
		goto s
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if vD&64 == 0 {
		goto s
	}
	c4 = 1
	if k == aU {
		by = c4
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fJ == 0 {
		goto fy
	}
	mt = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	if mt < 1 {
		goto s
	}
	fK = fJ + 16
	mu = mt
fz:
	vE = *(*int32)(unsafe.Add(a, uint32(fK)))
	if vE == aU {
		by = c4
		goto t
	}
	mv = mu + -1
	if mv == 0 {
		goto s
	}
	fK = fK + 4
	mu = mv
	goto fz
fw:
	fM = 1
	goto cJ
t:
	fM = by
	goto cJ
fA:
	by = 0
	goto t
s:
	mx = fI + 1
	if mx != fG {
		fI = mx
		goto fx
	}
	goto fA
fy:
	fL = k
fB:
	if fL == 0 {
		goto fC
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fL)+128))
	if mw != aU {
		fL = mw
		goto fB
	}
	by = c4
	goto t
fC:
	vF = m.G21
	if aU == vF {
		by = c4
		goto t
	}
	goto s
dD:
	mG = m.G1
	Fn7086(m, mG+39724, 303, mG+964)
	a = m.M
	Fn7087(m, l1, b+120, b+116, b+80)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mH = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mH {
		mI = fO
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mH + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mI = vJ
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mI
	vK = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[73])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vL = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if mK == 0 {
		goto fE
	}
	vM = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, fP, mJ)
	a = m.M
	ar = vM
fF:
	mL = 312
	if ar != 0 {
		goto fG
	}
	av = mL
	aw = 0
k:
	na = 0
	nb = av
	nc = aw
fH:
	nd = na
	ne = nb
	nf = 0
	ng = nc
fI:
	bB = 0
	bC = nd
	nh = ne
	bD = nf
	bE = ng
fJ:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	if bE == aY {
		goto a9
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ni {
		goto a9
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nj
	if nj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a9:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nk
	if bD == nk {
		goto ba
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < nl {
		goto ba
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = nm
	if nm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ba:
	if bC == 0 {
		goto bb
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nn {
		goto bb
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = no
	if no != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bb:
	if bB == 0 {
		goto bc
	}
	np = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < np {
		goto bc
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nq
	if nq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bc:
	nr = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	T = *(*int32)(unsafe.Add(a, uint32(nr)))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nr))) = v0
	if T == 0 {
		goto fK
	}
	v1 = m.G5
	if T != v1 {
		goto fL
	}
fK:
	ns = 0
	if T == ns {
		goto bd
	}
	nt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nt {
		goto bd
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nu
	if nu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	nx = 0
	aZ = nx
	bG = nx
	fV = ns
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fV
	Fn7087(m, aX, b+76, b+88, b+92)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ny = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ny {
		goto cK
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = nz
	if nz != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cK:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	db = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = fV
	if db == nA {
		goto be
	}
	nC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nC {
		goto be
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nD
	if nD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
be:
	if bG == 0 {
		goto bf
	}
	nE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nE {
		goto bf
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nF
	if nF != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bf:
	if aZ == 0 {
		goto bg
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nG {
		goto bg
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nH
	if nH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dd == 0 {
		goto cL
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if v2 == a0 {
		goto cL
	}
	v3 = m.Env.PyException_SetTraceback(m, dd, a0)
	a = m.M
cL:
	de = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = dd
	if de == 0 {
		goto bh
	}
	nI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nI {
		goto bh
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nJ
	if nJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bh:
	if dc == 0 {
		goto bi
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nK {
		goto bi
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nL
	if nL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	if a0 == 0 {
		goto bj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nM {
		goto bj
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nN
	if nN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	ac = aX
	ax = nh
	goto as
fE:
	vN = m.Env.PyObject_GetAttr(m, fP, mJ)
	a = m.M
	ar = vN
	goto fF
fG:
	mM = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[74])))
	mN = m.Env.PySequence_Contains(m, ar, vP)
	a = m.M
	if !(mM <= mN) {
		mO = 0
		bB = ar
		bC = mM
		nh = mL
		bD = mO
		bE = mO
		goto fJ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mP {
		goto cM
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mQ
	if mQ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cM:
	if mN != 1 {
		goto fN
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	as = 313
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[75])))
	S = Fn7083(m, vR)
	a = m.M
	if S == c8 {
		av = as
		aw = c8
		goto k
	}
	vS = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[76])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vT = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if mS == 0 {
		goto fO
	}
	vU = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, fQ, mR)
	a = m.M
	at = vU
fP:
	if at == 0 {
		na = S
		nb = as
		nc = c8
		goto fH
	}
	vW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	vX = m.G23
	if vW == vX {
		goto fQ
	}
	mX = b + 52
	aW = S
	mY = -2147483648
	da = 0
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	mZ = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	au = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[78])))
	if au == 0 {
		nd = aW
		ne = as
		nf = at
		ng = da
		goto fI
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m0 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = m0 + 1
fS:
	bz = m.Env.PyObject_Vectorcall(m, aW, mX, mY, au)
	a = m.M
	Fn7063(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m1 {
		goto cN
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m2
	if m2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cN:
	m3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m3 {
		goto cO
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = m4
	if m4 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cO:
	m5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m5 {
		goto cP
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m6
	if m6 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cP:
	bA = 0
	if bz == bA {
		av = as
		aw = bA
		goto k
	}
	m7 = 0
	Fn7136(m, bz, m7, m7)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m8 {
		av = as
		aw = bA
		goto k
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = m9
	if m9 != 0 {
		av = as
		aw = bA
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	av = as
	aw = bA
	goto k
fN:
	fS = 0
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn7136(m, vZ, fS, fS)
	a = m.M
	av = 314
	aw = fS
	goto k
fO:
	vV = m.Env.PyObject_GetAttr(m, fQ, mR)
	a = m.M
	at = vV
	goto fP
fQ:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	fR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = mT + 1
fT:
	mU = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = mU + 1
fU:
	mV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mV {
		goto cQ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mW
	if mW != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cQ:
	mX = b + 48
	aW = fR
	mY = 1
	da = c9
	goto fR
fL:
	fT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nv {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nv + 1
fV:
	bF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bF != 0 {
		goto fW
	}
	fU = 0
cR:
	aZ = fU
	bG = fT
	fV = T
	goto fM
fW:
	nw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nw {
		fU = bF
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = nw + 1
	fU = bF
	goto cR
dw:
	v9 = m.G1
	wa = m.Env.Py_EnterRecursiveCall(m, v9+10430)
	a = m.M
	if wa != 0 {
		goto cS
	}
	n5 = m.T0[n4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if n5 != 0 {
		ay = n5
		goto bK
	}
	wb = m.Env.PyErr_Occurred(m)
	a = m.M
	if wb != 0 {
		goto cS
	}
	wc = m.G1
	wd = m.G19
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	m.Env.PyErr_SetString(m, we, wc+41256)
	a = m.M
cS:
	ay = 0
	goto bK
dx:
	wg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wh
	wi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = wj
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = oe
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fX
	wk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = wm
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = oe
	wn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = wn
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto e
du:
	ws = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	fY = ws
	goto dv
dr:
	wD = m.G1
	wE = m.Env.Py_EnterRecursiveCall(m, wD+10430)
	a = m.M
	if wE != 0 {
		goto cT
	}
	oH = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, F, oF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oH != 0 {
		ae = oH
		goto bE
	}
	wF = m.Env.PyErr_Occurred(m)
	a = m.M
	if wF != 0 {
		goto cT
	}
	wG = m.G1
	wH = m.G19
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	m.Env.PyErr_SetString(m, wI, wG+41256)
	a = m.M
cT:
	ae = 0
	goto bE
ds:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	wK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wK
	wL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wM
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dp == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oP {
		goto bk
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oQ
	if oQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto e
dq:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe == 0 {
		goto cU
	}
	wP = m.G18
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = m.Env.PyErr_GivenExceptionMatches(m, pe, wQ)
	a = m.M
	if wR != 0 {
		goto fX
	}
	ah = C
	aD = 297
	goto x
cU:
	pf = Fn7102(m, f3)
	a = m.M
	if pf != 0 {
		o = pf
		goto L
	}
	ah = C
	aD = 297
	goto x
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cU
dm:
	wV = m.Env.PyObject_GetAttr(m, f4, pg)
	a = m.M
	dz = wV
	goto dn
do:
	dA = *(*int32)(unsafe.Add(a, uint32(x)+124))
	*(*int32)(unsafe.Add(a, uint32(x)+124)) = dz
	if dA == 0 {
		aG = N
		be = x
		goto h
	}
	pi = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pi {
		aG = N
		be = x
		goto h
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pj
	if pj != 0 {
		aG = N
		be = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	aG = N
	be = x
	goto h
N:
	w8 = m.Env.PyErr_GivenExceptionMatches(m, l, o)
	a = m.M
	dC = w8
	goto M
by:
	if pk&67108864 == 0 {
		goto N
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= f9 {
		goto fY
	}
	gf = 0
cV:
	dC = gf
	goto M
l:
	pq = bN
	goto dk
di:
	f8 = l
fZ:
	if f8 == 0 {
		goto f0
	}
	pp = *(*int32)(unsafe.Add(a, uint32(f8)+128))
	if pp != o {
		f8 = pp
		goto fZ
	}
	bN = pl
	goto l
dj:
	f6 = f5 + 16
	f7 = pm + -1
f1:
	pn = *(*int32)(unsafe.Add(a, uint32(f6)))
	po = base.B2i32(pn == o)
	if pn == o {
		bN = po
		goto l
	}
	if f7 != 0 {
		f6 = f6 + 4
		f7 = f7 + -1
		goto f1
	}
	bN = po
	goto l
f0:
	w1 = m.G21
	bN = base.B2i32(o == w1)
	goto l
fY:
	ga = o + 16
	pr = f9
f2:
	w2 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if l == w2 {
		goto f3
	}
	ps = pr + -1
	if ps != 0 {
		ga = ga + 4
		pr = ps
		goto f2
	}
	gb = 0
f4:
	a7 = *(*int32)(unsafe.Add(a, uint32(o+16+gb<<2)))
	w3 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+84))
	if -1 < w4 {
		goto u
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if w5&64 == 0 {
		goto u
	}
	dB = 1
	if l == a7 {
		bO = dB
		goto v
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if gc == 0 {
		goto f5
	}
	pt = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if pt < 1 {
		goto u
	}
	gd = gc + 16
	pu = pt
f6:
	w6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if w6 == a7 {
		bO = dB
		goto v
	}
	pv = pu + -1
	if pv == 0 {
		goto u
	}
	gd = gd + 4
	pu = pv
	goto f6
f3:
	gf = 1
	goto cV
v:
	gf = bO
	goto cV
f7:
	bO = 0
	goto v
u:
	px = gb + 1
	if px != f9 {
		gb = px
		goto f4
	}
	goto f7
f5:
	ge = l
f8:
	if ge == 0 {
		goto f9
	}
	pw = *(*int32)(unsafe.Add(a, uint32(ge)+128))
	if pw != a7 {
		ge = pw
		goto f8
	}
	bO = dB
	goto v
f9:
	w7 = m.G21
	if a7 == w7 {
		bO = dB
		goto v
	}
	goto u
dl:
	pG = m.G1
	Fn7086(m, pG+39724, 288, pG+964)
	a = m.M
	Fn7087(m, C, d+116, d+120, d+100)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(d)+120))
	pH = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pH {
		pI = gh
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = pH + 1
	xb = *(*int32)(unsafe.Add(a, uint32(d)+120))
	pI = xb
ga:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = pI
	xc = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[73])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+44))
	xd = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if pK == 0 {
		goto gb
	}
	xe = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, gi, pJ)
	a = m.M
	aA = xe
gc:
	pL = 298
	if aA != 0 {
		goto gd
	}
	bT = 0
	bU = pL
D:
	gn = 0
	gp = bT
	gq = bU
cW:
	bV = gn
	bW = gp
	qb = gq
	bX = 0
ge:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ba
	if bX == ba {
		goto bl
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qc {
		goto bl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = qd
	if qd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dH == 0 {
		goto bm
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qe {
		goto bm
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qf
	if qf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bm:
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = qg
	if bW == qg {
		goto bn
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qh {
		goto bn
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qi
	if qi != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bn:
	if bV == 0 {
		goto bo
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qj {
		goto bo
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qk
	if qk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bo:
	ql = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	V = *(*int32)(unsafe.Add(a, uint32(ql)))
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(ql))) = gr
	if V == gr {
		goto gf
	}
	xs = m.G5
	if V != xs {
		goto gg
	}
gf:
	if V == 0 {
		goto bp
	}
	qm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qm {
		goto bp
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qn
	if qn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	qq = 0
	bb = qq
	bc = qq
	qr = gr
gh:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bc
	Fn7087(m, a9, d+96, d+84, d+88)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(L)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < qs {
		goto cX
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = qt
	if qt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cX:
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qr
	if dI == qu {
		goto bq
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qw {
		goto bq
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qx
	if qx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bq:
	if bc == 0 {
		goto br
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < qy {
		goto br
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = qz
	if qz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
br:
	if bb == 0 {
		goto bs
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qA {
		goto bs
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qB
	if qB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bs:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+88))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if dK == 0 {
		goto cY
	}
	xt = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if xt == bd {
		goto cY
	}
	xu = m.Env.PyException_SetTraceback(m, dK, bd)
	a = m.M
cY:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = dK
	if dL == 0 {
		goto bt
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < qC {
		goto bt
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = qD
	if qD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bt:
	if dJ == 0 {
		goto bu
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qE {
		goto bu
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qF
	if qF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bu:
	if bd == 0 {
		goto bv
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qG {
		goto bv
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qH
	if qH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bv:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bZ
	ah = a9
	aD = qb
	goto x
gb:
	xf = m.Env.PyObject_GetAttr(m, gi, pJ)
	a = m.M
	aA = xf
	goto gc
cZ:
	gn = pQ
	gp = 0
	gq = bP
	goto cW
gd:
	pM = 0
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[74])))
	pN = m.Env.PySequence_Contains(m, aA, xh)
	a = m.M
	if pN < pM {
		gn = aA
		gp = pM
		gq = pL
		goto cW
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pO {
		goto c0
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pP
	if pP != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c0:
	if pN != 1 {
		goto gi
	}
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[75])))
	U = Fn7083(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = U
	pQ = 0
	bP = 299
	if U == pQ {
		goto cZ
	}
	xk = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[76])))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	xl = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(xl)+72))
	if pS == 0 {
		goto gj
	}
	xm = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, gj, pR)
	a = m.M
	aB = xm
gk:
	if aB == 0 {
		goto cZ
	}
	xo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	xp = m.G23
	if xo == xp {
		goto gl
	}
	bQ = U
	dG = 0
	pX = -2147483648
	pY = d + 52
gm:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aB
	pZ = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = xq
	aC = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[78])))
	if aC == 0 {
		p7 = aB
		p8 = dG
		goto gn
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < p0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = p0 + 1
gp:
	bR = m.Env.PyObject_Vectorcall(m, bQ, pY, pX, aC)
	a = m.M
	Fn7063(m, dG)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < p1 {
		goto c1
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = p2
	if p2 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c1:
	p3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < p3 {
		goto c2
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = p4
	if p4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
c2:
	p5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < p5 {
		goto c3
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = p6
	if p6 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c3:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gl
	if bR != 0 {
		goto gq
	}
	p7 = gl
	p8 = gl
gn:
	bV = 0
	bW = p7
	qb = bP
	bX = p8
	goto ge
gi:
	gm = 0
	xr = *(*int32)(unsafe.Add(a, uint32(L)+20))
	Fn7136(m, xr, gm, gm)
	a = m.M
	bT = gm
	bU = 300
	goto D
gj:
	xn = m.Env.PyObject_GetAttr(m, gj, pR)
	a = m.M
	aB = xn
	goto gk
gl:
	dF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(U)+12))
	pT = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pT {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = pT + 1
gr:
	pU = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pU {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = pU + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dF
	pV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pV {
		goto c4
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pW
	if pW != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c4:
	bQ = dF
	dG = gk
	pX = 1
	pY = d + 48
	goto gm
gq:
	bS = 0
	Fn7136(m, bR, bS, bS)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < p9 {
		bT = bS
		bU = bP
		goto D
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qa
	if qa != 0 {
		bT = bS
		bU = bP
		goto D
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bT = bS
	bU = bP
	goto D
gg:
	gs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < qo {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = qo + 1
gt:
	bY = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bY != 0 {
		goto gu
	}
	gt = 0
c5:
	bb = gt
	bc = gs
	qr = V
	goto gh
gu:
	qp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qp {
		gt = bY
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = qp + 1
	gt = bY
	goto c5
dg:
	qV = 100125
	goto dh
}
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8109(m, a3)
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
	Fn8220(m)
	a = m.M
	Fn8095(m, qH+51860, o, qH+1770)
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
	wq = m.G66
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
	ws = Fn8227(m, aT, aF)
	a = m.M
	fD = ws
aB:
	if fD == 0 {
		goto L
	}
K:
	cN = m.G1
	Fn8095(m, cN+51826, 123, cN+1770)
	a = m.M
	Fn8222(m, l1, b+184, b+176, b+180)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[79])))
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[80])))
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
	wG = m.G23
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
	wH = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wH
	aV = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[82])))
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
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[83])))
	aA = Fn8087(m, vO)
	a = m.M
	if aA == nb {
		nQ = cD
		nR = fg
		goto aE
	}
	vP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	vQ = m.G23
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
	bQ = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[84])))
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
	vH = m.G23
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
	vL = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vL
	aR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[86])))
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
	Fn8075(m, 0)
	a = m.M
	a3 = l0
	bj = b
	goto l
T:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[79])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[80])))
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
	vB = m.G23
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
	vD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vD
	bO = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[82])))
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
	uH = m.G32
	if li == uH {
		goto di
	}
	uI = m.G31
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
	u1 = m.G9
	if bJ == u1 {
		goto aW
	}
	u2 = m.G10
	if bJ == u2 {
		goto aW
	}
	u3 = m.G5
	if bJ != u3 {
		goto dm
	}
aW:
	u4 = m.G9
	lV = base.B2i32(bJ == u4)
dn:
	if lV == 0 {
		goto T
	}
	lW = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[79])))
	eP = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[87])))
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
	l3 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[88])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[89])))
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
	un = m.G9
	if G == un {
		goto aX
	}
	uo = m.G10
	if G == uo {
		goto aX
	}
	up = m.G5
	if G != up {
		goto dw
	}
aX:
	uq = m.G9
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
	ur = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[79])))
	ev = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[90])))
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
	kY = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[91])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[92])))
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
	uF = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[94])))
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
	ld = Fn8219(m, l0, ba, b+188)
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
	ts = m.G32
	if jA == ts {
		goto dF
	}
	tt = m.G31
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
	tM = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[79])))
	ej = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[87])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[88])))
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
	r8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[79])))
	dD = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[87])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[88])))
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
	rM = m.G32
	if hx == rM {
		goto dX
	}
	rN = m.G31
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
	r4 = m.G9
	if bq == r4 {
		goto be
	}
	r5 = m.G10
	if bq == r5 {
		goto be
	}
	r6 = m.G5
	if bq != r6 {
		goto d1
	}
be:
	r7 = m.G9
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
	rv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[79])))
	dp = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[90])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[91])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[95])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[80])))
	L = Fn8087(m, rj)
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
	q1 = m.G9
	if V == q1 {
		goto bk
	}
	q2 = m.G10
	if V == q2 {
		goto bk
	}
	q3 = m.G5
	if V != q3 {
		goto ee
	}
bk:
	q4 = m.G9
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
	m.Env.PyErr_SetString(m, qP, qN+54604)
	a = m.M
	d = c6
	e = gi
	goto a
eg:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gj = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	qQ = m.G11
	qR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[96])))
	if gj == qQ {
		goto eh
	}
	qS = m.G33
	if gj != qS {
		goto ei
	}
eh:
	qT = Fn8217(m, c7, gk)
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
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[97])))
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
	qX = m.G34
	if c8 == qX {
		goto x
	}
	qY = m.G12
	if c8 != qY {
		goto em
	}
	if y != bk {
		goto x
	}
	aN = y
	goto q
em:
	qZ = m.G14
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
	rc = m.G9
	if X == rc {
		goto bn
	}
	rd = m.G10
	if X == rd {
		goto bn
	}
	re = m.G5
	if X != re {
		goto en
	}
bn:
	rf = m.G9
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
	q8 = m.G34
	if de == q8 {
		goto w
	}
	q9 = m.G12
	if de != q9 {
		goto ep
	}
	if W != bl {
		goto w
	}
	goto bm
ep:
	ra = m.G14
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
	rk = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[98])))
	rl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[99])))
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
	ro = m.G23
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
	rp = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rp
	bm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[101])))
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
	Fn8075(m, cf)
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
	Fn8131(m, gX, dk, dk)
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
	rx = m.G18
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
	dq = Fn8098(m, dp)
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
	hh = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[92])))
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
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[94])))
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
	hr = Fn8219(m, l0, hq, b+188)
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
	rQ = m.G26
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_Format(m, rR, rP+99663, b+96)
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
	hF = 20997
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hE + hF
	rT = m.G26
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, hE+42843, b+112)
	a = m.M
	r = A
	s = dv
	t = B
	u = C
	goto f
eI:
	hF = 100125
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
	rX = Fn8203(m)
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
	hS = 20997
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hR + hS
	rY = m.G26
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, hR+42843, b+128)
	a = m.M
	r = A
	s = hQ
	t = B
	u = C
	goto f
eL:
	r1 = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	r2 = Fn8205(m, r1)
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
	hS = 100125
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
	sA = m.G9
	if bt == sA {
		goto bC
	}
	sB = m.G10
	if bt == sB {
		goto bC
	}
	sC = m.G5
	if bt != sC {
		goto eO
	}
bC:
	sD = m.G9
	iF = base.B2i32(bt == sD)
eP:
	if iF == 0 {
		goto p
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[87])))
	bu = Fn8087(m, sF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	if bu == 0 {
		goto aD
	}
	sG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[102])))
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
	sa = m.G18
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
	dF = Fn8098(m, dD)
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
	id = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[103])))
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
	sm = m.G23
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
	sp = Fn8101(m, bs, ik, il)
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
	sq = m.G9
	if Y == sq {
		goto bH
	}
	sr = m.G10
	if Y == sr {
		goto bH
	}
	ss = m.G5
	if Y != ss {
		goto eZ
	}
bH:
	st = m.G9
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
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[104])))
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
	Fn8075(m, sz)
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
	iL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[103])))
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
	sP = m.G23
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
	P = Fn8101(m, sR, cm, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	Fn8075(m, bw)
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
	sS = m.G9
	if P == sS {
		goto bO
	}
	sT = m.G10
	if P == sT {
		goto bO
	}
	sU = m.G5
	if P != sU {
		goto e8
	}
bO:
	sV = m.G9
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
	i1 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[89])))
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
	s0 = m.G9
	if F == s0 {
		goto bQ
	}
	s1 = m.G10
	if F == s1 {
		goto bQ
	}
	s2 = m.G5
	if F != s2 {
		goto fc
	}
bQ:
	s3 = m.G9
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
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[105])))
	bx = Fn8087(m, s5)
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
	i8 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[106])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tc
	td = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[108])))
	jg = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, td, b+144, int32(-2147483645), jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	te = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8075(m, te)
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
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[90])))
	by = Fn8087(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	if by == d3 {
		nP = d3
		goto aF
	}
	th = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[91])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[92])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[94])))
	a8 = m.Env.PyObject_VectorcallMethod(m, tr, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	Fn8075(m, bz)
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
	jv = Fn8219(m, l0, a8, b+188)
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
	Fn8119(m, l0+16)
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
	tD = Fn8203(m)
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
	jW = 20997
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jV + jW
	tE = m.G26
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, jV+42843, b+80)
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
	tw = m.G26
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, tv+99663, b+48)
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
	jJ = 20997
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jI + jJ
	tz = m.G26
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_Format(m, tA, jI+42843, b+64)
	a = m.M
	d = eb
	e = jH
	goto a
fz:
	jJ = 100125
	goto fA
ft:
	jX = 0
	tH = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	tI = Fn8205(m, tH)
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
	jW = 100125
	goto fv
dL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto b0
	}
	tO = m.G18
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
	el = Fn8098(m, ej)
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
	ke = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[103])))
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
	t0 = m.G23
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
	t3 = Fn8101(m, bC, kk, kl)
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
	t4 = m.G9
	if aa == t4 {
		goto b4
	}
	t5 = m.G10
	if aa == t5 {
		goto b4
	}
	t6 = m.G5
	if aa != t6 {
		goto fH
	}
b4:
	t7 = m.G9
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
	t8 = m.G11
	t9 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[106])))
	if kz == t8 {
		goto fJ
	}
	ua = m.G33
	if kz != ua {
		goto fK
	}
fJ:
	ub = Fn8217(m, es, kA)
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
	ud = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[110])))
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
	uf = m.G9
	if R == uf {
		goto b9
	}
	ug = m.G10
	if R == ug {
		goto b9
	}
	uh = m.G5
	if R != uh {
		goto fQ
	}
b9:
	ui = m.G9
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
	ut = m.G18
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = m.Env.PyErr_GivenExceptionMatches(m, kW, uu)
	a = m.M
	if uv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fR:
	kX = Fn8098(m, ev)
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
	Fn8119(m, l0+16)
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
	uL = m.G26
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, uK+99663, b)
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
	lr = 20997
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lq + lr
	uO = m.G26
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, lq+42843, b+16)
	a = m.M
	d = eD
	e = lp
	goto a
fW:
	lr = 100125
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
	uT = Fn8203(m)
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
	lF = 20997
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lE + lF
	uU = m.G26
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, lE+42843, b+32)
	a = m.M
	d = eL
	e = lD
	goto a
fZ:
	lG = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uY = m.T0[eI].(func(*base.Module, int32) int32)(m, uX)
	a = m.M
	uZ = Fn8205(m, uY)
	a = m.M
	if lG <= uZ {
		goto f2
	}
	al = lG
	am = bG
	an = 155
	goto g
f0:
	lF = 100125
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
	u7 = m.G18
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
	eQ = Fn8098(m, eP)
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
	l8 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[103])))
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
	vj = m.G23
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
	S = Fn8101(m, vl, cw, cx)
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
	vm = m.G9
	if S == vm {
		goto ch
	}
	vn = m.G10
	if S == vn {
		goto ch
	}
	vo = m.G5
	if S != vo {
		goto ga
	}
ch:
	vp = m.G9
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
	vq = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[79])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[111])))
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
	vs = m.G18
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
	e3 = Fn8098(m, e2)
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
	vx = m.G18
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_GivenExceptionMatches(m, mz, vy)
	a = m.M
	if vz == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	mA = Fn8098(m, e4)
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
	Fn8131(m, bP, e8, e8)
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
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[104])))
	fy = m.Env.PyObject_VectorcallMethod(m, wn, b+144, int32(-2147483644), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	wo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8075(m, wo)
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
	Fn8075(m, vV)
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
	np = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[106])))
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
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[109])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[112])))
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
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[113])))
	fl = m.Env.PyObject_VectorcallMethod(m, v7, b+144, int32(-2147483647), nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	Fn8075(m, H)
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
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[114])))
	bS = Fn8087(m, v9)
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
	wb = m.G23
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
	aS = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[115])))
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
	Fn8075(m, wg)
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
	Fn8075(m, wh)
	a = m.M
	a3 = l0
	bj = b
	goto l
gl:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fy
	Fn8075(m, wp)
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
	wI = m.G54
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
	wK = Fn8227(m, aW, aG)
	a = m.M
	fL = wK
cy:
	if fL == 0 {
		goto ao
	}
an:
	oz = m.G1
	Fn8095(m, oz+51826, 123, oz+1770)
	a = m.M
	Fn8222(m, l1, b+180, b+176, b+184)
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
	oB = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[116])))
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
	wX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[79])))
	fN = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[116])))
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
	oH = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[117])))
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
	Fn8222(m, bh, b+172, b+168, b+164)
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
	wy = m.G21
	fD = base.B2i32(aF == wy)
	goto aB
c1:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto gQ
	}
	wC = m.G18
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, oa, wD)
	a = m.M
	if wE == 0 {
		goto cx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	ob = Fn8098(m, fE)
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
	Fn8131(m, bV, oq, oq)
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
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[80])))
	aK = Fn8087(m, xZ)
	a = m.M
	if aK == 0 {
		pR = b3
		goto cz
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	x1 = m.G23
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
	x2 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x2
	aZ = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[82])))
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
	Fn8075(m, cU)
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
	xJ = m.G26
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
	xL = Fn8227(m, aI, T)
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
	Fn8095(m, f1+51826, 123, f1+1770)
	a = m.M
	Fn8222(m, l1, b+184, b+176, b+180)
	a = m.M
	be = 134
	xS = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[80])))
	aJ = Fn8087(m, xS)
	a = m.M
	if aJ == 0 {
		v = l1
		w = aE
		x = be
		goto d
	}
	xT = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	xU = m.G23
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
	xV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xV
	aY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[82])))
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
	Fn8075(m, cT)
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
	Fn8131(m, b1, ps, ps)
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
	wQ = m.G21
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
	wZ = m.G18
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, oF, w0)
	a = m.M
	if w1 == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ha:
	oG = Fn8098(m, fN)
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
	w6 = m.G34
	if bY != w6 {
		goto hb
	}
	oL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w7 = m.G34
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
	xf = m.G12
	if bY != xf {
		goto he
	}
	if g == f {
		k = 1
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xg = m.G12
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
	w8 = m.G12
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
	xa = m.G9
	if ag == xa {
		goto cP
	}
	xb = m.G10
	if ag == xb {
		goto cP
	}
	xc = m.G5
	if ag != xc {
		goto ho
	}
cP:
	xd = m.G9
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
	xq = m.G14
	if bY != xq {
		goto hq
	}
	if g != f {
		goto hr
	}
	k = 1
	goto b
hf:
	xj = m.G34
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
	xl = m.G9
	if ah == xl {
		goto cQ
	}
	xm = m.G10
	if ah == xm {
		goto cQ
	}
	xn = m.G5
	if ah != xn {
		goto hw
	}
cQ:
	xo = m.G9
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
	xu = m.G13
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
	xs = m.G14
	if xr != xs {
		goto n
	}
	xt = m.Env.PyUnicode_Equal(m, g, f)
	a = m.M
	k = base.B2i32(xt != 0)
	goto b
hy:
	xz = m.G36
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
	xv = m.G13
	if o3 == xv {
		xw = Fn8228(m, g, f)
		a = m.M
		k = xw
		goto b
	}
	xx = m.G36
	if o3 != xx {
		goto n
	}
	xy = Fn8229(m, g, f)
	a = m.M
	k = xy
	goto b
hA:
	o4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xA = m.G36
	if o4 == xA {
		xB = Fn8230(m, g, f)
		a = m.M
		k = xB
		goto b
	}
	xC = m.G13
	if o4 != xC {
		goto n
	}
	xD = Fn8231(m, g, f)
	a = m.M
	k = xD
	goto b
hd:
	xE = m.G9
	if ai == xE {
		goto cR
	}
	xF = m.G10
	if ai == xF {
		goto cR
	}
	xG = m.G5
	if ai != xG {
		goto hB
	}
cR:
	xH = m.G9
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
	xQ = m.G21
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
	Fn8131(m, x3, f6, f6)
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
	Fn8131(m, b4, b5, b5)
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
