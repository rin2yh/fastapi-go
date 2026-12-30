//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p7"
	"unsafe"
)

func Fn978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn965(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+58076, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn1628(m *base.Module, l0 int32) int32 {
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
	eZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1]))) = l0
	c9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[2]))) = c9
	dJ = 0
	if c9 != 0 {
		goto bW
	}
	d = dJ
	e = 1
a:
	zd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[1])))
	if of == 0 {
		goto bX
	}
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[2])))
	if d^1|base.B2i32(zf == 0) != 0 {
		dI = of
		goto bY
	}
	eX = m.G1
	Fn1645(m, eX+19152, e, eX+2171)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	if og == 0 {
		goto k
	}
	dI = og
bY:
	zg = m.G1
	*(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1]))) = 0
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
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[1])))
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
	m.Env.PyErr_SetString(m, oo, om+89982)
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
	e4 = m.Env.PyImport_AddModuleRef(m, e3+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[3]))) = e4
	if e4 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e5 = m.G1
	e6 = m.Env.PyImport_AddModuleRef(m, e5+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[4]))) = e6
	if e6 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e7 = 0
	dK = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	oq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[3])))
	or = m.Env.PyObject_SetAttrString(m, op, dK+76223, oq)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM + 19157
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM + 49329
	e9 = c + 48
	ot = m.Env.PyOS_snprintf(m, e9, int32(200), dM+66380, c+e8)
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
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[5]))) = fc
	if fc == 0 {
		d = fb
		e = 1
		goto a
	}
	fd = 0
	fe = m.G1
	ff = m.Env.PyBytes_FromStringAndSize(m, fe+95378, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[6]))) = ff
	if ff == 0 {
		d = fd
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	fi = m.Env.PyUnicode_FromStringAndSize(m, fh+95378, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[7]))) = fi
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
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow+134272+dP))))
	bu = fk
	da = ox | 65280
	aM = dP + 1
b4:
	if da&1 == 0 {
		goto b5
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+134272+aM))))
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
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD+133584+de))))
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
	fn = oA + 134272 + aM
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
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(oB+134272+aM+2))))
	dR = aM + 3
	db = oC
	dS = ca<<7&16256 + dQ
	goto Z
b8:
	za = m.G1
	zb = m.G6
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	m.Env.PyErr_SetString(m, zc, za+64509)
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
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+134192+dh+68))))
	fx = m.Env.PyBytes_FromStringAndSize(m, b9+dX, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv+825076+dh+868))) = fx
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
	*(*int32)(unsafe.Add(a, uint32(oG+825076+de+200))) = dg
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
	oI = *(*int32)(unsafe.Add(a, uint32(oH+825076+d0)))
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
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[8]))) = fE
	if fE == 0 {
		d = dj
		e = di
		goto a
	}
	oL = m.G1
	fF = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[9]))) = fF
	if fF == 0 {
		d = dj
		e = di
		goto a
	}
	oM = m.G1
	fG = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[10]))) = fG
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
	cb = m.Env.PyUnicode_FromStringAndSize(m, oO+82819, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[11]))) = fK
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
	fQ = Fn1629(m, 0, fP+654800, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[12]))) = fQ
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[11]))) = fN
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
	oX = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[12])))
	fU = Fn1629(m, oX, d1+654888, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[13]))) = fU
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[14])))
	if o0 == 0 {
		goto cn
	}
	d2 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[15])))
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[16])))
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
	o6 = m.Env.PyDict_GetItemString(m, d3, o5+19157)
	a = m.M
	if o6 != 0 {
		goto co
	}
	fV = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	o8 = m.Env.PyDict_SetItemString(m, d3, fV+19157, o7)
	a = m.M
	if o8 < 0 {
		goto e
	}
co:
	o9 = Fn1630(m)
	a = m.M
	if o9 < 0 {
		goto e
	}
	pa = Fn1631(m)
	a = m.M
	if pa < 0 {
		goto e
	}
	pb = Fn1632(m)
	a = m.M
	if pb < 0 {
		goto e
	}
	pc = Fn1633(m)
	a = m.M
	if pc < 0 {
		goto e
	}
	pd = Fn1634(m)
	a = m.M
	if pd < 0 {
		goto e
	}
	pe = Fn1635(m)
	a = m.M
	if pe < 0 {
		goto e
	}
	dk = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[17])))
	bv = Fn1636(m, pg, dk, dk)
	a = m.M
	if bv == dk {
		goto e
	}
	fW = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[2])))
	pi = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[17])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[18])))
	bw = Fn1636(m, pl, dl, dl)
	a = m.M
	if bw == 0 {
		d = 1
		e = 2
		goto a
	}
	fZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[2])))
	pn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[18])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pp
	ce = 1
	pq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[20])))
	aN = Fn1636(m, pq, c+48, ce)
	a = m.M
	if aN == 0 {
		d = ce
		e = 3
		goto a
	}
	f3 = 3
	pr = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[19])))
	bx = Fn1637(m, aN, f4)
	a = m.M
	if bx == 0 {
		D = aN
		E = f3
		F = dl
		goto g
	}
	f5 = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[2])))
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
	pv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[23])))
	W = Fn1636(m, px, c+48, 2)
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[22])))
	dm = 4
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[21])))
	by = Fn1637(m, W, gc)
	a = m.M
	if by == 0 {
		S = W
		T = dm
		goto h
	}
	gd = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[2])))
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
	bz = Fn1637(m, W, gb)
	a = m.M
	if bz == 0 {
		S = W
		T = dm
		goto h
	}
	gg = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[2])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[26])))
	X = Fn1636(m, pG, c+48, 2)
	a = m.M
	if X == 0 {
		d = ce
		e = 5
		goto a
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[25])))
	dn = 5
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[24])))
	bA = Fn1637(m, X, gn)
	a = m.M
	if bA == 0 {
		S = X
		T = dn
		goto h
	}
	gp = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[2])))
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
	bB = Fn1637(m, X, gm)
	a = m.M
	if bB == 0 {
		S = X
		T = dn
		goto h
	}
	gs = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[2])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[29])))
	Y = Fn1636(m, pP, c+48, 2)
	a = m.M
	if Y == 0 {
		d = ce
		e = 6
		goto a
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[28])))
	do = 6
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[27])))
	bC = Fn1637(m, Y, gz)
	a = m.M
	if bC == 0 {
		S = Y
		T = do
		goto h
	}
	gA = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[2])))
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
	bD = Fn1637(m, Y, gy)
	a = m.M
	if bD == 0 {
		S = Y
		T = do
		goto h
	}
	gD = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[2])))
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
	pW = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pW
	gJ = 1
	pX = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[31])))
	aO = Fn1636(m, pX, c+48, gJ)
	a = m.M
	if aO == 0 {
		d = gJ
		e = 8
		goto a
	}
	gK = 8
	pY = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[30])))
	bE = Fn1637(m, aO, gL)
	a = m.M
	if bE == 0 {
		S = aO
		T = gK
		goto h
	}
	gM = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[2])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p2
	gS = 1
	p3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[33])))
	aP = Fn1636(m, p3, c+48, gS)
	a = m.M
	if aP == 0 {
		d = gS
		e = 9
		goto a
	}
	gT = 9
	p4 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[32])))
	bF = Fn1637(m, aP, gU)
	a = m.M
	if bF == 0 {
		S = aP
		T = gT
		goto h
	}
	gV = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[2])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p8
	g1 = 1
	p9 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[35])))
	aQ = Fn1636(m, p9, c+48, g1)
	a = m.M
	if aQ == 0 {
		d = g1
		e = 10
		goto a
	}
	g2 = 10
	qa = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[34])))
	bG = Fn1637(m, aQ, g3)
	a = m.M
	if bG == 0 {
		S = aQ
		T = g2
		goto h
	}
	g4 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[2])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qe
	k = 1
	qf = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[37])))
	aR = Fn1636(m, qf, c+48, k)
	a = m.M
	if aR == 0 {
		d = k
		e = 11
		goto a
	}
	ha = 11
	qg = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[36])))
	bH = Fn1637(m, aR, hb)
	a = m.M
	if bH == 0 {
		S = aR
		T = ha
		goto h
	}
	hc = 0
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[2])))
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
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[18])))
	aq = Fn1638(m, ql)
	a = m.M
	if aq == 0 {
		d = k
		e = 13
		goto a
	}
	qm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[38])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[39])))
	qs = m.Env.PyObject_RichCompare(m, aS, qr, int32(5))
	a = m.M
	hl = Fn1639(m, qs)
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
	qt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[17])))
	aT = Fn1636(m, qu, c+48, 1)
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
	qz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[41])))
	aU = Fn1636(m, qA, c+48, 1)
	a = m.M
	if aU != 0 {
		goto cz
	}
	d = 1
	e = 19
	goto a
cx:
	qv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[40])))
	bI = Fn1637(m, aT, hp)
	a = m.M
	if bI == 0 {
		h = 14
		i = aT
		j = dp
		goto b
	}
	hq = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[2])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	bJ = Fn1637(m, aU, hw)
	a = m.M
	if bJ == 0 {
		h = 19
		i = aU
		j = dp
		goto b
	}
	hx = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[2])))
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
	qF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[42])))
	qG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[43])))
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
	qI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[44])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[27])))
	qK = m.Env.PyDict_SetItem(m, G, qI, qJ)
	a = m.M
	if qK < d8 {
		h = d7
		i = G
		j = d8
		goto b
	}
	cf = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[45])))
	qM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[46])))
	qN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[2])))
	qO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	ar = Fn1640(m, cf+654528, qL, qM, qN, qO)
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
	qQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[2])))
	qR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[45])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[48])))
	qU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[49])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[44])))
	qX = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[49])))
	qY = m.Env.PyDict_SetItem(m, H, qW, qX)
	a = m.M
	if qY < ea {
		D = H
		E = d9
		F = ea
		goto g
	}
	ch = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[50])))
	q0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[46])))
	q1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	q2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[51])))
	as = Fn1640(m, ch+654544, qZ, q0, q1, q2)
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
	q4 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[2])))
	q5 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[50])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[52])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[46])))
	b = Fn1641(m, q7, q8)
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
	q9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[53])))
	ra = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[54])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[55])))
	rd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[54])))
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
	rf = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[56])))
	rg = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[54])))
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
	ri = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[57])))
	rj = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[54])))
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
	rl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[58])))
	rm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[54])))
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
	ro = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[59])))
	rp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[60])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[61])))
	rs = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[62])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[42])))
	rv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[43])))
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
	rx = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[63])))
	ry = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[62])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[64])))
	rB = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[62])))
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
	rD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[65])))
	rE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[62])))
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
	rG = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[66])))
	rH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[62])))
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
	rJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[67])))
	rK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[62])))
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
	rM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[68])))
	rN = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[62])))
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
	rP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[69])))
	rQ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[70])))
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
	rS = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[71])))
	rT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[70])))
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
	rV = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[72])))
	rW = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[73])))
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
	rY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[74])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[62])))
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
	r1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[75])))
	r2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[76])))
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
	r4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[77])))
	r5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[78])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[79])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[22])))
	bK = Fn1638(m, sd)
	a = m.M
	if bK == 0 {
		aB = ec
		aC = b
		goto l
	}
	se = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = se
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	sf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[80])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[53])))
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
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[22])))
	bL = Fn1638(m, sm)
	a = m.M
	if bL == 0 {
		aB = ed
		aC = b
		goto l
	}
	sn = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sn
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dr
	so = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[80])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[55])))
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
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[22])))
	bM = Fn1638(m, sv)
	a = m.M
	if bM == 0 {
		aB = ee
		aC = b
		goto l
	}
	sw = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sw
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ds
	sx = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[80])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[56])))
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
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[22])))
	bN = Fn1638(m, sE)
	a = m.M
	if bN == 0 {
		aB = ef
		aC = b
		goto l
	}
	sF = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sF
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dt
	sG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[80])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[57])))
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
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[22])))
	bO = Fn1638(m, sN)
	a = m.M
	if bO == 0 {
		aB = eg
		aC = b
		goto l
	}
	sO = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sO
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	sP = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[80])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[58])))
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
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[22])))
	bP = Fn1638(m, sW)
	a = m.M
	if bP == 0 {
		aB = eh
		aC = b
		goto l
	}
	sX = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sX
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dv
	sY = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[80])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[59])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[61])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[42])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[63])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[64])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[65])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[66])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[67])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[68])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[69])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[71])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[72])))
	if uc != ud {
		goto du
	}
	uf = m.G12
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
	uh = m.G12
	ui = m.Env.PyObject_SetItem(m, b, j5, uh)
	a = m.M
	j6 = ui
	goto dv
dw:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uk = m.G9
	ul = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[74])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[75])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[77])))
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
	uE = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[52])))
	uF = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[5])))
	I = Fn1642(m, uE, uF, b)
	a = m.M
	if I == 0 {
		nS = ei
		goto aj
	}
	uG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dw = 35
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[21])))
	bQ = Fn1638(m, uI)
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
	uJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uJ
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dx
	uK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[81])))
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
	bR = Fn1643(m, cj, c+52, -2147483647)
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
	uL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[2])))
	uM = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[52])))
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
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[52])))
	bS = Fn1638(m, uP)
	a = m.M
	if bS == 0 {
		d = k
		e = 59
		goto a
	}
	uQ = m.G43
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
	uR = m.G31
	bU = Fn1644(m, uR, bT)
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
	uS = m.G34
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
	bW = Fn1644(m, uT, bV)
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
	uU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[2])))
	uV = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[82])))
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
	uX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[2])))
	uY = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[83])))
	uZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[10])))
	u0 = m.Env.PyDict_SetItem(m, uX, uY, uZ)
	a = m.M
	if !(0 <= u0) {
		d = k
		e = 60
		goto a
	}
	kK = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[84])))
	u2 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[46])))
	g = Fn1641(m, u1, u2)
	a = m.M
	if g == 0 {
		d = k
		e = 63
		goto a
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u4 = m.G9
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[85])))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[86])))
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
	u7 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[42])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[49])))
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
	va = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[44])))
	vb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[87])))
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
	vd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[88])))
	ve = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[46])))
	vf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[2])))
	vg = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	ag = Fn1640(m, ck+654560, vd, ve, vf, vg)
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
	kS = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[90])))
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
	vn = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[44])))
	vo = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[91])))
	vp = m.Env.PyDict_SetItem(m, at, vn, vo)
	a = m.M
	if vp < kY {
		goto bg
	}
	cm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[92])))
	vr = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[46])))
	vs = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	vt = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93])))
	ah = Fn1640(m, cm+654576, vq, vr, vs, vt)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[94])))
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
	vA = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[95])))
	vB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[96])))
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
	vD = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[44])))
	vE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[73])))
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
	vG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[97])))
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[46])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[98])))
	ai = Fn1640(m, co+654592, vG, vH, vI, vJ)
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
	k8 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[99])))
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
	vQ = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[84])))
	vR = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[5])))
	a8 = Fn1642(m, vQ, vR, g)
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
	vT = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[2])))
	vU = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[84])))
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
	vW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[100])))
	vX = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[52])))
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
	vZ = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[44])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[101])))
	v1 = m.Env.PyDict_SetItem(m, L, vZ, v0)
	a = m.M
	if v1 < eq {
		b5 = ep
		b6 = L
		b7 = eq
		goto n
	}
	cq = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[46])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[2])))
	v5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103])))
	au = Fn1640(m, cq+654608, v2, v3, v4, v5)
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
	v7 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[2])))
	v8 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[102])))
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
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[104])))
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
	we = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[100])))
	wf = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[52])))
	wg = m.Env.PyDict_SetItem(m, N, we, wf)
	a = m.M
	if wg < lt {
		dy = lt
		goto v
	}
	lv = 0
	lw = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[104])))
	wi = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[105])))
	wj = m.Env.PyDict_SetItem(m, N, wh, wi)
	a = m.M
	if wj < lv {
		dy = lv
		goto v
	}
	er = 0
	lx = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[44])))
	wl = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[36])))
	wm = m.Env.PyDict_SetItem(m, N, wk, wl)
	a = m.M
	if wm < er {
		dy = er
		goto v
	}
	cs = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[106])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[46])))
	wp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	wq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[107])))
	aj = Fn1640(m, cs+654624, wn, wo, wp, wq)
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
	ws = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[2])))
	wt = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[106])))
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
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[108])))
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
	wz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[100])))
	wA = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[52])))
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
	wC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[108])))
	wD = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[105])))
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
	wF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[44])))
	wG = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[73])))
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
	wI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[109])))
	wJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[46])))
	wK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[2])))
	wL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[110])))
	ak = Fn1640(m, ct+654640, wI, wJ, wK, wL)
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
	wN = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[2])))
	wO = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[109])))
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
	wQ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[100])))
	wR = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[52])))
	wS = m.Env.PyDict_SetItem(m, al, wQ, wR)
	a = m.M
	if wS < lX {
		eO = lX
		goto J
	}
	eu = 0
	lZ = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[44])))
	wU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[73])))
	wV = m.Env.PyDict_SetItem(m, al, wT, wU)
	a = m.M
	if wV < eu {
		eO = eu
		goto J
	}
	cu = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	wX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[46])))
	wY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[2])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	av = Fn1640(m, cu+654656, wW, wX, wY, wZ)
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
	w1 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	w2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[111])))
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
	w4 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[100])))
	w5 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[52])))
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
	w7 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[44])))
	w8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[34])))
	w9 = m.Env.PyDict_SetItem(m, O, w7, w8)
	a = m.M
	if w9 < ew {
		b5 = ev
		b6 = O
		b7 = ew
		goto n
	}
	cw = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[113])))
	xb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[46])))
	xc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2])))
	xd = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[114])))
	aw = Fn1640(m, cw+654672, xa, xb, xc, xd)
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
	xf = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[2])))
	xg = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[113])))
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
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[24])))
	a9 = Fn1638(m, xj)
	a = m.M
	if a9 == 0 {
		d = k
		e = 142
		goto a
	}
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[83])))
	bY = Fn1638(m, xl)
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
	ba = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[115])))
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
	xn = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[116])))
	xo = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[84])))
	xp = m.Env.PyDict_SetItem(m, am, xn, xo)
	a = m.M
	if xp < mn {
		eK = mn
		goto M
	}
	ey = 0
	mp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[44])))
	xr = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[73])))
	xs = m.Env.PyDict_SetItem(m, am, xq, xr)
	a = m.M
	if xs < ey {
		eK = ey
		goto M
	}
	cy = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[117])))
	xu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[46])))
	xv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	xw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[118])))
	bc = Fn1640(m, cy+654688, xt, xu, xv, xw)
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
	bZ = Fn1643(m, bb, c+52, -2147483647)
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
	xy = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[2])))
	xz = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[117])))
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
	xB = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[42])))
	xC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[43])))
	xD = m.Env.PyDict_SetItem(m, an, xB, xC)
	a = m.M
	if xD < my {
		eJ = my
		goto O
	}
	ez = 0
	mA = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[44])))
	xF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[73])))
	xG = m.Env.PyDict_SetItem(m, an, xE, xF)
	a = m.M
	if xG < ez {
		eJ = ez
		goto O
	}
	cA = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[119])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	xK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[120])))
	ax = Fn1640(m, cA+654704, xH, xI, xJ, xK)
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
	xM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[2])))
	xN = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[119])))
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
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[24])))
	bd = Fn1638(m, xQ)
	a = m.M
	if bd == 0 {
		d = k
		e = 172
		goto a
	}
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[83])))
	b0 = Fn1638(m, xS)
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
	be = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[115])))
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
	xU = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[116])))
	xV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[84])))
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
	xX = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[44])))
	xY = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[73])))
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
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[121])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[122])))
	bf = Fn1640(m, cC+654720, x0, x1, x2, x3)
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
	b1 = Fn1643(m, ao, c+52, -2147483647)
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
	x5 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[2])))
	x6 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[121])))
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
	x8 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[42])))
	x9 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[43])))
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
	yb = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[44])))
	yc = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[73])))
	yd = m.Env.PyDict_SetItem(m, Q, yb, yc)
	a = m.M
	if yd < eE {
		cM = Q
		cN = eD
		cO = eE
		goto r
	}
	cE = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[123])))
	yf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[46])))
	yg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[2])))
	yh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[124])))
	ay = Fn1640(m, cE+654736, ye, yf, yg, yh)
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
	yj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[2])))
	yk = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[123])))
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
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[24])))
	bg = Fn1638(m, yn)
	a = m.M
	if bg == 0 {
		d = k
		e = 202
		goto a
	}
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[83])))
	b2 = Fn1638(m, yp)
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
	bh = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[115])))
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
	yr = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[116])))
	ys = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[84])))
	yt = m.Env.PyDict_SetItem(m, ap, yr, ys)
	a = m.M
	if yt < nh {
		eI = nh
		goto S
	}
	eG = 0
	nj = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[44])))
	yv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[73])))
	yw = m.Env.PyDict_SetItem(m, ap, yu, yv)
	a = m.M
	if yw < eG {
		eI = eG
		goto S
	}
	cG = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[125])))
	yy = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[46])))
	yz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[2])))
	yA = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[126])))
	bj = Fn1640(m, cG+654752, yx, yy, yz, yA)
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
	b3 = Fn1643(m, bi, c+52, -2147483647)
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
	yC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[2])))
	yD = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[125])))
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
	yF = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[42])))
	yG = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[43])))
	yH = m.Env.PyDict_SetItem(m, R, yF, yG)
	a = m.M
	if yH < 0 {
		U = eH
		V = R
		goto j
	}
	ns = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[44])))
	yJ = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[73])))
	yK = m.Env.PyDict_SetItem(m, R, yI, yJ)
	a = m.M
	if yK < 0 {
		U = eH
		V = R
		goto j
	}
	cI = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[127])))
	yM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[46])))
	yN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	yO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[128])))
	az = Fn1640(m, cI+654768, yL, yM, yN, yO)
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
	yQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[2])))
	yR = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[127])))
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
	yT = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[100])))
	yU = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[52])))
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
	yW = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[44])))
	yX = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[62])))
	yY = m.Env.PyDict_SetItem(m, aa, yW, yX)
	a = m.M
	if yY < 0 {
		goto bR
	}
	cK = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[129])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[46])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	y2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[130])))
	aA = Fn1640(m, cK+654784, yZ, y0, y1, y2)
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
	y4 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[2])))
	y5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[129])))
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
	y7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[2])))
	y8 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, zk, zi+19152)
	a = m.M
	goto k
