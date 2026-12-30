//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p3"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn388(m, gm+93898, 575, gm+2351)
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
	Fn388(m, rf+93898, c6, rf+2351)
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
	Fn388(m, rG+93898, rz, rG+2351)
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
	Fn388(m, qr+93898, bA, qr+2351)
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
	Fn368(m, d)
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
	Fn368(m, d)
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
	hE = Fn595(m, l1, tc)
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
	gs = Fn410(m, d4)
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
	sk = m.Env.Py_EnterRecursiveCall(m, sj+19140)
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
	d = Fn399(m, bK, gK, gL)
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
	m.Env.PyErr_SetString(m, so, sm+55227)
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
	g4 = Fn399(m, bM, g1, g2)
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
	gW = Fn410(m, ea)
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
	hg = Fn410(m, ed)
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
	hC = Fn423(m, ta)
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
	tr = Fn596(m, l1)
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
	hW = Fn410(m, ej)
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
	iD = Fn410(m, ek)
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
	an = Fn382(m, vn)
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
	j0 = Fn399(m, bY, jY, jZ)
	a = m.M
	Fn368(m, ev)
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
	bZ = Fn382(m, vw)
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
	bU = Fn538(m, l1, dj, dj)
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
	K = Fn538(m, l1, dk, dk)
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
	js = Fn546(m, K, uT, ep)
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
	ju = Fn546(m, K, uV, 1)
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
	bV = Fn399(m, uZ, c+24, -2147483647)
	a = m.M
	if bV == eq {
		z = l1
		A = l2
		B = jx
		C = eq
		goto b
	}
	dl = 0
	Fn401(m, bV, dl, dl)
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
	bT = Fn399(m, uP, c+24, -2147483647)
	a = m.M
	if bT == eo {
		z = l1
		A = l2
		B = jk
		C = eo
		goto b
	}
	di = 0
	Fn401(m, bT, di, di)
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
	aH = Fn538(m, l1, er, er)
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
	p = Fn538(m, l1, 2, jJ)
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
	jS = Fn423(m, vh)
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
	b1 = Fn399(m, wk, c+24, -2147483647)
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
	Fn401(m, b1, dn, dn)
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
	Fn368(m, t)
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
	ap = Fn382(m, vA)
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
	n = Fn399(m, b0, kj, kk)
	a = m.M
	Fn368(m, ez)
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
	aI = Fn538(m, l1, 2, lo)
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
	J = Fn538(m, l1, 1, lB)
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
	nu = Fn598(m, x5, aa)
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
	nw = Fn558(m, aa, x7)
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
	ny = Fn599(m, aa, ya)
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
	cd = Fn399(m, yf, c+24, -2147483647)
	a = m.M
	if cd == eW {
		bs = dD
		bt = eW
		goto m
	}
	ce = 0
	Fn401(m, cd, ce, ce)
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
	e = Fn538(m, l1, 2, lQ)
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
	wH = Fn440(m, lN, wG)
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
	b8 = Fn538(m, l1, 2, eL)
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
	br = Fn399(m, xL, c+24, -2147483646)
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
	bq = Fn399(m, xe, c+24, -2147483646)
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
	lZ = Fn423(m, wV)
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
	mc = Fn423(m, xb)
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
	aK = Fn538(m, l1, 2, mq)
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
	b9 = Fn399(m, xE, c+24, -2147483647)
	a = m.M
	if b9 == eM {
		eO = mF
		eP = eM
		goto ag
	}
	eN = 0
	Fn401(m, b9, eN, eN)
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
	aM = Fn538(m, l1, 2, mZ)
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
	yb = Fn600(m, f, aa)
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
	Fn368(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = o1 + 30210
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ze
	zf = m.G10
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_Format(m, zg, o1+29915, c)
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
	Fn368(m, d)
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
	O = Fn590(m, v, r, pI)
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
	aP = Fn591(m, N, bv)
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
func Fn4982(m *base.Module, l0 int32) int32 {
	a := m.M
	var IN, b, IO, n1, IP, IQ, IR, n2, n3, ja, kl, n4, n5, n6, n7, n8 int32
	var n9, km, IS, IT, IU, IV, kn, oa, ko, ob, IW, oc, kp, IX, od, IY int32
	var oe, of, og, oh, oi, oj, ok, kq, ah, gx, ol, om, kr, IZ, I0, ed int32
	var jb, bJ, I1, I2, on, oo, I3, op, oq, ks, gy, I4, I5, kt, jc, ku int32
	var kv, jd, je, kw, kx, jf, ky, I6, I7, or, os, jg, I8, jh, ot, ou int32
	var I9, ov, ow, kz, ji, ox, Ja, oy, oz, kA, kB, oA, oB, oC, oD, oE int32
	var kC, gz, Jb, Jc, Jd, oF, ee, Je, oG, Jf, oH, Jg, oI, Jh, oJ, Ji int32
	var oK, gA, oL, oM, oN, oO, Jj, Jk, kD, Jl, Jm, Jn, oP, oQ, oR, oS int32
	var oT, oU, oV, Jo, Jp, Jq, Jr, Js, Jt, kE, Ju, Jv, Jw, Jx, kF, Jy int32
	var Jz, oW, JA, JB, aQ, kG, JC, JD, JE, JF, JG, JH, JI, JJ, JK, JL int32
	var JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX, JY, JZ, J0, J1 int32
	var J2, aH, J3, gB, J4, J5, ef, oX, J6, J7, J8, oY, oZ, gC, J9, Ka int32
	var eg, o0, Kb, Kc, Kd, o1, o2, kH, Ke, Kf, kI, Kg, aI, o3, o4, jj int32
	var o5, eh, o6, Kh, Ki, Kj, o7, o8, ei, o9, Kk, Kl, Km, pa, pb, pc int32
	var pd, bK, Kn, Ko, Kp, Kq, Kr, Ks, pe, ej, ek, Kt, Ku, Kv, Kw, Kx int32
	var kJ, pf, el, Ky, Kz, KA, pg, ph, pi, pj, pk, pl, KB, kK, KC, bL int32
	var pm, KD, pn, em, po, KE, KF, KG, pp, pq, pr, ps, pt, KH, kL, KI int32
	var bM, pu, KJ, pv, en, pw, KK, KL, KM, px, py, pz, pA, pB, KN, kM int32
	var KO, bN, pC, KP, pD, eo, pE, KQ, KR, KS, pF, pG, pH, pI, kN, KT int32
	var KU, pJ, kO, aj, kP, pK, pL, ep, pM, eq, pN, KV, KW, KX, pO, pP int32
	var er, pQ, KY, KZ, K0, pR, pS, es, pT, K1, K2, K3, pU, pV, pW, pX int32
	var bO, K4, K5, K6, K7, K8, K9, pY, et, eu, La, Lb, Lc, Ld, Le, kQ int32
	var pZ, ev, Lf, Lg, Lh, p0, p1, p2, p3, p4, Li, Lj, bf, Lk, p5, Ll int32
	var p6, Lm, Ln, bP, p7, p8, p9, Lo, Lp, Lq, qa, qb, qc, kR, Lr, Ls int32
	var kS, Lt, aR, qd, qe, qf, ew, qg, Lu, Lv, Lw, qh, qi, ex, qj, Lx int32
	var Ly, Lz, qk, ql, qm, qn, kT, LA, LB, kU, LC, aS, qo, qp, qq, ey int32
	var qr, LD, LE, LF, qs, qt, ez, qu, LG, LH, LI, qv, qw, qx, qy, qz int32
	var LJ, LK, aJ, LL, LM, LN, LO, qA, qB, bQ, qC, qD, qE, qF, LP, kV int32
	var LQ, bR, LR, qG, eA, qH, LS, LT, LU, qI, qJ, qK, qL, eB, LV, LW int32
	var LX, LY, LZ, L0, aK, jk, qM, qN, qO, qP, eC, qQ, L3, L5, L7, qR int32
	var qS, eD, qT, Ma, Mb, Mc, qU, qV, eE, qW, Md, Me, Mf, qX, qY, eF int32
	var qZ, Mg, Mh, Mi, q0, q1, q2, q3, kW, Mj, Mk, Ml, bS, Mm, q4, eG int32
	var q5, Mn, Mo, Mp, q6, q7, q8, q9, kX, Mq, Mr, Ms, bT, Mt, ra, eH int32
	var rb, Mu, Mv, Mw, rc, rd, re, rf, bU, Mx, My, Mz, MA, eI, gD, MB int32
	var MC, kY, rg, eJ, MD, ME, MF, rh, ri, rj, rk, rl, kZ, MG, MH, rm int32
	var MI, bV, MJ, rn, eK, ro, MK, ML, MM, rp, rq, rr, rs, k0, MN, MO int32
	var rt, MP, bW, MQ, ru, eL, rv, MR, MS, MT, rw, rx, ry, rz, k1, MU int32
	var MV, rA, MW, bX, MX, rB, eM, rC, MY, MZ, M0, rD, rE, rF, rG, M1 int32
	var M2, gE, rH, M3, M4, eN, rI, rJ, rK, rL, M5, M6, M7, rM, rN, M8 int32
	var M9, eO, k2, Na, rO, Nb, bY, rP, eP, rQ, rR, rS, rT, rU, rV, rW int32
	var Nc, Nd, Ne, rX, rY, Nf, Ng, gF, rZ, Nh, Ni, eQ, r0, r1, k3, r2 int32
	var Nj, Nk, Nl, r3, r4, Nm, Nn, bZ, No, Np, eR, Nq, eS, r5, eT, r6 int32
	var r7, bg, r8, r9, sa, sb, Nr, Ns, eU, eV, Nt, eW, eX, sc, sd, eY int32
	var se, sf, sg, sh, eZ, si, Nu, Nv, Nw, sj, sk, d, Nx, Ny, e, k4 int32
	var Nz, sl, NA, c, sm, NB, NC, b0, av, sn, so, ND, NE, NF, sp, sq int32
	var NG, NH, NI, sr, ss, NJ, NK, NL, st, su, NM, NN, NO, k5, sv, NP int32
	var NQ, NR, gG, NS, NT, NU, NV, b1, NW, gH, sw, e0, sx, sy, sz, sA int32
	var k6, b2, sB, sC, NX, NY, NZ, sD, N0, N1, sE, jl, sF, sG, k7, sH int32
	var N2, N3, b3, bh, sI, sJ, N4, N5, N6, gI, N7, N8, N9, Oa, b4, Ob int32
	var gJ, sK, e1, sL, sM, sN, sO, k8, b5, sP, sQ, Oc, Od, Oe, sR, Of int32
	var Og, sS, sT, sU, sV, k9, sW, Oh, Oi, b6, bi, sX, sY, Oj, Ok, Ol int32
	var gK, Om, On, Oo, Op, b7, Oq, gL, sZ, e2, s0, s1, s2, s3, la, b8 int32
	var s4, s5, Or, Os, Ot, s6, Ou, Ov, s7, lb, s8, s9, lc, ta, Ow, Ox int32
	var b9, bj, tb, tc, Oy, Oz, OA, gM, OB, OC, OD, OE, ca, OF, gN, td int32
	var e3, te, tf, tg, th, ld, cb, ti, tj, OG, OH, OI, tk, OJ, OK, tl int32
	var e4, tm, tn, le, to, OL, OM, cc, bk, tp, tq, ON, OO, OP, gO, OQ int32
	var OR, OS, OT, cd, OU, gP, tr, e5, ts, tt, tu, tv, lf, ce, tw, tx int32
	var OV, OW, OX, ty, OY, OZ, tz, e6, tA, tB, gQ, aT, lg, tC, O0, O1 int32
	var O2, gR, O3, O4, O5, O6, bl, O7, gS, cf, tD, tE, O8, O9, Pa, tF int32
	var Pb, Pc, tG, e7, tH, tI, gT, aU, tJ, lh, tK, Pd, Pe, Pf, gU, Pg int32
	var Ph, Pi, Pj, bm, Pk, gV, cg, tL, tM, Pl, Pm, Pn, tN, Po, Pp, tO int32
	var e8, tP, tQ, li, tR, Pq, Pr, ch, aV, tS, tT, Ps, Pt, Pu, lj, tU int32
	var Pv, Pw, Px, gW, Py, Pz, PA, PB, ci, PC, gX, tV, e9, tW, tX, tY int32
	var tZ, lk, cj, t0, t1, PD, PE, PF, t2, PG, PH, t3, jm, t4, t5, ll int32
	var t6, PI, PJ, aW, aw, t7, t8, PK, PL, PM, t9, ua, PN, PO, PP, lm int32
	var ub, PQ, PR, PS, gY, PT, PU, PV, PW, ax, PX, ln, PY, PZ, uc, P0 int32
	var P1, bn, P2, ud, P3, ue, P4, P5, lo, uf, ug, uh, P6, P7, gZ, ui int32
	var fa, uj, uk, ul, um, lp, ck, un, uo, P8, P9, Qa, up, Qb, Qc, uq int32
	var ur, us, ut, lq, uu, Qd, Qe, cl, bo, uv, uw, Qf, Qg, Qh, g0, Qi int32
	var Qj, Qk, Ql, cm, Qm, g1, ux, fb, uy, uz, uA, uB, lr, cn, uC, uD int32
	var Qn, Qo, Qp, uE, Qq, Qr, uF, ls, uG, uH, lt, uI, Qs, Qt, co, bp int32
	var uJ, uK, Qu, Qv, Qw, g2, Qx, Qy, Qz, QA, cp, QB, g3, uL, fc, uM int32
	var uN, uO, uP, lu, cq, uQ, uR, QC, QD, QE, uS, QF, QG, uT, fd, uU int32
	var uV, lv, uW, QH, QI, cr, bq, uX, uY, QJ, QK, QL, g4, QM, QN, QO int32
	var QP, cs, QQ, g5, uZ, fe, u0, u1, u2, u3, lw, ct, u4, u5, QR, QS int32
	var QT, u6, QU, QV, u7, ff, u8, u9, lx, va, QW, QX, cu, aX, vb, vc int32
	var QY, QZ, Q0, ly, vd, Q1, Q2, Q3, g6, Q4, Q5, Q6, Q7, cv, Q8, g7 int32
	var ve, fg, vf, vg, vh, vi, lz, cw, vj, vk, Q9, Ra, Rb, vl, Rc, Rd int32
	var vm, jn, vn, vo, lA, vp, Re, Rf, br, aB, vq, Rg, Rh, Ri, Rj, lB int32
	var Rk, Rl, Rm, Rn, ay, vr, vs, Ro, Rp, Rq, vt, vu, Rr, Rs, Rt, vv int32
	var vw, Ru, Rv, Rw, lC, vx, Rx, Ry, Rz, g8, RA, RB, RC, RD, bs, RE int32
	var vy, vz, vA, vB, vC, vD, vE, fh, vF, vG, vH, vI, lD, cx, vJ, vK int32
	var RF, RG, RH, vL, RI, RJ, vM, vN, vO, vP, lE, vQ, RK, RL, cy, aY int32
	var vR, vS, RM, RN, RO, lF, vT, RP, RQ, RR, g9, RS, RT, RU, RV, cz int32
	var RW, ha, vU, fi, vV, vW, vX, vY, lG, cA, vZ, v0, RX, RY, RZ, v1 int32
	var R0, R1, v2, v3, v4, lH, v5, R2, R3, cB, az, v6, v7, R4, R5, R6 int32
	var v8, v9, R7, R8, R9, wa, wb, Sa, Sb, Sc, wc, wd, Sd, Se, Sf, lI int32
	var we, Sg, Sh, Si, hb, Sj, Sk, Sl, Sm, bt, Sn, So, lJ, wf, hc, wg int32
	var fj, wh, wi, wj, wk, lK, cC, wl, wm, Sp, Sq, Sr, wn, Ss, St, wo int32
	var lL, wp, wq, lM, wr, Su, Sv, cD, bu, ws, wt, Sw, Sx, Sy, hd, Sz int32
	var SA, SB, SC, cE, SD, he, wu, fk, wv, ww, wx, wy, lN, cF, wz, wA int32
	var SE, SF, SG, wB, SH, SI, wC, fl, wD, wE, lO, wF, SJ, SK, cG, aC int32
	var wG, wH, SL, SM, SN, wI, wJ, SO, SP, SQ, wK, wL, SR, SS, ST, lP int32
	var wM, SU, SV, SW, hf, SX, SY, SZ, S0, cH, S1, hg, wN, fm, wO, wP int32
	var wQ, wR, lQ, cI, wS, wT, wU, S2, S3, S4, wV, S5, S6, wW, jo, wX int32
	var wY, lR, wZ, S7, S8, cJ, aD, w0, w1, w2, S9, Ta, Tb, w3, w4, Tc int32
	var Td, Te, w5, w6, Tf, Tg, Th, lS, w7, Ti, Tj, Tk, hh, Tl, Tm, Tn int32
	var To, cK, Tp, hi, w8, fn, w9, xa, xb, xc, lT, cL, xd, xe, Tq, Tr int32
	var Ts, xf, Tt, Tu, xg, xh, xi, xj, lU, xk, Tv, Tw, cM, aE, xl, xm int32
	var Tx, Ty, Tz, xn, xo, TA, TB, TC, xp, xq, TD, TE, TF, lV, xr, TG int32
	var TH, TI, hj, TJ, TK, TL, TM, cN, TN, hk, xs, fo, xt, xu, xv, xw int32
	var lW, cO, xx, xy, xz, TO, TP, TQ, xA, TR, TS, xB, xC, xD, lX, xE int32
	var TT, TU, bv, U, xF, TV, TW, TX, TY, xG, TZ, T1, T2, T3, xH, T4 int32
	var T5, T6, T7, xI, xJ, T8, T9, Ua, xK, Ub, Uc, Ud, Ue, xL, xM, Uf int32
	var Ug, Uh, xN, Ui, Uj, Uk, Ul, xO, Um, Un, Uo, Up, xP, Uq, Ur, Us int32
	var Ut, lY, xQ, Uu, Uv, Uw, L, xR, xS, Ux, Uy, Uz, xT, xU, UA, UB int32
	var UC, xV, xW, UD, UE, UF, xX, xY, UG, UH, UI, xZ, x0, UJ, UK, UL int32
	var x1, x2, UM, UN, UO, x3, x4, UP, UQ, UR, x5, x6, US, UT, UU, x7 int32
	var x8, UV, UW, UX, x9, ya, UY, UZ, U0, yb, yc, U1, U2, U3, yd, ye int32
	var U4, U5, U6, yf, yg, U7, U8, U9, yh, yi, Va, Vb, Vc, yj, yk, Vd int32
	var Ve, Vf, lZ, yl, Vg, Vh, Vi, hl, Vj, Vk, Vl, Vm, bw, Vn, ym, yn int32
	var yo, yp, yq, yr, ys, fp, yt, yu, yv, yw, l1, cP, yx, yy, Vo, Vp int32
	var Vq, yz, Vr, Vs, yA, l2, yB, yC, l3, yD, Vt, Vu, cQ, aZ, yE, yF int32
	var Vv, Vw, Vx, l4, yG, Vy, Vz, VA, hm, VB, VC, VD, VE, cR, VF, hn int32
	var yH, fq, yI, yJ, yK, yL, l5, cS, yM, yN, VG, VH, VI, yO, VJ, VK int32
	var yP, fr, yQ, yR, l6, yS, VL, VM, cT, aF, yT, yU, yV, VN, VO, VP int32
	var yW, yX, VQ, VR, VS, yY, yZ, VT, VU, VV, l7, y0, VW, VX, VY, ho int32
	var VZ, V0, V1, V2, bx, V3, V4, l8, y1, hp, y2, fs, y3, y4, y5, y6 int32
	var l9, cU, y7, y8, V5, V6, V7, y9, V8, V9, za, ft, zb, zc, ma, zd int32
	var Wa, Wb, cV, aL, ze, zf, zg, Wc, Wd, We, zh, zi, Wf, Wg, Wh, mb int32
	var zj, Wi, Wj, Wk, hq, Wl, Wm, Wn, Wo, cW, Wp, hr, zk, fu, zl, zm int32
	var zn, zo, mc, cX, hs, zp, zq, Wq, Wr, Ws, zr, Wt, Wu, zs, zt, zu int32
	var zv, md, zw, Wv, Ww, cY, a0, zx, zy, Wx, Wy, Wz, me, zz, WA, WB int32
	var WC, ht, WD, WE, WF, WG, cZ, WH, hu, zA, fv, zB, zC, zD, zE, mf int32
	var c0, mg, zF, zG, WI, WJ, WK, zH, WL, WM, zI, zJ, zK, mh, zL, WN int32
	var WO, c1, a1, mi, zM, zN, WP, WQ, WR, mj, zO, WS, WT, WU, hv, WV int32
	var WW, WX, WY, c2, WZ, hw, zP, fw, zQ, zR, zS, zT, mk, c3, zU, zV int32
	var W0, W1, W2, zW, W3, W4, zX, ml, zY, zZ, mm, z0, W5, W6, c4, aA int32
	var z1, z2, W7, W8, W9, z3, z4, Xa, Xb, Xc, z5, z6, Xd, Xe, Xf, z7 int32
	var z8, Xg, Xh, Xi, mn, z9, Xj, Xk, Xl, hx, Xm, Xn, Xo, Xp, c5, Xq int32
	var hy, Aa, fx, Ab, Ac, Ad, Ae, mo, c6, mp, Af, Ag, Xr, Xs, Xt, Ah int32
	var Xu, Xv, Ai, fy, Aj, Ak, mq, Al, Xw, Xx, c7, aM, Am, An, Xy, Xz int32
	var XA, Ao, Ap, XB, XC, XD, mr, Aq, XE, XF, XG, hz, XH, XI, XJ, XK int32
	var c8, XL, hA, Ar, fz, As, At, Au, Av, ms, c9, Aw, Ax, XM, XN, XO int32
	var Ay, XP, XQ, Az, fA, AA, AB, AC, XR, XS, da, aN, AD, AE, AF, XT int32
	var XU, XV, AG, AH, XW, XX, XY, mt, AI, XZ, X0, X1, hB, X2, X3, X4 int32
	var X5, db, X6, hC, AJ, fB, AK, AL, AM, AN, AO, dc, AP, AQ, X7, X8 int32
	var X9, AR, Ya, Yb, AS, AT, AU, AV, AW, Yc, Yd, dd, aO, AX, AY, Ye int32
	var Yf, Yg, AZ, A0, Yh, Yi, Yj, mu, A1, Yk, Yl, Ym, hD, Yn, Yo, Yp int32
	var Yq, de, Yr, hE, A2, fC, A3, A4, A5, A6, A7, df, mv, A8, A9, Ys int32
	var Yt, Yu, Ba, Yv, Yw, Bb, Bc, Bd, Be, Yx, Yy, by, ak, mw, Bf, Yz int32
	var YA, YB, Bg, YC, YD, YE, Bh, YF, YG, YH, Bi, YI, YJ, YK, ad, Bj int32
	var YL, YM, YN, Bk, YO, YP, YQ, Bl, YR, YS, YT, Bm, YU, YV, YW, Bn int32
	var YX, YY, YZ, Bo, Y0, Y1, Y2, Bp, Y3, Y4, Y5, hF, Y6, Y7, Y8, Y9 int32
	var bz, Za, Bq, Br, Bs, Bt, Bu, Bv, Bw, fD, Bx, By, Bz, BA, BB, dg int32
	var BC, BD, Zb, Zc, Zd, BE, Ze, Zf, BF, mx, BG, BH, BI, Zg, Zh, fE int32
	var aP, my, BJ, BK, Zi, Zj, Zk, BL, BM, Zl, Zm, Zn, mz, BN, Zo, Zp int32
	var Zq, hG, Zr, Zs, Zt, Zu, bA, Zv, Zw, mA, BO, hH, BP, fF, BQ, BR int32
	var BS, BT, BU, dh, mB, BV, BW, Zx, Zy, Zz, BX, ZA, ZB, BY, jp, BZ int32
	var B0, B1, ZC, ZD, fG, a2, B2, B3, ZE, ZF, ZG, mC, B4, ZH, ZI, ZJ int32
	var hI, ZK, ZL, ZM, ZN, di, ZO, hJ, B5, fH, B6, B7, B8, B9, Ca, dj int32
	var hK, Cb, Cc, ZP, ZQ, ZR, Cd, ZS, ZT, Ce, fI, Cf, Cg, Ch, ZU, ZV int32
	var dk, a3, mD, Ci, Cj, ZW, ZX, ZY, mE, Ck, ZZ, Z0, Z1, hL, Z2, Z3 int32
	var Z4, Z5, dl, Z6, hM, Cl, fJ, Cm, Cn, Co, Cp, Cq, dm, hN, Cr, Cs int32
	var Z7, Z8, Z9, Ct, aaa, aab, Cu, Cv, Cw, Cx, Cy, aac, aad, dn, a4, Cz int32
	var CA, aae, aaf, aag, mF, CB, aah, aai, aaj, hO, aak, aal, aam, aan, do, aao int32
	var hP, CC, fK, CD, CE, CF, CG, dp, CH, CI, CJ, aap, aaq, aar, CK, aas int32
	var aat, CL, CM, CN, aau, aav, dq, a5, mG, CO, aaw, aax, aay, CP, aaz, aaA int32
	var aaB, hQ, aaC, aaD, aaE, aaF, dr, aaG, hR, CQ, fL, CR, CS, CT, CU, ds int32
	var CV, CW, aaH, aaI, aaJ, CX, aaK, aaL, CY, mH, CZ, C0, aaM, aaN, fM, a6 int32
	var mI, C1, aaO, aaP, aaQ, C2, aaR, aaS, aaT, hS, aaU, aaV, aaW, aaX, dt, aaY int32
	var hT, C3, fN, C4, C5, C6, C7, du, mJ, C8, C9, aaZ, aa0, aa1, Da, aa2 int32
	var aa3, Db, jq, Dc, Dd, aa4, aa5, fO, a7, De, aa6, aa7, aa8, Df, aa9, aba int32
	var abb, hU, abc, abd, abe, abf, dv, abg, hV, Dg, fP, Dh, Di, Dj, Dk, dw int32
	var jr, Dl, Dm, abh, abi, abj, Dn, abk, abl, Do, fQ, Dp, Dq, abm, abn, dx int32
	var a8, Dr, Ds, abo, abp, abq, Dt, abr, abs, abt, hW, abu, abv, abw, abx, dy int32
	var aby, hX, Du, fR, Dv, Dw, Dx, Dy, dz, fS, Dz, DA, abz, abA, abB, DB int32
	var abC, abD, DC, DD, DE, DF, abE, abF, dA, a9, DG, abG, abH, abI, DH, abJ int32
	var abK, abL, hY, abM, abN, abO, abP, dB, abQ, hZ, DI, fT, DJ, DK, DL, DM int32
	var dC, DN, DO, DP, abR, abS, abT, DQ, abU, abV, DR, DS, DT, abW, abX, dD int32
	var ba, mK, DU, abY, abZ, ab0, DV, ab1, ab2, ab3, h0, ab4, ab5, ab6, ab7, dE int32
	var ab8, h1, DW, fU, DX, DY, DZ, D0, dF, D1, D2, ab9, aca, acb, D3, acc int32
	var acd, D4, mL, D5, D6, ace, acf, fV, bb, mM, D7, acg, ach, aci, D8, acj int32
	var ack, acl, h2, acm, acn, aco, acp, dG, acq, h3, D9, fW, Ea, Eb, Ec, Ed int32
	var dH, mN, Ee, Ef, acr, acs, act, Eg, acu, acv, Eh, js, Ei, Ej, acw, acx int32
	var fX, bB, Ek, acy, acz, acA, h4, acB, acC, acD, acE, dI, acF, h5, El, fY int32
	var Em, En, Eo, Ep, dJ, jt, Eq, Er, acG, acH, acI, Es, acJ, acK, Et, fZ int32
	var Eu, Ev, acL, acM, dK, bc, Ew, Ex, acN, acO, acP, Ey, acQ, acR, acS, h6 int32
	var acT, acU, acV, acW, dL, acX, h7, Ez, f0, EA, EB, EC, ED, dM, f1, EE int32
	var EF, acY, acZ, ac0, EG, ac1, ac2, EH, EI, EJ, EK, ac3, ac4, dN, bC, EL int32
	var ac5, ac6, ac7, h8, ac8, ac9, ada, adb, dO, adc, h9, EM, f2, EN, EO, EP int32
	var EQ, dP, ER, ES, ET, add, ade, adf, EU, adg, adh, EV, EW, EX, adi, adj int32
	var dQ, bD, mO, EY, adk, adl, adm, ia, adn, ado, adp, adq, dR, adr, ib, EZ int32
	var f3, E0, E1, E2, E3, dS, E4, E5, ads, adt, adu, E6, adv, adw, E7, mP int32
	var E8, E9, adx, ady, f4, bE, mQ, Fa, adz, adA, adB, ic, adC, adD, adE, adF int32
	var dT, adG, id, Fb, f5, Fc, Fd, Fe, Ff, dU, mR, Fg, Fh, adH, adI, adJ int32
	var Fi, adK, adL, Fj, ju, Fk, Fl, adM, adN, f6, bd, Fm, adO, adP, adQ, Fn int32
	var adR, adS, adT, ie, adU, adV, adW, adX, dV, adY, ig, Fo, f7, Fp, Fq, Fr int32
	var Fs, dW, jv, Ft, Fu, adZ, ad0, ad1, Fv, ad2, ad3, Fw, f8, Fx, Fy, Fz int32
	var ad4, ad5, dX, FA, ad6, FB, ad7, ad8, ad9, f9, FC, FD, FE, FF, FG, FH int32
	var FI, FJ, ga, FK, FL, aea, aeb, aec, FM, FN, mS, mT, mU, ab, FO, FP int32
	var ih, FQ, FR, FS, FT, FU, ii, mV, FV, FW, FX, ij, FY, FZ, F0, F1 int32
	var F2, ik, mW, F3, F4, F5, il, F6, F7, F8, F9, Ga, im, ai, Gb, mX int32
	var jw, mY, Gc, mZ, Gd, Ge, Gf, jx, jy, Gg, Gh, Gi, Gj, Gk, Gl, Gm int32
	var jz, in, io, ip, m0, m1, m2, m3, jA, jB, jC, Gn, gb, gc, gd, jD int32
	var Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, m4, m5, Gy, Gz, GA, ge int32
	var gf, GB, GC, GD, GE, GF, GG, GH, GI, m6, jE, m7, GJ, GK, GL, GM int32
	var GN, jF, GO, iq, jG, jH, jI, m8, GP, GQ, GR, GS, m9, ac, na, aG int32
	var jJ, jK, jL, nb, nc, nd, ne, ir, nf, ng, nh, ni, is, GT, it, iu int32
	var nj, nk, nl, GU, iv, GV, gg, nm, iw, nn, no, np, GW, GX, GY, GZ int32
	var G4, Ha, dY, dZ, nq, Hb, Hc, Hd, bF, bG, He, jM, jN, jO, Hf, Hg int32
	var Hh, Hi, Hj, Hk, nr, jP, Hl, Hm, Hn, Ho, Hp, d0, d1, d2, Hq, Hr int32
	var Hs, ns, jQ, jR, jS, Ht, Hu, Hv, Hw, Hx, bH, bI, Hy, nt, nu, nv int32
	var nw, nx, Hz, HA, HB, ny, nz, nA, nB, nC, nD, nE, gh, gi, gj, nF int32
	var HC, HD, nG, nH, nI, nJ, nK, nL, HE, ix, iy, iz, iA, iB, al, am int32
	var an, ao, ap, aq, HF, HG, HH, HI, HJ, HK, HL, HM, HN, HO, HP, HQ int32
	var HR, jT, jU, jV, jW, jX, gk, gl, gm, gn, gp, gq, HS, iC, iD, iE int32
	var iF, gr, HT, HU, HV, jY, jZ, HW, HX, HY, HZ, ar, as, at, au, ae int32
	var af, ag, H0, H1, H2, H3, gs, iG, iH, iI, iJ, H4, V, W, X, Y int32
	var Z, aa, N, O, P, Q, R, S, T, D, E, F, G, H, I, J int32
	var K, u, v, w, x, y, z, A, B, C, H5, nM, nN, nO, nP, nQ int32
	var nR, H6, H7, H8, H9, Ia, gt, iK, iL, iM, gu, gv, gw, nS, nT, nU int32
	var nV, iN, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, j, i, k, l int32
	var n, o, p, q, r, s, t, Il, Im, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, In int32
	var Io, i0, i1, i2, i3, i4, i5, d3, i6, i7, i8, i9, Ip, Iq, ka, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, Ir, Is, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF int32
	var aed, aee, aef, nW, nX, IG, IH, g, f, h, aeg, II, aeh, aei, nY, IJ int32
	var kk, aej, IK, IL, aek, ael, aem, aen, be, aeo, aep, IM, nZ, n0 int32
	var aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = IW, NW, Ob, Oq, OF, OU, O7, Pk, PC, PX, Qm, QB, QQ, Q8, RE, RW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Sn, SD, S1, Tp, TN, Vn, VF, V3, Wp, WH, WZ, Xq, XL, X6, Yr, Za
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Zv, ZO, Z6, aao, aaG, aaY, abg, aby, abQ, ab8, acq, acF, acX, adc, adr, adG
	_, _ = adY, ad6
	IN = m.G0
	b = IN - 256
	m.G0 = b
	IO = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[43])))
	if n1 == 0 {
		goto gW
	}
	if n1 != l0 {
		goto gX
	}
	nZ = 0
	n0 = b
