//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
}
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
	Fn780(m, rJ+7870, aZ, rJ+2244)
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
	hA = 29060
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hz + hA
	sI = m.G34
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, hz+55889, b+256)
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
	sC = m.Env.PyErr_Format(m, sB, sz+106887, b+224)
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
	hn = 29060
em:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm + hn
	sD = m.G34
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hm+55889, b+240)
	a = m.M
	cc = ew
	goto m
el:
	hn = 107423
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
	hA = 107423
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
	Fn780(m, iA+7870, a7, iA+2244)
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
	tI = m.Env.PyErr_Format(m, tH, tF+106887, b+128)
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
	jb = 29060
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja + jb
	tL = m.G34
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ja+55889, b+144)
	a = m.M
	tO = m.G5
	bq = k
	br = eU
	bs = ba
	bt = 0
	bu = tO
	goto i
fp:
	jb = 107423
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
	lS = 29060
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lR + lS
	vV = m.G34
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lR+55889, b+208)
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
	u4 = m.Env.PyErr_Format(m, u3, u1+106887, b+176)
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
	kD = 29060
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kC + kD
	u7 = m.G34
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_Format(m, u8, kC+55889, b+192)
	a = m.M
	va = m.G5
	bQ = e6
	bR = bn
	bS = l
	bT = va
	goto k
f9:
	kD = 107423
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
	lS = 107423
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
	wI = m.Env.PyErr_Format(m, wH, wF+106887, b+80)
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
	m7 = 29060
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6 + m7
	wJ = m.G34
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, m6+55889, b+96)
	a = m.M
	dH = fq
	goto H
gN:
	m7 = 107423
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
	ox = 29060
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ow + ox
	xo = m.G34
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, ow+55889, b+112)
	a = m.M
	cO = bd
	cP = cH
	cQ = fB
	goto q
g3:
	ox = 107423
	goto g4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oH
	oK = m.G1
	if bb != 0 {
		goto g5
	}
	oL = 29060
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oK + oL
	xt = m.G34
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_Format(m, xu, oK+55889, b+160)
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
	oL = 107423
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
	y2 = m.Env.PyErr_Format(m, y1, yZ+71830, b)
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
	pW = 29060
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pV + pW
	x0 = m.G34
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_Format(m, x1, pV+55889, b+48)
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
	xU = m.Env.PyErr_Format(m, xT, xR+106887, b+16)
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
	pJ = 29060
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI + pJ
	xV = m.G34
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, pI+55889, b+32)
	a = m.M
	aq = fU
	ar = bg
	goto c
hL:
	pJ = 107423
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
	pW = 107423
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
func Fn2162(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, sX, b, sY, sZ, s0, i3, w, s1, i4, s2, i5, s3, s4, ab, fP int32
	var ej, i6, s5, s6, i7, ek, s7, i8, t, i9, s8, el, em, en, eo, ja int32
	var jb, cM, ep, A, fQ, S, T, bH, s9, ta, jc, tb, fR, jd, fS, je int32
	var fT, jf, eq, fU, jg, tc, td, te, jh, ji, jj, jk, jl, jm, an, jn int32
	var jo, tf, tg, jp, jq, cN, jr, th, js, fV, jt, ju, cO, ti, tj, tk int32
	var tl, fW, jv, jw, tm, tn, to, cP, jx, fX, jy, jz, fY, jA, cQ, cR int32
	var fZ, jB, jC, f0, jD, jE, f1, jF, tp, f2, b9, tq, cS, jG, f3, jH int32
	var jI, f4, tr, jJ, jK, ts, tt, tu, tv, tw, tx, f5, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, bI, x, cT, jU, jV, jW, jX, jY, jZ, j0, ty int32
	var f6, tz, cU, j1, j2, tA, tB, tC, j3, f7, bJ, tD, j4, tE, j5, tF int32
	var tG, f8, ca, f9, j6, j7, tH, tI, j8, ga, cV, gb, tJ, tK, gc, cW int32
	var j9, ka, gd, ge, gf, kb, kc, aS, er, es, tL, tM, kd, ke, kf, kg int32
	var gg, kh, ki, cb, tN, tO, tP, kj, kk, ao, tQ, tR, kl, tS, gh, tT int32
	var tU, km, kn, ko, tV, gi, tW, cX, kp, kq, tX, tY, tZ, gj, gk, bK int32
	var t0, kr, t1, ks, t2, t3, gl, kt, ku, kv, gm, t4, t5, gn, cY, kw int32
	var kx, gp, gq, gr, ky, kz, aT, et, eu, t6, ac, kA, kB, gs, kC, kD int32
	var gt, kE, t7, t8, t9, ua, kF, kG, kH, kI, kJ, kK, cZ, kL, ub, kM int32
	var uc, ud, gu, ue, uf, kN, c, kO, kP, ug, uh, gv, kQ, kR, ui, aU int32
	var kS, gw, kT, uj, uk, kU, kV, ev, ul, kW, kX, gx, B, gy, kY, kZ int32
	var k0, bL, n, h, k, C, D, l, bM, um, un, k1, uo, gz, k2, gA int32
	var k3, k4, gB, ew, gC, k5, up, uq, ur, k6, k7, k8, e, us, gD, k9 int32
	var ut, uu, gE, la, uv, ex, uw, lb, ey, c0, gF, c1, gG, gH, gI, lc int32
	var gJ, ld, gK, d, gL, ux, aV, le, lf, lg, lh, li, lj, lk, uy, uz int32
	var c2, gM, ll, lm, ln, uA, uB, uC, uD, uE, uF, uG, uH, lo, lp, uI int32
	var cc, aW, lq, lr, gN, gO, U, uJ, uK, ls, c3, aX, uL, uM, uN, uO int32
	var lt, lu, uP, ez, lv, lw, lx, ly, uQ, uR, lz, gP, uS, lA, lB, uT int32
	var uU, uV, uW, uX, uY, uZ, u0, lC, lD, u1, ad, lE, lF, lG, lH, u2 int32
	var u3, u4, u5, aY, gQ, lI, lJ, eA, lK, lL, lM, u6, cd, u7, u8, u9 int32
	var lN, lO, va, eB, lP, lQ, lR, lS, vb, vc, lT, gR, vd, lU, lV, ve int32
	var vf, vg, vh, vi, vj, vk, vl, lW, lX, vm, E, gS, lY, lZ, l1, l2 int32
	var vn, vo, vp, vq, aZ, l3, l4, gT, V, l5, l6, l7, l8, vr, vs, l9 int32
	var ma, gU, mb, mc, md, vt, a0, c4, vu, vv, vw, vx, me, mf, vy, eC int32
	var mg, mh, mi, mj, vz, vA, mk, gV, vB, ml, mm, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, mn, mo, vK, W, mp, mq, eD, mr, vL, vM, gW, ms, mt int32
	var mu, gX, vN, F, G, eE, eF, mv, mw, mx, my, mz, gY, eG, ce, gZ int32
	var vO, vP, bN, mA, mB, mC, g0, vQ, cf, H, mD, mE, mF, i, g1, mG int32
	var mH, vR, g2, c5, bO, bP, bQ, p, mI, g3, bR, vS, I, mJ, mK, vT int32
	var vU, mL, mM, g4, mN, vV, g5, g6, mO, vW, mP, g7, mQ, mR, c6, vX int32
	var vY, vZ, v0, g8, mS, mT, mU, v1, v2, v3, g9, mV, ha, mW, hb, mX int32
	var hc, mY, hd, he, mZ, m0, eH, J, hf, m1, m2, m3, v4, eI, m4, v5 int32
	var m5, v6, v7, c7, m6, v8, v9, m7, m8, m9, q, u, na, nb, nc, f int32
	var nd, ne, nf, ng, nh, wa, hg, ni, nj, wb, nk, wc, hh, nl, wd, hi int32
	var we, wf, hj, nm, nn, wg, no, wh, wi, wj, c8, hk, np, nq, wk, nr int32
	var wl, wm, wn, wo, wp, ns, wq, nt, wr, c9, nu, nv, ws, nw, nx, wt int32
	var wu, a1, hl, hm, wv, ny, ww, nz, wx, wy, hn, nA, nB, eJ, nC, wz int32
	var wA, wB, ho, nD, nE, hp, cg, hq, hr, nF, wC, hs, nG, wD, ht, wE int32
	var hu, nH, nI, wF, nJ, wG, wH, wI, da, hv, nK, nL, wJ, nM, wK, wL int32
	var wM, wN, wO, nN, wP, nO, wQ, db, nP, nQ, wR, nR, nS, hw, nT, eK int32
	var wS, wT, nU, wU, wV, ch, nV, wW, wX, wY, eL, wZ, nW, w0, hx, hy int32
	var nX, nY, hz, w1, w2, hA, nZ, hB, n0, n1, w3, n2, n3, eM, ci, w4 int32
	var w5, a2, w6, w7, n4, w8, n5, w9, xa, ap, n6, n7, n8, xb, n9, xc int32
	var xd, oa, xe, xf, ob, oc, eN, bS, hC, hD, od, oe, xg, hE, of, xh int32
	var hF, xi, hG, og, oh, hH, xj, xk, xl, hI, xm, xn, hJ, hK, eO, xo int32
	var xp, xq, hL, oi, oj, ok, ol, hM, hN, om, on, a3, a4, hO, hP, xr int32
	var bT, xs, dc, hQ, oo, eP, op, oq, xt, xu, a5, xv, or, xw, os, xx int32
	var xy, cj, ot, ou, xz, xA, ov, ow, xB, xC, dd, hR, de, xD, a6, xE int32
	var xF, hS, hT, ox, oy, oz, oA, oB, oC, hU, df, xG, xH, dg, oD, oE int32
	var dh, oF, oG, oH, ae, af, ag, xI, xJ, xK, hV, oI, oJ, hW, oK, oL int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, eQ, eR, h7, eS, oM, xL int32
	var xM, eT, a7, a8, eU, h8, a9, oN, h9, L, eV, xN, eW, xO, xP, ia int32
	var oO, oP, xQ, oQ, oR, oS, v, eX, eY, oT, r, ib, xR, X, oU, oV int32
	var xS, xT, oW, oX, ic, oY, xU, oZ, id, o0, o1, di, xV, xW, xX, xY int32
	var ie, o2, o3, o4, xZ, x0, x1, ig, o5, ih, o6, ii, o7, o8, eZ, N int32
	var ij, o9, pa, ik, x2, il, im, pb, pc, pd, pe, in, x3, x4, x5, pf int32
	var pg, bU, ph, s, x6, x7, e0, x8, x9, ya, yb, pi, pj, pk, o, yc int32
	var pl, yd, pm, ye, pn, yf, po, pp, pq, e1, pr, io, ps, pt, yg, ip int32
	var pu, yh, iq, yi, ir, pv, pw, px, py, pz, pA, pB, pC, yj, yk, yl int32
	var is, it, ym, iu, iv, yn, iw, pD, pE, ix, pF, yo, iy, pG, pH, yp int32
	var pI, pJ, yq, iz, pK, pL, pM, pN, yr, ys, yt, bV, bW, bX, bY, bZ int32
	var ba, bb, pO, yu, yv, b0, e2, e3, b1, iA, pP, bc, pQ, pR, yw, pS int32
	var pT, pU, pV, ck, cl, iB, iC, pW, pX, pY, yx, yy, yz, yA, yB, cm int32
	var cn, dj, dk, dl, dm, dn, do, pZ, p0, ah, ai, e4, e5, e6, bd, p1 int32
	var be, p2, p3, p4, p5, yC, iD, yD, dp, p6, p7, yE, yF, yG, p8, iE int32
	var b2, yH, p9, yI, qa, yJ, yK, iF, qb, qc, qd, qe, iG, yL, yM, iH int32
	var dq, qf, qg, iI, iJ, iK, qh, qi, bf, e7, e8, yN, yO, qj, qk, iL int32
	var ql, qm, qn, j, qo, qp, qq, yP, yQ, yR, iM, qr, qs, bg, aq, aj int32
	var qt, bh, qu, qv, qw, qx, yS, yT, yU, iN, yV, yW, yX, yY, yZ, y0 int32
	var y1, K, iO, qy, qz, qA, qB, y2, qC, iP, y3, y4, qD, e9, qE, qF int32
	var y5, iQ, qG, O, qH, qI, z, y6, y7, y8, y9, qJ, qK, qL, iR, qM int32
	var qN, za, ar, zb, fa, zc, qO, zd, ze, qP, fb, qQ, zf, zg, iS, qR int32
	var qS, qT, qU, qV, zh, zi, zj, iT, zk, zl, zm, zn, zo, zp, zq, ak int32
	var qW, qX, zr, qY, iU, zs, zt, zu, fc, qZ, q0, q1, q2, bi, q3, q4 int32
	var zv, zw, zx, iV, zy, zz, zA, zB, zC, zD, zE, al, q5, q6, zF, zG int32
	var zH, q7, q8, iW, q9, ra, fd, b3, rb, rc, zI, zJ, zK, iX, zL, zM int32
	var zN, zO, zP, zQ, zR, as, P, rd, re, iY, iZ, rf, zS, i0, rg, zT int32
	var i1, rh, zU, co, ri, fe, rj, zV, zW, i2, rk, rl, Q, rm, R, rn int32
	var ro, ff, fg, fh, fi, fj, Y, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, bj, bk, bl, b4, rp, rq, rr int32
	var rs, rt, ru, rv, rw, rx, ry, fk, rz, rA, rB, rC, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, b5, bm, bn, at, rN, fl, fm, fn, fo, rO int32
	var rP, b6, b7, b8, dJ, rQ, rR, dK, dL, dM, dN, dO, y, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, fp, fq, fr, cL, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, am, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, r1 int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, r2, r3, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, Z, aa, fM, r4, r5 int32
	var r6, r7, fN, r8, r9, sa, sb, fO, sc, sd, se, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, sf int32
	var sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, aQ, aR int32
	var zX, zY, sP, sQ, zZ, z0, sR, sS, z1, z2, sT, sU, z3, z4, sV, sW int64
	var z5, z6, z7, z8 float64
	_, _, _, _, _, _, _, _, _ = tl, to, tu, v0, v3, xY, x1, yt, yB
	g = 0
	sX = m.G0
	b = sX - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[23])))
	s0 = m.Env.PyObject_HasAttrWithError(m, l0, sZ)
	a = m.M
	switch s0 + 1 {
	case 0:
		bo = g
		bp = 80
		bq = g
		br = g
		bs = g
		bt = g
		bu = g
		bv = g
		bw = g
		bx = g
		by = g
		bz = g
		bA = g
		bB = g
		bC = g
		bD = g
		bE = g
		bF = g
		bG = g
		Z = g
		aa = g
		goto g
	case 1:
		goto cG
	default:
	}
	i3 = 0
	w = m.Env.PyList_New(m, i3)
	a = m.M
	if w != 0 {
		goto cH
	}
	bj = i3
	bk = 81
	bl = 0