bZ:
	oj = 0
	goto b0
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, IW, b, c, ak, cQ, IX, IY, nI, gO, IZ, I0, I1, eg, I2, I3 int32
	var nJ, I4, nK, I5, I6, aM, nL, nM, nN, I7, I8, eh, nO, nP, gP, nQ int32
	var nR, nS, I9, Ja, Jb, Jc, cd, Jd, nT, nU, nV, Je, Jf, gQ, Jg, Jh int32
	var Ji, nW, gR, Jj, nX, Jk, Jl, aN, nY, nZ, n0, Jm, Jn, gS, n1, n2 int32
	var gT, n3, n4, n5, Jo, Jp, Jq, Jr, ce, Js, n6, n7, n8, Jt, Ju, gU int32
	var Jv, Jw, gV, n9, Jx, cR, oa, Jy, ob, oc, cf, od, Jz, JA, oe, JB int32
	var JC, by, JD, JE, gW, gX, of, og, oh, oi, gY, cS, oj, ok, ol, om int32
	var on, oo, gZ, g0, op, oq, JF, or, g1, JG, os, JH, JI, bR, ot, JJ int32
	var JK, JL, ou, ov, JM, ow, g2, JN, ox, JO, JP, JQ, JR, oy, oz, JS int32
	var JT, oA, g3, oB, oC, JU, JV, oD, g4, oE, oF, JW, oG, g5, JX, oH int32
	var JY, JZ, al, oI, J0, J1, oJ, oK, oL, oM, ei, J2, oN, J3, g6, ej int32
	var ek, el, oO, oP, g7, J4, J5, oQ, oR, oS, J6, J7, oT, oU, g8, J8 int32
	var J9, oV, g9, oW, ha, Ka, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, o9, pa, em, Kb, Kc, Kd, pb, Ke, pc, Kf, Kg, pd, pe, pf int32
	var pg, Kh, Ki, ph, pi, pj, Kj, Kk, pk, hb, pl, hc, Kl, pm, pn, po int32
	var pp, pq, en, pr, ps, pt, pu, pv, pw, px, py, eo, Km, Kn, Ko, pz int32
	var Kp, pA, Kq, Kr, pB, pC, pD, pE, Ks, Kt, pF, pG, hd, he, hf, J int32
	var K, e, L, l, N, O, P, Q, R, S, T, U, V, W, X, i int32
	var H, A, ae, ac, hg, as, at, aT, ad, hh, cg, au, av, aU, a1, Ku int32
	var Kv, pH, Kw, hi, pI, hj, pJ, hk, pK, hl, pL, pM, Kx, Ky, Kz, pN int32
	var pO, KA, KB, hm, KC, KD, cT, pP, KE, KF, hn, ho, pQ, pR, hp, hq int32
	var hr, pS, pT, ep, eq, KG, KH, KI, KJ, KK, KL, hs, KM, pU, KN, ht int32
	var pV, pW, er, KO, pX, KP, KQ, pY, pZ, KR, p0, hu, KS, p1, KT, KU int32
	var hv, p2, hw, KV, p3, hx, KW, p4, KX, KY, ch, hy, hz, KZ, K0, hA int32
	var hB, p5, p6, hC, hD, hE, p7, p8, es, et, K1, K2, K3, p9, Y, K4 int32
	var hF, qa, qb, qc, qd, hG, qe, qf, qg, qh, K5, K6, qi, qj, hH, qk int32
	var K7, ql, hI, qm, qn, cU, K8, K9, La, Lb, hJ, qo, qp, qq, Lc, Ld int32
	var Le, hK, qr, hL, qs, qt, hM, cV, qu, qv, qw, qx, qy, qz, Lf, hN int32
	var hO, Lg, hP, qA, Lh, Li, Lj, hQ, qB, qC, eu, Lk, qD, Ll, Lm, qE int32
	var qF, Ln, qG, hR, Lo, qH, Lp, Lq, hS, qI, Lr, qJ, hT, Ls, qK, Lt int32
	var Lu, hU, hV, Lv, Lw, hW, cW, qL, qM, hX, hY, hZ, qN, qO, ev, cX int32
	var ew, Lx, Ly, Lz, Z, h0, qP, qQ, h1, qR, qS, h2, qT, qU, qV, qW int32
	var LA, LB, qX, qY, h3, qZ, LC, q0, h4, q1, q2, cY, LD, LE, LF, LG int32
	var h5, q3, q4, q5, LH, LI, LJ, h6, q6, h7, q7, q8, q9, ra, rb, rc int32
	var rd, LK, h8, h9, LL, re, rf, LM, LN, LO, ia, rg, rh, LP, LQ, ib int32
	var LR, LS, ri, rj, LT, rk, ic, LU, rl, LV, LW, id, rm, LX, rn, ie int32
	var LY, ro, LZ, L0, ci, ig, Ma, Mb, ih, ii, rp, rq, ij, ik, il, rr int32
	var rs, ex, ey, Mc, Md, Me, rt, aa, Mf, im, ru, rv, rw, rx, in, ry int32
	var rz, rA, rB, Mg, Mh, rC, rD, io, rE, Mi, rF, ip, rG, rH, cZ, Mj int32
	var Mk, Ml, Mm, iq, rI, rJ, rK, Mn, Mo, Mp, ir, rL, is, rM, rN, it int32
	var c0, rO, rP, rQ, rR, rS, rT, Mq, iu, iv, Mr, iw, rU, Ms, Mt, Mu int32
	var ix, rV, rW, ez, Mv, rX, Mw, Mx, rY, rZ, My, r0, iy, Mz, r1, MA int32
	var MB, iz, r2, MC, r3, iA, MD, r4, ME, MF, iB, iC, MG, MH, iD, c1 int32
	var r5, r6, iE, iF, iG, r7, r8, eA, c2, eB, MI, MJ, MK, ab, iH, r9 int32
	var sa, iI, sb, sc, iJ, sd, se, sf, sg, ML, MM, sh, si, iK, sj, MN int32
	var sk, iL, sl, sm, c3, MO, MP, MQ, MR, iM, sn, so, sp, MS, MT, MU int32
	var iN, sq, iO, sr, ss, st, su, sv, sw, sx, MV, iP, iQ, MW, sy, sz int32
	var MX, MY, MZ, iR, sA, sB, M0, M1, bS, M2, M3, M4, eC, sC, sD, M5 int32
	var M6, M7, eD, sE, sF, M8, M9, Na, eE, sG, sH, Nb, Nc, Nd, eF, sI int32
	var sJ, Ne, Nf, cj, Ng, sK, sL, sM, Nh, Ni, ck, iS, sN, sO, sP, Nj int32
	var sQ, sR, sS, sT, sU, sV, sW, iT, Nk, sX, sY, sZ, Nl, s0, iU, Nm int32
	var s1, Nn, No, a2, s2, Np, Nq, Nr, Ns, eG, s3, Nt, s4, eH, s5, s6 int32
	var Nu, Nv, s7, Nw, s8, iV, Nx, s9, Ny, Nz, iW, iX, NA, NB, iY, c4 int32
	var ta, tb, iZ, i0, i1, tc, td, eI, eJ, cl, NC, ND, NE, NF, bT, te int32
	var NG, NH, i2, tf, tg, th, ti, i3, tj, tk, tl, tm, tn, to, i4, tp int32
	var tq, tr, ts, tt, i5, tu, tv, i6, tw, NI, tx, ty, NJ, NK, NL, tz int32
	var i7, tA, tB, i8, tC, NM, tD, tE, NN, NO, NP, tF, i9, tG, tH, ja int32
	var tI, NQ, tJ, tK, NR, NS, NT, tL, jb, tM, tN, jc, tO, NU, tP, tQ int32
	var NV, NW, NX, aH, aI, aJ, tR, tS, bU, eK, tT, tU, tV, NY, jd, NZ int32
	var c5, tW, tX, N0, N1, N2, tY, je, eL, N3, N4, jf, c6, tZ, t0, jg int32
	var jh, ji, t1, t2, eM, eN, a3, N5, N6, N7, bV, t3, N8, t4, t5, t6 int32
	var t7, t8, jj, t9, ua, ub, uc, jk, eO, ud, ue, N9, uf, jl, Oa, ug int32
	var Ob, Oc, aw, bW, Od, c7, Oe, Of, jm, Og, Oh, Oi, uh, a4, Oj, Ok int32
	var Ol, Om, On, jn, ui, uj, Oo, c8, uk, ul, eP, Op, Oq, um, Or, un int32
	var Os, Ot, ax, uo, c9, up, uq, Ou, Ov, a5, ur, us, ut, uu, uv, uw int32
	var cm, eQ, ux, uy, Ow, jo, Ox, da, uz, uA, Oy, Oz, OA, uB, bX, db int32
	var OB, OC, OD, uC, uD, eR, uE, uF, uG, uH, uI, uJ, uK, uL, eS, uM int32
	var uN, a6, uO, uP, OE, jp, OF, dc, uQ, uR, OG, OH, OI, uS, bz, jq int32
	var jr, dd, OJ, uT, OK, OL, OM, ON, I, uU, uV, uW, uX, js, uY, uZ int32
	var jt, u0, OO, OP, u1, u2, ju, u3, OQ, u4, jv, u5, u6, de, OR, OS int32
	var OT, OU, jw, u7, u8, u9, OV, OW, OX, jx, va, jy, vb, vc, jz, df int32
	var vd, ve, aK, vf, vg, OY, jA, jB, dg, vh, OZ, O0, vi, vj, vk, vl int32
	var dh, eT, O1, vm, vn, eU, vo, vp, vq, O2, vr, jC, O3, vs, O4, O5 int32
	var a7, vt, vu, vv, O6, O7, di, vw, vx, jD, vy, vz, jE, O8, vA, vB int32
	var eV, O9, Pa, vC, vD, dj, Pb, Pc, aO, Pd, vE, jF, Pe, vF, Pf, Pg int32
	var bY, Ph, eW, Pi, Pj, Pk, vG, bA, vH, vI, vJ, Pl, Pm, Pn, vK, dk int32
	var vL, vM, Po, Pp, jG, dl, vN, vO, jH, jI, vP, vQ, bZ, eX, eY, Pq int32
	var vR, dm, Pr, vS, vT, vU, vV, cn, vW, vX, Ps, vY, jJ, Pt, vZ, Pu int32
	var Pv, co, v0, v1, Pw, jK, eZ, v2, v3, v4, v5, Px, Py, Pz, PA, a8 int32
	var PB, v6, jL, PC, v7, PD, PE, b0, v8, PF, PG, v9, wa, wb, wc, wd int32
	var PH, jM, PI, dn, we, wf, PJ, PK, PL, wg, ay, wh, PM, jN, PN, e0 int32
	var wi, wj, PO, PP, PQ, wk, wl, wm, PR, jO, PS, do, wn, wo, PT, PU int32
	var PV, wp, e1, aV, PW, wq, PX, PY, e2, wr, ws, wt, wu, PZ, P0, P1 int32
	var P2, bB, wv, jP, ww, wx, wy, wz, P3, wA, jQ, P4, wB, P5, P6, cp int32
	var wC, P7, P8, dp, dq, wD, wE, jR, jS, wF, wG, e3, bC, b1, e4, wH int32
	var bD, wI, wJ, wK, wL, wM, wN, wO, wP, P9, wQ, jT, Qa, wR, Qb, Qc int32
	var wS, wT, wU, wV, Qd, wW, jU, Qe, wX, Qf, Qg, jV, dr, e5, wY, wZ int32
	var jW, w0, Qh, w1, e6, w2, w3, ds, Qi, Qj, Qk, Ql, w4, w5, w6, Qm int32
	var w7, jX, Qn, w8, Qo, Qp, af, Qq, Qr, Qs, Qt, w9, xa, xb, xc, xd int32
	var Qu, xe, jY, Qv, xf, Qw, Qx, jZ, e7, xg, xh, bE, Qy, Qz, QA, QB int32
	var xi, xj, aW, xk, xl, xm, xn, QC, QD, dt, xo, xp, j0, xq, xr, xs int32
	var j1, j2, xt, xu, QE, xv, j3, QF, xw, QG, QH, j4, e8, xx, xy, xz int32
	var QI, j5, QJ, du, xA, xB, QK, QL, QM, xC, az, QN, xD, j6, QO, xE int32
	var QP, QQ, aX, xF, xG, QR, j7, QS, dv, xH, xI, QT, QU, QV, xJ, j8 int32
	var e9, QW, QX, j9, ka, xK, xL, kb, kc, kd, xM, xN, fa, fb, QY, QZ int32
	var Q0, dw, xO, Q1, xP, Q2, bF, fc, xQ, xR, ke, xS, xT, kf, xU, xV int32
	var xW, Q3, xX, kg, Q4, xY, Q5, xZ, Q6, kh, x0, Q7, x1, ki, Q8, x2 int32
	var Q9, Ra, kj, Rb, Rc, dx, dy, x3, x4, kk, kl, x5, x6, a9, fd, bG int32
	var fe, Rd, Re, Rf, Rg, Rh, dz, x7, Ri, x8, x9, ya, yb, yc, yd, ye int32
	var yf, km, yg, yh, kn, yi, yj, ko, yk, yl, ym, yn, yo, kp, yp, yq int32
	var yr, ys, kq, kr, ks, kt, ku, ba, bb, bc, bd, be, yt, yu, ff, fg int32
	var fh, fi, kv, yv, yw, dA, yx, Rj, kw, Rk, dB, yy, yz, Rl, Rm, Rn int32
	var yA, kx, fj, Ro, Rp, ky, dC, yB, yC, kz, kA, kB, yD, yE, bf, fk int32
	var fl, Rq, Rr, Rs, Rt, Ru, Rv, Rw, dD, yF, Rx, yG, Ry, dE, yH, yI int32
	var kC, yJ, yK, yL, kD, yM, yN, yO, yP, yQ, yR, yS, fm, yT, yU, Rz int32
	var yV, yW, RA, RB, RC, RD, RE, kE, yX, yY, RF, RG, RH, RI, kF, fn int32
	var yZ, y0, y1, fo, y2, y3, y4, fp, y5, y6, y7, y8, fq, y9, za, zb int32
	var zc, zd, ze, RJ, RK, zf, RL, zg, RM, RN, RO, zh, RP, RQ, RR, RS int32
	var bH, zi, zj, kG, zk, zl, zm, zn, RT, fr, zo, zp, fs, zq, zr, zs int32
	var ft, zt, zu, zv, fu, zw, zx, zy, zz, zA, zB, RU, RV, RW, cq, RX int32
	var zC, RY, RZ, R0, zD, R1, R2, R3, R4, bI, zE, zF, zG, zH, zI, zJ int32
	var zK, R5, zL, R6, R7, zM, R8, kH, zN, zO, R9, kI, b2, Sa, zP, kJ int32
	var zQ, kK, zR, Sb, fv, fw, fx, zS, Sc, kL, Sd, fy, zT, zU, Se, Sf int32
	var Sg, zV, zW, zX, Sh, zY, kM, Si, zZ, Sj, Sk, ag, z0, Sl, Sm, Sn int32
	var So, Sp, Sq, Sr, Ss, z1, z2, z3, z4, St, z5, z6, z7, kN, Su, Sv int32
	var kO, dF, z8, z9, kP, kQ, kR, Aa, Ab, bJ, fz, fA, Sw, Sx, Sy, Sz int32
	var Ac, Ad, kS, Ae, Af, Ag, kT, Ah, Ai, Aj, Ak, Al, kU, Am, An, kV int32
	var bK, Ao, fB, Ap, Aq, Ar, SA, As, At, SB, SC, SD, SE, SF, kW, Au int32
	var Av, SG, SH, SI, SJ, kX, fC, Aw, Ax, Ay, fD, Az, AA, AB, fE, AC int32
	var AD, AE, AF, fF, AG, AH, AI, AJ, AK, AL, SK, SL, AM, SM, AN, SN int32
	var SO, SP, AO, SQ, SR, SS, ST, bL, AP, AQ, kY, AR, AS, AT, AU, SU int32
	var fG, AV, AW, b3, SV, SW, SX, AX, SY, SZ, S0, cr, S1, AY, S2, S3 int32
	var S4, AZ, S5, S6, S7, S8, bM, A0, A1, A2, A3, A4, A5, A6, S9, A7 int32
	var Ta, Tb, A8, Tc, kZ, A9, Ba, Td, k0, b4, Te, Bb, k1, Bc, k2, Bd int32
	var Tf, fH, fI, fJ, Tg, Be, k3, Th, Bf, Ti, Tj, bg, Tk, Tl, Tm, Tn int32
	var To, Tp, Tq, Bg, k4, Bh, Bi, k5, Tr, Bj, k6, Bk, Bl, Bm, Ts, Bn int32
	var Bo, k7, Tt, Bp, Tu, Tv, Bq, Tw, Tx, Ty, Tz, Br, k8, Bs, Bt, TA int32
	var Bu, k9, Bv, Bw, Bx, fK, By, Bz, BA, TB, TC, TD, TE, BB, la, TF int32
	var BC, TG, TH, lb, dG, lc, BD, BE, TI, BF, ld, TJ, BG, TK, TL, aP int32
	var TM, TN, TO, TP, BH, BI, BJ, BK, BL, le, BM, TQ, BN, lf, TR, BO int32
	var TS, TT, fL, BP, TU, TV, TW, BQ, cs, fM, BR, BS, lg, BT, BU, lh int32
	var BV, BW, TX, TY, TZ, BX, li, T1, BY, T2, T3, bN, BZ, T4, T5, B0 int32
	var B1, B2, T6, B3, lj, T7, B4, T8, T9, aL, B5, Ua, Ub, Uc, Ud, B6 int32
	var B7, B8, B9, Ca, lk, Ue, Uf, Cb, Ug, Uh, Cc, Cd, Ce, Ui, ll, Uj int32
	var fN, Cf, Cg, Uk, Ul, Um, Ch, Ci, Un, Cj, lm, Uo, Ck, Up, Uq, ct int32
	var fO, ln, Ur, Us, lo, lp, Cl, Cm, lq, lr, ls, Cn, Co, fP, fQ, Ut int32
	var Uu, Cp, aY, fR, Cq, Cr, Cs, Ct, lt, Cu, Cv, fS, Uv, Uw, Ux, Uy int32
	var Cw, Cx, Cy, Cz, CA, fT, Uz, UA, bh, UB, CB, lu, UC, CC, UD, UE int32
	var lv, UF, UG, lw, dH, CD, CE, lx, ly, CF, CG, b5, fU, fV, UH, UI int32
	var CH, aZ, UJ, lz, CI, CJ, CK, CL, UK, UL, UM, UN, CM, CN, CO, CP int32
	var CQ, lA, CR, UO, CS, UP, UQ, CT, lB, UR, CU, US, UT, bO, CV, UU int32
	var UV, CW, CX, CY, lC, CZ, UW, C0, lD, C1, C2, UX, UY, C3, lE, lF int32
	var UZ, C4, lG, U0, C5, U1, U2, lH, lI, U3, U4, lJ, dI, C6, C7, lK int32
	var lL, lM, C8, C9, cu, fW, fX, U5, U6, U7, U8, U9, dJ, Da, Va, Db int32
	var Vb, dK, lN, Dc, Dd, lO, De, Df, lP, Dg, Dh, Di, Dj, Dk, Dl, Dm int32
	var Dn, Vc, fY, Vd, Ve, Do, lQ, Vf, Dp, lR, Vg, Dq, Vh, Vi, lS, lT int32
	var Vj, Vk, lU, lV, Dr, Ds, lW, lX, lY, Dt, Du, fZ, f0, Vl, Vm, Vn int32
	var Dv, aA, Vo, lZ, Dw, Dx, l3, Dy, Dz, bi, Vp, Vq, Vr, Vs, DA, DB int32
	var DC, DD, DE, Vt, f1, dL, Vu, f2, Vv, Vw, cv, DF, DG, Vx, Vy, DH int32
	var l4, Vz, DI, VA, VB, bj, f3, VC, VD, VE, VF, VG, VH, VI, f4, l5 int32
	var DJ, DK, f5, VJ, f6, l6, DL, DM, DN, DO, aQ, DP, VK, VL, VM, DQ int32
	var DR, DS, VN, DT, l7, DU, DV, DW, DX, VO, DY, l8, VP, DZ, VQ, VR int32
	var bk, l9, D0, D1, VS, VT, VU, D2, D3, ma, D4, D5, f7, D6, VV, VW int32
	var cw, VX, VY, VZ, dM, V0, V1, mb, dN, D7, D8, mc, md, me, D9, Ea int32
	var dO, f8, f9, Eb, V2, V3, mf, Ec, Ed, Ee, Ef, Eg, mg, Eh, Ei, mh int32
	var V4, V5, V6, V7, b6, Ej, Ek, dP, V8, El, V9, Wa, Em, b7, Wb, En int32
	var mi, Wc, Eo, Wd, We, ah, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, ga, Ep int32
	var Eq, mj, Wn, gb, Er, Es, Et, bl, mk, Wo, Wp, ml, mm, Eu, Ev, mn int32
	var mo, mp, Ew, Ex, gc, gd, Wq, Wr, Ws, Wt, Wu, Ey, Ez, mq, EA, EB int32
	var mr, EC, ED, ms, EE, EF, EG, EH, Wv, EI, mt, Ww, EJ, Wx, Wy, bm int32
	var mu, EK, Wz, EL, dQ, WA, WB, WC, WD, EM, EN, EO, WE, WF, cx, EP int32
	var WG, WH, WI, dR, WJ, WK, mv, mw, EQ, ER, mx, my, mz, ES, ET, ge int32
	var gf, mA, WL, WM, dS, WN, mB, EU, EV, EW, EX, EY, EZ, E0, WO, WP int32
	var WQ, aB, WR, E1, mC, WS, E2, WT, WU, b8, E3, E4, mD, WV, WW, E5 int32
	var WX, WY, WZ, W0, E6, mE, W1, E7, W2, W3, gg, E8, E9, W4, W5, W6 int32
	var mF, Fa, Fb, W7, W8, Fc, Fd, Fe, W9, Xa, Xb, Ff, Xc, Xd, Xe, cy int32
	var Fg, Fh, a0, Fi, Xf, Xg, Fj, Fk, mG, Fl, Xh, Fm, mH, Fn, Fo, dT int32
	var Xi, Xj, Xk, Xl, mI, Fp, Fq, Fr, Xm, Xn, Xo, mJ, Fs, mK, Ft, Fu int32
	var mL, dU, mM, Fv, Fw, mN, mO, Fx, Fy, mP, Fz, Xp, mQ, mR, Xq, dV int32
	var FA, mS, FB, FC, mT, Xr, FD, FE, Xs, Xt, Xu, FF, Xv, Xw, Xx, mU int32
	var FG, FH, FI, FJ, FK, FL, FM, FN, dW, dX, mV, FO, Xy, Xz, dY, FP int32
	var FQ, cz, FR, XA, XB, XC, FS, FT, FU, XD, dZ, FV, FW, XE, FX, mW int32
	var XF, FY, XG, XH, bn, FZ, XI, XJ, XK, XL, gh, F0, XM, F1, gi, F2 int32
	var F3, XN, F4, mX, XO, F5, XP, XQ, gj, F6, gk, XR, XS, XT, mY, F7 int32
	var F8, XU, F9, mZ, XV, Ga, XW, XX, bo, gl, XY, XZ, X0, X1, Gb, Gc int32
	var X2, Gd, gm, Ge, Gf, X3, X4, m0, X5, Gg, m1, Gh, Gi, Gj, X6, Gk int32
	var m2, X7, Gl, X8, X9, gn, Gm, gp, Ya, Yb, Yc, m3, Gn, Go, Yd, Gp int32
	var m4, Ye, Gq, Yf, Yg, bp, gq, Yh, Yi, Yj, Yk, Gr, Gs, Yl, Gt, gr int32
	var Gu, Gv, m5, Ym, Yn, m6, Gw, Yo, Gx, m7, Gy, Gz, GA, Yp, GB, m8 int32
	var Yq, GC, Yr, Ys, gs, GD, gt, Yt, Yu, Yv, m9, GE, GF, GG, Yw, GH int32
	var na, Yx, GI, Yy, Yz, bq, GJ, YA, YB, YC, YD, gu, GK, YE, GL, gv int32
	var GM, GN, YF, YG, YH, YI, d0, YJ, YK, nb, d1, GO, GP, nc, nd, ne int32
	var GQ, GR, gw, gx, d2, GS, YL, YM, nf, GT, GU, GV, ng, GW, GX, YN int32
	var GY, nh, YO, GZ, YP, YQ, gy, G2, gz, YR, YS, YT, ni, G3, G4, YU int32
	var G6, nj, YV, G7, YW, YX, br, G8, YY, YZ, Y0, Y1, gA, Ha, Y2, Hb int32
	var gB, Hc, Hd, Y3, He, nk, Y4, Hf, Y5, Y6, gC, Hg, gD, Y7, Y8, Y9 int32
	var nl, Hh, Hi, Za, Hj, nm, Zb, Hk, Zc, Zd, bs, Hl, Ze, Zf, Zg, Zh int32
	var gE, Hm, Zi, Hn, gF, Ho, Hp, nn, Hq, Zj, Zk, aR, no, Zl, Zm, bP int32
	var Hr, Hs, Zn, Zo, np, nq, Ht, Hu, Hv, Hw, Hx, gG, cA, Hy, Zp, Zq int32
	var b9, Hz, Zr, HA, HB, HC, HD, Zs, nr, Zt, Zu, ns, nt, HE, HF, HG int32
	var HH, cB, HI, HJ, Zv, Zw, Zx, ca, HK, Zy, Zz, nu, HL, HM, HN, HO int32
	var HP, HQ, ZA, HR, HS, ZB, HT, nv, ZC, HU, ZD, ZE, cb, nw, HV, ZF int32
	var ZG, ZH, HW, HX, nx, HY, HZ, ZI, ZJ, bQ, ZK, ZL, ny, nz, H0, H1 int32
	var H2, H3, cC, gH, H4, H5, ZM, ZN, ZO, ZP, ZQ, ZR, d3, H6, ZS, H7 int32
	var ZT, nA, H8, H9, Ia, Ib, Ic, Id, Ie, If, bt, bu, bv, bw, gI, ZU int32
	var aS, cD, cE, nB, nC, Ig, Ih, cF, cG, cH, cI, cJ, cK, nD, nE, Ii int32
	var Ij, cL, cM, cN, cO, Ik, Il, Im, In, gJ, bx, Io, Ip, Iq, Ir, Is int32
	var ZV, It, Iu, ZW, ZX, ZY, f, g, h, Iv, v, w, Iw, am, an, ao int32
	var Ix, aC, aD, aE, aF, aG, nF, Iy, Iz, n, o, p, q, r, s, t int32
	var u, d4, d5, d6, d7, d8, d9, ea, eb, IA, IB, C, D, IC, ec, j int32
	var k, ID, E, F, B, x, G, y, z, gK, IE, IF, IG, IH, II, IJ int32
	var IK, IL, ap, aq, ai, ar, gL, IM, IN, cP, ed, cc, ee, gM, IO, IP int32
	var ZZ, IQ, ef, gN, aj, Z0, IR, IS int32
	var IT, nG, IU, nH, Z1, Z2, IV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Lb, Le, LG, LJ, Mm, Mp, MR, MU, NL, NP, NT, NX, OU, OX, WZ, Xb
	_, _, _, _ = Xl, Xo, Xu, ZY
	d = 0
	IW = m.G0
	b = IW - 400
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d
	ak = b + 324
	cQ = b + 320 | 4
	IX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch IX {
	case 0:
		goto fG
	case 1:
		goto fH
	case 2:
		goto fI
	case 3:
		goto fJ
	case 4:
		goto fK
	case 5:
		goto fL
	case 6:
		goto fM
	case 7:
		goto fN
	case 8:
		goto fO
	case 9:
		goto fP
	case 10:
		goto fQ
	case 11:
		goto fR
	case 12:
		goto fS
	case 13:
		goto fT
	default:
		IR = b
		IS = d
	}
fU:
	m.G0 = IR + 400
	return IS
i:
	Z0 = *(*int32)(unsafe.Add(a, uint32(aj)+396))
	IR = aj
	IS = Z0
	goto fU
G:
	*(*int32)(unsafe.Add(a, uint32(ef)+56)) = -1
	Fn1817(m, ef)
	a = m.M
	aj = gN
	goto i
