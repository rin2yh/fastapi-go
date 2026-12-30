//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p16"
	"unsafe"
)

func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+98801, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r1, c, gh, gi, r2, bh, gj, r3, r4, b, gk, gl, gm, r5, gn, gp int32
	var r6, d4, r7, bH, gq, gr, r8, r9, sa, gs, G, gt, bI, sb, sc, ah int32
	var gu, gv, d5, sd, gw, se, gx, sf, sg, T, bi, gy, gz, sh, gA, si int32
	var gB, sj, sk, d6, gC, sl, sm, sn, so, d7, gD, bJ, gE, gF, sp, sq int32
	var d8, d9, gG, gH, gI, gJ, bK, gK, gL, bj, d, gM, gN, gO, gP, gQ int32
	var gR, gS, sr, ss, gT, st, ea, su, bL, gU, gV, sv, sw, sx, sy, sz int32
	var gW, U, sA, sB, eb, ec, gX, gY, gZ, g0, bk, bM, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, sC, ha, sD, hb, sE, x, hc, hd, sF, ed, sG int32
	var bN, he, hf, sH, sI, sJ, sK, sL, hg, aE, sM, ee, sN, hh, sO, sP int32
	var sQ, sR, bl, sS, bm, sT, sU, hi, hj, hk, hl, hm, hn, ho, ef, hp int32
	var bO, hq, hr, sV, sW, hs, o, ht, hu, sX, hv, eg, sY, sZ, s0, s1 int32
	var bP, eh, hw, hx, s2, hy, s3, s4, s5, s6, s7, hz, s8, hA, s9, bQ int32
	var hB, ta, hC, hD, tb, tc, hE, td, de, te, df, tf, hF, tg, th, hG int32
	var hH, ti, hI, tj, tk, hJ, hK, hL, hM, hN, tl, hO, tm, tn, hP, ei int32
	var to, tp, tq, hQ, tr, ts, V, tt, tu, hR, hS, hT, tv, ej, tw, bR int32
	var hU, hV, tx, ty, tz, hW, aF, hX, hY, hZ, h0, tA, h1, tB, h2, tC int32
	var tD, ai, tE, h3, tF, h4, tG, tH, h5, h6, h7, h8, tI, h9, tJ, ia int32
	var tK, tL, aj, tM, ib, tN, ic, tO, tP, id, ie, ig, ih, tQ, ii, tR int32
	var ij, tS, tT, ak, tU, ik, tV, il, tW, tX, im, in, io, ip, tY, iq int32
	var tZ, ir, t0, t1, al, t2, is, t3, it, t4, t5, iu, iv, iw, ix, iy int32
	var iz, iA, t6, ek, t7, bS, iB, iC, t8, t9, ua, iD, aG, iE, iF, iG int32
	var ub, iH, uc, iI, ud, ue, am, uf, iJ, ug, iK, uh, ui, iL, iM, iN int32
	var iO, uj, iP, uk, iQ, ul, um, H, un, uo, iR, iS, iT, up, el, dg int32
	var iU, W, uq, iV, ur, iW, us, ut, iX, iY, iZ, i0, uu, i1, uv, i2 int32
	var uw, ux, I, uy, uz, i3, i4, i5, uA, dh, em, i6, X, uB, i7, uC int32
	var i8, uD, uE, i9, ja, jb, jc, uF, jd, uG, je, uH, uI, uJ, uK, jf int32
	var jg, jh, ji, en, uL, jj, eo, uM, uN, jk, uO, uP, bT, di, jl, jm int32
	var jn, jo, dj, bU, uQ, uR, jp, jq, dk, K, ep, jr, uS, uT, js, jt int32
	var uU, uV, ju, jv, jw, eq, uW, uX, jx, uY, uZ, bV, dl, jy, jz, jA int32
	var jB, jC, er, aH, u0, jD, u1, jE, u2, u3, jF, jG, jH, jI, jJ, p int32
	var u4, jK, u5, u6, u7, u8, bW, es, jL, jM, u9, jN, va, vb, vc, vd int32
	var ve, jO, vf, jP, vg, bX, jQ, jR, vh, jS, bn, vi, vj, vk, vl, vm int32
	var vn, jT, vo, an, vp, vq, et, eu, jU, jV, jW, jX, ev, bY, jY, jZ int32
	var j0, j1, j2, vr, vs, j3, vt, j4, vu, t, j5, vv, vw, bZ, ao, j6 int32
	var vx, vy, ew, dm, j7, j8, j9, ka, vz, vA, ap, vB, kb, vC, kc, vD int32
	var vE, Y, kd, ke, vF, vG, ex, ey, kf, kg, kh, ki, b0, kj, ez, kk int32
	var n, kl, km, eA, kn, ko, vH, kp, vI, kq, vJ, vK, aq, vL, kr, vM int32
	var ks, vN, vO, kt, ku, kv, kw, vP, kx, vQ, ky, vR, vS, ar, vT, kz int32
	var vU, kA, vV, vW, kB, kC, kD, kE, vX, kF, vY, kG, vZ, v0, as, v1 int32
	var kH, v2, kI, v3, v4, kJ, kK, kL, kM, v5, kN, v6, kO, v7, v8, at int32
	var v9, kP, wa, kQ, wb, wc, kR, kS, kT, kU, kV, wd, eB, we, kW, wf int32
	var wg, wh, wi, bo, eC, eD, wj, wk, b1, kX, kY, dn, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, do, dp, lf, dq int32
	var lg, lh, li, lj, lk, wl, ll, wm, wn, lm, ln, lo, aI, wo, lp, wp int32
	var lq, wq, wr, lr, ls, lt, lu, ws, lv, wt, lw, wu, wv, ww, wx, lx int32
	var ly, lz, lA, f, lB, J, dr, lC, wy, wz, lD, lE, lF, ds, b2, wA int32
	var lG, bp, wB, dt, du, eE, dv, lH, dw, y, b3, au, u, wC, wD, lI int32
	var wE, eF, lJ, eG, lK, eH, lL, eI, lM, lN, wF, wG, wH, lO, lP, lQ int32
	var e, wI, lR, wJ, wK, wL, wM, b4, eJ, lS, lT, wN, lU, wO, wP, wQ int32
	var wR, wS, lV, wT, lW, wU, b5, lX, lY, wV, lZ, wW, wX, wY, l3, wZ int32
	var l4, w0, w1, w2, b6, eK, l5, l6, w3, l7, w4, w5, w6, w7, w8, l8 int32
	var w9, l9, xa, b7, ma, mb, xb, mc, dx, md, me, eL, b8, mf, mg, xc int32
	var mh, xd, xe, bq, xf, xg, aJ, mi, mj, xh, mk, xi, ml, xj, xk, mm int32
	var mn, mo, mp, mq, aK, xl, mr, xm, ms, xn, xo, mt, mu, mv, mw, xp int32
	var mx, xq, my, xr, xs, xt, xu, mz, mA, xv, xw, mB, mC, xx, xy, xz int32
	var xA, mD, mE, eM, xB, xC, mF, xD, xE, b9, eN, mG, mH, mI, L, eO int32
	var eP, mJ, mK, mL, P, xF, eQ, mM, xG, xH, mN, xI, ca, Z, xJ, mO int32
	var xK, xL, br, mP, mQ, xM, xN, aL, mR, mS, xO, mT, xP, mU, xQ, xR int32
	var mV, mW, mX, mY, mZ, aM, xS, m0, xT, m1, xU, xV, m2, m3, m4, m5 int32
	var xW, m6, xX, m7, xY, xZ, x0, x1, m8, m9, na, nb, nc, eR, nd, dy int32
	var dz, dA, eS, eT, eU, cb, ne, dB, dC, nf, ng, nh, ni, nj, nk, nl int32
	var nm, nn, no, np, cc, aa, eV, nq, nr, x2, x3, ns, nt, x4, x5, nu int32
	var nv, x6, x7, nw, x8, nx, x9, ya, ny, yb, eW, yc, yd, dD, ye, yf int32
	var cd, ce, nz, nA, nB, nC, bs, bt, nD, nE, nF, nG, nH, eX, eY, eZ int32
	var nI, dE, e0, e1, z, A, B, C, nJ, nK, nL, nM, nN, bu, nO, nP int32
	var yg, dF, e2, e3, nQ, ab, yh, nR, yi, nS, yj, yk, nT, nU, ac, ad int32
	var ae, nV, nW, yl, nX, ym, nY, yn, yo, yp, yq, nZ, n0, n1, n2, dG int32
	var e4, e5, n3, n4, n5, n6, n7, e6, dH, dI, dJ, dK, dL, cf, n8, n9 int32
	var yr, dM, ys, dN, yt, oa, yu, yv, ob, oc, yw, od, yx, yy, oe, of int32
	var og, oh, yz, yA, oi, v, oj, ok, yB, dO, ol, yC, om, yD, q, yE int32
	var yF, yG, yH, on, oo, e7, e8, e9, fa, fb, fc, fd, fe, op, yI, oq int32
	var yJ, g, yK, yL, yM, yN, yO, or, os, yP, ot, ou, ov, yQ, ow, yR int32
	var yS, ox, oy, yT, oz, oA, oB, yU, oC, yV, yW, oD, oE, yX, oF, ff int32
	var oG, oH, oI, yY, fg, oJ, yZ, y0, D, y1, y2, oK, oL, y3, oM, oN int32
	var y4, fh, dP, oO, E, y5, y6, oP, oQ, y7, oR, cg, y8, ch, fi, oS int32
	var oT, af, oU, y9, za, oV, Q, oW, fj, oX, oY, oZ, zb, o0, zc, zd int32
	var o1, ze, zf, zg, zh, o2, zi, zj, o3, zk, o4, zl, zm, o5, o6, zn int32
	var o7, o8, o9, pa, zo, pb, zp, R, zq, zr, zs, zt, zu, pc, pd, zv int32
	var pe, pf, pg, zw, dQ, zx, dR, zy, ph, zz, zA, pi, pj, zB, zC, pk int32
	var zD, zE, pl, pm, zF, zG, pn, zH, po, zI, zJ, zK, zL, pp, fk, zM int32
	var pq, pr, ps, aN, pt, zN, fl, pu, zO, zP, r, pv, pw, zQ, px, zR int32
	var s, zS, zT, zU, zV, py, pz, pA, pB, aO, pC, zW, fm, pD, zX, zY int32
	var w, zZ, z0, pE, pF, pG, z1, fn, dS, pH, N, pI, O, z2, z3, pJ int32
	var pK, pL, pM, z4, dT, fo, pN, F, z5, z6, pO, pP, pQ, z7, dU, fp int32
	var pR, ag, z8, pS, z9, pT, Aa, Ab, pU, pV, pW, pX, pY, pZ, p0, bv int32
	var aP, p1, p2, p3, Ac, p4, Ad, p5, Ae, Af, p6, p7, p8, p9, Ag, qa int32
	var Ah, qb, Ai, Aj, Ak, Al, qc, fq, qd, qe, qf, qg, qh, qi, qj, qk int32
	var ql, qm, qn, qo, dV, dW, bw, bx, by, bz, bA, av, bB, bC, bD, bE int32
	var qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	var ci, cj, ck, cl, cm, cn, co, cp, fr, cq, cr, cs, aQ, ct, cu, cv int32
	var cw, cx, cy, cz, qF, qG, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var qH, aR, fC, qI, fD, fE, bF, fF, fG, fH, cA, cB, cC, cD, fI, qJ int32
	var qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fJ, dX, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, qZ, q0, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, q1, q2, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, q3 int32
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, rf, S, a2, a3, h, i, j, k, l, dY, dZ, d0, d1 int32
	var d2, d3, rg, rh, ri, rj, rk, rl, rm, aw, ax, ay, az, aA, aB, aC int32
	var aD, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int32
	var rC, rD, rE, rF, rG, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var bG, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, rH, rI, rJ, rK int32
	var rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, bf, bg, dc, dd int32
	var rX, rY, rZ, r0 int32
	_ = zh
	r1 = m.G0
	c = r1 - 32
	m.G0 = c
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gh {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gh + 1
cz:
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gi + 1
cA:
	r2 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[0])))
	gj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gj + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	b = m.Env.PyObject_VectorcallMethod(m, r4, c+20, int32(-2147483646), int32(0))
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gk {
		goto ao
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gl
	if gl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	if b != 0 {
		goto cC
	}
	gm = m.G1
	Fn393(m, gm+76672, 575, gm+1936)
	a = m.M
	bf = l1
	bg = l2
	dc = c
	dd = 0
p:
	rX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rX {
		goto ap
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rY
	if rY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	rZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rZ {
		goto aq
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = r0
	if r0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aq:
	m.G0 = dc + 32
	return dd
cC:
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(r5)+84))
	if gn&268435456 == 0 {
		goto cD
	}
	gp = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[2])))
	d4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[3])))
	r7 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, r6, d4, r7)
	a = m.M
	if bH == 0 {
		goto cE
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gq {
		G = bH
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gq + 1
	G = bH
ar:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gt {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gt + 1
cF:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bI
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	ah = m.Env.PyObject_VectorcallMethod(m, sc, c+20, int32(-2147483647), bI)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gu {
		goto as
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gv
	if gv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
as:
	d5 = 580
	if ah == 0 {
		fF = G
		fG = bI
		fH = d5
		goto H
	}
	sd = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[5])))
	se = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if gx == 0 {
		goto cG
	}
	sf = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, ah, gw)
	a = m.M
	T = sf
cH:
	if T != 0 {
		goto cI
	}
	bi = 0
	cE = l2
	cF = G
	cG = bi
	cH = bI
	cI = ah
	cJ = d5
	cK = bi
	cL = bi
	cM = bi
	cN = bi
	cO = bi
q:
	fJ = cE
	dX = cF
	fK = cG
	fL = 0
	fM = cH
	fN = cI
	fO = cJ
	fP = cK
	fQ = cL
	fR = cM
	fS = cN
	fT = cO
cJ:
	qZ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < qZ {
		goto at
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = q0
	if q0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
at:
	if fN == 0 {
		aS = fJ
		aT = fK
		aU = fL
		aV = fM
		aW = fO
		aX = fP
		aY = fQ
		aZ = fR
		a0 = fS
		a1 = fT
		goto I
	}
	cP = fJ
	cQ = fK
	cR = fL
	cS = fM
	cT = fN
	cU = fO
	cV = fP
	cW = fQ
	cX = fR
	cY = fS
	cZ = fT
au:
	q1 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < q1 {
		aS = cP
		aT = cQ
		aU = cR
		aV = cS
		aW = cU
		aX = cV
		aY = cW
		aZ = cX
		a0 = cY
		a1 = cZ
		goto I
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = q2
	if q2 != 0 {
		aS = cP
		aT = cQ
		aU = cR
		aV = cS
		aW = cU
		aX = cV
		aY = cW
		aZ = cX
		a0 = cY
		a1 = cZ
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	aS = cP
	aT = cQ
	aU = cR
	aV = cS
	aW = cU
	aX = cV
	aY = cW
	aZ = cX
	a0 = cY
	a1 = cZ
I:
	if aU == 0 {
		fU = b
		fV = l1
		fW = aS
		fX = c
		fY = aT
		fZ = aV
		f0 = aW
		f1 = aX
		f2 = aY
		f3 = aZ
		f4 = a0
		f5 = a1
		goto av
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < q3 {
		fU = b
		fV = l1
		fW = aS
		fX = c
		fY = aT
		fZ = aV
		f0 = aW
		f1 = aX
		f2 = aY
		f3 = aZ
		f4 = a0
		f5 = a1
		goto av
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = q4
	if q4 != 0 {
		c0 = b
		c1 = l1
		c2 = aS
		c3 = c
		c4 = aT
		c5 = aV
		c6 = aW
		c7 = aZ
		c8 = a0
		c9 = a1
		da = aY
		db = aX
		goto r
	}
	q5 = aS
	q6 = aT
	q7 = aU
	q8 = aV
	q9 = aW
	ra = aX
	rb = aY
	rc = aZ
	rd = a0
	re = a1
cK:
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
	fU = b
	fV = l1
	fW = q5
	fX = c
	fY = q6
	fZ = q8
	f0 = q9
	f1 = ra
	f2 = rb
	f3 = rc
	f4 = rd
	f5 = re
av:
	c0 = fU
	c1 = fV
	c2 = fW
	c3 = fX
	c4 = fY
	c5 = fZ
	c6 = f0
	c7 = f3
	c8 = f4
	c9 = f5
	da = f2
	db = f1
r:
	rf = m.G1
	Fn393(m, rf+76672, c6, rf+1936)
	a = m.M
	f6 = c0
	f7 = c1
	f8 = c2
	f9 = c3
	ga = c4
	gb = c5
	gc = c7
	gd = c8
	ge = c9
	gf = da
	gg = db
aw:
	bG = f6
	a4 = f7
	a5 = f8
	a6 = f9
	a7 = ga
	a8 = 0
	a9 = gb
	ba = gc
	bb = gd
	bc = ge
	bd = gf
	be = gg
J:
	rH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rH {
		goto ax
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rI
	if rI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ax:
	if a7 == 0 {
		goto K
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < rJ {
		goto K
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = rK
	if rK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	if a9 == 0 {
		goto L
	}
	rL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < rL {
		goto L
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = rM
	if rM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
L:
	if be == 0 {
		goto M
	}
	rN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < rN {
		goto M
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rO
	if rO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
M:
	if bd == 0 {
		goto N
	}
	rP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rP {
		goto N
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = rQ
	if rQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
N:
	if ba == 0 {
		goto O
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rR {
		goto O
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rS
	if rS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
O:
	if bb == 0 {
		goto P
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < rT {
		goto P
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = rU
	if rU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	if bc == 0 {
		bf = a4
		bg = a5
		dc = a6
		dd = a8
		goto p
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < rV {
		bf = a4
		bg = a5
		dc = a6
		dd = a8
		goto p
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rW
	if rW != 0 {
		bf = a4
		bg = a5
		dc = a6
		dd = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bf = a4
	bg = a5
	dc = a6
	dd = a8
	goto p
ay:
	rG = m.G1
	Fn393(m, rG+76672, rz, rG+1936)
	a = m.M
	f6 = b
	f7 = rw
	f8 = rx
	f9 = c
	ga = ry
	gb = rA
	gc = rB
	gd = rC
	ge = rD
	gf = rE
	gg = rF
	goto aw
az:
	rw = rn
	rx = ro
	ry = rp
	rz = rq
	rA = rr
	rB = rs
	rC = rt
	rD = 0
	rE = ru
	rF = rv
	goto ay
e:
	rn = aw
	ro = ax
	rp = ay
	rq = az
	rr = aA
	rs = aB
	rt = 0
	ru = aC
	rv = aD
	goto az
aA:
	aw = rg
	ax = rh
	ay = ri
	az = rj
	aA = rk
	aB = 0
	aC = rl
	aD = rm
	goto e
s:
	rg = dY
	rh = dZ
	ri = d0
	rj = d1
	rk = d2
	rl = 0
	rm = d3
	goto aA
a:
	dY = h
	dZ = i
	d0 = j
	d1 = k
	d2 = l
	d3 = 0
	goto s
f:
	h = l1
	i = l2
	j = a2
	k = a3
	l = 0
	goto a
c:
	a2 = 0
	a3 = S
	goto f
aB:
	S = 580
	goto c
aC:
	qY = 0
	cE = l2
	cF = qQ
	cG = qR
	cH = qS
	cI = qY
	cJ = qT
	cK = qU
	cL = qV
	cM = qW
	cN = qX
	cO = qY
	goto q
aD:
	qQ = qJ
	qR = qK
	qS = qL
	qT = qM
	qU = qN
	qV = qO
	qW = qP
	qX = 0
	goto aC
h:
	fI = 0
	qJ = cA
	qK = cB
	qL = cC
	qM = cD
	qN = fI
	qO = fI
	qP = fI
	goto aD
H:
	cA = fF
	cB = 0
	cC = fG
	cD = fH
	goto h
Q:
	bF = 0
	fJ = l2
	dX = G
	fK = fD
	fL = T
	fM = fE
	fN = bF
	fO = d5
	fP = bF
	fQ = bF
	fR = bF
	fS = bF
	fT = bF
	goto cJ
aE:
	fD = 0
	fE = qI
	goto Q
aF:
	h = l1
	i = fC
	j = fC
	k = 583
	l = gS
	goto a
aG:
	aR = 0
	cP = x
	cQ = qH
	cR = aR
	cS = aR
	cT = x
	cU = 584
	cV = aR
	cW = aR
	cX = aR
	cY = aR
	cZ = aR
	goto au
aH:
	if ft != 0 {
		goto cL
	}
	c0 = b
	c1 = l1
	c2 = fs
	c3 = c
	c4 = fu
	c5 = fy
	c6 = fv
	c7 = fw
	c8 = fz
	c9 = fA
	da = fB
	db = fx
	goto r
i:
	qF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qF {
		goto aI
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qG
	if qG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aI:
	fs = cq
	ft = cr
	fu = cs
	fv = ct
	fw = cu
	fx = cv
	fy = cw
	fz = cx
	fA = cy
	fB = cz
	goto aH
j:
	fr = 0
	cq = ci
	cr = fr
	cs = cj
	aQ = ck
	ct = cl
	cu = cm
	cv = cn
	cw = co
	cx = fr
	cy = fr
	cz = cp
	goto i
aJ:
	ci = qy
	cj = qz
	ck = qA
	cl = qB
	cm = 0
	cn = qC
	co = qD
	cp = qE
	goto j
aK:
	qy = qs
	qz = qt
	qA = qu
	qB = qv
	qC = qw
	qD = qx
	qE = 0
	goto aJ
g:
	qp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qp {
		goto aL
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qq
	if qq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aL:
	qr = m.G1
	Fn393(m, qr+76672, bA, qr+1936)
	a = m.M
	f6 = b
	f7 = bw
	f8 = bx
	f9 = c
	ga = by
	gb = bz
	gc = 0
	gd = bB
	ge = bC
	gf = bD
	gg = bE
	goto aw
t:
	aw = l1
	ax = l2
	ay = d
	az = dV
	aA = v
	aB = dW
	aC = N
	aD = r
	goto e
aM:
	bG = b
	a4 = qh
	a5 = qi
	a6 = c
	a7 = qj
	a8 = b
	a9 = qk
	ba = ql
	bb = qm
	bc = 0
	bd = qn
	be = qo
	goto J
aN:
	qg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < qg {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = qg + 1
cM:
	qh = l1
	qi = l2
	qj = d
	qk = v
	ql = qd
	qm = 0
	qn = qe
	qo = qf
	goto aM
aO:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if ps != 0 {
		goto cN
	}
	if 1073741823 < aN {
		goto aP
	}
	pt = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pt
	if pt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	zN = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[6])))
	pu = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pu {
		r = fl
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = pu + 1
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[6])))
	r = zP
k:
	pv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pv {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = pv + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	pw = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = zQ
	px = 0
	zR = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[8])))
	s = m.Env.PyObject_VectorcallMethod(m, zR, c+20, int32(-2147483646), px)
	a = m.M
	Fn373(m, d)
	a = m.M
	if s != 0 {
		goto cP
	}
	rg = l1
	rh = l2
	ri = d
	rj = 595
	rk = v
	rl = px
	rm = r
	goto aA
cQ:
	if 1073741823 < dO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dO + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	op = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yI
	oq = 0
	yJ = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[8])))
	g = m.Env.PyObject_VectorcallMethod(m, yJ, c+20, int32(-2147483646), oq)
	a = m.M
	Fn373(m, d)
	a = m.M
	yK = m.G5
	if g != 0 {
		goto cS
	}
	dY = l1
	dZ = l2
	d0 = d
	d1 = 600
	d2 = yK
	d3 = oq
	goto s
R:
	fe = 0
	bw = e7
	bx = e8
	by = e9
	bz = fa
	bA = fb
	av = fc
	bB = fe
	bC = fe
	bD = fe
	bE = fd
	goto g
l:
	n8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n8 {
		goto aQ
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = n9
	if n9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	yr = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[10])))
	ys = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ys)+76))
	if cf == 0 {
		goto cT
	}
	yt = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[11])))
	if dN == 0 {
		goto cU
	}
	yu = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, b, dM, oa)
	a = m.M
	ob = yu
cV:
	oc = 0
	if oc <= ob {
		goto aR
	}
	h = l1
	i = l2
	j = d
	k = 588
	l = oc
	goto a
aS:
	cf = 1
	goto l
u:
	qs = dH
	qt = dI
	qu = dJ
	qv = dK
	qw = 0
	qx = dL
	goto aK
cD:
	if gn&16777216 == 0 {
		goto cW
	}
	hD = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[12])))
	hE = Fn600(m, l1, tc)
	a = m.M
	if hD <= hE {
		goto cX
	}
	a2 = hD
	a3 = 617
	goto f
cE:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto cY
	}
	r8 = m.G11
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_GivenExceptionMatches(m, gr, r9)
	a = m.M
	if sa == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gs = Fn415(m, d4)
	a = m.M
	if gs == 0 {
		goto aB
	}
	G = gs
	goto ar
cG:
	sg = m.Env.PyObject_GetAttr(m, ah, gw)
	a = m.M
	T = sg
	goto cH
cI:
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	sh = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[13])))
	si = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(si)+64))
	if gB == 0 {
		goto cZ
	}
	sj = m.G1
	sk = m.Env.Py_EnterRecursiveCall(m, sj+15237)
	a = m.M
	if sk != 0 {
		qI = bI
		goto aE
	}
	d6 = 0
	gC = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, T, gA, d6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gC != 0 {
		bJ = gC
		goto aU
	}
	sl = m.Env.PyErr_Occurred(m)
	a = m.M
	if sl == 0 {
		goto c0
	}
	fD = d6
	fE = 0
	goto Q
aU:
	gE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aV:
	sp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	sq = m.G43
	if sp == sq {
		goto c1
	}
	bK = G
	gK = c + 24
	gL = -2147483647
	bj = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	d = Fn404(m, bK, gK, gL)
	a = m.M
	if bj == 0 {
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
S:
	gO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gO {
		goto aW
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gP
	if gP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aW:
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aX
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aX:
	gS = 0
	if d != 0 {
		goto c3
	}
	h = l1
	i = l2
	j = 0
	k = 580
	l = gS
	goto a
cZ:
	d7 = 0
	gD = m.Env.PyObject_Call(m, T, gA, d7)
	a = m.M
	if gD == d7 {
		qI = d7
		goto aE
	}
	bJ = gD
	goto aU
c0:
	sm = m.G1
	sn = m.G12
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	m.Env.PyErr_SetString(m, so, sm+46857)
	a = m.M
	fD = d6
	fE = 0
	goto Q
c1:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gG {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gG + 1
c4:
	gH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gH {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gH + 1
c5:
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aY
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	bK = d8
	gK = c + 20
	gL = 2
	bj = d9
	goto c2
c3:
	sr = m.G5
	if d != sr {
		goto c6
	}
	ss = m.G5
	if l2 != ss {
		x = l2
		goto aZ
	}
	gT = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[2])))
	ea = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[14])))
	su = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, st, ea, su)
	a = m.M
	if bL == 0 {
		goto c7
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gU {
		U = bL
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gU + 1
	U = bL
a0:
	sA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	sB = m.G43
	if sA == sB {
		goto c8
	}
	bk = 0
	bM = U
	g1 = c + 24
	g2 = -2147483648
c9:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	g4 = Fn404(m, bM, g1, g2)
	a = m.M
	if bk == g3 {
		goto T
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g5 {
		goto T
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g6
	if g6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	g9 = m.G5
	if g4 != 0 {
		goto da
	}
	h = l1
	i = g9
	j = g9
	k = 583
	l = 0
	goto a
c6:
	hq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hq {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hq + 1
db:
	hr = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	hs = 0
	o = m.Env.PyObject_VectorcallMethod(m, sW, c+20, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto a2
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	if hu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if o != 0 {
		goto dc
	}
	h = l1
	i = l2
	j = d
	k = 587
	l = hs
	goto a
aZ:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hc + 1
dd:
	hd = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[2])))
	ed = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[16])))
	sG = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, sF, ed, sG)
	a = m.M
	if bN == 0 {
		goto de
	}
	he = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < he {
		aE = bN
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = he + 1
	aE = bN
a3:
	sM = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[17])))
	sN = m.G5
	if ee == sN {
		goto df
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(hh)+84))
	sP = m.G17
	if hh == sP {
		goto a4
	}
	if sO&268435456 == 0 {
		goto a4
	}
df:
	sQ = m.Env.PyNumber_Remainder(m, ee, l1)
	a = m.M
	bl = sQ
dg:
	sS = m.G5
	if bl != 0 {
		goto dh
	}
	bm = 0
	cE = x
	cF = aE
	cG = sS
	cH = bm
	cI = x
	cJ = 585
	cK = bm
	cL = bm
	cM = bm
	cN = bm
	cO = bm
	goto q
c7:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto di
	}
	sv = m.G11
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.G5
	sy = m.Env.PyErr_GivenExceptionMatches(m, gV, sw)
	a = m.M
	if sy == 0 {
		fC = sx
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	sz = m.G5
	gW = Fn415(m, ea)
	a = m.M
	if gW == 0 {
		fC = sz
		goto aF
	}
	U = gW
	goto a0
c8:
	eb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gX {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gX + 1
dj:
	gY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gY {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gY + 1
dk:
	gZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gZ {
		goto a5
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g0
	if g0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	bk = ec
	bM = eb
	g1 = c + 20
	g2 = 1
	goto c9
da:
	sC = m.G5
	ha = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < ha {
		goto a6
	}
	sD = m.G5
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(sD))) = hb
	if hb != 0 {
		goto a6
	}
	sE = m.G5
	m.Env.X_Py_Dealloc(m, sE)
	a = m.M
a6:
	x = g4
	goto aZ
de:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto dl
	}
	sH = m.G11
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, hf, sI)
	a = m.M
	if sK == 0 {
		qH = sJ
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	sL = m.G5
	hg = Fn415(m, ed)
	a = m.M
	if hg == 0 {
		qH = sL
		goto aG
	}
	aE = hg
	goto a3
a4:
	sR = m.Env.PyUnicode_Format(m, ee, l1)
	a = m.M
	bl = sR
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	hi = m.Env.PyObject_VectorcallMethod(m, sU, c+20, int32(-2147483645), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a8:
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto a9
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a9:
	ef = 0
	hp = m.G5
	if hi != ef {
		bO = 0
		bG = b
		a4 = l1
		a5 = x
		a6 = c
		a7 = hp
		a8 = hi
		a9 = ef
		ba = bO
		bb = bO
		bc = bO
		bd = bO
		be = bO
		goto J
	}
	h = l1
	i = x
	j = hp
	k = 584
	l = ef
	goto a
dc:
	sX = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[19])))
	if o == hv {
		goto aS
	}
	eg = 0
	sY = m.G5
	if o == sY {
		cf = eg
		goto l
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s0 = m.G17
	if sZ != s0 {
		goto dm
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if s1 != 1 {
		cf = eg
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eh = bP & 32
	hw = int32(uint32(bP)>>2) & 7
	if hw == 1 {
		goto dn
	}
	if hw != 2 {
		goto do
	}
	if eh == 0 {
		goto dp
	}
	if bP&64 != 0 {
		goto dq
	}
	hx = 28
dr:
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(o+hx))))
	bQ = s2
v:
	if bQ == 45 {
		goto aS
	}
	cf = eg
	goto l
dm:
	hB = 0
	ta = m.Env.PyObject_RichCompare(m, o, hv, int32(2))
	a = m.M
	hC = Fn428(m, ta)
	a = m.M
	if hB <= hC {
		cf = hC
		goto l
	}
	dH = l2
	dI = d
	dJ = o
	dK = 587
	dL = hB
	goto u
do:
	if eh == 0 {
		goto ds
	}
	if bP&64 != 0 {
		goto dt
	}
	hz = 28
du:
	hA = o + hz
dv:
	s9 = *(*int32)(unsafe.Add(a, uint32(hA)))
	bQ = s9
	goto v
dp:
	s6 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(s6))))
	bQ = s7
	goto v
dn:
	if eh == 0 {
		goto dw
	}
	if bP&64 != 0 {
		goto dx
	}
	hy = 28
dy:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+hy))))
	bQ = s3
	goto v
dq:
	hx = 20
	goto dr
dw:
	s4 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(s4))))
	bQ = s5
	goto v
dx:
	hy = 20
	goto dy
ds:
	s8 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hA = s8
	goto dv
dt:
	hz = 20
	goto du
ba:
	e6 = 0
	qh = n3
	qi = n4
	qj = n5
	qk = n6
	ql = e6
	qm = e6
	qn = e6
	qo = n7
	goto aM
U:
	n3 = l1
	n4 = l2
	n5 = e4
	n6 = e5
	n7 = 0
	goto ba
w:
	e4 = dG
	e5 = 0
	goto U
