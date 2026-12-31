//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn1118(m *base.Module, l0 int32) int32 {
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
	c = Fn772(m, b2, gy, gx)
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
	Fn780(m, rJ+8042, aZ, rJ+2244)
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
	t = Fn948(m, d, db, db)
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
	x = Fn772(m, b7, ha, g9)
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
	bv = Fn948(m, s, cR, cR)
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
	B = Fn948(m, c, -1, 1)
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
	em = Fn783(m, el)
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
	gR = Fn963(m, sk)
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
	et = Fn783(m, es)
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
	sH = Fn1035(m)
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
	hA = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hz + hA
	sI = m.G34
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, hz+55781, b+256)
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
	sC = m.Env.PyErr_Format(m, sB, sz+107006, b+224)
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
	hn = 29282
em:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm + hn
	sD = m.G34
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hm+55781, b+240)
	a = m.M
	cc = ew
	goto m
el:
	hn = 107542
	goto em
ef:
	sL = m.T0[eA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	sM = Fn1038(m, sL, 2)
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
	hA = 107542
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
	h7 = Fn783(m, eD)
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
	Fn780(m, iA+8042, a7, iA+2244)
	a = m.M
	Fn941(m, a5, b+280, b+276, b+284)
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
	a9 = Fn948(m, h, bG, bG)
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
	iH = Fn783(m, eP)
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
	k = Fn772(m, cj, iY, iX)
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
	bp = Fn948(m, q, dA, dA)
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
	ao = Fn772(m, cE, mq, mr)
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
	xs = Fn1035(m)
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
	xn = Fn1035(m)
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
	v = Fn948(m, h, bl, bl)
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
	am = Fn772(m, ct, jW, jX)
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
	iS = Fn783(m, eQ)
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
	tI = m.Env.PyErr_Format(m, tH, tF+107006, b+128)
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
	jb = 29282
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja + jb
	tL = m.G34
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ja+55781, b+144)
	a = m.M
	tO = m.G5
	bq = k
	br = eU
	bs = ba
	bt = 0
	bu = tO
	goto i
fp:
	jb = 107542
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
	tS = Fn1038(m, tR, 2)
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
	jF = Fn963(m, uf)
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
	l = Fn772(m, cv, kq, kp)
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
	jN = Fn783(m, eZ)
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
	kk = Fn783(m, e2)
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
	vU = Fn1035(m)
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
	lS = 29282
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lR + lS
	vV = m.G34
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lR+55781, b+208)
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
	u4 = m.Env.PyErr_Format(m, u3, u1+107006, b+176)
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
	kD = 29282
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kC + kD
	u7 = m.G34
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_Format(m, u8, kC+55781, b+192)
	a = m.M
	va = m.G5
	bQ = e6
	bR = bn
	bS = l
	bT = va
	goto k
f9:
	kD = 107542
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
	ve = Fn1038(m, vd, 2)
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
	an = Fn772(m, cB, lg, lf)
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
	k6 = Fn783(m, fc)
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
	lS = 107542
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
	wV = m.Env.PyErr_Format(m, wU, wS+10760, b+64)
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
	A = Fn772(m, cG, mS, mR)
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
	mh = Fn783(m, fj)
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
	mM = Fn783(m, fm)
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
	wI = m.Env.PyErr_Format(m, wH, wF+107006, b+80)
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
	m7 = 29282
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6 + m7
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, m6+55781, b+96)
	a = m.M
	dH = fq
	goto H
gN:
	m7 = 107542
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
	wO = Fn1038(m, wN, 2)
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
	nI = Fn783(m, fw)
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
	bP = Fn772(m, cN, nT, nS)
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
	xm = Fn1026(m, aa, bP)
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
	ox = 29282
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ow + ox
	xo = m.G34
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, ow+55781, b+112)
	a = m.M
	cO = bd
	cP = cH
	cQ = fB
	goto q
g3:
	ox = 107542
	goto g4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oH
	oK = m.G1
	if bb != 0 {
		goto g5
	}
	oL = 29282
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oK + oL
	xt = m.G34
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_Format(m, xu, oK+55781, b+160)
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
	oL = 107542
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
	w = Fn948(m, g, b0, b0)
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
	y2 = m.Env.PyErr_Format(m, y1, yZ+71878, b)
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
	C = Fn772(m, cT, pw, pv)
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
	fS = Fn783(m, fR)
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
	xZ = Fn1035(m)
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
	pW = 29282
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pV + pW
	x0 = m.G34
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_Format(m, x1, pV+55781, b+48)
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
	xU = m.Env.PyErr_Format(m, xT, xR+107006, b+16)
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
	pJ = 29282
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI + pJ
	xV = m.G34
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, pI+55781, b+32)
	a = m.M
	aq = fU
	ar = bg
	goto c
hL:
	pJ = 107542
	goto hM
hF:
	pX = 0
	x3 = m.T0[fY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	x4 = Fn1038(m, x3, 2)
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
	pW = 107542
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
	qf = Fn783(m, f2)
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
	yo = Fn772(m, cZ, qq, qp)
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
	q6 = Fn963(m, yM)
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
	gb = Fn783(m, ga)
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
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	so = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[23])))
	eq = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[24])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[25])))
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
	Fn4659(m, rN+11058, bh, rN+1823)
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
	er = Fn4666(m, eq)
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
	S = Fn4954(m, hr, sF)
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
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[23])))
	eB = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[26])))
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
	an = Fn4655(m, hO, hN, hM, hP)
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
	sO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[23])))
	eG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[27])))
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
	T = Fn4655(m, sV, do, dn, h4)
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
	eC = Fn4666(m, eB)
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
	h9 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[28])))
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
	eH = Fn4666(m, eG)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ic + 21364
	s1 = m.G4
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, ic+107182, b)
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
	tb = Fn4957(m, bm, io, b+52, b+56, b+60, ip)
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
	tc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[23])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[29])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[30])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[31])))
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
	zT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[34])))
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
	qK = Fn4980(m, b+16, 5, zW+zX+76, qF<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qF)>>(uint(qI)%32))&qJ|(qE<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qE)>>(uint(qI)%32))&qJ))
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
	pk = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[35])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[36])))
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
	xY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[23])))
	f8 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[37])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[38])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[39])))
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
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[40])))
	if xi == 0 {
		goto bo
	}
	xj = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[41])))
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
	Fn4693(m, xs, fX, fX, fX)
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
	v6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[23])))
	fy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[42])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[41])))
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
	X = Fn4655(m, wh, dL, dM, lD)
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
	wm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[23])))
	fG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[43])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[41])))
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
	Z = Fn4655(m, bD, dP, dO, l9)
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
	wC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[23])))
	fM = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[44])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[45])))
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
	Fn4693(m, v5, dJ, dJ, dJ)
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
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[46])))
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
	Fn4693(m, v3, cL, b7, b7)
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
	ki = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[47])))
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
	Fn4693(m, vg, dC, dC, dC)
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
	jt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[36])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[36])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[36])))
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
	je = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[48])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[49])))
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
	jn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[50])))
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
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[50])))
	p = Fn4958(m, l1, ua, bt)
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
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[51])))
	F = Fn4654(m, uc)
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
	iz = Fn4666(m, eZ)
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
	iC = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[52])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[53])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[49])))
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
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[54])))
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
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[40])))
	if uv == 0 {
		goto br
	}
	uw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[36])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[55])))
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
	uI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[23])))
	fd = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[56])))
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
	jL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[57])))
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
	jK = Fn4666(m, fd)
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
	bw = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[58])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[40])))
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
	kd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[47])))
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
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[54])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	u9 = m.G33
	if u8 == u9 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
		lj = cH
		goto bG
	}
	fg = Fn4979(m, cH, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg != 0 {
		lj = fg
		goto bG
	}
	goto bF
bI:
	vh = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[47])))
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
	kp = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[59])))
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
	vp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[23])))
	fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[37])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[60])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[61])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[47])))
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
	kw = Fn4666(m, fi)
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
	vN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[23])))
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[62])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[47])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[63])))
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
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[64])))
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
	kY = Fn4666(m, fm)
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
	lw = Fn4666(m, fy)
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
	lU = Fn4666(m, fG)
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
	fN = Fn4666(m, fM)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[65])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[36])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[48])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[41])))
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
	xx = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[50])))
	xy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[66])))
	C = Fn4958(m, bG, xx, xy)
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
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[51])))
	nf = Fn4654(m, xA)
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
	xN = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	xP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cZ = Fn4980(m, b+16, 3, xP+99, ni<<25>>31+int32(uint32(ni)>>2)&7)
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
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[54])))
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
	c1 = Fn4655(m, xT, dV, dU, np)
	a = m.M
	Fn4616(m, c0)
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
	Fn4693(m, c1, cb, cb, cb)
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
	f9 = Fn4666(m, f8)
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
	oc = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[36])))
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
	of = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[69])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[36])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[70])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[36])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[70])))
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
	om = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[52])))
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
	yH = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[23])))
	ge = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[37])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[71])))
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
	y0 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[23])))
	gm = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[72])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[36])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[55])))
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
	os = Fn4666(m, ge)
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
	yR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[23])))
	gh = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[73])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[74])))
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
	oG = Fn4666(m, gh)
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
	gn = Fn4666(m, gm)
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
	pb = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[36])))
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
	po = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[36])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[48])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[75])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[76])))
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
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[64])))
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
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[54])))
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
	ch = Fn4655(m, bQ, d9, d8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	Fn4616(m, de)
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
	Fn4693(m, ch, ea, ea, ea)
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
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, ad, b2, z, ae, P, af, Q, ag, b3, b4, R, ah, S, ai int32
	var A, b5, b6, b7, b8, b9, aj, T, U, ak, ca, al, am, V, p, q int32
	var cb, cc, cd, ce, an, cf, ao, ap, d, cg, aq, ch, ci, ar, as, at int32
	var cj, W, ck, t, au, av, cl, cm, cn, aw, k, co, ax, cp, ay, cq int32
	var cr, h, az, aA, cs, aB, ct, aC, cu, cv, aD, cw, cx, cy, cz, aE int32
	var aF, j, aG, aH, aI, aJ, cA, cB, c, aK, X, aL, aM, aN, cC, cD int32
	var cE, cF, aO, aP, aQ, aR, cG, cH, l, aS, aT, aU, B, aV, cI, aW int32
	var aX, n, cJ, cK, aY, aZ, a0, a1, a2, cL, Y, cM, u, a3, a4, cN int32
	var cO, cP, a5, o, a6, cQ, v, cR, cS, cT, cU, cV, g, a7, a8, a9 int32
	var ba, cW, cX, bb, bc, w, bd, be, bf, bg, bh, Z, bi, aa, bj, i int32
	var cY, bk, cZ, bl, c0, c1, bm, C, bn, c2, bo, c3, bp, c4, c5, c6 int32
	var c7, bq, c8, br, c9, bs, da, db, dc, dd, bt, de, bu, df, bv, dg int32
	var dh, di, dj, bw, dk, bx, dl, by, dm, dn, do, dp, bz, dq, bA, dr int32
	var bB, ds, dt, du, dv, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var ab, D, E, F, bN, bO, G, H, I, e, f, bP, r, s, bQ, bR int32
	var J, bS, bT, K, bU, bV, x, L, dw, dx, dy, N, bW, bX, O, bY int32
	var bZ, b0, y int32
	var dz, ac int64
	_, _, _ = b7, cJ, dy
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	dz = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto p
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29282
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+106922, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	b0 = m.G1
	Fn7830(m, b0+83102, 171, b0+2662)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 29282
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, L+106922, b+32)
	a = m.M
	goto d
K:
	x = p + 2
	goto b
L:
	x = p + 3
	goto b
g:
	cf = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[79])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aq == 0 {
		goto M
	}
	ch = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, ap)
	a = m.M
	ar = ch
N:
	as = 0
	if as <= ar {
		goto O
	}
	e = 172
	f = 0
a:
	bP = m.G1
	Fn7830(m, bP+83102, e, bP+2662)
	a = m.M
	r = f
	s = as
r:
	if r == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		y = s
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		y = s
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		y = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = s
	goto f
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if ca == 0 {
		x = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Q
	}
	V = al
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 72 + V<<2
R:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb == 0 {
		x = p
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cc != 0 {
		goto S
	}
	x = p + 1
	goto b
H:
	b8 = m.G1
	b9 = Fn7962(m, l3, ae, b+56, b+72, l2, z, b8+87399)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto s
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	b3 = m.G1
	b4 = Fn7962(m, l3, ae, b+56, b+72, l2, z, b3+87399)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
S:
	cd = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cd == 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ce == 0 {
		goto L
	}
	an = p + 4
	if an != 2 {
		p = an
		q = q + 16
		goto R
	}
	goto g
M:
	ci = m.Env.PyObject_SetAttr(m, d, ao, ap)
	a = m.M
	ar = ci
	goto N
O:
	at = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[80])))
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, W, ck)
	a = m.M
	if t == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		k = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
	k = t
t:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[82])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto Y
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	h = cq
Z:
	if h != 0 {
		goto aa
	}
	D = k
	E = 173
	F = 0
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		e = E
		f = F
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		e = E
		f = F
		goto a
	}
	G = D
	H = E
	I = F
l:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = H
	f = I
	goto a
