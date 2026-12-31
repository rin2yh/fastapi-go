//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p25"
	"unsafe"
)

func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn383(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn384(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10591, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn384(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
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
	sK = m.Env.PyErr_Format(m, sJ, hz+56032, b+256)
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
	sC = m.Env.PyErr_Format(m, sB, sz+107293, b+224)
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
	sF = m.Env.PyErr_Format(m, sE, hm+56032, b+240)
	a = m.M
	cc = ew
	goto m
el:
	hn = 107829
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
	hA = 107829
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
	tI = m.Env.PyErr_Format(m, tH, tF+107293, b+128)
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
	tN = m.Env.PyErr_Format(m, tM, ja+56032, b+144)
	a = m.M
	tO = m.G5
	bq = k
	br = eU
	bs = ba
	bt = 0
	bu = tO
	goto i
fp:
	jb = 107829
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
	vX = m.Env.PyErr_Format(m, vW, lR+56032, b+208)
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
	u4 = m.Env.PyErr_Format(m, u3, u1+107293, b+176)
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
	u9 = m.Env.PyErr_Format(m, u8, kC+56032, b+192)
	a = m.M
	va = m.G5
	bQ = e6
	bR = bn
	bS = l
	bT = va
	goto k
f9:
	kD = 107829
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
	lS = 107829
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
	wI = m.Env.PyErr_Format(m, wH, wF+107293, b+80)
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
	wL = m.Env.PyErr_Format(m, wK, m6+56032, b+96)
	a = m.M
	dH = fq
	goto H
gN:
	m7 = 107829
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
	xq = m.Env.PyErr_Format(m, xp, ow+56032, b+112)
	a = m.M
	cO = bd
	cP = cH
	cQ = fB
	goto q
g3:
	ox = 107829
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
	xv = m.Env.PyErr_Format(m, xu, oK+56032, b+160)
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
	oL = 107829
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
	y2 = m.Env.PyErr_Format(m, y1, yZ+72129, b)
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
	x2 = m.Env.PyErr_Format(m, x1, pV+56032, b+48)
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
	xU = m.Env.PyErr_Format(m, xT, xR+107293, b+16)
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
	xX = m.Env.PyErr_Format(m, xW, pI+56032, b+32)
	a = m.M
	aq = fU
	ar = bg
	goto c
hL:
	pJ = 107829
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
	pW = 107829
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
func Fn1123(m *base.Module, l0 int32) int32 {
	a := m.M
	var sF, b, gQ, gR, gS, sG, eO, sH, ca, gT, gU, sI, sJ, sK, gV, eP int32
	var aZ, sL, sM, dt, du, gW, gX, gY, gZ, cb, by, g0, g1, g2, c, g3 int32
	var g4, g5, g6, g7, eQ, bd, I, eR, e, F, t, sN, sO, sP, sQ, g8 int32
	var g9, ha, a0, sR, eS, be, sS, hb, eT, hc, eU, hd, sT, bf, J, N int32
	var he, hf, sU, eV, sV, cc, hg, hh, sW, sX, sY, hi, eW, dv, hj, hk int32
	var sZ, eX, a1, s0, s1, dw, dx, hl, hm, hn, ho, cd, hp, bz, hq, u int32
	var hr, hs, ht, hu, ce, dy, hv, s2, s3, hw, hx, dz, hy, s4, hz, eY int32
	var hA, hB, cf, s5, s6, s7, s8, eZ, hC, hD, s9, ta, tb, cg, hE, e0 int32
	var hF, e1, hG, hH, O, hI, hJ, e2, tc, e3, bA, hK, hL, hM, hN, hO int32
	var td, hP, hQ, te, tf, tg, th, ti, hR, hS, K, hT, hU, ch, hV, hW int32
	var tj, tk, hX, dA, hY, tl, hZ, tm, tn, to, e4, dB, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, ci, h, ak, a2, g, dC, h9, ia, dD, ib, ic int32
	var dE, id, ie, ig, ih, a3, e5, ii, bB, ij, bC, ik, aB, k, il, tp int32
	var e6, tq, cj, im, in, tr, ts, tt, io, aC, tu, ip, tv, iq, tw, tx int32
	var p, ir, is, ty, tz, tA, tB, it, tC, iu, e7, iv, e8, e9, iw, ix int32
	var fa, iy, tD, ck, iz, fb, fc, iA, tE, iB, fd, bD, tF, tG, tH, dF int32
	var fe, iC, ff, iD, tI, iE, fg, iF, tJ, iG, cl, fh, tK, dG, iH, iI int32
	var tL, tM, dH, iJ, iK, iL, iM, iN, iO, cm, iP, tN, iQ, tO, iR, iS int32
	var tP, bE, dI, a4, iT, tQ, fi, tR, cn, iU, iV, tS, tT, tU, tV, tW int32
	var iW, bg, iX, iY, tX, iZ, i0, i1, i2, i3, i4, tY, fj, tZ, co, i5 int32
	var i6, t0, t1, t2, t3, t4, i7, aD, t5, t6, fk, fl, i8, i9, ja, jb int32
	var jc, cp, bF, jd, i, je, jf, jg, jh, t7, bh, a5, ji, t8, t9, jj int32
	var jk, dJ, jl, ua, jm, fm, jn, jo, cq, ub, uc, ud, ue, uf, fn, ug int32
	var jp, jq, uh, ui, uj, uk, dK, jr, fo, js, fp, jt, ju, cr, cs, jv int32
	var jw, ul, P, ct, cu, cv, cw, fq, jx, jy, um, fr, a6, cx, jz, un int32
	var uo, up, jA, jB, jC, jD, jE, l, f, uq, jF, ur, jG, us, jH, jI int32
	var ut, uu, uv, uw, jJ, jK, ux, bi, jL, q, jM, uy, jN, uz, uA, uB int32
	var uC, cy, fs, jO, jP, uD, jQ, uE, uF, uG, uH, uI, jR, uJ, jS, uK int32
	var cz, jT, uL, jU, uM, dL, jV, jW, uN, jX, uO, jY, uP, uQ, v, uR int32
	var cA, jZ, uS, ft, uT, cB, j0, j1, uU, uV, uW, uX, uY, j2, aE, uZ int32
	var j3, u0, j4, u1, u2, aF, u3, j5, j6, u4, u5, fu, fv, j7, j8, j9 int32
	var ka, cC, bG, kb, kc, u6, u7, al, kd, ke, kf, kg, u8, u9, va, kh int32
	var dM, ki, vb, kj, vc, vd, ve, vf, kk, dN, vg, kl, km, kn, ko, kp int32
	var kq, kr, ks, vh, kt, ku, kv, vi, fw, vj, cD, kw, kx, vk, vl, vm int32
	var vn, vo, ky, aG, vp, vq, fx, fy, kz, kA, kB, kC, cE, bH, kD, kE int32
	var vr, vs, j, kF, kG, kH, kI, vt, bI, bJ, kJ, vu, vv, kK, kL, dO int32
	var kM, vw, kN, fz, kO, kP, cF, vx, vy, vz, vA, vB, fA, vC, kQ, kR int32
	var vD, vE, vF, vG, dP, kS, fB, kT, kU, fC, kV, cG, cH, kW, kX, vH int32
	var Q, kY, kZ, vI, fD, bK, cI, k0, vJ, vK, vL, k1, k2, k3, k4, k5 int32
	var am, L, k6, k7, k8, k9, la, vM, fE, vN, cJ, lb, lc, vO, vP, vQ int32
	var vR, vS, ld, an, vT, fF, bL, fG, le, vU, vV, vW, fH, fI, lf, lg int32
	var lh, li, cK, bM, lj, lk, ao, ll, lm, ln, lo, lp, lq, vX, dQ, vY int32
	var vZ, lr, dR, ls, v0, lt, v1, v2, v3, v4, lu, dS, v5, lv, lw, lx int32
	var ly, lz, lA, v6, lB, v7, lC, v8, v9, w, wa, cL, lD, wb, fJ, wc int32
	var cM, lE, lF, wd, we, wf, wg, wh, lG, aH, wi, lH, wj, lI, wk, wl int32
	var aI, wm, lJ, lK, wn, wo, fK, fL, lL, lM, lN, lO, bN, cN, lP, lQ int32
	var wp, wq, ap, lR, lS, lT, lU, wr, lV, ws, wt, lW, dT, lX, wu, lY int32
	var wv, ww, wx, wy, lZ, dU, wz, l1, l2, l3, l4, l5, l6, l7, l8, wA int32
	var l9, ma, mb, dV, dW, dX, dY, dZ, mc, md, me, mf, mg, mh, mi, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, wB, wC, mt, mu, wD, wE, wF int32
	var wG, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, cO, mI int32
	var r, mJ, wH, mK, wI, wJ, wK, wL, cP, fM, mL, mM, wM, mN, wN, wO int32
	var wP, wQ, wR, mO, wS, mP, wT, cQ, mQ, wU, mR, fN, d0, mS, mT, wV int32
	var wW, mU, d1, mV, wX, mW, wY, wZ, w0, fO, d2, mX, mY, w1, mZ, w2 int32
	var m0, w3, w4, H, fP, m1, w5, fQ, w6, cR, m2, m3, w7, w8, w9, m4 int32
	var aJ, xa, m5, xb, m6, xc, xd, aK, m7, m8, xe, xf, fR, fS, m9, na int32
	var nb, nc, cS, bO, nd, ne, xg, xh, aq, nf, ng, nh, ni, nj, xi, xj int32
	var nk, d3, nl, xk, nm, xl, xm, xn, nn, d4, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, xo, fT, xp, cT, nx, ny, xq, xr, xs, nz, aL, xt, xu int32
	var fU, fV, nA, nB, nC, nD, bP, cU, nE, nF, xv, xw, x, nG, nH, nI int32
	var nJ, bj, cV, nK, xx, xy, nL, nM, d5, nN, xz, nO, fW, nP, nQ, cW int32
	var xA, xB, xC, xD, fX, nR, nS, xE, xF, xG, d6, nT, fY, nU, fZ, nV int32
	var nW, cX, cY, nX, nY, R, f0, f1, nZ, n0, xH, f2, a7, cZ, n1, xI int32
	var xJ, n2, n3, n4, n5, n6, ar, G, n7, n8, n9, oa, xK, f3, a8, ob int32
	var xL, oc, od, oe, xM, xN, xO, xP, xQ, of, xR, xS, xT, og, oh, oi int32
	var xU, f4, xV, c0, oj, ok, xW, xX, xY, ol, as, d7, bQ, om, xZ, x0 int32
	var x1, f5, f6, on, oo, op, oq, c1, bR, or, os, Z, ot, ou, ov, ow int32
	var ox, oy, c2, x2, x3, oz, d8, oA, x4, oB, x5, x6, x7, f7, d9, oC int32
	var oD, oE, oF, x8, oG, x9, oH, ya, yb, aa, bS, oI, yc, f8, yd, c3 int32
	var oJ, oK, ye, yf, yg, oL, aM, yh, oM, yi, oN, yj, yk, aN, oO, oP int32
	var oQ, yl, ym, f9, ga, oR, oS, oT, oU, bT, oV, c4, oW, yn, yo, bU int32
	var oX, oY, oZ, o0, o1, gb, gc, gd, yp, o2, o3, o4, o5, ea, eb, ec int32
	var ed, S, T, U, ee, o6, o7, o8, ef, o9, pa, pb, eg, pc, pd, pe int32
	var eh, pf, pg, ph, pi, pj, pk, pl, ge, gf, gg, ei, ej, ek, el, pm int32
	var pn, em, en, eo, gh, po, pp, pq, gi, yq, pr, ps, yr, ys, yt, gj int32
	var gk, pt, pu, c5, c6, ep, eq, er, pv, pw, px, py, pz, pA, c7, c8 int32
	var c9, da, db, dc, pB, pC, pD, yu, gl, yv, gm, pE, pF, yw, yx, yy int32
	var gn, yz, pG, bV, bW, bX, bY, gp, bk, bl, bm, pH, bZ, b0, b1, b2 int32
	var b3, pI, aO, aP, aQ, aR, aS, aT, aU, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, pJ, es, pK, pL, pM, pN, pO, pP, pQ, pR, pS, n, d, V int32
	var yA, yB, yC, yD, pT, pU, pV, et, s, pW, pX, yE, pY, yF, yG, yH int32
	var yI, dd, gq, pZ, p0, yJ, p1, yK, yL, yM, yN, yO, p2, yP, p3, yQ int32
	var de, p4, yR, p5, df, p6, p7, p8, p9, qa, yS, gr, yT, dg, qb, qc int32
	var yU, yV, yW, qd, gs, a9, yX, yY, eu, ev, qe, qf, qg, qh, b4, dh int32
	var qi, qj, yZ, y0, y, qk, ql, qm, qn, bn, ba, qo, y1, y2, qp, qq int32
	var ew, qr, y3, qs, gt, qt, qu, di, y4, y5, y6, y7, gu, qv, qw, y8 int32
	var y9, za, dj, qx, gv, qy, gw, qz, qA, W, qB, qC, gx, zb, gy, b5 int32
	var qD, qE, qF, qG, qH, zc, qI, qJ, zd, ze, zf, qK, zg, zh, gz, qL int32
	var qM, z, qN, qO, at, qP, qQ, qR, qS, zi, gA, zj, dk, qT, qU, zk int32
	var zl, zm, qV, gB, qW, bo, ex, b6, qX, zn, zo, zp, zq, zr, b7, b8 int32
	var qY, qZ, gC, gD, q0, q1, bb, bp, ey, ez, au, q2, q3, q4, q5, q6 int32
	var q7, b9, zs, zt, q8, eA, q9, zu, ra, zv, zw, zx, gE, eB, rb, rc int32
	var rd, re, zy, rf, zz, rg, zA, zB, gF, bq, rh, zC, gG, zD, dl, ri int32
	var rj, zE, zF, zG, rk, gH, br, zH, rl, zI, rm, zJ, zK, aV, rn, ro int32
	var rp, zL, zM, dm, dn, rq, rr, gI, gJ, rs, rt, bc, bs, eC, eD, zN int32
	var zO, zP, ru, rv, rw, rx, aW, av, zQ, zR, ry, eE, rz, zS, rA, zT int32
	var zU, zV, gK, eF, rB, rC, rD, rE, rF, rG, eG, eH, X, Y, eI, rH int32
	var rI, rJ, rK, rL, rM, o, aX, zW, zX, zY, zZ, rN, rO, rP, rQ, z0 int32
	var gL, z1, do, rR, rS, z2, z3, z4, rT, gM, aY, z5, z6, rU, eJ, rV int32
	var z7, rW, z8, z9, Aa, gN, eK, rX, rY, rZ, r0, r1, r2, r3, r4, Ab int32
	var Ac, Ad, Ae, Af, r5, Ag, Ah, gO, r6, r7, r8, A, B, C, D, E int32
	var r9, sa, sb, sc, sd, se, gP, bt, aw, ax, bu, bv, bw, ay, az, aA int32
	var bx, eL, sf, sg, eM, sh, si, eN, sj, sk, sl, sm, sn, so, sp, sq int32
	var sr, ss, st, su, sv, dp, sw, dq, dr, ds, sx, sy, sz, sA, sB, sC int32
	var sD, sE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s8, tb, tg, tM, ue, uj, vA, vF, wF, xD, xG, xQ, yt, yy, y7, za
	_, _ = zf, Af
	sF = m.G0
	b = sF - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gQ + 1
dt:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gR
	gS = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	eO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[23])))
	sH = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eO, sH)
	a = m.M
	if ca == gR {
		goto du
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gT {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gT + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	aZ = ca
dw:
	sL = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	sM = m.G32
	if sL == sM {
		goto dx
	}
	cb = aZ
	by = 0
	g0 = -2147483648
	g1 = b + 268
dy:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = by
	c = Fn772(m, cb, g1, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	if by == g2 {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g4
	if g4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
P:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g6 {
		goto aY
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = g7
	if g7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	if c != 0 {
		goto dz
	}
	eQ = g5
aZ:
	bd = 0
	bt = l0
	aw = bd
	ax = eQ
	bu = bd
	bv = bd
	bw = 2044
	ay = bd
	az = bd
	aA = bd
	bx = bd
h:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eL == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if eM == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
R:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if eN == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
S:
	if aw == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	if aA == 0 {
		goto U
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sn {
		goto U
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = so
	if so != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	if az == 0 {
		goto V
	}
	sp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < sp {
		goto V
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = sq
	if sq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	if ay == 0 {
		goto W
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < sr {
		goto W
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ss
	if ss != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if ax == 0 {
		goto X
	}
	st = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < st {
		goto X
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = su
	if su != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	sv = m.G1
	Fn780(m, sv+8086, bw, sv+2244)
	a = m.M
	dp = bt
	sw = 0
	dq = bu
	dr = bv
	ds = bx
dA:
	if dq == 0 {
		goto Y
	}
	sx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sx {
		goto Y
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sy
	if sy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Y:
	if dr == 0 {
		goto Z
	}
	sz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sz {
		goto Z
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sA
	if sA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
Z:
	if ds == 0 {
		goto aa
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sB {
		goto aa
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sC
	if sC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aa:
	if dp == 0 {
		goto ab
	}
	sD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sD {
		goto ab
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sE
	if sE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ab:
	m.G0 = b + 288
	return sw
dz:
	I = b + 268
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	e = l0
	F = eR
	t = eR
a0:
	sN = m.G26
	if e == sN {
		goto a1
	}
	sO = m.G14
	if e == sO {
		goto a1
	}
	sP = m.G5
	if e != sP {
		goto dB
	}
a1:
	sQ = m.G26
	ha = base.B2i32(e == sQ)
dC:
	if ha == 0 {
		goto dD
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eS = sR
dE:
	be = *(*int32)(unsafe.Add(a, uint32(eS)))
	if be == 0 {
		goto dF
	}
	sS = m.G5
	if be != sS {
		goto dG
	}
dF:
	hb = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if hb != 0 {
		eS = hb
		goto dE
	}
	eT = 0
	bf = eT
	J = eT
	N = eT
dH:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = he
	hf = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[0])))
	eV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[24])))
	sV = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, sU, eV, sV)
	a = m.M
	if cc == he {
		goto dI
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hg + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cc
	a1 = cc
dK:
	s0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	s1 = m.G32
	if s0 == s1 {
		goto dL
	}
	cd = a1
	hp = -2147483647
	bz = 0
	hq = I
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bz
	u = Fn772(m, cd, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	if bz == 0 {
		goto ac
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hr {
		goto ac
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hs
	if hs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ht {
		goto a2
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hu
	if hu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a2:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	dy = 2047
	if u == ce {
		ci = ce
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	s2 = m.G13
	if hv == s2 {
		goto dN
	}
	s3 = m.G11
	if hv != s3 {
		goto dO
	}
	hw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hw != 2 {
		cf = hw
		goto a3
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hy {
		hz = hx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hy + 1
	s4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hz = s4
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dz
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < hA {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = hA + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eY
	e1 = dz
a4:
	hG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hG {
		goto a5
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hH
	if hH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	K = e1
ad:
	if F == 0 {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+276))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto a6
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = m.G11
	if tj != tk {
		goto dR
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hX <= dA {
		goto a7
	}
	if dA <= hX>>1 {
		goto a7
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = hY + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+dA<<2))) = K
s:
	if J == 0 {
		goto af
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto af
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h4 {
		goto ag
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = h5
	if h5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if N == 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h6 {
		n = ch
		d = t
		V = K
		goto i
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h7
	if h7 != 0 {
		n = ch
		d = t
		V = K
		goto i
	}
	pQ = ch
	pR = t
	pS = K
dT:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = pQ
	d = pR
	V = pS
i:
	yA = m.G26
	if n == yA {
		goto a8
	}
	yB = m.G14
	if n == yB {
		goto a8
	}
	yC = m.G5
	if n != yC {
		goto dU
	}
a8:
	yD = m.G26
	pV = base.B2i32(n == yD)
dV:
	if pV == 0 {
		goto a9
	}
	et = 0
	s = Fn948(m, n, et, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = s
	pW = 2074
	if s == et {
		X = et
		Y = pW
		goto b
	}
	pX = 0
	yE = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[13])))
	if s == pY {
		df = pX
		goto t
	}
	yF = m.G5
	if s != yF {
		goto dW
	}
	df = 1
t:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p6 {
		goto ba
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p7
	if p7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ba:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = p8
	if df == p8 {
		goto a9
	}
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = p9
	qa = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[0])))
	gr = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[14])))
	yT = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, yS, gr, yT)
	a = m.M
	if dg == p9 {
		goto dX
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qb {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = qb + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dg
	a9 = dg
dZ:
	yX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	yY = m.G32
	if yX == yY {
		goto d0
	}
	b4 = 0
	dh = a9
	qi = -2147483646
	qj = I
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = y0
	y = Fn772(m, dh, qj, qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = y
	if b4 == 0 {
		goto ah
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < qk {
		goto ah
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ql
	if ql != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	qm = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qm {
		goto bb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qn
	if qn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bb:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bn
	ba = 2077
	if y == bn {
		X = bn
		Y = ba
		goto b
	}
	qo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	y1 = m.G13
	if qo == y1 {
		goto d2
	}
	y2 = m.G11
	if qo != y2 {
		goto d3
	}
	qp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qp != 2 {
		di = qp
		goto bc
	}
	qq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qr {
		qs = qq
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = qr + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qs = y3
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ew
	gt = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < qt {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = qt + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gt
	gw = ew
bd:
	qz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qz {
		goto be
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qA
	if qA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	z = gw
ai:
	if V == 0 {
		goto aj
	}
	qN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qN {
		goto aj
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qO
	if qO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+276))
	qP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qP {
		goto bf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qQ
	if qQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qR
	qS = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[0])))
	gA = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[25])))
	zj = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, zi, gA, zj)
	a = m.M
	if dk == qR {
		goto d6
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qT {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = qT + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	bo = dk
d8:
	ex = 2078
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		A = at
		B = bn
		C = z
		D = ex
		E = d
		goto a
	}
	qX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qX {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qX + 1
d9:
	zn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(zn))) = z
	zo = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	zp = m.G32
	if zo == zp {
		goto ea
	}
	zq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	zr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bb = zr
	bp = zq
	ey = I
	ez = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bb
	au = Fn772(m, bp, ey, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = au
	if bb == 0 {
		goto al
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < q2 {
		goto al
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = q3
	if q3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	q4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < q4 {
		goto bg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = q5
	if q5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bg:
	q6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < q6 {
		goto bh
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = q7
	if q7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bh:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b9
	if au == b9 {
		A = at
		B = b9
		C = z
		D = ex
		E = d
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zt = m.G11
	if zs != zt {
		goto eb
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q8 <= eA {
		goto bi
	}
	if eA <= q8>>1 {
		goto bi
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q9 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = q9 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eA + 1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+eA<<2))) = au
u:
	rd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rd {
		goto bj
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = re
	if re != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bj:
	zy = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[10])))
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(zz)+72))
	if rg == 0 {
		goto ed
	}
	zA = m.T0[rg].(func(*base.Module, int32, int32) int32)(m, c, rf)
	a = m.M
	gF = zA
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gF
	bq = 2079
	if gF == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rh = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[0])))
	gG = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[5])))
	zD = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	dl = m.Env.X_PyDict_GetItem_KnownHash(m, zC, gG, zD)
	a = m.M
	if dl == 0 {
		goto ef
	}
	ri = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ri {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ri + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	br = dl
eh:
	zH = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[15])))
	zI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(zI)+72))
	if rm == 0 {
		goto ei
	}
	zJ = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, br, rl)
	a = m.M
	aV = zJ
ej:
	if aV == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rn {
		goto bk
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ro
	if ro != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bk:
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rp
	zL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	zM = m.G32
	if zL == zM {
		goto ek
	}
	bc = rp
	bs = aV
	eC = -2147483647
	eD = I
am:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = zO
	zP = Fn772(m, bs, eD, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = zP
	if bc == 0 {
		goto an
	}
	ru = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ru {
		goto an
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rv
	if rv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
an:
	rw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < rw {
		goto bl
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = rx
	if rx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aW != 0 {
		goto el
	}
	A = at
	B = 0
	C = z
	D = bq
	E = d
a:
	r9 = A
	sa = B
	sb = C
	sc = D
	sd = 0
	se = E
em:
	gP = 0
	bt = r9
	aw = gP
	ax = sa
	bu = c
	bv = sb
	bw = sc
	ay = sd
	az = gP
	aA = gP
	bx = se
	goto h
du:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto bm
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, gU, sJ)
	a = m.M
	if sK != 0 {
		goto en
	}
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gV
	eQ = gV
	goto aZ
bm:
	eP = Fn783(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eP
	if eP != 0 {
		aZ = eP
		goto dw
	}
	eQ = 0
	goto aZ
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dx:
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gW {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gW + 1
eo:
	gX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gX {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gX + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = du
	gY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gY {
		goto bn
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gZ
	if gZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	cb = du
	by = dt
	g0 = 1
	g1 = b + 264
	goto dy
eq:
	A = o
	B = r8
	C = aX
	D = 2082
	E = d
	goto a
dB:
	g8 = 0
	g9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if g8 <= g9 {
		ha = g9
		goto dC
	}
	A = e
	B = g8
	C = F
	D = 2045
	E = t
	goto a
e:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dC == 0 {
		goto ao
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h9 {
		goto ao
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ia
	if ia != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dD == 0 {
		goto ap
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ib {
		goto ap
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ic
	if ic != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dE == 0 {
		goto aq
	}
	id = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < id {
		goto aq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ie
	if ie != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aq:
	if ak == 0 {
		goto ar
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ig {
		goto ar
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ih
	if ih != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	if a3 != 0 {
		goto er
	}
	ii = 0
	aB = ii
	k = ii
as:
	il = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[0])))
	e6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[5])))
	tq = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, tp, e6, tq)
	a = m.M
	if cj == 0 {
		goto es
	}
	im = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < im {
		aC = cj
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = im + 1
	aC = cj
bo:
	tu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[6])))
	tv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if iq == 0 {
		goto et
	}
	tw = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, aC, ip)
	a = m.M
	p = tw
eu:
	if p != 0 {
		goto ev
	}
	ct = aC
	cu = 0
	cv = 2049
	cw = t
v:
	fq = 0
	aO = ct
	aP = cu
	aQ = cv
	aR = fq
	aS = fq
	aT = fq
	aU = cw
d:
	ab = h
	ac = aO
	ad = aP
	ae = g
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
f:
	pJ = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	es = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = bf
	if es == 0 {
		goto at
	}
	pK = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pK {
		goto at
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = pL
	if pL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
at:
	if J == 0 {
		goto au
	}
	pM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pM {
		goto au
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pN
	if pN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if N == 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pO {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pP
	if pP != 0 {
		bt = ab
		aw = ac
		ax = ad
		bu = c
		bv = ae
		bw = af
		ay = ag
		az = ah
		aA = ai
		bx = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bt = ab
	aw = ac
	ax = ad
	bu = c
	bv = ae
	bw = af
	ay = ag
	az = ah
	aA = ai
	bx = aj
	goto h
dD:
	dv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	if dv != 0 {
		goto ew
	}
	A = e
	B = 0
	C = F
	D = 2084
	E = t
	goto a
dG:
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hc + 1
ex:
	eU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < hd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = hd + 1
ey:
	sT = m.Env.PyException_GetTraceback(m, be)
	a = m.M
	bf = be
	J = eU
	N = sT
	goto dH
dI:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh == 0 {
		goto bp
	}
	sW = m.G20
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hh, sX)
	a = m.M
	if sY != 0 {
		goto ez
	}
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hi
	h = e
	ak = hi
	a2 = 2047
	g = F
	goto e
bp:
	eW = Fn783(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eW
	if eW != 0 {
		a1 = eW
		goto dK
	}
	h = e
	ak = 0
	a2 = 2047
	g = F
	goto e
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
ew:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hj {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hj + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(dv)+16)) = c
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hk {
		eX = dv
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hk + 1
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eX = sZ
eB:
	*(*int32)(unsafe.Add(a, uint32(eX)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	dp = e
	sw = eX
	dq = c
	dr = F
	ds = t
	goto dA
dL:
	dw = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
eC:
	hm = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hm {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hm + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dx
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto bq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	cd = dx
	hp = 2
	bz = dw
	hq = b + 264
	goto dM
l:
	h = e
	ak = ci
	a2 = dy
	g = F
	goto e
dO:
	O = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if O == 0 {
		ci = ce
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hI {
		goto br
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hJ
	if hJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
br:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e2
	tc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(tc)+112))
	bA = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bA
	if bA == e2 {
		hL = e2
		goto eE
	}
	hK = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hK
	if hK != 0 {
		goto eF
	}
	hL = 1
eE:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hO = 0
	td = Fn1035(m)
	a = m.M
	if td != 0 {
		ci = hO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hL
	hP = m.G1
	if bA != 0 {
		goto eG
	}
	hQ = 29282
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP + hQ
	te = m.G34
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_Format(m, tf, hP+56032, b+256)
	a = m.M
	h = e
	ak = hO
	a2 = dy
	g = F
	goto e
eI:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	hE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hE {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hE + 1
eJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e0
	hF = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < hF {
		e1 = cg
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = hF + 1
	e1 = cg
	goto a4
a3:
	if cf < 3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	s5 = m.G1
	s6 = m.G34
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, s5+107293, b+224)
	a = m.M
	h = e
	ak = ce
	a2 = dy
	g = F
	goto e
dN:
	hB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hB == 2 {
		goto eI
	}
	cf = hB
	goto a3
eK:
	eZ = 0
	if cf < eZ {
		ci = eZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	hC = m.G1
	if cf == 1 {
		goto eL
	}
	hD = 29282
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hC + hD
	s9 = m.G34
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, hC+56032, b+240)
	a = m.M
	ci = eZ
	goto l
eL:
	hD = 107829
	goto eM
eF:
	th = m.T0[e3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ti = Fn1038(m, th, 2)
	a = m.M
	if 0 <= ti {
		goto eN
	}
	h = e
	ak = O
	a2 = dy
	g = F
	goto e
eG:
	hQ = 107829
	goto eH
eN:
	hR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hR {
		K = bA
		goto ad
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hS
	if hS != 0 {
		K = bA
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = bA
	goto ad
bt:
	h = ch
	ak = h8
	a2 = 2048
	g = K
	goto e
dR:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	e4 = 0
	dB = m.Env.PyObject_VectorcallMethod(m, to, b+264, int32(-2147483646), e4)
	a = m.M
	if dB == e4 {
		h8 = e4
		goto bt
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < h0 {
		goto s
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = h1
	if h1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto s
a7:
	hZ = 0
	tm = m.Env.PyList_Append(m, c, K)
	a = m.M
	if hZ <= tm {
		goto s
	}
	h8 = hZ
	goto bt
er:
	bB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bB
	ij = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ij {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ij + 1
eO:
	bC = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bC
	if bC == 0 {
		aB = 0
		k = bB
		goto as
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ik {
		aB = bC
		k = bB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ik + 1
	aB = bC
	k = bB
	goto as
j:
	pI = 0
	aO = pI
	aP = bZ
	aQ = b0
	aR = b1
	aS = b2
	aT = pI
	aU = b3
	goto d
g:
	pH = 0
	bZ = bk
	b0 = bl
	b1 = pH
	b2 = pH
	b3 = bm
	goto j
bu:
	bk = 0
	bl = 2049
	bm = t
	goto g
es:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto eP
	}
	tr = m.G20
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = m.Env.PyErr_GivenExceptionMatches(m, in, ts)
	a = m.M
	if tt == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eP:
	io = Fn783(m, e6)
	a = m.M
	if io == 0 {
		goto bu
	}
	aC = io
	goto bo
et:
	tx = m.Env.PyObject_GetAttr(m, aC, ip)
	a = m.M
	p = tx
	goto eu
k:
	gp = 0
	aO = gp
	aP = bV
	aQ = bW
	aR = gp
	aS = gp
	aT = bX
	aU = bY
	goto d
bv:
	bk = 0
	bl = 2052
	bm = pG
	goto g
bw:
	pC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pC {
		goto bx
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pD
	if pD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bx:
	yu = m.G5
	gl = 0
	yv = Fn1035(m)
	a = m.M
	if yv == gl {
		goto eQ
	}
	gm = 0
	aO = gm
	aP = gl
	aQ = a5
	aR = gm
	aS = a6
	aT = gm
	aU = yu
	goto d
m:
	ab = l
	ac = c7
	ad = c8
	ae = g
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = f
	goto f
by:
	c7 = 0
	c8 = pw
	c9 = px
	da = py
	db = pz
	dc = pA
	goto m
w:
	pv = 0
	pw = ep
	px = eq
	py = er
	pz = pv
	pA = pv
	goto by
n:
	ep = 0
	eq = c5
	er = c6
	goto w
bz:
	c5 = 2054
	c6 = pu
	goto n
av:
	pt = 0
	c7 = H
	c8 = gj
	c9 = fP
	da = gk
	db = pt
	dc = pt
	goto m
bA:
	gj = bh
	gk = 0
	goto av
bB:
	c5 = 2058
	c6 = cO
	goto n
bC:
	pp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pp {
		goto bD
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pq
	if pq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	gi = 0
	yq = Fn1035(m)
	a = m.M
	if yq == gi {
		goto eR
	}
	ep = a7
	eq = cV
	er = gi
	goto w
x:
	gh = 0
	ab = ar
	ac = gh
	ad = em
	ae = G
	af = en
	ag = eo
	ah = gh
	ai = gh
	aj = f
	goto f
bE:
	em = 0
	en = 2061
	eo = bj
	goto x
bF:
	em = c2
	en = pn
	eo = 0
	goto x
y:
	pm = 0
	ab = ar
	ac = pm
	ad = ei
	ae = G
	af = ej
	ag = ek
	ah = pm
	ai = el
	aj = f
	goto f
aw:
	ei = ge
	ej = gf
	ek = 0
	el = gg
	goto y
c:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ee == 0 {
		goto ax
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < o6 {
		goto ax
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = o7
	if o7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ax:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = o8
	ef = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ef == o8 {
		goto ay
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < o9 {
		goto ay
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pa
	if pa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ay:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = pb
	eg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eg == pb {
		goto az
	}
	pc = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pc {
		goto az
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pd
	if pd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
az:
	pe = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eh = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = bf
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pf
	if eh == pf {
		goto aA
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < pg {
		goto aA
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ph
	if ph != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aA:
	if J == 0 {
		goto aB
	}
	pi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pi {
		goto aB
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pj
	if pj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	if N == 0 {
		n = S
		d = T
		V = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pk {
		n = S
		d = T
		V = U
		goto i
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pl
	if pl == 0 {
		pQ = S
		pR = T
		pS = U
		goto dT
	}
	n = S
	d = T
	V = U
	goto i
z:
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	S = ea
	T = eb
	U = ec
	goto c
bG:
	if mH == 0 {
		goto eS
	}
	cO = 0
	mI = 2053
	r = Fn948(m, l, cO, cO)
	a = m.M
	if r == cO {
		c5 = mI
		c6 = cO
		goto n
	}
	mJ = 1
	wH = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[13])))
	if r == mK {
		d0 = mJ
		goto aC
	}
	wI = m.G5
	if r == wI {
		goto bH
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	wK = m.G33
	if wJ != wK {
		goto eT
	}
	wL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if wL != 1 {
		goto bH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fM = cP & 32
	mL = int32(uint32(cP)>>2) & 7
	if mL == 1 {
		goto eU
	}
	if mL != 2 {
		goto eV
	}
	if fM == 0 {
		goto eW
	}
	if cP&64 != 0 {
		goto eX
	}
	mM = 28
eY:
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(r+mM))))
	cQ = wM
A:
	if cQ == 44 {
		d0 = mJ
		goto aC
	}
bH:
	d0 = 0
aC:
	mS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mS {
		goto bI
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mT
	if mT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	if d0 == 0 {
		goto eZ
	}
eS:
	wV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wW = m.G11
	if wV != wW {
		goto e0
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mU <= d1 {
		goto bJ
	}
	if d1 <= mU>>1 {
		goto bJ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mV {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mV + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1 + 1
	wX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wX+d1<<2))) = f
B:
	w1 = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[10])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if m0 == 0 {
		goto e2
	}
	w3 = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, c, mZ)
	a = m.M
	H = w3
e3:
	fP = 2055
	if H != 0 {
		goto e4
	}
	ep = bh
	eq = fP
	er = 0
	goto w
e5:
	ux = m.G5
	bi = 0
	jL = 2064
	q = Fn948(m, h, bi, bi)
	a = m.M
	if q == bi {
		mE = jL
		mF = ux
		goto bK
	}
	jM = 1
	uy = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[13])))
	if q == jN {
		dL = jM
		goto aD
	}
	uz = m.G5
	if q == uz {
		goto bL
	}
	uA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uB = m.G33
	if uA != uB {
		goto e6
	}
	uC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uC != 1 {
		goto bL
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fs = cy & 32
	jO = int32(uint32(cy)>>2) & 7
	if jO == 1 {
		goto e7
	}
	if jO != 2 {
		goto e8
	}
	if fs == 0 {
		goto e9
	}
	if cy&64 != 0 {
		goto fa
	}
	jP = 28
fb:
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(q+jP))))
	cz = uD
C:
	if cz == 44 {
		dL = jM
		goto aD
	}
bL:
	dL = 0
aD:
	jV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jV {
		goto bM
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jW
	if jW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if dL == 0 {
		goto fc
	}
	uN = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[10])))
	uO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jY == 0 {
		goto fd
	}
	uP = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	v = uP
fe:
	uR = m.G5
	cA = 2065
	if v == 0 {
		mE = cA
		mF = uR
		goto bK
	}
	jZ = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[0])))
	ft = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[5])))
	uT = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, uS, ft, uT)
	a = m.M
	if cB == 0 {
		goto ff
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j0 {
		aE = cB
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = j0 + 1
	aE = cB
bN:
	uZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[11])))
	u0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if j4 == 0 {
		goto fg
	}
	u1 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aE, j3)
	a = m.M
	aF = u1
fh:
	u3 = m.G5
	if aF == 0 {
		bZ = v
		b0 = cA
		b1 = bi
		b2 = aE
		b3 = u3
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bO:
	u4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u5 = m.G32
	if u4 == u5 {
		goto fi
	}
	cC = aF
	bG = 0
	kb = -2147483647
	kc = I
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	al = Fn772(m, cC, kc, kb)
	a = m.M
	if bG == 0 {
		goto aE
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kd {
		goto aE
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ke
	if ke != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	kf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kf {
		goto bP
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kg
	if kg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bP:
	u8 = m.G5
	if al == 0 {
		bk = v
		bl = cA
		bm = u8
		goto g
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	va = m.G11
	if u9 != va {
		goto fk
	}
	kh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kh <= dM {
		goto bQ
	}
	if dM <= kh>>1 {
		goto bQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ki {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ki + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dM + 1
	vb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vb+dM<<2))) = al
D:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto bR
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kr
	if kr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bR:
	ks = *(*int32)(unsafe.Add(a, uint32(al)))
	vh = m.G5
	if ks <= 1073741823 {
		goto fm
	}
	S = h
	T = vh
	U = g
	goto c
o:
	uq = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < jF {
		goto bS
	}
	ur = m.G5
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = jG
	if jG != 0 {
		goto bS
	}
	us = m.G5
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
bS:
	jH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jH {
		goto bT
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jI
	if jI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bT:
	ut = m.G26
	if l == ut {
		goto bU
	}
	uu = m.G14
	if l == uu {
		goto bU
	}
	uv = m.G5
	if l != uv {
		goto fn
	}
bU:
	uw = m.G26
	mH = base.B2i32(l == uw)
	goto bG
bV:
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
	l = jD
	f = jE
	goto o
fo:
	jx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jx {
		goto bW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jy
	if jy != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bW:
	um = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(um)+112))
	a6 = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if a6 != 0 {
		goto fp
	}
	pB = 0
	goto bw
ev:
	ir = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bX:
	if k == p {
		dG = 1
		goto aF
	}
	ty = *(*int32)(unsafe.Add(a, uint32(k)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+84))
	if -1 < tz {
		goto aG
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if tA&64 == 0 {
		goto aG
	}
	tB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tB)+84))
	if -1 < it {
		goto bY
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if tC&64 == 0 {
		goto bY
	}
	iu = 1
	if k == p {
		ck = iu
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if e7 == 0 {
		goto fq
	}
	iv = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if 1 <= iv {
		goto fr
	}
	iz = 0
fs:
	dG = iz
aF:
	iH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iH {
		goto bZ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iI
	if iI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bZ:
	if a3 == 0 {
		goto b0
	}
	tL = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if tL == aB {
		goto b0
	}
	tM = m.Env.PyException_SetTraceback(m, a3, aB)
	a = m.M
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = a3
	if dH == 0 {
		goto aH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aH:
	if k == 0 {
		goto aI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iL {
		goto aI
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	if iM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	if aB == 0 {
		goto aJ
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iN {
		goto aJ
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iO
	if iO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	if dG == cm {
		bk = cm
		bl = a2
		bm = t
		goto g
	}
	iP = m.G1
	Fn780(m, iP+8086, a2, iP+2244)
	a = m.M
	Fn941(m, a0, b+280, b+276, b+284)
	a = m.M
	tN = m.G5
	iQ = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < iQ {
		goto ft
	}
	tO = m.G5
	*(*int32)(unsafe.Add(a, uint32(tO))) = iQ + 1
ft:
	if t == 0 {
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto aK
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	tP = m.G5
	bE = 0
	dI = 2051
	a4 = Fn948(m, h, bE, bE)
	a = m.M
	if a4 == bE {
		bk = bE
		bl = dI
		bm = tP
		goto g
	}
	iT = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[0])))
	fi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[8])))
	tR = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fi, tR)
	a = m.M
	if cn == 0 {
		goto fu
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iU {
		bg = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU + 1
	bg = cn
b1:
	iX = 0
	iY = m.Env.PySequence_Contains(m, bg, a4)
	a = m.M
	tX = m.G5
	if iX <= iY {
		goto fv
	}
	iZ = 0
	aO = bg
	aP = iX
	aQ = dI
	aR = iZ
	aS = iZ
	aT = a4
	aU = tX
	goto d
aG:
	tK = m.Env.PyErr_GivenExceptionMatches(m, k, p)
	a = m.M
	dG = tK
	goto aF
bY:
	if it&67108864 == 0 {
		goto aG
	}
	fb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= fb {
		goto fw
	}
	fh = 0
b2:
	dG = fh
	goto aF
p:
	iz = ck
	goto fs
fq:
	fa = k
fx:
	if fa == 0 {
		goto fy
	}
	iy = *(*int32)(unsafe.Add(a, uint32(fa)+128))
	if iy != p {
		fa = iy
		goto fx
	}
	ck = iu
	goto p
fr:
	e8 = e7 + 16
	e9 = iv + -1
fz:
	iw = *(*int32)(unsafe.Add(a, uint32(e8)))
	ix = base.B2i32(iw == p)
	if iw == p {
		ck = ix
		goto p
	}
	if e9 != 0 {
		e8 = e8 + 4
		e9 = e9 + -1
		goto fz
	}
	ck = ix
	goto p
fy:
	tD = m.G23
	ck = base.B2i32(p == tD)
	goto p
fw:
	fc = p + 16
	iA = fb
fA:
	tE = *(*int32)(unsafe.Add(a, uint32(fc)))
	if k == tE {
		goto fB
	}
	iB = iA + -1
	if iB != 0 {
		fc = fc + 4
		iA = iB
		goto fA
	}
	fd = 0
fC:
	bD = *(*int32)(unsafe.Add(a, uint32(p+16+fd<<2)))
	tF = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+84))
	if -1 < tG {
		goto q
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if tH&64 == 0 {
		goto q
	}
	dF = 1
	if k == bD {
		cl = dF
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fe == 0 {
		goto fD
	}
	iC = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if iC < 1 {
		goto q
	}
	ff = fe + 16
	iD = iC
fE:
	tI = *(*int32)(unsafe.Add(a, uint32(ff)))
	if tI == bD {
		cl = dF
		goto r
	}
	iE = iD + -1
	if iE == 0 {
		goto q
	}
	ff = ff + 4
	iD = iE
	goto fE
fB:
	fh = 1
	goto b2
r:
	fh = cl
	goto b2
fF:
	cl = 0
	goto r
q:
	iG = fd + 1
	if iG != fb {
		fd = iG
		goto fC
	}
	goto fF
fD:
	fg = k
fG:
	if fg == 0 {
		goto fH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(fg)+128))
	if iF != bD {
		fg = iF
		goto fG
	}
	cl = dF
	goto r
fH:
	tJ = m.G23
	if bD == tJ {
		cl = dF
		goto r
	}
	goto q
fu:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto fI
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.G5
	tV = m.Env.PyErr_GivenExceptionMatches(m, iV, tT)
	a = m.M
	if tV == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tU
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	tW = m.G5
	iW = Fn783(m, fi)
	a = m.M
	if iW == 0 {
		bV = bE
		bW = dI
		bX = a4
		bY = tW
		goto k
	}
	bg = iW
	goto b1
fv:
	i0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i0 {
		goto b3
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i1
	if i1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b3:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto b4
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b4:
	if iY != 1 {
		goto e5
	}
	i4 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	fj = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[9])))
	tZ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tY, fj, tZ)
	a = m.M
	if co == 0 {
		goto fJ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i5 {
		aD = co
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i5 + 1
	aD = co
b5:
	t5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	t6 = m.G32
	if t5 == t6 {
		goto fK
	}
	jc = -2147483647
	cp = aD
	bF = 0
	jd = I
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bF
	i = Fn772(m, cp, jd, jc)
	a = m.M
	if bF == 0 {
		goto aL
	}
	je = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aL:
	jg = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jg {
		goto b6
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jh
	if jh != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
b6:
	t7 = m.G5
	bh = 0
	a5 = 2052
	if i == bh {
		bk = bh
		bl = a5
		bm = t7
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t8 = m.G13
	if ji == t8 {
		goto fM
	}
	t9 = m.G11
	if ji != t9 {
		goto fN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jj != 2 {
		cq = jj
		goto b7
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jl {
		jm = jk
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jl + 1
	ua = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jm = ua
fO:
	fm = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if jn <= 1073741823 {
		fp = fm
		jt = jn
		ju = dJ
		goto b8
	}
	cr = fm
	cs = dJ
b9:
	jv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jv {
		l = cr
		f = cs
		goto o
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jw
	if jw == 0 {
		jC = i
		jD = cr
		jE = cs
		goto bV
	}
	l = cr
	f = cs
	goto o
fJ:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fP
	}
	t0 = m.G20
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.G5
	t3 = m.Env.PyErr_GivenExceptionMatches(m, i6, t1)
	a = m.M
	if t3 == 0 {
		pG = t2
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	t4 = m.G5
	i7 = Fn783(m, fj)
	a = m.M
	if i7 == 0 {
		pG = t4
		goto bv
	}
	aD = i7
	goto b5
fK:
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < i8 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = i8 + 1
fQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < i9 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = i9 + 1
fR:
	ja = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ja {
		goto ca
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jb
	if jb != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ca:
	jc = 2
	cp = fk
	bF = fl
	jd = b + 264
	goto fL
fN:
	ul = m.G5
	P = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if P != 0 {
		goto fo
	}
	ct = i
	cu = bh
	cv = a5
	cw = ul
	goto v
b8:
	*(*int32)(unsafe.Add(a, uint32(fp))) = jt + 1
	cr = fp
	cs = ju
	goto b9
fS:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jr {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jr + 1
fT:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741824 <= js {
		cr = fo
		cs = dK
		goto b9
	}
	fp = fo
	jt = js
	ju = dK
	goto b8
b7:
	if cq < 3 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	ub = m.G1
	uc = m.G34
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, ub+107293, b+128)
	a = m.M
	uf = m.G5
	ct = i
	cu = bh
	cv = a5
	cw = uf
	goto v
fM:
	jo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jo == 2 {
		goto fS
	}
	cq = jo
	goto b7
fU:
	fn = 0
	ug = m.G5
	if cq < fn {
		ct = i
		cu = fn
		cv = a5
		cw = ug
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	jp = m.G1
	if cq == 1 {
		goto fV
	}
	jq = 29282
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jp + jq
	uh = m.G34
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = m.Env.PyErr_Format(m, ui, jp+56032, b+144)
	a = m.M
	uk = m.G5
	ct = i
	cu = fn
	cv = a5
	cw = uk
	goto v
fV:
	jq = 107829
	goto fW
fp:
	cx = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cx == 0 {
		pB = 1
		goto bw
	}
	jz = 0
	un = m.T0[fr].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	uo = Fn1038(m, un, 2)
	a = m.M
	up = m.G5
	if !(jz <= uo) {
		aO = jz
		aP = 0
		aQ = a5
		aR = P
		aS = a6
		aT = cx
		aU = up
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		l = cx
		f = a6
		goto o
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		l = cx
		f = a6
		goto o
	}
	jC = P
	jD = cx
	jE = a6
	goto bV
fn:
	jJ = 0
	jK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if jJ <= jK {
		mH = jK
		goto bG
	}
	c5 = 2053
	c6 = jJ
	goto n
bK:
	mG = 0
	bZ = mG
	b0 = mE
	b1 = bi
	b2 = mG
	b3 = mF
	goto j
e6:
	jT = 0
	uL = m.Env.PyObject_RichCompare(m, q, jN, int32(2))
	a = m.M
	jU = Fn963(m, uL)
	a = m.M
	uM = m.G5
	if jT <= jU {
		dL = jU
		goto aD
	}
	bZ = q
	b0 = jL
	b1 = 0
	b2 = jT
	b3 = uM
	goto j
e8:
	if fs == 0 {
		goto fX
	}
	if cy&64 != 0 {
		goto fY
	}
	jR = 28
fZ:
	jS = q + jR
f0:
	uK = *(*int32)(unsafe.Add(a, uint32(jS)))
	cz = uK
	goto C
e9:
	uH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(uH))))
	cz = uI
	goto C
e7:
	if fs == 0 {
		goto f1
	}
	if cy&64 != 0 {
		goto f2
	}
	jQ = 28
f3:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(q+jQ))))
	cz = uE
	goto C
fa:
	jP = 20
	goto fb
f1:
	uF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(uF))))
	cz = uG
	goto C
f2:
	jQ = 20
	goto f3
fX:
	uJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jS = uJ
	goto f0
fY:
	jR = 20
	goto fZ
cb:
	bZ = v
	b0 = cA
	b1 = bi
	b2 = 0
	b3 = mD
	goto j
fc:
	kv = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[0])))
	fw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[14])))
	vj = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, vi, fw, vj)
	a = m.M
	if cD == 0 {
		goto f4
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kw {
		aG = cD
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kw + 1
	aG = cD
cc:
	vp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vq = m.G32
	if vp == vq {
		goto f5
	}
	cE = aG
	bH = 0
	kD = -2147483646
	kE = I
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vs
	j = Fn772(m, cE, kE, kD)
	a = m.M
	if bH == 0 {
		goto aM
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kF {
		goto aM
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kG
	if kG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aM:
	kH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kH {
		goto cd
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kI
	if kI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cd:
	vt = m.G5
	bI = 0
	bJ = 2068
	if j == bI {
		bk = bI
		bl = bJ
		bm = vt
		goto g
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vu = m.G13
	if kJ == vu {
		goto f7
	}
	vv = m.G11
	if kJ != vv {
		goto f8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kK != 2 {
		cF = kK
		goto ce
	}
	kL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kM {
		kN = kL
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kM + 1
	vw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kN = vw
f9:
	fz = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(fz)))
	if kO <= 1073741823 {
		kU = kO
		fC = fz
		kV = dO
		goto cf
	}
	cG = fz
	cH = dO
cg:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		am = cG
		L = cH
		goto E
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		k3 = cG
		k4 = cH
		k5 = j
		goto ch
	}
	am = cG
	L = cH
E:
	if g == 0 {
		goto aN
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k6 {
		goto aN
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k7
	if k7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k8 {
		goto ci
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k9
	if k9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ci:
	la = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[0])))
	fE = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[25])))
	vN = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vM, fE, vN)
	a = m.M
	if cJ == 0 {
		goto ga
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lb {
		an = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lb + 1
	an = cJ
cj:
	vT = m.G5
	fF = 2071
	bL = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bL != 0 {
		goto gb
	}
	fG = 0
	ab = am
	ac = an
	ad = bI
	ae = L
	af = fF
	ag = fG
	ah = fG
	ai = fG
	aj = vT
	goto f
fd:
	uQ = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	v = uQ
	goto fe
ff:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto gc
	}
	uU = m.G20
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.G5
	uX = m.Env.PyErr_GivenExceptionMatches(m, j1, uV)
	a = m.M
	if uX == 0 {
		mD = uW
		goto cb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gc:
	uY = m.G5
	j2 = Fn783(m, ft)
	a = m.M
	if j2 == 0 {
		mD = uY
		goto cb
	}
	aE = j2
	goto bN
fg:
	u2 = m.Env.PyObject_GetAttr(m, aE, j3)
	a = m.M
	aF = u2
	goto fh
fi:
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < j7 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = j7 + 1
gd:
	j8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < j8 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = j8 + 1
ge:
	j9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j9 {
		goto ck
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ka
	if ka != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	cC = fu
	bG = fv
	kb = 2
	kc = b + 264
	goto fj
gf:
	ko = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	goto D
cl:
	kn = 0
	aO = kn
	aP = v
	aQ = cA
	aR = kl
	aS = kn
	aT = al
	aU = km
	goto d
fk:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	kk = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vf, b+264, int32(-2147483646), kk)
	a = m.M
	vg = m.G5
	if dN != 0 {
		goto gf
	}
	kl = kk
	km = vg
	goto cl
bQ:
	kj = 0
	vc = m.Env.PyList_Append(m, v, al)
	a = m.M
	vd = m.G5
	if vc < kj {
		kl = kj
		km = vd
		goto cl
	}
	goto D
fm:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kt
	ku = m.G5
	if kt == 0 {
		ea = h
		eb = ku
		ec = g
		ed = al
		goto z
	}
	S = h
	T = ku
	U = g
	goto c
cm:
	mC = 0
	bZ = mC
	b0 = 2068
	b1 = bi
	b2 = mC
	b3 = mB
	goto j
f4:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto gg
	}
	vk = m.G20
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.G5
	vn = m.Env.PyErr_GivenExceptionMatches(m, kx, vl)
	a = m.M
	if vn == 0 {
		mB = vm
		goto cm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	vo = m.G5
	ky = Fn783(m, fw)
	a = m.M
	if ky == 0 {
		mB = vo
		goto cm
	}
	aG = ky
	goto cc
f5:
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kz {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kz + 1
gh:
	kA = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kA {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = kA + 1
gi:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto cn
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	cE = fx
	bH = fy
	kD = 3
	kE = b + 264
	goto f6
co:
	aO = bK
	aP = mx
	aQ = bJ
	aR = my
	aS = mz
	aT = 0
	aU = mA
	goto d
cp:
	mr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mr {
		goto cq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ms
	if ms != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cq:
	wB = m.G5
	wC = Fn1035(m)
	a = m.M
	if wC != 0 {
		mv = wB
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mq
	mt = m.G1
	if bK != 0 {
		goto gk
	}
	mu = 29282
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mt + mu
	wD = m.G34
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, mt+56032, b+208)
	a = m.M
	wG = m.G5
	mv = wG
gj:
	mw = 0
	mx = 0
	my = mw
	mz = mw
	mA = mv
	goto co
ch:
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
	am = k3
	L = k4
	goto E
f8:
	vH = m.G5
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q == 0 {
		bV = bI
		bW = bJ
		bX = j
		bY = vH
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		goto cr
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cr:
	vI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(vI)+112))
	bK = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bK != 0 {
		goto gm
	}
	mq = 0
	goto cp
cf:
	*(*int32)(unsafe.Add(a, uint32(fC))) = kU + 1
	cG = fC
	cH = kV
	goto cg
gn:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kS {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kS + 1
gp:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741824 <= kT {
		cG = fB
		cH = dP
		goto cg
	}
	kU = kT
	fC = fB
	kV = dP
	goto cf
ce:
	if cF < 3 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	vx = m.G1
	vy = m.G34
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = m.Env.PyErr_Format(m, vz, vx+107293, b+176)
	a = m.M
	vB = m.G5
	bV = bI
	bW = bJ
	bX = j
	bY = vB
	goto k
f7:
	kP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kP == 2 {
		goto gn
	}
	cF = kP
	goto ce
gq:
	fA = 0
	vC = m.G5
	if cF < fA {
		bV = fA
		bW = bJ
		bX = j
		bY = vC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cF
	kQ = m.G1
	if cF == 1 {
		goto gr
	}
	kR = 29282
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kQ + kR
	vD = m.G34
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_Format(m, vE, kQ+56032, b+192)
	a = m.M
	vG = m.G5
	bV = fA
	bW = bJ
	bX = j
	bY = vG
	goto k
gr:
	kR = 107829
	goto gs
gm:
	cI = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cI == 0 {
		mq = 1
		goto cp
	}
	k0 = 0
	vJ = m.T0[fD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	vK = Fn1038(m, vJ, 2)
	a = m.M
	vL = m.G5
	if !(k0 <= vK) {
		mx = cI
		my = Q
		mz = k0
		mA = vL
		goto co
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k1 {
		am = cI
		L = bK
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k2
	if k2 != 0 {
		am = cI
		L = bK
		goto E
	}
	k3 = cI
	k4 = bK
	k5 = Q
	goto ch
cs:
	ab = am
	ac = 0
	ad = mk
	ae = L
	af = ml
	ag = mm
	ah = mn
	ai = mo
	aj = mp
	goto f
ct:
	mj = 0
	mk = mf
	ml = mg
	mm = mh
	mn = mj
	mo = mj
	mp = mi
	goto cs
cu:
	mf = bI
	mg = 2071
	mh = 0
	mi = me
	goto ct
ga:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto gt
	}
	vO = m.G20
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.G5
	vR = m.Env.PyErr_GivenExceptionMatches(m, lc, vP)
	a = m.M
	if vR == 0 {
		me = vQ
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	vS = m.G5
	ld = Fn783(m, fE)
	a = m.M
	if ld == 0 {
		me = vS
		goto cu
	}
	an = ld
	goto cj
gb:
	le = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < le {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = le + 1
gu:
	vU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(vU))) = L
	vV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vW = m.G32
	if vV == vW {
		goto gv
	}
	cK = an
	bM = 0
	lj = I
	lk = -2147483647
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	ao = Fn772(m, cK, lj, lk)
	a = m.M
	if bM == 0 {
		goto aO
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ll {
		goto aO
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lm
	if lm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aO:
	ln = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ln {
		goto cv
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lo
	if lo != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cv:
	lp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lp {
		goto cw
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lq
	if lq != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cw:
	vX = m.G5
	dQ = 0
	if ao == dQ {
		mc = fF
		md = vX
		goto cx
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vZ = m.G11
	if vY != vZ {
		goto gx
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lr <= dR {
		goto cy
	}
	if dR <= lr>>1 {
		goto cy
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ls {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ls + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v0+dR<<2))) = ao
F:
	lz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lz {
		goto cz
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lA
	if lA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cz:
	v6 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[10])))
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(v7)+72))
	if lC == 0 {
		goto gz
	}
	v8 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, c, lB)
	a = m.M
	w = v8
gA:
	wa = m.G5
	cL = 2072
	if w == 0 {
		mc = cL
		md = wa
		goto cx
	}
	lD = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[5])))
	wc = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wb, fJ, wc)
	a = m.M
	if cM == 0 {
		goto gB
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lE {
		aH = cM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lE + 1
	aH = cM
cA:
	wi = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[15])))
	wj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lI == 0 {
		goto gC
	}
	wk = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aH, lH)
	a = m.M
	aI = wk
gD:
	wm = m.G5
	if aI == 0 {
		dV = aH
		dW = cL
		dX = dQ
		dY = w
		dZ = wm
		goto aP
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		goto cB
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cB:
	wn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	wo = m.G32
	if wn == wo {
		goto gE
	}
	bN = 0
	cN = aI
	lP = -2147483647
	lQ = I
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = wq
	ap = Fn772(m, cN, lQ, lP)
	a = m.M
	if bN == 0 {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aQ:
	lT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lT {
		goto cC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lU
	if lU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cC:
	wr = m.G5
	if ap != 0 {
		goto gG
	}
	lV = 0
	dV = lV
	dW = cL
	dX = lV
	dY = w
	dZ = wr
aP:
	mk = dV
	ml = dW
	mm = dX
	mn = 0
	mo = dY
	mp = dZ
	goto cs
gv:
	fH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lf {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lf + 1
gH:
	lg = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < lg {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = lg + 1
gI:
	lh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lh {
		goto cD
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = li
	if li != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cD:
	cK = fH
	bM = fI
	lj = b + 264
	lk = 2
	goto gw
cx:
	mf = 0
	mg = mc
	mh = dQ
	mi = md
	goto ct
gJ:
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lx {
		goto F
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ly
	if ly != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto F
cE:
	dV = lv
	dW = fF
	dX = 0
	dY = ao
	dZ = lw
	goto aP
gx:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	lu = 0
	dS = m.Env.PyObject_VectorcallMethod(m, v4, b+264, int32(-2147483646), lu)
	a = m.M
	v5 = m.G5
	if dS != 0 {
		goto gJ
	}
	lv = lu
	lw = v5
	goto cE
cy:
	lt = 0
	v1 = m.Env.PyList_Append(m, c, ao)
	a = m.M
	v2 = m.G5
	if v1 < lt {
		lv = lt
		lw = v2
		goto cE
	}
	goto F
gz:
	v9 = m.Env.PyObject_GetAttr(m, c, lB)
	a = m.M
	w = v9
	goto gA
cF:
	dV = 0
	dW = cL
	dX = dQ
	dY = w
	dZ = mb
	goto aP
gB:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto gK
	}
	wd = m.G20
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.G5
	wg = m.Env.PyErr_GivenExceptionMatches(m, lF, we)
	a = m.M
	if wg == 0 {
		mb = wf
		goto cF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gK:
	wh = m.G5
	lG = Fn783(m, fJ)
	a = m.M
	if lG == 0 {
		mb = wh
		goto cF
	}
	aH = lG
	goto cA
gC:
	wl = m.Env.PyObject_GetAttr(m, aH, lH)
	a = m.M
	aI = wl
	goto gD
gE:
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < lL {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = lL + 1
gL:
	lM = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lM {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = lM + 1
gM:
	lN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lN {
		goto cG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lO
	if lO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cG:
	bN = fL
	cN = fK
	lP = 2
	lQ = b + 264
	goto gF
gG:
	ws = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wt = m.G11
	if ws != wt {
		goto gN
	}
	lW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if lW <= dT {
		goto cH
	}
	if dT <= lW>>1 {
		goto cH
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lX {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lX + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dT + 1
	wu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(wu+dT<<2))) = ap
G:
	l6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < l6 {
		goto cI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = l7
	if l7 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cI:
	l8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	wA = m.G5
	if l8 <= 1073741823 {
		goto gP
	}
	S = am
	T = wA
	U = L
	goto c
gQ:
	l4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < l4 {
		goto G
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = l5
	if l5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto G
cJ:
	l3 = 0
	ab = am
	ac = ap
	ad = l1
	ae = L
	af = cL
	ag = l3
	ah = l3
	ai = w
	aj = l2
	goto f
gN:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = w
	lZ = 0
	dU = m.Env.PyObject_VectorcallMethod(m, wy, b+264, int32(-2147483646), lZ)
	a = m.M
	wz = m.G5
	if dU != 0 {
		goto gQ
	}
	l1 = lZ
	l2 = wz
	goto cJ
cH:
	lY = 0
	wv = m.Env.PyList_Append(m, w, ap)
	a = m.M
	ww = m.G5
	if wv < lY {
		l1 = lY
		l2 = ww
		goto cJ
	}
	goto G
gP:
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l9
	ma = m.G5
	if l9 != 0 {
		S = am
		T = ma
		U = L
		goto c
	}
	ea = am
	eb = ma
	ec = L
	ed = ap
	goto z
gk:
	mu = 107829
	goto gl
eZ:
	nw = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[0])))
	fT = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[14])))
	xp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, xo, fT, xp)
	a = m.M
	if cT == 0 {
		goto gR
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nx {
		aL = cT
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nx + 1
	aL = cT
cK:
	xt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	xu = m.G32
	if xt == xu {
		goto gS
	}
	bP = 0
	cU = aL
	nE = -2147483646
	nF = I
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xw
	x = Fn772(m, cU, nF, nE)
	a = m.M
	if bP == 0 {
		goto aR
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nG {
		goto aR
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nH
	if nH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aR:
	nI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nI {
		goto cL
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nJ
	if nJ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cL:
	bj = 0
	cV = 2058
	if x == bj {
		c5 = cV
		c6 = bj
		goto n
	}
	nK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xx = m.G13
	if nK == xx {
		goto gU
	}
	xy = m.G11
	if nK != xy {
		goto gV
	}
	nL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nL != 2 {
		cW = nL
		goto cM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nN {
		nO = nM
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = nN + 1
	xz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	nO = xz
gW:
	fW = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(fW)))
	if nP <= 1073741823 {
		fZ = fW
		nV = nP
		nW = d5
		goto cN
	}
	cX = fW
	cY = d5
cO:
	nX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nX {
		ar = cX
		G = cY
		goto H
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nY
	if nY == 0 {
		n4 = cX
		n5 = cY
		n6 = x
		goto cP
	}
	ar = cX
	G = cY
H:
	if g == 0 {
		goto aS
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n7 {
		goto aS
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n8
	if n8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aS:
	n9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n9 {
		goto cQ
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oa
	if oa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cQ:
	xK = m.G5
	if f == xK {
		goto I
	}
	f3 = 2060
	a8 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a8 != 0 {
		goto gX
	}
	em = 0
	en = f3
	eo = bj
	goto x
eT:
	mQ = 0
	wU = m.Env.PyObject_RichCompare(m, r, mK, int32(2))
	a = m.M
	mR = Fn963(m, wU)
	a = m.M
	if mQ <= mR {
		d0 = mR
		goto aC
	}
	fN = 0
	c7 = r
	c8 = fN
	c9 = mI
	da = fN
	db = mQ
	dc = fN
	goto m
eV:
	if fM == 0 {
		goto gY
	}
	if cP&64 != 0 {
		goto gZ
	}
	mO = 28
g0:
	mP = r + mO
g1:
	wT = *(*int32)(unsafe.Add(a, uint32(mP)))
	cQ = wT
	goto A
eW:
	wQ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(wQ))))
	cQ = wR
	goto A
eU:
	if fM == 0 {
		goto g2
	}
	if cP&64 != 0 {
		goto g3
	}
	mN = 28
g4:
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(r+mN))))
	cQ = wN
	goto A
eX:
	mM = 20
	goto eY
g2:
	wO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	cQ = wP
	goto A
g3:
	mN = 20
	goto g4
gY:
	wS = *(*int32)(unsafe.Add(a, uint32(r)+28))
	mP = wS
	goto g1
gZ:
	mO = 20
	goto g0
e0:
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fO = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, w0, b+264, int32(-2147483646), fO)
	a = m.M
	if d2 == fO {
		pu = fO
		goto bz
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mX {
		goto B
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mY
	if mY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto B
bJ:
	mW = 0
	wY = m.Env.PyList_Append(m, c, f)
	a = m.M
	if mW <= wY {
		goto B
	}
	pu = mW
	goto bz
e2:
	w4 = m.Env.PyObject_GetAttr(m, c, mZ)
	a = m.M
	H = w4
	goto e3
e4:
	m1 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[0])))
	fQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[5])))
	w6 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, w5, fQ, w6)
	a = m.M
	if cR == 0 {
		goto g5
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m2 {
		aJ = cR
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m2 + 1
	aJ = cR
cR:
	xa = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[11])))
	xb = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	if m6 == 0 {
		goto g6
	}
	xc = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, aJ, m5)
	a = m.M
	aK = xc
g7:
	if aK == 0 {
		gj = bh
		gk = aJ
		goto av
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m7 {
		goto cS
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m8
	if m8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cS:
	xe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	xf = m.G32
	if xe == xf {
		goto g8
	}
	cS = aK
	bO = 0
	nd = -2147483647
	ne = I
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xh
	aq = Fn772(m, cS, ne, nd)
	a = m.M
	if bO == 0 {
		goto aT
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nf {
		goto aT
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ng
	if ng != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aT:
	nh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nh {
		goto cT
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ni
	if ni != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cT:
	if aq != 0 {
		goto ha
	}
	nj = 0
	gj = nj
	gk = nj
	goto av
g5:
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 == 0 {
		goto hb
	}
	w7 = m.G20
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_GivenExceptionMatches(m, m3, w8)
	a = m.M
	if w9 == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	m4 = Fn783(m, fQ)
	a = m.M
	if m4 == 0 {
		goto bA
	}
	aJ = m4
	goto cR
g6:
	xd = m.Env.PyObject_GetAttr(m, aJ, m5)
	a = m.M
	aK = xd
	goto g7
g8:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = m9 + 1
hc:
	na = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < na {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = na + 1
hd:
	nb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nb {
		goto cU
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nc
	if nc != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cU:
	cS = fR
	bO = fS
	nd = 2
	ne = b + 264
	goto g9
ha:
	xi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	xj = m.G11
	if xi != xj {
		goto he
	}
	nk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if nk <= d3 {
		goto cV
	}
	if d3 <= nk>>1 {
		goto cV
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nl {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nl + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d3 + 1
	xk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(xk+d3<<2))) = aq
J:
	ns = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ns {
		goto cW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nt
	if nt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cW:
	nu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nu {
		S = l
		T = f
		U = g
		goto c
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nv
	if nv == 0 {
		ea = l
		eb = f
		ec = g
		ed = aq
		goto z
	}
	S = l
	T = f
	U = g
	goto c
hg:
	nq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nq {
		goto J
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nr
	if nr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto J
cX:
	np = 0
	c7 = H
	c8 = no
	c9 = fP
	da = np
	db = np
	dc = aq
	goto m
he:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	nn = 0
	d4 = m.Env.PyObject_VectorcallMethod(m, xn, b+264, int32(-2147483646), nn)
	a = m.M
	if d4 != 0 {
		goto hg
	}
	no = nn
	goto cX
cV:
	nm = 0
	xl = m.Env.PyList_Append(m, H, aq)
	a = m.M
	if xl < nm {
		no = nm
		goto cX
	}
	goto J
gR:
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto hh
	}
	xq = m.G20
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = m.Env.PyErr_GivenExceptionMatches(m, ny, xr)
	a = m.M
	if xs == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hh:
	nz = Fn783(m, fT)
	a = m.M
	if nz == 0 {
		goto bB
	}
	aL = nz
	goto cK
gS:
	fU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nA + 1
hi:
	nB = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nB {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nB + 1
hj:
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto cY
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cY:
	bP = fV
	cU = fU
	nE = 3
	nF = b + 264
	goto gT
cP:
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	ar = n4
	G = n5
	goto H
hk:
	nZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nZ {
		goto cZ
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = n0
	if n0 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cZ:
	xH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(xH)+112))
	a7 = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if a7 != 0 {
		goto hl
	}
	po = 0
	goto bC
aU:
	pw = f0
	px = cV
	py = f1
	pz = 0
	pA = x
	goto by
c0:
	f0 = 0
	f1 = bj
	goto aU
gV:
	R = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if R != 0 {
		goto hk
	}
	goto c0
cN:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nV + 1
	cX = fZ
	cY = nW
	goto cO
hm:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nT {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = nT + 1
hn:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741824 <= nU {
		cX = fY
		cY = d6
		goto cO
	}
	fZ = fY
	nV = nU
	nW = d6
	goto cN
cM:
	if cW < 3 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	xA = m.G1
	xB = m.G34
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+107293, b+80)
	a = m.M
	goto c0
gU:
	nQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nQ == 2 {
		goto hm
	}
	cW = nQ
	goto cM
ho:
	fX = 0
	if !(fX <= cW) {
		f0 = fX
		f1 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	nR = m.G1
	if cW == 1 {
		goto hp
	}
	nS = 29282
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nR + nS
	xE = m.G34
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = m.Env.PyErr_Format(m, xF, nR+56032, b+96)
	a = m.M
	f0 = fX
	f1 = 0
	goto aU
hp:
	nS = 107829
	goto hq
hl:
	cZ = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if cZ == 0 {
		po = 1
		goto bC
	}
	n1 = 0
	xI = m.T0[f2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	xJ = Fn1038(m, xI, 2)
	a = m.M
	if !(n1 <= xJ) {
		c7 = cZ
		c8 = a7
		c9 = cV
		da = 0
		db = R
		dc = n1
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < n2 {
		ar = cZ
		G = a7
		goto H
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = n3
	if n3 != 0 {
		ar = cZ
		G = a7
		goto H
	}
	n4 = cZ
	n5 = a7
	n6 = R
	goto cP
I:
	oi = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[0])))
	f4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[25])))
	xV = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, xU, f4, xV)
	a = m.M
	if c0 == 0 {
		goto hr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oj {
		as = c0
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = oj + 1
	as = c0
c1:
	d7 = 2061
	bQ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bQ == 0 {
		em = as
		en = d7
		eo = bj
		goto x
	}
	om = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < om {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = om + 1
hs:
	xZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = G
	x0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x1 = m.G32
	if x0 == x1 {
		goto ht
	}
	c1 = as
	bR = 0
	or = I
	os = -2147483647
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	Z = Fn772(m, c1, or, os)
	a = m.M
	if bR == 0 {
		goto aV
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ot {
		goto aV
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ou
	if ou != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aV:
	ov = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ov {
		goto c2
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ow
	if ow != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c2:
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ox {
		goto c3
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oy
	if oy != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
c3:
	c2 = 0
	if Z == c2 {
		pn = d7
		goto bF
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G11
	if x2 != x3 {
		goto hv
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oz <= d8 {
		goto c4
	}
	if d8 <= oz>>1 {
		goto c4
	}
	oA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oA {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = oA + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d8 + 1
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x4+d8<<2))) = Z
K:
	oE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oE {
		goto c5
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oF
	if oF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c5:
	x8 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[10])))
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(x9)+72))
	if oH == 0 {
		goto hx
	}
	ya = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, c, oG)
	a = m.M
	aa = ya
hy:
	bS = 2062
	if aa == 0 {
		pn = bS
		goto bF
	}
	oI = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[0])))
	f8 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[5])))
	yd = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, yc, f8, yd)
	a = m.M
	if c3 == 0 {
		goto hz
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < oJ {
		aM = c3
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = oJ + 1
	aM = c3
c6:
	yh = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[15])))
	yi = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if oN == 0 {
		goto hA
	}
	yj = m.T0[oN].(func(*base.Module, int32, int32) int32)(m, aM, oM)
	a = m.M
	aN = yj
hB:
	if aN != 0 {
		goto hC
	}
	oO = 0
	ab = ar
	ac = aM
	ad = c2
	ae = G
	af = bS
	ag = oO
	ah = oO
	ai = aa
	aj = f
	goto f
gX:
	ob = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ob {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ob + 1
hD:
	xL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(xL))) = f
	oc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == 0 {
		goto hE
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+8))
	if oe != 0 {
		goto hF
	}
hE:
	xM = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xM
	xN = m.G1
	xO = m.G16
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	xQ = m.Env.PyErr_Format(m, xP, xN+10760, b+64)
	a = m.M
	ei = 0
	ej = f3
	ek = bj
	el = a8
	goto y
hF:
	of = 0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[17])))
	xT = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, G, xS, a8)
	a = m.M
	if xT < of {
		ge = of
		gf = f3
		gg = a8
		goto aw
	}
	og = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < og {
		goto I
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oh
	if oh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto I
hr:
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok == 0 {
		goto hG
	}
	xW = m.G20
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_GivenExceptionMatches(m, ok, xX)
	a = m.M
	if xY == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hG:
	ol = Fn783(m, f4)
	a = m.M
	if ol == 0 {
		goto bE
	}
	as = ol
	goto c1
ht:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	on = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < on {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = on + 1
hH:
	oo = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < oo {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = oo + 1
hI:
	op = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < op {
		goto c7
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oq
	if oq != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c7:
	c1 = f5
	bR = f6
	or = b + 264
	os = 2
	goto hu
hJ:
	yp = Fn1026(m, aa, bU)
	a = m.M
	if yp != -1 {
		goto hK
	}
	ei = bU
	ej = bS
	ek = o1
	el = aa
	goto y
aW:
	ei = 0
	ej = gb
	ek = gc
	el = gd
	goto y
hv:
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	f7 = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, x7, b+264, int32(-2147483646), f7)
	a = m.M
	if d9 == f7 {
		gb = d7
		gc = f7
		gd = Z
		goto aW
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < oC {
		goto K
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = oD
	if oD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto K
c4:
	oB = 0
	x5 = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if oB <= x5 {
		goto K
	}
	gb = d7
	gc = oB
	gd = Z
	goto aW
hx:
	yb = m.Env.PyObject_GetAttr(m, c, oG)
	a = m.M
	aa = yb
	goto hy
hz:
	oK = m.Env.PyErr_Occurred(m)
	a = m.M
	if oK == 0 {
		goto hL
	}
	ye = m.G20
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, oK, yf)
	a = m.M
	if yg == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hL:
	oL = Fn783(m, f8)
	a = m.M
	if oL == 0 {
		ge = c2
		gf = bS
		gg = aa
		goto aw
	}
	aM = oL
	goto c6
hA:
	yk = m.Env.PyObject_GetAttr(m, aM, oM)
	a = m.M
	aN = yk
	goto hB
hC:
	oP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < oP {
		goto c8
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oQ
	if oQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c8:
	yl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ym = m.G32
	if yl == ym {
		goto hM
	}
	bT = 0
	oV = -2147483647
	c4 = aN
	oW = I
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bT
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yo
	bU = Fn772(m, c4, oW, oV)
	a = m.M
	if bT == 0 {
		goto aX
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oX {
		goto aX
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oY
	if oY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aX:
	oZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oZ {
		goto c9
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = o0
	if o0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
c9:
	o1 = 0
	if bU != 0 {
		goto hJ
	}
	gb = bS
	gc = o1
	gd = aa
	goto aW
hM:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oR {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oR + 1
hO:
	oS = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < oS {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = oS + 1
hP:
	oT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < oT {
		goto da
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = oU
	if oU != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
da:
	bT = ga
	oV = 2
	c4 = f9
	oW = b + 264
	goto hN
hK:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < o2 {
		goto db
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = o3
	if o3 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
db:
	o4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if !(o4 <= 1073741823) {
		S = ar
		T = f
		U = G
		goto c
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = o5
	if o5 != 0 {
		S = ar
		T = f
		U = G
		goto c
	}
	ea = ar
	eb = f
	ec = G
	ed = bU
	goto z
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = po
	pr = m.G1
	if a7 != 0 {
		goto hQ
	}
	ps = 29282
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pr + ps
	yr = m.G34
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pr+56032, b+112)
	a = m.M
	ep = a7
	eq = cV
	er = gi
	goto w
hQ:
	ps = 107829
	goto hR
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pB
	pE = m.G1
	if a6 != 0 {
		goto hS
	}
	pF = 29282
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pE + pF
	yw = m.G34
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, pE+56032, b+160)
	a = m.M
	gn = 0
	yz = m.G5
	aO = gn
	aP = gl
	aQ = a5
	aR = gn
	aS = a6
	aT = gn
	aU = yz
	goto d
hS:
	pF = 107829
	goto hT
dc:
	zW = m.G26
	if o == zW {
		goto dd
	}
	zX = m.G14
	if o == zX {
		goto dd
	}
	zY = m.G5
	if o != zY {
		goto hU
	}
dd:
	zZ = m.G26
	rP = base.B2i32(o == zZ)
hV:
	if rP == 0 {
		e = o
		F = aX
		t = d
		goto a0
	}
	rQ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[0])))
	gL = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[18])))
	z1 = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, z0, gL, z1)
	a = m.M
	if do == 0 {
		goto hW
	}
	rR = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rR {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = rR + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = do
	aY = do
hY:
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z6 = m.G11
	if z5 != z6 {
		goto hZ
	}
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rU <= eJ {
		goto de
	}
	if eJ <= rU>>1 {
		goto de
	}
	rV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rV {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = rV + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eJ + 1
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z7+eJ<<2))) = aY
L:
	rZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rZ {
		goto df
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = r0
	if r0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
df:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+56))
	if r3 == r1 {
		goto h1
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	if r4 != 0 {
		goto h2
	}
h1:
	Ab = *(*int32)(unsafe.Add(a, uint32(r2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ab
	Ac = m.G1
	Ad = m.G16
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = m.Env.PyErr_Format(m, Ae, Ac+72129, b)
	a = m.M
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r5
	A = o
	B = r5
	C = aX
	D = 2083
	E = d
	goto a
a9:
	o = n
	aX = V
	goto dc
dg:
	bt = n
	aw = rH
	ax = rI
	bu = c
	bv = V
	bw = rJ
	ay = rK
	az = rL
	aA = rM
	bx = d
	goto h
b:
	eI = 0
	rH = eI
	rI = X
	rJ = Y
	rK = eI
	rL = eI
	rM = eI
	goto dg
dU:
	pT = 0
	pU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if pT <= pU {
		pV = pU
		goto dV
	}
	X = pT
	Y = 2074
	goto b
dW:
	yG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	yH = m.G33
	if yG != yH {
		goto h3
	}
	yI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if yI != 1 {
		goto h4
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = dd & 32
	pZ = int32(uint32(dd)>>2) & 7
	if pZ == 1 {
		goto h5
	}
	if pZ != 2 {
		goto h6
	}
	if gq == 0 {
		goto h7
	}
	if dd&64 != 0 {
		goto h8
	}
	p0 = 28
h9:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+p0))))
	de = yJ
M:
	if de == 44 {
		df = pX
		goto t
	}
h4:
	df = 1
	goto t
h3:
	p4 = 0
	yR = m.Env.PyObject_RichCompare(m, s, pY, int32(3))
	a = m.M
	p5 = Fn963(m, yR)
	a = m.M
	if p5 < p4 {
		X = p4
		Y = pW
		goto b
	}
	df = p5
	goto t
h6:
	if gq == 0 {
		goto ia
	}
	if dd&64 != 0 {
		goto ib
	}
	p2 = 28
ic:
	p3 = s + p2
id:
	yQ = *(*int32)(unsafe.Add(a, uint32(p3)))
	de = yQ
	goto M
h7:
	yN = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(yN))))
	de = yO
	goto M
h5:
	if gq == 0 {
		goto ie
	}
	if dd&64 != 0 {
		goto ig
	}
	p1 = 28
ih:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(s+p1))))
	de = yK
	goto M
h8:
	p0 = 20
	goto h9
ie:
	yL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(yL))))
	de = yM
	goto M
ig:
	p1 = 20
	goto ih
ia:
	yP = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = yP
	goto id
ib:
	p2 = 20
	goto ic
dX:
	qc = m.Env.PyErr_Occurred(m)
	a = m.M
	if qc == 0 {
		goto dh
	}
	yU = m.G20
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, qc, yV)
	a = m.M
	if yW != 0 {
		goto ii
	}
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qd
	X = qd
	Y = 2077
	goto b
dh:
	gs = Fn783(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gs
	if gs != 0 {
		a9 = gs
		goto dZ
	}
	X = 0
	Y = 2077
	goto b
ii:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dh
d0:
	eu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qe {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = qe + 1
ij:
	qf = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qf {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = qf + 1
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ev
	qg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qg {
		goto di
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qh
	if qh != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
di:
	b4 = eu
	dh = ev
	qi = 3
	qj = b + 264
	goto d1
d3:
	W = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if W == 0 {
		X = bn
		Y = ba
		goto b
	}
	qB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qB {
		goto dj
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qC
	if qC != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dj:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gx
	zb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	b5 = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	if b5 == gx {
		qE = gx
		goto il
	}
	qD = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qD
	if qD != 0 {
		goto im
	}
	qE = 1
il:
	qF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qF {
		goto dk
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qG
	if qG != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dk:
	qH = 0
	zc = Fn1035(m)
	a = m.M
	if zc != 0 {
		X = qH
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qE
	qI = m.G1
	if b5 != 0 {
		goto in
	}
	qJ = 29282
io:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qI + qJ
	zd = m.G34
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, qI+56032, b+48)
	a = m.M
	X = qH
	Y = ba
	goto b
ip:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dj
	qx = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qx {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qx + 1
iq:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gv
	qy = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < qy {
		gw = dj
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = qy + 1
	gw = dj
	goto bd
bc:
	if di < 3 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	y4 = m.G1
	y5 = m.G34
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+107293, b+16)
	a = m.M
	X = bn
	Y = ba
	goto b
d2:
	qu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if qu == 2 {
		goto ip
	}
	di = qu
	goto bc
ir:
	gu = 0
	if di < gu {
		X = gu
		Y = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = di
	qv = m.G1
	if di == 1 {
		goto is
	}
	qw = 29282
it:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qv + qw
	y8 = m.G34
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, qv+56032, b+32)
	a = m.M
	X = gu
	Y = ba
	goto b
is:
	qw = 107829
	goto it
im:
	qK = 0
	zg = m.T0[gy].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	zh = Fn1038(m, zg, 2)
	a = m.M
	if qK <= zh {
		goto iu
	}
	gz = 0
	rH = W
	rI = gz
	rJ = ba
	rK = qK
	rL = gz
	rM = gz
	goto dg
in:
	qJ = 107829
	goto io
iu:
	qL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qL {
		z = b5
		goto ai
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qM
	if qM != 0 {
		z = b5
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = b5
	goto ai
d6:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto dl
	}
	zk = m.G20
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = m.Env.PyErr_GivenExceptionMatches(m, qU, zl)
	a = m.M
	if zm != 0 {
		goto iv
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = qV
	qW = qV
iw:
	A = at
	B = qW
	C = z
	D = 2078
	E = d
	goto a
dl:
	gB = Fn783(m, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gB
	if gB != 0 {
		bo = gB
		goto d8
	}
	qW = bn
	goto iw
iv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
ea:
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qY {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qY + 1
ix:
	qZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < qZ {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = qZ + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b8
	gC = 2
	gD = b + 264
	q0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < q0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = q1
	if q1 != 0 {
		bb = b7
		bp = b8
		ey = gD
		ez = gC
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bb = b7
	bp = b8
	ey = gD
	ez = gC
	goto ak
N:
	r9 = at
	sa = 0
	sb = z
	sc = eG
	sd = eH
	se = d
	goto em
eb:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gE = 0
	eB = m.Env.PyObject_VectorcallMethod(m, zx, b+264, int32(-2147483646), gE)
	a = m.M
	if eB == gE {
		eG = ex
		eH = gE
		goto N
	}
	rb = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < rb {
		goto u
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = rc
	if rc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	goto u
bi:
	ra = 0
	zv = m.Env.PyList_Append(m, c, au)
	a = m.M
	if zv < ra {
		eG = ex
		eH = ra
		goto N
	}
	goto u
ed:
	zB = m.Env.PyObject_GetAttr(m, c, rf)
	a = m.M
	gF = zB
	goto ee
ef:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto dm
	}
	zE = m.G20
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_GivenExceptionMatches(m, rj, zF)
	a = m.M
	if zG != 0 {
		goto iz
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rk
	A = at
	B = rk
	C = z
	D = bq
	E = d
	goto a
dm:
	gH = Fn783(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gH
	if gH == 0 {
		A = at
		B = b9
		C = z
		D = bq
		E = d
		goto a
	}
	br = gH
	goto eh
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dm
ei:
	zK = m.Env.PyObject_GetAttr(m, br, rl)
	a = m.M
	aV = zK
	goto ej
ek:
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	rq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rq {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = rq + 1
iA:
	rr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rr {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = rr + 1
iB:
	gI = 2
	gJ = b + 264
	rs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rs {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rt
	if rt != 0 {
		bc = dn
		bs = dm
		eC = gI
		eD = gJ
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bc = dn
	bs = dm
	eC = gI
	eD = gJ
	goto am
el:
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	zQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	zR = m.G11
	if zQ != zR {
		goto iC
	}
	ry = *(*int32)(unsafe.Add(a, uint32(av)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ry <= eE {
		goto dn
	}
	if eE <= ry>>1 {
		goto dn
	}
	rz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rz {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = rz + 1
iD:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eE + 1
	zS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(zS+eE<<2))) = aW
O:
	rD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rD {
		goto do
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rE
	if rE != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	rF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rF {
		goto dp
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rG
	if rG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	o = at
	aX = z
	goto dc
iC:
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	gK = 0
	eF = m.Env.PyObject_VectorcallMethod(m, zV, b+264, int32(-2147483646), gK)
	a = m.M
	if eF == gK {
		eG = bq
		eH = gK
		goto N
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < rB {
		goto O
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = rC
	if rC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto O
dn:
	rA = 0
	zT = m.Env.PyList_Append(m, av, aW)
	a = m.M
	if zT < rA {
		eG = bq
		eH = rA
		goto N
	}
	goto O
hU:
	rN = 0
	rO = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if rN <= rO {
		rP = rO
		goto hV
	}
	A = o
	B = rN
	C = aX
	D = 2081
	E = d
	goto a
hW:
	rS = m.Env.PyErr_Occurred(m)
	a = m.M
	if rS == 0 {
		goto dq
	}
	z2 = m.G20
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = m.Env.PyErr_GivenExceptionMatches(m, rS, z3)
	a = m.M
	if z4 != 0 {
		goto iE
	}
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = rT
	A = o
	B = rT
	C = aX
	D = 2082
	E = d
	goto a
dq:
	gM = Fn783(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gM
	if gM != 0 {
		aY = gM
		goto hY
	}
	A = o
	B = 0
	C = aX
	D = 2082
	E = d
	goto a
iE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dq
dr:
	goto eq
hZ:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	gN = 0
	eK = m.Env.PyObject_VectorcallMethod(m, Aa, b+264, int32(-2147483646), gN)
	a = m.M
	if eK == gN {
		r8 = gN
		goto dr
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rX {
		goto L
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rY
	if rY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	goto L
de:
	rW = 0
	z8 = m.Env.PyList_Append(m, c, aY)
	a = m.M
	if rW <= z8 {
		goto L
	}
	r8 = rW
	goto dr
h2:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[22])))
	gO = m.T0[r4].(func(*base.Module, int32, int32) int32)(m, o, Ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gO
	if gO == 0 {
		A = o
		B = 0
		C = aX
		D = 2083
		E = d
		goto a
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r6 {
		goto ds
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = r7
	if r7 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	e = gO
	F = aX
	t = d
	goto a0
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9611(m, ag)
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
	Fn9729(m, tN, s+232, s+268, s+264)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = t7 + 49487
	AS = m.G6
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	bu = m.Env.PyObject_CallFunction(m, AT, t7+29282, s)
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
	Fn9598(m, ud+72697, cA, ud+2456)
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
	Ax = Fn9728(m)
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
	AB = m.Env.PyErr_Format(m, AA, Ay+56032, b+112)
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
	Ar = Fn9728(m)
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
	Av = m.Env.PyErr_Format(m, Au, As+56032, b+224)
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
	zN = Fn9604(m, a7, az)
	a = m.M
	h5 = zN
bH:
	if h5 == 0 {
		aC = ay
		goto A
	}
ai:
	sf = m.G1
	Fn9598(m, sf+72691, ay, sf+2456)
	a = m.M
	Fn9729(m, l1, b+248, b+256, b+252)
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
	zZ = Fn9597(m, a8, eR, eQ)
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
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[29])))
	oW = x1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oW
	oX = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[30])))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[31])))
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
	x8 = m.Env.PyErr_Format(m, x7, x5+78210, b+128)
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
	xp = Fn9604(m, aS, an)
	a = m.M
	gZ = xp
bJ:
	if gZ == 0 {
		aq = L
		goto B
	}
ap:
	nR = m.G1
	Fn9598(m, nR+72691, L, nR+2456)
	a = m.M
	Fn9729(m, l1, b+256, b+244, b+248)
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
	xB = Fn9597(m, aT, dN, dM)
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
	ko = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[32])))
	if kn == 0 {
		goto dI
	}
	vb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[33])))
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
	vy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[32])))
	f1 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[34])))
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
	vD = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[32])))
	f4 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[35])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[36])))
	kQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < kQ {
		c1 = f7
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = kQ + 1
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[36])))
	c1 = vK
au:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	vL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	vM = m.G5
	vN = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[29])))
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
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[29])))
	kR = vP
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kR
	kS = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[30])))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[31])))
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
	vW = m.Env.PyErr_Format(m, vV, vT+78210, b+16)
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
	fy = Fn9597(m, uP, cQ, cR)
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
	uz = Fn9597(m, iK, iL, iM)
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
	uB = Fn9686(m, uA, by, iU)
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
	uH = Fn9597(m, i4, i5, i6)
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
	m.Env.PyErr_SetString(m, un, ul+38944)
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
	iA = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[37])))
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
	je = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[38])))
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
	jh = Fn9725(m, l0, aH, b+260)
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
	bc = Fn9597(m, jJ, jI, jK)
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
	uW = Fn9686(m, uV, fE, bc)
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
	uZ = Fn9686(m, uX, 2, uY)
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
	bC = Fn9597(m, u5, cV, cW)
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
	j7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[38])))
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
	ka = Fn9725(m, l0, aI, b+260)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[39])))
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
	vl = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[32])))
	fT = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[40])))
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
	vq = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[32])))
	fW = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[41])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[42])))
	kF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kF {
		c1 = fZ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kF + 1
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[42])))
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
	fP = Fn9607(m, fO)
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
	fR = Fn9607(m, fQ)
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
	fU = Fn9607(m, fT)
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
	fX = Fn9607(m, fW)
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
	f2 = Fn9607(m, f1)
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
	f5 = Fn9607(m, f4)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[43])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[44])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[42])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[45])))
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
	dk = Fn9597(m, lX, lZ, lY)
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
	gx = Fn9726(m, wE, wF)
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
	Fn9594(m, l1, P, aK, aa)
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
	wh = Fn9597(m, c9, dc, db)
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
	wc = Fn9624(m, le, wb)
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
	wM = Fn9604(m, aL, am)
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
	gO = Fn9689(m, gM, gN)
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
	xi = Fn9728(m)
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
	xm = m.Env.PyErr_Format(m, xl, xj+56032, b+64)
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
	w6 = m.Env.PyErr_Format(m, w5, w3+107293, b+32)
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
	m7 = 29282
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m6 + m7
	w7 = m.G34
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = m.Env.PyErr_Format(m, w8, m6+56032, b+48)
	a = m.M
	aQ = m5
	aR = gQ
	goto f