dz:
	nV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nV {
		goto bb
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nW
	if nW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	yl = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[20])))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(ym)+76))
	if nY == 0 {
		goto dA
	}
	yn = m.G30
	yo = m.T0[nY].(func(*base.Module, int32, int32, int32) int32)(m, b, nX, yn)
	a = m.M
	nZ = yo
dB:
	n0 = 0
	if n0 <= nZ {
		goto dC
	}
	a2 = n0
	a3 = 623
	goto f
d:
	cA = ac
	cB = ad
	cC = 0
	cD = ae
	goto h
x:
	yh = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[21])))
	yi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(yi)+76))
	if nS == 0 {
		goto dD
	}
	yj = m.T0[nS].(func(*base.Module, int32, int32, int32) int32)(m, b, nR, ab)
	a = m.M
	nT = yj
dE:
	nU = 0
	if nU <= nT {
		goto dz
	}
	ac = ab
	ad = nU
	ae = 622
	goto d
bc:
	if 1073741823 < e2 {
		ab = dF
		goto x
	}
	nQ = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = nQ
	if nQ != 0 {
		ab = dF
		goto x
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	ab = dF
	goto x
V:
	nO = m.Env.PyObject_Str(m, bu)
	a = m.M
	if nO != 0 {
		goto dF
	}
	nP = 0
	dH = l2
	dI = nP
	dJ = bu
	dK = 622
	dL = nP
	goto u
cW:
	hT = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[2])))
	ej = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[22])))
	tw = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, tv, ej, tw)
	a = m.M
	if bR == 0 {
		goto dG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hU {
		aF = bR
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hU + 1
	aF = bR
bd:
	hX = 0
	hY = m.Env.PyObject_IsInstance(m, l1, aF)
	a = m.M
	if hY != -1 {
		goto dH
	}
	ac = aF
	ad = hX
	ae = 627
	goto d
cX:
	td = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[10])))
	te = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(te)+76))
	if hE == 0 {
		goto dI
	}
	tf = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[12])))
	if df == 0 {
		goto dJ
	}
	tg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, b, de, hF)
	a = m.M
	hG = tg
dK:
	hH = 0
	if !(hH <= hG) {
		a2 = hH
		a3 = 618
		goto f
	}
dL:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[12])))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[23])))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(tl)+76))
	if hO == 0 {
		goto dM
	}
	tm = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, b, hN, hM)
	a = m.M
	hP = tm
dN:
	ei = 0
	if ei <= hP {
		goto dO
	}
	a2 = ei
	a3 = 621
	goto f
dI:
	ti = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[11])))
	if df == 0 {
		goto dP
	}
	tj = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, b, de, hI)
	a = m.M
	hJ = tj
dQ:
	hK = 0
	if hK <= hJ {
		goto dL
	}
	a2 = hK
	a3 = 620
	goto f
dJ:
	th = m.Env.PyObject_SetAttr(m, b, de, hF)
	a = m.M
	hG = th
	goto dK
dP:
	tk = m.Env.PyObject_SetAttr(m, b, de, hI)
	a = m.M
	hJ = tk
	goto dQ
dM:
	tn = m.Env.PyObject_SetAttr(m, b, hN, hM)
	a = m.M
	hP = tn
	goto dN
dO:
	to = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tp = m.G36
	if to != tp {
		goto dR
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if tq&2 != 0 {
		goto dS
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hQ {
		bu = l1
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hQ + 1
	bu = l1
	goto V
be:
	if V != 0 {
		goto dT
	}
	a2 = ei
	a3 = 622
	goto f
dR:
	ts = m.Env.PyNumber_Absolute(m, l1)
	a = m.M
	V = ts
	goto be
dS:
	tr = Fn601(m, l1)
	a = m.M
	V = tr
	goto be
dT:
	tt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tu = m.G17
	if tt != tu {
		bu = V
		goto V
	}
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(hR <= 1073741823) {
		ab = V
		goto x
	}
	hS = hR + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = hS
	dF = V
	e2 = hS
	e3 = V
	goto bc
bf:
	S = 627
	goto c
dG:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto dU
	}
	tx = m.G11
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.Env.PyErr_GivenExceptionMatches(m, hV, ty)
	a = m.M
	if tz == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hW = Fn415(m, ej)
	a = m.M
	if hW == 0 {
		goto bf
	}
	aF = hW
	goto bd
dH:
	hZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hZ {
		goto bg
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h0
	if h0 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bg:
	if hY == 0 {
		goto dV
	}
	tA = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[23])))
	tB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(tB)+72))
	if h2 == 0 {
		goto dW
	}
	tC = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, l1, h1)
	a = m.M
	ai = tC
dX:
	if ai != 0 {
		goto dY
	}
	S = 628
	goto c
dV:
	iA = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[2])))
	ek = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[24])))
	t7 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, t6, ek, t7)
	a = m.M
	if bS == 0 {
		goto dZ
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iB {
		aG = bS
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iB + 1
	aG = bS
bh:
	iE = m.Env.PyObject_IsInstance(m, l1, aG)
	a = m.M
	if iE != -1 {
		goto d0
	}
	ac = aG
	ad = hX
	ae = 635
	goto d
dW:
	tD = m.Env.PyObject_GetAttr(m, l1, h1)
	a = m.M
	ai = tD
	goto dX
dY:
	tE = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[23])))
	tF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(tF)+76))
	if h4 == 0 {
		goto d1
	}
	tG = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, b, h3, ai)
	a = m.M
	h5 = tG
d2:
	h6 = 0
	if h6 <= h5 {
		goto d3
	}
	ac = ai
	ad = h6
	ae = 628
	goto d
d1:
	tH = m.Env.PyObject_SetAttr(m, b, h3, ai)
	a = m.M
	h5 = tH
	goto d2
d3:
	h7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h7 {
		goto bi
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h8
	if h8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	tI = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[10])))
	tJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(tJ)+72))
	if ia == 0 {
		goto d4
	}
	tK = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, l1, h9)
	a = m.M
	aj = tK
d5:
	if aj != 0 {
		goto d6
	}
	S = 629
	goto c
d4:
	tL = m.Env.PyObject_GetAttr(m, l1, h9)
	a = m.M
	aj = tL
	goto d5
d6:
	tM = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[10])))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(tN)+76))
	if ic == 0 {
		goto d7
	}
	tO = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, b, ib, aj)
	a = m.M
	id = tO
d8:
	ie = 0
	if ie <= id {
		goto d9
	}
	ac = aj
	ad = ie
	ae = 629
	goto d
d7:
	tP = m.Env.PyObject_SetAttr(m, b, ib, aj)
	a = m.M
	id = tP
	goto d8
d9:
	ig = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ig {
		goto bj
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ih
	if ih != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	tQ = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[21])))
	tR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if ij == 0 {
		goto ea
	}
	tS = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l1, ii)
	a = m.M
	ak = tS
eb:
	if ak != 0 {
		goto ec
	}
	S = 630
	goto c
ea:
	tT = m.Env.PyObject_GetAttr(m, l1, ii)
	a = m.M
	ak = tT
	goto eb
ec:
	tU = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[21])))
	tV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tV)+76))
	if il == 0 {
		goto ed
	}
	tW = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, b, ik, ak)
	a = m.M
	im = tW
ee:
	in = 0
	if in <= im {
		goto ef
	}
	ac = ak
	ad = in
	ae = 630
	goto d
ed:
	tX = m.Env.PyObject_SetAttr(m, b, ik, ak)
	a = m.M
	im = tX
	goto ee
ef:
	io = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < io {
		goto bk
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ip
	if ip != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	tY = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[20])))
	tZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if ir == 0 {
		goto eg
	}
	t0 = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, l1, iq)
	a = m.M
	al = t0
eh:
	if al != 0 {
		goto ei
	}
	S = 631
	goto c
eg:
	t1 = m.Env.PyObject_GetAttr(m, l1, iq)
	a = m.M
	al = t1
	goto eh
ei:
	t2 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[20])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = *(*int32)(unsafe.Add(a, uint32(t3)+76))
	if it == 0 {
		goto ej
	}
	t4 = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, b, is, al)
	a = m.M
	iu = t4
ek:
	iv = 0
	if iv <= iu {
		goto el
	}
	ac = al
	ad = iv
	ae = 631
	goto d
ej:
	t5 = m.Env.PyObject_SetAttr(m, b, is, al)
	a = m.M
	iu = t5
	goto ek
el:
	iw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iw {
		goto bl
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ix
	if ix != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bl:
	iy = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iz {
		dG = iy
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iz + 1
	dG = iy
	goto w
bm:
	S = 635
	goto c
dZ:
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC == 0 {
		goto em
	}
	t8 = m.G11
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_GivenExceptionMatches(m, iC, t9)
	a = m.M
	if ua == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	iD = Fn415(m, ek)
	a = m.M
	if iD == 0 {
		goto bm
	}
	aG = iD
	goto bh
d0:
	iF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iF {
		goto bn
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iG
	if iG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bn:
	if iE == 0 {
		goto en
	}
	ub = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[15])))
	uc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(uc)+72))
	if iI == 0 {
		goto eo
	}
	ud = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, l1, iH)
	a = m.M
	am = ud
ep:
	if am != 0 {
		goto eq
	}
	S = 636
	goto c
bo:
	nN = 0
	dH = nK
	dI = nN
	dJ = nL
	dK = nM
	dL = nN
	goto u
b:
	nJ = 0
	dY = z
	dZ = A
	d0 = nJ
	d1 = B
	d2 = nJ
	d3 = C
	goto s
W:
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	S = e1
	goto c
y:
	lg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lg {
		goto bp
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lh
	if lh != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bp:
	if dq == 0 {
		goto er
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[25])))
	lk = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[21])))
	wl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wl)+76))
	if ll == 0 {
		goto es
	}
	wm = m.T0[ll].(func(*base.Module, int32, int32, int32) int32)(m, b, lk, lj)
	a = m.M
	lm = wm
et:
	ln = 0
	if ln <= lm {
		goto eu
	}
	h = l1
	i = l2
	j = 0
	k = 656
	l = ln
	goto a
z:
	lf = 0
	h = l1
	i = do
	j = lf
	k = dp
	l = lf
	goto a
en:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(en)+87)))
	if uL&6 == 0 {
		goto ev
	}
	jj = m.Env.PyObject_Size(m, l1)
	a = m.M
	if jj == 3 {
		goto ew
	}
	if jj != -1 {
		goto ex
	}
	do = l2
	dp = 644
	goto z
eo:
	ue = m.Env.PyObject_GetAttr(m, l1, iH)
	a = m.M
	am = ue
	goto ep
eq:
	uf = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[10])))
	ug = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ug)+76))
	if iK == 0 {
		goto ey
	}
	uh = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, b, iJ, am)
	a = m.M
	iL = uh
ez:
	iM = 0
	if iM <= iL {
		goto eA
	}
	ac = am
	ad = iM
	ae = 636
	goto d
ey:
	ui = m.Env.PyObject_SetAttr(m, b, iJ, am)
	a = m.M
	iL = ui
	goto ez
eA:
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto bq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	uj = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[26])))
	uk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if iQ == 0 {
		goto eB
	}
	ul = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, l1, iP)
	a = m.M
	H = ul
eC:
	if H != 0 {
		goto eD
	}
	S = 637
	goto c
eB:
	um = m.Env.PyObject_GetAttr(m, l1, iP)
	a = m.M
	H = um
	goto eC
eD:
	un = *(*int32)(unsafe.Add(a, uint32(H)+4))
	uo = m.G17
	if un != uo {
		goto eE
	}
	iR = *(*int32)(unsafe.Add(a, uint32(H)))
	if iR <= 1073741823 {
		goto eF
	}
	W = H
X:
	uq = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[21])))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(ur)+76))
	if iW == 0 {
		goto eG
	}
	us = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, b, iV, W)
	a = m.M
	iX = us
eH:
	iY = 0
	if iY <= iX {
		goto eI
	}
	dH = l2
	dI = 0
	dJ = W
	dK = 637
	dL = iY
	goto u
br:
	if 1073741823 < el {
		W = dg
		goto X
	}
	iU = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iU
	if iU != 0 {
		W = dg
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	W = dg
	goto X
eE:
	iT = m.Env.PyObject_Str(m, H)
	a = m.M
	if iT != 0 {
		goto eJ
	}
	ac = H
	ad = 0
	ae = 637
	goto d
eF:
	iS = iR + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = iS
	el = iS
	dg = H
	goto br
eJ:
	up = *(*int32)(unsafe.Add(a, uint32(H)))
	el = up
	dg = iT
	goto br
eG:
	ut = m.Env.PyObject_SetAttr(m, b, iV, W)
	a = m.M
	iX = ut
	goto eH
eI:
	iZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iZ {
		goto bs
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i0
	if i0 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bs:
	uu = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[7])))
	uv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if i2 == 0 {
		goto eK
	}
	uw = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, l1, i1)
	a = m.M
	I = uw
eL:
	if I != 0 {
		goto eM
	}
	do = l2
	dp = 638
	goto z
eK:
	ux = m.Env.PyObject_GetAttr(m, l1, i1)
	a = m.M
	I = ux
	goto eL
eM:
	uy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	uz = m.G36
	if uy != uz {
		goto eN
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if i3 <= 1073741823 {
		goto eO
	}
	X = I
Y:
	uB = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[23])))
	uC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(uC)+76))
	if i8 == 0 {
		goto eP
	}
	uD = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, b, i7, X)
	a = m.M
	i9 = uD
eQ:
	ja = 0
	if ja <= i9 {
		goto eR
	}
	cA = X
	cB = 0
	cC = ja
	cD = 638
	goto h
bt:
	if 1073741823 < em {
		X = dh
		goto Y
	}
	i6 = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i6
	if i6 != 0 {
		X = dh
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = dh
	goto Y
eN:
	i5 = m.Env.PyNumber_Long(m, I)
	a = m.M
	if i5 != 0 {
		goto eS
	}
	nK = l2
	nL = I
	nM = 638
	goto bo
eO:
	i4 = i3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = i4
	dh = I
	em = i4
	goto bt
eS:
	uA = *(*int32)(unsafe.Add(a, uint32(I)))
	dh = i5
	em = uA
	goto bt
eP:
	uE = m.Env.PyObject_SetAttr(m, b, i7, X)
	a = m.M
	i9 = uE
	goto eQ
eR:
	jb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jb {
		goto bu
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jc
	if jc != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bu:
	uF = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[20])))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	je = *(*int32)(unsafe.Add(a, uint32(uG)+76))
	if je == 0 {
		goto eT
	}
	uH = m.G30
	uI = m.T0[je].(func(*base.Module, int32, int32, int32) int32)(m, b, jd, uH)
	a = m.M
	jf = uI
eU:
	jg = 0
	if jg <= jf {
		goto eV
	}
	h = l1
	i = l2
	j = 0
	k = 639
	l = jg
	goto a
eT:
	uJ = m.G30
	uK = m.Env.PyObject_SetAttr(m, b, jd, uJ)
	a = m.M
	jf = uK
	goto eU
eV:
	jh = 0
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(ji <= 1073741823) {
		e4 = 0
		e5 = jh
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ji + 1
	e4 = 0
	e5 = jh
	goto U
ev:
	vi = m.G35
	if en == vi {
		goto eW
	}
	vj = m.G35
	vk = m.Env.PyType_IsSubtype(m, en, vj)
	a = m.M
	if vk == 0 {
		goto eX
	}
eW:
	vl = m.G5
	if l2 != vl {
		t = l2
		goto eY
	}
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[14])))
	jT = 689
	vo = m.G5
	an = Fn387(m, vn)
	a = m.M
	if an == 0 {
		do = vo
		dp = jT
		goto z
	}
	vp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vq = m.G43
	if vp == vq {
		goto eZ
	}
	ev = 0
	bY = an
	jY = c + 24
	jZ = -2147483648
e0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ev
	j0 = Fn404(m, bY, jY, jZ)
	a = m.M
	Fn373(m, ev)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < j1 {
		goto bv
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j2
	if j2 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bv:
	vr = m.G5
	if j0 == 0 {
		do = vr
		dp = jT
		goto z
	}
	vs = m.G5
	j3 = *(*int32)(unsafe.Add(a, uint32(vs)))
	if 1073741823 < j3 {
		goto bw
	}
	vt = m.G5
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(vt))) = j4
	if j4 != 0 {
		goto bw
	}
	vu = m.G5
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
bw:
	t = j0
eY:
	j5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j5 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = j5 + 1
e1:
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[27])))
	bZ = Fn387(m, vw)
	a = m.M
	if bZ != 0 {
		goto e2
	}
	ao = 0
	cq = t
	cr = ao
	cs = ao
	aQ = t
	ct = 690
	cu = ao
	cv = ao
	cw = ao
	cx = ao
	cy = ao
	cz = ao
	goto i
ew:
	jo = 649
	dj = 0
	bU = Fn543(m, l1, dj, dj)
	a = m.M
	if bU == dj {
		z = l1
		A = l2
		B = jo
		C = dj
		goto b
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+84))
	jp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bx:
	if uR&16777216 == 0 {
		goto e3
	}
	dk = 0
	K = Fn543(m, l1, dk, dk)
	a = m.M
	if K == dk {
		z = l1
		A = l2
		B = jo
		C = dk
		goto b
	}
	ep = 0
	jr = 649
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[12])))
	js = Fn551(m, K, uT, ep)
	a = m.M
	if js < ep {
		fF = K
		fG = ep
		fH = jr
		goto H
	}
	if js != 0 {
		goto e4
	}
	jt = 0
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[11])))
	ju = Fn551(m, K, uV, 1)
	a = m.M
	if ju < jt {
		fF = K
		fG = jt
		fH = jr
		goto H
	}
	jv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jv {
		goto by
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jw
	if jw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
by:
	if ju != 0 {
		goto A
	}
e3:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eq
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uX
	jx = 650
	uY = m.G25
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	bV = Fn404(m, uZ, c+24, -2147483647)
	a = m.M
	if bV == eq {
		z = l1
		A = l2
		B = jx
		C = eq
		goto b
	}
	dl = 0
	Fn406(m, bV, dl, dl)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jy {
		z = l1
		A = l2
		B = jx
		C = dl
		goto b
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jz
	jA = 650
	if jz != 0 {
		z = l1
		A = l2
		B = jA
		C = dl
		goto b
	}
	e0 = bV
	e1 = jA
	goto W
ex:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eo
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uN
	jk = 645
	uO = m.G25
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	bT = Fn404(m, uP, c+24, -2147483647)
	a = m.M
	if bT == eo {
		z = l1
		A = l2
		B = jk
		C = eo
		goto b
	}
	di = 0
	Fn406(m, bT, di, di)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jl {
		z = l1
		A = l2
		B = jk
		C = di
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jm
	jn = 645
	if jm != 0 {
		z = l1
		A = l2
		B = jn
		C = di
		goto b
	}
	e0 = bT
	e1 = jn
	goto W
A:
	er = 0
	aH = Fn543(m, l1, er, er)
	a = m.M
	if aH != 0 {
		goto e5
	}
	h = l1
	i = l2
	j = 0
	k = 653
	l = er
	goto a
e4:
	jB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jB {
		goto A
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jC
	if jC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto A
e5:
	u0 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[10])))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(u1)+76))
	if jE == 0 {
		goto e6
	}
	u2 = m.T0[jE].(func(*base.Module, int32, int32, int32) int32)(m, b, jD, aH)
	a = m.M
	jF = u2
e7:
	jG = 0
	if jG <= jF {
		goto e8
	}
	cA = aH
	cB = 0
	cC = jG
	cD = 653
	goto h
e6:
	u3 = m.Env.PyObject_SetAttr(m, b, jD, aH)
	a = m.M
	jF = u3
	goto e7
e8:
	jH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jH {
		goto bz
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jI
	if jI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bz:
	jJ = 0
	p = Fn543(m, l1, 2, jJ)
	a = m.M
	if p == 0 {
		h = l1
		i = l2
		j = 0
		k = 654
		l = jJ
		goto a
	}
	u4 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[30])))
	if p == jK {
		dq = 1
		goto y
	}
	u5 = m.G5
	if p == u5 {
		dq = 0
		goto y
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u7 = m.G17
	if u6 != u7 {
		goto e9
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if u8 != 1 {
		goto fa
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	es = bW & 32
	jL = int32(uint32(bW)>>2) & 7
	if jL == 1 {
		goto fb
	}
	if jL != 2 {
		goto fc
	}
	if es == 0 {
		goto fd
	}
	if bW&64 != 0 {
		goto fe
	}
	jM = 28
ff:
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(p+jM))))
	bX = u9
B:
	if bX == 70 {
		jQ = 1
		goto fg
	}
fa:
	jQ = 0
fg:
	dq = jQ
	goto y
e9:
	jR = 0
	vh = m.Env.PyObject_RichCompare(m, p, jK, int32(2))
	a = m.M
	jS = Fn428(m, vh)
	a = m.M
	if jR <= jS {
		dq = jS
		goto y
	}
	bn = 0
	fs = l2
	ft = p
	fu = bn
	fv = 654
	fw = bn
	fx = bn
	fy = bn
	fz = bn
	fA = jR
	fB = bn
	goto aH
fc:
	if es == 0 {
		goto fh
	}
	if bW&64 != 0 {
		goto fi
	}
	jO = 28
fj:
	jP = p + jO
fk:
	vg = *(*int32)(unsafe.Add(a, uint32(jP)))
	bX = vg
	goto B
fd:
	vd = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(vd))))
	bX = ve
	goto B
fb:
	if es == 0 {
		goto fl
	}
	if bW&64 != 0 {
		goto fm
	}
	jN = 28
fn:
	va = int32(*(*uint8)(unsafe.Add(a, uint32(p+jN))))
	bX = va
	goto B
fe:
	jM = 20
	goto ff
fl:
	vb = *(*int32)(unsafe.Add(a, uint32(p)+28))
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(vb))))
	bX = vc
	goto B
fm:
	jN = 20
	goto fn
fh:
	vf = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jP = vf
	goto fk
fi:
	jO = 20
	goto fj
bA:
	h = l1
	i = t
	j = 0
	k = 693
	l = le
	goto a
bB:
	h = n
	i = t
	j = 0
	k = lc
	l = ld
	goto a
bC:
	lb = 0
	e7 = n
	e8 = t
	e9 = lb
	fa = k8
	fb = k9
	fc = la
	fd = lb
	goto R
bD:
	z = n
	A = t
	B = k7
	C = 0
	goto b
bE:
	k6 = 0
	e7 = n
	e8 = t
	e9 = k6
	fa = k6
	fb = k3
	fc = k4
	fd = k5
	goto R
bF:
	k2 = 0
	n3 = n
	n4 = t
	n5 = k2
	n6 = k2
	n7 = 0
	goto ba
eX:
	wd = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[31])))
	we = m.G5
	if eB == we {
		goto fo
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(kW)+84))
	wg = m.G17
	if kW == wg {
		goto bG
	}
	if wf&268435456 == 0 {
		goto bG
	}
fo:
	wh = m.Env.PyNumber_Remainder(m, eB, l1)
	a = m.M
	bo = wh
fp:
	eC = 700
	eD = 0
	if bo == eD {
		z = l1
		A = l2
		B = eC
		C = eD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	wj = m.G10
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	b1 = Fn404(m, wk, c+24, -2147483647)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kX {
		goto bH
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kY
	if kY != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bH:
	if b1 == 0 {
		z = l1
		A = l2
		B = eC
		C = eD
		goto b
	}
	dn = 0
	Fn406(m, b1, dn, dn)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kZ {
		z = l1
		A = l2
		B = eC
		C = dn
		goto b
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = k0
	k1 = 700
	if k0 != 0 {
		z = l1
		A = l2
		B = k1
		C = dn
		goto b
	}
	e0 = b1
	e1 = k1
	goto W
eZ:
	et = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jU {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jU + 1
fq:
	jV = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jV {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jV + 1
fr:
	jW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jW {
		goto bI
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jX
	if jX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bI:
	ev = eu
	bY = et
	jY = c + 20
	jZ = 1
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	j6 = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bZ
	ew = 0
	dm = m.Env.PyObject_VectorcallMethod(m, vy, c+20, int32(-2147483645), ew)
	a = m.M
	Fn373(m, t)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j7 {
		goto bJ
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j8
	if j8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bJ:
	if dm == 0 {
		h = l1
		i = t
		j = 0
		k = 690
		l = ew
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j9 {
		goto bK
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ka
	if ka != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bK:
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[22])))
	ap = Fn387(m, vA)
	a = m.M
	if ap == 0 {
		le = ew
		goto bA
	}
	vB = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[33])))
	vC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(vC)+72))
	if kc == 0 {
		goto fs
	}
	vD = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, ap, kb)
	a = m.M
	Y = vD
ft:
	if Y != 0 {
		goto fu
	}
	nK = t
	nL = ap
	nM = 693
	goto bo
fs:
	vE = m.Env.PyObject_GetAttr(m, ap, kb)
	a = m.M
	Y = vE
	goto ft
fu:
	kd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kd {
		goto bL
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ke
	if ke != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bL:
	vF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	vG = m.G43
	if vF == vG {
		goto fv
	}
	b0 = Y
	kj = c + 24
	ez = 0
	kk = -2147483647
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ez
	n = Fn404(m, b0, kj, kk)
	a = m.M
	Fn373(m, ez)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < kl {
		goto bM
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = km
	if km != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bM:
	eA = 0
	if n == eA {
		le = eA
		goto bA
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kn {
		goto bN
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ko
	if ko != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bN:
	vH = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[23])))
	vI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(vI)+72))
	if kq == 0 {
		goto fx
	}
	vJ = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, n, kp)
	a = m.M
	aq = vJ
fy:
	if aq != 0 {
		goto fz
	}
	lc = 694
	ld = eA
	goto bB
fv:
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kf {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kf + 1
fA:
	kg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kg {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg + 1
fB:
	kh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kh {
		goto bO
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ki
	if ki != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bO:
	b0 = ex
	kj = c + 20
	ez = ey
	kk = 2
	goto fw
fx:
	vK = m.Env.PyObject_GetAttr(m, n, kp)
	a = m.M
	aq = vK
	goto fy
fz:
	vL = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[23])))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(vM)+76))
	if ks == 0 {
		goto fC
	}
	vN = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, b, kr, aq)
	a = m.M
	kt = vN
fD:
	ku = 0
	if ku <= kt {
		goto fE
	}
	k8 = ku
	k9 = 694
	la = aq
	goto bC
fC:
	vO = m.Env.PyObject_SetAttr(m, b, kr, aq)
	a = m.M
	kt = vO
	goto fD
fE:
	kv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kv {
		goto bP
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kw
	if kw != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bP:
	vP = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[10])))
	vQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(vQ)+72))
	if ky == 0 {
		goto fF
	}
	vR = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, n, kx)
	a = m.M
	ar = vR
fG:
	if ar != 0 {
		goto fH
	}
	lc = 695
	ld = 0
	goto bB
fF:
	vS = m.Env.PyObject_GetAttr(m, n, kx)
	a = m.M
	ar = vS
	goto fG
fH:
	vT = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[10])))
	vU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(vU)+76))
	if kA == 0 {
		goto fI
	}
	vV = m.T0[kA].(func(*base.Module, int32, int32, int32) int32)(m, b, kz, ar)
	a = m.M
	kB = vV
fJ:
	kC = 0
	if kC <= kB {
		goto fK
	}
	k8 = kC
	k9 = 695
	la = ar
	goto bC
fI:
	vW = m.Env.PyObject_SetAttr(m, b, kz, ar)
	a = m.M
	kB = vW
	goto fJ
fK:
	kD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kD {
		goto bQ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kE
	if kE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bQ:
	vX = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[21])))
	vY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if kG == 0 {
		goto fL
	}
	vZ = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, n, kF)
	a = m.M
	as = vZ
fM:
	if as != 0 {
		goto fN
	}
	k7 = 696
	goto bD
fL:
	v0 = m.Env.PyObject_GetAttr(m, n, kF)
	a = m.M
	as = v0
	goto fM
fN:
	v1 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[21])))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if kI == 0 {
		goto fO
	}
	v3 = m.T0[kI].(func(*base.Module, int32, int32, int32) int32)(m, b, kH, as)
	a = m.M
	kJ = v3
fP:
	kK = 0
	if kK <= kJ {
		goto fQ
	}
	k3 = 696
	k4 = as
	k5 = kK
	goto bE
fO:
	v4 = m.Env.PyObject_SetAttr(m, b, kH, as)
	a = m.M
	kJ = v4
	goto fP
fQ:
	kL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kL {
		goto bR
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kM
	if kM != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bR:
	v5 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[20])))
	v6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if kO == 0 {
		goto fR
	}
	v7 = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, n, kN)
	a = m.M
	at = v7
fS:
	if at != 0 {
		goto fT
	}
	k7 = 697
	goto bD
fR:
	v8 = m.Env.PyObject_GetAttr(m, n, kN)
	a = m.M
	at = v8
	goto fS
fT:
	v9 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[20])))
	wa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(wa)+76))
	if kQ == 0 {
		goto fU
	}
	wb = m.T0[kQ].(func(*base.Module, int32, int32, int32) int32)(m, b, kP, at)
	a = m.M
	kR = wb
fV:
	kS = 0
	if kS <= kR {
		goto fW
	}
	k3 = 697
	k4 = at
	k5 = kS
	goto bE
fU:
	wc = m.Env.PyObject_SetAttr(m, b, kP, at)
	a = m.M
	kR = wc
	goto fV
fW:
	kT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kT {
		goto bS
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kU
	if kU != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bS:
	kV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = kV + 1
	goto bF
bG:
	wi = m.Env.PyUnicode_Format(m, eB, l1)
	a = m.M
	bo = wi
	goto fp
Z:
	nI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nI {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = nI + 1
fX:
	dE = 0
	bG = b
	a4 = l1
	a5 = l2
	a6 = c
	a7 = dE
	a8 = b
	a9 = 0
	ba = dE
	bb = eY
	bc = eZ
	bd = dE
	be = dE
	goto J
er:
	lA = 0
	f = m.Env.PyList_New(m, lA)
	a = m.M
	if f != 0 {
		goto fY
	}
	h = l1
	i = l2
	j = 0
	k = 661
	l = lA
	goto a
es:
	wn = m.Env.PyObject_SetAttr(m, b, lk, lj)
	a = m.M
	lm = wn
	goto et
eu:
	lo = 0
	aI = Fn543(m, l1, 2, lo)
	a = m.M
	if aI == 0 {
		h = l1
		i = l2
		j = 0
		k = 657
		l = lo
		goto a
	}
	wo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[23])))
	wp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(wp)+76))
	if lq == 0 {
		goto fZ
	}
	wq = m.T0[lq].(func(*base.Module, int32, int32, int32) int32)(m, b, lp, aI)
	a = m.M
	lr = wq
f0:
	ls = 0
	if ls <= lr {
		goto f1
	}
	cA = aI
	cB = 0
	cC = ls
	cD = 657
	goto h
fZ:
	wr = m.Env.PyObject_SetAttr(m, b, lp, aI)
	a = m.M
	lr = wr
	goto f0
f1:
	lt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lt {
		goto bT
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lu
	if lu != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bT:
	ws = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[20])))
	wt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(wt)+76))
	if lw == 0 {
		goto f2
	}
	wu = m.G31
	wv = m.T0[lw].(func(*base.Module, int32, int32, int32) int32)(m, b, lv, wu)
	a = m.M
	lx = wv
f3:
	ly = 0
	if lx < ly {
		goto f4
	}
	lz = 0
	eY = lz
	eZ = lz
	goto Z
f2:
	ww = m.G31
	wx = m.Env.PyObject_SetAttr(m, b, lv, ww)
	a = m.M
	lx = wx
	goto f3
f4:
	h = l1
	i = l2
	j = 0
	k = 658
	l = ly
	goto a
fY:
	lB = 0
	J = Fn543(m, l1, 1, lB)
	a = m.M
	if J == 0 {
		dr = 0
		rn = l1
		ro = l2
		rp = dr
		rq = 662
		rr = lB
		rs = dr
		rt = f
		ru = dr
		rv = dr
		goto az
	}
	lC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	wy = m.G20
	if lC == wy {
		goto f5
	}
	wz = m.G21
	if lC != wz {
		goto f6
	}
f5:
	lD = *(*int32)(unsafe.Add(a, uint32(J)))
	if lD <= 1073741823 {
		goto f7
	}
	dw = 0
	y = J
	b3 = 0
aa:
	au = dw
	u = 0
bU:
	if b3 != 0 {
		goto f8
	}
	wC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wD = m.G20
	lI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if wC != wD {
		goto f9
	}
	if lI <= au {
		goto C
	}
	wE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(wE+au<<2)))
	lJ = *(*int32)(unsafe.Add(a, uint32(eF)))
	if lJ < 1073741824 {
		eH = eF
		lL = lJ
		goto bV
	}
	eI = eF