h:
	e = 173
	f = 0
	goto a
X:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	cl = m.G20
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, av, cm)
	a = m.M
	if cn == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn7833(m, W)
	a = m.M
	if aw == 0 {
		goto h
	}
	k = aw
	goto t
Y:
	cr = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	h = cr
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[83])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if aC == 0 {
		goto ad
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+14230)
	a = m.M
	if cv != 0 {
		goto m
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, h, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto m
	}
	cx = m.G1
	cy = m.G24
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+53211)
	a = m.M
m:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	bM = 173
	ab = 0
	if bL == ab {
		G = h
		H = bM
		I = ab
		goto l
	}
	e = bM
	f = ab
	goto a
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aI + 1
ae:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = m.Env.PyObject_VectorcallMethod(m, cB, b+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	X = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		aM = X
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if c == 0 {
		goto h
	}
	cC = m.G26
	if c == cC {
		goto x
	}
	cD = m.G14
	if c == cD {
		goto x
	}
	cE = m.G5
	if c != cE {
		goto ag
	}
x:
	cF = m.G26
	aP = base.B2i32(c == cF)
ah:
	if aP == 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
aj:
	aR = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if l != 0 {
		goto ak
	}
	e = 176
	f = c
	goto a
ad:
	aE = 0
	aF = m.Env.PyObject_Call(m, h, aB, aE)
	a = m.M
	if aF == aE {
		goto m
	}
	j = aF
	goto v
ag:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto ah
	}
	e = 178
	f = c
	goto a
al:
	if Z <= 1073741823 {
		goto am
	}
	e = 175
	f = c
	goto a
c:
	cY = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bl == 0 {
		goto an
	}
	c0 = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, d, bk, i)
	a = m.M
	bm = c0
ao:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm < 0 {
		goto ap
	}
	if 1073741823 < C {
		goto z
	}
	bn = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	c2 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[88])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bp == 0 {
		goto aq
	}
	c4 = m.G5
	c5 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, bo, c4)
	a = m.M
	bq = c5
ar:
	if 0 <= bq {
		goto as
	}
	e = 181
	f = c
	goto a
A:
	if 1073741823 < aa {
		goto B
	}
	bj = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	i = bi
	goto c
at:
	bh = m.Env.PyFrozenSet_New(m, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh == 0 {
		goto al
	}
	bi = bh
	aa = Z
	goto A
o:
	bd = 176
	be = m.G1
	Fn7830(m, be+36993, bd, be+2662)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	D = l
	E = bd
	F = c
	goto ab
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
au:
	cQ = m.G2
	v = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	g = Fn7975(m, cR, cQ+4486, cS, o, cT, cU, cV)
	a = m.M
	if g == 0 {
		w = o
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G45
	if cW != cX {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		i = g
		goto c
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	bi = g
	aa = bc
	goto A
ai:
	a2 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[80])))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cL, Y, cM)
	a = m.M
	if u == 0 {
		goto av
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		i = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a3 + 1
	i = u
	goto c
ak:
	aU = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[96])))
	if aV < 1 {
		goto aw
	}
	cI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cI == 28 {
		aW = m.G1
		aX = aV + -1
		*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96]))) = aX
		n = *(*int32)(unsafe.Add(a, uint32(aW+977364+aX<<2)+1876))
		*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
		ac = 0
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = ac
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ac
		*(*int64)(unsafe.Add(a, uint32(n))) = ac
		cJ = m.Env.PyObject_Init(m, n, B)
		a = m.M
		m.Env.PyObject_GC_Track(m, n)
		a = m.M
		o = n
		goto D
	}
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+152))
	aY = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if aY != 0 {
		o = aY
		goto D
	}
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		w = aZ
		goto o
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	w = a1
	goto o
av:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto G
	}
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a4, cO)
	a = m.M
	if cP != 0 {
		goto ax
	}
	e = 179
	f = c
	goto a
G:
	a5 = Fn7833(m, Y)
	a = m.M
	if a5 != 0 {
		i = a5
		goto c
	}
	e = 179
	f = c
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
an:
	c1 = m.Env.PyObject_SetAttr(m, d, bk, i)
	a = m.M
	bm = c1
	goto ao
ap:
	if C <= 1073741823 {
		goto ay
	}
	e = 174
	f = c
	goto a
aq:
	c6 = m.G5
	c7 = m.Env.PyObject_SetAttr(m, d, bo, c6)
	a = m.M
	bq = c7
	goto ar
as:
	c8 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[97])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bs == 0 {
		goto az
	}
	da = m.G5
	db = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, da)
	a = m.M
	bt = db
aA:
	if 0 <= bt {
		goto aB
	}
	e = 182
	f = c
	goto a
az:
	dc = m.G5
	dd = m.Env.PyObject_SetAttr(m, d, br, dc)
	a = m.M
	bt = dd
	goto aA
aB:
	de = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[98])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bv == 0 {
		goto aC
	}
	dg = m.G5
	dh = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, d, bu, dg)
	a = m.M
	bw = dh
aD:
	if 0 <= bw {
		goto aE
	}
	e = 183
	f = c
	goto a
aC:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, d, bu, di)
	a = m.M
	bw = dj
	goto aD
aE:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[99])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if by == 0 {
		goto aF
	}
	dm = m.G5
	dn = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, dm)
	a = m.M
	bz = dn
aG:
	if 0 <= bz {
		goto aH
	}
	e = 184
	f = c
	goto a
aF:
	do = m.G5
	dp = m.Env.PyObject_SetAttr(m, d, bx, do)
	a = m.M
	bz = dp
	goto aG
aH:
	dq = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[100])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bB == 0 {
		goto aI
	}
	ds = m.G5
	dt = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, d, bA, ds)
	a = m.M
	bC = dt
aJ:
	if 0 <= bC {
		goto aK
	}
	e = 185
	f = c
	goto a
aI:
	du = m.G5
	dv = m.Env.PyObject_SetAttr(m, d, bA, du)
	a = m.M
	bC = dv
	goto aJ
aK:
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = c
		s = bD
		goto r
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = c
	s = bF
	goto r
ay:
	bG = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	bH = 174
	if bG == 0 {
		G = i
		H = bH
		I = c
		goto l
	}
	e = bH
	f = c
	goto a
am:
	bI = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	bJ = 175
	if bI != 0 {
		e = bJ
		f = c
		goto a
	}
	G = g
	H = bJ
	I = c
	goto l
}
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var nk, b, nl, ep, nm, nn, no, eq, er, cC, cY, es, et, eu, ev, ew int32
	var ex, cZ, np, nq, nr, ns, c0, ey, c1, ez, nt, eA, c2, nu, eB, nv int32
	var eC, eD, eE, eF, eG, eH, eI, c3, Q, bX, eJ, eK, c4, nw, nx, bh int32
	var cD, aO, ny, nz, eL, eM, nA, eN, eO, c5, bY, nB, nC, c6, cE, c7 int32
	var c8, cF, cG, c9, da, cH, db, nD, nE, eP, eQ, cI, nF, cJ, eR, eS int32
	var nG, eT, eU, dc, cK, eV, nH, eW, eX, dd, de, eY, eZ, e0, e1, e2 int32
	var df, Y, Z, nI, nJ, nK, e3, nL, e4, nM, e5, nN, e6, nO, e7, nP int32
	var e8, nQ, e9, nR, fa, nS, fb, nT, fc, bZ, fd, fe, ff, fg, nU, nV int32
	var dg, nW, nX, nY, fh, fi, fj, fk, fl, fm, fn, nZ, n0, n1, n2, dh int32
	var n3, fo, n4, n5, n6, di, n7, n8, n9, oa, dj, ob, oc, fp, od, oe int32
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int32
	var ov, ow, ox, oy, oz, oA, oB, oC, dk, oD, oE, bi, fq, oF, oG, oH int32
	var fr, fs, dl, oI, oJ, bj, ft, oK, oL, oM, fu, fv, dm, oN, oO, bk int32
	var fw, oP, oQ, oR, fx, fy, dn, oS, oT, bl, fz, oU, oV, oW, fA, fB int32
	var do, oX, oY, bm, fC, oZ, o0, o1, fD, fE, dp, o2, o3, bn, fF, o4 int32
	var o5, o6, fG, fH, dq, o7, o8, bo, fI, o9, pa, pb, fJ, fK, dr, pc int32
	var pd, bp, fL, pe, pf, pg, fM, fN, ds, ph, pi, bq, fO, pj, pk, pl int32
	var fP, fQ, dt, pm, pn, br, fR, po, pp, pq, fS, fT, cL, pr, ps, pt int32
	var bs, du, pu, pv, dv, fU, bt, pw, px, py, fV, fW, fX, fY, fZ, dw int32
	var pz, pA, bu, f0, pB, pC, pD, f1, f2, dx, pE, pF, bv, f3, pG, pH int32
	var pI, f4, f5, dy, pJ, pK, bw, f6, pL, pM, pN, f7, f8, dz, pO, pP int32
	var bx, f9, pQ, pR, pS, ga, gb, dA, pT, pU, by, gc, pV, pW, pX, gd int32
	var ge, dB, pY, pZ, bz, gf, p0, p1, p2, gg, gh, dC, p3, p4, bA, gi int32
	var p5, p6, p7, gj, gk, dD, p8, p9, bB, gl, qa, qb, qc, gm, gn, dE int32
	var qd, qe, bC, gp, qf, qg, qh, gq, gr, dF, qi, qj, bD, gs, qk, ql int32
	var qm, gt, gu, qn, qo, af, qp, gv, qq, gw, qr, qs, bE, gx, gy, gz int32
	var gA, qt, qu, bF, gB, gC, gD, gE, qv, qw, qx, gF, gG, b0, gH, qy int32
	var qz, qA, qB, ag, qC, qD, dG, gI, gJ, gK, qE, qF, qG, gL, gM, dH int32
	var dI, qH, gN, qI, B, gO, b1, dJ, qJ, qK, qL, qM, ah, qN, qO, qP int32
	var qQ, gP, qR, qS, gQ, gR, gS, gT, cM, gU, b2, qT, qU, qV, qW, aa int32
	var qX, qY, dK, gV, qZ, q0, q1, gW, q2, q3, gX, gY, gZ, g0, cN, g1 int32
	var b3, q4, q5, q6, q7, ai, q8, q9, ra, rb, g2, rc, rd, g3, g4, g5 int32
	var g6, g7, re, rf, g8, rg, aP, g9, rh, ha, hb, ri, rj, rk, hc, hd int32
	var he, hf, rl, rm, aj, rn, hg, ro, hh, rp, rq, aQ, hi, hj, hk, D int32
	var hl, hm, hn, cO, u, ho, hp, C, dL, hq, hr, rr, l, hs, rs, rt int32
	var ht, hu, hv, I, cP, hw, b4, ru, rv, rw, rx, ab, ry, rz, rA, rB int32
	var rC, hx, rD, rE, hy, hz, hA, cQ, hB, b5, rF, rG, rH, rI, ak, rJ int32
	var rK, rL, rM, hC, rN, rO, hD, hE, hF, cR, hG, b6, rP, rQ, rR, rS int32
	var al, rT, rU, rV, rW, hH, rX, rY, hI, hJ, hK, cS, hL, b7, rZ, r0 int32
	var r1, r2, am, r3, r4, r5, r6, hM, r7, r8, hN, hO, hP, r9, sa, an int32
	var sb, hQ, hR, hS, sc, sd, se, hT, hU, hV, hW, hX, hY, hZ, h0, V int32
	var dM, b8, sf, sg, sh, si, aR, sj, h1, sk, sl, sm, h2, h3, dN, dO int32
	var sn, h4, so, W, h5, b9, dP, sp, sq, sr, ss, ao, st, su, sv, sw int32
	var h6, sx, sy, h7, h8, h9, ia, ib, sz, sA, ic, sB, aS, sC, id, ie int32
	var sD, sE, sF, ig, ih, ii, ij, dQ, dR, sG, ik, sH, k, il, ca, dS int32
	var sI, sJ, sK, sL, ap, sM, sN, sO, sP, im, sQ, sR, in, io, ip, iq int32
	var ir, cT, cb, sS, sT, sU, sV, aq, sW, sX, sY, sZ, is, s0, s1, it int32
	var iu, iv, iw, ix, dT, cc, s2, s3, s4, s5, ar, s6, s7, s8, s9, iy int32
	var ta, tb, iz, iA, iB, iC, iD, dU, cd, tc, td, te, tf, as, tg, th int32
	var ti, tj, iE, tk, tl, iF, iG, iH, iI, iJ, dV, ce, tm, tn, to, tp int32
	var at, tq, tr, ts, tt, iK, tu, tv, iL, iM, iN, iO, iP, tw, tx, iQ int32
	var ty, aT, tz, iR, iS, tA, tB, tC, iT, iU, iV, iW, tD, tE, au, tF int32
	var iX, tG, iY, tH, tI, bG, iZ, i0, i1, i2, tJ, tK, bH, i3, i4, i5 int32
	var i6, tL, tM, tN, i7, i8, tO, tP, av, tQ, i9, tR, ja, tS, tT, aU int32
	var jb, jc, dW, dX, tU, tV, aV, jd, bI, je, jf, jg, jh, ji, jj, jk int32
	var tW, tX, tY, jl, jm, tZ, t0, aw, t1, jn, t2, jo, t3, t4, bJ, jp int32
	var jq, jr, t5, t6, bK, js, jt, ju, jv, t7, t8, t9, jw, jx, bL, jy int32
	var jz, ua, ub, uc, jA, jB, bM, jC, jD, ud, ue, uf, jE, jF, dY, cf int32
	var ug, uh, ui, uj, aW, uk, jG, ul, um, un, jH, jI, bN, cg, uo, up int32
	var uq, ur, aX, us, jJ, ut, uu, uv, jK, jL, jM, uw, ux, F, E, jN int32
	var cU, G, jO, jP, U, dZ, jQ, uy, uz, J, uA, uB, jR, jS, ac, ch int32
	var jT, uC, uD, uE, uF, ad, uG, uH, uI, uJ, uK, jU, uL, uM, jV, jW int32
	var jX, uN, uO, ax, uP, jY, jZ, j0, j1, uQ, uR, uS, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, ci, uT, uU, uV, uW, aY, uX, kb, uY, uZ, u0 int32
	var kc, kd, cj, u1, u2, u3, u4, ay, u5, u6, d0, ke, kf, kg, u7, u8 int32
	var u9, kh, ki, d1, ck, va, vb, vc, vd, aZ, ve, kj, vf, vg, vh, kk int32
	var kl, d2, cl, vi, vj, vk, vl, a0, vm, km, vn, vo, vp, kn, ko, d3 int32
	var cm, vq, vr, vs, vt, a1, vu, kp, vv, vw, vx, kq, kr, d4, cn, vy int32
	var vz, vA, vB, a2, vC, ks, vD, vE, vF, kt, ku, v, kv, a3, vG, vH int32
	var vI, vJ, kw, vK, vL, vM, vN, kx, vO, vP, vQ, vR, d5, vS, vT, vU int32
	var vV, vW, vX, bO, ky, vY, vZ, v0, kz, kA, kB, v1, v2, az, v3, kC int32
	var v4, kD, v5, v6, a4, kE, kF, kG, v7, v8, v9, kH, kI, cV, kJ, wa int32
	var wb, wc, kK, kL, r, X, wd, we, aA, wf, kM, wg, kN, wh, wi, a5 int32
	var kO, kP, kQ, wj, wk, wl, kR, kS, kT, wm, wn, aB, wo, kU, wp, kV int32
	var wq, wr, a6, kW, kX, kY, ws, wt, wu, kZ, k0, k1, wv, ww, aC, wx int32
	var k2, wy, k3, wz, wA, a7, k4, k5, k6, wB, wC, wD, k7, k8, d6, wE int32
	var wF, aD, wG, k9, wH, la, wI, wJ, a8, lb, lc, ld, wK, wL, wM, le int32
	var lf, lg, wN, wO, aE, wP, lh, wQ, li, wR, wS, a9, lj, lk, ll, wT int32
	var wU, wV, lm, ln, d7, wW, wX, aF, wY, lo, wZ, lp, w0, w1, ba, lq int32
	var lr, ls, w2, w3, w4, lt, lu, lv, lw, w5, w6, w7, lx, ly, d8, d9 int32
	var w8, lz, w9, j, lA, co, lB, xa, xb, xc, xd, aG, xe, xf, xg, xh int32
	var lC, xi, xj, lD, lE, lF, lG, ea, lH, cp, xk, xl, xm, xn, aH, xo int32
	var xp, xq, xr, lI, xs, xt, lJ, lK, lL, lM, eb, lN, cq, xu, xv, xw int32
	var xx, aI, xy, xz, xA, xB, lO, xC, xD, lP, lQ, lR, lS, ec, lT, cr int32
	var xE, xF, xG, xH, aJ, xI, xJ, xK, xL, lU, xM, xN, lV, lW, lX, lY int32
	var ed, lZ, cs, xO, xP, xQ, xR, aK, xS, xT, xU, xV, l1, xW, xX, l2 int32
	var l3, l4, l5, ee, l6, ct, xY, xZ, x0, x1, aL, x2, x3, x4, x5, l7 int32
	var x6, x7, l8, l9, ma, mb, ef, mc, cu, x8, x9, ya, yb, aM, yc, yd int32
	var ye, yf, md, yg, yh, me, mf, mg, mh, eg, mi, cv, yi, yj, yk, yl int32
	var aN, ym, yn, yo, yp, mj, yq, yr, mk, ml, mm, mn, mo, ys, yt, mp int32
	var yu, bb, mq, yv, mr, yw, yx, yy, ms, mt, mu, mv, mw, yz, yA, yB int32
	var yC, cw, mx, yD, yE, yF, yG, bc, yH, my, mz, yI, yJ, yK, mA, mB int32
	var eh, cx, yL, yM, yN, yO, bd, yP, mC, yQ, yR, yS, mD, mE, mF, yT int32
	var yU, cy, cW, mG, mH, mI, mJ, bP, mK, mL, yV, yW, yX, mM, mN, mO int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, R, S, T, m0, ei int32
	var ej, n, o, p, q, m1, H, K, L, N, O, P, m2, m3, w, x int32
	var y, z, A, m4, m5, bQ, bR, bS, bT, c, d, e, f, m6, m7, cz int32
	var cA, cB, bU, bV, bW, m8, m9, be, bf, bg, na, nb, s, t, nc, yY int32
	var yZ, y0, ek, el, nd, ne, g, h, i, y1, nf, y2, y3, em, ng, cX int32
	var y4, nh, ni, y5, y6, y7, y8, ae, y9, za, nj, en, eo int32
	var zb, zc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, qC, qN, qX, q8, rh, ry, rz, rJ, rT, r3, sb, sj, st, sC, sM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sW, s6, tg, tq, tz, uk, us, uG, uH, uP, uX, u5, ve, vm, vu, vC
	_, _, _, _, _, _, _, _, _, _, _ = xe, xo, xy, xI, xS, x2, yc, ym, yv, yH, yP
	nk = m.G0
	b = nk - 256
	m.G0 = b
	nl = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[101])))
	if ep == 0 {
		goto bB
	}
	if ep != l0 {
		goto bC
	}
	en = 0
	eo = b
