//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p31"
	"unsafe"
)

func Fn270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G24
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G24
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ui, b, kG, uj, kH, uk, kI, ul, um, c, t, un, uo, up, uq, ur int32
	var hw, us, kJ, kK, ut, kL, uu, uv, uw, hx, hy, ux, kM, uy, uz, uA int32
	var kN, uB, kO, uC, uD, hz, uE, uF, kP, uG, kQ, uH, q, kR, uI, uJ int32
	var kS, kT, kU, kV, uK, uL, kW, v, kX, kY, uM, hA, kZ, uN, uO, hB int32
	var k0, uP, uQ, k1, k2, k3, e0, uR, k4, k5, bh, e1, hC, w, k6, L int32
	var al, i, am, S, an, o, ao, uS, uT, k7, uU, hD, k8, hE, k9, hF int32
	var la, hG, lb, lc, uV, uW, uX, cg, ld, le, lf, lg, uY, uZ, lh, li int32
	var lj, l, ch, lk, ll, lm, ln, lo, lp, u0, u1, bi, hH, lq, lr, ls int32
	var u2, u3, u4, u5, u6, u7, u8, u9, lt, lu, va, bj, e2, N, lv, lw int32
	var vb, vc, vd, ve, lx, ly, lz, lA, lB, vf, vg, T, lC, lD, hI, aw int32
	var vh, vi, vj, vk, lE, lF, lG, lH, lI, lJ, lK, vl, vm, U, lL, lM int32
	var vn, vo, vp, vq, lN, lO, lP, lQ, lR, lS, vr, vs, vt, lT, lU, lV int32
	var vu, vv, s, lW, lX, lY, lZ, vw, vx, vy, vz, l3, l4, l5, vA, l6 int32
	var vB, l7, vC, vD, J, bk, vE, l8, vF, l9, vG, vH, ma, vI, vJ, vK int32
	var vL, mb, mc, y, md, me, hJ, vM, mf, mg, vN, vO, vP, vQ, vR, vS int32
	var vT, vU, vV, vW, vX, e3, e4, vY, hK, e5, mh, O, hL, vZ, mi, v0 int32
	var v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, e6, ap, wb, wc, mj, wd int32
	var we, mk, ml, mm, mn, mo, bl, hM, mp, mq, mr, ms, mt, wf, ci, mu int32
	var mv, V, mw, mx, my, e, d, g, h, mz, wg, hN, wh, cj, mA, mB int32
	var wi, wj, wk, mC, aq, wl, wm, hO, hP, mD, mE, mF, mG, ck, mH, mI int32
	var bm, f, mJ, mK, mL, mM, mN, wn, mO, wo, mP, wp, wq, aH, mQ, wr int32
	var ws, mR, mS, mT, mU, wt, hQ, wu, cl, mV, mW, wv, ww, wx, mX, ar int32
	var wy, mY, wz, mZ, wA, wB, P, e7, m0, m1, ax, aI, m2, m3, m4, wC int32
	var hR, wD, cm, m5, m6, wE, wF, wG, m7, bn, wH, wI, hS, hT, m8, m9 int32
	var na, nb, nc, nd, bo, cn, k, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, wJ, hU, wK, co, no, np, nq, wL, wM, wN, hV, wO, cp, hW, nr int32
	var hX, wP, wQ, ns, nt, wR, hY, wS, cq, nu, nv, wT, wU, wV, nw, as int32
	var wW, wX, hZ, h0, nx, ny, nz, nA, cr, nB, nC, bp, wY, wZ, r, nD int32
	var nE, nF, nG, nH, nI, w0, aJ, w1, w2, h1, w3, w4, w5, h2, w6, w7 int32
	var w8, nJ, w9, nK, xa, xb, nL, e8, xc, xd, aK, cs, xe, xf, ay, xg int32
	var xh, h3, h4, nM, nN, nO, nP, ct, nQ, nR, h5, xi, xj, bq, nS, nT int32
	var nU, cu, nV, nW, nX, nY, nZ, xk, xl, cv, cw, n0, n1, h6, h7, n2 int32
	var n3, e9, cx, fa, aL, fb, n4, n5, n6, n7, n8, n9, h8, xm, xn, aM int32
	var h9, xo, xp, az, xq, xr, ia, ib, oa, ob, oc, od, cy, oe, of, ic int32
	var xs, xt, br, og, oh, oi, cz, oj, ok, ol, om, on, xu, xv, cA, cB int32
	var oo, op, id, ie, oq, or, fc, cC, fd, aN, fe, os, ot, ou, ov, ow int32
	var ox, oy, cD, oz, oA, oB, oC, oD, oE, oF, ig, bs, oG, at, xw, xx int32
	var xy, xz, xA, ih, oH, oI, oJ, ii, xB, xC, oK, xD, xE, cE, ff, oL int32
	var oM, oN, fg, oO, oP, xF, ij, xG, cF, oQ, oR, xH, xI, xJ, oS, aO int32
	var oT, cG, cH, oU, oV, xK, xL, cI, cJ, oW, oX, ik, il, oY, oZ, fh int32
	var fi, aA, aP, fj, o0, o1, o2, o3, o4, o5, o6, o7, im, in, aQ, o8 int32
	var o9, pa, pb, cK, io, pc, pd, pe, pf, pg, ph, cL, p, xM, pi, xN int32
	var pj, xO, xP, aR, pk, xQ, xR, pl, pm, pn, po, pp, pq, pr, ps, xS int32
	var xT, pt, fk, pu, pv, pw, px, py, xU, xV, pz, fl, pA, pB, pC, pD int32
	var pE, pF, xW, ip, xX, cM, pG, pH, xY, xZ, x0, pI, bt, x1, x2, cN int32
	var cO, pJ, pK, iq, ir, pL, pM, fm, aB, fn, aS, fo, pN, pO, pP, pQ int32
	var pR, pS, pT, pU, cP, pV, x3, x4, pW, pX, pY, x5, x6, fp, n, pZ int32
	var p0, p1, p2, x7, x8, x9, is, ya, yb, yc, yd, ye, yf, yg, u, p3 int32
	var p4, yh, p5, yi, p6, yj, yk, j, p7, yl, ym, p8, p9, qa, fq, yn int32
	var qb, qc, yo, yp, qd, fr, qe, qf, qg, qh, fs, z, ft, it, bu, W int32
	var K, yq, yr, qi, ys, iu, qj, iv, qk, ql, iw, ix, qm, qn, yt, yu int32
	var yv, qo, qp, qq, qr, yw, yx, fu, qs, qt, qu, yy, yz, qv, qw, qx int32
	var fv, yA, qy, x, fw, iy, Q, au, yB, yC, qz, yD, iz, qA, iA, qB int32
	var iB, qC, iC, qD, qE, yE, yF, yG, qF, qG, R, fx, qH, qI, qJ, yH int32
	var yI, cQ, cR, qK, qL, iD, iE, qM, qN, fy, fz, aC, aT, fA, qO, qP int32
	var qQ, qR, qS, qT, qU, yJ, qV, yK, qW, yL, yM, aU, qX, qY, yN, yO int32
	var qZ, fB, q0, q1, fC, q2, yP, iF, yQ, cS, q3, q4, yR, yS, yT, q5 int32
	var bv, yU, yV, cT, cU, q6, q7, iG, iH, q8, q9, aV, fD, aD, fE, fF int32
	var ra, rb, rc, rd, re, rf, rg, rh, ri, yW, yX, cV, cW, yY, yZ, cX int32
	var cY, rj, rk, iI, iJ, rl, rm, fG, cZ, aW, fH, fI, rn, ro, rp, rq int32
	var rr, rs, rt, ru, rv, y0, iK, y1, c0, rw, rx, y2, y3, y4, ry, bw int32
	var y5, y6, c1, c2, rz, rA, iL, iM, rB, rC, aE, fJ, fK, aX, fL, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, iN, fM, fN, rM, rN, rO, rP, rQ int32
	var rR, c3, aY, rS, rT, rU, rV, y7, rW, y8, c4, y9, za, zb, zc, zd int32
	var ze, zf, c5, c6, rX, rY, iO, iP, rZ, r0, fO, fP, aF, aZ, fQ, r1 int32
	var r2, r3, r4, r5, r6, r7, r8, r9, zg, sa, zh, sb, zi, zj, a0, sc int32
	var sd, zk, zl, se, sf, sg, sh, si, zm, iQ, zn, c7, sj, sk, zo, zp int32
	var zq, sl, bx, zr, zs, c8, c9, sm, sn, iR, iS, so, sp, fR, fS, aG int32
	var a1, fT, sq, sr, ss, st, su, sv, sw, sx, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, sy, sz, sA, sB, sC, fU, sD, sE, sF, a2, a3, a4 int32
	var a5, sG, zt, zu, sH, fV, sI, sJ, sK, sL, sM, sN, sO, sP, fW, sQ int32
	var sR, sS, sT, sU, sV, sW, fX, fY, by, bz, bA, bB, bC, bD, fZ, sX int32
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, f0, f1, i3, i4, i5 int32
	var s9, ta, tb, tc, td, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, te, tf, tg, th, ti int32
	var tj, tk, tl, tm, tn, to, jM, jN, dm, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, av, dn, a6, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, tp, tq, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, tr, ts int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, tt, tu, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, tv, tw, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var tx, ty, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, tz, tA, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, tR, kh, ki, kj, kk, kl, g8, km, kn, ko, kp, kq, kr, ks int32
	var g9, ha, hb, hc, hd, he, hf, hg, A, B, C, D, E, F, G, H int32
	var I, tS, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var tT, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, tU, tV, a7, hu, a8 int32
	var hv, a9, ba, bb, bc, bd, be, bf, bg, tW, tX, tY, tZ, t0, t1, t2 int32
	var t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf int32
	var zv, zw, ug, uh int64
	var zx float64
	_, _, _ = vt, y8, zd
	ui = m.G0
	b = ui - 48
	m.G0 = b
	kG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kG {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kG + 1
cQ:
	uj = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[0])))
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if kI == 0 {
		goto cR
	}
	ul = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, l0, kH)
	a = m.M
	c = ul
cS:
	t = 0
	if c != 0 {
		goto cT
	}
	kh = l2
	ki = 1165
aB:
	kj = kh
	kk = ki
	kl = 0
aC:
	g8 = 0
	km = kj
	kn = g8
	ko = kk
	kp = kl
	kq = g8
	kr = g8
	ks = g8
aD:
	g9 = km
	ha = kn
	hb = ko
	hc = kp
	hd = kq
	he = 0
	hf = kr
	hg = ks
C:
	A = g9
	B = ha
	C = hb
	D = hc
	E = hd
	F = 0
	G = he
	H = hf
	I = hg
a:
	tS = 0
	X = A
	Y = b
	Z = B
	aa = c
	ab = t
	ac = C
	ad = D
	ae = E
	af = F
	ag = tS
	ah = tS
	ai = G
	aj = H
	ak = I
b:
	tT = m.G1
	Fn4121(m, tT+52393, ac, tT+3506)
	a = m.M
	kt = X
	ku = Y
	kv = Z
	kw = aa
	kx = ab
	ky = ad
	kz = ae
	kA = af
	kB = ag
	kC = ah
	kD = ai
	kE = aj
	kF = ak
cU:
	if kw == 0 {
		a7 = kt
		hu = ku
		a8 = kv
		hv = kx
		a9 = ky
		ba = kz
		bb = kA
		bc = kB
		bd = kC
		be = kD
		bf = kE
		bg = kF
		goto D
	}
	hh = kt
	hi = ku
	hj = kv
	hk = kw
	hl = kx
	hm = ky
	hn = kz
	ho = kA
	hp = kB
	hq = kC
	hr = kD
	hs = kE
	ht = kF
cV:
	tU = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < tU {
		a7 = hh
		hu = hi
		a8 = hj
		hv = hl
		a9 = hm
		ba = hn
		bb = ho
		bc = hp
		bd = hq
		be = hr
		bf = hs
		bg = ht
		goto D
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = tV
	if tV != 0 {
		a7 = hh
		hu = hi
		a8 = hj
		hv = hl
		a9 = hm
		ba = hn
		bb = ho
		bc = hp
		bd = hq
		be = hr
		bf = hs
		bg = ht
		goto D
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	a7 = hh
	hu = hi
	a8 = hj
	hv = hl
	a9 = hm
	ba = hn
	bb = ho
	bc = hp
	bd = hq
	be = hr
	bf = hs
	bg = ht
D:
	if a9 == 0 {
		goto E
	}
	tW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < tW {
		goto E
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = tX
	if tX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < tY {
		goto F
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = tZ
	if tZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	if a8 == 0 {
		goto G
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < t0 {
		goto G
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = t1
	if t1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
G:
	if bg == 0 {
		goto H
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < t2 {
		goto H
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = t3
	if t3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	if bf == 0 {
		goto I
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < t4 {
		goto I
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = t5
	if t5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	if be == 0 {
		goto J
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < t6 {
		goto J
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = t7
	if t7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	if bb == 0 {
		goto K
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < t8 {
		goto K
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = t9
	if t9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
K:
	if bd == 0 {
		goto L
	}
	ua = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ua {
		goto L
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ub
	if ub != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	uc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < uc {
		goto M
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ud
	if ud != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	ue = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ue {
		goto N
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uf
	if uf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	m.G0 = hu + 48
	return hv
cR:
	um = m.Env.PyObject_GetAttr(m, l0, kH)
	a = m.M
	c = um
	goto cS
cT:
	un = m.G5
	if l2 != un {
		q = l2
		goto O
	}
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[1])))
	uq = m.Env.PyObject_GetOptionalAttr(m, l1, up, b+36)
	a = m.M
	if uq != 0 {
		goto cW
	}
	ur = m.G5
	hw = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < hw {
		kK = hw
		goto cX
	}
	us = m.G5
	kJ = hw + 1
	*(*int32)(unsafe.Add(a, uint32(us))) = kJ
	kK = kJ
cX:
	ut = m.G5
	hx = ut
	hy = kK
cY:
	if 1073741823 < hy {
		goto aE
	}
	ux = m.G5
	kM = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ux))) = kM
	if kM != 0 {
		goto aE
	}
	uy = m.G5
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
aE:
	uz = m.G5
	if hx != uz {
		q = hx
		goto O
	}
	uA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[2])))
	uB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if kO == 0 {
		goto cZ
	}
	uC = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l1, kN)
	a = m.M
	hz = uC
c0:
	uE = m.G5
	if hz != 0 {
		goto c1
	}
	kh = uE
	ki = 1170
	goto aB
O:
	kR = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[3])))
	kS = m.Env.PySequence_Contains(m, q, uJ)
	a = m.M
	if kR <= kS {
		goto c2
	}
	kj = q
	kk = 1172
	kl = kR
	goto aC
cW:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uu = m.G5
	if kL == 0 {
		kh = uu
		ki = 1168
		goto aB
	}
	uv = m.G5
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	hx = kL
	hy = uw
	goto cY
cZ:
	uD = m.Env.PyObject_GetAttr(m, l1, kN)
	a = m.M
	hz = uD
	goto c0
c1:
	uF = m.G5
	kP = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < kP {
		goto aF
	}
	uG = m.G5
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(uG))) = kQ
	if kQ != 0 {
		goto aF
	}
	uH = m.G5
	m.Env.X_Py_Dealloc(m, uH)
	a = m.M
aF:
	q = hz
	goto O
c2:
	if kS == 1 {
		goto c3
	}
	kT = 0
	e = q
	d = 0
	g = kT
	h = kT
c4:
	mz = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[4])))
	hN = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[5])))
	wh = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, wg, hN, wh)
	a = m.M
	if cj == 0 {
		goto c5
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mA {
		aq = cj
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = mA + 1
	aq = cj
aG:
	wl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	wm = m.G12
	if wl == wm {
		goto c6
	}
	ck = aq
	mH = -2147483646
	mI = b + 28
	bm = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	f = Fn4130(m, ck, mI, mH)
	a = m.M
	if bm == 0 {
		goto P
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mJ {
		goto P
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mK
	if mK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
P:
	mL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mL {
		goto aH
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mM
	if mM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aH:
	mN = 0
	if f != 0 {
		goto c8
	}
	g9 = e
	ha = d
	hb = 1183
	hc = g
	hd = h
	he = mN
	hf = 0
	hg = d
	goto C
aI:
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
	X = tE
	Y = tF
	Z = tG
	aa = tH
	ab = tI
	ac = tJ
	ad = tK
	ae = tL
	af = tM
	ag = tR
	ah = tN
	ai = tO
	aj = tP
	ak = tQ
	goto b
aJ:
	tB = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < tB {
		X = gU
		Y = gV
		Z = gW
		aa = gX
		ab = gY
		ac = gZ
		ad = g0
		ae = g1
		af = g2
		ag = g3
		ah = g4
		ai = g5
		aj = g6
		ak = g7
		goto b
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = tC
	if tC != 0 {
		X = gU
		Y = gV
		Z = gW
		aa = gX
		ab = gY
		ac = gZ
		ad = g0
		ae = g1
		af = g2
		ag = g3
		ah = g4
		ai = g5
		aj = g6
		ak = g7
		goto b
	}
	tD = gT
	tE = gU
	tF = gV
	tG = gW
	tH = gX
	tI = gY
	tJ = gZ
	tK = g0
	tL = g1
	tM = g2
	tN = g4
	tO = g5
	tP = g6
	tQ = g7
	tR = g3
	goto aI
l:
	if eL == 0 {
		X = eM
		Y = eN
		Z = eO
		aa = eP
		ab = eQ
		ac = eR
		ad = eS
		ae = eT
		af = eU
		ag = eV
		ah = eW
		ai = eX
		aj = eY
		ak = eZ
		goto b
	}
	gT = eL
	gU = eM
	gV = eN
	gW = eO
	gX = eP
	gY = eQ
	gZ = eR
	g0 = eS
	g1 = eT
	g2 = eU
	g3 = eV
	g4 = eW
	g5 = eX
	g6 = eY
	g7 = eZ
	goto aJ
aK:
	tz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tz {
		eL = gD
		eM = gE
		eN = gF
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gP
		eX = gQ
		eY = gR
		eZ = gS
		goto l
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tA
	if tA != 0 {
		eL = gD
		eM = gE
		eN = gF
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gP
		eX = gQ
		eY = gR
		eZ = gS
		goto l
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	eL = gD
	eM = gE
	eN = gF
	eO = gG
	eP = gH
	eQ = gI
	eR = gJ
	eS = gK
	eT = gL
	eU = gM
	eV = gN
	eW = gP
	eX = gQ
	eY = gR
	eZ = gS
	goto l
m:
	if eG == 0 {
		eL = ev
		eM = ew
		eN = ex
		eO = ey
		eP = ez
		eQ = eA
		eR = eB
		eS = eC
		eT = eD
		eU = eE
		eV = eF
		eW = eH
		eX = eI
		eY = eJ
		eZ = eK
		goto l
	}
	gD = ev
	gE = ew
	gF = ex
	gG = ey
	gH = ez
	gI = eA
	gJ = eB
	gK = eC
	gL = eD
	gM = eE
	gN = eF
	gO = eG
	gP = eH
	gQ = eI
	gR = eJ
	gS = eK
	goto aK
aL:
	tx = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tx {
		ev = gl
		ew = gm
		ex = gn
		ey = gp
		ez = gq
		eA = gr
		eB = gs
		eC = gt
		eD = gu
		eE = gw
		eF = gx
		eG = gy
		eH = gz
		eI = gA
		eJ = gB
		eK = gC
		goto m
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = ty
	if ty != 0 {
		ev = gl
		ew = gm
		ex = gn
		ey = gp
		ez = gq
		eA = gr
		eB = gs
		eC = gt
		eD = gu
		eE = gw
		eF = gx
		eG = gy
		eH = gz
		eI = gA
		eJ = gB
		eK = gC
		goto m
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	ev = gl
	ew = gm
	ex = gn
	ey = gp
	ez = gq
	eA = gr
	eB = gs
	eC = gt
	eD = gu
	eE = gw
	eF = gx
	eG = gy
	eH = gz
	eI = gA
	eJ = gB
	eK = gC
	goto m
n:
	if en == 0 {
		ev = ee
		ew = ef
		ex = eg
		ey = eh
		ez = ei
		eA = ej
		eB = ek
		eC = el
		eD = em
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		goto m
	}
	gl = ee
	gm = ef
	gn = eg
	gp = eh
	gq = ei
	gr = ej
	gs = ek
	gt = el
	gu = em
	gv = en
	gw = eo
	gx = ep
	gy = eq
	gz = er
	gA = es
	gB = et
	gC = eu
	goto aL
o:
	tv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < tv {
		ee = bY
		ef = bZ
		eg = b0
		eh = b1
		ei = b2
		ej = b3
		ek = b4
		el = b5
		em = b6
		en = b7
		eo = b8
		ep = b9
		eq = ca
		er = cb
		es = cc
		et = cd
		eu = ce
		goto n
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = tw
	if tw != 0 {
		ee = bY
		ef = bZ
		eg = b0
		eh = b1
		ei = b2
		ej = b3
		ek = b4
		el = b5
		em = b6
		en = b7
		eo = b8
		ep = b9
		eq = ca
		er = cb
		es = cc
		et = cd
		eu = ce
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ee = bY
	ef = bZ
	eg = b0
	eh = b1
	ei = b2
	ej = b3
	ek = b4
	el = b5
	em = b6
	en = b7
	eo = b8
	ep = b9
	eq = ca
	er = cb
	es = cc
	et = cd
	eu = ce
	goto n
p:
	if ed == 0 {
		ee = dW
		ef = dX
		eg = dY
		eh = dZ
		ei = d0
		ej = d1
		ek = d2
		el = d3
		em = d4
		en = d5
		eo = d6
		ep = d7
		eq = d8
		er = d9
		es = ea
		et = eb
		eu = ec
		goto n
	}
	bY = dW
	bZ = dX
	b0 = dY
	b1 = dZ
	b2 = d0
	b3 = d1
	b4 = d2
	b5 = d3
	b6 = d4
	b7 = d5
	b8 = d6
	b9 = d7
	ca = d8
	cb = d9
	cc = ea
	cd = eb
	ce = ec
	cf = ed
	goto o
aM:
	tt = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < tt {
		dW = f2
		dX = f3
		dY = f4
		dZ = f5
		d0 = f6
		d1 = f7
		d2 = f8
		d3 = f9
		d4 = ga
		d5 = gb
		d6 = gc
		d7 = gd
		d8 = ge
		d9 = gf
		ea = gg
		eb = gh
		ec = gi
		ed = gk
		goto p
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tu
	if tu != 0 {
		dW = f2
		dX = f3
		dY = f4
		dZ = f5
		d0 = f6
		d1 = f7
		d2 = f8
		d3 = f9
		d4 = ga
		d5 = gb
		d6 = gc
		d7 = gd
		d8 = ge
		d9 = gf
		ea = gg
		eb = gh
		ec = gi
		ed = gk
		goto p
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	dW = f2
	dX = f3
	dY = f4
	dZ = f5
	d0 = f6
	d1 = f7
	d2 = f8
	d3 = f9
	d4 = ga
	d5 = gb
	d6 = gc
	d7 = gd
	d8 = ge
	d9 = gf
	ea = gg
	eb = gh
	ec = gi
	ed = gk
	goto p
q:
	if dU == 0 {
		dW = dD
		dX = dE
		dY = dF
		dZ = dG
		d0 = dH
		d1 = dI
		d2 = dJ
		d3 = dK
		d4 = dL
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dV
		goto p
	}
	f2 = dD
	f3 = dE
	f4 = dF
	f5 = dG
	f6 = dH
	f7 = dI
	f8 = dJ
	f9 = dK
	ga = dL
	gb = dM
	gc = dN
	gd = dO
	ge = dP
	gf = dQ
	gg = dR
	gh = dS
	gi = dT
	gj = dU
	gk = dV
	goto aM
r:
	tr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tr {
		dD = bE
		dE = bF
		dF = bG
		dG = bH
		dH = bI
		dI = bJ
		dJ = bK
		dK = bL
		dL = bM
		dM = bN
		dN = bO
		dO = bP
		dP = bR
		dQ = bS
		dR = bT
		dS = bU
		dT = bV
		dU = bW
		dV = bX
		goto q
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ts
	if ts != 0 {
		dD = bE
		dE = bF
		dF = bG
		dG = bH
		dH = bI
		dI = bJ
		dJ = bK
		dK = bL
		dL = bM
		dM = bN
		dN = bO
		dO = bP
		dP = bR
		dQ = bS
		dR = bT
		dS = bU
		dT = bV
		dU = bW
		dV = bX
		goto q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	dD = bE
	dE = bF
	dF = bG
	dG = bH
	dH = bI
	dI = bJ
	dJ = bK
	dK = bL
	dL = bM
	dM = bN
	dN = bO
	dO = bP
	dP = bR
	dQ = bS
	dR = bT
	dS = bU
	dT = bV
	dU = bW
	dV = bX
	goto q
aN:
	kg = 0
	if j8 == kg {
		dD = jX
		dE = jY
		dF = jZ
		dG = j0
		dH = j1
		dI = j2
		dJ = j3
		dK = j4
		dL = j5
		dM = j6
		dN = kg
		dO = j7
		dP = j9
		dQ = ka
		dR = kb
		dS = kc
		dT = kd
		dU = ke
		dV = kf
		goto q
	}
	bE = jX
	bF = jY
	bG = jZ
	bH = j0
	bI = j1
	bJ = j2
	bK = j3
	bL = j4
	bM = j5
	bN = j6
	bO = kg
	bP = j7
	bQ = j8
	bR = j9
	bS = ka
	bT = kb
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	goto r
h:
	tp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < tp {
		goto aO
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = tq
	if tq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	jX = ds
	jY = dn
	jZ = b
	j0 = do
	j1 = c
	j2 = t
	j3 = dp
	j4 = dq
	j5 = dr
	j6 = dC
	j7 = dt
	j8 = du
	j9 = dv
	ka = dw
	kb = dx
	kc = dy
	kd = dz
	ke = dA
	kf = dB
	goto aN
aP:
	av = 0
	if jN == av {
		jX = av
		jY = jM
		jZ = b
		j0 = dm
		j1 = c
		j2 = t
		j3 = jO
		j4 = jP
		j5 = jQ
		j6 = av
		j7 = jR
		j8 = jS
		j9 = jT
		ka = jU
		kb = jV
		kc = jW
		kd = dm
		ke = av
		kf = av
		goto aN
	}
	dn = jM
	a6 = jN
	do = dm
	dp = jO
	dq = jP
	dr = jQ
	ds = av
	dt = jR
	du = jS
	dv = jT
	dw = jU
	dx = jV
	dy = jW
	dz = dm
	dA = av
	dB = av
	dC = av
	goto h
aQ:
	jM = q
	jN = tf
	dm = tg
	jO = th
	jP = v
	jQ = ti
	jR = tj
	jS = tk
	jT = tl
	jU = tm
	jV = tn
	jW = to
	goto aP
Q:
	te = 0
	dn = jx
	a6 = jy
	do = jz
	dp = jA
	dq = jB
	dr = jC
	ds = te
	dt = jD
	du = jE
	dv = te
	dw = jF
	dx = jG
	dy = jH
	dz = jI
	dA = jJ
	dB = jK
	dC = jL
	goto h
R:
	jx = jj
	jy = jk
	jz = jl
	jA = jm
	jB = jn
	jC = jo
	jD = jp
	jE = jq
	jF = jr
	jG = js
	jH = jt
	jI = ju
	jJ = jv
	jK = jw
	jL = 0
	goto Q
S:
	jj = i6
	jk = i7
	jl = i8
	jm = i9
	jn = ja
	jo = jb
	jp = jc
	jq = jd
	jr = je
	js = jf
	jt = jg
	ju = jh
	jv = ji
	jw = 0
	goto R
i:
	i6 = da
	i7 = db
	i8 = dc
	i9 = dd
	ja = de
	jb = df
	jc = dg
	jd = dh
	je = di
	jf = dj
	jg = dk
	jh = dl
	ji = 0
	goto S
aR:
	td = 0
	da = q
	db = N
	dc = l
	dd = s9
	de = v
	df = i
	dg = td
	dh = w
	di = td
	dj = ta
	dk = tb
	dl = tc
	goto i
T:
	s9 = i3
	ta = 0
	tb = i4
	tc = i5
	goto aR
s:
	i3 = f0
	i4 = f1
	i5 = o
	goto T
aS:
	s8 = 0
	i6 = q
	i7 = N
	i8 = l
	i9 = s3
	ja = v
	jb = i
	jc = s8
	jd = w
	je = s8
	jf = s4
	jg = s5
	jh = s6
	ji = s7
	goto S
aT:
	s3 = sZ
	s4 = s0
	s5 = 0
	s6 = s1
	s7 = s2
	goto aS
aU:
	sZ = hI
	s0 = sX
	s1 = o
	s2 = sY
	goto aT
t:
	s3 = bk
	s4 = 0
	s5 = aw
	s6 = s
	s7 = fZ
	goto aS
c3:
	kU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kU {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kU + 1
c9:
	kV = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	kW = 0
	v = m.Env.PyObject_VectorcallMethod(m, uL, b+36, int32(-2147483646), kW)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kX {
		goto aV
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kY
	if kY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	if v == 0 {
		kj = q
		kk = 1174
		kl = kW
		goto aC
	}
	uM = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[8])))
	kZ = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < kZ {
		hB = hA
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = kZ + 1
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[8])))
	hB = uO
da:
	k0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uP = m.G14
	if k0 == uP {
		goto db
	}
	uQ = m.G13
	if k0 != uQ {
		goto dc
	}
db:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < k2 {
		e1 = k1
		hC = k1
		w = v
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k2 + 1
	k3 = 0
	e1 = k3
	hC = k3
	w = v
aW:
	k6 = 0
	al = k6
	am = hB
	an = hC
	ao = k6
	L = al
	i = am
	S = an
	o = ao
u:
	if e1 != 0 {
		goto dd
	}
	uS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uT = m.G14
	k7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uS != uT {
		goto de
	}
	if k7 <= S {
		goto v
	}
	uU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(uU+S<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if k8 < 1073741824 {
		hF = hD
		la = k8
		goto aX
	}
	hG = hD
aY:
	l = hG
	ch = S + 1
df:
	if o == 0 {
		goto U
	}
	lk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lk {
		goto U
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ll
	if ll != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lm + 1
dg:
	if L == 0 {
		goto V
	}
	ln = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ln {
		goto V
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lo
	if lo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	lp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u0 = m.G26
	u1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[9])))
	if lp != u0 {
		goto dh
	}
	hH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hH&1 == 0 {
		goto di
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lq {
		N = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = lq + 1
	N = bi
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lv {
		goto a0
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lw
	if lw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a0:
	vb = m.G18
	if i == vb {
		goto a1
	}
	vc = m.G17
	if i == vc {
		goto a1
	}
	vd = m.G5
	if i != vd {
		goto dj
	}
a1:
	ve = m.G18
	lz = base.B2i32(i == ve)
dk:
	if lz != 0 {
		goto dl
	}
	V = o
d:
	mw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mw + 1
dm:
	if V == 0 {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	mx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mx {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = my
	if my != 0 {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	al = i
	am = N
	an = ch
	ao = l
	L = al
	i = am
	S = an
	o = ao
	goto u
dc:
	e0 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if e0 != 0 {
		goto dn
	}
	k5 = 0
do:
	bh = 0
	tf = hB
	tg = bh
	th = 1175
	ti = bh
	tj = bh
	tk = k5
	tl = 0
	tm = bh
	tn = bh
	to = bh
	goto aQ
dn:
	uR = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uR)+112))
	if k4 != 0 {
		e1 = k4
		hC = -1
		w = e0
		goto aW
	}
	k5 = e0
	goto do
v:
	ld = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ld {
		goto a2
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = le
	if le != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	lf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lf {
		goto a3
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lg
	if lg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[6])))
	lh = m.Env.PyUnicode_Join(m, uZ, v)
	a = m.M
	if lh != 0 {
		goto dp
	}
	km = q
	kn = o
	ko = 1181
	kp = v
	kq = L
	kr = 0
	ks = o
	goto aD
dd:
	lb = m.T0[e1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if lb != 0 {
		l = lb
		ch = S
		goto df
	}
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto v
	}
	uV = m.G25
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	uX = Fn4159(m, lc, uW)
	a = m.M
	if uX != 0 {
		goto dq
	}
	cg = 0
	tf = i
	tg = o
	th = 1175
	ti = L
	tj = cg
	tk = w
	tl = cg
	tm = cg
	tn = cg
	to = cg
	goto aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(hF))) = la + 1
	hG = hF
	goto aY
de:
	if k7 <= S {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w+16+S<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < k9 {
		hG = hE
		goto aY
	}
	hF = hE
	la = k9
	goto aX
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dp:
	li = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < li {
		goto a4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lj
	if lj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	e = lh
	d = o
	g = v
	h = L
	goto c4
j:
	if bj != 0 {
		N = bj
		goto aZ
	}
	e2 = 0
	da = q
	db = i
	dc = l
	dd = 1175
	de = v
	df = i
	dg = e2
	dh = w
	di = e2
	dj = e2
	dk = e2
	dl = o
	goto i
dr:
	lt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lr != 0 {
		goto ds
	}
	lu = lt
dt:
	va = m.Env.PyLong_FromLong(m, lu+1)
	a = m.M
	bj = va
	goto j
dh:
	u7 = m.G10
	if lp != u7 {
		goto du
	}
	zx = *(*float64)(unsafe.Add(a, uint32(i)+8))
	u8 = m.Env.PyFloat_FromDouble(m, base.F64_add(zx, float64(1)))
	a = m.M
	bj = u8
	goto j
di:
	lr = hH & 2
	ls = int32(uint32(hH) >> 3)
	if ls == 1 {
		goto dr
	}
	if ls != 2 {
		goto dv
	}
	zv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zw = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ug = zv<<30 | zw
	if lr != 0 {
		goto dw
	}
	uh = ug
dx:
	u2 = m.Env.PyLong_FromLongLong(m, uh+1)
	a = m.M
	bj = u2
	goto j
dv:
	u3 = m.G26
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+48))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.T0[u5].(func(*base.Module, int32, int32) int32)(m, i, bi)
	a = m.M
	bj = u6
	goto j
dw:
	uh = 0 - ug
	goto dx
du:
	u9 = m.Env.PyNumber_Add(m, i, bi)
	a = m.M
	bj = u9
	goto j
ds:
	lu = 0 - lt
	goto dt
dj:
	lx = 0
	ly = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if lx <= ly {
		lz = ly
		goto dk
	}
	f0 = 1176
	f1 = lx
	goto s
dl:
	lA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lA {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = lA + 1
dy:
	lB = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vf
	vg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	T = m.Env.PyObject_VectorcallMethod(m, vg, b+24, int32(-2147483646), int32(0))
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lC {
		goto a5
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lD
	if lD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a5:
	hI = 1176
	aw = 0
	if T == aw {
		f0 = hI
		f1 = aw
		goto s
	}
	vh = m.G18
	if T == vh {
		goto a6
	}
	vi = m.G17
	if T == vi {
		goto a6
	}
	vj = m.G5
	if T != vj {
		goto dz
	}
a6:
	vk = m.G18
	lG = base.B2i32(T == vk)
dA:
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto a7
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	if lG != 0 {
		goto dB
	}
	V = o
	goto d
dz:
	lE = 0
	lF = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if lF < lE {
		sX = lE
		sY = T
		goto aU
	}
	lG = lF
	goto dA
dB:
	lJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lJ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = lJ + 1
dC:
	lK = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vl
	vm = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	U = m.Env.PyObject_VectorcallMethod(m, vm, b+24, int32(-2147483646), int32(0))
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lL {
		goto a8
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lM
	if lM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	if U == 0 {
		f0 = hI
		f1 = aw
		goto s
	}
	vn = m.G18
	if U == vn {
		goto a9
	}
	vo = m.G17
	if U == vo {
		goto a9
	}
	vp = m.G5
	if U != vp {
		goto dD
	}
a9:
	vq = m.G18
	lP = base.B2i32(U == vq)
dE:
	lQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lQ {
		goto ba
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lR
	if lR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	if lP == 0 {
		goto dF
	}
	V = o
	goto d
dD:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if lO < lN {
		sX = lN
		sY = U
		goto aU
	}
	lP = lO
	goto dE
dF:
	if o == 0 {
		lS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = lS + 6006
		vr = m.G41
		vs = *(*int32)(unsafe.Add(a, uint32(vr)))
		vt = m.Env.PyErr_Format(m, vs, lS+9038, b)
		a = m.M
		lT = 0
		i3 = 1177
		i4 = lT
		i5 = lT
		goto T
	}
	lU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lU + 1
dG:
	lV = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	s = m.Env.PyObject_VectorcallMethod(m, vv, b+24, int32(-2147483646), int32(0))
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lW {
		goto bb
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lX
	if lX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	if s == 0 {
		f0 = 1177
		f1 = aw
		goto s
	}
	lY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lY {
		goto bc
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lZ
	if lZ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	vw = m.G18
	if s == vw {
		goto bd
	}
	vx = m.G17
	if s == vx {
		goto bd
	}
	vy = m.G5
	if s != vy {
		goto dH
	}
bd:
	vz = m.G18
	l5 = base.B2i32(s == vz)
dI:
	if l5 == 0 {
		V = s
		goto d
	}
	vA = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[14])))
	vB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if l7 == 0 {
		goto dJ
	}
	vC = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, s, l6)
	a = m.M
	J = vC
dK:
	bk = 1179
	if J != 0 {
		goto dL
	}
	i3 = bk
	i4 = aw
	i5 = s
	goto T
dH:
	l3 = 0
	l4 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if l3 <= l4 {
		l5 = l4
		goto dI
	}
	s9 = 1178
	ta = l3
	tb = 0
	tc = s
	goto aR
dJ:
	vD = m.Env.PyObject_GetAttr(m, s, l6)
	a = m.M
	J = vD
	goto dK
dL:
	vE = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[15])))
	vF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(vF)+64))
	if l9 == 0 {
		goto dM
	}
	vG = m.G1
	vH = m.Env.Py_EnterRecursiveCall(m, vG+12782)
	a = m.M
	if vH != 0 {
		fZ = J
		goto t
	}
	ma = m.T0[l9].(func(*base.Module, int32, int32, int32) int32)(m, J, l8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ma != 0 {
		y = ma
		goto be
	}
	vI = m.Env.PyErr_Occurred(m)
	a = m.M
	if vI != 0 {
		fZ = J
		goto t
	}
	vJ = m.G1
	vK = m.G20
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	m.Env.PyErr_SetString(m, vL, vJ+51519)
	a = m.M
	fZ = J
	goto t
be:
	md = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < md {
		goto bf
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = me
	if me != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vM = m.G27
	if hJ != vM {
		goto dN
	}
	mf = *(*int32)(unsafe.Add(a, uint32(y)))
	if mf <= 1073741823 {
		goto dO
	}
	O = y
W:
	hL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vZ = m.G27
	if hL != vZ {
		goto dP
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mi {
		ap = l
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mi + 1
	ap = l
bg:
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = wc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	mj = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	wd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	we = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ml = 25
	mm = 31
	mn = 2
	mo = 7
	bl = Fn4261(m, b+36, 3, wd+we+1, mk<<(uint(ml)%32)>>(uint(mm)%32)+int32(uint32(mk)>>(uint(mn)%32))&mo|(mj<<(uint(ml)%32)>>(uint(mm)%32)+int32(uint32(mj)>>(uint(mn)%32))&mo))
	a = m.M
	if bl != 0 {
		goto dQ
	}
	hM = 0
	jj = q
	jk = N
	jl = l
	jm = bk
	jn = v
	jo = i
	jp = hM
	jq = w
	jr = hM
	js = hM
	jt = aw
	ju = s
	jv = O
	jw = ap
	goto R
dM:
	mb = 0
	mc = m.Env.PyObject_Call(m, J, l8, mb)
	a = m.M
	if mc != 0 {
		y = mc
		goto be
	}
	sZ = bk
	s0 = mb
	s1 = s
	s2 = J
	goto aT
bh:
	if 1073741823 < hK {
		O = e5
		goto W
	}
	mh = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mh
	if mh != 0 {
		O = e5
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	O = e5
	goto W
dN:
	vN = m.G26
	if hJ != vN {
		goto dR
	}
	vO = m.G26
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+44))
	vQ = m.T0[vP].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	e3 = vQ
bi:
	if e3 != 0 {
		goto dS
	}
	e4 = 0
	jj = q
	jk = N
	jl = l
	jm = bk
	jn = v
	jo = i
	jp = e4
	jq = w
	jr = e4
	js = e4
	jt = aw
	ju = s
	jv = e4
	jw = y
	goto R
dO:
	mg = mf + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = mg
	hK = mg
	e5 = y
	goto bh
dR:
	vR = m.G10
	if hJ == vR {
		vS = m.G10
		vT = *(*int32)(unsafe.Add(a, uint32(vS)+44))
		vU = m.T0[vT].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		e3 = vU
		goto bi
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[16])))
	vX = m.Env.PyObject_Format(m, y, vW)
	a = m.M
	e3 = vX
	goto bi
dS:
	vY = *(*int32)(unsafe.Add(a, uint32(y)))
	hK = vY
	e5 = e3
	goto bh
dP:
	v0 = m.G26
	if hL != v0 {
		goto dT
	}
	v1 = m.G26
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+44))
	v3 = m.T0[v2].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	e6 = v3
bj:
	if e6 == 0 {
		fZ = O
		goto t
	}
	ap = e6
	goto bg
dT:
	v4 = m.G10
	if hL == v4 {
		v5 = m.G10
		v6 = *(*int32)(unsafe.Add(a, uint32(v5)+44))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		e6 = v7
		goto bj
	}
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[16])))
	wa = m.Env.PyObject_Format(m, l, v9)
	a = m.M
	e6 = wa
	goto bj
dQ:
	mp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mp {
		goto bk
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mq
	if mq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	mr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mr {
		goto bl
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ms
	if ms != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bl:
	mt = 0
	wf = m.Env.PyObject_SetItem(m, v, i, bl)
	a = m.M
	if !(mt <= wf) {
		ci = 0
		jx = q
		jy = N
		jz = l
		jA = bk
		jB = v
		jC = i
		jD = ci
		jE = w
		jF = mt
		jG = ci
		jH = ci
		jI = s
		jJ = ci
		jK = ci
		jL = bl
		goto Q
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mu {
		V = s
		goto d
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mv
	if mv != 0 {
		V = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	V = s
	goto d
bm:
	km = e
	kn = d
	ko = 1183
	kp = g
	kq = h
	kr = 0
	ks = d
	goto aD
c5:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto dU
	}
	wi = m.G22
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_GivenExceptionMatches(m, mB, wj)
	a = m.M
	if wk == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	mC = Fn4134(m, hN)
	a = m.M
	if mC == 0 {
		goto bm
	}
	aq = mC
	goto aG
c6:
	hO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < mD {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = mD + 1
dV:
	mE = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < mE {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = mE + 1
dW:
	mF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mF {
		goto bn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mG
	if mG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	ck = hO
	mH = 3
	mI = b + 24
	bm = hP
	goto c7
c8:
	wn = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[17])))
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wo)+72))
	if mP == 0 {
		goto dX
	}
	wp = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, l0, mO)
	a = m.M
	aH = wp
dY:
	if aH != 0 {
		goto dZ
	}
	g9 = e
	ha = d
	hb = 1184
	hc = g
	hd = h
	he = mN
	hf = f
	hg = d
	goto C
dX:
	wq = m.Env.PyObject_GetAttr(m, l0, mO)
	a = m.M
	aH = wq
	goto dY
dZ:
	mQ = 0
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[18])))
	mR = Fn4293(m, aH, ws)
	a = m.M
	if mQ <= mR {
		goto d0
	}
	pm = aH
	pn = 1184
	po = 0
	pp = mQ
d1:
	sQ = e
	sR = pm
	sS = pn
	sT = g
	sU = 0
	sV = po
	sW = pp
d2:
	da = sQ
	db = sR
	dc = d
	dd = sS
	de = sT
	df = h
	dg = sU
	dh = 0
	di = sV
	dj = sW
	dk = f
	dl = d
	goto i
e:
	X = by
	Y = b
	Z = d
	aa = c
	ab = t
	ac = bz
	ad = bA
	ae = h
	af = bB
	ag = 0
	ah = bC
	ai = bD
	aj = f
	ak = d
	goto b
w:
	A = e
	B = d
	C = fX
	D = g
	E = h
	F = 0
	G = fY
	H = f
	I = d
	goto a
d3:
	pq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pq {
		goto bo
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pr
	if pr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bo:
	if pl == 0 {
		goto d4
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ps {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ps + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	pt = 0
	fk = m.Env.PyObject_VectorcallMethod(m, xT, b+24, int32(-2147483646), pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pu {
		goto bp
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = pv
	if pv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bp:
	if fk != 0 {
		goto d6
	}
	A = e
	B = d
	C = 1202
	D = g
	E = h
	F = pt
	G = p
	H = f
	I = d
	goto a
d0:
	mS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mS {
		goto bq
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mT
	if mT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	if mR != 0 {
		goto d7
	}
	p = 0
X:
	xM = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[17])))
	xN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if pj == 0 {
		goto d8
	}
	xO = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	aR = xO
d9:
	if aR != 0 {
		goto ea
	}
	fX = 1201
	fY = p
	goto w
d7:
	mU = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[4])))
	hQ = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[20])))
	wu = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, wt, hQ, wu)
	a = m.M
	if cl == 0 {
		goto eb
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mV {
		ar = cl
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mV + 1
	ar = cl
br:
	wy = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[21])))
	wz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(wz)+72))
	if mZ == 0 {
		goto ec
	}
	wA = m.T0[mZ].(func(*base.Module, int32, int32) int32)(m, ar, mY)
	a = m.M
	P = wA