bW:
	aa = eI
	eV = au + 1
ga:
	if u == 0 {
		goto ab
	}
	nq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nq {
		goto ab
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nr
	if nr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	x2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(x2)+87)))
	if x3&1 == 0 {
		goto ac
	}
	ns = 0
	nt = 663
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[12])))
	nu = Fn603(m, x5, aa)
	a = m.M
	if nu < ns {
		bs = nt
		bt = ns
		goto m
	}
	if nu == 0 {
		goto ac
	}
	nv = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[34])))
	nw = Fn563(m, aa, x7)
	a = m.M
	if nw < nv {
		nB = nt
		goto bX
	}
	if nw == 0 {
		goto ac
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x8 != 0 {
		goto bY
	}
	nx = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[12])))
	ny = Fn604(m, aa, ya)
	a = m.M
	if nx <= ny {
		goto gb
	}
	bs = 665
	bt = nx
m:
	nD = 0
	nE = nD
	nF = bs
	nG = nD
	nH = bt
gc:
	eX = 0
	cq = l2
	cr = eX
	cs = nE
	aQ = y
	ct = nF
	cu = eX
	cv = nG
	cw = nH
	cx = f
	cy = aa
	cz = eX
	goto i
bZ:
	if 1073741823 < eE {
		dw = dt
		y = du
		b3 = dv
		goto aa
	}
	lH = eE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lH
	if lH != 0 {
		dw = dt
		y = du
		b3 = dv
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	dw = dt
	y = du
	b3 = dv
	goto aa
f6:
	ds = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if ds != 0 {
		goto gd
	}
	b2 = 0
	qQ = J
	qR = b2
	qS = b2
	qT = 662
	qU = b2
	qV = b2
	qW = b2
	qX = f
	goto aC
f7:
	lE = lD + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = lE
	lF = 0
	dt = lF
	du = J
	eE = lE
	dv = lF
	goto bZ
gd:
	wA = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(wA)+112))
	if lG == 0 {
		bp = 0
		cq = l2
		cr = J
		cs = bp
		aQ = ds
		ct = 662
		cu = bp
		cv = bp
		cw = bp
		cx = f
		cy = bp
		cz = bp
		goto i
	}
	wB = *(*int32)(unsafe.Add(a, uint32(J)))
	dt = -1
	du = ds
	eE = wB
	dv = lG
	goto bZ
bX:
	nC = 0
	nE = nC
	nF = nB
	nG = nv
	nH = nC
	goto gc
ge:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eW
	yc = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yd
	dD = 668
	ye = m.G25
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	cd = Fn404(m, yf, c+24, -2147483647)
	a = m.M
	if cd == eW {
		bs = dD
		bt = eW
		goto m
	}
	ce = 0
	Fn406(m, cd, ce, ce)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nz {
		bs = dD
		bt = ce
		goto m
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nA
	if nA != 0 {
		bs = dD
		bt = ce
		goto m
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	bs = dD
	bt = ce
	goto m
b0:
	cc = 0
	cq = l2
	cr = cc
	cs = cc
	aQ = nn
	ct = no
	cu = cc
	cv = cc
	cw = np
	cx = f
	cy = u
	cz = cc
	goto i
b1:
	nn = nl
	no = nm
	np = 0
	goto b0
C:
	lO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lO {
		goto b2
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lP
	if lP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b2:
	lQ = 0
	e = Fn543(m, l1, 2, lQ)
	a = m.M
	if e != 0 {
		goto gf
	}
	dB = lQ
	dC = 671
ad:
	nf = 0
	ng = nf
	nh = dB
	ni = dC
	nj = nf
gg:
	nk = 0
	c0 = b
	c1 = l1
	c2 = l2
	c3 = c
	c4 = ng
	c5 = nh
	c6 = ni
	c7 = nk
	c8 = f
	c9 = u
	da = nk
	db = nj
	goto r
f8:
	lM = m.T0[b3].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if lM != 0 {
		aa = lM
		eV = au
		goto ga
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto C
	}
	wF = m.G22
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = Fn445(m, lN, wG)
	a = m.M
	if wH != 0 {
		goto gh
	}
	nl = y
	nm = 662
	goto b1
bV:
	*(*int32)(unsafe.Add(a, uint32(eH))) = lL + 1
	eI = eH
	goto bW
f9:
	if lI <= au {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y+16+au<<2)))
	lK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < lK {
		eI = eG
		goto bW
	}
	eH = eG
	lL = lK
	goto bV
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
gf:
	wI = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[36])))
	if e == lR {
		goto b3
	}
	wJ = m.G5
	if e == wJ {
		goto gi
	}
	wK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wL = m.G17
	if wK != wL {
		goto gj
	}
	wM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if wM != 1 {
		goto gk
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eJ = b4 & 32
	lS = int32(uint32(b4)>>2) & 7
	if lS == 1 {
		goto gl
	}
	if lS != 2 {
		goto gm
	}
	if eJ == 0 {
		goto gn
	}
	if b4&64 != 0 {
		goto gp
	}
	lT = 28
gq:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(e+lT))))
	b5 = wN
D:
	if b5 == 110 {
		lX = 1
		goto gr
	}
gk:
	lX = 0
gr:
	l3 = lX
gs:
	if l3 != 0 {
		goto b3
	}
	wZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[37])))
	if e != l4 {
		goto gt
	}
	dx = 1
ae:
	md = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < md {
		goto b4
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = me
	if me != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b4:
	if dx != 0 {
		goto E
	}
	eL = 0
	b8 = Fn543(m, l1, 2, eL)
	a = m.M
	if b8 != 0 {
		goto gu
	}
	dB = eL
	dC = 676
	goto ad
b5:
	nn = e
	no = 671
	np = ne
	goto b0
af:
	cb = 0
	cE = l2
	cF = eS
	cG = cb
	cH = eT
	cI = cb
	cJ = eU
	cK = cb
	cL = cb
	cM = cb
	cN = f
	cO = u
	goto q
F:
	dA = 0
	rw = l1
	rx = l2
	ry = dA
	rz = dy
	rA = dz
	rB = dA
	rC = f
	rD = u
	rE = dA
	rF = dA
	goto ay
gu:
	xv = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+84))
	mB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mB {
		goto b6
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mC
	if mC != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b6:
	if xw&16777216 == 0 {
		goto gv
	}
	xx = m.G31
	if f == xx {
		goto b7
	}
	xy = m.G30
	if f == xy {
		goto b7
	}
	xz = m.G5
	if f != xz {
		goto gw
	}
b7:
	xA = m.G31
	mK = base.B2i32(f == xA)
gx:
	if mK == 0 {
		goto gy
	}
	mL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mL {
		Z = f
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mL + 1
	Z = f
n:
	xJ = m.G17
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = xJ
	mO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mO
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	br = Fn404(m, xL, c+24, -2147483646)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mP {
		goto b8
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mQ
	if mQ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b8:
	if br == 0 {
		nd = mO
		goto b9
	}
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[6])))
	aL = m.Env.PyUnicode_Join(m, xN, br)
	a = m.M
	if aL != 0 {
		goto gz
	}
	eS = br
	eT = 0
	eU = 678
	goto af
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	xc = m.G17
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = xc
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mh
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[38])))
	bq = Fn404(m, xe, c+24, -2147483646)
	a = m.M
	if bq != 0 {
		goto gA
	}
	dB = mh
	dC = 673
	goto ad
b3:
	mf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mf {
		goto E
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mg
	if mg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto E
gi:
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[37])))
	wY = m.G5
	dx = base.B2i32(wX == wY)
	goto ae
gj:
	lY = 0
	wV = m.Env.PyObject_RichCompare(m, e, lR, int32(2))
	a = m.M
	lZ = Fn428(m, wV)
	a = m.M
	if lY <= lZ {
		l3 = lZ
		goto gs
	}
	ne = lY
	goto b5
gm:
	if eJ == 0 {
		goto gB
	}
	if b4&64 != 0 {
		goto gC
	}
	lV = 28
gD:
	lW = e + lV
gE:
	wU = *(*int32)(unsafe.Add(a, uint32(lW)))
	b5 = wU
	goto D
gn:
	wR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(wR))))
	b5 = wS
	goto D
gl:
	if eJ == 0 {
		goto gF
	}
	if b4&64 != 0 {
		goto gG
	}
	lU = 28
gH:
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(e+lU))))
	b5 = wO
	goto D
gp:
	lT = 20
	goto gq
gF:
	wP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(wP))))
	b5 = wQ
	goto D
gG:
	lU = 20
	goto gH
gB:
	wT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lW = wT
	goto gE
gC:
	lV = 20
	goto gD
gt:
	w0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w1 = m.G17
	if w0 != w1 {
		goto gI
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w2 != 1 {
		goto gJ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eK = b6 & 32
	l5 = int32(uint32(b6)>>2) & 7
	if l5 == 1 {
		goto gK
	}
	if l5 != 2 {
		goto gL
	}
	if eK == 0 {
		goto gM
	}
	if b6&64 != 0 {
		goto gN
	}
	l6 = 28
gO:
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(e+l6))))
	b7 = w3
G:
	if b7 == 78 {
		ma = 1
		goto gP
	}
gJ:
	ma = 0
gP:
	dx = ma
	goto ae
gI:
	mb = 0
	xb = m.Env.PyObject_RichCompare(m, e, l4, int32(2))
	a = m.M
	mc = Fn428(m, xb)
	a = m.M
	if mc < mb {
		ne = mb
		goto b5
	}
	dx = mc
	goto ae
gL:
	if eK == 0 {
		goto gQ
	}
	if b6&64 != 0 {
		goto gR
	}
	l8 = 28
gS:
	l9 = e + l8
gT:
	xa = *(*int32)(unsafe.Add(a, uint32(l9)))
	b7 = xa
	goto G
gM:
	w7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w8 = int32(*(*uint16)(unsafe.Add(a, uint32(w7))))
	b7 = w8
	goto G
gK:
	if eK == 0 {
		goto gU
	}
	if b6&64 != 0 {
		goto gV
	}
	l7 = 28
gW:
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+l7))))
	b7 = w4
	goto G
gN:
	l6 = 20
	goto gO
gU:
	w5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(w5))))
	b7 = w6
	goto G
gV:
	l7 = 20
	goto gW
gQ:
	w9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l9 = w9
	goto gT
gR:
	l8 = 20
	goto gS
gA:
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[6])))
	aJ = m.Env.PyUnicode_Join(m, xg, bq)
	a = m.M
	if aJ == 0 {
		nl = bq
		nm = 673
		goto b1
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mi {
		goto ca
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mj
	if mj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ca:
	xh = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[21])))
	xi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xi)+76))
	if ml == 0 {
		goto gX
	}
	xj = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, b, mk, aJ)
	a = m.M
	mm = xj
gY:
	mn = 0
	if mn <= mm {
		goto gZ
	}
	eS = aJ
	eT = mn
	eU = 673
	goto af
gX:
	xk = m.Env.PyObject_SetAttr(m, b, mk, aJ)
	a = m.M
	mm = xk
	goto gY
gZ:
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mo {
		goto cb
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mp
	if mp != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cb:
	mq = 0
	aK = Fn543(m, l1, 2, mq)
	a = m.M
	if aK == 0 {
		dy = 674
		dz = mq
		goto F
	}
	xl = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[23])))
	xm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(xm)+76))
	if ms == 0 {
		goto g0
	}
	xn = m.T0[ms].(func(*base.Module, int32, int32, int32) int32)(m, b, mr, aK)
	a = m.M
	mt = xn
g1:
	mu = 0
	if mu <= mt {
		goto g2
	}
	eS = aK
	eT = mu
	eU = 674
	goto af
g0:
	xo = m.Env.PyObject_SetAttr(m, b, mr, aK)
	a = m.M
	mt = xo
	goto g1
g2:
	mv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mv {
		goto cc
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mw
	if mw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cc:
	xp = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[20])))
	xq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	my = *(*int32)(unsafe.Add(a, uint32(xq)+76))
	if my == 0 {
		goto g3
	}
	xr = m.G31
	xs = m.T0[my].(func(*base.Module, int32, int32, int32) int32)(m, b, mx, xr)
	a = m.M
	mz = xs
g4:
	mA = 0
	if mA <= mz {
		eY = f
		eZ = u
		goto Z
	}
	dy = 675
	dz = mA
	goto F
g3:
	xt = m.G31
	xu = m.Env.PyObject_SetAttr(m, b, mx, xt)
	a = m.M
	mz = xu
	goto g4
ag:
	mJ = 0
	ng = mJ
	nh = mJ
	ni = eO
	nj = eP
	goto gg
gv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eM
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = xC
	mF = 682
	xD = m.G25
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	b9 = Fn404(m, xE, c+24, -2147483647)
	a = m.M
	if b9 == eM {
		eO = mF
		eP = eM
		goto ag
	}
	eN = 0
	Fn406(m, b9, eN, eN)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mG {
		eO = mF
		eP = eN
		goto ag
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mH
	mI = 682
	L = 0
	if mH == L {
		q5 = l2
		q6 = L
		q7 = b9
		q8 = L
		q9 = mI
		ra = L
		rb = L
		rc = L
		rd = f
		re = u
		goto cK
	}
	c0 = b
	c1 = l1
	c2 = l2
	c3 = c
	c4 = L
	c5 = L
	c6 = mI
	c7 = L
	c8 = f
	c9 = u
	da = L
	db = L
	goto r
gw:
	mD = 0
	mE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if mD <= mE {
		mK = mE
		goto gx
	}
	eO = 678
	eP = mD
	goto ag
b9:
	dB = nd
	dC = 678
	goto ad
gy:
	P = m.Env.PyList_New(m, int32(1))
	a = m.M
	if P == 0 {
		nd = eL
		goto b9
	}
	xF = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[12])))
	mM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < mM {
		mN = eQ
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = mM + 1
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[12])))
	mN = xH
g5:
	xI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(xI))) = mN
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		Z = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ca + 1
	if ca == 1073741823 {
		Z = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		Z = P
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Z = P
	goto n
gz:
	mR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mR {
		goto cd
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mS
	if mS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cd:
	xO = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[21])))
	xP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(xP)+76))
	if mU == 0 {
		goto g6
	}
	xQ = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, b, mT, aL)
	a = m.M
	mV = xQ
g7:
	mW = 0
	if mW <= mV {
		goto g8
	}
	na = mW
	nb = 678
	nc = aL
g9:
	eR = 0
	bw = l1
	bx = l2
	by = eR
	bz = na
	bA = nb
	av = nc
	bB = f
	bC = u
	bD = eR
	bE = eR
	goto g
g6:
	xR = m.Env.PyObject_SetAttr(m, b, mT, aL)
	a = m.M
	mV = xR
	goto g7
g8:
	mX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mX {
		goto ce
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mY
	if mY != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ce:
	mZ = 0
	aM = Fn543(m, l1, 2, mZ)
	a = m.M
	if aM == 0 {
		dy = 679
		dz = mZ
		goto F
	}
	xS = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[23])))
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(xT)+76))
	if m1 == 0 {
		goto ha
	}
	xU = m.T0[m1].(func(*base.Module, int32, int32, int32) int32)(m, b, m0, aM)
	a = m.M
	m2 = xU
hb:
	m3 = 0
	if m3 <= m2 {
		goto hc
	}
	na = m3
	nb = 679
	nc = aM
	goto g9
ha:
	xV = m.Env.PyObject_SetAttr(m, b, m0, aM)
	a = m.M
	m2 = xV
	goto hb
hc:
	m4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < m4 {
		goto cf
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = m5
	if m5 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cf:
	xW = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[20])))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(xX)+76))
	if m7 == 0 {
		goto hd
	}
	xY = m.G30
	xZ = m.T0[m7].(func(*base.Module, int32, int32, int32) int32)(m, b, m6, xY)
	a = m.M
	m8 = xZ
he:
	m9 = 0
	if m9 <= m8 {
		eY = f
		eZ = u
		goto Z
	}
	dy = 680
	dz = m9
	goto F
hd:
	x0 = m.G30
	x1 = m.Env.PyObject_SetAttr(m, b, m6, x0)
	a = m.M
	m8 = x1
	goto he
ac:
	goto ge
bY:
	yb = Fn605(m, f, aa)
	a = m.M
	if yb != -1 {
		au = eV
		u = aa
		goto bU
	}
	nB = 666
	goto bX
gb:
	if ny == 0 {
		au = eV
		u = aa
		goto bU
	}
	goto bY
dF:
	yg = *(*int32)(unsafe.Add(a, uint32(bu)))
	dF = nO
	e2 = yg
	e3 = bu
	goto bc
dD:
	yk = m.Env.PyObject_SetAttr(m, b, nR, ab)
	a = m.M
	nT = yk
	goto dE
dA:
	yp = m.G30
	yq = m.Env.PyObject_SetAttr(m, b, nX, yp)
	a = m.M
	nZ = yq
	goto dB
dC:
	n1 = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n2 {
		dG = n1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n2 + 1
	dG = n1
	goto w
aR:
	og = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < og {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = og + 1
hf:
	oh = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	oi = 0
	v = m.Env.PyObject_VectorcallMethod(m, yA, c+20, int32(-2147483646), oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oj {
		goto cg
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ok
	if ok != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cg:
	if v != 0 {
		goto hg
	}
	h = l1
	i = l2
	j = d
	k = 591
	l = oi
	goto a
cT:
	yw = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[12])))
	if dN == 0 {
		goto hh
	}
	yx = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, b, dM, od)
	a = m.M
	oe = yx
hi:
	of = 0
	if of <= oe {
		goto aR
	}
	h = l1
	i = l2
	j = d
	k = 590
	l = of
	goto a
cU:
	yv = m.Env.PyObject_SetAttr(m, b, dM, oa)
	a = m.M
	ob = yv
	goto cV
hh:
	yy = m.Env.PyObject_SetAttr(m, b, dM, od)
	a = m.M
	oe = yy
	goto hi
hg:
	yB = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == yB {
		goto cQ
	}
	if 1073741823 < dO {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dO + 1
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ol = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yC
	om = 0
	yD = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[8])))
	q = m.Env.PyObject_VectorcallMethod(m, yD, c+20, int32(-2147483646), om)
	a = m.M
	Fn373(m, d)
	a = m.M
	if q == 0 {
		dY = l1
		dZ = l2
		d0 = d
		d1 = 594
		d2 = v
		d3 = om
		goto s
	}
	yE = m.G31
	if q == yE {
		goto ch
	}
	yF = m.G30
	if q == yF {
		goto ch
	}
	yG = m.G5
	if q != yG {
		goto hk
	}
ch:
	yH = m.G31
	ps = base.B2i32(q == yH)
	goto aO
hk:
	on = 0
	oo = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if on <= oo {
		ps = oo
		goto aO
	}
	e7 = l1
	e8 = l2
	e9 = d
	fa = v
	fb = 594
	fc = q
	fd = on
	goto R
cS:
	yL = m.G5
	if g == yL {
		goto hl
	}
	yM = m.G31
	if g == yM {
		goto hm
	}
	yN = m.G30
	if g != yN {
		goto hn
	}
hm:
	yO = m.G31
	oH = base.B2i32(g == yO)
ho:
	if oH == 0 {
		goto hp
	}
	oI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oI {
		D = g
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = oI + 1
	D = g
ah:
	y1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y2 = m.G36
	if y1 != y2 {
		goto hq
	}
	oK = *(*int32)(unsafe.Add(a, uint32(D)))
	if oK <= 1073741823 {
		goto hr
	}
	E = D
ai:
	y5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	y6 = m.G17
	if y5 != y6 {
		goto hs
	}
	oP = *(*int32)(unsafe.Add(a, uint32(E)))
	if oP <= 1073741823 {
		goto ht
	}
	af = E
ci:
	oU = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	oV = 0
	Q = m.Env.PyObject_VectorcallMethod(m, za, c+20, int32(-2147483646), oV)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oW {
		goto aj
	}
	fj = oW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		oY = fj
		goto hu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oX {
		goto aj
	}
	oY = oX
hu:
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oZ
	if oZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	zb = m.G5
	if Q == 0 {
		pq = zb
		pr = oV
		goto cj
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zc = m.G17
	if o0 == zc {
		goto ck
	}
	zd = m.G5
	if Q == zd {
		goto ck
	}
	o1 = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(o0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = o1 + 24846
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ze
	zf = m.G10
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_Format(m, zg, o1+24481, c)
	a = m.M
	o2 = 0
	zi = m.G5
	ci = l2
	cj = d
	ck = Q
	cl = 603
	cm = g
	cn = o2
	co = zi
	cp = o2
	goto j
cj:
	aw = l1
	ax = l2
	ay = d
	az = 603
	aA = pq
	aB = g
	aC = 0
	aD = pr
	goto e
ak:
	zG = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[20])))
	zH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	po = *(*int32)(unsafe.Add(a, uint32(zH)+76))
	if po == 0 {
		goto hv
	}
	zI = m.G31
	zJ = m.T0[po].(func(*base.Module, int32, int32, int32) int32)(m, b, pn, zI)
	a = m.M
	pp = zJ
hw:
	fk = 0
	zM = m.G5
	if pp < fk {
		goto hx
	}
	qd = g
	qe = 0
	qf = fk
	goto aN
hl:
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[25])))
	ov = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[21])))
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(yQ)+76))
	if ow == 0 {
		goto hy
	}
	yR = m.T0[ow].(func(*base.Module, int32, int32, int32) int32)(m, b, ov, ou)
	a = m.M
	ox = yR
hz:
	oy = 0
	yT = m.G5
	if oy <= ox {
		goto hA
	}
	oF = 610
	ff = yT
	oG = oy
hB:
	aw = l1
	ax = l2
	ay = d
	az = oF
	aA = ff
	aB = ff
	aC = 0
	aD = oG
	goto e
hn:
	or = 0
	os = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	yP = m.G5
	if or <= os {
		oH = os
		goto ho
	}
	pq = yP
	pr = or
	goto cj
hy:
	yS = m.Env.PyObject_SetAttr(m, b, ov, ou)
	a = m.M
	ox = yS
	goto hz
hA:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[30])))
	oB = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[23])))
	yU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(yU)+76))
	if oC == 0 {
		goto hC
	}
	yV = m.T0[oC].(func(*base.Module, int32, int32, int32) int32)(m, b, oB, oA)
	a = m.M
	oD = yV
hD:
	oE = 0
	yX = m.G5
	if oE <= oD {
		goto ak
	}
	oF = 611
	ff = yX
	oG = oE
	goto hB
hC:
	yW = m.Env.PyObject_SetAttr(m, b, oB, oA)
	a = m.M
	oD = yW
	goto hD
hp:
	yY = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[25])))
	oJ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < oJ {
		D = fg
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = oJ + 1
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[25])))
	D = y0
	goto ah
cl:
	if 1073741823 < fh {
		E = dP
		goto ai
	}
	oO = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oO
	if oO != 0 {
		E = dP
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = dP
	goto ai
hq:
	y3 = m.G5
	oM = m.Env.PyNumber_Long(m, D)
	a = m.M
	if oM != 0 {
		goto hE
	}
	oN = 0
	qJ = D
	qK = d
	qL = y3
	qM = 603
	qN = oN
	qO = oN
	qP = g
	goto aD
hr:
	oL = oK + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = oL
	fh = oL
	dP = D
	goto cl
hE:
	y4 = *(*int32)(unsafe.Add(a, uint32(D)))
	fh = y4
	dP = oM
	goto cl
cm:
	if 1073741823 < fi {
		goto cn
	}
	oS = fi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oS
	if oS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cn:
	oT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oT {
		af = ch
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = oT + 1
	af = ch
	goto ci
hs:
	y7 = m.G5
	oR = m.Env.PyObject_Str(m, E)
	a = m.M
	if oR != 0 {
		goto hF
	}
	cg = 0
	cP = l2
	cQ = d
	cR = cg
	cS = y7
	cT = E
	cU = 603
	cV = cg
	cW = cg
	cX = g
	cY = cg
	cZ = cg
	goto au
ht:
	oQ = oP + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = oQ
	ch = E
	fi = oQ
	goto cm
hF:
	y8 = *(*int32)(unsafe.Add(a, uint32(E)))
	ch = oR
	fi = y8
	goto cm
ck:
	zj = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[21])))
	zk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(zk)+76))
	if o4 == 0 {
		goto hG
	}
	zl = m.T0[o4].(func(*base.Module, int32, int32, int32) int32)(m, b, o3, Q)
	a = m.M
	o5 = zl
hH:
	o6 = 0
	zn = m.G5
	if o6 <= o5 {
		goto hI
	}
	ci = l2
	cj = d
	ck = Q
	cl = 603
	cm = g
	cn = o6
	co = zn
	cp = 0
	goto j
hG:
	zm = m.Env.PyObject_SetAttr(m, b, o3, Q)
	a = m.M
	o5 = zm
	goto hH
hI:
	o7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o7 {
		goto co
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = o8
	if o8 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
co:
	o9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o9 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o9 + 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	pa = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = zo
	pb = 0
	zp = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[8])))
	R = m.Env.PyObject_VectorcallMethod(m, zp, c+20, int32(-2147483646), pb)
	a = m.M
	Fn373(m, d)
	a = m.M
	zq = m.G5
	if R == 0 {
		aw = l1
		ax = l2
		ay = d
		az = 604
		aA = zq
		aB = g
		aC = 0
		aD = pb
		goto e
	}
	zr = m.G31
	if R == zr {
		goto cp
	}
	zs = m.G30
	if R == zs {
		goto cp
	}
	zt = m.G5
	if R != zt {
		goto hK
	}
cp:
	zu = m.G31
	pe = base.B2i32(R == zu)
hL:
	pf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pf {
		goto cq
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pg
	if pg != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cq:
	zw = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[23])))
	zx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(zx)+76))
	if pe == 0 {
		goto hM
	}
	zy = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[37])))
	if dR == 0 {
		goto hN
	}
	zz = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, b, dQ, ph)
	a = m.M
	pi = zz
hO:
	pj = 0
	zB = m.G5
	if pj <= pi {
		goto ak
	}
	aw = l1
	ax = l2
	ay = d
	az = 605
	aA = zB
	aB = g
	aC = 0
	aD = pj
	goto e
hK:
	pc = 0
	pd = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	zv = m.G5
	if pc <= pd {
		pe = pd
		goto hL
	}
	ci = l2
	cj = d
	ck = R
	cl = 604
	cm = g
	cn = pc
	co = zv
	cp = 0
	goto j
hM:
	zC = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[36])))
	if dR == 0 {
		goto hP
	}
	zD = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, b, dQ, pk)
	a = m.M
	pl = zD
hQ:
	pm = 0
	zF = m.G5
	if pm <= pl {
		goto ak
	}
	aw = l1
	ax = l2
	ay = d
	az = 607
	aA = zF
	aB = g
	aC = 0
	aD = pm
	goto e
hN:
	zA = m.Env.PyObject_SetAttr(m, b, dQ, ph)
	a = m.M
	pi = zA
	goto hO
hP:
	zE = m.Env.PyObject_SetAttr(m, b, dQ, pk)
	a = m.M
	pl = zE
	goto hQ
hv:
	zK = m.G31
	zL = m.Env.PyObject_SetAttr(m, b, pn, zK)
	a = m.M
	pp = zL
	goto hw
hx:
	aw = l1
	ax = l2
	ay = d
	az = 612
	aA = zM
	aB = g
	aC = 0
	aD = fk
	goto e
cN:
	if 1073741823 < aN {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	if aN == 1073741823 {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		r = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = q
	goto k
cP:
	zS = m.G31
	if s == zS {
		goto cr
	}
	zT = m.G30
	if s == zT {
		goto cr
	}
	zU = m.G5
	if s != zU {
		goto hR
	}
cr:
	zV = m.G31
	pB = base.B2i32(s == zV)
hS:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if pB != 0 {
		goto hT
	}
	if 1073741823 < aO {
		goto cs
	}
	pC = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pC
	if pC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cs:
	zW = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[25])))
	pD = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pD {
		w = fm
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pD + 1
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[25])))
	w = zY
o:
	zZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	z0 = m.G36
	if zZ != z0 {
		goto hU
	}
	pE = *(*int32)(unsafe.Add(a, uint32(w)))
	if pE <= 1073741823 {
		goto hV
	}
	N = w
al:
	pI = 0
	O = Fn595(m, v, r, pI)
	a = m.M
	if O != 0 {
		goto hW
	}
	dV = 596
	dW = pI
	goto t
hR:
	py = 0
	pz = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if py <= pz {
		pB = pz
		goto hS
	}
	pA = 0
	bw = l1
	bx = l2
	by = d
	bz = v
	bA = 595
	av = s
	bB = pA
	bC = pA
	bD = py
	bE = r
	goto g
hT:
	if 1073741823 < aO {
		w = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	if aO == 1073741823 {
		w = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		w = s
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	w = s
	goto o
ct:
	if 1073741823 < fn {
		N = dS
		goto al
	}
	pH = fn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pH
	if pH != 0 {
		N = dS
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	N = dS
	goto al
hU:
	pG = m.Env.PyNumber_Long(m, w)
	a = m.M
	if pG != 0 {
		goto hX
	}
	qs = l2
	qt = d
	qu = w
	qv = 595
	qw = r
	qx = v
	goto aK
hV:
	pF = pE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pF
	fn = pF
	dS = w
	goto ct
hX:
	z1 = *(*int32)(unsafe.Add(a, uint32(w)))
	fn = z1
	dS = pG
	goto ct
hW:
	z2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z3 = m.G36
	if z2 != z3 {
		goto hY
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if pJ <= 1073741823 {
		goto hZ
	}
	F = O
am:
	z5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	z6 = m.G17
	if z5 != z6 {
		goto h0
	}
	pO = *(*int32)(unsafe.Add(a, uint32(F)))
	if pO <= 1073741823 {
		goto h1
	}
	ag = F
an:
	z8 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[21])))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(z9)+76))
	if pT == 0 {
		goto h2
	}
	Aa = m.T0[pT].(func(*base.Module, int32, int32, int32) int32)(m, b, pS, ag)
	a = m.M
	pU = Aa
h3:
	pV = 0
	if pV <= pU {
		goto h4
	}
	bw = l1
	bx = l2
	by = d
	bz = v
	bA = 596
	av = ag
	bB = pV
	bC = 0
	bD = N
	bE = r
	goto g
cu:
	if 1073741823 < fo {
		F = dT
		goto am
	}
	pN = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pN
	if pN != 0 {
		F = dT
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = dT
	goto am
hY:
	pL = m.Env.PyNumber_Long(m, O)
	a = m.M
	if pL != 0 {
		goto h5
	}
	pM = 0
	bw = l1
	bx = l2
	by = d
	bz = v
	bA = 596
	av = O
	bB = pM
	bC = pM
	bD = N
	bE = r
	goto g
hZ:
	pK = pJ + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = pK
	dT = O
	fo = pK
	goto cu
h5:
	z4 = *(*int32)(unsafe.Add(a, uint32(O)))
	dT = pL
	fo = z4
	goto cu
cv:
	if 1073741823 < fp {
		ag = dU
		goto an
	}
	pR = fp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pR
	if pR != 0 {
		ag = dU
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ag = dU
	goto an
h0:
	pQ = m.Env.PyObject_Str(m, F)
	a = m.M
	if pQ != 0 {
		goto h6
	}
	qy = l2
	qz = d
	qA = F
	qB = 596
	qC = r
	qD = v
	qE = N
	goto aJ
h1:
	pP = pO + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = pP
	dU = F
	fp = pP
	goto cv
h6:
	z7 = *(*int32)(unsafe.Add(a, uint32(F)))
	dU = pQ
	fp = z7
	goto cv
h2:
	Ab = m.Env.PyObject_SetAttr(m, b, pS, ag)
	a = m.M
	pU = Ab
	goto h3
h4:
	pW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pW {
		goto cw
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pX
	if pX != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cw:
	pY = 597
	pZ = 0
	p0 = m.Env.PyObject_Size(m, r)
	a = m.M
	if p0 == -1 {
		dV = pY
		dW = pZ
		goto t
	}
	bv = m.Env.PyLong_FromSsize_t(m, p0)
	a = m.M
	if bv == 0 {
		dV = pY
		dW = pZ
		goto t
	}
	aP = Fn596(m, N, bv)
	a = m.M
	if aP == 0 {
		p1 = 0
		bw = l1
		bx = l2
		by = d
		bz = v
		bA = 597
		av = bv
		bB = p1
		bC = p1
		bD = N
		bE = r
		goto g
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < p2 {
		goto cx
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = p3
	if p3 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cx:
	Ac = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[23])))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(Ad)+76))
	if p5 == 0 {
		goto h7
	}
	Ae = m.T0[p5].(func(*base.Module, int32, int32, int32) int32)(m, b, p4, aP)
	a = m.M
	p6 = Ae