bA:
	m.G0 = n0 + 256
	return nZ
gW:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n2 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n2 + 1
gY:
	n3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[43]))) = l0
	ja = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[44]))) = ja
	kl = 0
	if ja != 0 {
		goto gZ
	}
	g = kl
	f = b
	h = 1
a:
	aeg = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[43])))
	if II == 0 {
		goto g0
	}
	aeh = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[44])))
	if g^1|base.B2i32(aei == 0) != 0 {
		kk = II
		goto g1
	}
	nY = m.G1
	Fn5024(m, nY+42783, h, nY+2153)
	a = m.M
	IJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[43])))
	if IJ == 0 {
		be = f
		goto n
	}
	kk = IJ
g1:
	aej = m.G1
	*(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[43]))) = 0
	IK = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < IK {
		be = f
		goto n
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = IL
	if IL != 0 {
		be = f
		goto n
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
	be = f
n:
	aeo = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[43])))
	if aep != 0 {
		goto g2
	}
	IM = -1
g3:
	nZ = IM
	n0 = be
	goto bA
gX:
	IP = m.G1
	IQ = m.G6
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
	m.Env.PyErr_SetString(m, IR, IP+120303)
	a = m.M
	nZ = -1
	n0 = b
	goto bA
gZ:
	n4 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < n4 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = n4 + 1
g4:
	n5 = m.G1
	n6 = m.Env.PyImport_AddModuleRef(m, n5+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[45]))) = n6
	if n6 == 0 {
		g = kl
		f = b
		h = 1
		goto a
	}
	n7 = m.G1
	n8 = m.Env.PyImport_AddModuleRef(m, n7+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[46]))) = n8
	if n8 == 0 {
		g = kl
		f = b
		h = 1
		goto a
	}
	n9 = 0
	km = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[43])))
	IT = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[45])))
	IU = m.Env.PyObject_SetAttrString(m, IS, km+104043, IT)
	a = m.M
	if !(n9 <= IU) {
		g = n9
		f = b
		h = 1
		goto a
	}
	IV = m.G7
	kn = *(*int32)(unsafe.Add(a, uint32(IV)))
	if kn&-65536 == 51314688 {
		goto g5
	}
	oa = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(kn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(kn)>>(uint(oa)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ko + 42788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ko + 60639
	ob = b + 48
	IW = m.Env.PyOS_snprintf(m, ob, int32(200), ko+90976, b+oa)
	a = m.M
	oc = 1
	kp = 0
	IX = m.Env.PyErr_WarnEx(m, kp, ob, oc)
	a = m.M
	if IX < kp {
		g = kp
		f = b
		h = oc
		goto a
	}
g5:
	od = 0
	IY = m.G1
	oe = m.Env.PyTuple_New(m, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[47]))) = oe
	if oe == 0 {
		g = od
		f = b
		h = 1
		goto a
	}
	of = 0
	og = m.G1
	oh = m.Env.PyBytes_FromStringAndSize(m, og+122975, of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[48]))) = oh
	if oh == 0 {
		g = of
		f = b
		h = 1
		goto a
	}
	oi = 0
	oj = m.G1
	ok = m.Env.PyUnicode_FromStringAndSize(m, oj+122975, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[49]))) = ok
	if ok == 0 {
		g = oi
		f = b
		h = 1
		goto a
	}
	kq = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, kq, int32(5100))
	a = m.M
	if ah == kq {
		g = kq
		f = b
		h = 1
		goto a
	}
	gx = ah + 16
	ol = 0
	om = ol
	kr = ol
g6:
	IZ = m.G1
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(IZ+351872+kr))))
	ed = om
	jb = I0 | 65280
	bJ = kr + 1
g7:
	if jb&1 == 0 {
		goto g8
	}
	I1 = m.G1
	I2 = int32(*(*uint8)(unsafe.Add(a, uint32(I1+351872+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(gx+ed))) = uint8(I2)
	on = 1
	jd = ed + on
	je = bJ + on
g9:
	if 5100 <= uint32(jd) {
		goto ha
	}
	if jb&512 == 0 {
		om = jd
		kr = je
		goto g6
	}
	ed = jd
	jb = int32(uint32(jb) >> 1)
	bJ = je
	goto g7
ha:
	if je != 2588 {
		goto hb
	}
	kw = 0
	kx = kw
	jf = kw
	ky = kw
hc:
	I6 = m.G1
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(I6+350560+jf))))
	or = I7 & 127
	os = 0
	jg = m.Env.PyUnicode_DecodeUTF8(m, gx+kx, or, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jg
	if jg == os {
		jh = jg
		goto bB
	}
	if uint32(ky) < 44 {
		jh = jg
		goto bB
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jh = I8
bB:
	if jh != 0 {
		goto hd
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ot {
		goto bC
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ou
	if ou != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bC:
	g = 0
	f = b
	h = 1
	goto a
g8:
	oo = bJ + 2
	I3 = m.G1
	op = I3 + 351872 + bJ
	oq = int32(*(*int8)(unsafe.Add(a, uint32(op))))
	ks = oq & 255
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(op+1))))
	if oq <= -1 {
		goto he
	}
	kt = oo
	jc = gy
	ku = ks
bD:
	kv = jc + 3
	if kv == 0 {
		goto hf
	}
	base.MemoryCopy(m, gx+ed, gx+(ed-(ku+jc))+-3, kv)
hf:
	jd = kv + ed
	je = kt
	goto g9
he:
	if !(base.I32_extend8_s(gy) < 0) {
		kt = oo
		jc = gy & 31
		ku = gy<<2&384 + ks
		goto bD
	}
	I4 = m.G1
	I5 = int32(*(*uint8)(unsafe.Add(a, uint32(I4+351872+bJ+2))))
	kt = bJ + 3
	jc = I5
	ku = gy<<7&16256 + ks
	goto bD
hb:
	aed = m.G1
	aee = m.G6
	aef = *(*int32)(unsafe.Add(a, uint32(aee)))
	m.Env.PyErr_SetString(m, aef, aed+89267)
	a = m.M
	nW = 0
	nX = 1
	IG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < IG {
		g = nW
		f = b
		h = nX
		goto a
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = IH
	if IH != 0 {
		g = nW
		f = b
		h = nX
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	g = nW
	f = b
	h = nX
	goto a
hg:
	kz = ov
	ji = -156
hh:
	ox = m.G1
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(ox+351712+ji+156))))
	oy = Ja & 127
	oz = m.Env.PyBytes_FromStringAndSize(m, gx+kz, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ox+924980+ji+1800))) = oz
	if oz != 0 {
		goto hi
	}
	kA = 0
	kB = 1
	oA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oA {
		g = kA
		f = b
		h = kB
		goto a
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oB
	if oB != 0 {
		g = kA
		f = b
		h = kB
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	g = kA
	f = b
	h = kB
	goto a
hd:
	I9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(I9+924980+jf+504))) = jh
	ov = kx + or
	ow = ky + 1
	if ow != 285 {
		kx = ov
		jf = jf + 4
		ky = ow
		goto hc
	}
	goto hg
hj:
	oD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oD {
		goto bE
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oE
	if oE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bE:
	kC = 504
hk:
	gz = 1
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb+924980+kC)))
	Jd = m.Env.PyObject_Hash(m, Jc)
	a = m.M
	if Jd == -1 {
		goto hl
	}
	oF = kC + 4
	if oF != 1800 {
		kC = oF
		goto hk
	}
	ee = 0
	Je = m.G1
	oG = m.Env.PyLong_FromLong(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[50]))) = oG
	if oG == ee {
		g = ee
		f = b
		h = gz
		goto a
	}
	Jf = m.G1
	oH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[51]))) = oH
	if oH == 0 {
		g = ee
		f = b
		h = gz
		goto a
	}
	Jg = m.G1
	oI = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[52]))) = oI
	if oI == 0 {
		g = ee
		f = b
		h = gz
		goto a
	}
	Jh = m.G1
	oJ = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[53]))) = oJ
	if oJ == 0 {
		g = ee
		f = b
		h = gz
		goto a
	}
	Ji = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Ji
	oK = 1
	gA = m.Env.PyTuple_Pack(m, oK, b)
	a = m.M
	if gA == 0 {
		goto hm
	}
	oL = m.G1
	oM = Fn4983(m, 0, oL+725664, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[54]))) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oN {
		kD = oM
		goto hn
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oO
	if oO != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
ho:
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[54])))
	kD = Jk
hn:
	if kD != 0 {
		oP = kD
		goto bF
	}
hm:
	Jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jl == 0 {
		goto hp
	}
	g = 1
	f = b
	h = oK
	goto a
hi:
	oC = ji + 4
	if oC != 0 {
		kz = kz + oy
		ji = oC
		goto hh
	}
	goto hj
c:
	IF = 1
	g = IF
	f = b
	h = IF
	goto a
O:
	if d8 == 0 {
		goto ae
	}
	It = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < It {
		goto ae
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Iu
	if Iu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ae:
	if d7 == 0 {
		goto af
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < Iv {
		goto af
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = Iw
	if Iw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
af:
	if ec == 0 {
		goto ag
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Ix {
		goto ag
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Iy
	if Iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ag:
	if eb == 0 {
		goto ah
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < Iz {
		goto ah
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = IA
	if IA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ah:
	if ea == 0 {
		goto ai
	}
	IB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < IB {
		goto ai
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = IC
	if IC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ai:
	if d9 == 0 {
		g = d4
		f = d5
		h = d6
		goto a
	}
	ID = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ID {
		g = d4
		f = d5
		h = d6
		goto a
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = IE
	if IE != 0 {
		g = d4
		f = d5
		h = d6
		goto a
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	g = d4
	f = d5
	h = d6
	goto a
bG:
	Ir = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < Ir {
		d4 = ka
		d5 = kb
		d6 = kc
		d7 = kd
		d8 = ke
		d9 = kf
		ea = kh
		eb = ki
		ec = kj
		goto O
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = Is
	if Is != 0 {
		d4 = ka
		d5 = kb
		d6 = kc
		d7 = kd
		d8 = ke
		d9 = kf
		ea = kh
		eb = ki
		ec = kj
		goto O
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
	d4 = ka
	d5 = kb
	d6 = kc
	d7 = kd
	d8 = ke
	d9 = kf
	ea = kh
	eb = ki
	ec = kj
	goto O
P:
	if d3 == 0 {
		goto aj
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Ip {
		goto aj
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Iq
	if Iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aj:
	if i6 == 0 {
		d4 = i0
		d5 = i1
		d6 = i2
		d7 = i3
		d8 = i4
		d9 = i5
		ea = i7
		eb = i8
		ec = i9
		goto O
	}
	ka = i0
	kb = i1
	kc = i2
	kd = i3
	ke = i4
	kf = i5
	kg = i6
	kh = i7
	ki = i8
	kj = i9
	goto bG
ak:
	In = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < In {
		i0 = iO
		i1 = iP
		i2 = iQ
		i3 = iR
		i4 = iT
		i5 = iU
		d3 = iV
		i6 = iW
		i7 = iX
		i8 = iY
		i9 = iZ
		goto P
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = Io
	if Io != 0 {
		i0 = iO
		i1 = iP
		i2 = iQ
		i3 = iR
		i4 = iT
		i5 = iU
		d3 = iV
		i6 = iW
		i7 = iX
		i8 = iY
		i9 = iZ
		goto P
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
	i0 = iO
	i1 = iP
	i2 = iQ
	i3 = iR
	i4 = iT
	i5 = iU
	d3 = iV
	i6 = iW
	i7 = iX
	i8 = iY
	i9 = iZ
	goto P
al:
	if j2 == 0 {
		i0 = aH
		i1 = b
		i2 = j0
		i3 = j1
		i4 = j3
		i5 = j4
		d3 = j5
		i6 = j6
		i7 = j7
		i8 = j8
		i9 = j9
		goto P
	}
	iO = aH
	iP = b
	iQ = j0
	iR = j1
	iS = j2
	iT = j3
	iU = j4
	iV = j5
	iW = j6
	iX = j7
	iY = j8
	iZ = j9
	goto ak
b:
	Il = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Il {
		goto bH
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Im
	if Im != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bH:
	j0 = j
	j1 = r
	j2 = k
	j3 = s
	j4 = l
	j5 = t
	j6 = o
	j7 = n
	j8 = p
	j9 = q
	goto al
bI:
	Ik = 0
	j = Ib
	i = Ic
	k = Ik
	l = Id
	n = Ie
	o = If
	p = Ig
	q = Ih
	r = Ii
	s = Ij
	t = Ik
	goto b
am:
	iN = 0
	Ib = nS
	Ic = nT
	Id = nU
	Ie = nV
	If = iN
	Ig = iN
	Ih = iN
	Ii = iN
	Ij = iN
	goto bI
t:
	nS = gu
	nT = gv
	nU = gw
	nV = 0
	goto am
A:
	nS = iK
	nT = iL
	nU = 0
	nV = iM
	goto am
bJ:
	gt = 0
	j = H6
	i = H7
	k = H8
	l = H9
	n = Ia
	o = gt
	p = gt
	q = gt
	r = gt
	s = gt
	t = gt
	goto b
an:
	H6 = nO
	H7 = nP
	H8 = nQ
	H9 = 0
	Ia = nR
	goto bJ
ao:
	gu = nM
	gv = nN
	gw = 0
	goto t
d:
	H5 = 0
	j = u
	i = v
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = H5
	t = H5
	goto b
e:
	u = D
	v = E
	w = F
	x = G
	y = H
	z = I
	A = J
	B = K
	C = 0
	goto d
f:
	D = N
	E = O
	F = P
	G = Q
	H = R
	I = S
	J = T
	K = 0
	goto e
g:
	N = V
	O = W
	P = X
	Q = Y
	R = Z
	S = aa
	T = 0
	goto f
B:
	H4 = 0
	V = iG
	W = iH
	X = iI
	Y = H4
	Z = H4
	aa = iJ
	goto g
bK:
	gs = 0
	iO = aH
	iP = b
	iQ = H0
	iR = gs
	iS = H1
	iT = gs
	iU = gs
	iV = H2
	iW = H3
	iX = gs
	iY = gs
	iZ = gs
	goto ak
i:
	H0 = ae
	H1 = af
	H2 = ag
	H3 = 0
	goto bK
k:
	H6 = ar
	H7 = as
	H8 = at
	H9 = au
	Ia = 0
	goto bJ
bL:
	ar = 30
	as = HY
	at = aR
	au = HZ
	goto k
bM:
	ar = 32
	as = HW
	at = aS
	au = HX
	goto k
bN:
	qD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qD {
		goto bO
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qE
	if qE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bO:
	if qC == 0 {
		goto Q
	}
	qF = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LP
	kV = 0
	LQ = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[56])))
	bR = Fn5012(m, LQ, b+48, 1, kV, kV)
	a = m.M
	if bR != 0 {
		goto hq
	}
	g = 1
	f = b
	h = 35
	goto a
bP:
	ar = 19
	as = et
	at = ev
	au = 0
	goto k
bQ:
	ar = 6
	as = ej
	at = el
	au = 0
	goto k
hl:
	g = 0
	f = b
	h = gz
	goto a
bF:
	oQ = m.G1
	oR = 0
	oS = Fn4983(m, oP, oQ+725752, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[57]))) = oS
	if oS == oR {
		goto hr
	}
	oT = m.G1
	oU = 0
	oV = Fn4983(m, oU, oT+725772, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[58]))) = oV
	if oV != 0 {
		goto hs
	}
hr:
	Jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jo != 0 {
		goto c
	}
hs:
	Jp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jp != 0 {
		goto c
	}
	Jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jq != 0 {
		goto c
	}
	Jr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jr != 0 {
		goto c
	}
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[59])))
	if Jt == 0 {
		goto ht
	}
	kE = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[43])))
	Jv = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[60])))
	Jw = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[61])))
	Jx = m.Env.PyObject_SetAttr(m, Ju, Jv, Jw)
	a = m.M
	if Jx < 0 {
		goto c
	}
ht:
	kF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kF == 0 {
		goto c
	}
	Jy = m.G1
	Jz = m.Env.PyDict_GetItemString(m, kF, Jy+42788)
	a = m.M
	if Jz != 0 {
		goto hu
	}
	oW = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[43])))
	JB = m.Env.PyDict_SetItemString(m, kF, oW+42788, JA)
	a = m.M
	if JB < 0 {
		goto c
	}
hu:
	aQ = m.G1
	kG = m.G9
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[62]))) = kG
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[63]))) = kG
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[64]))) = kG
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[65]))) = aQ + 926572
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[66]))) = aQ + 926416
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[67]))) = aQ + 926344
	JC = Fn4984(m)
	a = m.M
	if JC < 0 {
		goto c
	}
	JD = Fn4985(m)
	a = m.M
	if JD < 0 {
		goto c
	}
	JE = Fn4986(m)
	a = m.M
	if JE < 0 {
		goto c
	}
	JF = Fn4987(m)
	a = m.M
	if JF < 0 {
		goto c
	}
	JG = Fn4988(m)
	a = m.M
	if JG < 0 {
		goto c
	}
	JH = Fn4989(m)
	a = m.M
	if JH < 0 {
		goto c
	}
	JI = Fn4990(m)
	a = m.M
	if JI < 0 {
		goto c
	}
	JJ = Fn4991(m)
	a = m.M
	if JJ < 0 {
		goto c
	}
	JK = Fn4992(m)
	a = m.M
	if JK < 0 {
		goto c
	}
	JL = Fn4993(m)
	a = m.M
	if JL < 0 {
		goto c
	}
	JM = Fn4994(m)
	a = m.M
	if JM < 0 {
		goto c
	}
	JN = Fn4995(m)
	a = m.M
	if JN < 0 {
		goto c
	}
	JO = Fn4996(m)
	a = m.M
	if JO < 0 {
		goto c
	}
	JP = Fn4997(m)
	a = m.M
	if JP < 0 {
		goto c
	}
	JQ = Fn4998(m)
	a = m.M
	if JQ < 0 {
		goto c
	}
	JR = Fn4999(m)
	a = m.M
	if JR < 0 {
		goto c
	}
	JS = Fn5000(m)
	a = m.M
	if JS < 0 {
		goto c
	}
	JT = Fn5001(m)
	a = m.M
	if JT < 0 {
		goto c
	}
	JU = Fn5002(m)
	a = m.M
	if JU < 0 {
		goto c
	}
	JV = Fn5003(m)
	a = m.M
	if JV < 0 {
		goto c
	}
	JW = Fn5004(m)
	a = m.M
	if JW < 0 {
		goto c
	}
	JX = Fn5005(m)
	a = m.M
	if JX < 0 {
		goto c
	}
	JY = Fn5006(m)
	a = m.M
	if JY < 0 {
		goto c
	}
	JZ = Fn5007(m)
	a = m.M
	if JZ < 0 {
		goto c
	}
	J0 = Fn5008(m)
	a = m.M
	if J0 < 0 {
		goto c
	}
	J1 = Fn5009(m)
	a = m.M
	if J1 < 0 {
		goto c
	}
	J2 = Fn5010(m)
	a = m.M
	if J2 < 0 {
		goto c
	}
	aH = 1
	J3 = Fn5011(m)
	a = m.M
	if 0 <= J3 {
		goto hv
	}
	g = aH
	f = b
	h = 1
	goto a
hp:
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[54])))
	oP = Jn
	goto bF
hv:
	gB = 0
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[68])))
	ef = Fn5012(m, J5, gB, gB, gB, gB)
	a = m.M
	if ef == 0 {
		g = aH
		f = b
		h = 3
		goto a
	}
	oX = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[44])))
	J7 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[68])))
	J8 = m.Env.PyDict_SetItem(m, J6, J7, ef)
	a = m.M
	if !(0 <= J8) {
		gu = 3
		gv = ef
		gw = gB
		goto t
	}
	oY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < oY {
		goto bR
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = oZ
	if oZ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bR:
	gC = 0
	J9 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[69])))
	eg = Fn5012(m, Ka, gC, gC, gC, gC)
	a = m.M
	if eg == 0 {
		g = aH
		f = b
		h = 4
		goto a
	}
	o0 = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[44])))
	Kc = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[69])))
	Kd = m.Env.PyDict_SetItem(m, Kb, Kc, eg)
	a = m.M
	if !(0 <= Kd) {
		gu = 4
		gv = eg
		gw = gC
		goto t
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < o1 {
		goto bS
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = o2
	if o2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bS:
	kH = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kf
	kI = 0
	Kg = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[72])))
	aI = Fn5012(m, Kg, b+48, 2, kI, kI)
	a = m.M
	if aI == 0 {
		g = aH
		f = b
		h = 5
		goto a
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[71])))
	jj = 5
	o5 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[70])))
	eh = Fn5013(m, aI, o5)
	a = m.M
	if eh == 0 {
		iK = jj
		iL = aI
		iM = kI
		goto A
	}
	o6 = 0
	Kh = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[44])))
	Kj = m.Env.PyDict_SetItem(m, Ki, o5, eh)
	a = m.M
	if Kj < o6 {
		nO = jj
		nP = aI
		nQ = eh
		nR = o6
		goto an
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < o7 {
		goto bT
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = o8
	if o8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bT:
	ei = Fn5013(m, aI, o4)
	a = m.M
	if ei == 0 {
		nM = jj
		nN = aI
		goto ao
	}
	o9 = 0
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[44])))
	Km = m.Env.PyDict_SetItem(m, Kl, o4, ei)
	a = m.M
	if Km < o9 {
		iG = jj
		iH = aI
		iI = ei
		iJ = o9
		goto B
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < pa {
		goto bU
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = pb
	if pb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bU:
	pc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pc {
		goto bV
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pd
	if pd != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bV:
	bK = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kn
	aeq = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aeq
	Ko = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ko
	Kp = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kp
	Kq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Kq
	Kr = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[79])))
	pe = 0
	ej = Fn5012(m, Ks, b+48, 7, pe, pe)
	a = m.M
	if ej == 0 {
		g = aH
		f = b
		h = 6
		goto a
	}
	ek = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kt
	aer = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aer
	Ku = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ku
	Kv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kv
	Kw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kx
	kJ = 0