o:
	m.G0 = eo + 256
	return en
bB:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq + 1
bD:
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[101]))) = l0
	cC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[102]))) = cC
	cY = 0
	if cC != 0 {
		goto bE
	}
	g = b
	h = cY
	i = 1
b:
	y1 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[101])))
	if nf == 0 {
		goto bF
	}
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[102])))
	if h^1|base.B2i32(y3 == 0) != 0 {
		cX = nf
		goto bG
	}
	em = m.G1
	Fn8164(m, em+8422, i, em+1010)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[101])))
	if ng == 0 {
		ae = g
		goto i
	}
	cX = ng
bG:
	y4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[101]))) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nh {
		ae = g
		goto i
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ni
	if ni != 0 {
		ae = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	ae = g
i:
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[101])))
	if za != 0 {
		goto bH
	}
	nj = -1
bI:
	en = nj
	eo = ae
	goto o
bC:
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+100509)
	a = m.M
	en = -1
	eo = b
	goto o
bE:
	es = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < es {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = es + 1
bJ:
	et = m.G1
	eu = m.Env.PyImport_AddModuleRef(m, et+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[103]))) = eu
	if eu == 0 {
		g = b
		h = cY
		i = 1
		goto b
	}
	ev = m.G1
	ew = m.Env.PyImport_AddModuleRef(m, ev+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[104]))) = ew
	if ew == 0 {
		g = b
		h = cY
		i = 1
		goto b
	}
	ex = 0
	cZ = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[101])))
	nq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	nr = m.Env.PyObject_SetAttrString(m, np, cZ+88690, nq)
	a = m.M
	if !(ex <= nr) {
		g = b
		h = ex
		i = 1
		goto b
	}
	ns = m.G7
	c0 = *(*int32)(unsafe.Add(a, uint32(ns)))
	if c0&-65536 == 51314688 {
		goto bK
	}
	ey = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c0)>>(uint(ey)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1 + 8427
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1 + 58180
	ez = b + 48
	nt = m.Env.PyOS_snprintf(m, ez, int32(200), c1+79676, b+ey)
	a = m.M
	eA = 1
	c2 = 0
	nu = m.Env.PyErr_WarnEx(m, c2, ez, eA)
	a = m.M
	if nu < c2 {
		g = b
		h = c2
		i = eA
		goto b
	}
bK:
	eB = 0
	nv = m.G1
	eC = m.Env.PyTuple_New(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[105]))) = eC
	if eC == 0 {
		g = b
		h = eB
		i = 1
		goto b
	}
	eD = 0
	eE = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, eE+107542, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[106]))) = eF
	if eF == 0 {
		g = b
		h = eD
		i = 1
		goto b
	}
	eG = 0
	eH = m.G1
	eI = m.Env.PyUnicode_FromStringAndSize(m, eH+107542, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[107]))) = eI
	if eI == 0 {
		g = b
		h = eG
		i = 1
		goto b
	}
	c3 = 0
	Q = m.Env.PyBytes_FromStringAndSize(m, c3, int32(6604))
	a = m.M
	if Q == c3 {
		g = b
		h = c3
		i = 1
		goto b
	}
	bX = Q + 16
	eJ = 0
	eK = eJ
	c4 = eJ
bL:
	nw = m.G1
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+452864+c4))))
	bh = eK
	cD = nx | 65280
	aO = c4 + 1
bM:
	if cD&1 == 0 {
		goto bN
	}
	ny = m.G1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+452864+aO))))
	*(*uint8)(unsafe.Add(a, uint32(bX+bh))) = uint8(nz)
	eL = 1
	cF = bh + eL
	cG = aO + eL
bO:
	if 6604 <= uint32(cF) {
		goto bP
	}
	if cD&512 == 0 {
		eK = cF
		c4 = cG
		goto bL
	}
	bh = cF
	cD = int32(uint32(cD) >> 1)
	aO = cG
	goto bM
bP:
	if cG != 4811 {
		goto bQ
	}
	c9 = 0
	da = c9
	cH = c9
	db = c9
bR:
	nD = m.G1
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(nD+451024+cH))))
	eP = nE & 63
	eQ = 0
	cI = m.Env.PyUnicode_DecodeUTF8(m, bX+da, eP, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	if cI == eQ {
		cJ = cI
		goto p
	}
	if uint32(db) < 21 {
		cJ = cI
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cJ = nF
p:
	if cJ != 0 {
		goto bS
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	g = b
	h = 0
	i = 1
	goto b
bN:
	eM = aO + 2
	nA = m.G1
	eN = nA + 452864 + aO
	eO = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	c5 = eO & 255
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(eN+1))))
	if eO <= -1 {
		goto bT
	}
	c6 = eM
	cE = bY
	c7 = c5
r:
	c8 = cE + 3
	if c8 == 0 {
		goto bU
	}
	base.MemoryCopy(m, bX+bh, bX+(bh-(c7+cE))+-3, c8)
bU:
	cF = c8 + bh
	cG = c6
	goto bO
bT:
	if !(base.I32_extend8_s(bY) < 0) {
		c6 = eM
		cE = bY & 31
		c7 = bY<<2&384 + c5
		goto r
	}
	nB = m.G1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+452864+aO+2))))
	c6 = aO + 3
	cE = nC
	c7 = bY<<7&16256 + c5
	goto r
bQ:
	yY = m.G1
	yZ = m.G6
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	m.Env.PyErr_SetString(m, y0, yY+78180)
	a = m.M
	ek = 1
	el = 0
	nd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nd {
		g = b
		h = el
		i = ek
		goto b
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ne
	if ne != 0 {
		g = b
		h = el
		i = ek
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = b
	h = el
	i = ek
	goto b
bV:
	dc = eT
	cK = -196
bW:
	eV = m.G1
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(eV+452656+cK+196))))
	eW = nH & 511
	eX = m.Env.PyBytes_FromStringAndSize(m, bX+dc, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV+980436+cK+2316))) = eX
	if eX != 0 {
		goto bX
	}
	dd = 1
	de = 0
	eY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eY {
		g = b
		h = de
		i = dd
		goto b
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eZ
	if eZ != 0 {
		g = b
		h = de
		i = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = b
	h = de
	i = dd
	goto b
bS:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG+980436+cH+496))) = cJ
	eT = da + eP
	eU = db + 1
	if eU != 406 {
		da = eT
		cH = cH + 4
		db = eU
		goto bR
	}
	goto bV
bY:
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto s
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	df = 496
bZ:
	Y = 1
	Z = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI+980436+df)))
	nK = m.Env.PyObject_Hash(m, nJ)
	a = m.M
	if nK == -1 {
		g = b
		h = Z
		i = Y
		goto b
	}
	e3 = df + 4
	if e3 != 2316 {
		df = e3
		goto bZ
	}
	nL = m.G1
	e4 = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[108]))) = e4
	if e4 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nM = m.G1
	e5 = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[109]))) = e5
	if e5 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nN = m.G1
	e6 = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[110]))) = e6
	if e6 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nO = m.G1
	e7 = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[111]))) = e7
	if e7 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nP = m.G1
	e8 = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[112]))) = e8
	if e8 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nQ = m.G1
	e9 = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[113]))) = e9
	if e9 == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nR = m.G1
	fa = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[114]))) = fa
	if fa == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nS = m.G1
	fb = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[115]))) = fb
	if fb == 0 {
		g = b
		h = Z
		i = Y
		goto b
	}
	nT = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nT
	fc = 1
	bZ = m.Env.PyTuple_Pack(m, fc, b)
	a = m.M
	if bZ == 0 {
		goto b0
	}
	fd = m.G1
	fe = Fn8129(m, 0, fd+839248, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[116]))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ff {
		dg = fe
		goto b1
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg
	if fg != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b2:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[116])))
	dg = nV
