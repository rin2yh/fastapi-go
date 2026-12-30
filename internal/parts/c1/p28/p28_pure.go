//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn1115(m *base.Module, l0 int32) int32 {
	a := m.M
	var rV, b, gm, gn, gp, rW, el, rX, b1, gq, gr, rY, rZ, r0, gs, em int32
	var a3, r1, r2, c8, c9, gt, gu, gv, gw, b2, bA, gx, gy, gz, c, gA int32
	var gB, gC, gD, gE, en, a4, ak, da, d, n, j, o, r3, r4, r5, r6 int32
	var gF, gG, gH, db, t, gI, gJ, r7, gK, r8, r9, sa, sb, b3, eo, gL int32
	var gM, sc, gN, sd, se, sf, sg, sh, gO, si, gP, sj, b4, gQ, sk, gR int32
	var b5, gS, gT, gU, a5, sl, ep, bh, sm, gV, eq, gW, er, gX, sn, bi int32
	var F, H, gY, gZ, so, es, sp, b6, g0, g1, sq, sr, ss, g2, et, dc int32
	var g3, g4, st, eu, a6, su, sv, dd, de, g5, g6, g7, g8, b7, g9, bB int32
	var ha, x, hb, hc, hd, he, b8, df, hf, sw, sx, hg, hh, dg, hi, sy int32
	var hj, ev, hk, hl, b9, sz, sA, sB, sC, ew, hm, hn, sD, sE, sF, ca int32
	var ho, ex, hp, ey, hq, hr, I, hs, ht, ez, sG, eA, bC, hu, hv, hw int32
	var hx, hy, sH, hz, hA, sI, sJ, sK, sL, sM, hB, hC, G, hD, hE, cb int32
	var hF, hG, sN, sO, hH, dh, hI, sP, hJ, sQ, sR, sS, eB, di, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, cc, h, al, a7, f, dj, hT, hU, hV int32
	var hW, dk, hX, hY, dl, hZ, h0, a8, eC, h1, bD, h2, bE, h3, ay, p int32
	var h4, sT, eD, sU, cd, h5, h6, sV, sW, sX, h7, az, sY, h8, sZ, h9 int32
	var s0, s1, u, ia, ib, ic, s2, s3, s4, s5, id, s6, ie, eE, ig, eF int32
	var eG, ih, ii, eH, ij, s7, ce, ik, eI, eJ, il, s8, im, eK, bF, s9 int32
	var ta, tb, dm, eL, in, eM, io, tc, ip, eN, iq, td, ir, cf, eO, te int32
	var dn, is, it, tf, tg, do, iu, iv, iw, ix, iy, iz, cg, iA, th, iB int32
	var ti, iC, iD, tj, bG, dp, a9, iE, tk, eP, tl, ch, iF, iG, tm, tn int32
	var to, tp, tq, iH, bj, iI, iJ, tr, iK, iL, iM, iN, iO, iP, ts, eQ int32
	var tt, ci, iQ, iR, tu, tv, tw, tx, ty, iS, aA, tz, tA, eR, eS, iT int32
	var iU, iV, iW, iX, cj, bH, iY, k, iZ, i0, i1, i2, tB, bk, ba, i3 int32
	var tC, tD, i4, i5, dq, i6, tE, i7, eT, i8, i9, ck, tF, tG, tH, tI int32
	var tJ, eU, tK, ja, jb, tL, tM, tN, tO, dr, jc, eV, jd, eW, je, jf int32
	var cl, cm, jg, jh, tP, J, ji, jj, tQ, eX, bb, cn, jk, tR, tS, tT int32
	var jl, jm, jn, jo, jp, q, e, tU, jq, tV, jr, tW, js, jt, tX, tY int32
	var tZ, t0, ju, jv, t1, bl, jw, v, jx, t2, jy, t3, t4, t5, t6, co int32
	var eY, jz, jA, t7, jB, t8, t9, ua, ub, uc, jC, ud, jD, ue, cp, jE int32
	var uf, jF, ug, cq, jG, jH, uh, jI, ui, jJ, uj, uk, y, ul, cr, jK int32
	var um, eZ, un, cs, jL, jM, uo, up, uq, ur, us, jN, aB, ut, jO, uu int32
	var jP, uv, uw, aC, ux, jQ, jR, uy, uz, e0, e1, jS, jT, jU, jV, bI int32
	var ct, jW, jX, uA, uB, am, jY, jZ, j0, j1, uC, j2, uD, uE, j3, ds int32
	var j4, uF, j5, uG, uH, uI, uJ, j6, dt, uK, j7, j8, j9, ka, kb, kc int32
	var kd, ke, uL, kf, kg, kh, uM, e2, uN, cu, ki, kj, uO, uP, uQ, uR int32
	var uS, kk, aD, uT, uU, e3, e4, kl, km, kn, ko, cv, bJ, kp, kq, uV int32
	var uW, l, kr, ks, kt, ku, uX, bm, bn, kv, uY, uZ, kw, kx, du, ky int32
	var u0, kz, e5, kA, kB, cw, u1, u2, u3, u4, u5, e6, u6, kC, kD, u7 int32
	var u8, u9, va, dv, kE, e7, kF, kG, e8, kH, cx, cy, kI, kJ, vb, K int32
	var kK, kL, vc, e9, bo, cz, kM, vd, ve, vf, kN, kO, kP, kQ, kR, aE int32
	var D, kS, kT, kU, kV, vg, vh, kW, dw, kX, vi, kY, vj, vk, vl, vm int32
	var fa, dx, vn, kZ, k0, vo, k1, vp, k2, vq, vr, E, vs, fb, k3, vt int32
	var fc, vu, cA, k4, k5, vv, vw, vx, vy, vz, k6, aF, vA, k7, vB, k8 int32
	var vC, vD, aG, vE, k9, la, vF, vG, fd, fe, lb, lc, ld, le, bK, cB int32
	var lf, lg, vH, vI, an, lh, li, lj, lk, vJ, ll, vK, vL, lm, dy, ln int32
	var vM, lo, vN, vO, vP, vQ, lp, dz, vR, lq, lr, ls, lt, lu, lv, lw int32
	var lx, vS, ly, lz, lA, ff, fg, fh, lB, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, vT, vU, lR, lS, vV, vW, vX, vY int32
	var lT, lU, lV, lW, lX, lY, dA, lZ, bp, vZ, l1, l2, l3, l4, l5, l6 int32
	var v0, v1, l7, dB, l8, v2, l9, v3, v4, v5, fi, dC, ma, mb, v6, mc int32
	var v7, md, v8, v9, z, cC, me, wa, fj, wb, cD, mf, mg, wc, wd, we int32
	var mh, aH, wf, mi, wg, mj, wh, wi, aI, mk, ml, wj, wk, fk, fl, mm int32
	var mn, mo, mp, cE, bL, mq, mr, wl, wm, ao, ms, mt, mu, mv, mw, wn int32
	var wo, mx, dD, my, wp, mz, wq, wr, ws, mA, dE, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, wt, fm, wu, cF, mK, mL, wv, ww, wx, mM, aJ, wy int32
	var wz, fn, fo, mN, mO, mP, mQ, bM, cG, mR, mS, wA, wB, A, mT, mU int32
	var mV, mW, bc, cH, mX, mY, mZ, wC, wD, m0, m1, dF, m2, wE, m3, fp int32
	var m4, m5, cI, wF, wG, wH, wI, fq, m6, m7, wJ, wK, wL, dG, m8, fr int32
	var m9, fs, na, nb, cJ, cK, nc, nd, L, dH, ne, nf, ng, wM, ft, bd int32
	var cL, nh, wN, wO, ni, nj, nk, nl, nm, Z, r, nn, no, np, nq, wP int32
	var fu, be, nr, wQ, ns, nt, nu, wR, wS, wT, wU, wV, nv, wW, wX, wY int32
	var nw, nx, wZ, w0, ny, dI, nz, w1, nA, w2, w3, w4, fv, dJ, nB, nC int32
	var w5, nD, w6, nE, w7, w8, aa, bN, nF, w9, fw, xa, cM, nG, nH, xb int32
	var xc, xd, nI, aK, xe, nJ, xf, nK, xg, xh, aL, nL, nM, nN, xi, xj int32
	var fx, fy, nO, nP, nQ, nR, cN, bO, nS, nT, xk, xl, bP, nU, nV, nW int32
	var nX, fz, xm, nY, nZ, n0, n1, n2, dK, dL, dM, dN, N, O, P, dO int32
	var n3, n4, n5, dP, n6, n7, n8, dQ, n9, oa, ob, dR, oc, od, oe, of int32
	var og, oh, oi, dS, dT, dU, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var fA, ot, ou, ov, fB, xn, ow, ox, xo, xp, xq, oy, dV, dW, dX, dY int32
	var oz, oA, fC, fD, cO, cP, cQ, oB, oC, oD, oE, oF, oG, dZ, d0, d1 int32
	var d2, d3, d4, oH, oI, oJ, xr, fE, xs, fF, oK, oL, xt, xu, xv, fG int32
	var xw, fH, fI, fJ, fK, bq, br, bs, bt, bu, oM, oN, bQ, bR, bS, bT int32
	var fL, bU, bV, bW, fM, fN, fO, fP, oO, oP, oQ, oR, oS, oT, aM, aN int32
	var aO, aP, aQ, aR, aS, ab, ac, ad, ae, af, ag, ah, ai, aj, oU, d5 int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, s, i, Q, xx, xy, xz, xA int32
	var o4, o5, o6, cR, bv, o7, xB, o8, o9, pa, pb, pc, pd, B, pe, pf int32
	var pg, ph, pi, pj, xC, pk, xD, xE, pl, fQ, pm, pn, xF, fR, xG, cS int32
	var po, pp, xH, xI, xJ, pq, fS, bf, xK, xL, d6, d7, pr, ps, pt, pu int32
	var pv, cT, bX, pw, xM, xN, C, px, py, pz, pA, cU, bg, pB, xO, xP int32
	var pC, pD, d8, pE, xQ, pF, fT, pG, pH, cV, xR, xS, xT, xU, fU, pI int32
	var pJ, xV, xW, xX, cW, pK, fV, pL, fW, pM, pN, R, pO, pP, fX, xY int32
	var fY, bY, pQ, pR, pS, pT, pU, xZ, pV, pW, x0, x1, x2, pX, x3, x4 int32
	var fZ, pY, pZ, bw, p0, p1, f0, p2, p3, p4, x5, x6, cX, p5, p6, bZ int32
	var p7, p8, x7, p9, x8, qa, x9, ya, f1, bx, qb, qc, yb, f2, yc, cY int32
	var qd, qe, yd, ye, yf, qf, aT, yg, qg, yh, qh, yi, yj, aU, f3, qi int32
	var qj, yk, yl, d9, f4, qk, ql, qm, qn, qo, qp, cZ, qq, ym, yn, yo int32
	var ea, qr, qs, qt, qu, aV, ap, yp, yq, qv, eb, qw, yr, qx, ys, yt int32
	var yu, f5, ec, qy, qz, qA, qB, qC, qD, by, bz, ed, aq, ar, ee, qE int32
	var qF, qG, qH, qI, qJ, f6, f7, qK, qL, qM, f8, qN, qO, qP, qQ, qR int32
	var qS, qT, g, S, T, yv, yw, yx, yy, qU, qV, qW, b0, w, qX, qY int32
	var yz, qZ, yA, yB, yC, yD, c0, f9, q0, q1, yE, q2, yF, yG, yH, yI int32
	var yJ, q3, yK, q4, yL, c1, q5, yM, q6, ef, q7, q8, q9, ra, yN, ga int32
	var yO, c2, rb, rc, yP, yQ, yR, rd, gb, aW, yS, yT, re, eg, rf, yU int32
	var rg, yV, yW, yX, gc, eh, rh, ri, rj, rk, rl, rm, rn, ro, yY, yZ int32
	var y0, y1, y2, rp, y3, y4, gd, rq, rr, rs, as, at, au, av, aw, ax int32
	var ge, gf, gg, gh, gi, gj, gk, gl, aX, U, V, aY, aZ, W, X, Y int32
	var a0, a1, a2, ei, rt, ru, ej, rv, rw, ek, rx, ry, rz, rA, rB, rC int32
	var rD, rE, rF, rG, rH, rI, rJ, c3, rK, c4, c5, c6, c7, rL, rM, rN int32
	var rO, rP, rQ, rR, rS, rT, rU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sC, sF, sK, tg, tI, tN, u4, u9, vX, wI, wL, wV, xq, xv, xU, xX
	_, _ = x2, y2
	rV = m.G0
	b = rV - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gm {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gm + 1
db:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gn
	gp = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[0])))
	el = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	rX = *(*int32)(unsafe.Add(a, uint32(el)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, rW, el, rX)
	a = m.M
	if b1 == gn {
		goto dc
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gq + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b1
	a3 = b1
de:
	r1 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	r2 = m.G32
	if r1 == r2 {
		goto df
	}
	b2 = a3
	bA = 0
	gx = -2147483648
	gy = b + 268
dg:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bA
	c = Fn770(m, b2, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	if bA == gz {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
M:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if c != 0 {
		goto dh
	}
	en = gC
aU:
	a4 = 0
	aX = l0
	U = a4
	V = en
	aY = a4
	aZ = 1893
	W = a4
	X = a4
	Y = a4
	a0 = a4
	a1 = a4
	a2 = a4
d:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ei == 0 {
		goto N
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rt {
		goto N
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ru
	if ru != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ej == 0 {
		goto O
	}
	rv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rv {
		goto O
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rw
	if rw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
O:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ek == 0 {
		goto P
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rx {
		goto P
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ry
	if ry != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
P:
	if U == 0 {
		goto Q
	}
	rz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rz {
		goto Q
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rA
	if rA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if Y == 0 {
		goto R
	}
	rB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rB {
		goto R
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rC
	if rC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	if X == 0 {
		goto S
	}
	rD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rD {
		goto S
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rE
	if rE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	rF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < rF {
		goto T
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = rG
	if rG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if V == 0 {
		goto U
	}
	rH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rH {
		goto U
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rI
	if rI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	rJ = m.G1
	Fn778(m, rJ+7870, aZ, rJ+2244)
	a = m.M
	c3 = aX
	rK = 0
	c4 = aY
	c5 = a0
	c6 = a1
	c7 = a2
di:
	if c4 == 0 {
		goto V
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < rL {
		goto V
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = rM
	if rM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
V:
	if c7 == 0 {
		goto W
	}
	rN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rN {
		goto W
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = rO
	if rO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
W:
	if c6 == 0 {
		goto X
	}
	rP = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rP {
		goto X
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rQ
	if rQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
X:
	if c5 == 0 {
		goto Y
	}
	rR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rR {
		goto Y
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rS
	if rS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
Y:
	if c3 == 0 {
		goto Z
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < rT {
		goto Z
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = rU
	if rU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
Z:
	m.G0 = b + 288
	return rK
dh:
	ak = b + 268
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	d = l0
	n = da
	j = da
	o = da
aa:
	r3 = m.G26
	if d == r3 {
		goto aV
	}
	r4 = m.G14
	if d == r4 {
		goto aV
	}
	r5 = m.G5
	if d != r5 {
		goto dj
	}
aV:
	r6 = m.G26
	gH = base.B2i32(d == r6)
dk:
	if gH == 0 {
		goto aW
	}
	db = 0
	t = Fn945(m, d, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = t
	gI = 1894
	if t == db {
		as = d
		at = db
		au = gI
		av = n
		aw = j
		ax = o
		goto a
	}
	gJ = 0
	r7 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[2])))
	if t == gK {
		b5 = gJ
		goto r
	}
	r8 = m.G5
	if t != r8 {
		goto dl
	}
	b5 = 1
r:
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gU
	if b5 == gU {
		goto aW
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	ep = sl
dm:
	bh = *(*int32)(unsafe.Add(a, uint32(ep)))
	if bh == 0 {
		goto dn
	}
	sm = m.G5
	if bh != sm {
		goto do
	}
dn:
	gV = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if gV != 0 {
		ep = gV
		goto dm
	}
	eq = 0
	bi = eq
	F = eq
	H = eq
dp:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gY
	gZ = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	es = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[3])))
	sp = *(*int32)(unsafe.Add(a, uint32(es)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, so, es, sp)
	a = m.M
	if b6 == gY {
		goto dq
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g0 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b6
	a6 = b6
ds:
	su = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	sv = m.G32
	if su == sv {
		goto dt
	}
	b7 = a6
	g9 = -2147483647
	bB = 0
	ha = ak
du:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bB
	x = Fn770(m, b7, ha, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	if bB == 0 {
		goto ab
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto ab
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hd {
		goto aY
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = he
	if he != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b8
	df = 1896
	if x == b8 {
		cc = b8
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sw = m.G13
	if hf == sw {
		goto dv
	}
	sx = m.G11
	if hf != sx {
		goto dw
	}
	hg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if hg != 2 {
		b9 = hg
		goto aZ
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hi {
		hj = hh
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hi + 1
	sy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hj = sy
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dg
	ev = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hk {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = hk + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ev
	ey = dg
a0:
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto a1
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hr
	if hr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	G = ey
ac:
	if o == 0 {
		goto ad
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hD {
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	if hE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hF {
		goto a2
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hG
	if hG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	sN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sO = m.G11
	if sN != sO {
		goto dz
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hH <= dh {
		goto a3
	}
	if dh <= hH>>1 {
		goto a3
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hI {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hI + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dh + 1
	sP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sP+dh<<2))) = G
s:
	if F == 0 {
		goto ae
	}
	hM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hM {
		goto ae
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hN
	if hN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	if bi == 0 {
		goto af
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto af
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	if H == 0 {
		s = cb
		i = j
		Q = G
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hQ {
		s = cb
		i = j
		Q = G
		goto h
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hR
	if hR != 0 {
		s = cb
		i = j
		Q = G
		goto h
	}
	o1 = cb
	o2 = j
	o3 = G
dB:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = o1
	i = o2
	Q = o3
h:
	xx = m.G26
	if s == xx {
		goto a4
	}
	xy = m.G14
	if s == xy {
		goto a4
	}
	xz = m.G5
	if s != xz {
		goto dC
	}
a4:
	xA = m.G26
	o6 = base.B2i32(s == xA)
dD:
	if o6 == 0 {
		goto a5
	}
	cR = 0
	bv = Fn945(m, s, cR, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bv
	o7 = 1923
	if bv == cR {
		f6 = cR
		f7 = o7
		goto a6
	}
	xB = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[4])))
	if bv != o8 {
		goto dE
	}
	pb = 1
dF:
	pc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pc {
		goto a7
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pd
	if pd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if pb != 0 {
		goto a5
	}
	B = Fn945(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	if B != 0 {
		goto dG
	}
	f6 = cR
	f7 = 1926
a6:
	qK = f6
	qL = f7
	qM = 0
dH:
	f8 = 0
	qN = f8
	qO = qK
	qP = qL
	qQ = qM
	qR = f8
	qS = f8
	qT = n
dI:
	aX = s
	U = qN
	V = qO
	aY = c
	aZ = qP
	W = qQ
	X = qR
	Y = qS
	a0 = qT
	a1 = i
	a2 = Q
	goto d
dc:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto a8
	}
	rY = m.G20
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_GivenExceptionMatches(m, gr, rZ)
	a = m.M
	if r0 != 0 {
		goto dJ
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gs
	en = gs
	goto aU
a8:
	em = Fn781(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	if em != 0 {
		a3 = em
		goto de
	}
	en = 0
	goto aU
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
df:
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gt {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gt + 1
dK:
	gu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gu + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c9
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a9:
	b2 = c9
	bA = c8
	gx = 1
	gy = b + 264
	goto dg
ag:
	gl = 0
	aX = ge
	U = gl
	V = gf
	aY = c
	aZ = gg
	W = gh
	X = gl
	Y = gl
	a0 = gi
	a1 = gj
	a2 = gk
	goto d
a:
	ge = as
	gf = at
	gg = au
	gh = 0
	gi = av
	gj = aw
	gk = ax
	goto ag
dM:
	ge = g
	gf = 0
	gg = 1933
	gh = rs
	gi = S
	gj = i
	gk = T
	goto ag
dj:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gF <= gG {
		gH = gG
		goto dk
	}
	as = d
	at = gF
	au = 1894
	av = n
	aw = j
	ax = o
	goto a
f:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dj == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hT {
		goto ah
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = hU
	if hU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ah:
	if al == 0 {
		goto ai
	}
	hV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hV {
		goto ai
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hW
	if hW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dk == 0 {
		goto aj
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hX {
		goto aj
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = hY
	if hY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aj:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dl == 0 {
		goto ak
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hZ {
		goto ak
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = h0
	if h0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a8
	if a8 != 0 {
		goto dN
	}
	h1 = 0
	ay = h1
	p = h1
al:
	h4 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[0])))
	eD = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[5])))
	sU = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sT, eD, sU)
	a = m.M
	if cd == 0 {
		goto dO
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h5 {
		az = cd
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = h5 + 1
	az = cd
ba:
	sY = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[6])))
	sZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if h9 == 0 {
		goto dP
	}
	s0 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, az, h8)
	a = m.M
	u = s0
dQ:
	if u != 0 {
		goto dR
	}
	ia = 0
	bq = az
	br = ia
	bs = 1898
	bt = ia
	bu = j
i:
	oM = 0
	aM = bq
	aN = br
	aO = bs
	aP = bt
	aQ = oM
	aR = oM
	aS = bu
e:
	ab = h
	ac = aM
	ad = aN
	ae = aO
	af = aP
	ag = aQ
	ah = aR
	ai = aS
	aj = f
g:
	oU = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = bi
	if d5 == 0 {
		goto am
	}
	oV = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < oV {
		goto am
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = oW
	if oW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
am:
	if F == 0 {
		goto an
	}
	oX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oX {
		goto an
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oY
	if oY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	if H == 0 {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oZ {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o0
	if o0 != 0 {
		aX = ab
		U = ac
		V = ad
		aY = c
		aZ = ae
		W = af
		X = ag
		Y = ah
		a0 = n
		a1 = ai
		a2 = aj
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aX = ab
	U = ac
	V = ad
	aY = c
	aZ = ae
	W = af
	X = ag
	Y = ah
	a0 = n
	a1 = ai
	a2 = aj
	goto d
aW:
	dc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dc
	if dc != 0 {
		goto dS
	}
	as = d
	at = 0
	au = 1935
	av = n
	aw = j
	ax = o
	goto a
dl:
	r9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sa = m.G33
	if r9 != sa {
		goto dT
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sb != 1 {
		goto dU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eo = b3 & 32
	gL = int32(uint32(b3)>>2) & 7
	if gL == 1 {
		goto dV
	}
	if gL != 2 {
		goto dW
	}
	if eo == 0 {
		goto dX
	}
	if b3&64 != 0 {
		goto dY
	}
	gM = 28
dZ:
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(t+gM))))
	b4 = sc
t:
	if b4 == 59 {
		b5 = gJ
		goto r
	}
dU:
	b5 = 1
	goto r
dT:
	gQ = 0
	sk = m.Env.PyObject_RichCompare(m, t, gK, int32(3))
	a = m.M
	gR = Fn960(m, sk)
	a = m.M
	if gR < gQ {
		as = d
		at = gQ
		au = gI
		av = n
		aw = j
		ax = o
		goto a
	}
	b5 = gR
	goto r
dW:
	if eo == 0 {
		goto d0
	}
	if b3&64 != 0 {
		goto d1
	}
	gO = 28
d2:
	gP = t + gO
d3:
	sj = *(*int32)(unsafe.Add(a, uint32(gP)))
	b4 = sj
	goto t
dX:
	sg = *(*int32)(unsafe.Add(a, uint32(t)+28))
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(sg))))
	b4 = sh
	goto t
dV:
	if eo == 0 {
		goto d4
	}
	if b3&64 != 0 {
		goto d5
	}
	gN = 28
d6:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(t+gN))))
	b4 = sd
	goto t
dY:
	gM = 20
	goto dZ
d4:
	se = *(*int32)(unsafe.Add(a, uint32(t)+28))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	b4 = sf
	goto t
d5:
	gN = 20
	goto d6
d0:
	si = *(*int32)(unsafe.Add(a, uint32(t)+28))
	gP = si
	goto d3
d1:
	gO = 20
	goto d2
do:
	gW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gW + 1
d7:
	er = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gX {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gX + 1
d8:
	sn = m.Env.PyException_GetTraceback(m, bh)
	a = m.M
	bi = bh
	F = er
	H = sn
	goto dp
dq:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto bb
	}
	sq = m.G20
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_GivenExceptionMatches(m, g1, sr)
	a = m.M
	if ss != 0 {
		goto d9
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g2
	h = d
	al = g2
	a7 = 1896
	f = o
	goto f
bb:
	et = Fn781(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = et
	if et != 0 {
		a6 = et
		goto ds
	}
	h = d
	al = 0
	a7 = 1896
	f = o
	goto f
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dS:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = c
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g4 {
		eu = dc
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g4 + 1
	st = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eu = st
eb:
	*(*int32)(unsafe.Add(a, uint32(eu)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	c3 = d
	rK = eu
	c4 = c
	c5 = n
	c6 = j
	c7 = o
	goto di
dt:
	dd = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g5 + 1
ec:
	g6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g6 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g6 + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	g7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g7 {
		goto bc
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g8
	if g8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	b7 = de
	g9 = 2
	bB = dd
	ha = b + 264
	goto du
m:
	h = d
	al = cc
	a7 = df
	f = o
	goto f
dw:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if I == 0 {
		cc = b8
		goto m
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ez
	sG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	bC = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bC
	if bC == ez {
		hv = ez
		goto ee
	}
	hu = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hu
	if hu != 0 {
		goto ef
	}
	hv = 1
ee:
	hw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hw {
		goto be
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hx
	if hx != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	hy = 0
	sH = Fn1032(m)
	a = m.M
	if sH != 0 {
		cc = hy
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hv
	hz = m.G1
	if bC != 0 {
		goto eg
	}
	hA = 29034
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hz + hA
	sI = m.G34
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, hz+55203, b+256)
	a = m.M
	h = d
	al = hy
	a7 = df
	f = o
	goto f
ei:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ca
	ho = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ho {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ho + 1
ej:
	ex = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ex
	hp = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hp {
		ey = ca
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hp + 1
	ey = ca
	goto a0
aZ:
	if b9 < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	sz = m.G1
	sA = m.G34
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = m.Env.PyErr_Format(m, sB, sz+106052, b+224)
	a = m.M
	h = d
	al = b8
	a7 = df
	f = o
	goto f
dv:
	hl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if hl == 2 {
		goto ei
	}
	b9 = hl
	goto aZ
ek:
	ew = 0
	if b9 < ew {
		cc = ew
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b9
	hm = m.G1
	if b9 == 1 {
		goto el
	}
	hn = 29034
em:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm + hn
	sD = m.G34
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hm+55203, b+240)
	a = m.M
	cc = ew
	goto m
el:
	hn = 106588
	goto em
ef:
	sL = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sM = Fn1035(m, sL, 2)
	a = m.M
	if 0 <= sM {
		goto en
	}
	h = d
	al = I
	a7 = df
	f = o
	goto f
eg:
	hA = 106588
	goto eh
en:
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hB {
		G = bC
		goto ac
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		G = bC
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	G = bC
	goto ac
bf:
	h = cb
	al = hS
	a7 = 1897
	f = G
	goto f
dz:
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eB = 0
	di = m.Env.PyObject_VectorcallMethod(m, sS, b+264, int32(-2147483646), eB)
	a = m.M
	if di == eB {
		hS = eB
		goto bf
	}
	hK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	goto s
a3:
	hJ = 0
	sQ = m.Env.PyList_Append(m, c, G)
	a = m.M
	if hJ <= sQ {
		goto s
	}
	hS = hJ
	goto bf
dN:
	bD = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bD
	h2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h2 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = h2 + 1
eo:
	bE = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bE
	if bE == 0 {
		ay = 0
		p = bD
		goto al
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h3 {
		ay = bE
		p = bD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h3 + 1
	ay = bE
	p = bD
	goto al
bg:
	oT = 0
	aM = oT
	aN = oO
	aO = oP
	aP = oQ
	aQ = oR
	aR = oT
	aS = oS
	goto e
ao:
	oO = fM
	oP = fN
	oQ = fO
	oR = 0
	oS = fP
	goto bg
j:
	fM = bU
	fN = bV
	fO = 0
	fP = bW
	goto ao
bh:
	bU = 0
	bV = 1898
	bW = j
	goto j
dO:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto ep
	}
	sV = m.G20
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_GivenExceptionMatches(m, h6, sW)
	a = m.M
	if sX == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	h7 = Fn781(m, eD)
	a = m.M
	if h7 == 0 {
		goto bh
	}
	az = h7
	goto ba
dP:
	s1 = m.Env.PyObject_GetAttr(m, az, h8)
	a = m.M
	u = s1
	goto dQ
k:
	fL = 0
	aM = fL
	aN = bQ
	aO = bR
	aP = fL
	aQ = fL
	aR = bS
	aS = bT
	goto e
bi:
	bU = 0
	bV = 1901
	bW = oN
	goto j
dR:
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bj:
	if p == u {
		dn = 1
		goto ap
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+84))
	if -1 < s3 {
		goto aq
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if s4&64 == 0 {
		goto aq
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	id = *(*int32)(unsafe.Add(a, uint32(s5)+84))
	if -1 < id {
		goto bk
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if s6&64 == 0 {
		goto bk
	}
	ie = 1
	if p == u {
		ce = ie
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eE == 0 {
		goto eq
	}
	ig = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if 1 <= ig {
		goto er
	}
	ik = 0
es:
	dn = ik
ap:
	is = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < is {
		goto bl
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = it
	if it != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bl:
	if a8 == 0 {
		goto bm
	}
	tf = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if tf == ay {
		goto bm
	}
	tg = m.Env.PyException_SetTraceback(m, a8, ay)
	a = m.M
bm:
	do = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = a8
	if do == 0 {
		goto ar
	}
	iu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iu {
		goto ar
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iv
	if iv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ar:
	if p == 0 {
		goto as
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		goto as
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if ay == 0 {
		goto at
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iy {
		goto at
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iz
	if iz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	if dn == cg {
		bU = cg
		bV = a7
		bW = j
		goto j
	}
	iA = m.G1
	Fn778(m, iA+7870, a7, iA+2244)
	a = m.M
	Fn938(m, a5, b+280, b+276, b+284)
	a = m.M
	th = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < iB {
		goto et
	}
	ti = m.G5
	*(*int32)(unsafe.Add(a, uint32(ti))) = iB + 1
et:
	if j == 0 {
		goto au
	}
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iC {
		goto au
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	if iD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	tj = m.G5
	bG = 0
	dp = 1900
	a9 = Fn945(m, h, bG, bG)
	a = m.M
	if a9 == bG {
		bU = bG
		bV = dp
		bW = tj
		goto j
	}
	iE = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[0])))
	eP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[8])))
	tl = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, tk, eP, tl)
	a = m.M
	if ch == 0 {
		goto eu
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iF {
		bj = ch
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iF + 1
	bj = ch
bn:
	iI = 0
	iJ = m.Env.PySequence_Contains(m, bj, a9)
	a = m.M
	tr = m.G5
	if iI <= iJ {
		goto ev
	}
	iK = 0
	aM = bj
	aN = iI
	aO = dp
	aP = iK
	aQ = iK
	aR = a9
	aS = tr
	goto e
aq:
	te = m.Env.PyErr_GivenExceptionMatches(m, p, u)
	a = m.M
	dn = te
	goto ap
bk:
	if id&67108864 == 0 {
		goto aq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= eI {
		goto ew
	}
	eO = 0
bo:
	dn = eO
	goto ap
n:
	ik = ce
	goto es
eq:
	eH = p
ex:
	if eH == 0 {
		goto ey
	}
	ij = *(*int32)(unsafe.Add(a, uint32(eH)+128))
	if ij != u {
		eH = ij
		goto ex
	}
	ce = ie
	goto n
er:
	eF = eE + 16
	eG = ig + -1
ez:
	ih = *(*int32)(unsafe.Add(a, uint32(eF)))
	ii = base.B2i32(ih == u)
	if ih == u {
		ce = ii
		goto n
	}
	if eG != 0 {
		eF = eF + 4
		eG = eG + -1
		goto ez
	}
	ce = ii
	goto n
ey:
	s7 = m.G23
	ce = base.B2i32(u == s7)
	goto n
ew:
	eJ = u + 16
	il = eI
eA:
	s8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if p == s8 {
		goto eB
	}
	im = il + -1
	if im != 0 {
		eJ = eJ + 4
		il = im
		goto eA
	}
	eK = 0
eC:
	bF = *(*int32)(unsafe.Add(a, uint32(u+16+eK<<2)))
	s9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+84))
	if -1 < ta {
		goto o
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if tb&64 == 0 {
		goto o
	}
	dm = 1
	if p == bF {
		cf = dm
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eL == 0 {
		goto eD
	}
	in = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if in < 1 {
		goto o
	}
	eM = eL + 16
	io = in
eE:
	tc = *(*int32)(unsafe.Add(a, uint32(eM)))
	if tc == bF {
		cf = dm
		goto p
	}
	ip = io + -1
	if ip == 0 {
		goto o
	}
	eM = eM + 4
	io = ip
	goto eE
eB:
	eO = 1
	goto bo
p:
	eO = cf
	goto bo
eF:
	cf = 0
	goto p
o:
	ir = eK + 1
	if ir != eI {
		eK = ir
		goto eC
	}
	goto eF
eD:
	eN = p
eG:
	if eN == 0 {
		goto eH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if iq != bF {
		eN = iq
		goto eG
	}
	cf = dm
	goto p
eH:
	td = m.G23
	if bF == td {
		cf = dm
		goto p
	}
	goto o
eu:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto eI
	}
	tm = m.G20
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.G5
	tp = m.Env.PyErr_GivenExceptionMatches(m, iG, tn)
	a = m.M
	if tp == 0 {
		bQ = bG
		bR = dp
		bS = a9
		bT = to
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	tq = m.G5
	iH = Fn781(m, eP)
	a = m.M
	if iH == 0 {
		bQ = bG
		bR = dp
		bS = a9
		bT = tq
		goto k
	}
	bj = iH
	goto bn
ev:
	iL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iL {
		goto bp
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iM
	if iM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bp:
	iN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iN {
		goto bq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iO
	if iO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bq:
	if iJ != 1 {
		goto eJ
	}
	iP = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[0])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[9])))
	tt = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eQ, tt)
	a = m.M
	if ci == 0 {
		goto eK
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		aA = ci
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iQ + 1
	aA = ci
br:
	tz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tA = m.G32
	if tz == tA {
		goto eL
	}
	iX = -2147483647
	cj = aA
	bH = 0
	iY = ak
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	k = Fn770(m, cj, iY, iX)
	a = m.M
	if bH == 0 {
		goto av
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iZ {
		goto av
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i0
	if i0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
av:
	i1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i1 {
		goto bs
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = i2
	if i2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bs:
	tB = m.G5
	bk = 0
	ba = 1901
	if k == bk {
		bU = bk
		bV = ba
		bW = tB
		goto j
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	tC = m.G13
	if i3 == tC {
		goto eN
	}
	tD = m.G11
	if i3 != tD {
		goto eO
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i4 != 2 {
		ck = i4
		goto bt
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i6 {
		i7 = i5
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = i6 + 1
	tE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i7 = tE
eP:
	eT = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if i8 <= 1073741823 {
		eW = eT
		je = i8
		jf = dq
		goto bu
	}
	cl = eT
	cm = dq
bv:
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jg {
		q = cl
		e = cm
		goto u
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jh
	if jh == 0 {
		jn = k
		jo = cl
		jp = cm
		goto bw
	}
	q = cl
	e = cm
u:
	tU = m.G5
	jq = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < jq {
		goto bx
	}
	tV = m.G5
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(tV))) = jr
	if jr != 0 {
		goto bx
	}
	tW = m.G5
	m.Env.X_Py_Dealloc(m, tW)
	a = m.M
bx:
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
by:
	tX = m.G26
	if q == tX {
		goto bz
	}
	tY = m.G14
	if q == tY {
		goto bz
	}
	tZ = m.G5
	if q != tZ {
		goto eQ
	}
bz:
	t0 = m.G26
	lY = base.B2i32(q == t0)
eR:
	if lY == 0 {
		goto eS
	}
	dA = 0
	lZ = 1902
	bp = Fn945(m, q, dA, dA)
	a = m.M
	if bp == dA {
		fC = lZ
		fD = dA
		goto aw
	}
	vZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[4])))
	if bp != l1 {
		goto eT
	}
	l4 = 0
eU:
	l5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l5 {
		goto bA
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l6
	if l6 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bA:
	if l4 != 0 {
		goto eV
	}
eS:
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v1 = m.G11
	if v0 != v1 {
		goto eW
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l7 <= dB {
		goto bB
	}
	if dB <= l7>>1 {
		goto bB
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l8 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l8 + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dB + 1
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v2+dB<<2))) = e
v:
	v6 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[10])))
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	md = *(*int32)(unsafe.Add(a, uint32(v7)+72))
	if md == 0 {
		goto eY
	}
	v8 = m.T0[md].(func(*base.Module, int32, int32) int32)(m, c, mc)
	a = m.M
	z = v8
eZ:
	cC = 1904
	if z == 0 {
		mX = bk
		mY = cC
		goto bC
	}
	me = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[0])))
	fj = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[5])))
	wb = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, wa, fj, wb)
	a = m.M
	if cD == 0 {
		goto e0
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mf {
		aH = cD
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mf + 1
	aH = cD
bD:
	wf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[11])))
	wg = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if mj == 0 {
		goto e1
	}
	wh = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, aH, mi)
	a = m.M
	aI = wh
e2:
	if aI == 0 {
		dV = z
		dW = bk
		dX = cC
		dY = aH
		goto ax
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mk {
		goto bE
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ml
	if ml != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bE:
	wj = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wk = m.G32
	if wj == wk {
		goto e3
	}
	cE = aI
	bL = 0
	mq = ak
	mr = -2147483647
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bL
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = wm
	ao = Fn770(m, cE, mq, mr)
	a = m.M
	if bL == 0 {
		goto ay
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ms {
		goto ay
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mt
	if mt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ay:
	mu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mu {
		goto bF
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mv
	if mv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bF:
	if ao != 0 {
		goto e5
	}
	mw = 0
	dV = z
	dW = mw
	dX = cC
	dY = mw
ax:
	oz = 0
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = oz
	d4 = oz
az:
	ab = q
	ac = dZ
	ad = d0
	ae = d1
	af = d2
	ag = d3
	ah = d4
	ai = e
	aj = f
	goto g
aA:
	bq = fH
	br = fI
	bs = fJ
	bt = 0
	bu = fK
	goto i
bG:
	oI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oI {
		goto bH
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oJ
	if oJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	xr = m.G5
	fE = 0
	xs = Fn1032(m)
	a = m.M
	if xs == fE {
		goto e6
	}
	fF = 0
	aM = fF
	aN = fE
	aO = ba
	aP = fF
	aQ = bb
	aR = fF
	aS = xr
	goto e
bI:
	dZ = 0
	d0 = oC
	d1 = oD
	d2 = oE
	d3 = oF
	d4 = oG
	goto az
q:
	oB = 0
	oC = cO
	oD = cP
	oE = cQ
	oF = oB
	oG = oB
	goto bI
aw:
	cO = 0
	cP = fC
	cQ = fD
	goto q
bJ:
	fC = 1903
	fD = oA
	goto aw
bK:
	dV = z
	dW = bk
	dX = cC
	dY = 0
	goto ax
bL:
	oy = 0
	cO = oy
	cP = 1907
	cQ = oy
	goto q
bM:
	ou = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ou {
		goto bN
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ov
	if ov != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bN:
	fB = 0
	xn = Fn1032(m)
	a = m.M
	if xn == fB {
		goto e7
	}
	cO = bd
	cP = cH
	cQ = fB
	goto q
bO:
	fA = 0
	ab = Z
	ac = fA
	ad = oq
	ae = or
	af = os
	ag = fA
	ah = fA
	ai = e
	aj = r
	goto g
bP:
	oq = bc
	or = op
	os = 0
	goto bO
bQ:
	oq = 0
	or = 1910
	os = oo
	goto bO
bR:
	on = 0
	ab = Z
	ac = on
	ad = oj
	ae = ok
	af = ol
	ag = on
	ah = om
	ai = e
	aj = r
	goto g
w:
	oj = dS
	ok = dT
	ol = 0
	om = dU
	goto bR
b:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dO == 0 {
		goto aB
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n3 {
		goto aB
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n4
	if n4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aB:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n5
	dP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dP == n5 {
		goto aC
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n6 {
		goto aC
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n7
	if n7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aC:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n8
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dQ == n8 {
		goto aD
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < n9 {
		goto aD
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oa
	if oa != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aD:
	ob = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	dR = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = bi
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oc
	if dR == oc {
		goto aE
	}
	od = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < od {
		goto aE
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oe
	if oe != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aE:
	if F == 0 {
		goto aF
	}
	of = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < of {
		goto aF
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = og
	if og != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	if H == 0 {
		s = N
		i = O
		Q = P
		goto h
	}
	oh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oh {
		s = N
		i = O
		Q = P
		goto h
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oi
	if oi == 0 {
		o1 = N
		o2 = O
		o3 = P
		goto dB
	}
	s = N
	i = O
	Q = P
	goto h
x:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	N = dK
	O = dL
	P = dM
	goto b
eJ:
	t1 = m.G5
	bl = 0
	jw = 1913
	v = Fn945(m, h, bl, bl)
	a = m.M
	if v == bl {
		lW = jw
		lX = t1
		goto bS
	}
	jx = 1
	t2 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[13])))
	if v == jy {
		cq = jx
		goto y
	}
	t3 = m.G5
	if v != t3 {
		goto e8
	}
	cq = 0
y:
	jG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jG {
		goto bT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jH
	if jH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bT:
	if cq == 0 {
		goto e9
	}
	uh = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[10])))
	ui = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ui)+72))
	if jJ == 0 {
		goto fa
	}
	uj = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, c, jI)
	a = m.M
	y = uj
fb:
	ul = m.G5
	cr = 1914
	if y == 0 {
		lW = cr
		lX = ul
		goto bS
	}
	jK = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[5])))
	un = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, um, eZ, un)
	a = m.M
	if cs == 0 {
		goto fc
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jL {
		aB = cs
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jL + 1
	aB = cs
bU:
	ut = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[11])))
	uu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(uu)+72))
	if jP == 0 {
		goto fd
	}
	uv = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, aB, jO)
	a = m.M
	aC = uv
fe:
	ux = m.G5
	if aC == 0 {
		bq = y
		br = aB
		bs = cr
		bt = bl
		bu = ux
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jQ {
		goto bV
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jR
	if jR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bV:
	uy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	uz = m.G32
	if uy == uz {
		goto ff
	}
	bI = 0
	ct = aC
	jW = ak
	jX = -2147483647
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bI
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uB
	am = Fn770(m, ct, jW, jX)
	a = m.M
	if bI == 0 {
		goto aG
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jY {
		goto aG
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jZ
	if jZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aG:
	j0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j0 {
		goto bW
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j1
	if j1 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bW:
	uC = m.G5
	if am != 0 {
		goto fh
	}
	j2 = 0
	bq = y
	br = j2
	bs = cr
	bt = j2
	bu = uC
	goto i
eK:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto fi
	}
	tu = m.G20
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.G5
	tx = m.Env.PyErr_GivenExceptionMatches(m, iR, tv)
	a = m.M
	if tx == 0 {
		oN = tw
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	ty = m.G5
	iS = Fn781(m, eQ)
	a = m.M
	if iS == 0 {
		oN = ty
		goto bi
	}
	aA = iS
	goto br
eL:
	eR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iT {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iT + 1
fj:
	iU = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < iU {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = iU + 1
fk:
	iV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iV {
		goto bX
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iW
	if iW != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bX:
	iX = 2
	cj = eR
	bH = eS
	iY = b + 264
	goto eM
bw:
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	q = jo
	e = jp
	goto u
eO:
	tP = m.G5
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		fH = k
		fI = bk
		fJ = ba
		fK = tP
		goto aA
	}
	ji = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ji {
		goto bY
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jj
	if jj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	tQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(tQ)+112))
	bb = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bb != 0 {
		goto fl
	}
	oH = 0
	goto bG
bu:
	*(*int32)(unsafe.Add(a, uint32(eW))) = je + 1
	cl = eW
	cm = jf
	goto bv
fm:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jc {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jc + 1
fn:
	eV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741824 <= jd {
		cl = eV
		cm = dr
		goto bv
	}
	eW = eV
	je = jd
	jf = dr
	goto bu
bt:
	if ck < 3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	tF = m.G1
	tG = m.G34
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = m.Env.PyErr_Format(m, tH, tF+106052, b+128)
	a = m.M
	tJ = m.G5
	bq = k
	br = bk
	bs = ba
	bt = 0
	bu = tJ
	goto i
eN:
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i9 == 2 {
		goto fm
	}
	ck = i9
	goto bt
fo:
	eU = 0
	tK = m.G5
	if ck < eU {
		fH = k
		fI = eU
		fJ = ba
		fK = tK
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ck
	ja = m.G1
	if ck == 1 {
		goto fp
	}
	jb = 29034
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja + jb
	tL = m.G34
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ja+55203, b+144)
	a = m.M
	tO = m.G5
	bq = k
	br = eU
	bs = ba
	bt = 0
	bu = tO
	goto i
fp:
	jb = 106588
	goto fq
fl:
	cn = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cn == 0 {
		oH = 1
		goto bG
	}
	jk = 0
	tR = m.T0[eX].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	tS = Fn1035(m, tR, 2)
	a = m.M
	tT = m.G5
	if !(jk <= tS) {
		aM = jk
		aN = 0
		aO = ba
		aP = J
		aQ = bb
		aR = cn
		aS = tT
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jl {
		q = cn
		e = bb
		goto u
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jm
	if jm != 0 {
		q = cn
		e = bb
		goto u
	}
	jn = J
	jo = cn
	jp = bb
	goto bw
eQ:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ju <= jv {
		lY = jv
		goto eR
	}
	fC = 1902
	fD = ju
	goto aw
bS:
	fM = 0
	fN = lW
	fO = bl
	fP = lX
	goto ao
e8:
	t4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t5 = m.G33
	if t4 != t5 {
		goto fr
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if t6 != 1 {
		goto fs
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eY = co & 32
	jz = int32(uint32(co)>>2) & 7
	if jz == 1 {
		goto ft
	}
	if jz != 2 {
		goto fu
	}
	if eY == 0 {
		goto fv
	}
	if co&64 != 0 {
		goto fw
	}
	jA = 28
fx:
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(v+jA))))
	cp = t7
z:
	if cp == 44 {
		cq = jx
		goto y
	}
fs:
	cq = 0
	goto y
fr:
	jE = 0
	uf = m.Env.PyObject_RichCompare(m, v, jy, int32(2))
	a = m.M
	jF = Fn960(m, uf)
	a = m.M
	ug = m.G5
	if jF < jE {
		fH = v
		fI = jE
		fJ = jw
		fK = ug
		goto aA
	}
	cq = jF
	goto y
fu:
	if eY == 0 {
		goto fy
	}
	if co&64 != 0 {
		goto fz
	}
	jC = 28
fA:
	jD = v + jC
fB:
	ue = *(*int32)(unsafe.Add(a, uint32(jD)))
	cp = ue
	goto z
fv:
	ub = *(*int32)(unsafe.Add(a, uint32(v)+28))
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(ub))))
	cp = uc
	goto z
ft:
	if eY == 0 {
		goto fC
	}
	if co&64 != 0 {
		goto fD
	}
	jB = 28
fE:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+jB))))
	cp = t8
	goto z
fw:
	jA = 20
	goto fx
fC:
	t9 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(t9))))
	cp = ua
	goto z
fD:
	jB = 20
	goto fE
fy:
	ud = *(*int32)(unsafe.Add(a, uint32(v)+28))
	jD = ud
	goto fB
fz:
	jC = 20
	goto fA
bZ:
	bq = y
	br = 0
	bs = cr
	bt = bl
	bu = lV
	goto i
e9:
	kh = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[0])))
	e2 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[14])))
	uN = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uM, e2, uN)
	a = m.M
	if cu == 0 {
		goto fF
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ki {
		aD = cu
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ki + 1
	aD = cu
b0:
	uT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	uU = m.G32
	if uT == uU {
		goto fG
	}
	cv = aD
	bJ = 0
	kp = -2147483646
	kq = ak
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bJ
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = uW
	l = Fn770(m, cv, kq, kp)
	a = m.M
	if bJ == 0 {
		goto aH
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kr {
		goto aH
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ks
	if ks != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aH:
	kt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kt {
		goto b1
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ku
	if ku != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b1:
	uX = m.G5
	bm = 0
	bn = 1917
	if l == bm {
		bU = bm
		bV = bn
		bW = uX
		goto j
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uY = m.G13
	if kv == uY {
		goto fI
	}
	uZ = m.G11
	if kv != uZ {
		goto fJ
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kw != 2 {
		cw = kw
		goto b2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ky {
		kz = kx
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ky + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kz = u0
fK:
	e5 = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kA <= 1073741823 {
		kG = kA
		e8 = e5
		kH = du
		goto b3
	}
	cx = e5
	cy = du
b4:
	kI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kI {
		aE = cx
		D = cy
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kJ
	if kJ == 0 {
		kP = cx
		kQ = l
		kR = cy
		goto b5
	}
	aE = cx
	D = cy
A:
	if f == 0 {
		goto aI
	}
	kS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kS {
		goto aI
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kT
	if kT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aI:
	kU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kU {
		goto b6
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kV
	if kV != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b6:
	vg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vh = m.G11
	if vg != vh {
		goto fL
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW <= dw {
		goto b7
	}
	if dw <= kW>>1 {
		goto b7
	}
	kX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kX {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kX + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dw + 1
	vi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(vi+dw<<2))) = D
B:
	vo = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[10])))
	vp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if k2 == 0 {
		goto fN
	}
	vq = m.T0[k2].(func(*base.Module, int32, int32) int32)(m, c, k1)
	a = m.M
	E = vq
fO:
	vs = m.G5
	fb = 1921
	if E != 0 {
		goto fP
	}
	lD = bm
	lE = fb
	lF = 0
	lG = vs
fQ:
	lH = 0
	lI = lD
	lJ = lE
	lK = lF
	lL = lH
	lM = lH
	lN = lG
fR:
	ab = aE
	ac = 0
	ad = lI
	ae = lJ
	af = lK
	ag = lL
	ah = lM
	ai = lN
	aj = D
	goto g
fa:
	uk = m.Env.PyObject_GetAttr(m, c, jI)
	a = m.M
	y = uk
	goto fb
fc:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto fS
	}
	uo = m.G20
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.G5
	ur = m.Env.PyErr_GivenExceptionMatches(m, jM, up)
	a = m.M
	if ur == 0 {
		lV = uq
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	us = m.G5
	jN = Fn781(m, eZ)
	a = m.M
	if jN == 0 {
		lV = us
		goto bZ
	}
	aB = jN
	goto bU
fd:
	uw = m.Env.PyObject_GetAttr(m, aB, jO)
	a = m.M
	aC = uw
	goto fe
ff:
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jS {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jS + 1
fT:
	jT = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jT {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jT + 1
fU:
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jU {
		goto b8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jV
	if jV != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b8:
	bI = e1
	ct = e0
	jW = b + 264
	jX = 2
	goto fg
fh:
	uD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	uE = m.G11
	if uD != uE {
		goto fV
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if j3 <= ds {
		goto b9
	}
	if ds <= j3>>1 {
		goto b9
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j4 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = j4 + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ds + 1
	uF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(uF+ds<<2))) = am
C:
	kc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kc {
		goto ca
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kd
	if kd != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ca:
	ke = *(*int32)(unsafe.Add(a, uint32(am)))
	uL = m.G5
	if ke <= 1073741823 {
		goto fX
	}
	N = h
	O = uL
	P = f
	goto b
fY:
	ka = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ka {
		goto C
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kb
	if kb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	goto C
cb:
	j9 = 0
	aM = y
	aN = j7
	aO = cr
	aP = j9
	aQ = j9
	aR = am
	aS = j8
	goto e
fV:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = y
	j6 = 0
	dt = m.Env.PyObject_VectorcallMethod(m, uJ, b+264, int32(-2147483646), j6)
	a = m.M
	uK = m.G5
	if dt != 0 {
		goto fY
	}
	j7 = j6
	j8 = uK
	goto cb
b9:
	j5 = 0
	uG = m.Env.PyList_Append(m, y, am)
	a = m.M
	uH = m.G5
	if uG < j5 {
		j7 = j5
		j8 = uH
		goto cb
	}
	goto C
fX:
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kf
	kg = m.G5
	if kf == 0 {
		dK = h
		dL = kg
		dM = f
		dN = am
		goto x
	}
	N = h
	O = kg
	P = f
	goto b
cc:
	fM = 0
	fN = 1917
	fO = bl
	fP = lU
	goto ao
fF:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto fZ
	}
	uO = m.G20
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.G5
	uR = m.Env.PyErr_GivenExceptionMatches(m, kj, uP)
	a = m.M
	if uR == 0 {
		lU = uQ
		goto cc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fZ:
	uS = m.G5
	kk = Fn781(m, e2)
	a = m.M
	if kk == 0 {
		lU = uS
		goto cc
	}
	aD = kk
	goto b0
fG:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kl {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kl + 1
f0:
	km = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < km {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = km + 1
f1:
	kn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kn {
		goto cd
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ko
	if ko != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cd:
	cv = e3
	bJ = e4
	kp = 3
	kq = b + 264
	goto fH
ce:
	lP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lP {
		goto cf
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lQ
	if lQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cf:
	vT = m.G5
	vU = Fn1032(m)
	a = m.M
	if vU != 0 {
		lT = vT
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lO
	lR = m.G1
	if bo != 0 {
		goto f3
	}
	lS = 29034
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lR + lS
	vV = m.G34
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lR+55203, b+208)
	a = m.M
	vY = m.G5
	lT = vY
f2:
	oO = 0
	oP = bn
	oQ = 0
	oR = bo
	oS = lT
	goto bg
b5:
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	aE = kP
	D = kR
	goto A
fJ:
	vb = m.G5
	K = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if K == 0 {
		bQ = bm
		bR = bn
		bS = l
		bT = vb
		goto k
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		goto cg
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kL
	if kL != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cg:
	vc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(vc)+112))
	bo = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bo != 0 {
		goto f5
	}
	lO = 0
	goto ce
b3:
	*(*int32)(unsafe.Add(a, uint32(e8))) = kG + 1
	cx = e8
	cy = kH
	goto b4
f6:
	dv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kE {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kE + 1
f7:
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741824 <= kF {
		cx = e7
		cy = dv
		goto b4
	}
	kG = kF
	e8 = e7
	kH = dv
	goto b3
b2:
	if cw < 3 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	u1 = m.G1
	u2 = m.G34
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+106052, b+176)
	a = m.M
	u5 = m.G5
	bQ = bm
	bR = bn
	bS = l
	bT = u5
	goto k
fI:
	kB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kB == 2 {
		goto f6
	}
	cw = kB
	goto b2
f8:
	e6 = 0
	u6 = m.G5
	if cw < e6 {
		bQ = e6
		bR = bn
		bS = l
		bT = u6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	kC = m.G1
	if cw == 1 {
		goto f9
	}
	kD = 29034
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kC + kD
	u7 = m.G34
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_Format(m, u8, kC+55203, b+192)
	a = m.M
	va = m.G5
	bQ = e6
	bR = bn
	bS = l
	bT = va
	goto k
f9:
	kD = 106588
	goto ga
f5:
	cz = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if cz == 0 {
		lO = 1
		goto ce
	}
	kM = 0
	vd = m.T0[e9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	ve = Fn1035(m, vd, 2)
	a = m.M
	vf = m.G5
	if !(kM <= ve) {
		aM = cz
		aN = 0
		aO = bn
		aP = K
		aQ = bo
		aR = kM
		aS = vf
		goto e
	}
	kN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kN {
		aE = cz
		D = bo
		goto A
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	if kO != 0 {
		aE = cz
		D = bo
		goto A
	}
	kP = cz
	kQ = K
	kR = bo
	goto b5
ch:
	lD = 0
	lE = 1920
	lF = lB
	lG = lC
	goto fQ
fL:
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fa = 0
	dx = m.Env.PyObject_VectorcallMethod(m, vm, b+264, int32(-2147483646), fa)
	a = m.M
	vn = m.G5
	if dx == fa {
		lB = fa
		lC = vn
		goto ch
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto B
b7:
	kY = 0
	vj = m.Env.PyList_Append(m, c, D)
	a = m.M
	vk = m.G5
	if kY <= vj {
		goto B
	}
	lB = kY
	lC = vk
	goto ch
fN:
	vr = m.Env.PyObject_GetAttr(m, c, k1)
	a = m.M
	E = vr
	goto fO
fP:
	k3 = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[0])))
	fc = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[5])))
	vu = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, vt, fc, vu)
	a = m.M
	if cA == 0 {
		goto gb
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < k4 {
		aF = cA
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = k4 + 1
	aF = cA
ci:
	vA = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[15])))
	vB = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if k8 == 0 {
		goto gc
	}
	vC = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, aF, k7)
	a = m.M
	aG = vC
gd:
	vE = m.G5
	if aG == 0 {
		ff = bm
		fg = aF
		fh = vE
		goto cj
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k9 {
		goto ck
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = la
	if la != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	vF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vG = m.G32
	if vF == vG {
		goto ge
	}
	bK = 0
	cB = aG
	lf = -2147483647
	lg = ak
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vI
	an = Fn770(m, cB, lg, lf)
	a = m.M
	if bK == 0 {
		goto aJ
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lh {
		goto aJ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = li
	if li != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	lj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lj {
		goto cl
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lk
	if lk != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cl:
	vJ = m.G5
	if an != 0 {
		goto gg
	}
	ll = 0
	ff = ll
	fg = ll
	fh = vJ
cj:
	lI = ff
	lJ = fb
	lK = fg
	lL = 0
	lM = E
	lN = fh
	goto fR
cm:
	ff = bm
	fg = 0
	fh = lA
	goto cj
gb:
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto gh
	}
	vv = m.G20
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = m.G5
	vy = m.Env.PyErr_GivenExceptionMatches(m, k5, vw)
	a = m.M
	if vy == 0 {
		lA = vx
		goto cm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	vz = m.G5
	k6 = Fn781(m, fc)
	a = m.M
	if k6 == 0 {
		lA = vz
		goto cm
	}
	aF = k6
	goto ci
gc:
	vD = m.Env.PyObject_GetAttr(m, aF, k7)
	a = m.M
	aG = vD
	goto gd
ge:
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lb {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lb + 1
gi:
	lc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lc {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lc + 1
gj:
	ld = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ld {
		goto cn
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = le
	if le != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	bK = fe
	cB = fd
	lf = 2
	lg = b + 264
	goto gf
gg:
	vK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	vL = m.G11
	if vK != vL {
		goto gk
	}
	lm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lm <= dy {
		goto co
	}
	if dy <= lm>>1 {
		goto co
	}
	ln = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ln {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ln + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dy + 1
	vM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(vM+dy<<2))) = an
D:
	lv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lv {
		goto cp
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lw
	if lw != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cp:
	lx = *(*int32)(unsafe.Add(a, uint32(an)))
	vS = m.G5
	if lx <= 1073741823 {
		goto gm
	}
	N = aE
	O = vS
	P = D
	goto b
gn:
	lt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lt {
		goto D
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lu
	if lu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto D
cq:
	ls = 0
	ab = aE
	ac = an
	ad = lq
	ae = fb
	af = ls
	ag = ls
	ah = E
	ai = lr
	aj = D
	goto g
gk:
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = E
	lp = 0
	dz = m.Env.PyObject_VectorcallMethod(m, vQ, b+264, int32(-2147483646), lp)
	a = m.M
	vR = m.G5
	if dz != 0 {
		goto gn
	}
	lq = lp
	lr = vR
	goto cq
co:
	lo = 0
	vN = m.Env.PyList_Append(m, E, an)
	a = m.M
	vO = m.G5
	if vN < lo {
		lq = lo
		lr = vO
		goto cq
	}
	goto D
gm:
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ly
	lz = m.G5
	if ly != 0 {
		N = aE
		O = lz
		P = D
		goto b
	}
	dK = aE
	dL = lz
	dM = D
	dN = an
	goto x
f3:
	lS = 106588
	goto f4
gp:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wC = m.G13
	if mZ == wC {
		goto gq
	}
	wD = m.G11
	if mZ != wD {
		goto gr
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if m0 != 2 {
		cI = m0
		goto cr
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < m2 {
		m3 = m1
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = m2 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m3 = wE
gs:
	fp = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if m4 <= 1073741823 {
		fs = fp
		na = m4
		nb = dF
		goto cs
	}
	cJ = fp
	cK = dF
ct:
	nc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nc {
		Z = cJ
		r = cK
		goto E
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nd
	if nd == 0 {
		nk = cJ
		nl = A
		nm = cK
		goto cu
	}
	Z = cJ
	r = cK
E:
	if f == 0 {
		goto aK
	}
	nn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nn {
		goto aK
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = no
	if no != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aK:
	np = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < np {
		goto cv
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nq
	if nq != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	wP = m.G5
	if e == wP {
		goto F
	}
	fu = 1909
	be = m.Env.PyList_New(m, int32(1))
	a = m.M
	if be == 0 {
		op = fu
		goto bP
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nr {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nr + 1
gt:
	wQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = e
	ns = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+56))
	if nt == 0 {
		goto gu
	}
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+8))
	if nu != 0 {
		goto gv
	}
gu:
	wR = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wR
	wS = m.G1
	wT = m.G16
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_Format(m, wU, wS+10588, b+64)
	a = m.M
	dS = bc
	dT = fu
	dU = be
	goto w
bC:
	cO = mX
	cP = mY
	cQ = 0
	goto q
eV:
	mJ = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[0])))
	fm = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[14])))
	wu = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, wt, fm, wu)
	a = m.M
	if cF == 0 {
		goto gw
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mK {
		aJ = cF
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = mK + 1
	aJ = cF
cw:
	wy = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	wz = m.G32
	if wy == wz {
		goto gx
	}
	bM = 0
	cG = aJ
	mR = -2147483646
	mS = ak
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = wB
	A = Fn770(m, cG, mS, mR)
	a = m.M
	if bM == 0 {
		goto aL
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mT {
		goto aL
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mU
	if mU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aL:
	mV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mV {
		goto cx
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mW
	if mW != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cx:
	bc = 0
	cH = 1907
	if A != 0 {
		goto gp
	}
	mX = bc
	mY = cH
	goto bC
eT:
	l2 = 0
	l3 = m.Env.PyUnicode_Contains(m, l1, bp)
	a = m.M
	if !(l2 <= l3) {
		dV = bp
		dW = 0
		dX = lZ
		dY = l2
		goto ax
	}
	l4 = base.B2i32(l3 != 1)
	goto eU
eW:
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fi = 0
	dC = m.Env.PyObject_VectorcallMethod(m, v5, b+264, int32(-2147483646), fi)
	a = m.M
	if dC == fi {
		oA = fi
		goto bJ
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ma {
		goto v
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = mb
	if mb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto v
bB:
	l9 = 0
	v3 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if l9 <= v3 {
		goto v
	}
	oA = l9
	goto bJ
eY:
	v9 = m.Env.PyObject_GetAttr(m, c, mc)
	a = m.M
	z = v9
	goto eZ
e0:
	mg = m.Env.PyErr_Occurred(m)
	a = m.M
	if mg == 0 {
		goto gz
	}
	wc = m.G20
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_GivenExceptionMatches(m, mg, wd)
	a = m.M
	if we == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gz:
	mh = Fn781(m, fj)
	a = m.M
	if mh == 0 {
		goto bK
	}
	aH = mh
	goto bD
e1:
	wi = m.Env.PyObject_GetAttr(m, aH, mi)
	a = m.M
	aI = wi
	goto e2
e3:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mm {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mm + 1
gA:
	mn = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mn {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = mn + 1
gB:
	mo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mo {
		goto cy
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mp
	if mp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cy:
	cE = fk
	bL = fl
	mq = b + 264
	mr = 2
	goto e4
e5:
	wn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	wo = m.G11
	if wn != wo {
		goto gC
	}
	mx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if mx <= dD {
		goto cz
	}
	if dD <= mx>>1 {
		goto cz
	}
	my = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < my {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = my + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dD + 1
	wp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dD<<2))) = ao
G:
	mF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mF {
		goto cA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mG
	if mG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cA:
	mH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mH {
		N = q
		O = e
		P = f
		goto b
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mI
	if mI == 0 {
		dK = q
		dL = e
		dM = f
		dN = ao
		goto x
	}
	N = q
	O = e
	P = f
	goto b
gE:
	mD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mD {
		goto G
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mE
	if mE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto G
cB:
	mC = 0
	dZ = z
	d0 = mB
	d1 = cC
	d2 = mC
	d3 = mC
	d4 = ao
	goto az
gC:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
	mA = 0
	dE = m.Env.PyObject_VectorcallMethod(m, ws, b+264, int32(-2147483646), mA)
	a = m.M
	if dE != 0 {
		goto gE
	}
	mB = mA
	goto cB
cz:
	mz = 0
	wq = m.Env.PyList_Append(m, z, ao)
	a = m.M
	if wq < mz {
		mB = mz
		goto cB
	}
	goto G
gw:
	mL = m.Env.PyErr_Occurred(m)
	a = m.M
	if mL == 0 {
		goto gF
	}
	wv = m.G20
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_GivenExceptionMatches(m, mL, ww)
	a = m.M
	if wx == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gF:
	mM = Fn781(m, fm)
	a = m.M
	if mM == 0 {
		goto bL
	}
	aJ = mM
	goto cw
gx:
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mN {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mN + 1
gG:
	mO = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mO + 1
gH:
	mP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mP {
		goto cC
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mQ
	if mQ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cC:
	bM = fo
	cG = fn
	mR = 3
	mS = b + 264
	goto gy
cu:
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	Z = nk
	r = nm
	goto E
gI:
	nf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nf {
		goto cD
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ng
	if ng != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cD:
	wM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(wM)+112))
	bd = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bd != 0 {
		goto gJ
	}
	ot = 0
	goto bM
H:
	ne = 0
	oC = dH
	oD = cH
	oE = ne
	oF = ne
	oG = A
	goto bI
gr:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if L != 0 {
		goto gI
	}
	dH = bc
	goto H
cs:
	*(*int32)(unsafe.Add(a, uint32(fs))) = na + 1
	cJ = fs
	cK = nb
	goto ct
gK:
	dG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < m8 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = m8 + 1
gL:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741824 <= m9 {
		cJ = fr
		cK = dG
		goto ct
	}
	fs = fr
	na = m9
	nb = dG
	goto cs
cr:
	if cI < 3 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	wF = m.G1
	wG = m.G34
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+106052, b+80)
	a = m.M
	dH = bc
	goto H
gq:
	m5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if m5 == 2 {
		goto gK
	}
	cI = m5
	goto cr
gM:
	fq = 0
	if cI < fq {
		dH = fq
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	m6 = m.G1
	if cI == 1 {
		goto gN
	}
	m7 = 29034
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6 + m7
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, m6+55203, b+96)
	a = m.M
	dH = fq
	goto H
gN:
	m7 = 106588
	goto gO
gJ:
	cL = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cL == 0 {
		ot = 1
		goto bM
	}
	nh = 0
	wN = m.T0[ft].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	wO = Fn1035(m, wN, 2)
	a = m.M
	if !(nh <= wO) {
		dZ = cL
		d0 = bd
		d1 = cH
		d2 = nh
		d3 = L
		d4 = 0
		goto az
	}
	ni = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ni {
		Z = cL
		r = bd
		goto E
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nj
	if nj != 0 {
		Z = cL
		r = bd
		goto E
	}
	nk = cL
	nl = L
	nm = bd
	goto cu
F:
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w0 = m.G11
	if wZ != w0 {
		goto gP
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ny <= dI {
		goto cE
	}
	if dI <= ny>>1 {
		goto cE
	}
	nz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nz {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = nz + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI + 1
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(w1+dI<<2))) = r
I:
	w5 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[10])))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if nE == 0 {
		goto gR
	}
	w7 = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, c, nD)
	a = m.M
	aa = w7
gS:
	bN = 1911
	if aa == 0 {
		op = bN
		goto bP
	}
	nF = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[0])))
	fw = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[5])))
	xa = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, w9, fw, xa)
	a = m.M
	if cM == 0 {
		goto gT
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nG {
		aK = cM
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = nG + 1
	aK = cM
cF:
	xe = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[15])))
	xf = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if nK == 0 {
		goto gU
	}
	xg = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, aK, nJ)
	a = m.M
	aL = xg
gV:
	if aL != 0 {
		goto gW
	}
	nL = 0
	ab = Z
	ac = nL
	ad = bc
	ae = bN
	af = nL
	ag = aK
	ah = aa
	ai = e
	aj = r
	goto g
gv:
	nv = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[17])))
	wY = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, r, wX, be)
	a = m.M
	if !(nv <= wY) {
		oj = 0
		ok = fu
		ol = nv
		om = be
		goto bR
	}
	nw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nw {
		goto F
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nx
	if nx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto F
gP:
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fv = 0
	dJ = m.Env.PyObject_VectorcallMethod(m, w4, b+264, int32(-2147483646), fv)
	a = m.M
	if dJ == fv {
		oo = fv
		goto bQ
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nB {
		goto I
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nC
	if nC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	goto I
cE:
	nA = 0
	w2 = m.Env.PyList_Append(m, c, r)
	a = m.M
	if nA <= w2 {
		goto I
	}
	oo = nA
	goto bQ
gR:
	w8 = m.Env.PyObject_GetAttr(m, c, nD)
	a = m.M
	aa = w8
	goto gS
gT:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH == 0 {
		goto gX
	}
	xb = m.G20
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, nH, xc)
	a = m.M
	if xd == 0 {
		dS = bc
		dT = bN
		dU = aa
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gX:
	nI = Fn781(m, fw)
	a = m.M
	if nI == 0 {
		dS = bc
		dT = bN
		dU = aa
		goto w
	}
	aK = nI
	goto cF
gU:
	xh = m.Env.PyObject_GetAttr(m, aK, nJ)
	a = m.M
	aL = xh
	goto gV
gW:
	nM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nM {
		goto cG
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nN
	if nN != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cG:
	xi = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	xj = m.G32
	if xi == xj {
		goto gY
	}
	cN = aL
	bO = 0
	nS = -2147483647
	nT = ak
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xl
	bP = Fn770(m, cN, nT, nS)
	a = m.M
	if bO == 0 {
		goto aM
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nU {
		goto aM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nV
	if nV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aM:
	nW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nW {
		goto cH
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nX
	if nX != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cH:
	fz = 0
	if bP == fz {
		dS = fz
		dT = bN
		dU = aa
		goto w
	}
	xm = Fn1023(m, aa, bP)
	a = m.M
	if xm != -1 {
		goto g0
	}
	nY = 0
	ab = Z
	ac = bP
	ad = fz
	ae = bN
	af = nY
	ag = nY
	ah = aa
	ai = e
	aj = r
	goto g
gY:
	fx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	nO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nO {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nO + 1
g1:
	nP = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nP {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nP + 1
g2:
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nQ {
		goto cI
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nR
	if nR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cI:
	cN = fx
	bO = fy
	nS = 2
	nT = b + 264
	goto gZ
g0:
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nZ {
		goto cJ
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = n0
	if n0 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cJ:
	n1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if !(n1 <= 1073741823) {
		N = Z
		O = e
		P = r
		goto b
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = n2
	if n2 != 0 {
		N = Z
		O = e
		P = r
		goto b
	}
	dK = Z
	dL = e
	dM = r
	dN = bP
	goto x
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ot
	ow = m.G1
	if bd != 0 {
		goto g3
	}
	ox = 29034
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ow + ox
	xo = m.G34
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, ow+55203, b+112)
	a = m.M
	cO = bd
	cP = cH
	cQ = fB
	goto q
g3:
	ox = 106588
	goto g4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oH
	oK = m.G1
	if bb != 0 {
		goto g5
	}
	oL = 29034
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oK + oL
	xt = m.G34
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_Format(m, xu, oK+55203, b+160)
	a = m.M
	fG = 0
	xw = m.G5
	aM = fG
	aN = fE
	aO = ba
	aP = fG
	aQ = bb
	aR = fG
	aS = xw
	goto e
g5:
	oL = 106588
	goto g6
cK:
	yv = m.G26
	if g == yv {
		goto cL
	}
	yw = m.G14
	if g == yw {
		goto cL
	}
	yx = m.G5
	if g != yx {
		goto g7
	}
cL:
	yy = m.G26
	qW = base.B2i32(g == yy)
g8:
	if qW == 0 {
		d = g
		n = S
		j = i
		o = T
		goto aa
	}
	b0 = 0
	w = Fn945(m, g, b0, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w
	qX = 1932
	if w == b0 {
		as = g
		at = b0
		au = qX
		av = S
		aw = i
		ax = T
		goto a
	}
	qY = 1
	yz = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[13])))
	if w == qZ {
		ef = qY
		goto aN
	}
	yA = m.G5
	if w == yA {
		goto cM
	}
	yB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	yC = m.G33
	if yB != yC {
		goto g9
	}
	yD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if yD != 1 {
		goto cM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f9 = c0 & 32
	q0 = int32(uint32(c0)>>2) & 7
	if q0 == 1 {
		goto ha
	}
	if q0 != 2 {
		goto hb
	}
	if f9 == 0 {
		goto hc
	}
	if c0&64 != 0 {
		goto hd
	}
	q1 = 28
he:
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(w+q1))))
	c1 = yE
J:
	if c1 == 44 {
		ef = qY
		goto aN
	}
cM:
	ef = 0
aN:
	q7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q7 {
		goto cN
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = q8
	if q8 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cN:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q9
	if ef == q9 {
		d = g
		n = S
		j = i
		o = T
		goto aa
	}
	ra = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[0])))
	ga = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[18])))
	yO = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	c2 = m.Env.X_PyDict_GetItem_KnownHash(m, yN, ga, yO)
	a = m.M
	if c2 == 0 {
		goto hf
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rb {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rb + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c2
	aW = c2
hh:
	yS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yT = m.G11
	if yS != yT {
		goto hi
	}
	re = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if re <= eg {
		goto cO
	}
	if eg <= re>>1 {
		goto cO
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rf {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rf + 1
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg + 1
	yU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yU+eg<<2))) = aW
K:
	rj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rj {
		goto cP
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rk
	if rk != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cP:
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+56))
	if rn == rl {
		goto hk
	}
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	if ro != 0 {
		goto hl
	}
hk:
	yY = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = yY
	yZ = m.G1
	y0 = m.G16
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = m.Env.PyErr_Format(m, y1, yZ+71074, b)
	a = m.M
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rp
	as = g
	at = rp
	au = 1934
	av = S
	aw = i
	ax = T
	goto a
a5:
	g = s
	S = n
	T = Q
	goto cK
dC:
	o4 = 0
	o5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if o4 <= o5 {
		o6 = o5
		goto dD
	}
	f6 = o4
	f7 = 1923
	goto a6
dE:
	o9 = 0
	pa = m.Env.PyUnicode_Contains(m, o8, bv)
	a = m.M
	if !(o9 <= pa) {
		qK = 0
		qL = o7
		qM = o9
		goto dH
	}
	pb = base.B2i32(pa != 0)
	goto dF
dG:
	if n == 0 {
		goto aO
	}
	pe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pe {
		goto aO
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pf
	if pf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pg
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[19])))
	pj = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[20])))
	xC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(xC)+76))
	if pk == pg {
		goto hm
	}
	xD = m.T0[pk].(func(*base.Module, int32, int32, int32) int32)(m, B, pj, pi)
	a = m.M
	pl = xD
hn:
	fQ = 0
	if fQ <= pl {
		goto ho
	}
	aq = fQ
	ar = 1927
c:
	ee = 0
	qE = ee
	qF = aq
	qG = ar
	qH = ee
	qI = ee
	qJ = ee
hp:
	qN = qE
	qO = qF
	qP = qG
	qQ = qH
	qR = qI
	qS = qJ
	qT = B
	goto dI
hm:
	xE = m.Env.PyObject_SetAttr(m, B, pj, pi)
	a = m.M
	pl = xE
	goto hn
ho:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pm
	pn = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[0])))
	fR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[14])))
	xG = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, xF, fR, xG)
	a = m.M
	if cS == pm {
		goto hq
	}
	po = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < po {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = po + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cS
	bf = cS
hs:
	xK = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	xL = m.G32
	if xK == xL {
		goto ht
	}
	pv = -2147483646
	cT = bf
	bX = 0
	pw = ak
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bX
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xN
	C = Fn770(m, cT, pw, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C
	if bX == 0 {
		goto aP
	}
	px = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < px {
		goto aP
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = py
	if py != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pz {
		goto cQ
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pA
	if pA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cQ:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cU
	bg = 1928
	if C == cU {
		aq = cU
		ar = bg
		goto c
	}
	pB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xO = m.G13
	if pB == xO {
		goto hv
	}
	xP = m.G11
	if pB != xP {
		goto hw
	}
	pC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pC != 2 {
		cV = pC
		goto cR
	}
	pD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pE {
		pF = pD
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = pE + 1
	xQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	pF = xQ
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d8
	fT = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < pG {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = pG + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fT
	fW = d8
cS:
	pM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pM {
		goto cT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pN
	if pN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	bw = fW
aQ:
	if Q == 0 {
		goto aR
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p0 {
		goto aR
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = p1
	if p1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	p2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p2 {
		goto cU
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p3
	if p3 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	p4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p4 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = p4 + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bw
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
	cX = m.Env.PyObject_VectorcallMethod(m, x6, b+264, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cX
	p5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p5 {
		goto cV
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = p6
	if p6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cV:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bZ
	if cX != 0 {
		goto hA
	}
	by = bZ
	bz = 1929
l:
	ed = 0
	aX = f0
	U = ed
	V = by
	aY = c
	aZ = bz
	W = ed
	X = ed
	Y = ed
	a0 = B
	a1 = i
	a2 = bw
	goto d
hq:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto cW
	}
	xH = m.G20
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_GivenExceptionMatches(m, pp, xI)
	a = m.M
	if xJ != 0 {
		goto hB
	}
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = pq
	aq = pq
	ar = 1928
	goto c
cW:
	fS = Fn781(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fS
	if fS != 0 {
		bf = fS
		goto hs
	}
	aq = fQ
	ar = 1928
	goto c
hB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
ht:
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pr {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = pr + 1
hC:
	ps = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ps {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ps + 1
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	pt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pt {
		goto cX
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pu
	if pu != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cX:
	pv = 3
	cT = d7
	bX = d6
	pw = b + 264
	goto hu
hw:
	R = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if R == 0 {
		aq = cU
		ar = bg
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pO {
		goto cY
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pP
	if pP != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cY:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fX
	xY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(xY)+112))
	bY = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bY
	if bY == fX {
		pR = fX
		goto hE
	}
	pQ = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pQ
	if pQ != 0 {
		goto hF
	}
	pR = 1
hE:
	pS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pS {
		goto cZ
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pT
	if pT != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cZ:
	pU = 0
	xZ = Fn1032(m)
	a = m.M
	if xZ != 0 {
		aq = pU
		ar = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pR
	pV = m.G1
	if bY != 0 {
		goto hG
	}
	pW = 29034
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pV + pW
	x0 = m.G34
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_Format(m, x1, pV+55203, b+48)
	a = m.M
	aq = pU
	ar = bg
	goto c
hI:
	cW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cW
	pK = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pK {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = pK + 1
hJ:
	fV = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fV
	pL = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < pL {
		fW = cW
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = pL + 1
	fW = cW
	goto cS
cR:
	if cV < 3 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	xR = m.G1
	xS = m.G34
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+106052, b+16)
	a = m.M
	aq = cU
	ar = bg
	goto c
hv:
	pH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pH == 2 {
		goto hI
	}
	cV = pH
	goto cR
hK:
	fU = 0
	if cV < fU {
		aq = fU
		ar = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	pI = m.G1
	if cV == 1 {
		goto hL
	}
	pJ = 29034
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI + pJ
	xV = m.G34
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, pI+55203, b+32)
	a = m.M
	aq = fU
	ar = bg
	goto c
hL:
	pJ = 106588
	goto hM
hF:
	pX = 0
	x3 = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	x4 = Fn1035(m, x3, 2)
	a = m.M
	if pX <= x4 {
		goto hN
	}
	fZ = 0
	qE = R
	qF = pX
	qG = bg
	qH = fZ
	qI = fZ
	qJ = fZ
	goto hp
hG:
	pW = 106588
	goto hH
hN:
	pY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pY {
		bw = bY
		goto aQ
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pZ
	if pZ != 0 {
		bw = bY
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bw = bY
	goto aQ
hA:
	p7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < p7 {
		goto c0
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = p8
	if p8 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
c0:
	x7 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[10])))
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if qa == 0 {
		goto hO
	}
	x9 = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, c, p9)
	a = m.M
	f1 = x9
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f1
	bx = 1930
	if f1 == 0 {
		by = bZ
		bz = bx
		goto l
	}
	qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qb
	qc = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[0])))
	f2 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[5])))
	yc = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, yb, f2, yc)
	a = m.M
	if cY == qb {
		goto hQ
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qd {
		aT = cY
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = qd + 1
	aT = cY
c1:
	yg = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[15])))
	yh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(yh)+72))
	if qh == 0 {
		goto hR
	}
	yi = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, aT, qg)
	a = m.M
	aU = yi
hS:
	if aU != 0 {
		goto hT
	}
	f3 = 0
	aX = f0
	U = aT
	V = bZ
	aY = c
	aZ = bx
	W = f3
	X = f3
	Y = f3
	a0 = B
	a1 = i
	a2 = bw
	goto d
hO:
	ya = m.Env.PyObject_GetAttr(m, c, p9)
	a = m.M
	f1 = ya
	goto hP
hQ:
	qe = m.Env.PyErr_Occurred(m)
	a = m.M
	if qe == 0 {
		goto hU
	}
	yd = m.G20
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, qe, ye)
	a = m.M
	if yf == 0 {
		by = bZ
		bz = bx
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hU:
	qf = Fn781(m, f2)
	a = m.M
	if qf == 0 {
		by = bZ
		bz = bx
		goto l
	}
	aT = qf
	goto c1
hR:
	yj = m.Env.PyObject_GetAttr(m, aT, qg)
	a = m.M
	aU = yj
	goto hS
hT:
	qi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qi {
		goto c2
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qj
	if qj != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c2:
	yk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	yl = m.G32
	if yk == yl {
		goto hV
	}
	qo = 0
	qp = -2147483647
	cZ = aU
	qq = ak
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qo
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yn
	yo = Fn770(m, cZ, qq, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yo
	ea = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ea == 0 {
		goto aS
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qr {
		goto aS
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qs
	if qs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qt {
		goto c3
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qu
	if qu != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
c3:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aV != 0 {
		goto hX
	}
	by = 0
	bz = bx
	goto l
hV:
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d9
	f4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qk {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qk + 1
hY:
	ql = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ql {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = ql + 1
hZ:
	qm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qm {
		goto c4
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qn
	if qn != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c4:
	qo = d9
	qp = 2
	cZ = f4
	qq = b + 264
	goto hW
hX:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+284))
	yp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	yq = m.G11
	if yp != yq {
		goto h0
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if qv <= eb {
		goto c5
	}
	if eb <= qv>>1 {
		goto c5
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qw {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = qw + 1
h1:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = eb + 1
	yr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(yr+eb<<2))) = aV
L:
	qA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qA {
		goto c6
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qB
	if qB != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	qC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qC {
		goto c7
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qD
	if qD != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	g = f0
	S = B
	T = bw
	goto cK
h0:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ap
	f5 = 0
	ec = m.Env.PyObject_VectorcallMethod(m, yu, b+264, int32(-2147483646), f5)
	a = m.M
	if ec == f5 {
		by = f5
		bz = bx
		goto l
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qy {
		goto L
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qz
	if qz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto L
c5:
	qx = 0
	ys = m.Env.PyList_Append(m, ap, aV)
	a = m.M
	if ys < qx {
		by = qx
		bz = bx
		goto l
	}
	goto L
g7:
	qU = 0
	qV = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if qU <= qV {
		qW = qV
		goto g8
	}
	as = g
	at = qU
	au = 1932
	av = S
	aw = i
	ax = T
	goto a
g9:
	q5 = 0
	yM = m.Env.PyObject_RichCompare(m, w, qZ, int32(2))
	a = m.M
	q6 = Fn960(m, yM)
	a = m.M
	if q5 <= q6 {
		ef = q6
		goto aN
	}
	ge = g
	gf = 0
	gg = qX
	gh = q5
	gi = S
	gj = i
	gk = T
	goto ag
hb:
	if f9 == 0 {
		goto h2
	}
	if c0&64 != 0 {
		goto h3
	}
	q3 = 28
h4:
	q4 = w + q3
h5:
	yL = *(*int32)(unsafe.Add(a, uint32(q4)))
	c1 = yL
	goto J
hc:
	yI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(yI))))
	c1 = yJ
	goto J
ha:
	if f9 == 0 {
		goto h6
	}
	if c0&64 != 0 {
		goto h7
	}
	q2 = 28
h8:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(w+q2))))
	c1 = yF
	goto J
hd:
	q1 = 20
	goto he
h6:
	yG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(yG))))
	c1 = yH
	goto J
h7:
	q2 = 20
	goto h8
h2:
	yK = *(*int32)(unsafe.Add(a, uint32(w)+28))
	q4 = yK
	goto h5
h3:
	q3 = 20
	goto h4
hf:
	rc = m.Env.PyErr_Occurred(m)
	a = m.M
	if rc == 0 {
		goto c8
	}
	yP = m.G20
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, rc, yQ)
	a = m.M
	if yR != 0 {
		goto h9
	}
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rd
	as = g
	at = rd
	au = 1933
	av = S
	aw = i
	ax = T
	goto a
c8:
	gb = Fn781(m, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gb
	if gb != 0 {
		aW = gb
		goto hh
	}
	as = g
	at = b0
	au = 1933
	av = S
	aw = i
	ax = T
	goto a
h9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c8
c9:
	goto dM
hi:
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gc = 0
	eh = m.Env.PyObject_VectorcallMethod(m, yX, b+264, int32(-2147483646), gc)
	a = m.M
	if eh == gc {
		rs = gc
		goto c9
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rh {
		goto K
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ri
	if ri != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	goto K
cO:
	rg = 0
	yV = m.Env.PyList_Append(m, c, aW)
	a = m.M
	if rg <= yV {
		goto K
	}
	rs = rg
	goto c9
hl:
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[22])))
	gd = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, g, y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gd
	if gd == 0 {
		as = g
		at = b0
		au = 1934
		av = S
		aw = i
		ax = T
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rq {
		goto da
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rr
	if rr != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	d = gd
	n = S
	j = i
	o = T
	goto aa
}
func Fn4462(m *base.Module, l0 int32) int32 {
	a := m.M
	var ok, c, ol, eZ, om, on, oo, e0, e1, c9, dJ, e2, e3, e4, e5, e6 int32
	var e7, dK, op, oq, or, os, dL, e8, dM, e9, ot, fa, dN, ou, fb, ov int32
	var fc, fd, fe, ff, fg, fh, fi, dO, v, b9, fj, fk, dP, ow, ox, bu int32
	var da, aM, oy, oz, fl, fm, oA, fn, fo, dQ, ca, oB, oC, dR, db, dS int32
	var dT, dc, dd, dU, dV, de, dW, oD, oE, fp, fq, df, oF, dg, fr, fs int32
	var oG, ft, fu, dX, dh, fv, fw, fx, dY, dZ, fy, fz, fA, fB, fC, d0 int32
	var di, dj, oH, oI, oJ, fD, oK, fE, oL, fF, oM, fG, oN, fH, oO, cb int32
	var cc, fI, fJ, fK, fL, fM, oP, fN, oQ, oR, oS, fO, cd, fP, fQ, fR int32
	var fS, oT, oU, fT, oV, oW, d1, oX, fU, oY, oZ, o0, d2, o1, o2, o3 int32
	var o4, d3, o5, o6, fV, o7, o8, o9, pa, pb, pc, pd, pe, dk, pf, pg int32
	var bv, fW, ph, pi, pj, fX, fY, dl, pk, pl, bw, fZ, pm, pn, po, f0 int32
	var f1, f2, pp, ce, pq, aN, f3, pr, f4, bx, f5, ps, pt, pu, f6, f7 int32
	var f8, f9, d4, pv, pw, px, W, ga, gb, dm, gc, by, gd, py, pz, pA int32
	var ge, gf, bz, gg, pB, pC, pD, gh, gi, gj, gk, d5, pE, pF, pG, X int32
	var gl, gm, dn, gn, bA, gp, pH, pI, pJ, gq, gr, bB, gs, pK, pL, pM int32
	var gt, gu, gv, gw, d6, pN, pO, pP, Y, gx, gy, do, gz, bC, gA, pQ int32
	var pR, pS, gB, gC, bD, gD, pT, pU, pV, gE, gF, gG, gH, gI, pW, gJ int32
	var pX, aO, gK, pY, gL, bE, gM, pZ, p0, p1, gN, gO, gP, gQ, gR, p2 int32
	var gS, p3, aP, gT, p4, gU, bF, gV, p5, p6, p7, gW, gX, gY, gZ, g0 int32
	var p8, g1, p9, aQ, g2, qa, g3, bG, g4, qb, qc, qd, g5, g6, g7, g8 int32
	var g9, qe, k, qf, aR, ha, qg, hb, bH, hc, qh, qi, qj, hd, he, hf int32
	var hg, qk, ql, aq, qm, hh, qn, hi, qo, qp, aS, hj, hk, dp, qq, qr int32
	var qs, hl, hm, hn, ho, qt, qu, aT, qv, hp, bI, hq, qw, qx, qy, hr int32
	var hs, ht, hu, hv, qz, qA, aU, qB, hw, bJ, hx, qC, qD, qE, hy, hz int32
	var hA, hB, hC, G, hD, d7, hE, qF, qG, qH, d8, hF, qI, qJ, qK, cf int32
	var qL, qM, qN, qO, ar, qP, cg, hG, hH, qQ, qR, qS, hI, hJ, H, hK int32
	var d9, hL, qT, qU, qV, ea, hM, qW, qX, qY, ch, qZ, q0, q1, q2, as int32
	var q3, ci, eb, hN, q4, q5, q6, hO, hP, hQ, q7, q8, b, f, hR, q int32
	var hS, q9, ra, rb, hT, hU, rc, rd, re, hV, hW, rf, rg, rh, hX, hY int32
	var ri, rj, rk, hZ, h0, rl, rm, rn, h1, h2, ro, rp, rq, h3, h4, rr int32
	var rs, rt, h5, h6, ru, rv, rw, h7, h8, rx, ry, rz, h9, ia, rA, rB int32
	var rC, ib, ic, rD, rE, rF, id, ie, rG, rH, rI, ig, ih, rJ, rK, rL int32
	var ii, ij, rM, rN, rO, ik, il, rP, rQ, rR, im, in, rS, rT, rU, io int32
	var ip, rV, rW, rX, iq, ir, rY, rZ, r0, is, it, r1, r2, r3, iu, iv int32
	var r4, r5, r6, r7, r8, r9, iw, sa, sb, ix, iy, iz, iA, ec, sc, sd int32
	var bK, se, dq, sf, aV, iB, aW, iC, iD, iE, iF, sg, sh, si, iG, sj int32
	var sk, iH, iI, iJ, iK, ed, sl, sm, bL, sn, dr, so, aX, iL, aY, iM int32
	var iN, iO, iP, sp, sq, sr, iQ, ss, st, iR, iS, iT, iU, ee, su, sv int32
	var bM, sw, ds, sx, aZ, iV, a0, iW, iX, iY, iZ, i0, sy, sz, sA, i1 int32
	var sB, sC, i2, i3, i4, i5, ef, sD, sE, bN, sF, dt, sG, a1, i6, a2 int32
	var i7, i8, i9, ja, sH, sI, sJ, jb, sK, sL, jc, jd, je, jf, eg, sM int32
	var sN, bO, sO, du, sP, a3, jg, a4, jh, ji, jj, jk, sQ, sR, sS, jl int32
	var sT, sU, jm, jn, jo, jp, eh, sV, sW, bP, sX, dv, sY, a5, jq, a6 int32
	var jr, js, jt, ju, jv, sZ, s0, s1, jw, s2, s3, jx, jy, jz, jA, s4 int32
	var s5, s6, jB, s7, s8, s9, ta, jC, jD, tb, tc, td, jE, te, tf, tg int32
	var th, jF, jG, ti, tj, tk, jH, tl, tm, tn, to, jI, jJ, tp, tq, tr int32
	var jK, ts, tt, tu, tv, jL, jM, tw, tx, ty, jN, tz, tA, tB, tC, jO int32
	var jP, tD, tE, tF, jQ, tG, tH, tI, tJ, jR, jS, tK, tL, tM, jT, tN int32
	var tO, tP, tQ, jU, jV, tR, tS, tT, jW, tU, tV, tW, tX, jX, jY, tY int32
	var tZ, t0, jZ, t1, t2, t3, t4, j0, j1, t5, t6, t7, j2, t8, t9, ua int32
	var ub, j3, j4, uc, ud, ue, j5, uf, ug, uh, ui, j6, j7, uj, uk, ul int32
	var j8, um, un, uo, up, j9, ka, uq, ur, us, kb, ut, uu, uv, uw, kc int32
	var kd, ux, uy, uz, ke, uA, uB, uC, uD, kf, ei, kg, uE, uF, I, uG int32
	var dw, uH, uI, bQ, kh, uJ, dx, uK, a7, ki, cj, kj, kk, kl, km, kn int32
	var bR, ko, kp, kq, kr, uL, uM, uN, ks, kt, ku, kv, kw, kx, uO, uP int32
	var bS, uQ, bT, ky, kz, uR, bU, kA, kB, uS, bV, kC, kD, uT, bW, kE int32
	var kF, kG, kH, uU, uV, uW, kI, kJ, ej, uX, uY, uZ, u0, kK, u1, u2 int32
	var g, u3, u4, kL, kM, kN, u5, u6, kO, ek, J, kP, el, kQ, u7, u8 int32
	var u9, em, kR, va, vb, vc, ck, vd, ve, vf, vg, ag, vh, cl, vi, vj int32
	var vk, kS, vl, vm, kT, kU, kV, kW, kX, at, kY, kZ, vn, vo, vp, cm int32
	var vq, vr, vs, vt, ah, vu, cn, vv, vw, vx, k0, vy, vz, k1, k2, k3 int32
	var k4, K, k5, en, k6, vA, vB, vC, eo, k7, vD, vE, vF, co, vG, vH int32
	var vI, vJ, ai, vK, cp, vL, vM, vN, k8, vO, vP, k9, la, lb, lc, ld int32
	var le, vQ, vR, a8, vS, lf, lg, vT, vU, vV, lh, li, lj, lk, L, ll int32
	var ep, lm, vW, vX, vY, eq, ln, vZ, v0, v1, cq, v2, v3, v4, v5, au int32
	var v6, cr, lo, lp, v7, v8, v9, lq, lr, Z, ls, wa, wb, wc, wd, N int32
	var lt, lu, we, wf, wg, lv, lw, wh, wi, wj, er, lx, wk, wl, wm, cs int32
	var wn, wo, wp, wq, aj, wr, ly, lz, lA, lB, lC, lD, lE, lF, ws, wt int32
	var wu, lG, lH, w, es, bX, wv, ww, wx, wy, x, lI, lJ, wz, wA, wB int32
	var lK, lL, wC, wD, wE, et, lM, wF, wG, wH, ct, wI, wJ, wK, wL, ak int32
	var wM, lN, lO, lP, lQ, lR, lS, lT, lU, wN, wO, wP, lV, lW, al, lX int32
	var lY, wQ, wR, wS, eu, lZ, wT, wU, wV, cu, wW, wX, wY, wZ, av, w0 int32
	var cv, l1, l2, w1, w2, w3, l3, l4, O, l5, ev, l6, w4, w5, w6, ew int32
	var l7, w7, w8, w9, cw, xa, xb, xc, xd, aw, xe, cx, l8, l9, xf, xg int32
	var xh, ma, mb, xi, xj, a9, xk, xl, bY, ex, xm, ba, mc, bb, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, mm, am, mn, mo, xn, xo, xp, ey, mp int32
	var xq, xr, xs, cy, xt, xu, xv, xw, bc, xx, cz, bZ, mq, mr, ms, mt int32
	var mu, mv, xy, xz, xA, mw, mx, an, my, mz, xB, xC, xD, ez, mA, xE int32
	var xF, xG, cA, xH, xI, xJ, xK, ax, xL, cB, mB, mC, xM, xN, xO, mD int32
	var mE, xP, xQ, bd, xR, xS, b0, eA, xT, be, mF, ao, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, P, mP, eB, mQ, xU, xV, xW, eC, mR, xX, xY int32
	var xZ, cC, x0, x1, x2, x3, bf, x4, cD, b1, mS, mT, mU, mV, mW, mX int32
	var x5, x6, x7, mY, mZ, Q, m0, eD, m1, x8, x9, ya, eE, m2, yb, yc int32
	var yd, cE, ye, yf, yg, yh, ay, yi, cF, m3, yj, yk, yl, m4, m5, ym int32
	var yn, bg, yo, yp, b2, eF, yq, bh, m6, bi, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, ap, ng, nh, ni, yr, ys, yt, eG, nj, yu, yv, yw, cG int32
	var yx, yy, yz, yA, bj, yB, cH, b3, nk, nl, nm, nn, no, yC, yD, yE int32
	var np, nq, R, eH, nr, yF, yG, yH, ns, yI, yJ, yK, cI, yL, yM, yN int32
	var yO, az, yP, cJ, nt, nu, yQ, yR, yS, nv, nw, aa, nx, ny, nz, yT int32
	var yU, yV, nA, yW, yX, yY, cK, yZ, y0, y1, y2, aA, y3, cL, nB, y4 int32
	var y5, y6, nC, nD, b4, nE, y7, y8, y9, nF, nG, nH, eI, eJ, nI, eK int32
	var nJ, eL, eM, eN, eO, nK, cM, cN, cO, dy, nL, dz, dA, dB, nM, b5 int32
	var b6, b7, nN, nO, nP, l, n, o, p, nQ, nR, eP, eQ, eR, aB, aC int32
	var nS, h, i, j, cP, cQ, cR, cS, ab, ac, ad, ae, af, r, s, t int32
	var u, y, z, A, B, C, S, T, D, E, F, nT, nU, nV, nW, nX int32
	var b8, cT, cU, cV, cW, cX, nY, nZ, eS, dC, dD, dE, dF, dG, dH, n0 int32
	var n1, cY, cZ, c0, c1, c2, bk, bl, bm, bn, bo, n2, n3, aD, aE, aF int32
	var aG, eT, aH, aI, aJ, aK, aL, n4, n5, c3, c4, c5, c6, bp, bq, br int32
	var bs, n6, n7, c7, c8, bt, n8, n9, U, V, eU, oa, ob, oc, za, zb int32
	var zc, eV, eW, od, oe, d, e, zd, of, ze, zf, eX, og, dI, zg, oh int32
	var oi, zh, zi, zj, zk, zl, zm, oj, eY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ot, qP, q3, uG, vh, vu, vK, vS, v6, wr, wM, w0, xe, xx, xL, x4
	_, _, _, _ = yi, yB, yP, y3
	ok = m.G0
	c = ok - 256
	m.G0 = c
	ol = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[23])))
	if eZ == 0 {
		goto bT
	}
	if eZ != l0 {
		goto bU
	}
	eY = 0
W:
	m.G0 = c + 256
	return eY
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e0 + 1
bV:
	e1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[23]))) = l0
	c9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24]))) = c9
	dJ = 0
	if c9 != 0 {
		goto bW
	}
	d = dJ
	e = 1
a:
	zd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[23])))
	if of == 0 {
		goto bX
	}
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[24])))
	if d^1|base.B2i32(zf == 0) != 0 {
		dI = of
		goto bY
	}
	eX = m.G1
	Fn4479(m, eX+22157, e, eX+1938)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[23])))
	if og == 0 {
		goto k
	}
	dI = og
bY:
	zg = m.G1
	*(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[23]))) = 0
	oh = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oh {
		goto k
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oi
	if oi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
k:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[23])))
	if zm != 0 {
		goto bZ
	}
	oj = -1
b0:
	eY = oj
	goto W
bU:
	om = m.G1
	on = m.G6
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+101785)
	a = m.M
	eY = -1
	goto W
bW:
	e2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e2 + 1
b1:
	e3 = m.G1
	e4 = m.Env.PyImport_AddModuleRef(m, e3+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[25]))) = e4
	if e4 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e5 = m.G1
	e6 = m.Env.PyImport_AddModuleRef(m, e5+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[26]))) = e6
	if e6 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e7 = 0
	dK = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[23])))
	oq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[25])))
	or = m.Env.PyObject_SetAttrString(m, op, dK+87779, oq)
	a = m.M
	if !(e7 <= or) {
		d = e7
		e = 1
		goto a
	}
	os = m.G7
	dL = *(*int32)(unsafe.Add(a, uint32(os)))
	if dL&-65536 == 51314688 {
		goto b2
	}
	e8 = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(dL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(dL)>>(uint(e8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM + 22162
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM + 57446
	e9 = c + 48
	ot = m.Env.PyOS_snprintf(m, e9, int32(200), dM+78798, c+e8)
	a = m.M
	fa = 1
	dN = 0
	ou = m.Env.PyErr_WarnEx(m, dN, e9, fa)
	a = m.M
	if ou < dN {
		d = dN
		e = fa
		goto a
	}
b2:
	fb = 0
	ov = m.G1
	fc = m.Env.PyTuple_New(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[27]))) = fc
	if fc == 0 {
		d = fb
		e = 1
		goto a
	}
	fd = 0
	fe = m.G1
	ff = m.Env.PyBytes_FromStringAndSize(m, fe+106588, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[28]))) = ff
	if ff == 0 {
		d = fd
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	fi = m.Env.PyUnicode_FromStringAndSize(m, fh+106588, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29]))) = fi
	if fi == 0 {
		d = fg
		e = 1
		goto a
	}
	dO = 0
	v = m.Env.PyBytes_FromStringAndSize(m, dO, int32(3120))
	a = m.M
	if v == dO {
		d = dO
		e = 1
		goto a
	}
	b9 = v + 16
	fj = 0
	fk = fj
	dP = fj
