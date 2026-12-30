//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p17"
	"unsafe"
)

func Fn526(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 76248
	v = m.G10
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+98852, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, r3, b, gq, gr, r4, gs, r5, gt, r6, r7, t, eh, ei, w, r8 int32
	var ej, aB, r9, gu, ek, gv, el, gw, sa, gx, sb, cC, sc, sd, se, gy int32
	var gz, gA, sf, em, sg, sh, gB, gC, gD, si, en, d, bb, sj, sk, sl int32
	var sm, gE, sn, c, cD, so, gF, sp, eo, sq, bQ, gG, gH, sr, ss, st int32
	var cE, ep, eq, aC, su, gI, sv, gJ, sw, sx, T, er, gK, gL, sy, sz int32
	var bc, bR, gM, gN, es, et, gO, gP, ao, cF, aD, cG, gQ, sA, gR, gS int32
	var gT, gU, cH, sB, sC, gV, sD, gW, sE, sF, aE, cI, gX, gY, gZ, g0 int32
	var bd, sG, eu, cJ, sH, sI, sJ, g1, ap, sK, bS, g2, sL, sM, sN, ev int32
	var g3, sO, sP, sQ, g4, g5, g6, g7, cK, sR, ew, cL, sS, sT, sU, g8 int32
	var be, sV, sW, bT, g9, ha, sX, sY, sZ, hb, L, cM, hc, hd, he, hf int32
	var ex, hg, s0, hh, s1, hi, s2, s3, F, bf, ey, hj, s4, hk, s5, hl int32
	var s6, s7, aq, s8, hm, s9, hn, ta, tb, aF, tc, aG, ho, td, te, bU int32
	var hp, hq, hr, hs, ht, hu, hv, hw, ez, hx, hy, cN, hz, hA, hB, tf int32
	var eA, tg, bV, hC, hD, th, ti, tj, hE, ae, tk, hF, tl, hG, tm, tn int32
	var U, hH, eB, eC, hI, hJ, hK, to, tp, eD, bg, hL, hM, eE, eF, hN int32
	var hO, aH, cO, cP, tq, hP, bW, cQ, hQ, hR, hS, hT, eG, hU, hV, hW int32
	var tr, hX, ts, hY, tt, tu, tv, tw, hZ, bX, h0, h1, tx, h2, ty, h3 int32
	var tz, tA, eH, h4, tB, h5, tC, h6, tD, tE, aI, tF, tG, aJ, h7, tH int32
	var tI, h8, eI, h9, ia, ib, ic, id, ie, ig, eJ, ih, ii, ij, tJ, ik int32
	var tK, il, tL, tM, im, eK, in, tN, io, tO, ip, tP, tQ, N, iq, tR int32
	var tS, tT, tU, ir, is, it, iu, iv, eL, tV, iw, tW, ix, tX, tY, z int32
	var iy, cR, iz, iA, tZ, iB, t0, iC, t1, t2, cS, t3, ar, iD, t4, t5 int32
	var V, iE, iF, eM, iG, iH, iI, iJ, iK, iL, cT, eN, t6, t7, t8, t9 int32
	var iM, iN, iO, iP, iQ, eO, ua, iR, ub, iS, uc, ud, ue, uf, iT, iU int32
	var iV, ug, bY, iW, uh, ui, uj, eP, aK, uk, bZ, iX, ul, um, un, eQ int32
	var cU, iY, uo, up, iZ, uq, ur, i0, i1, i2, i3, i4, b0, eR, i5, i6 int32
	var eS, i7, i8, eT, us, ut, af, i9, ja, eU, jb, uu, jc, uv, jd, uw int32
	var ux, x, cV, je, jf, uy, jg, uz, jh, uA, uB, eV, uC, ji, uD, jj int32
	var uE, uF, aL, uG, uH, aM, jk, uI, uJ, b1, jl, jm, eW, jn, jo, jp int32
	var jq, jr, js, jt, ju, eX, jv, jw, eY, jx, eZ, aN, e0, uK, uL, uM int32
	var jy, uN, uO, jz, jA, jB, jC, jD, b2, jE, jF, jG, jH, e1, uP, uQ int32
	var uR, W, cW, jI, jJ, jK, jL, e2, jM, jN, jO, uS, jP, uT, jQ, uU int32
	var uV, O, b3, e3, jR, uW, jS, uX, jT, uY, uZ, aO, u0, jU, u1, jV int32
	var u2, u3, aP, u4, aQ, jW, u5, u6, b4, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, e4, j5, j6, cX, j7, j8, u7, u8, j9, u9, ka, va, vb, y, kb int32
	var kc, e5, kd, vc, ke, vd, kf, ve, vf, aR, vg, vh, kg, vi, kh, vj int32
	var vk, cY, vl, vm, aS, ki, vn, vo, b5, kj, kk, kl, km, e6, kn, ko int32
	var kp, kq, kr, ks, kt, vp, ku, vq, kv, e7, kw, kx, vr, e8, vs, b6 int32
	var ky, kz, vt, vu, vv, vw, vx, kA, ag, vy, kB, vz, kC, vA, vB, e9 int32
	var vC, fa, kD, kE, fb, vD, vE, fc, b7, kF, kG, fd, fe, ff, kH, kI int32
	var as, cZ, c0, vF, kJ, X, kK, kL, fg, kM, kN, fh, vG, vH, vI, vJ int32
	var vK, kO, kP, vL, kQ, kR, kS, P, vM, c1, vN, vO, c2, vP, vQ, vR int32
	var kT, Y, vS, c3, vT, vU, vV, vW, vX, kU, at, kV, vY, vZ, kW, v0 int32
	var v1, kX, kY, kZ, k0, k1, bh, v2, k2, k3, k4, k5, v3, v4, v5, k6 int32
	var Z, c4, k7, k8, k9, la, lb, v6, lc, ld, v7, le, v8, lf, v9, wa int32
	var aa, wb, b8, lg, lh, wc, li, wd, lj, we, wf, au, wg, wh, lk, wi int32
	var ll, wj, wk, aT, wl, wm, aU, lm, wn, wo, b9, ln, lo, lp, lq, lr int32
	var ls, lt, lu, fi, lv, lw, fj, lx, ly, wp, lz, wq, lA, lB, wr, c5 int32
	var ws, wt, c6, wu, wv, ww, lC, bi, wx, wy, wz, ca, lD, lE, wA, wB int32
	var wC, lF, ab, c7, lG, lH, lI, lJ, wD, lK, wE, lL, wF, lM, wG, wH int32
	var G, wI, lN, lO, wJ, lP, wK, lQ, wL, wM, av, wN, wO, lR, wP, lS int32
	var wQ, wR, aV, wS, wT, aw, lT, wU, wV, cb, lU, lV, lW, lX, lY, lZ int32
	var l3, l4, l5, fk, l6, l7, fl, l8, l9, ma, wW, mb, wX, mc, md, bj int32
	var bk, bl, A, B, c8, c9, da, me, mf, mg, db, mh, mi, mj, dc, mk int32
	var ml, cc, cd, ce, mm, dd, de, df, dg, dh, di, mn, dj, dk, dl, dm int32
	var mo, dn, do, dp, dq, mp, H, I, J, mq, mr, ms, fm, n, o, p int32
	var q, r, bm, mt, mu, wY, dr, aW, ax, wZ, mv, w0, w1, w2, w3, w4 int32
	var fn, mw, fo, mx, w5, my, fp, mz, w6, w7, fq, mA, fr, mB, w8, ac int32
	var mC, mD, w9, mE, xa, mF, xb, xc, Q, mG, xd, xe, xf, xg, mH, mI int32
	var ds, fs, mJ, bn, mK, bo, mL, ad, s, mM, xh, ft, xi, cf, mN, mO int32
	var xj, xk, xl, mP, ah, xm, mQ, xn, mR, xo, xp, u, mS, mT, xq, xr int32
	var xs, xt, mU, xu, mV, fu, mW, fv, fw, mX, mY, fx, mZ, xv, cg, m0 int32
	var fy, fz, m1, xw, m2, fA, bp, xx, xy, xz, dt, fB, m3, fC, m4, xA int32
	var m5, fD, m6, xB, m7, ch, fE, xC, du, m8, m9, dv, xD, xE, dw, na int32
	var nb, nc, nd, ne, nf, ci, ng, fF, nh, xF, ai, ni, nj, xG, nk, xH int32
	var nl, xI, xJ, nm, aX, xK, xL, xM, nn, no, np, dx, fG, xN, xO, xP int32
	var nq, nr, xQ, xR, R, ns, nt, nu, nv, nw, xS, xT, dy, nx, fH, ny int32
	var nz, nA, nB, nC, nD, nE, xU, nF, xV, xW, nG, xX, v, xY, aY, xZ int32
	var S, x0, x1, x2, cj, fI, fJ, nH, nI, fK, fL, nJ, fM, x3, fN, nK int32
	var x4, nL, fO, nM, fP, fQ, nN, nO, fR, nP, x5, K, dz, x6, x7, nQ int32
	var nR, fS, nS, x8, ck, nT, nU, aZ, x9, ya, yb, nV, nW, nX, dA, fT int32
	var yc, yd, ye, nY, nZ, yf, yg, aj, n0, n1, n2, n3, yh, yi, dB, n4 int32
	var n5, n6, n7, yj, yk, yl, ym, fU, a0, cl, n8, ak, fV, yn, n9, oa int32
	var fW, ob, cm, oc, fX, yo, yp, yq, od, fY, oe, yr, ay, of, og, a1 int32
	var ys, yt, yu, oh, oi, yv, yw, az, oj, ok, ol, yx, yy, dC, om, on int32
	var oo, op, oq, or, yz, os, yA, yB, dD, dE, ot, ou, yC, yD, yE, yF int32
	var yG, yH, bq, ov, fZ, br, bs, ow, ox, oy, dF, oz, oA, oB, oC, oD int32
	var oE, bt, dG, dH, yI, yJ, dI, oF, oG, oH, oI, oJ, oK, dJ, cn, oL int32
	var al, oM, yK, oN, oO, oP, f0, oQ, co, oR, f1, oS, bu, bv, f2, oT int32
	var oU, oV, dK, oW, oX, oY, oZ, o0, o1, bw, dL, dM, yL, yM, dN, o2 int32
	var o3, o4, o5, o6, o7, a2, o8, o9, pa, pb, pc, dO, pd, pe, pf, yN int32
	var pg, yO, ph, yP, yQ, yR, yS, pi, f3, a3, yT, yU, yV, pj, pk, pl int32
	var dP, f4, yW, yX, yY, pm, pn, yZ, y0, C, po, pp, pq, pr, ps, y1 int32
	var pt, y2, pu, y3, y4, a4, y5, a5, pv, y6, y7, dQ, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, dR, f5, pF, pG, a6, y8, y9, za, pH, pI, pJ int32
	var dS, f6, zb, zc, zd, pK, pL, ze, zf, D, pM, pN, pO, f7, pP, zg int32
	var pQ, zh, pR, zi, zj, bx, pS, zk, zl, dT, pT, pU, pV, pW, pX, pY int32
	var f8, pZ, p0, p1, p2, p3, p4, dU, p5, p6, p7, dV, p8, p9, qa, dW int32
	var qb, qc, qd, dX, zm, qe, dY, dZ, qf, qg, qh, qi, qj, qk, ql, f9 int32
	var ga, gb, gc, gd, zn, qm, zo, qn, qo, ge, qp, gf, cp, cq, cr, qq int32
	var qr, qs, qt, qu, by, bz, bA, bB, bC, bD, cs, a7, qv, qw, qx, qy int32
	var qz, qA, qB, qC, qD, qE, qF, am, zp, zq, qG, qH, qI, gg, qJ, ct int32
	var qK, gh, qL, bE, bF, gi, qM, qN, qO, d0, qP, qQ, qR, qS, qT, qU int32
	var bG, d1, d2, zr, zs, d3, qV, qW, qX, qY, qZ, q0, aA, a8, gj, gk int32
	var bH, e, f, g, h, i, j, k, l, q1, d4, zt, d5, d6, q2, q3 int32
	var q4, q5, q6, q7, cu, a9, d7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var d8, rh, ri, rj, d9, rk, rl, rm, an, zu, rn, zv, ro, rp, rq, gl int32
	var rr, cv, rs, gm, rt, bI, gn, bJ, zw, ru, zx, rv, rw, rx, ea, ry int32
	var rz, rA, rB, rC, rD, bK, eb, ec, zy, zz, ed, rE, rF, rG, rH, rI int32
	var rJ, ba, zA, ee, rK, zB, rL, zC, zD, cw, cx, cy, cz, cA, cB, ef int32
	var rM, rN, eg, rO, rP, rQ, bL, bM, bN, bO, gp, bP, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, r1, r2 int32
	_, _, _, _, _ = xE, yJ, yM, zs, zz
	E = 0
	r3 = m.G0
	b = r3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq + 1
dg:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gr + 1
dh:
	r4 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[0])))
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if gt == 0 {
		goto di
	}
	r6 = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, l1, gs)
	a = m.M
	t = r6
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto dk
	}
	eh = 0
	cw = eh
	cx = l1
	cy = l2
	cz = eh
	cA = 293
	cB = eh
o:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ef == 0 {
		goto v
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rM {
		goto v
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rN
	if rN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eg == 0 {
		goto w
	}
	rO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rO {
		goto w
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rP
	if rP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
w:
	rQ = m.G1
	Fn4709(m, rQ+11435, cA, rQ+1425)
	a = m.M
	bL = cw
	bM = cx
	bN = cy
	bO = cz
	gp = 0
	bP = cB
a0:
	if t == 0 {
		goto x
	}
	rR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rR {
		goto x
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rS
	if rS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rT {
		goto y
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rU
	if rU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bP == 0 {
		goto z
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rV {
		goto z
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rW
	if rW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < rX {
		goto A
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = rY
	if rY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < rZ {
		goto B
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = r0
	if r0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bN == 0 {
		goto C
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < r1 {
		goto C
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = r2
	if r2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	m.G0 = b + 96
	return gp
di:
	r7 = m.Env.PyObject_GetAttr(m, l1, gs)
	a = m.M
	t = r7
	goto dj
dk:
	ei = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ej = r8
dl:
	aB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if aB == 0 {
		goto dm
	}
	r9 = m.G5
	if aB != r9 {
		goto dn
	}
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if gu != 0 {
		ej = gu
		goto dl
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	gx = ek
do:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	sb = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 != sb {
		goto dp
	}
	if 1073741823 < cC {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dq:
	sc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sc
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gy = m.Env.PyObject_VectorcallMethod(m, se, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gz {
		em = gy
		goto dr
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gA
	if gA != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ds:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	em = sf
dr:
	if em != 0 {
		d = em
		goto a1
	}
	bm = 298
dt:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(w)+88))
	wY = m.G22
	if mu != 0 {
		goto du
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	ad = mt
	s = dr
p:
	mM = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[2])))
	ft = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[3])))
	xi = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, xh, ft, xi)
	a = m.M
	if cf == 0 {
		goto dv
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mN {
		ah = cf
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mN + 1
	ah = cf
a2:
	xm = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[4])))
	xn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if mR == 0 {
		goto dw
	}
	xo = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ah, mQ)
	a = m.M
	u = xo
dx:
	if u != 0 {
		goto dy
	}
	pa = ah
	pb = 308
	pc = 0
dz:
	dO = 0
	e = dO
	f = l2
	g = dO
	h = pa
	i = pb
	j = dO
	k = pc
	l = dO
a:
	q1 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(q1)))
	zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(q1))) = zt
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d4 == 0 {
		goto D
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q2 {
		goto D
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q3
	if q3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d6 == 0 {
		goto E
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < q4 {
		goto E
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = q5
	if q5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
E:
	if d5 == 0 {
		goto F
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < q6 {
		goto F
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = q7
	if q7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
F:
	cu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d7 == a9 {
		goto G
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < q8 {
		goto G
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = q9
	if q9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
G:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ra
	if k == ra {
		goto H
	}
	rb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rb {
		goto H
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rc
	if rc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	rd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rd {
		goto I
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = re
	if re != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rf {
		goto J
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rg
	if rg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto K
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < rh {
		goto K
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ri
	if ri != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
K:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rj
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 == rj {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < rk {
		goto L
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = rl
	if rl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	rm = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	an = *(*int32)(unsafe.Add(a, uint32(rm)))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(rm))) = zu
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rn
	if an == rn {
		goto dA
	}
	zv = m.G5
	if an != zv {
		goto dB
	}
dA:
	ro = 0
	if an == ro {
		goto M
	}
	rp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rp {
		goto M
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rq
	if rq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	rt = 0
	bI = rt
	gn = ro
	bJ = rt
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	Fn4888(m, cu, b+80, b+84, b+88)
	a = m.M
	zw = m.G5
	ru = *(*int32)(unsafe.Add(a, uint32(zw)))
	if 1073741823 < ru {
		goto dD
	}
	zx = m.G5
	*(*int32)(unsafe.Add(a, uint32(zx))) = ru + 1
dD:
	rv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rv {
		goto a3
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rw
	if rw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	rx = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = gn
	if ea == 0 {
		goto N
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ry {
		goto N
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rz
	if rz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
N:
	if bJ == 0 {
		goto O
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rA {
		goto O
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rB
	if rB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	rC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rC {
		goto P
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rD
	if rD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ec == 0 {
		goto a4
	}
	zy = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if zy == bK {
		goto a4
	}
	zz = m.Env.PyException_SetTraceback(m, ec, bK)
	a = m.M
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(cu)+88))
	*(*int32)(unsafe.Add(a, uint32(cu)+88)) = ec
	if ed == 0 {
		goto Q
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rE {
		goto Q
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rF
	if rF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
Q:
	if eb == 0 {
		goto R
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rG {
		goto R
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rH
	if rH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
R:
	if bK == 0 {
		goto S
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rI {
		goto S
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rJ
	if rJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	zA = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ee == ba {
		cw = e
		cx = zA
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ee)))
	zB = m.G5
	if 1073741823 < rK {
		cw = e
		cx = zB
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rL
	zC = m.G5
	if rL != 0 {
		cw = e
		cx = zC
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	zD = m.G5
	cw = e
	cx = zD
	cy = f
	cz = g
	cA = i
	cB = j
	goto o
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
dE:
	el = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gw + 1
dF:
	sa = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	gx = sa
	goto do
T:
	bH = 0
	e = bH
	f = bH
	g = bH
	h = gj
	i = gk
	j = bH
	k = bH
	l = bH
	goto a
f:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	gj = a8
	gk = aA
	goto T
U:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	if by == a7 {
		goto V
	}
	qv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qv {
		goto V
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qw
	if qw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	if bA == 0 {
		goto W
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qx {
		goto W
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qy
	if qy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
W:
	if bz == 0 {
		goto X
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qz {
		goto X
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qA
	if qA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if bC == 0 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qB {
		goto Y
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qC
	if qC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	if bD == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qD {
		goto Z
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qE
	if qE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	qF = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	am = *(*int32)(unsafe.Add(a, uint32(qF)))
	zp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(qF))) = zp
	if am == 0 {
		goto dG
	}
	zq = m.G5
	if am != zq {
		goto dH
	}
dG:
	qG = 0
	if am == qG {
		goto aa
	}
	qH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qH {
		goto aa
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qI
	if qI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	qL = 0
	bE = qL
	bF = qL
	gi = qG
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn4888(m, cs, b+44, b+40, b+36)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qM {
		goto a5
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qN
	if qN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a5:
	qO = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gi
	if d0 == 0 {
		goto ab
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qP {
		goto ab
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qQ
	if qQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ab:
	if bE == 0 {
		goto ac
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qR {
		goto ac
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qS
	if qS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ac:
	if bF == 0 {
		goto ad
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qT {
		goto ad
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qU
	if qU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d2 == 0 {
		goto a6
	}
	zr = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if zr == bG {
		goto a6
	}
	zs = m.Env.PyException_SetTraceback(m, d2, bG)
	a = m.M
a6:
	d3 = *(*int32)(unsafe.Add(a, uint32(cs)+88))
	*(*int32)(unsafe.Add(a, uint32(cs)+88)) = d2
	if d3 == 0 {
		goto ae
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < qV {
		goto ae
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = qW
	if qW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ae:
	if d1 == 0 {
		goto af
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto af
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
af:
	if bG == 0 {
		aA = bB
		goto f
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qZ {
		aA = bB
		goto f
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = q0
	if q0 != 0 {
		aA = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aA = bB
	goto f
a7:
	qu = 0
	by = qu
	bz = qq
	bA = qr
	bB = qs
	bC = qt
	bD = qu
	goto U
i:
	qq = cp
	qr = 0
	qs = cq
	qt = cr
	goto a7
a8:
	zn = m.G5
	qm = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < qm {
		goto dJ
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = qm + 1
dJ:
	qn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qn {
		goto a9
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = qo
	if qo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a9:
	ge = m.G5
	qp = *(*int32)(unsafe.Add(a, uint32(ge)))
	if qp <= 1073741823 {
		goto dK
	}
	bL = ga
	bM = ge
	bN = gb
	bO = gc
	gp = ge
	bP = gd
	goto a0
a1:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[5])))
	sl = m.Env.PyObject_GetOptionalAttr(m, d, sk, b+48)
	a = m.M
	if sl != 0 {
		goto dL
	}
	sm = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < gE {
		goto dM
	}
	sn = m.G5
	*(*int32)(unsafe.Add(a, uint32(sn))) = gE + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
dN:
	u7 = m.G5
	if d != u7 {
		goto dO
	}
	u8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[6])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if ka == 0 {
		goto dP
	}
	va = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, j9)
	a = m.M
	y = va
dQ:
	kb = m.G5
	kc = 352
	if y != 0 {
		goto dR
	}
	e5 = 0
	e = bb
	f = l2
	g = kb
	h = e5
	i = kc
	j = kb
	k = e5
	l = e5
	goto a
dp:
	if 1073741823 < cC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gB = m.Env.PyObject_VectorcallMethod(m, sh, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		en = gB
		goto dT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dU:
	si = *(*int32)(unsafe.Add(a, uint32(b)+92))
	en = si
dT:
	if en != 0 {
		d = en
		goto a1
	}
	bm = 300
	goto dt
b:
	e = 0
	f = l2
	g = d
	h = n
	i = o
	j = p
	k = q
	l = r
	goto a
ba:
	fm = 0
	n = fm
	o = mr
	p = ms
	q = fm
	r = fm
	goto b
d:
	mq = 0
	n = H
	o = I
	p = J
	q = mq
	r = mq
	goto b
q:
	mp = 0
	e = dn
	f = l2
	g = d
	h = do
	i = dp
	j = dq
	k = mp
	l = mp
	goto a
r:
	mo = 0
	e = dj
	f = l2
	g = d
	h = mo
	i = dk
	j = dl
	k = dm
	l = mo
	goto a
s:
	mn = 0
	e = df
	f = l2
	g = d
	h = mn
	i = dg
	j = dh
	k = mn
	l = di
	goto a
ag:
	e = bb
	f = l2
	g = dd
	h = 0
	i = kc
	j = dd
	k = de
	l = de
	goto a
bb:
	dn = bb
	do = 0
	dp = 353
	dq = mm
	goto q
j:
	dn = cc
	do = 0
	dp = cd
	dq = ce
	goto q
t:
	da = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if da == 0 {
		goto ah
	}
	me = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < me {
		goto ah
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mf
	if mf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ah:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mg
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if db == mg {
		goto ai
	}
	mh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mh {
		goto ai
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mi
	if mi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ai:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dc == mj {
		goto aj
	}
	mk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mk {
		goto aj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ml
	if ml != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = c8
	gb = l2
	gc = d
	gd = c9
	goto a8
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c8 = A
	c9 = B
	goto t
g:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto c
dL:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c == 0 {
		cD = 0
		e = bb
		f = l2
		g = d
		h = cD
		i = 318
		j = cD
		k = cD
		l = cD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	so = m.G5
	if c == so {
		goto dN
	}
	gF = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[2])))
	eo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[8])))
	sq = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sp, eo, sq)
	a = m.M
	if bQ == 0 {
		goto dV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	aC = bQ
dX:
	su = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[9])))
	sv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if gJ == 0 {
		goto dY
	}
	sw = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, aC, gI)
	a = m.M
	T = sw
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	er = 321
	if T == 0 {
		mr = er
		ms = c
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sz = m.G43
	if sy == sz {
		goto d0
	}
	ao = 0
	cF = ei
	aD = T
	cG = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gQ = 0
	sA = Fn4697(m, aD, cF, cG, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sA
	if ao == gQ {
		goto al
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gR {
		goto al
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gS
	if gS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	gT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	sB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if sB == cH {
		H = cH
		I = er
		J = c
		goto d
	}
	sC = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[6])))
	sD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if gW == 0 {
		goto d1
	}
	sE = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l1, gV)
	a = m.M
	aE = sE
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		H = cH
		I = er
		J = c
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gX {
		goto be
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gY
	if gY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if cI == aE {
		goto d3
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	sG = m.G1
	eu = 323
	cJ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cJ == bd {
		H = bd
		I = eu
		J = c
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[10])))
	sI = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	sJ = m.G17
	if sI == sJ {
		ap = cJ
		goto d4
	}
	g1 = Fn4887(m, cJ, sH)
	a = m.M
	if g1 == 0 {
		H = bd
		I = eu
		J = c
		goto d
	}
	ap = g1
d4:
	sK = m.G1
	bS = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bS != 0 {
		goto d5
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = g2
d6:
	jM = g3
	jN = 324
d7:
	n = jM
	o = jN
	p = c
	q = 0
	r = ap
	goto b
dV:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto bg
	}
	sr = m.G11
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, gH, ss)
	a = m.M
	if st != 0 {
		goto d8
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	n = cE
	o = 321
	p = c
	q = cE
	r = cE
	goto b
bg:
	ep = Fn4712(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	if ep != 0 {
		aC = ep
		goto dX
	}
	eq = 0
	n = eq
	o = 321
	p = c
	q = eq
	r = eq
	goto b
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dY:
	sx = m.Env.PyObject_GetAttr(m, aC, gI)
	a = m.M
	T = sx
	goto dZ
d0:
	bc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gM {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gM + 1
d9:
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	es = 2
	et = b + 48
	gO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gO {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gP
	if gP != 0 {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ao = bR
	cF = et
	aD = bc
	cG = es
	goto ak
d1:
	sF = m.Env.PyObject_GetAttr(m, l1, gV)
	a = m.M
	aE = sF
	goto d2
eb:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jO
	uS = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[6])))
	uT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if jQ == jO {
		goto ec
	}
	uU = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l1, jP)
	a = m.M
	O = uU
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	b3 = 0
	e3 = 325
	if O == b3 {
		dn = W
		do = b3
		dp = e3
		dq = c
		goto q
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jR {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jR + 1
ee:
	uW = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[11])))
	uX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if jT == 0 {
		goto ef
	}
	uY = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l1, jS)
	a = m.M
	aO = uY
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	if aO == 0 {
		goto bh
	}
	u0 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[12])))
	u1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(u1)+72))
	if jV == 0 {
		goto eh
	}
	u2 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, l1, jU)
	a = m.M
	aP = u2
ei:
	if aP == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	u4 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[13])))
	if aQ == 0 {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = O
		l = aP
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jW {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jW + 1
ej:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[14])))
	b4 = m.Env.PyObject_VectorcallMethod(m, u6, b, int32(-2147483645), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	jX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jZ {
		goto bj
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j0
	if j0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j1 {
		goto bk
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j2
	if j2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto bl
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j5 {
		goto bm
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = j6
	if j6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bm:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if b4 == cX {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = cX
		l = cX
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j7 {
		A = W
		B = c
		goto c
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = j8
	if j8 == 0 {
		bj = W
		bk = c
		bl = b4
		goto g
	}
	A = W
	B = c
	goto c
bn:
	e0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	uN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	jA = 25
	jB = 31
	jC = 2
	jD = 7
	b2 = Fn4914(m, b+48, 5, uN+uO+46, jz<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jz)>>(uint(jC)%32))&jD|(jy<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jy)>>(uint(jC)%32))&jD))
	a = m.M
	if b2 == 0 {
		jM = bd
		jN = eu
		goto d7
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jE {
		goto bo
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jF
	if jF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bo:
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jG {
		goto bp
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jH
	if jH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bp:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	uP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = uP
	uQ = m.G6
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	W = Fn4697(m, uR, b+4, -2147483647, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cW == e1 {
		goto am
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jI {
		goto am
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jJ
	if jJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bq:
	if W != 0 {
		goto eb
	}
	e2 = 0
	n = e2
	o = 322
	p = c
	q = e2
	r = e2
	goto b
d3:
	sO = m.G31
	if c == sO {
		goto ek
	}
	sP = m.G30
	if c != sP {
		goto el
	}
ek:
	sQ = m.G31
	g7 = base.B2i32(c == sQ)
em:
	if g7 == 0 {
		goto en
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if d != l1 {
		goto eo
	}
	sR = m.G1
	ew = 330
	cL = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cL == 0 {
		eB = ew
		eC = cK
		goto an
	}
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[10])))
	sT = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	sU = m.G17
	if sT == sU {
		be = cL
		goto ep
	}
	g8 = Fn4887(m, cL, sS)
	a = m.M
	if g8 == 0 {
		eB = ew
		eC = cK
		goto an
	}
	be = g8
ep:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[18])))
	bT = m.Env.PyUnicode_Concat(m, sW, be)
	a = m.M
	if bT != 0 {
		goto eq
	}
	n = be
	o = ew
	p = c
	q = cK
	r = 0
	goto b
d5:
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[10])))
	sM = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	sN = m.G17
	if sM == sN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
		aN = bS
		goto bn
	}
	ev = Fn4887(m, bS, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ev
	if ev != 0 {
		aN = ev
		goto bn
	}
	g3 = bd
	goto d6
el:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if g4 <= g5 {
		g7 = g5
		goto em
	}
	g6 = 0
	n = g4
	o = 327
	p = c
	q = g6
	r = g6
	goto b
br:
	eZ = 0
	n = eZ
	o = 334
	p = c
	q = eZ
	r = eZ
	goto b
en:
	ug = m.G1
	bY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if bY != 0 {
		goto er
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iW
	eY = iW
bs:
	jx = 0
	n = eY
	o = 346
	p = c
	q = jx
	r = jx
	goto b
es:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		goto bt
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	to = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tp = m.G43
	if to == tp {
		goto et
	}
	aH = U
	cO = -2147483646
	cP = ei
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	tq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tq
	hP = 0
	bW = Fn4697(m, aH, cP, cO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ == hP {
		goto ap
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hQ {
		goto ap
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hR
	if hR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hS {
		goto bu
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hT
	if hT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	if bW == eG {
		H = eG
		I = hH
		J = c
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bv:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	tr = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[5])))
	ts = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ts)+76))
	if hY == hW {
		goto eu
	}
	tt = m.G30
	tu = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, d, hX, tt)
	a = m.M
	hZ = tu
ev:
	bX = 0
	if bX <= hZ {
		goto ew
	}
	h0 = 0
	n = bX
	o = 335
	p = c
	q = h0
	r = h0
	goto b
an:
	hI = 0
	n = hI
	o = eB
	p = c
	q = eC
	r = hI
	goto b
eo:
	hB = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[8])))
	tg = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, tf, eA, tg)
	a = m.M
	if bV == 0 {
		goto ex
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hC {
		ae = bV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hC + 1
	ae = bV
bw:
	tk = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[19])))
	tl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(tl)+72))
	if hG == 0 {
		goto ey
	}
	tm = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, ae, hF)
	a = m.M
	U = tm
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	hH = 334
	if U != 0 {
		goto es
	}
	eB = hH
	eC = ae
	goto an
eq:
	g9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g9 {
		goto bx
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ha
	if ha != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	sX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sX
	sY = m.G6
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	hb = 0
	L = Fn4697(m, sZ, b+52, -2147483647, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cM == hb {
		goto aq
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hc {
		goto aq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hd
	if hd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < he {
		goto by
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hf
	if hf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
by:
	if L == 0 {
		ex = 0
		n = ex
		o = 329
		p = c
		q = ex
		r = ex
		goto b
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hg
	s0 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[6])))
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if hi == hg {
		goto eA
	}
	s2 = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, l1, hh)
	a = m.M
	F = s2
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	bf = 0
	ey = 331
	if F == bf {
		dj = L
		dk = ey
		dl = c
		dm = bf
		goto r
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hj + 1
eC:
	s4 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[11])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if hl == 0 {
		goto eD
	}
	s6 = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l1, hk)
	a = m.M
	aq = s6
eE:
	if aq != 0 {
		goto eF
	}
	e = L
	f = l2
	g = d
	h = 0
	i = 332
	j = c
	k = bf
	l = F
	goto a
eA:
	s3 = m.Env.PyObject_GetAttr(m, l1, hh)
	a = m.M
	F = s3
	goto eB
eD:
	s7 = m.Env.PyObject_GetAttr(m, l1, hk)
	a = m.M
	aq = s7
	goto eE
eF:
	s8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[12])))
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hn == 0 {
		goto eG
	}
	ta = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l1, hm)
	a = m.M
	aF = ta
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF != 0 {
		goto eI
	}
	e = L
	f = l2
	g = d
	h = aq
	i = 332
	j = c
	k = bf
	l = F
	goto a
eG:
	tb = m.Env.PyObject_GetAttr(m, l1, hm)
	a = m.M
	aF = tb
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	tc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[13])))
	if aG == 0 {
		e = L
		f = l2
		g = d
		h = aq
		i = ey
		j = c
		k = bf
		l = F
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ho {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ho + 1
eJ:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[14])))
	bU = m.Env.PyObject_VectorcallMethod(m, te, b+48, int32(-2147483645), aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto bz
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	hr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hr {
		goto bA
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hs
	if hs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bA:
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto bB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hv {
		goto bC
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hw
	if hw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bC:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hx {
		goto bD
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hy
	if hy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bD:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if bU == cN {
		e = L
		f = l2
		g = d
		h = cN
		i = ey
		j = c
		k = bf
		l = cN
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hz {
		A = L
		B = c
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hA
	if hA == 0 {
		bj = L
		bk = c
		bl = bU
		goto g
	}
	A = L
	B = c
	goto c
ex:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto eK
	}
	th = m.G11
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_GivenExceptionMatches(m, hD, ti)
	a = m.M
	if tj == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	hE = Fn4712(m, eA)
	a = m.M
	if hE == 0 {
		goto br
	}
	ae = hE
	goto bw
ey:
	tn = m.Env.PyObject_GetAttr(m, ae, hF)
	a = m.M
	U = tn
	goto ez
et:
	eD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	bg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hL {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hL + 1
eL:
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hM {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hM + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	eE = 3
	eF = b + 48
	hN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hN {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hO
	if hO != 0 {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aH = bg
	cO = eE
	cP = eF
	goto ao
eu:
	tv = m.G30
	tw = m.Env.PyObject_SetAttr(m, d, hX, tv)
	a = m.M
	hZ = tw
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
eN:
	tx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[20])))
	ty = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if h3 == 0 {
		goto eO
	}
	tz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, l1, h2)
	a = m.M
	eH = tz
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eH
	h4 = 337
	if eH == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	tB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[12])))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if h6 == 0 {
		goto eQ
	}
	tD = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, l1, h5)
	a = m.M
	aI = tD
eR:
	if aI == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tF
	tG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[13])))
	if aJ == 0 {
		ig = aI
		goto eS
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
eT:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[21])))
	h8 = m.Env.PyObject_VectorcallMethod(m, tI, b+48, int32(-2147483646), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	Fn4672(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h9 {
		goto bE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ia
	if ia != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ib {
		goto bF
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ic
	if ic != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bF:
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto bG
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	if h8 != 0 {
		goto eU
	}
	ig = 0
eS:
	n = bX
	o = 336
	p = c
	q = ig
	r = 0
	goto b
eO:
	tA = m.Env.PyObject_GetAttr(m, l1, h2)
	a = m.M
	eH = tA
	goto eP
eQ:
	tE = m.Env.PyObject_GetAttr(m, l1, h5)
	a = m.M
	aI = tE
	goto eR
eU:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ih {
		goto bH
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ii
	if ii != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bH:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	tJ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[22])))
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tK)+76))
	if il == ij {
		goto eV
	}
	tL = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, l1, ik, d)
	a = m.M
	im = tL
eW:
	eK = 0
	if eK <= im {
		goto eX
	}
	in = 0
	n = eK
	o = 338
	p = c
	q = in
	r = in
	goto b
eV:
	tM = m.Env.PyObject_SetAttr(m, l1, ik, d)
	a = m.M
	im = tM
	goto eW
eX:
	tN = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[23])))
	tO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(tO)+72))
	if ip == 0 {
		goto eY
	}
	tP = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l1, io)
	a = m.M
	N = tP
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	iq = 339
	if N == 0 {
		H = eK
		I = iq
		J = c
		goto d
	}
	tR = m.G31
	if N == tR {
		goto bI
	}
	tS = m.G30
	if N == tS {
		goto bI
	}
	tT = m.G5
	if N != tT {
		goto e0
	}