hw:
	pf = *(*int32)(unsafe.Add(a, uint32(b+48+kJ)))
	el = Fn5013(m, ej, pf)
	a = m.M
	if el == 0 {
		goto bQ
	}
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[44])))
	KA = m.Env.PyDict_SetItem(m, Kz, pf, el)
	a = m.M
	if KA < 0 {
		goto bQ
	}
	pg = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pg {
		goto bW
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ph
	if ph != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bW:
	pi = kJ + 4
	if pi != 28 {
		kJ = pi
		goto hw
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < pj {
		goto bX
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = pk
	if pk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bX:
	pl = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KB
	kK = 0
	KC = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[81])))
	bL = Fn5012(m, KC, b+48, 1, kK, kK)
	a = m.M
	if bL == 0 {
		g = 1
		f = b
		h = 15
		goto a
	}
	pm = 15
	KD = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[80])))
	em = Fn5013(m, bL, pn)
	a = m.M
	if em == 0 {
		iK = pm
		iL = bL
		iM = kK
		goto A
	}
	po = 0
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[44])))
	KG = m.Env.PyDict_SetItem(m, KF, pn, em)
	a = m.M
	if KG < po {
		iG = pm
		iH = bL
		iI = em
		iJ = po
		goto B
	}
	pp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pp {
		goto bY
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pq
	if pq != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bY:
	pr = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pr {
		goto bZ
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ps
	if ps != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bZ:
	pt = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KH
	kL = 0
	KI = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[83])))
	bM = Fn5012(m, KI, b+48, 1, kL, kL)
	a = m.M
	if bM == 0 {
		g = 1
		f = b
		h = 16
		goto a
	}
	pu = 16
	KJ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[82])))
	en = Fn5013(m, bM, pv)
	a = m.M
	if en == 0 {
		iK = pu
		iL = bM
		iM = kL
		goto A
	}
	pw = 0
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[44])))
	KM = m.Env.PyDict_SetItem(m, KL, pv, en)
	a = m.M
	if KM < pw {
		iG = pu
		iH = bM
		iI = en
		iJ = pw
		goto B
	}
	px = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < px {
		goto b0
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = py
	if py != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
b0:
	pz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pz {
		goto b1
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = pA
	if pA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b1:
	pB = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KN
	kM = 0
	KO = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[85])))
	bN = Fn5012(m, KO, b+48, 1, kM, kM)
	a = m.M
	if bN == 0 {
		g = 1
		f = b
		h = 17
		goto a
	}
	pC = 17
	KP = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[84])))
	eo = Fn5013(m, bN, pD)
	a = m.M
	if eo == 0 {
		iK = pC
		iL = bN
		iM = kM
		goto A
	}
	pE = 0
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[44])))
	KS = m.Env.PyDict_SetItem(m, KR, pD, eo)
	a = m.M
	if KS < pE {
		iG = pC
		iH = bN
		iI = eo
		iJ = pE
		goto B
	}
	pF = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < pF {
		goto b2
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = pG
	if pG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
b2:
	pH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pH {
		goto b3
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pI
	if pI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
b3:
	kN = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KT
	KU = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KU
	pJ = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pJ
	kO = 0
	aj = Fn5012(m, pJ, b+48, 3, kO, kO)
	a = m.M
	if aj == 0 {
		g = 1
		f = b
		h = 18
		goto a
	}
	kP = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[88])))
	pL = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[87])))
	ep = 18
	pM = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[86])))
	eq = Fn5013(m, aj, pM)
	a = m.M
	if eq == 0 {
		iK = ep
		iL = aj
		iM = kO
		goto A
	}
	pN = 0
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[44])))
	KX = m.Env.PyDict_SetItem(m, KW, pM, eq)
	a = m.M
	if KX < pN {
		nO = ep
		nP = aj
		nQ = eq
		nR = pN
		goto an
	}
	pO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < pO {
		goto b4
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = pP
	if pP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
b4:
	er = Fn5013(m, aj, pL)
	a = m.M
	if er == 0 {
		nM = ep
		nN = aj
		goto ao
	}
	pQ = 0
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[44])))
	K0 = m.Env.PyDict_SetItem(m, KZ, pL, er)
	a = m.M
	if K0 < pQ {
		nO = ep
		nP = aj
		nQ = er
		nR = pQ
		goto an
	}
	pR = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < pR {
		goto b5
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = pS
	if pS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
b5:
	es = Fn5013(m, aj, pK)
	a = m.M
	if es == 0 {
		nM = ep
		nN = aj
		goto ao
	}
	pT = 0
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[44])))
	K3 = m.Env.PyDict_SetItem(m, K2, pK, es)
	a = m.M
	if K3 < pT {
		iG = ep
		iH = aj
		iI = es
		iJ = pT
		goto B
	}
	pU = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pU {
		goto b6
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = pV
	if pV != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
b6:
	pW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pW {
		goto b7
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pX
	if pX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b7:
	bO = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K4
	K5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K5
	K6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K7
	aes = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aes
	K8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K8
	K9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[95])))
	pY = 0
	et = Fn5012(m, K9, b+48, 7, pY, pY)
	a = m.M
	if et == 0 {
		g = 1
		f = b
		h = 19
		goto a
	}
	eu = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = La
	Lb = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lb
	Lc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lc
	Ld = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ld
	aet = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aet
	Le = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Le
	kQ = 0
hx:
	pZ = *(*int32)(unsafe.Add(a, uint32(b+48+kQ)))
	ev = Fn5013(m, et, pZ)
	a = m.M
	if ev == 0 {
		goto bP
	}
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[44])))
	Lh = m.Env.PyDict_SetItem(m, Lg, pZ, ev)
	a = m.M
	if Lh < 0 {
		goto bP
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < p0 {
		goto b8
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = p1
	if p1 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
b8:
	p2 = kQ + 4
	if p2 != 28 {
		kQ = p2
		goto hx
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < p3 {
		goto b9
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = p4
	if p4 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
b9:
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[69])))
	bf = Fn5014(m, Lj)
	a = m.M
	if bf == 0 {
		g = 1
		f = b
		h = 29
		goto a
	}
	Lk = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[96])))
	Ll = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(Ll)+72))
	if p6 == 0 {
		goto hy
	}
	Lm = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, bf, p5)
	a = m.M
	bP = Lm
hz:
	if bP != 0 {
		goto hA
	}
	gu = 29
	gv = bf
	gw = 0
	goto t
hy:
	Ln = m.Env.PyObject_GetAttr(m, bf, p5)
	a = m.M
	bP = Ln
	goto hz
hA:
	p7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < p7 {
		goto ca
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = p8
	if p8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ca:
	p9 = 0
	Lo = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[97])))
	Lq = m.Env.PyObject_RichCompare(m, bP, Lp, int32(5))
	a = m.M
	qa = Fn5015(m, Lq)
	a = m.M
	if !(p9 <= qa) {
		ae = 29
		af = bP
		ag = p9
		goto i
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qb {
		goto cb
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qc
	if qc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cb:
	if qa == 0 {
		goto hB
	}
	kR = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lr
	Ls = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ls
	kS = 0
	Lt = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[95])))
	aR = Fn5012(m, Lt, b+48, 2, kS, kS)
	a = m.M
	if aR != 0 {
		goto hC
	}
	g = 1
	f = b
	h = 30
	goto a
C:
	LJ = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[90])))
	aJ = Fn5014(m, LK)
	a = m.M
	if aJ != 0 {
		goto hD
	}
	g = 1
	f = b
	h = 34
	goto a
cc:
	m.Env.X_Py_Dealloc(m, qz)
	a = m.M
	goto C
hB:
	kT = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LA
	LB = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LB
	kU = 0
	LC = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[100])))
	aS = Fn5012(m, LC, b+48, 2, kU, kU)
	a = m.M
	if aS != 0 {
		goto hE
	}
	g = 1
	f = b
	h = 32
	goto a
hC:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[99])))
	qf = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[98])))
	ew = Fn5013(m, aR, qf)
	a = m.M
	if ew == 0 {
		ae = 30
		af = aR
		ag = kS
		goto i
	}
	qg = 0
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[44])))
	Lw = m.Env.PyDict_SetItem(m, Lv, qf, ew)
	a = m.M
	if Lw < qg {
		HY = ew
		HZ = qg
		goto bL
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qh {
		goto cd
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = qi
	if qi != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
cd:
	ex = Fn5013(m, aR, qe)
	a = m.M
	if ex == 0 {
		ae = 30
		af = aR
		ag = 0
		goto i
	}
	qj = 0
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[44])))
	Lz = m.Env.PyDict_SetItem(m, Ly, qe, ex)
	a = m.M
	if Lz < qj {
		HY = ex
		HZ = qj
		goto bL
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qk {
		goto ce
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ql
	if ql != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ce:
	qm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qm {
		goto C
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qn
	if qn == 0 {
		qz = aR
		goto cc
	}
	goto C
hE:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[99])))
	qq = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[98])))
	ey = Fn5013(m, aS, qq)
	a = m.M
	if ey == 0 {
		ae = 32
		af = aS
		ag = kU
		goto i
	}
	qr = 0
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[44])))
	LF = m.Env.PyDict_SetItem(m, LE, qq, ey)
	a = m.M
	if LF < qr {
		HW = ey
		HX = qr
		goto bM
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qs {
		goto cf
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qt
	if qt != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
cf:
	ez = Fn5013(m, aS, qp)
	a = m.M
	if ez == 0 {
		ae = 32
		af = aS
		ag = 0
		goto i
	}
	qu = 0
	LG = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[44])))
	LI = m.Env.PyDict_SetItem(m, LH, qp, ez)
	a = m.M
	if LI < qu {
		HW = ez
		HX = qu
		goto bM
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qv {
		goto cg
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qw
	if qw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cg:
	qx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qx {
		goto C
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qy
	if qy != 0 {
		goto C
	}
	qz = aS
	goto cc
hD:
	LL = m.G31
	if aJ == LL {
		goto ch
	}
	LM = m.G30
	if aJ == LM {
		goto ch
	}
	LN = m.G5
	if aJ != LN {
		goto hF
	}
ch:
	LO = m.G31
	qC = base.B2i32(aJ == LO)
	goto bN
hF:
	qA = 0
	qB = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	if qA <= qB {
		qC = qB
		goto bN
	}
	bQ = 0
	j0 = 34
	j1 = bQ
	j2 = aJ
	j3 = bQ
	j4 = qA
	j5 = bQ
	j6 = bQ
	j7 = bQ
	j8 = bQ
	j9 = bQ
	goto al
R:
	ae = 37
	af = aK
	ag = 0
	goto i
S:
	ar = 37
	as = jY
	at = aK
	au = jZ
	goto k
ci:
	g = 1
	f = b
	h = 54
	goto a
cj:
	g = 1
	f = b
	h = 56
	goto a
ck:
	V = HU
	W = d
	X = e
	Y = HV
	Z = 0
	aa = c
	goto g
u:
	HT = 0
	u = 61
	v = d
	w = e
	x = HT
	y = gr
	z = c
	A = HT
	B = av
	C = b0
	goto d
D:
	V = iE
	W = d
	X = e
	Y = 0
	Z = iF
	aa = c
	goto g
E:
	V = iC
	W = d
	X = e
	Y = 0
	Z = iD
	aa = c
	goto g
v:
	HS = 0
	j = gk
	i = d
	k = e
	l = gl
	n = gm
	o = c
	p = gn
	q = gp
	r = HS
	s = gq
	t = HS
	goto b
T:
	gk = jT
	gl = jU
	gm = jV
	gn = jW
	gp = 0
	gq = jX
	goto v
cl:
	jT = 83
	jU = 0
	jV = sI
	jW = b3
	jX = bh
	goto T
cm:
	HR = 0
	u = HN
	v = d
	w = e
	x = HO
	y = HP
	z = c
	A = HR
	B = HR
	C = HQ
	goto d
cn:
	HN = HK
	HO = 0
	HP = HL
	HQ = HM
	goto cm
co:
	HJ = 0
	D = HG
	E = d
	F = e
	G = HJ
	H = HH
	I = c
	J = HJ
	K = HI
	goto e
l:
	HF = 0
	j = al
	i = d
	k = e
	l = am
	n = an
	o = c
	p = ao
	q = ap
	r = HF
	s = HF
	t = aq
	goto b
F:
	al = ix
	am = iy
	an = iz
	ao = 0
	ap = iA
	aq = iB
	goto l
cp:
	ix = 93
	iy = 0
	iz = sX
	iA = b6
	iB = bi
	goto F
ap:
	HE = 0
	j = nG
	i = d
	k = e
	l = nH
	n = nI
	o = c
	p = nJ
	q = HE
	r = nK
	s = nL
	t = HE
	goto b
cq:
	HD = 0
	nG = 102
	nH = HD
	nI = tb
	nJ = HD
	nK = bj
	nL = b9
	goto ap
cr:
	HC = 0
	al = 107
	am = HC
	an = tp
	ao = bk
	ap = HC
	aq = cc
	goto l
w:
	nF = 0
	al = gh
	am = nF
	an = gi
	ao = nF
	ap = nF
	aq = gj
	goto l
aq:
	jT = nB
	jU = nC
	jV = nD
	jW = 0
	jX = nE
	goto T
ar:
	nB = ny
	nC = 0
	nD = nz
	nE = nA
	goto aq
cs:
	ny = HA
	nz = 0
	nA = HB
	goto ar
as:
	Hz = 0
	u = nu
	v = d
	w = e
	x = Hz
	y = Hz
	z = c
	A = nv
	B = nw
	C = nx
	goto d
at:
	nu = 141
	nv = nt
	nw = aV
	nx = ch
	goto as
o:
	Hy = 0
	N = bH
	O = d
	P = e
	Q = Hy
	R = Hy
	S = c
	T = bI
	goto f
ct:
	Hx = 0
	al = Ht
	am = Hu
	an = Hx
	ao = Hv
	ap = Hx
	aq = Hw
	goto l
U:
	Ht = jQ
	Hu = 0
	Hv = jR
	Hw = jS
	goto ct
cu:
	ns = 0
	D = Hr
	E = d
	F = e
	G = ns
	H = ns
	I = c
	J = ns
	K = Hs
	goto e
r:
	Hq = 0
	D = d0
	E = d
	F = e
	G = Hq
	H = Hq
	I = c
	J = d1
	K = d2
	goto e
cv:
	Hp = 0
	gk = Hl
	gl = Hp
	gm = Hp
	gn = Hm
	gp = Hn
	gq = Ho
	goto v
V:
	Hl = 150
	Hm = aW
	Hn = jP
	Ho = aw
	goto cv
cw:
	nr = 0
	j = Hk
	i = d
	k = e
	l = nr
	n = nr
	o = c
	p = aW
	q = ax
	r = ln
	s = aw
	t = nr
	goto b
cx:
	Hj = 0
	u = Hf
	v = d
	w = e
	x = Hg
	y = Hj
	z = c
	A = Hh
	B = Hj
	C = Hi
	goto d
W:
	Hf = jM
	Hg = 0
	Hh = jN
	Hi = jO
	goto cx
p:
	He = 0
	N = bF
	O = d
	P = e
	Q = He
	R = He
	S = c
	T = bG
	goto f
cy:
	d0 = 157
	d1 = Hc
	d2 = Hd
	goto r
cz:
	Hb = 0
	al = 157
	am = Hb
	an = Hb
	ao = uv
	ap = cl
	aq = bo
	goto l
s:
	nq = 0
	D = dY
	E = d
	F = e
	G = nq
	H = nq
	I = c
	J = nq
	K = dZ
	goto e
cA:
	Ha = 0
	jT = GY
	jU = Ha
	jV = Ha
	jW = GZ
	jX = G4
	goto T
cB:
	GX = 0
	nG = 171
	nH = GX
	nI = GX
	nJ = uJ
	nK = bp
	nL = co
	goto ap
cC:
	GW = 0
	al = 176
	am = GW
	an = GW
	ao = bq
	ap = uX
	aq = cr
	goto l
au:
	nu = 181
	nv = np
	nw = aX
	nx = cu
	goto as
av:
	Hl = 186
	Hm = br
	Hn = no
	Ho = aB
	goto cv
G:
	nn = 0
	j = 186
	i = d
	k = e
	l = nn
	n = nn
	o = c
	p = br
	q = ay
	r = iw
	s = aB
	t = nn
	goto b
aw:
	Ht = 197
	Hu = cy
	Hv = nm
	Hw = aY
	goto ct
x:
	nu = 202
	nv = gg
	nw = cB
	nx = az
	goto as
cD:
	GV = 0
	al = 213
	am = GV
	an = GV
	ao = bu
	ap = ws
	aq = cD
	goto l
H:
	Hf = 218
	Hg = aC
	Hh = iv
	Hi = cG
	goto cx
ax:
	GU = 0
	D = nj
	E = d
	F = e
	G = nk
	H = GU
	I = c
	J = GU
	K = nl
	goto e
I:
	nj = it
	nk = 0
	nl = iu
	goto ax
J:
	GT = 0
	u = 228
	v = d
	w = e
	x = GT
	y = GT
	z = c
	A = cJ
	B = aD
	C = is
	goto d
ay:
	ni = 0
	u = nf
	v = d
	w = e
	x = ni
	y = ni
	z = c
	A = ni
	B = ng
	C = nh
	goto d
K:
	ix = 238
	iy = cM
	iz = 0
	iA = ir
	iB = aE
	goto F
az:
	ne = 0
	u = nb
	v = d
	w = e
	x = nc
	y = ne
	z = c
	A = ne
	B = ne
	C = nd
	goto d
X:
	nb = jK
	nc = 0
	nd = jL
	goto az
m:
	jJ = 0
	j = 248
	i = d
	k = e
	l = jJ
	n = jJ
	o = c
	p = jJ
	q = bv
	r = U
	s = aG
	t = jJ
	goto b
h:
	na = 0
	j = 248
	i = d
	k = e
	l = na
	n = na
	o = c
	p = na
	q = bv
	r = U
	s = ac
	t = L
	goto b
cE:
	m9 = 0
	gk = GQ
	gl = m9
	gm = m9
	gn = m9
	gp = GR
	gq = GS
	goto v
aA:
	GP = 0
	gk = 271
	gl = GP
	gm = GP
	gn = aZ
	gp = m8
	gq = cQ
	goto v
Y:
	jI = 0
	u = jG
	v = d
	w = e
	x = jI
	y = jI
	z = c
	A = jI
	B = jI
	C = jH
	goto d
L:
	ix = 276
	iy = aF
	iz = 0
	iA = iq
	iB = cT
	goto F
Z:
	GO = 0
	u = 283
	v = d
	w = e
	x = GO
	y = GO
	z = c
	A = cV
	B = aL
	C = jF
	goto d
cF:
	GN = 0
	nG = GJ
	nH = GK
	nI = GN
	nJ = GN
	nK = GL
	nL = GM
	goto ap
aB:
	GJ = 292
	GK = cY
	GL = m7
	GM = a0
	goto cF
aC:
	jE = 0
	j = 297
	i = d
	k = e
	l = jE
	n = jE
	o = c
	p = jE
	q = c1
	r = m6
	s = jE
	t = a1
	goto b
cG:
	GI = 0
	j = GC
	i = d
	k = e
	l = GD
	n = GE
	o = c
	p = GF
	q = GI
	r = GI
	s = GG
	t = GH
	goto b
y:
	GB = 0
	GC = 302
	GD = GB
	GE = GB
	GF = aA
	GG = c4
	GH = gf
	goto cG
cH:
	ge = 0
	j = Gz
	i = d
	k = e
	l = ge
	n = ge
	o = c
	p = ge
	q = ge
	r = ge
	s = GA
	t = ge
	goto b
aD:
	Gy = 0
	nB = m4
	nC = Gy
	nD = Gy
	nE = m5
	goto aq
cI:
	Gx = 0
	GC = Gt
	GD = Gu
	GE = Gx
	GF = Gx
	GG = Gv
	GH = Gw
	goto cG
cJ:
	Gt = Gq
	Gu = 0
	Gv = Gr
	Gw = Gs
	goto cI
cK:
	Gq = 313
	Gr = Go
	Gs = Gp
	goto cJ
aa:
	Gt = 313
	Gu = aM
	Gv = jD
	Gw = c7
	goto cI
z:
	gd = 0
	j = gb
	i = d
	k = e
	l = gd
	n = gd
	o = c
	p = gd
	q = gd
	r = gd
	s = gd
	t = gc
	goto b
ab:
	Gn = 0
	gk = 319
	gl = Gn
	gm = Gn
	gn = da
	gp = aN
	gq = jC
	goto v
ac:
	jB = 0
	j = 325
	i = d
	k = e
	l = dd
	n = jB
	o = c
	p = jB
	q = jB
	r = jB
	s = aO
	t = jA
	goto b
aE:
	m3 = 0
	al = m0
	am = m1
	an = m3
	ao = m3
	ap = m3
	aq = m2
	goto l
M:
	m0 = io
	m1 = 0
	m2 = ip
	goto aE
N:
	in = 0
	j = 332
	i = d
	k = e
	l = in
	n = in
	o = c
	p = in
	q = by
	r = in
	s = in
	t = ak
	goto b
q:
	jz = 0
	j = 332
	i = d
	k = e
	l = jz
	n = jz
	o = c
	p = jz
	q = by
	r = jz
	s = ad
	t = ak
	goto b
cL:
	Gm = 0
	j = Gh
	i = d
	k = e
	l = Gi
	n = Gj
	o = c
	p = Gk
	q = Gm
	r = fE
	s = Gm
	t = Gl
	goto b
ad:
	Gg = 0
	Gh = 354
	Gi = Gg
	Gj = Gg
	Gk = aP
	Gl = jy
	goto cL
cM:
	jx = 0
	j = Gd
	i = d
	k = e
	l = Ge
	n = jx
	o = c
	p = jx
	q = jx
	r = jx
	s = fG
	t = Gf
	goto b
aF:
	Gd = 361
	Ge = a2
	Gf = mZ
	goto cM
aG:
	Gc = 0
	al = 366
	am = Gc
	an = Gc
	ao = dk
	ap = a3
	aq = mY
	goto l
aH:
	jw = 0
	j = 371
	i = d
	k = e
	l = dn
	n = jw
	o = c
	p = jw
	q = jw
	r = a4
	s = jw
	t = mX
	goto b
j:
	Gb = 0
	V = ai
	W = d
	X = e
	Y = Gb
	Z = Gb
	aa = c
	goto g
cN:
	ai = 377
	goto j
aI:
	im = 0
	j = 376
	i = d
	k = e
	l = im
	n = im
	o = c
	p = im
	q = dq
	r = im
	s = a5
	t = im
	goto b
cO:
	ai = 382
	goto j
cP:
	u = F7
	v = d
	w = e
	x = F8
	y = F9
	z = c
	A = Ga
	B = 0
	C = fM
	goto d
aJ:
	F6 = 0
	F7 = 381
	F8 = F6
	F9 = F6
	Ga = a6
	goto cP
cQ:
	ai = 387
	goto j
cR:
	il = 0
	j = F4
	i = d
	k = e
	l = F5
	n = il
	o = c
	p = il
	q = il
	r = il
	s = fO
	t = il
	goto b
aK:
	F4 = 386
	F5 = a7
	goto cR
cS:
	ai = 392
	goto j
aL:
	F3 = 0
	D = 391
	E = d
	F = e
	G = F3
	H = F3
	I = c
	J = dx
	K = a8
	goto e
cT:
	ai = 397
	goto j
aM:
	mW = 0
	u = 396
	v = d
	w = e
	x = dA
	y = mW
	z = c
	A = mW
	B = mW
	C = a9
	goto d
cU:
	ai = 402
	goto j
aN:
	ik = 0
	j = 401
	i = d
	k = e
	l = ik
	n = ik
	o = c
	p = ik
	q = dD
	r = ik
	s = ba
	t = ik
	goto b
cV:
	ai = 407
	goto j
cW:
	u = FZ
	v = d
	w = e
	x = F0
	y = F1
	z = c
	A = F2
	B = 0
	C = fV
	goto d
aO:
	FY = 0
	FZ = 406
	F0 = FY
	F1 = FY
	F2 = bb
	goto cW
cX:
	ai = 414
	goto j
cY:
	ij = 0
	j = FW
	i = d
	k = e
	l = FX
	n = ij
	o = c
	p = ij
	q = ij
	r = ij
	s = fX
	t = ij
	goto b
cZ:
	FW = 413
	FX = bB
	goto cY
c0:
	ai = 419
	goto j
aP:
	FV = 0
	D = 418
	E = d
	F = e
	G = FV
	H = FV
	I = c
	J = dK
	K = bc
	goto e
c1:
	ai = 426
	goto j
c2:
	mV = 0
	u = 425
	v = d
	w = e
	x = dN
	y = mV
	z = c
	A = mV
	B = mV
	C = bC
	goto d
c3:
	ai = 431
	goto j
c4:
	ii = 0
	j = 430
	i = d
	k = e
	l = ii
	n = ii
	o = c
	p = ii
	q = dQ
	r = ii
	s = bD
	t = ii
	goto b
c5:
	ai = 436
	goto j
c6:
	u = FR
	v = d
	w = e
	x = FS
	y = FT
	z = c
	A = FU
	B = 0
	C = f4
	goto d
c7:
	FQ = 0
	FR = 435
	FS = FQ
	FT = FQ
	FU = bE
	goto c6
c8:
	ai = 441
	goto j
c9:
	ih = 0
	j = FO
	i = d
	k = e
	l = FP
	n = ih
	o = c
	p = ih
	q = ih
	r = ih
	s = f6
	t = ih
	goto b
aQ:
	FO = 440
	FP = bd
	goto c9
da:
	ab = 0
	if mT == ab {
		j0 = mS
		j1 = ab
		j2 = mU
		j3 = ab
		j4 = ab
		j5 = ab
		j6 = ab
		j7 = ab
		j8 = ab
		j9 = ab
		goto al
	}
	j = mS
	i = mT
	k = mU
	l = ab
	n = ab
	o = ab
	p = ab
	q = ab
	r = ab
	s = ab
	t = ab
	goto b
db:
	mS = 40
	mT = eJ
	mU = eI
	goto da
Q:
	M1 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[101])))
	gE = Fn5014(m, M2)
	a = m.M
	if gE == 0 {
		goto ci
	}
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rH
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = M4
	eN = Fn5016(m, gE, b+52, -2147483647, rH)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < rI {
		goto dc
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = rJ
	if rJ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
dc:
	if eN == 0 {
		goto ci
	}
	rK = 0
	rL = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[44])))
	M6 = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[102])))
	M7 = m.Env.PyDict_SetItem(m, M5, M6, eN)
	a = m.M
	if rK <= M7 {
		goto hG
	}
	ae = 54
	af = eN
	ag = rK
	goto i