ed:
	if P != 0 {
		goto ee
	}
	e7 = 0
	pc = e7
	pd = 1185
	pe = e7
	pf = ar
	pg = e7
	ph = e7
ef:
	cL = 0
	bE = pc
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = pd
	bL = g
	bM = h
	bN = pe
	bO = cL
	bP = cL
	bQ = pf
	bR = pg
	bS = cL
	bT = cL
	bU = f
	bV = d
	bW = cL
	bX = ph
	goto r
bs:
	g9 = e
	ha = d
	hb = 1185
	hc = g
	hd = h
	he = 0
	hf = f
	hg = d
	goto C
eb:
	mW = m.Env.PyErr_Occurred(m)
	a = m.M
	if mW == 0 {
		goto eg
	}
	wv = m.G22
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_GivenExceptionMatches(m, mW, ww)
	a = m.M
	if wx == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	mX = Fn4134(m, hQ)
	a = m.M
	if mX == 0 {
		goto bs
	}
	ar = mX
	goto br
ec:
	wB = m.Env.PyObject_GetAttr(m, ar, mY)
	a = m.M
	P = wB
	goto ed
ee:
	m0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < m0 {
		goto bt
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = m1
	if m1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bt:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		aI = 0
		bY = aI
		bZ = e
		b0 = b
		b1 = d
		b2 = c
		b3 = t
		b4 = 1185
		b5 = g
		b6 = h
		b7 = aI
		b8 = aI
		b9 = aI
		ca = aI
		cb = aI
		cc = aI
		cd = f
		ce = d
		cf = P
		goto o
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = m2 + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = f
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = m3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = e
	m4 = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[4])))
	hR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[22])))
	wD = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, wC, hR, wD)
	a = m.M
	if cm == 0 {
		goto ej
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m5 {
		bn = cm
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = m5 + 1
	bn = cm
bu:
	wH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	wI = m.G12
	if wH == wI {
		goto ek
	}
	nc = -2147483646
	nd = b + 28
	bo = 0
	cn = P
el:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	k = Fn4130(m, cn, nd, nc)
	a = m.M
	if bo == 0 {
		goto Y
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ne {
		goto Y
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nf
	if nf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Y:
	ng = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ng {
		goto bv
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nh
	if nh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bv:
	ni = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ni {
		goto bw
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nj
	if nj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	nk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nk {
		goto bx
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nl
	if nl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bx:
	nm = 0
	if k != 0 {
		goto em
	}
	A = e
	B = d
	C = 1185
	D = g
	E = h
	F = nm
	G = 0
	H = f
	I = d
	goto a
by:
	io = 0
	pc = io
	pd = 1185
	pe = io
	pf = ax
	pg = io
	ph = P
	goto ef
ej:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto en
	}
	wE = m.G22
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, m6, wF)
	a = m.M
	if wG == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	m7 = Fn4134(m, hR)
	a = m.M
	if m7 == 0 {
		goto by
	}
	bn = m7
	goto bu
ek:
	hS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < m8 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = m8 + 1
eo:
	m9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < m9 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = m9 + 1
ep:
	na = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < na {
		goto bz
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nb
	if nb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	nc = 3
	nd = b + 24
	bo = hT
	cn = hS
	goto el
em:
	nn = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[4])))
	hU = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[22])))
	wK = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, wJ, hU, wK)
	a = m.M
	if co == 0 {
		goto eq
	}
	no = *(*int32)(unsafe.Add(a, uint32(co)))
	if no < 1073741824 {
		goto er
	}
	if k == co {
		p = k
		goto X
	}
bA:
	hX = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[23])))
	ns = Fn4305(m, k, wQ)
	a = m.M
	if hX <= ns {
		goto es
	}
	A = e
	B = d
	C = 1187
	D = g
	E = h
	F = hX
	G = k
	H = f
	I = d
	goto a
bB:
	A = e
	B = d
	C = 1186
	D = g
	E = h
	F = nm
	G = k
	H = f
	I = d
	goto a
bC:
	if 1073741823 < hW {
		goto bD
	}
	nr = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nr
	if nr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	if k == cp {
		p = k
		goto X
	}
	goto bA
eq:
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq == 0 {
		goto et
	}
	wL = m.G22
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = m.Env.PyErr_GivenExceptionMatches(m, nq, wM)
	a = m.M
	if wN == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	hV = Fn4134(m, hU)
	a = m.M
	if hV == 0 {
		goto bB
	}
	wO = *(*int32)(unsafe.Add(a, uint32(hV)))
	cp = hV
	hW = wO
	goto bC
er:
	np = no + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = np
	cp = co
	hW = np
	goto bC
bD:
	if k == cp {
		p = k
		goto X
	}
	goto bA
es:
	if ns == 0 {
		goto eu
	}
	nt = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[4])))
	hY = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[24])))
	wS = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, wR, hY, wS)
	a = m.M
	if cq == 0 {
		goto ev
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nu {
		as = cq
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = nu + 1
	as = cq
bE:
	wW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	wX = m.G12
	if wW == wX {
		goto ew
	}
	cr = as
	nB = -2147483646
	nC = b + 28
	bp = 0
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = wZ
	r = Fn4130(m, cr, nC, nB)
	a = m.M
	if bp == 0 {
		goto Z
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nD {
		goto Z
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nE
	if nE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Z:
	nF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nF {
		goto bF
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nG
	if nG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bF:
	nH = 0
	if r != 0 {
		goto ey
	}
	nI = 0
	X = e
	Y = b
	Z = d
	aa = c
	ab = t
	ac = 1188
	ad = g
	ae = h
	af = nI
	ag = nI
	ah = nH
	ai = k
	aj = f
	ak = d
	goto b
bG:
	A = e
	B = d
	C = 1188
	D = g
	E = h
	F = hX
	G = k
	H = f
	I = d
	goto a
bH:
	cK = 0
	bY = cK
	bZ = e
	b0 = b
	b1 = d
	b2 = c
	b3 = t
	b4 = 1194
	b5 = g
	b6 = h
	b7 = cK
	b8 = r
	b9 = cK
	ca = cK
	cb = cK
	cc = k
	cd = f
	ce = d
	cf = c
	goto o
c:
	o8 = m.G5
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < o9 {
		pb = o8
		goto ez
	}
	pa = m.G5
	*(*int32)(unsafe.Add(a, uint32(pa))) = o9 + 1
	pb = pa
ez:
	hh = e
	hi = b
	hj = d
	hk = c
	hl = pb
	hm = g
	hn = h
	ho = aQ
	hp = 0
	hq = 0
	hr = k
	hs = f
	ht = d
	goto cV
aa:
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
	aQ = in
	goto c
x:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oO {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oO + 1
eA:
	oP = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[4])))
	ij = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[26])))
	xG = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, xF, ij, xG)
	a = m.M
	if cF == 0 {
		goto eB
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oQ {
		aO = cF
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = oQ + 1
	aO = cF
bI:
	oT = 0
	cG = Fn4233(m, aO, r, oT)
	a = m.M
	if cG != 0 {
		goto eC
	}
	cH = 0
	bE = oT
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = 1194
	bL = g
	bM = h
	bN = cH
	bO = r
	bP = cH
	bQ = aO
	bR = cH
	bS = cH
	bT = k
	bU = f
	bV = d
	bW = cH
	bX = c
	goto r
f:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ii
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xC
	oK = 1193
	xD = m.G6
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	cE = Fn4130(m, xE, b+28, -2147483647)
	a = m.M
	if cE == ii {
		by = e
		bz = oK
		bA = g
		bB = r
		bC = ii
		bD = k
		goto e
	}
	ff = 0
	Fn4169(m, cE, ff, ff, ff)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < oL {
		by = e
		bz = oK
		bA = g
		bB = r
		bC = ff
		bD = k
		goto e
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oM
	oN = 1193
	fg = 0
	if oM != 0 {
		X = e
		Y = b
		Z = d
		aa = c
		ab = t
		ac = oN
		ad = g
		ae = h
		af = r
		ag = fg
		ah = fg
		ai = k
		aj = f
		ak = d
		goto b
	}
	tD = cE
	tE = e
	tF = b
	tG = d
	tH = c
	tI = t
	tJ = oN
	tK = g
	tL = h
	tM = r
	tN = fg
	tO = k
	tP = f
	tQ = d
	tR = fg
	goto aI
y:
	oG = 1189
	at = m.Env.PyObject_RichCompare(m, r, aJ, int32(2))
	a = m.M
	if at == 0 {
		by = e
		bz = oG
		bA = g
		bB = r
		bC = nH
		bD = k
		goto e
	}
	xw = m.G18
	if at == xw {
		goto bJ
	}
	xx = m.G17
	if at == xx {
		goto bJ
	}
	xy = m.G5
	if at != xy {
		goto eD
	}
bJ:
	xz = m.G18
	ih = base.B2i32(at == xz)
eE:
	oH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < oH {
		goto bK
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = oI
	if oI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bK:
	oJ = 0
	if ih < oJ {
		by = e
		bz = oG
		bA = g
		bB = r
		bC = oJ
		bD = k
		goto e
	}
	if ih == 0 {
		goto x
	}
	goto f
eu:
	nK = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[28])))
	nL = Fn4305(m, k, xb)
	a = m.M
	if nK <= nL {
		goto eF
	}
	A = e
	B = d
	C = 1195
	D = g
	E = h
	F = nK
	G = k
	H = f
	I = d
	goto a
ev:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto eG
	}
	wT = m.G22
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, nv, wU)
	a = m.M
	if wV == 0 {
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	nw = Fn4134(m, hY)
	a = m.M
	if nw == 0 {
		goto bG
	}
	as = nw
	goto bE
ew:
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	nx = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < nx {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = nx + 1
eH:
	ny = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < ny {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ny + 1
eI:
	nz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nz {
		goto bL
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nA
	if nA != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bL:
	cr = hZ
	nB = 3
	nC = b + 24
	bp = h0
	goto ex
ey:
	w0 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[29])))
	w1 = m.G5
	if aJ != w1 {
		goto eJ
	}
	w2 = m.G5
	if r != w2 {
		goto y
	}
	goto f
eJ:
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	w3 = m.G10
	if h1 == w3 {
		goto y
	}
	w4 = m.G26
	if h1 != w4 {
		goto eK
	}
	if r == aJ {
		goto f
	}
	goto y
eK:
	w5 = m.G31
	if h1 != w5 {
		goto y
	}
	if r == aJ {
		goto f
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	w6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if h2 != w6 {
		goto x
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if w7 != w8 {
		goto x
	}
	if h2 == 1 {
		goto f
	}
	nJ = 16
	w9 = m.Env.Memcmp(m, r+nJ, aJ+nJ, h2)
	a = m.M
	if w9 == 0 {
		goto f
	}
	goto x
eF:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if nL == 0 {
		goto eL
	}
	if 1073741823 < e8 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
eM:
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[30])))
	aK = Fn4118(m, xd)
	a = m.M
	if aK != 0 {
		goto eN
	}
	cs = 0
	gl = cs
	gm = e
	gn = b
	gp = d
	gq = c
	gr = t
	gs = 1196
	gt = g
	gu = h
	gv = c
	gw = cs
	gx = cs
	gy = cs
	gz = cs
	gA = k
	gB = f
	gC = d
	goto aL
bM:
	bs = 0
	f2 = bs
	f3 = e
	f4 = b
	f5 = d
	f6 = c
	f7 = t
	f8 = 1196
	f9 = g
	ga = h
	gb = c
	gc = bs
	gd = bs
	ge = bs
	gf = bs
	gg = k
	gh = f
	gi = d
	gj = aK
	gk = bs
	goto aM
bN:
	ig = 0
	bE = oz
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = oA
	bL = g
	bM = h
	bN = oB
	bO = ig
	bP = ig
	bQ = oC
	bR = oD
	bS = ig
	bT = k
	bU = f
	bV = d
	bW = oE
	bX = oF
	goto r
eL:
	if 1073741823 < e8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
eO:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[31])))
	aM = Fn4118(m, xn)
	a = m.M
	if aM != 0 {
		goto eP
	}
	h9 = 0
	gT = c
	gU = e
	gV = b
	gW = d
	gX = c
	gY = t
	gZ = 1198
	g0 = g
	g1 = h
	g2 = h9
	g3 = h9
	g4 = h9
	g5 = k
	g6 = f
	g7 = d
	goto aJ