bI:
	tU = m.G31
	it = base.B2i32(N == tU)
e1:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto bJ
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bJ:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eL
	if it == eL {
		c8 = eL
		c9 = c
		goto t
	}
	tV = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[22])))
	tW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if ix == 0 {
		goto e2
	}
	tX = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l1, iw)
	a = m.M
	z = tX
e3:
	iy = 0
	cR = 340
	if z != 0 {
		goto e4
	}
	iz = 0
	n = iz
	o = cR
	p = c
	q = iz
	r = iy
	goto b
eY:
	tQ = m.Env.PyObject_GetAttr(m, l1, io)
	a = m.M
	N = tQ
	goto eZ
e0:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if is < ir {
		H = ir
		I = iq
		J = c
		goto d
	}
	it = is
	goto e1
e2:
	tY = m.Env.PyObject_GetAttr(m, l1, iw)
	a = m.M
	z = tY
	goto e3
e4:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iA + 1
e5:
	tZ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[24])))
	t0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if iC == 0 {
		goto e6
	}
	t1 = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, l1, iB)
	a = m.M
	cS = t1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	if cS != 0 {
		goto e8
	}
	cT = z
	eN = 341
bK:
	n = cT
	o = eN
	p = c
	q = cT
	r = iy
	goto b
e6:
	t2 = m.Env.PyObject_GetAttr(m, l1, iB)
	a = m.M
	cS = t2
	goto e7
e9:
	t6 = m.G31
	if V == t6 {
		goto bL
	}
	t7 = m.G30
	if V == t7 {
		goto bL
	}
	t8 = m.G5
	if V != t8 {
		goto fa
	}
bL:
	t9 = m.G31
	iO = base.B2i32(V == t9)
fb:
	iP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iP {
		goto bM
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ
	if iQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bM:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if iO == eO {
		c8 = eO
		c9 = c
		goto t
	}
	ua = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[23])))
	ub = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(ub)+76))
	if iS == 0 {
		goto fc
	}
	uc = m.G30
	ud = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, l1, iR, uc)
	a = m.M
	iT = ud
fd:
	iU = 0
	if iT < iU {
		goto fe
	}
	c8 = 0
	c9 = c
	goto t
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	t3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if ar == 0 {
		cT = z
		eN = cR
		goto bK
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iD {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iD + 1
ff:
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[26])))
	V = m.Env.PyObject_VectorcallMethod(m, t5, b+48, int32(-2147483647), ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	iE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iE {
		goto bN
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iF
	if iF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bN:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iG = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iG {
		goto bO
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = iH
	if iH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iI {
		goto bP
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iJ
	if iJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iK {
		goto bQ
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iL
	if iL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bQ:
	if V != 0 {
		goto e9
	}
	cT = 0
	eN = cR
	goto bK
fa:
	iM = 0
	iN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if iN < iM {
		H = iM
		I = cR
		J = c
		goto d
	}
	iO = iN
	goto fb
fc:
	ue = m.G30
	uf = m.Env.PyObject_SetAttr(m, l1, iR, ue)
	a = m.M
	iT = uf
	goto fd
fe:
	iV = 0
	n = iU
	o = 342
	p = c
	q = iV
	r = iV
	goto b
er:
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[10])))
	ui = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	uj = m.G17
	if ui != uj {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	aK = bY
fh:
	uk = m.G1
	bZ = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bZ != 0 {
		goto fi
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	eY = iX
	goto bs
bR:
	eY = 0
	goto bs
fg:
	eP = Fn4887(m, bY, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	if eP == 0 {
		goto bR
	}
	aK = eP
	goto fh
fi:
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[10])))
	um = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	un = m.G17
	if um != un {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	cU = bZ
fk:
	iY = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	iZ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	uq = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	i1 = 25
	i2 = 31
	i3 = 2
	i4 = 7
	b0 = Fn4914(m, b+48, 4, uq+ur+51, i0<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(i0)>>(uint(i3)%32))&i4|(iZ<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(iZ)>>(uint(i3)%32))&i4))
	a = m.M
	if b0 != 0 {
		goto fl
	}
	eR = 0
	n = eR
	o = 345
	p = c
	q = eR
	r = eR
	goto b
fj:
	eQ = Fn4887(m, bZ, ul)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eQ
	if eQ == 0 {
		goto bR
	}
	cU = eQ
	goto fk
fl:
	i5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i5 {
		goto bS
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i6
	if i6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bT:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	us = m.G6
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	af = Fn4697(m, ut, b+4, -2147483647, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	i9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	if af == 0 {
		eU = 0
		n = eU
		o = 344
		p = c
		q = eU
		r = eU
		goto b
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	uu = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[6])))
	uv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if jd == jb {
		goto fm
	}
	uw = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, l1, jc)
	a = m.M
	x = uw
fn:
	cV = 0
	je = 347
	if x == cV {
		df = af
		dg = je
		dh = c
		di = cV
		goto s
	}
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
fo:
	uy = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[11])))
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jh == 0 {
		goto fp
	}
	uA = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	eV = uA
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	if eV == 0 {
		goto bV
	}
	uC = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[12])))
	uD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(uD)+72))
	if jj == 0 {
		goto fr
	}
	uE = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, l1, ji)
	a = m.M
	aL = uE
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if aL == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	uG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uG
	uH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[13])))
	if aM == 0 {
		eX = x
		goto ft
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jk {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk + 1
fu:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[14])))
	b1 = m.Env.PyObject_VectorcallMethod(m, uJ, b, int32(-2147483645), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bW:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jn = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < jn {
		goto bX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = jo
	if jo != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto bY
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bZ:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto b0
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b0:
	if b1 != 0 {
		goto fv
	}
	eX = 0
ft:
	e = af
	f = l2
	g = d
	h = eX
	i = je
	j = c
	k = eX
	l = cV
	goto a
fm:
	ux = m.Env.PyObject_GetAttr(m, l1, jc)
	a = m.M
	x = ux
	goto fn
fp:
	uB = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	eV = uB
	goto fq
bV:
	e = af
	f = l2
	g = d
	h = x
	i = 348
	j = c
	k = x
	l = cV
	goto a
fr:
	uF = m.Env.PyObject_GetAttr(m, l1, ji)
	a = m.M
	aL = uF
	goto fs
fv:
	jv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jv {
		A = af
		B = c
		goto c
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jw
	if jw == 0 {
		bj = af
		bk = c
		bl = b1
		goto g
	}
	A = af
	B = c
	goto c
ec:
	uV = m.Env.PyObject_GetAttr(m, l1, jP)
	a = m.M
	O = uV
	goto ed
ef:
	uZ = m.Env.PyObject_GetAttr(m, l1, jS)
	a = m.M
	aO = uZ
	goto eg
bh:
	e = W
	f = l2
	g = d
	h = b3
	i = 326
	j = c
	k = O
	l = 0
	goto a
eh:
	u3 = m.Env.PyObject_GetAttr(m, l1, jU)
	a = m.M
	aP = u3
	goto ei
dO:
	kx = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[29])))
	vs = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, vr, e8, vs)
	a = m.M
	if b6 == 0 {
		goto fw
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ky {
		ag = b6
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ky + 1
	ag = b6
b1:
	vy = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[30])))
	vz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(vz)+72))
	if kC == 0 {
		goto fx
	}
	vA = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, ag, kB)
	a = m.M
	e9 = vA
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	vC = m.G5
	fa = 353
	if e9 == 0 {
		dn = bb
		do = ag
		dp = fa
		dq = vC
		goto q
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vD = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	vE = m.G43
	if vD != vE {
		as = 0
		cZ = -2147483647
		c0 = ei
		goto ar
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kF {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kF + 1
fz:
	kG = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kG {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = kG + 1
fA:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fe = 2
	ff = b + 48
	kH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kH {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kI
	if kI != 0 {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	as = b7
	cZ = fe
	c0 = ff
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	vF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kJ = 0
	X = Fn4697(m, vF, c0, cZ, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if as == kJ {
		goto as
	}
	kK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kK {
		goto as
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kL
	if kL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b3:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	vG = m.G5
	if X == fh {
		H = fh
		I = fa
		J = vG
		goto d
	}
	vH = m.G31
	if X == vH {
		goto b4
	}
	vI = m.G30
	if X == vI {
		goto b4
	}
	vJ = m.G5
	if X != vJ {
		goto fB
	}
b4:
	vK = m.G31
	kQ = base.B2i32(X == vK)
fC:
	kR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kR {
		goto b5
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kS
	if kS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b5:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if kQ == P {
		goto fD
	}
	vM = m.G1
	c1 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[10])))
	vO = m.G5
	c2 = 357
	if c1 == 0 {
		cc = P
		cd = c2
		ce = vO
		goto j
	}
	vP = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	vQ = m.G17
	if vP == vQ {
		Y = c1
		goto fE
	}
	vR = m.G5
	kT = Fn4887(m, c1, vN)
	a = m.M
	if kT == 0 {
		cc = P
		cd = c2
		ce = vR
		goto j
	}
	Y = kT
fE:
	vS = m.G1
	c3 = m.Env.PyObject_Repr(m, d)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[10])))
	vU = m.G5
	if c3 == 0 {
		df = P
		dg = c2
		dh = vU
		di = Y
		goto s
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vW = m.G17
	if vV == vW {
		at = c3
		goto fF
	}
	vX = m.G5
	kU = Fn4887(m, c3, vT)
	a = m.M
	if kU == 0 {
		df = P
		dg = c2
		dh = vX
		di = Y
		goto s
	}
	at = kU
fF:
	kV = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	kW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	v0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kY = 25
	kZ = 31
	k0 = 2
	k1 = 7
	bh = Fn4914(m, b+48, 4, v0+v1+65, kX<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kX)>>(uint(k0)%32))&k1|(kW<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kW)>>(uint(k0)%32))&k1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	v2 = m.G5
	if bh != 0 {
		goto fG
	}
	e = P
	f = l2
	g = d
	h = at
	i = 356
	j = v2
	k = 0
	l = Y
	goto a
dP:
	vb = m.Env.PyObject_GetAttr(m, l1, j9)
	a = m.M
	y = vb
	goto dQ
dR:
	kd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kd {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kd + 1
fH:
	vc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[11])))
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if kf == 0 {
		goto fI
	}
	ve = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l1, ke)
	a = m.M
	aR = ve
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	vg = m.G5
	if aR == 0 {
		dd = vg
		de = y
		goto ag
	}
	vh = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[12])))
	vi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if kh == 0 {
		goto fK
	}
	vj = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, l1, kg)
	a = m.M
	cY = vj
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	vl = m.G5
	if cY == 0 {
		dd = vl
		de = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	vm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[13])))
	if aS == 0 {
		kt = y
		goto fM
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ki {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ki + 1
fN:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[14])))
	b5 = m.Env.PyObject_VectorcallMethod(m, vo, b+48, int32(-2147483646), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	kj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kj {
		goto b6
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kk
	if kk != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b6:
	kl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kl {
		goto b7
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = km
	if km != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kn {
		goto b8
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ko
	if ko != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kp {
		goto b9
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kq
	if kq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b9:
	kr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kr {
		goto ca
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ks
	if ks != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ca:
	if b5 != 0 {
		goto fO
	}
	kt = 0
fM:
	vp = m.G5
	dd = vp
	de = kt
	goto ag
fI:
	vf = m.Env.PyObject_GetAttr(m, l1, ke)
	a = m.M
	aR = vf
	goto fJ
fK:
	vk = m.Env.PyObject_GetAttr(m, l1, kg)
	a = m.M
	cY = vk
	goto fL
fO:
	ku = *(*int32)(unsafe.Add(a, uint32(b5)))
	vq = m.G5
	if 1073741823 < ku {
		A = 0
		B = vq
		goto c
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kv
	e7 = 0
	kw = m.G5
	if kv == e7 {
		bj = e7
		bk = kw
		bl = b5
		goto g
	}
	A = e7
	B = kw
	goto c
fw:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz == 0 {
		goto fP
	}
	vt = m.G11
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.G5
	vw = m.Env.PyErr_GivenExceptionMatches(m, kz, vu)
	a = m.M
	if vw == 0 {
		mm = vv
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	vx = m.G5
	kA = Fn4712(m, e8)
	a = m.M
	if kA == 0 {
		mm = vx
		goto bb
	}
	ag = kA
	goto b1
fx:
	vB = m.Env.PyObject_GetAttr(m, ag, kB)
	a = m.M
	e9 = vB
	goto fy
fB:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	vL = m.G5
	if kP < kO {
		H = kO
		I = fa
		J = vL
		goto d
	}
	kQ = kP
	goto fC
fD:
	wr = m.G1
	c5 = m.Env.PyObject_Repr(m, d)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[10])))
	wt = m.G5
	c6 = 362
	if c5 == 0 {
		cc = P
		cd = c6
		ce = wt
		goto j
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	wv = m.G17
	if wu == wv {
		bi = c5
		goto fQ
	}
	ww = m.G5
	lC = Fn4887(m, c5, ws)
	a = m.M
	if lC == 0 {
		cc = P
		cd = c6
		ce = ww
		goto j
	}
	bi = lC
fQ:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[32])))
	wz = m.G5
	ca = m.Env.PyUnicode_Concat(m, wy, bi)
	a = m.M
	if ca == 0 {
		dj = P
		dk = c6
		dl = wz
		dm = bi
		goto r
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lD {
		goto cb
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lE
	if lE != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	wA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wA
	wB = m.G6
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	lF = 0
	ab = Fn4697(m, wC, b+52, -2147483647, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c7 == lF {
		goto at
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lG {
		goto at
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lH
	if lH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lI {
		goto cc
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lJ
	if lJ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cc:
	wD = m.G5
	if ab == 0 {
		mr = c6
		ms = wD
		goto ba
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lK
	wE = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[6])))
	wF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wF)+72))
	if lM == lK {
		goto fR
	}
	wG = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, l1, lL)
	a = m.M
	G = wG
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	wI = m.G5
	lN = 363
	if G == 0 {
		cc = ab
		cd = lN
		ce = wI
		goto j
	}
	lO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lO {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = lO + 1
fT:
	wJ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[11])))
	wK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if lQ == 0 {
		goto fU
	}
	wL = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l1, lP)
	a = m.M
	av = wL
fV:
	wN = m.G5
	if av != 0 {
		goto fW
	}
	df = ab
	dg = 364
	dh = wN
	di = G
	goto s
fG:
	k2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k2 {
		goto cd
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k3
	if k3 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cd:
	k4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < k4 {
		goto ce
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = k5
	if k5 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = v3
	v4 = m.G6
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	k6 = 0
	Z = Fn4697(m, v5, b+4, -2147483647, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 == k6 {
		goto au
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k7 {
		goto au
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k8
	if k8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < k9 {
		goto cf
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = la
	if la != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cf:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lb
	v6 = m.G5
	if Z == 0 {
		lc = 0
		n = lb
		o = 355
		p = v6
		q = lc
		r = lc
		goto b
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ld
	v7 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[6])))
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(v8)+72))
	if lf == ld {
		goto fX
	}
	v9 = m.T0[lf].(func(*base.Module, int32, int32) int32)(m, l1, le)
	a = m.M
	aa = v9
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	wb = m.G5
	b8 = 0
	lg = 358
	if aa == b8 {
		dj = Z
		dk = lg
		dl = wb
		dm = b8
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	lh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lh {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lh + 1
fZ:
	wc = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[11])))
	wd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if lj == 0 {
		goto f0
	}
	we = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, l1, li)
	a = m.M
	au = we
f1:
	wg = m.G5
	if au != 0 {
		goto f2
	}
	dj = Z
	dk = 359
	dl = wg
	dm = b8
	goto r
fX:
	wa = m.Env.PyObject_GetAttr(m, l1, le)
	a = m.M
	aa = wa
	goto fY
f0:
	wf = m.Env.PyObject_GetAttr(m, l1, li)
	a = m.M
	au = wf
	goto f1
f2:
	wh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[12])))
	wi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wi)+72))
	if ll == 0 {
		goto f3
	}
	wj = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l1, lk)
	a = m.M
	aT = wj
f4:
	wl = m.G5
	if aT != 0 {
		goto f5
	}
	e = Z
	f = l2
	g = d
	h = au
	i = 359
	j = wl
	k = b8
	l = 0
	goto a