b3:
	ow = m.G1
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow+318704+dP))))
	bu = fk
	da = ox | 65280
	aM = dP + 1
b4:
	if da&1 == 0 {
		goto b5
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+318704+aM))))
	*(*uint8)(unsafe.Add(a, uint32(b9+bu))) = uint8(oz)
	fl = 1
	dc = bu + fl
	dd = aM + fl
b6:
	if 3120 <= uint32(dc) {
		goto b7
	}
	if da&512 == 0 {
		fk = dc
		dP = dd
		goto b3
	}
	bu = dc
	da = int32(uint32(da) >> 1)
	aM = dd
	goto b4
b7:
	if dd != 1968 {
		goto b8
	}
	dU = 0
	dV = dU
	de = dU
	dW = dU
b9:
	oD = m.G1
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD+318016+de))))
	fp = oE & 63
	fq = 0
	df = m.Env.PyUnicode_DecodeUTF8(m, b9+dV, fp, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = df
	if df == fq {
		dg = df
		goto X
	}
	if uint32(dW) < 18 {
		dg = df
		goto X
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dg = oF
X:
	if dg != 0 {
		goto ca
	}
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	d = 0
	e = 1
	goto a
b5:
	fm = aM + 2
	oA = m.G1
	fn = oA + 318704 + aM
	fo = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	dQ = fo & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(fn+1))))
	if fo <= -1 {
		goto cb
	}
	dR = fm
	db = ca
	dS = dQ