y:
	gM = *(*int32)(unsafe.Add(a, uint32(cc)+384))
	if gM == 0 {
		goto S
	}
	IO = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < IO {
		goto S
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = IP
	if IP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
S:
	ZZ = *(*int32)(unsafe.Add(a, uint32(ed)+88))
	if ZZ == 0 {
		ef = cP
		gN = cc
		goto G
	}
	Fn2095(m, 0)
	a = m.M
	IQ = m.G1
	Fn1806(m, IQ+23011, ee, IQ+2056)
	a = m.M
	ef = cP
	gN = cc
	goto G
l:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+388))
	if gL == 0 {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	IM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < IM {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = IN
	if IN != 0 {
		cP = ap
		ed = aq
		cc = ai
		ee = ar
		goto y
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	cP = ap
	ed = aq
	cc = ai
	ee = ar
	goto y
e:
	gK = *(*int32)(unsafe.Add(a, uint32(B)+392))
	if gK == 0 {
		goto T
	}
	IE = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < IE {
		goto T
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = IF
	if IF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	IG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < IG {
		goto U
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = IH
	if IH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	II = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < II {
		goto V
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = IJ
	if IJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	if z == 0 {
		goto W
	}
	IK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < IK {
		goto W
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = IL
	if IL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	ap = E
	aq = F
	ai = B
	ar = G
	goto l
b:
	ID = 0
	E = l0
	F = l1
	B = b
	x = ID
	G = j
	y = k
	z = ID
	goto e
z:
	j = ec
	k = 0
	goto b
f:
	IC = 0
	E = l0
	F = l1
	B = b
	x = C
	G = D
	y = IC
	z = IC
	goto e
X:
	IA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < IA {
		E = d4
		F = d5
		B = d6
		x = d7
		G = d8
		y = d9
		z = ea
		goto e
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = IB
	if IB != 0 {
		E = d4
		F = d5
		B = d6
		x = d7
		G = d8
		y = d9
		z = ea
		goto e
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	E = d4
	F = d5
	B = d6
	x = d7
	G = d8
	y = d9
	z = ea
	goto e
c:
	if u == 0 {
		E = n
		F = o
		B = p
		x = q
		G = r
		y = s
		z = t
		goto e
	}
	d4 = n
	d5 = o
	d6 = p
	d7 = q
	d8 = r
	d9 = s
	ea = t
	eb = u
	goto X
m:
	nF = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Iy {
		n = l0
		o = l1
		p = b
		q = nF
		r = aC
		s = aD
		t = aF
		u = aG
		goto c
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Iz
	if Iz != 0 {
		n = l0
		o = l1
		p = b
		q = nF
		r = aC
		s = aD
		t = aF
		u = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	n = l0
	o = l1
	p = b
	q = nF
	r = aC
	s = aD
	t = aF
	u = aG
	goto c
j:
	Ix = 0
	aC = am
	aD = Ix
	aE = an
	aF = Ix
	aG = ao
	goto m
d:
	Iw = 0
	n = l0
	o = l1
	p = b
	q = v
	r = w
	s = Iw
	t = Iw
	u = e
	goto c
bn:
	n = l0
	o = l1
	p = b
	q = cm
	r = eQ
	s = a5
	t = 0
	u = e
	goto c
bo:
	n = l0
	o = l1
	p = b
	q = cm
	r = 782
	s = a6
	t = 0
	u = e
	goto c
a:
	Iv = 0
	n = l0
	o = l1
	p = b
	q = Iv
	r = f
	s = Iv
	t = g
	u = h
	goto c
bp:
	Ip = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ip {
		goto bq
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Iq
	if Iq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bq:
	Ir = 0
	Is = 782
	ZV = Fn2077(m)
	a = m.M
	if ZV != 0 {
		f = Is
		g = Ir
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Io
	It = m.G1
	if jB != 0 {
		goto fV
	}
	Iu = 24961
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = It + Iu
	ZW = m.G24
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)))
	ZY = m.Env.PyErr_Format(m, ZX, It+48057, b+64)
	a = m.M
	f = Is
	g = Ir
	h = e
	goto a
br:
	n = l0
	o = l1
	p = b
	q = 0
	r = 788
	s = bY
	t = aO
	u = e
	goto c
p:
	f = bx
	g = 0
	h = e
	goto a
bs:
	f = 795
	g = bW
	h = e
	goto a
H:
	n = l0
	o = l1
	p = b
	q = 0
	r = 795
	s = ay
	t = gJ
	u = e
	goto c
bt:
	v = dt
	w = 807
	goto d
bu:
	f = 816
	g = Im
	h = In
	goto a
bv:
	f = 851
	g = Ik
	h = Il
	goto a
s:
	Fn2070(m, l1, cM, cO, cN)
	a = m.M
	f = 853
	g = 0
	h = cL
	goto a
I:
	nD = 0
	nE = 853
	Ii = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Ii {
		f = nE
		g = nD
		h = cJ
		goto a
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Ij
	if Ij != 0 {
		f = nE
		g = nD
		h = cJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = nE
	g = nD
	h = cJ
	goto a
t:
	Fn2070(m, l1, cH, cI, cG)
	a = m.M
	f = 859
	g = 0
	h = cF
	goto a
J:
	nB = 0
	nC = 859
	Ig = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < Ig {
		f = nC
		g = nB
		h = cD
		goto a
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = Ih
	if Ih != 0 {
		f = nC
		g = nB
		h = cD
		goto a
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	f = nC
	g = nB
	h = cD
	goto a
n:
	C = 0
	D = aS
	goto f
fX:
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Id
	Fn1763(m, ZU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	ef = l0
	gN = b
	goto G
q:
	gI = 0
	if bv == gI {
		n = l0
		o = l1
		p = b
		q = gI
		r = bt
		s = bu
		t = gI
		u = bw
		goto c
	}
	aC = bt
	aD = bu
	aE = bv
	aF = gI
	aG = bw
	goto m
bw:
	ZI = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[132])))
	bQ = Fn1801(m, ZJ)
	a = m.M
	if bQ != 0 {
		goto fY
	}
	C = nn
	D = 916
	goto f
fZ:
	Zn = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Zo = m.G21
	if Zn == Zo {
		goto f0
	}
	Hx = -2147483648
	gG = 0
	cA = bP
	Hy = b + 324
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gG
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Zp
	Zq = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[133])))
	if b9 != 0 {
		goto f2
	}
	aC = no
	aD = cA
	aE = aR
	aF = 0
	aG = gG
	goto m
bx:
	am = Hr
	an = Hs
	ao = 0
	goto j
by:
	XE = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[134])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XF = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	FY = *(*int32)(unsafe.Add(a, uint32(XF)+72))
	if FY == 0 {
		goto f3
	}
	XG = m.T0[FY].(func(*base.Module, int32, int32) int32)(m, mW, FX)
	a = m.M
	bn = XG
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bn
	FZ = 900
	if bn == 0 {
		aS = FZ
		goto n
	}
	XI = m.G12
	if bn == XI {
		goto bz
	}
	XJ = m.G11
	if bn == XJ {
		goto bz
	}
	XK = m.G5
	if bn != XK {
		goto f5
	}
bz:
	XL = m.G12
	F1 = base.B2i32(bn != XL)
	gi = bn
f6:
	F2 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < F2 {
		goto bA
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = F3
	if F3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if F1 != 0 {
		goto f7
	}
	XN = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[134])))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XO = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(XO)+72))
	if F5 == 0 {
		goto f8
	}
	XP = m.T0[F5].(func(*base.Module, int32, int32) int32)(m, mX, F4)
	a = m.M
	gj = XP
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gj
	F6 = 901
	if gj == 0 {
		aS = F6
		goto n
	}
	gk = 0
	XR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	XS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	XT = m.Env.PyDict_SetItem(m, XR, gj, XS)
	a = m.M
	if XT < gk {
		E = l0
		F = l1
		B = b
		x = gk
		G = F6
		y = gk
		z = gk
		goto e
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+388))
	F7 = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < F7 {
		goto bB
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = F8
	if F8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
f7:
	XU = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[135])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	XV = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	Ga = *(*int32)(unsafe.Add(a, uint32(XV)+72))
	if Ga == 0 {
		goto ga
	}
	XW = m.T0[Ga].(func(*base.Module, int32, int32) int32)(m, mZ, F9)
	a = m.M
	bo = XW
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bo
	gl = 902
	if bo == 0 {
		aS = gl
		goto n
	}
	XY = m.G12
	if bo == XY {
		goto bC
	}
	XZ = m.G11
	if bo == XZ {
		goto bC
	}
	X0 = m.G5
	if bo != X0 {
		goto gc
	}
bC:
	X1 = m.G12
	Gd = base.B2i32(bo != X1)
	gm = bo
gd:
	Ge = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ge {
		goto bD
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Gf
	if Gf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if Gd != 0 {
		goto bE
	}
	X3 = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[136])))
	m0 = Fn1801(m, X4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m0
	if m0 == 0 {
		ec = gl
		goto z
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Gg = m.Env.PyObject_IsInstance(m, X5, m0)
	a = m.M
	if Gg == -1 {
		ec = gl
		goto z
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gh = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < Gh {
		goto bF
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = Gi
	if Gi != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
bF:
	Gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Gj
	if Gg == Gj {
		goto bE
	}
	X6 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[135])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X7 = *(*int32)(unsafe.Add(a, uint32(m2)+4))
	Gl = *(*int32)(unsafe.Add(a, uint32(X7)+72))
	if Gl == 0 {
		goto ge
	}
	X8 = m.T0[Gl].(func(*base.Module, int32, int32) int32)(m, m2, Gk)
	a = m.M
	gn = X8
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gn
	Gm = 903
	if gn == 0 {
		aS = Gm
		goto n
	}
	gp = 0
	Ya = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Yb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Yc = m.Env.PyDict_SetItem(m, Ya, gn, Yb)
	a = m.M
	if Yc < gp {
		E = l0
		F = l1
		B = b
		x = gp
		G = Gm
		y = gp
		z = gp
		goto e
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gn = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < Gn {
		goto K
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = Go
	if Go == 0 {
		GG = m3
		goto bG
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
bH:
	Yw = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[137])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Yx = *(*int32)(unsafe.Add(a, uint32(na)+4))
	GI = *(*int32)(unsafe.Add(a, uint32(Yx)+72))
	if GI == 0 {
		goto gg
	}
	Yy = m.T0[GI].(func(*base.Module, int32, int32) int32)(m, na, GH)
	a = m.M
	bq = Yy
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bq
	GJ = 906
	if bq == 0 {
		ec = GJ
		goto z
	}
	YA = m.G12
	if bq == YA {
		goto bI
	}
	YB = m.G11
	if bq == YB {
		goto bI
	}
	YC = m.G5
	if bq != YC {
		goto gi
	}
bI:
	YD = m.G12
	GL = base.B2i32(bq != YD)
	gv = bq
gj:
	GM = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < GM {
		goto bJ
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = GN
	if GN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if GL != 0 {
		goto bK
	}
	YF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	YG = m.G5
	if YF != YG {
		goto bL
	}
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[138])))
	d0 = Fn1801(m, YI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d0
	if d0 != 0 {
		goto gk
	}
	ap = l0
	aq = l1
	ai = b
	ar = 908
	goto l
Y:
	Fi = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Xf = m.G31
	if Fi == Xf {
		goto gl
	}
	Xg = m.G30
	if Fi != Xg {
		goto gm
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Fj != 2 {
		dT = Fj
		goto bM
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fl = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < Fl {
		Fm = Fk
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(mG))) = Fl + 1
	Xh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fm = Xh
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(Fm)+4))
	Fn = *(*int32)(unsafe.Add(a, uint32(mH)))
	if Fn <= 1073741823 {
		Fu = Fn
		mL = mH
		goto bN
	}
	dU = mH
bO:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fv = *(*int32)(unsafe.Add(a, uint32(mM)))
	if Fv <= 1073741823 {
		goto gp
	}
	dW = b + 388
	dX = dU
L:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = mV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dX
	FO = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = FO
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mV
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dY = Fn2146(m, Xy+826432, Xz, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dY
	if dY != 0 {
		goto gq
	}
	C = mV
	D = 898
	goto f
g:
	i = l2
	H = J
	A = K
	ae = L
	ac = N
	hg = O
	as = P
	at = Q
	aT = R
	ad = S
	hh = T
	cg = U
	au = V
	av = W
	aU = X
h:
	switch H {
	case 0:
		goto gr
	case 1:
		goto gs
	case 2:
		goto gt
	case 3:
		goto gu
	case 4:
		goto gv
	case 5:
		goto gw
	case 6:
		goto gx
	case 7:
		goto gy
	case 8:
		goto gz
	case 9:
		goto gA
	case 10:
		goto gB
	case 11:
		goto gC
	case 12:
		goto gD
	case 13:
		goto gE
	case 14:
		goto gF
	case 15:
		goto gG
	case 16:
		goto gH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	yV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < yV {
		aB = A
		goto o
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = yW
	if yW != 0 {
		aB = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aB = A
o:
	WR = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[139])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	WS = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(WS)+72))
	if E2 == 0 {
		goto gI
	}
	WT = m.T0[E2].(func(*base.Module, int32, int32) int32)(m, mC, E1)
	a = m.M
	b8 = WT
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b8
	if b8 != 0 {
		goto gK
	}
	f = 861
	g = 0
	h = e
	goto a
gL:
	J = 14
	K = d
	e = pq
	L = pw
	l = pv
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = ps
	T = d
	U = en
	V = pr
	W = pt
	X = pu
	goto g
gM:
	J = 13
	K = d
	e = hb
	L = pn
	l = pm
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = hc
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gN:
	J = 7
	K = d
	e = o1
	L = o8
	l = o7
	N = o4
	O = d
	P = o3
	Q = o5
	R = o6
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gO:
	J = 6
	K = d
	e = g9
	L = oY
	l = oX
	N = ha
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
bP:
	J = 4
	K = d
	e = oU
	L = J8
	l = J9
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
bQ:
	J = 2
	K = d
	e = oP
	L = J4
	l = J5
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
Z:
	J = 1
	K = al
	e = hd
	L = he
	l = hf
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fT:
	if l2 != 0 {
		goto gP
	}
	C = 0
	D = 893
	goto f
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	pD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pE
	if l2 != 0 {
		goto gQ
	}
	f = 859
	g = pE
	h = pD
	goto a
fR:
	py = *(*int32)(unsafe.Add(a, uint32(c)+152))
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eo
	Km = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eo
	Kn = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Ko = *(*int32)(unsafe.Add(a, uint32(c)+168))
	nH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nH
	pz = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Kp = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nH
	pA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Km
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Ko
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kn
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kr = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = nH
	if l2 == eo {
		cF = py
		cG = pz
		cH = pB
		cI = pA
		goto t
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pC {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pC + 1
gR:
	J = 16
	K = d
	e = py
	L = Kq
	l = Kr
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = Kp
	T = d
	U = d
	V = pz
	W = pB
	X = pA
	goto g
fQ:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+152))
	en = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = en
	pr = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ps = *(*int32)(unsafe.Add(a, uint32(c)+164))
	IU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = IU
	pt = *(*int32)(unsafe.Add(a, uint32(c)+176))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = IU
	pv = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if l2 == en {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	px = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < px {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = px + 1
gS:
	J = 15
	K = d
	e = pq
	L = pw
	l = pv
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = ps
	T = d
	U = en
	V = pr
	W = pt
	X = pu
	goto g
fP:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pl
	hc = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Kl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kl
	if l2 == pl {
		cD = hb
		cE = hc
		goto J
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	po = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < po {
		goto gM
	}
	pp = po + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pp
	J = 12
	K = d
	e = hb
	L = pn
	l = pm
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = hc
	T = pp
	U = d
	V = d
	W = d
	X = d
	goto g
fO:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pj
	if l2 != 0 {
		goto gT
	}
	f = 857
	g = pj
	h = pi
	goto a
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = pg
	if l2 != 0 {
		goto gU
	}
	f = 853
	g = pg
	h = pf
	goto a
fM:
	pa = *(*int32)(unsafe.Add(a, uint32(c)+152))
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = em
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = em
	Kc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+168))
	nG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nG
	pb = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nG
	pc = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Kb
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Kd
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Kc
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = nG
	if l2 == em {
		cL = pa
		cM = pb
		cN = pd
		cO = pc
		goto s
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pe {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pe + 1
gV:
	J = 9
	K = d
	e = pa
	L = Kf
	l = Kg
	N = Ke
	O = d
	P = pb
	Q = pd
	R = pc
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fL:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	IT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = IT
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = IT
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if l2 == o2 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l2
	o9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o9 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o9 + 1
gW:
	J = 8
	K = d
	e = o1
	L = o8
	l = o7
	N = o4
	O = d
	P = o3
	Q = o5
	R = o6
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fK:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = oW
	ha = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Ka
	if l2 == oW {
		cJ = g9
		cK = ha
		goto I
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l2
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oZ {
		goto gO
	}
	o0 = oZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o0
	J = 5
	K = d
	e = g9
	L = oY
	l = oX
	N = ha
	O = o0
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
fJ:
	oU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g8
	if l2 == g8 {
		Ik = g8
		Il = oU
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J9 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oV {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oV + 1
	goto bP
fI:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = oS
	if l2 != 0 {
		goto gX
	}
	f = 843
	g = oS
	h = oR
	goto a
fH:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = g7
	if l2 == g7 {
		Im = g7
		In = oP
		goto bu
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oQ + 1
	goto bQ
fG:
	IY = m.G5
	if l2 == IY {
		goto gY
	}
	nI = 742
	gO = 0
	if l2 == gO {
		j = nI
		k = gO
		goto b
	}
	IZ = m.G1
	I0 = m.G10
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	m.Env.PyErr_SetString(m, I1, IZ+56311)
	a = m.M
	j = nI
	k = gO
	goto b
gY:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I2 = m.G5
	if eg == I2 {
		goto gZ
	}
	I3 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[140])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(I4)+72))
	if nK == 0 {
		goto g0
	}
	I5 = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, eg, nJ)
	a = m.M
	aM = I5
g1:
	nL = 756
	if aM == 0 {
		ec = nL
		goto z
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = nM + 1
g2:
	nN = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = I7
	I8 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aM
	eh = 0
	nO = m.Env.PyObject_VectorcallMethod(m, I8, b+320, int32(-2147483646), eh)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nP {
		goto aa
	}
	gP = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gP
	if gP != 0 {
		nR = gP
		goto g3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nQ {
		goto aa
	}
	nR = nQ
g3:
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nS
	if nS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	if nO == 0 {
		j = nL
		k = eh
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nO
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[143])))
	if Ja == 0 {
		goto bR
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[144])))
	cd = Fn1801(m, Jc)
	a = m.M
	if cd != 0 {
		goto g4
	}
	j = 757
	k = eh
	goto b
ab:
	oc = m.Env.PyDict_New(m)
	a = m.M
	if oc != 0 {
		goto g5
	}
	j = 766
	k = 0
	goto b
gZ:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < n9 {
		cR = gV
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = n9 + 1
	Jx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = Jx
g6:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cR
	oa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oa {
		ob = cR
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = oa + 1
	Jy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ob = Jy
g7:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ob
	goto ab
g0:
	I6 = m.Env.PyObject_GetAttr(m, eg, nJ)
	a = m.M
	aM = I6
	goto g1
bR:
	Ji = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[140])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Jj = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if nX == 0 {
		goto g8
	}
	Jk = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, gR, nW)
	a = m.M
	aN = Jk
g9:
	nY = 760
	if aN == 0 {
		j = nY
		k = eh
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nZ {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = nZ + 1
ha:
	n0 = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aN
	gS = 0
	n1 = m.Env.PyObject_VectorcallMethod(m, Jn, b+320, int32(-2147483646), gS)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n2 {
		goto ac
	}
	gT = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gT
	if gT != 0 {
		n4 = gT
		goto hb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n3 {
		goto ac
	}
	n4 = n3
hb:
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n5
	if n5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	if n1 == 0 {
		j = nY
		k = gS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n1
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[143])))
	if Jp == 0 {
		goto ab
	}
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[144])))
	ce = Fn1801(m, Jr)
	a = m.M
	if ce != 0 {
		goto hc
	}
	j = 761
	k = gS
	goto b
g4:
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	nT = m.Env.PyObject_IsInstance(m, Jd, cd)
	a = m.M
	if nT == -1 {
		am = 757
		an = cd
		ao = 0
		goto j
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nU {
		goto bS
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nV
	if nV != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bS:
	if nT != 0 {
		goto bR
	}
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[146])))
	gQ = 0
	Jg = m.G51
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Fn1840(m, Jh, Jf, gQ, gQ)
	a = m.M
	j = 757
	k = gQ
	goto b
g8:
	Jl = m.Env.PyObject_GetAttr(m, gR, nW)
	a = m.M
	aN = Jl
	goto g9
hc:
	Js = *(*int32)(unsafe.Add(a, uint32(c)+72))
	n6 = m.Env.PyObject_IsInstance(m, Js, ce)
	a = m.M
	if n6 == -1 {
		am = 761
		an = ce
		ao = 0
		goto j
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < n7 {
		goto bT
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = n8
	if n8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bT:
	if n6 != 0 {
		goto ab
	}
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[147])))
	gU = 0
	Jv = m.G51
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Fn1840(m, Jw, Ju, gU, gU)
	a = m.M
	j = 761
	k = gU
	goto b
g5:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = oc
	cf = 0
	od = m.Env.PyList_New(m, cf)
	a = m.M
	if od == 0 {
		j = 767
		k = cf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = od
	Jz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JA = m.G5
	if Jz != JA {
		goto bU
	}
	oe = 769
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[148])))
	by = Fn1801(m, JC)
	a = m.M
	if by == 0 {
		j = oe
		k = cf
		goto b
	}
	JD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	JE = m.G21
	if JD == JE {
		goto hd
	}
	gY = 0
	cS = by
	oj = b + 324
	ok = -2147483648
he:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gY
	om = Fn1802(m, cS, oj, ok, ol)
	a = m.M
	Fn1763(m, gY)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < on {
		goto bV
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oo
	if oo != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bV:
	gZ = 0
	if om == gZ {
		C = gZ
		D = oe
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = om
	op = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < op {
		goto bW
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = oq
	if oq != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bW:
	JF = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[149])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JG = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	os = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if os == 0 {
		goto hf
	}
	JH = m.T0[os].(func(*base.Module, int32, int32) int32)(m, g1, or)
	a = m.M
	bR = JH
hg:
	if bR != 0 {
		goto hh
	}
	C = gZ
	D = 770
	goto f
bU:
	JS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	JT = m.G5
	if JS != JT {
		goto M
	}
	oA = m.Env.PyDict_New(m)
	a = m.M
	if oA != 0 {
		goto hi
	}
	j = 773
	k = cf
	goto b
hd:
	gW = *(*int32)(unsafe.Add(a, uint32(by)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	of = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < of {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = of + 1
hj:
	og = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < og {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = og + 1
hk:
	oh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oh {
		goto bX
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oi
	if oi != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	gY = gX
	cS = gW
	oj = b + 320
	ok = 1
	goto he
hf:
	JI = m.Env.PyObject_GetAttr(m, g1, or)
	a = m.M
	bR = JI
	goto hg
hh:
	ot = 0
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[150])))
	JL = m.Env.PyObject_DelItem(m, bR, JK)
	a = m.M
	if !(ot <= JL) {
		am = 770
		an = bR
		ao = ot
		goto j
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ou {
		goto bY
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ov
	if ov != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bY:
	JM = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[151])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	JN = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(JN)+76))
	if ox == 0 {
		goto hl
	}
	JO = m.G5
	JP = m.T0[ox].(func(*base.Module, int32, int32, int32) int32)(m, g2, ow, JO)
	a = m.M
	oy = JP
hm:
	oz = 0
	if oz <= oy {
		goto bU
	}
	C = oz
	D = 771
	goto f
hl:
	JQ = m.G5
	JR = m.Env.PyObject_SetAttr(m, g2, ow, JQ)
	a = m.M
	oy = JR
	goto hm
M:
	JU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JV = m.G5
	if JU != JV {
		goto N
	}
	oD = m.Env.PyDict_New(m)
	a = m.M
	if oD != 0 {
		goto hn
	}
	j = 775
	k = cf
	goto b
hi:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < oB {
		goto M
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = oC
	if oC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	goto M
N:
	JW = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[152])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	JX = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(JX)+72))
	if oH == 0 {
		goto ho
	}
	JY = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g5, oG)
	a = m.M
	al = JY
hp:
	if al != 0 {
		goto hq
	}
	j = 776
	k = cf
	goto b
hn:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < oE {
		goto N
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = oF
	if oF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto N
ho:
	JZ = m.Env.PyObject_GetAttr(m, g5, oG)
	a = m.M
	al = JZ
	goto hp
hq:
	oI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J0 = m.G30
	if oI == J0 {
		goto hr
	}
	J1 = m.G31
	if oI != J1 {
		goto hs
	}
hr:
	oJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if oJ <= 1073741823 {
		goto ht
	}
	hd = al
	he = 0
	hf = 0
	goto Z
bZ:
	if 1073741823 < g6 {
		hd = ej
		he = ek
		hf = el
		goto Z
	}
	oO = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oO
	if oO != 0 {
		hd = ej
		he = ek
		hf = el
		goto Z
	}
	J = 0
	K = al
	e = ej
	L = ek
	l = el
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
hs:
	oM = 776
	ei = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if ei == 0 {
		Hr = oM
		Hs = al
		goto bx
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(J2)+112))
	if oN == 0 {
		am = oM
		an = al
		ao = ei
		goto j
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(al)))
	g6 = J3
	ej = ei
	ek = -1
	el = oN
	goto bZ
ht:
	oK = oJ + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = oK
	oL = 0
	g6 = oK
	ej = al
	ek = oL
	el = oL
	goto bZ
gX:
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	J7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	oT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oT {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oT + 1
hu:
	J = 3
	K = d
	e = oR
	L = J6
	l = J7
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gU:
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Ki = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ph = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ph {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ph + 1
hv:
	J = 10
	K = d
	e = pf
	L = Ki
	l = Kh
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l2
	Kj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+160))
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pk {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pk + 1
hw:
	J = 11
	K = d
	e = pi
	L = Kj
	l = Kk
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gQ:
	Ks = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Kt = *(*int32)(unsafe.Add(a, uint32(c)+156))
	pF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pF {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pF + 1
hx:
	J = 17
	K = d
	e = pD
	L = Kt
	l = Ks
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
	V = d
	W = d
	X = d
	goto g
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pG {
		a0 = l2
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pG + 1
	a0 = l2
	goto Y
hy:
	i = E0
	H = 12
	A = aA
	ad = cx
	hh = WO
	goto h
hz:
	i = EH
	H = 11
	A = aA
	goto h
hA:
	i = mh
	H = 5
	A = aA
	ac = cw
	hg = V4
	goto h
hB:
	i = Vc
	H = 3
	A = bO
	goto h
b0:
	H = 0
	A = Fg
	ae = Fh
	goto h
hC:
	f = 864
	g = Ff
	h = e
	goto a
u:
	H = 1
	A = cy
	goto h
gt:
	TD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i
	Fn1763(m, TD)
	a = m.M
	TE = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[153])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TF = *(*int32)(unsafe.Add(a, uint32(la)+4))
	BC = *(*int32)(unsafe.Add(a, uint32(TF)+72))
	if BC == 0 {
		goto hD
	}
	TG = m.T0[BC].(func(*base.Module, int32, int32) int32)(m, la, BB)
	a = m.M
	lb = TG
hE:
	dG = 0
	if lb != 0 {
		goto hF
	}
	f = 828
	g = dG
	h = e
	goto a
gu:
	TC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn1763(m, TC)
	a = m.M
	aB = A
	goto o
gv:
	TB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn1763(m, TB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	aB = A
	goto o
gw:
	if 1073741823 < hg {
		goto b1
	}
	BA = hg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = BA
	if BA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b1:
	H = 6
	goto h
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	A9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < A9 {
		goto b2
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Ba
	if Ba != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Td = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k0 = Td
hG:
	b4 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if b4 == 0 {
		goto hH
	}
	Te = m.G5
	if b4 != Te {
		goto hI
	}
hH:
	Bb = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if Bb != 0 {
		k0 = Bb
		goto hG
	}
	k1 = 0
	fH = k1
	fI = k1
	fJ = k1
hJ:
	Tg = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[154])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Th = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	Bf = *(*int32)(unsafe.Add(a, uint32(Th)+72))
	if Bf == 0 {
		goto hK
	}
	Ti = m.T0[Bf].(func(*base.Module, int32, int32) int32)(m, k3, Be)
	a = m.M
	bg = Ti
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bg
	if bg == 0 {
		goto v
	}
	Tk = m.G5
	if bg != Tk {
		goto hM
	}
	Tl = m.G1
	Tm = m.G10
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)))
	m.Env.PyErr_SetString(m, Tn, Tl+55662)
	a = m.M
v:
	H = 7
	as = fH
	at = fI
	aT = fJ
	goto h
gy:
	b3 = 0
	Fn1763(m, b3)
	a = m.M
	Fn1763(m, b3)
	a = m.M
	SV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn1763(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b3
	SW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn1763(m, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b3
	Fn1763(m, b3)
	a = m.M
	SX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, SX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	AX = m.G1
	Fn1806(m, AX+22984, 854, AX+2056)
	a = m.M
	Fn2066(m, l1, b+392, b+388, b+384)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = SY
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = SZ
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S0
	cr = m.Env.PyTuple_FromArray(m, b+320, int32(3))
	a = m.M
	if cr == b3 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	AY = *(*int32)(unsafe.Add(a, uint32(S1)+64))
	if AY != 0 {
		goto hN
	}
	S2 = m.Env.PyObject_Call(m, ac, cr, int32(0))
	a = m.M
	bM = S2
ad:
	A0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < A0 {
		goto b3
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = A1
	if A1 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b3:
	A2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < A2 {
		goto b4
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = A3
	if A3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
b4:
	if bM == 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	A4 = Fn2140(m, l0, bM, b+396)
	a = m.M
	A5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < A5 {
		goto b5
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = A6
	if A6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b5:
	if A4 == 1 {
		goto hO
	}
	if A4 != 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	S9 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	A7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = A7
	i = S9
	H = 9
	ac = A7
	goto h
A:
	if ac == 0 {
		aB = A
		goto o
	}
	SL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[155])))
	SM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(SM)+64))
	if AN != 0 {
		goto hP
	}
	SN = m.Env.PyObject_Call(m, ac, AM, int32(0))
	a = m.M
	bL = SN