f3:
	wk = m.Env.PyObject_GetAttr(m, l1, lk)
	a = m.M
	aT = wk
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	wm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[13])))
	if aU == 0 {
		lx = au
		ly = aT
		goto f6
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lm {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = lm + 1
f7:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[14])))
	b9 = m.Env.PyObject_VectorcallMethod(m, wo, b, int32(-2147483645), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ln = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ln {
		goto cg
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lo
	if lo != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lp {
		goto ch
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lq
	if lq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ch:
	lr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lr {
		goto ci
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ls
	if ls != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ci:
	lt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lt {
		goto cj
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lu
	if lu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lv = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lv {
		goto ck
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lw
	if lw != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ck:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fj
	if b9 != 0 {
		goto f8
	}
	lx = fj
	ly = fj
f6:
	wp = m.G5
	e = Z
	f = l2
	g = d
	h = lx
	i = lg
	j = wp
	k = b8
	l = ly
	goto a
f8:
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	wq = m.G5
	if 1073741823 < lz {
		A = Z
		B = wq
		goto c
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lA
	lB = m.G5
	if lA == 0 {
		bj = Z
		bk = lB
		bl = b9
		goto g
	}
	A = Z
	B = lB
	goto c
fR:
	wH = m.Env.PyObject_GetAttr(m, l1, lL)
	a = m.M
	G = wH
	goto fS
fU:
	wM = m.Env.PyObject_GetAttr(m, l1, lP)
	a = m.M
	av = wM
	goto fV
fW:
	wO = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[12])))
	wP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if lS == 0 {
		goto f9
	}
	wQ = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	aV = wQ
ga:
	wS = m.G5
	if aV != 0 {
		goto gb
	}
	e = ab
	f = l2
	g = d
	h = 0
	i = 364
	j = wS
	k = av
	l = G
	goto a
f9:
	wR = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	aV = wR
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	wT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw == 0 {
		l8 = aV
		l9 = av
		ma = G
		goto gc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lT {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = lT + 1
gd:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[14])))
	cb = m.Env.PyObject_VectorcallMethod(m, wV, b+48, int32(-2147483645), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	lU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cl:
	lW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cm:
	lY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lY {
		goto cn
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lZ
	if lZ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	l3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < l3 {
		goto co
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = l4
	if l4 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
co:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	fk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < l6 {
		goto cp
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = l7
	if l7 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cp:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fl
	if cb != 0 {
		goto ge
	}
	l8 = l5
	l9 = fl
	ma = fl
gc:
	wW = m.G5
	e = ab
	f = l2
	g = d
	h = l8
	i = lN
	j = wW
	k = l9
	l = ma
	goto a
ge:
	mb = *(*int32)(unsafe.Add(a, uint32(cb)))
	wX = m.G5
	if 1073741823 < mb {
		A = ab
		B = wX
		goto c
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mc
	md = m.G5
	if mc != 0 {
		A = ab
		B = md
		goto c
	}
	bj = ab
	bk = md
	bl = cb
	goto g
h:
	qd = *(*int32)(unsafe.Add(a, uint32(w)+92))
	dX = *(*int32)(unsafe.Add(a, uint32(qd)))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(qd))) = zm
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qe
	dY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dX == qe {
		goto av
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < qf {
		goto av
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = qg
	if qg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
av:
	if dZ == 0 {
		goto aw
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qh {
		goto aw
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qi
	if qi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aw:
	qj = 0
	if dY == qj {
		goto ax
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qk {
		goto ax
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ql
	if ql != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ax:
	f9 = 0
	ga = qj
	gb = f9
	gc = f9
	gd = f9
	goto a8
k:
	p3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < p3 {
		goto cq
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = p4
	if p4 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cq:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == 0 {
		goto ay
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < p5 {
		goto ay
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = p6
	if p6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ay:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p7
	dV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dV == p7 {
		goto az
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < p8 {
		goto az
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = p9
	if p9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
az:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qa
	dW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dW == qa {
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < qb {
		goto h
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = qc
	if qc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto h
cr:
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	goto k
gf:
	p0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < p0 {
		goto k
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = p1
	if p1 != 0 {
		goto k
	}
	p2 = dT
	goto cr
aA:
	pZ = 0
	cp = pZ
	cq = f8
	cr = pZ
	goto i
cs:
	pe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pe {
		goto ct
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pf
	if pf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ct:
	if pd == 0 {
		goto gg
	}
	yN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[23])))
	yO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(yO)+76))
	if ph == 0 {
		goto gh
	}
	yP = m.G30
	yQ = m.T0[ph].(func(*base.Module, int32, int32, int32) int32)(m, l1, pg, yP)
	a = m.M
	pi = yQ
gi:
	f3 = 0
	if f3 <= pi {
		goto gj
	}
	cp = 0
	cq = 304
	cr = f3
	goto i
du:
	aW = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(wY)))
	if aW == ax {
		goto aB
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(wZ)+84))
	if mv&67108864 == 0 {
		goto gk
	}
	w0 = Fn4717(m, aW, ax)
	a = m.M
	fq = w0
cu:
	if fq == 0 {
		goto aC
	}
aB:
	mA = m.G1
	Fn4709(m, mA+11435, bm, mA+1425)
	a = m.M
	Fn4888(m, w, b+72, b+92, b+76)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mB = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mB {
		ac = fr
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = mB + 1
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = w8
gl:
	mC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mC {
		goto cv
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = mD
	if mD != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cv:
	w9 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[23])))
	xa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(xa)+72))
	if mF == 0 {
		goto gm
	}
	xb = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, l1, mE)
	a = m.M
	Q = xb
gn:
	mG = 302
	if Q == 0 {
		f8 = mG
		goto aA
	}
	xd = m.G31
	if Q == xd {
		goto cw
	}
	xe = m.G30
	if Q == xe {
		goto cw
	}
	xf = m.G5
	if Q != xf {
		goto gp
	}
cw:
	xg = m.G31
	pd = base.B2i32(Q == xg)
	goto cs
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+88))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	if ds != 0 {
		goto gq
	}
	mJ = 0
	ad = mJ
	s = mJ
	goto p
gk:
	w1 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+84))
	if -1 < w2 {
		goto u
	}
	if -1 < mv {
		goto u
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if w3&1073741824 == 0 {
		goto u
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if w4&64 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if fn == 0 {
		goto gr
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if mw < 1 {
		goto aC
	}
	fo = fn + 16
	mx = mw
gs:
	w5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if w5 == ax {
		goto aB
	}
	my = mx + -1
	if my == 0 {
		goto aC
	}
	fo = fo + 4
	mx = my
	goto gs
u:
	w7 = m.Env.PyErr_GivenExceptionMatches(m, aW, ax)
	a = m.M
	fq = w7
	goto cu
gr:
	fp = aW
gt:
	if fp == 0 {
		goto gu
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if mz != ax {
		fp = mz
		goto gt
	}
	goto aB
gu:
	w6 = m.G14
	fq = base.B2i32(ax == w6)
	goto cu
gm:
	xc = m.Env.PyObject_GetAttr(m, l1, mE)
	a = m.M
	Q = xc
	goto gn
gp:
	mH = 0
	mI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if mH <= mI {
		pd = mI
		goto cs
	}
	qq = mH
	qr = Q
	qs = mG
	qt = 0
	goto a7
gq:
	bn = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	mK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mK {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = mK + 1
gv:
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		ad = 0
		s = bn
		goto p
	}
	mL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mL {
		ad = bo
		s = bn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = mL + 1
	ad = bo
	s = bn
	goto p
cx:
	pa = o8
	pb = o9
	pc = 0
	goto dz
cy:
	o8 = 0
	o9 = 308
	goto cx
dv:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto gw
	}
	xj = m.G11
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_GivenExceptionMatches(m, mO, xk)
	a = m.M
	if xl == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	mP = Fn4712(m, ft)
	a = m.M
	if mP == 0 {
		goto cy
	}
	ah = mP
	goto a2
dw:
	xp = m.Env.PyObject_GetAttr(m, ah, mQ)
	a = m.M
	u = xp
	goto dx
dy:
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto cz
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cz:
	if s == u {
		du = 1
		goto aD
	}
	xq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+84))
	if -1 < xr {
		goto aE
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if xs&64 == 0 {
		goto aE
	}
	xt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(xt)+84))
	if -1 < mU {
		goto cA
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if xu&64 == 0 {
		goto cA
	}
	mV = 1
	if s == u {
		cg = mV
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fu == 0 {
		goto gx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if 1 <= mW {
		goto gy
	}
	m0 = 0
gz:
	du = m0
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m8 {
		goto cB
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = m9
	if m9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cB:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dv == 0 {
		goto cC
	}
	xD = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if xD == ad {
		goto cC
	}
	xE = m.Env.PyException_SetTraceback(m, dv, ad)
	a = m.M
cC:
	dw = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dv
	if dw == 0 {
		goto aF
	}
	na = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < na {
		goto aF
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = nb
	if nb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aF:
	if s == 0 {
		goto aG
	}
	nc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nc {
		goto aG
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nd
	if nd != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if ad == 0 {
		goto aH
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ne {
		goto aH
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nf
	if nf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	if du == ci {
		goto gA
	}
	ng = m.G1
	Fn4709(m, ng+11435, bm, ng+1425)
	a = m.M
	Fn4888(m, w, b+72, b+92, b+76)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nh = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nh {
		ai = fF
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = nh + 1
	xF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = xF
gB:
	ni = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ni {
		goto cD
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nj
	if nj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cD:
	xG = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[33])))
	xH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(xH)+76))
	if nl == 0 {
		goto gC
	}
	xI = m.T0[nl].(func(*base.Module, int32, int32, int32) int32)(m, l1, nk, ai)
	a = m.M
	nm = xI
gD:
	if 0 <= nm {
		goto gE
	}
	dJ = 310
aI:
	cn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	al = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(oL))) = oM
	if al == oM {
		goto gF
	}
	yK = m.G5
	if al != yK {
		goto gG
	}
gF:
	oN = 0
	if al == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	oS = 0
	bu = oS
	bv = oS
	f2 = oN
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	Fn4888(m, cn, b+24, b+28, b+32)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oT {
		goto cE
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oU
	if oU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cE:
	oV = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = f2
	if dK == 0 {
		goto aK
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oW {
		goto aK
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oX
	if oX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aK:
	if bu == 0 {
		goto aL
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oY {
		goto aL
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oZ
	if oZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	if bv == 0 {
		goto aM
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o0 {
		goto aM
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = o1
	if o1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dM == 0 {
		goto cF
	}
	yL = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if yL == bw {
		goto cF
	}
	yM = m.Env.PyException_SetTraceback(m, dM, bw)
	a = m.M
cF:
	dN = *(*int32)(unsafe.Add(a, uint32(cn)+88))
	*(*int32)(unsafe.Add(a, uint32(cn)+88)) = dM
	if dN == 0 {
		goto aN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < o2 {
		goto aN
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = o3
	if o3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aN:
	if dL == 0 {
		goto aO
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < o4 {
		goto aO
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = o5
	if o5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aO:
	if bw == 0 {
		goto aP
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < o6 {
		goto aP
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = o7
	if o7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	gj = a2
	gk = dJ
	goto T
aE:
	xC = m.Env.PyErr_GivenExceptionMatches(m, s, u)
	a = m.M
	du = xC
	goto aD
cA:
	if mU&67108864 == 0 {
		goto aE
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fy {
		goto gI
	}
	fE = 0
cG:
	du = fE
	goto aD
l:
	m0 = cg
	goto gz
gx:
	fx = s
gJ:
	if fx == 0 {
		goto gK
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fx)+128))
	if mZ != u {
		fx = mZ
		goto gJ
	}
	cg = mV
	goto l
gy:
	fv = fu + 16
	fw = mW + -1
gL:
	mX = *(*int32)(unsafe.Add(a, uint32(fv)))
	mY = base.B2i32(mX == u)
	if mX == u {
		cg = mY
		goto l
	}
	if fw != 0 {
		fv = fv + 4
		fw = fw + -1
		goto gL
	}
	cg = mY
	goto l
gK:
	xv = m.G14
	cg = base.B2i32(u == xv)
	goto l
gI:
	fz = u + 16
	m1 = fy
gM:
	xw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if s == xw {
		goto gN
	}
	m2 = m1 + -1
	if m2 != 0 {
		fz = fz + 4
		m1 = m2
		goto gM
	}
	fA = 0
gO:
	bp = *(*int32)(unsafe.Add(a, uint32(u+16+fA<<2)))
	xx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+84))
	if -1 < xy {
		goto m
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if xz&64 == 0 {
		goto m
	}
	dt = 1
	if s == bp {
		ch = dt
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fB == 0 {
		goto gP
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if m3 < 1 {
		goto m
	}
	fC = fB + 16
	m4 = m3
gQ:
	xA = *(*int32)(unsafe.Add(a, uint32(fC)))
	if xA == bp {
		ch = dt
		goto n
	}
	m5 = m4 + -1
	if m5 == 0 {
		goto m
	}
	fC = fC + 4
	m4 = m5
	goto gQ
gN:
	fE = 1
	goto cG
n:
	fE = ch
	goto cG
gR:
	ch = 0
	goto n
m:
	m7 = fA + 1
	if m7 != fy {
		fA = m7
		goto gO
	}
	goto gR
gP:
	fD = s
gS:
	if fD == 0 {
		goto gT
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(fD)+128))
	if m6 != bp {
		fD = m6
		goto gS
	}
	ch = dt
	goto n
gT:
	xB = m.G14
	if bp == xB {
		ch = dt
		goto n
	}
	goto m
gA:
	nG = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if nG == 0 {
		v = ci
		goto gU
	}
	xX = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	v = xX
gU:
	xY = m.G65
	aY = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = m.G64
	if v == aY {
		goto aQ
	}
	S = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if v == S {
		goto aQ
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+84))
	if -1 < x1 {
		goto cH
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if x2&64 == 0 {
		goto cH
	}
	if aY == 0 {
		goto gV
	}
	cj = 1
	if v == aY {
		K = cj
		goto e
	}
	if v == S {
		K = cj
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fI != 0 {
		goto gW
	}
	fJ = v
gX:
	if fJ == 0 {
		goto gY
	}
	nH = *(*int32)(unsafe.Add(a, uint32(fJ)+128))
	if nH != aY {
		fJ = nH
		goto gX
	}
	K = cj
e:
	dz = K
aR:
	nQ = dz
gZ:
	if nQ == 0 {
		goto g0
	}
aQ:
	nR = m.G1
	Fn4709(m, nR+11435, bm, nR+1425)
	a = m.M
	Fn4888(m, w, b+76, b+92, b+72)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nS = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nS {
		ck = fS
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = nS + 1
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ck = x8
g1:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto cI
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nU
	if nU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cI:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 0 {
		goto g2
	}
	x9 = m.G1
	ya = m.G6
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	m.Env.PyErr_SetString(m, yb, x9+46286)
	a = m.M
	a0 = 313
aS:
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(n8)))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(n8))) = fV
	if ak == fV {
		goto g3
	}
	yn = m.G5
	if ak != yn {
		goto g4
	}
g3:
	if ak == 0 {
		goto aT
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n9 {
		goto aT
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oa
	if oa != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	ov = 0
	fZ = fV
	br = ov
	bs = ov
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn4888(m, cl, b+44, b+40, b+36)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ow {
		goto cJ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ox
	if ox != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cJ:
	oy = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	dF = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = fZ
	if dF == 0 {
		goto aU
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oz {
		goto aU
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oA
	if oA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aU:
	if bs == 0 {
		goto aV
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oB {
		goto aV
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oC
	if oC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aV:
	if br == 0 {
		goto aW
	}
	oD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oD {
		goto aW
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oE
	if oE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dH == 0 {
		goto cK
	}
	yI = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	if yI == bt {
		goto cK
	}
	yJ = m.Env.PyException_SetTraceback(m, dH, bt)
	a = m.M
cK:
	dI = *(*int32)(unsafe.Add(a, uint32(cl)+88))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = dH
	if dI == 0 {
		goto aX
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oF {
		goto aX
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oG
	if oG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aX:
	if dG == 0 {
		goto aY
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oH {
		goto aY
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oI
	if oI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aY:
	if bt == 0 {
		aA = a0
		goto f
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oJ {
		aA = a0
		goto f
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oK
	if oK != 0 {
		aA = a0
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aA = a0
	goto f
gC:
	xJ = m.Env.PyObject_SetAttr(m, l1, nk, ai)
	a = m.M
	nm = xJ
	goto gD
gE:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX == 0 {
		xK = m.G1
		xL = m.G6
		xM = *(*int32)(unsafe.Add(a, uint32(xL)))
		m.Env.PyErr_SetString(m, xM, xK+46286)
		a = m.M
		dJ = 311
		goto aI
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nn {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = nn + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	no = b + 52
	np = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[34])))
	fG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[35])))
	if fG != xN {
		goto g7
	}
	nq = 24
g8:
	nr = *(*int32)(unsafe.Add(a, uint32(dx+nq)))
	if nr == 0 {
		goto cL
	}
	xQ = m.T0[nr].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, no, -2147483646, 0)
	a = m.M
	R = xQ
g9:
	ns = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ns {
		goto cM
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nt
	if nt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cM:
	nu = 311
	if R == 0 {
		dJ = nu
		goto aI
	}
	nv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nv {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nv + 1
ha:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nw
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+48, int32(-2147483647), nw)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nx {
		goto aZ
	}
	fH = nx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		nz = fH
		goto hb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ny {
		goto aZ
	}
	nz = ny
hb:
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nA
	if nA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if dy == 0 {
		dJ = nu
		goto aI
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nB {
		goto cN
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nC
	if nC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cN:
	nD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nD {
		goto cO
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nE
	if nE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cO:
	xU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4672(m, xU)
	a = m.M
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	xV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4672(m, xV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nF
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4672(m, xW)
	a = m.M
	goto h
cL:
	xR = m.Env.PyObject_VectorcallDict(m, dx, no, int32(-2147483646), int32(0))
	a = m.M
	R = xR
	goto g9
g7:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+85)))
	if xO&8 == 0 {
		goto cL
	}
	xP = *(*int32)(unsafe.Add(a, uint32(fG)+28))
	nq = xP
	goto g8
g0:
	yo = m.G71
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = Fn4706(m, w, yp)
	a = m.M
	if yq != 0 {
		goto hc
	}
	o8 = 0
	o9 = bm
	goto cx
cH:
	x6 = m.Env.PyErr_GivenExceptionMatches(m, v, aY)
	a = m.M
	if x6 != 0 {
		goto aQ
	}
	x7 = m.Env.PyErr_GivenExceptionMatches(m, v, S)
	a = m.M
	nQ = x7
	goto gZ
gV:
	nL = 1
	if v == S {
		K = nL
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fO == 0 {
		goto hd
	}
	nM = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if 1 <= nM {
		goto he
	}
	dz = 0
	goto aR
gY:
	x3 = m.G14
	if aY == x3 {
		K = cj
		goto e
	}
	fN = v
hf:
	if fN == 0 {
		goto hg
	}
	nK = *(*int32)(unsafe.Add(a, uint32(fN)+128))
	if nK != S {
		fN = nK
		goto hf
	}
	K = cj
	goto e
gW:
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if !(1 <= nI) {
		dz = 0
		goto aR
	}
	fK = fI + 16
	fL = nI + -1
hh:
	nJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = base.B2i32(nJ == aY) | base.B2i32(nJ == S)
	if fM != 0 {
		K = fM
		goto e
	}
	if fL != 0 {
		fK = fK + 4
		fL = fL + -1
		goto hh
	}
	K = fM
	goto e
hg:
	x4 = m.G14
	dz = base.B2i32(S == x4)
	goto aR
hd:
	fR = v
hi:
	if fR == 0 {
		goto hj
	}
	nP = *(*int32)(unsafe.Add(a, uint32(fR)+128))
	if nP != S {
		fR = nP
		goto hi
	}
	K = nL
	goto e
he:
	fP = fO + 16
	fQ = nM + -1
hk:
	nN = *(*int32)(unsafe.Add(a, uint32(fP)))
	nO = base.B2i32(nN == S)
	if nN == S {
		K = nO
		goto e
	}
	if fQ != 0 {
		fP = fP + 4
		fQ = fQ + -1
		goto hk
	}
	K = nO
	goto e
hj:
	x5 = m.G14
	K = base.B2i32(S == x5)
	goto e
g2:
	nV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nV {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV + 1
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = b + 52
	nX = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[34])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[35])))
	if fT != yc {
		goto hm
	}
	nY = 24
hn:
	nZ = *(*int32)(unsafe.Add(a, uint32(dA+nY)))
	if nZ == 0 {
		goto cP
	}
	yf = m.T0[nZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, dA, nW, -2147483646, 0)
	a = m.M
	aj = yf
ho:
	n0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cQ:
	n2 = 313
	if aj == 0 {
		a0 = n2
		goto aS
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n3 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n3 + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[36])))
	dB = m.Env.PyObject_VectorcallMethod(m, yi, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn4672(m, aj)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n4 {
		goto cR
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n5
	if n5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cR:
	if dB == 0 {
		a0 = n2
		goto aS
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n6 {
		goto cS
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n7
	if n7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cS:
	yj = m.Env.PyThreadState_Get(m)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4719(m, yj, yk, yl, ym)
	a = m.M
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	a0 = 314
	goto aS
cP:
	yg = m.Env.PyObject_VectorcallDict(m, dA, nW, int32(-2147483646), int32(0))
	a = m.M
	aj = yg
	goto ho
hm:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+85)))
	if yd&8 == 0 {
		goto cP
	}
	ye = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	nY = ye
	goto hn
g4:
	fW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ob {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = ob + 1
hq:
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cm != 0 {
		goto hr
	}
	fX = 0
cT:
	fZ = ak
	br = fX
	bs = fW
	goto g5
hr:
	oc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < oc {
		fX = cm
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = oc + 1
	fX = cm
	goto cT
hc:
	od = m.G1
	Fn4709(m, od+11435, bm, od+1425)
	a = m.M
	Fn4888(m, w, b+72, b+92, b+76)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oe = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < oe {
		ay = fY
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = oe + 1
	yr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ay = yr
hs:
	of = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < of {
		goto cU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = og
	if og != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cU:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != 0 {
		goto ht
	}
	ys = m.G1
	yt = m.G6
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	m.Env.PyErr_SetString(m, yu, ys+46286)
	a = m.M
cV:
	dD = 0
	dE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	Fn4672(m, dD)
	a = m.M
	Fn4672(m, dD)
	a = m.M
	Fn4912(m, dE, b+36, b+40, b+44)
	a = m.M
	Fn4888(m, dE, b+24, b+28, b+32)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ot {
		goto cW
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ou
	if ou != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cW:
	yC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4707(m, dE, yC, yD, yE)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4719(m, dE, yF, yG, yH)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	gj = dD
	gk = 316
	goto T
ht:
	oh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oh {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = oh + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oi
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	az = Fn4697(m, yw, b+52, -2147483646, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto cX
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cX:
	if az == 0 {
		goto cV
	}
	ol = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ol {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ol + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[36])))
	dC = m.Env.PyObject_VectorcallMethod(m, yy, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn4672(m, az)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < om {
		goto cY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = on
	if on != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cY:
	if dC == 0 {
		goto cV
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oo {
		goto cZ
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = op
	if op != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cZ:
	oq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oq {
		goto c0
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = or
	if or != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c0:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4672(m, yz)
	a = m.M
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = os
	yA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4672(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = os
	yB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4672(m, yB)
	a = m.M
	goto h
gG:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < oQ {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = oQ + 1
hw:
	co = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if co != 0 {
		goto hx
	}
	f1 = 0
c1:
	bu = f0
	bv = f1
	f2 = al
	goto gH
hx:
	oR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oR {
		f1 = co
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oR + 1
	f1 = co
	goto c1
gg:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 != 0 {
		goto hy
	}
	y8 = m.G1
	y9 = m.G6
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	m.Env.PyErr_SetString(m, za, y8+46286)
	a = m.M
	f8 = 307
	goto aA
gh:
	yR = m.G30
	yS = m.Env.PyObject_SetAttr(m, l1, pg, yR)
	a = m.M
	pi = yS
	goto gi
gj:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a3 == 0 {
		yT = m.G1
		yU = m.G6
		yV = *(*int32)(unsafe.Add(a, uint32(yU)))
		m.Env.PyErr_SetString(m, yV, yT+46286)
		a = m.M
		cp = 0
		cq = 305
		cr = f3
		goto i
	}
	pj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pj {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = pj + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pk = b + 52
	pl = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[34])))
	f4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yW = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[35])))
	if f4 != yW {
		goto hA
	}
	pm = 24
hB:
	pn = *(*int32)(unsafe.Add(a, uint32(dP+pm)))
	if pn == 0 {
		goto c2
	}
	yZ = m.T0[pn].(func(*base.Module, int32, int32, int32, int32) int32)(m, dP, pk, -2147483646, 0)
	a = m.M
	C = yZ
hC:
	po = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < po {
		goto c3
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pp
	if pp != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
c3:
	pq = 0
	pr = 305
	if C != 0 {
		goto hD
	}
	cp = pq
	cq = pr
	cr = 0
	goto i
c2:
	y0 = m.Env.PyObject_VectorcallDict(m, dP, pk, int32(-2147483646), int32(0))
	a = m.M
	C = y0
	goto hC
hA:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+85)))
	if yX&8 == 0 {
		goto c2
	}
	yY = *(*int32)(unsafe.Add(a, uint32(f4)+28))
	pm = yY
	goto hB
hD:
	ps = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ps {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ps + 1
hE:
	y1 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[24])))
	y2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if pu == 0 {
		goto hF
	}
	y3 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, l1, pt)
	a = m.M
	a4 = y3
hG:
	if a4 != 0 {
		goto hH
	}
	dR = C
	f5 = 0
c4:
	by = dR
	bz = pq
	bA = 0
	bB = pr
	bC = f5
	bD = dR
	goto U
hF:
	y4 = m.Env.PyObject_GetAttr(m, l1, pt)
	a = m.M
	a4 = y4
	goto hG
hI:
	pF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pF {
		goto k
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pG
	if pG == 0 {
		p2 = dQ
		goto cr
	}
	goto k
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	y5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[25])))
	if a5 == 0 {
		dR = C
		f5 = a4
		goto c4
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pv {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = pv + 1
hJ:
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[26])))
	dQ = m.Env.PyObject_VectorcallMethod(m, y7, b+48, int32(-2147483647), a5)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pw {
		goto c5
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = px
	if px != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c5:
	py = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < py {
		goto c6
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pz
	if pz != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c6:
	pA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pA {
		goto c7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pB
	if pB != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c7:
	pC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pC {
		goto c8
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pD
	if pD != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c8:
	if dQ != 0 {
		goto hI
	}
	pE = 0
	dR = pE
	f5 = pE
	goto c4
hy:
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = pH + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pI = b + 52
	pJ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[34])))
	f6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	zb = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[35])))
	if f6 != zb {
		goto hL
	}
	pK = 24
hM:
	pL = *(*int32)(unsafe.Add(a, uint32(dS+pK)))
	if pL == 0 {
		goto c9
	}
	ze = m.T0[pL].(func(*base.Module, int32, int32, int32, int32) int32)(m, dS, pI, -2147483646, 0)
	a = m.M
	D = ze
hN:
	pM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pM {
		goto da
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pN
	if pN != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
da:
	pO = 0
	f7 = 307
	if D != 0 {
		goto hO
	}
	cp = 0
	cq = f7
	cr = pO
	goto i
c9:
	zf = m.Env.PyObject_VectorcallDict(m, dS, pI, int32(-2147483646), int32(0))
	a = m.M
	D = zf
	goto hN
hL:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+85)))
	if zc&8 == 0 {
		goto c9
	}
	zd = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	pK = zd
	goto hM
hO:
	pP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pP {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pP + 1
hP:
	zg = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[37])))
	zh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if pR == 0 {
		goto hQ
	}
	zi = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, ac, pQ)
	a = m.M
	bx = zi
hR:
	if bx != 0 {
		goto hS
	}
	pS = 0
	by = pS
	bz = D
	bA = pS
	bB = f7
	bC = pO
	bD = D
	goto U
hQ:
	zj = m.Env.PyObject_GetAttr(m, ac, pQ)
	a = m.M
	bx = zj
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	dT = m.Env.PyObject_VectorcallMethod(m, zl, b+48, int32(-2147483646), int32(0))
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pT {
		goto db
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pU
	if pU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
db:
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto dc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dc:
	pX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pX {
		goto dd
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pY
	if pY != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dd:
	if dT != 0 {
		goto gf
	}
	f8 = f7
	goto aA
dK:
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = qp + 1
	bL = ga
	bM = gf
	bN = gb
	bO = gc
	gp = gf
	bP = gd
	goto a0
dH:
	gg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qJ {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = qJ + 1
hT:
	ct = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ct != 0 {
		goto hU
	}
	gh = 0
de:
	bE = gg
	bF = gh
	gi = am
	goto dI
hU:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qK {
		gh = ct
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = qK + 1
	gh = ct
	goto de
dB:
	gl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < rr {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = rr + 1
hV:
	cv = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if cv != 0 {
		goto hW
	}
	gm = 0
df:
	bI = gm
	gn = an
	bJ = gl
	goto dC
hW:
	rs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rs {
		gm = cv
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = rs + 1
	gm = cv
	goto df
}
func Fn8285(m *base.Module, l0 int32) int32 {
	a := m.M
	var fS, pn, b, fT, fU, po, ea, pp, bH, fV, fW, pq, pr, ps, fX, eb int32
	var aC, pt, pu, cU, ec, fY, fZ, f0, f1, f2, bI, bq, f3, f4, e, f5 int32
	var f6, f7, f8, f9, ed, bJ, ah, ee, pv, pw, px, ef, ga, c, E, d int32
	var py, pz, pA, pB, gb, gc, gd, cV, r, br, ge, pC, gf, pD, pE, pF int32
	var pG, bK, eg, gg, gh, pH, gi, pI, pJ, pK, pL, pM, gj, pN, gk, pO int32
	var bL, gl, pP, gm, bM, gn, gp, bN, bs, gq, pQ, eh, pR, bO, gr, gs int32
	var pS, pT, pU, gt, ei, bP, gu, gv, gw, gx, gy, gz, V, s, gA, gB int32
	var pV, gC, pW, pX, pY, pZ, bQ, ej, gD, gE, p0, gF, p1, p2, p3, p4 int32
	var p5, gG, p6, gH, p7, bR, gI, p8, gJ, bS, gK, gL, gM, p9, gN, qa int32
	var gO, qb, qc, x, a1, gP, qd, ek, qe, bT, gQ, gR, qf, qg, qh, gS int32
	var ai, qi, gT, qj, gU, qk, ql, W, gV, gW, qm, qn, cW, el, gX, gY int32
	var gZ, g0, g1, bU, bt, g2, qo, qp, X, g3, g4, g5, g6, em, qq, qr int32
	var g7, cX, g8, qs, g9, qt, qu, qv, en, cY, ha, hb, hc, hd, he, hf int32
	var hg, qw, eo, qx, bV, hh, hi, qy, qz, qA, hj, ep, F, t, hk, hl int32
	var qB, hm, qC, qD, qE, qF, bW, eq, hn, ho, qG, hp, qH, qI, qJ, qK int32
	var qL, hq, qM, hr, qN, bX, hs, qO, ht, bY, hu, hv, hw, hx, hy, qP int32
	var er, qQ, cZ, hz, hA, qR, qS, qT, hB, hC, hD, hE, hF, aD, c0, qU int32
	var hG, qV, hH, qW, qX, G, hI, hJ, qY, bZ, qZ, q0, es, q1, q2, q3 int32
	var aj, q4, q5, q6, q7, q8, et, hK, hL, hM, q9, b0, hN, hO, ra, hP int32
	var rb, hQ, rc, rd, y, a2, hR, re, eu, rf, b1, hS, hT, rg, rh, ri int32
	var hU, ak, rj, hV, rk, hW, rl, rm, Y, hX, hY, hZ, rn, ro, c1, ev int32
	var h0, h1, h2, h3, bu, b2, h4, h5, rp, rq, Z, h6, h7, h8, h9, ew int32
	var rr, rs, ia, c2, ib, rt, ic, ru, rv, rw, ex, c3, id, ie, ig, ih int32
	var ii, ij, aE, rx, ey, a3, ry, ik, ez, il, eA, im, rz, a4, z, H int32
	var in, io, rA, eB, rB, b3, ip, iq, rC, rD, rE, eC, eD, eE, aF, rF int32
	var rG, c4, c5, ir, is, it, iu, b4, iv, bv, iw, v, ix, iy, iz, iA int32
	var c6, iB, rH, rI, iC, iD, c7, iE, rJ, iF, eF, iG, iH, b5, rK, rL int32
	var rM, rN, eG, iI, iJ, rO, rP, rQ, eH, b6, iK, eI, iL, eJ, iM, iN int32
	var iO, I, iP, iQ, eK, rR, eL, al, iR, iS, iT, iU, iV, rS, iW, iX int32
	var rT, rU, rV, rW, rX, iY, iZ, a5, i0, i1, c8, i2, i3, i4, i5, i6 int32
	var i7, i8, eM, i9, ja, eN, jb, jc, jd, c9, rY, rZ, aG, da, r0, je int32
	var r1, jf, r2, r3, R, jg, jh, r4, db, ji, eO, r5, r6, b7, jj, r7 int32
	var r8, jk, r9, sa, sb, sc, sd, se, bw, b8, jl, jm, eP, eQ, jn, jo int32
	var dc, a6, dd, de, sf, sg, eR, jp, jq, jr, js, jt, b9, eS, ju, jv int32
	var ca, aH, df, sh, jw, si, jx, sj, sk, A, jy, jz, sl, cb, sm, sn int32
	var eT, so, sp, sq, am, sr, ss, st, su, sv, eU, jA, jB, jC, sw, cc int32
	var jD, jE, bx, dg, aI, sx, jF, sy, jG, sz, sA, J, jH, jI, sB, cd int32
	var sC, sD, eV, sE, sF, sG, an, sH, sI, sJ, sK, sL, eW, jJ, jK, jL int32
	var sM, ce, jM, jN, eX, jO, dh, aJ, di, sN, jP, sO, jQ, sP, sQ, B int32
	var jR, jS, sR, cf, sS, sT, eY, sU, sV, sW, ao, sX, sY, sZ, s0, s1 int32
	var eZ, jT, jU, jV, s2, cg, jW, jX, s3, jY, s4, jZ, s5, s6, o, a7 int32
	var j0, j1, s7, e0, s8, ch, j2, j3, s9, ta, tb, j4, e1, a8, tc, j5 int32
	var td, j6, te, tf, ap, j7, j8, j9, tg, th, by, ci, ka, kb, e2, e3 int32
	var kc, kd, dj, a9, dk, dl, ti, tj, tk, dm, ke, kf, kg, kh, ki, aq int32
	var tl, tm, kj, dn, kk, tn, kl, to, tp, tq, e4, do, km, kn, ko, kp int32
	var kq, kr, aK, e5, dp, tr, ks, ts, kt, tt, tu, C, ku, kv, tv, cj int32
	var tw, tx, e6, ty, tz, tA, ar, tB, tC, tD, tE, tF, e7, kw, kx, ky int32
	var tG, ck, kz, kA, dq, dr, aL, tH, kB, tI, kC, tJ, tK, K, kD, kE int32
	var tL, cl, tM, tN, e8, tO, tP, tQ, as, tR, tS, tT, tU, tV, e9, kF int32
	var kG, kH, tW, cm, kI, kJ, cn, kK, aM, ds, tX, kL, tY, kM, tZ, t0 int32
	var D, kN, kO, t1, co, t2, t3, fa, t4, t5, t6, at, t7, t8, t9, ua int32
	var ub, fb, kP, kQ, kR, uc, cp, kS, kT, ud, kU, ue, kV, uf, ug, p int32
	var dt, ba, kW, uh, fc, ui, cq, kX, kY, uj, uk, ul, kZ, fd, bb, um int32
	var k0, un, k1, uo, up, aa, k2, k3, k4, uq, ur, bz, cr, k5, k6, fe int32
	var ff, k7, k8, aN, du, bc, dv, us, ut, ab, k9, la, lb, lc, fg, uu int32
	var uv, ld, dw, le, uw, lf, ux, uy, uz, fh, dx, lg, lh, li, lj, lk int32
	var ll, uA, lm, uB, ln, uC, uD, S, lo, uE, uF, uG, uH, lp, lq, lr int32
	var ls, lt, fi, lu, lv, lw, uI, lx, uJ, uK, ly, lz, dy, lA, lB, uL int32
	var fj, lC, bA, bB, T, U, dz, lD, lE, lF, lG, lH, lI, dA, lJ, lK int32
	var aO, fk, lL, bC, lM, bD, lN, au, q, lO, uM, fl, uN, cs, lP, lQ int32
	var uO, uP, uQ, lR, av, uR, lS, uS, lT, uT, uU, u, lU, lV, uV, uW int32
	var uX, uY, lW, uZ, lX, fm, lY, fn, fo, lZ, l1, fp, l2, u0, ct, l3 int32
	var fq, fr, l4, u1, l5, fs, bE, u2, u3, u4, dB, ft, l6, fu, l7, u5 int32
	var l8, fv, l9, u6, ma, cu, fw, u7, dC, mb, mc, u8, u9, dD, md, me int32
	var mf, mg, mh, mi, dE, mj, cv, fx, bd, mk, va, fy, vb, cw, ml, mm int32
	var vc, vd, ve, mn, be, mo, mp, mq, mr, ms, mt, vf, vg, vh, vi, cx int32
	var mu, vj, fz, vk, cy, mv, mw, vl, vm, vn, mx, aw, vo, vp, fA, fB int32
	var my, mz, mA, mB, mC, cz, bF, mD, n, mE, mF, mG, mH, dF, aP, mI int32
	var vq, vr, mJ, mK, dG, mL, vs, mM, fC, mN, mO, cA, vt, vu, vv, vw int32
	var fD, mP, mQ, vx, vy, vz, dH, mR, fE, mS, mT, mU, fF, cB, cC, mV int32
	var mW, L, cD, cE, cF, mX, mY, mZ, vA, fG, aQ, cG, m0, vB, vC, m1 int32
	var m2, m3, m4, m5, aR, aS, m6, m7, m8, m9, dI, na, nb, nc, dJ, nd int32
	var ne, nf, dK, ng, nh, ni, dL, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, cH, cI, cJ, ax, bf, w, vD, vE, nt, dM, nu, vF, nv, vG, vH int32
	var vI, nw, dN, nx, ny, nz, nA, nB, nC, vJ, nD, nE, vK, vL, vM, nF int32
	var nG, nH, nI, nJ, bg, bh, bi, nK, aT, aU, aV, aW, aX, nL, dO, nM int32
	var nN, nO, nP, nQ, nR, dP, dQ, cK, bj, vN, vO, vP, dR, dS, nS, nT int32
	var nU, nV, nW, bG, cL, nX, vQ, vR, ac, nY, nZ, n0, n1, n2, n3, bk int32
	var vS, vT, n4, dT, n5, vU, n6, vV, vW, vX, fH, dU, n7, n8, n9, oa int32
	var ob, oc, od, oe, vY, vZ, v0, v1, v2, of, v3, v4, dV, og, oh, v5 int32
	var oi, v6, oj, v7, v8, fI, ok, v9, fJ, wa, cM, ol, om, wb, wc, wd int32
	var on, fK, bl, we, oo, wf, op, wg, wh, ay, oq, or, os, wi, wj, cN int32
	var cO, ot, ou, fL, fM, ov, ow, aY, bm, dW, dX, wk, wl, wm, ox, oy int32
	var oz, oA, az, ad, wn, wo, oB, dY, oC, wp, oD, wq, wr, ws, fN, dZ int32
	var oE, oF, oG, oH, oI, oJ, oK, bn, fO, aA, wt, wu, oL, d0, oM, wv int32
	var oN, ww, wx, wy, fP, d1, oO, oP, oQ, oR, oS, oT, oU, oV, wz, wA int32
	var wB, wC, wD, oW, wE, wF, fQ, oX, oY, oZ, aZ, a0, j, k, l, o0 int32
	var f, g, h, i, cP, cQ, cR, cS, cT, o1, ae, af, N, O, aB, P int32
	var Q, ag, d2, o2, o3, o4, o5, d3, o6, o7, o8, o9, d4, pa, pb, pc int32
	var pd, pe, pf, pg, fR, d5, d6, d7, d8, ph, pi, bo, d9, bp, pj, pk int32
	var pl, pm int32
	_, _, _, _, _, _, _, _, _, _ = rN, rQ, rV, sc, u9, vw, vz, vM, v2, wD
	fS = 0
	pn = m.G0
	b = pn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cW:
	fU = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[39])))
	ea = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[40])))
	pp = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, ea, pp)
	a = m.M
	if bH == 0 {
		goto cX
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aC = bH
cZ:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pu = m.G43
	if pt == pu {
		goto c0
	}
	f2 = b + 140
	bI = aC
	bq = 0
	f3 = -2147483648
c1:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	e = Fn7958(m, bI, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if bq == f4 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
U:
	f7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f9
	if e != 0 {
		goto c2
	}
	ed = f9
aS:
	bJ = 0
	ae = l0
	af = bJ
	N = bJ
	O = ed
	aB = 1532
	P = bJ
	Q = bJ
	ag = bJ
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto V
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < o2 {
		goto V
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = o3
	if o3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
V:
	if Q == 0 {
		goto W
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o4 {
		goto W
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = o5
	if o5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d3 == 0 {
		goto X
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o6 {
		goto X
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o7
	if o7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
X:
	if N == 0 {
		goto Y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o8 {
		goto Y
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o9
	if o9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d4 == 0 {
		goto Z
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pa {
		goto Z
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pb
	if pb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pc {
		goto aa
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pd
	if pd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	pg = m.G1
	Fn7966(m, pg+9162, aB, pg+1698)
	a = m.M
	fR = 0
	if af == fR {
		bo = ae
		d9 = fR
		bp = ag
		goto ac
	}
	d5 = ae
	d6 = af
	d7 = fR
	d8 = ag
c3:
	ph = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ph {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pi
	if pi != 0 {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	bo = d5
	d9 = d7
	bp = d8
ac:
	if bp == 0 {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	if bo == 0 {
		goto ae
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pl {
		goto ae
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pm
	if pm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	m.G0 = b + 160
	return d9
c2:
	ah = b + 140
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	pv = m.G5
	pw = m.G30
	px = m.G31
	ef = base.B2i32(e == px)
	ga = ef | (base.B2i32(e == pw) | base.B2i32(e == pv))
	c = l0
	E = ee
	d = ee
f:
	py = m.G31
	if c == py {
		goto aT
	}
	pz = m.G30
	if c == pz {
		goto aT
	}
	pA = m.G5
	if c != pA {
		goto c4
	}
aT:
	pB = m.G31
	gd = base.B2i32(c == pB)
c5:
	if gd == 0 {
		goto aU
	}
	cV = 0
	r = Fn8133(m, c, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	br = 1534
	if r == cV {
		f = c
		g = cV
		h = br
		i = d
		goto a
	}
	ge = 1
	pC = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[41])))
	if r == gf {
		bM = ge
		goto r
	}
	pD = m.G5
	if r != pD {
		goto c6
	}
	bM = 0
r:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bM != 0 {
		goto c7
	}
	bN = 0
	bs = Fn8133(m, c, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	if bs == bN {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	gq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[39])))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[42])))
	pR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, pQ, eh, pR)
	a = m.M
	if bO == 0 {
		goto c8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = bO
da:
	gu = 0
	gv = m.Env.PySequence_Contains(m, bP, bs)
	a = m.M
	if gv < gu {
		f = c
		g = gu
		h = br
		i = d
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gw {
		goto aW
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gx
	if gx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if gv != 0 {
		goto aU
	}
c7:
	V = 0
	s = Fn8133(m, c, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	gA = 1535
	if s == V {
		f = c
		g = V
		h = gA
		i = d
		goto a
	}
	gB = 1
	pV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[43])))
	if s == gC {
		bS = gB
		goto s
	}
	pW = m.G5
	if s != pW {
		goto db
	}
	bS = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gK {
		goto aY
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gL
	if gL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gM
	if bS == gM {
		goto dc
	}
	if E == 0 {
		goto af
	}
	p9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[44])))
	qa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gO == 0 {
		goto dd
	}
	qb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, e, gN)
	a = m.M
	x = qb
de:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	a1 = 1537
	if x == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	gP = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[39])))
	ek = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[45])))
	qe = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qd, ek, qe)
	a = m.M
	if bT == 0 {
		goto df
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		ai = bT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gQ + 1
	ai = bT
aZ:
	qi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[46])))
	qj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if gU == 0 {
		goto dg
	}
	qk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, ai, gT)
	a = m.M
	W = qk
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	if W == 0 {
		j = ai
		k = V
		l = a1
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	qm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qn = m.G43
	if qm == qn {
		goto di
	}
	g1 = -2147483647
	bU = W
	bt = 0
	g2 = ah
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qp
	X = Fn7958(m, bU, g2, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	if bt == 0 {
		goto ag
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto ag
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ag:
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a1:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	if X == em {
		aZ = a1
		a0 = em
		goto d
	}
	qq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qr = m.G20
	if qq != qr {
		goto dk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if g7 <= cX {
		goto a2
	}
	if cX <= g7>>1 {
		goto a2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = g8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cX + 1
	qs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+cX<<2))) = X
t:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto af
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	hg = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[39])))
	eo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[48])))
	qx = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qw, eo, qx)
	a = m.M
	if bV == 0 {
		goto dm
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	aA = bV
do:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wu = m.G20
	if wt != wu {
		goto dp
	}
	oL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oL <= d0 {
		goto a4
	}
	if d0 <= oL>>1 {
		goto a4
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oM {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oM + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0 + 1
	wv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+d0<<2))) = aA
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oQ {
		goto a5
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oR
	if oR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+56))
	if oU == oS {
		goto dr
	}
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if oV != 0 {
		goto ds
	}
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wA = m.G1
	wB = m.G10
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_Format(m, wC, wA+67404, b+128)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oW
	f = c
	g = oW
	h = 1541
	i = d
a:
	cP = f
	cQ = g
	cR = h
	cS = 0
	cT = i
v:
	o1 = 0
	ae = cP
	af = e
	N = o1
	O = cQ
	aB = cR
	P = cS
	Q = o1
	ag = cT
	goto c
cX:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a6
	}
	pq = m.G11
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, fW, pr)
	a = m.M
	if ps != 0 {
		goto dt
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fX
	ed = fX
	goto aS
a6:
	eb = Fn7969(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eb
	if eb != 0 {
		aC = eb
		goto cZ
	}
	ed = 0
	goto aS
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
c0:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fY {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fY + 1
du:
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto a7
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	f2 = b + 136
	bI = cU
	bq = ec
	f3 = 1
	goto c1
b:
	o0 = 0
	ae = c
	af = e
	N = j
	O = k
	aB = l
	P = o0
	Q = o0
	ag = d
	goto c
d:
	cP = c
	cQ = 0
	cR = aZ
	cS = a0
	cT = d
	goto v
dw:
	cP = c
	cQ = 0
	cR = 1539
	cS = oZ
	cT = d
	goto v
c4:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gb <= gc {
		gd = gc
		goto c5
	}
	f = c
	g = gb
	h = 1534
	i = d
	goto a
a8:
	dP = 0
	dQ = 1544
	cK = Fn8133(m, c, dP, dP)
	a = m.M
	if cK == dP {
		f = c
		g = dP
		h = dQ
		i = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vN = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	vO = m.G43
	if vN == vO {
		goto dx
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nW = -2147483646
	bG = vP
	cL = bj
	nX = ah
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	ac = Fn7958(m, cL, nX, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if bG == 0 {
		goto ah
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nY {
		goto ah
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nZ
	if nZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < n0 {
		goto a9
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = n1
	if n1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a9:
	n2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n2 {
		goto ba
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n3
	if n3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ba:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	if ac == bk {
		f = c
		g = bk
		h = dQ
		i = d
		goto a
	}
	vS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vT = m.G20
	if vS != vT {
		goto dz
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n4 <= dT {
		goto bb
	}
	if dT <= n4>>1 {
		goto bb
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT + 1
	vU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dT<<2))) = ac
w:
	n9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n9 {
		goto bc
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oa
	if oa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bc:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == ob {
		goto dB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	if oe != 0 {
		goto dC
	}
dB:
	vY = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vY
	vZ = m.G1
	v0 = m.G10
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_Format(m, v1, vZ+67404, b+112)
	a = m.M
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = of
	f = c
	g = of
	h = 1546
	i = d
	goto a
l:
	nL = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = a4
	if dO == 0 {
		goto ai
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nM {
		goto ai
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nN
	if nN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ai:
	if z == 0 {
		goto aj
	}
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if H == 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nQ {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nR
	if nR != 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = c
	af = e
	N = aT
	O = aU
	aB = aV
	P = aW
	Q = aX
	ag = d
	goto c
g:
	nK = 0
	aT = nK
	aU = bg
	aV = bh
	aW = bi
	aX = nK
	goto l
bd:
	nJ = 0
	bg = nJ
	bh = 1557
	bi = nJ
	goto g
be:
	bg = nH
	bh = nI
	bi = 0
	goto g
bf:
	nG = 0
	aT = nG
	aU = cv
	aV = fx
	aW = nG
	aX = bd
	goto l
bg:
	nF = 0
	bg = nF
	bh = 1560
	bi = nF
	goto g
bh:
	nA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nA {
		goto bi
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nB
	if nB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bi:
	nC = 0
	vJ = Fn8220(m)
	a = m.M
	if vJ != 0 {
		bg = nC
		bh = aP
		bi = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nD = m.G1
	if aQ != 0 {
		goto dD
	}
	nE = 24710
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD + nE
	vK = m.G25
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_Format(m, vL, nD+49421, b+48)
	a = m.M
	bg = nC
	bh = aP
	bi = aQ
	goto g
ak:
	vD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vE = m.G20
	if vD != vE {
		goto dF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nt <= dM {
		goto bj
	}
	if dM <= nt>>1 {
		goto bj
	}
	nu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nu {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nu + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dM + 1
	vF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vF+dM<<2))) = w
	c = ax
	E = bf
	d = w
	goto f
m:
	ax = cJ
	bf = cH
	w = cI
	goto ak
bk:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cH = nq
	cI = nr
	cJ = ns
	goto m
e:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz == 0 {
		goto al
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lD {
		goto al
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lE
	if lE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto am
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto an
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == 0 {
		goto ao
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lJ {
		goto ao
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lK
	if lK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	if aO != 0 {
		goto dH
	}
	lL = 0
	au = lL
	q = lL
ap:
	lO = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[39])))
	fl = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[45])))
	uN = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, uM, fl, uN)
	a = m.M
	if cs == 0 {
		goto dI
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lP {
		av = cs
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lP + 1
	av = cs
bl:
	uR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[50])))
	uS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if lT == 0 {
		goto dJ
	}
	uT = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, av, lS)
	a = m.M
	u = uT
dK:
	if u != 0 {
		goto dL
	}
	cD = av
	cE = 0
	cF = 1557
x:
	mX = 0
	aT = cD
	aU = cE
	aV = cF
	aW = mX
	aX = mX
	goto l
aU:
	if ga != 0 {
		jd = ef
		goto bm
	}
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jb <= jc {
		jd = jc
		goto bm
	}
	f = c
	g = jb
	h = 1562
	i = d
	goto a
c6:
	pE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pF = m.G17
	if pE != pF {
		goto dM
	}
	pG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pG != 1 {
		goto dN
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eg = bK & 32
	gg = int32(uint32(bK)>>2) & 7
	if gg == 1 {
		goto dO
	}
	if gg != 2 {
		goto dP
	}
	if eg == 0 {
		goto dQ
	}
	if bK&64 != 0 {
		goto dR
	}
	gh = 28
dS:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(r+gh))))
	bL = pH
y:
	if bL == 92 {
		bM = ge
		goto r
	}
dN:
	bM = 0
	goto r
dM:
	gl = 0
	pP = m.Env.PyObject_RichCompare(m, r, gf, int32(2))
	a = m.M
	gm = Fn8148(m, pP)
	a = m.M
	if gm < gl {
		f = c
		g = gl
		h = br
		i = d
		goto a
	}
	bM = gm
	goto r
dP:
	if eg == 0 {
		goto dT
	}
	if bK&64 != 0 {
		goto dU
	}
	gj = 28
dV:
	gk = r + gj
dW:
	pO = *(*int32)(unsafe.Add(a, uint32(gk)))
	bL = pO
	goto y
dQ:
	pL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bL = pM
	goto y
dO:
	if eg == 0 {
		goto dX
	}
	if bK&64 != 0 {
		goto dY
	}
	gi = 28
dZ:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(r+gi))))
	bL = pI
	goto y
dR:
	gh = 20
	goto dS
dX:
	pJ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bL = pK
	goto y
dY:
	gi = 20
	goto dZ
dT:
	pN = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gk = pN
	goto dW
dU:
	gj = 20
	goto dV
c8:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto bn
	}
	pS = m.G11
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_GivenExceptionMatches(m, gs, pT)
	a = m.M
	if pU != 0 {
		goto d0
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gt
	f = c
	g = gt
	h = br
	i = d
	goto a
bn:
	ei = Fn7969(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	if ei == 0 {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	bP = ei
	goto da
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
db:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pY = m.G17
	if pX != pY {
		goto d1
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pZ != 1 {
		goto d2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ej = bQ & 32
	gD = int32(uint32(bQ)>>2) & 7
	if gD == 1 {
		goto d3
	}
	if gD != 2 {
		goto d4
	}
	if ej == 0 {
		goto d5
	}
	if bQ&64 != 0 {
		goto d6
	}
	gE = 28
d7:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+gE))))
	bR = p0
z:
	if bR == 46 {
		bS = gB
		goto s
	}
d2:
	bS = 0
	goto s
d1:
	gI = 0
	p8 = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gJ = Fn8148(m, p8)
	a = m.M
	if gJ < gI {
		aZ = gA
		a0 = gI
		goto d
	}
	bS = gJ
	goto s
d4:
	if ej == 0 {
		goto d8
	}
	if bQ&64 != 0 {
		goto d9
	}
	gG = 28
ea:
	gH = s + gG
eb:
	p7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	bR = p7
	goto z
d5:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	bR = p5
	goto z
d3:
	if ej == 0 {
		goto ec
	}
	if bQ&64 != 0 {
		goto ed
	}
	gF = 28
ee:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+gF))))
	bR = p1
	goto z
d6:
	gE = 20
	goto d7
ec:
	p2 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	bR = p3
	goto z
ed:
	gF = 20
	goto ee
d8:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	gH = p6
	goto eb
d9:
	gG = 20
	goto ea
dc:
	F = 0
	t = Fn8133(m, c, F, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	hk = 1543
	if t == F {
		f = c
		g = F
		h = hk
		i = d
		goto a
	}
	hl = 1
	qB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[41])))
	if t == hm {
		bY = hl
		goto A
	}
	qC = m.G5
	if t != qC {
		goto ef
	}
	bY = 0
A:
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bo:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if bY == hw {
		goto eg
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[39])))
	er = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[51])))
	qQ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, qP, er, qQ)
	a = m.M
	if cZ == hx {
		goto eh
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	goto a8
dd:
	qc = m.Env.PyObject_GetAttr(m, e, gN)
	a = m.M
	x = qc
	goto de
df:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto ej
	}
	qf = m.G11
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, gR, qg)
	a = m.M
	if qh == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	gS = Fn7969(m, ek)
	a = m.M
	if gS == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	ai = gS
	goto aZ
dg:
	ql = m.Env.PyObject_GetAttr(m, ai, gT)
	a = m.M
	W = ql
	goto dh
di:
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	el = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gX + 1
ek:
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cW
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	g1 = 2
	bU = cW
	bt = el
	g2 = b + 136
	goto dj
dk:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	en = 0
	cY = m.Env.PyObject_VectorcallMethod(m, qv, b+136, int32(-2147483646), en)
	a = m.M
	if cY == en {
		aZ = a1
		a0 = en
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto t
a2:
	g9 = 0
	qt = m.Env.PyList_Append(m, x, X)
	a = m.M
	if qt < g9 {
		aZ = a1
		a0 = g9
		goto d
	}
	goto t
dm:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto bq
	}
	qy = m.G11
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_GivenExceptionMatches(m, hi, qz)
	a = m.M
	if qA != 0 {
		goto em
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hj
	f = c
	g = hj
	h = 1539
	i = d
	goto a
bq:
	ep = Fn7969(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep != 0 {
		aA = ep
		goto do
	}
	f = c
	g = V
	h = 1539
	i = d
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
ef:
	qD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qE = m.G17
	if qD != qE {
		goto en
	}
	qF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qF != 1 {
		goto eo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eq = bW & 32
	hn = int32(uint32(bW)>>2) & 7
	if hn == 1 {
		goto ep
	}
	if hn != 2 {
		goto eq
	}
	if eq == 0 {
		goto er
	}
	if bW&64 != 0 {
		goto es
	}
	ho = 28
et:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(t+ho))))
	bX = qG
B:
	if bX == 92 {
		bY = hl
		goto A
	}
eo:
	bY = 0
	goto A
en:
	hs = 0
	qO = m.Env.PyObject_RichCompare(m, t, hm, int32(2))
	a = m.M
	ht = Fn8148(m, qO)
	a = m.M
	if ht < hs {
		aZ = hk
		a0 = hs
		goto d
	}
	bY = ht
	goto A
eq:
	if eq == 0 {
		goto eu
	}
	if bW&64 != 0 {
		goto ev
	}
	hq = 28
ew:
	hr = t + hq
ex:
	qN = *(*int32)(unsafe.Add(a, uint32(hr)))
	bX = qN
	goto B
er:
	qK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bX = qL
	goto B
ep:
	if eq == 0 {
		goto ey
	}
	if bW&64 != 0 {
		goto ez
	}
	hp = 28
eA:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(t+hp))))
	bX = qH
	goto B