eN:
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[24])))
	ay = Fn4118(m, xf)
	a = m.M
	if ay == 0 {
		goto bM
	}
	xg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	xh = m.G12
	if xg == xh {
		goto eQ
	}
	ct = ay
	nQ = b + 28
	nR = -2147483646
	h5 = 0
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xj
	bq = Fn4130(m, ct, nQ, nR)
	a = m.M
	Fn4106(m, h5)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nS {
		goto bO
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nT
	if nT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bO:
	if bq == 0 {
		goto bM
	}
	nU = 0
	cu = Fn4233(m, aK, bq, nU)
	a = m.M
	if cu != 0 {
		goto eS
	}
	nV = 0
	oz = nU
	oA = 1196
	oB = c
	oC = bq
	oD = nV
	oE = aK
	oF = nV
	goto bN
eQ:
	h3 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < nM {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = nM + 1
eT:
	nN = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < nN {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = nN + 1
eU:
	nO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nO {
		goto bP
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nP
	if nP != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	ct = h3
	nQ = b + 24
	nR = 3
	h5 = h4
	goto eR
eS:
	nW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nW {
		goto bQ
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nX
	if nX != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	nY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nY {
		goto bR
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nZ
	if nZ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bR:
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = m.G12
	if xk == xl {
		goto eV
	}
	e9 = b + 28
	cx = 0
	fa = -2147483647
	aL = c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cu
	fb = Fn4130(m, aL, e9, fa)
	a = m.M
	Fn4106(m, cx)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < n4 {
		goto bS
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = n5
	if n5 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bS:
	n6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < n6 {
		goto bT
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = n7
	if n7 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bT:
	if fb != 0 {
		goto eW
	}
	fX = 1196
	fY = k
	goto w
eV:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < n0 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = n0 + 1
eX:
	n1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < n1 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = n1 + 1
eY:
	h6 = 2
	h7 = b + 24
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n2 {
		e9 = h7
		cx = cw
		fa = h6
		aL = cv
		goto ab
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n3
	if n3 != 0 {
		e9 = h7
		cx = cw
		fa = h6
		aL = cv
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e9 = h7
	cx = cw
	fa = h6
	aL = cv
	goto ab
eW:
	n8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if !(n8 <= 1073741823) {
		aQ = 0
		goto c
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n9
	h8 = 0
	if n9 == h8 {
		im = fb
		in = h8
		goto aa
	}
	aQ = h8
	goto c
eP:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[24])))
	az = Fn4118(m, xp)
	a = m.M
	if az == 0 {
		goto bU
	}
	xq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	xr = m.G12
	if xq == xr {
		goto eZ
	}
	cy = az
	oe = -2147483646
	of = b + 28
	ic = 0
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xt
	br = Fn4130(m, cy, of, oe)
	a = m.M
	Fn4106(m, ic)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < og {
		goto bV
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oh
	if oh != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bV:
	if br == 0 {
		goto bU
	}
	oi = 0
	cz = Fn4233(m, aM, br, oi)
	a = m.M
	if cz != 0 {
		goto e1
	}
	oj = 0
	oz = c
	oA = 1198
	oB = oj
	oC = br
	oD = oi
	oE = oj
	oF = aM
	goto bN
bU:
	cD = 0
	bY = c
	bZ = e
	b0 = b
	b1 = d
	b2 = c
	b3 = t
	b4 = 1198
	b5 = g
	b6 = h
	b7 = cD
	b8 = cD
	b9 = cD
	ca = cD
	cb = cD
	cc = k
	cd = f
	ce = d
	cf = aM
	goto o
eZ:
	ia = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(az)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < oa {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = oa + 1
e2:
	ob = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < ob {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = ob + 1
e3:
	oc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oc {
		goto bW
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = od
	if od != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bW:
	cy = ia
	oe = 3
	of = b + 24
	ic = ib
	goto e0
e1:
	ok = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ok {
		goto bX
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ol
	if ol != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bX:
	om = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < om {
		goto bY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = on
	if on != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bY:
	xu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = m.G12
	if xu == xv {
		goto e4
	}
	fc = b + 28
	cC = 0
	fd = -2147483647
	aN = c
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz
	fe = Fn4130(m, aN, fc, fd)
	a = m.M
	Fn4106(m, cC)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < os {
		goto bZ
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ot
	if ot != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bZ:
	ou = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ou {
		goto b0
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ov
	if ov != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b0:
	if fe != 0 {
		goto e5
	}
	fX = 1198
	fY = k
	goto w
e4:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oo {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = oo + 1
e6:
	op = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < op {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = op + 1
e7:
	id = 2
	ie = b + 24
	oq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oq {
		fc = ie
		cC = cB
		fd = id
		aN = cA
		goto ac
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = or
	if or != 0 {
		fc = ie
		cC = cB
		fd = id
		aN = cA
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fc = ie
	cC = cB
	fd = id
	aN = cA
	goto ac
e5:
	ow = *(*int32)(unsafe.Add(a, uint32(fe)))
	if !(ow <= 1073741823) {
		aQ = 0
		goto c
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ox
	oy = 0
	if ox != 0 {
		aQ = oy
		goto c
	}
	im = fe
	in = oy
	goto aa
eD:
	xA = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	ih = xA
	goto eE
eB:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR == 0 {
		goto e8
	}
	xH = m.G22
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_GivenExceptionMatches(m, oR, xI)
	a = m.M
	if xJ == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	oS = Fn4134(m, ij)
	a = m.M
	if oS == 0 {
		goto bH
	}
	aO = oS
	goto bI
eC:
	oU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oU {
		goto b1
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oV
	if oV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b1:
	xK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xL = m.G12
	if xK == xL {
		goto e9
	}
	fh = b + 28
	fi = -2147483647
	aA = 0
	aP = c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	fj = Fn4130(m, aP, fh, fi)
	a = m.M
	if aA == 0 {
		goto ae
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < o0 {
		goto ae
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = o1
	if o1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	o2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < o2 {
		goto b2
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = o3
	if o3 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b2:
	o4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b3:
	if fj != 0 {
		goto fa
	}
	by = e
	bz = 1194
	bA = g
	bB = r
	bC = 0
	bD = k
	goto e
e9:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oW {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oW + 1
fb:
	oX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = oX + 1
fc:
	ik = 2
	il = b + 24
	oY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oY {
		fh = il
		fi = ik
		aA = cJ
		aP = cI
		goto ad
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oZ
	if oZ != 0 {
		fh = il
		fi = ik
		aA = cJ
		aP = cI
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fh = il
	fi = ik
	aA = cJ
	aP = cI
	goto ad
fa:
	o6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < o6 {
		aQ = r
		goto c
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = o7
	if o7 != 0 {
		aQ = r
		goto c
	}
	im = fj
	in = r
	goto aa
d8:
	xP = m.Env.PyObject_GetAttr(m, l0, pi)
	a = m.M
	aR = xP
	goto d9
ea:
	pk = 0
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[34])))
	pl = Fn4293(m, aR, xR)
	a = m.M
	if pk <= pl {
		goto d3
	}
	pm = aR
	pn = 1201
	po = pk
	pp = p
	goto d1
b4:
	fW = 0
	gD = fW
	gE = e
	gF = b
	gG = d
	gH = c
	gI = t
	gJ = 1204
	gK = g
	gL = h
	gM = fW
	gN = fW
	gO = c
	gP = fW
	gQ = p
	gR = f
	gS = d
	goto aK
g:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sG {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sG + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	sH = 0
	fV = m.Env.PyObject_VectorcallMethod(m, zu, b+24, int32(-2147483646), sH)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sI {
		goto b5
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = sJ
	if sJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b5:
	if fV != 0 {
		goto fe
	}
	X = a2
	Y = b
	Z = d
	aa = c
	ab = t
	ac = 1227
	ad = a3
	ae = h
	af = sH
	ag = a4
	ah = a5
	ai = p
	aj = f
	ak = d
	goto b
b6:
	sF = 0
	a2 = e
	a3 = g
	a4 = sF
	a5 = sF
	goto g
b7:
	A = sD
	B = d
	C = sE
	D = n
	E = h
	F = fp
	G = p
	H = f
	I = d
	goto a
b8:
	fU = 0
	dn = u
	a6 = z
	do = d
	dp = 1213
	dq = n
	dr = h
	ds = j
	dt = aY
	du = 0
	dv = fU
	dw = j
	dx = p
	dy = f
	dz = d
	dA = fU
	dB = fU
	dC = fU
	goto h
b9:
	jM = u
	jN = sy
	dm = d
	jO = sz
	jP = n
	jQ = h
	jR = sA
	jS = sB
	jT = sC
	jU = j
	jV = p
	jW = f
	goto aP
af:
	sy = z
	sz = i0
	sA = aY
	sB = i1
	sC = i2
	goto b9
ag:
	i0 = iY
	i1 = 0
	i2 = iZ
	goto af
ca:
	i0 = 1215
	i1 = c
	i2 = 0
	goto af
ah:
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
	a2 = iT
	a3 = iV
	a4 = iW
	a5 = iX
	goto g
d4:
	pV = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[6])))
	pW = m.Env.PySequence_Contains(m, e, x4)
	a = m.M
	if pV <= pW {
		goto ff
	}
	A = e
	B = d
	C = 1205
	D = g
	E = h
	F = pV
	G = p
	H = f
	I = d
	goto a
d6:
	pw = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < pw {
		goto cb
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = px
	if px != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cb:
	py = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < py {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = py + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	pz = 0
	fl = m.Env.PyObject_VectorcallMethod(m, xV, b+24, int32(-2147483646), pz)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pA {
		goto cc
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = pB
	if pB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cc:
	if fl == 0 {
		A = e
		B = d
		C = 1203
		D = g
		E = h
		F = pz
		G = p
		H = f
		I = d
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pC {
		goto cd
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pD
	if pD != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cd:
	pE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pE {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pE + 1
fh:
	pF = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[4])))
	ip = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[36])))
	xX = *(*int32)(unsafe.Add(a, uint32(ip)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, xW, ip, xX)
	a = m.M
	if cM == 0 {
		goto fi
	}
	pG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pG {
		bt = cM
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = pG + 1
	bt = cM
ce:
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x2 = m.G12
	if x1 == x2 {
		goto fj
	}
	fm = b + 28
	aB = 0
	fn = -2147483647
	aS = c
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	fo = Fn4130(m, aS, fm, fn)
	a = m.M
	if aB == 0 {
		goto aj
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pN {
		goto aj
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pO
	if pO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	pP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pP {
		goto cf
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pQ
	if pQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cf:
	pR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pR {
		goto cg
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pS
	if pS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cg:
	if fo != 0 {
		goto fk
	}
	fX = 1204
	fY = p
	goto w
fi:
	pH = m.Env.PyErr_Occurred(m)
	a = m.M
	if pH == 0 {
		goto fl
	}
	xY = m.G22
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_GivenExceptionMatches(m, pH, xZ)
	a = m.M
	if x0 == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	pI = Fn4134(m, ip)
	a = m.M
	if pI == 0 {
		goto b4
	}
	bt = pI
	goto ce
fj:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pJ {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pJ + 1
fm:
	pK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pK + 1
fn:
	iq = 2
	ir = b + 24
	pL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pL {
		fm = ir
		aB = cO
		fn = iq
		aS = cN
		goto ai
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pM
	if pM != 0 {
		fm = ir
		aB = cO
		fn = iq
		aS = cN
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fm = ir
	aB = cO
	fn = iq
	aS = cN
	goto ai
fk:
	pT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pT {
		goto b6
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pU
	cP = 0
	if pU == cP {
		iT = e
		iU = fo
		iV = g
		iW = cP
		iX = cP
		goto ah
	}
	a2 = e
	a3 = g
	a4 = cP
	a5 = cP
	goto g
ff:
	if pW != 1 {
		goto fo
	}
	pX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pX {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = pX + 1
fp:
	pY = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x5
	x6 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	fp = 0
	n = m.Env.PyObject_VectorcallMethod(m, x6, b+24, int32(-2147483646), fp)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pZ {
		goto ch
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p0
	if p0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ch:
	if n != 0 {
		goto fq
	}
	A = e
	B = d
	C = 1209
	D = g
	E = h
	F = fp
	G = p
	H = f
	I = d
	goto a
ak:
	bu = b + 28
	W = it
	K = 0
z:
	if ft != 0 {
		goto fr
	}
	yq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	yr = m.G14
	qi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if yq != yr {
		goto fs
	}
	if qi <= W {
		goto A
	}
	ys = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(ys+W<<2)))
	qj = *(*int32)(unsafe.Add(a, uint32(iu)))
	if qj < 1073741824 {
		ql = qj
		iw = iu
		goto ci
	}
	ix = iu
cj:
	c3 = W + 1
	aY = ix
ft:
	if K == 0 {
		goto al
	}
	rS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rS {
		goto al
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rT
	if rT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	rU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rU {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = rU + 1
fu:
	rV = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[37])))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[38])))
	y8 = m.Env.PyObject_GetOptionalAttr(m, y7, rW, b+24)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c4 != 0 {
		goto fv
	}
	y9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y9 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rW
	za = m.G1
	zb = m.G11
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = m.Env.PyErr_Format(m, zc, za+71504, b+16)
	a = m.M
	goto b8
fo:
	qc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qc {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qc + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	qd = 0
	fr = m.Env.PyObject_VectorcallMethod(m, yp, b+24, int32(-2147483645), qd)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qe {
		goto ck
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = qf
	if qf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ck:
	if fr != 0 {
		goto fx
	}
	A = e
	B = d
	C = 1225
	D = g
	E = h
	F = qd
	G = p
	H = f
	I = d
	goto a
fq:
	if g == 0 {
		goto am
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p1 {
		goto am
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p2
	if p2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	x7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x8 = m.G14
	x9 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[8])))
	if x7 != x8 {
		goto fy
	}
	ya = Fn4327(m, n, is)
	a = m.M
	u = ya
cl:
	if u != 0 {
		goto fz
	}
	sD = e
	sE = 1210
	goto b7
fy:
	yb = m.G5
	if is == yb {
		yc = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		yd = Fn4328(m, n, yc)
		a = m.M
		u = yd
		goto cl
	}
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	yg = m.Env.PyObject_VectorcallMethod(m, yf, b+24, int32(-2147483646), int32(0))
	a = m.M
	u = yg
	goto cl
fz:
	p3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p3 {
		goto cm
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p4
	if p4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cm:
	yh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[19])))
	yi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if p6 == 0 {
		goto fA
	}
	yj = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, l0, p5)
	a = m.M
	j = yj
fB:
	if j != 0 {
		goto fC
	}
	sD = u
	sE = 1211
	goto b7
fA:
	yk = m.Env.PyObject_GetAttr(m, l0, p5)
	a = m.M
	j = yk
	goto fB
fC:
	p7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yl = m.G14
	if p7 == yl {
		goto fD
	}
	ym = m.G13
	if p7 != ym {
		goto fE
	}
fD:
	p8 = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p9 {
		z = n
		ft = p8
		it = p8
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p9 + 1
	qa = 0
	z = n
	ft = qa
	it = qa
	goto ak
fE:
	fq = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if fq == 0 {
		by = u
		bz = 1212
		bA = n
		bB = fp
		bC = j
		bD = p
		goto e
	}
	yn = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(yn)+112))
	if qb != 0 {
		z = fq
		ft = qb
		it = -1
		goto ak
	}
	sQ = u
	sR = fq
	sS = 1212
	sT = n
	sU = 0
	sV = j
	sW = p
	goto d2
fx:
	qg = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qg {
		goto b6
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = qh
	fs = 0
	if qh != 0 {
		a2 = e
		a3 = g
		a4 = fs
		a5 = fs
		goto g
	}
	iT = e
	iU = fr
	iV = g
	iW = fs
	iX = fs
	goto ah
cn:
	da = u
	db = rP
	dc = d
	dd = rQ
	de = n
	df = h
	dg = rR
	dh = 0
	di = j
	dj = p
	dk = f
	dl = d
	goto i
A:
	qo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qo {
		goto co
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qp
	if qp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
co:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qq {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qq + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	qr = 0
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[39])))
	fu = m.Env.PyObject_VectorcallMethod(m, yx, b+24, int32(-2147483645), qr)
	a = m.M
	Fn4106(m, l0)
	a = m.M
	if fu != 0 {
		goto fG
	}
	rO = 1216
fH:
	X = u
	Y = b
	Z = d
	aa = c
	ab = t
	ac = rO
	ad = n
	ae = h
	af = qr
	ag = K
	ah = j
	ai = p
	aj = f
	ak = d
	goto b
fr:
	qm = m.T0[ft].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if qm != 0 {
		c3 = W
		aY = qm
		goto ft
	}
	qn = m.Env.PyErr_Occurred(m)
	a = m.M
	if qn == 0 {
		goto A
	}
	yt = m.G25
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = Fn4159(m, qn, yu)
	a = m.M
	if yv != 0 {
		goto fI
	}
	rP = z
	rQ = 1212
	rR = K
	goto cn
ci:
	*(*int32)(unsafe.Add(a, uint32(iw))) = ql + 1
	ix = iw
	goto cj
fs:
	if qi <= W {
		goto A
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z+16+W<<2)))
	qk = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qk {
		ix = iv
		goto cj
	}
	ql = qk
	iw = iv
	goto ci
fI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
fG:
	qs = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qs {
		goto cp
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qt
	if qt != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cp:
	qu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yy = m.G14
	if qu == yy {
		goto fJ
	}
	yz = m.G13
	if qu != yz {
		goto fK
	}
fJ:
	qv = 0
	qw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qw {
		x = n
		fw = qv
		iy = qv
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qw + 1
	qx = 0
	x = n
	fw = qx
	iy = qx
cq:
	Q = K
	au = iy
an:
	if fw != 0 {
		goto fL
	}
	yB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	yC = m.G14
	qz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if yB != yC {
		goto fM
	}
	if qz <= au {
		goto B
	}
	yD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(yD+au<<2)))
	qA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if qA < 1073741824 {
		iB = iz
		qC = qA
		goto cr
	}
	iC = iz
cs:
	R = iC
	fx = au + 1
fN:
	if Q == 0 {
		goto ao
	}
	qH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qH {
		goto ao
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qI
	if qI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qJ + 1
fO:
	yH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yI = m.G12
	if yH == yI {
		goto fP
	}
	fy = -2147483647
	fz = bu
	aC = 0
	aT = j
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	fA = Fn4130(m, aT, fz, fy)
	a = m.M
	if aC == 0 {
		goto aq
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < qO {
		goto aq
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = qP
	if qP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	qQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qQ {
		goto ct
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qR
	if qR != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ct:
	qS = 0
	if fA != 0 {
		goto fQ
	}
	fM = 1218
	fN = qS
ar:
	da = u
	db = x
	dc = d
	dd = fM
	de = n
	df = h
	dg = R
	dh = fN
	di = j
	dj = p
	dk = f
	dl = d
	goto i
cu:
	rP = rM
	rQ = 1217
	rR = rN
	goto cn
fK:
	fv = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if fv == 0 {
		rO = 1217
		goto fH
	}
	yA = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(yA)+112))
	if qy == 0 {
		rM = fv
		rN = K
		goto cu
	}
	x = fv
	fw = qy
	iy = -1
	goto cq
cv:
	i6 = u
	i7 = x
	i8 = d
	i9 = 1220
	ja = n
	jb = h
	jc = R
	jd = c
	je = j
	jf = p
	jg = f
	jh = d
	ji = 0
	goto S
fR:
	iN = 0
	jx = u
	jy = x
	jz = d
	jA = 1223
	jB = n
	jC = h
	jD = R
	jE = iN
	jF = j
	jG = p
	jH = f
	jI = d
	jJ = iN
	jK = iN
	jL = c
	goto Q
B:
	qF = *(*int32)(unsafe.Add(a, uint32(x)))
	if qF <= 1073741823 {
		goto fS
	}
	a2 = u
	a3 = n
	a4 = Q
	a5 = j
	goto g
fL:
	qD = m.T0[fw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if qD != 0 {
		R = qD
		fx = au
		goto fN
	}
	qE = m.Env.PyErr_Occurred(m)
	a = m.M
	if qE == 0 {
		goto B
	}
	yE = m.G25
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = Fn4159(m, qE, yF)
	a = m.M
	if yG == 0 {
		rM = x
		rN = Q
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
cr:
	*(*int32)(unsafe.Add(a, uint32(iB))) = qC + 1
	iC = iB
	goto cs
fM:
	if qz <= au {
		goto B
	}
	iA = *(*int32)(unsafe.Add(a, uint32(x+16+au<<2)))
	qB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < qB {
		iC = iA
		goto cs
	}
	iB = iA
	qC = qB
	goto cr
fS:
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qG
	if qG == 0 {
		iT = u
		iU = x
		iV = n
		iW = Q
		iX = j
		goto ah
	}
	a2 = u
	a3 = n
	a4 = Q
	a5 = j
	goto g
fP:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	qK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qK {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = qK + 1
fT:
	qL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < qL {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = qL + 1
fU:
	iD = 2
	iE = b + 24
	qM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qM {
		fy = iD
		fz = iE
		aC = cR
		aT = cQ
		goto ap
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qN
	if qN != 0 {
		fy = iD
		fz = iE
		aC = cR
		aT = cQ
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fy = iD
	fz = iE
	aC = cR
	aT = cQ
	goto ap
fQ:
	qT = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < qT {
		goto cw
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = qU
	if qU != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cw:
	yJ = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[17])))
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if qW == 0 {
		goto fV
	}
	yL = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, l0, qV)
	a = m.M
	aU = yL
fW:
	qX = 1219
	if aU == 0 {
		fM = qX
		fN = qS
		goto ar
	}
	qY = 0
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[18])))
	qZ = Fn4239(m, aU, yO)
	a = m.M
	if qY <= qZ {
		goto fX
	}
	fB = 0
	dn = u
	a6 = x
	do = d
	dp = qX
	dq = n
	dr = h
	ds = fB
	dt = R
	du = qY
	dv = aU
	dw = j
	dx = p
	dy = f
	dz = d
	dA = fB
	dB = fB
	dC = fB
	goto h
fV:
	yM = m.Env.PyObject_GetAttr(m, l0, qV)
	a = m.M
	aU = yM
	goto fW
fX:
	q0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < q0 {
		goto cx
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = q1
	if q1 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cx:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if qZ == 0 {
		goto fY
	}
	if 1073741823 < fC {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fC + 1
fZ:
	q2 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[4])))
	iF = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[41])))
	yQ = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, yP, iF, yQ)
	a = m.M
	if cS == 0 {
		goto f0
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q3 {
		bv = cS
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q3 + 1
	bv = cS
cy:
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yV = m.G12
	if yU == yV {
		goto f1
	}
	aV = c
	fD = bu
	aD = 0
	fE = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	fF = Fn4130(m, aV, fD, fE)
	a = m.M
	if aD == 0 {
		goto at
	}
	ra = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ra {
		goto at
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = rb
	if rb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	rc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rc {
		goto cz
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rd
	if rd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cz:
	re = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < re {
		goto cA
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rf
	if rf != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cA:
	if fF != 0 {
		goto f2
	}
	fM = 1220
	fN = 0
	goto ar
k:
	ru = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ru {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ru + 1
f3:
	rv = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[4])))
	iK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[42])))
	y1 = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, y0, iK, y1)
	a = m.M
	if c0 == 0 {
		goto f4
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rw {
		bw = c0
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = rw + 1
	bw = c0
cB:
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y6 = m.G12
	if y5 == y6 {
		goto f5
	}
	aE = 0
	fJ = bu
	fK = -2147483647
	aX = c
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	fL = Fn4130(m, aX, fJ, fK)
	a = m.M
	if aE == 0 {
		goto av
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < rD {
		goto av
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = rE
	if rE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	rF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rF {
		goto cC
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rG
	if rG != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cC:
	rH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rH {
		goto cD
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rI
	if rI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cD:
	if fL != 0 {
		goto f6
	}
	rJ = 0
	sy = x
	sz = 1223
	sA = R
	sB = rJ
	sC = rJ
	goto b9
cE:
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
	goto k
fY:
	if 1073741823 < fC {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fC + 1
f7:
	ri = 1222
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[43])))
	cV = Fn4118(m, yX)
	a = m.M
	if cV != 0 {
		goto f8
	}
	cW = 0
	dn = u
	a6 = x
	do = d
	dp = ri
	dq = n
	dr = h
	ds = c
	dt = R
	du = cW
	dv = cW
	dw = j
	dx = p
	dy = f
	dz = d
	dA = cW
	dB = cW
	dC = cW
	goto h
f0:
	q4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q4 == 0 {
		goto f9
	}
	yR = m.G22
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_GivenExceptionMatches(m, q4, yS)
	a = m.M
	if yT == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	q5 = Fn4134(m, iF)
	a = m.M
	if q5 == 0 {
		goto cv
	}
	bv = q5
	goto cy
f1:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < q6 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = q6 + 1
ga:
	q7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < q7 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = q7 + 1
gb:
	iG = 2
	iH = b + 24
	q8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q8 {
		aV = cT
		fD = iH
		aD = cU
		fE = iG
		goto as
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q9
	if q9 != 0 {
		aV = cT
		fD = iH
		aD = cU
		fE = iG
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = cT
	fD = iH
	aD = cU
	fE = iG
	goto as
f2:
	rg = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rg {
		goto k
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rh
	if rh == 0 {
		rt = fF
		goto cE
	}
	goto k
f8:
	yY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yZ = m.G12
	if yY == yZ {
		goto gc
	}
	fG = bu
	cZ = 0
	aW = c
	fH = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV
	fI = Fn4130(m, aW, fG, fH)
	a = m.M
	Fn4106(m, cZ)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < rn {
		goto cF
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ro
	if ro != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cF:
	rp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rp {
		goto cG
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rq
	if rq != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cG:
	if fI != 0 {
		goto gd
	}
	fM = ri
	fN = 0
	goto ar
gc:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	rj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < rj {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = rj + 1
ge:
	rk = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < rk {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = rk + 1
gf:
	iI = 2
	iJ = b + 24
	rl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rl {
		fG = iJ
		cZ = cY
		aW = cX
		fH = iI
		goto aw
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rm
	if rm != 0 {
		fG = iJ
		cZ = cY
		aW = cX
		fH = iI
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fG = iJ
	cZ = cY
	aW = cX
	fH = iI
	goto aw
gd:
	rr = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < rr {
		goto k
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = rs
	if rs != 0 {
		goto k
	}
	rt = fI
	goto cE
cH:
	goto fR
f4:
	rx = m.Env.PyErr_Occurred(m)
	a = m.M
	if rx == 0 {
		goto gg
	}
	y2 = m.G22
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.Env.PyErr_GivenExceptionMatches(m, rx, y3)
	a = m.M
	if y4 == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	ry = Fn4134(m, iK)
	a = m.M
	if ry == 0 {
		goto cH
	}
	bw = ry
	goto cB
f5:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rz {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rz + 1
gh:
	rA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rA {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = rA + 1
gi:
	iL = 2
	iM = b + 24
	rB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rB {
		aE = c2
		fJ = iM
		fK = iL
		aX = c1
		goto au
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rC
	if rC != 0 {
		aE = c2
		fJ = iM
		fK = iL
		aX = c1
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = c2
	fJ = iM
	fK = iL
	aX = c1
	goto au
f6:
	rK = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rK {
		Q = R
		au = fx
		goto an
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = rL
	if rL != 0 {
		Q = R
		au = fx
		goto an
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	Q = R
	au = fx
	goto an
fv:
	ze = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zf = m.G12
	if ze == zf {
		goto gj
	}
	fO = bu
	fP = -2147483647
	aF = 0
	aZ = j
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	fQ = Fn4130(m, aZ, fO, fP)
	a = m.M
	if aF == 0 {
		goto ay
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < r1 {
		goto ay
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = r2
	if r2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ay:
	r3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r3 {
		goto cI
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = r4
	if r4 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cI:
	r5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < r5 {
		goto cJ
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = r6
	if r6 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cJ:
	r7 = 0
	if fQ != 0 {
		goto gk
	}
	iY = 1213
	iZ = r7
	goto ag
gj:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rX {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = rX + 1
gl:
	rY = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rY {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = rY + 1
gm:
	iO = 2
	iP = b + 24
	rZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rZ {
		fO = iP
		fP = iO
		aF = c6
		aZ = c5
		goto ax
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = r0
	if r0 != 0 {
		fO = iP
		fP = iO
		aF = c6
		aZ = c5
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fO = iP
	fP = iO
	aF = c6
	aZ = c5
	goto ax
gk:
	r8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < r8 {
		goto cK
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = r9
	if r9 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cK:
	zg = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[17])))
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if sb == 0 {
		goto gn
	}
	zi = m.T0[sb].(func(*base.Module, int32, int32) int32)(m, l0, sa)
	a = m.M
	a0 = zi
gp:
	sc = 1214
	if a0 == 0 {
		iY = sc
		iZ = r7
		goto ag
	}
	sd = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[18])))
	se = Fn4239(m, a0, zl)
	a = m.M
	if sd <= se {
		goto gq
	}
	i0 = sc
	i1 = sd
	i2 = a0
	goto af
gn:
	zj = m.Env.PyObject_GetAttr(m, l0, sa)
	a = m.M
	a0 = zj
	goto gp
gq:
	sf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sf {
		goto cL
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sg
	if sg != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cL:
	if se == 0 {
		W = c3
		K = aY
		goto z
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sh {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sh + 1
gr:
	si = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[4])))
	iQ = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[44])))
	zn = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, zm, iQ, zn)
	a = m.M
	if c7 == 0 {
		goto gs
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < sj {
		bx = c7
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = sj + 1
	bx = c7
cM:
	zr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zs = m.G12
	if zr == zs {
		goto gt
	}
	fR = bu
	fS = -2147483647
	aG = 0
	a1 = c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	fT = Fn4130(m, a1, fR, fS)
	a = m.M
	if aG == 0 {
		goto aA
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sq {
		goto aA
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sr
	if sr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aA:
	ss = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ss {
		goto cN
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = st
	if st != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cN:
	su = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < su {
		goto cO
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sv
	if sv != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cO:
	if fT != 0 {
		goto gu
	}
	iY = 1215
	iZ = 0
	goto ag
gs:
	sk = m.Env.PyErr_Occurred(m)
	a = m.M
	if sk == 0 {
		goto gv
	}
	zo = m.G22
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, sk, zp)
	a = m.M
	if zq == 0 {
		goto ca
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gv:
	sl = Fn4134(m, iQ)
	a = m.M
	if sl == 0 {
		goto ca
	}
	bx = sl
	goto cM
gt:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sm {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = sm + 1
gw:
	sn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < sn {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = sn + 1
gx:
	iR = 2
	iS = b + 24
	so = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < so {
		fR = iS
		fS = iR
		aG = c9
		a1 = c8
		goto az
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sp
	if sp != 0 {
		fR = iS
		fS = iR
		aG = c9
		a1 = c8
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fR = iS
	fS = iR
	aG = c9
	a1 = c8
	goto az
gu:
	sw = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sw {
		W = c3
		K = aY
		goto z
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = sx
	if sx != 0 {
		W = c3
		K = aY
		goto z
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	W = c3
	K = aY
	goto z
fe:
	sK = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < sK {
		goto cP
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sL
	if sL != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cP:
	sM = m.G5
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < sN {
		sP = sM
		goto gy
	}
	sO = m.G5
	*(*int32)(unsafe.Add(a, uint32(sO))) = sN + 1
	sP = sO
gy:
	kt = a2
	ku = b
	kv = d
	kw = c
	kx = sP
	ky = a3
	kz = h
	kA = 0
	kB = a4
	kC = a5
	kD = p
	kE = f
	kF = d
	goto cU
}
func Fn4502(m *base.Module, l0 int32) int32 {
	a := m.M
	var lR, b, lS, c1, lT, lU, lV, c2, c3, bN, b5, c4, c5, c6, c7, c8 int32
	var c9, b6, lW, lX, lY, lZ, b7, da, b8, db, l1, dc, b9, l2, dd, l3 int32
	var de, df, dg, dh, di, dj, dk, ca, F, bg, dl, dm, cb, l4, l5, aH int32
	var bO, ao, l6, l7, dn, do, l8, dp, dq, cc, bh, l9, ma, cd, bP, ce int32
	var cf, bQ, bR, cg, ch, bS, ci, mb, mc, dr, ds, bT, md, bU, dt, du int32
	var me, dv, dw, cj, bV, dx, dy, dz, ck, cl, dA, dB, dC, dD, dE, cm int32
	var cn, mf, mg, mh, dF, bW, mi, dG, mj, dH, mk, ml, dI, bi, dJ, dK int32
	var dL, dM, mm, mn, dN, mo, mp, co, mq, dO, mr, ms, mt, cp, mu, mv int32
	var mw, mx, cq, my, mz, dP, mA, mB, mC, mD, mE, mF, mG, mH, bj, bk int32
	var mI, mJ, aI, dQ, mK, mL, mM, dR, dS, dT, mN, cr, mO, ap, dU, mP int32
	var dV, aJ, dW, mQ, mR, mS, dX, dY, dZ, d0, d1, mT, cs, mU, aq, d2 int32
	var mV, d3, aK, d4, mW, mX, mY, d5, d6, d7, d8, bl, mZ, m0, m1, m2 int32
	var ct, m3, E, bX, d9, ea, eb, ag, ec, aL, ed, m4, m5, m6, ee, ef int32
	var aM, eg, m7, m8, m9, eh, ei, aN, ej, na, nb, nc, ek, el, aO, em int32
	var nd, ne, nf, en, eo, ep, eq, er, ng, cu, nh, ar, es, ni, et, aP int32
	var eu, nj, nk, nl, ev, ew, ex, ey, ez, nm, cv, nn, as, eA, no, eB int32
	var aQ, eC, np, nq, nr, eD, eE, eF, eG, cw, ns, nt, nu, at, eH, nv int32
	var eI, aR, eJ, nw, nx, ny, eK, eL, eM, eN, aS, nz, nA, nB, nC, nD int32
	var C, bm, eO, eP, eQ, eR, O, eS, aT, eT, nE, nF, nG, eU, eV, aU int32
	var eW, nH, nI, nJ, eX, eY, aV, eZ, nK, nL, nM, e0, e1, aW, e2, nN int32
	var nO, nP, e3, e4, aX, e5, nQ, nR, nS, e6, e7, e8, e9, cx, nT, nU int32
	var nV, au, fa, nW, fb, aY, fc, nX, nY, nZ, fd, fe, ff, fg, cy, n0 int32
	var fh, n1, P, fi, fj, bY, fk, aZ, fl, n2, n3, n4, fm, fn, a0, fo int32
	var n5, n6, n7, fp, fq, fr, fs, cz, n8, n9, ft, oa, av, fu, ob, fv int32
	var a1, fw, oc, od, oe, fx, fy, fz, fA, of, og, Q, oh, oi, oj, ok int32
	var fB, fC, fD, fE, fF, cA, ol, om, on, aw, fG, oo, fH, a2, fI, op int32
	var oq, or, fJ, fK, fL, fM, bZ, os, ot, ou, fN, ov, R, fO, fP, b0 int32
	var fQ, a3, fR, ow, ox, oy, fS, fT, a4, fU, oz, oA, oB, fV, fW, fX int32
	var fY, cB, oC, oD, oE, oF, c, fZ, t, f0, oG, oH, oI, f1, oJ, f2 int32
	var oK, f3, oL, f4, oM, f5, oN, f6, oO, f7, oP, f8, oQ, f9, oR, ga int32
	var oS, gb, oT, gc, oU, gd, oV, ge, oW, gf, oX, gg, oY, gh, oZ, gi int32
	var o0, gj, o1, gk, o2, gl, o3, gm, o4, gn, o5, gp, o6, gq, o7, gr int32
	var o8, gs, o9, gt, pa, gu, pb, gv, pc, gw, pd, gx, pe, gy, pf, gz int32
	var pg, gA, ph, gB, pi, gC, pj, gD, pk, gE, pl, gF, pm, gG, pn, gH int32
	var po, gI, pp, gJ, pq, gK, pr, gL, ps, gM, pt, gN, pu, gO, pv, gP int32
	var pw, gQ, px, gR, py, gS, pz, gT, pA, cC, gU, pB, pC, pD, gV, gW int32
	var cD, pE, pF, pG, j, d, gX, gY, pH, pI, pJ, gZ, g0, pK, pL, pM int32
	var g1, g2, pN, pO, pP, g3, g4, pQ, pR, pS, g5, g6, pT, pU, pV, g7 int32
	var g8, pW, pX, pY, g9, ha, pZ, p0, p1, hb, hc, p2, p3, p4, hd, he int32
	var p5, p6, p7, hf, hg, p8, p9, qa, hh, hi, qb, qc, qd, hj, hk, qe int32
	var qf, qg, hl, hm, qh, qi, qj, hn, ho, qk, ql, qm, hp, hq, qn, qo int32
	var qp, hr, hs, qq, qr, qs, ht, hu, qt, qu, qv, hv, hw, qw, qx, qy int32
	var hx, hy, qz, qA, qB, hz, hA, qC, qD, qE, hB, hC, qF, qG, qH, hD int32
	var hE, qI, qJ, qK, hF, hG, qL, qM, qN, hH, hI, qO, qP, qQ, hJ, hK int32
	var qR, qS, qT, hL, hM, qU, qV, qW, hN, hO, qX, qY, qZ, hP, hQ, q0 int32
	var q1, q2, hR, hS, q3, q4, q5, hT, hU, q6, q7, q8, hV, hW, q9, ra int32
	var rb, hX, hY, rc, rd, re, hZ, h0, rf, rg, rh, h1, h2, ri, rj, rk int32
	var h3, h4, rl, rm, rn, h5, h6, ro, rp, rq, h7, h8, rr, rs, rt, h9 int32
	var ia, ru, rv, rw, ib, ic, rx, ry, rz, id, ie, rA, rB, rC, ig, ih int32
	var rD, rE, rF, ii, ij, rG, rH, rI, ik, il, rJ, rK, rL, im, in, rM int32
	var rN, rO, io, ip, rP, rQ, rR, iq, ir, rS, rT, rU, is, it, rV, rW int32
	var rX, iu, iv, rY, rZ, r0, iw, ix, r1, r2, r3, iy, iz, r4, r5, r6 int32
	var r7, r8, r9, iA, sa, sb, iB, iC, iD, iE, sc, sd, iF, iG, iH, se int32
	var sf, iI, cE, bn, H, cF, sg, sh, si, sj, S, iJ, sk, sl, sm, iK int32
	var sn, so, sp, bo, iL, sq, sr, ss, st, T, su, iM, iN, iO, iP, iQ int32
	var iR, sv, sw, sx, iS, sy, sz, iT, iU, iV, iW, bp, G, iX, iY, sA int32
	var sB, sC, iZ, i0, sD, sE, sF, i1, i2, sG, sH, sI, i3, i4, sJ, sK int32
	var sL, bq, sM, sN, sO, sP, ah, sQ, br, ax, i5, i6, sR, sS, sT, i7 int32
	var sU, sV, i8, i9, ja, jb, b1, jc, sW, sX, U, sY, sZ, s0, s1, jd int32
	var je, jf, jg, jh, cG, Y, ji, jj, s2, s3, s4, jk, jl, s5, s6, s7 int32
	var cH, bs, s8, s9, ta, tb, Z, tc, bt, td, te, tf, jm, tg, th, jn int32
	var jo, jp, jq, cI, aa, jr, js, ti, tj, tk, jt, ju, tl, tm, tn, cJ int32
	var bu, to, tp, tq, tr, ab, ts, bv, tt, tu, tv, jv, tw, tx, jw, jx int32
	var jy, jz, cK, jA, bw, ty, tz, tA, tB, ai, tC, tD, tE, tF, jB, tG int32
	var tH, jC, jD, jE, jF, jG, tI, tJ, ay, tK, jH, jI, tL, tM, tN, jJ int32
	var jK, jL, jM, cL, tO, tP, tQ, p, cM, aj, jN, jO, tR, tS, tT, cN int32
	var bx, tU, tV, tW, tX, ac, tY, by, tZ, t0, t1, jP, t2, t3, jQ, jR int32
	var jS, jT, bz, ad, jU, jV, t4, t5, t6, jW, bA, t7, t8, t9, ua, az int32
	var ub, bB, jX, uc, ud, aA, jY, jZ, ue, uf, ug, j0, uh, ui, j1, j2 int32
	var j3, j4, cO, a5, uj, uk, ak, ae, j5, j6, ul, um, un, j7, bC, uo int32
	var up, uq, ur, aB, us, bD, aC, j8, j9, ka, kb, ut, uu, uv, kc, uw int32
	var ux, kd, ke, kf, kg, kh, ki, uy, uz, aD, uA, kj, kk, uB, uC, uD int32
	var kl, km, kn, ko, uE, uF, a6, z, I, kp, b2, V, uG, uH, uI, kq int32
	var uJ, kr, uK, uL, uM, aE, ks, a7, kt, ku, kv, kw, kx, ky, kz, uN int32
	var uO, uP, kA, kB, J, kC, cP, kD, uQ, uR, uS, kE, kF, uT, uU, uV int32
	var cQ, bE, uW, uX, uY, uZ, al, u0, bF, kG, u1, u2, u3, kH, kI, K int32
	var cR, kJ, u4, u5, u6, kK, u7, u8, u9, bG, va, vb, vc, vd, am, ve int32
	var bH, kL, kM, vf, vg, vh, kN, kO, bI, vi, vj, af, vk, kP, vl, kQ int32
	var vm, vn, L, b3, kR, kS, kT, vo, vp, a8, kU, cS, kV, kW, kX, a9 int32
	var kY, kZ, k0, k1, vq, vr, vs, k2, k3, x, W, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int32
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, k4, k5, vX, vY, vZ, k6, k7 int32
	var y, X, k8, v0, v1, v2, k9, v3, v4, v5, la, v6, v7, v8, lb, v9 int32
	var wa, wb, lc, wc, wd, we, ld, wf, wg, wh, le, wi, wj, wk, lf, wl int32
	var wm, wn, lg, wo, wp, wq, lh, wr, ws, wt, li, lj, wu, wv, ww, lk int32
	var ll, N, cT, lm, wx, wy, wz, ln, wA, wB, wC, bJ, wD, wE, wF, wG int32
	var an, wH, bK, lo, lp, wI, wJ, wK, lq, lr, ba, ls, lt, wL, wM, wN int32
	var lu, lv, lw, u, lx, cU, cV, bL, bM, ly, cW, o, D, bb, bc, bd int32
	var lz, A, B, k, l, n, lA, g, f, e, h, i, lB, lC, lD, lE int32
	var q, r, s, lF, lG, be, bf, aF, aG, lH, lI, lJ, wO, wP, wQ, cX int32
	var cY, lK, lL, v, w, wR, lM, wS, wT, cZ, lN, b4, wU, lO, lP, wV int32
	var wW, wX, wY, wZ, w0, lQ, c0 int32
	var w1, w2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = l1, su, sQ, tc, ts, tC, tK, tY, ub, us, uA, u0, ve, wH
	lR = m.G0
	b = lR - 256
	m.G0 = b
	lS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[45])))
	if c1 == 0 {
		goto a4
	}
	if c1 != l0 {
		goto a5
	}
	c0 = 0
F:
	m.G0 = b + 256
	return c0
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2 + 1
a6:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[45]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46]))) = bN
	b5 = 0
	if bN != 0 {
		goto a7
	}
	v = b5
	w = 1
f:
	wR = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[45])))
	if lM == 0 {
		goto a8
	}
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[46])))
	if v^1|base.B2i32(wT == 0) != 0 {
		b4 = lM
		goto a9
	}
	cZ = m.G1
	Fn4518(m, cZ+56738, w, cZ+3249)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[45])))
	if lN == 0 {
		goto j
	}
	b4 = lN
a9:
	wU = m.G1
	*(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[45]))) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lO {
		goto j
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lP
	if lP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[45])))
	if w0 != 0 {
		goto ba
	}
	lQ = -1
bb:
	c0 = lQ
	goto F
a5:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+122985)
	a = m.M
	c0 = -1
	goto F
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c4 + 1
bc:
	c5 = m.G1
	c6 = m.Env.PyImport_AddModuleRef(m, c5+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47]))) = c6
	if c6 == 0 {
		v = b5
		w = 1
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48]))) = c8
	if c8 == 0 {
		v = b5
		w = 1
		goto f
	}
	c9 = 0
	b6 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[45])))
	lX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[47])))
	lY = m.Env.PyObject_SetAttrString(m, lW, b6+95811, lX)
	a = m.M
	if !(c9 <= lY) {
		v = c9
		w = 1
		goto f
	}
	lZ = m.G7
	b7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if b7&-65536 == 51314688 {
		goto bd
	}
	da = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b7)>>(uint(da)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8 + 56743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8 + 54375
	db = b + 48
	l1 = m.Env.PyOS_snprintf(m, db, int32(200), b8+72655, b+da)
	a = m.M
	dc = 1
	b9 = 0
	l2 = m.Env.PyErr_WarnEx(m, b9, db, dc)
	a = m.M
	if l2 < b9 {
		v = b9
		w = dc
		goto f
	}
bd:
	dd = 0
	l3 = m.G1
	de = m.Env.PyTuple_New(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[49]))) = de
	if de == 0 {
		v = dd
		w = 1
		goto f
	}
	df = 0
	dg = m.G1
	dh = m.Env.PyBytes_FromStringAndSize(m, dg+125320, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[50]))) = dh
	if dh == 0 {
		v = df
		w = 1
		goto f
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+125320, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[51]))) = dk
	if dk == 0 {
		v = di
		w = 1
		goto f
	}
	ca = 0
	F = m.Env.PyBytes_FromStringAndSize(m, ca, int32(5355))
	a = m.M
	if F == ca {
		v = ca
		w = 1
		goto f
	}
	bg = F + 16
	dl = 0
	dm = dl
	cb = dl
be:
	l4 = m.G1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+338512+cb))))
	aH = dm
	bO = l5 | 65280
	ao = cb + 1
bf:
	if bO&1 == 0 {
		goto bg
	}
	l6 = m.G1
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+338512+ao))))
	*(*uint8)(unsafe.Add(a, uint32(bg+aH))) = uint8(l7)
	dn = 1
	bQ = aH + dn
	bR = ao + dn
bh:
	if 5355 <= uint32(bQ) {
		goto bi
	}
	if bO&512 == 0 {
		dm = bQ
		cb = bR
		goto be
	}
	aH = bQ
	bO = int32(uint32(bO) >> 1)
	ao = bR
	goto bf
bi:
	if bR != 3573 {
		goto bj
	}
	cg = 0
	ch = cg
	bS = cg
	ci = cg
bk:
	mb = m.G1
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+337376+bS))))
	dr = mc & 127
	ds = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, bg+ch, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	if bT == ds {
		bU = bT
		goto G
	}
	if uint32(ci) < 60 {
		bU = bT
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bU = md
G:
	if bU != 0 {
		goto bl
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	v = 0
	w = 1
	goto f
bg:
	do = ao + 2
	l8 = m.G1
	dp = l8 + 338512 + ao
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	cc = dq & 255
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bm
	}
	cd = do
	bP = bh
	ce = cc
I:
	cf = bP + 3
	if cf == 0 {
		goto bn
	}
	base.MemoryCopy(m, bg+aH, bg+(aH-(ce+bP))+-3, cf)
bn:
	bQ = cf + aH
	bR = cd
	goto bh
bm:
	if !(base.I32_extend8_s(bh) < 0) {
		cd = do
		bP = bh & 31
		ce = bh<<2&384 + cc
		goto I
	}
	l9 = m.G1
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9+338512+ao+2))))
	cd = ao + 3
	bP = ma
	ce = bh<<7&16256 + cc
	goto I