b1:
	if dg != 0 {
		fh = dg
		goto t
	}
b0:
	nW = m.Env.PyErr_Occurred(m)
	a = m.M
	if nW == 0 {
		goto b3
	}
	g = b
	h = fc
	i = 1
	goto b
bX:
	e0 = cK + 4
	if e0 != 0 {
		dc = dc + eW
		cK = e0
		goto bW
	}
	goto bY
t:
	fi = m.G1
	fj = 0
	fk = Fn8129(m, fh, fi+839336, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[117]))) = fk
	if fk == fj {
		goto b4
	}
	fl = m.G1
	fm = 0
	fn = Fn8129(m, fm, fl+839356, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[118]))) = fn
	if fn != 0 {
		goto b5
	}
b4:
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ != 0 {
		goto c
	}
b5:
	n0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n0 != 0 {
		goto c
	}
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 != 0 {
		goto c
	}
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		goto c
	}
	dh = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[116])))
	fo = Fn8129(m, n3, dh+839936, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119]))) = fo
	if fo != 0 {
		goto b6
	}
	n4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n4 != 0 {
		goto c
	}
b6:
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[120])))
	if n6 == 0 {
		goto b7
	}
	di = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[101])))
	n8 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[121])))
	n9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[122])))
	oa = m.Env.PyObject_SetAttr(m, n7, n8, n9)
	a = m.M
	if oa < 0 {
		goto c
	}
b7:
	dj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dj == 0 {
		goto c
	}
	ob = m.G1
	oc = m.Env.PyDict_GetItemString(m, dj, ob+8427)
	a = m.M
	if oc != 0 {
		goto b8
	}
	fp = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[101])))
	oe = m.Env.PyDict_SetItemString(m, dj, fp+8427, od)
	a = m.M
	if oe < 0 {
		goto c
	}
b8:
	of = Fn8130(m)
	a = m.M
	if of < 0 {
		goto c
	}
	og = Fn8131(m)
	a = m.M
	if og < 0 {
		goto c
	}
	oh = Fn8132(m)
	a = m.M
	if oh < 0 {
		goto c
	}
	oi = Fn8133(m)
	a = m.M
	if oi < 0 {
		goto c
	}
	oj = Fn8134(m)
	a = m.M
	if oj < 0 {
		goto c
	}
	ok = Fn8135(m)
	a = m.M
	if ok < 0 {
		goto c
	}
	ol = Fn8136(m)
	a = m.M
	if ol < 0 {
		goto c
	}
	om = Fn8137(m)
	a = m.M
	if om < 0 {
		goto c
	}
	on = Fn8138(m)
	a = m.M
	if on < 0 {
		goto c
	}
	oo = Fn8139(m)
	a = m.M
	if oo < 0 {
		goto c
	}
	op = Fn8140(m)
	a = m.M
	if op < 0 {
		goto c
	}
	oq = Fn8141(m)
	a = m.M
	if oq < 0 {
		goto c
	}
	or = Fn8142(m)
	a = m.M
	if or < 0 {
		goto c
	}
	os = Fn8143(m)
	a = m.M
	if os < 0 {
		goto c
	}
	ot = Fn8144(m)
	a = m.M
	if ot < 0 {
		goto c
	}
	ou = Fn8145(m)
	a = m.M
	if ou < 0 {
		goto c
	}
	ov = Fn8146(m)
	a = m.M
	if ov < 0 {
		goto c
	}
	ow = Fn8147(m)
	a = m.M
	if ow < 0 {
		goto c
	}
	ox = Fn8148(m)
	a = m.M
	if ox < 0 {
		goto c
	}
	oy = Fn8149(m)
	a = m.M
	if oy < 0 {
		goto c
	}
	oz = Fn8150(m)
	a = m.M
	if oz < 0 {
		goto c
	}
	oA = Fn8151(m)
	a = m.M
	if oA < 0 {
		goto c
	}
	oB = Fn8152(m)
	a = m.M
	if oB < 0 {
		goto c
	}
	oC = Fn8153(m)
	a = m.M
	if oC < 0 {
		goto c
	}
	dk = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[123])))
	bi = Fn8154(m, oE, dk, dk)
	a = m.M
	if bi != 0 {
		goto b9
	}
	s = b
	t = 14
e:
	g = s
	h = 1
	i = t
	goto b
b3:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[116])))
	fh = nY
	goto t
c:
	nc = 1
	g = b
	h = nc
	i = nc
	goto b
b9:
	fq = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[102])))
	oG = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[123])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, bi)
	a = m.M
	if 0 <= oH {
		goto ca
	}
	n = bi
	o = 14
	p = dk
	q = 0
d:
	m1 = 0
	H = n
	K = o
	L = p
	N = m1
	O = m1
	P = q
h:
	m2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < m2 {
		goto u
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = m3
	if m3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if N == 0 {
		bQ = K
		bR = L
		bS = O
		bT = P
		goto j
	}
	w = K
	x = L
	y = N
	z = O
	A = P
f:
	m4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < m4 {
		bQ = w
		bR = x
		bS = z
		bT = A
		goto j
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = m5
	if m5 != 0 {
		bQ = w
		bR = x
		bS = z
		bT = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bQ = w
	bR = x
	bS = z
	bT = A
j:
	if bS == 0 {
		cz = bQ
		cA = bR
		cB = bT
		goto k
	}
	c = bQ
	d = bR
	e = bS
	f = bT
a:
	m6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m6 {
		cz = c
		cA = d
		cB = f
		goto k
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m7
	if m7 != 0 {
		cz = c
		cA = d
		cB = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	cz = c
	cA = d
	cB = f
k:
	if cB == 0 {
		be = b
		bf = cz
		bg = cA
		goto l
	}
	bU = cz
	bV = cA
	bW = cB
m:
	m8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < m8 {
		be = b
		bf = bU
		bg = bV
		goto l
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = m9
	if m9 != 0 {
		be = b
		bf = bU
		bg = bV
		goto l
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	be = b
	bf = bU
	bg = bV
l:
	if bg == 0 {
		s = be
		t = bf
		goto e
	}
	na = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < na {
		s = be
		t = bf
		goto e
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nb
	if nb != 0 {
		s = be
		t = bf
		goto e
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	s = be
	t = bf
	goto e
v:
	s = b
	t = 38
	goto e
ca:
	fr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	dl = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[124])))
	bj = Fn8154(m, oJ, dl, dl)
	a = m.M
	if bj == 0 {
		s = b
		t = 15
		goto e
	}
	ft = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[102])))
	oL = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[124])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, bj)
	a = m.M
	if !(0 <= oM) {
		n = bj
		o = 15
		p = dl
		q = 0
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	dm = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[125])))
	bk = Fn8154(m, oO, dm, dm)
	a = m.M
	if bk == 0 {
		s = b
		t = 16
		goto e
	}
	fw = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[102])))
	oQ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[125])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, bk)
	a = m.M
	if !(0 <= oR) {
		n = bk
		o = 16
		p = dm
		q = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	dn = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[126])))
	bl = Fn8154(m, oT, dn, dn)
	a = m.M
	if bl == 0 {
		s = b
		t = 17
		goto e
	}
	fz = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[102])))
	oV = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[126])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, bl)
	a = m.M
	if !(0 <= oW) {
		n = bl
		o = 17
		p = dn
		q = 0
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fA {
		goto z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fB
	if fB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	do = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[127])))
	bm = Fn8154(m, oY, do, do)
	a = m.M
	if bm == 0 {
		s = b
		t = 18
		goto e
	}
	fC = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[102])))
	o0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[127])))
	o1 = m.Env.PyDict_SetItem(m, oZ, o0, bm)
	a = m.M
	if !(0 <= o1) {
		n = bm
		o = 18
		p = do
		q = 0
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	dp = 0
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[128])))
	bn = Fn8154(m, o3, dp, dp)
	a = m.M
	if bn == 0 {
		s = b
		t = 19
		goto e
	}
	fF = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[102])))
	o5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[128])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, bn)
	a = m.M
	if !(0 <= o6) {
		n = bn
		o = 19
		p = dp
		q = 0
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fG {
		goto B
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fH
	if fH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	dq = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[129])))
	bo = Fn8154(m, o8, dq, dq)
	a = m.M
	if bo == 0 {
		s = b
		t = 20
		goto e
	}
	fI = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[102])))
	pa = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[129])))
	pb = m.Env.PyDict_SetItem(m, o9, pa, bo)
	a = m.M
	if !(0 <= pb) {
		n = bo
		o = 20
		p = dq
		q = 0
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fJ {
		goto C
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fK
	if fK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	dr = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[130])))
	bp = Fn8154(m, pd, dr, dr)
	a = m.M
	if bp == 0 {
		s = b
		t = 21
		goto e
	}
	fL = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[102])))
	pf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[130])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, bp)
	a = m.M
	if !(0 <= pg) {
		n = bp
		o = 21
		p = dr
		q = 0
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fM {
		goto D
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fN
	if fN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	ds = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[131])))
	bq = Fn8154(m, pi, ds, ds)
	a = m.M
	if bq == 0 {
		s = b
		t = 22
		goto e
	}
	fO = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[102])))
	pk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[131])))
	pl = m.Env.PyDict_SetItem(m, pj, pk, bq)
	a = m.M
	if !(0 <= pl) {
		n = bq
		o = 22
		p = ds
		q = 0
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fP {
		goto E
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fQ
	if fQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	dt = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[132])))
	br = Fn8154(m, pn, dt, dt)
	a = m.M
	if br == 0 {
		s = b
		t = 23
		goto e
	}
	fR = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[102])))
	pp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[132])))
	pq = m.Env.PyDict_SetItem(m, po, pp, br)
	a = m.M
	if !(0 <= pq) {
		n = br
		o = 23
		p = dt
		q = 0
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fS {
		goto F
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fT
	if fT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
F:
	cL = m.G1
	zb = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = zb
	pr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
	bs = Fn8154(m, pt, b+48, 4)
	a = m.M
	if bs == 0 {
		s = b
		t = 25
		goto e
	}
	du = m.G1
	zc = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = zc
	pu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pv
	dv = 0
cb:
	fU = *(*int32)(unsafe.Add(a, uint32(b+48+dv)))
	bt = Fn8155(m, bs, fU)
	a = m.M
	if bt == 0 {
		goto G
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[102])))
	py = m.Env.PyDict_SetItem(m, px, fU, bt)
	a = m.M
	if py < 0 {
		goto G
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		goto H
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fW
	if fW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
H:
	fX = dv + 4
	if fX != 16 {
		dv = fX
		goto cb
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	dw = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[137])))
	bu = Fn8154(m, pA, dw, dw)
	a = m.M
	if bu != 0 {
		goto cc
	}
	s = b
	t = 27
	goto e
n:
	n = B
	o = ei
	p = ej
	q = 0
	goto d
g:
	m0 = 0
	w = R
	x = m0
	y = S
	z = T
	A = m0
	goto f
J:
	R = mY
	S = mZ
	T = 0
	goto g
K:
	c = 388
	d = 0
	e = r
	f = mX
	goto a
L:
	H = mS
	K = mT
	L = mU
	N = mV
	O = 0
	P = mW
	goto h
M:
	mS = mO
	mT = mP
	mU = mQ
	mV = mR
	mW = 0
	goto L
G:
	mO = bs
	mP = 25
	mQ = 0
	mR = bt
	goto M