Z:
	dT = db + 3
	if dT == 0 {
		goto cc
	}
	base.MemoryCopy(m, b9+bu, b9+(bu-(dS+db))+-3, dT)
cc:
	dc = dT + bu
	dd = dR
	goto b6
cb:
	if !(base.I32_extend8_s(ca) < 0) {
		dR = fm
		db = ca & 31
		dS = ca<<2&384 + dQ
		goto Z
	}
	oB = m.G1
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(oB+318704+aM+2))))
	dR = aM + 3
	db = oC
	dS = ca<<7&16256 + dQ
	goto Z
b8:
	za = m.G1
	zb = m.G6
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	m.Env.PyErr_SetString(m, zc, za+77302)
	a = m.M
	eV = 1
	eW = 0
	od = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < od {
		d = eW
		e = eV
		goto a
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = oe
	if oe != 0 {
		d = eW
		e = eV
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = eW
	e = eV
	goto a
cd:
	dX = ft
	dh = -68
ce:
	fv = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+318624+dh+68))))
	fx = m.Env.PyBytes_FromStringAndSize(m, b9+dX, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv+939780+dh+868))) = fx
	if fx != 0 {
		goto cf
	}
	dY = 1
	dZ = 0
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fy {
		d = dZ
		e = dY
		goto a
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	if fz != 0 {
		d = dZ
		e = dY
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = dZ
	e = dY
	goto a
ca:
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(oG+939780+de+200))) = dg
	ft = dV + fp
	fu = dW + 1
	if fu != 150 {
		dV = ft
		de = de + 4
		dW = fu
		goto b9
	}
	goto cd