bj:
	wO = m.G1
	wP = m.G6
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	m.Env.PyErr_SetString(m, wQ, wO+71636)
	a = m.M
	cX = 1
	cY = 0
	lK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lK {
		v = cY
		w = cX
		goto f
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lL
	if lL != 0 {
		v = cY
		w = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = cY
	w = cX
	goto f
bo:
	cj = dv
	bV = -48
bp:
	dx = m.G1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+338464+bV+48))))
	dz = m.Env.PyBytes_FromStringAndSize(m, bg+cj, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx+989380+bV+1328))) = dz
	if dz != 0 {
		goto bq
	}
	ck = 1
	cl = 0
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		v = cl
		w = ck
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		v = cl
		w = ck
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = cl
	w = ck
	goto f
bl:
	me = m.G1
	*(*int32)(unsafe.Add(a, uint32(me+989380+bS+204))) = bU
	dv = ch + dr
	dw = ci + 1
	if dw != 269 {
		ch = dv
		bS = bS + 4
		ci = dw
		goto bk
	}
	goto bo
br:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	cm = 204
bs:
	cn = 1
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf+989380+cm)))
	mh = m.Env.PyObject_Hash(m, mg)
	a = m.M
	if mh == -1 {
		goto bt
	}
	dF = cm + 4
	if dF != 1328 {
		cm = dF
		goto bs
	}
	bW = 0
	mi = m.G1
	dG = m.Env.PyLong_FromLong(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[52]))) = dG
	if dG == bW {
		v = bW
		w = cn
		goto f
	}
	mj = m.G1
	dH = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[53]))) = dH
	if dH == 0 {
		v = bW
		w = cn
		goto f
	}
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk != 0 {
		goto i
	}
	ml = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ml
	dI = 1
	bi = m.Env.PyTuple_Pack(m, dI, b)
	a = m.M
	if bi == 0 {
		goto bu
	}
	dJ = m.G1
	dK = Fn4503(m, 0, dJ+833568, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[54]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dL {
		dN = dK
		goto bv
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dM
	if dM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bw:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[54])))
	dN = mn
bv:
	if dN != 0 {
		goto K
	}
bu:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto K
	}
	v = dI
	w = 1
	goto f
bq:
	dC = bV + 4
	if dC != 0 {
		cj = cj + dy
		bV = dC
		goto bp
	}
	goto br
i:
	lJ = 1
	v = lJ
	w = lJ
	goto f
l:
	lH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lH {
		v = bj
		w = aF
		goto f
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lI
	if lI != 0 {
		v = bj
		w = aF
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	v = bj
	w = aF
	goto f
m:
	if bf == 0 {
		v = bj
		w = be
		goto f
	}
	aF = be
	aG = bf
	goto l
e:
	lF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lF {
		be = q
		bf = r
		goto m
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lG
	if lG != 0 {
		be = q
		bf = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	be = q
	bf = r
	goto m
a:
	lB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lB {
		goto L
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lC
	if lC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if e == 0 {
		goto q
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lD {
		goto q
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lE
	if lE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if i == 0 {
		be = g
		bf = h
		goto m
	}
	q = g
	r = h
	s = i
	goto e
b:
	lA = 0
	g = k
	f = l
	e = lA
	h = n
	i = lA
	goto a
g:
	k = A
	l = B
	n = 0
	goto b
k:
	lz = 0
	g = bb
	f = bc
	e = lz
	h = lz
	i = bd
	goto a
h:
	g = 62
	f = j
	e = d
	h = D
	i = 0
	goto a
c:
	g = 62
	f = j
	e = d
	h = 0
	i = o
	goto a
r:
	g = bn
	f = j
	e = H
	h = 0
	i = S
	goto a
s:
	g = bp
	f = j
	e = 0
	h = G
	i = cW
	goto a
M:
	g = bp
	f = j
	e = i3
	h = G
	i = 0
	goto a
n:
	ly = 0
	g = bL
	f = j
	e = ly
	h = ly
	i = bM
	goto a
t:
	g = cG
	f = j
	e = cV
	h = Y
	i = 0
	goto a
u:
	g = cI
	f = j
	e = cU
	h = 0
	i = aa
	goto a
N:
	g = cM
	f = p
	e = 0
	h = aj
	i = lx
	goto a
d:
	v = 1
	w = u
	goto f
O:
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto P
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fF
	if fF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if fD == 0 {
		goto o
	}
	cA = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[56])))
	on = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[57])))
	aw = Fn4510(m, om, b+48, 1, on, 2)
	a = m.M
	if aw != 0 {
		goto bx
	}
	u = 23
	goto d
bt:
	v = 0
	w = cn
	goto f
K:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto i
	}
	co = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
	dO = Fn4503(m, mq, co+833656, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58]))) = dO
	if dO != 0 {
		goto by
	}
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr != 0 {
		goto i
	}
by:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[59])))
	if mt == 0 {
		goto bz
	}
	cp = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	mv = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[60])))
	mw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[61])))
	mx = m.Env.PyObject_SetAttr(m, mu, mv, mw)
	a = m.M
	if mx < 0 {
		goto i
	}
bz:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto i
	}
	my = m.G1
	mz = m.Env.PyDict_GetItemString(m, cq, my+56743)
	a = m.M
	if mz != 0 {
		goto bA
	}
	dP = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[45])))
	mB = m.Env.PyDict_SetItemString(m, cq, dP+56743, mA)
	a = m.M
	if mB < 0 {
		goto i
	}
bA:
	mC = Fn4504(m)
	a = m.M
	if mC < 0 {
		goto i
	}
	mD = Fn4505(m)
	a = m.M
	if mD < 0 {
		goto i
	}
	mE = Fn4506(m)
	a = m.M
	if mE < 0 {
		goto i
	}
	mF = Fn4507(m)
	a = m.M
	if mF < 0 {
		goto i
	}
	mG = Fn4508(m)
	a = m.M
	if mG < 0 {
		goto i
	}
	mH = Fn4509(m)
	a = m.M
	if mH < 0 {
		goto i
	}
	bj = 1
	bk = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[62])))
	aI = Fn4510(m, mJ, bk, bk, bk, bk)
	a = m.M
	if aI == 0 {
		v = bj
		w = 3
		goto f
	}
	dQ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[46])))
	mL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[62])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, aI)
	a = m.M
	if !(0 <= mM) {
		k = 3
		l = aI
		n = bk
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dS
	if dS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	dT = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mN
	cr = 0
	mO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[64])))
	ap = Fn4510(m, mO, b+48, 1, cr, cr)
	a = m.M
	if ap == 0 {
		u = 4
		goto d
	}
	dU = 4
	mP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[63])))
	aJ = Fn4511(m, ap, dV)
	a = m.M
	if aJ == 0 {
		k = dU
		l = ap
		n = cr
		goto b
	}
	dW = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[46])))
	mS = m.Env.PyDict_SetItem(m, mR, dV, aJ)
	a = m.M
	if !(dW <= mS) {
		g = dU
		f = ap
		e = aJ
		h = 0
		i = dW
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dX {
		goto R
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dY
	if dY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dZ {
		goto S
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0
	if d0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	d1 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mT
	cs = 0
	mU = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[66])))
	aq = Fn4510(m, mU, b+48, 1, cs, cs)
	a = m.M
	if aq == 0 {
		u = 5
		goto d
	}
	d2 = 5
	mV = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[65])))
	aK = Fn4511(m, aq, d3)
	a = m.M
	if aK == 0 {
		k = d2
		l = aq
		n = cs
		goto b
	}
	d4 = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[46])))
	mY = m.Env.PyDict_SetItem(m, mX, d3, aK)
	a = m.M
	if !(d4 <= mY) {
		g = d2
		f = aq
		e = aK
		h = 0
		i = d4
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d5 {
		goto T
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d6
	if d6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	bl = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m2
	ct = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[71])))
	E = Fn4510(m, m3, b+48, 4, ct, ct)
	a = m.M
	if E == 0 {
		u = 6
		goto d
	}
	bX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
	ea = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	ag = 6
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[67])))
	aL = Fn4511(m, E, ec)
	a = m.M
	if aL == 0 {
		k = ag
		l = E
		n = ct
		goto b
	}
	ed = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[46])))
	m6 = m.Env.PyDict_SetItem(m, m5, ec, aL)
	a = m.M
	if !(ed <= m6) {
		g = ag
		f = E
		e = aL
		h = ed
		i = 0
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto V
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	aM = Fn4511(m, E, eb)
	a = m.M
	if aM == 0 {
		A = ag
		B = E
		goto g
	}
	eg = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[46])))
	m9 = m.Env.PyDict_SetItem(m, m8, eb, aM)
	a = m.M
	if !(eg <= m9) {
		g = ag
		f = E
		e = aM
		h = eg
		i = 0
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	aN = Fn4511(m, E, ea)
	a = m.M
	if aN == 0 {
		A = ag
		B = E
		goto g
	}
	ej = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[46])))
	nc = m.Env.PyDict_SetItem(m, nb, ea, aN)
	a = m.M
	if !(ej <= nc) {
		g = ag
		f = E
		e = aN
		h = ej
		i = 0
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	aO = Fn4511(m, E, d9)
	a = m.M
	if aO == 0 {
		A = ag
		B = E
		goto g
	}
	em = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[46])))
	nf = m.Env.PyDict_SetItem(m, ne, d9, aO)
	a = m.M
	if !(em <= nf) {
		g = ag
		f = E
		e = aO
		h = 0
		i = em
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	er = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ng
	cu = 0
	nh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[73])))
	ar = Fn4510(m, nh, b+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		u = 13
		goto d
	}
	es = 13
	ni = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[72])))
	aP = Fn4511(m, ar, et)
	a = m.M
	if aP == 0 {
		k = es
		l = ar
		n = cu
		goto b
	}
	eu = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[46])))
	nl = m.Env.PyDict_SetItem(m, nk, et, aP)
	a = m.M
	if !(eu <= nl) {
		g = es
		f = ar
		e = aP
		h = 0
		i = eu
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ev {
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ew
	if ew != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	ex = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	ez = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nm
	cv = 0
	nn = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[75])))
	as = Fn4510(m, nn, b+48, 1, cv, cv)
	a = m.M
	if as == 0 {
		u = 14
		goto d
	}
	eA = 14
	no = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[74])))
	aQ = Fn4511(m, as, eB)
	a = m.M
	if aQ == 0 {
		k = eA
		l = as
		n = cv
		goto b
	}
	eC = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[46])))
	nr = m.Env.PyDict_SetItem(m, nq, eB, aQ)
	a = m.M
	if !(eC <= nr) {
		g = eA
		f = as
		e = aQ
		h = 0
		i = eC
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eD {
		goto ac
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eE
	if eE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto ad
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	cw = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[77])))
	nu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[78])))
	at = Fn4510(m, nt, b+48, 1, nu, 2)
	a = m.M
	if at == 0 {
		u = 16
		goto d
	}
	eH = 16
	nv = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[76])))
	aR = Fn4511(m, at, eI)
	a = m.M
	if aR == 0 {
		A = eH
		B = at
		goto g
	}
	eJ = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[46])))
	ny = m.Env.PyDict_SetItem(m, nx, eI, aR)
	a = m.M
	if !(eJ <= ny) {
		g = eH
		f = at
		e = aR
		h = 0
		i = eJ
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ae:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
af:
	aS = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	w1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w1
	nC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[83])))
	nD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[84])))
	C = Fn4510(m, nC, b+48, 5, nD, 2)
	a = m.M
	if C == 0 {
		u = 17
		goto d
	}
	bm = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	eP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[82])))
	eQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	eR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	O = 17
	eS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	aT = Fn4511(m, C, eS)
	a = m.M
	if aT == 0 {
		A = O
		B = C
		goto g
	}
	eT = 0
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[46])))
	nG = m.Env.PyDict_SetItem(m, nF, eS, aT)
	a = m.M
	if !(eT <= nG) {
		g = O
		f = C
		e = aT
		h = eT
		i = 0
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	aU = Fn4511(m, C, eR)
	a = m.M
	if aU == 0 {
		A = O
		B = C
		goto g
	}
	eW = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[46])))
	nJ = m.Env.PyDict_SetItem(m, nI, eR, aU)
	a = m.M
	if !(eW <= nJ) {
		g = O
		f = C
		e = aU
		h = eW
		i = 0
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		goto ah
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	aV = Fn4511(m, C, eQ)
	a = m.M
	if aV == 0 {
		A = O
		B = C
		goto g
	}
	eZ = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[46])))
	nM = m.Env.PyDict_SetItem(m, nL, eQ, aV)
	a = m.M
	if !(eZ <= nM) {
		g = O
		f = C
		e = aV
		h = eZ
		i = 0
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e0 {
		goto ai
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e1
	if e1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	aW = Fn4511(m, C, eP)
	a = m.M
	if aW == 0 {
		A = O
		B = C
		goto g
	}
	e2 = 0
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[46])))
	nP = m.Env.PyDict_SetItem(m, nO, eP, aW)
	a = m.M
	if !(e2 <= nP) {
		g = O
		f = C
		e = aW
		h = e2
		i = 0
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		goto aj
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	aX = Fn4511(m, C, eO)
	a = m.M
	if aX == 0 {
		A = O
		B = C
		goto g
	}
	e5 = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[46])))
	nS = m.Env.PyDict_SetItem(m, nR, eO, aX)
	a = m.M
	if !(e5 <= nS) {
		g = O
		f = C
		e = aX
		h = 0
		i = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto ak
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ak:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e8 {
		goto al
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	if e9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	cx = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[87])))
	nV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[88])))
	au = Fn4510(m, nU, b+48, 1, nV, 2)
	a = m.M
	if au == 0 {
		u = 18
		goto d
	}
	fa = 18
	nW = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[86])))
	aY = Fn4511(m, au, fb)
	a = m.M
	if aY == 0 {
		A = fa
		B = au
		goto g
	}
	fc = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[46])))
	nZ = m.Env.PyDict_SetItem(m, nY, fb, aY)
	a = m.M
	if !(fc <= nZ) {
		g = fa
		f = au
		e = aY
		h = 0
		i = fc
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto am
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	ff = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ff {
		goto an
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fg
	if fg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	cy = m.G1
	w2 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w2
	n0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[62])))
	fh = 2
	n1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[90])))
	P = Fn4510(m, n0, b+48, fh, n1, fh)
	a = m.M
	if P == 0 {
		u = 19
		goto d
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[91])))
	bY = 19
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[89])))
	aZ = Fn4511(m, P, fk)
	a = m.M
	if aZ == 0 {
		A = bY
		B = P
		goto g
	}
	fl = 0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[46])))
	n4 = m.Env.PyDict_SetItem(m, n3, fk, aZ)
	a = m.M
	if !(fl <= n4) {
		g = bY
		f = P
		e = aZ
		h = fl
		i = 0
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fm {
		goto ao
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn
	if fn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	a0 = Fn4511(m, P, fj)
	a = m.M
	if a0 == 0 {
		A = bY
		B = P
		goto g
	}
	fo = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[46])))
	n7 = m.Env.PyDict_SetItem(m, n6, fj, a0)
	a = m.M
	if !(fo <= n7) {
		g = bY
		f = P
		e = a0
		h = 0
		i = fo
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	fr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fr {
		goto aq
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fs
	if fs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	cz = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
	ft = 1
	oa = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[94])))
	av = Fn4510(m, n9, b+48, ft, oa, ft)
	a = m.M
	if av == 0 {
		u = 20
		goto d
	}
	fu = 20
	ob = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[92])))
	a1 = Fn4511(m, av, fv)
	a = m.M
	if a1 == 0 {
		A = fu
		B = av
		goto g
	}
	fw = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[46])))
	oe = m.Env.PyDict_SetItem(m, od, fv, a1)
	a = m.M
	if !(fw <= oe) {
		g = fu
		f = av
		e = a1
		h = 0
		i = fw
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto as
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fA
	if fA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[67])))
	Q = Fn4512(m, og)
	a = m.M
	if Q == 0 {
		u = 22
		goto d
	}
	oh = m.G18
	if Q == oh {
		goto at
	}
	oi = m.G17
	if Q == oi {
		goto at
	}
	oj = m.G5
	if Q != oj {
		goto bB
	}
at:
	ok = m.G18
	fD = base.B2i32(Q == ok)
	goto O
bB:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fB <= fC {
		fD = fC
		goto O
	}
	k = 22
	l = Q
	n = fB
	goto b
o:
	cB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[46])))
	oD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[95])))
	oE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[96])))
	oF = m.Env.PyDict_SetItem(m, oC, oD, oE)
	a = m.M
	if 0 <= oF {
		goto bC
	}
	u = 26
	goto d
bx:
	fG = 23
	oo = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[55])))
	a2 = Fn4511(m, aw, fH)
	a = m.M
	if a2 == 0 {
		A = fG
		B = aw
		goto g
	}
	fI = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[46])))
	or = m.Env.PyDict_SetItem(m, oq, fH, a2)
	a = m.M
	if !(fI <= or) {
		g = fG
		f = aw
		e = a2
		h = 0
		i = fI
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto au
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fK
	if fK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
au:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto av
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	bZ = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[99])))
	fN = 2
	ov = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	R = Fn4510(m, ou, b+48, fN, ov, fN)
	a = m.M
	if R == 0 {
		u = 24
		goto d
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[98])))
	b0 = 24
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[97])))
	a3 = Fn4511(m, R, fQ)
	a = m.M
	if a3 == 0 {
		A = b0
		B = R
		goto g
	}
	fR = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[46])))
	oy = m.Env.PyDict_SetItem(m, ox, fQ, a3)
	a = m.M
	if !(fR <= oy) {
		g = b0
		f = R
		e = a3
		h = fR
		i = 0
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	a4 = Fn4511(m, R, fP)
	a = m.M
	if a4 == 0 {
		A = b0
		B = R
		goto g
	}
	fU = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[46])))
	oB = m.Env.PyDict_SetItem(m, oA, fP, a4)
	a = m.M
	if !(fU <= oB) {
		g = b0
		f = R
		e = a4
		h = 0
		i = fU
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fY
	if fY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto o
bC:
	c = m.Env.X_PyDict_NewPresized(m, int32(28))
	a = m.M
	if c == 0 {
		u = 31
		goto d
	}
	fZ = 0
	t = 31
	f0 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[101])))
	oH = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[102])))
	oI = m.Env.PyDict_SetItem(m, c, oG, oH)
	a = m.M
	if oI < fZ {
		k = t
		l = c
		n = fZ
		goto b
	}
	f1 = 0
	oJ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[103])))
	oK = m.Env.PyDict_SetItem(m, c, f2, f2)
	a = m.M
	if oK < f1 {
		k = t
		l = c
		n = f1
		goto b
	}
	f3 = 0
	oL = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[104])))
	oM = m.Env.PyDict_SetItem(m, c, f4, f4)
	a = m.M
	if oM < f3 {
		k = t
		l = c
		n = f3
		goto b
	}
	f5 = 0
	oN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[105])))
	oO = m.Env.PyDict_SetItem(m, c, f6, f6)
	a = m.M
	if oO < f5 {
		k = t
		l = c
		n = f5
		goto b
	}
	f7 = 0
	oP = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[106])))
	oQ = m.Env.PyDict_SetItem(m, c, f8, f8)
	a = m.M
	if oQ < f7 {
		k = t
		l = c
		n = f7
		goto b
	}
	f9 = 0
	oR = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[107])))
	oS = m.Env.PyDict_SetItem(m, c, ga, ga)
	a = m.M
	if oS < f9 {
		k = t
		l = c
		n = f9
		goto b
	}
	gb = 0
	oT = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[108])))
	oU = m.Env.PyDict_SetItem(m, c, gc, gc)
	a = m.M
	if oU < gb {
		k = t
		l = c
		n = gb
		goto b
	}
	gd = 0
	oV = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[109])))
	oW = m.Env.PyDict_SetItem(m, c, ge, ge)
	a = m.M
	if oW < gd {
		k = t
		l = c
		n = gd
		goto b
	}
	gf = 0
	oX = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[110])))
	oY = m.Env.PyDict_SetItem(m, c, gg, gg)
	a = m.M
	if oY < gf {
		k = t
		l = c
		n = gf
		goto b
	}
	gh = 0
	oZ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[111])))
	o0 = m.Env.PyDict_SetItem(m, c, gi, gi)
	a = m.M
	if o0 < gh {
		k = t
		l = c
		n = gh
		goto b
	}
	gj = 0
	o1 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[112])))
	o2 = m.Env.PyDict_SetItem(m, c, gk, gk)
	a = m.M
	if o2 < gj {
		k = t
		l = c
		n = gj
		goto b
	}
	gl = 0
	o3 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[113])))
	o4 = m.Env.PyDict_SetItem(m, c, gm, gm)
	a = m.M
	if o4 < gl {
		k = t
		l = c
		n = gl
		goto b
	}
	gn = 0
	o5 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[114])))
	o6 = m.Env.PyDict_SetItem(m, c, gp, gp)
	a = m.M
	if o6 < gn {
		k = t
		l = c
		n = gn
		goto b
	}
	gq = 0
	o7 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[115])))
	o8 = m.Env.PyDict_SetItem(m, c, gr, gr)
	a = m.M
	if o8 < gq {
		k = t
		l = c
		n = gq
		goto b
	}
	gs = 0
	o9 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[116])))
	pa = m.Env.PyDict_SetItem(m, c, gt, gt)
	a = m.M
	if pa < gs {
		k = t
		l = c
		n = gs
		goto b
	}
	gu = 0
	pb = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[117])))
	pc = m.Env.PyDict_SetItem(m, c, gv, gv)
	a = m.M
	if pc < gu {
		k = t
		l = c
		n = gu
		goto b
	}
	gw = 0
	pd = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[118])))
	pe = m.Env.PyDict_SetItem(m, c, gx, gx)
	a = m.M
	if pe < gw {
		k = t
		l = c
		n = gw
		goto b
	}
	gy = 0
	pf = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[119])))
	pg = m.Env.PyDict_SetItem(m, c, gz, gz)
	a = m.M
	if pg < gy {
		k = t
		l = c
		n = gy
		goto b
	}
	gA = 0
	ph = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[120])))
	pi = m.Env.PyDict_SetItem(m, c, gB, gB)
	a = m.M
	if pi < gA {
		k = t
		l = c
		n = gA
		goto b
	}
	gC = 0
	pj = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[121])))
	pk = m.Env.PyDict_SetItem(m, c, gD, gD)
	a = m.M
	if pk < gC {
		k = t
		l = c
		n = gC
		goto b
	}
	gE = 0
	pl = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[122])))
	pm = m.Env.PyDict_SetItem(m, c, gF, gF)
	a = m.M
	if pm < gE {
		k = t
		l = c
		n = gE
		goto b
	}
	gG = 0
	pn = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[123])))
	po = m.Env.PyDict_SetItem(m, c, gH, gH)
	a = m.M
	if po < gG {
		k = t
		l = c
		n = gG
		goto b
	}
	gI = 0
	pp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[124])))
	pq = m.Env.PyDict_SetItem(m, c, gJ, gJ)
	a = m.M
	if pq < gI {
		k = t
		l = c
		n = gI
		goto b
	}
	gK = 0
	pr = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[125])))
	ps = m.Env.PyDict_SetItem(m, c, gL, gL)
	a = m.M
	if ps < gK {
		k = t
		l = c
		n = gK
		goto b
	}
	gM = 0
	pt = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[126])))
	pu = m.Env.PyDict_SetItem(m, c, gN, gN)
	a = m.M
	if pu < gM {
		k = t
		l = c
		n = gM
		goto b
	}
	gO = 0
	pv = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[127])))
	pw = m.Env.PyDict_SetItem(m, c, gP, gP)
	a = m.M
	if pw < gO {
		k = t
		l = c
		n = gO
		goto b
	}
	gQ = 0
	px = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[128])))
	py = m.Env.PyDict_SetItem(m, c, gR, gR)
	a = m.M
	if py < gQ {
		k = t
		l = c
		n = gQ
		goto b
	}
	gS = 0
	pz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[129])))
	pA = m.Env.PyDict_SetItem(m, c, gT, gT)
	a = m.M
	if pA < gS {
		bb = t
		bc = c
		bd = gS
		goto k
	}
	cC = 0
	gU = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[46])))
	pC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[130])))
	pD = m.Env.PyDict_SetItem(m, pB, pC, c)
	a = m.M
	if !(cC <= pD) {
		k = 30
		l = c
		n = cC
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto ay
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	cD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[131])))
	pF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[132])))
	pG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[133])))
	j = Fn4513(m, pE, pF, pG)
	a = m.M
	if j == 0 {
		u = 62
		goto d
	}
	d = m.Env.X_PyDict_NewPresized(m, int32(50))
	a = m.M
	if d == 0 {
		k = 62
		l = j
		n = cC
		goto b
	}
	gX = 0
	gY = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[134])))
	pI = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[79])))
	pJ = m.Env.PyDict_SetItem(m, d, pH, pI)
	a = m.M
	if pJ < gX {
		D = gX
		goto h
	}
	gZ = 0
	g0 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[135])))
	pL = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[79])))
	pM = m.Env.PyDict_SetItem(m, d, pK, pL)
	a = m.M
	if pM < gZ {
		D = gZ
		goto h
	}
	g1 = 0
	g2 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[136])))
	pO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[137])))
	pP = m.Env.PyDict_SetItem(m, d, pN, pO)
	a = m.M
	if pP < g1 {
		D = g1
		goto h
	}
	g3 = 0
	g4 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[105])))
	pR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[138])))
	pS = m.Env.PyDict_SetItem(m, d, pQ, pR)
	a = m.M
	if pS < g3 {
		D = g3
		goto h
	}
	g5 = 0
	g6 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[106])))
	pU = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[138])))
	pV = m.Env.PyDict_SetItem(m, d, pT, pU)
	a = m.M
	if pV < g5 {
		D = g5
		goto h
	}
	g7 = 0
	g8 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[104])))
	pX = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[138])))
	pY = m.Env.PyDict_SetItem(m, d, pW, pX)
	a = m.M
	if pY < g7 {
		D = g7
		goto h
	}
	g9 = 0
	ha = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[119])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[139])))
	p1 = m.Env.PyDict_SetItem(m, d, pZ, p0)
	a = m.M
	if p1 < g9 {
		D = g9
		goto h
	}
	hb = 0
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[118])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[140])))
	p4 = m.Env.PyDict_SetItem(m, d, p2, p3)
	a = m.M
	if p4 < hb {
		D = hb
		goto h
	}
	hd = 0
	he = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[101])))
	p6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[141])))
	p7 = m.Env.PyDict_SetItem(m, d, p5, p6)
	a = m.M
	if p7 < hd {
		D = hd
		goto h
	}
	hf = 0
	hg = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[142])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[138])))
	qa = m.Env.PyDict_SetItem(m, d, p8, p9)
	a = m.M
	if qa < hf {
		D = hf
		goto h
	}
	hh = 0
	hi = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[143])))
	qc = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[138])))
	qd = m.Env.PyDict_SetItem(m, d, qb, qc)
	a = m.M
	if qd < hh {
		D = hh
		goto h
	}
	hj = 0
	hk = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[144])))
	qf = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[138])))
	qg = m.Env.PyDict_SetItem(m, d, qe, qf)
	a = m.M
	if qg < hj {
		D = hj
		goto h
	}
	hl = 0
	hm = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[145])))
	qi = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[138])))
	qj = m.Env.PyDict_SetItem(m, d, qh, qi)
	a = m.M
	if qj < hl {
		D = hl
		goto h
	}
	hn = 0
	ho = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[146])))
	ql = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[138])))
	qm = m.Env.PyDict_SetItem(m, d, qk, ql)
	a = m.M
	if qm < hn {
		D = hn
		goto h
	}
	hp = 0
	hq = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[114])))
	qo = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[138])))
	qp = m.Env.PyDict_SetItem(m, d, qn, qo)
	a = m.M
	if qp < hp {
		D = hp
		goto h
	}
	hr = 0
	hs = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[115])))
	qr = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[138])))
	qs = m.Env.PyDict_SetItem(m, d, qq, qr)
	a = m.M
	if qs < hr {
		D = hr
		goto h
	}
	ht = 0
	hu = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[147])))
	qu = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[148])))
	qv = m.Env.PyDict_SetItem(m, d, qt, qu)
	a = m.M
	if qv < ht {
		D = ht
		goto h
	}
	hv = 0
	hw = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[149])))
	qx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[150])))
	qy = m.Env.PyDict_SetItem(m, d, qw, qx)
	a = m.M
	if qy < hv {
		D = hv
		goto h
	}
	hx = 0
	hy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[151])))
	qA = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[152])))
	qB = m.Env.PyDict_SetItem(m, d, qz, qA)
	a = m.M
	if qB < hx {
		o = hx
		goto c
	}
	hz = 0
	hA = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[153])))
	qD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[154])))
	qE = m.Env.PyDict_SetItem(m, d, qC, qD)
	a = m.M
	if qE < hz {
		o = hz
		goto c
	}
	hB = 0
	hC = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[103])))
	qG = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[138])))
	qH = m.Env.PyDict_SetItem(m, d, qF, qG)
	a = m.M
	if qH < hB {
		o = hB
		goto c
	}
	hD = 0
	hE = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[155])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[156])))
	qK = m.Env.PyDict_SetItem(m, d, qI, qJ)
	a = m.M
	if qK < hD {
		o = hD
		goto c
	}
	hF = 0
	hG = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[157])))
	qM = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[158])))
	qN = m.Env.PyDict_SetItem(m, d, qL, qM)
	a = m.M
	if qN < hF {
		o = hF
		goto c
	}
	hH = 0
	hI = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[107])))
	qP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[138])))
	qQ = m.Env.PyDict_SetItem(m, d, qO, qP)
	a = m.M
	if qQ < hH {
		o = hH
		goto c
	}
	hJ = 0
	hK = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[116])))
	qS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[159])))
	qT = m.Env.PyDict_SetItem(m, d, qR, qS)
	a = m.M
	if qT < hJ {
		o = hJ
		goto c
	}
	hL = 0
	hM = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[108])))
	qV = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[160])))
	qW = m.Env.PyDict_SetItem(m, d, qU, qV)
	a = m.M
	if qW < hL {
		o = hL
		goto c
	}
	hN = 0
	hO = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[109])))
	qY = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[161])))
	qZ = m.Env.PyDict_SetItem(m, d, qX, qY)
	a = m.M
	if qZ < hN {
		o = hN
		goto c
	}
	hP = 0
	hQ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[110])))
	q1 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[162])))
	q2 = m.Env.PyDict_SetItem(m, d, q0, q1)
	a = m.M
	if q2 < hP {
		o = hP
		goto c
	}
	hR = 0
	hS = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[111])))
	q4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[163])))
	q5 = m.Env.PyDict_SetItem(m, d, q3, q4)
	a = m.M
	if q5 < hR {
		o = hR
		goto c
	}
	hT = 0
	hU = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[112])))
	q7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[163])))
	q8 = m.Env.PyDict_SetItem(m, d, q6, q7)
	a = m.M
	if q8 < hT {
		o = hT
		goto c
	}
	hV = 0
	hW = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[113])))
	ra = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[164])))
	rb = m.Env.PyDict_SetItem(m, d, q9, ra)
	a = m.M
	if rb < hV {
		o = hV
		goto c
	}
	hX = 0
	hY = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[117])))
	rd = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[138])))
	re = m.Env.PyDict_SetItem(m, d, rc, rd)
	a = m.M
	if re < hX {
		o = hX
		goto c
	}
	hZ = 0
	h0 = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[165])))
	rg = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[138])))
	rh = m.Env.PyDict_SetItem(m, d, rf, rg)
	a = m.M
	if rh < hZ {
		o = hZ
		goto c
	}
	h1 = 0
	h2 = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[166])))
	rj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[167])))
	rk = m.Env.PyDict_SetItem(m, d, ri, rj)
	a = m.M
	if rk < h1 {
		o = h1
		goto c
	}
	h3 = 0
	h4 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[120])))
	rm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[138])))
	rn = m.Env.PyDict_SetItem(m, d, rl, rm)
	a = m.M
	if rn < h3 {
		o = h3
		goto c
	}
	h5 = 0
	h6 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[168])))
	rp = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[138])))
	rq = m.Env.PyDict_SetItem(m, d, ro, rp)
	a = m.M
	if rq < h5 {
		o = h5
		goto c
	}
	h7 = 0
	h8 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[169])))
	rs = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[170])))
	rt = m.Env.PyDict_SetItem(m, d, rr, rs)
	a = m.M
	if rt < h7 {
		o = h7
		goto c
	}
	h9 = 0
	ia = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[171])))
	rv = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[172])))
	rw = m.Env.PyDict_SetItem(m, d, ru, rv)
	a = m.M
	if rw < h9 {
		o = h9
		goto c
	}
	ib = 0
	ic = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[173])))
	ry = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[138])))
	rz = m.Env.PyDict_SetItem(m, d, rx, ry)
	a = m.M
	if rz < ib {
		o = ib
		goto c
	}
	id = 0
	ie = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[174])))
	rB = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[175])))
	rC = m.Env.PyDict_SetItem(m, d, rA, rB)
	a = m.M
	if rC < id {
		o = id
		goto c
	}
	ig = 0
	ih = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[121])))
	rE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[138])))
	rF = m.Env.PyDict_SetItem(m, d, rD, rE)
	a = m.M
	if rF < ig {
		o = ig
		goto c
	}
	ii = 0
	ij = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[122])))
	rH = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[176])))
	rI = m.Env.PyDict_SetItem(m, d, rG, rH)
	a = m.M
	if rI < ii {
		o = ii
		goto c
	}
	ik = 0
	il = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[123])))
	rK = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[138])))
	rL = m.Env.PyDict_SetItem(m, d, rJ, rK)
	a = m.M
	if rL < ik {
		o = ik
		goto c
	}
	im = 0
	in = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[177])))
	rN = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[138])))
	rO = m.Env.PyDict_SetItem(m, d, rM, rN)
	a = m.M
	if rO < im {
		o = im
		goto c
	}
	io = 0
	ip = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[124])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[178])))
	rR = m.Env.PyDict_SetItem(m, d, rP, rQ)
	a = m.M
	if rR < io {
		o = io
		goto c
	}
	iq = 0
	ir = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[125])))
	rT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[138])))
	rU = m.Env.PyDict_SetItem(m, d, rS, rT)
	a = m.M
	if rU < iq {
		o = iq
		goto c
	}
	is = 0
	it = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[126])))
	rW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[138])))
	rX = m.Env.PyDict_SetItem(m, d, rV, rW)
	a = m.M
	if rX < is {
		o = is
		goto c
	}
	iu = 0
	iv = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[127])))
	rZ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[138])))
	r0 = m.Env.PyDict_SetItem(m, d, rY, rZ)
	a = m.M
	if r0 < iu {
		o = iu
		goto c
	}
	iw = 0
	ix = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[128])))
	r2 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[138])))
	r3 = m.Env.PyDict_SetItem(m, d, r1, r2)
	a = m.M
	if r3 < iw {
		o = iw
		goto c
	}
	iy = 0
	iz = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[129])))
	r5 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[138])))
	r6 = m.Env.PyDict_SetItem(m, d, r4, r5)
	a = m.M
	if r6 < iy {
		o = iy
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r8 = m.G16
	r9 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[179])))
	if r7 != r8 {
		goto bD
	}
	sa = m.Env.PyDict_SetItem(m, j, iA, d)
	a = m.M
	iB = sa