h:
	b4 = 0
	rp = bj
	rq = bk
	rr = bl
	rs = b4
	rt = b4
	ru = b4
	rv = b4
	rw = b4
	rx = b4
	ry = b4
cI:
	fk = 0
	rz = rp
	rA = rq
	rB = rr
	rC = rs
	rD = rt
	rE = ru
	rF = rv
	rG = rw
	rH = rx
	rI = ry
	rJ = fk
	rK = fk
	rL = fk
	rM = fk
cJ:
	b5 = 0
	bo = rz
	bp = rA
	bq = rB
	br = rC
	bs = rD
	bt = rE
	bu = rF
	bv = rG
	bw = rH
	bx = rI
	by = rJ
	bz = rK
	bA = rL
	bB = rM
	bC = b5
	bD = b5
	bE = b5
	bF = b5
	bG = b5
	Z = b5
	aa = b5
g:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM == 0 {
		goto I
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < r4 {
		goto I
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = r5
	if r5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r6 {
		goto J
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = r7
	if r7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fN == 0 {
		goto K
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < r8 {
		goto K
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = r9
	if r9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
K:
	if aa == 0 {
		goto L
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < sa {
		goto L
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = sb
	if sb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fO == 0 {
		goto M
	}
	sc = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sc {
		goto M
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = sd
	if sd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
M:
	se = m.G1
	Fn2071(m, se+44195, bp, se+2406)
	a = m.M
	dZ = b
	d0 = bo
	d1 = bq
	d2 = br
	d3 = bs
	d4 = bt
	d5 = bu
	d6 = bv
	d7 = bw
	d8 = bx
	d9 = by
	ea = bz
	eb = bA
	ec = bB
	ed = bC
	ee = bD
	ef = bE
	eg = bF
	eh = bG
	ei = 0
cK:
	if d0 == 0 {
		goto N
	}
	sf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < sf {
		goto N
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = sg
	if sg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
N:
	if d1 == 0 {
		goto O
	}
	sh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < sh {
		goto O
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = si
	if si != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
O:
	if d2 == 0 {
		goto P
	}
	sj = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < sj {
		goto P
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = sk
	if sk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
P:
	if d3 == 0 {
		goto Q
	}
	sl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < sl {
		goto Q
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = sm
	if sm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Q:
	if d4 == 0 {
		goto R
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sn {
		goto R
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = so
	if so != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
R:
	if d5 == 0 {
		goto S
	}
	sp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < sp {
		goto S
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	if sq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
S:
	if d6 == 0 {
		goto T
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sr {
		goto T
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ss
	if ss != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
T:
	if d7 == 0 {
		goto U
	}
	st = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < st {
		goto U
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = su
	if su != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
U:
	if d8 == 0 {
		goto V
	}
	sv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < sv {
		goto V
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = sw
	if sw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
V:
	if d9 == 0 {
		goto W
	}
	sx = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sx {
		goto W
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = sy
	if sy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
W:
	if ea == 0 {
		goto X
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sz {
		goto X
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sA
	if sA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
X:
	if eb == 0 {
		goto Y
	}
	sB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sB {
		goto Y
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sC
	if sC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
Y:
	if ec == 0 {
		goto Z
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < sD {
		goto Z
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = sE
	if sE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
Z:
	if ed == 0 {
		goto aa
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < sF {
		goto aa
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = sG
	if sG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aa:
	if ee == 0 {
		goto ab
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < sH {
		goto ab
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = sI
	if sI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ab:
	if ef == 0 {
		goto ac
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sJ {
		goto ac
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sK
	if sK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ac:
	if eg == 0 {
		goto ad
	}
	sL = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < sL {
		goto ad
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = sM
	if sM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ad:
	if eh == 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < sN {
		aQ = dZ
		aR = ei
		goto c
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = sO
	if sO != 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	aQ = dZ
	aR = ei
c:
	m.G0 = aQ + 176
	return aR
i:
	r2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r2 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r3
	if r3 != 0 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bo = au
	bp = av
	bq = aw
	br = ax
	bs = ay
	bt = az
	bu = aA
	bv = aB
	bw = aC
	bx = aD
	by = aE
	bz = aF
	bA = aG
	bB = aH
	bC = aI
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
	Z = aN
	aa = aO
	goto g
x:
	r1 = 0
	au = fs
	av = ft
	aw = fu
	ax = fv
	ay = fw
	az = fx
	aA = fy
	aB = fz
	aC = fA
	aD = fB
	aE = fC
	aF = fD
	aG = fE
	aH = fF
	aI = fG
	aJ = fH
	aK = fI
	aL = fJ
	aM = fK
	aN = r1
	aO = r1
	aP = fL
	goto i
n:
	am = 0
	fs = dP
	ft = dQ
	fu = dR
	fv = dS
	fw = dT
	fx = dU
	fy = dV
	fz = dW
	fA = dX
	fB = am
	fC = am
	fD = am
	fE = am
	fF = am
	fG = am
	fH = am
	fI = am
	fJ = am
	fK = am
	fL = dY
	goto x
aI:
	dP = rS
	dQ = rT
	dR = rU
	dS = rV
	dT = rW
	dU = rX
	dV = rY
	dW = rZ
	dX = 0
	dY = r0
	goto n
y:
	cL = 0
	rS = fp
	rT = fq
	rU = cL
	rV = cL
	rW = cL
	rX = cL
	rY = cL
	rZ = cL
	r0 = fr
	goto aI
o:
	if cK == 0 {
		bo = cp
		bp = cq
		bq = cr
		br = cs
		bs = ct
		bt = cu
		bu = cv
		bv = cw
		bw = cx
		bx = cy
		by = cz
		bz = cA
		bA = cB
		bB = cC
		bC = cD
		bD = cE
		bE = cF
		bF = cG
		bG = cH
		Z = cI
		aa = cJ
		goto g
	}
	au = cp
	av = cq
	aw = cr
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	aF = cA
	aG = cB
	aH = cC
	aI = cD
	aJ = cE
	aK = cF
	aL = cG
	aM = cH
	aN = cI
	aO = cJ
	aP = cK
	goto i
p:
	y = 0
	cp = y
	cq = dK
	cr = y
	cs = y
	ct = y
	cu = y
	cv = y
	cw = y
	cx = y
	cy = y
	cz = y
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = y
	cG = y
	cH = dL
	cI = dM
	cJ = dN
	cK = dO
	goto o
z:
	dJ = 0
	if b6 == dJ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rQ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rR
	if rR != 0 {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	dK = b7
	dL = dJ
	dM = A
	dN = b8
	dO = w
	goto p
aJ:
	rO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rO {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rP
	if rP != 0 {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	b6 = fl
	b7 = fn
	b8 = fo
	goto z
d:
	rN = 82
	if T == 0 {
		b6 = S
		b7 = rN
		b8 = at
		goto z
	}
	fl = S
	fm = T
	fn = rN
	fo = at
	goto aJ
e:
	fl = bI
	fm = x
	fn = bm
	fo = bn
	goto aJ
cG:
	ko = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[24])))
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[25])))
	tW = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, tV, gi, tW)
	a = m.M
	if cX == 0 {
		goto cL
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kp {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kp + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	bK = cX
cN:
	t0 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[26])))
	t1 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if ks == 0 {
		goto cO
	}
	t2 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, bK, kr)
	a = m.M
	gl = t2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	if gl == 0 {
		kE = g
		goto cQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kt {
		goto aK
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ku
	if ku != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kv
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t4 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	t5 = m.G32
	if t4 == t5 {
		goto cR
	}
	aT = kv
	et = b + 144
	eu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ac = Fn2063(m, t6, et, eu)
	a = m.M
	if aT == 0 {
		goto af
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kA {
		goto af
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kB
	if kB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kC = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kC {
		goto aL
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kD
	if kD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aL:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	if ac != 0 {
		goto cS
	}
	kE = gt
cQ:
	bj = kE
	bk = 84
	bl = 0
	goto h
cH:
	s1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[23])))
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if i5 == 0 {
		goto cT
	}
	s3 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, l0, i4)
	a = m.M
	ab = s3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	fP = 82
	ej = 0
	if ab == ej {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s5 = m.G11
	if i6 == s5 {
		goto cV
	}
	s6 = m.G13
	if i6 != s6 {
		goto cW
	}
cV:
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if i7 <= 1073741823 {
		goto cX
	}
	cM = 0
	ep = 0
	A = ab
ag:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fQ
	S = fQ
	T = fQ
	bH = ep
cY:
	if cM != 0 {
		goto cZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ta = m.G11
	jc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if s9 != ta {
		goto c0
	}
	if jc <= bH {
		goto A
	}
	tb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(tb+bH<<2)))
	jd = *(*int32)(unsafe.Add(a, uint32(fR)))
	if jd < 1073741824 {
		fT = fR
		jf = jd
		goto aM
	}
	eq = fR
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	an = eq
	jn = bH + 1
c1:
	jo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	tf = m.G13
	if jo == tf {
		goto c2
	}
	tg = m.G11
	if jo != tg {
		goto c3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if jp != 2 {
		cO = jp
		goto aO
	}
	jq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jr {
		js = jq
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jr + 1
	th = *(*int32)(unsafe.Add(a, uint32(an)+12))
	js = th
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	fV = *(*int32)(unsafe.Add(a, uint32(js)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(fV)))
	if jt <= 1073741823 {
		jz = cN
		fY = fV
		jA = jt
		goto aP
	}
	cQ = cN
	cR = fV
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if jB <= 1073741823 {
		goto c5
	}
	bI = cQ
	x = cR
	cT = b + 172
B:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(cT))) = jU
	if S == jU {
		goto ah
	}
	jV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jV {
		goto ah
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jW
	if jW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jX
	if T == jX {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	j0 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[24])))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[27])))
	tz = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, ty, f6, tz)
	a = m.M
	if cU == 0 {
		goto c6
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = j1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bJ = cU
c8:
	tD = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[28])))
	tE = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(tE)+72))
	if j5 == 0 {
		goto c9
	}
	tF = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bJ, j4)
	a = m.M
	f8 = tF
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	ca = 81
	f9 = 0
	if f8 == f9 {
		bm = ca
		bn = f9
		goto e
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < j6 {
		goto aR
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = j7
	if j7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tI = m.G33
	if tH != tI {
		goto db
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < j8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = j8 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	cV = x
dd:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tJ = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	tK = m.G32
	if tJ == tK {
		goto de
	}
	aS = 0
	er = b + 144
	es = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	tL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tM = Fn2063(m, tL, er, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = tM
	if aS == 0 {
		goto ak
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kd {
		goto ak
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ke
	if ke != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	kf = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kf {
		goto aS
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kg
	if kg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kh {
		goto aT
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = ki
	if ki != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
aT:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	tN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if tN == cb {
		bm = ca
		bn = cb
		goto e
	}
	tO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tP = m.G33
	if tO != tP {
		goto df
	}
	kj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = kj + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
dh:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	if ao == 0 {
		bm = ca
		bn = cb
		goto e
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = tR
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	tS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tS <= gh {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gh + 1
	tT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(tT+gh<<2))) = ao
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	S = bI
	T = x
	bH = jn
	goto cY
cT:
	s4 = m.Env.PyObject_GetAttr(m, l0, i4)
	a = m.M
	ab = s4
	goto cU
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ja {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jb
	if jb != 0 {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	cM = em
	ep = en
	A = eo
	goto ag
cX:
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7 + 1
	i9 = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = s8
	em = i9
	en = i9
	eo = ab
	goto aU
cW:
	ek = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if ek == 0 {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	if i8 != 0 {
		el = ab
		em = i8
		en = -1
		eo = ek
		goto aU
	}
	t = 0
	au = ej
	av = fP
	aw = t
	ax = t
	ay = t
	az = t
	aA = t
	aB = t
	aC = t
	aD = t
	aE = t
	aF = t
	aG = t
	aH = t
	aI = t
	aJ = t
	aK = t
	aL = t
	aM = t
	aN = ek
	aO = t
	aP = w
	goto i
A:
	jh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jh {
		goto aV
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ji
	if ji != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	if T == 0 {
		goto al
	}
	jj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jj {
		goto al
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jk
	if jk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if S == 0 {
		aQ = b
		aR = w
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jl {
		aQ = b
		aR = w
		goto c
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jm
	if jm != 0 {
		aQ = b
		aR = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aQ = b
	aR = w
	goto c
cZ:
	fU = m.T0[cM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	if fU != 0 {
		an = fU
		jn = bH
		goto c1
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto A
	}
	tc = m.G15
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn2093(m, jg, td)
	a = m.M
	if te != 0 {
		goto dk
	}
	at = 0
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(fT))) = jf + 1
	eq = fT
	goto aN
c0:
	if jc <= bH {
		goto A
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A+16+bH<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < je {
		eq = fS
		goto aN
	}
	fT = fS
	jf = je
	goto aM
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aW:
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
	bI = jQ
	x = jS
	cT = jT
	goto B
c5:
	jO = jB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jO
	jP = b + 172
	if jO != 0 {
		bI = cQ
		x = cR
		cT = jP
		goto B
	}
	jQ = cQ
	jR = fZ
	jS = cR
	jT = jP
	goto aW
c3:
	jC = m.Env.PyObject_GetIter(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	if jC != 0 {
		goto dl
	}
	at = 0
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(fY))) = jA + 1
	cQ = jz
	cR = fY
	goto aQ
dm:
	cP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	jx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jx {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = jx + 1
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741824 <= jy {
		cQ = cP
		cR = fX
		goto aQ
	}
	jz = cP
	fY = fX
	jA = jy
	goto aP
aO:
	if cO < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ti = m.G1
	tj = m.G34
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, ti+106887, b)
	a = m.M
	at = 0
	goto d
c2:
	ju = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ju == 2 {
		goto dm
	}
	cO = ju
	goto aO
do:
	fW = 0
	if cO < fW {
		at = fW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	jv = m.G1
	if cO == 1 {
		goto dp
	}
	jw = 29060
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jv + jw
	tm = m.G34
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_Format(m, tn, jv+55889, b+16)
	a = m.M
	at = fW
	goto d
dp:
	jw = 107423
	goto dq
dl:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jD = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jD {
		goto aX
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = jE
	if jE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
aX:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tp = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(tp)+112))
	b9 = m.T0[f2].(func(*base.Module, int32) int32)(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	if b9 == f1 {
		jG = f1
		goto dr
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cS = m.T0[f2].(func(*base.Module, int32) int32)(m, tq)
	a = m.M
	if cS != 0 {
		goto ds
	}
	jG = 1
dr:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jH = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < jH {
		goto aY
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = jI
	if jI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
aY:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f4
	tr = Fn2165(m)
	a = m.M
	if tr != 0 {
		at = f4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jG
	jJ = m.G1
	if b9 != 0 {
		goto dt
	}
	jK = 29060
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jJ + jK
	ts = m.G34
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = m.Env.PyErr_Format(m, tt, jJ+55889, b+32)
	a = m.M
	at = f4
	goto d
ds:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tw = m.T0[f2].(func(*base.Module, int32) int32)(m, tv)
	a = m.M
	tx = Fn2166(m, tw, 2)
	a = m.M
	if 0 <= tx {
		goto dv
	}
	at = cS
	goto d
dt:
	jK = 107423
	goto du
dv:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jL = *(*int32)(unsafe.Add(a, uint32(f5)))
	if !(jL <= 1073741823) {
		bI = b9
		x = cS
		cT = b + 164
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = jM
	jN = b + 164
	if jM == 0 {
		jQ = b9
		jR = f5
		jS = cS
		jT = jN
		goto aW
	}
	bI = b9
	x = cS
	cT = jN
	goto B
c6:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	tA = m.G20
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_GivenExceptionMatches(m, j2, tB)
	a = m.M
	if tC != 0 {
		goto dw
	}
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j3
	bm = 81
	bn = j3
	goto e
aZ:
	f7 = Fn2074(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	if f7 != 0 {
		bJ = f7
		goto c8
	}
	bm = 81
	bn = 0
	goto e
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
c9:
	tG = m.Env.PyObject_GetAttr(m, bJ, j4)
	a = m.M
	f8 = tG
	goto da
db:
	ga = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ga
	if ga == 0 {
		bm = ca
		bn = f9
		goto e
	}
	cV = ga
	goto dd
de:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j9 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = j9 + 1
dx:
	ka = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ka {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = ka + 1
dy:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc
	ge = 3
	gf = b + 140
	kb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kb {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kc
	if kc != 0 {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	aS = cW
	er = gf
	es = ge
	goto aj
df:
	kk = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kk
	if kk == 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dh
di:
	tU = m.Env.PyList_Append(m, w, ao)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	if tU != 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dj
cL:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto a1
	}
	tX = m.G20
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_GivenExceptionMatches(m, kq, tY)
	a = m.M
	if tZ != 0 {
		goto dz
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gj
	bj = gj
	bk = 84
	bl = gj
	goto h
a1:
	gk = Fn2074(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if gk != 0 {
		bK = gk
		goto cN
	}
	bj = g
	bk = 84
	bl = 0
	goto h
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cO:
	t3 = m.Env.PyObject_GetAttr(m, bK, kr)
	a = m.M
	gl = t3
	goto cP
cS:
	t7 = m.G26
	if ac == t7 {
		goto a2
	}
	t8 = m.G14
	if ac == t8 {
		goto a2
	}
	t9 = m.G5
	if ac != t9 {
		goto dA
	}
a2:
	ua = m.G26
	kI = base.B2i32(ac == ua)
dB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	if kI != 0 {
		goto dC
	}
	cZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cZ != 0 {
		goto dD
	}
	bj = gt
	bk = 85
	bl = 0
	goto h
cR:
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kw {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kw + 1
dE:
	kx = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kx {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = kx + 1
dF:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gn
	gq = 2
	gr = b + 140
	ky = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ky {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = kz
	if kz != 0 {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	aT = cY
	et = gr
	eu = gq
	goto ae
dA:
	kF = 0
	kG = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if kF <= kG {
		kI = kG
		goto dB
	}
	kH = 0
	dK = 84
	dL = kH
	dM = kH
	dN = kF
	dO = ac
	goto p
dC:
	kN = 0
	c = m.Env.PyList_New(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if c != 0 {
		goto dG
	}
	bj = 0
	bk = 89
	bl = kN
	goto h
dD:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kL + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = l0
	ub = m.G5
	kM = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < kM {
		goto dI
	}
	uc = m.G5
	*(*int32)(unsafe.Add(a, uint32(uc))) = kM + 1
dI:
	ud = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = ud
	gu = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gu
	if gu == 0 {
		fp = 0
		fq = 85
		fr = cZ
		goto y
	}
	ue = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(ue))) = cZ
	uf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = b
	aR = uf
	goto c
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kO + 1
dJ:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kP
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	gv = m.Env.PyObject_VectorcallMethod(m, uh, b+140, int32(-2147483647), kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gv
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kQ {
		aU = gv
		goto a4
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kR
	if kR != 0 {
		aU = gv
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = ui
a4:
	kS = 90
	gw = 0
	if aU == gw {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uj = m.G11
	if kT == uj {
		goto dK
	}
	uk = m.G13
	if kT != uk {
		goto dL
	}
dK:
	kU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kU {
		kV = 0
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = kU + 1
	kV = 0
dM:
	kX = 0
	gx = kV
	B = aU
dN:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kY = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < kY {
		goto a5
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = kZ
	if kZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
a5:
	k0 = b + 144
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	n = bL
	h = bL
	k = bL
	C = bL
	D = bL
	l = bL
	bM = kX
dO:
	if gx != 0 {
		goto dP
	}
	um = *(*int32)(unsafe.Add(a, uint32(B)+4))
	un = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if um != un {
		goto dQ
	}
	if k1 <= bM {
		goto C
	}
	uo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(uo+bM<<2)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if k2 < 1073741824 {
		k4 = k2
		gB = gz
		goto a6
	}
	ew = gz
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	p1 = bM + 1
	be = ew
dR:
	if n == 0 {
		goto am
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p2 {
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p3
	if p3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p4
	p5 = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[24])))
	iD = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[25])))
	yD = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iD, yD)
	a = m.M
	if dp == p4 {
		goto dS
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < p6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = p6 + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	b2 = dp
dU:
	yH = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[30])))
	yI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(yI)+72))
	if qa == 0 {
		goto dV
	}
	yJ = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, b2, p9)
	a = m.M
	iF = yJ
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	qb = 91
	if iF != 0 {
		goto dX
	}
	dP = c
	dQ = qb
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
dL:
	ev = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if ev == 0 {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(ul)+112))
	if kW != 0 {
		kX = -1
		gx = kW
		B = ev
		goto dN
	}
	fp = c
	fq = 90
	fr = ev
	goto y
q:
	cp = c
	cq = dr
	cr = be
	cs = j
	ct = ds
	cu = dt
	cv = du
	cw = dv
	cx = dw
	cy = dx
	cz = dy
	cA = dz
	cB = dA
	cC = dB
	cD = dC
	cE = dD
	cF = dE
	cG = dF
	cH = dG
	cI = dH
	cJ = dI
	cK = B
	goto o
D:
	Y = 0
	dr = fg
	ds = fh
	dt = bg
	du = aq
	dv = aj
	dw = Y
	dx = Y
	dy = Y
	dz = Y
	dA = Y
	dB = Y
	dC = Y
	dD = Y
	dE = Y
	dF = Y
	dG = Y
	dH = fi
	dI = fj
	goto q
E:
	fg = ff
	fh = z
	fi = 0
	fj = iO
	goto D
a8:
	fg = rn
	fh = z
	fi = ro
	fj = 0
	goto D
a9:
	R = 0
	dr = 102
	ds = z
	dt = bi
	du = aq
	dv = aj
	dw = R
	dx = R
	dy = R
	dz = R
	dA = R
	dB = R
	dC = R
	dD = R
	dE = R
	dF = R
	dG = R
	dH = R
	dI = rm
	goto q
dY:
	Q = 0
	dr = 104
	ds = z
	dt = bi
	du = b3
	dv = as
	dw = Q
	dx = Q
	dy = Q
	dz = Q
	dA = Q
	dB = Q
	dC = Q
	dD = Q
	dE = Q
	dF = Q
	dG = Q
	dH = Q
	dI = iY
	goto q
C:
	k6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k6 {
		goto ba
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k7
	if k7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	k8 = 0
	e = m.Env.PyList_New(m, k8)
	a = m.M
	if e != 0 {
		goto dZ
	}
	rp = c
	rq = 107
	rr = n
	rs = h
	rt = k
	ru = C
	rv = D
	rw = l
	rx = 0
	ry = k8
	goto cI
dP:
	gC = m.T0[gx].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gC
	if gC != 0 {
		p1 = bM
		be = gC
		goto dR
	}
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto C
	}
	up = m.G15
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = Fn2093(m, k5, uq)
	a = m.M
	if ur != 0 {
		goto d0
	}
	rS = c
	rT = 90
	rU = n
	rV = h
	rW = k
	rX = C
	rY = D
	rZ = l
	r0 = B
	goto aI
a6:
	*(*int32)(unsafe.Add(a, uint32(gB))) = k4 + 1
	ew = gB
	goto a7
dQ:
	if k1 <= bM {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B+16+bM<<2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < k3 {
		ew = gA
		goto a7
	}
	k4 = k3
	gB = gA
	goto a6
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
dZ:
	us = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[31])))
	k9 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < k9 {
		gE = gD
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = k9 + 1
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[31])))
	gE = uu
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	la = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < la {
		ex = c
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = la + 1
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ex = uv
d2:
	uw = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if 1 <= uw {
		goto d3
	}
	lb = 0
	F = lb
	G = lb
	eE = ex
	eF = gE
d4:
	mv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mv {
		goto bb
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mw
	if mw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mx {
		goto bc
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = my
	if my != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bc:
	mz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mz + 1
d5:
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= gY {
		goto d6
	}
	H = 0
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mD {
		goto be
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mE
	if mE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
be:
	mF = 0
	i = m.Env.PyList_New(m, mF)
	a = m.M
	if i != 0 {
		goto d7
	}
	rz = c
	rA = 117
	rB = n
	rC = h
	rD = k
	rE = C
	rF = D
	rG = l
	rH = e
	rI = F
	rJ = G
	rK = H
	rL = 0
	rM = mF
	goto cJ
F:
	bd = 0
	cp = c
	cq = e4
	cr = n
	cs = h
	ct = k
	cu = C
	cv = D
	cw = l
	cx = e
	cy = d
	cz = aV
	cA = bd
	cB = bd
	cC = bd
	cD = bd
	cE = bd
	cF = bd
	cG = bd
	cH = bd
	cI = e5
	cJ = e6
	cK = gN
	goto o
a:
	e4 = ah
	e5 = 0
	e6 = ai
	goto F
bf:
	e4 = U
	e5 = p0
	e6 = 0
	goto F
d3:
	ey = 0
	gF = ey
	gG = ey
	gI = ey
	gJ = ey
	gK = ex
	gL = gE
	c0 = gF
	c1 = gG
	gH = gI
	lc = gJ
	ld = gK
	d = gL
d8:
	ux = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ux+gH)))
	le = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < le {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = le + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	if c1 == 0 {
		goto an
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lf {
		goto an
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lg
	if lg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lh {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lh + 1
ea:
	if c0 == 0 {
		goto ao
	}
	li = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < li {
		goto ao
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lj
	if lj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ao:
	lk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uy = m.G27
	uz = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[32])))
	if lk != uy {
		goto eb
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gM&1 == 0 {
		goto ec
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ll {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ll + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
ee:
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lq {
		goto bg
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lr
	if lr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	U = 109
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[32])))
	ls = Fn2167(m, d, uK)
	a = m.M
	if ls < gO {
		ah = U
		ai = gO
		goto a
	}
	if ls == 0 {
		goto r
	}
	c3 = 0
	aX = Fn2168(m, aV, 1, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aX == c3 {
		ah = U
		ai = c3
		goto a
	}
	uL = m.G26
	if aX == uL {
		goto bh
	}
	uM = m.G14
	if aX == uM {
		goto bh
	}
	uN = m.G5
	if aX != uN {
		goto ef
	}
bh:
	uO = m.G26
	ez = aX
	lv = base.B2i32(aX != uO)
eg:
	lw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lw {
		goto bi
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lx
	if lx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lv != 0 {
		goto r
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uQ = m.G27
	uR = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[33])))
	if ly != uQ {
		goto eh
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gP&1 == 0 {
		goto ei
	}
	uS = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	ad = uS
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		ah = U
		ai = c3
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lG == 0 {
		goto bj
	}
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	if lH == 0 {
		goto bj
	}
	u2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	aY = u2
bk:
	if aY == 0 {
		ah = U
		ai = c3
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < lI {
		goto bl
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = lJ
	if lJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bl:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eA
	lK = Fn2168(m, aY, 1, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lK
	if lK == eA {
		e4 = U
		e5 = aY
		e6 = eA
		goto F
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lL {
		goto bm
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lM
	if lM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bm:
	u6 = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u6 == cd {
		goto bn
	}
	u7 = m.G14
	if cd == u7 {
		goto bn
	}
	u8 = m.G5
	if cd != u8 {
		goto ej
	}
bn:
	u9 = m.G26
	eB = cd
	lP = base.B2i32(cd != u9)
ek:
	lQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lQ {
		goto bo
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lR
	if lR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lP != 0 {
		goto r
	}
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vb = m.G27
	vc = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[32])))
	if lS != vb {
		goto el
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gR&1 == 0 {
		goto em
	}
	vd = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	E = vd
t:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	gS = 0
	if E == gS {
		ah = U
		ai = gS
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+52))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+56))
	if l1 == 0 {
		goto bp
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto bp
	}
	vn = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	aZ = vn
bq:
	if aZ == 0 {
		ah = U
		ai = gS
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < l3 {
		goto br
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = l4
	if l4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	gT = 0
	V = Fn2168(m, aZ, gT, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	if V != 0 {
		goto en
	}
	e4 = U
	e5 = gT
	e6 = aZ
	goto F
eo:
	F = d
	G = aV
	eE = gX
	eF = gN
	goto d4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	if cc != 0 {
		goto ee
	}
	aW = 0
	fs = c
	ft = 108
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = d
	fC = aV
	fD = aW
	fE = aW
	fF = aW
	fG = aW
	fH = aW
	fI = aW
	fJ = aW
	fK = aW
	fL = d
	goto x
ep:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lm != 0 {
		goto eq
	}
	lp = lo
er:
	uI = m.Env.PyLong_FromLong(m, lp+1)
	a = m.M
	cc = uI
	goto u
eb:
	uF = m.G25
	if lk != uF {
		goto es
	}
	z5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uG = m.Env.PyFloat_FromDouble(m, base.F64_add(z5, float64(1)))
	a = m.M
	cc = uG
	goto u
ec:
	lm = gM & 2
	ln = int32(uint32(gM) >> 3)
	if ln == 1 {
		goto ep
	}
	if ln != 2 {
		goto et
	}
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sP = zX<<30 | zY
	if lm != 0 {
		goto eu
	}
	sQ = sP
ev:
	uA = m.Env.PyLong_FromLongLong(m, sQ+1)
	a = m.M
	cc = uA
	goto u
et:
	uB = m.G27
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+48))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	cc = uE
	goto u
eu:
	sQ = 0 - sP
	goto ev
es:
	uH = m.Env.PyNumber_Add(m, d, c2)
	a = m.M
	cc = uH
	goto u
eq:
	lp = 0 - lo
	goto er
r:
	mu = lc + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vN = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if mu < vN {
		gF = d
		gG = aV
		gI = gH + 4
		gJ = mu
		gK = gX
		gL = gN
		c0 = gF
		c1 = gG
		gH = gI
		lc = gJ
		ld = gK
		d = gL
		goto d8
	}
	goto eo
ef:
	lt = 0
	lu = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if lu < lt {
		p0 = lt
		goto bf
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ez = uP
	lv = base.B2i32(lu == 0)
	goto eg
ew:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lA != 0 {
		goto ex
	}
	lD = lC
ey:
	u1 = m.Env.PyLong_FromLong(m, lD+-2)
	a = m.M
	ad = u1
	goto s
eh:
	uY = m.G25
	if ly != uY {
		goto ez
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uZ = m.Env.PyFloat_FromDouble(m, base.F64_add(z6, float64(-2)))
	a = m.M
	ad = uZ
	goto s
ei:
	lA = gP & 2
	lB = int32(uint32(gP) >> 3)
	if lB == 1 {
		goto ew
	}
	if lB != 2 {
		goto eA
	}
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sR = zZ<<30 | z0
	if lA != 0 {
		goto eB
	}
	sS = sR
eC:
	uT = m.Env.PyLong_FromLongLong(m, sS+-2)
	a = m.M
	ad = uT
	goto s
eA:
	uU = m.G27
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+48))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+4))
	uX = m.T0[uW].(func(*base.Module, int32, int32) int32)(m, d, lz)
	a = m.M
	ad = uX
	goto s
eB:
	sS = 0 - sR
	goto eC
ez:
	u0 = m.Env.PyNumber_Subtract(m, d, lz)
	a = m.M
	ad = u0
	goto s
ex:
	lD = 0 - lC
	goto ey
bj:
	if lF == 0 {
		goto eD
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(lF)+12))
	if u3 != 0 {
		u4 = Fn2169(m, c, ad)
		a = m.M
		aY = u4
		goto bk
	}
eD:
	u5 = Fn2170(m, c, ad)
	a = m.M
	aY = u5
	goto bk
ej:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if lO < lN {
		ah = U
		ai = lN
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eB = va
	lP = base.B2i32(lO == 0)
	goto ek
eE:
	lW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lU != 0 {
		goto eF
	}
	lX = lW
eG:
	vm = m.Env.PyLong_FromLong(m, lX+-1)
	a = m.M
	E = vm
	goto t
el:
	vj = m.G25
	if lS != vj {
		goto eH
	}
	z7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vk = m.Env.PyFloat_FromDouble(m, base.F64_add(z7, float64(-1)))
	a = m.M
	E = vk
	goto t
em:
	lU = gR & 2
	lV = int32(uint32(gR) >> 3)
	if lV == 1 {
		goto eE
	}
	if lV != 2 {
		goto eI
	}
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sT = z1<<30 | z2
	if lU != 0 {
		goto eJ
	}
	sU = sT
eK:
	ve = m.Env.PyLong_FromLongLong(m, sU+-1)
	a = m.M
	E = ve
	goto t
eI:
	vf = m.G27
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+48))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	vi = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, d, lT)
	a = m.M
	E = vi
	goto t
eJ:
	sU = 0 - sT
	goto eK
eH:
	vl = m.Env.PyNumber_Subtract(m, d, lT)
	a = m.M
	E = vl
	goto t
eF:
	lX = 0 - lW
	goto eG
bp:
	if lZ == 0 {
		goto eL
	}
	vo = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	if vo != 0 {
		vp = Fn2169(m, c, E)
		a = m.M
		aZ = vp
		goto bq
	}
eL:
	vq = Fn2170(m, c, E)
	a = m.M
	aZ = vq
	goto bq
en:
	l5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < l5 {
		goto bs
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l6
	if l6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	l7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l7 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l7 + 1
eM:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l8
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	l9 = m.Env.PyObject_VectorcallMethod(m, vs, b+140, int32(-2147483647), l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ma {
		a0 = l9
		goto eN
	}
	gU = ma + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gU
	if gU != 0 {
		mc = gU
		goto eO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mb {
		goto bt
	}
	mc = mb
eO:
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = md
	if md != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = vt
eN:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	if a0 == c4 {
		ah = U
		ai = c4
		goto a
	}
	vu = m.G26
	if a0 == vu {
		goto bu
	}
	vv = m.G14
	if a0 == vv {
		goto bu
	}
	vw = m.G5
	if a0 != vw {
		goto eP
	}
bu:
	vx = m.G26
	eC = a0
	mg = base.B2i32(a0 != vx)
eQ:
	mh = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mh {
		goto bv
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mi
	if mi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if mg != 0 {
		goto r
	}
	mj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vz = m.G27
	vA = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[32])))
	if mj != vz {
		goto eR
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gV&1 == 0 {
		goto eS
	}
	vB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	W = vB
v:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	mp = 110
	if W == 0 {
		ah = mp
		ai = c4
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mq <= eD {
		goto bw
	}
	if eD <= mq>>1 {
		goto bw
	}
	mr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mr {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = mr + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eD + 1
	vL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vL+eD<<2))) = W
eU:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ms = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ms {
		goto bx
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = mt
	if mt != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto r
eP:
	me = 0
	mf = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if mf < me {
		p0 = me
		goto bf
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eC = vy
	mg = base.B2i32(mf == 0)
	goto eQ
eV:
	mn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ml != 0 {
		goto eW
	}
	mo = mn
eX:
	vK = m.Env.PyLong_FromLong(m, mo+-1)
	a = m.M
	W = vK
	goto v
eR:
	vH = m.G25
	if mj != vH {
		goto eY
	}
	z8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vI = m.Env.PyFloat_FromDouble(m, base.F64_add(z8, float64(-1)))
	a = m.M
	W = vI
	goto v
eS:
	ml = gV & 2
	mm = int32(uint32(gV) >> 3)
	if mm == 1 {
		goto eV
	}
	if mm != 2 {
		goto eZ
	}
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sV = z3<<30 | z4
	if ml != 0 {
		goto e0
	}
	sW = sV
e1:
	vC = m.Env.PyLong_FromLongLong(m, sW+-1)
	a = m.M
	W = vC
	goto v
eZ:
	vD = m.G27
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+48))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+4))
	vG = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, d, mk)
	a = m.M
	W = vG
	goto v
e0:
	sW = 0 - sV
	goto e1
eY:
	vJ = m.Env.PyNumber_Subtract(m, d, mk)
	a = m.M
	W = vJ
	goto v
eW:
	mo = 0 - mn
	goto eX
bw:
	vM = m.Env.PyList_Append(m, e, W)
	a = m.M
	if vM == -1 {
		ah = mp
		ai = c4
		goto a
	}
	goto eU
d6:
	eG = gY
	ce = 0
	gZ = gY<<2 + -4
e2:
	vO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG <= vO {
		goto e3
	}
	H = ce
	goto bd
e4:
	cf = 0
	fs = c
	ft = 112
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = F
	fC = G
	fD = bN
	fE = g0
	fF = cf
	fG = cf
	fH = cf
	fI = cf
	fJ = cf
	fK = cf
	fL = e
	goto x
e3:
	vP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(vP+gZ)))
	mA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < mA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = mA + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if ce == 0 {
		goto ap
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mB {
		goto ap
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mC
	if mC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ap:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g0
	vQ = m.Env.PyObject_DelItem(m, c, bN)
	a = m.M
	if vQ < g0 {
		goto e4
	}
	if eG < 2 {
		H = bN
		goto bd
	}
	eG = eG + -1
	ce = bN
	gZ = gZ + -4
	goto e2
d7:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		mH = g1
		goto e6
	}
	mG = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = mG
	mH = mG
e6:
	vR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= vR {
		goto e7
	}
	g2 = 0
	eT = C
	a7 = D
	a8 = g2
	eU = g2
	h8 = mH
	a9 = g2
e8:
	if 1073741823 < h8 {
		goto by
	}
	oN = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oN
	if oN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	h9 = 0
	L = m.Env.PyList_New(m, h9)
	a = m.M
	if L != 0 {
		goto e9
	}
	eV = 0
	bo = c
	bp = 139
	bq = n
	br = h
	bs = k
	bt = eT
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = eU
	bD = a9
	bE = eV
	bF = eV
	bG = eV
	Z = h9
	aa = eV
	goto g
w:
	pZ = 0
	fs = c
	ft = dj
	fu = n
	fv = h
	fw = k
	fx = dk
	fy = dl
	fz = l
	fA = e
	fB = F
	fC = G
	fD = H
	fE = i
	fF = dm
	fG = dn
	fH = bR
	fI = do
	fJ = pZ
	fK = pZ
	fL = c
	goto x
k:
	dj = cm
	dk = bO
	dl = bP
	dm = bQ
	dn = p
	do = cn
	goto w
aq:
	pW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pW {
		goto bz
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pX
	if pX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	pY = 0
	yx = Fn2165(m)
	a = m.M
	if yx != 0 {
		cm = eH
		cn = pY
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iC
	yy = m.G1
	yz = m.G34
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_Format(m, yA, yy+55889, b+128)
	a = m.M
	cm = eH
	cn = pY
	goto k
bA:
	dj = 124
	dk = q
	dl = f
	dm = u
	dn = cg
	do = hq
	goto w
e7:
	c5 = 0
	bO = C
	bP = D
	bQ = c5
	p = c5
	mI = c5
	g3 = c5
	bR = c5
fa:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(vS+g3)))
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mJ + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	mK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	vT = m.G13
	if mK == vT {
		goto fc
	}
	vU = m.G11
	if mK != vU {
		goto fd
	}
	mL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mL != 3 {
		c6 = mL
		goto bB
	}
	mM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mN {
		g5 = mM
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = mN + 1
	vV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g5 = vV
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mO {
		mP = g5
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = mO + 1
	vW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	mP = vW
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(g7)))
	if mQ <= 1073741823 {
		hc = g7
		mY = mQ
		goto bC
	}
	hd = g7
bD:
	he = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mZ = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < mZ {
		goto bE
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = m0
	if m0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	q = hd
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
as:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nc
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == nc {
		goto at
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nd {
		goto at
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ne
	if ne != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
at:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nf
	if bO == nf {
		goto au
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ng {
		goto au
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nh
	if nh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
au:
	wa = m.G5
	if f != wa {
		goto fg
	}
	hg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hg
	ni = 121
	nj = 0
	wb = m.G5
	if hg != 0 {
		goto fh
	}
	dj = ni
	dk = q
	dl = wb
	dm = u
	dn = p
	do = nj
	goto w
fi:
	xM = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = q
	a7 = f
	a8 = eQ
	eU = eR
	h8 = xM
	a9 = eS
	goto e8
fd:
	eH = 118
	J = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if J != 0 {
		goto fj
	}
	cm = eH
	cn = 0
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(hc))) = mY + 1
	hd = hc
	goto bD
fk:
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	mV = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < mV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = mV + 1
fl:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ha
	mW = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < mW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = mW + 1
fm:
	hb = *(*int32)(unsafe.Add(a, uint32(I)+24))
	mX = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741824 <= mX {
		hd = hb
		goto bD
	}
	hc = hb
	mY = mX
	goto bC
bB:
	if c6 < 4 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	vX = m.G1
	vY = m.G34
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = m.Env.PyErr_Format(m, vZ, vX+106887, b+96)
	a = m.M
	cm = 118
	cn = 0
	goto k
fc:
	mR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mR == 3 {
		goto fk
	}
	c6 = mR
	goto bB
fn:
	g8 = 0
	mS = 118
	if c6 < g8 {
		cm = mS
		cn = g8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	mT = m.G1
	if c6 == 1 {
		goto fo
	}
	mU = 29060
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT + mU
	v1 = m.G34
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = m.Env.PyErr_Format(m, v2, mT+55889, b+112)
	a = m.M
	cm = mS
	cn = g8
	goto k
fo:
	mU = 107423
	goto fp
fj:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < m1 {
		goto bF
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = m2
	if m2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bF:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m3
	v4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(v4)+112))
	m4 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m4
	v5 = m.G1
	if m4 == 0 {
		iB = m3
		iC = v5 + 29060
		goto aq
	}
	m5 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m5
	v6 = m.G1
	if m5 == 0 {
		iB = 1
		iC = v6 + 107423
		goto aq
	}
	v7 = m.G1
	c7 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if c7 == 0 {
		iB = 2
		iC = v7 + 29060
		goto aq
	}
	m6 = 0
	v8 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	v9 = Fn2166(m, v8, 3)
	a = m.M
	if !(m6 <= v9) {
		m7 = 0
		au = c
		av = eH
		aw = n
		ax = h
		ay = k
		az = bO
		aA = bP
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = bQ
		aI = p
		aJ = bR
		aK = m6
		aL = m7
		aM = m7
		aN = c7
		aO = J
		aP = c
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m8 {
		q = c7
		goto ar
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m9
	if m9 != 0 {
		q = c7
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = c7
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	oM = mI + 1
	xL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oM < xL {
		bO = q
		bP = f
		bQ = eQ
		p = eR
		mI = oM
		g3 = g3 + 4
		bR = eS
		goto fa
	}
	goto fi
fg:
	wg = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[35])))
	if f == no {
		goto fq
	}
	wh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wi = m.G33
	if wh != wi {
		goto fr
	}
	wj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wj != 1 {
		goto fs
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hk = c8 & 32
	np = int32(uint32(c8)>>2) & 7
	if np == 1 {
		goto ft
	}
	if np != 2 {
		goto fu
	}
	if hk == 0 {
		goto fv
	}
	if c8&64 != 0 {
		goto fw
	}
	nq = 28
fx:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(f+nq))))
	c9 = wk
G:
	if c9 == 113 {
		nu = 1
		goto fy
	}
fs:
	nu = 0
fy:
	nx = nu
fz:
	if nx == 0 {
		goto fA
	}
fq:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[36])))
	a1 = Fn2062(m, wu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	hl = 123
	hm = 0
	if a1 == hm {
		a3 = hl
		a4 = hm
		goto f
	}
	wv = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[37])))
	ww = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ww)+72))
	if nz == 0 {
		goto fB
	}
	wx = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, a1, ny)
	a = m.M
	hn = wx
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hn
	if hn == 0 {
		a3 = hl
		a4 = hm
		goto f
	}
	nA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nA {
		goto bG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nB
	if nB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nC = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nC {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = nC + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[38])))
	wB = m.Env.PyObject_VectorcallMethod(m, wA, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wB
	Fn2049(m, eJ)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bH:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hp
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == hp {
		a3 = hl
		a4 = hp
		goto f
	}
	Fn2049(m, p)
	a = m.M
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hq
	hr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hr
	if hr == hq {
		goto bA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nF {
		hs = hr
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = nF + 1
	wC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hs = wC
fE:
	*(*int32)(unsafe.Add(a, uint32(hs)+16)) = cg
	nG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nG {
		ht = hs
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nG + 1
	wD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ht = wD
fF:
	*(*int32)(unsafe.Add(a, uint32(ht)+20)) = q
	wE = Fn2171(m, i, ht)
	a = m.M
	if wE == -1 {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nH = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < nH {
		goto bI
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = nI
	if nI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bI:
	eQ = u
	eR = cg
	h7 = b + 164
	eS = bR
	goto av
fh:
	nk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nk {
		hh = hg
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nk + 1
	wc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hh = wc
fG:
	*(*int32)(unsafe.Add(a, uint32(hh)+16)) = u
	nl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nl {
		hi = hh
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nl + 1
	wd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hi = wd
fH:
	*(*int32)(unsafe.Add(a, uint32(hi)+20)) = q
	we = Fn2171(m, i, hi)
	a = m.M
	wf = m.G5
	if we == -1 {
		dj = ni
		dk = q
		dl = wf
		dm = u
		dn = p
		do = nj
		goto w
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nm = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < nm {
		goto bJ
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = nn
	if nn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bJ:
	eQ = u
	eR = p
	h7 = b + 164
	eS = bR
	goto av
aw:
	cp = c
	cq = hY
	cr = n
	cs = h
	ct = k
	cu = q
	cv = f
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = hZ
	cD = h0
	cE = h1
	cF = h2
	cG = h3
	cH = h4
	cI = h5
	cJ = h6
	cK = c
	goto o
bK:
	hX = 0
	hY = 126
	hZ = u
	h0 = p
	h1 = bR
	h2 = hX
	h3 = hX
	h4 = hX
	h5 = oK
	h6 = oL
	goto aw
bL:
	oK = 0
	oL = hw
	goto bK
bM:
	hW = 0
	hY = 128
	hZ = u
	h0 = p
	h1 = ch
	h2 = hW
	h3 = hW
	h4 = hW
	h5 = oI
	h6 = oJ
	goto aw
bN:
	oI = 0
	oJ = hw
	goto bM
bO:
	oI = hz
	oJ = 0
	goto bM
b:
	xI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2180(m, ci, xI, xJ, xK)
	a = m.M
	hV = 0
	hY = ae
	hZ = eM
	h0 = af
	h1 = ch
	h2 = hV
	h3 = hV
	h4 = hV
	h5 = ag
	h6 = hw
	goto aw
ax:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2049(m, xr)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	Fn2049(m, hO)
	a = m.M
	Fn2049(m, hP)
	a = m.M
	Fn2049(m, bT)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xs)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc == bT {
		goto ay
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hQ
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < oo {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = oo + 1
fI:
	eP = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	if eP == 0 {
		goto ay
	}
	op = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < op {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = op + 1
ay:
	oq = 131
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[39])))
	a5 = Fn2062(m, xu)
	a = m.M
	if a5 == 0 {
		ae = oq
		af = p
		ag = bT
		goto b
	}
	xv = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[40])))
	xw = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	os = *(*int32)(unsafe.Add(a, uint32(xw)+72))
	if os == 0 {
		goto fJ
	}
	xx = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a5, or)
	a = m.M
	cj = xx
fK:
	if cj != 0 {
		goto fL
	}
	ae = oq
	af = p
	ag = a5
	goto b
f:
	dj = a3
	dk = q
	dl = f
	dm = u
	dn = p
	do = a4
	goto w
fA:
	wF = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[41])))
	if f == nJ {
		goto fM
	}
	wG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wH = m.G33
	if wG != wH {
		goto fN
	}
	wI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wI != 1 {
		goto fO
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hv = da & 32
	nK = int32(uint32(da)>>2) & 7
	if nK == 1 {
		goto fP
	}
	if nK != 2 {
		goto fQ
	}
	if hv == 0 {
		goto fR
	}
	if da&64 != 0 {
		goto fS
	}
	nL = 28
fT:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+nL))))
	db = wJ
H:
	if db == 98 {
		nP = 1
		goto fU
	}
fO:
	nP = 0
fU:
	nS = nP
fV:
	if nS == 0 {
		goto fW
	}
fM:
	hw = 0
	nT = m.Env.PyObject_Size(m, u)
	a = m.M
	if nT == -1 {
		goto bL
	}
	eK = m.Env.PyLong_FromSsize_t(m, nT&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if eK == 0 {
		goto bL
	}
	wS = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	wT = m.G27
	if wS == wT {
		ch = eK
		goto bP
	}
	nU = 0
	wU = Fn2174(m, b+164)
	a = m.M
	if nU <= wU {
		goto fX
	}
	oK = nU
	oL = 0
	goto bK
fr:
	nv = 0
	ws = m.Env.PyObject_RichCompare(m, f, no, int32(2))
	a = m.M
	nw = Fn2173(m, ws)
	a = m.M
	if nv <= nw {
		nx = nw
		goto fz
	}
	a3 = 122
	a4 = nv
	goto f
fu:
	if hk == 0 {
		goto fY
	}
	if c8&64 != 0 {
		goto fZ
	}
	ns = 28
f0:
	nt = f + ns
f1:
	wr = *(*int32)(unsafe.Add(a, uint32(nt)))
	c9 = wr
	goto G
fv:
	wo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo))))
	c9 = wp
	goto G
ft:
	if hk == 0 {
		goto f2
	}
	if c8&64 != 0 {
		goto f3
	}
	nr = 28
f4:
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(f+nr))))
	c9 = wl
	goto G
fw:
	nq = 20
	goto fx
f2:
	wm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(wm))))
	c9 = wn
	goto G
f3:
	nr = 20
	goto f4
fY:
	wq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nt = wq
	goto f1
fZ:
	ns = 20
	goto f0
fB:
	wy = m.Env.PyObject_GetAttr(m, a1, ny)
	a = m.M
	hn = wy
	goto fC
fW:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hI
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[42])))
	hJ = m.Env.PyNumber_Add(m, xn, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hJ
	hK = 136
	if hJ == hI {
		a3 = hK
		a4 = hI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hJ
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eO
	xo = m.G12
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = Fn2063(m, xp, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xq
	Fn2049(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eO
	hL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oi = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < oi {
		goto bQ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = oj
	if oj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bQ:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ol == ok {
		a3 = hK
		a4 = eO
		goto f
	}
	hM = 0
	Fn2104(m, ol, hM, hM)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	om = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a3 = hK
	a4 = hM
	goto f
fN:
	nQ = 0
	wR = m.Env.PyObject_RichCompare(m, f, nJ, int32(2))
	a = m.M
	nR = Fn2173(m, wR)
	a = m.M
	if nQ <= nR {
		nS = nR
		goto fV
	}
	a3 = 125
	a4 = nQ
	goto f
fQ:
	if hv == 0 {
		goto f5
	}
	if da&64 != 0 {
		goto f6
	}
	nN = 28
f7:
	nO = f + nN
f8:
	wQ = *(*int32)(unsafe.Add(a, uint32(nO)))
	db = wQ
	goto H
fR:
	wN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(wN))))
	db = wO
	goto H
fP:
	if hv == 0 {
		goto f9
	}
	if da&64 != 0 {
		goto ga
	}
	nM = 28
gb:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(f+nM))))
	db = wK
	goto H
fS:
	nL = 20
	goto fT
f9:
	wL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(wL))))
	db = wM
	goto H
ga:
	nM = 20
	goto gb
f5:
	wP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nO = wP
	goto f8
f6:
	nN = 20
	goto f7
bP:
	Fn2049(m, bR)
	a = m.M
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nV
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if wW&1 == nV {
		goto gc
	}
	eM = u
gd:
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2178(m, ci, b+160, b+156, b+152)
	a = m.M
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[36])))
	a2 = Fn2062(m, w5)
	a = m.M
	if a2 != 0 {
		goto ge
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hO = 0
	hP = w6
	goto ax
fX:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ch = wV
	goto bP
gc:
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[43])))
	eL = Fn2175(m, wY, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	if eL == 0 {
		goto bN
	}
	wZ = m.G5
	if eL != wZ {
		goto gf
	}
	hx = 2147483647
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nX = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < nX {
		goto bT
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = nY
	if nY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bT:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[44])))
	hA = Fn2177(m, w2, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hA
	if hA == hz {
		goto bO
	}
	nZ = m.Env.PyNumber_InPlaceAdd(m, u, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nZ
	if nZ == 0 {
		goto bO
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n0 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	n2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < n2 {
		goto bV
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = n3
	if n3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eM = w3
	goto gd
gf:
	nW = Fn2176(m, eL)
	a = m.M
	if nW != -1 {
		hx = nW
		goto bS
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto bN
	}
	hx = -1
	goto bS
ge:
	w7 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[45])))
	w8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if n5 == 0 {
		goto gg
	}
	w9 = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, a2, n4)
	a = m.M
	ap = w9
gh:
	if ap != 0 {
		goto gi
	}
	hO = a2
	hP = 0
	goto ax
gg:
	xa = m.Env.PyObject_GetAttr(m, a2, n4)
	a = m.M
	ap = xa
	goto gh
gi:
	n6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n6 {
		goto bW
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n7
	if n7 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	n8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < n8 {
		n9 = ap
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = n8 + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n9 = xb
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n9
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[46])))
	oa = 0
	xe = m.Env.PyObject_VectorcallMethod(m, xd, b+140, int32(-2147483646), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ob {
		goto bX
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oc
	if oc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bX:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	bS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bS == eN {
		hO = eN
		hP = eN
		goto ax
	}
	Fn2049(m, p)
	a = m.M
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hC
	hD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hD
	od = 134
	if hD == 0 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oe {
		hE = hD
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = oe + 1
	xg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hE = xg
gk:
	*(*int32)(unsafe.Add(a, uint32(hE)+16)) = bS
	of = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < of {
		hF = hE
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = of + 1
	xh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hF = xh
gl:
	*(*int32)(unsafe.Add(a, uint32(hF)+20)) = q
	xi = Fn2171(m, i, hF)
	a = m.M
	if xi == -1 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < og {
		goto bY
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = oh
	if oh != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bY:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hH
	xj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn2049(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hH
	xk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn2049(m, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	xl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2049(m, xl)
	a = m.M
	eQ = eM
	eR = bS
	h7 = b + 152
	eS = ch
	goto av
fJ:
	xy = m.Env.PyObject_GetAttr(m, a5, or)
	a = m.M
	cj = xy
	goto fK
fL:
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto bZ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ou
	if ou != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bZ:
	xz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xA = Fn2093(m, xz, cj)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ov {
		goto b0
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ow
	if ow != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b0:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2094(m, ci, xB, dc, xC)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dd
	if xA == 0 {
		ae = 130
		af = p
		ag = dd
		goto b
	}
	hR = m.G1
	Fn2071(m, hR+44195, 130, hR+2406)
	a = m.M
	Fn2179(m, ci, b+164, b+168, b+172)
	a = m.M
	de = 132
	xD = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[47])))
	a6 = Fn2062(m, xD)
	a = m.M
	if a6 == 0 {
		ae = de
		af = p
		ag = dd
		goto b
	}
	xE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	xF = m.G32
	if xE == xF {
		goto gm
	}
	oB = -2147483647
	oC = k0
	hU = 0
	df = a6
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hU
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xH
	dg = Fn2063(m, df, oC, oB)
	a = m.M
	Fn2049(m, hU)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oD {
		goto b1
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oE
	if oE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b1:
	dh = 0
	if dg == dh {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oF = 0
	Fn2104(m, dg, oF, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oG {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oH
	if oH != 0 {
		ae = de
		af = p
		ag = dh
		goto b
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	ae = de
	af = p
	ag = dh
	goto b
gm:
	hS = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < ox {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = ox + 1
gp:
	oy = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oy {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oy + 1
gq:
	oz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oz {
		goto b2
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oA
	if oA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b2:
	oB = 2
	oC = b + 140
	hU = hT
	df = hS
	goto gn
e9:
	xN = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(xN)))
	if 1073741823 < eW {
		goto b3
	}
	xO = m.G5
	*(*int32)(unsafe.Add(a, uint32(xO))) = eW + 1
	if eW == 1073741823 {
		goto b3
	}
	xP = m.G5
	*(*int32)(unsafe.Add(a, uint32(xP))) = eW + 2
b3:
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		oP = ia
		goto gr
	}
	oO = ia + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = oO
	oP = oO
gr:
	xQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oQ = m.G5
	if 1 <= xQ {
		goto gs
	}
	b0 = oQ
	e2 = eT
	e3 = eU
	b1 = oQ
	iA = oP
gt:
	if 1073741823 < iA {
		goto b4
	}
	pP = iA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = pP
	if pP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b4:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bc != 0 {
		goto gu
	}
	bo = c
	bp = 155
	bq = n
	br = h
	bs = k
	bt = e2
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = e3
	bD = a9
	bE = L
	bF = b1
	bG = b0
	Z = h9
	aa = 0
	goto g
l:
	au = c
	av = ck
	aw = n
	ax = h
	ay = k
	az = eX
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = eY
	aJ = a9
	aK = L
	aL = r
	aM = v
	aN = cl
	aO = 0
	aP = i
	goto i
gs:
	oR = 0
	oS = m.G5
	v = oS
	eX = eT
	eY = eU
	oT = oR
	r = oS
	ib = oR
gv:
	xR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(xR+ib)))
	oU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oU {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = oU + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	oV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xS = m.G13
	if oV == xS {
		goto gx
	}
	xT = m.G11
	if oV != xT {
		goto gy
	}
	oW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oW != 2 {
		di = oW
		goto b5
	}
	oX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < oY {
		oZ = oX
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = oY + 1
	xU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	oZ = xU
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < o0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = o0 + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = id
b6:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o7 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < o7 {
		goto b7
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = o8
	if o8 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
az:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, eY)
	a = m.M
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ph
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2049(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ph
	x6 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x6)+87)))
	if x7&16 != 0 {
		goto gB
	}
	o = bU
gC:
	yc = m.G5
	if r != yc {
		goto gD
	}
	pl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pl {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pl + 1
gE:
	yd = m.G5
	pm = *(*int32)(unsafe.Add(a, uint32(yd)))
	if 1073741823 < pm {
		goto b8
	}
	ye = m.G5
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ye))) = pn
	if pn != 0 {
		goto b8
	}
	yf = m.G5
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
b8:
	po = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < po {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = po + 1
gF:
	pp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pp {
		ba = s
		bb = o
		goto m
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pq
	if pq != 0 {
		ba = s
		bb = o
		goto m
	}
gG:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = s
	bb = o
m:
	pO = oT + 1
	yu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pO < yu {
		v = ba
		eX = s
		eY = o
		oT = pO
		r = bb
		ib = ib + 4
		goto gv
	}
	yv = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = ba
	e2 = s
	e3 = o
	b1 = bb
	iA = yv
	goto gt
b9:
	cp = c
	cq = 148
	cr = n
	cs = h
	ct = k
	cu = s
	cv = a7
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = a8
	cD = o
	cE = a9
	cF = L
	cG = r
	cH = v
	cI = 0
	cJ = ps
	cK = i
	goto o
j:
	au = c
	av = bV
	aw = n
	ax = h
	ay = k
	az = bW
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = bX
	aJ = a9
	aK = L
	aL = r
	aM = bY
	aN = 0
	aO = bZ
	aP = i
	goto i
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pc
	pM = m.G1
	if im != 0 {
		goto gI
	}
	pN = 29060
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pM + pN
	yr = m.G34
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pM+55889, b+80)
	a = m.M
	ck = eZ
	cl = in
	goto l
gy:
	eZ = 141
	N = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if N != 0 {
		goto gK
	}
	ck = eZ
	cl = 0
	goto l
gL:
	ig = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ig
	o5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < o5 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = o5 + 1
gM:
	ih = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	o6 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < o6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = o6 + 1
	goto b6
b5:
	if di < 3 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xV = m.G1
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, xV+106887, b+48)
	a = m.M
	ck = 141
	cl = 0
	goto l
gx:
	o1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if o1 == 2 {
		goto gL
	}
	di = o1
	goto b5
gN:
	ie = 0
	o2 = 141
	if di < ie {
		ck = o2
		cl = ie
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	o3 = m.G1
	if di == 1 {
		goto gO
	}
	o4 = 29060
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o3 + o4
	xZ = m.G34
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_Format(m, x0, o3+55889, b+64)
	a = m.M
	ck = o2
	cl = ie
	goto l
gO:
	o4 = 107423
	goto gP
gK:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o9 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < o9 {
		goto ca
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = pa
	if pa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ca:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ik
	x2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	il = *(*int32)(unsafe.Add(a, uint32(x2)+112))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	if im == ik {
		pc = ik
		goto gQ
	}
	pb = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pb
	if pb != 0 {
		goto gR
	}
	pc = 1
gQ:
	pd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pd {
		goto cb
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pe
	if pe != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cb:
	in = 0
	x3 = Fn2165(m)
	a = m.M
	if x3 == in {
		goto gH
	}
	ck = eZ
	cl = in
	goto l
gR:
	x4 = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	x5 = Fn2166(m, x4, 2)
	a = m.M
	if !(0 <= x5) {
		bV = eZ
		bW = eX
		bX = eY
		bY = v
		bZ = N
		goto j
	}
	pf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pf {
		goto az
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pg
	if pg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto az
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x9
	ya = m.G42
	yb = Fn2063(m, ya, b+144, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = yb
	Fn2049(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	pi = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if pi == 0 {
		bV = 143
		bW = s
		bX = bU
		bY = v
		bZ = e0
		goto j
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pj {
		goto cc
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pk
	if pk != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	o = pi
	goto gC
gD:
	e1 = 0
	pr = Fn2181(m, s, v)
	a = m.M
	if !(e1 <= pr) {
		bV = 147
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	if pr == 0 {
		goto gS
	}
	io = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = io
	ps = 0
	if io == ps {
		goto b9
	}
	pt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pt {
		ip = io
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pt + 1
	yg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ip = yg
gT:
	*(*int32)(unsafe.Add(a, uint32(ip)+16)) = r
	pu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pu {
		iq = ip
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = pu + 1
	yh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = yh
gU:
	*(*int32)(unsafe.Add(a, uint32(iq)+20)) = v
	yi = Fn2171(m, L, iq)
	a = m.M
	if yi == -1 {
		goto b9
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pv = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < pv {
		goto cd
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = pw
	if pw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < px {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = px + 1
gV:
	py = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ce:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = pA + 1
gW:
	pB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pB {
		ba = s
		bb = o
		goto m
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pC
	if pC == 0 {
		goto gG
	}
	ba = s
	bb = o
	goto m
gS:
	yj = m.G5
	if v != yj {
		goto gX
	}
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[50])))
	is = Fn2062(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	it = 152
	ym = m.G5
	if is == 0 {
		bV = it
		bW = s
		bX = o
		bY = ym
		bZ = e1
		goto j
	}
	iu = 0
	iv = Fn2182(m, is, o, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iv
	yn = m.G5
	if iv == iu {
		bV = it
		bW = s
		bX = o
		bY = yn
		bZ = iu
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pD = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pD {
		goto cf
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = pE
	if pE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cf:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ix
	pF = Fn2182(m, r, iv, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pF
	yo = m.G5
	if pF == ix {
		bV = it
		bW = s
		bX = o
		bY = yo
		bZ = ix
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pG = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pG {
		goto cg
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pH
	if pH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	yq = m.G5
	ba = yq
	bb = yp
	goto m
gX:
	iz = Fn2182(m, r, o, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iz
	if iz == 0 {
		bV = 154
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	pK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ba = v
	bb = iz
	goto m
gI:
	pN = 107423
	goto gJ
gu:
	pQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pQ {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pQ + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = b1
	pR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pR {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = pR + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = b0
	yw = Fn2171(m, L, bc)
	a = m.M
	if yw == -1 {
		pS = 0
		au = c
		av = 155
		aw = n
		ax = h
		ay = k
		az = e2
		aA = a7
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = a8
		aI = e3
		aJ = a9
		aK = L
		aL = b1
		aM = b0
		aN = pS
		aO = pS
		aP = bc
		goto i
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pT {
		goto cj
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pU
	if pU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cj:
	pV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pV {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pV + 1
g0:
	dZ = b
	d0 = c
	d1 = n
	d2 = h
	d3 = k
	d4 = e2
	d5 = a7
	d6 = l
	d7 = e
	d8 = F
	d9 = G
	ea = H
	eb = i
	ec = a8
	ed = e3
	ee = a9
	ef = L
	eg = b1
	eh = b0
	ei = L
	goto cK
dS:
	p7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p7 == 0 {
		goto ck
	}
	yE = m.G20
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, p7, yF)
	a = m.M
	if yG != 0 {
		goto g1
	}
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p8
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = p8
	dY = B
	goto n
ck:
	iE = Fn2074(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iE
	if iE != 0 {
		b2 = iE
		goto dU
	}
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
g1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
dV:
	yK = m.Env.PyObject_GetAttr(m, b2, p9)
	a = m.M
	iF = yK
	goto dW
dX:
	qc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qc {
		goto cl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qd
	if qd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cl:
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qe
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yL = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	yM = m.G32
	if yL != yM {
		bf = qe
		e7 = -2147483647
		e8 = k0
		goto aA
	}
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qf {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qf + 1
g2:
	qg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < qg {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = qg + 1
g3:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iH
	iJ = 2
	iK = b + 140
	qh = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qh {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = qi
	if qi != 0 {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
	bf = dq
	e7 = iJ
	e8 = iK
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	yN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yO = Fn2063(m, yN, e8, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yO
	if bf == 0 {
		goto aB
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qj {
		goto aB
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qk
	if qk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aB:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ql = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ql {
		goto cm
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = qm
	if qm != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cm:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qn
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == 0 {
		dP = c
		dQ = qb
		dR = be
		dS = h
		dT = k
		dU = C
		dV = D
		dW = l
		dX = qn
		dY = B
		goto n
	}
	if h == 0 {
		goto aC
	}
	qo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qo {
		goto aC
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qp
	if qp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	yP = m.G5
	yQ = m.G14
	yR = m.G26
	iM = base.B2i32(j == yR)
	qr = iM | (base.B2i32(j == yQ) | base.B2i32(j == yP))
	qs = k
	bg = C
	aq = D
	aj = l
	qt = qq
g4:
	bh = qs
	qu = qt
g5:
	if qr != 0 {
		qx = iM
		goto cn
	}
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qv <= qw {
		qx = qw
		goto cn
	}
	fg = 93
	fh = bh
	fi = 0
	fj = qv
	goto D
g6:
	zh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zi = m.G11
	zj = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[31])))
	if zh != zi {
		goto g7
	}
	zk = Fn2183(m, j, iT)
	a = m.M
	ak = zk
co:
	qW = 101
	if ak == 0 {
		ff = qW
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	qX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qX {
		qY = ak
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = qX + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qY = zr
g8:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qY
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[51])))
	zu = m.Env.PyObject_VectorcallMethod(m, zt, b+140, int32(-2147483647), iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zu
	fc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fc == iU {
		goto aD
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < qZ {
		goto aD
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = q0
	if q0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < q1 {
		goto cp
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = q2
	if q2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cp:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bi == 0 {
		ff = qW
		goto E
	}
	if bg == 0 {
		goto aE
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q3 {
		goto aE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q4
	if q4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zw = m.G11
	zx = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[31])))
	if zv != zw {
		goto g9
	}
	zy = Fn2183(m, j, iV)
	a = m.M
	al = zy
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	if al == 0 {
		rm = iO
		goto a9
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q5 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = q5 + 1
ha:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q6
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	zH = m.Env.PyObject_VectorcallMethod(m, zG, b+140, int32(-2147483647), q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zH
	q7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q7 {
		goto cr
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = q8
	if q8 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cr:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	q9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < q9 {
		goto cs
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = ra
	if ra != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cs:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b3 == fd {
		rm = fd
		goto a9
	}
	if aq == 0 {
		goto aF
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rb {
		goto aF
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = rc
	if rc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zJ = m.G11
	zK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[31])))
	if zI != zJ {
		goto hb
	}
	zL = Fn2183(m, j, iX)
	a = m.M
	as = zL
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	if as != 0 {
		goto hc
	}
	P = 0
	dr = 103
	ds = z
	dt = bi
	du = b3
	dv = aj
	dw = P
	dx = P
	dy = P
	dz = P
	dA = P
	dB = P
	dC = P
	dD = P
	dE = P
	dF = P
	dG = P
	dH = P
	dI = fd
	goto q
cn:
	if qx == 0 {
		n = be
		h = j
		k = bh
		C = bg
		D = aq
		l = aj
		bM = p1
		goto dO
	}
	yS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yT = m.G11
	yU = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[31])))
	if yS != yT {
		goto hd
	}
	yV = Fn2183(m, j, iN)
	a = m.M
	K = yV
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	iO = 0
	if K != 0 {
		goto he
	}
	fg = 94
	fh = bh
	fi = 0
	fj = iO
	goto D
hd:
	yW = m.G5
	if iN == yW {
		yX = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		yY = Fn2184(m, j, yX)
		a = m.M
		K = yY
		goto cu
	}
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	y1 = m.Env.PyObject_VectorcallMethod(m, y0, b+140, int32(-2147483646), int32(0))
	a = m.M
	K = y1
	goto cu
he:
	if bh == 0 {
		goto aG
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qy {
		goto aG
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qz
	if qz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aG:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qA
	if qu&1 == qA {
		goto hf
	}
	z = K
hg:
	y6 = m.G26
	if z == y6 {
		goto cv
	}
	y7 = m.G14
	if z == y7 {
		goto cv
	}
	y8 = m.G5
	if z != y8 {
		goto hh
	}
cv:
	y9 = m.G26
	qL = base.B2i32(z == y9)
hi:
	if qL == 0 {
		goto hj
	}
	iR = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iR
	qM = 99
	if iR == 0 {
		ff = qM
		goto E
	}
	qN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qN {
		ar = iR
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qN + 1
	za = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = za
hk:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = z
	zb = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(zb)))
	if fa < 1073741824 {
		goto hl
	}
	zc = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = zc
cw:
	ze = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = ze
	qP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qP <= fb {
		goto cx
	}
	if fb <= qP>>1 {
		goto cx
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qQ {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qQ + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fb + 1
	zf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zf+fb<<2))) = ar
hn:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qR = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qR {
		goto cy
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = qS
	if qS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
hj:
	if qr != 0 {
		qV = iM
		goto cz
	}
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qT <= qU {
		qV = qU
		goto cz
	}
	rn = 100
	ro = qT
	goto a8
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	qB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qB {
		qC = K
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qB + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qC = y2
ho:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qC
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[53])))
	qD = m.Env.PyObject_VectorcallMethod(m, y4, b+140, int32(-2147483647), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qD
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e9 == iP {
		iQ = qD
		goto hp
	}
	qE = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qE {
		goto cA
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qF
	if qF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cA:
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iQ = y5
hp:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qG
	if iQ == 0 {
		O = 0
		dr = 96
		ds = K
		dt = bg
		du = aq
		dv = aj
		dw = O
		dx = O
		dy = O
		dz = O
		dA = O
		dB = O
		dC = O
		dD = O
		dE = O
		dF = O
		dG = O
		dH = qG
		dI = O
		goto q
	}
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto cB
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qI
	if qI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	z = iQ
	goto hg
hh:
	qJ = 0
	qK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if qJ <= qK {
		qL = qK
		goto hi
	}
	rn = 98
	ro = qJ
	goto a8
hl:
	qO = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = qO
	*(*int32)(unsafe.Add(a, uint32(qO))) = fa + 1
	if fa == 1073741823 {
		goto cw
	}
	zd = m.G5
	*(*int32)(unsafe.Add(a, uint32(zd))) = fa + 2
	goto cw
cx:
	zg = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if zg == -1 {
		ff = qM
		goto E
	}
	goto hn
cz:
	if qV == 0 {
		bh = z
		qu = 1
		goto g5
	}
	goto g6
g7:
	zl = m.G5
	if iT == zl {
		zm = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zn = Fn2184(m, j, zm)
		a = m.M
		ak = zn
		goto co
	}
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zq = m.Env.PyObject_VectorcallMethod(m, zp, b+140, int32(-2147483646), int32(0))
	a = m.M
	ak = zq
	goto co
g9:
	zz = m.G5
	if iV == zz {
		zA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zB = Fn2184(m, j, zA)
		a = m.M
		al = zB
		goto cq
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+140, int32(-2147483646), int32(0))
	a = m.M
	al = zE
	goto cq
hb:
	zM = m.G5
	if iX == zM {
		zN = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zO = Fn2184(m, j, zN)
		a = m.M
		as = zO
		goto ct
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zR = m.Env.PyObject_VectorcallMethod(m, zQ, b+140, int32(-2147483646), int32(0))
	a = m.M
	as = zR
	goto ct
hc:
	if aj == 0 {
		goto aH
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rd {
		goto aH
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = re
	if re != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iY
	iZ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iZ
	if iZ == iY {
		goto cC
	}
	rf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rf {
		i0 = iZ
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = rf + 1
	zS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i0 = zS
hq:
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = as
	rg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rg {
		i1 = i0
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = rg + 1
	zT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i1 = zT
hr:
	*(*int32)(unsafe.Add(a, uint32(i1)+20)) = b3
	rh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rh {
		co = i1
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rh + 1
	zU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	co = zU
hs:
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bi
	ri = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ri <= fe {
		goto cD
	}
	if fe <= ri>>1 {
		goto cD
	}
	rj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rj {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = rj + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fe + 1
	zV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zV+fe<<2))) = co
cE:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rk = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < rk {
		goto cF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = rl
	if rl != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	qs = z
	bg = bi
	aq = b3
	aj = as
	qt = 1
	goto g4
cC:
	goto dY
cD:
	zW = m.Env.PyList_Append(m, c, co)
	a = m.M
	if zW == -1 {
		goto cC
	}
	goto cE
	goto cE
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
	so = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[54])))
	eq = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[55])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[56])))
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
	Fn4659(m, rN+10886, bh, rN+1823)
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
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[54])))
	eB = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[57])))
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
	sO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[54])))
	eG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[58])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ic + 21168
	s1 = m.G4
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, ic+107063, b)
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
	tc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[54])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[60])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[61])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[62])))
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
	zT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[65])))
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
	pk = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[66])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[67])))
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
	xY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[54])))
	f8 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[68])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[69])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[70])))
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
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[71])))
	if xi == 0 {
		goto bo
	}
	xj = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[72])))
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
	v6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[54])))
	fy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[73])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[72])))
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
	wm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[54])))
	fG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[74])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[72])))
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
	wC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[54])))
	fM = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[75])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[76])))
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
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[77])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[78])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[67])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[67])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[67])))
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
	je = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[79])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[80])))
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
	jn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[81])))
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
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[81])))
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
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[82])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[83])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[84])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[80])))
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
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[85])))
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
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[71])))
	if uv == 0 {
		goto br
	}
	uw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[67])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[86])))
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
	uI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[54])))
	fd = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[87])))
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
	jL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[88])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[89])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[71])))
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
	kd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[78])))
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
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[85])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[78])))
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
	kp = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[90])))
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
	vp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[54])))
	fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[68])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[91])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[92])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[78])))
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
	vN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[54])))
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[93])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[78])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[94])))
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
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[95])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[96])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[67])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[79])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[72])))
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
	xx = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[81])))
	xy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[97])))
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
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[82])))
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
	xN = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[99])))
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
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[85])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[67])))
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
	of = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[100])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[67])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[101])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[67])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[101])))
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
	om = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[83])))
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
	yH = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[54])))
	ge = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[68])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[102])))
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
	y0 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[54])))
	gm = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[103])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[67])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[86])))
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
	yR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[54])))
	gh = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[104])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[105])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[67])))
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
	po = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[67])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[79])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[106])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[107])))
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
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[95])))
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
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[85])))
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
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bM, b, ad, H, I, ae, J, af, K, ag, L, bN, bO, ah, bP int32
	var ai, bQ, aj, N, ak, bR, al, bS, am, O, bT, v, bU, bV, bW, w int32
	var an, ao, x, ap, aq, y, ar, P, Q, R, as, bX, at, bY, au, S int32
	var bZ, av, b0, aw, f, d, ax, b1, b2, b3, T, b4, p, ay, l, b5 int32
	var az, aA, aB, b6, b7, b8, z, aC, aD, A, aE, aF, aG, aH, b9, ca int32
	var cb, aI, g, cc, cd, U, V, aJ, aK, aL, aM, aN, aO, q, n, aP int32
	var c, aQ, aR, aS, aT, ce, cf, cg, ch, aU, aV, aW, aX, ci, W, cj int32
	var r, aY, aZ, ck, cl, cm, a0, a1, a2, a3, h, cn, co, X, Y, a4 int32
	var a5, a6, a7, o, a8, s, a9, ba, bb, bc, bd, be, bf, j, cp, bg int32
	var cq, bh, cr, cs, bi, bj, bk, ct, cu, cv, cw, bl, bm, cx, cy, bn int32
	var bo, Z, bp, bq, aa, i, cz, br, cA, bs, cB, cC, bt, bu, bv, ab int32
	var bw, cD, cE, cF, cG, bx, cH, by, cI, cJ, bz, bA, bB, B, C, bC int32
	var bD, e, bE, cK, D, ac, bF, k, E, bG, bH, F, bI, bJ, G, bK int32
	var bL, t int32
	var cL, cM int64
	_, _, _, _ = bW, b5, b8, cF
	u = 0
	bM = m.G0
	b = bM - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ad = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	if l3 == u {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70881
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	az = l + 7696
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto N
	}
	aA = 3
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto P
	}
	aB = l + 29060
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+106803, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aG = m.G1
	Fn10762(m, aG+70843, 599, aG+3421)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		t = k
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		t = k
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = k
	goto d