cg:
	fB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fB {
		goto aa
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fC
	if fC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	d0 = 200
ch:
	di = 1
	dj = 0
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH+939780+d0)))
	oJ = m.Env.PyObject_Hash(m, oI)
	a = m.M
	if oJ == -1 {
		d = dj
		e = di
		goto a
	}
	fD = d0 + 4
	if fD != 868 {
		d0 = fD
		goto ch
	}
	oK = m.G1
	fE = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[30]))) = fE
	if fE == 0 {
		d = dj
		e = di
		goto a
	}
	oL = m.G1
	fF = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[31]))) = fF
	if fF == 0 {
		d = dj
		e = di
		goto a
	}
	oM = m.G1
	fG = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[32]))) = fG
	if fG == 0 {
		d = dj
		e = di
		goto a
	}
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto e
	}
	fH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if fH == 0 {
		goto s
	}
	oO = m.G1
	cb = m.Env.PyUnicode_FromStringAndSize(m, oO+94580, int32(9))
	a = m.M
	if cb == 0 {
		goto s
	}
	cc = m.Env.PyObject_GetItem(m, fH, cb)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fI {
		goto ab
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fJ
	if fJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ab:
	if cc == 0 {
		goto s
	}
	fK = m.Env.PyObject_IsTrue(m, cc)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fL {
		goto ac
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fM
	if fM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ac:
	if fK == -1 {
		goto s
	}
	oP = m.G1
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[33]))) = fK
ci:
	oS = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = oS
	fO = 1
	cd = m.Env.PyTuple_Pack(m, fO, c)
	a = m.M
	if cd == 0 {
		goto cj
	}
	fP = m.G1
	fQ = Fn4463(m, 0, fP+769168, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[34]))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fR {
		fT = fQ
		goto ck
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fS
	if fS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cl:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[34])))
	fT = oU
ck:
	if fT != 0 {
		goto ad
	}
cj:
	oV = m.Env.PyErr_Occurred(m)
	a = m.M
	if oV == 0 {
		goto ad
	}
	d = fO
	e = 1
	goto a
cf:
	fA = dh + 4
	if fA != 0 {
		dX = dX + fw
		dh = fA
		goto ce
	}
	goto cg
e:
	oc = 1
	d = oc
	e = oc
	goto a
s:
	fN = 1
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[33]))) = fN
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR == 0 {
		goto ci
	}
	d = fN
	e = 1
	goto a
ad:
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW != 0 {
		goto e
	}
	d1 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[34])))
	fU = Fn4463(m, oX, d1+769256, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[35]))) = fU
	if fU != 0 {
		goto cm
	}
	oY = m.Env.PyErr_Occurred(m)
	a = m.M
	if oY != 0 {
		goto e
	}
cm:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[36])))
	if o0 == 0 {
		goto cn
	}
	d2 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[37])))
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[38])))
	o4 = m.Env.PyObject_SetAttr(m, o1, o2, o3)
	a = m.M
	if o4 < 0 {
		goto e
	}
cn:
	d3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d3 == 0 {
		goto e
	}
	o5 = m.G1
	o6 = m.Env.PyDict_GetItemString(m, d3, o5+22162)
	a = m.M
	if o6 != 0 {
		goto co
	}
	fV = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[23])))
	o8 = m.Env.PyDict_SetItemString(m, d3, fV+22162, o7)
	a = m.M
	if o8 < 0 {
		goto e
	}
co:
	o9 = Fn4464(m)
	a = m.M
	if o9 < 0 {
		goto e
	}
	pa = Fn4465(m)
	a = m.M
	if pa < 0 {
		goto e
	}
	pb = Fn4466(m)
	a = m.M
	if pb < 0 {
		goto e
	}
	pc = Fn4467(m)
	a = m.M
	if pc < 0 {
		goto e
	}
	pd = Fn4468(m)
	a = m.M
	if pd < 0 {
		goto e
	}
	pe = Fn4469(m)
	a = m.M
	if pe < 0 {
		goto e
	}
	dk = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[39])))
	bv = Fn4470(m, pg, dk, dk)
	a = m.M
	if bv == dk {
		goto e
	}
	fW = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[24])))
	pi = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[39])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, bv)
	a = m.M
	if 0 <= pj {
		goto cp
	}
	D = bv
	E = 1
	F = dk
g:
	nT = D
	nU = E
	nV = F
	nW = 0
cq:
	nX = 0
	b8 = nT
	cT = nU
	cU = nX
	cV = nV
	cW = nW
	cX = nX
w:
	nY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nY {
		goto ae
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nZ
	if nZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ae:
	eS = 0
	if cU == eS {
		cY = cT
		cZ = eS
		c0 = cV
		c1 = cW
		c2 = cX
		goto x
	}
	dC = cT
	dD = cU
	dE = eS
	dF = cV
	dG = cW
	dH = cX
cr:
	n0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n0 {
		cY = dC
		cZ = dE
		c0 = dF
		c1 = dG
		c2 = dH
		goto x
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n1
	if n1 != 0 {
		cY = dC
		cZ = dE
		c0 = dF
		c1 = dG
		c2 = dH
		goto x
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	cY = dC
	cZ = dE
	c0 = dF
	c1 = dG
	c2 = dH
x:
	if c2 == 0 {
		aD = cY
		aE = cZ
		aF = c0
		aG = c1
		goto m
	}
	bk = cY
	bl = cZ
	bm = c0
	bn = c1
	bo = c2
t:
	n2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < n2 {
		aD = bk
		aE = bl
		aF = bm
		aG = bn
		goto m
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = n3
	if n3 != 0 {
		aD = bk
		aE = bl
		aF = bm
		aG = bn
		goto m
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aD = bk
	aE = bl
	aF = bm
	aG = bn
m:
	eT = 0
	if aG == eT {
		c3 = aD
		c4 = eT
		c5 = aE
		c6 = aF
		goto y
	}
	aH = aD
	aI = eT
	aJ = aE
	aK = aF
	aL = aG
o:
	n4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < n4 {
		c3 = aH
		c4 = aI
		c5 = aJ
		c6 = aK
		goto y
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = n5
	if n5 != 0 {
		c3 = aH
		c4 = aI
		c5 = aJ
		c6 = aK
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	c3 = aH
	c4 = aI
	c5 = aJ
	c6 = aK
y:
	if c5 == 0 {
		c7 = c3
		c8 = c4
		bt = c6
		goto z
	}
	bp = c3
	bq = c4
	br = c5
	bs = c6
u:
	n6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < n6 {
		c7 = bp
		c8 = bq
		bt = bs
		goto z
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = n7
	if n7 != 0 {
		c7 = bp
		c8 = bq
		bt = bs
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c7 = bp
	c8 = bq
	bt = bs
z:
	if bt == 0 {
		goto A
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < n8 {
		goto A
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = n9
	if n9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if c8 != 0 {
		U = c7
		V = c8
		goto j
	}
	d = 1
	e = c7
	goto a
j:
	eU = 1
	oa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oa {
		d = eU
		e = U
		goto a
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ob
	if ob != 0 {
		d = eU
		e = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = eU
	e = U
	goto a
cp:
	fX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	dl = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[40])))
	bw = Fn4470(m, pl, dl, dl)
	a = m.M
	if bw == 0 {
		d = 1
		e = 2
		goto a
	}
	fZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[24])))
	pn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[40])))
	po = m.Env.PyDict_SetItem(m, pm, pn, bw)
	a = m.M
	if !(0 <= po) {
		D = bw
		E = 2
		F = dl
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f0 {
		goto ag
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f1
	if f1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ag:
	f2 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pp
	ce = 1
	pq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[42])))
	aN = Fn4470(m, pq, c+48, ce)
	a = m.M
	if aN == 0 {
		d = ce
		e = 3
		goto a
	}
	f3 = 3
	pr = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[41])))
	bx = Fn4471(m, aN, f4)
	a = m.M
	if bx == 0 {
		D = aN
		E = f3
		F = dl
		goto g
	}
	f5 = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[24])))
	pu = m.Env.PyDict_SetItem(m, pt, f4, bx)
	a = m.M
	if pu < f5 {
		l = aN
		n = f3
		o = bx
		p = f5
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f6 {
		goto ah
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f7
	if f7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ah:
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f8 {
		goto ai
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f9
	if f9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ai:
	d4 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	W = Fn4470(m, px, c+48, 2)
	a = m.M
	if W != 0 {
		goto cs
	}
	d = ce
	e = 4
	goto a
h:
	D = S
	E = T
	F = 0
	goto g
f:
	b8 = y
	cT = z
	cU = A
	cV = B
	cW = C
	cX = 0
	goto w
d:
	y = r
	z = s
	A = t
	B = u
	C = 0
	goto f
i:
	dC = ab
	dD = ac
	dE = ad
	dF = 0
	dG = ae
	dH = af
	goto cr
p:
	ab = cP
	ac = cQ
	ad = 0
	ae = cR
	af = cS
	goto i
b:
	cP = h
	cQ = i
	cR = 0
	cS = j
	goto p
aj:
	h = 36
	i = b
	j = nS
	goto b
l:
	h = aB
	i = aC
	j = 0
	goto b
B:
	ab = eP
	ac = b
	ad = eQ
	ae = 0
	af = eR
	goto i
ak:
	eP = nQ
	eQ = 0
	eR = nR
	goto B
c:
	y = l
	z = n
	A = o
	B = 0
	C = p
	goto f
cs:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[44])))
	dm = 4
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[43])))
	by = Fn4471(m, W, gc)
	a = m.M
	if by == 0 {
		S = W
		T = dm
		goto h
	}
	gd = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[24])))
	pA = m.Env.PyDict_SetItem(m, pz, gc, by)
	a = m.M
	if pA < gd {
		r = W
		s = dm
		t = by
		u = gd
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto al
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gf
	if gf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	bz = Fn4471(m, W, gb)
	a = m.M
	if bz == 0 {
		S = W
		T = dm
		goto h
	}
	gg = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[24])))
	pD = m.Env.PyDict_SetItem(m, pC, gb, bz)
	a = m.M
	if pD < gg {
		l = W
		n = dm
		o = bz
		p = gg
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gh {
		goto am
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi
	if gi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
am:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto an
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	d5 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[48])))
	X = Fn4470(m, pG, c+48, 2)
	a = m.M
	if X == 0 {
		d = ce
		e = 5
		goto a
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[47])))
	dn = 5
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	bA = Fn4471(m, X, gn)
	a = m.M
	if bA == 0 {
		S = X
		T = dn
		goto h
	}
	gp = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[24])))
	pJ = m.Env.PyDict_SetItem(m, pI, gn, bA)
	a = m.M
	if pJ < gp {
		r = X
		s = dn
		t = bA
		u = gp
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gq {
		goto ao
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gr
	if gr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ao:
	bB = Fn4471(m, X, gm)
	a = m.M
	if bB == 0 {
		S = X
		T = dn
		goto h
	}
	gs = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[24])))
	pM = m.Env.PyDict_SetItem(m, pL, gm, bB)
	a = m.M
	if pM < gs {
		l = X
		n = dn
		o = bB
		p = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ap:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	d6 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[51])))
	Y = Fn4470(m, pP, c+48, 2)
	a = m.M
	if Y == 0 {
		d = ce
		e = 6
		goto a
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[50])))
	do = 6
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49])))
	bC = Fn4471(m, Y, gz)
	a = m.M
	if bC == 0 {
		S = Y
		T = do
		goto h
	}
	gA = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[24])))
	pS = m.Env.PyDict_SetItem(m, pR, gz, bC)
	a = m.M
	if pS < gA {
		r = Y
		s = do
		t = bC
		u = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gB {
		goto ar
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gC
	if gC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ar:
	bD = Fn4471(m, Y, gy)
	a = m.M
	if bD == 0 {
		S = Y
		T = do
		goto h
	}
	gD = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[24])))
	pV = m.Env.PyDict_SetItem(m, pU, gy, bD)
	a = m.M
	if pV < gD {
		l = Y
		n = do
		o = bD
		p = gD
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		goto as
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
as:
	gG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gG {
		goto at
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gH
	if gH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	gI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pW
	gJ = 1
	pX = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[53])))
	aO = Fn4470(m, pX, c+48, gJ)
	a = m.M
	if aO == 0 {
		d = gJ
		e = 8
		goto a
	}
	gK = 8
	pY = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[52])))
	bE = Fn4471(m, aO, gL)
	a = m.M
	if bE == 0 {
		S = aO
		T = gK
		goto h
	}
	gM = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[24])))
	p1 = m.Env.PyDict_SetItem(m, p0, gL, bE)
	a = m.M
	if p1 < gM {
		l = aO
		n = gK
		o = bE
		p = gM
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gN {
		goto au
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gO
	if gO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto av
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gQ
	if gQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	gR = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p2
	gS = 1
	p3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
	aP = Fn4470(m, p3, c+48, gS)
	a = m.M
	if aP == 0 {
		d = gS
		e = 9
		goto a
	}
	gT = 9
	p4 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[54])))
	bF = Fn4471(m, aP, gU)
	a = m.M
	if bF == 0 {
		S = aP
		T = gT
		goto h
	}
	gV = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[24])))
	p7 = m.Env.PyDict_SetItem(m, p6, gU, bF)
	a = m.M
	if p7 < gV {
		l = aP
		n = gT
		o = bF
		p = gV
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gW {
		goto aw
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gX
	if gX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aw:
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	g0 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p8
	g1 = 1
	p9 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[57])))
	aQ = Fn4470(m, p9, c+48, g1)
	a = m.M
	if aQ == 0 {
		d = g1
		e = 10
		goto a
	}
	g2 = 10
	qa = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[56])))
	bG = Fn4471(m, aQ, g3)
	a = m.M
	if bG == 0 {
		S = aQ
		T = g2
		goto h
	}
	g4 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[24])))
	qd = m.Env.PyDict_SetItem(m, qc, g3, bG)
	a = m.M
	if qd < g4 {
		l = aQ
		n = g2
		o = bG
		p = g4
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g5 {
		goto ay
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g6
	if g6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ay:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto az
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
az:
	g9 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qe
	k = 1
	qf = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[59])))
	aR = Fn4470(m, qf, c+48, k)
	a = m.M
	if aR == 0 {
		d = k
		e = 11
		goto a
	}
	ha = 11
	qg = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[58])))
	bH = Fn4471(m, aR, hb)
	a = m.M
	if bH == 0 {
		S = aR
		T = ha
		goto h
	}
	hc = 0
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[24])))
	qj = m.Env.PyDict_SetItem(m, qi, hb, bH)
	a = m.M
	if qj < hc {
		l = aR
		n = ha
		o = bH
		p = hc
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hd {
		goto aA
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = he
	if he != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aA:
	hf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hf {
		goto aB
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hg
	if hg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aB:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[40])))
	aq = Fn4472(m, ql)
	a = m.M
	if aq == 0 {
		d = k
		e = 13
		goto a
	}
	qm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[60])))
	qn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(qn)+72))
	if hi == 0 {
		goto ct
	}
	qo = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, aq, hh)
	a = m.M
	aS = qo
cu:
	if aS != 0 {
		goto cv
	}
	D = aq
	E = 13
	F = 0
	goto g
ct:
	qp = m.Env.PyObject_GetAttr(m, aq, hh)
	a = m.M
	aS = qp
	goto cu
cv:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hj {
		goto aC
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk
	if hk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aC:
	dp = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[61])))
	qs = m.Env.PyObject_RichCompare(m, aS, qr, int32(5))
	a = m.M
	hl = Fn4473(m, qs)
	a = m.M
	if !(dp <= hl) {
		h = 13
		i = aS
		j = dp
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hm {
		goto aD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hn
	if hn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aD:
	if hl == 0 {
		goto cw
	}
	ho = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[39])))
	aT = Fn4470(m, qu, c+48, 1)
	a = m.M
	if aT != 0 {
		goto cx
	}
	d = 1
	e = 14
	goto a
q:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto cy
	}
	d = k
	e = 22
	goto a
aE:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	goto q
cw:
	hv = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[63])))
	aU = Fn4470(m, qA, c+48, 1)
	a = m.M
	if aU != 0 {
		goto cz
	}
	d = 1
	e = 19
	goto a
cx:
	qv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[62])))
	bI = Fn4471(m, aT, hp)
	a = m.M
	if bI == 0 {
		h = 14
		i = aT
		j = dp
		goto b
	}
	hq = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[24])))
	qy = m.Env.PyDict_SetItem(m, qx, hp, bI)
	a = m.M
	if !(hq <= qy) {
		y = bI
		z = 14
		A = aT
		B = hq
		C = 0
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hr {
		goto aF
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hs
	if hs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto q
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hu
	if hu == 0 {
		hC = aT
		goto aE
	}
	goto q
cz:
	qB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[62])))
	bJ = Fn4471(m, aU, hw)
	a = m.M
	if bJ == 0 {
		h = 19
		i = aU
		j = dp
		goto b
	}
	hx = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[24])))
	qE = m.Env.PyDict_SetItem(m, qD, hw, bJ)
	a = m.M
	if !(hx <= qE) {
		y = bJ
		z = 19
		A = aU
		B = hx
		C = 0
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto aG
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aG:
	hA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hA {
		goto q
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	if hB != 0 {
		goto q
	}
	hC = aU
	goto aE
cy:
	hD = 0
	d7 = 22
	hE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[64])))
	qG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[65])))
	qH = m.Env.PyDict_SetItem(m, G, qF, qG)
	a = m.M
	if qH < hD {
		h = d7
		i = G
		j = hD
		goto b
	}
	d8 = 0
	hF = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[66])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[49])))
	qK = m.Env.PyDict_SetItem(m, G, qI, qJ)
	a = m.M
	if qK < d8 {
		h = d7
		i = G
		j = d8
		goto b
	}
	cf = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[67])))
	qM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[68])))
	qN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[24])))
	qO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[69])))
	ar = Fn4474(m, cf+768896, qL, qM, qN, qO)
	a = m.M
	if ar == 0 {
		h = d7
		i = G
		j = d8
		goto b
	}
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = G
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
	if cg == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	hG = 0
	hH = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[24])))
	qR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[67])))
	qS = m.Env.PyDict_SetItem(m, qQ, qR, ar)
	a = m.M
	if !(hG <= qS) {
		D = ar
		E = 22
		F = hG
		goto g
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto aH
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = k
		e = 29
		goto a
	}
	hK = 0
	d9 = 29
	hL = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[70])))
	qU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[71])))
	qV = m.Env.PyDict_SetItem(m, H, qT, qU)
	a = m.M
	if qV < hK {
		D = H
		E = d9
		F = hK
		goto g
	}
	ea = 0
	hM = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[66])))
	qX = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[71])))
	qY = m.Env.PyDict_SetItem(m, H, qW, qX)
	a = m.M
	if qY < ea {
		D = H
		E = d9
		F = ea
		goto g
	}
	ch = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[72])))
	q0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[68])))
	q1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[24])))
	q2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[73])))
	as = Fn4474(m, ch+768912, qZ, q0, q1, q2)
	a = m.M
	if as == 0 {
		D = H
		E = d9
		F = ea
		goto g
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = H
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci + 1
	if ci == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	eb = 0
	hN = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[24])))
	q5 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[72])))
	q6 = m.Env.PyDict_SetItem(m, q4, q5, as)
	a = m.M
	if !(eb <= q6) {
		h = 29
		i = as
		j = eb
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	hQ = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[74])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[68])))
	b = Fn4475(m, q7, q8)
	a = m.M
	if b == 0 {
		d = k
		e = 36
		goto a
	}
	f = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if f == 0 {
		nS = eb
		goto aj
	}
	hR = 0
	q = 36
	hS = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[75])))
	ra = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[76])))
	rb = m.Env.PyDict_SetItem(m, f, q9, ra)
	a = m.M
	if rb < hR {
		r = f
		s = q
		t = b
		u = hR
		goto d
	}
	hT = 0
	hU = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[77])))
	rd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[76])))
	re = m.Env.PyDict_SetItem(m, f, rc, rd)
	a = m.M
	if re < hT {
		r = f
		s = q
		t = b
		u = hT
		goto d
	}
	hV = 0
	hW = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[78])))
	rg = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[76])))
	rh = m.Env.PyDict_SetItem(m, f, rf, rg)
	a = m.M
	if rh < hV {
		r = f
		s = q
		t = b
		u = hV
		goto d
	}
	hX = 0
	hY = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[79])))
	rj = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[76])))
	rk = m.Env.PyDict_SetItem(m, f, ri, rj)
	a = m.M
	if rk < hX {
		r = f
		s = q
		t = b
		u = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[80])))
	rm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[76])))
	rn = m.Env.PyDict_SetItem(m, f, rl, rm)
	a = m.M
	if rn < hZ {
		r = f
		s = q
		t = b
		u = hZ
		goto d
	}
	h1 = 0
	h2 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[81])))
	rp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[82])))
	rq = m.Env.PyDict_SetItem(m, f, ro, rp)
	a = m.M
	if rq < h1 {
		r = f
		s = q
		t = b
		u = h1
		goto d
	}
	h3 = 0
	h4 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[83])))
	rs = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[84])))
	rt = m.Env.PyDict_SetItem(m, f, rr, rs)
	a = m.M
	if rt < h3 {
		r = f
		s = q
		t = b
		u = h3
		goto d
	}
	h5 = 0
	h6 = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[64])))
	rv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[65])))
	rw = m.Env.PyDict_SetItem(m, f, ru, rv)
	a = m.M
	if rw < h5 {
		r = f
		s = q
		t = b
		u = h5
		goto d
	}
	h7 = 0
	h8 = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[85])))
	ry = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[84])))
	rz = m.Env.PyDict_SetItem(m, f, rx, ry)
	a = m.M
	if rz < h7 {
		r = f
		s = q
		t = b
		u = h7
		goto d
	}
	h9 = 0
	ia = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[86])))
	rB = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[84])))
	rC = m.Env.PyDict_SetItem(m, f, rA, rB)
	a = m.M
	if rC < h9 {
		r = f
		s = q
		t = b
		u = h9
		goto d
	}
	ib = 0
	ic = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[87])))
	rE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[84])))
	rF = m.Env.PyDict_SetItem(m, f, rD, rE)
	a = m.M
	if rF < ib {
		r = f
		s = q
		t = b
		u = ib
		goto d
	}
	id = 0
	ie = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[88])))
	rH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[84])))
	rI = m.Env.PyDict_SetItem(m, f, rG, rH)
	a = m.M
	if rI < id {
		r = f
		s = q
		t = b
		u = id
		goto d
	}
	ig = 0
	ih = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[89])))
	rK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[84])))
	rL = m.Env.PyDict_SetItem(m, f, rJ, rK)
	a = m.M
	if rL < ig {
		r = f
		s = q
		t = b
		u = ig
		goto d
	}
	ii = 0
	ij = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[90])))
	rN = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[84])))
	rO = m.Env.PyDict_SetItem(m, f, rM, rN)
	a = m.M
	if rO < ii {
		r = f
		s = q
		t = b
		u = ii
		goto d
	}
	ik = 0
	il = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[91])))
	rQ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[92])))
	rR = m.Env.PyDict_SetItem(m, f, rP, rQ)
	a = m.M
	if rR < ik {
		r = f
		s = q
		t = b
		u = ik
		goto d
	}
	im = 0
	in = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[93])))
	rT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[92])))
	rU = m.Env.PyDict_SetItem(m, f, rS, rT)
	a = m.M
	if rU < im {
		r = f
		s = q
		t = b
		u = im
		goto d
	}
	io = 0
	ip = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[94])))
	rW = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[95])))
	rX = m.Env.PyDict_SetItem(m, f, rV, rW)
	a = m.M
	if rX < io {
		r = f
		s = q
		t = b
		u = io
		goto d
	}
	iq = 0
	ir = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[96])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[84])))
	r0 = m.Env.PyDict_SetItem(m, f, rY, rZ)
	a = m.M
	if r0 < iq {
		l = f
		n = q
		o = b
		p = iq
		goto c
	}
	is = 0
	it = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[97])))
	r2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[98])))
	r3 = m.Env.PyDict_SetItem(m, f, r1, r2)
	a = m.M
	if r3 < is {
		l = f
		n = q
		o = b
		p = is
		goto c
	}
	iu = 0
	iv = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[99])))
	r5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[100])))
	r6 = m.Env.PyDict_SetItem(m, f, r4, r5)
	a = m.M
	if r6 < iu {
		l = f
		n = q
		o = b
		p = iu
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r8 = m.G9
	r9 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[101])))
	if r7 != r8 {
		goto cA
	}
	sa = m.Env.PyDict_SetItem(m, b, iw, f)
	a = m.M
	ix = sa
cB:
	iy = 0
	if ix < iy {
		l = f
		n = q
		o = b
		p = iy
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iz {
		goto aJ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iA
	if iA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	ec = 37
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[44])))
	bK = Fn4472(m, sd)
	a = m.M
	if bK == 0 {
		aB = ec
		aC = b
		goto l
	}
	se = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = se
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	sf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[102])))
	if aV == dq {
		cP = ec
		cQ = b
		cR = bK
		cS = dq
		goto p
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iB + 1
cC:
	aW = m.Env.PyObject_Vectorcall(m, bK, c+52, int32(-2147483648), aV)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aK:
	iE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iE {
		goto aL
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iF
	if iF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	if aW == 0 {
		h = ec
		i = b
		j = dq
		goto b
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sh = m.G9
	si = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[75])))
	if sg != sh {
		goto cD
	}
	sj = m.Env.PyDict_SetItem(m, b, iG, aW)
	a = m.M
	iH = sj
cE:
	iI = 0
	if iI <= iH {
		goto cF
	}
	y = aW
	z = 37
	A = b
	B = iI
	C = 0
	goto f
cA:
	sb = m.Env.PyObject_SetItem(m, b, iw, f)
	a = m.M
	ix = sb
	goto cB
cD:
	sk = m.Env.PyObject_SetItem(m, b, iG, aW)
	a = m.M
	iH = sk
	goto cE