bE:
	iC = 0
	if iB < iC {
		o = iC
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		goto az
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iE
	if iE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	sc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sd = m.G16
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[180])))
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[181])))
	if sc != sd {
		goto bF
	}
	se = m.Env.PyDict_SetItem(m, j, iH, iG)
	a = m.M
	iI = se
bG:
	cE = 0
	if cE <= iI {
		goto bH
	}
	k = 65
	l = j
	n = cE
	goto b
bD:
	sb = m.Env.PyObject_SetItem(m, j, iA, d)
	a = m.M
	iB = sb
	goto bE
bF:
	sf = m.Env.PyObject_SetItem(m, j, iH, iG)
	a = m.M
	iI = sf
	goto bG
bH:
	bn = 140
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		k = bn
		l = j
		n = cE
		goto b
	}
	cF = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[182])))
	si = m.G18
	sj = m.Env.PyDict_SetItem(m, H, sh, si)
	a = m.M
	if !(cF <= sj) {
		g = bn
		f = j
		e = H
		h = 0
		i = cF
		goto a
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		g = bn
		f = j
		e = H
		h = 0
		i = cF
		goto a
	}
	iJ = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[83])))
	sl = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[183])))
	sm = m.Env.PyDict_SetItem(m, S, sk, sl)
	a = m.M
	if sm < 0 {
		goto r
	}
	iK = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[182])))
	so = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[138])))
	sp = m.Env.PyDict_SetItem(m, S, sn, so)
	a = m.M
	if sp < 0 {
		goto r
	}
	bo = m.G1
	iL = 0
	sq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[184])))
	sr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132])))
	ss = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[46])))
	st = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[185])))
	T = Fn4514(m, bo+833392, iL, sq, sr, ss, st)
	a = m.M
	if T == iL {
		goto r
	}
	su = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = H
	iM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = iM + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = S
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = iN + 1
bJ:
	iO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iO {
		goto aA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iP
	if iP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	iQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iQ {
		goto aB
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iR
	if iR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	sv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G16
	sx = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[186])))
	if sv != sw {
		goto bK
	}
	sy = m.Env.PyDict_SetItem(m, j, iS, T)
	a = m.M
	iT = sy
bL:
	iU = 0
	if iU <= iT {
		goto bM
	}
	g = bn
	f = j
	e = 0
	h = T
	i = iU
	goto a
bK:
	sz = m.Env.PyObject_SetItem(m, j, iS, T)
	a = m.M
	iT = sz
	goto bL
bM:
	iV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iV {
		goto aC
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iW
	if iW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	bp = 147
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		A = bp
		B = j
		goto g
	}
	iX = 0
	iY = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[187])))
	sB = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[188])))
	sC = m.Env.PyDict_SetItem(m, G, sA, sB)
	a = m.M
	if sC < iX {
		cW = iX
		goto s
	}
	iZ = 0
	i0 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[189])))
	sE = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[190])))
	sF = m.Env.PyDict_SetItem(m, G, sD, sE)
	a = m.M
	if sF < iZ {
		cW = iZ
		goto s
	}
	i1 = 0
	i2 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[191])))
	sH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[190])))
	sI = m.Env.PyDict_SetItem(m, G, sG, sH)
	a = m.M
	if sI < i1 {
		cW = i1
		goto s
	}
	i3 = 0
	i4 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[192])))
	sK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[74])))
	sL = m.Env.PyDict_SetItem(m, G, sJ, sK)
	a = m.M
	if sL < i3 {
		goto M
	}
	bq = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[193])))
	sN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[132])))
	sO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[46])))
	sP = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[194])))
	ah = Fn4514(m, bq+833408, 2, sM, sN, sO, sP)
	a = m.M
	if ah == 0 {
		goto M
	}
	sQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = G
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
	if br == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	ax = Fn4515(m, ah)
	a = m.M
	if ax == 0 {
		bL = bp
		bM = ah
		goto n
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i5 {
		goto aD
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i6
	if i6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	sR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sS = m.G16
	sT = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[195])))
	if sR != sS {
		goto bN
	}
	sU = m.Env.PyDict_SetItem(m, j, i7, ax)
	a = m.M
	i8 = sU
bO:
	i9 = 0
	if i9 <= i8 {
		goto bP
	}
	g = bp
	f = j
	e = 0
	h = ax
	i = i9
	goto a
bN:
	sV = m.Env.PyObject_SetItem(m, j, i7, ax)
	a = m.M
	i8 = sV
	goto bO
bP:
	ja = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ja {
		goto aE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jb
	if jb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	b1 = 0
	jc = 192
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[67])))
	U = Fn4512(m, sX)
	a = m.M
	if U == b1 {
		bL = jc
		bM = b1
		goto n
	}
	sY = m.G18
	if U == sY {
		goto aF
	}
	sZ = m.G17
	if U == sZ {
		goto aF
	}
	s0 = m.G5
	if U != s0 {
		goto bQ
	}
aF:
	s1 = m.G18
	jf = base.B2i32(U == s1)
bR:
	jg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jg {
		goto aG
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jh
	if jh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	if jf != 0 {
		goto p
	}
	cG = 194
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bL = cG
		bM = b1
		goto n
	}
	ji = 0
	jj = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[196])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[197])))
	s4 = m.Env.PyDict_SetItem(m, Y, s2, s3)
	a = m.M
	if s4 < ji {
		cV = ji
		goto t
	}
	jk = 0
	jl = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[192])))
	s6 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[68])))
	s7 = m.Env.PyDict_SetItem(m, Y, s5, s6)
	a = m.M
	if s7 < jk {
		cV = jk
		goto t
	}
	cH = 0
	bs = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[132])))
	ta = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[46])))
	tb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[199])))
	Z = Fn4514(m, bs+833424, cH, s8, s9, ta, tb)
	a = m.M
	if Z == cH {
		cV = cH
		goto t
	}
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 1
	if bt == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	td = *(*int32)(unsafe.Add(a, uint32(j)+4))
	te = m.G16
	tf = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[200])))
	if td != te {
		goto bS
	}
	tg = m.Env.PyDict_SetItem(m, j, jm, Z)
	a = m.M
	jn = tg
bT:
	jo = 0
	if jo <= jn {
		goto bU
	}
	g = cG
	f = j
	e = jo
	h = 0
	i = Z
	goto a
bQ:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jd <= je {
		jf = je
		goto bR
	}
	g = jc
	f = j
	e = jd
	h = U
	i = 0
	goto a
p:
	cI = 203
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		bL = cI
		bM = b1
		goto n
	}
	jr = 0
	js = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[136])))
	tj = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[137])))
	tk = m.Env.PyDict_SetItem(m, aa, ti, tj)
	a = m.M
	if tk < jr {
		cU = jr
		goto u
	}
	jt = 0
	ju = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[192])))
	tm = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[201])))
	tn = m.Env.PyDict_SetItem(m, aa, tl, tm)
	a = m.M
	if tn < jt {
		cU = jt
		goto u
	}
	cJ = 0
	bu = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[202])))
	tp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[132])))
	tq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	tr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
	ab = Fn4514(m, bu+833440, cJ, to, tp, tq, tr)
	a = m.M
	if ab == cJ {
		cU = cJ
		goto u
	}
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv + 1
	if bv == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	tt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tu = m.G16
	tv = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[204])))
	if tt != tu {
		goto bV
	}
	tw = m.Env.PyDict_SetItem(m, j, jv, ab)
	a = m.M
	jw = tw
bW:
	jx = 0
	if jx <= jw {
		goto bX
	}
	g = cI
	f = j
	e = 0
	h = ab
	i = jx
	goto a
bS:
	th = m.Env.PyObject_SetItem(m, j, jm, Z)
	a = m.M
	jn = th
	goto bT
bU:
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jp {
		goto p
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto p
bV:
	tx = m.Env.PyObject_SetItem(m, j, jv, ab)
	a = m.M
	jw = tx
	goto bW
bX:
	jy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jy {
		goto aH
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jz
	if jz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	cK = 0
	jA = 230
	bw = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[205])))
	tz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[132])))
	tA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
	tB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[206])))
	ai = Fn4514(m, bw+833456, cK, ty, tz, tA, tB)
	a = m.M
	if ai == cK {
		bL = jA
		bM = cK
		goto n
	}
	tC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tE = m.G16
	tF = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[207])))
	if tD != tE {
		goto bY
	}
	tG = m.Env.PyDict_SetItem(m, j, jB, ai)
	a = m.M
	jC = tG
bZ:
	jD = 0
	if jD <= jC {
		goto b0
	}
	g = jA
	f = j
	e = 0
	h = ai
	i = jD
	goto a
bY:
	tH = m.Env.PyObject_SetItem(m, j, jB, ai)
	a = m.M
	jC = tH
	goto bZ
b0:
	jE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jE {
		goto aI
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jF
	if jF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	jG = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[131])))
	tJ = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[49])))
	ay = Fn4516(m, tI, tJ, j)
	a = m.M
	if ay == 0 {
		k = 62
		l = j
		n = 0
		goto b
	}
	tK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jH = 0
	jI = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[46])))
	tM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[131])))
	tN = m.Env.PyDict_SetItem(m, tL, tM, ay)
	a = m.M
	if !(jH <= tN) {
		g = 62
		f = j
		e = 0
		h = ay
		i = jH
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jJ {
		goto aJ
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jK
	if jK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jL {
		goto aK
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jM
	if jM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	cL = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[208])))
	tP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[132])))
	tQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[209])))
	p = Fn4513(m, tO, tP, tQ)
	a = m.M
	if p == 0 {
		u = 235
		goto d
	}
	cM = 238
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		A = cM
		B = p
		goto g
	}
	jN = 0
	jO = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[210])))
	tS = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[131])))
	tT = m.Env.PyDict_SetItem(m, aj, tR, tS)
	a = m.M
	if tT < jN {
		lx = jN
		goto N
	}
	cN = 0
	bx = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[211])))
	tV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[132])))
	tW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[46])))
	tX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[212])))
	ac = Fn4514(m, bx+833472, cN, tU, tV, tW, tX)
	a = m.M
	if ac == cN {
		lx = cN
		goto N
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = aj
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
	if by == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	tZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t0 = m.G16
	t1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[186])))
	if tZ != t0 {
		goto b1
	}
	t2 = m.Env.PyDict_SetItem(m, p, jP, ac)
	a = m.M
	jQ = t2
b2:
	jR = 0
	if jR <= jQ {
		goto b3
	}
	g = cM
	f = p
	e = jR
	h = 0
	i = ac
	goto a
b1:
	t3 = m.Env.PyObject_SetItem(m, p, jP, ac)
	a = m.M
	jQ = t3
	goto b2
b3:
	jS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jS {
		goto aL
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jT
	if jT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	bz = 241
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		A = bz
		B = p
		goto g
	}
	jU = 0
	jV = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[192])))
	t5 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[131])))
	t6 = m.Env.PyDict_SetItem(m, ad, t4, t5)
	a = m.M
	if !(jU <= t6) {
		g = bz
		f = p
		e = ad
		h = 0
		i = jU
		goto a
	}
	jW = 0
	bA = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[213])))
	t8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[132])))
	t9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	ua = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[214])))
	az = Fn4514(m, bA+833488, jW, t7, t8, t9, ua)
	a = m.M
	if az == 0 {
		g = bz
		f = p
		e = ad
		h = 0
		i = jW
		goto a
	}
	ub = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ad
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
	if bB == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jX
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = Fn4517(m, ud, b+52, -2147483647)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jY {
		goto aM
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jZ
	if jZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	if aA == 0 {
		bb = bz
		bc = p
		bd = jX
		goto k
	}
	ue = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uf = m.G16
	ug = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[216])))
	if ue != uf {
		goto b4
	}
	uh = m.Env.PyDict_SetItem(m, p, j0, aA)
	a = m.M
	j1 = uh
b5:
	j2 = 0
	if j2 <= j1 {
		goto b6
	}
	g = bz
	f = p
	e = j2
	h = 0
	i = aA
	goto a
b4:
	ui = m.Env.PyObject_SetItem(m, p, j0, aA)
	a = m.M
	j1 = ui
	goto b5
b6:
	j3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	cO = 0
	a5 = 245
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[92])))
	ak = Fn4512(m, uk)
	a = m.M
	if ak == cO {
		bb = a5
		bc = p
		bd = cO
		goto k
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		g = a5
		f = p
		e = 0
		h = ak
		i = cO
		goto a
	}
	j5 = 0
	j6 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[210])))
	um = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[217])))
	un = m.Env.PyDict_SetItem(m, ae, ul, um)
	a = m.M
	if !(j5 <= un) {
		g = a5
		f = p
		e = ae
		h = ak
		i = j5
		goto a
	}
	j7 = 0
	bC = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[218])))
	up = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[132])))
	uq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	ur = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[219])))
	aB = Fn4514(m, bC+833504, j7, uo, up, uq, ur)
	a = m.M
	if aB == 0 {
		g = a5
		f = p
		e = ae
		h = ak
		i = j7
		goto a
	}
	us = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = ae
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bD {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD + 1
	if bD == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD
	if bD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = Fn4517(m, ak, b+52, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j8 {
		goto aO
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j9
	if j9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	ka = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ka {
		goto aP
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kb
	if kb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if aC == 0 {
		A = a5
		B = p
		goto g
	}
	ut = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uu = m.G16
	uv = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[220])))
	if ut != uu {
		goto b7
	}
	uw = m.Env.PyDict_SetItem(m, p, kc, aC)
	a = m.M
	kd = uw
b8:
	ke = 0
	if ke <= kd {
		goto b9
	}
	g = a5
	f = p
	e = ke
	h = 0
	i = aC
	goto a
b7:
	ux = m.Env.PyObject_SetItem(m, p, kc, aC)
	a = m.M
	kd = ux
	goto b8
b9:
	kf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kf {
		goto aQ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kg
	if kg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	kh = 235
	ki = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[208])))
	uz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[49])))
	aD = Fn4516(m, uy, uz, p)
	a = m.M
	if aD == 0 {
		A = kh
		B = p
		goto g
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	kj = 0
	kk = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[46])))
	uC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[208])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, aD)
	a = m.M
	if !(kj <= uD) {
		g = kh
		f = p
		e = kj
		h = 0
		i = aD
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kl {
		goto aR
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = km
	if km != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aS
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[79])))
	a6 = Fn4512(m, uF)
	a = m.M
	if a6 == 0 {
		u = 261
		goto d
	}
	z = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	b2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	V = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	uH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = uI
	kq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kq
	uJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = uJ
	kr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kr
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kr
	uK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uK
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	uL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uM
	aE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[228])))
	if aE == kp {
		kx = a6
		goto ca
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ks {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ks + 1
cb:
	a7 = m.Env.PyObject_Vectorcall(m, a6, b+48|4, int32(-2147483648), aE)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kt {
		goto aT
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ku
	if ku != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	kv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aU:
	if a7 != 0 {
		goto cc
	}
	kx = 0
ca:
	be = 261
	bf = kx
	goto m
cc:
	ky = 0
	kz = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[46])))
	uO = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[229])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, a7)
	a = m.M
	if !(ky <= uP) {
		k = 261
		l = a7
		n = ky
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kA {
		goto aV
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kB
	if kB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		u = 314
		goto d
	}
	kC = 0
	cP = 314
	kD = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[83])))
	uR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[79])))
	uS = m.Env.PyDict_SetItem(m, J, uQ, uR)
	a = m.M
	if uS < kC {
		bb = cP
		bc = J
		bd = kC
		goto k
	}
	kE = 0
	kF = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[192])))
	uU = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[79])))
	uV = m.Env.PyDict_SetItem(m, J, uT, uU)
	a = m.M
	if uV < kE {
		bb = cP
		bc = J
		bd = kE
		goto k
	}
	cQ = 0
	bE = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[230])))
	uX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132])))
	uY = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[46])))
	uZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[231])))
	al = Fn4514(m, bE+833520, cQ, uW, uX, uY, uZ)
	a = m.M
	if al == cQ {
		bb = cP
		bc = J
		bd = cQ
		goto k
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = J
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF + 1
	if bF == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	kG = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[46])))
	u2 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[230])))
	u3 = m.Env.PyDict_SetItem(m, u1, u2, al)
	a = m.M
	if !(0 <= u3) {
		aF = 314
		aG = al
		goto l
	}
	kH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kH {
		goto aW
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kI
	if kI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		u = 335
		goto d
	}
	cR = 335
	kJ = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[83])))
	u5 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[183])))
	u6 = m.Env.PyDict_SetItem(m, K, u4, u5)
	a = m.M
	if !(0 <= u6) {
		aF = cR
		aG = K
		goto l
	}
	kK = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[192])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[79])))
	u9 = m.Env.PyDict_SetItem(m, K, u7, u8)
	a = m.M
	if !(0 <= u9) {
		aF = cR
		aG = K
		goto l
	}
	bG = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[232])))
	vb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132])))
	vc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	vd = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[233])))
	am = Fn4514(m, bG+833536, 0, va, vb, vc, vd)
	a = m.M
	if am == 0 {
		aF = cR
		aG = K
		goto l
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = K
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	if bH == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	kL = 0
	kM = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[46])))
	vg = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[232])))
	vh = m.Env.PyDict_SetItem(m, vf, vg, am)
	a = m.M
	if !(kL <= vh) {
		k = 335
		l = am
		n = kL
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kN {
		goto aX
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kO
	if kO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	bI = 360
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[79])))
	af = Fn4512(m, vj)
	a = m.M
	if af == 0 {
		u = bI
		goto d
	}
	vk = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[179])))
	vl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if kQ == 0 {
		goto cd
	}
	vm = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, af, kP)
	a = m.M
	L = vm
ce:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if L == 0 {
		goto cf
	}
	if 1073741823 < b3 {
		goto aY
	}
	kR = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kR
	if kR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	kS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kS + 1