cc:
	f0 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[102])))
	pC = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[137])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, bu)
	a = m.M
	if !(0 <= pD) {
		n = bu
		o = 27
		p = dw
		q = 0
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f1 {
		goto N
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f2
	if f2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
N:
	dx = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[138])))
	bv = Fn8154(m, pF, dx, dx)
	a = m.M
	if bv == 0 {
		s = b
		t = 28
		goto e
	}
	f3 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[102])))
	pH = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[138])))
	pI = m.Env.PyDict_SetItem(m, pG, pH, bv)
	a = m.M
	if !(0 <= pI) {
		n = bv
		o = 28
		p = dx
		q = 0
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		goto O
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
O:
	dy = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[139])))
	bw = Fn8154(m, pK, dy, dy)
	a = m.M
	if bw == 0 {
		s = b
		t = 29
		goto e
	}
	f6 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[102])))
	pM = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[138])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bw)
	a = m.M
	if !(0 <= pN) {
		n = bw
		o = 29
		p = dy
		q = 0
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto P
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	dz = 0
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[140])))
	bx = Fn8154(m, pP, dz, dz)
	a = m.M
	if bx == 0 {
		s = b
		t = 30
		goto e
	}
	f9 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[102])))
	pR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[138])))
	pS = m.Env.PyDict_SetItem(m, pQ, pR, bx)
	a = m.M
	if !(0 <= pS) {
		n = bx
		o = 30
		p = dz
		q = 0
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ga {
		goto Q
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb
	if gb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Q:
	dA = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[141])))
	by = Fn8154(m, pU, dA, dA)
	a = m.M
	if by == 0 {
		s = b
		t = 31
		goto e
	}
	gc = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[102])))
	pW = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[138])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, by)
	a = m.M
	if !(0 <= pX) {
		n = by
		o = 31
		p = dA
		q = 0
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gd {
		goto R
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ge
	if ge != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
R:
	dB = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[142])))
	bz = Fn8154(m, pZ, dB, dB)
	a = m.M
	if bz == 0 {
		s = b
		t = 32
		goto e
	}
	gf = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[102])))
	p1 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[138])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, bz)
	a = m.M
	if !(0 <= p2) {
		n = bz
		o = 32
		p = dB
		q = 0
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gg {
		goto S
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gh
	if gh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	dC = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[143])))
	bA = Fn8154(m, p4, dC, dC)
	a = m.M
	if bA == 0 {
		s = b
		t = 33
		goto e
	}
	gi = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[102])))
	p6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[138])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, bA)
	a = m.M
	if !(0 <= p7) {
		n = bA
		o = 33
		p = dC
		q = 0
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gj {
		goto T
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gk
	if gk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
T:
	dD = 0
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[144])))
	bB = Fn8154(m, p9, dD, dD)
	a = m.M
	if bB == 0 {
		s = b
		t = 34
		goto e
	}
	gl = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[102])))
	qb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[144])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, bB)
	a = m.M
	if !(0 <= qc) {
		n = bB
		o = 34
		p = dD
		q = 0
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gm {
		goto U
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gn
	if gn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
U:
	dE = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[145])))
	bC = Fn8154(m, qe, dE, dE)
	a = m.M
	if bC == 0 {
		s = b
		t = 35
		goto e
	}
	gp = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[102])))
	qg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[145])))
	qh = m.Env.PyDict_SetItem(m, qf, qg, bC)
	a = m.M
	if !(0 <= qh) {
		n = bC
		o = 35
		p = dE
		q = 0
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gq {
		goto V
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gr
	if gr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
V:
	dF = 0
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[146])))
	bD = Fn8154(m, qj, dF, dF)
	a = m.M
	if bD == 0 {
		s = b
		t = 36
		goto e
	}
	gs = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[102])))
	ql = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[147])))
	qm = m.Env.PyDict_SetItem(m, qk, ql, bD)
	a = m.M
	if !(0 <= qm) {
		n = bD
		o = 36
		p = dF
		q = 0
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
W:
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[129])))
	af = Fn8156(m, qo)
	a = m.M
	if af == 0 {
		goto v
	}
	qp = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[148])))
	qq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if gw == 0 {
		goto cd
	}
	qr = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, af, gv)
	a = m.M
	bE = qr
ce:
	if bE != 0 {
		goto cf
	}
	gx = 0
	c = 38
	d = gx
	e = af
	f = gx
	goto a
cd:
	qs = m.Env.PyObject_GetAttr(m, af, gv)
	a = m.M
	bE = qs
	goto ce
cf:
	gy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
X:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gA
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qu
	bF = Fn8157(m, bE, b+52, -2147483647, gA)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gB {
		goto Y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gC
	if gC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Y:
	if bF == 0 {
		goto v
	}
	gD = 0
	gE = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[102])))
	qw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[150])))
	qx = m.Env.PyDict_SetItem(m, qv, qw, bF)
	a = m.M
	if !(gD <= qx) {
		n = bF
		o = 38
		p = gD
		q = 0
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	b0 = m.G1
	gH = 0
	qy = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[151])))
	qz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[152])))
	qA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[102])))
	qB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[153])))
	ag = Fn8158(m, b0+838704, gH, qy, gH, qz, qA, qB)
	a = m.M
	if ag == 0 {
		s = b
		t = 41
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	qD = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = dG
	gI = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gI {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gI + 1
cg:
	gJ = 0
	gK = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[102])))
	qF = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[151])))
	qG = m.Env.PyDict_SetItem(m, qE, qF, ag)
	a = m.M
	if !(gJ <= qG) {
		n = ag
		o = 41
		p = gJ
		q = 0
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gL {
		goto aa
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gM
	if gM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	dH = 0
	dI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[105])))
	gN = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[155])))
	qI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[152])))
	B = Fn8159(m, dH, qH, gN, gN, qI, dH)
	a = m.M
	if B == 0 {
		s = b
		t = 46
		goto e
	}
	gO = 47
	b1 = m.G1
	dJ = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[156])))
	qK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[152])))
	qL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[102])))
	qM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[157])))
	ah = Fn8158(m, b1+838720, dJ, qJ, dJ, qK, qL, qM)
	a = m.M
	if ah == dJ {
		ei = gO
		ej = dH
		goto n
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qP = m.G9
	qQ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[158])))
	if qO != qP {
		goto ch
	}
	qR = m.Env.PyDict_SetItem(m, B, gP, ah)
	a = m.M
	gQ = qR
ci:
	gR = 0
	if gQ < gR {
		n = B
		o = gO
		p = gR
		q = ah
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	cM = 0
	gU = 50
	b2 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[159])))
	qU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[152])))
	qV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[102])))
	qW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
	aa = Fn8158(m, b2+838736, cM, qT, cM, qU, qV, qW)
	a = m.M
	if aa == cM {
		ei = gU
		ej = cM
		goto n
	}
	qX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	qY = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = dK
	gV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < gV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = gV + 1
cj:
	qZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q0 = m.G9
	q1 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[162])))
	if qZ != q0 {
		goto ck
	}
	q2 = m.Env.PyDict_SetItem(m, B, gW, aa)
	a = m.M
	gX = q2
cl:
	gY = 0
	if gX < gY {
		n = B
		o = gU
		p = gY
		q = aa
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gZ {
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g0
	if g0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cN = 0
	g1 = 66
	b3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[163])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[152])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102])))
	q7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[164])))
	ai = Fn8158(m, b3+838752, cN, q4, cN, q5, q6, q7)
	a = m.M
	if ai == cN {
		ei = g1
		ej = cN
		goto n
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ra = m.G9
	rb = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[165])))
	if q9 != ra {
		goto cm
	}
	rc = m.Env.PyDict_SetItem(m, B, g2, ai)
	a = m.M
	g3 = rc
cn:
	g4 = 0
	if g3 < g4 {
		n = B
		o = g1
		p = g4
		q = ai
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ad:
	g7 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[105])))
	rf = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[155])))
	g8 = 46
	rg = m.G8
	aP = Fn8160(m, rg, rf, re, B)
	a = m.M
	if aP != 0 {
		goto co
	}
	g9 = 0
	n = B
	o = g8
	p = g9
	q = g9
	goto d
ch:
	qS = m.Env.PyObject_SetItem(m, B, gP, ah)
	a = m.M
	gQ = qS
	goto ci
ck:
	q3 = m.Env.PyObject_SetItem(m, B, gW, aa)
	a = m.M
	gX = q3
	goto cl
cm:
	rd = m.Env.PyObject_SetItem(m, B, g2, ai)
	a = m.M
	g3 = rd
	goto cn
co:
	rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	ha = 0
	hb = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[102])))
	rj = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[155])))
	rk = m.Env.PyDict_SetItem(m, ri, rj, aP)
	a = m.M
	if rk < ha {
		n = B
		o = g8
		p = ha
		q = aP
		goto d
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hc {
		goto ae
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hd
	if hd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	he = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < he {
		goto af
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hf
	if hf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[123])))
	aj = Fn8156(m, rm)
	a = m.M
	if aj == 0 {
		s = b
		t = 70
		goto e
	}
	rn = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[166])))
	ro = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if hh == 0 {
		goto cp
	}
	rp = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aj, hg)
	a = m.M
	aQ = rp
cq:
	if aQ != 0 {
		goto cr
	}
	hi = 0
	n = aj
	o = 70
	p = hi
	q = hi
	goto d
cp:
	rq = m.Env.PyObject_GetAttr(m, aj, hg)
	a = m.M
	aQ = rq
	goto cq
cr:
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hj {
		goto ag
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hk
	if hk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		bU = 70
		bV = 0
		bW = aQ
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hl {
		goto ah
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hm
	if hm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ah:
	hn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hn {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hn + 1
cs:
	cO = 70
	u = Fn8161(m, D)
	a = m.M
	if u == 0 {
		n = D
		o = cO
		p = 0
		q = D
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ho {
		goto ai
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hp
	if hp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	C = Fn8162(m, u)
	a = m.M
	if C == 0 {
		mO = D
		mP = cO
		mQ = 0
		mR = u
		goto M
	}
	dL = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[167])))
	rr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[152])))
	l = Fn8159(m, C, u, hr, hr, rr, dL)
	a = m.M
	if l == dL {
		mS = D
		mT = cO
		mU = dL
		mV = u
		mW = C
		goto L
	}
	if u == D {
		goto ct
	}
	hs = 0
	rs = m.G1
	rt = m.Env.PyDict_SetItemString(m, l, rs+89022, D)
	a = m.M
	if rt < hs {
		H = D
		K = cO
		L = hs
		N = u
		O = l
		P = C
		goto h
	}
ct:
	ht = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ht {
		goto aj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hu
	if hu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	hv = 0
	I = m.Env.PyList_New(m, hv)
	a = m.M
	if I == 0 {
		w = 70
		x = hv
		y = u
		z = l
		A = C
		goto f
	}
	cP = 0
	hw = 71
	b4 = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[168])))
	rv = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[152])))
	rw = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[102])))
	rx = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[169])))
	ab = Fn8158(m, b4+838768, cP, ru, cP, rv, rw, rx)
	a = m.M
	if ab == cP {
		H = I
		K = hw
		L = cP
		N = u
		O = l
		P = C
		goto h
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	rz = m.Env.PyList_Append(m, I, ab)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rB = m.G9
	rC = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[158])))
	if rA != rB {
		goto cu
	}
	rD = m.Env.PyDict_SetItem(m, l, hx, ab)
	a = m.M
	hy = rD
cv:
	if 0 <= hy {
		goto cw
	}
	H = I
	K = hw
	L = ab
	N = u
	O = l
	P = C
	goto h
cu:
	rE = m.Env.PyObject_SetItem(m, l, hx, ab)
	a = m.M
	hy = rE
	goto cv
cw:
	hz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hz {
		goto ak
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hA
	if hA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	cQ = 0
	hB = 76
	b5 = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[170])))
	rG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[152])))
	rH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[102])))
	rI = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[171])))
	ak = Fn8158(m, b5+838784, cQ, rF, cQ, rG, rH, rI)
	a = m.M
	if ak == cQ {
		H = I
		K = hB
		L = cQ
		N = u
		O = l
		P = C
		goto h
	}
	rJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rL = m.G9
	rM = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[172])))
	if rK != rL {
		goto cx
	}
	rN = m.Env.PyDict_SetItem(m, l, hC, ak)
	a = m.M
	hD = rN
cy:
	if 0 <= hD {
		goto cz
	}
	H = I
	K = hB
	L = ak
	N = u
	O = l
	P = C
	goto h
cx:
	rO = m.Env.PyObject_SetItem(m, l, hC, ak)
	a = m.M
	hD = rO
	goto cy
cz:
	hE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hE {
		goto al
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hF
	if hF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	cR = 0
	hG = 80
	b6 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[173])))
	rQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[152])))
	rR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	rS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[174])))
	al = Fn8158(m, b6+838800, cR, rP, cR, rQ, rR, rS)
	a = m.M
	if al == cR {
		H = I
		K = hG
		L = cR
		N = u
		O = l
		P = C
		goto h
	}
	rT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rV = m.G9
	rW = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[175])))
	if rU != rV {
		goto cA
	}
	rX = m.Env.PyDict_SetItem(m, l, hH, al)
	a = m.M
	hI = rX
cB:
	if 0 <= hI {
		goto cC
	}
	H = I
	K = hG
	L = al
	N = u
	O = l
	P = C
	goto h
cA:
	rY = m.Env.PyObject_SetItem(m, l, hH, al)
	a = m.M
	hI = rY
	goto cB
cC:
	hJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hJ {
		goto am
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hK
	if hK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	cS = 0
	hL = 83
	b7 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[176])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[152])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[102])))
	r2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[177])))
	am = Fn8158(m, b7+838816, cS, rZ, cS, r0, r1, r2)
	a = m.M
	if am == cS {
		H = I
		K = hL
		L = cS
		N = u
		O = l
		P = C
		goto h
	}
	r3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r5 = m.G9
	r6 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[178])))
	if r4 != r5 {
		goto cD
	}
	r7 = m.Env.PyDict_SetItem(m, l, hM, am)
	a = m.M
	hN = r7
cE:
	if 0 <= hN {
		goto cF
	}
	H = I
	K = hL
	L = am
	N = u
	O = l
	P = C
	goto h
cD:
	r8 = m.Env.PyObject_SetItem(m, l, hM, am)
	a = m.M
	hN = r8
	goto cE