h8:
	p7 = 0
	if p7 <= p6 {
		goto h9
	}
	ci = l2
	cj = d
	ck = aP
	cl = 597
	cm = p7
	cn = r
	co = v
	cp = N
	goto j
h7:
	Af = m.Env.PyObject_SetAttr(m, b, p4, aP)
	a = m.M
	p6 = Af
	goto h8
h9:
	p8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p8 {
		goto cy
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p9
	if p9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cy:
	Ag = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[20])))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(Ah)+76))
	if qb == 0 {
		goto ia
	}
	Ai = m.G30
	Aj = m.T0[qb].(func(*base.Module, int32, int32, int32) int32)(m, b, qa, Ai)
	a = m.M
	qc = Aj
ib:
	fq = 0
	if qc < fq {
		goto ic
	}
	qd = fq
	qe = N
	qf = r
	goto aN
ia:
	Ak = m.G30
	Al = m.Env.PyObject_SetAttr(m, b, qa, Ak)
	a = m.M
	qc = Al
	goto ib
ic:
	dV = 598
	dW = fq
	goto t
cL:
	cE = fs
	cF = ft
	cG = fu
	cH = fy
	cI = 0
	cJ = fv
	cK = fx
	cL = fB
	cM = fw
	cN = fz
	cO = fA
	goto q
}
func Fn6186(m *base.Module, l0 int32) int32 {
	a := m.M
	var oT, u, oU, ev, oV, oW, oX, ew, ex, cS, dg, ey, ez, eA, eB, eC int32
	var eD, dh, oY, oZ, o0, o1, di, eE, dj, eF, o2, eG, dk, o3, eH, o4 int32
	var eI, eJ, eK, eL, eM, eN, eO, dl, ae, bT, eP, eQ, dm, o5, o6, bv int32
	var cT, bf, o7, o8, eR, eS, o9, eT, eU, dn, bU, pa, pb, do, cU, dp int32
	var dq, cV, cW, dr, ds, cX, dt, pc, pd, eV, eW, cY, pe, cZ, eX, eY int32
	var pf, eZ, e0, du, c0, e1, e2, e3, dv, dw, e4, e5, e6, e7, e8, dx int32
	var e9, pg, ph, pi, fa, c1, pj, fb, fc, pk, fd, pl, pm, fe, bV, ff int32
	var fg, fh, fi, pn, po, dy, pp, pq, pr, fj, fk, fl, ps, pt, pu, pv int32
	var dz, pw, px, py, pz, dA, pA, pB, fm, pC, pD, pE, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, al, dB, pR, pS, pT, pU, dC, pV int32
	var pW, bw, fn, pX, pY, pZ, fo, fp, dD, p0, p1, bx, fq, p2, p3, p4 int32
	var fr, fs, dE, p5, p6, by, ft, p7, p8, p9, fu, fv, dF, qa, qb, bz int32
	var fw, qc, qd, qe, fx, fy, dG, qf, qg, bA, fz, qh, qi, qj, fA, fB int32
	var c2, qk, ql, bB, fC, qm, qn, qo, fD, fE, fF, qp, qq, bg, fG, qr int32
	var fH, bC, fI, qs, qt, qu, fJ, fK, fL, fM, fN, qv, fO, qw, fP, qx int32
	var fQ, qy, fR, qz, fS, qA, fT, qB, fU, qC, fV, qD, fW, qE, fX, qF int32
	var fY, qG, fZ, qH, f0, qI, f1, qJ, f2, qK, f3, qL, f4, qM, G, bD int32
	var qN, qO, bE, f5, f6, qP, qQ, qR, f7, f8, qS, qT, bF, f9, ga, qU int32
	var qV, qW, gb, gc, qX, qY, bG, gd, ge, qZ, q0, q1, gf, gg, q2, q3 int32
	var bH, gh, gi, q4, q5, q6, gj, gk, q7, q8, bI, gl, gm, q9, ra, rb int32
	var gn, gp, gq, gr, rc, rd, re, gs, gt, rf, rg, aF, rh, gu, ri, gv int32
	var rj, rk, bJ, gw, gx, gy, rl, rm, bK, gz, gA, bW, gB, rn, ro, rp int32
	var gC, gD, rq, rr, Y, gE, c3, aj, gF, gG, aq, dH, gH, rs, rt, aG int32
	var gI, ru, rv, gJ, gK, rw, rx, bh, ry, gL, gM, rz, rA, rB, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, rC, rD, bL, gY, dI, Z, gZ int32
	var g0, g1, af, g2, g3, am, dJ, g4, rE, rF, ar, g5, rG, rH, g6, g7 int32
	var g8, rI, rJ, bi, rK, g9, ha, rL, rM, rN, hb, hc, hd, he, hf, hg int32
	var hh, hi, rO, rP, bM, dK, hj, rQ, rR, rS, hk, hl, rT, rU, bN, U int32
	var hm, hn, ho, ag, hp, hq, hr, bX, dL, an, dM, hs, rV, rW, as, ht int32
	var rX, rY, hu, hv, rZ, r0, bj, r1, hw, hx, r2, r3, r4, hy, hz, hA int32
	var hB, hC, hD, hE, hF, r5, r6, H, bY, dN, S, dO, hG, r7, r8, v int32
	var r9, hH, hI, sa, sb, hJ, bZ, sc, sd, se, sf, aH, sg, sh, si, sj int32
	var hK, sk, sl, hL, hM, hN, hO, hP, b0, sm, sn, so, sp, aI, sq, sr int32
	var ss, st, hQ, su, sv, hR, hS, hT, hU, hV, b1, sw, sx, sy, sz, aJ int32
	var sA, sB, sC, sD, hW, sE, sF, hX, hY, hZ, h0, h1, b2, sG, sH, sI int32
	var sJ, aK, sK, sL, sM, sN, h2, sO, sP, h3, h4, h5, h6, sQ, sR, bk int32
	var sS, h7, h8, sT, sU, sV, h9, ia, ib, ic, id, ie, ig, ih, sW, sX int32
	var bO, ii, dP, V, ij, ik, il, I, im, in, io, T, c4, dQ, ip, sY int32
	var sZ, w, iq, s0, s1, ir, is, it, b3, s2, s3, s4, s5, aL, s6, s7 int32
	var s8, s9, iu, ta, tb, iv, iw, ix, iy, iz, b4, tc, td, te, tf, aM int32
	var tg, th, ti, tj, iA, tk, tl, iB, iC, iD, iE, iF, b5, tm, tn, to int32
	var tp, aN, tq, tr, ts, tt, iG, tu, tv, iH, iI, iJ, iK, iL, b6, tw int32
	var tx, ty, tz, aO, tA, tB, tC, tD, iM, tE, tF, iN, iO, iP, iQ, tG int32
	var tH, bl, iR, tI, iS, iT, tJ, tK, tL, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, tM, tN, bP, aa, i2, i3, i4, c5, P, i5, i6, i7, dR, W, dS int32
	var i8, tO, tP, z, i9, tQ, tR, ja, jb, jc, ad, jd, dT, b7, tS, tT int32
	var tU, tV, at, tW, tX, tY, tZ, t0, je, t1, t2, jf, jg, jh, ji, dU int32
	var b8, t3, t4, t5, t6, au, t7, t8, t9, ua, ub, jj, uc, ud, jk, jl int32
	var jm, jn, dV, b9, ue, uf, ug, uh, av, ui, uj, uk, ul, um, jo, un int32
	var uo, jp, jq, jr, up, uq, aP, ur, js, jt, ju, us, ut, uu, jv, jw int32
	var jx, jy, jz, jA, jB, jC, uv, uw, bQ, jD, dW, ab, jE, jF, jG, A int32
	var jH, jI, J, c6, dX, jJ, ux, uy, t, uz, uA, jK, jL, Q, ca, uB int32
	var uC, uD, uE, aw, uF, uG, uH, uI, uJ, jM, uK, uL, jN, jO, jP, cb int32
	var uM, uN, uO, uP, aQ, uQ, uR, uS, uT, jQ, uU, uV, jR, jS, jT, cc int32
	var uW, uX, uY, uZ, ax, u0, u1, u2, u3, u4, jU, u5, u6, jV, jW, jX int32
	var cd, u7, u8, u9, va, ay, vb, vc, vd, ve, vf, jY, vg, vh, jZ, j0 int32
	var j1, ce, vi, vj, vk, vl, az, vm, vn, vo, vp, vq, j2, vr, vs, j3 int32
	var j4, j5, vt, vu, aR, vv, j6, j7, j8, j9, vw, vx, vy, ka, kb, kc int32
	var kd, ke, kf, kg, kh, vz, vA, R, ac, ki, dY, dZ, kj, vB, vC, B int32
	var vD, kk, kl, vE, vF, km, cf, vG, vH, vI, vJ, aS, vK, vL, vM, vN int32
	var kn, vO, vP, ko, kp, kq, kr, ks, cg, vQ, vR, vS, vT, aT, vU, vV int32
	var vW, vX, kt, vY, vZ, ku, kv, kw, kx, ky, ch, v0, v1, v2, v3, aU int32
	var v4, v5, v6, v7, kz, v8, v9, kA, kB, kC, kD, wa, wb, bm, wc, kE int32
	var kF, wd, we, wf, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ci, wg, wh int32
	var wi, wj, bn, wk, kP, wl, wm, wn, kQ, kR, kS, cj, wo, wp, wq, wr int32
	var bo, ws, kT, wt, wu, wv, kU, kV, ck, ww, wx, wy, wz, aV, wA, wB int32
	var d0, kW, d1, kX, wC, wD, wE, kY, kZ, wF, wG, aW, wH, k0, wI, k1 int32
	var wJ, wK, bp, k2, k3, wL, wM, bR, k4, k5, k6, k7, wN, wO, wP, k8 int32
	var k9, d2, cl, wQ, wR, wS, wT, ak, wU, wV, wW, la, d3, wX, wY, lb int32
	var wZ, w0, lc, ld, w1, w2, w3, le, lf, cm, w4, w5, w6, w7, aX, w8 int32
	var w9, d4, lg, d5, lh, xa, xb, xc, li, lj, xd, xe, q, r, d6, d7 int32
	var lk, xf, xg, b, xh, ll, lm, xi, xj, ln, cn, xk, xl, xm, xn, aY int32
	var xo, xp, xq, xr, lo, xs, xt, lp, lq, lr, ls, lt, co, xu, xv, xw int32
	var xx, aZ, xy, xz, xA, xB, lu, xC, xD, lv, lw, lx, ly, lz, cp, xE int32
	var xF, xG, xH, a0, xI, xJ, xK, xL, lA, xM, xN, lB, lC, lD, lE, lF int32
	var cq, xO, xP, xQ, xR, a1, xS, xT, xU, xV, lG, xW, xX, lH, lI, lJ int32
	var lK, lL, cr, xY, xZ, x0, x1, a2, x2, x3, x4, x5, lM, x6, x7, lN int32
	var lO, lP, lQ, lR, cs, x8, x9, ya, yb, a3, yc, yd, ye, yf, lS, yg int32
	var yh, lT, lU, lV, lW, lX, ct, yi, yj, yk, yl, a4, ym, yn, yo, yp int32
	var lY, yq, yr, lZ, l1, l2, l3, l4, cu, ys, yt, yu, yv, a5, yw, yx int32
	var yy, yz, l5, yA, yB, l6, l7, l8, l9, ma, cv, yC, yD, yE, yF, a6 int32
	var yG, yH, yI, yJ, mb, yK, yL, mc, md, me, mf, mg, cw, yM, yN, yO int32
	var yP, aA, yQ, yR, d8, mh, yS, yT, yU, mi, yV, yW, mj, mk, ml, mm int32
	var mn, cx, yX, yY, yZ, y0, aB, y1, y2, d9, mo, y3, y4, y5, mp, y6 int32
	var y7, mq, mr, ms, mt, mu, cy, y8, y9, za, zb, a7, zc, zd, ze, zf int32
	var mv, zg, zh, mw, mx, my, mz, mA, cz, zi, zj, zk, zl, a8, zm, zn int32
	var zo, zp, mB, zq, zr, mC, mD, mE, mF, mG, cA, zs, zt, zu, zv, a9 int32
	var zw, zx, zy, zz, mH, zA, zB, mI, mJ, mK, mL, mM, cB, zC, zD, zE int32
	var zF, ba, zG, zH, zI, zJ, mN, zK, zL, mO, mP, mQ, mR, zM, zN, bb int32
	var zO, mS, zP, mT, zQ, zR, bq, mU, mV, br, mW, mX, zS, zT, zU, mY int32
	var zV, zW, mZ, m0, m1, m2, zX, zY, bs, zZ, m3, m4, z0, z1, z2, m5 int32
	var m6, m7, m8, m9, na, nb, nc, z3, z4, x, y, nd, ea, eb, ne, z5 int32
	var z6, s, z7, nf, ng, z8, z9, nh, cC, Aa, Ab, Ac, Ad, bc, Ae, Af int32
	var Ag, Ah, ni, Ai, Aj, nj, nk, nl, nm, ah, nn, Ak, Al, Am, An, no int32
	var np, Ao, Ap, Aq, nq, Ar, As, At, Au, cD, Av, Aw, Ax, Ay, aC, Az int32
	var cE, AA, AB, AC, nr, AD, AE, ns, nt, nu, aD, AF, AG, AH, AI, cF int32
	var AJ, AK, AL, AM, ao, AN, AO, ec, nv, cG, AP, AQ, AR, nw, AS, AT int32
	var nx, ny, nz, nA, nB, cH, AU, AV, AW, AX, bd, AY, AZ, A0, A1, nC int32
	var A2, A3, nD, nE, nF, nG, nH, cI, A4, A5, A6, A7, be, A8, A9, Ba int32
	var Bb, nI, Bc, Bd, nJ, nK, nL, nM, Be, Bf, bt, Bg, nN, nO, Bh, Bi int32
	var Bj, nP, nQ, nR, nS, nT, nU, nV, nW, Bk, Bl, X, nX, ai, nY, nZ int32
	var n0, ap, ed, n1, Bm, Bn, aE, n2, Bo, Bp, n3, n4, n5, Bq, Br, bu int32
	var ee, ef, eg, eh, n6, Bs, n7, n8, Bt, Bu, Bv, n9, oa, ob, oc, od int32
	var oe, of, og, bS, oh, Bw, Bx, By, oi, oj, ok, ol, c7, c8, c9, om int32
	var ei, ej, ek, el, em, en, eo, on, C, D, E, F, oo, op, ep, oq int32
	var or, os, ot, ou, ov, eq, ow, ox, d, c, e, f, g, h, oy, oz int32
	var k, l, n, o, p, oA, oB, cJ, cK, cL, cM, K, L, N, O, oC int32
	var oD, cN, cO, cP, da, db, dc, oE, oF, cQ, cR, dd, de, oG, oH, oI int32
	var Bz, BA, BB, er, es, oJ, oK, oL, oM, oN, i, j, BC, oO, BD, BE int32
	var et, oP, df, BF, oQ, oR, BG, BH, BI, BJ, BK, BL, oS, eu int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o2, ry, rK, r1, sg, sq, sA, sK, sS, s6, tg, tq, tA, tI, tW, tX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t7, t8, ui, uj, ur, uF, uG, uQ, u0, u1, vb, vc, vm, vn, vv, vK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wc, wk, ws, wA, wU, w8, xo, xy, xI, xS, x2, yc, ym, yw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yG, yQ, y1, zc, zm, zw, zG, zZ, Ae, Az, AN, AY, A8, Bg, Bs
	oT = m.G0
	u = oT - 256
	m.G0 = u
	oU = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[43])))
	if ev == 0 {
		goto bX
	}
	if ev != l0 {
		goto bY
	}
	eu = 0
q:
	m.G0 = u + 256
	return eu
bX:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ew {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
bZ:
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[43]))) = l0
	cS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[44]))) = cS
	dg = 0
	if cS != 0 {
		goto b0
	}
	i = dg
	j = 1
b:
	BC = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[43])))
	if oO == 0 {
		goto b1
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[44])))
	if i^1|base.B2i32(BE == 0) != 0 {
		df = oO
		goto b2
	}
	et = m.G1
	Fn6214(m, et+61865, j, et+2050)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[43])))
	if oP == 0 {
		goto g
	}
	df = oP
b2:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[43]))) = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oQ {
		goto g
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oR
	if oR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
g:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[43])))
	if BL != 0 {
		goto b3
	}
	oS = -1
b4:
	eu = oS
	goto q
bY:
	oV = m.G1
	oW = m.G6
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	m.Env.PyErr_SetString(m, oX, oV+97319)
	a = m.M
	eu = -1
	goto q
b0:
	ey = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ey {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ey + 1
b5:
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[45]))) = eA
	if eA == 0 {
		i = dg
		j = 1
		goto b
	}
	eB = m.G1
	eC = m.Env.PyImport_AddModuleRef(m, eB+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[46]))) = eC
	if eC == 0 {
		i = dg
		j = 1
		goto b
	}
	eD = 0
	dh = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[43])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[45])))
	o0 = m.Env.PyObject_SetAttrString(m, oY, dh+83040, oZ)
	a = m.M
	if !(eD <= o0) {
		i = eD
		j = 1
		goto b
	}
	o1 = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(o1)))
	if di&-65536 == 51314688 {
		goto b6
	}
	eE = 16
	*(*int32)(unsafe.Add(a, uint32(u+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(u+36))) = int32(uint32(di)>>(uint(eE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = dj + 61870
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dj + 50801
	eF = u + 48
	o2 = m.Env.PyOS_snprintf(m, eF, int32(200), dj+74492, u+eE)
	a = m.M
	eG = 1
	dk = 0
	o3 = m.Env.PyErr_WarnEx(m, dk, eF, eG)
	a = m.M
	if o3 < dk {
		i = dk
		j = eG
		goto b
	}
b6:
	eH = 0
	o4 = m.G1
	eI = m.Env.PyTuple_New(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[47]))) = eI
	if eI == 0 {
		i = eH
		j = 1
		goto b
	}
	eJ = 0
	eK = m.G1
	eL = m.Env.PyBytes_FromStringAndSize(m, eK+98896, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[48]))) = eL
	if eL == 0 {
		i = eJ
		j = 1
		goto b
	}
	eM = 0
	eN = m.G1
	eO = m.Env.PyUnicode_FromStringAndSize(m, eN+98896, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[49]))) = eO
	if eO == 0 {
		i = eM
		j = 1
		goto b
	}
	dl = 0
	ae = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5676))
	a = m.M
	if ae == dl {
		i = dl
		j = 1
		goto b
	}
	bT = ae + 16
	eP = 0
	eQ = eP
	dm = eP
b7:
	o5 = m.G1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5+424240+dm))))
	bv = eQ
	cT = o6 | 65280
	bf = dm + 1
b8:
	if cT&1 == 0 {
		goto b9
	}
	o7 = m.G1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7+424240+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bT+bv))) = uint8(o8)
	eR = 1
	cV = bv + eR
	cW = bf + eR
ca:
	if 5676 <= uint32(cV) {
		goto cb
	}
	if cT&512 == 0 {
		eQ = cV
		dm = cW
		goto b7
	}
	bv = cV
	cT = int32(uint32(cT) >> 1)
	bf = cW
	goto b8
cb:
	if cW != 3540 {
		goto cc
	}
	dr = 0
	ds = dr
	cX = dr
	dt = dr
cd:
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+423088+cX))))
	eV = pd & 127
	eW = 0
	cY = m.Env.PyUnicode_DecodeUTF8(m, bT+ds, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = cY
	if cY == eW {
		cZ = cY
		goto r
	}
	if uint32(dt) < 33 {
		cZ = cY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, u+48)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(u)+48))
	cZ = pe
r:
	if cZ != 0 {
		goto ce
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	oN = 1
cf:
	i = 0
	j = oN
	goto b
b9:
	eS = bf + 2
	o9 = m.G1
	eT = o9 + 424240 + bf
	eU = int32(*(*int8)(unsafe.Add(a, uint32(eT))))
	dn = eU & 255
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+1))))
	if eU <= -1 {
		goto cg
	}
	do = eS
	cU = bU
	dp = dn
t:
	dq = cU + 3
	if dq == 0 {
		goto ch
	}
	base.MemoryCopy(m, bT+bv, bT+(bv-(dp+cU))+-3, dq)
ch:
	cV = dq + bv
	cW = do
	goto ca
cg:
	if !(base.I32_extend8_s(bU) < 0) {
		do = eS
		cU = bU & 31
		dp = bU<<2&384 + dn
		goto t
	}
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+424240+bf+2))))
	do = bf + 3
	cU = pb
	dp = bU<<7&16256 + dn
	goto t
u:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = oL
	j = oM
	goto b
cc:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+73750)
	a = m.M
	er = 1
	es = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oJ {
		i = es
		j = er
		goto b
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = oK
	if oK != 0 {
		i = es
		j = er
		goto b
	}
	oL = es
	oM = er
	goto u
ci:
	du = eZ
	c0 = -176
cj:
	e1 = m.G1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+424064+c0+176))))
	e3 = m.Env.PyBytes_FromStringAndSize(m, bT+du, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1+821588+c0+1604))) = e3
	if e3 != 0 {
		goto ck
	}
	dv = 1
	dw = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		i = dw
		j = dv
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 == 0 {
		oL = dw
		oM = dv
		goto u
	}
	i = dw
	j = dv
	goto b
ce:
	pf = m.G1
	*(*int32)(unsafe.Add(a, uint32(pf+821588+cX+464))) = cZ
	eZ = ds + eV
	e0 = dt + 1
	if e0 != 241 {
		ds = eZ
		cX = cX + 4
		dt = e0
		goto cd
	}
	goto ci
cl:
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	dx = 464
cm:
	e9 = 1
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg+821588+dx)))
	pi = m.Env.PyObject_Hash(m, ph)
	a = m.M
	if pi == -1 {
		oN = e9
		goto cf
	}
	fa = dx + 4
	if fa != 1604 {
		dx = fa
		goto cm
	}
	c1 = 0
	pj = m.G1
	fb = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[50]))) = fb
	if fb == c1 {
		i = c1
		j = e9
		goto b
	}
	fc = 1
	pk = m.G1
	fd = m.Env.PyLong_FromLong(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[51]))) = fd
	if fd == 0 {
		i = c1
		j = fc
		goto b
	}
	pl = m.Env.PyErr_Occurred(m)
	a = m.M
	if pl != 0 {
		goto e
	}
	pm = m.G8
	*(*int32)(unsafe.Add(a, uint32(u))) = pm
	fe = 1
	bV = m.Env.PyTuple_Pack(m, fe, u)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ff = m.G1
	fg = Fn6187(m, 0, ff+710816, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[52]))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fh {
		dy = fg
		goto co
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi
	if fi != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cp:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[52])))
	dy = po
co:
	if dy != 0 {
		fj = dy
		goto w
	}
cn:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto cq
	}
	i = fe
	j = 1
	goto b
ck:
	e6 = c0 + 4
	if e6 != 0 {
		du = du + e2
		c0 = e6
		goto cj
	}
	goto cl
e:
	oI = 1
	i = oI
	j = oI
	goto b
w:
	fk = m.G1
	fl = Fn6187(m, fj, fk+710904, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[53]))) = fl
	if fl != 0 {
		goto cr
	}
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps != 0 {
		goto e
	}
cr:
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[54])))
	if pv == 0 {
		goto cs
	}
	dz = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[43])))
	px = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[55])))
	py = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[56])))
	pz = m.Env.PyObject_SetAttr(m, pw, px, py)
	a = m.M
	if pz < 0 {
		goto e
	}
cs:
	dA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dA == 0 {
		goto e
	}
	pA = m.G1
	pB = m.Env.PyDict_GetItemString(m, dA, pA+61870)
	a = m.M
	if pB != 0 {
		goto ct
	}
	fm = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[43])))
	pD = m.Env.PyDict_SetItemString(m, dA, fm+61870, pC)
	a = m.M
	if pD < 0 {
		goto e
	}
ct:
	pE = Fn6188(m)
	a = m.M
	if pE < 0 {
		goto e
	}
	pF = Fn6189(m)
	a = m.M
	if pF < 0 {
		goto e
	}
	pG = Fn6190(m)
	a = m.M
	if pG < 0 {
		goto e
	}
	pH = Fn6191(m)
	a = m.M
	if pH < 0 {
		goto e
	}
	pI = Fn6192(m)
	a = m.M
	if pI < 0 {
		goto e
	}
	pJ = Fn6193(m)
	a = m.M
	if pJ < 0 {
		goto e
	}
	pK = Fn6194(m)
	a = m.M
	if pK < 0 {
		goto e
	}
	pL = Fn6195(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn6196(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn6197(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn6198(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn6199(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	pQ = Fn6200(m)
	a = m.M
	if pQ < 0 {
		goto e
	}
	al = 1
	dB = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[44])))
	pS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[57])))
	pT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if 0 <= pU {
		goto cu
	}
	i = al
	j = 4
	goto b
cq:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[52])))
	fj = pr
	goto w
cu:
	dC = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[59])))
	bw = Fn6201(m, pW, dC, dC)
	a = m.M
	if bw == 0 {
		i = al
		j = 6
		goto b
	}
	fn = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[44])))
	pY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[59])))
	pZ = m.Env.PyDict_SetItem(m, pX, pY, bw)
	a = m.M
	if 0 <= pZ {
		goto cv
	}
	C = 6
	D = bw
	E = dC
	F = 0
d:
	oo = 0
	d = C
	c = D
	e = E
	f = F
	g = oo
	h = oo
a:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto x
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		cJ = d
		cK = f
		cL = g
		cM = h
		goto i
	}
	k = d
	l = e
	n = f
	o = g
	p = h
c:
	oA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oA {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oB
	if oB != 0 {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cJ = k
	cK = n
	cL = o
	cM = p
i:
	if cK == 0 {
		cN = cJ
		cO = cL
		cP = cM
		goto j
	}
	K = cJ
	L = cK
	N = cL
	O = cM
f:
	oC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oC {
		cN = K
		cO = N
		cP = O
		goto j
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oD
	if oD != 0 {
		cN = K
		cO = N
		cP = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cN = K
	cO = N
	cP = O
j:
	if cO == 0 {
		cQ = cN
		cR = cP
		goto k
	}
	da = cN
	db = cO
	dc = cP
cw:
	oE = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oE {
		cQ = da
		cR = dc
		goto k
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = oF
	if oF != 0 {
		cQ = da
		cR = dc
		goto k
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cQ = da
	cR = dc
k:
	if cR == 0 {
		i = al
		j = cQ
		goto b
	}
	dd = cQ
	de = cR
cx:
	oG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oG {
		i = al
		j = dd
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oH
	if oH != 0 {
		i = al
		j = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	i = al
	j = dd
	goto b
y:
	i = 1
	j = 37
	goto b
z:
	d = ov
	c = eq
	e = ow
	f = ox
	g = eq
	h = 0
	goto a
A:
	ou = 0
	k = or
	l = os
	n = ou
	o = ou
	p = ot
	goto c
B:
	k = op
	l = ep
	n = 0
	o = ep
	p = oq
	goto c
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	dD = 0
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[60])))
	bx = Fn6201(m, p1, dD, dD)
	a = m.M
	if bx == 0 {
		i = al
		j = 7
		goto b
	}
	fq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[44])))
	p3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[60])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, bx)
	a = m.M
	if !(0 <= p4) {
		C = 7
		D = bx
		E = dD
		F = 0
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fr {
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fs
	if fs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	dE = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[61])))
	by = Fn6201(m, p6, dE, dE)
	a = m.M
	if by == 0 {
		i = al
		j = 8
		goto b
	}
	ft = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[61])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, by)
	a = m.M
	if !(0 <= p9) {
		C = 8
		D = by
		E = dE
		F = 0
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
E:
	dF = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[62])))
	bz = Fn6201(m, qb, dF, dF)
	a = m.M
	if bz == 0 {
		i = al
		j = 9
		goto b
	}
	fw = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[44])))
	qd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[62])))
	qe = m.Env.PyDict_SetItem(m, qc, qd, bz)
	a = m.M
	if !(0 <= qe) {
		C = 9
		D = bz
		E = dF
		F = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fx {
		goto F
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fy
	if fy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
F:
	dG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[63])))
	bA = Fn6201(m, qg, dG, dG)
	a = m.M
	if bA == 0 {
		i = al
		j = 10
		goto b
	}
	fz = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[44])))
	qi = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[63])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, bA)
	a = m.M
	if !(0 <= qj) {
		C = 10
		D = bA
		E = dG
		F = 0
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fA {
		goto G
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fB
	if fB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	c2 = 0
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[64])))
	bB = Fn6201(m, ql, c2, c2)
	a = m.M
	if bB == 0 {
		i = al
		j = 11
		goto b
	}
	fC = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[44])))
	qn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[64])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bB)
	a = m.M
	if !(0 <= qo) {
		C = 11
		D = bB
		E = c2
		F = 0
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	fF = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[66])))
	bg = Fn6201(m, qq, u+48, 1)
	a = m.M
	if bg == 0 {
		i = 1
		j = 12
		goto b
	}
	fG = 12
	qr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[65])))
	bC = Fn6202(m, bg, fH)
	a = m.M
	if bC == 0 {
		ei = fG
		ej = bg
		ek = c2
		goto l
	}
	fI = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[44])))
	qu = m.Env.PyDict_SetItem(m, qt, fH, bC)
	a = m.M
	if fI <= qu {
		goto cy
	}
	C = fG
	D = bg
	E = bC
	F = fI
	goto d
m:
	on = 0
	d = el
	c = em
	e = on
	f = en
	g = eo
	h = on
	goto a
l:
	C = ei
	D = ej
	E = ek
	F = 0
	goto d
cy:
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
I:
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto J
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	fN = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[44])))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[67])))
	qw = m.Env.PyDict_SetItem(m, qv, fO, fO)
	a = m.M
	if !(0 <= qw) {
		i = 1
		j = 14
		goto b
	}
	fP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[44])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[68])))
	qy = m.Env.PyDict_SetItem(m, qx, fQ, fQ)
	a = m.M
	if !(0 <= qy) {
		i = 1
		j = 15
		goto b
	}
	fR = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[44])))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[69])))
	qA = m.Env.PyDict_SetItem(m, qz, fS, fS)
	a = m.M
	if !(0 <= qA) {
		i = 1
		j = 16
		goto b
	}
	fT = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[44])))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[70])))
	qC = m.Env.PyDict_SetItem(m, qB, fU, fU)
	a = m.M
	if !(0 <= qC) {
		i = 1
		j = 17
		goto b
	}
	fV = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[44])))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[71])))
	qE = m.Env.PyDict_SetItem(m, qD, fW, fW)
	a = m.M
	if !(0 <= qE) {
		i = 1
		j = 20
		goto b
	}
	fX = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[44])))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[72])))
	qG = m.Env.PyDict_SetItem(m, qF, fY, fY)
	a = m.M
	if !(0 <= qG) {
		i = 1
		j = 21
		goto b
	}
	fZ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[44])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[73])))
	qI = m.Env.PyDict_SetItem(m, qH, f0, f0)
	a = m.M
	if !(0 <= qI) {
		i = 1
		j = 23
		goto b
	}
	f1 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[44])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[74])))
	qK = m.Env.PyDict_SetItem(m, qJ, f2, f2)
	a = m.M
	if !(0 <= qK) {
		i = 1
		j = 25
		goto b
	}
	f3 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[75])))
	qM = m.Env.PyDict_SetItem(m, qL, f4, f4)
	a = m.M
	if !(0 <= qM) {
		i = 1
		j = 26
		goto b
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		i = 1
		j = 29
		goto b
	}
	bD = 29
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[71])))
	bE = Fn6203(m, qO)
	a = m.M
	if bE == 0 {
		f5 = 0
		C = bD
		D = G
		E = f5
		F = f5
		goto d
	}
	f6 = 0
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[76])))
	qR = m.Env.PyDict_SetItem(m, G, bE, qQ)
	a = m.M
	if qR < f6 {
		C = bD
		D = G
		E = bE
		F = f6
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f7 {
		goto K
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f8
	if f8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
K:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[72])))
	bF = Fn6203(m, qT)
	a = m.M
	if bF == 0 {
		f9 = 0
		C = 30
		D = G
		E = f9
		F = f9
		goto d
	}
	ga = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[77])))
	qW = m.Env.PyDict_SetItem(m, G, bF, qV)
	a = m.M
	if qW < ga {
		C = bD
		D = G
		E = bF
		F = ga
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
L:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[73])))
	bG = Fn6203(m, qY)
	a = m.M
	if bG == 0 {
		gd = 0
		C = 31
		D = G
		E = gd
		F = gd
		goto d
	}
	ge = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[78])))
	q1 = m.Env.PyDict_SetItem(m, G, bG, q0)
	a = m.M
	if q1 < ge {
		C = bD
		D = G
		E = bG
		F = ge
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto M
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[74])))
	bH = Fn6203(m, q3)
	a = m.M
	if bH == 0 {
		gh = 0
		C = 32
		D = G
		E = gh
		F = gh
		goto d
	}
	gi = 0
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[78])))
	q6 = m.Env.PyDict_SetItem(m, G, bH, q5)
	a = m.M
	if q6 < gi {
		C = bD
		D = G
		E = bH
		F = gi
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
N:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[75])))
	bI = Fn6203(m, q8)
	a = m.M
	if bI == 0 {
		gl = 0
		C = 33
		D = G
		E = gl
		F = gl
		goto d
	}
	gm = 0
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[79])))
	rb = m.Env.PyDict_SetItem(m, G, bI, ra)
	a = m.M
	if rb < gm {
		C = bD
		D = G
		E = bI
		F = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gn {
		goto O
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
O:
	gq = 0
	gr = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[44])))
	rd = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[80])))
	re = m.Env.PyDict_SetItem(m, rc, rd, G)
	a = m.M
	if !(gq <= re) {
		C = 28
		D = G
		E = gq
		F = 0
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[60])))
	aF = Fn6203(m, rg)
	a = m.M
	if aF == 0 {
		goto y
	}
	rh = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[81])))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if gv == 0 {
		goto cz
	}
	rj = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, aF, gu)
	a = m.M
	bJ = rj