cF:
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto aM
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	ed = 38
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[44])))
	bL = Fn4472(m, sm)
	a = m.M
	if bL == 0 {
		aB = ed
		aC = b
		goto l
	}
	sn = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sn
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dr
	so = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[102])))
	if aX == dr {
		eP = ed
		eQ = bL
		eR = dr
		goto B
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iL + 1
cG:
	aY = m.Env.PyObject_Vectorcall(m, bL, c+52, int32(-2147483648), aX)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iM {
		goto aN
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iN
	if iN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aN:
	iO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iO {
		goto aO
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iP
	if iP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if aY == 0 {
		nQ = ed
		nR = dr
		goto ak
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sq = m.G9
	sr = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[77])))
	if sp != sq {
		goto cH
	}
	ss = m.Env.PyDict_SetItem(m, b, iQ, aY)
	a = m.M
	iR = ss
cI:
	iS = 0
	if iS <= iR {
		goto cJ
	}
	y = aY
	z = 38
	A = b
	B = iS
	C = 0
	goto f
cH:
	st = m.Env.PyObject_SetItem(m, b, iQ, aY)
	a = m.M
	iR = st
	goto cI
cJ:
	iT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iT {
		goto aP
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iU
	if iU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aP:
	ee = 39
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[44])))
	bM = Fn4472(m, sv)
	a = m.M
	if bM == 0 {
		aB = ee
		aC = b
		goto l
	}
	sw = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sw
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ds
	sx = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[102])))
	if aZ == ds {
		cP = ee
		cQ = b
		cR = ds
		cS = bM
		goto p
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iV {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iV + 1
cK:
	a0 = m.Env.PyObject_Vectorcall(m, bM, c+52, int32(-2147483648), aZ)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iW {
		goto aQ
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iX
	if iX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	iY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aR:
	if a0 == 0 {
		i0 = 0
		ab = ee
		ac = b
		ad = i0
		ae = ds
		af = i0
		goto i
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sz = m.G9
	sA = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[78])))
	if sy != sz {
		goto cL
	}
	sB = m.Env.PyDict_SetItem(m, b, i1, a0)
	a = m.M
	i2 = sB
cM:
	i3 = 0
	if i3 <= i2 {
		goto cN
	}
	y = a0
	z = 39
	A = b
	B = i3
	C = 0
	goto f
cL:
	sC = m.Env.PyObject_SetItem(m, b, i1, a0)
	a = m.M
	i2 = sC
	goto cM
cN:
	i4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aS:
	ef = 40
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[44])))
	bN = Fn4472(m, sE)
	a = m.M
	if bN == 0 {
		aB = ef
		aC = b
		goto l
	}
	sF = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sF
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dt
	sG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[102])))
	if a1 == dt {
		cP = ef
		cQ = b
		cR = bN
		cS = dt
		goto p
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i6 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = i6 + 1
cO:
	a2 = m.Env.PyObject_Vectorcall(m, bN, c+52, int32(-2147483648), a1)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i7 {
		goto aT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = i8
	if i8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aT:
	i9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i9 {
		goto aU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ja
	if ja != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aU:
	if a2 == 0 {
		h = ef
		i = b
		j = dt
		goto b
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sI = m.G9
	sJ = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[79])))
	if sH != sI {
		goto cP
	}
	sK = m.Env.PyDict_SetItem(m, b, jb, a2)
	a = m.M
	jc = sK
cQ:
	jd = 0
	if jd <= jc {
		goto cR
	}
	y = a2
	z = 40
	A = b
	B = jd
	C = 0
	goto f
cP:
	sL = m.Env.PyObject_SetItem(m, b, jb, a2)
	a = m.M
	jc = sL
	goto cQ
cR:
	je = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < je {
		goto aV
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jf
	if jf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aV:
	eg = 41
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[44])))
	bO = Fn4472(m, sN)
	a = m.M
	if bO == 0 {
		aB = eg
		aC = b
		goto l
	}
	sO = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sO
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	sP = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[102])))
	if a3 == du {
		eP = eg
		eQ = bO
		eR = du
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jg {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = jg + 1
cS:
	a4 = m.Env.PyObject_Vectorcall(m, bO, c+52, int32(-2147483648), a3)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto aW
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aW:
	jj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jj {
		goto aX
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jk
	if jk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aX:
	if a4 == 0 {
		nQ = eg
		nR = du
		goto ak
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sR = m.G9
	sS = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[80])))
	if sQ != sR {
		goto cT
	}
	sT = m.Env.PyDict_SetItem(m, b, jl, a4)
	a = m.M
	jm = sT
cU:
	jn = 0
	if jn <= jm {
		goto cV
	}
	y = a4
	z = 41
	A = b
	B = jn
	C = 0
	goto f
cT:
	sU = m.Env.PyObject_SetItem(m, b, jl, a4)
	a = m.M
	jm = sU
	goto cU
cV:
	jo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	eh = 42
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[44])))
	bP = Fn4472(m, sW)
	a = m.M
	if bP == 0 {
		aB = eh
		aC = b
		goto l
	}
	sX = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sX
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dv
	sY = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[102])))
	if a5 == dv {
		cP = eh
		cQ = b
		cR = dv
		cS = bP
		goto p
	}
	jq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = jq + 1
cW:
	a6 = m.Env.PyObject_Vectorcall(m, bP, c+52, int32(-2147483648), a5)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jr {
		goto aZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = js
	if js != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aZ:
	jt = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jt {
		goto a0
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ju
	if ju != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a0:
	if a6 == 0 {
		jv = 0
		ab = eh
		ac = b
		ad = jv
		ae = dv
		af = jv
		goto i
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s0 = m.G9
	s1 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[81])))
	if sZ != s0 {
		goto cX
	}
	s2 = m.Env.PyDict_SetItem(m, b, jw, a6)
	a = m.M
	jx = s2
cY:
	jy = 0
	if jy <= jx {
		goto cZ
	}
	y = a6
	z = 42
	A = b
	B = jy
	C = 0
	goto f
cX:
	s3 = m.Env.PyObject_SetItem(m, b, jw, a6)
	a = m.M
	jx = s3
	goto cY
cZ:
	jz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jz {
		goto a1
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jA
	if jA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s5 = m.G9
	s6 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[83])))
	if s4 != s5 {
		goto c0
	}
	s7 = m.G5
	s8 = m.Env.PyDict_SetItem(m, b, jB, s7)
	a = m.M
	jC = s8
c1:
	jD = 0
	if jD <= jC {
		goto c2
	}
	h = 43
	i = b
	j = jD
	goto b
c0:
	s9 = m.G5
	ta = m.Env.PyObject_SetItem(m, b, jB, s9)
	a = m.M
	jC = ta
	goto c1
c2:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tc = m.G9
	td = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[64])))
	if tb != tc {
		goto c3
	}
	te = m.G5
	tf = m.Env.PyDict_SetItem(m, b, jE, te)
	a = m.M
	jF = tf
c4:
	jG = 0
	if jG <= jF {
		goto c5
	}
	h = 44
	i = b
	j = jG
	goto b
c3:
	tg = m.G5
	th = m.Env.PyObject_SetItem(m, b, jE, tg)
	a = m.M
	jF = th
	goto c4
c5:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G9
	tk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[85])))
	if ti != tj {
		goto c6
	}
	tl = m.G5
	tm = m.Env.PyDict_SetItem(m, b, jH, tl)
	a = m.M
	jI = tm
c7:
	jJ = 0
	if jJ <= jI {
		goto c8
	}
	h = 45
	i = b
	j = jJ
	goto b
c6:
	tn = m.G5
	to = m.Env.PyObject_SetItem(m, b, jH, tn)
	a = m.M
	jI = to
	goto c7
c8:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tq = m.G9
	tr = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[86])))
	if tp != tq {
		goto c9
	}
	ts = m.G5
	tt = m.Env.PyDict_SetItem(m, b, jK, ts)
	a = m.M
	jL = tt
da:
	jM = 0
	if jM <= jL {
		goto db
	}
	h = 46
	i = b
	j = jM
	goto b
c9:
	tu = m.G5
	tv = m.Env.PyObject_SetItem(m, b, jK, tu)
	a = m.M
	jL = tv
	goto da
db:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tx = m.G9
	ty = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[87])))
	if tw != tx {
		goto dc
	}
	tz = m.G5
	tA = m.Env.PyDict_SetItem(m, b, jN, tz)
	a = m.M
	jO = tA
dd:
	jP = 0
	if jP <= jO {
		goto de
	}
	h = 47
	i = b
	j = jP
	goto b
dc:
	tB = m.G5
	tC = m.Env.PyObject_SetItem(m, b, jN, tB)
	a = m.M
	jO = tC
	goto dd
de:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = m.G9
	tF = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[88])))
	if tD != tE {
		goto df
	}
	tG = m.G5
	tH = m.Env.PyDict_SetItem(m, b, jQ, tG)
	a = m.M
	jR = tH
dg:
	jS = 0
	if jS <= jR {
		goto dh
	}
	h = 48
	i = b
	j = jS
	goto b
df:
	tI = m.G5
	tJ = m.Env.PyObject_SetItem(m, b, jQ, tI)
	a = m.M
	jR = tJ
	goto dg
dh:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tL = m.G9
	tM = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[89])))
	if tK != tL {
		goto di
	}
	tN = m.G5
	tO = m.Env.PyDict_SetItem(m, b, jT, tN)
	a = m.M
	jU = tO
dj:
	jV = 0
	if jV <= jU {
		goto dk
	}
	h = 49
	i = b
	j = jV
	goto b
di:
	tP = m.G5
	tQ = m.Env.PyObject_SetItem(m, b, jT, tP)
	a = m.M
	jU = tQ
	goto dj
dk:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tS = m.G9
	tT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[90])))
	if tR != tS {
		goto dl
	}
	tU = m.G5
	tV = m.Env.PyDict_SetItem(m, b, jW, tU)
	a = m.M
	jX = tV
dm:
	jY = 0
	if jY <= jX {
		goto dn
	}
	h = 50
	i = b
	j = jY
	goto b
dl:
	tW = m.G5
	tX = m.Env.PyObject_SetItem(m, b, jW, tW)
	a = m.M
	jX = tX
	goto dm
dn:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tZ = m.G9
	t0 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[91])))
	if tY != tZ {
		goto do
	}
	t1 = m.G5
	t2 = m.Env.PyDict_SetItem(m, b, jZ, t1)
	a = m.M
	j0 = t2
dp:
	j1 = 0
	if j1 <= j0 {
		goto dq
	}
	h = 51
	i = b
	j = j1
	goto b
do:
	t3 = m.G5
	t4 = m.Env.PyObject_SetItem(m, b, jZ, t3)
	a = m.M
	j0 = t4
	goto dp
dq:
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t6 = m.G9
	t7 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[93])))
	if t5 != t6 {
		goto dr
	}
	t8 = m.G5
	t9 = m.Env.PyDict_SetItem(m, b, j2, t8)
	a = m.M
	j3 = t9
ds:
	j4 = 0
	if j4 <= j3 {
		goto dt
	}
	h = 52
	i = b
	j = j4
	goto b
dr:
	ua = m.G5
	ub = m.Env.PyObject_SetItem(m, b, j2, ua)
	a = m.M
	j3 = ub
	goto ds
dt:
	uc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ud = m.G9
	ue = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[94])))
	if uc != ud {
		goto du
	}
	uf = m.G26
	ug = m.Env.PyDict_SetItem(m, b, j5, uf)
	a = m.M
	j6 = ug
dv:
	j7 = 0
	if j7 <= j6 {
		goto dw
	}
	h = 53
	i = b
	j = j7
	goto b
du:
	uh = m.G26
	ui = m.Env.PyObject_SetItem(m, b, j5, uh)
	a = m.M
	j6 = ui
	goto dv
dw:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uk = m.G9
	ul = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[96])))
	if uj != uk {
		goto dx
	}
	um = m.G5
	un = m.Env.PyDict_SetItem(m, b, j8, um)
	a = m.M
	j9 = un
dy:
	ka = 0
	if ka <= j9 {
		goto dz
	}
	h = 54
	i = b
	j = ka
	goto b
dx:
	uo = m.G5
	up = m.Env.PyObject_SetItem(m, b, j8, uo)
	a = m.M
	j9 = up
	goto dy
dz:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ur = m.G9
	us = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[97])))
	if uq != ur {
		goto dA
	}
	ut = m.G5
	uu = m.Env.PyDict_SetItem(m, b, kb, ut)
	a = m.M
	kc = uu
dB:
	kd = 0
	if kd <= kc {
		goto dC
	}
	h = 55
	i = b
	j = kd
	goto b
dA:
	uv = m.G5
	uw = m.Env.PyObject_SetItem(m, b, kb, uv)
	a = m.M
	kc = uw
	goto dB
dC:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uy = m.G9
	uz = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[99])))
	if ux != uy {
		goto dD
	}
	uA = m.G5
	uB = m.Env.PyDict_SetItem(m, b, ke, uA)
	a = m.M
	kf = uB
dE:
	ei = 0
	if ei <= kf {
		goto dF
	}
	h = 56
	i = b
	j = ei
	goto b
dD:
	uC = m.G5
	uD = m.Env.PyObject_SetItem(m, b, ke, uC)
	a = m.M
	kf = uD
	goto dE
dF:
	kg = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[74])))
	uF = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[27])))
	I = Fn4476(m, uE, uF, b)
	a = m.M
	if I == 0 {
		nS = ei
		goto aj
	}
	uG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dw = 35
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[43])))
	bQ = Fn4472(m, uI)
	a = m.M
	if bQ == 0 {
		kh = 0
		y = I
		z = dw
		A = b
		B = kh
		C = kh
		goto f
	}
	uJ = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uJ
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dx
	uK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[103])))
	if a7 == dx {
		y = I
		z = dw
		A = b
		B = bQ
		C = dx
		goto f
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ki {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ki + 1
dG:
	cj = m.Env.PyObject_Vectorcall(m, bQ, c+52, int32(-2147483648), a7)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kj {
		goto a2
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kk
	if kk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kl {
		goto a3
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = km
	if km != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a3:
	if cj == 0 {
		l = I
		n = dw
		o = b
		p = dx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kn
	bR = Fn4477(m, cj, c+52, -2147483647)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ko {
		goto a4
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kp
	if kp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a4:
	if bR == 0 {
		l = I
		n = dw
		o = b
		p = kn
		goto c
	}
	kq = 0
	kr = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[24])))
	uM = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[74])))
	uN = m.Env.PyDict_SetItem(m, uL, uM, bR)
	a = m.M
	if !(kq <= uN) {
		b8 = I
		cT = 36
		cU = b
		cV = kq
		cW = 0
		cX = bR
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ks {
		goto a5
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt
	if kt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a5:
	ku = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ku {
		goto a6
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kv
	if kv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kw {
		goto a7
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kx
	if kx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a7:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[74])))
	bS = Fn4472(m, uP)
	a = m.M
	if bS == 0 {
		d = k
		e = 59
		goto a
	}
	uQ = m.G58
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bS
	bT = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if bT == 0 {
		nP = bS
		goto a8
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ky {
		goto a9
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kz
	if kz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a9:
	uR = m.G13
	bU = Fn4478(m, uR, bT)
	a = m.M
	if bU == 0 {
		nO = bT
		goto ba
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto bb
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bU
	uS = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uS
	bV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if bV == 0 {
		nP = bU
		goto a8
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto bc
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bc:
	uT = m.G9
	bW = Fn4478(m, uT, bV)
	a = m.M
	if bW == 0 {
		nO = bV
		goto ba
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kE {
		goto bd
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kF
	if kF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bd:
	kG = 0
	kH = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[24])))
	uV = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[104])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, bW)
	a = m.M
	if kG <= uW {
		goto dH
	}
	h = 59
	i = bW
	j = kG
	goto b
a8:
	h = 59
	i = nP
	j = 0
	goto b
ba:
	D = nO
	E = 59
	F = 0
	goto g
dH:
	kI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kI {
		goto be
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kJ
	if kJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
be:
	ej = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	uY = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[105])))
	uZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[32])))
	u0 = m.Env.PyDict_SetItem(m, uX, uY, uZ)
	a = m.M
	if !(0 <= u0) {
		d = k
		e = 60
		goto a
	}
	kK = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[106])))
	u2 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[68])))
	g = Fn4475(m, u1, u2)
	a = m.M
	if g == 0 {
		d = k
		e = 63
		goto a
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u4 = m.G9
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[107])))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[108])))
	if u3 != u4 {
		goto dI
	}
	u5 = m.Env.PyDict_SetItem(m, g, kN, kM)
	a = m.M
	kO = u5
dJ:
	ek = 0
	if ek <= kO {
		goto dK
	}
	h = 64
	i = g
	j = ek
	goto b
dI:
	u6 = m.Env.PyObject_SetItem(m, g, kN, kM)
	a = m.M
	kO = u6
	goto dJ
dK:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		h = 66
		i = g
		j = ek
		goto b
	}
	kP = 0
	el = 66
	kQ = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[64])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[71])))
	u9 = m.Env.PyDict_SetItem(m, J, u7, u8)
	a = m.M
	if u9 < kP {
		l = J
		n = el
		o = g
		p = kP
		goto c
	}
	em = 0
	kR = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[66])))
	vb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[109])))
	vc = m.Env.PyDict_SetItem(m, J, va, vb)
	a = m.M
	if vc < em {
		l = J
		n = el
		o = g
		p = em
		goto c
	}
	ck = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[110])))
	ve = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[68])))
	vf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[24])))
	vg = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[111])))
	ag = Fn4474(m, ck+768928, vd, ve, vf, vg)
	a = m.M
	if ag == 0 {
		l = J
		n = el
		o = g
		p = em
		goto c
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = J
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cl + 1
	if cl == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	vi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vj = m.G9
	vk = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[112])))
	if vi != vj {
		goto dL
	}
	vl = m.Env.PyDict_SetItem(m, g, kS, ag)
	a = m.M
	kT = vl
dM:
	kU = 0
	if kU <= kT {
		goto dN
	}
	ab = 66
	ac = g
	ad = 0
	ae = kU
	af = ag
	goto i
dL:
	vm = m.Env.PyObject_SetItem(m, g, kS, ag)
	a = m.M
	kT = vm
	goto dM
dN:
	kV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kV {
		goto bf
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kW
	if kW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	kX = 69
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		aB = kX
		aC = g
		goto l
	}
	kY = 0
	kZ = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[66])))
	vo = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[113])))
	vp = m.Env.PyDict_SetItem(m, at, vn, vo)
	a = m.M
	if vp < kY {
		goto bg
	}
	cm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[114])))
	vr = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
	vs = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	vt = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[115])))
	ah = Fn4474(m, cm+768944, vq, vr, vs, vt)
	a = m.M
	if ah == 0 {
		goto bg
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = at
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
	if cn == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn
	if cn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	vv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vw = m.G9
	vx = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[116])))
	if vv != vw {
		goto dO
	}
	vy = m.Env.PyDict_SetItem(m, g, k0, ah)
	a = m.M
	k1 = vy
dP:
	k2 = 0
	if k2 <= k1 {
		goto dQ
	}
	y = ah
	z = 69
	A = g
	B = k2
	C = 0
	goto f
bg:
	ab = kX
	ac = g
	ad = 0
	ae = kY
	af = at
	goto i
dO:
	vz = m.Env.PyObject_SetItem(m, g, k0, ah)
	a = m.M
	k1 = vz
	goto dP
dQ:
	k3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k3 {
		goto bh
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k4
	if k4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		h = 72
		i = g
		j = 0
		goto b
	}
	k5 = 0
	en = 72
	k6 = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[117])))
	vB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[118])))
	vC = m.Env.PyDict_SetItem(m, K, vA, vB)
	a = m.M
	if vC < k5 {
		l = K
		n = en
		o = g
		p = k5
		goto c
	}
	eo = 0
	k7 = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[66])))
	vE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[95])))
	vF = m.Env.PyDict_SetItem(m, K, vD, vE)
	a = m.M
	if vF < eo {
		l = K
		n = en
		o = g
		p = eo
		goto c
	}
	co = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[119])))
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[68])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[120])))
	ai = Fn4474(m, co+768960, vG, vH, vI, vJ)
	a = m.M
	if ai == 0 {
		l = K
		n = en
		o = g
		p = eo
		goto c
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = K
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cp + 1
	if cp == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	vL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vM = m.G9
	vN = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[121])))
	if vL != vM {
		goto dR
	}
	vO = m.Env.PyDict_SetItem(m, g, k8, ai)
	a = m.M
	k9 = vO
dS:
	la = 0
	if la <= k9 {
		goto dT
	}
	ab = 72
	ac = g
	ad = 0
	ae = la
	af = ai
	goto i
dR:
	vP = m.Env.PyObject_SetItem(m, g, k8, ai)
	a = m.M
	k9 = vP
	goto dS
dT:
	lb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lb {
		goto bi
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lc
	if lc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	ld = 63
	le = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[106])))
	vR = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[27])))
	a8 = Fn4476(m, vQ, vR, g)
	a = m.M
	if a8 == 0 {
		aB = ld
		aC = g
		goto l
	}
	vS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lf = 0
	lg = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[24])))
	vU = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[106])))
	vV = m.Env.PyDict_SetItem(m, vT, vU, a8)
	a = m.M
	if !(lf <= vV) {
		ab = ld
		ac = g
		ad = 0
		ae = lf
		af = a8
		goto i
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lh {
		goto bj
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = li
	if li != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bj:
	lj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lj {
		goto bk
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lk
	if lk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bk:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = k
		e = 76
		goto a
	}
	ll = 0
	ep = 76
	lm = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[122])))
	vX = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[74])))
	vY = m.Env.PyDict_SetItem(m, L, vW, vX)
	a = m.M
	if vY < ll {
		b5 = ep
		b6 = L
		b7 = ll
		goto n
	}
	eq = 0
	ln = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[66])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[123])))
	v1 = m.Env.PyDict_SetItem(m, L, vZ, v0)
	a = m.M
	if v1 < eq {
		b5 = ep
		b6 = L
		b7 = eq
		goto n
	}
	cq = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[124])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[24])))
	v5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[125])))
	au = Fn4474(m, cq+768976, v2, v3, v4, v5)
	a = m.M
	if au == 0 {
		b5 = ep
		b6 = L
		b7 = eq
		goto n
	}
	v6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = L
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr + 1
	if cr == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	lo = 0
	lp = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[24])))
	v8 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[124])))
	v9 = m.Env.PyDict_SetItem(m, v7, v8, au)
	a = m.M
	if lo <= v9 {
		goto dU
	}
	dz = 76
	dA = lo
	dB = au
I:
	nM = 0
	bk = dz
	bl = nM
	bm = dA
	bn = nM
	bo = dB
	goto t
n:
	nN = 0
	ab = b5
	ac = b6
	ad = nN
	ae = b7
	af = nN
	goto i
dU:
	lq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lq {
		goto bl
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lr
	if lr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bl:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		d = k
		e = 87
		goto a
	}
	ls = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[126])))
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, Z, wb, wc)
	a = m.M
	if wd < ls {
		goto bm
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto bm
	}
	lt = 0
	lu = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[122])))
	wf = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[74])))
	wg = m.Env.PyDict_SetItem(m, N, we, wf)
	a = m.M
	if wg < lt {
		dy = lt
		goto v
	}
	lv = 0
	lw = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[126])))
	wi = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[127])))
	wj = m.Env.PyDict_SetItem(m, N, wh, wi)
	a = m.M
	if wj < lv {
		dy = lv
		goto v
	}
	er = 0
	lx = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[66])))
	wl = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[58])))
	wm = m.Env.PyDict_SetItem(m, N, wk, wl)
	a = m.M
	if wm < er {
		dy = er
		goto v
	}
	cs = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[128])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	wp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[24])))
	wq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[129])))
	aj = Fn4474(m, cs+768992, wn, wo, wp, wq)
	a = m.M
	if aj == 0 {
		dy = er
		goto v
	}
	wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = Z
	ly = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ly {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ly + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = N
	lz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lz {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lz + 1
dW:
	lA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lA {
		goto bn
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lB
	if lB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bn:
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		goto bo
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bo:
	lE = 0
	lF = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[24])))
	wt = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[128])))
	wu = m.Env.PyDict_SetItem(m, ws, wt, aj)
	a = m.M
	if lE <= wu {
		goto dX
	}
	D = aj
	E = 87
	F = lE
	goto g
bm:
	nL = 0
	bk = 87
	bl = ls
	bm = nL
	bn = nL
	bo = Z
	goto t
v:
	ab = 87
	ac = N
	ad = 0
	ae = dy
	af = Z
	goto i
dX:
	lG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lG {
		goto bp
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lH
	if lH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		d = k
		e = 104
		goto a
	}
	es = 0
	bX = 104
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[130])))
	wx = m.G5
	wy = m.Env.PyDict_SetItem(m, w, ww, wx)
	a = m.M
	if wy < es {
		cM = w
		cN = bX
		cO = es
		goto r
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		cM = w
		cN = bX
		cO = es
		goto r
	}
	lI = 0
	lJ = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[122])))
	wA = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[74])))
	wB = m.Env.PyDict_SetItem(m, x, wz, wA)
	a = m.M
	if wB < lI {
		l = w
		n = bX
		o = x
		p = lI
		goto c
	}
	lK = 0
	lL = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[130])))
	wD = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[127])))
	wE = m.Env.PyDict_SetItem(m, x, wC, wD)
	a = m.M
	if wE < lK {
		l = w
		n = bX
		o = x
		p = lK
		goto c
	}
	et = 0
	lM = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[66])))
	wG = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[95])))
	wH = m.Env.PyDict_SetItem(m, x, wF, wG)
	a = m.M
	if wH < et {
		l = w
		n = bX
		o = x
		p = et
		goto c
	}
	ct = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[131])))
	wJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[68])))
	wK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[24])))
	wL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[132])))
	ak = Fn4474(m, ct+769008, wI, wJ, wK, wL)
	a = m.M
	if ak == 0 {
		l = w
		n = bX
		o = x
		p = et
		goto c
	}
	wM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = w
	lN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lN {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = lN + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = x
	lO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lO {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = lO + 1
dZ:
	lP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lP {
		goto bq
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lQ
	if lQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bq:
	lR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lR {
		goto br
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lS
	if lS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
br:
	lT = 0
	lU = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[24])))
	wO = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[131])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, ak)
	a = m.M
	if lT <= wP {
		goto d0
	}
	dz = 104
	dA = lT
	dB = ak
	goto I
r:
	nT = cM
	nU = cN
	nV = 0
	nW = cO
	goto cq
d0:
	lV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lV {
		goto bs
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lW
	if lW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = k
		e = 128
		goto a
	}
	lX = 0
	lY = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[122])))
	wR = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[74])))
	wS = m.Env.PyDict_SetItem(m, al, wQ, wR)
	a = m.M
	if wS < lX {
		eO = lX
		goto J
	}
	eu = 0
	lZ = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[66])))
	wU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[95])))
	wV = m.Env.PyDict_SetItem(m, al, wT, wU)
	a = m.M
	if wV < eu {
		eO = eu
		goto J
	}
	cu = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[133])))
	wX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[68])))
	wY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[24])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[134])))
	av = Fn4474(m, cu+769024, wW, wX, wY, wZ)
	a = m.M
	if av == 0 {
		eO = eu
		goto J
	}
	w0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = al
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv + 1
	if cv == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	l1 = 0
	l2 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	w2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[133])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, av)
	a = m.M
	if l1 <= w3 {
		goto d1
	}
	h = 128
	i = av
	j = l1
	goto b
J:
	nK = 0
	bk = 128
	bl = eO
	bm = nK
	bn = nK
	bo = al
	goto t
d1:
	l3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < l3 {
		goto bt
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l4
	if l4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bt:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		d = k
		e = 135
		goto a
	}
	l5 = 0
	ev = 135
	l6 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[122])))
	w5 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[74])))
	w6 = m.Env.PyDict_SetItem(m, O, w4, w5)
	a = m.M
	if w6 < l5 {
		b5 = ev
		b6 = O
		b7 = l5
		goto n
	}
	ew = 0
	l7 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[66])))
	w8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[56])))
	w9 = m.Env.PyDict_SetItem(m, O, w7, w8)
	a = m.M
	if w9 < ew {
		b5 = ev
		b6 = O
		b7 = ew
		goto n
	}
	cw = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
	xb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[68])))
	xc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[24])))
	xd = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[136])))
	aw = Fn4474(m, cw+769040, xa, xb, xc, xd)
	a = m.M
	if aw == 0 {
		b5 = ev
		b6 = O
		b7 = ew
		goto n
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = O
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + 1
	if cx == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	l8 = 0
	l9 = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[24])))
	xg = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[135])))
	xh = m.Env.PyDict_SetItem(m, xf, xg, aw)
	a = m.M
	if !(l8 <= xh) {
		dz = 135
		dA = l8
		dB = aw
		goto I
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ma {
		goto bu
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mb
	if mb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[46])))
	a9 = Fn4472(m, xj)
	a = m.M
	if a9 == 0 {
		d = k
		e = 142
		goto a
	}
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[105])))
	bY = Fn4472(m, xl)
	a = m.M
	if bY != 0 {
		goto d2
	}
	eL = 142
	eM = a9
bv:
	eN = 0
	aH = eL
	aI = eN
	aJ = eN
	aK = eN
	aL = eM
	goto o
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ex
	xm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[137])))
	if ba == ex {
		mk = bY
		ml = a9
		goto d3
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mc {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = mc + 1
d4:
	bb = m.Env.PyObject_Vectorcall(m, a9, c+52, int32(-2147483648), ba)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < md {
		goto bw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = me
	if me != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bw:
	mf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mf {
		goto bx
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mg
	if mg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bx:
	mh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mh {
		goto by
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mi
	if mi != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
by:
	if bb != 0 {
		goto d5
	}
	mj = 0
	mk = mj
	ml = mj
d3:
	aD = 142
	aE = ex
	aF = mk
	aG = ml
	goto m
d5:
	mm = 142
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		S = bb
		T = mm
		goto h
	}
	mn = 0
	mo = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[138])))
	xo = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[106])))
	xp = m.Env.PyDict_SetItem(m, am, xn, xo)
	a = m.M
	if xp < mn {
		eK = mn
		goto M
	}
	ey = 0
	mp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[66])))
	xr = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[95])))
	xs = m.Env.PyDict_SetItem(m, am, xq, xr)
	a = m.M
	if xs < ey {
		eK = ey
		goto M
	}
	cy = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[139])))
	xu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[68])))
	xv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[24])))
	xw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	bc = Fn4474(m, cy+769056, xt, xu, xv, xw)
	a = m.M
	if bc == 0 {
		eK = ey
		goto M
	}
	xx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = am
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cz + 1
	if cz == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bc
	bZ = Fn4477(m, bb, c+52, -2147483647)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mq {
		goto bz
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mr
	if mr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bz:
	ms = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ms {
		goto bA
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mt
	if mt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bA:
	if bZ != 0 {
		goto d6
	}
	d = k
	e = 142
	goto a
M:
	nJ = 0
	b8 = bb
	cT = mm
	cU = nJ
	cV = nJ
	cW = am
	cX = eK
	goto w
d6:
	mu = 0
	mv = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[24])))
	xz = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[139])))
	xA = m.Env.PyDict_SetItem(m, xy, xz, bZ)
	a = m.M
	if !(mu <= xA) {
		dz = 142
		dA = mu
		dB = bZ
		goto I
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mw {
		goto bB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mx
	if mx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bB:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = k
		e = 166
		goto a
	}
	my = 0
	mz = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[64])))
	xC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[65])))
	xD = m.Env.PyDict_SetItem(m, an, xB, xC)
	a = m.M
	if xD < my {
		eJ = my
		goto O
	}
	ez = 0
	mA = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[66])))
	xF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[95])))
	xG = m.Env.PyDict_SetItem(m, an, xE, xF)
	a = m.M
	if xG < ez {
		eJ = ez
		goto O
	}
	cA = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[141])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[68])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[24])))
	xK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[142])))
	ax = Fn4474(m, cA+769072, xH, xI, xJ, xK)
	a = m.M
	if ax == 0 {
		eJ = ez
		goto O
	}
	xL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB + 1
	if cB == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	mB = 0
	mC = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[24])))
	xN = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[141])))
	xO = m.Env.PyDict_SetItem(m, xM, xN, ax)
	a = m.M
	if mB <= xO {
		goto d7
	}
	D = ax
	E = 166
	F = mB
	goto g
O:
	nI = 0
	bk = 166
	bl = eJ
	bm = nI
	bn = nI
	bo = an
	goto t