cF:
	hO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[167])))
	an = Fn8160(m, C, sa, u, l)
	a = m.M
	if an == 0 {
		H = I
		K = 70
		L = 0
		N = u
		O = l
		P = C
		goto h
	}
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	Fn8163(m, I, an)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hQ {
		goto ao
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hR
	if hR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	hS = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[102])))
	sd = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[167])))
	se = m.Env.PyDict_SetItem(m, sc, sd, an)
	a = m.M
	if !(0 <= se) {
		w = 70
		x = an
		y = u
		z = l
		A = C
		goto f
	}
	hT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hT {
		goto ap
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hU
	if hU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	hV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hV {
		goto aq
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hW
	if hW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	hX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hX {
		goto ar
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hY
	if hY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	hZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hZ {
		goto as
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h0
	if h0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	V = 1
	dM = 0
	b8 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[179])))
	sg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[152])))
	sh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[102])))
	si = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[180])))
	aR = Fn8158(m, b8+838832, dM, sf, dM, sg, sh, si)
	a = m.M
	if aR == 0 {
		g = b
		h = V
		i = 93
		goto b
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	h1 = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[102])))
	sl = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[179])))
	sm = m.Env.PyDict_SetItem(m, sk, sl, aR)
	a = m.M
	if !(0 <= sm) {
		R = 93
		S = aR
		T = dM
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < h2 {
		goto at
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = h3
	if h3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	dN = 0
	dO = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[105])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[181])))
	so = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[152])))
	W = Fn8159(m, dN, sn, h4, h4, so, dN)
	a = m.M
	if W == 0 {
		g = b
		h = V
		i = 103
		goto b
	}
	h5 = 104
	b9 = m.G1
	dP = 0
	sp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[182])))
	sq = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[152])))
	sr = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	ss = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[183])))
	ao = Fn8158(m, b9+838848, dP, sp, dP, sq, sr, ss)
	a = m.M
	if ao == dP {
		R = h5
		S = W
		T = dN
		goto g
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(W)+4))
	sv = m.G9
	sw = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[158])))
	if su != sv {
		goto cG
	}
	sx = m.Env.PyDict_SetItem(m, W, h6, ao)
	a = m.M
	h7 = sx
cH:
	h8 = 0
	if h8 <= h7 {
		goto cI
	}
	w = h5
	x = 0
	y = W
	z = h8
	A = ao
	goto f
cG:
	sy = m.Env.PyObject_SetItem(m, W, h6, ao)
	a = m.M
	h7 = sy
	goto cH
cI:
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h9 {
		goto au
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ia
	if ia != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	ib = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[105])))
	sA = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[181])))
	ic = 103
	sB = m.G8
	aS = Fn8160(m, sB, sA, sz, W)
	a = m.M
	if aS == 0 {
		mY = ic
		mZ = W
		goto J
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	id = 0
	ie = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[102])))
	sE = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[181])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, aS)
	a = m.M
	if !(id <= sF) {
		w = ic
		x = 0
		y = W
		z = id
		A = aS
		goto f
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ig {
		goto av
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ih
	if ih != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
av:
	ii = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ii {
		goto aw
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ij
	if ij != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	dQ = 0
	dR = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[105])))
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[184])))
	sH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[152])))
	k = Fn8159(m, dQ, sG, ik, ik, sH, dQ)
	a = m.M
	if k == 0 {
		g = b
		h = V
		i = 109
		goto b
	}
	il = 110
	ca = m.G1
	dS = 0
	sI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[185])))
	sJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[152])))
	sK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[102])))
	sL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[186])))
	ap = Fn8158(m, ca+838864, dS, sI, dS, sJ, sK, sL)
	a = m.M
	if ap == dS {
		R = il
		S = k
		T = dQ
		goto g
	}
	sM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sO = m.G9
	sP = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[158])))
	if sN != sO {
		goto cJ
	}
	sQ = m.Env.PyDict_SetItem(m, k, im, ap)
	a = m.M
	in = sQ
cK:
	io = 0
	if io <= in {
		goto cL
	}
	w = il
	x = 0
	y = k
	z = io
	A = ap
	goto f
cJ:
	sR = m.Env.PyObject_SetItem(m, k, im, ap)
	a = m.M
	in = sR
	goto cK
cL:
	ip = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ip {
		goto ax
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iq
	if iq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	ir = 117
	cT = 0
	cb = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[187])))
	sT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[152])))
	sU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[102])))
	sV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[188])))
	aq = Fn8158(m, cb+838880, cT, sS, cT, sT, sU, sV)
	a = m.M
	if aq == cT {
		R = ir
		S = k
		T = cT
		goto g
	}
	sW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sY = m.G9
	sZ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[189])))
	if sX != sY {
		goto cM
	}
	s0 = m.Env.PyDict_SetItem(m, k, is, aq)
	a = m.M
	it = s0
cN:
	iu = 0
	if iu <= it {
		goto cO
	}
	w = ir
	x = 0
	y = k
	z = iu
	A = aq
	goto f
cM:
	s1 = m.Env.PyObject_SetItem(m, k, is, aq)
	a = m.M
	it = s1
	goto cN
cO:
	iv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iv {
		goto ay
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iw
	if iw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	ix = 144
	dT = 0
	cc = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[190])))
	s3 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[152])))
	s4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[102])))
	s5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[191])))
	ar = Fn8158(m, cc+838896, 8, s2, dT, s3, s4, s5)
	a = m.M
	if ar == dT {
		R = ix
		S = k
		T = dT
		goto g
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s8 = m.G9
	s9 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[192])))
	if s7 != s8 {
		goto cP
	}
	ta = m.Env.PyDict_SetItem(m, k, iy, ar)
	a = m.M
	iz = ta
cQ:
	iA = 0
	if iA <= iz {
		goto cR
	}
	w = ix
	x = 0
	y = k
	z = iA
	A = ar
	goto f
cP:
	tb = m.Env.PyObject_SetItem(m, k, iy, ar)
	a = m.M
	iz = tb
	goto cQ
cR:
	iB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iB {
		goto az
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iC
	if iC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	iD = 199
	dU = 0
	cd = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[193])))
	td = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[152])))
	te = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	tf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[194])))
	as = Fn8158(m, cd+838912, 8, tc, dU, td, te, tf)
	a = m.M
	if as == dU {
		R = iD
		S = k
		T = dU
		goto g
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ti = m.G9
	tj = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[195])))
	if th != ti {
		goto cS
	}
	tk = m.Env.PyDict_SetItem(m, k, iE, as)
	a = m.M
	iF = tk
cT:
	iG = 0
	if iG <= iF {
		goto cU
	}
	w = iD
	x = 0
	y = k
	z = iG
	A = as
	goto f
cS:
	tl = m.Env.PyObject_SetItem(m, k, iE, as)
	a = m.M
	iF = tl
	goto cT
cU:
	iH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iH {
		goto aA
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iI
	if iI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	iJ = 234
	dV = 0
	ce = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[196])))
	tn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[152])))
	to = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[102])))
	tp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[197])))
	at = Fn8158(m, ce+838928, 8, tm, dV, tn, to, tp)
	a = m.M
	if at == dV {
		R = iJ
		S = k
		T = dV
		goto g
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ts = m.G9
	tt = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[198])))
	if tr != ts {
		goto cV
	}
	tu = m.Env.PyDict_SetItem(m, k, iK, at)
	a = m.M
	iL = tu
cW:
	iM = 0
	if iM <= iL {
		goto cX
	}
	w = iJ
	x = 0
	y = k
	z = iM
	A = at
	goto f
cV:
	tv = m.Env.PyObject_SetItem(m, k, iK, at)
	a = m.M
	iL = tv
	goto cW
cX:
	iN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iN {
		goto aB
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iO
	if iO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	iP = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[105])))
	tx = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[184])))
	iQ = 109
	ty = m.G8
	aT = Fn8160(m, ty, tx, tw, k)
	a = m.M
	if aT == 0 {
		mY = iQ
		mZ = k
		goto J
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iR = 0
	iS = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[102])))
	tB = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[184])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, aT)
	a = m.M
	if !(iR <= tC) {
		w = iQ
		x = 0
		y = k
		z = iR
		A = aT
		goto f
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iT {
		goto aC
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iU
	if iU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aC:
	iV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iV {
		goto aD
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iW
	if iW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[124])))
	au = Fn8156(m, tE)
	a = m.M
	if au == 0 {
		g = b
		h = V
		i = 248
		goto b
	}
	tF = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[199])))
	tG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if iY == 0 {
		goto cY
	}
	tH = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, au, iX)
	a = m.M
	bG = tH
cZ:
	if bG != 0 {
		goto c0
	}
	iZ = 0
	c = 248
	d = iZ
	e = au
	f = iZ
	goto a
cY:
	tI = m.Env.PyObject_GetAttr(m, au, iX)
	a = m.M
	bG = tI
	goto cZ
c0:
	i0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i0 {
		goto aE
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i1
	if i1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tK
	bH = Fn8157(m, bG, b+52, -2147483647, i2)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < i3 {
		goto aF
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = i4
	if i4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aF:
	if bH == 0 {
		g = b
		h = V
		i = 248
		goto b
	}
	i5 = 0
	i6 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[102])))
	tM = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[201])))
	tN = m.Env.PyDict_SetItem(m, tL, tM, bH)
	a = m.M
	if !(i5 <= tN) {
		R = 248
		S = bH
		T = i5
		goto g
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i7 {
		goto aG
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i8
	if i8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aG:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[124])))
	av = Fn8156(m, tP)
	a = m.M
	if av == 0 {
		g = b
		h = V
		i = 249
		goto b
	}
	tQ = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[199])))
	tR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if ja == 0 {
		goto c1
	}
	tS = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, av, i9)
	a = m.M
	aU = tS
c2:
	if aU != 0 {
		goto c3
	}
	bU = 249
	bV = 0
	bW = av
	goto m
c1:
	tT = m.Env.PyObject_GetAttr(m, av, i9)
	a = m.M
	aU = tT
	goto c2
c3:
	jb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jb {
		goto aH
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jc
	if jc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tV
	aV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[203])))
	if aV == dW {
		ji = aU
		goto c4
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jd {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jd + 1
c5:
	bI = m.Env.PyObject_Vectorcall(m, aU, b+52, int32(-2147483647), aV)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < je {
		goto aI
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jf
	if jf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aI:
	jg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jg {
		goto aJ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jh
	if jh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aJ:
	if bI != 0 {
		goto c6
	}
	ji = 0
c4:
	bQ = 249
	bR = 0
	bS = ji
	bT = dW
	goto j
c6:
	jj = 0
	jk = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[102])))
	tX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[204])))
	tY = m.Env.PyDict_SetItem(m, tW, tX, bI)
	a = m.M
	if !(jj <= tY) {
		R = 249
		S = bI
		T = jj
		goto g
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jl {
		goto aK
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jm
	if jm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aK:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[126])))
	aw = Fn8156(m, t0)
	a = m.M
	if aw == 0 {
		g = b
		h = V
		i = 250
		goto b
	}
	t1 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[205])))
	t2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if jo == 0 {
		goto c7
	}
	t3 = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, aw, jn)
	a = m.M
	bJ = t3
c8:
	if bJ != 0 {
		goto c9
	}
	bU = 250
	bV = 0
	bW = aw
	goto m
c7:
	t4 = m.Env.PyObject_GetAttr(m, aw, jn)
	a = m.M
	bJ = t4
	goto c8
c9:
	jp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jp {
		goto aL
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jq
	if jq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jr
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t6
	bK = Fn8157(m, bJ, b+52, -2147483647, jr)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < js {
		goto aM
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jt
	if jt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aM:
	if bK == 0 {
		g = b
		h = V
		i = 250
		goto b
	}
	ju = 0
	jv = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[102])))
	t8 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[206])))
	t9 = m.Env.PyDict_SetItem(m, t7, t8, bK)
	a = m.M
	if !(ju <= t9) {
		R = 250
		S = bK
		T = ju
		goto g
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jw {
		goto aN
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jx
	if jx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aN:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		g = b
		h = V
		i = 251
		goto b
	}
	jy = 0
	jz = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[102])))
	ub = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[207])))
	uc = m.Env.PyDict_SetItem(m, ua, ub, bL)
	a = m.M
	if !(jy <= uc) {
		R = 251
		S = bL
		T = jy
		goto g
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jA {
		goto aO
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jB
	if jB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		g = b
		h = V
		i = 252
		goto b
	}
	jC = 0
	jD = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[102])))
	ue = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[208])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bM)
	a = m.M
	if !(jC <= uf) {
		R = 252
		S = bM
		T = jC
		goto g
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jE {
		goto aP
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jF
	if jF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aP:
	dY = 0
	cf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[209])))
	uh = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[152])))
	ui = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[102])))
	uj = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[210])))
	aW = Fn8158(m, cf+838944, dY, ug, dY, uh, ui, uj)
	a = m.M
	if aW == 0 {
		g = b
		h = V
		i = 255
		goto b
	}
	uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	jG = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[102])))
	um = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[209])))
	un = m.Env.PyDict_SetItem(m, ul, um, aW)
	a = m.M
	if !(0 <= un) {
		R = 255
		S = aW
		T = dY
		goto g
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jH {
		goto aQ
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jI
	if jI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	bN = 0
	cg = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[211])))
	up = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[152])))
	uq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[102])))
	ur = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[212])))
	aX = Fn8158(m, cg+838960, bN, uo, bN, up, uq, ur)
	a = m.M
	if aX == 0 {
		g = b
		h = V
		i = 259
		goto b
	}
	us = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	jJ = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[102])))
	uu = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[211])))
	uv = m.Env.PyDict_SetItem(m, ut, uu, aX)
	a = m.M
	if !(0 <= uv) {
		jK = 0
		w = 259
		x = jK
		y = aX
		z = jK
		A = bN
		goto f
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto aR
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aR:
	uw = m.G20
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ux
	F = 1
	E = m.Env.PyTuple_FromArray(m, b+48, F)
	a = m.M
	if E == 0 {
		g = b
		h = F
		i = 263
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jN {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jN + 1
da:
	cU = 263
	G = Fn8161(m, E)
	a = m.M
	if G == 0 {
		w = cU
		x = E
		y = E
		z = 0
		A = bN
		goto f
	}
	jO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jO {
		goto aS
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jP
	if jP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	U = Fn8162(m, G)
	a = m.M
	if U == 0 {
		w = cU
		x = 0
		y = E
		z = G
		A = bN
		goto f
	}
	dZ = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[213])))
	uy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[152])))
	uz = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[214])))
	J = Fn8159(m, U, G, jQ, jQ, uy, uz)
	a = m.M
	if J == 0 {
		w = cU
		x = U
		y = E
		z = G
		A = bN
		goto f
	}
	if G == E {
		goto db
	}
	uA = m.G1
	uB = m.Env.PyDict_SetItemString(m, J, uA+89022, E)
	a = m.M
	if !(0 <= uB) {
		w = cU
		x = U
		y = E
		z = G
		A = J
		goto f
	}