cg:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	a8 = m.Env.PyObject_VectorcallMethod(m, vp, b+48, int32(-2147483647), kT)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kU {
		goto D
	}
	cS = kU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	if cS != 0 {
		kW = cS
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kV {
		goto D
	}
	kW = kV
ch:
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kX
	if kX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if a8 == 0 {
		u = bI
		goto d
	}
	a9 = m.Env.PySet_New(m, a8)
	a = m.M
	if a9 != 0 {
		goto ci
	}
	k = 360
	l = a8
	n = 0
	goto b
cd:
	vn = m.Env.PyObject_GetAttr(m, af, kP)
	a = m.M
	L = vn
	goto ce
cf:
	if 1073741823 < b3 {
		u = bI
		goto d
	}
	lw = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lw
	if lw != 0 {
		u = bI
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = bI
	goto d
ci:
	kY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kY {
		goto aZ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kZ
	if kZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aZ:
	k0 = 0
	k1 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[46])))
	vr = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[235])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, a9)
	a = m.M
	if !(k0 <= vs) {
		q = 360
		r = k0
		s = a9
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k2 {
		goto a0
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k3
	if k3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a0:
	x = m.Env.PySet_New(m, int32(0))
	a = m.M
	if x == 0 {
		u = 364
		goto d
	}
	W = 364
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[236])))
	vv = m.Env.PySet_Add(m, x, vu)
	a = m.M
	if !(0 <= vv) {
		q = W
		r = 0
		s = x
		goto e
	}
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[237])))
	vy = m.Env.PySet_Add(m, x, vx)
	a = m.M
	if !(0 <= vy) {
		q = W
		r = 0
		s = x
		goto e
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[99])))
	vB = m.Env.PySet_Add(m, x, vA)
	a = m.M
	if !(0 <= vB) {
		q = W
		r = 0
		s = x
		goto e
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[238])))
	vE = m.Env.PySet_Add(m, x, vD)
	a = m.M
	if !(0 <= vE) {
		q = W
		r = 0
		s = x
		goto e
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[239])))
	vH = m.Env.PySet_Add(m, x, vG)
	a = m.M
	if !(0 <= vH) {
		q = W
		r = 0
		s = x
		goto e
	}
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[240])))
	vK = m.Env.PySet_Add(m, x, vJ)
	a = m.M
	if !(0 <= vK) {
		q = W
		r = 0
		s = x
		goto e
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[241])))
	vN = m.Env.PySet_Add(m, x, vM)
	a = m.M
	if !(0 <= vN) {
		q = W
		r = 0
		s = x
		goto e
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[242])))
	vQ = m.Env.PySet_Add(m, x, vP)
	a = m.M
	if !(0 <= vQ) {
		q = W
		r = 0
		s = x
		goto e
	}
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[243])))
	vT = m.Env.PySet_Add(m, x, vS)
	a = m.M
	if !(0 <= vT) {
		q = W
		r = 0
		s = x
		goto e
	}
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[244])))
	vW = m.Env.PySet_Add(m, x, vV)
	a = m.M
	if !(0 <= vW) {
		q = W
		r = 0
		s = x
		goto e
	}
	k4 = 0
	k5 = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[46])))
	vY = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[245])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, x)
	a = m.M
	if !(k4 <= vZ) {
		q = 363
		r = k4
		s = x
		goto e
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k6 {
		goto a1
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k7
	if k7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	y = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if y == 0 {
		u = 376
		goto d
	}
	X = 376
	k8 = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[246])))
	v1 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[126])))
	v2 = m.Env.PyDict_SetItem(m, y, v0, v1)
	a = m.M
	if !(0 <= v2) {
		q = X
		r = 0
		s = y
		goto e
	}
	k9 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[247])))
	v4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[105])))
	v5 = m.Env.PyDict_SetItem(m, y, v3, v4)
	a = m.M
	if !(0 <= v5) {
		q = X
		r = 0
		s = y
		goto e
	}
	la = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[248])))
	v7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[104])))
	v8 = m.Env.PyDict_SetItem(m, y, v6, v7)
	a = m.M
	if !(0 <= v8) {
		q = X
		r = 0
		s = y
		goto e
	}
	lb = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[249])))
	wa = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[106])))
	wb = m.Env.PyDict_SetItem(m, y, v9, wa)
	a = m.M
	if !(0 <= wb) {
		q = X
		r = 0
		s = y
		goto e
	}
	lc = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[250])))
	wd = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[153])))
	we = m.Env.PyDict_SetItem(m, y, wc, wd)
	a = m.M
	if !(0 <= we) {
		q = X
		r = 0
		s = y
		goto e
	}
	ld = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[251])))
	wg = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[118])))
	wh = m.Env.PyDict_SetItem(m, y, wf, wg)
	a = m.M
	if !(0 <= wh) {
		q = X
		r = 0
		s = y
		goto e
	}
	le = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[252])))
	wj = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[119])))
	wk = m.Env.PyDict_SetItem(m, y, wi, wj)
	a = m.M
	if !(0 <= wk) {
		q = X
		r = 0
		s = y
		goto e
	}
	lf = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[253])))
	wm = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[114])))
	wn = m.Env.PyDict_SetItem(m, y, wl, wm)
	a = m.M
	if !(0 <= wn) {
		q = X
		r = 0
		s = y
		goto e
	}
	lg = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[254])))
	wp = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[155])))
	wq = m.Env.PyDict_SetItem(m, y, wo, wp)
	a = m.M
	if !(0 <= wq) {
		q = X
		r = 0
		s = y
		goto e
	}
	lh = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[255])))
	ws = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[117])))
	wt = m.Env.PyDict_SetItem(m, y, wr, ws)
	a = m.M
	if !(0 <= wt) {
		q = X
		r = 0
		s = y
		goto e
	}
	li = 0
	lj = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[46])))
	wv = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[256])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, y)
	a = m.M
	if !(li <= ww) {
		q = 375
		r = li
		s = y
		goto e
	}
	lk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lk {
		goto a2
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ll
	if ll != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		u = 389
		goto d
	}
	cT = 389
	lm = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[134])))
	wy = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[79])))
	wz = m.Env.PyDict_SetItem(m, N, wx, wy)
	a = m.M
	if !(0 <= wz) {
		q = cT
		r = 0
		s = N
		goto e
	}
	ln = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[192])))
	wB = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[257])))
	wC = m.Env.PyDict_SetItem(m, N, wA, wB)
	a = m.M
	if !(0 <= wC) {
		q = cT
		r = 0
		s = N
		goto e
	}
	bJ = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[258])))
	wE = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[132])))
	wF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[46])))
	wG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[259])))
	an = Fn4514(m, bJ+833552, 0, wD, wE, wF, wG)
	a = m.M
	if an == 0 {
		q = cT
		r = 0
		s = N
		goto e
	}
	wH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = N
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	if bK == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	lo = 0
	lp = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[46])))
	wJ = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[258])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, an)
	a = m.M
	if !(lo <= wK) {
		k = 389
		l = an
		n = lo
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lq {
		goto a3
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lr
	if lr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a3:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		goto i
	}
	ls = 0
	lt = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[46])))
	wM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[260])))
	wN = m.Env.PyDict_SetItem(m, wL, wM, ba)
	a = m.M
	if !(ls <= wN) {
		k = 1
		l = ba
		n = ls
		goto b
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lu {
		goto j
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lv
	if lv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto j
a8:
	wV = m.Env.PyErr_Occurred(m)
	a = m.M
	if wV != 0 {
		goto j
	}
	wW = m.G1
	wX = m.G3
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	m.Env.PyErr_SetString(m, wY, wW+56738)
	a = m.M
	goto j
ba:
	lQ = 0
	goto bb
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dG, rj, b, e, ho, rk, eB, rl, cB, hp, hq, rm, rn, ro, hr, eC int32
	var a1, rp, hs, rq, ht, rr, rs, eD, cC, hu, hv, eE, rt, dH, ru, rv int32
	var hw, hx, hy, hz, rw, eF, rx, cD, hA, hB, ry, rz, rA, hC, eG, a2 int32
	var rB, hD, rC, hE, rD, rE, a3, hF, hG, dI, rF, rG, rH, hH, hI, hJ int32
	var rI, eH, rJ, cE, hK, hL, rK, rL, rM, hM, eI, a4, rN, hN, rO, hO int32
	var rP, rQ, eJ, hP, hQ, eK, rR, dJ, rS, rT, hR, hS, hT, hU, rU, eL int32
	var rV, cF, hV, hW, rW, rX, rY, hX, eM, a5, rZ, hY, r0, hZ, r1, r2 int32
	var a6, h0, h1, eN, r3, r4, r5, h2, h3, h4, h5, r6, eO, r7, cG, h6 int32
	var h7, r8, r9, sa, h8, eP, a7, sb, h9, sc, ia, sd, se, au, ib, ic int32
	var eQ, eR, eS, id, ie, ig, ih, sf, sg, dK, eT, ii, ij, ik, il, im int32
	var in, cH, io, f, dL, ip, iq, eU, ir, is, it, sh, iu, si, iv, sj int32
	var sk, x, iw, sl, sm, ix, iy, dM, iz, sn, iA, eV, iB, iC, cI, so int32
	var sp, sq, sr, eW, iD, iE, iF, ss, st, su, dN, iG, eX, iH, iI, iJ int32
	var eY, cJ, cK, iK, iL, iM, iN, iO, iP, sv, eZ, bL, sw, e0, iQ, sx int32
	var sy, sz, e1, iR, iS, i, j, iT, iU, sA, e2, sB, cL, iV, iW, sC int32
	var sD, sE, iX, av, sF, iY, sG, iZ, sH, sI, e3, e4, i0, i1, e5, sJ int32
	var sK, bM, e6, i2, i3, e7, e8, e9, i4, i5, aF, dO, dP, sL, a8, i6 int32
	var sM, s, i7, i8, i9, ja, fa, jb, jc, dQ, o, sN, jd, sO, je, sP int32
	var sQ, W, jf, jg, jh, ji, sR, jj, sS, sT, aG, jk, sU, sV, p, sW int32
	var jl, jm, jn, jo, jp, sX, fb, jq, sY, sZ, fc, jr, s0, js, s1, jt int32
	var s2, s3, aH, fd, ju, s4, jv, s5, s6, s7, fe, s8, s9, jw, jx, jy int32
	var bN, G, t, H, aw, c, ax, k, a9, l, ba, u, bb, y, bc, w int32
	var bd, z, be, D, ay, I, az, J, aA, ta, tb, jz, q, jA, jB, jC int32
	var d, jD, jE, jF, jG, jH, jI, tc, td, bO, ff, jJ, jK, jL, te, tf int32
	var tg, th, ti, tj, tk, tl, jM, jN, tm, bf, jO, jP, jQ, jR, jS, fg int32
	var fh, tn, to, aI, tp, jT, tq, jU, tr, ts, fi, jV, jW, jX, jY, tt int32
	var fj, tu, bP, fk, tv, tw, fl, cM, jZ, j0, fm, fn, fo, j1, j2, bQ int32
	var dR, dS, tx, aJ, j3, ty, j4, j5, j6, j7, j8, j9, fp, ka, kb, kc int32
	var kd, ke, dT, kf, kg, v, kh, ki, tz, kj, tA, kk, tB, kl, tC, tD int32
	var bR, km, tE, tF, fq, cN, kn, ko, fr, fs, kp, kq, bg, dU, dV, tG int32
	var bS, tH, kr, ks, kt, ku, ft, tI, tJ, kv, r, tK, kw, tL, kx, tM int32
	var tN, bh, fu, fv, tO, tP, aK, tQ, ky, tR, kz, tS, tT, bT, kA, kB int32
	var kC, kD, kE, kF, dW, fw, tU, tV, aL, tW, kG, tX, kH, tY, tZ, fx int32
	var kI, kJ, t0, t1, bU, t2, t3, bV, fy, t4, t5, bW, fz, kK, kL, fA int32
	var fB, fC, kM, kN, cO, dX, dY, t6, kO, kP, kQ, kR, kS, fD, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, g, t7, k3, t8, k4, t9, ua, bi int32
	var k5, fE, k6, k7, ub, fF, uc, ud, ue, uf, k8, ug, k9, uh, ui, fG int32
	var bj, uj, uk, ul, um, aM, un, la, uo, lb, up, uq, bk, ur, lc, ld int32
	var dZ, us, le, ut, fH, lf, lg, lh, li, uu, lj, uv, lk, uw, ux, bl int32
	var uy, ll, uz, lm, ln, d0, uA, uB, uC, fI, lo, lp, uD, d1, uE, uF int32
	var fJ, uG, aN, uH, lq, uI, lr, uJ, uK, aB, uL, ls, lt, uM, uN, d2 int32
	var fK, lu, lv, lw, lx, ly, cP, lz, lA, uO, uP, lB, lC, h, uQ, uR int32
	var lD, uS, uT, fL, uU, aO, uV, uW, fM, fN, lE, lF, lG, lH, lI, cQ int32
	var fO, lJ, C, lK, lL, uX, uY, uZ, u0, u1, lM, lN, u2, u3, fP, lO int32
	var u4, u5, d3, lP, lQ, d4, lR, lS, d5, lT, lU, lV, lW, n, fQ, u6 int32
	var u7, fR, u8, aP, u9, va, fS, fT, lX, lY, lZ, l3, fU, cR, l4, l5 int32
	var vb, l6, l7, bm, fV, vc, vd, ve, vf, vg, l8, l9, vh, vi, ma, d6 int32
	var mb, mc, md, vj, vk, fW, vl, aC, vm, cS, me, vn, vo, vp, vq, fX int32
	var vr, mf, mg, mh, vs, mi, vt, mj, vu, vv, aQ, cT, vw, mk, vx, vy int32
	var vz, ml, vA, vB, aR, d7, d8, fY, mm, mn, aD, vC, vD, aS, aT, vE int32
	var d9, mo, mp, mq, bX, mr, ms, vF, mt, vG, mu, vH, vI, bn, mv, vJ int32
	var fZ, vK, cU, mw, mx, vL, vM, vN, my, f0, bo, vO, mz, vP, mA, vQ int32
	var vR, bp, mB, mC, mD, mE, mF, mG, mH, mI, vS, vT, mJ, mK, K, mL int32
	var vU, mM, vV, mN, vW, vX, ea, vY, f1, mO, vZ, v0, A, f2, mP, mQ int32
	var mR, v1, mS, v2, v3, v4, v5, v6, mT, v7, cV, v8, v9, wa, mU, L int32
	var wb, mV, wc, mW, wd, we, bq, wf, wg, cW, mX, wh, wi, wj, wk, f3 int32
	var wl, br, mY, mZ, cX, f4, wm, m0, m1, f5, m2, m3, f6, m4, m5, m6 int32
	var m7, wn, aU, wo, wp, wq, R, m8, m9, na, bY, wr, ws, bZ, nb, nc int32
	var wt, wu, aV, wv, nd, ne, f7, ww, wx, wy, wz, wA, wB, nf, ng, f8 int32
	var f9, ga, gb, nh, ni, nj, wC, b0, nk, nl, nm, nn, no, np, wD, wE int32
	var gc, cY, nq, nr, gd, ge, ns, nt, eb, ec, aW, wF, nu, wG, aX, nv int32
	var cZ, wH, nw, nx, ny, nz, nA, nB, nC, nD, nE, wI, b1, nF, wJ, nG int32
	var wK, wL, wM, gf, nH, wN, wO, ed, wP, nI, wQ, nJ, wR, nK, nL, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, N, O, S, T, U, V, nU, wS, wT int32
	var aY, ee, nV, wU, nW, wV, nX, wW, wX, aZ, nY, nZ, wY, n0, wZ, n1 int32
	var w0, w1, bs, w2, c0, n2, w3, n3, w4, w5, b2, n4, n5, n6, n7, gg int32
	var n8, n9, gh, oa, ob, w6, gi, oc, od, oe, gj, gk, ef, eg, of, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, og, gl, co, gm, gn, gp, gq, gr, w7, c1, w8, w9 int32
	var cp, xa, oh, oi, xb, xc, oj, ok, ol, om, gs, gt, on, oo, op, oq int32
	var cq, or, os, eh, ot, xd, a0, ou, xe, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, oF, xf, ei, gu, oG, oH, xg, oI, oJ, gv, gw, gx, ej int32
	var ek, el, oK, oL, oM, oN, gy, gz, em, en, eo, ep, eq, gA, gB, gC int32
	var gD, gE, gF, oO, oP, oQ, oR, oS, oT, gG, oU, oV, oW, oX, oY, oZ int32
	var o0, o1, gH, gI, E, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, cr, cs, ct, cu, cv, er, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, X, pb, gJ, pc, pd, es, pe, xh, pf, pg, xi int32
	var xj, xk, et, eu, ev, ew, ex, ph, pi, pj, pk, pl, pm, pn, po, aE int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, g3, g4, F int32
	var P, Q, B, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh int32
	var qi, qj, qk, ql, qm, qn, g5, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, qo, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, bK, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, qp, qq, cw, g6, g7, g8, cx, g9, ha, hb int32
	var hc, hd, he, hf, hg, cy, hh, hi, hj, hk, hl, hm, hn, cz, cA, ey int32
	var qr, qs, ez, qt, qu, qv, qw, qx, qy, qz, qA, eA, qB, qC, qD, qE int32
	var qF, qG, qH, dp, dq, dr, ds, dt, qI, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg int32
	var xl, xm, rh, ri int64
	var xn float64
	_, _, _, _, _, _ = sr, su, s7, vz, v5, xk
	dG = 0
	rj = m.G0
	b = rj - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dG
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ck
	}
	eQ = dG
	eR = 0
	eS = 2195
ak:
	id = 0
	cr = eQ
	cs = eR
	ct = eS
	cu = id
	cv = id
f:
	er = 0
	o2 = cr
	o3 = cs
	o4 = ct
	o5 = er
	o6 = cu
	o7 = cv
	o8 = er
	o9 = er
	pa = er
cl:
	X = 0
	gK = o2
	gL = o3
	gM = o4
	gN = X
	gO = o5
	gP = o6
	gQ = o7
	gR = X
	gS = X
	gT = o8
	gU = o9
	gV = pa
	gW = X
	gX = X
	gY = X
	gZ = X
	g0 = X
	g1 = X
	g2 = X
al:
	pp = 0
	pq = gK
	pr = gL
	ps = gM
	pt = gN
	pu = gO
	pv = gP
	pw = gQ
	px = gR
	py = gS
	pz = gT
	pA = gU
	pB = gV
	pC = gW
	pD = gX
	pE = gY
	pF = gZ
	pG = g0
	pH = g1
	pI = g2
cm:
	pJ = pp
	pK = pq
	pL = pr
	pM = ps
	pN = pt
	pO = pu
	pP = pv
	pQ = pw
	pR = px
	pS = py
	pT = pz
	pU = pA
	pV = pB
	pW = pC
	pX = pD
	pY = pE
	pZ = pF
	p0 = pG
	p1 = pH
	p2 = pI
	p3 = 0
cn:
	p4 = 0
	cw = pJ
	g6 = pK
	g7 = pL
	g8 = pM
	cx = pN
	g9 = pO
	ha = pP
	hb = pQ
	hc = pR
	hd = pS
	he = pT
	hf = pU
	hg = pV
	cy = p4
	hh = pW
	hi = pX
	hj = pY
	hk = pZ
	hl = p0
	hm = p1
	hn = p2
	cz = p3
	cA = p4
am:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ey == 0 {
		goto p
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qr {
		goto p
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qs
	if qs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
p:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ez == 0 {
		goto q
	}
	qt = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qt {
		goto q
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qu
	if qu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
q:
	if cx == 0 {
		goto r
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qv {
		goto r
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qw
	if qw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
r:
	if cw == 0 {
		goto s
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qx {
		goto s
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qy
	if qy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
s:
	if cz == 0 {
		goto t
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qz {
		goto t
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qA
	if qA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
t:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eA == 0 {
		goto u
	}
	qB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qB {
		goto u
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qC
	if qC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
u:
	if cA == 0 {
		goto v
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qD {
		goto v
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qE
	if qE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
v:
	if cy == 0 {
		goto w
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qF {
		goto w
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qG
	if qG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
w:
	qH = m.G1
	Fn5700(m, qH+85392, g8, qH+3818)
	a = m.M
	dp = g6
	dq = g7
	dr = g9
	ds = ha
	dt = hb
	qI = 0
	du = hc
	dv = hd
	dw = he
	dx = hf
	dy = hg
	dz = hh
	dA = hi
	dB = hj
	dC = hk
	dD = hl
	dE = hm
	dF = hn
co:
	if dq == 0 {
		goto x
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qJ {
		goto x
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qK
	if qK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
x:
	if dp == 0 {
		goto y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qL {
		goto y
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qM
	if qM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
y:
	if ds == 0 {
		goto z
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qN {
		goto z
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qO
	if qO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
z:
	if dt == 0 {
		goto A
	}
	qP = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < qP {
		goto A
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = qQ
	if qQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
A:
	if dw == 0 {
		goto B
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qR {
		goto B
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qS
	if qS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
B:
	if dx == 0 {
		goto C
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < qT {
		goto C
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = qU
	if qU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
C:
	if dy == 0 {
		goto D
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qV {
		goto D
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = qW
	if qW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
D:
	if dr == 0 {
		goto E
	}
	qX = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qX {
		goto E
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = qY
	if qY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
E:
	if dC == 0 {
		goto F
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qZ {
		goto F
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = q0
	if q0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
F:
	if du == 0 {
		goto G
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < q1 {
		goto G
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = q2
	if q2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
G:
	if dv == 0 {
		goto H
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < q3 {
		goto H
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = q4
	if q4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
H:
	if dD == 0 {
		goto I
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < q5 {
		goto I
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = q6
	if q6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
I:
	if dB == 0 {
		goto J
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < q7 {
		goto J
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q8
	if q8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
J:
	if dE == 0 {
		goto K
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < q9 {
		goto K
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ra
	if ra != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
K:
	if dF == 0 {
		goto L
	}
	rb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rb {
		goto L
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rc
	if rc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
L:
	if dA == 0 {
		goto M
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < rd {
		goto M
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = re
	if re != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
M:
	if dz == 0 {
		goto N
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < rf {
		goto N
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = rg
	if rg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
N:
	m.G0 = b + 176
	return qI
g:
	qp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qp {
		goto an
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qq
	if qq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	cw = c2
	g6 = c3
	g7 = c6
	g8 = c4
	cx = c5
	g9 = c7
	ha = c8
	hb = c9
	hc = da
	hd = db
	he = dc
	hf = dd
	hg = de
	cy = df
	hh = dg
	hi = dh
	hj = di
	hk = dj
	hl = dk
	hm = dl
	hn = dm
	cz = dn
	cA = do
	goto am
b:
	qo = 0
	c2 = Y
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	c9 = af
	bK = ag
	da = ah
	db = ai
	dc = aj
	dd = ak
	de = al
	df = qo
	dg = am
	dh = an
	di = ao
	dj = ap
	dk = aq
	dl = ar
	dm = as
	dn = at
	do = qo
	goto g
ao:
	g5 = 0
	Y = g5
	Z = p5
	aa = p6
	ab = g5
	ac = p7
	ad = p8
	ae = p9
	af = qa
	ag = qb
	ah = qc
	ai = qd
	aj = qe
	ak = qf
	al = qg
	am = qh
	an = qi
	ao = qj
	ap = qk
	aq = ql
	ar = qm
	as = qn
	at = g5
	goto b
a:
	B = 0
	p5 = B
	p6 = P
	p7 = Q
	p8 = B
	p9 = B
	qa = B
	qb = e
	qc = B
	qd = B
	qe = B
	qf = B
	qg = B
	qh = B
	qi = B
	qj = B
	qk = B
	ql = B
	qm = B
	qn = B
	goto ao
ap:
	P = 2196
	Q = 0
	goto a
aq:
	P = 2197
	Q = dI
	goto a
ar:
	P = 2198
	Q = 0
	goto a
O:
	F = 0
	p5 = f
	p6 = g3
	p7 = e
	p8 = F
	p9 = g4
	qa = F
	qb = x
	qc = F
	qd = F
	qe = F
	qf = F
	qg = F
	qh = F
	qi = F
	qj = F
	qk = F
	ql = F
	qm = F
	qn = F
	goto ao
as:
	aE = 0
	gK = f
	gL = e
	gM = ph
	gN = pi
	gO = pj
	gP = pk
	gQ = pl
	gR = aE
	gS = aE
	gT = pm
	gU = pn
	gV = po
	gW = aE
	gX = aE
	gY = aE
	gZ = aE
	g0 = aE
	g1 = aE
	g2 = aE
	goto al
k:
	ex = 0
	ph = et
	pi = eu
	pj = ex
	pk = ev
	pl = ew
	pm = ex
	pn = ex
	po = ex
	goto as
at:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pc = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < pc {
		goto au
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pd
	if pd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
au:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	pe = 2202
	xh = Fn5919(m)
	a = m.M
	if xh == es {
		goto cp
	}
	et = pe
	eu = bL
	ev = es
	ew = 0
	goto k
cq:
	ie = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ie {
		goto av
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ig
	if ig != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
av:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	sf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sg = m.G12
	if sf == sg {
		goto cr
	}
	im = b + 116
	in = ih
	cH = au
	io = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	f = Fn5687(m, cH, im, io)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dL == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
P:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eU
	ir = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ir {
		goto aw
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = is
	if is != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aw:
	if f != 0 {
		goto ct
	}
	it = 0
	cr = it
	cs = e
	ct = ib
	cu = eU
	cv = it
	goto f
ck:
	ho = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[261])))
	eB = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[262])))
	rl = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, rk, eB, rl)
	a = m.M
	if cB == 0 {
		goto cu
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hp + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	a1 = cB
cw:
	rp = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[263])))
	rq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if ht == 0 {
		goto cx
	}
	rr = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, a1, hs)
	a = m.M
	eD = rr
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eD
	cC = 2195
	if eD != 0 {
		goto cz
	}
	P = cC
	Q = 0
	goto a
cu:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto ax
	}
	rm = m.G22
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_GivenExceptionMatches(m, hq, rn)
	a = m.M
	if ro != 0 {
		goto cA
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hr
	P = 2195
	Q = hr
	goto a
ax:
	eC = Fn5703(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eC
	if eC != 0 {
		a1 = eC
		goto cw
	}
	P = 2195
	Q = 0
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cx:
	rs = m.Env.PyObject_GetAttr(m, a1, hs)
	a = m.M
	eD = rs
	goto cy
cz:
	hu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hu {
		goto ay
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hv
	if hv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ay:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	rt = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[264])))
	rv = m.Env.PyDict_SetItem(m, e, dH, ru)
	a = m.M
	if rv < eE {
		P = cC
		Q = eE
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hw {
		goto az
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = hx
	if hx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
az:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hy
	hz = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[261])))
	eF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[262])))
	rx = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rw, eF, rx)
	a = m.M
	if cD == hy {
		goto cB
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hA {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hA + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	a2 = cD
cD:
	rB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[265])))
	rC = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	if hE == 0 {
		goto cE
	}
	rD = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, a2, hD)
	a = m.M
	a3 = rD
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	if a3 == 0 {
		goto ap
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hF {
		goto aA
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hG
	if hG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aA:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dI
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[266])))
	rH = m.Env.PyDict_SetItem(m, e, a3, rG)
	a = m.M
	if rH < dI {
		P = cC
		Q = dI
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hH {
		goto aB
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hI
	if hI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aB:
	hJ = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[261])))
	eH = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[262])))
	rJ = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, rI, eH, rJ)
	a = m.M
	if cE == 0 {
		goto cG
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hK {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hK + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	a4 = cE
cI:
	rN = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[267])))
	rO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(rO)+72))
	if hO == 0 {
		goto cJ
	}
	rP = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, a4, hN)
	a = m.M
	eJ = rP
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	if eJ == 0 {
		goto aq
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		goto aC
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hQ
	if hQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	rR = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[268])))
	rT = m.Env.PyDict_SetItem(m, e, dJ, rS)
	a = m.M
	if rT < eK {
		P = cC
		Q = eK
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hR {
		goto aD
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hS
	if hS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aD:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hT
	hU = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[261])))
	eL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[262])))
	rV = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, rU, eL, rV)
	a = m.M
	if cF == hT {
		goto cL
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hV {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hV + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	a5 = cF
cN:
	rZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[269])))
	r0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(r0)+72))
	if hZ == 0 {
		goto cO
	}
	r1 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, a5, hY)
	a = m.M
	a6 = r1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	if a6 == 0 {
		goto ar
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h0 {
		goto aE
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h1
	if h1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[270])))
	r5 = m.Env.PyDict_SetItem(m, e, a6, r4)
	a = m.M
	if r5 < eN {
		P = cC
		Q = eN
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto aF
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aF:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h4
	h5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[261])))
	eO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[271])))
	r7 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, r6, eO, r7)
	a = m.M
	if cG == h4 {
		goto cQ
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h6 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	a7 = cG
cS:
	sb = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[272])))
	sc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if ia == 0 {
		goto cT
	}
	sd = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, a7, h9)
	a = m.M
	au = sd
cU:
	ib = 2201
	if au != 0 {
		goto cq
	}
	ic = ib
cV:
	eQ = 0
	eR = e
	eS = ic
	goto ak
cB:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto aG
	}
	ry = m.G22
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	rA = m.Env.PyErr_GivenExceptionMatches(m, hB, rz)
	a = m.M
	if rA != 0 {
		goto cW
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hC
	P = 2196
	Q = hC
	goto a
aG:
	eG = Fn5703(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	if eG == 0 {
		goto ap
	}
	a2 = eG
	goto cD
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
cE:
	rE = m.Env.PyObject_GetAttr(m, a2, hD)
	a = m.M
	a3 = rE
	goto cF
cG:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto aH
	}
	rK = m.G22
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, hL, rL)
	a = m.M
	if rM != 0 {
		goto cX
	}
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hM
	P = 2197
	Q = hM
	goto a
aH:
	eI = Fn5703(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	if eI == 0 {
		goto aq
	}
	a4 = eI
	goto cI
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cJ:
	rQ = m.Env.PyObject_GetAttr(m, a4, hN)
	a = m.M
	eJ = rQ
	goto cK
cL:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto aI
	}
	rW = m.G22
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, hW, rX)
	a = m.M
	if rY != 0 {
		goto cY
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hX
	P = 2198
	Q = hX
	goto a
aI:
	eM = Fn5703(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	if eM == 0 {
		goto ar
	}
	a5 = eM
	goto cN
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cO:
	r2 = m.Env.PyObject_GetAttr(m, a5, hY)
	a = m.M
	a6 = r2
	goto cP
cQ:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto aJ
	}
	r8 = m.G22
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_GivenExceptionMatches(m, h7, r9)
	a = m.M
	if sa != 0 {
		goto cZ
	}
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h8
	eQ = h8
	eR = e
	eS = 2201
	goto ak
aJ:
	eP = Fn5703(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eP
	if eP != 0 {
		a7 = eP
		goto cS
	}
	ic = 2201
	goto cV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cT:
	se = m.Env.PyObject_GetAttr(m, a7, h9)
	a = m.M
	au = se
	goto cU
cr:
	dK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dK
	eT = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ii {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ii + 1
c0:
	ij = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ij {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ij + 1
c1:
	ik = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ik {
		goto aK
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = il
	if il != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	im = b + 112
	in = dK
	cH = eT
	io = 2
	goto cs
ct:
	sh = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[273])))
	si = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if iv == 0 {
		goto c2
	}
	sj = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	x = sj
c3:
	if x != 0 {
		goto c4
	}
	cr = f
	cs = e
	ct = 2202
	cu = eU
	cv = 0
	goto f
c2:
	sk = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	x = sk
	goto c3
c4:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sl = m.G13
	if iw == sl {
		goto c5
	}
	sm = m.G14
	if iw != sm {
		goto c6
	}
	ix = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ix != 2 {
		cI = ix
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iz {
		iA = iy
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = iz + 1
	sn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iA = sn
c7:
	eV = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(eV)))
	if iB <= 1073741823 {
		iI = iB
		iJ = dM
		eY = eV
		goto aM
	}
	cJ = dM
	cK = eV
aN:
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iK {
		i = cJ
		j = cK
		goto Q
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iL
	if iL != 0 {
		i = cJ
		j = cK
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = cJ
	j = cK
Q:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iT
	iU = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[261])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[271])))
	sB = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, sA, e2, sB)
	a = m.M
	if cL == iT {
		goto c8
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iV {
		av = cL
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iV + 1
	av = cL
aO:
	sF = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[274])))
	sG = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if iZ == 0 {
		goto c9
	}
	sH = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, av, iY)
	a = m.M
	e3 = sH
da:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e3
	e4 = 2203
	if e3 == 0 {
		et = e4
		eu = av
		ev = i
		ew = j
		goto k
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto aP
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sJ = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	sK = m.G12
	if sJ == sK {
		goto db
	}
	aF = 0
	dO = b + 112 | 4
	dP = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	sL = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[275])))
	if a8 == 0 {
		cr = f
		cs = e
		ct = e4
		cu = i
		cv = j
		goto f
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = i6 + 1
dc:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	s = m.Env.PyObject_Vectorcall(m, sM, dO, dP, a8)
	a = m.M
	if aF == 0 {
		goto S
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i7 {
		goto S
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i8
	if i8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i9 {
		goto aQ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ja
	if ja != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < jb {
		goto aR
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = jc
	if jc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aR:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	if s == dQ {
		cr = f
		cs = e
		ct = e4
		cu = i
		cv = j
		goto f
	}
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto dd
	}
	jg = 2205
	jh = 0
de:
	o2 = f
	o3 = e
	o4 = jg
	o5 = dQ
	o6 = i
	o7 = j
	o8 = s
	o9 = jh
	pa = 0
	goto cl
df:
	iN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iN {
		goto aS
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iO
	if iO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sv = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(sv)+112))
	bL = m.T0[eZ].(func(*base.Module, int32) int32)(m, iP)
	a = m.M
	if bL != 0 {
		goto dg
	}
	pb = 0
	goto at
aT:
	g3 = 2202
	g4 = 0
	goto O
c6:
	iM = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iM
	if iM != 0 {
		goto df
	}
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(eY))) = iI + 1
	cJ = iJ
	cK = eY
	goto aN
dh:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < iG {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = iG + 1
di:
	eX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741824 <= iH {
		cJ = dN
		cK = eX
		goto aN
	}
	iI = iH
	iJ = dN
	eY = eX
	goto aM
aL:
	if cI < 3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	so = m.G1
	sp = m.G9
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, so+124945, b+48)
	a = m.M
	goto aT
c5:
	iC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iC == 2 {
		goto dh
	}
	cI = iC
	goto aL
dj:
	eW = 0
	iD = 2202
	if cI < eW {
		g3 = iD
		g4 = eW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	iE = m.G1
	if cI == 1 {
		goto dk
	}
	iF = 27635
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE + iF
	ss = m.G9
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, iE+53039, b+64)
	a = m.M
	g3 = iD
	g4 = eW
	goto O
dk:
	iF = 125320
	goto dl
dg:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	if e0 == 0 {
		pb = 1
		goto at
	}
	iQ = 0
	sx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sy = m.T0[eZ].(func(*base.Module, int32) int32)(m, sx)
	a = m.M
	sz = Fn5922(m, sy, 2)
	a = m.M
	if !(iQ <= sz) {
		et = 2202
		eu = bL
		ev = iQ
		ew = 0
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iR = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iR {
		goto aU
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = iS
	if iS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	i = bL
	j = e0
	goto Q
aV:
	cr = f
	cs = e
	ct = 2203
	cu = i
	cv = j
	goto f
c8:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto dm
	}
	sC = m.G22
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, iW, sD)
	a = m.M
	if sE == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	iX = Fn5703(m, e2)
	a = m.M
	if iX == 0 {
		goto aV
	}
	av = iX
	goto aO
c9:
	sI = m.Env.PyObject_GetAttr(m, av, iY)
	a = m.M
	e3 = sI
	goto da
db:
	bM = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i2 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = i2 + 1
dn:
	i3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < i3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = i3 + 1
do:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e8 = 2
	e9 = b + 112
	i4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < i4 {
		aF = bM
		dO = e9
		dP = e8
		goto R
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = i5
	if i5 != 0 {
		aF = bM
		dO = e9
		dP = e8
		goto R
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	aF = bM
	dO = e9
	dP = e8
	goto R
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		jj = W
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ji + 1
	sR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jj = sR
dq:
	sS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jj
	sT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	if aG == 0 {
		jp = W
		goto dr
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jk {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jk + 1
ds:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[277])))
	p = m.Env.PyObject_VectorcallMethod(m, sV, b+112, int32(-2147483647), aG)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jl {
		goto aW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jm
	if jm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jn {
		goto aX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jo
	if jo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	if p != 0 {
		goto dt
	}
	jp = 0
dr:
	ph = jf
	pi = jp
	pj = dQ
	pk = i
	pl = j
	pm = s
	pn = o
	po = 0
	goto as
dd:
	sN = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[278])))
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if je == 0 {
		goto du
	}
	sP = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	W = sP
dv:
	jf = 2206
	if W != 0 {
		goto dp
	}
	jg = jf
	jh = o
	goto de
du:
	sQ = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	W = sQ
	goto dv
dt:
	sX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[279])))
	jq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < jq {
		fc = fb
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = jq + 1
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[279])))
	fc = sZ
dw:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jr
	s0 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[280])))
	s1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if jt == jr {
		goto dx
	}
	s2 = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, f, js)
	a = m.M
	aH = s2
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	fd = 0
	ju = 2208
	if aH == fd {
		gH = ju
		gI = fd
		goto aY
	}
	s4 = m.G5
	if aH != s4 {
		goto dz
	}
	jv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jv + 20102
	s5 = m.G4
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, jv+125025, b)
	a = m.M
	gH = 2208
	gI = fd
aY:
	E = 0
	bt = E
	bu = gH
	bv = E
	bw = E
	bx = fc
	by = E
	bz = E
	bA = gI
	bB = E
	bC = E
	bD = E
	bE = E
	bF = E
	bG = E
	bH = E
	bI = E
	bJ = E
h:
	if bx == 0 {
		cw = bt
		g6 = f
		g7 = e
		g8 = bu
		cx = bv
		g9 = bw
		ha = i
		hb = j
		hc = by
		hd = bz
		he = s
		hf = o
		hg = p
		cy = bA
		hh = bB
		hi = bC
		hj = bD
		hk = bE
		hl = bF
		hm = bG
		hn = bH
		cz = bI
		cA = bJ
		goto am
	}
	c2 = bt
	c3 = f
	c4 = bu
	c5 = bv
	c6 = e
	c7 = bw
	c8 = i
	c9 = j
	bK = bx
	da = by
	db = bz
	dc = s
	dd = o
	de = p
	df = bA
	dg = bB
	dh = bC
	di = bD
	dj = bE
	dk = bF
	dl = bG
	dm = bH
	dn = bI
	do = bJ
	goto g
dx:
	s3 = m.Env.PyObject_GetAttr(m, f, js)
	a = m.M
	aH = s3
	goto dy
dz:
	fe = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[281])))
	jw = Fn5917(m, aH, fe, s9, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jw
	if jw == fe {
		gH = ju
		gI = fe
		goto aY
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jx {
		goto aZ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jy
	if jy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	bN = b + 116
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	Fn5650(m, G)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	aw = G
	ax = fc
	a9 = G
	ba = G
	bb = G
	bc = G
	bd = G
	be = G
	ay = G
	az = G
	aA = G
	H = aw
	c = ax
	k = a9
	l = ba
	u = bb
	y = bc
	w = bd
	z = be
	D = ay
	I = az
	J = aA
l:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jz = Fn5918(m, t, ta, b+164, b+168, b+172, tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jz
	switch jz + 1 {
	case 0:
		goto dA
	case 1:
		goto dB
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if I == 0 {
		goto T
	}
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto T
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jC
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if H == jC {
		goto U
	}
	jD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jD {
		goto U
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jE
	if jE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jF + 1
dC:
	if J == 0 {
		goto V
	}
	jG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jG {
		goto V
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jH
	if jH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tc = m.G26
	td = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[282])))
	if jI != tc {
		goto dD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ff&1 == 0 {
		goto dE
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jJ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	v = bO
dG:
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto a0
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	tz = m.G5
	if l2 != tz {
		goto dH
	}
	r = D
dI:
	tK = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[283])))
	tL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(tL)+72))
	if kx == 0 {
		goto dJ
	}
	tM = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, d, kw)
	a = m.M
	bh = tM
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	fu = 2214
	fv = 0
	if bh == fv {
		gG = fu
		goto W
	}
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[262])))
	aK = Fn5681(m, tP)
	a = m.M
	if aK == 0 {
		gG = fu
		goto W
	}
	tQ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[284])))
	tR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if kz == 0 {
		goto dL
	}
	tS = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, aK, ky)
	a = m.M
	bT = tS
dM:
	if bT != 0 {
		goto dN
	}
	oX = aK
	oY = fu
	oZ = w
	o0 = z
dO:
	o1 = 0
	c2 = oX
	c3 = f
	c4 = oY
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = o1
	dg = k
	dh = l
	di = oZ
	dj = q
	dk = o0
	dl = y
	dm = u
	dn = o1
	do = fv
	goto g
a1:
	oX = 0
	oY = oU
	oZ = oV
	o0 = oW
	goto dO
W:
	oU = gG
	oV = w
	oW = z
	goto a1
a2:
	Y = 0
	Z = f
	aa = fw
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = dW
	goto b
a3:
	Y = oP
	Z = f
	aa = oQ
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = oR
	ap = q
	aq = oS
	ar = y
	as = u
	at = oT
	goto b
a4:
	oP = oO
	oQ = fw
	oR = w
	oS = z
	oT = dW
	goto a3
X:
	Y = gA
	Z = f
	aa = gB
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = gC
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = gD
	ap = q
	aq = gE
	ar = gF
	as = u
	at = 0
	goto b
m:
	gA = em
	gB = en
	gC = eo
	gD = ep
	gE = eq
	gF = y
	goto X
Y:
	oU = gy
	oV = gz
	oW = g
	goto a1
a5:
	oN = 0
	c2 = oN
	c3 = f
	c4 = oK
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = oN
	dg = k
	dh = l
	di = oL
	dj = q
	dk = g
	dl = y
	dm = u
	dn = oM
	do = fv
	goto g
n:
	em = ej
	en = ek
	eo = r
	ep = el
	eq = g
	goto m
Z:
	Y = gv
	Z = f
	aa = gw
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = gx
	ap = q
	aq = g
	ar = h
	as = n
	at = 0
	goto b
a6:
	Y = 0
	Z = f
	aa = oI
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = oJ
	ap = q
	aq = g
	ar = h
	as = n
	at = fV
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eh
	ot = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = xd
	a0 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	if a0 == 0 {
		oD = cq
		oE = eh
		goto dP
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ou {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ou + 1
dQ:
	xe = m.Env.PyObject_Vectorcall(m, cq, or, os, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xe
	Fn5650(m, eh)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ov {
		goto a8
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ow
	if ow != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ox {
		goto a9
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = oy
	if oy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	oz = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < oz {
		goto ba
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = oA
	if oA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ba:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if oB != 0 {
		goto dR
	}
	oC = 0
	oD = oC
	oE = oC
dP:
	oF = 0
	xf = m.G5
	c2 = oD
	c3 = f
	c4 = fW
	c5 = t
	c6 = e
	c7 = c
	c8 = i
	c9 = j
	bK = v
	da = d
	db = r
	dc = s
	dd = o
	de = p
	df = oF
	dg = k
	dh = l
	di = xf
	dj = q
	dk = g
	dl = h
	dm = n
	dn = oE
	do = oF
	goto g
dS:
	gs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	on = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < on {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = on + 1
dT:
	oo = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < oo {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = oo + 1
dU:
	op = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < op {
		goto bb
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oq
	if oq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	cq = gs
	or = b + 112
	os = 2
	eh = gt
	goto a7
bc:
	Y = aC
	Z = f
	aa = ok
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = ol
	ap = q
	aq = g
	ar = h
	as = n
	at = om
	goto b
bd:
	ok = 2228
	ol = oj
	om = fV
	goto bc
be:
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[287])))
	cp = m.Env.PyUnicode_Concat(m, w9, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	xa = m.G5
	if cp == 0 {
		oj = xa
		goto bd
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < oh {
		goto bf
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oi
	if oi != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bf:
	xb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	xc = m.G12
	if xb == xc {
		goto dS
	}
	cq = aC
	or = bN
	os = -2147483647
	eh = 0
	goto a7
aa:
	Fn5650(m, gq)
	a = m.M
	Fn5650(m, gp)
	a = m.M
	w7 = m.G5
	bt = gm
	bu = gn
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = mf
	bB = k
	bC = l
	bD = w7
	bE = q
	bF = g
	bG = h
	bH = n
	bI = gr
	bJ = 0
	goto h
c:
	gm = aR
	gn = cT
	gp = bX
	gq = d9
	gr = co
	goto aa
bg:
	gl = 0
	bt = gl
	bu = mO
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = f1
	bB = k
	bC = K
	bD = og
	bE = q
	bF = g
	bG = h
	bH = n
	bI = gl
	bJ = gl
	goto h
d:
	bt = cd
	bu = ce
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = cf
	bB = cm
	bC = cn
	bD = cg
	bE = q
	bF = ch
	bG = ci
	bH = cj
	bI = ck
	bJ = cl
	goto h
e:
	cd = 0
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
	ck = b9
	cl = ca
	cm = cb
	cn = cc
	goto d
o:
	of = 0
	b3 = mU
	b4 = ef
	b5 = eg
	b6 = g
	b7 = h
	b8 = n
	b9 = of
	ca = of
	cb = A
	cc = K
	goto e
ab:
	b3 = 2237
	b4 = gj
	b5 = gk
	b6 = g
	b7 = h
	b8 = n
	b9 = L
	ca = 0
	cb = A
	cc = K
	goto e
bh:
	cd = cX
	ce = 2239
	cf = 0
	cg = oe
	ch = g
	ci = h
	cj = n
	ck = L
	cl = R
	cm = A
	cn = K
	goto d
dV:
	b3 = nV
	b4 = 0
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = l0
	ca = ee
	cb = U
	cc = V
	goto e
bi:
	gK = f
	gL = e
	gM = kf
	gN = kg
	gO = J
	gP = i
	gQ = j
	gR = H
	gS = D
	gT = s
	gU = o
	gV = p
	gW = k
	gX = l
	gY = w
	gZ = I
	g0 = z
	g1 = y
	g2 = u
	goto al
dA:
	dT = 0
	bt = dT
	bu = 2208
	bv = t
	bw = J
	bx = c
	by = H
	bz = D
	bA = dT
	bB = k
	bC = l
	bD = w
	bE = I
	bF = z
	bG = y
	bH = u
	bI = dT
	bJ = dT
	goto h
dB:
	jP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto bk
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jS
	if jS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	fg = 2253
	fh = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[288])))
	aI = Fn5681(m, to)
	a = m.M
	if aI == fh {
		kf = fg
		kg = fh
		goto bi
	}
	tp = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[289])))
	tq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if jU == 0 {
		goto dW
	}
	tr = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, aI, jT)
	a = m.M
	fi = tr
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	if fi != 0 {
		goto dY
	}
	pp = aI
	pq = f
	pr = e
	ps = fg
	pt = fh
	pu = J
	pv = i
	pw = j
	px = H
	py = D
	pz = s
	pA = o
	pB = p
	pC = k
	pD = l
	pE = w
	pF = I
	pG = z
	pH = y
	pI = u
	goto cm
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	if bf != 0 {
		v = bf
		goto dG
	}
	jO = 0
	Y = jO
	Z = f
	aa = 2208
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = c
	ah = d
	ai = D
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = jO
	goto b
dZ:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jK != 0 {
		goto d0
	}
	jN = jM
d1:
	tm = m.Env.PyLong_FromLong(m, jN+1)
	a = m.M
	bf = tm
	goto i
dD:
	tj = m.G10
	if jI != tj {
		goto d2
	}
	xn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	tk = m.Env.PyFloat_FromDouble(m, base.F64_add(xn, float64(1)))
	a = m.M
	bf = tk
	goto i
dE:
	jK = ff & 2
	jL = int32(uint32(ff) >> 3)
	if jL == 1 {
		goto dZ
	}
	if jL != 2 {
		goto d3
	}
	xl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	xm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	rh = xl<<30 | xm
	if jK != 0 {
		goto d4
	}
	ri = rh
d5:
	te = m.Env.PyLong_FromLongLong(m, ri+1)
	a = m.M
	bf = te
	goto i
d3:
	tf = m.G26
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+48))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.T0[th].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	bf = ti
	goto i