u:
	if 1073741823 < ac {
		k = D
		goto b
	}
	bF = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		k = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = D
	goto b
a:
	bE = m.G1
	Fn10762(m, bE+70843, e, bE+3421)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	D = 0
	ac = cK
	goto u
v:
	if aW == 0 {
		goto R
	}
	aX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[110])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[112])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ci, W, cj)
	a = m.M
	if r == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	h = r
w:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = m.G32
	if cn == co {
		goto T
	}
	o = 0
	a8 = b + 84
	s = h
	a9 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ba = 0
	bb = Fn10754(m, s, a8, a9, ba)
	a = m.M
	if o == ba {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if bb != 0 {
		j = bb
		goto l
	}
	e = 601
	goto a
m:
	aV = m.G1
	Fn10762(m, aV+70843, 600, aV+3421)
	a = m.M
	k = 0
	goto b
n:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto V
	}
	aN = -2147483647
	aO = b + 84
	q = g
	n = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = 0
	c = Fn10754(m, q, aO, aN, aP)
	a = m.M
	if n == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if c == 0 {
		goto m
	}
	ce = m.G26
	if f == ce {
		goto z
	}
	cf = m.G14
	if f == cf {
		goto z
	}
	cg = m.G5
	if f != cg {
		goto X
	}