db:
	jR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jR {
		goto aT
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jS
	if jS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	ac = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ac == 0 {
		c = 263
		d = U
		e = G
		f = J
		goto a
	}
	ch = m.G1
	jT = 0
	uC = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[215])))
	uD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[152])))
	uE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[102])))
	uF = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[216])))
	ad = Fn8158(m, ch+838976, jT, uC, jT, uD, uE, uF)
	a = m.M
	if ad == 0 {
		w = 266
		x = U
		y = ac
		z = G
		A = J
		goto f
	}
	uG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	uH = m.Env.PyList_Append(m, ac, ad)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uJ = m.G9
	uK = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[158])))
	if uI != uJ {
		goto dc
	}
	uL = m.Env.PyDict_SetItem(m, J, jU, ad)
	a = m.M
	jV = uL
dd:
	if 0 <= jV {
		goto de
	}
	H = ad
	K = 266
	L = U
	N = ac
	O = G
	P = J
	goto h
dc:
	uM = m.Env.PyObject_SetItem(m, J, jU, ad)
	a = m.M
	jV = uM
	goto dd
de:
	jW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jW {
		goto aU
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jX
	if jX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[213])))
	ax = Fn8160(m, U, uO, G, J)
	a = m.M
	if ax == 0 {
		w = 263
		x = U
		y = ac
		z = G
		A = J
		goto f
	}
	uP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	Fn8163(m, ac, ax)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jY {
		goto aV
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jZ
	if jZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	j0 = 0
	j1 = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[102])))
	uR = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[213])))
	uS = m.Env.PyDict_SetItem(m, uQ, uR, ax)
	a = m.M
	if !(j0 <= uS) {
		H = ax
		K = 263
		L = U
		N = j0
		O = G
		P = J
		goto h
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j2 {
		goto aW
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j3
	if j3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	j4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j4 {
		goto aX
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j5
	if j5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	j6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j6 {
		goto aY
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j7
	if j7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aY:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto aZ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	ka = 0
	ci = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[217])))
	uU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[152])))
	uV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[102])))
	uW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[218])))
	aY = Fn8158(m, ci+838992, 8, uT, ka, uU, uV, uW)
	a = m.M
	if aY == 0 {
		g = b
		h = F
		i = 271
		goto b
	}
	uX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	kb = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[102])))
	uZ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[217])))
	u0 = m.Env.PyDict_SetItem(m, uY, uZ, aY)
	a = m.M
	if !(0 <= u0) {
		c = 271
		d = ka
		e = aY
		f = 0
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kc {
		goto a0
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kd
	if kd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a0:
	cj = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[219])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[152])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[102])))
	u4 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[220])))
	ay = Fn8158(m, cj+839008, 8, u1, 0, u2, u3, u4)
	a = m.M
	if ay == 0 {
		g = b
		h = F
		i = 281
		goto b
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	u6 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = d0
	ke = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ke {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ke + 1
df:
	kf = 0
	kg = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[102])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[219])))
	u9 = m.Env.PyDict_SetItem(m, u7, u8, ay)
	a = m.M
	if !(kf <= u9) {
		c = 281
		d = kf
		e = ay
		f = 0
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kh {
		goto a1
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ki
	if ki != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a1:
	d1 = 0
	ck = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[222])))
	vb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[152])))
	vc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
	vd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[223])))
	aZ = Fn8158(m, ck+839024, d1, va, d1, vb, vc, vd)
	a = m.M
	if aZ == 0 {
		g = b
		h = F
		i = 290
		goto b
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	kj = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[102])))
	vg = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[222])))
	vh = m.Env.PyDict_SetItem(m, vf, vg, aZ)
	a = m.M
	if !(0 <= vh) {
		c = 290
		d = d1
		e = aZ
		f = 0
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kk {
		goto a2
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kl
	if kl != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	d2 = 0
	cl = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[224])))
	vj = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[152])))
	vk = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	vl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[225])))
	a0 = Fn8158(m, cl+839040, d2, vi, d2, vj, vk, vl)
	a = m.M
	if a0 == 0 {
		g = b
		h = F
		i = 300
		goto b
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	km = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[102])))
	vo = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[224])))
	vp = m.Env.PyDict_SetItem(m, vn, vo, a0)
	a = m.M
	if !(0 <= vp) {
		c = 300
		d = d2
		e = a0
		f = 0
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kn {
		goto a3
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ko
	if ko != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a3:
	d3 = 0
	cm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[226])))
	vr = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[152])))
	vs = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	vt = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[227])))
	a1 = Fn8158(m, cm+839056, d3, vq, d3, vr, vs, vt)
	a = m.M
	if a1 == 0 {
		g = b
		h = F
		i = 344
		goto b
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kp = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[102])))
	vw = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[226])))
	vx = m.Env.PyDict_SetItem(m, vv, vw, a1)
	a = m.M
	if !(0 <= vx) {
		c = 344
		d = d3
		e = a1
		f = 0
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kq {
		goto a4
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kr
	if kr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	d4 = 0
	cn = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[228])))
	vz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[152])))
	vA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[102])))
	vB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[229])))
	a2 = Fn8158(m, cn+839072, d4, vy, d4, vz, vA, vB)
	a = m.M
	if a2 == 0 {
		g = b
		h = F
		i = 365
		goto b
	}
	vC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	ks = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[102])))
	vE = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[228])))
	vF = m.Env.PyDict_SetItem(m, vD, vE, a2)
	a = m.M
	if !(0 <= vF) {
		c = 365
		d = d4
		e = a2
		f = 0
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kt {
		goto a5
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ku
	if ku != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a5:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		g = b
		h = F
		i = 383
		goto b
	}
	kv = 0
	a3 = 383
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[230])))
	vI = m.G33
	vJ = m.Env.PyDict_SetItem(m, v, vH, vI)
	a = m.M
	if !(kv <= vJ) {
		c = a3
		d = kv
		e = v
		f = 0
		goto a
	}
	kw = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[231])))
	vM = m.G27
	vN = m.Env.PyDict_SetItem(m, v, vL, vM)
	a = m.M
	if !(kw <= vN) {
		c = a3
		d = kw
		e = v
		f = 0
		goto a
	}
	kx = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[232])))
	vQ = m.G25
	vR = m.Env.PyDict_SetItem(m, v, vP, vQ)
	a = m.M
	if !(kx <= vR) {
		c = a3
		d = kx
		e = v
		f = 0
		goto a
	}
	d5 = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[233])))
	vU = m.G58
	vV = m.Env.PyDict_SetItem(m, v, vT, vU)
	a = m.M
	if !(d5 <= vV) {
		c = a3
		d = d5
		e = v
		f = 0
		goto a
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[234])))
	bO = Fn8156(m, vX)
	a = m.M
	if bO == 0 {
		c = a3
		d = d5
		e = v
		f = 0
		goto a
	}
	ky = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[235])))
	v0 = m.Env.PyDict_SetItem(m, v, vZ, bO)
	a = m.M
	if !(ky <= v0) {
		c = a3
		d = bO
		e = v
		f = ky
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kz {
		goto a6
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kA
	if kA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a6:
	kB = 0
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[144])))
	az = Fn8156(m, v2)
	a = m.M
	if az == 0 {
		c = 384
		d = 0
		e = v
		f = kB
		goto a
	}
	v3 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[236])))
	v4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(v4)+72))
	if kD == 0 {
		goto dg
	}
	v5 = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, az, kC)
	a = m.M
	a4 = v5
dh:
	if a4 != 0 {
		goto di
	}
	c = 384
	d = az
	e = v
	f = kB
	goto a
dg:
	v6 = m.Env.PyObject_GetAttr(m, az, kC)
	a = m.M
	a4 = v6
	goto dh
di:
	kE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kE {
		goto a7
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kF
	if kF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	kG = 0
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[237])))
	v9 = m.Env.PyDict_SetItem(m, v, v8, a4)
	a = m.M
	if !(kG <= v9) {
		c = a3
		d = kG
		e = v
		f = a4
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kH {
		goto a8
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kI
	if kI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a8:
	cV = 0
	kJ = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[102])))
	wb = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[238])))
	wc = m.Env.PyDict_SetItem(m, wa, wb, v)
	a = m.M
	if !(cV <= wc) {
		c = 382
		d = cV
		e = v
		f = 0
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kK {
		goto a9
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kL
	if kL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		g = b
		h = F
		i = 387
		goto b
	}
	X = 387
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[138])))
	aA = Fn8156(m, we)
	a = m.M
	if aA == 0 {
		c = X
		d = cV
		e = r
		f = 0
		goto a
	}
	wf = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[239])))
	wg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(wg)+72))
	if kN == 0 {
		goto dj
	}
	wh = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, aA, kM)
	a = m.M
	a5 = wh
dk:
	if a5 == 0 {
		c = X
		d = cV
		e = r
		f = aA
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kO {
		goto ba
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kP
	if kP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ba:
	kQ = 0
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[240])))
	wl = m.Env.PyDict_SetItem(m, r, wk, a5)
	a = m.M
	if kQ <= wl {
		goto dl
	}
	c = X
	d = a5
	e = r
	f = kQ
	goto a
dj:
	wi = m.Env.PyObject_GetAttr(m, aA, kM)
	a = m.M
	a5 = wi
	goto dk
dl:
	kR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kR {
		goto bb
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kS
	if kS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bb:
	kT = 0
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[138])))
	aB = Fn8156(m, wn)
	a = m.M
	if aB == 0 {
		c = X
		d = 0
		e = r
		f = kT
		goto a
	}
	wo = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[241])))
	wp = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(wp)+72))
	if kV == 0 {
		goto dm
	}
	wq = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, aB, kU)
	a = m.M
	a6 = wq
dn:
	if a6 == 0 {
		c = X
		d = aB
		e = r
		f = kT
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kW {
		goto bc
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kX
	if kX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bc:
	kY = 0
	ws = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[242])))
	wu = m.Env.PyDict_SetItem(m, r, wt, a6)
	a = m.M
	if kY <= wu {
		goto do
	}
	c = X
	d = kY
	e = r
	f = a6
	goto a
dm:
	wr = m.Env.PyObject_GetAttr(m, aB, kU)
	a = m.M
	a6 = wr
	goto dn
do:
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kZ {
		goto bd
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k0
	if k0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	k1 = 0
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[138])))
	aC = Fn8156(m, ww)
	a = m.M
	if aC == 0 {
		c = X
		d = k1
		e = r
		f = 0
		goto a
	}
	wx = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[243])))
	wy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(wy)+72))
	if k3 == 0 {
		goto dp
	}
	wz = m.T0[k3].(func(*base.Module, int32, int32) int32)(m, aC, k2)
	a = m.M
	a7 = wz
dq:
	if a7 == 0 {
		c = X
		d = k1
		e = r
		f = aC
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < k4 {
		goto be
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = k5
	if k5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
be:
	k6 = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[244])))
	wD = m.Env.PyDict_SetItem(m, r, wC, a7)
	a = m.M
	if k6 <= wD {
		goto dr
	}
	c = X
	d = a7
	e = r
	f = k6
	goto a
dp:
	wA = m.Env.PyObject_GetAttr(m, aC, k2)
	a = m.M
	a7 = wA
	goto dq
dr:
	k7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k7 {
		goto bf
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k8
	if k8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bf:
	d6 = 0
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[138])))
	aD = Fn8156(m, wF)
	a = m.M
	if aD == d6 {
		mX = d6
		goto K
	}
	wG = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[245])))
	wH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	la = *(*int32)(unsafe.Add(a, uint32(wH)+72))
	if la == 0 {
		goto ds
	}
	wI = m.T0[la].(func(*base.Module, int32, int32) int32)(m, aD, k9)
	a = m.M
	a8 = wI