d4:
	ri = 0 - rh
	goto d5
d2:
	tl = m.Env.PyNumber_Add(m, c, bO)
	a = m.M
	bf = tl
	goto i
d0:
	jN = 0 - jM
	goto d1
dW:
	ts = m.Env.PyObject_GetAttr(m, aI, jT)
	a = m.M
	fi = ts
	goto dX
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jX + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	jY = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tt
	fj = 0
	tu = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[291])))
	bP = m.Env.PyObject_VectorcallMethod(m, tu, b+112, int32(-2147483646), fj)
	a = m.M
	Fn5650(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fj
	if bP == 0 {
		kf = 2255
		kg = fj
		goto bi
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tv = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	tw = m.G12
	if tv == tw {
		goto d7
	}
	bQ = 0
	dR = -2147483647
	dS = bN
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	tx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	if aJ == 0 {
		kd = bP
		ke = bQ
		goto d8
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j3 + 1
d9:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+168))
	j4 = m.Env.PyObject_Vectorcall(m, ty, dS, dR, aJ)
	a = m.M
	Fn5650(m, bQ)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < j5 {
		goto bm
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = j6
	if j6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bm:
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto bn
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bn:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j9
	fp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ka = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ka {
		goto bo
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = kb
	if kb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bo:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if j4 != 0 {
		goto ea
	}
	kd = j9
	ke = kc
d8:
	pJ = kd
	pK = f
	pL = e
	pM = fg
	pN = ke
	pO = J
	pP = i
	pQ = j
	pR = H
	pS = D
	pT = s
	pU = o
	pV = p
	pW = k
	pX = l
	pY = w
	pZ = I
	p0 = z
	p1 = y
	p2 = u
	p3 = 0
	goto cn
d7:
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jZ {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = jZ + 1
eb:
	j0 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < j0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = j0 + 1
ec:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fl
	fn = 2
	fo = b + 112
	j1 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < j1 {
		bQ = cM
		dR = fn
		dS = fo
		goto ac
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = j2
	if j2 != 0 {
		bQ = cM
		dR = fn
		dS = fo
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	bQ = cM
	dR = fn
	dS = fo
	goto ac
ea:
	dp = f
	dq = e
	dr = J
	ds = i
	dt = j
	qI = j4
	du = H
	dv = D
	dw = s
	dx = o
	dy = p
	dz = k
	dA = l
	dB = w
	dC = I
	dD = z
	dE = y
	dF = u
	goto co
bp:
	Fn5650(m, z)
	a = m.M
	t7 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[293])))
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(t8)+72))
	if k4 == 0 {
		goto ed
	}
	t9 = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, d, k3)
	a = m.M
	bi = t9
ee:
	k5 = 2219
	if bi == 0 {
		gy = k5
		gz = w
		goto Y
	}
	fE = Fn6101(m, e, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	if fE == 0 {
		oK = k5
		oL = w
		oM = bi
		goto a5
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k6 {
		fF = fE
		goto ef
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k7
	if k7 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
eg:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fF = ub
ef:
	Fn5650(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uc = m.G5
	if fF == uc {
		goto eh
	}
	N = fF
	O = g
	S = y
	T = u
	U = k
	V = l
j:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nU {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nU + 1
ei:
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[294])))
	aY = Fn5681(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	ee = 0
	nV = 2249
	if aY == ee {
		goto bq
	}
	wU = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[295])))
	wV = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(wV)+72))
	if nX == 0 {
		goto ej
	}
	wW = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, aY, nW)
	a = m.M
	aZ = wW
ek:
	if aZ == 0 {
		goto bq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nY {
		goto br
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nZ
	if nZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
br:
	wY = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[296])))
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(wZ)+72))
	if n1 == 0 {
		goto el
	}
	w0 = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, d, n0)
	a = m.M
	bs = w0
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	if bs != 0 {
		goto en
	}
	b3 = nV
	b4 = aZ
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = l0
	ca = ee
	cb = U
	cc = V
	goto e
eo:
	k2 = Fn5684(m, s, q)
	a = m.M
	if k2 != 0 {
		g = k2
		goto bp
	}
	gG = 2217
	goto W
bs:
	em = kZ
	en = k0
	eo = k1
	ep = w
	eq = z
	goto m
bt:
	kZ = kW
	k0 = kX
	k1 = kY
	goto bs
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kj {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kj + 1
ep:
	tA = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[283])))
	tB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(tB)+72))
	if kl == 0 {
		goto eq
	}
	tC = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, d, kk)
	a = m.M
	bR = tC
er:
	km = 2210
	if bR != 0 {
		goto es
	}
	Y = l2
	Z = f
	aa = km
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = D
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = w
	ap = q
	aq = z
	ar = y
	as = u
	at = 0
	goto b
eq:
	tD = m.Env.PyObject_GetAttr(m, d, kk)
	a = m.M
	bR = tD
	goto er
es:
	tE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tF = m.G12
	if tE != tF {
		bg = l2
		dU = -2147483645
		dV = b + 112 | 4
		goto ad
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fq
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kn + 1
et:
	ko = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ko {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ko + 1
eu:
	fr = 4
	fs = b + 112
	kp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kp {
		bg = cN
		dU = fr
		dV = fs
		goto ad
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kq
	if kq != 0 {
		bg = cN
		dU = fr
		dV = fs
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	bg = cN
	dU = fr
	dV = fs
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bS = Fn5687(m, bg, dV, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	tH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kr {
		goto bu
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ks
	if ks != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bu:
	kt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kt {
		goto bv
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ku
	if ku != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bv:
	if bS == 0 {
		kZ = 0
		k0 = km
		k1 = D
		goto bs
	}
	Fn5650(m, D)
	a = m.M
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[297])))
	kv = Fn5915(m, bS, tJ)
	a = m.M
	if !(ft <= kv) {
		kW = ft
		kX = 2211
		kY = bS
		goto bt
	}
	if kv != 0 {
		aw = d
		ax = v
		ay = bS
		az = q
		aA = c
		H = aw
		c = ax
		D = ay
		I = az
		J = aA
		goto l
	}
	r = bS
	goto dI
dJ:
	tN = m.Env.PyObject_GetAttr(m, d, kw)
	a = m.M
	bh = tN
	goto dK
dL:
	tT = m.Env.PyObject_GetAttr(m, aK, ky)
	a = m.M
	bT = tT
	goto dM
dN:
	kA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kA {
		goto bw
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kB
	if kB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bw:
	kC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kC {
		goto bx
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kD
	if kD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto by
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
by:
	if bh != bT {
		goto eo
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	fw = 2215
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[298])))
	aL = Fn5681(m, tV)
	a = m.M
	if aL == dW {
		goto a2
	}
	tW = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[299])))
	tX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(tX)+72))
	if kH == 0 {
		goto ev
	}
	tY = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, aL, kG)
	a = m.M
	fx = tY
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fx
	if fx == 0 {
		oO = aL
		goto a4
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kI {
		goto bz
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kJ
	if kJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bz:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[300])))
	bU = Fn5681(m, t1)
	a = m.M
	if bU == 0 {
		goto a2
	}
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[300])))
	bV = Fn5681(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	if bV == 0 {
		oO = bU
		goto a4
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	t4 = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	t5 = m.G12
	if t4 == t5 {
		goto ex
	}
	cO = 0
	dX = -2147483646
	dY = bN
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kO = Fn5687(m, t6, dY, dX)
	a = m.M
	Fn5650(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kP {
		goto bA
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kQ
	if kQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bA:
	kR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kR {
		goto bB
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kS
	if kS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kT = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kT {
		goto bC
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = kU
	if kU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bC:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kV
	if kO != 0 {
		g = kO
		goto bp
	}
	kW = kV
	kX = fw
	kY = r
	goto bt
ev:
	tZ = m.Env.PyObject_GetAttr(m, aL, kG)
	a = m.M
	fx = tZ
	goto ew
ex:
	bW = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kK {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = kK + 1
ey:
	kL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kL {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kL + 1
ez:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	fB = 3
	fC = b + 112
	kM = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < kM {
		cO = bW
		dX = fB
		dY = fC
		goto ae
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = kN
	if kN != 0 {
		cO = bW
		dX = fB
		dY = fC
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	cO = bW
	dX = fB
	dY = fC
	goto ae
ed:
	ua = m.Env.PyObject_GetAttr(m, d, k3)
	a = m.M
	bi = ua
	goto ee
eh:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[301])))
	if ue == 0 {
		goto bD
	}
	uf = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[293])))
	ug = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if k9 == 0 {
		goto eA
	}
	uh = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	fG = uh
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	bj = 2221
	uj = m.G5
	if fG == 0 {
		gy = bj
		gz = uj
		goto Y
	}
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[262])))
	um = m.G5
	aM = Fn5681(m, ul)
	a = m.M
	if aM == 0 {
		gy = bj
		gz = um
		goto Y
	}
	un = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[302])))
	uo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if lb == 0 {
		goto eC
	}
	up = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aM, la)
	a = m.M
	bk = up
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	ur = m.G5
	if bk == 0 {
		oK = bj
		oL = ur
		oM = aM
		goto a5
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lc {
		goto bE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ld
	if ld != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bE:
	dZ = 0
	us = *(*int32)(unsafe.Add(a, uint32(b)+168))
	le = Fn6098(m, us, bk)
	a = m.M
	ut = m.G5
	if le < dZ {
		ej = dZ
		ek = bj
		el = ut
		goto n
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lf = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < lf {
		goto bF
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = lg
	if lg != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lh {
		goto bG
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = li
	if li != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bG:
	if le != 0 {
		goto bD
	}
	uu = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[293])))
	uv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if lk == 0 {
		goto eE
	}
	uw = m.T0[lk].(func(*base.Module, int32, int32) int32)(m, d, lj)
	a = m.M
	bl = uw
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	uy = m.G5
	if bl == 0 {
		ej = dZ
		ek = bj
		el = uy
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	ll = m.Env.PyTuple_FromArray(m, b+112, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ll
	uz = m.G5
	if ll == 0 {
		ej = dZ
		ek = bj
		el = uz
		goto n
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lm {
		goto bH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ln
	if ln != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bH:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	uA = m.G57
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5735(m, uB, uC, d0, d0)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lo = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lo {
		goto bI
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = lp
	if lp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uD = m.G5
	em = d0
	en = bj
	eo = r
	ep = uD
	eq = g
	goto m
bD:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[271])))
	fJ = 2223
	uG = m.G5
	aN = Fn5681(m, uF)
	a = m.M
	if aN == d1 {
		ej = d1
		ek = fJ
		el = uG
		goto n
	}
	uH = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[303])))
	uI = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if lr == 0 {
		goto eG
	}
	uJ = m.T0[lr].(func(*base.Module, int32, int32) int32)(m, aN, lq)
	a = m.M
	aB = uJ
eH:
	uL = m.G5
	if aB != 0 {
		goto eI
	}
	oP = d1
	oQ = fJ
	oR = uL
	oS = g
	oT = aN
	goto a3
eA:
	ui = m.Env.PyObject_GetAttr(m, d, k8)
	a = m.M
	fG = ui
	goto eB
eC:
	uq = m.Env.PyObject_GetAttr(m, aM, la)
	a = m.M
	bk = uq
	goto eD
eE:
	ux = m.Env.PyObject_GetAttr(m, d, lj)
	a = m.M
	bl = ux
	goto eF
eG:
	uK = m.Env.PyObject_GetAttr(m, aN, lq)
	a = m.M
	aB = uK
	goto eH
eI:
	ls = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ls {
		goto bJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lt
	if lt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bJ:
	uM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	uN = m.G12
	if uM == uN {
		goto eJ
	}
	ly = 0
	cP = aB
	lz = -2147483647
	lA = bN
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ly
	uO = Fn5687(m, cP, lA, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uO
	uP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5650(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lB {
		goto bK
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lC
	if lC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bK:
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	uQ = m.G5
	if h != 0 {
		goto eL
	}
	em = 0
	en = fJ
	eo = r
	ep = uQ
	eq = g
	goto m
eJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d2
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < lu {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = lu + 1
eM:
	lv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lv {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = lv + 1
eN:
	lw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lw {
		goto bL
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lx
	if lx != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bL:
	ly = d2
	cP = fK
	lz = 2
	lA = b + 112
	goto eK
eL:
	Fn5650(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uR = m.G5
	if h == uR {
		goto eO
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lD
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[304])))
	fL = 2225
	uU = m.G5
	aO = Fn5681(m, uT)
	a = m.M
	if aO != 0 {
		goto eP
	}
	gA = lD
	gB = fL
	gC = r
	gD = uU
	gE = g
	gF = h
	goto X
bM:
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
	N = nO
	O = nP
	S = nQ
	T = nR
	U = nS
	V = nT
	goto j
bN:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if lS != 0 {
		goto eQ
	}
	if 1073741823 < d5 {
		goto bO
	}
	lT = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lT
	if lT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bO:
	lU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lU + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
af:
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, u)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fQ
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[305])))
	fR = 2226
	u8 = m.G5
	aP = Fn5681(m, u7)
	a = m.M
	if aP == fQ {
		gv = fQ
		gw = fR
		gx = u8
		goto Z
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	va = m.G12
	if u9 == va {
		goto eS
	}
	fU = 0
	cR = aP
	l4 = -2147483647
	l5 = bN
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fU
	vb = Fn5687(m, cR, l5, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vb
	Fn5650(m, fU)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < l6 {
		goto bP
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = l7
	if l7 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fV = 0
	vc = m.G5
	if bm == fV {
		oI = fR
		oJ = vc
		goto a6
	}
	vd = m.G18
	if bm == vd {
		goto bQ
	}
	ve = m.G17
	if bm == ve {
		goto bQ
	}
	vf = m.G5
	if bm != vf {
		goto eU
	}
bQ:
	vg = m.G18
	ma = base.B2i32(bm != vg)
	d6 = bm
eV:
	mb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mb {
		goto bR
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mc
	if mc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bR:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	if ma == md {
		goto eW
	}
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[306])))
	fW = 2227
	vl = m.G5
	aC = Fn5681(m, vk)
	a = m.M
	if aC == 0 {
		oI = fW
		oJ = vl
		goto a6
	}
	vm = m.G1
	cS = m.Env.PyObject_Repr(m, h)
	a = m.M
	if cS != 0 {
		goto eX
	}
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
	vn = m.G5
	ok = 2228
	ol = vn
	om = me
	goto bc
eO:
	u3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[307])))
	lO = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < lO {
		d3 = fP
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = lO + 1
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[307])))
	d3 = u5
eY:
	lP = m.G5
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	if lQ <= 1073741823 {
		goto eZ
	}
	N = d3
	O = g
	S = lP
	T = u
	U = k
	V = l
	goto j
eP:
	uV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	uW = m.G12
	if uV == uW {
		goto e0
	}
	lI = -2147483647
	cQ = aO
	fO = 0
	lJ = bN
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fO
	C = Fn5687(m, cQ, lJ, lI)
	a = m.M
	Fn5650(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lK {
		goto bS
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lL
	if lL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bS:
	uX = m.G5
	if C != 0 {
		goto e2
	}
	gA = 0
	gB = fL
	gC = r
	gD = uX
	gE = g
	gF = h
	goto X
e0:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lE {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = lE + 1
e3:
	lF = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < lF {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = lF + 1
e4:
	lG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lG {
		goto bT
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lH
	if lH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bT:
	lI = 2
	cQ = fM
	fO = fN
	lJ = b + 112
	goto e1
e2:
	uY = m.G18
	if C == uY {
		goto bU
	}
	uZ = m.G17
	if C == uZ {
		goto bU
	}
	u0 = m.G5
	if C != u0 {
		goto e5
	}
bU:
	u1 = m.G18
	lS = base.B2i32(C == u1)
	goto bN
e5:
	lM = 0
	lN = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	u2 = m.G5
	if lM <= lN {
		lS = lN
		goto bN
	}
	Y = C
	Z = f
	aa = fL
	ab = t
	ac = e
	ad = c
	ae = i
	af = j
	ag = v
	ah = d
	ai = r
	aj = s
	ak = o
	al = p
	am = k
	an = l
	ao = u2
	ap = q
	aq = g
	ar = h
	as = u
	at = lM
	goto b
eZ:
	d4 = m.G5
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = lR
	if lR != 0 {
		N = d3
		O = g
		S = d4
		T = u
		U = k
		V = l
		goto j
	}
	nN = d4
	nO = d3
	nP = g
	nQ = d4
	nR = u
	nS = k
	nT = l
	goto bM
eQ:
	if 1073741823 < d5 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = d5 + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	lV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lV {
		goto af
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lW
	if lW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto af
eS:
	fS = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < lX {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = lX + 1
e7:
	lY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lY {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lY + 1
e8:
	lZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lZ {
		goto bV
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l3
	if l3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	fU = fT
	cR = fS
	l4 = 2
	l5 = b + 112
	goto eT
eU:
	l8 = 0
	l9 = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	vh = m.G5
	if l9 < l8 {
		gv = l8
		gw = fR
		gx = vh
		goto Z
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ma = base.B2i32(l9 == 0)
	d6 = vi
	goto eV
eW:
	mf = 0
	mg = m.Env.PySet_New(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mg
	if mg != 0 {
		goto e9
	}
	d7 = 2231
	d8 = 0
ag:
	fY = 0
	gm = fY
	gn = d7
	gp = fY
	gq = fY
	gr = d8
	goto aa
eX:
	vo = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[308])))
	vp = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	vq = m.G27
	if vp == vq {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
		c1 = cS
		goto be
	}
	fX = Fn6024(m, cS, vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fX
	vr = m.G5
	if fX != 0 {
		c1 = fX
		goto be
	}
	oj = vr
	goto bd
fa:
	mm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mm {
		goto bW
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mn
	if mn != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bW:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	vC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aS = aD
	aT = aD
bX:
	vE = Fn5918(m, aR, vD, b+144, b+172, b+148, vC)
	a = m.M
	switch vE + 1 {
	case 0:
		gm = aR
		gn = cT
		gp = aS
		gq = aT
		gr = aD
		goto aa
	case 1:
		goto fb
	default:
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aT == 0 {
		goto ah
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mo {
		goto ah
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mp
	if mp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS == mq {
		goto ai
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mr {
		goto ai
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ms
	if ms != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ai:
	vF = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[293])))
	vG = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(vG)+72))
	if mu == 0 {
		goto fc
	}
	vH = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, bX, mt)
	a = m.M
	bn = vH
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	if bn == 0 {
		co = aD
		goto c
	}
	mv = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[261])))
	fZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[262])))
	vK = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, vJ, fZ, vK)
	a = m.M
	if cU == 0 {
		goto fe
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mw {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = mw + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cU
	bo = cU
fg:
	vO = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[263])))
	vP = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if mA == 0 {
		goto fh
	}
	vQ = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, bo, mz)
	a = m.M
	bp = vQ
fi:
	if bp == 0 {
		co = aD
		goto c
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mB {
		goto bY
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mC
	if mC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mD
	mE = Fn6099(m, bn, bp)
	a = m.M
	if mD <= mE {
		goto fj
	}
	co = bp
	goto c
e9:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh
	vs = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[280])))
	vt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if mj == mh {
		goto fk
	}
	vu = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, f, mi)
	a = m.M
	aQ = vu
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	cT = 2232
	if aQ != 0 {
		goto fm
	}
	d7 = cT
	d8 = 0
	goto ag
fk:
	vv = m.Env.PyObject_GetAttr(m, f, mi)
	a = m.M
	aQ = vv
	goto fl
fm:
	vw = m.G5
	if aQ == vw {
		mk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = mk + 20102
		vx = m.G4
		vy = *(*int32)(unsafe.Add(a, uint32(vx)))
		vz = m.Env.PyErr_Format(m, vy, mk+125025, b+16)
		a = m.M
		d7 = cT
		d8 = 0
		goto ag
	}
	ml = 0
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[281])))
	aR = Fn5917(m, aQ, ml, vB, b+140, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	if aR != 0 {
		goto fa
	}
	d7 = cT
	d8 = ml
	goto ag
fb:
	mJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mJ {
		goto bZ
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mK
	if mK != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bZ:
	Fn5650(m, aT)
	a = m.M
	Fn5650(m, aS)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, l)
	a = m.M
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mL
	vU = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[309])))
	vV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(vV)+72))
	if mN == mL {
		goto fn
	}
	vW = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, n, mM)
	a = m.M
	ea = vW
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	vY = m.G5
	f1 = 0
	mO = 2234
	if ea == f1 {
		og = vY
		goto bg
	}
	vZ = m.G1
	v0 = m.G5
	A = Fn6036(m, vZ+1000372, K, ea)
	a = m.M
	if A == 0 {
		og = v0
		goto bg
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mP = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mP {
		goto b0
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = mQ
	if mQ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v1 = m.G55
	if mR == v1 {
		goto fp
	}
	mS = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mS + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v2
	v3 = m.G15
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, mS+27530, b+32)
	a = m.M
	v6 = m.G5
	mT = 0
	bt = A
	bu = mO
	bv = t
	bw = c
	bx = v
	by = d
	bz = r
	bA = f1
	bB = k
	bC = K
	bD = v6
	bE = q
	bF = g
	bG = h
	bH = n
	bI = mT
	bJ = mT
	goto h
fc:
	vI = m.Env.PyObject_GetAttr(m, bX, mt)
	a = m.M
	bn = vI
	goto fd
fe:
	mx = m.Env.PyErr_Occurred(m)
	a = m.M
	if mx == 0 {
		goto b1
	}
	vL = m.G22
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = m.Env.PyErr_GivenExceptionMatches(m, mx, vM)
	a = m.M
	if vN != 0 {
		goto fq
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = my
	co = my
	goto c
b1:
	f0 = Fn5703(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	if f0 == 0 {
		co = aD
		goto c
	}
	bo = f0
	goto fg
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fh:
	vR = m.Env.PyObject_GetAttr(m, bo, mz)
	a = m.M
	bp = vR
	goto fi
fj:
	mF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mF {
		goto b2
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mG
	if mG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mH {
		goto b3
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mI
	if mI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b3:
	if mE == 0 {
		aS = bX
		aT = d9
		goto bX
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vT = m.Env.PySet_Add(m, vS, d9)
	a = m.M
	if vT == 0 {
		aS = bX
		aT = d9
		goto bX
	}
	co = aD
	goto c
fn:
	vX = m.Env.PyObject_GetAttr(m, n, mM)
	a = m.M
	ea = vX
	goto fo
fp:
	Fn5650(m, k)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if v7 == 0 {
		goto fr
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[306])))
	wa = m.G5
	mU = 2236
	L = Fn5681(m, v9)
	a = m.M
	if L == cV {
		ef = cV
		eg = wa
		goto o
	}
	wb = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[310])))
	wc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if mW == 0 {
		goto fs
	}
	wd = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, n, mV)
	a = m.M
	bq = wd
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	wf = m.G5
	if bq == 0 {
		gj = cV
		gk = wf
		goto ab
	}
	wg = m.G1
	cW = m.Env.PyObject_Repr(m, bq)
	a = m.M
	if cW != 0 {
		goto fu
	}
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mX
	wh = m.G5
	gj = mX
	gk = wh
	goto ab
fr:
	wM = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[311])))
	nH = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < nH {
		ed = gf
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = nH + 1
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[311])))
	ed = wO
fv:
	wP = m.G5
	nI = *(*int32)(unsafe.Add(a, uint32(wP)))
	if 1073741823 < nI {
		goto b4
	}
	wQ = m.G5
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = nJ
	if nJ != 0 {
		goto b4
	}
	wR = m.G5
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
b4:
	nK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nK {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = nK + 1
fw:
	nL = *(*int32)(unsafe.Add(a, uint32(g)))
	if nL <= 1073741823 {
		goto fx
	}
	N = ed
	O = h
	S = h
	T = n
	U = A
	V = K
	goto j
fs:
	we = m.Env.PyObject_GetAttr(m, n, mV)
	a = m.M
	bq = we
	goto ft
fu:
	wi = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[308])))
	wj = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	wk = m.G27
	if wj != wk {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	br = cW
fz:
	mY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mY {
		goto b5
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mZ
	if mZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b5:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX
	f4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	wm = m.G5
	if f4 != -1 {
		goto fA
	}
	m0 = 0
	cd = cX
	ce = 2238
	cf = m0
	cg = wm
	ch = g
	ci = h
	cj = n
	ck = L
	cl = m0
	cm = A
	cn = K
	goto d
fy:
	f3 = Fn6024(m, cW, wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	wl = m.G5
	if f3 == 0 {
		gj = cV
		gk = wl
		goto ab
	}
	br = f3
	goto fz
fA:
	if f4 < 2 {
		goto fB
	}
	m1 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[312])))
	m2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741824 <= m2 {
		aU = f5
		goto b6
	}
	m5 = f5
	m6 = m1 + 1005936
	m7 = m2
fC:
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 1
	wn = *(*int32)(unsafe.Add(a, uint32(m6)))
	aU = wn
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	wo = m.G5
	if aU != wo {
		R = aU
		goto fD
	}
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[313])))
	R = wq
fD:
	m8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < m8 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = m8 + 1
fE:
	m9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < m9 {
		goto b7
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = na
	if na != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
b7:
	bY = Fn6113(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	wr = m.G5
	if bY == 0 {
		oe = wr
		goto bh
	}
	ws = m.G5
	bZ = Fn6066(m, bY)
	a = m.M
	if bZ == 0 {
		oe = ws
		goto bh
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nb {
		goto b8
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nc
	if nc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b8:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[314])))
	aV = m.Env.PyUnicode_Join(m, wu, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	wv = m.G5
	if aV != 0 {
		goto fF
	}
	cd = cX
	ce = 2239
	cf = bZ
	cg = wv
	ch = g
	ci = h
	cj = n
	ck = L
	cl = R
	cm = A
	cn = K
	goto d
fB:
	m3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[315])))
	m4 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < m4 {
		aU = f6
		goto b6
	}
	m5 = f6
	m6 = m3 + 1001608
	m7 = m4
	goto fC