hq:
	LR = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[55])))
	eA = Fn5013(m, bR, qG)
	a = m.M
	if eA == 0 {
		ae = 35
		af = bR
		ag = kV
		goto i
	}
	qH = 0
	LS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[44])))
	LU = m.Env.PyDict_SetItem(m, LT, qG, eA)
	a = m.M
	if !(qH <= LU) {
		ar = 35
		as = eA
		at = bR
		au = qH
		goto k
	}
	qI = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qI {
		goto dd
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qJ
	if qJ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dd:
	qK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qK {
		goto de
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qL
	if qL != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
de:
	eB = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LV
	LW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LW
	LX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LX
	LY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = LY
	LZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[107])))
	L0 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
	aK = Fn5012(m, LZ, b+48, 4, L0, 2)
	a = m.M
	if aK == 0 {
		g = 1
		f = b
		h = 37
		goto a
	}
	jk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[106])))
	qN = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[105])))
	qO = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[104])))
	qP = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[103])))
	eC = Fn5013(m, aK, qP)
	a = m.M
	if eC == 0 {
		goto R
	}
	qQ = 0
	L3 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[44])))
	L7 = m.Env.PyDict_SetItem(m, L5, qP, eC)
	a = m.M
	if L7 < qQ {
		jY = eC
		jZ = qQ
		goto S
	}
	qR = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < qR {
		goto df
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = qS
	if qS != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
df:
	eD = Fn5013(m, aK, qO)
	a = m.M
	if eD == 0 {
		goto R
	}
	qT = 0
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[44])))
	Mc = m.Env.PyDict_SetItem(m, Mb, qO, eD)
	a = m.M
	if Mc < qT {
		jY = eD
		jZ = qT
		goto S
	}
	qU = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < qU {
		goto dg
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = qV
	if qV != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dg:
	eE = Fn5013(m, aK, qN)
	a = m.M
	if eE == 0 {
		goto R
	}
	qW = 0
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[44])))
	Mf = m.Env.PyDict_SetItem(m, Me, qN, eE)
	a = m.M
	if Mf < qW {
		jY = eE
		jZ = qW
		goto S
	}
	qX = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < qX {
		goto dh
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = qY
	if qY != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dh:
	eF = Fn5013(m, aK, qM)
	a = m.M
	if eF == 0 {
		goto R
	}
	qZ = 0
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[44])))
	Mi = m.Env.PyDict_SetItem(m, Mh, qM, eF)
	a = m.M
	if Mi < qZ {
		jY = eF
		jZ = qZ
		goto S
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < q0 {
		goto di
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = q1
	if q1 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
di:
	q2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < q2 {
		goto dj
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = q3
	if q3 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dj:
	kW = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mj
	Mk = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[110])))
	Ml = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[111])))
	bS = Fn5012(m, Mk, b+48, 1, Ml, 2)
	a = m.M
	if bS == 0 {
		g = 1
		f = b
		h = 38
		goto a
	}
	Mm = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[109])))
	eG = Fn5013(m, bS, q4)
	a = m.M
	if eG == 0 {
		ae = 38
		af = bS
		ag = 0
		goto i
	}
	q5 = 0
	Mn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[44])))
	Mp = m.Env.PyDict_SetItem(m, Mo, q4, eG)
	a = m.M
	if !(q5 <= Mp) {
		ar = 38
		as = eG
		at = bS
		au = q5
		goto k
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < q6 {
		goto dk
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = q7
	if q7 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dk:
	q8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < q8 {
		goto dl
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = q9
	if q9 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dl:
	kX = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Mq
	Mr = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[113])))
	Ms = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[114])))
	bT = Fn5012(m, Mr, b+48, 1, Ms, 2)
	a = m.M
	if bT == 0 {
		g = 1
		f = b
		h = 39
		goto a
	}
	Mt = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[112])))
	eH = Fn5013(m, bT, ra)
	a = m.M
	if eH == 0 {
		ae = 39
		af = bT
		ag = 0
		goto i
	}
	rb = 0
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[44])))
	Mw = m.Env.PyDict_SetItem(m, Mv, ra, eH)
	a = m.M
	if !(rb <= Mw) {
		ar = 39
		as = eH
		at = bT
		au = rb
		goto k
	}
	rc = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < rc {
		goto dm
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = rd
	if rd != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dm:
	re = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < re {
		goto dn
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rf
	if rf != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dn:
	bU = m.G1
	aeu = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aeu
	Mx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mx
	aev = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aev
	My = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = My
	aew = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aew
	Mz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[120])))
	MA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	eI = Fn5012(m, Mz, b+48, 8, MA, 1)
	a = m.M
	if eI == 0 {
		g = 1
		f = b
		h = 40
		goto a
	}
	gD = m.G1
	aex = *(*int64)(unsafe.Add(a, uint32(gD)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aex
	MB = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MB
	aey = *(*int64)(unsafe.Add(a, uint32(gD)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aey
	MC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = MC
	aez = *(*int64)(unsafe.Add(a, uint32(gD)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aez
	kY = 0
hH:
	rg = *(*int32)(unsafe.Add(a, uint32(b+48+kY)))
	eJ = Fn5013(m, eI, rg)
	a = m.M
	if eJ == 0 {
		goto db
	}
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[44])))
	MF = m.Env.PyDict_SetItem(m, ME, rg, eJ)
	a = m.M
	if MF < 0 {
		goto db
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rh {
		goto do
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ri
	if ri != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
do:
	rj = kY + 4
	if rj != 32 {
		kY = rj
		goto hH
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < rk {
		goto dp
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = rl
	if rl != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
dp:
	kZ = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = MG
	MH = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	rm = 1
	MI = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[124])))
	bV = Fn5012(m, MH, b+48, rm, MI, rm)
	a = m.M
	if bV == 0 {
		g = 1
		f = b
		h = 50
		goto a
	}
	MJ = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[122])))
	eK = Fn5013(m, bV, rn)
	a = m.M
	if eK == 0 {
		ae = 50
		af = bV
		ag = 0
		goto i
	}
	ro = 0
	MK = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[44])))
	MM = m.Env.PyDict_SetItem(m, ML, rn, eK)
	a = m.M
	if !(ro <= MM) {
		ar = 50
		as = eK
		at = bV
		au = ro
		goto k
	}
	rp = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rp {
		goto dq
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rq
	if rq != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
dq:
	rr = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rr {
		goto dr
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rs
	if rs != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dr:
	k0 = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = MN
	MO = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[126])))
	rt = 1
	MP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[127])))
	bW = Fn5012(m, MO, b+48, rt, MP, rt)
	a = m.M
	if bW == 0 {
		g = 1
		f = b
		h = 51
		goto a
	}
	MQ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[125])))
	eL = Fn5013(m, bW, ru)
	a = m.M
	if eL == 0 {
		ae = 51
		af = bW
		ag = 0
		goto i
	}
	rv = 0
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[44])))
	MT = m.Env.PyDict_SetItem(m, MS, ru, eL)
	a = m.M
	if !(rv <= MT) {
		ar = 51
		as = eL
		at = bW
		au = rv
		goto k
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rw {
		goto ds
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rx
	if rx != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ds:
	ry = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ry {
		goto dt
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rz
	if rz != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dt:
	k1 = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = MU
	MV = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[129])))
	rA = 1
	MW = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[130])))
	bX = Fn5012(m, MV, b+48, rA, MW, rA)
	a = m.M
	if bX == 0 {
		g = 1
		f = b
		h = 52
		goto a
	}
	MX = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[128])))
	eM = Fn5013(m, bX, rB)
	a = m.M
	if eM == 0 {
		ae = 52
		af = bX
		ag = 0
		goto i
	}
	rC = 0
	MY = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[44])))
	M0 = m.Env.PyDict_SetItem(m, MZ, rB, eM)
	a = m.M
	if !(rC <= M0) {
		ar = 52
		as = eM
		at = bX
		au = rC
		goto k
	}
	rD = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < rD {
		goto du
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rE
	if rE != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
du:
	rF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rF {
		goto Q
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rG
	if rG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto Q
hG:
	rM = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rM {
		goto dv
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rN
	if rN != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
dv:
	M8 = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[101])))
	eO = Fn5014(m, M9)
	a = m.M
	if eO == 0 {
		g = 1
		f = b
		h = 55
		goto a
	}
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k2
	Na = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Na
	rO = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Nb
	bY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[132])))
	if bY == k2 {
		rU = eO
		goto hI
	}
	rP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rP {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = rP + 1
hJ:
	eP = m.Env.PyObject_Vectorcall(m, eO, b+52, int32(-2147483647), bY)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rQ {
		goto dw
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rR
	if rR != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dw:
	rS = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rS {
		goto dx
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = rT
	if rT != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
dx:
	if eP != 0 {
		goto hK
	}
	rU = 0
hI:
	mS = 55
	mT = rU
	mU = k2
	goto da
hK:
	rV = 0
	rW = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[44])))
	Nd = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[131])))
	Ne = m.Env.PyDict_SetItem(m, Nc, Nd, eP)
	a = m.M
	if !(rV <= Ne) {
		ae = 55
		af = eP
		ag = rV
		goto i
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rX {
		goto dy
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rY
	if rY != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
dy:
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[98])))
	gF = Fn5014(m, Ng)
	a = m.M
	if gF == 0 {
		goto cj
	}
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rZ
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ni
	eQ = Fn5016(m, gF, b+52, -2147483647, rZ)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < r0 {
		goto dz
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = r1
	if r1 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
dz:
	if eQ == 0 {
		goto cj
	}
	k3 = 0
	r2 = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[44])))
	Nk = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[133])))
	Nl = m.Env.PyDict_SetItem(m, Nj, Nk, eQ)
	a = m.M
	if !(k3 <= Nl) {
		ae = 56
		af = eQ
		ag = k3
		goto i
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < r3 {
		goto dA
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = r4
	if r4 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
dA:
	Nm = m.G37
	Nn = m.G17
	bZ = m.Env.PyNumber_Or(m, Nn, Nm)
	a = m.M
	if bZ == 0 {
		g = 1
		f = b
		h = 57
		goto a
	}
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[82])))
	eR = Fn5014(m, Np)
	a = m.M
	if eR != 0 {
		goto hL
	}
	r5 = 0
hM:
	eT = 0
	iO = aH
	iP = b
	iQ = 57
	iR = eT
	iS = bZ
	iT = eT
	iU = eT
	iV = k3
	iW = r5
	iX = eT
	iY = eT
	iZ = eT
	goto ak
hN:
	r6 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < r6 {
		goto dB
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = r7
	if r7 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
dB:
	bg = Fn5018(m, bZ, eS)
	a = m.M
	if bg != 0 {
		goto hO
	}
	ar = 57
	as = eS
	at = bZ
	au = 0
	goto k
hL:
	Nq = m.G17
	eS = Fn5017(m, eR, Nq)
	a = m.M
	if eS != 0 {
		goto hN
	}
	r5 = eR
	goto hM
hO:
	r8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < r8 {
		goto dC
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r9
	if r9 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dC:
	sa = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < sa {
		goto dD
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = sb
	if sb != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
dD:
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[82])))
	eU = Fn5014(m, Ns)
	a = m.M
	if eU == 0 {
		eV = 0
		ka = aH
		kb = b
		kc = 57
		kd = eV
		ke = eV
		kf = eV
		kg = bg
		kh = eV
		ki = eV
		kj = eV
		goto bG
	}
	Nt = m.G37
	eW = Fn5017(m, eU, Nt)
	a = m.M
	if eW == 0 {
		eX = 0
		Ib = 57
		Ic = eU
		Id = eX
		Ie = eX
		If = bg
		Ig = eX
		Ih = eX
		Ii = eX
		Ij = eX
		goto bI
	}
	sc = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sc {
		goto dE
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = sd
	if sd != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dE:
	eY = Fn5018(m, bg, eW)
	a = m.M
	if eY == 0 {
		H0 = 57
		H1 = eW
		H2 = 0
		H3 = bg
		goto bK
	}
	se = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < se {
		goto dF
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = sf
	if sf != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dF:
	sg = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < sg {
		goto dG
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = sh
	if sh != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dG:
	eZ = 0
	si = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[44])))
	Nv = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[134])))
	Nw = m.Env.PyDict_SetItem(m, Nu, Nv, eY)
	a = m.M
	if !(eZ <= Nw) {
		gu = 57
		gv = eY
		gw = eZ
		goto t
	}
	sj = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < sj {
		goto dH
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = sk
	if sk != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dH:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g = 1
		f = b
		h = 60
		goto a
	}
	Nx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[70])))
	e = Fn5014(m, Ny)
	a = m.M
	if e == 0 {
		gu = 60
		gv = d
		gw = eZ
		goto t
	}
	k4 = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[47])))
	sl = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[135])))
	NA = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[136])))
	c = Fn5019(m, e, Nz, sl, sl, d, NA)
	a = m.M
	if c == 0 {
		ar = 60
		as = d
		at = e
		au = eZ
		goto k
	}
	sm = 62
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[71])))
	b0 = Fn5014(m, NC)
	a = m.M
	if b0 == 0 {
		HU = sm
		HV = eZ
		goto ck
	}
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		HN = 61
		HO = eZ
		HP = 0
		HQ = b0
		goto cm
	}
	sn = 0
	so = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[137])))
	NE = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[138])))
	NF = m.Env.PyDict_SetItem(m, av, ND, NE)
	a = m.M
	if NF < sn {
		gr = sn
		goto u
	}
	sp = 0
	sq = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[139])))
	NH = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[140])))
	NI = m.Env.PyDict_SetItem(m, av, NG, NH)
	a = m.M
	if NI < sp {
		gr = sp
		goto u
	}
	sr = 0
	ss = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[141])))
	NK = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[142])))
	NL = m.Env.PyDict_SetItem(m, av, NJ, NK)
	a = m.M
	if NL < sr {
		gr = sr
		goto u
	}
	st = 0
	su = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[143])))
	NN = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[142])))
	NO = m.Env.PyDict_SetItem(m, av, NM, NN)
	a = m.M
	if NO < st {
		gr = st
		goto u
	}
	k5 = 0
	sv = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[144])))
	NQ = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[102])))
	NR = m.Env.PyDict_SetItem(m, av, NP, NQ)
	a = m.M
	if NR < k5 {
		gr = k5
		goto u
	}
	gG = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[145])))
	NT = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[136])))
	NU = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[44])))
	NV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[146])))
	b1 = Fn5020(m, gG+724896, 2, NS, NT, NU, NV)
	a = m.M
	if b1 == 0 {
		gr = k5
		goto u
	}
	NW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = av
	gH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gH + 1
	if gH == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gH
	if gH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	e0 = Fn5016(m, b0, b+52, -2147483647, sw)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sx {
		goto dI
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sy
	if sy != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
dI:
	sz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sz {
		goto dJ
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sA
	if sA != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dJ:
	k6 = 0
	if e0 == k6 {
		iE = sm
		iF = k6
		goto D
	}
	b2 = Fn5021(m, e0)
	a = m.M
	if b2 == 0 {
		gh = 61
		gi = k6
		gj = e0
		goto w
	}
	sB = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < sB {
		goto dK
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = sC
	if sC != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dK:
	NX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NY = m.G9
	NZ = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[147])))
	if NX != NY {
		goto hP
	}
	N0 = m.Env.PyDict_SetItem(m, c, sD, b2)
	a = m.M
	sE = N0
hQ:
	if 0 <= sE {
		goto hR
	}
	jl = 0
	u = 61
	v = d
	w = e
	x = jl
	y = jl
	z = c
	A = jl
	B = jl
	C = b2
	goto d
hP:
	N1 = m.Env.PyObject_SetItem(m, c, sD, b2)
	a = m.M
	sE = N1
	goto hQ
hR:
	sF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sF {
		goto dL
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sG
	if sG != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dL:
	k7 = 0
	sH = 84
	N2 = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[71])))
	b3 = Fn5014(m, N3)
	a = m.M
	if b3 == k7 {
		iC = sH
		iD = k7
		goto E
	}
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		N = 83
		O = d
		P = e
		Q = 0
		R = k7
		S = c
		T = b3
		goto f
	}
	sI = 0
	sJ = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[144])))
	N5 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[148])))
	N6 = m.Env.PyDict_SetItem(m, bh, N4, N5)
	a = m.M
	if N6 < sI {
		goto cl
	}
	gI = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[149])))
	N8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[136])))
	N9 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[44])))
	Oa = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[150])))
	b4 = Fn5020(m, gI+724912, 2, N7, N8, N9, Oa)
	a = m.M
	if b4 == 0 {
		goto cl
	}
	Ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = bh
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ + 1
	if gJ == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ
	if gJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	sK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	e1 = Fn5016(m, b3, b+52, -2147483647, sK)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sL {
		goto dM
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sM
	if sM != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dM:
	sN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sN {
		goto dN
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = sO
	if sO != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dN:
	k8 = 0
	if e1 == k8 {
		iE = sH
		iF = k8
		goto D
	}
	b5 = Fn5021(m, e1)
	a = m.M
	if b5 == 0 {
		HK = 83
		HL = k8
		HM = e1
		goto cn
	}
	sP = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < sP {
		goto dO
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = sQ
	if sQ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dO:
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Od = m.G9
	Oe = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[151])))
	if Oc != Od {
		goto hS
	}
	Of = m.Env.PyDict_SetItem(m, c, sR, b5)
	a = m.M
	sS = Of
hT:
	if 0 <= sS {
		goto hU
	}
	sT = 0
	N = 83
	O = d
	P = e
	Q = sT
	R = sT
	S = c
	T = b5
	goto f
hS:
	Og = m.Env.PyObject_SetItem(m, c, sR, b5)
	a = m.M
	sS = Og
	goto hT
hU:
	sU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sU {
		goto dP
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sV
	if sV != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dP:
	k9 = 0
	sW = 94
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[71])))
	b6 = Fn5014(m, Oi)
	a = m.M
	if b6 == k9 {
		iC = sW
		iD = k9
		goto E
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		HG = 93
		HH = k9
		HI = b6
		goto co
	}
	sX = 0
	sY = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[144])))
	Ok = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[152])))
	Ol = m.Env.PyDict_SetItem(m, bi, Oj, Ok)
	a = m.M
	if Ol < sX {
		goto cp
	}
	gK = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[153])))
	On = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[136])))
	Oo = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[44])))
	Op = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[154])))
	b7 = Fn5020(m, gK+724928, 2, Om, On, Oo, Op)
	a = m.M
	if b7 == 0 {
		goto cp
	}
	Oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bi
	gL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gL + 1
	if gL == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aT:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	e2 = Fn5016(m, b6, b+52, -2147483647, sZ)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < s0 {
		goto dQ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = s1
	if s1 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dQ:
	s2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < s2 {
		goto dR
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = s3
	if s3 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dR:
	la = 0
	if e2 == la {
		iE = sW
		iF = la
		goto D
	}
	b8 = Fn5021(m, e2)
	a = m.M
	if b8 == 0 {
		N = 93
		O = d
		P = e
		Q = 0
		R = la
		S = c
		T = e2
		goto f
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < s4 {
		goto dS
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = s5
	if s5 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dS:
	Or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Os = m.G9
	Ot = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[155])))
	if Or != Os {
		goto hV
	}
	Ou = m.Env.PyDict_SetItem(m, c, s6, b8)
	a = m.M
	s7 = Ou
hW:
	if 0 <= s7 {
		goto hX
	}
	lb = 0
	D = 93
	E = d
	F = e
	G = lb
	H = lb
	I = c
	J = lb
	K = b8
	goto e
hV:
	Ov = m.Env.PyObject_SetItem(m, c, s6, b8)
	a = m.M
	s7 = Ov
	goto hW
hX:
	s8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < s8 {
		goto dT
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = s9
	if s9 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dT:
	lc = 0
	ta = 103
	Ow = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[71])))
	b9 = Fn5014(m, Ox)
	a = m.M
	if b9 == lc {
		iC = ta
		iD = lc
		goto E
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		ny = 102
		nz = lc
		nA = b9
		goto ar
	}
	tb = 0
	tc = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[144])))
	Oz = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[156])))
	OA = m.Env.PyDict_SetItem(m, bj, Oy, Oz)
	a = m.M
	if OA < tb {
		goto cq
	}
	gM = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[157])))
	OC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[136])))
	OD = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[44])))
	OE = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[158])))
	ca = Fn5020(m, gM+724944, 2, OB, OC, OD, OE)
	a = m.M
	if ca == 0 {
		goto cq
	}
	OF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = bj
	gN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN + 1
	if gN == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aU:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = td
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	e3 = Fn5016(m, b9, b+52, -2147483647, td)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < te {
		goto dU
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = tf
	if tf != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dU:
	tg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tg {
		goto dV
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = th
	if th != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dV:
	ld = 0
	if e3 == ld {
		iE = ta
		iF = ld
		goto D
	}
	cb = Fn5021(m, e3)
	a = m.M
	if cb == 0 {
		HG = 102
		HH = ld
		HI = e3
		goto co
	}
	ti = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ti {
		goto dW
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = tj
	if tj != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
dW:
	OG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OH = m.G9
	OI = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[159])))
	if OG != OH {
		goto hY
	}
	OJ = m.Env.PyDict_SetItem(m, c, tk, cb)
	a = m.M
	tl = OJ
hZ:
	if 0 <= tl {
		goto h0
	}
	e4 = 0
	j = 102
	i = d
	k = e
	l = e4
	n = e4
	o = c
	p = e4
	q = e4
	r = e4
	s = cb
	t = e4
	goto b
hY:
	OK = m.Env.PyObject_SetItem(m, c, tk, cb)
	a = m.M
	tl = OK
	goto hZ
h0:
	tm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tm {
		goto dX
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = tn
	if tn != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dX:
	le = 0
	to = 108
	OL = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[71])))
	cc = Fn5014(m, OM)
	a = m.M
	if cc == le {
		iC = to
		iD = le
		goto E
	}
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		gh = 107
		gi = le
		gj = cc
		goto w
	}
	tp = 0
	tq = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[144])))
	OO = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[160])))
	OP = m.Env.PyDict_SetItem(m, bk, ON, OO)
	a = m.M
	if OP < tp {
		goto cr
	}
	gO = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[161])))
	OR = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[136])))
	OS = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[44])))
	OT = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[162])))
	cd = Fn5020(m, gO+724960, 10, OQ, OR, OS, OT)
	a = m.M
	if cd == 0 {
		goto cr
	}
	OU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bk
	gP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gP + 1
	if gP == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aV:
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	e5 = Fn5016(m, cc, b+52, -2147483647, tr)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ts {
		goto dY
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tt
	if tt != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dY:
	tu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tu {
		goto dZ
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tv
	if tv != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dZ:
	lf = 0
	if e5 == lf {
		iE = to
		iF = lf
		goto D
	}
	ce = Fn5021(m, e5)
	a = m.M
	if ce == 0 {
		ny = 107
		nz = lf
		nA = e5
		goto ar
	}
	tw = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < tw {
		goto d0
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = tx
	if tx != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
d0:
	OV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OW = m.G9
	OX = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[163])))
	if OV != OW {
		goto h1
	}
	OY = m.Env.PyDict_SetItem(m, c, ty, ce)
	a = m.M
	tz = OY
h2:
	if 0 <= tz {
		goto h3
	}
	e6 = 0
	j = 107
	i = d
	k = e
	l = e6
	n = e6
	o = c
	p = e6
	q = e6
	r = e6
	s = e6
	t = ce
	goto b
h1:
	OZ = m.Env.PyObject_SetItem(m, c, ty, ce)
	a = m.M
	tz = OZ
	goto h2
h3:
	tA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < tA {
		goto d1
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = tB
	if tB != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
d1:
	gQ = 117
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		HU = gQ
		HV = 0
		goto ck
	}
	lg = 0
	tC = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[144])))
	O1 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[160])))
	O2 = m.Env.PyDict_SetItem(m, aT, O0, O1)
	a = m.M
	if O2 < lg {
		gh = gQ
		gi = lg
		gj = aT
		goto w
	}
	gR = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[164])))
	O4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[136])))
	O5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[44])))
	O6 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[165])))
	bl = Fn5020(m, gR+724976, 10, O3, O4, O5, O6)
	a = m.M
	if bl == 0 {
		gh = gQ
		gi = lg
		gj = aT
		goto w
	}
	O7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aT
	gS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gS {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gS + 1
	if gS == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gS
	if gS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	cf = Fn5021(m, bl)
	a = m.M
	if cf == 0 {
		HA = gQ
		HB = bl
		goto cs
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < tD {
		goto d2
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = tE
	if tE != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
d2:
	O8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O9 = m.G9
	Pa = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[166])))
	if O8 != O9 {
		goto h4
	}
	Pb = m.Env.PyDict_SetItem(m, c, tF, cf)
	a = m.M
	tG = Pb
h5:
	if 0 <= tG {
		goto h6
	}
	e7 = 0
	j = gQ
	i = d
	k = e
	l = e7
	n = e7
	o = c
	p = e7
	q = e7
	r = e7
	s = e7
	t = cf
	goto b
h4:
	Pc = m.Env.PyObject_SetItem(m, c, tF, cf)
	a = m.M
	tG = Pc
	goto h5
h6:
	tH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < tH {
		goto d3
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = tI
	if tI != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
d3:
	gT = 129
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		tJ = 0
		V = gT
		W = d
		X = e
		Y = tJ
		Z = tJ
		aa = c
		goto g
	}
	lh = 0
	tK = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[144])))
	Pe = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[160])))
	Pf = m.Env.PyDict_SetItem(m, aU, Pd, Pe)
	a = m.M
	if Pf < lh {
		gh = gT
		gi = lh
		gj = aU
		goto w
	}
	gU = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[167])))
	Ph = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[136])))
	Pi = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[44])))
	Pj = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[168])))
	bm = Fn5020(m, gU+724992, 10, Pg, Ph, Pi, Pj)
	a = m.M
	if bm == 0 {
		gh = gT
		gi = lh
		gj = aU
		goto w
	}
	Pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = aU
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gV + 1
	if gV == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gV
	if gV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aX:
	cg = Fn5021(m, bm)
	a = m.M
	if cg == 0 {
		HA = gT
		HB = bm
		goto cs
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tL {
		goto d4
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tM
	if tM != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
d4:
	Pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pm = m.G9
	Pn = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[169])))
	if Pl != Pm {
		goto h7
	}
	Po = m.Env.PyDict_SetItem(m, c, tN, cg)
	a = m.M
	tO = Po