cA:
	if bJ != 0 {
		goto cB
	}
	gw = 0
	K = 37
	L = aF
	N = gw
	O = gw
	goto f
cz:
	rk = m.Env.PyObject_GetAttr(m, aF, gu)
	a = m.M
	bJ = rk
	goto cA
cB:
	gx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = rm
	bK = Fn6204(m, bJ, u+52, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if bK == 0 {
		goto y
	}
	bW = 0
	gB = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[44])))
	ro = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[83])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, bK)
	a = m.M
	if !(bW <= rp) {
		C = 37
		D = bK
		E = 0
		F = bW
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gC {
		goto S
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gD
	if gD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rr
	Y = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Y == 0 {
		i = 1
		j = 39
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gE + 1
cC:
	c3 = 39
	aj = Fn6205(m, Y)
	a = m.M
	if aj == 0 {
		ov = c3
		eq = Y
		ow = 0
		ox = bW
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	aq = Fn6206(m, aj)
	a = m.M
	if aq == 0 {
		C = c3
		D = Y
		E = aj
		F = bW
		goto d
	}
	dH = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[84])))
	rs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[85])))
	rt = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[86])))
	aG = Fn6207(m, aq, aj, gH, gH, rs, rt)
	a = m.M
	if aG == 0 {
		d = c3
		c = Y
		e = aj
		f = bW
		g = aq
		h = 0
		goto a
	}
	if aj == Y {
		goto cD
	}
	gI = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, aG, ru+83216, Y)
	a = m.M
	if rv < gI {
		gN = c3
		gO = Y
		gP = gI
		goto U
	}
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[84])))
	bh = Fn6208(m, aq, rx, aj, aG)
	a = m.M
	if bh != 0 {
		goto cE
	}
	k = 39
	l = aj
	n = aG
	o = aq
	p = 0
	goto c
cF:
	gQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	gS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gS {
		goto X
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gT
	if gT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto Y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Y:
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto Z
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[84])))
	bL = Fn6203(m, rD)
	a = m.M
	if bL != 0 {
		goto cG
	}
	i = 1
	j = 43
	goto b
U:
	d = gN
	c = gO
	e = aj
	f = aG
	g = aq
	h = gP
	goto a
cE:
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	gL = 0
	gM = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[44])))
	rA = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[84])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, bh)
	a = m.M
	if gL <= rB {
		goto cF
	}
	gN = 39
	gO = bh
	gP = gL
	goto U
cG:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bL
	gY = 43
	dI = 0
	Z = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Z == dI {
		or = gY
		os = bL
		ot = dI
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gZ {
		goto aa
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g0
	if g0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aa:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1 + 1
cH:
	af = Fn6205(m, Z)
	a = m.M
	if af == 0 {
		op = gY
		ep = Z
		oq = dI
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g2 {
		goto ab
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g3
	if g3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	am = Fn6206(m, af)
	a = m.M
	if am == 0 {
		K = 43
		L = af
		N = Z
		O = 0
		goto f
	}
	dJ = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[87])))
	rE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[85])))
	rF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[88])))
	ar = Fn6207(m, am, af, g4, g4, rE, rF)
	a = m.M
	if ar == 0 {
		k = 43
		l = am
		n = af
		o = Z
		p = 0
		goto c
	}
	if af == Z {
		goto cI
	}
	g5 = 0
	rG = m.G1
	rH = m.Env.PyDict_SetItemString(m, ar, rG+83216, Z)
	a = m.M
	if !(g5 <= rH) {
		d = 43
		c = ar
		e = am
		f = af
		g = Z
		h = g5
		goto a
	}
cI:
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	g8 = 43
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[87])))
	bi = Fn6208(m, am, rJ, af, ar)
	a = m.M
	if bi == 0 {
		C = g8
		D = ar
		E = am
		F = af
		goto d
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	g9 = 0
	ha = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[44])))
	rM = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[87])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, bi)
	a = m.M
	if rN < g9 {
		d = g8
		c = ar
		e = am
		f = af
		g = bi
		h = g9
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	hd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hd {
		goto ae
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = he
	if he != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	hf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hf {
		goto af
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hg
	if hg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[89])))
	bM = Fn6203(m, rP)
	a = m.M
	if bM == 0 {
		i = 1
		j = 47
		goto b
	}
	dK = 0
	hj = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[44])))
	rR = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[89])))
	rS = m.Env.PyDict_SetItem(m, rQ, rR, bM)
	a = m.M
	if !(dK <= rS) {
		K = 47
		L = bM
		N = 0
		O = dK
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hk {
		goto ah
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hl
	if hl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[84])))
	bN = Fn6203(m, rU)
	a = m.M
	if bN == 0 {
		i = 1
		j = 49
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bN
	U = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if U == 0 {
		K = 49
		L = bN
		N = 0
		O = dK
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ai
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ai:
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ho + 1
cJ:
	ag = Fn6205(m, U)
	a = m.M
	if ag == 0 {
		hp = 0
		k = 49
		l = U
		n = U
		o = hp
		p = hp
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto aj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	bX = 49
	dL = 0
	an = Fn6206(m, ag)
	a = m.M
	if an == dL {
		ee = bX
		ef = ag
		eg = U
		eh = dL
		goto n
	}
	dM = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[90])))
	rV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[85])))
	rW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[91])))
	as = Fn6207(m, an, ag, hs, hs, rV, rW)
	a = m.M
	if as != 0 {
		goto cK
	}
	d = bX
	c = ag
	e = U
	f = an
	g = 0
	h = dL
	goto a
h:
	om = 0
	k = c7
	l = c8
	n = c9
	o = om
	p = om
	goto c
ak:
	K = 255
	L = ok
	N = 0
	O = ol
	goto f
cL:
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	n7 = 0
	n8 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[44])))
	Bu = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[92])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, bu)
	a = m.M
	if Bv < n7 {
		d = n5
		c = aE
		e = ap
		f = bu
		g = n7
		h = ai
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n9 {
		goto al
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oa
	if oa != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
al:
	ob = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ob {
		goto am
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oc
	if oc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	od = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oe
	if oe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	of = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < of {
		goto ao
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = og
	if og != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto e
	}
	oh = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[44])))
	Bx = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[93])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bS)
	a = m.M
	if 0 <= By {
		goto cM
	}
	dd = 1
	de = bS
	goto cx
n:
	n6 = 0
	d = ee
	c = ef
	e = eg
	f = n6
	g = n6
	h = eh
	goto a
cK:
	if ag == U {
		goto cN
	}
	ht = 0
	rX = m.G1
	rY = m.Env.PyDict_SetItemString(m, as, rX+83216, U)
	a = m.M
	if rY < ht {
		d = bX
		c = ag
		e = U
		f = an
		g = as
		h = ht
		goto a
	}
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[90])))
	bj = Fn6208(m, an, r0, ag, as)
	a = m.M
	if bj == 0 {
		el = bX
		em = ag
		en = an
		eo = as
		goto m
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	hw = 0
	hx = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[44])))
	r3 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[90])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, bj)
	a = m.M
	if r4 < hw {
		d = bX
		c = ag
		e = bj
		f = an
		g = as
		h = hw
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto aq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto ar
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto as
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	hE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hE {
		goto at
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hF
	if hF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[94])))
	H = Fn6205(m, r6)
	a = m.M
	if H == 0 {
		i = 1
		j = 53
		goto b
	}
	bY = 53
	dN = 0
	S = Fn6206(m, H)
	a = m.M
	if S == dN {
		ei = bY
		ej = H
		ek = dN
		goto l
	}
	dO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[95])))
	r7 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[85])))
	r8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[96])))
	v = Fn6207(m, S, H, hG, hG, r7, r8)
	a = m.M
	if v == 0 {
		C = bY
		D = H
		E = dN
		F = S
		goto d
	}
	r9 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[94])))
	if H == hH {
		goto cO
	}
	hI = 0
	sa = m.G1
	sb = m.Env.PyDict_SetItemString(m, v, sa+83216, hH)
	a = m.M
	if !(hI <= sb) {
		d = bY
		c = H
		e = hI
		f = S
		g = v
		h = 0
		goto a
	}
cO:
	hJ = 0
	bZ = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	sd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85])))
	se = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	sf = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
	aH = Fn6209(m, bZ+710112, sc, hJ, sd, se, sf)
	a = m.M
	if aH == 0 {
		d = 55
		c = H
		e = 0
		f = S
		g = v
		h = hJ
		goto a
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	si = m.G9
	sj = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[99])))
	if sh != si {
		goto cP
	}
	sk = m.Env.PyDict_SetItem(m, v, hK, aH)
	a = m.M
	hL = sk
cQ:
	hM = 0
	if hM <= hL {
		goto cR
	}
	d = 55
	c = H
	e = aH
	f = S
	g = v
	h = hM
	goto a
cP:
	sl = m.Env.PyObject_SetItem(m, v, hK, aH)
	a = m.M
	hL = sl
	goto cQ
cR:
	hN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hN {
		goto au
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hO
	if hO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
au:
	hP = 0
	b0 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[100])))
	sn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[85])))
	so = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[44])))
	sp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[101])))
	aI = Fn6209(m, b0+710128, sm, hP, sn, so, sp)
	a = m.M
	if aI == 0 {
		d = 59
		c = H
		e = 0
		f = S
		g = v
		h = hP
		goto a
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ss = m.G9
	st = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[102])))
	if sr != ss {
		goto cS
	}
	su = m.Env.PyDict_SetItem(m, v, hQ, aI)
	a = m.M
	hR = su
cT:
	hS = 0
	if hS <= hR {
		goto cU
	}
	d = 59
	c = H
	e = aI
	f = S
	g = v
	h = hS
	goto a
cS:
	sv = m.Env.PyObject_SetItem(m, v, hQ, aI)
	a = m.M
	hR = sv
	goto cT
cU:
	hT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hT {
		goto av
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU
	if hU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
av:
	hV = 0
	b1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[103])))
	sx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[85])))
	sy = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[44])))
	sz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[104])))
	aJ = Fn6209(m, b1+710144, sw, hV, sx, sy, sz)
	a = m.M
	if aJ == 0 {
		d = 62
		c = H
		e = 0
		f = S
		g = v
		h = hV
		goto a
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sC = m.G9
	sD = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[105])))
	if sB != sC {
		goto cV
	}
	sE = m.Env.PyDict_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sE
cW:
	hY = 0
	if hY <= hX {
		goto cX
	}
	d = 62
	c = H
	e = aJ
	f = S
	g = v
	h = hY
	goto a
cV:
	sF = m.Env.PyObject_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sF
	goto cW
cX:
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hZ {
		goto aw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h0
	if h0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	h1 = 0
	b2 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
	sH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	sI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[44])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[107])))
	aK = Fn6209(m, b2+710160, sG, h1, sH, sI, sJ)
	a = m.M
	if aK == 0 {
		d = 65
		c = H
		e = 0
		f = S
		g = v
		h = h1
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sM = m.G9
	sN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[108])))
	if sL != sM {
		goto cY
	}
	sO = m.Env.PyDict_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sO
cZ:
	h4 = 0
	if h4 <= h3 {
		goto c0
	}
	d = 65
	c = H
	e = aK
	f = S
	g = v
	h = h4
	goto a
cY:
	sP = m.Env.PyObject_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sP
	goto cZ
c0:
	h5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h5 {
		goto ax
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h6
	if h6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ax:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[95])))
	bk = Fn6208(m, S, sR, H, v)
	a = m.M
	if bk == 0 {
		el = bY
		em = H
		en = S
		eo = v
		goto m
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	h7 = 0
	h8 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[44])))
	sU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[95])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bk)
	a = m.M
	if sV < h7 {
		d = bY
		c = H
		e = bk
		f = S
		g = v
		h = h7
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h9 {
		goto ay
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ia
	if ia != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ay:
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ib {
		goto az
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	if ic != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	id = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < id {
		goto aA
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ie
	if ie != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ig = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ig {
		goto aB
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ih
	if ih != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[95])))
	bO = Fn6203(m, sX)
	a = m.M
	if bO == 0 {
		i = 1
		j = 68
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bO
	ii = 68
	dP = 0
	V = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if V == dP {
		ei = ii
		ej = bO
		ek = dP
		goto l
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto aC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ik
	if ik != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aC:
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = il + 1
c1:
	I = Fn6205(m, V)
	a = m.M
	if I == 0 {
		im = 0
		d = ii
		c = V
		e = dP
		f = V
		g = im
		h = im
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aD
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	T = Fn6206(m, I)
	a = m.M
	if T == 0 {
		K = 68
		L = V
		N = I
		O = 0
		goto f
	}
	c4 = 68
	dQ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[109])))
	sY = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[85])))
	sZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[110])))
	w = Fn6207(m, T, I, ip, ip, sY, sZ)
	a = m.M
	if w == 0 {
		el = c4
		em = T
		en = V
		eo = I
		goto m
	}
	if I == V {
		goto c2
	}
	iq = 0
	s0 = m.G1
	s1 = m.Env.PyDict_SetItemString(m, w, s0+83216, V)
	a = m.M
	if s1 < iq {
		d = c4
		c = T
		e = w
		f = V
		g = I
		h = iq
		goto a
	}
c2:
	ir = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ir {
		goto aE
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = is
	if is != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	it = 0
	b3 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	s3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[85])))
	s4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[44])))
	s5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[112])))
	aL = Fn6209(m, b3+710176, s2, it, s3, s4, s5)
	a = m.M
	if aL == 0 {
		d = 71
		c = T
		e = w
		f = it
		g = I
		h = 0
		goto a
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s8 = m.G9
	s9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[99])))
	if s7 != s8 {
		goto c3
	}
	ta = m.Env.PyDict_SetItem(m, w, iu, aL)
	a = m.M
	iv = ta
c4:
	iw = 0
	if iw <= iv {
		goto c5
	}
	d = 71
	c = T
	e = w
	f = aL
	g = I
	h = iw
	goto a
c3:
	tb = m.Env.PyObject_SetItem(m, w, iu, aL)
	a = m.M
	iv = tb
	goto c4
c5:
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto aF
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	iz = 0
	b4 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[113])))
	td = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[85])))
	te = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[44])))
	tf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[114])))
	aM = Fn6209(m, b4+710192, tc, iz, td, te, tf)
	a = m.M
	if aM == 0 {
		d = 75
		c = T
		e = w
		f = iz
		g = I
		h = 0
		goto a
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ti = m.G9
	tj = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[102])))
	if th != ti {
		goto c6
	}
	tk = m.Env.PyDict_SetItem(m, w, iA, aM)
	a = m.M
	iB = tk
c7:
	iC = 0
	if iC <= iB {
		goto c8
	}
	d = 75
	c = T
	e = w
	f = aM
	g = I
	h = iC
	goto a
c6:
	tl = m.Env.PyObject_SetItem(m, w, iA, aM)
	a = m.M
	iB = tl
	goto c7
c8:
	iD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iD {
		goto aG
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iE
	if iE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	iF = 0
	b5 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[115])))
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	to = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[44])))
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[116])))
	aN = Fn6209(m, b5+710208, tm, iF, tn, to, tp)
	a = m.M
	if aN == 0 {
		d = 80
		c = T
		e = w
		f = iF
		g = I
		h = 0
		goto a
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ts = m.G9
	tt = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[105])))
	if tr != ts {
		goto c9
	}
	tu = m.Env.PyDict_SetItem(m, w, iG, aN)
	a = m.M
	iH = tu
da:
	iI = 0
	if iI <= iH {
		goto db
	}
	d = 80
	c = T
	e = w
	f = aN
	g = I
	h = iI
	goto a
c9:
	tv = m.Env.PyObject_SetItem(m, w, iG, aN)
	a = m.M
	iH = tv
	goto da
db:
	iJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	iL = 0
	b6 = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[117])))
	tx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[85])))
	ty = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[44])))
	tz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[118])))
	aO = Fn6209(m, b6+710224, tw, iL, tx, ty, tz)
	a = m.M
	if aO == 0 {
		d = 85
		c = T
		e = w
		f = iL
		g = I
		h = 0
		goto a
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tC = m.G9
	tD = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[108])))
	if tB != tC {
		goto dc
	}
	tE = m.Env.PyDict_SetItem(m, w, iM, aO)
	a = m.M
	iN = tE
dd:
	iO = 0
	if iO <= iN {
		goto de
	}
	d = 85
	c = T
	e = w
	f = aO
	g = I
	h = iO
	goto a
dc:
	tF = m.Env.PyObject_SetItem(m, w, iM, aO)
	a = m.M
	iN = tF
	goto dd
de:
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iP {
		goto aI
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iQ
	if iQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aI:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[109])))
	bl = Fn6208(m, T, tH, I, w)
	a = m.M
	if bl == 0 {
		iR = 0
		d = c4
		c = T
		e = w
		f = iR
		g = I
		h = iR
		goto a
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	iS = 0
	iT = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[44])))
	tK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[109])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bl)
	a = m.M
	if tL < iS {
		d = c4
		c = T
		e = w
		f = bl
		g = I
		h = iS
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iU {
		goto aJ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iV
	if iV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iW {
		goto aK
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iX
	if iX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	iY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[95])))
	bP = Fn6203(m, tN)
	a = m.M
	if bP == 0 {
		i = 1
		j = 90
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bP
	aa = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if aa == 0 {
		da = 90
		db = bP
		dc = 0
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i2 {
		goto aN
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i3
	if i3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aN:
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = i4 + 1
df:
	c5 = 90
	P = Fn6205(m, aa)
	a = m.M
	if P == 0 {
		i5 = 0
		ov = c5
		eq = aa
		ow = i5
		ox = i5
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	dR = 0
	W = Fn6206(m, P)
	a = m.M
	if W == dR {
		ee = c5
		ef = aa
		eg = P
		eh = dR
		goto n
	}
	dS = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[119])))
	tO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[85])))
	tP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[120])))
	z = Fn6207(m, W, P, i8, i8, tO, tP)
	a = m.M
	if z == 0 {
		d = c5
		c = aa
		e = P
		f = 0
		g = W
		h = dR
		goto a
	}
	if P == aa {
		goto dg
	}
	i9 = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, z, tQ+83216, aa)
	a = m.M
	if tR < i9 {
		d = c5
		c = aa
		e = P
		f = z
		g = W
		h = i9
		goto a
	}
dg:
	ja = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ja {
		goto aP
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jb
	if jb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	jc = 0
	ad = m.Env.PyList_New(m, jc)
	a = m.M
	if ad == 0 {
		k = 90
		l = P
		n = z
		o = W
		p = jc
		goto c
	}
	jd = 93
	dT = 0
	b7 = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[121])))
	tT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[85])))
	tU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[44])))
	tV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[122])))
	at = Fn6209(m, b7+710240, tS, dT, tT, tU, tV)
	a = m.M
	if at == dT {
		d = jd
		c = ad
		e = P
		f = z
		g = W
		h = dT
		goto a
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tX = m.Env.PyList_Append(m, ad, at)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tZ = m.G9
	t0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[102])))
	if tY != tZ {
		goto dh
	}
	t1 = m.Env.PyDict_SetItem(m, z, je, at)
	a = m.M
	jf = t1
di:
	if 0 <= jf {
		goto dj
	}
	d = jd
	c = ad
	e = P
	f = z
	g = W
	h = at
	goto a
dh:
	t2 = m.Env.PyObject_SetItem(m, z, je, at)
	a = m.M
	jf = t2
	goto di
dj:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto aQ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aQ:
	ji = 97
	dU = 0
	b8 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[123])))
	t4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[85])))
	t5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[44])))
	t6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[124])))
	au = Fn6209(m, b8+710256, t3, dU, t4, t5, t6)
	a = m.M
	if au == dU {
		d = ji
		c = ad
		e = P
		f = z
		g = W
		h = dU
		goto a
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	t8 = m.Env.PyList_Append(m, ad, au)
	a = m.M
	t9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ua = m.G9
	ub = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[105])))
	if t9 != ua {
		goto dk
	}
	uc = m.Env.PyDict_SetItem(m, z, jj, au)
	a = m.M
	jk = uc
dl:
	if 0 <= jk {
		goto dm
	}
	d = ji
	c = ad
	e = P
	f = z
	g = W
	h = au
	goto a
dk:
	ud = m.Env.PyObject_SetItem(m, z, jj, au)
	a = m.M
	jk = ud
	goto dl
dm:
	jl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jl {
		goto aR
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jm
	if jm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aR:
	jn = 101
	dV = 0
	b9 = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	uf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[85])))
	ug = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[44])))
	uh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[126])))
	av = Fn6209(m, b9+710272, ue, dV, uf, ug, uh)
	a = m.M
	if av == dV {
		d = jn
		c = ad
		e = P
		f = z
		g = W
		h = dV
		goto a
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	uj = m.Env.PyList_Append(m, ad, av)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ul = m.G9
	um = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[108])))
	if uk != ul {
		goto dn
	}
	un = m.Env.PyDict_SetItem(m, z, jo, av)
	a = m.M
	jp = un
do:
	if 0 <= jp {
		goto dp
	}
	d = jn
	c = ad
	e = P
	f = z
	g = W
	h = av
	goto a
dn:
	uo = m.Env.PyObject_SetItem(m, z, jo, av)
	a = m.M
	jp = uo
	goto do
dp:
	jq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jq {
		goto aS
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jr
	if jr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aS:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[119])))
	aP = Fn6208(m, W, uq, P, z)
	a = m.M
	if aP == 0 {
		d = 90
		c = ad
		e = P
		f = z
		g = W
		h = 0
		goto a
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fn6210(m, ad, aP)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ju = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[44])))
	ut = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[119])))
	uu = m.Env.PyDict_SetItem(m, us, ut, aP)
	a = m.M
	if !(0 <= uu) {
		k = 90
		l = P
		n = z
		o = W
		p = aP
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jv {
		goto aU
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jw
	if jw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	jx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jx {
		goto aV
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jy
	if jy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	jz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jz {
		goto aW
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jA
	if jA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	jB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jB {
		goto aX
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jC
	if jC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[95])))
	bQ = Fn6203(m, uw)
	a = m.M
	if bQ == 0 {
		i = 1
		j = 105
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bQ
	jD = 105
	dW = 0
	ab = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if ab == dW {
		or = jD
		os = bQ
		ot = dW
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jE {
		goto aY
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jF
	if jF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	jG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jG + 1
dq:
	A = Fn6205(m, ab)
	a = m.M
	if A == 0 {
		op = jD
		ep = ab
		oq = dW
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		goto aZ
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aZ:
	J = Fn6206(m, A)
	a = m.M
	if J == 0 {
		K = 105
		L = A
		N = ab
		O = 0
		goto f
	}
	c6 = 105
	dX = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[127])))
	ux = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[85])))
	uy = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[128])))
	t = Fn6207(m, J, A, jJ, jJ, ux, uy)
	a = m.M
	if t == 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = 0
		goto c
	}
	if A == ab {
		goto dr
	}
	uz = m.G1
	uA = m.Env.PyDict_SetItemString(m, t, uz+83216, ab)
	a = m.M
	if uA < 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = t
		goto c
	}
dr:
	jK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jK {
		goto a0
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jL
	if jL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	Q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if Q == 0 {
		k = c6
		l = J
		n = A
		o = 0
		p = t
		goto c
	}
	ca = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[129])))
	uC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[85])))
	uD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[44])))
	uE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[130])))
	aw = Fn6209(m, ca+710288, uB, 0, uC, uD, uE)
	a = m.M
	if aw == 0 {
		k = 108
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	uG = m.Env.PyList_Append(m, Q, aw)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uI = m.G9
	uJ = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[99])))
	if uH != uI {
		goto ds
	}
	uK = m.Env.PyDict_SetItem(m, t, jM, aw)
	a = m.M
	jN = uK
dt:
	if 0 <= jN {
		goto du
	}
	d = 108
	c = aw
	e = J
	f = A
	g = Q
	h = t
	goto a
ds:
	uL = m.Env.PyObject_SetItem(m, t, jM, aw)
	a = m.M
	jN = uL
	goto dt
du:
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	cb = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[131])))
	uN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[85])))
	uO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[44])))
	uP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[132])))
	aQ = Fn6209(m, cb+710304, uM, 0, uN, uO, uP)
	a = m.M
	if aQ == 0 {
		k = 114
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uS = m.G9
	uT = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[133])))
	if uR != uS {
		goto dv
	}
	uU = m.Env.PyDict_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uU
dw:
	if 0 <= jR {
		goto dx
	}
	d = 114
	c = aQ
	e = J
	f = A
	g = Q
	h = t
	goto a
dv:
	uV = m.Env.PyObject_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uV
	goto dw
dx:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto a2
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cc = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[134])))
	uX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[85])))
	uY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[44])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[135])))
	ax = Fn6209(m, cc+710320, uW, 0, uX, uY, uZ)
	a = m.M
	if ax == 0 {
		k = 120
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	u1 = m.Env.PyList_Append(m, Q, ax)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u3 = m.G9
	u4 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[102])))
	if u2 != u3 {
		goto dy
	}
	u5 = m.Env.PyDict_SetItem(m, t, jU, ax)
	a = m.M
	jV = u5
dz:
	if 0 <= jV {
		goto dA
	}
	d = 120
	c = ax
	e = J
	f = A
	g = Q
	h = t
	goto a
dy:
	u6 = m.Env.PyObject_SetItem(m, t, jU, ax)
	a = m.M
	jV = u6
	goto dz
dA:
	jW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jW {
		goto a3
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jX
	if jX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	cd = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[136])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[85])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[44])))
	va = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[137])))
	ay = Fn6209(m, cd+710336, u7, 0, u8, u9, va)
	a = m.M
	if ay == 0 {
		k = 124
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	vc = m.Env.PyList_Append(m, Q, ay)
	a = m.M
	vd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ve = m.G9
	vf = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[105])))
	if vd != ve {
		goto dB
	}
	vg = m.Env.PyDict_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vg
dC:
	if 0 <= jZ {
		goto dD
	}
	d = 124
	c = ay
	e = J
	f = A
	g = Q
	h = t
	goto a
dB:
	vh = m.Env.PyObject_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vh
	goto dC
dD:
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j0 {
		goto a4
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j1
	if j1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	ce = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[138])))
	vj = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[85])))
	vk = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[44])))
	vl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[139])))
	az = Fn6209(m, ce+710352, vi, 0, vj, vk, vl)
	a = m.M
	if az == 0 {
		k = 131
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	vn = m.Env.PyList_Append(m, Q, az)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	vp = m.G9
	vq = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[108])))
	if vo != vp {
		goto dE
	}
	vr = m.Env.PyDict_SetItem(m, t, j2, az)
	a = m.M
	j3 = vr
dF:
	if 0 <= j3 {
		goto dG
	}
	d = 131
	c = az
	e = J
	f = A
	g = Q
	h = t
	goto a
dE:
	vs = m.Env.PyObject_SetItem(m, t, j2, az)
	a = m.M
	j3 = vs
	goto dF
dG:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a5
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[127])))
	aR = Fn6208(m, J, vu, A, t)
	a = m.M
	if aR == 0 {
		k = c6
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Fn6210(m, Q, aR)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j6 {
		goto a6
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j7
	if j7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	j8 = 0
	j9 = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[44])))
	vx = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[127])))
	vy = m.Env.PyDict_SetItem(m, vw, vx, aR)
	a = m.M
	if !(j8 <= vy) {
		d = 105
		c = aR
		e = J
		f = A
		g = j8
		h = t
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ka {
		goto a7
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kb
	if kb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	kc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kc {
		goto a8
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kd
	if kd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto a9
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	kg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kg {
		goto ba
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kh
	if kh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[140])))
	R = Fn6205(m, vA)
	a = m.M
	if R == 0 {
		i = 1
		j = 135
		goto b
	}
	ac = Fn6206(m, R)
	a = m.M
	if ac == 0 {
		ki = 0
		K = 135
		L = R
		N = ki
		O = ki
		goto f
	}
	dY = 135
	dZ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[141])))
	vB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[85])))
	vC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[142])))
	B = Fn6207(m, ac, R, kj, kj, vB, vC)
	a = m.M
	if B == 0 {
		c7 = dY
		c8 = ac
		c9 = R
		goto h
	}
	vD = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[140])))
	if R == kk {
		goto dH
	}
	kl = 0
	vE = m.G1
	vF = m.Env.PyDict_SetItemString(m, B, vE+83216, kk)
	a = m.M
	if vF < kl {
		k = dY
		l = ac
		n = R
		o = kl
		p = B
		goto c
	}
dH:
	km = 0
	cf = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[143])))
	vH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	vI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[44])))
	vJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[144])))
	aS = Fn6209(m, cf+710368, vG, km, vH, vI, vJ)
	a = m.M
	if aS == 0 {
		k = 138
		l = ac
		n = R
		o = km
		p = B
		goto c
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vM = m.G9
	vN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[99])))
	if vL != vM {
		goto dI
	}
	vO = m.Env.PyDict_SetItem(m, B, kn, aS)
	a = m.M
	ko = vO
dJ:
	kp = 0
	if kp <= ko {
		goto dK
	}
	d = 138
	c = aS
	e = ac
	f = R
	g = kp
	h = B
	goto a
dI:
	vP = m.Env.PyObject_SetItem(m, B, kn, aS)
	a = m.M
	ko = vP
	goto dJ
dK:
	kq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kq {
		goto bb
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kr
	if kr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bb:
	ks = 0
	cg = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[145])))
	vR = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[85])))
	vS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44])))
	vT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[146])))
	aT = Fn6209(m, cg+710384, vQ, ks, vR, vS, vT)
	a = m.M
	if aT == 0 {
		k = 141
		l = ac
		n = R
		o = ks
		p = B
		goto c
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vW = m.G9
	vX = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[147])))
	if vV != vW {
		goto dL
	}
	vY = m.Env.PyDict_SetItem(m, B, kt, aT)
	a = m.M
	ku = vY
dM:
	kv = 0
	if kv <= ku {
		goto dN
	}
	d = 141
	c = aT
	e = ac
	f = R
	g = kv
	h = B
	goto a
dL:
	vZ = m.Env.PyObject_SetItem(m, B, kt, aT)
	a = m.M
	ku = vZ
	goto dM
dN:
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto bc
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	ky = 0
	ch = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[148])))
	v1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[85])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[44])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[149])))
	aU = Fn6209(m, ch+710400, v0, ky, v1, v2, v3)
	a = m.M
	if aU == 0 {
		k = 145
		l = ac
		n = R
		o = ky
		p = B
		goto c
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	v6 = m.G9
	v7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[150])))
	if v5 != v6 {
		goto dO
	}
	v8 = m.Env.PyDict_SetItem(m, B, kz, aU)
	a = m.M
	kA = v8
dP:
	kB = 0
	if kB <= kA {
		goto dQ
	}
	d = 145
	c = aU
	e = ac
	f = R
	g = kB
	h = B
	goto a
dO:
	v9 = m.Env.PyObject_SetItem(m, B, kz, aU)
	a = m.M
	kA = v9
	goto dP