es:
	ho = 20
	goto et
ey:
	qI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bX = qJ
	goto B
ez:
	hp = 20
	goto eA
eu:
	qM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hr = qM
	goto ex
ev:
	hq = 20
	goto ew
eg:
	if ga != 0 {
		hF = ef
		goto br
	}
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hD <= hE {
		hF = hE
		goto br
	}
	cP = c
	cQ = 0
	cR = 1551
	cS = hD
	cT = d
	goto v
eh:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto bs
	}
	qR = m.G11
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_GivenExceptionMatches(m, hA, qS)
	a = m.M
	if qT != 0 {
		goto eB
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hB
	f = c
	g = hB
	h = 1544
	i = d
	goto a
bs:
	hC = Fn7969(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hC
	if hC != 0 {
		goto a8
	}
	f = c
	g = F
	h = 1544
	i = d
	goto a
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
br:
	if hF == 0 {
		goto aq
	}
	aD = Fn8133(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	c0 = 1551
	if aD == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	qU = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[53])))
	qV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hH == 0 {
		goto eC
	}
	qW = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	G = qW
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	if G == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[54])))
	qZ = m.G5
	if bZ != qZ {
		goto eE
	}
	q0 = m.G5
	if G != q0 {
		goto C
	}
	b0 = 0
D:
	hN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hN {
		goto bu
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hO
	if hO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bu:
	if b0 == 0 {
		goto aq
	}
	ra = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[44])))
	rb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if hQ == 0 {
		goto eF
	}
	rc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	y = rc
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	a2 = 1552
	if y == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	hR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[39])))
	eu = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[45])))
	rf = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, re, eu, rf)
	a = m.M
	if b1 == 0 {
		goto eH
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		ak = b1
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hS + 1
	ak = b1
bv:
	rj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[46])))
	rk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if hW == 0 {
		goto eI
	}
	rl = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ak, hV)
	a = m.M
	Y = rl
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	if Y != 0 {
		goto eK
	}
	hX = 0
	ae = c
	af = e
	N = hX
	O = F
	aB = a2
	P = hX
	Q = ak
	ag = d
	goto c
aq:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	ey = rx
eL:
	a3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if a3 == 0 {
		goto eM
	}
	ry = m.G5
	if a3 != ry {
		goto eN
	}
eM:
	ik = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ik != 0 {
		ey = ik
		goto eL
	}
	ez = 0
	a4 = ez
	z = ez
	H = ez
eO:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = in
	io = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[39])))
	eB = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55])))
	rB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rA, eB, rB)
	a = m.M
	if b3 == in {
		goto eP
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ip {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ip + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	aF = b3
eR:
	rF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rG = m.G43
	if rF == rG {
		goto eS
	}
	b4 = aF
	iv = -2147483647
	bv = 0
	iw = ah
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	v = Fn7958(m, b4, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if bv == 0 {
		goto ar
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto ar
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bw:
	c6 = 0
	if v == c6 {
		eH = c6
		goto as
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rH = m.G21
	if iB == rH {
		goto eU
	}
	rI = m.G20
	if iB != rI {
		goto eV
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		b5 = iC
		goto bx
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iE {
		iF = iD
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iE + 1
	rJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = rJ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	eF = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iG {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = iG + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	eJ = c7
by:
	iM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a5 = eJ
at:
	if d == 0 {
		goto au
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto au
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bA
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	if z == i4 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto av
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if a4 == 0 {
		goto aw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i7 {
		goto aw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i8
	if i8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aw:
	eM = 0
	if H == eM {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	eN = 0
	if ja == eN {
		nq = eN
		nr = a5
		ns = c8
		goto bk
	}
	ax = c8
	bf = eN
	w = a5
	goto ak
eC:
	qX = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	G = qX
	goto eD
eY:
	q9 = m.Env.PyUnicode_Equal(m, G, bZ)
	a = m.M
	b0 = base.B2i32(q9 == 0)
	goto D
C:
	aj = m.Env.PyObject_RichCompare(m, G, bZ, int32(3))
	a = m.M
	if aj == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	q4 = m.G31
	if aj == q4 {
		goto bB
	}
	q5 = m.G30
	if aj == q5 {
		goto bB
	}
	q6 = m.G5
	if aj != q6 {
		goto eZ
	}
bB:
	q7 = m.G31
	et = base.B2i32(aj == q7)
e0:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	hM = 0
	if et < hM {
		aZ = c0
		a0 = hM
		goto d
	}
	b0 = et
	goto D
eE:
	es = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q1 = m.G35
	if es == q1 {
		goto C
	}
	q2 = m.G36
	if es != q2 {
		goto e1
	}
	if G != bZ {
		goto C
	}
	b0 = 0
	goto D
e1:
	q3 = m.G17
	if es != q3 {
		goto C
	}
	if G != bZ {
		goto eY
	}
	b0 = 0
	goto D
eZ:
	q8 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	et = q8
	goto e0
eF:
	rd = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	y = rd
	goto eG
eH:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto e2
	}
	rg = m.G11
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_GivenExceptionMatches(m, hT, rh)
	a = m.M
	if ri == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	hU = Fn7969(m, eu)
	a = m.M
	if hU == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	ak = hU
	goto bv
eI:
	rm = m.Env.PyObject_GetAttr(m, ak, hV)
	a = m.M
	Y = rm
	goto eJ
eK:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto bD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bD:
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G43
	if rn == ro {
		goto e3
	}
	bu = 0
	b2 = Y
	h4 = -2147483647
	h5 = ah
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rq
	Z = Fn7958(m, b2, h5, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	if bu == 0 {
		goto ax
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h6 {
		goto ax
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h7
	if h7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto bE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ew
	if Z == ew {
		f = c
		g = ew
		h = a2
		i = d
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rs = m.G20
	if rr != rs {
		goto e5
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ia <= c2 {
		goto bF
	}
	if c2 <= ia>>1 {
		goto bF
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ib + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c2 + 1
	rt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+c2<<2))) = Z
E:
	ig = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ig {
		goto bG
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ih
	if ih != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aq
e3:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h0 + 1
e7:
	h1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = h1 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto bI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	bu = ev
	b2 = c1
	h4 = 2
	h5 = b + 136
	goto e4
e5:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ex = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rw, b+136, int32(-2147483646), ex)
	a = m.M
	if c3 == ex {
		f = c
		g = ex
		h = a2
		i = d
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto E
bF:
	ic = 0
	ru = m.Env.PyList_Append(m, y, Z)
	a = m.M
	if ru < ic {
		f = c
		g = ic
		h = a2
		i = d
		goto a
	}
	goto E
eN:
	il = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < il {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = il + 1
e9:
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	im = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < im {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = im + 1
fa:
	rz = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	a4 = a3
	z = eA
	H = rz
	goto eO
eP:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bJ
	}
	rC = m.G11
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, iq, rD)
	a = m.M
	if rE != 0 {
		goto fb
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	T = eC
	U = eC
	goto e
bJ:
	eD = Fn7969(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = 0
	if eD == eE {
		T = eE
		U = eE
		goto e
	}
	aF = eD
	goto eR
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eS:
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ir {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ir + 1
fc:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < is {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = is + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	it = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < it {
		goto bK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iu
	if iu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bK:
	b4 = c5
	iv = 2
	bv = c4
	iw = b + 136
	goto eT
eV:
	iO = 0
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == iO {
		T = iO
		U = c6
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bL:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eK
	rR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(rR)+112))
	al = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if al == eK {
		iS = eK
		goto fe
	}
	iR = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iR
	if iR != 0 {
		goto ff
	}
	iS = 1
fe:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iT {
		goto bM
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	if iU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	iV = 0
	rS = Fn8220(m)
	a = m.M
	if rS != 0 {
		T = iV
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iS
	iW = m.G1
	if al != 0 {
		goto fg
	}
	iX = 24710
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iW + iX
	rT = m.G25
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, iW+49421, b+96)
	a = m.M
	T = iV
	U = al
	goto e
fi:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	iK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iK {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iK + 1
fj:
	eI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eI
	iL = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iL {
		eJ = b6
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL + 1
	eJ = b6
	goto by
as:
	T = 0
	U = eH
	goto e
bx:
	if b5 < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rK = m.G1
	rL = m.G25
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_Format(m, rM, rK+98363, b+64)
	a = m.M
	T = 0
	U = c6
	goto e
eU:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto fi
	}
	b5 = iH
	goto bx
fk:
	eG = 0
	if b5 < eG {
		eH = eG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	iI = m.G1
	if b5 == 1 {
		goto fl
	}
	iJ = 24710
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	rO = m.G25
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, iI+49421, b+80)
	a = m.M
	eH = eG
	goto as
fl:
	iJ = 98896
	goto fm
ff:
	rW = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	rX = Fn8223(m, rW, 2)
	a = m.M
	if 0 <= rX {
		goto fn
	}
	T = I
	U = al
	goto e
fg:
	iX = 98896
	goto fh
fn:
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		a5 = al
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		a5 = al
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	a5 = al
	goto at
bm:
	if jd != 0 {
		goto fo
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[45])))
	aG = Fn7955(m, rZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	da = 1563
	if aG == c9 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	r0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[50])))
	r1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jf == 0 {
		goto fp
	}
	r2 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aG, je)
	a = m.M
	R = r2
fq:
	if R == 0 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bN:
	r4 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[57])))
	ji = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ji {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ji + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = db
	eO = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[58])))
	b7 = m.Env.PyObject_VectorcallMethod(m, r6, b+136, int32(-2147483646), eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn7932(m, db)
	a = m.M
	if b7 != 0 {
		goto fs
	}
	j = R
	k = eO
	l = 1564
	goto b
fo:
	ca = 0
	aH = Fn8133(m, e, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	df = 1565
	if aH == ca {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	sh = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[53])))
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if jx == 0 {
		goto ft
	}
	sj = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aH, jw)
	a = m.M
	A = sj
fu:
	if A == 0 {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto bO
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sl = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[54])))
	sm = m.G5
	if cb != sm {
		goto fv
	}
	sn = m.G5
	if A != sn {
		goto F
	}
	cc = 1
G:
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bP
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	if cc != 0 {
		goto bQ
	}
	bx = 0
	dg = 1566
	aI = Fn8133(m, e, bx, bx)
	a = m.M
	if aI == bx {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[53])))
	sy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if jG == 0 {
		goto fw
	}
	sz = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, aI, jF)
	a = m.M
	J = sz
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == 0 {
		j = aI
		k = bx
		l = dg
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto bR
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	sB = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[59])))
	sC = m.G5
	if cd != sC {
		goto fy
	}
	sD = m.G5
	if J != sD {
		goto H
	}
	ce = 1
I:
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto bS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	if ce == eX {
		goto h
	}
	jO = m.Env.PyObject_Size(m, e)
	a = m.M
	if jO != -1 {
		goto fz
	}
	f = c
	g = eX
	h = 1567
	i = d
	goto a
fp:
	r3 = m.Env.PyObject_GetAttr(m, aG, je)
	a = m.M
	R = r3
	goto fq
fs:
	jj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	r7 = m.G17
	if jj == r7 {
		goto fA
	}
	r8 = m.G5
	if b7 != r8 {
		jk = m.G1
		r9 = *(*int32)(unsafe.Add(a, uint32(jj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = jk + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r9
		sa = m.G10
		sb = *(*int32)(unsafe.Add(a, uint32(sa)))
		sc = m.Env.PyErr_Format(m, sb, jk+24481, b)
		a = m.M
		j = R
		k = eO
		l = 1564
		goto b
	}
fA:
	sd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	se = m.G43
	if sd == se {
		goto fB
	}
	dc = 0
	a6 = R
	dd = -2147483647
	de = ah
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	sf = Fn7958(m, a6, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn7932(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jp {
		goto bT
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jq
	if jq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bT:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < js {
		goto bU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jt
	if jt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		f = c
		g = jr
		h = da
		i = d
		goto a
	}
	eS = 0
	Fn8001(m, b9, eS, eS)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ju {
		goto bV
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jv
	if jv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f = c
	g = eS
	h = da
	i = d
	goto a
fB:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jl {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jl + 1
fC:
	jm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jm {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm + 1
fD:
	eP = 2
	eQ = b + 136
	jn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jn {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jo
	if jo != 0 {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dc = bw
	a6 = b8
	dd = eP
	de = eQ
	goto ay
ft:
	sk = m.Env.PyObject_GetAttr(m, aH, jw)
	a = m.M
	A = sk
	goto fu
i:
	j = bA
	k = 0
	l = bB
	goto b
fE:
	sw = m.Env.PyUnicode_Equal(m, A, cb)
	a = m.M
	cc = base.B2i32(sw != 0)
	goto G
F:
	am = m.Env.PyObject_RichCompare(m, A, cb, int32(2))
	a = m.M
	if am == 0 {
		bA = A
		bB = df
		goto i
	}
	sr = m.G31
	if am == sr {
		goto bW
	}
	ss = m.G30
	if am == ss {
		goto bW
	}
	st = m.G5
	if am != st {
		goto fF
	}
bW:
	su = m.G31
	eU = base.B2i32(am == su)
fG:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto bX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	jC = 0
	if eU < jC {
		j = A
		k = jC
		l = df
		goto b
	}
	cc = eU
	goto G
fv:
	eT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G35
	if eT == so {
		goto F
	}
	sp = m.G36
	if eT != sp {
		goto fH
	}
	if A != cb {
		goto F
	}
	cc = 1
	goto G
fH:
	sq = m.G17
	if eT != sq {
		goto F
	}
	if A != cb {
		goto fE
	}
	cc = 1
	goto G
fF:
	sv = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	eU = sv
	goto fG
bY:
	f = c
	g = 0
	h = lC
	i = d
	goto a
h:
	aK = Fn8133(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	e5 = 0
	dp = 1571
	if aK == e5 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	tr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[53])))
	ts = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ts)+72))
	if kt == 0 {
		goto fI
	}
	tt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aK, ks)
	a = m.M
	C = tt
fJ:
	if C == 0 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bZ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	tv = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[54])))
	tw = m.G5
	if cj != tw {
		goto fK
	}
	tx = m.G5
	if C != tx {
		goto J
	}
	ck = 1
K:
	kz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kz {
		goto b0
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kA
	if kA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b0:
	if ck != 0 {
		goto b1
	}
	dq = 0
	dr = 1572
	aL = Fn8133(m, e, -1, 1)
	a = m.M
	if aL == dq {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tH = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[53])))
	tI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if kC == 0 {
		goto fL
	}
	tJ = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aL, kB)
	a = m.M
	K = tJ
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	if K == 0 {
		j = aL
		k = dq
		l = dr
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b2:
	tL = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[59])))
	tM = m.G5
	if cl != tM {
		goto fN
	}
	tN = m.G5
	if K != tN {
		goto L
	}
	cm = 1
M:
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		goto b3
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	if cm == cn {
		goto j
	}
	kK = m.Env.PyObject_Size(m, e)
	a = m.M
	if kK != -1 {
		goto fO
	}
	f = c
	g = cn
	h = 1573
	i = d
	goto a
bQ:
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[44])))
	s4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if jZ == 0 {
		goto fP
	}
	s5 = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, e, jY)
	a = m.M
	o = s5