fP:
	m7 = 107829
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
		gU = xb + 29282
		gV = nb
		goto aY
	}
	bV = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	xc = m.G1
	if bV == 0 {
		gU = xc + 107829
		gV = 1
		goto aY
	}
	bW = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	xd = m.G1
	if bW == 0 {
		gU = xd + 29282
		gV = 2
		goto aY
	}
	xe = m.T0[dC].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xf = Fn9727(m, xe, 3)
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
	Fn9580(m, xV)
	a = m.M
	xW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = xX
	Fn9580(m, xW)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn9580(m, xY)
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
	Fn9622(m, l0+16)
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
	ik = xQ + 29282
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
	xL = m.Env.PyErr_Format(m, xK, xI+107293, b+80)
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
	oC = 29282
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oB + oC
	xM = m.G34
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = m.Env.PyErr_Format(m, xN, oB+56032, b+96)
	a = m.M
	d = l0
	e = l1
	f = b
	g = g6
	h = oA
	goto a
f8:
	oC = 107829
	goto f9
f3:
	oN = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oN
	xR = m.G1
	if oN == 0 {
		ik = xR + 107829
		il = 1
		goto ab
	}
	b6 = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	xS = m.G1
	if b6 == 0 {
		ik = xS + 29282
		il = 2
		goto ab
	}
	oO = 0
	xT = m.T0[dX].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	xU = Fn9727(m, xT, 3)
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
	dY = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[43])))
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[44])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[42])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[45])))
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
	Fn9594(m, l1, T, aX, ad)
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
	yu = Fn9597(m, aU, d8, d7)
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
	yp = Fn9624(m, pk, yo)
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
	yR = Fn9597(m, cb, p5, p6)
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
	hB = Fn9597(m, yW, eh, ei)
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
	qp = Fn9726(m, yX, yY)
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
	y8 = Fn9604(m, a0, ax)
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
	Fn9580(m, Ak)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	Fn9580(m, Am)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cy
	Fn9580(m, An)
	a = m.M
	Ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cw
	Fn9580(m, Ao)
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
	Fn9622(m, l0+16)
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
	zG = Fn9728(m)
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
	zK = m.Env.PyErr_Format(m, zJ, zH+56032, b+176)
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
	hT = Fn9689(m, hR, hS)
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
	zt = m.Env.PyErr_Format(m, zs, zq+107293, b+144)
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
	rp = 29282
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro + rp
	zu = m.G34
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = m.Env.PyErr_Format(m, zv, ro+56032, b+160)
	a = m.M
	hY = rn
	hZ = hX
	goto bu