d7:
	mD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mD {
		goto bC
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mE
	if mE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bC:
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[46])))
	bd = Fn4472(m, xQ)
	a = m.M
	if bd == 0 {
		d = k
		e = 172
		goto a
	}
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[105])))
	b0 = Fn4472(m, xS)
	a = m.M
	if b0 == 0 {
		eL = 172
		eM = bd
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b0
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eA
	xT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[137])))
	if be == eA {
		mN = b0
		mO = bd
		goto d8
	}
	mF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mF {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = mF + 1
d9:
	ao = m.Env.PyObject_Vectorcall(m, bd, c+52, int32(-2147483648), be)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < mG {
		goto bD
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mH
	if mH != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bD:
	mI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mI {
		goto bE
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mJ
	if mJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bE:
	mK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mK {
		goto bF
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mL
	if mL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bF:
	if ao != 0 {
		goto ea
	}
	mM = 0
	mN = mM
	mO = mM
d8:
	aD = 172
	aE = eA
	aF = mN
	aG = mO
	goto m
ea:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		U = 172
		V = ao
		goto j
	}
	mP = 0
	eB = 172
	mQ = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[138])))
	xV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[106])))
	xW = m.Env.PyDict_SetItem(m, P, xU, xV)
	a = m.M
	if !(mP <= xW) {
		aH = eB
		aI = ao
		aJ = mP
		aK = 0
		aL = P
		goto o
	}
	eC = 0
	mR = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[66])))
	xY = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[95])))
	xZ = m.Env.PyDict_SetItem(m, P, xX, xY)
	a = m.M
	if !(eC <= xZ) {
		aH = eB
		aI = ao
		aJ = eC
		aK = 0
		aL = P
		goto o
	}
	cC = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[143])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[68])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[24])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[144])))
	bf = Fn4474(m, cC+769088, x0, x1, x2, x3)
	a = m.M
	if bf == 0 {
		aH = eB
		aI = ao
		aJ = eC
		aK = 0
		aL = P
		goto o
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = P
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cD + 1
	if cD == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bf
	b1 = Fn4477(m, ao, c+52, -2147483647)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mS {
		goto bG
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mT
	if mT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bG:
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mU {
		goto bH
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mV
	if mV != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bH:
	if b1 == 0 {
		d = k
		e = 172
		goto a
	}
	mW = 0
	mX = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[24])))
	x6 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[143])))
	x7 = m.Env.PyDict_SetItem(m, x5, x6, b1)
	a = m.M
	if !(mW <= x7) {
		D = b1
		E = 172
		F = mW
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mY {
		goto bI
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mZ
	if mZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bI:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		d = k
		e = 196
		goto a
	}
	m0 = 0
	eD = 196
	m1 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[64])))
	x9 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[65])))
	ya = m.Env.PyDict_SetItem(m, Q, x8, x9)
	a = m.M
	if ya < m0 {
		cM = Q
		cN = eD
		cO = m0
		goto r
	}
	eE = 0
	m2 = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[66])))
	yc = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[95])))
	yd = m.Env.PyDict_SetItem(m, Q, yb, yc)
	a = m.M
	if yd < eE {
		cM = Q
		cN = eD
		cO = eE
		goto r
	}
	cE = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[145])))
	yf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[68])))
	yg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[24])))
	yh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[146])))
	ay = Fn4474(m, cE+769104, ye, yf, yg, yh)
	a = m.M
	if ay == 0 {
		cM = Q
		cN = eD
		cO = eE
		goto r
	}
	yi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = Q
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF + 1
	if cF == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF
	if cF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	m3 = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[24])))
	yk = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[145])))
	yl = m.Env.PyDict_SetItem(m, yj, yk, ay)
	a = m.M
	if !(0 <= yl) {
		U = 196
		V = ay
		goto j
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < m4 {
		goto bJ
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = m5
	if m5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bJ:
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[46])))
	bg = Fn4472(m, yn)
	a = m.M
	if bg == 0 {
		d = k
		e = 202
		goto a
	}
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[105])))
	b2 = Fn4472(m, yp)
	a = m.M
	if b2 == 0 {
		eL = 202
		eM = bg
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eF
	yq = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[137])))
	if bh == eF {
		ne = b2
		nf = bg
		goto eb
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = m6 + 1
ec:
	bi = m.Env.PyObject_Vectorcall(m, bg, c+52, int32(-2147483648), bh)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < m7 {
		goto bK
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = m8
	if m8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bK:
	m9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m9 {
		goto bL
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = na
	if na != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bL:
	nb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nb {
		goto bM
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nc
	if nc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bM:
	if bi != 0 {
		goto ed
	}
	nd = 0
	ne = nd
	nf = nd
eb:
	aD = 202
	aE = eF
	aF = ne
	aG = nf
	goto m
ed:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		ng = 0
		bp = 202
		bq = ng
		br = bi
		bs = ng
		goto u
	}
	nh = 0
	ni = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[138])))
	ys = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[106])))
	yt = m.Env.PyDict_SetItem(m, ap, yr, ys)
	a = m.M
	if yt < nh {
		eI = nh
		goto S
	}
	eG = 0
	nj = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[66])))
	yv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[95])))
	yw = m.Env.PyDict_SetItem(m, ap, yu, yv)
	a = m.M
	if yw < eG {
		eI = eG
		goto S
	}
	cG = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[147])))
	yy = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[68])))
	yz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
	yA = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[148])))
	bj = Fn4474(m, cG+769120, yx, yy, yz, yA)
	a = m.M
	if bj == 0 {
		eI = eG
		goto S
	}
	yB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = ap
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH + 1
	if cH == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bj
	b3 = Fn4477(m, bi, c+52, -2147483647)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nk {
		goto bN
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nl
	if nl != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bN:
	nm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nm {
		goto bO
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nn
	if nn != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bO:
	if b3 != 0 {
		goto ee
	}
	d = k
	e = 202
	goto a
S:
	aH = 202
	aI = eI
	aJ = bi
	aK = 0
	aL = ap
	goto o
ee:
	no = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[24])))
	yD = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[147])))
	yE = m.Env.PyDict_SetItem(m, yC, yD, b3)
	a = m.M
	if !(0 <= yE) {
		U = 202
		V = b3
		goto j
	}
	np = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < np {
		goto bP
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nq
	if nq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = k
		e = 234
		goto a
	}
	eH = 234
	nr = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[64])))
	yG = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[65])))
	yH = m.Env.PyDict_SetItem(m, R, yF, yG)
	a = m.M
	if yH < 0 {
		U = eH
		V = R
		goto j
	}
	ns = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[66])))
	yJ = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[95])))
	yK = m.Env.PyDict_SetItem(m, R, yI, yJ)
	a = m.M
	if yK < 0 {
		U = eH
		V = R
		goto j
	}
	cI = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[149])))
	yM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[68])))
	yN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[24])))
	yO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[150])))
	az = Fn4474(m, cI+769136, yL, yM, yN, yO)
	a = m.M
	if az == 0 {
		U = eH
		V = R
		goto j
	}
	yP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = R
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ + 1
	if cJ == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	nt = 0
	nu = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[24])))
	yR = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[149])))
	yS = m.Env.PyDict_SetItem(m, yQ, yR, az)
	a = m.M
	if !(nt <= yS) {
		bp = 234
		bq = nt
		br = az
		bs = 0
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nv {
		goto bQ
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nw
	if nw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bQ:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = k
		e = 240
		goto a
	}
	nx = 0
	ny = 240
	nz = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[122])))
	yU = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[74])))
	yV = m.Env.PyDict_SetItem(m, aa, yT, yU)
	a = m.M
	if !(nx <= yV) {
		bp = ny
		bq = nx
		br = aa
		bs = 0
		goto u
	}
	nA = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[66])))
	yX = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[84])))
	yY = m.Env.PyDict_SetItem(m, aa, yW, yX)
	a = m.M
	if yY < 0 {
		goto bR
	}
	cK = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[151])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[24])))
	y2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[152])))
	aA = Fn4474(m, cK+769152, yZ, y0, y1, y2)
	a = m.M
	if aA == 0 {
		goto bR
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = aa
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL + 1
	if cL == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	nB = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[24])))
	y5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[151])))
	y6 = m.Env.PyDict_SetItem(m, y4, y5, aA)
	a = m.M
	if 0 <= y6 {
		goto ef
	}
	U = 240
	V = aA
	goto j
bR:
	nH = 0
	bp = ny
	bq = nH
	br = aa
	bs = nH
	goto u
ef:
	nC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nC {
		goto bS
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nD
	if nD != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bS:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		goto e
	}
	nE = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[24])))
	y8 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[153])))
	y9 = m.Env.PyDict_SetItem(m, y7, y8, b4)
	a = m.M
	if !(0 <= y9) {
		U = 1
		V = b4
		goto j
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nF {
		goto k
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nG
	if nG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto k
bX:
	zh = m.Env.PyErr_Occurred(m)
	a = m.M
	if zh != 0 {
		goto k
	}
	zi = m.G1
	zj = m.G3
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	m.Env.PyErr_SetString(m, zk, zi+22157)
	a = m.M
	goto k
bZ:
	oj = 0
	goto b0
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ep, sn, b, g2, so, eq, sp, ct, g3, g4, sq, sr, ss, g5, er, g6 int32
	var cu, dg, st, su, es, cv, g7, g8, et, eu, ev, g9, ha, am, dh, di int32
	var sv, bi, hb, sw, f, hc, hd, he, hf, ew, hg, hh, hi, hj, cw, sx int32
	var sy, sz, sA, hk, hl, hm, hn, ex, b0, ho, bj, hp, hq, dj, hr, sB int32
	var sC, sD, sE, hs, ht, hu, hv, ey, bk, hw, hx, hy, sF, S, ez, hz int32
	var hA, eA, hB, hC, hD, hE, sG, eB, sH, cx, hF, hG, sI, sJ, sK, hH int32
	var eC, aW, sL, sM, eD, dk, hI, hJ, hK, hL, hM, hN, hO, sN, hP, an int32
	var dl, hQ, hR, eE, hS, hT, hU, eF, s, hV, hW, sO, eG, sP, cy, hX int32
	var hY, sQ, sR, sS, hZ, eH, dm, sT, sU, b1, eI, h0, h1, eJ, eK, eL int32
	var h2, h3, dn, aX, do, sV, h4, T, h5, h6, eM, eN, h7, h8, eO, t int32
	var sW, h9, sX, ia, sY, sZ, o, w, ib, s0, ic, s1, s2, s3, s4, id int32
	var s5, s6, ie, s7, ig, ih, ii, ij, bl, ik, il, s8, s9, eP, eQ, im int32
	var in, ta, dp, dq, cz, eR, eS, eT, eU, z, bm, io, ip, dr, iq, ds int32
	var bn, k, c, d, eV, eW, eX, U, ao, ap, bo, tb, n, ir, is, it int32
	var u, iu, iv, eY, iw, tc, eZ, td, cA, ix, iy, te, tf, tg, iz, E int32
	var th, iA, ti, iB, tj, tk, aY, e0, tl, iC, tm, iD, tn, to, bp, iE int32
	var tp, tq, e1, cB, iF, iG, e2, e3, iH, iI, aZ, dt, du, tr, ts, bq int32
	var iJ, tt, dv, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, e, e4, iU int32
	var iV, iW, iX, iY, tu, cC, tv, tw, e5, tx, ty, tz, tA, iZ, i0, i1 int32
	var i2, i3, aq, tB, tC, tD, tE, tF, e6, i4, i5, i6, i7, tG, i8, tH int32
	var i9, tI, tJ, br, bs, cD, ja, jb, tK, tL, jc, tM, jd, tN, tO, ar int32
	var tP, je, tQ, jf, tR, tS, x, jg, jh, tT, cE, tU, tV, e7, tW, tX int32
	var tY, as, tZ, t0, t1, t2, t3, e8, ji, jj, jk, e9, t4, cF, jl, jm int32
	var t5, jn, fa, t6, jo, t7, t8, bt, jp, t9, ua, p, jq, jr, b2, fb int32
	var ub, uc, F, fc, ud, js, ue, uf, ug, uh, ui, uj, uk, ul, um, un int32
	var uo, dw, up, jt, uq, ju, ur, us, bu, a0, jv, jw, ut, uu, uv, uw int32
	var jx, ux, jy, uy, uz, at, dx, uA, jz, uB, jA, uC, uD, G, jB, jC int32
	var uE, uF, uG, uH, jD, jE, jF, jG, jH, uI, fd, uJ, cG, jI, jJ, uK int32
	var uL, uM, jK, V, uN, jL, uO, jM, uP, uQ, bv, uR, uS, dy, fe, jN int32
	var jO, jP, jQ, b3, jR, jS, jT, uT, bw, jU, uU, dz, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, bx, j3, j4, j5, j6, uV, uW, uX, uY, j7, j8, uZ int32
	var j9, dA, ka, kb, u0, kc, u1, kd, u2, ke, u3, u4, by, ff, dB, kf int32
	var kg, u5, u6, cH, kh, u7, u8, u9, fg, va, ki, vb, kj, vc, vd, b4 int32
	var kk, kl, km, ve, dC, vf, vg, vh, kn, vi, ko, vj, vk, au, H, b5 int32
	var vl, kp, vm, kq, vn, vo, fh, kr, ks, kt, vp, fi, vq, cI, ku, kv int32
	var vr, vs, vt, kw, av, vu, kx, vv, ky, vw, vx, bz, kz, kA, vy, kB int32
	var fj, kC, kD, kE, kF, vz, kG, vA, kH, vB, vC, v, fk, vD, kI, vE int32
	var kJ, vF, vG, a1, vH, vI, kK, dD, kL, vJ, kM, vK, vL, vM, kN, dE int32
	var kO, kP, kQ, kR, kS, fl, kT, kU, kV, vN, fm, vO, cJ, kW, kX, vP int32
	var vQ, vR, kY, W, vS, kZ, vT, k0, vU, vV, bA, fn, vW, vX, fo, fp int32
	var k1, k2, k3, k4, bB, b6, k5, k6, vY, cK, k7, vZ, k8, k9, la, lb int32
	var fq, lc, ld, le, lf, dF, fr, fs, ft, fu, fv, lg, lh, dG, dH, dI int32
	var li, lj, v0, v1, cL, fw, lk, ll, b7, v2, v3, lm, ln, fx, lo, lp int32
	var lq, dJ, v4, v5, lr, ls, v6, fy, v7, dK, lt, lu, v8, v9, wa, lv int32
	var lw, wb, lx, wc, ly, wd, we, b8, fz, fA, wf, wg, b9, fB, lz, lA int32
	var fC, fD, fE, lB, lC, a2, dL, dM, wh, lD, X, lE, lF, lG, lH, fF int32
	var lI, lJ, bC, wi, wj, wk, wl, lK, lL, lM, lN, lO, lP, lQ, lR, wm int32
	var fG, wn, cM, lS, lT, wo, wp, wq, lU, Y, wr, lV, ws, lW, wt, wu int32
	var dN, fH, wv, ww, fI, cN, lX, lY, fJ, fK, lZ, l8, bD, dO, dP, wx int32
	var l9, Z, dQ, ma, mb, fL, mc, md, me, mf, wy, wz, wA, wB, mg, mh int32
	var mi, mj, mk, ml, mm, wC, fM, wD, cO, mn, mo, wE, wF, wG, mp, fN int32
	var a3, wH, wI, dR, fO, mq, mr, ms, mt, mu, mv, bE, mw, wJ, cP, mx int32
	var wK, my, A, mz, mA, fP, mB, mC, fQ, mD, mE, mF, mG, mH, wL, cQ int32
	var wM, wN, fR, wO, wP, wQ, mI, aw, wR, wS, wT, wU, wV, fS, mJ, mK int32
	var mL, wW, cR, mM, mN, wX, mO, wY, mP, wZ, w0, ax, bF, dS, w1, mQ int32
	var w2, mR, w3, w4, B, cS, cT, cU, mS, mT, mU, w5, cV, w6, w7, fT int32
	var w8, w9, xa, ay, xb, xc, xd, xe, xf, fU, mV, mW, mX, fV, xg, cW int32
	var mY, mZ, m0, xh, xi, xj, m1, xk, m2, xl, xm, I, fW, xn, xo, xp int32
	var xq, m3, m4, m5, m6, m7, m8, xr, xs, fX, xt, m9, xu, na, xv, xw int32
	var bG, nb, nc, xx, xy, C, nd, ne, cX, xz, xA, nf, cY, fY, xB, ng int32
	var xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, dT, az, nh, xN, xO int32
	var xP, ni, cZ, nj, nk, fZ, xQ, xR, xS, ca, f0, nl, nm, f1, f2, f3 int32
	var nn, no, c0, dU, dV, xT, np, c1, nq, nr, f4, ns, nt, f5, cb, nu int32
	var nv, c2, c3, c4, bH, bI, bJ, f6, nw, nx, xU, ny, xV, nz, xW, xX int32
	var a4, f7, nA, xY, f8, xZ, c5, nB, nC, x0, x1, x2, nD, f9, dW, x3 int32
	var nE, x4, nF, x5, x6, bK, ga, nG, nH, nI, nJ, nK, nL, nM, nN, x7 int32
	var nO, x8, nP, x9, ya, aA, c6, gb, yb, nQ, yc, nR, yd, ye, J, nS int32
	var nT, yf, yg, yh, yi, nU, nV, nW, nX, nY, nZ, yj, n0, yk, n1, yl int32
	var ym, aB, gc, yn, n2, yo, n3, yp, yq, y, n4, n5, yr, ys, yt, n6 int32
	var n7, n8, yu, gd, dX, n9, cc, oa, ob, l, yv, oc, yw, od, yx, yy int32
	var aC, aD, oe, yz, of, yA, og, yB, yC, aa, oh, oi, oj, ok, ol, yD int32
	var om, yE, on, yF, yG, bL, oo, op, yH, ge, yI, c7, oq, or, yJ, yK int32
	var yL, os, aE, yM, ot, yN, ou, yO, yP, gf, ov, ow, yQ, ox, oy, oz int32
	var gg, oA, oB, oC, oD, yR, gh, yS, c8, oE, oF, yT, yU, yV, oG, aF int32
	var yW, yX, gi, gj, oH, oI, oJ, oK, oL, bM, oM, cd, yY, c9, oN, yZ int32
	var oO, oP, gk, oQ, oR, oS, oT, oU, oV, oW, oX, gl, oY, oZ, q, o0 int32
	var y0, gm, y1, da, o1, o2, y2, y3, y4, o3, gn, a5, y5, o4, y6, o5 int32
	var y7, y8, aG, o6, y9, o7, za, o8, zb, zc, K, gp, o9, pa, zd, pb int32
	var ze, pc, zf, zg, aH, pd, pe, pf, pg, ph, pi, pj, zh, pk, zi, pl int32
	var zj, zk, aI, gq, pm, pn, zl, po, zm, pp, zn, zo, aJ, pq, pr, zp int32
	var ps, zq, pt, zr, zs, bN, pu, pv, pw, zt, zu, dY, gr, px, py, pz int32
	var pA, pB, bO, pC, pD, zv, bP, pE, zw, pF, pG, pH, pI, pJ, pK, pL int32
	var pM, pN, pO, gs, pP, pQ, db, ab, pR, pS, pT, pU, pV, pW, pX, zx int32
	var pY, zy, pZ, zz, zA, ac, gt, zB, zC, p0, dZ, p1, zD, p2, zE, zF int32
	var zG, p3, d0, p4, p5, p6, p7, p8, p9, qa, qb, gu, qc, qd, gv, gw int32
	var gx, gy, ce, cf, cg, qe, qf, qg, qh, d1, qi, qj, qk, ql, qm, gz int32
	var gA, qn, qo, qp, qq, gB, gC, gD, qr, gE, gF, gG, gH, d2, d3, d4 int32
	var d5, d6, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, ad, gI, zH int32
	var qD, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, d7, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, aK, gR, zT, zU, zV, qE, zW, zX, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, zY, zZ, dc, dd, qP, qQ, gS, gT, qR int32
	var qS, de, d8, bQ, d9, z0, ch, gU, qT, qU, qV, qW, qX, ea, qY, qZ int32
	var q0, eb, ec, ed, ee, ef, eg, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg, rh, ri, rj, gV, gW, gX, rk, rl, rm int32
	var rn, ro, rp, g, h, i, j, gY, ae, af, ag, ah, ai, aj, ak, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, eh, ei, ej, ek, el, em, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, df, r, rq, rr, rs, rt, ru int32
	var rv, rw, D, aL, L, N, aM, O, P, al, bh, Q, R, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, en, rx, ry, rz, rA, eo, rB, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, z1, rO, rP, rQ, gZ, g0, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, ci, cj, g1, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm int32
	_ = s3
	ep = 0
	sn = m.G0
	b = sn - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	g2 = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[154])))
	eq = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[155])))
	sp = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, so, eq, sp)
	a = m.M
	if ct == ep {
		goto de
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	dg = ct
dg:
	st = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	su = m.G32
	if st == su {
		goto dh
	}
	am = 0
	dh = b + 16 | 4
	di = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	sv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[156])))
	if bi == 0 {
		hj = am
		goto di
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hb + 1
dj:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyObject_Vectorcall(m, sw, dh, di, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if am == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	he = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < he {
		goto aI
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hf
	if hf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hg = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hg {
		goto aJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = hh
	if hh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aJ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	if f != 0 {
		goto dk
	}
	hj = hi
di:
	cw = 0
	rq = cw
	rr = cw
	rs = cw
	rt = hj
	ru = 400
	rv = cw
	rw = cw
dl:
	D = 0
	aL = D
	L = rq
	N = rr
	aM = D
	O = rs
	P = rt
	al = D
	bh = ru
	Q = rv
	R = rw
	aN = D
	aO = D
	aP = D
	aQ = D
	aR = D
	aS = D
	aT = D
	aU = D
	aV = D
c:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en == 0 {
		goto B
	}
	rx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rx {
		goto B
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ry
	if ry != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	rz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rz {
		goto C
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rA
	if rA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eo == 0 {
		goto D
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < rB {
		goto D
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = rC
	if rC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	rD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rD {
		goto E
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rE
	if rE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if N == 0 {
		goto F
	}
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rF {
		goto F
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rG
	if rG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if O == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	rN = m.G1
	Fn4640(m, rN+10886, bh, rN+1823)
	a = m.M
	if al != 0 {
		goto dm
	}
	ci = aL
	cj = aM
	g1 = 0
	ck = aN
	cl = aO
	cm = aP
	cn = aQ
	co = aR
	cp = aS
	cq = aT
	cr = aU
	cs = aV
aK:
	if cl == 0 {
		goto J
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < r1 {
		goto J
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = r2
	if r2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < r3 {
		goto K
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = r4
	if r4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if ck == 0 {
		goto L
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < r5 {
		goto L
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = r6
	if r6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < r7 {
		goto M
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = r8
	if r8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cs == 0 {
		goto N
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < r9 {
		goto N
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = sa
	if sa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
N:
	if cr == 0 {
		goto O
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sb {
		goto O
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sc
	if sc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	if cq == 0 {
		goto P
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sd {
		goto P
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = se
	if se != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
P:
	if cp == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if co == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
R:
	if cn == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
S:
	if cm == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
T:
	m.G0 = b + 64
	return g1
aL:
	if 1073741823 < gZ {
		goto aM
	}
	r0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = r0
	if r0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aM:
	ci = rO
	cj = rQ
	g1 = rP
	ck = rR
	cl = rS
	cm = rT
	cn = rU
	co = rV
	cp = rW
	cq = rX
	cr = rY
	cs = rZ
	goto aK
de:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto aN
	}
	sq = m.G20
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_GivenExceptionMatches(m, g4, sr)
	a = m.M
	if ss != 0 {
		goto dn
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	g6 = g5
do:
	cu = 0
	rq = cu
	rr = cu
	rs = g6
	rt = cu
	ru = 400
	rv = cu
	rw = cu
	goto dl
aN:
	er = Fn4647(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er != 0 {
		dg = er
		goto dg
	}
	g6 = 0
	goto do
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
dh:
	es = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < g7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = g7 + 1
dp:
	g8 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < g8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = g8 + 1
dq:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	eu = 1
	ev = b + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < g9 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ha
	if ha != 0 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	am = cv
	dh = ev
	di = eu
	goto z
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sx = m.G26
	if l4 == sx {
		goto aO
	}
	sy = m.G14
	if l4 == sy {
		goto aO
	}
	sz = m.G5
	if l4 != sz {
		goto dr
	}
aO:
	sA = m.G26
	hm = base.B2i32(l4 == sA)
ds:
	if hm == 0 {
		goto dt
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hn {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hn + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	hr = l4
dv:
	sB = m.G26
	if l3 == sB {
		goto aP
	}
	sC = m.G14
	if l3 == sC {
		goto aP
	}
	sD = m.G5
	if l3 != sD {
		goto dw
	}
aP:
	sE = m.G26
	hu = base.B2i32(l3 == sE)
dx:
	if hu == 0 {
		goto dy
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hv {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hv + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
U:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = Fn4934(m, hr, sF)
	a = m.M
	if S != 0 {
		goto dA
	}
	df = 0
k:
	r = 0
	aL = r
	L = r
	N = r
	aM = r
	O = df
	P = r
	al = f
	bh = 410
	Q = r
	R = r
	aN = r
	aO = r
	aP = r
	aQ = r
	aR = r
	aS = r
	aT = r
	aU = r
	aV = r
	goto c
dr:
	hk = 0
	hl = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if hl < hk {
		df = hk
		goto k
	}
	hm = hl
	goto ds
dt:
	ex = 0
	b0 = m.Env.PyList_New(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if b0 == ex {
		df = ex
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ho < 1073741824 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	dj = b0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hr = dj
	goto dv
dB:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ho + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	hp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hp {
		dj = bj
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq
	if hq != 0 {
		dj = bj
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	dj = bj
	goto V
dw:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ht < hs {
		df = hs
		goto k
	}
	hu = ht
	goto dx
dy:
	ey = 0
	bk = m.Env.PyList_New(m, ey)
	a = m.M
	if bk == ey {
		df = ey
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hw + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	hx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto U
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hz {
		goto aQ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hA
	if hA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aQ:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aR:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	hE = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[154])))
	eB = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[157])))
	sH = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eB, sH)
	a = m.M
	if cx == hD {
		goto dD
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hF {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hF + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	aW = cx
dF:
	sL = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	sM = m.G32
	if sL == sM {
		goto dG
	}
	hM = -2147483647
	hN = b + 20
	hO = aW
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	sN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sN
	hP = 0
	an = Fn4636(m, hO, hN, hM, hP)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dl == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hS = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aS:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	if an != 0 {
		goto dI
	}
	eF = hU
aT:
	s = 0
	aL = s
	L = s
	N = s
	aM = s
	O = eF
	P = s
	al = f
	bh = 411
	Q = s
	R = s
	aN = s
	aO = S
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	goto c
dI:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	hW = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[154])))
	eG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[158])))
	sP = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, sO, eG, sP)
	a = m.M
	if cy == hV {
		goto dJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hX {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hX + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	dm = cy
dL:
	sT = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	sU = m.G32
	if sT == sU {
		goto dM
	}
	dn = -2147483647
	aX = 0
	do = b + 20
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h4 = 0
	T = Fn4636(m, sV, do, dn, h4)
	a = m.M
	if aX == h4 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h7 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h7 {
		goto aU
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h8
	if h8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if T != 0 {
		goto dN
	}
	eO = eM
aV:
	t = 0
	aL = an
	L = t
	N = t
	aM = t
	O = eO
	P = t
	al = f
	bh = 412
	Q = t
	R = t
	aN = t
	aO = S
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	goto c
dD:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto aW
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, hG, sJ)
	a = m.M
	if sK != 0 {
		goto dO
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	eF = hH
	goto aT
aW:
	eC = Fn4647(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eC
	if eC != 0 {
		aW = eC
		goto dF
	}
	eF = 0
	goto aT
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dG:
	eD = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hI + 1
dP:
	hJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hJ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hJ + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	hK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hK {
		goto aX
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hL
	if hL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	hM = 2
	hN = b + 16
	hO = dk
	goto dH
dN:
	sW = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[159])))
	sX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if ia == 0 {
		goto dR
	}
	sY = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	o = sY
dS:
	if o != 0 {
		goto dT
	}
	w = 0
	aL = an
	L = w
	N = w
	aM = w
	O = eM
	P = w
	al = f
	bh = 413
	Q = w
	R = w
	aN = T
	aO = S
	aP = w
	aQ = w
	aR = w
	aS = w
	aT = w
	aU = w
	aV = w
	goto c
dJ:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto aY
	}
	sQ = m.G20
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, hY, sR)
	a = m.M
	if sS != 0 {
		goto dU
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	eO = hZ
	goto aV
aY:
	eH = Fn4647(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH != 0 {
		dm = eH
		goto dL
	}
	eO = 0
	goto aV
dU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dM:
	b1 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	eI = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h0 + 1
dV:
	h1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = h1 + 1
dW:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	eK = 2
	eL = b + 16
	h2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < h2 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h3
	if h3 != 0 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	dn = eK
	aX = b1
	do = eL
	goto X
dR:
	sZ = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	o = sZ
	goto dS
dT:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ib
	s0 = m.G5
	if o != s0 {
		goto dX
	}
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic + 21148
	s1 = m.G4
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, ic+106228, b)
	a = m.M
	s4 = m.G5
	eT = s4
	eU = ib
aZ:
	z = 0
	aL = an
	L = z
	N = z
	aM = eT
	O = z
	P = z
	al = f
	bh = 414
	Q = eU
	R = z
	aN = T
	aO = S
	aP = z
	aQ = z
	aR = z
	aS = z
	aT = z
	aU = z
	aV = z
	goto c
a0:
	dr = b + 16 | 4
	iq = b + 12
	ds = b + 20
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	k = bn
	c = bn
	d = bn
	eV = bn
	eW = bn
	eX = bn
a1:
	U = eV
	ao = eW
	ap = eX
a2:
	bo = 0
	tb = Fn4937(m, bm, io, b+52, b+56, b+60, ip)
	a = m.M
	switch tb + 1 {
	case 0:
		aL = an
		L = bo
		N = bo
		aM = o
		O = bo
		P = bo
		al = f
		bh = 414
		Q = bo
		R = bm
		aN = T
		aO = S
		aP = k
		aQ = c
		aR = d
		aS = bo
		aT = U
		aU = ao
		aV = ap
		goto c
	case 1:
		goto dY
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto Z
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto Z
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = is
	if is != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == it {
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iu {
		goto aa
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iv
	if iv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eY
	iw = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[154])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[160])))
	td = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, eZ, td)
	a = m.M
	if cA == eY {
		goto dZ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ix {
		E = cA
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ix + 1
	E = cA
a3:
	th = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[161])))
	ti = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if iB == 0 {
		goto d0
	}
	tj = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, u, iA)
	a = m.M
	aY = tj
d1:
	if aY != 0 {
		goto d2
	}
	e0 = 0
	ei = e0
	ej = e0
	ek = E
	el = 417
	em = e0
ab:
	a6 = ei
	a7 = ej
	a8 = bo
	a9 = ek
	ba = el
	bb = em
	bc = k
	bd = c
	be = d
	bf = 0
	bg = U
d:
	aL = an
	L = a6
	N = a7
	aM = o
	O = a8
	P = a9
	al = f
	bh = ba
	Q = bb
	R = bm
	aN = T
	aO = S
	aP = bc
	aQ = bd
	aR = be
	aS = bf
	aT = bg
	aU = u
	aV = n
	goto c
a4:
	bm = bl
	io = 0
	ip = ij
	goto a0
dX:
	id = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s5 = m.G9
	s6 = m.G1
	if id == s5 {
		goto d3
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[162])))
	s7 = m.G10
	if id != s7 {
		goto d4
	}
d3:
	ig = m.Env.PyDict_Size(m, o)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(o)))
	if ih <= 1073741823 {
		goto d5
	}
	cz = o
	eR = ig
	eS = 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	if cz != 0 {
		bm = cz
		io = eR
		ip = eS
		goto a0
	}
	eT = o
	eU = 0
	goto aZ
d4:
	if ie == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	ij = 0
	bl = m.Env.PyObject_VectorcallMethod(m, ie, b+16, int32(-2147483647), ij)
	a = m.M
	if bl != 0 {
		goto d7
	}
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	eT = o
	eU = ik
	goto aZ
d5:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih + ii
	cz = o
	eR = ig
	eS = ii
	goto a5
l:
	cz = dp
	eR = dq
	eS = 0
	goto a5
d6:
	ta = m.Env.PyObject_GetIter(m, o)
	a = m.M
	dp = ta
	dq = 0
	goto l
d7:
	il = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	s8 = m.G13
	if il == s8 {
		goto a4
	}
	s9 = m.G11
	if il == s9 {
		goto a4
	}
	eP = m.Env.PyObject_GetIter(m, bl)
	a = m.M
	eQ = 0
	im = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < im {
		dp = eP
		dq = eQ
		goto l
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = in
	if in != 0 {
		dp = eP
		dq = eQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	dp = eP
	dq = eQ
	goto l
a6:
	eh = 0
	ei = eh
	ej = eh
	ek = eh
	el = 415
	em = eh
	goto ab
e:
	a6 = bR
	a7 = bS
	a8 = bT
	a9 = bU
	ba = bV
	bb = bW
	bc = bX
	bd = bY
	be = bZ
	bf = 0
	bg = e
	goto d
b:
	bR = ae
	bS = af
	bT = ag
	bU = 0
	bV = ah
	bW = ai
	bX = k
	bY = aj
	bZ = ak
	goto e
a:
	gY = 0
	ae = gY
	af = gY
	ag = gY
	ah = g
	ai = h
	aj = i
	ak = j
	goto b
a7:
	g = rp
	h = 0
	i = c
	j = d
	goto a
a8:
	ro = 0
	bR = ro
	bS = ro
	bT = rk
	bU = rl
	bV = rm
	bW = rn
	bX = k
	bY = c
	bZ = d
	goto e
ac:
	rk = 0
	rl = gV
	rm = gW
	rn = gX
	goto a8
a9:
	a6 = rc
	a7 = rd
	a8 = re
	a9 = 0
	ba = rf
	bb = rg
	bc = k
	bd = rh
	be = ri
	bf = rj
	bg = e
	goto d
ba:
	rc = q5
	rd = 0
	re = q6
	rf = q7
	rg = q8
	rh = q9
	ri = ra
	rj = rb
	goto a9
bb:
	q4 = 0
	q5 = q1
	q6 = q4
	q7 = q2
	q8 = q4
	q9 = c
	ra = d
	rb = q3
	goto ba
m:
	q5 = 0
	q6 = eb
	q7 = ec
	q8 = ed
	q9 = ee
	ra = ef
	rb = eg
	goto ba
ad:
	gR = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	zW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	qG = 25
	qH = 31
	qI = 2
	qJ = 7
	qK = Fn4960(m, b+16, 5, zW+zX+76, qF<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qF)>>(uint(qI)%32))&qJ|(qE<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qE)>>(uint(qI)%32))&qJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qK
	if qK != 0 {
		goto d8
	}
	a6 = ad
	a7 = aK
	a8 = 0
	a9 = b2
	ba = 426
	bb = F
	bc = k
	bd = c
	be = d
	bf = p
	bg = e
	goto d
ae:
	a6 = gJ
	a7 = 0
	a8 = gK
	a9 = gL
	ba = gM
	bb = gN
	bc = k
	bd = gO
	be = gP
	bf = gQ
	bg = e
	goto d
af:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zH = m.G33
	if gI != zH {
		goto d9
	}
	qD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qD {
		aK = n
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qD + 1
	aK = n
	goto ad
bc:
	gJ = 0
	gK = qw
	gL = qx
	gM = qy
	gN = qz
	gO = qA
	gP = qB
	gQ = qC
	goto ae
bd:
	qw = 0
	qx = qs
	qy = qt
	qz = qu
	qA = c
	qB = d
	qC = qv
	goto bc
be:
	g = 434
	h = bC
	i = c
	j = d
	goto a
n:
	bR = d2
	bS = d3
	bT = d4
	bU = 0
	bV = d5
	bW = d6
	bX = k
	bY = c
	bZ = bH
	goto e
ag:
	d2 = gE
	d3 = 0
	d4 = gF
	d5 = gG
	d6 = gH
	goto n
ah:
	qr = 0
	gE = gC
	gF = qr
	gG = gD
	gH = qr
	goto ag
ai:
	gE = gB
	gF = 0
	gG = f7
	gH = a4
	goto ag
bf:
	qq = 0
	d2 = c6
	d3 = qo
	d4 = qq
	d5 = qp
	d6 = qq
	goto n
aj:
	qn = 0
	eb = qn
	ec = gz
	ed = qn
	ee = gA
	ef = l
	eg = aD
	goto m
bg:
	a6 = qi
	a7 = qj
	a8 = qk
	a9 = 0
	ba = ql
	bb = qm
	bc = k
	bd = aa
	be = l
	bf = aD
	bg = e
	goto d
bh:
	d1 = 0
	qi = d1
	qj = d1
	qk = d1
	ql = qh
	qm = d1
	goto bg
bi:
	qi = 0
	qj = bL
	qk = qf
	ql = oo
	qm = qg
	goto bg
ak:
	qe = 0
	qf = qe
	qg = qe
	goto bi
ea:
	qh = 451
	goto bh
bj:
	goto ea
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ce
	c = cf
	d = cg
	eV = e
	eW = u
	eX = n
	goto a1
al:
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	ce = gw
	cf = gx
	cg = gy
	goto g
eb:
	zh = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[166])))
	zi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(zi)+72))
	if pl == 0 {
		goto ec
	}
	zj = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, aH, pk)
	a = m.M
	aI = zj
ed:
	if aI != 0 {
		goto ee
	}
	gq = 0
	a6 = gq
	a7 = aH
	a8 = gq
	a9 = K
	ba = pd
	bb = gq
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
bk:
	pj = 0
	qw = pj
	qx = pe
	qy = pf
	qz = pj
	qA = pg
	qB = ph
	qC = pi
	goto bc
ef:
	if d == 0 {
		goto am
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nw {
		goto am
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nx
	if nx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	xU = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[167])))
	xV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if nz == 0 {
		goto eg
	}
	xW = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, e, ny)
	a = m.M
	a4 = xW
eh:
	f7 = 446
	if a4 == 0 {
		gC = c4
		gD = f7
		goto ah
	}
	nA = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[154])))
	f8 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[168])))
	xZ = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, xY, f8, xZ)
	a = m.M
	if c5 == 0 {
		goto ei
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nB {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = nB + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	dW = c5
ek:
	x3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[169])))
	x4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(x4)+72))
	if nF == 0 {
		goto el
	}
	x5 = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, dW, nE)
	a = m.M
	bK = x5