h8:
	if 0 <= tO {
		goto h9
	}
	e8 = 0
	j = gT
	i = d
	k = e
	l = e8
	n = e8
	o = c
	p = e8
	q = e8
	r = e8
	s = e8
	t = cg
	goto b
h7:
	Pp = m.Env.PyObject_SetItem(m, c, tN, cg)
	a = m.M
	tO = Pp
	goto h8
h9:
	tP = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < tP {
		goto d5
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = tQ
	if tQ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
d5:
	li = 0
	tR = 142
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[71])))
	ch = Fn5014(m, Pr)
	a = m.M
	if ch == li {
		iC = tR
		iD = li
		goto E
	}
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		HK = 141
		HL = li
		HM = ch
		goto cn
	}
	tS = 0
	tT = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[170])))
	Pt = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[152])))
	Pu = m.Env.PyDict_SetItem(m, aV, Ps, Pt)
	a = m.M
	if Pu < tS {
		nt = tS
		goto at
	}
	lj = 0
	tU = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[144])))
	Pw = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[160])))
	Px = m.Env.PyDict_SetItem(m, aV, Pv, Pw)
	a = m.M
	if Px < lj {
		nt = lj
		goto at
	}
	gW = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[171])))
	Pz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[136])))
	PA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
	PB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[172])))
	ci = Fn5020(m, gW+725008, 10, Py, Pz, PA, PB)
	a = m.M
	if ci == 0 {
		nt = lj
		goto at
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = aV
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gX + 1
	if gX == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gX
	if gX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aY:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	e9 = Fn5016(m, ch, b+52, -2147483647, tV)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tW {
		goto d6
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tX
	if tX != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
d6:
	tY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < tY {
		goto d7
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = tZ
	if tZ != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
d7:
	lk = 0
	if e9 == lk {
		bH = tR
		bI = lk
		goto o
	}
	cj = Fn5021(m, e9)
	a = m.M
	if cj == 0 {
		jQ = 141
		jR = lk
		jS = e9
		goto U
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < t0 {
		goto d8
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = t1
	if t1 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
d8:
	PD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PE = m.G9
	PF = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[173])))
	if PD != PE {
		goto ia
	}
	PG = m.Env.PyDict_SetItem(m, c, t2, cj)
	a = m.M
	t3 = PG
ib:
	if 0 <= t3 {
		goto ic
	}
	jm = 0
	u = 141
	v = d
	w = e
	x = jm
	y = jm
	z = c
	A = jm
	B = jm
	C = cj
	goto d
ia:
	PH = m.Env.PyObject_SetItem(m, c, t2, cj)
	a = m.M
	t3 = PH
	goto ib
ic:
	t4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < t4 {
		goto d9
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = t5
	if t5 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
d9:
	ll = 0
	t6 = 151
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[71])))
	aW = Fn5014(m, PJ)
	a = m.M
	if aW == ll {
		Hr = t6
		Hs = ll
		goto cu
	}
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d0 = 150
		d1 = aW
		d2 = ll
		goto r
	}
	t7 = 0
	t8 = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[174])))
	PL = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[152])))
	PM = m.Env.PyDict_SetItem(m, aw, PK, PL)
	a = m.M
	if PM < t7 {
		jP = t7
		goto V
	}
	t9 = 0
	ua = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[175])))
	PO = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[176])))
	PP = m.Env.PyDict_SetItem(m, aw, PN, PO)
	a = m.M
	if PP < t9 {
		jP = t9
		goto V
	}
	lm = 0
	ub = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[144])))
	PR = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[109])))
	PS = m.Env.PyDict_SetItem(m, aw, PQ, PR)
	a = m.M
	if PS < lm {
		jP = lm
		goto V
	}
	gY = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[177])))
	PU = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[136])))
	PV = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[44])))
	PW = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[178])))
	ax = Fn5020(m, gY+725024, 2, PT, PU, PV, PW)
	a = m.M
	if ax == 0 {
		jP = lm
		goto V
	}
	PX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	ln = 0
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[179])))
	uc = m.Env.PyObject_CallObject(m, PZ, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = uc
	if uc == 0 {
		Hk = 150
		goto cw
	}
	P0 = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[68])))
	bn = Fn5014(m, P1)
	a = m.M
	if bn == 0 {
		Hk = 153
		goto cw
	}
	P2 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[180])))
	P3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(P3)+72))
	if ue == 0 {
		goto id
	}
	P4 = m.T0[ue].(func(*base.Module, int32, int32) int32)(m, bn, ud)
	a = m.M
	lo = P4
ie:
	if lo != 0 {
		goto ig
	}
	uf = 0
	j = 153
	i = d
	k = e
	l = uf
	n = bn
	o = c
	p = aW
	q = ax
	r = ln
	s = aw
	t = uf
	goto b
id:
	P5 = m.Env.PyObject_GetAttr(m, bn, ud)
	a = m.M
	lo = P5
	goto ie
ig:
	ug = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ug {
		goto ea
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = uh
	if uh != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aw
	P6 = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	*(*int32)(unsafe.Add(a, uint32(P6)+8)) = lo
	P7 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ax)+72)) = P7 + 3107
	gZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gZ + 1
	if gZ == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gZ
	if gZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aZ:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ui
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	fa = Fn5016(m, aW, b+52, -2147483647, ui)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uj {
		goto eb
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uk
	if uk != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
eb:
	ul = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ul {
		goto ec
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = um
	if um != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ec:
	lp = 0
	if fa == lp {
		bH = t6
		bI = lp
		goto o
	}
	ck = Fn5021(m, fa)
	a = m.M
	if ck == 0 {
		jM = 150
		jN = lp
		jO = fa
		goto W
	}
	un = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < un {
		goto ed
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = uo
	if uo != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
ed:
	P8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P9 = m.G9
	Qa = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[181])))
	if P8 != P9 {
		goto ih
	}
	Qb = m.Env.PyDict_SetItem(m, c, up, ck)
	a = m.M
	uq = Qb
ii:
	if 0 <= uq {
		goto ij
	}
	ur = 0
	N = 150
	O = d
	P = e
	Q = ur
	R = ur
	S = c
	T = ck
	goto f
ih:
	Qc = m.Env.PyObject_SetItem(m, c, up, ck)
	a = m.M
	uq = Qc
	goto ii
ij:
	us = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < us {
		goto ee
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ut
	if ut != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ee:
	lq = 0
	uu = 158
	Qd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[71])))
	cl = Fn5014(m, Qe)
	a = m.M
	if cl == lq {
		bF = uu
		bG = lq
		goto p
	}
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		Hc = lq
		Hd = cl
		goto cy
	}
	uv = 0
	uw = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[144])))
	Qg = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[152])))
	Qh = m.Env.PyDict_SetItem(m, bo, Qf, Qg)
	a = m.M
	if Qh < uv {
		goto cz
	}
	g0 = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[182])))
	Qj = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[136])))
	Qk = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
	Ql = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[183])))
	cm = Fn5020(m, g0+725040, 2, Qi, Qj, Qk, Ql)
	a = m.M
	if cm == 0 {
		goto cz
	}
	Qm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = bo
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g1 + 1
	if g1 == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g1
	if g1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a0:
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ux
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	fb = Fn5016(m, cl, b+52, -2147483647, ux)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uy {
		goto ef
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = uz
	if uz != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ef:
	uA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < uA {
		goto eg
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = uB
	if uB != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
eg:
	lr = 0
	if fb == lr {
		dY = uu
		dZ = lr
		goto s
	}
	cn = Fn5021(m, fb)
	a = m.M
	if cn == 0 {
		Hc = fb
		Hd = lr
		goto cy
	}
	uC = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < uC {
		goto eh
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = uD
	if uD != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eh:
	Qn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qo = m.G9
	Qp = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[184])))
	if Qn != Qo {
		goto ik
	}
	Qq = m.Env.PyDict_SetItem(m, c, uE, cn)
	a = m.M
	uF = Qq
il:
	if 0 <= uF {
		goto im
	}
	ls = 0
	D = 157
	E = d
	F = e
	G = ls
	H = ls
	I = c
	J = ls
	K = cn
	goto e
ik:
	Qr = m.Env.PyObject_SetItem(m, c, uE, cn)
	a = m.M
	uF = Qr
	goto il
im:
	uG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < uG {
		goto ei
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = uH
	if uH != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ei:
	lt = 0
	uI = 172
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[71])))
	co = Fn5014(m, Qt)
	a = m.M
	if co == lt {
		bF = uI
		bG = lt
		goto p
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		GY = 171
		GZ = lt
		G4 = co
		goto cA
	}
	uJ = 0
	uK = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[144])))
	Qv = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[125])))
	Qw = m.Env.PyDict_SetItem(m, bp, Qu, Qv)
	a = m.M
	if Qw < uJ {
		goto cB
	}
	g2 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[185])))
	Qy = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[136])))
	Qz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[44])))
	QA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[186])))
	cp = Fn5020(m, g2+725056, 2, Qx, Qy, Qz, QA)
	a = m.M
	if cp == 0 {
		goto cB
	}
	QB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = bp
	g3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g3 + 1
	if g3 == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g3
	if g3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a1:
	uL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	fc = Fn5016(m, co, b+52, -2147483647, uL)
	a = m.M
	uM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uM {
		goto ej
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uN
	if uN != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ej:
	uO = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < uO {
		goto ek
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = uP
	if uP != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ek:
	lu = 0
	if fc == lu {
		bH = uI
		bI = lu
		goto o
	}
	cq = Fn5021(m, fc)
	a = m.M
	if cq == 0 {
		d0 = 171
		d1 = lu
		d2 = fc
		goto r
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < uQ {
		goto el
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = uR
	if uR != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
el:
	QC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QD = m.G9
	QE = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[187])))
	if QC != QD {
		goto in
	}
	QF = m.Env.PyDict_SetItem(m, c, uS, cq)
	a = m.M
	uT = QF
io:
	if 0 <= uT {
		goto ip
	}
	fd = 0
	j = 171
	i = d
	k = e
	l = fd
	n = fd
	o = c
	p = fd
	q = fd
	r = fd
	s = cq
	t = fd
	goto b
in:
	QG = m.Env.PyObject_SetItem(m, c, uS, cq)
	a = m.M
	uT = QG
	goto io
ip:
	uU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uU {
		goto em
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = uV
	if uV != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
em:
	lv = 0
	uW = 177
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[71])))
	cr = Fn5014(m, QI)
	a = m.M
	if cr == lv {
		bF = uW
		bG = lv
		goto p
	}
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		jQ = 176
		jR = lv
		jS = cr
		goto U
	}
	uX = 0
	uY = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[144])))
	QK = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[104])))
	QL = m.Env.PyDict_SetItem(m, bq, QJ, QK)
	a = m.M
	if QL < uX {
		goto cC
	}
	g4 = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[188])))
	QN = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[136])))
	QO = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[44])))
	QP = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[189])))
	cs = Fn5020(m, g4+725072, 2, QM, QN, QO, QP)
	a = m.M
	if cs == 0 {
		goto cC
	}
	QQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bq
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5 + 1
	if g5 == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5
	if g5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	uZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	fe = Fn5016(m, cr, b+52, -2147483647, uZ)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < u0 {
		goto en
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = u1
	if u1 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
en:
	u2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < u2 {
		goto eo
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = u3
	if u3 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
eo:
	lw = 0
	if fe == lw {
		bH = uW
		bI = lw
		goto o
	}
	ct = Fn5021(m, fe)
	a = m.M
	if ct == 0 {
		GY = 176
		GZ = lw
		G4 = fe
		goto cA
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < u4 {
		goto ep
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = u5
	if u5 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
ep:
	QR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QS = m.G9
	QT = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[190])))
	if QR != QS {
		goto iq
	}
	QU = m.Env.PyDict_SetItem(m, c, u6, ct)
	a = m.M
	u7 = QU
ir:
	if 0 <= u7 {
		goto is
	}
	ff = 0
	j = 176
	i = d
	k = e
	l = ff
	n = ff
	o = c
	p = ff
	q = ff
	r = ff
	s = ff
	t = ct
	goto b
iq:
	QV = m.Env.PyObject_SetItem(m, c, u6, ct)
	a = m.M
	u7 = QV
	goto ir
is:
	u8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < u8 {
		goto eq
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = u9
	if u9 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eq:
	lx = 0
	va = 182
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[71])))
	cu = Fn5014(m, QX)
	a = m.M
	if cu == lx {
		bF = va
		bG = lx
		goto p
	}
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		jM = 181
		jN = lx
		jO = cu
		goto W
	}
	vb = 0
	vc = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[191])))
	QZ = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[176])))
	Q0 = m.Env.PyDict_SetItem(m, aX, QY, QZ)
	a = m.M
	if Q0 < vb {
		np = vb
		goto au
	}
	ly = 0
	vd = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[144])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[105])))
	Q3 = m.Env.PyDict_SetItem(m, aX, Q1, Q2)
	a = m.M
	if Q3 < ly {
		np = ly
		goto au
	}
	g6 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[192])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[136])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[44])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[193])))
	cv = Fn5020(m, g6+725088, 2, Q4, Q5, Q6, Q7)
	a = m.M
	if cv == 0 {
		np = ly
		goto au
	}
	Q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = aX
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = g7 + 1
	if g7 == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = g7
	if g7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a3:
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ve
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	fg = Fn5016(m, cu, b+52, -2147483647, ve)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < vf {
		goto er
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = vg
	if vg != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
er:
	vh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < vh {
		goto es
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = vi
	if vi != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
es:
	lz = 0
	if fg == lz {
		bH = va
		bI = lz
		goto o
	}
	cw = Fn5021(m, fg)
	a = m.M
	if cw == 0 {
		jQ = 181
		jR = lz
		jS = fg
		goto U
	}
	vj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vj {
		goto et
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = vk
	if vk != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
et:
	Q9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ra = m.G9
	Rb = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[194])))
	if Q9 != Ra {
		goto it
	}
	Rc = m.Env.PyDict_SetItem(m, c, vl, cw)
	a = m.M
	vm = Rc
iu:
	if 0 <= vm {
		goto iv
	}
	jn = 0
	u = 181
	v = d
	w = e
	x = jn
	y = jn
	z = c
	A = jn
	B = jn
	C = cw
	goto d
it:
	Rd = m.Env.PyObject_SetItem(m, c, vl, cw)
	a = m.M
	vm = Rd
	goto iu
iv:
	vn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < vn {
		goto eu
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = vo
	if vo != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
eu:
	lA = 0
	vp = 187
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[71])))
	br = Fn5014(m, Rf)
	a = m.M
	if br == lA {
		Hr = vp
		Hs = lA
		goto cu
	}
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		d0 = 186
		d1 = br
		d2 = lA
		goto r
	}
	vq = 0
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[195])))
	Ri = m.G5
	Rj = m.Env.PyDict_SetItem(m, aB, Rh, Ri)
	a = m.M
	if Rj < vq {
		no = vq
		goto av
	}
	lB = 0
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[191])))
	Rm = m.G30
	Rn = m.Env.PyDict_SetItem(m, aB, Rl, Rm)
	a = m.M
	if Rn < lB {
		no = lB
		goto av
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		no = lB
		goto av
	}
	vr = 0
	vs = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[196])))
	Rp = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[197])))
	Rq = m.Env.PyDict_SetItem(m, ay, Ro, Rp)
	a = m.M
	if Rq < vr {
		iw = vr
		goto G
	}
	vt = 0
	vu = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[195])))
	Rs = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[198])))
	Rt = m.Env.PyDict_SetItem(m, ay, Rr, Rs)
	a = m.M
	if Rt < vt {
		iw = vt
		goto G
	}
	vv = 0
	vw = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[191])))
	Rv = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[176])))
	Rw = m.Env.PyDict_SetItem(m, ay, Ru, Rv)
	a = m.M
	if Rw < vv {
		iw = vv
		goto G
	}
	lC = 0
	vx = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[144])))
	Ry = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[106])))
	Rz = m.Env.PyDict_SetItem(m, ay, Rx, Ry)
	a = m.M
	if Rz < lC {
		iw = lC
		goto G
	}
	g8 = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[199])))
	RB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[136])))
	RC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[44])))
	RD = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[200])))
	bs = Fn5020(m, g8+725104, 2, RA, RB, RC, RD)
	a = m.M
	if bs == 0 {
		iw = lC
		goto G
	}
	RE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+68)) = aB
	vy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vy {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = vy + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = ay
	vz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vz {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = vz + 1
ix:
	vA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vA {
		goto ev
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vB
	if vB != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ev:
	vC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vC {
		goto ew
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = vD
	if vD != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ew:
	vE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	fh = Fn5016(m, br, b+52, -2147483647, vE)
	a = m.M
	vF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < vF {
		goto ex
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = vG
	if vG != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ex:
	vH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < vH {
		goto ey
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = vI
	if vI != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ey:
	lD = 0
	if fh == lD {
		bH = vp
		bI = lD
		goto o
	}
	cx = Fn5021(m, fh)
	a = m.M
	if cx == 0 {
		jM = 186
		jN = lD
		jO = fh
		goto W
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < vJ {
		goto ez
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = vK
	if vK != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
ez:
	RF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RG = m.G9
	RH = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[201])))
	if RF != RG {
		goto iy
	}
	RI = m.Env.PyDict_SetItem(m, c, vL, cx)
	a = m.M
	vM = RI
iz:
	if 0 <= vM {
		goto iA
	}
	vN = 0
	N = 186
	O = d
	P = e
	Q = vN
	R = vN
	S = c
	T = cx
	goto f
iy:
	RJ = m.Env.PyObject_SetItem(m, c, vL, cx)
	a = m.M
	vM = RJ
	goto iz
iA:
	vO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vO {
		goto eA
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vP
	if vP != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
eA:
	lE = 0
	vQ = 198
	RK = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[71])))
	cy = Fn5014(m, RL)
	a = m.M
	if cy == lE {
		bF = vQ
		bG = lE
		goto p
	}
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		N = 197
		O = d
		P = e
		Q = cy
		R = 0
		S = c
		T = lE
		goto f
	}
	vR = 0
	vS = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[202])))
	RN = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[152])))
	RO = m.Env.PyDict_SetItem(m, aY, RM, RN)
	a = m.M
	if RO < vR {
		nm = vR
		goto aw
	}
	lF = 0
	vT = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[144])))
	RQ = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[103])))
	RR = m.Env.PyDict_SetItem(m, aY, RP, RQ)
	a = m.M
	if RR < lF {
		nm = lF
		goto aw
	}
	g9 = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[203])))
	RT = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[136])))
	RU = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[44])))
	RV = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[204])))
	cz = Fn5020(m, g9+725120, 2, RS, RT, RU, RV)
	a = m.M
	if cz == 0 {
		nm = lF
		goto aw
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = aY
	ha = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ha {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha + 1
	if ha == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a4:
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	fi = Fn5016(m, cy, b+52, -2147483647, vU)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vV {
		goto eB
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vW
	if vW != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
eB:
	vX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vX {
		goto eC
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vY
	if vY != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
eC:
	lG = 0
	if fi == lG {
		dY = vQ
		dZ = lG
		goto s
	}
	cA = Fn5021(m, fi)
	a = m.M
	if cA == 0 {
		d0 = 197
		d1 = fi
		d2 = lG
		goto r
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < vZ {
		goto eD
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = v0
	if v0 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
eD:
	RX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RY = m.G9
	RZ = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[205])))
	if RX != RY {
		goto iB
	}
	R0 = m.Env.PyDict_SetItem(m, c, v1, cA)
	a = m.M
	v2 = R0
iC:
	if 0 <= v2 {
		goto iD
	}
	V = 197
	W = d
	X = e
	Y = cA
	Z = 0
	aa = c
	goto g
iB:
	R1 = m.Env.PyObject_SetItem(m, c, v1, cA)
	a = m.M
	v2 = R1
	goto iC
iD:
	v3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < v3 {
		goto eE
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = v4
	if v4 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
eE:
	lH = 0
	v5 = 203
	R2 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[71])))
	cB = Fn5014(m, R3)
	a = m.M
	if cB == lH {
		bF = v5
		bG = lH
		goto p
	}
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		d0 = 202
		d1 = lH
		d2 = cB
		goto r
	}
	v6 = 0
	v7 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[137])))
	R5 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[206])))
	R6 = m.Env.PyDict_SetItem(m, az, R4, R5)
	a = m.M
	if R6 < v6 {
		gg = v6
		goto x
	}
	v8 = 0
	v9 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[139])))
	R8 = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[140])))
	R9 = m.Env.PyDict_SetItem(m, az, R7, R8)
	a = m.M
	if R9 < v8 {
		gg = v8
		goto x
	}
	wa = 0
	wb = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[207])))
	Sb = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[176])))
	Sc = m.Env.PyDict_SetItem(m, az, Sa, Sb)
	a = m.M
	if Sc < wa {
		gg = wa
		goto x
	}
	wc = 0
	wd = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[208])))
	Se = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[209])))
	Sf = m.Env.PyDict_SetItem(m, az, Sd, Se)
	a = m.M
	if Sf < wc {
		gg = wc
		goto x
	}
	lI = 0
	we = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[144])))
	Sh = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[102])))
	Si = m.Env.PyDict_SetItem(m, az, Sg, Sh)
	a = m.M
	if Si < lI {
		gg = lI
		goto x
	}
	hb = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[210])))
	Sk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[136])))
	Sl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[44])))
	Sm = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[211])))
	bt = Fn5020(m, hb+725136, 10, Sj, Sk, Sl, Sm)
	a = m.M
	if bt == 0 {
		gg = lI
		goto x
	}
	Sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	So = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = lJ
	wf = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < wf {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = wf + 1
iE:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = az
	hc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = hc + 1
	if hc == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = hc
	if hc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	fj = Fn5016(m, cB, b+52, -2147483647, wg)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < wh {
		goto eF
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = wi
	if wi != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
eF:
	wj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < wj {
		goto eG
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wk
	if wk != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
eG:
	lK = 0
	if fj == lK {
		bH = v5
		bI = lK
		goto o
	}
	cC = Fn5021(m, fj)
	a = m.M
	if cC == 0 {
		N = 202
		O = d
		P = e
		Q = fj
		R = 0
		S = c
		T = lK
		goto f
	}
	wl = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < wl {
		goto eH
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = wm
	if wm != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
eH:
	Sp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sq = m.G9
	Sr = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[213])))
	if Sp != Sq {
		goto iF
	}
	Ss = m.Env.PyDict_SetItem(m, c, wn, cC)
	a = m.M
	wo = Ss
iG:
	if 0 <= wo {
		goto iH
	}
	lL = 0
	D = 202
	E = d
	F = e
	G = lL
	H = lL
	I = c
	J = lL
	K = cC
	goto e
iF:
	St = m.Env.PyObject_SetItem(m, c, wn, cC)
	a = m.M
	wo = St
	goto iG
iH:
	wp = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < wp {
		goto eI
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = wq
	if wq != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
eI:
	lM = 0
	wr = 214
	Su = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[71])))
	cD = Fn5014(m, Sv)
	a = m.M
	if cD == lM {
		bF = wr
		bG = lM
		goto p
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		jQ = 213
		jR = lM
		jS = cD
		goto U
	}
	ws = 0
	wt = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[144])))
	Sx = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[160])))
	Sy = m.Env.PyDict_SetItem(m, bu, Sw, Sx)
	a = m.M
	if Sy < ws {
		goto cD
	}
	hd = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[214])))
	SA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[136])))
	SB = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[44])))
	SC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[215])))
	cE = Fn5020(m, hd+725152, 2, Sz, SA, SB, SC)
	a = m.M
	if cE == 0 {
		goto cD
	}
	SD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = bu
	he = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < he {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = he + 1
	if he == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a6:
	wu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	fk = Fn5016(m, cD, b+52, -2147483647, wu)
	a = m.M
	wv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < wv {
		goto eJ
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ww
	if ww != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
eJ:
	wx = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < wx {
		goto eK
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = wy
	if wy != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
eK:
	lN = 0
	if fk == lN {
		bH = wr
		bI = lN
		goto o
	}
	cF = Fn5021(m, fk)
	a = m.M
	if cF == 0 {
		d0 = 213
		d1 = lN
		d2 = fk
		goto r
	}
	wz = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < wz {
		goto eL
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = wA
	if wA != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
eL:
	SE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SF = m.G9
	SG = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[216])))
	if SE != SF {
		goto iI
	}
	SH = m.Env.PyDict_SetItem(m, c, wB, cF)
	a = m.M
	wC = SH
iJ:
	if 0 <= wC {
		goto iK
	}
	fl = 0
	j = 213
	i = d
	k = e
	l = fl
	n = fl
	o = c
	p = fl
	q = fl
	r = fl
	s = fl
	t = cF
	goto b
iI:
	SI = m.Env.PyObject_SetItem(m, c, wB, cF)
	a = m.M
	wC = SI
	goto iJ
iK:
	wD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < wD {
		goto eM
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = wE
	if wE != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
eM:
	lO = 0
	wF = 219
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[71])))
	cG = Fn5014(m, SK)
	a = m.M
	if cG == lO {
		bF = wF
		bG = lO
		goto p
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		jM = 218
		jN = lO
		jO = cG
		goto W
	}
	wG = 0
	wH = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[137])))
	SM = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[217])))
	SN = m.Env.PyDict_SetItem(m, aC, SL, SM)
	a = m.M
	if SN < wG {
		iv = wG
		goto H
	}
	wI = 0
	wJ = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[139])))
	SP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[140])))
	SQ = m.Env.PyDict_SetItem(m, aC, SO, SP)
	a = m.M
	if SQ < wI {
		iv = wI
		goto H
	}
	wK = 0
	wL = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[218])))
	SS = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[148])))
	ST = m.Env.PyDict_SetItem(m, aC, SR, SS)
	a = m.M
	if ST < wK {
		iv = wK
		goto H
	}
	lP = 0
	wM = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[144])))
	SV = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[131])))
	SW = m.Env.PyDict_SetItem(m, aC, SU, SV)
	a = m.M
	if SW < lP {
		iv = lP
		goto H
	}
	hf = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[219])))
	SY = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[136])))
	SZ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[44])))
	S0 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[220])))
	cH = Fn5020(m, hf+725168, 2, SX, SY, SZ, S0)
	a = m.M
	if cH == 0 {
		iv = lP
		goto H
	}
	S1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = aC
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg + 1
	if hg == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wN
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	fm = Fn5016(m, cG, b+52, -2147483647, wN)
	a = m.M
	wO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < wO {
		goto eN
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = wP
	if wP != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eN:
	wQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wQ {
		goto eO
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = wR
	if wR != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eO:
	lQ = 0
	if fm == lQ {
		dY = wF
		dZ = lQ
		goto s
	}
	cI = Fn5021(m, fm)
	a = m.M
	if cI == 0 {
		wS = 0
		ix = 218
		iy = wS
		iz = wS
		iA = lQ
		iB = fm
		goto F
	}
	wT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < wT {
		goto eP
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = wU
	if wU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
eP:
	S2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S3 = m.G9
	S4 = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[221])))
	if S2 != S3 {
		goto iL
	}
	S5 = m.Env.PyDict_SetItem(m, c, wV, cI)
	a = m.M
	wW = S5