z:
	ch = m.G26
	aW = base.B2i32(f == ch)
	goto v
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aH, ca)
	a = m.M
	if cb == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aI = Fn10769(m, T)
	a = m.M
	if aI == 0 {
		goto m
	}
	g = aI
	goto n
e:
	ax = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[110])))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[111])))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b3, T, b4)
	a = m.M
	if p == 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	g = p
	goto n
q:
	switch l2 + -1 {
	case 0:
		P = 0
		Q = u
		goto A
	case 1:
		aq = u
		goto B
	case 2:
		goto aa
	default:
		goto K
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	L = 0
	bN = m.G1
	bO = Fn10951(m, l3, l1+l2<<2, b+80, L, b+96, l2, H, bN+70881, L)
	a = m.M
	if bO < L {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah != 0 {
		N = ah
		goto ab
	}
	bP = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ai {
		goto ac
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai + 1
ac:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	N = aj
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		O = ak
		goto ad
	}
	bR = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < al {
		goto ae
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = al + 1
ae:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	O = am
ad:
	if l2 != 0 {
		f = N
		d = O
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bT != 0 {
		f = N
		d = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 70881
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 107423
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, v+106803, b+48)
	a = m.M
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto s
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto t
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto aj
	}
	bX = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < at {
		goto ak
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	S = au
aj:
	if Q != 0 {
		f = S
		d = Q
		goto e
	}
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto al
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
al:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = S
	d = aw
	goto e
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	P = y
	Q = aq
	goto A
aa:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aq = x
	goto B
L:
	az = l + 8377
	goto M
N:
	aA = 1
	goto O
P:
	aB = l + 107423
	goto Q
V:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aN = 2
	aO = b + 80
	q = U
	n = V
	goto W
X:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aU {
		aW = aU
		goto v
	}
	e = 601
	goto a
l:
	cp = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if bh == 0 {
		goto aq
	}
	cr = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cr
ar:
	if 0 <= bi {
		goto as
	}
	B = j
	C = 601
at:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		e = C
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = C
	goto a
R:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		j = a1
		goto l
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	j = a3
	goto l
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto D
	}
	ck = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aZ, cl)
	a = m.M
	if cm != 0 {
		goto au
	}
	e = 601
	goto a
D:
	a0 = Fn10769(m, W)
	a = m.M
	if a0 != 0 {
		h = a0
		goto w
	}
	e = 601
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
T:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 + 1
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	o = Y
	a8 = b + 80
	s = X
	a9 = 2
	goto U
aq:
	cs = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cs
	goto ar
as:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ct = m.G26
	if d == ct {
		goto G
	}
	cu = m.G14
	if d == cu {
		goto G
	}
	cv = m.G5
	if d != cv {
		goto ax
	}
G:
	cw = m.G26
	bm = base.B2i32(d == cw)
ay:
	if bm == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G27
	if cx != cy {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn < 1073741824 {
		bq = bn
		aa = d
		goto H
	}
	i = d
p:
	cz = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[114])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bs == 0 {
		goto aB
	}
	cB = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, i)
	a = m.M
	bt = cB
aC:
	if 0 <= bt {
		goto aD
	}
	B = i
	C = 602
	goto at
ax:
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	e = 602
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
	i = aa
	goto p
az:
	Z = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		i = Z
		goto p
	}
	bq = bp
	aa = Z
	goto H
aA:
	bo = m.Env.PyNumber_Long(m, d)
	a = m.M
	if bo != 0 {
		i = bo
		goto p
	}
	e = 602
	goto a
aB:
	cC = m.Env.PyObject_SetAttr(m, c, br, i)
	a = m.M
	bt = cC
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ab != 0 {
		goto aE
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 59568
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bw+67870, b+32)
	a = m.M
aF:
	e = 603
	goto a
aE:
	cG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if by == 0 {
		goto aG
	}
	cI = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, ab)
	a = m.M
	bz = cI
aH:
	if bz < 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA <= 1073741823 {
		goto aI
	}
	k = c
	goto b
aG:
	cJ = m.Env.PyObject_SetAttr(m, c, bx, ab)
	a = m.M
	bz = cJ
	goto aH
aI:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	D = c
	ac = bB
	goto u
}