em:
	if bK == 0 {
		gB = c4
		goto ai
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nG = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nG {
		goto bl
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = nH
	if nH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bl:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nI
	nJ = m.Env.PyObject_IsInstance(m, a4, bK)
	a = m.M
	if nJ != -1 {
		goto en
	}
	d2 = nI
	d3 = bK
	d4 = 0
	d5 = f7
	d6 = a4
	goto n
f:
	f6 = 0
	ae = bI
	af = f6
	ag = f6
	ah = bJ
	ai = f6
	aj = c
	ak = d
	goto b
an:
	c4 = 0
	bH = m.Env.PyList_New(m, c4)
	a = m.M
	if bH != 0 {
		goto ef
	}
	bI = c4
	bJ = 445
	goto f
eo:
	mT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mT {
		goto bm
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mU
	if mU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bm:
	w5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[170])))
	w6 = m.G5
	if cV != w6 {
		goto ep
	}
	w7 = m.G5
	if B != w7 {
		goto o
	}
	cW = 1
p:
	mY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mY {
		goto bn
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mZ
	if mZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m0
	if cW == m0 {
		goto an
	}
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[171])))
	if xi == 0 {
		goto bo
	}
	xj = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[172])))
	xk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if m2 == 0 {
		goto eq
	}
	xl = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, f, m1)
	a = m.M
	I = xl
er:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	fW = 439
	if I == 0 {
		bI = bF
		bJ = fW
		goto f
	}
	xn = m.G26
	if I == xn {
		goto bp
	}
	xo = m.G14
	if I == xo {
		goto bp
	}
	xp = m.G5
	if I != xp {
		goto es
	}
bp:
	xq = m.G26
	m5 = base.B2i32(I == xq)
et:
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < m6 {
		goto bq
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m7
	if m7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m8
	if m5 != 0 {
		goto bo
	}
	xr = m.G12
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	fX = 0
	Fn4674(m, xs, fX, fX, fX)
	a = m.M
	g = fW
	h = m8
	i = c
	j = d
	goto a
h:
	mS = 0
	ae = cS
	af = mS
	ag = mS
	ah = cT
	ai = cU
	aj = c
	ak = d
	goto b
br:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[154])))
	fy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[173])))
	v7 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, v6, fy, v7)
	a = m.M
	if dK == lr {
		goto eu
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lt {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = lt + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK
ew:
	wb = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[172])))
	wc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if ly == 0 {
		goto ex
	}
	wd = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, f, lx)
	a = m.M
	b8 = wd
ey:
	fz = 433
	if b8 == 0 {
		g = fz
		h = a0
		i = c
		j = d
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wf = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	wg = m.G32
	if wf == wg {
		goto ez
	}
	a2 = 0
	dL = ds
	dM = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	wh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lD = 0
	X = Fn4636(m, wh, dL, dM, lD)
	a = m.M
	if a2 == lD {
		goto ap
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lE {
		goto ap
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lF
	if lF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	lG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lG {
		goto bs
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lH
	if lH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bs:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lI = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lI {
		goto bt
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = lJ
	if lJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	if X == bC {
		g = fz
		h = bC
		i = c
		j = d
		goto a
	}
	wi = m.G26
	if X == wi {
		goto bu
	}
	wj = m.G14
	if X == wj {
		goto bu
	}
	wk = m.G5
	if X != wk {
		goto eA
	}
bu:
	wl = m.G26
	lN = base.B2i32(X == wl)
eB:
	lO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lO {
		goto bv
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lP
	if lP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	if lN != 0 {
		goto eC
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lQ
	lR = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[154])))
	fG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[174])))
	wn = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wm, fG, wn)
	a = m.M
	if cM == lQ {
		goto eD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lS {
		Y = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lS + 1
	Y = cM
bw:
	wr = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[172])))
	ws = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(ws)+72))
	if lW == 0 {
		goto eE
	}
	wt = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, f, lV)
	a = m.M
	dN = wt
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	fH = 434
	if dN == 0 {
		gV = Y
		gW = fH
		gX = bC
		goto ac
	}
	wv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ww = m.G32
	if wv == ww {
		goto eG
	}
	bD = Y
	dO = -2147483647
	dP = ds
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	wx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	l9 = 0
	Z = Fn4636(m, bD, dP, dO, l9)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dQ == l9 {
		goto ar
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ma {
		goto ar
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mb
	if mb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mc {
		goto bx
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = md
	if md != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	me = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
by:
	if Z == 0 {
		g = fH
		h = bC
		i = c
		j = d
		goto a
	}
	wy = m.G26
	if Z == wy {
		goto bz
	}
	wz = m.G14
	if Z == wz {
		goto bz
	}
	wA = m.G5
	if Z != wA {
		goto eH
	}
bz:
	wB = m.G26
	mj = base.B2i32(Z == wB)
eI:
	mk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mk {
		goto bA
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ml
	if ml != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bA:
	if mj == 0 {
		goto an
	}
eC:
	mm = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[154])))
	fM = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[175])))
	wD = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fM, wD)
	a = m.M
	if cO == 0 {
		goto eJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mn {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = mn + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	a3 = cO
eL:
	wH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	wI = m.G32
	if wH == wI {
		goto eM
	}
	mu = a3
	mv = -2147483648
	bE = 0
	mw = ds
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	wJ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	if cP == 0 {
		mG = bE
		goto eO
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mx {
		my = cP
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mx + 1
	wK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	my = wK
eP:
	A = m.Env.PyObject_Vectorcall(m, mu, mw, mv, my)
	a = m.M
	if bE == 0 {
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mz {
		goto as
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mA
	if mA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mB {
		goto bB
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mC
	if mC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mD {
		goto bC
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mE
	if mE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bC:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mF
	if A != 0 {
		goto eQ
	}
	mG = mF
eO:
	mH = 0
	rk = mH
	rl = mG
	rm = 436
	rn = mH
	goto a8
bD:
	lp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lp {
		goto bE
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lq
	if lq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bE:
	if lo != 0 {
		goto br
	}
	dJ = 0
	v4 = m.G12
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	Fn4674(m, v5, dJ, dJ, dJ)
	a = m.M
	g = dx
	h = dJ
	i = c
	j = d
	goto a
at:
	g = 464
	h = fx
	i = c
	j = d
	goto a
bF:
	g = 470
	h = ff
	i = c
	j = d
	goto a
bG:
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[177])))
	cL = m.Env.PyUnicode_Concat(m, v1, lj)
	a = m.M
	if cL == 0 {
		goto bF
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lk = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lk {
		goto bH
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ll
	if ll != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bH:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	v2 = m.G12
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	Fn4674(m, v3, cL, b7, b7)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lm {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ln
	if ln != 0 {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	g = dB
	h = b7
	i = c
	j = d
	goto a
q:
	li = 0
	ae = li
	af = dG
	ag = li
	ah = dH
	ai = dI
	aj = c
	ak = d
	goto b
eR:
	if kc == 0 {
		goto bI
	}
	va = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[178])))
	vb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if kj == 0 {
		goto eS
	}
	vc = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, e, ki)
	a = m.M
	b4 = vc
eT:
	kk = 473
	if b4 == 0 {
		rp = kk
		goto a7
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kl {
		goto bJ
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = km
	if km != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bJ:
	ve = m.G5
	if b4 != ve {
		goto bI
	}
	dC = 0
	vf = m.G12
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	Fn4674(m, vg, dC, dC, dC)
	a = m.M
	g = kk
	h = dC
	i = c
	j = d
	goto a
eU:
	u6 = m.G1
	cH = m.Env.PyObject_Repr(m, n)
	a = m.M
	if cH != 0 {
		goto eV
	}
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kh
	g = 470
	h = kh
	i = c
	j = d
	goto a
bK:
	up = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[167])))
	uq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if ju == 0 {
		goto eW
	}
	ur = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, e, jt)
	a = m.M
	bu = ur
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	a0 = 0
	if bu != 0 {
		goto eY
	}
	g = 429
	h = a0
	i = c
	j = d
	goto a
r:
	tG = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[167])))
	tH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if i9 == 0 {
		goto eZ
	}
	tI = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, e, i8)
	a = m.M
	br = tI
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	bs = 0
	cD = 422
	if br == bs {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ja {
		goto bL
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jb
	if jb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tK = m.G5
	if br == tK {
		goto e1
	}
	tL = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[167])))
	tM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if jd == 0 {
		goto e2
	}
	tN = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, e, jc)
	a = m.M
	ar = tN
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	tP = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[179])))
	tQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jf == 0 {
		goto e4
	}
	tR = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ar, je)
	a = m.M
	x = tR
e5:
	if x == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tT = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[180])))
	tU = m.G5
	if cE != tU {
		goto e6
	}
	tV = m.G5
	if x != tV {
		goto s
	}
	cF = 0
t:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bN
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bN:
	if cF == 0 {
		goto bK
	}
e1:
	t5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[181])))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if jo == 0 {
		goto e7
	}
	t7 = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, fa, jn)
	a = m.M
	bt = t7
e8:
	jp = 424
	if bt == 0 {
		g = jp
		h = bs
		i = c
		j = d
		goto a
	}
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[181])))
	p = Fn4938(m, l1, ua, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	if p == 0 {
		gV = bt
		gW = jp
		gX = bs
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jq {
		goto bO
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jr
	if jr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bO:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	fb = 425
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[182])))
	F = Fn4635(m, uc)
	a = m.M
	if F == b2 {
		pe = b2
		pf = fb
		pg = c
		ph = d
		pi = p
		goto bk
	}
	fc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ud = m.G33
	if fc != ud {
		goto e9
	}
	js = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < js {
		ad = p
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = js + 1
	ad = p
	goto af
bP:
	if i7 == 0 {
		goto bK
	}
	goto r
u:
	i3 = 421
	aq = m.Env.PyObject_RichCompare(m, l6, cC, int32(2))
	a = m.M
	if aq == 0 {
		rp = i3
		goto a7
	}
	tB = m.G26
	if aq == tB {
		goto bQ
	}
	tC = m.G14
	if aq == tC {
		goto bQ
	}
	tD = m.G5
	if aq != tD {
		goto fa
	}
bQ:
	tE = m.G26
	e6 = base.B2i32(aq == tE)
fb:
	i4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i4 {
		goto bR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i5
	if i5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bR:
	i6 = 0
	if e6 < i6 {
		bI = i6
		bJ = i3
		goto f
	}
	i7 = e6
	goto bP
dY:
	iZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iZ {
		goto bS
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i0
	if i0 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bS:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if i1 <= 1073741823 {
		goto fc
	}
	ci = an
	cj = o
	g1 = f
	ck = T
	cl = S
	cm = k
	cn = c
	co = d
	cp = 0
	cq = U
	cr = ao
	cs = ap
	goto aK
dZ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto fd
	}
	te = m.G20
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, iy, tf)
	a = m.M
	if tg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	iz = Fn4647(m, eZ)
	a = m.M
	if iz == 0 {
		goto a6
	}
	E = iz
	goto a3
d0:
	tk = m.Env.PyObject_GetAttr(m, u, iA)
	a = m.M
	aY = tk
	goto d1
d2:
	tl = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[183])))
	tm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if iD == 0 {
		goto fe
	}
	tn = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, u, iC)
	a = m.M
	bp = tn
ff:
	if bp != 0 {
		goto fg
	}
	iE = 0
	ei = iE
	ej = aY
	ek = E
	el = 418
	em = iE
	goto ab
fe:
	to = m.Env.PyObject_GetAttr(m, u, iC)
	a = m.M
	bp = to
	goto ff
fg:
	tp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tq = m.G32
	if tp == tq {
		goto fh
	}
	aZ = E
	dt = -2147483648
	du = dr
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	tr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tr
	ts = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[184])))
	if bq != 0 {
		goto fi
	}
	iU = bp
	iV = aY
	iW = aZ
fj:
	ei = iU
	ej = iV
	ek = iW
	el = 415
	em = 0
	goto ab
fh:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e1
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iF {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = iF + 1
fk:
	iG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iG {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iG + 1
fl:
	e2 = 1
	e3 = b + 16
	iH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iH {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iI
	if iI != 0 {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aZ = cB
	dt = e2
	du = e3
	goto au
fm:
	if U == 0 {
		goto av
	}
	iX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iX {
		goto av
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iY
	if iY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[180])))
	tv = m.G5
	if cC != tv {
		goto fn
	}
	tw = m.G5
	if l6 != tw {
		goto u
	}
	goto r
fi:
	iJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iJ {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iJ + 1
fo:
	tt = m.Env.PyObject_Vectorcall(m, aZ, du, dt, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tt
	dv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dv == 0 {
		goto aw
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iK {
		goto aw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iL
	if iL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bT:
	iO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iO {
		goto bU
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iP
	if iP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bU:
	iQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iQ {
		goto bV
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iR
	if iR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bV:
	iS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iS {
		goto bW
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iT
	if iT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bW:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto fm
	}
	e4 = 0
	iU = e4
	iV = e4
	iW = e4
	goto fj
fn:
	e5 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tx = m.G25
	if e5 == tx {
		goto u
	}
	ty = m.G27
	if e5 != ty {
		goto fp
	}
	if l6 == cC {
		goto r
	}
	goto u
fp:
	tz = m.G33
	if e5 != tz {
		goto u
	}
	if l6 == cC {
		goto r
	}
	tA = m.Env.PyUnicode_Equal(m, l6, cC)
	a = m.M
	i7 = base.B2i32(tA != 0)
	goto bP
fc:
	i2 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	rO = an
	rP = f
	rQ = o
	gZ = i2
	g0 = f
	rR = T
	rS = S
	rT = k
	rU = c
	rV = d
	rW = 0
	rX = U
	rY = ao
	rZ = ap
	goto aL
fa:
	tF = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	e6 = tF
	goto fb
eZ:
	tJ = m.Env.PyObject_GetAttr(m, e, i8)
	a = m.M
	br = tJ
	goto e0
e2:
	tO = m.Env.PyObject_GetAttr(m, e, jc)
	a = m.M
	ar = tO
	goto e3
e4:
	tS = m.Env.PyObject_GetAttr(m, ar, je)
	a = m.M
	x = tS
	goto e5
fq:
	t4 = m.Env.PyUnicode_Equal(m, x, cE)
	a = m.M
	cF = base.B2i32(t4 == 0)
	goto t
s:
	as = m.Env.PyObject_RichCompare(m, x, cE, int32(3))
	a = m.M
	if as == 0 {
		gV = x
		gW = cD
		gX = bs
		goto ac
	}
	tZ = m.G26
	if as == tZ {
		goto bX
	}
	t0 = m.G14
	if as == t0 {
		goto bX
	}
	t1 = m.G5
	if as != t1 {
		goto fr
	}
bX:
	t2 = m.G26
	e8 = base.B2i32(as == t2)
fs:
	ji = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ji {
		goto bY
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jj
	if jj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bY:
	jk = 0
	if jk <= e8 {
		cF = e8
		goto t
	}
	e9 = 0
	bR = jk
	bS = e9
	bT = e9
	bU = x
	bV = cD
	bW = e9
	bX = k
	bY = c
	bZ = d
	goto e
e6:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tW = m.G25
	if e7 == tW {
		goto s
	}
	tX = m.G27
	if e7 != tX {
		goto ft
	}
	if x != cE {
		goto s
	}
	cF = 0
	goto t
ft:
	tY = m.G33
	if e7 != tY {
		goto s
	}
	if x != cE {
		goto fq
	}
	cF = 0
	goto t
fr:
	t3 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e8 = t3
	goto fs
e7:
	t8 = m.Env.PyObject_GetAttr(m, fa, jn)
	a = m.M
	bt = t8
	goto e8
e9:
	ue = m.G27
	if fc != ue {
		goto fu
	}
	uf = m.G27
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+44))
	uh = m.T0[ug].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	dw = uh
bZ:
	if dw != 0 {
		ad = dw
		goto af
	}
	qs = b2
	qt = 426
	qu = F
	qv = p
	goto bd
fu:
	ui = m.G25
	if fc == ui {
		uj = m.G25
		uk = *(*int32)(unsafe.Add(a, uint32(uj)+44))
		ul = m.T0[uk].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		dw = ul
		goto bZ
	}
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[185])))
	uo = m.Env.PyObject_Format(m, p, un)
	a = m.M
	dw = uo
	goto bZ
eW:
	us = m.Env.PyObject_GetAttr(m, e, jt)
	a = m.M
	bu = us
	goto eX
eY:
	jv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b0:
	ut = m.G5
	if bu == ut {
		goto fv
	}
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[171])))
	if uv == 0 {
		goto br
	}
	uw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[167])))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if jy == 0 {
		goto fw
	}
	uy = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, e, jx)
	a = m.M
	at = uy
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	dx = 430
	if at == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	uA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[186])))
	uB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if jA == 0 {
		goto fy
	}
	uC = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, at, jz)
	a = m.M
	G = uC
fz:
	if G == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto b1
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	uE = m.G26
	if G == uE {
		goto b2
	}
	uF = m.G14
	if G == uF {
		goto b2
	}
	uG = m.G5
	if G != uG {
		goto fA
	}
b2:
	uH = m.G26
	lo = base.B2i32(G == uH)
	goto bD
fv:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jG
	jH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[154])))
	fd = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[187])))
	uJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, uI, fd, uJ)
	a = m.M
	if cG == jG {
		goto fB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jI {
		V = cG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jI + 1
	V = cG
b3:
	uN = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[188])))
	uO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jM == 0 {
		goto fC
	}
	uP = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, e, jL)
	a = m.M
	bv = uP
fD:
	if bv != 0 {
		goto fE
	}
	dG = V
	dH = 466
	dI = a0
	goto q
fw:
	uz = m.Env.PyObject_GetAttr(m, e, jx)
	a = m.M
	at = uz
	goto fx
fy:
	uD = m.Env.PyObject_GetAttr(m, at, jz)
	a = m.M
	G = uD
	goto fz
fA:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if jD <= jE {
		lo = jE
		goto bD
	}
	jF = 0
	ae = jD
	af = jF
	ag = jF
	ah = dx
	ai = G
	aj = c
	ak = d
	goto b
fB:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto fF
	}
	uK = m.G20
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_GivenExceptionMatches(m, jJ, uL)
	a = m.M
	if uM == 0 {
		fx = a0
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	jK = Fn4647(m, fd)
	a = m.M
	if jK == 0 {
		fx = a0
		goto at
	}
	V = jK
	goto b3
fC:
	uQ = m.Env.PyObject_GetAttr(m, e, jL)
	a = m.M
	bv = uQ
	goto fD
fE:
	uR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	uS = m.G32
	if uR == uS {
		goto fG
	}
	b3 = V
	jR = -2147483648
	jS = 0
	jT = dr
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jS
	uT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[189])))
	if bw != 0 {
		goto fI
	}
	j4 = b3
	j5 = bv
fJ:
	j6 = 0
	ae = j6
	af = j4
	ag = j5
	ah = 464
	ai = j6
	aj = c
	ak = d
	goto b
fG:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	fe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jN {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jN + 1
fK:
	jO = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jO {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jO + 1
fL:
	jP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jP {
		goto b4
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ
	if jQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b4:
	b3 = fe
	jR = 1
	jS = dy
	jT = b + 16
	goto fH
fM:
	uV = m.G26
	if bx == uV {
		goto b5
	}
	uW = m.G14
	if bx == uW {
		goto b5
	}
	uX = m.G5
	if bx != uX {
		goto fN
	}
b5:
	uY = m.G26
	j9 = base.B2i32(bx != uY)
	dA = bx
fO:
	ka = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ka {
		goto b6
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = kb
	if kb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u0 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[171])))
	if j9 != 0 {
		goto eR
	}
	if kc == 0 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	u1 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[178])))
	u2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if ke == 0 {
		goto fP
	}
	u3 = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, e, kd)
	a = m.M
	by = u3
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ff = 0
	dB = 469
	if by == ff {
		g = dB
		h = ff
		i = c
		j = d
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kf {
		goto b7
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kg
	if kg != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u5 = m.G5
	if by == u5 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	goto eU
fI:
	jU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jU {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jU + 1
fR:
	uU = m.Env.PyObject_Vectorcall(m, b3, jT, jR, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dz == 0 {
		goto ax
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jV {
		goto ax
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jW
	if jW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jX {
		goto b8
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jY
	if jY != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b8:
	jZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jZ {
		goto b9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j0
	if j0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b9:
	j1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j1 {
		goto ca
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = j2
	if j2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		goto fM
	}
	j3 = 0
	j4 = j3
	j5 = j3
	goto fJ
fN:
	j7 = 0
	j8 = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	if j8 < j7 {
		fx = j7
		goto at
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j9 = base.B2i32(j8 == 0)
	dA = uZ
	goto fO
fP:
	u4 = m.Env.PyObject_GetAttr(m, e, kd)
	a = m.M
	by = u4
	goto fQ
eV:
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[185])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	u9 = m.G33
	if u8 == u9 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
		lj = cH
		goto bG
	}
	fg = Fn4959(m, cH, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg != 0 {
		lj = fg
		goto bG
	}
	goto bF
bI:
	vh = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[178])))
	vi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if ko == 0 {
		goto fS
	}
	vj = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e, kn)
	a = m.M
	au = vj
fT:
	H = 0
	b5 = 474
	if au == H {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	vl = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[190])))
	vm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if kq == 0 {
		goto fU
	}
	vn = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, au, kp)
	a = m.M
	fh = vn
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	if fh == 0 {
		dG = au
		dH = b5
		dI = H
		goto q
	}
	kr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kr {
		goto cb
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ks
	if ks != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cb:
	kt = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[154])))
	fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[168])))
	vq = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, vp, fi, vq)
	a = m.M
	if cI == 0 {
		goto fW
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ku {
		av = cI
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ku + 1
	av = cI
cc:
	vu = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[191])))
	vv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(vv)+72))
	if ky == 0 {
		goto fX
	}
	vw = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	bz = vw
fY:
	if bz == 0 {
		dG = av
		dH = b5
		dI = H
		goto q
	}
	kz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kz {
		goto cd
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kA
	if kA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cd:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kB = m.Env.PyObject_IsInstance(m, vy, bz)
	a = m.M
	if kB == -1 {
		cS = bz
		cT = b5
		cU = H
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kC {
		goto ce
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = kD
	if kD != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kE {
		goto cf
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kF
	if kF != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cf:
	if kB == 0 {
		goto fZ
	}
	vz = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[192])))
	vA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if kH == 0 {
		goto f0
	}
	vB = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, f, kG)
	a = m.M
	v = vB
f1:
	fk = 475
	if v == 0 {
		g = fk
		h = H
		i = c
		j = d
		goto a
	}
	vD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[178])))
	vE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if kJ == 0 {
		goto f2
	}
	vF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, e, kI)
	a = m.M
	a1 = vF
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if a1 == 0 {
		cS = v
		cT = fk
		cU = H
		goto h
	}
	vH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vI = m.G11
	if vH != vI {
		goto f4
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kK <= dD {
		goto cg
	}
	if dD <= kK>>1 {
		goto cg
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kL {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kL + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dD + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vJ+dD<<2))) = a1
v:
	kR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kR {
		goto ch
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kS
	if kS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ch:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kT = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kT {
		ce = k
		cf = c
		cg = d
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kU
	if kU == 0 {
		gv = fl
		gw = k
		gx = c
		gy = d
		goto al
	}
	ce = k
	cf = c
	cg = d
	goto g
eS:
	vd = m.Env.PyObject_GetAttr(m, e, ki)
	a = m.M
	b4 = vd
	goto eT
fS:
	vk = m.Env.PyObject_GetAttr(m, e, kn)
	a = m.M
	au = vk
	goto fT
fU:
	vo = m.Env.PyObject_GetAttr(m, au, kp)
	a = m.M
	fh = vo
	goto fV
fW:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto f6
	}
	vr = m.G20
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, kv, vs)
	a = m.M
	if vt == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f6:
	kw = Fn4647(m, fi)
	a = m.M
	if kw == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	av = kw
	goto cc
fX:
	vx = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	bz = vx
	goto fY
ci:
	g = 477
	h = H
	i = c
	j = d
	goto a
f7:
	lg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lg {
		ce = k
		cf = c
		cg = d
		goto g
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = lh
	if lh != 0 {
		ce = k
		cf = c
		cg = d
		goto g
	}
	gv = dF
	gw = k
	gx = c
	gy = d
	goto al
ay:
	ae = fs
	af = ft
	ag = fu
	ah = fv
	ai = 0
	aj = c
	ak = d
	goto b
fZ:
	kV = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[154])))
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[193])))
	vO = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vN, fm, vO)
	a = m.M
	if cJ == 0 {
		goto f8
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kW {
		W = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kW + 1
	W = cJ
cj:
	vS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[178])))
	vT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if k0 == 0 {
		goto f9
	}
	vU = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, e, kZ)
	a = m.M
	bA = vU
ga:
	fn = 477
	if bA == 0 {
		dG = W
		dH = fn
		dI = H
		goto q
	}
	vW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	vX = m.G32
	if vW == vX {
		goto gb
	}
	bB = 0
	b6 = W
	k5 = -2147483648
	k6 = ds
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	vY = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK != 0 {
		goto gd
	}
	fs = bB
	ft = b6
	fu = bA
	fv = fn
	goto ay
f0:
	vC = m.Env.PyObject_GetAttr(m, f, kG)
	a = m.M
	v = vC
	goto f1
f2:
	vG = m.Env.PyObject_GetAttr(m, e, kI)
	a = m.M
	a1 = vG
	goto f3
ge:
	kP = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < kP {
		goto v
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = kQ
	if kQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto v
ck:
	fs = v
	ft = kO
	fu = 0
	fv = fk
	goto ay
f4:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	kN = 0
	dE = m.Env.PyObject_VectorcallMethod(m, vM, b+16, int32(-2147483646), kN)
	a = m.M
	if dE != 0 {
		goto ge
	}
	kO = kN
	goto ck
cg:
	kM = 0
	vK = m.Env.PyList_Append(m, v, a1)
	a = m.M
	if vK < kM {
		kO = kM
		goto ck
	}
	goto v
f8:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto gf
	}
	vP = m.G20
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = m.Env.PyErr_GivenExceptionMatches(m, kX, vQ)
	a = m.M
	if vR == 0 {
		goto ci
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	kY = Fn4647(m, fm)
	a = m.M
	if kY == 0 {
		goto ci
	}
	W = kY
	goto cj
f9:
	vV = m.Env.PyObject_GetAttr(m, e, kZ)
	a = m.M
	bA = vV
	goto ga
gb:
	fo = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < k1 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = k1 + 1
gg:
	k2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < k2 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = k2 + 1
gh:
	k3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k3 {
		goto cl
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k4
	if k4 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cl:
	bB = fp
	b6 = fo
	k5 = 1
	k6 = b + 16
	goto gc
gd:
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k7 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = k7 + 1
gi:
	vZ = m.Env.PyObject_Vectorcall(m, b6, k6, k5, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	if bB == 0 {
		goto az
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k8 {
		goto az
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = k9
	if k9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	la = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < la {
		goto cm
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lb
	if lb != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cm:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lc = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lc {
		goto cn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ld
	if ld != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < le {
		goto co
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lf
	if lf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
co:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dF != 0 {
		goto f7
	}
	fr = 0
	fs = fr
	ft = fr
	fu = fr
	fv = fn
	goto ay
eu:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu == 0 {
		goto cp
	}
	v8 = m.G20
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, lu, v9)
	a = m.M
	if wa != 0 {
		goto gj
	}
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	g = 433
	h = lv
	i = c
	j = d
	goto a
cp:
	lw = Fn4647(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lw
	if lw != 0 {
		goto ew
	}
	g = 433
	h = a0
	i = c
	j = d
	goto a
gj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
ex:
	we = m.Env.PyObject_GetAttr(m, f, lx)
	a = m.M
	b8 = we
	goto ey
ez:
	b9 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lz {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lz + 1
gk:
	lA = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lA {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lA + 1
gl:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fB
	fD = 2
	fE = b + 16
	lB = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lB {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = lC
	if lC != 0 {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	a2 = b9
	dL = fE
	dM = fD
	goto ao
eA:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if lK <= lL {
		lN = lL
		goto eB
	}
	lM = 0
	ae = lK
	af = lM
	ag = lM
	ah = fz
	ai = X
	aj = c
	ak = d
	goto b
eD:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto gm
	}
	wo = m.G20
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, lT, wp)
	a = m.M
	if wq == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gm:
	lU = Fn4647(m, fG)
	a = m.M
	if lU == 0 {
		goto be
	}
	Y = lU
	goto bw
eE:
	wu = m.Env.PyObject_GetAttr(m, f, lV)
	a = m.M
	dN = wu
	goto eF
eG:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lX {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lX + 1
gn:
	lY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lY {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lY + 1
gp:
	fJ = 2
	fK = b + 16
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	l8 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l8
	if l8 != 0 {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bD = cN
	dO = fJ
	dP = fK
	goto aq
eH:
	mg = 0
	mh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if mg <= mh {
		mj = mh
		goto eI
	}
	mi = 0
	ae = mg
	af = mi
	ag = mi
	ah = fH
	ai = Z
	aj = c
	ak = d
	goto b
eJ:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cq
	}
	wE = m.G20
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, mo, wF)
	a = m.M
	if wG != 0 {
		goto gq
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mp
	g = 436
	h = mp
	i = c
	j = d
	goto a
cq:
	fN = Fn4647(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fN
	if fN != 0 {
		a3 = fN
		goto eL
	}
	g = 436
	h = bC
	i = c
	j = d
	goto a
gq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
eM:
	dR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mq {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mq + 1
gr:
	mr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mr {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mr + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
	ms = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ms {
		goto cr
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mt
	if mt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	mu = dR
	mv = 1
	bE = fO
	mw = b + 16
	goto eN
eQ:
	wL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[196])))
	wM = m.G5
	if cQ != wM {
		goto gt
	}
	wN = m.G5
	if A != wN {
		goto w
	}
	cR = 1
x:
	mM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mM {
		goto cs
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mN
	if mN != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cs:
	if cR == 0 {
		goto an
	}
	wX = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[167])))
	wY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mP == 0 {
		goto gu
	}
	wZ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, e, mO)
	a = m.M
	ax = wZ
gv:
	bF = 0
	dS = 437
	if ax == bF {
		bI = bF
		bJ = dS
		goto f
	}
	w1 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[179])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if mR == 0 {
		goto gw
	}
	w3 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ax, mQ)
	a = m.M
	B = w3
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	if B != 0 {
		goto eo
	}
	cS = bF
	cT = dS
	cU = ax
	goto h
gy:
	wW = m.Env.PyUnicode_Equal(m, A, cQ)
	a = m.M
	cR = base.B2i32(wW != 0)
	goto x
w:
	mI = 436
	aw = m.Env.PyObject_RichCompare(m, A, cQ, int32(2))
	a = m.M
	if aw != 0 {
		goto gz
	}
	cS = 0
	cT = mI
	cU = A
	goto h
gt:
	fR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wO = m.G25
	if fR == wO {
		goto w
	}
	wP = m.G27
	if fR != wP {
		goto gA
	}
	if A != cQ {
		goto w
	}
	cR = 1
	goto x
gA:
	wQ = m.G33
	if fR != wQ {
		goto w
	}
	if A != cQ {
		goto gy
	}
	cR = 1
	goto x
gz:
	wR = m.G26
	if aw == wR {
		goto ct
	}
	wS = m.G14
	if aw == wS {
		goto ct
	}
	wT = m.G5
	if aw != wT {
		goto gB
	}
ct:
	wU = m.G26
	fS = base.B2i32(aw == wU)
gC:
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mJ {
		goto cu
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mK
	if mK != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cu:
	mL = 0
	if mL <= fS {
		cR = fS
		goto x
	}
	cS = mL
	cT = mI
	cU = A
	goto h
gB:
	wV = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	fS = wV
	goto gC
gu:
	w0 = m.Env.PyObject_GetAttr(m, e, mO)
	a = m.M
	ax = w0
	goto gv
gw:
	w4 = m.Env.PyObject_GetAttr(m, ax, mQ)
	a = m.M
	B = w4
	goto gx
gD:
	xg = m.Env.PyUnicode_Equal(m, B, cV)
	a = m.M
	cW = base.B2i32(xg != 0)
	goto p
o:
	ay = m.Env.PyObject_RichCompare(m, B, cV, int32(2))
	a = m.M
	if ay == 0 {
		bI = bF
		bJ = dS
		goto f
	}
	xb = m.G26
	if ay == xb {
		goto cv
	}
	xc = m.G14
	if ay == xc {
		goto cv
	}
	xd = m.G5
	if ay != xd {
		goto gE
	}
cv:
	xe = m.G26
	fU = base.B2i32(ay == xe)
gF:
	mV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mV {
		goto cw
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mW
	if mW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cw:
	mX = 0
	if mX <= fU {
		cW = fU
		goto p
	}
	fV = 0
	ae = fV
	af = mX
	ag = fV
	ah = dS
	ai = fV
	aj = c
	ak = d
	goto b
ep:
	fT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w8 = m.G25
	if fT == w8 {
		goto o
	}
	w9 = m.G27
	if fT != w9 {
		goto gG
	}
	if B != cV {
		goto o
	}
	cW = 1
	goto p
gG:
	xa = m.G33
	if fT != xa {
		goto o
	}
	if B != cV {
		goto gD
	}
	cW = 1
	goto p
gE:
	xf = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	fU = xf
	goto gF
bo:
	xt = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[172])))
	xu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = *(*int32)(unsafe.Add(a, uint32(xu)+72))
	if na == 0 {
		goto gH
	}
	xv = m.T0[na].(func(*base.Module, int32, int32) int32)(m, f, m9)
	a = m.M
	bG = xv
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	nb = 440
	if bG == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nc = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[181])))
	xy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[197])))
	C = Fn4938(m, bG, xx, xy)
	a = m.M
	if C == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nd {
		goto cx
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ne
	if ne != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cx:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[182])))
	nf = Fn4635(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	cY = 441
	if nf == cX {
		c2 = cY
		c3 = cX
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xB = m.G33
	if fY != xB {
		goto gJ
	}
	ng = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ng {
		az = C
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ng + 1
	az = C
cy:
	nh = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	xP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cZ = Fn4960(m, b+16, 3, xP+99, ni<<25>>31+int32(uint32(ni)>>2)&7)
	a = m.M
	if cZ != 0 {
		goto gK
	}
	qs = az
	qt = 442
	qu = cX
	qv = C
	goto bd
eq:
	xm = m.Env.PyObject_GetAttr(m, f, m1)
	a = m.M
	I = xm
	goto er
es:
	m3 = 0
	m4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if m4 < m3 {
		g = fW
		h = m3
		i = c
		j = d
		goto a
	}
	m5 = m4
	goto et
gH:
	xw = m.Env.PyObject_GetAttr(m, f, m9)
	a = m.M
	bG = xw
	goto gI
i:
	eb = 0
	ec = c2
	ed = c3
	ee = c
	ef = d
	eg = C
	goto m
gJ:
	xC = m.G27
	if fY != xC {
		goto gL
	}
	xD = m.G27
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+44))
	xF = m.T0[xE].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	dT = xF
cz:
	if dT != 0 {
		az = dT
		goto cy
	}
	c2 = 442
	c3 = cX
	goto i
gL:
	xG = m.G25
	if fY == xG {
		xH = m.G25
		xI = *(*int32)(unsafe.Add(a, uint32(xH)+44))
		xJ = m.T0[xI].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		dT = xJ
		goto cz
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[185])))
	xM = m.Env.PyObject_Format(m, C, xL)
	a = m.M
	dT = xM
	goto cz