iM:
	if 0 <= wW {
		goto iN
	}
	jo = 0
	u = 218
	v = d
	w = e
	x = jo
	y = jo
	z = c
	A = jo
	B = jo
	C = cI
	goto d
iL:
	S6 = m.Env.PyObject_SetItem(m, c, wV, cI)
	a = m.M
	wW = S6
	goto iM
iN:
	wX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < wX {
		goto eQ
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = wY
	if wY != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eQ:
	lR = 0
	wZ = 229
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[71])))
	cJ = Fn5014(m, S8)
	a = m.M
	if cJ == lR {
		it = wZ
		iu = lR
		goto I
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		w0 = 0
		D = 228
		E = d
		F = e
		G = w0
		H = w0
		I = c
		J = cJ
		K = lR
		goto e
	}
	w1 = 0
	w2 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[137])))
	Ta = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[206])))
	Tb = m.Env.PyDict_SetItem(m, aD, S9, Ta)
	a = m.M
	if Tb < w1 {
		is = w1
		goto J
	}
	w3 = 0
	w4 = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[139])))
	Td = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[140])))
	Te = m.Env.PyDict_SetItem(m, aD, Tc, Td)
	a = m.M
	if Te < w3 {
		is = w3
		goto J
	}
	w5 = 0
	w6 = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[218])))
	Tg = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[148])))
	Th = m.Env.PyDict_SetItem(m, aD, Tf, Tg)
	a = m.M
	if Th < w5 {
		is = w5
		goto J
	}
	lS = 0
	w7 = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[144])))
	Tj = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[102])))
	Tk = m.Env.PyDict_SetItem(m, aD, Ti, Tj)
	a = m.M
	if Tk < lS {
		is = lS
		goto J
	}
	hh = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[222])))
	Tm = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[136])))
	Tn = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[44])))
	To = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[223])))
	cK = Fn5020(m, hh+725184, 2, Tl, Tm, Tn, To)
	a = m.M
	if cK == 0 {
		is = lS
		goto J
	}
	Tp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = aD
	hi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hi {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hi + 1
	if hi == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hi
	if hi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	fn = Fn5016(m, cJ, b+52, -2147483647, w8)
	a = m.M
	w9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < w9 {
		goto eR
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = xa
	if xa != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eR:
	xb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < xb {
		goto eS
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = xc
	if xc != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eS:
	lT = 0
	if fn == lT {
		dY = wZ
		dZ = lT
		goto s
	}
	cL = Fn5021(m, fn)
	a = m.M
	if cL == 0 {
		nf = 228
		ng = lT
		nh = fn
		goto ay
	}
	xd = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < xd {
		goto eT
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = xe
	if xe != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eT:
	Tq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tr = m.G9
	Ts = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[224])))
	if Tq != Tr {
		goto iO
	}
	Tt = m.Env.PyDict_SetItem(m, c, xf, cL)
	a = m.M
	xg = Tt
iP:
	if 0 <= xg {
		goto iQ
	}
	xh = 0
	N = 228
	O = d
	P = e
	Q = xh
	R = xh
	S = c
	T = cL
	goto f
iO:
	Tu = m.Env.PyObject_SetItem(m, c, xf, cL)
	a = m.M
	xg = Tu
	goto iP
iQ:
	xi = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < xi {
		goto eU
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = xj
	if xj != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
eU:
	lU = 0
	xk = 239
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[71])))
	cM = Fn5014(m, Tw)
	a = m.M
	if cM == lU {
		it = xk
		iu = lU
		goto I
	}
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		nj = 238
		nk = cM
		nl = lU
		goto ax
	}
	xl = 0
	xm = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[137])))
	Ty = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[225])))
	Tz = m.Env.PyDict_SetItem(m, aE, Tx, Ty)
	a = m.M
	if Tz < xl {
		ir = xl
		goto K
	}
	xn = 0
	xo = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[139])))
	TB = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[140])))
	TC = m.Env.PyDict_SetItem(m, aE, TA, TB)
	a = m.M
	if TC < xn {
		ir = xn
		goto K
	}
	xp = 0
	xq = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[218])))
	TE = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[148])))
	TF = m.Env.PyDict_SetItem(m, aE, TD, TE)
	a = m.M
	if TF < xp {
		ir = xp
		goto K
	}
	lV = 0
	xr = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[144])))
	TH = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[160])))
	TI = m.Env.PyDict_SetItem(m, aE, TG, TH)
	a = m.M
	if TI < lV {
		ir = lV
		goto K
	}
	hj = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[226])))
	TK = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[136])))
	TL = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[44])))
	TM = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[227])))
	cN = Fn5020(m, hj+725200, 2, TJ, TK, TL, TM)
	a = m.M
	if cN == 0 {
		ir = lV
		goto K
	}
	TN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = aE
	hk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hk {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hk + 1
	if hk == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hk
	if hk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a9:
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xs
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	fo = Fn5016(m, cM, b+52, -2147483647, xs)
	a = m.M
	xt = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < xt {
		goto eV
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = xu
	if xu != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
eV:
	xv = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < xv {
		goto eW
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = xw
	if xw != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eW:
	lW = 0
	if fo == lW {
		dY = xk
		dZ = lW
		goto s
	}
	cO = Fn5021(m, fo)
	a = m.M
	if cO == 0 {
		xx = 0
		D = 238
		E = d
		F = e
		G = xx
		H = xx
		I = c
		J = fo
		K = lW
		goto e
	}
	xy = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < xy {
		goto eX
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = xz
	if xz != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
eX:
	TO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TP = m.G9
	TQ = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[228])))
	if TO != TP {
		goto iR
	}
	TR = m.Env.PyDict_SetItem(m, c, xA, cO)
	a = m.M
	xB = TR
iS:
	if 0 <= xB {
		goto iT
	}
	V = 238
	W = d
	X = e
	Y = cO
	Z = 0
	aa = c
	goto g
iR:
	TS = m.Env.PyObject_SetItem(m, c, xA, cO)
	a = m.M
	xB = TS
	goto iS
iT:
	xC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < xC {
		goto eY
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = xD
	if xD != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
eY:
	lX = 0
	xE = 249
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[71])))
	bv = Fn5014(m, TU)
	a = m.M
	if bv == lX {
		jK = xE
		jL = lX
		goto X
	}
	U = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if U == 0 {
		nf = 248
		ng = bv
		nh = lX
		goto ay
	}
	xF = 0
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[229])))
	TX = m.G5
	TY = m.Env.PyDict_SetItem(m, U, TW, TX)
	a = m.M
	if TY < xF {
		aG = xF
		goto m
	}
	xG = 0
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[230])))
	T2 = m.G5
	T3 = m.Env.PyDict_SetItem(m, U, T1, T2)
	a = m.M
	if T3 < xG {
		aG = xG
		goto m
	}
	xH = 0
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[231])))
	T6 = m.G5
	T7 = m.Env.PyDict_SetItem(m, U, T5, T6)
	a = m.M
	if T7 < xH {
		aG = xH
		goto m
	}
	xI = 0
	xJ = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[232])))
	T9 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[50])))
	Ua = m.Env.PyDict_SetItem(m, U, T8, T9)
	a = m.M
	if Ua < xI {
		aG = xI
		goto m
	}
	xK = 0
	Ub = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[233])))
	Ud = m.G30
	Ue = m.Env.PyDict_SetItem(m, U, Uc, Ud)
	a = m.M
	if Ue < xK {
		aG = xK
		goto m
	}
	xL = 0
	xM = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[234])))
	Ug = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[47])))
	Uh = m.Env.PyDict_SetItem(m, U, Uf, Ug)
	a = m.M
	if Uh < xL {
		aG = xL
		goto m
	}
	xN = 0
	Ui = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[235])))
	Uk = m.G5
	Ul = m.Env.PyDict_SetItem(m, U, Uj, Uk)
	a = m.M
	if Ul < xN {
		aG = xN
		goto m
	}
	xO = 0
	Um = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[236])))
	Uo = m.G5
	Up = m.Env.PyDict_SetItem(m, U, Un, Uo)
	a = m.M
	if Up < xO {
		aG = xO
		goto m
	}
	xP = 0
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[237])))
	Us = m.G5
	Ut = m.Env.PyDict_SetItem(m, U, Ur, Us)
	a = m.M
	if Ut < xP {
		aG = xP
		goto m
	}
	lY = 0
	xQ = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[238])))
	Uv = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[51])))
	Uw = m.Env.PyDict_SetItem(m, U, Uu, Uv)
	a = m.M
	if Uw < lY {
		aG = lY
		goto m
	}
	L = m.Env.X_PyDict_NewPresized(m, int32(16))
	a = m.M
	if L == 0 {
		aG = lY
		goto m
	}
	xR = 0
	xS = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[239])))
	Uy = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[240])))
	Uz = m.Env.PyDict_SetItem(m, L, Ux, Uy)
	a = m.M
	if Uz < xR {
		ac = xR
		goto h
	}
	xT = 0
	xU = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[241])))
	UB = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[242])))
	UC = m.Env.PyDict_SetItem(m, L, UA, UB)
	a = m.M
	if UC < xT {
		ac = xT
		goto h
	}
	xV = 0
	xW = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[243])))
	UE = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[242])))
	UF = m.Env.PyDict_SetItem(m, L, UD, UE)
	a = m.M
	if UF < xV {
		ac = xV
		goto h
	}
	xX = 0
	xY = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[244])))
	UH = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[242])))
	UI = m.Env.PyDict_SetItem(m, L, UG, UH)
	a = m.M
	if UI < xX {
		ac = xX
		goto h
	}
	xZ = 0
	x0 = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[229])))
	UK = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[245])))
	UL = m.Env.PyDict_SetItem(m, L, UJ, UK)
	a = m.M
	if UL < xZ {
		ac = xZ
		goto h
	}
	x1 = 0
	x2 = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[230])))
	UN = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[246])))
	UO = m.Env.PyDict_SetItem(m, L, UM, UN)
	a = m.M
	if UO < x1 {
		ac = x1
		goto h
	}
	x3 = 0
	x4 = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[231])))
	UQ = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[91])))
	UR = m.Env.PyDict_SetItem(m, L, UP, UQ)
	a = m.M
	if UR < x3 {
		ac = x3
		goto h
	}
	x5 = 0
	x6 = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[232])))
	UT = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[197])))
	UU = m.Env.PyDict_SetItem(m, L, US, UT)
	a = m.M
	if UU < x5 {
		ac = x5
		goto h
	}
	x7 = 0
	x8 = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[233])))
	UW = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[176])))
	UX = m.Env.PyDict_SetItem(m, L, UV, UW)
	a = m.M
	if UX < x7 {
		ac = x7
		goto h
	}
	x9 = 0
	ya = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[234])))
	UZ = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[247])))
	U0 = m.Env.PyDict_SetItem(m, L, UY, UZ)
	a = m.M
	if U0 < x9 {
		ac = x9
		goto h
	}
	yb = 0
	yc = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[235])))
	U2 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[248])))
	U3 = m.Env.PyDict_SetItem(m, L, U1, U2)
	a = m.M
	if U3 < yb {
		ac = yb
		goto h
	}
	yd = 0
	ye = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[236])))
	U5 = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[248])))
	U6 = m.Env.PyDict_SetItem(m, L, U4, U5)
	a = m.M
	if U6 < yd {
		ac = yd
		goto h
	}
	yf = 0
	yg = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[237])))
	U8 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[249])))
	U9 = m.Env.PyDict_SetItem(m, L, U7, U8)
	a = m.M
	if U9 < yf {
		ac = yf
		goto h
	}
	yh = 0
	yi = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[238])))
	Vb = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[197])))
	Vc = m.Env.PyDict_SetItem(m, L, Va, Vb)
	a = m.M
	if Vc < yh {
		ac = yh
		goto h
	}
	yj = 0
	yk = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[141])))
	Ve = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[91])))
	Vf = m.Env.PyDict_SetItem(m, L, Vd, Ve)
	a = m.M
	if Vf < yj {
		ac = yj
		goto h
	}
	lZ = 0
	yl = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[144])))
	Vh = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[122])))
	Vi = m.Env.PyDict_SetItem(m, L, Vg, Vh)
	a = m.M
	if Vi < lZ {
		ac = lZ
		goto h
	}
	hl = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[250])))
	Vk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[136])))
	Vl = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
	Vm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[251])))
	bw = Fn5020(m, hl+725216, 10, Vj, Vk, Vl, Vm)
	a = m.M
	if bw == 0 {
		ac = lZ
		goto h
	}
	Vn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+68)) = U
	ym = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ym {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ym + 1
iU:
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = L
	yn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < yn {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = yn + 1
iV:
	yo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yo {
		goto eZ
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yp
	if yp != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eZ:
	yq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < yq {
		goto e0
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = yr
	if yr != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e0:
	ys = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ys
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	fp = Fn5016(m, bv, b+52, -2147483647, ys)
	a = m.M
	yt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yt {
		goto e1
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = yu
	if yu != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
e1:
	yv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < yv {
		goto e2
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = yw
	if yw != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
e2:
	l1 = 0
	if fp == l1 {
		dY = xE
		dZ = l1
		goto s
	}
	cP = Fn5021(m, fp)
	a = m.M
	if cP == 0 {
		nj = 248
		nk = fp
		nl = l1
		goto ax
	}
	yx = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < yx {
		goto e3
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = yy
	if yy != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
e3:
	Vo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vp = m.G9
	Vq = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[252])))
	if Vo != Vp {
		goto iW
	}
	Vr = m.Env.PyDict_SetItem(m, c, yz, cP)
	a = m.M
	yA = Vr
iX:
	if 0 <= yA {
		goto iY
	}
	l2 = 0
	D = 248
	E = d
	F = e
	G = l2
	H = l2
	I = c
	J = l2
	K = cP
	goto e
iW:
	Vs = m.Env.PyObject_SetItem(m, c, yz, cP)
	a = m.M
	yA = Vs
	goto iX
iY:
	yB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < yB {
		goto e4
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = yC
	if yC != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
e4:
	l3 = 0
	yD = 272
	Vt = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[71])))
	cQ = Fn5014(m, Vu)
	a = m.M
	if cQ == l3 {
		it = yD
		iu = l3
		goto I
	}
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		GQ = 271
		GR = l3
		GS = cQ
		goto cE
	}
	yE = 0
	yF = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[253])))
	Vw = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[254])))
	Vx = m.Env.PyDict_SetItem(m, aZ, Vv, Vw)
	a = m.M
	if Vx < yE {
		m8 = yE
		goto aA
	}
	l4 = 0
	yG = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[144])))
	Vz = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[160])))
	VA = m.Env.PyDict_SetItem(m, aZ, Vy, Vz)
	a = m.M
	if VA < l4 {
		m8 = l4
		goto aA
	}
	hm = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[255])))
	VC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[136])))
	VD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[44])))
	VE = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[256])))
	cR = Fn5020(m, hm+725232, 2, VB, VC, VD, VE)
	a = m.M
	if cR == 0 {
		m8 = l4
		goto aA
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = aZ
	hn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn + 1
	if hn == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn
	if hn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	yH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	fq = Fn5016(m, cQ, b+52, -2147483647, yH)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yI {
		goto e5
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yJ
	if yJ != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
e5:
	yK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yK {
		goto e6
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yL
	if yL != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
e6:
	l5 = 0
	if fq == l5 {
		jG = yD
		jH = l5
		goto Y
	}
	cS = Fn5021(m, fq)
	a = m.M
	if cS == 0 {
		nf = 271
		ng = fq
		nh = l5
		goto ay
	}
	yM = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < yM {
		goto e7
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = yN
	if yN != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
e7:
	VG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VH = m.G9
	VI = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[257])))
	if VG != VH {
		goto iZ
	}
	VJ = m.Env.PyDict_SetItem(m, c, yO, cS)
	a = m.M
	yP = VJ
i0:
	if 0 <= yP {
		goto i1
	}
	fr = 0
	j = 271
	i = d
	k = e
	l = fr
	n = fr
	o = c
	p = fr
	q = fr
	r = fr
	s = cS
	t = fr
	goto b
iZ:
	VK = m.Env.PyObject_SetItem(m, c, yO, cS)
	a = m.M
	yP = VK
	goto i0
i1:
	yQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < yQ {
		goto e8
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = yR
	if yR != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
e8:
	l6 = 0
	yS = 277
	VL = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[71])))
	cT = Fn5014(m, VM)
	a = m.M
	if cT == l6 {
		it = yS
		iu = l6
		goto I
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		yT = 0
		ix = 276
		iy = yT
		iz = yT
		iA = l6
		iB = cT
		goto F
	}
	yU = 0
	yV = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[258])))
	VO = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[259])))
	VP = m.Env.PyDict_SetItem(m, aF, VN, VO)
	a = m.M
	if VP < yU {
		iq = yU
		goto L
	}
	yW = 0
	yX = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[260])))
	VR = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[197])))
	VS = m.Env.PyDict_SetItem(m, aF, VQ, VR)
	a = m.M
	if VS < yW {
		iq = yW
		goto L
	}
	yY = 0
	yZ = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[261])))
	VU = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[262])))
	VV = m.Env.PyDict_SetItem(m, aF, VT, VU)
	a = m.M
	if VV < yY {
		iq = yY
		goto L
	}
	l7 = 0
	y0 = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[144])))
	VX = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[263])))
	VY = m.Env.PyDict_SetItem(m, aF, VW, VX)
	a = m.M
	if VY < l7 {
		iq = l7
		goto L
	}
	ho = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[264])))
	V0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[136])))
	V1 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[44])))
	V2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[265])))
	bx = Fn5020(m, ho+725248, 10, VZ, V0, V1, V2)
	a = m.M
	if bx == 0 {
		iq = l7
		goto L
	}
	V3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	V4 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(bx)+64)) = l8
	y1 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < y1 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = y1 + 1
i2:
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aF
	hp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hp + 1
	if hp == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hp
	if hp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	fs = Fn5016(m, cT, b+52, -2147483647, y2)
	a = m.M
	y3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < y3 {
		goto e9
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = y4
	if y4 != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
e9:
	y5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < y5 {
		goto fa
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = y6
	if y6 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
fa:
	l9 = 0
	if fs == l9 {
		dY = yS
		dZ = l9
		goto s
	}
	cU = Fn5021(m, fs)
	a = m.M
	if cU == 0 {
		GQ = 276
		GR = l9
		GS = fs
		goto cE
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < y7 {
		goto fb
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = y8
	if y8 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fb:
	V5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V6 = m.G9
	V7 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[267])))
	if V5 != V6 {
		goto i3
	}
	V8 = m.Env.PyDict_SetItem(m, c, y9, cU)
	a = m.M
	za = V8
i4:
	if 0 <= za {
		goto i5
	}
	ft = 0
	j = 276
	i = d
	k = e
	l = ft
	n = ft
	o = c
	p = ft
	q = ft
	r = ft
	s = ft
	t = cU
	goto b
i3:
	V9 = m.Env.PyObject_SetItem(m, c, y9, cU)
	a = m.M
	za = V9
	goto i4
i5:
	zb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < zb {
		goto fc
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = zc
	if zc != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fc:
	ma = 0
	zd = 284
	Wa = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[71])))
	cV = Fn5014(m, Wb)
	a = m.M
	if cV == ma {
		it = zd
		iu = ma
		goto I
	}
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		ze = 0
		D = 283
		E = d
		F = e
		G = ze
		H = ze
		I = c
		J = cV
		K = ma
		goto e
	}
	zf = 0
	zg = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[268])))
	Wd = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[269])))
	We = m.Env.PyDict_SetItem(m, aL, Wc, Wd)
	a = m.M
	if We < zf {
		jF = zf
		goto Z
	}
	zh = 0
	zi = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[270])))
	Wg = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[271])))
	Wh = m.Env.PyDict_SetItem(m, aL, Wf, Wg)
	a = m.M
	if Wh < zh {
		jF = zh
		goto Z
	}
	mb = 0
	zj = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[144])))
	Wj = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[272])))
	Wk = m.Env.PyDict_SetItem(m, aL, Wi, Wj)
	a = m.M
	if Wk < mb {
		jF = mb
		goto Z
	}
	hq = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[273])))
	Wm = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[136])))
	Wn = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[44])))
	Wo = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[274])))
	cW = Fn5020(m, hq+725264, 10, Wl, Wm, Wn, Wo)
	a = m.M
	if cW == 0 {
		jF = mb
		goto Z
	}
	Wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = aL
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr + 1
	if hr == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	fu = Fn5016(m, cV, b+52, -2147483647, zk)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < zl {
		goto fd
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = zm
	if zm != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
fd:
	zn = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < zn {
		goto fe
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = zo
	if zo != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fe:
	mc = 0
	if fu == mc {
		jG = zd
		jH = mc
		goto Y
	}
	cX = Fn5021(m, fu)
	a = m.M
	if cX == 0 {
		hs = 0
		j = 283
		i = d
		k = e
		l = hs
		n = hs
		o = c
		p = hs
		q = hs
		r = mc
		s = hs
		t = fu
		goto b
	}
	zp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < zp {
		goto ff
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = zq
	if zq != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
ff:
	Wq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Wr = m.G9
	Ws = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[275])))
	if Wq != Wr {
		goto i6
	}
	Wt = m.Env.PyDict_SetItem(m, c, zr, cX)
	a = m.M
	zs = Wt
i7:
	if 0 <= zs {
		goto i8
	}
	zt = 0
	N = 283
	O = d
	P = e
	Q = zt
	R = zt
	S = c
	T = cX
	goto f
i6:
	Wu = m.Env.PyObject_SetItem(m, c, zr, cX)
	a = m.M
	zs = Wu
	goto i7
i8:
	zu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < zu {
		goto fg
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = zv
	if zv != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
fg:
	md = 0
	zw = 293
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[71])))
	cY = Fn5014(m, Ww)
	a = m.M
	if cY == md {
		jK = zw
		jL = md
		goto X
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		nb = 292
		nc = cY
		nd = md
		goto az
	}
	zx = 0
	zy = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[276])))
	Wy = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[88])))
	Wz = m.Env.PyDict_SetItem(m, a0, Wx, Wy)
	a = m.M
	if Wz < zx {
		m7 = zx
		goto aB
	}
	me = 0
	zz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[144])))
	WB = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[117])))
	WC = m.Env.PyDict_SetItem(m, a0, WA, WB)
	a = m.M
	if WC < me {
		m7 = me
		goto aB
	}
	ht = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[277])))
	WE = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[136])))
	WF = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[44])))
	WG = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[278])))
	cZ = Fn5020(m, ht+725280, 2, WD, WE, WF, WG)
	a = m.M
	if cZ == 0 {
		m7 = me
		goto aB
	}
	WH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+76)) = a0
	hu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hu {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hu + 1
	if hu == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hu
	if hu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bd:
	zA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	fv = Fn5016(m, cY, b+52, -2147483647, zA)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < zB {
		goto fh
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = zC
	if zC != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
fh:
	zD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < zD {
		goto fi
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = zE
	if zE != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
fi:
	mf = 0
	if fv == mf {
		jG = zw
		jH = mf
		goto Y
	}
	c0 = Fn5021(m, fv)
	a = m.M
	if c0 == 0 {
		mg = 0
		u = 292
		v = d
		w = e
		x = mg
		y = mg
		z = c
		A = fv
		B = mg
		C = mf
		goto d
	}
	zF = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < zF {
		goto fj
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = zG
	if zG != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fj:
	WI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WJ = m.G9
	WK = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[279])))
	if WI != WJ {
		goto i9
	}
	WL = m.Env.PyDict_SetItem(m, c, zH, c0)
	a = m.M
	zI = WL
ja:
	if 0 <= zI {
		goto jb
	}
	V = 292
	W = d
	X = e
	Y = c0
	Z = 0
	aa = c
	goto g
i9:
	WM = m.Env.PyObject_SetItem(m, c, zH, c0)
	a = m.M
	zI = WM
	goto ja
jb:
	zJ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < zJ {
		goto fk
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = zK
	if zK != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
fk:
	mh = 0
	zL = 298
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[71])))
	c1 = Fn5014(m, WO)
	a = m.M
	if c1 == mh {
		jK = zL
		jL = mh
		goto X
	}
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		mi = 0
		u = 297
		v = d
		w = e
		x = mi
		y = mi
		z = c
		A = mi
		B = c1
		C = mh
		goto d
	}
	zM = 0
	zN = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[276])))
	WQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[88])))
	WR = m.Env.PyDict_SetItem(m, a1, WP, WQ)
	a = m.M
	if WR < zM {
		m6 = zM
		goto aC
	}
	mj = 0
	zO = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[144])))
	WT = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[117])))
	WU = m.Env.PyDict_SetItem(m, a1, WS, WT)
	a = m.M
	if WU < mj {
		m6 = mj
		goto aC
	}
	hv = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[280])))
	WW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[136])))
	WX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[44])))
	WY = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[281])))
	c2 = Fn5020(m, hv+725296, 2, WV, WW, WX, WY)
	a = m.M
	if c2 == 0 {
		m6 = mj
		goto aC
	}
	WZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = a1
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hw {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hw + 1
	if hw == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hw
	if hw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	fw = Fn5016(m, c1, b+52, -2147483647, zP)
	a = m.M
	zQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zQ {
		goto fl
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zR
	if zR != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fl:
	zS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zS {
		goto fm
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zT
	if zT != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
fm:
	mk = 0
	if fw == mk {
		jG = zL
		jH = mk
		goto Y
	}
	c3 = Fn5021(m, fw)
	a = m.M
	if c3 == 0 {
		nb = 297
		nc = fw
		nd = mk
		goto az
	}
	zU = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < zU {
		goto fn
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = zV
	if zV != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fn:
	W0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W1 = m.G9
	W2 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[282])))
	if W0 != W1 {
		goto jc
	}
	W3 = m.Env.PyDict_SetItem(m, c, zW, c3)
	a = m.M
	zX = W3
jd:
	if 0 <= zX {
		goto je
	}
	ml = 0
	D = 297
	E = d
	F = e
	G = ml
	H = ml
	I = c
	J = ml
	K = c3
	goto e
jc:
	W4 = m.Env.PyObject_SetItem(m, c, zW, c3)
	a = m.M
	zX = W4
	goto jd
je:
	zY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < zY {
		goto fo
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = zZ
	if zZ != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fo:
	mm = 0
	z0 = 303
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[71])))
	c4 = Fn5014(m, W6)
	a = m.M
	if c4 == mm {
		jK = z0
		jL = mm
		goto X
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		GJ = 302
		GK = 0
		GL = mm
		GM = c4
		goto cF
	}
	z1 = 0
	z2 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[283])))
	W8 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[86])))
	W9 = m.Env.PyDict_SetItem(m, aA, W7, W8)
	a = m.M
	if W9 < z1 {
		gf = z1
		goto y
	}
	z3 = 0
	z4 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[261])))
	Xb = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[262])))
	Xc = m.Env.PyDict_SetItem(m, aA, Xa, Xb)
	a = m.M
	if Xc < z3 {
		gf = z3
		goto y
	}
	z5 = 0
	z6 = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[284])))
	Xe = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[262])))
	Xf = m.Env.PyDict_SetItem(m, aA, Xd, Xe)
	a = m.M
	if Xf < z5 {
		gf = z5
		goto y
	}
	z7 = 0
	z8 = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[285])))
	Xh = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[176])))
	Xi = m.Env.PyDict_SetItem(m, aA, Xg, Xh)
	a = m.M
	if Xi < z7 {
		gf = z7
		goto y
	}
	mn = 0
	z9 = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[144])))
	Xk = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[286])))
	Xl = m.Env.PyDict_SetItem(m, aA, Xj, Xk)
	a = m.M
	if Xl < mn {
		gf = mn
		goto y
	}
	hx = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[287])))
	Xn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[136])))
	Xo = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[44])))
	Xp = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[288])))
	c5 = Fn5020(m, hx+725312, 10, Xm, Xn, Xo, Xp)
	a = m.M
	if c5 == 0 {
		gf = mn
		goto y
	}
	Xq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = aA
	hy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hy + 1
	if hy == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hy
	if hy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bf:
	Aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	fx = Fn5016(m, c4, b+52, -2147483647, Aa)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Ab {
		goto fp
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Ac
	if Ac != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fp:
	Ad = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Ad {
		goto fq
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Ae
	if Ae != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fq:
	mo = 0
	if fx == mo {
		Gz = z0
		GA = mo
		goto cH
	}
	c6 = Fn5021(m, fx)
	a = m.M
	if c6 == 0 {
		mp = 0
		gk = 302
		gl = mp
		gm = mp
		gn = mp
		gp = fx
		gq = mo
		goto v
	}
	Af = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < Af {
		goto fr
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Ag
	if Ag != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fr:
	Xr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xs = m.G9
	Xt = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[289])))
	if Xr != Xs {
		goto jf
	}
	Xu = m.Env.PyDict_SetItem(m, c, Ah, c6)
	a = m.M
	Ai = Xu