dQ:
	kC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kC {
		goto bd
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kD
	if kD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[141])))
	bm = Fn6208(m, ac, wb, R, B)
	a = m.M
	if bm == 0 {
		k = dY
		l = ac
		n = R
		o = 0
		p = B
		goto c
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	kE = 0
	kF = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[44])))
	we = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[141])))
	wf = m.Env.PyDict_SetItem(m, wd, we, bm)
	a = m.M
	if !(kE <= wf) {
		d = 135
		c = bm
		e = ac
		f = R
		g = kE
		h = B
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kG {
		goto be
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kH
	if kH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
be:
	kI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kI {
		goto bf
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kJ
	if kJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bf:
	kK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kK {
		goto bg
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kL
	if kL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kM {
		goto bh
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kN
	if kN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	kO = 0
	ci = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[151])))
	wh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	wi = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[44])))
	wj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[152])))
	bn = Fn6209(m, ci+710416, wg, kO, wh, wi, wj)
	a = m.M
	if bn == 0 {
		i = 1
		j = 149
		goto b
	}
	wk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	kP = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[44])))
	wm = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[151])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, bn)
	a = m.M
	if !(0 <= wn) {
		K = 149
		L = bn
		N = 0
		O = kO
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kQ {
		goto bi
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kR
	if kR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bi:
	kS = 0
	cj = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[153])))
	wp = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[85])))
	wq = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[44])))
	wr = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[154])))
	bo = Fn6209(m, cj+710432, wo, kS, wp, wq, wr)
	a = m.M
	if bo == 0 {
		i = 1
		j = 171
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	kT = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[44])))
	wu = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[153])))
	wv = m.Env.PyDict_SetItem(m, wt, wu, bo)
	a = m.M
	if !(0 <= wv) {
		K = 171
		L = bo
		N = 0
		O = kS
		goto f
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	ck = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[155])))
	wx = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[85])))
	wy = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[44])))
	wz = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[156])))
	aV = Fn6209(m, ck+710448, ww, 0, wx, wy, wz)
	a = m.M
	if aV == 0 {
		i = 1
		j = 193
		goto b
	}
	wA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	wB = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = d0
	kW = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < kW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = kW + 1
dR:
	d1 = 0
	kX = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[44])))
	wD = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[155])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, aV)
	a = m.M
	if !(d1 <= wE) {
		K = 193
		L = aV
		N = 0
		O = d1
		goto f
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kY {
		goto bk
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kZ
	if kZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[59])))
	aW = Fn6203(m, wG)
	a = m.M
	if aW == 0 {
		i = 1
		j = 255
		goto b
	}
	wH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[158])))
	wI = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if k1 == 0 {
		goto dS
	}
	wJ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, aW, k0)
	a = m.M
	bp = wJ
dT:
	if bp == 0 {
		ok = aW
		ol = d1
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k2 {
		goto bl
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k3
	if k3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bl:
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[159])))
	bR = Fn6211(m, bp, wM)
	a = m.M
	if bR != 0 {
		goto dU
	}
	c7 = 255
	c8 = bp
	c9 = 0
	goto h
dS:
	wK = m.Env.PyObject_GetAttr(m, aW, k0)
	a = m.M
	bp = wK
	goto dT
dU:
	k4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bm:
	k6 = 0
	k7 = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[44])))
	wO = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[160])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, bR)
	a = m.M
	if wP < k6 {
		ok = bR
		ol = k6
		goto ak
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bn:
	d2 = 0
	cl = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[161])))
	wR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[85])))
	wS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	wT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[162])))
	ak = Fn6209(m, cl+710464, wQ, d2, wR, wS, wT)
	a = m.M
	if ak == 0 {
		i = 1
		j = 257
		goto b
	}
	wU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[163])))
	la = m.Env.PyObject_CallObject(m, wW, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = la
	d3 = 257
	if la == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[69])))
	lb = Fn6203(m, wY)
	a = m.M
	if lb == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(wZ)+8)) = lb
	w0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = w0 + 3512
	lc = 0
	ld = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[44])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[161])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, ak)
	a = m.M
	if !(lc <= w3) {
		K = d3
		L = ak
		N = 0
		O = lc
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bo:
	cm = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[164])))
	w5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[44])))
	w7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[165])))
	aX = Fn6209(m, cm+710480, w4, 0, w5, w6, w7)
	a = m.M
	if aX == 0 {
		i = 1
		j = 309
		goto b
	}
	w8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	w9 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = d4
	lg = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lg {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = lg + 1
dV:
	d5 = 0
	lh = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[44])))
	xb = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[164])))
	xc = m.Env.PyDict_SetItem(m, xa, xb, aX)
	a = m.M
	if !(d5 <= xc) {
		K = 309
		L = aX
		N = 0
		O = d5
		goto f
	}
	li = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[166])))
	q = Fn6205(m, xe)
	a = m.M
	if q == 0 {
		i = 1
		j = 320
		goto b
	}
	r = Fn6206(m, q)
	a = m.M
	if r == 0 {
		K = 320
		L = q
		N = 0
		O = d5
		goto f
	}
	d6 = 320
	d7 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[167])))
	xf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[85])))
	xg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[168])))
	b = Fn6207(m, r, q, lk, lk, xf, xg)
	a = m.M
	if b == 0 {
		c7 = d6
		c8 = r
		c9 = q
		goto h
	}
	xh = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[166])))
	if q == ll {
		goto dW
	}
	lm = 0
	xi = m.G1
	xj = m.Env.PyDict_SetItemString(m, b, xi+83216, ll)
	a = m.M
	if xj < lm {
		k = d6
		l = r
		n = q
		o = lm
		p = b
		goto c
	}
dW:
	ln = 0
	cn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[169])))
	xl = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[85])))
	xm = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[44])))
	xn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[170])))
	aY = Fn6209(m, cn+710496, xk, ln, xl, xm, xn)
	a = m.M
	if aY == 0 {
		k = 323
		l = r
		n = q
		o = ln
		p = b
		goto c
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xq = m.G9
	xr = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[99])))
	if xp != xq {
		goto dX
	}
	xs = m.Env.PyDict_SetItem(m, b, lo, aY)
	a = m.M
	lp = xs
dY:
	lq = 0
	if lq <= lp {
		goto dZ
	}
	d = 323
	c = aY
	e = r
	f = q
	g = lq
	h = b
	goto a
dX:
	xt = m.Env.PyObject_SetItem(m, b, lo, aY)
	a = m.M
	lp = xt
	goto dY
dZ:
	lr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lr {
		goto bq
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ls
	if ls != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bq:
	lt = 0
	co = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[171])))
	xv = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	xw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[44])))
	xx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[172])))
	aZ = Fn6209(m, co+710512, xu, lt, xv, xw, xx)
	a = m.M
	if aZ == 0 {
		k = 332
		l = r
		n = q
		o = lt
		p = b
		goto c
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	xz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xA = m.G9
	xB = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[173])))
	if xz != xA {
		goto d0
	}
	xC = m.Env.PyDict_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xC
d1:
	lw = 0
	if lw <= lv {
		goto d2
	}
	d = 332
	c = aZ
	e = r
	f = q
	g = lw
	h = b
	goto a
d0:
	xD = m.Env.PyObject_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xD
	goto d1
d2:
	lx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lx {
		goto br
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ly
	if ly != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	lz = 0
	cp = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[174])))
	xF = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[85])))
	xG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[44])))
	xH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[175])))
	a0 = Fn6209(m, cp+710528, xE, lz, xF, xG, xH)
	a = m.M
	if a0 == 0 {
		k = 339
		l = r
		n = q
		o = lz
		p = b
		goto c
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xK = m.G9
	xL = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[176])))
	if xJ != xK {
		goto d3
	}
	xM = m.Env.PyDict_SetItem(m, b, lA, a0)
	a = m.M
	lB = xM
d4:
	lC = 0
	if lC <= lB {
		goto d5
	}
	d = 339
	c = a0
	e = r
	f = q
	g = lC
	h = b
	goto a
d3:
	xN = m.Env.PyObject_SetItem(m, b, lA, a0)
	a = m.M
	lB = xN
	goto d4
d5:
	lD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lD {
		goto bs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lE
	if lE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bs:
	lF = 0
	cq = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[177])))
	xP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[85])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	xR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[178])))
	a1 = Fn6209(m, cq+710544, xO, lF, xP, xQ, xR)
	a = m.M
	if a1 == 0 {
		k = 359
		l = r
		n = q
		o = lF
		p = b
		goto c
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G9
	xV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[179])))
	if xT != xU {
		goto d6
	}
	xW = m.Env.PyDict_SetItem(m, b, lG, a1)
	a = m.M
	lH = xW
d7:
	lI = 0
	if lI <= lH {
		goto d8
	}
	d = 359
	c = a1
	e = r
	f = q
	g = lI
	h = b
	goto a
d6:
	xX = m.Env.PyObject_SetItem(m, b, lG, a1)
	a = m.M
	lH = xX
	goto d7
d8:
	lJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lJ {
		goto bt
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lK
	if lK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bt:
	lL = 0
	cr = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[180])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[85])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[44])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[181])))
	a2 = Fn6209(m, cr+710560, xY, lL, xZ, x0, x1)
	a = m.M
	if a2 == 0 {
		k = 378
		l = r
		n = q
		o = lL
		p = b
		goto c
	}
	x2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x4 = m.G9
	x5 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[78])))
	if x3 != x4 {
		goto d9
	}
	x6 = m.Env.PyDict_SetItem(m, b, lM, a2)
	a = m.M
	lN = x6
ea:
	lO = 0
	if lO <= lN {
		goto eb
	}
	d = 378
	c = a2
	e = r
	f = q
	g = lO
	h = b
	goto a
d9:
	x7 = m.Env.PyObject_SetItem(m, b, lM, a2)
	a = m.M
	lN = x7
	goto ea
eb:
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		goto bu
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lQ
	if lQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bu:
	lR = 0
	cs = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[182])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[85])))
	ya = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[44])))
	yb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[183])))
	a3 = Fn6209(m, cs+710576, x8, lR, x9, ya, yb)
	a = m.M
	if a3 == 0 {
		k = 383
		l = r
		n = q
		o = lR
		p = b
		goto c
	}
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ye = m.G9
	yf = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[77])))
	if yd != ye {
		goto ec
	}
	yg = m.Env.PyDict_SetItem(m, b, lS, a3)
	a = m.M
	lT = yg
ed:
	lU = 0
	if lU <= lT {
		goto ee
	}
	d = 383
	c = a3
	e = r
	f = q
	g = lU
	h = b
	goto a
ec:
	yh = m.Env.PyObject_SetItem(m, b, lS, a3)
	a = m.M
	lT = yh
	goto ed
ee:
	lV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lV {
		goto bv
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lW
	if lW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bv:
	lX = 0
	ct = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[184])))
	yj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[85])))
	yk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[44])))
	yl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[185])))
	a4 = Fn6209(m, ct+710592, yi, lX, yj, yk, yl)
	a = m.M
	if a4 == 0 {
		k = 388
		l = r
		n = q
		o = lX
		p = b
		goto c
	}
	ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yo = m.G9
	yp = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[186])))
	if yn != yo {
		goto ef
	}
	yq = m.Env.PyDict_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yq
eg:
	l1 = 0
	if l1 <= lZ {
		goto eh
	}
	d = 388
	c = a4
	e = r
	f = q
	g = l1
	h = b
	goto a
ef:
	yr = m.Env.PyObject_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yr
	goto eg
eh:
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < l2 {
		goto bw
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = l3
	if l3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bw:
	l4 = 0
	cu = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[187])))
	yt = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[85])))
	yu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[44])))
	yv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[188])))
	a5 = Fn6209(m, cu+710608, ys, l4, yt, yu, yv)
	a = m.M
	if a5 == 0 {
		k = 393
		l = r
		n = q
		o = l4
		p = b
		goto c
	}
	yw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yy = m.G9
	yz = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[189])))
	if yx != yy {
		goto ei
	}
	yA = m.Env.PyDict_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yA
ej:
	l7 = 0
	if l7 <= l6 {
		goto ek
	}
	d = 393
	c = a5
	e = r
	f = q
	g = l7
	h = b
	goto a
ei:
	yB = m.Env.PyObject_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yB
	goto ej
ek:
	l8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < l8 {
		goto bx
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = l9
	if l9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	ma = 0
	cv = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[190])))
	yD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	yE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[44])))
	yF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[191])))
	a6 = Fn6209(m, cv+710624, yC, ma, yD, yE, yF)
	a = m.M
	if a6 == 0 {
		k = 403
		l = r
		n = q
		o = ma
		p = b
		goto c
	}
	yG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yI = m.G9
	yJ = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[192])))
	if yH != yI {
		goto el
	}
	yK = m.Env.PyDict_SetItem(m, b, mb, a6)
	a = m.M
	mc = yK
em:
	md = 0
	if md <= mc {
		goto en
	}
	d = 403
	c = a6
	e = r
	f = q
	g = md
	h = b
	goto a
el:
	yL = m.Env.PyObject_SetItem(m, b, mb, a6)
	a = m.M
	mc = yL
	goto em
en:
	me = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	mg = 0
	cw = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[193])))
	yN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[85])))
	yO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44])))
	yP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[194])))
	aA = Fn6209(m, cw+710640, yM, mg, yN, yO, yP)
	a = m.M
	if aA == 0 {
		k = 424
		l = r
		n = q
		o = mg
		p = b
		goto c
	}
	yQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yR = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = d8
	mh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < mh {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = mh + 1
eo:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yT = m.G9
	yU = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[195])))
	if yS != yT {
		goto ep
	}
	yV = m.Env.PyDict_SetItem(m, b, mi, aA)
	a = m.M
	mj = yV
eq:
	mk = 0
	if mk <= mj {
		goto er
	}
	d = 424
	c = aA
	e = r
	f = q
	g = mk
	h = b
	goto a
ep:
	yW = m.Env.PyObject_SetItem(m, b, mi, aA)
	a = m.M
	mj = yW
	goto eq
er:
	ml = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ml {
		goto bz
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mm
	if mm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	mn = 0
	cx = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[196])))
	yY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[44])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[197])))
	aB = Fn6209(m, cx+710656, yX, mn, yY, yZ, y0)
	a = m.M
	if aB == 0 {
		k = 461
		l = r
		n = q
		o = mn
		p = b
		goto c
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	y2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = d9
	mo = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mo {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mo + 1
es:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y4 = m.G9
	y5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[198])))
	if y3 != y4 {
		goto et
	}
	y6 = m.Env.PyDict_SetItem(m, b, mp, aB)
	a = m.M
	mq = y6
eu:
	mr = 0
	if mr <= mq {
		goto ev
	}
	d = 461
	c = aB
	e = r
	f = q
	g = mr
	h = b
	goto a
et:
	y7 = m.Env.PyObject_SetItem(m, b, mp, aB)
	a = m.M
	mq = y7
	goto eu
ev:
	ms = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ms {
		goto bA
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mt
	if mt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	mu = 0
	cy = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[199])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[85])))
	za = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[44])))
	zb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[200])))
	a7 = Fn6209(m, cy+710672, y8, mu, y9, za, zb)
	a = m.M
	if a7 == 0 {
		k = 495
		l = r
		n = q
		o = mu
		p = b
		goto c
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	zd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ze = m.G9
	zf = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[201])))
	if zd != ze {
		goto ew
	}
	zg = m.Env.PyDict_SetItem(m, b, mv, a7)
	a = m.M
	mw = zg
ex:
	mx = 0
	if mx <= mw {
		goto ey
	}
	d = 495
	c = a7
	e = r
	f = q
	g = mx
	h = b
	goto a
ew:
	zh = m.Env.PyObject_SetItem(m, b, mv, a7)
	a = m.M
	mw = zh
	goto ex
ey:
	my = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < my {
		goto bB
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mz
	if mz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bB:
	mA = 0
	cz = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[202])))
	zj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[85])))
	zk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[44])))
	zl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[203])))
	a8 = Fn6209(m, cz+710688, zi, mA, zj, zk, zl)
	a = m.M
	if a8 == 0 {
		k = 536
		l = r
		n = q
		o = mA
		p = b
		goto c
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	zn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zo = m.G9
	zp = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[204])))
	if zn != zo {
		goto ez
	}
	zq = m.Env.PyDict_SetItem(m, b, mB, a8)
	a = m.M
	mC = zq
eA:
	mD = 0
	if mD <= mC {
		goto eB
	}
	d = 536
	c = a8
	e = r
	f = q
	g = mD
	h = b
	goto a
ez:
	zr = m.Env.PyObject_SetItem(m, b, mB, a8)
	a = m.M
	mC = zr
	goto eA
eB:
	mE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mE {
		goto bC
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mF
	if mF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bC:
	mG = 0
	cA = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[205])))
	zt = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[85])))
	zu = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[44])))
	zv = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[206])))
	a9 = Fn6209(m, cA+710704, zs, mG, zt, zu, zv)
	a = m.M
	if a9 == 0 {
		k = 551
		l = r
		n = q
		o = mG
		p = b
		goto c
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	zx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zy = m.G9
	zz = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[207])))
	if zx != zy {
		goto eC
	}
	zA = m.Env.PyDict_SetItem(m, b, mH, a9)
	a = m.M
	mI = zA
eD:
	mJ = 0
	if mJ <= mI {
		goto eE
	}
	d = 551
	c = a9
	e = r
	f = q
	g = mJ
	h = b
	goto a
eC:
	zB = m.Env.PyObject_SetItem(m, b, mH, a9)
	a = m.M
	mI = zB
	goto eD
eE:
	mK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mK {
		goto bD
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mL
	if mL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bD:
	mM = 0
	cB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[208])))
	zD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[85])))
	zE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[44])))
	zF = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[209])))
	ba = Fn6209(m, cB+710720, zC, mM, zD, zE, zF)
	a = m.M
	if ba == 0 {
		k = 566
		l = r
		n = q
		o = mM
		p = b
		goto c
	}
	zG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	zH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zI = m.G9
	zJ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[210])))
	if zH != zI {
		goto eF
	}
	zK = m.Env.PyDict_SetItem(m, b, mN, ba)
	a = m.M
	mO = zK
eG:
	mP = 0
	if mP <= mO {
		goto eH
	}
	d = 566
	c = ba
	e = r
	f = q
	g = mP
	h = b
	goto a
eF:
	zL = m.Env.PyObject_SetItem(m, b, mN, ba)
	a = m.M
	mO = zL
	goto eG
eH:
	mQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mQ {
		goto bE
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mR
	if mR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bE:
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[63])))
	bb = Fn6203(m, zN)
	a = m.M
	if bb == 0 {
		k = 593
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zO = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[211])))
	zP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mT == 0 {
		goto eI
	}
	zQ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, bb, mS)
	a = m.M
	bq = zQ
eJ:
	if bq != 0 {
		goto eK
	}
	d = 593
	c = bb
	e = r
	f = q
	g = 0
	h = b
	goto a
eI:
	zR = m.Env.PyObject_GetAttr(m, bb, mS)
	a = m.M
	bq = zR
	goto eJ
eK:
	mU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mU {
		goto bF
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mV
	if mV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bF:
	br = Fn6213(m, bq)
	a = m.M
	if br == 0 {
		k = 593
		l = r
		n = q
		o = bq
		p = b
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mW {
		goto bG
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mX
	if mX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bG:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zT = m.G9
	zU = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[212])))
	if zS != zT {
		goto eL
	}
	zV = m.Env.PyDict_SetItem(m, b, mY, br)
	a = m.M
	mZ = zV
eM:
	m0 = 0
	if m0 <= mZ {
		goto eN
	}
	d = 593
	c = br
	e = r
	f = q
	g = m0
	h = b
	goto a
eL:
	zW = m.Env.PyObject_SetItem(m, b, mY, br)
	a = m.M
	mZ = zW
	goto eM
eN:
	m1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < m1 {
		goto bH
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = m2
	if m2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bH:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[167])))
	bs = Fn6208(m, r, zY, q, b)
	a = m.M
	if bs == 0 {
		k = d6
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	m3 = 0
	m4 = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[44])))
	z1 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[167])))
	z2 = m.Env.PyDict_SetItem(m, z0, z1, bs)
	a = m.M
	if !(m3 <= z2) {
		d = 320
		c = bs
		e = r
		f = q
		g = m3
		h = b
		goto a
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < m5 {
		goto bI
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = m6
	if m6 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bI:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < m7 {
		goto bJ
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = m8
	if m8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m9 {
		goto bK
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = na
	if na != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nb {
		goto bL
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nc
	if nc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[213])))
	x = Fn6205(m, z4)
	a = m.M
	if x == 0 {
		i = 1
		j = 595
		goto b
	}
	y = Fn6206(m, x)
	a = m.M
	if y == 0 {
		nd = 0
		K = 595
		L = x
		N = nd
		O = nd
		goto f
	}
	ea = 595
	eb = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[214])))
	z5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[85])))
	z6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[215])))
	s = Fn6207(m, y, x, ne, ne, z5, z6)
	a = m.M
	if s == 0 {
		c7 = ea
		c8 = y
		c9 = x
		goto h
	}
	z7 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[213])))
	if x == nf {
		goto eO
	}
	ng = 0
	z8 = m.G1
	z9 = m.Env.PyDict_SetItemString(m, s, z8+83216, nf)
	a = m.M
	if z9 < ng {
		k = ea
		l = y
		n = x
		o = ng
		p = s
		goto c
	}
eO:
	nh = 0
	cC = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[216])))
	Ab = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	Ac = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[44])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[217])))
	bc = Fn6209(m, cC+710736, Aa, nh, Ab, Ac, Ad)
	a = m.M
	if bc == 0 {
		k = 598
		l = y
		n = x
		o = nh
		p = s
		goto c
	}
	Ae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ag = m.G9
	Ah = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[218])))
	if Af != Ag {
		goto eP
	}
	Ai = m.Env.PyDict_SetItem(m, s, ni, bc)
	a = m.M
	nj = Ai
eQ:
	nk = 0
	if nk <= nj {
		goto eR
	}
	d = 598
	c = bc
	e = y
	f = x
	g = nk
	h = s
	goto a
eP:
	Aj = m.Env.PyObject_SetItem(m, s, ni, bc)
	a = m.M
	nj = Aj
	goto eQ
eR:
	nl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bM:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		k = 610
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	nn = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[219])))
	Am = m.G5
	An = m.Env.PyDict_SetItem(m, ah, Al, Am)
	a = m.M
	if !(nn <= An) {
		d = 610
		c = ah
		e = y
		f = x
		g = nn
		h = s
		goto a
	}
	no = 0
	np = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[220])))
	Ap = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[51])))
	Aq = m.Env.PyDict_SetItem(m, ah, Ao, Ap)
	a = m.M
	if !(no <= Aq) {
		d = 610
		c = ah
		e = y
		f = x
		g = no
		h = s
		goto a
	}
	nq = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[221])))
	At = m.G5
	Au = m.Env.PyDict_SetItem(m, ah, As, At)
	a = m.M
	if !(nq <= Au) {
		d = 610
		c = ah
		e = y
		f = x
		g = nq
		h = s
		goto a
	}
	cD = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[222])))
	Aw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[85])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[44])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[223])))
	aC = Fn6209(m, cD+710752, Av, 0, Aw, Ax, Ay)
	a = m.M
	if aC == 0 {
		d = 610
		c = ah
		e = y
		f = x
		g = 0
		h = s
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ah
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE + 1
	if cE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	AA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AB = m.G9
	AC = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[224])))
	if AA != AB {
		goto eS
	}
	AD = m.Env.PyDict_SetItem(m, s, nr, aC)
	a = m.M
	ns = AD
eT:
	if 0 <= ns {
		goto eU
	}
	k = 610
	l = y
	n = x
	o = aC
	p = s
	goto c
eS:
	AE = m.Env.PyObject_SetItem(m, s, nr, aC)
	a = m.M
	ns = AE
	goto eT
eU:
	nt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nt {
		goto bN
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nu
	if nu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bN:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		k = 680
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[225])))
	AH = m.G30
	AI = m.Env.PyDict_SetItem(m, aD, AG, AH)
	a = m.M
	if !(0 <= AI) {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	cF = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[226])))
	AK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[85])))
	AL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	AM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[227])))
	ao = Fn6209(m, cF+710768, AJ, 0, AK, AL, AM)
	a = m.M
	if ao == 0 {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	AO = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ec
	nv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nv {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = nv + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = aD
	cG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG + 1
	if cG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	AP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AQ = m.G9
	AR = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[229])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, s, nw, ao)
	a = m.M
	nx = AS
eX:
	ny = 0
	if ny <= nx {
		goto eY
	}
	d = 680
	c = ao
	e = y
	f = x
	g = ny
	h = s
	goto a
eW:
	AT = m.Env.PyObject_SetItem(m, s, nw, ao)
	a = m.M
	nx = AT
	goto eX
eY:
	nz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nz {
		goto bO
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nA
	if nA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bO:
	nB = 0
	cH = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[230])))
	AV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[85])))
	AW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[44])))
	AX = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[231])))
	bd = Fn6209(m, cH+710784, AU, nB, AV, AW, AX)
	a = m.M
	if bd == 0 {
		k = 696
		l = y
		n = x
		o = nB
		p = s
		goto c
	}
	AY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	AZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A0 = m.G9
	A1 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[147])))
	if AZ != A0 {
		goto eZ
	}
	A2 = m.Env.PyDict_SetItem(m, s, nC, bd)
	a = m.M
	nD = A2
e0:
	nE = 0
	if nE <= nD {
		goto e1
	}
	d = 696
	c = bd
	e = y
	f = x
	g = nE
	h = s
	goto a
eZ:
	A3 = m.Env.PyObject_SetItem(m, s, nC, bd)
	a = m.M
	nD = A3
	goto e0
e1:
	nF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nF {
		goto bP
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nG
	if nG != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bP:
	nH = 0
	cI = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[232])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[85])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[44])))
	A7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[233])))
	be = Fn6209(m, cI+710800, A4, nH, A5, A6, A7)
	a = m.M
	if be == 0 {
		k = 699
		l = y
		n = x
		o = nH
		p = s
		goto c
	}
	A8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ba = m.G9
	Bb = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[150])))
	if A9 != Ba {
		goto e2
	}
	Bc = m.Env.PyDict_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bc
e3:
	nK = 0
	if nK <= nJ {
		goto e4
	}
	d = 699
	c = be
	e = y
	f = x
	g = nK
	h = s
	goto a
e2:
	Bd = m.Env.PyObject_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bd
	goto e3