ae:
	AP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < AP {
		goto b6
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = AQ
	if AQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b6:
	kY = 0
	AR = 853
	if bL == kY {
		v = kY
		w = AR
		goto d
	}
	AS = Fn2140(m, l0, bL, b+396)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < AT {
		goto b7
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = AU
	if AU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b7:
	if AS == 1 {
		goto hQ
	}
	if AS != 0 {
		v = kY
		w = AR
		goto d
	}
	SU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = SU
	H = 10
	goto h
gz:
	SK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn1763(m, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	Fn1763(m, as)
	a = m.M
	Fn1763(m, aT)
	a = m.M
	Fn1763(m, at)
	a = m.M
	goto A
gA:
	SB = m.G12
	if i == SB {
		goto b8
	}
	SC = m.G11
	if i == SC {
		goto b8
	}
	SD = m.G5
	if i != SD {
		goto hR
	}
b8:
	SE = m.G12
	kW = base.B2i32(i == SE)
hS:
	Au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Au {
		goto b9
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Av
	if Av != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b9:
	if kW < 0 {
		cL = e
		cM = as
		cN = at
		cO = aT
		goto s
	}
	if kW != 0 {
		goto hT
	}
	SG = m.Env.PyThreadState_Get(m)
	a = m.M
	SH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	SI = *(*int32)(unsafe.Add(a, uint32(b)+388))
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn1835(m, SG, SH, SI, SJ)
	a = m.M
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kX
	cL = e
	cM = as
	cN = at
	cO = aT
	goto s
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < As {
		aB = A
		goto o
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = At
	if At != 0 {
		aB = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aB = A
	goto o
gC:
	SA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn1763(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	aB = A
	goto o
gD:
	if 1073741823 < hh {
		goto ca
	}
	Ar = hh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Ar
	if Ar != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ca:
	H = 13
	goto h
gE:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	zN = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < zN {
		goto cb
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = zO
	if zO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	R9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kI = R9
hU:
	b2 = *(*int32)(unsafe.Add(a, uint32(kI)))
	if b2 == 0 {
		goto hV
	}
	Sa = m.G5
	if b2 != Sa {
		goto hW
	}
hV:
	zP = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	if zP != 0 {
		kI = zP
		goto hU
	}
	kJ = 0
	fv = kJ
	fw = kJ
	fx = kJ
hX:
	zS = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[156])))
	kL = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[157])))
	Sd = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	fy = m.Env.X_PyDict_GetItem_KnownHash(m, Sc, kL, Sd)
	a = m.M
	if fy == 0 {
		goto hY
	}
	zT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < zT {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = zT + 1
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fy
h0:
	Sh = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[154])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Si = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	zZ = *(*int32)(unsafe.Add(a, uint32(Si)+72))
	if zZ == 0 {
		goto h1
	}
	Sj = m.T0[zZ].(func(*base.Module, int32, int32) int32)(m, kM, zY)
	a = m.M
	ag = Sj
h2:
	z0 = 0
	if ag == z0 {
		bK = z0
		goto r
	}
	Sl = m.G5
	if ag != Sl {
		goto h3
	}
	Sm = m.G1
	Sn = m.G10
	So = *(*int32)(unsafe.Add(a, uint32(Sn)))
	m.Env.PyErr_SetString(m, So, Sm+55662)
	a = m.M
	Sp = m.G5
	bK = Sp
r:
	H = 14
	cg = bK
	au = fv
	av = fw
	aU = fx
	goto h
gF:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fs == 0 {
		goto af
	}
	zq = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < zq {
		goto af
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = zr
	if zr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
af:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ft == zs {
		goto ag
	}
	zt = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < zt {
		goto ag
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = zu
	if zu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ag:
	zv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = zv
	fu = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fu == zv {
		goto ah
	}
	zw = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < zw {
		goto ah
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = zx
	if zx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
ah:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = zy
	if cg == zy {
		goto ai
	}
	zz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < zz {
		goto ai
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = zA
	if zA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ai:
	zB = m.G1
	Fn1806(m, zB+22984, 860, zB+2056)
	a = m.M
	Fn2066(m, l1, b+384, b+388, b+392)
	a = m.M
	RU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = RU
	RV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = RV
	RW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = RW
	cq = m.Env.PyTuple_FromArray(m, b+320, int32(3))
	a = m.M
	if cq == 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	RX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(RX)+64))
	if zC != 0 {
		goto h4
	}
	RY = m.Env.PyObject_Call(m, ad, cq, int32(0))
	a = m.M
	bI = RY
aj:
	zE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zE {
		goto cc
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zF
	if zF != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cc:
	zG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < zG {
		goto cd
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = zH
	if zH != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cd:
	if bI == 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	zI = Fn2140(m, l0, bI, b+396)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zJ {
		goto ce
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zK
	if zK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ce:
	if zI == 1 {
		goto h5
	}
	if zI != 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	zL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = zL
	i = R5
	H = 16
	ad = zL
	goto h
B:
	if ad == 0 {
		aB = A
		goto o
	}
	RK = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[155])))
	RL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(RL)+64))
	if zg != 0 {
		goto h6
	}
	RM = m.Env.PyObject_Call(m, ad, zf, int32(0))
	a = m.M
	bH = RM
ak:
	zi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zi {
		goto cf
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zj
	if zj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cf:
	kG = 0
	zk = 859
	if bH == kG {
		v = kG
		w = zk
		goto d
	}
	zl = Fn2140(m, l0, bH, b+396)
	a = m.M
	zm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < zm {
		goto cg
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = zn
	if zn != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cg:
	if zl == 1 {
		goto h7
	}
	if zl != 0 {
		v = kG
		w = zk
		goto d
	}
	RT = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = RT
	H = 17
	goto h
gG:
	RJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = i
	Fn1763(m, RJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	Fn1763(m, av)
	a = m.M
	Fn1763(m, aU)
	a = m.M
	Fn1763(m, au)
	a = m.M
	goto B
gH:
	RA = m.G12
	if i == RA {
		goto ch
	}
	RB = m.G11
	if i == RB {
		goto ch
	}
	RC = m.G5
	if i != RC {
		goto h8
	}
ch:
	RD = m.G12
	kE = base.B2i32(i == RD)
h9:
	yX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < yX {
		goto ci
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = yY
	if yY != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ci:
	if kE < 0 {
		cF = e
		cG = au
		cH = av
		cI = aU
		goto t
	}
	if kE != 0 {
		goto ia
	}
	RF = m.Env.PyThreadState_Get(m)
	a = m.M
	RG = *(*int32)(unsafe.Add(a, uint32(b)+384))
	RH = *(*int32)(unsafe.Add(a, uint32(b)+388))
	RI = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1835(m, RF, RG, RH, RI)
	a = m.M
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kF
	cF = e
	cG = au
	cH = av
	cI = aU
	goto t
gs:
	a1 = ae
al:
	if l != 0 {
		goto ib
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kv = m.G30
	pH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Ku != Kv {
		goto ic
	}
	if pH <= a1 {
		goto O
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(Kw+a1<<2)))
	pI = *(*int32)(unsafe.Add(a, uint32(hi)))
	if pI < 1073741824 {
		hk = hi
		pK = pI
		goto cj
	}
	hl = hi
ck:
	tS = hl
	bU = a1 + 1
id:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = tS
	if eK == 0 {
		goto am
	}
	tT = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < tT {
		goto am
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = tU
	if tU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
am:
	tV = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[156])))
	jd = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[158])))
	NZ = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, NY, jd, NZ)
	a = m.M
	if c5 == 0 {
		goto ie
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < tW {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = tW + 1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c5
	eL = c5
ih:
	N3 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	N4 = m.G21
	if N3 == N4 {
		goto ii
	}
	eM = -2147483648
	eN = ak
	a3 = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a3
	N5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = N6
	N7 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[159])))
	if bV == 0 {
		uc = a3
		goto ij
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t3 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = t3 + 1
ik:
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	t4 = m.Env.PyObject_Vectorcall(m, N8, eN, eM, bV)
	a = m.M
	if a3 == 0 {
		goto ao
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < t5 {
		goto ao
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = t6
	if t6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ao:
	t7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t7 {
		goto cl
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t8
	if t8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cl:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+392))
	t9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < t9 {
		goto cm
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = ua
	if ua != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
cm:
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ub
	if t4 != 0 {
		goto il
	}
	uc = ub
ij:
	jk = 0
	kq = jk
	kr = jk
	ks = 777
	kt = jk
	ku = uc
im:
	if ku == 0 {
		ff = kq
		fg = kr
		fh = ks
		fi = kt
		goto ap
	}
	ba = kq
	bb = kr
	bc = ks
	bd = kt
	be = ku
w:
	yt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < yt {
		ff = ba
		fg = bb
		fh = bc
		fi = bd
		goto ap
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = yu
	if yu != 0 {
		ff = ba
		fg = bb
		fh = bc
		fi = bd
		goto ap
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ff = ba
	fg = bb
	fh = bc
	fi = bd
ap:
	n = l0
	o = l1
	p = b
	q = fg
	r = fh
	s = fi
	t = ff
	u = e
	goto c
gr:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cy = A
	goto u
C:
	yx = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[156])))
	kw = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[160])))
	Rk = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, Rj, kw, Rk)
	a = m.M
	if dB == 0 {
		goto in
	}
	yy = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < yy {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = yy + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dB
	fj = dB
ip:
	Ro = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	Rp = m.G21
	if Ro != Rp {
		bf = 0
		fk = cQ
		fl = -2147483648
		goto aq
	}
	ky = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	yB = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < yB {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = yB + 1
iq:
	yC = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < yC {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = yC + 1
ir:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ky
	kA = 1
	kB = b + 320
	yD = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < yD {
		bf = dC
		fk = kB
		fl = kA
		goto aq
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = yE
	if yE != 0 {
		bf = dC
		fk = kB
		fl = kA
		goto aq
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
	bf = dC
	fk = kB
	fl = kA
aq:
	Z1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Rq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Rq
	Z2 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	IV = 32
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_rotl(Z2, IV)
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = base.I64_rotl(Z1, IV)
	Rr = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Rr
	Rs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Rs
	Rt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = Rt
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bf
	Ru = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ru
	Rv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Rv
	Rw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dD
	if dD != 0 {
		goto is
	}
	yO = bf
it:
	yP = 0
	n = l0
	o = l1
	p = b
	q = yP
	r = 816
	s = yO
	t = yP
	u = e
	goto c
iu:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = x9
	yv = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < yv {
		dA = af
		goto C
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = yw
	if yw != 0 {
		dA = af
		goto C
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	dA = af
	goto C
iv:
	wd = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[156])))
	jM = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[162])))
	PI = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	dn = m.Env.X_PyDict_GetItem_KnownHash(m, PH, jM, PI)
	a = m.M
	if dn == 0 {
		goto iw
	}
	we = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < we {
		ay = dn
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = we + 1
	ay = dn
cn:
	wh = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[156])))
	jN = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[163])))
	PN = *(*int32)(unsafe.Add(a, uint32(jN)+12))
	e0 = m.Env.X_PyDict_GetItem_KnownHash(m, PM, jN, PN)
	a = m.M
	if e0 == 0 {
		goto ix
	}
	wi = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < wi {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = wi + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e0
iz:
	wm = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[156])))
	jO = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[164])))
	PS = *(*int32)(unsafe.Add(a, uint32(jO)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, PR, jO, PS)
	a = m.M
	if do == 0 {
		goto iA
	}
	wn = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < wn {
		e1 = do
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = wn + 1
	e1 = do
co:
	aV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aV != 0 {
		goto iB
	}
	n = l0
	o = l1
	p = b
	q = e1
	r = 795
	s = ay
	t = bW
	u = e
	goto c
O:
	pN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pN {
		goto cp
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pO
	if pO != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cp:
	KA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	KB = m.G5
	if KA != KB {
		goto iC
	}
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hm
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[132])))
	cT = Fn1801(m, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cT
	pP = 866
	if cT == hm {
		C = hm
		D = pP
		goto f
	}
	KE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	KF = m.G21
	if KE != KF {
		ep = -2147483643
		eq = cQ
		goto ar
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pQ {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = pQ + 1
iD:
	pR = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < pR {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = pR + 1
iE:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ho
	hq = 6
	hr = b + 320
	pS = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < pS {
		ep = hq
		eq = hr
		goto ar
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = pT
	if pT != 0 {
		ep = hq
		eq = hr
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ep = hq
	eq = hr
ar:
	KG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = KG
	KH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	KK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = KK
	KL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = KL
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = KJ
	hs = 0
	KM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pU = Fn1802(m, KM, eq, ep, hs)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, KN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(b)+388))
	pV = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < pV {
		goto cq
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = pW
	if pW != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cq:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = er
	if pU == er {
		E = l0
		F = l1
		B = b
		x = er
		G = pP
		y = hs
		z = er
		goto e
	}
	KO = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = pU
	Fn1763(m, KO)
	a = m.M
	ef = l0
	gN = b
	goto G
ib:
	pL = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if pL != 0 {
		tS = pL
		bU = a1
		goto id
	}
	pM = m.Env.PyErr_Occurred(m)
	a = m.M
	if pM == 0 {
		goto O
	}
	Kx = m.G25
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)))
	Kz = Fn1841(m, pM, Ky)
	a = m.M
	if Kz != 0 {
		goto iF
	}
	f = 776
	g = 0
	h = e
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(hk))) = pK + 1
	hl = hk
	goto ck
ic:
	if pH <= a1 {
		goto O
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e+16+a1<<2)))
	pJ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pJ {
		hl = hj
		goto ck
	}
	hk = hj
	pK = pJ
	goto cj
iF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
iC:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = pX
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[165])))
	pY = Fn1801(m, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = pY
	pZ = 869
	if pY == pX {
		ap = l0
		aq = l1
		ai = b
		ar = pZ
		goto l
	}
	KR = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[166])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	KS = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(KS)+72))
	if p1 == 0 {
		goto iG
	}
	KT = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, hu, p0)
	a = m.M
	hv = KT
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hv
	p2 = 870
	hw = 0
	if hv == hw {
		j = p2
		k = hw
		goto b
	}
	KV = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[166])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	KW = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(KW)+72))
	if p4 == 0 {
		goto iI
	}
	KX = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, hx, p3)
	a = m.M
	ch = KX