jg:
	if 0 <= Ai {
		goto jh
	}
	fy = 0
	j = 302
	i = d
	k = e
	l = fy
	n = fy
	o = c
	p = fy
	q = fy
	r = fy
	s = c6
	t = fy
	goto b
jf:
	Xv = m.Env.PyObject_SetItem(m, c, Ah, c6)
	a = m.M
	Ai = Xv
	goto jg
jh:
	Aj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Aj {
		goto fs
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Ak
	if Ak != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fs:
	mq = 0
	Al = 314
	Xw = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[94])))
	c7 = Fn5014(m, Xx)
	a = m.M
	if c7 == mq {
		m4 = Al
		m5 = mq
		goto aD
	}
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		Go = mq
		Gp = c7
		goto cK
	}
	Am = 0
	An = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[290])))
	Xz = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[88])))
	XA = m.Env.PyDict_SetItem(m, aM, Xy, Xz)
	a = m.M
	if XA < Am {
		jD = Am
		goto aa
	}
	Ao = 0
	Ap = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[291])))
	XC = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[160])))
	XD = m.Env.PyDict_SetItem(m, aM, XB, XC)
	a = m.M
	if XD < Ao {
		jD = Ao
		goto aa
	}
	mr = 0
	Aq = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[144])))
	XF = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[119])))
	XG = m.Env.PyDict_SetItem(m, aM, XE, XF)
	a = m.M
	if XG < mr {
		jD = mr
		goto aa
	}
	hz = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[292])))
	XI = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[136])))
	XJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[44])))
	XK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[293])))
	c8 = Fn5020(m, hz+725328, 10, XH, XI, XJ, XK)
	a = m.M
	if c8 == 0 {
		jD = mr
		goto aa
	}
	XL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = aM
	hA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA + 1
	if hA == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bg:
	Ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ar
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	fz = Fn5016(m, c7, b+52, -2147483647, Ar)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < As {
		goto ft
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = At
	if At != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ft:
	Au = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Au {
		goto fu
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Av
	if Av != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
fu:
	ms = 0
	if fz == ms {
		gb = Al
		gc = ms
		goto z
	}
	c9 = Fn5021(m, fz)
	a = m.M
	if c9 == 0 {
		Go = fz
		Gp = ms
		goto cK
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < Aw {
		goto fv
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = Ax
	if Ax != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
fv:
	XM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XN = m.G9
	XO = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[294])))
	if XM != XN {
		goto ji
	}
	XP = m.Env.PyDict_SetItem(m, c, Ay, c9)
	a = m.M
	Az = XP
jj:
	if 0 <= Az {
		goto jk
	}
	fA = 0
	j = 313
	i = d
	k = e
	l = fA
	n = fA
	o = c
	p = fA
	q = fA
	r = fA
	s = fA
	t = c9
	goto b
ji:
	XQ = m.Env.PyObject_SetItem(m, c, Ay, c9)
	a = m.M
	Az = XQ
	goto jj
jk:
	AA = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < AA {
		goto fw
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = AB
	if AB != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
fw:
	AC = 0
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[94])))
	da = Fn5014(m, XS)
	a = m.M
	if da == 0 {
		m4 = 320
		m5 = AC
		goto aD
	}
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		AD = 0
		jT = 319
		jU = AD
		jV = AD
		jW = da
		jX = AC
		goto T
	}
	AE = 0
	AF = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[290])))
	XU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[88])))
	XV = m.Env.PyDict_SetItem(m, aN, XT, XU)
	a = m.M
	if XV < AE {
		jC = AE
		goto ab
	}
	AG = 0
	AH = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[291])))
	XX = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[269])))
	XY = m.Env.PyDict_SetItem(m, aN, XW, XX)
	a = m.M
	if XY < AG {
		jC = AG
		goto ab
	}
	mt = 0
	AI = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[144])))
	X0 = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[295])))
	X1 = m.Env.PyDict_SetItem(m, aN, XZ, X0)
	a = m.M
	if X1 < mt {
		jC = mt
		goto ab
	}
	hB = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[292])))
	X3 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[136])))
	X4 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[44])))
	X5 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[296])))
	db = Fn5020(m, hB+725344, 10, X2, X3, X4, X5)
	a = m.M
	if db == 0 {
		jC = mt
		goto ab
	}
	X6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = aN
	hC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hC {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC + 1
	if hC == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bh:
	AJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	fB = Fn5016(m, da, b+52, -2147483647, AJ)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < AK {
		goto fx
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = AL
	if AL != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
fx:
	AM = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < AM {
		goto fy
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = AN
	if AN != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
fy:
	AO = 0
	if fB == 0 {
		Gz = 320
		GA = AO
		goto cH
	}
	dc = Fn5021(m, fB)
	a = m.M
	if dc == 0 {
		Gq = 319
		Gr = AO
		Gs = fB
		goto cJ
	}
	AP = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < AP {
		goto fz
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = AQ
	if AQ != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
fz:
	X7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X8 = m.G9
	X9 = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[294])))
	if X7 != X8 {
		goto jl
	}
	Ya = m.Env.PyDict_SetItem(m, c, AR, dc)
	a = m.M
	AS = Ya
jm:
	if 0 <= AS {
		goto jn
	}
	AT = 0
	N = 319
	O = d
	P = e
	Q = AT
	R = AT
	S = c
	T = dc
	goto f
jl:
	Yb = m.Env.PyObject_SetItem(m, c, AR, dc)
	a = m.M
	AS = Yb
	goto jm
jn:
	AU = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < AU {
		goto fA
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = AV
	if AV != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
fA:
	AW = 0
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[71])))
	dd = Fn5014(m, Yd)
	a = m.M
	if dd == 0 {
		m4 = 326
		m5 = AW
		goto aD
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		nB = 325
		nC = dd
		nD = 0
		nE = AW
		goto aq
	}
	AX = 0
	AY = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[290])))
	Yf = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[88])))
	Yg = m.Env.PyDict_SetItem(m, aO, Ye, Yf)
	a = m.M
	if Yg < AX {
		jA = AX
		goto ac
	}
	AZ = 0
	A0 = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[291])))
	Yi = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[297])))
	Yj = m.Env.PyDict_SetItem(m, aO, Yh, Yi)
	a = m.M
	if Yj < AZ {
		jA = AZ
		goto ac
	}
	mu = 0
	A1 = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[144])))
	Yl = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[298])))
	Ym = m.Env.PyDict_SetItem(m, aO, Yk, Yl)
	a = m.M
	if Ym < mu {
		jA = mu
		goto ac
	}
	hD = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[292])))
	Yo = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[136])))
	Yp = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[44])))
	Yq = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[299])))
	de = Fn5020(m, hD+725360, 10, Yn, Yo, Yp, Yq)
	a = m.M
	if de == 0 {
		jA = mu
		goto ac
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = aO
	hE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hE {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hE + 1
	if hE == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bi:
	A2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de
	fC = Fn5016(m, dd, b+52, -2147483647, A2)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < A3 {
		goto fB
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = A4
	if A4 != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
fB:
	A5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < A5 {
		goto fC
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = A6
	if A6 != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
fC:
	A7 = 0
	if fC == 0 {
		gb = 326
		gc = A7
		goto z
	}
	df = Fn5021(m, fC)
	a = m.M
	if df == 0 {
		mv = 0
		al = 325
		am = mv
		an = mv
		ao = fC
		ap = mv
		aq = A7
		goto l
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < A8 {
		goto fD
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = A9
	if A9 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
fD:
	Ys = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Yt = m.G9
	Yu = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[294])))
	if Ys != Yt {
		goto jo
	}
	Yv = m.Env.PyDict_SetItem(m, c, Ba, df)
	a = m.M
	Bb = Yv
jp:
	if 0 <= Bb {
		goto jq
	}
	V = 325
	W = d
	X = e
	Y = df
	Z = 0
	aa = c
	goto g
jo:
	Yw = m.Env.PyObject_SetItem(m, c, Ba, df)
	a = m.M
	Bb = Yw
	goto jp
jq:
	Bc = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Bc {
		goto fE
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Bd
	if Bd != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
fE:
	Be = 0
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[71])))
	by = Fn5014(m, Yy)
	a = m.M
	if by == 0 {
		io = 333
		ip = Be
		goto M
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		mw = 0
		al = 332
		am = mw
		an = mw
		ao = mw
		ap = by
		aq = Be
		goto l
	}
	Bf = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[283])))
	YA = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[50])))
	YB = m.Env.PyDict_SetItem(m, ak, Yz, YA)
	a = m.M
	if YB < 0 {
		goto N
	}
	Bg = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[300])))
	YD = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[50])))
	YE = m.Env.PyDict_SetItem(m, ak, YC, YD)
	a = m.M
	if YE < 0 {
		goto N
	}
	Bh = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[301])))
	YG = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[50])))
	YH = m.Env.PyDict_SetItem(m, ak, YF, YG)
	a = m.M
	if YH < 0 {
		goto N
	}
	Bi = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[302])))
	YJ = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[50])))
	YK = m.Env.PyDict_SetItem(m, ak, YI, YJ)
	a = m.M
	if YK < 0 {
		goto N
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto N
	}
	Bj = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[258])))
	YM = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[303])))
	YN = m.Env.PyDict_SetItem(m, ad, YL, YM)
	a = m.M
	if YN < 0 {
		goto q
	}
	Bk = m.G1
	YO = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[260])))
	YP = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[248])))
	YQ = m.Env.PyDict_SetItem(m, ad, YO, YP)
	a = m.M
	if YQ < 0 {
		goto q
	}
	Bl = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[283])))
	YS = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[304])))
	YT = m.Env.PyDict_SetItem(m, ad, YR, YS)
	a = m.M
	if YT < 0 {
		goto q
	}
	Bm = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[300])))
	YV = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[305])))
	YW = m.Env.PyDict_SetItem(m, ad, YU, YV)
	a = m.M
	if YW < 0 {
		goto q
	}
	Bn = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[301])))
	YY = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[197])))
	YZ = m.Env.PyDict_SetItem(m, ad, YX, YY)
	a = m.M
	if YZ < 0 {
		goto q
	}
	Bo = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[302])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[197])))
	Y2 = m.Env.PyDict_SetItem(m, ad, Y0, Y1)
	a = m.M
	if Y2 < 0 {
		goto q
	}
	Bp = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[144])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[306])))
	Y5 = m.Env.PyDict_SetItem(m, ad, Y3, Y4)
	a = m.M
	if Y5 < 0 {
		goto q
	}
	hF = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[307])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[136])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[44])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[308])))
	bz = Fn5020(m, hF+725376, 10, Y6, Y7, Y8, Y9)
	a = m.M
	if bz == 0 {
		goto q
	}
	Za = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = ak
	Bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Bq {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = Bq + 1
jr:
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = ad
	Br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Br {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = Br + 1
js:
	Bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Bs {
		goto fF
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Bt
	if Bt != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fF:
	Bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Bu {
		goto fG
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Bv
	if Bv != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fG:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	fD = Fn5016(m, by, b+52, -2147483647, Bw)
	a = m.M
	Bx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Bx {
		goto fH
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = By
	if By != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
fH:
	Bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Bz {
		goto fI
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = BA
	if BA != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fI:
	BB = 0
	if fD == 0 {
		gb = 333
		gc = BB
		goto z
	}
	dg = Fn5021(m, fD)
	a = m.M
	if dg == 0 {
		m0 = 332
		m1 = fD
		m2 = BB
		goto aE
	}
	BC = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < BC {
		goto fJ
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = BD
	if BD != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
fJ:
	Zb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zc = m.G9
	Zd = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[309])))
	if Zb != Zc {
		goto jt
	}
	Ze = m.Env.PyDict_SetItem(m, c, BE, dg)
	a = m.M
	BF = Ze
ju:
	if 0 <= BF {
		goto jv
	}
	mx = 0
	D = 332
	E = d
	F = e
	G = mx
	H = mx
	I = c
	J = mx
	K = dg
	goto e
jt:
	Zf = m.Env.PyObject_SetItem(m, c, BE, dg)
	a = m.M
	BF = Zf
	goto ju
jv:
	BG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BG {
		goto fK
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BH
	if BH != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
fK:
	BI = 0
	Zg = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[71])))
	fE = Fn5014(m, Zh)
	a = m.M
	if fE == 0 {
		io = 355
		ip = BI
		goto M
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		my = 0
		Gh = 354
		Gi = my
		Gj = my
		Gk = my
		Gl = BI
		goto cL
	}
	BJ = 0
	BK = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[310])))
	Zj = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[116])))
	Zk = m.Env.PyDict_SetItem(m, aP, Zi, Zj)
	a = m.M
	if Zk < BJ {
		jy = BJ
		goto ad
	}
	BL = 0
	BM = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[302])))
	Zm = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[197])))
	Zn = m.Env.PyDict_SetItem(m, aP, Zl, Zm)
	a = m.M
	if Zn < BL {
		jy = BL
		goto ad
	}
	mz = 0
	BN = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[144])))
	Zp = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[311])))
	Zq = m.Env.PyDict_SetItem(m, aP, Zo, Zp)
	a = m.M
	if Zq < mz {
		jy = mz
		goto ad
	}
	hG = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[312])))
	Zs = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[136])))
	Zt = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[44])))
	Zu = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[313])))
	bA = Fn5020(m, hG+725392, 10, Zr, Zs, Zt, Zu)
	a = m.M
	if bA == 0 {
		jy = mz
		goto ad
	}
	Zv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	Zw = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(bA)+64)) = mA
	BO = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < BO {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = BO + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aP
	hH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hH + 1
	if hH == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hH
	if hH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bj:
	BP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	fF = Fn5016(m, fE, b+52, -2147483647, BP)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < BQ {
		goto fL
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = BR
	if BR != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
fL:
	BS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < BS {
		goto fM
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = BT
	if BT != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
fM:
	BU = 0
	if fF == 0 {
		gb = 355
		gc = BU
		goto z
	}
	dh = Fn5021(m, fF)
	a = m.M
	if dh == 0 {
		mB = 0
		al = 354
		am = mB
		an = mB
		ao = mB
		ap = fF
		aq = BU
		goto l
	}
	BV = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < BV {
		goto fN
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = BW
	if BW != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
fN:
	Zx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zy = m.G9
	Zz = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[315])))
	if Zx != Zy {
		goto jx
	}
	ZA = m.Env.PyDict_SetItem(m, c, BX, dh)
	a = m.M
	BY = ZA
jy:
	if 0 <= BY {
		goto jz
	}
	jp = 0
	u = 354
	v = d
	w = e
	x = jp
	y = jp
	z = c
	A = jp
	B = jp
	C = dh
	goto d
jx:
	ZB = m.Env.PyObject_SetItem(m, c, BX, dh)
	a = m.M
	BY = ZB
	goto jy
jz:
	BZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BZ {
		goto fO
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = B0
	if B0 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
fO:
	B1 = 0
	ZC = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[71])))
	fG = Fn5014(m, ZD)
	a = m.M
	if fG == 0 {
		io = 362
		ip = B1
		goto M
	}
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		Gd = 361
		Ge = 0
		Gf = B1
		goto cM
	}
	B2 = 0
	B3 = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[316])))
	ZF = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[55])))
	ZG = m.Env.PyDict_SetItem(m, a2, ZE, ZF)
	a = m.M
	if ZG < B2 {
		mZ = B2
		goto aF
	}
	mC = 0
	B4 = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[144])))
	ZI = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[160])))
	ZJ = m.Env.PyDict_SetItem(m, a2, ZH, ZI)
	a = m.M
	if ZJ < mC {
		mZ = mC
		goto aF
	}
	hI = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[317])))
	ZL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[136])))
	ZM = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[44])))
	ZN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[318])))
	di = Fn5020(m, hI+725408, 10, ZK, ZL, ZM, ZN)
	a = m.M
	if di == 0 {
		mZ = mC
		goto aF
	}
	ZO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = a2
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hJ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hJ + 1
	if hJ == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hJ
	if hJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bk:
	B5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	fH = Fn5016(m, fG, b+52, -2147483647, B5)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < B6 {
		goto fP
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = B7
	if B7 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
fP:
	B8 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < B8 {
		goto fQ
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = B9
	if B9 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
fQ:
	Ca = 0
	if fH == 0 {
		gb = 362
		gc = Ca
		goto z
	}
	dj = Fn5021(m, fH)
	a = m.M
	if dj == 0 {
		hK = 0
		j = 361
		i = d
		k = e
		l = hK
		n = hK
		o = c
		p = hK
		q = hK
		r = fH
		s = hK
		t = Ca
		goto b
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Cb {
		goto fR
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Cc
	if Cc != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
fR:
	ZP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ZQ = m.G9
	ZR = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[319])))
	if ZP != ZQ {
		goto jA
	}
	ZS = m.Env.PyDict_SetItem(m, c, Cd, dj)
	a = m.M
	Ce = ZS
jB:
	if 0 <= Ce {
		goto jC
	}
	fI = 0
	j = 361
	i = d
	k = e
	l = fI
	n = fI
	o = c
	p = fI
	q = fI
	r = fI
	s = dj
	t = fI
	goto b
jA:
	ZT = m.Env.PyObject_SetItem(m, c, Cd, dj)
	a = m.M
	Ce = ZT
	goto jB
jC:
	Cf = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Cf {
		goto fS
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Cg
	if Cg != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
fS:
	Ch = 0
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[71])))
	dk = Fn5014(m, ZV)
	a = m.M
	if dk == 0 {
		io = 367
		ip = Ch
		goto M
	}
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		mD = 0
		al = 366
		am = mD
		an = mD
		ao = dk
		ap = mD
		aq = Ch
		goto l
	}
	Ci = 0
	Cj = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[316])))
	ZX = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[55])))
	ZY = m.Env.PyDict_SetItem(m, a3, ZW, ZX)
	a = m.M
	if ZY < Ci {
		mY = Ci
		goto aG
	}
	mE = 0
	Ck = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[144])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[160])))
	Z1 = m.Env.PyDict_SetItem(m, a3, ZZ, Z0)
	a = m.M
	if Z1 < mE {
		mY = mE
		goto aG
	}
	hL = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[320])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[136])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[44])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[321])))
	dl = Fn5020(m, hL+725424, 10, Z2, Z3, Z4, Z5)
	a = m.M
	if dl == 0 {
		mY = mE
		goto aG
	}
	Z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = a3
	hM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hM + 1
	if hM == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bl:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	fJ = Fn5016(m, dk, b+52, -2147483647, Cl)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Cm {
		goto fT
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Cn
	if Cn != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
fT:
	Co = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Co {
		goto fU
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Cp
	if Cp != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
fU:
	Cq = 0
	if fJ == 0 {
		gb = 367
		gc = Cq
		goto z
	}
	dm = Fn5021(m, fJ)
	a = m.M
	if dm == 0 {
		hN = 0
		j = 366
		i = d
		k = e
		l = hN
		n = hN
		o = c
		p = hN
		q = hN
		r = hN
		s = fJ
		t = Cq
		goto b
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Cr {
		goto fV
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Cs
	if Cs != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
fV:
	Z7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z8 = m.G9
	Z9 = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[322])))
	if Z7 != Z8 {
		goto jD
	}
	aaa = m.Env.PyDict_SetItem(m, c, Ct, dm)
	a = m.M
	Cu = aaa
jE:
	if 0 <= Cu {
		goto jF
	}
	Cv = 0
	N = 366
	O = d
	P = e
	Q = Cv
	R = Cv
	S = c
	T = dm
	goto f
jD:
	aab = m.Env.PyObject_SetItem(m, c, Ct, dm)
	a = m.M
	Cu = aab
	goto jE
jF:
	Cw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Cw {
		goto fW
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Cx
	if Cx != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
fW:
	Cy = 0
	aac = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[71])))
	dn = Fn5014(m, aad)
	a = m.M
	if dn == 0 {
		io = 372
		ip = Cy
		goto M
	}
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		m0 = 371
		m1 = dn
		m2 = Cy
		goto aE
	}
	Cz = 0
	CA = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[316])))
	aaf = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[55])))
	aag = m.Env.PyDict_SetItem(m, a4, aae, aaf)
	a = m.M
	if aag < Cz {
		mX = Cz
		goto aH
	}
	mF = 0
	CB = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[144])))
	aai = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[160])))
	aaj = m.Env.PyDict_SetItem(m, a4, aah, aai)
	a = m.M
	if aaj < mF {
		mX = mF
		goto aH
	}
	hO = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[323])))
	aal = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[136])))
	aam = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[44])))
	aan = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[324])))
	do = Fn5020(m, hO+725440, 2, aak, aal, aam, aan)
	a = m.M
	if do == 0 {
		mX = mF
		goto aH
	}
	aao = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = a4
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hP + 1
	if hP == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hP
	if hP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bm:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	fK = Fn5016(m, dn, b+52, -2147483647, CC)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < CD {
		goto fX
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = CE
	if CE != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
fX:
	CF = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < CF {
		goto fY
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = CG
	if CG != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fY:
	if fK == 0 {
		ai = 372
		goto j
	}
	dp = Fn5021(m, fK)
	a = m.M
	if dp == 0 {
		CH = 0
		N = 371
		O = d
		P = e
		Q = CH
		R = CH
		S = c
		T = fK
		goto f
	}
	CI = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < CI {
		goto fZ
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = CJ
	if CJ != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
fZ:
	aap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaq = m.G9
	aar = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[325])))
	if aap != aaq {
		goto jG
	}
	aas = m.Env.PyDict_SetItem(m, c, CK, dp)
	a = m.M
	CL = aas
jH:
	if 0 <= CL {
		goto jI
	}
	V = 371
	W = d
	X = e
	Y = dp
	Z = 0
	aa = c
	goto g
jG:
	aat = m.Env.PyObject_SetItem(m, c, CK, dp)
	a = m.M
	CL = aat
	goto jH
jI:
	CM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < CM {
		goto f0
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = CN
	if CN != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
f0:
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[71])))
	dq = Fn5014(m, aav)
	a = m.M
	if dq == 0 {
		goto cN
	}
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		mG = 0
		D = 376
		E = d
		F = e
		G = mG
		H = mG
		I = c
		J = mG
		K = dq
		goto e
	}
	CO = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[276])))
	aax = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[88])))
	aay = m.Env.PyDict_SetItem(m, a5, aaw, aax)
	a = m.M
	if aay < 0 {
		goto aI
	}
	CP = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[144])))
	aaA = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[117])))
	aaB = m.Env.PyDict_SetItem(m, a5, aaz, aaA)
	a = m.M
	if aaB < 0 {
		goto aI
	}
	hQ = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[326])))
	aaD = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[136])))
	aaE = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[44])))
	aaF = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[327])))
	dr = Fn5020(m, hQ+725456, 10, aaC, aaD, aaE, aaF)
	a = m.M
	if dr == 0 {
		goto aI
	}
	aaG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = a5
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR + 1
	if hR == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR
	if hR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bn:
	CQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	fL = Fn5016(m, dq, b+52, -2147483647, CQ)
	a = m.M
	CR = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < CR {
		goto f1
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = CS
	if CS != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
f1:
	CT = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < CT {
		goto f2
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = CU
	if CU != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
f2:
	if fL == 0 {
		goto cN
	}
	ds = Fn5021(m, fL)
	a = m.M
	if ds == 0 {
		V = 376
		W = d
		X = e
		Y = fL
		Z = 0
		aa = c
		goto g
	}
	CV = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < CV {
		goto f3
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = CW
	if CW != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
f3:
	aaH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaI = m.G9
	aaJ = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[328])))
	if aaH != aaI {
		goto jJ
	}
	aaK = m.Env.PyDict_SetItem(m, c, CX, ds)
	a = m.M
	CY = aaK
jK:
	if 0 <= CY {
		goto jL
	}
	mH = 0
	D = 376
	E = d
	F = e
	G = mH
	H = mH
	I = c
	J = mH
	K = ds
	goto e
jJ:
	aaL = m.Env.PyObject_SetItem(m, c, CX, ds)
	a = m.M
	CY = aaL
	goto jK