e4:
	nL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bQ:
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[214])))
	bt = Fn6208(m, y, Bf, x, s)
	a = m.M
	if bt == 0 {
		k = ea
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	Bg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	nN = 0
	nO = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[44])))
	Bi = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[214])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bt)
	a = m.M
	if !(nN <= Bj) {
		d = 595
		c = bt
		e = y
		f = x
		g = nN
		h = s
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nP {
		goto bR
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nQ
	if nQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bR:
	nR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nR {
		goto bS
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nS
	if nS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bS:
	nT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nT {
		goto bT
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nU
	if nU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bT:
	nV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nV {
		goto bU
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nW
	if nW != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bU:
	Bk = m.G6
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = Bl
	X = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if X == 0 {
		i = 1
		j = 704
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nX {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = nX + 1
e5:
	ai = Fn6205(m, X)
	a = m.M
	if ai == 0 {
		nY = 0
		k = 704
		l = X
		n = X
		o = nY
		p = nY
		goto c
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nZ {
		goto bV
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n0
	if n0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bV:
	ap = Fn6206(m, ai)
	a = m.M
	if ap == 0 {
		K = 704
		L = X
		N = 0
		O = ai
		goto f
	}
	ed = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[92])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[85])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[234])))
	aE = Fn6207(m, ap, ai, n1, n1, Bm, Bn)
	a = m.M
	if aE == 0 {
		k = 704
		l = ap
		n = X
		o = 0
		p = ai
		goto c
	}
	if ai == X {
		goto e6
	}
	n2 = 0
	Bo = m.G1
	Bp = m.Env.PyDict_SetItemString(m, aE, Bo+83216, X)
	a = m.M
	if !(n2 <= Bp) {
		d = 704
		c = aE
		e = ap
		f = X
		g = n2
		h = ai
		goto a
	}
e6:
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto bW
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n4
	if n4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bW:
	n5 = 704
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[92])))
	bu = Fn6208(m, ap, Br, ai, aE)
	a = m.M
	if bu != 0 {
		goto cL
	}
	ee = n5
	ef = aE
	eg = ap
	eh = ai
	goto n
cM:
	oi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oi {
		goto g
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = oj
	if oj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto g
b1:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto g
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+61865)
	a = m.M
	goto g
b3:
	oS = 0
	goto b4
}
func Fn6387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, rn, b, c, de, ro, rp, fW, rq, rr, rs, rt, ru, fX, fY, rv int32
	var df, rw, aN, fZ, f0, rx, ry, rz, dg, U, rA, f1, rB, f2, rC, rD int32
	var dh, f3, f4, di, rE, rF, dj, dk, f5, f6, dl, dm, dn, f7, f8, ba int32
	var bb, f9, rG, rH, rI, bc, ga, gb, do, gc, gd, ge, rJ, gf, dp, gg int32
	var gh, rK, gi, rL, dq, dr, gj, gk, rM, gl, gm, gn, rN, ds, rO, aO int32
	var gp, gq, rP, rQ, rR, dt, bd, rS, rT, du, dv, gr, gs, dw, dx, dy int32
	var gt, gu, be, bf, rU, rV, rW, rX, bg, gv, gw, dz, gx, gy, gz, J int32
	var dA, rY, gA, gB, V, rZ, gC, gD, dB, bh, gE, r0, gF, gG, gH, W int32
	var gI, gJ, gK, bi, r1, X, gL, r2, dC, bj, gM, gN, gO, gP, aP, gQ int32
	var gR, gS, r3, r4, bk, gT, gU, gV, gW, gX, bl, gY, gZ, dD, g0, g1 int32
	var r5, dE, Y, r6, g2, dF, g3, dG, g4, r7, g5, Z, g6, bm, dH, g7 int32
	var r8, g8, g9, aQ, r9, sa, ha, hb, hc, hd, sb, sc, he, hf, sd, se int32
	var aa, hg, sf, aR, sg, sh, si, sj, sk, ar, hh, hi, sl, sm, hj, sn int32
	var so, sp, aS, bn, hk, dI, hl, hm, sq, sr, ss, hn, dJ, ho, hp, hq int32
	var hr, st, dK, dL, hs, su, dM, sv, aT, ht, hu, sw, sx, sy, dN, K int32
	var hv, sz, dO, sA, bo, hw, hx, sB, sC, sD, hy, sE, sF, dP, as, hz int32
	var hA, dQ, dR, hB, hC, ab, bp, bq, sG, sH, sI, sJ, br, hD, hE, dS int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, bs, hN, hO, hP, bt, hQ, hR, hS int32
	var ac, sK, hT, sL, hU, sM, sN, sO, hV, sP, sQ, sR, sS, at, hW, hX int32
	var hY, hZ, h0, aU, aV, L, bu, h1, h2, au, h3, bv, h4, h5, h6, bw int32
	var h7, h8, bx, h9, ia, ib, ic, sT, dT, sU, dU, by, E, id, ie, dV int32
	var ig, ih, ii, sV, sW, sX, sY, sZ, dW, ij, ik, s0, s1, s2, dX, s3 int32
	var s4, s5, dY, s6, s7, s8, il, im, s9, ta, tb, dZ, bz, in, io, d0 int32
	var ip, tc, d1, td, bA, iq, ir, te, tf, tg, is, it, th, iu, ti, tj int32
	var tk, d2, d3, iv, tl, tm, iw, ix, d4, tn, to, av, d5, iy, iz, d6 int32
	var d7, d8, iA, iB, N, bB, bC, tp, tq, tr, ts, ad, iC, tt, tu, iD int32
	var iE, d9, iF, iG, iH, iI, ea, iJ, iK, iL, iM, iN, eb, iO, iP, iQ int32
	var bD, iR, iS, bE, iT, iU, ec, ed, bF, bG, aw, iV, tv, tw, tx, ty int32
	var tz, tA, tB, iW, iX, iY, tC, tD, tE, iZ, tF, bH, tG, i0, i1, tH int32
	var i2, tI, tJ, tK, i3, i4, tL, ee, tM, aW, i5, i6, tN, tO, tP, i7 int32
	var F, tQ, i8, tR, i9, tS, tT, ef, eg, ja, jb, eh, tU, tV, ei, ej int32
	var jc, jd, ek, el, em, je, jf, bI, bJ, jg, tW, tX, tY, bK, jh, ji int32
	var en, jj, jk, bL, jl, tZ, jm, eo, jn, jo, bM, t0, ep, jp, jq, jr int32
	var t1, t2, t3, js, bN, jt, t4, t5, t6, ax, t7, t8, ju, eq, jv, jw int32
	var t9, ua, ub, jx, O, uc, ae, jy, ud, ue, uf, ug, ay, jz, jA, jB int32
	var jC, er, uh, ui, es, et, jD, jE, eu, ev, ew, jF, jG, bO, bP, uj int32
	var uk, ul, um, jH, jI, jJ, ex, jK, jL, jM, jN, ey, ez, jO, jP, un int32
	var jQ, uo, jR, up, uq, v, jS, jT, ur, jU, us, ut, uu, jV, uv, bQ int32
	var jW, jX, jY, jZ, eA, bR, j0, j1, j2, bS, j3, uw, ux, uy, uz, j4 int32
	var uA, j5, uB, uC, aX, eB, aY, uD, j6, j7, af, uE, j8, j9, eC, i int32
	var ka, uF, kb, kc, kd, ag, ke, kf, kg, bT, uG, eD, kh, uH, eE, eF int32
	var ki, kj, eG, eH, eI, kk, kl, bU, bV, km, uI, uJ, aZ, bW, kn, ko int32
	var eJ, kp, kq, kr, ks, kt, eK, ku, kv, uK, eL, P, uL, kw, a0, kx int32
	var bX, ky, uM, ah, w, x, bY, uN, kz, uO, kA, uP, uQ, bZ, eM, kB int32
	var kC, eN, b0, b1, uR, kD, uS, kE, uT, uU, kF, eO, kG, kH, kI, b2 int32
	var uV, kJ, uW, kK, uX, uY, y, kL, kM, uZ, u0, u1, kN, kO, eP, kP int32
	var kQ, kR, b3, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, u2, k3 int32
	var u3, k4, u4, eQ, k5, u5, u6, u7, ai, k6, b4, k7, k8, a1, k9, b5 int32
	var la, lb, lc, b6, ld, le, lf, b7, lg, lh, li, lj, u8, u9, az, b8 int32
	var va, lk, vb, vc, vd, ll, ve, vf, vg, vh, o, lm, ln, eR, lo, lp int32
	var lq, vi, vj, vk, vl, vm, eS, lr, ls, vn, vo, vp, eT, b9, lt, lu int32
	var lv, ca, lw, lx, ly, lz, lA, lB, cb, lC, lD, lE, lF, lG, lH, lI int32
	var vq, vr, lJ, vs, vt, vu, vv, aj, lK, lL, eU, lM, lN, lO, cc, lP int32
	var vw, lQ, cd, vx, vy, a2, ce, lR, lS, vz, vA, lT, lU, lV, lW, eV int32
	var lX, vB, eW, vC, cf, lY, lZ, vD, vE, vF, l3, l4, vG, l5, vH, vI int32
	var vJ, vK, l6, vL, vM, vN, eX, l7, eY, l8, vO, vP, eZ, l9, e0, ma int32
	var vQ, vR, mb, mc, e1, vS, vT, e2, e3, md, me, e4, e5, e6, mf, mg int32
	var cg, ch, vU, vV, vW, vX, vY, Q, mh, vZ, aA, ci, mi, mj, e7, mk int32
	var ml, mm, mn, e8, mo, mp, mq, mr, ms, mt, cj, mu, mv, a3, mw, mx int32
	var e9, aB, my, v0, v1, mz, mA, ck, mB, v2, mC, fa, mD, z, r, v3 int32
	var v4, v5, v6, fb, mE, v7, fc, mF, mG, fd, cl, fe, mH, v8, v9, wa int32
	var mI, mJ, mK, mL, wb, mM, aC, cm, mN, mO, mP, wc, mQ, ff, wd, mR int32
	var we, wf, a4, R, wg, mS, mT, ak, wh, mU, mV, fg, A, mW, wi, mX int32
	var mY, mZ, al, m0, m1, m2, cn, wj, m3, fh, wk, fi, fj, m4, m5, fk int32
	var fl, fm, m6, m7, co, cp, m8, wl, wm, a5, cq, m9, na, fn, nb, nc int32
	var nd, ne, nf, fo, ng, nh, wn, fp, S, wo, ni, cr, nj, fq, nk, wp int32
	var a6, aD, B, wq, nl, fr, wr, nm, ws, wt, C, nn, no, wu, wv, ww int32
	var np, nq, fs, nr, ns, nt, cs, nu, nv, nw, nx, ny, nz, nA, nB, nC int32
	var nD, wx, nE, wy, nF, wz, nG, wA, wB, wC, ct, nH, nI, nJ, cu, nK int32
	var nL, nM, cv, nN, nO, cw, nP, nQ, nR, nS, wD, wE, aE, cx, aF, wF int32
	var nT, wG, wH, wI, nU, wJ, wK, wL, wM, s, nV, nW, ft, nX, nY, nZ int32
	var wN, wO, wP, wQ, wR, fu, n0, n1, wS, wT, wU, fv, wV, wW, cy, n2 int32
	var n3, n4, cz, n5, n6, n7, n8, n9, oa, cA, wX, ob, cB, oc, od, oe int32
	var of, og, oh, wY, wZ, oi, w0, w1, w2, w3, aG, oj, ok, ol, om, on int32
	var w4, w5, oo, op, w6, w7, w8, w9, oq, cC, f, g, j, cD, or, os int32
	var cE, ot, ou, ov, cF, ow, ox, oy, cG, oz, oA, oB, cH, oC, oD, oE int32
	var cI, oF, oG, cJ, oH, G, xa, oI, oJ, fw, oK, a7, oL, fx, oM, H int32
	var I, fy, a8, oN, xb, xc, oO, oP, oQ, fz, oR, xd, oS, fA, cK, p int32
	var T, xe, xf, oT, xg, fB, oU, fC, oV, fD, oW, fE, fF, oX, xh, xi int32
	var xj, oY, oZ, o0, cL, o1, o2, o3, o4, o5, o6, o7, aH, cM, cN, xk int32
	var xl, cO, o8, o9, pa, pb, pc, pd, pe, am, cP, pf, pg, xm, ph, fG int32
	var xn, pi, xo, xp, D, t, xq, pj, pk, an, xr, pl, pm, pn, h, po int32
	var xs, pp, pq, ao, pr, ps, pt, cQ, xt, fH, pu, xu, fI, fJ, pv, pw int32
	var fK, fL, fM, px, py, cR, cS, pz, xv, xw, xx, cT, pA, pB, fN, pC int32
	var pD, pE, cU, pF, pG, pH, pI, xy, fO, ap, xz, pJ, fP, pK, fQ, pL int32
	var xA, aq, l, n, xB, pM, fR, xC, pN, xD, xE, aI, pO, pP, pQ, xF int32
	var xG, xH, xI, xJ, xK, pR, a9, cV, pS, pT, fS, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, xL, p6, xM, p7, xN, xO, xP, p8, xQ int32
	var xR, xS, xT, aJ, p9, qa, qb, qc, xU, xV, qd, qe, xW, xX, cW, qf int32
	var qg, qh, cX, qi, qj, qk, cY, ql, qm, qn, qo, aK, xY, xZ, cZ, x0 int32
	var qp, x1, x2, x3, qq, x4, x5, x6, x7, u, qr, qs, fT, qt, qu, qv int32
	var x8, x9, ya, yb, yc, fU, qw, qx, yd, ye, yf, fV, qy, qz, qA, c0 int32
	var qB, qC, qD, c1, qE, qF, qG, qH, c2, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, c3, qQ, qR, qS, qT, qU, qV, k, qW, c4, qX, qY, qZ, q0, q1 int32
	var q2, c5, q3, q4, c6, q5, q6, c7, q7, q8, d, e, c8, q9, ra, aL int32
	var aM, c9, rb, rc, da, rd, re, db, rf, rg, dc, rh, ri, yg, rj, dd int32
	var yh, rk, rl int32
	var rm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r9, sr, tb, tk, tx, tK, t6, ub, uy, u7, vJ, vN, wC, xl, xH
	q = 0
	rn = m.G0
	b = rn - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	de = b + 212
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ro {
	case 0:
		goto dc
	case 1:
		goto dd
	case 2:
		goto de
	default:
		rk = b
		rl = q
	}
df:
	m.G0 = rk + 256
	return rl