fF:
	nd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nd {
		goto b9
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ne
	if ne != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b9:
	f7 = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ww
	wx = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wy
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	wz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	wA = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	wB = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	nf = wA + wz + wB + 42
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f8 = 25
	f9 = 31
	ga = 2
	gb = 7
	nh = *(*int32)(unsafe.Add(a, uint32(br)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	nj = ng<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(ng)>>(uint(ga)%32))&gb | (nh<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(nh)>>(uint(ga)%32))&gb) | (ni<<(uint(f8)%32)>>(uint(f9)%32) + int32(uint32(ni)>>(uint(ga)%32))&gb)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nj
	wC = m.G5
	b0 = Fn5912(m, b+112, 6, nf, nj)
	a = m.M
	if b0 == 0 {
		cd = cX
		ce = 2237
		cf = 0
		cg = wC
		ch = g
		ci = h
		cj = n
		ck = L
		cl = R
		cm = A
		cn = K
		goto d
	}
	nk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nk {
		goto ca
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nl
	if nl != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nm {
		goto cb
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nn
	if nn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cb:
	no = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < no {
		goto cc
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = np
	if np != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cc:
	wD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	wE = m.G12
	if wD == wE {
		goto fG
	}
	eb = -2147483647
	ec = b + 104
	aW = L
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	wF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wF
	nu = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = wG
	aX = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		goto fH
	}
	nD = b0
	nE = aW
fI:
	wI = m.G5
	b3 = mU
	b4 = nD
	b5 = wI
	b6 = g
	b7 = h
	b8 = n
	b9 = nE
	ca = 0
	cb = A
	cc = K
	goto e
fG:
	gc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gc
	cY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < nq {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = nq + 1
fJ:
	nr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nr {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = nr + 1
fK:
	gd = 2
	ge = b + 100
	ns = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ns {
		eb = gd
		ec = ge
		aW = cY
		goto aj
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nt
	if nt != 0 {
		eb = gd
		ec = ge
		aW = cY
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	eb = gd
	ec = ge
	aW = cY
	goto aj
fL:
	b1 = 0
	Fn5735(m, cZ, b1, b1, b1)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	wJ = m.G5
	if 1073741823 < nF {
		ef = b1
		eg = wJ
		goto o
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nG
	wK = m.G5
	if nG != 0 {
		ef = b1
		eg = wK
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	wL = m.G5
	ef = b1
	eg = wL
	goto o
fH:
	nv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nv {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = nv + 1
fM:
	cZ = m.Env.PyObject_Vectorcall(m, aW, ec, eb, aX)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nw {
		goto cd
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nx
	if nx != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cd:
	ny = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ny {
		goto ce
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nz
	if nz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ce:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nB {
		goto cf
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nC
	if nC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cf:
	if cZ != 0 {
		goto fL
	}
	nD = nA
	nE = 0
	goto fI
fx:
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nM
	if nM != 0 {
		N = ed
		O = h
		S = h
		T = n
		U = A
		V = K
		goto j
	}
	nN = g
	nO = ed
	nP = h
	nQ = h
	nR = n
	nS = A
	nT = K
	goto bM
bq:
	goto dV
ej:
	wX = m.Env.PyObject_GetAttr(m, aY, nW)
	a = m.M
	aZ = wX
	goto ek
el:
	w1 = m.Env.PyObject_GetAttr(m, d, n0)
	a = m.M
	bs = w1
	goto em
en:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	w2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	if c0 != 0 {
		goto fN
	}
	oa = aZ
	ob = l0
fO:
	b3 = 2248
	b4 = oa
	b5 = N
	b6 = O
	b7 = S
	b8 = T
	b9 = ob
	ca = ee
	cb = U
	cc = V
	goto e
fP:
	w6 = Fn6030(m, o, b2)
	a = m.M
	if w6 != -1 {
		goto fQ
	}
	gi = 0
	cd = b2
	ce = 2247
	cf = gi
	cg = N
	ch = O
	ci = S
	cj = T
	ck = gi
	cl = gi
	cm = U
	cn = V
	goto d
fN:
	n2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < n2 {
		n3 = c0
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = n2 + 1
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n3 = w3
fR:
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[321])))
	b2 = m.Env.PyObject_VectorcallMethod(m, w5, b+112, int32(-2147483643), n3)
	a = m.M
	Fn5650(m, l0)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n4 {
		goto cg
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n5
	if n5 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cg:
	n6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < n6 {
		goto ch
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = n7
	if n7 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n8 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < n8 {
		goto ci
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = n9
	if n9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ci:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gh
	if b2 != 0 {
		goto fP
	}
	oa = gh
	ob = gh
	goto fO
fQ:
	oc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oc {
		aw = d
		ax = v
		a9 = U
		ba = V
		bb = T
		bc = S
		bd = N
		be = O
		ay = r
		az = q
		aA = c
		H = aw
		c = ax
		k = a9
		l = ba
		u = bb
		y = bc
		w = bd
		z = be
		D = ay
		I = az
		J = aA
		goto l
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = od
	if od != 0 {
		aw = d
		ax = v
		a9 = U
		ba = V
		bb = T
		bc = S
		bd = N
		be = O
		ay = r
		az = q
		aA = c
		H = aw
		c = ax
		k = a9
		l = ba
		u = bb
		y = bc
		w = bd
		z = be
		D = ay
		I = az
		J = aA
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aw = d
	ax = v
	a9 = U
	ba = V
	bb = T
	bc = S
	bd = N
	be = O
	ay = r
	az = q
	aA = c
	H = aw
	c = ax
	k = a9
	l = ba
	u = bb
	y = bc
	w = bd
	z = be
	D = ay
	I = az
	J = aA
	goto l
dR:
	ei = 0
	Fn5735(m, oB, ei, ei, ei)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oG = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oG {
		goto cj
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = oH
	if oH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	xg = m.G5
	gv = ei
	gw = fW
	gx = xg
	goto Z
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pb
	pf = m.G1
	if bL != 0 {
		goto fS
	}
	pg = 27635
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pf + pg
	xi = m.G9
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	xk = m.Env.PyErr_Format(m, xj, pf+53039, b+80)
	a = m.M
	et = pe
	eu = bL
	ev = es
	ew = 0
	goto k
fS:
	pg = 125320
	goto fT
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ja, b, dl, bJ, dm, cn, dn, co, do, cp, dp, jb, jc, cq, dq int32
	var cr, dr, cs, ds, bK, jd, je, jf, jg, jh, dt, du, ct, cu, ji, cv int32
	var cw, aI, aJ, jj, jk, jl, jm, dv, aK, v, F, al, jn, dw, jo, dx int32
	var jp, jq, G, cx, jr, dy, js, dz, jt, ju, dA, jv, jw, jx, jy, dB int32
	var dC, cy, dD, dE, d, dF, dG, jz, jA, jB, jC, dH, dI, cz, dJ, a2 int32
	var af, dK, dL, jD, bL, dM, dN, c, dO, dP, dQ, dR, jE, cA, jF, a3 int32
	var dS, dT, jG, jH, jI, bM, cB, cC, ag, jJ, dU, jK, dV, jL, jM, am int32
	var cD, cE, jN, dW, jO, dX, jP, jQ, H, jR, dY, jS, dZ, jT, jU, aL int32
	var cF, d0, d1, jV, jW, bN, bO, d2, d3, d4, d5, aM, d6, a4, d7, e int32
	var d8, d9, ea, eb, ec, ed, ee, ef, cG, eg, jX, eh, jY, ei, jZ, j0 int32
	var I, j1, ej, j2, ek, j3, j4, an, el, em, en, j5, cH, j6, a5, eo int32
	var ep, j7, j8, j9, eq, aN, er, es, et, eu, ka, ev, kb, ew, kc, kd int32
	var J, ex, ke, ey, kf, ez, kg, kh, bP, eA, eB, eC, bQ, ki, cI, ao int32
	var kj, eD, cJ, eE, cK, eF, kk, aO, K, L, eG, kl, cL, km, a6, eH int32
	var eI, kn, ko, kp, eJ, N, kq, eK, kr, eL, ks, kt, w, eM, eN, eO int32
	var ku, eP, kv, eQ, kw, kx, o, ky, eR, kz, eS, kA, kB, O, kC, eT int32
	var kD, eU, kE, kF, x, eV, eW, kG, kH, bR, cM, eX, eY, eZ, e0, a7 int32
	var y, e1, e2, kI, ah, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, cN, bS, fg, fh, fi, fj, fk, fl, fm, cO, fn, fo, fp, fq int32
	var z, A, B, bT, fr, fs, P, C, Q, ft, bU, fu, fv, fw, bV, fx int32
	var fy, fz, fA, fB, fC, fD, fE, kJ, ap, ai, kK, fF, kL, kM, kN, kO int32
	var kP, cP, fG, fH, cQ, kQ, fI, cR, fJ, kR, kS, cS, fK, aq, fL, fM int32
	var kT, cT, kU, a8, fN, fO, kV, kW, kX, fP, R, kY, fQ, kZ, fR, k0 int32
	var k1, S, fS, fT, k2, k3, cU, cV, fU, fV, fW, fX, a9, aP, fY, fZ int32
	var ba, f0, f1, f2, f3, bb, f4, f5, f6, D, bc, bW, f7, f8, f9, T int32
	var ga, k4, gb, gc, gd, cW, ge, bd, gf, cX, gg, gh, be, bf, gi, gj int32
	var gk, bX, gl, gm, gn, gp, gq, gr, aQ, bY, bZ, k5, k6, b0, gs, gt int32
	var gu, gv, gw, gx, cY, aR, gy, b1, gz, gA, gB, gC, cZ, gD, gE, f int32
	var gF, k7, c0, k8, bg, gG, gH, gI, k9, la, lb, gJ, b2, lc, bh, c1 int32
	var gK, gL, gM, gN, gO, ld, le, gP, c2, gQ, gR, g, lf, gS, lg, gT int32
	var lh, li, U, b3, c3, lj, gU, lk, gV, ll, lm, p, gW, gX, ln, bi int32
	var lo, lp, c4, lq, lr, ls, V, lt, lu, lv, lw, lx, c5, gY, gZ, g0 int32
	var ly, bj, g1, g2, g3, g4, g5, lz, c6, lA, bk, g6, g7, lB, lC, lD int32
	var g8, c7, g9, lE, c8, lF, bl, ha, hb, lG, lH, lI, hc, W, lJ, hd int32
	var lK, he, lL, lM, r, hf, c9, hg, hh, lN, hi, lO, hj, lP, lQ, aj int32
	var hk, hl, lR, hm, lS, hn, lT, lU, X, lV, ho, lW, hp, lX, lY, b4 int32
	var hq, hr, lZ, l4, da, db, hs, ht, hu, hv, ar, aS, hw, hx, l5, bm int32
	var hy, l6, hz, hA, hB, hC, dc, hD, hE, dd, hF, hG, hH, hI, hJ, de int32
	var hK, hL, hM, as, l7, hN, l8, hO, l9, ma, q, hP, bn, hQ, hR, mb int32
	var hS, mc, hT, md, me, b5, mf, hU, mg, hV, mh, mi, Y, hW, mj, hX int32
	var mk, hY, ml, mm, at, hZ, h0, mn, mo, b6, df, h1, h2, h3, h4, aT int32
	var h5, h6, h7, mp, au, h8, mq, b7, h9, ia, dg, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, b8, dh, mr, ms, mt, ip, di, bo int32
	var bp, bq, br, bs, mu, mv, mw, mx, iq, ir, is, it, my, mz, mA, iu int32
	var bt, bu, bv, bw, bx, iv, iw, b9, ca, cb, cc, h, i, j, k, l int32
	var n, av, aw, ax, ay, az, aA, aB, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var ix, Z, s, aa, ab, ac, ad, t, ak, ae, u, cd, iy, iz, ce, iA int32
	var iB, cf, iC, iD, iE, iF, iG, iH, iI, iJ, iK, dj, by, bz, bA, bB int32
	var bC, bD, bE, bF, iL, iM, aC, aD, E, aE, aF, aG, aH, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, cg, iX, iY, ch, iZ, i0, ci, i1, i2 int32
	var bG, cj, mB, mC, mD, ck, i3, i4, cl, i5, i6, cm, i7, i8, i9, bH int32
	var bI int32
	var mE, mF int64
	_, _, _ = jf, k6, mD
	dk = 0
	ja = m.G0
	b = ja - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dl = m.G1
	mE = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	if l3 == dk {
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto j
	}
	if bJ == 0 {
		goto ai
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK + 18215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK + 27635
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bK+124861, b)
	a = m.M
k:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cl == 0 {
		goto r
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i5 {
		goto r
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = i6
	if i6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
r:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cm == 0 {
		goto s
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i7 {
		goto s
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i8
	if i8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
s:
	i9 = m.G1
	Fn5700(m, i9+18164, 2606, i9+3818)
	a = m.M
	bH = 0
	bI = b
l:
	m.G0 = bI + 128
	return bH
j:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck == 0 {
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i3 {
		goto k
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i4
	if i4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj + 18215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj + 27635
	mB = m.G15
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, cj+124861, b+32)
	a = m.M
	goto j
bx:
	bG = aJ + 2
	goto f
by:
	bG = aJ + 3
	goto f
bz:
	bG = l2 + cu
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	jn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[324])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if dx == al {
		goto bA
	}
	jp = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, F, dw)
	a = m.M
	G = jp
bB:
	if G != 0 {
		goto bC
	}
	cx = 0
	b9 = cx
	ca = cx
	cb = cx
	cc = 2610
t:
	h = b9
	i = ca
	j = cb
	k = 0
	l = 0
	n = cc
a:
	av = h
	aw = i
	ax = j
	ay = k
	az = l
	aA = n
	aB = 0
c:
	aU = av
	aV = 0
	aW = aw
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	a1 = aB
g:
	ix = 0
	Z = aU
	s = aV
	aa = aW
	ab = aX
	ac = aY
	ad = aZ
	t = ix
	ak = a0
	ae = a1
	u = ix
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cd == 0 {
		goto u
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iy {
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iz
	if iz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ce == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	iK = m.G1
	Fn5700(m, iK+18164, ak, iK+3818)
	a = m.M
	dj = 0
	if aa == dj {
		aC = Z
		aD = dj
		E = b
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		goto A
	}
	by = Z
	bz = dj
	bA = b
	bB = aa
	bC = ab
	bD = ac
	bE = ad
	bF = ae
al:
	iL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iL {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM
	if iM != 0 {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aC = by
	aD = bz
	E = bA
	aE = bC
	aF = bD
	aG = bE
	aH = bF
A:
	if aC == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iN {
		goto B
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iO
	if iO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	if aE == 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	if aF == 0 {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iR {
		goto D
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iS
	if iS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	if aG == 0 {
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iT {
		goto E
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iU
	if iU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto F
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cg == 0 {
		goto G
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iX {
		goto G
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iY
	if iY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
G:
	ch = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if ch == 0 {
		goto H
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iZ {
		goto H
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = i0
	if i0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if ci == 0 {
		bH = aD
		bI = E
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i1 {
		bH = aD
		bI = E
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i2
	if i2 != 0 {
		bH = aD
		bI = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bH = aD
	bI = E
	goto l
am:
	dt = 3
	du = l2 & dt
	if du == dt {
		cw = l2
		goto bD
	}
	ct = b + 64 + l2<<2
	cu = 0
bE:
	ji = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ji == 0 {
		goto bz
	}
	cv = cu + 1
	if du^cv != 3 {
		ct = ct + 4
		cu = cv
		goto bE
	}
	cw = l2 + cv
bD:
	if uint32(l2) < 3 {
		goto m
	}
	aI = b + 64 + cw<<2
	aJ = cw
bF:
	jj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if jj == 0 {
		bG = aJ
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if jk != 0 {
		goto bG
	}
	bG = aJ + 1
	goto f
bu:
	jg = m.G1
	jh = Fn5903(m, l3, dm, b+80, b+64, l2, bJ, jg+18215)
	a = m.M
	if jh < 0 {
		goto j
	}
	goto am
ai:
	if l2 != 3 {
		goto bw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dr {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dr + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	goto m
aj:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dp {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dp + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	jb = m.G1
	jc = Fn5903(m, l3, dm, b+80, b+64, l2, bJ, jb+18215)
	a = m.M
	if jc < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto am
ak:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = do + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	goto aj
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	goto ak
bG:
	jl = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if jl == 0 {
		goto bx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if jm == 0 {
		goto by
	}
	dv = aJ + 4
	if dv != 3 {
		aI = aI + 16
		aJ = dv
		goto bF
	}
	goto m
bA:
	jq = m.Env.PyObject_GetAttr(m, F, dw)
	a = m.M
	G = jq
	goto bB
bC:
	jr = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[325])))
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(js)+64))
	if dz == 0 {
		goto bN
	}
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+12782)
	a = m.M
	if ju != 0 {
		goto an
	}
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, G, dy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dA != 0 {
		d = dA
		goto ao
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto an
	}
	jw = m.G1
	jx = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+51519)
	a = m.M
an:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	dD = dB
bO:
	dE = 0
	bt = dE
	bu = G
	bv = dE
	bw = dD
	bx = 2610
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iv {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iw
	if iw != 0 {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	b9 = bt
	ca = bv
	cb = bw
	cc = bx
	goto t
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jz = m.G18
	if aK == jz {
		goto ar
	}
	jA = m.G17
	if aK == jA {
		goto ar
	}
	jB = m.G5
	if aK != jB {
		goto bP
	}
ar:
	jC = m.G18
	dJ = base.B2i32(aK == jC)
bQ:
	if dJ != 0 {
		goto bR
	}
	a2 = 0
	bo = a2
	bp = a2
	bq = a2
	br = a2
	bs = a2
bS:
	mu = m.G18
	if d == mu {
		goto as
	}
	mv = m.G17
	if d == mv {
		goto as
	}
	mw = m.G5
	if d != mw {
		goto bT
	}
as:
	mx = m.G18
	is = base.B2i32(d == mx)
bU:
	if is == 0 {
		goto at
	}
	it = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[326])))
	mA = m.Env.PyObject_SetItem(m, F, mz, d)
	a = m.M
	if it <= mA {
		goto at
	}
	aU = bo
	aV = it
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2650
	a1 = bs
	goto g
bN:
	dC = 0
	cy = m.Env.PyObject_Call(m, G, dy, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	if cy != 0 {
		d = cy
		goto ao
	}
	dD = dC
	goto bO
bP:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bQ
	}
	cz = 0
	h = dH
	i = d
	j = cz
	k = cz
	l = cz
	n = 2611
	goto a
bR:
	af = m.Env.PySequence_List(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	dK = 0
	if af == dK {
		goto au
	}
	dL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if dL == 0 {
		goto bV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jD+dL<<2+-4)))
	dM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dM {
		c = bL
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dM + 1
	c = bL
av:
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aw:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[261])))
	cA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[327])))
	jF = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cA, jF)
	a = m.M
	if a3 == dQ {
		goto bW
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	ag = a3
bY:
	jJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[328])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dV == 0 {
		goto bZ
	}
	jL = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	am = jL
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cD = 2613
	cE = 0
	if am == cE {
		goto ax
	}
	jN = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[329])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dX == 0 {
		goto b1
	}
	jP = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	H = jP
b2:
	if H == 0 {
		goto ax
	}
	jR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[330])))
	jS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if dZ == 0 {
		goto b3
	}
	jT = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, H, dY)
	a = m.M
	aL = jT
b4:
	if aL != 0 {
		goto b5
	}
	cF = 0
	aU = c
	aV = H
	aW = d
	aX = cE
	aY = cF
	aZ = cF
	a0 = cD
	a1 = cF
	goto g
au:
	di = 0
	h = di
	i = d
	j = dK
	k = di
	l = di
	n = 2612
	goto a
bV:
	dN = Fn5901(m, af, -1)
	a = m.M
	if dN == 0 {
		goto au
	}
	c = dN
	goto av
bW:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ay
	}
	jG = m.G22
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, dT, jH)
	a = m.M
	if jI != 0 {
		goto b6
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	h = c
	i = d
	j = bM
	k = bM
	l = bM
	n = 2613
	goto a
ay:
	cB = Fn5703(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	if cB != 0 {
		ag = cB
		goto bY
	}
	cC = 0
	h = c
	i = d
	j = cC
	k = cC
	l = cC
	n = 2613
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	jM = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	am = jM
	goto b0
ax:
	ip = 0
	h = c
	i = d
	j = cE
	k = ip
	l = ip
	n = cD
	goto a
b1:
	jQ = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	H = jQ
	goto b2
b3:
	jU = m.Env.PyObject_GetAttr(m, H, dY)
	a = m.M
	aL = jU
	goto b4
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto az
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	jV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jW = m.G12
	if jV == jW {
		goto b7
	}
	aM = 0
	d6 = b + 84
	a4 = ag
	d7 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	e = Fn5687(m, a4, d6, d7)
	a = m.M
	if aM == 0 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		goto I
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d9
	if d9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ee {
		goto aC
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ef
	if ef != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	if e != 0 {
		goto b9
	}
	eg = 0
	h = c
	i = d
	j = eg
	k = cG
	l = eg
	n = cD
	goto a
b7:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d2 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2 + 1
ca:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d3 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	aM = bN
	d6 = b + 80
	a4 = bO
	d7 = 3
	goto b8
b9:
	jX = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[329])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if ei == 0 {
		goto cc
	}
	jZ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	I = jZ
cd:
	if I == 0 {
		goto J
	}
	j1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[331])))
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if ek == 0 {
		goto ce
	}
	j3 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, I, ej)
	a = m.M
	an = j3
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an != 0 {
		goto cg
	}
	bt = c
	bu = I
	bv = d
	bw = e
	bx = 2615
	goto ap
cc:
	j0 = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	I = j0
	goto cd
J:
	h = c
	i = d
	j = e
	k = cG
	l = 0
	n = 2615
	goto a
ce:
	j4 = m.Env.PyObject_GetAttr(m, I, ej)
	a = m.M
	an = j4
	goto cf
cg:
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	en = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[261])))
	cH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[332])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cH, j6)
	a = m.M
	if a5 == 0 {
		goto ch
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		aN = a5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eo + 1
	aN = a5
aF:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto aG
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	if an == aN {
		goto ci
	}
	ka = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[329])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ew == 0 {
		goto cj
	}
	kc = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	J = kc
ck:
	if J != 0 {
		goto cl
	}
	ex = 0
	h = c
	i = d
	j = e
	k = ex
	l = ex
	n = 2616
	goto a
ch:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cm
	}
	j7 = m.G22
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ep, j8)
	a = m.M
	if j9 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eq = Fn5703(m, cH)
	a = m.M
	if eq == 0 {
		goto J
	}
	aN = eq
	goto aF
h:
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[261])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[332])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, k7, c0, k8)
	a = m.M
	if bg == 0 {
		goto cn
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gG < 1073741824 {
		goto co
	}
	if f == bg {
		goto K
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gO + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	gP = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, le, b+80, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto aJ
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c2 != 0 {
		g = c2
		goto L
	}
	av = c
	aw = d
	ax = e
	ay = f
	az = 0
	aA = 2631
	aB = gP
	goto c
ci:
	eC = b + 84
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cI = ki
cq:
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ao == 0 {
		goto cr
	}
	kj = m.G5
	if ao != kj {
		goto cs
	}
cr:
	eD = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if eD != 0 {
		cI = eD
		goto cq
	}
	cJ = 0
	aO = cJ
	K = cJ
	L = cJ
ct:
	eG = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[261])))
	cL = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[334])))
	km = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cL, km)
	a = m.M
	if a6 == 0 {
		goto cu
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eH {
		N = a6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eH + 1
	N = a6
aK:
	kq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[335])))
	kr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if eL == 0 {
		goto cv
	}
	ks = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, N, eK)
	a = m.M
	w = ks
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	eM = 2622
	if w != 0 {
		goto cx
	}
	z = N
	A = eM
	B = 0
d:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bT == 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fr {
		P = z
		C = A
		Q = B
		goto i
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fs
	if fs != 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	P = z
	C = A
	Q = B
i:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bU == ft {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
M:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fw
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == fw {
		goto N
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fx {
		goto N
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fy
	if fy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
N:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fz
	if Q == fz {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if P == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fE = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	kJ = m.G11
	if fE == 0 {
		aR = C
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if ap == ai {
		goto Q
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kK)+84))
	if fF&67108864 == 0 {
		goto cy
	}
	kL = Fn6010(m, ap, ai)
	a = m.M
	cS = kL
aL:
	if cS == 0 {
		aR = C
		goto n
	}
Q:
	fK = m.G1
	Fn5700(m, fK+18164, C, fK+3818)
	a = m.M
	Fn6011(m, bQ, b+120, b+116, b+124)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fL {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL + 1
cz:
	fM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[261])))
	cT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[336])))
	kU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cT, kU)
	a = m.M
	if a8 == 0 {
		goto cA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fN {
		R = a8
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fN + 1
	R = a8
aM:
	kY = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[337])))
	kZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fR == 0 {
		goto cB
	}
	k0 = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, R, fQ)
	a = m.M
	S = k0
cC:
	if S == 0 {
		D = R
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fS {
		goto aN
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fT
	if fT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	k2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k3 = m.G12
	if k2 == k3 {
		goto cD
	}
	a9 = S
	aP = 0
	fY = -2147483647
	fZ = eC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	ba = Fn5687(m, a9, fZ, fY)
	a = m.M
	if aP == 0 {
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f0 {
		goto R
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f1
	if f1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aO:
	bb = 0
	if ba == bb {
		D = bb
		goto e
	}
	f4 = 0
	Fn5735(m, ba, f4, f4, aq)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		D = bb
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		D = bb
		goto e
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = bb
e:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	if D == bW {
		goto S
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto S
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	T = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	if T == ga {
		goto cF
	}
	k4 = m.G5
	if T != k4 {
		goto cG
	}
cF:
	gb = 0
	if T == gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	gg = 0
	gh = gb
	be = gg
	bf = gg
cH:
	Fn6011(m, bc, b+112, b+108, b+104)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gh
	if bX == 0 {
		goto U
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
U:
	if bf == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gn {
		goto V
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gp
	if gp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
V:
	if be == 0 {
		goto W
	}
	gq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gq {
		goto W
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ == 0 {
		goto aQ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if k5 == aQ {
		goto aQ
	}
	k6 = m.Env.PyException_SetTraceback(m, bZ, aQ)
	a = m.M
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = bZ
	if b0 == 0 {
		goto X
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gs {
		goto X
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gt
	if gt != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
X:
	if bY == 0 {
		goto Y
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if aQ == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	aR = 2626
n:
	gy = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aO
	if b1 == 0 {
		goto aa
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gz {
		goto aa
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gA
	if gA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aa:
	if K == 0 {
		goto ab
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cZ = 0
	if L == cZ {
		goto ac
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gD {
		goto ac
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gE
	if gE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
cj:
	kd = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	J = kd
	goto ck
cl:
	ke = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[331])))
	kf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if ez == 0 {
		goto cI
	}
	kg = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, J, ey)
	a = m.M
	bP = kg
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	if bP != 0 {
		goto cK
	}
	bt = c
	bu = J
	bv = d
	bw = e
	bx = 2616
	goto ap
cI:
	kh = m.Env.PyObject_GetAttr(m, J, ey)
	a = m.M
	bP = kh
	goto cJ
cK:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = bP
	goto h
cs:
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
cL:
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eF {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eF + 1
cM:
	kk = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	aO = ao
	K = cK
	L = kk
	goto ct
aS:
	fq = 0
	z = fq
	A = fp
	B = fq
	goto d
aT:
	fp = 2622
	goto aS
cu:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto cN
	}
	kn = m.G22
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, eI, ko)
	a = m.M
	if kp == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eJ = Fn5703(m, cL)
	a = m.M
	if eJ == 0 {
		goto aT
	}
	N = eJ
	goto aK
cv:
	kt = m.Env.PyObject_GetAttr(m, N, eK)
	a = m.M
	w = kt
	goto cw
cx:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aU:
	ku = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[328])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eQ == 0 {
		goto cO
	}
	kw = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, eP)
	a = m.M
	o = kw
cP:
	if o != 0 {
		goto cQ
	}
	fp = 2623
	goto aS
cO:
	kx = m.Env.PyObject_GetAttr(m, c, eP)
	a = m.M
	o = kx
	goto cP
cQ:
	ky = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[273])))
	kz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eS == 0 {
		goto cR
	}
	kA = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, v, eR)
	a = m.M
	O = kA
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto cT
	}
	P = o
	C = 2623
	Q = 0
	goto i
cR:
	kB = m.Env.PyObject_GetAttr(m, v, eR)
	a = m.M
	O = kB
	goto cS
cT:
	kC = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[338])))
	kD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eU == 0 {
		goto cU
	}
	kE = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, O, eT)
	a = m.M
	x = kE
cV:
	if x != 0 {
		goto cW
	}
	z = o
	A = 2623
	B = 0
	goto d
cU:
	kF = m.Env.PyObject_GetAttr(m, O, eT)
	a = m.M
	x = kF
	goto cV
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	kG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = m.G12
	if kG == kH {
		goto cX
	}
	a7 = w
	y = 0
	e1 = eC
	e2 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	kI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	if ah == 0 {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e3 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e3 + 1
c0:
	e4 = m.Env.PyObject_Vectorcall(m, a7, e1, e2, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e4
	if y == 0 {
		goto ad
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e5 {
		goto ad
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e6
	if e6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto aW
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aW:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fe {
		goto aZ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ff
	if ff != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aZ:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	if e4 == cN {
		z = cN
		A = eM
		B = fd
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if K == fg {
		goto ae
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto ae
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if aO == 0 {
		goto af
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	if L == 0 {
		f = bS
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		f = bS
		goto h
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		f = bS
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = bS
	goto h
cX:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eX {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX + 1
c1:
	eY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eY + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto a0
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a0:
	a7 = bR
	y = cM
	e1 = b + 80
	e2 = 2
	goto cY
cZ:
	if y == 0 {
		P = o
		C = 2622
		Q = x
		goto i
	}
	cO = 2622
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		z = o
		A = cO
		B = x
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		z = o
		A = cO
		B = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = o
	A = cO
	B = x
	goto d
cy:
	kM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+84))
	if -1 < kN {
		goto o
	}
	if -1 < fF {
		goto o
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if kO&1073741824 == 0 {
		goto o
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if kP&64 == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if cP == 0 {
		goto c3
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if fG < 1 {
		aR = C
		goto n
	}
	fH = fG
	cQ = cP + 16
c4:
	kQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kQ == ai {
		goto Q
	}
	fI = fH + -1
	if fI == 0 {
		aR = C
		goto n
	}
	fH = fI
	cQ = cQ + 4
	goto c4
o:
	kS = m.Env.PyErr_GivenExceptionMatches(m, ap, ai)
	a = m.M
	cS = kS
	goto aL
c3:
	cR = ap
c5:
	if cR == 0 {
		goto c6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if fJ != ai {
		cR = fJ
		goto c5
	}
	goto Q
c6:
	kR = m.G24
	cS = base.B2i32(ai == kR)
	goto aL
cA:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a1
	}
	kV = m.G22
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fO, kW)
	a = m.M
	if kX != 0 {
		goto c7
	}
	D = 0
	goto e
a1:
	fP = Fn5703(m, cT)
	a = m.M
	if fP != 0 {
		R = fP
		goto aM
	}
	D = 0
	goto e
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cB:
	k1 = m.Env.PyObject_GetAttr(m, R, fQ)
	a = m.M
	S = k1
	goto cC
cD:
	cU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fU {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fU + 1
c8:
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fW {
		goto a2
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fX
	if fX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a2:
	a9 = cU
	aP = cV
	fY = 2
	fZ = b + 80
	goto cE
cG:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ge {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ge + 1
da:
	bd = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bd != 0 {
		goto db
	}
	cX = 0
a3:
	gh = T
	be = cX
	bf = cW
	goto cH
db:
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		cX = bd
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gf + 1
	cX = bd
	goto a3
ac:
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
L:
	lf = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[329])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gT == 0 {
		goto dc
	}
	lh = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	U = lh
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	b3 = 2633
	c3 = 0
	if U == c3 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	lj = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[330])))
	lk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gV == 0 {
		goto de
	}
	ll = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, U, gU)
	a = m.M
	p = ll
df:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	if p == 0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gW {
		goto a4
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gX
	if gX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ln = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[340])))
	lo = m.G5
	if bi != lo {
		goto dg
	}
	lp = m.G5
	if p != lp {
		goto p
	}
	bj = 1
q:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g3
	if bj == g3 {
		goto dh
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	g5 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[261])))
	c6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[288])))
	lA = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lz, c6, lA)
	a = m.M
	if bk == g4 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = g6 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	as = bk
dk:
	l7 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[341])))
	l8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hO == 0 {
		goto dl
	}
	l9 = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, as, hN)
	a = m.M
	q = l9
dm:
	hP = 2634
	bn = 0
	if q == bn {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = hP
		aB = bn
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	mb = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[328])))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hT == 0 {
		goto dn
	}
	md = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, c, hS)
	a = m.M
	b5 = md
do:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	if b5 != 0 {
		goto dp
	}
	aU = c
	aV = q
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2635
	a1 = bn
	goto g
K:
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		g = gL
		goto L
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	g = gN
	goto L
a7:
	if 1073741823 < c1 {
		goto a8
	}
	gK = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if f != bh {
		goto aI
	}
	goto K
cn:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto a9
	}
	k9 = m.G22
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gI, la)
	a = m.M
	if lb != 0 {
		goto dq
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gJ
	h = c
	i = d
	j = e
	k = f
	l = gJ
	n = 2628
	goto a
co:
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gH
	bh = bg
	c1 = gH
	goto a7
a9:
	b2 = Fn5703(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if b2 != 0 {
		goto dr
	}
	h = c
	i = d
	j = e
	k = f
	l = 0
	n = 2628
	goto a
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dr:
	lc = *(*int32)(unsafe.Add(a, uint32(b2)))
	bh = b2
	c1 = lc
	goto a7
a8:
	if f != bh {
		goto aI
	}
	goto K
dc:
	li = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	U = li
	goto dd
de:
	lm = m.Env.PyObject_GetAttr(m, U, gU)
	a = m.M
	p = lm
	goto df
ds:
	ly = m.Env.PyUnicode_Equal(m, p, bi)
	a = m.M
	bj = base.B2i32(ly != 0)
	goto q
p:
	V = m.Env.PyObject_RichCompare(m, p, bi, int32(2))
	a = m.M
	if V == 0 {
		h = c
		i = d
		j = e
		k = f
		l = g
		n = b3
		goto a
	}
	lt = m.G18
	if V == lt {
		goto ba
	}
	lu = m.G17
	if V == lu {
		goto ba
	}
	lv = m.G5
	if V != lv {
		goto dt
	}
ba:
	lw = m.G18
	c5 = base.B2i32(V == lw)
du:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto bb
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	g0 = 0
	if c5 < g0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = g0
		goto c
	}
	bj = c5
	goto q
dg:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lq = m.G10
	if c4 == lq {
		goto p
	}
	lr = m.G26
	if c4 != lr {
		goto dv
	}
	if p != bi {
		goto p
	}
	bj = 1
	goto q
dv:
	ls = m.G27
	if c4 != ls {
		goto p
	}
	if p != bi {
		goto ds
	}
	bj = 1
	goto q
dt:
	lx = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	c5 = lx
	goto du
bc:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[342])))
	mt = m.Env.PyObject_SetItem(m, F, ms, b8)
	a = m.M
	if dh <= mt {
		bo = c
		bp = e
		bq = f
		br = g
		bs = b8
		goto bS
	}
	aU = c
	aV = dh
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2648
	a1 = b8
	goto g
dh:
	g9 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[261])))
	c8 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[288])))
	lF = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c8, lF)
	a = m.M
	if bl == 0 {
		goto dw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ha {
		W = bl
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ha + 1
	W = bl
bd:
	lJ = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[343])))
	lK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	he = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if he == 0 {
		goto dx
	}
	lL = m.T0[he].(func(*base.Module, int32, int32) int32)(m, W, hd)
	a = m.M
	r = lL
dy:
	hf = 2642
	if r != 0 {
		goto dz
	}
	c9 = 0
	Z = c
	s = c9
	aa = d
	ab = e
	ac = f
	ad = g
	t = c9
	ak = hf
	ae = c9
	u = W
	goto b
di:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto be
	}
	lB = m.G22
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, g7, lC)
	a = m.M
	if lD != 0 {
		goto dA
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g8
	av = c
	aw = d
	ax = e
	ay = f
	az = g
	aA = 2634
	aB = g8
	goto c
be:
	c7 = Fn5703(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	if c7 != 0 {
		as = c7
		goto dk
	}
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2634
	goto a
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
bf:
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2642
	goto a
dw:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto dB
	}
	lG = m.G22
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hb, lH)
	a = m.M
	if lI == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hc = Fn5703(m, c8)
	a = m.M
	if hc == 0 {
		goto bf
	}
	W = hc
	goto bd
dx:
	lM = m.Env.PyObject_GetAttr(m, W, hd)
	a = m.M
	r = lM
	goto dy
dz:
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto bg
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hh
	if hh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	lN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[328])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if hj == 0 {
		goto dC
	}
	lP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	aj = lP
dD:
	hk = 0
	if aj != 0 {
		goto dE
	}
	hl = 0
	Z = c
	s = hl
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2643
	ae = hk
	u = hl
	goto b
dC:
	lQ = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	aj = lQ
	goto dD
dE:
	lR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[329])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if hn == 0 {
		goto dF
	}
	lT = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, c, hm)
	a = m.M
	X = lT
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if X == 0 {
		goto bh
	}
	lV = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[344])))
	lW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if hp == 0 {
		goto dH
	}
	lX = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, X, ho)
	a = m.M
	b4 = lX
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if b4 == 0 {
		goto bh
	}
	hq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hq {
		goto bi
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hr
	if hr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l4 = m.G12
	if lZ == l4 {
		goto dJ
	}
	ar = 0
	aS = r
	hw = b + 80 | 4
	hx = -2147483647
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	l5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		hK = ar
		hL = aS
		hM = aj
		goto dL
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy + 1
dM:
	l6 = m.Env.PyObject_Vectorcall(m, aS, hw, hx, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	if ar == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto bj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hD = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hD {
		goto bk
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hE
	if hE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hF {
		goto bl
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hG
	if hG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hH {
		goto bm
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hI
	if hI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hJ != 0 {
		b8 = hJ
		goto bc
	}
	de = 0
	hK = de
	hL = de
	hM = de
dL:
	Z = c
	s = hK
	aa = d
	ab = e
	ac = f
	ad = g
	t = hL
	ak = hf
	ae = 0
	u = hM
	goto b
dF:
	lU = m.Env.PyObject_GetAttr(m, c, hm)
	a = m.M
	X = lU
	goto dG
bh:
	Z = c
	s = 0
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2646
	ae = hk
	u = aj
	goto b
dH:
	lY = m.Env.PyObject_GetAttr(m, X, ho)
	a = m.M
	b4 = lY
	goto dI
dJ:
	da = *(*int32)(unsafe.Add(a, uint32(r)+8))
	db = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hs {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hs + 1
dN:
	ht = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ht {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ht + 1
dO:
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bn:
	ar = db
	aS = da
	hw = b + 80
	hx = 2
	goto dK
dl:
	ma = m.Env.PyObject_GetAttr(m, as, hN)
	a = m.M
	q = ma
	goto dm
dn:
	me = m.Env.PyObject_GetAttr(m, c, hS)
	a = m.M
	b5 = me
	goto do
dp:
	mf = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[329])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hV == 0 {
		goto dP
	}
	mh = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	Y = mh
dQ:
	if Y != 0 {
		goto dR
	}
	hW = 0
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = hW
	ak = 2638
	ae = bn
	u = hW
	goto b
dP:
	mi = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	Y = mi
	goto dQ
dR:
	mj = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[344])))
	mk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if hY == 0 {
		goto dS
	}
	ml = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, Y, hX)
	a = m.M
	at = ml
dT:
	if at != 0 {
		goto dU
	}
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = 0
	ak = 2638
	ae = bn
	u = Y
	goto b
dS:
	mm = m.Env.PyObject_GetAttr(m, Y, hX)
	a = m.M
	at = mm
	goto dT
dU:
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bo:
	mn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mo = m.G12
	if mn == mo {
		goto dV
	}
	aT = q
	h5 = 0
	h6 = b + 80 | 4
	h7 = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h5
	mp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[345])))
	if au == 0 {
		im = aT
		in = at
		goto dX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h8 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = h8 + 1
dY:
	mq = m.Env.PyObject_Vectorcall(m, aT, h6, h7, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mq
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b7 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ib = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < id {
		goto bq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ie
	if ie != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	ig = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ig {
		goto br
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ih
	if ih != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
br:
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto bs
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ik != 0 {
		b8 = ik
		goto bc
	}
	il = 0
	im = il
	in = il
dX:
	io = 0
	Z = c
	s = im
	aa = d
	ab = e
	ac = f
	ad = g
	t = in
	ak = hP
	ae = io
	u = io
	goto b
dV:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = h1 + 1
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < h2 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = h2 + 1
d0:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h3 {
		goto bt
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h4
	if h4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	aT = df
	h5 = b6
	h6 = b + 80
	h7 = 2
	goto dW
bT:
	iq = 0
	ir = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iq <= ir {
		is = ir
		goto bU
	}
	aU = bo
	aV = iq
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2649
	a1 = bs
	goto g
at:
	iu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iu {
		by = bo
		bz = F
		bA = b
		bB = d
		bC = bp
		bD = bq
		bE = br
		bF = bs
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iu + 1
	by = bo
	bz = F
	bA = b
	bB = d
	bC = bp
	bD = bq
	bE = br
	bF = bs
	goto al
}