fQ:
	a7 = 1569
	if o == 0 {
		lC = a7
		goto bY
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j0
	j1 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[39])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[45])))
	s8 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, s7, e0, s8)
	a = m.M
	if ch == j0 {
		goto fR
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j2 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	a8 = ch
fT:
	tc = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[46])))
	td = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if j6 == 0 {
		goto fU
	}
	te = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, a8, j5)
	a = m.M
	ap = te
fV:
	if ap == 0 {
		bA = o
		bB = a7
		goto i
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j7 {
		goto b4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j8
	if j8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b4:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j9
	tg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	th = m.G43
	if tg == th {
		goto fW
	}
	dj = j9
	a9 = ap
	dk = -2147483647
	dl = ah
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tj
	tk = Fn7958(m, a9, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tk
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto aA
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aA:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kh {
		goto b5
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ki
	if ki != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b5:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		j = o
		k = kg
		l = a7
		goto b
	}
	tl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tm = m.G20
	if tl != tm {
		goto fX
	}
	kj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kj <= dn {
		goto b6
	}
	if dn <= kj>>1 {
		goto b6
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dn + 1
	tn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+dn<<2))) = aq
N:
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
fw:
	sA = m.Env.PyObject_GetAttr(m, aI, jF)
	a = m.M
	J = sA
	goto fx
fZ:
	sM = m.Env.PyUnicode_Equal(m, J, cd)
	a = m.M
	ce = base.B2i32(sM != 0)
	goto I
H:
	an = m.Env.PyObject_RichCompare(m, J, cd, int32(2))
	a = m.M
	if an == 0 {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sH = m.G31
	if an == sH {
		goto b8
	}
	sI = m.G30
	if an == sI {
		goto b8
	}
	sJ = m.G5
	if an != sJ {
		goto f0
	}
b8:
	sK = m.G31
	eW = base.B2i32(an == sK)
f1:
	jJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jJ {
		goto b9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jK
	if jK != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b9:
	jL = 0
	if eW < jL {
		f = c
		g = jL
		h = dg
		i = d
		goto a
	}
	ce = eW
	goto I
fy:
	eV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sE = m.G35
	if eV == sE {
		goto H
	}
	sF = m.G36
	if eV != sF {
		goto f2
	}
	if J != cd {
		goto H
	}
	ce = 1
	goto I
f2:
	sG = m.G17
	if eV != sG {
		goto H
	}
	if J != cd {
		goto fZ
	}
	ce = 1
	goto I
f0:
	sL = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	eW = sL
	goto f1
fz:
	if jO < 2 {
		goto h
	}
	dh = 0
	aJ = Fn8133(m, e, 1, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	di = 1568
	if aJ == dh {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	sN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[53])))
	sO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if jQ == 0 {
		goto f3
	}
	sP = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, aJ, jP)
	a = m.M
	B = sP
f4:
	if B == 0 {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto ca
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sR = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[54])))
	sS = m.G5
	if cf != sS {
		goto f5
	}
	sT = m.G5
	if B != sT {
		goto O
	}
	cg = 1
P:
	jW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jW {
		goto cb
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jX
	if jX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	if cg == 0 {
		goto h
	}
	goto bQ
f3:
	sQ = m.Env.PyObject_GetAttr(m, aJ, jP)
	a = m.M
	B = sQ
	goto f4
f6:
	s2 = m.Env.PyUnicode_Equal(m, B, cf)
	a = m.M
	cg = base.B2i32(s2 != 0)
	goto P
O:
	ao = m.Env.PyObject_RichCompare(m, B, cf, int32(2))
	a = m.M
	if ao == 0 {
		bA = B
		bB = di
		goto i
	}
	sX = m.G31
	if ao == sX {
		goto cc
	}
	sY = m.G30
	if ao == sY {
		goto cc
	}
	sZ = m.G5
	if ao != sZ {
		goto f7
	}
cc:
	s0 = m.G31
	eZ = base.B2i32(ao == s0)
f8:
	jT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jT {
		goto cd
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jU
	if jU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	jV = 0
	if eZ < jV {
		j = B
		k = jV
		l = di
		goto b
	}
	cg = eZ
	goto P
f5:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sU = m.G35
	if eY == sU {
		goto O
	}
	sV = m.G36
	if eY != sV {
		goto f9
	}
	if B != cf {
		goto O
	}
	cg = 1
	goto P
f9:
	sW = m.G17
	if eY != sW {
		goto O
	}
	if B != cf {
		goto f6
	}
	cg = 1
	goto P
f7:
	s1 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eZ = s1
	goto f8
fP:
	s6 = m.Env.PyObject_GetAttr(m, e, jY)
	a = m.M
	o = s6
	goto fQ
fR:
	j3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j3 == 0 {
		goto ce
	}
	s9 = m.G11
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_GivenExceptionMatches(m, j3, ta)
	a = m.M
	if tb != 0 {
		goto ga
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j4
	j = o
	k = j4
	l = a7
	goto b
ce:
	e1 = Fn7969(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e1
	if e1 == 0 {
		bA = o
		bB = a7
		goto i
	}
	a8 = e1
	goto fT
ga:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
fU:
	tf = m.Env.PyObject_GetAttr(m, a8, j5)
	a = m.M
	ap = tf
	goto fV
fW:
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ka {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ka + 1
gb:
	kb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kb {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb + 1
gc:
	e2 = 2
	e3 = b + 136
	kc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kc {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kd
	if kd != 0 {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	dj = by
	a9 = ci
	dk = e2
	dl = e3
	goto az
fX:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	e4 = 0
	do = m.Env.PyObject_VectorcallMethod(m, tq, b+136, int32(-2147483646), e4)
	a = m.M
	if do == e4 {
		j = o
		k = e4
		l = a7
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto N
b6:
	kl = 0
	to = m.Env.PyList_Append(m, o, aq)
	a = m.M
	if to < kl {
		j = o
		k = kl
		l = a7
		goto b
	}
	goto N
fI:
	tu = m.Env.PyObject_GetAttr(m, aK, ks)
	a = m.M
	C = tu
	goto fJ
gd:
	tG = m.Env.PyUnicode_Equal(m, C, cj)
	a = m.M
	ck = base.B2i32(tG != 0)
	goto K
J:
	ar = m.Env.PyObject_RichCompare(m, C, cj, int32(2))
	a = m.M
	if ar == 0 {
		bA = C
		bB = dp
		goto i
	}
	tB = m.G31
	if ar == tB {
		goto cf
	}
	tC = m.G30
	if ar == tC {
		goto cf
	}
	tD = m.G5
	if ar != tD {
		goto ge
	}
cf:
	tE = m.G31
	e7 = base.B2i32(ar == tE)
gf:
	kw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kw {
		goto cg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kx
	if kx != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cg:
	ky = 0
	if e7 < ky {
		j = C
		k = ky
		l = dp
		goto b
	}
	ck = e7
	goto K
fK:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ty = m.G35
	if e6 == ty {
		goto J
	}
	tz = m.G36
	if e6 != tz {
		goto gg
	}
	if C != cj {
		goto J
	}
	ck = 1
	goto K
gg:
	tA = m.G17
	if e6 != tA {
		goto J
	}
	if C != cj {
		goto gd
	}
	ck = 1
	goto K
ge:
	tF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	e7 = tF
	goto gf
j:
	uA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[44])))
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if ln == 0 {
		goto gh
	}
	uC = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, e, lm)
	a = m.M
	S = uC
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	lo = 1577
	if S == 0 {
		lC = lo
		goto bY
	}
	uE = m.G31
	if S == uE {
		goto ch
	}
	uF = m.G30
	if S == uF {
		goto ch
	}
	uG = m.G5
	if S != uG {
		goto gj
	}
ch:
	uH = m.G31
	lr = base.B2i32(S == uH)
gk:
	ls = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ls {
		goto ci
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lt
	if lt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	if lr == fi {
		goto cj
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[61])))
	lw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[53])))
	uI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(uI)+76))
	if lx == 0 {
		goto gl
	}
	uJ = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, e, lw, lv)
	a = m.M
	ly = uJ
gm:
	lz = 0
	if lz <= ly {
		goto cj
	}
	f = c
	g = lz
	h = 1578
	i = d
	goto a
b1:
	ud = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[44])))
	ue = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if kV == 0 {
		goto gn
	}
	uf = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	p = uf
gp:
	dt = 0
	ba = 1575
	if p == dt {
		f = c
		g = dt
		h = ba
		i = d
		goto a
	}
	kW = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[39])))
	fc = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[45])))
	ui = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, uh, fc, ui)
	a = m.M
	if cq == 0 {
		goto gq
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kX + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cq
	bb = cq
gs:
	um = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[46])))
	un = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(un)+72))
	if k1 == 0 {
		goto gt
	}
	uo = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, bb, k0)
	a = m.M
	aa = uo
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	if aa == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ck:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k4
	uq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ur = m.G43
	if uq == ur {
		goto gv
	}
	aN = k4
	du = -2147483647
	bc = aa
	dv = ah
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ut
	ab = Fn7958(m, bc, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	if aN == 0 {
		goto aC
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k9 {
		goto aC
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = la
	if la != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	lb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lb {
		goto cl
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lc
	if lc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cl:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	if ab == fg {
		j = p
		k = fg
		l = ba
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uv = m.G20
	if uu != uv {
		goto gw
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ld <= dw {
		goto cm
	}
	if dw <= ld>>1 {
		goto cm
	}
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = le + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dw + 1
	uw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dw<<2))) = ab
Q:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cn:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lk {
		goto j
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ll
	if ll != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
fL:
	tK = m.Env.PyObject_GetAttr(m, aL, kB)
	a = m.M
	K = tK
	goto fM
gy:
	tW = m.Env.PyUnicode_Equal(m, K, cl)
	a = m.M
	cm = base.B2i32(tW != 0)
	goto M
L:
	as = m.Env.PyObject_RichCompare(m, K, cl, int32(2))
	a = m.M
	if as == 0 {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tR = m.G31
	if as == tR {
		goto co
	}
	tS = m.G30
	if as == tS {
		goto co
	}
	tT = m.G5
	if as != tT {
		goto gz
	}
co:
	tU = m.G31
	e9 = base.B2i32(as == tU)
gA:
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto cp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cp:
	kH = 0
	if e9 < kH {
		f = c
		g = kH
		h = dr
		i = d
		goto a
	}
	cm = e9
	goto M
fN:
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	tO = m.G35
	if e8 == tO {
		goto L
	}
	tP = m.G36
	if e8 != tP {
		goto gB
	}
	if K != cl {
		goto L
	}
	cm = 1
	goto M
gB:
	tQ = m.G17
	if e8 != tQ {
		goto L
	}
	if K != cl {
		goto gy
	}
	cm = 1
	goto M
gz:
	tV = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e9 = tV
	goto gA
fO:
	if kK < 2 {
		goto j
	}
	aM = Fn8133(m, e, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ds = 1574
	if aM == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	tX = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[53])))
	tY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kM == 0 {
		goto gC
	}
	tZ = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aM, kL)
	a = m.M
	D = tZ
gD:
	if D == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kN {
		goto cq
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kO
	if kO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t1 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[54])))
	t2 = m.G5
	if co != t2 {
		goto gE
	}
	t3 = m.G5
	if D != t3 {
		goto R
	}
	cp = 1