hC:
	rp = 107829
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
		eL = zx + 29282
		goto R
	}
	zz = m.G1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cj == 0 {
		eK = 1
		eL = zz + 107829
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cj
	zA = m.G1
	rv = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if rv == 0 {
		eK = 2
		eL = zA + 29282
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = rv
	zB = m.G1
	ck = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ck == 0 {
		eK = 3
		eL = zB + 29282
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ck
	zC = m.T0[ci].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	zD = Fn9727(m, zC, 4)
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
	e4 = Ad + 29282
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
	z9 = m.Env.PyErr_Format(m, z8, z6+107293, b+192)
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
	s1 = 29282
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s0 + s1
	Aa = m.G34
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = m.Env.PyErr_Format(m, Ab, s0+56032, b+208)
	a = m.M
	d = l0
	e = l1
	f = b
	g = id
	h = sZ
	goto a
hQ:
	s1 = 107829
	goto hR
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = te
	Af = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ct == 0 {
		e3 = 1
		e4 = Af + 107829
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	Ag = m.G1
	cu = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cu == 0 {
		e3 = 2
		e4 = Ag + 29282
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	Ah = m.G1
	cv = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cv == 0 {
		e3 = 3
		e4 = Ah + 29282
		goto x
	}
	Ai = m.T0[cs].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Aj = Fn9727(m, Ai, 4)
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