dt:
	if a8 != 0 {
		goto du
	}
	c = 388
	d = aD
	e = r
	f = d6
	goto a
ds:
	wJ = m.Env.PyObject_GetAttr(m, aD, k9)
	a = m.M
	a8 = wJ
	goto dt
du:
	lb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lb {
		goto bg
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lc
	if lc != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bg:
	ld = 0
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[246])))
	wM = m.Env.PyDict_SetItem(m, r, wL, a8)
	a = m.M
	if !(ld <= wM) {
		c = X
		d = ld
		e = r
		f = a8
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < le {
		goto bh
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lf
	if lf != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bh:
	lg = 0
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[138])))
	aE = Fn8156(m, wO)
	a = m.M
	if aE == 0 {
		c = 388
		d = lg
		e = r
		f = 0
		goto a
	}
	wP = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[247])))
	wQ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	li = *(*int32)(unsafe.Add(a, uint32(wQ)+72))
	if li == 0 {
		goto dv
	}
	wR = m.T0[li].(func(*base.Module, int32, int32) int32)(m, aE, lh)
	a = m.M
	a9 = wR
dw:
	if a9 != 0 {
		goto dx
	}
	c = 388
	d = lg
	e = r
	f = aE
	goto a
dv:
	wS = m.Env.PyObject_GetAttr(m, aE, lh)
	a = m.M
	a9 = wS
	goto dw
dx:
	lj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lj {
		goto bi
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lk
	if lk != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bi:
	ll = 0
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[248])))
	wV = m.Env.PyDict_SetItem(m, r, wU, a9)
	a = m.M
	if !(ll <= wV) {
		c = X
		d = a9
		e = r
		f = ll
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lm {
		goto bj
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ln
	if ln != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bj:
	d7 = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[138])))
	aF = Fn8156(m, wX)
	a = m.M
	if aF == d7 {
		mX = d7
		goto K
	}
	wY = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[249])))
	wZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(wZ)+72))
	if lp == 0 {
		goto dy
	}
	w0 = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, aF, lo)
	a = m.M
	ba = w0
dz:
	if ba != 0 {
		goto dA
	}
	c = 388
	d = aF
	e = r
	f = d7
	goto a
dy:
	w1 = m.Env.PyObject_GetAttr(m, aF, lo)
	a = m.M
	ba = w1
	goto dz
dA:
	lq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lq {
		goto bk
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lr
	if lr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bk:
	ls = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[250])))
	w4 = m.Env.PyDict_SetItem(m, r, w3, ba)
	a = m.M
	if !(ls <= w4) {
		c = X
		d = ls
		e = r
		f = ba
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lt {
		goto bl
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lu
	if lu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bl:
	lv = 0
	lw = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[102])))
	w6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[251])))
	w7 = m.Env.PyDict_SetItem(m, w5, w6, r)
	a = m.M
	if !(lv <= w7) {
		c = 386
		d = lv
		e = r
		f = 0
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lx {
		goto bm
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ly
	if ly != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	d8 = 0
	d9 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[105])))
	lz = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[252])))
	w9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[152])))
	j = Fn8159(m, d8, w8, lz, lz, w9, d8)
	a = m.M
	if j == 0 {
		g = b
		h = F
		i = 392
		goto b
	}
	lA = 393
	co = m.G1
	lB = 0
	xa = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[253])))
	xb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[152])))
	xc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	xd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[254])))
	aG = Fn8158(m, co+839088, lB, xa, lB, xb, xc, xd)
	a = m.M
	if aG == 0 {
		c = lA
		d = d8
		e = j
		f = 0
		goto a
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xg = m.G9
	xh = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[158])))
	if xf != xg {
		goto dB
	}
	xi = m.Env.PyDict_SetItem(m, j, lC, aG)
	a = m.M
	lD = xi
dC:
	lE = 0
	if lD < lE {
		c = lA
		d = lE
		e = j
		f = aG
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lF {
		goto bn
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lG
	if lG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bn:
	ea = 0
	lH = 398
	cp = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[255])))
	xl = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[152])))
	xm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[102])))
	xn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[256])))
	aH = Fn8158(m, cp+839104, ea, xk, ea, xl, xm, xn)
	a = m.M
	if aH != 0 {
		goto dD
	}
	c = lH
	d = ea
	e = j
	f = 0
	goto a
dB:
	xj = m.Env.PyObject_SetItem(m, j, lC, aG)
	a = m.M
	lD = xj
	goto dC
dD:
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xq = m.G9
	xr = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[257])))
	if xp != xq {
		goto dE
	}
	xs = m.Env.PyDict_SetItem(m, j, lI, aH)
	a = m.M
	lJ = xs
dF:
	lK = 0
	if lJ < lK {
		c = lH
		d = lK
		e = j
		f = aH
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lL {
		goto bo
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lM
	if lM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bo:
	eb = 0
	lN = 404
	cq = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[258])))
	xv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[152])))
	xw = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	xx = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[259])))
	aI = Fn8158(m, cq+839120, eb, xu, eb, xv, xw, xx)
	a = m.M
	if aI != 0 {
		goto dG
	}
	c = lN
	d = eb
	e = j
	f = 0
	goto a
dE:
	xt = m.Env.PyObject_SetItem(m, j, lI, aH)
	a = m.M
	lJ = xt
	goto dF
dG:
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	xz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xA = m.G9
	xB = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[260])))
	if xz != xA {
		goto dH
	}
	xC = m.Env.PyDict_SetItem(m, j, lO, aI)
	a = m.M
	lP = xC
dI:
	lQ = 0
	if lP < lQ {
		c = lN
		d = lQ
		e = j
		f = aI
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lR {
		goto bp
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lS
	if lS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bp:
	ec = 0
	lT = 418
	cr = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[261])))
	xF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[152])))
	xG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[102])))
	xH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[262])))
	aJ = Fn8158(m, cr+839136, ec, xE, ec, xF, xG, xH)
	a = m.M
	if aJ != 0 {
		goto dJ
	}
	c = lT
	d = ec
	e = j
	f = 0
	goto a
dH:
	xD = m.Env.PyObject_SetItem(m, j, lO, aI)
	a = m.M
	lP = xD
	goto dI
dJ:
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xK = m.G9
	xL = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[263])))
	if xJ != xK {
		goto dK
	}
	xM = m.Env.PyDict_SetItem(m, j, lU, aJ)
	a = m.M
	lV = xM
dL:
	lW = 0
	if lV < lW {
		c = lT
		d = lW
		e = j
		f = aJ
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lX {
		goto bq
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lY
	if lY != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bq:
	ed = 0
	lZ = 425
	cs = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[264])))
	xP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[152])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[102])))
	xR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[265])))
	aK = Fn8158(m, cs+839152, ed, xO, ed, xP, xQ, xR)
	a = m.M
	if aK != 0 {
		goto dM
	}
	c = lZ
	d = ed
	e = j
	f = 0
	goto a
dK:
	xN = m.Env.PyObject_SetItem(m, j, lU, aJ)
	a = m.M
	lV = xN
	goto dL
dM:
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xU = m.G9
	xV = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[266])))
	if xT != xU {
		goto dN
	}
	xW = m.Env.PyDict_SetItem(m, j, l1, aK)
	a = m.M
	l2 = xW
dO:
	l3 = 0
	if l2 < l3 {
		c = lZ
		d = l3
		e = j
		f = aK
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < l4 {
		goto br
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = l5
	if l5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
br:
	ee = 0
	l6 = 439
	ct = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[267])))
	xZ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[152])))
	x0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[102])))
	x1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[268])))
	aL = Fn8158(m, ct+839168, ee, xY, ee, xZ, x0, x1)
	a = m.M
	if aL != 0 {
		goto dP
	}
	c = l6
	d = ee
	e = j
	f = 0
	goto a
dN:
	xX = m.Env.PyObject_SetItem(m, j, l1, aK)
	a = m.M
	l2 = xX
	goto dO
dP:
	x2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x4 = m.G9
	x5 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[269])))
	if x3 != x4 {
		goto dQ
	}
	x6 = m.Env.PyDict_SetItem(m, j, l7, aL)
	a = m.M
	l8 = x6
dR:
	l9 = 0
	if l8 < l9 {
		c = l6
		d = l9
		e = j
		f = aL
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ma {
		goto bs
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mb
	if mb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bs:
	ef = 0
	mc = 456
	cu = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[270])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[152])))
	ya = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	yb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[271])))
	aM = Fn8158(m, cu+839184, ef, x8, ef, x9, ya, yb)
	a = m.M
	if aM != 0 {
		goto dS
	}
	c = mc
	d = ef
	e = j
	f = 0
	goto a
dQ:
	x7 = m.Env.PyObject_SetItem(m, j, l7, aL)
	a = m.M
	l8 = x7
	goto dR
dS:
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ye = m.G9
	yf = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[272])))
	if yd != ye {
		goto dT
	}
	yg = m.Env.PyDict_SetItem(m, j, md, aM)
	a = m.M
	me = yg
dU:
	mf = 0
	if me < mf {
		c = mc
		d = mf
		e = j
		f = aM
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mg {
		goto bt
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mh
	if mh != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bt:
	eg = 0
	mi = 488
	cv = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[273])))
	yj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[152])))
	yk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[102])))
	yl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[274])))
	aN = Fn8158(m, cv+839200, eg, yi, eg, yj, yk, yl)
	a = m.M
	if aN != 0 {
		goto dV
	}
	c = mi
	d = eg
	e = j
	f = 0
	goto a
dT:
	yh = m.Env.PyObject_SetItem(m, j, md, aM)
	a = m.M
	me = yh
	goto dU
dV:
	ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yo = m.G9
	yp = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[275])))
	if yn != yo {
		goto dW
	}
	yq = m.Env.PyDict_SetItem(m, j, mj, aN)
	a = m.M
	mk = yq
dX:
	ml = 0
	if mk < ml {
		c = mi
		d = ml
		e = j
		f = aN
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mm {
		goto bu
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mn
	if mn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bu:
	mo = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[105])))
	yt = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[252])))
	mp = 392
	yu = m.G8
	bb = Fn8160(m, yu, yt, ys, j)
	a = m.M
	if bb != 0 {
		goto dY
	}
	mq = 0
	c = mp
	d = mq
	e = j
	f = mq
	goto a
dW:
	yr = m.Env.PyObject_SetItem(m, j, mj, aN)
	a = m.M
	mk = yr
	goto dX
dY:
	yv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mr = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[102])))
	yx = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[252])))
	yy = m.Env.PyDict_SetItem(m, yw, yx, bb)
	a = m.M
	if !(0 <= yy) {
		c = mp
		d = 0
		e = j
		f = bb
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ms {
		goto bv
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mt
	if mt != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bv:
	mu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mu {
		goto bw
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mv
	if mv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bw:
	mw = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[102])))
	yA = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[276])))
	yB = m.G5
	yC = m.Env.PyDict_SetItem(m, yz, yA, yB)
	a = m.M
	if !(0 <= yC) {
		g = b
		h = F
		i = 516
		goto b
	}
	cw = m.G1
	mx = 0
	yD = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[275])))
	yE = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[152])))
	yF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[102])))
	yG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[277])))
	bc = Fn8158(m, cw+839216, mx, yD, mx, yE, yF, yG)
	a = m.M
	if bc == 0 {
		g = b
		h = F
		i = 519
		goto b
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	my = 0
	mz = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[102])))
	yJ = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[275])))
	yK = m.Env.PyDict_SetItem(m, yI, yJ, bc)
	a = m.M
	if !(my <= yK) {
		c = 519
		d = my
		e = bc
		f = 0
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mA {
		goto bx
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mB
	if mB != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bx:
	eh = 0
	cx = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[278])))
	yM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[152])))
	yN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[102])))
	yO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[279])))
	bd = Fn8158(m, cx+839232, eh, yL, eh, yM, yN, yO)
	a = m.M
	if bd == 0 {
		g = b
		h = F
		i = 530
		goto b
	}
	yP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mC = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[102])))
	yR = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[278])))
	yS = m.Env.PyDict_SetItem(m, yQ, yR, bd)
	a = m.M
	if !(0 <= yS) {
		c = 530
		d = eh
		e = bd
		f = 0
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mD {
		goto by
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mE
	if mE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
by:
	mF = 543
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[179])))
	cy = Fn8156(m, yU)
	a = m.M
	if cy == 0 {
		g = b
		h = F
		i = mF
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cW = Fn8157(m, cy, b+52, -2147483648, 0)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mG {
		goto bz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mH
	if mH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bz:
	if cW == 0 {
		g = b
		h = F
		i = mF
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mI {
		goto bA
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mJ
	if mJ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bA:
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		goto c
	}
	mK = 0
	mL = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[102])))
	yW = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[280])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, bP)
	a = m.M
	if !(mK <= yX) {
		c = 1
		d = mK
		e = bP
		f = 0
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mM {
		ae = b
		goto i
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mN
	if mN != 0 {
		ae = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	ae = b
	goto i
bF:
	y5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y5 != 0 {
		ae = g
		goto i
	}
	y6 = m.G1
	y7 = m.G3
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	m.Env.PyErr_SetString(m, y8, y6+8422)
	a = m.M
	ae = g
	goto i
bH:
	nj = 0
	goto bI
}