gK:
	nj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nj {
		goto cA
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nk
	if nk != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cA:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xQ = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	xR = m.G32
	if xQ == xR {
		goto gM
	}
	xS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = xS
	dU = -2147483647
	dV = iq
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	xT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	np = 0
	c1 = Fn4636(m, xT, dV, dU, np)
	a = m.M
	Fn4597(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nq {
		goto cB
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nr
	if nr != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ns = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ns {
		goto cC
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = nt
	if nt != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cC:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if c1 == f5 {
		q1 = f5
		q2 = cY
		q3 = C
		goto bb
	}
	cb = 0
	Fn4674(m, c1, cb, cb, cb)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nu {
		c2 = cY
		c3 = cb
		goto i
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nv
	if nv != 0 {
		c2 = cY
		c3 = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c2 = cY
	c3 = cb
	goto i
gM:
	ca = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = nl + 1
gN:
	nm = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nm {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = nm + 1
gO:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	f2 = 2
	f3 = b + 8
	nn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nn {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = no
	if no != 0 {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	c0 = ca
	dU = f2
	dV = f3
	goto aA
eg:
	xX = m.Env.PyObject_GetAttr(m, e, ny)
	a = m.M
	a4 = xX
	goto eh
ei:
	nC = m.Env.PyErr_Occurred(m)
	a = m.M
	if nC == 0 {
		goto cD
	}
	x0 = m.G20
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_GivenExceptionMatches(m, nC, x1)
	a = m.M
	if x2 != 0 {
		goto gP
	}
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nD
	gB = nD
	goto ai
cD:
	f9 = Fn4647(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		gB = c4
		goto ai
	}
	dW = f9
	goto ek
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cD
el:
	x6 = m.Env.PyObject_GetAttr(m, dW, nE)
	a = m.M
	bK = x6
	goto em
en:
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cE:
	nM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nM {
		goto cF
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nN
	if nN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cF:
	if nJ != 0 {
		goto gQ
	}
	l = bH
y:
	yv = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[167])))
	yw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	od = *(*int32)(unsafe.Add(a, uint32(yw)+72))
	if od == 0 {
		goto gR
	}
	yx = m.T0[od].(func(*base.Module, int32, int32) int32)(m, e, oc)
	a = m.M
	aC = yx
gS:
	aD = 0
	oe = 449
	if aC == aD {
		gz = oe
		gA = c
		goto aj
	}
	yz = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[200])))
	yA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if og == 0 {
		goto gT
	}
	yB = m.T0[og].(func(*base.Module, int32, int32) int32)(m, aC, of)
	a = m.M
	aa = yB
gU:
	if aa != 0 {
		goto gV
	}
	eb = 0
	ec = oe
	ed = aC
	ee = c
	ef = l
	eg = aD
	goto m
gQ:
	x7 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[167])))
	x8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if nP == 0 {
		goto gW
	}
	x9 = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, e, nO)
	a = m.M
	aA = x9
gX:
	c6 = 0
	gb = 447
	if aA == c6 {
		gC = c6
		gD = gb
		goto ah
	}
	yb = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[201])))
	yc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if nR == 0 {
		goto gY
	}
	yd = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, aA, nQ)
	a = m.M
	J = yd
gZ:
	if J == 0 {
		qo = aA
		qp = gb
		goto bf
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nS {
		goto cG
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nT
	if nT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cG:
	yf = m.G26
	if J == yf {
		goto cH
	}
	yg = m.G14
	if J == yg {
		goto cH
	}
	yh = m.G5
	if J != yh {
		goto g0
	}
cH:
	yi = m.G26
	nX = base.B2i32(J == yi)
g1:
	nY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nY {
		goto cI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nZ
	if nZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cI:
	if nX != 0 {
		goto g2
	}
	l = bH
	goto y
gW:
	ya = m.Env.PyObject_GetAttr(m, e, nO)
	a = m.M
	aA = ya
	goto gX
gY:
	ye = m.Env.PyObject_GetAttr(m, aA, nQ)
	a = m.M
	J = ye
	goto gZ
g0:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if nU <= nV {
		nX = nV
		goto g1
	}
	nW = 0
	d2 = nW
	d3 = nU
	d4 = nW
	d5 = gb
	d6 = J
	goto n
g2:
	yj = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[167])))
	yk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(yk)+72))
	if n1 == 0 {
		goto g3
	}
	yl = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, e, n0)
	a = m.M
	aB = yl
g4:
	gc = 448
	if aB == 0 {
		gC = c6
		gD = gc
		goto ah
	}
	yn = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[201])))
	yo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(yo)+72))
	if n3 == 0 {
		goto g5
	}
	yp = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, aB, n2)
	a = m.M
	y = yp
g6:
	if y != 0 {
		goto g7
	}
	gE = c6
	gF = 0
	gG = gc
	gH = aB
	goto ag
g3:
	ym = m.Env.PyObject_GetAttr(m, e, n0)
	a = m.M
	aB = ym
	goto g4
g5:
	yq = m.Env.PyObject_GetAttr(m, aB, n2)
	a = m.M
	y = yq
	goto g6
g7:
	n4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < n4 {
		goto cJ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = n5
	if n5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cJ:
	yr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ys = m.G11
	if yr != ys {
		goto cK
	}
	yt = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, y)
	a = m.M
	if yt == 0 {
		goto cK
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if n6 <= 1073741823 {
		goto g8
	}
	cc = y
aB:
	oa = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oa {
		l = cc
		goto y
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ob
	if ob != 0 {
		l = cc
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	l = cc
	goto y
cL:
	if 1073741823 < gd {
		cc = dX
		goto aB
	}
	n9 = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n9
	if n9 != 0 {
		cc = dX
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cc = dX
	goto aB
cK:
	n8 = m.Env.PySequence_List(m, y)
	a = m.M
	if n8 == 0 {
		qo = y
		qp = gc
		goto bf
	}
	yu = *(*int32)(unsafe.Add(a, uint32(y)))
	gd = yu
	dX = n8
	goto cL
g8:
	n7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = n7
	gd = n7
	dX = y
	goto cL
gR:
	yy = m.Env.PyObject_GetAttr(m, e, oc)
	a = m.M
	aC = yy
	goto gS
gT:
	yC = m.Env.PyObject_GetAttr(m, aC, of)
	a = m.M
	aa = yC
	goto gU
gV:
	oh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oh {
		goto cM
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oi
	if oi != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cM:
	if c == 0 {
		goto aC
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		goto aC
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ok
	if ok != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	ol = m.G5
	if aa == ol {
		q = ol
		goto aD
	}
	yD = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[183])))
	yE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	on = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if on == 0 {
		goto g9
	}
	yF = m.T0[on].(func(*base.Module, int32, int32) int32)(m, u, om)
	a = m.M
	bL = yF
ha:
	oo = 450
	if bL == 0 {
		qh = oo
		goto bh
	}
	op = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[154])))
	ge = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[168])))
	yI = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, yH, ge, yI)
	a = m.M
	if c7 == 0 {
		goto hb
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oq {
		aE = c7
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = oq + 1
	aE = c7
cN:
	yM = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[202])))
	yN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(yN)+72))
	if ou == 0 {
		goto hc
	}
	yO = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, aE, ot)
	a = m.M
	gf = yO
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf != 0 {
		goto he
	}
	qf = 0
	qg = aE
	goto bi
aD:
	o0 = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[154])))
	gm = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[203])))
	y1 = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, y0, gm, y1)
	a = m.M
	if da == 0 {
		goto hf
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < o1 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = o1 + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	a5 = da
hh:
	y5 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[167])))
	y6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y6)+72))
	if o5 == 0 {
		goto hi
	}
	y7 = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, e, o4)
	a = m.M
	aG = y7
hj:
	o6 = 454
	if aG == 0 {
		gz = o6
		gA = q
		goto aj
	}
	y9 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[186])))
	za = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(za)+72))
	if o8 == 0 {
		goto hk
	}
	zb = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, aG, o7)
	a = m.M
	K = zb
hl:
	if K != 0 {
		goto hm
	}
	gp = 0
	rc = gp
	rd = aG
	re = gp
	rf = o6
	rg = gp
	rh = q
	ri = l
	rj = aD
	goto a9
g9:
	yG = m.Env.PyObject_GetAttr(m, u, om)
	a = m.M
	bL = yG
	goto ha
hb:
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or == 0 {
		goto hn
	}
	yJ = m.G20
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_GivenExceptionMatches(m, or, yK)
	a = m.M
	if yL == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hn:
	os = Fn4647(m, ge)
	a = m.M
	if os == 0 {
		goto ak
	}
	aE = os
	goto cN
hc:
	yP = m.Env.PyObject_GetAttr(m, aE, ot)
	a = m.M
	gf = yP
	goto hd
he:
	ov = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ov {
		goto cO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ow
	if ow != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cO:
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ox = m.Env.PyObject_IsInstance(m, bL, yQ)
	a = m.M
	if ox == -1 {
		goto ak
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oy {
		goto cP
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oz
	if oz != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cP:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oA = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < oA {
		goto cQ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oB
	if oB != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cQ:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oC
	if ox != oC {
		q = aa
		goto aD
	}
	oD = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[154])))
	gh = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[204])))
	yS = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, yR, gh, yS)
	a = m.M
	if c8 == 0 {
		goto ho
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oE {
		aF = c8
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oE + 1
	aF = c8
cR:
	yW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	yX = m.G32
	if yW == yX {
		goto hp
	}
	oL = -2147483648
	bM = 0
	oM = dr
	cd = aF
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	yY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	if c9 == 0 {
		oW = bM
		oX = cd
		goto hr
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oN {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = oN + 1
hs:
	yZ = m.Env.PyObject_Vectorcall(m, cd, oM, oL, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yZ
	if bM == 0 {
		goto aE
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oO {
		goto aE
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oP
	if oP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aE:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oQ {
		goto cS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oR
	if oR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oS {
		goto cT
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oT
	if oT != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cT:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if oU != 0 {
		goto ht
	}
	oV = 0
	oW = oV
	oX = oV
hr:
	gl = 0
	bR = gl
	bS = oW
	bT = gl
	bU = gl
	bV = 451
	bW = oX
	bX = k
	bY = aa
	bZ = l
	goto e
ho:
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == 0 {
		goto hu
	}
	yT = m.G20
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = m.Env.PyErr_GivenExceptionMatches(m, oF, yU)
	a = m.M
	if yV == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hu:
	oG = Fn4647(m, gh)
	a = m.M
	if oG == 0 {
		goto bj
	}
	aF = oG
	goto cR
hp:
	gi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oH {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oH + 1
hv:
	oI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oI {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oI + 1
hw:
	oJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oJ {
		goto cU
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oK
	if oK != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cU:
	oL = 1
	bM = gj
	oM = b + 16
	cd = gi
	goto hq
ht:
	oY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oY {
		goto cV
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oZ
	if oZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q = oU
	goto aD
hf:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto cW
	}
	y2 = m.G20
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.Env.PyErr_GivenExceptionMatches(m, o2, y3)
	a = m.M
	if y4 != 0 {
		goto hx
	}
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o3
	g = 452
	h = o3
	i = q
	j = l
	goto a
cW:
	gn = Fn4647(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	if gn != 0 {
		a5 = gn
		goto hh
	}
	gz = 452
	gA = q
	goto aj
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
hi:
	y8 = m.Env.PyObject_GetAttr(m, e, o4)
	a = m.M
	aG = y8
	goto hj
hk:
	zc = m.Env.PyObject_GetAttr(m, aG, o7)
	a = m.M
	K = zc
	goto hl
hm:
	o9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < o9 {
		goto cX
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pa
	if pa != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cX:
	zd = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[167])))
	ze = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if pc == 0 {
		goto hy
	}
	zf = m.T0[pc].(func(*base.Module, int32, int32) int32)(m, e, pb)
	a = m.M
	aH = zf
hz:
	pd = 458
	if aH != 0 {
		goto eb
	}
	pe = K
	pf = pd
	pg = q
	ph = l
	pi = aD
	goto bk
hy:
	zg = m.Env.PyObject_GetAttr(m, e, pb)
	a = m.M
	aH = zg
	goto hz
ec:
	zk = m.Env.PyObject_GetAttr(m, aH, pk)
	a = m.M
	aI = zk
	goto ed
ee:
	pm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pm {
		goto cY
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pn
	if pn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cY:
	zl = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[167])))
	zm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if pp == 0 {
		goto hA
	}
	zn = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, e, po)
	a = m.M
	aJ = zn
hB:
	pq = 459
	if aJ != 0 {
		goto hC
	}
	pr = 0
	gJ = aI
	gK = pr
	gL = K
	gM = pq
	gN = pr
	gO = q
	gP = l
	gQ = aD
	goto ae
hA:
	zo = m.Env.PyObject_GetAttr(m, e, po)
	a = m.M
	aJ = zo
	goto hB
hC:
	zp = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[179])))
	zq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(zq)+72))
	if pt == 0 {
		goto hD
	}
	zr = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, aJ, ps)
	a = m.M
	bN = zr
hE:
	if bN != 0 {
		goto hF
	}
	pu = 0
	a6 = aI
	a7 = aJ
	a8 = pu
	a9 = K
	ba = pq
	bb = pu
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
hD:
	zs = m.Env.PyObject_GetAttr(m, aJ, ps)
	a = m.M
	bN = zs
	goto hE
hF:
	pv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pv {
		goto cZ
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pw
	if pw != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cZ:
	zt = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zu = m.G32
	if zt == zu {
		goto hG
	}
	pB = a5
	bO = 0
	pC = dr
	pD = -2147483648
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	zv = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[206])))
	if bP != 0 {
		goto hI
	}
	pR = aI
	pS = bN
	pT = K
	pU = bO
hJ:
	bR = pR
	bS = 0
	bT = pS
	bU = pT
	bV = 452
	bW = pU
	bX = k
	bY = q
	bZ = l
	goto e
hG:
	dY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	px = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < px {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = px + 1
hK:
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = py + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	pz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pz {
		goto c0
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pA
	if pA != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c0:
	pB = dY
	bO = gr
	pC = b + 16
	pD = 1
	goto hH
hM:
	if k == 0 {
		goto aF
	}
	pV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pV {
		goto aF
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pW
	if pW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pX
	zx = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[207])))
	zy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if pZ == pX {
		goto hN
	}
	zz = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, f, pY)
	a = m.M
	ac = zz
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac != 0 {
		goto hP
	}
	gt = 0
	p6 = gt
	p7 = gt
	p8 = gt
hQ:
	p9 = 0
	bR = p6
	bS = p9
	bT = p7
	bU = p9
	bV = 462
	bW = p8
	bX = ab
	bY = q
	bZ = l
	goto e
hI:
	pE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pE {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pE + 1
hR:
	zw = m.Env.PyObject_Vectorcall(m, pB, pC, pD, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zw
	if bO == 0 {
		goto aG
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pF {
		goto aG
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pG
	if pG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aG:
	pH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pH {
		goto c1
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pI
	if pI != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c1:
	pJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pJ {
		goto c2
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pK
	if pK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
c2:
	pL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pL {
		goto c3
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pM
	if pM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c3:
	pN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pN {
		goto c4
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pO
	if pO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pP = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pP {
		goto c5
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pQ
	if pQ != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
c5:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		goto hM
	}
	pR = db
	pS = db
	pT = db
	pU = db
	goto hJ
hN:
	zA = m.Env.PyObject_GetAttr(m, f, pY)
	a = m.M
	ac = zA
	goto hO
j:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qc = *(*int32)(unsafe.Add(a, uint32(gu)))
	if qc <= 1073741823 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ab
	c = q
	d = l
	eV = e
	eW = u
	eX = n
	goto a1
hT:
	qa = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qa {
		goto j
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qb
	if qb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto j
hP:
	zB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zC = m.G11
	if zB != zC {
		goto hU
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if p0 <= dZ {
		goto c6
	}
	if dZ <= p0>>1 {
		goto c6
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p1 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = p1 + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dZ + 1
	zD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(zD+dZ<<2))) = ab
	goto j
c7:
	p5 = 0
	p6 = p4
	p7 = p5
	p8 = p5
	goto hQ
hU:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	p3 = 0
	d0 = m.Env.PyObject_VectorcallMethod(m, zG, b+16, int32(-2147483646), p3)
	a = m.M
	if d0 != 0 {
		goto hT
	}
	p4 = p3
	goto c7
c6:
	p2 = 0
	zE = m.Env.PyList_Append(m, ac, ab)
	a = m.M
	if zE < p2 {
		p4 = p2
		goto c7
	}
	goto j
hS:
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = qd
	if qd != 0 {
		ce = ab
		cf = q
		cg = l
		goto g
	}
	gv = gu
	gw = ab
	gx = q
	gy = l
	goto al
d9:
	zI = m.G27
	if gI != zI {
		goto hW
	}
	zJ = m.G27
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+44))
	zL = m.T0[zK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	d7 = zL
c8:
	if d7 != 0 {
		aK = d7
		goto ad
	}
	gJ = ad
	gK = 0
	gL = b2
	gM = 426
	gN = F
	gO = c
	gP = d
	gQ = p
	goto ae
hW:
	zM = m.G25
	if gI == zM {
		zN = m.G25
		zO = *(*int32)(unsafe.Add(a, uint32(zN)+44))
		zP = m.T0[zO].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		d7 = zP
		goto c8
	}
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[185])))
	zS = m.Env.PyObject_Format(m, n, zR)
	a = m.M
	d7 = zS
	goto c8
d8:
	qL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qL {
		goto c9
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qM
	if qM != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c9:
	qN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qN {
		goto da
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qO
	if qO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
da:
	zY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	zZ = m.G32
	if zY == zZ {
		goto hX
	}
	de = 0
	d8 = -2147483647
	bQ = F
	d9 = iq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z0
	ch = Fn4636(m, bQ, d9, d8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	Fn4597(m, de)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qT {
		goto db
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = qU
	if qU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
db:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qW {
		goto dc
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qX
	if qX != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dc:
	if ch == 0 {
		q1 = qV
		q2 = fb
		q3 = p
		goto bb
	}
	ea = 0
	Fn4674(m, ch, ea, ea, ea)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qY {
		goto dd
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qZ
	if qZ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dd:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	eb = ea
	ec = fb
	ed = q0
	ee = c
	ef = d
	eg = p
	goto m
hX:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < qP {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = qP + 1
hY:
	qQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < qQ {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = qQ + 1
hZ:
	gS = 2
	gT = b + 8
	qR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qR {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qS
	if qS != 0 {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	de = dd
	d8 = gS
	bQ = dc
	d9 = gT
	goto aH
dm:
	z1 = *(*int32)(unsafe.Add(a, uint32(al)))
	rO = aL
	rP = 0
	rQ = aM
	gZ = z1
	g0 = al
	rR = aN
	rS = aO
	rT = aP
	rU = aQ
	rV = aR
	rW = aS
	rX = aT
	rY = aU
	rZ = aV
	goto aL
}
func Fn12352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cD, b, aC, aD, ae, af, aE, ag, aF, ah, aG, cE, cF, aH, L int32
	var aI, N, cG, ai, cH, O, aJ, aj, ak, aK, al, aL, P, aM, B, cI int32
	var aN, aO, cJ, cK, cL, c, h, aP, aQ, aR, cM, cN, v, am, aS, aT int32
	var aU, cO, cP, cQ, cR, cS, cT, cU, cV, aV, aW, cW, w, x, cX, cY int32
	var an, ao, aX, aY, aZ, a0, y, a1, C, a2, f, a3, a4, a5, a6, a7 int32
	var a8, a9, cZ, l, c0, ap, t, c1, ba, aq, bb, ar, bc, c2, Q, d int32
	var e, bd, be, c3, c4, D, bf, bg, bh, c5, bi, c6, c7, as, c8, c9 int32
	var bj, da, bk, db, dc, dd, de, z, bl, bm, bn, R, bo, bp, bq, br int32
	var E, bs, bt, F, df, u, n, dg, bu, dh, di, dj, dk, dl, at, bv int32
	var bw, au, dm, bx, av, by, dn, do, aw, dp, S, bz, T, bA, bB, bC int32
	var U, bD, bE, bF, bG, bH, bI, dq, ax, bJ, dr, ds, o, bK, dt, ay int32
	var du, G, bL, bM, V, bN, bO, bP, bQ, az, bR, bS, bT, bU, bV, bW int32
	var dv, dw, dx, bX, bY, bZ, b0, i, dy, dz, aA, aB, b1, b2, b3, b4 int32
	var A, H, b5, b6, I, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var j, k, ci, p, q, r, cj, ck, cl, cm, g, s, W, cn, co, X int32
	var cp, cq, Y, cr, cs, ct, Z, dA, dB, dC, aa, cu, cv, ab, cw, cx int32
	var ac, cy, cz, cA, J, K int32
	var dD, dE, dF, dG, cB, cC int64
	var dH float64
	_, _, _ = cI, cL, dC
	ad = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ad {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto k
	}
	if ae == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 96109
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29034
	cI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aN = B + 7696
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto Z
	}
	aO = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, B+105968, b)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cA = m.G1
	Fn12266(m, cA+96096, 60, cA+2383)
	a = m.M
	J = b
	K = 0
g:
	m.G0 = J + 96
	return K
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 96109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29034
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, Z+105968, b+32)
	a = m.M
	goto k
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G27
	cN = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[210])))
	if aR != cM {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am&1 == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		x = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	x = v
E:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G32
	if cX == cY {
		goto ae
	}
	y = 0
	a1 = b + 84
	C = c
	a2 = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	f = Fn12278(m, C, a1, a2)
	a = m.M
	if y == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if f != 0 {
		goto ag
	}
	a9 = m.G1
	Fn12266(m, a9+96096, 61, a9+2383)
	a = m.M
ah:
	g = b
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if W == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if X == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if Y == 0 {
		J = g
		K = s
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		J = g
		K = s
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		J = g
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	J = g
	K = s
	goto g
z:
	switch l2 + -2 {
	case 0:
		aj = ad
		goto H
	case 1:
		goto ai
	default:
		goto W
	}
A:
	cE = m.G1
	cF = Fn12344(m, l3, l1+l2<<2, b+80, b+64, l2, ae, cE+96109)
	a = m.M
	if cF < 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH != 0 {
		N = aH
		goto aj
	}
	L = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = L
aj:
	if 1 < uint32(l2) {
		c = N
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cG == 0 {
		ct = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		c = N
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+64+ai<<2)))
	if cH == 0 {
		ct = ai
		goto D
	}
	c = N
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto B
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	goto C
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if aj != 0 {
		c = aj
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	c = P
	goto b
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	aj = O
	goto H
X:
	aN = B + 8377
	goto Y
Z:
	aO = 2
	goto aa
c:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if p == 0 {
		g = q
		s = r
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		g = q
		s = r
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		g = q
		s = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	s = r
	goto h
a:
	ci = m.G1
	Fn12266(m, ci+96096, k, ci+2383)
	a = m.M
	p = j
	q = b
	r = 0
	goto c
J:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	j = cf
	k = cg
	goto a
q:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G32
	if dy == dz {
		goto as
	}
	A = 0
	H = i
	b5 = b + 80 | 4
	b6 = -2147483645
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	I = Fn12278(m, H, b5, b6)
	a = m.M
	if A == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	cb = 68
	if I == 0 {
		j = o
		k = cb
		goto a
	}
	Fn12353(m, I, 0)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		j = o
		k = cb
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	ce = 68
	if cd != 0 {
		j = o
		k = ce
		goto a
	}
	cf = o
	cg = ce
	ch = I
	goto J
au:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto L
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	b0 = m.G1
	Fn12266(m, b0+96096, 61, b0+2383)
	a = m.M
	goto ah
d:
	if w == 0 {
		goto au
	}
	x = w
	goto E
av:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT != 0 {
		goto aw
	}
	aW = aV
ax:
	cW = m.Env.PyLong_FromLong(m, aW+1)
	a = m.M
	w = cW
	goto d
ac:
	cT = m.G25
	if aR != cT {
		goto ay
	}
	dH = *(*float64)(unsafe.Add(a, uint32(h)+8))
	cU = m.Env.PyFloat_FromDouble(m, base.F64_add(dH, float64(1)))
	a = m.M
	w = cU
	goto d
ad:
	aT = am & 2
	aU = int32(uint32(am) >> 3)
	if aU == 1 {
		goto av
	}
	if aU != 2 {
		goto az
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cB = dF<<30 | dG
	if aT != 0 {
		goto aA
	}
	cC = cB
aB:
	cO = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	w = cO
	goto d
az:
	cP = m.G27
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, h, v)
	a = m.M
	w = cS
	goto d
aA:
	cC = 0 - cB
	goto aB
ay:
	cV = m.Env.PyNumber_Add(m, h, v)
	a = m.M
	w = cV
	goto d
aw:
	aW = 0 - aV
	goto ax
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
aC:
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + 1
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	y = ao
	a1 = b + 80
	C = an
	a2 = 3
	goto af
ag:
	cZ = m.G5
	if f == cZ {
		goto e
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ap = c0
aE:
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	if t == 0 {
		goto aF
	}
	c1 = m.G5
	if t != c1 {
		goto aG
	}
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ba != 0 {
		ap = ba
		goto aE
	}
	aq = 0
	Q = aq
	d = aq
	e = aq
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
aI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	D = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if D == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	bi = b + 84
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[213])))
	c7 = m.G27
	as = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c6 != as {
		goto aJ
	}
	bj = 24
aK:
	da = m.G27
	bk = *(*int32)(unsafe.Add(a, uint32(da+bj)))
	if bk == 0 {
		goto P
	}
	db = m.G27
	dc = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, db, bi, -2147483646, 0)
	a = m.M
	z = dc
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto Q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if z == 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	if R == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	E = 0
	if d == E {
		p = E
		q = b
		r = z
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		p = E
		q = b
		r = z
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		p = E
		q = b
		r = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = E
	q = b
	r = z
	goto c
aM:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bW, dw)
	a = m.M
	if dx != 0 {
		goto aN
	}
	j = o
	k = 68
	goto a
i:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Q
	if V == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	az = 0
	bR = 64
	if d == az {
		j = az
		k = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		j = az
		k = bR
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	bU = 0
	bV = 64
	if bT != 0 {
		j = bU
		k = bV
		goto a
	}
	cf = bU
	cg = bV
	ch = d
	goto J
e:
	dq = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[214])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bJ {
		o = ax
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + 1
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[214])))
	o = ds
aO:
	bK = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[215])))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[216])))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ay, du)
	a = m.M
	if G == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		i = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	i = G
	goto q
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bb + 1
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aQ:
	c2 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	Q = t
	d = c2
	e = ar
	goto aH
O:
	F = *(*int32)(unsafe.Add(a, uint32(l)+88))
	df = m.G34
	if F == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int32)(unsafe.Add(a, uint32(df)))
	if u != n {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	T = F
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	if U == 0 {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if d == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
P:
	dd = m.G27
	de = m.Env.PyObject_VectorcallDict(m, dd, bi, int32(-2147483646), int32(0))
	a = m.M
	z = de
	goto aL
aJ:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+85)))
	if c8&8 == 0 {
		goto P
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	bj = c9
	goto aK
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if bu&67108864 == 0 {
		goto aT
	}
	dh = Fn12286(m, u, n)
	a = m.M
	aw = dh
S:
	if aw == 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)+88))
	S = dp
T:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = bz
	if S == bz {
		goto w
	}
	T = S
	goto aS
aT:
	di = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	if -1 < dj {
		goto j
	}
	if -1 < bu {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if dk&1073741824 == 0 {
		goto j
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dl&64 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aU
	}
	bv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bv < 1 {
		goto i
	}
	bw = bv
	au = at + 16
aV:
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if dm == n {
		S = F
		goto T
	}
	bx = bw + -1
	if bx == 0 {
		goto i
	}
	bw = bx
	au = au + 4
	goto aV
j:
	do = m.Env.PyErr_GivenExceptionMatches(m, u, n)
	a = m.M
	aw = do
	goto S
aU:
	av = u
aW:
	if av == 0 {
		goto aX
	}
	by = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if by != n {
		av = by
		goto aW
	}
	S = F
	goto T
aX:
	dn = m.G23
	aw = base.B2i32(n == dn)
	goto S
R:
	bX = Fn12288(m, ay)
	a = m.M
	if bX != 0 {
		i = bX
		goto q
	}
	j = o
	k = 68
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
as:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	A = aB
	H = aA
	b5 = b + 80
	b6 = 4
	goto at
}