iJ:
	hy = 0
	if ch == hy {
		E = l0
		F = l1
		B = b
		x = hy
		G = p2
		y = hw
		z = hy
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	KZ = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	K0 = m.G21
	if KZ != K0 {
		es = -2147483646
		et = ak
		goto as
	}
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < p5 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = p5 + 1
iK:
	p6 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p6 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p6 + 1
iL:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hB
	hD = 3
	hE = b + 320
	p7 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < p7 {
		es = hD
		et = hE
		goto as
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = p8
	if p8 != 0 {
		es = hD
		et = hE
		goto as
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	es = hD
	et = hE
as:
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = K1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	p9 = 0
	Y = Fn1802(m, K3, et, es, p9)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn1763(m, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = p9
	hF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qa = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < qa {
		goto cr
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = qb
	if qb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	qc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qc {
		goto cs
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qd
	if qd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cs:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qe = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < qe {
		goto ct
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = qf
	if qf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ct:
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qg
	if Y == qg {
		ap = l0
		aq = l1
		ai = b
		ar = pZ
		goto l
	}
	qh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	K5 = m.G31
	if qh == K5 {
		goto iM
	}
	K6 = m.G30
	if qh != K6 {
		goto iN
	}
	qi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qi != 2 {
		cU = qi
		goto cu
	}
	qj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qk {
		ql = qj
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = qk + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ql = K7
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(hI)))
	if qm <= 1073741823 {
		qt = qm
		hM = hI
		goto cv
	}
	cV = hI
cw:
	qu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qu {
		eu = cV
		goto at
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qv
	if qv != 0 {
		eu = cV
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	eu = cV
at:
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Lk
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = eu
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qD
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[165])))
	qE = Fn1801(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qE
	qF = 872
	if qE == qD {
		ap = l0
		aq = l1
		ai = b
		ar = qF
		goto l
	}
	Ln = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[167])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Lo = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(Lo)+72))
	if qH == 0 {
		goto iP
	}
	Lp = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, hR, qG)
	a = m.M
	hS = Lp
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hS
	qI = 0
	if hS != 0 {
		goto iR
	}
	j = 873
	k = qI
	goto b
iG:
	KU = m.Env.PyObject_GetAttr(m, hu, p0)
	a = m.M
	hv = KU
	goto iH
iI:
	KY = m.Env.PyObject_GetAttr(m, hx, p3)
	a = m.M
	ch = KY
	goto iJ
k:
	tR = 0
	d4 = l0
	d5 = l1
	d6 = b
	d7 = tR
	d8 = aH
	d9 = aI
	ea = tR
	eb = aJ
	goto X
cx:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tM = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < tM {
		goto cy
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = tN
	if tN != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
cy:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jc
	tO = 869
	NU = Fn2077(m)
	a = m.M
	if NU != 0 {
		j = tO
		k = jc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = tL
	tP = m.G1
	if hO != 0 {
		goto iS
	}
	tQ = 24961
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = tP + tQ
	NV = m.G24
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	NX = m.Env.PyErr_Format(m, NW, tP+48057, b+304)
	a = m.M
	j = tO
	k = jc
	goto b
iU:
	qx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qx {
		goto cz
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qy
	if qy != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cz:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Lf = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(Lf)+112))
	hO = m.T0[hN].(func(*base.Module, int32) int32)(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hO
	if hO != 0 {
		goto iV
	}
	tL = 0
	goto cx
cA:
	aH = 869
	aI = 0
	aJ = Y
	goto k
iN:
	qw = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = qw
	if qw != 0 {
		goto iU
	}
	goto cA
cv:
	*(*int32)(unsafe.Add(a, uint32(hM))) = qt + 1
	cV = hM
	goto cw
iW:
	hK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hK
	qr = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < qr {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = qr + 1
iX:
	hL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741824 <= qs {
		cV = hL
		goto cw
	}
	qt = qs
	hM = hL
	goto cv
cu:
	if cU < 3 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	K8 = m.G1
	K9 = m.G24
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = m.Env.PyErr_Format(m, La, K8+94881, b+272)
	a = m.M
	goto cA
iM:
	qn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if qn == 2 {
		goto iW
	}
	cU = qn
	goto cu
iY:
	hJ = 0
	qo = 869
	if cU < hJ {
		aH = qo
		aI = hJ
		aJ = Y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cU
	qp = m.G1
	if cU == 1 {
		goto iZ
	}
	qq = 24961
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = qp + qq
	Lc = m.G24
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	Le = m.Env.PyErr_Format(m, Ld, qp+48057, b+288)
	a = m.M
	aH = qo
	aI = hJ
	aJ = Y
	goto k
iZ:
	qq = 95378
	goto i0
iV:
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hP = m.T0[hN].(func(*base.Module, int32) int32)(m, Lg)
	a = m.M
	if hP == 0 {
		tL = 1
		goto cx
	}
	qA = 0
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Li = m.T0[hN].(func(*base.Module, int32) int32)(m, Lh)
	a = m.M
	Lj = Fn2080(m, Li, 2)
	a = m.M
	if !(qA <= Lj) {
		am = 869
		an = hP
		ao = qA
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qB = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < qB {
		goto cB
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qC
	if qC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	eu = hP
	goto at
iP:
	Lq = m.Env.PyObject_GetAttr(m, hR, qG)
	a = m.M
	hS = Lq
	goto iQ
iR:
	Lr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[167])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Ls = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(Ls)+72))
	if qK == 0 {
		goto i1
	}
	Lt = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, hT, qJ)
	a = m.M
	hU = Lt
i2:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hU
	if hU != 0 {
		goto i3
	}
	j = 874
	k = qI
	goto b
i1:
	Lu = m.Env.PyObject_GetAttr(m, hT, qJ)
	a = m.M
	hU = Lu
	goto i2
i3:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Lv = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	Lw = m.G21
	if Lv != Lw {
		ev = -2147483646
		cX = 0
		ew = ak
		goto au
	}
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qL {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = qL + 1
i4:
	qM = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < qM {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = qM + 1
i5:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hW
	hY = 3
	hZ = b + 320
	qN = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < qN {
		ev = hY
		cX = cW
		ew = hZ
		goto au
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = qO
	if qO != 0 {
		ev = hY
		cX = cW
		ew = hZ
		goto au
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
	ev = hY
	cX = cW
	ew = hZ
au:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cX
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Z = Fn1802(m, Lz, ew, ev, 0)
	a = m.M
	Fn1763(m, cX)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	qP = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qP {
		goto cC
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qQ
	if qQ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	qR = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < qR {
		goto cD
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = qS
	if qS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qT = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < qT {
		goto cE
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = qU
	if qU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cE:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = qV
	if Z == qV {
		ap = l0
		aq = l1
		ai = b
		ar = qF
		goto l
	}
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	LA = m.G31
	if qW == LA {
		goto i6
	}
	LB = m.G30
	if qW != LB {
		goto i7
	}
	qX = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if qX != 2 {
		cY = qX
		goto cF
	}
	qY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(qY)))
	qZ = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qZ {
		q0 = qY
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qZ + 1
	LC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q0 = LC
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(q0)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < q1 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = q1 + 1
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h4
cG:
	q8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < q8 {
		goto av
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = q9
	if q9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
av:
	LP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = LQ
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ib
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[165])))
	ri = Fn1801(m, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ri
	rj = 876
	if ri == ib {
		ap = l0
		aq = l1
		ai = b
		ar = rj
		goto l
	}
	LT = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[168])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+48))
	LU = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(LU)+72))
	if rl == 0 {
		goto ja
	}
	LV = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, ic, rk)
	a = m.M
	id = LV
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = id
	rm = 0
	if id != 0 {
		goto jc
	}
	j = 877
	k = rm
	goto b
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tG = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < tG {
		goto cI
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = tH
	if tH != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cI:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ja
	tI = 872
	NQ = Fn2077(m)
	a = m.M
	if NQ != 0 {
		j = tI
		k = ja
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = tF
	tJ = m.G1
	if h9 != 0 {
		goto jd
	}
	tK = 24961
je:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = tJ + tK
	NR = m.G24
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	NT = m.Env.PyErr_Format(m, NS, tJ+48057, b+256)
	a = m.M
	j = tI
	k = ja
	goto b
jf:
	rb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rb {
		goto cJ
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rc
	if rc != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cJ:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+384))
	LK = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(LK)+112))
	h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h9
	if h9 != 0 {
		goto jg
	}
	tF = 0
	goto cH
cK:
	aH = 872
	aI = 0
	aJ = Z
	goto k
i7:
	ra = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ra
	if ra != 0 {
		goto jf
	}
	goto cK
jh:
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = h6
	q6 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < q6 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = q6 + 1
ji:
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h7
	q7 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < q7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = q7 + 1
	goto cG
cF:
	if cY < 3 {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	LD = m.G1
	LE = m.G24
	LF = *(*int32)(unsafe.Add(a, uint32(LE)))
	LG = m.Env.PyErr_Format(m, LF, LD+94881, b+224)
	a = m.M
	goto cK
i6:
	q2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if q2 == 2 {
		goto jh
	}
	cY = q2
	goto cF
jj:
	h5 = 0
	q3 = 872
	if cY < h5 {
		aH = q3
		aI = h5
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	q4 = m.G1
	if cY == 1 {
		goto jk
	}
	q5 = 24961
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q4 + q5
	LH = m.G24
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = m.Env.PyErr_Format(m, LI, q4+48057, b+240)
	a = m.M
	aH = q3
	aI = h5
	aJ = Z
	goto k
jk:
	q5 = 95378
	goto jl
jg:
	LL = *(*int32)(unsafe.Add(a, uint32(b)+384))
	re = m.T0[h8].(func(*base.Module, int32) int32)(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = re
	if re == 0 {
		tF = 1
		goto cH
	}
	rf = 0
	LM = *(*int32)(unsafe.Add(a, uint32(b)+384))
	LN = m.T0[h8].(func(*base.Module, int32) int32)(m, LM)
	a = m.M
	LO = Fn2080(m, LN, 2)
	a = m.M
	if !(rf <= LO) {
		j = 872
		k = rf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+384))
	rg = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rg {
		goto cL
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = rh
	if rh != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	goto av
ja:
	LW = m.Env.PyObject_GetAttr(m, ic, rk)
	a = m.M
	id = LW
	goto jb
jc:
	LX = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[149])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+108))
	LY = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if ro == 0 {
		goto jm
	}
	LZ = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, ie, rn)
	a = m.M
	ci = LZ
jn:
	if ci != 0 {
		goto jo
	}
	j = 878
	k = rm
	goto b
jm:
	L0 = m.Env.PyObject_GetAttr(m, ie, rn)
	a = m.M
	ci = L0
	goto jn
jo:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ma = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	Mb = m.G21
	if Ma != Mb {
		ex = -2147483646
		ey = ak
		goto aw
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	rp = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < rp {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = rp + 1
jp:
	rq = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rq {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = rq + 1
jq:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ii
	ik = 3
	il = b + 320
	rr = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < rr {
		ex = ik
		ey = il
		goto aw
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = rs
	if rs != 0 {
		ex = ik
		ey = il
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	ex = ik
	ey = il
aw:
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Mc
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ci
	Md = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rt = 0
	aa = Fn1802(m, Me, ey, ex, rt)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn1763(m, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = rt
	im = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ru = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ru {
		goto cM
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rv
	if rv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	rw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rw {
		goto cN
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = rx
	if rx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cN:
	in = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ry = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ry {
		goto cO
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = rz
	if rz != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cO:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rA
	if aa == rA {
		ap = l0
		aq = l1
		ai = b
		ar = rj
		goto l
	}
	rB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Mg = m.G31
	if rB == Mg {
		goto jr
	}
	Mh = m.G30
	if rB != Mh {
		goto js
	}
	rC = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rC != 2 {
		cZ = rC
		goto cP
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	io = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < rE {
		rF = rD
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = rE + 1
	Mi = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	rF = Mi
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(rF)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(ip)))
	if rG <= 1073741823 {
		rN = rG
		it = ip
		goto cQ
	}
	c0 = ip
cR:
	rO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rO {
		ez = c0
		goto ax
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rP
	if rP != 0 {
		ez = c0
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ez = c0
ax:
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Mv
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ez
	rX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rX
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[165])))
	rY = Fn1801(m, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = rY
	rZ = 880
	if rY == rX {
		ap = l0
		aq = l1
		ai = b
		ar = rZ
		goto l
	}
	My = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[169])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Mz = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	r1 = *(*int32)(unsafe.Add(a, uint32(Mz)+72))
	if r1 == 0 {
		goto ju
	}
	MA = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, iy, r0)
	a = m.M
	iz = MA
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iz
	r2 = 0
	if iz != 0 {
		goto jw
	}
	j = 881
	k = r2
	goto b
cS:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tA = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < tA {
		goto cT
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = tB
	if tB != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cT:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i8
	tC = 876
	NM = Fn2077(m)
	a = m.M
	if NM != 0 {
		j = tC
		k = i8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tz
	tD = m.G1
	if iv != 0 {
		goto jx
	}
	tE = 24961
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tD + tE
	NN = m.G24
	NO = *(*int32)(unsafe.Add(a, uint32(NN)))
	NP = m.Env.PyErr_Format(m, NO, tD+48057, b+208)
	a = m.M
	j = tC
	k = i8
	goto b
jz:
	rR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rR {
		goto cU
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rS
	if rS != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cU:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Mq = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(Mq)+112))
	iv = m.T0[iu].(func(*base.Module, int32) int32)(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iv
	if iv != 0 {
		goto jA
	}
	tz = 0
	goto cS
cV:
	aH = 876
	aI = 0
	aJ = aa
	goto k
js:
	rQ = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = rQ
	if rQ != 0 {
		goto jz
	}
	goto cV
cQ:
	*(*int32)(unsafe.Add(a, uint32(it))) = rN + 1
	c0 = it
	goto cR
jB:
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ir
	rL = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < rL {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = rL + 1
jC:
	is = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	rM = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741824 <= rM {
		c0 = is
		goto cR
	}
	rN = rM
	it = is
	goto cQ
cP:
	if cZ < 3 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	Mj = m.G1
	Mk = m.G24
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	Mm = m.Env.PyErr_Format(m, Ml, Mj+94881, b+176)
	a = m.M
	goto cV
jr:
	rH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rH == 2 {
		goto jB
	}
	cZ = rH
	goto cP
jD:
	iq = 0
	rI = 876
	if cZ < iq {
		aH = rI
		aI = iq
		aJ = aa
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cZ
	rJ = m.G1
	if cZ == 1 {
		goto jE
	}
	rK = 24961
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rJ + rK
	Mn = m.G24
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mp = m.Env.PyErr_Format(m, Mo, rJ+48057, b+192)
	a = m.M
	aH = rI
	aI = iq
	aJ = aa
	goto k
jE:
	rK = 95378
	goto jF
jA:
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+384))
	iw = m.T0[iu].(func(*base.Module, int32) int32)(m, Mr)
	a = m.M
	if iw == 0 {
		tz = 1
		goto cS
	}
	rU = 0
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Mt = m.T0[iu].(func(*base.Module, int32) int32)(m, Ms)
	a = m.M
	Mu = Fn2080(m, Mt, 2)
	a = m.M
	if !(rU <= Mu) {
		am = 876
		an = iw
		ao = rU
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+384))
	rV = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rV {
		goto cW
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rW
	if rW != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	ez = iw
	goto ax
ju:
	MB = m.Env.PyObject_GetAttr(m, iy, r0)
	a = m.M
	iz = MB
	goto jv
jw:
	MC = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[170])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	MD = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	r4 = *(*int32)(unsafe.Add(a, uint32(MD)+72))
	if r4 == 0 {
		goto jG
	}
	ME = m.T0[r4].(func(*base.Module, int32, int32) int32)(m, iA, r3)
	a = m.M
	iB = ME
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iB
	if iB != 0 {
		goto jI
	}
	j = 882
	k = r2
	goto b
jG:
	MF = m.Env.PyObject_GetAttr(m, iA, r3)
	a = m.M
	iB = MF
	goto jH
jI:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	MG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	MH = m.G21
	if MG != MH {
		eA = -2147483646
		c2 = 0
		eB = ak
		goto ay
	}
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < r5 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = r5 + 1
jJ:
	r6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < r6 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = r6 + 1
jK:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iD
	iF = 3
	iG = b + 320
	r7 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < r7 {
		eA = iF
		c2 = c1
		eB = iG
		goto ay
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = r8
	if r8 != 0 {
		eA = iF
		c2 = c1
		eB = iG
		goto ay
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	eA = iF
	c2 = c1
	eB = iG
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c2
	MI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = MJ
	MK = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ab = Fn1802(m, MK, eB, eA, 0)
	a = m.M
	Fn1763(m, c2)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	r9 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < r9 {
		goto cX
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = sa
	if sa != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(b)+388))
	sb = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < sb {
		goto cY
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = sc
	if sc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	sd = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < sd {
		goto cZ
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = se
	if se != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cZ:
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = sf
	if ab == sf {
		ap = l0
		aq = l1
		ai = b
		ar = rZ
		goto l
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ML = m.G31
	if sg == ML {
		goto jL
	}
	MM = m.G30
	if sg != MM {
		goto jM
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if sh != 2 {
		c3 = sh
		goto c0
	}
	si = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < sj {
		sk = si
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = sj + 1
	MN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	sk = MN
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(sk)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < sl {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = sl + 1
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iL
c1:
	ss = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ss {
		goto az
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = st
	if st != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = M1
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bS
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	M4 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eC = Fn2146(m, M2+826432, M3, M4)
	a = m.M
	if eC != 0 {
		goto jP
	}
	j = 884
	k = bS
	goto b
c2:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tu = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < tu {
		goto c3
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = tv
	if tv != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
c3:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = i6
	tw = 880
	NI = Fn2077(m)
	a = m.M
	if NI != 0 {
		j = tw
		k = i6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tt
	tx = m.G1
	if iQ != 0 {
		goto jQ
	}
	ty = 24961
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tx + ty
	NJ = m.G24
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NL = m.Env.PyErr_Format(m, NK, tx+48057, b+160)
	a = m.M
	j = tw
	k = i6
	goto b
jS:
	sv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sv {
		goto c4
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sw
	if sw != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c4:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	MV = *(*int32)(unsafe.Add(a, uint32(sx)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(MV)+112))
	iQ = m.T0[iP].(func(*base.Module, int32) int32)(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iQ
	if iQ != 0 {
		goto jT
	}
	tt = 0
	goto c2
c5:
	aH = 880
	aI = 0
	aJ = ab
	goto k
jM:
	su = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = su
	if su != 0 {
		goto jS
	}
	goto c5
jU:
	iN = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iN
	sq = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < sq {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = sq + 1
jV:
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iO
	sr = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < sr {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = sr + 1
	goto c1
c0:
	if c3 < 3 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	MO = m.G1
	MP = m.G24
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	MR = m.Env.PyErr_Format(m, MQ, MO+94881, b+128)
	a = m.M
	goto c5
jL:
	sm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if sm == 2 {
		goto jU
	}
	c3 = sm
	goto c0
jW:
	iM = 0
	sn = 880
	if c3 < iM {
		aH = sn
		aI = iM
		aJ = ab
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	so = m.G1
	if c3 == 1 {
		goto jX
	}
	sp = 24961
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = so + sp
	MS = m.G24
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	MU = m.Env.PyErr_Format(m, MT, so+48057, b+144)
	a = m.M
	aH = sn
	aI = iM
	aJ = ab
	goto k
jX:
	sp = 95378
	goto jY
jT:
	MW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	sy = m.T0[iP].(func(*base.Module, int32) int32)(m, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sy
	if sy == 0 {
		tt = 1
		goto c2
	}
	sz = 0
	MX = *(*int32)(unsafe.Add(a, uint32(b)+384))
	MY = m.T0[iP].(func(*base.Module, int32) int32)(m, MX)
	a = m.M
	MZ = Fn2080(m, MY, 2)
	a = m.M
	if !(sz <= MZ) {
		j = 880
		k = sz
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+384))
	sA = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sA {
		goto c6
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = sB
	if sB != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	goto az
jP:
	sC = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sC {
		goto c7
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sD
	if sD != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
c7:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eD = Fn2146(m, M5+826432, M6, M7)
	a = m.M
	if eD == 0 {
		j = 885
		k = bS
		goto b
	}
	sE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sE {
		goto c8
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sF
	if sF != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
c8:
	M8 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Na = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eE = Fn2146(m, M8+826432, M9, Na)
	a = m.M
	if eE == 0 {
		j = 886
		k = bS
		goto b
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < sG {
		goto c9
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = sH
	if sH != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
c9:
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eF = Fn2146(m, Nb+826432, Nc, Nd)
	a = m.M
	if eF == 0 {
		j = 887
		k = bS
		goto b
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sI {
		goto da
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sJ
	if sJ != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
da:
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cj = Fn2100(m, Ne, Nf)
	a = m.M
	if cj == 0 {
		j = 888
		k = bS
		goto b
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sK = Fn2100(m, cj, Ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sK
	if sK != 0 {
		goto jZ
	}
	sR = 0
	sS = 888
	sT = cj
j0:
	sU = 0
	d4 = l0
	d5 = l1
	d6 = b
	d7 = sR
	d8 = sS
	d9 = sU
	ea = sU
	eb = sT
	goto X
j1:
	sV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sV {
		goto db
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sW
	if sW != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
db:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Nk
	sX = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < sX {
		goto dc
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = sY
	if sY != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
dc:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sZ
	Nl = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[171])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Nm = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(Nm)+72))
	if s1 == sZ {
		goto j2
	}
	Nn = m.T0[s1].(func(*base.Module, int32, int32) int32)(m, iU, s0)
	a = m.M
	a2 = Nn
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a2
	s2 = 889
	if a2 == 0 {
		aS = s2
		goto n
	}
	Np = m.G12
	if a2 == Np {
		goto dd
	}
	Nq = m.G11
	if a2 == Nq {
		goto dd
	}
	Nr = m.G5
	if a2 != Nr {
		goto j4
	}
dd:
	Ns = m.G12
	s4 = base.B2i32(a2 != Ns)
	eH = a2
j5:
	s5 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < s5 {
		goto de
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = s6
	if s6 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if s4 != 0 {
		goto by
	}
	Nu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[172])))
	s7 = Fn1801(m, Nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = s7
	if s7 != 0 {
		goto j6
	}
	ap = l0
	aq = l1
	ai = b
	ar = 893
	goto l
jZ:
	sL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sL {
		goto df
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sM
	if sM != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
df:
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Ni = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = Fn2100(m, Nh, Ni)
	a = m.M
	if ck == 0 {
		C = 0
		D = 888
		goto f
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+388))
	sN = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < sN {
		goto dg
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = sO
	if sO != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
dg:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sP
	Nj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sQ = m.Env.PyNumber_InPlaceAdd(m, Nj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = sQ
	if sQ != 0 {
		goto j1
	}
	sR = sP
	sS = 888
	sT = ck
	goto j0
j2:
	No = m.Env.PyObject_GetAttr(m, iU, s0)
	a = m.M
	a2 = No
	goto j3
j4:
	eG = 0
	s3 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if s3 < eG {
		E = l0
		F = l1
		B = b
		x = eG
		G = s2
		y = eG
		z = eG
		goto e
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+388))
	s4 = base.B2i32(s3 == 0)
	eH = Nt
	goto j5
j6:
	Nw = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[171])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Nx = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	s9 = *(*int32)(unsafe.Add(a, uint32(Nx)+72))
	if s9 == 0 {
		goto j7
	}
	Ny = m.T0[s9].(func(*base.Module, int32, int32) int32)(m, iV, s8)
	a = m.M
	iW = Ny
j8:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iW
	if iW != 0 {
		goto j9
	}
	C = 0
	D = 894
	goto f
j7:
	Nz = m.Env.PyObject_GetAttr(m, iV, s8)
	a = m.M
	iW = Nz
	goto j8
j9:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+392))
	NA = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	NB = m.G21
	if NA == NB {
		goto ka
	}
	eI = -2147483648
	eJ = cQ
	cl = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cl
	NC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = NC
	ND = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ND
	NE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = NE
	NF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[173])))
	if bT == 0 {
		tn = cl
		goto kb
	}
	te = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < te {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = te + 1
kc:
	NG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	NH = m.Env.PyObject_Vectorcall(m, NG, eJ, eI, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = NH
	Fn1763(m, cl)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tf = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < tf {
		goto dh
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = tg
	if tg != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	th = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < th {
		goto di
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ti
	if ti != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
di:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	tj = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < tj {
		goto dj
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = tk
	if tk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
dj:
	tl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if tm != 0 {
		goto kd
	}
	tn = tl
kb:
	f = 893
	g = 0
	h = tn
	goto a
ka:
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ta {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ta + 1
ke:
	tb = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < tb {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = tb + 1
kf:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = iY
	i0 = 1
	i1 = b + 320
	tc = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < tc {
		eI = i0
		eJ = i1
		cl = c4
		goto aA
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = td
	if td != 0 {
		eI = i0
		eJ = i1
		cl = c4
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	eI = i0
	eJ = i1
	cl = c4
	goto aA
kd:
	to = Fn2140(m, l0, tm, b+396)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	tp = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < tp {
		goto dk
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = tq
	if tq != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dk:
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = tr
	if to == 1 {
		goto kg
	}
	if to != 0 {
		C = tr
		D = 893
		goto f
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ts
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	a0 = ts
	goto Y
kg:
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	aj = b
	goto i
jQ:
	ty = 95378
	goto jR
jx:
	tE = 95378
	goto jy
jd:
	tK = 95378
	goto je
iS:
	tQ = 95378
	goto iT
ie:
	tX = m.Env.PyErr_Occurred(m)
	a = m.M
	if tX == 0 {
		goto dl
	}
	N0 = m.G15
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
	N2 = m.Env.PyErr_GivenExceptionMatches(m, tX, N1)
	a = m.M
	if N2 != 0 {
		goto kh
	}
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = tY
	f = 777
	g = tY
	h = e
	goto a
dl:
	je = Fn1813(m, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = je
	if je != 0 {
		eL = je
		goto ih
	}
	f = 777
	g = 0
	h = e
	goto a
kh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
ii:
	jf = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	tZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tZ {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tZ + 1
ki:
	t0 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < t0 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = t0 + 1
kj:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jf
	jh = 1
	ji = b + 320
	t1 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < t1 {
		eM = jh
		eN = ji
		a3 = c6
		goto an
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = t2
	if t2 != 0 {
		eM = jh
		eN = ji
		a3 = c6
		goto an
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	eM = jh
	eN = ji
	a3 = c6
	goto an
il:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = t4
	if eO == 0 {
		goto aB
	}
	ud = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ud {
		goto aB
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ue
	if ue != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aB:
	N9 = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[140])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Oa = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(Oa)+72))
	if ug == 0 {
		goto kk
	}
	Ob = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, jl, uf)
	a = m.M
	aw = Ob
kl:
	bW = 0
	if aw != 0 {
		goto km
	}
	f = 780
	g = bW
	h = e
	goto a
kk:
	Oc = m.Env.PyObject_GetAttr(m, jl, uf)
	a = m.M
	aw = Oc
	goto kl
km:
	Od = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[174])))
	Oe = m.G5
	if c7 != Oe {
		goto kn
	}
	Of = m.G5
	if aw != Of {
		goto P
	}
	c8 = 1
Q:
	uk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < uk {
		goto dm
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ul
	if ul != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dm:
	if c8 == 0 {
		goto dn
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Op = m.G5
	if eP == Op {
		goto dn
	}
	Oq = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[140])))
	Or = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Or)+72))
	if un == 0 {
		goto ko
	}
	Os = m.T0[un].(func(*base.Module, int32, int32) int32)(m, eP, um)
	a = m.M
	ax = Os
kp:
	if ax != 0 {
		goto kq
	}
	f = 781
	g = bW
	h = e
	goto a
kr:
	Oo = m.Env.PyUnicode_Equal(m, aw, c7)
	a = m.M
	c8 = base.B2i32(Oo != 0)
	goto Q
P:
	uh = 780
	a4 = m.Env.PyObject_RichCompare(m, aw, c7, int32(2))
	a = m.M
	if a4 == 0 {
		am = uh
		an = aw
		ao = e
		goto j
	}
	Oj = m.G12
	if a4 == Oj {
		goto do
	}
	Ok = m.G11
	if a4 == Ok {
		goto do
	}
	Ol = m.G5
	if a4 != Ol {
		goto ks
	}
do:
	Om = m.G12
	jn = base.B2i32(a4 == Om)
kt:
	ui = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ui {
		goto dp
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = uj
	if uj != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dp:
	if jn < 0 {
		am = uh
		an = aw
		ao = e
		goto j
	}
	c8 = jn
	goto Q
kn:
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Og = m.G33
	if jm == Og {
		goto P
	}
	Oh = m.G34
	if jm != Oh {
		goto ku
	}
	if aw != c7 {
		goto P
	}
	c8 = 1
	goto Q
ku:
	Oi = m.G20
	if jm != Oi {
		goto P
	}
	if aw != c7 {
		goto kr
	}
	c8 = 1
	goto Q
ks:
	On = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	jn = On
	goto kt
dn:
	goto iv
ko:
	Ot = m.Env.PyObject_GetAttr(m, eP, um)
	a = m.M
	ax = Ot
	goto kp
kq:
	uo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uo {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = uo + 1
kv:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		up = 0
		ba = up
		bb = ax
		bc = 781
		bd = up
		be = ax
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c9
	uq = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ax
	a5 = m.Env.PyObject_VectorcallMethod(m, Ov, b+320, int32(-2147483645), int32(0))
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ur {
		goto dq
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = us
	if us != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dq:
	ut = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ut {
		goto dr
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uu
	if uu != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dr:
	uv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uv {
		goto ds
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uw
	if uw != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ds:
	cm = 0
	eQ = 781
	if a5 == cm {
		v = cm
		w = eQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a5
	ux = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ux {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ux + 1
kw:
	uy = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[156])))
	jo = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[176])))
	Ox = *(*int32)(unsafe.Add(a, uint32(jo)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, Ow, jo, Ox)
	a = m.M
	if da == 0 {
		goto kx
	}
	uz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uz {
		bX = da
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = uz + 1
	bX = da
dt:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db != 0 {
		goto ky
	}
	n = l0
	o = l1
	p = b
	q = bX
	r = eQ
	s = a5
	t = 0
	u = e
	goto c
kx:
	uA = m.Env.PyErr_Occurred(m)
	a = m.M
	if uA == 0 {
		goto kz
	}
	Oy = m.G15
	Oz = *(*int32)(unsafe.Add(a, uint32(Oy)))
	OA = m.Env.PyErr_GivenExceptionMatches(m, uA, Oz)
	a = m.M
	if OA == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kz:
	uB = Fn1813(m, jo)
	a = m.M
	if uB == 0 {
		goto bn
	}
	bX = uB
	goto dt
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bX
	OB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = OB
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[142])))
	uC = 0
	uD = m.Env.PyObject_VectorcallMethod(m, OD, b+320, int32(-2147483645), uC)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if eR == uC {
		goto aC
	}
	uE = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < uE {
		goto aC
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = uF
	if uF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	uG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uG {
		goto du
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uH
	if uH != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
du:
	uI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uI {
		goto dv
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = uJ
	if uJ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
dv:
	uK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < uK {
		goto dw
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uL
	if uL != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dw:
	if uD == 0 {
		v = cm
		w = eQ
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = uD
	if eS == 0 {
		goto aD
	}
	uM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < uM {
		goto aD
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = uN
	if uN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	uO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uO {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = uO + 1
kA:
	uP = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[156])))
	jp = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[177])))
	OF = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, OE, jp, OF)
	a = m.M
	if dc == 0 {
		goto kB
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < uQ {
		bz = dc
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = uQ + 1
	bz = dc
dx:
	jq = 782
	jr = m.Env.PyDict_New(m)
	a = m.M
	if jr != 0 {
		goto kC
	}
	n = l0
	o = l1
	p = b
	q = cm
	r = jq
	s = a6
	t = bz
	u = e
	goto c
kB:
	uR = m.Env.PyErr_Occurred(m)
	a = m.M
	if uR == 0 {
		goto kD
	}
	OG = m.G15
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	OI = m.Env.PyErr_GivenExceptionMatches(m, uR, OH)
	a = m.M
	if OI == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kD:
	uS = Fn1813(m, jp)
	a = m.M
	if uS == 0 {
		goto bo
	}
	bz = uS
	goto dx
kC:
	dd = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dd
	if dd == 0 {
		n = l0
		o = l1
		p = b
		q = jr
		r = jq
		s = a6
		t = bz
		u = e
		goto c
	}
	OJ = m.G5
	uT = *(*int32)(unsafe.Add(a, uint32(OJ)))
	if 1073741823 < uT {
		goto kE
	}
	OK = m.G5
	*(*int32)(unsafe.Add(a, uint32(OK))) = uT + 1
kE:
	*(*int32)(unsafe.Add(a, uint32(dd)+20)) = jr
	OL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = OL
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bz
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a6
	I = m.Env.PyObject_VectorcallMethod(m, ON, b+320, int32(-2147483645), int32(0))
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uU {
		goto dy
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uV
	if uV != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dy:
	uW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uW {
		goto dz
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uX
	if uX != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dz:
	js = *(*int32)(unsafe.Add(a, uint32(b)+392))
	uY = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < uY {
		goto dA
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = uZ
	if uZ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
dA:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jt
	if I == jt {
		v = jt
		w = jq
		goto d
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	OO = m.G31
	if u0 == OO {
		goto kF
	}
	OP = m.G30
	if u0 != OP {
		goto kG
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if u1 != 2 {
		de = u1
		goto dB
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(u2)))
	u3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < u3 {
		u4 = u2
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = u3 + 1
	OQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	u4 = OQ
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if u5 <= 1073741823 {
		vc = u5
		jz = jv
		goto dC
	}
	df = jv
dD:
	vd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < vd {
		dh = df
		goto R
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ve
	if ve == 0 {
		vk = I
		vl = df
		goto dE
	}
	dh = df
R:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O1
	if eT == 0 {
		goto aE
	}
	vm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < vm {
		goto aE
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = vn
	if vn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
aE:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vo
	if eU == vo {
		goto aF
	}
	vp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < vp {
		goto aF
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = vq
	if vq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
aF:
	O2 = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[140])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	O3 = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(O3)+72))
	if vs == 0 {
		goto kI
	}
	O4 = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, jC, vr)
	a = m.M
	a7 = O4
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a7
	vt = 784
	if a7 == 0 {
		bx = vt
		goto p
	}
	vu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vu {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = vu + 1
kK:
	vv = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = O6
	O7 = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a7
	di = m.Env.PyObject_VectorcallMethod(m, O7, b+320, int32(-2147483646), int32(0))
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vw {
		goto dF
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vx
	if vx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	vy = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < vy {
		goto dG
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = vz
	if vz != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dG:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jE
	if di == jE {
		v = jE
		w = vt
		goto d
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	vA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < vA {
		goto dH
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = vB
	if vB != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dH:
	if O8 != di {
		goto dI
	}
	eV = 0
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+132))
	vC = m.Env.PySequence_Contains(m, O9, Pa)
	a = m.M
	if eV <= vC {
		goto kL
	}
	f = 785
	g = eV
	h = e
	goto a
dE:
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
	dh = vl
	goto R
kG:
	aK = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if aK != 0 {
		goto kM
	}
	am = 782
	an = I
	ao = e
	goto j
dC:
	*(*int32)(unsafe.Add(a, uint32(jz))) = vc + 1
	df = jz
	goto dD
kN:
	jx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jx
	va = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < va {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = va + 1
kO:
	jy = *(*int32)(unsafe.Add(a, uint32(I)+20))
	vb = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741824 <= vb {
		df = jy
		goto dD
	}
	vc = vb
	jz = jy
	goto dC
dB:
	if de < 3 {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	OR = m.G1
	OS = m.G24
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	OU = m.Env.PyErr_Format(m, OT, OR+94881, b+32)
	a = m.M
	am = 782
	an = I
	ao = e
	goto j
kF:
	u6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if u6 == 2 {
		goto kN
	}
	de = u6
	goto dB
kP:
	jw = 0
	u7 = 782
	if !(jw <= de) {
		aC = u7
		aD = jw
		aE = I
		aF = 0
		aG = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	u8 = m.G1
	if de == 1 {
		goto kQ
	}
	u9 = 24961
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u8 + u9
	OV = m.G24
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	OX = m.Env.PyErr_Format(m, OW, u8+48057, b+48)
	a = m.M
	aC = u7
	aD = jw
	aE = I
	aF = 0
	aG = e
	goto m
kQ:
	u9 = 95378
	goto kR
kM:
	vf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < vf {
		goto dJ
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = vg
	if vg != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dJ:
	OY = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(OY)+112))
	jB = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jB
	if jB == 0 {
		Io = 0
		goto bp
	}
	dg = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if dg == 0 {
		Io = 1
		goto bp
	}
	vh = 0
	OZ = m.T0[jA].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	O0 = Fn2080(m, OZ, 2)
	a = m.M
	if !(vh <= O0) {
		n = l0
		o = l1
		p = b
		q = vh
		r = 782
		s = aK
		t = dg
		u = e
		goto c
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vi {
		dh = dg
		goto R
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vj
	if vj != 0 {
		dh = dg
		goto R
	}
	vk = aK
	vl = dg
	goto dE
kI:
	O5 = m.Env.PyObject_GetAttr(m, jC, vr)
	a = m.M
	a7 = O5
	goto kJ
kS:
	Ps = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[139])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Pt = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(Pt)+72))
	if vZ == 0 {
		goto kT
	}
	Pu = m.T0[vZ].(func(*base.Module, int32, int32) int32)(m, jJ, vY)
	a = m.M
	co = Pu
kU:
	if co != 0 {
		goto kV
	}
	f = 792
	g = eV
	h = e
	goto a
dI:
	vD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vD
	dj = 787
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[179])))
	aO = Fn1801(m, Pc)
	a = m.M
	if aO == vD {
		bx = dj
		goto p
	}
	Pd = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[180])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Pe = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(Pe)+72))
	if vF == 0 {
		goto kW
	}
	Pf = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, jF, vE)
	a = m.M
	bY = Pf
kX:
	if bY != 0 {
		goto kY
	}
	f = 788
	g = aO
	h = e
	goto a
kL:
	if vC != 0 {
		goto kS
	}
	goto dI
kW:
	Pg = m.Env.PyObject_GetAttr(m, jF, vE)
	a = m.M
	bY = Pg
	goto kX
kY:
	Ph = m.G1
	eW = m.Env.PyObject_Repr(m, bY)
	a = m.M
	if eW == 0 {
		goto br
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[181])))
	Pj = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	Pk = m.G20
	if Pj == Pk {
		bA = eW
		goto kZ
	}
	vG = Fn2125(m, eW, Pi)
	a = m.M
	if vG == 0 {
		goto br
	}
	bA = vG
kZ:
	vH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vH {
		goto dK
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vI
	if vI != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dK:
	vJ = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Pm
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bA
	Pn = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	vK = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	dk = Fn2126(m, b+320, 3, Pn+151, vK<<25>>31+int32(uint32(vK)>>2)&7)
	a = m.M
	if dk == 0 {
		n = l0
		o = l1
		p = b
		q = bA
		r = 788
		s = 0
		t = aO
		u = e
		goto c
	}
	vL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vL {
		goto dL
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vM
	if vM != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dL:
	Po = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Pp = m.G21
	if Po == Pp {
		goto k0
	}
	bZ = aO
	eX = -2147483647
	eY = b + 380
aG:
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = Pq
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dk
	vR = 0
	dm = Fn1802(m, bZ, eY, eX, vR)
	a = m.M
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < vS {
		goto dM
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = vT
	if vT != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dM:
	vU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < vU {
		goto dN
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vV
	if vV != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dN:
	if dm == 0 {
		bx = dj
		goto p
	}
	cn = 0
	Fn1840(m, dm, cn, cn, cn)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vW {
		f = dj
		g = cn
		h = e
		goto a
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vX
	if vX != 0 {
		f = dj
		g = cn
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	f = dj
	g = cn
	h = e
	goto a
k0:
	jG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jG
	dl = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < vN {
		goto k1
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = vN + 1
k1:
	vO = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < vO {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = vO + 1
k2:
	jH = 2
	jI = b + 376
	vP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < vP {
		bZ = dl
		eX = jH
		eY = jI
		goto aG
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = vQ
	if vQ != 0 {
		bZ = dl
		eX = jH
		eY = jI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	bZ = dl
	eX = jH
	eY = jI
	goto aG
kT:
	Pv = m.Env.PyObject_GetAttr(m, jJ, vY)
	a = m.M
	co = Pv
	goto kU
kV:
	v0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < v0 {
		goto dO
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = v1
	if v1 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dO:
	Pw = m.G5
	if co == Pw {
		a1 = bU
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v2 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+52))
	v4 = *(*int32)(unsafe.Add(a, uint32(v2)+56))
	if v4 == 0 {
		goto dP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+4))
	if v5 == 0 {
		goto dP
	}
	Px = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, eZ, jK)
	a = m.M
	a8 = Px
dQ:
	if a8 != 0 {
		goto k3
	}
	f = 793
	g = eV
	h = e
	goto a
dP:
	if v3 == 0 {
		goto k4
	}
	Py = *(*int32)(unsafe.Add(a, uint32(v3)+12))
	if Py != 0 {
		Pz = Fn2119(m, eZ, jK)
		a = m.M
		a8 = Pz
		goto dQ
	}
k4:
	PA = Fn2120(m, eZ, jK)
	a = m.M
	a8 = PA
	goto dQ
k3:
	PB = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[139])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	PC = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if v7 == 0 {
		goto k5
	}
	PD = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, jL, v6)
	a = m.M
	b0 = PD
k6:
	v8 = 793
	if b0 == 0 {
		am = v8
		an = a8
		ao = e
		goto j
	}
	PF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	PG = m.Env.PyDict_SetItem(m, PF, b0, a8)
	a = m.M
	if 0 <= PG {
		goto k7
	}
	aC = v8
	aD = 0
	aE = a8
	aF = b0
	aG = e
	goto m
k5:
	PE = m.Env.PyObject_GetAttr(m, jL, v6)
	a = m.M
	b0 = PE
	goto k6
k7:
	v9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dR:
	wb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < wb {
		a1 = bU
		goto al
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = wc
	if wc == 0 {
		Fg = a8
		Fh = bU
		goto b0
	}
	a1 = bU
	goto al
iw:
	wf = m.Env.PyErr_Occurred(m)
	a = m.M
	if wf == 0 {
		goto k8
	}
	PJ = m.G15
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = m.Env.PyErr_GivenExceptionMatches(m, wf, PK)
	a = m.M
	if PL == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
k8:
	wg = Fn1813(m, jM)
	a = m.M
	if wg == 0 {
		goto bs
	}
	ay = wg
	goto cn
ix:
	wj = m.Env.PyErr_Occurred(m)
	a = m.M
	if wj == 0 {
		goto dS
	}
	PO = m.G15
	PP = *(*int32)(unsafe.Add(a, uint32(PO)))
	PQ = m.Env.PyErr_GivenExceptionMatches(m, wj, PP)
	a = m.M
	if PQ != 0 {
		goto k9
	}
	wk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = wk
	gJ = wk
	goto H
dS:
	wl = Fn1813(m, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = wl
	if wl == 0 {
		gJ = bW
		goto H
	}
	goto iz
k9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dS
iA:
	wo = m.Env.PyErr_Occurred(m)
	a = m.M
	if wo == 0 {
		goto la
	}
	PT = m.G15
	PU = *(*int32)(unsafe.Add(a, uint32(PT)))
	PV = m.Env.PyErr_GivenExceptionMatches(m, wo, PU)
	a = m.M
	if PV == 0 {
		gJ = bW
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
la:
	wp = Fn1813(m, jO)
	a = m.M
	if wp == 0 {
		gJ = bW
		goto H
	}
	e1 = wp
	goto co
iB:
	PW = m.G50
	wq = *(*int32)(unsafe.Add(a, uint32(PW)))
	if 1073741823 < wq {
		goto lb
	}
	PX = m.G50
	*(*int32)(unsafe.Add(a, uint32(PX))) = wq + 1
lb:
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = e1
	PY = m.G50
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = PY
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	wr = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+52))
	wt = *(*int32)(unsafe.Add(a, uint32(wr)+56))
	if wt == 0 {
		goto dT
	}
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	if wu == 0 {
		goto dT
	}
	PZ = m.T0[wu].(func(*base.Module, int32, int32) int32)(m, e2, aV)
	a = m.M
	bB = PZ
dU:
	if bB != 0 {
		goto lc
	}
	wv = 0
	ba = wv
	bb = wv
	bc = 795
	bd = ay
	be = aV
	goto w
dT:
	if ws == 0 {
		goto ld
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(ws)+12))
	if P0 != 0 {
		P1 = Fn2119(m, e2, aV)
		a = m.M
		bB = P1
		goto dU
	}
ld:
	P2 = Fn2120(m, e2, aV)
	a = m.M
	bB = P2
	goto dU
lc:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ww = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < ww {
		goto dV
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = wx
	if wx != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < wy {
		goto dW
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = wz
	if wz != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dW:
	P3 = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[180])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	P4 = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	wB = *(*int32)(unsafe.Add(a, uint32(P4)+72))
	if wB == 0 {
		goto le
	}
	P5 = m.T0[wB].(func(*base.Module, int32, int32) int32)(m, jQ, wA)
	a = m.M
	cp = P5
lf:
	wC = 795
	if cp != 0 {
		goto lg
	}
	n = l0
	o = l1
	p = b
	q = bB
	r = wC
	s = ay
	t = 0
	u = e
	goto c
le:
	P6 = m.Env.PyObject_GetAttr(m, jQ, wA)
	a = m.M
	cp = P6
	goto lf
lg:
	P7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	P8 = m.G21
	if P7 == P8 {
		goto lh
	}
	e3 = -2147483646
	bC = 0
	b1 = ay
	e4 = ak
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	wH = 0
	bD = Fn1802(m, b1, e4, e3, wH)
	a = m.M
	if bC == wH {
		goto aI
	}
	wI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wI {
		goto aI
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wJ
	if wJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aI:
	wK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < wK {
		goto dX
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = wL
	if wL != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dX:
	wM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < wM {
		goto dY
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = wN
	if wN != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dY:
	wO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < wO {
		goto dZ
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = wP
	if wP != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dZ:
	if bD == 0 {
		bx = wC
		goto p
	}
	P9 = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[180])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qa = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(Qa)+76))
	if wR == 0 {
		goto li
	}
	Qb = m.T0[wR].(func(*base.Module, int32, int32, int32) int32)(m, jT, wQ, bD)
	a = m.M
	wS = Qb
lj:
	wT = 0
	if wT <= wS {
		goto lk
	}
	aC = 795
	aD = wT
	aE = bD
	aF = 0
	aG = e
	goto m
lh:
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	wD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < wD {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = wD + 1
ll:
	wE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wE {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = wE + 1
lm:
	jR = 3
	jS = b + 320
	wF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wF {
		e3 = jR
		bC = dq
		b1 = dp
		e4 = jS
		goto aH
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wG
	if wG != 0 {
		e3 = jR
		bC = dq
		b1 = dp
		e4 = jS
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e3 = jR
	bC = dq
	b1 = dp
	e4 = jS
	goto aH
li:
	Qc = m.Env.PyObject_SetAttr(m, jT, wQ, bD)
	a = m.M
	wS = Qc
	goto lj
lk:
	wU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wU {
		goto d0
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wV
	if wV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
d0:
	Qd = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[180])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qe = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(Qe)+72))
	if wX == 0 {
		goto ln
	}
	Qf = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, jU, wW)
	a = m.M
	jV = Qf
lo:
	dr = 0
	if jV != 0 {
		goto lp
	}
	f = 796
	g = dr
	h = e
	goto a
ln:
	Qg = m.Env.PyObject_GetAttr(m, jU, wW)
	a = m.M
	jV = Qg
	goto lo
lp:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jV
	if e5 == 0 {
		goto aJ
	}
	wY = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < wY {
		goto aJ
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = wZ
	if wZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aJ:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	w0 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < w0 {
		w1 = jW
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(jW))) = w0 + 1
	Qh = *(*int32)(unsafe.Add(a, uint32(c)+128))
	w1 = Qh
lq:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = w1
	if e6 == 0 {
		goto aK
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < w2 {
		goto aK
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = w3
	if w3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Qi = m.G12
	if ds == Qi {
		goto d1
	}
	Qj = m.G11
	if ds == Qj {
		goto d1
	}
	Qk = m.G5
	if ds != Qk {
		goto lr
	}
d1:
	Ql = m.G12
	w6 = base.B2i32(ds == Ql)
ls:
	if w6 == 0 {
		dA = bD
		goto C
	}
	Qm = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[184])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Qn = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(Qn)+72))
	if w8 == 0 {
		goto lt
	}
	Qo = m.T0[w8].(func(*base.Module, int32, int32) int32)(m, jX, w7)
	a = m.M
	af = Qo
lu:
	if af != 0 {
		goto lv
	}
	f = 800
	g = dr
	h = e
	goto a
lt:
	Qp = m.Env.PyObject_GetAttr(m, jX, w7)
	a = m.M
	af = Qp
	goto lu
lw:
	v = w4
	w = 799
	goto d
lr:
	w4 = 0
	w5 = m.Env.PyObject_IsTrue(m, ds)
	a = m.M
	if w5 < w4 {
		goto lw
	}
	w6 = w5
	goto ls
lv:
	Qq = m.G12
	if af == Qq {
		goto d2
	}
	Qr = m.G11
	if af == Qr {
		goto d2
	}
	Qs = m.G5
	if af != Qs {
		goto lx
	}
d2:
	Qt = m.G12
	xb = base.B2i32(af == Qt)
ly:
	xc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < xc {
		goto d3
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = xd
	if xd != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d3:
	if xb == 0 {
		dA = af
		goto C
	}
	Qu = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[180])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Qv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(Qv)+72))
	if xf == 0 {
		goto lz
	}
	Qw = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, jY, xe)
	a = m.M
	jZ = Qw
lA:
	if jZ != 0 {
		goto lB
	}
	f = 802
	g = dr
	h = e
	goto a
lz:
	Qx = m.Env.PyObject_GetAttr(m, jY, xe)
	a = m.M
	jZ = Qx
	goto lA
lC:
	bt = 800
	bu = w9
	bv = af
	bw = e
	goto q
lx:
	w9 = 0
	xa = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if xa < w9 {
		goto lC
	}
	xb = xa
	goto ly
lB:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = jZ
	if e7 == 0 {
		goto aL
	}
	xg = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < xg {
		goto aL
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = xh
	if xh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aL:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		f = 804
		g = dr
		h = e
		goto a
	}
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	QA = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[184])))
	QB = m.Env.PyObject_GetOptionalAttr(m, Qz, QA, b+320)
	a = m.M
	if QB != 0 {
		goto lD
	}
	xi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xi {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = xi + 1
lE:
	aW = bE
lF:
	xk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < xk {
		goto d4
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = xl
	if xl != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
d4:
	xm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xm {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = xm + 1
lG:
	xn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xn
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xn
	QC = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aW
	dt = 0
	xo = m.Env.PyObject_VectorcallMethod(m, QD, b+320, int32(-2147483645), dt)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xp {
		goto aM
	}
	j0 = xp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = j0
	if j0 != 0 {
		xr = j0
		goto lH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	xq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xq {
		goto aM
	}
	xr = xq
lH:
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xs
	if xs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	if xo == 0 {
		v = dt
		w = 805
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = xo
	xt = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < xt {
		goto d5
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = xu
	if xu != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
d5:
	QE = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[185])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	QF = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(QF)+72))
	if xw == 0 {
		goto lI
	}
	QG = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, j3, xv)
	a = m.M
	j4 = QG
lJ:
	if j4 != 0 {
		goto lK
	}
	v = dt
	w = 806
	goto d
lL:
	j1 = 0
	ba = j1
	bb = j1
	bc = 803
	bd = j1
	be = bE
	goto w
lD:
	xj = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if xj == 0 {
		goto lL
	}
	aW = xj
	goto lF
lI:
	QH = m.Env.PyObject_GetAttr(m, j3, xv)
	a = m.M
	j4 = QH
	goto lJ
lK:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j4
	if e8 == 0 {
		goto aN
	}
	xx = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < xx {
		goto aN
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = xy
	if xy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
aN:
	xz = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[156])))
	j5 = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[186])))
	QJ = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, QI, j5, QJ)
	a = m.M
	if du == 0 {
		goto lM
	}
	xA = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < xA {
		az = du
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = xA + 1
	az = du
d6:
	QN = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[139])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	QO = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(QO)+72))
	if xE == 0 {
		goto lN
	}
	QP = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, j6, xD)
	a = m.M
	aX = QP
lO:
	if aX != 0 {
		goto lP
	}
	n = l0
	o = l1
	p = b
	q = dt
	r = 810
	s = az
	t = 0
	u = e
	goto c
lM:
	xB = m.Env.PyErr_Occurred(m)
	a = m.M
	if xB == 0 {
		goto lQ
	}
	QK = m.G15
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	QM = m.Env.PyErr_GivenExceptionMatches(m, xB, QL)
	a = m.M
	if QM == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lQ:
	xC = Fn1813(m, j5)
	a = m.M
	if xC == 0 {
		goto bt
	}
	az = xC
	goto d6
lN:
	QQ = m.Env.PyObject_GetAttr(m, j6, xD)
	a = m.M
	aX = QQ
	goto lO
lP:
	xF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = xF
	xG = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[156])))
	j7 = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[187])))
	QS = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	dv = m.Env.X_PyDict_GetItem_KnownHash(m, QR, j7, QS)
	a = m.M
	if dv == xF {
		goto lR
	}
	xH = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < xH {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = xH + 1
lS:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dv
	e9 = dv
lT:
	QW = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	QX = m.G21
	if QW != QX {
		fa = -2147483648
		fb = ak
		goto aO
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	xK = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < xK {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = xK + 1
lU:
	xL = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < xL {
		goto lV
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = xL + 1
lV:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ka
	kc = 1
	kd = b + 320
	xM = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < xM {
		fa = kc
		fb = kd
		goto aO
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = xN
	if xN != 0 {
		fa = kc
		fb = kd
		goto aO
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	fa = kc
	fb = kd
aO:
	QY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = QY
	QZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = QZ
	Q0 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dw
	if dw == 0 {
		goto aP
	}
	xO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < xO {
		xP = dw
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = xO + 1
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	xP = Q1
lW:
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	bF = m.Env.PyObject_Vectorcall(m, Q2, fb, fa, xP)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fc == 0 {
		goto aQ
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < xQ {
		goto aQ
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = xR
	if xR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+384))
	xS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < xS {
		goto d7
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = xT
	if xT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(b)+388))
	xU = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < xU {
		goto d8
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = xV
	if xV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
d8:
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = xW
	if bF == xW {
		goto aP
	}
	Q3 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[140])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Q4 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	xY = *(*int32)(unsafe.Add(a, uint32(Q4)+72))
	if xY == 0 {
		goto lX
	}
	Q5 = m.T0[xY].(func(*base.Module, int32, int32) int32)(m, kg, xX)
	a = m.M
	kh = Q5
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kh
	x0 = 0
	if kh != 0 {
		goto lZ
	}
	ba = bF
	bb = x0
	bc = 812
	bd = az
	be = aX
	goto w
lX:
	Q6 = m.Env.PyObject_GetAttr(m, kg, xX)
	a = m.M
	kh = Q6
	goto lY
d9:
	ba = xZ
	bb = 0
	bc = 811
	bd = az
	be = aX
	goto w
aP:
	xZ = 0
	goto d9
lR:
	xI = m.Env.PyErr_Occurred(m)
	a = m.M
	if xI == 0 {
		goto ea
	}
	QT = m.G15
	QU = *(*int32)(unsafe.Add(a, uint32(QT)))
	QV = m.Env.PyErr_GivenExceptionMatches(m, xI, QU)
	a = m.M
	if QV != 0 {
		goto l0
	}
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = xJ
	xZ = xJ
	goto d9
ea:
	j8 = Fn1813(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j8
	if j8 == 0 {
		goto aP
	}
	e9 = j8
	goto lT
l0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ea
lZ:
	Q7 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[188])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Q8 = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(Q8)+72))
	if x2 == 0 {
		goto l1
	}
	Q9 = m.T0[x2].(func(*base.Module, int32, int32) int32)(m, ki, x1)
	a = m.M
	kj = Q9
l2:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kj
	if kj != 0 {
		goto l3
	}
	ba = bF
	bb = x0
	bc = 813
	bd = az
	be = aX
	goto w
l1:
	Ra = m.Env.PyObject_GetAttr(m, ki, x1)
	a = m.M
	kj = Ra
	goto l2
l3:
	Rb = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Rc = m.G21
	if Rb == Rc {
		goto l4
	}
	a9 = 0
	fd = cQ
	bG = az
	fe = -2147483648
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aX
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Rd
	Re = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Re
	Rf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Rg
	Rh = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dz
	if dz != 0 {
		goto l5
	}
	yp = bF
	yq = a9
	yr = bG
	ys = aX
l6:
	kq = yp
	kr = yq
	ks = 807
	kt = yr
	ku = ys
	goto im
l4:
	dx = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(az)+12))
	x3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < x3 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = x3 + 1
l7:
	x4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < x4 {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = x4 + 1
l8:
	kk = 1
	kl = b + 320
	x5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < x5 {
		a9 = dy
		fd = kl
		bG = dx
		fe = kk
		goto aR
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = x6
	if x6 != 0 {
		a9 = dy
		fd = kl
		bG = dx
		fe = kk
		goto aR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	a9 = dy
	fd = kl
	bG = dx
	fe = kk
	goto aR
l5:
	x7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < x7 {
		x8 = dz
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = x7 + 1
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+392))
	x8 = Ri
l9:
	x9 = m.Env.PyObject_Vectorcall(m, bG, fd, fe, x8)
	a = m.M
	if a9 == 0 {
		goto aS
	}
	ya = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ya {
		goto aS
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = yb
	if yb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aS:
	yc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < yc {
		goto eb
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = yd
	if yd != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
eb:
	ye = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ye {
		goto ec
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = yf
	if yf != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ec:
	km = *(*int32)(unsafe.Add(a, uint32(b)+388))
	yg = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < yg {
		goto ed
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = yh
	if yh != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yi = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < yi {
		goto ee
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = yj
	if yj != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(b)+392))
	yk = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < yk {
		goto ef
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = yl
	if yl != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
ef:
	ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ym
	yn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < yn {
		goto eg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yo
	if yo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eg:
	kp = 0
	if x9 != 0 {
		goto iu
	}
	yp = ym
	yq = kp
	yr = kp
	ys = kp
	goto l6
in:
	yz = m.Env.PyErr_Occurred(m)
	a = m.M
	if yz == 0 {
		goto eh
	}
	Rl = m.G15
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	Rn = m.Env.PyErr_GivenExceptionMatches(m, yz, Rm)
	a = m.M
	if Rn != 0 {
		goto ma
	}
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = yA
	f = 816
	g = yA
	h = e
	goto a
eh:
	kx = Fn1813(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kx
	if kx == 0 {
		Im = dr
		In = e
		goto bu
	}
	fj = kx
	goto ip
ma:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eh
mb:
	yQ = Fn2140(m, l0, dE, b+396)
	a = m.M
	yR = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < yR {
		goto ei
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = yS
	if yS != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ei:
	if yQ == 1 {
		goto mc
	}
	if yQ == 0 {
		goto md
	}
	f = 816
	g = 0
	h = e
	goto a
is:
	yF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < yF {
		yG = dD
		goto me
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = yF + 1
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yG = Rx
me:
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+392))
	dE = m.Env.PyObject_Vectorcall(m, Ry, fk, fl, yG)
	a = m.M
	if bf == 0 {
		goto aT
	}
	yH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yH {
		goto aT
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yI
	if yI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aT:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	yJ = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < yJ {
		goto ej
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = yK
	if yK != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
ej:
	yL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = yL
	kD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	yM = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < yM {
		goto ek
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = yN
	if yN != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if dE != 0 {
		goto mb
	}
	yO = yL
	goto it
md:
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = Rz
	H = 2
	A = dA
	ae = bU
	goto h
mc:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bU
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fm == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	yT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < yT {
		goto aU
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = yU
	if yU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aj = b
	goto i
h8:
	RE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	kE = RE
	goto h9
ia:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fn == 0 {
		goto aV
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < yZ {
		goto aV
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = y0
	if y0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
aV:
	y1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = y1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fo == y1 {
		goto aW
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < y2 {
		goto aW
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = y3
	if y3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
aW:
	y4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = y4
	fp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fp == y4 {
		goto aX
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < y5 {
		goto aX
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = y6
	if y6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aX:
	y7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = y7
	y8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fq = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = aU
	if fq == y7 {
		goto aY
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < y9 {
		goto aY
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = za
	if za != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
aY:
	if av == 0 {
		goto aZ
	}
	zb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < zb {
		goto aZ
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = zc
	if zc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	if au == 0 {
		goto B
	}
	zd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zd {
		goto B
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ze
	if ze != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto B
h6:
	RN = m.G1
	RO = m.Env.Py_EnterRecursiveCall(m, RN+12646)
	a = m.M
	if RO != 0 {
		bH = 0
		goto ak
	}
	zh = m.T0[zg].(func(*base.Module, int32, int32, int32) int32)(m, ad, zf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zh != 0 {
		bH = zh
		goto ak
	}
	RP = m.Env.PyErr_Occurred(m)
	a = m.M
	if RP != 0 {
		goto mf
	}
	RQ = m.G1
	RR = m.G14
	RS = *(*int32)(unsafe.Add(a, uint32(RR)))
	m.Env.PyErr_SetString(m, RS, RQ+45831)
	a = m.M
mf:
	bH = 0
	goto ak
h7:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fr == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	zo = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < zo {
		goto a0
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = zp
	if zp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	aj = b
	goto i
h4:
	RZ = m.G1
	R0 = m.Env.Py_EnterRecursiveCall(m, RZ+12646)
	a = m.M
	if R0 != 0 {
		bI = 0
		goto aj
	}
	zD = m.T0[zC].(func(*base.Module, int32, int32, int32) int32)(m, ad, cq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zD != 0 {
		bI = zD
		goto aj
	}
	R1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if R1 != 0 {
		goto mg
	}
	R2 = m.G1
	R3 = m.G14
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	m.Env.PyErr_SetString(m, R4, R2+45831)
	a = m.M
mg:
	bI = 0
	goto aj
h5:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = R6
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = R7
	zM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = zM
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = zM
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = R8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	aj = b
	goto i
hW:
	zQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < zQ {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = zQ + 1
mh:
	kK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	zR = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < zR {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = zR + 1
mi:
	Sb = m.Env.PyException_GetTraceback(m, b2)
	a = m.M
	fv = Sb
	fw = kK
	fx = b2
	goto hX
mj:
	i = Ao
	H = 15
	cg = kV
	au = fv
	av = fw
	aU = fx
	goto h
mk:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fw
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fB == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Ap = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Ap {
		goto a1
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Aq
	if Aq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	aj = b
	goto i
ml:
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ao
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto mj
hY:
	zU = m.Env.PyErr_Occurred(m)
	a = m.M
	if zU == 0 {
		goto el
	}
	Se = m.G15
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	Sg = m.Env.PyErr_GivenExceptionMatches(m, zU, Sf)
	a = m.M
	if Sg != 0 {
		goto mm
	}
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zV
	bK = zV
	goto r
el:
	zW = Fn1813(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = zW
	zX = 0
	if zW == zX {
		bK = zX
		goto r
	}
	goto h0
mm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto el
h1:
	Sk = m.Env.PyObject_GetAttr(m, kM, zY)
	a = m.M
	ag = Sk
	goto h2
h3:
	Sq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Sr = m.G9
	if Sq != Sr {
		goto mn
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(ag)))
	if Ss != 1 {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ag
D:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Su = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	Sv = m.G21
	if Su != Sv {
		bJ = 0
		fz = ak
		fA = -2147483647
		goto a2
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	z8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < z8 {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = z8 + 1
mp:
	z9 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < z9 {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = z9 + 1
mq:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kO
	kQ = 2
	kR = b + 320
	Aa = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Aa {
		bJ = dF
		fz = kR
		fA = kQ
		goto a2
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Ab
	if Ab != 0 {
		bJ = dF
		fz = kR
		fA = kQ
		goto a2
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
	bJ = dF
	fz = kR
	fA = kQ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	Sw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Sw
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Sz = Fn1802(m, Sx, fz, fA, Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Sz
	if bJ == 0 {
		goto a3
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ac {
		goto a3
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ad
	if Ad != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
a3:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ae = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < Ae {
		goto em
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = Af
	if Af != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
em:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ag
	kT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Ah = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < Ah {
		goto en
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = Ai
	if Ai != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
en:
	Aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if Ak == Aj {
		bK = Ag
		goto r
	}
	Al = Fn2140(m, l0, Ak, b+396)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Am = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Am {
		goto eo
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = An
	if An != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
eo:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kV
	if Al == 1 {
		goto mk
	}
	if Al == 0 {
		goto ml
	}
	bK = kV
	goto r
ep:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto D
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ag
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = z4
	St = m.G9
	z5 = Fn1802(m, St, b+324, -2147483647, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = z5
	if z5 != 0 {
		goto mr
	}
	bK = ag
	goto r
mo:
	z1 = m.Env.PyDict_Copy(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = z1
	if z1 == 0 {
		bK = ag
		goto r
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z2 {
		goto D
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z3
	if z3 == 0 {
		goto ep
	}
	goto D
mr:
	z6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < z6 {
		goto D
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = z7
	if z7 != 0 {
		goto D
	}
	goto ep
hR:
	SF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	kW = SF
	goto hS
hT:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fC == 0 {
		goto a4
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Aw {
		goto a4
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Ax
	if Ax != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
a4:
	Ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ay
	fD = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if fD == Ay {
		goto a5
	}
	Az = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Az {
		goto a5
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = AA
	if AA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
a5:
	AB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = AB
	fE = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fE == AB {
		goto a6
	}
	AC = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < AC {
		goto a6
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = AD
	if AD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
a6:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fF = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = aT
	if fF == AE {
		goto a7
	}
	AG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < AG {
		goto a7
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = AH
	if AH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
a7:
	if as == 0 {
		goto a8
	}
	AI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < AI {
		goto a8
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = AJ
	if AJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	if at == 0 {
		goto A
	}
	AK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < AK {
		goto A
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = AL
	if AL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto A
hP:
	SO = m.G1
	SP = m.Env.Py_EnterRecursiveCall(m, SO+12646)
	a = m.M
	if SP != 0 {
		bL = 0
		goto ae
	}
	AO = m.T0[AN].(func(*base.Module, int32, int32, int32) int32)(m, ac, AM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AO != 0 {
		bL = AO
		goto ae
	}
	SQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if SQ != 0 {
		goto ms
	}
	SR = m.G1
	SS = m.G14
	ST = *(*int32)(unsafe.Add(a, uint32(SS)))
	m.Env.PyErr_SetString(m, ST, SR+45831)
	a = m.M
ms:
	bL = 0
	goto ae
hQ:
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fG == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	AV = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < AV {
		goto a9
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = AW
	if AW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aj = b
	goto i
hN:
	S3 = m.G1
	S4 = m.Env.Py_EnterRecursiveCall(m, S3+12646)
	a = m.M
	if S4 != 0 {
		bM = 0
		goto ad
	}
	AZ = m.T0[AY].(func(*base.Module, int32, int32, int32) int32)(m, ac, cr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AZ != 0 {
		bM = AZ
		goto ad
	}
	S5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if S5 != 0 {
		goto mt
	}
	S6 = m.G1
	S7 = m.G14
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)))
	m.Env.PyErr_SetString(m, S8, S6+45831)
	a = m.M
mt:
	bM = 0
	goto ad
hO:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Tb
	A8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A8
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = A8
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Tc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aj = b
	goto i
hI:
	Bc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Bc {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = Bc + 1
mu:
	k2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < Bd {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = Bd + 1
mv:
	Tf = m.Env.PyException_GetTraceback(m, b4)
	a = m.M
	fH = k2
	fI = Tf
	fJ = b4
	goto hJ
hK:
	Tj = m.Env.PyObject_GetAttr(m, k3, Be)
	a = m.M
	bg = Tj
	goto hL
mw:
	i = Bx
	H = 8
	as = fH
	at = fI
	aT = fJ
	goto h
mx:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fI
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fK == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	By = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < By {
		goto ba
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Bz
	if Bz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aj = b
	goto i
my:
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bx
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto mw
hM:
	To = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Tp = m.G9
	if To != Tp {
		goto mz
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if Tq != 1 {
		goto mA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bg
x:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bm
	Ts = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[190])))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+388))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Tt = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(Tt)+64))
	if Bp == Bm {
		goto mB
	}
	Tu = m.G1
	Tv = m.Env.Py_EnterRecursiveCall(m, Tu+12646)
	a = m.M
	if Tv != 0 {
		goto bb
	}
	Bq = m.T0[Bp].(func(*base.Module, int32, int32, int32) int32)(m, k7, Bn, Bo)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Bq == 0 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Bq
mD:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Bs = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Bs {
		goto eq
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Bt
	if Bt != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	TA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bu = Fn2140(m, l0, TA, b+396)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bv = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < Bv {
		goto er
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = Bw
	if Bw != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if Bu == 1 {
		goto mx
	}
	if Bu == 0 {
		goto my
	}
	goto v
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bg
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = k5
	Tr = m.G9
	Bj = Fn1802(m, Tr, b+324, -2147483647, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Bj
	if Bj == k5 {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bk = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < Bk {
		goto x
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = Bl
	if Bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
	goto x
mA:
	Bg = m.Env.PyDict_Copy(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Bg
	if Bg == 0 {
		goto v
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bh = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < Bh {
		goto x
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = Bi
	if Bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
	goto x
mB:
	Br = m.Env.PyObject_Call(m, k7, Bn, Bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Br
	if Br == 0 {
		goto v
	}
	goto mD
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto v
mC:
	Tw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Tw != 0 {
		goto bb
	}
	Tx = m.G1
	Ty = m.G14
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)))
	m.Env.PyErr_SetString(m, Tz, Tx+45831)
	a = m.M
	goto bb
hD:
	TH = m.Env.PyObject_GetAttr(m, la, BB)
	a = m.M
	lb = TH
	goto hE
hF:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lb
	BD = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < BD {
		goto es
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = BE
	if BE != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
es:
	TI = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[191])))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TJ = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(TJ)+72))
	if BG == 0 {
		goto mE
	}
	TK = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, ld, BF)
	a = m.M
	aP = TK
mF:
	if aP != 0 {
		goto mG
	}
	f = 829
	g = dG
	h = e
	goto a
mE:
	TL = m.Env.PyObject_GetAttr(m, ld, BF)
	a = m.M
	aP = TL
	goto mF
mG:
	TM = m.G12
	if aP == TM {
		goto et
	}
	TN = m.G11
	if aP == TN {
		goto et
	}
	TO = m.G5
	if aP != TO {
		goto mH
	}
et:
	TP = m.G12
	BJ = base.B2i32(aP == TP)
mI:
	BK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < BK {
		goto eu
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = BL
	if BL != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
eu:
	if BJ == 0 {
		goto mJ
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = le
	BM = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < BM {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = BM + 1
mK:
	TQ = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[191])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+124))
	TR = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	BO = *(*int32)(unsafe.Add(a, uint32(TR)+72))
	if BO == 0 {
		goto mL
	}
	TS = m.T0[BO].(func(*base.Module, int32, int32) int32)(m, lf, BN)
	a = m.M
	fL = TS
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fL
	BP = 830
	if fL == 0 {
		f = BP
		g = dG
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fL
	TU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = TU
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[192])))
	BQ = 0
	cs = m.Env.PyObject_VectorcallMethod(m, TW, b+320, int32(-2147483646), BQ)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if fM == BQ {
		goto bc
	}
	BR = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < BR {
		goto bc
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = BS
	if BS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	BT = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < BT {
		goto ev
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = BU
	if BU != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
ev:
	lh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lh
	if cs == lh {
		v = lh
		w = BP
		goto d
	}
	BV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < BV {
		cy = cs
		goto u
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = BW
	if BW == 0 {
		Fg = cs
		Fh = ae
		goto b0
	}
	cy = cs
	goto u
mJ:
	TX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	TY = m.G5
	if TX != TY {
		goto ew
	}
	TZ = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[140])))
	li = *(*int32)(unsafe.Add(a, uint32(c)+128))
	T1 = *(*int32)(unsafe.Add(a, uint32(li)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(T1)+72))
	if BY == 0 {
		goto mN
	}
	T2 = m.T0[BY].(func(*base.Module, int32, int32) int32)(m, li, BX)
	a = m.M
	bN = T2
mO:
	if bN != 0 {
		goto mP
	}
	f = 832
	g = dG
	h = e
	goto a
mL:
	TT = m.Env.PyObject_GetAttr(m, lf, BN)
	a = m.M
	fL = TT
	goto mM
mQ:
	bt = 829
	bu = BH
	bv = aP
	bw = e
	goto q
mH:
	BH = 0
	BI = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if BI < BH {
		goto mQ
	}
	BJ = BI
	goto mI
ew:
	T6 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[193])))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	T7 = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	B4 = *(*int32)(unsafe.Add(a, uint32(T7)+72))
	if B4 == 0 {
		goto mR
	}
	T8 = m.T0[B4].(func(*base.Module, int32, int32) int32)(m, lj, B3)
	a = m.M
	aL = T8
mS:
	B5 = 835
	if aL == 0 {
		f = B5
		g = dG
		h = e
		goto a
	}
	Ua = m.G12
	if aL == Ua {
		goto ex
	}
	Ub = m.G11
	if aL == Ub {
		goto ex
	}
	Uc = m.G5
	if aL != Uc {
		goto mT
	}
ex:
	Ud = m.G12
	B8 = base.B2i32(aL == Ud)
mU:
	B9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < B9 {
		goto ey
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ca
	if Ca != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ey:
	if B8 == 0 {
		goto ez
	}
	lk = 0
	Ue = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Uf = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Cb = m.Env.PySequence_Contains(m, Ue, Uf)
	a = m.M
	if Cb < lk {
		f = B5
		g = lk
		h = e
		goto a
	}
	if Cb != 1 {
		goto ez
	}
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Cc = Fn2121(m, Ug, Uh)
	a = m.M
	if Cc != 0 {
		goto mV
	}
	f = 836
	g = lk
	h = e
	goto a
mN:
	T3 = m.Env.PyObject_GetAttr(m, li, BX)
	a = m.M
	bN = T3
	goto mO
mP:
	BZ = 0
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[174])))
	B0 = Fn2128(m, bN, T5)
	a = m.M
	if !(BZ <= B0) {
		aC = 832
		aD = BZ
		aE = bN
		aF = 0
		aG = e
		goto m
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < B1 {
		goto eA
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = B2
	if B2 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
eA:
	if B0 != 0 {
		cy = bN
		goto u
	}
	goto ew
mR:
	T9 = m.Env.PyObject_GetAttr(m, lj, B3)
	a = m.M
	aL = T9
	goto mS
mV:
	WQ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Cc
	Fn1763(m, WQ)
	a = m.M
	aB = aL
	goto o
ez:
	Cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Cd
	Ce = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[156])))
	ll = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[194])))
	Uj = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	fN = m.Env.X_PyDict_GetItem_KnownHash(m, Ui, ll, Uj)
	a = m.M
	if fN == Cd {
		goto mW
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Cf {
		goto mX
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = Cf + 1
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fN
mY:
	Un = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[180])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Uo = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(Uo)+72))
	if Ck == 0 {
		goto mZ
	}
	Up = m.T0[Ck].(func(*base.Module, int32, int32) int32)(m, lm, Cj)
	a = m.M
	ct = Up
m0:
	fO = 837
	if ct == 0 {
		bx = fO
		goto p
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ur = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	Us = m.G21
	if Ur != Us {
		fP = ak
		fQ = -2147483647
		goto bd
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < Cl {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = Cl + 1
m1:
	Cm = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < Cm {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = Cm + 1
m2:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lp
	lr = 2
	ls = b + 320
	Cn = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Cn {
		fP = ls
		fQ = lr
		goto bd
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = Co
	if Co != 0 {
		fP = ls
		fQ = lr
		goto bd
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
	fP = ls
	fQ = lr
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	Ut = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Ut
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Cp = 0
	aY = Fn1802(m, Uu, fP, fQ, Cp)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if fR == Cp {
		goto be
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Cq {
		goto be
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Cr
	if Cr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	Cs = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Cs {
		goto eB
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Ct
	if Ct != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eB:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Cu = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Cu {
		goto eC
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Cv
	if Cv != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
eC:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fS
	if aY == fS {
		v = fS
		w = fO
		goto d
	}
	Uv = m.G12
	if aY == Uv {
		goto eD
	}
	Uw = m.G11
	if aY == Uw {
		goto eD
	}
	Ux = m.G5
	if aY != Ux {
		goto m3
	}
eD:
	Uy = m.G12
	Cy = base.B2i32(aY == Uy)
m4:
	Cz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Cz {
		goto eE
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = CA
	if CA != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
eE:
	if Cy != 0 {
		goto eF
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fT
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[195])))
	bh = Fn1801(m, UA)
	a = m.M
	if bh == fT {
		f = fO
		g = fT
		h = e
		goto a
	}
	UB = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[180])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+144))
	UC = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(UC)+72))
	if CC == 0 {
		goto m5
	}
	UD = m.T0[CC].(func(*base.Module, int32, int32) int32)(m, lu, CB)
	a = m.M
	lv = UD
m6:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lv
	if lv != 0 {
		goto m7
	}
	n = l0
	o = l1
	p = b
	q = 0
	r = 838
	s = bh
	t = fT
	u = e
	goto c
m8:
	bt = 835
	bu = B6
	bv = aL
	bw = e
	goto q
mT:
	B6 = 0
	B7 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if B7 < B6 {
		goto m8
	}
	B8 = B7
	goto mU
mZ:
	Uq = m.Env.PyObject_GetAttr(m, lm, Cj)
	a = m.M
	ct = Uq
	goto m0
m9:
	f = 837
	g = 0
	h = e
	goto a
mW:
	Cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cg == 0 {
		goto eG
	}
	Uk = m.G15
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)))
	Um = m.Env.PyErr_GivenExceptionMatches(m, Cg, Ul)
	a = m.M
	if Um != 0 {
		goto na
	}
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ch
	f = 837
	g = Ch
	h = e
	goto a
eG:
	Ci = Fn1813(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Ci
	if Ci == 0 {
		goto m9
	}
	goto mY
na:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eG
nb:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[196])))
	Do = Fn1801(m, Ve)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Do
	lQ = 849
	if Do == fY {
		v = fY
		w = lQ
		goto d
	}
	Vf = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[180])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Vg = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	Dq = *(*int32)(unsafe.Add(a, uint32(Vg)+72))
	if Dq == 0 {
		goto nc
	}
	Vh = m.T0[Dq].(func(*base.Module, int32, int32) int32)(m, lR, Dp)
	a = m.M
	lS = Vh
nd:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lS
	if lS == 0 {
		v = fY
		w = lQ
		goto d
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Vj = *(*int32)(unsafe.Add(a, uint32(lT)+4))
	Vk = m.G21
	if Vj != Vk {
		fZ = ak
		f0 = -2147483647
		goto bf
	}
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	Dr = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Dr {
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = Dr + 1
ne:
	Ds = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < Ds {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = Ds + 1
nf:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = lV
	lX = 2
	lY = b + 320
	Dt = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Dt {
		fZ = lY
		f0 = lX
		goto bf
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Du
	if Du != 0 {
		fZ = lY
		f0 = lX
		goto bf
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
	fZ = lY
	f0 = lX
bf:
	Vl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Vl
	Vm = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Vm
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Dv = 0
	aA = Fn1802(m, Vn, fZ, f0, Dv)
	a = m.M
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Fn1763(m, Vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Dv
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Dw = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Dw {
		goto eH
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Dx
	if Dx != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Dy {
		goto eI
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Dz
	if Dz != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
eI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bi
	if aA == bi {
		f = lQ
		g = bi
		h = e
		goto a
	}
	Vp = m.G12
	if aA == Vp {
		goto eJ
	}
	Vq = m.G11
	if aA == Vq {
		goto eJ
	}
	Vr = m.G5
	if aA != Vr {
		goto ng
	}
eJ:
	Vs = m.G12
	DC = base.B2i32(aA == Vs)
nh:
	DD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < DD {
		goto eK
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = DE
	if DE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
eK:
	Vt = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[188])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Vu = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(Vu)+72))
	if DC == 0 {
		goto ni
	}
	if f2 == 0 {
		goto nj
	}
	Vv = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, dL, f1)
	a = m.M
	cv = Vv
nk:
	if cv != 0 {
		goto nl
	}
	f = 850
	g = bi
	h = e
	goto a
eL:
	if bO != 0 {
		goto nm
	}
	v = fS
	w = 841
	goto d
nn:
	UT = m.Env.PyObject_GetAttr(m, lB, CT)
	a = m.M
	bO = UT
	goto eL
no:
	bt = 837
	bu = CM
	bv = aZ
	bw = e
	goto q
eF:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	CR = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < CR {
		CS = lA
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(lA))) = CR + 1
	UO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	CS = UO
np:
	UP = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = CS
	Fn1763(m, UP)
	a = m.M
	UQ = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[140])))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	UR = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	CU = *(*int32)(unsafe.Add(a, uint32(UR)+72))
	if CU == 0 {
		goto nn
	}
	US = m.T0[CU].(func(*base.Module, int32, int32) int32)(m, lB, CT)
	a = m.M
	bO = US
	goto eL
m5:
	UE = m.Env.PyObject_GetAttr(m, lu, CB)
	a = m.M
	lv = UE
	goto m6
nq:
	bt = 837
	bu = Cw
	bv = aY
	bw = e
	goto q
m3:
	Cw = 0
	Cx = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if Cx < Cw {
		goto nq
	}
	Cy = Cx
	goto m4
m7:
	UF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	UG = m.G21
	if UF == UG {
		goto nr
	}
	b5 = bh
	fU = -2147483647
	fV = ak
bg:
	UH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = UH
	UI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = UI
	CH = 0
	aZ = Fn1802(m, b5, fV, fU, CH)
	a = m.M
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, UJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = CH
	lz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	CI = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < CI {
		goto eM
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = CJ
	if CJ != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	CK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < CK {
		goto eN
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = CL
	if CL != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eN:
	if aZ == 0 {
		bx = fO
		goto p
	}
	UK = m.G12
	if aZ == UK {
		goto eO
	}
	UL = m.G11
	if aZ == UL {
		goto eO
	}
	UM = m.G5
	if aZ != UM {
		goto ns
	}
eO:
	UN = m.G12
	CO = base.B2i32(aZ == UN)
nt:
	CP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < CP {
		goto eP
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = CQ
	if CQ != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eP:
	if CO == 0 {
		goto nb
	}
	goto eF
nr:
	lw = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lw
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	CD = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < CD {
		goto nu
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = CD + 1
nu:
	CE = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < CE {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = CE + 1
nv:
	lx = 2
	ly = b + 320
	CF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < CF {
		b5 = dH
		fU = lx
		fV = ly
		goto bg
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = CG
	if CG != 0 {
		b5 = dH
		fU = lx
		fV = ly
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	b5 = dH
	fU = lx
	fV = ly
	goto bg
ns:
	CM = 0
	CN = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if CN < CM {
		goto no
	}
	CO = CN
	goto nt
nm:
	CV = 0
	UU = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[197])))
	CW = Fn2127(m, bO, UV)
	a = m.M
	if !(CV <= CW) {
		aC = 841
		aD = CV
		aE = bO
		aF = 0
		aG = e
		goto m
	}
	CX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < CX {
		goto eQ
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = CY
	if CY != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
eQ:
	if CW == 0 {
		goto bh
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	CZ = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < CZ {
		C0 = lC
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = CZ + 1
	UW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	C0 = UW
nw:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < C1 {
		goto bh
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = C2
	if C2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
bh:
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[198])))
	C3 = Fn1801(m, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = C3
	lE = 0
	lF = 843
	if C3 == lE {
		f = lF
		g = lE
		h = e
		goto a
	}
	UZ = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[154])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	U0 = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(U0)+72))
	if C5 == 0 {
		goto nx
	}
	U1 = m.T0[C5].(func(*base.Module, int32, int32) int32)(m, lG, C4)
	a = m.M
	lH = U1
ny:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lH
	if lH != 0 {
		goto nz
	}
	f = 847
	g = lE
	h = e
	goto a
nx:
	U2 = m.Env.PyObject_GetAttr(m, lG, C4)
	a = m.M
	lH = U2
	goto ny
nz:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U3 = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	U4 = m.G21
	if U3 != U4 {
		cu = 0
		fW = cQ
		fX = -2147483648
		goto bi
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	C6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < C6 {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = C6 + 1
nA:
	C7 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < C7 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = C7 + 1
nB:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lJ
	lL = 1
	lM = b + 320
	C8 = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < C8 {
		cu = dI
		fW = lM
		fX = lL
		goto bi
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = C9
	if C9 != 0 {
		cu = dI
		fW = lM
		fX = lL
		goto bi
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
	cu = dI
	fW = lM
	fX = lL
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cu
	U5 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = U5
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = U6
	U7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U7
	U8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U8
	U9 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dJ
	if dJ != 0 {
		goto nC
	}
	Dj = cu
nD:
	Dk = 0
	n = l0
	o = l1
	p = b
	q = Dk
	r = lF
	s = Dj
	t = Dk
	u = e
	goto c
nE:
	Dl = Fn2140(m, l0, dK, b+396)
	a = m.M
	Dm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Dm {
		goto eR
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Dn
	if Dn != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eR:
	if Dl == 1 {
		goto nF
	}
	if Dl != 0 {
		bx = lF
		goto p
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto hB
nC:
	Da = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Da {
		Db = dJ
		goto nG
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Da + 1
	Va = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Db = Va
nG:
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dK = m.Env.PyObject_Vectorcall(m, Vb, fW, fX, Db)
	a = m.M
	Fn1763(m, cu)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Dc = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Dc {
		goto eS
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Dd
	if Dd != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	De = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < De {
		goto eT
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = Df
	if Df != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Dg = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < Dg {
		goto eU
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = Dh
	if Dh != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
eU:
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Di
	if dK != 0 {
		goto nE
	}
	Dj = Di
	goto nD
nF:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aj = b
	goto i
nc:
	Vi = m.Env.PyObject_GetAttr(m, lR, Dp)
	a = m.M
	lS = Vi
	goto nd
ni:
	if f2 == 0 {
		goto nH
	}
	V6 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, dL, f1)
	a = m.M
	b6 = V6
nI:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b6
	if b6 != 0 {
		goto nJ
	}
	f = 856
	g = bi
	h = e
	goto a
nj:
	Vw = m.Env.PyObject_GetAttr(m, dL, f1)
	a = m.M
	cv = Vw
	goto nk
nK:
	bt = 849
	bu = DA
	bv = aA
	bw = e
	goto q
ng:
	DA = 0
	DB = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if DB < DA {
		goto nK
	}
	DC = DB
	goto nh
nl:
	DF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < DF {
		goto eV
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = DG
	if DG != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eV:
	Vx = m.G5
	if cv != Vx {
		goto nL
	}
	Vy = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[154])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Vz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(Vz)+72))
	if DI == 0 {
		goto nM
	}
	VA = m.T0[DI].(func(*base.Module, int32, int32) int32)(m, l4, DH)
	a = m.M
	bj = VA
nN:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bj
	f3 = 851
	if bj == 0 {
		f = f3
		g = bi
		h = e
		goto a
	}
	VC = m.G5
	if bj != VC {
		goto nO
	}
	VD = m.G1
	VE = m.G10
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	m.Env.PyErr_SetString(m, VF, VD+55662)
	a = m.M
	f = f3
	g = bi
	h = e
	goto a
nL:
	VO = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[188])))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	VP = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	DZ = *(*int32)(unsafe.Add(a, uint32(VP)+72))
	if DZ == 0 {
		goto nP
	}
	VQ = m.T0[DZ].(func(*base.Module, int32, int32) int32)(m, l8, DY)
	a = m.M
	bk = VQ
nQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bk
	l9 = 853
	if bk == 0 {
		f = l9
		g = bi
		h = e
		goto a
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < D0 {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = D0 + 1
nR:
	D1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = D1
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bk
	VU = m.Env.PyObject_VectorcallMethod(m, VT, b+320, int32(-2147483647), D1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = VU
	D2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < D2 {
		goto eW
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = D3
	if D3 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
eW:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+392))
	D4 = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < D4 {
		goto eX
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = D5
	if D5 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
eX:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f7
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if D6 == f7 {
		v = f7
		w = l9
		goto d
	}
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[201])))
	cw = Fn2147(m, D6, VW)
	a = m.M
	if cw == 0 {
		v = f7
		w = l9
		goto d
	}
	VX = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(b)+388))
	VZ = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[202])))
	dM = Fn2147(m, VY, VZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dM
	if dM == 0 {
		cJ = e
		cK = cw
		goto I
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	V1 = m.G21
	if V0 != V1 {
		dO = 0
		f8 = ak
		f9 = -2147483648
		goto bj
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	D7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < D7 {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = D7 + 1
nS:
	D8 = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < D8 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(mb))) = D8 + 1
nT:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mb
	md = 1
	me = b + 320
	D9 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < D9 {
		dO = dN
		f8 = me
		f9 = md
		goto bj
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = Ea
	if Ea != 0 {
		dO = dN
		f8 = me
		f9 = md
		goto bj
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
	dO = dN
	f8 = me
	f9 = md
bj:
	Eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Eb
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dO
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V3 = Fn1802(m, V2, f8, f9, Eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = V3
	Fn1763(m, dO)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Ec = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Ec {
		goto eY
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Ed
	if Ed != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
eY:
	Ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if Ef == Ee {
		cJ = e
		cK = cw
		goto I
	}
	Eg = Fn2140(m, l0, Ef, b+396)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Eh = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Eh {
		goto eZ
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = Ei
	if Ei != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	if Eg == 1 {
		goto nU
	}
	if Eg != 0 {
		cJ = e
		cK = cw
		goto I
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	V4 = *(*int32)(unsafe.Add(a, uint32(mh)))
	goto hA
nM:
	VB = m.Env.PyObject_GetAttr(m, l4, DH)
	a = m.M
	bj = VB
	goto nN
nO:
	VG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	VH = m.G9
	if VG != VH {
		goto nV
	}
	VI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if VI == 1 {
		aQ = bj
		goto E
	}
	f4 = m.Env.PyDict_Copy(m, bj)
	a = m.M
	if f4 == 0 {
		f = f3
		g = bi
		h = e
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < DJ {
		aQ = f4
		goto E
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = DK
	if DK == 0 {
		DN = l5
		DO = f4
		goto e0
	}
	aQ = f4
E:
	DP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DP
	VK = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	VM = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[190])))
	DQ = Fn1844(m, VL, VM, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DQ
	if DQ != 0 {
		goto nW
	}
	aC = 851
	aD = DP
	aE = aQ
	aF = 0
	aG = e
	goto m
e0:
	m.Env.X_Py_Dealloc(m, DN)
	a = m.M
	aQ = DO
	goto E
nV:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bj
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f5
	VJ = m.G9
	f6 = Fn1802(m, VJ, b+324, -2147483647, f5)
	a = m.M
	if f6 == f5 {
		v = f5
		w = f3
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < DL {
		aQ = f6
		goto E
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = DM
	if DM != 0 {
		aQ = f6
		goto E
	}
	DN = l6
	DO = f6
	goto e0
nW:
	DR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < DR {
		goto e1
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = DS
	if DS != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
e1:
	VN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DT = Fn2140(m, l0, VN, b+396)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	DU = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < DU {
		goto e2
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = DV
	if DV != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
e2:
	DW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DW
	if DT == 1 {
		goto nX
	}
	if DT != 0 {
		Ik = DW
		Il = e
		goto bv
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	i = DX
	H = 4
	A = aQ
	goto h
nX:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aj = b
	goto i
nP:
	VR = m.Env.PyObject_GetAttr(m, l8, DY)
	a = m.M
	bk = VR
	goto nQ
nU:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cw
	V5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = V5
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aj = b
	goto i
nH:
	V7 = m.Env.PyObject_GetAttr(m, dL, f1)
	a = m.M
	b6 = V7
	goto nI
nJ:
	Ej = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Ej {
		goto e3
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Ek
	if Ek != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
e3:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dP
	V8 = m.G5
	if b6 != V8 {
		goto nY
	}
	El = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = El
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[157])))
	Em = Fn1801(m, Wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Em
	b7 = 857
	if Em == El {
		f = b7
		g = dP
		h = e
		goto a
	}
	Wb = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[154])))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Wc = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	Eo = *(*int32)(unsafe.Add(a, uint32(Wc)+72))
	if Eo == 0 {
		goto nZ
	}
	Wd = m.T0[Eo].(func(*base.Module, int32, int32) int32)(m, mi, En)
	a = m.M
	ah = Wd
n0:
	if ah == 0 {
		f = b7
		g = dP
		h = e
		goto a
	}
	Wf = m.G5
	if ah != Wf {
		goto n1
	}
	Wg = m.G1
	Wh = m.G10
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)))
	m.Env.PyErr_SetString(m, Wi, Wg+55662)
	a = m.M
	Wj = m.G5
	n = l0
	o = l1
	p = b
	q = 0
	r = b7
	s = Wj
	t = dP
	u = e
	goto c
nY:
	Wv = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[188])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Ww = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(Ww)+72))
	if EJ == 0 {
		goto n2
	}
	Wx = m.T0[EJ].(func(*base.Module, int32, int32) int32)(m, mt, EI)
	a = m.M
	bm = Wx
n3:
	mu = 859
	if bm == 0 {
		bx = mu
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bm
	EK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EK {
		EL = bm
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = EK + 1
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	EL = Wz
n4:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = EL
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[200])))
	WC = m.Env.PyObject_VectorcallMethod(m, WB, b+320, int32(-2147483647), dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = WC
	WD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, WD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dQ
	EM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EM {
		goto e4
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = EN
	if EN != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
e4:
	EO = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if EO == 0 {
		v = dQ
		w = mu
		goto d
	}
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[201])))
	cx = Fn2147(m, EO, WF)
	a = m.M
	if cx == 0 {
		v = dQ
		w = mu
		goto d
	}
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = EP
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	WI = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[202])))
	dR = Fn2147(m, WH, WI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dR
	if dR == EP {
		cD = e
		cE = cx
		goto J
	}
	WJ = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	WK = m.G21
	if WJ != WK {
		ge = -2147483648
		gf = ak
		goto bk
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	EQ = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < EQ {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = EQ + 1
n5:
	ER = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < ER {
		goto n6
	}
	*(*int32)(unsafe.Add(a, uint32(mw))) = ER + 1
n6:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mw
	my = 1
	mz = b + 320
	ES = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < ES {
		ge = my
		gf = mz
		goto bk
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = ET
	if ET != 0 {
		ge = my
		gf = mz
		goto bk
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
	ge = my
	gf = mz
bk:
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mA
	WL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = WL
	WM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dS = Fn1802(m, WM, gf, ge, mA)
	a = m.M
	WN = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, WN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(b)+388))
	EU = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < EU {
		goto e5
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = EV
	if EV != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
e5:
	EW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = EW
	if dS == EW {
		cD = e
		cE = cx
		goto J
	}
	EX = Fn2140(m, l0, dS, b+396)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < EY {
		goto e6
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = EZ
	if EZ != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
e6:
	if EX == 1 {
		goto n7
	}
	if EX != 0 {
		cD = e
		cE = cx
		goto J
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	WO = *(*int32)(unsafe.Add(a, uint32(E0)))
	goto hy
nZ:
	We = m.Env.PyObject_GetAttr(m, mi, En)
	a = m.M
	ah = We
	goto n0
n1:
	Wk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Wl = m.G9
	if Wk != Wl {
		goto n8
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Wm != 1 {
		goto n9
	}
	bl = ah
F:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Wo = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	Wp = m.G21
	if Wo != Wp {
		gc = ak
		gd = -2147483647
		goto bl
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(mk)+8))
	Eu = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < Eu {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = Eu + 1
oa:
	Ev = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < Ev {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = Ev + 1
ob:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mm
	mo = 2
	mp = b + 320
	Ew = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < Ew {
		gc = mp
		gd = mo
		goto bl
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = Ex
	if Ex != 0 {
		gc = mp
		gd = mo
		goto bl
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
	gc = mp
	gd = mo
bl:
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Wq
	Wr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Wr
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Wt = Fn1802(m, Ws, gc, gd, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Wt
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn1763(m, Wu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ey {
		goto e7
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ez
	if Ez != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
e7:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+392))
	EA = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < EA {
		goto e8
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = EB
	if EB != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
e8:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mr
	EC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if EC == mr {
		v = mr
		w = b7
		goto d
	}
	ED = Fn2140(m, l0, EC, b+396)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+384))
	EE = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < EE {
		goto e9
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = EF
	if EF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
e9:
	EG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = EG
	if ED == 1 {
		goto oc
	}
	if ED != 0 {
		v = EG
		w = b7
		goto d
	}
	EH = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = EH
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	goto hz
fa:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bl = Et
	goto F
n8:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ah
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mj
	Wn = m.G9
	gb = Fn1802(m, Wn, b+324, -2147483647, mj)
	a = m.M
	if gb != 0 {
		goto od
	}
	n = l0
	o = l1
	p = b
	q = mj
	r = b7
	s = ah
	t = 0
	u = e
	goto c
n9:
	ga = m.Env.PyDict_Copy(m, ah)
	a = m.M
	if ga == 0 {
		n = l0
		o = l1
		p = b
		q = 0
		r = b7
		s = ah
		t = dP
		u = e
		goto c
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Ep {
		bl = ga
		goto F
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Eq
	if Eq == 0 {
		Et = ga
		goto fa
	}
	bl = ga
	goto F
od:
	Er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Er {
		bl = gb
		goto F
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Es
	if Es != 0 {
		bl = gb
		goto F
	}
	Et = gb
	goto fa
oc:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	aj = b
	goto i
n2:
	Wy = m.Env.PyObject_GetAttr(m, mt, EI)
	a = m.M
	bm = Wy
	goto n3
n7:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cx
	WP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = WP
	Fn1828(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	aj = b
	goto i
gI:
	WU = m.Env.PyObject_GetAttr(m, mC, E1)
	a = m.M
	b8 = WU
	goto gJ
gK:
	E3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < E3 {
		goto fb
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = E4
	if E4 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fb:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mD
	WV = m.G5
	if b8 == WV {
		goto fc
	}
	WW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if WW != 0 {
		goto oe
	}
	E5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E5 + 63734
	WX = m.G37
	WY = *(*int32)(unsafe.Add(a, uint32(WX)))
	WZ = m.Env.PyErr_Format(m, WY, E5+9457, b+16)
	a = m.M
	f = 862
	g = 0
	h = e
	goto a
fc:
	W7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W8 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Fc = m.Env.PySequence_Contains(m, W7, W8)
	a = m.M
	if 0 <= Fc {
		goto of
	}
	f = 863
	g = mD
	h = e
	goto a
oe:
	W0 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[139])))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	W1 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	E7 = *(*int32)(unsafe.Add(a, uint32(W1)+72))
	if E7 == 0 {
		goto og
	}
	W2 = m.T0[E7].(func(*base.Module, int32, int32) int32)(m, mE, E6)
	a = m.M
	gg = W2
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gg
	E8 = 862
	if gg == 0 {
		bx = E8
		goto p
	}
	E9 = 0
	W4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	W5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	W6 = m.Env.PyDict_SetItem(m, W4, gg, W5)
	a = m.M
	if W6 < E9 {
		v = E9
		w = E8
		goto d
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fa = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Fa {
		goto fd
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Fb
	if Fb != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	goto fc
og:
	W3 = m.Env.PyObject_GetAttr(m, mE, E6)
	a = m.M
	gg = W3
	goto oh
of:
	if Fc != 0 {
		cy = aB
		goto u
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if Fd == 0 {
		Fe = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = Fe + 63734
		W9 = m.G37
		Xa = *(*int32)(unsafe.Add(a, uint32(W9)))
		Xb = m.Env.PyErr_Format(m, Xa, Fe+9457, b)
		a = m.M
		f = 864
		g = mD
		h = e
		goto a
	}
	Ff = 0
	Xc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Xd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Xe = m.Env.PyObject_SetItem(m, Xc, Xd, Fd)
	a = m.M
	if Xe < Ff {
		goto hC
	}
	cy = aB
	goto u
fe:
	m.Env.X_Py_Dealloc(m, FM)
	a = m.M
	dW = FL
	dX = FN
	goto L
gp:
	FJ = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = FJ
	FK = b + 388
	if FJ != 0 {
		dW = FK
		dX = dU
		goto L
	}
	FL = FK
	FM = mM
	FN = dU
	goto fe
gm:
	Fw = m.Env.PyObject_GetIter(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Fw
	mN = 891
	if Fw == 0 {
		aS = mN
		goto n
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fx = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < Fx {
		goto ff
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = Fy
	if Fy != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
ff:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mP
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Xp = *(*int32)(unsafe.Add(a, uint32(Fz)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(Xp)+112))
	mR = m.T0[mQ].(func(*base.Module, int32) int32)(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mR
	if mR == mP {
		FA = mP
		goto oi
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dV = m.T0[mQ].(func(*base.Module, int32) int32)(m, Xq)
	a = m.M
	if dV != 0 {
		goto oj
	}
	FA = 1
oi:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	FB = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < FB {
		goto fg
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = FC
	if FC != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
fg:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mT
	Xr = Fn2077(m)
	a = m.M
	if Xr != 0 {
		C = mT
		D = mN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FA
	FD = m.G1
	if mR != 0 {
		goto ok
	}
	FE = 24961
ol:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FD + FE
	Xs = m.G24
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)))
	Xu = m.Env.PyErr_Format(m, Xt, FD+48057, b+112)
	a = m.M
	C = mT
	D = mN
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(mL))) = Fu + 1
	dU = mL
	goto bO
om:
	mJ = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mJ
	Fs = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < Fs {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(mJ))) = Fs + 1
on:
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	Ft = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741824 <= Ft {
		dU = mK
		goto bO
	}
	Fu = Ft
	mL = mK
	goto bN
bM:
	if dT < 3 {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Xi = m.G1
	Xj = m.G24
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)))
	Xl = m.Env.PyErr_Format(m, Xk, Xi+94881, b+80)
	a = m.M
	C = 0
	D = 891
	goto f
gl:
	Fo = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if Fo == 2 {
		goto om
	}
	dT = Fo
	goto bM
oo:
	mI = 0
	Fp = 891
	if dT < mI {
		C = mI
		D = Fp
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dT
	Fq = m.G1
	if dT == 1 {
		goto op
	}
	Fr = 24961
oq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Fq + Fr
	Xm = m.G24
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)))
	Xo = m.Env.PyErr_Format(m, Xn, Fq+48057, b+96)
	a = m.M
	C = mI
	D = Fp
	goto f
op:
	Fr = 95378
	goto oq
oj:
	FF = 0
	Xv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Xw = m.T0[mQ].(func(*base.Module, int32) int32)(m, Xv)
	a = m.M
	Xx = Fn2080(m, Xw, 2)
	a = m.M
	if FF <= Xx {
		goto or
	}
	am = 891
	an = dV
	ao = FF
	goto j
ok:
	FE = 95378
	goto ol
or:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	FG = *(*int32)(unsafe.Add(a, uint32(mU)))
	if !(FG <= 1073741823) {
		dW = b + 384
		dX = dV
		goto L
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = FH
	FI = b + 384
	if FH == 0 {
		FL = FI
		FM = mU
		FN = dV
		goto fe
	}
	dW = FI
	dX = dV
	goto L
gq:
	FP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < FP {
		goto fh
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = FQ
	if FQ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	FR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FR {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = FR + 1
os:
	XA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = XA
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cz
	FS = m.Env.PyObject_VectorcallMethod(m, XC, b+320, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = FS
	FT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < FT {
		dZ = FS
		goto ot
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = FU
	if FU != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ou:
	XD = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dZ = XD
ot:
	if dZ == 0 {
		C = 0
		D = 899
		goto f
	}
	FV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < FV {
		goto fi
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = FW
	if FW != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto by
f3:
	XH = m.Env.PyObject_GetAttr(m, mW, FX)
	a = m.M
	bn = XH
	goto f4
f5:
	gh = 0
	F0 = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if F0 < gh {
		E = l0
		F = l1
		B = b
		x = gh
		G = FZ
		y = gh
		z = gh
		goto e
	}
	XM = *(*int32)(unsafe.Add(a, uint32(b)+388))
	F1 = base.B2i32(F0 == 0)
	gi = XM
	goto f6
f8:
	XQ = m.Env.PyObject_GetAttr(m, mX, F4)
	a = m.M
	gj = XQ
	goto f9
ga:
	XX = m.Env.PyObject_GetAttr(m, mZ, F9)
	a = m.M
	bo = XX
	goto gb
gc:
	Gb = 0
	Gc = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	if Gc < Gb {
		C = Gb
		D = gl
		goto f
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gd = base.B2i32(Gc == 0)
	gm = X2
	goto gd
bG:
	m.Env.X_Py_Dealloc(m, GG)
	a = m.M
	goto K
bE:
	Yd = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[203])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Ye = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	Gq = *(*int32)(unsafe.Add(a, uint32(Ye)+72))
	if Gq == 0 {
		goto ov
	}
	Yf = m.T0[Gq].(func(*base.Module, int32, int32) int32)(m, m4, Gp)
	a = m.M
	bp = Yf
ow:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bp
	gq = 904
	if bp == 0 {
		ec = gq
		goto z
	}
	Yh = m.G12
	if bp == Yh {
		goto fj
	}
	Yi = m.G11
	if bp == Yi {
		goto fj
	}
	Yj = m.G5
	if bp != Yj {
		goto ox
	}
fj:
	Yk = m.G12
	Gt = base.B2i32(bp != Yk)
	gr = bp
oy:
	Gu = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Gu {
		goto fk
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Gv
	if Gv != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
fk:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m5
	if Gt != 0 {
		goto bH
	}
	Ym = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[204])))
	m6 = Fn1801(m, Yn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = m6
	if m6 == 0 {
		j = gq
		k = m5
		goto b
	}
	Gw = 0
	Yo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Gx = m.Env.PyObject_IsInstance(m, Yo, m6)
	a = m.M
	if Gx == -1 {
		E = l0
		F = l1
		B = b
		x = Gw
		G = gq
		y = m5
		z = Gw
		goto e
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gy = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < Gy {
		goto fl
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = Gz
	if Gz != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
fl:
	GA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = GA
	if Gx == GA {
		goto bH
	}
	Yp = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[203])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Yq = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(Yq)+72))
	if GC == 0 {
		goto oz
	}
	Yr = m.T0[GC].(func(*base.Module, int32, int32) int32)(m, m8, GB)
	a = m.M
	gs = Yr
oA:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gs
	GD = 905
	if gs == 0 {
		aS = GD
		goto n
	}
	gt = 0
	Yt = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Yu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Yv = m.Env.PyDict_SetItem(m, Yt, gs, Yu)
	a = m.M
	if Yv < gt {
		E = l0
		F = l1
		B = b
		x = gt
		G = GD
		y = gt
		z = gt
		goto e
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	GE = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < GE {
		goto K
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = GF
	if GF != 0 {
		goto K
	}
	GG = m9
	goto bG
ge:
	X9 = m.Env.PyObject_GetAttr(m, m2, Gk)
	a = m.M
	gn = X9
	goto gf
ov:
	Yg = m.Env.PyObject_GetAttr(m, m4, Gp)
	a = m.M
	bp = Yg
	goto ow
ox:
	Gr = 0
	Gs = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if Gs < Gr {
		C = Gr
		D = gq
		goto f
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Gt = base.B2i32(Gs == 0)
	gr = Yl
	goto oy
oz:
	Ys = m.Env.PyObject_GetAttr(m, m8, GB)
	a = m.M
	gs = Ys
	goto oA
gg:
	Yz = m.Env.PyObject_GetAttr(m, na, GH)
	a = m.M
	bq = Yz
	goto gh
gi:
	gu = 0
	GK = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if GK < gu {
		E = l0
		F = l1
		B = b
		x = gu
		G = GJ
		y = gu
		z = gu
		goto e
	}
	YE = *(*int32)(unsafe.Add(a, uint32(b)+388))
	GL = base.B2i32(GK == 0)
	gv = YE
	goto gj
bK:
	YU = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[205])))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	YV = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	G7 = *(*int32)(unsafe.Add(a, uint32(YV)+72))
	if G7 == 0 {
		goto oB
	}
	YW = m.T0[G7].(func(*base.Module, int32, int32) int32)(m, nj, G6)
	a = m.M
	br = YW
oC:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = br
	G8 = 910
	if br == 0 {
		aS = G8
		goto n
	}
	YY = m.G12
	if br == YY {
		goto fm
	}
	YZ = m.G11
	if br == YZ {
		goto fm
	}
	Y0 = m.G5
	if br != Y0 {
		goto oD
	}
fm:
	Y1 = m.G12
	Hb = base.B2i32(br != Y1)
	gB = br
oE:
	Hc = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Hc {
		goto fn
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = Hd
	if Hd != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if Hb != 0 {
		goto oF
	}
	Y3 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[205])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y4 = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	Hf = *(*int32)(unsafe.Add(a, uint32(Y4)+72))
	if Hf == 0 {
		goto oG
	}
	Y5 = m.T0[Hf].(func(*base.Module, int32, int32) int32)(m, nk, He)
	a = m.M
	gC = Y5
oH:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gC
	Hg = 911
	if gC == 0 {
		aS = Hg
		goto n
	}
	gD = 0
	Y7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Y8 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Y9 = m.Env.PyDict_SetItem(m, Y7, gC, Y8)
	a = m.M
	if Y9 < gD {
		E = l0
		F = l1
		B = b
		x = gD
		G = Hg
		y = gD
		z = gD
		goto e
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hh = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Hh {
		goto fo
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = Hi
	if Hi != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
oF:
	Za = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[206])))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Zb = *(*int32)(unsafe.Add(a, uint32(nm)+4))
	Hk = *(*int32)(unsafe.Add(a, uint32(Zb)+72))
	if Hk == 0 {
		goto oI
	}
	Zc = m.T0[Hk].(func(*base.Module, int32, int32) int32)(m, nm, Hj)
	a = m.M
	bs = Zc
oJ:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bs
	Hl = 912
	if bs == 0 {
		aS = Hl
		goto n
	}
	Ze = m.G12
	if bs == Ze {
		goto fp
	}
	Zf = m.G11
	if bs == Zf {
		goto fp
	}
	Zg = m.G5
	if bs != Zg {
		goto oK
	}
fp:
	Zh = m.G12
	Hn = base.B2i32(bs != Zh)
	gF = bs
oL:
	Ho = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Ho {
		goto fq
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Hp
	if Hp != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
fq:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = nn
	if Hn != 0 {
		goto bw
	}
	Hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = Hq
	Zj = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[207])))
	aR = Fn1801(m, Zk)
	a = m.M
	if aR == Hq {
		C = nn
		D = 913
		goto f
	}
	no = 914
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[187])))
	bP = Fn1801(m, Zm)
	a = m.M
	if bP != 0 {
		goto fZ
	}
	Hr = no
	Hs = aR
	goto bx
bL:
	YN = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[137])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	YO = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	GZ = *(*int32)(unsafe.Add(a, uint32(YO)+72))
	if GZ == 0 {
		goto oM
	}
	YP = m.T0[GZ].(func(*base.Module, int32, int32) int32)(m, nh, GY)
	a = m.M
	gy = YP
oN:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gy
	G2 = 909
	if gy == 0 {
		aS = G2
		goto n
	}
	gz = 0
	YR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	YS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	YT = m.Env.PyDict_SetItem(m, YR, gy, YS)
	a = m.M
	if YT < gz {
		E = l0
		F = l1
		B = b
		x = gz
		G = G2
		y = gz
		z = gz
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+388))
	G3 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < G3 {
		goto fr
	}
	G4 = G3 + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = G4
	if G4 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bK
gk:
	YJ = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	YK = m.G21
	if YJ == YK {
		goto oO
	}
	gw = -2147483648
	gx = b + 324
	d2 = 0
bm:
	GS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = GS
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d2
	YL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	YM = Fn1802(m, YL, gx, gw, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = YM
	Fn1763(m, d2)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+392))
	GT = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < GT {
		goto fs
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = GU
	if GU != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	GV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if GV != 0 {
		goto oP
	}
	cP = l0
	ed = l1
	cc = b
	ee = 908
	goto y
oO:
	nb = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	GO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < GO {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = GO + 1
oQ:
	GP = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < GP {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = GP + 1
oR:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = nb
	nd = 1
	ne = b + 320
	GQ = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < GQ {
		gw = nd
		gx = ne
		d2 = d1
		goto bm
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = GR
	if GR != 0 {
		gw = nd
		gx = ne
		d2 = d1
		goto bm
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	gw = nd
	gx = ne
	d2 = d1
	goto bm
oP:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < GW {
		goto ft
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = GX
	if GX != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bL
oM:
	YQ = m.Env.PyObject_GetAttr(m, nh, GY)
	a = m.M
	gy = YQ
	goto oN
oB:
	YX = m.Env.PyObject_GetAttr(m, nj, G6)
	a = m.M
	br = YX
	goto oC
oD:
	gA = 0
	Ha = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if Ha < gA {
		E = l0
		F = l1
		B = b
		x = gA
		G = G8
		y = gA
		z = gA
		goto e
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hb = base.B2i32(Ha == 0)
	gB = Y2
	goto oE
oG:
	Y6 = m.Env.PyObject_GetAttr(m, nk, He)
	a = m.M
	gC = Y6
	goto oH
oI:
	Zd = m.Env.PyObject_GetAttr(m, nm, Hj)
	a = m.M
	bs = Zd
	goto oJ
oK:
	gE = 0
	Hm = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if Hm < gE {
		E = l0
		F = l1
		B = b
		x = gE
		G = Hl
		y = gE
		z = gE
		goto e
	}
	Zi = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Hn = base.B2i32(Hm == 0)
	gF = Zi
	goto oL
f0:
	np = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	Ht = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ht {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(nq))) = Ht + 1
oS:
	Hu = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Hu {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = Hu + 1
oT:
	Hv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Hv {
		goto fu
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Hw
	if Hw != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
fu:
	Hx = 1
	gG = nq
	cA = np
	Hy = b + 320
	goto f1
f2:
	Hz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Hz {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Hz + 1
oU:
	Zr = m.Env.PyObject_Vectorcall(m, cA, Hy, Hx, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Zr
	Fn1763(m, gG)
	a = m.M
	HA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < HA {
		goto fv
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = HB
	if HB != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
fv:
	HC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < HC {
		goto fw
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = HD
	if HD != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
fw:
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if Zs == 0 {
		nr = 0
		aC = no
		aD = nr
		aE = aR
		aF = nr
		aG = nr
		goto m
	}
	Zt = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Zu = m.G21
	if Zt == Zu {
		goto oV
	}
	cB = aR
	HI = b + 324
	HJ = -2147483648
oW:
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Zv
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Zw
	Zx = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[208])))
	if ca == 0 {
		HR = cB
		goto oX
	}
	HK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < HK {
		goto oY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = HK + 1
oY:
	Zy = m.Env.PyObject_Vectorcall(m, cB, HI, HJ, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = Zy
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn1763(m, Zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(b)+384))
	HL = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < HL {
		goto fx
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = HM
	if HM != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	HN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < HN {
		goto fy
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = HO
	if HO != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fy:
	HP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < HP {
		goto fz
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = HQ
	if HQ != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
fz:
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if ZA != 0 {
		goto oZ
	}
	HR = 0
oX:
	HS = 0
	bt = 913
	bu = HS
	bv = HR
	bw = HS
	goto q
oV:
	ns = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	HE = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < HE {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(ns))) = HE + 1
o0:
	HF = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < HF {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = HF + 1
o1:
	HG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < HG {
		goto fA
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = HH
	if HH != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fA:
	cB = nt
	HI = b + 320
	HJ = 1
	goto oW
oZ:
	ZB = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[206])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ZC = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(ZC)+72))
	if HU == 0 {
		goto o2
	}
	ZD = m.T0[HU].(func(*base.Module, int32, int32) int32)(m, nv, HT)
	a = m.M
	cb = ZD
o3:
	if cb != 0 {
		goto o4
	}
	nw = 0
	E = l0
	F = l1
	B = b
	x = nw
	G = 913
	y = nw
	z = nw
	goto e
o2:
	ZE = m.Env.PyObject_GetAttr(m, nv, HT)
	a = m.M
	cb = ZE
	goto o3
o4:
	HV = 0
	ZF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ZG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ZH = m.Env.PyDict_SetItem(m, ZF, cb, ZG)
	a = m.M
	if !(HV <= ZH) {
		am = 913
		an = cb
		ao = HV
		goto j
	}
	HW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < HW {
		goto fB
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = HX
	if HX != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
fB:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+388))
	HY = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < HY {
		goto fC
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = HZ
	if HZ != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto bw
fY:
	ZK = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ZL = m.G21
	if ZK == ZL {
		goto o5
	}
	cC = bQ
	gH = 0
	H4 = b + 320 | 4
	H5 = -2147483648
o6:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gH
	ZM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ZM
	ZN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ZN
	ZO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ZP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ZP
	ZQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ZQ
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ZO
	ZR = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d3
	if d3 != 0 {
		goto o7
	}
	Ie = cC
	If = gH
o8:
	bt = 916
	bu = Ie
	bv = If
	bw = 0
	goto q
o5:
	ny = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	H0 = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < H0 {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = H0 + 1
o9:
	H1 = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < H1 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(ny))) = H1 + 1
pa:
	H2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < H2 {
		goto fD
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = H3
	if H3 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fD:
	cC = ny
	gH = nz
	H4 = b + 320
	H5 = 1
	goto o6
o7:
	H6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < H6 {
		H7 = d3
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = H6 + 1
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+384))
	H7 = ZS
pb:
	ZT = m.Env.PyObject_Vectorcall(m, cC, H4, H5, H7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ZT
	Fn1763(m, gH)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	H8 = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < H8 {
		goto fE
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = H9
	if H9 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
fE:
	Ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Ib {
		goto fF
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Ic
	if Ic != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fF:
	Id = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if Id != 0 {
		goto fX
	}
	Ie = Ia
	If = 0
	goto o8
fV:
	Iu = 95378
	goto fW
}