S:
	kS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kS {
		goto cr
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kT
	if kT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cr:
	if cp == 0 {
		goto j
	}
	goto b1
gC:
	t0 = m.Env.PyObject_GetAttr(m, aM, kL)
	a = m.M
	D = t0
	goto gD
gF:
	uc = m.Env.PyUnicode_Equal(m, D, co)
	a = m.M
	cp = base.B2i32(uc != 0)
	goto S
R:
	at = m.Env.PyObject_RichCompare(m, D, co, int32(2))
	a = m.M
	if at == 0 {
		bA = D
		bB = ds
		goto i
	}
	t7 = m.G31
	if at == t7 {
		goto cs
	}
	t8 = m.G30
	if at == t8 {
		goto cs
	}
	t9 = m.G5
	if at != t9 {
		goto gG
	}
cs:
	ua = m.G31
	fb = base.B2i32(at == ua)
gH:
	kP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kP {
		goto ct
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kQ
	if kQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ct:
	kR = 0
	if fb < kR {
		j = D
		k = kR
		l = ds
		goto b
	}
	cp = fb
	goto S
gE:
	fa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t4 = m.G35
	if fa == t4 {
		goto R
	}
	t5 = m.G36
	if fa != t5 {
		goto gI
	}
	if D != co {
		goto R
	}
	cp = 1
	goto S
gI:
	t6 = m.G17
	if fa != t6 {
		goto R
	}
	if D != co {
		goto gF
	}
	cp = 1
	goto S
gG:
	ub = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	fb = ub
	goto gH
gn:
	ug = m.Env.PyObject_GetAttr(m, e, kU)
	a = m.M
	p = ug
	goto gp
gq:
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto cu
	}
	uj = m.G11
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kY, uk)
	a = m.M
	if ul != 0 {
		goto gJ
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kZ
	j = p
	k = kZ
	l = ba
	goto b
cu:
	fd = Fn7969(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	if fd == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	bb = fd
	goto gs
gJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
gt:
	up = m.Env.PyObject_GetAttr(m, bb, k0)
	a = m.M
	aa = up
	goto gu
gv:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k5 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k5 + 1
gK:
	k6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k6 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k6 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	fe = 2
	ff = b + 136
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k7 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k8
	if k8 != 0 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aN = cr
	du = fe
	bc = bz
	dv = ff
	goto aB
gw:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	fh = 0
	dx = m.Env.PyObject_VectorcallMethod(m, uz, b+136, int32(-2147483646), fh)
	a = m.M
	if dx == fh {
		j = p
		k = fh
		l = ba
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lg {
		goto Q
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lh
	if lh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto Q
cm:
	lf = 0
	ux = m.Env.PyList_Append(m, p, ab)
	a = m.M
	if ux < lf {
		j = p
		k = lf
		l = ba
		goto b
	}
	goto Q
gh:
	uD = m.Env.PyObject_GetAttr(m, e, lm)
	a = m.M
	S = uD
	goto gi
gj:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if lq < lp {
		f = c
		g = lp
		h = lo
		i = d
		goto a
	}
	lr = lq
	goto gk
cj:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	if dy != 0 {
		goto gM
	}
	cP = c
	cQ = 0
	cR = 1579
	cS = fi
	cT = d
	goto v
gl:
	uK = m.Env.PyObject_SetAttr(m, e, lw, lv)
	a = m.M
	ly = uK
	goto gm
gM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lA {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lA + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = e
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lB {
		fj = dy
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lB + 1
	uL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fj = uL
gO:
	*(*int32)(unsafe.Add(a, uint32(fj)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	d5 = c
	d6 = e
	d7 = fj
	d8 = d
	goto c3
dH:
	bC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lM + 1
gP:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	if bD == 0 {
		au = 0
		q = bC
		goto ap
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lN {
		au = bD
		q = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lN + 1
	au = bD
	q = bC
	goto ap
dI:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto gQ
	}
	uO = m.G11
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_GivenExceptionMatches(m, lQ, uP)
	a = m.M
	if uQ == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	lR = Fn7969(m, fl)
	a = m.M
	if lR == 0 {
		goto bd
	}
	av = lR
	goto bl
dJ:
	uU = m.Env.PyObject_GetAttr(m, av, lS)
	a = m.M
	u = uU
	goto dK
n:
	if d == 0 {
		goto aD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		goto aD
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	if m7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cv:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dI == 0 {
		goto aE
	}
	na = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < na {
		goto aE
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nb
	if nb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aE:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nc
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dJ == nc {
		goto aF
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nd {
		goto aF
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ne
	if ne != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aF:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nf
	dK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dK == nf {
		goto aG
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ng {
		goto aG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nh
	if nh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aG:
	ni = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = a4
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nj
	if dL == nj {
		goto aH
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nk {
		goto aH
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nl
	if nl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aH:
	if z == 0 {
		goto aI
	}
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nm {
		goto aI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	if nn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if H == 0 {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = np
	if np != 0 {
		ax = aS
		bf = E
		w = aR
		goto ak
	}
	nq = E
	nr = aR
	ns = aS
	goto bk
cw:
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
	aR = m4
	aS = m5
	goto n
gR:
	mY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mY {
		goto cx
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mZ
	if mZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cx:
	vA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	aQ = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if aQ != 0 {
		goto gS
	}
	nz = 0
	goto bh
dL:
	lU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lU {
		goto cy
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lV
	if lV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cy:
	if q == u {
		dC = 1
		goto aJ
	}
	uV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+84))
	if -1 < uW {
		goto aK
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if uX&64 == 0 {
		goto aK
	}
	uY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(uY)+84))
	if -1 < lW {
		goto cz
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if uZ&64 == 0 {
		goto cz
	}
	lX = 1
	if q == u {
		ct = lX
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if fm == 0 {
		goto gT
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if 1 <= lY {
		goto gU
	}
	l3 = 0
gV:
	dC = l3
aJ:
	mb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mb {
		goto cA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mc
	if mc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cA:
	if aO == 0 {
		goto cB
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if u8 == au {
		goto cB
	}
	u9 = m.Env.PyException_SetTraceback(m, aO, au)
	a = m.M
cB:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = aO
	if dD == 0 {
		goto aL
	}
	md = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < md {
		goto aL
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = me
	if me != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aL:
	if q == 0 {
		goto aM
	}
	mf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mf {
		goto aM
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mg
	if mg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if au == 0 {
		goto aN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mh {
		goto aN
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mi
	if mi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	if dC != 0 {
		goto gW
	}
	bg = dE
	bh = 1555
	bi = 0
	goto g
aK:
	u7 = m.Env.PyErr_GivenExceptionMatches(m, q, u)
	a = m.M
	dC = u7
	goto aJ
cz:
	if lW&67108864 == 0 {
		goto aK
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fq {
		goto gX
	}
	fw = 0
cC:
	dC = fw
	goto aJ
o:
	l3 = ct
	goto gV
gT:
	fp = q
gY:
	if fp == 0 {
		goto gZ
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if l2 != u {
		fp = l2
		goto gY
	}
	ct = lX
	goto o
gU:
	fn = fm + 16
	fo = lY + -1
g0:
	lZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	l1 = base.B2i32(lZ == u)
	if lZ == u {
		ct = l1
		goto o
	}
	if fo != 0 {
		fn = fn + 4
		fo = fo + -1
		goto g0
	}
	ct = l1
	goto o
gZ:
	u0 = m.G14
	ct = base.B2i32(u == u0)
	goto o
gX:
	fr = u + 16
	l4 = fq
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if q == u1 {
		goto g2
	}
	l5 = l4 + -1
	if l5 != 0 {
		fr = fr + 4
		l4 = l5
		goto g1
	}
	fs = 0
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(u+16+fs<<2)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < u3 {
		goto p
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if u4&64 == 0 {
		goto p
	}
	dB = 1
	if q == bE {
		cu = dB
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ft == 0 {
		goto g4
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if l6 < 1 {
		goto p
	}
	fu = ft + 16
	l7 = l6
g5:
	u5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if u5 == bE {
		cu = dB
		goto q
	}
	l8 = l7 + -1
	if l8 == 0 {
		goto p
	}
	fu = fu + 4
	l7 = l8
	goto g5
g2:
	fw = 1
	goto cC
q:
	fw = cu
	goto cC
g6:
	cu = 0
	goto q
p:
	ma = fs + 1
	if ma != fq {
		fs = ma
		goto g3
	}
	goto g6
g4:
	fv = q
g7:
	if fv == 0 {
		goto g8
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if l9 != bE {
		fv = l9
		goto g7
	}
	cu = dB
	goto q
g8:
	u6 = m.G14
	if bE == u6 {
		cu = dB
		goto q
	}
	goto p
gW:
	mj = m.G1
	Fn7966(m, mj+9162, 1555, mj+1698)
	a = m.M
	Fn8126(m, aE, b+152, b+156, b+148)
	a = m.M
	cv = 0
	fx = 1558
	bd = Fn8133(m, c, cv, cv)
	a = m.M
	if bd == cv {
		nH = cv
		nI = fx
		goto be
	}
	mk = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[39])))
	fy = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[63])))
	vb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, va, fy, vb)
	a = m.M
	if cw == 0 {
		goto g9
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ml {
		be = cw
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ml + 1
	be = cw
cD:
	mo = 0
	mp = m.Env.PySequence_Contains(m, be, bd)
	a = m.M
	if mo <= mp {
		goto ha
	}
	aT = be
	aU = mo
	aV = fx
	aW = 0
	aX = bd
	goto l
g9:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto hb
	}
	vc = m.G11
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, mm, vd)
	a = m.M
	if ve == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	mn = Fn7969(m, fy)
	a = m.M
	if mn == 0 {
		goto bf
	}
	be = mn
	goto cD
ha:
	mq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mq {
		goto cE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mr
	if mr != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cE:
	ms = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ms {
		goto cF
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mt
	if mt != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cF:
	if mp == 0 {
		vf = m.Env.PyThreadState_Get(m)
		a = m.M
		vg = *(*int32)(unsafe.Add(a, uint32(b)+152))
		vh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		vi = *(*int32)(unsafe.Add(a, uint32(b)+148))
		Fn7991(m, vf, vg, vh, vi)
		a = m.M
		cx = 0
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
		bg = cx
		bh = 1559
		bi = cx
		goto g
	}
	mu = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[39])))
	fz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[64])))
	vk = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, vj, fz, vk)
	a = m.M
	if cy == 0 {
		goto hc
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mv {
		aw = cy
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mv + 1
	aw = cy
cG:
	vo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	vp = m.G43
	if vo == vp {
		goto hd
	}
	mC = -2147483647
	cz = aw
	bF = 0
	mD = ah
he:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	n = Fn7958(m, cz, mD, mC)
	a = m.M
	if bF == 0 {
		goto aO
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mE {
		goto aO
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mF
	if mF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	mG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mG {
		goto cH
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mH
	if mH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cH:
	dF = 0
	aP = 1560
	if n == dF {
		nH = dF
		nI = aP
		goto be
	}
	mI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vq = m.G21
	if mI == vq {
		goto hf
	}
	vr = m.G20
	if mI != vr {
		goto hg
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != 2 {
		cA = mJ
		goto cI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mL {
		mM = mK
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mM = vs
hh:
	fC = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if mN <= 1073741823 {
		mT = mN
		mU = dG
		fF = fC
		goto cJ
	}
	cB = dG
	cC = fC
cK:
	mV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mV {
		aR = cB
		aS = cC
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mW
	if mW == 0 {
		m3 = n
		m4 = cB
		m5 = cC
		goto cw
	}
	aR = cB
	aS = cC
	goto n
hc:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto hi
	}
	vl = m.G11
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, mw, vm)
	a = m.M
	if vn == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hi:
	mx = Fn7969(m, fz)
	a = m.M
	if mx == 0 {
		goto bg
	}
	aw = mx
	goto cG
hd:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	my = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < my {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = my + 1
hj:
	mz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mz {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = mz + 1
hk:
	mA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mA {
		goto cL
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mB
	if mB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cL:
	mC = 2
	cz = fA
	bF = fB
	mD = b + 136
	goto he
hg:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L != 0 {
		goto gR
	}
	cD = n
	cE = dF
	cF = aP
	goto x
cJ:
	*(*int32)(unsafe.Add(a, uint32(fF))) = mT + 1
	cB = mU
	cC = fF
	goto cK
hl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mR {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mR + 1
hm:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741824 <= mS {
		cB = dH
		cC = fE
		goto cK
	}
	mT = mS
	mU = dH
	fF = fE
	goto cJ
cI:
	if cA < 3 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	vt = m.G1
	vu = m.G25
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+98363, b+16)
	a = m.M
	cD = n
	cE = dF
	cF = aP
	goto x
hf:
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mO == 2 {
		goto hl
	}
	cA = mO
	goto cI
hn:
	fD = 0
	if cA < fD {
		cD = n
		cE = fD
		cF = aP
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	mP = m.G1
	if cA == 1 {
		goto ho
	}
	mQ = 24710
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP + mQ
	vx = m.G25
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, mP+49421, b+32)
	a = m.M
	cD = n
	cE = fD
	cF = aP
	goto x
ho:
	mQ = 98896
	goto hp
gS:
	cG = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cG == 0 {
		nz = 1
		goto bh
	}
	m0 = 0
	vB = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	vC = Fn8223(m, vB, 2)
	a = m.M
	if !(m0 <= vC) {
		aT = m0
		aU = L
		aV = aP
		aW = aQ
		aX = cG
		goto l
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m1 {
		aR = aQ
		aS = cG
		goto n
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m2
	if m2 != 0 {
		aR = aQ
		aS = cG
		goto n
	}
	m3 = L
	m4 = aQ
	m5 = cG
	goto cw
dF:
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nw = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vI, b+136, int32(-2147483646), nw)
	a = m.M
	if dN != 0 {
		goto hq
	}
	f = ax
	g = nw
	h = 1561
	i = w
	goto a
bj:
	nv = 0
	vG = m.Env.PyList_Append(m, e, w)
	a = m.M
	if nv <= vG {
		c = ax
		E = bf
		d = w
		goto f
	}
	f = ax
	g = nv
	h = 1561
	i = w
	goto a
hq:
	nx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nx {
		c = ax
		E = bf
		d = w
		goto f
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ny
	if ny != 0 {
		c = ax
		E = bf
		d = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	c = ax
	E = bf
	d = w
	goto f
dD:
	nE = 98896
	goto dE
dx:
	dR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = nS + 1
hr:
	nT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nT {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = nT + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	nU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nU {
		goto cM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nV
	if nV != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cM:
	nW = 3
	bG = dR
	cL = dS
	nX = b + 136
	goto dy
dz:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fH = 0
	dU = m.Env.PyObject_VectorcallMethod(m, vX, b+136, int32(-2147483646), fH)
	a = m.M
	if dU == fH {
		aZ = dQ
		a0 = fH
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < n7 {
		goto w
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = n8
	if n8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto w
bb:
	n6 = 0
	vV = m.Env.PyList_Append(m, e, ac)
	a = m.M
	if vV < n6 {
		aZ = dQ
		a0 = n6
		goto d
	}
	goto w
dC:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[65])))
	dV = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, c, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if dV == 0 {
		f = c
		g = bk
		h = 1546
		i = d
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < og {
		goto cN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oh
	if oh != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cN:
	v5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[44])))
	v6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if oj == 0 {
		goto ht
	}
	v7 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	fI = v7
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		bn = bk
		goto k
	}
	ok = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[39])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[45])))
	wa = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, v9, fJ, wa)
	a = m.M
	if cM == 0 {
		goto hv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ol {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ol + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	bl = cM
hx:
	we = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[46])))
	wf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	op = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if op == 0 {
		goto hy
	}
	wg = m.T0[op].(func(*base.Module, int32, int32) int32)(m, bl, oo)
	a = m.M
	ay = wg
hz:
	if ay == 0 {
		bn = bk
		goto k
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oq {
		goto cO
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = or
	if or != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cO:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = os
	wi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	wj = m.G43
	if wi == wj {
		goto hA
	}
	aY = os
	bm = ay
	dW = -2147483647
	dX = ah
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wl
	wm = Fn7958(m, bm, dX, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wm
	if aY == 0 {
		goto aQ
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	oz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oz {
		goto cP
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oA
	if oA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if az != 0 {
		goto hB
	}
	bn = 0
k:
	fO = 0
	ae = dV
	af = e
	N = fO
	O = bn
	aB = 1547
	P = fO
	Q = fO
	ag = d
	goto c
ht:
	v8 = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	fI = v8
	goto hu
hv:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cQ
	}
	wb = m.G11
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_GivenExceptionMatches(m, om, wc)
	a = m.M
	if wd != 0 {
		goto hC
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = on
	bn = on
	goto k
cQ:
	fK = Fn7969(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fK
	if fK == 0 {
		bn = bk
		goto k
	}
	bl = fK
	goto hx
hC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hy:
	wh = m.Env.PyObject_GetAttr(m, bl, oo)
	a = m.M
	ay = wh
	goto hz
hA:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ot {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ot + 1
hD:
	ou = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ou {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ou + 1
hE:
	fL = 2
	fM = b + 136
	ov = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ov {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ow
	if ow != 0 {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aY = cO
	bm = cN
	dW = fL
	dX = fM
	goto aP
hB:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	wn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wo = m.G20
	if wn != wo {
		goto hF
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if oB <= dY {
		goto cR
	}
	if dY <= oB>>1 {
		goto cR
	}
	oC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oC {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = oC + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dY + 1
	wp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dY<<2))) = az
T:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cS
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oI {
		goto cT
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oJ
	if oJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cT:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oK
	c = dV
	E = oK
	goto f
hF:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	fN = 0
	dZ = m.Env.PyObject_VectorcallMethod(m, ws, b+136, int32(-2147483646), fN)
	a = m.M
	if dZ == fN {
		bn = fN
		goto k
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oE {
		goto T
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oF
	if oF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	goto T
cR:
	oD = 0
	wq = m.Env.PyList_Append(m, ad, az)
	a = m.M
	if wq < oD {
		bn = oD
		goto k
	}
	goto T
cU:
	goto dw
dp:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fP = 0
	d1 = m.Env.PyObject_VectorcallMethod(m, wy, b+136, int32(-2147483646), fP)
	a = m.M
	if d1 == fP {
		oZ = fP
		goto cU
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oO {
		goto u
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oP
	if oP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	goto u
a4:
	oN = 0
	ww = m.Env.PyList_Append(m, e, aA)
	a = m.M
	if oN <= ww {
		goto u
	}
	oZ = oN
	goto cU
ds:
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[65])))
	fQ = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, c, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	if fQ == 0 {
		f = c
		g = V
		h = 1541
		i = d
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oX {
		goto cV
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oY
	if oY != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = fQ
	E = 1
	goto f
}
func Fn8296(m *base.Module, l0 int32) int32 {
	a := m.M
	var c6, st, b, gG, gH, gI, su, em, sv, bV, gJ, gK, sw, sx, sy, gL int32
	var en, at, sz, sA, c7, c8, gM, gN, gO, gP, bW, gQ, bh, gR, gS, c int32
	var gT, gU, gV, gW, gX, eo, bX, sB, sC, sD, sE, gY, gZ, g0, bY, bi int32
	var c9, g1, sF, ep, sG, bZ, g2, g3, sH, sI, sJ, g4, eq, b0, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, sK, er, sL, b1, he, hf, sM, sN, sO int32
	var hg, es, au, sP, sQ, da, db, hh, hi, hj, hk, b2, bj, hl, hm, u int32
	var hn, ho, dc, hp, hq, hr, av, hs, sR, sS, ht, hu, dd, hv, sT, hw int32
	var de, hx, hy, b3, sU, sV, sW, sX, et, hz, hA, sY, sZ, s0, b4, hB int32
	var b5, hC, b6, b7, hD, H, hE, hF, eu, s1, ev, bk, b8, hG, hH, hI int32
	var ew, s2, hJ, hK, s3, s4, s5, hL, s6, s7, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, O, b9, y, hV, hW, hX, s8, s9, hY, df, hZ, ta, h0 int32
	var tb, tc, td, ex, dg, h1, h2, i, d, te, tf, tg, th, h3, h4, h5 int32
	var dh, q, h6, h7, ti, h8, tj, tk, tl, tm, ca, ey, h9, ia, tn, ib int32
	var to, tp, tq, tr, ts, ic, tt, id, tu, cb, ie, tv, ig, cc, ih, ii int32
	var ij, ik, il, tw, ez, tx, cd, im, in, ty, tz, tA, io, eA, ip, tB int32
	var eB, tC, ce, iq, ir, tD, tE, tF, is, eC, aR, tG, it, tH, iu, tI int32
	var tJ, iv, eD, tK, tL, tM, tN, iw, eE, eF, ad, ix, iy, iz, tO, tP int32
	var iA, di, iB, tQ, iC, tR, tS, tT, iD, dj, iE, iF, iG, iH, eG, iI int32
	var iJ, iK, tU, tV, tW, tX, tY, tZ, t0, l, iL, iM, t1, t2, t3, t4 int32
	var iN, iO, iP, dk, r, iQ, t5, iR, eH, t6, t7, t8, t9, cf, eI, iS int32
	var iT, ua, iU, ub, uc, ud, ue, uf, iV, ug, iW, uh, cg, iX, ui, iY int32
	var bl, iZ, i0, i1, i2, uj, eJ, uk, ch, i3, i4, ul, um, un, i5, eK int32
	var aS, aw, uo, eL, aT, up, i6, eM, i7, eN, i8, uq, aU, P, Q, i9 int32
	var ja, ur, eO, us, ci, jb, jc, ut, uu, uv, jd, eP, je, ax, uw, ux int32
	var dl, dm, jf, jg, jh, ji, cj, jj, bm, jk, v, jl, jm, dn, jn, jo int32
	var jp, uy, uz, jq, jr, do, js, uA, jt, eQ, ju, jv, ck, uB, uC, uD int32
	var uE, eR, jw, jx, uF, uG, uH, cl, jy, eS, jz, cm, jA, I, jB, jC int32
	var eT, uI, eU, ae, jD, jE, jF, jG, uJ, jH, jI, uK, uL, uM, uN, uO int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, cn, co, jR, jS, jT, uP, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, G, dp, j3, j4, j5, j6, j7, dq, j8 int32
	var j9, ka, dr, kb, kc, ds, kd, ke, ay, eV, kf, bn, kg, bo, kh, af int32
	var n, ki, uQ, eW, uR, cp, kj, kk, uS, uT, uU, kl, eX, aV, uV, km int32
	var uW, kn, uX, uY, o, ko, kp, uZ, u0, u1, u2, kq, u3, kr, eY, ks int32
	var eZ, e0, kt, ku, e1, kv, u4, cq, kw, e2, e3, kx, u5, ky, e4, bp int32
	var u6, u7, u8, dt, e5, kz, e6, kA, u9, kB, e7, kC, va, kD, cr, e8 int32
	var vb, du, kE, kF, kG, vc, vd, dv, kH, kI, kJ, kK, kL, kM, dw, kN int32
	var aW, ve, e9, aX, vf, kO, fa, kP, fb, kQ, vg, fc, bq, br, kR, kS int32
	var vh, fd, vi, cs, kT, kU, vj, vk, vl, kV, ag, vm, vn, dx, fe, kW int32
	var kX, kY, kZ, ct, k0, k1, k2, vo, dy, k3, k4, k5, k6, z, k7, vp int32
	var vq, k8, k9, ff, la, vr, lb, fg, lc, ld, cu, vs, vt, vu, vv, le int32
	var lf, lg, vw, vx, vy, dz, lh, fh, li, fi, lj, lk, ll, J, lm, ln int32
	var lo, fj, vz, fk, bs, lp, lq, lr, ls, fl, vA, vB, vC, lt, lu, C int32
	var aY, lv, lw, lx, vD, ly, vE, lz, vF, vG, aZ, lA, vH, vI, az, vJ int32
	var lB, vK, lC, vL, vM, R, lD, lE, vN, vO, dA, fm, lF, lG, lH, lI int32
	var fn, cv, lJ, lK, vP, vQ, bt, lL, lM, fo, vR, lN, lO, lP, lQ, vS int32
	var vT, lR, dB, lS, vU, lT, vV, vW, vX, fp, dC, lU, lV, lW, lX, vY int32
	var fq, vZ, cw, lY, lZ, v0, v1, v2, l1, fr, l2, l3, v3, v4, v5, aA int32
	var v6, v7, dD, dE, l4, l5, l6, l7, cx, bu, l8, l9, w, ma, mb, dF int32
	var mc, md, me, aB, mf, v8, v9, mg, mh, dG, mi, wa, mj, fs, mk, ml int32
	var cy, wb, wc, wd, we, ft, mm, mn, wf, wg, wh, cz, mo, fu, mp, fv int32
	var mq, mr, K, ms, mt, fw, wi, fx, bv, mu, mv, mw, mx, my, wj, mz int32
	var mA, wk, wl, wm, mB, wn, wo, mC, mD, dH, mE, mF, wp, mG, mH, dI int32
	var wq, wr, ws, k, D, wt, wu, mI, dJ, mJ, wv, mK, ww, wx, wy, fy int32
	var dK, mL, mM, wz, wA, wB, wC, mN, mO, mP, cA, s, mQ, wD, mR, wE int32
	var wF, wG, wH, cB, fz, mS, mT, wI, mU, wJ, wK, wL, wM, wN, mV, wO int32
	var mW, wP, cC, mX, mY, wQ, mZ, dL, m0, m1, m2, m3, m4, wR, wS, wT int32
	var wU, wV, m5, wW, wX, fA, m6, m7, wY, m8, wZ, m9, w0, w1, S, cD int32
	var na, nb, w2, fB, w3, cE, nc, nd, w4, w5, w6, ne, fC, a0, w7, nf int32
	var w8, ng, w9, xa, T, nh, ni, nj, xb, xc, bw, bx, nk, nl, fD, fE int32
	var nm, nn, dM, aC, a1, dN, xd, xe, U, no, np, nq, nr, ns, nt, xf int32
	var xg, nu, dO, nv, xh, nw, xi, xj, xk, fF, dP, nx, ny, fG, nz, nA int32
	var nB, nC, j, nD, xl, fH, xm, cF, nE, nF, xn, xo, xp, nG, fI, a2 int32
	var xq, nH, xr, nI, xs, xt, nJ, fJ, xu, xv, xw, xx, nK, fK, fL, ah int32
	var nL, nM, nN, xy, xz, nO, dQ, nP, xA, nQ, xB, xC, xD, nR, dR, nS int32
	var nT, nU, nV, xE, xF, xG, xH, nW, nX, nY, cG, by, dS, nZ, xI, fM int32
	var xJ, cH, n0, n1, xK, xL, xM, n2, fN, cI, n3, n4, n5, n6, n7, n8 int32
	var fO, xN, xO, ai, aj, xP, xQ, bz, cJ, n9, oa, fP, fQ, ob, oc, a3 int32
	var cK, dT, dU, x, od, oe, cL, of, xR, xS, og, oh, dV, oi, xT, oj int32
	var fR, ok, ol, cM, xU, xV, xW, xX, fS, om, on, xY, xZ, x0, cN, oo int32
	var fT, op, cO, oq, L, or, os, fU, x1, fV, bA, ot, ou, ov, ow, fW int32
	var x2, ox, oy, x3, x4, x5, oz, x6, x7, oA, oB, oC, oD, oE, oF, oG int32
	var oH, cP, a4, oI, oJ, oK, oL, oM, oN, x8, a5, dW, dX, oO, oP, x9 int32
	var fX, fY, fZ, oQ, V, W, oR, oS, oT, oU, oV, X, Y, oW, oX, oY int32
	var oZ, o0, f0, f1, f2, o1, o2, o3, o4, o5, aD, aE, aF, aG, aH, dY int32
	var o6, o7, o8, o9, pa, aI, aJ, bB, ak, dZ, pb, pc, pd, pe, pf, d0 int32
	var pg, ph, aK, f3, pi, bC, pj, bD, pk, al, p, pl, ya, f4, yb, cQ int32
	var pm, pn, yc, yd, ye, po, am, yf, pp, yg, pq, yh, yi, t, pr, ps int32
	var pt, yj, yk, yl, ym, pu, yn, pv, f5, pw, f6, f7, px, py, f8, pz int32
	var yo, cR, pA, f9, ga, pB, yp, pC, gb, bE, yq, yr, ys, d1, gc, pD int32
	var gd, pE, yt, pF, ge, pG, yu, pH, cS, gf, yv, d2, pI, pJ, yw, yx int32
	var d3, pK, pL, pM, pN, pO, pP, aL, d4, yy, gg, yz, cT, pQ, pR, yA int32
	var yB, yC, pS, an, yD, pT, yE, pU, yF, yG, N, pV, pW, yH, bF, pX int32
	var yI, yJ, gh, aM, pY, pZ, p0, p1, yK, yL, p2, yM, yN, yO, yP, yQ int32
	var yR, gi, gj, p3, p4, p5, p6, cU, bG, p7, p8, cV, p9, qa, qb, qc int32
	var qd, qe, cW, qf, qg, qh, bH, gk, gl, qi, qj, qk, a6, a7, a8, a9 int32
	var ql, d5, qm, qn, qo, qp, cX, qq, qr, qs, qt, qu, gm, bI, bJ, bK int32
	var bL, bM, bN, bO, qv, d6, qw, qx, qy, qz, qA, qB, ba, yS, qC, yT int32
	var qD, yU, yV, qE, gn, yW, yX, yY, yZ, qF, gp, gq, ao, qG, qH, gr int32
	var y0, y1, qI, d7, qJ, y2, qK, y3, y4, y5, d8, qL, qM, qN, qO, y6 int32
	var qP, y7, qQ, y8, y9, Z, bP, qR, qS, za, gs, zb, cY, qT, qU, zc int32
	var zd, ze, qV, gt, bb, zf, qW, zg, qX, zh, zi, aa, qY, qZ, q0, zj int32
	var zk, d9, ea, q1, q2, q3, q4, cZ, q5, bQ, q6, zl, zm, ab, q7, q8 int32
	var q9, ra, rb, rc, zn, zo, rd, eb, re, zp, rf, zq, zr, zs, gu, ec int32
	var rg, rh, gv, ri, rj, rk, rl, rm, rn, ro, zt, zu, zv, zw, zx, rp int32
	var zy, zz, aN, rq, rr, rs, bR, rt, ru, rv, E, F, gw, gx, gy, rw int32
	var gz, bc, zA, rx, zB, ry, zC, zD, ac, gA, rz, rA, zE, bd, rB, zF int32
	var zG, gB, aO, rC, rD, rE, zH, zI, rF, zJ, zK, zL, zM, zN, zO, ed int32
	var ee, rG, rH, rI, rJ, c0, bS, rK, rL, bT, rM, rN, rO, rP, rQ, rR int32
	var gC, gD, rS, rT, rU, e, f, g, h, gE, A, B, ef, rV, rW, rX int32
	var rY, rZ, r0, r1, be, bf, ap, bg, bU, aq, ar, as, eg, r2, r3, eh int32
	var r4, r5, ei, r6, r7, ej, r8, r9, ek, sa, sb, sc, sd, se, sf, el int32
	var sg, sh, si, sj, sk, sl, sm, gF, c1, c2, c3, c4, sn, so, c5, aP int32
	var aQ, sp, sq, sr, ss int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sX, s0, s5, tY, uE, uH, uM, vd, vv, vy, v5, we, wh, wm, wV, xX
	_, _, _, _, _, _ = x0, x5, yx, yP, zx, zM
	c6 = 0
	st = m.G0
	b = st - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c6
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gG + 1
dh:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gH
	gI = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[39])))
	em = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[67])))
	sv = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, su, em, sv)
	a = m.M
	if bV == gH {
		goto di
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gJ {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gJ + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bV
	at = bV
dk:
	sz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	sA = m.G43
	if sz == sA {
		goto dl
	}
	bW = at
	gQ = b + 348
	bh = 0
	gR = -2147483648
dm:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bh
	c = Fn7958(m, bW, gQ, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	if bh == gS {
		goto I
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		goto I
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gU
	if gU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
I:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gW {
		goto aX
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gX
	if gX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if c != 0 {
		goto dn
	}
	eo = gV
aY:
	bX = 0
	rV = bX
	rW = eo
	rX = bX
	rY = 1750
	rZ = bX
	r0 = bX
	r1 = bX
do:
	be = l0
	bf = rV
	ap = rW
	bg = rX
	bU = rY
	aq = rZ
	ar = r0
	as = r1
j:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if eg == 0 {
		goto J
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < r2 {
		goto J
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = r3
	if r3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
J:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eh == 0 {
		goto K
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < r4 {
		goto K
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = r5
	if r5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
K:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ei == 0 {
		goto L
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < r6 {
		goto L
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = r7
	if r7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
L:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej == 0 {
		goto M
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < r8 {
		goto M
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = r9
	if r9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
M:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ek == 0 {
		goto N
	}
	sa = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sa {
		goto N
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sb
	if sb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
N:
	if as == 0 {
		goto O
	}
	sc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sc {
		goto O
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sd
	if sd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if ar == 0 {
		goto P
	}
	se = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < se {
		goto P
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = sf
	if sf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el == 0 {
		goto Q
	}
	sg = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sg {
		goto Q
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sh
	if sh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
Q:
	if aq == 0 {
		goto R
	}
	si = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < si {
		goto R
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sj
	if sj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ap == 0 {
		goto S
	}
	sk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sk {
		goto S
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sl
	if sl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	sm = m.G1
	Fn7966(m, sm+36212, bU, sm+1698)
	a = m.M
	gF = 0
	if bf == gF {
		c5 = gF
		aP = be
		aQ = bg
		goto t
	}
	c1 = gF
	c2 = be
	c3 = bf
	c4 = bg
aZ:
	sn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < sn {
		c5 = c1
		aP = c2
		aQ = c4
		goto t
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = so
	if so != 0 {
		c5 = c1
		aP = c2
		aQ = c4
		goto t
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c5 = c1
	aP = c2
	aQ = c4
t:
	if aQ == 0 {
		goto T
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < sp {
		goto T
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = sq
	if sq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if aP == 0 {
		goto U
	}
	sr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sr {
		goto U
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ss
	if ss != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	m.G0 = b + 352
	return c5
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	sB = m.G31
	if l0 == sB {
		goto a0
	}
	sC = m.G30
	if l0 == sC {
		goto a0
	}
	sD = m.G5
	if l0 != sD {
		goto dp
	}
a0:
	sE = m.G31
	g0 = base.B2i32(l0 == sE)
dq:
	if g0 != 0 {
		goto dr
	}
	i = l0
	d = 0
g:
	te = m.G31
	if i == te {
		goto a1
	}
	tf = m.G30
	if i == tf {
		goto a1
	}
	tg = m.G5
	if i != tg {
		goto ds
	}
a1:
	th = m.G31
	h5 = base.B2i32(i == th)
dt:
	if h5 == 0 {
		goto du
	}
	dh = 0
	q = Fn8133(m, i, dh, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q
	h6 = 1754
	if q == dh {
		e = i
		f = dh
		g = d
		h = h6
		goto a
	}
	h7 = 0
	ti = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[68])))
	if q == h8 {
		cc = h7
		goto u
	}
	tj = m.G5
	if q != tj {
		goto dv
	}
	cc = 1
u:
	ih = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ih {
		goto a2
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ii
	if ii != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a2:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ij
	if cc == ij {
		goto dw
	}
du:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[39])))
	ez = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[45])))
	tx = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, tw, ez, tx)
	a = m.M
	if cd == ik {
		goto dx
	}
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < im {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = im + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cd
	bc = cd
dz:
	zA = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[50])))
	zB = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(zB)+72))
	if ry == 0 {
		goto dA
	}
	zC = m.T0[ry].(func(*base.Module, int32, int32) int32)(m, bc, rx)
	a = m.M
	ac = zC
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	gA = 1755
	if ac != 0 {
		goto dC
	}
	e = i
	f = 0
	g = d
	h = gA
a:
	gE = 0
	be = e
	bf = c
	ap = f
	bg = g
	bU = h
	aq = gE
	ar = gE
	as = gE
	goto j
di:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto a3
	}
	sw = m.G11
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, gK, sx)
	a = m.M
	if sy != 0 {
		goto dD
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gL
	eo = gL
	goto aY
a3:
	en = Fn7969(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
	if en != 0 {
		at = en
		goto dk
	}
	eo = 0
	goto aY
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gM {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gM + 1
dE:
	gN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gN {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gN + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c8
	gO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gO {
		goto a4
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gP
	if gP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a4:
	bW = c8
	gQ = b + 344
	bh = c7
	gR = 1
	goto dm
b:
	ef = 0
	rV = c
	rW = A
	rX = ef
	rY = B
	rZ = ef
	r0 = ef
	r1 = ef
	goto do
dp:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto dq
	}
	A = gY
	B = 1751
	goto b
a5:
	e = O
	f = rU
	g = y
	h = 1753
	goto a
dr:
	bY = 0
	bi = Fn8133(m, l0, bY, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bi
	c9 = 1751
	if bi == bY {
		A = bY
		B = c9
		goto b
	}
	g1 = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[39])))
	ep = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[63])))
	sG = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, sF, ep, sG)
	a = m.M
	if bZ == 0 {
		goto dG
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g2 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g2 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	b0 = bZ
dI:
	g5 = 0
	g6 = m.Env.PySequence_Contains(m, b0, bi)
	a = m.M
	if g6 < g5 {
		A = g5
		B = c9
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g7 {
		goto a6
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g8
	if g8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ha {
		goto a7
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hb
	if hb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if g6 == 1 {
		goto dJ
	}
	i = l0
	d = g9
	goto g
dG:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto a8
	}
	sH = m.G11
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_GivenExceptionMatches(m, g3, sI)
	a = m.M
	if sJ != 0 {
		goto dK
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g4
	A = g4
	B = c9
	goto b
a8:
	eq = Fn7969(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eq
	if eq == 0 {
		A = bY
		B = c9
		goto b
	}
	b0 = eq
	goto dI
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dJ:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hc
	hd = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[39])))
	er = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[64])))
	sL = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sK, er, sL)
	a = m.M
	if b1 == hc {
		goto dL
	}
	he = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < he {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = he + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b1
	au = b1
dN:
	sP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sQ = m.G43
	if sP == sQ {
		goto dO
	}
	b2 = au
	bj = 0
	hl = b + 348
	hm = -2147483647
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bj
	u = Fn7958(m, b2, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = u
	if bj == 0 {
		goto V
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hn {
		goto V
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ho
	if ho != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
V:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dc
	hp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hp {
		goto a9
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hq
	if hq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a9:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hr
	av = 1752
	if u == hr {
		A = dc
		B = av
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sR = m.G21
	if hs == sR {
		goto dQ
	}
	sS = m.G20
	if hs != sS {
		goto dR
	}
	ht = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ht != 2 {
		b3 = ht
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hv {
		hw = hu
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hv + 1
	sT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hw = sT
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hx {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hx + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = de
	b6 = de
	b7 = dd
bb:
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if hD <= 1073741823 {
		goto dU
	}
	O = b6
	b9 = b + 332
	y = b7
v:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b9))) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s9 = m.G20
	if s8 != s9 {
		goto dV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hY <= df {
		goto bd
	}
	if df <= hY>>1 {
		goto bd
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = df + 1
	ta = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ta+df<<2))) = y
	i = O
	d = y
	goto g
dL:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto be
	}
	sM = m.G11
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_GivenExceptionMatches(m, hf, sN)
	a = m.M
	if sO != 0 {
		goto dX
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hg
	A = hg
	B = 1752
	goto b
be:
	es = Fn7969(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = es
	if es != 0 {
		au = es
		goto dN
	}
	A = 0
	B = 1752
	goto b
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dO:
	da = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = da
	db = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hh {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hh + 1
dY:
	hi = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hi {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hi + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = db
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto bf
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bf:
	b2 = db
	bj = da
	hl = b + 344
	hm = 2
	goto dP
bg:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	O = hR
	b9 = hS
	y = hT
	goto v
dU:
	hP = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	hQ = b + 332
	if hP != 0 {
		O = b6
		b9 = hQ
		y = b7
		goto v
	}
	hR = b6
	hS = hQ
	hT = b7
	hU = u
	goto bg
dR:
	H = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = H
	if H == 0 {
		A = dc
		B = av
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eu
	s1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(s1)+112))
	bk = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	if bk == eu {
		hG = eu
		goto d0
	}
	b8 = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b8
	if b8 != 0 {
		goto d1
	}
	hG = 1
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bi:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ew
	s2 = Fn8220(m)
	a = m.M
	if s2 != 0 {
		A = ew
		B = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hG
	hJ = m.G1
	if bk != 0 {
		goto d2
	}
	hK = 24710
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ + hK
	s3 = m.G25
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, hJ+49421, b+304)
	a = m.M
	A = ew
	B = av
	goto b
d4:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b4
	hB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hB {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hB + 1
d5:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b5
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hC {
		b6 = b5
		b7 = b4
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hC + 1
	b6 = b5
	b7 = b4
	goto bb
ba:
	if b3 < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	sU = m.G1
	sV = m.G25
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, sU+98363, b+272)
	a = m.M
	A = dc
	B = av
	goto b
dQ:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hy == 2 {
		goto d4
	}
	b3 = hy
	goto ba
d6:
	et = 0
	if b3 < et {
		A = et
		B = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	hz = m.G1
	if b3 == 1 {
		goto d7
	}
	hA = 24710
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hz + hA
	sY = m.G25
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, hz+49421, b+288)
	a = m.M
	A = et
	B = av
	goto b
d7:
	hA = 98896
	goto d8
d1:
	hL = 0
	s6 = m.T0[ev].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	s7 = Fn8223(m, s6, 2)
	a = m.M
	if s7 < hL {
		A = hL
		B = av
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(H)))
	if hM <= 1073741823 {
		goto d9
	}
	O = b8
	b9 = b + 328
	y = bk
	goto v
d2:
	hK = 98896
	goto d3
d9:
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hN
	hO = b + 328
	if hN == 0 {
		hR = b8
		hS = hO
		hT = bk
		hU = H
		goto bg
	}
	O = b8
	b9 = hO
	y = bk
	goto v
dV:
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	ex = 0
	dg = m.Env.PyObject_VectorcallMethod(m, td, b+344, int32(-2147483646), ex)
	a = m.M
	if dg == ex {
		rU = ex
		goto a5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < h1 {
		i = O
		d = y
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = h2
	if h2 != 0 {
		i = O
		d = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	i = O
	d = y
	goto g
bd:
	h0 = 0
	tb = m.Env.PyList_Append(m, c, y)
	a = m.M
	if h0 <= tb {
		i = O
		d = y
		goto g
	}
	rU = h0
	goto a5
ds:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto dt
	}
	e = i
	f = h3
	g = d
	h = 1754
	goto a
dw:
	ip = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[39])))
	eB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[51])))
	tC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, tB, eB, tC)
	a = m.M
	if ce == 0 {
		goto ea
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iq {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = iq + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ce
	aR = ce
ec:
	tG = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[69])))
	tH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(tH)+64))
	if iu == 0 {
		goto ed
	}
	tI = m.G1
	tJ = m.Env.Py_EnterRecursiveCall(m, tI+15237)
	a = m.M
	if tJ != 0 {
		goto W
	}
	iv = 0
	eD = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, aR, it, iv)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eD == iv {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eD
	ad = eD
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ix {
		goto bj
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iy
	if iy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iz
	tO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tP = m.G20
	if tO != tP {
		goto eg
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iA <= di {
		goto bk
	}
	if di <= iA>>1 {
		goto bk
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iB + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di + 1
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tQ+di<<2))) = ad
w:
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iG {
		goto bl
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iH
	if iH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eG
	iI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == eG {
		goto ei
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if iK != 0 {
		goto ej
	}
ei:
	tU = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tU
	tV = m.G1
	tW = m.G10
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, tV+67404, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	e = i
	f = eG
	g = d
	h = 1758
	goto a
dv:
	tk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tl = m.G17
	if tk != tl {
		goto ek
	}
	tm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if tm != 1 {
		goto el
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ey = ca & 32
	h9 = int32(uint32(ca)>>2) & 7
	if h9 == 1 {
		goto em
	}
	if h9 != 2 {
		goto en
	}
	if ey == 0 {
		goto eo
	}
	if ca&64 != 0 {
		goto ep
	}
	ia = 28
eq:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(q+ia))))
	cb = tn
x:
	if cb == 60 {
		cc = h7
		goto u
	}
el:
	cc = 1
	goto u
ek:
	ie = 0
	tv = m.Env.PyObject_RichCompare(m, q, h8, int32(3))
	a = m.M
	ig = Fn8148(m, tv)
	a = m.M
	if ig < ie {
		e = i
		f = ie
		g = d
		h = h6
		goto a
	}
	cc = ig
	goto u
en:
	if ey == 0 {
		goto er
	}
	if ca&64 != 0 {
		goto es
	}
	ic = 28
et:
	id = q + ic
eu:
	tu = *(*int32)(unsafe.Add(a, uint32(id)))
	cb = tu
	goto x
eo:
	tr = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(tr))))
	cb = ts
	goto x
em:
	if ey == 0 {
		goto ev
	}
	if ca&64 != 0 {
		goto ew
	}
	ib = 28
ex:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(q+ib))))
	cb = to
	goto x
ep:
	ia = 20
	goto eq
ev:
	tp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(tp))))
	cb = tq
	goto x
ew:
	ib = 20
	goto ex
er:
	tt = *(*int32)(unsafe.Add(a, uint32(q)+28))
	id = tt
	goto eu
es:
	ic = 20
	goto et
dx:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto bm
	}
	ty = m.G11
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = m.Env.PyErr_GivenExceptionMatches(m, in, tz)
	a = m.M
	if tA != 0 {
		goto ey
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = io
	e = i
	f = io
	g = d
	h = 1755
	goto a
bm:
	eA = Fn7969(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eA
	if eA != 0 {
		bc = eA
		goto dz
	}
	e = i
	f = 0
	g = d
	h = 1755
	goto a
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
ea:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto bn
	}
	tD = m.G11
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_GivenExceptionMatches(m, ir, tE)
	a = m.M
	if tF != 0 {
		goto ez
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = is
	e = i
	f = is
	g = d
	h = 1757
	goto a
bn:
	eC = Fn7969(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eC
	if eC != 0 {
		aR = eC
		goto ec
	}
	e = i
	f = 0
	g = d
	h = 1757
	goto a
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
X:
	e = i
	f = gz
	g = d
	h = 1757
	goto a
ed:
	eE = 0
	eF = m.Env.PyObject_Call(m, aR, it, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eF
	if eF == eE {
		gz = eE
		goto X
	}
	ad = eF
	goto ef
W:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iw
	e = i
	f = iw
	g = d
	h = 1757
	goto a
ee:
	tK = m.Env.PyErr_Occurred(m)
	a = m.M
	if tK != 0 {
		goto W
	}
	tL = m.G1
	tM = m.G12
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	m.Env.PyErr_SetString(m, tN, tL+46857)
	a = m.M
	goto W
eg:
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	iD = 0
	dj = m.Env.PyObject_VectorcallMethod(m, tT, b+344, int32(-2147483646), iD)
	a = m.M
	if dj == iD {
		gz = iz
		goto X
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iE {
		goto w
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iF
	if iF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto w
bk:
	iC = 0
	tR = m.Env.PyList_Append(m, c, ad)
	a = m.M
	if tR < iC {
		gz = iC
		goto X
	}
	goto w
ej:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[65])))
	l = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, i, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l
	if l == 0 {
		e = i
		f = 0
		g = d
		h = 1758
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iL {
		goto bo
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iM
	if iM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	t1 = m.G31
	if l == t1 {
		goto bp
	}
	t2 = m.G30
	if l == t2 {
		goto bp
	}
	t3 = m.G5
	if l != t3 {
		goto eA
	}
bp:
	t4 = m.G31
	iP = base.B2i32(l == t4)
eB:
	if iP == 0 {
		goto bq
	}
	dk = 0
	r = Fn8133(m, l, dk, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	iQ = 1761
	if r == dk {
		E = dk
		F = iQ
		goto c
	}
	t5 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[70])))
	if r != iR {
		goto eC
	}
	bl = 1
k:
	iZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iZ {
		goto br
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i0
	if i0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
br:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i1
	if bl == i1 {
		goto bq
	}
	i2 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[39])))
	eJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[51])))
	uk = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, uj, eJ, uk)
	a = m.M
	if ch == 0 {
		goto eD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < i3 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = i3 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	ba = ch
eF:
	yS = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[71])))
	yT = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(yT)+64))
	if qD == 0 {
		goto eG
	}
	yU = m.G1
	yV = m.Env.Py_EnterRecursiveCall(m, yU+15237)
	a = m.M
	if yV != 0 {
		goto Y
	}
	qE = 0
	gn = m.T0[qD].(func(*base.Module, int32, int32, int32) int32)(m, ba, qC, qE)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gn == qE {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gn
	ao = gn
eI:
	qG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qG {
		goto bs
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qH
	if qH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gr
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y1 = m.G20
	if y0 != y1 {
		goto eJ
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qI <= d7 {
		goto bt
	}
	if d7 <= qI>>1 {
		goto bt
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qJ + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7 + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(y2+d7<<2))) = ao
y:
	qN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qN {
		goto bu
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qO
	if qO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	y6 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[44])))
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if qQ == 0 {
		goto eL
	}
	y8 = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, c, qP)
	a = m.M
	Z = y8
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Z
	bP = 1763
	if Z != 0 {
		goto eN
	}
	gw = 0
	gx = bP
	gy = gr
bv:
	rw = 0
	be = l
	bf = c
	ap = gw
	bg = d
	bU = gx
	aq = gy
	ar = rw
	as = rw
	goto j
c:
	gw = E
	gx = F
	gy = 0
	goto bv
eA:
	iN = 0
	iO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if iN <= iO {
		iP = iO
		goto eB
	}
	E = iN
	F = 1761
	goto c
bq:
	aS = b + 348
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	eL = uo
eO:
	aT = *(*int32)(unsafe.Add(a, uint32(eL)))
	if aT == 0 {
		goto eP
	}
	up = m.G5
	if aT != up {
		goto eQ
	}
eP:
	i6 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if i6 != 0 {
		eL = i6
		goto eO
	}
	eM = 0
	aU = eM
	P = eM
	Q = eM
eR:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = i9
	ja = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[39])))
	eO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[72])))
	us = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, ur, eO, us)
	a = m.M
	if ci == i9 {
		goto eS
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jb {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = jb + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ci
	ax = ci
eU:
	uw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ux = m.G43
	if uw == ux {
		goto eV
	}
	cj = ax
	jj = -2147483647
	bm = 0
	jk = aS
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	v = Fn7958(m, cj, jk, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = v
	if bm == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dn
	jn = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	if v == 0 {
		G = dn
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uy = m.G21
	if jp == uy {
		goto eX
	}
	uz = m.G20
	if jp != uz {
		goto eY
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jq != 2 {
		ck = jq
		goto bx
	}
	jr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < js {
		jt = jr
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = js + 1
	uA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jt = uA
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = do
	eQ = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < ju {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ju + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eQ
	cm = do
by:
	jA = *(*int32)(unsafe.Add(a, uint32(v)))
	if jA <= 1073741823 {
		goto e1
	}
	cn = b + 328
	co = cm
z:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = jR
	if d == jR {
		goto aa
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto aa
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jT
	if jT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	uP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bz:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jW
	if P == jW {
		goto ab
	}
	jX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jX {
		goto ab
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jY
	if jY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if aU == 0 {
		goto ac
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jZ {
		goto ac
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j0
	if j0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ac:
	if Q == 0 {
		goto ad
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j1 {
		goto ad
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j2
	if j2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	k = co
	D = uP
e2:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wu = m.G20
	if wt != wu {
		goto e3
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mI <= dJ {
		goto bA
	}
	if dJ <= mI>>1 {
		goto bA
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mJ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = mJ + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ + 1
	wv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+dJ<<2))) = k
A:
	wz = m.G31
	if D == wz {
		goto bB
	}
	wA = m.G30
	if D == wA {
		goto bB
	}
	wB = m.G5
	if D != wB {
		goto e5
	}
bB:
	wC = m.G31
	mP = base.B2i32(D == wC)
e6:
	if mP == 0 {
		goto bC
	}
	cA = 0
	s = Fn8133(m, D, cA, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = s
	mQ = 1780
	if s == cA {
		V = cA
		W = mQ
		goto f
	}
	wD = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[70])))
	if s != mR {
		goto e7
	}
	dL = 1
ae:
	m0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < m0 {
		goto bD
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = m1
	if m1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bD:
	if dL == 0 {
		goto bC
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+56))
	if m3 == 0 {
		goto e8
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	if m4 != 0 {
		goto e9
	}
e8:
	wR = *(*int32)(unsafe.Add(a, uint32(m2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wR
	wS = m.G1
	wT = m.G10
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_Format(m, wU, wS+67404, b+96)
	a = m.M
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = m5
	V = m5
	W = 1781
f:
	oR = V
	oS = W
	oT = 0
fa:
	oU = 0
	be = D
	bf = c
	ap = oR
	bg = k
	bU = oS
	aq = oT
	ar = oU
	as = oU
	goto j
eC:
	eH = 0
	t6 = m.G5
	if r == t6 {
		bl = eH
		goto k
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t8 = m.G17
	if t7 != t8 {
		goto fb
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t9 != 1 {
		bl = eH
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eI = cf & 32
	iS = int32(uint32(cf)>>2) & 7
	if iS == 1 {
		goto fc
	}
	if iS != 2 {
		goto fd
	}
	if eI == 0 {
		goto fe
	}
	if cf&64 != 0 {
		goto ff
	}
	iT = 28
fg:
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(r+iT))))
	cg = ua
B:
	if cg != 62 {
		bl = eH
		goto k
	}
	bl = 1
	goto k
fb:
	iX = 0
	ui = m.Env.PyObject_RichCompare(m, r, iR, int32(2))
	a = m.M
	iY = Fn8148(m, ui)
	a = m.M
	if iY < iX {
		E = iX
		F = iQ
		goto c
	}
	bl = iY
	goto k
fd:
	if eI == 0 {
		goto fh
	}
	if cf&64 != 0 {
		goto fi
	}
	iV = 28
fj:
	iW = r + iV
fk:
	uh = *(*int32)(unsafe.Add(a, uint32(iW)))
	cg = uh
	goto B
fe:
	ue = *(*int32)(unsafe.Add(a, uint32(r)+28))
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(ue))))
	cg = uf
	goto B
fc:
	if eI == 0 {
		goto fl
	}
	if cf&64 != 0 {
		goto fm
	}
	iU = 28
fn:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(r+iU))))
	cg = ub
	goto B
ff:
	iT = 20
	goto fg
fl:
	uc = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(uc))))
	cg = ud
	goto B
fm:
	iU = 20
	goto fn
fh:
	ug = *(*int32)(unsafe.Add(a, uint32(r)+28))
	iW = ug
	goto fk
fi:
	iV = 20
	goto fj
eD:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	ul = m.G11
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = m.Env.PyErr_GivenExceptionMatches(m, i4, um)
	a = m.M
	if un != 0 {
		goto fo
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i5
	E = i5
	F = 1762
	goto c
bE:
	eK = Fn7969(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eK
	if eK != 0 {
		ba = eK
		goto eF
	}
	E = 0
	F = 1762
	goto c
fo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
eQ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i7 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = i7 + 1
fp:
	eN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < i8 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = i8 + 1
fq:
	uq = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	aU = aT
	P = eN
	Q = uq
	goto eR
h:
	qv = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = aU
	if d6 == 0 {
		goto af
	}
	qw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qw {
		goto af
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qx
	if qx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
af:
	if P == 0 {
		goto ag
	}
	qy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qy {
		goto ag
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qz
	if qz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	if Q == 0 {
		goto ah
	}
	qA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qA {
		goto ah
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qB
	if qB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	be = bL
	bf = c
	ap = bI
	bg = bJ
	bU = bK
	aq = bM
	ar = bN
	as = bO
	goto j
bF:
	gm = 0
	bI = qt
	bJ = d
	bK = qu
	bL = l
	bM = gm
	bN = gm
	bO = gm
	goto h
bG:
	qt = qs
	qu = 1769
	goto bF
bH:
	qs = 0
	goto bG
l:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dZ == 0 {
		goto ai
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pb {
		goto ai
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pc
	if pc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
ai:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = pd
	if aI == pd {
		goto aj
	}
	pe = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pe {
		goto aj
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pf
	if pf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if d0 == 0 {
		goto ak
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pg {
		goto ak
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ph
	if ph != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aK
	if aK != 0 {
		goto fr
	}
	pi = 0
	al = pi
	p = pi
al:
	pl = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[39])))
	f4 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[45])))
	yb = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, ya, f4, yb)
	a = m.M
	if cQ == 0 {
		goto fs
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pm {
		am = cQ
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pm + 1
	am = cQ
bI:
	yf = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[50])))
	yg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if pq == 0 {
		goto ft
	}
	yh = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, am, pp)
	a = m.M
	t = yh
fu:
	if t != 0 {
		goto fv
	}
	pr = 0
	a6 = pr
	a7 = 1774
	a8 = pr
	a9 = am
am:
	ql = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fc
	if d5 == 0 {
		goto an
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qm {
		goto an
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qn
	if qn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
an:
	if bq == 0 {
		goto ao
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qo {
		goto ao
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qp
	if qp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ao:
	cX = 0
	if br == cX {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	qq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qq {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qr
	if qr != 0 {
		bI = a6
		bJ = aJ
		bK = a7
		bL = ak
		bM = a8
		bN = cX
		bO = a9
		goto h
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bI = a6
	bJ = aJ
	bK = a7
	bL = ak
	bM = a8
	bN = cX
	bO = a9
	goto h
m:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dY == 0 {
		goto ap
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o6 {
		goto ap
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o7
	if o7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ap:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o8
	if aH == o8 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < o9 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pa
	if pa != 0 {
		aI = aD
		aJ = aE
		bB = aF
		ak = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aI = aD
	aJ = aE
	bB = aF
	ak = aG
	goto l
aq:
	o5 = 0
	aD = o5
	aE = d
	aF = 1771
	aG = l
	aH = o5
	goto m
bJ:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o4
	aI = o4
	aJ = o1
	bB = o2
	ak = o3
	goto l
ar:
	aD = f2
	aE = d
	aF = ll
	aG = l
	aH = bs
	goto m
as:
	aD = f0
	aE = C
	aF = 1772
	aG = aY
	aH = f1
	goto m
bK:
	f0 = fo
	f1 = 0
	goto as
bL:
	bI = oX
	bJ = C
	bK = oY
	bL = aY
	bM = oZ
	bN = o0
	bO = 0
	goto h
e:
	oW = 0
	oX = X
	oY = Y
	oZ = oW
	o0 = oW
	goto bL
bM:
	X = oV
	Y = 1777
	goto e
d:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dp == 0 {
		goto at
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j3 {
		goto at
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = j4
	if j4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
at:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j5
	if G == j5 {
		goto au
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j6 {
		goto au
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j7
	if j7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dq == 0 {
		goto av
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j8 {
		goto av
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = j9
	if j9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
av:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ka
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr == ka {
		goto aw
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kb {
		goto aw
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kc
	if kc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ds == 0 {
		goto ax
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kd {
		goto ax
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ke
	if ke != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ay
	if ay != 0 {
		goto fw
	}
	kf = 0
	af = kf
	n = kf
ay:
	ki = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[39])))
	eW = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[45])))
	uR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, eW, uR)
	a = m.M
	if cp == 0 {
		goto fx
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kj {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = kj + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cp
	aV = cp
fz:
	uV = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[50])))
	uW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if kn == 0 {
		goto fA
	}
	uX = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, aV, km)
	a = m.M
	o = uX
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = o
	if o == 0 {
		goto bH
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ko {
		goto bN
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kp
	if kp != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	if n == o {
		du = 1
		goto az
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+84))
	if -1 < u0 {
		goto aA
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if u1&64 == 0 {
		goto aA
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < kq {
		goto bO
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if u3&64 == 0 {
		goto bO
	}
	kr = 1
	if n == o {
		cq = kr
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eY == 0 {
		goto fC
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if 1 <= ks {
		goto fD
	}
	kw = 0
fE:
	du = kw
az:
	kE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kE {
		goto bP
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kF
	if kF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bP:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kG
	if ay == kG {
		goto bQ
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if vc == af {
		goto bQ
	}
	vd = m.Env.PyException_SetTraceback(m, ay, af)
	a = m.M
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = ay
	if dv == 0 {
		goto aB
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kH {
		goto aB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = kI
	if kI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aB:
	if n == 0 {
		goto aC
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	if af == 0 {
		goto aD
	}
	kL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kL {
		goto aD
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kM
	if kM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aD:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dw
	if du != 0 {
		goto fF
	}
	qt = dw
	qu = 1768
	goto bF
eS:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto bR
	}
	ut = m.G11
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = m.Env.PyErr_GivenExceptionMatches(m, jc, uu)
	a = m.M
	if uv != 0 {
		goto fG
	}
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jd
	G = jd
	goto d
bR:
	eP = Fn7969(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eP
	je = 0
	if eP == je {
		G = je
		goto d
	}
	ax = eP
	goto eU
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eV:
	dl = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jf {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jf + 1
fH:
	jg = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jg {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = jg + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dm
	jh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jh {
		goto bS
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ji
	if ji != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bS:
	cj = dm
	jj = 2
	bm = dl
	jk = b + 344
	goto eW
bT:
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
	cn = jO
	co = jQ
	goto z
e1:
	jM = jA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jM
	jN = b + 328
	if jM != 0 {
		cn = jN
		co = cm
		goto z
	}
	jO = jN
	jP = v
	jQ = cm
	goto bT
eY:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = I
	if I == 0 {
		G = dn
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jB {
		goto bU
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jC
	if jC != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bU:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eT
	uI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(uI)+112))
	ae = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ae
	if ae == eT {
		jE = eT
		goto fJ
	}
	jD = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jD
	if jD != 0 {
		goto fK
	}
	jE = 1
fJ:
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto bV
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	uJ = Fn8220(m)
	a = m.M
	if uJ != 0 {
		G = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jE
	jH = m.G1
	if ae != 0 {
		goto fL
	}
	jI = 24710
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jH + jI
	uK = m.G25
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, jH+49421, b+240)
	a = m.M
	G = ae
	goto d
fN:
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cl
	jy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jy + 1
fO:
	eS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eS
	jz = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jz {
		cm = cl
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jz + 1
	cm = cl
	goto by
bx:
	if ck < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	uB = m.G1
	uC = m.G25
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+98363, b+208)
	a = m.M
	G = dn
	goto d
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jv == 2 {
		goto fN
	}
	ck = jv
	goto bx
fP:
	eR = 0
	if ck < eR {
		G = eR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	jw = m.G1
	if ck == 1 {
		goto fQ
	}
	jx = 24710
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw + jx
	uF = m.G25
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, jw+49421, b+224)
	a = m.M
	G = eR
	goto d
fQ:
	jx = 98896
	goto fR
fK:
	uN = m.T0[eU].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	uO = Fn8223(m, uN, 2)
	a = m.M
	if uO < 0 {
		G = ae
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if jJ <= 1073741823 {
		goto fS
	}
	cn = b + 336
	co = ae
	goto z
fL:
	jI = 98896
	goto fM
fS:
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jK
	jL = b + 336
	if jK == 0 {
		jO = jL
		jP = I
		jQ = ae
		goto bT
	}
	cn = jL
	co = ae
	goto z
fw:
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bn
	kg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kg {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kg + 1
fT:
	bo = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bo
	if bo == 0 {
		af = 0
		n = bn
		goto ay
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kh {
		af = bo
		n = bn
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kh + 1
	af = bo
	n = bn
	goto ay
fx:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto bW
	}
	uS = m.G11
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, kk, uT)
	a = m.M
	if uU != 0 {
		goto fU
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kl
	qs = kl
	goto bG
bW:
	eX = Fn7969(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eX
	if eX == 0 {
		goto bH
	}
	aV = eX
	goto fz
fU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
fA:
	uY = m.Env.PyObject_GetAttr(m, aV, km)
	a = m.M
	o = uY
	goto fB
aA:
	vb = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	du = vb
	goto az
bO:
	if kq&67108864 == 0 {
		goto aA
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= e2 {
		goto fV
	}
	e8 = 0
bX:
	du = e8
	goto az
n:
	kw = cq
	goto fE
fC:
	e1 = n
fW:
	if e1 == 0 {
		goto fX
	}
	kv = *(*int32)(unsafe.Add(a, uint32(e1)+128))
	if kv != o {
		e1 = kv
		goto fW
	}
	cq = kr
	goto n
fD:
	eZ = eY + 16
	e0 = ks + -1
fY:
	kt = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ku = base.B2i32(kt == o)
	if kt == o {
		cq = ku
		goto n
	}
	if e0 != 0 {
		eZ = eZ + 4
		e0 = e0 + -1
		goto fY
	}
	cq = ku
	goto n
fX:
	u4 = m.G14
	cq = base.B2i32(o == u4)
	goto n
fV:
	e3 = o + 16
	kx = e2
fZ:
	u5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if n == u5 {
		goto f0
	}
	ky = kx + -1
	if ky != 0 {
		e3 = e3 + 4
		kx = ky
		goto fZ
	}
	e4 = 0
f1:
	bp = *(*int32)(unsafe.Add(a, uint32(o+16+e4<<2)))
	u6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+84))
	if -1 < u7 {
		goto o
	}
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if u8&64 == 0 {
		goto o
	}
	dt = 1
	if n == bp {
		cr = dt
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if e5 == 0 {
		goto f2
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if kz < 1 {
		goto o
	}
	e6 = e5 + 16
	kA = kz
f3:
	u9 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if u9 == bp {
		cr = dt
		goto p
	}
	kB = kA + -1
	if kB == 0 {
		goto o
	}
	e6 = e6 + 4
	kA = kB
	goto f3
f0:
	e8 = 1
	goto bX
p:
	e8 = cr
	goto bX
f4:
	cr = 0
	goto p
o:
	kD = e4 + 1
	if kD != e2 {
		e4 = kD
		goto f1
	}
	goto f4
f2:
	e7 = n
f5:
	if e7 == 0 {
		goto f6
	}
	kC = *(*int32)(unsafe.Add(a, uint32(e7)+128))
	if kC != bp {
		e7 = kC
		goto f5
	}
	cr = dt
	goto p
f6:
	va = m.G14
	if bp == va {
		cr = dt
		goto p
	}
	goto o
fF:
	kN = m.G1
	Fn7966(m, kN+36212, 1768, kN+1698)
	a = m.M
	Fn8126(m, aw, b+324, b+332, b+328)
	a = m.M
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	e9 = ve
f7:
	aX = *(*int32)(unsafe.Add(a, uint32(e9)))
	if aX == 0 {
		goto f8
	}
	vf = m.G5
	if aX != vf {
		goto f9
	}
f8:
	kO = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if kO != 0 {
		e9 = kO
		goto f7
	}
	fa = 0
	fc = fa
	bq = fa
	br = fa
ga:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kR
	kS = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[39])))
	fd = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[73])))
	vi = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, vh, fd, vi)
	a = m.M
	if cs == kR {
		goto gb
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kT {
		ag = cs
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kT + 1
	ag = cs
bY:
	vm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	vn = m.G43
	if vm == vn {
		goto gc
	}
	ct = ag
	k0 = 0
	k1 = -2147483647
	k2 = aS
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k0
	vo = Fn7958(m, ct, k2, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = vo
	dy = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dy == 0 {
		goto aE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k3 {
		goto aE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = k4
	if k4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k5 {
		goto bZ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = k6
	if k6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bZ:
	z = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if z != 0 {
		goto ge
	}
	o1 = d
	o2 = 1771
	o3 = l
	goto bJ
f9:
	kP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kP {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP + 1
gf:
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kQ {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = kQ + 1
gg:
	vg = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	fc = aX
	bq = fb
	br = vg
	goto ga
gb:
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU == 0 {
		goto gh
	}
	vj = m.G11
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, kU, vk)
	a = m.M
	if vl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gh:
	kV = Fn7969(m, fd)
	a = m.M
	if kV == 0 {
		goto aq
	}
	ag = kV
	goto bY
gc:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dx
	fe = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = kW + 1
gi:
	kX = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < kX {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = kX + 1
gj:
	kY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kY {
		goto b0
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kZ
	if kZ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b0:
	ct = fe
	k0 = dx
	k1 = 2
	k2 = b + 344
	goto gd
ge:
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	vp = m.G21
	if k7 == vp {
		goto gk
	}
	vq = m.G20
	if k7 != vq {
		goto gl
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if k8 != 2 {
		cu = k8
		goto b1
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < la {
		lb = k9
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = la + 1
	vr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lb = vr
gm:
	fg = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lc {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = lc + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fg
	fi = ff
b2:
	lj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lj {
		goto b3
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lk
	if lk != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	C = fi
aF:
	Fn7932(m, d)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	lv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lv {
		goto b4
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lw
	if lw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b4:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lx
	vD = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[44])))
	vE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if lz == lx {
		goto gp
	}
	vF = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, c, ly)
	a = m.M
	aZ = vF
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aZ
	if aZ != 0 {
		goto gr
	}
	o1 = C
	o2 = 1772
	o3 = aY
	goto bJ
b5:
	v6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	v7 = m.G43
	if v6 == v7 {
		goto gs
	}
	cx = aA
	bu = 0
	l8 = -2147483647
	l9 = aS
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bu
	w = Fn7958(m, cx, l9, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	if bu == 0 {
		goto aG
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ma {
		goto aG
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mb
	if mb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aG:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dF
	mc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mc {
		goto b6
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = md
	if md != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b6:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = me
	aB = 1778
	if w == me {
		X = dF
		Y = aB
		goto e
	}
	mf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	v8 = m.G21
	if mf == v8 {
		goto gu
	}
	v9 = m.G20
	if mf != v9 {
		goto gv
	}
	mg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mg != 2 {
		cy = mg
		goto b7
	}
	mh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mi {
		mj = mh
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mi + 1
	wa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mj = wa
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dG
	fs = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < mk {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = mk + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fs
	fv = dG
b8:
	mq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mq {
		goto b9
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mr
	if mr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	dH = fv
aH:
	mE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mE {
		goto ca
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mF
	if mF != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	wp = *(*int32)(unsafe.Add(a, uint32(b)+340))
	mG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mG {
		goto cb
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mH
	if mH != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cb:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dI
	wq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn7932(m, wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dI
	wr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn7932(m, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dI
	ws = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn7932(m, ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dI
	Fn8225(m, aw, P, aU, Q)
	a = m.M
	k = dH
	D = wp
	goto e2
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lq
	l2 = m.G1
	if bs != 0 {
		goto gz
	}
	l3 = 24710
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2 + l3
	v3 = m.G25
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, l2+49421, b+192)
	a = m.M
	f2 = fl
	goto ar
gl:
	ll = 1771
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if J != 0 {
		goto gB
	}
	lm = 0
	aD = lm
	aE = d
	aF = ll
	aG = l
	aH = lm
	goto m
gC:
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lh {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = lh + 1
gD:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fh
	li = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < li {
		fi = dz
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = li + 1
	fi = dz
	goto b2
b1:
	if cu < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	vs = m.G1
	vt = m.G25
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.Env.PyErr_Format(m, vu, vs+98363, b+160)
	a = m.M
	goto aq
gk:
	ld = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ld == 2 {
		goto gC
	}
	cu = ld
	goto b1
gE:
	le = 0
	if cu < le {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cu
	lf = m.G1
	if cu == 1 {
		goto gG
	}
	lg = 24710
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf + lg
	vw = m.G25
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, lf+49421, b+176)
	a = m.M
gF:
	aD = le
	aE = d
	aF = 1771
	aG = l
	aH = 0
	goto m
gG:
	lg = 98896
	goto gH
gB:
	ln = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ln {
		goto cc
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lo
	if lo != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cc:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fj
	vz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(vz)+112))
	bs = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bs == fj {
		lq = fj
		goto gI
	}
	lp = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lp
	if lp != 0 {
		goto gJ
	}
	lq = 1
gI:
	lr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lr {
		goto cd
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ls
	if ls != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cd:
	fl = 0
	vA = Fn8220(m)
	a = m.M
	if vA == fl {
		goto gy
	}
	f2 = fl
	goto ar
gJ:
	vB = m.T0[fk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	vC = Fn8223(m, vB, 2)
	a = m.M
	if vC < 0 {
		f2 = J
		goto ar
	}
	lt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lt {
		C = bs
		goto aF
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lu
	if lu != 0 {
		C = bs
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = bs
	goto aF
gp:
	vG = m.Env.PyObject_GetAttr(m, c, ly)
	a = m.M
	aZ = vG
	goto gq
gr:
	lA = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[45])))
	az = Fn7955(m, vI)
	a = m.M
	if az == 0 {
		f0 = 0
		f1 = lA
		goto as
	}
	vJ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[74])))
	vK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(vK)+72))
	if lC == 0 {
		goto gK
	}
	vL = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, az, lB)
	a = m.M
	R = vL
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
	if R == 0 {
		f0 = az
		f1 = lA
		goto as
	}
	lD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lD {
		goto ce
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lE
	if lE != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ce:
	vN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	vO = m.G43
	if vN == vO {
		goto gM
	}
	fn = 0
	cv = R
	lJ = -2147483647
	lK = aS
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fn
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = vQ
	bt = Fn7958(m, cv, lK, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn7932(m, fn)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lL {
		goto cf
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lM
	if lM != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cf:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fo
	if bt == fo {
		goto bK
	}
	vR = Fn8211(m, aZ, bt)
	a = m.M
	if vR == -1 {
		goto bK
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lN {
		goto cg
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lO
	if lO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lP {
		goto ch
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lQ
	if lQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	Fn7932(m, bq)
	a = m.M
	Fn7932(m, fc)
	a = m.M
	Fn7932(m, br)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vT = m.G20
	if vS != vT {
		goto gO
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lR <= dB {
		goto ci
	}
	if dB <= lR>>1 {
		goto ci
	}
	lS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lS {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lS + 1
gP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dB + 1
	vU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dB<<2))) = C
C:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lW
	lX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[39])))
	fq = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[72])))
	vZ = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, vY, fq, vZ)
	a = m.M
	if cw == lW {
		goto gQ
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lY {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lY + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cw
	aA = cw
	goto b5
gK:
	vM = m.Env.PyObject_GetAttr(m, az, lB)
	a = m.M
	R = vM
	goto gL
gM:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lF {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lF + 1
gS:
	lG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lG {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = lG + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dA
	lH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lH {
		goto cj
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lI
	if lI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cj:
	fn = fm
	cv = dA
	lJ = 2
	lK = b + 344
	goto gN
gO:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	fp = 0
	dC = m.Env.PyObject_VectorcallMethod(m, vX, b+344, int32(-2147483646), fp)
	a = m.M
	if dC == fp {
		oV = fp
		goto bM
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lU {
		goto C
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lV
	if lV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto C
ci:
	lT = 0
	vV = m.Env.PyList_Append(m, c, C)
	a = m.M
	if lT <= vV {
		goto C
	}
	oV = lT
	goto bM
gQ:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto ck
	}
	v0 = m.G11
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_GivenExceptionMatches(m, lZ, v1)
	a = m.M
	if v2 != 0 {
		goto gU
	}
	l1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l1
	X = l1
	Y = 1778
	goto e
ck:
	fr = Fn7969(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fr
	if fr != 0 {
		aA = fr
		goto b5
	}
	X = 0
	Y = 1778
	goto e
gU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
gz:
	l3 = 98896
	goto gA
gs:
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < l4 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = l4 + 1
gV:
	l5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < l5 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = l5 + 1
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dE
	l6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l6 {
		goto cl
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l7
	if l7 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cl:
	cx = dE
	bu = dD
	l8 = 2
	l9 = b + 344
	goto gt
gv:
	K = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if K == 0 {
		X = dF
		Y = aB
		goto e
	}
	ms = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ms {
		goto cm
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mt
	if mt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cm:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fw
	wi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(wi)+112))
	bv = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bv
	if bv == fw {
		mv = fw
		goto gX
	}
	mu = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mu
	if mu != 0 {
		goto gY
	}
	mv = 1
gX:
	mw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mw {
		goto cn
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mx
	if mx != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cn:
	my = 0
	wj = Fn8220(m)
	a = m.M
	if wj != 0 {
		X = my
		Y = aB
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mv
	mz = m.G1
	if bv != 0 {
		goto gZ
	}
	mA = 24710
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz + mA
	wk = m.G25
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = m.Env.PyErr_Format(m, wl, mz+49421, b+144)
	a = m.M
	X = my
	Y = aB
	goto e
g1:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cz
	mo = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mo {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = mo + 1
g2:
	fu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fu
	mp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mp {
		fv = cz
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mp + 1
	fv = cz
	goto b8
b7:
	if cy < 3 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	wb = m.G1
	wc = m.G25
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, wb+98363, b+112)
	a = m.M
	X = dF
	Y = aB
	goto e
gu:
	ml = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ml == 2 {
		goto g1
	}
	cy = ml
	goto b7
g3:
	ft = 0
	if cy < ft {
		X = ft
		Y = aB
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	mm = m.G1
	if cy == 1 {
		goto g4
	}
	mn = 24710
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mm + mn
	wf = m.G25
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_Format(m, wg, mm+49421, b+128)
	a = m.M
	X = ft
	Y = aB
	goto e
g4:
	mn = 98896
	goto g5
gY:
	mB = 0
	wn = m.T0[fx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	wo = Fn8223(m, wn, 2)
	a = m.M
	if mB <= wo {
		goto g6
	}
	oX = mB
	oY = aB
	oZ = 0
	o0 = K
	goto bL
gZ:
	mA = 98896
	goto g0
g6:
	mC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mC {
		dH = bv
		goto aH
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mD
	if mD != 0 {
		dH = bv
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	dH = bv
	goto aH
co:
	V = oQ
	W = 1779
	goto f
e3:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	fy = 0
	dK = m.Env.PyObject_VectorcallMethod(m, wy, b+344, int32(-2147483646), fy)
	a = m.M
	if dK == fy {
		oQ = fy
		goto co
	}
	mL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mL {
		goto A
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mM
	if mM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	goto A
bA:
	mK = 0
	ww = m.Env.PyList_Append(m, c, k)
	a = m.M
	if mK <= ww {
		goto A
	}
	oQ = mK
	goto co
e5:
	mN = 0
	mO = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if mN <= mO {
		mP = mO
		goto e6
	}
	V = mN
	W = 1780
	goto f
aI:
	V = 0
	W = cD
	goto f
cp:
	nD = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[39])))
	fH = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[51])))
	xm = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, xl, fH, xm)
	a = m.M
	if cF == 0 {
		goto g7
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nE {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nE + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cF
	a2 = cF
g9:
	xq = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[71])))
	xr = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(xr)+64))
	if nI == 0 {
		goto ha
	}
	xs = m.G1
	xt = m.Env.Py_EnterRecursiveCall(m, xs+15237)
	a = m.M
	if xt != 0 {
		goto aJ
	}
	nJ = 0
	fJ = m.T0[nI].(func(*base.Module, int32, int32, int32) int32)(m, a2, nH, nJ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fJ == nJ {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fJ
	ah = fJ
hc:
	nL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nL {
		goto cq
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nM
	if nM != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cq:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nN
	xy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xz = m.G20
	if xy != xz {
		goto hd
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nO <= dQ {
		goto cr
	}
	if dQ <= nO>>1 {
		goto cr
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nP {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = nP + 1
he:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dQ + 1
	xA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(xA+dQ<<2))) = ah
D:
	nU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nU {
		goto cs
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nV
	if nV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xE = m.G31
	if j == xE {
		goto ct
	}
	xF = m.G30
	if j == xF {
		goto ct
	}
	xG = m.G5
	if j != xG {
		goto hf
	}
ct:
	xH = m.G31
	nY = base.B2i32(j == xH)
hg:
	if nY == 0 {
		a5 = j
		dW = k
		goto cu
	}
	cG = 0
	by = Fn8133(m, j, cG, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	dS = 1786
	if by == cG {
		e = j
		f = cG
		g = k
		h = dS
		goto a
	}
	nZ = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[39])))
	fM = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[63])))
	xJ = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, xI, fM, xJ)
	a = m.M
	if cH == 0 {
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n0 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n0 + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cH
	cI = cH
hj:
	n3 = 0
	n4 = m.Env.PySequence_Contains(m, cI, by)
	a = m.M
	if n4 < n3 {
		e = j
		f = n3
		g = k
		h = dS
		goto a
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < n5 {
		goto cv
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = n6
	if n6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n7 {
		goto cw
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = n8
	if n8 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	if n4 != 1 {
		a5 = j
		dW = k
		goto cu
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fO
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[64])))
	ai = Fn7955(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ai
	aj = 1787
	if ai == fO {
		e = j
		f = fO
		g = k
		h = aj
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	xQ = m.G43
	if xP == xQ {
		goto hk
	}
	a3 = ai
	cK = 0
	dT = -2147483647
	dU = aS
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cK
	x = Fn7958(m, a3, dU, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	Fn7932(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < od {
		goto cx
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oe
	if oe != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cx:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cL
	if x == cL {
		e = j
		f = cL
		g = k
		h = aj
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xR = m.G21
	if of == xR {
		goto hl
	}
	xS = m.G20
	if of != xS {
		goto hm
	}
	og = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if og != 2 {
		cM = og
		goto cy
	}
	oh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oi {
		oj = oh
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oi + 1
	xT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	oj = xT
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dV
	fR = *(*int32)(unsafe.Add(a, uint32(oj)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ok {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = ok + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fR
	cO = dV
cz:
	oq = *(*int32)(unsafe.Add(a, uint32(x)))
	if oq <= 1073741823 {
		goto hp
	}
	cP = b + 332
	a4 = cO
E:
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oI {
		goto cA
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oJ
	if oJ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	oK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oL {
		goto cB
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oM
	if oM != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cB:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oN
	x8 = Fn8211(m, c, a4)
	a = m.M
	if x8 == -1 {
		goto hq
	}
	a5 = oK
	dW = a4
cu:
	dX = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dX
	if dX != 0 {
		goto hr
	}
	e = a5
	f = 0
	g = dW
	h = 1789
	goto a
bC:
	wY = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[44])))
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(wZ)+72))
	if m9 == 0 {
		goto hs
	}
	w0 = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, c, m8)
	a = m.M
	S = w0
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
	cD = 1783
	if S == 0 {
		goto aI
	}
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = na
	nb = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[39])))
	fB = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[45])))
	w3 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, w2, fB, w3)
	a = m.M
	if cE == na {
		goto hu
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nc {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nc + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cE
	a0 = cE
hw:
	w7 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[46])))
	w8 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if ng == 0 {
		goto hx
	}
	w9 = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, a0, nf)
	a = m.M
	T = w9
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
	if T == 0 {
		goto aI
	}
	nh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nh {
		goto cC
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ni
	if ni != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cC:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = nj
	xb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xc = m.G43
	if xb == xc {
		goto hz
	}
	dM = -2147483647
	aC = nj
	a1 = T
	dN = aS
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aC
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = xe
	U = Fn7958(m, a1, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U
	if aC == 0 {
		goto aM
	}
	no = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < no {
		goto aM
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = np
	if np != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nr {
		goto cD
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ns
	if ns != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cD:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = nt
	if U == nt {
		V = nq
		W = cD
		goto f
	}
	xf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	xg = m.G20
	if xf != xg {
		goto hA
	}
	nu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if nu <= dO {
		goto cE
	}
	if dO <= nu>>1 {
		goto cE
	}
	nv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nv {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = nv + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dO + 1
	xh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(xh+dO<<2))) = U
F:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	nz = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < nz {
		goto cF
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = nA
	if nA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	nB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nB {
		goto cG
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nC
	if nC != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cG:
	j = D
	goto cp
e7:
	wE = m.G5
	if s == wE {
		dL = 0
		goto ae
	}
	wF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	wG = m.G17
	if wF != wG {
		goto hC
	}
	wH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if wH != 1 {
		goto hD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fz = cB & 32
	mS = int32(uint32(cB)>>2) & 7
	if mS == 1 {
		goto hE
	}
	if mS != 2 {
		goto hF
	}
	if fz == 0 {
		goto hG
	}
	if cB&64 != 0 {
		goto hH
	}
	mT = 28
hI:
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(s+mT))))
	cC = wI
G:
	if cC == 62 {
		mX = 2
		goto hJ
	}
hD:
	mX = 3
hJ:
	dL = base.B2i32(2 == mX)
	goto ae
hC:
	mY = 0
	wQ = m.Env.PyObject_RichCompare(m, s, mR, int32(2))
	a = m.M
	mZ = Fn8148(m, wQ)
	a = m.M
	if mY <= mZ {
		dL = mZ
		goto ae
	}
	oR = 0
	oS = mQ
	oT = mY
	goto fa
hF:
	if fz == 0 {
		goto hK
	}
	if cB&64 != 0 {
		goto hL
	}
	mV = 28
hM:
	mW = s + mV
hN:
	wP = *(*int32)(unsafe.Add(a, uint32(mW)))
	cC = wP
	goto G
hG:
	wM = *(*int32)(unsafe.Add(a, uint32(s)+28))
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(wM))))
	cC = wN
	goto G
hE:
	if fz == 0 {
		goto hO
	}
	if cB&64 != 0 {
		goto hP
	}
	mU = 28
hQ:
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+mU))))
	cC = wJ
	goto G
hH:
	mT = 20
	goto hI
hO:
	wK = *(*int32)(unsafe.Add(a, uint32(s)+28))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(wK))))
	cC = wL
	goto G
hP:
	mU = 20
	goto hQ
hK:
	wO = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mW = wO
	goto hN
hL:
	mV = 20
	goto hM
e9:
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[65])))
	fA = m.T0[m4].(func(*base.Module, int32, int32) int32)(m, D, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fA
	if fA == 0 {
		V = cA
		W = 1781
		goto f
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < m6 {
		goto cH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = m7
	if m7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	j = fA
	goto cp
hs:
	w1 = m.Env.PyObject_GetAttr(m, c, m8)
	a = m.M
	S = w1
	goto ht
hu:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto cI
	}
	w4 = m.G11
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_GivenExceptionMatches(m, nd, w5)
	a = m.M
	if w6 != 0 {
		goto hR
	}
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ne
	V = ne
	W = cD
	goto f
cI:
	fC = Fn7969(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fC
	if fC == 0 {
		goto aI
	}
	a0 = fC
	goto hw
hR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
hx:
	xa = m.Env.PyObject_GetAttr(m, a0, nf)
	a = m.M
	T = xa
	goto hy
hz:
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nk {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = nk + 1
hS:
	nl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nl {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = nl + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bx
	fD = 2
	fE = b + 344
	nm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nm {
		dM = fD
		aC = bw
		a1 = bx
		dN = fE
		goto aL
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nn
	if nn != 0 {
		dM = fD
		aC = bw
		a1 = bx
		dN = fE
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	dM = fD
	aC = bw
	a1 = bx
	dN = fE
	goto aL
hA:
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = S
	fF = 0
	dP = m.Env.PyObject_VectorcallMethod(m, xk, b+344, int32(-2147483646), fF)
	a = m.M
	if dP == fF {
		V = fF
		W = cD
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < nx {
		goto F
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ny
	if ny != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto F
cE:
	nw = 0
	xi = m.Env.PyList_Append(m, S, U)
	a = m.M
	if xi < nw {
		V = nw
		W = cD
		goto f
	}
	goto F
g7:
	nF = m.Env.PyErr_Occurred(m)
	a = m.M
	if nF == 0 {
		goto cJ
	}
	xn = m.G11
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_GivenExceptionMatches(m, nF, xo)
	a = m.M
	if xp != 0 {
		goto hU
	}
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nG
	e = j
	f = nG
	g = k
	h = 1785
	goto a
cJ:
	fI = Fn7969(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fI
	if fI != 0 {
		a2 = fI
		goto g9
	}
	e = j
	f = 0
	g = k
	h = 1785
	goto a
hU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
aN:
	e = j
	f = fZ
	g = k
	h = 1785
	goto a
ha:
	fK = 0
	fL = m.Env.PyObject_Call(m, a2, nH, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fL
	if fL == fK {
		fZ = fK
		goto aN
	}
	ah = fL
	goto hc
aJ:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nK
	e = j
	f = nK
	g = k
	h = 1785
	goto a
hb:
	xu = m.Env.PyErr_Occurred(m)
	a = m.M
	if xu != 0 {
		goto aJ
	}
	xv = m.G1
	xw = m.G12
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	m.Env.PyErr_SetString(m, xx, xv+46857)
	a = m.M
	goto aJ
hd:
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	nR = 0
	dR = m.Env.PyObject_VectorcallMethod(m, xD, b+344, int32(-2147483646), nR)
	a = m.M
	if dR == nR {
		fZ = nN
		goto aN
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto D
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nT
	if nT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	goto D
cr:
	nQ = 0
	xB = m.Env.PyList_Append(m, c, ah)
	a = m.M
	if xB < nQ {
		fZ = nQ
		goto aN
	}
	goto D
hf:
	nW = 0
	nX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if nW <= nX {
		nY = nX
		goto hg
	}
	e = j
	f = nW
	g = k
	h = 1786
	goto a
hq:
	fY = 0
	be = oK
	bf = c
	ap = oN
	bg = a4
	bU = 1788
	aq = fY
	ar = fY
	as = fY
	goto j
hh:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto cK
	}
	xK = m.G11
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, n1, xL)
	a = m.M
	if xM != 0 {
		goto hV
	}
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n2
	e = j
	f = n2
	g = k
	h = dS
	goto a
cK:
	fN = Fn7969(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fN
	if fN == 0 {
		e = j
		f = cG
		g = k
		h = dS
		goto a
	}
	cI = fN
	goto hj
hV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
hk:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < n9 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = n9 + 1
hW:
	oa = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oa {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = oa + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bz
	fP = 2
	fQ = b + 344
	ob = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ob {
		a3 = bz
		cK = cJ
		dT = fP
		dU = fQ
		goto aK
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oc
	if oc != 0 {
		a3 = bz
		cK = cJ
		dT = fP
		dU = fQ
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	a3 = bz
	cK = cJ
	dT = fP
	dU = fQ
	goto aK
cL:
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
	cP = oG
	a4 = oH
	goto E
hp:
	oD = oq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oD
	oE = b + 332
	if oD != 0 {
		cP = oE
		a4 = cO
		goto E
	}
	oF = x
	oG = oE
	oH = cO
	goto cL
hm:
	L = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = L
	if L == 0 {
		e = j
		f = cL
		g = k
		h = aj
		goto a
	}
	or = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < or {
		goto cM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = os
	if os != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cM:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fU
	x1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(x1)+112))
	bA = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bA
	if bA == fU {
		ou = fU
		goto hY
	}
	ot = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ot
	if ot != 0 {
		goto hZ
	}
	ou = 1
hY:
	ov = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ov {
		goto cN
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ow
	if ow != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cN:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fW
	x2 = Fn8220(m)
	a = m.M
	if x2 != 0 {
		e = j
		f = fW
		g = k
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ou
	ox = m.G1
	if bA != 0 {
		goto h0
	}
	oy = 24710
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ox + oy
	x3 = m.G25
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, ox+49421, b+80)
	a = m.M
	e = j
	f = fW
	g = k
	h = aj
	goto a
h2:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cN
	oo = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oo {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = oo + 1
h3:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fT
	op = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < op {
		cO = cN
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = op + 1
	cO = cN
	goto cz
cy:
	if cM < 3 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xU = m.G1
	xV = m.G25
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+98363, b+48)
	a = m.M
	e = j
	f = cL
	g = k
	h = aj
	goto a
hl:
	ol = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ol == 2 {
		goto h2
	}
	cM = ol
	goto cy
h4:
	fS = 0
	if cM < fS {
		e = j
		f = fS
		g = k
		h = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	om = m.G1
	if cM == 1 {
		goto h5
	}
	on = 24710
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = om + on
	xY = m.G25
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, om+49421, b+64)
	a = m.M
	e = j
	f = fS
	g = k
	h = aj
	goto a
h5:
	on = 98896
	goto h6
hZ:
	oz = 0
	x6 = m.T0[fV].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	x7 = Fn8223(m, x6, 2)
	a = m.M
	if x7 < oz {
		e = j
		f = oz
		g = k
		h = aj
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(L)))
	if oA <= 1073741823 {
		goto h7
	}
	cP = b + 324
	a4 = bA
	goto E
h0:
	oy = 98896
	goto h1
h7:
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oB
	oC = b + 324
	if oB == 0 {
		oF = L
		oG = oC
		oH = bA
		goto cL
	}
	cP = oC
	a4 = bA
	goto E
hr:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oO {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oO + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(dX)+16)) = c
	oP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oP {
		fX = dX
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = oP + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	fX = x9
h9:
	*(*int32)(unsafe.Add(a, uint32(fX)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	c1 = fX
	c2 = a5
	c3 = c
	c4 = dW
	goto aZ
fr:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bC
	pj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pj {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pj + 1
ia:
	bD = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bD
	if bD == 0 {
		al = 0
		p = bC
		goto al
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pk {
		al = bD
		p = bC
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pk + 1
	al = bD
	p = bC
	goto al
cO:
	a6 = qi
	a7 = qj
	a8 = qk
	a9 = 0
	goto am
aO:
	qi = gk
	qj = gl
	qk = 0
	goto cO
cP:
	gk = 0
	gl = 1774
	goto aO
fs:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto ib
	}
	yc = m.G11
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, pn, yd)
	a = m.M
	if ye == 0 {
		goto cP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ib:
	po = Fn7969(m, f4)
	a = m.M
	if po == 0 {
		goto cP
	}
	am = po
	goto bI
ft:
	yi = m.Env.PyObject_GetAttr(m, am, pp)
	a = m.M
	t = yi
	goto fu
fv:
	ps = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ps {
		goto cQ
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pt
	if pt != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cQ:
	if p == t {
		d2 = 1
		goto aP
	}
	yj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+84))
	if -1 < yk {
		goto aQ
	}
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if yl&64 == 0 {
		goto aQ
	}
	ym = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(ym)+84))
	if -1 < pu {
		goto cR
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if yn&64 == 0 {
		goto cR
	}
	pv = 1
	if p == t {
		cR = pv
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if f5 == 0 {
		goto ic
	}
	pw = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	if 1 <= pw {
		goto id
	}
	pA = 0
ie:
	d2 = pA
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pI {
		goto cS
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pJ
	if pJ != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cS:
	if aK == 0 {
		goto cT
	}
	yw = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if yw == al {
		goto cT
	}
	yx = m.Env.PyException_SetTraceback(m, aK, al)
	a = m.M
cT:
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	*(*int32)(unsafe.Add(a, uint32(aW)+88)) = aK
	if d3 == 0 {
		goto aR
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pK {
		goto aR
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pL
	if pL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aR:
	if p == 0 {
		goto aS
	}
	pM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pM {
		goto aS
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pN
	if pN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	if al == 0 {
		goto aT
	}
	pO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pO {
		goto aT
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pP
	if pP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aL
	if d2 == aL {
		gk = aL
		gl = bB
		goto aO
	}
	d4 = m.G1
	Fn7966(m, d4+36212, bB, d4+1698)
	a = m.M
	Fn8126(m, aW, b+320, b+340, b+336)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[39])))
	gg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	yz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, yy, gg, yz)
	a = m.M
	if cT == 0 {
		goto ig
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pQ {
		an = cT
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pQ + 1
	an = cT
cU:
	yD = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[50])))
	yE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if pU == 0 {
		goto ih
	}
	yF = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, an, pT)
	a = m.M
	N = yF
ii:
	if N != 0 {
		goto ij
	}
	qi = aL
	qj = 1775
	qk = an
	goto cO
aQ:
	yv = m.Env.PyErr_GivenExceptionMatches(m, p, t)
	a = m.M
	d2 = yv
	goto aP
cR:
	if pu&67108864 == 0 {
		goto aQ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= f9 {
		goto ik
	}
	gf = 0
cV:
	d2 = gf
	goto aP
q:
	pA = cR
	goto ie
ic:
	f8 = p
il:
	if f8 == 0 {
		goto im
	}
	pz = *(*int32)(unsafe.Add(a, uint32(f8)+128))
	if pz != t {
		f8 = pz
		goto il
	}
	cR = pv
	goto q
id:
	f6 = f5 + 16
	f7 = pw + -1
in:
	px = *(*int32)(unsafe.Add(a, uint32(f6)))
	py = base.B2i32(px == t)
	if px == t {
		cR = py
		goto q
	}
	if f7 != 0 {
		f6 = f6 + 4
		f7 = f7 + -1
		goto in
	}
	cR = py
	goto q
im:
	yo = m.G14
	cR = base.B2i32(t == yo)
	goto q
ik:
	ga = t + 16
	pB = f9
io:
	yp = *(*int32)(unsafe.Add(a, uint32(ga)))
	if p == yp {
		goto ip
	}
	pC = pB + -1
	if pC != 0 {
		ga = ga + 4
		pB = pC
		goto io
	}
	gb = 0
iq:
	bE = *(*int32)(unsafe.Add(a, uint32(t+16+gb<<2)))
	yq = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+84))
	if -1 < yr {
		goto r
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if ys&64 == 0 {
		goto r
	}
	d1 = 1
	if p == bE {
		cS = d1
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if gc == 0 {
		goto ir
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if pD < 1 {
		goto r
	}
	gd = gc + 16
	pE = pD
is:
	yt = *(*int32)(unsafe.Add(a, uint32(gd)))
	if yt == bE {
		cS = d1
		goto s
	}
	pF = pE + -1
	if pF == 0 {
		goto r
	}
	gd = gd + 4
	pE = pF
	goto is
ip:
	gf = 1
	goto cV
s:
	gf = cS
	goto cV
it:
	cS = 0
	goto s
r:
	pH = gb + 1
	if pH != f9 {
		gb = pH
		goto iq
	}
	goto it
ir:
	ge = p
iu:
	if ge == 0 {
		goto iv
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ge)+128))
	if pG != bE {
		ge = pG
		goto iu
	}
	cS = d1
	goto s
iv:
	yu = m.G14
	if bE == yu {
		cS = d1
		goto s
	}
	goto r
i:
	gk = bH
	gl = 1775
	goto aO
ig:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR == 0 {
		goto iw
	}
	yA = m.G11
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = m.Env.PyErr_GivenExceptionMatches(m, pR, yB)
	a = m.M
	if yC == 0 {
		bH = aL
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iw:
	pS = Fn7969(m, gg)
	a = m.M
	if pS == 0 {
		bH = aL
		goto i
	}
	an = pS
	goto cU
ih:
	yG = m.Env.PyObject_GetAttr(m, an, pT)
	a = m.M
	N = yG
	goto ii
ij:
	pV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pV {
		goto cW
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pW
	if pW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cW:
	yH = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[77])))
	pX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pX {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = pX + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ak
	yI = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bF
	gh = 0
	aM = m.Env.PyObject_VectorcallMethod(m, yJ, b+344, int32(-2147483646), gh)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pY {
		goto cX
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = pZ
	if pZ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cX:
	p0 = 1776
	if aM == 0 {
		a6 = N
		a7 = p0
		a8 = 0
		a9 = gh
		goto am
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	yK = m.G17
	if p1 == yK {
		goto iy
	}
	yL = m.G5
	if aM != yL {
		p2 = m.G1
		yM = *(*int32)(unsafe.Add(a, uint32(p1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p2 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = yM
		yN = m.G10
		yO = *(*int32)(unsafe.Add(a, uint32(yN)))
		yP = m.Env.PyErr_Format(m, yO, p2+24481, b+32)
		a = m.M
		a6 = N
		a7 = p0
		a8 = aM
		a9 = gh
		goto am
	}
iy:
	yQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	yR = m.G43
	if yQ == yR {
		goto iz
	}
	cU = N
	bG = 0
	p7 = -2147483647
	p8 = aS
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bG
	cV = Fn7958(m, cU, p8, p7)
	a = m.M
	if bG == 0 {
		goto aU
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < p9 {
		goto aU
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qa
	if qa != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qb {
		goto cY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qc
	if qc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cY:
	qd = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < qd {
		goto cZ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = qe
	if qe != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cZ:
	cW = 0
	if cV == cW {
		bH = cW
		goto i
	}
	qf = 0
	Fn8001(m, cV, qf, qf)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qg {
		bH = cW
		goto i
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qh
	if qh != 0 {
		bH = cW
		goto i
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bH = cW
	goto i
iz:
	gi = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p3 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < p3 {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = p3 + 1
iB:
	p4 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < p4 {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = p4 + 1
iC:
	p5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p5 {
		goto c0
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = p6
	if p6 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c0:
	cU = gi
	bG = gj
	p7 = 2
	p8 = b + 344
	goto iA
c1:
	E = rv
	F = 1762
	goto c
eG:
	gp = 0
	gq = m.Env.PyObject_Call(m, ba, qC, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gq
	if gq == gp {
		rv = gp
		goto c1
	}
	ao = gq
	goto eI
Y:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qF
	E = qF
	F = 1762
	goto c
eH:
	yW = m.Env.PyErr_Occurred(m)
	a = m.M
	if yW != 0 {
		goto Y
	}
	yX = m.G1
	yY = m.G12
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	m.Env.PyErr_SetString(m, yZ, yX+46857)
	a = m.M
	goto Y
eJ:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	d8 = m.Env.PyObject_VectorcallMethod(m, y5, b+344, int32(-2147483646), int32(0))
	a = m.M
	if d8 != 0 {
		goto iD
	}
	gw = 0
	gx = 1762
	gy = gr
	goto bv
bt:
	qK = 0
	y3 = m.Env.PyList_Append(m, c, ao)
	a = m.M
	if y3 < qK {
		rv = qK
		goto c1
	}
	goto y
iD:
	qL = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < qL {
		goto y
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = qM
	if qM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto y
eL:
	y9 = m.Env.PyObject_GetAttr(m, c, qP)
	a = m.M
	Z = y9
	goto eM
eN:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = qR
	qS = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[39])))
	gs = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[45])))
	zb = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, za, gs, zb)
	a = m.M
	if cY == qR {
		goto iE
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < qT {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = qT + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cY
	bb = cY
iG:
	zf = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[46])))
	zg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(zg)+72))
	if qX == 0 {
		goto iH
	}
	zh = m.T0[qX].(func(*base.Module, int32, int32) int32)(m, bb, qW)
	a = m.M
	aa = zh
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aa
	if aa == 0 {
		goto c2
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qY {
		goto c3
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qZ
	if qZ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
c3:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = q0
	zj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	zk = m.G43
	if zj == zk {
		goto iJ
	}
	cZ = aa
	q5 = b + 348
	bQ = q0
	q6 = -2147483647
iK:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bQ
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = zm
	ab = Fn7958(m, cZ, q5, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ab
	if bQ == 0 {
		goto aV
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < q7 {
		goto aV
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = q8
	if q8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aV:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ra {
		goto c4
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = rb
	if rb != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
c4:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = rc
	if ab == rc {
		E = q9
		F = bP
		goto c
	}
	zn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	zo = m.G20
	if zn != zo {
		goto iL
	}
	rd = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if rd <= eb {
		goto c5
	}
	if eb <= rd>>1 {
		goto c5
	}
	re = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < re {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = re + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eb + 1
	zp = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(zp+eb<<2))) = ab
H:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ri = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ri {
		goto c6
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rj
	if rj != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	rk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < rk {
		goto c7
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = rl
	if rl != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c7:
	rm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+56))
	if rn == 0 {
		goto iN
	}
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	if ro != 0 {
		goto iO
	}
iN:
	zt = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = zt
	zu = m.G1
	zv = m.G10
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	zx = m.Env.PyErr_Format(m, zw, zu+67404, b+256)
	a = m.M
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = rp
	E = rp
	F = 1765
	goto c
c2:
	E = 0
	F = bP
	goto c
iE:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto c8
	}
	zc = m.G11
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = m.Env.PyErr_GivenExceptionMatches(m, qU, zd)
	a = m.M
	if ze != 0 {
		goto iP
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = qV
	E = qV
	F = bP
	goto c
c8:
	gt = Fn7969(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gt
	if gt == 0 {
		goto c2
	}
	bb = gt
	goto iG
iP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c8
iH:
	zi = m.Env.PyObject_GetAttr(m, bb, qW)
	a = m.M
	aa = zi
	goto iI
iJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < q1 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = q1 + 1
iQ:
	q2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < q2 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = q2 + 1
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ea
	q3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < q3 {
		goto c9
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = q4
	if q4 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
c9:
	cZ = ea
	q5 = b + 344
	bQ = d9
	q6 = 2
	goto iK
iL:
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Z
	gu = 0
	ec = m.Env.PyObject_VectorcallMethod(m, zs, b+344, int32(-2147483646), gu)
	a = m.M
	if ec == gu {
		E = gu
		F = bP
		goto c
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rg {
		goto H
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rh
	if rh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto H
c5:
	rf = 0
	zq = m.Env.PyList_Append(m, Z, ab)
	a = m.M
	if zq < rf {
		E = rf
		F = bP
		goto c
	}
	goto H
iO:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[65])))
	aN = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, l, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aN
	rq = 0
	if aN == 0 {
		E = rq
		F = 1765
		goto c
	}
	rr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rr {
		goto da
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rs
	if rs != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
da:
	bR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	if bR == 0 {
		e = aN
		f = rq
		g = d
		h = 1766
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rt {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rt + 1
iS:
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = c
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ru {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ru + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if c != 0 {
		c1 = bR
		c2 = aN
		c3 = c
		c4 = d
		goto aZ
	}
	c5 = bR
	aP = aN
	aQ = d
	goto t
dA:
	zD = m.Env.PyObject_GetAttr(m, bc, rx)
	a = m.M
	ac = zD
	goto dB
dC:
	rz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < rz {
		goto db
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rA
	if rA != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
db:
	zE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bd
	rB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rB {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = rB + 1
iU:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = i
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bd
	gB = 0
	aO = m.Env.PyObject_VectorcallMethod(m, zG, b+344, int32(-2147483646), gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aO
	rC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rC {
		goto dc
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = rD
	if rD != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	if aO == 0 {
		e = i
		f = gB
		g = d
		h = 1756
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	zH = m.G17
	if rE == zH {
		goto iV
	}
	zI = m.G5
	if aO != zI {
		rF = m.G1
		zJ = *(*int32)(unsafe.Add(a, uint32(rE)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = rF + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = zJ
		zK = m.G10
		zL = *(*int32)(unsafe.Add(a, uint32(zK)))
		zM = m.Env.PyErr_Format(m, zL, rF+24481, b)
		a = m.M
		e = i
		f = gB
		g = d
		h = 1756
		goto a
	}
iV:
	zN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zO = m.G43
	if zN == zO {
		goto iW
	}
	c0 = ac
	bS = 0
	rK = b + 348
	rL = -2147483647
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bS
	bT = Fn7958(m, c0, rK, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	if bS == 0 {
		goto aW
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rM {
		goto aW
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rN
	if rN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	rO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < rO {
		goto dd
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rP
	if rP != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rQ {
		goto de
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rR
	if rR != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
de:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gC
	if bT == gC {
		e = i
		f = gC
		g = d
		h = gA
		goto a
	}
	gD = 0
	Fn8001(m, bT, gD, gD)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rS {
		goto df
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rT
	if rT != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	e = i
	f = gD
	g = d
	h = gA
	goto a
iW:
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rG {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = rG + 1
iY:
	rH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rH {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = rH + 1
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ee
	rI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < rI {
		goto dg
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = rJ
	if rJ != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dg:
	c0 = ee
	bS = ed
	rK = b + 344
	rL = 2
	goto iX
}