jL:
	CZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < CZ {
		goto f4
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = C0
	if C0 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
f4:
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[71])))
	fM = Fn5014(m, aaN)
	a = m.M
	if fM == 0 {
		goto cO
	}
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		mI = 0
		F7 = 381
		F8 = mI
		F9 = mI
		Ga = mI
		goto cP
	}
	C1 = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[276])))
	aaP = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[88])))
	aaQ = m.Env.PyDict_SetItem(m, a6, aaO, aaP)
	a = m.M
	if aaQ < 0 {
		goto aJ
	}
	C2 = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[144])))
	aaS = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[263])))
	aaT = m.Env.PyDict_SetItem(m, a6, aaR, aaS)
	a = m.M
	if aaT < 0 {
		goto aJ
	}
	hS = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[329])))
	aaV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[136])))
	aaW = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[44])))
	aaX = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[330])))
	dt = Fn5020(m, hS+725472, 10, aaU, aaV, aaW, aaX)
	a = m.M
	if dt == 0 {
		goto aJ
	}
	aaY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+76)) = a6
	hT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hT + 1
	if hT == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hT
	if hT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bo:
	C3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	fN = Fn5016(m, fM, b+52, -2147483647, C3)
	a = m.M
	C4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < C4 {
		goto f5
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = C5
	if C5 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
f5:
	C6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < C6 {
		goto f6
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = C7
	if C7 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
f6:
	if fN == 0 {
		goto cO
	}
	du = Fn5021(m, fN)
	a = m.M
	if du == 0 {
		mJ = 0
		D = 381
		E = d
		F = e
		G = mJ
		H = mJ
		I = c
		J = mJ
		K = fN
		goto e
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < C8 {
		goto f7
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = C9
	if C9 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
f7:
	aaZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa0 = m.G9
	aa1 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[331])))
	if aaZ != aa0 {
		goto jM
	}
	aa2 = m.Env.PyDict_SetItem(m, c, Da, du)
	a = m.M
	Db = aa2
jN:
	if 0 <= Db {
		goto jO
	}
	jq = 0
	u = 381
	v = d
	w = e
	x = jq
	y = jq
	z = c
	A = jq
	B = jq
	C = du
	goto d
jM:
	aa3 = m.Env.PyObject_SetItem(m, c, Da, du)
	a = m.M
	Db = aa3
	goto jN
jO:
	Dc = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Dc {
		goto f8
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Dd
	if Dd != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
f8:
	aa4 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[71])))
	fO = Fn5014(m, aa5)
	a = m.M
	if fO == 0 {
		goto cQ
	}
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		F4 = 386
		F5 = 0
		goto cR
	}
	De = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[276])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[88])))
	aa8 = m.Env.PyDict_SetItem(m, a7, aa6, aa7)
	a = m.M
	if aa8 < 0 {
		goto aK
	}
	Df = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[144])))
	aba = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[272])))
	abb = m.Env.PyDict_SetItem(m, a7, aa9, aba)
	a = m.M
	if abb < 0 {
		goto aK
	}
	hU = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[332])))
	abd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[136])))
	abe = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[44])))
	abf = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[333])))
	dv = Fn5020(m, hU+725488, 10, abc, abd, abe, abf)
	a = m.M
	if dv == 0 {
		goto aK
	}
	abg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = a7
	hV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hV + 1
	if hV == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hV
	if hV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bp:
	Dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	fP = Fn5016(m, fO, b+52, -2147483647, Dg)
	a = m.M
	Dh = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Dh {
		goto f9
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Di
	if Di != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
f9:
	Dj = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < Dj {
		goto ga
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = Dk
	if Dk != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
ga:
	if fP == 0 {
		goto cQ
	}
	dw = Fn5021(m, fP)
	a = m.M
	if dw == 0 {
		jr = 0
		u = 386
		v = d
		w = e
		x = jr
		y = jr
		z = c
		A = jr
		B = jr
		C = fP
		goto d
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < Dl {
		goto gb
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = Dm
	if Dm != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
gb:
	abh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abi = m.G9
	abj = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[334])))
	if abh != abi {
		goto jP
	}
	abk = m.Env.PyDict_SetItem(m, c, Dn, dw)
	a = m.M
	Do = abk
jQ:
	if 0 <= Do {
		goto jR
	}
	fQ = 0
	j = 386
	i = d
	k = e
	l = fQ
	n = fQ
	o = c
	p = fQ
	q = fQ
	r = fQ
	s = dw
	t = fQ
	goto b
jP:
	abl = m.Env.PyObject_SetItem(m, c, Dn, dw)
	a = m.M
	Do = abl
	goto jQ
jR:
	Dp = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Dp {
		goto gc
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Dq
	if Dq != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
gc:
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[71])))
	dx = Fn5014(m, abn)
	a = m.M
	if dx == 0 {
		goto cS
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		Dr = 0
		N = 391
		O = d
		P = e
		Q = Dr
		R = Dr
		S = c
		T = dx
		goto f
	}
	Ds = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[276])))
	abp = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[88])))
	abq = m.Env.PyDict_SetItem(m, a8, abo, abp)
	a = m.M
	if abq < 0 {
		goto aL
	}
	Dt = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[144])))
	abs = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[118])))
	abt = m.Env.PyDict_SetItem(m, a8, abr, abs)
	a = m.M
	if abt < 0 {
		goto aL
	}
	hW = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[335])))
	abv = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[136])))
	abw = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[44])))
	abx = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[336])))
	dy = Fn5020(m, hW+725504, 10, abu, abv, abw, abx)
	a = m.M
	if dy == 0 {
		goto aL
	}
	aby = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = a8
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hX + 1
	if hX == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hX
	if hX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	Du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Du
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	fR = Fn5016(m, dx, b+52, -2147483647, Du)
	a = m.M
	Dv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Dv {
		goto gd
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Dw
	if Dw != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
gd:
	Dx = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Dx {
		goto ge
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Dy
	if Dy != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ge:
	if fR == 0 {
		goto cS
	}
	dz = Fn5021(m, fR)
	a = m.M
	if dz == 0 {
		fS = 0
		j = 391
		i = d
		k = e
		l = fS
		n = fS
		o = c
		p = fS
		q = fS
		r = fS
		s = fR
		t = fS
		goto b
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Dz {
		goto gf
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = DA
	if DA != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
gf:
	abz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abA = m.G9
	abB = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[337])))
	if abz != abA {
		goto jS
	}
	abC = m.Env.PyDict_SetItem(m, c, DB, dz)
	a = m.M
	DC = abC
jT:
	if 0 <= DC {
		goto jU
	}
	DD = 0
	N = 391
	O = d
	P = e
	Q = DD
	R = DD
	S = c
	T = dz
	goto f
jS:
	abD = m.Env.PyObject_SetItem(m, c, DB, dz)
	a = m.M
	DC = abD
	goto jT
jU:
	DE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < DE {
		goto gg
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = DF
	if DF != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
gg:
	abE = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[71])))
	dA = Fn5014(m, abF)
	a = m.M
	if dA == 0 {
		goto cT
	}
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		V = 396
		W = d
		X = e
		Y = dA
		Z = 0
		aa = c
		goto g
	}
	DG = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[276])))
	abH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[88])))
	abI = m.Env.PyDict_SetItem(m, a9, abG, abH)
	a = m.M
	if abI < 0 {
		goto aM
	}
	DH = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[144])))
	abK = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[115])))
	abL = m.Env.PyDict_SetItem(m, a9, abJ, abK)
	a = m.M
	if abL < 0 {
		goto aM
	}
	hY = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[338])))
	abN = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[136])))
	abO = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[44])))
	abP = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[339])))
	dB = Fn5020(m, hY+725520, 10, abM, abN, abO, abP)
	a = m.M
	if dB == 0 {
		goto aM
	}
	abQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = a9
	hZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hZ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hZ + 1
	if hZ == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hZ
	if hZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	DI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	fT = Fn5016(m, dA, b+52, -2147483647, DI)
	a = m.M
	DJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < DJ {
		goto gh
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = DK
	if DK != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gh:
	DL = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < DL {
		goto gi
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = DM
	if DM != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gi:
	if fT == 0 {
		goto cT
	}
	dC = Fn5021(m, fT)
	a = m.M
	if dC == 0 {
		DN = 0
		N = 396
		O = d
		P = e
		Q = DN
		R = DN
		S = c
		T = fT
		goto f
	}
	DO = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < DO {
		goto gj
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = DP
	if DP != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
gj:
	abR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abS = m.G9
	abT = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[340])))
	if abR != abS {
		goto jV
	}
	abU = m.Env.PyDict_SetItem(m, c, DQ, dC)
	a = m.M
	DR = abU
jW:
	if 0 <= DR {
		goto jX
	}
	V = 396
	W = d
	X = e
	Y = dC
	Z = 0
	aa = c
	goto g
jV:
	abV = m.Env.PyObject_SetItem(m, c, DQ, dC)
	a = m.M
	DR = abV
	goto jW
jX:
	DS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < DS {
		goto gk
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = DT
	if DT != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
gk:
	abW = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[71])))
	dD = Fn5014(m, abX)
	a = m.M
	if dD == 0 {
		goto cU
	}
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		mK = 0
		D = 401
		E = d
		F = e
		G = mK
		H = mK
		I = c
		J = mK
		K = dD
		goto e
	}
	DU = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[276])))
	abZ = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[88])))
	ab0 = m.Env.PyDict_SetItem(m, ba, abY, abZ)
	a = m.M
	if ab0 < 0 {
		goto aN
	}
	DV = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[144])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[119])))
	ab3 = m.Env.PyDict_SetItem(m, ba, ab1, ab2)
	a = m.M
	if ab3 < 0 {
		goto aN
	}
	h0 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[341])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[136])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[44])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[342])))
	dE = Fn5020(m, h0+725536, 10, ab4, ab5, ab6, ab7)
	a = m.M
	if dE == 0 {
		goto aN
	}
	ab8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+76)) = ba
	h1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < h1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = h1 + 1
	if h1 == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = h1
	if h1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	DW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	fU = Fn5016(m, dD, b+52, -2147483647, DW)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < DX {
		goto gl
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = DY
	if DY != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gl:
	DZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < DZ {
		goto gm
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = D0
	if D0 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gm:
	if fU == 0 {
		goto cU
	}
	dF = Fn5021(m, fU)
	a = m.M
	if dF == 0 {
		V = 401
		W = d
		X = e
		Y = fU
		Z = 0
		aa = c
		goto g
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < D1 {
		goto gn
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = D2
	if D2 != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
gn:
	ab9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aca = m.G9
	acb = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[343])))
	if ab9 != aca {
		goto jY
	}
	acc = m.Env.PyDict_SetItem(m, c, D3, dF)
	a = m.M
	D4 = acc
jZ:
	if 0 <= D4 {
		goto j0
	}
	mL = 0
	D = 401
	E = d
	F = e
	G = mL
	H = mL
	I = c
	J = mL
	K = dF
	goto e
jY:
	acd = m.Env.PyObject_SetItem(m, c, D3, dF)
	a = m.M
	D4 = acd
	goto jZ
j0:
	D5 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < D5 {
		goto gp
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = D6
	if D6 != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
gp:
	ace = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[71])))
	fV = Fn5014(m, acf)
	a = m.M
	if fV == 0 {
		goto cV
	}
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		mM = 0
		FZ = 406
		F0 = mM
		F1 = mM
		F2 = mM
		goto cW
	}
	D7 = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[276])))
	ach = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[88])))
	aci = m.Env.PyDict_SetItem(m, bb, acg, ach)
	a = m.M
	if aci < 0 {
		goto aO
	}
	D8 = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[144])))
	ack = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[295])))
	acl = m.Env.PyDict_SetItem(m, bb, acj, ack)
	a = m.M
	if acl < 0 {
		goto aO
	}
	h2 = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[344])))
	acn = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
	aco = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[44])))
	acp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[345])))
	dG = Fn5020(m, h2+725552, 10, acm, acn, aco, acp)
	a = m.M
	if dG == 0 {
		goto aO
	}
	acq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = bb
	h3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h3 + 1
	if h3 == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h3
	if h3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bt:
	D9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	fW = Fn5016(m, fV, b+52, -2147483647, D9)
	a = m.M
	Ea = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Ea {
		goto gq
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Eb
	if Eb != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gq:
	Ec = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < Ec {
		goto gr
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = Ed
	if Ed != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
gr:
	if fW == 0 {
		goto cV
	}
	dH = Fn5021(m, fW)
	a = m.M
	if dH == 0 {
		mN = 0
		D = 406
		E = d
		F = e
		G = mN
		H = mN
		I = c
		J = mN
		K = fW
		goto e
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Ee {
		goto gs
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Ef
	if Ef != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
gs:
	acr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acs = m.G9
	act = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[346])))
	if acr != acs {
		goto j1
	}
	acu = m.Env.PyDict_SetItem(m, c, Eg, dH)
	a = m.M
	Eh = acu
j2:
	if 0 <= Eh {
		goto j3
	}
	js = 0
	u = 406
	v = d
	w = e
	x = js
	y = js
	z = c
	A = js
	B = js
	C = dH
	goto d
j1:
	acv = m.Env.PyObject_SetItem(m, c, Eg, dH)
	a = m.M
	Eh = acv
	goto j2
j3:
	Ei = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < Ei {
		goto gt
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = Ej
	if Ej != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
gt:
	acw = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[71])))
	fX = Fn5014(m, acx)
	a = m.M
	if fX == 0 {
		goto cX
	}
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		FW = 413
		FX = 0
		goto cY
	}
	Ek = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[144])))
	acz = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[103])))
	acA = m.Env.PyDict_SetItem(m, bB, acy, acz)
	a = m.M
	if acA < 0 {
		goto cZ
	}
	h4 = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[347])))
	acC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[136])))
	acD = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[44])))
	acE = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[348])))
	dI = Fn5020(m, h4+725568, 2, acB, acC, acD, acE)
	a = m.M
	if dI == 0 {
		goto cZ
	}
	acF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = bB
	h5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = h5 + 1
	if h5 == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = h5
	if h5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bu:
	El = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = El
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dI
	fY = Fn5016(m, fX, b+52, -2147483647, El)
	a = m.M
	Em = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Em {
		goto gu
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = En
	if En != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
gu:
	Eo = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Eo {
		goto gv
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Ep
	if Ep != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
gv:
	if fY == 0 {
		goto cX
	}
	dJ = Fn5021(m, fY)
	a = m.M
	if dJ == 0 {
		jt = 0
		u = 413
		v = d
		w = e
		x = jt
		y = jt
		z = c
		A = jt
		B = jt
		C = fY
		goto d
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Eq {
		goto gw
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Er
	if Er != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
gw:
	acG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acH = m.G9
	acI = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[349])))
	if acG != acH {
		goto j4
	}
	acJ = m.Env.PyDict_SetItem(m, c, Es, dJ)
	a = m.M
	Et = acJ
j5:
	if 0 <= Et {
		goto j6
	}
	fZ = 0
	j = 413
	i = d
	k = e
	l = fZ
	n = fZ
	o = c
	p = fZ
	q = fZ
	r = fZ
	s = dJ
	t = fZ
	goto b
j4:
	acK = m.Env.PyObject_SetItem(m, c, Es, dJ)
	a = m.M
	Et = acK
	goto j5
j6:
	Eu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Eu {
		goto gx
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Ev
	if Ev != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gx:
	acL = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[71])))
	dK = Fn5014(m, acM)
	a = m.M
	if dK == 0 {
		goto c0
	}
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		Ew = 0
		N = 418
		O = d
		P = e
		Q = Ew
		R = Ew
		S = c
		T = dK
		goto f
	}
	Ex = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[350])))
	acO = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[84])))
	acP = m.Env.PyDict_SetItem(m, bc, acN, acO)
	a = m.M
	if acP < 0 {
		goto aP
	}
	Ey = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[144])))
	acR = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[351])))
	acS = m.Env.PyDict_SetItem(m, bc, acQ, acR)
	a = m.M
	if acS < 0 {
		goto aP
	}
	h6 = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[352])))
	acU = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[136])))
	acV = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[44])))
	acW = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[353])))
	dL = Fn5020(m, h6+725584, 2, acT, acU, acV, acW)
	a = m.M
	if dL == 0 {
		goto aP
	}
	acX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = bc
	h7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h7 + 1
	if h7 == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h7
	if h7 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ez
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	f0 = Fn5016(m, dK, b+52, -2147483647, Ez)
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < EA {
		goto gy
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = EB
	if EB != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
gy:
	EC = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < EC {
		goto gz
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = ED
	if ED != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gz:
	if f0 == 0 {
		goto c0
	}
	dM = Fn5021(m, f0)
	a = m.M
	if dM == 0 {
		f1 = 0
		j = 418
		i = d
		k = e
		l = f1
		n = f1
		o = c
		p = f1
		q = f1
		r = f1
		s = f0
		t = f1
		goto b
	}
	EE = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < EE {
		goto gA
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = EF
	if EF != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
gA:
	acY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acZ = m.G9
	ac0 = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[354])))
	if acY != acZ {
		goto j7
	}
	ac1 = m.Env.PyDict_SetItem(m, c, EG, dM)
	a = m.M
	EH = ac1
j8:
	if 0 <= EH {
		goto j9
	}
	EI = 0
	N = 418
	O = d
	P = e
	Q = EI
	R = EI
	S = c
	T = dM
	goto f
j7:
	ac2 = m.Env.PyObject_SetItem(m, c, EG, dM)
	a = m.M
	EH = ac2
	goto j8
j9:
	EJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < EJ {
		goto gB
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = EK
	if EK != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
gB:
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[71])))
	dN = Fn5014(m, ac4)
	a = m.M
	if dN == 0 {
		goto c1
	}
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		V = 425
		W = d
		X = e
		Y = dN
		Z = 0
		aa = c
		goto g
	}
	EL = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[144])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[112])))
	ac7 = m.Env.PyDict_SetItem(m, bC, ac5, ac6)
	a = m.M
	if ac7 < 0 {
		goto c2
	}
	h8 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[355])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[136])))
	ada = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[44])))
	adb = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[356])))
	dO = Fn5020(m, h8+725600, 2, ac8, ac9, ada, adb)
	a = m.M
	if dO == 0 {
		goto c2
	}
	adc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+76)) = bC
	h9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h9 + 1
	if h9 == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h9
	if h9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bw:
	EM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	f2 = Fn5016(m, dN, b+52, -2147483647, EM)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < EN {
		goto gC
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = EO
	if EO != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gC:
	EP = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < EP {
		goto gD
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = EQ
	if EQ != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gD:
	if f2 == 0 {
		goto c1
	}
	dP = Fn5021(m, f2)
	a = m.M
	if dP == 0 {
		ER = 0
		N = 425
		O = d
		P = e
		Q = ER
		R = ER
		S = c
		T = f2
		goto f
	}
	ES = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ES {
		goto gE
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = ET
	if ET != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
gE:
	add = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ade = m.G9
	adf = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(adf)+uint32(_consts[357])))
	if add != ade {
		goto ka
	}
	adg = m.Env.PyDict_SetItem(m, c, EU, dP)
	a = m.M
	EV = adg
kb:
	if 0 <= EV {
		goto kc
	}
	V = 425
	W = d
	X = e
	Y = dP
	Z = 0
	aa = c
	goto g
ka:
	adh = m.Env.PyObject_SetItem(m, c, EU, dP)
	a = m.M
	EV = adh
	goto kb
kc:
	EW = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < EW {
		goto gF
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = EX
	if EX != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gF:
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[71])))
	dQ = Fn5014(m, adj)
	a = m.M
	if dQ == 0 {
		goto c3
	}
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		mO = 0
		D = 430
		E = d
		F = e
		G = mO
		H = mO
		I = c
		J = mO
		K = dQ
		goto e
	}
	EY = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[144])))
	adl = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[358])))
	adm = m.Env.PyDict_SetItem(m, bD, adk, adl)
	a = m.M
	if adm < 0 {
		goto c4
	}
	ia = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[359])))
	ado = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[136])))
	adp = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[44])))
	adq = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[360])))
	dR = Fn5020(m, ia+725616, 2, adn, ado, adp, adq)
	a = m.M
	if dR == 0 {
		goto c4
	}
	adr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = bD
	ib = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ib {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ib + 1
	if ib == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ib
	if ib != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bx:
	EZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	f3 = Fn5016(m, dQ, b+52, -2147483647, EZ)
	a = m.M
	E0 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < E0 {
		goto gG
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = E1
	if E1 != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
gG:
	E2 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < E2 {
		goto gH
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = E3
	if E3 != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
gH:
	if f3 == 0 {
		goto c3
	}
	dS = Fn5021(m, f3)
	a = m.M
	if dS == 0 {
		V = 430
		W = d
		X = e
		Y = f3
		Z = 0
		aa = c
		goto g
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < E4 {
		goto gI
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = E5
	if E5 != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
gI:
	ads = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adt = m.G9
	adu = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[361])))
	if ads != adt {
		goto kd
	}
	adv = m.Env.PyDict_SetItem(m, c, E6, dS)
	a = m.M
	E7 = adv
ke:
	if 0 <= E7 {
		goto kf
	}
	mP = 0
	D = 430
	E = d
	F = e
	G = mP
	H = mP
	I = c
	J = mP
	K = dS
	goto e
kd:
	adw = m.Env.PyObject_SetItem(m, c, E6, dS)
	a = m.M
	E7 = adw
	goto ke
kf:
	E8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < E8 {
		goto gJ
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = E9
	if E9 != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
gJ:
	adx = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[71])))
	f4 = Fn5014(m, ady)
	a = m.M
	if f4 == 0 {
		goto c5
	}
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		mQ = 0
		FR = 435
		FS = mQ
		FT = mQ
		FU = mQ
		goto c6
	}
	Fa = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[144])))
	adA = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[160])))
	adB = m.Env.PyDict_SetItem(m, bE, adz, adA)
	a = m.M
	if adB < 0 {
		goto c7
	}
	ic = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[362])))
	adD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[136])))
	adE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[44])))
	adF = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[363])))
	dT = Fn5020(m, ic+725632, 10, adC, adD, adE, adF)
	a = m.M
	if dT == 0 {
		goto c7
	}
	adG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = bE
	id = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < id {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = id + 1
	if id == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = id
	if id != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
by:
	Fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	f5 = Fn5016(m, f4, b+52, -2147483647, Fb)
	a = m.M
	Fc = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Fc {
		goto gK
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Fd
	if Fd != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gK:
	Fe = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < Fe {
		goto gL
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = Ff
	if Ff != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
gL:
	if f5 == 0 {
		goto c5
	}
	dU = Fn5021(m, f5)
	a = m.M
	if dU == 0 {
		mR = 0
		D = 435
		E = d
		F = e
		G = mR
		H = mR
		I = c
		J = mR
		K = f5
		goto e
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < Fg {
		goto gM
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = Fh
	if Fh != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
gM:
	adH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adI = m.G9
	adJ = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[364])))
	if adH != adI {
		goto kg
	}
	adK = m.Env.PyDict_SetItem(m, c, Fi, dU)
	a = m.M
	Fj = adK
kh:
	if 0 <= Fj {
		goto ki
	}
	ju = 0
	u = 435
	v = d
	w = e
	x = ju
	y = ju
	z = c
	A = ju
	B = ju
	C = dU
	goto d
kg:
	adL = m.Env.PyObject_SetItem(m, c, Fi, dU)
	a = m.M
	Fj = adL
	goto kh
ki:
	Fk = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Fk {
		goto gN
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Fl
	if Fl != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
gN:
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[71])))
	f6 = Fn5014(m, adN)
	a = m.M
	if f6 == 0 {
		goto c8
	}
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		FO = 440
		FP = 0
		goto c9
	}
	Fm = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[143])))
	adP = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[142])))
	adQ = m.Env.PyDict_SetItem(m, bd, adO, adP)
	a = m.M
	if adQ < 0 {
		goto aQ
	}
	Fn = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[144])))
	adS = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[128])))
	adT = m.Env.PyDict_SetItem(m, bd, adR, adS)
	a = m.M
	if adT < 0 {
		goto aQ
	}
	ie = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[365])))
	adV = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[136])))
	adW = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[44])))
	adX = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[366])))
	dV = Fn5020(m, ie+725648, 2, adU, adV, adW, adX)
	a = m.M
	if dV == 0 {
		goto aQ
	}
	adY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = bd
	ig = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ig {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ig + 1
	if ig == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ig
	if ig != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bz:
	Fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	f7 = Fn5016(m, f6, b+52, -2147483647, Fo)
	a = m.M
	Fp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Fp {
		goto gO
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Fq
	if Fq != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
gO:
	Fr = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < Fr {
		goto gP
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = Fs
	if Fs != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
gP:
	if f7 == 0 {
		goto c8
	}
	dW = Fn5021(m, f7)
	a = m.M
	if dW == 0 {
		jv = 0
		u = 440
		v = d
		w = e
		x = jv
		y = jv
		z = c
		A = jv
		B = jv
		C = f7
		goto d
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Ft {
		goto gQ
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Fu
	if Fu != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
gQ:
	adZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad0 = m.G9
	ad1 = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[367])))
	if adZ != ad0 {
		goto kj
	}
	ad2 = m.Env.PyDict_SetItem(m, c, Fv, dW)
	a = m.M
	Fw = ad2
kk:
	if 0 <= Fw {
		goto kl
	}
	f8 = 0
	j = 440
	i = d
	k = e
	l = f8
	n = f8
	o = c
	p = f8
	q = f8
	r = f8
	s = dW
	t = f8
	goto b
kj:
	ad3 = m.Env.PyObject_SetItem(m, c, Fv, dW)
	a = m.M
	Fw = ad3
	goto kk
kl:
	Fx = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Fx {
		goto gR
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Fy
	if Fy != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
gR:
	Fz = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[135])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[47])))
	dX = Fn5023(m, e, ad4, ad5, c, d)
	a = m.M
	if dX == 0 {
		FA = 0
		V = 60
		W = d
		X = e
		Y = FA
		Z = FA
		aa = c
		goto g
	}
	ad6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	FB = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[44])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[135])))
	ad9 = m.Env.PyDict_SetItem(m, ad7, ad8, dX)
	a = m.M
	if !(0 <= ad9) {
		f9 = 0
		j = 60
		i = d
		k = e
		l = f9
		n = f9
		o = c
		p = f9
		q = f9
		r = f9
		s = dX
		t = f9
		goto b
	}
	FC = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < FC {
		goto gS
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = FD
	if FD != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
gS:
	FE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < FE {
		goto gT
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = FF
	if FF != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
gT:
	FG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < FG {
		goto gU
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = FH
	if FH != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
gU:
	FI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < FI {
		goto gV
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = FJ
	if FJ != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
gV:
	ga = m.Env.PyDict_New(m)
	a = m.M
	if ga == 0 {
		goto c
	}
	FK = 0
	FL = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[44])))
	aeb = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[368])))
	aec = m.Env.PyDict_SetItem(m, aea, aeb, ga)
	a = m.M
	if !(FK <= aec) {
		nS = 1
		nT = ga
		nU = 0
		nV = FK
		goto am
	}
	FM = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < FM {
		be = b
		goto n
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = FN
	if FN != 0 {
		be = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	be = b
	goto n
g0:
	aek = m.Env.PyErr_Occurred(m)
	a = m.M
	if aek != 0 {
		be = f
		goto n
	}
	ael = m.G1
	aem = m.G3
	aen = *(*int32)(unsafe.Add(a, uint32(aem)))
	m.Env.PyErr_SetString(m, aen, ael+42783)
	a = m.M
	be = f
	goto n
g2:
	IM = 0
	goto g3
}