u:
	yh = *(*int32)(unsafe.Add(a, uint32(dd)+252))
	rk = dd
	rl = yh
	goto df
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	dd = b
	goto u
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c9 == 0 {
		goto v
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rb {
		goto v
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rc
	if rc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if da == 0 {
		goto w
	}
	rd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rd {
		goto w
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = re
	if re != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
w:
	db = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if db == 0 {
		goto x
	}
	rf = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rf {
		goto x
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rg
	if rg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
x:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dc == 0 {
		goto y
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rh {
		goto y
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ri
	if ri != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
y:
	yg = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if yg == 0 {
		goto k
	}
	rj = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, rj+72662, aM, rj+2050)
	a = m.M
	goto k
a:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c8 == 0 {
		aL = d
		aM = e
		goto d
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < q9 {
		aL = d
		aM = e
		goto d
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ra
	if ra != 0 {
		aL = d
		aM = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	aL = d
	aM = e
	goto d
b:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
	if f == cD {
		goto z
	}
	or = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < or {
		goto z
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = os
	if os != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE == 0 {
		goto A
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ot {
		goto A
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ou
	if ou != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
A:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ov
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF == ov {
		goto B
	}
	ow = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ow {
		goto B
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ox
	if ox != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
B:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oy
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG == oy {
		goto C
	}
	oz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < oz {
		goto C
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oA
	if oA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
C:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oB
	cH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cH == oB {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oC {
		goto D
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = oD
	if oD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
D:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oE
	cI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cI == oE {
		goto E
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oF {
		goto E
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oG
	if oG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
E:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cJ
	oH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = cJ
	if G == cJ {
		goto dg
	}
	xa = m.G5
	if G != xa {
		goto dh
	}
dg:
	if G == 0 {
		goto F
	}
	oI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oI {
		goto F
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oJ
	if oJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	oM = 0
	H = oM
	I = oM
	fy = cJ
di:
	Fn6345(m, j, b+232, b+224, b+228)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	xb = m.G20
	if oN == xb {
		goto dj
	}
	xc = m.G21
	if oN != xc {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	oO = 0
	oP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oP {
		fA = oO
		cK = oO
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = oP + 1
	oQ = 0
	fA = oQ
	cK = oQ
br:
	p = fA
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cK != 0 {
		goto dl
	}
	xe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xf = m.G20
	oT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if xe != xf {
		goto dm
	}
	if oT <= p {
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(xg+p<<2)))
	oU = *(*int32)(unsafe.Add(a, uint32(fB)))
	if oU < 1073741824 {
		fD = fB
		oW = oU
		goto bs
	}
	fE = fB
bt:
	pe = fE
	am = p + 1
dn:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pe
	if cP == 0 {
		goto G
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pf {
		goto G
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pg
	if pg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	xm = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[235])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xn = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if pi == 0 {
		goto do
	}
	xo = m.T0[pi].(func(*base.Module, int32, int32) int32)(m, fG, ph)
	a = m.M
	D = xo
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
	t = 252
	if D == 0 {
		k = t
		goto c
	}
	xq = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[150])))
	an = m.Env.X_PyType_Lookup(m, pj, pk)
	a = m.M
	if an == 0 {
		goto dq
	}
	xr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(xr)+136))
	if pl != 0 {
		goto dr
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		h = an
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = pm + 1
	h = an
bu:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = po
	xs = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[147])))
	ao = m.Env.X_PyType_Lookup(m, pp, pq)
	a = m.M
	if ao == po {
		goto ds
	}
	pr = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+136))
	if ps != 0 {
		goto dt
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pt {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = pt + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
	fH = ao
	pu = pr
dv:
	xu = m.G43
	if pu == xu {
		goto dw
	}
	cR = -2147483648
	cS = b + 196
H:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pz
	xv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xv
	xw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xx = Fn6204(m, xw, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = xx
	cT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cT == pz {
		goto I
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pA {
		goto I
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pB
	if pB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pC = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pC {
		goto bv
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pD
	if pD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bv:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pE
	cU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cU == pE {
		goto J
	}
	pF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pF {
		goto bw
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = pG
	if pG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pH {
		goto bx
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pI
	if pI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	xy = *(*int32)(unsafe.Add(a, uint32(j)+92))
	fO = xy
dx:
	ap = *(*int32)(unsafe.Add(a, uint32(fO)))
	if ap == 0 {
		goto dy
	}
	xz = m.G5
	if ap != xz {
		goto dz
	}
dy:
	pJ = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if pJ != 0 {
		fO = pJ
		goto dx
	}
	fP = 0
	aq = fP
	l = fP
	n = fP
dA:
	xB = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[236])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xC = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if pN == 0 {
		goto dB
	}
	xD = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, fR, pM)
	a = m.M
	aI = xD
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	if aI == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aI
	pO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = pO + 1
dD:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if pP != 0 {
		goto dE
	}
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pQ + 32258
	xF = m.G27
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_Format(m, xG, pQ+11032, b+16)
	a = m.M
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cW == 0 {
		goto K
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qf {
		goto K
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qg
	if qg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
K:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qh
	cX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cX == qh {
		goto L
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qi {
		goto L
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qj
	if qj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qk
	cY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cY == qk {
		goto M
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ql {
		goto M
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qm
	if qm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qn
	qo = m.G1
	Fn6214(m, qo+72637, 253, qo+2050)
	a = m.M
	Fn6345(m, j, b+240, b+244, b+248)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	xY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xZ
	cZ = m.Env.PyTuple_FromArray(m, b+192, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cZ
	if cZ == qn {
		goto N
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(x0)+64))
	if qp != 0 {
		goto dF
	}
	x1 = m.Env.PyObject_Call(m, h, cZ, int32(0))
	a = m.M
	u = x1
bz:
	qr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qr {
		goto bA
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qs
	if qs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bA:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	qt = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qt {
		goto bB
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = qu
	if qu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bB:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qv
	if u == qv {
		goto N
	}
	x8 = m.G31
	if u == x8 {
		goto bC
	}
	x9 = m.G30
	if u == x9 {
		goto bC
	}
	ya = m.G5
	if u != ya {
		goto dG
	}
bC:
	yb = m.G31
	fU = base.B2i32(u == yb)
dH:
	qw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < qw {
		goto bD
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = qx
	if qx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bD:
	if fU < 0 {
		goto N
	}
	if fU != 0 {
		goto dI
	}
	yd = m.Env.PyThreadState_Get(m)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6238(m, yd, aK, ye, yf)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fV
N:
	qP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c3 = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = aq
	if c3 == 0 {
		goto O
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qQ {
		goto O
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qR
	if qR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	qS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qS {
		goto P
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qT
	if qT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if l == 0 {
		k = t
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qU {
		k = t
		goto c
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qV
	if qV != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = t
c:
	qW = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c4 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = fy
	if c4 == 0 {
		goto Q
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qX {
		goto Q
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qY
	if qY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qZ {
		goto R
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = q0
	if q0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if H == 0 {
		goto S
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q1 {
		goto S
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q2
	if q2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 == 0 {
		goto T
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < q3 {
		goto T
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = q4
	if q4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c6 == 0 {
		goto U
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q5 {
		goto U
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = q6
	if q6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
U:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c7 == 0 {
		goto V
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < q7 {
		goto V
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = q8
	if q8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
V:
	d = j
	e = k
	goto a
m:
	f = cC
	g = 224
	goto b
n:
	cC = 0
	goto m
W:
	f = 0
	g = 231
	goto b
o:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oq
	f = oq
	g = aY
	goto b
X:
	f = 0
	g = 246
	goto b
Y:
	bF = ec
	bG = ed
Z:
	switch bF {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw != 0 {
		goto dL
	}
	iV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV + 53711
	tv = m.G27
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_Format(m, tw, iV+11032, b+48)
	a = m.M
	f = 0
	g = 227
	goto b
bE:
	rL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = m.Env.PySet_New(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dq
	if dq != 0 {
		goto dM
	}
	d = l1
	e = 214
	goto a
bF:
	rA = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[237])))
	rB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if f2 == 0 {
		goto dN
	}
	rC = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, U, f1)
	a = m.M
	dh = rC
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dh
	if dh != 0 {
		goto dP
	}
	d = l1
	e = 212
	goto a
bG:
	ec = 2
	ed = q
	goto Y
de:
	if l2 == 0 {
		goto X
	}
	goto bG
dd:
	if l2 == 0 {
		goto n
	}
	goto bG
dc:
	rp = m.G5
	if l2 == rp {
		goto dQ
	}
	fW = 193
	if l2 == 0 {
		d = l1
		e = fW
		goto a
	}
	rq = m.G1
	rr = m.G10
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	m.Env.PyErr_SetString(m, rs, rq+30419)
	a = m.M
	d = l1
	e = fW
	goto a
dQ:
	rt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ru = m.G5
	if rt == ru {
		goto bE
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fX
	fY = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[44])))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[62])))
	rw = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, rv, df, rw)
	a = m.M
	if aN == fX {
		goto dR
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aN
	U = aN
	goto bF
dR:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bH
	}
	rx = m.G11
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, f0, ry)
	a = m.M
	if rz != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d = l1
	e = 212
	goto a
bH:
	dg = Fn6217(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dg
	if dg != 0 {
		U = dg
		goto bF
	}
	d = l1
	e = 212
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bH
dN:
	rD = m.Env.PyObject_GetAttr(m, U, f1)
	a = m.M
	dh = rD
	goto dO
dP:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f3 {
		goto bI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f4
	if f4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rE = *(*int32)(unsafe.Add(a, uint32(di)+4))
	rF = m.G43
	if rE == rF {
		goto dU
	}
	ba = -2147483648
	bb = b + 212
aa:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rI = Fn6204(m, rH, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rI
	bc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bc == f9 {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ga {
		goto ab
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gb
	if gb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gc = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gc {
		goto bJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = gd
	if gd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ge != 0 {
		goto dV
	}
	aL = l1
	aM = 212
	goto d
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(di)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < f5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = f5 + 1
dW:
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < f6 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = f6 + 1
dX:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dk
	dm = 1
	dn = b + 208
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f7 {
		ba = dm
		bb = dn
		goto aa
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = f8
	if f8 != 0 {
		ba = dm
		bb = dn
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	ba = dm
	bb = dn
	goto aa
dV:
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gf = Fn6388(m, rJ, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gf
	if gf == 0 {
		d = l1
		e = 212
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gg {
		goto bK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = gh
	if gh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bK:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = rK
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gi
	goto bE
dM:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq
	gj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gj {
		goto bL
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gk
	if gk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = m.Env.PyObject_Size(m, rM)
	a = m.M
	if gl == -1 {
		d = l1
		e = 215
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gl
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[44])))
	ds = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[141])))
	rO = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, rN, ds, rO)
	a = m.M
	if aO == gm {
		goto dY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	bd = aO
d0:
	rS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	rT = m.G43
	if rS == rT {
		goto d1
	}
	be = -2147483647
	bf = b + 212
ac:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rX = Fn6204(m, rW, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = rX
	bg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bg == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gx {
		goto bM
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = gy
	if gy != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bM:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	J = 216
	dA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dA == gz {
		d = l1
		e = J
		goto a
	}
	rY = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[150])))
	V = m.Env.X_PyType_Lookup(m, gA, gB)
	a = m.M
	if V == 0 {
		goto d2
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(rZ)+136))
	if gC != 0 {
		goto d3
	}
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gD + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	bh = V
d5:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gE
	r0 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[147])))
	W = m.Env.X_PyType_Lookup(m, gG, gH)
	a = m.M
	if W == gE {
		goto d6
	}
	gI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+136))
	if gJ != 0 {
		goto d7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	X = W
	gL = gI
d9:
	r2 = m.G43
	if gL == r2 {
		goto ea
	}
	aP = X
	gQ = b + 212
	gR = -2147483648
eb:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gS
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r3
	r4 = Fn6204(m, aP, gQ, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r4
	bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bk == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gV {
		goto bN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gW
	if gW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gX
	bl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bl == gX {
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		goto bO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	g0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dE = r5
ec:
	Y = *(*int32)(unsafe.Add(a, uint32(dE)))
	if Y == 0 {
		goto ed
	}
	r6 = m.G5
	if Y != r6 {
		goto ee
	}
ed:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if g2 != 0 {
		dE = g2
		goto ec
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dF
	g5 = dF
	Z = dF
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[238])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[239])))
	if g7 < 1 {
		goto bQ
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if r8 != 16 {
		goto bQ
	}
	g8 = m.G1
	g9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[239]))) = g9
	aQ = *(*int32)(unsafe.Add(a, uint32(g8+821588+g9<<2)+1732))
	rm = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = rm
	*(*int64)(unsafe.Add(a, uint32(aQ))) = rm
	r9 = m.Env.PyObject_Init(m, aQ, bm)
	a = m.M
	m.Env.PyObject_GC_Track(m, aQ)
	a = m.M
	aa = aQ
eg:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dH
	hg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hg {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hg + 1
eh:
	sf = m.G2
	aR = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[53])))
	sh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[240])))
	si = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[241])))
	sj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[242])))
	sk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85])))
	ar = Fn6363(m, sg, sf+3539, sh, aa, si, sj, sk)
	a = m.M
	if ar == 0 {
		aS = aa
		goto ag
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto bR
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+60)))
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(sm)
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hj
	if sl == hj {
		goto ei
	}
	sn = m.G1
	so = m.G25
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	m.Env.PyErr_SetString(m, sp, sn+51657)
	a = m.M
	aU = 217
	aV = b + 244
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	L = aU
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bu == 0 {
		au = L
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		au = L
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h2
	if h2 != 0 {
		au = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = L
g:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h3
	bv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bv == h3 {
		goto ah
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ah
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = h6
	bw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bw == h6 {
		goto ai
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h7 {
		goto ai
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h8
	if h8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bx == 0 {
		goto aj
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < h9 {
		goto aj
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ia
	if ia != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aj:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ib
	ic = m.G1
	Fn6214(m, ic+72637, au, ic+2050)
	a = m.M
	Fn6345(m, l1, b+244, b+240, b+248)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sT
	dT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dT
	sU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sU
	dU = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dU
	if dU == ib {
		goto ak
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+232))
	E = Fn6211(m, by, dU)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < id {
		goto bS
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ie
	if ie != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ig = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ig {
		goto bT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = ih
	if ih != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bT:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ii
	if E == ii {
		goto ak
	}
	sV = m.G31
	if E == sV {
		goto bU
	}
	sW = m.G30
	if E == sW {
		goto bU
	}
	sX = m.G5
	if E != sX {
		goto ej
	}
bU:
	sY = m.G31
	dW = base.B2i32(E == sY)
ek:
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto bV
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bV:
	if dW < 0 {
		goto ak
	}
	if dW != 0 {
		goto el
	}
	s0 = m.Env.PyThreadState_Get(m)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6238(m, s0, s1, dT, s2)
	a = m.M
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dX
ak:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6346(m, l1, Z, s3, s4)
	a = m.M
	d = l1
	e = J
	goto a
dY:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bW
	}
	rP = m.G11
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_GivenExceptionMatches(m, gq, rQ)
	a = m.M
	if rR != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	d = l1
	e = 216
	goto a
bW:
	dt = Fn6217(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	if dt != 0 {
		bd = dt
		goto d0
	}
	d = l1
	e = 216
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
d1:
	du = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gr {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gr + 1
en:
	gs = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gs {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gs + 1
eo:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dv
	dx = 2
	dy = b + 208
	gt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gt {
		be = dx
		bf = dy
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = gu
	if gu != 0 {
		be = dx
		bf = dy
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	be = dx
	bf = dy
	goto ac
al:
	il = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if il != 0 {
		goto ep
	}
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = im + 73892
	s9 = m.G27
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, im+11032, b)
	a = m.M
	d = l1
	e = 222
	goto a
ei:
	sq = m.G5
	sr = Fn6230(m, ar, sq, b+208)
	a = m.M
	ss = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(ss)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hn
	if hn != 0 {
		goto eq
	}
	L = 217
	goto q
ag:
	bn = 218
	hk = m.G1
	Fn6214(m, hk+28870, bn, hk+2050)
	a = m.M
	dI = b + 236
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		aU = bn
		aV = dI
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		aU = bn
		aV = dI
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aU = bn
	aV = dI
	goto p
d2:
	sd = m.G4
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	m.Env.PyErr_SetObject(m, se, gB)
	a = m.M
	d = l1
	e = J
	goto a
d3:
	dB = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, V, dA, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dB
	if dB == 0 {
		d = l1
		e = J
		goto a
	}
	bh = dB
	goto d5
af:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		d = l1
		e = J
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		d = l1
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = l1
	e = J
	goto a
d6:
	sb = m.G4
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	m.Env.PyErr_SetObject(m, sc, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	goto af
d7:
	bi = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, W, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == 0 {
		goto af
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	X = bi
	gL = r1
	goto d9
ea:
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	bj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gM + 1
er:
	gN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gN {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto bX
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	aP = bj
	gQ = b + 208
	gR = 1
	goto eb
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Y
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g3 + 1
et:
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < g4 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = g4 + 1
eu:
	r7 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	g5 = r7
	Z = dG
	goto ef
bQ:
	sa = *(*int32)(unsafe.Add(a, uint32(bm)+152))
	ha = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, bm, 0)
	a = m.M
	if ha != 0 {
		aa = ha
		goto eg
	}
	hb = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < hc {
		aS = hb
		goto ag
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = hc + 1
	aS = hd
	goto ag
eq:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ho = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ho {
		goto bY
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hp
	if hp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bY:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hr
	st = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = m.Env.PyNumber_Subtract(m, st, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	if dK == 0 {
		L = 220
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dK
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dL
	hs = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[44])))
	dM = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[151])))
	sv = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, su, dM, sv)
	a = m.M
	if aT == dL {
		goto ev
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ht + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aT
	K = aT
ex:
	hv = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[44])))
	dO = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[70])))
	sA = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dO, sA)
	a = m.M
	if bo == 0 {
		goto ey
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hw {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hw + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
eA:
	sE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	sF = m.G43
	if sE == sF {
		goto eB
	}
	ab = K
	bp = -2147483646
	bq = b + 212
am:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sI
	sJ = Fn6204(m, ab, bq, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sJ
	br = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if br == 0 {
		goto an
	}
	hD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hF {
		goto bZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = hG
	if hG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hH {
		goto b0
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hI
	if hI != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hJ != 0 {
		goto eC
	}
	L = 221
	goto q
ev:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto b1
	}
	sw = m.G11
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, hu, sx)
	a = m.M
	if sy != 0 {
		goto eD
	}
	aU = 221
	aV = b + 240
	goto p
b1:
	dN = Fn6217(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dN
	if dN != 0 {
		K = dN
		goto ex
	}
	L = 221
	goto q
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
ey:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto b2
	}
	sB = m.G11
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, hx, sC)
	a = m.M
	if sD != 0 {
		goto eE
	}
	au = 221
	goto g
b2:
	hy = Fn6217(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hy
	if hy != 0 {
		goto eA
	}
	au = 221
	goto g
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
eB:
	dP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dP
	as = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hz + 1
eF:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hA + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	dQ = 3
	dR = b + 208
	hB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hB {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	if hC != 0 {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ab = as
	bp = dQ
	bq = dR
	goto am
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hJ
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hK
	if Z == hK {
		goto ao
	}
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto ao
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bs == 0 {
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hN {
		goto ap
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hO
	if hO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ap:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hP
	bt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bt == hP {
		goto aq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hQ {
		goto aq
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hR
	if hR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aq:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hS
	ac = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ac == hS {
		goto al
	}
	sK = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[243])))
	sL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(sL)+64))
	if hU != 0 {
		goto eH
	}
	sM = m.Env.PyObject_Call(m, ac, hT, int32(0))
	a = m.M
	at = sM
b3:
	hW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hW {
		goto b4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hX
	if hX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b4:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hY
	if at == hY {
		d = l1
		e = J
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto b5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	goto al
eH:
	sN = m.G1
	sO = m.Env.Py_EnterRecursiveCall(m, sN+15237)
	a = m.M
	if sO != 0 {
		goto b6
	}
	hV = m.T0[hU].(func(*base.Module, int32, int32, int32) int32)(m, ac, hT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hV != 0 {
		at = hV
		goto b3
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP != 0 {
		goto b6
	}
	sQ = m.G1
	sR = m.G12
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	m.Env.PyErr_SetString(m, sS, sQ+46857)
	a = m.M
b6:
	at = 0
	goto b3
el:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn6185(m, s5)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	Fn6185(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dY
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6185(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dY
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6346(m, l1, Z, s7, s8)
	a = m.M
	goto al
ej:
	sZ = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	dW = sZ
	goto ek
ep:
	dZ = m.Env.PySequence_List(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if dZ == 0 {
		aL = l1
		aM = 222
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ
	if bz == 0 {
		goto ar
	}
	in = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < in {
		goto ar
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = io
	if io != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ar:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d0
	ip = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[44])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[153])))
	td = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, d1, td)
	a = m.M
	if bA == d0 {
		goto eI
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iq {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
eK:
	th = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if th != 0 {
		goto eL
	}
	iu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iu + 32258
	ti = m.G27
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_Format(m, tj, iu+11032, b+32)
	a = m.M
	cC = 0
	goto m
eI:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto b7
	}
	te = m.G11
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, ir, tf)
	a = m.M
	if tg != 0 {
		goto eM
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = is
	cC = is
	goto m
b7:
	it = Fn6217(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = it
	if it == 0 {
		goto n
	}
	goto eK
eM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
eL:
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d2
	if d2 == 0 {
		f = 0
		g = 225
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iv {
		iw = d3
		ix = d2
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iv + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iw = tl
	ix = tm
eN:
	*(*int32)(unsafe.Add(a, uint32(ix)+16)) = iw
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tn = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	to = m.G43
	if tn == to {
		goto eO
	}
	N = 0
	bB = -2147483646
	bC = b + 208 | 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	tp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = tr
	ts = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[244])))
	if ad == 0 {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC + 1
eP:
	tt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tu = m.Env.PyObject_Vectorcall(m, tt, bC, bB, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tu
	if N == 0 {
		goto at
	}
	iD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iD {
		goto at
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iE
	if iE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iF = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iF {
		goto b8
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iG
	if iG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iH {
		goto b9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iI
	if iI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b9:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+244))
	iJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iJ {
		goto ca
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iK
	if iK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ca:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iM == iL {
		goto n
	}
	iN = Fn6390(m, l0, iM, b+252)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iO = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iO {
		goto cb
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = iP
	if iP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cb:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iQ
	if iN == 1 {
		goto eQ
	}
	if iN != 0 {
		cC = iQ
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iR {
		goto cc
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iS
	if iS != 0 {
		goto cc
	}
	ec = 0
	ed = bD
	goto Y
eO:
	av = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iy + 1
eR:
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iz {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iz + 1
eS:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	d7 = 3
	d8 = b + 208
	iA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iA {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iB
	if iB != 0 {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	N = av
	bB = d7
	bC = d8
	goto as
cc:
	ec = 1
	ed = bD
	goto Y
eQ:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iT {
		goto au
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iU
	if iU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dd = b
	goto u
eT:
	w8 = m.G4
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	m.Env.PyErr_SetObject(m, w9, j7)
	a = m.M
	goto o
eU:
	bF = 0
	bG = a3
	goto Z
eV:
	bF = 2
	goto Z
eW:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	my = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	v0 = m.G20
	if my == v0 {
		goto eX
	}
	v1 = m.G21
	if my != v1 {
		goto eY
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	mz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mz {
		mA = 0
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz + 1
	mA = 0
eZ:
	fa = mA
	mD = 0
	z = aB
e0:
	r = mD
h:
	if fa != 0 {
		goto e1
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v4 = m.G20
	if v3 != v4 {
		goto e2
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v5 <= r {
		goto r
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(v6+r<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if mE < 1073741824 {
		mG = mE
		fd = fb
		goto cd
	}
	cl = fb
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	mM = cl
	aC = r + 1
e3:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mM
	if cm == 0 {
		goto av
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mN {
		goto av
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mO
	if mO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mP
	wc = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[235])))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wd = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if mR == mP {
		goto e4
	}
	we = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ff, mQ)
	a = m.M
	a4 = we
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a4
	R = 252
	if a4 == 0 {
		d = l1
		e = R
		goto a
	}
	wg = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[150])))
	ak = m.Env.X_PyType_Lookup(m, mS, mT)
	a = m.M
	if ak == 0 {
		goto e6
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(wh)+136))
	if mU != 0 {
		goto e7
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mV {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = mV + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ak
	A = ak
e9:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	wi = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[147])))
	al = m.Env.X_PyType_Lookup(m, mY, mZ)
	a = m.M
	if al == mW {
		goto fa
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+136))
	if m1 != 0 {
		goto fb
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m2 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = m2 + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = al
	m3 = m0
	fh = al
fd:
	wk = m.G43
	if m3 == wk {
		goto fe
	}
	co = -2147483648
	cp = de
aw:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = m8
	wl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a5 = Fn6204(m, wm, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	cq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cq == m8 {
		goto ax
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto ax
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto cf
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
cf:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nd
	if a5 == nd {
		goto ay
	}
	ne = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ne {
		goto cg
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nf
	if nf != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ng = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ng {
		goto ch
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nh
	if nh != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	wn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fp = wn
ff:
	S = *(*int32)(unsafe.Add(a, uint32(fp)))
	if S == 0 {
		goto fg
	}
	wo = m.G5
	if S != wo {
		goto fh
	}
fg:
	ni = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if ni != 0 {
		fp = ni
		goto ff
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	a6 = cr
	aD = cr
	B = cr
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aD
	wq = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[236])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wr = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if nm == 0 {
		goto fj
	}
	ws = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, fr, nl)
	a = m.M
	C = ws
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
	nn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nn {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = nn + 1
fl:
	no = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if no == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	ww = m.Env.PyObject_VectorcallMethod(m, wv, b+208, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ww
	np = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < np {
		goto ci
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nq
	if nq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nr {
		goto cj
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ns
	if ns != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cj:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nt
	cs = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cs == nt {
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nu {
		goto ck
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nv
	if nv != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ck:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nw
	if B == nw {
		goto az
	}
	nx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nx {
		goto az
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ny
	if ny != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	if a6 == 0 {
		goto aA
	}
	nz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nz {
		goto aA
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nA
	if nA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aA:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	if aD == nB {
		goto aB
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nC {
		goto aB
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nD
	if nD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	wx = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[243])))
	wy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(wy)+64))
	if nF != 0 {
		goto fn
	}
	wz = m.Env.PyObject_Call(m, A, nE, int32(0))
	a = m.M
	aG = wz
cl:
	oj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oj {
		goto cm
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ok
	if ok != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cm:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ol
	if aG == ol {
		d = l1
		e = R
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cn
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	r = aC
	goto h
aC:
	bF = 1
	bG = e9
	goto Z
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto eV
dJ:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	e9 = bG
	goto aC
dL:
	ty = m.G31
	if aw == ty {
		goto co
	}
	tz = m.G30
	if aw == tz {
		goto co
	}
	tA = m.G5
	if aw != tA {
		goto fo
	}
co:
	tB = m.G31
	iY = base.B2i32(aw == tB)
fp:
	if iY == 0 {
		goto eW
	}
	tC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tD = m.G5
	if tC != tD {
		goto fq
	}
	tE = m.G5
	iZ = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < iZ {
		goto fr
	}
	tF = m.G5
	*(*int32)(unsafe.Add(a, uint32(tF))) = iZ + 1
fr:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = tG
	if bH == 0 {
		goto s
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i0 {
		goto s
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i1
	if i1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bN == 0 {
		jt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jt + 32258
		t4 = m.G27
		t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
		t6 = m.Env.PyErr_Format(m, t5, jt+11032, b+80)
		a = m.M
		f = 0
		g = 237
		goto b
	}
	un = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[246])))
	uo = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jR == 0 {
		goto fs
	}
	up = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, bN, jQ)
	a = m.M
	v = up
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	jS = 237
	if v != 0 {
		goto fu
	}
	f = 0
	g = jS
	goto b
fv:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[89])))
	ju = Fn6203(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ju
	eq = 233
	if ju == ax {
		f = ax
		g = eq
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jv != 0 {
		goto fw
	}
	jw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jw + 53711
	t9 = m.G27
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, jw+11032, b+176)
	a = m.M
	f = ax
	g = 235
	goto b
fq:
	tH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tH != 0 {
		goto fx
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i2 + 65051
	tI = m.G27
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, i2+11032, b+160)
	a = m.M
	goto W
fy:
	f = iW
	g = 227
	goto b
fo:
	iW = 0
	iX = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if iX < iW {
		goto fy
	}
	iY = iX
	goto fp
fx:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i3
	i4 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[44])))
	ee = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[62])))
	tM = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, tL, ee, tM)
	a = m.M
	if aW == i3 {
		goto fz
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i5 {
		F = aW
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = i5 + 1
	F = aW
cp:
	tQ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[237])))
	tR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if i9 == 0 {
		goto fA
	}
	tS = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, F, i8)
	a = m.M
	ef = tS
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ef
	eg = 231
	if ef == 0 {
		f = F
		g = eg
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ja {
		goto cq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jb
	if jb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tU = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	tV = m.G43
	if tU != tV {
		bI = de
		bJ = -2147483648
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = jc + 1
fC:
	jd = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jd {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jd + 1
fD:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ej
	el = 1
	em = b + 208
	je = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < je {
		bI = em
		bJ = el
		goto aD
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jf
	if jf != 0 {
		bI = em
		bJ = el
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	bI = em
	bJ = el
aD:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jg
	tW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tY = Fn6204(m, tX, bI, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tY
	bK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bK == jg {
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jh {
		goto aE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ji
	if ji != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jj {
		goto cr
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jk
	if jk != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cr:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bL
	jl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jl == bL {
		f = bL
		g = eg
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jm = Fn6391(m, tZ, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jm
	if jm == 0 {
		f = bL
		g = eg
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jn = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jn {
		goto cs
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jo
	if jo != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cs:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t0
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if bM == ep {
		goto aF
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jp {
		goto aF
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jq
	if jq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aF:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jr
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[50])))
	js = Fn6392(m, t2, t3)
	a = m.M
	if jr <= js {
		goto fE
	}
	f = ep
	g = 232
	goto b
fz:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fF
	}
	tN = m.G11
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = m.Env.PyErr_GivenExceptionMatches(m, i6, tO)
	a = m.M
	if tP == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	i7 = Fn6217(m, ee)
	a = m.M
	if i7 == 0 {
		goto W
	}
	F = i7
	goto cp
fA:
	tT = m.Env.PyObject_GetAttr(m, F, i8)
	a = m.M
	ef = tT
	goto fB
fE:
	if js != 0 {
		goto fv
	}
	goto s
fw:
	jx = m.Env.PyObject_Size(m, jv)
	a = m.M
	if jx == -1 {
		f = ax
		g = 235
		goto b
	}
	O = Fn6393(m, jx)
	a = m.M
	if O == 0 {
		f = ax
		g = 235
		goto b
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = Fn6393(m, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ae
	if ae == 0 {
		f = O
		g = 235
		goto b
	}
	jy = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	uf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	ug = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ay = Fn6394(m, b+208, uf+ug+25)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ay
	if ay == 0 {
		f = O
		g = 234
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jz {
		goto ct
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jA
	if jA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ct:
	jB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jB {
		goto cu
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jC
	if jC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uh = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ui = m.G43
	if uh != ui {
		bO = -2147483647
		bP = b + 196
		goto aG
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	et = *(*int32)(unsafe.Add(a, uint32(er)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jD {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jD + 1
fG:
	jE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jE {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jE + 1
fH:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = et
	ev = 2
	ew = b + 192
	jF = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jF {
		bO = ev
		bP = ew
		goto aG
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = jG
	if jG != 0 {
		bO = ev
		bP = ew
		goto aG
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	bO = ev
	bP = ew
aG:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ay
	uk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ul = Fn6204(m, uk, bP, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6185(m, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jH {
		goto cv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jI
	if jI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cv:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jJ
	ex = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jK {
		goto cw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = jL
	if jL != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jN == jM {
		f = jJ
		g = eq
		goto b
	}
	ey = 0
	Fn6248(m, jN, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jO = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jO {
		goto cx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = jP
	if jP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f = ey
	g = eq
	goto b
fs:
	uq = m.Env.PyObject_GetAttr(m, bN, jQ)
	a = m.M
	v = uq
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
	jT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jT {
		jU = v
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jT + 1
	ur = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jU = ur
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jU
	us = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = us
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[161])))
	jV = 0
	uv = m.Env.PyObject_VectorcallMethod(m, uu, b+208, int32(-2147483646), jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uv
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bQ == jV {
		goto aH
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jW {
		goto aH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jX
	if jX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jY {
		goto cy
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jZ
	if jZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cy:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eA
	bR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bR == eA {
		f = eA
		g = jS
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j0 {
		goto cz
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j1
	if j1 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cz:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bS == 0 {
		j3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = j3 + 32258
		uw = m.G27
		ux = *(*int32)(unsafe.Add(a, uint32(uw)))
		uy = m.Env.PyErr_Format(m, ux, j3+11032, b+96)
		a = m.M
		f = j2
		g = 239
		goto b
	}
	uz = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[249])))
	uA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(uA)+72))
	if j5 == 0 {
		goto fJ
	}
	uB = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bS, j4)
	a = m.M
	aX = uB
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aX
	eB = 0
	aY = 239
	if aX == eB {
		f = eB
		g = aY
		goto b
	}
	uD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[150])))
	af = m.Env.X_PyType_Lookup(m, j6, j7)
	a = m.M
	if af == 0 {
		goto eT
	}
	uE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(uE)+136))
	if j8 != 0 {
		goto fL
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j9 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = j9 + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = af
	i = af
fN:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	uF = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[147])))
	ag = m.Env.X_PyType_Lookup(m, kc, kd)
	a = m.M
	if ag == ka {
		goto fO
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+136))
	if kf != 0 {
		goto fP
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kg + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ag
	eD = ag
	kh = ke
fR:
	uH = m.G43
	if kh != uH {
		bU = -2147483648
		bV = de
		goto aI
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ki {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ki + 1
fS:
	kj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kj {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kj + 1
fT:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eF
	eH = 1
	eI = b + 208
	kk = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kk {
		bU = eH
		bV = eI
		goto aI
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kl
	if kl != 0 {
		bU = eH
		bV = eI
		goto aI
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	bU = eH
	bV = eI
aI:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = km
	uI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aZ = Fn6204(m, uJ, bV, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bW == km {
		goto aJ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kn {
		goto aJ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ko
	if ko != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kp {
		goto cA
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kq
	if kq != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cA:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kr
	if aZ == kr {
		goto aK
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ks {
		goto cB
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kt
	if kt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ku = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ku {
		goto cC
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kv
	if kv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eL = uK
fU:
	P = *(*int32)(unsafe.Add(a, uint32(eL)))
	if P == 0 {
		goto fV
	}
	uL = m.G5
	if P != uL {
		goto fW
	}
fV:
	kw = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if kw != 0 {
		eL = kw
		goto fU
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	ah = a0
	w = a0
	x = a0
fX:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY == 0 {
		eQ = 240
		goto aL
	}
	uN = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[250])))
	uO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if kA == 0 {
		goto fY
	}
	uP = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, bY, kz)
	a = m.M
	bZ = uP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bZ
	if bZ == 0 {
		ai = 240
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ
	kB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kB {
		goto cD
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kC
	if kC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cD:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eN
	b0 = m.Env.PyList_New(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b0
	if b0 == eN {
		ai = 241
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b1 == 0 {
		eQ = 241
		goto aL
	}
	uR = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[250])))
	uS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(uS)+76))
	if kE == 0 {
		goto f0
	}
	uT = m.T0[kE].(func(*base.Module, int32, int32, int32) int32)(m, b1, kD, b0)
	a = m.M
	kF = uT
f1:
	if kF < 0 {
		ai = 241
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kG = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kG {
		goto cE
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = kH
	if kH != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cE:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kI
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b2 == kI {
		eQ = 242
		goto aL
	}
	uV = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[246])))
	uW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if kK == 0 {
		goto f2
	}
	uX = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, b2, kJ)
	a = m.M
	y = uX
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
	if y == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kL + 1
f4:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kM
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	u1 = m.Env.PyObject_VectorcallMethod(m, u0, b+208, int32(-2147483647), kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u1
	kN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kN {
		goto cG
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kO
	if kO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kP = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kP {
		goto cH
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = kQ
	if kQ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cH:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kR
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b3 == kR {
		goto cF
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kS {
		goto cI
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	if kT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cI:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kU
	if x == kU {
		goto aM
	}
	kV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kV {
		goto aM
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kW
	if kW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kX
	if ah == kX {
		goto aN
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kY {
		goto aN
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kZ
	if kZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k0
	if w == k0 {
		goto aO
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k1 {
		goto aO
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = k2
	if k2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	u2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[243])))
	u3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(u3)+64))
	if k4 != 0 {
		goto f5
	}
	u4 = m.Env.PyObject_Call(m, i, k3, int32(0))
	a = m.M
	aj = u4
aP:
	lK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lK {
		goto cJ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lL
	if lL != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cJ:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eU
	if aj == eU {
		f = eU
		g = aY
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lM {
		goto i
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lN
	if lN != 0 {
		goto i
	}
	lO = aj
f6:
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
i:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	lP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lP {
		lQ = cc
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = lP + 1
	vw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lQ = vw
f7:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lQ
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[252])))
	a2 = m.Env.PyObject_VectorcallMethod(m, vy, b+208, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	ce = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ce == cd {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if a2 != 0 {
		goto f8
	}
	f = cd
	g = 245
	goto b
fJ:
	uC = m.Env.PyObject_GetAttr(m, bS, j4)
	a = m.M
	aX = uC
	goto fK
fL:
	eC = m.T0[j8].(func(*base.Module, int32, int32, int32) int32)(m, af, aX, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	if eC == 0 {
		f = eB
		g = aY
		goto b
	}
	i = eC
	goto fN
f8:
	lV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lV {
		goto cK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lW
	if lW != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cK:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eV
	lX = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[44])))
	eW = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[153])))
	vC = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vB, eW, vC)
	a = m.M
	if cf == eV {
		goto f9
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lY {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lY + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cf
gb:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if vG != 0 {
		goto gc
	}
	l5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5 + 32258
	vH = m.G27
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_Format(m, vI, l5+11032, b+112)
	a = m.M
	goto X
aK:
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lT {
		goto o
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lU
	if lU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto o
fO:
	vz = m.G4
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	m.Env.PyErr_SetObject(m, vA, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aK
fP:
	bT = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, ag, kb, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bT
	if bT == 0 {
		goto aK
	}
	uG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eD = bT
	kh = uG
	goto fR
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = P
	kx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kx {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kx + 1
gd:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	ky = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ky {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ky + 1
ge:
	uM = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	ah = P
	w = uM
	x = bX
	goto fX
f5:
	vq = m.G1
	vr = m.Env.Py_EnterRecursiveCall(m, vq+15237)
	a = m.M
	if vr != 0 {
		aj = 0
		goto aP
	}
	lJ = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, i, k3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lJ != 0 {
		aj = lJ
		goto aP
	}
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs != 0 {
		goto gf
	}
	vt = m.G1
	vu = m.G12
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	m.Env.PyErr_SetString(m, vv, vt+46857)
	a = m.M
gf:
	aj = 0
	goto aP
j:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k9
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b5 == k9 {
		goto aR
	}
	la = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < la {
		goto aR
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lb
	if lb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if b6 == lc {
		goto aS
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ld {
		goto aS
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = le
	if le != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aS:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lf
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b7 == lf {
		goto aT
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lg {
		goto aT
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lh
	if lh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aT:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = li
	lj = m.G1
	Fn6214(m, lj+72637, a1, lj+2050)
	a = m.M
	Fn6345(m, l1, b+236, b+248, b+204)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u9
	az = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	b8 = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b8
	if b8 == li {
		goto aU
	}
	va = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(va)+64))
	if lk != 0 {
		goto gg
	}
	vb = m.Env.PyObject_Call(m, i, b8, int32(0))
	a = m.M
	o = vb
aV:
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lm {
		goto cL
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ln
	if ln != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lo = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lo {
		goto cM
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lp
	if lp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cM:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lq
	if o == lq {
		goto aU
	}
	vi = m.G31
	if o == vi {
		goto cN
	}
	vj = m.G30
	if o == vj {
		goto cN
	}
	vk = m.G5
	if o != vk {
		goto gh
	}
cN:
	vl = m.G31
	eS = base.B2i32(o == vl)
gi:
	lr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lr {
		goto cO
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ls
	if ls != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cO:
	if eS < 0 {
		goto aU
	}
	if eS != 0 {
		goto gj
	}
	vn = m.Env.PyThreadState_Get(m)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6238(m, vn, vo, vp, az)
	a = m.M
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
aU:
	Fn6346(m, l1, x, ah, w)
	a = m.M
	f = 0
	g = aY
	goto b
t:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k6
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b4 == k6 {
		a1 = ai
		goto j
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k7 {
		a1 = ai
		goto j
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k8
	if k8 != 0 {
		a1 = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	a1 = ai
	goto j
aL:
	k5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k5 + 32258
	u5 = m.G27
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_Format(m, u6, k5+11032, b+144)
	a = m.M
	ai = eQ
	goto t
fY:
	uQ = m.Env.PyObject_GetAttr(m, bY, kz)
	a = m.M
	bZ = uQ
	goto fZ
f0:
	uU = m.Env.PyObject_SetAttr(m, b1, kD, b0)
	a = m.M
	kF = uU
	goto f1
f2:
	uY = m.Env.PyObject_GetAttr(m, b2, kJ)
	a = m.M
	y = uY
	goto f3
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = 242
	goto j
gj:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b9 == 0 {
		goto aW
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lt {
		goto aW
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lu
	if lu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == lv {
		goto aX
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lw {
		goto aX
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lx
	if lx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aX:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ly
	if az == ly {
		goto aY
	}
	lz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lz {
		goto aY
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lA
	if lA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aY:
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = ah
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lC
	if cb == lC {
		goto aZ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lD {
		goto aZ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lE
	if lE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aZ:
	if x == 0 {
		goto a0
	}
	lF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lF {
		goto a0
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lG
	if lG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	if w == 0 {
		goto i
	}
	lH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lH {
		goto i
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lI
	if lI == 0 {
		lO = w
		goto f6
	}
	goto i
gg:
	vc = m.G1
	vd = m.Env.Py_EnterRecursiveCall(m, vc+15237)
	a = m.M
	if vd != 0 {
		o = 0
		goto aV
	}
	ll = m.T0[lk].(func(*base.Module, int32, int32, int32) int32)(m, i, b8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ll != 0 {
		o = ll
		goto aV
	}
	ve = m.Env.PyErr_Occurred(m)
	a = m.M
	if ve != 0 {
		goto gk
	}
	vf = m.G1
	vg = m.G12
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	m.Env.PyErr_SetString(m, vh, vf+46857)
	a = m.M
gk:
	o = 0
	goto aV
gh:
	vm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	eS = vm
	goto gi
f9:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto cP
	}
	vD = m.G11
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_GivenExceptionMatches(m, lZ, vE)
	a = m.M
	if vF != 0 {
		goto gl
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l3
	f = l3
	g = 246
	goto b
cP:
	l4 = Fn6217(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l4
	if l4 == 0 {
		goto X
	}
	goto gb
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cP
gc:
	vK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if vK == 0 {
		l6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = l6 + 53711
		vL = m.G27
		vM = *(*int32)(unsafe.Add(a, uint32(vL)))
		vN = m.Env.PyErr_Format(m, vM, l6+11032, b+128)
		a = m.M
		f = 0
		g = 247
		goto b
	}
	eX = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	l7 = 0
	if eX == 0 {
		f = l7
		g = 247
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < l8 {
		eZ = eX
		l9 = eY
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = l8 + 1
	vO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eZ = vP
	l9 = vO
gm:
	*(*int32)(unsafe.Add(a, uint32(eZ)+16)) = l9
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ma = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ma {
		mb = eZ
		mc = e0
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ma + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mb = vR
	mc = vQ
gn:
	*(*int32)(unsafe.Add(a, uint32(mb)+20)) = mc
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vS = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	vT = m.G43
	if vS != vT {
		cg = -2147483646
		ch = b + 208 | 4
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	md = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < md {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = md + 1
gp:
	me = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < me {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = me + 1
gq:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e3
	e5 = 3
	e6 = b + 208
	mf = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mf {
		cg = e5
		ch = e6
		goto a1
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mg
	if mg != 0 {
		cg = e5
		ch = e6
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	cg = e5
	ch = e6
a1:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = vX
	vY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Q
	if Q == 0 {
		goto gr
	}
	mh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mh {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mh + 1
gs:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aA = m.Env.PyObject_Vectorcall(m, vZ, ch, cg, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ci == 0 {
		goto a2
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mi {
		goto a2
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mj
	if mj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mk = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mk {
		goto cQ
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ml
	if ml != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mm {
		goto cR
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mn
	if mn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mo = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mo {
		goto cS
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mp
	if mp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if aA != 0 {
		goto gt
	}
gr:
	f = l7
	g = 246
	goto b
gt:
	mq = Fn6390(m, l0, aA, b+252)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto cT
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cT:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mt
	if mq == 1 {
		goto gu
	}
	if mq != 0 {
		f = mt
		g = 246
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	mw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mw {
		e9 = a3
		goto aC
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mx
	if mx == 0 {
		goto eU
	}
	e9 = a3
	goto aC
gu:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cj == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mu {
		goto a3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mv
	if mv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dd = b
	goto u
eY:
	ck = m.Env.PyObject_GetIter(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ck
	mB = 251
	if ck == 0 {
		d = l1
		e = mB
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(v2)+112))
	if mC == 0 {
		d = l1
		e = mB
		goto a
	}
	fa = mC
	mD = -1
	z = ck
	goto e0
e6:
	w6 = m.G4
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	m.Env.PyErr_SetObject(m, w7, mT)
	a = m.M
	d = l1
	e = R
	goto a
ay:
	oo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oo {
		d = l1
		e = R
		goto a
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = op
	if op != 0 {
		d = l1
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = l1
	e = R
	goto a
fa:
	w4 = m.G4
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	m.Env.PyErr_SetObject(m, w5, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ay
r:
	mI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mI {
		goto cU
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mJ
	if mJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cU:
	mK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < mL {
		goto k
	}
	wb = m.G5
	*(*int32)(unsafe.Add(a, uint32(wb))) = mL + 1
	goto k
e1:
	fe = m.T0[fa].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fe
	if fe != 0 {
		mM = fe
		aC = r
		goto e3
	}
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto r
	}
	v8 = m.G22
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = Fn6237(m, mH, v9)
	a = m.M
	if wa != 0 {
		goto gv
	}
	d = l1
	e = 251
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(fd))) = mG + 1
	cl = fd
	goto ce
e2:
	v7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v7 <= r {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(z+16+r<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mF {
		cl = fc
		goto ce
	}
	mG = mF
	fd = fc
	goto cd
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
e4:
	wf = m.Env.PyObject_GetAttr(m, ff, mQ)
	a = m.M
	a4 = wf
	goto e5
e7:
	fg = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, ak, a4, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fg
	if fg == 0 {
		d = l1
		e = R
		goto a
	}
	A = fg
	goto e9
fb:
	cn = m.T0[m1].(func(*base.Module, int32, int32, int32) int32)(m, al, mX, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	if cn == 0 {
		goto ay
	}
	wj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	m3 = wj
	fh = cn
	goto fd
fe:
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < m4 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = m4 + 1
gw:
	m5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < m5 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = m5 + 1
gx:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	fl = 1
	fm = b + 208
	m6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < m6 {
		co = fl
		cp = fm
		goto aw
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = m7
	if m7 != 0 {
		co = fl
		cp = fm
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	co = fl
	cp = fm
	goto aw
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = S
	nj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nj {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nj + 1
gy:
	fq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nk {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nk + 1
gz:
	wp = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	a6 = S
	aD = wp
	B = fq
	goto fi
fj:
	wt = m.Env.PyObject_GetAttr(m, fr, nl)
	a = m.M
	C = wt
	goto fk
fn:
	wY = m.G1
	wZ = m.Env.Py_EnterRecursiveCall(m, wY+15237)
	a = m.M
	if wZ != 0 {
		goto cV
	}
	oi = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, A, nE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oi != 0 {
		aG = oi
		goto cl
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto cV
	}
	w1 = m.G1
	w2 = m.G12
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	m.Env.PyErr_SetString(m, w3, w1+46857)
	a = m.M
cV:
	aG = 0
	goto cl
f:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nJ
	cu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cu == nJ {
		goto a4
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nK {
		goto a4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nL
	if nL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nM
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv == nM {
		goto a5
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nN {
		goto a5
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nO
	if nO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cw == 0 {
		goto a6
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nP {
		goto a6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nQ
	if nQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a6:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nR
	nS = m.G1
	Fn6214(m, nS+72637, 253, nS+2050)
	a = m.M
	Fn6345(m, l1, b+236, b+248, b+240)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = wE
	aE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	cx = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	if cx == nR {
		goto a7
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	wF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(wF)+64))
	if nT != 0 {
		goto gA
	}
	wG = m.Env.PyObject_Call(m, aF, cx, int32(0))
	a = m.M
	s = wG
cW:
	nV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nV {
		goto cX
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nW
	if nW != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(b)+244))
	nX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < nX {
		goto cY
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nY
	if nY != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cY:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nZ
	if s == nZ {
		goto a7
	}
	wN = m.G31
	if s == wN {
		goto cZ
	}
	wO = m.G30
	if s == wO {
		goto cZ
	}
	wP = m.G5
	if s != wP {
		goto gB
	}
cZ:
	wQ = m.G31
	fu = base.B2i32(s == wQ)
gC:
	n0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < n0 {
		goto c0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = n1
	if n1 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c0:
	if fu < 0 {
		goto a7
	}
	if fu != 0 {
		goto gD
	}
	wS = m.Env.PyThreadState_Get(m)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	wU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6238(m, wS, wT, wU, aE)
	a = m.M
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fv
a7:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6346(m, l1, B, wV, wW)
	a = m.M
	d = l1
	e = R
	goto a
fm:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nG + 32258
	wA = m.G27
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, nG+11032, b+64)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ct == 0 {
		goto f
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nH {
		goto f
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nI
	if nI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto f
gD:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy == 0 {
		goto a8
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < n2 {
		goto a8
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = n3
	if n3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n4
	cz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cz == n4 {
		goto a9
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < n5 {
		goto a9
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = n6
	if n6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a9:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = n7
	if aE == n7 {
		goto ba
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < n8 {
		goto ba
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = n9
	if n9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ba:
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(oa)))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(oa))) = wX
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ob
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cA == ob {
		goto bb
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oc {
		goto bb
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = od
	if od != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bb:
	if B == 0 {
		goto bc
	}
	oe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oe {
		goto bc
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = of
	if of != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bc:
	if cB == 0 {
		r = aC
		goto h
	}
	og = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < og {
		r = aC
		goto h
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oh
	if oh != 0 {
		r = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	r = aC
	goto h
gA:
	wH = m.G1
	wI = m.Env.Py_EnterRecursiveCall(m, wH+15237)
	a = m.M
	if wI != 0 {
		goto c1
	}
	nU = m.T0[nT].(func(*base.Module, int32, int32, int32) int32)(m, aF, cx, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nU != 0 {
		s = nU
		goto cW
	}
	wJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wJ != 0 {
		goto c1
	}
	wK = m.G1
	wL = m.G12
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	m.Env.PyErr_SetString(m, wM, wK+46857)
	a = m.M
c1:
	s = 0
	goto cW
gB:
	wR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	fu = wR
	goto gC
dh:
	fw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < oK {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = oK + 1
gE:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if a7 != 0 {
		goto gF
	}
	fx = 0
c2:
	H = fx
	I = fw
	fy = G
	goto di
gF:
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		fx = a7
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = oL + 1
	fx = a7
	goto c2
dk:
	fz = m.Env.PyObject_GetIter(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fz
	oR = 251
	if fz == 0 {
		k = oR
		goto c
	}
	xd = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(xd)+112))
	if oS == 0 {
		k = oR
		goto c
	}
	fA = -1
	cK = oS
	goto br
l:
	oY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oY {
		goto c3
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oZ
	if oZ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c3:
	o0 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = fy
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	if cL == o1 {
		goto bd
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < o2 {
		goto bd
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = o3
	if o3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bd:
	if I == 0 {
		goto be
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < o4 {
		goto be
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = o5
	if o5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	if H == 0 {
		goto bf
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o6 {
		goto bf
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o7
	if o7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cN == 0 {
		goto c4
	}
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if xk == aH {
		goto c4
	}
	xl = m.Env.PyException_SetTraceback(m, cN, aH)
	a = m.M
c4:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = cN
	if cO == 0 {
		goto bg
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < o8 {
		goto bg
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o9
	if o9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	if cM == 0 {
		goto bh
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pa {
		goto bh
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pb
	if pb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bh:
	if aH == 0 {
		d = j
		e = g
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pc {
		d = j
		e = g
		goto a
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pd
	if pd != 0 {
		d = j
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = j
	e = g
	goto a
dl:
	fF = m.T0[cK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	if fF != 0 {
		pe = fF
		am = p
		goto dn
	}
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX == 0 {
		goto l
	}
	xh = m.G22
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = Fn6237(m, oX, xi)
	a = m.M
	if xj != 0 {
		goto gG
	}
	k = 251
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(fD))) = oW + 1
	fE = fD
	goto bt
dm:
	if oT <= p {
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(T+p<<2+16)))
	oV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < oV {
		fE = fC
		goto bt
	}
	fD = fC
	oW = oV
	goto bs
gG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
do:
	xp = m.Env.PyObject_GetAttr(m, fG, ph)
	a = m.M
	D = xp
	goto dp
c5:
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
	p = am
	goto e
dq:
	xW = m.G4
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	m.Env.PyErr_SetObject(m, xX, pk)
	a = m.M
	k = t
	goto c
dr:
	pn = m.T0[pl].(func(*base.Module, int32, int32, int32) int32)(m, an, D, pj)
	a = m.M
	if pn == 0 {
		k = t
		goto c
	}
	h = pn
	goto bu
J:
	qd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qd {
		k = t
		goto c
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qe
	if qe != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = t
	goto c
ds:
	xU = m.G4
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	m.Env.PyErr_SetObject(m, xV, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto J
dt:
	cQ = m.T0[ps].(func(*base.Module, int32, int32, int32) int32)(m, ao, D, pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	if cQ == 0 {
		goto J
	}
	xt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	fH = cQ
	pu = xt
	goto dv
dw:
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pv {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = pv + 1
gH:
	pw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pw {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pw + 1
gI:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	fL = 1
	fM = b + 192
	px = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < px {
		cR = fL
		cS = fM
		goto H
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = py
	if py != 0 {
		cR = fL
		cS = fM
		goto H
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	cR = fL
	cS = fM
	goto H
dz:
	pK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pK {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = pK + 1
gJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < pL {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = pL + 1
gK:
	xA = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	l = xA
	n = fQ
	goto dA
dB:
	xE = m.Env.PyObject_GetAttr(m, fR, pM)
	a = m.M
	aI = xE
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pP
	xI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xI
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[245])))
	pR = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, xK, b+192, int32(-2147483646), pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	cV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cV == pR {
		goto bi
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pS {
		goto bi
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pT
	if pT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pU = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < pU {
		goto c6
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = pV
	if pV != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
c6:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pW
	if a9 == pW {
		goto by
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pX {
		goto c7
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pY
	if pY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c7:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pZ
	if n == pZ {
		goto bj
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p0 {
		goto bj
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p1
	if p1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bj:
	if aq == 0 {
		goto bk
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p2 {
		goto bk
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p3
	if p3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	if l == 0 {
		goto bl
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p4 {
		goto bl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = p5
	if p5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bl:
	xL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[243])))
	xM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(xM)+64))
	if p7 != 0 {
		goto gL
	}
	xN = m.Env.PyObject_Call(m, h, p6, int32(0))
	a = m.M
	aJ = xN
c8:
	p9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p9 {
		goto c9
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qa
	if qa != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c9:
	if aJ == 0 {
		k = t
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qb {
		p = am
		goto e
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qc
	if qc != 0 {
		p = am
		goto e
	}
	qO = aJ
	goto c5
gL:
	xO = m.G1
	xP = m.Env.Py_EnterRecursiveCall(m, xO+15237)
	a = m.M
	if xP != 0 {
		goto da
	}
	p8 = m.T0[p7].(func(*base.Module, int32, int32, int32) int32)(m, h, p6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if p8 != 0 {
		aJ = p8
		goto c8
	}
	xQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if xQ != 0 {
		goto da
	}
	xR = m.G1
	xS = m.G12
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	m.Env.PyErr_SetString(m, xT, xR+46857)
	a = m.M
da:
	aJ = 0
	goto c8
dF:
	x2 = m.G1
	x3 = m.Env.Py_EnterRecursiveCall(m, x2+15237)
	a = m.M
	if x3 != 0 {
		goto db
	}
	qq = m.T0[qp].(func(*base.Module, int32, int32, int32) int32)(m, h, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qq != 0 {
		u = qq
		goto bz
	}
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 != 0 {
		goto db
	}
	x5 = m.G1
	x6 = m.G12
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	m.Env.PyErr_SetString(m, x7, x5+46857)
	a = m.M
db:
	u = 0
	goto bz
dG:
	yc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	fU = yc
	goto dH
dI:
	if aK == 0 {
		goto bm
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qy {
		goto bm
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qz
	if qz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qA
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c0 == qA {
		goto bn
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qB {
		goto bn
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qC
	if qC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qD
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c1 == qD {
		goto bo
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qE {
		goto bo
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qF
	if qF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bo:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c2 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = aq
	if c2 == qG {
		goto bp
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qI {
		goto bp
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qJ
	if qJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bp:
	if n == 0 {
		goto bq
	}
	qK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qK {
		goto bq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qL
	if qL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bq:
	if l == 0 {
		p = am
		goto e
	}
	qM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qM {
		p = am
		goto e
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qN
	if qN != 0 {
		p = am
		goto e
	}
	qO = l
	goto c5
}
